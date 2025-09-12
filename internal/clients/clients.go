package clients

import (
	"sync"
	"bytes"
	"errors"
	"context"
	"strings"
	"net/http"
	"encoding/json"
	"encoding/base64"
	"golang.org/x/oauth2"
	"golang.org/x/net/html"
    "google.golang.org/api/option"
	"google.golang.org/api/gmail/v1"
	"github.com/Udayan853/email-summarizer-backend/internal/config"
)

type MailClient struct{
	Conf *config.Config
}

type MailContainer struct{
	mu sync.Mutex
	messages []string
	Conf *config.Config
}

type SummarizeRequest struct{
	Text string `json:"text"`
}

type SummarizeResponse struct{
	Summary string `json:"summary"`
}

func decodeBase64(data string) string {
    if data == "" {
        return ""
    }

	padding := len(data) % 4
	if padding > 0{
		data += strings.Repeat("=", 4 - padding)
	}

    b, err := base64.URLEncoding.DecodeString(data)
    if err != nil {
        return ""
    }
    return string(b)
}

func extractText(n *html.Node) string {
	if n.Type == html.ElementNode {
		if n.Data == "script" || n.Data == "style" || n.Data == "img"{
			return ""
		}
		for _, attr := range n.Attr {
			if attr.Key == "style" && strings.Contains(attr.Val, "display:none") {
				return ""
			}
		}
	}

	var result strings.Builder
	if n.Type == html.TextNode {
		text := strings.TrimSpace(n.Data)
		if text != "" {
			result.WriteString(text + " ")
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		result.WriteString(extractText(c))
	}

	return result.String()
}

func parseHTML(htmlData string) string{
	doc, err := html.Parse(strings.NewReader(htmlData))
	if err != nil{
		return ""
	}
	return extractText(doc)
}

func parsePayload(payload *gmail.MessagePart) string{
	if payload.MimeType == "text/plain"{
		return decodeBase64(payload.Body.Data)
	}
	if payload.MimeType == "text/html" && payload.Body != nil{
		return decodeBase64(parseHTML(payload.Body.Data))
	}
	result := ""
	if len(payload.Parts) > 0{
		for _, part := range payload.Parts{
			result += parsePayload(part)
		}
	}
	return result
}

func (m *MailContainer)ParseMailMessage(msg *gmail.Message){
	parsedMessage := ""
	for _, header := range msg.Payload.Headers{
		if header.Name == "Subject" || header.Name == "From"{
			parsedMessage += header.Name + ": ";
			parsedMessage += header.Value + "\n";
		}
	}
	parsedMessage += parsePayload(msg.Payload)

	req, _ := json.Marshal(&SummarizeRequest{
		Text: parsedMessage,
	})

	response, err := http.Post(m.Conf.AI_SUMMARIZER_ADDR, "application/json", bytes.NewBuffer(req))
	if err != nil{
		m.Conf.Logger.Debug("Could not summarize mail", "Error", err)
		return
	}

	summarizedMessage := SummarizeResponse{}
	err = json.NewDecoder(response.Body).Decode(&summarizedMessage)
	if err != nil{
		m.Conf.Logger.Debug("JSON decoding error", "Error", err)
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, summarizedMessage.Summary)
}

func (m *MailClient) FetchMails(ctx context.Context, accessToken string, maxCount int64) ([]string, error){
	if(maxCount <= 0){
		return nil, errors.New("mailCount must be a positive integer")
	}

	token := &oauth2.Token{AccessToken: accessToken}
	srv, err := gmail.NewService(ctx,  option.WithTokenSource(oauth2.StaticTokenSource(token)))
	if err != nil{
		return nil, err
	}	

	ListMessagesResponse, err := srv.Users.Messages.List("me").MaxResults(maxCount).Do()
	if err != nil{
		return nil, err
	}

	parsedMailContainer := &MailContainer{ Conf: m.Conf }
	var wg sync.WaitGroup
	for i := 0; i < int(maxCount); i++{
		wg.Add(1)
		go func(){
			defer wg.Done()
			msg, err := srv.Users.Messages.Get("me", ListMessagesResponse.Messages[i].Id).Do()
			if err != nil{
				m.Conf.Logger.Debug("Error fetching mail", "Error", err, "MessageId", ListMessagesResponse.Messages[i].Id)
				return
			}

			parsedMailContainer.ParseMailMessage(msg)
		}()
	}

	wg.Wait()
	return parsedMailContainer.messages, nil
}

func NewMailClient(conf *config.Config) *MailClient{
	return &MailClient{
		Conf: conf,
	}
}

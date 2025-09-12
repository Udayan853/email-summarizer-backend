package routes

import (
	"net/http"
	"github.com/Udayan853/email-summarizer-backend/internal/utils"
	"github.com/Udayan853/email-summarizer-backend/internal/config"
	"github.com/Udayan853/email-summarizer-backend/internal/clients"
)

type MailHandler struct{
	Conf *config.Config
	mclient *clients.MailClient
}

func (m *MailHandler) fetchMails(w http.ResponseWriter, r *http.Request){
	accessToken, err := utils.GetBearerToken(r.Header)
	if err != nil{
		m.Conf.Logger.Debug("No Access Token and/or Authorization Header found", "Error", err)
		utils.RespondWithError(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
		return
	}
	mails, err := m.mclient.FetchMails(r.Context(), accessToken, 1)
	if err != nil{
		m.Conf.Logger.Debug("Could not fetch mails", "Error", err)
		utils.RespondWithError(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
		return 
	}

	utils.RespondWithJSON(w, http.StatusOK, mails)
}

func RegisterMailRoutes(mux *http.ServeMux, conf *config.Config, mclient *clients.MailClient){
	mailHandler := MailHandler{
		Conf: conf,
		mclient: mclient,
	}
	mux.HandleFunc("POST /api/mails", mailHandler.fetchMails)
}

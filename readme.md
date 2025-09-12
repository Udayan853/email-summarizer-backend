# 📧 Email Summarizer Backend

A **Golang backend API** that retrieves emails from the **Gmail API** and forwards them to **Vercel** for summarization using **GPT-5-nano**.

---

## ✨ Features

* 📬 **Fetch Latest Emails** – Retrieves the most recent emails for authenticated users from Gmail.
* 🤖 **Summarization** – Sends email content to a GPT-5-nano endpoint hosted on Vercel for concise summaries.

---

## 🛠 API Endpoints

### 1. POST `/api/mails`

Fetches the latest email for a user and returns the summarized content.

**Request:**

```http
POST /api/mails HTTP/1.1
Content-Type: application/json
Authorization: Bearer <user-access-token>
```

**Response:**

```json
{
  "summary": "Highlights from today's team meeting: project deadlines, budget updates, and next steps."
}
```

### 2. GET `/api/healthz`

Basic health check to confirm the server is running.

**Request:**

```http
GET /api/healthz HTTP/1.1
```

**Response:**

```json
{
  "status": "ok"
}
```

---

## 🏗 Architecture

```
Frontend (React)  -->  POST /api/mails  -->  Golang Backend  -->  Gmail API  -->  Email Content
                                              |
                                              v
                                           Vercel GPT-5-Nano  -->  Summarized Email
```

* The **frontend** triggers the mail fetch via `/api/mails`.
* The **backend** fetches the latest email using the Gmail API.
* Email content is then forwarded to **Vercel** for AI summarization.
* The summary is returned to the frontend for display.

---

## ⚙️ Setup & Installation

### 1. Clone Repository

```bash
git clone https://github.com/Udayan853/email-summarizer-backend.git
cd email-summarizer-backend
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Environment Variables

Create a `.env` file:

```bash
GAPI_KEY=<your-key>
AI_SUMMARIZER_ADDR =<your-vercel-gpt5-nano-endpoint>
HOST_BIND_ADDR=localhost:3000
```

### 4. Run the Server

```bash
go run main.go
```

Server runs on default port 3000.

---

## 🔒 Security Considerations

* **Authorization**: All sensitive endpoints require a valid **Bearer token**.
* **Token Handling**: Access tokens should be stored securely and never exposed to clients.
* **CORS**: Restrict allowed origins if frontend is served from a different domain.

---

## 📦 Future Improvements

* Add **multi-email summarization**.

---

## 🤝 Contributing

Contributions are welcome! Please fork the repo, submit pull requests, and open issues for feature requests or bugs.


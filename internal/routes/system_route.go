package routes

import (
	"net/http"
	"github.com/Udayan853/email-summarizer-backend/internal/config"
)

type SystemHandler struct{
	Conf *config.Config
}

func (s *SystemHandler) healthCheck(w http.ResponseWriter, r *http.Request){
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}

func RegisterSystemRoutes(mux *http.ServeMux, conf *config.Config){
	systemHandler := SystemHandler{
		Conf: conf,
	}

	mux.HandleFunc("GET /api/healthz", systemHandler.healthCheck)
}


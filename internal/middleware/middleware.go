package middleware

import (
	"net/http"
	"github.com/Udayan853/email-summarizer-backend/internal/config"
)

func Cors(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS"{
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func LogAllRequests(next http.Handler, conf *config.Config) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		conf.Logger.Debug("Receieved Request", "Method", r.Method, "Host", r.URL.Host, "Path", r.URL.Path)
	})
}

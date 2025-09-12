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
        w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-Frame-Options", "DENY")
        w.Header().Set("X-XSS-Protection", "1; mode=block")
        w.Header().Set("Referrer-Policy", "no-referrer")
        w.Header().Set("Cache-Control", "no-store")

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
		next.ServeHTTP(w, r)
	})
}

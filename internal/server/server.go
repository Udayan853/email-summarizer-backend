package server

import (
	"net/http"
	"github.com/joho/godotenv"
	"github.com/Udayan853/email-summarizer-backend/internal/config"
	"github.com/Udayan853/email-summarizer-backend/internal/routes"
	"github.com/Udayan853/email-summarizer-backend/internal/clients"
)

type Server struct{
	Mux *http.ServeMux
	Conf *config.Config
	Mclient *clients.MailClient
}

func NewServer() *Server{
	err := godotenv.Load()
	if err != nil{
		panic(err)
	}

	conf := config.Load()
	mux := http.NewServeMux()

	srv := &Server{
		Mux: mux,
		Conf: conf,
		Mclient: clients.NewMailClient(conf),
	}
	srv.RegisterRoutes()

	return srv
}

func (s *Server) RegisterRoutes(){
	routes.RegisterMailRoutes(s.Mux, s.Conf, s.Mclient)
	routes.RegisterSystemRoutes(s.Mux, s.Conf)
}

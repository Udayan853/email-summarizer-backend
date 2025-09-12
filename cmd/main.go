package main

import (
	"net/http"
	"github.com/Udayan853/email-summarizer-backend/internal/server"
	"github.com/Udayan853/email-summarizer-backend/internal/middleware"
)

func main(){
	srv := server.NewServer()
	app := http.Server{
		Addr: srv.Conf.HOST_BIND_ADDR,
		Handler: middleware.Cors(middleware.LogAllRequests(srv.Mux, srv.Conf)),
	}

	srv.Conf.Logger.Info("[*] Starting API server", "HOST", srv.Conf.HOST_BIND_ADDR)
	err := app.ListenAndServe()
	if err != nil{
		panic(err)
	}
}

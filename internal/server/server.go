package server

import (
	"log"
	"net/http"
	"time"

	handlers "go1fl-sprint6-final/internal/handlers"
)

type HttpServer struct {
	Logger *log.Logger
	Server *http.Server
}

func New(logger *log.Logger) *HttpServer {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", handlers.HandleMain)
	mux.HandleFunc("POST /upload", handlers.HandleUpload)

	s := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  time.Duration(5 * time.Second),
		WriteTimeout: time.Duration(10 * time.Second),
		IdleTimeout:  time.Duration(15 * time.Second),
	}

	return &HttpServer{
		Logger: logger,
		Server: s,
	}
}

package main

import (
	"log"
	"os"

	"go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "MORSE: ", log.LstdFlags|log.Lshortfile)
	s := server.New(logger)

	if err := s.Server.ListenAndServe(); err != nil {
		s.Logger.Fatalf("Ошибка при запуске сервера: %v", err)
	}
}

package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "MorseServer: ", log.LstdFlags)

	server := server.NewServer(logger)

	if err := server.Start(); err != nil {
		logger.Fatalf("Error starting server: %v", err)
	}
}

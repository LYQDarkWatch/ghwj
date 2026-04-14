package main

import (
	"log"

	"questionnaire-system/backend/internal/config"
	"questionnaire-system/backend/internal/server"
)

func main() {
	cfg := config.Load()

	app, err := server.New(cfg)
	if err != nil {
		log.Fatalf("bootstrap server failed: %v", err)
	}

	if err := app.Run(); err != nil {
		log.Fatalf("server exited with error: %v", err)
	}
}

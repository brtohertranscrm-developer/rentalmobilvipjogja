package main

import (
	"context"
	"log"

	"rentalmobilvipjogja/backend/internal/config"
	"rentalmobilvipjogja/backend/internal/db"
	"rentalmobilvipjogja/backend/internal/repository"
	"rentalmobilvipjogja/backend/internal/seed"
)

func main() {
	cfg := config.Load()
	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	repo := repository.New(conn)
	if err := seed.Run(context.Background(), conn, repo, cfg); err != nil {
		log.Fatalf("seed failed: %v", err)
	}
	log.Println("seed completed successfully")
}

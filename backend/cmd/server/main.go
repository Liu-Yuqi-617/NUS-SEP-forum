package main

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"

	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/api"
	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/auth"
	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/store"
)

func main() {
	_ = godotenv.Load()
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	router := api.NewRouter(store.NewMemory(), auth.New(secret, 24*time.Hour))
	log.Printf("API listening on http://localhost:%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

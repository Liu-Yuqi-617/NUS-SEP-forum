package main

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"

	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/api"
	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/auth"
	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/database"
	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/store"
)

func main() {
	_ = godotenv.Load()
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET is required")
	}
	db, err := database.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}
	if err := database.SeedSystemTopics(db); err != nil {
		log.Fatal(err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	router := api.NewRouter(store.NewPostgres(db), auth.New(secret, 24*time.Hour))
	log.Printf("API listening on http://localhost:%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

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
	// Local development reads backend/.env; deployed environments provide
	// the same values through platform environment variables.
	_ = godotenv.Load()
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET is required")
	}
	// Open one shared database handle. GORM manages the underlying connection
	// pool, which is closed during a graceful process exit.
	db, err := database.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	// Keep the schema and protected system topics ready before accepting HTTP
	// traffic. Both operations are safe to run on every server start.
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
	// Inject concrete infrastructure at the application boundary. Handlers only
	// depend on the Store interface, which keeps them easy to unit test.
	router := api.NewRouter(store.NewPostgres(db), auth.New(secret, 24*time.Hour))
	log.Printf("API listening on http://localhost:%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

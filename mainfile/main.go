package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/saumya712/taskflow/internal/db"

	"github.com/saumya712/taskflow/internal/server"
)

func main() {

	// 1️⃣ Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// 2️⃣ Read DB connection string
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN is not set")
	}

	// 3️⃣ Connect to PostgreSQL
	dbConn, err := db.NewPostgres(dsn)
	if err != nil {
		log.Fatal(err)
	}

	// 4️⃣ Create HTTP server
	router := server.New(dbConn)

	// 5️⃣ Start server
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

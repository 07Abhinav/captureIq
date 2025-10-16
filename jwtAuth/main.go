package main

import (
	"database/sql"
	// "fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var db *sql.DB
var jwtSecret []byte
func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	jwtSecret = []byte(os.Getenv("SECRET_KEY"))
	if len(jwtSecret) == 0 {
		log.Fatal("SECRET_KEY environment variable not set")
	}

	databaseUri := os.Getenv("DATABASE_URL")
	if databaseUri == "" {
		log.Fatal("DATABASE_URL environment variable not set")
	}
	db, err = sql.Open("postgres", databaseUri)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.Close()

	router := gin.Default()
	api := router.Group("/api")
	{
		api.POST("/signup", signUpHandler)
		api.POST("/login", loginHandler)
	}

	log.Println("Server starting on port 3000")
	log.Fatal(router.Run(":3000"))
}
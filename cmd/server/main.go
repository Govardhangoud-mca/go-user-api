package main

import (
	"database/sql"
	"log"

	"go-user-api/internal/routes"

	_ "github.com/lib/pq"
	"github.com/gofiber/fiber/v2"
)

func main() {
	// Connect to PostgreSQL
	db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=0808 dbname=go_user_db sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Cannot connect to DB:", err)
	}

	// Initialize Fiber app
	app := fiber.New()

	// 🔹 Register all routes here
	routes.RegisterUserRoutes(app, db)

	log.Println("Server running on http://localhost:3000")
	log.Fatal(app.Listen(":3000"))
}

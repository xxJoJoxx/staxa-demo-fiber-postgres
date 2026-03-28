package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/template/html/v2"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	if err := InitDB(dbURL); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer CloseDB()

	if err := Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	if err := Seed(); err != nil {
		log.Fatalf("Failed to seed database: %v", err)
	}

	engine := html.New("./views", ".html")

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Use(logger.New())
	app.Static("/public", "./public")

	// HTML routes
	app.Get("/", HandleListContacts)
	app.Get("/contacts/new", HandleNewContact)
	app.Post("/contacts", HandleCreateContact)
	app.Get("/contacts/:id", HandleShowContact)
	app.Get("/contacts/:id/edit", HandleEditContact)
	app.Post("/contacts/:id", HandleUpdateContact)
	app.Post("/contacts/:id/delete", HandleDeleteContact)

	// API routes
	api := app.Group("/api")
	api.Get("/contacts", HandleAPIListContacts)
	api.Post("/contacts", HandleAPICreateContact)
	api.Get("/contacts/:id", HandleAPIGetContact)
	api.Put("/contacts/:id", HandleAPIUpdateContact)
	api.Delete("/contacts/:id", HandleAPIDeleteContact)

	// Health check
	app.Get("/healthz", HandleHealthCheck)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server starting on :%s", port)
	log.Fatal(app.Listen(":" + port))
}

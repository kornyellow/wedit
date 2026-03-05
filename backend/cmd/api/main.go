package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v3"

	"github.com/kornyellow/wedit-api/internal/database"
)

func main() {
	database.ConnectDB()

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!\n")
	})

	log.Println("Starting WeEdit on port 8080...")

	err := app.Listen(":8080")
	if err != nil {
		log.Fatalf("Error starting server: $v", err)
	}
}

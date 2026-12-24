package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	app.Get("/hi/:name", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"hello": c.Params("name")})
	})

	log.Fatal(app.Listen(":3000"))
}

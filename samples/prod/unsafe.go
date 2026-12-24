package main

import (
	"strings"

	"github.com/gofiber/fiber/v3"
)

func audit(string) {}

func Unsafe(app *fiber.App) {
	// region:unsafe
	app.Get("/users/:id", func(c fiber.Ctx) error {
		id := c.Params("id") // borrowed from the request buffer

		go audit(id)                // wrong: may read the next request
		go audit(strings.Clone(id)) // right: your own copy

		return c.SendString(id)
	})
	// endregion
}

// Package respond holds the response samples.
package respond

import (
	"bufio"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
)

func Basics(app *fiber.App) {
	// region:basics
	app.Get("/text", func(c fiber.Ctx) error {
		return c.SendString("plain text")
	})
	app.Post("/things", func(c fiber.Ctx) error {
		c.Set("X-Thing", "1")
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": 1})
	})
	app.Delete("/things/:id", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	// endregion
}

func Cookies(app *fiber.App) {
	// region:cookies
	app.Get("/theme/:name", func(c fiber.Ctx) error {
		c.Cookie(&fiber.Cookie{
			Name:     "theme",
			Value:    c.Params("name"),
			Expires:  time.Now().Add(30 * 24 * time.Hour),
			HTTPOnly: true,
			Secure:   true,
			SameSite: fiber.CookieSameSiteLaxMode,
		})
		return c.SendString("was: " + c.Cookies("theme", "unset"))
	})
	// endregion
}

func Redirects(app *fiber.App) {
	// region:redirect
	app.Get("/old", func(c fiber.Ctx) error {
		return c.Redirect().Status(fiber.StatusMovedPermanently).To("/new")
	})

	// Flash message, readable on the next request only
	app.Post("/save", func(c fiber.Ctx) error {
		return c.Redirect().With("status", "Saved!").To("/done")
	})
	app.Get("/done", func(c fiber.Ctx) error {
		return c.SendString(c.Redirect().Message("status").Value)
	})
	// endregion
}

func Negotiate(app *fiber.App) {
	// region:format
	app.Get("/user", func(c fiber.Ctx) error {
		return c.Format(
			fiber.ResFmt{MediaType: "application/json", Handler: func(c fiber.Ctx) error {
				return c.JSON(fiber.Map{"name": "Ada"})
			}},
			fiber.ResFmt{MediaType: "text/html", Handler: func(c fiber.Ctx) error {
				return c.SendString("<h1>Ada</h1>")
			}},
		)
	})
	// endregion
}

func Files(app *fiber.App) {
	// region:files
	app.Get("/logo", func(c fiber.Ctx) error {
		return c.SendFile("./public/logo.svg")
	})
	app.Get("/report", func(c fiber.Ctx) error {
		return c.Download("./files/q4.pdf", "Q4 report.pdf")
	})
	// endregion
}

func Stream(app *fiber.App) {
	// region:stream
	app.Get("/export.csv", func(c fiber.Ctx) error {
		c.Type("csv")
		return c.SendStreamWriter(func(w *bufio.Writer) {
			for i := range 3 {
				fmt.Fprintf(w, "%d,row\n", i)
				if err := w.Flush(); err != nil {
					return // client went away
				}
			}
		})
	})
	// endregion
}

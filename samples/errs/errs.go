// Package errs holds the error handling samples.
package errs

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

var ErrNoRows = errors.New("no rows")

func find(id string) (string, error) {
	if id == "1" {
		return "Ada", nil
	}
	return "", ErrNoRows
}

func Return(app *fiber.App) {
	// region:return
	app.Get("/users/:id", func(c fiber.Ctx) error {
		user, err := find(c.Params("id"))
		if errors.Is(err, ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "no such user")
		}
		if err != nil {
			return err // plain errors become a 500
		}
		return c.SendString(user)
	})
	// endregion
}

// region:handler
func NewApp() *fiber.App {
	return fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code, msg := fiber.StatusInternalServerError, "something broke"

			var fe *fiber.Error
			if errors.As(err, &fe) {
				code, msg = fe.Code, fe.Message
			} else {
				slog.Error("unhandled", "path", c.Path(), "err", err)
			}
			return c.Status(code).JSON(fiber.Map{"error": msg})
		},
	})
}

// endregion

func Recover(app *fiber.App) {
	// region:recover
	app.Use(recover.New(recover.Config{EnableStackTrace: true}))

	app.Get("/boom", func(c fiber.Ctx) error {
		panic("nil map, probably") // 500, and the server lives on
	})
	// endregion
}

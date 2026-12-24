// Package views holds the template rendering sample.
package views

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/template/html/v3"
)

// region:views
//
//go:embed views
var files embed.FS

func New() (*fiber.App, error) {
	root, err := fs.Sub(files, "views")
	if err != nil {
		return nil, err
	}

	app := fiber.New(fiber.Config{
		Views:       html.NewFileSystem(http.FS(root), ".html"),
		ViewsLayout: "layouts/main",
	})

	app.Get("/", func(c fiber.Ctx) error {
		return c.Render("index", fiber.Map{
			"Title": "Fleet",
			"Ships": []string{"Rocinante", "Tachi"},
		})
	})
	return app, nil
}

// endregion

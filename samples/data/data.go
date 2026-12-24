// Package data holds the request binding and validation samples.
package data

import (
	"errors"
	"mime/multipart"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

func Body(app *fiber.App) {
	// region:body
	type NewUser struct {
		Name  string `json:"name" form:"name"`
		Email string `json:"email" form:"email"`
	}

	app.Post("/users", func(c fiber.Ctx) error {
		var in NewUser
		// Picks JSON, XML or form from the Content-Type
		if err := c.Bind().Body(&in); err != nil {
			return err
		}
		return c.Status(fiber.StatusCreated).JSON(in)
	})
	// endregion
}

func Query(app *fiber.App) {
	// region:query
	type Filter struct {
		Q     string   `query:"q"`
		Tags  []string `query:"tags"`
		Limit int      `query:"limit,default:20"`
	}

	// GET /search?q=fiber&tags=go&tags=web
	app.Get("/search", func(c fiber.Ctx) error {
		var f Filter
		if err := c.Bind().Query(&f); err != nil {
			return err
		}
		return c.JSON(f)
	})
	// endregion
}

func All(app *fiber.App) {
	// region:all
	type UpdateUser struct {
		ID     int    `uri:"id" json:"-" query:"-"`
		Name   string `json:"name"`
		DryRun bool   `query:"dry_run"`
	}

	// PUT /users/42?dry_run=true  {"name":"Ada"}
	app.Put("/users/:id", func(c fiber.Ctx) error {
		var in UpdateUser
		if err := c.Bind().All(&in); err != nil {
			return err
		}
		return c.JSON(fiber.Map{
			"id": in.ID, "name": in.Name, "dry": in.DryRun,
		})
	})
	// endregion
}

func Auto(app *fiber.App) {
	type NewUser struct {
		Age int `json:"age"`
	}
	// region:auto
	app.Post("/signup", func(c fiber.Ctx) error {
		var in NewUser
		// A body that won't parse becomes a 400, not a 500
		if err := c.Bind().WithAutoHandling().Body(&in); err != nil {
			return err
		}
		return c.JSON(in)
	})
	// endregion
}

// region:validator
type structValidator struct{ v *validator.Validate }

func (s *structValidator) Validate(out any) error {
	return s.v.Struct(out)
}

func NewApp() *fiber.App {
	return fiber.New(fiber.Config{
		StructValidator: &structValidator{v: validator.New()},
	})
}

// endregion

func Validate(app *fiber.App) {
	// region:validate
	type Signup struct {
		Name  string `json:"name"  validate:"required,min=2"`
		Email string `json:"email" validate:"required,email"`
		Age   int    `json:"age"   validate:"gte=18"`
	}

	app.Post("/signup", func(c fiber.Ctx) error {
		var in Signup
		err := c.Bind().Body(&in) // binds, then validates

		var invalid validator.ValidationErrors
		if errors.As(err, &invalid) {
			fields := fiber.Map{}
			for _, f := range invalid {
				fields[f.Field()] = f.Tag()
			}
			return c.Status(fiber.StatusUnprocessableEntity).
				JSON(fiber.Map{"invalid": fields})
		}
		if err != nil {
			return err
		}
		return c.SendStatus(fiber.StatusCreated)
	})
	// endregion
}

func Upload(app *fiber.App, saveDir string) {
	// region:upload
	type Upload struct {
		Title string                `form:"title"`
		File  *multipart.FileHeader `form:"file"`
	}

	app.Post("/upload", func(c fiber.Ctx) error {
		var in Upload
		if err := c.Bind().Form(&in); err != nil {
			return err
		}
		if in.File == nil {
			return fiber.NewError(fiber.StatusBadRequest, "file is required")
		}
		// Never build the path from in.File.Filename as sent
		return c.SaveFile(in.File, saveDir+"/upload.bin")
	})
	// endregion
}

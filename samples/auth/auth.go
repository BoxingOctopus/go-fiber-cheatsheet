// Package auth holds the authentication and session samples.
package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"time"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/gofiber/fiber/v3/middleware/keyauth"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/golang-jwt/jwt/v5"
)

func JWT(app *fiber.App, secret []byte) {
	// region:jwt
	app.Post("/login", func(c fiber.Ctx) error {
		// ...check the password first...
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "42",
			"exp": time.Now().Add(time.Hour).Unix(),
		})
		signed, err := token.SignedString(secret)
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"token": signed})
	})

	// Everything under /me needs "Authorization: Bearer <token>"
	me := app.Group("/me", jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{JWTAlg: "HS256", Key: secret},
	}))

	me.Get("/", func(c fiber.Ctx) error {
		sub, err := jwtware.FromContext(c).Claims.GetSubject()
		if err != nil {
			return fiber.ErrUnauthorized
		}
		return c.SendString("user " + sub)
	})
	// endregion
}

func APIKey(app *fiber.App, apiKey string) {
	// region:keyauth
	want := sha256.Sum256([]byte(apiKey))

	app.Use("/api", keyauth.New(keyauth.Config{
		Extractor: extractors.FromHeader("X-API-Key"),
		Validator: func(c fiber.Ctx, key string) (bool, error) {
			got := sha256.Sum256([]byte(key))
			if subtle.ConstantTimeCompare(got[:], want[:]) == 1 {
				return true, nil
			}
			return false, keyauth.ErrMissingOrMalformedAPIKey
		},
	}))
	// endregion
}

func Session(app *fiber.App) {
	// region:session
	app.Use(session.New(session.Config{
		CookieHTTPOnly: true, // both are off by default
		CookieSecure:   true,
		IdleTimeout:    30 * time.Minute,
	}))

	app.Post("/login", func(c fiber.Ctx) error {
		sess := session.FromContext(c)
		if err := sess.Regenerate(); err != nil { // stops fixation
			return err
		}
		sess.Set("user", "ada")
		return c.SendStatus(fiber.StatusNoContent) // saved for you
	})

	app.Get("/me", func(c fiber.Ctx) error {
		user, ok := session.FromContext(c).Get("user").(string)
		if !ok {
			return fiber.ErrUnauthorized
		}
		return c.SendString(user)
	})
	// endregion
}

func CSRF(app *fiber.App) {
	// region:csrf
	// No tokens: rejects unsafe cross-origin browser requests
	app.Use(csrf.NewCrossOriginProtection())
	// endregion
}

// Package middleware holds the middleware samples shown on the site.
package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cache"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/gofiber/fiber/v3/middleware/skip"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/gofiber/fiber/v3/middleware/timeout"
)

// region:custom
func Timing(log *slog.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()

		err := c.Next() // everything registered after this one

		log.Info("request",
			"method", c.Method(),
			"path", c.Path(),
			"took", time.Since(start),
		)
		return err // always hand the error back
	}
}

// endregion

func Stack(app *fiber.App) {
	// region:stack
	app.Use(requestid.New()) // first, so every log line has an ID
	app.Use(logger.New())    // sees the final status and latency
	app.Use(recover.New())   // turns panics into errors
	app.Use(helmet.New())    // security headers
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"https://app.example.com"},
	}))
	app.Use(limiter.New(limiter.Config{Max: 100}))
	app.Use(compress.New())
	// endregion
}

func Locals(app *fiber.App) {
	// region:locals
	app.Use(func(c fiber.Ctx) error {
		c.Locals("tenant", c.Get("X-Tenant", "public"))
		return c.Next()
	})

	app.Get("/whoami", func(c fiber.Ctx) error {
		tenant := fiber.Locals[string](c, "tenant") // typed read
		return c.SendString(tenant)
	})
	// endregion
}

func CORS(app *fiber.App) {
	// region:cors
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"https://app.example.com"},
		AllowMethods:     []string{"GET", "POST", "DELETE"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true, // panics if combined with origin "*"
		MaxAge:           3600,
	}))
	// endregion
}

func Limit(app *fiber.App) {
	login := func(c fiber.Ctx) error { return c.SendString("in") }
	// region:limiter
	loginLimit := limiter.New(limiter.Config{
		Max:               5,
		Expiration:        time.Minute,
		LimiterMiddleware: limiter.SlidingWindow{},
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c fiber.Ctx) error {
			return fiber.NewError(fiber.StatusTooManyRequests,
				"slow down, try again in a minute")
		},
	})

	app.Post("/login", loginLimit, login)
	// endregion
}

func Cache(app *fiber.App) {
	rates := func(c fiber.Ctx) error { return c.JSON(fiber.Map{"cad": 1.37}) }
	// region:cache
	app.Get("/rates", cache.New(cache.Config{
		Expiration: 30 * time.Second,
	}), rates)

	// X-Cache: miss, then X-Cache: hit
	// endregion
}

func Timeout(app *fiber.App) {
	// region:timeout
	app.Get("/report", timeout.New(func(c fiber.Ctx) error {
		select {
		case <-time.After(5 * time.Second): // your slow query
			return c.SendString("done")
		case <-c.Context().Done(): // stop work at the deadline
			return c.Context().Err()
		}
	}, timeout.Config{Timeout: 2 * time.Second})) // 503
	// endregion
}

func Skip(app *fiber.App) {
	// region:skip
	// Log everything except health probes
	app.Use(skip.New(logger.New(), func(c fiber.Ctx) bool {
		return c.Path() == "/livez" || c.Path() == "/readyz"
	}))
	// endregion
}

func Static(app *fiber.App) {
	// region:static
	app.Use("/assets", static.New("./public", static.Config{
		Compress: true,
		MaxAge:   3600, // seconds
	}))
	// endregion
}

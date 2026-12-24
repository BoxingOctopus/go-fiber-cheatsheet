package auth

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/storage/redis/v3"
)

func Redis(app *fiber.App) {
	// region:redis
	store := redis.New(redis.Config{Host: "localhost", Port: 6379})

	// One backend, shared by every instance of your app
	app.Use(limiter.New(limiter.Config{Max: 100, Storage: store}))
	app.Use(session.New(session.Config{Storage: store}))
	// endregion
}

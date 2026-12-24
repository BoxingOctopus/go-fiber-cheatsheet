package main

import (
	"context"
	"log"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/healthcheck"
)

func Config() *fiber.App {
	// region:config
	app := fiber.New(fiber.Config{
		AppName:      "orders",
		ReadTimeout:  10 * time.Second, // all three default to unlimited
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		BodyLimit:    1 * 1024 * 1024, // default is 4 MiB
	})
	// endregion
	return app
}

func Proxy() *fiber.App {
	// region:proxy
	app := fiber.New(fiber.Config{
		TrustProxy:         true,
		ProxyHeader:        fiber.HeaderXForwardedFor,
		EnableIPValidation: true, // one real IP, not the whole chain
		TrustProxyConfig: fiber.TrustProxyConfig{
			Proxies: []string{"10.0.0.0/8"}, // your load balancer
		},
	})
	// endregion
	return app
}

func Health(app *fiber.App) *atomic.Bool {
	// region:health
	var ready atomic.Bool

	app.Get(healthcheck.LivenessEndpoint, healthcheck.New()) // /livez
	app.Get(healthcheck.ReadinessEndpoint, healthcheck.New(  // /readyz
		healthcheck.Config{
			Probe: func(c fiber.Ctx) bool { return ready.Load() },
		},
	))

	ready.Store(true) // once the database answers
	// endregion
	return &ready
}

func TLS(app *fiber.App) error {
	// region:tls
	return app.Listen(":443", fiber.ListenConfig{
		CertFile:    "./cert.pem",
		CertKeyFile: "./key.pem",
	})
	// endregion
}

func Prefork(app *fiber.App) error {
	// region:prefork
	return app.Listen(":3000", fiber.ListenConfig{
		EnablePrefork: true, // one process per core, SO_REUSEPORT
	})
	// endregion
}

// region:shutdown
func main() {
	ctx, stop := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	app := fiber.New()

	app.Hooks().OnPreShutdown(func() error {
		log.Println("draining")
		return nil
	})
	app.Hooks().OnPostShutdown(func(err error) error {
		log.Println("closed the database, bye") // db.Close()
		return nil
	})

	err := app.Listen(":3000", fiber.ListenConfig{
		GracefulContext: ctx, // cancelled on SIGTERM
		ShutdownTimeout: 10 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
}

// endregion

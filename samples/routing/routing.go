// Package routing holds the routing samples shown on the site.
package routing

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
)

func ok(c fiber.Ctx) error { return c.SendString(c.Method() + " " + c.Path()) }

var listUsers, createUser, getUser, updateUser, deleteUser, checkout, requireAdmin = ok, ok, ok, ok, ok, ok,
	func(c fiber.Ctx) error {
		if c.Get("X-Role") != "admin" {
			return fiber.ErrForbidden
		}
		return c.Next()
	}

func Methods(app *fiber.App) {
	// region:methods
	app.Get("/users", listUsers)
	app.Post("/users", createUser)
	app.Put("/users/:id", updateUser)
	app.Delete("/users/:id", deleteUser)

	// Several methods, one handler
	app.Add([]string{"GET", "POST"}, "/checkout", checkout)

	// Every method, exact path
	app.All("/ping", func(c fiber.Ctx) error {
		return c.SendString(c.Method() + " pong")
	})
	// endregion
}

func Params(app *fiber.App) {
	// region:params
	// Named: /users/42
	app.Get("/users/:id", func(c fiber.Ctx) error {
		return c.SendString("user " + c.Params("id"))
	})

	// Optional: /files and /files/logo
	app.Get("/files/:name?", func(c fiber.Ctx) error {
		return c.SendString(c.Params("name", "index"))
	})

	// Two in one segment: /flights/YYZ-LAX
	app.Get("/flights/:from-:to", func(c fiber.Ctx) error {
		return c.SendString(c.Params("from") + " to " + c.Params("to"))
	})

	// Greedy: /assets/css/site.css gives "css/site.css"
	app.Get("/assets/*", func(c fiber.Ctx) error {
		return c.SendString(c.Params("*"))
	})
	// endregion
}

func Typed(app *fiber.App) {
	// region:typed
	app.Get("/orders/:id<int>", func(c fiber.Ctx) error {
		id := fiber.Params[int](c, "id")       // already an int
		page := fiber.Query[int](c, "page", 1) // ?page=, or 1
		full := fiber.Query[bool](c, "full")   // false if missing
		return c.JSON(fiber.Map{"id": id, "page": page, "full": full})
	})
	// endregion
}

func Constraints(app *fiber.App) {
	// region:constraints
	app.Get("/users/:id<int;min(1)>", getUser)
	app.Get("/files/:id<guid>", getUser)
	app.Get("/tags/:tag<regex(^[a-z-]+$)>", getUser)

	// GET /users/42   200
	// GET /users/0    404 (the route simply doesn't match)
	// GET /users/bob  404
	// endregion
}

func Groups(app *fiber.App) {
	// region:groups
	api := app.Group("/api")
	v1 := api.Group("/v1")

	v1.Get("/users", listUsers) // GET /api/v1/users

	// Middleware on the group covers everything below it
	admin := v1.Group("/admin", requireAdmin)
	admin.Delete("/users/:id", deleteUser)
	// endregion
}

func Chain(app *fiber.App) {
	// region:chain
	app.RouteChain("/users/:id").
		Get(getUser).
		Put(updateUser).
		Delete(deleteUser)

	app.Route("/shop", func(r fiber.Router) {
		r.Get("/cart", listUsers) // GET /shop/cart
		r.Post("/checkout", checkout)
	})
	// endregion
}

func Mount(app *fiber.App) {
	// region:mount
	billing := fiber.New()
	billing.Get("/invoices", listUsers)

	app.Use("/billing", billing) // GET /billing/invoices
	// endregion
}

func Named(app *fiber.App) {
	// region:named
	app.Get("/users/:id", getUser).Name("user.show")

	app.Post("/users", func(c fiber.Ctx) error {
		url, err := c.GetRouteURL("user.show", fiber.Map{"id": 42})
		if err != nil {
			return err
		}
		c.Location(url) // Location: /users/42
		return c.SendStatus(fiber.StatusCreated)
	})
	// endregion
}

func NetHTTP(app *fiber.App) {
	// region:nethttp
	// A standard library handler, registered as is
	app.Get("/std/:id", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("id " + r.PathValue("id")))
	})

	// Express-style, if that's where you came from
	app.Get("/express", func(req fiber.Req, res fiber.Res) error {
		return res.SendString("hi " + req.Query("name", "you"))
	})
	// endregion
}

func OrderWrong(app *fiber.App) {
	// region:order
	// Wrong: /users/me is swallowed by :id
	app.Get("/users/:id", getUser)
	app.Get("/users/me", listUsers) // never runs
	// endregion
}

func OrderRight(app *fiber.App) {
	// region:orderfix
	// Right: fixed paths first, parameters after
	app.Get("/users/me", listUsers)
	app.Get("/users/:id", getUser)
	// endregion
}

func NotFound(app *fiber.App) {
	// region:notfound
	// Last thing you register: a custom 404
	app.Use(func(c fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).
			JSON(fiber.Map{"error": "no such route"})
	})
	// endregion
}

// Reference tables for the cheat sheet. `code` is plain text (copied on click);
// `desc` is trusted, hand-written HTML. `kind` says how scripts/table-snippets.mjs compiles the
// rows: as statements, or as fields of fiber.Config / fiber.ListenConfig. 'shell' rows are skipped.

/** @typedef {{ id: string, title: string, intro?: string, kind: 'stmt' | 'config' | 'listen' | 'shell', rows: Array<[string, string]> }} Section */

/** @type {Section[]} */
export const sections = [
	{
		id: 'cli', title: 'Set Up', kind: 'shell',
		rows: [
			['go mod init example.com/app', 'Start a module. Fiber v3 needs Go 1.26 or newer.'],
			['go get github.com/gofiber/fiber/v3', 'Add Fiber. Mind the <code>/v3</code>; without it you get an old release.'],
			['go run .', 'Run it.'],
			['go install github.com/gofiber/cli/fiber@latest', 'The Fiber CLI: scaffolding, live reload and migrations.'],
			['fiber dev', 'Rebuild and restart on every save.'],
			['fiber migrate --to v3', 'Rewrite a v2 project for v3.']
		]
	},
	{
		id: 'routes', title: 'Routes', kind: 'stmt', intro: 'First match wins, in the order you register. More on the <a href="/routing">routing page</a>.',
		rows: [
			['app.Get("/users", h)', 'One method, exact path. Also answers <code>HEAD</code>.'],
			['app.Post("/users", h)', 'Same for <code>Put</code>, <code>Patch</code>, <code>Delete</code>, <code>Options</code> and friends.'],
			['app.All("/ping", h)', 'Every method, exact path.'],
			['app.Add([]string{"GET", "POST"}, "/form", h)', 'A few methods at once.'],
			['app.Get("/admin", auth, h)', 'Handlers run left to right. Each calls <code>c.Next()</code> to continue.'],
			['app.Use(mw)', 'Middleware for every request.'],
			['app.Use("/api", mw)', 'Middleware for <code>/api</code> and everything under it, but not <code>/apiv2</code>.'],
			['app.Use("/shop", shopApp)', 'Mount another <code>*fiber.App</code>.'],
			['app.Group("/api", auth)', 'Shared prefix, and middleware if you want it.'],
			['app.Get("/users/:id", h).Name("user")', 'Name a route so you can build its URL later.']
		]
	},
	{
		id: 'read', title: 'Read the Request', kind: 'stmt',
		rows: [
			['c.Params("id")', 'Path parameter, as a string. Second argument is a default.'],
			['fiber.Params[int](c, "id")', 'Path parameter, converted. Zero value if it won’t convert.'],
			['c.Query("q", "none")', 'Query string value, with a default.'],
			['fiber.Query[int](c, "page", 1)', 'Query string value, converted, with a default.'],
			['c.Queries()', 'The whole query string as <code>map[string]string</code>.'],
			['c.Get("X-Token")', 'Request header. Case doesn’t matter.'],
			['c.Bearer()', 'Token from <code>Authorization: Bearer …</code>'],
			['c.Cookies("theme", "dark")', 'Cookie value, with a default.'],
			['c.Body()', 'Raw body as <code>[]byte</code>, decompressed.'],
			['c.FormValue("email")', 'One form field. Checks the query string first.'],
			['c.FormFile("avatar")', 'One uploaded file.'],
			['c.Method()', '<code>GET</code>, <code>POST</code>…'],
			['c.Path()', 'Path only. <code>c.OriginalURL()</code> adds the query string.'],
			['c.IP()', 'Client address. Behind a proxy, <a href="/production#proxy">configure it first</a>.'],
			['c.Hostname()', 'Host without the port. <code>c.Host()</code> keeps the port.'],
			['c.Accepts("json", "html")', 'Best match for the <code>Accept</code> header.']
		]
	},
	{
		id: 'bind', title: 'Bind to a Struct', kind: 'stmt', intro: 'Every call returns an error. Check it. More on <a href="/data">data &amp; errors</a>.',
		rows: [
			['c.Bind().Body(&in)', 'JSON, XML or form, chosen by <code>Content-Type</code>.'],
			['c.Bind().JSON(&in)', 'JSON only. Tag: <code>json</code>'],
			['c.Bind().Form(&in)', 'URL-encoded or multipart, files included. Tag: <code>form</code>'],
			['c.Bind().Query(&in)', 'Query string. Tag: <code>query</code>'],
			['c.Bind().URI(&in)', 'Path parameters. Tag: <code>uri</code>'],
			['c.Bind().Header(&in)', 'Request headers. Tag: <code>header</code>'],
			['c.Bind().Cookie(&in)', 'Cookies. Tag: <code>cookie</code>'],
			['c.Bind().All(&in)', 'All of them. Path beats body beats query beats headers beats cookies.'],
			['c.Bind().WithAutoHandling().Body(&in)', 'Same, but a bad request becomes a <code>400</code> by itself.']
		]
	},
	{
		id: 'send', title: 'Send a Response', kind: 'stmt',
		rows: [
			['c.JSON(fiber.Map{"ok": true})', 'JSON. Structs, slices and maps all work.'],
			['c.SendString("hi")', 'Plain text.'],
			['c.Status(201).JSON(out)', 'Set the status, keep chaining.'],
			['c.SendStatus(404)', 'Status plus its standard text. For <code>204</code>, no body.'],
			['c.Set("X-Total", "42")', 'Response header.'],
			['c.Type("html")', 'Set <code>Content-Type</code> from a file extension.'],
			['c.SendFile("./logo.svg")', 'A file from disk.'],
			['c.Download("./q4.pdf", "Q4.pdf")', 'A file, as a download with that name.'],
			['c.SendStream(reader)', 'Anything that is an <code>io.Reader</code>.'],
			['c.Render("index", fiber.Map{"Title": "Hi"})', 'An HTML template.'],
			['c.Redirect().To("/login")', 'Redirect with <code>303 See Other</code>.'],
			['c.Redirect().Back("/")', 'Back where they came from, or to the fallback.'],
			['c.Cookie(&fiber.Cookie{Name: "a", Value: "1"})', 'Set a cookie.'],
			['c.ClearCookie("a")', 'Expire a cookie.']
		]
	},
	{
		id: 'flow', title: 'Flow, Errors, and State', kind: 'stmt',
		rows: [
			['c.Next()', 'Run the next handler. Skip it and the chain stops here.'],
			['c.Locals("user", u)', 'Stash a value for later handlers in this request.'],
			['fiber.Locals[string](c, "user")', 'Read it back with a type.'],
			['fiber.NewError(404, "no such user")', 'An error with a status. Return it.'],
			['c.Context()', 'The request’s <code>context.Context</code>, for database calls and the like.'],
			['c.GetRouteURL("user", fiber.Map{"id": 1})', 'Build a URL from a route name.'],
			['app.State().Set("db", db)', 'App-wide values.'],
			['fiber.GetState[string](app.State(), "db")', 'Read one back with a type.']
		]
	},
	{
		id: 'config', title: 'App Config', kind: 'config', intro: 'Fields of <code>fiber.Config</code>, passed to <code>fiber.New</code>.',
		rows: [
			['AppName: "orders"', 'Shown in the startup banner.'],
			['ErrorHandler: onError', 'Turns every returned error into a response.'],
			['StructValidator: validator', 'Runs after every bind into a struct.'],
			['BodyLimit: 10 * 1024 * 1024', 'Biggest body accepted. Default 4 MiB.'],
			['ReadTimeout: 10 * time.Second', 'Default is no limit. Set it.'],
			['WriteTimeout: 30 * time.Second', 'Also no limit by default.'],
			['IdleTimeout: 60 * time.Second', 'How long an idle keep-alive connection may sit.'],
			['StrictRouting: true', 'Treat <code>/foo</code> and <code>/foo/</code> as different.'],
			['CaseSensitive: true', 'Treat <code>/Foo</code> and <code>/foo</code> as different.'],
			['Immutable: true', 'Context values stay valid after the handler, at some cost in speed.'],
			['JSONEncoder: json.Marshal', 'Swap in a faster JSON library.'],
			['TrustProxy: true', 'Believe <code>X-Forwarded-*</code> from proxies you list.'],
			['Views: engine', 'Template engine for <code>c.Render</code>.']
		]
	},
	{
		id: 'listen', title: 'Listen Config', kind: 'listen', intro: 'Fields of <code>fiber.ListenConfig</code>, passed to <code>app.Listen</code>.',
		rows: [
			['GracefulContext: ctx', 'Shut down cleanly when this context is cancelled.'],
			['ShutdownTimeout: 10 * time.Second', 'How long to wait for requests in flight.'],
			['CertFile: "cert.pem"', 'TLS, together with <code>CertKeyFile</code>.'],
			['EnablePrefork: true', 'One process per CPU core.'],
			['EnablePrintRoutes: true', 'Print the route table at startup.'],
			['DisableStartupMessage: true', 'No banner.']
		]
	}
];

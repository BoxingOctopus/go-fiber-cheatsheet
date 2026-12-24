// v2 to v3 changes. Each row is [before, after, note]. Notes are trusted, hand-written HTML.
/** @type {Array<{ id: string, title: string, rows: Array<[string, string, string]> }>} */
export const changes = [
	{
		id: 'handlers', title: 'Handlers & Context',
		rows: [
			['func(c *fiber.Ctx) error', 'func(c fiber.Ctx) error', 'It’s an interface now. Drop the star.'],
			['c.UserContext()', 'c.Context()', 'A standard <code>context.Context</code>. For fasthttp’s own, use <code>c.RequestCtx()</code>.'],
			['c.SetUserContext(ctx)', 'c.SetContext(ctx)', ''],
			['c.ParamsInt("id")', 'fiber.Params[int](c, "id")', 'No error returned; you get the default or zero.'],
			['c.QueryInt("page", 1)', 'fiber.Query[int](c, "page", 1)', 'Same for <code>QueryBool</code> and <code>QueryFloat</code>.'],
			['c.Bind(fiber.Map{…})', 'c.ViewBind(fiber.Map{…})', '<code>Bind</code> means request data now.']
		]
	},
	{
		id: 'parsers', title: 'Parsers Become Bind',
		rows: [
			['c.BodyParser(&in)', 'c.Bind().Body(&in)', ''],
			['c.QueryParser(&in)', 'c.Bind().Query(&in)', ''],
			['c.ParamsParser(&in)', 'c.Bind().URI(&in)', 'The tag changes from <code>params</code> to <code>uri</code>.'],
			['c.CookieParser(&in)', 'c.Bind().Cookie(&in)', ''],
			['c.ReqHeaderParser(&in)', 'c.Bind().Header(&in)', 'The tag changes from <code>reqHeader</code> to <code>header</code>.']
		]
	},
	{
		id: 'redirects', title: 'Redirects',
		rows: [
			['c.Redirect("/new")', 'c.Redirect().To("/new")', 'The default is <code>303</code> now, not <code>302</code>.'],
			['c.Redirect("/new", 301)', 'c.Redirect().Status(301).To("/new")', ''],
			['c.RedirectBack("/")', 'c.Redirect().Back("/")', ''],
			['c.RedirectToRoute("user", m)', 'c.Redirect().Route("user", cfg)', 'Takes a <code>fiber.RedirectConfig</code>.']
		]
	},
	{
		id: 'app', title: 'App & Startup',
		rows: [
			['app.Static("/", "./public")', 'app.Use("/", static.New("./public"))', 'Now a middleware package.'],
			['app.Mount("/api", sub)', 'app.Use("/api", sub)', ''],
			['app.Add("GET", "/x", h)', 'app.Add([]string{"GET"}, "/x", h)', 'Takes a slice.'],
			['app.ListenTLS(":443", cert, key)', 'app.Listen(":443", fiber.ListenConfig{…})', 'Set <code>CertFile</code> and <code>CertKeyFile</code>.'],
			['fiber.Config{Prefork: true}', 'fiber.ListenConfig{EnablePrefork: true}', 'Startup options moved to <code>Listen</code>.'],
			['app.Test(req, 5000)', 'app.Test(req, fiber.TestConfig{…})', '<code>Timeout</code> is a <code>time.Duration</code>.'],
			['EnableTrustedProxyCheck: true', 'TrustProxy: true', 'The list moves to <code>TrustProxyConfig.Proxies</code>.']
		]
	},
	{
		id: 'middleware', title: 'Middleware',
		rows: [
			['c.Locals("requestid")', 'requestid.FromContext(c)', 'String keys are gone. Each package has its own getter.'],
			['c.Locals("csrf")', 'csrf.TokenFromContext(c)', ''],
			['AllowOrigins: "a, b"', 'AllowOrigins: []string{"a", "b"}', 'CORS lists are slices.'],
			['store.Get(c)', 'session.FromContext(c)', 'With <code>app.Use(session.New())</code>, which saves for you.'],
			['middleware/filesystem', 'middleware/static', 'Merged into one.'],
			['middleware/monitor', 'contrib/v3/monitor', 'Moved to contrib.'],
			['gofiber/contrib/jwt', 'gofiber/contrib/v3/jwt', 'Every contrib package has a <code>/v3</code> path.']
		]
	}
];

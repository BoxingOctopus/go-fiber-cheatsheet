# Go Fiber Cheat Sheet

A static reference site for [Fiber](https://github.com/gofiber/fiber) v3, the Express-style web framework for Go:

- **Cheat Sheet** (`/`): everyday calls with a live filter and click-to-copy.
- **Routing** (`/routing`): patterns, constraints, groups, and what matches what.
- **Middleware** (`/middleware`): a step-through of the chain, a sensible stack, and every built-in package.
- **Data & Errors** (`/data`): binding, validation, uploads, responses, and error handling.
- **Recipes** (`/recipes`): REST API, tests, JWT, sessions, CSRF, WebSocket, SSE, templates, HTTP client.
- **Production** (`/production`): borrowed memory, limits, shutdown, proxies, prefork, Docker.
- **v2 to v3** (`/upgrade`): old calls next to their replacements.

The Fiber name and logo belong to the [Fiber project](https://github.com/gofiber). The logo files come from
[gofiber/docs](https://github.com/gofiber/docs) (MIT). This is an unofficial reference.

## Development

Built with SvelteKit, Flowbite Svelte, Tailwind and `@sveltejs/adapter-static`; every page is prerendered.

```bash
npm install
npm run dev      # local dev server
npm run check    # type-check
npm run samples  # compile and test the Go samples (needs Go 1.26+)
npm run build    # static output in ./build
npm run preview  # serve the build locally
```

## Code samples

The Go on the pages is real code from `samples/`, not text pasted into components. Mark a piece like this:

```go
// region:hello
app.Get("/", hello)
// endregion
```

A page then imports the file with `?raw` and pulls the piece out with `region(source, 'hello')`.

- Table snippets live in `src/lib/sections.js`. `npm run samples` generates `samples/tables` from them so `go vet`
  checks those too.
- The matching table on the routing page is `src/lib/matches.json`, checked against Fiber's own router by `TestMatchMatrix`.

When Fiber releases a new version, run `go get github.com/gofiber/fiber/v3@latest && go mod tidy` in `samples/`,
then `npm run samples`, then update `fiberVersion` in `src/lib/site.js`.

## Deploying

Import the repo into Vercel. It detects SvelteKit, runs `npm run build`, and serves the prerendered pages.

Canonical URLs, Open Graph tags, `robots.txt` and the sitemap need the site's absolute address. On Vercel it comes from
the project's production domain. Set `SITE_URL` (for example `https://fiber.example.com`) to pin a custom one.

## License

[![CC BY-NC-SA 4.0](static/cc-by-nc-sa.svg)](https://creativecommons.org/licenses/by-nc-sa/4.0/)

- **Code samples** are under the [MIT License](LICENSE-MIT), so you can paste them anywhere, work included. That means
  everything in `samples/` and every snippet shown on the pages, including the tables in `src/lib/sections.js`.
- **Everything else** (text, diagrams, design and site code) is under
  [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/); the full text is in [LICENSE](LICENSE).

The Fiber name and logo aren't covered by either, and neither is the Creative Commons badge.

[A Boxing Octopus Creative Project](https://boxingoctop.us)

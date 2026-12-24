// Package samples_test checks that the samples on the site behave the way the
// site says they do. Every claim in a comment ("404", "X-Cache: hit") is here.
package samples_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/fiber-samples/auth"
	"example.com/fiber-samples/client"
	"example.com/fiber-samples/data"
	"example.com/fiber-samples/errs"
	"example.com/fiber-samples/middleware"
	"example.com/fiber-samples/realtime"
	"example.com/fiber-samples/respond"
	"example.com/fiber-samples/routing"
	"example.com/fiber-samples/views"
	"github.com/gofiber/fiber/v3"
)

type call struct {
	method, url, body string
	header            map[string]string
}

func send(t *testing.T, app *fiber.App, c call) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(c.method, c.url, strings.NewReader(c.body))
	if c.body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range c.header {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 4 * time.Second, FailOnTimeout: true})
	if err != nil {
		t.Fatalf("%s %s: %v", c.method, c.url, err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, string(b)
}

func expect(t *testing.T, app *fiber.App, c call, status int, body string) *http.Response {
	t.Helper()
	resp, got := send(t, app, c)
	if resp.StatusCode != status {
		t.Errorf("%s %s: status %d, want %d (%s)", c.method, c.url, resp.StatusCode, status, got)
	}
	if body != "" && got != body {
		t.Errorf("%s %s: body %q, want %q", c.method, c.url, got, body)
	}
	return resp
}

func build(fns ...func(*fiber.App)) *fiber.App {
	app := fiber.New()
	for _, fn := range fns {
		fn(app)
	}
	return app
}

func get(url string) call { return call{method: "GET", url: url} }

func TestRouting(t *testing.T) {
	app := build(routing.Methods)
	expect(t, app, get("/users"), 200, "GET /users")
	expect(t, app, call{method: "PATCH", url: "/users"}, 405, "")
	expect(t, app, call{method: "POST", url: "/checkout"}, 200, "")
	expect(t, app, call{method: "DELETE", url: "/ping"}, 200, "DELETE pong")
	expect(t, app, get("/ping/x"), 404, "")

	app = build(routing.Params)
	expect(t, app, get("/users/42"), 200, "user 42")
	expect(t, app, get("/files"), 200, "index")
	expect(t, app, get("/files/logo"), 200, "logo")
	expect(t, app, get("/flights/YYZ-LAX"), 200, "YYZ to LAX")
	expect(t, app, get("/assets/css/site.css"), 200, "css/site.css")

	app = build(routing.Typed)
	expect(t, app, get("/orders/7?full=true"), 200, `{"full":true,"id":7,"page":1}`)
	expect(t, app, get("/orders/x"), 404, "")

	app = build(routing.Constraints)
	expect(t, app, get("/users/42"), 200, "")
	expect(t, app, get("/users/0"), 404, "")
	expect(t, app, get("/users/bob"), 404, "")
	expect(t, app, get("/tags/go-web"), 200, "")
	expect(t, app, get("/tags/go1"), 404, "")

	app = build(routing.Groups)
	expect(t, app, get("/api/v1/users"), 200, "")
	expect(t, app, call{method: "DELETE", url: "/api/v1/admin/users/1"}, 403, "")
	expect(t, app, call{method: "DELETE", url: "/api/v1/admin/users/1", header: map[string]string{"X-Role": "admin"}}, 200, "")

	app = build(routing.Chain, routing.Mount, routing.NetHTTP, routing.NotFound)
	expect(t, app, call{method: "PUT", url: "/users/1"}, 200, "")
	expect(t, app, get("/shop/cart"), 200, "")
	expect(t, app, get("/billing/invoices"), 200, "")
	expect(t, app, get("/std/9"), 200, "id 9")
	expect(t, app, get("/express?name=Ada"), 200, "hi Ada")
	expect(t, app, get("/nope"), 404, `{"error":"no such route"}`)

	resp := expect(t, build(routing.Named), call{method: "POST", url: "/users"}, 201, "")
	if loc := resp.Header.Get("Location"); loc != "/users/42" {
		t.Errorf("Location %q", loc)
	}
}

func TestMiddleware(t *testing.T) {
	var log bytes.Buffer
	app := fiber.New()
	app.Use(middleware.Timing(slog.New(slog.NewTextHandler(&log, nil))))
	middleware.Stack(app)
	middleware.Locals(app)
	resp := expect(t, app, call{method: "GET", url: "/whoami", header: map[string]string{"X-Tenant": "acme"}}, 200, "acme")
	if resp.Header.Get("X-Request-Id") == "" || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("stack headers missing", resp.Header)
	}
	if !strings.Contains(log.String(), "path=/whoami") {
		t.Error("timing middleware logged nothing")
	}

	app = build(middleware.Limit)
	for range 5 {
		expect(t, app, call{method: "POST", url: "/login"}, 200, "in")
	}
	expect(t, app, call{method: "POST", url: "/login"}, 429, "slow down, try again in a minute")

	app = build(middleware.Cache)
	for _, want := range []string{"miss", "hit"} {
		if got := expect(t, app, get("/rates"), 200, "").Header.Get("X-Cache"); got != want {
			t.Errorf("X-Cache %q, want %q", got, want)
		}
	}

	app = build(middleware.CORS)
	pre := call{method: "OPTIONS", url: "/x", header: map[string]string{
		"Origin": "https://app.example.com", "Access-Control-Request-Method": "POST"}}
	if got := expect(t, app, pre, 204, "").Header.Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
		t.Errorf("CORS origin %q", got)
	}
	build(middleware.Skip, middleware.Static)
}

func TestTimeout(t *testing.T) {
	expect(t, build(middleware.Timeout), get("/report"), 503, "")
}

func TestData(t *testing.T) {
	app := build(data.Body, data.Query, data.All, data.Auto)
	expect(t, app, call{method: "POST", url: "/users", body: `{"name":"Ada","email":"a@b.c"}`}, 201, `{"name":"Ada","email":"a@b.c"}`)
	expect(t, app, call{method: "POST", url: "/users", body: "name=Ada", header: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}}, 201, `{"name":"Ada","email":""}`)
	expect(t, app, get("/search?q=fiber&tags=go&tags=web"), 200, `{"Q":"fiber","Tags":["go","web"],"Limit":20}`)
	expect(t, app, call{method: "PUT", url: "/users/42?dry_run=true", body: `{"name":"Ada"}`}, 200, `{"dry":true,"id":42,"name":"Ada"}`)
	expect(t, app, call{method: "POST", url: "/signup", body: `{`}, 400, "")
	// Without auto handling the same mistake is a 500.
	expect(t, app, call{method: "POST", url: "/users", body: `{`}, 500, "")

	app = data.NewApp()
	data.Validate(app)
	expect(t, app, call{method: "POST", url: "/signup", body: `{"name":"Ada","email":"nope","age":12}`}, 422, `{"invalid":{"Age":"gte","Email":"email"}}`)
	expect(t, app, call{method: "POST", url: "/signup", body: `{"name":"Ada","email":"a@b.co","age":36}`}, 201, "")
}

func TestUpload(t *testing.T) {
	dir := t.TempDir()
	app := fiber.New()
	data.Upload(app, dir)

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("file", "../../evil.txt")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(part, "hello")
	w.Close()

	req := httptest.NewRequest("POST", "/upload", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if got, _ := os.ReadFile(filepath.Join(dir, "upload.bin")); resp.StatusCode != 200 || string(got) != "hello" {
		t.Errorf("status %d, file %q", resp.StatusCode, got)
	}
}

func TestErrors(t *testing.T) {
	app := errs.NewApp()
	errs.Recover(app)
	errs.Return(app)
	expect(t, app, get("/users/1"), 200, "Ada")
	expect(t, app, get("/users/2"), 404, `{"error":"no such user"}`)
	expect(t, app, get("/boom"), 500, `{"error":"something broke"}`)
	expect(t, app, get("/nothing"), 404, "")
}

func TestRespond(t *testing.T) {
	app := build(respond.Basics, respond.Cookies, respond.Redirects, respond.Negotiate, respond.Files, respond.Stream)
	expect(t, app, call{method: "POST", url: "/things"}, 201, `{"id":1}`)
	expect(t, app, call{method: "DELETE", url: "/things/1"}, 204, "")
	if got := expect(t, app, get("/theme/dark"), 200, "was: unset").Header.Get("Set-Cookie"); !strings.Contains(got, "HttpOnly") {
		t.Errorf("cookie %q", got)
	}
	expect(t, app, get("/old"), 301, "")
	expect(t, app, call{method: "GET", url: "/user", header: map[string]string{"Accept": "text/html"}}, 200, "<h1>Ada</h1>")
	expect(t, app, call{method: "GET", url: "/user", header: map[string]string{"Accept": "application/json"}}, 200, `{"name":"Ada"}`)
	expect(t, app, get("/export.csv"), 200, "0,row\n1,row\n2,row\n")

	saved := expect(t, app, call{method: "POST", url: "/save"}, 303, "")
	flash := strings.SplitN(saved.Header.Get("Set-Cookie"), ";", 2)[0]
	expect(t, app, call{method: "GET", url: "/done", header: map[string]string{"Cookie": flash}}, 200, "Saved!")
}

func TestAuth(t *testing.T) {
	app := fiber.New()
	auth.JWT(app, []byte("a-32-byte-secret-for-the-samples"))
	_, body := send(t, app, call{method: "POST", url: "/login"})
	var out struct{ Token string }
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	expect(t, app, call{method: "GET", url: "/me", header: map[string]string{"Authorization": "Bearer " + out.Token}}, 200, "user 42")
	expect(t, app, call{method: "GET", url: "/me", header: map[string]string{"Authorization": "Bearer x.y.z"}}, 401, "")
	expect(t, app, get("/me"), 400, "")

	app = fiber.New()
	auth.APIKey(app, "s3cret")
	app.Get("/api/x", func(c fiber.Ctx) error { return c.SendString("in") })
	expect(t, app, call{method: "GET", url: "/api/x", header: map[string]string{"X-API-Key": "s3cret"}}, 200, "in")
	expect(t, app, call{method: "GET", url: "/api/x", header: map[string]string{"X-API-Key": "nope"}}, 401, "")

	app = build(auth.Session)
	cookie := strings.SplitN(expect(t, app, call{method: "POST", url: "/login"}, 204, "").Header.Get("Set-Cookie"), ";", 2)[0]
	expect(t, app, call{method: "GET", url: "/me", header: map[string]string{"Cookie": cookie}}, 200, "ada")
	expect(t, app, get("/me"), 401, "")

	app = build(auth.CSRF)
	app.Post("/x", func(c fiber.Ctx) error { return c.SendString("ok") })
	expect(t, app, call{method: "POST", url: "/x", header: map[string]string{"Sec-Fetch-Site": "cross-site"}}, 403, "")
	expect(t, app, call{method: "POST", url: "/x", header: map[string]string{"Sec-Fetch-Site": "same-origin"}}, 200, "ok")
}

func TestViews(t *testing.T) {
	app, err := views.New()
	if err != nil {
		t.Fatal(err)
	}
	_, body := send(t, app, get("/"))
	if !strings.Contains(body, "<title>Fleet</title>") || !strings.Contains(body, "<li>Rocinante</li>") {
		t.Errorf("rendered %q", body)
	}
}

// serve starts app on a free port, for the samples that need a real connection.
func serve(t *testing.T, app *fiber.App) string {
	t.Helper()
	addr := make(chan string, 1)
	app.Hooks().OnListen(func(d fiber.ListenData) error {
		addr <- "http://127.0.0.1:" + d.Port
		return nil
	})
	go app.Listen("127.0.0.1:0", fiber.ListenConfig{DisableStartupMessage: true})
	t.Cleanup(func() { app.ShutdownWithTimeout(time.Second) })
	select {
	case a := <-addr:
		return a
	case <-time.After(5 * time.Second):
		t.Fatal("server did not start")
		return ""
	}
}

func TestClient(t *testing.T) {
	app := fiber.New()
	app.Get("/repos/gofiber/fiber", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"name": "fiber", "stargazers_count": 7})
	})
	app.Post("/users", func(c fiber.Ctx) error {
		if string(c.Body()) != `{"name":"Ada"}` || c.Bearer() != "t0ken" {
			return fiber.ErrBadRequest
		}
		return c.SendStatus(201)
	})
	url := serve(t, app)
	if repo, err := client.Fetch(url); err != nil || repo.Stars != 7 {
		t.Errorf("Fetch: %+v, %v", repo, err)
	}
	if code, err := client.Send(url + "/users"); err != nil || code != 201 {
		t.Errorf("Send: %d, %v", code, err)
	}
}

func TestRealtime(t *testing.T) {
	url := serve(t, build(realtime.Echo, realtime.Events))

	resp, err := http.Get(url + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		if sc.Text() == "event: tick" {
			break
		}
	}
	if sc.Text() != "event: tick" {
		t.Error("no tick event")
	}

	// A plain GET on a WebSocket route is told to upgrade.
	plain, err := http.Get(url + "/ws/lobby")
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Body.Close()
	if plain.StatusCode != 426 {
		t.Errorf("plain GET on /ws: %d", plain.StatusCode)
	}
}

// TestMatchMatrix checks the pattern table on the routing page against Fiber's router.
func TestMatchMatrix(t *testing.T) {
	raw, err := os.ReadFile("../src/lib/matches.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		URLs []string `json:"urls"`
		Rows []struct {
			Pattern string `json:"pattern"`
			Match   []bool `json:"match"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	for _, row := range m.Rows {
		for i, url := range m.URLs {
			if got := fiber.RoutePatternMatch(url, row.Pattern); got != row.Match[i] {
				t.Errorf("%s on %s: Fiber says %v, the table says %v", row.Pattern, url, got, row.Match[i])
			}
		}
	}
}

package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestTodos(t *testing.T) {
	app := NewApp()

	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"create", "POST", "/todos", `{"title":"ship it"}`, 201},
		{"no title", "POST", "/todos", `{}`, 400},
		{"bad json", "POST", "/todos", `{`, 400},
		{"get", "GET", "/todos/1", "", 200},
		{"missing", "GET", "/todos/99", "", 404},
		{"not an int", "GET", "/todos/abc", "", 404},
		{"delete", "DELETE", "/todos/1", "", 204},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path,
				strings.NewReader(tt.body))
			req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)

			resp, err := app.Test(req) // no port, no server
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.want {
				t.Errorf("got %d, want %d", resp.StatusCode, tt.want)
			}
		})
	}
}

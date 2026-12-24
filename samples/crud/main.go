package main

import (
	"log"
	"sync"

	"github.com/gofiber/fiber/v3"
)

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Store is an in-memory stand-in for your database.
type Store struct {
	mu    sync.RWMutex
	next  int
	todos map[int]Todo
}

func NewApp() *fiber.App {
	app := fiber.New()
	s := &Store{next: 1, todos: map[int]Todo{}}

	todos := app.Group("/todos")
	todos.Get("/", s.list)
	todos.Post("/", s.create)
	todos.Get("/:id<int>", s.get)
	todos.Delete("/:id<int>", s.remove)

	return app
}

func (s *Store) list(c fiber.Ctx) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Todo, 0, len(s.todos))
	for id := 1; id < s.next; id++ {
		if t, ok := s.todos[id]; ok {
			out = append(out, t)
		}
	}
	return c.JSON(out)
}

func (s *Store) create(c fiber.Ctx) error {
	var t Todo
	if err := c.Bind().WithAutoHandling().JSON(&t); err != nil {
		return err
	}
	if t.Title == "" {
		return fiber.NewError(fiber.StatusBadRequest, "title is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	t.ID = s.next
	s.next++
	s.todos[t.ID] = t
	return c.Status(fiber.StatusCreated).JSON(t)
}

func (s *Store) get(c fiber.Ctx) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.todos[fiber.Params[int](c, "id")]
	if !ok {
		return fiber.ErrNotFound
	}
	return c.JSON(t)
}

func (s *Store) remove(c fiber.Ctx) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.todos, fiber.Params[int](c, "id"))
	return c.SendStatus(fiber.StatusNoContent)
}

func main() {
	log.Fatal(NewApp().Listen(":3000"))
}

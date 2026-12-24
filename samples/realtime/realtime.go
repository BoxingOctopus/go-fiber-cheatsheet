// Package realtime holds the WebSocket and SSE samples.
package realtime

import (
	"time"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/sse"
)

func Echo(app *fiber.App) {
	// region:ws
	app.Get("/ws/:room", websocket.New(func(conn *websocket.Conn) {
		defer conn.Close()
		room := conn.Params("room")

		for {
			kind, msg, err := conn.ReadMessage()
			if err != nil {
				return // closed
			}
			reply := append([]byte(room+": "), msg...)
			if err := conn.WriteMessage(kind, reply); err != nil {
				return
			}
		}
	}, websocket.Config{
		Origins: []string{"https://app.example.com"}, // empty allows all
	}))
	// endregion
}

func Events(app *fiber.App) {
	// region:sse
	app.Get("/events", sse.New(sse.Config{
		Handler: func(c fiber.Ctx, stream *sse.Stream) error {
			tick := time.NewTicker(time.Second)
			defer tick.Stop()

			for {
				select {
				case t := <-tick.C:
					err := stream.Event(sse.Event{
						Name: "tick",
						Data: fiber.Map{"at": t.Unix()},
					})
					if err != nil {
						return err
					}
				case <-stream.Done(): // browser left
					return stream.Err()
				}
			}
		},
	}))
	// endregion
}

package main

import (
	"log"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	InitialiseRedis()
	log.Println("Redis has been initialised")

	app := fiber.New()
	app.Use(cors.New())

	requireUpgrade := func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	}

	ws := app.Group("/ws")
	ws.Get("/heartbeat", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":           "Running",
			"redis_connection": RedisConnected(),
		})
	})

	ws.Use("/format", requireUpgrade)
	ws.Use("/compile", requireUpgrade)
	ws.Get("/format", websocket.New(fileFormatterController()))
	ws.Get("/compile", websocket.New(compilerController()))

	log.Println("App is listening on port:", wsPort)
	if err := app.Listen(":" + wsPort); err != nil {
		log.Fatal("Server stopped: ", err)
	}
}

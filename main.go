package main

import (
	"github.com/gofiber/fiber/v2"
	routeV1 "github.com/tivakorn/golang-poc-websocket/routes/v1"
	routeV2 "github.com/tivakorn/golang-poc-websocket/routes/v2"
)

func main() {

	app := fiber.New()

	routeV1.StickerRoutes(app)

	routeV2.StickerRoutes(app)

	app.Listen(":3000")
}

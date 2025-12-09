package v1

import (
	"github.com/gofiber/fiber/v2"
	controllers "github.com/tivakorn/golang-poc-websocket/controllers/v1"
)

func StickerRoutes(app fiber.Router) {

	routes := app.Group("/v1/sticker")

	routes.Get("/", controllers.StickerController)
}

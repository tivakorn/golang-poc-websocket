package v2

import (
	"github.com/gofiber/fiber/v2"
	controllers "github.com/tivakorn/golang-poc-websocket/controllers/v2"
)

func StickerRoutes(app fiber.Router) {

	routes := app.Group("/v2/sticker")

	routes.Get("/", controllers.StickerController)
}

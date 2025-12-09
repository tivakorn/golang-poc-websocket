package v2

import "github.com/gofiber/fiber/v2"

func StickerController(c *fiber.Ctx) error {
	return c.SendString("Hello, World v2!")
}

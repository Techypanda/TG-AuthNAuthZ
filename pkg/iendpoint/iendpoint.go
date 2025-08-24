package iendpoint

import "github.com/gofiber/fiber/v2"

type IEndpoint interface {
	Method() string
	Path() string
	Handler() fiber.Handler
}

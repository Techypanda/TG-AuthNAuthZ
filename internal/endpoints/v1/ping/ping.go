package ping

import (
	"github.com/gofiber/fiber/v2"
	"techytechster.com/gamesauthnauthz/pkg/iendpoint"
)

type PingEndpoint struct{}

func (p *PingEndpoint) Method() string {
	return "GET"
}

func (p *PingEndpoint) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "pong",
		})
	}
}

func (p *PingEndpoint) Path() string {
	return "/api/v1/ping"
}

func New() iendpoint.IEndpoint {
	return &PingEndpoint{}
}

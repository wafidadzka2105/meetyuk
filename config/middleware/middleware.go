package middleware

import (
	"ruangrapatbe/config"

	"github.com/gofiber/fiber/v2"
)


func Middlewares(requiredRoles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "Missing Authorization header")
		}

		const prefix = "Bearer "
		if len(authHeader) <= len(prefix) || authHeader[:len(prefix)] != prefix {
			return fiber.NewError(fiber.StatusUnauthorized, "Invalid Authorization format")
		}

		token := authHeader[len(prefix):]

		dataDecode, err := Decoder(config.PublicKey, token)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "Invalid or expired token")
		}

		// Check if role is in requiredRoles
		allowed := false
		for _, role := range requiredRoles {
			if dataDecode.Role == role {
				allowed = true
				break
			}
		}

		if !allowed {
			return fiber.NewError(fiber.StatusForbidden, "Access denied for this role")
		}

		c.Locals("user_id", dataDecode.User)
		c.Locals("role", dataDecode.Role)

		return c.Next()
	}
}
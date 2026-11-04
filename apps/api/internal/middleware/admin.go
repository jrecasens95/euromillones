package middleware

import (
	"errors"
	"strings"

	"euromillones/internal/handlers"
	"euromillones/internal/repositories"
	"euromillones/internal/services"

	"github.com/gofiber/fiber/v2"
)

func RequireAdmin(auth *services.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, err := auth.CurrentUser(c.Cookies(handlers.SessionCookie))
		if errors.Is(err, repositories.ErrInvalidCredentials) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "autenticación obligatoria"})
		}
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "no se pudo validar la sesión"})
		}
		if user.Role != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "se requiere rol administrador"})
		}
		c.Locals("user", user)
		return c.Next()
	}
}

func RequireAllowedOrigin(allowedOrigins string) fiber.Handler {
	allowed := map[string]bool{}
	for _, origin := range strings.Split(allowedOrigins, ",") {
		allowed[strings.TrimSpace(origin)] = true
	}
	return func(c *fiber.Ctx) error {
		if !allowed[c.Get(fiber.HeaderOrigin)] {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "origen no permitido"})
		}
		return c.Next()
	}
}

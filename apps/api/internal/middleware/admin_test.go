package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"euromillones/internal/repositories"
	"euromillones/internal/services"

	"github.com/gofiber/fiber/v2"
)

func TestRequireAdminRejectsRequestWithoutSession(t *testing.T) {
	app := fiber.New()
	app.Delete("/api/admin/draws/:id", RequireAdmin(services.NewAuthService(repositories.NewAuthRepository(nil))), func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	response, err := app.Test(httptest.NewRequest(http.MethodDelete, "/api/admin/draws/1", nil))
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.StatusCode, fiber.StatusUnauthorized)
	}
}

func TestRequireAllowedOriginRejectsUnknownOrigin(t *testing.T) {
	app := fiber.New()
	app.Post("/api/auth/login", RequireAllowedOrigin("https://app.example.com"), func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
	request := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	request.Header.Set(fiber.HeaderOrigin, "https://evil.example")

	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != fiber.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.StatusCode, fiber.StatusForbidden)
	}
}

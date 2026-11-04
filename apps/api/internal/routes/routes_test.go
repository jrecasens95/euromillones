package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"euromillones/internal/handlers"
	"euromillones/internal/repositories"
	"euromillones/internal/services"

	"github.com/gofiber/fiber/v2"
)

func TestDrawWritesAreNotPublic(t *testing.T) {
	app := fiber.New()
	auth := services.NewAuthService(repositories.NewAuthRepository(nil))
	Register(
		app,
		(*handlers.DrawHandler)(nil),
		(*handlers.StatsHandler)(nil),
		(*handlers.GeneratorHandler)(nil),
		(*handlers.AuthHandler)(nil),
		(*handlers.SyncHandler)(nil),
		auth,
		"http://localhost:5173",
	)

	publicResponse, err := app.Test(httptest.NewRequest(http.MethodPost, "/api/draws", nil))
	if err != nil {
		t.Fatal(err)
	}
	if publicResponse.StatusCode != fiber.StatusMethodNotAllowed {
		t.Fatalf("public POST status = %d, want %d", publicResponse.StatusCode, fiber.StatusMethodNotAllowed)
	}

	adminRequest := httptest.NewRequest(http.MethodPost, "/api/admin/draws/sync", nil)
	adminRequest.Header.Set(fiber.HeaderOrigin, "http://localhost:5173")
	adminResponse, err := app.Test(adminRequest)
	if err != nil {
		t.Fatal(err)
	}
	if adminResponse.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("admin sync status = %d, want %d", adminResponse.StatusCode, fiber.StatusUnauthorized)
	}
}

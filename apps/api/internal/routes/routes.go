package routes

import (
	"euromillones/internal/handlers"
	appmiddleware "euromillones/internal/middleware"
	"euromillones/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func Register(
	app fiber.Router,
	drawHandler *handlers.DrawHandler,
	statsHandler *handlers.StatsHandler,
	generatorHandler *handlers.GeneratorHandler,
	authHandler *handlers.AuthHandler,
	syncHandler *handlers.SyncHandler,
	authService *services.AuthService,
	allowedOrigins string,
) {
	api := app.Group("/api")

	api.Get("/draws", drawHandler.List)
	api.Get("/draws/:id", drawHandler.Find)
	api.Post("/auth/login", appmiddleware.RequireAllowedOrigin(allowedOrigins), limiter.New(limiter.Config{Max: 5}), authHandler.Login)
	api.Get("/auth/me", authHandler.Me)

	api.Get("/stats/dashboard", statsHandler.Dashboard)
	api.Get("/stats/frequencies", statsHandler.Frequencies)
	api.Get("/stats/positions", statsHandler.Positions)
	api.Get("/stats/hot-cold", statsHandler.HotCold)
	api.Get("/stats/delays", statsHandler.Delays)
	api.Get("/stats/pairs", statsHandler.Pairs)

	api.Post("/generate", generatorHandler.Generate)

	admin := api.Group("/admin", appmiddleware.RequireAdmin(authService), appmiddleware.RequireAllowedOrigin(allowedOrigins))
	admin.Post("/draws/sync", syncHandler.Sync)
	admin.Post("/draws", drawHandler.Create)
	admin.Put("/draws/:id", drawHandler.Update)
	admin.Delete("/draws/:id", drawHandler.Delete)
	admin.Post("/logout", authHandler.Logout)
}

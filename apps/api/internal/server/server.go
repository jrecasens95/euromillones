package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	healthhttp "euromillones/internal/features/health/http"
	"euromillones/internal/handlers"
	"euromillones/internal/platform/config"
	"euromillones/internal/platform/database"
	"euromillones/internal/repositories"
	"euromillones/internal/routes"
	"euromillones/internal/services"
)

func New() (*fiber.App, error) {
	db, err := database.Open(config.Current.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := repositories.SeedDraws(db, config.Current.DrawsDataDir); err != nil {
		db.Close()
		return nil, err
	}

	drawRepo := repositories.NewDrawRepository(db)
	authRepo := repositories.NewAuthRepository(db)
	if err := authRepo.EnsureAdmin(config.Current.AdminEmail, config.Current.AdminPassword); err != nil {
		db.Close()
		return nil, err
	}

	drawService := services.NewDrawService(drawRepo)
	statsService := services.NewStatsService(drawService)
	generatorService := services.NewGeneratorService(statsService)
	authService := services.NewAuthService(authRepo)
	syncService := services.NewSyncService(drawService, config.Current.LoteriasAPIKey, config.Current.LoteriasAPIURL)

	app := fiber.New()
	app.Hooks().OnShutdown(db.Close)
	app.Use(cors.New(corsConfig()))

	healthhttp.RegisterRoutes(app)
	routes.Register(
		app,
		handlers.NewDrawHandler(drawService),
		handlers.NewStatsHandler(statsService),
		handlers.NewGeneratorHandler(generatorService),
		handlers.NewAuthHandler(authService, config.Current.CookieSecure),
		handlers.NewSyncHandler(syncService),
		authService,
		config.Current.CORSAllowedOrigins,
	)

	return app, nil
}

func corsConfig() cors.Config {
	return cors.Config{
		AllowOrigins:     config.Current.CORSAllowedOrigins,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept",
		AllowCredentials: true,
	}
}

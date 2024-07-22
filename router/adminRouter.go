package router

import (
	"tbvAssistant/handlers"

	"github.com/gofiber/fiber/v2"
)

func AdminSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)

	/* ---------- Protected Routes ----- */
	// secret := os.Getenv("JWT_SECRET_KEY")
	// jwt := middlewares.NewAuthMiddleware(secret)

	// provider authentication
	// admin := app.Group("/admin")
	// admin.Post("/login", adminAuthentication.LoginAdmin)
}

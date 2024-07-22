package router

import (
	"tbvAssistant/handlers"
	incidentHandlers "tbvAssistant/handlers/customer/incident"

	"github.com/gofiber/fiber/v2"
)

func CustomerSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)

	/* ---------- Protected Routes ----- */
	// secret := os.Getenv("JWT_SECRET_KEY")
	// jwt := middlewares.NewAuthMiddleware(secret)

	customer := app.Group("/customer")

	incident := customer.Group("/incident")
	incident.Post("/add-incident", incidentHandlers.AddIncident)
}

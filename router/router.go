package router

import (
	"os"
	"tbvAssistant/handlers"
	incidentsHandlers "tbvAssistant/handlers/admin/incidents"
	textHandler "tbvAssistant/handlers/admin/textHandler"
	websiteUsersHandlers "tbvAssistant/handlers/admin/websiteusers"
	auth "tbvAssistant/handlers/customer/auth"
	incidentHandlers "tbvAssistant/handlers/customer/incident"
	"tbvAssistant/middlewares"

	"github.com/gofiber/fiber/v2"
)

func CustomerSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	// app.Get("/get-data", incidentsHandlers.UpdatePermissionsForSalesMembers)
	app.Get("/health", handlers.HealthCheck)
	app.Post("/fix-grammer", textHandler.GenerateTextHandler)
	// app.Get("/update-sheetName", incidentsHandlers.UpdateSheetsName)

	/* ---------- Protected Routes ----- */
	secret := os.Getenv("JWT_SECRET_KEY")
	jwt := middlewares.NewAuthMiddleware(secret)

	customer := app.Group("/customer")
	customer.Post("/signup", auth.SignupCustomer)
	customer.Post("/verify-otp-for-signup", auth.VerifyOtpForSignup)
	customer.Get("/get-brands-types", incidentHandlers.FetchbrandsAndTypes)

	customerAdmin := app.Group("/customerAdmin")

	customerAdmin.Post("/login", auth.LoginCustomer)
	customerAdmin.Post("/forgot-password", auth.ForgotPassword)
	customerAdmin.Post("/verify-otp", auth.VerifyOtp)
	customerAdmin.Put("/reset-password", auth.ResetPasswordAfterOtp)
	customerAdmin.Post("/resend-otp", auth.ResendOTP)

	customerAdminProfile := customerAdmin.Group("/profile")
	customerAdminProfile.Use(jwt, middlewares.Data)
	customerAdminProfile.Get("/get-customer-data", jwt, auth.FetchCustomerById)
	customerAdminProfile.Put("/change-password", jwt, auth.ChangeCustomerPassword)
	customerAdminProfile.Put("/update-customer", jwt, auth.UpdateCustomer)

	incident := customer.Group("/incidents")
	incident.Use(jwt, middlewares.Data)
	incident.Post("/add-incident", incidentHandlers.AddIncident)
	incident.Get("/get-incidents", incidentHandlers.FetchIncidentsWithPagination)

	admin := app.Group("/admin")
	admin.Get("/get-sheets-data", websiteUsersHandlers.FetchSheetsData)

	adminIncident := admin.Group("/incidents")
	adminIncident.Use(jwt, middlewares.Data)
	adminIncident.Get("/get-incidents", incidentsHandlers.FetchAdminIncidentsWithPagination)
	adminIncident.Get("/get-incident-detail", incidentsHandlers.FetchIncidentById)
	adminIncident.Put("/update-incident", incidentsHandlers.UpdateIncident)
	adminIncident.Get("/export-incidents", incidentsHandlers.ExportIncidents)

	websiteUsers := admin.Group("/websiteUsers")
	websiteUsers.Use(jwt, middlewares.Data)
	websiteUsers.Get("/get-website-users", websiteUsersHandlers.FetchWebsiteUsersWithPagination)
	websiteUsers.Delete("/delete-user", websiteUsersHandlers.DeleteUser)
	websiteUsers.Post("/add-permissions", websiteUsersHandlers.AddPermission)
	websiteUsers.Post("/add-user", websiteUsersHandlers.AddUser)
}

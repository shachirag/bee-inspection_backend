package router

import (
	"os"

	"bee_inspection/handlers"
	usersHandlers "bee_inspection/handlers/user/authentication"
	homeHandlers "bee_inspection/handlers/user/home"
	revenueCatHandlers "bee_inspection/handlers/user/revenueCat"
	"bee_inspection/middlewares"

	"github.com/gofiber/fiber/v2"
)

func CustomerSetupsRoutes(app *fiber.App) {

	app.Static("/public", "./public")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)
	app.Get("/get-postalCode", homeHandlers.GetLocationByLatLng)
	app.Get("/export", homeHandlers.ExportinspectionsByUser)

	revenueCat := app.Group("/revenueCat")
	revenueCat.Post("/webhook", revenueCatHandlers.RevenueCatWebhookHandler)

	/* ---------- Protected Routes ----- */
	secret := os.Getenv("JWT_SECRET_KEY")
	jwt := middlewares.NewAuthMiddleware(secret)

	user := app.Group("/user")
	user.Post("/login", usersHandlers.LoginUser)
	user.Post("/forgot-password", usersHandlers.ForgotPassword)
	user.Post("/verify-otp", usersHandlers.VerifyOtp)
	user.Put("/reset-password", usersHandlers.ResetPasswordAfterOtp)
	user.Post("/resend-otp", usersHandlers.ResendOTP)
	user.Post("/signup-user", usersHandlers.SignupUser)
	user.Post("/verify-otp-for-signup", usersHandlers.VerifyOtpForSignup)

	profile := user.Group("/profile")
	profile.Use(jwt, middlewares.Data)
	profile.Put("/change-password", usersHandlers.ChangeUserPassword)
	profile.Get("/get-user-data", usersHandlers.GetUserByID)
	profile.Put("/update-user-data", usersHandlers.UpdateUserData)
	profile.Delete("/delete-account", usersHandlers.DeleteAccount)

	home := user.Group("/home")
	home.Use(jwt, middlewares.Data)
	home.Post("/add-default-values", homeHandlers.AddDefaultValues)
	home.Delete("/delete-inspection", homeHandlers.DeleteInspection)
	home.Post("/add-inspection", homeHandlers.AddInspection)
	home.Get("/get-inspections", homeHandlers.FetchAdminInspectionWithPagination)
	home.Get("/get-default-Values", homeHandlers.GetDefaultValues)
	home.Get("/get-inspection-detail", homeHandlers.InspectionDetail)
	home.Post("/audio-to-text", homeHandlers.AudioToText)
	home.Post("/export-inspections", homeHandlers.Exportinspections)
}

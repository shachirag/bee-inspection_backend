package router

import (
	"os"

	"bee_inspection/handlers"
	usersHandlers "bee_inspection/handlers/user/authentication"
	"bee_inspection/middlewares"

	"github.com/gofiber/fiber/v2"
)

func CustomerSetupsRoutes(app *fiber.App) {

	app.Static("/", ".puplic")

	/* ---------- HEALTH ---------- */
	app.Get("/health", handlers.HealthCheck)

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
	user.Put("/change-password", usersHandlers.ChangeUserPassword)
	user.Post("/get-user-data", jwt, usersHandlers.GetUserByID)
	user.Post("/update-user-image", jwt, usersHandlers.UpdateImage)
	user.Put("/update-user-data", jwt, usersHandlers.UpdateUserData)
}

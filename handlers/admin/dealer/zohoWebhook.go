package dealer

import (
	"fmt"
	salesentry "tbvAssistant/dto/admin/salesEntry"

	"github.com/gofiber/fiber/v2"
)

func ZohoWebhook(c *fiber.Ctx) error {

	fmt.Println("Webhook Data Received:")
	fmt.Println(string(c.Body()))

	return c.JSON(salesentry.AddPlanFromExcelResDto{
		Status:  true,
		Message: "Successfully imported store data.",
	})
}

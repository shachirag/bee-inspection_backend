package textHandler

import (
	"tbvAssistant/utils"

	"github.com/gofiber/fiber/v2"
)

// @Summary text handler
// @Description text handler
// @Tags text handler
// @Accept application/json
//
// @Param textHandelr body Request true "text handler"
// @Produce json
// @Success 200 {object} Response
// @Router /fix-grammer [post]
func GenerateTextHandler(c *fiber.Ctx) error {

	var request Request

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(Response{
			Status:  false,
			Message: "Invalid request payload",
		})
	}

	prefix := "Please correct any spelling and grammar mistakes in the following text without explanation: "
	finalPrompt := prefix + request.Prompt

	text, err := utils.GenerateText(finalPrompt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(Response{
			Status:  false,
			Message: "internal server error" + err.Error(),
		})
	}

	return c.JSON(Response{
		Status:  true,
		Message: text,
	})
}

type Response struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type Request struct {
	Prompt string `json:"prompt"`
}

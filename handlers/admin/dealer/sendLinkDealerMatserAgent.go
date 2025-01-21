package dealer

import (
	"encoding/base64"
	"fmt"
	"os"
	"tbvAssistant/dto/admin/dealer"
	customerAuth "tbvAssistant/dto/customer/auth"
	"tbvAssistant/utils"

	"github.com/gofiber/fiber/v2"
)

// @Summary send Email link
// @Description send Email link
// @Tags admin
// @Accept multipart/form-data
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param admin body dealer.SendEmailDealerReqDto true "dealer"
// @Produce json
// @Success 200 {object} dealer.SendEmailDealerResDto
// @Router /cutomerAdmin/common/send-email-link [post]
func SendEmailLinkDealerAndMasterAgent(c *fiber.Ctx) error {
	var (
		data dealer.SendEmailDealerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: "Error parsing request body: " + err.Error(),
		})
	}

	encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
	encodedRole := base64.StdEncoding.EncodeToString([]byte(data.Role))
	emailLink := fmt.Sprintf("%s?email=%s&role=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole)

	sendErr := utils.SendInvitationUrlEmail(data.Email, emailLink)
	if sendErr != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + sendErr.Error(),
		})
	}

	return c.Status(200).JSON(dealer.SendEmailDealerResDto{
		Status:  true,
		Message: "Successfully sent email.",
	})
}

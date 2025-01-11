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
// @Success 200 {object} incident.UpdateIncidentResDto
// @Router /admin/send-email-link [post]
func SendEmailLink(c *fiber.Ctx) error {
	var (
		data dealer.SendEmailDealerReqDto
	)

	err := c.BodyParser(&data)
	if err != nil {
		return c.Status(500).JSON(dealer.SendEmailDealerResDto{
			Status:  false,
			Message: err.Error(),
		})
	}

	encodedEmail := base64.StdEncoding.EncodeToString([]byte(data.Email))
	encodedRole := base64.StdEncoding.EncodeToString([]byte(data.Role))
	emailLink := fmt.Sprintf("%s?email=%s&role=%s", os.Getenv("WEBSITE_URL"), encodedEmail, encodedRole)

	err = utils.SendInvitationUrlEmail(data.Email, emailLink)
	if err != nil {
		return c.Status(500).JSON(customerAuth.CustomerResponseDto{
			Status:  false,
			Message: "Internal server error, while sending email: " + err.Error(),
		})
	}

	return c.Status(200).JSON(dealer.SendEmailDealerResDto{
		Status:  true,
		Message: "Successfully sent email.",
	})

}

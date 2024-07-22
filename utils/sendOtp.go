package utils

import (
	"context"
	"os"
	"tbvAssistant/database"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	senderEmail = os.Getenv("SENDER_EMAIL")
	charSet     = aws.String("UTF-8")
	sender      = aws.String(senderEmail)
	subject     = aws.String("otp for user signup")
)

func SendEmailForGuardLogin(to string, name string, otp string) (*ses.SendEmailOutput, error) {
	sesClient := database.GetSesClient()

	input := &ses.SendEmailInput{
		Destination: &types.Destination{
			ToAddresses: []string{
				senderEmail,
			},
		},
		Message: &types.Message{
			Body: &types.Body{
				Html: &types.Content{
					Data:    GuardLoginOtpEmailBodyHtml(name, otp),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    GuardLoginOtpEmailBodyText(otp),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    subject,
				Charset: charSet,
			},
		},
		Source: sender,
	}

	return sesClient.SendEmail(context.Background(), input)
}

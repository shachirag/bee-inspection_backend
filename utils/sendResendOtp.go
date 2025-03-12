package utils

import (
	"bee_inspection/database"
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	subject1 = aws.String("new otp")
)

func SendEmailResendOtp(to string, name string, link string) (*ses.SendEmailOutput, error) {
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
					Data:    OtpEmailResendOtpBodyHtml(name, link),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    OtpEmailResendOtpBodyText(link),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    subject1,
				Charset: charSet,
			},
		},
		Source: sender,
	}

	return sesClient.SendEmail(context.Background(), input)
}

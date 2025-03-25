package utils

import (
	"bee_inspection/database"
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	"github.com/aws/aws-sdk-go-v2/service/ses/types"
)

var (
	subject3 = aws.String("Bee Inspection Report")
)

func SendBeeInspectionReport(to string, name string, pdfULink string) (*ses.SendEmailOutput, error) {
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
					Data:    InspectionReportBodyHtml(name, pdfULink),
					Charset: charSet,
				},
				Text: &types.Content{
					Data:    InspectionReportBodyText(),
					Charset: charSet,
				},
			},
			Subject: &types.Content{
				Data:    subject3,
				Charset: charSet,
			},
		},
		Source: sender,
	}

	return sesClient.SendEmail(context.Background(), input)
}

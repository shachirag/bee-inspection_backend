package emailService

// import (
// 	"errors"
// 	"os"

// 	"github.com/sendgrid/sendgrid-go"
// 	"github.com/sendgrid/sendgrid-go/helpers/mail"
// )

// var sendGridClient *sendgrid.Client

// func InitSendGridClient() error {
// 	apiKey := os.Getenv("SENDGRID_API_KEY")
// 	if apiKey == "" {
// 		return errors.New("SENDGRID_API_KEY is not set")
// 	}

// 	sendGridClient = sendgrid.NewSendClient(apiKey)
// 	return nil
// }

// func SendEmail(fromName, fromEmail, toName, toEmail, subject, plainTextContent, htmlContent string) error {
// 	from := mail.NewEmail(fromName, fromEmail)
// 	to := mail.NewEmail(toName, toEmail)
// 	message := mail.NewSingleEmail(from, subject, to, plainTextContent, htmlContent)
// 	_, err := sendGridClient.Send(message)
// 	return err
// }

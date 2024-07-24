package utils

import (
	"errors"
	"fmt"

	"os"

	"github.com/twilio/twilio-go"

	verify "github.com/twilio/twilio-go/rest/verify/v2"
)

func SendEmailTWilio(email string) error {

	serviceID, hasServiceId := os.LookupEnv("Twilio_service_ID")
	if !hasServiceId || StringIsEmpty(serviceID) {
		return errors.New("set Twilio_service_ID environment variable")
	}
	message_data, _ := os.LookupEnv("MESSAGE_ENV")

	if message_data != "true" {
		fmt.Println("Skipping SMS sending as MESSAGE_ENV is not 'true'")
		return nil
	}

	client := twilio.NewRestClient()

	params := &verify.CreateVerificationParams{}
	params.SetTo(email)
	params.SetChannel("sms")
	resp, err := client.VerifyV2.CreateVerification(serviceID, params)
	if err != nil {
		fmt.Println("Error sending SMS:", err)
		return nil
	} else {
		if resp.Status != nil {
			fmt.Println(*resp.Status)
		} else {
			fmt.Println(resp.Status)
		}
	}
	return nil
}

func VerifyOtpTwilio(otp string, email string) (string, error) {
	serviceID, hasServiceId := os.LookupEnv("Twilio_service_ID")
	if !hasServiceId || StringIsEmpty(serviceID) {
		return "", errors.New("set Twilio_service_ID environment variable")
	}
	client := twilio.NewRestClient()

	params := &verify.CreateVerificationCheckParams{}
	params.SetTo(email)
	params.SetCode(otp)

	resp, err := client.VerifyV2.CreateVerificationCheck(serviceID, params)
	if err != nil {
		return "", errors.New("OTP mismatch, try again" + err.Error())
	} else {
		if resp.Status != nil {
			return *resp.Status, nil
		}
	}
	return "", nil
}

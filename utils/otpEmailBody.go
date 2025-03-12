package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func OtpEmailForgotPasswordBodyText(otp string) *string {
	s := fmt.Sprintf(`## Otp for Reset Password

Please use the 6-digit OTP below to reset your password.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Bee Inspection***`, otp)

	return aws.String(s)
}

func OtpEmailForgotPasswordBodyHtml(name string, otp string) *string {
	s := `<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title></title>
    <style>
      body {
        font-family: Arial, sans-serif;
        line-height: 1.6;
        margin: 0;
        padding: 0;
      }

      table {
        width: 100%;
        max-width: 600px;
        margin: 0 auto;
      }

      th,
      td {
        padding: 10px;
        text-align: left;
        border-bottom: 1px solid #ddd;
      }

      th {
        background-color: #4caf50;
        color: white;
      }
      .custom-padding {
        padding: 10px;
      }
      @media screen and (max-width:575px) {
        .custom-padding {
            padding: 10px 0;
        }
      }
    </style>
  </head>

  <body>
    <table>
      <tr>
        <td style="border: none">
          <h2 style="margin-bottom: 0">
            Reset Your Password – Bee Inspection
          </h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" class="custom-padding">
          <p><b>Dear [User's Name],</b></p>
          <p>
            We received a request to reset your password for your BEE Inspection account. Use the OTP below to proceed:
          </p>
          <p><b>Your OTP: [OTP Code]</b></p>
          <p>This code is valid for 20 minutes. If you didn’t request a password reset, please ignore this email.</p>
        <p>For any help, reach out to us at <a href="">hellobeeinspections@gmail.com</a>.</p>
          <p>
            We’re excited to have you on board and look forward to working together!
          </p>

          <p>
            Best Regards,<br />
            <b>Bee Inspection Team</b>
          </p>
        </td>
      </tr>
      <tr>
        <td
          colspan="2"
          style="text-align: center; padding: 15px; background-color: #f4f4f4"
        >
          <p>
            This is a notification email from <b>Bee Inspection Team</b>. Please do not
            reply to this email.
          </p>
        </td>
      </tr>
    </table>
  </body>
</html>`
	s = strings.ReplaceAll(s, "[OTP Code]", otp)
	s = strings.ReplaceAll(s, "[User's Name]", name)
	str := aws.String(s)
	return str
}

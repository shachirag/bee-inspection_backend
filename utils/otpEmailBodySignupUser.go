package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func OtpEmailSignupUserBodyText(otp string) *string {
	s := fmt.Sprintf(`## Otp for New Signup

Please use the 6-digit OTP below for signup.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Bee Inspection***`, otp)

	return aws.String(s)
}

func OtpEmailSignupUserBodyHtml(name string, otp string) *string {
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
            Complete Your Signup – Bee Inspection
          </h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" class="custom-padding">
          <p><b>Dear [User's Name],</b></p>
          <p>
            Thank you for signing up with BEE Inspection! To complete your registration, please verify your account using the OTP below:
          </p>
          <p><b>Your OTP: [OTP Code]</b></p>

          <p>Once verified, your account will be fully activated.</p>
        <p>If you need any assistance, feel free to reach out to <a href="">hellobeeinspections@gmail.com</a>.</p>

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
</html>
`
	s = strings.ReplaceAll(s, "[OTP Code]", otp)
	s = strings.ReplaceAll(s, "[User's Name]", name)
	str := aws.String(s)
	return str
}

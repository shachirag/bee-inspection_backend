package utils

import (
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func OtpEmailBodyText(otp string) *string {
	s := fmt.Sprintf(`## Link for Reset Password

Please use the 6-digit OTP below to reset your password.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Meadows***`, otp)

	return aws.String(s)
}

func OtpEmailBodyHtml(name string, otp string) *string {
	s := `<!DOCTYPE html>
	<html lang="en">
	
	<head>
		<meta charset="UTF-8">
		<meta name="viewport" content="width=device-width, initial-scale=1.0">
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
				background-color: #4CAF50;
				color: white;
			}
		</style>
	</head>
	
	<body>
		<table>
			<tr>
				<th colspan="2" style="text-align: left; padding: 15px; background-color: #fff; color: white;">
					<a href="#"><img style="width: auto; height: auto;" src="[App_Url]/logo/Meadows_logo.png" alt=""></a>
				</th>
			</tr>
			<tr>
				<td style="border: none;">
					<h2>Reset Your Inspired Meadows Password</h2>
				</td>
			</tr>
			<tr>
				<td colspan="2" style="padding: 15px;">
					<p>Dear [User's Name],</p>
					<p>We hope this email finds you well. It seems you've requested a password reset for your Inspired
						Meadows account. No worries - we're here to help you get back on track.
					</p>
					<p>To reset your password, please use the One-Time Password (OTP) provided below. Enter the OTP on the
						password reset page, and you'll be guided through the process to set a new password.</p>
					<p><B>Your OTP: [Insert OTP here]</B></p>
					<p><b>Why Verify Your Email?</b> Verifying your email helps us enhance the security of your account and
						ensures
						that you receive important updates, notifications, and information about your Inspired Meadows
						experience.
					</p>
					<p><b>Important Security Note:</b>
					<ul>
						<li>This OTP is valid for a limited time. </li>
						<li>If you didn't request a password reset, please disregard this email.</li>
					</ul>
					</p>
					<p>If you continue to experience any issues or have questions, please reach out to our support team at
						<a href="">support@inspiredmeadows.com.</a></p>
					<p>Thank you for being a valued member of Inspired Meadows.<br>
					</p>
					<p>PLEASE BE ADVISED THIS EMAIL ADDRESS IS NOT MONITORED</p>
					<p>Best Regards,<br> Admin <br> Inspired Meadows Team</p>
				</td>
			</tr>

			<tr>
				<td colspan="2" style="text-align: center; padding: 15px; background-color: #f4f4f4;">
					<p>This is a notification email from <b>Inspired Meadows Team.</b> Please do not reply to this
						email.</p>
				</td>
			</tr>
			
		</table>
	</body>
	
	</html>`
	s = strings.ReplaceAll(s, "[Insert OTP here]", otp)
	s = strings.ReplaceAll(s, "[User's Name]", name)
	s = strings.ReplaceAll(s, "[App_Url]", os.Getenv("S3_BUCKET_URL"))
	str := aws.String(s)
	return str
}

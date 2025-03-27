package utils

import (
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func InspectionReportBodyText() *string {
	s := `## Bee Inspection Report

Please check your Inspection Report Below:-.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Bee Inspection***`

	return aws.String(s)
}

func InspectionReportBodyHtml(name string, pdfULink string) *string {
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
      @media screen and (max-width: 575px) {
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
            Your Bee Inspection Report – PDF Attached
          </h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" class="custom-padding">
          <p><b>Dear [User's Name],</b></p>
          <p>We hope you're doing well.</p>
          <p>
            Please find attached the <b>Bee Inspection Report</b> in PDF format. This
            report includes detailed findings from the recent inspection, along
            with key observations, recommendations, and any necessary follow-up
            actions.
          </p>
          <p><b>Attachment:</b> <a href="[PDF_ATTACHMENT]">[PDF_ATTACHMENT]</a></p>
          <p>
            If you have any questions or need further clarification, feel free
            to contact us at [Your Contact Information]. We appreciate your time
            and look forward to assisting you in the future.
          </p>
          <p>
            Best Regards,<br />
            <b>Bee Inspections</b><br />
          </p>
        </td>
      </tr>
      <tr>
        <td
          colspan="2"
          style="text-align: center; padding: 15px; background-color: #f4f4f4"
        >
          <p>
            This is a notification email from <b>Bee Inspections Team</b>. Please do
            not reply to this email.
          </p>
        </td>
      </tr>
    </table>
  </body>
</html>
`
	s = strings.ReplaceAll(s, "[User's Name]", name)
	s = strings.ReplaceAll(s, "[PDF_ATTACHMENT]", pdfULink)
	str := aws.String(s)
	return str
}

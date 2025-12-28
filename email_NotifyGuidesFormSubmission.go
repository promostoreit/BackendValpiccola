package main

import (
	"fmt"
	"os"

	"gopkg.in/gomail.v2"
)

func SendEmailToUserNotifyGuidesFormSubmission(
	email string,
) error {

	fmt.Println("Start: SendEmailToUserNotifyGuidesFormSubmission")

	password := os.Getenv("GMAIL_PASSWORD")
	from := os.Getenv("GMAIL_ADDRESS")
	to := email
	subject := "Valpiccola - Request Received"

	err := error(nil)

	cid := "valpiccolaLogo"

	body := fmt.Sprintf(`
		<body>
      <p>
				Hello,
			</p>
      <p>
				Thanks for your interest in Valpiccola.
			</p>
      <p>
				We have received your request and will get back to you as soon as possible.
			</p>
      <p>
				Have a great day!
			</p>
      <p>
				<img 
					src="cid:` + cid + `"
					alt="Valpiccola Logo" 
					style="width: 30px;"
				><br>
      	<strong>
					Valpiccola - Digital Tourism
				</strong><br>
      	<a href="mailto:info@valpiccola.com">
					info@valpiccola.com
				</a><br>
				<a tel="+393758090700">
					+39 3758090700
				</a>
			</p>
    </body>`,
	)

	m := gomail.NewMessage()
	m.SetHeader("From", from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetHeader("Bcc", "info@valpiccola.com")
	m.SetBody("text/html", body)

	m.Embed(
		"logo.png",
		gomail.SetHeader(map[string][]string{"Content-ID": {fmt.Sprintf("<%s>", cid)}}),
	)

	d := gomail.NewDialer("smtp.gmail.com", 587, from, password)

	if err := d.DialAndSend(m); err != nil {
		fmt.Println("Error sending email: ", err.Error())
		return err
	}

	fmt.Println("End: SendEmailToUserNotifyGuidesFormSubmission")

	return err
}

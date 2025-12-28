package main

import (
	"fmt"
	"os"

	"gopkg.in/gomail.v2"
)

func SendEmailToUserNotifyLagoGardaTimetablesPurchase(
	email string,
) error {

	fmt.Println("Start: SendEmailToUserNotifyLagoGardaTimetablesPurchase")

	password := os.Getenv("GMAIL_PASSWORD")
	from := os.Getenv("GMAIL_ADDRESS")
	to := email
	subject := "Thanks for your purchase, here is your timetable"

	err := error(nil)

	cid := "valpiccolaLogo"

	body := fmt.Sprintf(`
		<body>
      <p>
				Hello,
			</p>
      <p>
				Thanks for your purchase of the Lago di Garda Timetables developed by Valpiccola.
			</p>
      <p>
				You can find the timetable attached to this email.
			</p>
			<p>
				First of all, with this purchase, you are supporting the development of our digital tourism project,
				and we are very grateful for that.
			</p>
      <p>
				Eventually, despite our attempts to provide the most accurate information,
				the timetable might change, so we recommend that you check the
				official website of the Navigazione Laghi for the most up-to-date information.
			</p>
      <p>
				Finally, we would like to remind you that the timetable is for personal use only.
			</p>
			<p>
				Many thanks again and enjoy your trip!
			</p>
			<p>
				Roberto
			</p>
			PS: Support us on <a href="https://www.instagram.com/valpiccola_/">Instagram</a> :)<br>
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

	m.Attach("lago-garda-timetables-may-2025-oct-2025.pdf")

	d := gomail.NewDialer("smtp.gmail.com", 587, from, password)

	if err := d.DialAndSend(m); err != nil {
		fmt.Println("Error sending email: ", err.Error())
		return err
	}

	fmt.Println("End: SendEmailToUserNotifyLagoGardaTimetablesPurchase")

	return err
}

package main

import (
	"fmt"
	"os"

	"gopkg.in/gomail.v2"
)

func SendEmailToUserNotifyLagoGardaCampingsPurchase(
	email string,
) error {

	fmt.Println("Start: SendEmailToUserNotifyLagoGardaCampingsPurchase")

	password := os.Getenv("GMAIL_PASSWORD")
	from := os.Getenv("GMAIL_ADDRESS")
	to := email
	subject := "Thanks for your purchase, here is your digital guide!"

	err := error(nil)

	cid := "valpiccolaLogo"

	body := fmt.Sprintf(`
	<body>
    	<p>
			Hello,
		</p>
      	<p>
			Thanks for your purchase of the guide about campings on Lake Garda!
		</p>
      	<p>
			You can find the guide at the following link:
		</p>
		<p>
			https://guide.valpiccola.com/guide/lake-garda-campings
		</p>
      	<p>
			In order to login, please use the email you used to purchase the guide.
		</p>
      	<p>
			We would like to remind you that the guide is for personal use only and cannot be shared or distributed.
		</p>
		<p>
			Many thanks again and enjoy your trip!
		</p>
		<p>
			Your Valpiccola Team
		</p>
		<p>
			PS: Support us on <a href="https://www.instagram.com/valpiccola_/">Instagram</a> :)<br>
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

	fmt.Println("End: SendEmailToUserNotifyLagoGardaCampingsPurchase")

	return err
}

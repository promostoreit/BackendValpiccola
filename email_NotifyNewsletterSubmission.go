package main

import (
	"fmt"
	"os"

	"gopkg.in/gomail.v2"
)

func SendEmailToUserNotifyNewsletterFormSubmission(
	email string,
	language string,
) error {

	fmt.Println("Start: SendEmailToUserNotifyNewsletterFormSubmission")

	password := os.Getenv("GMAIL_PASSWORD")
	from := os.Getenv("GMAIL_ADDRESS")
	to := email

	var subject,
		firstParagraph,
		secondParagraph,
		thirdParagraph,
		fourthParagraph,
		fifthParagraph,
		sixthParagraph,
		seventhParagraph string

	switch language {
	case "en":
		subject = "Valpiccola - You are on board!"
		firstParagraph = "Hello,"
		secondParagraph = "Thanks for your interest in Valpiccola. It means a lot to us!"
		thirdParagraph = "It's seems we share the same passion for Lake Maggiore and its surroundings."
		fourthParagraph = "We are going to send you our newsletter with the latest news!"
		fifthParagraph = "Will you have time to have a quick conversation with us?"
		sixthParagraph = "We would like to know more about you and your interests."
		seventhParagraph = "Have a great day!"
	case "it":
		subject = "Valpiccola - Sei a bordo!"
		firstParagraph = "Ciao,"
		secondParagraph = "Grazie per il tuo interesse in Valpiccola. Significa molto per noi!"
		thirdParagraph = "Sembra che condividiamo la stessa passione per il Lago Maggiore e i suoi dintorni."
		fourthParagraph = "Ti invieremo la nostra newsletter con le ultime novità!"
		fifthParagraph = "Avresti tempo per una breve conversazione con noi?"
		sixthParagraph = "Ci piacerebbe saperne di più su di te e sui tuoi interessi."
		seventhParagraph = "Buona giornata!"
	case "de":
		subject = "Valpiccola - Du bist an Bord!"
		firstParagraph = "Hallo,"
		secondParagraph = "Danke für dein Interesse an Valpiccola. Es bedeutet uns viel!"
		thirdParagraph = "Es scheint, dass wir die gleiche Leidenschaft für den Lago Maggiore und seine Umgebung teilen."
		fourthParagraph = "Wir werden Ihnen unseren Newsletter mit den neuesten Nachrichten senden!"
		fifthParagraph = "Hätten Sie Zeit für ein kurzes Gespräch mit uns?"
		sixthParagraph = "Wir möchten mehr über Sie und Ihre Interessen erfahren."
		seventhParagraph = "Haben Sie einen schönen Tag!"
	case "fr":
		subject = "Valpiccola - Vous êtes à bord!"
		firstParagraph = "Bonjour,"
		secondParagraph = "Merci pour votre intérêt pour Valpiccola. Cela signifie beaucoup pour nous!"
		thirdParagraph = "Il semble que nous partageons la même passion pour le lac Majeur et ses environs."
		fourthParagraph = "Nous allons vous envoyer notre newsletter avec les dernières nouvelles!"
		fifthParagraph = "Auriez-vous le temps d'avoir une conversation rapide avec nous?"
		sixthParagraph = "Nous aimerions en savoir plus sur vous et vos intérêts."
		seventhParagraph = "Passez une bonne journée!"
	default:
		subject = "Valpiccola - You are on board!"
		firstParagraph = "Hello,"
		secondParagraph = "Thanks for your interest in Valpiccola. It means a lot to us!"
		thirdParagraph = "It's seems we share the same passion for Lake Maggiore and its surroundings."
		fourthParagraph = "We are going to send you our newsletter with the latest news!"
		fifthParagraph = "Will you have time to have a quick conversation with us?"
		sixthParagraph = "We would like to know more about you and your interests."
		seventhParagraph = "Have a great day!"
	}

	err := error(nil)

	cid := "valpiccolaLogo"

	body := fmt.Sprintf(`
		<body>
      <p>
				%s
			</p>
      <p>
				%s
			</p>
      <p>
				%s
			</p>
      <p>
				%s
			</p>
      <p>
				%s
			</p>
      <p>
				%s
			</p>
      <p>
				%s
			</p>
      <p>
				<img 
					src="cid:`+cid+`"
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
		firstParagraph,
		secondParagraph,
		thirdParagraph,
		fourthParagraph,
		fifthParagraph,
		sixthParagraph,
		seventhParagraph,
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

	fmt.Println("End: SendEmailToUserNotifyNewsletterFormSubmission")

	return err
}

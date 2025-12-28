package main

import (
	"fmt"
	"time"

	"github.com/lib/pq"
)

type EventHandler func(string)

type DbListener struct {
	Listener     *pq.Listener
	EventHandler map[string]EventHandler
}

func InstanciateActivityMonitor() {

	eventHandlers := map[string]EventHandler{
		"notify_touristic_guide_submission": NotifyTouristicGuidesFormSubmission,
		"notify_newsletter_submission":      NotifyNewsletterFormSubmission,
		"notify_stripe_payment_received":    NotifyStripePaymentReceived,
	}

	listener := DbListener{}
	listener.Instantiate(eventHandlers)
	listener.Listen()
}

func (l *DbListener) Instantiate(eventHandlers map[string]EventHandler) {
	reportProblem := func(ev pq.ListenerEventType, err error) {
		if err != nil {
			SendTelegramMessage("BackendPostgresTrigger: " + "Error listening to db events")
			fmt.Println(err.Error())
		}
	}
	l.Listener = pq.NewListener(
		DbUrl,
		10*time.Second,
		time.Minute,
		reportProblem,
	)
	for eventName := range eventHandlers {
		err := l.Listener.Listen(eventName)
		if err != nil {
			SendTelegramMessage("BackendPostgresTrigger: " + "Error listening to db events")
			fmt.Println(err.Error())
		}
	}
	l.EventHandler = eventHandlers
}

func (db_listener *DbListener) Listen() {
	for {
		n := <-db_listener.Listener.Notify
		if handler, found := db_listener.EventHandler[n.Channel]; found {
			handler(n.Extra)
		} else {
			SendTelegramMessage("BackendPostgresTrigger: " + "No handler found for event: " + n.Channel)
			fmt.Printf("No handler found for event: %s\n", n.Channel)
		}
	}
}

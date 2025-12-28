package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

func NotifyTouristicGuidesFormSubmission(trigger_parameters string) {
	email := gjson.Get(trigger_parameters, "details.Details.email").String()
	SendEmailToUserNotifyGuidesFormSubmission(email)
}

func NotifyNewsletterFormSubmission(trigger_parameters string) {
	email := gjson.Get(trigger_parameters, "details.Details.email").String()
	page := gjson.Get(trigger_parameters, "details.Page").String()
	language := strings.Split(strings.Split(page, "valpiccola.com/")[1], "/")[0]
	SendEmailToUserNotifyNewsletterFormSubmission(email, language)
}

func NotifyStripePaymentReceived(trigger_parameters string) {
	fmt.Println("🔔 NotifyStripePaymentReceived function called")
	fmt.Println("⏱️ Time:", time.Now().Format(time.RFC3339))

	productID := gjson.Get(trigger_parameters, "product_id").String()
	productSlug := gjson.Get(trigger_parameters, "product_slug").String()
	productType := gjson.Get(trigger_parameters, "product_type").String()
	customerEmail := gjson.Get(trigger_parameters, "customer_email").String()
	origin := gjson.Get(trigger_parameters, "origin").String()

	fmt.Println("Product ID: ", productID)
	fmt.Println("Product Slug: ", productSlug)
	fmt.Println("Product Type: ", productType)
	fmt.Println("Customer Email: ", customerEmail)
	fmt.Println("Origin: ", origin)

	lagoMaggioreMainAttractionsIDs := []string{
		"f1db038b-5684-4187-99c5-38aec1d4b91d",
		"f1db038b-5684-4187-99c5-38aec1d4b91d_en",
		"f1db038b-5684-4187-99c5-38aec1d4b91d_de",
		"f1db038b-5684-4187-99c5-38aec1d4b91d_fr",
	}

	for _, id := range lagoMaggioreMainAttractionsIDs {
		if productID == id {
			SendEmailToUserNotifyLagoMaggioreMainAttractionsPurchase(customerEmail)
			return
		}
	}

	lagoMaggioreTimetablesIDs := []string{
		"eed9d125-83ee-4a54-8fc6-04dfca569558",
		"eed9d125-83ee-4a54-8fc6-04dfca569558_it",
		"eed9d125-83ee-4a54-8fc6-04dfca569558_de",
		"eed9d125-83ee-4a54-8fc6-04dfca569558_fr",
	}

	for _, id := range lagoMaggioreTimetablesIDs {
		if productID == id {
			SendEmailToUserNotifyLagoMaggioreTimetablesPurchase(customerEmail)
			return
		}
	}

	lagoMaggioreBeachesIDs := []string{
		"4b33b481-bd9f-472b-beb7-3427cbd2d782",
		"4b33b481-bd9f-472b-beb7-3427cbd2d782_en",
		"4b33b481-bd9f-472b-beb7-3427cbd2d782_de",
		"4b33b481-bd9f-472b-beb7-3427cbd2d782_fr",
	}

	for _, id := range lagoMaggioreBeachesIDs {
		if productID == id {
			SendEmailToUserNotifyLagoMaggioreBeachesPurchase(customerEmail)
			return
		}
	}

	lagoMaggioreCampingsIDs := []string{
		"2115f29e-e1b8-40f5-a81c-05fa527519e3",
		"2115f29e-e1b8-40f5-a81c-05fa527519e3_en",
		"2115f29e-e1b8-40f5-a81c-05fa527519e3_de",
		"2115f29e-e1b8-40f5-a81c-05fa527519e3_fr",
	}

	for _, id := range lagoMaggioreCampingsIDs {
		if productID == id {
			SendEmailToUserNotifyLagoMaggioreCampingsPurchase(customerEmail)
			return
		}
	}

	lagoMaggioreLuinoMarketIDs := []string{
		"902ed64f-cd4f-4586-96c8-d8962af91114",
		"902ed64f-cd4f-4586-96c8-d8962af91114_en",
		"902ed64f-cd4f-4586-96c8-d8962af91114_de",
		"902ed64f-cd4f-4586-96c8-d8962af91114_fr",
	}

	for _, id := range lagoMaggioreLuinoMarketIDs {
		if productID == id {
			SendEmailToUserNotifyLagoMaggioreLuinoMarketPurchase(customerEmail)
			return
		}
	}

	lagoGardaMainAttractionsIDs := []string{
		"a6b57df5-0b32-49be-9965-09034ae32b77",
		"a6b57df5-0b32-49be-9965-09034ae32b77_en",
		"a6b57df5-0b32-49be-9965-09034ae32b77_de",
		"a6b57df5-0b32-49be-9965-09034ae32b77_fr",
	}

	for _, id := range lagoGardaMainAttractionsIDs {
		if productID == id {
			SendEmailToUserNotifyLagoGardaMainAttractionsPurchase(customerEmail)
			return
		}
	}

	lagoGardaParkingGuidesIDs := []string{
		"1f3aa989-ed0b-48fa-956f-d4fc2f40e8c9",
		"1f3aa989-ed0b-48fa-956f-d4fc2f40e8c9_en",
		"1f3aa989-ed0b-48fa-956f-d4fc2f40e8c9_de",
		"1f3aa989-ed0b-48fa-956f-d4fc2f40e8c9_fr",
	}

	for _, id := range lagoGardaParkingGuidesIDs {
		if productID == id {
			SendEmailToUserNotifyLagoGardaParkingGuidesPurchase(customerEmail)
			return
		}
	}

	lagoGardaTimetablesIDs := []string{
		"11cfc804-f8d0-4838-abe2-40a269f8150f",
		"11cfc804-f8d0-4838-abe2-40a269f8150f_en",
		"11cfc804-f8d0-4838-abe2-40a269f8150f_de",
		"11cfc804-f8d0-4838-abe2-40a269f8150f_fr",
	}

	for _, id := range lagoGardaTimetablesIDs {
		if productID == id {
			SendEmailToUserNotifyLagoGardaTimetablesPurchase(customerEmail)
			return
		}
	}

	lagoGardaBeachesIDs := []string{
		"ff12c036-3c9e-42a7-90cc-411ecc72c870",
		"ff12c036-3c9e-42a7-90cc-411ecc72c870_en",
		"ff12c036-3c9e-42a7-90cc-411ecc72c870_de",
		"ff12c036-3c9e-42a7-90cc-411ecc72c870_fr",
	}

	for _, id := range lagoGardaBeachesIDs {
		if productID == id {
			SendEmailToUserNotifyLagoGardaBeachesPurchase(customerEmail)
			return
		}
	}

	lagoGardaCampingsIDs := []string{
		"8bc05430-3359-4551-b6b5-dbc698a9c4e6",
		"8bc05430-3359-4551-b6b5-dbc698a9c4e6_en",
		"8bc05430-3359-4551-b6b5-dbc698a9c4e6_de",
		"8bc05430-3359-4551-b6b5-dbc698a9c4e6_fr",
	}

	for _, id := range lagoGardaCampingsIDs {
		if productID == id {
			SendEmailToUserNotifyLagoGardaCampingsPurchase(customerEmail)
			return
		}
	}

	lagoComoVillasIDs := []string{
		"9277121d-dc00-48b1-b17a-a11181f9a317",
		"9277121d-dc00-48b1-b17a-a11181f9a317_en",
		"9277121d-dc00-48b1-b17a-a11181f9a317_de",
		"9277121d-dc00-48b1-b17a-a11181f9a317_fr",
	}

	for _, id := range lagoComoVillasIDs {
		if productID == id {
			SendEmailToUserNotifyLagoComoVillasPurchase(customerEmail)
			return
		}
	}

	lagoComoBeachesIDs := []string{
		"f0d24a16-d1db-4b88-bf41-e5469f7ffe62",
		"f0d24a16-d1db-4b88-bf41-e5469f7ffe62_en",
		"f0d24a16-d1db-4b88-bf41-e5469f7ffe62_de",
		"f0d24a16-d1db-4b88-bf41-e5469f7ffe62_fr",
	}

	for _, id := range lagoComoBeachesIDs {
		if productID == id {
			SendEmailToUserNotifyLagoComoBeachesPurchase(customerEmail)
			return
		}
	}

	lagoComoCampingsIDs := []string{
		"c112c729-9da3-4feb-9b14-2dc8296c6698",
		"c112c729-9da3-4feb-9b14-2dc8296c6698_en",
		"c112c729-9da3-4feb-9b14-2dc8296c6698_de",
		"c112c729-9da3-4feb-9b14-2dc8296c6698_fr",
	}

	for _, id := range lagoComoCampingsIDs {
		if productID == id {
			SendEmailToUserNotifyLagoComoCampingsPurchase(customerEmail)
			return
		}
	}

	veniceWhatToDoIDs := []string{
		"fd655f00-6e85-4674-b05a-87ce4b3e52bf",
		"fd655f00-6e85-4674-b05a-87ce4b3e52bf_en",
		"fd655f00-6e85-4674-b05a-87ce4b3e52bf_de",
		"fd655f00-6e85-4674-b05a-87ce4b3e52bf_fr",
		"5eecfc5a-44e2-461c-b253-ffc972121c0b",
		"dc6dd469-3592-4b0a-977f-026c7fcf2a6c",
	}

	for _, id := range veniceWhatToDoIDs {
		if productID == id {
			SendEmailToUserNotifyVeniceWhatToDoPurchase(customerEmail)
			return
		}
	}

	lakeIseoDigitalGuideIDs := []string{
		"f27ce0bd-4f2a-482c-b0b1-0b456544eddc",
		"f27ce0bd-4f2a-482c-b0b1-0b456544eddc_en",
		"f27ce0bd-4f2a-482c-b0b1-0b456544eddc_de",
		"f27ce0bd-4f2a-482c-b0b1-0b456544eddc_fr",
	}

	for _, id := range lakeIseoDigitalGuideIDs {
		if productID == id {
			SendEmailToUserNotifyLakeIseoDigitalGuidePurchase(customerEmail)
			return
		}
	}

	lakeOrtaDigitalGuideIDs := []string{
		"95ea50c8-d0e4-4c3f-9ca3-ae0c8113e513",
		"95ea50c8-d0e4-4c3f-9ca3-ae0c8113e513_en",
		"95ea50c8-d0e4-4c3f-9ca3-ae0c8113e513_de",
		"95ea50c8-d0e4-4c3f-9ca3-ae0c8113e513_fr",
	}
	for _, id := range lakeOrtaDigitalGuideIDs {
		if productID == id {
			SendEmailToUserNotifyLakeOrtaDigitalGuidePurchase(customerEmail)
			return
		}
	}

	bolognaDigitalGuideIDs := []string{
		"3bbc7bd0-3d6f-4ff6-8d72-fc9bb7b0f0b8",
		"3bbc7bd0-3d6f-4ff6-8d72-fc9bb7b0f0b8_en",
		"3bbc7bd0-3d6f-4ff6-8d72-fc9bb7b0f0b8_de",
		"3bbc7bd0-3d6f-4ff6-8d72-fc9bb7b0f0b8_fr",
	}
	for _, id := range bolognaDigitalGuideIDs {
		if productID == id {
			SendEmailToUserNotifyBolognaDigitalGuidePurchase(customerEmail)
			return
		}
	}

	parmaDigitalGuideIDs := []string{
		"3e1ad935-fc38-444f-a661-24a2803803ec",
		"3e1ad935-fc38-444f-a661-24a2803803ec_en",
		"3e1ad935-fc38-444f-a661-24a2803803ec_de",
		"3e1ad935-fc38-444f-a661-24a2803803ec_fr",
	}
	for _, id := range parmaDigitalGuideIDs {
		if productID == id {
			SendEmailToUserNotifyParmaDigitalGuidePurchase(customerEmail)
			return
		}
	}

	bergamoDigitalGuideIDs := []string{
		"870859b5-0505-4b14-81a6-c75074a69997",
		"870859b5-0505-4b14-81a6-c75074a69997_en",
		"870859b5-0505-4b14-81a6-c75074a69997_de",
		"870859b5-0505-4b14-81a6-c75074a69997_fr",
	}
	for _, id := range bergamoDigitalGuideIDs {
		if productID == id {
			SendEmailToUserNotifyBergamoDigitalGuidePurchase(customerEmail)
			return
		}
	}

	fmt.Println("Email not sent, no handler found for product ID: ", productID)
}

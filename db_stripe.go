package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/stripe/stripe-go/v79"
)

func SaveCheckoutSession(session stripe.CheckoutSession) {
	productType := session.Metadata["productType"]

	if productType == "cart" {
		SaveCartCheckoutSession(session)
	} else {
		SaveSingleProductCheckoutSession(session)
	}
}

func SaveSingleProductCheckoutSession(session stripe.CheckoutSession) {
	q := fmt.Sprintf(`
		INSERT INTO %s.stripe_payments (
			payment_id,
			origin,
			product_id,
			product_slug,
			product_type,
			amount,
			customer_email,
			status,
			cart_session_id
		) VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$9
		)
	`, os.Getenv("DB_SCHEMA"))

	_, err := Db.Exec(
		q,
		session.PaymentIntent.ID,
		session.Metadata["origin"],
		session.Metadata["productId"],
		session.Metadata["productSlug"],
		session.Metadata["productType"],
		session.AmountTotal,
		session.CustomerDetails.Email,
		"success",
		nil, // cart_session_id is NULL for single products
	)
	if err != nil {
		errorMessage := fmt.Sprintf("Error saving single product checkout session to database: %v", err)
		fmt.Fprintf(os.Stderr, errorMessage+"\n")
		LogCronExecution("StripeWebhook", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		return
	}

	fmt.Println("Successfully saved single product checkout session")
}

func SaveCartCheckoutSession(session stripe.CheckoutSession) {
	// Extract cart data from metadata
	productIdsStr := session.Metadata["productIds"]
	productSlugsStr := session.Metadata["productSlugs"]
	productPricesStr := session.Metadata["productPrices"]
	origin := session.Metadata["origin"]
	cartSessionId := session.PaymentIntent.ID // Use payment intent ID as cart session ID

	if productIdsStr == "" || productSlugsStr == "" || productPricesStr == "" {
		errorMessage := "Error: cart checkout session missing productIds, productSlugs, or productPrices in metadata"
		fmt.Fprintf(os.Stderr, errorMessage+"\n")
		LogCronExecution("StripeWebhook", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		return
	}

	// Split the comma-separated strings
	productIds := strings.Split(productIdsStr, ",")
	productSlugs := strings.Split(productSlugsStr, ",")
	productPrices := strings.Split(productPricesStr, ",")

	if len(productIds) != len(productSlugs) || len(productIds) != len(productPrices) {
		errorMessage := fmt.Sprintf("Error: mismatch between productIds count (%d), productSlugs count (%d), and productPrices count (%d)", len(productIds), len(productSlugs), len(productPrices))
		fmt.Fprintf(os.Stderr, errorMessage+"\n")
		LogCronExecution("StripeWebhook", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		return
	}

	q := fmt.Sprintf(`
		INSERT INTO %s.stripe_payments (
			payment_id,
			origin,
			product_id,
			product_slug,
			product_type,
			amount,
			customer_email,
			status,
			cart_session_id
		) VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6,
			$7,
			$8,
			$9
		)
	`, os.Getenv("DB_SCHEMA"))

	// Insert one record for each product in the cart
	for i, productId := range productIds {
		productSlug := productSlugs[i]
		productPriceStr := productPrices[i]
		amount, err := strconv.ParseInt(productPriceStr, 10, 64)
		if err != nil {
			errorMessage := fmt.Sprintf("Error parsing amount for cart item %d: %v", i+1, err)
			fmt.Fprintf(os.Stderr, errorMessage+"\n")
			LogCronExecution("StripeWebhook", false, &errorMessage)
			SendTelegramMessage("BackendStripe: " + errorMessage)
			continue // or return, depending on desired error handling
		}

		// Create unique payment_id for each item: original_id + "_item_" + index
		itemPaymentId := fmt.Sprintf("%s_item_%d", session.PaymentIntent.ID, i+1)

		_, err = Db.Exec(
			q,
			itemPaymentId,
			origin,
			strings.TrimSpace(productId),
			strings.TrimSpace(productSlug),
			"cart_item",
			amount,
			session.CustomerDetails.Email,
			"success",
			cartSessionId,
		)
		if err != nil {
			errorMessage := fmt.Sprintf("Error saving cart item %d to database: %v", i+1, err)
			fmt.Fprintf(os.Stderr, errorMessage+"\n")
			LogCronExecution("StripeWebhook", false, &errorMessage)
			SendTelegramMessage("BackendStripe: " + errorMessage)
			return
		}
	}

	fmt.Printf("Successfully saved cart checkout session with %d items\n", len(productIds))
}

func LogCronExecution(jobName string, status bool, errorMessage *string) {
	schema := os.Getenv("DB_SCHEMA")
	query := fmt.Sprintf(`
		INSERT INTO %s.cron_job_log (
			job_name,
			status,
			error_message
		) VALUES ($1, $2, $3)
	`, schema)

	_, err := Db.Exec(query, jobName, status, errorMessage)
	if err != nil {
		SendTelegramMessage("BackendStripe: Error logging cron execution: " + err.Error())
		fmt.Fprintf(os.Stderr, "Error logging cron execution: %v\n", err)
	}
}

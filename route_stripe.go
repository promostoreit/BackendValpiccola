package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/checkout/session"
)

type StripeProduct struct {
	Origin       string  `json:"origin"`
	ProductId    string  `json:"productId"`
	ProductSlug  string  `json:"productSlug"`
	ProductTitle string  `json:"productTitle"`
	ProductPrice float64 `json:"productPrice"`
	Locale       string  `json:"locale"`
}

type StripeCart struct {
	Origin    string          `json:"origin"`
	CartItems []StripeProduct `json:"cartItems"`
	Locale    string          `json:"locale"`
}

type GuideVerificationRequest struct {
	Email string `json:"email" binding:"required,email"`
}

func CreateCheckoutSessionProduct(c *gin.Context) {
	fmt.Println("Start: CreateCheckoutSessionProduct")

	body := c.Request.Body

	payload, err := io.ReadAll(body)

	if err != nil {
		errorMessage := fmt.Sprintf(
			"CreateCheckoutSessionProduct error reading request body: %v", err,
		)
		fmt.Fprint(os.Stderr, errorMessage+"\n")
		LogCronExecution("CreateCheckoutSessionProduct", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("CreateCheckoutSessionProduct: Received payload length: %d bytes\n", len(payload))
	fmt.Printf("CreateCheckoutSessionProduct: Raw payload: %s\n", string(payload))

	stripe_product := StripeProduct{}

	if err := json.Unmarshal(payload, &stripe_product); err != nil {
		errorMessage := fmt.Sprintf(
			"CreateCheckoutSessionProduct failed to parse stripe_product body json: %v", err,
		)
		fmt.Fprintf(os.Stderr, errorMessage+"\n")
		LogCronExecution("CreateCheckoutSessionProduct", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("CreateCheckoutSessionProduct: Parsed product - ID: %s, Slug: %s, Title: %s, Price: %.2f, Origin: %s, Locale: %s\n",
		stripe_product.ProductId, stripe_product.ProductSlug, stripe_product.ProductTitle,
		stripe_product.ProductPrice, stripe_product.Origin, stripe_product.Locale)

	lineItems := make([]*stripe.CheckoutSessionLineItemParams, 0)

	lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
		PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
			Currency: stripe.String("eur"),
			ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
				Name: stripe.String(stripe_product.ProductTitle),
			},
			UnitAmount: stripe.Int64(int64(stripe_product.ProductPrice * 100)),
		},
		Quantity: stripe.Int64(int64(1)),
		TaxRates: []*string{stripe.String(os.Getenv("STRIPE_TAX_RATE_ID"))},
	})

	fmt.Printf("CreateCheckoutSessionProduct: Created line item with amount: %d cents (%.2f EUR)\n",
		int64(stripe_product.ProductPrice*100), stripe_product.ProductPrice)
	fmt.Printf("CreateCheckoutSessionProduct: Using tax rate ID: %s\n", os.Getenv("STRIPE_TAX_RATE_ID"))

	params := &stripe.CheckoutSessionParams{
		UIMode:    stripe.String("embedded"),
		LineItems: lineItems,
		Mode:      stripe.String(string(stripe.CheckoutSessionModePayment)),
		Locale:    stripe.String(stripe_product.Locale),
		PhoneNumberCollection: &stripe.CheckoutSessionPhoneNumberCollectionParams{
			Enabled: stripe.Bool(true),
		},
		Metadata: map[string]string{
			"origin":      stripe_product.Origin,
			"productId":   stripe_product.ProductId,
			"productSlug": stripe_product.ProductSlug,
			"productType": "product",
		},
		PaymentMethodTypes: stripe.StringSlice([]string{
			"card",
			"paypal",
		}),
		ReturnURL: stripe.String("https://valpiccola.com/success"),
	}

	fmt.Printf("CreateCheckoutSessionProduct: Creating Stripe session with metadata: origin=%s, productId=%s, productSlug=%s, productType=product\n",
		stripe_product.Origin, stripe_product.ProductId, stripe_product.ProductSlug)
	fmt.Printf("CreateCheckoutSessionProduct: Session locale: %s, ReturnURL: https://valpiccola.com/success\n", stripe_product.Locale)

	s, err := session.New(params)
	if err != nil {
		errorMessage := fmt.Sprintf(
			"CreateCheckoutSessionProduct session.New: %v", err,
		)
		fmt.Fprintf(os.Stderr, errorMessage+"\n")
		LogCronExecution("CreateCheckoutSessionProduct", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("CreateCheckoutSessionProduct: Successfully created Stripe session with ID: %s\n", s.ID)
	fmt.Printf("CreateCheckoutSessionProduct: Client secret length: %d characters\n", len(s.ClientSecret))
	fmt.Println("End: CreateCheckoutSessionProduct - SUCCESS")

	c.JSON(http.StatusOK, gin.H{
		"clientSecret": s.ClientSecret,
	})
}

func CreateCheckoutSessionCart(c *gin.Context) {

	fmt.Println("Start: CreateCheckoutSessionCart")

	body := c.Request.Body

	payload, err := io.ReadAll(body)

	if err != nil {
		errorMessage := fmt.Sprintf(
			"CreateCheckoutSessionCart error reading request body: %v", err,
		)
		fmt.Fprint(os.Stderr, errorMessage+"\n")
		LogCronExecution("CreateCheckoutSessionCart", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("CreateCheckoutSessionCart: Received payload length: %d bytes\n", len(payload))
	fmt.Printf("CreateCheckoutSessionCart: Raw payload: %s\n", string(payload))

	stripe_cart := &StripeCart{}

	if err := json.Unmarshal(payload, &stripe_cart); err != nil {
		errorMessage := fmt.Sprintf(
			"CreateCheckoutSessionCart failed to parse stripe_product body json: %v", err,
		)
		fmt.Fprintf(os.Stderr, errorMessage+"\n")
		LogCronExecution("CreateCheckoutSessionCart", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("CreateCheckoutSessionCart: Parsed cart - Origin: %s, Locale: %s, Items count: %d\n",
		stripe_cart.Origin, stripe_cart.Locale, len(stripe_cart.CartItems))

	// Validate that cart is not empty
	if len(stripe_cart.CartItems) == 0 {
		errorMessage := "CreateCheckoutSessionCart: cart is empty"
		fmt.Fprintf(os.Stderr, errorMessage+"\n")
		LogCronExecution("CreateCheckoutSessionCart", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cart cannot be empty"})
		return
	}

	// Create line items for each product in cart
	lineItems := make([]*stripe.CheckoutSessionLineItemParams, 0)
	productIds := make([]string, 0)
	productSlugs := make([]string, 0)
	productPrices := make([]string, 0)

	fmt.Println("CreateCheckoutSessionCart: Processing cart items:")
	var totalCartValue float64

	for i, product := range stripe_cart.CartItems {
		fmt.Printf("  Item %d: ID=%s, Slug=%s, Title=%s, Price=%.2f, Origin=%s, Locale=%s\n",
			i+1, product.ProductId, product.ProductSlug, product.ProductTitle,
			product.ProductPrice, product.Origin, product.Locale)

		totalCartValue += product.ProductPrice

		lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
			PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
				Currency: stripe.String("eur"),
				ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
					Name: stripe.String(product.ProductTitle),
				},
				UnitAmount: stripe.Int64(int64(product.ProductPrice * 100)),
			},
			Quantity: stripe.Int64(int64(1)),
			TaxRates: []*string{stripe.String(os.Getenv("STRIPE_TAX_RATE_ID"))},
		})

		productIds = append(productIds, product.ProductId)
		productSlugs = append(productSlugs, product.ProductSlug)
		productPrices = append(productPrices, fmt.Sprintf("%d", int64(product.ProductPrice*100)))
	}

	fmt.Printf("CreateCheckoutSessionCart: Total cart value: %.2f EUR (%d cents)\n",
		totalCartValue, int64(totalCartValue*100))
	fmt.Printf("CreateCheckoutSessionCart: Product IDs: %s\n", strings.Join(productIds, ","))
	fmt.Printf("CreateCheckoutSessionCart: Product Slugs: %s\n", strings.Join(productSlugs, ","))
	fmt.Printf("CreateCheckoutSessionCart: Product Prices: %s\n", strings.Join(productPrices, ","))
	fmt.Printf("CreateCheckoutSessionCart: Using tax rate ID: %s\n", os.Getenv("STRIPE_TAX_RATE_ID"))

	// Use locale from cart or fallback to first product's locale
	locale := stripe_cart.Locale
	if locale == "" && len(stripe_cart.CartItems) > 0 {
		locale = stripe_cart.CartItems[0].Locale
		fmt.Printf("CreateCheckoutSessionCart: Using fallback locale from first item: %s\n", locale)
	}
	if locale == "" {
		locale = "en" // default fallback
		fmt.Println("CreateCheckoutSessionCart: Using default fallback locale: en")
	}

	// Use origin from cart or fallback to first product's origin
	origin := stripe_cart.Origin
	if origin == "" && len(stripe_cart.CartItems) > 0 {
		origin = stripe_cart.CartItems[0].Origin
		fmt.Printf("CreateCheckoutSessionCart: Using fallback origin from first item: %s\n", origin)
	}

	params := &stripe.CheckoutSessionParams{
		UIMode:    stripe.String("embedded"),
		LineItems: lineItems,
		Mode:      stripe.String(string(stripe.CheckoutSessionModePayment)),
		Locale:    stripe.String(locale),
		PhoneNumberCollection: &stripe.CheckoutSessionPhoneNumberCollectionParams{
			Enabled: stripe.Bool(true),
		},
		Metadata: map[string]string{
			"origin":        origin,
			"productIds":    strings.Join(productIds, ","),
			"productSlugs":  strings.Join(productSlugs, ","),
			"productPrices": strings.Join(productPrices, ","),
			"productType":   "cart",
			"itemCount":     fmt.Sprintf("%d", len(stripe_cart.CartItems)),
		},
		PaymentMethodTypes: stripe.StringSlice([]string{
			"card",
			"paypal",
		}),
		ReturnURL: stripe.String("https://valpiccola.com/success"),
	}

	fmt.Printf("CreateCheckoutSessionCart: Creating Stripe session with metadata:\n")
	fmt.Printf("  origin: %s\n", origin)
	fmt.Printf("  productIds: %s\n", strings.Join(productIds, ","))
	fmt.Printf("  productSlugs: %s\n", strings.Join(productSlugs, ","))
	fmt.Printf("  productPrices: %s\n", strings.Join(productPrices, ","))
	fmt.Printf("  productType: cart\n")
	fmt.Printf("  itemCount: %d\n", len(stripe_cart.CartItems))
	fmt.Printf("CreateCheckoutSessionCart: Session locale: %s, ReturnURL: https://valpiccola.com/success\n", locale)

	s, err := session.New(params)
	if err != nil {
		errorMessage := fmt.Sprintf(
			"CreateCheckoutSessionCart session.New: %v", err,
		)
		fmt.Fprintf(os.Stderr, errorMessage+"\n")
		LogCronExecution("CreateCheckoutSessionCart", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("CreateCheckoutSessionCart: Successfully created Stripe session with ID: %s\n", s.ID)
	fmt.Printf("CreateCheckoutSessionCart: Client secret length: %d characters\n", len(s.ClientSecret))
	fmt.Println("End: CreateCheckoutSessionCart - SUCCESS")

	c.JSON(http.StatusOK, gin.H{
		"clientSecret": s.ClientSecret,
	})
}

func VerifyGuideAccess(c *gin.Context) {
	fmt.Println("Start: VerifyGuideAccess")

	var request GuideVerificationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		errorMessage := fmt.Sprintf("VerifyGuideAccess error validating request: %v", err)
		fmt.Fprint(os.Stderr, errorMessage+"\n")
		LogCronExecution("VerifyGuideAccess", false, &errorMessage)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	schema := os.Getenv("DB_SCHEMA")
	query := fmt.Sprintf(`
		SELECT COUNT(1) 
		FROM %s.stripe_payments 
		WHERE customer_email = $1
	`, schema)

	var count int
	err := Db.QueryRow(query, request.Email).Scan(&count)
	if err != nil {
		errorMessage := fmt.Sprintf("VerifyGuideAccess database error: %v", err)
		fmt.Fprintf(os.Stderr, errorMessage+"\n")
		LogCronExecution("VerifyGuideAccess", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	isAuthorized := count > 0

	c.JSON(http.StatusOK, gin.H{
		"isAuthorized": isAuthorized,
	})
}

func StripeWebhook(c *gin.Context) {

	body := c.Request.Body

	payload, err := io.ReadAll(body)
	if err != nil {
		errorMessage := fmt.Sprintf("Error reading request body: %v", err)
		fmt.Fprint(os.Stderr, errorMessage+"\n")
		LogCronExecution("StripeWebhook", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	event := stripe.Event{}

	if err := json.Unmarshal(payload, &event); err != nil {
		errorMessage := fmt.Sprintf("Failed to parse webhook body json: %v", err)
		fmt.Fprintf(os.Stderr, errorMessage+"\n")
		LogCronExecution("StripeWebhook", false, &errorMessage)
		SendTelegramMessage("BackendStripe: " + errorMessage)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	switch event.Type {
	case "checkout.session.completed":

		fmt.Println("Checkout session completed, saving to database")

		var session stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
			errorMessage := fmt.Sprintf("Error parsing checkout session JSON: %v", err)
			fmt.Fprintf(os.Stderr, errorMessage+"\n")
			LogCronExecution("StripeWebhook", false, &errorMessage)
			SendTelegramMessage("BackendStripe: " + errorMessage)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		SaveCheckoutSession(session)

	default:

	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v79"

	"database/sql"

	_ "github.com/lib/pq"
)

var (
	DbUrl string
	Db    sql.DB
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	gin.SetMode(gin.ReleaseMode)
	Db = *SetUpDb()
	defer Db.Close()

	router := gin.New()

	if corsConfig := getCORSConfig(); corsConfig != nil {
		router.Use(corsConfig)
	}

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Server is running"})
		log.Info("Server is running")
	})

	// EVENTS
	router.POST("/record_event", RecordEvent)

	// STRIPE
	stripe.Key = os.Getenv("STRIPE_API_KEY")
	router.POST("/create_checkout_session_product", CreateCheckoutSessionProduct)
	router.POST("/create_checkout_session_cart", CreateCheckoutSessionCart)
	router.POST("/verify-guide-access", VerifyGuideAccess)
	router.POST("/stripe-webhook", StripeWebhook)

	// Run the activity monitor without blocking the HTTP server
	go InstanciateActivityMonitor()

	log.Println(">>> about to start HTTP server on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

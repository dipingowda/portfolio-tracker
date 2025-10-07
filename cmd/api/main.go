package main

import (
	"context"
	"log"
	"os"

	"github.com/dipingowda/portfolio-tracker/internal/db"
	"github.com/dipingowda/portfolio-tracker/internal/handlers"
	"github.com/dipingowda/portfolio-tracker/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// load .env so local environment variables are available
	_ = godotenv.Load()

	// read port from env or fallback
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// connect to MongoDB
	ctx := context.Background()
	m := db.NewMongo(ctx)

	// initialize service layer and dummy price fetcher
	portfolioSvc := services.NewPortfolioService(m.DB)
	priceFetcher := services.DummyFetcher{}

	// initialize HTTP handler
	h := handlers.NewPortfolioHandler(portfolioSvc, priceFetcher)

	// setup Gin routes
	r := gin.Default()
	r.GET("/healthz", h.Healthz)
	r.POST("/positions", h.UpsertHolding)
	r.GET("/portfolio/:userId", h.GetPortfolio)

	log.Printf("listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"stripe-api/internal/config"
	"stripe-api/internal/gateway"
	"stripe-api/internal/handler"
	"stripe-api/internal/repository"
	"stripe-api/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	db, err := repository.Open(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	orders := repository.NewOrderRepository(db)
	payments := gateway.NewStripe(cfg.StripeSecretKey, cfg.StripeWebhookSecret)
	h := &handler.Handler{
		Checkout: service.NewCheckoutService(orders, payments, cfg.FrontendURL),
		Orders:   service.NewOrderService(orders, payments),
		Webhook:  service.NewWebhookService(orders, payments),
		Catalog:  service.NewCatalogService(payments),
		Billing:  service.NewBillingService(payments, cfg.FrontendURL),
	}

	addr := ":" + cfg.Port
	log.Printf("backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, h.Routes()))
}

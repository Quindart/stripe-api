package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/stripe/stripe-go/v87"
)

type App struct {
	db            *pgxpool.Pool
	stripe        *stripe.Client
	webhookSecret string
	frontendURL   string
}

func main() {
	_ = godotenv.Load() // đọc backend/.env nếu có

	app := &App{
		stripe:        stripe.NewClient(mustEnv("STRIPE_SECRET_KEY")),
		webhookSecret: mustEnv("STRIPE_WEBHOOK_SECRET"),
		frontendURL:   envOr("FRONTEND_URL", "http://localhost:5173"),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := openDB(ctx, mustEnv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()
	app.db = db

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/customers", app.listCustomers)
	mux.HandleFunc("POST /api/customers", app.createCustomer)
	mux.HandleFunc("GET /api/products", app.listProducts)
	mux.HandleFunc("POST /api/products", app.createProduct)
	mux.HandleFunc("DELETE /api/products/{id}", app.archiveProduct)
	mux.HandleFunc("POST /api/checkout", app.createCheckout)
	mux.HandleFunc("GET /api/orders", app.listOrders)
	mux.HandleFunc("GET /api/orders/{id}", app.getOrder)
	mux.HandleFunc("GET /api/orders/{id}/payment", app.getOrderPayment)
	mux.HandleFunc("POST /api/orders/{id}/refund", app.refundOrder)
	mux.HandleFunc("GET /api/subscriptions", app.listSubscriptions)
	mux.HandleFunc("POST /api/subscriptions/{id}/cancel", app.cancelSubscription)
	mux.HandleFunc("POST /api/billing-portal", app.createBillingPortal)
	mux.HandleFunc("GET /api/coupons", app.listCoupons)
	mux.HandleFunc("POST /api/coupons", app.createCoupon)
	mux.HandleFunc("GET /api/balance", app.getBalance)
	mux.HandleFunc("POST /api/webhook", app.webhook)

	addr := ":" + envOr("PORT", "8080")
	log.Printf("backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, logRequests(mux)))
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing env %s (xem backend/.env.example)", key)
	}
	return v
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

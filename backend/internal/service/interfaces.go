package service

import (
	"context"

	"stripe-api/internal/model"
)

type OrderStore interface {
	Create(ctx context.Context, o model.NewOrder) (string, error)
	SetSession(ctx context.Context, id, sessionID string) error
	Delete(ctx context.Context, id string) error
	Get(ctx context.Context, id string) (model.Order, error)
	List(ctx context.Context, customerID string) ([]model.Order, error)
	MarkPaid(ctx context.Context, sessionID string, paymentIntentID, subscriptionID *string, amountPaid int64) error
	MarkExpired(ctx context.Context, sessionID string) error
	ApplyRefund(ctx context.Context, paymentIntentID string, refundedTotal int64) error
}

type PaymentGateway interface {
	ListCustomers(ctx context.Context) ([]model.Customer, error)
	CreateCustomer(ctx context.Context, req model.CustomerCreate) (model.Customer, error)
	ListProducts(ctx context.Context) ([]model.Product, error)
	GetProduct(ctx context.Context, id string) (model.Product, bool, error)
	CreateProduct(ctx context.Context, req model.ProductCreate) (model.Product, error)
	ArchiveProduct(ctx context.Context, id string) error
	CreateCheckoutSession(ctx context.Context, p model.SessionParams) (model.Session, error)
	PaymentDetail(ctx context.Context, paymentIntentID string) (model.PaymentDetail, error)
	Refund(ctx context.Context, paymentIntentID string, amount int64) error
	ListSubscriptions(ctx context.Context, customerID string) ([]model.Subscription, error)
	CancelSubscription(ctx context.Context, id string) (model.Subscription, error)
	BillingPortalURL(ctx context.Context, customerID, returnURL string) (string, error)
	ListCoupons(ctx context.Context) ([]model.Coupon, error)
	CreateCoupon(ctx context.Context, req model.CouponCreate) (model.Coupon, error)
	Balance(ctx context.Context) (model.Balance, error)
	ParseWebhook(payload []byte, signature string) (model.WebhookEvent, error)
}

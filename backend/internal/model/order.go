package model

import "time"

const (
	CurrencyVND = "vnd"

	ModePayment      = "payment"
	ModeSubscription = "subscription"

	StatusPending  = "pending"
	StatusPaid     = "paid"
	StatusExpired  = "expired"
	StatusRefunded = "refunded"
)

type Order struct {
	ID              string     `json:"id"`
	Amount          int64      `json:"amount"`
	Currency        string     `json:"currency"`
	Description     string     `json:"description"`
	Status          string     `json:"status"`
	Mode            string     `json:"mode"`
	StripeSessionID *string    `json:"stripe_session_id"`
	CustomerID      *string    `json:"customer_id"`
	ProductID       *string    `json:"product_id"`
	PaymentIntentID *string    `json:"payment_intent_id"`
	SubscriptionID  *string    `json:"subscription_id"`
	AmountPaid      *int64     `json:"amount_paid"`
	RefundedAmount  int64      `json:"refunded_amount"`
	CreatedAt       time.Time  `json:"created_at"`
	PaidAt          *time.Time `json:"paid_at"`
}

func (o Order) Paid() int64 {
	if o.AmountPaid != nil {
		return *o.AmountPaid
	}
	return o.Amount
}

type NewOrder struct {
	Amount      int64
	Currency    string
	Description string
	CustomerID  string
	ProductID   *string
	Mode        string
}

type CheckoutResponse struct {
	OrderID string `json:"order_id"`
	URL     string `json:"url"`
}

type Session struct {
	ID  string
	URL string
}

type SessionParams struct {
	Mode       string
	CustomerID string
	OrderID    string
	PriceID    string
	Amount     int64
	Name       string
	SuccessURL string
	CancelURL  string
}

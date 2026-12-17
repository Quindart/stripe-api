package model

const (
	EventSessionCompleted      = "checkout.session.completed"
	EventSessionAsyncSucceeded = "checkout.session.async_payment_succeeded"
	EventSessionExpired        = "checkout.session.expired"
	EventSessionAsyncFailed    = "checkout.session.async_payment_failed"
	EventChargeRefunded        = "charge.refunded"
)

type WebhookEvent struct {
	Type                  string
	SessionID             string
	Unpaid                bool
	PaymentIntentID       *string
	SubscriptionID        *string
	AmountTotal           int64
	ChargePaymentIntentID string
	AmountRefunded        int64
}

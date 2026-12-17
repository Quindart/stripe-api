package gateway

import (
	"encoding/json"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"

	"stripe-api/internal/model"
)

func (g *StripeGateway) ParseWebhook(payload []byte, signature string) (model.WebhookEvent, error) {
	event, err := webhook.ConstructEventWithOptions(payload, signature, g.webhookSecret,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		return model.WebhookEvent{}, model.Invalidf("chữ ký webhook không hợp lệ: %v", err)
	}
	ev := model.WebhookEvent{Type: string(event.Type)}
	switch ev.Type {
	case model.EventSessionCompleted, model.EventSessionAsyncSucceeded, model.EventSessionExpired, model.EventSessionAsyncFailed:
		var sess stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &sess); err != nil {
			return ev, model.Invalidf("payload không hợp lệ: %v", err)
		}
		ev.SessionID = sess.ID
		// completed nhưng chưa trả (thanh toán chậm) thì chờ async_payment_succeeded.
		// Mã giảm 100% cho payment_status = no_payment_required: vẫn tính là paid.
		ev.Unpaid = sess.PaymentStatus == stripe.CheckoutSessionPaymentStatusUnpaid
		if sess.PaymentIntent != nil && sess.PaymentIntent.ID != "" {
			ev.PaymentIntentID = ptr(sess.PaymentIntent.ID)
		}
		if sess.Subscription != nil && sess.Subscription.ID != "" {
			ev.SubscriptionID = ptr(sess.Subscription.ID)
		}
		ev.AmountTotal = sess.AmountTotal
	case model.EventChargeRefunded:
		var ch stripe.Charge
		if err := json.Unmarshal(event.Data.Raw, &ch); err != nil {
			return ev, model.Invalidf("payload không hợp lệ: %v", err)
		}
		if ch.PaymentIntent != nil {
			ev.ChargePaymentIntentID = ch.PaymentIntent.ID
		}
		ev.AmountRefunded = ch.AmountRefunded
	}
	return ev, nil
}

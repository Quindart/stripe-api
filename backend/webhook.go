package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)

var errBadPayload = errors.New("payload không hợp lệ")

// POST /api/webhook: Stripe báo kết quả. Đây là nguồn sự thật cho "paid" và cho tiền hoàn làm ngoài app.
func (a *App) webhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	event, err := webhook.ConstructEventWithOptions(payload, r.Header.Get("Stripe-Signature"), a.webhookSecret,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		log.Printf("webhook signature: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	switch event.Type {
	case "checkout.session.completed", "checkout.session.async_payment_succeeded",
		"checkout.session.expired", "checkout.session.async_payment_failed":
		err = a.onCheckoutSession(r.Context(), event)
	case "charge.refunded":
		err = a.onChargeRefunded(r.Context(), event)
	}
	switch {
	case errors.Is(err, errBadPayload):
		log.Printf("webhook %s: %v", event.Type, err)
		w.WriteHeader(http.StatusBadRequest)
	case err != nil:
		log.Printf("webhook %s: %v", event.Type, err)
		w.WriteHeader(http.StatusInternalServerError) // Stripe sẽ gửi lại
	default:
		w.WriteHeader(http.StatusOK)
	}
}

func (a *App) onCheckoutSession(ctx context.Context, event stripe.Event) error {
	var sess stripe.CheckoutSession
	if err := json.Unmarshal(event.Data.Raw, &sess); err != nil {
		return fmt.Errorf("%w: %v", errBadPayload, err)
	}
	if event.Type == "checkout.session.expired" || event.Type == "checkout.session.async_payment_failed" {
		_, err := a.db.Exec(ctx, `UPDATE orders SET status = 'expired' WHERE stripe_session_id = $1 AND status = 'pending'`, sess.ID)
		log.Printf("webhook %s → session %s: expired", event.Type, sess.ID)
		return err
	}
	// completed nhưng chưa trả (thanh toán chậm) thì chờ async_payment_succeeded.
	// Mã giảm 100% cho payment_status = no_payment_required: vẫn tính là paid.
	if sess.PaymentStatus == stripe.CheckoutSessionPaymentStatusUnpaid {
		return nil
	}
	var piID, subID *string
	if sess.PaymentIntent != nil && sess.PaymentIntent.ID != "" {
		piID = &sess.PaymentIntent.ID
	}
	if sess.Subscription != nil && sess.Subscription.ID != "" {
		subID = &sess.Subscription.ID
	}
	_, err := a.db.Exec(ctx, `UPDATE orders SET status = 'paid', paid_at = now(),
		payment_intent_id = $2, subscription_id = $3, amount_paid = $4
		WHERE stripe_session_id = $1 AND status IN ('pending', 'expired')`,
		sess.ID, piID, subID, sess.AmountTotal)
	log.Printf("webhook %s → session %s: paid", event.Type, sess.ID)
	return err
}

func (a *App) onChargeRefunded(ctx context.Context, event stripe.Event) error {
	var ch stripe.Charge
	if err := json.Unmarshal(event.Data.Raw, &ch); err != nil {
		return fmt.Errorf("%w: %v", errBadPayload, err)
	}
	if ch.PaymentIntent == nil || ch.PaymentIntent.ID == "" {
		return nil
	}
	_, err := a.db.Exec(ctx, refundSQL, ch.AmountRefunded, ch.PaymentIntent.ID)
	log.Printf("webhook charge.refunded → %s: refunded %d", ch.PaymentIntent.ID, ch.AmountRefunded)
	return err
}

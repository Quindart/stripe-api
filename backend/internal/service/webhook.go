package service

import (
	"context"
	"log"

	"stripe-api/internal/model"
)

type WebhookService struct {
	orders   OrderStore
	payments PaymentGateway
}

func NewWebhookService(orders OrderStore, payments PaymentGateway) *WebhookService {
	return &WebhookService{orders: orders, payments: payments}
}

// Handle: Stripe báo kết quả. Đây là nguồn sự thật cho "paid" và cho tiền hoàn làm ngoài app.
func (s *WebhookService) Handle(ctx context.Context, payload []byte, signature string) error {
	ev, err := s.payments.ParseWebhook(payload, signature)
	if err != nil {
		return err
	}
	switch ev.Type {
	case model.EventSessionExpired, model.EventSessionAsyncFailed:
		log.Printf("webhook %s → session %s: expired", ev.Type, ev.SessionID)
		return s.orders.MarkExpired(ctx, ev.SessionID)
	case model.EventSessionCompleted, model.EventSessionAsyncSucceeded:
		if ev.Unpaid {
			return nil
		}
		log.Printf("webhook %s → session %s: paid", ev.Type, ev.SessionID)
		return s.orders.MarkPaid(ctx, ev.SessionID, ev.PaymentIntentID, ev.SubscriptionID, ev.AmountTotal)
	case model.EventChargeRefunded:
		if ev.ChargePaymentIntentID == "" {
			return nil
		}
		log.Printf("webhook charge.refunded → %s: refunded %d", ev.ChargePaymentIntentID, ev.AmountRefunded)
		return s.orders.ApplyRefund(ctx, ev.ChargePaymentIntentID, ev.AmountRefunded)
	}
	return nil
}

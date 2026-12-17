package service

import (
	"context"
	"errors"
	"testing"

	"stripe-api/internal/model"
)

func TestWebhook(t *testing.T) {
	t.Run("completed marks paid", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: model.EventSessionCompleted, SessionID: "cs_1", PaymentIntentID: str("pi_1"), AmountTotal: 135000}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil {
			t.Fatal(err)
		}
		if len(store.paid) != 1 || store.paid[0].sessionID != "cs_1" || *store.paid[0].pi != "pi_1" || store.paid[0].sub != nil || store.paid[0].amountPaid != 135000 {
			t.Fatalf("paid %+v", store.paid)
		}
	})
	t.Run("unpaid completed is ignored", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: model.EventSessionCompleted, SessionID: "cs_1", Unpaid: true}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || len(store.paid) != 0 {
			t.Fatalf("err %v paid %v", err, store.paid)
		}
	})
	t.Run("async succeeded marks paid", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: model.EventSessionAsyncSucceeded, SessionID: "cs_2", SubscriptionID: str("sub_1"), AmountTotal: 99000}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || len(store.paid) != 1 || *store.paid[0].sub != "sub_1" {
			t.Fatalf("err %v paid %+v", err, store.paid)
		}
	})
	t.Run("expired and async failed mark expired", func(t *testing.T) {
		for _, typ := range []string{model.EventSessionExpired, model.EventSessionAsyncFailed} {
			store := newFakeStore()
			gw := &fakeGateway{event: model.WebhookEvent{Type: typ, SessionID: "cs_3"}}
			if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || len(store.expired) != 1 || store.expired[0] != "cs_3" {
				t.Fatalf("%s: err %v expired %v", typ, err, store.expired)
			}
		}
	})
	t.Run("charge refunded applies total", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: model.EventChargeRefunded, ChargePaymentIntentID: "pi_1", AmountRefunded: 35000}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || store.refunds["pi_1"] != 35000 {
			t.Fatalf("err %v refunds %v", err, store.refunds)
		}
	})
	t.Run("charge without intent is ignored", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: model.EventChargeRefunded, AmountRefunded: 1}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || len(store.refunds) != 0 {
			t.Fatalf("err %v refunds %v", err, store.refunds)
		}
	})
	t.Run("other events are ignored", func(t *testing.T) {
		store := newFakeStore()
		gw := &fakeGateway{event: model.WebhookEvent{Type: "customer.created"}}
		if err := NewWebhookService(store, gw).Handle(context.Background(), nil, ""); err != nil || len(store.paid)+len(store.expired)+len(store.refunds) != 0 {
			t.Fatalf("err %v", err)
		}
	})
	t.Run("parse error is returned", func(t *testing.T) {
		gw := &fakeGateway{parseErr: model.Invalid("chữ ký webhook không hợp lệ")}
		err := NewWebhookService(newFakeStore(), gw).Handle(context.Background(), nil, "")
		var ve *model.ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("err %v", err)
		}
	})
}

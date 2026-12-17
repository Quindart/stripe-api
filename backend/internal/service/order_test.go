package service

import (
	"context"
	"errors"
	"testing"

	"stripe-api/internal/model"
)

func paidOrder() model.Order {
	return model.Order{ID: "o1", Amount: 150000, AmountPaid: i64(135000), Status: model.StatusPaid,
		Mode: model.ModePayment, PaymentIntentID: str("pi_1")}
}

func TestRefundRemainingThenFull(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{}
	store.orders["o1"] = paidOrder()
	svc := NewOrderService(store, gw)

	o, err := svc.Refund(context.Background(), "o1", model.RefundRequest{Amount: i64(35000)})
	if err != nil || o.RefundedAmount != 35000 || o.Status != model.StatusPaid {
		t.Fatalf("partial: %+v %v", o, err)
	}
	o, err = svc.Refund(context.Background(), "o1", model.RefundRequest{})
	if err != nil || o.RefundedAmount != 135000 || o.Status != model.StatusRefunded {
		t.Fatalf("rest: %+v %v", o, err)
	}
	if len(gw.refunds) != 2 || gw.refunds[1] != (refundCall{"pi_1", 100000}) {
		t.Fatalf("gateway refunds %v", gw.refunds)
	}
}

func TestRefundRejected(t *testing.T) {
	cases := map[string]func(*model.Order){
		"pending":      func(o *model.Order) { o.Status = model.StatusPending },
		"subscription": func(o *model.Order) { o.Mode = model.ModeSubscription },
		"refunded":     func(o *model.Order) { o.Status = model.StatusRefunded },
		"no intent":    func(o *model.Order) { o.PaymentIntentID = nil },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			store, gw := newFakeStore(), &fakeGateway{}
			o := paidOrder()
			mutate(&o)
			store.orders["o1"] = o
			_, err := NewOrderService(store, gw).Refund(context.Background(), "o1", model.RefundRequest{})
			var ve *model.ValidationError
			if !errors.As(err, &ve) || len(gw.refunds) != 0 {
				t.Fatalf("err %v refunds %v", err, gw.refunds)
			}
		})
	}
}

func TestRefundTooMuch(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{}
	store.orders["o1"] = paidOrder()
	_, err := NewOrderService(store, gw).Refund(context.Background(), "o1", model.RefundRequest{Amount: i64(135001)})
	var ve *model.ValidationError
	if !errors.As(err, &ve) || len(gw.refunds) != 0 {
		t.Fatalf("err %v", err)
	}
}

func TestRefundUnknownOrder(t *testing.T) {
	_, err := NewOrderService(newFakeStore(), &fakeGateway{}).Refund(context.Background(), "nope", model.RefundRequest{})
	if !errors.Is(err, model.ErrNotFound) {
		t.Fatalf("err %v", err)
	}
}

func TestPaymentNotFoundForSubscription(t *testing.T) {
	store := newFakeStore()
	o := paidOrder()
	o.Mode = model.ModeSubscription
	store.orders["o1"] = o
	_, err := NewOrderService(store, &fakeGateway{}).Payment(context.Background(), "o1")
	var nf *model.NotFoundError
	if !errors.As(err, &nf) || nf.Msg != "đơn này chưa có thanh toán một lần trên Stripe" {
		t.Fatalf("err %v", err)
	}
}

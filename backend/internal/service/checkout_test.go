package service

import (
	"context"
	"errors"
	"testing"

	"stripe-api/internal/model"
)

func TestCheckoutCustomAmount(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{}
	res, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(),
		model.CheckoutRequest{CustomerID: "cus_1", Amount: 50000})
	if err != nil {
		t.Fatal(err)
	}
	if res.OrderID != "order-1" || res.URL == "" || store.sessions["order-1"] != "cs_1" {
		t.Fatalf("res %+v sessions %v", res, store.sessions)
	}
	o, p := store.created[0], gw.sessions[0]
	if o.Mode != model.ModePayment || o.Amount != 50000 || o.Currency != model.CurrencyVND || o.ProductID != nil {
		t.Fatalf("order %+v", o)
	}
	if p.Mode != model.ModePayment || p.PriceID != "" || p.Amount != 50000 || p.Name != "Thanh toán test" ||
		p.SuccessURL != "http://app/?order_id=order-1" || p.CancelURL != "http://app/?order_id=order-1&canceled=1" {
		t.Fatalf("session params %+v", p)
	}
}

func TestCheckoutRecurringProductUsesSubscriptionMode(t *testing.T) {
	store := newFakeStore()
	gw := &fakeGateway{sellable: true, product: model.Product{ID: "prod_2", Name: "Gói Pro", PriceID: "price_2", Amount: 99000, Currency: "vnd", Interval: str("month")}}
	if _, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(),
		model.CheckoutRequest{CustomerID: "cus_1", ProductID: "prod_2"}); err != nil {
		t.Fatal(err)
	}
	o, p := store.created[0], gw.sessions[0]
	if o.Mode != model.ModeSubscription || o.Amount != 99000 || o.Description != "Gói Pro" || o.ProductID == nil || *o.ProductID != "prod_2" {
		t.Fatalf("order %+v", o)
	}
	if p.Mode != model.ModeSubscription || p.PriceID != "price_2" || p.CustomerID != "cus_1" || p.OrderID != "order-1" {
		t.Fatalf("session params %+v", p)
	}
}

func TestCheckoutUnsellableProduct(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{sellable: false}
	_, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(),
		model.CheckoutRequest{CustomerID: "cus_1", ProductID: "prod_9"})
	var ve *model.ValidationError
	if !errors.As(err, &ve) || len(store.created) != 0 {
		t.Fatalf("err %v created %v", err, store.created)
	}
}

func TestCheckoutInvalidRequest(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{}
	_, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(), model.CheckoutRequest{Amount: 50000})
	var ve *model.ValidationError
	if !errors.As(err, &ve) || ve.Msg != "chưa chọn khách hàng" || len(store.created) != 0 {
		t.Fatalf("err %v", err)
	}
}

func TestCheckoutDeletesOrderWhenStripeFails(t *testing.T) {
	store := newFakeStore()
	gw := &fakeGateway{sessionErr: &model.ExternalError{Msg: "No such customer"}}
	_, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(),
		model.CheckoutRequest{CustomerID: "cus_x", Amount: 50000})
	var ee *model.ExternalError
	if !errors.As(err, &ee) || len(store.deleted) != 1 || store.deleted[0] != "order-1" || len(store.sessions) != 0 {
		t.Fatalf("err %v deleted %v", err, store.deleted)
	}
}

func TestCheckoutStoreFailureIsInternal(t *testing.T) {
	store, gw := newFakeStore(), &fakeGateway{}
	store.createErr = errors.New("db down")
	_, err := NewCheckoutService(store, gw, "http://app").Create(context.Background(),
		model.CheckoutRequest{CustomerID: "cus_1", Amount: 50000})
	var ie *model.InternalError
	if !errors.As(err, &ie) || ie.Msg != "không lưu được đơn hàng" || len(gw.sessions) != 0 {
		t.Fatalf("err %v", err)
	}
}

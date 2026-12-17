package service

import (
	"context"
	"errors"
	"log"

	"stripe-api/internal/model"
)

type OrderService struct {
	orders   OrderStore
	payments PaymentGateway
}

func NewOrderService(orders OrderStore, payments PaymentGateway) *OrderService {
	return &OrderService{orders: orders, payments: payments}
}

func (s *OrderService) List(ctx context.Context, customerID string) ([]model.Order, error) {
	orders, err := s.orders.List(ctx, customerID)
	if err != nil {
		return nil, model.Internal("không đọc được danh sách đơn", err)
	}
	return orders, nil
}

func (s *OrderService) Get(ctx context.Context, id string) (model.Order, error) {
	o, err := s.orders.Get(ctx, id)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return o, model.Internal("không đọc được đơn hàng", err)
	}
	return o, err
}

func (s *OrderService) Payment(ctx context.Context, id string) (model.PaymentDetail, error) {
	o, err := s.Get(ctx, id)
	if err != nil {
		return model.PaymentDetail{}, err
	}
	if o.Mode != model.ModePayment || o.PaymentIntentID == nil {
		return model.PaymentDetail{}, model.NotFound("đơn này chưa có thanh toán một lần trên Stripe")
	}
	return s.payments.PaymentDetail(ctx, *o.PaymentIntentID)
}

func (s *OrderService) Refund(ctx context.Context, id string, req model.RefundRequest) (model.Order, error) {
	o, err := s.Get(ctx, id)
	if err != nil {
		return o, err
	}
	if o.Mode != model.ModePayment || o.Status != model.StatusPaid || o.PaymentIntentID == nil {
		return o, model.Invalid("chỉ hoàn tiền được cho đơn thanh toán một lần đã trả")
	}
	amount, err := model.ResolveRefund(req.Amount, o.Paid(), o.RefundedAmount)
	if err != nil {
		return o, err
	}
	if err := s.payments.Refund(ctx, *o.PaymentIntentID, amount); err != nil {
		return o, err
	}
	if err := s.orders.ApplyRefund(ctx, *o.PaymentIntentID, o.RefundedAmount+amount); err != nil {
		log.Printf("save refund: %v", err) // webhook charge.refunded sẽ cập nhật lại
	}
	o, err = s.orders.Get(ctx, o.ID)
	if err != nil {
		return o, model.Internal("đã hoàn tiền nhưng không đọc lại được đơn", err)
	}
	return o, nil
}

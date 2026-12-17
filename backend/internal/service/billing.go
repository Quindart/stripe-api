package service

import (
	"context"

	"stripe-api/internal/model"
)

type BillingService struct {
	payments    PaymentGateway
	frontendURL string
}

func NewBillingService(payments PaymentGateway, frontendURL string) *BillingService {
	return &BillingService{payments: payments, frontendURL: frontendURL}
}

func (s *BillingService) ListSubscriptions(ctx context.Context, customerID string) ([]model.Subscription, error) {
	if !model.IsID(customerID, "cus_") {
		return nil, model.Invalid("chưa chọn khách hàng")
	}
	return s.payments.ListSubscriptions(ctx, customerID)
}

func (s *BillingService) CancelSubscription(ctx context.Context, id string) (model.Subscription, error) {
	if !model.IsID(id, "sub_") {
		return model.Subscription{}, model.Invalid("subscription id không hợp lệ")
	}
	return s.payments.CancelSubscription(ctx, id)
}

func (s *BillingService) PortalURL(ctx context.Context, req model.PortalRequest) (string, error) {
	if !model.IsID(req.CustomerID, "cus_") {
		return "", model.Invalid("chưa chọn khách hàng")
	}
	return s.payments.BillingPortalURL(ctx, req.CustomerID, s.frontendURL+"/#subscriptions")
}

func (s *BillingService) Balance(ctx context.Context) (model.Balance, error) {
	return s.payments.Balance(ctx)
}

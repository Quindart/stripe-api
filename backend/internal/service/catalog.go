package service

import (
	"context"

	"stripe-api/internal/model"
)

type CatalogService struct {
	payments PaymentGateway
}

func NewCatalogService(payments PaymentGateway) *CatalogService {
	return &CatalogService{payments: payments}
}

func (s *CatalogService) ListCustomers(ctx context.Context) ([]model.Customer, error) {
	return s.payments.ListCustomers(ctx)
}

func (s *CatalogService) CreateCustomer(ctx context.Context, req model.CustomerCreate) (model.Customer, error) {
	if err := req.Validate(); err != nil {
		return model.Customer{}, err
	}
	return s.payments.CreateCustomer(ctx, req)
}

func (s *CatalogService) ListProducts(ctx context.Context) ([]model.Product, error) {
	return s.payments.ListProducts(ctx)
}

func (s *CatalogService) CreateProduct(ctx context.Context, req model.ProductCreate) (model.Product, error) {
	if err := req.Validate(); err != nil {
		return model.Product{}, err
	}
	return s.payments.CreateProduct(ctx, req)
}

func (s *CatalogService) ArchiveProduct(ctx context.Context, id string) error {
	if !model.IsID(id, "prod_") {
		return model.Invalid("product id không hợp lệ")
	}
	return s.payments.ArchiveProduct(ctx, id)
}

func (s *CatalogService) ListCoupons(ctx context.Context) ([]model.Coupon, error) {
	return s.payments.ListCoupons(ctx)
}

func (s *CatalogService) CreateCoupon(ctx context.Context, req model.CouponCreate) (model.Coupon, error) {
	if err := req.Validate(); err != nil {
		return model.Coupon{}, err
	}
	return s.payments.CreateCoupon(ctx, req)
}

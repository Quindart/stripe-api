package service

import (
	"context"
	"log"

	"stripe-api/internal/model"
)

const defaultItemName = "Thanh toán test"

type CheckoutService struct {
	orders      OrderStore
	payments    PaymentGateway
	frontendURL string
}

func NewCheckoutService(orders OrderStore, payments PaymentGateway, frontendURL string) *CheckoutService {
	return &CheckoutService{orders: orders, payments: payments, frontendURL: frontendURL}
}

// Create lưu đơn "pending" rồi tạo Checkout Session (payment hoặc subscription).
func (s *CheckoutService) Create(ctx context.Context, req model.CheckoutRequest) (model.CheckoutResponse, error) {
	if err := req.Validate(); err != nil {
		return model.CheckoutResponse{}, err
	}
	order := model.NewOrder{Amount: req.Amount, Currency: model.CurrencyVND, Description: req.Description, CustomerID: req.CustomerID, Mode: model.ModePayment}
	params := model.SessionParams{CustomerID: req.CustomerID, Amount: req.Amount, Name: req.Description}
	if params.Name == "" {
		params.Name = defaultItemName
	}
	if req.ProductID != "" {
		p, sellable, err := s.payments.GetProduct(ctx, req.ProductID)
		if err != nil {
			return model.CheckoutResponse{}, err
		}
		if !sellable {
			return model.CheckoutResponse{}, model.Invalid("sản phẩm không còn bán")
		}
		if p.Interval != nil {
			order.Mode = model.ModeSubscription
		}
		order.Amount, order.Currency, order.Description, order.ProductID = p.Amount, p.Currency, p.Name, &p.ID
		params.PriceID = p.PriceID
	}

	id, err := s.orders.Create(ctx, order)
	if err != nil {
		return model.CheckoutResponse{}, model.Internal("không lưu được đơn hàng", err)
	}
	params.Mode, params.OrderID = order.Mode, id
	params.SuccessURL = s.frontendURL + "/?order_id=" + id
	params.CancelURL = params.SuccessURL + "&canceled=1"

	sess, err := s.payments.CreateCheckoutSession(ctx, params)
	if err != nil {
		// Stripe từ chối (vd. số tiền quá nhỏ, khách không tồn tại): bỏ đơn đi, không để rác trong danh sách.
		if derr := s.orders.Delete(ctx, id); derr != nil {
			log.Printf("delete order %s: %v", id, derr)
		}
		return model.CheckoutResponse{}, err
	}
	if err := s.orders.SetSession(ctx, id, sess.ID); err != nil {
		log.Printf("save session id: %v", err)
	}
	return model.CheckoutResponse{OrderID: id, URL: sess.URL}, nil
}

package handler

import (
	"errors"
	"io"
	"log"
	"net/http"

	"stripe-api/internal/model"
	"stripe-api/internal/service"
)

type Handler struct {
	Checkout *service.CheckoutService
	Orders   *service.OrderService
	Webhook  *service.WebhookService
	Catalog  *service.CatalogService
	Billing  *service.BillingService
}

// GET /api/customers
func (h *Handler) listCustomers(w http.ResponseWriter, r *http.Request) {
	out, err := h.Catalog.ListCustomers(r.Context())
	respond(w, http.StatusOK, out, err)
}

// POST /api/customers
func (h *Handler) createCustomer(w http.ResponseWriter, r *http.Request) {
	var req model.CustomerCreate
	if !decodeJSON(w, r, &req) {
		return
	}
	out, err := h.Catalog.CreateCustomer(r.Context(), req)
	respond(w, http.StatusCreated, out, err)
}

// GET /api/products
func (h *Handler) listProducts(w http.ResponseWriter, r *http.Request) {
	out, err := h.Catalog.ListProducts(r.Context())
	respond(w, http.StatusOK, out, err)
}

// POST /api/products
func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var req model.ProductCreate
	if !decodeJSON(w, r, &req) {
		return
	}
	out, err := h.Catalog.CreateProduct(r.Context(), req)
	respond(w, http.StatusCreated, out, err)
}

// DELETE /api/products/{id}: ẩn sản phẩm, vì Stripe không cho xoá sản phẩm đã có giá.
func (h *Handler) archiveProduct(w http.ResponseWriter, r *http.Request) {
	if err := h.Catalog.ArchiveProduct(r.Context(), r.PathValue("id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/checkout: lưu đơn "pending" rồi tạo Checkout Session (payment hoặc subscription).
func (h *Handler) createCheckout(w http.ResponseWriter, r *http.Request) {
	var req model.CheckoutRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	out, err := h.Checkout.Create(r.Context(), req)
	respond(w, http.StatusOK, out, err)
}

// GET /api/orders?customer_id=
func (h *Handler) listOrders(w http.ResponseWriter, r *http.Request) {
	out, err := h.Orders.List(r.Context(), r.URL.Query().Get("customer_id"))
	respond(w, http.StatusOK, out, err)
}

// GET /api/orders/{id}
func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	out, err := h.Orders.Get(r.Context(), r.PathValue("id"))
	respond(w, http.StatusOK, out, err)
}

// GET /api/orders/{id}/payment
func (h *Handler) getOrderPayment(w http.ResponseWriter, r *http.Request) {
	out, err := h.Orders.Payment(r.Context(), r.PathValue("id"))
	respond(w, http.StatusOK, out, err)
}

// POST /api/orders/{id}/refund
func (h *Handler) refundOrder(w http.ResponseWriter, r *http.Request) {
	var req model.RefundRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	out, err := h.Orders.Refund(r.Context(), r.PathValue("id"), req)
	respond(w, http.StatusOK, out, err)
}

// GET /api/subscriptions?customer_id=
func (h *Handler) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	out, err := h.Billing.ListSubscriptions(r.Context(), r.URL.Query().Get("customer_id"))
	respond(w, http.StatusOK, out, err)
}

// POST /api/subscriptions/{id}/cancel: huỷ ở cuối kỳ.
func (h *Handler) cancelSubscription(w http.ResponseWriter, r *http.Request) {
	out, err := h.Billing.CancelSubscription(r.Context(), r.PathValue("id"))
	respond(w, http.StatusOK, out, err)
}

// POST /api/billing-portal
func (h *Handler) createBillingPortal(w http.ResponseWriter, r *http.Request) {
	var req model.PortalRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	url, err := h.Billing.PortalURL(r.Context(), req)
	respond(w, http.StatusOK, map[string]string{"url": url}, err)
}

// GET /api/coupons
func (h *Handler) listCoupons(w http.ResponseWriter, r *http.Request) {
	out, err := h.Catalog.ListCoupons(r.Context())
	respond(w, http.StatusOK, out, err)
}

// POST /api/coupons: tạo coupon rồi promotion code (mã khách gõ trên trang Checkout).
func (h *Handler) createCoupon(w http.ResponseWriter, r *http.Request) {
	var req model.CouponCreate
	if !decodeJSON(w, r, &req) {
		return
	}
	out, err := h.Catalog.CreateCoupon(r.Context(), req)
	respond(w, http.StatusCreated, out, err)
}

// GET /api/balance: số dư theo tiền tệ quyết toán của tài khoản (có thể là USD dù khách trả VND).
func (h *Handler) getBalance(w http.ResponseWriter, r *http.Request) {
	out, err := h.Billing.Balance(r.Context())
	respond(w, http.StatusOK, out, err)
}

// POST /api/webhook: Stripe báo kết quả. Đây là nguồn sự thật cho "paid" và cho tiền hoàn làm ngoài app.
func (h *Handler) webhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = h.Webhook.Handle(r.Context(), payload, r.Header.Get("Stripe-Signature"))
	var ve *model.ValidationError
	switch {
	case errors.As(err, &ve):
		log.Printf("webhook: %v", err)
		w.WriteHeader(http.StatusBadRequest)
	case err != nil:
		log.Printf("webhook: %v", err)
		w.WriteHeader(http.StatusInternalServerError) // Stripe sẽ gửi lại
	default:
		w.WriteHeader(http.StatusOK)
	}
}

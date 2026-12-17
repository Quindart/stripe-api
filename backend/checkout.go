package main

import (
	"log"
	"net/http"

	"github.com/stripe/stripe-go/v87"
)

// POST /api/checkout: lưu đơn "pending" rồi tạo Checkout Session (payment hoặc subscription).
func (a *App) createCheckout(w http.ResponseWriter, r *http.Request) {
	var req checkoutRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx := r.Context()

	mode, currency, amount, desc := "payment", "vnd", req.Amount, req.Description
	var productID *string
	var line *stripe.CheckoutSessionCreateLineItemParams
	if req.ProductID != "" {
		p, err := a.stripe.V1Products.Retrieve(ctx, req.ProductID, &stripe.ProductRetrieveParams{
			Expand: []*string{stripe.String("default_price")},
		})
		if err != nil {
			writeStripeError(w, "get product", err)
			return
		}
		d, ok := productDTO(p)
		if !ok || !p.Active {
			writeError(w, http.StatusBadRequest, "sản phẩm không còn bán")
			return
		}
		if d.Interval != nil {
			mode = "subscription"
		}
		currency, amount, desc, productID = d.Currency, d.Amount, d.Name, &d.ID
		line = &stripe.CheckoutSessionCreateLineItemParams{Price: stripe.String(d.PriceID), Quantity: stripe.Int64(1)}
	} else {
		name := desc
		if name == "" {
			name = "Thanh toán test"
		}
		line = &stripe.CheckoutSessionCreateLineItemParams{
			Quantity: stripe.Int64(1),
			PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
				Currency:    stripe.String("vnd"), // VND là zero-decimal: amount = số đồng
				UnitAmount:  stripe.Int64(amount),
				ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{Name: stripe.String(name)},
			},
		}
	}

	var orderID string
	err := a.db.QueryRow(ctx,
		`INSERT INTO orders (amount, currency, description, customer_id, product_id, mode)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		amount, currency, desc, req.CustomerID, productID, mode).Scan(&orderID)
	if err != nil {
		log.Printf("insert order: %v", err)
		writeError(w, http.StatusInternalServerError, "không lưu được đơn hàng")
		return
	}

	sess, err := a.stripe.V1CheckoutSessions.Create(ctx, &stripe.CheckoutSessionCreateParams{
		Mode:                stripe.String(mode),
		Customer:            stripe.String(req.CustomerID),
		ClientReferenceID:   stripe.String(orderID),
		Metadata:            map[string]string{"order_id": orderID},
		AllowPromotionCodes: stripe.Bool(true),
		SuccessURL:          stripe.String(a.frontendURL + "/?order_id=" + orderID),
		CancelURL:           stripe.String(a.frontendURL + "/?order_id=" + orderID + "&canceled=1"),
		LineItems:           []*stripe.CheckoutSessionCreateLineItemParams{line},
	})
	if err != nil {
		// Stripe từ chối (vd. số tiền quá nhỏ, khách không tồn tại): bỏ đơn đi, không để rác trong danh sách.
		_, _ = a.db.Exec(ctx, `DELETE FROM orders WHERE id = $1`, orderID)
		writeStripeError(w, "create session", err)
		return
	}
	if _, err := a.db.Exec(ctx, `UPDATE orders SET stripe_session_id = $1 WHERE id = $2`, sess.ID, orderID); err != nil {
		log.Printf("save session id: %v", err)
	}
	writeJSON(w, http.StatusOK, map[string]string{"order_id": orderID, "url": sess.URL})
}

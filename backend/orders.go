package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stripe/stripe-go/v87"
)

func (a *App) loadOrder(ctx context.Context, id string) (Order, error) {
	return scanOrder(a.db.QueryRow(ctx, `SELECT `+orderCols+` FROM orders WHERE id::text = $1`, id))
}

func (a *App) orderOr404(w http.ResponseWriter, r *http.Request) (Order, bool) {
	o, err := a.loadOrder(r.Context(), r.PathValue("id"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "không tìm thấy đơn hàng")
		return o, false
	}
	if err != nil {
		log.Printf("get order: %v", err)
		writeError(w, http.StatusInternalServerError, "không đọc được đơn hàng")
		return o, false
	}
	return o, true
}

// GET /api/orders?customer_id=
func (a *App) listOrders(w http.ResponseWriter, r *http.Request) {
	q := `SELECT ` + orderCols + ` FROM orders`
	var args []any
	if c := r.URL.Query().Get("customer_id"); c != "" {
		q += ` WHERE customer_id = $1`
		args = append(args, c)
	}
	rows, err := a.db.Query(r.Context(), q+` ORDER BY created_at DESC LIMIT 50`, args...)
	if err != nil {
		log.Printf("list orders: %v", err)
		writeError(w, http.StatusInternalServerError, "không đọc được danh sách đơn")
		return
	}
	defer rows.Close()
	orders := []Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			log.Printf("scan order: %v", err)
			writeError(w, http.StatusInternalServerError, "không đọc được danh sách đơn")
			return
		}
		orders = append(orders, o)
	}
	writeJSON(w, http.StatusOK, orders)
}

// GET /api/orders/{id}
func (a *App) getOrder(w http.ResponseWriter, r *http.Request) {
	if o, ok := a.orderOr404(w, r); ok {
		writeJSON(w, http.StatusOK, o)
	}
}

type RefundDTO struct {
	ID      string    `json:"id"`
	Amount  int64     `json:"amount"`
	Status  string    `json:"status"`
	Created time.Time `json:"created"`
}

type PaymentDetail struct {
	Status         string      `json:"status"`
	CardBrand      *string     `json:"card_brand"`
	CardLast4      *string     `json:"card_last4"`
	ReceiptURL     *string     `json:"receipt_url"`
	FailureMessage *string     `json:"failure_message"`
	AmountRefunded int64       `json:"amount_refunded"`
	Refunds        []RefundDTO `json:"refunds"`
}

func paymentDTO(pi *stripe.PaymentIntent, refunds []*stripe.Refund) PaymentDetail {
	d := PaymentDetail{Status: string(pi.Status), Refunds: []RefundDTO{}}
	if pi.LastPaymentError != nil && pi.LastPaymentError.Msg != "" {
		d.FailureMessage = ptr(pi.LastPaymentError.Msg)
	}
	if ch := pi.LatestCharge; ch != nil {
		d.AmountRefunded = ch.AmountRefunded
		if ch.ReceiptURL != "" {
			d.ReceiptURL = ptr(ch.ReceiptURL)
		}
		if ch.FailureMessage != "" {
			d.FailureMessage = ptr(ch.FailureMessage)
		}
		if pm := ch.PaymentMethodDetails; pm != nil && pm.Card != nil {
			d.CardBrand = ptr(string(pm.Card.Brand))
			d.CardLast4 = ptr(pm.Card.Last4)
		}
	}
	for _, rf := range refunds {
		d.Refunds = append(d.Refunds, RefundDTO{ID: rf.ID, Amount: rf.Amount, Status: string(rf.Status), Created: unixTime(rf.Created)})
	}
	return d
}

// GET /api/orders/{id}/payment
func (a *App) getOrderPayment(w http.ResponseWriter, r *http.Request) {
	o, ok := a.orderOr404(w, r)
	if !ok {
		return
	}
	if o.Mode != "payment" || o.PaymentIntentID == nil {
		writeError(w, http.StatusNotFound, "đơn này chưa có thanh toán một lần trên Stripe")
		return
	}
	ctx := r.Context()
	pi, err := a.stripe.V1PaymentIntents.Retrieve(ctx, *o.PaymentIntentID, &stripe.PaymentIntentRetrieveParams{
		Expand: []*string{stripe.String("latest_charge")},
	})
	if err != nil {
		writeStripeError(w, "get payment intent", err)
		return
	}
	var refunds []*stripe.Refund
	for rf, err := range a.stripe.V1Refunds.List(ctx, &stripe.RefundListParams{ListParams: listLimit(20), PaymentIntent: o.PaymentIntentID}).All(ctx) {
		if err != nil {
			writeStripeError(w, "list refunds", err)
			return
		}
		refunds = append(refunds, rf)
	}
	writeJSON(w, http.StatusOK, paymentDTO(pi, refunds))
}

// POST /api/orders/{id}/refund
func (a *App) refundOrder(w http.ResponseWriter, r *http.Request) {
	var req refundRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	o, ok := a.orderOr404(w, r)
	if !ok {
		return
	}
	if o.Mode != "payment" || o.Status != "paid" || o.PaymentIntentID == nil {
		writeError(w, http.StatusBadRequest, "chỉ hoàn tiền được cho đơn thanh toán một lần đã trả")
		return
	}
	paid := o.Amount
	if o.AmountPaid != nil {
		paid = *o.AmountPaid
	}
	amount, err := resolveRefund(req.Amount, paid, o.RefundedAmount)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx := r.Context()
	if _, err := a.stripe.V1Refunds.Create(ctx, &stripe.RefundCreateParams{
		PaymentIntent: o.PaymentIntentID,
		Amount:        stripe.Int64(amount),
	}); err != nil {
		writeStripeError(w, "create refund", err)
		return
	}
	if _, err := a.db.Exec(ctx, refundSQL, o.RefundedAmount+amount, *o.PaymentIntentID); err != nil {
		log.Printf("save refund: %v", err) // webhook charge.refunded sẽ cập nhật lại
	}
	if o, err = a.loadOrder(ctx, o.ID); err != nil {
		log.Printf("reload order: %v", err)
		writeError(w, http.StatusInternalServerError, "đã hoàn tiền nhưng không đọc lại được đơn")
		return
	}
	writeJSON(w, http.StatusOK, o)
}

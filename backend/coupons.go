package main

import (
	"log"
	"net/http"

	"github.com/stripe/stripe-go/v87"
)

type Coupon struct {
	ID               string   `json:"id"`
	Code             string   `json:"code"`
	PercentOff       *float64 `json:"percent_off"`
	AmountOff        *int64   `json:"amount_off"`
	Currency         *string  `json:"currency"`
	Duration         string   `json:"duration"`
	DurationInMonths *int64   `json:"duration_in_months"`
}

func couponDTO(pc *stripe.PromotionCode) Coupon {
	d := Coupon{ID: pc.ID, Code: pc.Code}
	if pc.Promotion == nil || pc.Promotion.Coupon == nil {
		return d
	}
	c := pc.Promotion.Coupon
	d.Duration = string(c.Duration)
	if c.PercentOff > 0 {
		d.PercentOff = ptr(c.PercentOff)
	}
	if c.AmountOff > 0 {
		d.AmountOff = ptr(c.AmountOff)
		d.Currency = ptr(string(c.Currency))
	}
	if c.DurationInMonths > 0 {
		d.DurationInMonths = ptr(c.DurationInMonths)
	}
	return d
}

// GET /api/coupons
func (a *App) listCoupons(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	params := &stripe.PromotionCodeListParams{
		ListParams: listLimit(50),
		Active:     stripe.Bool(true),
		Expand:     []*string{stripe.String("data.promotion.coupon")},
	}
	out := []Coupon{}
	for pc, err := range a.stripe.V1PromotionCodes.List(ctx, params).All(ctx) {
		if err != nil {
			writeStripeError(w, "list promotion codes", err)
			return
		}
		out = append(out, couponDTO(pc))
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/coupons: tạo coupon rồi promotion code (mã khách gõ trên trang Checkout).
func (a *App) createCoupon(w http.ResponseWriter, r *http.Request) {
	var req couponRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx := r.Context()
	cp := &stripe.CouponCreateParams{
		Name:             stripe.String(req.Code),
		Duration:         stripe.String(req.Duration),
		DurationInMonths: req.DurationInMonths,
		PercentOff:       req.PercentOff,
	}
	if req.AmountOff != nil {
		cp.AmountOff, cp.Currency = req.AmountOff, stripe.String("vnd")
	}
	coupon, err := a.stripe.V1Coupons.Create(ctx, cp)
	if err != nil {
		writeStripeError(w, "create coupon", err)
		return
	}
	pc, err := a.stripe.V1PromotionCodes.Create(ctx, &stripe.PromotionCodeCreateParams{
		Code:      stripe.String(req.Code),
		Promotion: &stripe.PromotionCodeCreatePromotionParams{Type: stripe.String("coupon"), Coupon: stripe.String(coupon.ID)},
		Expand:    []*string{stripe.String("promotion.coupon")},
	})
	if err != nil {
		// Mã trùng chẳng hạn: xoá coupon vừa tạo để không để rác.
		if _, derr := a.stripe.V1Coupons.Delete(ctx, coupon.ID, nil); derr != nil {
			log.Printf("delete orphan coupon %s: %v", coupon.ID, derr)
		}
		writeStripeError(w, "create promotion code", err)
		return
	}
	writeJSON(w, http.StatusCreated, couponDTO(pc))
}

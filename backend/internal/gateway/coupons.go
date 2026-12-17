package gateway

import (
	"context"
	"log"

	"github.com/stripe/stripe-go/v87"

	"stripe-api/internal/model"
)

func couponFromStripe(pc *stripe.PromotionCode) model.Coupon {
	d := model.Coupon{ID: pc.ID, Code: pc.Code}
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

func (g *StripeGateway) ListCoupons(ctx context.Context) ([]model.Coupon, error) {
	params := &stripe.PromotionCodeListParams{
		ListParams: listLimit(50),
		Active:     stripe.Bool(true),
		Expand:     []*string{stripe.String("data.promotion.coupon")},
	}
	out := []model.Coupon{}
	for pc, err := range g.c.V1PromotionCodes.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, external(err)
		}
		out = append(out, couponFromStripe(pc))
	}
	return out, nil
}

// CreateCoupon tạo coupon rồi promotion code (mã khách gõ trên trang Checkout).
func (g *StripeGateway) CreateCoupon(ctx context.Context, req model.CouponCreate) (model.Coupon, error) {
	cp := &stripe.CouponCreateParams{
		Name:             stripe.String(req.Code),
		Duration:         stripe.String(req.Duration),
		DurationInMonths: req.DurationInMonths,
		PercentOff:       req.PercentOff,
	}
	if req.AmountOff != nil {
		cp.AmountOff, cp.Currency = req.AmountOff, stripe.String(model.CurrencyVND)
	}
	coupon, err := g.c.V1Coupons.Create(ctx, cp)
	if err != nil {
		return model.Coupon{}, external(err)
	}
	pc, err := g.c.V1PromotionCodes.Create(ctx, &stripe.PromotionCodeCreateParams{
		Code:      stripe.String(req.Code),
		Promotion: &stripe.PromotionCodeCreatePromotionParams{Type: stripe.String("coupon"), Coupon: stripe.String(coupon.ID)},
		Expand:    []*string{stripe.String("promotion.coupon")},
	})
	if err != nil {
		// Mã trùng chẳng hạn: xoá coupon vừa tạo để không để rác.
		if _, derr := g.c.V1Coupons.Delete(ctx, coupon.ID, nil); derr != nil {
			log.Printf("delete orphan coupon %s: %v", coupon.ID, derr)
		}
		return model.Coupon{}, external(err)
	}
	return couponFromStripe(pc), nil
}

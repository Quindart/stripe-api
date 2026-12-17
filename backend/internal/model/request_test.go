package model

import (
	"strings"
	"testing"
)

func i64(v int64) *int64     { return &v }
func f64(v float64) *float64 { return &v }
func str(v string) *string   { return &v }

func TestCheckoutRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		req     CheckoutRequest
		wantErr bool
	}{
		{"amount ok", CheckoutRequest{CustomerID: "cus_1", Amount: 50000}, false},
		{"product ok", CheckoutRequest{CustomerID: " cus_1 ", ProductID: "prod_1"}, false},
		{"no customer", CheckoutRequest{Amount: 50000}, true},
		{"bad customer", CheckoutRequest{CustomerID: "abc", Amount: 50000}, true},
		{"both product and amount", CheckoutRequest{CustomerID: "cus_1", ProductID: "prod_1", Amount: 1}, true},
		{"bad product id", CheckoutRequest{CustomerID: "cus_1", ProductID: "abc"}, true},
		{"amount zero", CheckoutRequest{CustomerID: "cus_1"}, true},
		{"amount too big", CheckoutRequest{CustomerID: "cus_1", Amount: 100_000_000}, true},
		{"description too long", CheckoutRequest{CustomerID: "cus_1", Amount: 1, Description: strings.Repeat("á", 201)}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.Validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}

func TestCustomerRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		req     CustomerCreate
		wantErr bool
	}{
		{"ok", CustomerCreate{Name: "An", Email: "an@example.com"}, false},
		{"no name ok", CustomerCreate{Email: " an@example.com "}, false},
		{"no email", CustomerCreate{Name: "An"}, true},
		{"bad email", CustomerCreate{Email: "an@"}, true},
		{"display-name email rejected", CustomerCreate{Email: "An <an@example.com>"}, true},
		{"name too long", CustomerCreate{Name: strings.Repeat("a", 101), Email: "a@b.co"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.Validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}

func TestProductRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		req     ProductCreate
		wantErr bool
	}{
		{"one-time", ProductCreate{Name: "Áo", Amount: 150000}, false},
		{"monthly", ProductCreate{Name: "Gói", Amount: 99000, Interval: str("month")}, false},
		{"yearly", ProductCreate{Name: "Gói", Amount: 990000, Interval: str("year")}, false},
		{"empty interval means one-time", ProductCreate{Name: "Áo", Amount: 1, Interval: str("")}, false},
		{"weekly rejected", ProductCreate{Name: "Gói", Amount: 1, Interval: str("week")}, true},
		{"no name", ProductCreate{Name: "  ", Amount: 1}, true},
		{"amount zero", ProductCreate{Name: "Áo"}, true},
		{"amount too big", ProductCreate{Name: "Áo", Amount: MaxAmount + 1}, true},
		{"description too long", ProductCreate{Name: "Áo", Amount: 1, Description: strings.Repeat("a", 501)}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.Validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
	r := ProductCreate{Name: "Áo", Amount: 1, Interval: str("")}
	_ = r.Validate()
	if r.Interval != nil {
		t.Fatalf("empty interval should be normalized to nil, got %q", *r.Interval)
	}
}

func TestResolveRefund(t *testing.T) {
	cases := []struct {
		name      string
		requested *int64
		paid      int64
		refunded  int64
		want      int64
		wantErr   bool
	}{
		{"full when empty", nil, 50000, 0, 50000, false},
		{"remaining when empty", nil, 50000, 20000, 30000, false},
		{"partial", i64(10000), 50000, 0, 10000, false},
		{"exact remaining", i64(30000), 50000, 20000, 30000, false},
		{"more than remaining", i64(30001), 50000, 20000, 0, true},
		{"zero", i64(0), 50000, 0, 0, true},
		{"already fully refunded", nil, 50000, 50000, 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ResolveRefund(c.requested, c.paid, c.refunded)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
			if got != c.want {
				t.Fatalf("got %d, want %d", got, c.want)
			}
		})
	}
}

func TestCouponRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		req     CouponCreate
		wantErr bool
	}{
		{"percent once", CouponCreate{Code: "giam10", PercentOff: f64(10), Duration: "once"}, false},
		{"amount forever", CouponCreate{Code: "BOT20K", AmountOff: i64(20000), Duration: "forever"}, false},
		{"repeating 3 months", CouponCreate{Code: "BA-THANG", PercentOff: f64(50), Duration: "repeating", DurationInMonths: i64(3)}, false},
		{"neither off", CouponCreate{Code: "ABC", Duration: "once"}, true},
		{"both off", CouponCreate{Code: "ABC", PercentOff: f64(10), AmountOff: i64(1), Duration: "once"}, true},
		{"percent over 100", CouponCreate{Code: "ABC", PercentOff: f64(101), Duration: "once"}, true},
		{"percent zero", CouponCreate{Code: "ABC", PercentOff: f64(0), Duration: "once"}, true},
		{"amount too big", CouponCreate{Code: "ABC", AmountOff: i64(MaxAmount + 1), Duration: "once"}, true},
		{"bad duration", CouponCreate{Code: "ABC", PercentOff: f64(10), Duration: "weekly"}, true},
		{"repeating without months", CouponCreate{Code: "ABC", PercentOff: f64(10), Duration: "repeating"}, true},
		{"months without repeating", CouponCreate{Code: "ABC", PercentOff: f64(10), Duration: "once", DurationInMonths: i64(2)}, true},
		{"months over 36", CouponCreate{Code: "ABC", PercentOff: f64(10), Duration: "repeating", DurationInMonths: i64(37)}, true},
		{"code too short", CouponCreate{Code: "AB", PercentOff: f64(10), Duration: "once"}, true},
		{"code with space", CouponCreate{Code: "GIAM 10", PercentOff: f64(10), Duration: "once"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.Validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
	r := CouponCreate{Code: " giam10 ", PercentOff: f64(10), Duration: "once"}
	if err := r.Validate(); err != nil || r.Code != "GIAM10" {
		t.Fatalf("code should be trimmed and uppercased, got %q (err %v)", r.Code, err)
	}
}

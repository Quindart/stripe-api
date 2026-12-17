package main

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
		req     checkoutRequest
		wantErr bool
	}{
		{"amount ok", checkoutRequest{CustomerID: "cus_1", Amount: 50000}, false},
		{"product ok", checkoutRequest{CustomerID: " cus_1 ", ProductID: "prod_1"}, false},
		{"no customer", checkoutRequest{Amount: 50000}, true},
		{"bad customer", checkoutRequest{CustomerID: "abc", Amount: 50000}, true},
		{"both product and amount", checkoutRequest{CustomerID: "cus_1", ProductID: "prod_1", Amount: 1}, true},
		{"bad product id", checkoutRequest{CustomerID: "cus_1", ProductID: "abc"}, true},
		{"amount zero", checkoutRequest{CustomerID: "cus_1"}, true},
		{"amount too big", checkoutRequest{CustomerID: "cus_1", Amount: 100_000_000}, true},
		{"description too long", checkoutRequest{CustomerID: "cus_1", Amount: 1, Description: strings.Repeat("á", 201)}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}

func TestCustomerRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		req     customerRequest
		wantErr bool
	}{
		{"ok", customerRequest{Name: "An", Email: "an@example.com"}, false},
		{"no name ok", customerRequest{Email: " an@example.com "}, false},
		{"no email", customerRequest{Name: "An"}, true},
		{"bad email", customerRequest{Email: "an@"}, true},
		{"display-name email rejected", customerRequest{Email: "An <an@example.com>"}, true},
		{"name too long", customerRequest{Name: strings.Repeat("a", 101), Email: "a@b.co"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}

func TestProductRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		req     productRequest
		wantErr bool
	}{
		{"one-time", productRequest{Name: "Áo", Amount: 150000}, false},
		{"monthly", productRequest{Name: "Gói", Amount: 99000, Interval: str("month")}, false},
		{"yearly", productRequest{Name: "Gói", Amount: 990000, Interval: str("year")}, false},
		{"empty interval means one-time", productRequest{Name: "Áo", Amount: 1, Interval: str("")}, false},
		{"weekly rejected", productRequest{Name: "Gói", Amount: 1, Interval: str("week")}, true},
		{"no name", productRequest{Name: "  ", Amount: 1}, true},
		{"amount zero", productRequest{Name: "Áo"}, true},
		{"amount too big", productRequest{Name: "Áo", Amount: maxAmount + 1}, true},
		{"description too long", productRequest{Name: "Áo", Amount: 1, Description: strings.Repeat("a", 501)}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
	r := productRequest{Name: "Áo", Amount: 1, Interval: str("")}
	_ = r.validate()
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
			got, err := resolveRefund(c.requested, c.paid, c.refunded)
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
		req     couponRequest
		wantErr bool
	}{
		{"percent once", couponRequest{Code: "giam10", PercentOff: f64(10), Duration: "once"}, false},
		{"amount forever", couponRequest{Code: "BOT20K", AmountOff: i64(20000), Duration: "forever"}, false},
		{"repeating 3 months", couponRequest{Code: "BA-THANG", PercentOff: f64(50), Duration: "repeating", DurationInMonths: i64(3)}, false},
		{"neither off", couponRequest{Code: "ABC", Duration: "once"}, true},
		{"both off", couponRequest{Code: "ABC", PercentOff: f64(10), AmountOff: i64(1), Duration: "once"}, true},
		{"percent over 100", couponRequest{Code: "ABC", PercentOff: f64(101), Duration: "once"}, true},
		{"percent zero", couponRequest{Code: "ABC", PercentOff: f64(0), Duration: "once"}, true},
		{"amount too big", couponRequest{Code: "ABC", AmountOff: i64(maxAmount + 1), Duration: "once"}, true},
		{"bad duration", couponRequest{Code: "ABC", PercentOff: f64(10), Duration: "weekly"}, true},
		{"repeating without months", couponRequest{Code: "ABC", PercentOff: f64(10), Duration: "repeating"}, true},
		{"months without repeating", couponRequest{Code: "ABC", PercentOff: f64(10), Duration: "once", DurationInMonths: i64(2)}, true},
		{"months over 36", couponRequest{Code: "ABC", PercentOff: f64(10), Duration: "repeating", DurationInMonths: i64(37)}, true},
		{"code too short", couponRequest{Code: "AB", PercentOff: f64(10), Duration: "once"}, true},
		{"code with space", couponRequest{Code: "GIAM 10", PercentOff: f64(10), Duration: "once"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.validate()
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
	r := couponRequest{Code: " giam10 ", PercentOff: f64(10), Duration: "once"}
	if err := r.validate(); err != nil || r.Code != "GIAM10" {
		t.Fatalf("code should be trimmed and uppercased, got %q (err %v)", r.Code, err)
	}
}

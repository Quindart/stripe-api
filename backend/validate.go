package main

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
)

const maxAmount = 99_999_999 // giới hạn 8 chữ số của Stripe

func validAmount(n int64) bool { return n >= 1 && n <= maxAmount }

func isID(s, prefix string) bool { return strings.HasPrefix(s, prefix) && len(s) > len(prefix) }

func tooLong(s string, max int) bool { return len([]rune(s)) > max }

var errAmount = errors.New("số tiền phải từ 1 đến 99.999.999 VND")

type checkoutRequest struct {
	CustomerID  string `json:"customer_id"`
	ProductID   string `json:"product_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
}

func (r *checkoutRequest) validate() error {
	r.CustomerID = strings.TrimSpace(r.CustomerID)
	r.ProductID = strings.TrimSpace(r.ProductID)
	r.Description = strings.TrimSpace(r.Description)
	if !isID(r.CustomerID, "cus_") {
		return errors.New("chưa chọn khách hàng")
	}
	if r.ProductID != "" {
		if r.Amount != 0 {
			return errors.New("chỉ gửi product_id hoặc amount, không gửi cả hai")
		}
		if !isID(r.ProductID, "prod_") {
			return errors.New("product_id không hợp lệ")
		}
		return nil
	}
	if !validAmount(r.Amount) {
		return errAmount
	}
	if tooLong(r.Description, 200) {
		return errors.New("mô tả tối đa 200 ký tự")
	}
	return nil
}

type customerRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (r *customerRequest) validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(r.Email)
	if tooLong(r.Name, 100) {
		return errors.New("tên tối đa 100 ký tự")
	}
	addr, err := mail.ParseAddress(r.Email)
	if err != nil || addr.Address != r.Email {
		return errors.New("email không hợp lệ")
	}
	return nil
}

type productRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Amount      int64   `json:"amount"`
	Interval    *string `json:"interval"`
}

func (r *productRequest) validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	if r.Interval != nil && *r.Interval == "" {
		r.Interval = nil
	}
	if r.Name == "" || tooLong(r.Name, 100) {
		return errors.New("tên sản phẩm phải có, tối đa 100 ký tự")
	}
	if tooLong(r.Description, 500) {
		return errors.New("mô tả tối đa 500 ký tự")
	}
	if !validAmount(r.Amount) {
		return errAmount
	}
	if r.Interval != nil && *r.Interval != "month" && *r.Interval != "year" {
		return errors.New("chu kỳ chỉ được là month hoặc year")
	}
	return nil
}

type refundRequest struct {
	Amount *int64 `json:"amount"`
}

// resolveRefund trả số tiền sẽ hoàn: bỏ trống thì hoàn phần còn lại.
func resolveRefund(requested *int64, paid, refunded int64) (int64, error) {
	remaining := paid - refunded
	if remaining <= 0 {
		return 0, errors.New("đơn đã được hoàn hết")
	}
	if requested == nil {
		return remaining, nil
	}
	if *requested < 1 || *requested > remaining {
		return 0, fmt.Errorf("số tiền hoàn phải từ 1 đến %d", remaining)
	}
	return *requested, nil
}

var couponCode = regexp.MustCompile(`^[A-Z0-9_-]{3,30}$`)

type couponRequest struct {
	Code             string   `json:"code"`
	PercentOff       *float64 `json:"percent_off"`
	AmountOff        *int64   `json:"amount_off"`
	Duration         string   `json:"duration"`
	DurationInMonths *int64   `json:"duration_in_months"`
}

func (r *couponRequest) validate() error {
	r.Code = strings.ToUpper(strings.TrimSpace(r.Code))
	if !couponCode.MatchString(r.Code) {
		return errors.New("mã gồm 3–30 ký tự: chữ, số, - hoặc _")
	}
	if (r.PercentOff == nil) == (r.AmountOff == nil) {
		return errors.New("chọn đúng một kiểu giảm: phần trăm hoặc số tiền")
	}
	if r.PercentOff != nil && (*r.PercentOff <= 0 || *r.PercentOff > 100) {
		return errors.New("phần trăm giảm phải lớn hơn 0 và tối đa 100")
	}
	if r.AmountOff != nil && !validAmount(*r.AmountOff) {
		return errAmount
	}
	switch r.Duration {
	case "repeating":
		if r.DurationInMonths == nil || *r.DurationInMonths < 1 || *r.DurationInMonths > 36 {
			return errors.New("số tháng áp dụng phải từ 1 đến 36")
		}
	case "once", "forever":
		if r.DurationInMonths != nil {
			return errors.New("chỉ ghi số tháng khi chọn áp dụng N tháng")
		}
	default:
		return errors.New("thời hạn chỉ được là once, forever hoặc repeating")
	}
	return nil
}

type portalRequest struct {
	CustomerID string `json:"customer_id"`
}

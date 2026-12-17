package model

import (
	"net/mail"
	"regexp"
	"strings"
)

const MaxAmount = 99_999_999 // giới hạn 8 chữ số của Stripe

func ValidAmount(n int64) bool { return n >= 1 && n <= MaxAmount }

func IsID(s, prefix string) bool { return strings.HasPrefix(s, prefix) && len(s) > len(prefix) }

func tooLong(s string, max int) bool { return len([]rune(s)) > max }

var errAmount = Invalid("số tiền phải từ 1 đến 99.999.999 VND")

type CheckoutRequest struct {
	CustomerID  string `json:"customer_id"`
	ProductID   string `json:"product_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
}

func (r *CheckoutRequest) Validate() error {
	r.CustomerID = strings.TrimSpace(r.CustomerID)
	r.ProductID = strings.TrimSpace(r.ProductID)
	r.Description = strings.TrimSpace(r.Description)
	if !IsID(r.CustomerID, "cus_") {
		return Invalid("chưa chọn khách hàng")
	}
	if r.ProductID != "" {
		if r.Amount != 0 {
			return Invalid("chỉ gửi product_id hoặc amount, không gửi cả hai")
		}
		if !IsID(r.ProductID, "prod_") {
			return Invalid("product_id không hợp lệ")
		}
		return nil
	}
	if !ValidAmount(r.Amount) {
		return errAmount
	}
	if tooLong(r.Description, 200) {
		return Invalid("mô tả tối đa 200 ký tự")
	}
	return nil
}

type CustomerCreate struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (r *CustomerCreate) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(r.Email)
	if tooLong(r.Name, 100) {
		return Invalid("tên tối đa 100 ký tự")
	}
	addr, err := mail.ParseAddress(r.Email)
	if err != nil || addr.Address != r.Email {
		return Invalid("email không hợp lệ")
	}
	return nil
}

type ProductCreate struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Amount      int64   `json:"amount"`
	Interval    *string `json:"interval"`
}

func (r *ProductCreate) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	if r.Interval != nil && *r.Interval == "" {
		r.Interval = nil
	}
	if r.Name == "" || tooLong(r.Name, 100) {
		return Invalid("tên sản phẩm phải có, tối đa 100 ký tự")
	}
	if tooLong(r.Description, 500) {
		return Invalid("mô tả tối đa 500 ký tự")
	}
	if !ValidAmount(r.Amount) {
		return errAmount
	}
	if r.Interval != nil && *r.Interval != "month" && *r.Interval != "year" {
		return Invalid("chu kỳ chỉ được là month hoặc year")
	}
	return nil
}

type RefundRequest struct {
	Amount *int64 `json:"amount"`
}

// ResolveRefund trả số tiền sẽ hoàn: bỏ trống thì hoàn phần còn lại.
func ResolveRefund(requested *int64, paid, refunded int64) (int64, error) {
	remaining := paid - refunded
	if remaining <= 0 {
		return 0, Invalid("đơn đã được hoàn hết")
	}
	if requested == nil {
		return remaining, nil
	}
	if *requested < 1 || *requested > remaining {
		return 0, Invalidf("số tiền hoàn phải từ 1 đến %d", remaining)
	}
	return *requested, nil
}

var couponCode = regexp.MustCompile(`^[A-Z0-9_-]{3,30}$`)

type CouponCreate struct {
	Code             string   `json:"code"`
	PercentOff       *float64 `json:"percent_off"`
	AmountOff        *int64   `json:"amount_off"`
	Duration         string   `json:"duration"`
	DurationInMonths *int64   `json:"duration_in_months"`
}

func (r *CouponCreate) Validate() error {
	r.Code = strings.ToUpper(strings.TrimSpace(r.Code))
	if !couponCode.MatchString(r.Code) {
		return Invalid("mã gồm 3–30 ký tự: chữ, số, - hoặc _")
	}
	if (r.PercentOff == nil) == (r.AmountOff == nil) {
		return Invalid("chọn đúng một kiểu giảm: phần trăm hoặc số tiền")
	}
	if r.PercentOff != nil && (*r.PercentOff <= 0 || *r.PercentOff > 100) {
		return Invalid("phần trăm giảm phải lớn hơn 0 và tối đa 100")
	}
	if r.AmountOff != nil && !ValidAmount(*r.AmountOff) {
		return errAmount
	}
	switch r.Duration {
	case "repeating":
		if r.DurationInMonths == nil || *r.DurationInMonths < 1 || *r.DurationInMonths > 36 {
			return Invalid("số tháng áp dụng phải từ 1 đến 36")
		}
	case "once", "forever":
		if r.DurationInMonths != nil {
			return Invalid("chỉ ghi số tháng khi chọn áp dụng N tháng")
		}
	default:
		return Invalid("thời hạn chỉ được là once, forever hoặc repeating")
	}
	return nil
}

type PortalRequest struct {
	CustomerID string `json:"customer_id"`
}

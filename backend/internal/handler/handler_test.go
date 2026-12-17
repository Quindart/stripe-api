package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"stripe-api/internal/model"
	"stripe-api/internal/service"
)

func TestWriteErrMapsErrorTypes(t *testing.T) {
	cases := []struct {
		err      error
		status   int
		wantBody string
	}{
		{model.Invalid("chưa chọn khách hàng"), 400, `{"error":"chưa chọn khách hàng"}`},
		{model.NotFound("không tìm thấy đơn hàng"), 404, `{"error":"không tìm thấy đơn hàng"}`},
		{&model.ExternalError{Msg: "No such customer: 'cus_x'", Err: errors.New("x")}, 502, `{"error":"Stripe: No such customer: 'cus_x'"}`},
		{model.Internal("không lưu được đơn hàng", errors.New("db")), 500, `{"error":"không lưu được đơn hàng"}`},
		{errors.New("boom"), 500, `{"error":"lỗi máy chủ"}`},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		writeErr(rec, c.err)
		if rec.Code != c.status || strings.TrimSpace(rec.Body.String()) != c.wantBody || rec.Header().Get("Content-Type") != "application/json" {
			t.Errorf("%v: got %d %s", c.err, rec.Code, rec.Body.String())
		}
	}
}

func TestRoutesValidateBeforeCallingDependencies(t *testing.T) {
	h := &Handler{
		Checkout: service.NewCheckoutService(nil, nil, ""),
		Billing:  service.NewBillingService(nil, ""),
		Catalog:  service.NewCatalogService(nil),
	}
	routes := h.Routes()
	cases := []struct {
		method, path, body string
		status             int
		wantBody           string
	}{
		{"POST", "/api/checkout", `{"amount":50000}`, 400, `{"error":"chưa chọn khách hàng"}`},
		{"POST", "/api/checkout", `not json`, 400, `{"error":"body không phải JSON hợp lệ"}`},
		{"GET", "/api/subscriptions", ``, 400, `{"error":"chưa chọn khách hàng"}`},
		{"POST", "/api/subscriptions/abc/cancel", ``, 400, `{"error":"subscription id không hợp lệ"}`},
		{"DELETE", "/api/products/abc", ``, 400, `{"error":"product id không hợp lệ"}`},
		{"POST", "/api/customers", `{"email":"sai"}`, 400, `{"error":"email không hợp lệ"}`},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))
		if rec.Code != c.status || strings.TrimSpace(rec.Body.String()) != c.wantBody {
			t.Errorf("%s %s: got %d %s", c.method, c.path, rec.Code, rec.Body.String())
		}
	}
}

func TestWebhookBadSignatureIs400WithoutBody(t *testing.T) {
	h := &Handler{Webhook: service.NewWebhookService(nil, badSigGateway{})}
	rec := httptest.NewRecorder()
	h.Routes().ServeHTTP(rec, httptest.NewRequest("POST", "/api/webhook", strings.NewReader(`{}`)))
	if rec.Code != http.StatusBadRequest || rec.Body.Len() != 0 {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

type badSigGateway struct{ service.PaymentGateway }

func (badSigGateway) ParseWebhook([]byte, string) (model.WebhookEvent, error) {
	return model.WebhookEvent{}, model.Invalid("chữ ký webhook không hợp lệ")
}

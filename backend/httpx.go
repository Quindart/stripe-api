package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/stripe/stripe-go/v87"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeStripeError trả 502 kèm thông báo Stripe (vd. số tiền dưới mức tối thiểu, portal chưa cấu hình).
func writeStripeError(w http.ResponseWriter, op string, err error) {
	msg := err.Error()
	var se *stripe.Error
	if errors.As(err, &se) && se.Msg != "" {
		msg = se.Msg
	}
	log.Printf("stripe %s: %v", op, err)
	writeError(w, http.StatusBadGateway, "Stripe: "+msg)
}

// decodeJSON đọc body vào v. Body rỗng được chấp nhận (validate sẽ bắt trường thiếu).
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(v)
	if err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "body không phải JSON hợp lệ")
		return false
	}
	return true
}

func ptr[T any](v T) *T { return &v }

func unixTime(sec int64) time.Time { return time.Unix(sec, 0).UTC() }

func listLimit(n int64) stripe.ListParams {
	return stripe.ListParams{Limit: stripe.Int64(n), Single: true}
}

package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"stripe-api/internal/model"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeErr(w http.ResponseWriter, err error) {
	var (
		ve *model.ValidationError
		nf *model.NotFoundError
		ee *model.ExternalError
		ie *model.InternalError
	)
	switch {
	case errors.As(err, &ve):
		writeError(w, http.StatusBadRequest, ve.Msg)
	case errors.As(err, &nf):
		writeError(w, http.StatusNotFound, nf.Msg)
	case errors.As(err, &ee):
		log.Printf("stripe: %v", ee.Err)
		writeError(w, http.StatusBadGateway, ee.Error())
	case errors.As(err, &ie):
		log.Printf("%v", ie)
		writeError(w, http.StatusInternalServerError, ie.Msg)
	default:
		log.Printf("unexpected: %v", err)
		writeError(w, http.StatusInternalServerError, "lỗi máy chủ")
	}
}

func respond(w http.ResponseWriter, status int, v any, err error) {
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, status, v)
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

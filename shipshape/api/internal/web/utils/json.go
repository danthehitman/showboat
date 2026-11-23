package utils

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"

	weberror "shipshape/internal/web/error"
)

// DecodeJSON enforces the common HTTP body contract and returns public-safe
// transport errors. Only the outer ErrorHandler writes an error response.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return weberror.UnsupportedMediaTypeError{Message: "application/json required"}
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return weberror.BadRequestError{Message: "invalid JSON body"}
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return weberror.BadRequestError{Message: "expected one JSON object"}
	}
	return nil
}

func WriteJSON(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}

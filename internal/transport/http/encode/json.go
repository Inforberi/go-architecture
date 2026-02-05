package encode

import (
	"encoding/json"
	"io"
	"net/http"
)

const defaultMaxBytes = 1 << 20 // 1 MiB

// DecodeJSON читает тело с лимитом, DisallowUnknownFields. maxBytes <= 0 — defaultMaxBytes.
func DecodeJSON(r *http.Request, v any, maxBytes int64) error {
	if maxBytes <= 0 {
		maxBytes = defaultMaxBytes
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, maxBytes))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// EncodeJSON пишет JSON в ResponseWriter с Content-Type application/json.
func EncodeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

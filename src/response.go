package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type httpError struct {
	Status  int
	Message string
}

func (e *httpError) Error() string { return e.Message }

func newError(status int, msg string) *httpError {
	return &httpError{Status: status, Message: msg}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeErr: ubah error apa pun menjadi respons JSON.
// Kalau bukan httpError, anggap kesalahan server (500).
func writeErr(w http.ResponseWriter, err error) {
	var he *httpError
	if errors.As(err, &he) {
		writeError(w, he.Status, he.Message)
		return
	}
	writeError(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
}

// decodeBody membaca body JSON ke dst. Gagal = 400.
func decodeBody(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return newError(http.StatusBadRequest, "body harus berupa JSON yang valid dengan tipe field yang benar")
	}
	// Tolak sisa data setelah objek JSON pertama, misalnya {"a":1}{"b":2}.
	if _, err := dec.Token(); err != io.EOF {
		return newError(http.StatusBadRequest, "body mengandung data tambahan setelah objek JSON")
	}
	return nil
}
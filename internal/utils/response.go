package utils

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type APIErrorFunc func(w http.ResponseWriter, r *http.Request) error

func ErrorHandler(h APIErrorFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			slog.Error("error hanling request", "err", err)
			// if e, ok := err.(types.APIError); ok {
			// 	_ = WriteJSON(w, e.Code, e)
			// 	return
			// }

			_ = WriteJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error(), "status": http.StatusInternalServerError})
		}
	})
}

// WriteJSON is a function that writes a JSON response to the client
//
// @param w http.ResponseWriter - the response writer
// @param status int - the status code of the response
// @param v any - the value to write
// @return error
func WriteJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(v)
}

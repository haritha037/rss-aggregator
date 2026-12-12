package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	// marshal the payload into json (bytes)
	data, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Failed marshaling the payload:", "payload", payload, "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	if code > 499 {
		slog.Error("Responding with 5xx error:", "msg", msg)
	}

	type errResponse struct {
		Error string `json:"error"` // json reflect tags
		// encoding/json lives in a different package from your struct, so it can only reach your exported fields.
	}

	respondWithJSON(w, code, errResponse{
		Error: msg,
	})
}

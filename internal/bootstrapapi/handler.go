package bootstrapapi

import (
	"encoding/json"
	"net/http"
)

// NewHandler returns the minimal HTTP surface this bootstrap can honestly support.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", readyHandler)
	mux.HandleFunc("POST /fraud-score", fraudScoreHandler)

	return mux
}

func readyHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ready",
		"mode":   "bootstrap",
	})
}

func fraudScoreHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, map[string]string{
		"error": "fraud scoring is not implemented in this bootstrap",
		"mode":  "bootstrap",
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	encoder := json.NewEncoder(w)
	_ = encoder.Encode(payload)
}

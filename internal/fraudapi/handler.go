package fraudapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/allanflavio/rinha-de-backend-2026-go/internal/fraudscore"
)

type ReadyPayload struct {
	Mode           string
	ReferenceCount int
}

type scorer interface {
	Score(request fraudscore.FraudScoreRequest) (fraudscore.FraudScoreResponse, error)
}

func NewHandler(service scorer, ready ReadyPayload) http.Handler {
	handler := &Handler{
		service: service,
		ready:   ready,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", handler.readyHandler)
	mux.HandleFunc("POST /fraud-score", handler.fraudScoreHandler)

	return mux
}

type Handler struct {
	service scorer
	ready   ReadyPayload
}

func (h *Handler) readyHandler(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{
		"status":          "ready",
		"mode":            h.ready.Mode,
		"reference_count": h.ready.ReferenceCount,
	})
}

func (h *Handler) fraudScoreHandler(response http.ResponseWriter, request *http.Request) {
	defer func() {
		_ = request.Body.Close()
	}()

	var payload fraudscore.FraudScoreRequest

	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 1<<20))
	if err := decoder.Decode(&payload); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]string{
			"error": "request body must be valid JSON",
		})
		return
	}

	result, err := h.service.Score(payload)
	if err != nil {
		var validationError *fraudscore.ValidationError
		if errors.As(err, &validationError) {
			writeJSON(response, http.StatusBadRequest, map[string]string{
				"error": validationError.Error(),
			})
			return
		}

		writeJSON(response, http.StatusInternalServerError, map[string]string{
			"error": "fraud scoring failed",
		})
		return
	}

	writeJSON(response, http.StatusOK, result)
}

func writeJSON(response http.ResponseWriter, status int, payload any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)

	encoder := json.NewEncoder(response)
	_ = encoder.Encode(payload)
}

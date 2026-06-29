package fraudapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/allanflavio/rinha-de-backend-2026-go/internal/fraudscore"
)

func TestReady(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodGet, "/ready", nil)
	response := httptest.NewRecorder()

	NewHandler(stubScorer{}, ReadyPayload{
		Mode:           "study",
		ReferenceCount: 20,
	}).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	body := response.Body.String()
	if !strings.Contains(body, `"status":"ready"`) {
		t.Fatalf("expected ready status in body, got %q", body)
	}

	if !strings.Contains(body, `"reference_count":20`) {
		t.Fatalf("expected reference count in body, got %q", body)
	}
}

func TestFraudScoreContractWithStudyRuntime(t *testing.T) {
	t.Parallel()

	runtime, err := fraudscore.LoadRuntime(studyPaths())
	if err != nil {
		t.Fatalf("load runtime: %v", err)
	}

	payload := `{
	  "id": "tx-1329056812",
	  "transaction": {
	    "amount": 41.12,
	    "installments": 2,
	    "requested_at": "2026-03-11T18:45:53Z"
	  },
	  "customer": {
	    "avg_amount": 82.24,
	    "tx_count_24h": 3,
	    "known_merchants": ["MERC-003", "MERC-016"]
	  },
	  "merchant": {
	    "id": "MERC-016",
	    "mcc": "5411",
	    "avg_amount": 60.25
	  },
	  "terminal": {
	    "is_online": false,
	    "card_present": true,
	    "km_from_home": 29.2331036248
	  },
	  "last_transaction": null
	}`

	request := httptest.NewRequest(http.MethodPost, "/fraud-score", strings.NewReader(payload))
	response := httptest.NewRecorder()

	NewHandler(runtime.Service, ReadyPayload{
		Mode:           "study",
		ReferenceCount: runtime.ReferenceCount,
	}).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	var body fraudscore.FraudScoreResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if !body.Approved {
		t.Fatal("expected legit fixture to be approved")
	}

	if body.FraudScore != 0 {
		t.Fatalf("expected fraud score 0, got %.1f", body.FraudScore)
	}
}

func TestFraudScoreRejectsInvalidJSON(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodPost, "/fraud-score", strings.NewReader(`{`))
	response := httptest.NewRecorder()

	NewHandler(stubScorer{}, ReadyPayload{}).ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

func TestFraudScoreReturnsValidationErrorsAsBadRequest(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(http.MethodPost, "/fraud-score", strings.NewReader(`{"transaction":{"requested_at":"2026-03-11T18:45:53Z"}}`))
	response := httptest.NewRecorder()

	NewHandler(stubScorer{
		err: &fraudscore.ValidationError{Message: "transaction.requested_at must be a valid RFC3339 timestamp"},
	}, ReadyPayload{}).ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}

type stubScorer struct {
	err error
}

func (s stubScorer) Score(_ fraudscore.FraudScoreRequest) (fraudscore.FraudScoreResponse, error) {
	return fraudscore.FraudScoreResponse{}, s.err
}

func studyPaths() fraudscore.ResourcePaths {
	root := filepath.Join("..", "..", "resources", "study")

	return fraudscore.ResourcePaths{
		NormalizationPath: filepath.Join(root, "normalization.json"),
		MCCRiskPath:       filepath.Join(root, "mcc_risk.json"),
		ReferencesPath:    filepath.Join(root, "references.json"),
	}
}

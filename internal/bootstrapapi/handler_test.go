package bootstrapapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReady(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/ready", nil)
	response := httptest.NewRecorder()

	NewHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	body := response.Body.String()
	if !strings.Contains(body, `"status":"ready"`) {
		t.Fatalf("expected ready status in body, got %q", body)
	}

	if !strings.Contains(body, `"mode":"bootstrap"`) {
		t.Fatalf("expected bootstrap mode in body, got %q", body)
	}
}

func TestFraudScorePlaceholder(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/fraud-score", strings.NewReader(`{}`))
	response := httptest.NewRecorder()

	NewHandler().ServeHTTP(response, request)

	if response.Code != http.StatusNotImplemented {
		t.Fatalf("expected status %d, got %d", http.StatusNotImplemented, response.Code)
	}

	body := response.Body.String()
	if !strings.Contains(body, `"error":"fraud scoring is not implemented in this bootstrap"`) {
		t.Fatalf("expected bootstrap error in body, got %q", body)
	}
}

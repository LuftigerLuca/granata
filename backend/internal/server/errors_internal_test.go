package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/LuftigerLuca/granata/backend/internal/api"
)

// failingService makes every operation fail unexpectedly.
type failingService struct{}

func (failingService) GetHealth(context.Context, api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return nil, errors.New("boom")
}

func (failingService) GetReadiness(context.Context, api.GetReadinessRequestObject) (api.GetReadinessResponseObject, error) {
	return nil, errors.New("boom")
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) api.Error {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	var e api.Error
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("body %q is not an Error: %v", rec.Body.String(), err)
	}
	return e
}

func TestUnexpectedFailuresAnswerWithTheErrorShape(t *testing.T) {
	rec := httptest.NewRecorder()
	newHandler(failingService{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if got := decodeError(t, rec); got.Code != "internal_error" {
		t.Errorf("code = %q, want internal_error", got.Code)
	}
}

func TestMalformedRequestsAnswerWithTheErrorShape(t *testing.T) {
	rec := httptest.NewRecorder()
	requestError(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil), errors.New("bad"))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if got := decodeError(t, rec); got.Code != "invalid_request" {
		t.Errorf("code = %q, want invalid_request", got.Code)
	}
}

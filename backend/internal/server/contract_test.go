package server_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/legacy"

	"github.com/LuftigerLuca/granata/backend/internal/server"
)

const specPath = "../../../api/openapi.yaml"

func loadSpec(t *testing.T) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile(specPath)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatalf("spec is invalid: %v", err)
	}
	// The browser reaches the API under /api; the backend serves the bare paths.
	doc.Servers = nil
	return doc
}

// TestResponsesMatchTheContract sends a request for every operation of the
// specification and validates status, headers and body of the answer against it.
func TestResponsesMatchTheContract(t *testing.T) {
	doc := loadSpec(t)
	router, err := legacy.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		pingErr error
		want    int
	}{
		{name: "liveness", path: "/healthz", want: http.StatusOK},
		{name: "readiness", path: "/readyz", want: http.StatusOK},
		{name: "readiness without database", path: "/readyz", pingErr: errors.New("down"), want: http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			route, pathParams, err := router.FindRoute(req)
			if err != nil {
				t.Fatalf("route %s is not in the specification: %v", tt.path, err)
			}

			rec := httptest.NewRecorder()
			server.New(fakePinger{err: tt.pingErr}).ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}

			err = openapi3filter.ValidateResponse(context.Background(), &openapi3filter.ResponseValidationInput{
				RequestValidationInput: &openapi3filter.RequestValidationInput{Request: req, PathParams: pathParams, Route: route},
				Status:                 rec.Code,
				Header:                 rec.Header(),
				Body:                   io.NopCloser(bytes.NewReader(rec.Body.Bytes())),
				Options:                &openapi3filter.Options{IncludeResponseStatus: true},
			})
			if err != nil {
				t.Errorf("response does not match the contract: %v", err)
			}
		})
	}
}

// TestEverySpecOperationIsServed fails when the specification declares an
// operation that the handler does not answer.
func TestEverySpecOperationIsServed(t *testing.T) {
	doc := loadSpec(t)
	h := server.New(fakePinger{})

	for path, item := range doc.Paths.Map() {
		for method := range item.Operations() {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
			if rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed {
				t.Errorf("%s %s is in the specification but answered %d", method, path, rec.Code)
			}
		}
	}
}

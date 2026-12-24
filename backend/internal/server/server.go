// Package server contains the HTTP handler and the server lifecycle.
package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"time"

	"github.com/LuftigerLuca/granata/backend/internal/api"
)

const (
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

// Pinger reports whether a dependency (the database) is reachable.
type Pinger interface {
	Ping(ctx context.Context) error
}

// New returns the HTTP handler of the backend. The routes and the shape of
// every response are defined by api/openapi.yaml.
func New(db Pinger) http.Handler {
	return newHandler(service{db: db})
}

func newHandler(si api.StrictServerInterface) http.Handler {
	strict := api.NewStrictHandlerWithOptions(si, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  requestError,
		ResponseErrorHandlerFunc: responseError,
	})
	return api.HandlerFromMux(strict, http.NewServeMux())
}

// service implements the operations of the API.
type service struct {
	db Pinger
}

func (service) GetHealth(context.Context, api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}

func (s service) GetReadiness(ctx context.Context, _ api.GetReadinessRequestObject) (api.GetReadinessResponseObject, error) {
	if err := s.db.Ping(ctx); err != nil {
		return api.GetReadiness503JSONResponse{Code: "database_unavailable", Message: "The database is not reachable."}, nil
	}
	return api.GetReadiness200JSONResponse{Status: api.Ok}, nil
}

// requestError answers requests the generated code could not parse.
func requestError(w http.ResponseWriter, _ *http.Request, _ error) {
	writeError(w, http.StatusBadRequest, "invalid_request", "The request is malformed.")
}

// responseError answers when an operation failed unexpectedly.
func responseError(w http.ResponseWriter, _ *http.Request, _ error) {
	writeError(w, http.StatusInternalServerError, "internal_error", "Something went wrong.")
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(api.Error{Code: code, Message: message})
}

// Serve serves h on ln until ctx is cancelled, then shuts down gracefully.
// It returns early with the error if the listener fails.
func Serve(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: readHeaderTimeout}

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

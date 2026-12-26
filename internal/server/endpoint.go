package server

import (
	"errors"
	"fmt"
	"net/http"

	"memdroid/internal/app"
)

// endpoint implements one API operation. The result is sent as JSON with a 200;
// an error is sent as {"error": "..."} with the status of its apiError, or a 500
// for any other error. Endpoints therefore never touch the ResponseWriter.
type endpoint func(r *http.Request) (any, error)

func (e endpoint) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	result, err := e(r)
	if err == nil {
		writeJSON(w, result)
		return
	}
	status := http.StatusInternalServerError
	var failure *apiError
	if errors.As(err, &failure) {
		status = failure.status
	}
	writeError(w, status, err.Error())
}

// targetEndpoint is an endpoint that operates on the attached process. It must
// use target throughout, so that a concurrent switch fails the request instead
// of redirecting it to another process.
type targetEndpoint func(r *http.Request, target app.Target) (any, error)

// attached rejects requests made while no process is attached.
func (h *handler) attached(fn targetEndpoint) endpoint {
	return func(r *http.Request) (any, error) {
		target, err := h.state.Capture()
		if err != nil {
			return nil, badRequest(err)
		}
		return fn(r, target)
	}
}

// withCandidates rejects requests made before a search has found anything.
func (h *handler) withCandidates(fn targetEndpoint) endpoint {
	return func(r *http.Request) (any, error) {
		target, err := h.state.Capture()
		if err != nil || !target.Session.HasCandidates() {
			return nil, badRequestf("no active search session")
		}
		return fn(r, target)
	}
}

// apiError is an error with a specific HTTP status.
type apiError struct {
	status int
	err    error
}

func (e *apiError) Error() string { return e.err.Error() }
func (e *apiError) Unwrap() error { return e.err }

func badRequest(err error) error { return &apiError{http.StatusBadRequest, err} }

func badRequestf(format string, args ...any) error {
	return badRequest(fmt.Errorf(format, args...))
}

func conflict(err error) error { return &apiError{http.StatusConflict, err} }

// failed reports that op could not be completed, as a 500.
func failed(op string, err error) error { return fmt.Errorf("%s: %w", op, err) }

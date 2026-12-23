package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithRequestIDGeneratesID(t *testing.T) {
	var seenID string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenID = RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	withRequestID(next).ServeHTTP(rec, req)

	respID := rec.Header().Get(requestIDHeader)
	if respID == "" {
		t.Fatal("expected generated X-Request-ID header, got empty")
	}
	if seenID == "" {
		t.Fatal("expected request ID in context, got empty")
	}
	if seenID != respID {
		t.Fatalf("context ID %q does not match header ID %q", seenID, respID)
	}

}

func TestWithRequestIDPreservesIncomingID(t *testing.T) {
	const incomingID = "req-veerpath-123"
	var seenID string

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenID = RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set(requestIDHeader, incomingID)
	rec := httptest.NewRecorder()

	withRequestID(next).ServeHTTP(rec, req)

	if got := rec.Header().Get(requestIDHeader); got != incomingID {
		t.Fatalf("expected header %q, got %q", incomingID, got)
	}
	if seenID != incomingID {
		t.Fatalf("expected context ID %q, got %q", incomingID, seenID)
	}
}

func TestWithRecoverCatchesPanic(t *testing.T) {
	panicking := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()

	withRecover(withRequestID(panicking)).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}

	if rec.Header().Get(requestIDHeader) == "" {
		t.Fatal("expected X-Request-ID header on recovered response")
	}
}

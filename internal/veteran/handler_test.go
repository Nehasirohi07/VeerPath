package veteran

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	repo := NewMemoryStore()
	NewHandler(repo).RegisterRoutes(mux)
	return mux
}

func TestVeteranHandlerCreateAndGet(t *testing.T) {
	mux := newTestMux()

	body := []byte(`{"id":"vet-101",
	"user_id":"user-101",
	"service_branch":"ARMY",
	"trade_code":"SIG-101",
	"years_of_service":12}`)

	req := httptest.NewRequest(http.MethodPost, "/veterans", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var created Profile
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if created.Consent.AIProcessingAllowed {
		t.Fatal("expected AIProcessingAllowed to default to false")
	}

	// Duplicate should return 409 Conflict.
	dupReq := httptest.NewRequest(http.MethodPost, "/veterans", bytes.NewReader(body))
	dupRec := httptest.NewRecorder()
	mux.ServeHTTP(dupRec, dupReq)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", dupRec.Code, dupRec.Body.String())
	}

	//Fetch existing profile.
	getReq := httptest.NewRequest(http.MethodGet, "/veterans/vet-101", nil)
	getRec := httptest.NewRecorder()
	mux.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", getRec.Code, getRec.Body.String())
	}

	// Missing profile should return 404 Not Found.
	missingReq := httptest.NewRequest(http.MethodGet, "/veterans/missing-id", nil)
	missingRec := httptest.NewRecorder()
	mux.ServeHTTP(missingRec, missingReq)
	if missingRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", missingRec.Code)
	}
}

func TestVeteranHandlerInvalidPayload(t *testing.T) {
	mux := newTestMux()

	req := httptest.NewRequest(http.MethodPost, "/veterans", bytes.NewBufferString(`{bad-json}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

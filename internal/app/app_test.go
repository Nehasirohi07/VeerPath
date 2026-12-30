package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Nehasirohi07/veerpath/internal/config"
)

func TestAppVeteranRoutesIntegration(t *testing.T) {
	application := New(config.Config{Port: "8080"})

	// 1. Missing user should return 404.
	missingUserBody := []byte(`{"id":"vet-missing","user_id":"user-missing","service_branch":"ARMY","trade_code":"SIG-101","years_of_service":12}`)
	missingReq := httptest.NewRequest(http.MethodPost, "/veterans", bytes.NewReader(missingUserBody))
	missingRec := httptest.NewRecorder()
	application.Handler.ServeHTTP(missingRec, missingReq)
	if missingRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown user_id, got %d: %s", missingRec.Code, missingRec.Body.String())
	}

	// 2. Create user first in auth domain.
	userBody := []byte(`{"id":"user-app-1","email":"Veteran@Example.com","role":"veteran"}`)
	userReq := httptest.NewRequest(http.MethodPost, "/auth/users", bytes.NewReader(userBody))
	userRec := httptest.NewRecorder()
	application.Handler.ServeHTTP(userRec, userReq)
	if userRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for user create, got %d: %s", userRec.Code, userRec.Body.String())
	}

	// 3. Now create veteran profile with valid user_id.
	body := []byte(`{"id":"vet-app-1","user_id":"user-app-1","service_branch":"ARMY","trade_code":"SIG-101","years_of_service":12}`)
	req := httptest.NewRequest(http.MethodPost, "/veterans", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	application.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	if rec.Header().Get(requestIDHeader) == "" {
		t.Fatal("expected X-Request-ID header on response")
	}

	dupReq := httptest.NewRequest(http.MethodPost, "/veterans", bytes.NewReader(body))
	dupRec := httptest.NewRecorder()
	application.Handler.ServeHTTP(dupRec, dupReq)
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", dupRec.Code, dupRec.Body.String())
	}

	getReq := httptest.NewRequest(http.MethodGet, "/veterans/vet-app-1", nil)
	getRec := httptest.NewRecorder()
	application.Handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", getRec.Code, getRec.Body.String())
	}
}

func TestAppAuthRoutesIntegration(t *testing.T) {
	application := New(config.Config{Port: "8080"})

	body := []byte(`{"id":"user-app-1","email":"Veteran@Example.com","role":"veteran"}`)

	req := httptest.NewRequest(http.MethodPost, "/auth/users", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	application.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	if rec.Header().Get(requestIDHeader) == "" {
		t.Fatal("expected X-Request-ID header on response")
	}

	dupReq := httptest.NewRequest(http.MethodPost, "/auth/users", bytes.NewReader(body))
	dupRec := httptest.NewRecorder()
	application.Handler.ServeHTTP(dupRec, dupReq)

	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", dupRec.Code, dupRec.Body.String())
	}

	getReq := httptest.NewRequest(http.MethodGet, "/auth/users/user-app-1", nil)
	getRec := httptest.NewRecorder()
	application.Handler.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", getRec.Code, getRec.Body.String())
	}
}

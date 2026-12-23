package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Nehasirohi07/veerpath/internal/app"
	"github.com/Nehasirohi07/veerpath/internal/config"
)

func TestHealthRouteOK(t *testing.T) {
	application := app.New(config.Config{Port: "1107"})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	application.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", rec.Code)
	}

	if rec.Body.String() != "ok" {
		t.Errorf("Expected body ok, got %q", rec.Body.String())
	}
}

func TestHealthRouteMethodNotAllowed(t *testing.T) {
	application := app.New(config.Config{Port: "1107"})
	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	rec := httptest.NewRecorder()

	application.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code 405, got %d", rec.Code)
	}

}

func TestUnknownRouteNotFound(t *testing.T) {
	application := app.New(config.Config{Port: "1107"})
	req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	rec := httptest.NewRecorder()

	application.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("Expected status code 404, got %d", rec.Code)
	}
}

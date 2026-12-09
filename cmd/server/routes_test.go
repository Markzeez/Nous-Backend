package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"medcon/internal/api"
	"medcon/internal/config"
)

func TestRouterHealthAndCORSPreflight(t *testing.T) {
	const frontendOrigin = "https://nous-agent.vercel.app/"
	router := newRouter(&api.Handler{}, &config.Config{
		FrontendURL: frontendOrigin,
		JWTSecret:   "test-secret",
	})

	healthRequest := httptest.NewRequest(http.MethodGet, "/health", nil)
	healthRequest.Header.Set("Origin", frontendOrigin)
	healthResponse := httptest.NewRecorder()
	router.ServeHTTP(healthResponse, healthRequest)

	if healthResponse.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", healthResponse.Code, http.StatusOK)
	}
	if got := healthResponse.Header().Get("Access-Control-Allow-Origin"); got != frontendOrigin {
		t.Fatalf("health CORS origin = %q, want %q", got, frontendOrigin)
	}

	preflightRequest := httptest.NewRequest(http.MethodOptions, "/api/posts", nil)
	preflightRequest.Header.Set("Origin", frontendOrigin)
	preflightRequest.Header.Set("Access-Control-Request-Method", http.MethodPost)
	preflightResponse := httptest.NewRecorder()
	router.ServeHTTP(preflightResponse, preflightRequest)

	if preflightResponse.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want %d", preflightResponse.Code, http.StatusNoContent)
	}
	if got := preflightResponse.Header().Get("Access-Control-Allow-Origin"); got != frontendOrigin {
		t.Fatalf("preflight CORS origin = %q, want %q", got, frontendOrigin)
	}
	if got := preflightResponse.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Fatal("preflight response is missing allowed methods")
	}
}

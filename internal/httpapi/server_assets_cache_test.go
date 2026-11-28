package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAssetsAreRevalidated(t *testing.T) {
	s, _, _ := newSecurityHTTPTestServer(t)
	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if rr.Code != http.StatusOK {
		t.Skipf("asset non trovato nell'ambiente di test: %d", rr.Code)
	}
	if got := rr.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("Cache-Control = %q, atteso no-cache", got)
	}
	if rr.Header().Get("X-Request-ID") == "" {
		t.Fatal("manca l'X-Request-ID del middleware di log")
	}
}

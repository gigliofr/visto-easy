package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestLegalPagesFromContentHub(t *testing.T) {
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/entries/page/privacy-policy") {
			http.NotFound(w, r)
			return
		}
		lang := r.URL.Query().Get("locale")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"kind": "page", "slug": "privacy-policy", "locale": lang,
			"title": "Privacy " + lang, "html": "<p>Titolare: Agenzia " + lang + "</p>",
		})
	}))
	defer hub.Close()
	os.Setenv("CONTENT_HUB_URL", hub.URL)
	defer os.Unsetenv("CONTENT_HUB_URL")

	rec := httptest.NewRecorder()
	serveLegalPage(rec, httptest.NewRequest(http.MethodGet, "/privacy-policy", nil), "privacy-policy")
	out := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, out)
	}
	for _, want := range []string{
		`<section data-lang-content="it">`, "Titolare: Agenzia it",
		`<section data-lang-content="en" hidden>`, "Titolare: Agenzia en", "Back to service",
		`<script src="/assets/js/legal.js"></script>`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("manca %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "<script>") {
		t.Fatal("niente script in linea: la CSP li blocca")
	}

	rec = httptest.NewRecorder()
	serveLegalPage(rec, httptest.NewRequest(http.MethodGet, "/cookie-policy", nil), "cookie-policy")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("contenuto assente: atteso 503, ottenuto %d", rec.Code)
	}
}

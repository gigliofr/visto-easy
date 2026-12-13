package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"visto-easy/internal/auth"
	"visto-easy/internal/model"
	"visto-easy/internal/store"
)

// Un richiedente non deve leggere né modificare le pratiche di un altro,
// nemmeno conoscendone gli ID: ogni rotta /api/pratiche/{id}/... risponde 4xx
// e la pratica resta intatta. Usa lo store in memoria vero, non un finto,
// perché parte dei controlli sul proprietario sta nello store.
func TestIsolamentoTraRichiedenti(t *testing.T) {
	st := store.NewMemoryStore()
	tm, err := auth.NewTokenManager("this-is-a-long-test-secret-with-32-plus")
	if err != nil {
		t.Fatal(err)
	}
	h := NewServer(st, tm, fakePresignService{downloadURL: "https://download.example"}).Router()

	mk := func(email string) model.Utente {
		u, err := st.CreateUser(model.Utente{Email: email, PasswordHash: "x", Ruolo: model.RoleRichiedente, Nome: "N", Cognome: "C", Attivo: true, EmailVerificata: true})
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	owner, other := mk("owner@example.com"), mk("other@example.com")
	p, err := st.CreatePratica(model.Pratica{UtenteID: owner.ID, TipoVisto: "TURISMO", PaeseDest: "JP", DatiAnagrafici: map[string]any{"nome": "Mario"}}, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	d, err := st.AddDocumento(p.ID, model.Documento{Tipo: "PASSAPORTO", NomeFile: "pass.pdf", MimeType: "application/pdf", Dimensione: 1024, S3Key: "k"})
	if err != nil {
		t.Fatal(err)
	}
	otherTok, err := tm.SignAccess(other.ID, string(model.RoleRichiedente))
	if err != nil {
		t.Fatal(err)
	}
	ownerTok, _ := tm.SignAccess(owner.ID, string(model.RoleRichiedente))

	call := func(tok, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	base := "/api/pratiche/" + p.ID
	doc := base + "/documenti/" + d.ID
	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, base, ""},
		{http.MethodGet, base + "/eventi", ""},
		{http.MethodPatch, base, `{"paese_dest":"US"}`},
		{http.MethodPost, base + "/messaggi", `{"testo":"intruso"}`},
		{http.MethodPost, base + "/documenti/presign", `{"tipo":"FOTO","nome_file":"x.jpg","mime_type":"image/jpeg","dimensione":10}`},
		{http.MethodPost, base + "/documenti", `{"tipo":"FOTO","nome_file":"x.jpg","mime_type":"image/jpeg","dimensione":10,"s3_key":"x"}`},
		{http.MethodGet, base + "/documenti", ""},
		{http.MethodGet, doc, ""},
		{http.MethodGet, doc + "/preview", ""},
		{http.MethodGet, doc + "/download", ""},
		{http.MethodDelete, doc, ""},
		{http.MethodPost, base + "/submit", ""},
		{http.MethodDelete, base, ""},
		// Le rotte del back office non sono per i richiedenti.
		{http.MethodGet, "/api/bo/pratiche/" + p.ID, ""},
		{http.MethodPatch, "/api/bo/pratiche/" + p.ID + "/stato", `{"stato":"RIFIUTATA"}`},
	} {
		if w := call(otherTok, c.method, c.path, c.body); w.Code < 400 {
			t.Errorf("%s %s da un altro richiedente: %d, atteso 4xx", c.method, c.path, w.Code)
		}
	}
	if mine := call(otherTok, http.MethodGet, "/api/pratiche", ""); bytes.Contains(mine.Body.Bytes(), []byte(p.ID)) {
		t.Error("la pratica altrui compare nell'elenco dell'altro richiedente")
	}

	got, err := st.GetPratica(p.ID)
	if err != nil {
		t.Fatalf("pratica cancellata: %v", err)
	}
	if got.PaeseDest != "JP" || got.Stato != model.StatoBozza || len(got.Documenti) != 1 {
		t.Errorf("pratica alterata: paese=%s stato=%s documenti=%d", got.PaeseDest, got.Stato, len(got.Documenti))
	}

	// Il proprietario continua a lavorare normalmente.
	if w := call(ownerTok, http.MethodGet, base, ""); w.Code != http.StatusOK {
		t.Errorf("GET della propria pratica: %d", w.Code)
	}
	if w := call(ownerTok, http.MethodGet, doc, ""); w.Code != http.StatusOK {
		t.Errorf("GET del proprio documento: %d", w.Code)
	}
}

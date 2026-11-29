package httpapi

import (
	"context"
	"html/template"
	"net/http"
	"sync"
	"time"

	"github.com/gigliofr/gokit/logx"

	"visto-easy/internal/content"
)

// Pagine legali: i testi (IT ed EN) sono su content-hub, spazio "visto-easy".
// Il titolare del trattamento è l'agenzia cliente: i suoi dati sono variabili
// dello spazio e si modificano dal pannello di content-hub, senza rilasci.

var legalLocales = []struct{ lang, back string }{
	{"it", "Torna al servizio"},
	{"en", "Back to service"},
}

var (
	legalTmplOnce sync.Once
	legalTmpl     *template.Template
	legalTmplErr  error
)

func legalTemplate() (*template.Template, error) {
	legalTmplOnce.Do(func() {
		legalTmpl, legalTmplErr = template.ParseFiles(resolveWebPath("legal.html"))
	})
	return legalTmpl, legalTmplErr
}

type legalSection struct {
	Lang  string
	Title string
	Body  template.HTML
	Back  string
}

func serveLegalPage(w http.ResponseWriter, r *http.Request, slug string) {
	log := logx.FromContext(r.Context())
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	sections := make([]legalSection, 0, len(legalLocales))
	for _, l := range legalLocales {
		page, err := content.Client().Page(ctx, slug, l.lang)
		if err != nil {
			log.Error("pagina legale non disponibile", "slug", slug, "lang", l.lang, "err", err)
			http.Error(w, "Pagina momentaneamente non disponibile", http.StatusServiceUnavailable)
			return
		}
		sections = append(sections, legalSection{
			Lang:  l.lang,
			Title: page.Title,
			Body:  page.SafeHTML(),
			Back:  l.back,
		})
	}
	tmpl, err := legalTemplate()
	if err != nil {
		log.Error("template pagine legali non caricato", "err", err)
		http.Error(w, "errore interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, map[string]any{"Title": sections[0].Title, "Sections": sections}); err != nil {
		log.Error("rendering pagina legale", "slug", slug, "err", err)
	}
}

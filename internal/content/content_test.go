package content

import (
	"testing"

	"github.com/gigliofr/gokit/contentx"
)

// La copia di riserva deve contenere le pagine servite dall'app in IT ed EN.
func TestSnapshotHasLegalPages(t *testing.T) {
	s, err := contentx.ParseSnapshot(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, e := range s.Entries {
		if e.Kind == contentx.KindPage && e.HTML != "" {
			have[e.Slug+"/"+e.Locale] = true
		}
	}
	for _, k := range []string{"privacy-policy/it", "privacy-policy/en", "cookie-policy/it", "cookie-policy/en"} {
		if !have[k] {
			t.Errorf("manca %q nello snapshot", k)
		}
	}
}

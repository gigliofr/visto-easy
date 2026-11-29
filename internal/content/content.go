// Package content legge da content-hub i testi gestiti centralmente
// (privacy e cookie policy) tramite gokit/contentx.
//
// Se content-hub non risponde si usa l'ultima copia letta e, al primo avvio,
// snapshot.json incorporato nel binario: le pagine restano sempre disponibili.
// Lo snapshot si aggiorna prima di un rilascio con scripts/update-content-snapshot.ps1.
package content

import (
	_ "embed"
	"sync"

	"github.com/gigliofr/gokit/contentx"
	"github.com/gigliofr/gokit/envx"
)

//go:embed snapshot.json
var snapshot []byte

var (
	once   sync.Once
	client *contentx.Client
)

// Client restituisce il client di content-hub, creato al primo uso
// (dopo che main ha caricato le variabili d'ambiente).
func Client() *contentx.Client {
	once.Do(func() {
		client = contentx.New(contentx.Options{
			BaseURL:  envx.String("CONTENT_HUB_URL", ""),
			Space:    envx.String("CONTENT_HUB_SPACE", "visto-easy"),
			Key:      envx.String("CONTENT_HUB_KEY", ""),
			Fallback: snapshot,
		})
	})
	return client
}

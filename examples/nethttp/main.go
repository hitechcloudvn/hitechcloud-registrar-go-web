// Command nethttp receives HiTechCloud Registrar webhooks with net/http.
//
//	HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET=<secret from the portal> go run ./examples/nethttp
//
// Then point the webhook of your HiTechCloud Registrar account at https://<your host>/webhooks/registrar.
package main

import (
	"log"
	"net/http"
	"time"

	registrarweb "github.com/hitechcloudvn/hitechcloud-registrar-go-web"
)

func main() {
	client, err := registrarweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/webhooks/registrar", registrarweb.Handler(func(w http.ResponseWriter, r *http.Request, e registrarweb.Event) {
		// The shared client is available to call the API about the event.
		_, _ = registrarweb.ClientFrom(r.Context())
		log.Printf("%s %v", e.Type, e.Data)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	server := &http.Server{Addr: ":8080", Handler: registrarweb.ClientMiddleware(client)(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

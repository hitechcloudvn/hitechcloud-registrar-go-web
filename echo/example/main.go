// Command example receives HiTechCloud Registrar webhooks with echo.
//
//	HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Registrar account at https://<your host>/webhooks/registrar.
package main

import (
	"log"
	"net/http"

	registrarweb "github.com/hitechcloudvn/hitechcloud-registrar-go-web"
	registrarecho "github.com/hitechcloudvn/hitechcloud-registrar-go-web/echo"
	"github.com/labstack/echo/v5"
)

func main() {
	client, err := registrarweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	e := echo.New()
	e.Use(registrarecho.Client(client))
	e.POST("/webhooks/registrar", func(c *echo.Context) error {
		ev, _ := registrarecho.Event(c)
		log.Printf("%s %v", ev.Type, ev.Data)
		return c.JSON(http.StatusOK, map[string]bool{"ok": true})
	}, registrarecho.Webhook())
	log.Fatal(e.Start(":8080"))
}

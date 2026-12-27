// Command example receives HiTechCloud Registrar webhooks with gin.
//
//	HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Registrar account at https://<your host>/webhooks/registrar.
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	registrarweb "github.com/hitechcloudvn/hitechcloud-registrar-go-web"
	registrargin "github.com/hitechcloudvn/hitechcloud-registrar-go-web/gin"
)

func main() {
	client, err := registrarweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	r := gin.Default()
	r.Use(registrargin.Client(client))
	r.POST("/webhooks/registrar", registrargin.Webhook(), func(c *gin.Context) {
		e, _ := registrargin.Event(c)
		log.Printf("%s %v", e.Type, e.Data)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	log.Fatal(r.Run(":8080"))
}

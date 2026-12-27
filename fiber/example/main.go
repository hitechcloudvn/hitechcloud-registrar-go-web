// Command example receives HiTechCloud Registrar webhooks with fiber.
//
//	HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET=<secret from the portal> go run ./example
//
// Then point the webhook of your HiTechCloud Registrar account at https://<your host>/webhooks/registrar.
package main

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v3"
	registrarweb "github.com/hitechcloudvn/hitechcloud-registrar-go-web"
	registrarfiber "github.com/hitechcloudvn/hitechcloud-registrar-go-web/fiber"
)

func main() {
	client, err := registrarweb.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	app := fiber.New()
	app.Use(registrarfiber.Client(client))
	app.Post("/webhooks/registrar", registrarfiber.Webhook(), func(c fiber.Ctx) error {
		e, _ := registrarfiber.Event(c)
		log.Printf("%s %v", e.Type, e.Data)
		return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
	})
	log.Fatal(app.Listen(":8080"))
}

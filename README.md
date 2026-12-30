<p align="center"><img src="docs/presentation/images/banner-en.png" alt="HiTechCloud Registrar for Go web: Verified HiTechCloud Registrar webhooks for net/http, Gin, Echo and Fiber"></p>

# HiTechCloud Registrar for Go web

**English** · [Tiếng Việt](README.vi.md)

Go middleware that receives webhooks from HiTechCloud Registrar. It checks the signature, parses the event and only then calls your handler, so you can update the domain record with confidence in the sender. It also shares one SDK client between handlers. For Go services built with net/http, Gin, Echo v5 or Fiber v3; the root module needs Go 1.21 or newer.

**Showcase**: [features, flow, components](docs/presentation/SHOWCASE.md) · **Overview deck**: [PowerPoint](docs/presentation/hitechcloud-registrar-go-web-en.pptx), [PDF](docs/presentation/hitechcloud-registrar-go-web-en.pdf)

<p align="center"><img src="docs/presentation/images/features-en.png" alt="Registrar webhooks in Go: Signature check; Parsed events; Four frameworks; Shared client; Clear failures; Settings from the environment"></p>

## How it works

<p align="center"><img src="docs/presentation/images/flow-en.png" alt="Event happens → The middleware checks it → Handler runs → Bad requests stop"></p>

## Modules

[![CI](https://github.com/hitechcloudvn/hitechcloud-registrar-go-web/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/hitechcloud-registrar-go-web/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

| Module | Import path |
| --- | --- |
| net/http | `github.com/hitechcloudvn/hitechcloud-registrar-go-web` (package `registrarweb`) |
| Gin | `github.com/hitechcloudvn/hitechcloud-registrar-go-web/gin` (package `registrargin`) |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-registrar-go-web/echo` (package `registrarecho`) |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-registrar-go-web/fiber` (package `registrarfiber`) |

Built on [`hitechcloud-go-core`](https://github.com/hitechcloudvn/hitechcloud-go-core) and the Go client of the [HiTechCloud Registrar SDK](https://github.com/hitechcloudvn/hitechcloud-registrar-sdk). Each adapter is a separate module, so a net/http service does not download the other frameworks.

## Installation

```bash
go get github.com/hitechcloudvn/hitechcloud-registrar-go-web@v0.1.0
go get github.com/hitechcloudvn/hitechcloud-registrar-go-web/gin@v0.1.0     # or /echo, /fiber
```

## Configuration

| Variable | Purpose |
| --- | --- |
| `HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET` | Webhook signing secret (required to receive webhooks; unset: 500 `webhook_secret_not_configured`) |
| `HITECHCLOUD_REGISTRAR_URL` | API base URL (default `https://epp.hitechcloud.vn/v1`) |
| `HITECHCLOUD_REGISTRAR_KEY`, `HITECHCLOUD_REGISTRAR_SECRET` | API credentials for the shared client |
| `HITECHCLOUD_REGISTRAR_TIMEOUT`, `HITECHCLOUD_REGISTRAR_MAX_RETRIES` | Client timeout (seconds) and retries |

The Registrar API uses a bearer key: only `_KEY` is needed, leave `_SECRET` empty.

## net/http

```go
client, err := registrarweb.NewClientFromEnv()
mux.Handle("/webhooks/registrar", registrarweb.Handler(func(w http.ResponseWriter, r *http.Request, e registrarweb.Event) {
	switch e.Type {
	case "domain.register":
		// e.Data
	}
}))
handler := registrarweb.ClientMiddleware(client)(mux) // registrarweb.ClientFrom(r.Context())
```

## Gin, Echo, Fiber

```go
r.POST("/webhooks/registrar", registrargin.Webhook(), func(c *gin.Context) {
	e, _ := registrargin.Event(c)
})

e.POST("/webhooks/registrar", handler, registrarecho.Webhook())        // registrarecho.Event(c)

app.Post("/webhooks/registrar", registrarfiber.Webhook(), handler)      // registrarfiber.Event(c)
```

`Client(client)` / `ClientFrom(c)` share the SDK client in every adapter.

## Webhook verification

The middleware reads the raw body, checks the `X-Registrar-Signature` header with the SDK's `VerifyWebhook` (`sha256_prefixed_ts_dot_body`, timestamp header `X-Registrar-Timestamp`, tolerance 300 s) and only then calls the handler. Failures answer JSON `{"ok": false, "error": "...", "message": "..."}`:

| Status | `error` | When |
| --- | --- | --- |
| 401 | `invalid_signature` | missing header, bad signature, stale timestamp or invalid JSON |
| 500 | `webhook_secret_not_configured` | `HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET` is not set |
| 413 | `invalid_body` | body larger than 2 MiB (`hitechcloud.WithMaxBodyBytes`) |

Documented events: `domain.register`, `domain.transfer`, `domain.renew`, `domain.restore`, `domain.status_changed`, `domain.delete_requested`, `domain.delete`, `domain.nameservers`, `domain.contacts`, `domain.lock`, `domain.privacy`, `domain.dns`, `domain.dnssec`, `domain.host.upsert`, `domain.host.delete`, `domain.statuses`, `domain.transfer_approve`, `domain.transfer_reject`, `domain.transfer_cancel`, `domain.epp_code`, `domain.epp_code_send`, `domain.restore_report`, `operation.succeeded`.
Use `registrarweb.NewVerifier(secret)` with `MiddlewareWith`, `HandlerWith` or the adapters' `WebhookWith` to pass the secret yourself; set `Verifier.Tolerance` to change the timestamp window (negative disables it).

## Examples

```bash
HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET=... go run ./examples/nethttp
cd gin && HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET=... go run ./example      # also echo/, fiber/
```

## Development

```bash
for m in . gin echo fiber; do (cd $m && gofmt -l . && go vet ./... && go test -race ./...); done
```

Releases tag every module: `v0.1.0`, `gin/v0.1.0`, `echo/v0.1.0`, `fiber/v0.1.0`. Generated by hitechcloud-sdk-generator from the HiTechCloud Registrar manifest; do not edit by hand.

## License

MIT, see [LICENSE](LICENSE).

## Project documents

[License](LICENSE) · [Security policy](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Support](SUPPORT.md) · [Changelog](CHANGELOG.md)

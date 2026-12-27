# HiTechCloud Registrar cho các framework web Go

[English](README.md)

Gói tích hợp Go cho webhook [HiTechCloud Registrar](https://developers.hitechcloud.vn/sdk) và [SDK Go HiTechCloud Registrar](https://github.com/hitechcloudvn/hitechcloud-registrar-sdk): middleware net/http ở module gốc, adapter Gin, Echo v5 và Fiber v3 ở các module con, xây trên [`hitechcloud-go-core`](https://github.com/hitechcloudvn/hitechcloud-go-core).

| Module | Đường dẫn import |
| --- | --- |
| net/http | `github.com/hitechcloudvn/hitechcloud-registrar-go-web` (package `registrarweb`) |
| Gin | `github.com/hitechcloudvn/hitechcloud-registrar-go-web/gin` (package `registrargin`) |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-registrar-go-web/echo` (package `registrarecho`) |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-registrar-go-web/fiber` (package `registrarfiber`) |

## Cài đặt

```bash
go get github.com/hitechcloudvn/hitechcloud-registrar-go-web@v0.1.0
go get github.com/hitechcloudvn/hitechcloud-registrar-go-web/gin@v0.1.0     # hoặc /echo, /fiber
```

## Cấu hình

| Biến | Công dụng |
| --- | --- |
| `HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET` | Secret ký webhook (bắt buộc để nhận webhook; không đặt: 500 `webhook_secret_not_configured`) |
| `HITECHCLOUD_REGISTRAR_URL` | Địa chỉ API (mặc định `https://epp.hitechcloud.vn/v1`) |
| `HITECHCLOUD_REGISTRAR_KEY`, `HITECHCLOUD_REGISTRAR_SECRET` | Thông tin xác thực API cho client dùng chung |
| `HITECHCLOUD_REGISTRAR_TIMEOUT`, `HITECHCLOUD_REGISTRAR_MAX_RETRIES` | Thời gian chờ (giây) và số lần thử lại của client |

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

`Client(client)` / `ClientFrom(c)` dùng chung client SDK trong mọi adapter.

## Xác minh webhook

Middleware đọc nguyên văn body, kiểm tra header `X-Registrar-Signature` bằng `VerifyWebhook` của SDK (`sha256_prefixed_ts_dot_body`, header thời gian `X-Registrar-Timestamp`, dung sai 300 giây) rồi mới gọi handler. Khi lỗi trả JSON `{"ok": false, "error": "...", "message": "..."}`:

| Mã | `error` | Khi nào |
| --- | --- | --- |
| 401 | `invalid_signature` | thiếu header, sai chữ ký, timestamp quá hạn hoặc JSON không hợp lệ |
| 500 | `webhook_secret_not_configured` | chưa đặt `HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET` |
| 413 | `invalid_body` | body lớn hơn 2 MiB (`hitechcloud.WithMaxBodyBytes`) |

Các sự kiện được tài liệu hoá: `domain.register`, `domain.transfer`, `domain.renew`, `domain.restore`, `domain.status_changed`, `domain.delete_requested`, `domain.delete`, `domain.nameservers`, `domain.contacts`, `domain.lock`, `domain.privacy`, `domain.dns`, `domain.dnssec`, `domain.host.upsert`, `domain.host.delete`, `domain.statuses`, `domain.transfer_approve`, `domain.transfer_reject`, `domain.transfer_cancel`, `domain.epp_code`, `domain.epp_code_send`, `domain.restore_report`, `operation.succeeded`.
Dùng `registrarweb.NewVerifier(secret)` với `MiddlewareWith`, `HandlerWith` hoặc `WebhookWith` của adapter để tự truyền secret; đặt `Verifier.Tolerance` để đổi khoảng thời gian chấp nhận (giá trị âm sẽ tắt kiểm tra).

## Ví dụ

```bash
HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET=... go run ./examples/nethttp
cd gin && HITECHCLOUD_REGISTRAR_WEBHOOK_SECRET=... go run ./example      # tương tự echo/, fiber/
```

## Phát triển

```bash
for m in . gin echo fiber; do (cd $m && gofmt -l . && go vet ./... && go test -race ./...); done
```

Mỗi bản phát hành gắn tag cho mọi module: `v0.1.0`, `gin/v0.1.0`, `echo/v0.1.0`, `fiber/v0.1.0`. Sinh tự động bởi hitechcloud-sdk-generator từ manifest HiTechCloud Registrar; không sửa tay.

## Giấy phép

MIT, xem [LICENSE](LICENSE).

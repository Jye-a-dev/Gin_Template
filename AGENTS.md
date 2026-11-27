# AGENTS.md — Quy chuẩn phát triển `gin_template`

## Ngôn ngữ & Kiến trúc

- **Go 1.27+ (tối thiểu 1.23+)** với **Gin** (`gin.New()`), `log/slog` cho structured logging, và `context.Context` xuyên suốt các tầng.
- **Feature-Based Hybrid**: Mỗi nghiệp vụ nằm trong `internal/modules/<feature>/` với cấu trúc tách biệt `routes/` -> `controllers/` -> `services/` -> `dto/` -> `entities/`.
- **Thin Routes & Controllers**: Route chỉ gom nhóm `*gin.RouterGroup`; Controller chỉ bind/validate DTO, gọi Service và trả response chuẩn. Toàn bộ business logic nằm ở `services/`.
- **Entry point**: `cmd/server/main.go` chỉ nạp config, khởi tạo logger/engine và quản lý graceful shutdown; tuyệt đối không nhồi handler hay business logic vào `main.go`.

## Validation, Lỗi & Response

- Validate payload/params bằng struct tag `binding:"required,..."` của Gin (`go-playground/validator/v10`).
- Không bỏ qua (`_`) lỗi trả về từ business/IO; chuyển lỗi qua `c.Error(err)` hoặc `utils.AppError` để `RecoveryAndErrorHandler` xử lý tập trung.
- Mọi response phải dùng `utils.Success` / `utils.Error` theo định dạng `{ success, data, message, timestamp }`.
- Trạng thái dùng chung trong bộ nhớ phải đồng bộ bằng `sync.RWMutex` hoặc `sync.Mutex`.

## Swagger & Chất lượng Code

- Mọi endpoint mới bắt buộc có đầy đủ Swaggo annotations (`@Summary`, `@Tags`, `@Accept`, `@Produce`, `@Param`, `@Success`, `@Failure`, `@Router`) và phải chạy `swag init -g cmd/server/main.go -o docs` để hiển thị trên `/docs`.
- Trước khi commit phải đảm bảo `gofmt`, `go vet ./...`, `golangci-lint run ./...` pass 100%.
- Tuân thủ **Conventional Commits** (`feat:`, `fix:`, `chore:`, `docs:`, `refactor:`).

# Gin Template (Production-Ready Go Backend)

Template khởi tạo dự án REST API với **Go + Gin** đạt chuẩn Production-ready, tối ưu cho cả **Solo Developer** lẫn **Team** (chỉ cần `git clone`, cấu hình `.env`, tải module và chạy ngay ở port `3000` kèm giao diện **Swagger UI** để test API trực tiếp).

---

## Tech Stack

| Thành phần             | Công nghệ / Thư viện                                | Phiên bản (`go.mod` / `package.json`)        |
| ---------------------- | --------------------------------------------------- | -------------------------------------------- |
| Ngôn ngữ               | Go                                                  | `1.27.4`                                     |
| Web Framework          | `github.com/gin-gonic/gin`                          | `v1.12.0`                                    |
| Tài liệu API (OpenAPI) | `github.com/swaggo/swag` + `gin-swagger` + `files`  | `v1.16.6` / `v1.6.1` / `v1.0.1`              |
| Biến môi trường        | `github.com/caarlos0/env/v11` + `joho/godotenv`     | `v11.4.2` / `v1.5.1`                         |
| CORS & Rate Limit      | `github.com/gin-contrib/cors` + `golang.org/x/time` | `v1.7.11` / `v0.16.0`                        |
| Structured Logging     | `log/slog` (Go Standard Library)                    | Built-in                                     |
| Hot Reload             | `air`                                               | `v1.67.4`                                    |
| Static Analysis & Lint | `golangci-lint`                                     | `v2.15.0`                                    |
| Git Hooks & Formatter  | `husky` + `lint-staged` + `commitlint` + `prettier` | `^9.1.7` / `^17.6.2` / `^21.2.4` / `^3.10.1` |

---

## Yêu cầu hệ thống

- **Go** theo phiên bản trong `.go-version` (`1.27.4`)
- **CLI Tools** (nằm trong `$GOPATH/bin`):
  - `swag` (`go install github.com/swaggo/swag/cmd/swag@latest`)
  - `air` (`go install github.com/air-verse/air@latest`)
  - `golangci-lint` (`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`)
- **Node.js & npm** (dùng cho Husky, lint-staged, commitlint và Prettier)

---

## Hướng dẫn Quick Start

```bash
# 1. Clone repository
git clone <repository-url>
cd gin_template

# 2. Tạo file cấu hình môi trường
cp .env.example .env

# 3. Tải Go modules và cài đặt Git Hooks
go mod download
npm install

# 4. Sinh Swagger docs và khởi chạy dev server (hot-reload)
make dev
# Hoặc chạy trực tiếp không qua make:
# swag init -g cmd/server/main.go -o docs && go run ./cmd/server
```

Sau khi server khởi động thành công tại port `3000`:

- **Health Check:** `http://localhost:3000/api/health`
- **Swagger UI (Test API trực tiếp):** `http://localhost:3000/docs`
- **OpenAPI JSON Spec:** `http://localhost:3000/docs-json`

---

## Biến môi trường (`.env`)

| Biến           | Mặc định                | Mô tả                                                                                                                          |
| -------------- | ----------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| `APP_ENV`      | `development`           | Môi trường chạy (`development`, `staging`, `production`, `test`). Khi `production`, Gin chạy ở `ReleaseMode` và log dạng JSON. |
| `PORT`         | `3000`                  | Cổng lắng nghe của HTTP server (`0.0.0.0:<PORT>`). Đổi giá trị này để chạy ở port khác.                                        |
| `APP_URL`      | `http://localhost:3000` | URL gốc của ứng dụng dùng để hiển thị log khi khởi động.                                                                       |
| `API_PREFIX`   | `/api`                  | Tiền tố chung cho toàn bộ API routes (ví dụ `/api/health`, `/api/examples`).                                                   |
| `SWAGGER_PATH` | `/docs`                 | Đường dẫn mount giao diện Swagger UI (tự động redirect `/docs` -> `/docs/index.html`).                                         |
| `CORS_ORIGIN`  | `*`                     | Danh sách origin được phép gọi API (phân tách bằng dấu phẩy hoặc `*`).                                                         |
| `LOG_LEVEL`    | `debug`                 | Mức độ log của `slog` (`debug`, `info`, `warn`, `error`).                                                                      |

---

## Cấu trúc thư mục & Quy tắc phân chia Layer

```text
gin_template/
├── cmd/
│   └── server/
│       └── main.go                     # Entry point: nạp env, khởi tạo server & graceful shutdown
├── docs/                               # Output của swag init (docs.go, swagger.json, swagger.yaml)
├── internal/
│   ├── app/
│   │   └── app.go                      # Khởi tạo *gin.Engine, CORS, middlewares, Swagger & routes
│   ├── config/
│   │   └── env.go                      # Parse & validate .env fail-fast bằng caarlos0/env
│   ├── common/
│   │   ├── middlewares/                # RequestID, SecurityHeaders, RateLimiter, Recovery & Logger
│   │   ├── swagger/                    # Mount Swagger UI (/docs) và OpenAPI JSON (/docs-json)
│   │   └── utils/                      # AppError, APIResponse chuẩn, slog Logger
│   ├── modules/
│   │   ├── health/                     # Endpoint GET /api/health
│   │   └── example/                    # Module CRUD mẫu (routes -> controllers -> services -> dto -> entities)
│   └── routes/
│       └── router.go                   # Gom nhóm route dưới API_PREFIX và xử lý 404 JSON
├── .air.toml                           # Cấu hình hot-reload tự động chạy swag init
├── .golangci.yml                       # Cấu hình linter chuẩn
└── Makefile                            # Tập hợp lệnh phát triển thống nhất
```

**Luồng xử lý chuẩn:** `routes` (định nghĩa endpoint) -> `controllers` (bind & validate DTO) -> `services` (xử lý business logic) -> `utils.Success` / `c.Error(err)`.

---

## Lệnh phát triển (`Makefile` / `npm scripts`)

- `make dev`: Chạy `swag init` và khởi động hot-reload server với `air`
- `make swagger`: Sinh lại tài liệu OpenAPI trong `docs/`
- `make build`: Biên dịch binary ra `bin/server`
- `make start`: Chạy binary đã build (`./bin/server`)
- `make type-check`: Chạy `go vet ./... && go build ./...`
- `make lint`: Chạy `golangci-lint run ./...`
- `make format`: Format code Go (`gofmt -w .`) và các file cấu hình/tài liệu (`prettier`)

---

## Quy ước Git Commit

Dự án áp dụng **Conventional Commits** được kiểm tra tự động qua `husky` + `commitlint`:

- `feat: ...` — Thêm tính năng mới
- `fix: ...` — Sửa lỗi
- `refactor: ...` — Tái cấu trúc code không thay đổi hành vi
- `docs: ...` — Cập nhật tài liệu
- `chore: ...` — Cập nhật cấu hình, build, dependencies

## Mô tả thay đổi

- [ ] Tính năng mới (`feat`)
- [ ] Sửa lỗi (`fix`)
- [ ] Cải tiến / Refactor (`refactor`)
- [ ] Tài liệu / Cấu hình (`docs` / `chore`)

## Checklist trước khi merge

- [ ] Đã chạy `swag init -g cmd/server/main.go -o docs` để cập nhật OpenAPI docs
- [ ] Đã chạy `go vet ./...` không có cảnh báo
- [ ] Đã chạy `golangci-lint run ./...` đạt 0 lỗi
- [ ] Đã chạy `go build -o bin/server ./cmd/server` thành công
- [ ] Đã test endpoint trực tiếp trên Swagger UI (`http://localhost:3000/docs`)

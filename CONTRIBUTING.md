# Đóng góp

Bartender Lite là phần mềm tự do theo **GPL-3.0-or-later** (dựa trên SLD – Simple
Label Designer của CORESYSTEM VN). Mọi đóng góp được nhận theo cùng giấy phép.

## Trước khi mở PR

```bash
cd src
go test ./...
go vet ./...
cd frontend && npm ci && npm run check
```

Giữ thay đổi gọn. Thay đổi giao diện thì kèm ảnh chụp. Thay đổi về máy in /
connector thì ghi rõ model máy in, giao thức và môi trường test.

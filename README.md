# Label Lite by ngthhung

<img src="docs/icon-preview.png" width="96" align="right" alt="Label Lite icon">

**Phần mềm thiết kế và in tem nhãn miễn phí cho Windows.**

Label Lite dùng để thiết kế tem nhãn (mã vạch, QR, chữ tiếng Việt, ảnh, bảng)
và in ra máy in tem như Zebra (ZD220, GK420t…), TSC (TE300…) qua mạng, USB
hoặc hàng đợi in Windows.

> Label Lite là bản sửa đổi dựa trên **SLD – Simple Label Designer**
> (Copyright © 2026 CORESYSTEM VN, GPL-3.0-or-later). Đây **không phải** bản
> SLD chính thức và không được CORESYSTEM VN bảo trợ. Xem [NOTICE](NOTICE).

## Tải về

Tải bản cài đặt mới nhất ở
[GitHub Releases](https://github.com/ngthhung-dev/bartender-lite-cook/releases/latest).
Cần Windows 10/11 x64 và Microsoft Edge WebView2 Runtime (bộ cài tự xử lý).

## Tính năng

- Thiết kế trực quan: chữ, rich text, ảnh, bảng, hình, đường kẻ, mã vạch, QR.
- Xuất 203/300 dpi, hỗ trợ tiếng Việt (font Noto Sans và font hệ thống).
- Khổ tem A4/A5/A6/A7/Letter, 4×6, 2×3…6×8 và khổ tuỳ chỉnh; in nhiều tem/trang.
- Gắn dữ liệu `{{field}}` vào chữ, mã vạch, ô bảng.
- Nhập dữ liệu CSV/TSV/JSON/Excel; truy vấn chỉ đọc SQLite và SQL Server.
- In qua TCP 9100, hàng đợi in Windows, USB (Linux) hoặc ra file để thử.
- In hàng loạt, lịch sử in, cảnh báo tem trùng.
- Nhập ZPL/EPL/TSPL thành đối tượng sửa được.
- Lưu mẫu `.sld`, xuất PNG/JPEG/PDF.

## Mẫu tem có sẵn

Trong `src/examples/`: tem tài sản IT A7, tem tài sản cố định 4×6, tem vận
chuyển 4×6, tem sản phẩm 4×6, kèm dữ liệu mẫu.

## Build

Bản cài Windows được build tự động bằng GitHub Actions
(`.github/workflows/build.yml`, chạy tay: **Actions → Build → Run workflow**).
Phiên bản tự tăng từ tag release gần nhất: 1.0.1, 1.0.2, …

Build tại máy: Go 1.26+, Node.js 22+, Wails v2.17.x — xem
[docs/build.md](docs/build.md).

## Tài liệu

- [Hướng dẫn sử dụng](docs/manual.md) (tiếng Anh)
- [Build & test](docs/build.md)
- [Giấy phép](LICENSE) · [NOTICE](NOTICE) · [Thư viện bên thứ ba](THIRD_PARTY_NOTICES.md) · [Thương hiệu SLD](TRADEMARKS.md)

## Liên hệ

- Tác giả: ngthhung
- Email: ngthhung.dev@gmail.com
- Điện thoại: 0968 799 365

## Giấy phép

Mã nguồn theo **GPL-3.0-or-later** (giữ nguyên giấy phép của SLD gốc). Font
theo SIL OFL 1.1.

Copyright © 2026 ngthhung. Phần gốc Copyright © 2026 CORESYSTEM VN.

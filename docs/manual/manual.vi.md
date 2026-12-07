# Bartender Lite — Hướng dẫn sử dụng

Phiên bản ứng dụng: 1.0.14 · Ngôn ngữ: Tiếng Việt · [English](manual.en.md) · [简体中文](manual.zh.md) · [한국어](manual.ko.md)

Bartender Lite là phần mềm thiết kế và in tem nhãn cho máy in tem (Zebra, TSC, Xprinter, Gprinter…).
Bạn thiết kế nhãn trên màn hình, gắn dữ liệu từ Excel/CSV/SQL rồi in từng tem hoặc in hàng loạt,
và có thể để phần mềm tự in khi có dữ liệu mới.

## Mục lục

1. [Cài đặt](#1-cài-đặt)
2. [Màn hình chính](#2-màn-hình-chính)
3. [Thanh tiêu đề: giao diện và ngôn ngữ](#3-thanh-tiêu-đề-giao-diện-và-ngôn-ngữ)
4. [Thanh công cụ](#4-thanh-công-cụ)
5. [Tạo nhãn và thuộc tính nhãn](#5-tạo-nhãn-và-thuộc-tính-nhãn)
6. [Thêm đối tượng](#6-thêm-đối-tượng)
7. [Chọn và chỉnh đối tượng](#7-chọn-và-chỉnh-đối-tượng)
8. [Mã vạch và mã QR](#8-mã-vạch-và-mã-qr)
9. [Khung Lớp](#9-khung-lớp)
10. [Nguồn dữ liệu và trường dữ liệu](#10-nguồn-dữ-liệu-và-trường-dữ-liệu)
11. [Tự động hoá](#11-tự-động-hoá)
12. [Nhập mã máy in (ZPL / TSPL / EPL)](#12-nhập-mã-máy-in-zpl--tspl--epl)
13. [Xuất file](#13-xuất-file)
14. [Xem trước](#14-xem-trước)
15. [In](#15-in)
16. [Cài đặt ứng dụng](#16-cài-đặt-ứng-dụng)
17. [Cài đặt máy in](#17-cài-đặt-máy-in)
18. [Thông tin tài liệu](#18-thông-tin-tài-liệu)
19. [Trợ giúp, phím tắt và xử lý sự cố](#19-trợ-giúp-phím-tắt-và-xử-lý-sự-cố)

---

## 1. Cài đặt

1. Tải bộ cài `bartender-lite-<phiên bản>-win-x64-setup.exe` từ trang
   [Releases](https://github.com/ngthhung-dev/bartender-lite-cook/releases) và chạy file.
2. **Chọn ngôn ngữ**: trang đầu tiên liệt kê Tiếng Việt (chọn sẵn), English, 简体中文, 한국어.
   Chọn ngôn ngữ khác rồi bấm **Tiếp theo** thì bộ cài tự mở lại bằng ngôn ngữ đó.
   Ngôn ngữ chọn ở đây cũng là ngôn ngữ của ứng dụng khi mở lần đầu.
3. Bấm **Tiếp theo** ở trang chào mừng, chọn thư mục cài (mặc định `C:\Program Files\bartender-lite`),
   rồi bấm **Cài đặt**. Nếu máy chưa có Microsoft Edge WebView2, bộ cài tự cài thêm.
4. Ở trang cuối, giữ dấu chọn **Mở Bartender Lite** rồi bấm **Hoàn thành** để mở ứng dụng ngay.

Bộ cài tạo biểu tượng **Bartender Lite** ở Desktop và Start Menu. Khi gỡ cài đặt, dữ liệu của bạn
(mẫu tem, cơ sở dữ liệu) vẫn được giữ trong `%APPDATA%\bartender-lite`.

## 2. Màn hình chính

![Màn hình chính](images/vi/01-main.png)

Từ trên xuống dưới:

| Vùng | Chức năng |
|---|---|
| **Thanh tiêu đề** | Tên nhãn đang mở (dấu `*` = chưa lưu), nút giao diện sáng/tối, ngôn ngữ, thu nhỏ / phóng to / đóng. |
| **Thanh công cụ** | Tạo, mở, lưu; chỉnh sửa; ẩn/hiện khung; nhập/xuất; nguồn dữ liệu; tự động hoá; xem trước; in; cài đặt; trợ giúp. |
| **Thanh ngữ cảnh** | Thay đổi theo đối tượng đang chọn. Khi chưa chọn gì: thước, lưới, bắt dính, thu phóng. |
| **Khung trái** | Trên: **Đối tượng** (thêm chữ, mã vạch, hình…). Dưới: **Thuộc tính nhãn**. Kéo vạch ngăn để đổi chiều cao hai phần. |
| **Khung vẽ** | Nhãn đang thiết kế, có thước đo mm. |
| **Khung phải — Lớp** | Danh sách đối tượng theo thứ tự chồng lớp. |
| **Thanh trạng thái** | Khổ nhãn, độ phân giải, vị trí X/Y/W/H của đối tượng đang chọn, phiên bản. |

Kéo cạnh trong của khung trái/phải để đổi độ rộng; nhấp đúp vào cạnh đó để trả về độ rộng mặc định.
Kích thước các khung được nhớ cho lần mở sau.

## 3. Thanh tiêu đề: giao diện và ngôn ngữ

![Menu ngôn ngữ trên thanh tiêu đề](images/vi/02-titlebar.png)

- Nút **mặt trời / mặt trăng / màn hình** đổi giao diện: Sáng → Tối → Theo hệ thống.
- Nút **ngôn ngữ** (biểu tượng chữ, ví dụ `VI`) mở menu chọn Tiếng Việt, English, 简体中文, 한국어.
  Giao diện đổi ngay, không cần mở lại ứng dụng.
- Kéo thanh tiêu đề để di chuyển cửa sổ; nhấp đúp để phóng to / thu về.

Giao diện tối:

![Giao diện tối](images/vi/21-main-dark.png)

## 4. Thanh công cụ

![Thanh công cụ](images/vi/03-toolbar.png)

Các nút xếp theo trình tự công việc:

| Nhóm | Nút | Chức năng |
|---|---|---|
| Tệp | **Mới**, **Mở**, **Lưu**, **Lưu thành** | Tạo nhãn trắng, mở mẫu `.sld`, lưu, lưu sang file mới. |
| Chỉnh sửa | Hoàn tác, Làm lại, Cắt, Sao chép, Dán, Nhân bản, Xoá | Thao tác với đối tượng đang chọn. |
| Hiển thị | Ẩn/hiện khung trái, Ẩn/hiện khung phải | Mở rộng vùng vẽ khi cần. |
| Trao đổi | **Nhập**, **Xuất ▾** | Nhập mã lệnh máy in; xuất mẫu, ảnh PNG/JPEG, PDF. |
| Dữ liệu | **Nguồn dữ liệu**, **Tự động hoá** | Nạp dữ liệu để in hàng loạt; tự in theo thư mục hoặc SQL. |
| Đầu ra | **Xem trước**, **In** | Xem cả trang như khi in; gửi lệnh in. |
| Ứng dụng | ⚙ Cài đặt, ? Trợ giúp | Cài đặt ứng dụng và máy in; trợ giúp nhanh (F1). |

## 5. Tạo nhãn và thuộc tính nhãn

1. Bấm **Mới** (Ctrl+N). Nếu nhãn đang mở chưa lưu, ứng dụng hỏi có lưu trước không.
2. Ở khung **Thuộc tính nhãn** (phía dưới bên trái), đặt:
   - **Tên** nhãn;
   - **Khổ có sẵn** (2×3, 4×6, A4, A5… hoặc **Tuỳ chỉnh**), **Rộng/Cao (mm)**;
   - **Độ phân giải** (203 / 300 / 600 dpi — đúng với máy in);
   - **Bố cục**: **Hướng** (dọc/ngang), **Giấy** (chỉ nhãn hoặc nhiều nhãn trên một tờ, có lề, hàng/cột);
   - **Đánh số tự động** cho mã `{{serial}}`: số bắt đầu, bước nhảy, số chữ số.
3. Bấm **Lưu** (Ctrl+S) để lưu thành file `.sld`.

![Thuộc tính nhãn](images/vi/07-label-props.png)

Khi có thay đổi chưa lưu, ứng dụng tự lưu nháp mỗi giây. Nếu ứng dụng tắt đột ngột, lần mở sau
sẽ hỏi **Khôi phục bản nháp**. Bản nháp không bao giờ ghi đè file `.sld` gốc.

## 6. Thêm đối tượng

![Khung Đối tượng](images/vi/04-objects.png)

1. Ở khung **Đối tượng**, bấm loại cần thêm:
   - **Văn bản** — một dòng chữ; **Văn bản định dạng** — nhiều dòng, đậm/nghiêng/gạch chân, màu, danh sách;
   - **Mã vạch**, **Mã QR**;
   - **Hình ảnh** (PNG, JPEG, GIF, SVG), **Bảng**;
   - **Hình khối**: hình chữ nhật, bo góc, elip, tam giác, thoi, ngũ giác, lục giác, ngôi sao, mũi tên, đường kẻ.
2. Đối tượng mới xuất hiện trên nhãn và được chọn sẵn. Kéo để đặt đúng chỗ.
   Chữ mới mặc định căn giữa theo cả chiều ngang và chiều dọc.

## 7. Chọn và chỉnh đối tượng

### Chọn và di chuyển

- Bấm vào đối tượng để chọn; **Ctrl+bấm** để chọn thêm; kéo trên vùng trống (hoặc **Alt+kéo**) để quét chọn.
- Kéo để di chuyển, kéo 8 nút vuông để đổi cỡ, kéo nút tròn phía trên để xoay.
- Phím mũi tên dịch 0,5 mm (giữ **Shift** = 5 mm).
- **Bắt dính** (thanh ngữ cảnh) giúp canh theo lưới 0,5 mm, cạnh/tâm của đối tượng khác và tâm nhãn.

![Đối tượng đang chọn và thanh ngữ cảnh](images/vi/05-select.png)

Khi chọn một đối tượng, **thanh ngữ cảnh** hiện biểu tượng và loại đối tượng (ví dụ *Văn bản*, *Mã QR*)
cùng các nút chỉnh nhanh: phông chữ, cỡ chữ, đậm/nghiêng, màu, góc xoay, lật, căn lề, thứ tự lớp,
khoá, ẩn. Thanh trạng thái hiện vị trí **X / Y**, kích thước **W / H** (mm) và **Lớp**.

### Popup thuộc tính đối tượng

**Nhấp đúp** vào đối tượng (trên nhãn hoặc trong khung Lớp) để mở **Thuộc tính đối tượng**:

![Popup thuộc tính đối tượng](images/vi/06-props.png)

- Bên trái là **khung xem trước** của riêng đối tượng, cập nhật ngay khi bạn chỉnh.
- Bên phải là mọi thuộc tính: tên, **Trường dữ liệu**, vị trí X/Y, rộng/cao, góc xoay, nội dung,
  **Số dòng tối đa**, phông, cỡ chữ, đậm/nghiêng, căn lề, màu…
- Bấm **Đóng** khi xong; mọi thay đổi đã áp dụng ngay.

### Văn bản và văn bản định dạng

- Gõ nội dung trực tiếp trong thuộc tính, hoặc bấm nút sửa để mở trình soạn thảo văn bản định dạng.
- **Số dòng tối đa**: giới hạn số dòng; phần thừa kết thúc bằng "…".
- Phông chữ có thể là Noto Sans có sẵn hoặc bất kỳ phông nào cài trên máy.

### Bảng

Nhấp đúp vào bảng (hoặc nút **Sửa bảng**) để thêm/bớt hàng, cột, đặt hàng tiêu đề, viền, khoảng đệm,
căn lề và phông chữ cho từng ô. Trong ô có thể gõ `{{tên_cột}}` để lấy dữ liệu.

## 8. Mã vạch và mã QR

![Thanh ngữ cảnh khi chọn mã vạch](images/vi/09-barcode-ctx.png)

1. Thêm **Mã vạch** hoặc **Mã QR**, rồi nhấp đúp để mở thuộc tính.
2. Chọn **loại mã** (Code 128, Code 39, Code 93, EAN-13, EAN-8, UPC-A, ITF, ITF-14, Codabar,
   QR, Data Matrix, PDF417, Aztec) và nhập **dữ liệu**, hoặc gắn `{{tên_cột}}`.
3. Bật **Hiện chữ** để in nội dung dưới mã; chỉnh **căn lề**, **cỡ chữ**, **đậm/nghiêng** của dòng chữ đó.
   Chữ luôn nằm gọn trong khung đối tượng; dữ liệu dài tự xuống dòng.
4. Với mã QR, chọn **Mức sửa lỗi**: L (7%), M (15%, mặc định), Q (25%), H (30%).

Khi đặt **Số dòng tối đa**, mã vạch/QR giữ nguyên kích thước dù dữ liệu dài hay ngắn, chữ luôn bắt đầu
ở dòng 1 ngay dưới mã. Dữ liệu sai quy tắc (ví dụ EAN-13 sai số kiểm tra) được báo bằng chữ đỏ và ở
thanh trạng thái.

Những loại mã hiện trong danh sách được chọn ở **Cài đặt → Chung → Các loại mã vạch**.

## 9. Khung Lớp

![Khung Lớp, chọn nhiều đối tượng](images/vi/08-layers.png)

- Mỗi dòng là một đối tượng, có biểu tượng loại (chữ, mã vạch, QR, hình…).
- Bấm dòng để chọn; **Ctrl/Shift+bấm** hoặc đánh dấu ô vuông để chọn nhiều.
- **Kéo thả** dòng để đổi thứ tự chồng lớp.
- Biểu tượng con mắt: **ẩn/hiện**; ổ khoá: **khoá** (không kéo nhầm được).
- Chọn nhiều đối tượng rồi bấm **Nhóm** để gộp thành một nhóm; nhấp đúp tên nhóm để đổi tên.

## 10. Nguồn dữ liệu và trường dữ liệu

Dùng **Nguồn dữ liệu** để in hàng loạt từ một danh sách, giống trộn thư trong Word.

![Hộp thoại Nguồn dữ liệu](images/vi/12-data.png)

1. Bấm **Nguồn dữ liệu** trên thanh công cụ.
2. Chọn một cách nạp dữ liệu:
   - **Nhập CSV / JSON / Excel** — chọn file `.csv`, `.tsv`, `.json`, `.xlsx`, `.xlsm`;
   - **SQLite (chỉ đọc)** — chọn file `.db` / `.sqlite` và nhập câu `SELECT`;
   - **SQL Server (chỉ đọc)** — nhập máy chủ, cơ sở dữ liệu, tài khoản; có thể lưu kết nối
     (mật khẩu được mã hoá), mặc định bật mã hoá kết nối TLS.
3. Gắn cột vào nhãn bằng `{{tên_cột}}` trong văn bản, mã vạch, mã QR hoặc ô bảng. Ví dụ file có cột
   `ma_hang`, `ten_hang`: chữ `Tên: {{ten_hang}}`, dữ liệu mã vạch `{{ma_hang}}`.
4. Bấm một dòng trong bảng dữ liệu để xem nhãn của dòng đó trên khung vẽ.

Mã có sẵn, không cần cột dữ liệu:

| Mã | Ý nghĩa |
|---|---|
| `{{serial}}` | Số chạy tự động (đặt bắt đầu/bước/số chữ số ở **Thuộc tính nhãn**). `{{serial:5}}` = 5 chữ số. |
| `{{date}}`, `{{time}}`, `{{datetime}}` | Ngày/giờ lúc in. Định dạng riêng: `{{date:DD/MM/YYYY}}`, `{{time:HH:mm}}`. |

Mục **API tích hợp** cho phép phần mềm khác (ERP, MES, script) gửi lệnh in qua mạng nội bộ của máy.
Mặc định tắt; bật trong **Cài đặt** khi cần.

## 11. Tự động hoá

Tự động hoá giúp **tự in mà không cần bấm In**. Ứng dụng phải đang mở.

### Tạo một tự động hoá

![Hộp thoại Tự động hoá](images/vi/13-automations.png)

1. Bấm **Tự động hoá** trên thanh công cụ.
2. Bấm **Tự động hoá mới**, rồi điền:
   - **Tên**; **Loại**: **Theo dõi thư mục** hoặc **Truy vấn SQL định kỳ**;
   - **Bật (chạy theo chu kỳ)** — tự động hoá mới được bật sẵn;
   - **Tên mẫu** (để trống = mẫu đang mở), **Máy in**, **Chu kỳ (giây)** (tối thiểu 5 giây);
   - Địa chỉ máy in riêng (không bắt buộc);
   - Theo dõi thư mục: **Thư mục theo dõi**, ví dụ `D:\InTem\Kho`;
   - Truy vấn SQL: chọn kết nối SQL Server đã lưu ở **Nguồn dữ liệu** và câu truy vấn.
3. Bấm **Tạo tự động hoá**. Dòng mới hiện **Đang chạy** (chữ xanh).

Cách hoạt động:

- **Theo dõi thư mục**: mỗi chu kỳ ứng dụng xem thư mục; file `.csv/.tsv/.json/.xlsx/.xlsm` mới được in
  hết các dòng rồi chuyển vào thư mục con `processed/` (lỗi thì vào `error/`). Mỗi file chỉ in một lần.
  File khoá của Excel (`~$…`) được bỏ qua.
- **Truy vấn SQL định kỳ**: lần đầu in mọi dòng; các lần sau chỉ in **dòng mới**.
- Nút trên mỗi dòng: ⏻ bật/tạm dừng (xanh = đang chạy), ▶ chạy ngay, 🗑 xoá.
- Dòng chữ nhỏ dưới tên cho biết loại, trạng thái và kết quả lần chạy gần nhất
  (ví dụ `files=1 records=20`, hoặc thông báo lỗi).

### Thao tác với nhiều tự động hoá

![Sửa nhiều tự động hoá cùng lúc](images/vi/14-automation-bulk.png)

1. Đánh dấu ô vuông ở các dòng cần thao tác (hoặc ô **Chọn tất cả** ở trên cùng).
2. Thanh thao tác hiện ra: **Sửa**, **Bật**, **Tạm dừng**, **Chạy ngay**, **Nhân bản**, **Xoá**
   (bấm Xoá hai lần để xác nhận).
3. **Sửa các mục đã chọn**: chỉ những ô bạn điền mới được đổi (trạng thái, mẫu, máy in, chu kỳ, địa chỉ);
   ô để trống giữ nguyên giá trị riêng của từng tự động hoá. Bấm **Áp dụng cho N tự động hoá**.
4. **Kéo thả** dòng để đổi thứ tự; kéo một dòng đang được chọn thì cả nhóm đã chọn di chuyển cùng.

Lưu ý: không cho hai tự động hoá cùng theo dõi một thư mục. Bản nhân bản được tạo ở trạng thái tạm dừng
để tránh điều này.

## 12. Nhập mã máy in (ZPL / TSPL / EPL)

![Hộp thoại Nhập mã máy in](images/vi/10-import.png)

1. Bấm **Nhập** trên thanh công cụ.
2. Dán mã lệnh (ví dụ `^XA^FO50,50^A0N,30,30^FDHello^FS^XZ`) hoặc bấm **Chọn tệp…** để mở file
   `.zpl` / `.tspl` / `.txt`.
3. Giữ **Tự nhận dạng** hoặc chọn định dạng, rồi bấm **Nhập**.

Ứng dụng tạo các đối tượng chữ, mã vạch, QR, khung… để bạn chỉnh tiếp. Lệnh không chuyển được
(ví dụ ảnh raster) được liệt kê trong danh sách cảnh báo.

## 13. Xuất file

![Menu Xuất](images/vi/11-export.png)

| Mục | File | Dùng để |
|---|---|---|
| **Mẫu** | `.sld` | File của ứng dụng: mang sang máy khác, gửi người khác sửa tiếp. |
| **Hình ảnh** | `.png` | Ảnh nét, nền trắng: gửi Zalo, chèn tài liệu. |
| **Hình ảnh** | `.jpg` | Ảnh nhẹ hơn PNG. |
| **Tài liệu** | `.pdf` | In ở tiệm, máy in văn phòng, lưu hồ sơ. |

Ảnh và PDF được tạo theo **bản ghi dữ liệu đang chọn** trong Nguồn dữ liệu.

## 14. Xem trước

![Xem trước trang](images/vi/15-preview.png)

Bấm **Xem trước** để xem **cả trang đúng như khi in**: khổ giấy, lề, nhiều nhãn trên một tờ.
Khi đã nạp dữ liệu, dùng **◀ / ▶** (hoặc phím mũi tên trái/phải) để xem từng bản ghi.
Nên xem trước khi in số lượng lớn để tránh tốn giấy.

## 15. In

![Hộp thoại In](images/vi/16-print.png)

1. Bấm **In** (Ctrl+P).
2. Chọn **Máy in** (danh sách lấy từ **Cài đặt → Máy in**). Có thể sửa **Kết nối / địa chỉ** cho lần in này.
3. Đặt **Số bản**. Khi có dữ liệu, chọn in bản ghi hiện tại hay tất cả bản ghi.
4. Bấm **In**.

- Nếu nội dung đã từng in, ứng dụng hỏi lại (**Vẫn in**) để tránh in trùng mã tài sản/số seri.
- Khi in hàng loạt, **Huỷ phần còn lại** dừng trước tem kế tiếp; tem đã gửi sang máy in thì không thu hồi được.
- Nhãn có tiếng Việt, tiếng Trung, tiếng Hàn: dùng máy in ở chế độ **raster** để in đúng như màn hình.

## 16. Cài đặt ứng dụng

![Cài đặt — thẻ Chung](images/vi/17-settings.png)

Bấm ⚙ trên thanh công cụ. Thẻ **Chung** gồm:

- **Máy in mặc định**: được chọn sẵn khi mở hộp thoại In.
- **Các loại mã vạch**: chọn loại hiện trong danh sách mã vạch (loại thông dụng bật sẵn).
- **API tích hợp**: cho phép/không cho phép phần mềm khác gửi lệnh in.
- **Lịch sử in**: các lần in gần đây, có nút xoá.
- **Giới thiệu**: phiên bản, nơi lưu dữ liệu.

## 17. Cài đặt máy in

![Cài đặt — thẻ Máy in](images/vi/18-printers.png)

Trong **Cài đặt**, chọn thẻ **Máy in**:

1. Chọn máy in trong danh sách bên trái. **Kéo thả** để đổi thứ tự danh sách.
2. Sửa thông tin bên phải:
   - **Tên hiển thị**, khổ giấy rộng/cao (mm), **Độ phân giải** (203/300 dpi);
   - **Chế độ**: **lệnh gốc** (ZPL/TSPL — nhanh, phụ thuộc phông của máy in) hoặc **raster**
     (gửi ảnh — in đúng như màn hình, nên dùng cho tiếng Việt/Trung/Hàn);
   - **Độ đậm**, **Tốc độ**;
   - **Kết nối / địa chỉ**: máy in mạng `192.168.1.50:9100`; máy in USB trên Windows
     `spool:Tên máy in` (đúng tên trong *Printers & scanners*); file thử `file:C:\test.zpl`;
   - **Căn chỉnh**: **Lệch X/Y (mm)** khi tem in lệch đều; **Cảm biến giấy**: khe giữa các nhãn,
     vạch đen hoặc giấy liên tục.
3. Bấm **Lưu**. **Thử kết nối** kiểm tra máy in mạng có phản hồi không; **Đặt mặc định** chọn máy in
   mặc định.
4. **Xoá** (bấm hai lần) để bỏ máy in không dùng; nút **Khôi phục máy in đã xoá** đưa chúng trở lại.

## 18. Thông tin tài liệu

![Thông tin tài liệu](images/vi/20-docinfo.png)

Bấm biểu tượng ⓘ cạnh **Nhãn** trong Thuộc tính nhãn (hoặc **Ctrl+I**) để lưu mô tả, tác giả,
công ty, phòng ban, thẻ, phiên bản sửa đổi, ghi chú và các trường tuỳ chỉnh vào file `.sld`.
Các thông tin này không được in ra trừ khi bạn thêm chúng thành văn bản trên nhãn.

## 19. Trợ giúp, phím tắt và xử lý sự cố

![Trợ giúp nhanh](images/vi/19-help.png)

Bấm **?** trên thanh công cụ hoặc phím **F1** để mở trợ giúp nhanh trong ứng dụng.

### Phím tắt

| Phím | Chức năng |
|---|---|
| `Ctrl+N` / `Ctrl+O` | Nhãn mới / Mở |
| `Ctrl+S` / `Ctrl+Shift+S` | Lưu / Lưu thành |
| `Ctrl+Z` / `Ctrl+Shift+Z` | Hoàn tác / Làm lại |
| `Ctrl+C` / `Ctrl+X` / `Ctrl+V` | Sao chép / Cắt / Dán |
| `Ctrl+D` | Nhân bản |
| `Ctrl+A` | Chọn tất cả |
| `Ctrl+P` | In |
| `Ctrl+I` | Thông tin tài liệu |
| `Ctrl+0` | Vừa màn hình |
| `Ctrl++` / `Ctrl+-` | Phóng to / thu nhỏ |
| Phím mũi tên | Dịch đối tượng 0,5 mm (Shift = 5 mm) |
| `Delete` | Xoá đối tượng |
| `F1` | Trợ giúp |
| `Esc` | Đóng hộp thoại / bỏ chọn |

### Xử lý sự cố

- **Chữ bị lỗi phông khi in**: chuyển máy in sang chế độ **raster**.
- **Tem in lệch đều**: **Cài đặt → Máy in → Căn chỉnh**, chỉnh lệch X/Y từng 0,5 mm.
  Máy in đẩy thừa tem: kiểm tra loại cảm biến giấy và khoảng cách khe.
- **Máy in mạng không in**: bấm **Thử kết nối**; kiểm tra máy in bật cổng 9100 và không bị tường lửa chặn.
- **Tự động hoá không chạy**: dòng trạng thái phải là **Đang chạy**; kiểm tra đường dẫn thư mục, tên mẫu
  và dòng thông báo dưới tên tự động hoá.
- **Ứng dụng tắt đột ngột**: lần mở sau chọn **Khôi phục bản nháp**.
- Dữ liệu ứng dụng nằm ở `%APPDATA%\bartender-lite` (cơ sở dữ liệu `bartender-lite.db`, bản nháp `draft.json`).

---

Bartender Lite by ngthhung — Copyright © 2026 ngthhung · ngthhung.dev@gmail.com · 0968 799 365

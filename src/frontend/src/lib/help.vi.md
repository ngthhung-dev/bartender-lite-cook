# Bartender Lite — Trợ giúp nhanh

Bartender Lite by ngthhung là phần mềm thiết kế nhãn miễn phí cho Windows và Linux.
Phần này hướng dẫn cách dùng cơ bản. Nhấn **F1** bất cứ lúc nào để mở lại.

Đổi ngôn ngữ giao diện (Tiếng Việt / English / 简体中文 / 한국어) bằng nút ngôn ngữ trên thanh công cụ
hoặc trong **Cài đặt → Giới thiệu → Ngôn ngữ**.

## Thanh công cụ: các nút chính

### Nhập
Chuyển **mã lệnh của máy in tem** thành nhãn để chỉnh trong app.
Máy in tem nhận chuỗi lệnh theo ngôn ngữ riêng: **ZPL** (Zebra), **TSPL**
(TSC, Xprinter, Gprinter…), **EPL** (Zebra đời cũ), ví dụ
`^XA^FO50,50^A0N,30,30^FDXin chao^FS^XZ`.

- Dán đoạn mã hoặc chọn file `.zpl` / `.tspl` / `.txt`, để **Tự nhận dạng**
  hoặc chọn loại, rồi bấm Nhập.
- App tạo các phần tử chữ, mã vạch, QR, khung… tương ứng để chỉnh tiếp. Lệnh
  không chuyển được (ví dụ ảnh dạng lệnh in) được liệt kê trong cảnh báo.
- Dùng khi đã có tem do phần mềm khác hoặc ERP xuất ra dạng ZPL/TSPL và muốn
  sửa lại thay vì vẽ từ đầu.

### Xuất ▾
Lưu nhãn ra file:

| Mục | File | Dùng để |
|---|---|---|
| **Mẫu** | `.sld` | File mẫu của app: mang sang máy khác, gửi người khác mở lại để sửa |
| **Hình ảnh PNG** | `.png` | Ảnh nét, nền trắng: gửi Zalo, chèn tài liệu |
| **Hình ảnh JPEG** | `.jpg` | Ảnh nhẹ hơn PNG |
| **Tài liệu PDF** | `.pdf` | In ở tiệm, in bằng máy in văn phòng, lưu hồ sơ |

Ảnh và PDF xuất theo **bản ghi dữ liệu đang chọn** (xem **Nguồn dữ liệu**).

### Xem trước
Hiện **cả trang giấy đúng như khi in**: khổ giấy, lề, nhiều tem trên một tờ
nếu có đặt số dòng/số cột. Có dữ liệu thì bấm **◀ Trước / Sau ▶** (hoặc phím
mũi tên trái/phải) để xem từng bản ghi. Nên xem trước khi in hàng loạt để khỏi
phí giấy.

### In
Gửi nhãn xuống máy in.

- **Máy in**: chọn một máy đã khai báo trong **Cài đặt ứng dụng → Máy in**.
- **Phạm vi**: chỉ bản ghi đang chọn, hoặc tất cả bản ghi (in hàng loạt).
- **Số bản**: số tem in cho mỗi bản ghi.
- **Cảnh báo in trùng**: tem có nội dung giống hệt đã từng in thì app hỏi lại
  **Vẫn in**, tránh in trùng mã tài sản hay số sê-ri.
- In hàng loạt: **Huỷ phần còn lại** dừng trước tem kế tiếp; tem đã gửi xuống
  máy in thì không thu lại được.

### Nguồn dữ liệu
**In tem hàng loạt từ danh sách**, giống trộn thư trong Word.

1. Nạp dữ liệu: **Excel** (`.xlsx`), **CSV**, **TSV**, **JSON**; truy vấn
   **SQL Server** (chỉ đọc, kết nối lưu lại được, mật khẩu được mã hoá); hoặc
   file **SQLite** (`.db`).
2. Gắn cột vào nhãn bằng `{{tên_cột}}` trong chữ, mã vạch, QR hay ô bảng. Ví dụ
   file có cột `ma_sp`, `ten_sp`: chữ `Tên: {{ten_sp}}`, dữ liệu mã vạch
   `{{ma_sp}}`.
3. Bấm một dòng trong bảng dữ liệu: nhãn trên màn hình hiện theo dòng đó.
4. In với phạm vi **Tất cả bản ghi**: 500 dòng ra 500 tem, mỗi tem một nội dung.

Mã tự sinh không cần cột: `{{serial}}` (số thứ tự tự tăng; đặt bắt đầu, bước,
số chữ số ở **Thuộc tính nhãn → Số sê-ri**), `{{date}}`, `{{time}}` (ngày giờ
lúc in, ví dụ `{{date:DD/MM/YYYY}}`).

Mục **Integration API** cho phần mềm khác (ERP, MES, script) gửi lệnh in qua
mạng nội bộ của máy. Mặc định tắt; chỉ bật khi có hệ thống cần nối vào
(xem mục 11).

### Tự động hoá
**In tự động, không cần bấm In.** App phải đang mở.

- **Theo dõi thư mục**: cứ mỗi X giây app kiểm tra một thư mục (ví dụ
  `D:\CanIn`). Có file Excel/CSV/JSON mới thì tự in toàn bộ các dòng bằng mẫu
  đã chọn, rồi chuyển file sang `processed/` (lỗi thì sang `error/`). Mỗi file
  chỉ in một lần. Ví dụ: kho xuất danh sách hàng nhập vào thư mục chung, tem tự
  in ra.
- **Truy vấn SQL định kỳ**: dùng kết nối SQL Server đã lưu trong **Nguồn dữ liệu**,
  cứ mỗi X giây chạy câu truy vấn. Lần đầu in tất cả, các lần sau **chỉ in dòng
  mới**. Ví dụ: có đơn hàng mới trong cơ sở dữ liệu thì tem giao hàng tự in.

Mỗi quy tắc có tên, bật/tắt, mẫu tem, máy in, chu kỳ (tối thiểu 5 giây) và nút
**Chạy ngay** để thử. Chi tiết ở mục 6.

### ⚙ Cài đặt ứng dụng
Gồm 2 thẻ: **Chung** (bên dưới) và **Máy in** (mục kế tiếp).

- **Máy in mặc định**: chọn sẵn khi mở hộp thoại In.
- **Loại mã vạch**: loại nào hiện trong danh sách khi tạo mã vạch (Code 128,
  EAN-13, QR, Data Matrix…). Mặc định bật các loại thông dụng.
- **Integration API**: bật/tắt việc cho phần mềm khác gửi lệnh in.
- **Lịch sử in**: các lần in gần đây, có nút xoá.
- **Giới thiệu**: phiên bản, nơi lưu dữ liệu, **ngôn ngữ**, **giao diện
  sáng/tối**.

### ⚙ Cài đặt ứng dụng → Máy in
Khai báo từng máy in tem. Kéo máy in trong danh sách để đổi thứ tự; máy không
dùng có thể xoá và khôi phục lại sau.

- **Tên hiển thị**, **khổ giấy**, **độ phân giải** (203/300 dpi, ghi trên máy).
- **Kiểu lệnh**: ZPL (Zebra) hoặc TSPL (TSC, Xprinter…).
- **Chế độ**: **Native** gửi lệnh chữ, in nhanh nhưng phụ thuộc phông của máy
  in, dễ lỗi dấu tiếng Việt; **Raster** gửi nguyên hình, **in giống y màn hình**,
  nên dùng cho tiếng Việt, tiếng Trung, tiếng Hàn.
- **Độ đậm**, **tốc độ**.
- **Địa chỉ kết nối**: máy in mạng `192.168.1.50:9100`; máy USB trên Windows
  `spool:Tên máy in` (đúng tên trong *Printers & scanners*); in thử ra file
  `file:C:\test.zpl`.
- **Hiệu chỉnh**: tem in lệch đều thì chỉnh **độ lệch X/Y** (mỗi lần 0,5 mm);
  chọn cảm biến giấy: tem có khe hở, vạch đen, hay giấy liên tục.
- **Kiểm tra kết nối** để thử máy in mạng có phản hồi không.

**Cách dùng thường ngày:** khai báo máy in một lần ở ⚙ → Máy in → thiết kế tem → in
nhiều thì nạp Excel ở **Nguồn dữ liệu** và gắn `{{cột}}` → **Xem trước** → **In**.
**Tự động hoá** dành cho khi muốn tem tự in ra mà không cần ai bấm.

## 1. Bắt đầu một nhãn

- **Mới** tạo nhãn trống. Nếu tài liệu hiện tại có thay đổi chưa lưu,
  Bartender Lite sẽ hỏi có lưu trước không.
- **Mở** tải một mẫu `.sld`.
- **Lưu** cập nhật tài liệu hiện tại. Nếu tài liệu được mở từ tệp `.sld`,
  tệp đó cũng được cập nhật.
- **Lưu thành** ghi ra tệp `.sld` mới và chuyển tài liệu sang tệp đó.
- Danh sách **Khổ có sẵn** và **Giấy** có các khổ giao hàng thông dụng
  (2×3, 2×4, 4×4.25, 4×6, 4×8, 6×3, 6×8, A4, A5, A6, A7, Letter) và Tuỳ chỉnh.
- Khi tài liệu có thay đổi chưa lưu, Bartender Lite tự lưu bản nháp khoảng mỗi giây.
  Nếu app bị tắt đột ngột, lần mở sau sẽ hỏi **Khôi phục bản nháp** hoặc
  **Bỏ bản nháp**. Tự lưu không bao giờ ghi đè tệp `.sld` gốc; chỉ
  **Lưu** mới ghi.
- **Thông tin tài liệu**: bấm biểu tượng ⓘ cạnh **Thuộc tính → Nhãn** hoặc
  nhấn **Ctrl+I**. Lưu mô tả, tác giả, công ty, phòng ban, thẻ, phiên bản,
  ghi chú và trường tuỳ chỉnh trong tệp `.sld`. Các thông tin này không được in
  trừ khi bạn thêm thành văn bản.

## 2. Thao tác cơ bản trên khung vẽ

- Bấm vào đối tượng để chọn.
- Kéo để di chuyển; dùng tám nút nắm để đổi kích thước; dùng nút tròn để xoay.
- **Ctrl+click** thêm/bớt đối tượng khỏi vùng chọn.
- Kéo trên vùng trống (hoặc **Alt+kéo**) để quét chọn.
- Con lăn chuột / **Ctrl +/−** để phóng to/thu nhỏ; **Ctrl+0** để vừa nhãn.
- Phím mũi tên dịch vùng chọn (giữ Shift = 5 mm).
- **Ctrl+C / Ctrl+X / Ctrl+V** sao chép, cắt và dán đối tượng hoặc nhóm.
- **Ctrl+D** nhân bản; **Delete** xoá.
- **Bắt dính** (thanh công cụ) bắt vào lưới 0,5 mm, cạnh/tâm đối tượng và
  tâm nhãn. Đường gióng đỏ đứt nét hiện khi kéo. Tắt đi để đặt tự do.
- Trong bảng **Lớp**, double-click tên nhóm để đổi tên. Dùng nút ↑ / ↓ trên
  dòng nhóm để đưa cả nhóm lên hoặc xuống trong thứ tự lớp. Kéo thả dòng để
  sắp xếp lại; giữ **Shift** khi bấm để chọn liên tiếp nhiều lớp.

## 3. Đối tượng

Dùng bảng **Đối tượng** bên trái:

- **Văn bản** — chữ một dòng.
- **Văn bản định dạng** — nhiều dòng, định dạng riêng từng đoạn: đậm, nghiêng,
  gạch chân, gạch ngang, tô nền, phông, cỡ chữ, màu, chỉ số trên/dưới và danh sách.
- **Mã vạch / Mã QR** — chọn loại mã và dữ liệu.
- **Hình ảnh** — PNG, JPEG, GIF hoặc SVG (SVG được chuyển thành ảnh khi nhập).
- **Bảng** — dòng/cột, dòng tiêu đề, viền, lề trong ô và căn lề.
- **Hình khối và đường** — chữ nhật, chữ nhật bo góc, elip, tam giác,
  hình thoi, ngũ giác, lục giác, ngôi sao, mũi tên và đường thẳng.

Nhấp đúp vào một đối tượng (trên nhãn hoặc trong **Lớp**) để mở cửa sổ
**Thuộc tính đối tượng**: chỉnh chính xác vị trí, kích thước, góc xoay, kiểu dáng,
liên kết dữ liệu và mọi thiết lập khác. Văn bản, văn bản định dạng và bảng có nút
sửa nội dung ở đó và trên thanh công cụ. Khổ nhãn, bố cục và số sê-ri nằm ở
**Thuộc tính nhãn** bên trái.

## 4. Văn bản và văn bản định dạng

- Trình sửa văn bản định dạng có menu **Trường** cho các cột dữ liệu và menu
  **Mã chèn** cho `{{serial}}`, `{{date}}`, `{{time}}` và `{{datetime}}`.
- Danh sách dấu chấm/đánh số chỉ áp dụng cho các dòng đang chọn.
- **Áp dụng** ghi nội dung vào nhãn; **Huỷ** bỏ các thay đổi.
- Phông chữ có thể là Noto Sans đi kèm hoặc bất kỳ phông nào cài trên máy.
  Chữ CJK (Hàn, Trung, Nhật, Đài) dùng phông CJK dự phòng của hệ thống.
- Khung chữ tự nới ra cho vừa nội dung, chữ không bao giờ tràn khỏi khung.
- **Số dòng tối đa** giới hạn số dòng hiển thị; chữ thừa bị cắt và kết thúc
  bằng "…". Áp dụng cho văn bản, văn bản định dạng và chữ dưới mã vạch/QR.

## 5. Trường dữ liệu và cơ sở dữ liệu

Mở **Nguồn dữ liệu** để tải bản ghi. Bartender Lite không gắn với cơ sở dữ liệu hay
ngành nghề cụ thể nào; bảng nào có cột đều dùng được:

- CSV, TSV, JSON và Excel (`.xlsx` / `.xlsm`).
- Truy vấn SQL Server chỉ đọc. **Mã hoá kết nối (TLS)** được bật sẵn cho kết nối
  mới; chỉ bỏ chọn khi máy chủ không hỗ trợ TLS. Truy vấn chạy trong giao dịch
  được rollback; nên dùng tài khoản cơ sở dữ liệu chỉ đọc nếu có thể.
- Tệp SQLite trên máy (`.db`, `.sqlite`, `.sqlite3`) với truy vấn
  `SELECT` / `WITH`. Có thể là CMDB, kho hàng, dữ liệu trích từ ERP,
  danh mục sản phẩm hay bảng bất kỳ.

Chỗ chèn trường dùng cặp ngoặc nhọn kép: `{{column}}`. Dùng được trong văn bản,
văn bản định dạng, dữ liệu mã vạch và ô bảng. Ví dụ:

```text
Item: {{item_name}}
Serial: {{serial}}
Notes: {{notes}}
```

Trong ô bảng, gõ `{{column}}` hoặc chọn ô rồi dùng menu **Trường**. Bảng
**Nguồn dữ liệu** chọn bản ghi hiển thị trên khung vẽ và bản xem trước. Bộ dữ liệu đang
dùng sẽ được xoá khi tạo nhãn mới hoặc mở mẫu khác, để bản xem trước và phạm vi
in luôn khớp với công việc hiện tại.

Mã chèn động không cần cột dữ liệu:

- `{{serial}}` — số thứ tự của bản ghi hiện tại. Đặt **Bắt đầu**, **Bước nhảy**
  và **Padding** trong **Thuộc tính → Nhãn → Đánh số thứ tự**.
- `{{serial:5}}` — đặt riêng số chữ số cho mã này.
- `{{date}}`, `{{time}}`, `{{datetime}}` — ngày/giờ hiện tại.
- Định dạng riêng: `{{date:DD/MM/YYYY}}`, `{{time:HH:mm}}`,
  `{{datetime:YYYY-MM-DD HH:mm}}`. Kiểu định dạng của Go như `02/01/2006` cũng dùng được.

Nếu bộ dữ liệu có cột trùng tên (ví dụ `serial` hoặc `date`), giá trị của cột
được ưu tiên hơn mã chèn động.

Bartender Lite kiểm tra bản ghi hiện tại ngay khi bạn sửa: thiếu trường, chữ không
vừa khung và mã vạch sai sẽ hiện thành số **lỗi** ở thanh trạng thái. Bấm vào để
xem; hộp thoại In cũng cảnh báo trước khi gửi.

## 6. Tự động hoá

Tự động hoá in mà không cần bấm **In**; app phải đang mở.
Mở **Tự động hoá** từ thanh công cụ.

Thiết lập chung:

- **Tên**, **Bật**, **Mẫu** (để trống = mẫu hiện tại),
  **Máy in**, địa chỉ riêng (tuỳ chọn) và **Chu kỳ** (tối thiểu 5 giây).
- **Chạy ngay** chạy một lần ngay lập tức.
- Mỗi tự động hoá hiện lần chạy và trạng thái gần nhất.

**Theo dõi thư mục**:

- Kiểm tra thư mục theo từng chu kỳ.
- Nhận `.csv`, `.tsv`, `.json`, `.xlsx` và `.xlsm`.
- Nhập tệp, in hàng loạt mọi dòng với mẫu đã chọn, rồi chuyển tệp vào
  `processed/`.
- Tệp nhập lỗi được chuyển vào `error/`.
- Mỗi tệp được nhận dạng (đường dẫn + kích thước + thời gian sửa) nên tệp đã xử lý
  không bị in hai lần.

**Truy vấn SQL định kỳ**:

- Dùng kết nối SQL Server đã lưu trong **Nguồn dữ liệu**; mật khẩu vẫn được mã hoá.
- Lần chạy đầu in mọi dòng truy vấn trả về.
- Các lần sau chỉ in dòng chưa gặp.
- Mỗi dòng được nhận dạng bằng SHA-256 của nội dung dòng; dùng `ORDER BY` và khoá
  ổn định để nhận ra dòng mới chính xác.
- Lần chạy lỗi không đánh dấu dòng là đã gặp; chúng sẽ được chạy lại.

API tích hợp cục bộ (`POST /api/v1/print`) cũng có thể được gọi từ ERP,
MES hoặc script bên ngoài. Cảnh báo in trùng và lịch sử in áp dụng cho lần in
thủ công; tự động hoá cũng ghi lần in vào cùng lịch sử.

## 7. Bảng

- Double-click vào bảng, hoặc dùng **Sửa bảng**.
- Thêm/bớt dòng và cột.
- Đặt **Dòng tiêu đề**, độ dày viền và lề trong ô.
- Đặt căn ngang và căn dọc cho dòng tiêu đề/dòng dữ liệu.
- Đặt phông và cỡ chữ của bảng trong **Thuộc tính**.
- Chọn một ô để đặt riêng căn lề, phông hoặc cỡ chữ cho ô đó.
  Dùng `A+` / `A−`, con lăn chuột trên ô cỡ chữ, hoặc gõ giá trị;
  **Tất cả** áp dụng phông của ô đang chọn cho mọi ô.
- **Trường** chèn một cột dữ liệu vào ô đang chọn.

## 8. Dữ liệu mã vạch và kiểm tra

Mở **Cài đặt → Các loại mã vạch** để chọn loại nào hiện trong menu Thuộc tính
của mã vạch. Các loại 1D/2D thông dụng được bật sẵn; chỉ bật thêm khi cần.

| Loại mã | Quy tắc dữ liệu |
|---|---|
| Code 128 | Ký tự ASCII in được, độ dài tuỳ ý. |
| Code 39 / Code 93 | `0-9`, `A-Z`, dấu cách, `- . $ / + %`; chữ hoa, không dùng `*`. |
| EAN-13 | 12 chữ số (tự thêm số kiểm tra) hoặc 13 chữ số có số kiểm tra đúng. |
| EAN-8 | 7 chữ số (tự thêm số kiểm tra) hoặc 8 chữ số có số kiểm tra đúng. |
| UPC-A | 12 chữ số có số kiểm tra đúng. |
| ITF | Chỉ chữ số, số lượng chẵn. |
| ITF-14 / EAN-14 | 13 chữ số (tự thêm số kiểm tra) hoặc 14 chữ số có số kiểm tra đúng. |
| Codabar | Chữ số và `- $ : / . +`, có thể thêm ký tự bắt đầu/kết thúc A–D. |
| QR / Data Matrix / PDF417 / Aztec | Chữ hoặc URL; trong giới hạn dung lượng 2D (khoảng 1,5–2,9 KB tuỳ loại). |

Khi đổi loại mã, Bartender Lite kiểm tra dữ liệu hiện tại. Nếu không hợp lệ với
loại mới, một dữ liệu mẫu hợp lệ được điền tự động và có ghi chú dưới ô
**Nguồn dữ liệu**. Sau đó bạn thay bằng giá trị của mình. Dòng chữ đỏ giải thích quy tắc
khi dữ liệu sai; bảng kiểm tra ở thanh trạng thái cũng báo lỗi mã vạch.

Mã QR có thiết lập **Mức sửa lỗi** trong Thuộc tính:

- **L** — khôi phục khoảng 7% dữ liệu hỏng.
- **M** — khôi phục khoảng 15% (mặc định).
- **Q** — khôi phục khoảng 25%.
- **H** — khôi phục khoảng 30%.

Mức cao hơn bền hơn nhưng làm mã QR dày/lớn hơn. Dùng M cho nhãn thường,
Q/H cho môi trường khắc nghiệt hoặc bản in nhỏ.

Chữ dưới mã vạch/QR có **Cỡ chữ (pt)** riêng (để trống = tự động) và **Số dòng
tối đa** khi bật "Hiện chữ dưới mã".

Lưu ý thực tế:

- Mã vạch 1D cần đủ chiều rộng và vùng trống hai bên; đừng làm đối tượng quá
  hẹp kẻo vạch dính nhau khi in.
- Mã 2D cần vùng gần vuông và vùng trống xung quanh; QR thường dùng cho URL,
  Data Matrix cho nhãn công nghiệp nhỏ.
- Lệnh gốc ZPL/TSPL chỉ hỗ trợ một phần các loại mã; loại không hỗ trợ
  tự động in dạng ảnh raster để ra đúng như xem trước.
- Bartender Lite hiện hỗ trợ Code 128, Code 39, Code 93, EAN-13, EAN-8, UPC-A,
  ITF, ITF-14, Codabar, QR, Data Matrix, PDF417 và Aztec. Các loại riêng của
  từng máy in có thể bổ sung sau mà không đổi định dạng mẫu.

## 9. Xem trước, in và cài đặt máy in

- **Xem trước** vẽ toàn bộ trang/khổ giấy và cho duyệt qua các bản ghi
  bằng **◀ Trước / Sau ▶** hoặc phím mũi tên trái/phải. Khung giữ nguyên chỗ
  trong lúc chuẩn bị bản ghi kế tiếp.
- **In** gửi nhãn tới máy in đã chọn. Dùng **Số bản** và phạm vi in
  (bản ghi hiện tại hoặc tất cả bản ghi) khi cần.
- Nếu cùng nội dung nhãn đã được in trước đó, Bartender Lite cảnh báo in trùng
  và cho chọn **Vẫn in** hoặc huỷ. **Cài đặt → Lịch sử in** liệt kê các lần in
  gần đây và có thể xoá.
- Khi in hàng loạt, **Huỷ phần còn lại** dừng trước nhãn kế tiếp. Nhãn đã gửi
  tới máy in TCP hoặc hàng đợi in thì không thu hồi được.
- Chế độ raster đáng tin cậy nhất cho Unicode/CJK và bố cục phức tạp.
  Lệnh gốc ZPL/TSPL nhanh hơn nhưng phụ thuộc phông và lệnh của máy in.
- **Căn chỉnh** trong cài đặt máy in dịch toàn bộ nhãn: đặt **Lệch X/Y**
  (mm) khi bản in luôn bị lệch. Chọn **Khe**, **Vạch đen** hoặc **Cuộn liên tục**
  cho khớp cảm biến giấy; TSPL cũng dùng khoảng cách khe.

### Máy in mạng (Ethernet / Wi-Fi)

- Dùng cổng TCP thô **9100** nếu máy in hỗ trợ: địa chỉ
  `192.168.1.50:9100` hoặc `hostname:9100`.
- Chọn giao thức đúng với máy in: **ZPL** (Zebra) hoặc **TSPL**
  (TSC/XPrinter/Gprinter/HPRT và nhiều hãng khác).
- Đặt đúng **DPI** và khổ rộng/cao của nhãn trong cấu hình máy in.
- **Thử kết nối** kiểm tra kết nối TCP; cũng cần chắc máy in đã bật cổng thô 9100
  và không bị tường lửa/VLAN chặn.
- Với chữ tiếng Việt, CJK hoặc đồ hoạ phức tạp, nên dùng chế độ **raster**.

### Máy in USB / cục bộ

- **Hàng đợi in Windows**: cài driver máy in và ghi lại đúng tên hàng đợi trong
  *Printers & scanners*. Dùng địa chỉ như `spool:Zebra ZD230`
  (gửi dữ liệu RAW qua hàng đợi Windows). Không cần IP.
- **USB trên Linux**: dùng đường dẫn thiết bị, thường là `/dev/usb/lp0` (hoặc `lp1`).
  Tài khoản phải có quyền ghi; thêm tài khoản vào nhóm `lp` hoặc chỉnh quy tắc
  udev/quyền truy cập.
- **Ghi ra tệp**: `file:/tmp/label.zpl` ghi lệnh in ra đĩa, tiện để thử khi
  không có máy in.
- Chế độ lệnh gốc phụ thuộc phông/lệnh của máy in; chuyển sang raster nếu chữ
  hoặc mã vạch bị thiếu/lỗi.

## 10. Nhập mã máy in

**Nhập** nhận ZPL, EPL và TSPL, dán vào hoặc tải từ tệp.
Bartender Lite tạo đối tượng sửa được cho các lệnh được hỗ trợ và báo cảnh báo cho
lệnh không chuyển được (ví dụ ảnh raster hoặc lệnh riêng của hãng).
Tự nhận dạng thử lần lượt mọi ngôn ngữ được hỗ trợ.

## 11. API tích hợp

Bartender Lite có thể chạy một API HTTP nhỏ trên máy khi app đang mở. API này
**mặc định tắt**. Chỉ bật trong **Cài đặt → API tích hợp** khi ERP, MES,
script hoặc tự động hoá cần gửi lệnh in qua HTTP.

Sau khi bật, lấy địa chỉ và bearer token trong **Dữ liệu → API tích hợp**.

- Địa chỉ mặc định: `http://127.0.0.1:7465` (chỉ nghe trên localhost)
- Token: sao chép từ hộp thoại, hoặc đọc tệp token
  (`~/.config/bartender-lite/api.token` trên Linux, `%APPDATA%\bartender-lite\api.token` trên Windows).
- Mọi lệnh gọi `/api/v1/*` cần `Authorization: Bearer <token>`.
- `GET /healthz` không cần token.

| Phương thức | Endpoint | Mục đích |
|---|---|---|
| GET | `/healthz` | Kiểm tra app còn chạy |
| GET | `/api/v1/printers` | Liệt kê id cấu hình máy in |
| POST | `/api/v1/print` | In một bản ghi hoặc hàng loạt |

In một bản ghi:

```bash
curl -X POST http://127.0.0.1:7465/api/v1/print \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "template": "it-asset-a7",
    "printer": "zebra-zpl-203-raster",
    "data": {"asset_tag": "IT-0001", "hostname": "WS-HN-001"}
  }'
```

In hàng loạt:

```json
{
  "template": "it-asset-a7",
  "printer": "xprinter-tspl-203",
  "rows": [
    {"asset_tag": "IT-0001"},
    {"asset_tag": "IT-0002"}
  ]
}
```

Các trường:

- `template`: id hoặc tên mẫu; để trống dùng mẫu hiện tại.
- `printer`: id lấy từ `/api/v1/printers`; mặc định `zebra-zpl-203`.
- `address`: địa chỉ in riêng (tuỳ chọn), ví dụ `file:/tmp/label.zpl`,
  `spool:Zebra ZD230`, `192.168.1.50:9100`.
- `copies`: 1–99.
- `data`: một bản ghi; `rows`: nhiều bản ghi. Nếu có cả hai, dùng `rows`.
- Khoá trong `data` khớp với chỗ chèn `{{field}}` hoặc tên `binding.field` kiểu cũ.

API chỉ in; không tải lên hay sửa mẫu, và không truy vấn cơ sở dữ liệu. Mẫu phải
đang mở hoặc đã lưu trong không gian làm việc của Bartender Lite. Lần in qua API
thành công được ghi vào **Lịch sử in**. Với chữ CJK/tiếng Việt, dùng cấu hình máy in
**raster**.

## 12. Phím tắt

| Phím tắt | Chức năng |
|---|---|
| `Ctrl+N` | Nhãn mới |
| `Ctrl+O` | Mở |
| `Ctrl+S` | Lưu |
| `Ctrl+Shift+S` | Lưu thành |
| `Ctrl+Z` / `Ctrl+Shift+Z` | Hoàn tác / làm lại |
| `Ctrl+C` / `Ctrl+X` / `Ctrl+V` | Sao chép / cắt / dán |
| `Ctrl+D` | Nhân bản |
| `Ctrl+A` | Chọn tất cả |
| `Ctrl+0` | Vừa nhãn |
| `Ctrl++` / `Ctrl+-` | Phóng to / thu nhỏ |
| `F1` | Trợ giúp này |
| `Esc` | Đóng hộp thoại / bỏ chọn |

## 13. Xử lý sự cố

- Nếu mẫu nhập vào bị trống, xem danh sách cảnh báo: mã nguồn có thể dùng
  lệnh chưa được hỗ trợ.
- Nếu chữ CJK hiện ô vuông, cài phông CJK (ví dụ Noto Sans CJK,
  Microsoft YaHei, Malgun Gothic, Meiryo hoặc Droid Sans Fallback). Bartender Lite
  cũng tự thử các phông này.
- Nếu máy in ra chữ lỗi ở chế độ lệnh gốc, chuyển máy in sang chế độ
  **raster** để in đúng Unicode.
- Nếu nhãn luôn bị lệch, dùng **Cài đặt ứng dụng → Máy in → Căn chỉnh** và chỉnh lệch X/Y
  mỗi lần 0,5 mm. Nếu máy in đẩy thừa nhãn, kiểm tra loại cảm biến giấy và
  khoảng cách khe.
- Nếu app bị tắt đột ngột, chọn **Khôi phục bản nháp** ở lần mở sau.
  Bản nháp nằm ở `~/.config/bartender-lite/draft.json` trên Linux và
  `%APPDATA%\bartender-lite\draft.json` trên Windows.
- Cơ sở dữ liệu không gian làm việc nằm ở `~/.config/bartender-lite/bartender-lite.db`
  trên Linux và `%APPDATA%\bartender-lite\bartender-lite.db` trên Windows.

---

Bartender Lite by ngthhung — Copyright © 2026 ngthhung · ngthhung.dev@gmail.com · 0968 799 365.

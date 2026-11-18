# Questionnaire: Form automation cho hồ sơ đăng ký doanh nghiệp

**Purpose:** chốt D-FA-1..5 trong `docs/discovery/form-automation-20261111-r1.md` trước khi đặc tả feature tự động hóa điền biểu mẫu ĐKDN (sang tên người ĐDN là UC đầu tiên).
**From:** ZCode (discovery) — **To:** PO + 1 legal SME (paralegal/counsel từng làm hồ sơ ĐKDN cho quỹ nước ngoài) — **Cách dùng câu trả lời:** quyết định scope vào PRD kế tiếp; mục nào không trả lời được đánh dấu "không chắc" vẫn có giá trị.

## Bối cảnh (đọc 1 phút)
MatterControl đang giữ được: vòng đời filing, criteria hồ sơ kèm theo, document versions, deadline + notification. Thiếu: dữ liệu doanh nghiệp có cấu trúc, registry biểu mẫu, engine điền file. Portal nhà nước đã có kê khai điện tử — sản phẩm chỉ hỗ trợ **chuẩn bị + soát + tracking**, không tự nộp.

## Câu trả lời: deadline 3 ngày, ~15 phút; "không biết" cũng là câu trả lời.

### 1. Trong 12 tháng qua, firm bạn chuẩn bị bao nhiêu hồ sơ thay đổi người đại diện theo pháp luật? Loại hồ sơ ĐKDN nào lặp lại nhiều nhất?

_Why this matters: quyết định UC đầu tiên (D-FA-1) và ROI thật của feature._

>

### 2. Hôm nay bạn điền biểu mẫu bằng cách nào (từng bước), và bước nào mất thời gian nhất?

_Why this matters: validate giả định A1 — pain nằm ở điền tay hay ở thu thập tài liệu kèm theo._

>

### 3. Ai soát biểu mẫu trước khi nộp, và có lần nào biểu mẫu sai mà lọt qua không?

_Why this matters: D-FA-5 (bắt buộc verifier) và thiết kế bước soát._

>

### 4. Biểu mẫu có bao giờ đổi phiên bản khiến bạn nộp nhầm mẫu cũ chưa?

_Why this matters: chi phí duy trì registry biểu mẫu (A2) — quyết định B có đáng không._

>

### 5. Nếu hệ thống điền sẵn biểu mẫu từ dữ liệu matter, bạn muốn nhận file gì: PDF điền sẵn, DOCX sửa được, hay chỉ trang dữ liệu copy-ready?

_Why this matters: D-FA-4 (mở scope render DOCX — hiện bị loại khỏi scope cũ)._

>

### 6. Dữ liệu doanh nghiệp (tên, MST, địa chỉ, người ĐDN, thành viên, vốn) hiện nằm ở đâu trong quá trình làm deal, và ai là người cập nhật khi nó thay đổi?

_Why this matters: D-FA-3 — có thể pain thật là "không có nguồn dữ liệu đáng tin" hơn là "không có form filler"._

>

### 7. Bạn có chấp nhận dữ liệu doanh nghiệp này nằm trên hệ thống hiện tại (local/local-hosting) không, hay cần hosting riêng?

_Why this matters: nối với packet hosting/DPA đang chờ PO — form data là dữ liệu đăng ký nhạy cảm (PDPD: bản sao CCCD người đại diện)._

>

### 8. Từ 01/07/2025 biểu mẫu ĐKDN đã đổi cả lần 3 (ND 168/2025 + TT 68/2025, và TT 121/2026 phát hành mẫu Mẫu số 12 mới hơn từ 2026) — firm bạn theo dõi thay đổi biểu mẫu bằng cách nào, ai chịu trách nhiệm?

_Why this matters: xác nhận giả định A2 — registry biểu mẫu versioned có phải pain thật không, và ai sẽ giữ nó cập nhật trong hệ._

>

## Anything else?
>

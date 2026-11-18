# Form Automation Discovery — tự động hóa điền biểu mẫu đăng ký (r1)

Owner: actual ZCode (BA/PM/PO lens per PO request 2026-11-11). Status: **UNDERSTANDING_LOCK_PENDING_PO** — không sang approaches/implementation trước khi PO confirm (tiền lệ compliance-improve-20261103).
Phạm vi discovery: **nằm trong vertical đã khóa** (Transactions & Corporate Legal) — không mở lại positioning. Non-goal giữ nguyên: không tự nộp hồ sơ qua API/e-filing, không tự ký, không AI điền dữ liệu pháp lý.

## 1. Problem Framing Canvas (MITRE)

### Look Inward
- **Vấn đề (triệu chứng):** legal phải điền tay cùng một dữ liệu doanh nghiệp (tên, MST, địa chỉ, người đại diện, vốn, thành viên) vào biểu mẫu đăng ký chính thức mỗi lần có thay đổi — mỗi hồ sơ 1–3 biểu mẫu + 2–5 tài liệu kèm theo, lặp lại ở after-closing (thay đổi người ĐDN, thành viên, địa chỉ...).
- **Vì sao chưa giải:** rơi ra ngoài baseline P0 (export P0-14 chỉ là dữ liệu grid; management-ready export P1-13 bị defer; connectors/Office/DOCX bị loại khỏi RLF scope 2026-11-02).
- **Assumptions cần thử thách:** (a) giả định legal firm muốn tự điền thay vì thuê dịch vụ ký gửi; (b) giả định biểu mẫu ổn định (thực tế thay đổi theo nghị định); (c) solution-first: "cần feature điền form" có thể thực ra là "cần một nguồn dữ liệu doanh nghiệp đáng tin" (Entity Master P1-05).

### Look Outward
- **Ai gặp:** Transaction Owner + Contributor (paralegal điền form) tại firm phục vụ quỹ nước ngoài — đúng persona PRODUCT.md. Khi nào: sau closing (sang tên người ĐDN, thay đổi thành viên/địa chỉ), thành lập pháp nhân dự phòng.
- **Hậu quả:** điền sai/miss hạn 10 ngày kể từ ngày thay đổi (Điều 30 Luật Do nghiệp — TO_VERIFY phiên bản luật hiện hành) → phạt hành chính, gap trong hồ sơ giao dịch, rework.
- **Ai có vấn đề tương tự:** mọi firm làm corporate secretarial; các dịch vụ "dịch vụ ký gửi hồ sơ" hiện thay thế.
- **Ai không có:** doanh nghiệp tự lo thủ tục 1 lần/năm (không phải use case này).
- **Bị bỏ ra ngoài cuộc trò chuyện:** verifier/counsel ký duyệt biểu mẫu trước khi nộp — form sai mà không ai soát là rủi ro liability cao nhất.
- **Ai được lợi nếu vấn đề tồn tại:** dịch vụ ký gửi bên ngoài; ai được lợi nếu giải quyết: firm giảm outsource cost, MatterControl có killer demo.

### Reframe
- **Problem statement:** *Legal team phục vụ quỹ nước ngoài phải điền tay dữ liệu doanh nghiệp vào biểu mẫu đăng ký chính thức cho từng thay đổi sau closing, vì dữ liệu nằm rải rác trong matter (documents, parties, term lines) và chưa có đường ra thành biểu mẫu có soát, dẫn đến chậm/sai/miss hạn 10 ngày và phải outsource.*
- **How might we:** *HMW biến dữ liệu matter đã có thành bộ hồ sơ đăng ký điền sẵn (biểu mẫu + checklist tài liệu kèm theo + tracking hạn) với người soát bắt buộc, nhằm giảm thời gian chuẩn bị hồ sơ mà không đổi trách nhiệm pháp lý?*

## 2. Bản đồ quy trình pháp lý (nguồn thực, TO_VERIFY các chi tiết đánh dấu)

Văn bản nền (research 2026-11-11, cần verify bản hợp nhất hiện hành trước khi đặc tả):
- **Nghị định 01/2021/NĐ-CP về đăng ký doanh nghiệp** — biểu mẫu tại các Phụ lục ([thuvienphapluat](https://thuvienphapluat.vn/van-ban/Doanh-nghiep/Nghi-dinh-01-2021-ND-CP-dang-ky-doanh-nghiep-283247.aspx), [luatvietnam](https://luatvietnam.vn/doanh-nghiep/nghi-dinh-01-2021-dang-ky-doanh-nghiep-196926-d1.html)). Có thể đã sửa đổi (ND 122/2021/NĐ-CP) — **TO_VERIFY số phụ lục chính xác** (nguồn search mâu thuẫn II-2 vs II-5 cho thông báo thay đổi người ĐDN: [Sở Tư pháp Hải Phòng](https://sotc.haiphong.gov.vn) nói II-2).
- **Kênh nộp:** Cổng ĐK KD quốc gia [dangkykinhdoanh.gov.vn](https://dangkykinhdoanh.gov.vn) — đã có dịch vụ công "Đăng ký thay đổi giám đốc (người đại diện pháp luật)" với hướng dẫn step-by-step ([PDF 22 trang](https://dangkykinhdoanh.gov.vn/Images/hdsddvc/20022019_015925_PM_Thay giám đốc (người đại diện pháp luật).pdf)); mã thủ tục **2.002010** trên dichvucong.gov.vn; ngoài ra nộp trực tiếp một cửa / bưu chính công ích.

### UC-FA-1 — Thay đổi người đại diện theo pháp luật ("sang tên") — đề nghị UC đầu tiên
Hồ sơ điển hình: (1) Thông báo thay đổi người ĐDN (biểu mẫu ND 01/2021 — TO_VERIFY số); (2) bản sao hợp lệ CCCD/hộ chiếu người đại diện mới; (3) nghị quyết/quyết định HĐTV/HĐQT về việc thay đổi; (4) tùy ngành: chứng chỉ hành nghề. Nộp trong 10 ngày kể từ ngày thay đổi.
### UC-FA-2 — Đăng ký thành lập doanh nghiệp (thành lập pháp nhân dự phòng cho deal)
Biểu mẫu lớn nhất (đề nghị thành lập,章程 điều lệ, danh sách thành viên/đại diện, xác nhận vốn...) — giá trị cao nhưng phức tạp nhất; đề nghị defer sau UC-FA-1.
### UC-FA-3 — Thay đổi nội dung ĐKDN khác (địa chỉ, tên, thành viên, vốn) — cùng cơ chế UC-FA-1, mở rộng sau.

**Quan sát then chốt:** portal nhà nước **đã có kê khai điện tử riêng** → sản phẩm KHÔNG thay thế portal; giá trị nằm ở **chuẩn bị dữ liệu + tài liệu kèm theo + soát + tracking hạn** phía trước portal (kênh nộp vẫn là human-in-loop).

## 3. Job stories (đề xuất, chưa validate với user thật)

| ID | When… I want… so I can… | Nguồn dữ liệu trong MC hiện có |
|---|---|---|
| J-FA-1 | Khi HĐTV/HĐQT thông qua người ĐDN mới, tôi muốn tạo hồ sơ thay đổi người ĐDN từ dữ liệu matter, để không gõ lại tên/MST/địa chỉ | ❌ thiếu Entity/Company profile (P1-05) |
| J-FA-2 | Khi soạn hồ sơ, tôi muốn biểu mẫu chính thức được điền sẵn và **đưa cho counsel soát**, để sai sót không lọt tới cửa nộp | ✅ filing lifecycle + verifiers đã có |
| J-FA-3 | Khi chuẩn bị nộp, tôi muốn checklist tài liệu kèm theo (CCCD, nghị quyết) tự kiểm tra như proof criteria, để không nộp thiếu | ✅ criteria purpose=PACKAGE + Preflight đã có |
| J-FA-4 | Khi gần hết hạn 10 ngày, tôi muốn thấy hồ sơ ĐKDN sắp trễ trong Control Room/notifications, để xử lý trước khi bị phạt | ✅ agenda/notifications (mới) đã có |
| J-FA-5 | Khi portal yêu cầu kê khai lại, tôi muốn copy-ready từng trường dữ liệu, để kê khai nhanh không sai lệch | 🟡 cần form-data record |
| J-FA-6 | Khi nghị định đổi biểu mẫu, tôi muốn biểu mẫu trong hệ theo đúng phiên bản văn bản, để không nộp mẫu cũ | ❌ thiếu template registry versioned |

## 4. Domain mapping (domain-modeling lens — đối chiếu GLOSSARY/domain-glossary)

| Cần cho feature | Hiện trạng | Tier |
|---|---|---|
| Filing lifecycle + submissions + observations | ✅ P0-16 đầy đủ | có sẵn |
| Proof criteria (hồ sơ kèm theo) + Preflight | ✅ purpose=PACKAGE | có sẵn |
| Document versions (nghị quyết, CCCD scan) + verify | ✅ P0-15 | có sẵn |
| Deadline tracking + notification | ✅ agenda + notifications (task này) | có sẵn |
| **Company/Entity master data** (tên, MST, địa chỉ, người ĐDN, thành viên, vốn) | ❌ chỉ Entity label P0; Entity Master là P1-05 | thiếu — quyết định lớn nhất |
| **Form template registry** (biểu mẫu chính thức versioned theo văn bản pháp luật) | ❌ | thiếu mới |
| **Render/merge engine** (điền PDF/DOCX) | ❌ — DOCX/Office bị loại khỏi RLF scope | thiếu — cần PO mở scope |

**Tension với baseline:** feature này giao thoa P1-05 (Entity Master) + P1-13 (Management-Ready Export) + mở scope render — PO cần quyết: (a) coi là 1 capability mới "Form Automation" nhập backlog P1; (b) không cắt/đổi P0 đã duyệt.

## 5. Assumptions top (identify-assumptions lens, 8 risk categories — đầy đủ trong doc file)

| # | Assumption | Risk | ICE (I×C×E) | Test rẻ nhất |
|---|---|---|---|---|
| A1 | Firm sẽ dùng form-data-pack thay vì outsource ký gửi | Value | 8×7×7=392 | M1–M5 usability mở rộng + hỏi 3 firm |
| A2 | Biểu mẫu đủ ổn định để merge tự động, cập nhật theo nghị định là chi phí chấp nhận được | Viability | 8×5×5=200 | đếm số lần đổi biểu mẫu 3 năm (verify ND 122/2021) |
| A3 | Legal chấp nhận human-in-loop (counsel soát trước nộp) — không mong auto-nộp | Ethics/Value | 9×8×8=576 | interview |
| A4 | Có thể giữ dữ liệu DN chính xác (nguồn duy nhất) trong matter | Feasibility | 7×6×6=252 | prototype Company Profile gắn 1 matter Atlas |
| A5 | Merge DOCX/PDF std-lib/dependency được PO chấp nhận (scope RLF đã loại DOCX) | Viability/Team | 8×6×5=240 | quyết định PO |

## 6. Candidate directions (KHÔNG lock — default nếu PO im lặng ×2 theo tiền lệ)
- **A — Filing Data Pack (mỏng nhất):** một trang dữ liệu copy-ready + checklist hồ sơ + deadline tracking, không render file. Thuần P0 + ít code mới.
- **B — Template Merge (đề nghị mặc định):** registry biểu mẫu chính thức versioned → điền từ Form-Data Record gắn filing → output là **document version** (PDF/DOCX điền sẵn) → counsel soát (verifier) → submission record vào filing lifecycle hiện có. Không tự nộp portal.
- **C — Portal Assist (mở):** B + copy-ready field sheet cho kênh portal; vẫn human nộp.
- **Loại khỏi không gian:** auto-nộp qua API portal (non-goal + portal không có API công khai), AI tự điền/suy đoán dữ liệu (non-goal "automated legal advice").

## 7. Open decisions (D-FA)
- **D-FA-1** UC nào trước → rec: UC-FA-1 (sang tên người ĐDN).
- **D-FA-2** Direction A/B/C → rec: B.
- **D-FA-3** Nguồn dữ liệu DN: xây "Company Profile" gắn matter/organization vs đợi Entity Master P1-05 → rec: Form-Data Record gắn filing trước, defer Entity Master.
- **D-FA-4** Mở scope render (PDF/DOCX) — vi phạm quyết định RLF-out-of-scope cũ → rec: PO mở có điều kiện, merge deterministic không AI.
- **D-FA-5** Liability: bắt buộc verifier trước khi đánh dấu "sẵn nộp" → rec: bắt buộc, dùng mechanism verifier sẵn có.

## 8. Next steps nếu PO GO
1. 2–3 cuộc interview (discovery-interview-prep) với paralegal/counsel thật — validate A1/A3 (Mom Test, hỏi quá khứ).
2. Verify pháp lý chi tiết: số phụ lục biểu mẫu + bản hợp nhất ND + Luật Doanh nghiệp hiện hành (vn-law-check/BA).
3. Shape (impeccable shape / create-prd) sau khi D-FA-1..5 chốt.

## 9. Rà soát PM/PO r2 (2026-11-11) — sửa lỗi pháp lý của r1 + góc AI-assistant

### 9.1 Chuỗi văn bản đúng hiện hành (r1 đã cũ/nhiều chỗ sai)
| r1 viết | r2 xác minh (nguồn research 2026-11-11) |
|---|---|
| ND 01/2021/NĐ-CP là nền biểu mẫu | **Nghị định [168/2025/NĐ-CP](https://thuvienphapluat.vn/van-ban/Doanh-nghiep/Nghi-dinh-168-2025-ND-CP-dang-ky-doanh-nghiep-623074.aspx) về đăng ký doanh nghiệp, hiệu lực 01/07/2025, THAY THẾ ND 01/2021** ([toàn văn chinhphu](https://xaydungchinhsach.chinhphu.vn/toan-van-nghi-dinh-168-2025-nd-cp-ve-dang-ky-doanh-nghiep-119250702175708554.htm)); đã sửa bởi ND 296/2026/NĐ-CP (hiệu lực 23/07/2026) |
| Biểu mẫu "Phụ lục II" ND 01/2021 (II-2 vs II-5 mâu thuẫn) | Biểu mẫu do **Thông tư 68/2025/TT-BTC** ban hành (thay TT 01/2021/TT-BKHĐT), [phụ lục DOCX tải từ dangkykinhdoanh.gov.vn](https://dangkykinhdoanh.gov.vn/Images/editor/files/01_7_2025_%20Ph%E1%BB%A5%20l%E1%BB%A5c%20Th%C3%B4ng%20t%C6%B0%2068%202025%20TT%20BTC.docx); **từ 2026 có [TT 121/2026/TT-BTC] ban hành mẫu mới (Mẫu số 12)** — biểu mẫu đổi 2021→2025→2026, xác nhận rủi ro A2 |
| "Thông báo thay đổi người ĐDN" | Theo TT 68/2025: thay đổi người ĐDN = thủ tục **đăng ký thay đổi nội dung**, hồ sơ dùng **Giấy đề nghị đăng ký thay đổi nội dung đăng ký doanh nghiệp** (mẫu trong phụ lục TT 68/2025; số mẫu chính xác TO_VERIFY) |
| Hạn 10 ngày "Điều 30 Luật DN" (TO_VERIFY) | Giữ nguyên 10 ngày theo **Luật sửa đổi Luật Doanh nghiệp [76/2025/QH15](https://thuvienphapluat.vn/van-ban/Doanh-nghiep/Luat-Doanh-nghiep-sua-doi-2025-so-76-2025-QH15-659899.aspx), hiệu lực 01/07/2025** (không phải 01/01/2026); LDN 2025 mở rộng nghĩa vụ thông báo thay đổi **chủ sở hữu hưởng lợi** |

### 9.2 Góc AI-assistant (PO yêu cầu kiểm tra) — LÝ DO MẠNH NHẤT để giữ "merge không AI"
- **Luật Trí tuệ nhân tạo [134/2025/QH15]** (ban hành 10/12/2025, **hiệu lực 01/03/2026 — đã áp dụng**): nghĩa vụ minh bạch khi dùng AI/chatbot — thông báo cho người dùng, gắn nhãn nội dung AI (Điều 11). Nếu feature có AI-assist (đọc tài liệu điền form), bắt buộc disclosure + labeling.
- Luật Phổ biến, giáo dục pháp luật 2026 + Luật sửa đổi 5 luật tư pháp (8/2025, gồm Luật Tư vấn pháp luật): hoạt động cung cấp thông tin/tư vấn pháp luật tiếp tục bị điều chỉnh theo chủ thể có đủ điều kiện — củng cố non-goal "AI không tự điền/tư vấn".
- Bộ Tư pháp đã chạy chatbot pháp luật chính thức (ai.phapluat.gov.vn, 10/2025) — AI hỗ trợ pháp luật là xu hướng nhà nước, nhưng ranh giới thông tin vs tư vấn vẫn là điều kiện.
- **Kết luận thiết kế:** Form Automation = **deterministic template merge + human verifier**, AI (nếu có sau này) chỉ ở parsing/normalization và phải tuân Điều 11 Luật AI. Số hiệu 72/2025/QH15 tôi đoán trong r1 là SAI (đó là Luật TCCLĐP).

### 9.3 Dữ liệu cá nhân
Dữ liệu người ĐDN + bản sao CCCD trên biểu mẫu = dữ liệu cá nhân (nhạy cảm với giấy tờ tùy thân) → **Nghị định 13/2023/NĐ-CP (PDPD)** áp dụng cho việc lưu/hiển thị trong hệ; nếu có Luật BV DLiC mới hiệu lực — TO_VERIFY. Nối trực tiếp vào packet hosting/DPA đang WAITING_PO_DECISION.

### 9.4 Điều chỉnh decisions
- **D-FA-6 (mới):** Form-Data Record có field **chủ sở hữu hưởng lợi** (theo LDN 76/2025) ngay v1 không? → rec: có (field set tối thiểu) — nối lộ trình P2-01.
- **D-FA-7 (mới):** Template registry track chuỗi TT 68/2025 → TT 121/2026 → ... — ai chịu trách nhiệm cập nhật khi văn bản mới ra? → rec: feature trách nhiệm OWNER workspace + cảnh báo "văn bản mới hơn biểu mẫu đang dùng".
- Tally r1→r2: nền pháp lý sửa 4 chỗ; thêm 2 decisions mới; direction B **giữ nguyên nhưng điều kiện chặt hơn** (registry versioned là bắt buộc — biểu mẫu đã đổi 3 lần trong 5 năm).

## 10. PO DECISION (2026-11-11): GO — "tôi muốn đưa vào matter control. lên plan và implement"
Defaults D-FA-1..7 được áp dụng theo khuyến nghị: UC-FA-1 (sang tên người ĐDN) trước · Direction B Template Merge · Form-Data Record defer Entity Master · render deterministic không-AI · verifier bắt buộc · BO field tối thiểu · registry versioned (chỉ cảnh báo khi render dùng template cũ hơn latest; trách nhiệm cập nhật = OWNER workspace). Implementation: task `MC-ZCODE-FORM-AUTOMATION-20261111`. Template bytes do OWNER upload từ nguồn chính thức (hệ không fabricate biểu mẫu nhà nước); số mẫu chính xác trong TT 68/2025 vẫn TO_VERIFY khi firm chuẩn bị hồ sơ thật.

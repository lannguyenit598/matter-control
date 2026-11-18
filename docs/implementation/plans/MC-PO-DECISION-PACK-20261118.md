# PO DECISION PACK — gộp các quyết định đang treo (2026-11-18)

Status: **PROPOSED — mỗi mục cần 1 chữ ký PO**. Packet này không quyết định gì; mỗi mục có
background + options + recommendation + ô decision trống. Ghi quyết định vào register
(workboard-findings.md) với decision ID mới trước khi thực thi.

Nguồn: whole-product review 2026-11-15 (Move #3 của kế hoạch fix 5 moves), các packet gốc được
trích dẫn từng mục.

---

## 1. Hosting & DPA cho dữ liệu matter — vẫn WAITING_PO_DECISION

Packet đầy đủ: [`MC-PO-DECISION-HOSTING-DPA-20261110.md`](MC-PO-DECISION-HOSTING-DPA-20261110.md)
(sửa 2, phần PO-owned). Tóm tắt ba câu hỏi PO phải trả:

- **Q1 — ranh giới dữ liệu**: (A) all-in CF/Supabase offshore; (B) metadata trên stack, bytes
  tài liệu do firm kiểm soát (ObjectStore đã tách adapter fs|R2 — khả thi về code); (C) pilot
  synthetic/redact only, không ký DPA, không nhận dữ liệu thật.
- **Q2 — DPA**: (A) DPA provider + NĐ 13/2023 + NĐ 53/2022; (B) DPA nội bộ firm–khách; (C) chưa cần.
- **Q3 — chi phí**: $0 Free Tier (residency không đảm bảo) vs Workers Paid $5/mo vs VPS VN (chi phí thật).

Recommendation của packet gốc (không ràng buộc): **C trước → B sau**; A chỉ khi PO chấp nhận
rủi ro residency. Vẫn khuyến nghị giữ nguyên — không có bằng chứng mới làm thay đổi trade-off.

**Decision 1:** `Q1 = ___ · Q2 = ___ · Q3 = ___ · Decision ID: D-___ · PO ký/ngày: ______`

---

## 2. Terminology vi — tái phê duyệt sau khi `terminology-final.md` bị mất

Background: file `terminology-final.md` (D-3, chốt 2026-11-01 trong CO-15) đã **mất trong docs
cleanup 2026-11-05** (`28a205ee`). Các nhãn đã ship theo D-3 không bị hỏi lại; nhưng các nhãn
**mới** của 2 tính năng sau đó đang là **PROPOSED** chờ PO tái phê duyệt:

| Nhãn mới (PROPOSED) | Tính năng | Đã ship ở |
|---|---|---|
| Thông báo (Notifications) | notification bell | `20e72306` |
| Quá hạn / Bị chặn / Sắp đến hạn / Chờ bạn xác minh (Overdue / Blocked / Due soon / Pending review) | 4 notification kinds | như trên |
| Thư đến / Thư đi (Inbound / Outbound) · Ghi nhận email (.eml) | mail capture | như trên |
| Dữ liệu biểu mẫu đăng ký doanh nghiệp (Registration form data ĐKDN) | form automation | dirty tree, chưa commit |
| Điền biểu mẫu chính thức (Fill an official form) | form render | như trên |
| Bảng điều khoản (Term sheet) | term-sheet tab | `fc367ce1` — **KHÔNG có trong D-3**, đã flag cho OpenDesign từ fixwave 2026-11-07, giữ nguyên làm proposed |

*(Cập nhật 2026-11-18 sau proxy review: các nhãn form automation đã vào tree qua commit
`2aa1aafa` — bảng trên mô tả nơi nhãn sống, không còn là dirty state.)*

Nguồn: [MC-ZCODE-NOTIF-MAILPITCH-20261110.md §governance](../tasks/MC-ZCODE-NOTIF-MAILPITCH-20261110.md),
[MC-ZCODE-FORM-AUTOMATION-20261111.md](../tasks/MC-ZCODE-FORM-AUTOMATION-20261111.md), workboard §W2-D-3 labels.

Options:
- (A) Ratify toàn bộ danh sách trên làm `terminology-final.md` v2 (khôi phục file + decision ID mới).
- (B) Ratify có sửa — PO đánh dấu từng nhãn cần đổi; ZCode thực hiện rename + probe như đợt W2-D-3.
- (C) Giữ PROPOSED thêm một vòng (không khuyến nghị: mỗi vòng mới lại cộng dồn nhãn chưa chốt).

**Recommendation:** (A) — khôi phục file từ danh sách này + nhãn D-3 đã chốt trước đó; một decision duy
nhất, đóng nợ governance tích tụ từ 2026-11-05.

**Decision 2:** `A / B / C = ___ · nếu B, ghi sửa từng nhãn: ______ · Decision ID: D-___ · PO ký/ngày: ______`

---

## 3. Push origin + real-bucket B3 (backup) — blocked-on-PO từ 2026-11-07

Background (workboard §24 / §unblocked-dispatches): develop hiện **ahead 3** so với
`origin/codex/unified-project-flow` (chuỗi `50f4a6b0`→`554bd4a7` đã nằm trên remote; 3 commit mới
`cbbe7744`/`2aa1aafa`/`fdb26ecd` của đợt fix 5-moves chưa push); real-bucket B3 (backup theo lịch
`ops/backup/scheduled-dump.sh` lên bucket thật) cần PO cấp bucket/token. Cả hai đều là điều kiện
cần cho bất kỳ pilot thật nào (mất máy local = mất các commit chưa push).

Options:
- **Push**: (A) push `develop` lên `origin/codex/unified-project-flow` ngay sau khi proxy review
  đợt này PASS; (B) push sau khi OpenCode verify Z-F/AC-GW trả về; (C) giữ local thêm một vòng.
  Recommendation: **(A)** — gitleaks đã adopt (1187→17), gates xanh, mất dữ liệu local là rủi ro
  lớn hơn rủi ro review của một push private.
- **B3 real-bucket**: (A) cấp bucket R2 (hoặc bất kỳ S3-compatible) + token cho `scheduled-dump.sh`
  chạy ngay trên local; (B) để sau hosting/DPA decision (B3 phụ thuộc đích storage của quyết định 1);
  (C) giữ dump cục bộ. Recommendation: **(B)** — tránh cấu hình bucket hai lần; nhưng nếu PO chọn
  C (synthetic pilot) thì (A) đủ để có backup pilot.
- **Org tenancy** (đính kèm cùng cụm): vẫn mở từ audit 2026-10-30 — không khuyến nghị quyết trong
  packet này; chỉ ghi nhắc là chặn multi-org thật.

**Decision 3:** `push = A/B/C ___ · B3 = A/B/C ___ · Decision ID: D-___ · PO ký/ngày: ______`

---

## 4. Quyết định nhỏ phát sinh từ review 2026-11-15 (không chặn, ghi cùng lúc cho đủ)

| # | Quyết định | Recommendation |
|---|---|---|
| 4a | NSM metrics endpoint `GET /workspaces/:id/metrics` (đã implement, API-only) — giữ public cho mọi member hay thu hẹp OWNER? | giữ member-read (counters không chứa nội dung legal); UI chỉ khi pilot feedback |
| 4b | F-PRE-01 (non-Latin-1 filename crash risk, pre-existing ở route upload version cũ) — fix ngay hay gộp đợt sau? | fix trong đợt verification tiếp theo, không chặn đợt này |
| 4c | 5 file `.agents/skills/next-*` modified + term-sheet dirty changes của writer khác — giữ nguyên chờ workstream của họ? | giữ nguyên (đã loại khỏi các commit của đợt này) |

**Decision 4:** `4a = ___ · 4b = ___ · 4c = ___ · PO ký/ngày: ______`

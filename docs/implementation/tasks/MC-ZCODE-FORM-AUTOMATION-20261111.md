# MC-ZCODE-FORM-AUTOMATION-20261111

Owner: **actual ZCode** (PO GO trực tiếp 2026-11-11 "tôi muốn đưa vào matter control. lên plan và implement"; FE panels do 1 subagent ZCode thực hiện dưới brief contract chặt). Base HEAD `d04491fa` develop. Priority P1 (capability mới do PO thêm — không cắt/đổi P0). Status: AUTHOR_COMPLETE_PENDING_INDEPENDENT_REVIEW.
Nguồn requirement: `docs/discovery/form-automation-20261111-r1.md` (r1 + §9 r2 pháp lý + §10 PO GO, defaults D-FA-1..7 áp dụng) + questionnaire `form-automation-questionnaire-20261111.md` (7→8 câu, chờ PO + SME trả lời).

## Scope (direction B — Template Merge, vertical slice UC-FA-1)

- **Form-Data Record** (0020 `form_data_records`): 1 record/(matter, form_code `CHANGE_LEGAL_REP`), JSON fields đóng enum **14 codes** (tên/MST/trụ sở/NQ/effective/NĐDN cũ-mới/CCCD nơi-ngày cấp/địa chỉ/BO — LDN 76/2025 chủ sở hữu hưởng lợi), CAS revision, partial save được; `GET/POST/PATCH` (PATCH theo formCode + If-Match CAS).
- **Form Template Registry** (0020 `form_templates`): workspace-scoped kiểu playbook; OWNER upload **file DOCX chính thức** (≤2MiB, raw-body + X-Filename + query formCode/title/instrument, receipted ScopeWorkspace) — hệ KHÔNG fabricate biểu mẫu nhà nước; quét token `{{CODE}}` → required_fields; mọi token phải thuộc enum; immutable rows, latest per family; GET list + download content.
- **Render**: `POST /matters/:id/form-renders` receipted — merge deterministic std-lib (archive/zip + XML escape, KHÔNG AI — Luật AI 134/2025 Điều 11 né phạm vi by construction); thiếu field/token lạ/token bị split → rejected liệt kê, không bao giờ half-fill; output = Document + immutable version (`message` media docx) + event `form.rendered`; superseded = newer template row cùng family (warning, không chặn); replay trả lại đúng document/version.
- **B1**: `form_templates` = read/append (row viết 1 lần), `form_data_records` = standard; Go map + ops SQL đồng bộ.
- **FE**: workspace OWNER panel "Form templates (ĐKDN)" (upload/list/download, badge latest/superseded) + matter Documents card "Registration form data (ĐKDN)" (14 field 4 nhóm, save CAS, render + superseded banner + missing-fields với nhãn vi) + 2 BFF routes (upload raw-forward, content proxy).

## Out of scope (có chủ đích)
UC-FA-2 thành lập DN · UC-FA-3 các thay đổi khác · Entity Master P1-05 (defer D-FA-3) · XLSX copy-ready sheet · tự nộp portal (non-goal) · AI parsing/điền (non-goal + Luật AI) · Playwright e2e mới · stories.

## Gates đã chạy (kết quả thật)
- Backend `make check` + PG fixture 5433: sqlc-check/gofmt/tidy/lint/**race/PG suite PASS exit 0** — migration 0020 apply sạch trên fresh schema; B1 sync-guard + class-probe PASS với form_templates (read/append) + form_data_records (standard).
- Unit mới: docx fill (escape/determinism/missing/unfillable/split-token) + scan tokens + domain Validate/Missing — PASS.
- FE (agent): vitest **13/13**, tsc sạch; full `pnpm check` + build → xem bản ghi gates.
- Lint fixes trong vòng: gosec G101 (đổi tên const tránh "token"), G104 ×2 (Close), ineffassign.

## Phát hiện của FE agent (đã xử lý / ghi nhận)
1. ✅ FIXED: backend `FormFieldCodes` thiếu `NOI_CAP_CCCD_MOI` (13/14) — FE agent bắt được qua contract; đã thêm đủ 14.
2. ⚠️ Pre-existing (không phải của task này): route upload version tài liệu hiện có thể crash với filename tiếng Việt (Node fetch header non-Latin-1) — BFF mới percent-encode; route cũ cần fix riêng → đề nghị intake.
3. Missing-fields wire shape: FE chấp nhận cả message-text lẫn fieldErrors; cần khớp khi reviewer chạy thật.

## NOT_RUN / remaining risk
- Browser E2E với IdP thật cho flow render (walkthrough stack) — NOT_RUN lần này; receipts cần reviewer re-run.
- Interview SME/paralegal + trả lời questionnaire — pending PO/SME.
- Số mẫu chính xác trong TT 68/2025 + TT 121/2026 (Mẫu số 12) — TO_VERIFY khi firm chuẩn bị hồ sơ thật; template bytes là nguồn chính thức do OWNER upload nên hệ không phụ thuộc con số này để chạy.
- PDPD (ND 13/2023): dữ liệu CCCD nằm trong form_data_records — chưa có assessment PDPD; nối hosting/DPA packet.

## Reviewer note
Non-author: re-run `make check` (PG 5433 fixture `mc-notifmail-pg` còn giữ) + `pnpm check` + build; đi bộ 1 flow: upload template → nhập form-data → render → soát document version (sha256). Commit theo playbook sau khi gates độc lập xác nhận.

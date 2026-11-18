# Form Automation — independent review (MC-ZCODE-FORM-AUTOMATION-REVIEW-20261112)

Reviewer: **actual ZCode, fresh session, non-author**. Task: `MC-ZCODE-FORM-AUTOMATION-20261111` (AUTHOR_COMPLETE_PENDING_INDEPENDENT_REVIEW). Base: `develop` @ `d04491fa`, dirty-tree delta của task review theo inventory §1 prompt (khớp 1:1). Requirements: `docs/discovery/form-automation-20261111-r1.md` §9 r2 + §10 PO GO (defaults D-FA-1..7). Prompt: `docs/implementation/handoffs/MC-ZCODE-FORM-AUTOMATION-REVIEW-20261112-PROMPT.md`.

## Verdict

**CHANGES_REQUIRED** — 2 × P1 (F-BE-01 PATCH luôn 412 vì etag double-hash; F-FE-01 create luôn báo outcome-unknown dù receipt commit). Cả hai chứng minh **runtime** trên walkthrough stack thật (ZITADEL :8080, mcapi build từ tree, next dev :3000, login mc-alice qua IdP thật). Full evidence: `docs/testing/mc-zcode-form-automation-review-20261112-r1/return.md` (+ 11 screenshots, 3 results JSON, 4 gate logs).

Trạng thái đề xuất: **REWORK_REQUIRED**, route về author session. Sau khi 2 P1 fixed: re-run 3 gates + 1 lần đi bộ lại save→render là đủ để nâng PASS_WITH_LIMITATIONS (P2 test-coverage có thể theo dõi riêng).

## Gates re-run (exit thật, không tin author)

| Gate | Exit | Chi tiết |
|---|---|---|
| `make check` (PG fixture 5433) | 0 | sqlc-check/gofmt/tidy/lint 0 issues/race/PG suite; migration 0020 apply sạch; B1 sync-guard + class-probe PASS |
| `pnpm check` | 0 | vitest 980 passed/12 skipped (129 files) |
| `pnpm build` | 0 | Partial Prerender, CSS verified |

## Findings

### 🔴 F-BE-01 (P1): PATCH `/matters/:id/form-data` trả 412 với mọi caller — etag double-hash
- **File:** `form_handlers.go:181-189` + `server.go:363-381,408-415`.
- GET expose header `ETag` = `etagOf(marshal(formDataDTO))` và body `etag` = `formDataETag(r)` (hai giá trị khác nhau); `patchFormData` lại so If-Match với `etagOf(formDataETag(current))` — **hash kép không client nào possess được** → `return -1` → 412 vĩnh viễn.
- **Runtime:** PATCH với If-Match vừa đọc → "Out of date" ×2/2 (`shots/12-patch-saved.png`), DB `revision` vẫn 1. Panel stale-UX render đúng thiết kế; bug ở server contract.
- **Fix đề nghị:** (a) house-style: `current()` = `json.Marshal(formDataDTO(current))`, FE gửi ETag header (như workspaceCAS/matterCAS); hoặc (b) so trực tiếp `formDataETag(current) == ifMatch` và FE giữ body etag. Chọn một, nhất quán hai đầu.

### 🔴 F-FE-01 (P1): first-save create luôn hiện "Outcome not confirmed" dù receipt commit
- **File:** `features/form-data/schemas.ts:64-67` vs `evidence_handlers.go:92-96`.
- `formDataCreatedSchema` đòi `revision`; createdBody thật = `{id, kind, seq}` → zod fail → `lost()` → outcome-unknown; retrySameKey replay body như vậy → fail lặp. House reference: `proof/schemas.ts:187` `{id, kind, seq}`.
- **Runtime:** alert "Outcome not confirmed" (`shots/04-first-save-outcome.png`) + DB có record rev 1 commit tại 00:00:13 và 00:07:00 UTC (2 run).
- **Fix đề nghị:** schema `{ id: idSchema }`; revision qua re-read.

### 🟡 F-BE-02 (P2): zero backend test cho form service/handlers
- Chỉ test pure functions (`docx_fill_test.go`, `forms_test.go`); receipt/replay/authz/CAS/handler wire 0 coverage; PG suite chỉ phủ migration + B1. Đây là lỗ để cả 2 P1 lọt qua gates xanh. FE vitest mock repository nên không bắt contract mismatch.

### 🟢 P3
- **F-BE-03** `form_service.go:347` — `existing` đặt tên cho error; error transient bị coi là not-found rồi insert (UNIQUE cứu data, ra 500). Dùng `errors.Is(err, port.ErrNotFound)`.
- **F-BE-04** `form_service.go:183` — replay set `Latest=true` vô điều kiện; cờ có thể stale khi replay muộn (advisory only).
- **F-BE-05** `form_handlers.go:98` — `Content-Disposition` dùng `%q`; house dùng `mime.FormatMediaType` (evidence_handlers.go:225) cho RFC 8187 non-ASCII. Thống nhất idiom.
- **F-FE-02** `documents/page.tsx` — FormDataPanel không gate `canEdit` (các card khác có); CONTRIBUTOR chỉ gặp 403 khi save. Authz backend đúng.
- **F-PRE-01** (pre-existing, không thuộc task) — route upload version cũ `versions/route.ts:60` vẫn gửi filename decode vào header upstream (non-Latin-1 crash risk). Xác nhận còn tồn tại; đề nghị intake riêng.

## Checklist đối chiếu prompt (kết quả từng mục)

| Mục | Kết quả |
|---|---|
| Không fabricate biểu mẫu | ✅ registry chỉ lưu bytes OWNER upload; không seed/generator; render chỉ thay token |
| Merge deterministic, không AI (Luật AI 134/2025 Đ11 né by construction) | ✅ regex token, `xml.EscapeText`, guard missing/unknown/split-leftover; test escape+determinism; **runtime determinism: 2 render khác thời điểm → cùng sha256 `2a5790db…`** |
| Receipt semantics (mirror playbook §2.1) | ✅ đối chiếu `playbook_service.go:101-193`: replay-first/kind/scope/hash/keyAge/StoreReceipt/RecordSecurityAudit đủ; render replay reload doc+version qua LoadGraph; bound hash gồm content sha256 (template: bytes hex; render: output sha). **Bỏ workspace-header CAS: chấp nhận được** — insert row không đụng header, không có read-modify-write để mất update |
| Authz | ✅ template create = DecideWorkspaceAdmin; list/content = DecideWorkspaceRead (non-member 404); render = matter execute + workspace read ĐÚNG `env.header.WorkspaceID`; template query `WHERE id AND workspace_id` → không thể render template workspace khác. PATCH CAS: handler đọc current trước chỉ để resolve If-Match; CAS authoritative trong tx (`SaveFormDataRecord WHERE revision=expected`, rows=0→412) — TOCTOU ổn… **nhưng chính nhánh etag này gãy (F-BE-01)** |
| B1 | ✅ form_templates read/append, form_data_records standard; Go map ↔ generator ↔ ops SQL ↔ class-probe + sync-guard, tất cả xanh trong make check |
| Routes/skippers | ✅ POST formTemplates trong cả 2 skipper; GET content trong transferRequest GET; JSON endpoints chịu bodyLimit mặc định |
| PDPD note | ✅ ở lớp log/event: events chỉ formCode/revision/template-hash; audit chỉ workspace+operation. **Assessment PDPD chính thức vẫn pending PO** (nối hosting/DPA packet) |
| 14 field codes | ✅ đủ, có `NOI_CAP_CCCD_MOI` + `CHU_SO_HUU_HUONG_LOI`; ValidateFormFields trim/control-char/500-rune; DB CHECK + UNIQUE |
| FE contract khớp handler | ⚠️ PATCH route/If-Match/superseded/replayed đúng shape; **nhưng 2 đầu etag không khớp (F-BE-01) và create schema sai (F-FE-01)** |
| R-FEAT-2 | ✅ sạch (FormTemplateOption structural typing, 0 cross-import) |
| vi/EN 14 nhãn | ✅ |
| CAS flow create→patch | ❌ runtime: create commit-nhưng-báo-lỗi (F-FE-01); patch luôn 412 (F-BE-01) |
| Render blocked khi dirty | ✅ |
| missing-fields hiển thị nhãn | ✅ runtime proven |
| superseded banner warning | ✅ code (variant info); runtime chỉ chạy row latest — banner cũ hơn NOT_RUN |
| Upload BFF percent-encode | ✅ code; runtime với filename non-Latin-1 thật NOT_RUN (fixture ASCII) |

## E2E đã chạy (NOT_RUN lớn nhất của author — đã bù)

Stack `ops/local/walkthrough/browser/up.sh` exit 0 → login IdP thật → upload template synthetic 3-token (panel thật, BFF multipart, 201 + DB row, badge Current/Superseded đúng) → save form-data (2 P1 bắt được đúng lúc chạy thật) → render negative (labeled missing) → render positive (document + immutable version + sha256 + download 200, XML đủ giá trị escape, 0 leftover token) → `down.sh` exit 0, **orphan check CLEAN**; fixture `mc-notifmail-pg` stopped (volume giữ).

Ghi minh bạch: bước render positive cần CCCD có sẵn trong record — vì PATCH bị F-BE-01 chặn, giá trị được set trực tiếp vào DB fixture synthetic (1 UPDATE, bypass có chủ đích, không phải đường UI).

## Không verify / remaining

- Số mẫu TT 68/2025 + TT 121/2026 — TO_VERIFY (theo doc; hệ không phụ thuộc).
- PDPD assessment — pending PO.
- SME interviews/questionnaire — pending PO/SME.
- Runtime: replay paths, superseded banner, non-Latin-1 filename qua wire — NOT_RUN (review tĩnh đạt).

## Ranh giới đã tuân thủ

Review-only: không commit/merge/deploy/push; không sửa code task (findings only); dirty work writer khác nguyên vẹn; synthetic data only; không in secret (password đọc runtime từ `ops/p0-local/secrets/test-users.json`); loopback-only; teardown sạch.

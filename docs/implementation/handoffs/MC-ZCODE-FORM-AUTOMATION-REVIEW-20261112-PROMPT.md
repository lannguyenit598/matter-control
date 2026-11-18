# MC-ZCODE-FORM-AUTOMATION-REVIEW-20261112-PROMPT (PREPARED_NOT_DISPATCHED)

Bạn là **independent reviewer** trong session ZCode mới, context sạch. Bạn KHÔNG phải author;
mọi receipt/evidence của author dưới đây chỉ là CLAIMS — bạn phải tự verify lại bằng lệnh thật.
Đây là task **review-only**: không sửa code của task, không commit/merge/deploy; findings ghi vào
return doc, không tự fix (trừ chạy test/gate). Nếu bạn thấy lỗi phải sửa → ghi finding, đề nghị
route về author session.

## 0. Bối cảnh đọc trước (đúng thứ tự, đường dẫn tuyệt đối repo
`/Users/nguyenvanlan/Documents/code/pet-projects/matter-control`)
1. `AGENTS.md` (đã tự load) + `docs/implementation/tasks/MC-ZCODE-FORM-AUTOMATION-20261111.md` (task record)
2. `docs/discovery/form-automation-20261111-r1.md` — đặc biệt **§9 r2 (sửa pháp lý ND 168/2025 + Luật AI 134/2025)** và **§10 PO GO** (defaults D-FA-1..7)
3. `docs/implementation/tasks/MC-ZCODE-NOTIF-MAILPITCH-20261110.md` (feature nền notifications, đã commit `5a903401/20e72306/d04491fa`)
4. Skill gắn theo hoạt động: review backend bằng `$go-code-review` + `$go-architecture-review` (diff mode); FE bằng checklist house (R-FEAT-2, LocalizedText); QA flow bằng `$qa-only`. KHÔNG chạy design-lens (đã chạy ở author round).

## 1. Pin trạng thái (verify trước mọi thứ khác — không tin prompt này)
- Branch `develop`; base review = HEAD hiện tại phải chứa 3 commit nền `5a903401`, `20e72306`, `d04491fa`.
- Dirty tree có 2 nguồn: (A) delta task này (danh sách §2); (B) **của writer khác — KHÔNG review, KHÔNG động**: `apps/frontend/src/features/term-sheet/**`, `apps/frontend/src/app/(app)/matters/[matterId]/term-sheet/page.tsx`, `apps/frontend/.agents/skills/**`, `docs/testing/fe-nextjs-review-20261106-r1/`. Tôn trọng nguyên vẹn.
- File inventory delta task (verify khớp `git status`; lệch → ghi finding ngay):
  - Backend sửa: `productapi/server.go`, `postgres/b1_least_privilege_test.go`, `postgres/mcsqlc/models.go`, `app/product.go`, `app/product_readiness_test.go`, `ops/adr006/db/b1-runtime-grants.sql`
  - Backend mới: `productapi/form_handlers.go`, `postgres/form_store.go`, `postgres/mcsqlc/forms.sql.go`, `migrations_mattercontrol/0020_form_automation.sql`, `queries_mattercontrol/forms.sql`, `domain/matter/forms.go` + `forms_test.go`, `port/forms.go`, `service/form_service.go`, `service/docx_fill.go` + `docx_fill_test.go`
  - FE mới: `features/form-templates/**`, `features/form-data/**`, `app/api/workspaces/[workspaceId]/form-templates/**`; FE sửa: `(app)/workspaces/[workspaceId]/page.tsx`, `(app)/matters/[matterId]/documents/page.tsx`
  - Docs: `discovery/form-automation-20261111-r1.md`, `discovery/form-automation-questionnaire-20261111.md`, task record

## 2. Gates re-run (exit code thật, ghi từng lệnh)
```bash
docker start mc-notifmail-pg   # fixture PG 18 @127.0.0.1:5433 (volume giữ lại; nếu đã chạy thì bỏ qua)
cd apps/backend
MC_TEST_DATABASE_URL="postgres://mattercontrol:mattercontrol@127.0.0.1:5433/mattercontrol?sslmode=disable" make check   # kỳ vọng exit 0
cd ../frontend && pnpm check && pnpm build   # kỳ vọng exit 0
```
Mimosa: mọi lệnh prefix `rtk`; không `sed -i` trên source; nếu commit-related hook phản ứng — review không commit nên không relevant.

## 3. Checklist review backend (ngoài checklist go-code-review chuẩn)
1. **Không fabricate biểu mẫu**: registry chỉ lưu file OWNER upload; kiểm tra không có chỗ nào sinh/giả lập nội dung biểu mẫu nhà nước.
2. **Merge deterministic, không AI** (Luật AI 134/2025 Điều 11 né by construction): `service/docx_fill.go` — regex token, XML escape (EscapeText), strict guards: missing-fields / unknown token (qua missing) / leftover `{{` → unfillable; determinism test có thật. Đặc biệt soát: escape đúng cho XML text node; zip rewrite giữ nguyên entry khác; boundary 2MiB template/8MiB output.
3. **Receipt semantics**: template create receipted ScopeWorkspace (mirror playbook — reviewer đối chiếu `playbook_service.go:101-193`: replay reload row; StoreReceipt + RecordSecurityAudit; tác giả bỏ workspace-header CAS vì không đụng header — đánh giá chấp nhận được không). Render receipted ScopeMatter: replay reload document+version qua LoadGraph; bound hash gồm content sha256.
4. **Authz**: template create = DecideWorkspaceAdmin; list/content = DecideWorkspaceRead (non-member 404); render: matter execute (DecideCreateRequirement) → ExecuteWorkspace ĐÚNG workspace của matter (`env.header.WorkspaceID`) — verify không thể render template của workspace khác; form-data PATCH CAS expectedRevision qua If-Match etag của record hiện tại (handler đọc current trước — verify TOCTOU ổn không khi etag/revision vẫn được CAS lại trong tx).
5. **B1**: Go `b1AppendOnlyTables/b1ReadAppendTables/b1DeletableTables` ↔ `ops/adr006/db/b1-runtime-grants.sql` — form_templates (read/append), form_data_records (standard); sync-guard + class-probe đều chạy trong make check — xác nhận không bỏ sót bảng nào của migration 0020.
6. **Routes/skipper**: upload route raw-body (bodyLimit skipper + transferRequest POST + GET content) — verify không route nào bị thiếu skipper gây 413 nhầm.
7. **PDPD note**: fields CCCD/ngày cấp nằm trong form_data_records + JSONB — không log giá trị; audit entry chỉ workspace+operation; đánh giá có cần redaction thêm không (finding nếu có).
8. **14 field codes** đủ (author từng thiếu NOI_CAP_CCCD_MOI — đã sửa; verify lại) + domain ValidateFormFields trim/control-char/500-rune.

## 4. Checklist review FE
- Contract khớp handler thật (PATCH theo `?formCode=` + If-Match; POST form-renders response `superseded`); R-FEAT-2 sạch (đã fix cross-import — verify); vi/EN đủ 14 nhãn; CAS flow create→patch; render blocked khi dirty; missing-fields hiển thị nhãn; superseded banner là warning không error; upload BFF percent-encode filename non-Latin-1.
- **Pre-existing bug ghi nhận riêng (không thuộc task, không fix trong review này)**: route upload document version CŨ có thể crash với filename tiếng Việt (Node fetch non-Latin-1 header) — xác nhận còn tồn tại, ghi finding đề nghị intake.

## 5. E2E (được KHUYẾN NGHỊ — đây là NOT_RUN lớn nhất của author)
Walkthrough stack `ops/local/walkthrough/browser/up.sh` (ZITADEL thật :8080, mcapi build từ tree, next dev :3000) rồi đi bộ bằng script Playwright (pattern `docs/testing/mc-zcode-notif-mailpitch-20261111-r1/commands/verify-*.mjs`; password đọc runtime từ `ops/p0-local/secrets/test-users.json`, KHÔNG bao giờ in):
1. mc-alice login → workspace → upload template .docx có token `{{TEN_CONG_TY}} {{NGUOI_DDN_MOI}} {{CCCD_NGUOI_DDN_MOI}}` (tự tạo file nhỏ, synthetic) → list hiện latest.
2. Matter M1 → Documents → điền form-data (save create→PATCH CAS) → Render → document mới xuất hiện → mở detail thấy version sha256 → download khớp nội dung điền.
3. Negative: render khi thiếu field → lỗi liệt kê nhãn; template token lạ → rejected unknown-field.
4. `down.sh` bắt buộc khi xong + orphan check CLEAN; container fixture 5433 có thể stop (volume giữ).
Evidence: `docs/testing/mc-zcode-form-automation-review-20261112-r1/` (commands log + screenshots + results JSON).

## 6. Deliverable
- Verdict 1 dòng: `PASS` / `PASS_WITH_LIMITATIONS` / `CHANGES_REQUIRED` + findings P0–P3 (mỗi finding: file:line, evidence, đề nghị route).
- Report: `docs/reviews/form-automation-zcode-review-20261112.md` + return trong evidence dir trên.
- Trạng thái đề xuất cho task: DONE chỉ khi PASS/PASS_WITH_LIMITATIONS + E2E đã chạy; nếu bỏ E2E → task giữ IN_REVIEW với E2E là gap ghi rõ.
- Ghi rõ: những gì bạn KHÔNG verify (ví dụ: số mẫu TT 68/2025/121-2026 — TO_VERIFY theo doc; PDPD assessment — pending PO).

## Ranh giới
Không commit/merge/deploy/push; không sửa code task (findings only); không đụng dirty work writer khác; không tự mở scope mới (AI-assist, auto-nộp portal = non-goal đã khóa); loopback-only; synthetic data only.

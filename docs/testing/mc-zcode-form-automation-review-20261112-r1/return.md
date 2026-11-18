# MC-ZCODE-FORM-AUTOMATION-REVIEW-20261112 — RETURN (r1)

Independent reviewer: **actual ZCode, fresh review session (không phải author session)**. Review-only: không sửa code task, không commit/merge/deploy. Mọi receipt/evidence của author được đối xử như CLAIMS và đã được verify lại bằng lệnh thật.

## Verdict

**CHANGES_REQUIRED** — 2 P1 (một backend, một frontend) làm gãy hoàn toàn flow lưu dữ liệu form-data end-to-end; cả hai đều được chứng minh runtime trên walkthrough stack thật, không phải đoán từ source.

Trạng thái đề xuất cho task `MC-ZCODE-FORM-AUTOMATION-20261111`: **REWORK_REQUIRED**, route về author session kèm 2 P1 + P2 test-coverage. E2E ĐÃ chạy (điểm NOT_RUN lớn nhất của author giờ có bù trừ một phần) nhưng vì verdict là CHANGES_REQUIRED nên không áp dụng mệnh đề DONE.

## Base pinned (verify trước mọi thứ khác)

- Branch `develop`, HEAD `d04491fa`; 3 commit nền `5a903401`, `20e72306`, `d04491fa` đều là ancestor của HEAD (merge-base --is-ancestor, exit 0 ×3).
- Inventory dirty tree khớp §1 của prompt 1:1 (backend sửa 6, backend mới 13, FE mới 2 features + 2 BFF routes, FE sửa 2 pages, docs 3). Writer khác (term-sheet/**, .agents/skills/**, docs/testing/fe-nextjs-review-20261106-r1/) KHÔNG bị đụng.

## Gates re-run (exit code thật)

| Gate | Kết quả |
|---|---|
| `make check` + `MC_TEST_DATABASE_URL` @127.0.0.1:5433 (mc-notifmail-pg) | **EXIT=0** — sqlc-check/gofmt/tidy/golangci-lint (0 issues)/`go test -race -count=1` toàn repo + PG suite (postgres pkg 132.6s). Log: `gates/backend-make-check.log` |
| `pnpm check` | **EXIT=0** — vitest 980 passed / 12 skipped (129 files) + sync-agent-config OK. Log: `gates/frontend-check.log` |
| `pnpm build` | **EXIT=0** (Partial Prerender; compiled CSS verified). Log: `gates/frontend-build.log` |

Gates xanh nhưng **không che được 2 P1** — đúng như giới hạn coverage ghi ở F-BE-02.

## Findings

### F-BE-01 · P1 · PATCH form-data bị 412 với MỌI caller (etag double-hash)
- **File:** `apps/backend/internal/adapter/inbound/productapi/form_handlers.go:181-189` + `server.go:363-381` (expectedRevision) + `server.go:408-415` (respond).
- **Evidence:** GET `/matters/:id/form-data` expose HAI etag khác nhau: header `ETag` = `etagOf(json(formDataDTO))` (respond), body `etag` = `formDataETag(r)` = `"sha256(FORM_DATA|id|rev)"`. Nhưng `patchFormData` cho `expectedRevision` một `current()` trả `[]byte(formDataETag(current))`, rồi `expectedRevision` lại `etagOf(body)` — **hash kép**. Không giá trị nào client có thể lấy được (body etag ≠ hash-kép; header etag cũng ≠) → nhánh `return -1` luôn rơi → 412 vĩnh viễn.
- **Runtime proof:** walkthrough stack (ZITADEL thật, mcapi build từ tree): PATCH với If-Match đọc ngay từ GET → alert **"Out of date"** 2/2 lần thử (`shots/12-patch-saved.png`, probe log trong return này) trong khi DB `form_data_records.revision` vẫn 1 (`revision=1, cccd=''`). UX stale của panel render ĐÚNG thiết kế — lỗi nằm ở server contract.
- **Đề nghị (route author):** chọn một trong hai, miễn là tự nhất quán: (a) house-consistent — `current()` trả `json.Marshal(formDataDTO(current))` và FE gửi giá trị ETag **header** như mọi CAS khác (workspaceCAS/matterCAS dùng đúng công thức này); hoặc (b) giữ body-etag — so sánh trực tiếp `formDataETag(current) == ifMatch` (bỏ bước hash lại). Đồng bộ luôn `formDataPatchedSchema` nếu chọn (b).

### F-FE-01 · P1 · Create form-data luôn báo thất bại dù receipt đã commit
- **File:** `apps/frontend/src/features/form-data/schemas.ts:64-67` (formDataCreatedSchema đòi `revision`) vs backend `evidence_handlers.go:92-96` (`createdBody` = `{id, kind, seq}`).
- **Evidence:** `mcRequest` parse raw JSON body (`client.ts:137`); `revision` không tồn tại trong response → safeParse fail → command → `lost()` → "Outcome not confirmed". RetrySameKey replay đúng body đó → parse fail lại → failure lặp cho tới khi reload. Reference house: `features/proof/schemas.ts:187` `createdSchema = {id, kind, seq}`.
- **Runtime proof:** first save trên matter M2 (fresh) → alert "Outcome not confirmed" (`shots/04-first-save-outcome.png`) trong khi DB có record revision 1 ĐÃ commit (00:00:13 và 00:07:00 UTC, 2 run khác nhau) → receipted commit bị báo là chưa xác nhận.
- **Đề nghị (route author):** schema create chỉ cần `{ id: idSchema }` (revision lấy qua re-read); giữ nguyên retry-same-key.

### F-BE-02 · P2 · Zero backend test cho service/handlers form
- Chỉ có test pure functions: `docx_fill_test.go` (127 dòng) + `domain/matter/forms_test.go` (50 dòng). Không test nào chạm CreateFormTemplate/ListFormTemplates/FormTemplateContent/GetFormData/CreateFormData/PatchFormData/RenderForm — receipt, replay, authz OWNER, CAS 412/428, handler wire đều không có. PG suite chỉ phủ migration 0020 apply + B1 grants. Đây chính là lỗ hổng để F-BE-01 + F-FE-01 lọt qua make check xanh. FE vitest mock repository nên không bắt được contract mismatch.

### P3
- **F-BE-03** `form_service.go:347`: `if _, existing := t.LoadFormDataRecord(...); existing == nil` — `existing` tên cho **error**; error DB transient nào cũng bị coi là "chưa có" rồi điinsert (UNIQUE(matter_id, form_code) cứu data nhưng ra 500 thay vì path sạch). Đề nghị `errors.Is(err, port.ErrNotFound)`.
- **F-BE-04** `form_service.go:183`: replay set `row.Latest = true` vô điều kiện — replay muộn có thể gắn cờ latest sai (row mới hơn đã tồn tại). Advisory only (list tự tính lại).
- **F-BE-05** `form_handlers.go:98`: `Content-Disposition` dùng `%q` trong khi house `versionContent` (evidence_handlers.go:225) dùng `mime.FormatMediaType` (RFC 6266/8187 cho non-ASCII). Nên thống nhất house idiom.
- **F-FE-02** `documents/page.tsx:119-145`: FormDataPanel không gate theo `canEdit` trong khi các card khác gate — CONTRIBUTOR thấy form editable và chỉ gặp 403 khi bấm Save. Authz backend vẫn đúng.
- **F-PRE-01** (pre-existing, KHÔNG thuộc task, không fix trong review): route upload version cũ `src/app/api/matters/[...]/versions/route.ts:60` vẫn gửi filename đã decode vào header upstream — non-Latin-1 có thể crash undici. Đề nghị intake riêng (trùng ghi nhận của author ở task record §3.2).

## Verified-good (đã tự verify, không tin claims)

- **Không fabricate biểu mẫu**: registry chỉ lưu bytes OWNER upload (không seed, không generator); render chỉ thay token trong bytes đó.
- **Merge deterministic không-AI**: regex `\{\{[A-Z0-9_]+\}\}`, `xml.EscapeText` cho text node (test escape `&` `"`), guard missing-fields/unknown(qua missing)/leftover `{{` (split-token) — runtime determinism: 2 render khác lúc khác nhau ra **cùng sha256 `2a5790dbce3d4e99…`**.
- **Receipt semantics mirror playbook** (đối chiếu `playbook_service.go:101-193`): replay-first, Kind/Scope/RequestHash/keyAge, StoreReceipt + RecordSecurityAudit. Bỏ workspace-header CAS: chấp nhận được — insert registry row không đụng header (không read-modify-write nào để mất update).
- **Cross-workspace isolation**: mọi query template `WHERE id AND workspace_id`; render dùng `env.header.WorkspaceID` của matter — không thể render template workspace khác.
- **B1**: `form_templates` read/append + `form_data_records` standard — Go map (`b1ReadAppendTables`), `b1RuntimeGrants` generator (default = SELECT/INSERT/UPDATE), ops SQL sync-guard, class-probe: tất cả trong make check xanh.
- **Routes/skippers**: POST `formTemplatesRoute` vào cả bodyLimit-skipper lẫn `transferRequest`; GET content vào transferRequest GET; PATCH/POST JSON chịu bodyLimit mặc định — không route nào thiếu skipper.
- **PDPD ở lớp log/event**: `form_data.created/updated` chỉ mang formCode/revision; `form.rendered` chỉ mang template id/sha/formCode; security audit chỉ workspace+operation — không giá trị CCCD nào vào log/event.
- **14 field codes đủ** (có `NOI_CAP_CCCD_MOI` — điểm author từng thiếu — và `CHU_SO_HUU_HUONG_LOI` theo D-FA-6); DB CHECK enum + UNIQUE(matter, form_code) + content ≤2MiB.
- **FE**: R-FEAT-2 sạch (FormTemplateOption structural typing, không cross-import); 14 nhãn vi/EN; render chặn khi dirty; superseded = banner info; missing-fields hiển thị nhãn+code; BFF upload percent-encode non-Latin-1.

## E2E walkthrough (real IdP, loopback-only, stack `ops/local/walkthrough/browser/up.sh`)

Stack UP exit 0; mcapi build từ tree; Playwright (channel chrome, headless) — scripts trong `commands/`, kết quả JSON + 11 screenshots trong `shots/`, teardown `down.sh` exit 0 với **orphan check CLEAN (0 listeners, 0 containers)**; container fixture `mc-notifmail-pg` đã stop, volume giữ lại.

| Bước | Kết quả |
|---|---|
| Login mc-alice (IdP thật) | PASS |
| Upload template .docx synthetic (3 token) qua panel thật → 201 → DB row | PASS (toast "Registered." + row + badge **Current**/2× **Superseded** — `shots/02-after-upload.png`) |
| First save form-data (matter M2 fresh) | **F-FE-01 runtime proof**: "Outcome not confirmed" + record ĐÃ commit trong DB |
| PATCH save (If-Match từ GET cùng page) | **F-BE-01 runtime proof**: "Out of date" 412 lặp lại 2/2, DB revision không đổi |
| Render negative (thiếu CCCD) | PASS — alert "Missing fields" liệt kê `ID card number (new representative) (CCCD_NGUOI_DDN_MOI)` |
| Render positive (sau khi CCCD có mặt trong record) | PASS — document mới + version sha256 visible + download 200 (1172B), XML chứa giá trị đã escape, 0 token `{{` còn lại (13/13 steps, `shots/21-22`) |

**Runtime NOT_RUN / chỉ review tĩnh:** replay của template-create và render receipts (không exercise); banner superseded khi render template cũ hơn (chọn đúng row cũ mới trigger — bỏ qua để tiết kiệm thời gian); BFF percent-encode với filename non-Latin-1 THẬT (fixture là ASCII; code đã review, không chạy file tiếng Việt qua wire). **Ghi chú setup:** để đi tiếp qua bug PATCH (F-BE-01), giá trị CCCD được set trực tiếp vào DB fixture synthetic (1 UPDATE, ghi rõ đây là bypass fixture, không phải đường UI).

## Không verify (giữ nguyên theo doc)

- Số mẫu chính xác trong TT 68/2025 + TT 121/2026 — TO_VERIFY theo discovery §10 (hệ không phụ thuộc: bytes do OWNER upload).
- PDPD (ND 13/2023) assessment — pending PO, nối hosting/DPA packet.
- SME/paralegal interviews + questionnaire — pending PO/SME.

## Ghi nhận quy trình

- Không commit/merge/deploy/push. Không sửa code task. Không đụng dirty work của writer khác (term-sheet/**, .agents/skills/**, docs/testing/fe-nextjs-review-20261106-r1/ nguyên vẹn).
- File tạo mới: toàn bộ trong `docs/testing/mc-zcode-form-automation-review-20261112-r1/` (commands 3 scripts + fixture, shots, gates logs, return.md này) + report `docs/reviews/form-automation-zcode-review-20261112.md`.
- Secrets: password test user đọc runtime từ `ops/p0-local/secrets/test-users.json`, không bao giờ in; không secret nào vào evidence.

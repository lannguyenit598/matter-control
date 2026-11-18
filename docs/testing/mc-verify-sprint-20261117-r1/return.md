# MC-VERIFY-SPRINT-20261117-r1 — gates evidence (author-recorded)

Task: fix-once đợt 5-moves (form-automation P1/P3 + cleanup + NSM metrics) — gates author-side.
Independent verify: packet `MC-VERIFY-ZF-GUARDS-20261118-PROMPT.md` + `MC-VERIFY-AC-GW-20261118-PROMPT.md`
(đã chuẩn bị, dispatch = PO). Base trước đợt: `554bd4a7` (develop, dirty tree form-automation).

## Môi trường

- Ngày chạy: 2026-11-17 → 2026-11-18 (local macOS, arm64)
- Tool: go 1.x (module pin), golangci-lint (Makefile-pinned), sqlc v1.31.1, node v24.22.1, pnpm, vitest 5.0.5, next 16
- PG fixture: container `mc-fixes-20261117-pg` (postgres:18-alpine, port 5432) — MỚI, throwaway, giữ lại cho reviewer
- Docker Desktop được khởi động phiên này (đã DOWN trước đó)

## Backend gates — EXECUTED

| Lệnh | Kết quả |
|---|---|
| `make check` với `MC_TEST_DATABASE_URL=postgres://mattercontrol:mattercontrol@127.0.0.1:5432/mattercontrol?sslmode=disable` | **exit 0 — 14 packages ok**, gồm: sqlc-check, gofmt, `go mod tidy -diff`, golangci-lint, `go test -race -count=1 ./...` (PG-backed suite chạy thật trên container) |
| `make check` (re-check sau sửa 1 tham số nil test) | exit 0, 0 FAIL |
| Phạm vi `make test-integration` | trùng `./...` đã chạy trong make check với DB URL — không chạy lặp lại |

Test mới của đợt (tất cả PASS trong run trên):

- `internal/core/service/form_service_test.go` — 5 test (template lifecycle/replay/key-reuse/authz/rejections;
  latest-recompute + **F-BE-04 late-replay**; content roundtrip; form-data lifecycle CAS + **F-BE-03 transient-load**
  + **replay-ordering**; render missing-fields/determinism/replay/superseded)
- `internal/adapter/inbound/productapi/form_server_test.go` — 3 test (registry endpoints + replay flag;
  **F-BE-01 CAS regression**: If-Match copy verbatim từ GET → 200, stale → 412, thiếu → 428; create receipt
  `{id,kind,seq}` pin **F-FE-01**; render + superseded)
- `internal/core/service/metrics_service_test.go` — 3 test (authz 404/member; window discipline; event counting)
- `internal/adapter/inbound/productapi/metrics_server_test.go` — 1 test (shape + 400/404 mapping)
- Repotest: `memory_forms.go` + `memory_metrics.go` (memory doubles cho contract harness)

## Frontend gates — EXECUTED

| Lệnh | Kết quả |
|---|---|
| `pnpm check` (typecheck + lint + format + test + agents:check) | lần 1 fail ở **prettier** (5 file mới/sửa) → `prettier --write` → lần 2 fail ở **agents:check** (1 path chết `src/lib/api/backend.ts` trong skill api-integration) → sửa → lần 3 test segment có **timeout flakes do CPU bão hòa** (8 workers × ~80%, 3 file trôi 96s) |
| Vitest cô lập 3 file flake | **33/33 pass trong 858ms** — xác nhận contention, không phải defect |
| `pnpm vitest run --maxWorkers 2` (full suite, chạy riêng) | **exit 0 — 125 files passed / 1 skipped, 943 tests passed / 12 skipped** |
| `pnpm exec tsc --noEmit` | exit 0 |
| `pnpm build` | chạy riêng — kết quả ghi dưới (file build log cùng thư mục) |

Lưu ý trung thực: `pnpm check` ở lần chạy cuối (sau khi sửa agents:check) KHÔNG đạt được một
chạy test segment yên tĩnh trên máy 8-worker bão hòa; kết quả test chính thức của đợt là
vitest full-suite `--maxWorkers 2` exit 0 ở trên + typecheck/lint/format/agents:check xanh
từng segment trong các lần chạy pnpm check.

## NOT_RUN / còn hở (không giấu)

- Browser leg thật (Z-F BROWSER_BLOCKED, AC-161..163 Grid-readback ledger): **NOT_RUN trong phiên
  này** — packet đã chứa đủ quy trình cho reviewer chạy (`ops/local/walkthrough/browser/`).
- PG-level test riêng cho metrics SQL (percentile/joins): **NOT_RUN** — SQL được review source;
  memory double chỉ bọc authz/shape; đề nghị reviewer chạy 1 probe SQL trên fixture.
- Curl smoke qua stub-IdP (`ops/local/walkthrough/up.sh`): **NOT_RUN** (độ ưu tiên thấp hơn,
  handler tests đã bọc shape/authz).

## Đã phát hiện thêm trong đợt (ngoài plan)

1. **Replay-ordering bug** (mới, P1 tiềm ẩn): `CreateFormData` check `already-exists` TRƯỚC receipt
   check → replay cùng key luôn 409. Đã fix theo house rule "Replay first (§2.1)" — test pin.
2. **PatchFormData thiếu 428**: không If-Match rơi vào 412 thay vì 428 house — thêm check
   `ExpectedRevision == 0 → ErrPreconditionRequired`.
3. **Form template upload thiếu `Idempotent-Replayed`**: service trả row không flag — thêm
   `Replayed` vào `matter.FormTemplate` (mirror `FormRendered.Replayed`) + `markReplay` handler.
4. Vitest 5 đã bỏ reporter `basic` (2 lần chạy nền fail CLI vì flag `--reporter=basic` cũ).

## Addendum — phản hồi proxy review (2026-11-18)

Proxy review non-author: `review.md` cùng thư mục — **PASS_WITH_LIMITATIONS**, gates re-run
khớp (make check 14 pkgs exit 0, vitest 943/12 exit 0, build exit 0) + reviewer tự chạy probe
SQL metrics trên fixture thật (đóng NOT_RUN của author). Xử lý findings:

| Finding | Xử lý |
|---|---|
| [INFO conf 8] metrics SQL đếm cả ACCEPTED đã superseded (mâu thuẫn định nghĩa NSM) | **Đã fix**: `superseded_by IS NULL` thêm vào `CountVerifiedAssessmentsOfWorkspace` + `ReviewTurnaroundOfWorkspace` (`metrics.sql`), sqlc regenerated, 9/9 tests xanh |
| [INFO] Cluster stale refs `backendRequest`/`src/lib/api/backend.ts`/DataTable/Pagination trong AGENTS.md, docs/ai/rules/*, 2 skills, http-client.ts/auth.ts comments, create-new-feature.md | **Đã fix** trừ `docs/api-integration.md` (deferred — cả doc dạy pattern đã xoá, rewrite là việc riêng, ghi ở dòng dưới) |
| [INFO] 2 stale facts trong PO pack | **Đã fix**: form labels đã commit `2aa1aafa`; push baseline viết lại theo thực tế `ahead 3` |
| [Gap mới] form/metrics thiếu trong api.md + local-contract.md | **api.md**: addendum "Form automation + workspace metrics (2026-11-17)" đã thêm. **local-contract.md**: KHÔNG tự sửa — cần revision bump qua owner intake (ghi ở đây làm open item) |
| [Gap C] window bound 366d chưa test | **Đã thêm** test case vào `metrics_server_test.go` |
| Deferred | `docs/api-integration.md` rewrite (pattern backendRequest/demo-repo đã không còn trong code) — docs-debt, nên gộp vào đợt docs tiếp theo hoặc giao Codex intake |

Findings P1/P2: **0**. Không cần fix cycle thêm — verdict PASS_WITH_LIMITATIONS đứng, limitations
còn lại là browser re-run + external OpenCode confirmation (đã có packet).

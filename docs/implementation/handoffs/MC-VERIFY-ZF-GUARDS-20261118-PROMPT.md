# MC-VERIFY-ZF-GUARDS-20261118 — VERIFY REQUEST (non-author, REVIEW_ONLY)

Gửi cho: **OpenCode** (hoặc reviewer độc lập do PO chỉ định — quy tắc workboard: *ZCode không tự
verify code của ZCode*). Mode: **REVIEW_ONLY**. Bạn chỉ được viết **một** file:
`docs/testing/mc-verify-zf-guards-<date>-r1/confirmation.md` (tạo thư mục evidence đó). Không
commit, không push, không sửa source.

## 0. Identity gate

- Bạn **phải** là reviewer không phải tác giả của các diff được verify. Tác giả: ZCode session
  2026-11-17 (fix đợt 5-moves trên develop).
- Ghi rõ trong confirmation.md: agent/tool identity của bạn, base pin, thời điểm, môi trường.

## 1. Pin + drift check

```bash
cd /Users/nguyenvanlan/Documents/code/pet-projects/matter-control
git rev-parse HEAD          # ghi vào confirmation.md làm pin
git log --oneline 554bd4a7..HEAD -- apps/backend apps/frontend | head -20   # drift từ baseline đã review
```

Baseline `554bd4a7` là commit cuối đã có verdict độc lập trước đợt này. Mọi commit sau đó thuộc
phạm vi verify của packet này (ngoại lệ: các thay đổi term-sheet + `.agents/skills/next-*` của
writer khác — **không review**, chỉ ghi nhận là ngoài scope).

## 2. Cần xác nhận gì (và không hơn)

### A. Z-F-01 / Z-F-02 — filing guards (đang FIXED_PENDING_VERIFY / BROWSER_BLOCKED)

- Source: `apps/backend/internal/core/domain/matter/filing.go` — `ProofGapsOf` (D-20) với
  `PackageUndeclared`/`SigUndeclared`; gate PACKAGE tại PACKAGE_PREPARATION (đếm criteria
  purpose=PACKAGE); gate SIGNATURE tại SUBMISSION/RESPONSE; waiver qua
  `SetSignatureApplicability` (`filing_service.go`, reason-required, refuse khi filing-closed).
- Confirm: (1) OUTCOME-only filing bị chặn `409 package-criteria-required` tại
  PACKAGE_PREPARATION; (2) package đủ + 0 SIGNATURE bị chặn `409 signature-criteria-required`
  tại SUBMISSION; (3) waiver OWNER có reason ghi nhận `filing.signature_applicability_set`;
  (4) refusal không ghi event/revision/submission.
- Regression HTTP pin: `TestZFRepro_R2FilingF_OnD9Semantics_HTTP`
  (`productapi/filing_server_test.go:113`) + `contract_w7_qa.go` F03 + `contract_w4.go`.

### B. Z-F-03 — outcomeVerification lộ trên Grid/Control Room

- Confirm: `WorkItemView.OutcomeVerification` trên ListWorkItems + BuildControlRoom, FE per-axis
  badge (`work-badges.tsx`); NOT_DECLARED hiển thị đúng chữ, không màu.

### C. UX-L-01..06 (đang FIXED_PENDING_VERIFY, verifier = OpenCode)

- UX-L-01 workspaces title; UX-L-02 locale cookie D-2 (`lang` = vi trên prod build, probe);
  UX-L-04 mixed-language literals; UX-L-05 fail-state giữ h1/tabs; UX-L-06 Storybook
  build-storybook exit 0. Source-level + (nếu chạy được) 1 probe prod-build mỗi mục.

### D. W2-BROWSER-01 — AdvanceForm giữ stage cũ sau transition (OPEN / REPRODUCED)

- Đây là mục **remediation + regression**, không phải verify: reproduce trong browser stack
  (mục 4), xác nhận hành vi: selector hiển thị stage mới nhưng label/conditional/command vẫn
  dùng `to` cũ cho tới reload; sau đó MỚI sửa (non-author cũng được sửa nếu PO giao; nếu không,
  chỉ ghi nhận reproduction + đề xuất fix) và viết regression test FE.

## 3. Gates chạy lại (lệnh đúng, ghi exit code)

```bash
docker start mc-fixes-20261117-pg 2>/dev/null || docker run -d --name mc-verify-zf-pg \
  -e POSTGRES_USER=mattercontrol -e POSTGRES_PASSWORD=mattercontrol -e POSTGRES_DB=mattercontrol \
  -p 5432:5432 postgres:18-alpine
cd apps/backend
MC_TEST_DATABASE_URL="postgres://mattercontrol:mattercontrol@127.0.0.1:5432/mattercontrol?sslmode=disable" \
  make check          # kỳ vọng: 14 packages ok, gồm TestZFRepro… + SuiteGW + migration 0011 tests
cd ../frontend
pnpm check && pnpm build
```

## 4. Browser leg (chỉ mục D bắt buộc; A có thể dừng ở API nếu thiếu môi trường)

Stack đã verified chạy được (E-2/E-4, commit `5a537f3e`; evidence
`docs/testing/mc-enable-e2-e4-20261107-r1/`): quy trình tại
`docs/deployment/walkthrough-env.md` §5 — `ops/local/walkthrough/browser/up.sh` → login IdP thật
(`mc-alice`, username **không** có `@localhost`, mật khẩu trong
`ops/p0-local/secrets/test-users.json`, không bao giờ in mật khẩu) → hai-actor setup (bob cần
matter grant + verifier designation làm trong phiên) → submit filing happy-path + trap path →
`browser/down.sh` bắt buộc + orphan check 5 ports/5 containers (exit 1 nếu còn orphan).

## 5. Runtime rules

- Mọi shell command prefix `rtk` theo AGENTS.md; không `sed -i`/`perl -i` trên source; synthetic
  data only; không in secrets; ghi tool/version/timestamp/exit code từng lệnh.

## 6. Return template (confirmation.md)

```
# CONFIRMATION_REVIEW (non-author) — MC-VERIFY-ZF-GUARDS-20261118
Verdict: CONFIRMED | CONFIRMED_WITH_NOTES | NOT_CONFIRMED
Pin: <HEAD sha> · Drift: <baseline..HEAD> · Identity: <tool/date>
A. Z-F-01/02: <PASS/FAIL + evidence file:line + gate output>
B. Z-F-03: …
C. UX-L-01..06: … (itemized; NOT_RUN stays NOT_RUN)
D. W2-BROWSER-01: <reproduced? / remediated? / regression test?>
Gates: <list command → exit>
Skipped / remaining risk: …
Citation: verdict này có thể được trích dẫn với attribution "owner-confirmed + non-author-confirmed (OpenCode, <file>)".
```

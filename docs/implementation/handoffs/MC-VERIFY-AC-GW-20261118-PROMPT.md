# MC-VERIFY-AC-GW-20261118 — VERIFY REQUEST (non-author, REVIEW_ONLY)

Gửi cho: **OpenCode** (hoặc reviewer độc lập do PO chỉ định). Mode: **REVIEW_ONLY + evidence
recording**. Bạn viết duy nhất thư mục evidence:
`docs/testing/opencode-ac-gw-ledger-<date>-r1/` (`confirmation.md` + ledger + transcript/ảnh).
Không commit, không push, không sửa source (riêng W2-BROWSER-01 nếu được giao remediation thì
theo packet `MC-VERIFY-ZF-GUARDS-20261118-PROMPT.md` mục D).

## 0. Identity gate + pin

Non-author bắt buộc (tác giả các đợt fix: ZCode). Pin = `git rev-parse HEAD` ghi vào
confirmation.md; drift check `git log --oneline 554bd4a7..HEAD | head -20`.

## 1. Phạm vi: AC-161 / AC-162 / AC-163 — chạy ĐẦY ĐỦ lần đầu

Định nghĩa: `docs/requirements/golden-workflow-acceptance.md` L58–68. Spec ghi "result NOT_RUN"
từ khi ra đời — đây là lần chạy ledger đầu tiên. Yêu cầu §70 của cùng file: **mỗi AC phải có
stage checkpoint ledger**: actor/permission, before/after state + proof, exact version, history
event, **Grid/Control Room readback**, scoped delta/export.

### Stage 1 — Backend checkpoint ledgers (đã có, chạy lại để pin)

```bash
docker start mc-fixes-20261117-pg 2>/dev/null || docker run -d --name mc-verify-acgw-pg \
  -e POSTGRES_USER=mattercontrol -e POSTGRES_PASSWORD=mattercontrol -e POSTGRES_DB=mattercontrol \
  -p 5432:5432 postgres:18-alpine
cd apps/backend
MC_TEST_DATABASE_URL="postgres://mattercontrol:mattercontrol@127.0.0.1:5432/mattercontrol?sslmode=disable" \
  go test -race -count=1 -run "TestMatterSuiteGW_Postgres" ./internal/adapter/outbound/postgres/ -v
```

`contract_gw.go` chạy đủ GW-01 (AC-161), GW-02 (AC-162), GW-03 (AC-163) + alternates (no
supplement, rejection/closure, revoked rights, stale stage). Ghi output JSON của run vào
evidence (counts + pass/fail từng subtest). Kỳ vọng exit 0, race sạch.

### Stage 2 — Browser ledger (phần chưa từng có: Grid/Control Room readback + delta/export)

Stack: `ops/local/walkthrough/browser/up.sh` (ZITADEL :8080, PG :55440, mcapi :8083, faultproxy
:8082, Next :3000) — quy trình đầy đủ `docs/deployment/walkthrough-env.md` §5; login thật
`mc-alice` (username không `@localhost`; mật khẩu `ops/p0-local/secrets/test-users.json`, không
in ra). Đi bộ GW-01 → GW-02 → GW-03 qua UI, và cho **từng AC** ghi ledger:

| Cột ledger (§70) | Ghi ở đâu trong UI |
|---|---|
| actor/permission | role badge trên work item / members disclosure |
| before/after state + proof | work item detail: 5 trục badges + ProofPanel (evidence basis: exact version + verifier decision) |
| exact version | Documents → document detail (version no. + sha256) |
| history event | Matter → History tab (mỗi accepted change) |
| Grid/Control Room readback | Work grid hàng tương ứng + Control Room (gaps/decisions/risks) |
| scoped delta/export | Data tab → status brief (from/until trọn chuỗi) + export xlsx/csv (BFF stream) |

Kèm requirement: **nhầm COMPLETED với VERIFIED phải thất bại** (AC-161 candidate checks) —
submit evidence chưa verify thì item vẫn UNVERIFIED trên Grid/Control Room/brief; receipt
filing không tự thành APPROVAL/VERIFIED (AC-163).

Evidence mỗi AC: ≥1 screenshot trước + sau từng gate quan trọng, transcript API (network tab
hoặc curl tương đương), và một bảng ledger hoàn chỉnh. Nuốt mọi NOT_RUN thành text, không
kiêng nhãn.

### Stage 3 — đóng phiên

`ops/local/walkthrough/browser/down.sh` bắt buộc + orphan check (5 ports + 5 containers, exit 1
nếu còn orphan) — ghi output vào evidence.

## 2. Runtime rules

Prefix `rtk` mọi lệnh; không `sed -i`/`perl -i` trên source; synthetic data only; không in
secrets/token; ghi tool/version/timestamp/exit code từng lệnh; EXPIRED seed và fault-injection
(E-4) chỉ dùng nếu cần kiểm negative path, ghi rõ từng probe.

## 3. Return template (confirmation.md)

```
# CONFIRMATION_REVIEW (non-author) — MC-VERIFY-AC-GW-20261118
Verdict: CONFIRMED | CONFIRMED_WITH_NOTES | NOT_CONFIRMED
Pin: <sha> · Identity: <tool/date>
Stage 1 (backend ledgers): <counts + subtests + exit>
Stage 2 (browser ledger): AC-161 <PASS/FAIL + ledger rows> · AC-162 … · AC-163 …
  Negative checks: COMPLETED≠VERIFIED <PASS/FAIL> · receipt≠approval <PASS/FAIL>
Stage 3 (teardown): <down.sh output + orphan CLEAN/…>
Evidence: <list files>
Skipped / remaining risk: … (NOT_RUN stays NOT_RUN)
Citation: "owner-confirmed + non-author-confirmed (OpenCode, <file>)".
```

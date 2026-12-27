# Contract review pilot · local evidence

**DONE · LOCAL PASS · P0 · MC-BA-LEGAL-02 / add-contract-review-workflow · 2026-12-27 UTC**

Local Codex implemented and tested the working tree on `codex/contract-review-workflow`. Base and HEAD are `d37c7bd38fe59e4de3f357178b750a0c9521bc63`. The evidence covers uncommitted changes on top of that revision. The local evidence bundle contains `qa75-candidate.json` with file hashes, `qa75-checks.md` with sanitized command summaries, 18 checkpoint ledgers under `golden-75/` and `restore-75/summary.json`. No release or provider change was made.

The [approved change](../../openspec/changes/add-contract-review-workflow/proposal.md), [design](../../openspec/changes/add-contract-review-workflow/design.md), six capability specs, [task list](../../openspec/changes/add-contract-review-workflow/tasks.md), [business rules](../requirements/business-rules.md) and [permissions](../requirements/permission-matrix.md) govern PL01–PL21. The boundary is a Standard commercial contract in an existing Matter through the first manual send. Existing Matter membership, document versions, intake and receipt storage are prerequisites. The user authorized implementation after one readiness pass.

## What was checked

Local task checkboxes cover engineering evidence. The 53 specification scenarios are acceptance criteria. They do not represent 53 independently passed journeys.

| Scope and cases | Implemented behavior and local evidence |
| --- | --- |
| W0 and W1 · PL01–05 · T01–02, N01–03 | Default-off Matter allowlist, active grants, neutral brief, selected original and main version, separate appointments and D1. The shared assignment contract tests competing intake dispositions, rejection, rollback and replay. HTTP tests cover changed side, lost authority and reading history with the pilot off. Component tests cover seven questions, links to split work, normal conversion, selectors and missing access. |
| W2 · PL06–09 · T03–04, N04 | Version references, missing annex owner, dependencies, A/B/C classification, source levels and human answers. Domain and HTTP tests cover cycles, personal confirmation, stale reference dates and an unanswered management question. |
| W3 · PL10–13 · T05–08, N01, N05 | Named package access is independent of general Matter roles. HTTP tests check direct reads, files, exports, search, activity, notification counts, replacement and revocation. A service test denies bytes on revocation during a read. Four comparison groups require one link per finding and rechecks for author-only rows. D2 stores reasons for exceptions, checks the whole set, rejects stale rows and replays receipts. The existing Bulk Edit test retains independent row results. |
| W4 · PL14–16 and PL21 · T09–11, N02, N06 | Bounded offline DOCX observations, attribution by file, changed paragraphs and mandatory location checks. Tests cover an unchanged accepted clause, an omitted annex, a changed deadline, uncertain numbering, editor self-check, stale verification and escalation after two failures. The handover component identifies the editor and unresolved row. |
| W5 · PL17–20 · T11–15, N07–08 | The internal summary uses current A/B decisions and staff notes. Preflight and D3 pin files, actual bytes, purpose and recipients. Tests cover private comments, a possible personal identifier, unreadable and manual-review files, a replaced recipient, changed OWNER authority, a timestamp before approval, duplicate recording and a separate discrepancy. The recorded send keeps its channel, evidence, approval revision and original versions. |
| W6 · N09 and integration | Memory and PostgreSQL share the intake suite. Migrations 0022–0027 and the B1 role are exercised in PostgreSQL. A clean pre-write migration test performs 0021 → 0027 → 0021 → 0027 and compares the original intake row. The isolated restore reads the exact dispatch chain and document bytes. |

### Repeatable case selection for independent QA

| Cases | Test entry points |
| --- | --- |
| T01–02, N03 | `TestAssignmentSplitIsAtomic`, `TestAssignmentPlan`, `TestAssignmentD1Authority`, `TestAssignmentApprovalInvalidation`, `intake-panel.test.tsx` |
| T03–04, N04 | `TestContractIssueRegister`, `TestD2ExceptOneAndPendingFact`, `TestAssignmentDispatch` |
| T05–06, N01 | `TestPackageRevokedDuringFileRead`, `TestIndependentComparisonCoversFourGroups`, `TestAssignmentDispatch`, both cases in `contract-review.spec.ts` |
| T07–08, N05 | `TestDecisionSet`, `TestD2ExceptOneAndPendingFact`, `TestBulk_HTTPFlow`, signed-in D2 appointment change |
| T09–10, N02, N06 | `TestInspectContractParts`, `TestInspectionIncompleteContent`, `TestRevisionCoverage`, `TestKeepAndUncertainRevisionImpact`, signed-in annex return |
| T11–13, N07 | `TestDispatchManualReviewAndVersionSummary`, `TestDispatchIdentity`, `TestAssignmentDispatch`, `dispatch-panel.test.tsx` |
| T14–15, N08 | `TestAssignmentDiscrepancy`, `TestAssignmentDispatch`, signed-in dispatch and reload |
| N09 | `restore-rehearsal/test_verify.py`, `restore-rehearsal/run.sh` and the 2026-12-27 readback |

## Reproducible checks

Environment was macOS arm64, Go 1.27.5, sqlc 1.31.1, PostgreSQL 17.12 in disposable Docker containers, Node 24.22.1, Next.js 16.4.5, Vitest 5.0.5 and Chromium. Commands below omit local-only absolute paths. All targets contained synthetic data. The local shell used the RTK wrapper.

- From the root, `openspec validate add-contract-review-workflow --type change --strict --no-interactive --json` with OpenSpec 1.2.0 passed. The mapping check found all PL01–PL21 exactly once across six specs, with T01–T15 and N01–N09 references.
- From `apps/backend`, set MC_TEST_DATABASE_URL to the disposable synthetic database. `make check` passed sqlc regeneration comparison, formatting, module consistency, lint and `go test -race -count=1 ./...`. The first expanded notification test returned 500 because its test server lacked the service. The fixture now uses the real notification projection and stubs only per-user read markers. The corrected suite passed.
- Additional regression tests ran after the full suite. `go test -race -count=1 -run TestContractReviewMigrationPreservesLegacyIntake -v ./internal/adapter/outbound/postgres` and `go test -race -count=1 -run 'TestD2ExceptOneAndPendingFact|TestKeepAndUncertainRevisionImpact|TestBulk_HTTPFlow|TestAssignment' ./internal/core/domain/matter ./internal/adapter/inbound/productapi` passed. Lint passed for both changed packages.
- From `apps/frontend`, `pnpm check` with MC_BFF_TEST_DATABASE_URL pointing at a separate disposable local mc_fixture passed type generation, TypeScript, ESLint, Prettier, all 970 tests in 134 files and agent configuration. This included the 12 database tests skipped by the default environment. The session tests use a fake identity provider. Targeted lint, TypeScript and component tests were repeated for the final intake and D2 changes.
- A temporary Go test overlay captured the synthetic list response at the end of TestAssignmentDispatch. The frontend assignmentList schema accepted all 23 history rows, including rework and the linked send. No test-only API endpoint was added.
- `pnpm build` passed with Turbopack and the CSS assertion. `PORT=37731 pnpm test:e2e` passed seven demo Chromium cases including the denied package page and absence of Matter navigation. Three additional signed-out REST prefetch cases passed with a separate `EXPOSE_TESTING_API=1 pnpm build` and `NODE_ENV=production API_MODE=rest API_BASE_URL=http://127.0.0.1:1/api/v1 AUTH_ALLOW_ANONYMOUS=false PORT=37731 pnpm test:e2e e2e/prefetch-optimization.spec.ts --retries=0`. A clean standard `pnpm build` followed before the signed-in check.
- From the root, `python3 -B -m unittest discover -s ops/p0-local/restore-rehearsal -p test_verify.py` passed 10 tests. With isolated MC_TESTENV, MC_SRC_CONTAINER, MC_DST_CONTAINER, MC_RR_WORK and MC_RR_OUT, `bash ops/p0-local/restore-rehearsal/run.sh` passed. A fresh rehearsal finished at 14:58:05 UTC on 2026-12-27. The source was quiescent at backup and inaccessible during restore. Five local files and database contents matched, the later marker stayed absent and a fresh process returned the same data. Damaged and truncated archives left zero tables. Altered and missing objects were detected. Local dump and restore timings do not establish production recovery objectives.
- `node --test ops/deploy/profiles.test.mjs` passed all 12 cases after replacing the old fixed 75-second expectation with the API write-timeout rule. The rendered platform limit is 330 seconds and the API write limit is 305 seconds. The runtime settings did not change.

## 7.3 · Signed-in browser result

From the root, `node ops/local/contract-review/run.mjs` passed one Chromium test on the standard build in 32.0 s with zero retries. The [runner](../../ops/local/contract-review/README.md) uses a test issuer, real BFF sessions, the Go API, local objects and a new PostgreSQL 17 container. It creates the intake, brief, assignments and document versions via the API. Six browser contexts have independent sign-ins and CSP checks. The runner captures no traces, video or screenshots.

1. The appointed editor used Space, Tab and Enter at D1 and keyboard submission across the workflow. Clause 5 had an unresolved Annex 2 row 4 reference. Linking the source cleared the missing-file block.
2. The package-only reviewer saw the allowed file and no Matter navigation. Revocation removed the open form and the download changed from success to 404. A new grant enabled a fresh independent response.
3. The owner changed the D2 appointee after preview. The old confirmation failed and did not advance the assignment. A fresh preview and confirmation succeeded after reappointment.
4. The actual editor could not verify. The checker returned the unchanged annex. An ordinary VIEWER was denied access to the draft. A separate colleague with EDITOR rights opened it for the first time. The elapsed time from starting that login to locating step five, the editor, row 4 and the reason was **644 ms**. The history count matched the checker's and the original editor's subsequent read. This is a single automated observation. Human comprehension and accessibility with assistive technology remain unmeasured.
5. The checker verified both locations after correction. Only the owner could approve D3. Substituting another recipient failed. Recording the approved recipient preserved the channel, D3 link and both v2 file references after reload. No mail was sent.

Early attempts exposed a missing Chromium cache path, a hydration race, an assertion that included shell forms, and the need to distinguish draft access from ordinary VIEWER membership. The passing run used the installed browser cache, waited for persisted history changes, scoped the final assertion to the assignment and retained the denied viewer as a separate case.

## 7.5 · Golden workflows and acceptance

The service-level [Golden Workflow](../requirements/golden-workflow-acceptance.md) tests ran with the race detector against memory and the isolated PostgreSQL database. From `apps/backend`, set MC_TEST_DATABASE_URL and MC_GW_LEDGER_DIR to disposable targets, then run the following command.

```sh
go test -race -count=1 -run 'SuiteGW|TestAssignment|TestBulk_HTTPFlow|TestContractReviewMigrationPreservesLegacyIntake' -v ./internal/adapter/outbound/repotest/mattercontrol ./internal/adapter/outbound/postgres ./internal/adapter/inbound/productapi
```

| Case | Checkpoints per store | Denials per store | Observed result |
| --- | ---: | ---: | --- |
| AC-161 | 20 | 2 | A missing buyer signature kept the agreement WAITING and PARTIALLY_VERIFIED and blocked payment. Both signature proofs identify v3. Promotion to v4 invalidated both. Missing payment proof blocked transfer. All four prerequisites were required at closing. Reopening revoked readiness while retaining filing history and separate handover proof. |
| AC-162 | 16 | 1 | Rejection, waiting, supplementation and attestation preserved the finding. Separate complete, expired and foreign-Matter responses exercised the proof gate and scope. |
| AC-163 | 40 | 21 | Two supplement cycles retained the submissions. The ledger records an outcome claim, refused self-check and independent verification after approval. Direct approval, negative outcome and closure, revoked access, stale stage and reopen paths ran separately. |

Each store produced 76 checkpoints. Their stage, actor role, before/after axes and proof counts matched across stores. At each checkpoint a scoped reader checked the grid item, Control Room counts and CSV export against the same revision. The ledgers include exact proof and version IDs where present, history event types and sequence ranges. All 24 refused commands per store retained revisions, proofs, state and history. The initial filing snapshot has no new event. These service checks supplement the browser run.

## Independent review · MC-BA-LEGAL-02

On 2026-12-27 the separate Codex reviewer `qa75` returned **REWORK_REQUIRED** on the original 146-file manifest. Three medium findings concerned missing WAITING state, signature proof version binding in AC-161 and the missing independent outcome checkpoint in AC-163. The reviewer also flagged outdated NOT_RUN labels. The author reproduced all three ledger gaps before changing the shared tests. The revised tests also check both signature criteria after promotion and require a separate refused self-assessment. No application behavior or approval policy changed.

**LOCAL PASS · 2026-12-27 UTC.** Independent Codex reviewer `/root/qa75` confirmed all four findings resolved on the revised candidate. The reviewed manifest `qa75-candidate.json` has SHA-256 `42abced5b2f7c2bf7aa2ebbe4e55fd58469252d9fb03c324ec1598de26e31552`. All 150 file hashes, 18 ledger hashes and the restore summary matched. The reviewer checked T01–T15, N01–N09 and AC-161–163, including the signature and outcome fixes, unchanged denied rows, scoped readback and agreement between stores.

The reviewer independently ran strict OpenSpec validation, the memory Golden Workflow suite with the race detector, 12 deployment profile tests and 10 restore verifier tests. The restored readback matched the source. For the final PostgreSQL, full backend, frontend and Chromium runs, the reviewer inspected the author's results. The independent verdict is limited to the exact manifest. The three pre-verdict status documents are preserved under `reviewed-75/`. The closing record identifies the later documentation edits separately.

## Operating limits and production decision

- Use MC_CONTRACT_REVIEW_MATTERS only with explicit synthetic Matter UUIDs. Clear it and restart the API to disable writes and package access while retaining authorized history. After the first pilot write preserve the schema, objects and split guards. Down migrations are for empty pilot tables only.
- The package route sits outside the general application layout. Any assignment update invalidates an outstanding grant. Reviewers use a manually shared link. The page clears protected state on a denied read and checks on focus and periodically. A previously delivered file cannot be recalled. The reviewer's unsent draft is in memory only.
- Word edits, visual review and dispatch happen outside the application. Paragraph comparisons cannot establish legal equivalence. Changed numbering or uncertain scope requires checking the complete package. A readable spreadsheet still requires human review. Unsupported or unreadable inputs block approval. Reviewer-only issues require manual registration before matching. A discrepancy requires a prior check in this pilot.

**Production remains disabled.** Live ZITADEL, real-bucket R2 tests, production restore objectives and hosted CI were outside these local checks. Release requires a separate owner decision.

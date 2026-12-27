# Implementation and Task Board

## Current assignments · 2026-12-27

Under the [Product Owner’s direction](../../AGENTS.md), Codex owns every open and future task, including all outstanding work from earlier boards and review packets. Former owner names identify historical contributions. The Product Owner retains approval decisions. A Codex reviewer independent of the author must record the verdict where independent verification is required.

| Work | Owner | Status | Acceptance and evidence |
| --- | --- | --- | --- |
| MC-BA-LEGAL-02 · P0 · PL01–PL21 · 7.3 | Codex | DONE (local) | [Signed-in browser exercise](../testing/contract-review-pilot.md) with six synthetic accounts |
| MC-BA-LEGAL-02 · P0 · PL01–PL21 · 7.5 | Codex | DONE (local) | [OpenSpec checklist](../../openspec/changes/add-contract-review-workflow/tasks.md) and [test evidence](../testing/contract-review-pilot.md). Independent Codex reviewer `qa75` confirmed LOCAL PASS for T01–T15, N01–N09 and AC-161–163 after four findings were resolved. All 37 local tasks are complete. |
| P0 production readiness | Codex | Pending verification | Live ZITADEL, R2 and recovery evidence remain open. Production requires a separate decision. |

## Historical Step 00–02 board

The following entries describe the earlier planning baseline. Current ownership applies to every unfinished item.

| Task | Owner | Priority | Status | Dependency | Reviewer |
|---|---|---|---|---|---|
| [MC-000 — Bootstrap](tasks/MC-000.md) | Codex | P1 | IN_REVIEW | Historical Step 00 evidence | Human; no independent review recorded |
| [MC-00A — Canonical Product Context](tasks/MC-00A.md) | Codex | P1 | DONE | Reviewed baseline 20f12fe; Step 00A COMPLETED | OpenCode actual PASS_WITH_LIMITATIONS |
| [MC-001 — Business Analysis](tasks/MC-001.md) | Codex | P0 | DONE | Requirements 572835a; DEC-016/017 approval/deferral; REV-01 round 2 PASS | OpenCode actual review; explicit PO policy approval |
| [MC-002 — Architecture / Feasibility](tasks/MC-002.md) | Codex orchestration / Claude architecture | P0 | WAITING_APPROVAL / OWNER_VALIDATION_BLOCKED | Step01 gate PASS; Claude candidate authored and corrected; owner/runtime/cost gates pending | Actual OpenCode final PASS_DOCUMENT_ONLY; PO major decisions pending |

Product direction, P0/P1/P2 baseline and three workflows are approved inputs. The old technical-audit proposal is superseded, not silently executed. Implementation task decomposition belongs to a later planning step after specification; capability IDs are not executable tasks.

# MatterControl — agent instructions

## Product and current boundary

MatterControl is the Control Plane for High-Stakes Legal Work and the System of Operational Truth for Complex Legal Matters. Initial vertical: Transactions & Corporate Legal Work. Discovery is closed; do not reopen positioning.

## Project ownership — 2026-12-25

The Product Owner directed “tất cả nhiệm vụ bây giờ đều do codex đảm nhiệm”. Codex owns all open and new MatterControl tasks across all phases, including work previously assigned to Claude Code, OpenDesign, ZCode, Antigravity or OpenCode. This supersedes earlier routing instructions, including the narrower primary-source assignment of 2026-10-28. Use the [current task board](docs/implementation/README.md). Treat prior assignments, handoffs, workboards and reports as historical records. Preserve actual authorship, outstanding findings, dirty work and immutable evidence. Do not wait for or dispatch to former owners.

Codex handles PM, BA, requirements and traceability, architecture and ADRs, UI/UX and design, backend, APIs, frontend, databases, security, cloud, DevOps, CI/CD, QA, review, recovery, documentation and release preparation. Record alternatives, compatibility and risks for design decisions. Record design revisions and approvals. Check permissions, integration, accessibility, performance and regressions where applicable.

Codex also owns independent QA. A reviewer who did not author the candidate must verify the identified revision and record findings and a verdict. Author tests alone cannot close an independent review. Keep the item IN_REVIEW until that evidence exists. Record who actually performed each check. A change in ownership never turns a pending review into a pass.

The human Product Owner retains decisions on scope, critical business rules, architecture trade-offs, design direction, costs and production release. Continue already approved work without asking again. Ownership alone grants no additional authority to commit, push, merge, deploy, incur costs or change provider policy. Respect existing task-specific authorizations and access limits.

## Approved inputs and history

Preserve Requirement versus Action and independent state axes. The product direction, P0/P1/P2 baseline and approved Step 00A inputs stand. Originals A/B never existed in the initial workspace. Archival is optional. Never invent originals or claim direct verification. See [context provenance](docs/product/context-provenance.md). Preserve approved OBD-02..08/10/11 at `572835a`, DEC-023..025 recovery targets and subsequent explicit decisions. Do not infer production feasibility or recovery objectives from local evidence. The 2026-10-26 import of apps/backend, apps/frontend and tools/inta-harness is recorded in [source layout](docs/implementation/source-layout.md).

The earlier Step 00A review at `20f12fe` and Step 01 review at `572835a` apply to their original scope. The Step 02.1 technical PoC and agent recovery records remain historical inputs. For W1–W7 source provenance, consult the [original Codex remediation assignment](docs/implementation/tasks/MC-P0-CODEX-PRIMARY-REMEDIATION-20261028.md) and its evidence manifests. Retain the applicable component rules, task boundaries and independent verification requirements.

## Branches and coordination

The Product Owner selected `main` as the baseline and `develop` as the development branch on 2026-12-24. Start from [the repository guide](README.md), the applicable component instructions and the current task. Check the actual local and remote tips before synchronization. Use a pull request into `main`. Fast-forward `develop` to the accepted commit when synchronization is requested. Preserve divergent work and avoid force pushes. The previous `codex/unified-project-flow` branch, import records and dated status reports are historical checkpoints.

Read component rules before editing apps/backend or apps/frontend. Preserve live harness paths and check for active writers before taking over any in-flight work.

## Start and execution

Read the current assignment, its input artifacts and any applicable record under docs/implementation/tasks/. Check Git and the [backend](.github/workflows/backend.yml) and [frontend](.github/workflows/frontend.yml) workflows for current status. Confirm actual repository, branch, base commit and allowed paths before work. Never overwrite existing changes. Keep one writer per task. Use isolated branches or worktrees when parallel work is authorized. Do not create additional agents merely because roles are listed here.

Every task must record requirement IDs, owner, priority, scope, dependencies, inputs, outputs, acceptance criteria, tests, reviewer and completion evidence. Use BACKLOG → READY → IN_PROGRESS → IN_REVIEW → TESTING → DONE, with BLOCKED / REWORK_REQUIRED / WAITING_APPROVAL where appropriate. Require evidence and an independent review before marking work DONE. Preserve completed historical reviews at their original revisions. Track outstanding technical, cost and release gates separately.

## Evidence and security

Use synthetic data. Do not put legal matter data, secrets, tokens or credentials in Git, prompts, screenshots or logs. Redact evidence before committing. Never bypass agent permissions, invalid application signatures or missing credentials. Do not initiate authentication or modify global agent settings during bootstrap.

Record tool/version, environment, timestamp, exact command or UI action, exit/error, input revision and output location. Distinguish documented support, local executable presence, successful invocation, and completed workspace handoff. Static/local evidence never proves production behavior or a $0 infrastructure bill.

## Local command and research rules

On this workstation prefix shell commands with rtk; use rtk proxy for commands it does not wrap. Follow the user's /Users/nguyenvanlan/.codex/RTK.md when available. This machine path is not a portable project dependency.

Before exploring code, use Semble search with the exact repo path/URL (content docs/config/all as relevant). If unavailable, record the failure, then use targeted search. Read exact returned paths; do not repeat the same semantic search with grep. Literal exhaustive checks and known-path reads are allowed.

For library/framework/SDK/API/CLI/cloud documentation, resolve the library through Context7, then query relevant current docs. Use official sources if lookup is unavailable; do not invent supported instruction filenames or CLI flags.

## Delivery

Return task ID, actual agent/tool identity, base/head, changed files, acceptance results, tests run/not run, risks, evidence and proposed next status. Keep scope minimal. End reports with what was skipped and any remaining risk.

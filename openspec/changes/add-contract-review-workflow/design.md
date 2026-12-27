## Context

MC-BA-LEGAL-02 covers PL01–PL21 on MatterControl main at `d37c7bd3`. An approved contract review starts with an existing Matter and ends with the first recorded send. See [proposal](proposal.md) and the six specifications in this change. MatterControl already records work, proof, documents, mail and history. The missing link is a decision that covers identified locations in identified versions and survives a change of staff.

The existing intake has one optional item ID. The legacy conversion rejects a second conversion. Review Grid accepts ordinary Matter readers. Bulk editing commits per row. Document promotion changes one current pointer per document. None of those operations can certify independent review or authorize dispatch.

## Goals / Non-Goals

- A coordinator can resume a case from the last accepted facts. Every block points to a person, location or missing input and explains how to clear it.
- A reviewer can obtain only explicitly released inputs. A material decision and a verified change are separate facts. A recipient change requires new approval.
- Preserve the single-item conversion, existing owner-only document promotion, fixed-version proof rules, existing assignments of work and all three Golden Workflows.
- Limit the pilot to human review of standard commercial contracts. No inference of legal effect, automated concessions, email delivery, signature, general report archive or new AI provider.

## Decisions

### 1. Persist related records in PostgreSQL

The author selected separate relational tables. Each reference includes the Matter ID and checks its parent within that scope. Assignment children reference the assignment as well. Keys used for display such as 2.1 never replace immutable IDs. Store timestamps in UTC and distinguish recorded time from the reported time of an actual send.

| Group | Records and constraints |
| --- | --- |
| Intake | One split per intake. One or more assignments per split, each with title, owner, deadline and revision. Link to existing intake, mail version and Matter documents. Store each neutral brief revision, facts with provenance, questions, data restrictions and the D1 record. One main document per assignment. |
| Issues | Stable issue IDs, clusters, prerequisite edges, severity, options and numbered locations. Each location pins a document version and a human-readable part, section, paragraph or cell. Source checks pin a citation, applicability date, role, confirmation and actor. Questions retain type, deadline, respondent and answer history. |
| Access and review | Separate appointment history for D1 and D2. A review package names an approved brief and exact permitted inputs. A restricted membership binds one Matter, package and reviewer. Keep submitted positions, comparison links and evidence of compromised independence. |
| Decisions | One immutable decision revision per selected issue, grouped by confirmation. Store choice, rationale, alternatives, exceptions, actor, appointment and the affected locations. An open escalation remains distinct from decided wording. |
| Revision checks | Revision pair, attributed editors, difference inventory, links to decisions and per-location checks. Each result points to its inputs. Preserve superseded results and the reason for invalidation. |
| Dispatch | Package revision with one item per version, hash, role and audience. Keep the recipient set, purpose, internal summary revision, checks, D3 and actual send or discrepancy as separate records. Retain exact object references under the existing retention policy. |

Use additive Goose migrations, named sqlc queries, generated adapters and matching in-memory transaction behavior. Apply unique keys for one active appointment per assignment and gate, one accepted reviewer submission per round and one primary document per assignment. Enforce cross-Matter references with composite foreign keys. Validate document ownership of a version as well as its Matter. Preserve the source of each change and append corrections.

Rejected by author: a single JSONB snapshot per assignment increases unrelated write conflicts and makes cross-assignment reporting and referential checks harder. Separate tables cost more migrations and joins.

### 2. Keep ordinary access and package-only access distinct

The author selected explicit package grants in a separate table. Extend the [permission matrix](../../../docs/requirements/permission-matrix.md) for this one scoped operation before enabling it. A grant is an audited, package-restricted membership authorized by a Matter OWNER. It never inserts a normal Matter membership or grants workspace access. Require active workspace membership at all times. General Matter endpoints retain their existing requirements.

| Actor | Allowed operations |
| --- | --- |
| Active Matter OWNER | Administer appointments, select the review package, grant or revoke restricted access, promote an authoritative document and approve D3. |
| Active OWNER or EDITOR | Prepare assignments, facts, proposed changes, source checks and send evidence. Record personal S2 confirmation only for themselves. |
| D1 or D2 appointee | An OWNER appoints an active OWNER or EDITOR separately for each gate and assignment. Only the named current appointee may approve that gate. No implicit OWNER fallback. D1 covers the brief. D2 covers issue decisions, rejection, escalation and batches. |
| Package reviewer | Only the approved brief, allowed originals and sources, and that reviewer's own response within the active round. No access to other Matter surfaces through this grant. |
| Revision checker | An active designated verifier with OWNER or EDITOR rights, distinct from the actual editors. Existing claim, submitter and verifier restrictions apply whenever Proof is used. |
| Ordinary VIEWER | Existing read rights remain. No approval, verification, draft editing or restricted reviewer access by virtue of this role. |

Record appointment and grant actor, reason, effective time, end time and revision. Revocation, replacement or membership loss immediately removes future authority. Check membership generations so a re-grant never revives an old appointment. Preserve prior decisions, mark affected current reliance for revalidation and reject pending commands that used the old authority. Only the relevant approver can re-confirm. Reject a D3 based on stale inputs or a lost OWNER role.

For package-only requests, resolve the package's Matter from a server-side binding and use a dedicated restricted branch of the same central command and snapshot gates. Authorize before returning or loading any general graph. Require the exact actor, package, active grant, current input versions and matching workspace membership revision. Never call the normal member read predicate with a fabricated role. Deny inaccessible and unknown packages alike. Recheck content access before streaming and stop pending access on revocation. No long-lived public URLs or browser persistence of confidential text.

Refuse authors, anyone with ordinary Matter access, known prior draft access or uncertain independence. Inspect relevant membership history and require a human declaration about out-of-band exposure. If exposure is reported or ordinary rights are granted during review, invalidate the round and require reassignment. A neutral package requires the coordinator to inspect the actual originals for embedded conclusions. No restricted information enters general search, history payloads, counts, exports or notifications. Close access on submission or revocation. Internal coordinators compare submitted positions after closure.

Rejected by author: adding REVIEW_ONLY to general Matter roles would put package users into existing active-member queries, including search and counts. A separate grant requires its own lifecycle and isolation tests.

### 3. Use the existing command boundary and narrow new operations

Continue using the Go product API, existing bearer identity and Next.js server-side repositories. All new writes use the central WorkService command transaction, with a locked Matter, current membership, capability check, input revisions, history and receipt. Reads use a consistent authorized snapshot. Extend the gate for restricted package access while preserving the default ordinary path. A role check on the client only controls what is shown.

| Operation family under /api/v1 | Responsibilities |
| --- | --- |
| /matters/{matter}/intake/{intake}/assignments | Split a pending intake in one transaction. Validate all owners, references and deadlines before any insert. Record the split and return its stable identity. |
| /matters/{matter}/legal-assignments | List, get and resume. Under an assignment manage brief revisions, document roles, appointments, D1, issues, locations, sources, questions and package grants. |
| /review-packages/{package} | Obtain only the granted inputs, read one permitted file and submit one response. Derive identity from the authenticated actor. |
| Assignment review and decision operations | Compare submissions, preview a bounded issue set and confirm D2. Record revision pairs, checks, rework and escalation. |
| Assignment dispatch operations | Build an internal summary, check the proposed external package, approve D3, record an actual send or record a discrepancy. |

For legacy compatibility, keep the original intake column and conversion endpoint. In the locked transaction, each disposition checks both the intake and the split relation. The split consumes the pending request and exposes a distinct split disposition to the new client. Legacy clients receive a terminal converted intake with no invented work-item ID. Test this response against the legacy client and block rollout if a link requires a non-null ID. Never fabricate a Requirement or Action to make that link work.

Use the existing revision precondition convention and actor-scoped operation keys. Reauthorize before replay. A successful duplicate returns the original identifiers and no new effects. Reject a changed payload under the same key, a stale revision or a stale set. Domain writes and events commit together. Record identifiers, prior and new state, revision, cause and actor in history. Keep restricted narrative, files and recipient details out of shared logs. Audit denied access separately.

### 4. Resolve readiness from evidence

The Matter screen links to each assignment. Show the current step, unresolved item, responsible user and permitted next action. Keep loading, empty, permission and read-failure states distinct. A package reviewer gets a separate entry point without Matter navigation or prefetch. Session loss or denial clears protected state. Editing a brief preserves previous approvals as history but requires D1 on the replacement.

A proposed decision set includes the exact IDs, selected options, versions, dependencies, exclusions and deferred issues. Rebuild it on the server at confirmation and reject the entire set if anything relevant changed. Execute D2 separately from ordinary Bulk Edit. Require all known locations for each change. A decision to keep wording goes directly to comparison. Rejection needs a reason. Management questions remain independent of the wording decision.

Compare the original and edited Word versions outside the write transaction, then commit findings only if the versions still match. Bound file size, expanded bytes, part count and processing time. Inspect inserted, deleted and surviving text in the body, tables, headers, footers, notes and comments. Treat file instructions as data and follow no external references. Record unsupported parts. Fail closed on corrupt, encrypted or unreadable content. Require the checker to examine all rendered pages, attest coverage of readable manual attachments and account for substantive changes even without markup. Automated checks cannot establish equal legal meaning.

Every affected location needs a result. Every substantive edit needs an approved decision. An error clears current reliance on the check, preserves its history and returns the issue for correction. Two unsuccessful rounds on one decision require escalation. A changed source, decision, annex, version, checker eligibility or approval scope invalidates dependent results. If the affected set is uncertain, recheck the full package. Preserve unrelated fixed-version evidence.

At preflight, D3 and send recording, evaluate the same readiness rules against current permissions and the exact package. Compare recipient sets, purpose, versions and hashes, including the dependency revisions used to produce the summary. Internal questions can be circulated only to authorized staff. Keep internal summaries out of external packages. An actual send with mismatched approvals becomes a separate discrepancy. The system performs no outbound delivery.

## Risks / Trade-offs

- **Isolation failure.** Any ordinary read path reachable through a grant blocks the pilot. Exercise direct downloads, history, exports, metadata, search, session loss and concurrent membership changes with distinct synthetic accounts.
- **Missed text.** A silent parser omission could produce a false pass. Exercise documents with unmarked edits, comments, missing annexes and damaged parts. Surface unexamined content and require evidence of manual review where allowed.
- **Unavailable reviewer or appointee.** The case remains pending. An OWNER can reassign with a reason. No administrative shortcut converts missing review into success.
- **Recovery.** Database rows alone cannot restore files. Verify all original and sent versions against an independently stored object inventory. Missing bytes or an invalid hash prevent a successful recovery result.

## Migration Plan

1. Apply new schema and explicit permissions in an isolated database. Keep existing migrations and records unchanged. Exercise old reads and conversions before enabling new writes.
2. Enable the pilot for designated synthetic Matters only after both clients and the API support split intake and package grants. Run the negative cases before admitting any ordinary workflow.
3. On rollback, first disable new grants, approvals and edits. Revoke live review access. Retain a compatible read path for recorded evidence. Never revert to a server that ignores split dispositions while split records exist. Retain the new tables for recovery.
4. Require independent QA, operational restore evidence and separate release approval before production.

## Open Questions

Implementation must demonstrate restricted access across every read path and complete detection of unsupported file content. W0 tests these assumptions before a pilot. No deployment or retention policy change is requested here.

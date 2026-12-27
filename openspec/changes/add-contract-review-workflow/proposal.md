## Why

A reviewer can finish an action to revise rent commencement in clause 5 while the original date survives in annex 2. Before the first external send, legal staff need to show which decision covers each affected passage, who checked the actual files, and which recipients the approver authorized.

## What Changes

- Let a team split one incoming request into separately owned legal assignments inside the same Matter. Preserve the original request, the received files and the existing single-item conversion. Require a human to approve the neutral brief before drafting (D1).
- Give the team a register for issues, contract locations, dependencies, missing facts, legal sources and questions for management. Distinguish commercial positions from legal requirements. Keep human source confirmation attributable.
- Give an independent reviewer only the approved neutral brief, original files and allowed sources. Compare their submitted findings with the author's assessment. Require an authorized person to decide material issues (D2), individually or as an explicitly confirmed set.
- Track edits against decisions in both directions. Require a different person to check each affected location and account for every substantive change. Returning users see the blocking location, responsible person and next action.
- Separate internal risk reporting from the external package. Check the selected files and audience, obtain human approval of the exact package and recipients (D3), then record actual dispatch separately. Preserve discrepancies if someone sends different files outside the application.

The first release covers standard commercial contracts through the first recorded send. Staff edit in Word and return the revised file. No AI processing, automatic email, filings, signing, negotiation rounds or post-signature administration are included. Approval applies to actions inside MatterControl. The product cannot prevent an independent email client from sending a file.

## Capabilities

### New Capabilities

- `legal-assignment-intake` — PL01–PL05. Split requests, complete the nine-part intake, record data restrictions, approve the brief and identify original and working versions.
- `contract-issue-register` — PL06–PL09. Map clauses and annexes, classify issues, verify sources at the reference date and route questions.
- `independent-contract-review` — PL10–PL11. Restrict the reviewer's inputs, record loss of independence and compare the two assessments after submission.
- `contract-issue-decisions` — PL12–PL13. Capture accountable decisions, exceptions, reasons and locations. Refuse the entire selected set if it has changed.
- `contract-revision-checks` — PL14–PL16 and PL21. Reconcile changes with decisions, invalidate affected checks, preserve history and resume at the outstanding step.
- `contract-dispatch` — PL17–PL20. Prepare an internal summary, check the intended audience, approve the package and record what was actually sent.

### Modified Capabilities

None. This is the first OpenSpec change in this repository. Existing Matter, Requirement, Action, Proof, Filing and Status Brief behavior remains in force.

## Impact

- **Product scope.** MC-BA-LEGAL-02 uses PL01–PL21 as the contract pilot backlog. It draws narrowly on legal sources, questions, structured decisions and reporting in the [product priority baseline](../../../docs/requirements/p0-p1-p2-priorities.md). It leaves the existing twenty product P0 capabilities and their acceptance criteria intact.
- **Software and data.** Extend the Go product API, PostgreSQL storage, in-memory test adapter, Next.js Matter screens and shared API contract. Preserve existing records, version history, permissions and retries. Reuse the document store. Keep completed work, accepted proof, approved packages and recorded dispatch independent under the [business rules](../../../docs/requirements/business-rules.md).
- **Validation.** With synthetic lease files, leave the old date in annex 2, row 4. Approval must stop and identify that location. Correct both locations, obtain independent confirmation and approve for recipient B. Switching to C must invalidate that approval. Recording the actual send to B once must leave the exact files retrievable even after later edits.
- **Release boundary.** Test access isolation, unreadable files, concurrent decisions, duplicate submissions and recovery before a pilot. Production deployment requires a separate release decision.

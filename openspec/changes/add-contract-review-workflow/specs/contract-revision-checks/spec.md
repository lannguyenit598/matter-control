## ADDED Requirements

### Requirement: PL14 Link revised content to decisions

The system SHALL preserve the previous and revised Word versions, tracked insertions, deletions, comments and editor attribution. Staff SHALL identify each meaningful change and link it to a live decision, record formatting-only corrections separately and raise a new issue for added meaning. A color or strike-through alone does not establish a tracked change.

#### Scenario: Unapproved deadline (T10)

- **WHEN** a revision corrects the annex but adds a time limit not covered by a decision
- **THEN** the new time limit is identified as unresolved and requires a decision before the revision can pass

#### Scenario: Missing change history (N02)

- **WHEN** a revised counterparty contract contains only visual markup with no trackable revisions
- **THEN** the check flags the missing revision evidence and staff cannot treat the markup as a verified redline

### Requirement: PL15 Verify changes in both directions

A checker SHALL compare the before and after files and the decision list. Every applicable decision must be checked at every affected location and every substantive change must have a decision. The checker SHALL be distinct from the actual editor, regardless of uploader. Existing proof designation and independence rules still apply when evaluating proof. A and B checks require an attributable human. Two unsuccessful rounds for the same issue require escalation.

#### Scenario: Missed annex (T09)

- **WHEN** clause 5 uses the handover date but annex 2 row 4 still uses the signing date
- **THEN** the check identifies annex 2 row 4, preserves the decision, returns the issue to decided for correction, records why and prevents dispatch

#### Scenario: Editor differs from uploader (N06)

- **WHEN** A edits the contract, B uploads it and A attempts to certify the amendment
- **THEN** A is refused, and absent reliable editor attribution the check remains pending

#### Scenario: Repeated failure (T10)

- **WHEN** the second check on the unresolved discrepancy fails
- **THEN** the workflow requests an escalation owner and due date, retains both outcomes and keeps external approval blocked

### Requirement: PL16 Invalidate only supported checks

The system SHALL preserve historical results and remove current reliance on checks affected by a changed version, location, decision, source or dependency. Uncertain impact SHALL require checking the full package. Prior fixed-version evidence remains attributable to the exact version it covered.

#### Scenario: New annex after verification (T11)

- **WHEN** a checked annex is replaced and the prior internal summary remains attached
- **THEN** the old summary and affected checks cannot support the new package, and staff can inspect the earlier version and checker

#### Scenario: Uncertain impact (N06)

- **WHEN** a new file changes numbering so affected locations cannot be matched with confidence
- **THEN** the whole package needs review and the system identifies the mapping problem

### Requirement: PL21 Resume from recorded work

The system SHALL show the current step among intake, drafting, independent review, decisions, revision checking and dispatch. It SHALL name the precise outstanding action, its responsible person or missing assignment, and a link to the permitted location. Resuming is read-only and respects revocation.

#### Scenario: Handover after a failed check (T09, N06)

- **WHEN** a newly assigned colleague opens the lease after a failed annex check
- **THEN** they see step five, the editor, the missing change and its location without reading prior chat or changing state

#### Scenario: After approval

- **WHEN** a package was approved but has no dispatch record
- **THEN** the next step is to record actual dispatch, with no suggestion that the files were already sent

## ADDED Requirements

### Requirement: PL17 Prepare a version-specific internal risk summary

The system SHALL prepare a restricted internal A/B summary tied to the exact contract revision and annex set. Include rationale and outstanding escalations and exclude rejected issues. Do not expose strategy, internal summaries or internal-only comments in an external package.

#### Scenario: Inconsistent summary (T11, N07)

- **WHEN** a user selects a summary for v0.2 with the Word file for v0.3
- **THEN** the mismatch is reported and the user must refresh the summary and recheck affected content

#### Scenario: Internal and external recipients

- **WHEN** a manager inspects the open issues while the external package is being prepared
- **THEN** only authorized staff can read the internal summary and it cannot be included in the external package

### Requirement: PL18 Check every file for the selected audience

The system SHALL distinguish unchecked, blocked and eligible for approval. It SHALL report the file, location, reason, owner and remedy for each obstacle. External approval requires D1, independent review, resolved material issues and management questions, applicable source checks, verified locations, consistent versions, readable files and attributed visual checks of pages, names and annexes. The system SHALL disclose uninspected content and require permitted manual checks of readable unsupported formats. No manual override permits an unreadable file.

#### Scenario: Internal comment and personal data signal (T12)

- **WHEN** a Word comment contains [NB] and another passage contains a twelve-digit sequence
- **THEN** the comment blocks external approval and the number is flagged for human assessment without presuming it is an identity number

#### Scenario: Broken or unsupported files (T13, N02)

- **WHEN** a corrupt Word file and a readable spreadsheet lacking manual confirmation are attached
- **THEN** the file failure and missing confirmation are reported separately, and confirming the spreadsheet cannot clear the broken Word file

#### Scenario: Unconfirmed facts

- **WHEN** a factual placeholder affects a conclusion or an administrative placeholder [●] remains in a negotiation draft
- **THEN** the factual gap blocks dispatch and the administrative placeholder produces a visible warning for negotiation

#### Scenario: Pending management decision (T04)

- **WHEN** staff request authorized internal clarification about 2.1a
- **THEN** they can present the question internally without obtaining permission for external dispatch

### Requirement: PL19 Approve the exact package at D3

Eligibility SHALL enable an authorized human to approve the exact audience, recipient set, purpose and file versions. The system SHALL recheck current authority and dependencies before relying on approval. A relevant change invalidates the earlier approval for the changed package. Passing checks cannot itself approve, send or sign.

#### Scenario: Recipient change (T15)

- **WHEN** a package approved for B is addressed to C
- **THEN** the application refuses the earlier approval and requires a new check and decision for C

#### Scenario: File or authority changes (T06, N07)

- **WHEN** an annex is changed, a relied-on decision is superseded or the approver loses authority before dispatch
- **THEN** the prior approval remains in history but cannot authorize dispatch under the new conditions

#### Scenario: Approval alone (T14)

- **WHEN** all checks pass and the named approver approves the package for B
- **THEN** the system records D3 separately and there is no send event

### Requirement: PL20 Record actual dispatch and exceptions

The system SHALL allow an authorized human to record the actual channel, recipient, dispatch time, evidence and exact sent versions after dispatch outside the product. Capture the recorder, recording time and linked approval. Preserve the historical package and separate any discrepancy from authorized dispatch. The product SHALL never send email, sign or file on the user's behalf.

#### Scenario: Record once and retrieve later (T14, N08)

- **WHEN** a user records the approved send to B twice with the same key and payload and later promotes a new revision
- **THEN** one send event exists and the recorded files and linked decisions still resolve to the earlier package

#### Scenario: Incorrect real-world send (T15)

- **WHEN** a user reports an actual send to C when approval was for B
- **THEN** the system records the discrepancy and flags follow-up without retroactive approval or relabeling the send as authorized

#### Scenario: Restore the record (N09)

- **WHEN** an isolated restore lacks one historical attachment
- **THEN** the package cannot be reported as intact and the missing attachment is identified for recovery

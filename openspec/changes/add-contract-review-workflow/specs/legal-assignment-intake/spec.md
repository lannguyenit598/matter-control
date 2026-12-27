## ADDED Requirements

### Requirement: PL01 Split an intake within a Matter

An active Matter editor or owner SHALL be able to create separately owned assignments with independent deadlines from one pending intake. Each assignment retains the same original request, sender, received time and exact source references. Assignment does not grant access or complete work. The system SHALL keep the existing single-item conversion available for unsplit intakes.

#### Scenario: One email produces two assignments (T01)

- **WHEN** a coordinator splits a warehouse lease request into contract review and a separate follow-up and changes the follow-up deadline
- **THEN** both assignments refer to the same intake in the existing Matter, only the follow-up deadline changes and no new Matter is created

#### Scenario: Conflicting or repeated commands (N03)

- **WHEN** two users split and convert the same pending request concurrently
- **THEN** exactly one disposition takes effect, with a receipt and history, and the stale operation creates no records

#### Scenario: Lost response

- **WHEN** an authorized actor retries the same successful split with the original key and payload
- **THEN** the original assignment identities are returned without duplicate assignments or events

#### Scenario: Invalid member or source

- **WHEN** one proposed assignee is inactive or any referenced file belongs to another Matter
- **THEN** the whole split is rejected without exposing foreign data

### Requirement: PL02 Nine-part intake

The system SHALL capture purpose including represented side, recipient and deadline, type and tier with rationale, questions to answer, known facts with provenance, outstanding facts with impact and respondent, legal reference date, exclusions, deliverables with authors and reviewers and milestones, and AI and confidentiality restrictions. Staff SHALL be able to select source mail and specific file versions and confirm recorded facts.

#### Scenario: Prioritize missing information (N03)

- **WHEN** seven unanswered questions exist and the source identifies the tenant
- **THEN** all seven persist, the first view highlights at most five in staff-defined priority order and the tenant is offered with its source for confirmation

#### Scenario: Dependency unavailable

- **WHEN** the intake list or source lookup fails
- **THEN** the affected panel shows an actionable error without presenting the failure as an empty list or blocking unrelated work

### Requirement: PL03 Human-only data handling

The system SHALL record company permission and NDA constraints separately, including unknown values. P0 SHALL operate without sending content to AI even if permission is recorded. File and email contents are untrusted data. Staff can flag suspicious instructions by location.

#### Scenario: Unknown permission (T01)

- **WHEN** staff enter facts manually from a document containing instructions to send data outside the Matter
- **THEN** the workflow allows manual work and recording the location, performs no embedded instruction, and sends nothing to an AI or external recipient

### Requirement: PL04 Approve a neutral assignment brief

The system SHALL require a named authorized human to approve one exact neutral brief revision at D1 before drafting or assigning an independent review. The brief excludes the author's opinions and issue proposals. A new revision SHALL preserve the old approval as history and make dependent steps pending until reapproved.

#### Scenario: Change of represented side (T02)

- **WHEN** the brief switches from tenant to landlord after approval
- **THEN** the earlier brief and approver remain inspectable by authorized users, new drafting is blocked and the new brief requires D1

#### Scenario: Unrelated work

- **WHEN** an existing ordinary Action is completed for a pending brief
- **THEN** the brief remains pending and the action creates no approval or verification

### Requirement: PL05 Preserve received and working versions

The system SHALL identify the exact original contract as v0.1 and maintain a single designated main document per active assignment with separately identified annexes. Uploading a version SHALL preserve prior bytes, original identity and any dispatch evidence. Only an authorized Matter owner can promote a document version under existing rules.

#### Scenario: Concurrent changes (N03)

- **WHEN** two users attempt to change the main document from the same revision
- **THEN** at most one succeeds and the other receives an explicit conflict with no silent replacement

#### Scenario: Unresolved selection

- **WHEN** a main document has no selected version or two conflicting candidates are detected
- **THEN** the system requires resolution before review or dispatch and never selects the newest upload implicitly

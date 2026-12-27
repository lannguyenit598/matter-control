## ADDED Requirements

### Requirement: PL12 Record a human decision for each material issue

After independent review, the system SHALL present prerequisite issues first. An authorized human records keep, revise, add or remove, rationale, alternatives declined, conditions, effective wording where applicable, all affected locations, actor and time at D2. Rejection requires a reason. Escalation requires an open question, respondent and deadline. Dependent work remains blocked on unresolved facts or incompatible decisions.

#### Scenario: Incomplete or inconsistent decision (N05)

- **WHEN** a user tries to revise clause 5 without listing the known rent reference in annex 2 or submits conflicting terms across clusters
- **THEN** the system identifies the outstanding location or conflict and does not release the affected change for editing

#### Scenario: Keep or reject (N05)

- **WHEN** the decision is to keep an existing provision or reject the proposed issue
- **THEN** keeping requires a check against the actual wording without a fictitious edit, and rejection can close the issue only with an attributed reason

#### Scenario: Independent part can proceed

- **WHEN** a decision in a separate cluster is ready and an unrelated issue awaits a manager
- **THEN** staff can edit the independent part while external dispatch remains blocked

#### Scenario: Material change after decision

- **WHEN** new evidence changes an assumption behind a settled issue
- **THEN** staff record the reason and affected issue, preserve the earlier decision and return that issue to consideration without reopening unrelated work

### Requirement: PL13 Confirm a bounded decision set

The system SHALL display the exact proposed set, exceptions, deferred rows, reasons and final terms before a human confirms D2 as a group. It SHALL recheck permission, selected revisions, dependencies and exclusions before applying the set atomically. Each selected issue retains an individual decision linked to the group. No bulk confirmation grants proof, promotes documents or approves dispatch.

#### Scenario: Except one issue (T07)

- **WHEN** a user selects all except 3.1 while 4.1 lacks facts
- **THEN** the preview omits both from the decision set, explains each omission and confirmation records only eligible rows with a recap of each A decision

#### Scenario: Intervening edit (T08)

- **WHEN** an included issue changes after preview or authority lapses
- **THEN** the whole set is rejected, no decision is recorded and a fresh preview is required

#### Scenario: Duplicate submission (T08)

- **WHEN** the same authorized user resubmits the accepted set with the same operation key and payload after losing the response
- **THEN** the original outcome is returned with no duplicate decision or history entry

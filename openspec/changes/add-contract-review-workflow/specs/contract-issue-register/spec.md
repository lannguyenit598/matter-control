## ADDED Requirements

### Requirement: PL06 Map contractual dependencies

The system SHALL associate transaction steps with specific clauses, annexes, milestones and required evidence. Staff can record missing steps, missing references and prerequisites concerning contract form or authority. A blocking prerequisite SHALL appear before dependent edits.

#### Scenario: Missing annex (T03)

- **WHEN** clause 5 refers to an absent annex 2
- **THEN** the register identifies the missing annex and responsible person, blocks dependent work and leaves the received version unchanged

### Requirement: PL07 Classify and group issues

Each issue SHALL have a stable identity, display number, cluster, affected locations, consequence, proposed treatment and decision question. A changes whether to proceed, B changes an obligation, deadline or procedure, and C changes words without changing meaning. An A proposal SHALL include desired wording, minimum acceptable terms and a conditional alternative.

#### Scenario: High concentration of A issues (N04)

- **WHEN** two of five active issues are A
- **THEN** the system suggests reviewing the classification without changing any level

#### Scenario: Renumber an issue

- **WHEN** staff move an issue to another cluster
- **THEN** source links, decisions and prior locations still resolve to the same issue

#### Scenario: Material change in a wording batch

- **WHEN** a proposed C edit introduces a new deadline
- **THEN** it cannot be approved as wording alone and must be reconsidered as a substantive issue

### Requirement: PL08 Attribute legal sources

The system SHALL distinguish primary and supporting legal authorities from commercial positions. Record citation, provision, access location and date, applicability at the reference date, amendments or transition, and confidence. S0 is unopened, S1 records examination of the text and S2 records personal confirmation by an authorized human with date. For standard contracts every relied-on legal source SHALL reach at least S1 and each A issue's decisive authority SHALL reach S2 before external approval.

#### Scenario: Imported confirmation (T03)

- **WHEN** a spreadsheet labels the decisive authority S2 but no authorized person confirmed it
- **THEN** the label grants no confirmation and external approval identifies the unmet source check

#### Scenario: Reference date changes (N04)

- **WHEN** an approved reference date changes
- **THEN** the system retains the earlier check as history and requires the affected authorities to be reconsidered

#### Scenario: Commercial allocation

- **WHEN** a reviewer documents a purely commercial rent threshold and the reason no law is relied on
- **THEN** the issue remains a commercial decision with no fabricated authority and no automatic acceptance

### Requirement: PL09 Route unanswered questions

The system SHALL distinguish factual questions from requests for management decisions and record issue, recipient, due date, impact and answer. Unanswered material facts block dependent conclusions. Staff can send a question for internal consideration without approving external dispatch.

#### Scenario: Pending management response (T04)

- **WHEN** the wording for issue 2.1 is agreed but question 2.1a remains outstanding
- **THEN** authorized internal staff can inspect the question, the agreed wording remains recorded and external approval is blocked

#### Scenario: Answer received (N04)

- **WHEN** management replies to 2.1a
- **THEN** the answer is attributed and linked, the affected decision is re-evaluated and no check or approval is granted automatically

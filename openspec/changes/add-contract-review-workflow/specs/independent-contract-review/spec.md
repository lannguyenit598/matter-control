## ADDED Requirements

### Requirement: PL10 Restrict the independent review

The system SHALL limit an independent reviewer to the approved neutral brief, referenced originals, allowed sources and their own submission until it is submitted. Server authorization SHALL apply to direct reads, search, counts, history, notifications, exports, downloads and writes. No assignment alone grants Matter access. The author or a person with known prior exposure to the draft cannot supply the independent result.

#### Scenario: Only the assigned inputs (T05, N01)

- **WHEN** an eligible reviewer opens the package or follows another link for the draft
- **THEN** the reviewer sees only assigned inputs and cannot obtain excluded text, filenames, counts or hints about the excluded material

#### Scenario: Conflicting access (N01)

- **WHEN** the proposed reviewer already saw the author's draft or the system cannot isolate their access
- **THEN** the assignment cannot count as independent and a coordinator is asked to select another eligible reviewer

#### Scenario: Access revoked (T06)

- **WHEN** membership is revoked while the reviewer has a page open
- **THEN** subsequent reads, downloads and submission are refused, the client clears protected views upon denial and no submission event is created

### Requirement: PL11 Compare independently submitted assessments

The system SHALL preserve the two original positions and withhold comparison until the independent response is submitted. Staff SHALL classify matches as reviewer-only, author-only, agreement or disagreement and retain both rationales. Material disagreement requires a human A or B decision.

#### Scenario: Submit findings (T05, N05)

- **WHEN** the reviewer submits a new issue, misses one author issue, agrees on a third and disputes a fourth
- **THEN** the coordinator can see all four groups, add the new issue once, recheck the author-only issue, keep source checks on the agreed issue and refer the disputed issue to D2

#### Scenario: No premature disclosure

- **WHEN** the reviewer has saved a draft but has not submitted it
- **THEN** the comparison remains unavailable, and the draft cannot satisfy the independent review requirement

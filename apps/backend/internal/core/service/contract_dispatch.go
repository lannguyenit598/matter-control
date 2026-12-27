package service

import (
	"context"
	"slices"
	"strings"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

// Read immutable bytes outside the write transaction. The locked command checks the
// same version IDs, hashes, approvals and assignment revision before relying on them.
func (s *Intakes) checkObjects(ctx context.Context, c port.AssignmentCmd) ([]string, error) {
	if !c.Dispatch.ValidEnvelope() || len(c.Dispatch.Files) > 24 {
		return nil, rejected("invalid-envelope", "supply exact recipients, files and purpose")
	}
	versions, err := s.AssignmentSources(ctx, port.ListIntakeQuery{ActorID: c.ActorID, MatterID: c.MatterID})
	if err != nil {
		return nil, err
	}
	hashes := []string{}
	seen := map[string]bool{}
	for _, id := range c.Dispatch.Files {
		n := slices.IndexFunc(versions, func(v matter.DocumentVersion) bool { return v.ID.String() == id })
		if n < 0 || seen[id] {
			return nil, rejected("invalid-file", "select each version exactly once")
		}
		seen[id] = true
		if _, err := s.contractBytes(ctx, matter.MatterID(c.MatterID), versions[n]); err != nil {
			return nil, rejected("missing-content", "restore the missing or damaged file before proceeding")
		}
		hashes = append(hashes, versions[n].SHA256)
	}
	return hashes, nil
}
func prepareDispatch(ctx context.Context, env *workEnv, c port.AssignmentCmd, a matter.LegalAssignment, r *matter.AssignmentRevision, hashes []string) error {
	var check matter.AssignmentRevision
	for _, row := range a.History {
		if row.Operation == "sent" || row.Operation == "discrepancy" {
			return rejected("already-sent", "a first send is already recorded")
		}
		if row.Operation == "verify" {
			check = row
		}
	}
	if check.Revision == 0 {
		return rejected("verification-required", "verify the selected versions first")
	}
	d := c.Dispatch.Clone()
	d.Hashes = hashes
	d.CheckRevision = check.Revision
	if c.Operation == "sent" || c.Operation == "discrepancy" {
		if strings.TrimSpace(d.Channel) == "" || len(d.Channel) > 100 {
			return rejected("missing-channel", "record the actual dispatch channel")
		}
		if d.SentAt.IsZero() || d.SentAt.After(env.tCmd) || strings.TrimSpace(d.Reason) == "" {
			return rejected("missing-evidence", "record time and evidence of actual delivery")
		}
		if c.Operation == "discrepancy" {
			r.Dispatch = d
			return nil
		}
	}
	if err := requireD2(ctx, env, a); err != nil {
		return err
	}
	for _, row := range a.History {
		if row.Revision > check.Revision && row.Operation != "preflight" && row.Operation != "approve-dispatch" {
			return rejected("stale-check", "changed inputs need fresh verification")
		}
	}
	current, err := appointmentCurrent(ctx, env.tx, env.header, check.Check.Checker)
	if err != nil {
		return err
	}
	if !current || !check.Check.Passed {
		return rejected("verification-required", "a current independent check is required")
	}
	switch c.Operation {
	case "preflight":
		if strings.TrimSpace(d.Summary) == "" {
			return rejected("summary-required", "record an internal risk summary")
		}
		d.Summary = a.RiskSummary(d.Summary)
		d.EligibleForApproval = d.Eligible(check.Check.Files)
	case "approve-dispatch", "sent":
		prior := a.Dispatch
		if !prior.EligibleForApproval || !prior.SameEnvelope(d) || !slices.Equal(prior.Hashes, hashes) || !prior.Eligible(check.Check.Files) {
			return rejected("package-changed", "repeat preflight for the exact package")
		}
		if c.Operation == "approve-dispatch" {
			if a.Operation != "preflight" || env.role != matter.MatterRoleOwner {
				return port.ErrForbidden
			}
			owner, ok, err := assignmentMember(ctx, env.tx, env.header, c.ActorID)
			if err != nil {
				return err
			}
			if !ok {
				return port.ErrForbidden
			}
			d = prior.Clone()
			d.Approver = owner
		} else {
			if a.Operation != "approve-dispatch" {
				return rejected("d3-required", "obtain D3 before recording authorized dispatch")
			}
			valid, err := appointmentCurrent(ctx, env.tx, env.header, prior.Approver)
			if err != nil {
				return err
			}
			if !valid {
				return rejected("stale-owner", "D3 authority changed")
			}
			if d.SentAt.Before(a.At) {
				return rejected("sent-before-approval", "record a discrepancy for a send before D3")
			}
			d.ApprovalRevision = a.Revision
			d.Approver = prior.Approver
		}
	}
	r.Dispatch = d
	return nil
}

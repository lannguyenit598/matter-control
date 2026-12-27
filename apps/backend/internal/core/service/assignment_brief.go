package service

import (
	"context"
	"slices"
	"strings"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/policy"
	"leonx.me/matter-control/internal/core/port"
)

type membershipReader interface {
	WorkspaceMembership(context.Context, matter.WorkspaceID, matter.ActorID) (matter.WorkspaceMembership, error)
	MatterMembership(context.Context, matter.MatterID, matter.ActorID) (matter.MatterMembership, error)
}

func assignmentMember(ctx context.Context, s membershipReader, h matter.MatterHeader, id string) (matter.Appointment, bool, error) {
	actor, err := matter.NewActorID(id)
	if err != nil {
		return matter.Appointment{}, false, nil
	}
	ws, we := s.WorkspaceMembership(ctx, h.WorkspaceID, actor)
	mm, me := s.MatterMembership(ctx, h.MatterID, actor)
	access, err := accessFrom(ws, we, mm, me)
	return matter.Appointment{Delegate: id, WorkspaceRevision: ws.Revision, MembershipRevision: mm.Revision}, policy.DecideCreateRequirement(access).Allowed, err
}
func appointmentCurrent(ctx context.Context, s membershipReader, h matter.MatterHeader, a matter.Appointment) (bool, error) {
	now, ok, err := assignmentMember(ctx, s, h, a.Delegate)
	return ok && now.WorkspaceRevision == a.WorkspaceRevision && now.MembershipRevision == a.MembershipRevision, err
}
func validateAssignmentPlan(ctx context.Context, env *workEnv, p matter.AssignmentPlan) error {
	_, ok, err := assignmentMember(ctx, env.tx, env.header, p.Owner)
	if err != nil {
		return err
	}
	if !ok || !p.Valid() {
		return rejected("invalid-plan", "provide a title, active owner or editor, and deadline")
	}
	return nil
}
func validFileRoles(b matter.NeutralBrief, docs map[string]string, sources []string, original string) bool {
	if original != "" && original != b.Original || !slices.Contains(sources, b.Original) || docs[b.Main] == "" || docs[b.Main] != docs[b.Original] {
		return false
	}
	used := map[string]bool{docs[b.Main]: true}
	for _, id := range b.Annexes {
		d := docs[id]
		if d == "" || used[d] {
			return false
		}
		used[d] = true
	}
	return true
}
func (s *Intakes) prepareRevision(ctx context.Context, env *workEnv, tx port.AssignmentTx, c port.AssignmentCmd, a matter.LegalAssignment, r *matter.AssignmentRevision) error {
	switch c.Operation {
	case "issue", "confirm-source", "answer":
		return prepareIssue(ctx, env, c, a, r)
	case "grant", "revoke", "compare":
		return s.prepareReview(ctx, env, tx, c, a, r)
	case "decide":
		return prepareDecisions(ctx, env, c, a, r)
	case "plan":
		if err := validateAssignmentPlan(ctx, env, c.Plan); err != nil {
			return err
		}
		r.Plan = c.Plan
		r.Plan.DueAt = r.Plan.DueAt.UTC()
	case "appoint":
		if (c.Gate != "D1" && c.Gate != "D2") || strings.TrimSpace(c.Reason) == "" || len(c.Reason) > 1000 {
			return rejected("invalid-appointment", "a gate and reason are required")
		}
		if c.Delegate != "" {
			ap, ok, err := assignmentMember(ctx, env.tx, env.header, c.Delegate)
			if err != nil {
				return err
			}
			if !ok {
				return rejected("invalid-delegate", "choose an active owner or editor")
			}
			r.Appointment = ap
		}
		r.Appointment.Gate = c.Gate
		r.Appointment.Reason = c.Reason
	case "brief":
		source, err := loadIntake(ctx, tx, env, a.IntakeID)
		if err != nil {
			return err
		}
		_, graph, err := s.w.loadGraphs(ctx, env)
		if err != nil {
			return err
		}
		docs := map[string]string{}
		for _, v := range graph.Evidence.Versions {
			docs[v.ID.String()] = v.DocumentID.String()
		}
		original := ""
		for _, past := range a.History {
			if past.Operation == "brief" {
				original = past.Brief.Original
				break
			}
		}
		if !c.Brief.Facts.Valid() || !validFileRoles(c.Brief, docs, source.Attachments, original) {
			return rejected("invalid-brief", "check neutral facts, original, main version and annexes")
		}
		r.Brief = c.Brief
	case "approve":
		if a.D1.Appointment.Delegate != c.ActorID {
			return port.ErrForbidden
		}
		current, err := appointmentCurrent(ctx, env.tx, env.header, a.D1.Appointment)
		if err != nil {
			return err
		}
		if !current {
			return port.ErrForbidden
		}
		if a.CurrentBrief.Revision == 0 || a.D1Approved {
			return rejected("brief-not-pending", "a pending brief is required")
		}
		r.BriefRevision = a.CurrentBrief.Revision
		r.AppointmentRevision = a.D1.Revision
	default:
		return port.ErrNotFound
	}
	return nil
}

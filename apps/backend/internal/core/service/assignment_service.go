package service

import (
	"context"
	"fmt"
	"time"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/policy"
	"leonx.me/matter-control/internal/core/port"
)

func assignmentList(ctx context.Context, store port.AssignmentSnapshot, id matter.MatterID) ([]matter.LegalAssignment, error) {
	rows, err := store.AssignmentHistory(ctx, id)
	if err != nil {
		return nil, err
	}
	indexes := map[string]int{}
	list := []matter.LegalAssignment{}
	for _, row := range rows {
		i, ok := indexes[row.ID]
		if !ok {
			i = len(list)
			indexes[row.ID] = i
			list = append(list, matter.LegalAssignment{})
		}
		list[i].Apply(row)
	}
	return list, nil
}
func (s *Intakes) ListAssignments(ctx context.Context, q port.ListIntakeQuery) ([]matter.LegalAssignment, error) {
	var result []matter.LegalAssignment
	err := s.w.readSnapshot(ctx, q.ActorID, q.MatterID, func(snap port.MatterSnapshot, _ matter.WorkGraph, _ time.Time, _ int64) error {
		m := matter.MatterID(q.MatterID)
		role, err := snap.MatterMembership(ctx, m, matter.ActorID(q.ActorID))
		if err != nil {
			return err
		}
		if role.Role != matter.MatterRoleOwner && role.Role != matter.MatterRoleEditor {
			return port.ErrForbidden
		}
		store, ok := snap.(port.AssignmentSnapshot)
		if !ok {
			return fmt.Errorf("missing assignment store")
		}
		result, err = assignmentList(ctx, store, m)
		if err != nil {
			return err
		}
		header, err := snap.MatterHeader(ctx, m)
		if err != nil {
			return err
		}
		for i := range result {
			a := &result[i]
			a.AuthorityCurrent = true
			if a.D1Approved {
				a.D1Approved, err = appointmentCurrent(ctx, snap, header, a.D1.Appointment)
				if err != nil {
					return err
				}
			}
			if a.Round.Current {
				rev, allowed, err := reviewerAccess(ctx, snap, header, matter.ActorID(a.Round.Reviewer))
				if err != nil {
					return err
				}
				a.Round.Current = a.D1Approved && allowed && rev == a.Round.WorkspaceRevision
			}
			if a.Operation == "verify" || a.Operation == "preflight" || a.Operation == "approve-dispatch" {
				pins := []matter.Appointment{a.D2.Appointment}
				for n := len(a.History) - 1; n >= 0; n-- {
					if a.History[n].Operation == "verify" {
						pins = append(pins, a.History[n].Check.Checker)
						break
					}
				}
				if a.Operation == "approve-dispatch" {
					pins = append(pins, a.Dispatch.Approver)
				}
				a.AuthorityCurrent = a.D1Approved
				for _, ap := range pins {
					valid, err := appointmentCurrent(ctx, snap, header, ap)
					if err != nil {
						return err
					}
					a.AuthorityCurrent = a.AuthorityCurrent && valid
				}
			}
		}
		return nil
	})
	return result, err
}

func (s *Intakes) ChangeAssignment(ctx context.Context, c port.AssignmentCmd) (matter.CreatedResult, error) {
	actor, key, hash, err := parseReceiptInputs(c.ActorID, c.IdempotencyKey, c.RequestHash)
	if err != nil {
		return matter.CreatedResult{}, err
	}
	var files []matter.CheckedFile
	var hashes []string
	var scanErr error
	switch c.Operation {
	case "inspect":
		files, scanErr = s.inspectPairs(ctx, c)
	case "preflight", "approve-dispatch", "sent", "discrepancy":
		hashes, scanErr = s.checkObjects(ctx, c)
	}
	var out matter.CreatedResult
	err = s.w.execute(ctx, c.ActorID, c.MatterID, "CHANGE_ASSIGNMENT", policy.DecideCreateRequirement, func(env *workEnv) error {
		tx, ok := env.tx.(port.AssignmentTx)
		if !ok {
			return fmt.Errorf("missing assignment transaction")
		}
		if (c.Operation == "appoint" || c.Operation == "grant" || c.Operation == "revoke" || c.Operation == "approve-dispatch") && env.role != matter.MatterRoleOwner {
			return port.ErrForbidden
		}
		// Appointment-bound operations also reauthorize receipt reads after revocation.
		if c.Operation == "decide" || c.Operation == "approve" {
			list, err := assignmentList(ctx, tx, env.header.MatterID)
			if err != nil {
				return err
			}
			found := false
			for _, a := range list {
				if a.ID != c.AssignmentID {
					continue
				}
				found = true
				ap := a.D1.Appointment
				if c.Operation == "decide" {
					ap = a.D2.Appointment
				}
				current, err := appointmentCurrent(ctx, env.tx, env.header, ap)
				if err != nil {
					return err
				}
				if !current || ap.Delegate != c.ActorID {
					return port.ErrForbidden
				}
			}
			if !found {
				return port.ErrNotFound
			}
		}
		var receiptErr error
		out, receiptErr = s.w.createdReceipt(ctx, env, actor, key, hash, func() (matter.CreatedResult, error) {
			if c.ExpectedRevision == 0 {
				return matter.CreatedResult{}, port.ErrPreconditionRequired
			}
			if c.Operation == "split" {
				return splitIntake(ctx, env, tx, c)
			}
			list, err := assignmentList(ctx, tx, env.header.MatterID)
			if err != nil {
				return matter.CreatedResult{}, err
			}
			for _, a := range list {
				if a.ID != c.AssignmentID {
					continue
				}
				if a.Revision != c.ExpectedRevision {
					return matter.CreatedResult{}, port.ErrPreconditionFailed
				}
				row := matter.AssignmentRevision{ID: a.ID, SplitID: a.SplitID, MatterID: a.MatterID, IntakeID: a.IntakeID, Revision: a.Revision + 1, Operation: c.Operation, Actor: c.ActorID, At: env.tCmd, Plan: a.Plan}
				if a.Operation == "sent" || a.Operation == "discrepancy" {
					return matter.CreatedResult{}, rejected("already-sent", "first send already recorded")
				}
				if scanErr != nil {
					return matter.CreatedResult{}, scanErr
				}
				switch c.Operation {
				case "inspect":
					err = checkInspection(ctx, env, a, &row, files)
				case "verify":
					err = verifyCheck(ctx, env, a, &row, c.Report)
				case "preflight", "approve-dispatch", "sent", "discrepancy":
					err = prepareDispatch(ctx, env, c, a, &row, hashes)
				default:
					err = s.prepareRevision(ctx, env, tx, c, a, &row)
				}
				if err != nil {
					return matter.CreatedResult{}, err
				}
				if err := tx.AppendAssignment(ctx, row); err != nil {
					return matter.CreatedResult{}, err
				}
				return assignmentEvent(ctx, env, a.ID, c.Operation, row.Revision)
			}
			return matter.CreatedResult{}, port.ErrNotFound
		})
		return receiptErr
	})
	return out, err
}
func assignmentEvent(ctx context.Context, env *workEnv, id, op string, rev int64) (matter.CreatedResult, error) {
	kind := "LEGAL_ASSIGNMENT"
	if op == "split" {
		kind = "LEGAL_SPLIT"
	}
	seq, err := env.emit(ctx, "assignment."+op, kind, id, "", nil, map[string]int64{"revision": rev}, nil)
	return matter.CreatedResult{ID: id, Kind: kind, Seq: seq}, err
}
func splitIntake(ctx context.Context, env *workEnv, tx port.AssignmentTx, c port.AssignmentCmd) (matter.CreatedResult, error) {
	var zero matter.CreatedResult
	r, err := loadIntake(ctx, tx, env, c.IntakeID)
	if err != nil {
		return zero, err
	}
	if r.Revision != c.ExpectedRevision {
		return zero, port.ErrPreconditionFailed
	}
	if r.Status != matter.IntakePending || len(c.Assignments) < 1 || len(c.Assignments) > 30 {
		return zero, rejected("invalid-split", "choose a pending intake and 1 to 30 assignments")
	}
	for _, plan := range c.Assignments {
		if err := validateAssignmentPlan(ctx, env, plan); err != nil {
			return zero, err
		}
	}
	split := env.ids.NewRecordID()
	if err := tx.InsertSplit(ctx, c.MatterID, split, c.IntakeID); err != nil {
		return zero, err
	}
	for _, plan := range c.Assignments {
		plan.DueAt = plan.DueAt.UTC()
		row := matter.AssignmentRevision{ID: env.ids.NewRecordID(), SplitID: split, IntakeID: c.IntakeID, MatterID: c.MatterID, Revision: 1, Operation: "split", Actor: c.ActorID, At: env.tCmd, Plan: plan}
		if err := tx.AppendAssignment(ctx, row); err != nil {
			return zero, err
		}
	}
	r.Status, r.TriagedAt, r.TriagedBy = matter.IntakeConverted, &env.tCmd, &env.actor
	if err := tx.SaveIntakeRecord(ctx, r, r.Revision); err != nil {
		return zero, err
	}
	return assignmentEvent(ctx, env, split, "split", 1)
}

func (s *Intakes) AssignmentSources(ctx context.Context, q port.ListIntakeQuery) ([]matter.DocumentVersion, error) {
	var out []matter.DocumentVersion
	err := s.w.readSnapshot(ctx, q.ActorID, q.MatterID, func(snap port.MatterSnapshot, g matter.WorkGraph, _ time.Time, _ int64) error {
		mm, err := snap.MatterMembership(ctx, matter.MatterID(q.MatterID), matter.ActorID(q.ActorID))
		if err != nil {
			return err
		}
		if mm.Role != matter.MatterRoleOwner && mm.Role != matter.MatterRoleEditor {
			return port.ErrForbidden
		}
		out = g.Evidence.Versions
		return nil
	})
	return out, err
}

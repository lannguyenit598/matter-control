package service

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/policy"
	"leonx.me/matter-control/internal/core/port"
)

func reviewerAccess(ctx context.Context, s membershipReader, h matter.MatterHeader, actor matter.ActorID) (int64, bool, error) {
	ws, we := s.WorkspaceMembership(ctx, h.WorkspaceID, actor)
	_, me := s.MatterMembership(ctx, h.MatterID, actor)
	if we != nil && !errors.Is(we, port.ErrNotFound) {
		return 0, false, we
	}
	if me != nil && !errors.Is(me, port.ErrNotFound) {
		return 0, false, me
	}
	return ws.Revision, we == nil && ws.Status == matter.StatusActive && ws.Revision > 0 && errors.Is(me, port.ErrNotFound), nil
}
func (s *Intakes) prepareReview(ctx context.Context, env *workEnv, tx port.AssignmentTx, c port.AssignmentCmd, a matter.LegalAssignment, r *matter.AssignmentRevision) error {
	p := a.Round
	if c.Operation == "revoke" {
		if p.Status != "grant" || strings.TrimSpace(c.Reason) == "" {
			return rejected("review-not-active", "choose an active grant and give a reason")
		}
		p.Status = "revoke"
		p.Reason = c.Reason
		p.Current = false
		r.Review = p
		return nil
	}
	if err := requireD1(ctx, env, a); err != nil {
		return err
	}
	if c.Operation == "compare" {
		if p.ApprovalRevision != a.Approval.Revision || !a.CompleteComparison(c.Comparisons) {
			return rejected("incomplete-comparison", "link each finding once, register reviewer-only issues and recheck author-only positions")
		}
		p.Status = "compare"
		p.Comparisons = c.Comparisons
		r.Review = p
		return nil
	}
	recipient, err := matter.NewActorID(c.Reviewer)
	if err != nil || !c.Neutral || !c.Independent || strings.TrimSpace(c.Reason) == "" {
		return rejected("review-declaration", "check original files and confirm independence")
	}
	rev, ok, err := reviewerAccess(ctx, env.tx, env.header, recipient)
	if err != nil {
		return err
	}
	for _, past := range a.History {
		if past.Actor == c.Reviewer || past.Review.Reviewer == c.Reviewer && past.Operation == "exposed" {
			ok = false
		}
	}
	if !ok {
		return rejected("review-conflict", "select another independent workspace member")
	}
	b := a.CurrentBrief.Brief
	b.Main = b.Original
	intake, err := loadIntake(ctx, tx, env, a.IntakeID)
	if err != nil {
		return err
	}
	_, graph, err := s.w.loadGraphs(ctx, env)
	if err != nil {
		return err
	}
	inputs := matter.ReviewInputs{SplitID: a.SplitID, IntakeID: a.IntakeID, Brief: b, Plan: a.Plan, Neutral: true, Independent: true, D1: a.D1.Appointment}
	for _, id := range append([]string{b.Original}, b.Annexes...) {
		v, ok := findVersion(graph.Evidence, id)
		if !ok || !slices.Contains(intake.Attachments, id) {
			return rejected("unapproved-file", "only received originals may enter independent review")
		}
		inputs.Files = append(inputs.Files, matter.ReviewFile{ID: id, Filename: v.Filename, Hash: v.SHA256})
	}
	r.Review = matter.ReviewPackage{ID: env.ids.NewRecordID(), MatterID: a.MatterID, AssignmentID: a.ID, Reviewer: c.Reviewer, Reason: c.Reason, Status: "grant", Revision: r.Revision, WorkspaceRevision: rev, ApprovalRevision: a.Approval.Revision, Inputs: inputs, Current: true}
	return nil
}
func authorizeReview(ctx context.Context, s membershipReader, h matter.MatterHeader, actor matter.ActorID, id string) (matter.ReviewPackage, error) {
	var empty matter.ReviewPackage
	store, ok := s.(port.ReviewStore)
	if !ok {
		return empty, port.ErrNotFound
	}
	rev, eligible, err := reviewerAccess(ctx, s, h, actor)
	if err != nil {
		return empty, err
	}
	if !eligible {
		return empty, port.ErrNotFound
	}
	p, err := store.ReviewByID(ctx, id)
	if err != nil {
		return empty, err
	}
	if p.MatterID != h.MatterID.String() || !policy.DecidePackage(policy.ReviewAccess{Actor: actor.String(), GrantedTo: p.Reviewer, WorkspaceActive: eligible, PackageID: p.ID, RequestedPackage: id, Active: p.Status == "grant", WorkspaceRevision: rev, GrantedRevision: p.WorkspaceRevision, InputsCurrent: p.Current && p.Inputs.Neutral, IndependenceConfirmed: p.Inputs.Independent}).Allowed {
		return empty, port.ErrNotFound
	}
	valid, err := appointmentCurrent(ctx, s, h, p.Inputs.D1)
	if err != nil {
		return empty, err
	}
	if !valid {
		return empty, port.ErrNotFound
	}
	return p, nil
}
func (s *EvidenceService) ReadPackage(ctx context.Context, actorID, id string) (matter.ReviewPackage, error) {
	var p matter.ReviewPackage
	actor, err := matter.NewActorID(actorID)
	if err != nil {
		return p, port.ErrNotFound
	}
	if _, err := matter.NewNodeID(id); err != nil {
		return p, port.ErrNotFound
	}
	err = s.w.store.View(ctx, func(snap port.MatterSnapshot) error {
		store, ok := snap.(port.ReviewStore)
		if !ok {
			return port.ErrNotFound
		}
		binding, err := store.ReviewByID(ctx, id)
		if err != nil {
			return err
		}
		if binding.Reviewer != actorID {
			return port.ErrNotFound
		}
		h, err := snap.MatterHeader(ctx, matter.MatterID(binding.MatterID))
		if err != nil {
			return err
		}
		p, err = authorizeReview(ctx, snap, h, actor, id)
		return err
	})
	return p, err
}
func (s *EvidenceService) SubmitPackage(ctx context.Context, c port.ReviewSubmission) (matter.CreatedResult, error) {
	var out matter.CreatedResult
	p, err := s.ReadPackage(ctx, c.ActorID, c.PackageID)
	if err != nil {
		return out, err
	}
	actor, key, hash, err := parseReceiptInputs(c.ActorID, c.IdempotencyKey, c.RequestHash)
	if err != nil {
		return out, err
	}
	err = s.w.executeReview(ctx, actor, p, func(env *workEnv, current matter.ReviewPackage) error {
		if c.ExpectedRevision == 0 {
			return port.ErrPreconditionRequired
		}
		if current.Revision != c.ExpectedRevision {
			return port.ErrPreconditionFailed
		}
		if c.Operation == "submit" {
			if !c.Independent || len(c.Findings) == 0 || len(c.Findings) > 100 {
				return rejected("review-incomplete", "submit attributable findings and confirm independence")
			}
			for _, f := range c.Findings {
				if strings.TrimSpace(f.Location) == "" || strings.TrimSpace(f.Position) == "" || strings.TrimSpace(f.Reason) == "" {
					return rejected("finding-incomplete", "supply a location, position and reason")
				}
			}
			current.Findings = c.Findings
		} else if c.Operation == "exposed" && strings.TrimSpace(c.Reason) != "" {
			current.Reason = c.Reason
		} else {
			return port.ErrNotFound
		}
		tx, ok := env.tx.(port.AssignmentTx)
		if !ok {
			return port.ErrNotFound
		}
		var err error
		out, err = s.w.createdReceipt(ctx, env, actor, key, hash, func() (matter.CreatedResult, error) {
			current.Current = false
			current.Status = c.Operation
			row := matter.AssignmentRevision{SplitID: p.Inputs.SplitID, IntakeID: p.Inputs.IntakeID, ID: p.AssignmentID, MatterID: p.MatterID, Revision: p.Revision + 1, Plan: current.Inputs.Plan, Operation: c.Operation, Actor: c.ActorID, At: env.tCmd, Review: current}
			if err := tx.AppendAssignment(ctx, row); err != nil {
				return matter.CreatedResult{}, err
			}
			seq, err := env.emit(ctx, "review.closed", "REVIEW_PACKAGE", p.ID, "", nil, nil, nil)
			return matter.CreatedResult{ID: p.ID, Kind: "REVIEW_PACKAGE", Seq: seq}, err
		})
		return err
	})
	return out, err
}

type protectedPackageReader struct {
	io.ReadCloser
	authorize func() error
}

func (r *protectedPackageReader) Read(buf []byte) (int, error) {
	if err := r.authorize(); err != nil {
		return 0, err
	}
	n, err := r.ReadCloser.Read(buf)
	if n > 0 {
		if deny := r.authorize(); deny != nil {
			return 0, deny
		}
	}
	return n, err
}
func (s *EvidenceService) OpenPackageFile(ctx context.Context, actor, id, version string) (matter.ReviewFile, io.ReadCloser, error) {
	var empty matter.ReviewFile
	p, err := s.ReadPackage(ctx, actor, id)
	if err != nil {
		return empty, nil, err
	}
	for _, f := range p.Inputs.Files {
		if f.ID == version {
			rc, err := s.objects.Open(ctx, matter.MatterID(p.MatterID), f.Hash)
			if err != nil {
				return empty, nil, err
			}
			authorize := func() error { _, err := s.ReadPackage(ctx, actor, id); return err }
			if err := authorize(); err != nil {
				_ = rc.Close()
				return empty, nil, err
			}
			return f, &protectedPackageReader{rc, authorize}, nil
		}
	}
	return empty, nil, port.ErrNotFound
}

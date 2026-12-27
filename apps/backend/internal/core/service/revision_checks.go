package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

func (s *Intakes) contractBytes(ctx context.Context, m matter.MatterID, v matter.DocumentVersion) ([]byte, error) {
	if s.objects == nil || v.SizeBytes <= 0 || v.SizeBytes > 25<<20 {
		return nil, errContractFile
	}
	rc, err := s.objects.Open(ctx, m, v.SHA256)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	raw, err := io.ReadAll(io.LimitReader(rc, v.SizeBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) != v.SizeBytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != v.SHA256 {
		return nil, errContractFile
	}
	return raw, nil
}
func (s *Intakes) word(ctx context.Context, m matter.MatterID, v matter.DocumentVersion) (ContractInspection, error) {
	sheet := strings.HasSuffix(strings.ToLower(v.Filename), ".xlsx")
	if !sheet && !strings.HasSuffix(strings.ToLower(v.Filename), ".docx") {
		return ContractInspection{}, errContractFile
	}
	data, err := s.contractBytes(ctx, m, v)
	if err != nil {
		return ContractInspection{}, err
	}
	return inspectOffice(ctx, data, sheet)
}
func (s *Intakes) inspectPairs(ctx context.Context, c port.AssignmentCmd) ([]matter.CheckedFile, error) {
	if len(c.Pairs) < 1 || len(c.Pairs) > 24 {
		return nil, rejected("missing-pairs", "choose 1 to 24 file pairs")
	}
	versions, err := s.AssignmentSources(ctx, port.ListIntakeQuery{ActorID: c.ActorID, MatterID: c.MatterID})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	files := []matter.CheckedFile{}
	byID := map[string]matter.DocumentVersion{}
	for _, v := range versions {
		byID[v.ID.String()] = v
	}
	m := matter.MatterID(c.MatterID)
	for _, pair := range c.Pairs {
		before, ok := byID[pair.Before]
		after, found := byID[pair.After]
		if !ok || !found || before.DocumentID != after.DocumentID || after.No < before.No {
			return nil, rejected("invalid-pair", "select ordered versions of one document")
		}
		f := matter.CheckedFile{Before: pair.Before, After: pair.After, Hash: after.SHA256, Editor: pair.Editor}
		old, err1 := s.word(ctx, m, before)
		next, err2 := s.word(ctx, m, after)
		if err1 != nil || err2 != nil {
			f.Unreadable = true
			files = append(files, f)
			continue
		}
		f.Tracked = next.Tracked
		f.Internal = next.Internal
		f.Personal = next.Personal
		f.Unresolved = next.Unresolved
		f.Uninspected = next.Uninspected
		f.Warnings = next.Warnings
		for k, v := range old.Paragraphs {
			if newText, ok := next.Paragraphs[k]; !ok || newText != v {
				f.Differences = append(f.Differences, k)
			}
		}
		for k := range next.Paragraphs {
			if _, ok := old.Paragraphs[k]; !ok {
				f.Differences = append(f.Differences, k)
			}
		}
		slices.Sort(f.Differences)
		files = append(files, f)
	}
	return files, nil
}
func checkInspection(ctx context.Context, env *workEnv, a matter.LegalAssignment, r *matter.AssignmentRevision, files []matter.CheckedFile) error {
	if err := requireD2(ctx, env, a); err != nil {
		return err
	}
	b := a.CurrentBrief.Brief
	expected := append([]string{b.Main}, b.Annexes...)
	if len(files) != len(expected) {
		return rejected("missing-file", "check the main file and every annex")
	}
	check := matter.RevisionCheck{Files: files}
	for _, row := range a.History {
		if row.Operation == "decide" {
			check.DecisionRevision = row.Revision
			check.Failures = 0
		}
		if row.Operation == "verify" && !row.Check.Passed {
			check.Failures++
		}
	}
	decisions := a.CurrentDecisions()
	if check.DecisionRevision == 0 {
		return rejected("missing-decisions", "D2 required")
	}
	edits := map[string]bool{}
	for _, i := range a.Issues() {
		d, ok := decisions[i.ID]
		if !ok || d.Choice == "ESCALATE" || a.IssueBlocked(i) {
			return rejected("issue-pending", "resolve every blocking issue before checking the full set")
		}
		if d.Choice == "REJECT" {
			continue
		}
		for _, loc := range i.Locations {
			check.Required = append(check.Required, matter.CheckedLocation{IssueID: i.ID, Version: loc.Version, Reference: loc.Reference})
			if d.Choice != "KEEP" {
				edits[loc.Version] = true
			}
		}
	}
	for n, f := range files {
		if f.Before != expected[n] {
			return rejected("wrong-source", "compare against the approved main file and annexes in order")
		}
		_, ok, err := assignmentMember(ctx, env.tx, env.header, f.Editor)
		if err != nil {
			return err
		}
		if !ok {
			return rejected("missing-editor", "identify the actual editor for each file")
		}
		if edits[f.Before] && ((!f.Tracked && !slices.Contains(f.Uninspected, "worksheet layout and formulas")) || len(f.Differences) == 0) {
			check.Files[n].Unresolved = append(check.Files[n].Unresolved, "missing-tracked-change")
		}
	}
	r.Check = check
	return nil
}
func verifyCheck(ctx context.Context, env *workEnv, a matter.LegalAssignment, r *matter.AssignmentRevision, report matter.CheckReport) error {
	if err := requireD2(ctx, env, a); err != nil {
		return err
	}
	if a.Operation != "inspect" {
		return rejected("inspection-required", "inspect the current versions first")
	}
	check := a.Check.Clone()
	checker, ok, err := assignmentMember(ctx, env.tx, env.header, env.actor.String())
	if err != nil {
		return err
	}
	if !ok {
		return port.ErrForbidden
	}
	for _, f := range check.Files {
		if f.Editor == env.actor.String() {
			return port.ErrForbidden
		}
	}
	check.Report = report
	check.Checker = checker
	check.Passed = check.Verify(env.actor.String(), report)
	decisions := a.CurrentDecisions()
	for _, loc := range check.Required {
		if decisions[loc.IssueID].Choice == "KEEP" {
			continue
		}
		matched := false
		for _, change := range report.Changes {
			if change.IssueID != loc.IssueID {
				continue
			}
			for _, file := range check.Files {
				if file.Before == loc.Version && file.After == change.File {
					matched = true
				}
			}
		}
		if !matched {
			check.Passed = false
		}
	}
	for _, f := range check.Files {
		if len(f.Unresolved)+len(f.Internal) > 0 {
			check.Passed = false
		}
	}
	if !check.Passed {
		if strings.TrimSpace(report.Reason) == "" {
			return rejected("check-failed", "identify the missing change, unmatched paragraph or inspection failure")
		}
		check.Failures++
		if check.Failures >= 2 {
			_, ok, err := assignmentMember(ctx, env.tx, env.header, report.EscalationOwner)
			if err != nil {
				return err
			}
			if _, err := time.Parse(time.DateOnly, report.DueDate); err != nil || !ok {
				return rejected("escalation-required", "name an escalation owner and due date")
			}
		}
	}
	r.Check = check
	return nil
}

package mattercontrol

import (
	"context"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

func (s *Store) assignmentHistory(m matter.MatterID) ([]matter.AssignmentRevision, error) {
	var rows []matter.AssignmentRevision
	for _, r := range s.assignments {
		if r.MatterID == m.String() {
			rows = append(rows, r.Clone())
		}
	}
	return rows, nil
}
func (s *memSnapshot) AssignmentHistory(_ context.Context, m matter.MatterID) ([]matter.AssignmentRevision, error) {
	return s.state.assignmentHistory(m)
}
func (t *memTx) AssignmentHistory(_ context.Context, m matter.MatterID) ([]matter.AssignmentRevision, error) {
	return t.store.assignmentHistory(m)
}
func (t *memTx) InsertSplit(_ context.Context, m, id, intake string) error {
	for _, r := range t.store.assignments {
		if r.IntakeID == intake || r.SplitID == id {
			return port.ErrPreconditionFailed
		}
	}
	return nil
}
func (t *memTx) AppendAssignment(_ context.Context, r matter.AssignmentRevision) error {
	var last int64
	for _, row := range t.store.assignments {
		if row.ID == r.ID {
			last = row.Revision
		}
	}
	if r.Revision != last+1 {
		return port.ErrPreconditionFailed
	}
	t.store.assignments = append(t.store.assignments, r.Clone())
	return nil
}

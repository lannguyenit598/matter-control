package mattercontrol

import (
	"context"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

func (s *Store) reviewByID(id string) (matter.ReviewPackage, error) {
	var p matter.ReviewPackage
	for _, r := range s.assignments {
		if r.Operation == "grant" && r.Review.ID == id {
			p = r.Review.Clone()
			p.Current = true
		}
		if r.ID == p.AssignmentID && r.Revision > p.Revision {
			p.Current = false
		}
	}
	if p.ID == "" {
		return p, port.ErrNotFound
	}
	return p, nil
}
func (s *memSnapshot) ReviewByID(_ context.Context, id string) (matter.ReviewPackage, error) {
	return s.state.reviewByID(id)
}
func (t *memTx) ReviewByID(_ context.Context, id string) (matter.ReviewPackage, error) {
	return t.store.reviewByID(id)
}

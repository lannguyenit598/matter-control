package productapi

import (
	"time"

	"leonx.me/matter-control/internal/core/domain/matter"
)

type envelopeBody struct {
	Purpose    string   `json:"purpose"`
	Recipients []string `json:"recipients"`
	Files      []string `json:"files"`
}
type preflightBody struct {
	envelopeBody
	Summary          string `json:"summary"`
	Names            bool   `json:"names"`
	Annexes          bool   `json:"annexes"`
	Visual           bool   `json:"visual"`
	PersonalReviewed bool   `json:"personalReviewed"`
	Manual           bool   `json:"manual"`
}
type sendBody struct {
	Channel string `json:"channel"`
	envelopeBody
	Reason string    `json:"reason"`
	SentAt time.Time `json:"sentAt"`
}
type dispatchBody struct {
	Channel          string `json:"channel"`
	ApprovalRevision int64  `json:"approvalRevision"`
	preflightBody
	Eligible      bool      `json:"eligible"`
	CheckRevision int64     `json:"checkRevision"`
	Hashes        []string  `json:"hashes"`
	Reason        string    `json:"reason"`
	SentAt        time.Time `json:"sentAt"`
}

func dispatchDTO(d matter.Dispatch) *dispatchBody {
	if d.CheckRevision == 0 {
		return nil
	}
	return &dispatchBody{Channel: d.Channel, ApprovalRevision: d.ApprovalRevision, preflightBody: preflightBody{envelopeBody: envelopeBody{Purpose: d.Purpose, Recipients: d.Recipients, Files: d.Files}, Summary: d.Summary, Names: d.Names, Annexes: d.Annexes, Visual: d.Visual, PersonalReviewed: d.PersonalReviewed, Manual: d.Manual}, Eligible: d.EligibleForApproval, CheckRevision: d.CheckRevision, Hashes: d.Hashes, Reason: d.Reason, SentAt: d.SentAt}
}

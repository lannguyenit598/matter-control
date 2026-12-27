package port

import (
	"context"

	"leonx.me/matter-control/internal/core/domain/matter"
)

type AssignmentCmd struct {
	Pairs                                                                             []matter.FilePair
	Report                                                                            matter.CheckReport
	Dispatch                                                                          matter.Dispatch
	Decisions                                                                         []matter.Decision
	Reviewer                                                                          string
	Independent, Neutral                                                              bool
	Comparisons                                                                       []matter.Comparison
	Issue                                                                             matter.ContractIssue
	IssueID, Answer                                                                   string
	ActorID, MatterID, IntakeID, AssignmentID, IdempotencyKey, RequestHash, Operation string
	ExpectedRevision                                                                  int64
	Assignments                                                                       []matter.AssignmentPlan
	Plan                                                                              matter.AssignmentPlan
	Brief                                                                             matter.NeutralBrief
	Gate, Delegate, Reason                                                            string
}
type AssignmentSnapshot interface {
	AssignmentHistory(context.Context, matter.MatterID) ([]matter.AssignmentRevision, error)
}
type AssignmentTx interface {
	AssignmentSnapshot
	IntakeTx
	InsertSplit(context.Context, string, string, string) error
	AppendAssignment(context.Context, matter.AssignmentRevision) error
}

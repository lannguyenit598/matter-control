package port

import (
	"context"
	"io"

	"leonx.me/matter-control/internal/core/domain/matter"
)

type ReviewStore interface {
	ReviewByID(context.Context, string) (matter.ReviewPackage, error)
}
type ReviewSubmission struct {
	ActorID, PackageID, Operation, IdempotencyKey, RequestHash, Reason string
	Independent                                                        bool
	Findings                                                           []matter.Finding
	ExpectedRevision                                                   int64
}
type ReviewPackageService interface {
	ReadPackage(context.Context, string, string) (matter.ReviewPackage, error)
	SubmitPackage(context.Context, ReviewSubmission) (matter.CreatedResult, error)
	OpenPackageFile(context.Context, string, string, string) (matter.ReviewFile, io.ReadCloser, error)
}

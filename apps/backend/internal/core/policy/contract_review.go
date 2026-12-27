package policy

// ReviewAccess is evaluated only for a specific package, never for ordinary Matter reads.
type ReviewAccess struct {
	WorkspaceActive, Active, InputsCurrent, IndependenceConfirmed bool
	Exposed, OrdinaryMembershipFound                              bool
	WorkspaceRevision, GrantedRevision                            int64
	PackageID, RequestedPackage, Actor, GrantedTo                 string
}

func DecidePackage(a ReviewAccess) Decision {
	allowed := a.WorkspaceActive && a.Active && a.InputsCurrent && a.IndependenceConfirmed &&
		!a.Exposed && !a.OrdinaryMembershipFound && a.WorkspaceRevision > 0 && a.WorkspaceRevision == a.GrantedRevision &&
		a.PackageID != "" && a.PackageID == a.RequestedPackage && a.Actor != "" && a.Actor == a.GrantedTo
	return Decision{Allowed: allowed, Hidden: !allowed}
}

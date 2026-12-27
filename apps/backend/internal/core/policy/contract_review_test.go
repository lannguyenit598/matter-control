package policy

import "testing"

func TestReviewPackageRequiresIsolatedCurrentGrant(t *testing.T) {
	good := ReviewAccess{WorkspaceActive: true, WorkspaceRevision: 3, GrantedRevision: 3, PackageID: "pkg", RequestedPackage: "pkg", Actor: "reader", GrantedTo: "reader", Active: true, InputsCurrent: true, IndependenceConfirmed: true}
	if !DecidePackage(good).Allowed {
		t.Fatal("expected scoped permission")
	}
	for _, change := range []func(*ReviewAccess){
		func(a *ReviewAccess) { a.Active = false }, func(a *ReviewAccess) { a.WorkspaceActive = false },
		func(a *ReviewAccess) { a.WorkspaceRevision++ }, func(a *ReviewAccess) { a.Actor = "other" },
		func(a *ReviewAccess) { a.PackageID = "other" }, func(a *ReviewAccess) { a.OrdinaryMembershipFound = true },
		func(a *ReviewAccess) { a.Exposed = true }, func(a *ReviewAccess) { a.IndependenceConfirmed = false },
		func(a *ReviewAccess) { a.InputsCurrent = false }, func(a *ReviewAccess) { a.Actor = ""; a.GrantedTo = "" },
	} {
		a := good
		change(&a)
		if d := DecidePackage(a); d.Allowed || !d.Hidden {
			t.Errorf("unsafe grant %+v", a)
		}
	}
}

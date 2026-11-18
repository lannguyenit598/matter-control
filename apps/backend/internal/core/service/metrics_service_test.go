package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"leonx.me/matter-control/internal/adapter/outbound/repotest/mattercontrol"
	"leonx.me/matter-control/internal/adapter/outbound/system"
	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
	"leonx.me/matter-control/internal/core/service"
)

// MC-ZCODE-METRICS-20261117 service tests: authorization (any active workspace member reads,
// strangers are uniformly hidden), the explicit-window discipline and the counter wiring over
// the memory double. The exact percentile SQL is exercised by the postgres adapter tests.

var (
	mOwner    = matter.ActorID(uuid.Must(uuid.NewV7()).String())
	mMember   = matter.ActorID(uuid.Must(uuid.NewV7()).String())
	mStranger = matter.ActorID(uuid.Must(uuid.NewV7()).String())
	mWS       = matter.WorkspaceID(uuid.Must(uuid.NewV7()).String())
	mMatter   = matter.MatterID(uuid.Must(uuid.NewV7()).String())
)

// newMetricsStore builds one memory store seeded with a workspace, its matter and two members.
func newMetricsStore(t *testing.T) (*mattercontrol.Store, *mattercontrol.MemoryWorld) {
	t.Helper()
	n := 0
	clock := func() time.Time {
		n++
		return time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC).Add(time.Duration(n) * time.Second)
	}
	store := mattercontrol.NewMemoryStore(clock)
	world := mattercontrol.NewMemoryWorld(store)
	for _, a := range []matter.ActorID{mOwner, mMember, mStranger} {
		world.AddUser(a)
	}
	world.AddWorkspace(mWS)
	world.SetWorkspaceMembership(mWS, mOwner, matter.WorkspaceRoleOwner, matter.StatusActive)
	world.SetWorkspaceMembership(mWS, mMember, matter.WorkspaceRoleMember, matter.StatusActive)
	world.AddMatter(mMatter, mWS)
	world.SetMatterMembership(mMatter, mOwner, matter.MatterRoleOwner, matter.StatusActive)
	return store, world
}

func TestWorkspaceMetricsAuthorization(t *testing.T) {
	store, _ := newMetricsStore(t)
	svc := service.NewMetricsService(store)
	ctx := context.Background()
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	q := func(actor string) port.WorkspaceMetricsQuery {
		return port.WorkspaceMetricsQuery{ActorID: actor, WorkspaceID: mWS.String(), From: from, Until: until}
	}

	// Any active workspace member reads; a stranger is uniformly hidden.
	for _, actor := range []string{mOwner.String(), mMember.String()} {
		out, err := svc.WorkspaceMetrics(ctx, q(actor))
		if err != nil {
			t.Fatalf("member %s: %v", actor, err)
		}
		if out.VerifiedCriteria != 0 || out.ActionsCompleted != 0 || len(out.EventActivity) != 0 {
			t.Fatalf("an empty workspace must report zero counters: %+v", out)
		}
		if !out.From.Equal(from.UTC()) || !out.Until.Equal(until.UTC()) {
			t.Fatalf("window echo: %+v", out)
		}
	}
	if _, err := svc.WorkspaceMetrics(ctx, q(mStranger.String())); !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("stranger must be hidden: %v", err)
	}
	if _, err := svc.WorkspaceMetrics(ctx, q(uuid.Must(uuid.NewV7()).String())); !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("unknown workspace must be hidden: %v", err)
	}
}

func TestWorkspaceMetricsWindowDiscipline(t *testing.T) {
	store, _ := newMetricsStore(t)
	svc := service.NewMetricsService(store)
	ctx := context.Background()
	base := port.WorkspaceMetricsQuery{ActorID: mOwner.String(), WorkspaceID: mWS.String()}

	// The window is explicit: a reversed or empty window is a named rejection, never a
	// silently defaulted range.
	reversed := base
	reversed.From = time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	reversed.Until = time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	_, errRev := svc.WorkspaceMetrics(ctx, reversed)
	var re *matter.RejectedError
	if !errors.As(errRev, &re) || re.Code != "invalid-window" {
		t.Fatalf("reversed window must be rejected, got %v", errRev)
	}
	at := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	_, errEq := svc.WorkspaceMetrics(ctx, port.WorkspaceMetricsQuery{
		ActorID: base.ActorID, WorkspaceID: base.WorkspaceID, From: at, Until: at,
	})
	if !errors.As(errEq, &re) || re.Code != "invalid-window" {
		t.Fatalf("empty window must be rejected, got %v", errEq)
	}
}

func TestWorkspaceMetricsCountsEvents(t *testing.T) {
	store, _ := newMetricsStore(t)
	ctx := context.Background()

	// Drive one real receipted command through the store so its history event lands in the
	// window: a requirement creation is the smallest full-path op available here.
	mSvc := service.NewMatterService(store, system.RecordIDv7{}, discardLogger(), matter.KeyAgePolicy{})
	_, err := mSvc.CreateRequirement(ctx, port.CreateRequirementCmd{
		ActorID: mOwner.String(), MatterID: mMatter.String(),
		IdempotencyKey: uuid.Must(uuid.NewV7()).String(),
		RequestHash:    formAnyHash,
		Title:          "Sign the SPA", Outcome: "Executed SPA",
	})
	if err != nil {
		t.Fatalf("seed requirement: %v", err)
	}

	svc := service.NewMetricsService(store)
	cover := port.WorkspaceMetricsQuery{
		ActorID: mOwner.String(), WorkspaceID: mWS.String(),
		From:  time.Date(2026, 11, 15, 11, 0, 0, 0, time.UTC),
		Until: time.Date(2026, 11, 15, 13, 0, 0, 0, time.UTC),
	}
	out, err := svc.WorkspaceMetrics(ctx, cover)
	if err != nil {
		t.Fatalf("covered window: %v", err)
	}
	found := false
	for _, k := range out.EventActivity {
		if k.Kind == "requirement.created" && k.Count >= 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("requirement.created must appear in the covered window: %+v", out.EventActivity)
	}

	after := port.WorkspaceMetricsQuery{
		ActorID: mOwner.String(), WorkspaceID: mWS.String(),
		From:  time.Date(2026, 11, 15, 13, 0, 0, 0, time.UTC),
		Until: time.Date(2026, 11, 15, 14, 0, 0, 0, time.UTC),
	}
	out, err = svc.WorkspaceMetrics(ctx, after)
	if err != nil || len(out.EventActivity) != 0 {
		t.Fatalf("a window after the seed must be empty: %+v %v", out, err)
	}
}

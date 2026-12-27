package postgres

import (
	"testing"

	"github.com/pressly/goose/v3"

	"leonx.me/matter-control/internal/adapter/outbound/postgres/pgtest"
)

// Down is only exercised before any pilot writes. Disable the pilot and retain
// all tables if a legal assignment has been recorded.
func TestContractReviewMigrationPreservesLegacyIntake(t *testing.T) {
	ctx := t.Context()
	db, err := openMatterControlMigrationDB(pgtest.FreshSchemaDSNFrom(t, "MC_TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, db, mattercontrolMigrationsFS())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.UpTo(ctx, 21); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `WITH actor AS (
 INSERT INTO users (id,idp_issuer,idp_subject,display_name) VALUES(gen_random_uuid(),'synthetic','fixture','Reviewer') RETURNING id
 ), workspace AS (
 INSERT INTO workspaces (id,name) VALUES(gen_random_uuid(),'Fixture') RETURNING id
 ), m AS (
 INSERT INTO matters (id,workspace_id,title) SELECT gen_random_uuid(),id,'Lease' FROM workspace RETURNING id
 )
 INSERT INTO intake_records(id,matter_id,title,received_at,status,recorded_by,created_at)
 SELECT gen_random_uuid(),m.id,'Legacy',now(),'PENDING',actor.id,now() FROM m,actor`)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := func() string {
		t.Helper()
		var row string
		if err := db.QueryRowContext(ctx, `SELECT to_jsonb(i)::text FROM intake_records i WHERE title='Legacy'`).Scan(&row); err != nil {
			t.Fatal(err)
		}
		return row
	}
	original := snapshot()
	for _, target := range []int64{27, 21, 27} {
		if target == 21 {
			_, err = provider.DownTo(ctx, target)
		} else {
			_, err = provider.UpTo(ctx, target)
		}
		if err != nil {
			t.Fatalf("migration to %d: %v", target, err)
		}
		if snapshot() != original {
			t.Fatalf("legacy intake changed at %d", target)
		}
		var exists bool
		if err = db.QueryRowContext(ctx, `SELECT to_regclass('contract_dispatches') IS NOT NULL`).Scan(&exists); err != nil || exists != (target == 27) {
			t.Fatalf("dispatch table at %d: %v %v", target, exists, err)
		}
	}
}

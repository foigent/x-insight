package hostctl

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/foigent/x-insight/internal/db"
	"github.com/foigent/x-insight/internal/testsourcefacts"
	"github.com/jackc/pgx/v5"
)

func TestMediaChargeSchema49TransitionPreservesPriorFacts(t *testing.T) {
	ctx, credentials := connectorDigestDatabase(t)
	manager := PostgresManager{Runner: ExecRunner{}}
	priorMigrations := connectorDigestMigrations(t, 49)
	if err := manager.EnsureRoles(ctx, credentials); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RunMigrations(ctx, credentials.AdminDSN, priorMigrations); err != nil {
		t.Fatal("FPV27 schema", err)
	}
	if err := manager.ApplyGrants(ctx, credentials); err != nil {
		t.Fatal(err)
	}
	admin, err := sql.Open("pgx", credentials.AdminDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	id := testsourcefacts.RegisterSource(t, admin)
	grants, err := db.OpenSourceFactsStore(credentials.AdminDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer grants.Close()
	project, revision := "2", int64(0)
	grant := db.WorkbenchGrantChange{
		SchemaVersion: "xinsight.workbench-grant-change.v1", Action: "create",
		ID: "10000000-0000-4000-8000-000000000050", Subject: "xs_a1a1a1a1a1a1a1a1", Source: id,
		SourceProject: &project, CostProject: &project, ExpectedRevision: &revision,
		Capabilities: []string{"details", "source_runtime", "source_cost"},
	}
	if created, err := grants.ChangeWorkbenchGrant(ctx, grant, false); err != nil || !created.Changed || created.Revision != 1 {
		t.Fatalf("create project grant on schema49: %+v %v", created, err)
	}
	assertGrant := func(database *sql.DB, active bool, wantRevision int64) {
		t.Helper()
		var gotActive bool
		var gotRevision int64
		var gotProject string
		err := database.QueryRowContext(ctx, `SELECT active,revision,source_project_ref
			FROM workbench_access_grants WHERE id=$1 AND source_system_id=$2`, grant.ID, id).Scan(&gotActive, &gotRevision, &gotProject)
		if err != nil || gotActive != active || gotRevision != wantRevision || gotProject != project {
			t.Fatalf("project grant want active=%t revision=%d: got active=%t revision=%d project=%q: %v", active, wantRevision, gotActive, gotRevision, gotProject, err)
		}
	}
	testsourcefacts.Replay(t, admin, credentials.ImporterDSN, id, testsourcefacts.Load(t, testsourcefacts.Media), "1")
	capture := func(database *sql.DB) [2]string {
		t.Helper()
		var factHashes, cursors string
		err := database.QueryRow(`SELECT
 (SELECT string_agg(event_id||':'||source_hash, ',' ORDER BY event_id) FROM source_fact_documents WHERE source_system_id=$1),
 (SELECT string_agg(profile||':'||cursor_value, ',' ORDER BY profile) FROM source_fact_streams WHERE source_system_id=$1)`, id).Scan(&factHashes, &cursors)
		if err != nil || factHashes == "" || cursors == "" {
			t.Fatalf("read legacy facts and cursors: %v", err)
		}
		return [2]string{factHashes, cursors}
	}
	before := capture(admin)
	backup, err := manager.Backup(ctx, credentials, filepath.Join(t.TempDir(), "fpv27-schema49.dump"))
	if err != nil {
		t.Fatal("backup schema49", err)
	}
	fixture := newInstallFixture(t)
	restoreCredentials := digestSyntheticCredentials(t, fixture, credentials)
	restoreName := fmt.Sprintf("xinsight_restore_media_%d", time.Now().UnixNano())
	restored, err := StageRestoredCredentialSet(fixture.paths, restoreCredentials, restoreName)
	if err != nil {
		t.Fatal(err)
	}
	control, err := sql.Open("pgx", credentials.AdminDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		defer control.Close()
		if _, err := control.Exec("DROP DATABASE IF EXISTS " + pgx.Identifier{restoreName}.Sanitize() + " WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	})
	expected, err := db.LoadMigrationChecksums(priorMigrations)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.RestoreToNewDatabase(ctx, restoreCredentials, restored, backup.Path, priorMigrations, expected); err != nil {
		t.Fatal("verify rollback database before migration", err)
	}
	restoredDB, err := sql.Open("pgx", restored.AdminDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer restoredDB.Close()
	if capture(restoredDB) != before {
		t.Fatal("restored schema49 facts or cursors differ")
	}
	assertGrant(restoredDB, true, 1)
	if err := manager.VerifyRoleBoundaries(ctx, restored); err != nil {
		t.Fatal(err)
	}
	t.Log("verified isolated schema49 backup restore before migration with matching facts, cursors and role boundaries")
	if _, err = db.RunMigrations(ctx, credentials.AdminDSN, "../../migrations"); err != nil {
		t.Fatal("49 to 50", err)
	}
	if err = manager.ApplyGrants(ctx, credentials); err != nil {
		t.Fatal(err)
	}
	if after := capture(admin); after != before {
		t.Fatal("legacy receipt or cursor changed")
	}
	if manifest, err := InspectCleanBaselineSchemaContract(ctx, admin); err != nil || !manifest.Valid {
		t.Fatalf("migrated schema does not match native schema 50: valid=%v, err=%v", manifest.Valid, err)
	}
	assertGrant(admin, true, 1)
	revision = 1
	grant.Action = "revoke"
	grant.Capabilities = []string{}
	if checked, err := grants.ChangeWorkbenchGrant(ctx, grant, true); err != nil || !checked.CheckOnly || checked.Changed {
		t.Fatalf("preview project grant revocation on schema50: %+v %v", checked, err)
	}
	assertGrant(admin, true, 1)
	if revoked, err := grants.ChangeWorkbenchGrant(ctx, grant, false); err != nil || !revoked.Changed || revoked.Revision != 2 {
		t.Fatalf("revoke migrated project grant on schema50: %+v %v", revoked, err)
	}
	assertGrant(admin, false, 2)
	assertGrant(restoredDB, true, 1)
	t.Log("migrated nonempty FPV27 schema49 to schema50; original facts and cursors kept; project grant can be revoked on the migrated database while the restored database retains the original")
}

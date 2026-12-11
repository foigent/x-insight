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
	t.Log("migrated nonempty FPV27 schema49 to schema50; legacy source hashes and exact cursors kept; schema contract matches")
}

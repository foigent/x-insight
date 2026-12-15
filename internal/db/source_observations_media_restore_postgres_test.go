package db_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/foigent/x-insight/internal/connector"
	"github.com/foigent/x-insight/internal/db"
	"github.com/foigent/x-insight/internal/sourcefacts"
)

func TestMediaChargeAndLegacyObservationsPassNativeRestoreGuard(t *testing.T) {
	f := newSourceFixture(t)
	putRuntimeDocuments(t, f, f.source, runtimeGolden(t)[0])
	raw, err := os.ReadFile("../sourcefacts/testdata/media-charge/qwen-image-pending.json")
	if err != nil {
		t.Fatal(err)
	}
	document, err := sourcefacts.DecodeObservation(raw)
	if err != nil {
		t.Fatal(err)
	}
	id := testUUID(t)
	stream, err := f.consumerStore.RegisterSourceFactsStream(f.ctx, sourcefacts.Stream{
		ID: id, SourceSystemID: f.source, SourceInstance: document.SourceInstance, OrgID: document.OrgID,
		ProjectID: document.ProjectID, Profile: document.Profile, ScopeGeneration: "1",
	})
	if err != nil {
		t.Fatal(err)
	}
	stream, err = f.consumerStore.ControlSourceFactsStream(f.ctx, stream.ID, "active", stream.Revision, false)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	page := sourcefacts.Page{
		BatchVersion: connector.EventBatchVersionV1, ConnectorID: sourcefacts.ConnectorID,
		ConnectorVersion: sourcefacts.ObservationConnectorVersion, ProducerInstance: document.SourceInstance,
		GeneratedAt: now.Format(sourcefacts.TimeFormat), Events: []json.RawMessage{}, NextCursor: "start", HighWatermark: "start",
	}
	if err := f.consumerStore.CommitSourceFactsPage(f.ctx, stream, page, now); err != nil {
		t.Fatal(err)
	}
	stream, err = f.consumerStore.LoadSourceFactsStream(f.ctx, stream.ID)
	if err != nil {
		t.Fatal(err)
	}
	item, err := sourcefacts.ObservationEnvelope(raw)
	if err != nil {
		t.Fatal(err)
	}
	page.Events, page.NextCursor, page.HighWatermark = []json.RawMessage{item}, "media", "media"
	if err := f.consumerStore.CommitSourceFactsPage(f.ctx, stream, page, now); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := f.admin.QueryRowContext(f.ctx, "SELECT count(*) FROM source_observation_documents").Scan(&count); err != nil || count != 2 {
		t.Fatalf("expected the old and Media Charge document in the restore fixture: count=%d error=%v", count, err)
	}
	if err := db.ValidateWorkbenchRestore(f.ctx, f.admin); err != nil {
		t.Fatal(err)
	}

	// Simulate an inconsistent restored row in an isolated transaction only.
	// Keep the native immutable trigger enabled for the validation itself.
	tx, err := f.admin.BeginTx(f.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	object, err := connector.DecodeStrictJSONObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	object["schema_version"] = sourcefacts.ObservationVersion
	wrong, err := connector.CanonicalizeJSONValue(object)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		"ALTER TABLE source_observation_documents DROP CONSTRAINT source_observation_documents_schema_check",
		"ALTER TABLE source_observation_documents DISABLE TRIGGER source_observation_documents_immutable",
	} {
		if _, err := tx.ExecContext(f.ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	res, err := tx.ExecContext(f.ctx, "UPDATE source_observation_documents SET source_json=$2::jsonb,source_bytes=$3,source_hash=$4 WHERE event_id=$1",
		document.EventID, string(wrong), wrong, sourcefacts.Hash(wrong))
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := res.RowsAffected(); err != nil || changed != 1 {
		t.Fatalf("negative fixture changed %d rows: %v", changed, err)
	}
	if _, err := tx.ExecContext(f.ctx, "ALTER TABLE source_observation_documents ENABLE ALWAYS TRIGGER source_observation_documents_immutable"); err != nil {
		t.Fatal(err)
	}
	if err := db.ValidateWorkbenchRestore(f.ctx, tx); err == nil || !strings.Contains(err.Error(), "restored source observation guards, bindings or revision links are invalid") {
		t.Fatalf("media profile with the legacy schema was accepted: %v", err)
	}
}

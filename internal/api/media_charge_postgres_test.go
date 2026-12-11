package api_test

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/foigent/x-insight/internal/connector"
	"github.com/foigent/x-insight/internal/db"
	"github.com/foigent/x-insight/internal/sourcefacts"
	"github.com/foigent/x-insight/internal/testsourcefacts"
	"github.com/foigent/x-insight/internal/workbench"
)

func TestMediaChargeUsesExactRuntimeScopeAndFrozenRevision(t *testing.T) {
	server, admin, _, _, _ := startWorkbenchProductionFixture(t, true)
	source := testsourcefacts.RegisterSource(t, admin)
	var database string
	if err := admin.QueryRow("SELECT current_database()").Scan(&database); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(os.Getenv("XINSIGHT_POSTGRES_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + database
	u.User = workbenchRuntimeRoleUser(t, "importer")
	importer, err := db.OpenSourceFactsStore(u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer importer.Close()

	setupStream := func(profile string) string {
		t.Helper()
		var id string
		if err := admin.QueryRow(`INSERT INTO source_fact_streams(source_system_id,source_instance,org_id,project_id,profile,scope_generation,status,cursor_value)
		   VALUES($1,'synthetic-ur','2','2',$2,'1','active','start') RETURNING id::text`, source, profile).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	runtimeStream := setupStream(sourcefacts.RuntimeProfile)
	mediaStream := setupStream(sourcefacts.MediaChargeProfile)
	post := func(streamID, cursor string, envelopes ...json.RawMessage) {
		t.Helper()
		stream, err := importer.LoadSourceFactsStream(t.Context(), streamID)
		if err != nil {
			t.Fatal(err)
		}
		page := sourcefacts.Page{BatchVersion: connector.EventBatchVersionV1, ConnectorID: sourcefacts.ConnectorID,
			ConnectorVersion: sourcefacts.ObservationConnectorVersion, ProducerInstance: "synthetic-ur", GeneratedAt: "2026-11-27T07:00:02.000000Z",
			Events: envelopes, NextCursor: cursor, HighWatermark: cursor}
		if err = importer.CommitSourceFactsPage(t.Context(), stream, page, time.Now()); err != nil {
			t.Fatal("import", err)
		}
	}
	fixture := func(name string) sourcefacts.Observation {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join("..", "sourcefacts", "testdata", "media-charge", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := sourcefacts.DecodeObservation(raw)
		if err != nil {
			t.Fatal(err)
		}
		return doc
	}
	wire := func(d sourcefacts.Observation) ([]byte, []byte) {
		t.Helper()
		d.SourceFactID = sourcefacts.SourceID(d.SchemaVersion, d.SourceInstance, d.OrgID, d.ProjectID, d.Profile, d.RequestID, d.SubjectKind, d.SubjectID, d.Kind)
		d.EventID = sourcefacts.SourceID(d.SchemaVersion+".revision", d.SourceFactID, d.Revision)
		raw, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		m, err := connector.DecodeStrictJSONObject(raw)
		if err != nil {
			t.Fatal(err)
		}
		canonical, err := connector.CanonicalizeJSONValue(m)
		if err != nil {
			t.Fatal(err)
		}
		envelope, err := sourcefacts.ObservationEnvelope(canonical)
		if err != nil {
			t.Fatal(err)
		}
		return canonical, envelope
	}
	terminal := func(d sourcefacts.Observation, operation string) json.RawMessage {
		t.Helper()
		d.MediaCharge = nil
		d.Kind, d.Profile, d.SchemaVersion = "media_terminal", sourcefacts.RuntimeProfile, sourcefacts.ObservationVersion
		d.Coverage = "partial"
		d.Runtime = &sourcefacts.RuntimeObservation{Operation: operation, StreamMode: "not_observed", Admission: "admitted", Provider: "accepted", LocalDelivery: "not_applicable", Financial: "not_applicable", Capture: "partial"}
		_, envelope := wire(d)
		return envelope
	}
	primary := fixture("gpt-image-pending")
	video := fixture("image-to-video-pending")
	countedTokens := fixture("image-count-and-tokens-pending")
	audio := fixture("audio-duration-pending")
	speech := fixture("speech-characters-pending")
	asrTokens := fixture("audio-asr-tokens-pending")
	ttsZero := fixture("audio-tts-output-zero-pending")
	ttsUnknown := fixture("audio-tts-output-unknown-pending")
	transcriptionTokens := fixture("transcription-tokens-pending")
	transcriptionDuration := fixture("transcription-duration-pending")
	image := fixture("qwen-image-pending")
	image.RequestID = "synthetic-qwen-request"
	image.SubjectID = "mediajob_44444444444444444444444444444444"
	image.MediaCharge.JobID, image.MediaCharge.ChargeFactID = image.SubjectID, "mediacharge_44444444444444444444444444444444"

	grant := `INSERT INTO workbench_access_grants(subject_id,source_system_id,source_project_ref,allow_details,allow_coverage,allow_source_runtime,allow_source_cost)
	   VALUES($1,$2,$3,true,true,true,$4)`
	for _, row := range []struct {
		subject, project string
		cost             bool
	}{
		{"xs_6666666666666666", "project-2", true},
		{"xs_5555555555555555", "project-2", false},
		{"xs_4444444444444444", "project-3", true},
	} {
		if _, err = admin.Exec(grant, row.subject, source, row.project, row.cost); err != nil {
			t.Fatal(err)
		}
	}
	authorized := loginWorkbenchHTTP(t, server, "scoped.reader", "synthetic responsibility password")
	runtimeOnly := loginWorkbenchHTTP(t, server, "scoped.partial", "synthetic responsibility password")
	foreign := loginWorkbenchHTTP(t, server, "scoped.other", "synthetic responsibility password")
	begin := time.Date(2026, 11, 27, 6, 59, 0, 0, time.UTC)
	end := begin.Add(2 * time.Minute)
	filter := workbench.Filters{SourceIDs: []string{source}, SourceProjects: []string{"project-2"}}
	input := workbench.RuntimeReadingRequest{ContractVersion: workbench.RuntimeContractVersion, MetricVersion: workbench.RuntimeMetricVersion,
		Period: workbench.PeriodInput{StartInclusive: &begin, EndExclusive: &end, DisplayTimezone: "UTC"}, Filters: filter}
	read := func(actor workbenchHTTPClient) string {
		t.Helper()
		var r workbench.RuntimeReading
		if err := json.Unmarshal(actor.request(t, "POST", "/api/v1/runtime/readings", input, 201), &r); err != nil {
			t.Fatal(err)
		}
		return "/api/v1/runtime/readings/" + r.ID
	}
	charges := func(actor workbenchHTTPClient, path string) map[string]sourcefacts.MediaCharge {
		t.Helper()
		result := map[string]sourcefacts.MediaCharge{}
		var rows workbench.RuntimeRequests
		if err := json.Unmarshal(actor.request(t, "GET", path+"/requests?entry_time=all", nil, 200), &rows); err != nil {
			t.Fatal(err)
		}
		for _, row := range rows.Items {
			payload := actor.request(t, "GET", path+"/requests/"+row.Ref, nil, 200)
			var details workbench.RuntimeObservations
			if err := json.Unmarshal(payload, &details); err != nil {
				t.Fatal(err)
			}
			for _, item := range details.Items {
				d := item.Document
				if d.MediaCharge == nil {
					continue
				}
				if _, duplicate := result[row.RequestID]; duplicate || d.RequestID != row.RequestID {
					t.Fatal("duplicate or incorrectly attached media fact")
				}
				result[row.RequestID] = *d.MediaCharge
			}
		}
		return result
	}
	readMedia := func(actor workbenchHTTPClient, path string) map[string]sourcefacts.MediaCharge {
		t.Helper()
		raw := actor.request(t, "GET", path+"/observations", nil, 200)
		var page workbench.RuntimeObservations
		if err := json.Unmarshal(raw, &page); err != nil || page.NextCursor != "" {
			t.Fatal("fixture observation page incomplete", err)
		}
		found := map[string]sourcefacts.MediaCharge{}
		for _, item := range page.Items {
			if d := item.Document; d.MediaCharge != nil {
				if _, duplicate := found[d.RequestID]; duplicate {
					t.Fatal("fixture request has duplicate media charges")
				}
				found[d.RequestID] = *d.MediaCharge
			}
		}
		return found
	}
	wrongTime := fixture("qwen-image-pending")
	wrongTime.RequestID = "synthetic-other-terminal-time"
	wrongTime.SubjectID = "mediajob_77777777777777777777777777777777"
	wrongTime.MediaCharge.JobID = wrongTime.SubjectID
	wrongTime.MediaCharge.ChargeFactID = "mediacharge_77777777777777777777777777777777"
	earlierTerminal := wrongTime
	earlierTerminal.OccurredAt = "2026-11-27T06:59:59.000000Z"
	post(runtimeStream, "terminals", terminal(primary, "text_to_image"), terminal(image, "text_to_image"),
		terminal(video, "image_to_video"), terminal(countedTokens, "text_to_image"),
		terminal(audio, "speech_to_text"), terminal(speech, "text_to_speech"), terminal(asrTokens, "speech_to_text"),
		terminal(ttsZero, "text_to_speech"), terminal(ttsUnknown, "text_to_speech"), terminal(transcriptionTokens, "speech_to_text"),
		terminal(transcriptionDuration, "speech_to_text"), terminal(earlierTerminal, "text_to_image"))
	old := read(authorized)
	if len(readMedia(authorized, old)) != 0 {
		t.Fatal("legacy terminal synthesized a charge")
	}

	pending, gpt := wire(primary)
	_, qwen := wire(image)
	_, imageToVideo := wire(video)
	_, imageAndTokens := wire(countedTokens)
	_, audioDuration := wire(audio)
	_, speechCharacters := wire(speech)
	_, observedASR := wire(asrTokens)
	_, observedTTS := wire(ttsZero)
	_, incompleteTTS := wire(ttsUnknown)
	_, observedTranscriptionTokens := wire(transcriptionTokens)
	_, observedTranscriptionDuration := wire(transcriptionDuration)
	unlinked := fixture("gpt-image-pending")
	unlinked.SubjectID = "mediajob_55555555555555555555555555555555"
	unlinked.MediaCharge.JobID, unlinked.MediaCharge.ChargeFactID = unlinked.SubjectID, "mediacharge_55555555555555555555555555555555"
	_, wrong := wire(unlinked)
	_, wrongOccurrence := wire(wrongTime)
	post(mediaStream, "media", gpt, qwen, imageToVideo, imageAndTokens, audioDuration, speechCharacters,
		observedASR, observedTTS, incompleteTTS, observedTranscriptionTokens, observedTranscriptionDuration, wrong, wrongOccurrence)
	post(mediaStream, "replay", gpt)
	current := read(authorized)
	visible := charges(authorized, current)
	if len(visible) != 11 || len(visible[primary.RequestID].Units) != 4 ||
		visible[primary.RequestID].CustomerCharge != nil || len(visible[image.RequestID].Units) != 2 ||
		visible[image.RequestID].Units[0].Class != "input_images" || visible[image.RequestID].Units[0].Quantity != "0" ||
		visible[image.RequestID].Units[1].Class != "output_images" {
		t.Fatalf("expected exactly eleven authorized media charges, got %d", len(visible))
	}
	for _, fixture := range []sourcefacts.Observation{video, countedTokens, audio, speech, asrTokens, ttsZero, ttsUnknown, transcriptionTokens, transcriptionDuration} {
		charge := visible[fixture.RequestID]
		if charge.MeterProfile != "" || charge.AmountState != "pricing_pending_media_rate_card" || charge.CustomerCharge != nil ||
			!slices.Equal(charge.Units, fixture.MediaCharge.Units) {
			t.Fatal("approved unit combination did not survive the ordinary reader path", fixture.RequestID)
		}
	}
	if len(readMedia(authorized, old)) != 0 || len(readMedia(runtimeOnly, read(runtimeOnly))) != 0 {
		t.Fatal("late arrival rewrote old reading or runtime-only grant leaked values")
	}
	foreign.request(t, "POST", "/api/v1/runtime/readings", input, 403)
	foreign.request(t, "GET", current, nil, 404)

	primary.Revision, primary.PreviousRevision, primary.PreviousHash, primary.CorrectionReason = "2", "1", sourcefacts.Hash(pending), "synthetic settlement"
	primary.RecordedAt = "2026-11-27T07:00:02.000000Z"
	primary.MediaCharge.AmountState = "charged"
	primary.MediaCharge.CustomerCharge = &sourcefacts.MediaCustomerCharge{AmountMicros: "0", Currency: "CNY", AmountScale: 1000000, SettlementRef: "synthetic-ledger"}
	_, updated := wire(primary)
	post(mediaStream, "updated", updated)
	zero := readMedia(authorized, read(authorized))[primary.RequestID].CustomerCharge
	if zero == nil || zero.AmountMicros != "0" || readMedia(authorized, current)[primary.RequestID].CustomerCharge != nil {
		t.Fatal("explicit zero and frozen pending reading were not distinct")
	}

	if _, err = admin.Exec(`UPDATE workbench_access_grants SET allow_source_cost=false WHERE subject_id='xs_6666666666666666' AND source_system_id=$1`, source); err != nil {
		t.Fatal(err)
	}
	denial := authorized.request(t, "GET", current, nil, 409)
	if bytes.Contains(denial, []byte("charge_fact_id")) || len(readMedia(authorized, read(authorized))) != 0 {
		t.Fatal("revoked source-cost grant disclosed reconciliation")
	}
	t.Log("metadata reader: GPT, Qwen, and unlabeled video, image, ASR and TTS units; exact audio directions, transcription split and observed zero preserved; wrong job and terminal time suppressed; replay deduplicated; old readings frozen; zero distinct; cost revoke, foreign project and runtime-only denied")
}

package sourcefacts

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/foigent/x-insight/internal/connector"
)

func mediaFixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/media-charge/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestMediaChargeWireAndScope(t *testing.T) {
	for _, name := range []string{
		"gpt-image-pending", "qwen-image-pending", "tts-usage-unknown",
		"image-count-pending", "image-to-video-pending", "usage-unknown",
		"image-count-and-tokens-pending", "audio-duration-pending", "speech-characters-pending",
		"audio-asr-tokens-pending", "audio-tts-output-zero-pending", "audio-tts-output-unknown-pending",
		"transcription-tokens-pending", "transcription-token-details-unknown-pending", "transcription-duration-pending",
	} {
		t.Run(name, func(t *testing.T) {
			wire := mediaFixture(t, name)
			envelope, err := ObservationEnvelope(wire)
			if err != nil {
				t.Fatal(err)
			}
			item, err := ValidateObservationItem(envelope, MediaChargeProfile)
			if err != nil || item.Document.MediaCharge.CustomerCharge != nil ||
				item.SourceHash != Hash(wire) {
				t.Fatal("round trip", err)
			}
			if _, err = ValidateObservationItem(envelope, RuntimeProfile); err == nil {
				t.Fatal("legacy stream admitted media profile")
			}
			page := Page{BatchVersion: connector.EventBatchVersionV1, ConnectorID: ConnectorID, ConnectorVersion: ObservationConnectorVersion,
				ProducerInstance: item.Document.SourceInstance, GeneratedAt: item.Document.RecordedAt, Events: []json.RawMessage{envelope},
				NextCursor: "next", HighWatermark: "next"}
			serialized, _ := json.Marshal(page)
			if _, err = DecodeObservationPage(serialized, page.ProducerInstance, "2", "2", MediaChargeProfile, "start", 50); err != nil {
				t.Fatal("scoped page", err)
			}
			for _, scope := range [][3]string{{"other", "2", "2"}, {page.ProducerInstance, "3", "2"}, {page.ProducerInstance, "2", "3"}} {
				if _, err = DecodeObservationPage(serialized, scope[0], scope[1], scope[2], MediaChargeProfile, "start", 50); err == nil {
					t.Fatal("cross-scope page accepted")
				}
			}
			page.Events = append(page.Events, envelope)
			serialized, _ = json.Marshal(page)
			if _, err = DecodeObservationPage(serialized, page.ProducerInstance, "2", "2", MediaChargeProfile, "start", 50); err == nil {
				t.Fatal("duplicate event in a page accepted")
			}
		})
	}
}

func TestMediaChargeAcceptsOnlyAuditedUnitCombinations(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		change  func(map[string]any)
		valid   bool
	}{
		{"image plus video", "image-to-video-pending", func(_ map[string]any) {}, true},
		{"video without observed image or input duration", "image-to-video-pending", func(c map[string]any) { c["units"] = c["units"].([]any)[2:] }, true},
		{"legacy video durations", "image-to-video-pending", func(c map[string]any) {
			c["units"] = c["units"].([]any)[1:]
			c["meter_profile"] = "alibaba.wan-video.v1"
		}, true},
		{"legacy video alias still rejects counted image", "image-to-video-pending", func(c map[string]any) { c["meter_profile"] = "alibaba.wan-video.v1" }, false},
		{"video duration plus output image", "image-to-video-pending", func(c map[string]any) { c["units"].([]any)[0].(map[string]any)["class"] = "output_images" }, false},
		{"video duration plus image token", "image-to-video-pending", func(c map[string]any) { c["units"].([]any)[0].(map[string]any)["class"] = "input_image_tokens" }, false},
		{"video duration plus audio duration", "image-to-video-pending", func(c map[string]any) { c["units"].([]any)[0].(map[string]any)["class"] = "input_audio_milliseconds" }, false},
		{"unknown unit", "image-to-video-pending", func(c map[string]any) { c["units"].([]any)[0].(map[string]any)["class"] = "output_video_seconds" }, false},
		{"new vendor alias", "image-to-video-pending", func(c map[string]any) { c["meter_profile"] = "minimax.h3.v1" }, false},
		{"image count reported zero", "image-count-pending", func(_ map[string]any) {}, true},
		{"image count unreported", "image-count-pending", func(c map[string]any) { c["units"] = c["units"].([]any)[1:] }, true},
		{"output images with image tokens", "image-count-and-tokens-pending", func(_ map[string]any) {}, true},
		{"input images with image tokens", "image-count-and-tokens-pending", func(c map[string]any) { c["units"].([]any)[4].(map[string]any)["class"] = "input_images" }, false},
		{"legacy GPT alias still rejects counts", "image-count-and-tokens-pending", func(c map[string]any) { c["meter_profile"] = "openai.gpt-image.v1" }, false},
		{"ASR exact fractional seconds as integer milliseconds", "audio-duration-pending", func(_ map[string]any) {}, true},
		{"ASR input and output token counts plus observed duration", "audio-asr-tokens-pending", func(_ map[string]any) {}, true},
		{"TTS explicit zero output tokens", "audio-tts-output-zero-pending", func(_ map[string]any) {}, true},
		{"TTS input tokens with unknown output", "audio-tts-output-unknown-pending", func(_ map[string]any) {}, true},
		{"ASR aggregate token count is not a third invoice item", "audio-asr-tokens-pending", func(c map[string]any) {
			unit := c["units"].([]any)[2].(map[string]any)
			unit["class"], unit["quantity"] = "total_tokens", "94"
		}, false},
		{"ASR generic output cannot mix with inferred text or image classes", "audio-asr-tokens-pending", func(c map[string]any) {
			c["units"].([]any)[2].(map[string]any)["class"] = "output_image_tokens"
		}, false},
		{"old ASR label remains duration only", "audio-asr-tokens-pending", func(c map[string]any) { c["meter_profile"] = "deepseek.asr.v1" }, false},
		{"transcription input token split and output", "transcription-tokens-pending", func(_ map[string]any) {}, true},
		{"transcription unknown split", "transcription-token-details-unknown-pending", func(_ map[string]any) {}, true},
		{"transcription independent duration", "transcription-duration-pending", func(_ map[string]any) {}, true},
		{"transcription known partial split stays partial", "transcription-tokens-pending", func(c map[string]any) {
			units := c["units"].([]any)
			units[2].(map[string]any)["quantity"] = "13"
			c["units"] = append(units[:1], units[2:]...)
		}, true},
		{"transcription complete split must equal input", "transcription-tokens-pending", func(c map[string]any) {
			c["units"].([]any)[2].(map[string]any)["quantity"] = "13"
		}, false},
		{"transcription single observed split cannot exceed input", "transcription-tokens-pending", func(c map[string]any) {
			units := c["units"].([]any)
			units[2].(map[string]any)["quantity"] = "15"
			c["units"] = append(units[:1], units[2:]...)
		}, false},
		{"transcription split cannot mix image and audio", "transcription-tokens-pending", func(c map[string]any) {
			c["units"].([]any)[1].(map[string]any)["class"] = "input_image_tokens"
		}, false},
		{"transcription split cannot be merged with duration variant", "transcription-tokens-pending", func(c map[string]any) {
			c["units"].([]any)[1].(map[string]any)["class"] = "input_audio_milliseconds"
		}, false},
		{"old GPT image label cannot enable audio splits", "transcription-tokens-pending", func(c map[string]any) {
			c["meter_profile"] = "openai.gpt-image.v1"
		}, false},
		{"old GPT label keeps image output only", "audio-tts-output-zero-pending", func(c map[string]any) { c["meter_profile"] = "openai.gpt-image.v1" }, false},
		{"old TTS label remains unknown only", "audio-tts-output-zero-pending", func(c map[string]any) { c["meter_profile"] = "deepseek.tts.v1" }, false},
		{"TTS observed billable characters", "speech-characters-pending", func(_ map[string]any) {}, true},
		{"TTS word count", "speech-characters-pending", func(c map[string]any) { c["units"].([]any)[0].(map[string]any)["class"] = "word_count" }, false},
		{"legacy TTS alias still accepts only unknown usage", "speech-characters-pending", func(c map[string]any) { c["meter_profile"] = "deepseek.tts.v1" }, false},
		{"unknown usage", "usage-unknown", func(_ map[string]any) {}, true},
		{"TTS request length cannot become usage", "usage-unknown", func(c map[string]any) {
			c["units"] = []any{map[string]any{"class": "input_characters", "quantity": "17", "authority": "provider_reported",
				"finality": "final", "charge_state": "provider_observed_not_customer_chargeable"}}
		}, false},
		{"largest int64 quantity", "image-to-video-pending", func(c map[string]any) { c["units"].([]any)[2].(map[string]any)["quantity"] = "9223372036854775807" }, true},
		{"overflow quantity", "image-to-video-pending", func(c map[string]any) { c["units"].([]any)[2].(map[string]any)["quantity"] = "9223372036854775808" }, false},
		{"fractional milliseconds", "image-to-video-pending", func(c map[string]any) { c["units"].([]any)[2].(map[string]any)["quantity"] = "1.5" }, false},
		{"negative milliseconds", "image-to-video-pending", func(c map[string]any) { c["units"].([]any)[2].(map[string]any)["quantity"] = "-1" }, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			doc, err := connector.DecodeStrictJSONObject(mediaFixture(t, test.fixture))
			if err != nil {
				t.Fatal(err)
			}
			test.change(doc["media_charge"].(map[string]any))
			wire, err := connector.CanonicalizeJSONValue(doc)
			if err != nil {
				t.Fatal(err)
			}
			_, err = DecodeObservation(wire)
			if (err == nil) != test.valid {
				t.Fatalf("valid=%t, err=%v", test.valid, err)
			}
		})
	}
}

func TestMediaChargeRequiresExplicitManagedProfile(t *testing.T) {
	if slices.Contains(ObservationProfiles(), MediaChargeProfile) {
		t.Fatal("media collection must not be enabled in the legacy profile set")
	}
	source := Stream{ID: "00000000-0000-4000-8000-000000000001", SourceSystemID: "00000000-0000-4000-8000-000000000002",
		SourceInstance: "synthetic-ur", OrgID: "2", ProjectID: "2", Profile: MediaChargeProfile, ScopeGeneration: "1", Status: "active", Cursor: "start"}
	entry := ManagedProfileConfig{StreamID: source.ID, SourceSystemID: source.SourceSystemID, SourceInstance: source.SourceInstance,
		OrgID: source.OrgID, ProjectID: source.ProjectID, Profile: source.Profile, ScopeGeneration: source.ScopeGeneration,
		Endpoint: "https://source.invalid" + ManagedEndpointPath(source.Profile), KeyFile: "/fixture/media.key"}
	cfg := ManagedConfig{SchemaVersion: ManagedObservationConfigVersion, PollIntervalSeconds: 1, RetryMaximumSeconds: 2, Profiles: []ManagedProfileConfig{entry}}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.SchemaVersion = ManagedConfigVersion
	if cfg.Validate() == nil {
		t.Fatal("legacy managed config accepted media")
	}

	envelope, err := ObservationEnvelope(mediaFixture(t, "qwen-image-pending"))
	if err != nil {
		t.Fatal(err)
	}
	page := Page{BatchVersion: connector.EventBatchVersionV1, ConnectorID: ConnectorID, ConnectorVersion: ObservationConnectorVersion,
		ProducerInstance: source.SourceInstance, GeneratedAt: "2026-11-27T07:00:02.000000Z", Events: []json.RawMessage{envelope}, NextCursor: "next", HighWatermark: "next"}
	pageRaw, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	store := &consumerMemory{stream: source}
	remote := &readerMemory{page: pageRaw}
	pull := Consumer{Store: store, Reader: remote, ExpectedStream: &source}
	capabilities := func(profile string) []byte {
		t.Helper()
		c := observationCapabilitiesFor(profile)
		c.SourceInstance = source.SourceInstance
		raw, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	remote.cap = capabilities(RuntimeProfile)
	if _, err := pull.PullOnce(t.Context(), source.ID); !errors.Is(err, ErrScopeChanged) || remote.calls != 1 || store.commits != 0 {
		t.Fatal("producer without media capability was read or advanced", err)
	}
	remote.cap = capabilities(MediaChargeProfile)
	result, err := pull.PullOnce(t.Context(), source.ID)
	if err != nil || remote.calls != 3 || store.commits != 1 || len(result.Observations) != 1 || result.NextCursor != "next" {
		t.Fatal("authorized media stream did not accept the exact scoped page", err)
	}
}

func TestMediaChargeDoesNotConflatePendingAndZero(t *testing.T) {
	tests := []struct {
		name   string
		change func(map[string]any, map[string]any)
		valid  bool
	}{
		{"explicit zero", func(_, charge map[string]any) {
			charge["amount_state"] = "charged"
			charge["customer_charge"] = map[string]any{"amount_micros": "0", "currency": "CNY", "amount_scale": json.Number("1000000"), "settlement_ref": "synthetic-final"}
		}, true},
		{"pending with invented zero", func(_, charge map[string]any) {
			charge["customer_charge"] = map[string]any{"amount_micros": "0", "currency": "CNY", "amount_scale": json.Number("1000000"), "settlement_ref": "synthetic-final"}
		}, false},
		{"charged without receipt", func(_, charge map[string]any) { charge["amount_state"] = "charged" }, false},
		{"unsupported currency", func(_, charge map[string]any) {
			charge["amount_state"] = "charged"
			charge["customer_charge"] = map[string]any{"amount_micros": "1", "currency": "USD", "amount_scale": json.Number("1000000"), "settlement_ref": "synthetic-final"}
		}, false},
		{"mixed currency", func(_, charge map[string]any) {
			charge["amount_state"] = "charged"
			charge["customer_charge"] = map[string]any{"amount_micros": "1", "currency": "CNY", "conversion_currency": "USD", "amount_scale": json.Number("1000000"), "settlement_ref": "synthetic-final"}
		}, false},
		{"noncanonical monetary scale", func(_, charge map[string]any) {
			charge["amount_state"] = "charged"
			charge["customer_charge"] = map[string]any{"amount_micros": "1", "currency": "CNY", "amount_scale": json.Number("100"), "settlement_ref": "synthetic-final"}
		}, false},
		{"old amount without units field", func(_, charge map[string]any) { delete(charge, "units") }, false},
		{"wrong request identity", func(doc, _ map[string]any) { doc["request_id"] = "different-request" }, false},
		{"wrong job association", func(_, charge map[string]any) { charge["job_id"] = "mediajob_11111111111111111111111111111111" }, false},
		{"wrong charge ref", func(_, charge map[string]any) {
			charge["charge_fact_id"] = "mediacharge_11111111111111111111111111111111"
		}, false},
		{"legacy schema", func(doc, _ map[string]any) { doc["schema_version"] = ObservationVersion }, false},
		{"sku unit conflict", func(_, charge map[string]any) { charge["meter_profile"] = "deepseek.asr.v1" }, false},
		{"unobserved authority", func(_, charge map[string]any) {
			charge["units"].([]any)[0].(map[string]any)["authority"] = "request_parameter"
		}, false},
		{"duplicate class", func(_, charge map[string]any) { units := charge["units"].([]any); units[0] = units[1] }, false},
		{"bad token partition", func(_, charge map[string]any) { charge["units"].([]any)[0].(map[string]any)["quantity"] = "5" }, false},
		{"content field", func(_, charge map[string]any) { charge["download_url"] = "https://example.invalid/body" }, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m, err := connector.DecodeStrictJSONObject(mediaFixture(t, "gpt-image-pending"))
			if err != nil {
				t.Fatal(err)
			}
			tc.change(m, m["media_charge"].(map[string]any))
			canonical, err := connector.CanonicalizeJSONValue(m)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := DecodeObservation(canonical)
			if tc.valid != (err == nil) {
				t.Fatalf("wanted valid=%v, got %v", tc.valid, err)
			}
			if tc.valid && doc.MediaCharge.CustomerCharge.AmountMicros != "0" {
				t.Fatal("zero was erased")
			}
		})
	}
}

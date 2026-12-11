package sourcefacts

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const MediaChargeProfile = "unirouter.media-charge.v1"

// The media contract is registered independently of the immutable observation-v1 bundle.
//
//go:embed contract/observations/media-charge.schema.json
var mediaChargeSchemaBytes []byte

var compiledMediaChargeSchema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	return compileObservationContract(mediaChargeSchemaBytes, "urn:xinsight:media-charge:v1")
})

type MediaCharge struct {
	JobID          string               `json:"job_id"`
	ChargeFactID   string               `json:"charge_fact_id,omitempty"`
	TerminalStatus string               `json:"terminal_status"`
	MeterProfile   string               `json:"meter_profile,omitempty"`
	AmountState    string               `json:"amount_state"`
	Units          []MediaChargeUnit    `json:"units"`
	CustomerCharge *MediaCustomerCharge `json:"customer_charge,omitempty"`
}

type MediaChargeUnit struct {
	Class       string `json:"class"`
	Quantity    string `json:"quantity"`
	Authority   string `json:"authority"`
	Finality    string `json:"finality"`
	ChargeState string `json:"charge_state"`
}

type MediaCustomerCharge struct {
	AmountMicros  string `json:"amount_micros"`
	Currency      string `json:"currency"`
	AmountScale   int64  `json:"amount_scale"`
	SettlementRef string `json:"settlement_ref"`
}

func validMediaCharge(d Observation) bool {
	charge := d.MediaCharge
	if charge == nil || charge.JobID != d.SubjectID || d.RecordedAt < d.OccurredAt {
		return false
	}
	if charge.ChargeFactID != "" && charge.ChargeFactID != "mediacharge_"+strings.TrimPrefix(d.SubjectID, "mediajob_") {
		return false
	}
	// The shared schema defines unit combinations. Check distinct classes and int64 values here.
	seen := make(map[string]int64, len(charge.Units))
	for _, unit := range charge.Units {
		quantity, err := strconv.ParseInt(unit.Quantity, 10, 64)
		_, duplicate := seen[unit.Class]
		if err != nil || duplicate {
			return false
		}
		seen[unit.Class] = quantity
	}
	if total, ok := seen["input_tokens"]; ok {
		text, hasText := seen["input_text_tokens"]
		modality, hasModality := seen["input_image_tokens"]
		if audio, hasAudio := seen["input_audio_tokens"]; hasAudio {
			modality, hasModality = audio, true
		}
		if text > total || modality > total-text || hasText && hasModality && modality != total-text {
			return false
		}
	}
	if charge.CustomerCharge != nil {
		if _, err := strconv.ParseInt(charge.CustomerCharge.AmountMicros, 10, 64); err != nil {
			return false
		}
	}
	return true
}

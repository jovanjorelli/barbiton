package score

import (
	"testing"
)

func TestCuratedPresetBankCount(t *testing.T) {
	if len(CuratedPresets) < 30 {
		t.Fatalf("CuratedPresets count %d < 30", len(CuratedPresets))
	}

	required := []string{
		"808_sub_bass", "moog_acid_303", "reese_bass", "slap_bass", "finger_bass",
		"hyper_saw_lead", "sync_lead", "analog_pluck", "chiptune_square",
		"juno_chorus_pad", "dark_ambient_drone", "warm_analog_strings", "shimmer_pad",
		"rhodes_mk2", "wurlitzer", "dx7_epiano", "grand_piano_sfz",
		"tr808_kit", "tr909_kit", "acoustic_studio_kit", "industrial_glitch_kit",
		"riser_sweep", "white_noise_drop", "laser_zap", "tape_stop",
	}

	for _, name := range required {
		p, ok := GetStudioPreset(name)
		if !ok {
			t.Fatalf("required preset %q not found in CuratedPresets", name)
		}
		if len(p.Parameters) == 0 {
			t.Fatalf("preset %q has empty parameters", name)
		}
	}
}

func TestPresetOverrideParameters(t *testing.T) {
	jsonScore := []byte(`{
		"metadata": {
			"title": "Preset Override Test",
			"bpm": 120,
			"time_signature": "4/4"
		},
		"tracks": [
			{
				"id": "bass",
				"instrument": {
					"preset": "moog_acid_303",
					"parameters": {
						"cutoff": 450,
						"attack": 0.02
					}
				},
				"reverb_send": 0.5,
				"notes": [
					{"time": 0, "duration": 1.0, "pitch": 36, "velocity": 0.9}
				]
			}
		]
	}`)

	sc, err := ParseJSON(jsonScore)
	if err != nil {
		t.Fatalf("failed to parse score with preset: %v", err)
	}

	tr := sc.Tracks[0]
	if tr.Instrument.Type != "synth" {
		t.Fatalf("expected instrument type 'synth', got %q", tr.Instrument.Type)
	}

	params := tr.Instrument.Parameters
	if params["cutoff"] != 450 {
		t.Fatalf("expected overridden cutoff 450, got %v", params["cutoff"])
	}
	if params["attack"] != 0.02 {
		t.Fatalf("expected overridden attack 0.02, got %v", params["attack"])
	}
	if params["resonance"] != 0.85 {
		t.Fatalf("expected default preset resonance 0.85, got %v", params["resonance"])
	}
	if tr.ReverbSend != 0.5 {
		t.Fatalf("expected overridden reverb_send 0.5, got %v", tr.ReverbSend)
	}
}

func TestPresetDirectOpcodeOnTrack(t *testing.T) {
	jsonScore := []byte(`{
		"metadata": {
			"title": "Preset Direct Opcode Test",
			"bpm": 120,
			"time_signature": "4/4"
		},
		"tracks": [
			{
				"id": "keys",
				"preset": "rhodes_mk2",
				"notes": [
					{"time": 0, "duration": 1.0, "pitch": 60, "velocity": 0.8}
				]
			}
		]
	}`)

	sc, err := ParseJSON(jsonScore)
	if err != nil {
		t.Fatalf("failed to parse score with direct preset opcode: %v", err)
	}

	tr := sc.Tracks[0]
	if tr.Instrument.Type != "synth" {
		t.Fatalf("expected instrument type 'synth', got %q", tr.Instrument.Type)
	}
	if tr.Instrument.Parameters["fm_ratio"] != 1.0 {
		t.Fatalf("expected fm_ratio 1.0 from rhodes_mk2, got %v", tr.Instrument.Parameters["fm_ratio"])
	}
}

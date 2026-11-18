package engine

import (
	"testing"

	"barbiton/pkg/score"
)

func TestEngineWithTempoMapAndFermata(t *testing.T) {
	sr := 48000.0
	sc := &score.Score{
		Metadata: score.Metadata{
			Title:         "Tempo Map Test",
			BPM:           120.0,
			TimeSignature: "4/4",
			TempoMap: &score.TempoMapDef{
				Points: []score.TempoPoint{
					{Time: 0.0, BPM: 120.0},
					{Time: 4.0, BPM: 160.0, Curve: "linear", Fermata: 0.5},
					{Time: 8.0, BPM: 90.0, Curve: "bezier", Tension: 0.4, TimeSignature: "7/8"},
				},
			},
		},
		Tracks: []score.Track{
			{
				ID:   "t1",
				Name: "Track 1",
				Instrument: score.InstrumentDef{
					Type: "synth",
					Parameters: map[string]float32{
						"osc1_wave": 0,
					},
				},
				Notes: []score.NoteEvent{
					{Time: 0.0, Duration: 1.0, Pitch: 60, Velocity: 0.8},
					{Time: 4.0, Duration: 1.0, Pitch: 64, Velocity: 0.8},
					{Time: 8.0, Duration: 1.0, Pitch: 67, Velocity: 0.8},
				},
			},
		},
	}

	eng, err := New(sc, sr, 256)
	if err != nil {
		t.Fatalf("New engine failed: %v", err)
	}

	tm := eng.TempoMap()
	if tm == nil {
		t.Fatalf("expected non-nil TempoMap on engine")
	}

	bpm0 := tm.BPMAtSecond(0.0)
	if bpm0 != 120.0 {
		t.Fatalf("bpm at 0s = %v, want 120", bpm0)
	}

	eng.ProcessBlock()
}

func TestEngineTempoMapDynamicBeatRoll(t *testing.T) {
	sr := 48000.0
	sc := &score.Score{
		Metadata: score.Metadata{
			Title:         "BeatRoll Sync",
			BPM:           120.0,
			TimeSignature: "4/4",
			TempoMap: &score.TempoMapDef{
				Points: []score.TempoPoint{
					{Time: 0.0, BPM: 120.0},
					{Time: 4.0, BPM: 180.0, Curve: "linear"},
				},
			},
		},
		Tracks: []score.Track{
			{
				ID: "t1",
				Instrument: score.InstrumentDef{
					Type: "synth",
				},
				Notes: []score.NoteEvent{
					{Time: 0.0, Duration: 2.0, Pitch: 60, Velocity: 0.8},
				},
				TurntableTriggers: []score.TurntableTrigger{
					{Time: 0.5, Type: "beat_roll", Subdivision: "1/16", Duration: 0.5},
				},
			},
		},
	}

	eng, err := New(sc, sr, 256)
	if err != nil {
		t.Fatalf("New engine failed: %v", err)
	}

	for i := 0; i < 200; i++ {
		eng.ProcessBlock()
	}
}

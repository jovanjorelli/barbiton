package score

import (
	"math"
	"testing"
)

func TestChordIntervalsCompleteLibrary(t *testing.T) {
	expected := map[string][]int{
		"maj":  {0, 4, 7},
		"min":  {0, 3, 7},
		"dim":  {0, 3, 6},
		"aug":  {0, 4, 8},
		"sus2": {0, 2, 7},
		"sus4": {0, 5, 7},
		"7":    {0, 4, 7, 10},
		"maj7": {0, 4, 7, 11},
		"min7": {0, 3, 7, 10},
		"m7b5": {0, 3, 6, 10},
		"dim7": {0, 3, 6, 9},
		"9":    {0, 4, 7, 10, 14},
		"maj9": {0, 4, 7, 11, 14},
		"min9": {0, 3, 7, 10, 14},
		"11":   {0, 4, 7, 10, 14, 17},
		"13":   {0, 4, 7, 10, 14, 21},
		"add9": {0, 4, 7, 14},
		"6":    {0, 4, 7, 9},
		"min6": {0, 3, 7, 9},
	}

	for name, want := range expected {
		_, ivs, err := parseChordString("C" + name)
		if err != nil {
			t.Fatalf("failed to parse chord C%s: %v", name, err)
		}
		if len(ivs) != len(want) {
			t.Fatalf("chord %s length got %d, want %d", name, len(ivs), len(want))
		}
		for i := range want {
			if ivs[i] != want[i] {
				t.Fatalf("chord %s interval %d got %d, want %d", name, i, ivs[i], want[i])
			}
		}
	}
}

func TestVoicings(t *testing.T) {
	cMaj7 := []int{60, 64, 67, 71}

	inv1 := applyVoicing(cMaj7, "inversion1")
	if inv1[0] != 64 || inv1[1] != 67 || inv1[2] != 71 || inv1[3] != 72 {
		t.Fatalf("inv1 got %v, want [64 67 71 72]", inv1)
	}

	inv2 := applyVoicing(cMaj7, "inversion2")
	if inv2[0] != 67 || inv2[1] != 71 || inv2[2] != 72 || inv2[3] != 76 {
		t.Fatalf("inv2 got %v, want [67 71 72 76]", inv2)
	}

	inv3 := applyVoicing(cMaj7, "inversion3")
	if inv3[0] != 71 || inv3[1] != 72 || inv3[2] != 76 || inv3[3] != 79 {
		t.Fatalf("inv3 got %v, want [71 72 76 79]", inv3)
	}

	drop2 := applyVoicing(cMaj7, "drop2")
	if drop2[0] != 55 || drop2[1] != 60 || drop2[2] != 64 || drop2[3] != 71 {
		t.Fatalf("drop2 got %v, want [55 60 64 71]", drop2)
	}

	drop3 := applyVoicing(cMaj7, "drop3")
	if drop3[0] != 52 || drop3[1] != 60 || drop3[2] != 67 || drop3[3] != 71 {
		t.Fatalf("drop3 got %v, want [52 60 67 71]", drop3)
	}

	open := applyVoicing(cMaj7, "open")
	if open[0] != 60 || open[1] != 67 || open[2] != 76 || open[3] != 83 {
		t.Fatalf("open got %v, want [60 67 76 83]", open)
	}
}

func TestChordMacroExpansion(t *testing.T) {
	jsonScore := []byte(`{
		"metadata": {
			"title": "Chord Macro Test",
			"bpm": 120,
			"time_signature": "4/4"
		},
		"tracks": [
			{
				"id": "keys",
				"name": "Electric Piano",
				"instrument": {"type": "synth"},
				"chords": [
					{"at": "1:1", "dur": "1m", "chord": "F#m9", "voicing": "drop2", "velocity": 90}
				]
			}
		]
	}`)

	sc, err := ParseJSON(jsonScore)
	if err != nil {
		t.Fatalf("ParseJSON failed: %v", err)
	}

	tr := sc.Tracks[0]
	if len(tr.Notes) != 5 {
		t.Fatalf("expected 5 notes for F#m9 drop2, got %d", len(tr.Notes))
	}

	for _, n := range tr.Notes {
		if math.Abs(n.Time-0.0) > 1e-4 {
			t.Fatalf("note start time want 0.0, got %v", n.Time)
		}
		if math.Abs(n.Duration-2.0) > 1e-4 {
			t.Fatalf("note duration at 120 bpm 4/4 want 2.0s, got %v", n.Duration)
		}
		if n.Velocity < 0.6 || n.Velocity > 0.8 {
			t.Fatalf("note velocity want normalized ~0.708 (90/127), got %v", n.Velocity)
		}
	}
}

func TestDrumPatternMacro(t *testing.T) {
	jsonScore := []byte(`{
		"metadata": {
			"title": "Drum Pattern Test",
			"bpm": 120,
			"time_signature": "4/4"
		},
		"tracks": [
			{
				"id": "drums",
				"name": "Beat",
				"instrument": {"type": "synth"},
				"patterns": [
					{
						"pattern": "x...o...x...o...",
						"mapping": {
							"x": "kick",
							"o": "snare",
							"-": "hihat_closed",
							"*": "hihat_open"
						}
					}
				]
			}
		]
	}`)

	sc, err := ParseJSON(jsonScore)
	if err != nil {
		t.Fatalf("ParseJSON failed: %v", err)
	}

	tr := sc.Tracks[0]
	if len(tr.Notes) != 4 {
		t.Fatalf("expected 4 drum hits, got %d", len(tr.Notes))
	}

	if tr.Notes[0].Pitch != 36 || math.Abs(tr.Notes[0].Time-0.0) > 1e-4 {
		t.Fatalf("hit 0 mismatch: pitch %d, time %v", tr.Notes[0].Pitch, tr.Notes[0].Time)
	}
	if tr.Notes[1].Pitch != 38 || math.Abs(tr.Notes[1].Time-0.5) > 1e-4 {
		t.Fatalf("hit 1 mismatch: pitch %d, time %v", tr.Notes[1].Pitch, tr.Notes[1].Time)
	}
	if tr.Notes[2].Pitch != 36 || math.Abs(tr.Notes[2].Time-1.0) > 1e-4 {
		t.Fatalf("hit 2 mismatch: pitch %d, time %v", tr.Notes[2].Pitch, tr.Notes[2].Time)
	}
	if tr.Notes[3].Pitch != 38 || math.Abs(tr.Notes[3].Time-1.5) > 1e-4 {
		t.Fatalf("hit 3 mismatch: pitch %d, time %v", tr.Notes[3].Pitch, tr.Notes[3].Time)
	}
}

func TestArpeggiatorMacro(t *testing.T) {
	jsonScore := []byte(`{
		"metadata": {
			"title": "Arp Test",
			"bpm": 120,
			"time_signature": "4/4"
		},
		"tracks": [
			{
				"id": "synth_lead",
				"name": "Arp Lead",
				"instrument": {"type": "synth"},
				"chords": [
					{"at": "1:1", "dur": "1m", "chord": "Cmaj"}
				],
				"arpeggio": {
					"pattern": "up-down",
					"rate": "1/16",
					"octaves": 2
				}
			}
		]
	}`)

	sc, err := ParseJSON(jsonScore)
	if err != nil {
		t.Fatalf("ParseJSON failed: %v", err)
	}

	tr := sc.Tracks[0]
	if len(tr.Notes) != 16 {
		t.Fatalf("expected 16 16th-note steps in 1 measure, got %d", len(tr.Notes))
	}

	for i := 1; i < len(tr.Notes); i++ {
		stepDelta := tr.Notes[i].Time - tr.Notes[i-1].Time
		if math.Abs(stepDelta-0.125) > 1e-4 {
			t.Fatalf("step delta at %d want 0.125s, got %v", i, stepDelta)
		}
	}
}

func TestDottedDurationParsing(t *testing.T) {
	bpm := 120.0
	ts := "4/4"
	d4, err := ParseMacroDuration("1/4d", bpm, ts)
	if err != nil {
		t.Fatalf("failed to parse 1/4d: %v", err)
	}
	if math.Abs(d4-0.75) > 1e-6 {
		t.Fatalf("1/4d want 0.75s, got %v", d4)
	}

	d8, err := ParseMacroDuration("1/8d", bpm, ts)
	if err != nil {
		t.Fatalf("failed to parse 1/8d: %v", err)
	}
	if math.Abs(d8-0.375) > 1e-6 {
		t.Fatalf("1/8d want 0.375s, got %v", d8)
	}

	d16, err := ParseMacroDuration("1/16d", bpm, ts)
	if err != nil {
		t.Fatalf("failed to parse 1/16d: %v", err)
	}
	if math.Abs(d16-0.1875) > 1e-6 {
		t.Fatalf("1/16d want 0.1875s, got %v", d16)
	}
}

func TestDrumPatternSubdivision(t *testing.T) {
	jsonScore := []byte(`{
		"metadata": {"title": "Subdiv", "bpm": 120, "time_signature": "4/4"},
		"tracks": [
			{
				"id": "beat",
				"instrument": {"type": "synth"},
				"patterns": [
					{
						"pattern": "x.o.",
						"mapping": {"x": "kick", "o": "snare"},
						"subdivision": "1/16"
					}
				]
			}
		]
	}`)
	sc, err := ParseJSON(jsonScore)
	if err != nil {
		t.Fatalf("ParseJSON failed: %v", err)
	}
	tr := sc.Tracks[0]
	if len(tr.Notes) != 2 {
		t.Fatalf("expected 2 notes, got %d", len(tr.Notes))
	}
	if math.Abs(tr.Notes[0].Time-0.0) > 1e-4 {
		t.Fatalf("note 0 time got %v, want 0.0", tr.Notes[0].Time)
	}
	if math.Abs(tr.Notes[1].Time-0.25) > 1e-4 {
		t.Fatalf("note 1 time got %v, want 0.25 (2 * 1/16 step)", tr.Notes[1].Time)
	}
}

func TestArpeggiatorGateAndRandom(t *testing.T) {
	jsonScore := []byte(`{
		"metadata": {"title": "Arp Gate", "bpm": 120, "time_signature": "4/4"},
		"tracks": [
			{
				"id": "arp",
				"instrument": {"type": "synth"},
				"chord": {"at": "1:1", "dur": "1m", "chord": "Cmaj7"},
				"arpeggio": {
					"pattern": "random",
					"rate": "1/16",
					"octaves": 2,
					"gate": 0.5
				}
			}
		]
	}`)
	sc, err := ParseJSON(jsonScore)
	if err != nil {
		t.Fatalf("ParseJSON failed: %v", err)
	}
	tr := sc.Tracks[0]
	if len(tr.Notes) != 16 {
		t.Fatalf("expected 16 notes, got %d", len(tr.Notes))
	}
	for i, n := range tr.Notes {
		if math.Abs(n.Duration-(0.125*0.5)) > 1e-4 {
			t.Fatalf("note %d duration got %v, want %v", i, n.Duration, 0.125*0.5)
		}
	}
}

func TestMacroTimeInvalidFormat(t *testing.T) {
	_, err1 := ParseMacroTime("foo:bar", 120, "4/4")
	if err1 == nil {
		t.Fatal("expected error for foo:bar")
	}
	_, err2 := ParseMacroTime("1:-2", 120, "4/4")
	if err2 == nil {
		t.Fatal("expected error for 1:-2")
	}
	_, err3 := ParseMacroTime("1:2:3:4", 120, "4/4")
	if err3 == nil {
		t.Fatal("expected error for 1:2:3:4")
	}
}

func TestValidatorCatchesMacroErrors(t *testing.T) {
	sc := &Score{
		Metadata: Metadata{Title: "Bad Chord", BPM: 120, TimeSignature: "4/4"},
		Tracks: []Track{
			{
				ID:         "t1",
				Instrument: InstrumentDef{Type: "synth"},
				Chords: []ChordMacro{
					{At: "1:1", Dur: "1m", Chord: "BadChord123"},
				},
			},
		},
	}
	err := Validate(sc)
	if err == nil {
		t.Fatal("expected Validate to return error for unknown chord")
	}
}

func BenchmarkMacrosExpand(b *testing.B) {
	jsonScore := []byte(`{
		"metadata": {"title": "Bench", "bpm": 120, "time_signature": "4/4"},
		"tracks": [
			{
				"id": "keys",
				"instrument": {"type": "synth"},
				"chords": [
					{"at": "1:1", "dur": "1m", "chord": "F#m9", "voicing": "drop2"},
					{"at": "2:1", "dur": "1m", "chord": "B7", "voicing": "drop3"},
					{"at": "3:1", "dur": "1m", "chord": "Emaj9", "voicing": "open"}
				],
				"patterns": [
					{"pattern": "x...o...x...o...", "mapping": {"x": "kick", "o": "snare"}}
				]
			}
		]
	}`)

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = ParseJSON(jsonScore)
	}
}

package score

import (
	"math"
	"testing"
)

func TestTempoMapLinearAndBezierCurves(t *testing.T) {
	pts := []TempoPoint{
		{Time: 0.0, BPM: 120.0},
		{Time: 8.0, BPM: 160.0, Curve: "linear"},
		{Time: 16.0, BPM: 90.0, Curve: "bezier", Tension: 0.4},
	}

	if err := ValidateTempoPoints(pts); err != nil {
		t.Fatalf("ValidateTempoPoints failed: %v", err)
	}

	tm := NewTempoMap(pts, 120.0, "4/4")

	bpm0 := tm.BPMAtBeat(0.0)
	if bpm0 != 120.0 {
		t.Fatalf("bpm at 0 = %v, want 120", bpm0)
	}

	bpm4 := tm.BPMAtBeat(4.0)
	if bpm4 != 120.0 {
		t.Fatalf("bpm at 4 = %v, want 120", bpm4)
	}

	bpm12 := tm.BPMAtBeat(12.0)
	if math.Abs(bpm12-125.0) > 1.0 {
		t.Fatalf("bpm at 12 linear ramp = %v, want ~125", bpm12)
	}

	s0 := tm.BeatsToSeconds(0.0)
	if s0 != 0 {
		t.Fatalf("seconds at beat 0 = %v, want 0", s0)
	}

	s8 := tm.BeatsToSeconds(8.0)
	expectedS8 := (8.0 * 60.0) / 120.0
	if math.Abs(s8-expectedS8) > 1e-4 {
		t.Fatalf("seconds at beat 8 = %v, want %v", s8, expectedS8)
	}

	bRound := tm.SecondsToBeats(s8)
	if math.Abs(bRound-8.0) > 1e-3 {
		t.Fatalf("round-trip seconds to beats failed: %v, want 8", bRound)
	}
}

func TestTempoMapTimeSignatureAndFermata(t *testing.T) {
	pts := []TempoPoint{
		{Time: 0.0, BPM: 120.0, TimeSignature: "4/4"},
		{Time: 4.0, BPM: 120.0, TimeSignature: "7/8", Fermata: 1.5},
		{Time: 11.0, BPM: 140.0, TimeSignature: "3/4"},
	}

	tm := NewTempoMap(pts, 120.0, "4/4")

	n0, d0, s0 := tm.TimeSignatureAtBeat(2.0)
	if n0 != 4 || d0 != 4 || s0 != "4/4" {
		t.Fatalf("timesig at beat 2 = %s, want 4/4", s0)
	}

	n1, d1, s1 := tm.TimeSignatureAtBeat(6.0)
	if n1 != 7 || d1 != 8 || s1 != "7/8" {
		t.Fatalf("timesig at beat 6 = %s, want 7/8", s1)
	}

	n2, d2, s2 := tm.TimeSignatureAtBeat(12.0)
	if n2 != 3 || d2 != 4 || s2 != "3/4" {
		t.Fatalf("timesig at beat 12 = %s, want 3/4", s2)
	}

	sBeforeFermata := (4.0 * 60.0) / 120.0
	sAtFermata := tm.BeatsToSeconds(4.0)
	if math.Abs((sAtFermata-sBeforeFermata)-1.5) > 1e-4 {
		t.Fatalf("fermata hold failed: diff = %v, want 1.5", sAtFermata-sBeforeFermata)
	}

	bDuring := tm.SecondsToBeats(sBeforeFermata + 0.5)
	if bDuring != 4.0 {
		t.Fatalf("seconds to beats during fermata = %v, want 4.0", bDuring)
	}

	bpmDuring := tm.BPMAtSecond(sBeforeFermata + 0.5)
	if bpmDuring != 120.0 {
		t.Fatalf("bpm during fermata = %v, want 120.0", bpmDuring)
	}
}

func TestApplyTempoMapAllEventTypes(t *testing.T) {
	sc := &Score{
		TempoMap: []TempoPoint{
			{Time: 0.0, BPM: 60.0},
			{Time: 4.0, BPM: 120.0},
		},
		Tracks: []Track{
			{
				Notes: []NoteEvent{
					{Time: 2.0, Duration: 1.0, Pitch: 60},
				},
				Pedal: []PedalEvent{
					{Time: 2.0, Down: true},
				},
				CC: []CCEvent{
					{Time: 2.0, Controller: 1, Value: 64},
				},
				TurntableTriggers: []TurntableTrigger{
					{Time: 2.0, Duration: 1.0, Type: "scratch"},
				},
				Automation: AutomationMap{
					"volume": AutomationTrack{
						{Time: 2.0, Value: 0.8},
					},
				},
			},
		},
	}

	sc.ApplyTempoMap()

	tr := &sc.Tracks[0]
	if math.Abs(tr.Notes[0].Time-2.0) > 1e-4 {
		t.Fatalf("note time = %v, want 2.0s", tr.Notes[0].Time)
	}
	if math.Abs(tr.Pedal[0].Time-2.0) > 1e-4 {
		t.Fatalf("pedal time = %v, want 2.0s", tr.Pedal[0].Time)
	}
	if math.Abs(tr.CC[0].Time-2.0) > 1e-4 {
		t.Fatalf("cc time = %v, want 2.0s", tr.CC[0].Time)
	}
	if math.Abs(tr.TurntableTriggers[0].Time-2.0) > 1e-4 {
		t.Fatalf("turntable trigger time = %v, want 2.0s", tr.TurntableTriggers[0].Time)
	}
	if math.Abs(tr.Automation["volume"][0].Time-2.0) > 1e-4 {
		t.Fatalf("automation time = %v, want 2.0s", tr.Automation["volume"][0].Time)
	}
}

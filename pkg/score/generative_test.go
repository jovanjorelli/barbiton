package score

import (
	"reflect"
	"testing"
)

func TestSixteenScaleModes(t *testing.T) {
	modes := []ScaleMode{
		ScaleMajor,
		ScaleMinor,
		ScaleDorian,
		ScalePhrygian,
		ScaleLydian,
		ScaleMixolydian,
		ScaleLocrian,
		ScaleHarmonicMinor,
		ScaleMelodicMinor,
		ScalePentatonic,
		ScaleBlues,
		ScaleHirajoshi,
		ScaleInsen,
		ScaleHungarianGypsy,
		ScaleWholeTone,
		ScaleChromatic,
	}

	if len(modes) != 16 {
		t.Fatalf("expected 16 modes, got %d", len(modes))
	}

	for _, m := range modes {
		name := m.String()
		parsed := ParseScaleMode(name)
		if parsed != m {
			t.Fatalf("mode %s parsed as %s", name, parsed)
		}
		intervals := m.Intervals()
		if len(intervals) < 5 || len(intervals) > 12 {
			t.Fatalf("mode %s has unexpected intervals count: %d", name, len(intervals))
		}
	}
}

func TestScaleQuantizer(t *testing.T) {
	qMajor := QuantizePitch(61, 60, ScaleMajor)
	if qMajor != 60 && qMajor != 62 {
		t.Fatalf("C#4 quantized to C Major should be C4 or D4, got %d", qMajor)
	}

	qMinor := QuantizePitch(63, 60, ScaleMinor)
	if qMinor != 63 {
		t.Fatalf("Eb4 in C Minor should stay Eb4 (63), got %d", qMinor)
	}

	qHirajoshi := QuantizePitch(65, 60, ScaleHirajoshi)
	if qHirajoshi != 63 && qHirajoshi != 67 {
		t.Fatalf("F4 quantized to C Hirajoshi (0, 2, 3, 7, 8) should be 63 or 67, got %d", qHirajoshi)
	}

	deg0 := ScaleDegree(0, 5, 0, ScaleMajor)
	if deg0 != 60 {
		t.Fatalf("C Major degree 0 octave 5 = %d, want 60", deg0)
	}

	notes := []NoteEvent{
		{Pitch: 61, Time: 0, Duration: 1, Velocity: 0.8},
		{Pitch: 63, Time: 1, Duration: 1, Velocity: 0.8},
	}
	qNotes := QuantizeNotes(notes, 0, ScaleMajor)
	if len(qNotes) != 2 || (qNotes[0].Pitch != 60 && qNotes[0].Pitch != 62) {
		t.Fatalf("QuantizeNotes unexpected: %+v", qNotes)
	}
}

func TestEuclideanRhythms(t *testing.T) {
	tresillo := Tresillo()
	if len(tresillo) != 8 {
		t.Fatalf("tresillo length = %d, want 8", len(tresillo))
	}
	hits := 0
	for _, h := range tresillo {
		if h {
			hits++
		}
	}
	if hits != 3 {
		t.Fatalf("tresillo hits = %d, want 3", hits)
	}

	expectedTresillo := []bool{true, false, false, true, false, false, true, false}
	if !reflect.DeepEqual(tresillo, expectedTresillo) {
		t.Fatalf("tresillo pattern = %v, want %v", tresillo, expectedTresillo)
	}

	cinquillo := Cinquillo()
	expectedCinquillo := []bool{true, false, true, true, false, true, true, false}
	if !reflect.DeepEqual(cinquillo, expectedCinquillo) {
		t.Fatalf("cinquillo pattern = %v, want %v", cinquillo, expectedCinquillo)
	}

	bossa := BossaNova()
	expectedBossa := []bool{true, false, false, true, false, false, true, false, false, true, false, false, true, false, false, false}
	if !reflect.DeepEqual(bossa, expectedBossa) {
		t.Fatalf("bossa pattern = %v, want %v", bossa, expectedBossa)
	}

	eFull := Euclidean(4, 4, 0)
	expectedFull := []bool{true, true, true, true}
	if !reflect.DeepEqual(eFull, expectedFull) {
		t.Fatalf("E(4,4) = %v, want %v", eFull, expectedFull)
	}

	eEmpty := Euclidean(0, 4, 0)
	expectedEmpty := []bool{false, false, false, false}
	if !reflect.DeepEqual(eEmpty, expectedEmpty) {
		t.Fatalf("E(0,4) = %v, want %v", eEmpty, expectedEmpty)
	}

	genNotes := GenerateEuclideanNotes(3, 8, 0.5, 36, 0.9, 0)
	if len(genNotes) != 3 {
		t.Fatalf("GenerateEuclideanNotes notes count = %d, want 3", len(genNotes))
	}
}

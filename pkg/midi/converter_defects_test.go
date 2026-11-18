package midi

import (
	"testing"
)

func TestDefect8MIDIGMMappings(t *testing.T) {
	for p := 0; p <= 15; p++ {
		inst := mapGMInstrument(p, false)
		if inst.Type != "synth" {
			t.Fatalf("program %d type want synth, got %s", p, inst.Type)
		}
		if inst.Preset != "rhodes_mk2" {
			t.Fatalf("program %d preset want rhodes_mk2, got %s", p, inst.Preset)
		}
		if inst.File != "" {
			t.Fatalf("program %d has lingering file reference %s", p, inst.File)
		}
		if eng := GMEngineForProgram(p, false); eng != "synth" {
			t.Fatalf("program %d GMEngineForProgram want synth, got %s", p, eng)
		}
	}

	for p := 64; p <= 79; p++ {
		inst := mapGMInstrument(p, false)
		if inst.Type != "synth" {
			t.Fatalf("wind program %d type want synth, got %s", p, inst.Type)
		}
		if inst.Preset != "poly_brass_lead" {
			t.Fatalf("wind program %d preset want poly_brass_lead, got %s", p, inst.Preset)
		}
	}

	percInst := mapGMInstrument(0, true)
	if percInst.Type != "synth" {
		t.Fatalf("percussion type want synth, got %s", percInst.Type)
	}
	if percInst.Preset != "tr909_kit" {
		t.Fatalf("percussion preset want tr909_kit, got %s", percInst.Preset)
	}
	if eng := GMEngineForProgram(0, true); eng != "synth" {
		t.Fatalf("percussion GMEngineForProgram want synth, got %s", eng)
	}

	f := &File{
		Header: Header{Format: 1, Tracks: 1, TicksPerQuarter: 480},
		Tracks: [][]Event{{
			{Tick: 0, Type: EventMeta, Data1: MetaTempo, Data: be24(500000)},
			{Tick: 0, Type: EventProgramChange, Channel: 9, Data1: 0},
			{Tick: 0, Type: EventNoteOn, Channel: 9, Data1: 36, Data2: 100},
			{Tick: 240, Type: EventNoteOff, Channel: 9, Data1: 36, Data2: 0},
			{Tick: 480, Type: EventMeta, Data1: MetaEndOfTrack},
		}},
	}
	sc, err := ToScore(f)
	if err != nil {
		t.Fatalf("ToScore failed: %v", err)
	}
	foundPerc := false
	for _, tr := range sc.Tracks {
		if tr.Instrument.Preset == "tr909_kit" && tr.Instrument.Type == "synth" {
			foundPerc = true
			break
		}
	}
	if !foundPerc {
		t.Fatal("channel 10 (drums) track was not mapped to tr909_kit synth")
	}
}

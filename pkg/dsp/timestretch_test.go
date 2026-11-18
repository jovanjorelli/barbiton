package dsp

import (
	"math"
	"testing"
)

func TestTimeStretcherRanges(t *testing.T) {
	ts := NewTimeStretcher(48000)

	ts.SetTempo(0.1)
	if ts.Tempo() != 0.25 {
		t.Fatalf("clamped tempo min = %v, want 0.25", ts.Tempo())
	}
	ts.SetTempo(5.0)
	if ts.Tempo() != 4.0 {
		t.Fatalf("clamped tempo max = %v, want 4.0", ts.Tempo())
	}
	ts.SetTempo(1.5)
	if ts.Tempo() != 1.5 {
		t.Fatalf("tempo = %v, want 1.5", ts.Tempo())
	}

	ts.SetPitchSemitones(-30.0)
	if ts.PitchSemitones() != -24.0 {
		t.Fatalf("clamped pitch min = %v, want -24", ts.PitchSemitones())
	}
	ts.SetPitchSemitones(35.0)
	if ts.PitchSemitones() != 24.0 {
		t.Fatalf("clamped pitch max = %v, want 24", ts.PitchSemitones())
	}
	ts.SetPitchSemitones(7.0)
	if ts.PitchSemitones() != 7.0 {
		t.Fatalf("pitch = %v, want 7.0", ts.PitchSemitones())
	}
}

func TestTimeStretcherProcessAndZeroAlloc(t *testing.T) {
	sr := 48000.0
	ts := NewTimeStretcher(sr)
	ts.SetTempo(1.2)
	ts.SetPitchSemitones(2.0)

	n := 512
	inL := make([]float32, n)
	inR := make([]float32, n)
	outL := make([]float32, n)
	outR := make([]float32, n)

	for i := 0; i < n; i++ {
		val := float32(math.Sin(2.0 * math.Pi * 440.0 * float64(i) / sr))
		inL[i] = val
		inR[i] = val
	}

	for k := 0; k < 10; k++ {
		ts.ProcessStereo(inL, inR, outL, outR)
	}

	allocs := testing.AllocsPerRun(100, func() {
		ts.ProcessStereo(inL, inR, outL, outR)
	})
	if allocs != 0 {
		t.Fatalf("TimeStretcher ProcessStereo allocs = %v, want 0", allocs)
	}
}

func TestStretchAudioHelper(t *testing.T) {
	sr := 48000.0
	in := make([]float32, 48000)
	for i := range in {
		in[i] = float32(math.Sin(2.0 * math.Pi * 440.0 * float64(i) / sr))
	}

	outSlower := StretchAudio(in, 0.5, 0.0, sr)
	if len(outSlower) < len(in) {
		t.Fatalf("slower tempo should produce longer output, got len=%d vs in=%d", len(outSlower), len(in))
	}

	outPitched := StretchAudio(in[:10000], 1.0, 12.0, sr)
	if len(outPitched) == 0 {
		t.Fatalf("octave pitch shifted produced 0 samples")
	}

	empty := StretchAudio(nil, 1.0, 0.0, sr)
	if empty != nil {
		t.Fatalf("empty input should return nil")
	}
}

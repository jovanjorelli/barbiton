package synth

import (
	"math"
	"testing"

	"barbiton/pkg/dsp"
)

func TestFilterWDFLadderSynth(t *testing.T) {
	s := New(48000)
	s.SetParameters(map[string]float32{
		"filter_type":      float32(FilterWDFLadder),
		"cutoff":           1000.0,
		"resonance":        0.4,
		"filter_temp":      300.0,
		"filter_env_depth": 2.0,
	})

	s.NoteOn(60, 0.8)

	buf := dsp.NewStereoBuffer(256)
	buf.SetLen(256)
	s.Process(buf, float64(buf.Len())/48000.0)

	var maxVal float32
	for i := 0; i < buf.Len(); i++ {
		v := float32(math.Abs(float64(buf.Left[i])))
		if v > maxVal {
			maxVal = v
		}
	}
	if maxVal <= 0 || maxVal > 2.0 {
		t.Fatalf("WDF ladder synth output out of range: %v", maxVal)
	}

	s.SetParameters(map[string]float32{
		"filter_type": float32(FilterWDFLadder),
		"synth_mode":  3,
		"cutoff":      2000.0,
	})
	s.NoteOn(64, 0.9)
	s.Process(buf, float64(buf.Len())/48000.0)

	s.NoteOff(60)
	s.NoteOff(64)
}

func TestFilterWDFLadderZeroAlloc(t *testing.T) {
	s := New(48000)
	s.SetParameters(map[string]float32{
		"filter_type": float32(FilterWDFLadder),
		"cutoff":      1500.0,
		"resonance":   0.5,
	})
	s.NoteOn(60, 0.8)

	buf := dsp.NewStereoBuffer(256)
	buf.SetLen(256)
	dt := float64(buf.Len()) / 48000.0

	allocs := testing.AllocsPerRun(100, func() {
		s.Process(buf, dt)
	})
	if allocs != 0 {
		t.Fatalf("FilterWDFLadder synth Process allocs = %v, want 0", allocs)
	}
}

func TestWavetablePanSpreadStereo(t *testing.T) {
	s := New(48000)
	s.SetParameters(map[string]float32{
		"synth_mode":   3,
		"filter_type":  float32(FilterWDFLadder),
		"cutoff":       3000.0,
		"pan_spread":   0.8,
		"unison_count": 1,
	})
	s.NoteOn(60, 0.8)

	buf := dsp.NewStereoBuffer(512)
	buf.SetLen(512)
	s.Process(buf, float64(buf.Len())/48000.0)

	var hasL, hasR bool
	for i := 0; i < buf.Len(); i++ {
		if math.Abs(float64(buf.Left[i])) > 1e-4 {
			hasL = true
		}
		if math.Abs(float64(buf.Right[i])) > 1e-4 {
			hasR = true
		}
	}
	if !hasL || !hasR {
		t.Fatalf("wavetable with pan_spread must have signal on both channels: L=%v, R=%v", hasL, hasR)
	}
	s.NoteOff(60)
}

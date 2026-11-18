package sampler

import (
	"math"
	"testing"

	"barbiton/pkg/dsp"
)

func TestGranularSynthesisEngine(t *testing.T) {
	sr := 48000.0
	frames := 48000
	samples := make([]float32, frames)
	for i := 0; i < frames; i++ {
		samples[i] = float32(math.Sin(2.0 * math.Pi * 440.0 * float64(i) / sr))
	}
	sd := &SampleData{
		Samples:    samples,
		SampleRate: int(sr),
		Channels:   1,
	}

	cfg := DefaultGranularConfig()
	cfg.GrainSizeMs = 25.0
	cfg.Density = 50.0
	cfg.SprayMs = 5.0
	cfg.PitchJitter = 1.0
	cfg.PanSpread = 0.8
	cfg.WindowType = "hann"

	g := NewGranular(sd, sr, cfg)
	g.NoteOn(60, 0.9)

	buf := dsp.NewStereoBuffer(1024)
	buf.SetLen(1024)
	g.Process(buf, 1024.0/sr)

	var hasOutput bool
	for i := 0; i < buf.Len(); i++ {
		if math.Abs(float64(buf.Left[i])) > 1e-4 || math.Abs(float64(buf.Right[i])) > 1e-4 {
			hasOutput = true
			break
		}
	}
	if !hasOutput {
		t.Fatalf("granular output is completely silent")
	}

	cfg.WindowType = "gauss"
	cfg.Reverse = true
	g.SetConfig(cfg)
	buf.Clear()
	buf.SetLen(1024)
	g.Process(buf, 1024.0/sr)

	g.NoteOff(60)
}

func TestGranularZeroAllocations(t *testing.T) {
	sr := 48000.0
	frames := 24000
	samples := make([]float32, frames)
	for i := 0; i < frames; i++ {
		samples[i] = float32(math.Sin(2.0 * math.Pi * 220.0 * float64(i) / sr))
	}
	sd := &SampleData{
		Samples:    samples,
		SampleRate: int(sr),
		Channels:   1,
	}

	g := NewGranular(sd, sr, DefaultGranularConfig())
	g.NoteOn(60, 0.8)

	buf := dsp.NewStereoBuffer(512)
	buf.SetLen(512)
	dt := 512.0 / sr

	g.Process(buf, dt)

	allocs := testing.AllocsPerRun(100, func() {
		g.Process(buf, dt)
	})
	if allocs != 0 {
		t.Fatalf("Granular Process allocs = %v, want 0", allocs)
	}
}

func TestGranularPoisonAndSubnormalStability(t *testing.T) {
	sr := 48000.0
	poisonValues := []float32{
		float32(math.NaN()),
		float32(math.Inf(1)),
		float32(math.Inf(-1)),
		1e-35,
		-1e-35,
		1e-38,
		-1e-38,
		0.0,
		100.0,
		-100.0,
	}

	frames := 1024
	samples := make([]float32, frames)
	for i := range samples {
		samples[i] = 0.5
	}
	sd := &SampleData{
		Samples:    samples,
		SampleRate: int(sr),
		Channels:   1,
	}

	g := NewGranular(sd, sr, DefaultGranularConfig())
	g.NoteOn(60, 1.0)

	buf := dsp.NewStereoBuffer(256)
	buf.SetLen(256)
	dt := 256.0 / sr

	for _, p := range poisonValues {
		for i := 0; i < 256; i++ {
			buf.Left[i] = p
			buf.Right[i] = p
		}
		g.Process(buf, dt)
		for i := 0; i < 256; i++ {
			if math.IsNaN(float64(buf.Left[i])) || math.IsInf(float64(buf.Left[i]), 0) {
				t.Fatalf("Granular produced non-finite L %v on poison %v", buf.Left[i], p)
			}
			if math.IsNaN(float64(buf.Right[i])) || math.IsInf(float64(buf.Right[i]), 0) {
				t.Fatalf("Granular produced non-finite R %v on poison %v", buf.Right[i], p)
			}
			if buf.Left[i] < -10.0 || buf.Left[i] > 10.0 {
				t.Fatalf("Granular L out of bounds [-10, 10]: %v on poison %v", buf.Left[i], p)
			}
			if buf.Right[i] < -10.0 || buf.Right[i] > 10.0 {
				t.Fatalf("Granular R out of bounds [-10, 10]: %v on poison %v", buf.Right[i], p)
			}
		}
	}
}

func BenchmarkGranularProcess(b *testing.B) {
	sr := 48000.0
	frames := 24000
	samples := make([]float32, frames)
	for i := 0; i < frames; i++ {
		samples[i] = float32(math.Sin(2.0 * math.Pi * 220.0 * float64(i) / sr))
	}
	sd := &SampleData{
		Samples:    samples,
		SampleRate: int(sr),
		Channels:   1,
	}

	g := NewGranular(sd, sr, DefaultGranularConfig())
	g.NoteOn(60, 0.8)

	buf := dsp.NewStereoBuffer(512)
	buf.SetLen(512)
	dt := 512.0 / sr

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		g.Process(buf, dt)
	}
}

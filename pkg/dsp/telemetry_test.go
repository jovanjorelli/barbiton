package dsp

import (
	"math"
	"testing"
)

func TestTelemetryKWeightCoeffs(t *testing.T) {
	sr := 48000.0
	pre := newPreFilter(sr)
	if math.Abs(pre.b0-1.53512485958697) > 1e-12 {
		t.Fatalf("pre b0 mismatch: got %v, want 1.53512485958697", pre.b0)
	}
	if math.Abs(pre.b1 - -2.69169618940638) > 1e-12 {
		t.Fatalf("pre b1 mismatch: got %v, want -2.69169618940638", pre.b1)
	}
	if math.Abs(pre.b2-1.19839281085285) > 1e-12 {
		t.Fatalf("pre b2 mismatch: got %v, want 1.19839281085285", pre.b2)
	}
	if math.Abs(pre.a1 - -1.69065929318241) > 1e-12 {
		t.Fatalf("pre a1 mismatch: got %v, want -1.69065929318241", pre.a1)
	}
	if math.Abs(pre.a2-0.73248077421585) > 1e-12 {
		t.Fatalf("pre a2 mismatch: got %v, want 0.73248077421585", pre.a2)
	}

	rlb := newRLBFilter(sr)
	if math.Abs(rlb.b0-1.0) > 1e-12 {
		t.Fatalf("rlb b0 mismatch: got %v, want 1.0", rlb.b0)
	}
	if math.Abs(rlb.b1 - -2.0) > 1e-12 {
		t.Fatalf("rlb b1 mismatch: got %v, want -2.0", rlb.b1)
	}
	if math.Abs(rlb.b2-1.0) > 1e-12 {
		t.Fatalf("rlb b2 mismatch: got %v, want 1.0", rlb.b2)
	}
	if math.Abs(rlb.a1 - -1.99004745483398) > 1e-12 {
		t.Fatalf("rlb a1 mismatch: got %v, want -1.99004745483398", rlb.a1)
	}
	if math.Abs(rlb.a2-0.99007225034108) > 1e-12 {
		t.Fatalf("rlb a2 mismatch: got %v, want 0.99007225034108", rlb.a2)
	}
}

func TestTelemetryTruePeakInterSample(t *testing.T) {
	sr := 48000.0
	a := NewTelemetryAnalyzer(sr)

	signal := []float32{
		0.0, 1.0, 1.0, 0.0, 0.0, 0.0, 0.0, 0.0,
		0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0,
	}
	for _, v := range signal {
		a.ProcessFrame(v, v)
	}

	rep := a.Report()
	if rep.Peak.SamplePeakDBFS > 0.05 {
		t.Fatalf("sample peak exceeds 0 dBFS: %v", rep.Peak.SamplePeakDBFS)
	}
	if rep.Peak.TruePeakDBFS <= rep.Peak.SamplePeakDBFS {
		t.Fatalf("true peak (%v) failed to detect inter-sample peak above sample peak (%v)",
			rep.Peak.TruePeakDBFS, rep.Peak.SamplePeakDBFS)
	}
	if rep.Peak.TruePeakDBFS < 1.5 {
		t.Fatalf("true peak under-detected: got %v dBFS, want >= 1.5 dBFS", rep.Peak.TruePeakDBFS)
	}
}

func TestTelemetryGating(t *testing.T) {
	sr := 48000.0
	a := NewTelemetryAnalyzer(sr)

	silenceSeconds := 2.0
	silenceFrames := int(silenceSeconds * sr)
	for i := 0; i < silenceFrames; i++ {
		a.ProcessFrame(1e-5, 1e-5)
	}

	toneSeconds := 3.0
	toneFrames := int(toneSeconds * sr)
	omega := 2.0 * math.Pi * 1000.0 / sr
	amp := float32(0.5)
	for i := 0; i < toneFrames; i++ {
		s := amp * float32(math.Sin(float64(i)*omega))
		a.ProcessFrame(s, s)
	}

	rep := a.Report()
	if rep.Loudness.IntegratedLUFS < -25.0 || rep.Loudness.IntegratedLUFS > -5.0 {
		t.Fatalf("integrated LUFS out of expected range for 0.5 amplitude sine: got %v", rep.Loudness.IntegratedLUFS)
	}
}

func TestTelemetryPhaseCorrelation(t *testing.T) {
	sr := 48000.0

	aMono := NewTelemetryAnalyzer(sr)
	for i := 0; i < 4800; i++ {
		v := float32(math.Sin(float64(i) * 0.1))
		aMono.ProcessFrame(v, v)
	}
	repMono := aMono.Report()
	if math.Abs(repMono.Phase.Correlation-1.0) > 0.01 {
		t.Fatalf("mono correlation want 1.0, got %v", repMono.Phase.Correlation)
	}

	aAnti := NewTelemetryAnalyzer(sr)
	for i := 0; i < 4800; i++ {
		v := float32(math.Sin(float64(i) * 0.1))
		aAnti.ProcessFrame(v, -v)
	}
	repAnti := aAnti.Report()
	if math.Abs(repAnti.Phase.Correlation - -1.0) > 0.01 {
		t.Fatalf("anti-phase correlation want -1.0, got %v", repAnti.Phase.Correlation)
	}
}

func TestTelemetrySpectralProfile(t *testing.T) {
	sr := 48000.0
	a := NewTelemetryAnalyzer(sr)

	omegaLow := 2.0 * math.Pi * 150.0 / sr
	frames := 48000
	for i := 0; i < frames; i++ {
		v := 0.8 * float32(math.Sin(float64(i)*omegaLow))
		a.ProcessFrame(v, v)
	}

	rep := a.Report()
	if rep.Spectrum.Low.Percentage < 50.0 {
		t.Fatalf("expected energy to dominate Low band (<250Hz), got %v%%", rep.Spectrum.Low.Percentage)
	}
}

func TestTelemetryClippedSamplesBothChannels(t *testing.T) {
	sr := 48000.0
	a := NewTelemetryAnalyzer(sr)
	a.ProcessFrame(1.2, 1.2)
	rep := a.Report()
	if rep.Peak.ClippedSamples != 2 {
		t.Fatalf("expected 2 clipped samples, got %d", rep.Peak.ClippedSamples)
	}
}

func TestTelemetryShortSignalSpectrum(t *testing.T) {
	sr := 48000.0
	a := NewTelemetryAnalyzer(sr)
	omegaLow := 2.0 * math.Pi * 150.0 / sr
	for i := 0; i < 500; i++ {
		v := 0.8 * float32(math.Sin(float64(i)*omegaLow))
		a.ProcessFrame(v, v)
	}
	rep := a.Report()
	if rep.Spectrum.Low.Percentage < 30.0 {
		t.Fatalf("short signal spectrum expected Low band percentage > 30, got %v%%", rep.Spectrum.Low.Percentage)
	}
}

func TestTelemetryDCSignal(t *testing.T) {
	sr := 48000.0
	a := NewTelemetryAnalyzer(sr)
	for i := 0; i < 4800; i++ {
		a.ProcessFrame(0.4, 0.4)
	}
	rep := a.Report()
	if math.Abs(rep.DCOffset.Left-0.4) > 1e-4 {
		t.Fatalf("DC offset left want 0.4, got %v", rep.DCOffset.Left)
	}
	if math.Abs(rep.DCOffset.Right-0.4) > 1e-4 {
		t.Fatalf("DC offset right want 0.4, got %v", rep.DCOffset.Right)
	}
	if rep.Phase.Correlation != 1.0 {
		t.Fatalf("DC offset correlation want 1.0, got %v", rep.Phase.Correlation)
	}
}

func TestTelemetryZeroAlloc(t *testing.T) {
	sr := 48000.0
	a := NewTelemetryAnalyzer(sr)
	bufInter := make([]float32, 512)
	left := make([]float32, 256)
	right := make([]float32, 256)

	for i := 0; i < 100; i++ {
		a.ProcessInterleaved(bufInter)
		a.ProcessStereo(left, right)
	}

	allocsInter := testing.AllocsPerRun(100, func() {
		a.ProcessInterleaved(bufInter)
	})
	if allocsInter != 0 {
		t.Fatalf("Telemetry.ProcessInterleaved allocated %g heap objects, want 0", allocsInter)
	}

	allocsStereo := testing.AllocsPerRun(100, func() {
		a.ProcessStereo(left, right)
	})
	if allocsStereo != 0 {
		t.Fatalf("Telemetry.ProcessStereo allocated %g heap objects, want 0", allocsStereo)
	}

	allocsFrame := testing.AllocsPerRun(1000, func() {
		a.ProcessFrame(0.5, -0.5)
	})
	if allocsFrame != 0 {
		t.Fatalf("Telemetry.ProcessFrame allocated %g heap objects, want 0", allocsFrame)
	}
}

func BenchmarkTelemetryProcess(b *testing.B) {
	a := NewTelemetryAnalyzer(48000)
	buf := make([]float32, 512)
	for i := range buf {
		buf[i] = 0.5
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a.ProcessInterleaved(buf)
	}
}

package dsp

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"barbiton/pkg/wav"
)

func ensureCabinetWAVFile(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", "test_data", "samples", "cabinet.wav")
	abs, err := filepath.Abs(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(abs); err == nil {
		return abs
	}
	dir := filepath.Dir(abs)
	_ = os.MkdirAll(dir, 0o755)

	f, err := os.Create(abs)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	w, err := wav.NewWriter(f, wav.PCM16, 48000, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	ir, _ := defaultCabinetIR(48000)
	frames := len(ir)
	if frames > 1024 {
		frames = 1024
	}
	if _, err := w.WriteFrames(ir[:frames]); err != nil {
		t.Fatal(err)
	}
	return abs
}

func TestCabinetDiracDelta(t *testing.T) {
	sr := 48000.0
	cab := NewCabinet(sr)
	irLen := 256
	testIR := make([]float32, irLen)
	for i := 0; i < irLen; i++ {
		testIR[i] = float32(math.Sin(float64(i)*0.1)) * float32(math.Exp(-float64(i)*0.02))
	}
	cab.SetImpulseResponse(testIR, testIR)

	outL := make([]float32, irLen)
	outR := make([]float32, irLen)
	for i := 0; i < irLen; i++ {
		var in float32
		if i == 0 {
			in = 1.0
		}
		outL[i], outR[i] = cab.ProcessFrame(in, in)
	}

	if math.Abs(float64(outL[0]-testIR[0])) > 1e-4 {
		t.Fatalf("zero latency violated at sample 0: got %g, want %g", outL[0], testIR[0])
	}
	for i := 0; i < irLen; i++ {
		diffL := math.Abs(float64(outL[i] - testIR[i]))
		diffR := math.Abs(float64(outR[i] - testIR[i]))
		if diffL > 1e-3 || diffR > 1e-3 {
			t.Fatalf("mismatch at sample %d: got (%g, %g), want %g", i, outL[i], outR[i], testIR[i])
		}
	}
}

func TestCabinetWrapAroundAliasing(t *testing.T) {
	sr := 48000.0
	cab := NewCabinet(sr)
	irLen := 512
	testIR := make([]float32, irLen)
	testIR[irLen-1] = 0.5
	cab.SetImpulseResponse(testIR, testIR)

	for i := 0; i < 64; i++ {
		var in float32
		if i == 0 {
			in = 1.0
		}
		oL, _ := cab.ProcessFrame(in, in)
		if i < irLen-1 && math.Abs(float64(oL)) > 1e-3 {
			t.Fatalf("wrap-around aliasing detected at sample %d before IR tail: got %g", i, oL)
		}
	}
}

func TestCabinetLoadWAVFile(t *testing.T) {
	path := ensureCabinetWAVFile(t)
	cab := NewCabinet(48000)
	if err := cab.LoadIRFile(path); err != nil {
		t.Fatalf("failed to load WAV IR from %s: %v", path, err)
	}

	oL, oR := cab.ProcessFrame(1.0, 1.0)
	if math.IsNaN(float64(oL)) || math.IsInf(float64(oL), 0) {
		t.Fatalf("non-finite left: %g", oL)
	}
	if math.IsNaN(float64(oR)) || math.IsInf(float64(oR), 0) {
		t.Fatalf("non-finite right: %g", oR)
	}
}

func TestCabinetNaNInIRSanitization(t *testing.T) {
	cab := NewCabinet(48000)
	badIR := []float32{float32(math.NaN()), float32(math.Inf(1)), 0.5, 0.25}
	cab.SetImpulseResponse(badIR, badIR)
	oL, oR := cab.ProcessFrame(1.0, 1.0)
	if math.IsNaN(float64(oL)) || math.IsInf(float64(oL), 0) {
		t.Fatalf("expected finite output with NaN in IR, got %g", oL)
	}
	if math.IsNaN(float64(oR)) || math.IsInf(float64(oR), 0) {
		t.Fatalf("expected finite output with NaN in IR, got %g", oR)
	}
}

func TestCabinetResampleOddSampleRates(t *testing.T) {
	cab := NewCabinet(48000)
	raw := []float32{0.5, 0.4, 0.3, 0.2, 0.1, 0.0}
	resampled := resampleLinear(raw, 22050, 48000)
	if len(resampled) <= len(raw) {
		t.Fatalf("upsampled length got %d, want > %d", len(resampled), len(raw))
	}
	cab.SetImpulseResponse(resampled, resampled)
	oL, _ := cab.ProcessFrame(1.0, 1.0)
	if math.IsNaN(float64(oL)) {
		t.Fatal("expected finite output")
	}
	resampledDown := resampleLinear(raw, 88200, 48000)
	if len(resampledDown) >= len(raw) {
		t.Fatalf("downsampled length got %d, want < %d", len(resampledDown), len(raw))
	}
	safe := resampleLinear(raw, 0, 48000)
	if len(safe) != len(raw) {
		t.Fatalf("safe fallback length got %d, want %d", len(safe), len(raw))
	}
}

func TestCabinetZeroAlloc(t *testing.T) {
	sr := 48000.0
	cab := NewCabinet(sr)
	inL := make([]float32, 256)
	inR := make([]float32, 256)
	outL := make([]float32, 256)
	outR := make([]float32, 256)
	inter := make([]float32, 512)

	for i := 0; i < 20; i++ {
		cab.Process(inL, inR, outL, outR)
		cab.ProcessInterleaved(inter, inter)
	}

	allocsProcess := testing.AllocsPerRun(100, func() {
		cab.Process(inL, inR, outL, outR)
	})
	if allocsProcess != 0 {
		t.Fatalf("Cabinet.Process allocated %g, want 0", allocsProcess)
	}

	allocsInter := testing.AllocsPerRun(100, func() {
		cab.ProcessInterleaved(inter, inter)
	})
	if allocsInter != 0 {
		t.Fatalf("Cabinet.ProcessInterleaved allocated %g, want 0", allocsInter)
	}

	allocsFrame := testing.AllocsPerRun(1000, func() {
		_, _ = cab.ProcessFrame(0.5, -0.5)
	})
	if allocsFrame != 0 {
		t.Fatalf("Cabinet.ProcessFrame allocated %g, want 0", allocsFrame)
	}
}

func BenchmarkConvolutionCabinet(b *testing.B) {
	cab := NewCabinet(48000)
	bufIn := make([]float32, 512)
	bufOut := make([]float32, 512)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		cab.ProcessInterleaved(bufIn, bufOut)
	}
}

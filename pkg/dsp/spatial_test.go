package dsp

import (
	"math"
	"testing"
)

func TestSpatializerITDAndILD(t *testing.T) {
	sr := 48000.0
	sp := NewSpatializer(sr)

	sp.SetSourcePosition(90.0, 0.0, 1.0)
	if sp.delayR != 0 {
		t.Fatalf("right ear delay should be 0 when source is at +90 deg, got %v", sp.delayR)
	}
	if sp.delayL <= 0 {
		t.Fatalf("left ear delay should be > 0 when source is at +90 deg, got %v", sp.delayL)
	}
	expectedMaxDelaySamples := (0.0875 / 343.0) * (1.0 + math.Pi/2.0) * sr
	if math.Abs(sp.delayL-expectedMaxDelaySamples) > 2.0 {
		t.Fatalf("left delay = %v, want ~%v", sp.delayL, expectedMaxDelaySamples)
	}

	sp.SetSourcePosition(-90.0, 0.0, 1.0)
	if sp.delayL != 0 {
		t.Fatalf("left ear delay should be 0 when source is at -90 deg, got %v", sp.delayL)
	}
	if sp.delayR <= 0 {
		t.Fatalf("right ear delay should be > 0 when source is at -90 deg, got %v", sp.delayR)
	}

	sp.SetSourcePosition(0.0, 0.0, 1.0)
	if sp.delayL != 0 || sp.delayR != 0 {
		t.Fatalf("center source should have 0 delay on both ears: L=%v, R=%v", sp.delayL, sp.delayR)
	}

	sp.SetSourcePosition(180.0, 0.0, 1.0)
	if sp.delayL != 0 || sp.delayR != 0 {
		t.Fatalf("rear median source (180 deg) should have 0 delay on both ears: L=%v, R=%v", sp.delayL, sp.delayR)
	}

	sp.SetSourcePosition(0.0, 0.0, 2.0)
	if sp.distGain >= 1.0 {
		t.Fatalf("distance 2.0m should attenuate compared to 1.0m: got %v", sp.distGain)
	}
}

func TestSpatializerProcessingAndAlloc(t *testing.T) {
	sr := 48000.0
	sp := NewSpatializer(sr)
	sp.SetSourcePosition(45.0, 10.0, 1.5)

	n := 256
	in := make([]float32, n)
	outL := make([]float32, n)
	outR := make([]float32, n)

	for i := 0; i < n; i++ {
		in[i] = float32(math.Sin(2.0 * math.Pi * 1000.0 * float64(i) / sr))
	}

	sp.Process(in, outL, outR)

	var hasL, hasR bool
	for i := 10; i < n; i++ {
		if math.Abs(float64(outL[i])) > 1e-4 {
			hasL = true
		}
		if math.Abs(float64(outR[i])) > 1e-4 {
			hasR = true
		}
	}
	if !hasL || !hasR {
		t.Fatalf("spatial output silent: hasL=%v, hasR=%v", hasL, hasR)
	}

	allocs := testing.AllocsPerRun(100, func() {
		sp.Process(in, outL, outR)
	})
	if allocs != 0 {
		t.Fatalf("Spatializer Process allocs = %v, want 0", allocs)
	}

	sp.Reset()
	zL, zR := sp.ProcessFrame(0)
	if math.Abs(float64(zL)) > 1e-6 || math.Abs(float64(zR)) > 1e-6 {
		t.Fatalf("reset process(0) = (%v, %v), want (0, 0)", zL, zR)
	}
}

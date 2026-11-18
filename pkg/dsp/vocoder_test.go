package dsp

import (
	"math"
	"testing"
)

func TestVocoder32Bands(t *testing.T) {
	sr := 48000.0
	voc := NewVocoder(sr)

	if len(voc.bandsL) != 32 || len(voc.bandsR) != 32 {
		t.Fatalf("vocoder bands count = %d, want 32", len(voc.bandsL))
	}

	voc.SetEnvelopeTimes(2.0, 30.0)
	voc.SetFormantShift(4.0)
	voc.SetBandwidth(8.0)
	voc.SetSibilanceBypass(0.2)
	voc.SetMix(1.0)

	n := 512
	mod := make([]float32, n)
	car := make([]float32, n)
	out := make([]float32, n)

	for i := 0; i < n; i++ {
		mod[i] = float32(math.Sin(2.0 * math.Pi * 300.0 * float64(i) / sr))
		car[i] = float32(math.Sin(2.0 * math.Pi * 440.0 * float64(i) / sr))
	}

	voc.Process(mod, car, out)

	var hasEnergy bool
	for i := 100; i < n; i++ {
		if math.Abs(float64(out[i])) > 1e-4 {
			hasEnergy = true
			break
		}
	}
	if !hasEnergy {
		t.Fatalf("vocoder produced no energy in output")
	}

	voc.Reset()
	outZero := voc.ProcessFrame(0, 0)
	if math.Abs(float64(outZero)) > 1e-6 {
		t.Fatalf("vocoder reset process zero failed: %v", outZero)
	}
}

func TestVocoderZeroAllocations(t *testing.T) {
	sr := 48000.0
	voc := NewVocoder(sr)

	n := 256
	modL := make([]float32, n)
	modR := make([]float32, n)
	carL := make([]float32, n)
	carR := make([]float32, n)
	outL := make([]float32, n)
	outR := make([]float32, n)

	for i := 0; i < n; i++ {
		modL[i] = 0.5
		modR[i] = 0.5
		carL[i] = 0.8
		carR[i] = 0.8
	}

	allocs := testing.AllocsPerRun(100, func() {
		voc.ProcessStereo(modL, modR, carL, carR, outL, outR)
	})
	if allocs != 0 {
		t.Fatalf("Vocoder ProcessStereo allocs = %v, want 0", allocs)
	}
}

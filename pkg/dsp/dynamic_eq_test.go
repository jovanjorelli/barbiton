package dsp

import (
	"math"
	"testing"
)

func TestDynamicEQFourBands(t *testing.T) {
	sr := 48000.0
	eq := NewDynamicEQ(sr)

	eq.SetBand(0, DynamicBandConfig{
		Mode:            DynamicEQLowShelf,
		Frequency:       120.0,
		Q:               0.707,
		StaticGainDB:    2.0,
		ThresholdDB:     -20.0,
		Ratio:           3.0,
		AttackMs:        5.0,
		ReleaseMs:       50.0,
		MaxGainChangeDB: -8.0,
	})

	eq.SetBand(1, DynamicBandConfig{
		Mode:            DynamicEQBell,
		Frequency:       1000.0,
		Q:               2.0,
		StaticGainDB:    0.0,
		ThresholdDB:     -15.0,
		Ratio:           4.0,
		AttackMs:        2.0,
		ReleaseMs:       40.0,
		MaxGainChangeDB: -12.0,
	})

	eq.SetBand(2, DynamicBandConfig{
		Mode:            DynamicEQBell,
		Frequency:       3000.0,
		Q:               3.0,
		StaticGainDB:    0.0,
		ThresholdDB:     -10.0,
		Ratio:           2.5,
		AttackMs:        5.0,
		ReleaseMs:       60.0,
		MaxGainChangeDB: -6.0,
	})

	eq.SetBand(3, DynamicBandConfig{
		Mode:            DynamicEQHighShelf,
		Frequency:       10000.0,
		Q:               0.707,
		StaticGainDB:    -1.0,
		ThresholdDB:     -25.0,
		Ratio:           2.0,
		AttackMs:        10.0,
		ReleaseMs:       100.0,
		MaxGainChangeDB: -5.0,
	})

	n := 1024
	in := make([]float32, n)
	out := make([]float32, n)

	for i := 0; i < n; i++ {
		in[i] = float32(0.9 * math.Sin(2.0*math.Pi*1000.0*float64(i)/sr))
	}

	eq.Process(in, out)

	var hasOutput bool
	for i := 100; i < n; i++ {
		if math.Abs(float64(out[i])) > 1e-4 {
			hasOutput = true
			break
		}
	}
	if !hasOutput {
		t.Fatalf("dynamic eq produced no output")
	}

	if eq.bands[1].currentDynDBL >= 0 {
		t.Fatalf("1kHz dynamic cut expected to be negative, got %v", eq.bands[1].currentDynDBL)
	}

	eq.Reset()
	zL, zR := eq.ProcessFrame(0, 0)
	if math.Abs(float64(zL)) > 1e-6 || math.Abs(float64(zR)) > 1e-6 {
		t.Fatalf("reset dynamic eq process(0) = (%v, %v), want (0, 0)", zL, zR)
	}
}

func TestDynamicEQHarshnessTamer(t *testing.T) {
	sr := 48000.0
	eq := NewDynamicEQ(sr)
	eq.SetHarshnessTamer(true, 0.8)

	n := 1024
	inL := make([]float32, n)
	inR := make([]float32, n)
	outL := make([]float32, n)
	outR := make([]float32, n)

	for i := 0; i < n; i++ {
		val := float32(0.8 * math.Sin(2.0*math.Pi*3500.0*float64(i)/sr))
		inL[i] = val
		inR[i] = val
	}

	eq.ProcessStereo(inL, inR, outL, outR)

	if eq.harshDynDBL >= 0 {
		t.Fatalf("harshness tamer dynamic gain should be negative cut, got %v", eq.harshDynDBL)
	}
}

func TestDynamicEQNotchDynamicAction(t *testing.T) {
	sr := 48000.0
	eq := NewDynamicEQ(sr)
	eq.SetBand(0, DynamicBandConfig{
		Mode:            DynamicEQNotch,
		Frequency:       1000.0,
		Q:               5.0,
		StaticGainDB:    0.0,
		ThresholdDB:     -15.0,
		Ratio:           4.0,
		AttackMs:        2.0,
		ReleaseMs:       40.0,
		MaxGainChangeDB: -18.0,
	})

	n := 1024
	in := make([]float32, n)
	out := make([]float32, n)

	for i := 0; i < n; i++ {
		in[i] = float32(0.8 * math.Sin(2.0*math.Pi*1000.0*float64(i)/sr))
	}

	eq.Process(in, out)

	if eq.bands[0].currentDynDBL >= 0 {
		t.Fatalf("dynamic notch cut expected to be negative, got %v", eq.bands[0].currentDynDBL)
	}
}

func TestDynamicEQZeroAllocations(t *testing.T) {
	sr := 48000.0
	eq := NewDynamicEQ(sr)
	eq.SetHarshnessTamer(true, 0.5)

	n := 256
	inL := make([]float32, n)
	inR := make([]float32, n)
	outL := make([]float32, n)
	outR := make([]float32, n)

	for i := 0; i < n; i++ {
		inL[i] = 0.5
		inR[i] = 0.5
	}

	for k := 0; k < 5; k++ {
		eq.ProcessStereo(inL, inR, outL, outR)
	}

	allocs := testing.AllocsPerRun(100, func() {
		eq.ProcessStereo(inL, inR, outL, outR)
	})
	if allocs != 0 {
		t.Fatalf("DynamicEQ ProcessStereo allocs = %v, want 0", allocs)
	}
}

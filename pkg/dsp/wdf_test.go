package dsp

import (
	"math"
	"testing"
)

func TestWDFLinearElements(t *testing.T) {
	sr := 48000.0

	var r WDFResistor
	r.Prepare(1000.0)
	if r.R != 1000.0 {
		t.Fatalf("resistor R = %v, want 1000", r.R)
	}
	r.Incident(5.0)
	if r.Reflected() != 0 {
		t.Fatalf("resistor reflected = %v, want 0", r.Reflected())
	}

	var c WDFCapacitor
	c.Prepare(100e-9, sr)
	expectedRC := 1.0 / (2.0 * 100e-9 * sr)
	if math.Abs(c.R-expectedRC) > 1e-6 {
		t.Fatalf("capacitor R = %v, want %v", c.R, expectedRC)
	}
	c.Reset()
	if c.Reflected() != 0 {
		t.Fatalf("capacitor reset reflected = %v, want 0", c.Reflected())
	}
	c.Incident(2.5)
	if c.Reflected() != 2.5 {
		t.Fatalf("capacitor reflected = %v, want 2.5", c.Reflected())
	}

	var l WDFInductor
	l.Prepare(10e-3, sr)
	expectedRL := 2.0 * 10e-3 * sr
	if math.Abs(l.R-expectedRL) > 1e-6 {
		t.Fatalf("inductor R = %v, want %v", l.R, expectedRL)
	}
	l.Reset()
	if l.Reflected() != 0 {
		t.Fatalf("inductor reset reflected = %v, want 0", l.Reflected())
	}
	l.Incident(3.0)
	if l.Reflected() != -3.0 {
		t.Fatalf("inductor reflected = %v, want -3.0", l.Reflected())
	}

	var vs WDFVoltageSource
	vs.Prepare(50.0)
	vs.SetVoltage(12.0)
	if vs.Reflected() != 12.0 {
		t.Fatalf("vs reflected = %v, want 12.0", vs.Reflected())
	}
}

func TestWDFAdaptersDelayFree(t *testing.T) {
	var ser WDFSeriesAdapter
	ser.Prepare(100.0, 200.0)
	if ser.R3 != 300.0 {
		t.Fatalf("series R3 = %v, want 300", ser.R3)
	}
	b3 := ser.Up(1.0, 2.0)
	if b3 != -3.0 {
		t.Fatalf("series Up = %v, want -3.0", b3)
	}
	b1, b2 := ser.Down(0.0)
	v1 := 0.5 * (1.0 + b1)
	v2 := 0.5 * (2.0 + b2)
	v3 := 0.5 * (0.0 + b3)
	if math.Abs(v1+v2+v3) > 1e-12 {
		t.Fatalf("series KVL failed: v1=%v, v2=%v, v3=%v", v1, v2, v3)
	}

	var par WDFParallelAdapter
	par.Prepare(100.0, 100.0)
	if par.R3 != 50.0 {
		t.Fatalf("parallel R3 = %v, want 50", par.R3)
	}
	parB3 := par.Up(2.0, 4.0)
	if parB3 != 3.0 {
		t.Fatalf("parallel Up = %v, want 3.0", parB3)
	}
	pb1, pb2 := par.Down(3.0)
	if pb1 != 4.0 || pb2 != 2.0 {
		t.Fatalf("parallel Down = (%v, %v), want (4, 2)", pb1, pb2)
	}
}

func TestWrightOmegaAndLambertW(t *testing.T) {
	omegaConst := 0.5671432904097838729999
	w0 := WrightOmega(0)
	if math.Abs(w0-omegaConst) > 1e-10 {
		t.Fatalf("WrightOmega(0) = %v, want %v", w0, omegaConst)
	}

	for _, z := range []float64{-10, -2, -0.5, 0, 1, 2, 5, 20} {
		w := WrightOmega(z)
		val := w + math.Log(w)
		if math.Abs(val-z) > 1e-6 {
			t.Fatalf("WrightOmega inverse check failed for z=%v: w=%v, w+ln(w)=%v", z, w, val)
		}
	}

	if math.Abs(LambertW(0)) > 1e-12 {
		t.Fatalf("LambertW(0) = %v, want 0", LambertW(0))
	}
	if math.Abs(LambertW(math.E)-1.0) > 1e-8 {
		t.Fatalf("LambertW(e) = %v, want 1.0", LambertW(math.E))
	}
	if math.Abs(LambertW(2.0*math.Exp(2.0))-2.0) > 1e-8 {
		t.Fatalf("LambertW(2*e^2) = %v, want 2.0", LambertW(2.0*math.Exp(2.0)))
	}
}

func TestWDFDiodePairShockley(t *testing.T) {
	dp := DefaultWDFDiodePair()
	R := 1000.0

	b0 := dp.Reflect(0, R)
	if b0 != 0 {
		t.Fatalf("diode 0 reflected = %v, want 0", b0)
	}

	bPos := dp.Reflect(5.0, R)
	bNeg := dp.Reflect(-5.0, R)
	if math.Abs(bPos+bNeg) > 1e-12 {
		t.Fatalf("diode anti-symmetry failed: bPos=%v, bNeg=%v", bPos, bNeg)
	}

	vOut := 0.5 * (5.0 + bPos)
	if vOut > 1.2 || vOut < 0.2 {
		t.Fatalf("diode forward voltage out of range: %v", vOut)
	}
}

func TestWDFTubeTriode(t *testing.T) {
	tt := DefaultWDFTubeTriode()
	bK, bP := tt.Reflect(0, 250.0, 1500.0, 100000.0)
	if math.IsNaN(bK) || math.IsInf(bK, 0) || math.IsNaN(bP) || math.IsInf(bP, 0) {
		t.Fatalf("triode reflected NaN/Inf: bK=%v, bP=%v", bK, bP)
	}
	if bP >= 250.0 {
		t.Fatalf("triode plate wave did not drop due to plate current: bP=%v, aPlate=250", bP)
	}
}

func TestWDFTubeStageProcessing(t *testing.T) {
	ts := NewWDFTubeStage(48000)
	ts.SetDrive(2.5)

	n := 256
	inL := make([]float32, n)
	inR := make([]float32, n)
	for i := 0; i < n; i++ {
		inL[i] = 0.5
		inR[i] = 0.5
	}

	ts.ProcessStereo(inL, inR)

	allocs := testing.AllocsPerRun(100, func() {
		ts.ProcessStereo(inL, inR)
	})
	if allocs != 0 {
		t.Fatalf("WDFTubeStage ProcessStereo allocs = %v, want 0", allocs)
	}

	ts.Reset()
	var z float32
	for i := 0; i < 5000; i++ {
		z = ts.Process(0)
	}
	if math.Abs(float64(z)) > 1e-3 {
		t.Fatalf("tube stage settled output with zero input = %v, want ~0", z)
	}
}

func TestWDFPedalDistortionMode(t *testing.T) {
	pedal := NewWDFPedal(48000)
	pedal.SetDrive(5.0)
	pedal.SetTone(5000.0)

	var in float32 = 0.8
	out := pedal.Process(in)
	if out == 0 || math.IsNaN(float64(out)) {
		t.Fatalf("pedal process returned %v", out)
	}

	pedal.Reset()
	outZero := pedal.Process(0)
	if math.Abs(float64(outZero)) > 1e-6 {
		t.Fatalf("pedal reset process(0) = %v, want 0", outZero)
	}

	dist := NewDistortion(48000, DistortionConfig{
		Mode:         DistortionWDF,
		Drive:        5.0,
		Tone:         6000.0,
		Mix:          1.0,
		OutputGainDB: 0.0,
	})
	var oL, oR float32
	for i := 0; i < 50; i++ {
		oL, oR = dist.ProcessFrame(0.5, 0.5)
	}
	if oL == 0 || oR == 0 || math.IsNaN(float64(oL)) || math.IsNaN(float64(oR)) {
		t.Fatalf("distortion WDF returned (%v, %v)", oL, oR)
	}
}

func TestWDFMoogLadderThermal(t *testing.T) {
	lf := NewWDFLadderFilter(48000)
	lf.SetCutoff(1000.0)
	lf.SetResonance(0.5)
	lf.SetTemperature(300.0)

	var out float64
	for i := 0; i < 100; i++ {
		out = lf.Process(1.0)
	}
	if out <= 0 || out > 2.0 || math.IsNaN(out) {
		t.Fatalf("ladder step response unexpected: %v", out)
	}

	lf.SetTemperature(350.0)
	outHot := lf.Process(1.0)
	if math.IsNaN(outHot) || math.IsInf(outHot, 0) {
		t.Fatalf("ladder hot temperature unstable: %v", outHot)
	}
}

func TestWDFZeroAllocations(t *testing.T) {
	pedal := NewWDFPedal(48000)
	bufL := make([]float32, 256)
	bufR := make([]float32, 256)
	for i := range bufL {
		bufL[i] = float32(math.Sin(float64(i) * 0.1))
		bufR[i] = float32(math.Cos(float64(i) * 0.1))
	}

	allocsPedal := testing.AllocsPerRun(100, func() {
		pedal.ProcessStereo(bufL, bufR)
	})
	if allocsPedal != 0 {
		t.Fatalf("pedal ProcessStereo allocs = %v, want 0", allocsPedal)
	}

	dist := NewDistortion(48000, DistortionConfig{
		Mode:  DistortionWDF,
		Drive: 3.0,
		Mix:   1.0,
	})
	allocsDist := testing.AllocsPerRun(100, func() {
		dist.ProcessStereo(bufL, bufR)
	})
	if allocsDist != 0 {
		t.Fatalf("distortion WDF ProcessStereo allocs = %v, want 0", allocsDist)
	}

	lf := NewWDFLadderFilter(48000)
	allocsLadder := testing.AllocsPerRun(100, func() {
		for i := 0; i < len(bufL); i++ {
			_ = lf.Process(float64(bufL[i]))
		}
	})
	if allocsLadder != 0 {
		t.Fatalf("ladder filter Process allocs = %v, want 0", allocsLadder)
	}

	ts := NewWDFTubeStage(48000)
	allocsTube := testing.AllocsPerRun(100, func() {
		ts.ProcessStereo(bufL, bufR)
	})
	if allocsTube != 0 {
		t.Fatalf("tube stage ProcessStereo allocs = %v, want 0", allocsTube)
	}
}

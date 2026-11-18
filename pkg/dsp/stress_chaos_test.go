package dsp

import (
	"math"
	"testing"
	"time"
)

func TestChaosPoisonInputSanitization(t *testing.T) {
	sr := 48000.0
	poisonValues := []float64{
		math.NaN(),
		math.Inf(1),
		math.Inf(-1),
		1e-35,
		-1e-35,
		1e-38,
		-1e-38,
		0.0,
		1.0,
		-1.0,
	}

	biquadModes := []FilterMode{Lowpass, Highpass, Bandpass, Notch, Peaking, LowShelf, HighShelf}
	for _, m := range biquadModes {
		bq := NewBiquadGain(m, 1000.0, 1.0, 0.0, sr)
		for _, p := range poisonValues {
			out := bq.ProcessSample(float32(p))
			if math.IsNaN(float64(out)) || math.IsInf(float64(out), 0) {
				t.Fatalf("biquad %v produced non-finite %v on poison %v", m, out, p)
			}
			if out < -15.0 || out > 15.0 {
				t.Fatalf("biquad %v output out of bounds [-15, 15]: %v on poison %v", m, out, p)
			}
		}
	}

	wdfLadder := NewWDFLadderFilter(sr)
	for _, p := range poisonValues {
		out := wdfLadder.Process(p)
		if math.IsNaN(out) || math.IsInf(out, 0) {
			t.Fatalf("WDFLadder produced non-finite %v on poison %v", out, p)
		}
		if out < -10.0 || out > 10.0 {
			t.Fatalf("WDFLadder output out of bounds [-10, 10]: %v on poison %v", out, p)
		}
	}

	wdfPedal := NewWDFPedal(sr)
	for _, p := range poisonValues {
		out := wdfPedal.Process(float32(p))
		if math.IsNaN(float64(out)) || math.IsInf(float64(out), 0) {
			t.Fatalf("WDFPedal produced non-finite %v on poison %v", out, p)
		}
		if out < -10.0 || out > 10.0 {
			t.Fatalf("WDFPedal output out of bounds [-10, 10]: %v on poison %v", out, p)
		}
	}

	wdfTube := NewWDFTubeStage(sr)
	for _, p := range poisonValues {
		out := wdfTube.Process(float32(p))
		if math.IsNaN(float64(out)) || math.IsInf(float64(out), 0) {
			t.Fatalf("WDFTubeStage produced non-finite %v on poison %v", out, p)
		}
		if out < -10.0 || out > 10.0 {
			t.Fatalf("WDFTubeStage output out of bounds [-10, 10]: %v on poison %v", out, p)
		}
	}

	spat := NewSpatializer(sr)
	spatInL := make([]float32, 64)
	spatInR := make([]float32, 64)
	spatOutL := make([]float32, 64)
	spatOutR := make([]float32, 64)
	for _, p := range poisonValues {
		for i := range spatInL {
			spatInL[i] = float32(p)
			spatInR[i] = float32(p)
		}
		spat.ProcessStereo(spatInL, spatInR, spatOutL, spatOutR)
		for i := range spatOutL {
			if math.IsNaN(float64(spatOutL[i])) || math.IsInf(float64(spatOutL[i]), 0) {
				t.Fatalf("Spatializer produced non-finite L %v on poison %v", spatOutL[i], p)
			}
			if math.IsNaN(float64(spatOutR[i])) || math.IsInf(float64(spatOutR[i]), 0) {
				t.Fatalf("Spatializer produced non-finite R %v on poison %v", spatOutR[i], p)
			}
			if spatOutL[i] < -10.0 || spatOutL[i] > 10.0 {
				t.Fatalf("Spatializer L out of bounds: %v on poison %v", spatOutL[i], p)
			}
			if spatOutR[i] < -10.0 || spatOutR[i] > 10.0 {
				t.Fatalf("Spatializer R out of bounds: %v on poison %v", spatOutR[i], p)
			}
		}
	}

	dynEQ := NewDynamicEQ(sr)
	dynEQ.SetHarshnessTamer(true, 0.8)
	dynInL := make([]float32, 64)
	dynInR := make([]float32, 64)
	dynOutL := make([]float32, 64)
	dynOutR := make([]float32, 64)
	for _, p := range poisonValues {
		for i := range dynInL {
			dynInL[i] = float32(p)
			dynInR[i] = float32(p)
		}
		dynEQ.ProcessStereo(dynInL, dynInR, dynOutL, dynOutR)
		for i := range dynOutL {
			if math.IsNaN(float64(dynOutL[i])) || math.IsInf(float64(dynOutL[i]), 0) {
				t.Fatalf("DynamicEQ produced non-finite L %v on poison %v", dynOutL[i], p)
			}
			if math.IsNaN(float64(dynOutR[i])) || math.IsInf(float64(dynOutR[i]), 0) {
				t.Fatalf("DynamicEQ produced non-finite R %v on poison %v", dynOutR[i], p)
			}
			if dynOutL[i] < -10.0 || dynOutL[i] > 10.0 {
				t.Fatalf("DynamicEQ L out of bounds: %v on poison %v", dynOutL[i], p)
			}
			if dynOutR[i] < -10.0 || dynOutR[i] > 10.0 {
				t.Fatalf("DynamicEQ R out of bounds: %v on poison %v", dynOutR[i], p)
			}
		}
	}

	voc := NewVocoder(sr)
	vocModL := make([]float32, 64)
	vocModR := make([]float32, 64)
	vocCarL := make([]float32, 64)
	vocCarR := make([]float32, 64)
	vocOutL := make([]float32, 64)
	vocOutR := make([]float32, 64)
	for _, p := range poisonValues {
		for i := range vocModL {
			vocModL[i] = float32(p)
			vocModR[i] = float32(p)
			vocCarL[i] = float32(p)
			vocCarR[i] = float32(p)
		}
		voc.ProcessStereo(vocModL, vocModR, vocCarL, vocCarR, vocOutL, vocOutR)
		for i := range vocOutL {
			if math.IsNaN(float64(vocOutL[i])) || math.IsInf(float64(vocOutL[i]), 0) {
				t.Fatalf("Vocoder produced non-finite L %v on poison %v", vocOutL[i], p)
			}
			if math.IsNaN(float64(vocOutR[i])) || math.IsInf(float64(vocOutR[i]), 0) {
				t.Fatalf("Vocoder produced non-finite R %v on poison %v", vocOutR[i], p)
			}
			if vocOutL[i] < -10.0 || vocOutL[i] > 10.0 {
				t.Fatalf("Vocoder L out of bounds: %v on poison %v", vocOutL[i], p)
			}
			if vocOutR[i] < -10.0 || vocOutR[i] > 10.0 {
				t.Fatalf("Vocoder R out of bounds: %v on poison %v", vocOutR[i], p)
			}
		}
	}

	ts := NewTimeStretcher(sr)
	tsInL := make([]float32, 256)
	tsInR := make([]float32, 256)
	tsOutL := make([]float32, 256)
	tsOutR := make([]float32, 256)
	for _, p := range poisonValues {
		for i := range tsInL {
			tsInL[i] = float32(p)
			tsInR[i] = float32(p)
		}
		ts.ProcessStereo(tsInL, tsInR, tsOutL, tsOutR)
		for i := range tsOutL {
			if math.IsNaN(float64(tsOutL[i])) || math.IsInf(float64(tsOutL[i]), 0) {
				t.Fatalf("TimeStretcher produced non-finite L %v on poison %v", tsOutL[i], p)
			}
			if math.IsNaN(float64(tsOutR[i])) || math.IsInf(float64(tsOutR[i]), 0) {
				t.Fatalf("TimeStretcher produced non-finite R %v on poison %v", tsOutR[i], p)
			}
		}
	}

	distModes := []DistortionMode{DistortionDiode, DistortionTube, DistortionHardClip, DistortionFoldback, DistortionWDF}
	for _, dm := range distModes {
		dist := NewDistortion(sr, DistortionConfig{Mode: dm, Drive: 5.0, Mix: 1.0, Tone: 5000.0})
		for _, p := range poisonValues {
			oL, oR := dist.ProcessFrame(float32(p), float32(p))
			if math.IsNaN(float64(oL)) || math.IsInf(float64(oL), 0) {
				t.Fatalf("Distortion %v produced non-finite L %v on poison %v", dm, oL, p)
			}
			if math.IsNaN(float64(oR)) || math.IsInf(float64(oR), 0) {
				t.Fatalf("Distortion %v produced non-finite R %v on poison %v", dm, oR, p)
			}
			if oL < -10.0 || oL > 10.0 || oR < -10.0 || oR > 10.0 {
				t.Fatalf("Distortion %v out of bounds [-10, 10]: (%v, %v) on poison %v", dm, oL, oR, p)
			}
		}
	}
}

func TestExtremeFrequencyBoundaries(t *testing.T) {
	sr := 48000.0
	extremeFreqs := []float64{
		0.0,
		0.0001,
		0.01,
		0.1,
		1.0,
		sr*0.5 - 1.0,
		sr * 0.5,
		sr*0.5 + 1.0,
		sr * 1.5,
		sr * 10.0,
	}

	for _, fc := range extremeFreqs {
		b := NewBiquad(Lowpass, fc, 0.707, sr)
		for i := 0; i < 100; i++ {
			out := b.ProcessSample(0.5)
			if math.IsNaN(float64(out)) || math.IsInf(float64(out), 0) {
				t.Fatalf("Biquad Lowpass unstable at fc=%v: %v", fc, out)
			}
		}

		wdf := NewWDFLadderFilter(sr)
		wdf.SetCutoff(fc)
		wdf.SetResonance(0.9)
		for i := 0; i < 100; i++ {
			out := wdf.Process(0.5)
			if math.IsNaN(out) || math.IsInf(out, 0) {
				t.Fatalf("WDFLadder unstable at cutoff=%v: %v", fc, out)
			}
		}

		dyn := NewDynamicEQ(sr)
		dyn.SetBand(1, DynamicBandConfig{
			Mode:      DynamicEQBell,
			Frequency: fc,
			Q:         2.0,
			Ratio:     4.0,
		})
		inL := []float32{0.5, -0.5}
		inR := []float32{0.5, -0.5}
		outL := make([]float32, 2)
		outR := make([]float32, 2)
		dyn.ProcessStereo(inL, inR, outL, outR)
		if math.IsNaN(float64(outL[0])) || math.IsInf(float64(outL[0]), 0) {
			t.Fatalf("DynamicEQ unstable at band freq=%v: %v", fc, outL[0])
		}
	}
}

func TestSubnormalFlushToZeroPerformance(t *testing.T) {
	sr := 48000.0
	f := NewBiquad(Lowpass, 1000.0, 0.707, sr)

	denormals := make([]float32, 10000)
	for i := range denormals {
		denormals[i] = 1e-36
	}

	normals := make([]float32, 10000)
	for i := range normals {
		normals[i] = 0.5
	}

	startNormal := time.Now()
	for i := 0; i < 10000; i++ {
		_ = f.ProcessSample(normals[i])
	}
	durNormal := time.Since(startNormal)

	f.Reset()
	startDenorm := time.Now()
	for i := 0; i < 10000; i++ {
		out := f.ProcessSample(denormals[i])
		if math.Abs(float64(out)) < 1e-25 && out != 0 {
			t.Fatalf("expected subnormal to flush to zero, got %v", out)
		}
	}
	durDenorm := time.Since(startDenorm)

	if durDenorm > durNormal*10 && durDenorm > 100*time.Millisecond {
		t.Fatalf("subnormal penalty detected: normal=%v, denorm=%v", durNormal, durDenorm)
	}
}

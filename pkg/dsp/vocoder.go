package dsp

import (
	"math"
)

const VocoderBands = 32

type VocoderBand struct {
	modFilter Biquad
	carFilter Biquad
	envelope  float64
}

type Vocoder struct {
	sampleRate float64

	bandsL [VocoderBands]VocoderBand
	bandsR [VocoderBands]VocoderBand

	attackCoeff  float64
	releaseCoeff float64

	formantShift float64
	bandwidthQ   float64
	sibilance    float32
	mix          float32

	sibilanceFiltModL Biquad
	sibilanceFiltModR Biquad
}

func NewVocoder(sampleRate float64) *Vocoder {
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	v := &Vocoder{
		sampleRate:   sampleRate,
		attackCoeff:  0.05,
		releaseCoeff: 0.005,
		bandwidthQ:   6.0,
		sibilance:    0.1,
		mix:          1.0,
	}
	v.SetEnvelopeTimes(5.0, 40.0)
	v.rebuildFilters()
	return v
}

func (v *Vocoder) rebuildFilters() {
	fMin := 80.0
	fMax := 11000.0
	nyquist := v.sampleRate * 0.49
	if fMax > nyquist {
		fMax = nyquist
	}

	shiftRatio := math.Pow(2.0, v.formantShift/12.0)

	for i := 0; i < VocoderBands; i++ {
		t := float64(i) / float64(VocoderBands-1)
		fcMod := fMin * math.Pow(fMax/fMin, t)
		fcCar := fcMod * shiftRatio
		if fcCar < 20.0 {
			fcCar = 20.0
		} else if fcCar > nyquist {
			fcCar = nyquist
		}

		v.bandsL[i].modFilter = *NewBiquad(Bandpass, fcMod, v.bandwidthQ, v.sampleRate)
		v.bandsL[i].carFilter = *NewBiquad(Bandpass, fcCar, v.bandwidthQ, v.sampleRate)
		v.bandsR[i].modFilter = *NewBiquad(Bandpass, fcMod, v.bandwidthQ, v.sampleRate)
		v.bandsR[i].carFilter = *NewBiquad(Bandpass, fcCar, v.bandwidthQ, v.sampleRate)
	}

	v.sibilanceFiltModL = *NewBiquad(Highpass, 5000.0, defaultQ, v.sampleRate)
	v.sibilanceFiltModR = *NewBiquad(Highpass, 5000.0, defaultQ, v.sampleRate)
}

func (v *Vocoder) SetEnvelopeTimes(attackMs, releaseMs float64) {
	if attackMs < 0.2 {
		attackMs = 0.2
	}
	if releaseMs < 1.0 {
		releaseMs = 1.0
	}
	v.attackCoeff = 1.0 - math.Exp(-1000.0/(attackMs*v.sampleRate))
	v.releaseCoeff = 1.0 - math.Exp(-1000.0/(releaseMs*v.sampleRate))
}

func (v *Vocoder) SetFormantShift(semitones float64) {
	if math.IsNaN(semitones) || math.IsInf(semitones, 0) || semitones < -24.0 {
		semitones = -24.0
	} else if semitones > 24.0 {
		semitones = 24.0
	}
	v.formantShift = semitones
	v.rebuildFilters()
}

func (v *Vocoder) SetBandwidth(q float64) {
	if math.IsNaN(q) || math.IsInf(q, 0) || q < 1.0 {
		q = 1.0
	} else if q > 25.0 {
		q = 25.0
	}
	v.bandwidthQ = q
	v.rebuildFilters()
}

func (v *Vocoder) SetSibilanceBypass(amount float32) {
	if amount < 0 {
		amount = 0
	} else if amount > 1.0 {
		amount = 1.0
	}
	v.sibilance = amount
}

func (v *Vocoder) SetMix(mix float32) {
	if mix < 0 {
		mix = 0
	} else if mix > 1.0 {
		mix = 1.0
	}
	v.mix = mix
}

func (v *Vocoder) Reset() {
	for i := 0; i < VocoderBands; i++ {
		v.bandsL[i].modFilter.Reset()
		v.bandsL[i].carFilter.Reset()
		v.bandsL[i].envelope = 0

		v.bandsR[i].modFilter.Reset()
		v.bandsR[i].carFilter.Reset()
		v.bandsR[i].envelope = 0
	}
	v.sibilanceFiltModL.Reset()
	v.sibilanceFiltModR.Reset()
}

func (v *Vocoder) ProcessFrame(modulator, carrier float32) float32 {
	outL, _ := v.ProcessStereoFrame(modulator, modulator, carrier, carrier)
	return outL
}

func (v *Vocoder) ProcessStereoFrame(modL, modR, carL, carR float32) (float32, float32) {
	if math.Abs(float64(modL)) < 1e-25 || math.IsNaN(float64(modL)) || math.IsInf(float64(modL), 0) {
		modL = 0
	}
	if math.Abs(float64(modR)) < 1e-25 || math.IsNaN(float64(modR)) || math.IsInf(float64(modR), 0) {
		modR = 0
	}
	if math.Abs(float64(carL)) < 1e-25 || math.IsNaN(float64(carL)) || math.IsInf(float64(carL), 0) {
		carL = 0
	}
	if math.Abs(float64(carR)) < 1e-25 || math.IsNaN(float64(carR)) || math.IsInf(float64(carR), 0) {
		carR = 0
	}

	var sumL, sumR float32

	att := float32(v.attackCoeff)
	rel := float32(v.releaseCoeff)

	for i := 0; i < VocoderBands; i++ {
		bL := &v.bandsL[i]
		mBandL := bL.modFilter.ProcessSample(modL)
		rectL := float32(math.Abs(float64(mBandL)))
		envL := float32(bL.envelope)
		if rectL > envL {
			envL += att * (rectL - envL)
		} else {
			envL += rel * (rectL - envL)
		}
		if envL < 1e-25 {
			envL = 0
		}
		bL.envelope = float64(envL)
		cBandL := bL.carFilter.ProcessSample(carL)
		sumL += cBandL * envL

		bR := &v.bandsR[i]
		mBandR := bR.modFilter.ProcessSample(modR)
		rectR := float32(math.Abs(float64(mBandR)))
		envR := float32(bR.envelope)
		if rectR > envR {
			envR += att * (rectR - envR)
		} else {
			envR += rel * (rectR - envR)
		}
		if envR < 1e-25 {
			envR = 0
		}
		bR.envelope = float64(envR)
		cBandR := bR.carFilter.ProcessSample(carR)
		sumR += cBandR * envR
	}

	if v.sibilance > 0 {
		sibL := v.sibilanceFiltModL.ProcessSample(modL) * v.sibilance
		sibR := v.sibilanceFiltModR.ProcessSample(modR) * v.sibilance
		sumL += sibL
		sumR += sibR
	}

	norm := sumL * 2.5
	normR := sumR * 2.5

	mix := v.mix
	finalL := carL*(1.0-mix) + norm*mix
	finalR := carR*(1.0-mix) + normR*mix

	if math.IsNaN(float64(finalL)) || math.IsInf(float64(finalL), 0) {
		finalL = 0
	}
	if math.IsNaN(float64(finalR)) || math.IsInf(float64(finalR), 0) {
		finalR = 0
	}
	return finalL, finalR
}

func (v *Vocoder) Process(modulator, carrier, output []float32) {
	n := len(output)
	if len(modulator) < n {
		n = len(modulator)
	}
	if len(carrier) < n {
		n = len(carrier)
	}
	if n == 0 {
		return
	}
	_ = output[n-1]
	_ = modulator[n-1]
	_ = carrier[n-1]
	for i := 0; i < n; i++ {
		output[i] = v.ProcessFrame(modulator[i], carrier[i])
	}
}

func (v *Vocoder) ProcessStereo(modL, modR, carL, carR, outL, outR []float32) {
	n := len(outL)
	if len(outR) < n {
		n = len(outR)
	}
	if len(modL) < n {
		n = len(modL)
	}
	if len(modR) < n {
		n = len(modR)
	}
	if len(carL) < n {
		n = len(carL)
	}
	if len(carR) < n {
		n = len(carR)
	}
	if n == 0 {
		return
	}
	_ = outL[n-1]
	_ = outR[n-1]
	_ = modL[n-1]
	_ = modR[n-1]
	_ = carL[n-1]
	_ = carR[n-1]
	for i := 0; i < n; i++ {
		outL[i], outR[i] = v.ProcessStereoFrame(modL[i], modR[i], carL[i], carR[i])
	}
}

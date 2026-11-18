package dsp

import (
	"math"
)

type Spatializer struct {
	sampleRate float64

	azimuth   float64
	elevation float64
	distance  float64

	delayL float64
	delayR float64

	ringL [256]float32
	ringR [256]float32
	wPos  int

	shadowFiltL Biquad
	shadowFiltR Biquad

	pinnaFiltL Biquad
	pinnaFiltR Biquad

	airFiltL Biquad
	airFiltR Biquad

	distGain float32
}

func NewSpatializer(sampleRate float64) *Spatializer {
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	s := &Spatializer{
		sampleRate: sampleRate,
		azimuth:    0,
		elevation:  0,
		distance:   1.0,
		distGain:   1.0,
	}
	s.initFilters()
	s.updatePhysics()
	return s
}

func (s *Spatializer) initFilters() {
	s.shadowFiltL = *NewBiquadGain(HighShelf, 2500.0, defaultQ, 0, s.sampleRate)
	s.shadowFiltR = *NewBiquadGain(HighShelf, 2500.0, defaultQ, 0, s.sampleRate)
	s.pinnaFiltL = *NewBiquadGain(Peaking, 7500.0, 2.0, 0, s.sampleRate)
	s.pinnaFiltR = *NewBiquadGain(Peaking, 7500.0, 2.0, 0, s.sampleRate)
	s.airFiltL = *NewBiquad(Lowpass, 20000.0, defaultQ, s.sampleRate)
	s.airFiltR = *NewBiquad(Lowpass, 20000.0, defaultQ, s.sampleRate)
}

func (s *Spatializer) SetSourcePosition(azimuthDeg, elevationDeg, distanceMeters float64) {
	if math.IsNaN(azimuthDeg) || math.IsInf(azimuthDeg, 0) {
		azimuthDeg = 0
	}
	for azimuthDeg > 180.0 {
		azimuthDeg -= 360.0
	}
	for azimuthDeg < -180.0 {
		azimuthDeg += 360.0
	}

	if math.IsNaN(elevationDeg) || math.IsInf(elevationDeg, 0) {
		elevationDeg = 0
	} else if elevationDeg < -90.0 {
		elevationDeg = -90.0
	} else if elevationDeg > 90.0 {
		elevationDeg = 90.0
	}

	if math.IsNaN(distanceMeters) || math.IsInf(distanceMeters, 0) || distanceMeters < 0.1 {
		distanceMeters = 0.1
	} else if distanceMeters > 100.0 {
		distanceMeters = 100.0
	}

	s.azimuth = azimuthDeg
	s.elevation = elevationDeg
	s.distance = distanceMeters

	s.updatePhysics()
}

func (s *Spatializer) Position() (azimuthDeg, elevationDeg, distanceMeters float64) {
	return s.azimuth, s.elevation, s.distance
}

func (s *Spatializer) updatePhysics() {
	radAz := s.azimuth * (math.Pi / 180.0)
	radEl := s.elevation * (math.Pi / 180.0)

	cosEl := math.Cos(radEl)
	sinEl := math.Sin(radEl)

	a := 0.0875
	c := 343.0

	absAz := math.Abs(radAz)
	effAz := absAz
	if effAz > math.Pi*0.5 {
		effAz = math.Pi - effAz
	}
	itdSec := (a / c) * (math.Sin(effAz) + effAz) * cosEl
	itdSamples := itdSec * s.sampleRate
	if itdSamples > 64.0 {
		itdSamples = 64.0
	}

	if radAz >= 0 {
		s.delayR = 0
		s.delayL = itdSamples
	} else {
		s.delayL = 0
		s.delayR = itdSamples
	}

	sinAz := math.Sin(radAz)
	ildFactor := sinAz * cosEl

	var gainL_DB, gainR_DB float64
	if ildFactor >= 0 {
		gainR_DB = 2.0 * ildFactor
		gainL_DB = -12.0 * ildFactor
	} else {
		gainL_DB = 2.0 * (-ildFactor)
		gainR_DB = -12.0 * (-ildFactor)
	}

	s.shadowFiltL.SetGainDB(gainL_DB)
	s.shadowFiltR.SetGainDB(gainR_DB)

	pinnaFreq := 7500.0 + 2500.0*sinEl
	if pinnaFreq < 2000.0 {
		pinnaFreq = 2000.0
	} else if pinnaFreq > s.sampleRate*0.48 {
		pinnaFreq = s.sampleRate * 0.48
	}
	pinnaGainDB := -4.0 * math.Abs(sinEl)

	s.pinnaFiltL.SetFrequency(pinnaFreq)
	s.pinnaFiltL.SetGainDB(pinnaGainDB)
	s.pinnaFiltR.SetFrequency(pinnaFreq)
	s.pinnaFiltR.SetGainDB(pinnaGainDB)

	fAir := 20000.0 / (1.0 + 0.05*s.distance)
	if fAir > s.sampleRate*0.48 {
		fAir = s.sampleRate * 0.48
	} else if fAir < 1000.0 {
		fAir = 1000.0
	}
	s.airFiltL.SetFrequency(fAir)
	s.airFiltR.SetFrequency(fAir)

	d := s.distance
	if d < 0.5 {
		d = 0.5
	}
	s.distGain = float32(1.0 / d)
}

func (s *Spatializer) Reset() {
	clear(s.ringL[:])
	clear(s.ringR[:])
	s.wPos = 0
	s.shadowFiltL.Reset()
	s.shadowFiltR.Reset()
	s.pinnaFiltL.Reset()
	s.pinnaFiltR.Reset()
	s.airFiltL.Reset()
	s.airFiltR.Reset()
}

func (s *Spatializer) ProcessFrame(in float32) (float32, float32) {
	if math.Abs(float64(in)) < 1e-25 || math.IsNaN(float64(in)) || math.IsInf(float64(in), 0) {
		in = 0
	}

	wp := s.wPos
	s.ringL[wp] = in
	s.ringR[wp] = in
	s.wPos = (wp + 1) & 255

	rPosL := float64(wp) - s.delayL
	for rPosL < 0 {
		rPosL += 256.0
	}
	idxL0 := int(rPosL) & 255
	idxL1 := (idxL0 + 1) & 255
	fracL := float32(rPosL - math.Floor(rPosL))
	sigL := s.ringL[idxL0]*(1.0-fracL) + s.ringL[idxL1]*fracL

	rPosR := float64(wp) - s.delayR
	for rPosR < 0 {
		rPosR += 256.0
	}
	idxR0 := int(rPosR) & 255
	idxR1 := (idxR0 + 1) & 255
	fracR := float32(rPosR - math.Floor(rPosR))
	sigR := s.ringR[idxR0]*(1.0-fracR) + s.ringR[idxR1]*fracR

	sigL = s.shadowFiltL.ProcessSample(sigL)
	sigR = s.shadowFiltR.ProcessSample(sigR)

	sigL = s.pinnaFiltL.ProcessSample(sigL)
	sigR = s.pinnaFiltR.ProcessSample(sigR)

	sigL = s.airFiltL.ProcessSample(sigL)
	sigR = s.airFiltR.ProcessSample(sigR)

	dg := s.distGain
	outL := sigL * dg
	outR := sigR * dg

	if math.IsNaN(float64(outL)) || math.IsInf(float64(outL), 0) {
		outL = 0
	}
	if math.IsNaN(float64(outR)) || math.IsInf(float64(outR), 0) {
		outR = 0
	}
	return outL, outR
}

func (s *Spatializer) ProcessStereoFrame(inL, inR float32) (float32, float32) {
	mono := (inL + inR) * 0.5
	return s.ProcessFrame(mono)
}

func (s *Spatializer) Process(in []float32, outL, outR []float32) {
	n := len(in)
	if len(outL) < n {
		n = len(outL)
	}
	if len(outR) < n {
		n = len(outR)
	}
	if n == 0 {
		return
	}
	_ = in[n-1]
	_ = outL[n-1]
	_ = outR[n-1]
	for i := 0; i < n; i++ {
		outL[i], outR[i] = s.ProcessFrame(in[i])
	}
}

func (s *Spatializer) ProcessStereo(inL, inR, outL, outR []float32) {
	n := len(inL)
	if len(inR) < n {
		n = len(inR)
	}
	if len(outL) < n {
		n = len(outL)
	}
	if len(outR) < n {
		n = len(outR)
	}
	if n == 0 {
		return
	}
	_ = inL[n-1]
	_ = inR[n-1]
	_ = outL[n-1]
	_ = outR[n-1]
	for i := 0; i < n; i++ {
		outL[i], outR[i] = s.ProcessStereoFrame(inL[i], inR[i])
	}
}

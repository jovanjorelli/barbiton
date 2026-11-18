package dsp

import (
	"encoding/json"
	"math"
	"sort"
)

type LoudnessReport struct {
	IntegratedLUFS   float64 `json:"integrated_lufs"`
	ShortTermMaxLUFS float64 `json:"short_term_max_lufs"`
	MomentaryMaxLUFS float64 `json:"momentary_max_lufs"`
	LoudnessRangeLU  float64 `json:"loudness_range_lu"`
}

type PeakReport struct {
	SamplePeakDBFS float64 `json:"sample_peak_dbfs"`
	TruePeakDBFS   float64 `json:"true_peak_dbfs"`
	ClippedSamples int64   `json:"clipped_samples"`
}

type PhaseReport struct {
	Correlation float64 `json:"correlation"`
}

type SpectrumBandReport struct {
	EnergyDB   float64 `json:"energy_db"`
	Percentage float64 `json:"percentage"`
}

type SpectrumReport struct {
	Sub     SpectrumBandReport `json:"sub"`
	Low     SpectrumBandReport `json:"low"`
	LowMid  SpectrumBandReport `json:"low_mid"`
	Mid     SpectrumBandReport `json:"mid"`
	HighMid SpectrumBandReport `json:"high_mid"`
	Air     SpectrumBandReport `json:"air"`
}

type DCOffsetReport struct {
	Left  float64 `json:"left"`
	Right float64 `json:"right"`
}

type TelemetryReport struct {
	SampleRate  int            `json:"sample_rate"`
	TotalFrames int64          `json:"total_frames"`
	DurationSec float64        `json:"duration_sec"`
	Loudness    LoudnessReport `json:"loudness"`
	Peak        PeakReport     `json:"peak"`
	Phase       PhaseReport    `json:"phase"`
	Spectrum    SpectrumReport `json:"spectrum"`
	DCOffset    DCOffsetReport `json:"dc_offset"`
}

type kWeightBiquad struct {
	b0, b1, b2 float64
	a1, a2     float64
	z1, z2     float64
}

func (f *kWeightBiquad) process(x float64) float64 {
	y := f.b0*x + f.z1
	f.z1 = f.b1*x - f.a1*y + f.z2
	f.z2 = f.b2*x - f.a2*y
	return y
}

func (f *kWeightBiquad) reset() {
	f.z1 = 0
	f.z2 = 0
}

func newPreFilter(sr float64) kWeightBiquad {
	if math.Abs(sr-48000.0) < 1.0 {
		return kWeightBiquad{
			b0: 1.53512485958697,
			b1: -2.69169618940638,
			b2: 1.19839281085285,
			a1: -1.69065929318241,
			a2: 0.73248077421585,
		}
	}
	f0 := 1681.974450955533
	gDB := 3.99984385397
	q := 0.707175236955419
	k := math.Tan(math.Pi * f0 / sr)
	v := math.Pow(10.0, gDB/20.0)
	k2 := k * k
	sq2 := math.Sqrt(2.0 * v)
	den := 1.0 + sq2*k/q + v*k2
	return kWeightBiquad{
		b0: (v + sq2*k + k2) / den,
		b1: 2.0 * (k2 - v) / den,
		b2: (v - sq2*k + k2) / den,
		a1: 2.0 * (v*k2 - 1.0) / den,
		a2: (1.0 - sq2*k/q + v*k2) / den,
	}
}

func newRLBFilter(sr float64) kWeightBiquad {
	if math.Abs(sr-48000.0) < 1.0 {
		return kWeightBiquad{
			b0: 1.0,
			b1: -2.0,
			b2: 1.0,
			a1: -1.99004745483398,
			a2: 0.99007225034108,
		}
	}
	f0 := 38.13547087602444
	q := 0.5003270373238773
	k := math.Tan(math.Pi * f0 / sr)
	k2 := k * k
	den := 1.0 + k/q + k2
	return kWeightBiquad{
		b0: 1.0 / den,
		b1: -2.0 / den,
		b2: 1.0 / den,
		a1: 2.0 * (k2 - 1.0) / den,
		a2: (1.0 - k/q + k2) / den,
	}
}

var polyphaseTaps = [4][12]float64{
	{0.0, 0.0, 0.0, 0.0, 0.0, 1.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0},
	{-0.01524, 0.03816, -0.07633, 0.14725, -0.32411, 0.89324, 0.40751, -0.13421, 0.06312, -0.03112, 0.01421, -0.00512},
	{-0.02112, 0.05211, -0.10423, 0.20312, -0.47215, 0.63662, 0.63662, -0.47215, 0.20312, -0.10423, 0.05211, -0.02112},
	{-0.00512, 0.01421, -0.03112, 0.06312, -0.13421, 0.40751, 0.89324, -0.32411, 0.14725, -0.07633, 0.03816, -0.01524},
}

type TelemetryAnalyzer struct {
	sampleRate float64

	preL kWeightBiquad
	preR kWeightBiquad
	rlbL kWeightBiquad
	rlbR kWeightBiquad

	momWindow   int
	stWindow    int
	hopSamples  int
	sampleCount int

	momBufL []float64
	momBufR []float64
	momPos  int
	momSumL float64
	momSumR float64

	stBufL []float64
	stBufR []float64
	stPos  int
	stSumL float64
	stSumR float64

	maxMomentary float64
	maxShortTerm float64

	momBlocks []float64
	stBlocks  []float64

	tpRingL [16]float64
	tpRingR [16]float64
	tpPos   int
	maxPeak float64
	maxTP   float64
	clipped int64

	sumL   float64
	sumR   float64
	sumLL  float64
	sumRR  float64
	sumLR  float64
	frames int64

	specBuf     []complex128
	specWindow  []float64
	specPos     int
	specSub     float64
	specLow     float64
	specLowMid  float64
	specMid     float64
	specHighMid float64
	specAir     float64
	specCount   int64
}

func NewTelemetryAnalyzer(sampleRate float64) *TelemetryAnalyzer {
	if sampleRate <= 0 || math.IsNaN(sampleRate) || math.IsInf(sampleRate, 0) {
		sampleRate = 48000
	}
	momWin := int(math.Round(0.400 * sampleRate))
	if momWin < 1 {
		momWin = 1
	}
	stWin := int(math.Round(3.000 * sampleRate))
	if stWin < 1 {
		stWin = 1
	}
	hop := int(math.Round(0.100 * sampleRate))
	if hop < 1 {
		hop = 1
	}

	const fftSize = 2048
	w := make([]float64, fftSize)
	for i := 0; i < fftSize; i++ {
		w[i] = 0.5 * (1.0 - math.Cos(2.0*math.Pi*float64(i)/float64(fftSize)))
	}

	a := &TelemetryAnalyzer{
		sampleRate:   sampleRate,
		preL:         newPreFilter(sampleRate),
		preR:         newPreFilter(sampleRate),
		rlbL:         newRLBFilter(sampleRate),
		rlbR:         newRLBFilter(sampleRate),
		momWindow:    momWin,
		stWindow:     stWin,
		hopSamples:   hop,
		momBufL:      make([]float64, momWin),
		momBufR:      make([]float64, momWin),
		stBufL:       make([]float64, stWin),
		stBufR:       make([]float64, stWin),
		maxMomentary: -100.0,
		maxShortTerm: -100.0,
		maxPeak:      0,
		maxTP:        0,
		momBlocks:    make([]float64, 0, 36000),
		stBlocks:     make([]float64, 0, 36000),
		specBuf:      make([]complex128, fftSize),
		specWindow:   w,
	}
	return a
}

func (a *TelemetryAnalyzer) Reset() {
	a.preL.reset()
	a.preR.reset()
	a.rlbL.reset()
	a.rlbR.reset()

	clear(a.momBufL)
	clear(a.momBufR)
	clear(a.stBufL)
	clear(a.stBufR)
	a.momPos = 0
	a.stPos = 0
	a.momSumL = 0
	a.momSumR = 0
	a.stSumL = 0
	a.stSumR = 0
	a.sampleCount = 0

	a.maxMomentary = -100.0
	a.maxShortTerm = -100.0
	a.momBlocks = a.momBlocks[:0]
	a.stBlocks = a.stBlocks[:0]

	clear(a.tpRingL[:])
	clear(a.tpRingR[:])
	a.tpPos = 0
	a.maxPeak = 0
	a.maxTP = 0
	a.clipped = 0

	a.sumL = 0
	a.sumR = 0
	a.sumLL = 0
	a.sumRR = 0
	a.sumLR = 0
	a.frames = 0

	clear(a.specBuf)
	a.specPos = 0
	a.specSub = 0
	a.specLow = 0
	a.specLowMid = 0
	a.specMid = 0
	a.specHighMid = 0
	a.specAir = 0
	a.specCount = 0
}

func (a *TelemetryAnalyzer) ProcessFrame(inL, inR float32) {
	if math.IsNaN(float64(inL)) || math.IsInf(float64(inL), 0) {
		inL = 0
	}
	if math.IsNaN(float64(inR)) || math.IsInf(float64(inR), 0) {
		inR = 0
	}

	xL := float64(inL)
	xR := float64(inR)

	absL := math.Abs(xL)
	absR := math.Abs(xR)
	if absL > a.maxPeak {
		a.maxPeak = absL
	}
	if absR > a.maxPeak {
		a.maxPeak = absR
	}
	if absL >= 0.99999 {
		a.clipped++
	}
	if absR >= 0.99999 {
		a.clipped++
	}

	tpP := a.tpPos
	a.tpRingL[tpP] = xL
	a.tpRingR[tpP] = xR

	for p := 0; p < 4; p++ {
		var subL, subR float64
		taps := polyphaseTaps[p]
		for k := 0; k < 12; k++ {
			idx := (tpP - k) & 15
			c := taps[k]
			subL += c * a.tpRingL[idx]
			subR += c * a.tpRingR[idx]
		}
		aSubL := math.Abs(subL)
		aSubR := math.Abs(subR)
		if aSubL > a.maxTP {
			a.maxTP = aSubL
		}
		if aSubR > a.maxTP {
			a.maxTP = aSubR
		}
	}
	a.tpPos = (tpP + 1) & 15

	a.sumL += xL
	a.sumR += xR
	a.sumLL += xL * xL
	a.sumRR += xR * xR
	a.sumLR += xL * xR
	a.frames++

	sMono := 0.5 * (xL + xR)
	a.specBuf[a.specPos] = complex(sMono*a.specWindow[a.specPos], 0)
	a.specPos++
	if a.specPos == len(a.specBuf) {
		a.processSpectrumBlock()
		a.specPos = 0
	}

	yL := a.rlbL.process(a.preL.process(xL))
	yR := a.rlbR.process(a.preR.process(xR))

	yL2 := yL * yL
	yR2 := yR * yR

	mP := a.momPos
	a.momSumL += yL2 - a.momBufL[mP]
	a.momSumR += yR2 - a.momBufR[mP]
	a.momBufL[mP] = yL2
	a.momBufR[mP] = yR2
	a.momPos++
	if a.momPos == a.momWindow {
		a.momPos = 0
	}
	if a.momSumL < 0 {
		a.momSumL = 0
	}
	if a.momSumR < 0 {
		a.momSumR = 0
	}

	sP := a.stPos
	a.stSumL += yL2 - a.stBufL[sP]
	a.stSumR += yR2 - a.stBufR[sP]
	a.stBufL[sP] = yL2
	a.stBufR[sP] = yR2
	a.stPos++
	if a.stPos == a.stWindow {
		a.stPos = 0
	}
	if a.stSumL < 0 {
		a.stSumL = 0
	}
	if a.stSumR < 0 {
		a.stSumR = 0
	}

	a.sampleCount++
	if a.sampleCount >= a.hopSamples {
		a.sampleCount = 0

		zMom := (a.momSumL + a.momSumR) / float64(a.momWindow)
		lMom := -100.0
		if zMom > 1e-12 {
			lMom = -0.691 + 10.0*math.Log10(zMom)
		}
		if lMom > a.maxMomentary {
			a.maxMomentary = lMom
		}
		a.momBlocks = append(a.momBlocks, zMom)

		zSt := (a.stSumL + a.stSumR) / float64(a.stWindow)
		lSt := -100.0
		if zSt > 1e-12 {
			lSt = -0.691 + 10.0*math.Log10(zSt)
		}
		if lSt > a.maxShortTerm {
			a.maxShortTerm = lSt
		}
		a.stBlocks = append(a.stBlocks, lSt)
	}
}

func (a *TelemetryAnalyzer) processSpectrumBlock() {
	FFT(a.specBuf)
	n := len(a.specBuf)
	half := n / 2
	binHz := a.sampleRate / float64(n)

	for k := 1; k < half; k++ {
		re := real(a.specBuf[k])
		im := imag(a.specBuf[k])
		pwr := re*re + im*im
		freq := float64(k) * binHz

		if freq < 60.0 {
			a.specSub += pwr
		} else if freq < 250.0 {
			a.specLow += pwr
		} else if freq < 1000.0 {
			a.specLowMid += pwr
		} else if freq < 4000.0 {
			a.specMid += pwr
		} else if freq < 8000.0 {
			a.specHighMid += pwr
		} else {
			a.specAir += pwr
		}
	}
	a.specCount++
}

func (a *TelemetryAnalyzer) ProcessInterleaved(samples []float32) {
	frames := len(samples) / 2
	if frames == 0 {
		return
	}
	_ = samples[2*frames-1]
	for i := 0; i < frames; i++ {
		a.ProcessFrame(samples[2*i], samples[2*i+1])
	}
}

func (a *TelemetryAnalyzer) ProcessStereo(left, right []float32) {
	n := len(left)
	if len(right) < n {
		n = len(right)
	}
	if n == 0 {
		return
	}
	_ = left[n-1]
	_ = right[n-1]
	for i := 0; i < n; i++ {
		a.ProcessFrame(left[i], right[i])
	}
}

func (a *TelemetryAnalyzer) Report() TelemetryReport {
	if a.specCount == 0 && a.specPos > 0 {
		for i := a.specPos; i < len(a.specBuf); i++ {
			a.specBuf[i] = 0
		}
		a.processSpectrumBlock()
	}

	integrated := -70.0
	if len(a.momBlocks) > 0 {
		var zSum float64
		var count int
		for _, z := range a.momBlocks {
			if z > 1e-12 {
				l := -0.691 + 10.0*math.Log10(z)
				if l >= -70.0 {
					zSum += z
					count++
				}
			}
		}
		if count > 0 {
			zAvg := zSum / float64(count)
			relThresh := -0.691 + 10.0*math.Log10(zAvg) - 10.0

			var finalZ float64
			var finalCount int
			for _, z := range a.momBlocks {
				if z > 1e-12 {
					l := -0.691 + 10.0*math.Log10(z)
					if l >= -70.0 && l >= relThresh {
						finalZ += z
						finalCount++
					}
				}
			}
			if finalCount > 0 {
				integrated = -0.691 + 10.0*math.Log10(finalZ/float64(finalCount))
			}
		}
	}

	lra := 0.0
	var validST []float64
	for _, l := range a.stBlocks {
		if l >= -70.0 {
			validST = append(validST, l)
		}
	}
	if len(validST) >= 2 {
		var sumPower float64
		for _, l := range validST {
			sumPower += math.Pow(10.0, (l+0.691)/10.0)
		}
		avgPower := sumPower / float64(len(validST))
		stRelThresh := -0.691 + 10.0*math.Log10(avgPower) - 20.0

		var lraBlocks []float64
		for _, l := range validST {
			if l >= stRelThresh {
				lraBlocks = append(lraBlocks, l)
			}
		}
		if len(lraBlocks) >= 2 {
			sort.Float64s(lraBlocks)
			idx10 := int(math.Floor(0.10 * float64(len(lraBlocks))))
			idx95 := int(math.Floor(0.95 * float64(len(lraBlocks))))
			if idx95 >= len(lraBlocks) {
				idx95 = len(lraBlocks) - 1
			}
			lra = lraBlocks[idx95] - lraBlocks[idx10]
		}
	}

	samplePeakDBFS := -100.0
	if a.maxPeak > 1e-6 {
		samplePeakDBFS = 20.0 * math.Log10(a.maxPeak)
	}
	truePeakDBFS := -100.0
	if a.maxTP > 1e-6 {
		truePeakDBFS = 20.0 * math.Log10(a.maxTP)
	}

	correlation := 1.0
	meanL := 0.0
	meanR := 0.0
	if a.frames > 0 {
		meanL = a.sumL / float64(a.frames)
		meanR = a.sumR / float64(a.frames)
		cov := (a.sumLR / float64(a.frames)) - meanL*meanR
		varL := (a.sumLL / float64(a.frames)) - meanL*meanL
		varR := (a.sumRR / float64(a.frames)) - meanR*meanR
		if varL > 1e-12 && varR > 1e-12 {
			correlation = cov / math.Sqrt(varL*varR)
			if correlation > 1.0 {
				correlation = 1.0
			} else if correlation < -1.0 {
				correlation = -1.0
			}
		}
	}

	totalSpecEnergy := a.specSub + a.specLow + a.specLowMid + a.specMid + a.specHighMid + a.specAir
	var subPct, lowPct, lowMidPct, midPct, highMidPct, airPct float64
	var subDB, lowDB, lowMidDB, midDB, highMidDB, airDB float64
	bandNorm := float64(a.frames)
	if bandNorm < 1.0 {
		bandNorm = 1.0
	}

	calcDB := func(e float64) float64 {
		if e > 1e-12 {
			return 10.0 * math.Log10(e/bandNorm)
		}
		return -100.0
	}
	subDB = calcDB(a.specSub)
	lowDB = calcDB(a.specLow)
	lowMidDB = calcDB(a.specLowMid)
	midDB = calcDB(a.specMid)
	highMidDB = calcDB(a.specHighMid)
	airDB = calcDB(a.specAir)

	if totalSpecEnergy > 1e-12 {
		subPct = (a.specSub / totalSpecEnergy) * 100.0
		lowPct = (a.specLow / totalSpecEnergy) * 100.0
		lowMidPct = (a.specLowMid / totalSpecEnergy) * 100.0
		midPct = (a.specMid / totalSpecEnergy) * 100.0
		highMidPct = (a.specHighMid / totalSpecEnergy) * 100.0
		airPct = (a.specAir / totalSpecEnergy) * 100.0
	}

	dur := float64(a.frames) / a.sampleRate
	return TelemetryReport{
		SampleRate:  int(math.Round(a.sampleRate)),
		TotalFrames: a.frames,
		DurationSec: math.Round(dur*100) / 100,
		Loudness: LoudnessReport{
			IntegratedLUFS:   math.Round(integrated*10) / 10,
			ShortTermMaxLUFS: math.Round(a.maxShortTerm*10) / 10,
			MomentaryMaxLUFS: math.Round(a.maxMomentary*10) / 10,
			LoudnessRangeLU:  math.Round(lra*10) / 10,
		},
		Peak: PeakReport{
			SamplePeakDBFS: math.Round(samplePeakDBFS*10) / 10,
			TruePeakDBFS:   math.Round(truePeakDBFS*10) / 10,
			ClippedSamples: a.clipped,
		},
		Phase: PhaseReport{
			Correlation: math.Round(correlation*100) / 100,
		},
		Spectrum: SpectrumReport{
			Sub:     SpectrumBandReport{EnergyDB: math.Round(subDB*10) / 10, Percentage: math.Round(subPct*10) / 10},
			Low:     SpectrumBandReport{EnergyDB: math.Round(lowDB*10) / 10, Percentage: math.Round(lowPct*10) / 10},
			LowMid:  SpectrumBandReport{EnergyDB: math.Round(lowMidDB*10) / 10, Percentage: math.Round(lowMidPct*10) / 10},
			Mid:     SpectrumBandReport{EnergyDB: math.Round(midDB*10) / 10, Percentage: math.Round(midPct*10) / 10},
			HighMid: SpectrumBandReport{EnergyDB: math.Round(highMidDB*10) / 10, Percentage: math.Round(highMidPct*10) / 10},
			Air:     SpectrumBandReport{EnergyDB: math.Round(airDB*10) / 10, Percentage: math.Round(airPct*10) / 10},
		},
		DCOffset: DCOffsetReport{
			Left:  math.Round(meanL*100000) / 100000,
			Right: math.Round(meanR*100000) / 100000,
		},
	}
}

func (a *TelemetryAnalyzer) ReportJSON() ([]byte, error) {
	rep := a.Report()
	return json.MarshalIndent(rep, "", "  ")
}

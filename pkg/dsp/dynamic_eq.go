package dsp

import (
	"math"
)

type DynamicEQFilterMode int

const (
	DynamicEQBell DynamicEQFilterMode = iota
	DynamicEQLowShelf
	DynamicEQHighShelf
	DynamicEQNotch
)

type DynamicBandConfig struct {
	Mode            DynamicEQFilterMode
	Frequency       float64
	Q               float64
	StaticGainDB    float64
	ThresholdDB     float64
	Ratio           float64
	AttackMs        float64
	ReleaseMs       float64
	MaxGainChangeDB float64
}

func DefaultDynamicBandConfig(mode DynamicEQFilterMode, freq float64) DynamicBandConfig {
	return DynamicBandConfig{
		Mode:            mode,
		Frequency:       freq,
		Q:               1.0,
		StaticGainDB:    0.0,
		ThresholdDB:     -18.0,
		Ratio:           2.0,
		AttackMs:        10.0,
		ReleaseMs:       80.0,
		MaxGainChangeDB: -12.0,
	}
}

type dynamicBand struct {
	cfg DynamicBandConfig

	filtL Biquad
	filtR Biquad

	scFiltL Biquad
	scFiltR Biquad

	rmsEnvL float64
	rmsEnvR float64

	currentDynDBL float64
	currentDynDBR float64

	attCoeff float64
	relCoeff float64

	updateCounter int
}

type DynamicEQ struct {
	sampleRate float64
	bands      [4]dynamicBand

	harshnessEnabled     bool
	harshnessSensitivity float64
	harshFiltL           Biquad
	harshFiltR           Biquad
	harshScL             Biquad
	harshScR             Biquad
	harshRmsL            float64
	harshRmsR            float64
	harshDynDBL          float64
	harshDynDBR          float64
	harshCounter         int
}

func NewDynamicEQ(sampleRate float64) *DynamicEQ {
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	eq := &DynamicEQ{
		sampleRate:           sampleRate,
		harshnessSensitivity: 0.5,
	}

	eq.bands[0].cfg = DefaultDynamicBandConfig(DynamicEQLowShelf, 100.0)
	eq.bands[1].cfg = DefaultDynamicBandConfig(DynamicEQBell, 500.0)
	eq.bands[2].cfg = DefaultDynamicBandConfig(DynamicEQBell, 2000.0)
	eq.bands[3].cfg = DefaultDynamicBandConfig(DynamicEQHighShelf, 8000.0)

	for i := 0; i < 4; i++ {
		eq.rebuildBand(i)
	}
	eq.rebuildHarshness()
	return eq
}

func (eq *DynamicEQ) rebuildBand(i int) {
	b := &eq.bands[i]
	cfg := b.cfg
	sr := eq.sampleRate

	var mode FilterMode
	filtQ := cfg.Q
	switch cfg.Mode {
	case DynamicEQLowShelf:
		mode = LowShelf
	case DynamicEQHighShelf:
		mode = HighShelf
	case DynamicEQNotch:
		mode = Peaking
		if filtQ < 4.0 {
			filtQ = 4.0
		}
	default:
		mode = Peaking
	}

	b.filtL = *NewBiquadGain(mode, cfg.Frequency, filtQ, cfg.StaticGainDB, sr)
	b.filtR = *NewBiquadGain(mode, cfg.Frequency, filtQ, cfg.StaticGainDB, sr)

	scQ := cfg.Q
	if scQ < 0.5 {
		scQ = 0.5
	}
	b.scFiltL = *NewBiquad(Bandpass, cfg.Frequency, scQ, sr)
	b.scFiltR = *NewBiquad(Bandpass, cfg.Frequency, scQ, sr)

	attMs := cfg.AttackMs
	if attMs < 0.1 {
		attMs = 0.1
	}
	relMs := cfg.ReleaseMs
	if relMs < 1.0 {
		relMs = 1.0
	}
	b.attCoeff = 1.0 - math.Exp(-1000.0/(attMs*sr))
	b.relCoeff = 1.0 - math.Exp(-1000.0/(relMs*sr))
}

func (eq *DynamicEQ) rebuildHarshness() {
	sr := eq.sampleRate
	fc := 3500.0
	q := 2.5
	eq.harshFiltL = *NewBiquadGain(Peaking, fc, q, 0, sr)
	eq.harshFiltR = *NewBiquadGain(Peaking, fc, q, 0, sr)
	eq.harshScL = *NewBiquad(Bandpass, fc, q, sr)
	eq.harshScR = *NewBiquad(Bandpass, fc, q, sr)
}

func (eq *DynamicEQ) SetBand(index int, cfg DynamicBandConfig) {
	if index < 0 || index >= 4 {
		return
	}
	if cfg.Frequency < 20.0 {
		cfg.Frequency = 20.0
	} else if cfg.Frequency > eq.sampleRate*0.48 {
		cfg.Frequency = eq.sampleRate * 0.48
	}
	if cfg.Q < 0.1 {
		cfg.Q = 0.1
	} else if cfg.Q > 20.0 {
		cfg.Q = 20.0
	}
	if cfg.Ratio < 1.0 {
		cfg.Ratio = 1.0
	} else if cfg.Ratio > 20.0 {
		cfg.Ratio = 20.0
	}
	eq.bands[index].cfg = cfg
	eq.rebuildBand(index)
}

func (eq *DynamicEQ) SetHarshnessTamer(enabled bool, sensitivity float64) {
	eq.harshnessEnabled = enabled
	if sensitivity < 0 {
		sensitivity = 0
	} else if sensitivity > 1.0 {
		sensitivity = 1.0
	}
	eq.harshnessSensitivity = sensitivity
}

func (eq *DynamicEQ) Reset() {
	for i := 0; i < 4; i++ {
		b := &eq.bands[i]
		b.filtL.Reset()
		b.filtR.Reset()
		b.scFiltL.Reset()
		b.scFiltR.Reset()
		b.rmsEnvL = 0
		b.rmsEnvR = 0
		b.currentDynDBL = 0
		b.currentDynDBR = 0
		b.updateCounter = 0
	}
	eq.harshFiltL.Reset()
	eq.harshFiltR.Reset()
	eq.harshScL.Reset()
	eq.harshScR.Reset()
	eq.harshRmsL = 0
	eq.harshRmsR = 0
	eq.harshDynDBL = 0
	eq.harshDynDBR = 0
	eq.harshCounter = 0
}

func (eq *DynamicEQ) ProcessFrame(inL, inR float32) (float32, float32) {
	if math.Abs(float64(inL)) < 1e-25 || math.IsNaN(float64(inL)) || math.IsInf(float64(inL), 0) {
		inL = 0
	}
	if math.Abs(float64(inR)) < 1e-25 || math.IsNaN(float64(inR)) || math.IsInf(float64(inR), 0) {
		inR = 0
	}

	curL := inL
	curR := inR

	for i := 0; i < 4; i++ {
		b := &eq.bands[i]
		cfg := &b.cfg

		scL := b.scFiltL.ProcessSample(curL)
		scR := b.scFiltR.ProcessSample(curR)

		sqL := float64(scL * scL)
		sqR := float64(scR * scR)

		if sqL > b.rmsEnvL {
			b.rmsEnvL += b.attCoeff * (sqL - b.rmsEnvL)
		} else {
			b.rmsEnvL += b.relCoeff * (sqL - b.rmsEnvL)
		}
		if b.rmsEnvL < 1e-25 {
			b.rmsEnvL = 0
		}

		if sqR > b.rmsEnvR {
			b.rmsEnvR += b.attCoeff * (sqR - b.rmsEnvR)
		} else {
			b.rmsEnvR += b.relCoeff * (sqR - b.rmsEnvR)
		}
		if b.rmsEnvR < 1e-25 {
			b.rmsEnvR = 0
		}

		b.updateCounter++
		if b.updateCounter >= 16 {
			b.updateCounter = 0

			thresh := cfg.ThresholdDB
			ratio := cfg.Ratio
			maxChg := cfg.MaxGainChangeDB

			lvlDBL := -100.0
			if b.rmsEnvL > 1e-12 {
				lvlDBL = 10.0 * math.Log10(b.rmsEnvL)
			}
			overL := lvlDBL - thresh
			targetDynL := 0.0
			if overL > 0 && ratio > 1.0 {
				dynReduction := overL * (1.0 - 1.0/ratio)
				if maxChg < 0 {
					if dynReduction > -maxChg {
						dynReduction = -maxChg
					}
					targetDynL = -dynReduction
				} else {
					if dynReduction > maxChg {
						dynReduction = maxChg
					}
					targetDynL = dynReduction
				}
			}
			b.currentDynDBL = targetDynL
			b.filtL.SetGainDB(cfg.StaticGainDB + targetDynL)

			lvlDBR := -100.0
			if b.rmsEnvR > 1e-12 {
				lvlDBR = 10.0 * math.Log10(b.rmsEnvR)
			}
			overR := lvlDBR - thresh
			targetDynR := 0.0
			if overR > 0 && ratio > 1.0 {
				dynReduction := overR * (1.0 - 1.0/ratio)
				if maxChg < 0 {
					if dynReduction > -maxChg {
						dynReduction = -maxChg
					}
					targetDynR = -dynReduction
				} else {
					if dynReduction > maxChg {
						dynReduction = maxChg
					}
					targetDynR = dynReduction
				}
			}
			b.currentDynDBR = targetDynR
			b.filtR.SetGainDB(cfg.StaticGainDB + targetDynR)
		}

		curL = b.filtL.ProcessSample(curL)
		curR = b.filtR.ProcessSample(curR)
	}

	if eq.harshnessEnabled {
		hScL := eq.harshScL.ProcessSample(curL)
		hScR := eq.harshScR.ProcessSample(curR)

		hSqL := float64(hScL * hScL)
		hSqR := float64(hScR * hScR)

		attH := 0.1
		relH := 0.01

		if hSqL > eq.harshRmsL {
			eq.harshRmsL += attH * (hSqL - eq.harshRmsL)
		} else {
			eq.harshRmsL += relH * (hSqL - eq.harshRmsL)
		}
		if eq.harshRmsL < 1e-25 {
			eq.harshRmsL = 0
		}
		if hSqR > eq.harshRmsR {
			eq.harshRmsR += attH * (hSqR - eq.harshRmsR)
		} else {
			eq.harshRmsR += relH * (hSqR - eq.harshRmsR)
		}
		if eq.harshRmsR < 1e-25 {
			eq.harshRmsR = 0
		}

		eq.harshCounter++
		if eq.harshCounter >= 16 {
			eq.harshCounter = 0
			threshH := -24.0 + (1.0-eq.harshnessSensitivity)*12.0

			lvlH_L := -100.0
			if eq.harshRmsL > 1e-12 {
				lvlH_L = 10.0 * math.Log10(eq.harshRmsL)
			}
			overH_L := lvlH_L - threshH
			cutL := 0.0
			if overH_L > 0 {
				cutL = overH_L * 0.75
				if cutL > 15.0 {
					cutL = 15.0
				}
			}
			eq.harshDynDBL = -cutL
			eq.harshFiltL.SetGainDB(-cutL)

			lvlH_R := -100.0
			if eq.harshRmsR > 1e-12 {
				lvlH_R = 10.0 * math.Log10(eq.harshRmsR)
			}
			overH_R := lvlH_R - threshH
			cutR := 0.0
			if overH_R > 0 {
				cutR = overH_R * 0.75
				if cutR > 15.0 {
					cutR = 15.0
				}
			}
			eq.harshDynDBR = -cutR
			eq.harshFiltR.SetGainDB(-cutR)
		}

		curL = eq.harshFiltL.ProcessSample(curL)
		curR = eq.harshFiltR.ProcessSample(curR)
	}

	if math.IsNaN(float64(curL)) || math.IsInf(float64(curL), 0) {
		curL = 0
	}
	if math.IsNaN(float64(curR)) || math.IsInf(float64(curR), 0) {
		curR = 0
	}
	return curL, curR
}

func (eq *DynamicEQ) Process(in, out []float32) {
	n := len(out)
	if len(in) < n {
		n = len(in)
	}
	if n == 0 {
		return
	}
	_ = in[n-1]
	_ = out[n-1]
	for i := 0; i < n; i++ {
		out[i], _ = eq.ProcessFrame(in[i], in[i])
	}
}

func (eq *DynamicEQ) ProcessStereo(inL, inR, outL, outR []float32) {
	n := len(outL)
	if len(outR) < n {
		n = len(outR)
	}
	if len(inL) < n {
		n = len(inL)
	}
	if len(inR) < n {
		n = len(inR)
	}
	if n == 0 {
		return
	}
	_ = inL[n-1]
	_ = inR[n-1]
	_ = outL[n-1]
	_ = outR[n-1]
	for i := 0; i < n; i++ {
		outL[i], outR[i] = eq.ProcessFrame(inL[i], inR[i])
	}
}

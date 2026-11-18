package sampler

import (
	"math"
	"strings"

	"barbiton/pkg/dsp"
	"barbiton/pkg/instruments"
)

var _ instruments.Instrument = (*Granular)(nil)
var _ instruments.ParamsVoicer = (*Granular)(nil)

type GranularConfig struct {
	GrainSizeMs float64
	Density     float64
	SprayMs     float64
	PitchJitter float64
	PanSpread   float32
	WindowType  string
	Position    float64
	Speed       float64
	Reverse     bool
	Attack      float64
	Decay       float64
	Sustain     float64
	Release     float64
}

func DefaultGranularConfig() GranularConfig {
	return GranularConfig{
		GrainSizeMs: 50.0,
		Density:     40.0,
		SprayMs:     10.0,
		PitchJitter: 0.0,
		PanSpread:   0.5,
		WindowType:  "hann",
		Position:    0.0,
		Speed:       1.0,
		Reverse:     false,
		Attack:      0.01,
		Decay:       0.1,
		Sustain:     1.0,
		Release:     0.2,
	}
}

type Grain struct {
	active  bool
	pos     float64
	inc     float64
	age     int
	length  int
	panL    float32
	panR    float32
	isGauss bool
}

type Granular struct {
	sample        *SampleData
	sampleRate    float64
	cfg           GranularConfig
	grains        [128]Grain
	spawnTimer    float64
	spawnInterval float64
	rngState      uint64
	currentPos    float64
	env           dsp.ADSR
	gate          float32
	gain          float32
	activePitch   int
	hasNote       bool
}

func NewGranular(sample *SampleData, sampleRate float64, cfg GranularConfig) *Granular {
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	g := &Granular{
		sample:     sample,
		sampleRate: sampleRate,
		rngState:   0xCAFEF00D12345678,
		gain:       1.0,
	}
	g.SetConfig(cfg)
	return g
}

func LoadGranularFile(path string, sampleRate float64) (*Granular, error) {
	sd, err := loadSample(path)
	if err != nil {
		return nil, err
	}
	return NewGranular(sd, sampleRate, DefaultGranularConfig()), nil
}

func (g *Granular) SetConfig(cfg GranularConfig) {
	if cfg.GrainSizeMs < 10.0 {
		cfg.GrainSizeMs = 10.0
	} else if cfg.GrainSizeMs > 100.0 {
		cfg.GrainSizeMs = 100.0
	}
	if cfg.Density < 1.0 {
		cfg.Density = 1.0
	} else if cfg.Density > 500.0 {
		cfg.Density = 500.0
	}
	if cfg.SprayMs < 0 {
		cfg.SprayMs = 0
	}
	if cfg.PanSpread < 0 {
		cfg.PanSpread = 0
	} else if cfg.PanSpread > 1.0 {
		cfg.PanSpread = 1.0
	}
	if cfg.Attack <= 0 {
		cfg.Attack = 0.005
	}
	if cfg.Release <= 0 {
		cfg.Release = 0.05
	}
	g.cfg = cfg
	g.spawnInterval = g.sampleRate / cfg.Density
	g.env.SetParameters(cfg.Attack, cfg.Decay, cfg.Sustain, cfg.Release)
}

func (g *Granular) SetParameters(params map[string]float32) {
	cfg := g.cfg
	if v, ok := params["grain_size_ms"]; ok {
		cfg.GrainSizeMs = float64(v)
	}
	if v, ok := params["density"]; ok {
		cfg.Density = float64(v)
	}
	if v, ok := params["spray_ms"]; ok {
		cfg.SprayMs = float64(v)
	}
	if v, ok := params["pitch_jitter_semitones"]; ok {
		cfg.PitchJitter = float64(v)
	} else if v, ok := params["pitch_jitter"]; ok {
		cfg.PitchJitter = float64(v)
	}
	if v, ok := params["pan_spread"]; ok {
		cfg.PanSpread = v
	}
	if v, ok := params["position"]; ok {
		cfg.Position = float64(v)
		g.currentPos = cfg.Position * float64(g.sampleFrames())
	}
	if v, ok := params["speed"]; ok {
		cfg.Speed = float64(v)
	}
	if v, ok := params["reverse"]; ok {
		cfg.Reverse = v > 0.5
	}
	if v, ok := params["volume"]; ok {
		g.gain = v
	}
	if v, ok := params["attack"]; ok {
		cfg.Attack = float64(v)
	}
	if v, ok := params["decay"]; ok {
		cfg.Decay = float64(v)
	}
	if v, ok := params["sustain"]; ok {
		cfg.Sustain = float64(v)
	}
	if v, ok := params["release"]; ok {
		cfg.Release = float64(v)
	}
	g.SetConfig(cfg)
}

func (g *Granular) sampleFrames() int {
	if g.sample == nil {
		return 0
	}
	return len(g.sample.Samples)
}

func (g *Granular) nextRand() float64 {
	x := g.rngState
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	g.rngState = x
	return float64(x&0xFFFFFFFFFFFF) / float64(0x1000000000000)
}

func (g *Granular) NoteOn(pitch int, velocity float32) {
	g.NoteOnParams(pitch, velocity, instruments.NoteParams{})
}

func (g *Granular) NoteOnParams(pitch int, velocity float32, params instruments.NoteParams) {
	g.activePitch = pitch
	g.hasNote = true
	g.gate = velocity
	g.env.Trigger()
}

func (g *Granular) NoteOff(pitch int) {
	if g.hasNote && g.activePitch == pitch {
		g.hasNote = false
		g.gate = 0
		g.env.Release()
	}
}

func (g *Granular) spawnGrain() {
	frames := g.sampleFrames()
	if frames <= 0 {
		return
	}

	slot := -1
	for i := 0; i < len(g.grains); i++ {
		if !g.grains[i].active {
			slot = i
			break
		}
	}
	if slot < 0 {
		return
	}

	grainLen := int(g.cfg.GrainSizeMs * 0.001 * g.sampleRate)
	if grainLen < 32 {
		grainLen = 32
	}

	spraySamp := (g.nextRand()*2.0 - 1.0) * (g.cfg.SprayMs * 0.001 * g.sampleRate)
	startPos := g.currentPos + spraySamp
	fLen := float64(frames)
	for startPos < 0 {
		startPos += fLen
	}
	for startPos >= fLen {
		startPos -= fLen
	}

	pitchOffset := (g.nextRand()*2.0 - 1.0) * g.cfg.PitchJitter
	noteOffset := float64(g.activePitch - 60)
	if !g.hasNote {
		noteOffset = 0
	}
	inc := math.Pow(2.0, (pitchOffset+noteOffset)/12.0)
	if g.cfg.Reverse {
		inc = -inc
	}

	panVal := float32((g.nextRand()*2.0 - 1.0) * float64(g.cfg.PanSpread))
	if panVal < -1.0 {
		panVal = -1.0
	} else if panVal > 1.0 {
		panVal = 1.0
	}

	angle := float64(panVal+1.0) * (math.Pi / 4.0)
	pL := float32(math.Cos(angle))
	pR := float32(math.Sin(angle))

	isGauss := strings.EqualFold(g.cfg.WindowType, "gauss")

	g.grains[slot] = Grain{
		active:  true,
		pos:     startPos,
		inc:     inc,
		age:     0,
		length:  grainLen,
		panL:    pL,
		panR:    pR,
		isGauss: isGauss,
	}
}

func (g *Granular) Process(buffer *dsp.Buffer, deltaTime float64) {
	n := buffer.Len()
	if n <= 0 {
		return
	}

	left := buffer.Left[:n]
	right := buffer.Right[:n]
	_ = left[n-1]
	_ = right[n-1]

	frames := g.sampleFrames()
	if frames <= 0 {
		return
	}

	samplesL := g.sample.Samples
	samplesR := g.sample.SamplesR
	hasStereoSample := len(samplesR) == len(samplesL)
	_ = samplesL[frames-1]
	if hasStereoSample {
		_ = samplesR[frames-1]
	}

	fFrames := float64(frames)
	posStep := g.cfg.Speed
	if g.cfg.Reverse {
		posStep = -posStep
	}

	dtSample := 1.0 / g.sampleRate

	for i := 0; i < n; i++ {
		envVal := g.env.Next(dtSample)
		if envVal < 1e-25 && !g.hasNote && g.env.Stage() == dsp.StageIdle {
			continue
		}

		g.spawnTimer += 1.0
		if g.spawnTimer >= g.spawnInterval {
			g.spawnTimer -= g.spawnInterval
			if g.hasNote || g.env.Stage() != dsp.StageIdle {
				g.spawnGrain()
			}
		}

		var outSampleL, outSampleR float32
		for k := 0; k < len(g.grains); k++ {
			gr := &g.grains[k]
			if !gr.active {
				continue
			}

			readPos := gr.pos
			for readPos < 0 {
				readPos += fFrames
			}
			for readPos >= fFrames {
				readPos -= fFrames
			}

			idx0 := int(readPos)
			if idx0 >= frames {
				idx0 = frames - 1
			}
			idx1 := idx0 + 1
			if idx1 >= frames {
				idx1 = 0
			}
			frac := float32(readPos - float64(idx0))

			sL0 := samplesL[idx0]
			sL1 := samplesL[idx1]
			sL := sL0 + (sL1-sL0)*frac

			var sR float32
			if hasStereoSample {
				sR0 := samplesR[idx0]
				sR1 := samplesR[idx1]
				sR = sR0 + (sR1-sR0)*frac
			} else {
				sR = sL
			}

			var win float32
			if gr.isGauss {
				x := (float64(gr.age)/float64(gr.length) - 0.5) / 0.2
				win = float32(math.Exp(-0.5 * x * x))
			} else {
				w := 2.0 * math.Pi * float64(gr.age) / float64(gr.length-1)
				win = float32(0.5 * (1.0 - math.Cos(w)))
			}

			outSampleL += sL * win * gr.panL
			outSampleR += sR * win * gr.panR

			gr.pos += gr.inc
			gr.age++
			if gr.age >= gr.length {
				gr.active = false
			}
		}

		g.currentPos += posStep
		for g.currentPos < 0 {
			g.currentPos += fFrames
		}
		for g.currentPos >= fFrames {
			g.currentPos -= fFrames
		}

		amp := envVal * float64(g.gain)
		if g.hasNote && g.gate > 0 {
			amp *= float64(g.gate)
		}
		fAmp := float32(amp)

		sLFinal := outSampleL * fAmp
		sRFinal := outSampleR * fAmp

		if math.Abs(float64(sLFinal)) < 1e-25 || math.IsNaN(float64(sLFinal)) || math.IsInf(float64(sLFinal), 0) {
			sLFinal = 0
		} else if sLFinal > 10.0 {
			sLFinal = 10.0
		} else if sLFinal < -10.0 {
			sLFinal = -10.0
		}
		if math.Abs(float64(sRFinal)) < 1e-25 || math.IsNaN(float64(sRFinal)) || math.IsInf(float64(sRFinal), 0) {
			sRFinal = 0
		} else if sRFinal > 10.0 {
			sRFinal = 10.0
		} else if sRFinal < -10.0 {
			sRFinal = -10.0
		}

		if math.Abs(float64(left[i])) < 1e-25 || math.IsNaN(float64(left[i])) || math.IsInf(float64(left[i]), 0) {
			left[i] = 0
		}
		if math.Abs(float64(right[i])) < 1e-25 || math.IsNaN(float64(right[i])) || math.IsInf(float64(right[i]), 0) {
			right[i] = 0
		}
		left[i] += sLFinal
		if left[i] > 10.0 {
			left[i] = 10.0
		} else if left[i] < -10.0 {
			left[i] = -10.0
		}
		right[i] += sRFinal
		if right[i] > 10.0 {
			right[i] = 10.0
		} else if right[i] < -10.0 {
			right[i] = -10.0
		}
	}
}

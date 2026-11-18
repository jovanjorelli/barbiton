package sampler

import (
	"math"
	"strings"

	"barbiton/pkg/instruments"
)

type LegatoMode int

const (
	LegatoOff LegatoMode = iota
	LegatoMono
	LegatoPoly
)

func ParseLegatoMode(s string) LegatoMode {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "mono", "monophonic", "1":
		return LegatoMono
	case "poly", "polyphonic", "2":
		return LegatoPoly
	default:
		return LegatoOff
	}
}

type LegatoTransition struct {
	Active     bool
	FromPitch  int
	ToPitch    int
	Interval   int
	Duration   float64
	Progress   float64
	PhaseAlign float32
	TransRg    *Region
}

type legatoHeldNote struct {
	pitch    int
	velocity float32
	params   instruments.NoteParams
}

type LegatoEngine struct {
	mode          LegatoMode
	crossfadeTime float64

	held       [16]legatoHeldNote
	heldCount  int
	lastPitch  int
	hasLast    bool
	polyLines  [16]int
	polyActive [16]bool
}

func NewLegatoEngine() LegatoEngine {
	return LegatoEngine{
		mode:          LegatoOff,
		crossfadeTime: 0.050,
	}
}

func (le *LegatoEngine) SetMode(m LegatoMode) {
	le.mode = m
}

func (le *LegatoEngine) Mode() LegatoMode {
	return le.mode
}

func (le *LegatoEngine) SetCrossfade(dur float64) {
	if dur < 0.030 {
		dur = 0.030
	} else if dur > 0.080 {
		dur = 0.080
	}
	le.crossfadeTime = dur
}

func (le *LegatoEngine) Crossfade() float64 {
	return le.crossfadeTime
}

func (le *LegatoEngine) Reset() {
	le.heldCount = 0
	le.hasLast = false
	le.lastPitch = 0
	clear(le.polyActive[:])
	clear(le.polyLines[:])
}

func (le *LegatoEngine) OnNoteOn(pitch int, vel float32, params instruments.NoteParams) (isLegato bool, fromPitch int, interval int) {
	if le.mode == LegatoOff {
		return false, 0, 0
	}

	if le.mode == LegatoMono {
		if le.heldCount > 0 && le.hasLast && le.lastPitch != pitch {
			diff := pitch - le.lastPitch
			if diff >= -12 && diff <= 12 {
				isLegato = true
				fromPitch = le.lastPitch
				interval = diff
			}
		}
		le.pushHeld(pitch, vel, params)
		le.lastPitch = pitch
		le.hasLast = true
		return isLegato, fromPitch, interval
	}

	bestIdx := -1
	bestDist := 999
	for i := 0; i < 16; i++ {
		if le.polyActive[i] {
			d := pitch - le.polyLines[i]
			absD := d
			if absD < 0 {
				absD = -absD
			}
			if absD > 0 && absD <= 12 && absD < bestDist {
				bestDist = absD
				bestIdx = i
				interval = d
				fromPitch = le.polyLines[i]
			}
		}
	}

	if bestIdx >= 0 {
		isLegato = true
		le.polyLines[bestIdx] = pitch
	} else {
		for i := 0; i < 16; i++ {
			if !le.polyActive[i] {
				le.polyActive[i] = true
				le.polyLines[i] = pitch
				break
			}
		}
	}
	le.pushHeld(pitch, vel, params)
	return isLegato, fromPitch, interval
}

func (le *LegatoEngine) OnNoteOff(pitch int) (hasReturn bool, returnPitch int, returnVel float32, returnParams instruments.NoteParams) {
	le.removeHeld(pitch)

	if le.mode == LegatoPoly {
		for i := 0; i < 16; i++ {
			if le.polyActive[i] && le.polyLines[i] == pitch {
				le.polyActive[i] = false
				break
			}
		}
		return false, 0, 0, instruments.NoteParams{}
	}

	if le.mode == LegatoMono {
		if le.hasLast && le.lastPitch == pitch {
			if le.heldCount > 0 {
				top := le.held[le.heldCount-1]
				le.lastPitch = top.pitch
				return true, top.pitch, top.velocity, top.params
			}
			le.hasLast = false
		}
	}
	return false, 0, 0, instruments.NoteParams{}
}

func (le *LegatoEngine) pushHeld(pitch int, vel float32, params instruments.NoteParams) {
	for i := 0; i < le.heldCount; i++ {
		if le.held[i].pitch == pitch {
			le.held[i].velocity = vel
			le.held[i].params = params
			return
		}
	}
	if le.heldCount < 16 {
		le.held[le.heldCount] = legatoHeldNote{pitch: pitch, velocity: vel, params: params}
		le.heldCount++
	}
}

func (le *LegatoEngine) removeHeld(pitch int) {
	idx := -1
	for i := 0; i < le.heldCount; i++ {
		if le.held[i].pitch == pitch {
			idx = i
			break
		}
	}
	if idx >= 0 {
		for i := idx; i < le.heldCount-1; i++ {
			le.held[i] = le.held[i+1]
		}
		le.heldCount--
	}
}

func FindLegatoRegion(regions []Region, fromPitch, toPitch int, vel float32) *Region {
	interval := toPitch - fromPitch
	var intStr string
	if interval > 0 {
		intStr = "+" + itoa(interval)
	} else {
		intStr = itoa(interval)
	}

	iv := int(vel * 127.0)
	for i := range regions {
		rg := &regions[i]
		if rg.Sample == nil {
			continue
		}
		if rg.Matches(toPitch, iv) {
			if rg.Trigger == "legato" {
				return rg
			}
			p := strings.ToLower(rg.SamplePath)
			if strings.Contains(p, "_leg_") || strings.Contains(p, "legato") {
				if strings.Contains(p, intStr) {
					return rg
				}
			}
		}
	}

	for i := range regions {
		rg := &regions[i]
		if rg.Sample != nil && rg.Matches(toPitch, iv) && rg.Trigger == "legato" {
			return rg
		}
	}
	return nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	var buf [16]byte
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + (n % 10))
		n /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

func ComputePhaseAlignment(prevBuf, targetBuf []float32) float32 {
	n := len(prevBuf)
	if len(targetBuf) < n {
		n = len(targetBuf)
	}
	if n == 0 {
		return 1.0
	}
	_ = prevBuf[n-1]
	_ = targetBuf[n-1]

	var dotProd float64
	var normA float64
	var normB float64
	for i := 0; i < n; i++ {
		a := float64(prevBuf[i])
		b := float64(targetBuf[i])
		if math.IsNaN(a) || math.IsInf(a, 0) || math.Abs(a) < 1e-25 {
			a = 0
		}
		if math.IsNaN(b) || math.IsInf(b, 0) || math.Abs(b) < 1e-25 {
			b = 0
		}
		dotProd += a * b
		normA += a * a
		normB += b * b
	}

	if normA < 1e-12 || normB < 1e-12 || math.IsNaN(normA) || math.IsNaN(normB) || math.IsInf(normA, 0) || math.IsInf(normB, 0) {
		return 1.0
	}
	corr := dotProd / math.Sqrt(normA*normB)
	if math.IsNaN(corr) || math.IsInf(corr, 0) {
		return 1.0
	}
	if corr < -0.2 {
		return -1.0
	}
	return 1.0
}

package sampler

import (
	"math"
	"testing"

	"barbiton/pkg/dsp"
	"barbiton/pkg/instruments"
)

func TestLegatoOverlapDetectionAndIntervals(t *testing.T) {
	eng := NewLegatoEngine()
	eng.SetMode(LegatoMono)
	eng.SetCrossfade(0.050)

	isLeg, from, interval := eng.OnNoteOn(60, 0.8, instruments.NoteParams{})
	if isLeg {
		t.Fatalf("first note must not be legato")
	}

	isLeg, from, interval = eng.OnNoteOn(62, 0.8, instruments.NoteParams{})
	if !isLeg || from != 60 || interval != 2 {
		t.Fatalf("major 2nd transition failed: isLeg=%v, from=%d, interval=%d", isLeg, from, interval)
	}

	isLeg, from, interval = eng.OnNoteOn(50, 0.8, instruments.NoteParams{})
	if !isLeg || from != 62 || interval != -12 {
		t.Fatalf("octave down transition failed: isLeg=%v, from=%d, interval=%d", isLeg, from, interval)
	}

	isLeg, from, interval = eng.OnNoteOn(70, 0.8, instruments.NoteParams{})
	if isLeg {
		t.Fatalf("interval +20 semitones exceeds octave limit [-12, +12], got isLeg=%v", isLeg)
	}

	hasRet, retPitch, _, _ := eng.OnNoteOff(70)
	if !hasRet || retPitch != 50 {
		t.Fatalf("trill return note failed: hasRet=%v, retPitch=%d", hasRet, retPitch)
	}
}

func TestLegatoPolyphonicVoiceBinding(t *testing.T) {
	eng := NewLegatoEngine()
	eng.SetMode(LegatoPoly)

	isLeg1, _, _ := eng.OnNoteOn(48, 0.8, instruments.NoteParams{})
	if isLeg1 {
		t.Fatalf("bass note must not be legato")
	}

	isLeg2, _, _ := eng.OnNoteOn(72, 0.8, instruments.NoteParams{})
	if isLeg2 {
		t.Fatalf("soprano note far from bass must not be legato")
	}

	isLeg3, from3, int3 := eng.OnNoteOn(74, 0.8, instruments.NoteParams{})
	if !isLeg3 || from3 != 72 || int3 != 2 {
		t.Fatalf("soprano step must bind to 72: isLeg=%v, from=%d, int=%d", isLeg3, from3, int3)
	}

	isLeg4, from4, int4 := eng.OnNoteOn(47, 0.8, instruments.NoteParams{})
	if !isLeg4 || from4 != 48 || int4 != -1 {
		t.Fatalf("bass half-step must bind to 48: isLeg=%v, from=%d, int=%d", isLeg4, from4, int4)
	}
}

func TestLegatoRegionSelection(t *testing.T) {
	sd := &SampleData{Samples: make([]float32, 1000), SampleRate: 48000, Channels: 1}

	rMain := newRegion()
	rMain.Sample = sd
	rMain.SamplePath = "strings_c4.wav"
	rMain.LoKey, rMain.HiKey = 60, 60

	rLeg := newRegion()
	rLeg.Sample = sd
	rLeg.SamplePath = "strings_leg_+2.wav"
	rLeg.LoKey, rLeg.HiKey = 62, 62
	rLeg.Trigger = "legato"

	regs := []Region{rMain, rLeg}

	matched := FindLegatoRegion(regs, 60, 62, 0.8)
	if matched == nil || matched.SamplePath != "strings_leg_+2.wav" {
		t.Fatalf("FindLegatoRegion failed to select dedicated legato region: %+v", matched)
	}
}

func TestLegatoPhaseAlignmentCombFilterProtection(t *testing.T) {
	n := 256
	bufInPhaseA := make([]float32, n)
	bufInPhaseB := make([]float32, n)
	bufAntiPhase := make([]float32, n)

	for i := 0; i < n; i++ {
		val := float32(math.Sin(2.0 * math.Pi * float64(i) / 32.0))
		bufInPhaseA[i] = val
		bufInPhaseB[i] = val
		bufAntiPhase[i] = -val
	}

	alignPos := ComputePhaseAlignment(bufInPhaseA, bufInPhaseB)
	if alignPos != 1.0 {
		t.Fatalf("in-phase alignment = %v, want 1.0", alignPos)
	}

	alignNeg := ComputePhaseAlignment(bufInPhaseA, bufAntiPhase)
	if alignNeg != -1.0 {
		t.Fatalf("anti-phase alignment = %v, want -1.0 to cancel comb filtering", alignNeg)
	}
}

func TestTrueLegatoSamplerAcousticTransition(t *testing.T) {
	sr := 48000.0
	samples60 := make([]float32, 48000)
	samples62 := make([]float32, 48000)
	for i := range samples60 {
		samples60[i] = float32(math.Sin(2.0 * math.Pi * 261.63 * float64(i) / sr))
		samples62[i] = float32(math.Sin(2.0 * math.Pi * 293.66 * float64(i) / sr))
	}

	sd60 := &SampleData{Samples: samples60, SampleRate: int(sr), Channels: 1}
	sd62 := &SampleData{Samples: samples62, SampleRate: int(sr), Channels: 1}

	r60 := newRegion()
	r60.Sample = sd60
	r60.SamplePath = "c4.wav"
	r60.LoKey, r60.HiKey, r60.PitchKeyCenter = 60, 60, 60

	r62 := newRegion()
	r62.Sample = sd62
	r62.SamplePath = "d4.wav"
	r62.LoKey, r62.HiKey, r62.PitchKeyCenter = 62, 62, 62

	sfz := &SFZFile{
		Regions: []Region{r60, r62},
	}

	s := New(sr)
	s.Load(sfz)
	s.SetLegatoMode(LegatoMono)
	s.SetLegatoCrossfade(0.050)

	s.NoteOn(60, 0.8)

	buf := dsp.NewStereoBuffer(512)
	buf.SetLen(512)
	s.Process(buf, float64(buf.Len())/sr)

	s.NoteOn(62, 0.8)

	if s.ActiveVoices() < 2 {
		t.Fatalf("both voices must be active during legato crossfade: got %d", s.ActiveVoices())
	}

	for i := 0; i < 6; i++ {
		s.Process(buf, float64(buf.Len())/sr)
		var maxVal float32
		for j := 0; j < buf.Len(); j++ {
			v := float32(math.Abs(float64(buf.Left[j])))
			if v > maxVal {
				maxVal = v
			}
		}
		if maxVal < 0.05 {
			t.Fatalf("crossfade dropout detected during legato morph at block %d: maxVal=%v", i, maxVal)
		}
	}

	allocs := testing.AllocsPerRun(100, func() {
		s.Process(buf, float64(buf.Len())/sr)
	})
	if allocs != 0 {
		t.Fatalf("True Legato Process allocs = %v, want 0", allocs)
	}

	s.NoteOff(62)
	s.NoteOff(60)
}

func TestLegatoPhaseAlignmentPoisonSanitization(t *testing.T) {
	bufA := []float32{float32(math.NaN()), float32(math.Inf(1)), 1e-35, 0.5}
	bufB := []float32{float32(math.Inf(-1)), float32(math.NaN()), -1e-35, -0.5}
	align := ComputePhaseAlignment(bufA, bufB)
	if math.IsNaN(float64(align)) || math.IsInf(float64(align), 0) {
		t.Fatalf("ComputePhaseAlignment returned non-finite: %v", align)
	}
	if align != 1.0 && align != -1.0 {
		t.Fatalf("ComputePhaseAlignment must be 1.0 or -1.0, got %v", align)
	}
}

package sampler

import (
	"math"
	"testing"

	"barbiton/pkg/dsp"
)

func TestSFZ2HeadersAndMasterHierarchy(t *testing.T) {
	sfzText := `
<control>
default_path=test/

<global>
volume=-2.0
ampeg_attack=0.01

<master>
volume=-4.0
ampeg_decay=0.2

<group>
group_label=Strings
fil_type=lpf_2p
cutoff=3000

<region>
sample=sample1.wav
key=60

<master>
volume=-6.0
ampeg_decay=0.5

<group>
group_label=Brass
fil_type=hpf_2p
cutoff=1000

<region>
sample=sample2.wav
key=72
`
	f, err := ParseSFZ([]byte(sfzText))
	if err != nil {
		t.Fatalf("ParseSFZ failed: %v", err)
	}

	if len(f.Regions) != 2 {
		t.Fatalf("regions = %d, want 2", len(f.Regions))
	}

	r0 := f.Regions[0]
	if r0.Volume != -4.0 {
		t.Errorf("r0 volume = %v, want -4.0 from master", r0.Volume)
	}
	if r0.AmpEG.Attack != 0.01 {
		t.Errorf("r0 attack = %v, want 0.01 from global", r0.AmpEG.Attack)
	}
	if r0.AmpEG.Decay != 0.2 {
		t.Errorf("r0 decay = %v, want 0.2 from first master", r0.AmpEG.Decay)
	}
	if r0.GroupLabel != "Strings" || r0.FilType != "lpf_2p" || r0.Cutoff != 3000 {
		t.Errorf("r0 group properties mismatch: label=%s, fil=%s, cut=%v", r0.GroupLabel, r0.FilType, r0.Cutoff)
	}

	r1 := f.Regions[1]
	if r1.Volume != -6.0 {
		t.Errorf("r1 volume = %v, want -6.0 from second master", r1.Volume)
	}
	if r1.AmpEG.Attack != 0.01 {
		t.Errorf("r1 attack = %v, want 0.01 from global", r1.AmpEG.Attack)
	}
	if r1.AmpEG.Decay != 0.5 {
		t.Errorf("r1 decay = %v, want 0.5 from second master", r1.AmpEG.Decay)
	}
	if r1.GroupLabel != "Brass" || r1.FilType != "hpf_2p" || r1.Cutoff != 1000 {
		t.Errorf("r1 group properties mismatch: label=%s, fil=%s, cut=%v", r1.GroupLabel, r1.FilType, r1.Cutoff)
	}
}

func TestSFZ2CustomCurves(t *testing.T) {
	sfzText := `
<curve>
curve_index=1
v000=0.0
v064=0.25
v127=1.0

<curve>
curve_index=2
v000=1.0
v127=0.0

<region>
sample=sample.wav
key=60
curve_index=1
`
	f, err := ParseSFZ([]byte(sfzText))
	if err != nil {
		t.Fatalf("ParseSFZ failed: %v", err)
	}

	if !f.HasCurve[1] || !f.HasCurve[2] {
		t.Fatalf("curves 1 and 2 not registered: has1=%v, has2=%v", f.HasCurve[1], f.HasCurve[2])
	}

	c1v0 := f.EvaluateCurve(1, 0.0)
	if math.Abs(float64(c1v0)-0.0) > 1e-5 {
		t.Errorf("curve 1 at 0 = %v, want 0.0", c1v0)
	}
	c1vHalf := f.EvaluateCurve(1, 64.0/127.0)
	if math.Abs(float64(c1vHalf)-0.25) > 1e-4 {
		t.Errorf("curve 1 at 64/127 = %v, want 0.25", c1vHalf)
	}
	c1v1 := f.EvaluateCurve(1, 1.0)
	if math.Abs(float64(c1v1)-1.0) > 1e-5 {
		t.Errorf("curve 1 at 1.0 = %v, want 1.0", c1v1)
	}

	c2v0 := f.EvaluateCurve(2, 0.0)
	if math.Abs(float64(c2v0)-1.0) > 1e-5 {
		t.Errorf("curve 2 at 0.0 = %v, want 1.0", c2v0)
	}
	c2v1 := f.EvaluateCurve(2, 1.0)
	if math.Abs(float64(c2v1)-0.0) > 1e-5 {
		t.Errorf("curve 2 at 1.0 = %v, want 0.0", c2v1)
	}

	cNone := f.EvaluateCurve(5, 0.7)
	if cNone != 0.7 {
		t.Errorf("unregistered curve must pass through identity: got %v, want 0.7", cNone)
	}
}

func TestSFZ2ModulationEG2AndLFO(t *testing.T) {
	sr := 48000.0
	samples := make([]float32, 48000)
	for i := range samples {
		samples[i] = float32(math.Sin(2.0 * math.Pi * 440.0 * float64(i) / sr))
	}
	sd := &SampleData{
		Samples:    samples,
		SampleRate: int(sr),
		Channels:   1,
	}

	rg := newRegion()
	rg.Sample = sd
	rg.SamplePath = "sine440.wav"
	rg.LoKey, rg.HiKey, rg.PitchKeyCenter = 69, 69, 69
	rg.HasPitchEG = true
	rg.PitchEG = EGParams{
		Attack:  0.02,
		Decay:   0.1,
		Sustain: 50,
		Release: 0.1,
		Depth:   600,
	}
	rg.HasFilEG = true
	rg.FilEG = EGParams{
		Attack:  0.01,
		Decay:   0.1,
		Sustain: 0,
		Release: 0.1,
		Depth:   1200,
	}
	rg.FilType = "lpf_2p"
	rg.Cutoff = 2000
	rg.Resonance = 0.5
	rg.LFO[0] = LFOParams{
		Freq:   4.0,
		Pitch:  50,
		Filter: 200,
		Pan:    25,
	}

	sfz := &SFZFile{
		Regions: []Region{rg},
	}

	s := New(sr)
	s.Load(sfz)

	s.NoteOn(69, 0.9)

	buf := dsp.NewStereoBuffer(1024)
	buf.SetLen(1024)
	dt := float64(buf.Len()) / sr

	s.Process(buf, dt)

	var hasSignal bool
	for i := 0; i < buf.Len(); i++ {
		if math.Abs(float64(buf.Left[i])) > 1e-4 {
			hasSignal = true
			break
		}
	}
	if !hasSignal {
		t.Fatal("no signal produced with EG2 and LFO modulation")
	}

	allocs := testing.AllocsPerRun(100, func() {
		s.Process(buf, dt)
	})
	if allocs != 0 {
		t.Fatalf("SFZ2 modulation Process allocs = %v, want 0", allocs)
	}

	s.NoteOff(69)
}

func TestSFZ2FilterTypesSupported(t *testing.T) {
	types := []string{"lpf_1p", "lpf_2p", "hpf_2p", "bpf_2p", "brf_2p"}
	sr := 48000.0
	samples := make([]float32, 2400)
	for i := range samples {
		samples[i] = float32(math.Sin(2.0 * math.Pi * 440.0 * float64(i) / sr))
	}
	sd := &SampleData{
		Samples:    samples,
		SampleRate: int(sr),
		Channels:   1,
	}

	for _, ft := range types {
		rg := newRegion()
		rg.Sample = sd
		rg.SamplePath = "sine.wav"
		rg.LoKey, rg.HiKey, rg.PitchKeyCenter = 60, 60, 60
		rg.FilType = ft
		rg.Cutoff = 1000
		rg.Resonance = 0.3

		sfz := &SFZFile{
			Regions: []Region{rg},
		}

		s := New(sr)
		s.Load(sfz)
		s.NoteOn(60, 0.8)

		buf := dsp.NewStereoBuffer(256)
		buf.SetLen(256)
		s.Process(buf, float64(buf.Len())/sr)

		s.NoteOff(60)
	}
}

func TestSFZEncodingBOMAndUTF16(t *testing.T) {
	text := "<region> sample=test.wav key=60"

	utf8BOM := append([]byte{0xEF, 0xBB, 0xBF}, []byte(text)...)
	f1, err := ParseSFZ(utf8BOM)
	if err != nil || len(f1.Regions) != 1 {
		t.Fatalf("failed parsing UTF-8 BOM SFZ: %v, regions=%d", err, len(f1.Regions))
	}

	utf16LE := []byte{0xFF, 0xFE}
	for _, r := range text {
		utf16LE = append(utf16LE, byte(r), 0)
	}
	f2, err := ParseSFZ(utf16LE)
	if err != nil || len(f2.Regions) != 1 {
		t.Fatalf("failed parsing UTF-16LE SFZ: %v, regions=%d", err, len(f2.Regions))
	}

	utf16BE := []byte{0xFE, 0xFF}
	for _, r := range text {
		utf16BE = append(utf16BE, 0, byte(r))
	}
	f3, err := ParseSFZ(utf16BE)
	if err != nil || len(f3.Regions) != 1 {
		t.Fatalf("failed parsing UTF-16BE SFZ: %v, regions=%d", err, len(f3.Regions))
	}
}

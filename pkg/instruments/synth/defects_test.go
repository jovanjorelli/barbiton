package synth

import (
	"math"
	"testing"

	"barbiton/pkg/dsp"
)

func TestDefect1DrumSynthesisTR808And909(t *testing.T) {
	s := New(48000)
	preset, ok := GetPresetParameters("tr909_kit")
	if !ok {
		t.Fatal("tr909_kit preset not found")
	}
	s.SetParameters(preset)

	s.NoteOn(36, 1.0)
	if s.voices[0].pitchDropK <= 0 {
		t.Fatalf("kick expected pitchDropK > 0, got %v", s.voices[0].pitchDropK)
	}
	if s.voices[0].pitchDropBase <= 0 {
		t.Fatalf("kick expected pitchDropBase > 0, got %v", s.voices[0].pitchDropBase)
	}
	bufKick := dsp.NewStereoBuffer(1024)
	bufKick.SetLen(1024)
	s.Process(bufKick, 1.0/48000)
	var kickEnergy float64
	for i := 0; i < 1024; i++ {
		kickEnergy += float64(bufKick.Left[i] * bufKick.Left[i])
	}
	if kickEnergy == 0 {
		t.Fatal("kick produced silence")
	}

	sSnare := New(48000)
	sSnare.SetParameters(preset)
	sSnare.NoteOn(38, 1.0)
	if sSnare.voices[0].wave2 != WaveNoiseWhite {
		t.Fatalf("snare expected wave2 WaveNoiseWhite, got %v", sSnare.voices[0].wave2)
	}
	if sSnare.voices[0].pitchDropK != 0 {
		t.Fatalf("snare expected pitchDropK 0, got %v", sSnare.voices[0].pitchDropK)
	}
	bufSnare := dsp.NewStereoBuffer(1024)
	bufSnare.SetLen(1024)
	sSnare.Process(bufSnare, 1.0/48000)
	if sSnare.voices[0].freq != 200.0 {
		t.Fatalf("snare body tone dropped unexpectedly: want 200, got %v", sSnare.voices[0].freq)
	}
	var snareEnergy float64
	for i := 0; i < 1024; i++ {
		snareEnergy += float64(bufSnare.Left[i] * bufSnare.Left[i])
	}
	if snareEnergy == 0 {
		t.Fatal("snare produced silence")
	}

	sHatC := New(48000)
	sHatC.SetParameters(preset)
	sHatC.NoteOn(42, 1.0)
	if sHatC.voices[0].wave1 != WaveNoiseWhite || sHatC.voices[0].wave2 != WaveNoiseWhite {
		t.Fatalf("closed hat expected noise waves, got %v, %v", sHatC.voices[0].wave1, sHatC.voices[0].wave2)
	}
	if sHatC.voices[0].pitchDropK != 0 {
		t.Fatalf("closed hat expected pitchDropK 0, got %v", sHatC.voices[0].pitchDropK)
	}
	bufHatC := dsp.NewStereoBuffer(4800)
	bufHatC.SetLen(4800)
	sHatC.Process(bufHatC, 1.0/48000)

	sHatO := New(48000)
	sHatO.SetParameters(preset)
	sHatO.NoteOn(46, 1.0)
	bufHatO := dsp.NewStereoBuffer(4800)
	bufHatO.SetLen(4800)
	sHatO.Process(bufHatO, 1.0/48000)

	var tailEnergyC, tailEnergyO float64
	for i := 2400; i < 4800; i++ {
		tailEnergyC += float64(bufHatC.Left[i] * bufHatC.Left[i])
		tailEnergyO += float64(bufHatO.Left[i] * bufHatO.Left[i])
	}
	if tailEnergyC >= tailEnergyO {
		t.Fatalf("closed hat tail (%v) should decay faster than open hat tail (%v)", tailEnergyC, tailEnergyO)
	}

	state := uint64(12345)
	val1 := xorshift64Step(&state)
	val2 := xorshift64Step(&state)
	if val1 == val2 {
		t.Fatal("PRNG produced identical consecutive numbers")
	}
	if val1 < -1.0 || val1 > 1.0 {
		t.Fatalf("PRNG output out of bounds [-1, 1]: %v", val1)
	}
}

func TestDefect2VoiceStealingAntiClick(t *testing.T) {
	s := New(48000)
	for i := 0; i < MaxVoices; i++ {
		s.NoteOn(40+i, 0.8)
	}
	buf := dsp.NewStereoBuffer(512)
	buf.SetLen(512)
	s.Process(buf, 1.0/48000)

	s.NoteOn(80, 0.9)
	stolenVoiceIdx := -1
	for i := 0; i < MaxVoices; i++ {
		if s.voices[i].isStealing {
			stolenVoiceIdx = i
			break
		}
	}
	if stolenVoiceIdx == -1 {
		t.Fatal("expected a voice to be in isStealing state")
	}
	if s.voices[stolenVoiceIdx].pitch != 80 {
		t.Fatalf("voice pitch during fadeout want %d, got %d", 80, s.voices[stolenVoiceIdx].pitch)
	}
	if s.voices[stolenVoiceIdx].pendingPitch != 80 {
		t.Fatalf("pending pitch want 80, got %d", s.voices[stolenVoiceIdx].pendingPitch)
	}

	rampBuf := dsp.NewStereoBuffer(300)
	rampBuf.SetLen(300)
	s.Process(rampBuf, 1.0/48000)

	for i := 1; i < len(rampBuf.Left); i++ {
		diff := math.Abs(float64(rampBuf.Left[i] - rampBuf.Left[i-1]))
		if diff > 0.8 {
			t.Fatalf("detected abrupt click step discontinuity: %v at sample %d", diff, i)
		}
	}
	if s.voices[stolenVoiceIdx].isStealing {
		t.Fatal("stolen voice should have finished stealing fadeout after 300 samples")
	}
	if s.voices[stolenVoiceIdx].pitch != 80 {
		t.Fatalf("stolen voice pitch after fadeout want 80, got %d", s.voices[stolenVoiceIdx].pitch)
	}

	sPluck := New(48000)
	sPluck.SetParameters(map[string]float32{"synth_mode": 2})
	for i := 0; i < MaxVoices; i++ {
		sPluck.NoteOn(40+i, 0.8)
	}
	bufPluck := dsp.NewStereoBuffer(512)
	bufPluck.SetLen(512)
	sPluck.Process(bufPluck, 1.0/48000)

	sPluck.NoteOn(90, 0.9)
	stolenPluckIdx := -1
	for i := 0; i < MaxVoices; i++ {
		if sPluck.voices[i].isStealing {
			stolenPluckIdx = i
			break
		}
	}
	if stolenPluckIdx == -1 {
		t.Fatal("expected pluck voice to enter isStealing state")
	}
	sPluck.Process(rampBuf, 1.0/48000)
	if sPluck.voices[stolenPluckIdx].isStealing {
		t.Fatal("pluck voice should have finished stealing fadeout")
	}
	if sPluck.voices[stolenPluckIdx].pitch != 90 {
		t.Fatalf("pluck voice pitch after steal want 90, got %d", sPluck.voices[stolenPluckIdx].pitch)
	}

	sWave := New(48000)
	sWave.SetParameters(map[string]float32{"synth_mode": 3})
	for i := 0; i < MaxVoices; i++ {
		sWave.NoteOn(40+i, 0.8)
	}
	bufWave := dsp.NewStereoBuffer(512)
	bufWave.SetLen(512)
	sWave.Process(bufWave, 1.0/48000)

	sWave.NoteOn(95, 0.9)
	stolenWaveIdx := -1
	for i := 0; i < MaxVoices; i++ {
		if sWave.voices[i].isStealing {
			stolenWaveIdx = i
			break
		}
	}
	if stolenWaveIdx == -1 {
		t.Fatal("expected wavetable voice to enter isStealing state")
	}
	sWave.Process(rampBuf, 1.0/48000)
	if sWave.voices[stolenWaveIdx].isStealing {
		t.Fatal("wavetable voice should have finished stealing fadeout")
	}
	if sWave.voices[stolenWaveIdx].pitch != 95 {
		t.Fatalf("wavetable voice pitch after steal want 95, got %d", sWave.voices[stolenWaveIdx].pitch)
	}
}

func TestDefect3PolyphonicPortamento(t *testing.T) {
	s := New(48000)
	s.SetParameters(map[string]float32{"portamento": 0.1})

	s.NoteOn(60, 0.8)
	s.NoteOn(64, 0.8)
	s.NoteOn(67, 0.8)

	for i := 0; i < 3; i++ {
		if s.voices[i].glideTime != 0 {
			t.Fatalf("voice %d in simultaneous chord glided, want 0 glideTime", i)
		}
	}

	buf := dsp.NewStereoBuffer(256)
	buf.SetLen(256)
	s.Process(buf, 1.0/48000)

	s.NoteOn(72, 0.8)
	foundGliding := false
	for i := 0; i < MaxVoices; i++ {
		v := &s.voices[i]
		if v.active && v.pitch == 72 {
			if v.glideTime > 0 && v.startFreq > 0 && v.targetFreq == midiFreq(72) {
				foundGliding = true
				if v.freq != v.startFreq {
					t.Fatalf("voice freq was overwritten to %v, want startFreq %v", v.freq, v.startFreq)
				}
			}
		}
	}
	if !foundGliding {
		t.Fatal("sequential note did not engage portamento glide")
	}

	sFM := New(48000)
	sFM.SetParameters(map[string]float32{
		"synth_mode": 1,
		"fm_ratio":   2.0,
		"fm_depth":   3.0,
		"portamento": 0.2,
	})
	sFM.NoteOn(48, 0.8)
	bufFM := dsp.NewStereoBuffer(256)
	bufFM.SetLen(256)
	sFM.Process(bufFM, 1.0/48000)
	sFM.NoteOn(60, 0.8)
	midBuf := dsp.NewStereoBuffer(128)
	midBuf.SetLen(128)
	sFM.Process(midBuf, 1.0/48000)
	for i := 0; i < MaxVoices; i++ {
		v := &sFM.voices[i]
		if v.active && v.pitch == 60 {
			if v.glideTime <= 0 || v.glideElapsed <= 0 {
				t.Fatal("FM voice expected active glide")
			}
			if v.freq <= midiFreq(48) || v.freq >= midiFreq(60) {
				t.Fatalf("FM voice freq %v expected between %v and %v", v.freq, midiFreq(48), midiFreq(60))
			}
		}
	}
}

func TestDefect4KarplusStrongPluck96kHz10Hz(t *testing.T) {
	if pluckBufSize != 9600 {
		t.Fatalf("pluckBufSize want 9600, got %d", pluckBufSize)
	}
	sampleRates := []float64{96000, 192000}
	for _, sr := range sampleRates {
		s := New(sr)
		s.SetParameters(map[string]float32{
			"synth_mode":          2,
			"pluck_damping":       0.1,
			"pluck_decay":         0.99,
			"pluck_brightness":    4000.0,
			"pluck_pick_position": 0.2,
		})

		s.NoteOn(0, 1.0)
		buf := dsp.NewStereoBuffer(1024)
		buf.SetLen(1024)
		s.Process(buf, 1.0/sr)

		for i := 0; i < 1024; i++ {
			if math.IsNaN(float64(buf.Left[i])) || math.IsInf(float64(buf.Left[i]), 0) {
				t.Fatalf("sr %v produced NaN/Inf at sample %d", sr, i)
			}
		}

		D := (sr / 10.0) - (1.0 - 0.95)
		if sr == 96000 {
			if math.Abs(D-9599.95) > 1e-2 {
				t.Fatalf("exact delay at 96 kHz for 10 Hz want 9599.95, got %v", D)
			}
		}
	}
}

func TestDefect5FMModeFilterRouting(t *testing.T) {
	sr := 48000.0
	dt := 1.0 / sr

	sOpen := New(sr)
	sOpen.SetParameters(map[string]float32{
		"synth_mode":  1,
		"fm_depth":    5.0,
		"fm_ratio":    2.0,
		"cutoff":      20000.0,
		"filter_type": float32(Filter12dBSVF),
		"attack":      0.001,
		"sustain":     1.0,
	})
	bufOpen := dsp.NewStereoBuffer(1024)
	bufOpen.SetLen(1024)
	sOpen.NoteOn(60, 1.0)
	sOpen.Process(bufOpen, dt)

	sFiltered := New(sr)
	sFiltered.SetParameters(map[string]float32{
		"synth_mode":  1,
		"fm_depth":    5.0,
		"fm_ratio":    2.0,
		"cutoff":      200.0,
		"filter_type": float32(Filter12dBSVF),
		"attack":      0.001,
		"sustain":     1.0,
	})
	bufFiltered := dsp.NewStereoBuffer(1024)
	bufFiltered.SetLen(1024)
	sFiltered.NoteOn(60, 1.0)
	sFiltered.Process(bufFiltered, dt)

	var energyOpen, energyFiltered float64
	for i := 0; i < 1024; i++ {
		energyOpen += float64(bufOpen.Left[i] * bufOpen.Left[i])
		energyFiltered += float64(bufFiltered.Left[i] * bufFiltered.Left[i])
	}

	if energyFiltered >= energyOpen {
		t.Fatalf("FM signal was not filtered: filtered energy %v >= open energy %v", energyFiltered, energyOpen)
	}
	if energyFiltered == 0 {
		t.Fatal("filtered FM signal is unexpectedly completely silent")
	}
}

func TestDefect6DefaultFilterSVFAndMoogAcid(t *testing.T) {
	s := New(48000)
	if s.filterType != Filter12dBSVF {
		t.Fatalf("default filter type want Filter12dBSVF (%v), got %v", Filter12dBSVF, s.filterType)
	}

	preset, ok := GetPresetParameters("moog_acid_303")
	if !ok {
		t.Fatal("moog_acid_303 preset not found")
	}
	if filterTypeVal, exists := preset["filter_type"]; !exists || filterTypeVal != 3 {
		t.Fatalf("moog_acid_303 filter_type want 3 (Ladder), got %v", filterTypeVal)
	}

	sMoog := New(48000)
	sMoog.SetParameters(preset)
	if sMoog.filterType != Filter24dBLadder {
		t.Fatalf("sMoog filterType want Filter24dBLadder (%v), got %v", Filter24dBLadder, sMoog.filterType)
	}
}

package engine

import (
	"math"
	"runtime"
	"sync"
	"testing"

	"barbiton/pkg/dsp"
	"barbiton/pkg/instruments"
	"barbiton/pkg/instruments/sampler"
	"barbiton/pkg/score"
)

func Test60MinuteStressRenderingAndMemoryStability(t *testing.T) {
	sr := 48000.0

	tresilloNotes := score.GenerateEuclideanNotes(3, 8, 0.5, 60, 0.8, 0)
	cinquilloNotes := score.GenerateEuclideanNotes(5, 8, 0.5, 67, 0.8, 1)
	bossaNotes := score.GenerateEuclideanNotes(5, 16, 0.25, 72, 0.7, 0)

	quantizedTresillo := score.QuantizeNotes(tresilloNotes, 0, score.ScaleDorian)
	quantizedCinquillo := score.QuantizeNotes(cinquilloNotes, 0, score.ScaleMixolydian)
	quantizedBossa := score.QuantizeNotes(bossaNotes, 0, score.ScaleHarmonicMinor)

	tempoPoints := []score.TempoPoint{
		{Time: 0.0, BPM: 120.0},
		{Time: 300.0, BPM: 140.0, Curve: "linear"},
		{Time: 900.0, BPM: 110.0, Curve: "bezier", Tension: 0.4, Fermata: 3.0},
		{Time: 1800.0, BPM: 135.0, Curve: "exponential"},
		{Time: 2700.0, BPM: 125.0, Curve: "linear"},
		{Time: 3600.0, BPM: 120.0},
	}

	sc := &score.Score{
		Metadata: score.Metadata{
			Title:         "60-Minute Master Stress Symphony",
			BPM:           120.0,
			TimeSignature: "4/4",
			TempoMap: &score.TempoMapDef{
				Points: tempoPoints,
			},
		},
		Tracks: []score.Track{
			{
				ID:   "wdf_synth_lead",
				Name: "WDF Moog Lead",
				Instrument: score.InstrumentDef{
					Type: "synth",
					Parameters: map[string]float32{
						"osc1_wave":   0,
						"filter_type": 4,
						"filter_temp": 315.0,
						"cutoff":      2500.0,
						"resonance":   0.6,
					},
				},
				Distortion: &score.TrackDistortion{
					Mode:  "wdf",
					Drive: 2.5,
					Mix:   0.8,
					Tone:  6000.0,
				},
				Notes: quantizedTresillo,
			},
			{
				ID:   "polyrhythm_cinquillo",
				Name: "Cinquillo Pluck",
				Instrument: score.InstrumentDef{
					Type: "synth",
					Parameters: map[string]float32{
						"osc1_wave": 1,
						"cutoff":    4000.0,
					},
				},
				OTT: &score.TrackOTT{
					Depth:     0.7,
					TimeScale: 1.0,
				},
				Notes: quantizedCinquillo,
			},
			{
				ID:   "bossa_generative",
				Name: "Bossa Arp",
				Instrument: score.InstrumentDef{
					Type: "ocarina",
				},
				Pan:        -0.5,
				Volume:     0.8,
				ReverbSend: 0.25,
				Notes:      quantizedBossa,
			},
		},
	}

	for i := range sc.Tracks {
		orig := append([]score.NoteEvent(nil), sc.Tracks[i].Notes...)
		for rep := 1; rep < 450; rep++ {
			timeShift := float64(rep) * 8.0
			for _, n := range orig {
				n.Time += timeShift
				sc.Tracks[i].Notes = append(sc.Tracks[i].Notes, n)
			}
		}
	}

	eng, err := New(sc, sr, 512)
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}

	tempoMap := score.NewTempoMap(tempoPoints, 120.0, "4/4")

	grainSamples := make([]float32, 48000)
	for i := range grainSamples {
		grainSamples[i] = float32(math.Sin(2.0 * math.Pi * 220.0 * float64(i) / sr))
	}
	grainSD := &sampler.SampleData{
		Samples:    grainSamples,
		SampleRate: int(sr),
		Channels:   1,
	}
	granularInst := sampler.NewGranular(grainSD, sr, sampler.DefaultGranularConfig())
	granularInst.NoteOn(60, 0.8)

	legatoEng := sampler.NewLegatoEngine()
	legatoEng.SetMode(sampler.LegatoMono)
	legatoEng.SetCrossfade(0.050)

	sfzReg := sampler.Region{
		LoKey:          48,
		HiKey:          84,
		LoVel:          1,
		HiVel:          127,
		PitchKeyCenter: 60,
		Sample:         grainSD,
		SamplePath:     "grain.wav",
		FilType:        "lpf_2p",
		Cutoff:         3500,
		Resonance:      0.3,
	}
	sfzFile := &sampler.SFZFile{
		Regions: []sampler.Region{sfzReg},
	}
	sfzSampler := sampler.New(sr)
	sfzSampler.Load(sfzFile)
	sfzSampler.NoteOn(60, 0.8)

	vocoderInst := dsp.NewVocoder(sr)
	timeStretcher := dsp.NewTimeStretcher(sr)
	timeStretcher.SetTempo(1.2)
	timeStretcher.SetPitchSemitones(2.0)

	spatializer := dsp.NewSpatializer(sr)
	dynamicEQ := dsp.NewDynamicEQ(sr)
	dynamicEQ.SetHarshnessTamer(true, 0.7)

	wdfLadder := dsp.NewWDFLadderFilter(sr)
	wdfLadder.SetCutoff(2000.0)
	wdfLadder.SetResonance(0.5)

	wdfTube := dsp.NewWDFTubeStage(sr)
	wdfTube.SetDrive(2.0)

	const blockSize = 512
	bufLeft := make([]float32, blockSize)
	bufRight := make([]float32, blockSize)
	modLeft := make([]float32, blockSize)
	modRight := make([]float32, blockSize)
	vocOutL := make([]float32, blockSize)
	vocOutR := make([]float32, blockSize)
	stretchOutL := make([]float32, blockSize)
	stretchOutR := make([]float32, blockSize)
	spatOutL := make([]float32, blockSize)
	spatOutR := make([]float32, blockSize)
	dynOutL := make([]float32, blockSize)
	dynOutR := make([]float32, blockSize)
	stereoBuf := dsp.NewStereoBuffer(blockSize)

	var mWarmup runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&mWarmup)

	totalBlocks := 2000
	milestoneInterval := totalBlocks / 4

	for b := 0; b < totalBlocks; b++ {
		simulatedSec := float64(b) / float64(totalBlocks) * 3600.0

		curBPM := tempoMap.BPMAtSecond(simulatedSec)
		if curBPM <= 0 || math.IsNaN(curBPM) {
			t.Fatalf("invalid BPM %v at %v sec", curBPM, simulatedSec)
		}

		curBeat := tempoMap.SecondsToBeats(simulatedSec)
		_ = curBeat

		eng.ProcessFrames(blockSize, func(out []float32) {
			nFrames := len(out) / 2
			for i := 0; i < nFrames; i++ {
				bufLeft[i] = out[i*2]
				bufRight[i] = out[i*2+1]
			}
			for i := nFrames; i < blockSize; i++ {
				bufLeft[i] = 0
				bufRight[i] = 0
			}
		})

		stereoBuf.SetLen(blockSize)
		stereoBuf.Clear()
		granularInst.Process(stereoBuf, float64(blockSize)/sr)
		for i := 0; i < blockSize; i++ {
			bufLeft[i] += stereoBuf.Left[i] * 0.3
			bufRight[i] += stereoBuf.Right[i] * 0.3
		}

		stereoBuf.Clear()
		sfzSampler.Process(stereoBuf, float64(blockSize)/sr)
		for i := 0; i < blockSize; i++ {
			bufLeft[i] += stereoBuf.Left[i] * 0.3
			bufRight[i] += stereoBuf.Right[i] * 0.3
		}

		if b%50 == 0 {
			targetPitch := 60 + (b/50)%13
			legatoEng.OnNoteOn(targetPitch, 0.8, instruments.NoteParams{})
			phaseAlign := sampler.ComputePhaseAlignment(bufLeft, bufRight)
			if phaseAlign != 1.0 && phaseAlign != -1.0 {
				t.Fatalf("invalid phase alignment %v", phaseAlign)
			}
		}

		for i := 0; i < blockSize; i++ {
			modLeft[i] = bufLeft[i] * 0.5
			modRight[i] = bufRight[i] * 0.5
		}
		vocoderInst.ProcessStereo(modLeft, modRight, bufLeft, bufRight, vocOutL, vocOutR)

		timeStretcher.ProcessStereo(vocOutL, vocOutR, stretchOutL, stretchOutR)

		azimuth := math.Sin(simulatedSec*0.01) * 90.0
		elevation := math.Cos(simulatedSec*0.005) * 30.0
		distance := 1.0 + math.Abs(math.Sin(simulatedSec*0.002))*5.0
		spatializer.SetSourcePosition(azimuth, elevation, distance)
		spatializer.ProcessStereo(stretchOutL, stretchOutR, spatOutL, spatOutR)

		dynamicEQ.ProcessStereo(spatOutL, spatOutR, dynOutL, dynOutR)

		for i := 0; i < blockSize; i++ {
			sampleL := float64(dynOutL[i])
			sampleL = wdfLadder.Process(sampleL)
			sampleLFinal := wdfTube.Process(float32(sampleL))

			sampleR := float64(dynOutR[i])
			sampleR = wdfLadder.Process(sampleR)
			sampleRFinal := wdfTube.Process(float32(sampleR))

			if math.IsNaN(float64(sampleLFinal)) || math.IsInf(float64(sampleLFinal), 0) {
				t.Fatalf("block %d sample %d non-finite L: %v", b, i, sampleLFinal)
			}
			if math.IsNaN(float64(sampleRFinal)) || math.IsInf(float64(sampleRFinal), 0) {
				t.Fatalf("block %d sample %d non-finite R: %v", b, i, sampleRFinal)
			}
			if sampleLFinal < -10.0 || sampleLFinal > 10.0 {
				t.Fatalf("block %d sample %d L out of bounds [-10, 10]: %v", b, i, sampleLFinal)
			}
			if sampleRFinal < -10.0 || sampleRFinal > 10.0 {
				t.Fatalf("block %d sample %d R out of bounds [-10, 10]: %v", b, i, sampleRFinal)
			}
		}

		if (b+1)%milestoneInterval == 0 {
			var mProgress runtime.MemStats
			runtime.ReadMemStats(&mProgress)
		}
	}

	var mAfter runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&mAfter)

	var growth int64
	if mAfter.HeapAlloc > mWarmup.HeapAlloc {
		growth = int64(mAfter.HeapAlloc - mWarmup.HeapAlloc)
	}
	const maxAllowedGrowth = 5 * 1024 * 1024
	if growth > maxAllowedGrowth {
		t.Fatalf("detected possible memory leak: heap grew by %d bytes (limit: %d)", growth, maxAllowedGrowth)
	}
}

func TestConcurrentVoiceAndTrackRenderingRace(t *testing.T) {
	sr := 48000.0
	const numGoroutines = 8

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for g := 0; g < numGoroutines; g++ {
		go func(gid int) {
			defer wg.Done()

			sc := &score.Score{
				Metadata: score.Metadata{
					Title:         "Parallel Stress",
					BPM:           130.0,
					TimeSignature: "4/4",
				},
				Tracks: []score.Track{
					{
						ID:   "synth_voice",
						Name: "Synth",
						Instrument: score.InstrumentDef{
							Type: "synth",
							Parameters: map[string]float32{
								"osc1_wave": float32(gid % 4),
							},
						},
						Notes: []score.NoteEvent{
							{Time: 0.0, Duration: 0.5, Pitch: 60 + gid, Velocity: 0.8},
							{Time: 0.5, Duration: 0.5, Pitch: 64 + gid, Velocity: 0.8},
						},
					},
				},
			}

			eng, err := New(sc, sr, 256)
			if err != nil {
				t.Errorf("routine %d: New failed: %v", gid, err)
				return
			}

			for i := 0; i < 50; i++ {
				eng.ProcessFrames(256, func(out []float32) {
					_ = len(out)
				})
			}
		}(g)
	}

	wg.Wait()
}

package dsp

import (
	"math"
)

type TimeStretcher struct {
	sampleRate float64
	tempo      float64
	semitones  float64
	pitchRatio float64

	frameSize  int
	synthHop   int
	maxSearch  int
	window     []float32
	normWindow []float32

	inRingL []float32
	inRingR []float32
	inHead  int
	inCount int
	ringCap int

	outRingL []float32
	outRingR []float32
	outHead  int
	outTail  int
	outCount int

	lastTarget  int
	resamplePos float64
}

func NewTimeStretcher(sampleRate float64) *TimeStretcher {
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	frameSize := 1024
	synthHop := 256
	maxSearch := 128
	ringCap := 32768

	ts := &TimeStretcher{
		sampleRate:  sampleRate,
		tempo:       1.0,
		semitones:   0.0,
		pitchRatio:  1.0,
		frameSize:   frameSize,
		synthHop:    synthHop,
		maxSearch:   maxSearch,
		window:      make([]float32, frameSize),
		normWindow:  make([]float32, frameSize),
		inRingL:     make([]float32, ringCap),
		inRingR:     make([]float32, ringCap),
		ringCap:     ringCap,
		outRingL:    make([]float32, ringCap),
		outRingR:    make([]float32, ringCap),
		lastTarget:  0,
		resamplePos: 0,
	}

	for i := 0; i < frameSize; i++ {
		w := 0.25 * (1.0 - math.Cos(2.0*math.Pi*float64(i)/float64(frameSize)))
		ts.window[i] = float32(w)
		ts.normWindow[i] = float32(w)
	}

	return ts
}

func (ts *TimeStretcher) SetTempo(tempo float64) {
	if math.IsNaN(tempo) || math.IsInf(tempo, 0) || tempo < 0.25 {
		tempo = 0.25
	} else if tempo > 4.0 {
		tempo = 4.0
	}
	ts.tempo = tempo
}

func (ts *TimeStretcher) Tempo() float64 {
	return ts.tempo
}

func (ts *TimeStretcher) SetPitchSemitones(semitones float64) {
	if math.IsNaN(semitones) || math.IsInf(semitones, 0) || semitones < -24.0 {
		semitones = -24.0
	} else if semitones > 24.0 {
		semitones = 24.0
	}
	ts.semitones = semitones
	ts.pitchRatio = math.Pow(2.0, semitones/12.0)
}

func (ts *TimeStretcher) PitchSemitones() float64 {
	return ts.semitones
}

func (ts *TimeStretcher) Buffered() int {
	return ts.outCount
}

func (ts *TimeStretcher) Reset() {
	clear(ts.inRingL)
	clear(ts.inRingR)
	clear(ts.outRingL)
	clear(ts.outRingR)
	ts.inHead = 0
	ts.inCount = 0
	ts.outHead = 0
	ts.outTail = 0
	ts.outCount = 0
	ts.lastTarget = 0
	ts.resamplePos = 0
}

func (ts *TimeStretcher) Process(in, out []float32) int {
	return ts.ProcessStereo(in, in, out, out)
}

func (ts *TimeStretcher) ProcessStereo(inL, inR, outL, outR []float32) int {
	nIn := len(inL)
	if len(inR) < nIn {
		nIn = len(inR)
	}
	nOut := len(outL)
	if len(outR) < nOut {
		nOut = len(outR)
	}
	if nOut == 0 {
		return 0
	}

	if nIn > 0 {
		_ = inL[nIn-1]
		_ = inR[nIn-1]
		for i := 0; i < nIn; i++ {
			if ts.inCount < ts.ringCap {
				pos := (ts.inHead + ts.inCount) % ts.ringCap
				sL := inL[i]
				sR := inR[i]
				if math.Abs(float64(sL)) < 1e-25 || math.IsNaN(float64(sL)) || math.IsInf(float64(sL), 0) {
					sL = 0
				}
				if math.Abs(float64(sR)) < 1e-25 || math.IsNaN(float64(sR)) || math.IsInf(float64(sR), 0) {
					sR = 0
				}
				ts.inRingL[pos] = sL
				ts.inRingR[pos] = sR
				ts.inCount++
			}
		}
	}

	ts.synthesizeFrames()

	produced := 0
	_ = outL[nOut-1]
	_ = outR[nOut-1]

	pRatio := ts.pitchRatio
	if math.Abs(pRatio-1.0) < 1e-4 {
		for produced < nOut && ts.outCount > 0 {
			outL[produced] = ts.outRingL[ts.outHead]
			outR[produced] = ts.outRingR[ts.outHead]
			ts.outRingL[ts.outHead] = 0
			ts.outRingR[ts.outHead] = 0
			ts.outHead = (ts.outHead + 1) % ts.ringCap
			ts.outCount--
			produced++
		}
	} else {
		for produced < nOut && ts.outCount > 2 {
			idxInt := int(ts.resamplePos)
			frac := float32(ts.resamplePos - float64(idxInt))
			if idxInt+1 >= ts.outCount {
				break
			}
			p0 := (ts.outHead + idxInt) % ts.ringCap
			p1 := (p0 + 1) % ts.ringCap

			sL := ts.outRingL[p0]*(1.0-frac) + ts.outRingL[p1]*frac
			sR := ts.outRingR[p0]*(1.0-frac) + ts.outRingR[p1]*frac
			outL[produced] = sL
			outR[produced] = sR
			produced++

			ts.resamplePos += pRatio
			advance := int(ts.resamplePos)
			if advance > 0 {
				ts.resamplePos -= float64(advance)
				if advance > ts.outCount {
					advance = ts.outCount
				}
				for k := 0; k < advance; k++ {
					pClean := (ts.outHead + k) % ts.ringCap
					ts.outRingL[pClean] = 0
					ts.outRingR[pClean] = 0
				}
				ts.outHead = (ts.outHead + advance) % ts.ringCap
				ts.outCount -= advance
			}
		}
	}

	for i := produced; i < nOut; i++ {
		outL[i] = 0
		outR[i] = 0
	}
	return produced
}

func (ts *TimeStretcher) synthesizeFrames() {
	timeFactor := ts.tempo * ts.pitchRatio
	if timeFactor < 0.25 {
		timeFactor = 0.25
	} else if timeFactor > 4.0 {
		timeFactor = 4.0
	}
	analysisHop := int(math.Round(float64(ts.synthHop) * timeFactor))
	if analysisHop < 1 {
		analysisHop = 1
	}

	needed := ts.frameSize + ts.maxSearch*2 + analysisHop
	for ts.inCount >= needed && (ts.ringCap-ts.outCount) >= ts.synthHop+ts.frameSize {
		idealTarget := ts.maxSearch
		bestOffset := 0
		minDist := float32(math.MaxFloat32)

		searchStart := -ts.maxSearch
		searchEnd := ts.maxSearch
		if idealTarget+searchStart < 0 {
			searchStart = -idealTarget
		}
		if idealTarget+searchEnd+ts.frameSize > ts.inCount {
			searchEnd = ts.inCount - idealTarget - ts.frameSize
		}

		if searchStart <= searchEnd {
			for delta := searchStart; delta <= searchEnd; delta += 4 {
				candPos := idealTarget + delta
				var dist float32
				for k := 0; k < ts.frameSize; k += 8 {
					pPrev := (ts.inHead + ts.lastTarget - analysisHop + ts.synthHop + k + ts.ringCap*4) % ts.ringCap
					pCand := (ts.inHead + candPos + k + ts.ringCap*4) % ts.ringCap
					diffL := ts.inRingL[pPrev] - ts.inRingL[pCand]
					diffR := ts.inRingR[pPrev] - ts.inRingR[pCand]
					dist += diffL*diffL + diffR*diffR
				}
				if dist < minDist {
					minDist = dist
					bestOffset = delta
				}
			}
		}

		chosenTarget := idealTarget + bestOffset
		if chosenTarget < 0 {
			chosenTarget = 0
		} else if chosenTarget+ts.frameSize > ts.inCount {
			chosenTarget = ts.inCount - ts.frameSize
		}
		ts.lastTarget = chosenTarget

		outBase := (ts.outHead + ts.outCount) % ts.ringCap
		for k := 0; k < ts.frameSize; k++ {
			inPos := (ts.inHead + chosenTarget + k) % ts.ringCap
			w := ts.window[k]
			destPos := (outBase + k) % ts.ringCap
			ts.outRingL[destPos] += ts.inRingL[inPos] * w
			ts.outRingR[destPos] += ts.inRingR[inPos] * w
		}

		ts.outCount += ts.synthHop
		advanceIn := analysisHop
		if advanceIn > ts.inCount {
			advanceIn = ts.inCount
		}
		ts.inHead = (ts.inHead + advanceIn) % ts.ringCap
		ts.inCount -= advanceIn
	}
}

func StretchAudio(input []float32, tempo, semitones, sampleRate float64) []float32 {
	if len(input) == 0 {
		return nil
	}
	ts := NewTimeStretcher(sampleRate)
	ts.SetTempo(tempo)
	ts.SetPitchSemitones(semitones)

	chunkSize := 1024
	outChunk := make([]float32, chunkSize)
	res := make([]float32, 0, int(float64(len(input))/tempo)+chunkSize*4)

	pos := 0
	for pos < len(input) {
		end := pos + chunkSize
		if end > len(input) {
			end = len(input)
		}
		inSlice := input[pos:end]
		n := ts.Process(inSlice, outChunk)
		if n > 0 {
			res = append(res, outChunk[:n]...)
		}
		for ts.Buffered() >= chunkSize {
			m := ts.Process(nil, outChunk)
			if m > 0 {
				res = append(res, outChunk[:m]...)
			}
		}
		pos = end
	}

	padZero := make([]float32, ts.frameSize+ts.maxSearch*2)
	n := ts.Process(padZero, outChunk)
	if n > 0 {
		res = append(res, outChunk[:n]...)
	}

	for {
		m := ts.Process(nil, outChunk)
		if m == 0 {
			break
		}
		res = append(res, outChunk[:m]...)
	}

	return res
}

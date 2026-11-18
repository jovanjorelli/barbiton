package score

import (
	"math"
	"strings"
)

type ScaleMode int

const (
	ScaleMajor ScaleMode = iota
	ScaleMinor
	ScaleDorian
	ScalePhrygian
	ScaleLydian
	ScaleMixolydian
	ScaleLocrian
	ScaleHarmonicMinor
	ScaleMelodicMinor
	ScalePentatonic
	ScaleBlues
	ScaleHirajoshi
	ScaleInsen
	ScaleHungarianGypsy
	ScaleWholeTone
	ScaleChromatic
)

var scaleIntervals = [16][]int{
	{0, 2, 4, 5, 7, 9, 11},
	{0, 2, 3, 5, 7, 8, 10},
	{0, 2, 3, 5, 7, 9, 10},
	{0, 1, 3, 5, 7, 8, 10},
	{0, 2, 4, 6, 7, 9, 11},
	{0, 2, 4, 5, 7, 9, 10},
	{0, 1, 3, 5, 6, 8, 10},
	{0, 2, 3, 5, 7, 8, 11},
	{0, 2, 3, 5, 7, 9, 11},
	{0, 2, 4, 7, 9},
	{0, 3, 5, 6, 7, 10},
	{0, 2, 3, 7, 8},
	{0, 1, 5, 7, 10},
	{0, 2, 3, 6, 7, 8, 11},
	{0, 2, 4, 6, 8, 10},
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
}

func ParseScaleMode(name string) ScaleMode {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.ReplaceAll(s, "_", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, " ", "")

	switch s {
	case "major", "ionian":
		return ScaleMajor
	case "minor", "aeolian", "naturalminor":
		return ScaleMinor
	case "dorian":
		return ScaleDorian
	case "phrygian":
		return ScalePhrygian
	case "lydian":
		return ScaleLydian
	case "mixolydian":
		return ScaleMixolydian
	case "locrian":
		return ScaleLocrian
	case "harmonicminor":
		return ScaleHarmonicMinor
	case "melodicminor":
		return ScaleMelodicMinor
	case "pentatonic", "majorpentatonic":
		return ScalePentatonic
	case "blues":
		return ScaleBlues
	case "hirajoshi":
		return ScaleHirajoshi
	case "insen":
		return ScaleInsen
	case "hungariangypsy", "gypsyminor", "doubleharmonic":
		return ScaleHungarianGypsy
	case "wholetone":
		return ScaleWholeTone
	case "chromatic":
		return ScaleChromatic
	default:
		return ScaleMajor
	}
}

func (m ScaleMode) String() string {
	switch m {
	case ScaleMajor:
		return "Major"
	case ScaleMinor:
		return "Minor"
	case ScaleDorian:
		return "Dorian"
	case ScalePhrygian:
		return "Phrygian"
	case ScaleLydian:
		return "Lydian"
	case ScaleMixolydian:
		return "Mixolydian"
	case ScaleLocrian:
		return "Locrian"
	case ScaleHarmonicMinor:
		return "Harmonic Minor"
	case ScaleMelodicMinor:
		return "Melodic Minor"
	case ScalePentatonic:
		return "Pentatonic"
	case ScaleBlues:
		return "Blues"
	case ScaleHirajoshi:
		return "Hirajoshi"
	case ScaleInsen:
		return "Insen"
	case ScaleHungarianGypsy:
		return "Hungarian Gypsy"
	case ScaleWholeTone:
		return "Whole Tone"
	case ScaleChromatic:
		return "Chromatic"
	default:
		return "Major"
	}
}

func (m ScaleMode) Intervals() []int {
	idx := int(m)
	if idx < 0 || idx >= len(scaleIntervals) {
		idx = 0
	}
	res := make([]int, len(scaleIntervals[idx]))
	copy(res, scaleIntervals[idx])
	return res
}

func QuantizePitch(pitch int, root int, mode ScaleMode) int {
	idx := int(mode)
	if idx < 0 || idx >= len(scaleIntervals) {
		idx = 0
	}
	intervals := scaleIntervals[idx]

	rootNorm := (root%12 + 12) % 12
	rel := pitch - rootNorm
	octave := int(math.Floor(float64(rel) / 12.0))
	semitone := (rel%12 + 12) % 12

	bestSemi := intervals[0]
	minDist := 999

	for _, cand := range intervals {
		d := int(math.Abs(float64(cand - semitone)))
		if d < minDist {
			minDist = d
			bestSemi = cand
		}
	}

	res := octave*12 + bestSemi + rootNorm
	if res < 0 {
		res = 0
	} else if res > 127 {
		res = 127
	}
	return res
}

func QuantizePitchFloat(pitch float64, root int, mode ScaleMode) int {
	rounded := int(math.Round(pitch))
	return QuantizePitch(rounded, root, mode)
}

func ScaleDegree(degree int, octave int, root int, mode ScaleMode) int {
	idx := int(mode)
	if idx < 0 || idx >= len(scaleIntervals) {
		idx = 0
	}
	intervals := scaleIntervals[idx]
	numDegrees := len(intervals)

	octOffset := int(math.Floor(float64(degree) / float64(numDegrees)))
	degMod := (degree%numDegrees + numDegrees) % numDegrees

	semi := intervals[degMod]
	totalOct := octave + octOffset
	rootNorm := (root%12 + 12) % 12

	res := totalOct*12 + semi + rootNorm
	if res < 0 {
		res = 0
	} else if res > 127 {
		res = 127
	}
	return res
}

func QuantizeNotes(notes []NoteEvent, root int, mode ScaleMode) []NoteEvent {
	if len(notes) == 0 {
		return nil
	}
	res := make([]NoteEvent, len(notes))
	for i, n := range notes {
		n.Pitch = QuantizePitch(n.Pitch, root, mode)
		res[i] = n
	}
	return res
}

func Euclidean(k, n int, rotation int) []bool {
	if n <= 0 {
		return nil
	}
	res := make([]bool, n)
	if k <= 0 {
		return res
	}
	if k >= n {
		for i := range res {
			res[i] = true
		}
		return res
	}

	groupA := make([][]bool, k)
	for i := 0; i < k; i++ {
		groupA[i] = []bool{true}
	}
	groupB := make([][]bool, n-k)
	for i := 0; i < n-k; i++ {
		groupB[i] = []bool{false}
	}

	for len(groupB) > 1 {
		minLen := len(groupA)
		if len(groupB) < minLen {
			minLen = len(groupB)
		}
		for i := 0; i < minLen; i++ {
			groupA[i] = append(groupA[i], groupB[len(groupB)-1-i]...)
		}
		if len(groupA) > len(groupB) {
			rem := len(groupA) - minLen
			newB := make([][]bool, rem)
			for i := 0; i < rem; i++ {
				newB[i] = groupA[minLen+i]
			}
			groupA = groupA[:minLen]
			groupB = newB
		} else {
			groupB = groupB[:len(groupB)-minLen]
		}
	}

	flat := make([]bool, 0, n)
	for _, seq := range groupA {
		flat = append(flat, seq...)
	}
	for _, seq := range groupB {
		flat = append(flat, seq...)
	}

	rotNorm := (rotation%n + n) % n
	for i := 0; i < n; i++ {
		srcIdx := (i - rotNorm + n) % n
		res[i] = flat[srcIdx]
	}

	return res
}

func Tresillo() []bool {
	return Euclidean(3, 8, 0)
}

func Cinquillo() []bool {
	return Euclidean(5, 8, 0)
}

func BossaNova() []bool {
	return Euclidean(5, 16, 0)
}

func GenerateEuclideanNotes(k, n int, stepBeats float64, pitch int, velocity float32, rotation int) []NoteEvent {
	pattern := Euclidean(k, n, rotation)
	if len(pattern) == 0 {
		return nil
	}
	if stepBeats <= 0 {
		stepBeats = 0.25
	}
	dur := stepBeats * 0.8

	var notes []NoteEvent
	for i, hit := range pattern {
		if hit {
			notes = append(notes, NoteEvent{
				Time:     float64(i) * stepBeats,
				Duration: dur,
				Pitch:    pitch,
				Velocity: velocity,
			})
		}
	}
	return notes
}

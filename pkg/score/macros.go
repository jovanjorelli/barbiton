package score

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

type ChordMacro struct {
	At       string  `json:"at"`
	Dur      string  `json:"dur"`
	Chord    string  `json:"chord"`
	Voicing  string  `json:"voicing,omitempty"`
	Velocity float32 `json:"velocity,omitempty"`
}

func (c *ChordMacro) UnmarshalJSON(data []byte) error {
	var raw struct {
		At       interface{} `json:"at"`
		Dur      interface{} `json:"dur"`
		Chord    string      `json:"chord"`
		Voicing  string      `json:"voicing,omitempty"`
		Velocity interface{} `json:"velocity,omitempty"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	c.Chord = raw.Chord
	c.Voicing = raw.Voicing

	switch v := raw.At.(type) {
	case string:
		c.At = v
	case float64:
		c.At = fmt.Sprintf("%g", v)
	case int:
		c.At = fmt.Sprintf("%d", v)
	}

	switch v := raw.Dur.(type) {
	case string:
		c.Dur = v
	case float64:
		c.Dur = fmt.Sprintf("%g", v)
	case int:
		c.Dur = fmt.Sprintf("%d", v)
	}

	switch v := raw.Velocity.(type) {
	case float64:
		c.Velocity = float32(v)
	case int:
		c.Velocity = float32(v)
	}
	return nil
}

type PatternMacro struct {
	Pattern     string            `json:"pattern"`
	Mapping     map[string]string `json:"mapping,omitempty"`
	At          string            `json:"at,omitempty"`
	Dur         string            `json:"dur,omitempty"`
	Subdivision string            `json:"subdivision,omitempty"`
	Velocity    float32           `json:"velocity,omitempty"`
}

func (pm *PatternMacro) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "\"") {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		pm.Pattern = s
		return nil
	}
	var raw struct {
		Pattern     string                 `json:"pattern"`
		Mapping     map[string]interface{} `json:"mapping,omitempty"`
		At          interface{}            `json:"at,omitempty"`
		Dur         interface{}            `json:"dur,omitempty"`
		Subdivision interface{}            `json:"subdivision,omitempty"`
		Velocity    interface{}            `json:"velocity,omitempty"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	pm.Pattern = raw.Pattern
	if raw.Mapping != nil {
		pm.Mapping = make(map[string]string, len(raw.Mapping))
		for k, v := range raw.Mapping {
			switch val := v.(type) {
			case string:
				pm.Mapping[k] = val
			case float64:
				pm.Mapping[k] = fmt.Sprintf("%d", int(val))
			case int:
				pm.Mapping[k] = fmt.Sprintf("%d", val)
			}
		}
	}
	switch v := raw.At.(type) {
	case string:
		pm.At = v
	case float64:
		pm.At = fmt.Sprintf("%g", v)
	}
	switch v := raw.Dur.(type) {
	case string:
		pm.Dur = v
	case float64:
		pm.Dur = fmt.Sprintf("%g", v)
	}
	switch v := raw.Subdivision.(type) {
	case string:
		pm.Subdivision = v
	case float64:
		pm.Subdivision = fmt.Sprintf("%g", v)
	}
	switch v := raw.Velocity.(type) {
	case float64:
		pm.Velocity = float32(v)
	}
	return nil
}

type ArpeggioMacro struct {
	Pattern string  `json:"pattern"`
	Rate    string  `json:"rate,omitempty"`
	Octaves int     `json:"octaves,omitempty"`
	Gate    float64 `json:"gate,omitempty"`
}

var defaultDrumPitchMap = map[string]int{
	"kick":           36,
	"bd":             36,
	"bass_drum":      36,
	"rim":            37,
	"side_stick":     37,
	"snare":          38,
	"sd":             38,
	"clap":           39,
	"hand_clap":      39,
	"snare_electric": 40,
	"tom_floor":      41,
	"floor_tom":      41,
	"hihat_closed":   42,
	"closed_hihat":   42,
	"hat_closed":     42,
	"hihat":          42,
	"ch":             42,
	"hh":             42,
	"tom_low":        43,
	"pedal_hihat":    44,
	"tom_mid_low":    45,
	"hihat_open":     46,
	"open_hihat":     46,
	"hat_open":       46,
	"oh":             46,
	"tom_mid_high":   47,
	"tom_mid":        47,
	"tom_hi":         50,
	"tom_high":       50,
	"crash":          49,
	"crash_cymbal":   49,
	"ride":           51,
	"ride_cymbal":    51,
}

var chordIntervals = map[string][]int{
	"maj":    {0, 4, 7},
	"major":  {0, 4, 7},
	"m":      {0, 3, 7},
	"min":    {0, 3, 7},
	"minor":  {0, 3, 7},
	"dim":    {0, 3, 6},
	"aug":    {0, 4, 8},
	"sus2":   {0, 2, 7},
	"sus4":   {0, 5, 7},
	"sus":    {0, 5, 7},
	"7":      {0, 4, 7, 10},
	"dom7":   {0, 4, 7, 10},
	"maj7":   {0, 4, 7, 11},
	"m7":     {0, 3, 7, 10},
	"min7":   {0, 3, 7, 10},
	"m7b5":   {0, 3, 6, 10},
	"min7b5": {0, 3, 6, 10},
	"dim7":   {0, 3, 6, 9},
	"9":      {0, 4, 7, 10, 14},
	"maj9":   {0, 4, 7, 11, 14},
	"m9":     {0, 3, 7, 10, 14},
	"min9":   {0, 3, 7, 10, 14},
	"11":     {0, 4, 7, 10, 14, 17},
	"13":     {0, 4, 7, 10, 14, 21},
	"add9":   {0, 4, 7, 14},
	"6":      {0, 4, 7, 9},
	"maj6":   {0, 4, 7, 9},
	"m6":     {0, 3, 7, 9},
	"min6":   {0, 3, 7, 9},
}

func ParseMacroTime(s string, bpm float64, timeSig string) (float64, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return 0, nil
	}
	if f, err := strconv.ParseFloat(trimmed, 64); err == nil {
		return f, nil
	}
	if strings.HasSuffix(trimmed, "s") && !strings.HasSuffix(trimmed, "ms") {
		return strconv.ParseFloat(strings.TrimSuffix(trimmed, "s"), 64)
	}
	if strings.HasSuffix(trimmed, "ms") {
		ms, err := strconv.ParseFloat(strings.TrimSuffix(trimmed, "ms"), 64)
		return ms / 1000.0, err
	}

	num := 4
	den := 4
	if timeSig != "" {
		parts := strings.Split(timeSig, "/")
		if len(parts) == 2 {
			if n, err1 := strconv.Atoi(strings.TrimSpace(parts[0])); err1 == nil && n > 0 {
				num = n
			}
			if d, err2 := strconv.Atoi(strings.TrimSpace(parts[1])); err2 == nil && d > 0 {
				den = d
			}
		}
	}
	if bpm <= 0 {
		bpm = 120.0
	}
	quarterSec := 60.0 / bpm
	beatSec := quarterSec * (4.0 / float64(den))
	beatsPerMeasure := float64(num)

	if strings.Contains(trimmed, ":") {
		parts := strings.Split(trimmed, ":")
		if len(parts) > 3 {
			return 0, fmt.Errorf("invalid bar:beat format %q", s)
		}
		m, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err1 != nil || m < 1 {
			return 0, fmt.Errorf("invalid bar number %q in %q", parts[0], s)
		}
		b, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err2 != nil || b < 1 {
			return 0, fmt.Errorf("invalid beat number %q in %q", parts[1], s)
		}
		sub := 0.0
		if len(parts) >= 3 {
			sVal, err3 := strconv.Atoi(strings.TrimSpace(parts[2]))
			if err3 != nil || sVal < 1 {
				return 0, fmt.Errorf("invalid sub-beat %q in %q", parts[2], s)
			}
			sub = float64(sVal - 1)
		}
		totalBeats := float64(m-1)*beatsPerMeasure + float64(b-1) + sub*0.25
		return totalBeats * beatSec, nil
	}

	return 0, fmt.Errorf("unknown time format %q", s)
}

func ParseMacroDuration(s string, bpm float64, timeSig string) (float64, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return 1.0, nil
	}
	if f, err := strconv.ParseFloat(trimmed, 64); err == nil {
		return f, nil
	}
	if strings.HasSuffix(trimmed, "ms") {
		ms, err := strconv.ParseFloat(strings.TrimSuffix(trimmed, "ms"), 64)
		return ms / 1000.0, err
	}
	if strings.HasSuffix(trimmed, "s") {
		return strconv.ParseFloat(strings.TrimSuffix(trimmed, "s"), 64)
	}

	num := 4
	den := 4
	if timeSig != "" {
		parts := strings.Split(timeSig, "/")
		if len(parts) == 2 {
			if n, err1 := strconv.Atoi(strings.TrimSpace(parts[0])); err1 == nil && n > 0 {
				num = n
			}
			if d, err2 := strconv.Atoi(strings.TrimSpace(parts[1])); err2 == nil && d > 0 {
				den = d
			}
		}
	}
	if bpm <= 0 {
		bpm = 120.0
	}
	quarterSec := 60.0 / bpm
	measureSec := float64(num) * quarterSec * (4.0 / float64(den))

	if strings.HasSuffix(trimmed, "m") {
		mStr := strings.TrimSuffix(trimmed, "m")
		mCount, err := strconv.ParseFloat(mStr, 64)
		if err != nil || mCount <= 0 {
			return 0, fmt.Errorf("invalid measure count %q in %q", mStr, s)
		}
		return mCount * measureSec, nil
	}

	if strings.HasSuffix(trimmed, "d") {
		base := strings.TrimSuffix(trimmed, "d")
		baseDur, err := ParseMacroDuration(base, bpm, timeSig)
		if err != nil {
			return 0, err
		}
		return baseDur * 1.5, nil
	}

	if strings.HasPrefix(strings.ToLower(trimmed), "dotted_") {
		base := strings.TrimPrefix(strings.ToLower(trimmed), "dotted_")
		baseDur, err := ParseMacroDuration(base, bpm, timeSig)
		if err != nil {
			return 0, err
		}
		return baseDur * 1.5, nil
	}

	switch strings.ToLower(trimmed) {
	case "1/1", "whole":
		return 4.0 * quarterSec, nil
	case "1/2", "half":
		return 2.0 * quarterSec, nil
	case "1/4", "quarter":
		return quarterSec, nil
	case "1/8", "eighth":
		return 0.5 * quarterSec, nil
	case "1/16", "sixteenth":
		return 0.25 * quarterSec, nil
	case "1/32":
		return 0.125 * quarterSec, nil
	case "1/8t", "1/8_triplet":
		return (1.0 / 3.0) * quarterSec, nil
	case "1/16t", "1/16_triplet":
		return (1.0 / 6.0) * quarterSec, nil
	case "1/4t", "1/4_triplet":
		return (2.0 / 3.0) * quarterSec, nil
	}

	return 1.0, fmt.Errorf("unknown duration format %q", s)
}

func parseChordString(s string) (int, []int, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return 60, []int{0, 4, 7}, fmt.Errorf("empty chord name")
	}

	rootLen := 1
	if len(trimmed) > 1 && (trimmed[1] == '#' || trimmed[1] == 'b') {
		rootLen = 2
	}
	rootStr := trimmed[:rootLen]
	rest := trimmed[rootLen:]

	rootBase := -1
	switch strings.ToUpper(rootStr) {
	case "C":
		rootBase = 0
	case "C#", "DB":
		rootBase = 1
	case "D":
		rootBase = 2
	case "D#", "EB":
		rootBase = 3
	case "E":
		rootBase = 4
	case "F":
		rootBase = 5
	case "F#", "GB":
		rootBase = 6
	case "G":
		rootBase = 7
	case "G#", "AB":
		rootBase = 8
	case "A":
		rootBase = 9
	case "A#", "BB":
		rootBase = 10
	case "B":
		rootBase = 11
	default:
		return 60, nil, fmt.Errorf("invalid root note %q in chord %q", rootStr, s)
	}

	octave := 4
	chordKey := strings.ToLower(strings.TrimSpace(rest))
	if chordKey == "" {
		chordKey = "maj"
	}

	intervals, ok := chordIntervals[chordKey]
	if !ok {
		if len(rest) > 0 && rest[0] >= '0' && rest[0] <= '8' {
			oct := int(rest[0] - '0')
			subKey := strings.ToLower(strings.TrimSpace(rest[1:]))
			if subKey == "" {
				subKey = "maj"
			}
			if subIvs, subOk := chordIntervals[subKey]; subOk {
				octave = oct
				chordKey = subKey
				intervals = subIvs
				ok = true
			}
		}
	}
	if !ok {
		return (octave+1)*12 + rootBase, []int{0, 4, 7}, fmt.Errorf("unknown chord quality %q in chord %q", rest, s)
	}

	rootPitch := (octave+1)*12 + rootBase
	return rootPitch, intervals, nil
}

func applyVoicing(notes []int, voicing string) []int {
	n := len(notes)
	if n == 0 {
		return nil
	}
	res := make([]int, n)
	copy(res, notes)
	sort.Ints(res)

	switch strings.ToLower(strings.TrimSpace(voicing)) {
	case "root", "close", "":
		return res
	case "inversion1", "inv1", "first_inversion":
		res[0] += 12
		sort.Ints(res)
		return res
	case "inversion2", "inv2", "second_inversion":
		if n >= 2 {
			res[0] += 12
			res[1] += 12
			sort.Ints(res)
		}
		return res
	case "inversion3", "inv3", "third_inversion":
		if n >= 4 {
			res[0] += 12
			res[1] += 12
			res[2] += 12
			sort.Ints(res)
		}
		return res
	case "drop2":
		if n >= 3 {
			secondFromTop := n - 2
			res[secondFromTop] -= 12
			sort.Ints(res)
		}
		return res
	case "drop3":
		if n >= 4 {
			thirdFromTop := n - 3
			res[thirdFromTop] -= 12
			sort.Ints(res)
		}
		return res
	case "open", "spread":
		for i := 1; i < n; i += 2 {
			res[i] += 12
		}
		sort.Ints(res)
		return res
	default:
		return res
	}
}

func parseDrumTargetPitch(target string) int {
	trimmed := strings.ToLower(strings.TrimSpace(target))
	if p, ok := defaultDrumPitchMap[trimmed]; ok {
		return p
	}
	if p, err := strconv.Atoi(trimmed); err == nil && p >= 0 && p <= 127 {
		return p
	}
	root, _, err := parseChordString(target)
	if err == nil && root >= 0 && root <= 127 {
		return root
	}
	return 36
}

func expandChordMacro(cm ChordMacro, bpm float64, timeSig string) ([]NoteEvent, error) {
	atSec, err := ParseMacroTime(cm.At, bpm, timeSig)
	if err != nil {
		return nil, err
	}
	durSec, err := ParseMacroDuration(cm.Dur, bpm, timeSig)
	if err != nil {
		return nil, err
	}

	rootPitch, intervals, err := parseChordString(cm.Chord)
	if err != nil {
		return nil, err
	}

	rawPitches := make([]int, len(intervals))
	for i, iv := range intervals {
		rawPitches[i] = rootPitch + iv
	}

	voiced := applyVoicing(rawPitches, cm.Voicing)

	vel := cm.Velocity
	if vel <= 0 {
		vel = 0.8
	} else if vel > 1.0 {
		vel = vel / 127.0
	}
	if vel > 1.0 {
		vel = 1.0
	}

	notes := make([]NoteEvent, len(voiced))
	for i, p := range voiced {
		notes[i] = NoteEvent{
			Time:     atSec,
			Duration: durSec,
			Pitch:    p,
			Velocity: vel,
		}
	}
	return notes, nil
}

func expandPatternMacro(pm PatternMacro, bpm float64, timeSig string) ([]NoteEvent, error) {
	pat := pm.Pattern
	if len(pat) == 0 {
		return nil, nil
	}
	startSec, err := ParseMacroTime(pm.At, bpm, timeSig)
	if err != nil {
		return nil, err
	}
	durSec := 0.0
	if pm.Dur != "" {
		durSec, err = ParseMacroDuration(pm.Dur, bpm, timeSig)
		if err != nil {
			return nil, err
		}
	} else if pm.Subdivision != "" {
		subDur, subErr := ParseMacroDuration(pm.Subdivision, bpm, timeSig)
		if subErr != nil {
			return nil, subErr
		}
		durSec = float64(len(pat)) * subDur
	} else {
		durSec, _ = ParseMacroDuration("1m", bpm, timeSig)
	}

	stepCount := len(pat)
	stepDur := durSec / float64(stepCount)

	vel := pm.Velocity
	if vel <= 0 {
		vel = 0.8
	} else if vel > 1.0 {
		vel = vel / 127.0
	}
	if vel > 1.0 {
		vel = 1.0
	}

	mapping := pm.Mapping
	if mapping == nil {
		mapping = map[string]string{
			"x": "kick",
			"X": "kick",
			"o": "snare",
			"O": "snare",
			"-": "hihat_closed",
			"*": "hihat_open",
		}
	}

	hitDur := stepDur * 0.8
	if hitDur > 0.15 {
		hitDur = 0.15
	}
	if hitDur < 0.01 {
		hitDur = 0.01
	}

	var notes []NoteEvent
	for i, ch := range pat {
		if ch == '.' || ch == ' ' {
			continue
		}
		chStr := string(ch)
		target, ok := mapping[chStr]
		if !ok {
			lower := strings.ToLower(chStr)
			target, ok = mapping[lower]
			if !ok {
				continue
			}
		}

		pitch := parseDrumTargetPitch(target)
		hitVel := vel
		if ch >= 'A' && ch <= 'Z' {
			hitVel = vel * 1.2
			if hitVel > 1.0 {
				hitVel = 1.0
			}
		}

		notes = append(notes, NoteEvent{
			Time:     startSec + float64(i)*stepDur,
			Duration: hitDur,
			Pitch:    pitch,
			Velocity: hitVel,
		})
	}
	return notes, nil
}

func applyArpeggiator(notes []NoteEvent, arp ArpeggioMacro, bpm float64, timeSig string) []NoteEvent {
	if len(notes) == 0 {
		return notes
	}

	rateStr := arp.Rate
	if rateStr == "" {
		rateStr = "1/16"
	}
	stepDur, err := ParseMacroDuration(rateStr, bpm, timeSig)
	if err != nil || stepDur <= 0 {
		stepDur = 0.125
	}

	octaves := arp.Octaves
	if octaves < 1 {
		octaves = 1
	}

	var minTime, maxEnd float64
	minTime = notes[0].Time
	maxEnd = notes[0].End()
	for _, n := range notes {
		if n.Time < minTime {
			minTime = n.Time
		}
		if n.End() > maxEnd {
			maxEnd = n.End()
		}
	}

	pitchSet := make(map[int]bool)
	for _, n := range notes {
		pitchSet[n.Pitch] = true
	}
	var basePitches []int
	for p := range pitchSet {
		basePitches = append(basePitches, p)
	}
	sort.Ints(basePitches)

	var expandedPitches []int
	for o := 0; o < octaves; o++ {
		for _, p := range basePitches {
			np := p + o*12
			if np <= 127 {
				expandedPitches = append(expandedPitches, np)
			}
		}
	}
	sort.Ints(expandedPitches)
	if len(expandedPitches) == 0 {
		return notes
	}

	patName := strings.ToLower(strings.TrimSpace(arp.Pattern))
	var arpSeq []int
	switch patName {
	case "down":
		for i := len(expandedPitches) - 1; i >= 0; i-- {
			arpSeq = append(arpSeq, expandedPitches[i])
		}
	case "up-down", "updown":
		for i := 0; i < len(expandedPitches); i++ {
			arpSeq = append(arpSeq, expandedPitches[i])
		}
		for i := len(expandedPitches) - 2; i > 0; i-- {
			arpSeq = append(arpSeq, expandedPitches[i])
		}
	case "down-up", "downup":
		for i := len(expandedPitches) - 1; i >= 0; i-- {
			arpSeq = append(arpSeq, expandedPitches[i])
		}
		for i := 1; i < len(expandedPitches)-1; i++ {
			arpSeq = append(arpSeq, expandedPitches[i])
		}
	case "random":
		n := len(expandedPitches)
		arpSeq = make([]int, n)
		copy(arpSeq, expandedPitches)
		if n > 1 {
			seed := uint64(int64(minTime*1000) + int64(n*37) + 12345)
			for i := n - 1; i > 0; i-- {
				seed = seed*6364136223846793005 + 1442695040888963407
				j := int(seed % uint64(i+1))
				arpSeq[i], arpSeq[j] = arpSeq[j], arpSeq[i]
			}
		}
	default:
		arpSeq = expandedPitches
	}

	if len(arpSeq) == 0 {
		return notes
	}

	vel := notes[0].Velocity
	totalDur := maxEnd - minTime
	totalSteps := int(math.Floor(totalDur / stepDur))
	if totalSteps < 1 {
		totalSteps = 1
	}

	gate := arp.Gate
	if gate <= 0.0 || gate > 1.0 {
		gate = 0.85
	}
	noteDur := stepDur * gate
	var out []NoteEvent
	for i := 0; i < totalSteps; i++ {
		p := arpSeq[i%len(arpSeq)]
		t := minTime + float64(i)*stepDur
		out = append(out, NoteEvent{
			Time:     t,
			Duration: noteDur,
			Pitch:    p,
			Velocity: vel,
		})
	}
	return out
}

func (s *Score) ExpandMacros() error {
	if s == nil {
		return nil
	}
	bpm := s.Metadata.BPM
	if bpm <= 0 {
		bpm = 120.0
	}
	timeSig := s.Metadata.TimeSignature
	if timeSig == "" {
		timeSig = "4/4"
	}

	for i := range s.Tracks {
		t := &s.Tracks[i]
		var generated []NoteEvent

		if t.Chord != nil {
			cn, err := expandChordMacro(*t.Chord, bpm, timeSig)
			if err != nil {
				return fmt.Errorf("track %s chord macro: %w", t.ID, err)
			}
			if t.Arpeggio != nil {
				cn = applyArpeggiator(cn, *t.Arpeggio, bpm, timeSig)
			}
			generated = append(generated, cn...)
			t.Chord = nil
		}

		if len(t.Chords) > 0 {
			var chordNotes []NoteEvent
			for _, cm := range t.Chords {
				cn, err := expandChordMacro(cm, bpm, timeSig)
				if err != nil {
					return fmt.Errorf("track %s chord macro: %w", t.ID, err)
				}
				chordNotes = append(chordNotes, cn...)
			}
			if t.Arpeggio != nil {
				chordNotes = applyArpeggiator(chordNotes, *t.Arpeggio, bpm, timeSig)
			}
			generated = append(generated, chordNotes...)
		}

		if len(t.Patterns) > 0 {
			for _, pm := range t.Patterns {
				pn, err := expandPatternMacro(pm, bpm, timeSig)
				if err != nil {
					return fmt.Errorf("track %s pattern macro: %w", t.ID, err)
				}
				generated = append(generated, pn...)
			}
		}

		if t.Pattern != nil {
			pn, err := expandPatternMacro(*t.Pattern, bpm, timeSig)
			if err != nil {
				return fmt.Errorf("track %s pattern macro: %w", t.ID, err)
			}
			generated = append(generated, pn...)
		}

		if t.DrumPattern != "" {
			pm := PatternMacro{
				Pattern: t.DrumPattern,
				Mapping: t.DrumMapping,
			}
			pn, err := expandPatternMacro(pm, bpm, timeSig)
			if err != nil {
				return fmt.Errorf("track %s drum_pattern: %w", t.ID, err)
			}
			generated = append(generated, pn...)
		}

		if len(generated) > 0 {
			t.Notes = append(t.Notes, generated...)
			t.Chords = nil
			t.Patterns = nil
			t.Pattern = nil
			t.DrumPattern = ""
			sort.Slice(t.Notes, func(a, b int) bool {
				if t.Notes[a].Time == t.Notes[b].Time {
					return t.Notes[a].Pitch < t.Notes[b].Pitch
				}
				return t.Notes[a].Time < t.Notes[b].Time
			})
		}
	}
	return nil
}

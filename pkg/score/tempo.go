package score

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type TempoPoint struct {
	Time          float64 `json:"time"`
	BPM           float64 `json:"bpm"`
	Curve         string  `json:"curve,omitempty"`
	Tension       float64 `json:"tension,omitempty"`
	TimeSignature string  `json:"time_signature,omitempty"`
	Fermata       float64 `json:"fermata,omitempty"`
}

type TempoMapDef struct {
	Points []TempoPoint
}

func (t *TempoMapDef) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var pts []TempoPoint
	if err := json.Unmarshal(data, &pts); err != nil {
		return err
	}
	t.Points = pts
	return nil
}

func (t TempoMapDef) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.Points)
}

type tempoSegment struct {
	startBeat float64
	endBeat   float64
	startBPM  float64
	endBPM    float64
	curve     string
	tension   float64
	fermata   float64
	startSec  float64
	endSec    float64
	timeSig   string
}

type TempoMap struct {
	points         []TempoPoint
	defaultBPM     float64
	defaultTimeSig string
	segments       []tempoSegment
}

func parseTimeSig(ts string) (int, int, error) {
	ts = strings.TrimSpace(ts)
	if ts == "" {
		return 4, 4, nil
	}
	parts := strings.Split(ts, "/")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid time signature format: %q", ts)
	}
	num, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	den, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || num <= 0 || den <= 0 {
		return 0, 0, fmt.Errorf("invalid time signature values: %q", ts)
	}
	return num, den, nil
}

func ValidateTempoPoints(points []TempoPoint) error {
	var lastTime float64 = -1.0
	for i, pt := range points {
		if pt.Time < 0 {
			return fmt.Errorf("tempo point %d: negative time %v", i, pt.Time)
		}
		if pt.Time < lastTime {
			return fmt.Errorf("tempo point %d: time %v is earlier than previous %v", i, pt.Time, lastTime)
		}
		if pt.BPM <= 0 {
			return fmt.Errorf("tempo point %d: invalid bpm %v", i, pt.BPM)
		}
		if pt.Fermata < 0 {
			return fmt.Errorf("tempo point %d: negative fermata %v", i, pt.Fermata)
		}
		if pt.TimeSignature != "" {
			if _, _, err := parseTimeSig(pt.TimeSignature); err != nil {
				return fmt.Errorf("tempo point %d: %w", i, err)
			}
		}
		lastTime = pt.Time
	}
	return nil
}

func NewTempoMap(points []TempoPoint, defaultBPM float64, defaultTimeSig string) *TempoMap {
	if defaultBPM <= 0 {
		defaultBPM = 120.0
	}
	if defaultTimeSig == "" {
		defaultTimeSig = "4/4"
	}

	tm := &TempoMap{
		points:         points,
		defaultBPM:     defaultBPM,
		defaultTimeSig: defaultTimeSig,
	}
	tm.compile()
	return tm
}

func (tm *TempoMap) compile() {
	if len(tm.points) == 0 {
		tm.segments = []tempoSegment{
			{
				startBeat: 0,
				endBeat:   1e9,
				startBPM:  tm.defaultBPM,
				endBPM:    tm.defaultBPM,
				curve:     "step",
				startSec:  0,
				endSec:    (1e9 * 60.0) / tm.defaultBPM,
				timeSig:   tm.defaultTimeSig,
			},
		}
		return
	}

	pts := make([]TempoPoint, 0, len(tm.points)+1)
	if tm.points[0].Time > 0 {
		firstBPM := tm.defaultBPM
		pts = append(pts, TempoPoint{
			Time:          0,
			BPM:           firstBPM,
			Curve:         "step",
			TimeSignature: tm.defaultTimeSig,
		})
	}
	pts = append(pts, tm.points...)

	currentSec := 0.0
	currentTimeSig := tm.defaultTimeSig

	tm.segments = make([]tempoSegment, 0, len(pts))
	for i := 0; i < len(pts); i++ {
		cur := pts[i]
		if cur.TimeSignature != "" {
			currentTimeSig = cur.TimeSignature
		}

		currentSec += cur.Fermata

		var nextBeat float64
		var nextBPM float64
		if i+1 < len(pts) {
			nextBeat = pts[i+1].Time
			nextBPM = pts[i+1].BPM
		} else {
			nextBeat = cur.Time + 1e7
			nextBPM = cur.BPM
		}

		beatSpan := nextBeat - cur.Time
		if beatSpan < 0 {
			beatSpan = 0
		}

		segSec := 0.0
		curve := strings.ToLower(strings.TrimSpace(cur.Curve))
		if curve == "" {
			curve = "step"
		}

		switch curve {
		case "linear":
			if math.Abs(cur.BPM-nextBPM) < 1e-4 {
				segSec = (beatSpan * 60.0) / cur.BPM
			} else {
				segSec = (60.0 * beatSpan / (nextBPM - cur.BPM)) * math.Log(nextBPM/cur.BPM)
			}
		case "bezier":
			tension := cur.Tension
			if tension <= 0 {
				tension = 0.5
			}
			steps := 16
			dt := beatSpan / float64(steps)
			for s := 0; s < steps; s++ {
				u := (float64(s) + 0.5) / float64(steps)
				bCtrl := cur.BPM + tension*(nextBPM-cur.BPM)
				bpmU := (1-u)*(1-u)*cur.BPM + 2*(1-u)*u*bCtrl + u*u*nextBPM
				segSec += (dt * 60.0) / bpmU
			}
		default:
			segSec = (beatSpan * 60.0) / cur.BPM
		}

		seg := tempoSegment{
			startBeat: cur.Time,
			endBeat:   nextBeat,
			startBPM:  cur.BPM,
			endBPM:    nextBPM,
			curve:     curve,
			tension:   cur.Tension,
			fermata:   cur.Fermata,
			startSec:  currentSec,
			endSec:    currentSec + segSec,
			timeSig:   currentTimeSig,
		}
		tm.segments = append(tm.segments, seg)
		currentSec += segSec
	}
}

func (tm *TempoMap) BPMAtBeat(beat float64) float64 {
	if beat < 0 {
		beat = 0
	}
	n := len(tm.segments)
	if n == 0 {
		return tm.defaultBPM
	}
	_ = tm.segments[n-1]
	for i := 0; i < n; i++ {
		seg := &tm.segments[i]
		if beat >= seg.startBeat && (beat < seg.endBeat || i == n-1) {
			span := seg.endBeat - seg.startBeat
			if span <= 1e-6 {
				return seg.startBPM
			}
			u := (beat - seg.startBeat) / span
			if u < 0 {
				u = 0
			} else if u > 1 {
				u = 1
			}
			switch seg.curve {
			case "linear":
				return seg.startBPM + u*(seg.endBPM-seg.startBPM)
			case "bezier":
				tension := seg.tension
				if tension <= 0 {
					tension = 0.5
				}
				bCtrl := seg.startBPM + tension*(seg.endBPM-seg.startBPM)
				return (1-u)*(1-u)*seg.startBPM + 2*(1-u)*u*bCtrl + u*u*seg.endBPM
			default:
				return seg.startBPM
			}
		}
	}
	return tm.segments[n-1].endBPM
}

func (tm *TempoMap) TimeSignatureAtBeat(beat float64) (int, int, string) {
	if beat < 0 {
		beat = 0
	}
	n := len(tm.segments)
	if n == 0 {
		num, den, _ := parseTimeSig(tm.defaultTimeSig)
		return num, den, tm.defaultTimeSig
	}
	_ = tm.segments[n-1]
	for i := 0; i < n; i++ {
		seg := &tm.segments[i]
		if beat >= seg.startBeat && (beat < seg.endBeat || i == n-1) {
			num, den, _ := parseTimeSig(seg.timeSig)
			return num, den, seg.timeSig
		}
	}
	num, den, _ := parseTimeSig(tm.segments[n-1].timeSig)
	return num, den, tm.segments[n-1].timeSig
}

func (tm *TempoMap) BeatsToSeconds(beat float64) float64 {
	if beat <= 0 {
		return 0
	}
	n := len(tm.segments)
	if n == 0 {
		return (beat * 60.0) / tm.defaultBPM
	}
	_ = tm.segments[n-1]
	for i := 0; i < n; i++ {
		seg := &tm.segments[i]
		if beat >= seg.startBeat && (beat < seg.endBeat || i == n-1) {
			beatInSeg := beat - seg.startBeat
			span := seg.endBeat - seg.startBeat
			if span <= 1e-6 {
				return seg.startSec
			}
			switch seg.curve {
			case "linear":
				if math.Abs(seg.startBPM-seg.endBPM) < 1e-4 {
					return seg.startSec + (beatInSeg*60.0)/seg.startBPM
				}
				u := beatInSeg / span
				bpmAtU := seg.startBPM + u*(seg.endBPM-seg.startBPM)
				return seg.startSec + (60.0*span/(seg.endBPM-seg.startBPM))*math.Log(bpmAtU/seg.startBPM)
			case "bezier":
				tension := seg.tension
				if tension <= 0 {
					tension = 0.5
				}
				steps := 16
				dt := beatInSeg / float64(steps)
				accSec := 0.0
				for s := 0; s < steps; s++ {
					u := (float64(s) + 0.5) / float64(steps)
					bCtrl := seg.startBPM + tension*(seg.endBPM-seg.startBPM)
					bpmU := (1-u)*(1-u)*seg.startBPM + 2*(1-u)*u*bCtrl + u*u*seg.endBPM
					accSec += (dt * 60.0) / bpmU
				}
				return seg.startSec + accSec
			default:
				return seg.startSec + (beatInSeg*60.0)/seg.startBPM
			}
		}
	}
	last := &tm.segments[n-1]
	extraBeats := beat - last.startBeat
	return last.startSec + (extraBeats*60.0)/last.endBPM
}

func (tm *TempoMap) SecondsToBeats(sec float64) float64 {
	if sec <= 0 {
		return 0
	}
	n := len(tm.segments)
	if n == 0 {
		return (sec * tm.defaultBPM) / 60.0
	}
	_ = tm.segments[n-1]
	for i := 0; i < n; i++ {
		seg := &tm.segments[i]
		if sec < seg.startSec {
			return seg.startBeat
		}
		if sec < seg.endSec || i == n-1 {
			segDurSec := seg.endSec - seg.startSec
			if segDurSec <= 1e-6 {
				return seg.startBeat
			}
			if i == n-1 && sec >= seg.endSec {
				extraSec := sec - seg.endSec
				return seg.endBeat + (extraSec*seg.endBPM)/60.0
			}

			low := seg.startBeat
			high := seg.endBeat
			for iter := 0; iter < 24; iter++ {
				mid := (low + high) * 0.5
				sMid := tm.BeatsToSeconds(mid)
				if sMid < sec {
					low = mid
				} else {
					high = mid
				}
			}
			return (low + high) * 0.5
		}
	}
	last := &tm.segments[n-1]
	extraSec := sec - last.endSec
	return last.endBeat + (extraSec*last.endBPM)/60.0
}

func (tm *TempoMap) BPMAtSecond(sec float64) float64 {
	beat := tm.SecondsToBeats(sec)
	return tm.BPMAtBeat(beat)
}

func (tm *TempoMap) Points() []TempoPoint {
	return tm.points
}

package sampler

import (
	"bytes"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"barbiton/pkg/wav"
)

type SFZFile struct {
	Regions     []Region
	Stats       ParseStats
	Curves      [16][128]float32
	HasCurve    [16]bool
	ActiveCurve int
}

func (f *SFZFile) EvaluateCurve(curveIdx int, input float32) float32 {
	if curveIdx < 0 || curveIdx >= 16 || !f.HasCurve[curveIdx] {
		return input
	}
	inClamped := input
	if inClamped < 0 {
		inClamped = 0
	} else if inClamped > 1 {
		inClamped = 1
	}
	pos := float64(inClamped) * 127.0
	i0 := int(pos)
	if i0 >= 127 {
		return f.Curves[curveIdx][127]
	}
	frac := float32(pos - float64(i0))
	v0 := f.Curves[curveIdx][i0]
	v1 := f.Curves[curveIdx][i0+1]
	return v0*(1.0-frac) + v1*frac
}

type ParseStats struct {
	Opcodes        int
	Known          int
	Unknown        int
	BadValues      int
	Headers        int
	UnknownHeaders int
	EmptyRegions   int
	Strays         int
	CommentSkips   int
}

const (
	levelGlobal = iota
	levelMaster
	levelGroup
	levelRegion
	levelCurve
	levelEffect
	levelControl
)

type ParseContext struct {
	file        *SFZFile
	tok         *Tokenizer
	global      Region
	master      Region
	hasMaster   bool
	group       Region
	cur         Region
	level       int
	inRegion    bool
	defaultPath string
}

func (c *ParseContext) target() *Region {
	switch c.level {
	case levelRegion:
		return &c.cur
	case levelGroup:
		return &c.group
	case levelMaster:
		return &c.master
	}
	return &c.global
}

func (c *ParseContext) badValue() { c.file.Stats.BadValues++ }

func ParseSFZ(data []byte) (*SFZFile, error) {
	ctx := &ParseContext{file: &SFZFile{}, tok: NewTokenizer(data)}
	ctx.global = newRegion()
	ctx.master = ctx.global
	ctx.group = ctx.master
	ctx.cur = ctx.group

	for {
		key, value, err := ctx.tok.NextOpcode()
		if err != nil {
			break
		}
		if len(key) == 0 {
			continue
		}
		if key[0] == '<' {
			ctx.header(key)
			continue
		}
		ctx.file.Stats.Opcodes++
		lk := ctx.tok.LowerKey(key)
		if h, ok := opcodeDispatch[string(lk)]; ok {
			ctx.file.Stats.Known++
			h(ctx, value)
		} else {
			ctx.file.Stats.Unknown++
		}
	}
	ctx.flushRegion()
	fillCurves(ctx.file)
	ctx.file.Stats.Strays = ctx.tok.Strays
	ctx.file.Stats.CommentSkips = ctx.tok.CommentSkips
	return ctx.file, nil
}

func fillCurves(f *SFZFile) {
	for c := 0; c < 16; c++ {
		if !f.HasCurve[c] {
			continue
		}
		pts := &f.Curves[c]
		lastSet := 0
		for i := 1; i < 128; i++ {
			if pts[i] != 0 || i == 127 {
				step := (pts[i] - pts[lastSet]) / float32(i-lastSet)
				for j := lastSet + 1; j < i; j++ {
					pts[j] = pts[lastSet] + step*float32(j-lastSet)
				}
				lastSet = i
			}
		}
	}
}

func (c *ParseContext) header(tok []byte) {
	c.file.Stats.Headers++
	name := tok[1:]
	if i := bytes.IndexByte(name, '>'); i >= 0 {
		name = name[:i]
	}
	if i := bytes.IndexAny(name, " \t\r\n"); i >= 0 {
		name = name[:i]
	}
	switch {
	case bytes.EqualFold(name, []byte("global")):
		c.flushRegion()
		c.global = newRegion()
		c.hasMaster = false
		c.group = c.global
		c.cur = c.group
		c.level = levelGlobal
	case bytes.EqualFold(name, []byte("master")):
		c.flushRegion()
		c.master = c.global
		c.hasMaster = true
		c.group = c.master
		c.cur = c.group
		c.level = levelMaster
	case bytes.EqualFold(name, []byte("group")):
		c.flushRegion()
		if c.hasMaster {
			c.group = c.master
		} else {
			c.group = c.global
		}
		c.cur = c.group
		c.level = levelGroup
	case bytes.EqualFold(name, []byte("region")):
		c.flushRegion()
		c.cur = c.group
		c.level = levelRegion
		c.inRegion = true
	case bytes.EqualFold(name, []byte("curve")):
		c.flushRegion()
		c.level = levelCurve
		c.file.Stats.UnknownHeaders++
	case bytes.EqualFold(name, []byte("effect")):
		c.flushRegion()
		c.level = levelEffect
		c.file.Stats.UnknownHeaders++
	case bytes.EqualFold(name, []byte("control")):
		c.flushRegion()
		c.level = levelControl
	default:
		c.file.Stats.UnknownHeaders++
	}
}

func (c *ParseContext) flushRegion() {
	if !c.inRegion {
		return
	}
	c.inRegion = false
	if c.cur.SamplePath == "" {
		c.file.Stats.EmptyRegions++
		return
	}
	if c.cur.LoKey > c.cur.HiKey {
		c.cur.LoKey, c.cur.HiKey = c.cur.HiKey, c.cur.LoKey
	}
	if c.cur.LoVel > c.cur.HiVel {
		c.cur.LoVel, c.cur.HiVel = c.cur.HiVel, c.cur.LoVel
	}
	if c.cur.LoRand > c.cur.HiRand {
		c.cur.LoRand, c.cur.HiRand = c.cur.HiRand, c.cur.LoRand
	}
	swap := func(lo, hi *int) {
		if *lo > *hi {
			*lo, *hi = *hi, *lo
		}
	}
	swap(&c.cur.XfinLoKey, &c.cur.XfinHiKey)
	swap(&c.cur.XfinLoVel, &c.cur.XfinHiVel)
	swap(&c.cur.XfoutLoKey, &c.cur.XfoutHiKey)
	swap(&c.cur.XfoutLoVel, &c.cur.XfoutHiVel)
	c.file.Regions = append(c.file.Regions, c.cur)
}

func LoadSFZ(path string) (*SFZFile, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	abs = filepath.Clean(abs)
	resolver := NewPathResolver(filepath.Dir(abs))
	expander := NewIncludeExpander(resolver)
	data, err := expander.Expand(abs)
	if err != nil {
		return nil, err
	}
	f, err := ParseSFZ(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	cache := make(map[string]*SampleData, len(f.Regions))
	for i := range f.Regions {
		rg := &f.Regions[i]
		p, err := resolver.Resolve(rg.SamplePath)
		if err != nil {
			return nil, fmt.Errorf("%s: region %d (%s): %w", path, i, rg.SamplePath, err)
		}
		sd, ok := cache[p]
		if !ok {
			sd, err = loadSample(p)
			if err != nil {
				return nil, fmt.Errorf("%s: region %d (%s): %w", path, i, rg.SamplePath, err)
			}
			cache[p] = sd
		}
		if rg.LoopStart >= 0 || rg.LoopEnd >= 0 {
			customSD := *sd
			if rg.LoopStart >= 0 {
				customSD.LoopStart = rg.LoopStart
			}
			if rg.LoopEnd >= 0 {
				customSD.LoopEnd = rg.LoopEnd
			}
			rg.Sample = &customSD
		} else {
			rg.Sample = sd
		}
	}
	return f, nil
}

func loadSample(path string) (*SampleData, error) {
	info, samples, err := wav.DecodeFile(path)
	if err != nil {
		return nil, err
	}
	frames := info.Frames
	mono := samples
	var right []float32
	if info.Channels == 2 {
		mono = make([]float32, frames)
		right = make([]float32, frames)
		for i := 0; i < frames; i++ {
			mono[i] = samples[i*2]
			right[i] = samples[i*2+1]
		}
	} else if info.Channels > 2 {
		mono = make([]float32, frames)
		inv := 1 / float32(info.Channels)
		for i := 0; i < frames; i++ {
			var sum float32
			base := i * info.Channels
			for c := 0; c < info.Channels; c++ {
				sum += samples[base+c]
			}
			mono[i] = sum * inv
		}
	}
	return &SampleData{
		Samples:    mono,
		SamplesR:   right,
		SampleRate: info.SampleRate,
		Channels:   info.Channels,
		LoopStart:  info.LoopStart,
		LoopEnd:    info.LoopEnd,
	}, nil
}

type OpcodeHandler func(ctx *ParseContext, value []byte)

var opcodeDispatch = map[string]OpcodeHandler{

	"sample":          handleSample,
	"lokey":           keyField(func(r *Region) *int { return &r.LoKey }),
	"hikey":           keyField(func(r *Region) *int { return &r.HiKey }),
	"key":             handleKey,
	"pitch_keycenter": keyField(func(r *Region) *int { return &r.PitchKeyCenter }),
	"pitch_keytrack":  intField(func(r *Region) *int { return &r.PitchKeytrack }),
	"lovel":           keyField(func(r *Region) *int { return &r.LoVel }),
	"hivel":           keyField(func(r *Region) *int { return &r.HiVel }),

	"offset":         intField(func(r *Region) *int { return &r.Offset }),
	"end":            intField(func(r *Region) *int { return &r.End }),
	"count":          intField(func(r *Region) *int { return &r.Count }),
	"loop_mode":      lowerStringField(func(r *Region) *string { return &r.LoopMode }),
	"loop_start":     intField(func(r *Region) *int { return &r.LoopStart }),
	"loop_end":       intField(func(r *Region) *int { return &r.LoopEnd }),
	"loop_type":      intField(func(r *Region) *int { return &r.LoopType }),
	"loop_count":     intField(func(r *Region) *int { return &r.LoopCount }),
	"loop_tune":      intField(func(r *Region) *int { return &r.LoopTune }),
	"loop_crossfade": intField(func(r *Region) *int { return &r.LoopCrossfade }),
	"reverse":        intField(func(r *Region) *int { return &r.Reverse }),

	"xfin_lokey":  intField(func(r *Region) *int { return &r.XfinLoKey }),
	"xfin_hikey":  intField(func(r *Region) *int { return &r.XfinHiKey }),
	"xfin_lovel":  intField(func(r *Region) *int { return &r.XfinLoVel }),
	"xfin_hivel":  intField(func(r *Region) *int { return &r.XfinHiVel }),
	"xfout_lokey": intField(func(r *Region) *int { return &r.XfoutLoKey }),
	"xfout_hikey": intField(func(r *Region) *int { return &r.XfoutHiKey }),
	"xfout_lovel": intField(func(r *Region) *int { return &r.XfoutLoVel }),
	"xfout_hivel": intField(func(r *Region) *int { return &r.XfoutHiVel }),

	"transpose":      intField(func(r *Region) *int { return &r.Transpose }),
	"tune":           intField(func(r *Region) *int { return &r.Tune }),
	"pitch_random":   intField(func(r *Region) *int { return &r.PitchRandom }),
	"pitch_veltrack": intField(func(r *Region) *int { return &r.PitchVeltrack }),
	"bend_up":        intField(func(r *Region) *int { return &r.BendUp }),
	"bend_down":      intField(func(r *Region) *int { return &r.BendDown }),
	"bend_step":      intField(func(r *Region) *int { return &r.BendStep }),

	"volume":        float32Field(func(r *Region) *float32 { return &r.Volume }),
	"pan":           handlePan,
	"amp_random":    float32Field(func(r *Region) *float32 { return &r.AmpRandom }),
	"amp_veltrack":  float32Field(func(r *Region) *float32 { return &r.AmpVeltrack }),
	"amp_keytrack":  float32Field(func(r *Region) *float32 { return &r.AmpKeytrack }),
	"amp_keycenter": intField(func(r *Region) *int { return &r.AmpKeycenter }),
	"rt_decay":      float32Field(func(r *Region) *float32 { return &r.RtDecay }),

	"ampeg_delay":       egTimeField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Delay }),
	"ampeg_start":       egTimeField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Start }),
	"ampeg_attack":      egTimeField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Attack }),
	"ampeg_hold":        egTimeField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Hold }),
	"ampeg_decay":       egTimeField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Decay }),
	"ampeg_sustain":     egTimeField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Sustain }),
	"ampeg_release":     egTimeField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Release }),
	"ampeg_vel2attack":  egSignedField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Vel2Attack }),
	"ampeg_vel2decay":   egSignedField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Vel2Decay }),
	"ampeg_vel2release": egSignedField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Vel2Release }),
	"ampeg_key2attack":  egSignedField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Key2Attack }),
	"ampeg_key2release": egSignedField(ensureAmp, func(r *Region) *float32 { return &r.AmpEG.Key2Release }),

	"pitcheg_delay":     egTimeField(ensurePitch, func(r *Region) *float32 { return &r.PitchEG.Delay }),
	"pitcheg_start":     egTimeField(ensurePitch, func(r *Region) *float32 { return &r.PitchEG.Start }),
	"pitcheg_attack":    egTimeField(ensurePitch, func(r *Region) *float32 { return &r.PitchEG.Attack }),
	"pitcheg_hold":      egTimeField(ensurePitch, func(r *Region) *float32 { return &r.PitchEG.Hold }),
	"pitcheg_decay":     egTimeField(ensurePitch, func(r *Region) *float32 { return &r.PitchEG.Decay }),
	"pitcheg_sustain":   egTimeField(ensurePitch, func(r *Region) *float32 { return &r.PitchEG.Sustain }),
	"pitcheg_release":   egTimeField(ensurePitch, func(r *Region) *float32 { return &r.PitchEG.Release }),
	"pitcheg_depth":     egSignedField(ensurePitch, func(r *Region) *float32 { return &r.PitchEG.Depth }),
	"pitcheg_vel2depth": egSignedField(ensurePitch, func(r *Region) *float32 { return &r.PitchEG.Vel2Depth }),

	"fileg_delay":     egTimeField(ensureFil, func(r *Region) *float32 { return &r.FilEG.Delay }),
	"fileg_attack":    egTimeField(ensureFil, func(r *Region) *float32 { return &r.FilEG.Attack }),
	"fileg_decay":     egTimeField(ensureFil, func(r *Region) *float32 { return &r.FilEG.Decay }),
	"fileg_sustain":   egTimeField(ensureFil, func(r *Region) *float32 { return &r.FilEG.Sustain }),
	"fileg_release":   egTimeField(ensureFil, func(r *Region) *float32 { return &r.FilEG.Release }),
	"fileg_depth":     egSignedField(ensureFil, func(r *Region) *float32 { return &r.FilEG.Depth }),
	"fileg_vel2depth": egSignedField(ensureFil, func(r *Region) *float32 { return &r.FilEG.Vel2Depth }),

	"fil_type":      lowerStringField(func(r *Region) *string { return &r.FilType }),
	"cutoff":        float32Field(func(r *Region) *float32 { return &r.Cutoff }),
	"resonance":     float32Field(func(r *Region) *float32 { return &r.Resonance }),
	"fil_keytrack":  float32Field(func(r *Region) *float32 { return &r.FilKeytrack }),
	"fil_keycenter": intField(func(r *Region) *int { return &r.FilKeycenter }),
	"fil_veltrack":  float32Field(func(r *Region) *float32 { return &r.FilVeltrack }),
	"fil_random":    float32Field(func(r *Region) *float32 { return &r.FilRandom }),

	"lfo01_delay":         lfoField(0, func(p *LFOParams) *float32 { return &p.Delay }),
	"lfo01_fade":          lfoField(0, func(p *LFOParams) *float32 { return &p.Fade }),
	"lfo01_freq":          lfoField(0, func(p *LFOParams) *float32 { return &p.Freq }),
	"lfo01_volume":        lfoField(0, func(p *LFOParams) *float32 { return &p.Volume }),
	"lfo01_amplitude":     lfoField(0, func(p *LFOParams) *float32 { return &p.Amplitude }),
	"lfo01_pitch":         lfoField(0, func(p *LFOParams) *float32 { return &p.Pitch }),
	"lfo01_filter":        lfoField(0, func(p *LFOParams) *float32 { return &p.Filter }),
	"lfo01_pan":           lfoField(0, func(p *LFOParams) *float32 { return &p.Pan }),
	"lfo01_volume_smooth": lfoField(0, func(p *LFOParams) *float32 { return &p.VolumeSmooth }),
	"lfo01_wave":          lfoIntField(0, func(p *LFOParams) *int { return &p.Wave }),
	"lfo01_freq_wave":     lfoIntField(0, func(p *LFOParams) *int { return &p.FreqWave }),

	"lfo02_delay":         lfoField(1, func(p *LFOParams) *float32 { return &p.Delay }),
	"lfo02_fade":          lfoField(1, func(p *LFOParams) *float32 { return &p.Fade }),
	"lfo02_freq":          lfoField(1, func(p *LFOParams) *float32 { return &p.Freq }),
	"lfo02_volume":        lfoField(1, func(p *LFOParams) *float32 { return &p.Volume }),
	"lfo02_amplitude":     lfoField(1, func(p *LFOParams) *float32 { return &p.Amplitude }),
	"lfo02_pitch":         lfoField(1, func(p *LFOParams) *float32 { return &p.Pitch }),
	"lfo02_filter":        lfoField(1, func(p *LFOParams) *float32 { return &p.Filter }),
	"lfo02_pan":           lfoField(1, func(p *LFOParams) *float32 { return &p.Pan }),
	"lfo02_volume_smooth": lfoField(1, func(p *LFOParams) *float32 { return &p.VolumeSmooth }),
	"lfo02_wave":          lfoIntField(1, func(p *LFOParams) *int { return &p.Wave }),
	"lfo02_freq_wave":     lfoIntField(1, func(p *LFOParams) *int { return &p.FreqWave }),

	"amp_lfo_delay":   lfoField(0, func(p *LFOParams) *float32 { return &p.Delay }),
	"amp_lfo_freq":    lfoField(0, func(p *LFOParams) *float32 { return &p.Freq }),
	"amp_lfo_depth":   lfoField(0, func(p *LFOParams) *float32 { return &p.Volume }),
	"pitch_lfo_freq":  lfoField(0, func(p *LFOParams) *float32 { return &p.Freq }),
	"pitch_lfo_depth": lfoField(0, func(p *LFOParams) *float32 { return &p.Pitch }),
	"fil_lfo_freq":    lfoField(0, func(p *LFOParams) *float32 { return &p.Freq }),
	"fil_lfo_depth":   lfoField(0, func(p *LFOParams) *float32 { return &p.Filter }),

	"eq1_freq":     eqField(0, func(b *EQBand) *float32 { return &b.Freq }),
	"eq1_bw":       eqField(0, func(b *EQBand) *float32 { return &b.BW }),
	"eq1_gain":     eqField(0, func(b *EQBand) *float32 { return &b.Gain }),
	"eq1_veltrack": eqField(0, func(b *EQBand) *float32 { return &b.Veltrack }),
	"eq2_freq":     eqField(1, func(b *EQBand) *float32 { return &b.Freq }),
	"eq2_bw":       eqField(1, func(b *EQBand) *float32 { return &b.BW }),
	"eq2_gain":     eqField(1, func(b *EQBand) *float32 { return &b.Gain }),
	"eq2_veltrack": eqField(1, func(b *EQBand) *float32 { return &b.Veltrack }),
	"eq3_freq":     eqField(2, func(b *EQBand) *float32 { return &b.Freq }),
	"eq3_bw":       eqField(2, func(b *EQBand) *float32 { return &b.BW }),
	"eq3_gain":     eqField(2, func(b *EQBand) *float32 { return &b.Gain }),
	"eq3_veltrack": eqField(2, func(b *EQBand) *float32 { return &b.Veltrack }),

	"off_by":         intField(func(r *Region) *int { return &r.OffBy }),
	"off_mode":       lowerStringField(func(r *Region) *string { return &r.OffMode }),
	"polyphony":      intField(func(r *Region) *int { return &r.Polyphony }),
	"note_polyphony": intField(func(r *Region) *int { return &r.NotePolyphony }),
	"trigger":        lowerStringField(func(r *Region) *string { return &r.Trigger }),
	"seq_length":     seqField(func(r *Region) *int { return &r.SeqLength }),
	"seq_position":   seqField(func(r *Region) *int { return &r.SeqPosition }),
	"lorand":         float32Field(func(r *Region) *float32 { return &r.LoRand }),
	"hirand":         float32Field(func(r *Region) *float32 { return &r.HiRand }),
	"group_label":    rawStringField(func(r *Region) *string { return &r.GroupLabel }),
	"label":          rawStringField(func(r *Region) *string { return &r.GroupLabel }),
	"comment":        handleComment,
	"default_path":   handleDefaultPath,

	"sw_lokey":    keyField(func(r *Region) *int { return &r.SwLoKey }),
	"sw_hikey":    keyField(func(r *Region) *int { return &r.SwHiKey }),
	"sw_default":  keyField(func(r *Region) *int { return &r.SwDefault }),
	"sw_last":     keyField(func(r *Region) *int { return &r.SwLast }),
	"sw_down":     keyField(func(r *Region) *int { return &r.SwDown }),
	"sw_up":       keyField(func(r *Region) *int { return &r.SwUp }),
	"curve_index": handleCurveIndex,
}

func init() {
	for idx := 0; idx < 128; idx++ {
		key := fmt.Sprintf("v%03d", idx)
		pt := idx
		opcodeDispatch[key] = func(ctx *ParseContext, value []byte) {
			f, ok := parseFloatBytes(value)
			if !ok {
				ctx.badValue()
				return
			}
			cIdx := ctx.file.ActiveCurve
			if cIdx >= 0 && cIdx < 16 {
				ctx.file.Curves[cIdx][pt] = float32(f)
				ctx.file.HasCurve[cIdx] = true
			}
		}
	}
}

func handleCurveIndex(ctx *ParseContext, value []byte) {
	n, ok := parseIntBytes(value)
	if !ok || n < 0 || n >= 16 {
		ctx.badValue()
		return
	}
	if ctx.level == levelCurve {
		ctx.file.ActiveCurve = n
		ctx.file.HasCurve[n] = true
	} else {
		ctx.target().CurveIndex = n
	}
}

func handleSample(ctx *ParseContext, value []byte) {
	path := SanitizePath(string(value))
	if path == "" {
		ctx.badValue()
		return
	}
	if ctx.defaultPath != "" && !filepath.IsAbs(filepath.FromSlash(path)) {
		path = ctx.defaultPath + path
	}

	path = slashClean(path)
	switch {
	case ctx.inRegion && ctx.cur.SamplePath != "":
		ctx.flushRegion()
		ctx.cur = ctx.group
		ctx.inRegion = true
	case !ctx.inRegion:
		ctx.cur = ctx.group
		ctx.inRegion = true
		ctx.level = levelRegion
	}
	ctx.cur.SamplePath = path
}

func handleKey(ctx *ParseContext, value []byte) {
	n, ok := parseKeyBytes(value)
	if !ok || n < 0 || n > 127 {
		ctx.badValue()
		return
	}
	r := ctx.target()
	r.LoKey, r.HiKey, r.PitchKeyCenter = n, n, n
}

func handlePan(ctx *ParseContext, value []byte) {
	f, ok := parseFloatBytes(value)
	if !ok {
		ctx.badValue()
		return
	}
	ctx.target().Pan = float32(clampF(f/100, -1, 1))
}

func handleDefaultPath(ctx *ParseContext, value []byte) {
	p := SanitizePath(string(value))
	if p != "" && !strings.HasSuffix(p, "/") {
		p += "/"
	}
	ctx.defaultPath = p
}

func handleComment(*ParseContext, []byte) {}

func ensureAmp(r *Region)   { r.ensureAmpEG() }
func ensurePitch(r *Region) { r.ensurePitchEG() }
func ensureFil(r *Region)   { r.ensureFilEG() }

func keyField(sel func(*Region) *int) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		n, ok := parseKeyBytes(value)
		if !ok || n < 0 || n > 127 {
			ctx.badValue()
			return
		}
		*sel(ctx.target()) = n
	}
}

func intField(sel func(*Region) *int) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		n, ok := parseIntBytes(value)
		if !ok {
			ctx.badValue()
			return
		}
		*sel(ctx.target()) = n
	}
}

func float32Field(sel func(*Region) *float32) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		f, ok := parseFloatBytes(value)
		if !ok {
			ctx.badValue()
			return
		}
		*sel(ctx.target()) = float32(f)
	}
}

func lowerStringField(sel func(*Region) *string) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		*sel(ctx.target()) = strings.ToLower(strings.TrimSpace(string(value)))
	}
}

func rawStringField(sel func(*Region) *string) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		*sel(ctx.target()) = strings.TrimSpace(string(value))
	}
}

func egTimeField(ensure func(*Region), sel func(*Region) *float32) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		f, ok := parseFloatBytes(value)
		if !ok || f < 0 {
			ctx.badValue()
			return
		}
		r := ctx.target()
		ensure(r)
		*sel(r) = float32(f)
	}
}

func egSignedField(ensure func(*Region), sel func(*Region) *float32) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		f, ok := parseFloatBytes(value)
		if !ok {
			ctx.badValue()
			return
		}
		r := ctx.target()
		ensure(r)
		*sel(r) = float32(f)
	}
}

func seqField(sel func(*Region) *int) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		n, ok := parseIntBytes(value)
		if !ok || n < 1 {
			ctx.badValue()
			return
		}
		*sel(ctx.target()) = n
	}
}

func lfoField(idx int, sel func(*LFOParams) *float32) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		f, ok := parseFloatBytes(value)
		if !ok {
			ctx.badValue()
			return
		}
		*sel(&ctx.target().LFO[idx]) = float32(f)
	}
}

func lfoIntField(idx int, sel func(*LFOParams) *int) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		n, ok := parseIntBytes(value)
		if !ok {
			ctx.badValue()
			return
		}
		*sel(&ctx.target().LFO[idx]) = n
	}
}

func eqField(band int, sel func(*EQBand) *float32) OpcodeHandler {
	return func(ctx *ParseContext, value []byte) {
		f, ok := parseFloatBytes(value)
		if !ok {
			ctx.badValue()
			return
		}
		*sel(&ctx.target().EQ[band]) = float32(f)
	}
}

func parseKeyBytes(b []byte) (int, bool) {
	b = bytes.TrimSpace(b)
	if len(b) == 0 {
		return 0, false
	}
	if n, ok := parseIntBytes(b); ok {
		return n, true
	}
	return ParsePitch(b)
}

func parseIntBytes(b []byte) (int, bool) {
	b = bytes.TrimSpace(b)
	i, neg := 0, false
	if len(b) > 0 && (b[0] == '+' || b[0] == '-') {
		neg = b[0] == '-'
		i++
	}
	if i >= len(b) {
		return 0, false
	}
	n := 0
	for ; i < len(b); i++ {
		c := b[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
		if n > 1<<30 {
			return 0, false
		}
	}
	if neg {
		n = -n
	}
	return n, true
}

func parseFloatBytes(b []byte) (float64, bool) {
	f, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func slashClean(p string) string {
	if p == "" {
		return p
	}
	leading := strings.HasPrefix(p, "/")
	parts := strings.Split(p, "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		switch part {
		case "", ".":
			continue
		case "..":
			if len(out) > 0 && out[len(out)-1] != ".." {
				out = out[:len(out)-1]
				continue
			}
			out = append(out, part)
		default:
			out = append(out, part)
		}
	}
	cleaned := strings.Join(out, "/")
	if leading {
		cleaned = "/" + cleaned
	}
	if cleaned == "" {
		return "."
	}
	return cleaned
}

func clampF(v, lo, hi float64) float64 {
	switch {
	case v < lo || v != v:
		return lo
	case v > hi:
		return hi
	}
	return v
}

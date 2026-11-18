package synth

import (
	"strings"
)

var synthPresets = map[string]map[string]float32{
	"808_sub_bass": {
		"synth_mode": 0, "waveform1": 3, "waveform2": 3,
		"cutoff": 250, "resonance": 0.2, "attack": 0.005,
		"decay": 0.8, "sustain": 0.2, "release": 0.6,
		"distortion_mode": 1, "distortion_drive": 1.5, "distortion_mix": 0.2,
	},
	"moog_acid_303": {
		"synth_mode": 0, "filter_type": 3, "waveform1": 0, "waveform2": 1,
		"cutoff": 800, "resonance": 0.85, "filter_env_depth": 4.5,
		"filter_decay": 0.25, "filter_sustain": 0.05,
		"attack": 0.005, "decay": 0.3, "sustain": 0.4, "release": 0.1,
		"distortion_mode": 0, "distortion_drive": 3.0, "distortion_mix": 0.4,
	},
	"reese_bass": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 0,
		"detune": 0.4, "cutoff": 650, "resonance": 0.3,
		"unison_voices": 3, "unison_detune": 0.2, "unison_spread": 0.6,
		"attack": 0.02, "decay": 0.5, "sustain": 0.8, "release": 0.3,
		"glide": 0.05,
	},
	"slap_bass": {
		"synth_mode": 2, "pluck_damping": 0.4, "pluck_brightness": 4500,
		"pluck_decay": 0.95, "attack": 0.002, "decay": 0.4,
		"sustain": 0.2, "release": 0.15, "cutoff": 3500,
	},
	"finger_bass": {
		"synth_mode": 0, "waveform1": 2, "waveform2": 0,
		"cutoff": 500, "resonance": 0.2, "attack": 0.01,
		"decay": 0.6, "sustain": 0.5, "release": 0.2,
		"distortion_mode": 1, "distortion_drive": 1.8, "distortion_mix": 0.15,
	},
	"sub_drop": {
		"synth_mode": 0, "waveform1": 3, "waveform2": 3,
		"cutoff": 200, "attack": 0.001, "decay": 1.2,
		"sustain": 0.0, "release": 0.5, "pitch_bend": -12.0,
	},
	"hyper_saw_lead": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 0,
		"unison_voices": 7, "unison_detune": 0.35, "unison_spread": 0.8,
		"cutoff": 12000, "resonance": 0.2, "attack": 0.01,
		"decay": 0.5, "sustain": 0.7, "release": 0.3,
	},
	"sync_lead": {
		"synth_mode": 0, "waveform1": 1, "waveform2": 0,
		"pulse_width": 0.3, "detune": 7.0, "cutoff": 5000,
		"resonance": 0.6, "filter_env_depth": 3.0, "attack": 0.005,
		"decay": 0.4, "sustain": 0.6, "release": 0.2,
	},
	"analog_pluck": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 1,
		"cutoff": 1500, "filter_env_depth": 5.0, "filter_decay": 0.18,
		"filter_sustain": 0.0, "attack": 0.002, "decay": 0.3,
		"sustain": 0.1, "release": 0.15,
	},
	"chiptune_square": {
		"synth_mode": 0, "waveform1": 1, "waveform2": 1,
		"pulse_width": 0.5, "cutoff": 18000, "attack": 0.001,
		"decay": 0.05, "sustain": 1.0, "release": 0.01,
	},
	"supersaw_euphoria": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 0,
		"unison_voices": 7, "unison_detune": 0.45, "unison_spread": 1.0,
		"cutoff": 9000, "attack": 0.02, "decay": 0.6,
		"sustain": 0.8, "release": 0.4,
	},
	"poly_brass_lead": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 0,
		"detune": 0.15, "cutoff": 2800, "filter_attack": 0.06,
		"filter_decay": 0.5, "filter_sustain": 0.6, "filter_env_depth": 3.0,
		"attack": 0.05, "decay": 0.6, "sustain": 0.8, "release": 0.3,
	},
	"juno_chorus_pad": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 1,
		"pulse_width": 0.5, "detune": 0.1, "unison_voices": 4,
		"unison_detune": 0.15, "unison_spread": 0.9, "cutoff": 3200,
		"resonance": 0.25, "attack": 0.4, "decay": 1.2,
		"sustain": 0.7, "release": 1.5,
	},
	"dark_ambient_drone": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 2,
		"detune": -12.0, "cutoff": 900, "resonance": 0.4,
		"lfo_rate": 0.2, "lfo_filter_depth": 2.0, "attack": 1.5,
		"decay": 2.0, "sustain": 0.9, "release": 3.0,
	},
	"warm_analog_strings": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 0,
		"detune": 0.2, "unison_voices": 5, "unison_detune": 0.25,
		"unison_spread": 0.85, "cutoff": 4500, "attack": 0.3,
		"decay": 1.0, "sustain": 0.85, "release": 1.2,
	},
	"shimmer_pad": {
		"synth_mode": 0, "waveform1": 3, "waveform2": 0,
		"detune": 12.0, "unison_voices": 4, "cutoff": 6500,
		"attack": 0.6, "decay": 1.5, "sustain": 0.75, "release": 2.5,
	},
	"celestial_choir": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 2,
		"cutoff": 2200, "resonance": 0.5, "attack": 0.5,
		"decay": 1.0, "sustain": 0.8, "release": 1.8,
	},
	"rhodes_mk2": {
		"synth_mode": 1, "fm_ratio": 1.0, "fm_depth": 1.8,
		"fm_attack": 0.005, "fm_decay": 0.8, "fm_sustain": 0.3,
		"fm_release": 0.4, "attack": 0.005, "decay": 1.2,
		"sustain": 0.4, "release": 0.5, "cutoff": 6000,
		"lfo_rate": 4.5, "lfo_amp_depth": 0.15,
	},
	"wurlitzer": {
		"synth_mode": 1, "fm_ratio": 2.0, "fm_depth": 2.2,
		"attack": 0.005, "decay": 0.9, "sustain": 0.35, "release": 0.3,
		"cutoff": 5000, "distortion_drive": 1.8, "distortion_mix": 0.2,
	},
	"dx7_epiano": {
		"synth_mode": 1, "fm_ratio": 14.0, "fm_depth": 3.5,
		"fm_decay": 0.6, "fm_sustain": 0.1, "attack": 0.002,
		"decay": 1.5, "sustain": 0.3, "release": 0.6, "cutoff": 8500,
	},
	"grand_piano_sfz": {
		"synth_mode": 0, "waveform1": 2, "waveform2": 1,
		"pulse_width": 0.5, "cutoff": 7000, "attack": 0.002,
		"decay": 1.8, "sustain": 0.3, "release": 0.6,
	},
	"clavinet_d6": {
		"synth_mode": 0, "waveform1": 1, "pulse_width": 0.2,
		"cutoff": 3500, "resonance": 0.5, "filter_env_depth": 4.0,
		"filter_decay": 0.15, "filter_sustain": 0.1, "attack": 0.001,
		"decay": 0.25, "sustain": 0.2, "release": 0.08,
	},
	"vibraphone": {
		"synth_mode": 1, "fm_ratio": 3.0, "fm_depth": 0.8,
		"attack": 0.002, "decay": 2.5, "sustain": 0.4, "release": 1.2,
		"lfo_rate": 5.0, "lfo_amp_depth": 0.2,
	},
	"tr808_kit": {
		"synth_mode": 0, "is_drum_kit": 1, "drum_mode": 1, "waveform1": 3, "waveform2": 3,
		"cutoff": 3000, "attack": 0.001, "decay": 0.45,
		"sustain": 0.0, "release": 0.2, "pitch_drop": 18.0,
	},
	"tr909_kit": {
		"synth_mode": 0, "is_drum_kit": 1, "drum_mode": 2, "waveform1": 3, "waveform2": 1,
		"cutoff": 4000, "attack": 0.001, "decay": 0.35,
		"sustain": 0.0, "release": 0.15, "pitch_drop": 18.0, "distortion_mode": 2,
		"distortion_drive": 1.5, "distortion_mix": 0.2,
	},
	"acoustic_studio_kit": {
		"synth_mode": 2, "pluck_damping": 0.6, "pluck_brightness": 6000,
		"pluck_decay": 0.9, "attack": 0.001, "decay": 0.4,
		"sustain": 0.0, "release": 0.2,
	},
	"industrial_glitch_kit": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 1,
		"cutoff": 5500, "distortion_mode": 3, "distortion_drive": 4.5,
		"distortion_mix": 0.6, "attack": 0.001, "decay": 0.25,
		"sustain": 0.0, "release": 0.1,
	},
	"lofi_vinyl_kit": {
		"synth_mode": 0, "waveform1": 3, "waveform2": 2,
		"cutoff": 3500, "attack": 0.005, "decay": 0.35,
		"sustain": 0.0, "release": 0.15, "distortion_mode": 1,
		"distortion_drive": 2.0, "distortion_mix": 0.25,
	},
	"riser_sweep": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 0,
		"cutoff": 8000, "filter_env_depth": 6.0, "filter_attack": 2.0,
		"attack": 2.0, "decay": 0.5, "sustain": 1.0, "release": 0.5,
	},
	"white_noise_drop": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 0,
		"cutoff": 2000, "resonance": 0.7, "attack": 0.005,
		"decay": 1.5, "sustain": 0.0, "release": 0.5,
	},
	"laser_zap": {
		"synth_mode": 0, "waveform1": 1, "waveform2": 1,
		"pulse_width": 0.5, "cutoff": 12000, "attack": 0.001,
		"decay": 0.12, "sustain": 0.0, "release": 0.05,
		"pitch_bend": -24.0,
	},
	"tape_stop": {
		"synth_mode": 0, "waveform1": 0, "waveform2": 1,
		"cutoff": 4000, "attack": 0.01, "decay": 0.8,
		"sustain": 0.2, "release": 0.4, "pitch_bend": -18.0,
	},
	"sub_boom": {
		"synth_mode": 0, "waveform1": 3, "waveform2": 3,
		"cutoff": 120, "attack": 0.002, "decay": 2.5,
		"sustain": 0.0, "release": 1.0,
	},
	"vinyl_crackle_fx": {
		"synth_mode": 0, "waveform1": 1, "waveform2": 0,
		"cutoff": 6000, "attack": 0.01, "decay": 1.0,
		"sustain": 0.8, "release": 0.5,
	},
}

func GetPresetParameters(name string) (map[string]float32, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	params, ok := synthPresets[key]
	if !ok {
		return nil, false
	}
	cp := make(map[string]float32, len(params))
	for k, v := range params {
		cp[k] = v
	}
	return cp, true
}

func PresetNames() []string {
	names := make([]string, 0, len(synthPresets))
	for k := range synthPresets {
		names = append(names, k)
	}
	return names
}

func (s *Synth) ApplyPreset(name string) bool {
	params, ok := GetPresetParameters(name)
	if !ok {
		return false
	}
	s.SetParameters(params)
	return true
}

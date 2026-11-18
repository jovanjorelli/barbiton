package dsp

import "testing"

func BenchmarkSine1024(b *testing.B) {
	osc := NewSine()
	osc.SetFrequency(440, 48000)
	buf := make([]float32, 1024)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		osc.Fill(buf)
	}
}

func BenchmarkBiquad1024(b *testing.B) {
	f := NewBiquadGain(Peaking, 1000, 1, 3, 48000)
	buf := make([]float32, 1024)
	for i := range buf {
		buf[i] = float32(i%64) / 64
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		f.ProcessInPlace(buf)
	}
}

func BenchmarkLimiterProcess(b *testing.B) {
	lim := NewLimiter(48000)
	buf := make([]float32, 1024*2)
	for i := range buf {
		buf[i] = float32(i%19) / 19
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		lim.ProcessInterleaved(buf)
	}
}

func BenchmarkReverbProcess(b *testing.B) {
	rev := NewReverb(48000, ReverbParams{RoomSize: 0.7, Damping: 0.5, Wet: 0.3})
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		rev.ProcessFrameWet(0.5, 0.5)
	}
}

func BenchmarkEnvelopeNextDecay(b *testing.B) {
	e := NewEnvelope(0.001, 1000.0, 0.0, 1000.0)
	e.Trigger()
	dt := 1.0 / 48000.0
	e.Next(0.002)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		e.Next(dt)
	}
}

func BenchmarkEnvelopeNextRelease(b *testing.B) {
	e := NewEnvelope(0.001, 0.001, 0.5, 1000.0)
	e.Trigger()
	e.Next(0.01)
	e.Release()
	dt := 1.0 / 48000.0
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		e.Next(dt)
	}
}

func BenchmarkEnvelopeFill(b *testing.B) {
	e := NewEnvelope(0.01, 0.1, 0.5, 0.1)
	e.Trigger()
	dt := 1.0 / 48000.0
	buf := make([]float32, 1024)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		e.Fill(buf, dt)
	}
}

func BenchmarkMix(b *testing.B) {
	dst := NewStereoBuffer(1024)
	dst.SetLen(1024)
	src := NewStereoBuffer(1024)
	src.SetLen(1024)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		dst.Mix(src)
	}
}

func BenchmarkMixGain(b *testing.B) {
	dst := NewStereoBuffer(1024)
	dst.SetLen(1024)
	src := NewStereoBuffer(1024)
	src.SetLen(1024)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		dst.MixGain(src, 0.5)
	}
}

func BenchmarkFilter(b *testing.B) {
	f := NewBiquadGain(Peaking, 1000, 1, 3, 48000)
	buf := make([]float32, 1024)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		f.ProcessInPlace(buf)
	}
}

func BenchmarkSpatializerProcess(b *testing.B) {
	sp := NewSpatializer(48000)
	sp.SetSourcePosition(45.0, 10.0, 1.5)
	in := make([]float32, 1024)
	outL := make([]float32, 1024)
	outR := make([]float32, 1024)
	for i := range in {
		in[i] = 0.5
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sp.Process(in, outL, outR)
	}
}

func BenchmarkDynamicEQProcess(b *testing.B) {
	eq := NewDynamicEQ(48000)
	eq.SetHarshnessTamer(true, 0.7)
	inL := make([]float32, 1024)
	inR := make([]float32, 1024)
	outL := make([]float32, 1024)
	outR := make([]float32, 1024)
	for i := range inL {
		inL[i] = 0.5
		inR[i] = 0.5
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		eq.ProcessStereo(inL, inR, outL, outR)
	}
}

func BenchmarkVocoderProcess(b *testing.B) {
	voc := NewVocoder(48000)
	mod := make([]float32, 1024)
	car := make([]float32, 1024)
	out := make([]float32, 1024)
	for i := range mod {
		mod[i] = 0.5
		car[i] = 0.8
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		voc.Process(mod, car, out)
	}
}

func BenchmarkTimeStretcherProcess(b *testing.B) {
	ts := NewTimeStretcher(48000)
	ts.SetTempo(1.2)
	inL := make([]float32, 512)
	inR := make([]float32, 512)
	outL := make([]float32, 512)
	outR := make([]float32, 512)
	for i := range inL {
		inL[i] = 0.5
		inR[i] = 0.5
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		ts.ProcessStereo(inL, inR, outL, outR)
	}
}

func BenchmarkWDFPedalProcess(b *testing.B) {
	p := NewWDFPedal(48000)
	bufL := make([]float32, 1024)
	bufR := make([]float32, 1024)
	for i := range bufL {
		bufL[i] = 0.5
		bufR[i] = 0.5
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p.ProcessStereo(bufL, bufR)
	}
}

func BenchmarkWDFTubeStageProcess(b *testing.B) {
	ts := NewWDFTubeStage(48000)
	bufL := make([]float32, 1024)
	bufR := make([]float32, 1024)
	for i := range bufL {
		bufL[i] = 0.5
		bufR[i] = 0.5
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		ts.ProcessStereo(bufL, bufR)
	}
}

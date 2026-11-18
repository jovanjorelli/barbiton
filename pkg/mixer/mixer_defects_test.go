package mixer

import (
	"testing"

	"barbiton/pkg/dsp"
)

type defect7Instrument struct{}

func (d *defect7Instrument) NoteOn(pitch int, velocity float32)      {}
func (d *defect7Instrument) NoteOff(pitch int)                       {}
func (d *defect7Instrument) SetParameters(params map[string]float32) {}
func (d *defect7Instrument) Process(buf *dsp.Buffer, deltaTime float64) {
	for i := range buf.Left {
		buf.Left[i] = 0.5
		buf.Right[i] = 0.5
	}
}

func TestDefect7ConvolutionReverbRoom0NoDoubling(t *testing.T) {
	sr := 48000
	mDry := New(sr, 1, 256)
	mDry.SetReverbWet(0.0)
	trDry := mDry.AddTrack(&defect7Instrument{}, 0, 1.0)
	if trDry < 0 {
		t.Fatal("failed to add track")
	}
	mDry.Process(256)
	dryRef := make([]float32, len(mDry.Master()))
	copy(dryRef, mDry.Master())

	mConv := New(sr, 1, 256)
	mConv.SetReverbWet(1.0)
	trConv := mConv.AddTrack(&defect7Instrument{}, 0, 1.0)
	if trConv < 0 {
		t.Fatal("failed to add track")
	}
	mConv.SetSend(trConv, 1.0)

	zeroIR := make([]float32, 64)
	mConv.SetConvolutionIR(zeroIR, zeroIR)
	mConv.SetConvolutionEnabled(true)

	if !mConv.ConvolutionEnabled() {
		t.Fatal("expected convolution to be enabled")
	}

	for step := 0; step < 16; step++ {
		mConv.Process(256)
	}

	masterConv := mConv.Master()
	var convEnergy float64
	for i := 0; i < len(masterConv); i++ {
		wet := float64(masterConv[i] - dryRef[i])
		convEnergy += wet * wet
	}
	if convEnergy != 0 {
		t.Fatalf("expected zero wet reverb with zero IR when room 0 algorithmic reverb is bypassed, got %v", convEnergy)
	}

	mAlgo := New(sr, 1, 256)
	mAlgo.SetReverbWet(1.0)
	trAlgo := mAlgo.AddTrack(&defect7Instrument{}, 0, 1.0)
	if trAlgo < 0 {
		t.Fatal("failed to add track")
	}
	mAlgo.SetSend(trAlgo, 1.0)
	mAlgo.SetConvolutionEnabled(false)

	for step := 0; step < 16; step++ {
		mAlgo.Process(256)
	}

	masterAlgo := mAlgo.Master()
	var algoWetEnergy float64
	for i := 0; i < len(masterAlgo); i++ {
		wet := float64(masterAlgo[i] - dryRef[i])
		algoWetEnergy += wet * wet
	}
	if algoWetEnergy <= 1e-4 {
		t.Fatalf("expected significant wet energy when algorithmic reverb processes room 0, got %v", algoWetEnergy)
	}
}

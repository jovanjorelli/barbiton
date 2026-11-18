package synth

import (
	"barbiton/pkg/dsp"
)

func (s *Synth) processFM(buffer *dsp.Buffer, deltaTime float64) {
	prevMode := s.synthMode
	s.synthMode = 1
	s.Process(buffer, deltaTime)
	s.synthMode = prevMode
}

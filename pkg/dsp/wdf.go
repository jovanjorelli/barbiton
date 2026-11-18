package dsp

import (
	"math"
)

func WrightOmega(z float64) float64 {
	if math.IsNaN(z) {
		return 0
	}
	if math.IsInf(z, -1) || z < -100.0 {
		return math.Exp(z)
	}
	if math.IsInf(z, 1) {
		return z
	}

	var w float64
	if z > 1.5 {
		lnz := math.Log(z)
		w = z - lnz + lnz/z
	} else if z < -1.5 {
		w = math.Exp(z)
	} else {
		w = 1.0 + 0.5*z
	}
	if w < 1e-25 {
		w = 1e-25
	}

	for i := 0; i < 3; i++ {
		lnw := math.Log(w)
		r := w + lnw - z
		denom := 1.0 + 1.0/w
		step := r / (denom + r/(2.0*w*(1.0+w)))
		w -= step
		if w < 1e-25 {
			w = 1e-25
		}
	}
	return w
}

func LambertW(x float64) float64 {
	if math.IsNaN(x) {
		return 0
	}
	if x < -0.36787944117144233 {
		return -1.0
	}
	if math.Abs(x) < 1e-25 {
		return x
	}
	if x > 0 {
		return WrightOmega(math.Log(x))
	}

	w := x
	for i := 0; i < 3; i++ {
		ew := math.Exp(w)
		wew := w * ew
		f := wew - x
		fPrime := ew * (w + 1.0)
		denom := fPrime - ((w+2.0)*f)/(2.0*(w+1.0))
		if math.Abs(denom) < 1e-25 {
			break
		}
		w -= f / denom
	}
	return w
}

type WDFResistor struct {
	R float64
}

func (r *WDFResistor) Prepare(resistance float64) {
	if resistance < 1e-6 {
		resistance = 1e-6
	}
	r.R = resistance
}

func (r *WDFResistor) Incident(a float64) {}

func (r *WDFResistor) Reflected() float64 {
	return 0
}

type WDFCapacitor struct {
	C     float64
	R     float64
	state float64
}

func (c *WDFCapacitor) Prepare(capacitance, sampleRate float64) {
	if capacitance < 1e-15 {
		capacitance = 1e-15
	}
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	c.C = capacitance
	c.R = 1.0 / (2.0 * capacitance * sampleRate)
	c.state = 0
}

func (c *WDFCapacitor) Reset() {
	c.state = 0
}

func (c *WDFCapacitor) Incident(a float64) {
	if math.Abs(a) < 1e-25 || math.IsNaN(a) || math.IsInf(a, 0) {
		c.state = 0
		return
	}
	c.state = a
}

func (c *WDFCapacitor) Reflected() float64 {
	return c.state
}

type WDFInductor struct {
	L     float64
	R     float64
	state float64
}

func (l *WDFInductor) Prepare(inductance, sampleRate float64) {
	if inductance < 1e-12 {
		inductance = 1e-12
	}
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	l.L = inductance
	l.R = 2.0 * inductance * sampleRate
	l.state = 0
}

func (l *WDFInductor) Reset() {
	l.state = 0
}

func (l *WDFInductor) Incident(a float64) {
	if math.Abs(a) < 1e-25 || math.IsNaN(a) || math.IsInf(a, 0) {
		l.state = 0
		return
	}
	l.state = a
}

func (l *WDFInductor) Reflected() float64 {
	return -l.state
}

type WDFVoltageSource struct {
	Vs float64
	R  float64
}

func (v *WDFVoltageSource) Prepare(resistance float64) {
	if resistance < 1e-6 {
		resistance = 1e-6
	}
	v.R = resistance
}

func (v *WDFVoltageSource) SetVoltage(voltage float64) {
	if math.Abs(voltage) < 1e-25 || math.IsNaN(voltage) || math.IsInf(voltage, 0) {
		v.Vs = 0
		return
	}
	v.Vs = voltage
}

func (v *WDFVoltageSource) Incident(a float64) {}

func (v *WDFVoltageSource) Reflected() float64 {
	return v.Vs
}

type WDFSeriesAdapter struct {
	R1, R2, R3     float64
	gamma1, gamma2 float64
	a1, a2, a3     float64
}

func (s *WDFSeriesAdapter) Prepare(r1, r2 float64) {
	if r1 < 1e-6 {
		r1 = 1e-6
	}
	if r2 < 1e-6 {
		r2 = 1e-6
	}
	s.R1 = r1
	s.R2 = r2
	s.R3 = r1 + r2
	s.gamma1 = r1 / s.R3
	s.gamma2 = r2 / s.R3
}

func (s *WDFSeriesAdapter) Up(a1, a2 float64) float64 {
	s.a1 = a1
	s.a2 = a2
	return -(a1 + a2)
}

func (s *WDFSeriesAdapter) Down(a3 float64) (float64, float64) {
	s.a3 = a3
	aSum := s.a1 + s.a2 + a3
	b1 := s.a1 - s.gamma1*aSum
	b2 := s.a2 - s.gamma2*aSum
	return b1, b2
}

type WDFParallelAdapter struct {
	R1, R2, R3 float64
	gamma1     float64
	a1, a2, a3 float64
	b3         float64
}

func (p *WDFParallelAdapter) Prepare(r1, r2 float64) {
	if r1 < 1e-6 {
		r1 = 1e-6
	}
	if r2 < 1e-6 {
		r2 = 1e-6
	}
	p.R1 = r1
	p.R2 = r2
	p.R3 = (r1 * r2) / (r1 + r2)
	p.gamma1 = r2 / (r1 + r2)
}

func (p *WDFParallelAdapter) Up(a1, a2 float64) float64 {
	p.a1 = a1
	p.a2 = a2
	p.b3 = a1 + p.gamma1*(a2-a1)
	return p.b3
}

func (p *WDFParallelAdapter) Down(a3 float64) (float64, float64) {
	p.a3 = a3
	b1 := p.b3 + a3 - p.a1
	b2 := p.b3 + a3 - p.a2
	return b1, b2
}

type WDFDiodePair struct {
	Is float64
	Vt float64
}

func DefaultWDFDiodePair() WDFDiodePair {
	return WDFDiodePair{
		Is: 2.52e-9,
		Vt: 0.025852,
	}
}

func (dp *WDFDiodePair) Reflect(a float64, R float64) float64 {
	if math.Abs(a) < 1e-25 || math.IsNaN(a) || math.IsInf(a, 0) {
		return 0
	}
	if R < 1e-6 {
		R = 1e-6
	}
	sign := 1.0
	absA := a
	if absA < 0 {
		sign = -1.0
		absA = -absA
	}

	twoRIs := 2.0 * R * dp.Is
	z := math.Log(twoRIs/dp.Vt) + (absA+twoRIs)/dp.Vt
	w := WrightOmega(z)
	b := absA + twoRIs - 2.0*dp.Vt*w
	if math.IsNaN(b) || math.IsInf(b, 0) {
		return 0
	}
	return sign * b
}

type WDFTubeTriode struct {
	Mu  float64
	Kp  float64
	Kvb float64
	Kg  float64
	Xk  float64
	Rg  float64
}

func DefaultWDFTubeTriode() WDFTubeTriode {
	return WDFTubeTriode{
		Mu:  100.0,
		Kp:  600.0,
		Kvb: 300.0,
		Kg:  1060.0,
		Xk:  1.4,
		Rg:  2000.0,
	}
}

func (tt *WDFTubeTriode) Reflect(aCathode, aPlate, rCathode, rPlate float64) (float64, float64) {
	if math.IsNaN(aCathode) || math.IsInf(aCathode, 0) {
		aCathode = 0
	}
	if math.IsNaN(aPlate) || math.IsInf(aPlate, 0) {
		aPlate = 0
	}
	if rCathode < 1.0 {
		rCathode = 1.0
	}
	if rPlate < 1.0 {
		rPlate = 1.0
	}

	vk := aCathode * 0.5
	vp := aPlate * 0.5
	vgk := -vk
	vpk := vp - vk
	if vpk < 0 {
		vpk = 0
	}

	var ig float64
	if vgk > 0 {
		ig = math.Pow(vgk, 1.5) / tt.Rg
	}

	var ip float64
	denom := math.Sqrt(tt.Kvb + vpk*vpk)
	if denom > 1e-6 {
		arg := tt.Kp * (1.0/tt.Mu + vgk/denom)
		if arg > -40.0 {
			var e1 float64
			if arg > 40.0 {
				e1 = (vpk / tt.Kp) * arg
			} else {
				e1 = (vpk / tt.Kp) * math.Log(1.0+math.Exp(arg))
			}
			if e1 > 0 {
				ip = math.Pow(e1, tt.Xk) / tt.Kg
			}
		}
	}

	bCathode := aCathode + 2.0*rCathode*(ip+ig)
	bPlate := aPlate - 2.0*rPlate*ip

	if math.IsNaN(bCathode) || math.IsInf(bCathode, 0) {
		bCathode = 0
	}
	if math.IsNaN(bPlate) || math.IsInf(bPlate, 0) {
		bPlate = 0
	}
	return bCathode, bPlate
}

type WDFTubeStage struct {
	sampleRate float64
	triode     WDFTubeTriode
	cCathode   WDFCapacitor
	rCathode   float64
	rPlate     float64
	vBPlus     float64
	drive      float64
	dcBlockX   float64
	dcBlockY   float64
}

func NewWDFTubeStage(sampleRate float64) *WDFTubeStage {
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	ts := &WDFTubeStage{
		sampleRate: sampleRate,
		triode:     DefaultWDFTubeTriode(),
		rCathode:   1500.0,
		rPlate:     100000.0,
		vBPlus:     250.0,
		drive:      1.0,
	}
	ts.cCathode.Prepare(22e-6, sampleRate)
	ts.prime()
	return ts
}

func (ts *WDFTubeStage) prime() {
	aCathode := ts.cCathode.Reflected()
	aPlate := ts.vBPlus
	_, bPlate := ts.triode.Reflect(aCathode, aPlate, ts.rCathode, ts.rPlate)
	vOut := 0.5 * (aPlate + bPlate)
	ts.dcBlockX = vOut
	ts.dcBlockY = 0
}

func (ts *WDFTubeStage) SetDrive(drive float64) {
	if drive < 0.1 {
		drive = 0.1
	} else if drive > 50.0 {
		drive = 50.0
	}
	ts.drive = drive
}

func (ts *WDFTubeStage) Reset() {
	ts.cCathode.Reset()
	ts.dcBlockX = 0
	ts.dcBlockY = 0
	ts.prime()
}

func (ts *WDFTubeStage) Process(in float32) float32 {
	if math.Abs(float64(in)) < 1e-25 || math.IsNaN(float64(in)) || math.IsInf(float64(in), 0) {
		in = 0
	}
	vGrid := float64(in) * ts.drive * 2.0
	aCathode := ts.cCathode.Reflected()
	aPlate := ts.vBPlus

	bCathode, bPlate := ts.triode.Reflect(aCathode-vGrid, aPlate, ts.rCathode, ts.rPlate)
	ts.cCathode.Incident(bCathode + vGrid)

	vOut := 0.5 * (aPlate + bPlate)
	y := vOut - ts.dcBlockX + 0.995*ts.dcBlockY
	if math.Abs(y) < 1e-25 || math.IsNaN(y) || math.IsInf(y, 0) {
		y = 0
	}
	ts.dcBlockX = vOut
	ts.dcBlockY = y

	res := float32(y * 0.05)
	if math.IsNaN(float64(res)) || math.IsInf(float64(res), 0) {
		return 0
	}
	if res > 10.0 {
		res = 10.0
	} else if res < -10.0 {
		res = -10.0
	}
	if math.Abs(float64(res)) < 1e-25 {
		return 0
	}
	return res
}

func (ts *WDFTubeStage) ProcessStereo(left, right []float32) {
	n := len(left)
	if len(right) < n {
		n = len(right)
	}
	if n == 0 {
		return
	}
	_ = left[n-1]
	_ = right[n-1]
	for i := 0; i < n; i++ {
		left[i] = ts.Process(left[i])
		right[i] = ts.Process(right[i])
	}
}

type WDFPedal struct {
	sampleRate float64
	drive      float32
	tone       float32

	vs      WDFVoltageSource
	cIn     WDFCapacitor
	rDrive  WDFResistor
	serIn   WDFSeriesAdapter
	diodes  WDFDiodePair
	cTone   WDFCapacitor
	parTone WDFParallelAdapter
	toneYL  float64
}

func NewWDFPedal(sampleRate float64) *WDFPedal {
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	p := &WDFPedal{
		sampleRate: sampleRate,
		drive:      1.0,
		tone:       10000.0,
		diodes:     DefaultWDFDiodePair(),
	}
	p.rebuild()
	return p
}

func (p *WDFPedal) rebuild() {
	rIn := 10000.0
	p.vs.Prepare(rIn)
	p.cIn.Prepare(47e-9, p.sampleRate)
	drvVal := float64(p.drive)
	if drvVal < 0.1 {
		drvVal = 0.1
	}
	p.rDrive.Prepare(1000.0 + drvVal*22000.0)
	p.serIn.Prepare(p.vs.R+p.cIn.R, p.rDrive.R)

	cutoff := float64(p.tone)
	if cutoff < 200.0 {
		cutoff = 200.0
	} else if cutoff > p.sampleRate*0.48 {
		cutoff = p.sampleRate * 0.48
	}
	rTone := 1.0 / (2.0 * math.Pi * cutoff * 10e-9)
	p.cTone.Prepare(10e-9, p.sampleRate)
	p.parTone.Prepare(rTone, p.cTone.R)
}

func (p *WDFPedal) SetSampleRate(sampleRate float64) {
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	p.sampleRate = sampleRate
	p.rebuild()
}

func (p *WDFPedal) SetDrive(drive float32) {
	if drive < 0.1 {
		drive = 0.1
	} else if drive > 50.0 {
		drive = 50.0
	}
	p.drive = drive
	p.rebuild()
}

func (p *WDFPedal) SetTone(tone float32) {
	if tone < 0 {
		tone = 0
	}
	p.tone = tone
	p.rebuild()
}

func (p *WDFPedal) Reset() {
	p.cIn.Reset()
	p.cTone.Reset()
	p.toneYL = 0
}

func (p *WDFPedal) Process(in float32) float32 {
	if math.Abs(float64(in)) < 1e-25 || math.IsNaN(float64(in)) || math.IsInf(float64(in), 0) {
		in = 0
	}

	drvGain := float64(p.drive) * 4.0
	p.vs.SetVoltage(float64(in) * drvGain)

	aVs := p.vs.Reflected()
	aCin := p.cIn.Reflected()
	aBranch1 := -(aVs + aCin)
	aRdrive := p.rDrive.Reflected()

	aRoot := p.serIn.Up(aBranch1, aRdrive)
	bRoot := p.diodes.Reflect(aRoot, p.serIn.R3)
	bBranch1, _ := p.serIn.Down(bRoot)

	bVs := aVs - (p.vs.R/(p.vs.R+p.cIn.R))*(aVs+aCin-bBranch1)
	bCin := aCin - (p.cIn.R/(p.vs.R+p.cIn.R))*(aVs+aCin-bBranch1)
	p.cIn.Incident(bCin)
	_ = bVs

	vOut := 0.5 * (aRoot + bRoot)
	aCtone := p.cTone.Reflected()
	aToneRoot := p.parTone.Up(vOut, aCtone)
	bToneRoot := aToneRoot
	_, bCtone := p.parTone.Down(bToneRoot)
	p.cTone.Incident(bCtone)

	filteredV := 0.5 * (aCtone + bCtone)
	res := float32(filteredV * 0.8)
	if math.IsNaN(float64(res)) || math.IsInf(float64(res), 0) {
		return 0
	}
	if res > -1e-25 && res < 1e-25 {
		return 0
	}
	return res
}

func (p *WDFPedal) ProcessInterleaved(buffer []float32) {
	n := len(buffer)
	if n == 0 {
		return
	}
	_ = buffer[n-1]
	for i := 0; i < n; i++ {
		buffer[i] = p.Process(buffer[i])
	}
}

func (p *WDFPedal) ProcessStereo(left, right []float32) {
	n := len(left)
	if len(right) < n {
		n = len(right)
	}
	if n == 0 {
		return
	}
	_ = left[n-1]
	_ = right[n-1]
	for i := 0; i < n; i++ {
		left[i] = p.Process(left[i])
		right[i] = p.Process(right[i])
	}
}

type WDFLadderFilter struct {
	sampleRate float64
	cutoff     float64
	resonance  float64
	tempKelvin float64
	vt         float64

	s1, s2, s3, s4 float64
	g              float64
	feedback       float64
}

func NewWDFLadderFilter(sampleRate float64) *WDFLadderFilter {
	if sampleRate <= 0 {
		sampleRate = 48000
	}
	lf := &WDFLadderFilter{
		sampleRate: sampleRate,
		cutoff:     1000.0,
		resonance:  0.0,
		tempKelvin: 300.0,
	}
	lf.updateCoeffs()
	return lf
}

func (lf *WDFLadderFilter) updateCoeffs() {
	if lf.tempKelvin < 200.0 {
		lf.tempKelvin = 200.0
	} else if lf.tempKelvin > 400.0 {
		lf.tempKelvin = 400.0
	}
	kBoltz := 1.380649e-23
	qElem := 1.602176634e-19
	lf.vt = (kBoltz * lf.tempKelvin) / qElem

	fc := lf.cutoff
	if math.IsNaN(fc) || fc < 20.0 {
		fc = 20.0
	} else if fc > lf.sampleRate*0.48 {
		fc = lf.sampleRate * 0.48
	}

	w := math.Pi * fc / lf.sampleRate
	lf.g = math.Tan(w)

	r := lf.resonance
	if math.IsNaN(r) || r < 0 {
		r = 0
	} else if r > 1.0 {
		r = 1.0
	}
	lf.feedback = 4.0 * r * 0.99
}

func (lf *WDFLadderFilter) SetCutoff(cutoff float64) {
	lf.cutoff = cutoff
	lf.updateCoeffs()
}

func (lf *WDFLadderFilter) SetResonance(resonance float64) {
	lf.resonance = resonance
	lf.updateCoeffs()
}

func (lf *WDFLadderFilter) SetTemperature(tempKelvin float64) {
	lf.tempKelvin = tempKelvin
	lf.updateCoeffs()
}

func (lf *WDFLadderFilter) Reset() {
	lf.s1 = 0
	lf.s2 = 0
	lf.s3 = 0
	lf.s4 = 0
}

func (lf *WDFLadderFilter) Process(in float64) float64 {
	if math.Abs(in) < 1e-25 || math.IsNaN(in) || math.IsInf(in, 0) {
		in = 0
	}

	g := lf.g
	h := 1.0 / (1.0 + g)
	twoVt := 2.0 * lf.vt

	y4Est := (g*g*g*g*in + g*g*g*lf.s1 + g*g*lf.s2 + g*lf.s3 + lf.s4) / (1.0 + lf.feedback*g*g*g*g)
	diff := in - lf.feedback*y4Est
	u := math.Tanh(diff/twoVt) * twoVt

	v1 := (u - lf.s1) * g * h
	y1 := v1 + lf.s1
	lf.s1 = y1 + v1

	v2 := (y1 - lf.s2) * g * h
	y2 := v2 + lf.s2
	lf.s2 = y2 + v2

	v3 := (y2 - lf.s3) * g * h
	y3 := v3 + lf.s3
	lf.s3 = y3 + v3

	v4 := (y3 - lf.s4) * g * h
	y4 := v4 + lf.s4
	lf.s4 = y4 + v4

	if math.Abs(lf.s1) < 1e-25 {
		lf.s1 = 0
	}
	if math.Abs(lf.s2) < 1e-25 {
		lf.s2 = 0
	}
	if math.Abs(lf.s3) < 1e-25 {
		lf.s3 = 0
	}
	if math.Abs(lf.s4) < 1e-25 {
		lf.s4 = 0
	}

	if math.IsNaN(y4) || math.IsInf(y4, 0) {
		return 0
	}
	return y4
}

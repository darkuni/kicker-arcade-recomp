package board

// SampleRate is the default output rate; SetRate changes it.
const SampleRate = 48000

// The two SN76489As run from 1.536 MHz (SN 1) and 3.072 MHz (SN 2), each
// dividing by 16: SN 2 steps every 8 CPU cycles, SN 1 every 16. Their
// outputs are summed (the board feeds both to one amplifier), averaged down
// to the output rate and AC-coupled.
type sound struct {
	rate    int
	cyc     int     // CPU cycles not yet run on the chips
	odd     bool    // SN 1 steps on every other SN 2 step
	acc     float64 // output-rate phase, in SN 2 steps
	step    float64 // SN 2 steps per output sample
	sum     float64
	n       int
	s1      int32
	hp, hpX float64
	out     []float32
}

func (s *sound) setRate(r int) {
	s.rate = r
	s.step = float64(CPUHz) / 8 / float64(r)
}

// SetRate sets the output sample rate.
func (b *Board) SetRate(r int) { b.snd.setRate(r) }

func (s *sound) run(b *Board, cycles int) {
	s.cyc += cycles
	if s.cyc >= 64 {
		s.sync(b)
	}
}

func (s *sound) sync(b *Board) {
	for s.cyc >= 8 {
		s.cyc -= 8
		if s.odd = !s.odd; s.odd {
			s.s1 = b.SN[0].Tick()
		}
		v := float64(s.s1+b.SN[1].Tick()) / 65536
		s.sum += v
		s.n++
		s.acc++
		if s.acc >= s.step {
			s.acc -= s.step
			x := s.sum / float64(s.n)
			s.sum, s.n = 0, 0
			y := x - s.hpX + 0.9986*s.hp
			s.hpX, s.hp = x, y
			o := float32(y * 1.8)
			s.out = append(s.out, o, o)
		}
	}
}

// DrainSamples returns the stereo samples produced since the last call.
func (b *Board) DrainSamples() []float32 {
	b.snd.sync(b)
	s := b.snd.out
	b.snd.out = nil
	return s
}

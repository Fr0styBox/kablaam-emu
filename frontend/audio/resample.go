package audio

import "math"

// The resampler's kernel: a windowed sinc, a low-pass filter that is
// evaluated only at the instants an output sample needs.
const (
	// kernelHalfWidth is how many output samples the kernel reaches each
	// side of its centre. More is a sharper cut-off and costs more.
	kernelHalfWidth = 12
	// kernelCutoff is where the kernel starts to cut, as a fraction of the
	// output rate: 0.45 of 48 kHz is 21.6 kHz, leaving a band below the
	// output's Nyquist frequency (24 kHz) for the cut to fall in.
	kernelCutoff = 0.45
	// kernelSteps is how many table entries span one output sample. The
	// table is read with linear interpolation.
	kernelSteps = 256
)

// kernel is the right half of the kernel, h(0) to h(kernelHalfWidth), in
// steps of 1/kernelSteps output samples. The left half is its mirror image.
var kernel = func() []float64 {
	k := make([]float64, kernelHalfWidth*kernelSteps+2)
	for i := range k {
		x := float64(i) / kernelSteps // in output samples
		if x >= kernelHalfWidth {
			continue // outside the window: 0
		}
		s := 1.0
		if x != 0 {
			arg := 2 * math.Pi * kernelCutoff * x
			s = math.Sin(arg) / arg
		}
		// A Blackman window brings the kernel smoothly to 0 at its ends.
		w := x / kernelHalfWidth * math.Pi
		blackman := 0.42 + 0.5*math.Cos(w) + 0.08*math.Cos(2*w)
		k[i] = s * blackman
	}
	return k
}()

// Resampler converts a stream of samples from one rate to a lower one,
// filtering out what the lower rate can't hold, so that a tone above the new
// Nyquist frequency doesn't fold down into the audible band (aliasing).
//
// The ratio, input samples per output sample, can change between calls:
// rate control uses that to speed up or slow down the output slightly.
type Resampler struct {
	nominal float64
	ratio   float64
	pending []float32 // input not yet fully used
	pos     float64   // where the next output sample is centred, in pending's indexes
}

// NewResampler returns a Resampler from inRate to outRate samples a second,
// whose ratio is inRate/outRate.
func NewResampler(inRate, outRate float64) *Resampler {
	r := inRate / outRate
	return &Resampler{nominal: r, ratio: r}
}

// NominalRatio is the ratio for the exact rates given to NewResampler.
func (r *Resampler) NominalRatio() float64 { return r.nominal }

// Ratio is the ratio in use now.
func (r *Resampler) Ratio() float64 { return r.ratio }

// SetRatio changes the ratio, input samples per output sample, from the next
// output sample on.
func (r *Resampler) SetRatio(ratio float64) { r.ratio = ratio }

// Process appends to out the output samples that in completes, and returns
// out. The last few input samples are kept, since the next output samples
// still need them.
func (r *Resampler) Process(in []float32, out []float32) []float32 {
	r.pending = append(r.pending, in...)
	for {
		reach := kernelHalfWidth * r.ratio // input samples each side of the centre
		last := int(math.Floor(r.pos + reach))
		if last >= len(r.pending) {
			break // the input this output needs hasn't arrived
		}
		out = append(out, r.output(reach))
		r.pos += r.ratio
	}
	// Keep what later outputs can still reach, with slack for the ratio
	// growing by up to a few percent.
	drop := int(r.pos-kernelHalfWidth*r.ratio*1.05) - 2
	if drop > 0 {
		n := copy(r.pending, r.pending[drop:])
		r.pending = r.pending[:n]
		r.pos -= float64(drop)
	}
	return out
}

// output computes one output sample, centred at r.pos.
func (r *Resampler) output(reach float64) float32 {
	first := max(int(math.Ceil(r.pos-reach)), 0)
	last := int(math.Floor(r.pos + reach))
	// Table index per input sample of distance.
	step := kernelSteps / r.ratio
	var sum, weights float64
	for j := first; j <= last; j++ {
		idx := math.Abs(float64(j)-r.pos) * step
		i := int(idx)
		frac := idx - float64(i)
		w := kernel[i] + (kernel[i+1]-kernel[i])*frac
		sum += w * float64(r.pending[j])
		weights += w
	}
	// Dividing by the weights keeps a steady level at the same level, even
	// where the ratio has changed or the kernel runs off the start.
	return float32(sum / weights)
}

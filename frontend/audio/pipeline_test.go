package audio_test

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/audio"
)

const framesPerSecond = audio.FrameRate

// simulate runs the pipeline as the Frontend does: each Frame the game pushes
// a Frame of the tone, and the device pulls its share, deviceRate samples a
// second (the device's own clock, which can differ a little from 48 kHz).
// It returns every sample the device heard, and the buffer's fill at the end
// of each Frame.
func simulate(p *audio.Pipeline, tone *audio.Tone, frames int, deviceRate float64) (heard []float32, fills []int) {
	levels := make([]float32, audio.CyclesPerFrame)
	var owed float64 // fractional device samples carried between Frames
	for range frames {
		tone.Fill(levels)
		p.PushFrame(levels)
		owed += deviceRate / audio.FrameRate
		n := int(owed)
		owed -= float64(n)
		pulled := make([]float32, n)
		p.Read(pulled)
		heard = append(heard, pulled...)
		fills = append(fills, p.Fill())
	}
	return heard, fills
}

func TestPipelineRateControlHoldsTheTargetFill(t *testing.T) {
	if testing.Short() {
		t.Skip("a multi-second simulation; the full run keeps it")
	}
	cases := []struct {
		name       string
		deviceRate float64
	}{
		{"device exactly 48 kHz", audio.SampleRate},
		{"device clock 0.2% fast", audio.SampleRate * 1.002},
		{"device clock 0.2% slow", audio.SampleRate * 0.998},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const seconds = 8
			p := audio.NewPipeline()
			tone := audio.NewTone(440, 0.5)
			_, fills := simulate(p, tone, seconds*framesPerSecond, tc.deviceRate)

			// The first 3 seconds settle; then the fill stays within a Frame
			// of the target.
			const frame = audio.SampleRate / audio.FrameRate
			for i, fill := range fills[3*framesPerSecond:] {
				if fill < audio.TargetFill-frame || fill > audio.TargetFill+frame {
					t.Fatalf("Frame %d: fill %d, want within a Frame (%d) of %d", i+3*framesPerSecond, fill, frame, audio.TargetFill)
				}
			}
			if got := p.Underruns(); got != 0 {
				t.Errorf("%d underruns, want none", got)
			}
			if got := p.Dropped(); got != 0 {
				t.Errorf("%d samples dropped by a full buffer, want 0", got)
			}
		})
	}
}

// Through the whole pipeline the tone comes out at about its own frequency
// and level. The game makes 60 Frames of 29,780 cycles a second, 0.17% fewer
// cycles than the CPU's rate, so the pitch comes out that much low (ADR 0006
// accepts it); the test looks for the strongest frequency near 1 kHz.
func TestPipelinePlaysTheTone(t *testing.T) {
	if testing.Short() {
		t.Skip("a multi-second simulation; the full run keeps it")
	}
	const (
		toneHz   = 1000
		toneAmp  = 0.5
		slowness = float64(audio.CyclesPerFrame*audio.FrameRate) / audio.CPURate
	)
	p := audio.NewPipeline()
	tone := audio.NewTone(toneHz, toneAmp)
	heard, _ := simulate(p, tone, 5*framesPerSecond, audio.SampleRate)
	steady := heard[3*audio.SampleRate:] // the last 2 s, once settled

	var bestHz, bestAmp float64
	for hz := 0.99 * toneHz; hz <= 1.01*toneHz; hz += 0.1 {
		if a := amplitudeAt(steady, hz, audio.SampleRate); a > bestAmp {
			bestHz, bestAmp = hz, a
		}
	}
	if want := toneHz * slowness; math.Abs(bestHz-want) > 1 {
		t.Errorf("tone heard at %.1f Hz, want %.1f", bestHz, want)
	}
	// 1 kHz is above both high-pass corners and below the low-pass's, so it
	// comes through almost whole; the 440 Hz filter takes a little.
	if bestAmp < 0.8*toneAmp || bestAmp > toneAmp {
		t.Errorf("tone of %v came out at %.3f, want %.2f to %.2f", toneAmp, bestAmp, 0.8*toneAmp, toneAmp)
	}
}

func TestPipelineRemovesDC(t *testing.T) {
	if testing.Short() {
		t.Skip("a multi-second simulation; the full run keeps it")
	}
	p := audio.NewPipeline()
	levels := make([]float32, audio.CyclesPerFrame)
	for i := range levels {
		levels[i] = 0.7
	}
	var heard []float32
	for range 10 * framesPerSecond {
		p.PushFrame(levels)
		out := make([]float32, audio.SampleRate/audio.FrameRate)
		p.Read(out)
		heard = append(heard, out...)
	}
	if got := mean(heard[len(heard)-audio.SampleRate:]); math.Abs(got) > 0.01 {
		t.Errorf("a steady level still reads %v after 9 s, want about 0", got)
	}
}

func TestPipelineDoesNotChangeItsInput(t *testing.T) {
	p := audio.NewPipeline()
	levels := sine(100, 0.5, audio.CPURate, audio.CyclesPerFrame)
	want := append([]float32(nil), levels...)
	p.PushFrame(levels)
	for i := range levels {
		if levels[i] != want[i] {
			t.Fatalf("PushFrame changed its input at %d", i)
		}
	}
}

// Stopping pushing (the Debugger pausing) ends in silence, with no sample
// jumping from the last.
func TestPipelinePauseFadesToSilence(t *testing.T) {
	p := audio.NewPipeline()
	tone := audio.NewTone(300, 0.5)
	simulate(p, tone, framesPerSecond/2, audio.SampleRate)

	// No more Frames; the device keeps pulling.
	var heard []float32
	for range 30 {
		out := make([]float32, audio.SampleRate/audio.FrameRate)
		p.Read(out)
		heard = append(heard, out...)
	}
	tail := heard[len(heard)-1000:]
	for i, v := range tail {
		if v != 0 {
			t.Fatalf("sample %d of the tail = %v, want silence", i, v)
		}
	}
	for i := 1; i < len(heard); i++ {
		// A 300 Hz tone of 0.5 moves at most 2π·300/48000·0.5 ≈ 0.02 a sample.
		if step := math.Abs(float64(heard[i] - heard[i-1])); step > 0.06 {
			t.Fatalf("a click: sample %d jumps %v", i, step)
		}
	}
}

func TestStreamEncodesStereoFloat32(t *testing.T) {
	p := audio.NewPipeline()
	tone := audio.NewTone(440, 0.5)
	// Fill the buffer so the stream plays.
	levels := make([]float32, audio.CyclesPerFrame)
	for range 6 {
		tone.Fill(levels)
		p.PushFrame(levels)
	}
	s := audio.NewStream(p)
	const frames = 100
	buf := make([]byte, frames*8) // 2 channels x 4 bytes
	n, err := s.Read(buf)
	if err != nil || n != len(buf) {
		t.Fatalf("Read = %d, %v, want %d, nil", n, err, len(buf))
	}
	var peak float32
	for i := range frames {
		l := math.Float32frombits(binary.LittleEndian.Uint32(buf[i*8:]))
		r := math.Float32frombits(binary.LittleEndian.Uint32(buf[i*8+4:]))
		if l != r {
			t.Fatalf("frame %d: left %v, right %v, want mono in both", i, l, r)
		}
		peak = max(peak, float32(math.Abs(float64(l))))
	}
	if peak == 0 {
		t.Error("the stream is silent, want the tone")
	}
}

// A read that isn't a whole number of stereo frames is rounded down, so the
// device never gets half a frame.
func TestStreamReadsWholeFrames(t *testing.T) {
	s := audio.NewStream(audio.NewPipeline())
	n, err := s.Read(make([]byte, 21))
	if err != nil || n != 16 {
		t.Errorf("Read of 21 bytes = %d, %v, want 16, nil", n, err)
	}
}

func TestToneFrequency(t *testing.T) {
	x := make([]float32, audio.CPURate)
	audio.NewTone(440, 0.5).Fill(x)
	if got := amplitudeAt(x, 440, audio.CPURate); math.Abs(got-0.5) > 0.001 {
		t.Errorf("tone amplitude at 440 Hz = %v, want 0.5", got)
	}
}

// Filling in pieces gives the same tone as filling at once: no phase jump
// between Frames.
func TestToneIsContinuousAcrossFills(t *testing.T) {
	whole := make([]float32, 3000)
	audio.NewTone(440, 0.5).Fill(whole)
	tone := audio.NewTone(440, 0.5)
	pieces := make([]float32, 3000)
	tone.Fill(pieces[:1000])
	tone.Fill(pieces[1000:])
	for i := range whole {
		if whole[i] != pieces[i] {
			t.Fatalf("sample %d: %v, want %v", i, pieces[i], whole[i])
		}
	}
}

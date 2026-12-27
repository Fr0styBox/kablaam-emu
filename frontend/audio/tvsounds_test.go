package audio_test

import (
	"math"
	"sync"
	"testing"

	"github.com/seanscott00/kablaam-emu/frontend/audio"
)

// tvSoundsOf returns the next n samples of s, over silence.
func tvSoundsOf(s *audio.TVSounds, n int) []float32 {
	x := make([]float32, n)
	s.Add(x)
	return x
}

// tvPeak is the largest level in x, either side of 0.
func tvPeak(x []float32) float64 {
	var most float64
	for _, v := range x {
		most = max(most, math.Abs(float64(v)))
	}
	return most
}

// tvRMS is the average level of x, as its power counts.
func tvRMS(x []float32) float64 {
	var sum float64
	for _, v := range x {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(x)))
}

func TestTVSoundsAreSilentUntilAsked(t *testing.T) {
	x := filled(1000, 0.25)
	audio.NewTVSounds().Add(x)
	for i, v := range x {
		if v != 0.25 {
			t.Fatalf("sample %d = %v, want the 0.25 it was given", i, v)
		}
	}
}

func TestStaticIsQuietSteadyNoise(t *testing.T) {
	s := audio.NewTVSounds()
	s.SetStatic(true)
	tvSoundsOf(s, 2*audio.FadeSamples)

	const tenth = audio.SampleRate / 10
	for i := range 10 {
		x := tvSoundsOf(s, tenth)
		// -42 to -30 dB: well under a game's sound, but not lost.
		if got := tvRMS(x); got < 0.008 || got > 0.032 {
			t.Errorf("tenth %d: the static's average level = %.4f, want 0.008 to 0.032", i, got)
		}
		if got := math.Abs(mean(x)); got > 0.002 {
			t.Errorf("tenth %d: the static's mean = %.4f, want about 0", i, got)
		}
	}
	// Noise has no pitch: no one frequency stands out.
	x := tvSoundsOf(s, audio.SampleRate)
	for _, hz := range []float64{60, 440, 1000, 5000} {
		if got := amplitudeAt(x, hz, audio.SampleRate); got > 0.002 {
			t.Errorf("the static has a tone of level %.4f at %v Hz, want none", got, hz)
		}
	}
}

func TestStaticStartsAndStopsWithoutAPop(t *testing.T) {
	const level = 0.07 // more than the static ever reaches
	s := audio.NewTVSounds()
	s.SetStatic(true)
	for i, v := range tvSoundsOf(s, audio.FadeSamples) {
		if most := level * float64(i+1) / audio.FadeSamples; math.Abs(float64(v)) > most {
			t.Fatalf("starting, sample %d = %v, want at most %v, fading in", i, v, most)
		}
	}
	if got := tvPeak(tvSoundsOf(s, audio.SampleRate)); got > level {
		t.Errorf("the static reaches %v, want at most %v", got, level)
	}

	s.SetStatic(false)
	for i, v := range tvSoundsOf(s, audio.FadeSamples) {
		if most := level * float64(audio.FadeSamples-i) / audio.FadeSamples; math.Abs(float64(v)) > most {
			t.Fatalf("stopping, sample %d = %v, want at most %v, fading out", i, v, most)
		}
	}
	if got := tvPeak(tvSoundsOf(s, 1000)); got != 0 {
		t.Errorf("the static still reaches %v after 5 ms, want silence", got)
	}
}

func TestClickIsShortAndHasNoPops(t *testing.T) {
	const longest = audio.SampleRate / 20 // 50 ms
	s := audio.NewTVSounds()
	s.Click()
	x := tvSoundsOf(s, longest+1000)

	if got := tvPeak(x); got < 0.1 || got > 0.3 {
		t.Errorf("the click's peak = %.3f, want 0.1 to 0.3", got)
	}
	if got := tvPeak(x[longest:]); got != 0 {
		t.Errorf("the click still reaches %v after 50 ms, want silence", got)
	}
	var last float64
	for i, v := range x {
		if step := math.Abs(float64(v) - last); step > 0.05 {
			t.Fatalf("sample %d jumps %.3f, want at most 0.05", i, step)
		}
		last = float64(v)
	}
}

func TestEachClickIsHeardWhole(t *testing.T) {
	one := func() []float32 {
		s := audio.NewTVSounds()
		s.Click()
		return tvSoundsOf(s, audio.SampleRate/20)
	}()
	length := len(one)
	for one[length-1] == 0 {
		length--
	}

	// A second one asked for halfway through waits for the first to end.
	s := audio.NewTVSounds()
	s.Click()
	x := tvSoundsOf(s, length/2)
	s.Click()
	x = append(x, tvSoundsOf(s, len(one)*2)...)
	for i := range length {
		if x[i] != one[i] {
			t.Fatalf("sample %d = %v, want the first click's %v", i, x[i], one[i])
		}
	}
	second := x[length:]
	for second[0] == 0 {
		second = second[1:]
	}
	first := one
	for first[0] == 0 {
		first = first[1:]
	}
	for i := range 500 {
		if second[i] != first[i] {
			t.Fatalf("sample %d of the second click = %v, want %v", i, second[i], first[i])
		}
	}
}

func TestPipelinePlaysTheTVSoundsAtTheVolume(t *testing.T) {
	sounds := map[string]func(p *audio.Pipeline){
		"the static": func(p *audio.Pipeline) { p.SetStatic(true) },
		"the click":  func(p *audio.Pipeline) { p.Click() },
	}
	for name, play := range sounds {
		t.Run(name, func(t *testing.T) {
			at := func(volume int) float64 {
				p := audio.NewPipeline()
				p.SetVolume(volume)
				p.Read(make([]float32, volumeSettle))
				play(p)
				x := make([]float32, 4800)
				p.Read(x) // no Frame was ever pushed: the TV needs no Console
				return tvPeak(x)
			}
			full := at(100)
			if full == 0 {
				t.Fatal("silent at volume 100")
			}
			if got, want := at(50), full/4; math.Abs(got-want) > 1e-6 {
				t.Errorf("the peak at volume 50 = %v, want %v, a quarter of it at 100", got, want)
			}
			if got := at(0); got != 0 {
				t.Errorf("the peak at volume 0 = %v, want silence", got)
			}
		})
	}
}

// The game's goroutine works the TV while the device's reads. CI's race
// detector is what judges it.
func TestTVIsWorkedWhileTheDeviceReads(t *testing.T) {
	p := audio.NewPipeline()
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 200 {
			p.SetVolume(i % (audio.MaxVolume + 1))
			p.SetStatic(i%2 == 0)
			p.Click()
		}
	})
	for range 200 {
		p.Read(make([]float32, 100))
	}
	wg.Wait()
}

// Package audio is the Frontend's audio output pipeline (ADR 0006): the NES
// output filters, band-limited resampling from the CPU rate to the device
// rate, a ring buffer the audio device pulls from, rate control, and the fade
// on underrun.
//
// Every DSP stage is a plain type that needs no audio device, so tests run
// without one. Only Output (device.go) touches Ebitengine's audio.
//
// The pipeline's input is mono float32 levels at the CPU rate, one per CPU
// cycle. Its output is what the device's Player reads.
package audio

// The device and the Core's rates.
const (
	// CPURate is the NTSC CPU clock in Hz: one input level per cycle.
	CPURate = 1_789_773
	// SampleRate is the device rate in Hz.
	SampleRate = 48_000
	// CyclesPerFrame is about how many CPU cycles one Frame lasts. The Core's
	// real figure is a little under 29,780.5; ADR 0006 accepts the gap.
	CyclesPerFrame = 29_780
	// FrameRate is the Frontend's fixed tick rate in Hz (ADR 0006).
	FrameRate = 60
)

// The tuning numbers from ADR 0006. They are starting points, to be tuned by
// ear in milestone 8.
const (
	// HighPass1Hz and HighPass2Hz are the corners, in Hz, of the NES's two
	// output high-pass filters.
	HighPass1Hz = 90
	HighPass2Hz = 440
	// LowPassHz is the corner, in Hz, of the NES's output low-pass filter.
	LowPassHz = 14_000

	// TargetFrames is the buffer fill rate control aims for, in Frames.
	TargetFrames = 3
	// MaxRatioAdjust is the most rate control moves the resampling ratio from
	// its nominal value, as a fraction: 0.005 is 0.5%.
	MaxRatioAdjust = 0.005
)

// TargetFill is the buffer fill rate control aims for, in device samples
// (mono).
const TargetFill = TargetFrames * SampleRate / FrameRate

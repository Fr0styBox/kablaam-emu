package audio

import (
	"time"

	ebitenaudio "github.com/hajimehoshi/ebiten/v2/audio"
)

// deviceBuffer is how much audio Ebitengine's Player reads ahead of the
// speakers. It sits on top of the Ring's own target, so it is kept short.
const deviceBuffer = 30 * time.Millisecond

// Output plays a Pipeline through the sound device. It is the thin edge to
// Ebitengine: no test opens a device, so it holds no logic worth testing.
// The Player pulls from the Pipeline's Stream on its own goroutine.
type Output struct {
	player *ebitenaudio.Player
}

// NewOutput starts playing p. Ebitengine allows one audio context a process;
// this makes it on the first call and reuses it after.
func NewOutput(p *Pipeline) (*Output, error) {
	ctx := ebitenaudio.CurrentContext()
	if ctx == nil {
		ctx = ebitenaudio.NewContext(SampleRate)
	}
	player, err := ctx.NewPlayerF32(NewStream(p))
	if err != nil {
		return nil, err
	}
	player.SetBufferSize(deviceBuffer)
	player.Play()
	return &Output{player: player}, nil
}

// Close stops playing, and stops the Player reading from the Pipeline.
func (o *Output) Close() error {
	o.player.PauseAndStopReading()
	return nil
}

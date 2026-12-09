package testroms

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"

	"github.com/seanscott00/kablaam-emu/internal/palette"
	"github.com/seanscott00/kablaam-emu/nes"
)

// FrameHashError reports a frame whose hash, Got, is not the approved one,
// Want; Want is "" when no hash has been approved yet. PNG is where the frame
// was written, for a human to look at before approving Got.
type FrameHashError struct {
	Got  string
	Want string
	PNG  string
}

func (e *FrameHashError) Error() string {
	if e.Want == "" {
		return fmt.Sprintf("frame hash %s, none approved; see %s", e.Got, e.PNG)
	}
	return fmt.Sprintf("frame hash %s, want %s; see %s", e.Got, e.Want, e.PNG)
}

// HashFrame returns the SHA-256 of frame, a PPU frame buffer, in hex. It
// hashes every pixel's palette index and emphasis bits as two bytes, low byte
// first, row by row from the top left, so the hash doesn't depend on the
// palette's RGB values.
func HashFrame(frame *[palette.Height][palette.Width]uint16) string {
	h := sha256.New()
	// binary.Write walks the whole array; writing to a hash never fails.
	_ = binary.Write(h, binary.LittleEndian, frame)
	return hex.EncodeToString(h.Sum(nil))
}

// CheckFrame compares frame's hash with want, a hash a human approved. A
// match returns nil. Otherwise, or when want is "", it writes frame to
// <dir>/<name>.png (see WritePNG) and returns a *FrameHashError with the
// actual hash. Hashes are never recorded automatically.
func CheckFrame(frame *[palette.Height][palette.Width]uint16, want, dir, name string) error {
	got := HashFrame(frame)
	if want != "" && got == want {
		return nil
	}
	path, err := WritePNG(dir, name, frame)
	if err != nil {
		return fmt.Errorf("frame hash %s: writing PNG: %w", got, err)
	}
	return &FrameHashError{Got: got, Want: want, PNG: path}
}

// FrameHash runs c, a screen-only ROM, for frames PPU Frames counted from the
// one c is in, then checks its FrameBuffer against want with CheckFrame,
// which writes <dir>/<name>.png unless the hash matches.
//
// The Console's error (such as a *cpu.UnknownOpcodeError) stops the run and
// is returned wrapped, naming the frame it happened in.
func FrameHash(c *nes.Console, frames int, want, dir, name string) error {
	clock := newFrameClock(c, frames)
	for clock.hasFramesLeft() {
		if err := clock.step(); err != nil {
			return err
		}
	}
	return CheckFrame(&c.PPU.FrameBuffer, want, dir, name)
}

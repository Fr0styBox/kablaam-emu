package frontend_test

import (
	"bytes"
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/frontend"
)

// updateDropShot runs s until it is ready or its Update fails, giving a
// dropped file time to be read.
func updateDropShot(t *testing.T, s *frontend.Shot) error {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !s.Ready(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the Shot was never ready")
		}
		if err := s.Update(); err != nil {
			return err
		}
	}
	return nil
}

func TestShotCapturesARefusedDrop(t *testing.T) {
	for _, debugger := range []bool{false, true} {
		g, _ := newTrayGame(t)
		// The real window's drops aren't the Shot's.
		g.SetDropped(func() fs.FS { return fstest.MapFS{"real.nes": {Data: nromFile(loopForever)}} })
		var out bytes.Buffer
		s := &frontend.Shot{Game: g, Frame: 3, Debugger: debugger, Drop: fstest.MapFS{"bad.nes": {Data: badROM}}, Out: &out}

		if err := updateDropShot(t, s); err != nil {
			t.Fatalf("Debugger = %t: Update() = %v, want nil", debugger, err)
		}
		if got := g.PlateText(); got != badROMText {
			t.Errorf("Debugger = %t: the plate says %q as the Shot captures, want %q", debugger, got, badROMText)
		}
		if g.Console == nil || g.Console.PPU.Frame != 3 {
			t.Errorf("Debugger = %t: the game isn't at Frame 3, want it held there", debugger)
		}
	}
}

func TestShotRefusesADropThatRuns(t *testing.T) {
	// The new ROM would run on with no Frame to stop at.
	for _, debugger := range []bool{false, true} {
		g, _ := newTrayGame(t)
		var out bytes.Buffer
		s := &frontend.Shot{Game: g, Frame: 3, Debugger: debugger, Drop: fstest.MapFS{"good.nes": {Data: nromFile(loopForever)}}, Out: &out}
		if err := updateDropShot(t, s); err == nil || errors.Is(err, ebiten.Termination) {
			t.Errorf("Debugger = %t: Update() = %v, want an error: the dropped ROM runs", debugger, err)
		}
	}
}

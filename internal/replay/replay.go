// Package replay reads and writes Replay files: the plain-text record of a
// player's inputs, power cycles and resets, and the frames to check, that
// reproduces a session on the Core from power-on (see
// docs/agents/game-acceptance-checks.md, "Replay files").
//
// It is its own package, not part of internal/testroms, so the Frontend's
// record mode can write Replays without importing the harness's ROM fetching
// and PNG code. The harness imports it for Press, the type its input scripts
// and Replays share. Applying a Press to a Console belongs to the code that
// plays it.
//
// It also has HeaderlessSHA256, the hash a Replay pins its ROM by.
package replay

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/seanscott00/kablaam-emu/nes"
)

const (
	magic  = "kablaam-replay 1"
	romKey = "rom"

	// The header's lines, numbered for error messages.
	magicLine = 1
	romLine   = 2
)

// Kind says what a Press does.
type Kind int

const (
	// Buttons sets player 1's buttons, held until the next Buttons press.
	Buttons Kind = iota
	// Power is a power cycle that keeps Battery save RAM.
	Power
	// Reset is a soft reset.
	Reset
	// Checkpoint is a frame-hash check, named by Label.
	Checkpoint
)

// Press is one event, applied at the start of Frame.
type Press struct {
	Frame   int
	Kind    Kind
	Buttons nes.Buttons // for Buttons
	Label   string      // for Checkpoint: one word naming the moment
	Hash    string      // for Checkpoint: the approved frame hash, "" until approved
}

// Replay is a parsed Replay file: the ROM it was recorded on and its events
// in frame order.
type Replay struct {
	ROMHash string // the ROM's headerless SHA-256, lower-case hex
	Presses []Press
}

// buttonLetters are the eight buttons as written, in the order a file lists
// them, each paired with its bit. A button not held is written '.'.
var buttonLetters = [...]struct {
	letter byte
	button nes.Buttons
}{
	{'R', nes.ButtonRight},
	{'L', nes.ButtonLeft},
	{'D', nes.ButtonDown},
	{'U', nes.ButtonUp},
	{'T', nes.ButtonStart},
	{'S', nes.ButtonSelect},
	{'B', nes.ButtonB},
	{'A', nes.ButtonA},
}

const notHeld = '.'

var hashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Parse reads a Replay file. An error names the line it found wrong.
func Parse(r io.Reader) (*Replay, error) {
	sc := bufio.NewScanner(r)
	line := 0
	next := func() (string, bool) {
		if !sc.Scan() {
			return "", false
		}
		line++
		return strings.TrimSuffix(sc.Text(), "\r"), true
	}
	fail := func(format string, args ...any) (*Replay, error) {
		return nil, fmt.Errorf("line %d: %s", line, fmt.Sprintf(format, args...))
	}

	text, ok := next()
	if !ok {
		line = magicLine
		if err := sc.Err(); err != nil {
			return fail("%v", err)
		}
		return fail("empty file, want %q", magic)
	}
	if text != magic {
		return fail("got %q, want %q", text, magic)
	}

	text, ok = next()
	if !ok {
		line = romLine
		if err := sc.Err(); err != nil {
			return fail("%v", err)
		}
		return fail("missing the %q line", romKey)
	}
	hash, found := strings.CutPrefix(text, romKey+" ")
	if !found || !hashPattern.MatchString(hash) {
		return fail("got %q, want %q and a lower-case hex SHA-256", text, romKey)
	}
	out := &Replay{ROMHash: hash}

	prev := 0
	for {
		text, ok = next()
		if !ok {
			break
		}
		p, err := parsePress(text)
		if err != nil {
			return fail("%v", err)
		}
		if p.Frame < prev {
			return fail("frame %d comes after frame %d", p.Frame, prev)
		}
		prev = p.Frame
		out.Presses = append(out.Presses, p)
	}
	if err := sc.Err(); err != nil {
		return fail("%v", err)
	}
	return out, nil
}

func parsePress(text string) (Press, error) {
	fields := strings.Split(text, " ")
	if len(fields) < 2 {
		return Press{}, fmt.Errorf("%q: want a frame and an event", text)
	}
	frame, err := strconv.Atoi(fields[0])
	if err != nil || frame < 0 {
		return Press{}, fmt.Errorf("%q: frame must be a number from 0", fields[0])
	}
	p := Press{Frame: frame}
	args := fields[2:]
	switch event := fields[1]; event {
	case "power", "reset":
		if len(args) != 0 {
			return Press{}, fmt.Errorf("%s takes no arguments", event)
		}
		p.Kind = Power
		if event == "reset" {
			p.Kind = Reset
		}
	case "checkpoint":
		if len(args) < 1 || len(args) > 2 {
			return Press{}, errors.New("checkpoint wants a label and optionally a hash")
		}
		p.Kind = Checkpoint
		p.Label = args[0]
		if len(args) == 2 {
			p.Hash = args[1]
		}
		if err := p.validate(); err != nil {
			return Press{}, err
		}
	default:
		b, err := parseButtons(event)
		if err != nil {
			return Press{}, err
		}
		if len(args) != 0 {
			return Press{}, fmt.Errorf("buttons %q take no arguments", event)
		}
		p.Kind = Buttons
		p.Buttons = b
	}
	return p, nil
}

func parseButtons(s string) (nes.Buttons, error) {
	if len(s) != len(buttonLetters) {
		return 0, fmt.Errorf("unknown event %q: buttons are %d characters", s, len(buttonLetters))
	}
	var b nes.Buttons
	for i, bl := range buttonLetters {
		switch s[i] {
		case bl.letter:
			b |= bl.button
		case notHeld:
		default:
			return 0, fmt.Errorf("buttons %q: character %d is %q, want %q or %q", s, i+1, s[i], bl.letter, notHeld)
		}
	}
	return b, nil
}

// validate checks what a file can't express wrongly except by a Press built
// by hand, and what Parse checks of a line.
func (p Press) validate() error {
	if p.Frame < 0 {
		return fmt.Errorf("frame %d is negative", p.Frame)
	}
	switch p.Kind {
	case Buttons:
		if p.Label != "" || p.Hash != "" {
			return fmt.Errorf("frame %d: buttons carry no label or hash", p.Frame)
		}
	case Power, Reset:
		if p.Buttons != 0 || p.Label != "" || p.Hash != "" {
			return fmt.Errorf("frame %d: power and reset carry nothing", p.Frame)
		}
	case Checkpoint:
		if p.Label == "" || strings.ContainsAny(p.Label, " \t\r\n") {
			return fmt.Errorf("frame %d: checkpoint label %q must be one word", p.Frame, p.Label)
		}
		if p.Hash != "" && !hashPattern.MatchString(p.Hash) {
			return fmt.Errorf("frame %d: checkpoint hash %q is not a lower-case hex SHA-256", p.Frame, p.Hash)
		}
	default:
		return fmt.Errorf("frame %d: unknown kind %d", p.Frame, int(p.Kind))
	}
	return nil
}

// Write writes r as a Replay file. It refuses a Replay Parse would refuse, so
// nothing it writes fails to read back.
func (r *Replay) Write(w io.Writer) error {
	if !hashPattern.MatchString(r.ROMHash) {
		return fmt.Errorf("ROM hash %q is not a lower-case hex SHA-256", r.ROMHash)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s\n%s %s\n", magic, romKey, r.ROMHash)
	prev := 0
	for _, p := range r.Presses {
		if err := p.validate(); err != nil {
			return err
		}
		if p.Frame < prev {
			return fmt.Errorf("frame %d comes after frame %d", p.Frame, prev)
		}
		prev = p.Frame
		fmt.Fprintf(&sb, "%d %s\n", p.Frame, p.event())
	}
	_, err := io.WriteString(w, sb.String())
	return err
}

func (p Press) event() string {
	switch p.Kind {
	case Power:
		return "power"
	case Reset:
		return "reset"
	case Checkpoint:
		if p.Hash == "" {
			return "checkpoint " + p.Label
		}
		return "checkpoint " + p.Label + " " + p.Hash
	case Buttons:
	}
	s := make([]byte, len(buttonLetters))
	for i, bl := range buttonLetters {
		s[i] = notHeld
		if p.Buttons&bl.button != 0 {
			s[i] = bl.letter
		}
	}
	return string(s)
}

package apu

// The register bits a length counter reads. A length register ($4003,
// $4007, $400B, $400F) holds the length table index in bits 7-3; bits 2-0 are
// the timer's high bits, for milestone 8. A control register holds the halt
// bit: bit 5 for pulse and noise, whose control registers share a layout, and
// bit 7 for the triangle, where it is also the linear counter's control flag.
const (
	lengthCounterShift = 3 // the index's lowest bit

	pulse12NoiseHaltBit = 0x20 // bit 5 of $4000, $4004 and $400C
	triangleHaltBit     = 0x80 // bit 7 of $4008
)

// LengthCounter is one channel's length counter: the count of half-frame
// clocks before the channel falls silent. Its fields are state, so Tooling
// can save and inspect them (ADR 0003).
type LengthCounter struct {
	Enabled bool // the channel's $4015 bit; while clear, Count stays 0 and loads are ignored
	Halt    bool // the halt bit from the channel's control register: half-frame clocks leave Count alone
	Count   byte // the counter itself; $4015 reads bits 0-3 as Count != 0
}

func (l *LengthCounter) reset() {
	l.Enabled = false
	l.Halt = false
	l.Count = 0
}

// load handles a write to the channel's length register: it loads Count from
// the length table, at the index in bits 7-3 of v. A disabled counter ignores
// it; a halted one still loads.
func (l *LengthCounter) load(v byte) {
	if !l.Enabled {
		return
	}
	l.Count = lengthTable[v>>lengthCounterShift]
}

// setHalt sets Halt from the bit of v that mask picks, the channel's halt bit.
func (l *LengthCounter) setHalt(v, mask byte) {
	l.Halt = v&mask != 0
}

// setEnable handles the channel's bit of a $4015 write. Disabling clears
// Count at once; enabling leaves it 0 until the next load.
func (l *LengthCounter) setEnable(enabled bool) {
	l.Enabled = enabled
	if !enabled {
		l.Count = 0
	}
}

// decrementCount is a half-frame clock: Count goes down by one unless the
// counter is halted or already 0. A disabled counter's Count is always 0, so
// it needs no check of its own.
func (l *LengthCounter) decrementCount() {
	if !l.Halt && l.Count > 0 {
		l.Count--
	}
}

// lengthTable is the counts a length register write loads, by the index in
// bits 7-3 of the write (nesdev wiki, APU Length Counter).
var lengthTable = [32]byte{
	0x00: 10,
	0x01: 254,
	0x02: 20,
	0x03: 2,
	0x04: 40,
	0x05: 4,
	0x06: 80,
	0x07: 6,
	0x08: 160,
	0x09: 8,
	0x0A: 60,
	0x0B: 10,
	0x0C: 14,
	0x0D: 12,
	0x0E: 26,
	0x0F: 14,
	0x10: 12,
	0x11: 16,
	0x12: 24,
	0x13: 18,
	0x14: 48,
	0x15: 20,
	0x16: 96,
	0x17: 22,
	0x18: 192,
	0x19: 24,
	0x1A: 72,
	0x1B: 26,
	0x1C: 16,
	0x1D: 28,
	0x1E: 32,
	0x1F: 30,
}

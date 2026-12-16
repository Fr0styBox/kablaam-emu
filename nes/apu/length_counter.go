package apu

const (
	lengthCounterShift = 3

	pulse12NoiseHaltBit = 0x20
	triangleHaltBit     = 0x80
)

type LengthCounter struct {
	Enabled bool
	Halt    bool
	Count   byte
}

func (l *LengthCounter) load(v byte) {
	if !l.Enabled {
		return
	}
	l.Count = lengthTable[v>>lengthCounterShift]
}

func (l *LengthCounter) setHalt(v, mask byte) {
	l.Halt = v&mask != 0
}

func (l *LengthCounter) setEnable(enabled bool) {
	l.Enabled = enabled
	if !enabled {
		l.Count = 0
	}
}

func (l *LengthCounter) decrementCount() {
	if !l.Halt && l.Count > 0 {
		l.Count--
	}
}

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

package apu

const (
	dmcControlIRQEnableBit = 0x80
	dmcControlLoopBit      = 0x40
	dmcControlRateBits     = 0x0F
)
const (
	dmcSampleAddressBase  = 0xC000
	dmcSampleAddressAlign = 64
	dmcSampleLengthStep   = 16
	dmcBeginningOfMemory  = 0x8000
	dmcEndOfMemory        = 0xFFFF
)

var dmcRateTable = [16]int{
	0x0: 428,
	0x1: 380,
	0x2: 340,
	0x3: 320,
	0x4: 286,
	0x5: 254,
	0x6: 226,
	0x7: 214,
	0x8: 190,
	0x9: 160,
	0xA: 142,
	0xB: 128,
	0xC: 106,
	0xD: 84,
	0xE: 72,
	0xF: 54,
}

type DMC struct {
	IRQEnabled bool
	Loop       bool
	Rate       byte

	SampleAddress byte
	SampleLength  byte

	Address        uint16
	BytesRemaining int

	Buffer     byte
	BufferFull bool

	Timer         int
	BitsRemaining int

	IRQ bool
}

func (d *DMC) writeControl(v byte) {
	d.IRQEnabled = v&dmcControlIRQEnableBit != 0
	d.Loop = v&dmcControlLoopBit != 0
	d.Rate = v & dmcControlRateBits
	if !d.IRQEnabled {
		d.IRQ = false
	}
}

func (d *DMC) enablePlayback() {
	if d.BytesRemaining == 0 {
		d.Address = dmcSampleAddressBase + uint16(d.SampleAddress)*dmcSampleAddressAlign
		d.BytesRemaining = int(d.SampleLength)*dmcSampleLengthStep + 1
	}
}

func (d *DMC) refillBuffer(mem MemoryReader) {
	if d.BufferFull || d.BytesRemaining == 0 {
		return
	}
	d.Buffer = mem.Read(d.Address)
	d.BufferFull = true
	if d.Address == dmcEndOfMemory {
		d.Address = dmcBeginningOfMemory
	} else {
		d.Address++
	}
	d.BytesRemaining--
	if d.BytesRemaining == 0 {
		switch {
		case d.Loop:
			d.enablePlayback()
		case d.IRQEnabled:
			d.IRQ = true
		}
	}
}

func (d *DMC) clockTimer() {
	if d.Timer > 0 {
		d.Timer--
	} else {
		d.Timer = dmcRateTable[d.Rate] - 1
		d.clockOutput()
	}
}

func (d *DMC) clockOutput() {
	if d.BitsRemaining > 0 {
		d.BitsRemaining--
	} else {
		d.BitsRemaining = 7
		if d.BufferFull {
			d.BufferFull = false
			d.Buffer = 0
		}
	}
}

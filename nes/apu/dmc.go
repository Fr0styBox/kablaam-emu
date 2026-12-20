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

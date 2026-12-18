package apu

const (
	dmcControlIRQEnableBit = 0x80
	dmcControlLoopBit      = 0x40
	dmcControlRateBits     = 0x0F
)

type DMC struct {
	IRQEnabled bool
	Loop       bool
	Rate       byte

	SampleAddress byte
	SampleLength  byte

	Address        uint16
	BytesRemaining int

	// Buffer     byte
	// BufferFull bool

	Timer int
	// BitsRemaining int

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

func (d *DMC) writeSampleAddress(v byte) {
	d.SampleAddress = v
}

func (d *DMC) writeSampleLength(v byte) {
	d.SampleLength = v
}

package apu

const (
	dmcControlIRQBit        = 0x80
	dmcControlLoopEnableBit = 0x40
	dmcControlRateBits      = 0xF
)

type DMC struct {
	IRQEnabled bool
	Loop       bool
	Rate       byte

	// SampleAddress byte
	// SampleLength  byte

	// Address        uint16
	// BytesRemaining int

	// Buffer     byte
	// BufferFull bool

	Timer int
	// BitsRemaining int

	IRQ bool
}

package apu

const (
	dmcControlIRQEnableBit = 0x80
	dmcControlLoopBit      = 0x40
	dmcControlRateBits     = 0x0F
)
const (
	sampleMemoryRangeStart    = 0xC000
	sampleAddressStartSpacing = 64
	lengthByteIncrements      = 16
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
		d.Address = sampleMemoryRangeStart + uint16(d.SampleAddress)*sampleAddressStartSpacing
		d.BytesRemaining = int(d.SampleLength)*lengthByteIncrements + 1
	}
}

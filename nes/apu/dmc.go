package apu

// $4010 (DMC control) bits. Bits 4-5 are unused.
const (
	dmcControlIRQEnableBit = 0x80 // bit 7: the end of a non-looping sample sets the DMC IRQ flag; clear, the write clears the flag
	dmcControlLoopBit      = 0x40 // bit 6: the end of a sample restarts it from the registers
	dmcControlRateBits     = 0x0F // bits 3-0: the index into dmcRateTable
)

// Where a sample sits in memory. $4012 holds the start address in 64-byte
// steps from $C000: its bits become address bits 13-6. $4013 holds the
// length in 16-byte steps, plus one byte, so 1 to 4081 bytes. The reader
// walks the address up and wraps from $FFFF to $8000, staying in cartridge
// space.
const (
	dmcSampleAddressBase  = 0xC000
	dmcSampleAddressAlign = 64
	dmcSampleLengthStep   = 16
	dmcBeginningOfMemory  = 0x8000
	dmcEndOfMemory        = 0xFFFF
)

const (
	dmcLevelBits          = 0x7F
	dmcLevelResetKeepBit  = 0x01
	dmcLevelStepSize      = 2
	dmcOutputBit          = 0x01
	dmcOutputCycleLastBit = 7
	dmcLevelMax           = 127
)

// dmcRateTable is the output timer's period in CPU cycles for each $4010
// rate index, NTSC: one output clock, one bit of a sample byte, every period.
// Index 0 plays a byte in 8*428 = 3424 cycles, index $F in 432.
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

// DMC is the delta modulation channel's state: three units in a chain. The
// output timer, a divider, clocks the output unit once per rate period. The
// output unit takes a byte from the sample buffer every 8 clocks. The memory
// reader fetches the next sample byte whenever the buffer is empty. The
// output level and the CPU stall of each fetch come in later Units. Its
// fields are state, so Tooling can save and inspect them (ADR 0003); the
// zero DMC is valid, with no sample playing.
type DMC struct {
	// The $4010 bits.
	IRQEnabled bool // bit 7: a sample's end sets IRQ; while clear, IRQ stays clear
	Loop       bool // bit 6: a sample's end restarts it instead
	Rate       byte // bits 3-0: the index into the period table

	// The $4012 and $4013 values as written. They only act when a sample
	// starts, from $4015 or a loop.
	SampleAddress byte // the start address is $C000 + SampleAddress*64
	SampleLength  byte // the length is SampleLength*16 + 1 bytes

	// The memory reader.
	Address        uint16 // the next byte to fetch, $8000-$FFFF
	BytesRemaining int    // bytes still to fetch; 0 when no sample is playing. $4015 reads bit 4 as BytesRemaining != 0

	// The sample buffer, between the reader and the output unit.
	Buffer     byte // the fetched byte; 0 once the output unit has taken it
	BufferFull bool // the reader has filled it and the output unit not yet taken it

	// The output timer and the output unit's bit counter.
	Timer         int // CPU cycles until the next output clock; at 0 the next cycle clocks and reloads the period minus 1
	BitsRemaining int // output clocks left in the current output cycle, 7 to 0; a clock at 0 starts the next one
	Level         byte
	ShiftRegister byte
	Sounding      bool

	IRQ bool // the DMC IRQ flag, $4015 bit 7: set at the end of a non-looping sample with IRQEnabled; cleared by a $4015 write or a $4010 write with bit 7 clear
}

// writeControl handles a $4010 write. A new rate takes effect at the timer's
// next reload, not at once. Clearing the IRQ enable bit clears the flag.
func (d *DMC) writeControl(v byte) {
	d.IRQEnabled = v&dmcControlIRQEnableBit != 0
	d.Loop = v&dmcControlLoopBit != 0
	d.Rate = v & dmcControlRateBits
	if !d.IRQEnabled {
		d.IRQ = false
	}
}

func (d *DMC) writeLevel(v byte) {
	d.Level = v & dmcLevelBits
}

// startSample starts the sample from $4012 and $4013 as they are now, unless
// one is still playing, which carries on from where it is. A $4015 write
// with bit 4 set calls it, and so does a looping sample's end. It fetches
// nothing: the reader does that on the next cycle.
func (d *DMC) startSample() {
	if d.BytesRemaining == 0 {
		d.Address = dmcSampleAddressBase + uint16(d.SampleAddress)*dmcSampleAddressAlign
		d.BytesRemaining = int(d.SampleLength)*dmcSampleLengthStep + 1
	}
}

// refillBuffer is the memory reader: when the buffer is empty and a sample is
// playing, it fetches the next byte through mem. The sample ends when its last
// byte is fetched, not when that byte plays: it then restarts if Loop is set,
// or else sets IRQ if IRQEnabled is set. It reports whether it fetched.
func (d *DMC) refillBuffer(mem MemoryReader) bool {
	if d.BufferFull || d.BytesRemaining == 0 {
		return false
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
			d.startSample()
		case d.IRQEnabled:
			d.IRQ = true
		}
	}
	return true
}

// clockTimer runs the output timer for one CPU cycle. It runs whether or not
// a sample is playing. At 0 it reloads the rate's period minus 1, so it
// clocks once every period, and clocks the output unit.
func (d *DMC) clockTimer() {
	if d.Timer > 0 {
		d.Timer--
	} else {
		d.Timer = dmcRateTable[d.Rate] - 1
		d.clockOutput()
	}
}

// clockOutput is one clock of the output unit. A clock at BitsRemaining 0
// starts a new output cycle of 8 clocks, taking the buffer's byte if it is
// full; with the buffer empty, the cycle is silent.
func (d *DMC) clockOutput() {
	d.playBit()
	d.ShiftRegister >>= 1
	if d.BitsRemaining > 0 {
		d.BitsRemaining--
	} else {
		d.Sounding = d.BufferFull
		d.BitsRemaining = dmcOutputCycleLastBit
		if d.BufferFull {
			d.ShiftRegister = d.Buffer
			d.BufferFull = false
			d.Buffer = 0
		}
	}
}

func (d *DMC) playBit() {
	if d.Sounding {
		if d.ShiftRegister&dmcOutputBit != 0 {
			if d.Level+dmcLevelStepSize <= dmcLevelMax {
				d.Level += dmcLevelStepSize
			}
		} else if d.Level >= dmcLevelStepSize {
			d.Level -= dmcLevelStepSize
		}
	}
}

func (d *DMC) output() byte {
	return d.Level
}

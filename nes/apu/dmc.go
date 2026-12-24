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

// The output unit: the 7-bit level, and the shift register whose bits move it.
const (
	dmcLevelBits          = 0x7F // $4011 bits 6-0: the level; bit 7 is unused
	dmcLevelResetKeepBit  = 0x01 // bit 0 of the level: the only one reset keeps
	dmcLevelStepSize      = 2    // how far one sample bit moves the level, up or down
	dmcOutputBit          = 0x01 // bit 0 of the shift register: the sample bit to play, 1 for up
	dmcOutputCycleLastBit = 7    // the last of a byte's 8 bits, 0-7: BitsRemaining as an output cycle starts
	dmcLevelMax           = 127  // a step that would pass it, or go below 0, isn't taken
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
// output unit takes a byte from the sample buffer every 8 clocks and plays it
// low bit first, each bit moving the output level up or down by 2. The memory
// reader fetches the next sample byte whenever the buffer is empty; the
// Console stalls the CPU for each fetch (ADR 0002). Its fields are state, so
// Tooling can save and inspect them (ADR 0003); the zero DMC is valid, silent
// at level 0 with no sample playing.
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

	// The output timer and the output unit.
	Timer         int  // CPU cycles until the next output clock; at 0 the next cycle clocks and reloads the period minus 1
	BitsRemaining int  // output clocks before the one that ends the output cycle, 7 to 0; the clock at 0 plays the last bit and starts the next cycle
	Level         byte // the output level, 0-127: loaded by $4011, moved by each bit played, and held while silent
	ShiftRegister byte // the byte playing, its next bit in bit 0
	Sounding      bool // this output cycle is playing a byte; the opposite of the hardware's silence flag, so the zero DMC is silent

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

// writeLevel handles a $4011 write. It sets the level at once, whether or not a
// sample is playing; one that is carries on from the new level. Games also play
// sound through these writes alone.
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

// clockOutput is one clock of the output unit: it plays the shift register's
// bit 0 and shifts the next bit in. The clock at BitsRemaining 0 plays the old
// byte's last bit, then starts a new output cycle of 8 clocks, taking the
// buffer's byte if it is full; with the buffer empty, the cycle is silent. The
// new byte's first bit plays on the next clock.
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

// playBit moves the level by the shift register's bit 0: up 2 for a 1, down 2
// for a 0. A step that would leave 0-127 isn't taken at all, so 126 stays 126
// rather than going to 127. A silent output cycle leaves the level where it is.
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

// output returns the channel's level, 0-127. A silent channel holds its last level
// instead of dropping to 0, as the triangle does.
func (d *DMC) output() byte {
	return d.Level
}

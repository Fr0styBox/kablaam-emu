// Package nes is the console: it owns the CPU's memory map and work RAM, and
// wires the components together. The components never import each other;
// only this package knows how they connect (ADR 0003).
package nes

import (
	"fmt"

	"github.com/seanscott00/kablaam-emu/nes/apu"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// The CPU's memory map, as boundaries checked in order: each range runs up to
// the next one's start.
const (
	ramMask = 0x7FF // 2 KiB of work RAM, mirrored four times through $1FFF

	ppuStart  = 0x2000 // the PPU's 8 registers, mirrored through $3FFF
	apuStart  = 0x4000 // APU and I/O registers, up to $401F
	cartStart = 0x4020 // the cartridge's space, up to $FFFF

	numberOfPPURegisters = 8 // the PPU's registers repeat every 8 bytes

	// OAM DMA: a write to $4014 copies a page into OAM while the CPU stalls
	// 513 cycles, or 514 when the DMA starts on an odd cycle (ADR 0003).
	oamDMARegister = 0x4014
	oamStallCycles = 513

	// DMC DMA: each byte the DMC fetches stalls the CPU 4 cycles. Hardware
	// stalls 1-4 by alignment; ADR 0002 fixes it at 4.
	dmcStallCycles = 4

	// The PPU's clock runs 3 times the CPU's, so each CPU cycle is 3 Dots
	// (ADR 0002), stalled cycles included.
	dotsPerCPUCycle = 3
)

// Console is the NES: the CPU, the PPU, the APU, the CPU's work RAM and the
// cartridge plugged into them. The exported fields are state, so Tooling can save and inspect them;
// the unexported fields are wiring that Connect and CollectAudio set up (ADR
// 0003).
//
// Connect hands the CPU a bus that points back at this Console, so a copy of
// a connected Console still reads and writes the original's RAM until the
// copy is connected itself.
type Console struct {
	CPU              cpu.CPU
	PPU              ppu.PPU
	APU              apu.APU
	RAM              [0x800]uint8  // work RAM, $0000-$07FF and its mirrors
	Controllers      [2]Controller // the ports: index 0 reads at $4016, 1 at $4017
	ControllerStrobe bool          // bit 0 of the last $4016 write, driving both ports
	Cycles           uint64        // CPU cycles run so far; uint64 so it can't overflow on a 32-bit int

	cart          cartridge.Mapper
	oamDMAPending bool           // a $4014 write's stall, for Step to add; always false between Steps, so a Save state needn't keep it
	audioBatch    *[]apu.Outputs // where Step appends the channels' levels, set by CollectAudio; nil for not collecting
}

// ppuCart adapts the cartridge's Mapper to the PPU's Cartridge interface.
// The two can't match directly: the PPU declares its own Mirroring type, since
// it can't import the cartridge package's (ADR 0003, Consequences).
type ppuCart struct {
	cartridge.Mapper // embedded: ReadCHR, WriteCHR and A12 come along as they are
}

// Mirroring converts the cartridge's Mirroring to the PPU's own type. Each
// mode is named rather than its number converted, so a mode added to one
// package and not the other panics here instead of picking the wrong layout.
// Only the Core's own Mappers produce these values, so no ROM can reach the
// panic.
func (c ppuCart) Mirroring() ppu.Mirroring {
	m := c.Mapper.Mirroring()
	switch m {
	case cartridge.Horizontal:
		return ppu.Horizontal
	case cartridge.Vertical:
		return ppu.Vertical
	default:
		panic(fmt.Sprintf("nes: no PPU Mirroring for cartridge.Mirroring %d", m))
	}
}

// cpuBus is the cpu.Bus the Console gives its CPU. It is a separate type so
// Read and Write stay off the Console's own API: Tooling reads memory through
// Peek, which has no side effects.
type cpuBus struct {
	c *Console
}

// Read returns the byte the CPU sees at addr. $2000-$3FFF reads the PPU's
// registers, with the side effects the hardware's reads have. $4016 and $4017
// read the controller ports, one button each, and shift the port's register.
// The rest of $4000-$401F reads the APU's register at the offset from $4000:
// $4015 is its status, and reading it clears the frame IRQ flag; the rest
// read 0.
func (b cpuBus) Read(addr uint16) uint8 {
	switch {
	case addr == controller1Address:
		return b.c.Controllers[controller1].readBitD0(b.c.ControllerStrobe)
	case addr == controller2Address:
		return b.c.Controllers[controller2].readBitD0(b.c.ControllerStrobe)
	case addr < ppuStart:
		return b.c.RAM[addr&ramMask]
	case addr < apuStart:
		return b.c.PPU.ReadRegister(ppu.Register(addr % numberOfPPURegisters))
	case addr < cartStart:
		return b.c.APU.ReadRegister(apu.Register(addr - apuStart))
	default:
		// The cartridge takes full CPU addresses, not offsets into its space.
		return b.c.cart.ReadPRG(addr)
	}
}

// Write stores v where the CPU's memory map puts addr. A write to $4016 sets
// the controllers' strobe from bit 0, and while it is high each connected
// port loads its buttons. A write to $4014 starts an OAM DMA from page v;
// other writes to $4000-$401F go to the APU's
// register at the offset from $4000, and the APU ignores those it has none
// for.
func (b cpuBus) Write(addr uint16, v uint8) {
	switch {
	case addr == controllerStrobeRegister:
		b.c.ControllerStrobe = v&controllerStrobeBit != 0
		if b.c.ControllerStrobe {
			for i := range b.c.Controllers {
				b.c.Controllers[i].loadButtons()
			}
		}
	case addr == oamDMARegister:
		// The copy runs now, and Step adds the stall it takes. Each byte is
		// read through Read, so mirrors and register side effects come out
		// as the CPU's own reads, and written through $2004, so it starts
		// at OAMAddress, wraps past $FF and loses an attribute byte's
		// bits 2-4.
		b.c.oamDMAPending = true
		for i := range len(b.c.PPU.OAM) {
			src := uint16(v)<<8 | uint16(i)
			b.c.PPU.WriteRegister(ppu.OAMDataRegister, b.Read(src))
		}
	case addr < ppuStart:
		b.c.RAM[addr&ramMask] = v
	case addr < apuStart:
		b.c.PPU.WriteRegister(ppu.Register(addr%numberOfPPURegisters), v)
	case addr < cartStart:
		b.c.APU.WriteRegister(apu.Register(addr-apuStart), v)
	default:
		b.c.cart.WritePRG(addr, v)
	}
}

// Connect plugs cart into the Console, gives the CPU its bus, gives the PPU
// the cartridge, through ppuCart, and gives the APU the CPU's bus for the
// DMC's sample fetches. New calls it; call it yourself on a Console built as
// a struct literal, before Step or Peek, and again after loading a Save
// state, since the cartridge, the bus and the adapter are wiring, not state.
func (c *Console) Connect(cart cartridge.Mapper) {
	c.cart = cart
	c.CPU.Connect(cpuBus{c})
	c.PPU.Connect(ppuCart{cart})
	c.APU.Connect(cpuBus{c})
}

// Step runs one CPU instruction, or a pending reset or interrupt instead, and
// adds its cycles to Cycles. Then the PPU catches up, 3 Dots per cycle, and
// the APU, 1 step per cycle, so the instruction's register accesses all
// happen before those Dots and steps run (ADR 0002). It returns the
// instruction's cycles, not the total. On the CPU's error it returns 0 and
// leaves Cycles, the PPU and the APU as they were, as the CPU leaves itself.
//
// If the instruction wrote $4014, the OAM DMA's stall counts as part of it:
// 513 cycles, or 514 when Cycles is odd once the instruction's own cycles are
// in, which is the cycle the DMA starts on. The stall goes into Cycles and the
// return, and the PPU and the APU run through it before the interrupt lines
// are set.
//
// Each sample byte the DMC fetches during the catch-up stalls the CPU 4
// cycles more, which also go into Cycles and the return. The PPU and the APU
// run through each stall before the interrupt lines are set, and a fetch that
// falls inside a stall adds its own, so a Step's fetches all count whether
// they land in the instruction, an OAM DMA's stall or another fetch's.
//
// With a batch attached by CollectAudio, Step appends one entry to it for each
// cycle it returns.
//
// CPU.NMI is a latch, so Step sets it only on the rising edge of the PPU's NMI
// output: low before the instruction and high after the catch-up. The output
// is sampled before the instruction as well as after the Dots, because a
// $2000 write that enables NMI during vblank raises it too. CPU.IRQ is a
// level, so Step sets it after every catch-up, high or low.
func (c *Console) Step() (int, error) {
	nmiBefore := c.PPU.NMI()
	cycles, err := c.CPU.Step()
	if err != nil {
		return 0, err
	}
	c.Cycles += uint64(cycles)
	if c.oamDMAPending {
		stallDuration := oamStallCycles
		if c.Cycles%2 != 0 {
			stallDuration++
		}
		cycles += stallDuration
		c.Cycles += uint64(stallDuration)
		c.oamDMAPending = false
	}
	c.PPU.Advance(cycles * dotsPerCPUCycle)
	// Each pass runs one fetch's stall, and the fetches that stall holds join
	// the count.
	dmcFetchCount := c.advanceAPU(cycles)
	for dmcFetchCount > 0 {
		dmcFetchCount--
		cycles += dmcStallCycles
		c.Cycles += uint64(dmcStallCycles)

		c.PPU.Advance(dmcStallCycles * dotsPerCPUCycle)
		dmcFetchCount += c.advanceAPU(dmcStallCycles)
	}
	if !nmiBefore && c.PPU.NMI() {
		c.CPU.NMI = true
	}
	c.updateIRQLine()
	return cycles, nil
}

// advanceAPU runs the APU for cycles CPU cycles and returns how many sample
// bytes the DMC fetched, as APU.Advance does. It goes one cycle at a time so
// that, with a batch attached, it can append the channels' levels as they stand
// after each one.
func (c *Console) advanceAPU(cycles int) int {
	dmcFetchCount := 0
	for range cycles {
		dmcFetchCount += c.APU.Advance(1)
		if c.audioBatch != nil {
			*c.audioBatch = append(*c.audioBatch, c.APU.Outputs())
		}
	}
	return dmcFetchCount
}

// updateIRQLine sets the CPU's IRQ line from what drives it: so far, the
// APU's IRQ output alone. The cartridge's IRQ joins it with MMC3, ORed in,
// since the hardware line is a wired-OR (ADR 0003).
func (c *Console) updateIRQLine() {
	c.CPU.IRQ = c.APU.IRQ()
}

// Peek returns the byte at addr without side effects, for Tooling and the
// test-ROM harness. It decodes addresses as Read does, but keeps its own
// copy: reading $2002 through the bus clears vblank and $2007 moves V on, and
// Peek must do neither, nor clear the frame IRQ flag as reading $4015 does.
// Reading $4016 or $4017 shifts a controller's register too. So $2000-$401F
// peeks as 0; Tooling reads the PPU's, the APU's and the controllers' state
// from Console.PPU, Console.APU and Console.Controllers instead.
func (c *Console) Peek(addr uint16) uint8 {
	switch {
	case addr < ppuStart:
		return c.RAM[addr&ramMask]
	case addr < cartStart:
		return 0
	default:
		return c.cart.ReadPRG(addr)
	}
}

// New powers on a Console with cart plugged in. Power-on is deterministic: RAM
// and the registers start at zero, as the zero Console has them, and then the
// reset sequence runs, leaving PC at the reset vector, SP $FD, P $24,
// Cycles 7 and the PPU at Scanline 0 Dot 21, as nestest's first line has.
// The APU powers on first, as if $00 were written to $4017; Reset then
// writes it again, which leaves the same state, and runs the APU on to the
// first instruction. A controller is plugged into port 1 and port 2 is left
// empty, so Tooling that only sets port 1's Buttons needs nothing more.
//
// It returns a pointer because the CPU's bus points back at this Console; a
// copy of it would leave the CPU working on the original.
func New(cart cartridge.Mapper) *Console {
	var c Console
	c.Controllers[controller1].Connected = true
	c.Connect(cart)
	c.APU.PowerOn()
	c.Reset()
	return &c
}

// apuWriteToFirstInstructionCycles is how long the APU runs from the $4017
// write power-on and reset make to the CPU's first instruction. Hardware
// takes 9-12 cycles, 9 when it has been off a while, and apu_reset
// 4017_timing accepts that. Reset makes the write after the reset sequence's
// Step, so the APU runs all 9 on its own, and Cycles and the PPU keep their
// nestest values.
const apuWriteToFirstInstructionCycles = 9

// Reset presses the reset button: the CPU's reset sequence runs now, its 7
// cycles are added to Cycles, and the PPU runs the 21 Dots they take. It is a
// soft reset, so A, X, Y, RAM and the cartridge's PRG-RAM are kept; only PC,
// SP and the I and U flags change. The PPU's registers are kept too: what the
// hardware's reset does to them is deferred (docs/plan/milestones.md). The
// controllers are kept as well, plugged in or not. The $6000 judge calls it when a test ROM asks for a reset.
//
// The APU is reset after the sequence: $4017's last value is written again
// and $4015 cleared, and the APU runs on to the first instruction. The IRQ
// line is set again last: the sequence's Step set it from the frame IRQ flag
// as it was before the reset cleared it.
//
// A reset sequence reads no opcode, so Step can't return an error here.
func (c *Console) Reset() {
	c.CPU.Reset = true
	c.Step()
	c.APU.Reset()
	// The fetch count can be ignored: Reset has just cleared the DMC's bytes
	// remaining, so these cycles fetch nothing and nothing stalls. They aren't
	// in Cycles, so they skip advanceAPU and leave no entries in an audio batch.
	c.APU.Advance(apuWriteToFirstInstructionCycles)
	c.updateIRQLine()
}

// RunFrame steps the Console until the PPU's Frame advances: it returns after
// the Step whose Dots finish the Frame, so the Console usually ends a Dot or
// a few into the next one. The Frontend runs one per 60 Hz tick (ADR 0006).
//
// On the CPU's error it stops at once and returns it. The Console stays as
// that Step left it, with the Frame's earlier instructions run, so Tooling
// sees where the error happened.
func (c *Console) RunFrame() error {
	startingFrame := c.PPU.Frame
	for startingFrame == c.PPU.Frame {
		_, err := c.Step()
		if err != nil {
			return err
		}
	}
	return nil
}

// CollectAudio attaches batch: from now on every Step, and so RunFrame and
// Reset too, appends one entry per CPU cycle it adds to Cycles, stalls
// included, holding the five channels' levels after that cycle (ADR 0006). nil
// stops collecting, and a new Console starts that way.
//
// The caller owns the batch. The Console only ever appends, so empty it, with
// batch = batch[:0], before each Frame, or it grows without end. It is wiring,
// not state: a Save state doesn't keep it, so attach it again after loading one.
func (c *Console) CollectAudio(batch *[]apu.Outputs) {
	c.audioBatch = batch
}

// Package cpu emulates the NES's 6502 CPU core. It is binary only: the NES's
// 6502 has no decimal mode, so the D flag is stored but never used.
package cpu

import (
	"fmt"
)

// CPU is the 6502's state. The exported fields are the whole architectural
// state, so Tooling can save and inspect it; the unexported fields are wiring
// (ADR 0003).
type CPU struct {
	A        uint8  // accumulator
	X        uint8  // index register X
	Y        uint8  // index register Y
	SP       uint8  // stack pointer: an offset into page $01
	PC       uint16 // program counter
	P        uint8  // status flags, one bit per Flag constant
	IRQ      bool   // the IRQ line, a level: the Console sets it, the CPU never writes it
	NMI      bool   // an NMI is pending: the Console sets it on the NMI edge, taking it clears it
	IRQDelay bool   // CLI, SEI or PLP just changed I, so the next interrupt check uses the old I
	Reset    bool   // a reset is pending: the Console sets it, taking it clears it

	bus    Bus // set by Connect
	cycles int // bus accesses so far in the current Step; always 0 between Steps
}

const (
	// Bits of the status register P.
	FlagC = 0x01 // carry: unsigned carry out of bit 7, or "no borrow" for subtraction
	FlagZ = 0x02 // zero: the last result was 0
	FlagI = 0x04 // interrupt disable
	FlagD = 0x08 // decimal: stored but ignored on the NES
	FlagB = 0x10 // break: exists only in copies of P pushed to the stack
	FlagU = 0x20 // unused bit 5: always reads as 1
	FlagV = 0x40 // overflow: signed overflow, or bit 6 of memory after BIT
	FlagN = 0x80 // negative: bit 7 of the last result

	// Arguments for the indexed addressing modes. A write always pays the
	// extra dummy read; a read pays it only when the index crosses a page.
	forRead  = false
	forWrite = true

	stackBase          = 0x0100 // the stack lives in page $01, at stackBase+SP
	irqVector   uint16 = 0xFFFE // where the IRQ and BRK handler's address is, low byte first
	resetVector uint16 = 0xFFFC // where the reset handler's address is, low byte first
	nmiVector   uint16 = 0xFFFA // where the NMI handler's address is, low byte first
)

// Bus is what the CPU reads and writes through. The CPU declares it; the
// console's memory map implements it, and tests use a fake.
type Bus interface {
	Read(addr uint16) uint8
	Write(addr uint16, v uint8)
}

// UnknownOpcodeError is returned by Step for an opcode it doesn't implement.
// Opcode and PC are the opcode byte and the address it was fetched from.
type UnknownOpcodeError struct {
	Opcode uint8
	PC     uint16
}

func (e *UnknownOpcodeError) Error() string {
	return fmt.Sprintf("unknown op $%02X at pc $%04X", e.Opcode, e.PC)
}

// Connect attaches the bus the CPU reads and writes through. Call it before
// Step.
func (c *CPU) Connect(bus Bus) {
	c.bus = bus
}

// read and write are the only ways the CPU touches the bus. The 6502 makes
// exactly one bus access per cycle, so counting accesses here gives Step its
// cycle count (ADR 0004).

func (c *CPU) read(addr uint16) uint8 {
	c.cycles++
	return c.bus.Read(addr)
}

func (c *CPU) write(addr uint16, v uint8) {
	c.cycles++
	c.bus.Write(addr, v)
}

// fetch reads the byte at PC and advances PC past it.
func (c *CPU) fetch() uint8 {
	v := c.read(c.PC)
	c.PC++
	return v
}

// fetch16 reads a 16-bit value at PC, low byte first (the 6502 is
// little-endian), and advances PC past both bytes.
func (c *CPU) fetch16() uint16 {
	low := c.fetch()
	high := c.fetch()
	return uint16(low) | uint16(high)<<8
}

// stackAddr is the address SP points at, in page $01.
func (c *CPU) stackAddr() uint16 {
	return stackBase + uint16(c.SP)
}

// push writes v to the top of the stack. The stack grows down: SP points at
// the next free byte, and wraps within page $01.
func (c *CPU) push(v uint8) {
	c.write(c.stackAddr(), v)
	c.SP--
}

// pull reads the byte above SP and moves SP up to it. The 6502 spends a cycle
// reading the current top of the stack before it increments SP, so that dummy
// read is made too.
func (c *CPU) pull() uint8 {
	c.read(c.stackAddr())
	c.SP++
	return c.read(c.stackAddr())
}

// setFlag sets flag in P when condition is true and clears it otherwise.
func (c *CPU) setFlag(flag uint8, condition bool) {
	c.P &^= flag
	if condition {
		c.P |= flag
	}
}

// setArithmeticFlags sets Z when value is zero and N from value's bit 7.
// Most instructions that produce a result call it.
func (c *CPU) setArithmeticFlags(value uint8) {
	c.setFlag(FlagZ, value == 0)
	c.setFlag(FlagN, value&FlagN != 0)
}

// addWithCarry sets A to A + value + C. It sets C when the sum carries out of
// bit 7, V when it overflows as a signed number, and N and Z from the result.
// ADC and SBC share it: SBC passes the operand's bits flipped, because
// A - M - (1-C) equals A + ^M + C.
func (c *CPU) addWithCarry(value uint8) {
	// C is bit 0, so P&FlagC is already 0 or 1.
	memPlusCarry := uint16(value) + uint16(c.P&FlagC)
	sum := uint16(c.A) + memPlusCarry
	overflow := c.A>>7 == value>>7 && c.A>>7 != uint8(sum)>>7 // same-sign inputs, sign flipped
	c.setFlag(FlagV, overflow)

	carry := sum >> 8
	c.A = uint8(sum)
	c.setArithmeticFlags(c.A)
	c.setFlag(FlagC, carry == 0x1)
}

// compare sets C, Z and N as if computing reg - value, without storing the result.
// CMP, CPX and CPY share it. V is left alone, and the carry going in is
// ignored.
func (c *CPU) compare(reg, value uint8) {
	c.setArithmeticFlags(reg - value) // uint8 wraps, like the 6502
	c.setFlag(FlagC, reg >= value)    // no borrow
}

// readModifyWrite reads the byte at addr, passes it through op, writes op's
// result back and sets N and Z from it. The 6502 writes the unmodified byte
// back while op runs, so that extra write is made too, and costs a cycle.
// The memory forms of ASL, LSR, ROL, ROR, INC and DEC share it.
func (c *CPU) readModifyWrite(addr uint16, op func(uint8) uint8) {
	value := c.read(addr)
	c.write(addr, value)
	value = op(value)
	c.write(addr, value)
	c.setArithmeticFlags(value)
}

// branch reads the signed offset at addr and, when shouldBranch is true, adds
// it to PC, which already points past the operand. A branch not taken takes 2
// cycles. A taken one dummy-reads the next opcode while it adds the offset to
// PC's low byte (3 cycles); when that crosses a page, it reads from the old
// page with the new low byte while it fixes the high byte (4 cycles), as
// absoluteIndexed does. The eight branches share it.
func (c *CPU) branch(addr uint16, shouldBranch bool) {
	offset := int8(c.read(addr)) // $80-$FF branch backward
	if shouldBranch {
		base := c.PC
		c.read(base)
		c.PC += uint16(offset) // uint16(int8) sign-extends, so a negative offset wraps PC backward
		if base&0xFF00 != c.PC&0xFF00 {
			c.read(base&0xFF00 | c.PC&0x00FF)
		}
	}
}

// interrupt is the entry sequence NMI, IRQ and BRK share, after their first two
// reads. It pushes PC, high byte first, then state (the copy of P to push), and
// jumps through vector, low byte first. Setting I keeps an IRQ from
// interrupting the handler before it is ready; NMI ignores I either way.
func (c *CPU) interrupt(state uint8, vector uint16) {
	c.push(uint8(c.PC >> 8))
	c.push(uint8(c.PC))
	c.push(state)
	c.setFlag(FlagI, true)
	low := uint16(c.read(vector))
	c.PC = uint16(c.read(vector+1))<<8 | low
}

// pollInterrupt is the one place the CPU checks for interrupts (ADR 0002), and
// runs between instructions, at the start of each Step. A pending NMI is
// taken whatever I says, and before an IRQ. An IRQ is taken when I is clear,
// except just after CLI, SEI or PLP changed I: they change it in their last
// cycle, after the 6502 has polled, so the check uses the I from before. When
// it takes an interrupt it makes the whole 7-cycle entry and returns true, and
// Step runs no instruction.
func (c *CPU) pollInterrupt() bool {
	irqAllowed := c.P&FlagI == 0
	if c.IRQDelay {
		irqAllowed = !irqAllowed // the old I: IRQDelay is set only when I changed
	}
	c.IRQDelay = false // the delay covers one check
	if c.NMI || (c.IRQ && irqAllowed) {
		vector := irqVector
		if c.NMI {
			vector = nmiVector
		}
		c.NMI = false // a latch, so taking it clears it; IRQ stays up until the device drops it
		// The 6502 fetches the opcode at PC and discards it, twice, without
		// advancing PC, so the pushed PC is where RTI resumes.
		c.read(c.PC)
		c.read(c.PC)
		c.interrupt(c.P|FlagU, vector) // B clear: only BRK pushes it set
		return true
	}
	return false
}

// pollReset takes a pending reset, and runs at the start of each Step, before
// the interrupt check: a reset wins over everything. When it takes one it makes
// the whole 7-cycle sequence and returns true, and Step runs no instruction.
//
// Reset runs the interrupt entry's cycles, but the reset holds the bus in read
// mode, so the three pushes become reads. SP still moves down 3 and the stack
// is left as it was. A, X, Y and the other flags are kept, so power-on is a
// zeroed CPU plus a reset: SP $FD and P $24, as nestest's first line has.
func (c *CPU) pollReset() bool {
	if c.Reset {
		c.Reset = false // a latch, like NMI: taking it clears it
		// The discarded opcode fetches, as for an interrupt.
		c.read(c.PC)
		c.read(c.PC)
		for range 3 {
			c.read(c.stackAddr()) // where a push would write, read and discarded
			c.SP--
		}
		// U always reads as 1, so it is set here as PLP sets it; a zeroed CPU
		// would otherwise keep it clear until its first PLP.
		c.setFlag(FlagI|FlagU, true)
		low := uint16(c.read(resetVector))
		c.PC = uint16(c.read(resetVector+1))<<8 | low
		return true
	}

	return false
}

// Step runs one instruction, or takes a pending reset or interrupt instead, and
// returns how many cycles it took, which is the number of bus accesses it made
// (ADR 0004). For an opcode it doesn't implement, Step returns 0 cycles and an
// *UnknownOpcodeError, and leaves the CPU as it was.
//
// Each case is one opcode: an addressing mode works out where the operand is,
// and the operation decides what to do with it. JSR, RTS, BRK and RTI are the
// exception: they interleave their fetches with stack accesses, so they make
// all their own (ADR 0004).
func (c *CPU) Step() (int, error) {
	defer func() { c.cycles = 0 }() // cycles is 0 between Steps, on every return path
	pc := c.PC                      // kept to undo the opcode fetch for an unknown opcode

	if c.pollReset() {
		return c.cycles, nil
	}

	irqBackup := c.IRQDelay // pollInterrupt clears it; kept to restore for an unknown opcode
	if c.pollInterrupt() {
		return c.cycles, nil
	}

	opcode := c.fetch()

	switch opcode {
	// Loads
	case 0xA9: // LDA - Load Accumulator immediate
		c.lda(c.immediate())
	case 0xA5: // LDA - Load Accumulator zero page
		c.lda(c.zeroPage())
	case 0xB5: // LDA - Load Accumulator zero page,X
		c.lda(c.zeroPageIndexed(c.X))
	case 0xAD: // LDA - Load Accumulator absolute
		c.lda(c.absolute())
	case 0xBD: // LDA - Load Accumulator absolute X
		c.lda(c.absoluteIndexed(c.X, forRead))
	case 0xB9: // LDA - Load Accumulator absolute Y
		c.lda(c.absoluteIndexed(c.Y, forRead))
	case 0xA1: // LDA - Load Accumulator indirect X
		c.lda(c.indirectX())
	case 0xB1: // LDA - Load Accumulator indirect Y
		c.lda(c.indirectY(forRead))
	case 0xA2: // LDX - Load X register immediate
		c.ldx(c.immediate())
	case 0xA6: // LDX - Load X register zero page
		c.ldx(c.zeroPage())
	case 0xB6: // LDX - Load X register zero page Y
		c.ldx(c.zeroPageIndexed(c.Y))
	case 0xAE: // LDX - Load X register absolute
		c.ldx(c.absolute())
	case 0xBE: // LDX - Load X register absolute Y
		c.ldx(c.absoluteIndexed(c.Y, forRead))
	case 0xA0: // LDY - Load Y register immediate
		c.ldy(c.immediate())
	case 0xA4: // LDY - Load Y register zero page
		c.ldy(c.zeroPage())
	case 0xB4: // LDY - Load Y register zero page X
		c.ldy(c.zeroPageIndexed(c.X))
	case 0xAC: // LDY - Load Y register absolute
		c.ldy(c.absolute())
	case 0xBC: // LDY - Load Y register absolute X
		c.ldy(c.absoluteIndexed(c.X, forRead))
	// Stores
	case 0x85: // STA - Store value from Accumulator zero page
		c.sta(c.zeroPage())
	case 0x95: // STA - Store value from Accumulator zero page X
		c.sta(c.zeroPageIndexed(c.X))
	case 0x8D: // STA - Store value from Accumulator absolute
		c.sta(c.absolute())
	case 0x9D: // STA - Store value from Accumulator absolute X
		c.sta(c.absoluteIndexed(c.X, forWrite))
	case 0x99: // STA - Store value from Accumulator absolute Y
		c.sta(c.absoluteIndexed(c.Y, forWrite))
	case 0x81: // STA - Store value from Accumulator indirect X
		c.sta(c.indirectX())
	case 0x91: // STA - Store value from Accumulator indirect Y
		c.sta(c.indirectY(forWrite))
	case 0x86: // STX - Store value from X register zero page
		c.stx(c.zeroPage())
	case 0x96: // STX - Store value from X register zero page Y
		c.stx(c.zeroPageIndexed(c.Y))
	case 0x8E: // STX - Store value from X register absolute
		c.stx(c.absolute())
	case 0x84: // STY - Store value from Y register zero page
		c.sty(c.zeroPage())
	case 0x94: // STY - Store value from Y register zero page X
		c.sty(c.zeroPageIndexed(c.X))
	case 0x8C: // STY - Store value from Y register absolute
		c.sty(c.absolute())
	// Register transfers
	case 0xAA: // TAX - Transfer A to X
		c.implied(c.tax)
	case 0xA8: // TAY - Transfer A to Y
		c.implied(c.tay)
	case 0x8A: // TXA - Transfer X to A
		c.implied(c.txa)
	case 0x98: // TYA - Transfer Y to A
		c.implied(c.tya)
	case 0xBA: // TSX - Transfer SP to X
		c.implied(c.tsx)
	case 0x9A: // TXS - Transfer X to SP
		c.implied(c.txs)
	// Flag sets and clears
	case 0x18: // CLC - Clear carry flag
		c.implied(c.clc)
	case 0x38: // SEC - Set carry flag
		c.implied(c.sec)
	case 0x58: // CLI - Clear interrupt disable
		c.implied(c.cli)
	case 0x78: // SEI - Set interrupt disable
		c.implied(c.sei)
	case 0xB8: // CLV - Clear overflow flag
		c.implied(c.clv)
	case 0xD8: // CLD - Clear decimal flag
		c.implied(c.cld)
	case 0xF8: // SED - Set decimal flag
		c.implied(c.sed)
	// Increments and decrements
	case 0xE8: // INX - Increment X register
		c.implied(c.inx)
	case 0xC8: // INY - Increment Y register
		c.implied(c.iny)
	case 0xCA: // DEX - Decrement X register
		c.implied(c.dex)
	case 0x88: // DEY - Decrement Y register
		c.implied(c.dey)
	// No operation
	case 0xEA: // NOP - No operation
		c.implied(c.nop)
	// Stack
	case 0x48: // PHA - Push A
		c.implied(c.pha)
	case 0x08: // PHP - Push Processor Status
		c.implied(c.php)
	case 0x68: // PLA - Pull A
		c.implied(c.pla)
	case 0x28: // PLP - Pull Processor Status
		c.implied(c.plp)
	// Arithmetic
	case 0x69: // ADC - Add with Carry immediate
		c.adc(c.immediate())
	case 0x65: // ADC - Add with Carry zero page
		c.adc(c.zeroPage())
	case 0x75: // ADC - Add with Carry zero page,X
		c.adc(c.zeroPageIndexed(c.X))
	case 0x6D: // ADC - Add with Carry absolute
		c.adc(c.absolute())
	case 0x7D: // ADC - Add with Carry absolute X
		c.adc(c.absoluteIndexed(c.X, forRead))
	case 0x79: // ADC - Add with Carry absolute Y
		c.adc(c.absoluteIndexed(c.Y, forRead))
	case 0x61: // ADC - Add with Carry indirect X
		c.adc(c.indirectX())
	case 0x71: // ADC - Add with Carry indirect Y
		c.adc(c.indirectY(forRead))
	case 0xE9: // SBC - Subtract with Carry immediate
		c.sbc(c.immediate())
	case 0xE5: // SBC - Subtract with Carry zero page
		c.sbc(c.zeroPage())
	case 0xF5: // SBC - Subtract with Carry zero page,X
		c.sbc(c.zeroPageIndexed(c.X))
	case 0xED: // SBC - Subtract with Carry absolute
		c.sbc(c.absolute())
	case 0xFD: // SBC - Subtract with Carry absolute X
		c.sbc(c.absoluteIndexed(c.X, forRead))
	case 0xF9: // SBC - Subtract with Carry absolute Y
		c.sbc(c.absoluteIndexed(c.Y, forRead))
	case 0xE1: // SBC - Subtract with Carry indirect X
		c.sbc(c.indirectX())
	case 0xF1: // SBC - Subtract with Carry indirect Y
		c.sbc(c.indirectY(forRead))
	// Logic
	case 0x29: // AND - Bitwise AND immediate
		c.and(c.immediate())
	case 0x25: // AND - Bitwise AND zero page
		c.and(c.zeroPage())
	case 0x35: // AND - Bitwise AND zero page,X
		c.and(c.zeroPageIndexed(c.X))
	case 0x2D: // AND - Bitwise AND absolute
		c.and(c.absolute())
	case 0x3D: // AND - Bitwise AND absolute X
		c.and(c.absoluteIndexed(c.X, forRead))
	case 0x39: // AND - Bitwise AND absolute Y
		c.and(c.absoluteIndexed(c.Y, forRead))
	case 0x21: // AND - Bitwise AND indirect X
		c.and(c.indirectX())
	case 0x31: // AND - Bitwise AND indirect Y
		c.and(c.indirectY(forRead))
	case 0x09: // ORA - Bitwise OR immediate
		c.ora(c.immediate())
	case 0x05: // ORA - Bitwise OR zero page
		c.ora(c.zeroPage())
	case 0x15: // ORA - Bitwise OR zero page,X
		c.ora(c.zeroPageIndexed(c.X))
	case 0x0D: // ORA - Bitwise OR absolute
		c.ora(c.absolute())
	case 0x1D: // ORA - Bitwise OR absolute X
		c.ora(c.absoluteIndexed(c.X, forRead))
	case 0x19: // ORA - Bitwise OR absolute Y
		c.ora(c.absoluteIndexed(c.Y, forRead))
	case 0x01: // ORA - Bitwise OR indirect X
		c.ora(c.indirectX())
	case 0x11: // ORA - Bitwise OR indirect Y
		c.ora(c.indirectY(forRead))
	case 0x49: // EOR - Bitwise Exclusive OR immediate
		c.eor(c.immediate())
	case 0x45: // EOR - Bitwise Exclusive OR zero page
		c.eor(c.zeroPage())
	case 0x55: // EOR - Bitwise Exclusive OR zero page,X
		c.eor(c.zeroPageIndexed(c.X))
	case 0x4D: // EOR - Bitwise Exclusive OR absolute
		c.eor(c.absolute())
	case 0x5D: // EOR - Bitwise Exclusive OR absolute X
		c.eor(c.absoluteIndexed(c.X, forRead))
	case 0x59: // EOR - Bitwise Exclusive OR absolute Y
		c.eor(c.absoluteIndexed(c.Y, forRead))
	case 0x41: // EOR - Bitwise Exclusive OR indirect X
		c.eor(c.indirectX())
	case 0x51: // EOR - Bitwise Exclusive OR indirect Y
		c.eor(c.indirectY(forRead))
	// Compares
	case 0xC9: // CMP - Compare accumulator against memory value immediate
		c.cmp(c.immediate())
	case 0xC5: // CMP - Compare accumulator against memory value zero page
		c.cmp(c.zeroPage())
	case 0xD5: // CMP - Compare accumulator against memory value zero page,X
		c.cmp(c.zeroPageIndexed(c.X))
	case 0xCD: // CMP - Compare accumulator against memory value absolute
		c.cmp(c.absolute())
	case 0xDD: // CMP - Compare accumulator against memory value absolute X
		c.cmp(c.absoluteIndexed(c.X, forRead))
	case 0xD9: // CMP - Compare accumulator against memory value absolute Y
		c.cmp(c.absoluteIndexed(c.Y, forRead))
	case 0xC1: // CMP - Compare accumulator against memory value indirect X
		c.cmp(c.indirectX())
	case 0xD1: // CMP - Compare accumulator against memory value indirect Y
		c.cmp(c.indirectY(forRead))
	case 0xE0: // CPX - Compare X register against memory value immediate
		c.cpx(c.immediate())
	case 0xE4: // CPX - Compare X register against memory value zero page
		c.cpx(c.zeroPage())
	case 0xEC: // CPX - Compare X register against memory value absolute
		c.cpx(c.absolute())
	case 0xC0: // CPY - Compare Y register against memory value immediate
		c.cpy(c.immediate())
	case 0xC4: // CPY - Compare Y register against memory value zero page
		c.cpy(c.zeroPage())
	case 0xCC: // CPY - Compare Y register against memory value absolute
		c.cpy(c.absolute())
	// Bit test
	case 0x24: // BIT - Bit Test zero page
		c.bit(c.zeroPage())
	case 0x2C: // BIT - Bit Test absolute
		c.bit(c.absolute())
	// Shifts and rotates: read-modify-write on memory, or on A
	case 0x0A: // ASL - Arithmetic Shift Left accumulator
		c.accumulator(c.shiftLeft)
	case 0x06: // ASL - Arithmetic Shift Left zero page
		c.asl(c.zeroPage())
	case 0x16: // ASL - Arithmetic Shift Left zero page X
		c.asl(c.zeroPageIndexed(c.X))
	case 0x0E: // ASL - Arithmetic Shift Left absolute
		c.asl(c.absolute())
	case 0x1E: // ASL - Arithmetic Shift Left absolute X
		c.asl(c.absoluteIndexed(c.X, forWrite))
	case 0x4A: // LSR - Logical Shift Right accumulator
		c.accumulator(c.shiftRight)
	case 0x46: // LSR - Logical Shift Right zero page
		c.lsr(c.zeroPage())
	case 0x56: // LSR - Logical Shift Right zero page X
		c.lsr(c.zeroPageIndexed(c.X))
	case 0x4E: // LSR - Logical Shift Right absolute
		c.lsr(c.absolute())
	case 0x5E: // LSR - Logical Shift Right absolute X
		c.lsr(c.absoluteIndexed(c.X, forWrite))
	case 0x2A: // ROL - Rotate Left accumulator
		c.accumulator(c.rotateLeft)
	case 0x26: // ROL - Rotate Left zero page
		c.rol(c.zeroPage())
	case 0x36: // ROL - Rotate Left zero page X
		c.rol(c.zeroPageIndexed(c.X))
	case 0x2E: // ROL - Rotate Left absolute
		c.rol(c.absolute())
	case 0x3E: // ROL - Rotate Left absolute X
		c.rol(c.absoluteIndexed(c.X, forWrite))
	case 0x6A: // ROR - Rotate Right accumulator
		c.accumulator(c.rotateRight)
	case 0x66: // ROR - Rotate Right zero page
		c.ror(c.zeroPage())
	case 0x76: // ROR - Rotate Right zero page X
		c.ror(c.zeroPageIndexed(c.X))
	case 0x6E: // ROR - Rotate Right absolute
		c.ror(c.absolute())
	case 0x7E: // ROR - Rotate Right absolute X
		c.ror(c.absoluteIndexed(c.X, forWrite))
	// Memory increments and decrements: read-modify-write
	case 0xE6: // INC - Increment memory zero page
		c.inc(c.zeroPage())
	case 0xF6: // INC - Increment memory zero page X
		c.inc(c.zeroPageIndexed(c.X))
	case 0xEE: // INC - Increment memory absolute
		c.inc(c.absolute())
	case 0xFE: // INC - Increment memory absolute X
		c.inc(c.absoluteIndexed(c.X, forWrite))
	case 0xC6: // DEC - Decrement memory zero page
		c.dec(c.zeroPage())
	case 0xD6: // DEC - Decrement memory zero page X
		c.dec(c.zeroPageIndexed(c.X))
	case 0xCE: // DEC - Decrement memory absolute
		c.dec(c.absolute())
	case 0xDE: // DEC - Decrement memory absolute X
		c.dec(c.absoluteIndexed(c.X, forWrite))
	// Branches: relative, a signed offset read like an immediate operand
	case 0x90: // BCC - Branch if carry clear
		c.bcc(c.immediate())
	case 0xB0: // BCS - Branch if carry set
		c.bcs(c.immediate())
	case 0xF0: // BEQ - Branch if equal
		c.beq(c.immediate())
	case 0xD0: // BNE - Branch if not equal
		c.bne(c.immediate())
	case 0x30: // BMI - Branch if minus
		c.bmi(c.immediate())
	case 0x10: // BPL - Branch if plus
		c.bpl(c.immediate())
	case 0x70: // BVS - Branch if overflow set
		c.bvs(c.immediate())
	case 0x50: // BVC - Branch if overflow clear
		c.bvc(c.immediate())
	// Jumps and subroutines
	case 0x4C: // JMP - Jump absolute
		c.jmp(c.absolute())
	case 0x6C: // JMP - Jump indirect
		c.jmp(c.indirect())
	case 0x20: // JSR - Jump to subroutine
		c.jsr()
	case 0x60: // RTS - Return from subroutine
		c.rts()
	// Interrupts
	case 0x00: // BRK - Break (software IRQ)
		c.brk()
	case 0x40: // RTI - Return from interrupt
		c.rti()
	default:
		c.PC = pc
		c.IRQDelay = irqBackup
		return 0, &UnknownOpcodeError{opcode, c.PC}
	}
	// fetch and the addressing mode have already moved PC past the instruction,
	// or a branch or jump has set it to its target.
	return c.cycles, nil
}

// Addressing modes. Each one fetches its operand bytes (advancing PC), makes
// the dummy reads the real 6502 makes, and returns the address the operation
// should use (ADR 0004).

// immediate returns the address of the operand byte itself, so the operation
// reads it like any other address.
func (c *CPU) immediate() uint16 {
	addr := c.PC // the operand byte is the data
	c.PC++
	return addr
}

// zeroPage uses a one-byte operand as an address in page zero ($0000-$00FF).
func (c *CPU) zeroPage() uint16 {
	return uint16(c.fetch())
}

// zeroPageIndexed adds index to a zero-page base. The sum is a uint8, so it
// wraps within page zero. The 6502 reads the unindexed base while it adds,
// which costs a cycle.
func (c *CPU) zeroPageIndexed(index uint8) uint16 {
	base := c.fetch()
	c.read(uint16(base))
	return uint16(base + index)
}

// absolute uses a two-byte operand as a full 16-bit address.
func (c *CPU) absolute() uint16 {
	return c.fetch16()
}

// absoluteIndexed adds index to a 16-bit base. The 6502 adds to the low byte
// first, and reads from the base's page with the new low byte while it fixes
// up the high byte. When the index crosses a page, that read is from the wrong
// address and costs an extra cycle. A write always makes that read (forWrite);
// a read makes it only on a page cross (forRead).
func (c *CPU) absoluteIndexed(index uint8, readOrWrite bool) uint16 {
	base := c.fetch16()
	addr := base + uint16(index)
	if (base&0xFF00 != addr&0xFF00) || readOrWrite {
		c.read(base&0xFF00 | addr&0x00FF)
	}
	return (addr)
}

// indirectX, written (zp,X): adds X to a zero-page operand and reads a 16-bit
// address from there. Both pointer bytes wrap within page zero. The 6502 reads
// the operand address while it adds X.
func (c *CPU) indirectX() uint16 {
	operand := c.fetch()
	c.read(uint16(operand))
	low := c.read(uint16(operand+c.X) & 0xFF)
	high := c.read(uint16(operand+c.X+1) & 0xFF)
	return uint16(low) | uint16(high)<<8
}

// indirectY, written (zp),Y: reads a 16-bit address from a zero-page pointer
// (its high byte wraps within page zero), then adds Y. The page-cross dummy
// read works as in absoluteIndexed.
func (c *CPU) indirectY(readOrWrite bool) uint16 {
	operand := c.fetch()
	pointerLow := c.read(uint16(operand))
	pointerHigh := c.read(uint16(operand+1) & 0xFF)
	base := (uint16(pointerLow) | uint16(pointerHigh)<<8)
	addr := (uint16(pointerLow) | uint16(pointerHigh)<<8) + uint16(c.Y)
	if base&0xFF00 != addr&0xFF00 || readOrWrite {
		c.read(base&0xFF00 | addr&0x00FF)
	}
	return addr
}

// implied is for instructions with no operand, so it has no address to
// return; it runs op itself. The 6502 still reads the byte after the opcode,
// but PC stays put, because that byte is the next instruction.
func (c *CPU) implied(op func()) {
	c.read(c.PC) // dummy read without advancing PC
	op()
}

// accumulator is the shifts' and rotates' form that works on A instead of
// memory, so like implied it has no address to return. It applies op to A and
// sets N and Z from the result. Like implied, it dummy-reads the byte after the
// opcode without consuming it. It makes no write, so it takes 2 cycles where
// readModifyWrite takes at least 5.
func (c *CPU) accumulator(op func(uint8) uint8) {
	c.read(c.PC)
	c.A = op(c.A)
	c.setArithmeticFlags(c.A)
}

// indirect, written (abs), is JMP's alone: it reads a 16-bit address from a
// 16-bit pointer. The 6502 increments only the pointer's low byte to reach the
// high byte, so a pointer at $xxFF reads its high byte from $xx00, not from the
// next page. Programs depend on this bug, so it is kept.
func (c *CPU) indirect() uint16 {
	operand := c.fetch16()
	low := c.read(operand)
	high := c.read(operand&0xFF00 | (operand+1)&0x00FF) // the carry out of the low byte is lost
	return uint16(low) | uint16(high)<<8
}

// Operations. Each takes the address its addressing mode returned (implied
// operations, JSR and RTS take none) and does its own reads and writes. The shifts and
// rotates are split differently: each is a function from the old value to the
// new one, so accumulator and readModifyWrite can share it.

// Loads set N and Z from the loaded value.

func (c *CPU) lda(addr uint16) {
	c.A = c.read(addr)
	c.setArithmeticFlags(c.A)
}

func (c *CPU) ldx(addr uint16) {
	c.X = c.read(addr)
	c.setArithmeticFlags(c.X)
}

func (c *CPU) ldy(addr uint16) {
	c.Y = c.read(addr)
	c.setArithmeticFlags(c.Y)
}

// Stores write a register to memory and change no flags.

func (c *CPU) sta(addr uint16) {
	c.write(addr, c.A)
}

func (c *CPU) stx(addr uint16) {
	c.write(addr, c.X)
}

func (c *CPU) sty(addr uint16) {
	c.write(addr, c.Y)
}

// Transfers copy one register to another and set N and Z from the copy.

func (c *CPU) tax() {
	c.X = c.A
	c.setArithmeticFlags(c.X)
}

func (c *CPU) tay() {
	c.Y = c.A
	c.setArithmeticFlags(c.Y)
}

func (c *CPU) txa() {
	c.A = c.X
	c.setArithmeticFlags(c.A)
}

func (c *CPU) tya() {
	c.A = c.Y
	c.setArithmeticFlags(c.A)
}

func (c *CPU) tsx() {
	c.X = c.SP
	c.setArithmeticFlags(c.X)
}

// txs is the one transfer that sets no flags.
func (c *CPU) txs() {
	c.SP = c.X
}

// Flag sets and clears change only their own flag.

func (c *CPU) clc() {
	c.P &^= FlagC
}

func (c *CPU) sec() {
	c.P |= FlagC
}

// cli and sei change I in their last cycle, after the 6502 has polled for
// interrupts, so the next poll still sees the old I. When they change it, they
// set IRQDelay to say so; when I is already as asked, there's nothing to delay.
func (c *CPU) cli() {
	if c.P&FlagI != 0 {
		c.IRQDelay = true
		c.P &^= FlagI
	}
}

func (c *CPU) sei() {
	if c.P&FlagI == 0 {
		c.IRQDelay = true
		c.P |= FlagI
	}
}

func (c *CPU) clv() {
	c.P &^= FlagV
}

func (c *CPU) cld() {
	c.P &^= FlagD
}

func (c *CPU) sed() {
	c.P |= FlagD
}

// Increments and decrements wrap at 8 bits ($FF+1 is $00) and set N and Z.

func (c *CPU) inx() {
	c.X++
	c.setArithmeticFlags(c.X)
}

func (c *CPU) iny() {
	c.Y++
	c.setArithmeticFlags(c.Y)
}

func (c *CPU) dex() {
	c.X--
	c.setArithmeticFlags(c.X)
}

func (c *CPU) dey() {
	c.Y--
	c.setArithmeticFlags(c.Y)
}

// nop is the official NOP, $EA. The unofficial NOPs are not implemented.
func (c *CPU) nop() {}

func (c *CPU) pha() {
	c.push(c.A)
}

// php pushes P with B and bit 5 set. B exists only in the pushed copy.
func (c *CPU) php() {
	c.push(c.P | FlagB | FlagU)
}

// pla pulls into A and sets N and Z from it.
func (c *CPU) pla() {
	c.A = c.pull()
	c.setArithmeticFlags(c.A)
}

// plp pulls P, but ignores the pulled B and bit 5: B stays clear and bit 5
// stays set. Like cli and sei, it changes I after the poll, so a changed I sets
// IRQDelay.
func (c *CPU) plp() {
	flags := c.pull()
	if flags&FlagI != c.P&FlagI {
		c.IRQDelay = true
	}
	c.P = flags&^FlagB | FlagU
}

// adc adds the operand and the carry to A.
func (c *CPU) adc(addr uint16) {
	c.addWithCarry(c.read(addr))
}

// sbc subtracts the operand from A, and one more when C is clear (a borrow).
// See addWithCarry for why flipping the operand works.
func (c *CPU) sbc(addr uint16) {
	c.addWithCarry(^c.read(addr))
}

// The logic operations combine the operand into A bit by bit and set N and Z
// from the result.

func (c *CPU) and(addr uint16) {
	value := c.read(addr)
	c.A = c.A & value
	c.setArithmeticFlags(c.A)
}

func (c *CPU) ora(addr uint16) {
	value := c.read(addr)
	c.A = c.A | value
	c.setArithmeticFlags(c.A)
}

func (c *CPU) eor(addr uint16) {
	value := c.read(addr)
	c.A = c.A ^ value
	c.setArithmeticFlags(c.A)
}

// The compares set C, Z and N from register - operand and change no register.

func (c *CPU) cmp(addr uint16) {
	value := c.read(addr)
	c.compare(c.A, value)
}

func (c *CPU) cpx(addr uint16) {
	value := c.read(addr)
	c.compare(c.X, value)
}

func (c *CPU) cpy(addr uint16) {
	value := c.read(addr)
	c.compare(c.Y, value)
}

// bit sets Z when A AND the operand is zero, and copies the operand's bits 7
// and 6 into N and V. A is unchanged.
func (c *CPU) bit(addr uint16) {
	value := c.read(addr)
	c.setFlag(FlagZ, c.A&value == 0)
	c.P = c.P &^ (FlagN | FlagV)
	c.P = c.P | value&FlagN
	c.P = c.P | value&FlagV
}

// The shifts and rotates move every bit one place. The bit shifted out goes
// into C. A shift brings in a 0; a rotate brings in the old C, so nine bits (the
// byte plus C) rotate together. All four set N and Z from the result.

func (c *CPU) asl(addr uint16) {
	c.readModifyWrite(addr, c.shiftLeft)
}

// shiftLeft is ASL's step: bit 7 goes into C, and bit 0 becomes 0.
func (c *CPU) shiftLeft(value uint8) uint8 {
	c.setFlag(FlagC, value>>7 == 1)
	return value << 1
}

func (c *CPU) lsr(addr uint16) {
	c.readModifyWrite(addr, c.shiftRight)
}

// shiftRight is LSR's step: bit 0 goes into C, and bit 7 becomes 0, so the
// result is never negative.
func (c *CPU) shiftRight(value uint8) uint8 {
	c.setFlag(FlagC, value&1 == 1)
	return value >> 1
}

func (c *CPU) rol(addr uint16) {
	c.readModifyWrite(addr, c.rotateLeft)
}

// rotateLeft is ROL's step: bit 7 goes into C, and the old C becomes bit 0.
func (c *CPU) rotateLeft(value uint8) uint8 {
	carry := c.P & FlagC // read before setFlag replaces it; C is bit 0, so this is 0 or 1
	c.setFlag(FlagC, value>>7 == 1)
	return value<<1 | carry
}

func (c *CPU) ror(addr uint16) {
	c.readModifyWrite(addr, c.rotateRight)
}

// rotateRight is ROR's step: bit 0 goes into C, and the old C becomes bit 7.
func (c *CPU) rotateRight(value uint8) uint8 {
	carry := c.P & FlagC // read before setFlag replaces it; 0 or 1, as in rotateLeft
	c.setFlag(FlagC, value&1 == 1)
	return value>>1 | carry<<7
}

// The memory increments and decrements wrap at 8 bits and set N and Z, like
// INX and DEX. Unlike the shifts, they never touch C, and they have no
// accumulator form.

func (c *CPU) inc(addr uint16) {
	c.readModifyWrite(addr, func(value uint8) uint8 { return value + 1 })
}

func (c *CPU) dec(addr uint16) {
	c.readModifyWrite(addr, func(value uint8) uint8 { return value - 1 })
}

// The branches each test one flag, and branch when it is set or when it is
// clear. They change no flags.

func (c *CPU) bcc(addr uint16) {
	c.branch(addr, c.P&FlagC == 0)
}

func (c *CPU) bcs(addr uint16) {
	c.branch(addr, c.P&FlagC != 0)
}

func (c *CPU) beq(addr uint16) {
	c.branch(addr, c.P&FlagZ != 0)
}

func (c *CPU) bne(addr uint16) {
	c.branch(addr, c.P&FlagZ == 0)
}

func (c *CPU) bmi(addr uint16) {
	c.branch(addr, c.P&FlagN != 0)
}

func (c *CPU) bpl(addr uint16) {
	c.branch(addr, c.P&FlagN == 0)
}

func (c *CPU) bvs(addr uint16) {
	c.branch(addr, c.P&FlagV != 0)
}

func (c *CPU) bvc(addr uint16) {
	c.branch(addr, c.P&FlagV == 0)
}

// jmp sets PC to the address its mode returned: the operand for absolute, the
// pointed-to address for indirect.
func (c *CPU) jmp(addr uint16) {
	c.PC = addr
}

// jsr pushes a return address and jumps to its operand. It fetches the
// operand's low byte, dummy-reads the stack, pushes PC high byte first, and
// only then fetches the high byte. PC is still on that high byte while it
// pushes, so the pushed address is JSR's own last byte, one short of the next
// instruction; rts adds the 1 back.
func (c *CPU) jsr() {
	low := uint16(c.fetch())
	c.read(c.stackAddr()) // dummy read while the 6502 holds the low byte
	c.push(uint8(c.PC >> 8))
	c.push(uint8(c.PC))
	high := uint16(c.fetch())
	c.PC = high<<8 | low
}

// rts pulls the address jsr pushed, low byte first, and jumps one past it. It
// dummy-reads the byte after its opcode, as implied does, and the stack top
// once before both pulls, so it can't use pull, which makes that read every
// time. It dummy-reads the pulled address while it adds 1.
func (c *CPU) rts() {
	c.read(c.PC)
	c.read(c.stackAddr())
	c.SP++
	low := uint16(c.read(c.stackAddr()))
	c.SP++
	high := uint16(c.read(c.stackAddr()))
	c.PC = high<<8 | low
	c.read(c.PC)
	c.PC++
}

// brk is a software IRQ. Its fetch skips the byte after the opcode, a padding
// byte, so the pushed return address is two past the opcode. It pushes P with B
// set: BRK shares the IRQ vector, and B is how the handler tells them apart.
func (c *CPU) brk() {
	c.fetch()
	c.interrupt(c.P|FlagB|FlagU, irqVector)
}

// rti undoes interrupt's pushes: it pulls P, then PC low byte first, and
// resumes at the pulled address. Unlike rts there's no +1, because interrupt
// pushed the real return address. Like rts, it dummy-reads the byte after its
// opcode and the stack top once before its pulls, so it can't use pull. It
// treats the pulled P as plp does, but never sets IRQDelay: RTI changes I early
// enough that the next poll already sees the new I.
func (c *CPU) rti() {
	c.read(c.PC)
	c.read(c.stackAddr())
	c.SP++
	flags := c.read(c.stackAddr())
	c.P = flags&^FlagB | FlagU
	c.SP++
	low := c.read(c.stackAddr())
	c.SP++
	high := c.read(c.stackAddr())
	c.PC = uint16(high)<<8 | uint16(low)
}

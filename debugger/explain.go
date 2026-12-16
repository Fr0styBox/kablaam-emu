package debugger

// This file is the explain line's text for the CPU and PPU trays: what each
// register and instruction is, in plain words (docs/design/ui.md, 2,
// Layout).

import (
	"fmt"

	"github.com/seanscott00/kablaam-emu/internal/widget"
	"github.com/seanscott00/kablaam-emu/nes/cpu"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// mnemonics says what each of the 56 official instructions does.
var mnemonics = map[string]string{
	"ADC": "add memory and carry to A",
	"AND": "AND memory into A",
	"ASL": "shift left one bit",
	"BCC": "branch if carry is clear",
	"BCS": "branch if carry is set",
	"BEQ": "branch if the last result was zero",
	"BIT": "test bits of memory against A",
	"BMI": "branch if the last result was negative",
	"BNE": "branch if the last result wasn't zero",
	"BPL": "branch if the last result was positive",
	"BRK": "break: push PC and P, then jump through the IRQ vector",
	"BVC": "branch if overflow is clear",
	"BVS": "branch if overflow is set",
	"CLC": "clear carry",
	"CLD": "clear decimal mode",
	"CLI": "allow IRQs",
	"CLV": "clear overflow",
	"CMP": "compare A with memory",
	"CPX": "compare X with memory",
	"CPY": "compare Y with memory",
	"DEC": "subtract one from memory",
	"DEX": "subtract one from X",
	"DEY": "subtract one from Y",
	"EOR": "exclusive-OR memory into A",
	"INC": "add one to memory",
	"INX": "add one to X",
	"INY": "add one to Y",
	"JMP": "jump",
	"JSR": "call a subroutine",
	"LDA": "load A from memory",
	"LDX": "load X from memory",
	"LDY": "load Y from memory",
	"LSR": "shift right one bit",
	"NOP": "do nothing",
	"ORA": "OR memory into A",
	"PHA": "push A onto the stack",
	"PHP": "push P onto the stack",
	"PLA": "pull A from the stack",
	"PLP": "pull P from the stack",
	"ROL": "rotate left one bit, through carry",
	"ROR": "rotate right one bit, through carry",
	"RTI": "return from an interrupt",
	"RTS": "return from a subroutine",
	"SBC": "subtract memory and borrow from A",
	"SEC": "set carry",
	"SED": "set decimal mode, which the NES's CPU ignores",
	"SEI": "block IRQs",
	"STA": "store A to memory",
	"STX": "store X to memory",
	"STY": "store Y to memory",
	"TAX": "copy A to X",
	"TAY": "copy A to Y",
	"TSX": "copy SP to X",
	"TXA": "copy X to A",
	"TXS": "copy X to SP",
	"TYA": "copy Y to A",
}

// modes says how each addressing mode finds its operand.
var modes = map[cpu.Mode]string{
	cpu.Implied:     "Implied: the instruction names what it works on.",
	cpu.Accumulator: "Accumulator: it works on A.",
	cpu.Immediate:   "Immediate: the value itself, not an address.",
	cpu.ZeroPage:    "Zero page: a one-byte address, $0000-$00FF.",
	cpu.ZeroPageX:   "Zero page,X: the address plus X, within page zero.",
	cpu.ZeroPageY:   "Zero page,Y: the address plus Y, within page zero.",
	cpu.Absolute:    "Absolute: a two-byte address.",
	cpu.AbsoluteX:   "Absolute,X: the address plus X.",
	cpu.AbsoluteY:   "Absolute,Y: the address plus Y.",
	cpu.Indirect:    "Indirect: jump to the address stored at this one.",
	cpu.IndirectX:   "(Zero page,X): a pointer in page zero, at the address plus X.",
	cpu.IndirectY:   "(Zero page),Y: a pointer in page zero, plus Y.",
	cpu.Relative:    "Relative: a jump of -128 to 127 bytes, shown as where it lands.",
}

// registers says what the hardware registers a game reads and writes most
// are, named as the hardware names them.
var registers = map[uint16]string{
	0x2000: "PPUCTRL: bit 7 turns on the NMI at the start of vblank.",
	0x2001: "PPUMASK: turns the background and sprites on and off.",
	0x2002: "PPUSTATUS: reading it clears the vblank flag and W.",
	0x2003: "OAMADDR: where OAMDATA reads and writes in OAM.",
	0x2004: "OAMDATA: reads or writes OAM at OAMADDR.",
	0x2005: "PPUSCROLL: two writes set the scroll, X then Y.",
	0x2006: "PPUADDR: two writes set V, the PPU's address.",
	0x2007: "PPUDATA: reads or writes the PPU's memory at V.",
	0x4014: "OAMDMA: a write copies a page of memory into OAM.",
	0x4015: "the APU's status: which channels are on, and its IRQs.",
	0x4016: "the controller port 1, and the strobe for both.",
	0x4017: "the controller port 2 on a read; the APU's frame counter on a write.",
}

// InstructionExplanation is the explain line for a Disassembly line: the
// instruction and what it does, then the hardware register it names, or how
// its addressing mode finds its operand.
func InstructionExplanation(l DisasmLine) widget.Explanation {
	text := l.Instruction()
	inst, ok := cpu.Decode(l.Bytes[0])
	if !ok {
		return widget.Explanation{
			First:  text + ": not an official opcode.",
			Second: "This emulator stops if it runs this byte, so it is likely data.",
		}
	}
	second := modes[inst.Mode]
	if inst.Mode == cpu.Absolute {
		addr := uint16(l.Bytes[1]) | uint16(l.Bytes[2])<<8
		if reg, ok := registers[addr]; ok {
			second = fmt.Sprintf("$%04X is %s", addr, reg)
		}
	}
	return widget.Explanation{First: text + ": " + mnemonics[inst.Mnemonic] + ".", Second: second}
}

// The explain line for each of the Registers panel's fields.
var (
	explainPC     = widget.Explanation{First: "PC: program counter.", Second: "The address of the next instruction the CPU runs."}
	explainSP     = widget.Explanation{First: "SP: stack pointer.", Second: "The stack is page $01; SP points at its next free byte."}
	explainA      = widget.Explanation{First: "A: accumulator.", Second: "Loads, arithmetic and logic mostly go through A."}
	explainX      = widget.Explanation{First: "X: index register.", Second: "Added to an address in indexed modes; often a counter."}
	explainY      = widget.Explanation{First: "Y: index register.", Second: "Added to an address in indexed modes; often a counter."}
	explainP      = widget.Explanation{First: "P: status flags, N V - B D I Z C.", Second: "Upper case is set. The NES's CPU ignores D."}
	explainCycles = widget.Explanation{First: "Cycles: CPU cycles since power-on.", Second: "About 1.79 million a second on an NTSC NES."}
	explainHint   = widget.Explanation{First: "Point at anything to see what it is.", Second: "Right-click to pin it; Esc unpins."}
)

// The explain line for each of the PPU tray's Timing and Registers fields.
var (
	explainScanline = widget.Explanation{First: "Scanline: the row the PPU is on, 0-261.", Second: "0-239 are drawn, 241-260 are vblank, 261 readies the next Frame."}
	explainDot      = widget.Explanation{First: "Dot: the PPU's clock within the Scanline, 0-340.", Second: "Three Dots to each CPU cycle."}
	explainFrame    = widget.Explanation{First: "Frame: which picture the PPU is on, from 0 at power-on.", Second: "About 60 a second on an NTSC NES."}
	explainCtrl     = widget.Explanation{First: "PPUCTRL $2000: PPU control.", Second: "Bit 7 turns on the NMI at the start of vblank."}
	explainMask     = widget.Explanation{First: "PPUMASK $2001: PPU mask.", Second: "Turns the background and sprites on and off, and tints the picture."}
	explainV        = widget.Explanation{First: "V: the PPU's current address.", Second: "$2007 reads and writes it; while drawing, it is the scroll."}
	explainT        = widget.Explanation{First: "T: the PPU's temporary address.", Second: "$2000, $2005 and $2006 writes build it; it is copied into V."}
	explainFineX    = widget.Explanation{First: "X: fine X scroll, 0-7.", Second: "Which pixel of the first tile each Scanline starts at."}
	explainW        = widget.Explanation{First: "W: the write toggle for $2005 and $2006.", Second: "0 before a first write, 1 after; reading $2002 clears it."}
)

// swatchExplanation is the explain line for palette entry, $3F00 + entry,
// whose swatch is s. A colour 0 is drawn only as the backdrop, entry 0.
func swatchExplanation(entry int, s Swatch) widget.Explanation {
	if entry == 0 {
		return widget.Explanation{
			First:  "$3F00: the backdrop, background palette 0's colour 0.",
			Second: fmt.Sprintf("Colour $%02X, drawn wherever no tile or sprite pixel is.", s.Value),
		}
	}
	addr := paletteBase + entry
	sprite := entry&spritePalettes != 0
	kind := "background"
	if sprite {
		kind = "sprite"
	}
	colour := entry % colorsPerPalette
	first := fmt.Sprintf("$%04X: %s palette %d, colour %d.", addr, kind, entry&^spritePalettes/colorsPerPalette, colour)
	switch {
	case colour != 0:
		return widget.Explanation{First: first, Second: fmt.Sprintf("Colour $%02X.", s.Value)}
	case sprite:
		return widget.Explanation{First: first, Second: fmt.Sprintf("Colour $%02X, $%04X's byte. A sprite's colour 0 is transparent.", s.Value, addr&^spritePalettes)}
	default:
		return widget.Explanation{First: first, Second: fmt.Sprintf("Colour $%02X, never drawn: the backdrop shows instead.", s.Value)}
	}
}

// spriteExplanation is the first sentence of the explain line for sprite's
// preview: where it is and its tile. The second, set by the tray, says
// whether its details show.
func spriteExplanation(p *ppu.PPU, sprite int) widget.Explanation {
	b := spriteBytes(p, sprite)
	return widget.Explanation{First: fmt.Sprintf("Sprite #%d: Y %d, X %d, tile $%02X.", sprite, b[spriteY], b[spriteX], b[spriteTile])}
}

// gutterExplanation is the explain line for the breakpoint gutter beside
// addr's line.
func gutterExplanation(addr uint16, set bool) widget.Explanation {
	if set {
		return widget.Explanation{First: fmt.Sprintf("Breakpoint at $%04X.", addr), Second: "Click the gutter to clear it."}
	}
	return widget.Explanation{First: fmt.Sprintf("Breakpoint gutter, $%04X.", addr), Second: "Click to stop here before this instruction runs."}
}

// breakpointExplanation is the explain line for the Breakpoints panel's
// entry for addr.
func breakpointExplanation(addr uint16) widget.Explanation {
	return widget.Explanation{First: fmt.Sprintf("Breakpoint at $%04X.", addr), Second: "Click to clear it."}
}

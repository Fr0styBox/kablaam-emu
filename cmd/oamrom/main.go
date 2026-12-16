// Command oamrom writes a small NROM test ROM that fills OAM, for
// screenshots of the Debugger's Sprites (OAM) panel:
//
//	go run ./cmd/oamrom out.nes
//
// No fetched test ROM keeps OAM busy with sprites that show. This one sets
// the sprite palettes, copies 64 sprites to OAM by DMA, turns sprites on and
// loops. The sprites sit in an 8x8 grid, all one tile: an F lopsided both
// ways, so a flip shows. Their palette cycles 4, 5, 6, 7 with the index, and
// their flips change every 4 sprites: none, across, up, both.
//
// A Go program can't overwrite a file under Documents (docs/agents/windows.md),
// so write it to a scratch folder.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: oamrom <out.nes>")
		os.Exit(2)
	}
	if err := os.WriteFile(os.Args[1], rom(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// The ROM's layout, as the CPU sees PRG: code at $8000, an RTI for the
// unused interrupts, the palettes, then the sprites.
const (
	prgBank     = 0x4000 // one 16 KiB PRG bank, mirrored at $C000
	chrBank     = 0x2000 // one 8 KiB CHR bank
	codeAt      = 0x8000
	rtiAt       = 0x80F0
	paletteAt   = 0x8100
	spritesAt   = 0x8200
	nmiVector   = 0xFFFA
	resetVector = 0xFFFC
	irqVector   = 0xFFFE
)

// code is the program at $8000, assembled by hand.
var code = []byte{
	0x78,             // $8000 SEI
	0xD8,             // $8001 CLD
	0x2C, 0x02, 0x20, // $8002 BIT $2002   wait for vblank twice, while the PPU warms up
	0x10, 0xFB, //       $8005 BPL $8002
	0x2C, 0x02, 0x20, // $8007 BIT $2002
	0x10, 0xFB, //       $800A BPL $8007
	0xA9, 0x3F, //       $800C LDA #$3F    PPUADDR = $3F00, the palettes
	0x8D, 0x06, 0x20, // $800E STA $2006
	0xA9, 0x00, //       $8011 LDA #$00
	0x8D, 0x06, 0x20, // $8013 STA $2006
	0xA2, 0x00, //       $8016 LDX #$00
	0xBD, 0x00, 0x81, // $8018 LDA $8100,X copy 32 palette entries
	0x8D, 0x07, 0x20, // $801B STA $2007
	0xE8,       // $801E INX
	0xE0, 0x20, //       $801F CPX #$20
	0xD0, 0xF5, //       $8021 BNE $8018
	0xA2, 0x00, //       $8023 LDX #$00
	0xBD, 0x00, 0x82, // $8025 LDA $8200,X copy 256 bytes of sprites to $0200
	0x9D, 0x00, 0x02, // $8028 STA $0200,X
	0xE8,       // $802B INX
	0xD0, 0xF7, //       $802C BNE $8025
	0xA9, 0x02, //       $802E LDA #$02    OAM DMA from $0200
	0x8D, 0x14, 0x40, // $8030 STA $4014
	0xA9, 0x14, //       $8033 LDA #$14    PPUMASK: sprites on, in the left 8 pixels too
	0x8D, 0x01, 0x20, // $8035 STA $2001
	0x4C, 0x38, 0x80, // $8038 JMP $8038   loop forever
}

// palettes are the 32 palette entries: greys for the background, which
// stays off, then four bright sprite palettes.
var palettes = [32]byte{
	0x0F, 0x00, 0x10, 0x30, 0x0F, 0x00, 0x10, 0x30, 0x0F, 0x00, 0x10, 0x30, 0x0F, 0x00, 0x10, 0x30,
	0x0F, 0x16, 0x27, 0x30, // palette 4: red, orange, white
	0x0F, 0x1A, 0x2A, 0x3A, // palette 5: greens
	0x0F, 0x12, 0x22, 0x32, // palette 6: blues
	0x0F, 0x14, 0x24, 0x34, // palette 7: purples
}

// tile is the one sprite tile, colour by pixel, row by row: an F with a
// stripe and a foot.
var tile = [8]string{
	"11111100",
	"12222100",
	"12000000",
	"11113000",
	"12223000",
	"12000000",
	"12000000",
	"33000000",
}

// The sprite grid: 8 by 8, from (gridAt, gridAt), gridStep pixels apart.
const (
	gridSide = 8
	gridAt   = 32
	gridStep = 24
	tileNum  = 1 // the tile every sprite shows; tile 0 stays blank
)

// OAM's layout, and the attribute byte's fields.
const (
	spriteSize     = 4 // bytes per sprite: Y, tile, attributes, X
	spritePalettes = 4 // sprite palettes 4-7, attribute bits 0-1
	flipKinds      = 4 // none, across, up, both: attribute bits 6-7
	spritesPerFlip = 4 // sprites in a row with the same flips
	flipShift      = 6 // where the flip bits sit in the attribute byte
	rtiOpcode      = 0x40
)

// sprites returns OAM's 64 sprites, 4 bytes each: Y, tile, attributes, X.
func sprites() [256]byte {
	var oam [256]byte
	for i := range gridSide * gridSide {
		row, col := i/gridSide, i%gridSide
		palette := byte(i % spritePalettes)                    // palette 4 + this
		flips := byte(i/spritesPerFlip%flipKinds) << flipShift // bit 6 flips across, bit 7 up
		sprite := oam[i*spriteSize:]
		sprite[0] = byte(gridAt + row*gridStep)
		sprite[1] = tileNum
		sprite[2] = flips | palette
		sprite[3] = byte(gridAt + col*gridStep)
	}
	return oam
}

// chrTile encodes tile as the PPU stores it: 8 bytes of each pixel's bit 0,
// a row a byte with the leftmost pixel in bit 7, then 8 of its bit 1.
func chrTile() [16]byte {
	var b [16]byte
	for y, row := range tile {
		for x, ch := range row {
			colour := byte(ch - '0')
			bit := byte(0x80) >> x
			if colour&1 != 0 {
				b[y] |= bit
			}
			if colour&2 != 0 {
				b[8+y] |= bit
			}
		}
	}
	return b
}

// rom returns the iNES file: NROM, one PRG bank, one CHR bank.
func rom() []byte {
	const prgBanks, chrBanks = 1, 1
	// "NES" and an MS-DOS end of file, the bank counts, then mapper 0 (NROM)
	// with nothing else set.
	header := []byte{'N', 'E', 'S', 0x1A, prgBanks, chrBanks, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}

	prg := make([]byte, prgBank)
	// prgAt is PRG from the CPU address addr on; the bank is mirrored, so
	// $C000-$FFFF lands on the same bytes as $8000-$BFFF.
	prgAt := func(addr uint16) []byte { return prg[(addr-codeAt)%prgBank:] }
	copy(prgAt(codeAt), code)
	prgAt(rtiAt)[0] = rtiOpcode
	copy(prgAt(paletteAt), palettes[:])
	oam := sprites()
	copy(prgAt(spritesAt), oam[:])
	for _, v := range []struct{ vector, target uint16 }{
		{nmiVector, rtiAt}, {resetVector, codeAt}, {irqVector, rtiAt},
	} {
		prgAt(v.vector)[0], prgAt(v.vector)[1] = byte(v.target), byte(v.target>>8)
	}

	chr := make([]byte, chrBank)
	t := chrTile()
	copy(chr[tileNum*len(t):], t[:])

	return append(append(header, prg...), chr...)
}

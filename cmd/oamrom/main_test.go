package main

import (
	"fmt"
	"testing"

	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// The iNES file's layout: a 16-byte header, one 16 KiB PRG bank, then one
// 8 KiB CHR bank.
const (
	headerSize = 16
	prgSize    = 16 * 1024
	tileSize   = 16 // bytes per 8x8 tile: two planes of 8 rows
)

// framesToSettle is how many Frames the program needs: two to wait out the
// PPU's warm-up, one to set up, and a spare.
const framesToSettle = 4

func TestROMFillsOAM(t *testing.T) {
	cart, err := cartridge.Load(rom())
	if err != nil {
		t.Fatalf("cartridge.Load(rom()) = %v, want nil", err)
	}
	c := nes.New(cart)
	for range framesToSettle {
		if err := c.RunFrame(); err != nil {
			t.Fatalf("RunFrame() = %v, want nil", err)
		}
	}
	p := &c.PPU

	const spritesShown = 0x14 // Mask: sprites on, in the left 8 pixels too
	if p.Mask != spritesShown {
		t.Errorf("PPU.Mask = $%02X, want $%02X", p.Mask, spritesShown)
	}

	t.Run("sprites", func(t *testing.T) {
		// An 8x8 grid 24 pixels apart from (32, 32), all tile 1, palette
		// and flips cycling with the index.
		tests := []struct {
			name   string
			index  int
			sprite [4]byte // Y, tile, attributes, X
		}{
			{"sprite 0, top left, palette 4, unflipped", 0, [4]byte{32, 1, 0x00, 32}},
			{"sprite 5, palette 5, flipped across", 5, [4]byte{32, 1, 0x41, 152}},
			{"sprite 10, palette 6, flipped up", 10, [4]byte{56, 1, 0x82, 80}},
			{"sprite 63, bottom right, palette 7, flipped both ways", 63, [4]byte{200, 1, 0xC3, 200}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var got [4]byte
				copy(got[:], p.OAM[tt.index*spriteSize:])
				if got != tt.sprite {
					t.Errorf("OAM sprite %d = % X, want % X", tt.index, got, tt.sprite)
				}
			})
		}
	})

	t.Run("sprite palettes", func(t *testing.T) {
		// Colours 1-3 of each: colour 0 is transparent, and the PPU
		// shares its entry with the background's.
		tests := []struct {
			palette int
			colours [3]byte
		}{
			{4, [3]byte{0x16, 0x27, 0x30}},
			{5, [3]byte{0x1A, 0x2A, 0x3A}},
			{6, [3]byte{0x12, 0x22, 0x32}},
			{7, [3]byte{0x14, 0x24, 0x34}},
		}
		for _, tt := range tests {
			t.Run(fmt.Sprintf("palette %d", tt.palette), func(t *testing.T) {
				var got [3]byte
				// 4 entries a palette; colour 1 is the second.
				copy(got[:], p.Palette[tt.palette*4+1:])
				if got != tt.colours {
					t.Errorf("palette %d colours 1-3 = % X, want % X", tt.palette, got, tt.colours)
				}
			})
		}
	})
}

func TestROMTile(t *testing.T) {
	// Tile 1 is an F with a stripe and a foot, lopsided both ways so a
	// flip shows, and using colours 1, 2 and 3.
	want := [tileSize]byte{
		0xFC, 0x84, 0x80, 0xF8, 0x88, 0x80, 0x80, 0xC0, // plane 0, bit 0 of each pixel
		0x00, 0x78, 0x40, 0x08, 0x78, 0x40, 0x40, 0xC0, // plane 1, bit 1
	}
	chr := rom()[headerSize+prgSize:]
	var got [tileSize]byte
	copy(got[:], chr[tileNum*tileSize:])
	if got != want {
		t.Errorf("CHR tile 1 = % X, want % X", got, want)
	}
}

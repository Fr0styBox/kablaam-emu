package cartridge_test

import (
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// NROM must satisfy Mapper; this line fails to compile otherwise.
var _ cartridge.Mapper = (*cartridge.NROM)(nil)

func TestNROMReadPRG(t *testing.T) {
	tests := []struct {
		name    string
		size    int           // PRG-ROM image size in bytes
		markers map[int]uint8 // image offset -> byte; every other byte is 0
		addr    uint16
		want    uint8
	}{
		{
			name:    "32 KiB image: $8000 reads offset $0000",
			size:    0x8000,
			markers: map[int]uint8{0x0000: 0x11},
			addr:    0x8000,
			want:    0x11,
		},
		{
			name:    "32 KiB image: $C000 reads offset $4000, not $0000",
			size:    0x8000,
			markers: map[int]uint8{0x0000: 0x11, 0x4000: 0x22},
			addr:    0xC000,
			want:    0x22,
		},
		{
			name:    "32 KiB image: $FFFF reads offset $7FFF",
			size:    0x8000,
			markers: map[int]uint8{0x3FFF: 0x11, 0x7FFF: 0x22},
			addr:    0xFFFF,
			want:    0x22,
		},
		{
			name:    "16 KiB image: $C000 mirrors $8000",
			size:    0x4000,
			markers: map[int]uint8{0x0000: 0x11},
			addr:    0xC000,
			want:    0x11,
		},
		{
			name:    "16 KiB image: $FFFC reads offset $3FFC",
			size:    0x4000,
			markers: map[int]uint8{0x0000: 0x11, 0x3FFC: 0x22},
			addr:    0xFFFC,
			want:    0x22,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := cartridge.NewNROM(prgImage(tt.size, tt.markers), nil, cartridge.Horizontal)
			if got := m.ReadPRG(tt.addr); got != tt.want {
				t.Errorf("ReadPRG($%04X) = $%02X, want $%02X", tt.addr, got, tt.want)
			}
		})
	}
}

// prgWrite is one WritePRG call.
type prgWrite struct {
	addr uint16
	v    uint8
}

func TestNROMWritePRG(t *testing.T) {
	tests := []struct {
		name    string
		size    int              // PRG-ROM image size in bytes
		markers map[int]uint8    // image offset -> byte; every other byte is 0
		writes  []prgWrite       // WritePRG calls, in order
		reads   map[uint16]uint8 // addr -> what ReadPRG should return after the writes
		wantRAM map[int]uint8    // PRGRAM offset -> byte; every other byte must stay 0
	}{
		{
			name:    "write to $6000 stores it in PRGRAM[0] and reads back",
			size:    0x8000,
			writes:  []prgWrite{{0x6000, 0x11}},
			reads:   map[uint16]uint8{0x6000: 0x11},
			wantRAM: map[int]uint8{0x0000: 0x11},
		},
		{
			name:    "writes to $6000 and $7FFF land in separate bytes",
			size:    0x8000,
			writes:  []prgWrite{{0x6000, 0x11}, {0x7FFF, 0x22}},
			reads:   map[uint16]uint8{0x6000: 0x11, 0x7FFF: 0x22},
			wantRAM: map[int]uint8{0x0000: 0x11, 0x1FFF: 0x22},
		},
		{
			name:    "write to $8000 is ignored",
			size:    0x8000,
			markers: map[int]uint8{0x0000: 0x22},
			writes:  []prgWrite{{0x8000, 0x11}},
			reads:   map[uint16]uint8{0x8000: 0x22},
		},
		{
			name:    "write to $C000 on a 16 KiB image is ignored",
			size:    0x4000,
			markers: map[int]uint8{0x0000: 0x22},
			writes:  []prgWrite{{0xC000, 0x11}},
			reads:   map[uint16]uint8{0x8000: 0x22, 0xC000: 0x22},
		},
		{
			// $4020-$5FFF is unmapped on NROM. Real hardware returns open
			// bus there (a Landmark); 0 is the stub. The marker sits where
			// $5000 would land if it fell through to the ROM branch.
			name:    "read from $5000 returns 0, and a write there leaves PRGRAM unchanged",
			size:    0x8000,
			markers: map[int]uint8{0x5000: 0x22},
			writes:  []prgWrite{{0x5000, 0x11}},
			reads:   map[uint16]uint8{0x5000: 0x00},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := cartridge.NewNROM(prgImage(tt.size, tt.markers), nil, cartridge.Horizontal)
			for _, w := range tt.writes {
				m.WritePRG(w.addr, w.v)
			}

			var want [0x2000]uint8
			for off, v := range tt.wantRAM {
				want[off] = v
			}
			if m.PRGRAM != want {
				for off := range want {
					if m.PRGRAM[off] != want[off] {
						t.Errorf("PRGRAM[$%04X] = $%02X, want $%02X", off, m.PRGRAM[off], want[off])
					}
				}
			}

			for addr, v := range tt.reads {
				if got := m.ReadPRG(addr); got != v {
					t.Errorf("ReadPRG($%04X) = $%02X, want $%02X", addr, got, v)
				}
			}
		})
	}
}

func TestNROMReadCHR(t *testing.T) {
	tests := []struct {
		name    string
		markers map[int]uint8 // CHR-ROM offset -> byte; every other byte is 0
		addr    uint16
		want    uint8
	}{
		{
			name:    "$0000 reads offset $0000",
			markers: map[int]uint8{0x0000: 0x11},
			addr:    0x0000,
			want:    0x11,
		},
		{
			name:    "$1000 reads offset $1000, not $0000",
			markers: map[int]uint8{0x0000: 0x11, 0x1000: 0x22},
			addr:    0x1000,
			want:    0x22,
		},
		{
			name:    "$1FFF reads offset $1FFF, not $0FFF",
			markers: map[int]uint8{0x0FFF: 0x11, 0x1FFF: 0x22},
			addr:    0x1FFF,
			want:    0x22,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := cartridge.NewNROM(prgImage(0x8000, nil), chrImage(tt.markers), cartridge.Horizontal)
			if got := m.ReadCHR(tt.addr); got != tt.want {
				t.Errorf("ReadCHR($%04X) = $%02X, want $%02X", tt.addr, got, tt.want)
			}
		})
	}
}

// chrWrite is one WriteCHR call.
type chrWrite struct {
	addr uint16
	v    uint8
}

func TestNROMWriteCHR(t *testing.T) {
	tests := []struct {
		name    string
		chr     []uint8          // CHR-ROM image; length 0 means the cartridge has CHR-RAM
		preset  map[int]uint8    // CHRRAM offset -> byte stored in the field directly, before any calls
		writes  []chrWrite       // WriteCHR calls, in order
		reads   map[uint16]uint8 // addr -> what ReadCHR should return after the writes
		wantRAM map[int]uint8    // CHRRAM offset -> byte; every other byte must stay 0
	}{
		{
			name:   "CHR-ROM: write to $0000 is ignored, and CHRRAM stays zero",
			chr:    chrImage(map[int]uint8{0x0000: 0x22}),
			writes: []chrWrite{{0x0000, 0x11}},
			reads:  map[uint16]uint8{0x0000: 0x22},
		},
		{
			name:    "CHR-RAM: write to $0000 stores it in CHRRAM[0] and reads back",
			chr:     nil,
			writes:  []chrWrite{{0x0000, 0x11}},
			reads:   map[uint16]uint8{0x0000: 0x11},
			wantRAM: map[int]uint8{0x0000: 0x11},
		},
		{
			name:    "CHR-RAM: writes to $0000 and $1FFF land in separate bytes",
			chr:     nil,
			writes:  []chrWrite{{0x0000, 0x11}, {0x1FFF, 0x22}},
			reads:   map[uint16]uint8{0x0000: 0x11, 0x1FFF: 0x22},
			wantRAM: map[int]uint8{0x0000: 0x11, 0x1FFF: 0x22},
		},
		{
			// Restoring a Save state writes CHRRAM directly, so ReadCHR
			// must read the exported field, not a copy of it.
			name:    "CHR-RAM: ReadCHR returns a byte set directly in CHRRAM",
			chr:     nil,
			preset:  map[int]uint8{0x0123: 0x33},
			reads:   map[uint16]uint8{0x0123: 0x33},
			wantRAM: map[int]uint8{0x0123: 0x33},
		},
		{
			// The iNES loader slices CHR out of the file, so a header
			// declaring no CHR-ROM yields an empty slice, not nil.
			name:    "CHR-RAM from a zero-length, non-nil image",
			chr:     []uint8{},
			writes:  []chrWrite{{0x0000, 0x11}},
			reads:   map[uint16]uint8{0x0000: 0x11},
			wantRAM: map[int]uint8{0x0000: 0x11},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := cartridge.NewNROM(prgImage(0x8000, nil), tt.chr, cartridge.Horizontal)
			for off, v := range tt.preset {
				m.CHRRAM[off] = v
			}
			for _, w := range tt.writes {
				m.WriteCHR(w.addr, w.v)
			}

			var want [0x2000]uint8
			for off, v := range tt.wantRAM {
				want[off] = v
			}
			if m.CHRRAM != want {
				for off := range want {
					if m.CHRRAM[off] != want[off] {
						t.Errorf("CHRRAM[$%04X] = $%02X, want $%02X", off, m.CHRRAM[off], want[off])
					}
				}
			}

			for addr, v := range tt.reads {
				if got := m.ReadCHR(addr); got != v {
					t.Errorf("ReadCHR($%04X) = $%02X, want $%02X", addr, got, v)
				}
			}
		})
	}
}

func TestNROMMirroring(t *testing.T) {
	tests := []struct {
		name      string
		mirroring cartridge.Mirroring // passed to NewNROM
		want      cartridge.Mirroring
	}{
		{
			name:      "built with Horizontal, reports Horizontal",
			mirroring: cartridge.Horizontal,
			want:      cartridge.Horizontal,
		},
		{
			// Horizontal is the zero value, so this row is what catches
			// a mirroring argument that is dropped or never stored.
			name:      "built with Vertical, reports Vertical",
			mirroring: cartridge.Vertical,
			want:      cartridge.Vertical,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := cartridge.NewNROM(prgImage(0x8000, nil), chrImage(nil), tt.mirroring)
			if got := m.Mirroring(); got != tt.want {
				t.Errorf("Mirroring() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNROMA12(t *testing.T) {
	tests := []struct {
		name      string
		rom       []uint8
		prgWrites []prgWrite // WritePRG calls before the A12 calls
		chrWrites []chrWrite // WriteCHR calls before the A12 calls
		a12       []a12Call  // A12 calls, in order
		prgReads  map[uint16]uint8
		chrReads  map[uint16]uint8
		mirroring cartridge.Mirroring
	}{
		{
			// CHR-RAM, so CHRRAM is live state the calls could disturb.
			// Vertical is not the zero value, so a reset Mirroring shows.
			name: "A12 rising and falling edges leave PRGRAM, CHRRAM, reads and Mirroring unchanged",
			rom: romFile(inesHeader(1, 0, 0x01, 0x00),
				prgImage(0x4000, map[int]uint8{0x0000: 0x44})),
			prgWrites: []prgWrite{{0x6000, 0x11}, {0x7FFF, 0x22}},
			chrWrites: []chrWrite{{0x0000, 0x33}, {0x1FFF, 0x55}},
			a12:       []a12Call{{true, 10}, {false, 14}, {true, 30}},
			prgReads:  map[uint16]uint8{0x6000: 0x11, 0x7FFF: 0x22, 0x8000: 0x44},
			chrReads:  map[uint16]uint8{0x0000: 0x33, 0x1FFF: 0x55},
			mirroring: cartridge.Vertical,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := cartridge.Load(tt.rom)
			if err != nil {
				t.Fatalf("Load: unexpected error %v", err)
			}
			for _, w := range tt.prgWrites {
				m.WritePRG(w.addr, w.v)
			}
			for _, w := range tt.chrWrites {
				m.WriteCHR(w.addr, w.v)
			}

			// Snapshot the whole of both RAMs, so a stray write anywhere
			// in them shows, not just at the bytes read back below.
			n, ok := m.(*cartridge.NROM)
			if !ok {
				t.Fatalf("Load returned %T, want *cartridge.NROM", m)
			}
			wantPRGRAM, wantCHRRAM := n.PRGRAM, n.CHRRAM

			for _, c := range tt.a12 {
				m.A12(c.high, c.dot)
			}

			if n.PRGRAM != wantPRGRAM {
				t.Errorf("PRGRAM changed by A12 calls")
			}
			if n.CHRRAM != wantCHRRAM {
				t.Errorf("CHRRAM changed by A12 calls")
			}
			for addr, v := range tt.prgReads {
				if got := m.ReadPRG(addr); got != v {
					t.Errorf("ReadPRG($%04X) = $%02X, want $%02X", addr, got, v)
				}
			}
			for addr, v := range tt.chrReads {
				if got := m.ReadCHR(addr); got != v {
					t.Errorf("ReadCHR($%04X) = $%02X, want $%02X", addr, got, v)
				}
			}
			if got := m.Mirroring(); got != tt.mirroring {
				t.Errorf("Mirroring() = %v, want %v", got, tt.mirroring)
			}
		})
	}
}

// a12Call is one A12 call: the new level and the PPU's Dots.
type a12Call struct {
	high bool
	dot  uint64
}

package cartridge_test

import (
	"errors"
	"testing"

	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

func TestParseHeader(t *testing.T) {
	tests := []struct {
		name    string
		rom     []uint8
		want    cartridge.Header
		wantErr error // when set, ParseHeader must return this error; want is unused
	}{
		{
			name: "all flags clear: mapper 0, Horizontal, no battery, no trainer, bank counts from bytes 4 and 5",
			rom:  inesHeader(2, 1, 0x00, 0x00),
			want: cartridge.Header{PRGBanks: 2, CHRBanks: 1},
		},
		{
			name: "flags 6 bit 0 gives Vertical",
			rom:  inesHeader(2, 1, 0x01, 0x00),
			want: cartridge.Header{PRGBanks: 2, CHRBanks: 1, Mirroring: cartridge.Vertical},
		},
		{
			name: "flags 6 bit 1 gives Battery",
			rom:  inesHeader(2, 1, 0x02, 0x00),
			want: cartridge.Header{PRGBanks: 2, CHRBanks: 1, Battery: true},
		},
		{
			name: "flags 6 bit 2 gives Trainer",
			rom:  inesHeader(2, 1, 0x04, 0x00),
			want: cartridge.Header{PRGBanks: 2, CHRBanks: 1, Trainer: true},
		},
		{
			name: "flags 6 = $10 gives mapper 1",
			rom:  inesHeader(2, 1, 0x10, 0x00),
			want: cartridge.Header{PRGBanks: 2, CHRBanks: 1, Mapper: 1},
		},
		{
			// Flags 7's high nibble is the mapper's high nibble. $14 would
			// mean the nibbles were swapped; 1 would mean flags 7 was ignored.
			name: "flags 6 = $10 and flags 7 = $40 gives mapper $41",
			rom:  inesHeader(2, 1, 0x10, 0x40),
			want: cartridge.Header{PRGBanks: 2, CHRBanks: 1, Mapper: 0x41},
		},
		{
			name:    "NES\\x1B magic is ErrBadMagic",
			rom:     append([]uint8{'N', 'E', 'S', 0x1B}, inesHeader(2, 1, 0x00, 0x00)[4:]...),
			wantErr: cartridge.ErrBadMagic,
		},
		{
			// 15 bytes still holds every field ParseHeader reads (bytes 0-7),
			// so only an explicit length check catches it.
			name:    "15 bytes is ErrTruncated",
			rom:     inesHeader(2, 1, 0x00, 0x00)[:15],
			wantErr: cartridge.ErrTruncated,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cartridge.ParseHeader(tt.rom)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ParseHeader: error %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseHeader: unexpected error %v", err)
			}
			if got != tt.want {
				t.Errorf("ParseHeader = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name      string
		rom       []uint8
		prgReads  map[uint16]uint8 // addr -> what ReadPRG should return
		chrWrites []chrWrite       // WriteCHR calls, in order, before chrReads
		chrReads  map[uint16]uint8 // addr -> what ReadCHR should return
		mirroring cartridge.Mirroring
		wantErr   error // when set, Load must return this error; the other checks are skipped
	}{
		{
			name: "1 PRG bank, mapper 0: returns *NROM, and $8000 reads file offset 16",
			rom: romFile(inesHeader(1, 1, 0x00, 0x00),
				prgImage(0x4000, map[int]uint8{0x0000: 0x11}),
				make([]uint8, 0x2000)),
			prgReads: map[uint16]uint8{0x8000: 0x11},
		},
		{
			name: "2 PRG banks: $C000 reads file offset 16+$4000",
			rom: romFile(inesHeader(2, 1, 0x00, 0x00),
				prgImage(0x8000, map[int]uint8{0x0000: 0x11, 0x4000: 0x22}),
				make([]uint8, 0x2000)),
			prgReads: map[uint16]uint8{0x8000: 0x11, 0xC000: 0x22},
		},
		{
			// The PRG marker sits on its last byte, so a CHR slice that
			// starts one byte early reads $11 instead of $22.
			name: "CHR-ROM: CHR $0000 reads the first byte after PRG",
			rom: romFile(inesHeader(1, 1, 0x00, 0x00),
				prgImage(0x4000, map[int]uint8{0x3FFF: 0x11}),
				chrImage(map[int]uint8{0x0000: 0x22})),
			chrReads: map[uint16]uint8{0x0000: 0x22},
		},
		{
			name: "0 CHR banks: CHR-RAM, a WriteCHR reads back",
			rom: romFile(inesHeader(1, 0, 0x00, 0x00),
				prgImage(0x4000, nil)),
			chrWrites: []chrWrite{{0x0000, 0x33}},
			chrReads:  map[uint16]uint8{0x0000: 0x33},
		},
		{
			name: "flags 6 bit 0: Mirroring is Vertical",
			rom: romFile(inesHeader(1, 1, 0x01, 0x00),
				prgImage(0x4000, nil),
				chrImage(nil)),
			mirroring: cartridge.Vertical,
		},
		{
			// The trainer's marker sits where PRG would start if the 512
			// trainer bytes weren't skipped.
			name: "trainer: $8000 reads file offset 16+512, not 16",
			rom: romFile(inesHeader(1, 1, 0x04, 0x00),
				prgImage(512, map[int]uint8{0x0000: 0x11}),
				prgImage(0x4000, map[int]uint8{0x0000: 0x22}),
				chrImage(nil)),
			prgReads: map[uint16]uint8{0x8000: 0x22},
		},
		{
			// Some dumps carry extra bytes after CHR (a title, padding).
			name: "a file longer than declared still loads",
			rom: romFile(inesHeader(1, 1, 0x00, 0x00),
				prgImage(0x4000, map[int]uint8{0x0000: 0x11}),
				chrImage(map[int]uint8{0x1FFF: 0x22}),
				make([]uint8, 128)),
			prgReads: map[uint16]uint8{0x8000: 0x11},
			chrReads: map[uint16]uint8{0x1FFF: 0x22},
		},
		{
			name: "one byte short of the declared CHR is ErrTruncated",
			rom: romFile(inesHeader(1, 1, 0x00, 0x00),
				prgImage(0x4000, nil),
				make([]uint8, 0x2000-1)),
			wantErr: cartridge.ErrTruncated,
		},
		{
			// PRG and CHR are complete; only the 512 trainer bytes are missing.
			name: "trainer flag set but no trainer bytes is ErrTruncated",
			rom: romFile(inesHeader(1, 1, 0x04, 0x00),
				prgImage(0x4000, nil),
				chrImage(nil)),
			wantErr: cartridge.ErrTruncated,
		},
		{
			name: "bad magic is ErrBadMagic",
			rom: romFile(append([]uint8{'N', 'E', 'S', 0x1B}, inesHeader(1, 1, 0x00, 0x00)[4:]...),
				prgImage(0x4000, nil),
				chrImage(nil)),
			wantErr: cartridge.ErrBadMagic,
		},
		{
			name: "mapper 1 is *UnsupportedMapperError{Mapper: 1}",
			rom: romFile(inesHeader(1, 1, 0x10, 0x00),
				prgImage(0x4000, nil),
				chrImage(nil)),
			wantErr: &cartridge.UnsupportedMapperError{Mapper: 1},
		},
		{
			// Without this check, NROM's ReadPRG would divide by len(prg) = 0.
			name: "mapper 0 with 0 PRG banks is ErrBankCount",
			rom: romFile(inesHeader(0, 1, 0x00, 0x00),
				chrImage(nil)),
			wantErr: cartridge.ErrBankCount,
		},
		{
			// The file holds all 3 banks, so only the bank-count check
			// rejects it, not the length check.
			name: "mapper 0 with 3 PRG banks is ErrBankCount",
			rom: romFile(inesHeader(3, 1, 0x00, 0x00),
				prgImage(3*0x4000, nil),
				chrImage(nil)),
			wantErr: cartridge.ErrBankCount,
		},
		{
			name: "mapper 0 with 2 CHR banks is ErrBankCount",
			rom: romFile(inesHeader(1, 2, 0x00, 0x00),
				prgImage(0x4000, nil),
				chrImage(nil), chrImage(nil)),
			wantErr: cartridge.ErrBankCount,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := cartridge.Load(tt.rom)
			if want, ok := tt.wantErr.(*cartridge.UnsupportedMapperError); ok {
				got, ok := errors.AsType[*cartridge.UnsupportedMapperError](err)
				if !ok || *got != *want {
					t.Fatalf("Load: error %v, want %v", err, want)
				}
				return
			}
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Load: error %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: unexpected error %v", err)
			}
			if _, ok := m.(*cartridge.NROM); !ok {
				t.Fatalf("Load returned %T, want *cartridge.NROM", m)
			}
			for addr, v := range tt.prgReads {
				if got := m.ReadPRG(addr); got != v {
					t.Errorf("ReadPRG($%04X) = $%02X, want $%02X", addr, got, v)
				}
			}
			for _, w := range tt.chrWrites {
				m.WriteCHR(w.addr, w.v)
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

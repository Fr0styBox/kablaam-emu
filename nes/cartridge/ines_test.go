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

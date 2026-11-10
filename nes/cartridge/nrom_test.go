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
			m := cartridge.NewNROM(prgImage(tt.size, tt.markers))
			if got := m.ReadPRG(tt.addr); got != tt.want {
				t.Errorf("ReadPRG($%04X) = $%02X, want $%02X", tt.addr, got, tt.want)
			}
		})
	}
}

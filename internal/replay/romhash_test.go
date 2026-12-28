package replay_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/replay"
	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// synthROM builds an iNES file: the header's bytes 4-7 from prg, chr and
// flag6, an optional 512-byte trainer of $33, prg banks of $11, chr banks of
// $22, then tail.
func synthROM(prg, chr int, flag6 byte, tail []byte) []byte {
	rom := []byte{'N', 'E', 'S', 0x1A, byte(prg), byte(chr), flag6, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if flag6&0x04 != 0 {
		rom = append(rom, bytes.Repeat([]byte{0x33}, 512)...)
	}
	rom = append(rom, bytes.Repeat([]byte{0x11}, prg*0x4000)...)
	rom = append(rom, bytes.Repeat([]byte{0x22}, chr*0x2000)...)
	return append(rom, tail...)
}

func TestHeaderlessSHA256(t *testing.T) {
	// The hashes were computed with sha256sum over the PRG and CHR bytes
	// alone.
	const (
		prgCHR  = "02ddcfbbaf1d6209f282ff03f6087e76d6844653704b589183d70df1ff1a1242" // 1 PRG + 1 CHR bank
		prgOnly = "dffb468c8b41f81358bbbf9d710036419a36818ac662481720a665ea5b410073" // 1 PRG bank
		prg2    = "cf042bdf442458cf3166c597d18fdab97af95b3ebf57eb3a756c247743a311a4" // 2 PRG banks
	)
	tests := []struct {
		name string
		rom  []byte
		want string
	}{
		{"PRG and CHR", synthROM(1, 1, 0, nil), prgCHR},
		{"CHR-RAM board", synthROM(1, 0, 0, nil), prgOnly},
		{"two PRG banks", synthROM(2, 0, 0, nil), prg2},
		{"header flags don't count", synthROM(1, 1, 0x13, nil), prgCHR},
		{"trainer is skipped", synthROM(1, 1, 0x04, nil), prgCHR},
		{"bytes after CHR are ignored", synthROM(1, 1, 0, []byte("trailing title")), prgCHR},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := replay.HeaderlessSHA256(tt.rom)
			if err != nil {
				t.Fatalf("HeaderlessSHA256: %v", err)
			}
			if got != tt.want {
				t.Errorf("HeaderlessSHA256 = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestHeaderlessSHA256Errors(t *testing.T) {
	full := synthROM(1, 1, 0, nil)
	tests := []struct {
		name string
		rom  []byte
		want error
	}{
		{"not iNES", append([]byte("NOPE"), full[4:]...), cartridge.ErrBadMagic},
		{"shorter than the header", full[:10], cartridge.ErrTruncated},
		{"missing CHR bytes", full[:len(full)-1], cartridge.ErrTruncated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := replay.HeaderlessSHA256(tt.rom)
			if !errors.Is(err, tt.want) {
				t.Errorf("HeaderlessSHA256 error = %v, want %v", err, tt.want)
			}
		})
	}
}

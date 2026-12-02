package testroms

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/seanscott00/kablaam-emu/nes/cartridge"
)

// The iNES layout, as nes/cartridge reads it. The Core keeps these
// unexported, so Tooling restates them.
const (
	inesHeaderSize  = 16
	inesTrainerSize = 512
	inesPRGBankSize = 0x4000
	inesCHRBankSize = 0x2000
)

// HeaderlessSHA256 returns the lower-case hex SHA-256 of the iNES file rom's
// PRG-ROM followed by its CHR-ROM: the form game dumps are pinned by (see
// docs/agents/game-acceptance-checks.md). The header, any trainer and any
// bytes after CHR-ROM are left out, so dumps whose headers differ hash the
// same. It returns cartridge.ParseHeader's errors, and
// cartridge.ErrTruncated when rom is shorter than its header declares.
func HeaderlessSHA256(rom []byte) (string, error) {
	h, err := cartridge.ParseHeader(rom)
	if err != nil {
		return "", err
	}
	start := inesHeaderSize
	if h.Trainer {
		start += inesTrainerSize
	}
	end := start + h.PRGBanks*inesPRGBankSize + h.CHRBanks*inesCHRBankSize
	if len(rom) < end {
		return "", cartridge.ErrTruncated
	}
	sum := sha256.Sum256(rom[start:end])
	return hex.EncodeToString(sum[:]), nil
}

package apu

const (
	triangleReloadValueBits = 0x7F
	triangleHaltBit         = 0x80

	trianglePeriodHighBits = 0x7                                          // $4003 and $4007 bits 2-0: the period's high bits
	trianglePeriodShift    = 8                                            // where the high bits sit in Period
	trianglePeriodLowMask  = 0xFF                                         // Period's low byte
	trianglePeriodHighMask = trianglePeriodLowMask << trianglePeriodShift // Period's high byte
)

type Triangle struct {
	Period uint16
	Timer  int
	Step   byte
}

type LinearCounter struct {
	ReloadValue byte
	Reload      bool
	Count       byte
}

func (l *LinearCounter) writeControl(v byte) {
	l.ReloadValue = v & triangleReloadValueBits
}

func (l *LinearCounter) setReload() {
	l.Reload = true
}

func (t *Triangle) writePeriodLow(v byte) {
	t.Period &= trianglePeriodHighMask
	t.Period |= uint16(v)
}

// writePeriodHigh handles the period's high 3 bits in a length register write.
// The rest of the byte is the length counter load.
func (t *Triangle) writePeriodHigh(v byte) {
	t.Period &= trianglePeriodLowMask
	t.Period |= uint16(v&trianglePeriodHighBits) << trianglePeriodShift
}

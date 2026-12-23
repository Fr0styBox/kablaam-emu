package apu

const (
	triangleReloadValueBits = 0x7F
	triangleHaltBit         = 0x80
)

type Triangle struct {
	Period uint16
	Timer  int
	Step   byte
}

func (t *Triangle) writePeriodLow(v byte) {
	t.Period &= timerPeriodHighMask
	t.Period |= uint16(v)
}

// writePeriodHigh handles the period's high 3 bits in a length register write.
// The rest of the byte is the length counter load.
func (t *Triangle) writePeriodHigh(v byte) {
	t.Period &= timerPeriodLowMask
	t.Period |= uint16(v&timerPeriodHighBits) << timerPeriodShift
}

type LinearCounter struct {
	ReloadValue byte
	Reload      bool
	Count       byte
}

func (l *LinearCounter) writeControl(v byte) {
	l.ReloadValue = v & triangleReloadValueBits
}

func (l *LinearCounter) clockQuarterFrame(keepReload bool) {
	if l.Reload {
		l.Count = l.ReloadValue
		if keepReload {
			return
		}
		l.Reload = false
		return
	}
	if l.Count > 0 {
		l.Count--
	}
}

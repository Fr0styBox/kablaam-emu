package apu

const (
	triangleReloadValueBits = 0x7F
	triangleHaltBit         = 0x80

	triangleWaveformLastStep = 31
)

type Triangle struct {
	Period uint16
	Timer  int
	Step   byte
}

var triangleOutputs = [32]byte{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}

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

func (t *Triangle) clockTimer(lengthCount, linearCount byte) {
	if t.Timer > 0 {
		t.Timer--
		return
	}
	t.Timer = int(t.Period)
	if lengthCount == 0 || linearCount == 0 {
		return
	}
	if t.Step == triangleWaveformLastStep {
		t.Step = 0
		return
	}
	t.Step++
}

func (t *Triangle) output() byte {
	return triangleOutputs[t.Step]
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

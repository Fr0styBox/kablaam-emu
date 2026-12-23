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

type LinearCounter struct {
	ReloadValue byte
	Reload      bool
	Count       byte
}

func (l *LinearCounter) writeControl(v byte) {
	l.ReloadValue = v & triangleReloadValueBits
}

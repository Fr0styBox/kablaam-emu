package widget

// FlashTicks is how long a changed value flashes: 600 ms at 60 Hz
// (docs/design/ui.md, 2, Motion).
const FlashTicks = 36

// FlashStrength is how strong a value's flash is ticks after it changed:
// 1 just changed, fading to 0 at FlashTicks and after. It eases out, fast at
// first and slow at the end.
func FlashStrength(ticks int) float64 {
	if ticks >= FlashTicks {
		return 0
	}
	left := 1 - float64(ticks)/FlashTicks
	return left * left
}

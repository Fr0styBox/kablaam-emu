package widget

import "image"

// Slice is a piece of a part, and where it is drawn.
type Slice struct{ From, To image.Rectangle }

// NineSlice is how a part of the given size is cut and stretched to fill to.
func NineSlice(size image.Point, cut int, to image.Rectangle) []Slice {
	var out []Slice
	for _, s := range nineSlice(size, cut, to) {
		out = append(out, Slice{s.from, s.to})
	}
	return out
}

// Tiles is where a repeating part goes to cover r.
var Tiles = tiles

// KeyPart is the name of the part a button in state is drawn from.
func KeyPart(state ButtonState) string { return state.part().name }

// PartImage is the named part's image, as it was rendered.
func PartImage(name string) *image.NRGBA { return part{name: name}.decode() }

// StretchedParts is the parts that are nine-sliced, by name, and how far in
// each is cut.
func StretchedParts() map[string]int {
	out := map[string]int{}
	for _, p := range []part{partTray, partWell, partKeyUp, partKeyDown, partKeySelected, partKeyDisabled, partKeyHeld, partBezel, partBezelThin, partHandle, partVent} {
		out[p.name] = p.cut
	}
	return out
}

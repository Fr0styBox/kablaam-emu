package rombrowser

import "image"

// Rows returns the list's rows' names, from the top, those scrolled out of
// sight too.
func (b *Browser) Rows() []string {
	var ns []string
	for _, r := range b.rows {
		ns = append(ns, r.label())
	}
	return ns
}

// Filter returns what has been typed.
func (b *Browser) Filter() string { return b.filter }

// Message returns what the list says in place of ROMs, or "".
func (b *Browser) Message() string { return b.message() }

// Why returns the footer's line about the selected row.
func (b *Browser) Why() string { return b.why() }

// Hint returns the footer's line about the controls.
func (b *Browser) Hint() string { return b.hint() }

// Out returns how far the sheet has risen, from 0 to 1.
func (b *Browser) Out() float64 { return b.out() }

// RowRect returns where the row called name is on the screen, and whether it is
// in sight.
func (b *Browser) RowRect(name string) (image.Rectangle, bool) {
	for i, r := range b.rows {
		if r.label() == name && i >= b.top && i < b.top+b.layout.visible {
			return b.layout.onScreen(b.layout.row(i - b.top)), true
		}
	}
	return image.Rectangle{}, false
}

// CloseRect returns where the Close button is on the screen.
func (b *Browser) CloseRect() image.Rectangle { return b.layout.onScreen(b.layout.close) }

// SheetRect returns where the sheet is on the screen once it has risen.
func (b *Browser) SheetRect() image.Rectangle {
	return b.layout.onScreen(image.Rectangle{Max: b.layout.size})
}

// VisibleRows returns how many rows the list has room for.
func (b *Browser) VisibleRows() int { return b.layout.visible }

// Fit and FitEnd shorten text to a width.
var (
	Fit    = fit
	FitEnd = fitEnd
)

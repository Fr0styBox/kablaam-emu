package rombrowser

// This file is where the sheet's parts go, and draws them.

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/seanscott00/kablaam-emu/internal/widget"
)

// The sheet's measures, in its own pixels.
const (
	line    = 3 * widget.Unit // a row, a button and a line of text
	pad     = widget.Unit
	margin  = 2 * widget.Unit // the least space at its left and right
	maxWide = 150 * widget.Unit

	aboveList = pad + line + pad + line + pad + line // the title, the folder and the column names
	belowList = pad + line + line + pad              // the hint, and why the ROM can't run

	minWidth  = 90 * widget.Unit
	minRows   = 4
	minHeight = aboveList + minRows*line + belowList
)

// share is how much of the window's height the sheet takes. The rest is the TV's.
const share = 0.6

// dimming is how dark what is behind the sheet gets: down to 40% of its light.
const dimming = 0.6

// The columns' widths, from the right, and the filter's. The name has the rest.
const (
	runsWidth   = 23 * widget.Unit
	sizeWidth   = 12 * widget.Unit
	mapperWidth = 18 * widget.Unit
	columnGap   = 3 * widget.Unit
	filterWidth = 30 * widget.Unit
	markWidth   = 3 * widget.Unit // the arrow by the selected row, or a folder's mark
)

// layout is where the sheet's parts go, from its top-left corner. It is laid
// out at a size of its own, in the window's proportions: larger than the window
// where its parts need more room, and shrunk to fit.
type layout struct {
	size    image.Point
	at      image.Rectangle // where it is on the screen, risen
	content image.Rectangle // what is inside the margins
	close   image.Rectangle
	folder  image.Point
	filter  image.Rectangle
	list    image.Rectangle // the rows, and the well they are in
	visible int             // how many rows fit
}

// layOut lays the sheet out across the foot of a screen.
func layOut(screen image.Point) layout {
	scale := max(1, float64(minWidth)/float64(screen.X), minHeight/(share*float64(screen.Y)))
	size := image.Pt(
		int(math.Round(float64(screen.X)*scale)),
		max(minHeight, int(math.Round(float64(screen.Y)*scale*share))),
	)
	height := min(int(math.Round(float64(size.Y)/scale)), screen.Y)

	side := max(margin, (size.X-maxWide)/2)
	l := layout{
		size:    size,
		at:      image.Rect(0, screen.Y-height, screen.X, screen.Y),
		content: image.Rect(side, pad, size.X-side, size.Y-pad),
	}
	closeWidth := widget.ButtonWidth(widget.NoIcon, closeLabel)
	l.close = image.Rect(l.content.Max.X-closeWidth, pad, l.content.Max.X, pad+line)
	l.folder = image.Pt(l.content.Min.X, l.close.Max.Y+pad)
	l.filter = image.Rect(l.content.Max.X-filterWidth, l.folder.Y, l.content.Max.X, l.folder.Y+line)
	l.visible = (size.Y - aboveList - belowList) / line
	l.list = image.Rect(l.content.Min.X, aboveList, l.content.Max.X, aboveList+l.visible*line)
	return l
}

// row is where the i'th row in sight is.
func (l layout) row(i int) image.Rectangle {
	y := l.list.Min.Y + i*line
	return image.Rect(l.list.Min.X, y, l.list.Max.X, y+line)
}

// onScreen is where the layout's r is on the screen, with the sheet risen.
func (l layout) onScreen(r image.Rectangle) image.Rectangle {
	return widget.MapRect(r, l.size, l.at)
}

// Draw dims dst and draws the sheet over its foot, as far as it has risen.
func (b *Browser) Draw(dst *ebiten.Image) {
	if b.pos == 0 || b.layout.size == (image.Point{}) {
		return
	}
	out := b.out()
	widget.Fill(dst, dst.Bounds(), color.RGBA{A: uint8(math.Round(dimming * out * 0xFF))})

	l := b.layout
	if b.canvas != nil && b.canvas.Bounds().Size() != l.size {
		b.canvas.Deallocate()
		b.canvas = nil
	}
	if b.canvas == nil {
		b.canvas = ebiten.NewImage(l.size.X, l.size.Y)
	}
	b.drawSheet(b.canvas)

	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(l.at.Dx())/float64(l.size.X), float64(l.at.Dy())/float64(l.size.Y))
	op.GeoM.Translate(float64(l.at.Min.X), float64(l.at.Min.Y)+math.Round((1-out)*float64(l.at.Dy())))
	if l.size != l.at.Size() {
		op.Filter = ebiten.FilterLinear
	}
	dst.DrawImage(b.canvas, &op)
}

const closeLabel = "Close"

// drawSheet draws the whole sheet on dst, an image of its size.
func (b *Browser) drawSheet(dst *ebiten.Image) {
	l := b.layout
	// Only its top edge shows: the others run off the window.
	body := image.Rectangle{Max: l.size}.Inset(-widget.TrayEdge)
	body.Min.Y = 0
	dst.Clear()
	widget.Tray(dst, body)
	x := float64(l.content.Min.X)
	widget.Text(dst, "Choose a ROM", widget.Heading, x, float64(l.close.Min.Y), widget.Silk)
	widget.Button(dst, l.close, widget.NoIcon, closeLabel, widget.ButtonNormal)

	b.drawFolderLine(dst)
	b.drawColumnNames(dst)
	widget.Recess(dst, l.list)
	inSight := 0
	for ; inSight < l.visible && b.top+inSight < len(b.rows); inSight++ {
		b.drawRow(dst, l.row(inSight), b.rows[b.top+inSight], b.top+inSight == b.selected)
	}
	if text := b.message(); text != "" && inSight < l.visible {
		at := l.row(inSight).Min
		widget.Text(dst, text, widget.Label, float64(at.X+markWidth), float64(at.Y), widget.Silk)
	}

	y := float64(l.list.Max.Y + pad)
	widget.Text(dst, b.hint(), widget.Label, x, y, widget.Dim)
	if len(b.rows) > l.visible {
		count := fmt.Sprintf("%d-%d of %d", b.top+1, b.top+inSight, len(b.rows))
		widget.TextRight(dst, count, widget.Label, float64(l.content.Max.X), y, widget.Dim)
	}
	why := fit(b.why(), widget.Label, float64(l.content.Dx()))
	widget.Text(dst, why, widget.Label, x, y+line, widget.Silk)
}

// drawFolderLine draws where the list is, and the filter.
func (b *Browser) drawFolderLine(dst *ebiten.Image) {
	l := b.layout
	const gap = widget.Unit
	y := float64(l.folder.Y)
	label := func(s string, x float64) float64 {
		widget.Text(dst, s, widget.Label, x, y, widget.Dim)
		return x + widget.Width(s, widget.Label) + gap
	}
	const filterLabel = "Filter"
	filterX := float64(l.filter.Min.X) - gap - widget.Width(filterLabel, widget.Label)
	label(filterLabel, filterX)
	// The field shows the end of a long filter, where the typing is.
	const caret = 2 * widget.Unit
	widget.TextField(dst, l.filter, fitEnd(b.filter, widget.Value, float64(l.filter.Dx()-caret)), true)

	folder := b.folder
	if folder == DriveList {
		folder = "The drives"
	}
	x := label("Folder", float64(l.folder.X))
	widget.Text(dst, fitEnd(folder, widget.Label, filterX-columnGap-x), widget.Label, x, y, widget.Silk)
}

// columns are the left edges of the list's columns in r, a row; the size's is
// its right edge.
func columns(r image.Rectangle) (name, mapper, size, runs float64) {
	runs = float64(r.Max.X - runsWidth)
	size = runs - columnGap
	mapper = size - sizeWidth - mapperWidth
	return float64(r.Min.X + markWidth), mapper, size, runs
}

// drawColumnNames draws the names over the list.
func (b *Browser) drawColumnNames(dst *ebiten.Image) {
	y := float64(b.layout.list.Min.Y - line)
	name, mapper, size, runs := columns(b.layout.list)
	widget.Text(dst, "Name", widget.Label, name, y, widget.Dim)
	widget.Text(dst, "Mapper", widget.Label, mapper, y, widget.Dim)
	widget.TextRight(dst, "Size", widget.Label, size, y, widget.Dim)
	widget.Text(dst, "Runs here?", widget.Label, runs, y, widget.Dim)
}

// drawRow draws r in at. A ROM that can't run is dim.
func (b *Browser) drawRow(dst *ebiten.Image, at image.Rectangle, r row, selected bool) {
	c := widget.Silk
	if r.Err != nil {
		c = widget.Dim
	}
	if selected {
		widget.Fill(dst, at, widget.Bezel)
		widget.Outline(dst, at, widget.Rule)
	}
	name, mapper, size, runs := columns(at)
	y := float64(at.Min.Y)
	if selected {
		const wide, high = 8, 12
		x, top := at.Min.X+widget.Unit, at.Min.Y+(line-high)/2
		widget.Arrow(dst, image.Rect(x, top, x+wide, top+high), c)
	}
	if r.Folder {
		drawFolderMark(dst, int(name), at.Min.Y+line/2, widget.Dim)
		name += markWidth
		widget.Text(dst, fit(r.label(), widget.Label, float64(at.Max.X)-name), widget.Label, name, y, c)
		return
	}
	widget.Text(dst, fit(r.label(), widget.Label, mapper-columnGap-name), widget.Label, name, y, c)
	widget.Text(dst, r.MapperText(), widget.Label, mapper, y, c)
	widget.TextRight(dst, r.SizeText(), widget.Label, size, y, c)
	widget.Text(dst, r.RunsText(), widget.Label, runs, y, c)
}

// A folder's mark: a folder with a tab at its top left.
const (
	folderWide = 15
	folderHigh = 10
	tabWide    = 6
	tabHigh    = 2
)

// drawFolderMark draws a folder's mark, its left edge at x and centred on y.
func drawFolderMark(dst *ebiten.Image, x, y int, c color.Color) {
	top := y - (tabHigh+folderHigh)/2
	widget.Fill(dst, image.Rect(x, top, x+tabWide, top+tabHigh), c)
	widget.Fill(dst, image.Rect(x, top+tabHigh, x+folderWide, top+tabHigh+folderHigh), c)
}

// ellipsis stands for text left out.
const ellipsis = "..."

// fit is s, or as much of its start as fits width in r with an ellipsis.
func fit(s string, r widget.Role, width float64) string {
	return shorten(s, r, width, func(runes []rune, n int) string { return string(runes[:n]) + ellipsis })
}

// fitEnd is fit with s's end kept instead, for a path.
func fitEnd(s string, r widget.Role, width float64) string {
	return shorten(s, r, width, func(runes []rune, n int) string { return ellipsis + string(runes[len(runes)-n:]) })
}

// shorten is s if it fits width in r, or keep's shortening of it to the most
// runes that fit.
func shorten(s string, r widget.Role, width float64, keep func(runes []rune, n int) string) string {
	if widget.Width(s, r) <= width {
		return s
	}
	runes := []rune(s)
	// Search finds the fewest that don't fit.
	n := sort.Search(len(runes), func(n int) bool { return widget.Width(keep(runes, n), r) > width })
	return keep(runes, max(n-1, 0))
}

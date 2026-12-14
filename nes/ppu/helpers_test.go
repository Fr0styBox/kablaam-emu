package ppu_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/seanscott00/kablaam-emu/internal/testdiff"
	"github.com/seanscott00/kablaam-emu/nes/ppu"
)

// diff is testdiff.Fields under the short name this package's tests use.
func diff[T any](got, want T) string { return testdiff.Fields(got, want) }

// advanceTest is one table row for a timekeeping test: a starting PPU, one
// Advance, and the expected result.
type advanceTest struct {
	name  string
	start ppu.PPU
	dots  int
	want  func(p *ppu.PPU) // changes Advance should make to start, besides Dots
}

// checkAdvance runs tt.start.Advance(tt.dots) and expects the PPU to end as
// tt.start changed by tt.want, with every other field the same. Every Advance
// adds its Dots to the running count, so checkAdvance expects that itself and
// rows state only their other changes.
func checkAdvance(t *testing.T, tt advanceTest) {
	t.Helper()

	want := tt.start
	want.Dots += uint64(tt.dots)
	tt.want(&want)

	got := tt.start
	got.Advance(tt.dots)
	if got != want {
		t.Errorf("Advance(%d) mismatch:\n%s", tt.dots, diff(got, want))
	}
}

// fakeCartridge stands in for the PPU's cartridge: 8 KiB of CHR at
// $0000-$1FFF, a fixed nametable layout, and a record of the A12 reports. It
// is comparable, so a test can check its whole state after a call.
type fakeCartridge struct {
	CHR    [0x2000]byte
	Mirror ppu.Mirroring

	// The A12 reports: how many came, and the arguments of the last one. A
	// register call reports at most once, so the last is the only one.
	A12Calls int
	A12High  bool
	A12Dots  uint64
}

func (c *fakeCartridge) A12(high bool, dots uint64) {
	c.A12Calls++
	c.A12High = high
	c.A12Dots = dots
}

func (c *fakeCartridge) ReadCHR(addr uint16) uint8 {
	checkCHRAddr(addr)
	return c.CHR[addr]
}

func (c *fakeCartridge) WriteCHR(addr uint16, v uint8) {
	checkCHRAddr(addr)
	c.CHR[addr] = v
}

func (c *fakeCartridge) Mirroring() ppu.Mirroring { return c.Mirror }

// checkCHRAddr panics, naming the address, when the PPU asks the cartridge
// for one outside the pattern tables. The fake has no *testing.T to report
// through, and the panic still fails the test.
func checkCHRAddr(addr uint16) {
	if addr > 0x1FFF {
		panic(fmt.Sprintf("fakeCartridge: CHR address $%04X is outside $0000-$1FFF", addr))
	}
}

// checkCart expects the cartridge got to equal start changed by wantCart, or
// unchanged when wantCart is nil.
func checkCart(t *testing.T, got, start fakeCartridge, wantCart func(c *fakeCartridge)) {
	t.Helper()

	want := start
	if wantCart != nil {
		wantCart(&want)
	}
	if got != want {
		t.Errorf("cartridge mismatch:\n%s", diff(got, want))
	}
}

// writeTest is one table row for a register write: a starting PPU and
// cartridge, one WriteRegister, and the expected result.
type writeTest struct {
	name     string
	start    ppu.PPU
	cart     fakeCartridge // the cartridge connected to start
	reg      ppu.Register  // register number, 0-7
	v        byte          // the byte written
	want     func(p *ppu.PPU)
	wantCart func(c *fakeCartridge) // changes to cart; nil for none
}

// checkWrite runs tt.start.WriteRegister(tt.reg, tt.v) with tt.cart connected
// and expects the PPU to end as tt.start changed by tt.want, and the cartridge
// as tt.cart changed by tt.wantCart, with every other field the same.
func checkWrite(t *testing.T, tt writeTest) {
	t.Helper()

	cart := tt.cart
	got := tt.start
	got.Connect(&cart)
	want := got // connected to the same cartridge, so the wiring compares equal
	tt.want(&want)

	got.WriteRegister(tt.reg, tt.v)
	if got != want {
		t.Errorf("WriteRegister(%d, $%02X) mismatch:\n%s", tt.reg, tt.v, diff(got, want))
	}
	checkCart(t, cart, tt.cart, tt.wantCart)
}

// nmiTest is one table row for the NMI output: a starting PPU, the calls to
// make on it, and the expected NMI() afterwards.
type nmiTest struct {
	name  string
	start ppu.PPU
	run   func(p *ppu.PPU) // register calls and Advances; nil for none
	want  bool             // the expected NMI()
}

// checkNMI runs tt.run on a copy of tt.start and expects NMI() to be tt.want.
func checkNMI(t *testing.T, tt nmiTest) {
	t.Helper()

	p := tt.start
	if tt.run != nil {
		tt.run(&p)
	}
	if got := p.NMI(); got != tt.want {
		t.Errorf("NMI() = %t, want %t (PPU %+v)", got, tt.want, p)
	}
}

// readTest is one table row for a register read: a starting PPU and
// cartridge, one ReadRegister, the expected returned byte and the expected
// result.
//
// Only the returned bits set in bits are checked, so a row pins the bits its
// Unit defines and leaves the rest (open bus, say) free. bits 0 checks none.
type readTest struct {
	name     string
	start    ppu.PPU
	cart     fakeCartridge // the cartridge connected to start
	reg      ppu.Register  // register number, 0-7
	bits     byte          // which bits of the returned byte to check
	wantBits byte          // their expected values; bits outside bits must be 0
	want     func(p *ppu.PPU)
	wantCart func(c *fakeCartridge) // changes to cart; nil for none
}

// checkRead runs tt.start.ReadRegister(tt.reg) with tt.cart connected and
// expects the checked bits of the result to equal tt.wantBits, the PPU to end
// as tt.start changed by tt.want, and the cartridge as tt.cart changed by
// tt.wantCart, with every other field the same.
func checkRead(t *testing.T, tt readTest) {
	t.Helper()

	cart := tt.cart
	got := tt.start
	got.Connect(&cart)
	want := got // connected to the same cartridge, so the wiring compares equal
	tt.want(&want)

	v := got.ReadRegister(tt.reg)
	if v&tt.bits != tt.wantBits {
		t.Errorf("ReadRegister(%d) = $%02X; bits $%02X are $%02X, want $%02X",
			tt.reg, v, tt.bits, v&tt.bits, tt.wantBits)
	}
	if got != want {
		t.Errorf("ReadRegister(%d) mismatch:\n%s", tt.reg, diff(got, want))
	}
	checkCart(t, cart, tt.cart, tt.wantCart)
}

// peekTest is one table row for Peek: a starting PPU and cartridge, the
// address peeked, and the byte expected back. Peek has no side effects, so
// there is no want func: the PPU and cartridge must end as they started.
type peekTest struct {
	name  string
	start ppu.PPU
	cart  fakeCartridge // the cartridge connected to start
	addr  uint16
	want  byte
}

// checkPeek runs tt.start.Peek(tt.addr) with tt.cart connected and expects
// it to return tt.want, leaving the PPU and the cartridge unchanged.
func checkPeek(t *testing.T, tt peekTest) {
	t.Helper()

	cart := tt.cart
	got := tt.start
	got.Connect(&cart)
	want := got // connected to the same cartridge, so the wiring compares equal

	if v := got.Peek(tt.addr); v != tt.want {
		t.Errorf("Peek($%04X) = $%02X, want $%02X", tt.addr, v, tt.want)
	}
	if got != want {
		t.Errorf("Peek($%04X) changed the PPU:\n%s", tt.addr, diff(got, want))
	}
	checkCart(t, cart, tt.cart, nil)
}

// written is one RegisterWritten call a fakeObserver received.
type written struct {
	reg      ppu.Register
	v        byte
	scanline int
	dot      int
}

// drawn is one ScanlineDrawn call a fakeObserver received.
type drawn struct {
	scanline int
	v        uint16
	x        byte
}

// String prints a write as the CPU sees it: register $2000-$2007, a hex byte.
func (w written) String() string {
	return fmt.Sprintf("$%04X=$%02X at %d,%d", 0x2000+int(w.reg), w.v, w.scanline, w.dot)
}

// String prints a draw with V in hex.
func (d drawn) String() string {
	return fmt.Sprintf("Scanline %d V=$%04X X=%d", d.scanline, d.v, d.x)
}

// fakeObserver records every event the PPU reports, in order.
type fakeObserver struct {
	writes []written
	draws  []drawn
}

// The PPU must accept a *fakeObserver as its Observer.
var _ ppu.Observer = (*fakeObserver)(nil)

func (o *fakeObserver) RegisterWritten(reg ppu.Register, v byte, scanline, dot int) {
	o.writes = append(o.writes, written{reg, v, scanline, dot})
}

func (o *fakeObserver) ScanlineDrawn(scanline int, v uint16, x byte) {
	o.draws = append(o.draws, drawn{scanline, v, x})
}

// observerTest is one table row for the observer: a starting PPU and
// cartridge, the calls to make on it, and the events expected.
type observerTest struct {
	name       string
	start      ppu.PPU
	cart       fakeCartridge    // the cartridge connected to start
	run        func(p *ppu.PPU) // register calls and Advances
	wantWrites []written        // the RegisterWritten calls, in order; nil for none
	wantDraws  []drawn          // the ScanlineDrawn calls, in order; nil for none
}

// checkObserver runs tt.run twice, on a copy of tt.start with a fakeObserver
// attached and on one with none, and expects the observer to have received
// tt.wantWrites and tt.wantDraws. Observing must change nothing else, so both
// PPUs and both cartridges must end the same.
func checkObserver(t *testing.T, tt observerTest) {
	t.Helper()

	plainCart := tt.cart
	plain := tt.start
	plain.Connect(&plainCart)
	tt.run(&plain)

	observedCart := tt.cart
	observed := tt.start
	observed.Connect(&observedCart)
	var obs fakeObserver
	observed.Observe(&obs)
	tt.run(&observed)

	// Detach the observer and share the cartridge, so the wiring compares
	// equal and only state is left to differ.
	observed.Observe(nil)
	observed.Connect(&plainCart)
	if observed != plain {
		t.Errorf("observing changed the PPU:\n%s", diff(observed, plain))
	}
	if observedCart != plainCart {
		t.Errorf("observing changed the cartridge:\n%s", diff(observedCart, plainCart))
	}

	if !slices.Equal(obs.writes, tt.wantWrites) {
		t.Errorf("RegisterWritten calls:\n got %v\nwant %v", obs.writes, tt.wantWrites)
	}
	if !slices.Equal(obs.draws, tt.wantDraws) {
		t.Errorf("ScanlineDrawn calls:\n got %v\nwant %v", obs.draws, tt.wantDraws)
	}
}

// stalePixel marks a frame buffer pixel nothing has drawn: it has emphasis
// bits set and is no colour a test draws, so a skipped pixel can't pass for
// a drawn one.
const stalePixel = 0x1FF

// staleFrame returns a frame buffer with every pixel stale.
func staleFrame() (fb [240][256]uint16) {
	for y := range fb {
		fillRow(&fb, y, stalePixel)
	}
	return fb
}

// fillRow sets every pixel of row y of fb to v.
func fillRow(fb *[240][256]uint16, y int, v uint16) {
	for x := range fb[y] {
		fb[y][x] = v
	}
}

// fillPixels sets pixels from up to, but not including, to of row y of fb
// to v.
func fillPixels(fb *[240][256]uint16, y, from, to int, v uint16) {
	for x := from; x < to; x++ {
		fb[y][x] = v
	}
}

// offscreenOAM returns OAM with every byte $FF: 64 sprites at Y 255, which
// no Scanline's evaluation keeps. A zero OAM is 64 sprites at Y 0 instead,
// on Scanlines 1-8.
func offscreenOAM() (oam [256]byte) {
	for i := range oam {
		oam[i] = 0xFF
	}
	return oam
}

// oamWith returns an off-screen OAM holding sprites, keyed by OAM index,
// 0-63. A sprite is its 4 bytes: Y, tile, attribute, X.
func oamWith(sprites map[int][4]byte) [256]byte {
	oam := offscreenOAM()
	for n, s := range sprites {
		copy(oam[n*4:], s[:])
	}
	return oam
}

// nineSpritesAt returns an off-screen OAM with sprites 0-8 at Y y: one more
// than a Scanline keeps, so a line that evaluates them sets SpriteOverflow.
func nineSpritesAt(y byte) [256]byte {
	sprites := make(map[int][4]byte)
	for n := range 9 {
		sprites[n] = [4]byte{y, byte(n), 0, byte(n)}
	}
	return oamWith(sprites)
}

// secondaryOAMWith returns SecondaryOAM holding sprites in slots from 0,
// and the slots after them empty ($FF).
func secondaryOAMWith(sprites ...[4]byte) [32]byte {
	s := emptySecondaryOAM()
	for slot, sprite := range sprites {
		copy(s[slot*4:], sprite[:])
	}
	return s
}

// emptySecondaryOAM returns SecondaryOAM as an evaluation that keeps no
// sprites leaves it: every slot $FF.
func emptySecondaryOAM() (s [32]byte) {
	for i := range s {
		s[i] = 0xFF
	}
	return s
}

// staleSecondaryOAM returns SecondaryOAM filled with $5A, as if left by an
// earlier evaluation, so a row sees whether evaluation overwrites it.
func staleSecondaryOAM() (s [32]byte) {
	for i := range s {
		s[i] = 0x5A
	}
	return s
}

// opaqueTileFF returns CHR with tile $FF of the $0000 table, $0FF0-$0FFF,
// all $FF: colour 3 in every pixel of every row. An empty SecondaryOAM slot
// names tile $FF, so a draw that took it for a sprite would show.
func opaqueTileFF() (chr [0x2000]byte) {
	for i := 0x0FF0; i <= 0x0FFF; i++ {
		chr[i] = 0xFF
	}
	return chr
}

// drawTest is one table row for background drawing: a starting PPU and
// cartridge, one Advance, and the expected result.
type drawTest struct {
	name     string
	start    ppu.PPU
	cart     fakeCartridge // the cartridge connected to start
	dots     int
	want     func(p *ppu.PPU)       // changes Advance should make to start, besides Dots
	wantCart func(c *fakeCartridge) // changes to cart; nil for none
}

// checkDraw runs tt.start.Advance(tt.dots) with tt.cart connected and expects
// the PPU to end as tt.start changed by tt.want, and the cartridge as tt.cart
// changed by tt.wantCart, with every other field the same. Like checkAdvance,
// it adds the Dots itself.
func checkDraw(t *testing.T, tt drawTest) {
	t.Helper()

	cart := tt.cart
	got := tt.start
	got.Connect(&cart)
	want := got // connected to the same cartridge, so the wiring compares equal
	want.Dots += uint64(tt.dots)
	tt.want(&want)

	got.Advance(tt.dots)
	if got != want {
		t.Errorf("Advance(%d) mismatch:\n%s", tt.dots, diff(got, want))
	}
	checkCart(t, cart, tt.cart, tt.wantCart)
}

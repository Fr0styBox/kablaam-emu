package debugger

import (
	"image"

	"github.com/seanscott00/kablaam-emu/nes"
	"github.com/seanscott00/kablaam-emu/nes/apu"
)

// AudioTabRow is one of the Audio tab's rows, as the last Update laid it out.
type AudioTabRow struct {
	Name, Trace              image.Rectangle
	Control, Period, Summary string
	Fields                   [2]image.Rectangle // Control's and Period's
	ControlFlash             float64            // how strongly each field flashes, from 0 to 1
	PeriodFlash              float64
	SummaryAt                image.Point
}

// AudioTabRows returns the Audio tab's rows, by channel.
func AudioTabRows(d *Debugger) []AudioTabRow {
	var rows []AudioTabRow
	for i, r := range d.bottom.layout.audio.rows {
		rows = append(rows, AudioTabRow{
			Name: r.name, Trace: r.trace,
			Control: r.fields[audioControl].text, Period: r.fields[audioPeriod].text, Summary: r.summary.text,
			Fields:       [2]image.Rectangle{r.fields[audioControl].rect, r.fields[audioPeriod].rect},
			ControlFlash: d.bottom.audioFlash.strengthOf(i*audioFields + audioControl),
			PeriodFlash:  d.bottom.audioFlash.strengthOf(i*audioFields + audioPeriod),
			SummaryAt:    r.summary.at,
		})
	}
	return rows
}

// AudioTabHeadings returns the headings over the Audio tab's columns.
func AudioTabHeadings(d *Debugger) []string {
	var out []string
	for _, h := range d.bottom.layout.audio.headings {
		out = append(out, h.text)
	}
	return out
}

// AudioTabColumn is one column of a trace.
type AudioTabColumn struct {
	Low, High int
	Drawn     bool
}

// AudioTabTrace returns the trace ch's row shows now, column by column.
func AudioTabTrace(d *Debugger, c *nes.Console, ch AudioChannel) []AudioTabColumn {
	var out []AudioTabColumn
	for _, col := range traceOf(&d.Run, &c.APU, ch, d.Run.State() == Running) {
		out = append(out, AudioTabColumn{col.low, col.high, col.drawn})
	}
	return out
}

// AudioTabPicture returns ch's trace as the last Update drew it.
func AudioTabPicture(d *Debugger, ch AudioChannel) *image.RGBA { return d.bottom.traces[ch].pixels }

// AudioTabRecord records levels as if run control had just run them.
func AudioTabRecord(r *RunControl, levels []apu.Outputs) { r.scope.record(levels) }

// AudioTabRecorded returns the levels run control holds, oldest first.
func AudioTabRecorded(r *RunControl) []apu.Outputs { return r.scope.samples }

// AudioTabSummary returns the line that decodes ch's registers in a.
func AudioTabSummary(a *apu.APU, ch AudioChannel) string { return channelRowOf(a, ch).summary }

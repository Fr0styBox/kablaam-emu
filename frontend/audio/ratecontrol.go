package audio

// AdjustRatio returns the resampling ratio to use for the next Frame: nominal,
// nudged to bring the buffer's fill (in device samples) back to target.
//
// A fuller buffer than the target means the output is made faster than the
// device plays it, so the ratio (input samples per output sample) goes up, to
// make fewer. An emptier one lowers it. The nudge is proportional to the
// error, and reaches MaxRatioAdjust when the fill is a whole Frame off, and
// never goes past it, so the pitch never audibly moves.
func AdjustRatio(nominal float64, fill, target int) float64 {
	const frame = SampleRate / FrameRate // device samples in one Frame
	adjust := MaxRatioAdjust * float64(fill-target) / frame
	adjust = max(-MaxRatioAdjust, min(MaxRatioAdjust, adjust))
	return nominal * (1 + adjust)
}

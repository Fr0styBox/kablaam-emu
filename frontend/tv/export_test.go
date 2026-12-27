package tv

// The parts of drawing that can be checked without the GPU, and the art's
// measurements, for the external tests.
var (
	ArtSize      = artSize
	Opening      = opening
	LevelsFor    = levelsFor
	OSDCorner    = osdCorner
	ShaderSource = shaderSource
	SnowPixels   = snowPixels
	SnowTick     = snowTick
)

// LiftedSettings is what the shader draws s as, part way through a Lift.
func LiftedSettings(l Lift, s Settings) Settings { return l.settings(s) }

// LiftedArt is the art's scale, and where its top-left corner goes, part way
// through a Lift.
func LiftedArt(l Lift, p Placement) (scale, x, y float64) { return l.art(p) }

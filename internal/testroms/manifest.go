package testroms

// Kind says whether an entry can fail the run. See "Gates and Landmarks" in
// docs/agents/test-rom-harness.md.
type Kind int

const (
	// Gate must pass: a failure fails the run.
	Gate Kind = iota
	// Landmark runs but never fails: a failure is a skip, and a pass
	// suggests promoting it to a Gate.
	Landmark
)

// Judge is how an entry decides pass or fail.
type Judge int

const (
	// JudgeGoldenLog compares the CPU with a trace log line by line; see
	// GoldenLog. The judges start at 1, so an entry that sets none fails
	// as an unknown judge instead of running as a golden log.
	JudgeGoldenLog Judge = iota + 1
)

// DefaultFrames is the frame budget of an entry that sets none: about 10 s
// emulated.
const DefaultFrames = 600

// Entry is one test ROM run by the harness, as one subtest of TestROMs.
type Entry struct {
	Name   string // subtest name, <suite>/<rom>
	ROM    Asset
	Kind   Kind
	Judge  Judge
	Frames int // frame budget for judges that run by frames; 0 means DefaultFrames

	// For JudgeGoldenLog.
	Log   Asset
	Lines int // log lines to check; 0 means all of them
}

// Assets returns the files e reads from the cache.
func (e Entry) Assets() []Asset {
	assets := []Asset{e.ROM}
	if e.Log != (Asset{}) {
		assets = append(assets, e.Log)
	}
	return assets
}

// ManifestAssets returns every file the Manifest reads, for FetchAssets.
// Files shared by several entries appear once per entry.
func ManifestAssets() []Asset {
	var assets []Asset
	for _, e := range Manifest {
		assets = append(assets, e.Assets()...)
	}
	return assets
}

// nestest's ROM and golden log, from its author's site. The hashes were
// computed once, when they were added here.
var (
	nestestROM = Asset{
		Path:   "nestest/nestest.nes",
		URL:    "https://www.qmtpro.com/~nes/misc/nestest.nes",
		SHA256: "f67d55fd6b3cf0bad1cc85f1df0d739c65b53e79cecb7fea8f77ec0eadab0004",
	}
	nestestLog = Asset{
		Path:   "nestest/nestest.log",
		URL:    "https://www.qmtpro.com/~nes/misc/nestest.log",
		SHA256: "627c8e180b1a924dfa705c5dc6958fad7ab75a62de556173caf880ccc1337540",
	}
)

// nestestOfficialLines is how many lines of nestest.log test official
// opcodes. Line 5004 is the first unofficial one (*NOP $A9).
const nestestOfficialLines = 5003

// blarggCommit pins the christopherpow/nes-test-roms mirror of blargg's test
// ROMs (master, 2022-03-02).
const blarggCommit = "95d8f621ae55cee0d09b91519a8989ae0e64753b"

// blargg returns the Asset for path in the pinned blargg mirror, cached
// under blargg/.
//
//lint:ignore U1000 the $6000 judge's entries (#47) are its first users.
func blargg(path, sha256 string) Asset {
	return Asset{
		Path:   "blargg/" + path,
		URL:    "https://raw.githubusercontent.com/christopherpow/nes-test-roms/" + blarggCommit + "/" + path,
		SHA256: sha256,
	}
}

// Manifest is every test ROM the harness runs. A ROM joins as a Gate when the
// milestone it gates starts; see docs/plan/milestones.md.
var Manifest = []Entry{
	{
		Name:  "nestest/official",
		ROM:   nestestROM,
		Kind:  Gate,
		Judge: JudgeGoldenLog,
		Log:   nestestLog,
		Lines: nestestOfficialLines,
	},
	{
		// The unofficial opcodes start at line 5004, but reaching them
		// means running lines 1-5003 first, so this checks the whole log.
		Name:  "nestest/unofficial",
		ROM:   nestestROM,
		Kind:  Landmark,
		Judge: JudgeGoldenLog,
		Log:   nestestLog,
	},
}

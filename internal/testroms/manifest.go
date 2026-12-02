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
	// JudgeStatus6000 runs a blargg ROM until it reports at $6000; see
	// Status6000.
	JudgeStatus6000
)

// CyclesPerFrame is how many CPU cycles the judges count as one frame, until
// the PPU milestone adds a frame counter: an NTSC frame is 29,780.5 cycles.
const CyclesPerFrame = 29781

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

// FrameBudget returns e's frame budget: Frames, or DefaultFrames when it is 0.
func (e Entry) FrameBudget() int {
	if e.Frames == 0 {
		return DefaultFrames
	}
	return e.Frames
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

// BlarggURL returns the URL of path, a slash-separated path in the mirror
// such as "cpu_reset/registers.nes", at the pinned blargg commit.
func BlarggURL(path string) string {
	return "https://raw.githubusercontent.com/christopherpow/nes-test-roms/" + blarggCommit + "/" + path
}

// blargg returns the Asset for path in the pinned blargg mirror, cached
// under blargg/.
func blargg(path, sha256 string) Asset {
	return Asset{
		Path:   "blargg/" + path,
		URL:    BlarggURL(path),
		SHA256: sha256,
	}
}

// blargg6000 returns the entry for a blargg ROM judged by $6000 status.
func blargg6000(name string, kind Kind, rom Asset) Entry {
	return Entry{Name: name, ROM: rom, Kind: kind, Judge: JudgeStatus6000}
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

	blargg6000("blargg/cpu_reset/ram_after_reset", Gate,
		blargg("cpu_reset/ram_after_reset.nes", "f1802a5618aaaa0c4d592caa45b0b13c54082af93fc311bda0c27bceacbc7c7f")),
	blargg6000("blargg/cpu_reset/registers", Gate,
		blargg("cpu_reset/registers.nes", "a30f33fb6c9f56012fba38dc85ddc3dccc06bfc0b25fef7711b63f8207279715")),

	// instr_test-v5's singles mix unofficial opcodes into their official
	// ones, so they are Landmarks until the CPU has the unofficial opcodes.
	// The hashes were computed once, when they were added here.
	blargg6000("blargg/instr_test/01-basics", Landmark,
		blargg("instr_test-v5/rom_singles/01-basics.nes", "4dd1cdd406bc3f747972e7da314ce8ca89321eb7a836c1ced569ee54ae44a384")),
	blargg6000("blargg/instr_test/02-implied", Landmark,
		blargg("instr_test-v5/rom_singles/02-implied.nes", "1c4d4fa130cf6feebc072543a5cd3627ae71063b56b08642bf43e9a6c6f44996")),
	blargg6000("blargg/instr_test/03-immediate", Landmark,
		blargg("instr_test-v5/rom_singles/03-immediate.nes", "6f7ad8ff31c762c37deaee0f323df03eb94025cf1f3b0343ebe6fe567da0e943")),
	blargg6000("blargg/instr_test/04-zero_page", Landmark,
		blargg("instr_test-v5/rom_singles/04-zero_page.nes", "7a8feada4bb4460250c8f05401e5d728878bbe71956756d0b11d488e57eb12fd")),
	blargg6000("blargg/instr_test/05-zp_xy", Landmark,
		blargg("instr_test-v5/rom_singles/05-zp_xy.nes", "767f422dc4e651e331456b207f7c6d60d19329fde0c0827e83591dbd91ae5e23")),
	blargg6000("blargg/instr_test/06-absolute", Landmark,
		blargg("instr_test-v5/rom_singles/06-absolute.nes", "98df36dc4fcc4f37d9eb0539c71283020776b1e5dc6a6ce58671739a8d6534af")),
	blargg6000("blargg/instr_test/07-abs_xy", Landmark,
		blargg("instr_test-v5/rom_singles/07-abs_xy.nes", "9ff58d77d8d384cc918fcd3ed877898c5e7330cd475ed2dafb11cbe80ff32eff")),
	blargg6000("blargg/instr_test/08-ind_x", Landmark,
		blargg("instr_test-v5/rom_singles/08-ind_x.nes", "2ec6f5d4a8caee5d8295cebe563f203c26ea9bc05f1dbc967feb88f5dc4f261f")),
	blargg6000("blargg/instr_test/09-ind_y", Landmark,
		blargg("instr_test-v5/rom_singles/09-ind_y.nes", "0fbc8b228d5daa83a4a083bf87ae3a61b5247ebdd91a6b91c8cf8c42784804ac")),
	blargg6000("blargg/instr_test/10-branches", Landmark,
		blargg("instr_test-v5/rom_singles/10-branches.nes", "63ab768e88931db6f7dfcfafe43d5e29ebc3dcb80da8fc7fcda8c930f34aef54")),
	blargg6000("blargg/instr_test/11-stack", Landmark,
		blargg("instr_test-v5/rom_singles/11-stack.nes", "c534191fe3ea4c8940944fda98dd58eb42710268d453f97e8e2c4ae7f15f9cdb")),
}

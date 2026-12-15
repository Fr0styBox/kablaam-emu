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
	// JudgeZeroPage runs a blargg 2005 PPU ROM for its frame budget, then
	// reads its result byte at the entry's Result; see ZeroPage.
	JudgeZeroPage
	// JudgeFrameHash runs a screen-only ROM for its frame budget and
	// compares a hash of the frame buffer with the entry's Hash, which a
	// human approved; see FrameHash.
	JudgeFrameHash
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
	Lines int  // log lines to check; 0 means all of them
	PPU   bool // also compare the log's PPU column (Scanline and Dot)

	// For JudgeZeroPage.
	Result uint16 // the result byte's address: $F0 or $F8

	// For JudgeFrameHash: the frame buffer's SHA-256 (see HashFrame), in
	// hex. A human pastes it in after looking at the PNG the harness
	// writes; "" means none is approved yet, and the entry fails.
	Hash string
}

// FrameBudget returns e's frame budget: Frames, or DefaultFrames when it is 0.
func (e Entry) FrameBudget() int {
	if e.Frames == 0 {
		return DefaultFrames
	}
	return e.Frames
}

// Assets returns the files e reads, from the cache or, if Committed, from
// testdata/roms.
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

// holyMapperel returns the Asset for name, a ROM from Holy Mapperel 0.02's
// release (github.com/pinobatch/holy-mapperel, zlib licensed). It is
// committed under testdata/roms/holy-mapperel/ with its LICENSE, since the
// release ships as a .7z the fetcher can't unpack. The hashes were computed
// once, when the ROMs were added.
func holyMapperel(name, sha256 string) Asset {
	return Asset{Path: "holy-mapperel/" + name, SHA256: sha256}
}

// blargg6000 returns the entry for a blargg ROM judged by $6000 status.
func blargg6000(name string, kind Kind, rom Asset) Entry {
	return Entry{Name: name, ROM: rom, Kind: kind, Judge: JudgeStatus6000}
}

// ppu2005 returns the entry for a blargg_ppu_tests_2005 ROM, which leaves its
// result at $F0. Their readme lists each ROM's error codes.
func ppu2005(name string, kind Kind, rom Asset) Entry {
	return Entry{Name: name, ROM: rom, Kind: kind, Judge: JudgeZeroPage, Result: 0xF0}
}

// spriteF8 returns the entry for a sprite_hit_tests_2005 or
// sprite_overflow_tests ROM, which leaves its result at $F8 and runs for
// frames. Their readmes list each ROM's error codes.
func spriteF8(name string, kind Kind, frames int, rom Asset) Entry {
	return Entry{Name: name, ROM: rom, Kind: kind, Judge: JudgeZeroPage, Result: 0xF8, Frames: frames}
}

// Frame budgets for the sprite ROMs. Their readmes give no run times, so
// these come from their source (each ROM's .asm or .a, in source/ beside it
// in the mirror), checked against the frame each passing ROM stored its
// result in when they were added. Both suites store the result before their
// slow on-screen and beeped report, so a budget only has to reach that store.
const (
	// spriteChecksFrames is the budget of the ROMs without timing checks.
	// Each check waits for VBL, then runs about one frame with rendering on
	// and reads $2002, so about 2 frames a check. The most any of these ROMs
	// runs is 10 checks (sprite hit 01.basics, which passed in frame 26),
	// after about 7 frames of setup.
	spriteChecksFrames = 120
	// spriteTimingFrames is the budget of the timing ROMs. Each timing check
	// first syncs the CPU to the PPU clock (sync_ppu_20, in ppu_sync.a),
	// which steps its reads by a third of a CPU cycle a frame until VBL lines
	// up: up to about 25 frames. The most any of these ROMs runs is 7 (sprite
	// overflow 3.Timing), about 190 frames at worst; sprite hit
	// 11.edge_timing passed in frame 70.
	spriteTimingFrames = 300
)

// Manifest is every test ROM the harness runs. A Gate ROM joins as a Landmark
// when the milestone it gates starts, and becomes a Gate once it passes; see
// docs/agents/test-rom-harness.md.
var Manifest = []Entry{
	{
		Name:  "nestest/official",
		ROM:   nestestROM,
		Kind:  Gate,
		Judge: JudgeGoldenLog,
		Log:   nestestLog,
		PPU:   true,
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
		PPU:   true,
	},

	blargg6000("blargg/cpu_reset/ram_after_reset", Gate,
		blargg("cpu_reset/ram_after_reset.nes", "f1802a5618aaaa0c4d592caa45b0b13c54082af93fc311bda0c27bceacbc7c7f")),
	blargg6000("blargg/cpu_reset/registers", Gate,
		blargg("cpu_reset/registers.nes", "a30f33fb6c9f56012fba38dc85ddc3dccc06bfc0b25fef7711b63f8207279715")),

	// instr_test-v5's singles mix unofficial opcodes into their official
	// ones, so they are Landmarks until the CPU has the unofficial opcodes.
	// 01, 10 and 11 need none and pass, so they are Gates that pin the
	// behavior. The hashes were computed once, when they were added here.
	blargg6000("blargg/instr_test/01-basics", Gate,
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
	blargg6000("blargg/instr_test/10-branches", Gate,
		blargg("instr_test-v5/rom_singles/10-branches.nes", "63ab768e88931db6f7dfcfafe43d5e29ebc3dcb80da8fc7fcda8c930f34aef54")),
	blargg6000("blargg/instr_test/11-stack", Gate,
		blargg("instr_test-v5/rom_singles/11-stack.nes", "c534191fe3ea4c8940944fda98dd58eb42710268d453f97e8e2c4ae7f15f9cdb")),

	// Milestone 3's Gates.
	ppu2005("blargg/ppu_tests_2005/palette_ram", Gate,
		blargg("blargg_ppu_tests_2005.09.15b/palette_ram.nes", "11c1de16c67795b247169819a34b9d4dd46165478d6de19d7cd6e7311e906a80")),
	ppu2005("blargg/ppu_tests_2005/vram_access", Gate,
		blargg("blargg_ppu_tests_2005.09.15b/vram_access.nes", "a0cde2a3c98d9f62afcba62d4e8f4f4228574ff96ce96fbfdc777e1393c16ee6")),
	ppu2005("blargg/ppu_tests_2005/sprite_ram", Gate,
		blargg("blargg_ppu_tests_2005.09.15b/sprite_ram.nes", "81275795ea64dfe22f05e35ef3316e6cf84eba40fc9538fc637a08bf263a3110")),
	blargg6000("blargg/ppu_vbl_nmi/01-vbl_basics", Gate,
		blargg("ppu_vbl_nmi/rom_singles/01-vbl_basics.nes", "06aea5af4edab4e3141c939cd5ac9936f8758203b25dcaf84ae1a09db49e024a")),
	blargg6000("blargg/oam_read", Gate,
		blargg("oam_read/oam_read.nes", "f298973dabeb61ca35007445f7a615f77e87703c958c870986af83b1aabde926")),
	// Planned as a Landmark, promoted once it passed.
	blargg6000("blargg/ppu_vbl_nmi/03-vbl_clear_time", Gate,
		blargg("ppu_vbl_nmi/rom_singles/03-vbl_clear_time.nes", "787fdaa4dd6c5b6df5f4308fb6d55b57e2c2f69bd5ecdf8ad5c69735db4fcc72")),

	// Landmarks: PPU timing past milestone 3's Gates.
	blargg6000("blargg/ppu_vbl_nmi/02-vbl_set_time", Landmark,
		blargg("ppu_vbl_nmi/rom_singles/02-vbl_set_time.nes", "dd98856130078844e3aa4bd95a9be8ab501ea84c089f1d8ad49a1b20af4b3a80")),
	ppu2005("blargg/ppu_tests_2005/vbl_clear_time", Landmark,
		blargg("blargg_ppu_tests_2005.09.15b/vbl_clear_time.nes", "1a1d3ae8062ce0d4f1f3eafa35bf3c3e5df94fe198e7630a09678a60b03b73a0")),
	blargg6000("blargg/ppu_open_bus", Landmark,
		blargg("ppu_open_bus/ppu_open_bus.nes", "d4208a3ff6340532dd0fced7f9d408d5b6585853a0ddc9c1f64ee1722ef08e67")),

	// Milestone 4's Gate. The hash is the NROM pass screen, approved by the
	// author; its full-width line on row 212 is the ROM's own (tile $1F).
	{
		Name:  "holy-mapperel/M0_P32K_C8K_V",
		ROM:   holyMapperel("M0_P32K_C8K_V.nes", "16ad2760079963170df9f4f0ad60b87419402fd89ab832037639fe8b54e6d6fc"),
		Kind:  Gate,
		Judge: JudgeFrameHash,
		Hash:  "1fa34edd1b5084cf6b8712b703ccc8e12fbbdec22c18066efcfc17b59a0cefb5",
	},

	// The odd-frame Dot skip. Planned as Landmarks, promoted once they passed.
	blargg6000("blargg/ppu_vbl_nmi/09-even_odd_frames", Gate,
		blargg("ppu_vbl_nmi/rom_singles/09-even_odd_frames.nes", "1ac04283021ddd9294cc74ee709c55e20a350dc4815c15a8a93b3654837e858d")),
	blargg6000("blargg/ppu_vbl_nmi/10-even_odd_timing", Gate,
		blargg("ppu_vbl_nmi/rom_singles/10-even_odd_timing.nes", "7217d2d172ce11ad45c4da40c2f22201cf0eb758bc2cd8dd39d2cf0a7d4ca83e")),

	// Milestone 5's Gates: sprite 0 hit 01-06 and sprite overflow 1-2. They
	// already passed when they were added, so they joined as Gates.
	spriteF8("blargg/sprite_hit_tests_2005/01.basics", Gate, spriteChecksFrames,
		blargg("sprite_hit_tests_2005.10.05/01.basics.nes", "51819e8e502bd88fe3b7244198a074dbeef2e848f66c587be04b04f1f0d4bb52")),
	spriteF8("blargg/sprite_hit_tests_2005/02.alignment", Gate, spriteChecksFrames,
		blargg("sprite_hit_tests_2005.10.05/02.alignment.nes", "125bbb3ce1e67370f1f4559c2ad3221e52a3e98880b9789400292b5f3a8b39e6")),
	spriteF8("blargg/sprite_hit_tests_2005/03.corners", Gate, spriteChecksFrames,
		blargg("sprite_hit_tests_2005.10.05/03.corners.nes", "9dd57776bc6267fe6183c5521d67cbe3fccc6662ae545eb2c419949bf39644d3")),
	spriteF8("blargg/sprite_hit_tests_2005/04.flip", Gate, spriteChecksFrames,
		blargg("sprite_hit_tests_2005.10.05/04.flip.nes", "5f7142bddb51b7577f93fa22f9f668efebbeea00346d7255089e1863acb9d46a")),
	spriteF8("blargg/sprite_hit_tests_2005/05.left_clip", Gate, spriteChecksFrames,
		blargg("sprite_hit_tests_2005.10.05/05.left_clip.nes", "69b329658c17b953f149c2f0de77eb272089df22c815bd2fd3d6f43206791c13")),
	spriteF8("blargg/sprite_hit_tests_2005/06.right_edge", Gate, spriteChecksFrames,
		blargg("sprite_hit_tests_2005.10.05/06.right_edge.nes", "8e6653fcb869e06873e29e5e4423122ea72ba0bf38f3ba9e39f471420db759a4")),
	spriteF8("blargg/sprite_overflow_tests/1.Basics", Gate, spriteChecksFrames,
		blargg("sprite_overflow_tests/1.Basics.nes", "1a6782f63ccb3a3dd1aa6a24272036c9c3aa232c2d1ff0b21e872741a3ee4fe2")),
	spriteF8("blargg/sprite_overflow_tests/2.Details", Gate, spriteChecksFrames,
		blargg("sprite_overflow_tests/2.Details.nes", "6405a7ff1042fe7a50d9bfe521e43460a3251799425bd3e1863b29b67e7cd587")),

	// Sprite behavior past milestone 5's Gates. Planned as Landmarks,
	// promoted once they passed.
	spriteF8("blargg/sprite_hit_tests_2005/07.screen_bottom", Gate, spriteChecksFrames,
		blargg("sprite_hit_tests_2005.10.05/07.screen_bottom.nes", "05849956f80267838c5b6556310266b794078a4300841cbb36339fd141905a0b")),
	spriteF8("blargg/sprite_hit_tests_2005/08.double_height", Gate, spriteChecksFrames,
		blargg("sprite_hit_tests_2005.10.05/08.double_height.nes", "127fd966b6b32d6d88a53c5f59d7e938827783c9ad056091f119be1c4ab21c71")),
	spriteF8("blargg/sprite_hit_tests_2005/09.timing_basics", Gate, spriteTimingFrames,
		blargg("sprite_hit_tests_2005.10.05/09.timing_basics.nes", "311698c717e50150edd0b5fd0016c41de686463205c20efb5630d6adb90859fd")),
	spriteF8("blargg/sprite_hit_tests_2005/10.timing_order", Gate, spriteTimingFrames,
		blargg("sprite_hit_tests_2005.10.05/10.timing_order.nes", "0f36bc07bfe51c416e3cc1a5231053572aa6b15aa60e6d2fd0568be49b6dc2e9")),
	spriteF8("blargg/sprite_hit_tests_2005/11.edge_timing", Gate, spriteTimingFrames,
		blargg("sprite_hit_tests_2005.10.05/11.edge_timing.nes", "5a7c121f6e76617be88a0a7035c0e402293be5c685c95b97190a8d70835736ab")),
	spriteF8("blargg/sprite_overflow_tests/5.Emulator", Gate, spriteChecksFrames,
		blargg("sprite_overflow_tests/5.Emulator.nes", "cf994454219696de82794f0b84f2bd63458444d12a1171c85bba8697ab94acb4")),

	// Landmarks: sprite overflow timing and the PPU's buggy sprite
	// evaluation after the 8th sprite.
	spriteF8("blargg/sprite_overflow_tests/3.Timing", Landmark, spriteTimingFrames,
		blargg("sprite_overflow_tests/3.Timing.nes", "2252ec8fc35932b408f409ef9b6863edf084aa871fc10ad180b0ac4c2468ef8c")),
	spriteF8("blargg/sprite_overflow_tests/4.Obscure", Landmark, spriteChecksFrames,
		blargg("sprite_overflow_tests/4.Obscure.nes", "aebf2199344321465ae0d8dcd81f6c528c7f661f31f1814711365b4e573a8263")),
}

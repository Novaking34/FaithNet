// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          tests/unit/substrate/boot_test.go
// @id            test.unit.substrate.boot
// @layer         Layer 4: Tier-2 Unit Verification Suite (BIOS Boot Card)
// @archetype     verification_suite | unit_isolation
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-11-20
// @updated       2026-12-05
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Strict 1:1 Tier-2 4-Section Unit Suite for substrate/boot.go
// @maturity      Rev 5 Operational Baseline | Wave A Tools Alignment
// @chassis       zero-external-deps | Isolated BIOS JSON & < 2KB ceiling test
// @scale         O(1) fixed SSOT boot card verification
// @seams         in: substrate, tests/common | target: substrate/boot.go
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. Covers Always Pass, Never Fail, Limits, Emergence.
// =============================================================================

package substrate_unit_test

// =============================================================================
// BLOCK 2: OPENING BLOCK
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages ---
import (
	"github.com/CreativeWorkzStudio/cpi-si-cli/substrate"
	"github.com/CreativeWorkzStudio/cpi-si-cli/tests/common"
)

const bootUnitSuiteName = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.boot"

// =============================================================================
// BLOCK 3: BODY BLOCK / FOUR-SECTION ONTOLOGICAL TEST SUITE
// =============================================================================

// --- Section 1: Always Pass (Nominal BIOS Orientation Hydration) ---

func TestBootUnit_Sec1_NominalBootCardHydration(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	var buf bytes.Buffer
	if err := substrate.RunBoot(agents, substrate.BootOptions{SkipTailProbe: true}, &buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"Silas Oren", "seanje_lenox_wise", "test-box", "SKILLS:      1", "active=1", "GAMES:       0 registered", "LINGO: SYNTAX+KEYWORD"} {
		if !strings.Contains(out, want) {
			t.Fatalf("[SEC 1] boot card missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "LIVE_BODY:") || strings.Contains(out, "MOUNT:") || strings.Contains(out, "REEL:") || strings.Contains(out, "SIGNALS:") {
		t.Fatalf("[SEC 1] minimal fixture unexpectedly rendered live/mount/reel/signals lines:\n%s", out)
	}
}

// --- Section 2: Never Fail (Missing / Corrupt Mandatory JSON SSOTs) ---

func TestBootUnit_Sec2_FailsLoudlyOnMissingOrCorruptJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := substrate.RunBoot(t.TempDir(), substrate.BootOptions{SkipTailProbe: true}, &buf); err == nil {
		t.Fatalf("[SEC 2] missing hardware_calibration.json unexpectedly passed")
	}

	agents := common.BuildMinimalCleanSubstrate(t)
	common.WriteFixtureFile(t, filepath.Join(agents, "identity", "profiles", "silas_oren", "profile.json"), "{corrupt")
	buf.Reset()
	if err := substrate.RunBoot(agents, substrate.BootOptions{SkipTailProbe: true}, &buf); err == nil {
		t.Fatalf("[SEC 2] corrupt profile.json unexpectedly passed")
	}
}

// --- Section 3: Invariants & Limits (Strict < 2 KB Token Budget Envelope) ---

func TestBootUnit_Sec3_EnforcesUnder2KBEnvelope(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	brain := t.TempDir()
	row, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "created_at": "2026-11-20T12:00:00Z", "content": "hi"})
	common.WriteFakeTranscript(t, brain, "sess-prev", []string{string(row)}, time.Now())

	var buf bytes.Buffer
	if err := substrate.RunBoot(agents, substrate.BootOptions{BrainDir: brain, ExcludeID: "sess-cur"}, &buf); err != nil {
		t.Fatal(err)
	}
	if buf.Len() >= substrate.MaxBootCardBytes {
		t.Fatalf("[SEC 3] boot card size %d exceeded ceiling %d", buf.Len(), substrate.MaxBootCardBytes)
	}
}

func TestBootUnit_Sec3_LiveBodyMountReelSignalsStayUnder2KB(t *testing.T) {
	agents, sysRoot := buildFakeHostRootFS(t)
	rtSkills := t.TempDir()
	common.WriteFixtureFile(t, filepath.Join(rtSkills, "cpi-si-covenant", "SKILL.md"), "---\nname: cpi-si-covenant\ndescription: OLD_DRIFTED\n---\n")

	rDoc := buildCompileReelDoc()
	if err := substrate.SaveReel(filepath.Join(agents, filepath.FromSlash(substrate.DefaultReelRelPath)), rDoc); err != nil {
		t.Fatal(err)
	}
	sDoc := substrate.NewSignalLedgerDoc()
	_, _ = substrate.RecordAHA(&sDoc, "A", []string{"Turn 1", "Scene C"}, "Passive boot checks live_world")
	if err := substrate.SaveSignalLedger(filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath)), sDoc); err != nil {
		t.Fatal(err)
	}

	brain := t.TempDir()
	row, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "created_at": "2026-12-03T02:00:00Z", "content": "hi"})
	common.WriteFakeTranscript(t, brain, "sess-prev", []string{string(row)}, time.Now())

	var buf bytes.Buffer
	meta := &substrate.AgentsResolution{Path: agents, Mode: "staged", ParkedRoot: true}
	if err := substrate.RunBoot(agents, substrate.BootOptions{
		BrainDir:         brain,
		ExcludeID:        "",
		HostRootFS:       sysRoot,
		RuntimeSkillsDir: rtSkills,
		ResolutionMeta:   meta,
	}, &buf); err != nil {
		t.Fatal(err)
	}
	if buf.Len() >= substrate.MaxBootCardBytes {
		t.Fatalf("[SEC 3] enriched boot card size %d exceeded ceiling %d:\n%s", buf.Len(), substrate.MaxBootCardBytes, buf.String())
	}
	out := buf.String()
	for _, want := range []string{
		"LIVE_BODY:   avail=10199MiB/res=3072MiB | kdump=512MiB(pending) | gpu=suspended | pkg=66C | drift=0",
		"MOUNT:       staged(parked=![.agents]) | runtime_skills_drift=1 (sync held)",
		"REEL:        mode=compile | frontier=C | popped=C(operator) | held=B(duo) | sunk=A",
		"SIGNALS:     open_dings=0 | hypotheses=0 | verified_inf=0 | ahas=1",
		"-> run 'cpi-si tail'",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("[SEC 3] missing %q in boot card:\n%s", want, out)
		}
	}
	if strings.Contains(out, "--exclude '") {
		t.Fatalf("[SEC 3] dangling --exclude flag remained in boot card:\n%s", out)
	}
}

// --- Section 4: Emergence (STARTED vs PRIOR_XFER, Preflight & Ready) ---

func TestBootUnit_Sec4_TransferVsStartedHintPreflightAndReadiness(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	brain := t.TempDir()

	var startedBuf bytes.Buffer
	if err := substrate.RunBoot(agents, substrate.BootOptions{BrainDir: filepath.Join(brain, "none")}, &startedBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(startedBuf.String(), "STARTED posture") {
		t.Fatalf("[SEC 4] expected STARTED posture notice:\n%s", startedBuf.String())
	}

	row, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "created_at": "2026-11-20T12:00:00Z", "content": "hi"})
	common.WriteFakeTranscript(t, brain, "sess-prior", []string{string(row)}, time.Now())
	var xferBuf bytes.Buffer
	if err := substrate.RunBoot(agents, substrate.BootOptions{BrainDir: brain, ExcludeID: "sess-cur"}, &xferBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(xferBuf.String(), "PRIOR_XFER:  sess-prior") || !strings.Contains(xferBuf.String(), "tail --exclude sess-cur") {
		t.Fatalf("[SEC 4] expected PRIOR_XFER hint:\n%s", xferBuf.String())
	}

	common.AssertCheckPass(t, substrate.PreflightBoot(), "PreflightBoot")
	if !substrate.IsBootReady() {
		t.Fatalf("[SEC 4] IsBootReady returned false")
	}
}

func TestBootUnit_Sec4_DualBrainPriorXferAndUnder2KB(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	ideBrain := t.TempDir()
	cliBrain := t.TempDir()
	now := time.Now()

	row, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "created_at": "2026-12-01T12:00:00Z", "content": "hi"})
	ideCompact := common.WriteFakeTranscript(t, ideBrain, "ide-sess", []string{string(row)}, now.Add(-1*time.Hour))
	if err := os.WriteFile(filepath.Join(filepath.Dir(ideCompact), "transcript_full.jsonl"), []byte(string(row)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	common.WriteFakeTranscript(t, cliBrain, "cli-sess", []string{string(row)}, now.Add(-6*time.Hour))
	common.WriteFixtureFile(t, filepath.Join(agents, "language", "reference", "TERMINOLOGY.md"), common.ValidMarkdownDoc("TERMINOLOGY.md"))
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "registry.toml"), "[schema]\ngame_count = 1\n[[games]]\nid = \"g1\"\nslug = \"demo\"\nname = \"Demo\"\ngame_type = \"single_law_board\"\nstatus = \"ACTIVE_PLAYABLE\"\nbackend_adoc = \"demo.adoc\"\nfrontend_md = \"demo.md\"\n[audit]\nexpected_game_count = 1\n")

	var buf bytes.Buffer
	if err := substrate.RunBoot(agents, substrate.BootOptions{
		BrainDir:    ideBrain,
		CLIBrainDir: cliBrain,
		ExcludeID:   "cur-sess",
	}, &buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if buf.Len() >= substrate.MaxBootCardBytes {
		t.Fatalf("[SEC 4] dual-brain boot card exceeded %dB (%dB)", substrate.MaxBootCardBytes, buf.Len())
	}
	if !strings.Contains(out, "PRIOR_XFER:  [IDE] ide-sess") || !strings.Contains(out, "full ") || !strings.Contains(out, "weight=LIGHT") || !strings.Contains(out, "GAMES:       1 active (demo) | LINGO: TERMINOLOGY.md") || !strings.Contains(out, "COLD_CUES:   none (<4h)") {
		t.Fatalf("[SEC 4] expected dual-brain + full/weight + games + terminology + cold cues:\n%s", out)
	}

	// Verify temporal_gap + cross_surface_cli_newer cue firing when CLI is newest and >= 4h old.
	cliOldDir := t.TempDir()
	common.WriteFakeTranscript(t, cliOldDir, "cli-old", []string{string(row)}, now.Add(-5*time.Hour))
	var coldBuf bytes.Buffer
	if err := substrate.RunBoot(agents, substrate.BootOptions{
		BrainDir:    t.TempDir(),
		CLIBrainDir: cliOldDir,
		ExcludeID:   "cur-sess",
	}, &coldBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(coldBuf.String(), "temporal_gap(") || !strings.Contains(coldBuf.String(), "cross_surface_cli_newer=true") {
		t.Fatalf("[SEC 4] expected COLD_CUES temporal_gap + cross_surface_cli_newer:\n%s", coldBuf.String())
	}
	if strings.Contains(coldBuf.String(), "operator_shift_gap") {
		t.Fatalf("[SEC 4] 5h gap should not trigger >=8h operator_shift_gap:\n%s", coldBuf.String())
	}

	// Verify >=8h gap emits operator_shift_gap punchcard cue while staying < 2KB.
	shiftDir := t.TempDir()
	common.WriteFakeTranscript(t, shiftDir, "ide-shift", []string{string(row)}, now.Add(-10*time.Hour))
	var shiftBuf bytes.Buffer
	if err := substrate.RunBoot(agents, substrate.BootOptions{
		BrainDir:    shiftDir,
		CLIBrainDir: t.TempDir(),
		ExcludeID:   "cur-sess",
	}, &shiftBuf); err != nil {
		t.Fatal(err)
	}
	if shiftBuf.Len() >= substrate.MaxBootCardBytes {
		t.Fatalf("[SEC 4] shift-gap boot card exceeded %dB (%dB)", substrate.MaxBootCardBytes, shiftBuf.Len())
	}
	if !strings.Contains(shiftBuf.String(), "temporal_gap(") || !strings.Contains(shiftBuf.String(), "operator_shift_gap(>=8h: punchcard_reentry)") {
		t.Fatalf("[SEC 4] expected both temporal_gap and operator_shift_gap:\n%s", shiftBuf.String())
	}
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// =============================================================================

func TestBootUnit_Block4_SuiteSummaryAudit(t *testing.T) {
	t.Logf("%s: < 2KB BIOS card hydration, STARTED/PRIOR_XFER cues & fail paths verified.", bootUnitSuiteName)
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// =============================================================================
// End of tests/unit/substrate/boot_test.go

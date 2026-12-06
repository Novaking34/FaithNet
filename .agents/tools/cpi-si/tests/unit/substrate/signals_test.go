// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          tests/unit/substrate/signals_test.go
// @id            test.unit.substrate.signals
// @layer         Layer 4: Tier-2 Unit Verification Suite (Epistemic Signals)
// @archetype     verification_suite | unit_isolation
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-12-03
// @updated       2026-12-03
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Strict 1:1 Tier-2 4-Section Unit Suite for substrate/signals.go
// @maturity      Rev 5 Operational Baseline | Scene A Self-Owned Tooling
// @chassis       zero-external-deps | Isolated signal ledger & JSONL scan tests
// @scale         O(N_signals + N_lines) verification suite
// @seams         in: substrate, tests/common | target: substrate/signals.go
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

const signalsUnitSuiteName = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.signals"

// =============================================================================
// BLOCK 3: BODY BLOCK / FOUR-SECTION ONTOLOGICAL TEST SUITE
// =============================================================================

// --- Section 1: Always Pass (Nominal DING, INFERENCE, AHA & Beat Check) ---

func TestSignalsUnit_Sec1_LifecycleAndCLIOperations(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))
	doc := substrate.NewSignalLedgerDoc()

	d, err := substrate.RecordDing(&doc, "A", "stays in monorepo", "escaped to ~/.agents")
	if err != nil {
		t.Fatal(err)
	}
	if err := substrate.ResolveDing(&doc, d.ID, "ResolveAgentsWithMeta checks staged child"); err != nil {
		t.Fatal(err)
	}
	inf, err := substrate.RecordInference(&doc, "A", "kexec_crash_size==0", "512 MiB reclaimed")
	if err != nil {
		t.Fatal(err)
	}
	if err := substrate.VerifyInference(&doc, inf.ID, substrate.SignalStatusVerified, "sysfs kexec_crash_size check"); err != nil {
		t.Fatal(err)
	}
	if _, err := substrate.RecordAHA(&doc, "A", []string{"Turn 1 miss", "Scene C body law"}, "Boot must verify live_world passively"); err != nil {
		t.Fatal(err)
	}
	if _, err := substrate.RecordBeatCheck(&doc, "A", 2, substrate.SignalStatusPass, "Pass-2 double-check clean"); err != nil {
		t.Fatal(err)
	}
	if err := substrate.SaveSignalLedger(sigPath, doc); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := substrate.RunSignal(agents, substrate.SignalOptions{Status: true}, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "open_dings=0 | hypotheses=0 | verified_inf=1 | ahas=1") {
		t.Fatalf("[SEC 1] unexpected signal summary:\n%s", buf.String())
	}

	// Ensure active_signals.json satisfies whole-.agents/ 5-Block audit cleanly.
	rep, err := substrate.AuditSubstrate(agents)
	if err != nil || !rep.IsClean() {
		t.Fatalf("[SEC 1] active_signals.json tripped substrate audit: err=%v fails=%v", err, rep.Failures)
	}
}

// --- Section 2: Never Fail (Reject Un-Evidenced Proof & Single-Link AHA) ---

func TestSignalsUnit_Sec2_RejectsEmptyEvidenceAndShallowAHA(t *testing.T) {
	doc := substrate.NewSignalLedgerDoc()
	inf, err := substrate.RecordInference(&doc, "A", "premise", "guess")
	if err != nil {
		t.Fatal(err)
	}
	if err := substrate.VerifyInference(&doc, inf.ID, substrate.SignalStatusVerified, ""); err == nil {
		t.Fatalf("[SEC 2] VerifyInference unexpectedly allowed empty evidence")
	}
	if err := substrate.VerifyInference(&doc, inf.ID, "MAYBE", "some text"); err == nil {
		t.Fatalf("[SEC 2] VerifyInference allowed invalid verdict MAYBE")
	}
	d, err := substrate.RecordDing(&doc, "A", "exp", "obs")
	if err != nil {
		t.Fatal(err)
	}
	if err := substrate.ResolveDing(&doc, d.ID, ""); err == nil {
		t.Fatalf("[SEC 2] ResolveDing unexpectedly allowed empty resolution")
	}
	if _, err := substrate.RecordAHA(&doc, "A", []string{"single seam"}, "some invariant"); err == nil {
		t.Fatalf("[SEC 2] RecordAHA unexpectedly allowed < 2 links")
	}
	if _, err := substrate.RecordAHA(&doc, "A", []string{"seam 1", "seam 2"}, ""); err == nil {
		t.Fatalf("[SEC 2] RecordAHA unexpectedly allowed empty invariant")
	}
}

// --- Section 3: Invariants & Limits (Public Scan Bounds & Thinking Isolation) ---

func TestSignalsUnit_Sec3_TranscriptScanSkipsThinkingAndBoundsHits(t *testing.T) {
	brain := t.TempDir()
	var lines []string
	// Private thinking line must NEVER match [!DING] or AHA!
	rowPrivate, _ := json.Marshal(map[string]any{
		"step_index": 0,
		"type":       "PLANNER_RESPONSE",
		"thinking":   "private [!DING] AHA DRIFT CLEAR:AWAIT",
		"content":    "ordinary calm reply",
	})
	lines = append(lines, string(rowPrivate))
	for i := 1; i <= 30; i++ {
		r, _ := json.Marshal(map[string]any{
			"step_index": i,
			"type":       "PLANNER_RESPONSE",
			"content":    "[!DING] check step DRIFT marker",
		})
		lines = append(lines, string(r))
	}
	common.WriteFakeTranscript(t, brain, "sess-scan", lines, time.Now())

	var out bytes.Buffer
	if err := substrate.RunSignal(t.TempDir(), substrate.SignalOptions{
		BrainDir:      brain,
		ScanSessionID: "sess-scan",
	}, &out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if strings.Contains(text, "ordinary calm reply") {
		t.Fatalf("[SEC 3] scanner matched private thinking field:\n%s", text)
	}
	if !strings.Contains(text, "HITS: 25") {
		t.Fatalf("[SEC 3] scanner should clamp to MaxTranscriptSignalHits=25, got:\n%s", text)
	}
}

// --- Section 4: Emergence (Open Ding Query, Preflight & Readiness) ---

func TestSignalsUnit_Sec4_HasOpenDingsPreflightAndReadiness(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))
	doc := substrate.NewSignalLedgerDoc()
	_, err := substrate.RecordDing(&doc, "A", "expected", "observed")
	if err != nil {
		t.Fatal(err)
	}
	if err := substrate.SaveSignalLedger(sigPath, doc); err != nil {
		t.Fatal(err)
	}

	openA, err := substrate.HasOpenDingsForScene(sigPath, "A")
	if err != nil || openA != 1 {
		t.Fatalf("[SEC 4] expected 1 open ding for scene A, got %d (err=%v)", openA, err)
	}
	openB, err := substrate.HasOpenDingsForScene(sigPath, "B")
	if err != nil || openB != 0 {
		t.Fatalf("[SEC 4] expected 0 open dings for scene B, got %d (err=%v)", openB, err)
	}

	common.AssertCheckPass(t, substrate.PreflightSignals(), "PreflightSignals")
	if !substrate.IsSignalsReady() {
		t.Fatalf("[SEC 4] IsSignalsReady returned false")
	}
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// =============================================================================

func TestSignalsUnit_Block4_SuiteSummaryAudit(t *testing.T) {
	t.Logf("%s: DING/INFERENCE/AHA invariants, thinking isolation & 5-Block audit verified.", signalsUnitSuiteName)
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// =============================================================================
// End of tests/unit/substrate/signals_test.go

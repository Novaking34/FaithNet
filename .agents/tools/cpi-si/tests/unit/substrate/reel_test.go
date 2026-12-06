// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          tests/unit/substrate/reel_test.go
// @id            test.unit.substrate.reel
// @layer         Layer 4: Tier-2 Unit Verification Suite (Scene-Reel Chassis)
// @archetype     verification_suite | unit_isolation
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-12-03
// @updated       2026-12-03
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Strict 1:1 Tier-2 4-Section Unit Suite for substrate/reel.go
// @maturity      Rev 5 Operational Baseline | Scene A Self-Owned Tooling
// @chassis       zero-external-deps | Graph cycles, frontier, ownership & seal
// @scale         O(V+E) DFS cycle & transition invariant suite
// @seams         in: substrate, tests/common | target: substrate/reel.go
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
	"path/filepath"
	"strings"
	"testing"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages ---
import (
	"github.com/CreativeWorkzStudio/cpi-si-cli/substrate"
	"github.com/CreativeWorkzStudio/cpi-si-cli/tests/common"
)

const reelUnitSuiteName = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.reel"

func buildCompileReelDoc() substrate.ReelDoc {
	return substrate.NewReelDoc("test-tape", substrate.ReelModeCompile, "C", []substrate.ReelScene{
		{ID: "A", Title: "Cold Boot Seam", Owner: substrate.OwnerCPISI, State: substrate.ReelStateSunk, Scope: []string{"boot", "paths"}},
		{ID: "B", Title: "Duo Governance", Owner: substrate.OwnerDuo, State: substrate.ReelStateLevel, Scope: []string{"covenant"}, VerticalLenses: []string{"ChoicePlane"}},
		{ID: "C", Title: "Body Tune-Up", Owner: substrate.OwnerOperator, State: substrate.ReelStatePopped, Scope: []string{"boot", "host"}},
	}, []substrate.ReelBaton{
		{ID: "main", Actor: substrate.OwnerCPISI, SceneID: "C", Direction: substrate.BatonHold, Scope: []string{"boot"}},
	})
}

// =============================================================================
// BLOCK 3: BODY BLOCK / FOUR-SECTION ONTOLOGICAL TEST SUITE
// =============================================================================

// --- Section 1: Always Pass (Compile Backpatch, Conclusion Auto-Pop, Rungs, Hindsight Lock & .tape Export) ---

func TestReelUnit_Sec1_CompileBackpatchAutoPopAndCLIAudit(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	reelPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultReelRelPath))
	doc := buildCompileReelDoc()

	// Concluding C pulls sunk A (-1 -> 0) automatically due to shared "boot" scope.
	popped, err := substrate.SealScene(&doc, "C", substrate.OwnerOperator, []string{"boot"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(popped) != 1 || popped[0] != "A" || doc.Block3.Scenes[0].State != substrate.ReelStateLevel {
		t.Fatalf("[SEC 1] expected auto-pop of A (-1 -> 0), got popped=%v state=%q", popped, doc.Block3.Scenes[0].State)
	}
	if err := substrate.PullBaton(&doc, "main", "A"); err != nil {
		t.Fatalf("[SEC 1] compile backpatch pull C->A failed: %v", err)
	}
	if err := substrate.PopScene(&doc, "A", substrate.OwnerCPISI); err != nil {
		t.Fatalf("[SEC 1] cpi-si should own & pop A cleanly: %v", err)
	}
	if err := substrate.SetSceneRungsInDoc(&doc, "B", substrate.OwnerDuo, []string{"B2:DualKnowledge", "B1:ChoicePlane", "B3:SceneReel", "B4:CrossTrackLaws"}); err != nil {
		t.Fatalf("[SEC 1] SetSceneRungsInDoc failed on duo scene B: %v", err)
	}
	if err := substrate.SaveReel(reelPath, doc); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := substrate.RunReel(agents, substrate.ReelOptions{Check: true}, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "CPI_SI_REEL_CHECK_OK") {
		t.Fatalf("[SEC 1] missing CPI_SI_REEL_CHECK_OK:\n%s", buf.String())
	}

	// active_reel.json must satisfy Rev-5 5-Block JSON substrate audit.
	rep, err := substrate.AuditSubstrate(agents)
	if err != nil || !rep.IsClean() {
		t.Fatalf("[SEC 1] active_reel.json tripped substrate audit: err=%v fails=%v", err, rep.Failures)
	}
}

func TestReelUnit_Sec1_HindsightLockAndExportTapeRoundTrip(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	reelPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultReelRelPath))
	sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))

	doc := buildCompileReelDoc()
	for i := range doc.Block3.Scenes {
		doc.Block3.Scenes[i].State = substrate.ReelStateSealed
		doc.Block3.Scenes[i].Pass2Checked = true
	}
	if err := substrate.SaveReel(reelPath, doc); err != nil {
		t.Fatal(err)
	}
	if _, err := substrate.SetSceneRungs(agents, "B", substrate.OwnerDuo, []string{"B2_Inference", "B1_ChoicePlane", "B3_ReelTime", "B4_CrossTrack"}); err != nil {
		t.Fatalf("[SEC 1] SetSceneRungs failed: %v", err)
	}

	sigDoc := substrate.NewSignalLedgerDoc()
	_, err := substrate.RecordAHA(&sigDoc, "B", []string{"Scene C & A", "Law of Hindsight"}, "Hindsight locks A-->B-->C executable")
	if err != nil {
		t.Fatal(err)
	}
	if err := substrate.SaveSignalLedger(sigPath, sigDoc); err != nil {
		t.Fatal(err)
	}

	locked, err := substrate.LockReelExecutable(agents, substrate.OwnerDuo)
	if err != nil {
		t.Fatalf("[SEC 1] LockReelExecutable failed: %v", err)
	}
	if locked.Block2.Mode != substrate.ReelModeExecutable {
		t.Fatalf("[SEC 1] expected mode=executable, got %q", locked.Block2.Mode)
	}
	if locked.Block3.Batons[0].SceneID != "C" || locked.Block3.Batons[0].Direction != substrate.BatonHold {
		t.Fatalf("[SEC 1] expected baton rested at frontier C with hold, got %+v", locked.Block3.Batons[0])
	}

	outTape := filepath.Join(t.TempDir(), "compiled.tape")
	rendered, err := substrate.ExportReelTape(agents, outTape)
	if err != nil {
		t.Fatalf("[SEC 1] ExportReelTape failed: %v", err)
	}
	for _, want := range []string{"ORIGIN =<God>=", "METADATA [ TestTape ]", "HEAD [ Reel Staging ]", "BODY [ Compiled Track Throughline ]", "Micro_Ladder", "--^", "--v", "AUDIT [ Hindsight", "REEL [ Session Track Execution ]", "SEAL < +1 : PROCEED >"} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("[SEC 1] exported .tape missing %q:\n%s", want, rendered)
		}
	}
	for i := 0; i < len(rendered); i++ {
		if rendered[i] > 0x7e {
			t.Fatalf("[SEC 1] exported .tape contains non-ASCII byte at %d: %x", i, rendered[i])
		}
	}
}

// --- Section 2: Never Fail (Cycles, Ownership Boundary & Open-Ding Guard) ---

func TestReelUnit_Sec2_RejectsCyclesOwnershipBreachAndOpenDings(t *testing.T) {
	doc := buildCompileReelDoc()

	// Ownership boundary: cpi-si cannot mutate duo-owned B or operator-owned C.
	if err := substrate.PopScene(&doc, "B", substrate.OwnerCPISI); err == nil || !strings.Contains(err.Error(), substrate.ErrOwnershipBoundary) {
		t.Fatalf("[SEC 2] cpi-si unexpectedly mutated duo scene B: err=%v", err)
	}
	if _, err := substrate.SealScene(&doc, "C", substrate.OwnerCPISI, nil, ""); err == nil || !strings.Contains(err.Error(), substrate.ErrOwnershipBoundary) {
		t.Fatalf("[SEC 2] cpi-si unexpectedly sealed operator scene C: err=%v", err)
	}

	// Dependency cycle A <-> C rejected loudly.
	cyc := buildCompileReelDoc()
	cyc.Block3.Scenes[0].DependsOn = []string{"C"}
	cyc.Block3.Scenes[2].DependsOn = []string{"A"}
	if errs := substrate.ValidateReel(cyc); len(errs) == 0 || !strings.Contains(strings.Join(errs, ";"), substrate.ErrCycleLock) {
		t.Fatalf("[SEC 2] cycle detector missed A<->C lock: %v", errs)
	}

	// Open [!DING] on Scene A blocks SealScene -> NULL until resolved.
	agents := common.BuildMinimalCleanSubstrate(t)
	sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))
	sigDoc := substrate.NewSignalLedgerDoc()
	_, err := substrate.RecordDing(&sigDoc, "A", "honest live_world", "static JSON echo")
	if err != nil {
		t.Fatal(err)
	}
	if err := substrate.SaveSignalLedger(sigPath, sigDoc); err != nil {
		t.Fatal(err)
	}
	if _, err := substrate.SealScene(&doc, "A", substrate.OwnerCPISI, nil, sigPath); err == nil || !strings.Contains(err.Error(), substrate.ErrOpenDings) {
		t.Fatalf("[SEC 2] expected SealScene blocked by open DING on A, got err=%v", err)
	}
}

func TestReelUnit_Sec2_HindsightLockRejectsUnsealedUncheckedAndHypotheses(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	reelPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultReelRelPath))
	sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))

	// 1. Unsealed scene B blocks lock-exec with ERR_HINDSIGHT_INCOMPLETE.
	doc := buildCompileReelDoc()
	if err := substrate.SaveReel(reelPath, doc); err != nil {
		t.Fatal(err)
	}
	if _, err := substrate.LockReelExecutable(agents, substrate.OwnerDuo); err == nil || !strings.Contains(err.Error(), substrate.ErrHindsightIncomplete) {
		t.Fatalf("[SEC 2] expected ErrHindsightIncomplete on unsealed scene, got %v", err)
	}

	// 2. Missing Pass2Checked blocks lock-exec with ERR_HINDSIGHT_INCOMPLETE.
	for i := range doc.Block3.Scenes {
		doc.Block3.Scenes[i].State = substrate.ReelStateSealed
		doc.Block3.Scenes[i].Pass2Checked = true
	}
	doc.Block3.Scenes[1].Pass2Checked = false
	if err := substrate.SaveReel(reelPath, doc); err != nil {
		t.Fatal(err)
	}
	if _, err := substrate.LockReelExecutable(agents, substrate.OwnerDuo); err == nil || !strings.Contains(err.Error(), substrate.ErrHindsightIncomplete) {
		t.Fatalf("[SEC 2] expected ErrHindsightIncomplete on missing Pass2Checked, got %v", err)
	}

	// 3. Ownership guard: cpi-si cannot solo-lock reel holding duo/operator scenes.
	doc.Block3.Scenes[1].Pass2Checked = true
	if err := substrate.SaveReel(reelPath, doc); err != nil {
		t.Fatal(err)
	}
	if _, err := substrate.LockReelExecutable(agents, substrate.OwnerCPISI); err == nil || !strings.Contains(err.Error(), substrate.ErrOwnershipBoundary) {
		t.Fatalf("[SEC 2] expected ErrOwnershipBoundary for cpi-si lock, got %v", err)
	}

	// 4. Open DING and unverified HYPOTHESIS inference both block lock-exec.
	sigDoc := substrate.NewSignalLedgerDoc()
	_, _ = substrate.RecordDing(&sigDoc, "B", "expect", "obs")
	if err := substrate.SaveSignalLedger(sigPath, sigDoc); err != nil {
		t.Fatal(err)
	}
	if _, err := substrate.LockReelExecutable(agents, substrate.OwnerDuo); err == nil || !strings.Contains(err.Error(), substrate.ErrHindsightIncomplete) {
		t.Fatalf("[SEC 2] expected ErrHindsightIncomplete on open DING, got %v", err)
	}

	sigDoc2 := substrate.NewSignalLedgerDoc()
	_, _ = substrate.RecordInference(&sigDoc2, "B", "premise", "guess")
	if err := substrate.SaveSignalLedger(sigPath, sigDoc2); err != nil {
		t.Fatal(err)
	}
	if _, err := substrate.LockReelExecutable(agents, substrate.OwnerDuo); err == nil || !strings.Contains(err.Error(), substrate.ErrHindsightIncomplete) {
		t.Fatalf("[SEC 2] expected ErrHindsightIncomplete on HYPOTHESIS, got %v", err)
	}
}

// --- Section 3: Invariants & Limits (Frontier Cap & Executable Lock) ---

func TestReelUnit_Sec3_EnforcesFrontierAndExecutableImmutability(t *testing.T) {
	doc := buildCompileReelDoc()
	doc.Block2.CurrentScene = "B"
	doc.Block3.Batons[0].SceneID = "A"

	// Pushing forward past Current_Scene (B -> C) must fail with ErrPastFrontier.
	if err := substrate.PushBaton(&doc, "main", "C"); err == nil || !strings.Contains(err.Error(), substrate.ErrPastFrontier) {
		t.Fatalf("[SEC 3] allowed baton past Current_Scene: err=%v", err)
	}
	// Pushing up to Current_Scene (A -> B) is strictly valid.
	if err := substrate.PushBaton(&doc, "main", "B"); err != nil {
		t.Fatalf("[SEC 3] push to Current_Scene B failed: %v", err)
	}

	// Executable mode locks upstream mutations & backward baton pulls.
	doc.Block2.Mode = substrate.ReelModeExecutable
	if err := substrate.PullBaton(&doc, "main", "A"); err == nil || !strings.Contains(err.Error(), substrate.ErrExecutableImmutable) {
		t.Fatalf("[SEC 3] allowed backward pull in executable mode: err=%v", err)
	}
	if err := substrate.PopScene(&doc, "A", substrate.OwnerCPISI); err == nil || !strings.Contains(err.Error(), substrate.ErrExecutableImmutable) {
		t.Fatalf("[SEC 3] allowed upstream mutation in executable mode: err=%v", err)
	}
	if err := substrate.SetSceneRungsInDoc(&doc, "B", substrate.OwnerDuo, []string{"r1"}); err == nil || !strings.Contains(err.Error(), substrate.ErrExecutableImmutable) {
		t.Fatalf("[SEC 3] allowed rung mutation in executable mode: err=%v", err)
	}
	if err := substrate.LockReelExecutableInDoc(&doc, substrate.OwnerDuo, ""); err == nil || !strings.Contains(err.Error(), substrate.ErrExecutableImmutable) {
		t.Fatalf("[SEC 3] allowed duplicate lock-exec in executable mode: err=%v", err)
	}
}

// --- Section 4: Emergence (Compact Line Formatting, Preflight & Readiness) ---

func TestReelUnit_Sec4_CompactLinePreflightAndReadiness(t *testing.T) {
	doc := buildCompileReelDoc()
	line := substrate.FormatReelLine(doc)
	if len(line) >= 160 || !strings.Contains(line, "mode=compile") || !strings.Contains(line, "frontier=C") || !strings.Contains(line, "held=B(duo)") {
		t.Fatalf("[SEC 4] unexpected compact reel line (%dB): %q", len(line), line)
	}

	common.AssertCheckPass(t, substrate.PreflightReel(), "PreflightReel")
	if !substrate.IsReelReady() {
		t.Fatalf("[SEC 4] IsReelReady returned false")
	}
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// =============================================================================

func TestReelUnit_Block4_SuiteSummaryAudit(t *testing.T) {
	t.Logf("%s: 4-directional priority, cycles, <=Current_Scene, ownership & compile mode verified.", reelUnitSuiteName)
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// =============================================================================
// End of tests/unit/substrate/reel_test.go

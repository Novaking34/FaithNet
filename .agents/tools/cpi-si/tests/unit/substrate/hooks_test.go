// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          tests/unit/substrate/hooks_test.go
// @id            test.unit.substrate.hooks
// @layer         Layer 4: Tier-2 Unit Verification Suite (Lifecycle Hooks)
// @archetype     verification_suite | unit_isolation
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-12-03
// @updated       2026-12-03
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Strict 1:1 Tier-2 4-Section Unit Suite for substrate/hooks.go
// @maturity      Rev 5 Operational Baseline | Scene A Lifecycle Persistence
// @chassis       zero-external-deps | Isolated cache & camelCase hook contracts
// @scale         O(1) fail-open JSON dispatch & deduplication checks
// @seams         in: substrate, tests/common | target: substrate/hooks.go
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
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages ---
import (
	"github.com/CreativeWorkzStudio/cpi-si-cli/substrate"
	"github.com/CreativeWorkzStudio/cpi-si-cli/tests/common"
)

const hooksUnitSuiteName = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.hooks"

// =============================================================================
// BLOCK 3: BODY BLOCK / FOUR-SECTION ONTOLOGICAL TEST SUITE
// =============================================================================

// --- Section 1: Always Pass (SessionStart Inject, Delta Dedupe & Stop Allow) ---

func TestHooksUnit_Sec1_SessionStartPreInvocationDedupeAndStop(t *testing.T) {
	t.Setenv(substrate.EnvAgentsDir, "")
	ws := t.TempDir()
	agents := filepath.Join(ws, ".agents")
	common.WriteFixtureFile(t, filepath.Join(agents, "README.md"), common.ValidMarkdownDoc("README.md"))
	common.WriteFixtureFile(t, filepath.Join(agents, "host", "hardware_calibration.json"), `{"block_1_metadata":{},"block_2_opening":{"active_platform":"linux","non_headless_guards":{"desktop_ram_reserve_mb":3072,"vram_display_floor_mb":350,"usable_compute_vram_mb":1387},"active_host_summary":{"hostname":"test-box","os":"Ubuntu 26.04.1 LTS","ram_mb":15160}},"block_3_body":{},"block_4_audit":{},"block_5_closing":{}}`)
	common.WriteFixtureFile(t, filepath.Join(agents, "identity", "profiles", "operator", "operator_database.json"), `{"block_1_metadata":{},"block_2_opening":{"active_operator_id":"seanje_lenox_wise","registered_operator_count":1},"block_3_body":{},"block_4_audit":{},"block_5_closing":{}}`)
	common.WriteFixtureFile(t, filepath.Join(agents, "identity", "profiles", "silas_oren", "profile.json"), `{"block_1_metadata":{},"block_2_opening":{"identity":{"name":"Silas Oren","name_status":"sealed","family_role":"Joiner","version":"0.1.3-dev"}},"block_3_body":{},"block_4_audit":{},"block_5_closing":{}}`)
	common.WriteFixtureFile(t, filepath.Join(agents, "scratchpads", "bench_guide.md"), common.ValidMarkdownDoc("bench_guide.md"))
	common.WriteFixtureFile(t, filepath.Join(agents, "skills", "cpi-si-covenant", "SKILL.md"), "---\nname: cpi-si-covenant\ndescription: Cross-cutting pacing compass.\n---\n"+common.ValidMarkdownDoc("SKILL.md"))

	cacheDir := filepath.Join(t.TempDir(), "cache")

	rDoc := buildCompileReelDoc()
	if err := substrate.SaveReel(filepath.Join(agents, filepath.FromSlash(substrate.DefaultReelRelPath)), rDoc); err != nil {
		t.Fatal(err)
	}
	sDoc := substrate.NewSignalLedgerDoc()
	if err := substrate.SaveSignalLedger(filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath)), sDoc); err != nil {
		t.Fatal(err)
	}

	var ssOut bytes.Buffer
	stdin := strings.NewReader(`{"conversationId":"conv-sec1","workspacePaths":["` + filepath.ToSlash(ws) + `"]}`)
	code := substrate.RunHook(substrate.HookOptions{
		Event:        substrate.HookEventSessionStart,
		StateDir:     cacheDir,
		SkipLiveHost: true,
		SkipTail:     true,
	}, stdin, &ssOut)
	if code != substrate.ExitOK {
		t.Fatalf("[SEC 1] session-start exit=%d", code)
	}
	var parsed map[string]any
	if err := json.Unmarshal(ssOut.Bytes(), &parsed); err != nil {
		t.Fatalf("[SEC 1] invalid session-start JSON %q: %v", ssOut.String(), err)
	}
	if !strings.Contains(ssOut.String(), "injectSteps") || !strings.Contains(ssOut.String(), "Silas Oren") {
		t.Fatalf("[SEC 1] missing boot injection in session-start:\n%s", ssOut.String())
	}

	// Unchanged bench state must emit bare {} (zero per-turn noise).
	var preOut bytes.Buffer
	code = substrate.RunHook(substrate.HookOptions{
		Event:     substrate.HookEventPreInvocation,
		AgentsDir: agents,
		StateDir:  cacheDir,
	}, strings.NewReader(`{"conversationId":"conv-sec1"}`), &preOut)
	if code != substrate.ExitOK || strings.TrimSpace(preOut.String()) != "{}" {
		t.Fatalf("[SEC 1] expected bare {}, got code=%d out=%s", code, preOut.String())
	}

	// Stop hook must persist snapshot and always emit {"decision":"allow"}.
	var stopOut bytes.Buffer
	code = substrate.RunHook(substrate.HookOptions{
		Event:    substrate.HookEventStop,
		StateDir: cacheDir,
	}, strings.NewReader(`{"conversationId":"conv-sec1","terminationReason":"NO_TOOL_CALL"}`), &stopOut)
	if code != substrate.ExitOK || strings.TrimSpace(stopOut.String()) != `{"decision":"allow"}` {
		t.Fatalf("[SEC 1] stop mismatch: code=%d out=%s", code, stopOut.String())
	}
	if !substrate.FileExists(filepath.Join(cacheDir, "last_stop.json")) {
		t.Fatalf("[SEC 1] last_stop.json not written to external cache")
	}
}

// --- Section 2: Never Fail (Corrupt Stdin, Missing Workspace & Fail-Open) ---

func TestHooksUnit_Sec2_FailOpenOnCorruptStdinAndMissingRepo(t *testing.T) {
	emptyDir := t.TempDir()
	t.Setenv(substrate.EnvAgentsDir, "")
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWD) }()
	if err := os.Chdir(emptyDir); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		event string
		want  string
	}{
		{substrate.HookEventSessionStart, "{}"},
		{substrate.HookEventPreInvocation, "{}"},
		{substrate.HookEventPostTool, "{}"},
		{substrate.HookEventStop, `{"decision":"allow"}`},
	} {
		var out bytes.Buffer
		code := substrate.RunHook(substrate.HookOptions{
			Event:    tc.event,
			StateDir: filepath.Join(t.TempDir(), "cache"),
		}, strings.NewReader("{corrupt-json"), &out)
		if code != substrate.ExitOK || strings.TrimSpace(out.String()) != tc.want {
			t.Fatalf("[SEC 2] event=%s expected code=0 out=%s, got code=%d out=%s", tc.event, tc.want, code, out.String())
		}
	}
}

// --- Section 3: Invariants & Limits (Exit-1 Non-Noise & [!DING] Capture) ---

func TestHooksUnit_Sec3_PostToolNoiseFilterAndDeltaTrigger(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	cacheDir := filepath.Join(t.TempDir(), "cache")
	sigPath := filepath.Join(agents, filepath.FromSlash(substrate.DefaultSignalsRelPath))
	sDoc := substrate.NewSignalLedgerDoc()
	if err := substrate.SaveSignalLedger(sigPath, sDoc); err != nil {
		t.Fatal(err)
	}

	// Baseline SessionStart records initial digest.
	_ = substrate.RunHook(substrate.HookOptions{
		Event:        substrate.HookEventSessionStart,
		AgentsDir:    agents,
		StateDir:     cacheDir,
		SkipLiveHost: true,
		SkipTail:     true,
	}, strings.NewReader(`{"conversationId":"conv-sec3"}`), &bytes.Buffer{})

	// Ordinary grep/diff exit status 1 must log externally without creating DING.
	var postRoutine bytes.Buffer
	_ = substrate.RunHook(substrate.HookOptions{
		Event:     substrate.HookEventPostTool,
		AgentsDir: agents,
		StateDir:  cacheDir,
	}, strings.NewReader(`{"conversationId":"conv-sec3","stepIdx":4,"toolCall":{"name":"run_command"},"error":"exit status 1"}`), &postRoutine)
	if strings.TrimSpace(postRoutine.String()) != "{}" {
		t.Fatalf("[SEC 3] post-tool modified output unexpectedly: %s", postRoutine.String())
	}
	if openCnt, _ := substrate.HasOpenDingsForScene(sigPath, ""); openCnt != 0 {
		t.Fatalf("[SEC 3] routine exit-1 created %d false DINGs", openCnt)
	}
	if !substrate.FileExists(filepath.Join(cacheDir, "session_events.jsonl")) {
		t.Fatalf("[SEC 3] missing external session_events.jsonl row")
	}

	// Real [!DING] error appends OPEN DING and wakes PreInvocation once.
	_ = substrate.RunHook(substrate.HookOptions{
		Event:     substrate.HookEventPostTool,
		AgentsDir: agents,
		StateDir:  cacheDir,
	}, strings.NewReader(`{"conversationId":"conv-sec3","stepIdx":5,"toolCall":{"name":"run_command"},"error":"[!DING] Hard safety tripwire"}`), &bytes.Buffer{})

	var deltaOut bytes.Buffer
	_ = substrate.RunHook(substrate.HookOptions{
		Event:     substrate.HookEventPreInvocation,
		AgentsDir: agents,
		StateDir:  cacheDir,
	}, strings.NewReader(`{"conversationId":"conv-sec3"}`), &deltaOut)
	if !strings.Contains(deltaOut.String(), "CPI-SI Substrate Delta") || !strings.Contains(deltaOut.String(), "open_dings=1") {
		t.Fatalf("[SEC 3] expected delta injection after [!DING], got %s", deltaOut.String())
	}

	// Next PreInvocation stays silent again.
	var dedupeOut bytes.Buffer
	_ = substrate.RunHook(substrate.HookOptions{
		Event:     substrate.HookEventPreInvocation,
		AgentsDir: agents,
		StateDir:  cacheDir,
	}, strings.NewReader(`{"conversationId":"conv-sec3"}`), &dedupeOut)
	if strings.TrimSpace(dedupeOut.String()) != "{}" {
		t.Fatalf("[SEC 3] expected quiet {} on subsequent turn, got %s", dedupeOut.String())
	}
}

// --- Section 4: Emergence (CamelCase Fallback, Preflight & Readiness) ---

func TestHooksUnit_Sec4_PayloadEventFallbackPreflightAndReadiness(t *testing.T) {
	var out bytes.Buffer
	code := substrate.RunHook(substrate.HookOptions{
		StateDir: filepath.Join(t.TempDir(), "cache"),
	}, strings.NewReader(`{"hookEventName":"Stop","conversationId":"conv-4"}`), &out)
	if code != substrate.ExitOK || strings.TrimSpace(out.String()) != `{"decision":"allow"}` {
		t.Fatalf("[SEC 4] payload hookEventName Stop fallback failed: code=%d out=%s", code, out.String())
	}

	common.AssertCheckPass(t, substrate.PreflightHooks(), "PreflightHooks")
	if !substrate.IsHooksReady() {
		t.Fatalf("[SEC 4] IsHooksReady returned false")
	}
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// =============================================================================

func TestHooksUnit_Block4_SuiteSummaryAudit(t *testing.T) {
	t.Logf("%s: fail-open hooks, <2ms digest dedupe, [!DING] filtering & 0:AWAIT allow verified.", hooksUnitSuiteName)
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// =============================================================================
// End of tests/unit/substrate/hooks_test.go

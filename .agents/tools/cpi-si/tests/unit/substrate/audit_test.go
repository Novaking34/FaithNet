// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          tests/unit/substrate/audit_test.go
// @id            test.unit.substrate.audit
// @layer         Layer 4: Tier-2 Unit Verification Suite (Substrate Auditor)
// @archetype     verification_suite | unit_isolation
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-11-20
// @updated       2026-12-12
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Strict 1:1 Tier-2 4-Section Unit Suite for substrate/audit.go
// @maturity      Rev 5 Operational Baseline | Wave A Tools Alignment
// @chassis       zero-external-deps | Symmetric clean-vs-poisoned tree suite
// @scale         O(N_files) isolated substrate checks
// @seams         in: substrate, tests/common | target: substrate/audit.go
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
	"fmt"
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

const auditUnitSuiteName = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.audit"

// =============================================================================
// BLOCK 3: BODY BLOCK / FOUR-SECTION ONTOLOGICAL TEST SUITE
// =============================================================================

// --- Section 1: Always Pass (Nominal Clean Substrate & Summary Output) ---

func TestAuditUnit_Sec1_CleanSubstratePassesWithExactCounts(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	var out bytes.Buffer
	rep, err := substrate.RunAudit(agents, &out)
	if err != nil || !rep.IsClean() {
		t.Fatalf("[SEC 1] expected clean audit, got err=%v failures=%v", err, rep.Failures)
	}
	if !strings.Contains(out.String(), "CPI_SI_SUBSTRATE_AUDIT_OK:") || rep.SkillCount != 1 || rep.PlansParity != 1 {
		t.Fatalf("[SEC 1] unexpected audit summary:\n%s\nrep=%+v", out.String(), rep)
	}
}

// --- Section 2: Never Fail (Python Clutter, Links & Parity Drift) ---

func TestAuditUnit_Sec2_DetectsPythonArtifactEscapingLinksAndRegistryDrift(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	common.WriteFixtureFile(t, filepath.Join(agents, "skills", "cpi-si-covenant", "scripts", "__pycache__", "x.pyc"), "bin")
	common.WriteFixtureFile(t, filepath.Join(agents, "scratchpads", "scratchpads_registry.json"), `{"block_1":1,"block_2":2,"block_3":3,"block_4":4,"block_5":5}`)
	common.WriteFixtureFile(t, filepath.Join(agents, "plans", "unindexed.md"), common.ValidMarkdownDoc("unindexed.md"))
	common.WriteFixtureFile(t, filepath.Join(agents, "host", "bad_link.md"), common.ValidMarkdownDoc("bad_link.md")+"\n[out](../../secret.txt)\n")

	var out bytes.Buffer
	rep, err := substrate.RunAudit(agents, &out)
	if err == nil || rep.IsClean() {
		t.Fatalf("[SEC 2] expected RunAudit failure on poisoned tree, got clean")
	}
	joined := strings.Join(rep.Failures, "\n")
	for _, want := range []string{"__pycache__", "x.pyc", "scratchpads_registry.json", "unindexed.md", "broken link"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("[SEC 2] missing expected violation %q in:\n%s", want, joined)
		}
	}
}

// --- Section 3: Invariants & Limits (Width, ASCII Fences & Header Dates) ---

func TestAuditUnit_Sec3_WidthCapASCIIFencesAndHeaderDateGuards(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	badDoc := strings.Replace(common.ValidMarkdownDoc("bad.md"), "@created 2026-11-20", "@date 2026-11-20\n@created 2026-11-20", 1)
	badDoc += "\n<!-- " + strings.Repeat("W", 90) + " -->\n```text\n│ box\n```\n"
	common.WriteFixtureFile(t, filepath.Join(agents, "host", "wall_and_ascii.md"), badDoc)

	rep, err := substrate.AuditSubstrate(agents)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(rep.Failures, "\n")
	for _, want := range []string{"bare @date header line", "HTML comment > 80 cols", "non-ASCII rune"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("[SEC 3] missing invariant trap %q in:\n%s", want, joined)
		}
	}
}

func TestAuditUnit_Sec3_HardwareCalibrationLaws(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	validCal := `{
  "block_1_metadata": {},
  "block_2_opening": {
    "continue_minimum_ctx": 4096,
    "non_headless_guards": {"desktop_ram_reserve_mb": 3072, "vram_display_floor_mb": 350, "usable_compute_vram_mb": 1387}
  },
  "block_3_body": {
    "platforms": {
      "linux": {
        "is_current_platform": true,
        "hardware": {"gpus": {"compute_dgpu": {"addressable_vram_mb": 1737, "display_floor_mb": 350, "usable_compute_vram_mb": 1387}}},
        "live_custom_ollama_q8_0_verified_2026_12_03": {
          "vram_floor_mb": 350,
          "models": {"omnicode-polymath:latest": {"num_ctx": 16384, "vram_free_mb": 367, "vram_floor_pass": true}}
        }
      },
      "windows": {"is_current_platform": false}
    }
  },
  "block_4_audit": {}, "block_5_closing": {}
}`
	common.WriteFixtureFile(t, filepath.Join(agents, "host", "hardware_calibration.json"), validCal)
	rep, err := substrate.AuditSubstrate(agents)
	if err != nil || !rep.IsClean() {
		t.Fatalf("[SEC 3] valid hardware calibration rejected: err=%v fails=%v", err, rep.Failures)
	}

	// Poison VRAM floor (31 < 350) + double active platforms.
	poisonCal := strings.Replace(validCal, `"vram_free_mb": 367`, `"vram_free_mb": 31`, 1)
	poisonCal = strings.Replace(poisonCal, `"is_current_platform": false`, `"is_current_platform": true`, 1)
	common.WriteFixtureFile(t, filepath.Join(agents, "host", "hardware_calibration.json"), poisonCal)
	repBad, err := substrate.AuditSubstrate(agents)
	if err != nil || repBad.IsClean() {
		t.Fatalf("[SEC 3] poisoned hardware calibration unexpectedly passed")
	}
	joined := strings.Join(repBad.Failures, "\n")
	if !strings.Contains(joined, "vram_free_mb 31 < 350") || !strings.Contains(joined, "is_current_platform=true, got 2") {
		t.Fatalf("[SEC 3] missing expected calibration violations:\n%s", joined)
	}
}

// --- Section 4: Emergence (Tools Inclusion, Active Exempt & Readiness) ---

func TestAuditUnit_Sec4_ToolsAuditedActiveExemptPreflightAndReadiness(t *testing.T) {
	if !substrate.IsAuditedMarkdown("tools/cpi-si/README.md") || !substrate.IsAuditedMarkdown("algorithms/README.md") || substrate.IsAuditedMarkdown("scratchpads/active/idea.md") {
		t.Fatalf("[SEC 4] IsAuditedMarkdown routing rule failed")
	}
	agents := common.BuildMinimalCleanSubstrate(t)
	common.WriteFixtureFile(t, filepath.Join(agents, "tools", "cpi-si", "README.md"), common.ValidMarkdownDoc("README.md"))
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "registry.toml"), "[schema]\ngame_count = 1\n[[games]]\nid = \"g1\"\nslug = \"g1\"\nname = \"G1\"\ngame_type = \"single_law_board\"\nstatus = \"ACTIVE_PLAYABLE\"\nbackend_adoc = \"g1.adoc\"\nfrontend_md = \"g1.md\"\n[audit]\nexpected_game_count = 1\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "g1.adoc"), "////\nBLOCK 1..5\n////\n// BLOCK 1\n// @created 2026-12-01\n// @updated 2026-12-01\n// BLOCK 2\n// BLOCK 3\n// BLOCK 4\n// BLOCK 5\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "g1.md"), common.ValidMarkdownDoc("g1.md"))
	common.WriteFixtureFile(t, filepath.Join(agents, "tools", "cpi-si", "runners", "hook.sh"), "#!/usr/bin/env bash\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "hooks.json"), `{"cpi-si":{"enabled":true,"SessionStart":[{"type":"command","command":"./tools/cpi-si/runners/hook.sh --event session-start"}]}}`)
	rep, err := substrate.AuditSubstrate(agents)
	if err != nil || !rep.IsClean() || rep.GamesParity != 1 {
		t.Fatalf("[SEC 4] tools+games+hooks audit failed unexpectedly: err=%v rep=%+v", err, rep)
	}

	// Poisoned hooks.json pointing to missing relative handler must fail loudly.
	common.WriteFixtureFile(t, filepath.Join(agents, "hooks.json"), `{"cpi-si":{"SessionStart":[{"type":"command","command":"./tools/missing.sh"}]}}`)
	repBadHook, err := substrate.AuditSubstrate(agents)
	if err != nil || repBadHook.IsClean() || !strings.Contains(strings.Join(repBadHook.Failures, "\n"), "missing handler script") {
		t.Fatalf("[SEC 4] poisoned hooks.json should fail audit, got err=%v fails=%v", err, repBadHook)
	}

	common.AssertCheckPass(t, substrate.PreflightAudit(), "PreflightAudit")
	if !substrate.IsAuditReady() {
		t.Fatalf("[SEC 4] IsAuditReady returned false")
	}
}

func TestAuditUnit_Sec4_LanguageSubstrateParityAndPythonFenceGuard(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	regs := make([]map[string]any, 0, 27)
	for i := 0; i < 27; i++ {
		regs = append(regs, map[string]any{
			"index":   i - 13,
			"tribble": "000",
			"pronoun": fmt.Sprintf("p%02d", i),
			"alias":   fmt.Sprintf("a%02d", i),
		})
	}
	validReg, _ := json.Marshal(map[string]any{
		"block_1_metadata": map[string]any{},
		"block_2_opening":  map[string]any{},
		"block_3_body": map[string]any{
			"tier_1_working": map[string]any{
				"keyword_groups":                map[string]any{"audit_breakers": []string{"CLEAR", "CATCH", "THROW", "TRIPWIRE"}},
				"register_pronouns_and_aliases": regs,
			},
			"tier_2_quarantine": map[string]any{"spatial_shapes_and_styles_doc": ""},
			"retired_artifacts": []map[string]any{{"symbol": "ext1..ext5"}},
		},
		"block_4_audit":   map[string]any{},
		"block_5_closing": map[string]any{},
	})
	common.WriteFixtureFile(t, filepath.Join(agents, "language", "language_registry.json"), string(validReg))
	common.WriteFixtureFile(t, filepath.Join(agents, "language", "evolution", "clean.md"), common.ValidMarkdownDoc("clean.md"))

	rep, err := substrate.AuditSubstrate(agents)
	if err != nil || !rep.IsClean() || rep.LangParity != 27 {
		t.Fatalf("[SEC 4] expected clean language parity=27, got err=%v rep=%+v", err, rep)
	}

	// Poisoned python3 -c fence + duplicate token must fail loudly.
	common.WriteFixtureFile(t, filepath.Join(agents, "language", "evolution", "bad.md"), common.ValidMarkdownDoc("bad.md")+"\n```bash\npython3 -c 'print(1)'\n```\n")
	badReg := strings.Replace(string(validReg), `"CLEAR",`, ``, 1)
	badReg = strings.Replace(badReg, `"a00"`, `"p00"`, 1)
	common.WriteFixtureFile(t, filepath.Join(agents, "language", "language_registry.json"), badReg)
	repBad, err := substrate.AuditSubstrate(agents)
	if err != nil || repBad.IsClean() {
		t.Fatalf("[SEC 4] poisoned language substrate unexpectedly passed")
	}
	joined := strings.Join(repBad.Failures, "\n")
	for _, want := range []string{`missing "CLEAR"`, "collides with its own alias", "forbidden python -c snippet"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("[SEC 4] missing expected language violation %q in:\n%s", want, joined)
		}
	}
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// =============================================================================

func TestAuditUnit_Block4_SuiteSummaryAudit(t *testing.T) {
	t.Logf("%s: 5-Block Markdown/JSON/AsciiDoc gates, parity & width traps verified.", auditUnitSuiteName)
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// =============================================================================
// End of tests/unit/substrate/audit_test.go

// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          tests/unit/substrate/paths_test.go
// @id            test.unit.substrate.paths
// @layer         Layer 4: Tier-2 Unit Verification Suite (Path Resolution)
// @archetype     verification_suite | unit_isolation
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-11-20
// @updated       2026-12-03
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Strict 1:1 Tier-2 4-Section Unit Suite for substrate/paths.go
// @maturity      Rev 5 Operational Baseline | Wave A Tools Alignment
// @chassis       zero-external-deps | Isolated tempdir BIOS resolution checks
// @scale         O(depth) directory tree walk checks
// @seams         in: substrate, tests/common | target: substrate/paths.go
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. Covers Always Pass, Never Fail, Limits, Emergence.
// =============================================================================

package substrate_unit_test

// =============================================================================
// BLOCK 2: OPENING BLOCK
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"os"
	"path/filepath"
	"testing"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages ---
import (
	"github.com/CreativeWorkzStudio/cpi-si-cli/substrate"
	"github.com/CreativeWorkzStudio/cpi-si-cli/tests/common"
)

const pathsUnitSuiteName = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.paths"

// =============================================================================
// BLOCK 3: BODY BLOCK / FOUR-SECTION ONTOLOGICAL TEST SUITE
// =============================================================================

// --- Section 1: Always Pass (Nominal Explicit, Env & Walk-Up Resolution) ---

func TestPathsUnit_Sec1_ResolveExplicitAndWalkUp(t *testing.T) {
	tmp := t.TempDir()
	agents := filepath.Join(tmp, ".agents")
	common.WriteFixtureFile(t, filepath.Join(agents, "README.md"), "# BIOS\n")
	_ = os.MkdirAll(filepath.Join(agents, "skills"), 0o755)
	common.WriteFixtureFile(t, filepath.Join(tmp, "README.md"), "# Repo\n")

	if got, err := substrate.ResolveAgentsDir(tmp); err != nil || got != agents {
		t.Fatalf("[SEC 1] repo-root resolve expected %s, got %q (err=%v)", agents, got, err)
	}
	if got, err := substrate.ResolveAgentsDir(agents); err != nil || got != agents {
		t.Fatalf("[SEC 1] direct resolve expected %s, got %q (err=%v)", agents, got, err)
	}

	sub := filepath.Join(tmp, "deep", "nested")
	_ = os.MkdirAll(sub, 0o755)
	t.Setenv(substrate.EnvAgentsDir, "")
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWD) }()
	if err := os.Chdir(sub); err != nil {
		t.Fatal(err)
	}
	if got, err := substrate.ResolveAgentsDir(""); err != nil || got != agents {
		t.Fatalf("[SEC 1] walk-up expected %s, got %q (err=%v)", agents, got, err)
	}
}

func TestPathsUnit_Sec1_ResolveStagedMonorepoAndPreventParentEscape(t *testing.T) {
	parent := t.TempDir()
	staleParentAgents := filepath.Join(parent, ".agents")
	common.WriteFixtureFile(t, filepath.Join(staleParentAgents, "README.md"), "# Stale Parent BIOS\n")
	_ = os.MkdirAll(filepath.Join(staleParentAgents, "skills"), 0o755)

	workspace := filepath.Join(parent, "workspace")
	_ = os.MkdirAll(filepath.Join(workspace, "![.agents]"), 0o755)
	stagedAgents := filepath.Join(workspace, substrate.StagedAgentsChild, ".agents")
	common.WriteFixtureFile(t, filepath.Join(stagedAgents, "README.md"), "# Staged Monorepo BIOS\n")
	_ = os.MkdirAll(filepath.Join(stagedAgents, "skills"), 0o755)

	if got, err := substrate.ResolveAgentsDir(workspace); err != nil || got != stagedAgents {
		t.Fatalf("[SEC 1] explicit monorepo resolve expected %s, got %q (err=%v)", stagedAgents, got, err)
	}

	t.Setenv(substrate.EnvAgentsDir, "")
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	if err := os.Chdir(workspace); err != nil {
		t.Fatal(err)
	}
	if got, err := substrate.ResolveAgentsDir(""); err != nil || got != stagedAgents {
		t.Fatalf("[SEC 1] monorepo walk-up escaped to %q instead of %s (err=%v)", got, stagedAgents, err)
	}

	nestedDocs := filepath.Join(workspace, "docs", "nested")
	_ = os.MkdirAll(nestedDocs, 0o755)
	if err := os.Chdir(nestedDocs); err != nil {
		t.Fatal(err)
	}
	if got, err := substrate.ResolveAgentsDir(""); err != nil || got != stagedAgents {
		t.Fatalf("[SEC 1] nested monorepo walk-up expected %s, got %q (err=%v)", stagedAgents, got, err)
	}

	directAgents := filepath.Join(workspace, ".agents")
	common.WriteFixtureFile(t, filepath.Join(directAgents, "README.md"), "# Direct Workspace BIOS\n")
	_ = os.MkdirAll(filepath.Join(directAgents, "skills"), 0o755)
	if got, err := substrate.ResolveAgentsDir(workspace); err != nil || got != directAgents {
		t.Fatalf("[SEC 1] direct .agents precedence expected %s, got %q (err=%v)", directAgents, got, err)
	}

	// Verify generalized single-level child behind ![.agents] when StagedAgentsChild is absent.
	altRoot := filepath.Join(parent, "alt-workspace")
	_ = os.MkdirAll(filepath.Join(altRoot, substrate.ParkedAgentsMarker), 0o755)
	altStaged := filepath.Join(altRoot, "bios-stage", ".agents")
	common.WriteFixtureFile(t, filepath.Join(altStaged, "README.md"), "# Alt Staged\n")
	_ = os.MkdirAll(filepath.Join(altStaged, "host"), 0o755)
	res, err := substrate.ResolveAgentsWithMeta(altRoot)
	if err != nil || res.Path != altStaged || res.Mode != "staged" || !res.ParkedRoot {
		t.Fatalf("[SEC 1] generalized parked-root staged resolve mismatch: res=%+v err=%v", res, err)
	}
}

// --- Section 2: Never Fail (Reject Plain Non-BIOS Repos & Missing Paths) ---

func TestPathsUnit_Sec2_RejectsPlainRepoAndInvalidExplicit(t *testing.T) {
	tmp := t.TempDir()
	common.WriteFixtureFile(t, filepath.Join(tmp, "README.md"), "# Plain Repo\n")
	common.WriteFixtureFile(t, filepath.Join(tmp, substrate.StagedAgentsChild, "README.md"), "# Staged Without Agents\n")
	if _, err := substrate.ResolveAgentsDir(tmp); err == nil {
		t.Fatalf("[SEC 2] plain README repo should not pass IsAgentsRoot")
	}
	if _, err := substrate.ResolveAgentsDir(filepath.Join(tmp, "nonexistent")); err == nil {
		t.Fatalf("[SEC 2] missing explicit path unexpectedly succeeded")
	}
}

// --- Section 3: Invariants & Limits (File/Dir Disjointness & ~ Path) ---

func TestPathsUnit_Sec3_PredicatesAndHomeExpansion(t *testing.T) {
	tmp := t.TempDir()
	f := filepath.Join(tmp, "doc.md")
	common.WriteFixtureFile(t, f, "hi\n")
	if !substrate.FileExists(f) || substrate.DirExists(f) {
		t.Fatalf("[SEC 3] file predicate confused regular file with dir")
	}
	if !substrate.DirExists(tmp) || substrate.FileExists(tmp) {
		t.Fatalf("[SEC 3] dir predicate confused dir with regular file")
	}
	if substrate.ExpandHome("/abs/unchanged") != "/abs/unchanged" || substrate.ExpandHome("") != "" {
		t.Fatalf("[SEC 3] ExpandHome altered non-home path")
	}
}

func TestPathsUnit_Sec3_RuntimeSkillsDriftReadOnly(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	common.WriteFixtureFile(t, filepath.Join(agents, "skills", "alpha", "SKILL.md"), "---\nname: alpha\ndescription: A\n---\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "skills", "beta", "SKILL.md"), "---\nname: beta\ndescription: B\n---\n")

	missingRT := substrate.CheckRuntimeSkillsDrift(agents, filepath.Join(t.TempDir(), "absent"))
	if missingRT.RuntimeExists {
		t.Fatalf("[SEC 3] missing runtime dir unexpectedly marked RuntimeExists=true")
	}

	rtDir := t.TempDir()
	// cpi-si-covenant matches BuildMinimalCleanSubstrate, alpha drifts, beta missing.
	covenantBytes, err := os.ReadFile(filepath.Join(agents, "skills", "cpi-si-covenant", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	common.WriteFixtureFile(t, filepath.Join(rtDir, "cpi-si-covenant", "SKILL.md"), string(covenantBytes))
	common.WriteFixtureFile(t, filepath.Join(rtDir, "alpha", "SKILL.md"), "---\nname: alpha\ndescription: OLD\n---\n")
	common.WriteFixtureFile(t, filepath.Join(rtDir, "unrelated-plugin-skill", "SKILL.md"), "ignored")

	drift := substrate.CheckRuntimeSkillsDrift(agents, rtDir)
	if !drift.RuntimeExists || drift.Checked != 3 {
		t.Fatalf("[SEC 3] expected 3 checked skills on existing runtime, got %+v", drift)
	}
	if len(drift.DriftedSkills) != 1 || drift.DriftedSkills[0] != "alpha" {
		t.Fatalf("[SEC 3] expected drifted=[alpha], got %+v", drift.DriftedSkills)
	}
	if len(drift.MissingSkills) != 1 || drift.MissingSkills[0] != "beta" {
		t.Fatalf("[SEC 3] expected missing=[beta], got %+v", drift.MissingSkills)
	}
}

// --- Section 4: Emergence (Env Precedence, Preflight & Readiness) ---

func TestPathsUnit_Sec4_EnvOverridePreflightAndReadiness(t *testing.T) {
	tmp := t.TempDir()
	agents := filepath.Join(tmp, "custom-agents")
	common.WriteFixtureFile(t, filepath.Join(agents, "README.md"), "# BIOS\n")
	_ = os.MkdirAll(filepath.Join(agents, "host"), 0o755)
	t.Setenv(substrate.EnvAgentsDir, agents)

	if got, err := substrate.ResolveAgentsDir(""); err != nil || got != agents {
		t.Fatalf("[SEC 4] env override expected %s, got %q (err=%v)", agents, got, err)
	}
	common.AssertCheckPass(t, substrate.PreflightPaths(), "PreflightPaths")
	if !substrate.IsPathsReady() {
		t.Fatalf("[SEC 4] IsPathsReady returned false")
	}
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// =============================================================================

func TestPathsUnit_Block4_SuiteSummaryAudit(t *testing.T) {
	t.Logf("%s: BIOS vs repo-root discrimination & env overrides verified.", pathsUnitSuiteName)
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// =============================================================================
// End of tests/unit/substrate/paths_test.go

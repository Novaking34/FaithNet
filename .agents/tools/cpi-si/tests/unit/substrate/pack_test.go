// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          tests/unit/substrate/pack_test.go
// @id            test.unit.substrate.pack
// @layer         Layer 4: Tier-2 Unit Verification Suite (Knowledge Pack Export)
// @archetype     verification_suite | unit_isolation
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-11-28
// @updated       2026-12-01
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Strict 1:1 Tier-2 4-Section Unit Suite for substrate/pack.go
// @maturity      Rev 5 Operational Baseline | Tier 0 Ecosystem Bridge
// @chassis       zero-external-deps | Isolated SHA-256 & Quarantine Pack Tests
// @scale         O(N_fixture_docs) deterministic export tests
// @seams         in: substrate, tests/common | target: substrate/pack.go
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

const packUnitSuiteName = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.pack"

// =============================================================================
// BLOCK 3: BODY BLOCK / FOUR-SECTION ONTOLOGICAL TEST SUITE
// =============================================================================

// --- Section 1: Always Pass (Nominal BIOS + Optional Repo Packet Export) ---

func TestPackUnit_Sec1_ExportsCuratedPacketsAndManifest(t *testing.T) {
	repo := t.TempDir()
	agents := common.BuildMinimalCleanSubstrate(t)
	common.WriteFixtureFile(t, filepath.Join(agents, "identity", "profiles", "silas_oren", "journals", "journal_009.md"), "# Journal 009\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "plans", "active", "offshoot.md"), "# Plan\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "reports", "reports_charter.md"), "# Reports\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "registry.toml"), "[schema]\ngame_count = 1\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "great_and_small.md"), "# Great and Small\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "language", "reference", "SYNTAX.md"), "# Syntax\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "language", "reference", "TERMINOLOGY.md"), "# Terminology\n")
	common.WriteFixtureFile(t, filepath.Join(repo, "docs", "KEYWORD.md"), "# Keywords\n")

	out := filepath.Join(t.TempDir(), "knowledge_pack")
	var log bytes.Buffer
	manifest, err := substrate.RunPack(substrate.PackOptions{
		AgentsDir: agents,
		RepoRoot:  repo,
		OutDir:    out,
	}, &log)
	if err != nil {
		t.Fatalf("[SEC 1] RunPack failed unexpectedly: %v", err)
	}
	if len(manifest.Packets) < 6 || !strings.Contains(log.String(), "CPI_SI_KNOWLEDGE_PACK_OK") {
		t.Fatalf("[SEC 1] expected 6 packets & OK banner, got packets=%d log=\n%s", len(manifest.Packets), log.String())
	}

	rawManifest, err := os.ReadFile(filepath.Join(out, substrate.PackManifestName))
	if err != nil {
		t.Fatalf("[SEC 1] missing manifest JSON: %v", err)
	}
	var decoded substrate.PackManifest
	if err := json.Unmarshal(rawManifest, &decoded); err != nil {
		t.Fatalf("[SEC 1] invalid manifest JSON: %v", err)
	}
	if decoded.TotalSources != manifest.TotalSources || len(decoded.Packets) != len(manifest.Packets) {
		t.Fatalf("[SEC 1] manifest disk parity mismatch")
	}
}

// --- Section 2: Never Fail (OutDir Containment & Secret/Draft Quarantine) ---

func TestPackUnit_Sec2_RejectsUnsafeOutDirAndQuarantinesSecrets(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	common.WriteFixtureFile(t, filepath.Join(agents, ".env"), "API_TOKEN=ULTRA_SECRET_DO_NOT_EXPORT\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "plans", "active", ".env.local"), "LEAK=YES\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "language", "scripture.rs"), "// private scripture engine\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "identity", "_INCOMING", "draft.md"), "# private incoming\n")

	if _, err := substrate.BuildPack(substrate.PackOptions{AgentsDir: agents, OutDir: agents}); err == nil {
		t.Fatalf("[SEC 2] expected error when OutDir == AgentsDir")
	}
	if _, err := substrate.BuildPack(substrate.PackOptions{AgentsDir: agents, OutDir: filepath.Join(agents, "nested_pack")}); err == nil {
		t.Fatalf("[SEC 2] expected error when OutDir sits inside AgentsDir")
	}

	out := t.TempDir()
	manifest, err := substrate.BuildPack(substrate.PackOptions{AgentsDir: agents, OutDir: out})
	if err != nil {
		t.Fatalf("[SEC 2] BuildPack on quarantined fixture failed: %v", err)
	}
	if manifest.DeniedSkipped < 4 {
		t.Fatalf("[SEC 2] expected >=4 denied entries skipped, got %d", manifest.DeniedSkipped)
	}
	for _, rec := range manifest.Packets {
		raw, err := os.ReadFile(filepath.Join(out, rec.Name))
		if err != nil {
			t.Fatal(err)
		}
		txt := string(raw)
		if strings.Contains(txt, "ULTRA_SECRET_DO_NOT_EXPORT") ||
			strings.Contains(txt, "private scripture engine") ||
			strings.Contains(txt, "private incoming") ||
			strings.Contains(txt, "quick.md") {
			t.Fatalf("[SEC 2] quarantined or active-draft payload leaked into packet %s", rec.Name)
		}
	}
}

// --- Section 3: Invariants & Limits (Clamp, SHA-256 Stability & Chunking) ---

func TestPackUnit_Sec3_DeterminismClampsAndChunkSplitting(t *testing.T) {
	if substrate.ClampMaxPacketBytes(0) != substrate.DefaultMaxPacketBytes ||
		substrate.ClampMaxPacketBytes(1024) != substrate.MinMaxPacketBytes ||
		substrate.ClampMaxPacketBytes(99*1024*1024) != substrate.MaxMaxPacketBytes {
		t.Fatalf("[SEC 3] ClampMaxPacketBytes boundary invariants failed")
	}

	agents := common.BuildMinimalCleanSubstrate(t)
	payloadA := strings.Repeat("Balanced ternary packet telemetry check line A.\n", 280)
	payloadB := strings.Repeat("Balanced ternary packet telemetry check line B.\n", 280)
	common.WriteFixtureFile(t, filepath.Join(agents, "plans", "active", "part_a.md"), payloadA)
	common.WriteFixtureFile(t, filepath.Join(agents, "plans", "active", "part_b.md"), payloadB)

	out1 := filepath.Join(t.TempDir(), "run1")
	out2 := filepath.Join(t.TempDir(), "run2")
	m1, err := substrate.BuildPack(substrate.PackOptions{
		AgentsDir:      agents,
		OutDir:         out1,
		MaxPacketBytes: substrate.MinMaxPacketBytes,
	})
	if err != nil {
		t.Fatal(err)
	}
	m2, err := substrate.BuildPack(substrate.PackOptions{
		AgentsDir:      agents,
		OutDir:         out2,
		MaxPacketBytes: substrate.MinMaxPacketBytes,
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(m1.Packets) != len(m2.Packets) {
		t.Fatalf("[SEC 3] packet count mismatch across runs: %d vs %d", len(m1.Packets), len(m2.Packets))
	}
	hasPart02 := false
	for i := range m1.Packets {
		if m1.Packets[i].SHA256 != m2.Packets[i].SHA256 || m1.Packets[i].Name != m2.Packets[i].Name {
			t.Fatalf("[SEC 3] non-deterministic hash/name at %d: %+v vs %+v", i, m1.Packets[i], m2.Packets[i])
		}
		if strings.Contains(m1.Packets[i].Name, "04_plans_and_offshoots_part02.md") {
			hasPart02 = true
		}
	}
	if !hasPart02 {
		t.Fatalf("[SEC 3] expected 04_plans_and_offshoots_part02.md split packet under MinMaxPacketBytes")
	}
}

// --- Section 4: Emergence (Stale File Cleanup, Preflight & Readiness) ---

func TestPackUnit_Sec4_CleansStalePacketsPreflightAndReadiness(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	out := t.TempDir()
	stale := filepath.Join(out, "02_silas_workshop_journals.md")
	common.WriteFixtureFile(t, stale, "# stale packet from prior run\n")

	if _, err := substrate.BuildPack(substrate.PackOptions{AgentsDir: agents, OutDir: out}); err != nil {
		t.Fatal(err)
	}
	if substrate.FileExists(stale) {
		t.Fatalf("[SEC 4] stale packet %s should have been cleared when bucket was empty", stale)
	}
	common.AssertCheckPass(t, substrate.PreflightPack(), "PreflightPack")
	if !substrate.IsPackReady() {
		t.Fatalf("[SEC 4] IsPackReady returned false")
	}
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// =============================================================================

func TestPackUnit_Block4_SuiteSummaryAudit(t *testing.T) {
	t.Logf("%s: quarantine refusal, SHA-256 determinism, chunk splits & manifest parity verified.", packUnitSuiteName)
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// =============================================================================
// End of tests/unit/substrate/pack_test.go

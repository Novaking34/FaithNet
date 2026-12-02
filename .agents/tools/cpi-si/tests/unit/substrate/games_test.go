// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          tests/unit/substrate/games_test.go
// @id            test.unit.substrate.games
// @layer         Layer 4: Tier-2 Unit Verification Suite (Games & Just Scale)
// @archetype     verification_suite | unit_isolation
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-12-01
// @updated       2026-12-01
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Strict 1:1 Tier-2 4-Section Unit Suite for substrate/games.go
// @maturity      Rev 5 Operational Baseline | Wave A Tools Alignment
// @chassis       zero-external-deps | Isolated Registry, Card & Scale Tests
// @scale         O(N_fixture_files) isolated verification
// @seams         in: substrate, tests/common | target: substrate/games.go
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

const gamesUnitSuiteName = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.games"

func buildTestGamesSandbox(t *testing.T) string {
	t.Helper()
	agents := common.BuildMinimalCleanSubstrate(t)
	reg := `# games sandbox
[schema]
game_count = 2

[opening]
require_1_to_1_pair = true

[[games]]
id = "game.001.and_as_to"
slug = "and_as_to"
name = "(And as to)"
game_type = "single_law_board"
status = "ACTIVE_PLAYABLE"
always_playable = true
play_modes = ["partner_live", "solo_mental"]
sessions_played = 1
seed = "( data =: code ) <=> ( water =: pipe )"
one_rule = "Directional balance"
board = "Four-slot proportional balance plane."
pieces = ["< Framed >", "[ Anchor ]"]
universal_rules = ["1. Balance polarity"]
variants = ["canonical_4slot"]
backend_adoc = "and_as_to.adoc"
frontend_md = "and_as_to.md"
journal_file = "journal_012.md"

[[games]]
id = "game.002.great_and_small"
slug = "great_and_small"
name = "Great and Small"
game_type = "multi_rule_variant_board"
status = "ACTIVE_PLAYABLE"
always_playable = true
play_modes = ["partner_live", "solo_mental"]
sessions_played = 1
seed = "( < Great > & < Small > ) =: ( [ Big ] & [ Little ] )"
one_rule = """\
Frame Whole and Seat first, and keep Size separate \
from Weight."""
board = "One Just Scale (Deut 25:13-15)"
pieces = ["< Whole >", "[ Piece ]"]
universal_rules = [
  "1. Frame & Seat Law",
  """\
2. Axis Integrity \
Law""",
]
variants = ["audit_seat_flip", "pull_rebuild", "triage_routing", "braid_discovery"]
backend_adoc = "great_and_small.adoc"
frontend_md = "great_and_small.md"
journal_file = "journal_013.md"

[audit]
expected_game_count = 2
require_adoc_md_pair = true

[audit.gates]
omnicheck_toml = "omnicheck toml registry.toml"
`
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "registry.toml"), reg)
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "and_as_to.adoc"), "= And As To\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "and_as_to.md"), common.ValidMarkdownDoc("and_as_to.md"))
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "great_and_small.adoc"), "= Great And Small\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "great_and_small.md"), common.ValidMarkdownDoc("great_and_small.md"))
	return agents
}

// =============================================================================
// BLOCK 3: BODY BLOCK / FOUR-SECTION ONTOLOGICAL TEST SUITE
// =============================================================================

// --- Section 1: Always Pass (Registry, List, Card & Proof-Sheet Renderers) ---

func TestGamesUnit_Sec1_RegistryListCardAndProofSheet(t *testing.T) {
	agents := buildTestGamesSandbox(t)
	cnt, fails := substrate.AuditGamesRegistry(agents)
	if cnt != 2 || len(fails) > 0 {
		t.Fatalf("[SEC 1] AuditGamesRegistry unexpected fail: cnt=%d fails=%v", cnt, fails)
	}

	var listOut bytes.Buffer
	if err := substrate.RunGamesList(agents, &listOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(listOut.String(), "and_as_to") || !strings.Contains(listOut.String(), "great_and_small") {
		t.Fatalf("[SEC 1] list missing expected games:\n%s", listOut.String())
	}

	var cardOut bytes.Buffer
	if err := substrate.RunGameCard(agents, "great_and_small", &cardOut); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"multi_rule_variant_board", "2. Axis Integrity Law", "audit_seat_flip", "< Whole >"} {
		if !strings.Contains(cardOut.String(), want) {
			t.Fatalf("[SEC 1] Play Card missing %q:\n%s", want, cardOut.String())
		}
	}

	var psOut bytes.Buffer
	if err := substrate.RunGameProofSheet(agents, "great_and_small", &psOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(psOut.String(), "BLOCK 4 (AUDIT)") || !strings.Contains(psOut.String(), "A.5 PROOF SHEET") {
		t.Fatalf("[SEC 1] Proof Sheet missing expected sections:\n%s", psOut.String())
	}
}

// --- Section 2: Never Fail (Missing Pairs, Count Mismatch, Unknown Slug & Python) ---

func TestGamesUnit_Sec2_RejectsBrokenPairsCountMismatchUnknownAndPython(t *testing.T) {
	agents := common.BuildMinimalCleanSubstrate(t)
	if _, err := substrate.LoadGamesRegistry(agents); err == nil {
		t.Fatalf("[SEC 2] missing games/registry.toml unexpectedly passed")
	}

	agents2 := buildTestGamesSandbox(t)
	if err := substrate.RunGameCard(agents2, "unknown_slug", &bytes.Buffer{}); err == nil {
		t.Fatalf("[SEC 2] unknown slug unexpectedly succeeded")
	}

	// Missing frontend .md file and python3 gate both trigger explicit failures.
	common.WriteFixtureFile(t, filepath.Join(agents2, "games", "registry.toml"), `
[schema]
game_count = 2

[[games]]
id = "g1"
slug = "one"
name = "One"
game_type = "single_law_board"
status = "ACTIVE_PLAYABLE"
backend_adoc = "one.adoc"
frontend_md = "missing.md"

[audit]
expected_game_count = 1

[audit.gates]
legacy = "python3 -c 'print(1)'"
`)
	common.WriteFixtureFile(t, filepath.Join(agents2, "games", "one.adoc"), "= One\n")
	_, fails := substrate.AuditGamesRegistry(agents2)
	joined := strings.Join(fails, "\n")
	for _, want := range []string{"schema.game_count=2 != parsed len=1", "missing frontend file", "python3"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("[SEC 2] missing failure %q in:\n%s", want, joined)
		}
	}
}

// --- Section 3: Invariants & Limits (MeasureJustScale Bedrock Damping & Skips) ---

func TestGamesUnit_Sec3_JustScaleDampsBedrockScriptureAndSkipsArtifacts(t *testing.T) {
	repo := t.TempDir()
	common.WriteFixtureFile(t, filepath.Join(repo, "docs", "welcome.md"), "line1\nline2\n")
	common.WriteFixtureFile(t, filepath.Join(repo, "track0", "boot.c"), "a\nb\nc\nd\n")
	common.WriteFixtureFile(t, filepath.Join(repo, "track0", "target", "debug", "big.o"), strings.Repeat("junk\n", 500))
	common.WriteFixtureFile(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/master\n")
	common.WriteFixtureFile(t, filepath.Join(repo, "track3", "README.md"), "t3\n")
	common.WriteFixtureFile(t, filepath.Join(repo, "track3", "bedrock", "scripture", "KJV", "Gen_1_1.txt"), "In the beginning\nline2\nline3\n")

	var scaleOut bytes.Buffer
	if err := substrate.RunGameScale(repo, &scaleOut); err != nil {
		t.Fatal(err)
	}
	rep, err := substrate.MeasureJustScale(repo)
	if err != nil {
		t.Fatal(err)
	}
	if rep.ActiveFiles != 3 || rep.ActiveLines != 7 {
		t.Fatalf("[SEC 3] expected active_files=3 active_lines=7, got files=%d lines=%d\n%s", rep.ActiveFiles, rep.ActiveLines, scaleOut.String())
	}
	if len(rep.BedrockRooms) != 1 || rep.BedrockRooms[0].Files != 1 {
		t.Fatalf("[SEC 3] expected 1 damped bedrock room with 1 file, got %+v", rep.BedrockRooms)
	}
	if !strings.Contains(scaleOut.String(), "STATIC_BEDROCK_CORPORA") || !strings.Contains(scaleOut.String(), "28.6%") {
		t.Fatalf("[SEC 3] expected bedrock section and 28.6%% docs share in scale output:\n%s", scaleOut.String())
	}
}

// --- Section 4: Emergence (Dynamic 3rd Game Discovery, Preflight & Readiness) ---

func TestGamesUnit_Sec4_DynamicThirdGamePreflightAndReadiness(t *testing.T) {
	agents := buildTestGamesSandbox(t)
	rawBytes, err := filepath.Abs(filepath.Join(agents, "games", "registry.toml"))
	_ = rawBytes
	_ = err

	regAdd := `
[schema]
game_count = 3
[[games]]
id = "g1"
slug = "and_as_to"
name = "One"
game_type = "single_law_board"
status = "ACTIVE_PLAYABLE"
backend_adoc = "and_as_to.adoc"
frontend_md = "and_as_to.md"
[[games]]
id = "g2"
slug = "great_and_small"
name = "Two"
game_type = "multi_rule_variant_board"
status = "ACTIVE_PLAYABLE"
backend_adoc = "great_and_small.adoc"
frontend_md = "great_and_small.md"
[[games]]
id = "g3"
slug = "ladder_baton"
name = "Ladder and Baton"
game_type = "multi_rule_variant_board"
status = "ACTIVE_PLAYABLE"
variants = ["handoff"]
backend_adoc = "ladder_baton.adoc"
frontend_md = "ladder_baton.md"
[audit]
expected_game_count = 3
`
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "registry.toml"), regAdd)
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "ladder_baton.adoc"), "= Three\n")
	common.WriteFixtureFile(t, filepath.Join(agents, "games", "ladder_baton.md"), common.ValidMarkdownDoc("ladder_baton.md"))

	var out bytes.Buffer
	if err := substrate.RunGamesList(agents, &out); err != nil || !strings.Contains(out.String(), "ladder_baton") {
		t.Fatalf("[SEC 4] dynamic 3rd game failed: err=%v out=%s", err, out.String())
	}

	common.AssertCheckPass(t, substrate.PreflightGames(), "PreflightGames")
	if !substrate.IsGamesReady() {
		t.Fatalf("[SEC 4] IsGamesReady returned false")
	}
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// =============================================================================

func TestGamesUnit_Block4_SuiteSummaryAudit(t *testing.T) {
	t.Logf("%s: registry parser, Play Cards, Proof Sheets, Just Scale & parity verified.", gamesUnitSuiteName)
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// =============================================================================
// End of tests/unit/substrate/games_test.go

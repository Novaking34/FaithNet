// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          tests/unit/substrate/tail_test.go
// @id            test.unit.substrate.tail
// @layer         Layer 4: Tier-2 Unit Verification Suite (Tail Peek Reader)
// @archetype     verification_suite | unit_isolation
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-11-20
// @updated       2026-12-12
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Strict 1:1 Tier-2 4-Section Unit Suite for substrate/tail.go
// @maturity      Rev 5 Operational Baseline | Wave A Tools Alignment
// @chassis       zero-external-deps | Isolated JSONL streaming & clamp suite
// @scale         O(N_lines) streaming record verification incl. >64KB lines
// @seams         in: substrate, tests/common | target: substrate/tail.go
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
	"unicode/utf8"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages ---
import (
	"github.com/CreativeWorkzStudio/cpi-si-cli/substrate"
	"github.com/CreativeWorkzStudio/cpi-si-cli/tests/common"
)

const tailUnitSuiteName = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.tail"

// =============================================================================
// BLOCK 3: BODY BLOCK / FOUR-SECTION ONTOLOGICAL TEST SUITE
// =============================================================================

// --- Section 1: Always Pass (Nominal Discovery, Extraction & --list-only) ---

func TestTailUnit_Sec1_DiscoverListAndExtractTail(t *testing.T) {
	brain := t.TempDir()
	now := time.Now()

	u1, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "created_at": "2026-11-20T10:00:00Z", "content": "first ask"})
	a1, _ := json.Marshal(map[string]any{"step_index": 1, "type": "PLANNER_RESPONSE", "created_at": "2026-11-20T10:00:05Z", "content": "first answer"})
	emptyA, _ := json.Marshal(map[string]any{"step_index": 2, "type": "PLANNER_RESPONSE", "created_at": "2026-11-20T10:00:06Z", "content": ""})
	u2, _ := json.Marshal(map[string]any{"step_index": 3, "type": "USER_INPUT", "created_at": "2026-11-20T10:01:00Z", "content": "second ask"})
	a2, _ := json.Marshal(map[string]any{"step_index": 4, "type": "PLANNER_RESPONSE", "created_at": "2026-11-20T10:01:05Z", "content": "second answer"})

	common.WriteFakeTranscript(t, brain, "sess-old", []string{string(u1)}, now.Add(-2*time.Hour))
	common.WriteFakeTranscript(t, brain, "sess-prior", []string{string(u1), string(a1), string(emptyA), string(u2), string(a2)}, now.Add(-3*time.Minute))
	common.WriteFakeTranscript(t, brain, "sess-cur", []string{string(u1)}, now)

	var listBuf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{BrainDir: brain, ExcludeID: "sess-cur", ListOnly: true}, &listBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(listBuf.String(), "sess-prior") || strings.Contains(listBuf.String(), "sess-cur") {
		t.Fatalf("[SEC 1] unexpected list output:\n%s", listBuf.String())
	}

	var tailBuf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{BrainDir: brain, ExcludeID: "sess-cur", Pairs: 1}, &tailBuf); err != nil {
		t.Fatal(err)
	}
	out := tailBuf.String()
	if !strings.Contains(out, "SESSION_ID: sess-prior") || !strings.Contains(out, "second answer") || strings.Contains(out, "first answer") {
		t.Fatalf("[SEC 1] unexpected tail excerpt:\n%s", out)
	}
}

// --- Section 2: Never Fail (Missing Brain, Bad Lines & Empty Log) ---

func TestTailUnit_Sec2_GracefulMissingBrainAndCorruptJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{BrainDir: filepath.Join(t.TempDir(), "absent")}, &buf); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(buf.String()) != "NO_PRIOR_TRANSCRIPT_FOUND" {
		t.Fatalf("[SEC 2] expected NO_PRIOR_TRANSCRIPT_FOUND, got %q", buf.String())
	}

	brain := t.TempDir()
	good, _ := json.Marshal(map[string]any{"step_index": 7, "type": "USER_INPUT", "created_at": "2026-11-20T12:00:00Z", "content": "valid row"})
	common.WriteFakeTranscript(t, brain, "sess-noisy", []string{"{not-json", "", string(good)}, time.Now())

	steps, turns, err := substrate.ExtractTailTurns(filepath.Join(brain, "sess-noisy", ".system_generated", "logs", "transcript.jsonl"), 3, 200)
	if err != nil || steps != 3 || len(turns) != 1 || turns[0].Snippet != "valid row" {
		t.Fatalf("[SEC 2] expected corrupt JSONL resilience, got steps=%d turns=%+v err=%v", steps, turns, err)
	}
}

// --- Section 3: Invariants & Limits (Context Caps, >64KB & Runes) ---

func TestTailUnit_Sec3_ContextClampsHugeLinesAndUTF8Runes(t *testing.T) {
	p, c := substrate.ClampTailBounds(999, 999999)
	if p != substrate.MaxPairsCap || c != substrate.MaxCharsCap {
		t.Fatalf("[SEC 3] upper clamp expected (%d,%d), got (%d,%d)", substrate.MaxPairsCap, substrate.MaxCharsCap, p, c)
	}
	p, c = substrate.ClampTailBounds(0, 5)
	if p != substrate.DefaultPairs || c != substrate.MinCharsFloor {
		t.Fatalf("[SEC 3] lower clamp expected (%d,%d), got (%d,%d)", substrate.DefaultPairs, substrate.MinCharsFloor, p, c)
	}

	brain := t.TempDir()
	giantUTF8 := strings.Repeat("π", 72000)
	line, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "created_at": "2026-11-20T12:00:00Z", "content": giantUTF8})
	path := common.WriteFakeTranscript(t, brain, "sess-huge", []string{string(line)}, time.Now())

	_, turns, err := substrate.ExtractTailTurns(path, 1, 80)
	if err != nil || len(turns) != 1 {
		t.Fatalf("[SEC 3] huge JSONL line failed: %v", err)
	}
	if !utf8.ValidString(turns[0].Snippet) || !strings.HasSuffix(turns[0].Snippet, "... [TRUNCATED]") {
		t.Fatalf("[SEC 3] rune truncation produced invalid UTF-8 or missed marker: %q", turns[0].Snippet)
	}
}

// --- Section 4: Emergence (Age Formatting, Preflight & Readiness) ---

func TestTailUnit_Sec4_AgeFormattingPreflightAndReadiness(t *testing.T) {
	now := time.Now()
	if got := substrate.FormatAge(now.Add(-90*time.Minute), now); got != "1h 30m ago" {
		t.Fatalf("[SEC 4] FormatAge mismatch: %q", got)
	}
	common.AssertCheckPass(t, substrate.PreflightTail(), "PreflightTail")
	if !substrate.IsTailReady() {
		t.Fatalf("[SEC 4] IsTailReady returned false")
	}
}

func TestTailUnit_Sec4_ExchangeStatsTelemetryAndMissingSession(t *testing.T) {
	brain := t.TempDir()
	now := time.Now()

	u1, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "content": "ping"})
	p1, _ := json.Marshal(map[string]any{"step_index": 1, "type": "PLANNER_RESPONSE", "content": strings.Repeat("a", 200), "output_tokens": 60})
	emptyP, _ := json.Marshal(map[string]any{"step_index": 2, "type": "PLANNER_RESPONSE", "content": "", "output_tokens": 999})
	u2, _ := json.Marshal(map[string]any{"step_index": 3, "type": "USER_INPUT", "content": "stride"})
	p2, _ := json.Marshal(map[string]any{"step_index": 4, "type": "PLANNER_RESPONSE", "content": strings.Repeat("b", 4100), "output_tokens": 900})
	u3, _ := json.Marshal(map[string]any{"step_index": 5, "type": "USER_INPUT", "content": "deep"})
	p3, _ := json.Marshal(map[string]any{"step_index": 6, "type": "PLANNER_RESPONSE", "content": strings.Repeat("c", 5000), "output_tokens": 1400})

	common.WriteFakeTranscript(t, brain, "sess-stats", []string{
		string(u1), string(p1), string(emptyP), string(u2), string(p2), string(u3), string(p3),
	}, now)

	var statsBuf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{
		BrainDir:  brain,
		SessionID: "sess-stats",
		StatsOnly: true,
	}, &statsBuf); err != nil {
		t.Fatalf("[SEC 4] RunTail --stats failed: %v", err)
	}
	out := statsBuf.String()
	for _, want := range []string{
		"SESSION_ID: sess-stats",
		"SOURCE_LOG: transcript.jsonl (truncated_replies=0)",
		"TOTAL_STEPS: 7 | USER_TURNS: 3 | REPLY_TURNS: 3",
		"REPLY_RUNES: min=200 max=5000 avg=3100 | TOTAL_OUT_TOKENS: 2360",
		"TIERS: ping(.)=1 stride(. .)=1 synthesis(. . .)=1",
		"SESSION_WEIGHT: compact=",
		"| checkpoints=0 | steps_per_turn=2.3 | band=LIGHT",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("[SEC 4] expected %q in stats output:\n%s", want, out)
		}
	}

	// Sibling transcript_full.jsonl takes priority over truncated transcript.jsonl.
	tCompactU, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "content": "synth"})
	tCompactP, _ := json.Marshal(map[string]any{
		"step_index":       1,
		"type":             "PLANNER_RESPONSE",
		"content":          strings.Repeat("x", 4096),
		"truncated_fields": []string{"content"},
		"output_tokens":    4200,
	})
	tFullP, _ := json.Marshal(map[string]any{
		"step_index":    1,
		"type":          "PLANNER_RESPONSE",
		"content":       strings.Repeat("y", 6500),
		"output_tokens": 4200,
	})
	compactPath := common.WriteFakeTranscript(t, brain, "sess-full", []string{string(tCompactU), string(tCompactP)}, now)
	fullPath := filepath.Join(filepath.Dir(compactPath), "transcript_full.jsonl")
	if err := os.WriteFile(fullPath, []byte(string(tCompactU)+"\n"+string(tFullP)+"\n"), 0o644); err != nil {
		t.Fatalf("[SEC 4] write transcript_full.jsonl failed: %v", err)
	}
	var fullBuf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{
		BrainDir:  brain,
		SessionID: "sess-full",
		StatsOnly: true,
	}, &fullBuf); err != nil {
		t.Fatalf("[SEC 4] RunTail --stats sess-full failed: %v", err)
	}
	for _, want := range []string{
		"SESSION_ID: sess-full",
		"SOURCE_LOG: transcript_full.jsonl (truncated_replies=0)",
		"REPLY_RUNES: min=6500 max=6500 avg=6500 | TOTAL_OUT_TOKENS: 4200",
		"TIERS: ping(.)=0 stride(. .)=0 synthesis(. . .)=1",
	} {
		if !strings.Contains(fullBuf.String(), want) {
			t.Fatalf("[SEC 4] expected %q in full stats output:\n%s", want, fullBuf.String())
		}
	}

	// Fallback to truncated transcript.jsonl explicitly reports truncated_replies > 0.
	common.WriteFakeTranscript(t, brain, "sess-trunc", []string{string(tCompactU), string(tCompactP)}, now)
	var truncBuf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{
		BrainDir:  brain,
		SessionID: "sess-trunc",
		StatsOnly: true,
	}, &truncBuf); err != nil {
		t.Fatalf("[SEC 4] RunTail --stats sess-trunc failed: %v", err)
	}
	if !strings.Contains(truncBuf.String(), "SOURCE_LOG: transcript.jsonl (truncated_replies=1)") {
		t.Fatalf("[SEC 4] expected truncated_replies=1 on fallback:\n%s", truncBuf.String())
	}

	var missBuf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{
		BrainDir:  brain,
		SessionID: "sess-missing",
		StatsOnly: true,
	}, &missBuf); err != nil {
		t.Fatalf("[SEC 4] missing explicit session errored: %v", err)
	}
	if strings.TrimSpace(missBuf.String()) != "NO_PRIOR_TRANSCRIPT_FOUND" {
		t.Fatalf("[SEC 4] expected NO_PRIOR_TRANSCRIPT_FOUND, got %q", missBuf.String())
	}
}

func TestTailUnit_Sec4_SessionWeightBandsCheckpointsAndListFull(t *testing.T) {
	cases := []struct {
		name        string
		compact     int64
		full        int64
		checkpoints int
		want        string
	}{
		{"light", 1024, 2048, 0, substrate.WeightBandLight},
		{"sweet_compact", 3500 * 1024, 0, 0, substrate.WeightBandSweetSpot},
		{"sweet_full", 1024, 7 * 1024 * 1024, 0, substrate.WeightBandSweetSpot},
		{"sweet_ckpts", 1024, 0, 4, substrate.WeightBandSweetSpot},
		{"hop_compact", 9500 * 1024, 0, 0, substrate.WeightBandHopReady},
		{"hop_full", 1024, 21 * 1024 * 1024, 0, substrate.WeightBandHopReady},
		{"hop_ckpts", 1024, 0, 15, substrate.WeightBandHopReady},
		{"crucible_compact", 12 * 1024 * 1024, 0, 0, substrate.WeightBandCrucibleHeavy},
		{"crucible_full", 1024, 28 * 1024 * 1024, 0, substrate.WeightBandCrucibleHeavy},
		{"crucible_ckpts", 1024, 0, 20, substrate.WeightBandCrucibleHeavy},
	}
	for _, tc := range cases {
		if got := substrate.ClassifySessionWeight(tc.compact, tc.full, tc.checkpoints); got != tc.want {
			t.Fatalf("[SEC 4] ClassifySessionWeight(%s) = %q, want %q", tc.name, got, tc.want)
		}
	}

	brain := t.TempDir()
	now := time.Now()
	u1, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "content": "start"})
	ckpt, _ := json.Marshal(map[string]any{"step_index": 1, "type": "CHECKPOINT", "content": "compacted"})
	p1, _ := json.Marshal(map[string]any{"step_index": 2, "type": "PLANNER_RESPONSE", "content": "done", "output_tokens": 42})

	compactPath := common.WriteFakeTranscript(t, brain, "sess-ckpt", []string{string(u1), string(ckpt), string(p1)}, now)
	fullPath := filepath.Join(filepath.Dir(compactPath), "transcript_full.jsonl")
	if err := os.WriteFile(fullPath, []byte(string(u1)+"\n"+string(ckpt)+"\n"+string(p1)+"\n"), 0o644); err != nil {
		t.Fatalf("[SEC 4] write sibling transcript_full.jsonl failed: %v", err)
	}

	var listBuf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{BrainDir: brain, ListOnly: true}, &listBuf); err != nil {
		t.Fatalf("[SEC 4] --list-only failed: %v", err)
	}
	listOut := listBuf.String()
	if !strings.Contains(listOut, "(full ") || !strings.Contains(listOut, "| LIGHT | sess-ckpt") {
		t.Fatalf("[SEC 4] expected full bytes and weight band in --list-only:\n%s", listOut)
	}

	var statsBuf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{BrainDir: brain, SessionID: "sess-ckpt", StatsOnly: true}, &statsBuf); err != nil {
		t.Fatalf("[SEC 4] --stats failed: %v", err)
	}
	statsOut := statsBuf.String()
	for _, want := range []string{
		"SESSION_WEIGHT: compact=",
		" full=",
		"| checkpoints=1 | steps_per_turn=3.0 | band=LIGHT",
	} {
		if !strings.Contains(statsOut, want) {
			t.Fatalf("[SEC 4] expected %q in checkpoint stats output:\n%s", want, statsOut)
		}
	}
}

func TestTailUnit_Sec4_DualBrainIDEAndCLIDiscoveryAndResolve(t *testing.T) {
	ideBrain := t.TempDir()
	cliBrain := t.TempDir()
	now := time.Now()

	ideU, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "created_at": "2026-12-01T10:00:00Z", "content": "ide prompt"})
	ideA, _ := json.Marshal(map[string]any{"step_index": 1, "type": "PLANNER_RESPONSE", "created_at": "2026-12-01T10:00:05Z", "content": "ide reply", "output_tokens": 120})
	cliU, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "created_at": "2026-12-01T14:00:00Z", "content": "cli prompt"})
	cliA, _ := json.Marshal(map[string]any{"step_index": 1, "type": "PLANNER_RESPONSE", "created_at": "2026-12-01T14:00:05Z", "content": "cli reply", "output_tokens": 240})

	common.WriteFakeTranscript(t, ideBrain, "ide-sess", []string{string(ideU), string(ideA)}, now.Add(-2*time.Hour))
	common.WriteFakeTranscript(t, cliBrain, "cli-sess", []string{string(cliU), string(cliA)}, now.Add(-10*time.Minute))
	common.WriteFakeTranscript(t, ideBrain, "cur-ide", []string{string(ideU)}, now)

	var listBuf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{
		BrainDir:    ideBrain,
		CLIBrainDir: cliBrain,
		ExcludeID:   "cur-ide",
		ListOnly:    true,
	}, &listBuf); err != nil {
		t.Fatalf("[SEC 4] dual-brain --list-only failed: %v", err)
	}
	listOut := listBuf.String()
	idxCLI := strings.Index(listOut, "[CLI]")
	idxIDE := strings.Index(listOut, "[IDE]")
	if idxCLI == -1 || idxIDE == -1 || idxCLI > idxIDE || strings.Contains(listOut, "cur-ide") {
		t.Fatalf("[SEC 4] unexpected dual-brain ordering/tags:\n%s", listOut)
	}

	var tailBuf bytes.Buffer
	if err := substrate.RunTail(substrate.TailOptions{
		BrainDir:    ideBrain,
		CLIBrainDir: cliBrain,
		ExcludeID:   "cur-ide",
		Pairs:       1,
	}, &tailBuf); err != nil {
		t.Fatalf("[SEC 4] dual-brain tail failed: %v", err)
	}
	if !strings.Contains(tailBuf.String(), "SESSION_ID: cli-sess") || !strings.Contains(tailBuf.String(), "SURFACE: CLI") {
		t.Fatalf("[SEC 4] expected CLI session tail excerpt:\n%s", tailBuf.String())
	}

	for sid, wantSurface := range map[string]string{"cli-sess": "SURFACE: CLI", "ide-sess": "SURFACE: IDE"} {
		var statsBuf bytes.Buffer
		if err := substrate.RunTail(substrate.TailOptions{
			BrainDir:    ideBrain,
			CLIBrainDir: cliBrain,
			SessionID:   sid,
			StatsOnly:   true,
		}, &statsBuf); err != nil {
			t.Fatalf("[SEC 4] dual-brain stats %s failed: %v", sid, err)
		}
		if !strings.Contains(statsBuf.String(), wantSurface) {
			t.Fatalf("[SEC 4] expected %q for %s:\n%s", wantSurface, sid, statsBuf.String())
		}
	}
}

func TestTailUnit_Sec4_StepsSummaryBoundedAndCLIDispatch(t *testing.T) {
	brain := t.TempDir()
	now := time.Now()
	s0, _ := json.Marshal(map[string]any{"step_index": 0, "type": "USER_INPUT", "created_at": "2026-12-12T01:00:00Z", "content": "start task"})
	s1, _ := json.Marshal(map[string]any{"step_index": 1, "type": "TOOL_CALL", "created_at": "2026-12-12T01:00:01Z", "content": "read_file alpha"})
	s2, _ := json.Marshal(map[string]any{"step_index": 2, "type": "PLANNER_RESPONSE", "created_at": "2026-12-12T01:00:02Z", "content": "all done"})
	common.WriteFakeTranscript(t, brain, "subagent-1", []string{string(s0), string(s1), string(s2)}, now)

	var out, errBuf bytes.Buffer
	code := substrate.RunCLI([]string{"tail", "--brain-dir", brain, "--session", "subagent-1", "--steps", "--limit", "2"}, &out, &errBuf)
	if code != substrate.ExitOK {
		t.Fatalf("[SEC 4] tail --steps failed code=%d err=%s", code, errBuf.String())
	}
	txt := out.String()
	for _, want := range []string{"=== TRANSCRIPT STEPS TAIL ===", "SESSION_ID: subagent-1", "TOTAL_STEPS: 3 | SHOWN: 2", "TOOL_CALL", "read_file alpha", "all done"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("[SEC 4] missing %q in tail --steps output:\n%s", want, txt)
		}
	}
	if strings.Contains(txt, "start task") {
		t.Fatalf("[SEC 4] expected --limit 2 to drop step 0, got:\n%s", txt)
	}
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// =============================================================================

func TestTailUnit_Block4_SuiteSummaryAudit(t *testing.T) {
	t.Logf("%s: >64KB JSONL streaming, UTF-8 rune truncation & caps verified.", tailUnitSuiteName)
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// =============================================================================
// End of tests/unit/substrate/tail_test.go

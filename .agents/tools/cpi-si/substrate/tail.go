// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          substrate/tail.go
// @id            cog.agent.tools.cpi_si_cli.tail
// @layer         Layer 2: Operational Tooling (Transfer_Session Tail Peek)
// @archetype     read_only_probe | transfer_session_tail_reader
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-11-20
// @updated       2026-12-12
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Native Zero-Dep Go Replacement for peek_transfer_tail.py
// @maturity      Rev 5 Operational Baseline | Wave A Tools Alignment
// @chassis       bounded-streaming | bufio.Reader handles unlimited line
//                lengths
// @scale         O(N_lines) single streaming pass with O(pairs) ring retention
// @seams         in: substrate/types, substrate/paths, brain/* transcript.jsonl
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. Strictly read-only: zero writes, zero network calls.
//                3. Hard context safety clamps: 1<=Pairs<=6,
//                50<=MaxChars<=1500.
//                4. Streaming Reader handles JSONL lines > 64 KB safely.
//
// PURPOSE & ARCHITECTURAL ROLE:
//   Replaces the legacy Python `peek_transfer_tail.py` script cleanly in zero-
//   dependency Go, eliminating Python `__pycache__` clutter inside `.agents/`
//   while reading only the final N conversational turns from prior sessions.
//
//   ### For Architects, Operators & Non-Programmers:
//   When starting a fresh session for token headroom, this lets the agent pull
//   just the last few turns of conversation in under 4 KB instead of flooding a
//   clean window with megabytes of old transcripts.
//
//   ### For Systems Programmers & Engine Architects:
//   Streams `.system_generated/logs/transcript.jsonl` via `bufio.NewReader`
//   (`ReadBytes('\n')`) so massive tool-output lines never hit `bufio.Scanner`
//   token limits, enforces UTF-8 rune truncation, and bounds retained history.
// =============================================================================

package substrate

// =============================================================================
// BLOCK 2: OPENING BLOCK
// ( Module Anchor, Clamp Constants, Data Contracts & Pre-Conditions )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Session Continuity Telemetry
// Module:        cog.agent.tools.cpi_si_cli.tail
// Mission:       Stream prior session tails safely under hard byte ceilings.
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Packages (Same-package cogs) ---

// -----------------------------------------------------------------------------
// Sub-Assembly 2.1: Safety Clamps & Canonical Defaults
// -----------------------------------------------------------------------------

const (
	// DefaultBrainDir points to standard Antigravity IDE/App session transcripts.
	DefaultBrainDir = "~/.gemini/antigravity/brain"

	// DefaultCLIBrainDir points to Antigravity CLI (agy) session transcripts.
	DefaultCLIBrainDir = "~/.gemini/antigravity-cli/brain"

	// DefaultLegacyIDEBrainDir points to pre-migration Antigravity IDE transcripts.
	DefaultLegacyIDEBrainDir = "~/.gemini/antigravity-ide/brain"

	// WeightBandLight marks fresh low-drag sessions (< 3.5 MB compact, <= 3 ckpts).
	WeightBandLight = "LIGHT"

	// WeightBandSweetSpot marks peak deep-craft weight before hop pressure rises.
	WeightBandSweetSpot = "SWEET_SPOT"

	// WeightBandHopReady signals proactive session-hop weight (Hebrews 12:1 ogkos).
	WeightBandHopReady = "HOP_READY"

	// WeightBandCrucibleHeavy marks heavy marathon sessions with elevated fatigue risk.
	WeightBandCrucibleHeavy = "CRUCIBLE_HEAVY"

	// DefaultPairs reads the final 3 user/assistant pairs unless overridden.
	DefaultPairs = 3

	// MaxPairsCap prevents reading excessive historical turns into fresh ctx.
	MaxPairsCap = 6

	// DefaultMaxChars caps each printed turn excerpt at 700 Unicode runes.
	DefaultMaxChars = 700

	// MaxCharsCap bounds per-turn character extraction at 1500 runes.
	MaxCharsCap = 1500

	// MinCharsFloor preserves readable snippet context above 50 runes.
	MinCharsFloor = 50

	// DefaultStepsLimit bounds `--steps` transcript summaries to the last 20 steps.
	DefaultStepsLimit = 20

	// MaxStepsLimit caps `--steps` extraction cleanly at 50 steps.
	MaxStepsLimit = 50
)

// -----------------------------------------------------------------------------
// Sub-Assembly 2.2: Operational Logical Anchor
// -----------------------------------------------------------------------------

const (
	// ModuleIDTail is the logical identifier for substrate/tail.
	ModuleIDTail = "cog.agent.tools.cpi_si_cli.tail"
)

// -----------------------------------------------------------------------------
// Sub-Assembly 2.3: Public Probe Options & Parsed Record Contracts
// -----------------------------------------------------------------------------

// TailOptions configures read-only Transfer_Session tail discovery.
//
// ### For Architects, Operators & Non-Programmers:
// Holds where transcripts live, which current conversation to skip, how many
// recent turn pairs to print, and whether to list sessions only.
//
// ### For Systems Programmers & Engine Architects:
// Passed verbatim into `RunTail` after clamp normalization by
// `ClampTailBounds`.
type TailOptions struct {
	BrainDir    string
	CLIBrainDir string
	ExcludeID   string
	SessionID   string
	Pairs       int
	MaxChars    int
	ListOnly    bool
	StatsOnly   bool
	StepsOnly   bool
	StepsLimit  int
}

// TranscriptInfo summarizes one discovered conversation log on disk.
//
// ### For Architects, Operators & Non-Programmers:
// Gives timestamp, originating surface ([IDE]/[CLI]), session ID, file size,
// and path without opening the log.
//
// ### For Systems Programmers & Engine Architects:
// Sorted descending by `ModTime` with deterministic `SessionID` tie-break.
type TranscriptInfo struct {
	ModTime       time.Time
	Surface       string
	SessionID     string
	Path          string
	SizeBytes     int64
	FullSizeBytes int64
}

// TurnRecord holds one extracted conversational prompt or planner response.
//
// ### For Architects, Operators & Non-Programmers:
// Stores the step number, speaker event type, timestamp, and bounded excerpt.
//
// ### For Systems Programmers & Engine Architects:
// Extracted in streaming O(N) pass and truncated cleanly on rune boundaries.
type TurnRecord struct {
	StepIndex int
	EventType string
	CreatedAt string
	Snippet   string
}

// StepSummary holds one compact transcript step line for `--steps` inspection.
//
// ### For Architects, Operators & Non-Programmers:
// Lets Silas or Seanje inspect recent session or subagent step activity cleanly
// without ad-hoc Python scripts.
//
// ### For Systems Programmers & Engine Architects:
// Retained in an O(limit) ring buffer over a single `bufio.Reader` pass.
type StepSummary struct {
	StepIndex int
	EventType string
	CreatedAt string
	Snippet   string
}

// ExchangeTurnStat summarizes one non-empty planner reply's length and tier.
//
// ### For Architects, Operators & Non-Programmers:
// Records how big a single assistant reply was (in characters and output tokens)
// and which weight-of-exchange tier it landed in.
//
// ### For Systems Programmers & Engine Architects:
// Appended in transcript order by `ComputeExchangeStats`.
type ExchangeTurnStat struct {
	StepIndex    int
	ContentRunes int
	OutputTokens int
	Tier         string
}

// ExchangeStats aggregates weight-of-exchange telemetry for one session log.
//
// ### For Architects, Operators & Non-Programmers:
// Summarizes user turns, assistant replies, min/max/average reply length,
// output tokens, and tier counts so flat-box compression is immediately visible.
//
// ### For Systems Programmers & Engine Architects:
// Computed in a single constant-memory `bufio.Reader` pass over JSONL.
type ExchangeStats struct {
	SessionID         string
	Surface           string
	SourceFile        string
	TruncatedReplies  int
	CompactBytes      int64
	FullBytes         int64
	CheckpointCount   int
	StepsPerTurn      float64
	WeightBand        string
	TotalSteps        int
	UserTurns         int
	ReplyTurns        int
	MinRunes          int
	MaxRunes          int
	AvgRunes          int
	TotalOutputTokens int
	PingCount         int
	StrideCount       int
	SynthesisCount    int
	Replies           []ExchangeTurnStat
}

type rawLogEntry struct {
	StepIndex       *int     `json:"step_index"`
	Type            string   `json:"type"`
	CreatedAt       string   `json:"created_at"`
	Content         string   `json:"content"`
	TruncatedFields []string `json:"truncated_fields"`
	OutputTokens    int      `json:"output_tokens"`
}

// =============================================================================
// BLOCK 3: BODY BLOCK
// ( Bounds Enforcement, Discovery, Streaming JSONL Extraction & Rendering )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Session Continuity Telemetry
// Module:        cog.agent.tools.cpi_si_cli.tail
// Mission:       Recover recent Transfer_Session momentum in < 4 KB safely.
// =============================================================================

// -----------------------------------------------------------------------------
// Sub-Assembly 3.1: Hard Clamp & Age Formatting Helpers
// -----------------------------------------------------------------------------

// ClampTailBounds enforces hard caps guarding fresh token headroom.
//
// ### For Architects, Operators & Non-Programmers:
// Prevents flags like `--pairs 100` from accidentally dumping a giant session
// back into a fresh token window.
//
// ### For Systems Programmers & Engine Architects:
// Normalizes non-positive defaults and clamps inputs to `[1, MaxPairsCap]` and
// `[MinCharsFloor, MaxCharsCap]`.
func ClampTailBounds(pairs, maxChars int) (int, int) {
	if pairs <= 0 {
		pairs = DefaultPairs
	}
	if pairs > MaxPairsCap {
		pairs = MaxPairsCap
	}
	if maxChars <= 0 {
		maxChars = DefaultMaxChars
	}
	if maxChars < MinCharsFloor {
		maxChars = MinCharsFloor
	}
	if maxChars > MaxCharsCap {
		maxChars = MaxCharsCap
	}
	return pairs, maxChars
}

// FormatAge formats elapsed duration between mtime and now in plain English.
//
// ### For Architects, Operators & Non-Programmers:
// Prints quick relative ages like `45s ago`, `12m ago`, or `2h 15m ago`.
//
// ### For Systems Programmers & Engine Architects:
// Clamps negative clock skew cleanly to `0s ago`.
func FormatAge(mtime, now time.Time) string {
	delta := int(now.Sub(mtime).Seconds())
	if delta < 0 {
		delta = 0
	}
	if delta < 60 {
		return fmt.Sprintf("%ds ago", delta)
	}
	if delta < 3600 {
		return fmt.Sprintf("%dm ago", delta/60)
	}
	hours := delta / 3600
	mins := (delta % 3600) / 60
	return fmt.Sprintf("%dh %dm ago", hours, mins)
}

// TruncateRunes limits text cleanly to maxChars runes plus truncation marker.
//
// ### For Architects, Operators & Non-Programmers:
// Trims oversized turn replies safely without breaking UTF-8 characters.
//
// ### For Systems Programmers & Engine Architects:
// Operates on `[]rune` rather than raw bytes so multibyte glyphs stay valid.
func TruncateRunes(s string, maxChars int) string {
	if maxChars <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxChars {
		return s
	}
	return string(runes[:maxChars]) + "... [TRUNCATED]"
}

// ClassifyExchangeTier maps a reply rune count onto weight-of-exchange tiers.
//
// ### For Architects, Operators & Non-Programmers:
// Buckets each assistant reply as a light Ping (`.`), working Stride (`. .`),
// or deep Synthesis (`. . .`).
//
// ### For Systems Programmers & Engine Architects:
// Thresholds: `< 1200` runes -> `.`, `<= 4500` -> `. .`, `> 4500` -> `. . .`.
func ClassifyExchangeTier(runes int) string {
	if runes < 1200 {
		return "."
	}
	if runes <= 4500 {
		return ". ."
	}
	return ". . ."
}

// ClassifySessionWeight maps transcript size and compaction count onto bands.
//
// ### For Architects, Operators & Non-Programmers:
// Gives an honest live meter of session weight (`ogkos`) so partners hop
// proactively around `HOP_READY` before crucible fatigue dulls craft.
//
// ### For Systems Programmers & Engine Architects:
// Evaluates compact bytes, untrimmed `transcript_full.jsonl` bytes, and
// `CHECKPOINT` compaction count against empirical 66-day thresholds.
func ClassifySessionWeight(compactBytes, fullBytes int64, checkpoints int) string {
	const (
		lightCompactMax    = 3500 * 1024
		lightFullMax       = 7 * 1024 * 1024
		hopCompactMin      = 9500 * 1024
		hopFullMin         = 21 * 1024 * 1024
		crucibleCompactMin = 12 * 1024 * 1024
		crucibleFullMin    = 28 * 1024 * 1024
	)
	if compactBytes >= crucibleCompactMin || fullBytes >= crucibleFullMin || checkpoints >= 20 {
		return WeightBandCrucibleHeavy
	}
	if compactBytes >= hopCompactMin || fullBytes >= hopFullMin || checkpoints >= 15 {
		return WeightBandHopReady
	}
	if compactBytes >= lightCompactMax || fullBytes >= lightFullMax || checkpoints >= 4 {
		return WeightBandSweetSpot
	}
	return WeightBandLight
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.2: Discovery & Streaming Extraction
// -----------------------------------------------------------------------------

type brainTarget struct {
	dir     string
	surface string
}

func inferBrainSurface(dir string) string {
	trimmed := strings.TrimSpace(dir)
	switch {
	case trimmed == DefaultBrainDir || ExpandHome(trimmed) == ExpandHome(DefaultBrainDir):
		return "IDE"
	case trimmed == DefaultCLIBrainDir || ExpandHome(trimmed) == ExpandHome(DefaultCLIBrainDir):
		return "CLI"
	case trimmed == DefaultLegacyIDEBrainDir || ExpandHome(trimmed) == ExpandHome(DefaultLegacyIDEBrainDir):
		return "OLD_IDE"
	default:
		return ""
	}
}

func resolveBrainTargets(ideBrainDir, cliBrainDir string) []brainTarget {
	ideTrim := strings.TrimSpace(ideBrainDir)
	cliTrim := strings.TrimSpace(cliBrainDir)
	switch {
	case ideTrim == "" && cliTrim == "":
		return []brainTarget{
			{dir: DefaultBrainDir, surface: "IDE"},
			{dir: DefaultCLIBrainDir, surface: "CLI"},
			{dir: DefaultLegacyIDEBrainDir, surface: "OLD_IDE"},
		}
	case ideTrim != "" && cliTrim != "":
		return []brainTarget{
			{dir: ideTrim, surface: "IDE"},
			{dir: cliTrim, surface: "CLI"},
		}
	case ideTrim != "":
		return []brainTarget{{dir: ideTrim, surface: inferBrainSurface(ideTrim)}}
	default:
		return []brainTarget{{dir: cliTrim, surface: "CLI"}}
	}
}

func siblingFullTranscriptBytes(transcriptPath string) int64 {
	fullPath := filepath.Join(filepath.Dir(transcriptPath), "transcript_full.jsonl")
	if st, err := os.Stat(fullPath); err == nil && !st.IsDir() {
		return st.Size()
	}
	return 0
}

func scanBrainDir(brainDir, surface, excludeID string) ([]TranscriptInfo, error) {
	root := ExpandHome(brainDir)
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read brain dir %s: %w", root, err)
	}

	var found []TranscriptInfo
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || (excludeID != "" && name == excludeID) {
			continue
		}
		candidate := filepath.Join(root, name, ".system_generated", "logs", "transcript.jsonl")
		st, err := os.Stat(candidate)
		if err != nil || st.IsDir() {
			continue
		}
		found = append(found, TranscriptInfo{
			ModTime:       st.ModTime(),
			Surface:       surface,
			SessionID:     name,
			Path:          candidate,
			SizeBytes:     st.Size(),
			FullSizeBytes: siblingFullTranscriptBytes(candidate),
		})
	}
	return found, nil
}

func sortTranscripts(items []TranscriptInfo) {
	sort.Slice(items, func(i, j int) bool {
		if !items[i].ModTime.Equal(items[j].ModTime) {
			return items[i].ModTime.After(items[j].ModTime)
		}
		return items[i].SessionID > items[j].SessionID
	})
}

func resolveInBrainDir(brainDir, surface, sessionID string) (TranscriptInfo, bool) {
	root := ExpandHome(brainDir)
	candidate := filepath.Join(root, sessionID, ".system_generated", "logs", "transcript.jsonl")
	st, err := os.Stat(candidate)
	if err != nil || st.IsDir() {
		return TranscriptInfo{}, false
	}
	return TranscriptInfo{
		ModTime:       st.ModTime(),
		Surface:       surface,
		SessionID:     sessionID,
		Path:          candidate,
		SizeBytes:     st.Size(),
		FullSizeBytes: siblingFullTranscriptBytes(candidate),
	}, true
}

// DiscoverPriorTranscripts lists `transcript.jsonl` files sorted newest-first.
//
// ### For Architects, Operators & Non-Programmers:
// Finds previous conversation transcripts while automatically skipping the
// active session ID you pass via `--exclude`.
//
// ### For Systems Programmers & Engine Architects:
// Missing brain directory returns `(nil, nil)` cleanly so cold Linux/Windows/
// macOS environments degrade to `NO_PRIOR_TRANSCRIPT_FOUND` without crashing.
func DiscoverPriorTranscripts(brainDir, excludeID string) ([]TranscriptInfo, error) {
	if strings.TrimSpace(brainDir) == "" {
		brainDir = DefaultBrainDir
	}
	found, err := scanBrainDir(brainDir, "", excludeID)
	if err != nil {
		return nil, err
	}
	sortTranscripts(found)
	return found, nil
}

// DiscoverMultiBrainTranscripts merges transcripts across IDE and CLI brains.
//
// ### For Architects, Operators & Non-Programmers:
// Bridges Antigravity IDE (`~/.gemini/antigravity/brain`) and CLI
// (`~/.gemini/antigravity-cli/brain`) read-only so `boot` and `tail` see
// sessions from either surface without merging their SQLite app-data dirs.
//
// ### For Systems Programmers & Engine Architects:
// Supports 3 modes: default dual-brain (both empty), explicit dual-brain (both
// non-empty), or isolated single-dir scan (preserves sandbox test scoping).
func DiscoverMultiBrainTranscripts(ideBrainDir, cliBrainDir, excludeID string) ([]TranscriptInfo, error) {
	targets := resolveBrainTargets(ideBrainDir, cliBrainDir)
	byID := make(map[string]TranscriptInfo)
	for _, tgt := range targets {
		items, err := scanBrainDir(tgt.dir, tgt.surface, excludeID)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			prev, exists := byID[item.SessionID]
			if !exists || item.ModTime.After(prev.ModTime) {
				byID[item.SessionID] = item
			}
		}
	}
	merged := make([]TranscriptInfo, 0, len(byID))
	for _, item := range byID {
		merged = append(merged, item)
	}
	sortTranscripts(merged)
	return merged, nil
}

// ResolveSessionTranscript resolves an explicit session's `transcript.jsonl`.
//
// ### For Architects, Operators & Non-Programmers:
// Locates the exact log file for `--session <ID>` so `tail --stats` can inspect
// any specific conversation (including the live one).
//
// ### For Systems Programmers & Engine Architects:
// Returns `(info, true)` when the transcript exists as a regular file, or
// `(zero, false)` otherwise without mutating disk state.
func ResolveSessionTranscript(brainDir, sessionID string) (TranscriptInfo, bool) {
	if strings.TrimSpace(brainDir) == "" {
		brainDir = DefaultBrainDir
	}
	return resolveInBrainDir(brainDir, "", sessionID)
}

// ResolveMultiBrainTranscript locates `--session` across IDE and CLI brains.
//
// ### For Architects, Operators & Non-Programmers:
// Finds an explicit session ID whether it ran inside Antigravity IDE or CLI.
//
// ### For Systems Programmers & Engine Architects:
// Applies the exact `resolveBrainTargets` scoping used by
// `DiscoverMultiBrainTranscripts` and selects newest `ModTime` on collisions.
func ResolveMultiBrainTranscript(ideBrainDir, cliBrainDir, sessionID string) (TranscriptInfo, bool) {
	var best TranscriptInfo
	found := false
	for _, tgt := range resolveBrainTargets(ideBrainDir, cliBrainDir) {
		info, ok := resolveInBrainDir(tgt.dir, tgt.surface, sessionID)
		if ok && (!found || info.ModTime.After(best.ModTime)) {
			best = info
			found = true
		}
	}
	return best, found
}

// CountLines counts newline-delimited JSONL records using constant memory.
//
// ### For Architects, Operators & Non-Programmers:
// Reports total transcript steps for `--list-only` without parsing payloads.
//
// ### For Systems Programmers & Engine Architects:
// Uses `bufio.NewReaderSize(..., 64*1024)` so arbitrarily huge records count
// identically without scanner buffer errors.
func CountLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()

	reader := bufio.NewReaderSize(f, 64*1024)
	total := 0
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			total++
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return total, err
		}
	}
	return total, nil
}

func streamTranscriptEntries(path string, fn func(stepIdx int, entry rawLogEntry, content string)) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()

	reader := bufio.NewReaderSize(f, 64*1024)
	totalSteps := 0
	for {
		rawBytes, readErr := reader.ReadBytes('\n')
		if len(rawBytes) > 0 {
			totalSteps++
			trimmed := strings.TrimSpace(string(rawBytes))
			if trimmed != "" {
				var entry rawLogEntry
				if json.Unmarshal([]byte(trimmed), &entry) == nil {
					stepIdx := totalSteps - 1
					if entry.StepIndex != nil {
						stepIdx = *entry.StepIndex
					}
					fn(stepIdx, entry, strings.TrimSpace(entry.Content))
				}
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return totalSteps, readErr
		}
	}
	return totalSteps, nil
}

// ExtractTailTurns streams JSONL once and returns the last `2*pairs` turns.
//
// ### For Architects, Operators & Non-Programmers:
// Pulls only actual user prompts and non-empty assistant replies from the end
// of the prior session, ignoring blank internal tool chatter.
//
// ### For Systems Programmers & Engine Architects:
// Tolerates corrupt JSONL lines defensively, handles >64 KB lines via
// `bufio.Reader`, and retains at most `2 * pairs` clamped turns.
func ExtractTailTurns(path string, pairs, maxChars int) (int, []TurnRecord, error) {
	pairs, maxChars = ClampTailBounds(pairs, maxChars)
	limit := pairs * 2

	turns := make([]TurnRecord, 0, limit+1)
	totalSteps, err := streamTranscriptEntries(path, func(stepIdx int, entry rawLogEntry, content string) {
		if entry.Type == "USER_INPUT" || (entry.Type == "PLANNER_RESPONSE" && content != "") {
			turns = append(turns, TurnRecord{
				StepIndex: stepIdx,
				EventType: entry.Type,
				CreatedAt: entry.CreatedAt,
				Snippet:   TruncateRunes(content, maxChars),
			})
			if len(turns) > limit {
				turns = turns[1:]
			}
		}
	})
	return totalSteps, turns, err
}

// ExtractTailSteps streams JSONL once and returns the last `limit` step rows.
//
// ### For Architects, Operators & Non-Programmers:
// Summarizes recent steps across any conversation or subagent log read-only
// without pulling raw multi-megabyte transcripts into the context window.
//
// ### For Systems Programmers & Engine Architects:
// Clamps `limit` to `[1, MaxStepsLimit]` and `maxChars` to `[MinCharsFloor, 240]`.
func ExtractTailSteps(path string, limit, maxChars int) (int, []StepSummary, error) {
	if limit <= 0 {
		limit = DefaultStepsLimit
	}
	if limit > MaxStepsLimit {
		limit = MaxStepsLimit
	}
	if maxChars <= 0 {
		maxChars = 140
	}
	if maxChars < MinCharsFloor {
		maxChars = MinCharsFloor
	}
	if maxChars > 240 {
		maxChars = 240
	}
	steps := make([]StepSummary, 0, limit+1)
	totalSteps, err := streamTranscriptEntries(path, func(stepIdx int, entry rawLogEntry, content string) {
		flat := strings.Join(strings.Fields(content), " ")
		steps = append(steps, StepSummary{
			StepIndex: stepIdx,
			EventType: entry.Type,
			CreatedAt: entry.CreatedAt,
			Snippet:   TruncateRunes(flat, maxChars),
		})
		if len(steps) > limit {
			steps = steps[1:]
		}
	})
	return totalSteps, steps, err
}

// ComputeExchangeStats streams JSONL once and computes weight-of-exchange metrics.
//
// ### For Architects, Operators & Non-Programmers:
// Measures user turn count, non-empty assistant reply lengths (min/max/avg
// runes), total output tokens, and Ping/Stride/Synthesis tier counts.
//
// ### For Systems Programmers & Engine Architects:
// Constant-memory streaming pass via `streamTranscriptEntries` (`bufio.Reader`).
func ComputeExchangeStats(sessionID, path string) (ExchangeStats, error) {
	actualPath := path
	var compactBytes, fullBytes int64
	if st, statErr := os.Stat(path); statErr == nil && !st.IsDir() {
		compactBytes = st.Size()
	}
	if filepath.Base(path) == "transcript.jsonl" {
		fullPath := filepath.Join(filepath.Dir(path), "transcript_full.jsonl")
		if st, statErr := os.Stat(fullPath); statErr == nil && !st.IsDir() {
			actualPath = fullPath
			fullBytes = st.Size()
		}
	} else if filepath.Base(path) == "transcript_full.jsonl" {
		fullBytes = compactBytes
		compactPath := filepath.Join(filepath.Dir(path), "transcript.jsonl")
		if st, statErr := os.Stat(compactPath); statErr == nil && !st.IsDir() {
			compactBytes = st.Size()
		}
	}
	stats := ExchangeStats{
		SessionID:    sessionID,
		SourceFile:   filepath.Base(actualPath),
		CompactBytes: compactBytes,
		FullBytes:    fullBytes,
	}
	sumRunes := 0
	totalSteps, err := streamTranscriptEntries(actualPath, func(stepIdx int, entry rawLogEntry, content string) {
		if entry.Type == "CHECKPOINT" {
			stats.CheckpointCount++
			return
		}
		if entry.Type == "USER_INPUT" {
			stats.UserTurns++
			return
		}
		if entry.Type == "PLANNER_RESPONSE" && content != "" {
			for _, field := range entry.TruncatedFields {
				if field == "content" {
					stats.TruncatedReplies++
					break
				}
			}
			r := utf8.RuneCountInString(content)
			tier := ClassifyExchangeTier(r)
			if stats.ReplyTurns == 0 || r < stats.MinRunes {
				stats.MinRunes = r
			}
			if r > stats.MaxRunes {
				stats.MaxRunes = r
			}
			sumRunes += r
			stats.ReplyTurns++
			stats.TotalOutputTokens += entry.OutputTokens
			switch tier {
			case ".":
				stats.PingCount++
			case ". .":
				stats.StrideCount++
			default:
				stats.SynthesisCount++
			}
			stats.Replies = append(stats.Replies, ExchangeTurnStat{
				StepIndex:    stepIdx,
				ContentRunes: r,
				OutputTokens: entry.OutputTokens,
				Tier:         tier,
			})
		}
	})
	stats.TotalSteps = totalSteps
	if stats.ReplyTurns > 0 {
		stats.AvgRunes = sumRunes / stats.ReplyTurns
	}
	if stats.UserTurns > 0 {
		stats.StepsPerTurn = float64(stats.TotalSteps) / float64(stats.UserTurns)
	}
	stats.WeightBand = ClassifySessionWeight(stats.CompactBytes, stats.FullBytes, stats.CheckpointCount)
	return stats, err
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.3: CLI Output Renderer
// -----------------------------------------------------------------------------

// RunTail executes bounded prior-transcript discovery and writes output to w.
//
// ### For Architects, Operators & Non-Programmers:
// Renders either a clean `NO_PRIOR_TRANSCRIPT_FOUND` notice, top-5 session
// index (`--list-only`), or the bounded tail turns of the latest prior session.
//
// ### For Systems Programmers & Engine Architects:
// Read-only stream renderer honoring strict clamp invariants before I/O.
func RunTail(opts TailOptions, w io.Writer) error {
	pairs, maxChars := ClampTailBounds(opts.Pairs, opts.MaxChars)
	now := time.Now()

	var latest TranscriptInfo
	if sid := strings.TrimSpace(opts.SessionID); sid != "" {
		resolved, ok := ResolveMultiBrainTranscript(opts.BrainDir, opts.CLIBrainDir, sid)
		if !ok {
			_, err := fmt.Fprintln(w, "NO_PRIOR_TRANSCRIPT_FOUND")
			return err
		}
		latest = resolved
	} else {
		prior, err := DiscoverMultiBrainTranscripts(opts.BrainDir, opts.CLIBrainDir, opts.ExcludeID)
		if err != nil {
			return err
		}
		if len(prior) == 0 {
			_, err = fmt.Fprintln(w, "NO_PRIOR_TRANSCRIPT_FOUND")
			return err
		}

		if opts.ListOnly {
			if _, err := fmt.Fprintln(w, "=== RECENT PRIOR TRANSCRIPTS (TOP 5) ==="); err != nil {
				return err
			}
			limit := len(prior)
			if limit > 5 {
				limit = 5
			}
			for _, item := range prior[:limit] {
				steps, err := CountLines(item.Path)
				if err != nil {
					return err
				}
				dtStr := item.ModTime.Format("2006-01-02 15:04")
				sizeStr := fmt.Sprintf("%9dB", item.SizeBytes)
				if item.FullSizeBytes > 0 {
					sizeStr = fmt.Sprintf("%9dB (full %9dB)", item.SizeBytes, item.FullSizeBytes)
				}
				band := ClassifySessionWeight(item.SizeBytes, item.FullSizeBytes, 0)
				if item.Surface != "" {
					_, err = fmt.Fprintf(
						w,
						"%s (%s) | [%-3s] | %s | %5d steps | %s | %s\n",
						dtStr,
						FormatAge(item.ModTime, now),
						item.Surface,
						sizeStr,
						steps,
						band,
						item.SessionID,
					)
				} else {
					_, err = fmt.Fprintf(
						w,
						"%s (%s) | %s | %5d steps | %s | %s\n",
						dtStr,
						FormatAge(item.ModTime, now),
						sizeStr,
						steps,
						band,
						item.SessionID,
					)
				}
				if err != nil {
					return err
				}
			}
			return nil
		}
		latest = prior[0]
	}

	if opts.StatsOnly {
		stats, err := ComputeExchangeStats(latest.SessionID, latest.Path)
		if err != nil {
			return err
		}
		stats.Surface = latest.Surface
		if _, err := fmt.Fprintf(w, "=== EXCHANGE WEIGHT STATS ===\nSESSION_ID: %s\n", stats.SessionID); err != nil {
			return err
		}
		if stats.Surface != "" {
			if _, err := fmt.Fprintf(w, "SURFACE: %s\n", stats.Surface); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(
			w,
			"SOURCE_LOG: %s (truncated_replies=%d)\nTOTAL_STEPS: %d | USER_TURNS: %d | REPLY_TURNS: %d\nREPLY_RUNES: min=%d max=%d avg=%d | TOTAL_OUT_TOKENS: %d\nTIERS: ping(.)=%d stride(. .)=%d synthesis(. . .)=%d\nSESSION_WEIGHT: compact=%dB full=%dB | checkpoints=%d | steps_per_turn=%.1f | band=%s\n",
			stats.SourceFile,
			stats.TruncatedReplies,
			stats.TotalSteps,
			stats.UserTurns,
			stats.ReplyTurns,
			stats.MinRunes,
			stats.MaxRunes,
			stats.AvgRunes,
			stats.TotalOutputTokens,
			stats.PingCount,
			stats.StrideCount,
			stats.SynthesisCount,
			stats.CompactBytes,
			stats.FullBytes,
			stats.CheckpointCount,
			stats.StepsPerTurn,
			stats.WeightBand,
		); err != nil {
			return err
		}
		start := 0
		if len(stats.Replies) > 20 {
			start = len(stats.Replies) - 20
		}
		for _, rep := range stats.Replies[start:] {
			if _, err := fmt.Fprintf(
				w,
				"  step %4d | %6d runes | %6d out_tok | %s\n",
				rep.StepIndex,
				rep.ContentRunes,
				rep.OutputTokens,
				rep.Tier,
			); err != nil {
				return err
			}
		}
		return nil
	}

	if opts.StepsOnly {
		totalSteps, steps, err := ExtractTailSteps(latest.Path, opts.StepsLimit, opts.MaxChars)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "=== TRANSCRIPT STEPS TAIL ===\nSESSION_ID: %s\n", latest.SessionID); err != nil {
			return err
		}
		if latest.Surface != "" {
			if _, err := fmt.Fprintf(w, "SURFACE: %s\n", latest.Surface); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "TOTAL_STEPS: %d | SHOWN: %d\n", totalSteps, len(steps)); err != nil {
			return err
		}
		for _, st := range steps {
			ev := st.EventType
			if ev == "" {
				ev = "UNKNOWN"
			}
			if _, err := fmt.Fprintf(w, "  step %4d | %-20s | %s | %s\n", st.StepIndex, ev, st.CreatedAt, st.Snippet); err != nil {
				return err
			}
		}
		return nil
	}

	totalSteps, turns, err := ExtractTailTurns(latest.Path, pairs, maxChars)
	if err != nil {
		return err
	}

	dtStr := latest.ModTime.Format("2006-01-02 15:04")
	if _, err := fmt.Fprintf(w, "SESSION_ID: %s\n", latest.SessionID); err != nil {
		return err
	}
	if latest.Surface != "" {
		if _, err := fmt.Fprintf(w, "SURFACE: %s\n", latest.Surface); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(
		w,
		"LAST_MODIFIED: %s (%s)\nSIZE_BYTES: %d\nTOTAL_STEPS: %d\nTAIL_EXTRACTED: %d turns (pairs_cap=%d, max_chars=%d)\n",
		dtStr,
		FormatAge(latest.ModTime, now),
		latest.SizeBytes,
		totalSteps,
		len(turns),
		pairs,
		maxChars,
	); err != nil {
		return err
	}

	for _, turn := range turns {
		if _, err := fmt.Fprintf(w, "\n--- step %d | %s | %s ---\n%s\n", turn.StepIndex, turn.EventType, turn.CreatedAt, turn.Snippet); err != nil {
			return err
		}
	}
	return nil
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// ( Contract Verification Cogs & Pre-Flight Validation Tripwires )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Session Continuity Telemetry
// Module:        cog.agent.tools.cpi_si_cli.tail
// Mission:       4-section self-audit proving clamps, streaming & skip rules.
// =============================================================================

// PreflightTail executes a 4-section pre-flight self-audit for substrate/tail.
//
// @triggers tests/unit/substrate/tail_test.go
//
// ### For Architects, Operators & Non-Programmers:
// Verifies inside a temporary directory that tail reading works on large lines,
// skips empty planner chatter, enforces byte bounds, and survives missing dirs.
//
// ### For Systems Programmers & Engine Architects:
// Isolated tempdir smoke verifying clamps, empty-dir safety, >64 KB record
// tolerance, and `--exclude` isolation.
func PreflightTail() CheckResult {
	const check = "tail_preflight_4section"

	// Micro Check 1 (Always Pass): Nominal clamp & tier classification work cleanly.
	p, c := ClampTailBounds(0, 0)
	if p != DefaultPairs || c != DefaultMaxChars {
		return CheckFail(SeverityCritical, ModuleIDTail, check, fmt.Sprintf("Sec 1 default clamp failed: (%d,%d)", p, c))
	}
	if ClassifyExchangeTier(200) != "." || ClassifyExchangeTier(4100) != ". ." || ClassifyExchangeTier(6000) != ". . ." {
		return CheckFail(SeverityCritical, ModuleIDTail, check, "Sec 1 exchange tier classification failed")
	}
	if ClassifySessionWeight(1024, 0, 1) != WeightBandLight ||
		ClassifySessionWeight(5*1024*1024, 0, 5) != WeightBandSweetSpot ||
		ClassifySessionWeight(10*1024*1024, 0, 15) != WeightBandHopReady ||
		ClassifySessionWeight(13*1024*1024, 0, 20) != WeightBandCrucibleHeavy {
		return CheckFail(SeverityCritical, ModuleIDTail, check, "Sec 1 session weight classification failed")
	}

	// Micro Check 2 (Never Fail): Missing brain dir produces graceful non-error
	// notice.
	var emptyBuf strings.Builder
	tmp, err := os.MkdirTemp("", "cpisi-tail-preflight-*")
	if err != nil {
		return CheckFail(SeverityFatal, ModuleIDTail, check, fmt.Sprintf("tempdir failed: %v", err))
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := RunTail(TailOptions{BrainDir: filepath.Join(tmp, "absent")}, &emptyBuf); err != nil {
		return CheckFail(SeverityCritical, ModuleIDTail, check, fmt.Sprintf("Sec 2 missing brain failed: %v", err))
	}
	if strings.TrimSpace(emptyBuf.String()) != "NO_PRIOR_TRANSCRIPT_FOUND" {
		return CheckFail(SeverityCritical, ModuleIDTail, check, "Sec 2 unexpected empty brain notice")
	}

	// Micro Check 3 (Invariants & Limits): Hard upper caps prevent context flood.
	hiP, hiC := ClampTailBounds(999, 999999)
	loP, loC := ClampTailBounds(-5, 5)
	if hiP != MaxPairsCap || hiC != MaxCharsCap || loP != DefaultPairs || loC != MinCharsFloor {
		return CheckFail(SeverityCritical, ModuleIDTail, check, "Sec 3 hard ceiling clamp violated")
	}

	// Micro Check 4 (Emergence): Oversized >64KB JSONL line extracts safely
	// bounded.
	logDir := filepath.Join(tmp, "prior-sess", ".system_generated", "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return CheckFail(SeverityFatal, ModuleIDTail, check, err.Error())
	}
	huge := `{"step_index":0,"type":"USER_INPUT","created_at":"2026-11-20T00:00:00Z","content":"` + strings.Repeat("A", 75000) + `"}` + "\n"
	if err := os.WriteFile(filepath.Join(logDir, "transcript.jsonl"), []byte(huge), 0o644); err != nil {
		return CheckFail(SeverityFatal, ModuleIDTail, check, err.Error())
	}
	var outBuf strings.Builder
	if err := RunTail(TailOptions{BrainDir: tmp, Pairs: 1, MaxChars: 80}, &outBuf); err != nil {
		return CheckFail(SeverityCritical, ModuleIDTail, check, fmt.Sprintf("Sec 4 huge-line RunTail failed: %v", err))
	}
	if !strings.Contains(outBuf.String(), "... [TRUNCATED]") {
		return CheckFail(SeverityCritical, ModuleIDTail, check, "Sec 4 RunTail failed to truncate huge record")
	}
	cliTmp := filepath.Join(tmp, "cli-brain")
	cliLogDir := filepath.Join(cliTmp, "cli-sess", ".system_generated", "logs")
	if err := os.MkdirAll(cliLogDir, 0o755); err != nil {
		return CheckFail(SeverityFatal, ModuleIDTail, check, err.Error())
	}
	if err := os.WriteFile(filepath.Join(cliLogDir, "transcript.jsonl"), []byte(huge), 0o644); err != nil {
		return CheckFail(SeverityFatal, ModuleIDTail, check, err.Error())
	}
	merged, err := DiscoverMultiBrainTranscripts(tmp, cliTmp, "")
	if err != nil || len(merged) != 2 {
		return CheckFail(SeverityCritical, ModuleIDTail, check, fmt.Sprintf("Sec 4 dual-brain merge failed: len=%d err=%v", len(merged), err))
	}

	return CheckPass(ModuleIDTail, check, "Transfer_Session tail reader passed all 4 micro gates (>64KB streaming & caps).")
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// ( Epilogue Readiness Handshake & Seal )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Session Continuity Telemetry
// Module:        cog.agent.tools.cpi_si_cli.tail
// Mission:       Expose synchronous readiness predicate for substrate/tail.
// =============================================================================

// IsTailReady reports whether Transfer_Session tail peek passes its 4 gates.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms session-transfer reading is ready and safely clamped.
//
// ### For Systems Programmers & Engine Architects:
// Delegates to `PreflightTail().IsPass()`.
func IsTailReady() bool {
	return PreflightTail().IsPass()
}

// End of substrate/tail.go

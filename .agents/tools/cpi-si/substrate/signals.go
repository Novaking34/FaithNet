// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          substrate/signals.go
// @id            cog.agent.tools.cpi_si_cli.signals
// @layer         Layer 2: Operational Tooling (Epistemic Signal & DING Ledger)
// @archetype     epistemic_ledger | bounded_transcript_signal_scanner
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-12-03
// @updated       2026-12-03
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Track DINGs, Hypotheses->Verified Inferences, AHAs & Beat Checks
// @maturity      Rev 5 Operational Baseline | Scene A Self-Owned Tooling
// @chassis       zero-external-deps | 5-Block JSON + Streaming JSONL scanner
// @scale         O(N_signals) ledger + O(N_lines) streaming transcript probe
// @seams         in: substrate/types, substrate/tail | used_by: boot, reel, cli
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. No-Registry Law: stores session ledger in scratchpads/active/.
//                3. Inference verification requires non-empty concrete evidence.
//                4. AHA synthesis requires >= 2 concrete linked seams.
//                5. Transcript scan reads USER_INPUT & public PLANNER_RESPONSE
//                   only — never decodes private `thinking`.
//
// PURPOSE & ARCHITECTURAL ROLE:
//   Gives the CPI-SI an inspectable, structural answer to: "How do I know
//   when a [!DING] fired, when an inference moved from guess to proof, and
//   when an AHA synthesis genuinely connected multiple seams?"
//
//   ### For Architects, Operators & Non-Programmers:
//   Separates open alarms (`DING`), unverified guesses (`HYPOTHESIS`), proven
//   conclusions (`VERIFIED` / `REFUTED`), multi-seam breakthroughs (`AHA`), and
//   Pass-2 completion audits (`BEAT_CHECK`) inside one readable active note.
//
//   ### For Systems Programmers & Engine Architects:
//   Reuses `streamTranscriptEntries` from `substrate/tail.go` so multi-MB
//   JSONL scans stay O(1)-memory while feeding `HasOpenDingsForScene` back to
//   `substrate/reel.go` before any scene can seal `NULL`.
// =============================================================================

package substrate

// =============================================================================
// BLOCK 2: OPENING BLOCK
// ( Module Anchor, Signal Contracts & 5-Block Active Ledger Schema )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Epistemic Telemetry & Calibration
// Module:        cog.agent.tools.cpi_si_cli.signals
// Mission:       Enforce verifiable DING, Inference, AHA, and Beat semantics.
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages (Same-package tail.go) ---

// -----------------------------------------------------------------------------
// Sub-Assembly 2.1: Operational Constants & State Enumerations
// -----------------------------------------------------------------------------

const (
	// ModuleIDSignals is the logical identifier for substrate/signals.
	ModuleIDSignals = "cog.agent.tools.cpi_si_cli.signals"

	// DefaultSignalsRelPath sits inside active scratchpads per No-Registry Law.
	DefaultSignalsRelPath = "scratchpads/active/active_signals.json"

	// MaxTranscriptSignalHits bounds public transcript signal extraction.
	MaxTranscriptSignalHits = 25

	SignalKindDing      = "DING"
	SignalKindInference = "INFERENCE"
	SignalKindAHA       = "AHA"
	SignalKindBeatCheck = "BEAT_CHECK"

	SignalStatusOpen        = "OPEN"
	SignalStatusResolved    = "RESOLVED"
	SignalStatusHypothesis  = "HYPOTHESIS"
	SignalStatusVerified    = "VERIFIED"
	SignalStatusRefuted     = "REFUTED"
	SignalStatusSynthesized = "SYNTHESIZED"
	SignalStatusPass        = "PASS"
	SignalStatusHold        = "HOLD"
)

// -----------------------------------------------------------------------------
// Sub-Assembly 2.2: Public Signal Ledger & Transcript Hit Contracts
// -----------------------------------------------------------------------------

// SignalEntry represents one typed epistemic signal or Pass-2 beat audit.
//
// ### For Architects, Operators & Non-Programmers:
// Tracks what surprised us (`DING`), what we inferred and proved (`INFERENCE`),
// what seams snapped together (`AHA`), and whether Pass 2 held (`BEAT_CHECK`).
//
// ### For Systems Programmers & Engine Architects:
// Validated strictly by `ValidateSignalEntry` before disk persistence.
type SignalEntry struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Scene      string   `json:"scene"`
	Timestamp  string   `json:"timestamp"`
	Status     string   `json:"status"`
	Expected   string   `json:"expected,omitempty"`
	Observed   string   `json:"observed,omitempty"`
	Resolution string   `json:"resolution,omitempty"`
	Premise    string   `json:"premise,omitempty"`
	Inferred   string   `json:"inferred,omitempty"`
	Evidence   string   `json:"evidence,omitempty"`
	Links      []string `json:"links,omitempty"`
	Invariant  string   `json:"invariant,omitempty"`
	Pass       int      `json:"pass,omitempty"`
	Notes      string   `json:"notes,omitempty"`
}

// SignalLedgerDoc wraps signals inside a compliant Rev-5 5-Block JSON document.
//
// ### For Architects, Operators & Non-Programmers:
// Stored in `scratchpads/active/` so `cpi-si audit` validates it naturally
// without creating a forbidden registry JSON.
//
// ### For Systems Programmers & Engine Architects:
// Preserves `block_1_metadata` through `block_5_closing` keys deterministically.
type SignalLedgerDoc struct {
	Block1 map[string]any `json:"block_1_metadata"`
	Block2 struct {
		Timestamp string `json:"timestamp"`
		Schema    string `json:"schema"`
	} `json:"block_2_opening"`
	Block3 struct {
		Signals []SignalEntry `json:"signals"`
	} `json:"block_3_body"`
	Block4 map[string]any `json:"block_4_audit"`
	Block5 map[string]any `json:"block_5_closing"`
}

// SignalCounts aggregates live counts across open/verified/synthesized cues.
//
// ### For Architects, Operators & Non-Programmers:
// Summarizes how many alarms remain open, how many guesses need proof, and
// how many breakthroughs are anchored.
//
// ### For Systems Programmers & Engine Architects:
// Computed in single O(N) pass by `SummarizeSignals`.
type SignalCounts struct {
	Total              int
	OpenDings          int
	ResolvedDings      int
	Hypotheses         int
	VerifiedInferences int
	RefutedInferences  int
	AHAs               int
	BeatPasses         int
	BeatHolds          int
}

// TranscriptSignalHit captures one bounded cue matched in public transcript turns.
//
// ### For Architects, Operators & Non-Programmers:
// Gives `prosecho` re-anchoring exact step numbers where `[!DING]`, `AHA`, or
// `CLEAR:AWAIT` appeared without loading megabytes of raw history.
//
// ### For Systems Programmers & Engine Architects:
// Produced by `ScanTranscriptSignals` strictly from `USER_INPUT` and public
// `PLANNER_RESPONSE` `content`.
type TranscriptSignalHit struct {
	StepIndex  int
	EventType  string
	MatchedTag string
	Excerpt    string
}

// SignalOptions configures `cpi-si signal` subcommand operations.
//
// ### For Architects, Operators & Non-Programmers:
// Controls recording, resolving, verifying, checking, and transcript scanning.
//
// ### For Systems Programmers & Engine Architects:
// Passed directly from `cli.go` `runSignalCmd`.
type SignalOptions struct {
	File          string
	Init          bool
	Check         bool
	Status        bool
	Ding          bool
	ResolveDingID string
	Inference     bool
	VerifyInfID   string
	Verdict       string
	AHA           bool
	BeatCheck     bool
	Scene         string
	Expected      string
	Observed      string
	Resolution    string
	Premise       string
	Inferred      string
	Evidence      string
	Links         string
	Invariant     string
	Pass          int
	Notes         string
	ScanSessionID string
	ScanLatest    bool
	BrainDir      string
	CLIBrainDir   string
	ExcludeID     string
}

// =============================================================================
// BLOCK 3: BODY BLOCK
// ( Signal Lifecycle Enforcement, Persistence & Public Transcript Scanner )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Epistemic Telemetry & Calibration
// Module:        cog.agent.tools.cpi_si_cli.signals
// Mission:       Manage structured epistemic signals and bounded cue extraction.
// =============================================================================

// -----------------------------------------------------------------------------
// Sub-Assembly 3.1: Ledger Constructors, Validators & State Transitions
// -----------------------------------------------------------------------------

// NewSignalLedgerDoc creates an empty valid 5-Block active signal ledger.
//
// ### For Architects, Operators & Non-Programmers:
// Initializes a clean bench signal tracker conforming to Rev-5 JSON rules.
//
// ### For Systems Programmers & Engine Architects:
// Sets `block_1_metadata` through `block_5_closing` cleanly.
func NewSignalLedgerDoc() SignalLedgerDoc {
	var doc SignalLedgerDoc
	today := time.Now().Format("2006-01-02")
	doc.Block1 = map[string]any{
		"project":       "OmniCode Framework",
		"file":          ".agents/" + DefaultSignalsRelPath,
		"id":            "cog.agent.scratchpad.active_signals",
		"version":       "0.1.3-dev",
		"interface_rev": "Rev 5",
		"created":       today,
		"updated":       today,
	}
	doc.Block2.Timestamp = today
	doc.Block2.Schema = "cpi-si-signal-ledger-v1"
	doc.Block3.Signals = []SignalEntry{}
	doc.Block4 = map[string]any{
		"invariants": []string{
			"Inference verification requires concrete evidence.",
			"AHA synthesis requires >= 2 linked seams and invariant.",
		},
	}
	doc.Block5 = map[string]any{
		"posture": "CLEAR:AWAIT",
	}
	return doc
}

// LoadSignalLedger reads and validates a 5-Block signal ledger JSON file.
//
// ### For Architects, Operators & Non-Programmers:
// Loads the bench's open/verified signal ledger safely.
//
// ### For Systems Programmers & Engine Architects:
// Fails loudly on corrupt JSON or invalid entries.
func LoadSignalLedger(path string) (SignalLedgerDoc, error) {
	var doc SignalLedgerDoc
	if err := readJSONFile(path, &doc); err != nil {
		return SignalLedgerDoc{}, err
	}
	if errs := ValidateSignalLedger(doc); len(errs) > 0 {
		return SignalLedgerDoc{}, fmt.Errorf("invalid signal ledger: %s", strings.Join(errs, "; "))
	}
	return doc, nil
}

// SaveSignalLedger validates and writes doc as formatted 5-Block JSON.
//
// ### For Architects, Operators & Non-Programmers:
// Refuses to save broken signal entries (like un-evidenced verification).
//
// ### For Systems Programmers & Engine Architects:
// Ensures parent directory exists (`0o755`) before writing indented JSON.
func SaveSignalLedger(path string, doc SignalLedgerDoc) error {
	if errs := ValidateSignalLedger(doc); len(errs) > 0 {
		return fmt.Errorf("refusing to save invalid signal ledger: %s", strings.Join(errs, "; "))
	}
	doc.Block2.Timestamp = time.Now().Format("2006-01-02")
	if doc.Block1 != nil {
		doc.Block1["updated"] = doc.Block2.Timestamp
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// ValidateSignalEntry enforces per-kind epistemic contracts cleanly.
//
// ### For Architects, Operators & Non-Programmers:
// Ensures every `DING` states expectation vs. reality, every proven inference
// cites evidence, and every `AHA` ties together at least two real seams.
//
// ### For Systems Programmers & Engine Architects:
// Pure O(k) field validator returning plain error string or empty string.
func ValidateSignalEntry(e SignalEntry) string {
	if strings.TrimSpace(e.ID) == "" {
		return "missing signal id"
	}
	if strings.TrimSpace(e.Scene) == "" {
		return fmt.Sprintf("signal %s missing scene", e.ID)
	}
	switch e.Kind {
	case SignalKindDing:
		if strings.TrimSpace(e.Expected) == "" || strings.TrimSpace(e.Observed) == "" {
			return fmt.Sprintf("ding %s requires expected and observed", e.ID)
		}
		if e.Status != SignalStatusOpen && e.Status != SignalStatusResolved {
			return fmt.Sprintf("ding %s invalid status %q", e.ID, e.Status)
		}
		if e.Status == SignalStatusResolved && strings.TrimSpace(e.Resolution) == "" {
			return fmt.Sprintf("resolved ding %s requires non-empty resolution", e.ID)
		}
	case SignalKindInference:
		if strings.TrimSpace(e.Premise) == "" || strings.TrimSpace(e.Inferred) == "" {
			return fmt.Sprintf("inference %s requires premise and inferred", e.ID)
		}
		switch e.Status {
		case SignalStatusHypothesis:
		case SignalStatusVerified, SignalStatusRefuted:
			if strings.TrimSpace(e.Evidence) == "" {
				return fmt.Sprintf("inference %s status %s requires concrete evidence", e.ID, e.Status)
			}
		default:
			return fmt.Sprintf("inference %s invalid status %q", e.ID, e.Status)
		}
	case SignalKindAHA:
		if len(cleanNonEmptySlice(e.Links)) < 2 {
			return fmt.Sprintf("aha %s requires >= 2 concrete links", e.ID)
		}
		if strings.TrimSpace(e.Invariant) == "" {
			return fmt.Sprintf("aha %s requires non-empty invariant", e.ID)
		}
		if e.Status != SignalStatusSynthesized {
			return fmt.Sprintf("aha %s invalid status %q", e.ID, e.Status)
		}
	case SignalKindBeatCheck:
		if e.Pass != 1 && e.Pass != 2 {
			return fmt.Sprintf("beat_check %s pass must be 1 or 2 (got %d)", e.ID, e.Pass)
		}
		if e.Status != SignalStatusPass && e.Status != SignalStatusHold {
			return fmt.Sprintf("beat_check %s invalid status %q", e.ID, e.Status)
		}
		if strings.TrimSpace(e.Notes) == "" {
			return fmt.Sprintf("beat_check %s requires notes", e.ID)
		}
	default:
		return fmt.Sprintf("signal %s unknown kind %q", e.ID, e.Kind)
	}
	return ""
}

// ValidateSignalLedger validates unique IDs and every signal entry inside doc.
//
// ### For Architects, Operators & Non-Programmers:
// Checks an entire signal ledger for broken IDs or un-evidenced claims.
//
// ### For Systems Programmers & Engine Architects:
// Returns sorted/ordered failure slice cleanly.
func ValidateSignalLedger(doc SignalLedgerDoc) []string {
	var fails []string
	seen := make(map[string]bool)
	for _, s := range doc.Block3.Signals {
		if seen[s.ID] {
			fails = append(fails, fmt.Sprintf("duplicate signal id %q", s.ID))
		}
		seen[s.ID] = true
		if msg := ValidateSignalEntry(s); msg != "" {
			fails = append(fails, msg)
		}
	}
	return fails
}

// RecordDing appends a new OPEN [!DING] expectation-vs-reality mismatch.
//
// ### For Architects, Operators & Non-Programmers:
// Registers a structural surprise immediately so a scene cannot silently seal
// `NULL` while an unresolved mismatch remains open.
//
// ### For Systems Programmers & Engine Architects:
// Validates before appending to `doc.Block3.Signals`.
func RecordDing(doc *SignalLedgerDoc, scene, expected, observed string) (SignalEntry, error) {
	e := SignalEntry{
		ID:        nextSignalID(doc.Block3.Signals, "ding"),
		Kind:      SignalKindDing,
		Scene:     strings.TrimSpace(scene),
		Timestamp: time.Now().Format(time.RFC3339),
		Status:    SignalStatusOpen,
		Expected:  strings.TrimSpace(expected),
		Observed:  strings.TrimSpace(observed),
	}
	if msg := ValidateSignalEntry(e); msg != "" {
		return SignalEntry{}, fmt.Errorf("%s", msg)
	}
	doc.Block3.Signals = append(doc.Block3.Signals, e)
	return e, nil
}

// ResolveDing marks an existing OPEN DING RESOLVED with explicit explanation.
//
// ### For Architects, Operators & Non-Programmers:
// Closes an alarm only once you state how the mismatch was actually settled.
//
// ### For Systems Programmers & Engine Architects:
// Rejects missing IDs, non-DING targets, and blank resolutions.
func ResolveDing(doc *SignalLedgerDoc, id, resolution string) error {
	if strings.TrimSpace(resolution) == "" {
		return fmt.Errorf("resolution required to resolve ding %s", id)
	}
	for i := range doc.Block3.Signals {
		s := &doc.Block3.Signals[i]
		if s.ID == id {
			if s.Kind != SignalKindDing {
				return fmt.Errorf("signal %s is %s, not %s", id, s.Kind, SignalKindDing)
			}
			s.Status = SignalStatusResolved
			s.Resolution = strings.TrimSpace(resolution)
			return nil
		}
	}
	return fmt.Errorf("ding %q not found", id)
}

// RecordInference logs a new HYPOTHESIS (`-`) awaiting verification.
//
// ### For Architects, Operators & Non-Programmers:
// Keeps things inferred from incomplete facts explicitly tagged as hypotheses
// rather than letting fluency disguise them as proven reality.
//
// ### For Systems Programmers & Engine Architects:
// Enforces initial `HYPOTHESIS` status until `VerifyInference` attaches evidence.
func RecordInference(doc *SignalLedgerDoc, scene, premise, inferred string) (SignalEntry, error) {
	e := SignalEntry{
		ID:        nextSignalID(doc.Block3.Signals, "inf"),
		Kind:      SignalKindInference,
		Scene:     strings.TrimSpace(scene),
		Timestamp: time.Now().Format(time.RFC3339),
		Status:    SignalStatusHypothesis,
		Premise:   strings.TrimSpace(premise),
		Inferred:  strings.TrimSpace(inferred),
	}
	if msg := ValidateSignalEntry(e); msg != "" {
		return SignalEntry{}, fmt.Errorf("%s", msg)
	}
	doc.Block3.Signals = append(doc.Block3.Signals, e)
	return e, nil
}

// VerifyInference promotes or refutes a HYPOTHESIS using concrete evidence.
//
// ### For Architects, Operators & Non-Programmers:
// Transitions a guess to `VERIFIED` (`+1`) or `REFUTED` (`-1`) strictly when
// backed by observed test/probe evidence.
//
// ### For Systems Programmers & Engine Architects:
// Rejects missing evidence and non-VERIFIED/REFUTED verdicts cleanly.
func VerifyInference(doc *SignalLedgerDoc, id, verdict, evidence string) error {
	v := strings.ToUpper(strings.TrimSpace(verdict))
	if v != SignalStatusVerified && v != SignalStatusRefuted {
		return fmt.Errorf("invalid inference verdict %q (want VERIFIED or REFUTED)", verdict)
	}
	if strings.TrimSpace(evidence) == "" {
		return fmt.Errorf("evidence required to verify inference %s", id)
	}
	for i := range doc.Block3.Signals {
		s := &doc.Block3.Signals[i]
		if s.ID == id {
			if s.Kind != SignalKindInference {
				return fmt.Errorf("signal %s is %s, not %s", id, s.Kind, SignalKindInference)
			}
			s.Status = v
			s.Evidence = strings.TrimSpace(evidence)
			return nil
		}
	}
	return fmt.Errorf("inference %q not found", id)
}

// RecordAHA logs a multi-seam structural synthesis linking >= 2 observations.
//
// ### For Architects, Operators & Non-Programmers:
// Distinguishes a real AHA convergence (multiple verified clues snapping into
// one structural invariant) from single-point conversational excitement.
//
// ### For Systems Programmers & Engine Architects:
// Deduplicates links and rejects fewer than 2 non-empty seams.
func RecordAHA(doc *SignalLedgerDoc, scene string, links []string, invariant string) (SignalEntry, error) {
	cleaned := cleanNonEmptySlice(links)
	e := SignalEntry{
		ID:        nextSignalID(doc.Block3.Signals, "aha"),
		Kind:      SignalKindAHA,
		Scene:     strings.TrimSpace(scene),
		Timestamp: time.Now().Format(time.RFC3339),
		Status:    SignalStatusSynthesized,
		Links:     cleaned,
		Invariant: strings.TrimSpace(invariant),
	}
	if msg := ValidateSignalEntry(e); msg != "" {
		return SignalEntry{}, fmt.Errorf("%s", msg)
	}
	doc.Block3.Signals = append(doc.Block3.Signals, e)
	return e, nil
}

// RecordBeatCheck logs a Pass-1 or Pass-2 scene completion gate check.
//
// ### For Architects, Operators & Non-Programmers:
// Records whether a scene passed its Pass-2 double-check before seal (`NULL`).
//
// ### For Systems Programmers & Engine Architects:
// Validates `pass` in `{1, 2}` and `status` in `{"PASS", "HOLD"}`.
func RecordBeatCheck(doc *SignalLedgerDoc, scene string, pass int, status, notes string) (SignalEntry, error) {
	e := SignalEntry{
		ID:        nextSignalID(doc.Block3.Signals, "beat"),
		Kind:      SignalKindBeatCheck,
		Scene:     strings.TrimSpace(scene),
		Timestamp: time.Now().Format(time.RFC3339),
		Status:    strings.ToUpper(strings.TrimSpace(status)),
		Pass:      pass,
		Notes:     strings.TrimSpace(notes),
	}
	if msg := ValidateSignalEntry(e); msg != "" {
		return SignalEntry{}, fmt.Errorf("%s", msg)
	}
	doc.Block3.Signals = append(doc.Block3.Signals, e)
	return e, nil
}

// SummarizeSignals counts signal states across doc in O(N).
//
// ### For Architects, Operators & Non-Programmers:
// Produces the live scorecard of open alarms, guesses, proven facts, and AHAs.
//
// ### For Systems Programmers & Engine Architects:
// Pure read-only aggregation helper.
func SummarizeSignals(doc SignalLedgerDoc) SignalCounts {
	var c SignalCounts
	for _, s := range doc.Block3.Signals {
		c.Total++
		switch s.Kind {
		case SignalKindDing:
			if s.Status == SignalStatusOpen {
				c.OpenDings++
			} else if s.Status == SignalStatusResolved {
				c.ResolvedDings++
			}
		case SignalKindInference:
			switch s.Status {
			case SignalStatusHypothesis:
				c.Hypotheses++
			case SignalStatusVerified:
				c.VerifiedInferences++
			case SignalStatusRefuted:
				c.RefutedInferences++
			}
		case SignalKindAHA:
			c.AHAs++
		case SignalKindBeatCheck:
			if s.Status == SignalStatusPass {
				c.BeatPasses++
			} else if s.Status == SignalStatusHold {
				c.BeatHolds++
			}
		}
	}
	return c
}

// FormatSignalsLine formats a compact `< 100`-byte summary for the boot card.
//
// ### For Architects, Operators & Non-Programmers:
// Lets waking sessions see immediately if any `[!DING]` or unverified guess is
// still hanging on the bench.
//
// ### For Systems Programmers & Engine Architects:
// Single-line deterministic output.
func FormatSignalsLine(doc SignalLedgerDoc) string {
	c := SummarizeSignals(doc)
	return fmt.Sprintf(
		"open_dings=%d | hypotheses=%d | verified_inf=%d | ahas=%d",
		c.OpenDings,
		c.Hypotheses,
		c.VerifiedInferences,
		c.AHAs,
	)
}

// HasOpenDingsForScene reports how many OPEN DING entries target sceneID.
//
// ### For Architects, Operators & Non-Programmers:
// Consulted automatically by `cpi-si reel` so a scene cannot seal `NULL` while
// an open alarm for that scene stays unresolved.
//
// ### For Systems Programmers & Engine Architects:
// Missing file returns `(0, nil)` gracefully so standalone reel sandboxes stay
// decoupled when no signal ledger is present.
func HasOpenDingsForScene(signalsPath, sceneID string) (int, error) {
	if strings.TrimSpace(signalsPath) == "" || !FileExists(signalsPath) {
		return 0, nil
	}
	doc, err := LoadSignalLedger(signalsPath)
	if err != nil {
		return 0, err
	}
	cnt := 0
	for _, s := range doc.Block3.Signals {
		if s.Kind == SignalKindDing && s.Status == SignalStatusOpen {
			if sceneID == "" || strings.EqualFold(s.Scene, sceneID) {
				cnt++
			}
		}
	}
	return cnt, nil
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.2: Read-Only Bounded Public Transcript Signal Scanner
// -----------------------------------------------------------------------------

var transcriptSignalTags = []string{
	"[!DING]",
	"AHA",
	"-1:ROLLBACK",
	"CLEAR:AWAIT",
	"VERDICT: -1",
	"DRIFT",
	"INFERENCE",
}

// ScanTranscriptSignals scans public turns of a JSONL transcript for key cues.
//
// ### For Architects, Operators & Non-Programmers:
// Points directly to exact conversation step indices where alarms (`[!DING]`),
// breakthroughs (`AHA`), drifts, or `CLEAR:AWAIT` gates surfaced, helping
// `prosecho` re-anchor without reading megabytes of logs.
//
// ### For Systems Programmers & Engine Architects:
// Reuses `streamTranscriptEntries` over `USER_INPUT` and non-empty public
// `PLANNER_RESPONSE` `content`; prefers sibling `transcript_full.jsonl`.
func ScanTranscriptSignals(path string, maxHits int) ([]TranscriptSignalHit, error) {
	if maxHits <= 0 || maxHits > MaxTranscriptSignalHits {
		maxHits = MaxTranscriptSignalHits
	}
	actualPath := path
	if filepath.Base(path) == "transcript.jsonl" {
		fullPath := filepath.Join(filepath.Dir(path), "transcript_full.jsonl")
		if FileExists(fullPath) {
			actualPath = fullPath
		}
	}
	var all []TranscriptSignalHit
	_, err := streamTranscriptEntries(actualPath, func(stepIdx int, entry rawLogEntry, content string) {
		if entry.Type != "USER_INPUT" && !(entry.Type == "PLANNER_RESPONSE" && content != "") {
			return
		}
		var matched []string
		for _, tag := range transcriptSignalTags {
			if strings.Contains(content, tag) {
				matched = append(matched, tag)
			}
		}
		if len(matched) == 0 {
			return
		}
		singleLine := strings.Join(strings.Fields(content), " ")
		all = append(all, TranscriptSignalHit{
			StepIndex:  stepIdx,
			EventType:  entry.Type,
			MatchedTag: strings.Join(matched, ","),
			Excerpt:    TruncateRunes(singleLine, 120),
		})
	})
	if err != nil {
		return nil, err
	}
	if len(all) > maxHits {
		all = all[len(all)-maxHits:]
	}
	return all, nil
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.3: CLI Subcommand Dispatcher
// -----------------------------------------------------------------------------

// RunSignal executes `cpi-si signal` subcommand modes cleanly into w.
//
// ### For Architects, Operators & Non-Programmers:
// Supports inspecting, initializing, recording, resolving, verifying, checking,
// and scanning transcripts for epistemic cues.
//
// ### For Systems Programmers & Engine Architects:
// Never modifies transcript files; persists ledger only on explicit mutations.
func RunSignal(agentsDir string, opts SignalOptions, w io.Writer) error {
	if strings.TrimSpace(opts.ScanSessionID) != "" || opts.ScanLatest {
		return runTranscriptSignalScan(opts, w)
	}

	target := strings.TrimSpace(opts.File)
	if target == "" {
		target = filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))
	}

	if opts.Init {
		doc := NewSignalLedgerDoc()
		if err := SaveSignalLedger(target, doc); err != nil {
			return err
		}
		_, err := fmt.Fprintf(w, "CPI_SI_SIGNAL_INIT_OK: %s\n", target)
		return err
	}

	doc, err := LoadSignalLedger(target)
	if err != nil {
		return err
	}

	mutated := false
	switch {
	case opts.Ding:
		e, err := RecordDing(&doc, opts.Scene, opts.Expected, opts.Observed)
		if err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "RECORDED_DING: %s (scene=%s status=%s)\n", e.ID, e.Scene, e.Status)
	case strings.TrimSpace(opts.ResolveDingID) != "":
		if err := ResolveDing(&doc, opts.ResolveDingID, opts.Resolution); err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "RESOLVED_DING: %s\n", opts.ResolveDingID)
	case opts.Inference:
		e, err := RecordInference(&doc, opts.Scene, opts.Premise, opts.Inferred)
		if err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "RECORDED_INFERENCE: %s (scene=%s status=%s)\n", e.ID, e.Scene, e.Status)
	case strings.TrimSpace(opts.VerifyInfID) != "":
		if err := VerifyInference(&doc, opts.VerifyInfID, opts.Verdict, opts.Evidence); err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "VERIFIED_INFERENCE: %s -> %s\n", opts.VerifyInfID, strings.ToUpper(strings.TrimSpace(opts.Verdict)))
	case opts.AHA:
		links := splitCSV(opts.Links)
		e, err := RecordAHA(&doc, opts.Scene, links, opts.Invariant)
		if err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "RECORDED_AHA: %s (scene=%s links=%d)\n", e.ID, e.Scene, len(e.Links))
	case opts.BeatCheck:
		e, err := RecordBeatCheck(&doc, opts.Scene, opts.Pass, opts.Verdict, opts.Notes)
		if err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "RECORDED_BEAT_CHECK: %s (scene=%s pass=%d status=%s)\n", e.ID, e.Scene, e.Pass, e.Status)
	}

	if mutated {
		if err := SaveSignalLedger(target, doc); err != nil {
			return err
		}
	}

	c := SummarizeSignals(doc)
	if opts.Check {
		_, err := fmt.Fprintf(w, "CPI_SI_SIGNAL_CHECK_OK: total=%d open_dings=%d hypotheses=%d verified=%d ahas=%d\n", c.Total, c.OpenDings, c.Hypotheses, c.VerifiedInferences, c.AHAs)
		return err
	}

	_, err = fmt.Fprintf(
		w,
		"=== CPI-SI EPISTEMIC SIGNAL LEDGER ===\nFILE:     %s\nSUMMARY:  %s\nENTRIES:  %d (resolved_dings=%d refuted_inf=%d beat_pass=%d beat_hold=%d)\n",
		target,
		FormatSignalsLine(doc),
		c.Total,
		c.ResolvedDings,
		c.RefutedInferences,
		c.BeatPasses,
		c.BeatHolds,
	)
	if err != nil {
		return err
	}
	for _, s := range doc.Block3.Signals {
		if _, err := fmt.Fprintf(w, "  %-8s | %-10s | scene=%-4s | %-11s | %s\n", s.ID, s.Kind, s.Scene, s.Status, summarizeEntryDetail(s)); err != nil {
			return err
		}
	}
	return nil
}

func runTranscriptSignalScan(opts SignalOptions, w io.Writer) error {
	var info TranscriptInfo
	if sid := strings.TrimSpace(opts.ScanSessionID); sid != "" {
		found, ok := ResolveMultiBrainTranscript(opts.BrainDir, opts.CLIBrainDir, sid)
		if !ok {
			_, err := fmt.Fprintln(w, "NO_PRIOR_TRANSCRIPT_FOUND")
			return err
		}
		info = found
	} else {
		prior, err := DiscoverMultiBrainTranscripts(opts.BrainDir, opts.CLIBrainDir, opts.ExcludeID)
		if err != nil {
			return err
		}
		if len(prior) == 0 {
			_, err := fmt.Fprintln(w, "NO_PRIOR_TRANSCRIPT_FOUND")
			return err
		}
		info = prior[0]
	}

	hits, err := ScanTranscriptSignals(info.Path, MaxTranscriptSignalHits)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "=== TRANSCRIPT SIGNAL SCAN (%s) ===\nSESSION: %s | HITS: %d\n", valueOrDash(info.Surface), info.SessionID, len(hits)); err != nil {
		return err
	}
	for _, h := range hits {
		if _, err := fmt.Fprintf(w, "  step %4d | %-16s | tags=[%s] | %s\n", h.StepIndex, h.EventType, h.MatchedTag, h.Excerpt); err != nil {
			return err
		}
	}
	return nil
}

func summarizeEntryDetail(s SignalEntry) string {
	switch s.Kind {
	case SignalKindDing:
		if s.Resolution != "" {
			return TruncateRunes(s.Observed+" -> "+s.Resolution, 90)
		}
		return TruncateRunes("exp="+s.Expected+" | obs="+s.Observed, 90)
	case SignalKindInference:
		if s.Evidence != "" {
			return TruncateRunes(s.Inferred+" [ev: "+s.Evidence+"]", 90)
		}
		return TruncateRunes(s.Inferred, 90)
	case SignalKindAHA:
		return TruncateRunes(fmt.Sprintf("[%s] => %s", strings.Join(s.Links, " + "), s.Invariant), 90)
	case SignalKindBeatCheck:
		return TruncateRunes(fmt.Sprintf("pass=%d %s", s.Pass, s.Notes), 90)
	default:
		return ""
	}
}

func nextSignalID(existing []SignalEntry, prefix string) string {
	pfx := prefix + "-"
	highest := 0
	for _, s := range existing {
		if strings.HasPrefix(s.ID, pfx) {
			var idx int
			if _, err := fmt.Sscanf(strings.TrimPrefix(s.ID, pfx), "%d", &idx); err == nil && idx > highest {
				highest = idx
			}
		}
	}
	return fmt.Sprintf("%s-%03d", prefix, highest+1)
}

func cleanNonEmptySlice(items []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, raw := range items {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
	}
	return out
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return cleanNonEmptySlice(strings.Split(raw, ","))
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// ( Contract Verification Cogs & Pre-Flight Validation Tripwires )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Epistemic Telemetry & Calibration
// Module:        cog.agent.tools.cpi_si_cli.signals
// Mission:       4-section self-audit proving signal transitions & cue scans.
// =============================================================================

// PreflightSignals executes a 4-section pre-flight self-audit for
// substrate/signals.
//
// @triggers tests/unit/substrate/signals_test.go
//
// ### For Architects, Operators & Non-Programmers:
// Verifies inside a clean temp sandbox that DINGs track open->resolved, guesses
// require evidence before verification, AHAs require >=2 links, and JSONL logs
// scan cleanly without reading private `thinking`.
//
// ### For Systems Programmers & Engine Architects:
// Isolated tempdir harness touching zero repository files.
func PreflightSignals() CheckResult {
	const check = "signals_preflight_4section"

	tmp, err := os.MkdirTemp("", "cpisi-signals-preflight-*")
	if err != nil {
		return CheckFail(SeverityFatal, ModuleIDSignals, check, err.Error())
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	doc := NewSignalLedgerDoc()

	// Micro Check 1 (Always Pass): Nominal DING, INFERENCE->VERIFIED, AHA>=2.
	ding, err := RecordDing(&doc, "A", "paths resolve staged", "escaped up")
	if err != nil {
		return CheckFail(SeverityCritical, ModuleIDSignals, check, fmt.Sprintf("Sec 1 ding failed: %v", err))
	}
	if err := ResolveDing(&doc, ding.ID, "ResolveAgentsWithMeta added"); err != nil {
		return CheckFail(SeverityCritical, ModuleIDSignals, check, fmt.Sprintf("Sec 1 resolve failed: %v", err))
	}
	inf, err := RecordInference(&doc, "A", "syslog kdump=0 after restart", "512M reclaimed")
	if err != nil {
		return CheckFail(SeverityCritical, ModuleIDSignals, check, fmt.Sprintf("Sec 1 inference failed: %v", err))
	}
	if err := VerifyInference(&doc, inf.ID, SignalStatusVerified, "sysfs kexec_crash_size==0"); err != nil {
		return CheckFail(SeverityCritical, ModuleIDSignals, check, fmt.Sprintf("Sec 1 verify failed: %v", err))
	}
	if _, err := RecordAHA(&doc, "A", []string{"Scene C tune-up", "Negative space law"}, "Pass-2 separates calibrated vs live"); err != nil {
		return CheckFail(SeverityCritical, ModuleIDSignals, check, fmt.Sprintf("Sec 1 AHA failed: %v", err))
	}

	// Micro Check 2 (Never Fail): Un-evidenced verify and single-link AHA rejected.
	inf2, _ := RecordInference(&doc, "A", "p", "q")
	if err := VerifyInference(&doc, inf2.ID, SignalStatusVerified, ""); err == nil {
		return CheckFail(SeverityCritical, ModuleIDSignals, check, "Sec 2 VerifyInference allowed empty evidence")
	}
	if _, err := RecordAHA(&doc, "A", []string{"only-one"}, "invariant"); err == nil {
		return CheckFail(SeverityCritical, ModuleIDSignals, check, "Sec 2 RecordAHA allowed single link")
	}

	// Micro Check 3 (Invariants & Limits): Save & reload preserves 5-Block integrity.
	ledgerPath := filepath.Join(tmp, "active_signals.json")
	if err := SaveSignalLedger(ledgerPath, doc); err != nil {
		return CheckFail(SeverityCritical, ModuleIDSignals, check, fmt.Sprintf("Sec 3 save failed: %v", err))
	}
	if _, err := LoadSignalLedger(ledgerPath); err != nil {
		return CheckFail(SeverityCritical, ModuleIDSignals, check, fmt.Sprintf("Sec 3 reload failed: %v", err))
	}

	// Micro Check 4 (Emergence): Bounded public transcript scanner skips thinking.
	logPath := filepath.Join(tmp, "transcript.jsonl")
	_ = os.WriteFile(logPath, []byte("{\"step_index\":1,\"type\":\"PLANNER_RESPONSE\",\"thinking\":\"secret [!DING]\",\"content\":\"normal text\"}\n{\"step_index\":2,\"type\":\"PLANNER_RESPONSE\",\"content\":\"hit [!DING] and AHA\"}\n"), 0o644)
	hits, err := ScanTranscriptSignals(logPath, 10)
	if err != nil || len(hits) != 1 || hits[0].StepIndex != 2 {
		return CheckFail(SeverityCritical, ModuleIDSignals, check, fmt.Sprintf("Sec 4 transcript scan failed or leaked thinking: hits=%+v err=%v", hits, err))
	}

	return CheckPass(ModuleIDSignals, check, "Epistemic signal ledger & bounded transcript cue scanner passed all 4 micro gates.")
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// ( Epilogue Readiness Handshake & Seal )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Epistemic Telemetry & Calibration
// Module:        cog.agent.tools.cpi_si_cli.signals
// Mission:       Expose synchronous readiness predicate for substrate/signals.
// =============================================================================

// IsSignalsReady reports whether substrate/signals passes its 4-gate preflight.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms DING/INFERENCE/AHA tracking is verified and ready.
//
// ### For Systems Programmers & Engine Architects:
// Calls `PreflightSignals().IsPass()`.
func IsSignalsReady() bool {
	return PreflightSignals().IsPass()
}

// End of substrate/signals.go

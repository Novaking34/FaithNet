// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          substrate/hooks.go
// @id            cog.agent.tools.cpi_si_cli.hooks
// @layer         Layer 3: Synchronous Fail-Open Antigravity Lifecycle Hooks
// @archetype     lifecycle_hooks | zero_bottleneck_persistence
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-12-03
// @updated       2026-12-03
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Drive SessionStart, PreInvocation, PostToolUse & Stop Hooks
// @maturity      Rev 5 Operational Baseline | Scene A Lifecycle Persistence
// @chassis       zero-external-deps | Fail-open O(1) cache-backed JSON hooks
// @scale         O(1) bounded hash checks on active bench JSONs (< 25 ms)
// @seams         in: substrate/paths, boot, host, reel, signals | used_by: cli
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. Fail-open Iron Law: always outputs valid JSON and exit 0.
//                3. PreInvocation emits `{}` when bench digest is unchanged.
//                4. Stop ALWAYS outputs `{"decision":"allow"}` (`0: AWAIT` safe).
//                5. Runtime caches stay external under XDG cache, never `.agents/`.
//
// PURPOSE & ARCHITECTURAL ROLE:
//   Bridges persistent workspace state (`boot`, `active_reel.json`,
//   `active_signals.json`) into Antigravity's native synchronous hook loop
//   without introducing latency bottlenecks or interrupting `0: AWAIT` turns.
//
//   ### For Architects, Operators & Non-Programmers:
//   Automatically runs compact wake-up grounding on new sessions, surfaces a
//   short whisper only when your reel or `[!DING]` ledger actually shifts mid-
//   flight, logs severe tripwire failures into external cache logs, and never
//   traps you inside a forced loop when a turn rests at `0: AWAIT`.
//
//   ### For Systems Programmers & Engine Architects:
//   Implements Antigravity `hooks.md` camelCase stdin/stdout JSON contracts with
//   SHA-256 digest deduplication and strict fail-open fallbacks.
// =============================================================================

package substrate

// =============================================================================
// BLOCK 2: OPENING BLOCK
// ( Module Anchor, Hook Contracts & External Cache Paths )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Synchronous Lifecycle Hook Bridge
// Module:        cog.agent.tools.cpi_si_cli.hooks
// Mission:       Define fail-open stdin/stdout JSON schemas for hook events.
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages (Same-package cogs) ---

// -----------------------------------------------------------------------------
// Sub-Assembly 2.1: Logical Anchor & Normalized Event Keys
// -----------------------------------------------------------------------------

const (
	// ModuleIDHooks is the logical identifier for substrate/hooks.
	ModuleIDHooks = "cog.agent.tools.cpi_si_cli.hooks"

	HookEventSessionStart  = "session-start"
	HookEventPreInvocation = "pre-invocation"
	HookEventPostTool      = "post-tool"
	HookEventStop          = "stop"

	maxHookStdinBytes = 512 * 1024
)

// -----------------------------------------------------------------------------
// Sub-Assembly 2.2: Antigravity hooks.md Stdin/Stdout Contracts
// -----------------------------------------------------------------------------

// HookStdinPayload models camelCase protojson payloads from Antigravity hooks.
//
// ### For Architects, Operators & Non-Programmers:
// Receives conversation ID, workspace path, tool name, or error notice cleanly.
//
// ### For Systems Programmers & Engine Architects:
// Extra unknown fields are ignored; malformed stdin degrades safely to empty
// struct under the Fail-Open Iron Law.
type HookStdinPayload struct {
	ConversationID     string   `json:"conversationId"`
	WorkspacePaths     []string `json:"workspacePaths"`
	TranscriptPath     string   `json:"transcriptPath"`
	ModelName          string   `json:"modelName"`
	LastUserInput      string   `json:"lastUserInput"`
	HookEventName      string   `json:"hookEventName"`
	Cwd                string   `json:"cwd"`
	InvocationNum      int      `json:"invocationNum"`
	StepIdx            int      `json:"stepIdx"`
	Error              string   `json:"error"`
	TerminationReason  string   `json:"terminationReason"`
	ContinuationActive bool     `json:"continuationActive"`
	ToolCall           struct {
		ID   string         `json:"id"`
		Name string         `json:"name"`
		Args map[string]any `json:"args"`
	} `json:"toolCall"`
}

// HookOptions configures `RunHook` event routing and isolated test overrides.
//
// ### For Architects, Operators & Non-Programmers:
// Selects which lifecycle point fired and where external cache logs live.
//
// ### For Systems Programmers & Engine Architects:
// Setting `StateDir` keeps preflight and unit tests isolated from host caches.
type HookOptions struct {
	Event            string
	AgentsDir        string
	StateDir         string
	SkipLiveHost     bool
	SkipTail         bool
	RuntimeSkillsDir string
}

type hookInjectDoc struct {
	InjectSteps []hookInjectStep `json:"injectSteps,omitempty"`
}

type hookInjectStep struct {
	SystemMessage *hookSystemMessageBody `json:"systemMessage,omitempty"`
}

type hookSystemMessageBody struct {
	SystemMessage string `json:"systemMessage"`
}

type hookStopOutput struct {
	Decision string `json:"decision"`
}

type hookStateDoc struct {
	Conversations map[string]string `json:"conversations"`
}

type hookEventLogRow struct {
	Timestamp      string `json:"timestamp"`
	ConversationID string `json:"conversationId"`
	StepIdx        int    `json:"stepIdx"`
	Tool           string `json:"tool"`
	Error          string `json:"error"`
}

type hookStopSnapshot struct {
	ConversationID     string `json:"conversationId"`
	StoppedAt          string `json:"stoppedAt"`
	TerminationReason  string `json:"terminationReason"`
	ContinuationActive bool   `json:"continuationActive"`
}

// =============================================================================
// BLOCK 3: BODY BLOCK
// ( Fail-Open Lifecycle Dispatch, Digest Deduplication & Event Capture )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Synchronous Lifecycle Hook Bridge
// Module:        cog.agent.tools.cpi_si_cli.hooks
// Mission:       Execute fast <25ms lifecycle hooks without blocking workflow.
// =============================================================================

// -----------------------------------------------------------------------------
// Sub-Assembly 3.1: Fail-Open Router & Cache Path Helper
// -----------------------------------------------------------------------------

// RunHook handles a synchronous Antigravity hook invocation cleanly into stdout.
//
// ### For Architects, Operators & Non-Programmers:
// Executes `session-start`, `pre-invocation`, `post-tool`, or `stop` in
// milliseconds and guarantees valid JSON + exit `0` even if workspace files move
// or stdin arrives empty, so work is never blocked.
//
// ### For Systems Programmers & Engine Architects:
// Fail-open router returning `ExitOK` across every code path.
func RunHook(opts HookOptions, stdin io.Reader, stdout io.Writer) int {
	var payload HookStdinPayload
	if stdin != nil {
		raw, err := io.ReadAll(io.LimitReader(stdin, maxHookStdinBytes))
		if err == nil && len(bytes.TrimSpace(raw)) > 0 {
			_ = json.Unmarshal(raw, &payload)
		}
	}

	stateDir := resolveHookStateDir(opts.StateDir)
	event := normalizeHookEvent(opts.Event, payload.HookEventName)

	switch event {
	case HookEventSessionStart:
		return handleSessionStartHook(opts, payload, stateDir, stdout)
	case HookEventPreInvocation:
		return handlePreInvocationHook(opts, payload, stateDir, stdout)
	case HookEventPostTool:
		return handlePostToolHook(opts, payload, stateDir, stdout)
	case HookEventStop:
		return handleStopHook(payload, stateDir, stdout)
	default:
		return writeHookJSON(stdout, struct{}{})
	}
}

func resolveHookStateDir(explicit string) string {
	if trimmed := strings.TrimSpace(explicit); trimmed != "" {
		return trimmed
	}
	if envCache := strings.TrimSpace(os.Getenv("CPI_SI_CACHE_DIR")); envCache != "" {
		return envCache
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_CACHE_HOME")); xdg != "" {
		return filepath.Join(xdg, "cpi-si-cli")
	}
	if runtime.GOOS == "darwin" {
		return ExpandHome("~/Library/Caches/cpi-si-cli")
	}
	return ExpandHome("~/.cache/cpi-si-cli")
}

func normalizeHookEvent(flagEvent, payloadEvent string) string {
	raw := strings.TrimSpace(flagEvent)
	if raw == "" {
		raw = strings.TrimSpace(payloadEvent)
	}
	lower := strings.ToLower(strings.ReplaceAll(raw, "_", "-"))
	switch lower {
	case "session-start", "sessionstart":
		return HookEventSessionStart
	case "pre-invocation", "preinvocation":
		return HookEventPreInvocation
	case "post-tool", "posttooluse", "post-tool-use":
		return HookEventPostTool
	case "stop":
		return HookEventStop
	default:
		return lower
	}
}

func writeHookJSON(w io.Writer, v any) int {
	if w == nil {
		return ExitOK
	}
	raw, err := json.Marshal(v)
	if err != nil {
		_, _ = fmt.Fprintln(w, "{}")
		return ExitOK
	}
	_, _ = fmt.Fprintf(w, "%s\n", raw)
	return ExitOK
}

func resolveHookAgents(explicitAgents string, payload HookStdinPayload) (AgentsResolution, bool) {
	if strings.TrimSpace(explicitAgents) != "" {
		if res, err := ResolveAgentsWithMeta(explicitAgents); err == nil {
			return res, true
		}
	}
	var candidates []string
	if strings.TrimSpace(payload.Cwd) != "" {
		candidates = append(candidates, payload.Cwd)
	}
	candidates = append(candidates, payload.WorkspacePaths...)
	for _, cand := range candidates {
		if strings.TrimSpace(cand) == "" {
			continue
		}
		if res, err := ResolveAgentsWithMeta(cand); err == nil {
			return res, true
		}
	}
	if res, err := ResolveAgentsWithMeta(""); err == nil {
		return res, true
	}
	return AgentsResolution{}, false
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.2: Per-Event Handlers & Digest Deduplication
// -----------------------------------------------------------------------------

func handleSessionStartHook(opts HookOptions, payload HookStdinPayload, stateDir string, stdout io.Writer) int {
	res, ok := resolveHookAgents(opts.AgentsDir, payload)
	if !ok {
		return writeHookJSON(stdout, struct{}{})
	}

	var bootBuf bytes.Buffer
	err := RunBoot(res.Path, BootOptions{
		ExcludeID:         payload.ConversationID,
		SkipTailProbe:     opts.SkipTail,
		SkipLiveHostProbe: opts.SkipLiveHost,
		RuntimeSkillsDir:  opts.RuntimeSkillsDir,
		ResolutionMeta:    &res,
	}, &bootBuf)
	if err != nil {
		return writeHookJSON(stdout, struct{}{})
	}

	digest, _, _ := computeBenchState(res.Path)
	saveHookConversationDigest(stateDir, payload.ConversationID, digest)

	msg := "[CPI-SI SessionStart Auto-Boot]\n" + strings.TrimSpace(bootBuf.String())
	return writeHookJSON(stdout, hookInjectDoc{
		InjectSteps: []hookInjectStep{
			{SystemMessage: &hookSystemMessageBody{SystemMessage: msg}},
		},
	})
}

func handlePreInvocationHook(opts HookOptions, payload HookStdinPayload, stateDir string, stdout io.Writer) int {
	res, ok := resolveHookAgents(opts.AgentsDir, payload)
	if !ok {
		return writeHookJSON(stdout, struct{}{})
	}

	digest, reelExists, sigExists := computeBenchState(res.Path)
	if !reelExists && !sigExists {
		return writeHookJSON(stdout, struct{}{})
	}

	convKey := conversationKey(payload.ConversationID)
	state := loadHookState(stateDir)
	if prev, seen := state.Conversations[convKey]; seen && prev == digest {
		return writeHookJSON(stdout, struct{}{})
	}
	saveHookConversationDigest(stateDir, payload.ConversationID, digest)

	var parts []string
	if reelExists {
		if rDoc, err := LoadReel(filepath.Join(res.Path, filepath.FromSlash(DefaultReelRelPath))); err == nil {
			if line := FormatReelLine(rDoc); line != "" {
				parts = append(parts, "REEL: "+line)
			}
		}
	}
	if sigExists {
		if sDoc, err := LoadSignalLedger(filepath.Join(res.Path, filepath.FromSlash(DefaultSignalsRelPath))); err == nil {
			if line := FormatSignalsLine(sDoc); line != "" {
				parts = append(parts, "SIGNALS: "+line)
			}
		}
	}
	if len(parts) == 0 {
		return writeHookJSON(stdout, struct{}{})
	}
	delta := TruncateRunes("[CPI-SI Substrate Delta] "+strings.Join(parts, " | "), 220)
	return writeHookJSON(stdout, hookInjectDoc{
		InjectSteps: []hookInjectStep{
			{SystemMessage: &hookSystemMessageBody{SystemMessage: delta}},
		},
	})
}

func handlePostToolHook(opts HookOptions, payload HookStdinPayload, stateDir string, stdout io.Writer) int {
	errMsg := strings.TrimSpace(payload.Error)
	if errMsg == "" {
		return writeHookJSON(stdout, struct{}{})
	}

	if stateDir != "" && os.MkdirAll(stateDir, 0o755) == nil {
		row, mErr := json.Marshal(hookEventLogRow{
			Timestamp:      time.Now().Format(time.RFC3339),
			ConversationID: payload.ConversationID,
			StepIdx:        payload.StepIdx,
			Tool:           payload.ToolCall.Name,
			Error:          TruncateRunes(errMsg, 200),
		})
		if mErr == nil {
			logPath := filepath.Join(stateDir, "session_events.jsonl")
			if f, oErr := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); oErr == nil {
				_, _ = f.Write(append(row, '\n'))
				_ = f.Close()
			}
		}
	}

	// Guard against false DINGs on ordinary exit-1 grep/diff/test runs.
	if strings.Contains(errMsg, "[!DING]") || strings.Contains(errMsg, "Permission denied") {
		if res, ok := resolveHookAgents(opts.AgentsDir, payload); ok {
			sigPath := filepath.Join(res.Path, filepath.FromSlash(DefaultSignalsRelPath))
			if FileExists(sigPath) {
				if sDoc, err := LoadSignalLedger(sigPath); err == nil {
					sceneID := activeHookSceneID(res.Path)
					toolName := payload.ToolCall.Name
					if toolName == "" {
						toolName = "tool"
					}
					if _, rErr := RecordDing(&sDoc, sceneID, "tool "+toolName+" clean execution", TruncateRunes(errMsg, 160)); rErr == nil {
						_ = SaveSignalLedger(sigPath, sDoc)
					}
				}
			}
		}
	}

	return writeHookJSON(stdout, struct{}{})
}

func handleStopHook(payload HookStdinPayload, stateDir string, stdout io.Writer) int {
	if stateDir != "" && os.MkdirAll(stateDir, 0o755) == nil {
		snap, err := json.MarshalIndent(hookStopSnapshot{
			ConversationID:     payload.ConversationID,
			StoppedAt:          time.Now().Format(time.RFC3339),
			TerminationReason:  payload.TerminationReason,
			ContinuationActive: payload.ContinuationActive,
		}, "", "  ")
		if err == nil {
			_ = os.WriteFile(filepath.Join(stateDir, "last_stop.json"), append(snap, '\n'), 0o644)
		}
	}
	return writeHookJSON(stdout, hookStopOutput{Decision: "allow"})
}

func computeBenchState(agentsDir string) (digest string, reelExists bool, sigExists bool) {
	reelPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))
	sigPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))
	reelExists = FileExists(reelPath)
	sigExists = FileExists(sigPath)
	if !reelExists && !sigExists {
		return "empty", false, false
	}
	h := sha256.New()
	if reelExists {
		if raw, err := os.ReadFile(reelPath); err == nil {
			_, _ = h.Write([]byte("REEL:"))
			_, _ = h.Write(raw)
		}
	}
	if sigExists {
		if raw, err := os.ReadFile(sigPath); err == nil {
			_, _ = h.Write([]byte("SIG:"))
			_, _ = h.Write(raw)
		}
	}
	return hex.EncodeToString(h.Sum(nil)), reelExists, sigExists
}

func activeHookSceneID(agentsDir string) string {
	reelPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))
	if FileExists(reelPath) {
		if doc, err := LoadReel(reelPath); err == nil {
			for _, s := range doc.Block3.Scenes {
				if s.State == ReelStatePopped {
					return s.ID
				}
			}
			if doc.Block2.CurrentScene != "" {
				return doc.Block2.CurrentScene
			}
		}
	}
	return "A"
}

func conversationKey(id string) string {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return "default"
	}
	return trimmed
}

func loadHookState(stateDir string) hookStateDoc {
	doc := hookStateDoc{Conversations: make(map[string]string)}
	if stateDir == "" {
		return doc
	}
	raw, err := os.ReadFile(filepath.Join(stateDir, "hook_state.json"))
	if err != nil {
		return doc
	}
	if json.Unmarshal(raw, &doc) != nil || doc.Conversations == nil {
		doc.Conversations = make(map[string]string)
	}
	return doc
}

func saveHookConversationDigest(stateDir, conversationID, digest string) {
	if stateDir == "" {
		return
	}
	if os.MkdirAll(stateDir, 0o755) != nil {
		return
	}
	doc := loadHookState(stateDir)
	doc.Conversations[conversationKey(conversationID)] = digest
	raw, err := json.Marshal(doc)
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(stateDir, "hook_state.json"), append(raw, '\n'), 0o644)
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// ( Contract Verification Cogs & Pre-Flight Validation Tripwires )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Synchronous Lifecycle Hook Bridge
// Module:        cog.agent.tools.cpi_si_cli.hooks
// Mission:       4-section self-audit proving fail-open & delta deduplication.
// =============================================================================

// PreflightHooks executes a 4-section pre-flight self-audit for
// substrate/hooks.
//
// @triggers tests/unit/substrate/hooks_test.go
//
// ### For Architects, Operators & Non-Programmers:
// Verifies in isolated tempdirs that SessionStart injects boot context,
// PreInvocation stays silent unless reel/signals changed, PostToolUse ignores
// routine exit-1 errors while logging severe alarms, and Stop allows 0:AWAIT.
//
// ### For Systems Programmers & Engine Architects:
// Isolated tempdir harness writing zero bytes to `.agents/` or user home.
func PreflightHooks() CheckResult {
	const check = "hooks_preflight_4section"

	tmp, err := os.MkdirTemp("", "cpisi-hooks-preflight-*")
	if err != nil {
		return CheckFail(SeverityFatal, ModuleIDHooks, check, err.Error())
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	agents := filepath.Join(tmp, ".agents")
	cacheDir := filepath.Join(tmp, "cache")
	writeF := func(p, body string) {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte(body), 0o644)
	}
	writeF(filepath.Join(agents, "README.md"), "# BIOS\n")
	writeF(filepath.Join(agents, "host", "hardware_calibration.json"), `{"block_2_opening":{"active_platform":"linux","non_headless_guards":{"desktop_ram_reserve_mb":3072,"usable_compute_vram_mb":1387},"active_host_summary":{"hostname":"sandbox","os":"Ubuntu 26.04.1 LTS","ram_mb":15160}}}`)
	writeF(filepath.Join(agents, "identity", "profiles", "operator", "operator_database.json"), `{"block_2_opening":{"active_operator_id":"seanje_lenox_wise","registered_operator_count":1}}`)
	writeF(filepath.Join(agents, "identity", "profiles", "silas_oren", "profile.json"), `{"block_2_opening":{"identity":{"name":"Silas Oren","name_status":"sealed","family_role":"Joiner","version":"0.1.3-dev"}}}`)

	rDoc := NewReelDoc("preflight", ReelModeCompile, "B", []ReelScene{
		{ID: "B", Title: "Scene B", Owner: OwnerDuo, State: ReelStatePopped},
	}, []ReelBaton{{ID: "main", Actor: OwnerDuo, SceneID: "B", Direction: BatonHold}})
	_ = SaveReel(filepath.Join(agents, filepath.FromSlash(DefaultReelRelPath)), rDoc)
	sDoc := NewSignalLedgerDoc()
	sigPath := filepath.Join(agents, filepath.FromSlash(DefaultSignalsRelPath))
	_ = SaveSignalLedger(sigPath, sDoc)

	// Micro Check 1 (Always Pass): SessionStart emits injectSteps; unchanged
	// PreInvocation deduplicates strictly to {}.
	var ssOut bytes.Buffer
	code := RunHook(HookOptions{
		Event:        HookEventSessionStart,
		AgentsDir:    agents,
		StateDir:     cacheDir,
		SkipLiveHost: true,
		SkipTail:     true,
	}, strings.NewReader(`{"conversationId":"conv-1"}`), &ssOut)
	if code != ExitOK || !strings.Contains(ssOut.String(), "injectSteps") || !strings.Contains(ssOut.String(), "Silas Oren") {
		return CheckFail(SeverityCritical, ModuleIDHooks, check, fmt.Sprintf("Sec 1 session-start failed: code=%d out=%s", code, ssOut.String()))
	}

	var pre1 bytes.Buffer
	_ = RunHook(HookOptions{Event: HookEventPreInvocation, AgentsDir: agents, StateDir: cacheDir}, strings.NewReader(`{"conversationId":"conv-1"}`), &pre1)
	if strings.TrimSpace(pre1.String()) != "{}" {
		return CheckFail(SeverityCritical, ModuleIDHooks, check, fmt.Sprintf("Sec 1 expected {} on unchanged bench, got %s", pre1.String()))
	}

	// Micro Check 2 (Never Fail): Corrupt stdin & unresolvable workspace fail open.
	var badOut bytes.Buffer
	if c := RunHook(HookOptions{Event: HookEventStop, StateDir: cacheDir}, strings.NewReader("{bad-json"), &badOut); c != ExitOK || !strings.Contains(badOut.String(), `"decision":"allow"`) {
		return CheckFail(SeverityCritical, ModuleIDHooks, check, fmt.Sprintf("Sec 2 fail-open stop mismatch: code=%d out=%s", c, badOut.String()))
	}

	// Micro Check 3 (Invariants & Limits): Routine exit-1 never records DING,
	// whereas [!DING] error logs DING & triggers single PreInvocation delta.
	var post1 bytes.Buffer
	_ = RunHook(HookOptions{Event: HookEventPostTool, AgentsDir: agents, StateDir: cacheDir}, strings.NewReader(`{"conversationId":"conv-1","error":"exit status 1"}`), &post1)
	if cnt, _ := HasOpenDingsForScene(sigPath, "B"); cnt != 0 {
		return CheckFail(SeverityCritical, ModuleIDHooks, check, fmt.Sprintf("Sec 3 routine exit-1 created false DING count=%d", cnt))
	}

	var post2 bytes.Buffer
	_ = RunHook(HookOptions{Event: HookEventPostTool, AgentsDir: agents, StateDir: cacheDir}, strings.NewReader(`{"conversationId":"conv-1","error":"[!DING] Hard tripwire block"}`), &post2)
	if cnt, _ := HasOpenDingsForScene(sigPath, "B"); cnt != 1 {
		return CheckFail(SeverityCritical, ModuleIDHooks, check, fmt.Sprintf("Sec 3 expected 1 auto-logged [!DING], got %d", cnt))
	}

	// Micro Check 4 (Emergence): Bench mutation triggers compact delta once.
	var pre2 bytes.Buffer
	_ = RunHook(HookOptions{Event: HookEventPreInvocation, AgentsDir: agents, StateDir: cacheDir}, strings.NewReader(`{"conversationId":"conv-1"}`), &pre2)
	if !strings.Contains(pre2.String(), "CPI-SI Substrate Delta") || !strings.Contains(pre2.String(), "open_dings=1") {
		return CheckFail(SeverityCritical, ModuleIDHooks, check, fmt.Sprintf("Sec 4 expected delta pulse after DING, got %s", pre2.String()))
	}

	return CheckPass(ModuleIDHooks, check, "Fail-open SessionStart, PreInvocation, PostToolUse & Stop hooks passed all 4 micro gates.")
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// ( Epilogue Readiness Handshake & Seal )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Synchronous Lifecycle Hook Bridge
// Module:        cog.agent.tools.cpi_si_cli.hooks
// Mission:       Expose synchronous readiness predicate for substrate/hooks.
// =============================================================================

// IsHooksReady reports whether substrate/hooks passes its 4-gate preflight.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms automatic lifecycle hooks stay fast, deduplicated, and fail-open.
//
// ### For Systems Programmers & Engine Architects:
// Calls `PreflightHooks().IsPass()`.
func IsHooksReady() bool {
	return PreflightHooks().IsPass()
}

// End of substrate/hooks.go

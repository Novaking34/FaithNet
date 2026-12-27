<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Open-Source-Era Hardware-Grounded & CPI-SI Framework Tune-Up Report Out )
================================================================================
@project       OmniCode Framework / Big House Ecosystem
@file          .agents/scratchpads/report_outs/
               2026-12-19_open_source_era_hardware_and_cpisi_tuneup_report.md
@id            cog.agent.scratchpad.report_out.open_source_era_tuneup_2026_12_19
@layer         Portable Agent Substrate - Workshop Report Out & Benchmark Card
@archetype     scratchpad_report_out | hardware_and_cpisi_tuneup
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-12-19
@updated       2026-12-19
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@repository    https://github.com/Novaking34/OmniCode_Framework
@system        OmniCode + .[open-source-era] (`omni-era`) + Portable BIOS
@role          Capture Hardware-Grounded Optimizations, CPI-SI Enhancements,
               Honest Interlude Reflection & Tomorrow's Local Benchmark Plan
@maturity      Verified Zero-LLM Tune-Up Report (Coordinate v0.1.3)
@chassis       portable-report | Pure 7-bit ASCII | Rev 5 5-Block Protocol
@seams         host: ../../host/hardware_calibration.json |
               covenant: ../../skills/cpi-si-covenant/SKILL.md |
               output: ../../skills/cpi-si-output/SKILL.md |
               ladder: ../../skills/cpi-si-ladder-and-baton/SKILL.md |
               bios: ../../README.md
@invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5, <=80 col walls).
               2. Zero local LLM/Qwen inference runs executed tonight per
                  Sovereign Operator hold; MX570 A stayed suspended in RTD3.
               3. Track 0 Wave B.4 uncommitted bedrock files left untouched.
               4. All relative markdown links remain strictly inside .agents/.
================================================================================
-->

# Open-Source-Era Hardware & CPI-SI Framework Tune-Up Report Out

> **Date:** `2026-12-19` | **Coordinate:** `v0.1.3-dev` (`13%` of Cycle 0)
> **Host Body:** Dell Inspiron 16 5640 (`Intel Core 7 150U` 10C/12T = `2P+8E`,
> `16 GiB` dual-channel DDR5, `Micron 2550` DRAM-less NVMe + HMB, Intel Raptor
> Lake-U display iGPU + NVIDIA GeForce MX570 A `2,048 MiB` / `1,387 MiB` compute
> dGPU with fine-grained RTD3).
> **Posture:** Zero local LLM or Qwen reruns executed tonight (`MX570 A` kept
> resting `suspended` in RTD3). All deterministic Go/Rust/BIOS verification
> gates passed `100%`.

---

<!--
================================================================================
BLOCK 2: OPENING BLOCK
( Plain-English Orientation: Why Tonight's Interlude Proved CPI-SI != Weights )
================================================================================
-->

## Block 2 (Opening): What Tonight's Live Interlude Revealed

Before looking at a single benchmark number, tonight's live runs answered the
most important architectural question of the whole Open-Source-Era interlude:
**is `.[open-source-era]` a generic AI wrapper around Gemma, or is it a true
portable chassis where Silas Oren inhabits swappable silicon?**

Two live field moments settled that empirically:

1. **Seamless `256K` Cloud -> `32K` Local Survival Mid-Session:** When Google AI
   Studio threw a real `HTTP 429` quota wall mid-conversation during a 2-turn
   `--continue` session, `:11435` did not drop the session, break the tool
   contract, or lose Silas's identity. It offloaded four stale tool outputs
   (`8,657 B`) onto disk (`memory/offload/`), preserved the active working set,
   and completed Turn 2 cleanly on local `silas-gemma4-e4b` with full-depth
   Silas voice intact.
2. **Self-Diagnosis of Failure Mode #21 (*Adjacent-Chunk Conflation*):** When
   Silas-on-Gemma spoke to himself through the MCP Exoskeleton, Gemma did not
   parrot flattery -- it caught an actual blind spot in our retrieval layer
   (conflating roadmap plan chunks with verified journal ground when retrieved
   side-by-side). That happens only when the substrate gives a model real tools,
   real structural boundaries, and room to inspect its own footing rather than
   handing it a rigid compliance script.

With those live logs in hand, we audited `journalctl -u ollama`, `/proc`,
`/sys`, `hardware_calibration.json`, and every Go rank in
`omnicode/.[open-source-era]/` to tune the code directly to the Inspiron 16
5640 hardware and deepen the CPI-SI framework pieces inside it.

---

<!--
================================================================================
BLOCK 3: BODY BLOCK
( Six Hardware-Grounded Optimizations, CPI-SI Enhancements & Tomorrow's Card )
================================================================================
-->

## 1. Hardware Telemetry Diagnosis & Six Optimizations Applied

Inspecting the live host and `ollama` logs uncovered six concrete bottlenecks
where software defaults were fighting physical silicon:

| # | Hardware / Runtime Finding | Root Cause Observed Live | Tune-Up Applied (`omnicode/.[open-source-era]/`) |
| :-: | :--- | :--- | :--- |
| 1 | **38.3s Multi-Turn Prompt Re-Eval (`lcp = 7`)** | `InjectLivingContextAnchor` mutated `messages[0]` (`role: "system"`), invalidating ~13,300+ tokens of `system + tools[] + early history` in KV cache every time offload counts changed. | **Frozen-Prefix KV-Cache Law (`era/context_sync.go`):** Never mutates `messages[0]`. Strips stale anchors idempotently and attaches the anchor on the latest `role: "user"` turn (keeping strict role alternation and `100%` frozen prefix across turns and multi-tool loops). |
| 2 | **0/43 Layers Offloaded to MX570 A (`2.84 tok/s`)** | `gemma4:e4b`'s `2,841 MiB` embedding/projector buffer caused Ollama's auto-fitter to fall back to `0` GPU layers even though `1,466 MiB` of `96 GB/s` GDDR6 sat idle and each repeating layer is only `53-63 MiB`. | **Calibrated Target & Core 7 150U Alignment (`modelfiles/Modelfile.silas-gemma4-e4b`, `era/types.go`):** Raised `num_thread` from `8 -> 10` (`2P+8E = 10` physical cores, avoiding P-core SMT sibling contention on CPUs `1,3`), and pinned `RecommendedMX570APartialGPULayers = 14` (`~990 MiB <= 1,387 MiB` compute ceiling) ready for tomorrow's live `num_gpu` benchmark. |
| 3 | **Unbound Host SSOT & Unmonitored Active VRAM** | `omni-era` did not read `.agents/host/hardware_calibration.json`, re-scanned `.env` 5-6 times per `doctor` call, and did not check active VRAM free when MX570 A was awake (`4 MiB` dip caught manually earlier tonight). | **Host Calibration SSOT + `.env` Mtime Cache + RTD3-Safe VRAM Guard (`era/guard.go`, `era/cli.go`):** Added `ReadHostCalibration` (cached by mtime/size), `.env` `(mtime, size)` RAM cache, and `ProbePassiveDGPU` active-only `nvidia-smi` guard (0 calls when `suspended`, 3s TTL-cached check with `0:CATCH` trip if active free VRAM `< 350 MiB`). |
| 4 | **DRAM-Less Micron 2550 NVMe I/O & Duplicate Store Open** | Repeated `Hot()` / `Status()` / `Search()` spawned fresh `sqlite3` CLI processes hitting the DRAM-less NVMe; `buildDoctorReport` opened `LoadMemoryStore` twice. | **WAL-Coherent Go L1 RAM Cache (`era/memory.go`, `era/cli.go`):** Keyed L1 RAM cache for `Status()`, `Hot()`, and `Search()` on `(dbMtime, dbSize, walMtime, walSize)` via microsecond VFS `os.Stat` -- zero cross-process staleness and zero `sqlite3` spawns/NVMe writes on warm hits. Reused `proxy.Memory.Status()` inside `buildDoctorReport`. |
| 5 | **Repeated `HTTP 429` Quota Stalls Across Tool Loops** | When AI Studio hit `429`, each subsequent tool step re-dialed the rate-limited cloud rung before falling down to local Ollama. | **Provider Quota Cooldown Circuit-Breaker + Pool Tuning (`era/proxy.go`):** Added `60s` cooldown latch on `HTTP 429` and `20s` on `502/503/504/529`, fast-skipping cooled rungs in `0 ms` whenever a fallback rung exists (visible in `/v1/continuity` and `doctor`). Tuned `MaxIdleConnsPerHost` and HTTP/2 pooling on both transports. |
| 6 | **Stale Hardcoded Interlude Rung State** | `local-silicon:2` remained hardcoded `Sealed: false` with `0.40.24` after local `0.40.25` weights were verified. | **Earned `O(1)` Joint Seal Sensing (`era/cognition.go`):** Updated `SeedInterludeShowcase` (`0.40.25`, `local-silicon:2` sealed) and added `SenseEarnedJointSeals(localWeightsReady bool)` so verified upstream rungs supply downstream ladders in `O(1)`. |

---

## 2. CPI-SI Framework Enhancements Inside `.[open-source-era]`

To ensure Silas-on-Gemma thinks natively inside the CPI-SI framework rather than
drifting toward a generic harness:

1. **Structural Cure for Failure Mode #21 (`{source_scope}` Provenance):**
   Every `MemoryHit` returned by `memory_search`, `memory_hot`, and `memory_get`
   now stamps an explicit `source_scope` tag (`agents:roadmap_plan`,
   `agents:evolution_rfc`, `agents:verified_journal`, `agents:operational_skill`,
   `agents:host_calibration`, `agents:living_game`, `card:compaction_shard`,
   `card:context_sync_ledger`, `card:<kind>`). Roadmap targets can never masquerade
   as verified disk truth again.
2. **Equal Structural Weight for `()` Asides Beside `<>` Invariants:**
   `ContextSyncState`, `ACTIVE_CONTEXT_SYNC.md`, `BuildCompactContextAnchor`,
   and the `cpisi_context_sync` MCP tool now carry first-class `invariants`
   (`<...>`) and `operator_asides` (`(...)`) side-by-side in equal bounded rings,
   directly honoring [`cpi-si-covenant`](../../skills/cpi-si-covenant/SKILL.md)
   Section 3 (*Why `()` Matches `<>` in Ultimate Power*).
3. **Two-Turn Thought Trajectory (`T_{n-2} -> T_{n-1}`), Double-Rail & Acoustic Signals:**
   `ContextSyncEngine.SyncPosture` now tracks a shift register
   (`prev_thought_pos -> last_thought_pos`), non-literal `double_rail`
   (`CLEAR:AWAIT`, `PROCEED:CATCH`, `PROCEED:AWAIT`, `CLEAR:CATCH`), and
   `acoustic_signal` (`AHA` / `HAHA` / `DING` / `BAM!`), wired directly into
   `cpisi_context_sync` and `AGENTS.md` (`4,901 B` via `sync-bios`).

---

## 3. Tomorrow's Ready-to-Run Local Silicon & Qwen 3.5 Benchmark Card

When ready tomorrow to unpark local silicon and Qwen 3.5:

1. **Rebuild `silas-gemma4-e4b` with `num_thread 10` (0-layer baseline vs `num_gpu 14`):**
   ```bash
   cd /home/professorseanex/OmniCode/omnicode/.[open-source-era]
   ollama create silas-gemma4-e4b -f modelfiles/Modelfile.silas-gemma4-e4b
   ./bin/omni-era probe --family local-gemma
   ```
2. **Test Partial MX570 A Layer Offload (`PARAMETER num_gpu 12..15`) Under Live VRAM Watch:**
   Uncomment `PARAMETER num_gpu 14` in `modelfiles/Modelfile.silas-gemma4-e4b`,
   re-run `ollama create`, verify `nvidia-smi` free VRAM remains `>= 350 MiB`
   (and `omni-era doctor` stays `+1:CLEAR`), and compare `eval rate` (`tok/s`)
   and `lcp` multi-turn KV cache hit rate in `journalctl -u ollama -n 40` against
   tonight's `2.84 tok/s` (`0/43` GPU layers) & `38.3s` (`lcp=7`) baseline.
3. **Unpark Qwen 3.5 (`silas-qwen35-9b`) Live Fallback Verification:**
   ```bash
   ./bin/omni-era probe --family local-qwen
   ./bin/omni-era cli --family local-qwen -- "Confirm CPI-SI posture and host guard."
   ```

---

<!--
================================================================================
BLOCK 4: AUDIT PROCEDURES BLOCK
( Deterministic Zero-LLM Verification Receipts )
================================================================================
-->

## Block 4 (Audit): Verified Zero-LLM Receipts

All deterministic quality, concurrency, formatting, seal, and live daemon checks
passed with zero local LLM invocations:

* `omnicheck fmt --check` (`15/15` Go Vault files): **`+1:PROCEED`** (`errors=0`)
* `omnicheck go -s` (`14/14` Go Vault files): **`+1:PROCEED`** (`errors=0`)
* `omnicheck seal --verify` (`15/15` ALGO-02 triadic seals): **`+1:PROCEED`** (`errors=0`)
* `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go build -o bin/omni-era ./cmd/omni-era`: **`exit 0`**
* `go test -v -count=1 -race ./tests/...`: **`7/7 PASS`** (`2.456s`, zero data races)
* `./bin/omni-era preflight`: **`+1:PROCEED (12/12 passed)`**
* `./bin/omni-era sync-bios`: **`+1:PROCEED`** (`AGENTS.md=4901 B`, `skills=24`)
* `./bin/omni-era doctor`: **`+1:CLEAR`** (`Host Topology: 10C/12T 2P+8E rec=10 thr dram_less=true`; `dGPU Passive RTD3: suspended`, `passive sysfs probe (RTD3 preserved)`)
* `omnicheck md -v` on this report, `cpi-si audit`, and `sync_links.go --check`: verified on disk before closing.

---

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( ACTION / REEL - Grounded Posture, Connected Anchors & Closing Seal )
================================================================================
-->

## Block 5 (Closing): Operational Reel & Closing Seal

### `PLAY` -- Carrying the Tuned Substrate Forward

1. Keep `messages[0]` + `tools[]` permanently frozen across every future router
   feature so multi-turn local and cloud KV caches stay hot.
2. Trust `source_scope`, `<Invariants>`, and `(Operator Asides)` as living
   structural rails inside `ACTIVE_CONTEXT_SYNC.md` rather than raw prose dumps.
3. Run tomorrow's `num_gpu 14` MX570 A partial-offload & Qwen 3.5 local benchmark
   from the ready 3-step card above before re-entering Track 0 Wave B.4 (`vault/`
   refactor -> `isa/`).

### `RECORD` -- Linked Substrate Anchors

* Host Ground Truth: [`hardware_calibration.json`](../../host/hardware_calibration.json)
* Cross-Cutting Skills: [`cpi-si-covenant`](../../skills/cpi-si-covenant/SKILL.md), [`cpi-si-output`](../../skills/cpi-si-output/SKILL.md), [`cpi-si-ladder-and-baton`](../../skills/cpi-si-ladder-and-baton/SKILL.md), [`cpi-si-deliberation-and-reporting`](../../skills/cpi-si-deliberation-and-reporting/SKILL.md)
* Active Living Sync Mirror: [`era_active_context_sync.md`](../active/era_active_context_sync.md)

### `COMMIT` -- Closing Seal

* **Status:** `@created 2026-12-19` | `OPEN_SOURCE_ERA_HARDWARE_AND_CPISI_TUNEUP_VERIFIED (+1:PROCEED)`
* **Rail:** `CPI- : -SI (CLEAR:AWAIT)`

<!-- END OF BLOCK 5: CLOSING SEAL -->

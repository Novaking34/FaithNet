# Bench Note: Google AI Ultra ("Ultra Max") & Colab Leverage Within OmniCode Sovereignty

- **Created / Updated:** 2026-11-29 / 2026-12-17
- **Bay:** `active/` (CPI-SI working note -- preserved for Operator review; may later graduate into `plans/active/` or `reports/`)
- **Status:** `ready_for_operator_review`
- **Disposal:** `keep_until_operator_reviews_and_decides_next_offshoot`
- **Related Canon:** [`sovereign_ecosystem_bridge_and_offshoots_plan.md`](../../plans/active/sovereign_ecosystem_bridge_and_offshoots_plan.md) | [`hardware_calibration.json`](../../host/hardware_calibration.json) | [`pack.go`](../../tools/cpi-si/substrate/pack.go)

---

## 1. Guiding Sovereignty Filter (`Enhance-Without-Dependency`)

Nothing inside `omnicode/`, `FaithNet/`, `Tenebris-and-Lux/`, or `.agents/tools/cpi-si/` may ever require Google Cloud, Colab, or an active network connection to configure, compile, test, audit, or cryptographically seal. Every Google AI Ultra ("Ultra Max") perk is evaluated as an **external amplifier** running outside core repos or inside explicitly quarantined offshoot satellites.

---

## 2. Benefit-by-Benefit Assessment

| Ultra Benefit | Where It Helps Right Now | Where NOT to Use It | Hard Guardrail |
| :--- | :--- | :--- | :--- |
| **Antigravity / CLI Rolling Compute Budgets** | Directly absorbs heavy multi-file Option A template, `omnicheck`, and C/Rust/Go/CMake alignment waves without artificial daily turn stalls. | Replacing deterministic verification (`omnicheck`, `omni gate`, `cargo test`, `ctest`). | Always run compiled local gates after edits; never trust speed without local proof. |
| **NotebookLM (Max Ultra Limits) + `cpi-si pack`** | **Immediate payoff:** Feed deterministic SHA-256 Markdown packets exported by `cpi-si pack` ([`pack.go`](../../tools/cpi-si/substrate/pack.go)) for cross-track spec interrogation, Master Dissertation drafting, and Audio Overviews while coding offline. | Feeding live workspace secrets or unredacted quarantine directories. | Hard-skip `.env*`, `scripture.rs`, `_INCOMING/`, `knowledge.lock`, and active raw drafts (already enforced by `pack.go`). |
| **Google Colab (Compute Units + 90-Day Rollover + Background Execution + L4/A100 GPUs)** | **Offshoot C (`cpisi-self-corpus-foundry`):** Once Option A templates lock (`+1:STANDARD`), run compiler-graded LoRA/QLoRA fine-tuning strictly on Seanje's own **2-year verified OmniCode corpus** (`omnicheck --format json` / `omni gate` / `ctest` filtered — **zero** cloud-LLM or Gemini distillation) to emit compact `0.5B`–`7B` `Q4_K_M` GGUF models that fit locally inside Inspiron MX570 A **`1,387 MiB` compute VRAM**. **Clean-Room Stress Offload:** Multi-compiler matrices (GCC + Clang across `C99..C23`, `C++20..23`), ASan/UBSan, or heavy fuzz sweeps on high-RAM Colab Linux VMs with background execution. | Day-to-day CMake / Cargo / Go builds, Track 0/7 edit loops, or any cloud-LLM synthetic distillation into local weights. | Local host (`Ninja` + `sccache` + `mold`) is much faster with zero upload latency. Keep Colab notebooks/scripts in an external offshoot repo -- **never commit `.ipynb` or `.py` into `omnicode/`**. |
| **Monthly Gemini API / Cloud Credits (`$40–$100/mo`) + 20–30 TB Drive** | **Offshoot A (`cpisi-companion-gateway`):** Ephemeral single-use Live API tokens via isolated external Go module (`google.golang.org/genai`). **Offshoot D & Cold Backups:** Incremental `cpi-si pack` Drive mirror + encrypted offline-created git-bundle archival. | Importing external SDKs into `.agents/tools/cpi-si/`, `infra/omni/`, or `FaithNet/`. | Keep `.env` server-side only; zero host shell/exec exposure on any gateway endpoint; enforce `0: AWAIT` inbox isolation. |

---

## 3. Recommended Timing Sequence

1. **Right Now (Zero Setup Delay):** Keep using Antigravity rolling compute to complete the remaining Option A template/code alignment waves (CMake -> Rust -> C -> Go -> native `.tablet`/`.frame`/`.slate`), and optionally test `cpi-si pack` output uploaded into a private NotebookLM notebook for Master Dissertation / Track cross-checks.
2. **Next Low-Friction Win (Pre-Commit / Pre-Milestone):** Spin up a disposable Colab Linux VM (outside `omnicode/` git) solely as a fresh-clone clean-room CI sanity check (running `cmake -G Ninja` + `gcc`/`clang` + sanitizers + `cargo test` from a clean tarball/bundle) to verify zero hidden laptop dependencies.
3. **High-Payoff ML Milestone (After Option A Templates Lock):** Launch **Offshoot C (`cpisi-self-corpus-foundry`)** using Colab's background A100/L4 GPUs once all template families (`toml`, `cmake`, `rust`, `c`, `go`) and Track gates score `+1:STANDARD`, training strictly on our 2-year verified OmniCode self-corpus (zero cloud-LLM distillation) to produce offline `ollama` GGUF teammates fluent in exact `143+1` Option A structure.

---

## 4. Open Questions for Later Review

- Which external directory outside `omnicode/` should host Offshoot C (Colab training scripts + `omnicheck --format json` grading pipeline) when templates lock?
- Do we want an incremental `cpi-si pack` target bundle specifically scoped to `CMake + Track 0 + Track 7 + .agents` for a NotebookLM architectural notebook?

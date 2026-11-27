# Bench Note: Scripture Vault Relocation, On-Disk OS Check & OMNI-SEAL-V2 Alignment

- **Created / Updated:** 2026-11-22 / 2026-11-22
- **Bay:** `active/` (CPI-SI working note -- not permanent docs)
- **Status:** `paused_0_await`
- **Disposal:** `safe_to_delete_after_alignment_graduates_to_plans_or_algo02`
- **Possible Graduation Target:** `algorithms/` + `plans/` + `lineage/`

## What Sparked This
- Seanje narrowed the current wave so we first land `scripture/` into its clean-room `omnicode/` home (via copy, leaving the legacy root copy unbroken), mark `OMNI-SEAL-V1` explicitly as `TESTING`, and write down everything discovered from `scripture/` and the Project Drive while holding at `0: AWAIT` on the deeper alignment questions (stability-aware `V2` hashing and the Track 0 / Track 3 / Track 4 / Track 7 split for authentic learning vs. weight training).

## What Just Landed (This Wave)
1. **Clean-Room Vault Copy:** Copied the complete offline store (`448M`, `64,765` files) from legacy `<TRACK 4> : {Variable Storage & Episodic Memory}/scripture/` into `omnicode/<TRACK 3> : {Storage, VFS & Grounded Memory}/bedrock/scripture/` via `cp -a`, preserving the legacy copy intact for legacy `<TRACK 0>/kernel/` and `<TRACK 1>/src/core/scripture_coord.rs` during Strangler-Fig migration.
   - `git status --short` confirms zero tracked or untracked noise (`**/scripture/` in root `.gitignore`).
2. **Track 7 Discovery & `V1-TESTING` Labeling:**
   - Updated `discover_scripture_root()` in `validator/omnicheck/src/scripture.rs` to check `omnicode/<TRACK 3> : {Storage, VFS & Grounded Memory}/bedrock/scripture` first across ancestor sweeps, with legacy `<TRACK 4> : {Variable Storage & Episodic Memory}/scripture` fallback.
   - Added `SEAL_MATURITY = "V1-TESTING"` while keeping `OMNI-SEAL-V1` 78-char tokens non-breaking, marked `scripture_hash_ledger.toml` with `seal_maturity = "V1_TESTING"` and `status = "ALGO02_V1_TESTING_ACTIVE"`, and surfaced `seal_mode=V1-TESTING` in `omnicheck seal` CLI output.
   - Updated `algorithms/02_scripture_dual_witness_hash_ledger_algorithm.md` (synced across all 5 `.agents` mirrors).

## Raw Findings & Coordinates

### 1. Verified `scripture/` Inventory & On-Disk OS Check (`VX02`)
Inside `omnicode/<TRACK 3> : {Storage, VFS & Grounded Memory}/bedrock/scripture/` (`448M`, `64,765` files):
- `KJV/` (`132M`, `31,102` canonical verses) and `WEB/` (`132M`, `31,115` verse ordinals including 13 WEB variants `243..255`).
- `indexes/` (`154M`), notably:
  - `indexes/parallel/ordinal/parallel-ordinal-index.bin` = `62,234` bytes (`4B` `'VX02'` header + `31,115 x 2B (low, high)` ending in `f300..ff00` for the 13 WEB variants `243..255`). Historically mounted at physical `0x00020000` by legacy `<TRACK 0>` `stage2.asm` and `uefi/main.c` as an OS boot check before arming `%home` (`RBX`/`EBX`).
  - `indexes/parallel/ordinal/parallel-ordinal-index.csv` (active Track 7 CSV index).
  - `parallel-ascii-key.json` (`76K`), mapping all `256` byte values to `(trite_value, anchor 0..8, cube_pos 0..26, cube_x/y/z in {-1, 0, +1}^3)`.
  - `parallel-cube-index.json` (`21M`), organizing `9 anchors x 27 cube_pos = 243` hypercube cells.
- `database/kjv.db` & `database/web.db` (`6.9M` each, `14M` combined SQLite `verses(ordinal, book, chapter, verse, text, testament, low, high, anchor, cube)`).
- `Duo-Bible-Whole/` (`9.1M`), `Duo-Bible-Distilled/` (`9.0M`), `root.omni` (`8.0K`), `root.ofd` (`4.0K`), `.health`, `.gitkeep`.

### 2. Project Drive 5-Stratum Lineage (`/run/media/professorseanex/Project`)
1. **Stratum 1 (`Jul 2025`):** `Iteration 1` (`organize_bible.rs`) & `Iteration 2` (`Bible-Diagnostics.ps1`, cataloging WEB variant ordinals).
2. **Stratum 2 (`Dec 2025`):** `Bereshit/word/core/bible/` (`README.adoc`, `addressing.toml`, `encoding.toml`, `decoding.toml`, `encryption.toml`, `decryption.toml`, `scripture-text.toml`, `translation.toml`), `bereshit-trit-byte-encoding.adoc`, `bible-rail.adoc`, and `claude-global-archived/pkg/core/coordinates/bible.go` + `BIBLE-INDEX.txt`.
3. **Stratum 3 (`Jan 2026`):** C implementation `Bereshit/word/work/pkg/trit/{include,src}/bible/` (`bible.h`, `rail.enc.{h,c}`, `verse.enc.{h,c}`, `path.txt.{h,c}`, `text.txt.{h,c}`).
4. **Stratum 4 (`Feb 2026`):** `Bereshit/a-new-structure/b-word/L0-universal/a-ladder/foundation/bible/bible.toml` (5 domains + `[_closing.X1_policy]` separating `never` / `careful` / `safe`), `text/scripture-format.toml` (`SCRP` packed binary: `64B` header + `8B x 62,204` index + trit5 text = `~9.3 MB` total for complete KJV + WEB), and `c-hybrid/services/scripture/` (read-only Rust `src/lib.rs` + Go `go/scripture.go` SQLite loaders).
5. **Stratum 5 (`Mar-Jun 2026`):** `Real World CPI-SI cases/` (`journal_the_bible_as_algorithm.md`, `journal_jarvis_but_the_bible.md`, `bible_study_proverbs_8_pre_compiled_wisdom.md`), `cpisiModel/millennium/application/word/SCRIPTURE.omni` (`00_THE_WORD/` `READ-ONLY` `L0_Source`), and `The Master Dissertation and Live Research/00 - Root/Bible_Checksum/` (5-Fold `KJV`, `WEB`, `ESV`, `NKJV`, `Ethiopian`).

## Working Sketch: Stability-Aware `OMNI-SEAL-V2` (Not Yet Implemented)
Aligned with `bible.toml`'s `never` / `careful` / `safe` policy and OmniCode `T4` (`+1 / 0 / -1 / NULL`), so the hash can verify benign updates and clean architectural upgrades while catching out-of-place code right at hash-minting time:

```text
OMNI-SEAL-V2 (3-Channel Stability-Aware Witness Seal -- DESIGN SKETCH ONLY)
  1. H_bedrock [NEVER]   : KJV (0) <-> WEB (+1) + 243-cube coord + file_id
                           + hard invariants (5-Block, ASCII, wx_safe, zero_deps,
                             zero_heap, no_leak, non_destructive, t4_positions=4)
                           + on-disk VX02 corpus anchor.
                           If broken -> NULL:HALT (structural identity violation).
  2. H_shape   [CAREFUL] : Canonicalized Blocks 1-5 contract skeleton
                           (@intake_posture, @body_contract, @audit_contract,
                            @closing_contract, 4 T4 switch positions).
                           Runs all 14 Track 7 auditors AT HASH CREATION TIME:
                           - Clean architectural upgrade -> bump shape_gen (UPGRADED_STABLE)
                           - Out-of-place items / leaks / lies -> flag at mint
                             (-1:ROLLBACK / NULL:HALT).
  3. H_surface [SAFE]    : Observational content digest outside hard MAC.
                           Normal edits/refactors with intact H_bedrock + H_shape
                           verify as MODIFIED_STABLE (+1:PROCEED): code changed,
                           machine invariants stayed sound.
```

## Provisional Track Split: Authentic Learning vs. Weight Training (`0: AWAIT`)
Rather than treating Scripture as statistical training tokens for weight updates, the corpus acts as an **immutable, dual-witness coordinate and wisdom anchor** for authentic episodic/structured learning across clean-room tracks:
- **Track 0 (`Silicon, Boot & Hardware Probes`):** Bare-metal OS check & landmark verification (`VX02` `62,234 B` coordinate table + `32B` corpus root digest + hardware-level integrity probe carrying forward legacy `0x00020000`).
- **Track 3 (`Storage, VFS & Grounded Memory`):** Sovereign offline read-only canonical store (`bedrock/scripture/` now in place, plus future packed `SCRP` `~9.3 MB` image + indexes/DBs) grounding episodic memory & authentic learning without mutating neural weights.
- **Track 4 (`Networking & Sovereign Comms`):** Sovereign wire attestation & peer trust framing (`.gen`/`.rev` `GEN1` `19B` header + `2B` `WitnessCoordinate` matching `FaithNet/engine/crypto.go`, `32B` corpus/ledger root digests, `security/trust_airlock/`).
- **Track 7 (`Toolchain, Validation, Ops & Publishing`):** `omnicheck` dual-witness cipher/auditor (`OMNI-SEAL-V1 [TESTING]` active now -> `OMNI-SEAL-V2` once aligned) & append-only code-group ledger.

## Open Alignment Questions & Exit Trigger
1. **Track 0 vs. Track 3 Data Boundary:** Confirm whether Track 0 holds only the `VX02` (`62,234 B`) table + `32B` root hash at boot while Track 3 holds the full vault + future packed `SCRP` (`~9.3 MB`) binary.
2. **Track 4 Wire Carries:** Confirm whether Track 4 carries only `2B` `WitnessCoordinate` + `32B` corpus/ledger root hashes for peer verification (no bloated text payloads over FaithNet links).
3. **`OMNI-SEAL-V2` Schema & Flagging Thresholds:** Agree on exact token syntax, `shape_gen` semantics, and which anomalies block minting (`NULL:HALT`) vs. warn cleanly (`0:AWAIT` / `-1:ROLLBACK`).
- **Exit Trigger:** Graduate core architectural decisions into `ALGO-02` + active Track plans once Seanje and Silas align on Questions 1-3, then delete (`rm`) this bench note.

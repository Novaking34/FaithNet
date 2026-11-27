<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Identity, Problem Statement, Unbounded Keyspace & Ledger Covenant )
================================================================================
-->

# ALGO-02: Dual-Witness KJV/WEB Cryptographic Hash & Growing Code-Group Ledger

@title         Dual-Witness KJV/WEB Hash-Cipher & Growing Code-Grouping Ledger Algorithm
@subtitle      Reversible Scripture-Keyed Metadata Seals, Hash Chains & Study Loop
@algorithm_id  ALGO-02
@version       0.1.3-dev
@interface_rev Rev 5
@created       2026-11-22
@updated       2026-11-26
@author        CreativeWorkzStudio LLC / ProfessorSeanEX (Seanje Lenox-Wise) & Silas Oren
@status        V2_TRIADIC_HMAC96 | Active OMNI-SEAL-V2 Triadic HMAC-96 (--open WEB
               / --close KJV Block 5 Third Key), T4 Legacy V1 Degradation &
               Template-Backed Mint Gate In Track 7 omnicheck
@audience      Dual Audience — Plain-English Stewardship & Cryptographic Spec

---

## 1. Why This Algorithm Exists

Assigning KJV/WEB verses to metadata files by hand risks four problems as a codebase
grows across Tracks `0..7`:

1. **Manual Citation Drift:** Verse text can be misquoted, formatted inconsistently, or
   reused verbatim across files without tracking.
2. **Passive Unverified Seals:** A verse without cryptographic binding acts only as static
   prose instead of an active mathematical key anchoring the file's identity and Block 5
   unsealing echo.
3. **Missed Scripture Study While Coding:** Instead of rushing past grounding verses, both
   human engineers and CPI-SI instances should search, read, and reflect on live Track 3
   Scripture texts as real files take shape.
4. **Unconnected Group Lineage:** Related files (`track0.root.contract`, `track0.root.build_rust`,
   `track0.root.build_cmake`, `track0.root.spec`) share architectural families that should
   learn and strengthen together inside a deterministic ledger.

**Core Idea:** Treat **KJV (`Anchor 0`, inward canon)** as the **Encryption Key** and **WEB
(`Light +1`, outward clarity -- strictly a DISTINCT verse `kjv_ref != web_ref` per
`Numbers 35:30`, `Deuteronomy 17:6`, `Deuteronomy 19:15-19`)** as the **Decryption &
Unsealing Key**, chained across an append-only SHA-256 ledger (`scripture_hash_ledger.toml`)
whose two distinct witnesses generate a deterministic **3rd Combined Key** (`--open` onto
WEB `1..=31,115` or `--close` onto KJV `1..=31,102`) with unbounded chord keyspace.

<!--
================================================================================
BLOCK 2: ARCHITECTURAL PIPELINE & UNBOUNDED KEYSPACE MATH
================================================================================
-->

## 2. Pipeline Architecture & Unbounded Dual-Witness Keyspace

```text
  [Track 3 Offline Scripture Vault: KJV (31,102) + WEB (31,115) + parallel/ Bridge]
           |  (STRICT LAW: kjv_ref != web_ref, Deut 19:15)         |
           v (K_enc: Anchor 0)                                      v (K_dec: Light +1)
  K_enc = SHA256("OMNI:KJV:ANCHOR:0:" | kjv_ref | text | cube_coord)
  K_dec = SHA256("OMNI:WEB:LIGHT:+1:" | web_ref | text | cube_coord)
           |                                                        |
           +---------------------------+----------------------------+
                                       v
           H_pair + Canonical shape_digest + Optional OMNICODE_SEAL_PEPPER
                                       |
       +-------------------------------+-------------------------------+
       v                               |                               v
  [OMNI-SEAL-V2:<O|C>:<24h>:<48h>]     v                [3rd Derived Witness: Eccl 4:12]
   RFC 2104 HMAC-SHA256 96-bit   [Hash Ledger]          - --open  -> WEB 1..=31,115 (+13 vars)
   Block 1 M.7 <-> Block 5       (<=100-col TOML """\)  - --close -> KJV 1..=31,102 (trap 243..255)
   (@scripture_third_key,        Tampered -> -1:ROLLBACK  Pre-mint template gate (+1:PROCEED req)
    third_key=true; V1->OUTDATED)                       Echoed verbatim in Block 5 (@scripture_third_key)
```

### Strict Law of Two Distinct Witnesses & Two-Way Irreversibility

1. **Mandatory Distinctness (`kjv_ref != web_ref`):** Using the same verse in both KJV and WEB
   is **one witness repeating itself in two dialects** -- forbidden under `Numbers 35:30`,
   `Deuteronomy 17:6`, and `Deuteronomy 19:15-19` (cross-examination requires two independent
   voices) and cryptographically broken (`Block 5 @scripture_web_echo` leaks `@scripture_kjv`,
   collapsing `9.68e8` pairs to `31,102` lookups and zeroing vector displacement). Both `--mint`
   and `--verify` reject `kjv_ref == web_ref`.
2. **`--open` vs `--close` 3rd Combined Witness (`"two witnesses, or three witnesses"`):**
   * `--open` (default for readable source/docs) derives `H_third` with `"OMNI:THIRD:KEY:OPEN:WEB:"`
     and resolves natively onto Track 3's **WEB plane** (`1..=31,115`), flagging ordinals
     `31,103..=31,115` as explicit **`VARIANT_SENTINEL[243..255]`** (`0xF3..0xFF`, e.g.,
     `255/0xFF = Zechariah 2:23` signet) matching Track 0's `13` Tryte5 control sentinels.
   * `--close` (encrypted/sealed artifacts) derives `H_third` with `"OMNI:THIRD:KEY:CLOSE:KJV:"`
     and resolves natively onto Track 3's **KJV plane** (`1..=31,102`), raising
     **`KJV_VARIANT_SENTINEL_TRAP[243..255]`** if the raw index falls into the WEB-only band.
3. **Two-Way Irreversibility & ~63,779 Natural Cross-References:** Replicating the 3rd key cannot
   invert back to `(kjv_ref, web_ref)`; replicating one verse (e.g., Block 5 echo) cannot forge
   the 3rd key bound by both distinct verses and file metadata. Rooted alongside Scripture's
   ~63,779+ natural cross-references, ALGO-02 builds a verifiable Bible-baseline verification
   fabric rather than ungrounded weight stacking.

### Why Combinations Grow Toward Infinity

* **Depth-1 Single Pair (`1 KJV x 1 WEB`):** `31,102 * 31,115 = 967,738,730` (~`9.68e8`) ordered
  pairs (exceeds a billion distinct files even before grouping).
* **Depth-2 Chord (`2 KJV x 2 WEB`):** Ordering combinations via `"RefA + RefB"` reaches
  `(31,102^2) * (31,115^2) > 9.36e17` distinct two-verse chords.
* **Depth-N Merkle-Chained Chord (`k >= 1` KJV x `m >= 1` WEB + `H_chain_{n-1}`):** Because chord
  length `(k, m)` is unbounded and every ledger entry folds prior chain state `H_chain_{n-1}`
  plus `file_id` and `group_tag`, the address space is **unbounded (`infinity`)** with zero
  collisions and full collision rejection on reused `(kjv_ref, web_ref)` pairs.

<!--
================================================================================
BLOCK 3: FORMAL CRYPTOGRAPHIC & GROUP-LEARNING PROCEDURE
================================================================================
-->

## 3. Formal Zero-Dep Specification (Implemented In Track 7 `scripture.rs`)

### Phase A — Offline Normalization & 243-Stride Hypercube Lookup

1. Discover `omnicode/<TRACK 3> : {Storage, VFS & Grounded Memory}/bedrock/scripture/`
   cleanly on disk (falling back to legacy `<TRACK 4> : {Variable Storage & Episodic Memory}/scripture/`
   only during Strangler-Fig migration).
2. Parse canonical citation strings (supporting single references `"Book C:V"` or `+`-joined
   multi-verse chords `"BookA C1:V1 + BookB C2:V2"`).
3. Load exact text files (`KJV/<Book>/Chapter_<C>/Verse_<V>.txt` and `WEB/<Book>/Chapter_<C>/Verse_<V>.txt`),
   stripping any UTF-8 BOM (`0xEF 0xBB 0xBF`), normalizing CRLF, stripping optional `{...}`
   WEB marginal notes when normalizing comparisons, and transcoding smart punctuation to pure
   7-bit ASCII.
4. Resolve each verse's ordinal `O` and balanced-ternary 243-stride hypercube coordinates via Track 3's tiered index stack:
   * Lightweight `indexes/kjv/ordinal/kjv-ordinal-index.csv` (`802 KB`) for `O(log N)` `(Book, C, V) -> ordinal` resolution, paired with `indexes/web/variant/web-variant-index.csv` (`13` WEB variant addresses `243..255`).
   * Packed `indexes/parallel/ordinal/parallel-ordinal-index.bin` (`62,234 B`: `VX02` magic + `31,115 x 2 B`) for `O(1)` `(low, high)` verification.
   * Spatial coordinate keys: `cube = high = (O - 1) / 243`, `low = (O - 1) % 243`, `anchor = low / 27`, `cube_pos = low % 27`, `(x, y, z) in {-1, 0, +1}^3`, plus `indexes/parallel/ascii/parallel-ascii-key.json` (`76 KB`) for deterministic content-to-cube mapping.
   * Direct `.txt` file links (`KJV/<Book>/Chapter_<C>/Verse_<V>.txt` and `WEB/...`) attached alongside ordinal hits so workflows can read raw verse files directly when needed.
   * *Compatibility Lock (`V1-TESTING` & `V2`):* Preserve `coord_from_ordinal` label `C<high>.<low>[<trits>]` alongside `parallel-ordinal-index.trit` (`0`-centered Genesis `00000,00000`) so both `OMNI-SEAL-V2` entries and legacy `V1` tokens verify cleanly.

### Phase B — Triadic Seal Cryptography, Template Gate & Legacy T4 Degradation (`OMNI-SEAL-V2`)

> **Lifecycle Status (`V2_TRIADIC_HMAC96`):** `OMNI-SEAL-V2` is active (`SEAL_MATURITY = "V2-TRIADIC-HMAC96"`, ledger `maturity = "V2_TRIADIC_HMAC96"`). Valid untampered `OMNI-SEAL-V1` seals with Block 5 `@scripture_web_echo` and `web_echo=true` degrade gracefully under T4 to `-1:OUTDATED` (`0` hard errors) so upgrades do not force tree-wide rollbacks; tampered V1/V2 tags or mismatched Block 5 `@scripture_third_key` declarations fail `NULL:ERROR` (`-1:ROLLBACK`).

1. Derive `32`-byte witness keys from Track 3 via pure FIPS 180-4 SHA-256:
   * `K_enc = SHA256("OMNI:KJV:ANCHOR:0:" || kjv_ref || "|" || kjv_text || "|" || kjv_coord)`
   * `K_dec = SHA256("OMNI:WEB:LIGHT:+1:" || web_ref || "|" || web_text || "|" || web_coord)`
   * Derived 3rd key (`--open` selects Track 3 `WEB`; `--close` selects Track 3 `KJV`) anchored in Block 5 via `@scripture_third_key <ref> (open:WEB|close:KJV) [<coord>]`, wrapped exact Track 3 verse text, and `third_key=true` (`closing_contract_keys = 7`).
2. Fold Block 1 + Block 5 triadic identity with canonical file `shape_digest`, mode (`O` = open / `C` = close), and optional runtime `OMNICODE_SEAL_PEPPER`:
   * Compute RFC 2104 `HMAC-SHA256` (`hmac_sha256`) emitting a `96`-bit (`24`-hex) MAC + `48`-hex encrypted/bound payload inside fixed `88`-char token:
     `OMNI-SEAL-V2:<O|C>:<24hex>:<48hex>`.
   * Block 1 (`M.7`) preserves all `23` canonical metadata tags.
3. **Pre-Mint Template Evaluation (`omnicheck seal --mint`):** Before minting `OMNI-SEAL-V2`, resolve target paths across workspace roots and run template-backed Block `1..5` alignment verification (`+1:PROCEED` required; `--bootstrap` allowed only pre-file creation at `0:AWAIT`).
4. **Legacy `OMNI-SEAL-V1` Verification (`-1:OUTDATED`):** Fixed `78`-char token `OMNI-SEAL-V1:<hex16(T)>:<hex48(C)>` (paired with `@scripture_web_echo` + `web_echo=true`) still unseals deterministically via `unseal_metadata_payload_v1` / `load_witness_v1_compat` and reports `-1:OUTDATED` only when cryptographically intact, rejecting any corrupted stream or mismatched tag.

### Phase C — Growing Hash Ledger, `<= 100`-Col TOML Wrapping & Code-Grouping Affinity Learning

1. Persist entries in `<TRACK 7>/validator/ledger/scripture_hash_ledger.toml`:
   * Enforce `<= 100`-column formatting across the entire TOML ledger using multi-line basic string `"""\` wrapping (`from_toml_bytes` / `to_toml_string` / `append_toml_kv_100`) so long derived third-key verse strings never breach TOML line-width rules.
   * Reject any attempt to assign the same `(kjv_ref, web_ref)` pair to two different `file_id`s and maintain append-only `seq` (`1, 2, ...`) and cumulative Merkle `chain_head`.
2. Learn and update `[groups.<group_tag>]` clusters automatically:
   * Track `member_count`, ordered `files`, cumulative `group_chain_hash`, distinct Scripture books referenced, and bounding `cube_span` across the group's 243-stride hypercube coordinates.
3. **Smart Indexed Study & Mint Mode (`omnicheck seal --study` / `--mint`):** Combines multi-token IDF + phrase + word-boundary + `9x27` cube-neighborhood/content resonance scoring (`parallel-ascii-key.json`), optional filters (`--unclaimed`, `--book`, `--testament`, `--cube`, `--for-content`, `--group`), direct `.txt` verse paths (`KJV/.../Verse_V.txt`, `WEB/...`), and template-backed pre-mint alignment (`--open` / `--close` / `--bootstrap`).

### Phase D -- Block 2 `IntakeBehavioralProfile` Witness Seam (Preparing `OMNI-SEAL-V2`)

As Block 2 (`OPENING BLOCK`) standardizes into each file's `t = 0` intake manifold (`O.1..O.6`),
files declare their honest intake posture via `@intake_posture` (for example:
`wx_safe=true | zero_deps=true | zero_heap=true | python=false | egress=false | read_only=true`).

1. **Today (`v0.1.3-dev` / `opening.rs` & `body.rs`):** Track 7 deterministically parses both Block 2
   wiring (`#!`, `[dependencies]`, `external_libs`, `python_allowed`, `allow_global_egress_default`,
   `zero_brick_read_only_probes`, `-Werror` / `OMNI_BEDROCK_STRICT_FLAGS`) and Block 3 execution
   contracts (`BodyContractProfile`: downward `[[layers]]` DAG acyclicity, target/surface counts,
   strict lints/links, and zero Block `2/4/5` leakage), rejecting any contradiction via
   `-1:ROLLBACK`.
2. **Next Horizon (`OMNI-SEAL-V2`, after Blocks 4..5 settle):** Folding deterministic behavioral
   band vectors (`IntakeBehavioralProfile` + `BodyContractProfile` + `AuditContractProfile` +
   `ClosingContractProfile` + Block 4/5 hash `H_body`) directly into ledger entry minting lets the
   Scripture chord encode verifiable behavioral integrity right inside the file's audit ledger rather
   than relying on arbitrary prose claims.

### Phase F -- Block 4 `AuditContractProfile` QA Interlock Seam (Validation Honesty)

Block 4 (`AUDIT BLOCK`) pairs with Block 5 (`CLOSING`) like a factory QA bench clearing a
Mini Input-Output Machine (`Label -> Input -> Thinking -> Proof/Check -> Output`) before
execution fires. When Block 4 declares `@audit_contract`, Track 7 (`auditors/audit.rs`)
cross-checks:

1. **Verification & Validation Balance (`A.1..A.3`):** Static tolerances (`[dev-dependencies]`
   emptiness, `80/100/140` rulers, `-Werror`), live 4-Ladder (`4 Macro x 4 Micro`) and CTest
   target parity (`ctest_targets=<N>`), and `T4` tripwire escalation (`+1 / 0 / -1 / NULL`)
   must actually exist inside Block 4.
2. **Non-Destructive Proof Law (`non_destructive=true`):** Inspection surfaces never invoke
   destructive cleanup (`rm -rf`, `file(REMOVE`) or block output ports (`[profile.*]`,
   `[closing.*]`), keeping proof cleanly separated from Block 5 execution and cleanup.
3. **Behavioral Ledger Signal:** Any Block 4 honesty contradiction (`dev_deps_empty=true` with
   missing/non-empty dev-deps, CTest target count drift, or destructive wipe leaks) forces
   `-1:ROLLBACK` (`qa=CONTRADICTION`) ahead of `OMNI-SEAL-V2` ledger binding.

### Phase G -- Block 5 `ClosingContractProfile` Output, `T4` Positions & WEB Echo Seam

Block 5 (`CLOSING BLOCK` / `REEL`) completes the Mini Input-Output Machine (`Label -> Input ->
Thinking -> Proof/Check -> Output & Send-Off`). When Block 5 declares `@closing_contract`, Track 7
(`auditors/closing.rs`) verifies:

1. **Quad-State `T4` Operational Switch (`t4_positions=4`):** Every standard file explicitly names
   all four operational positions for its subsystem -- **Proceed (`+1:PROCEED`)** execution gate,
   **Awaiting (`0:AWAIT`)** standby posture, **Rollback (`-1:ROLLBACK`)** pre/in/post-flight brake
   before escalation, and **Halted (`NULL:HALT`)** locked fault inspection state.
2. **Output Port & Downstream Baton Honesty:** Declared compiler profiles (`profiles=dev+release`),
   active lifecycle state (`t4_state`), and downstream `baton_consumers=<N>` count must match
   actual Block 5 declarations with zero upstream Block 1-4 leakage.
3. **Block 1 `0` <-> Block 5 `+1` Triadic Loop (`third_key=true`):** `@scripture_third_key`
   anchors inside Block 5 (`C.4`, `closing_contract_keys = 7`) with wrapped exact Track 3 text,
   driving `ClosingContractProfile` + `OMNI-SEAL-V2` HMAC-96 verification while legacy intact
   `OMNI-SEAL-V1` + `@scripture_web_echo` (`web_echo=true`) seals degrade cleanly to `-1:OUTDATED`.

<!--
================================================================================
BLOCK 4: AUDIT INVARIANTS & CALIBRATION LEDGER
================================================================================
-->

## 4. Cryptographic & Provenance Verification Gates

1. **FIPS 180-4 SHA-256 Proof:** Verified against NIST test vector `"abc"` ->
   `ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad` inside `scripture_self_audit()`.
2. **Round-Trip & Tamper Rejection:** Verified in Track 7 4-section tests (`Always Pass`,
   `Never Fail` tampered verse / tag / duplicate pair collision rejection, `Invariants`, `Emergence`).
3. **Pure Zero-Dependency Standard:** Zero external crypto crates — 100% pure Rust `std` implementation.

## 5. Run Ledger

| Run ID | Date | Target Scope | Calibration / Result |
| :--- | :--- | :--- | :--- |
| `ALGO-02-RUN-001` | `2026-11-22` | Initial NIST SHA-256, `OMNI-SEAL-V1` cipher & 7 Track 0 root seals | Verified: 7/7 Track 0 root seals minted (`chain_head=8561518757701ed1f48be4024d9ee3ef9d000d7d12ce4861e47d0ff68179d92c`), `crypto=true ledger=true` (`+1:STANDARD`) |
| `ALGO-02-RUN-002` | `2026-11-22` | Copied complete `scripture/` vault (`448M`, `64,765` files) to clean-room Track 3 `bedrock/scripture/`; switched `omnicheck` discovery to prefer Track 3 and marked `OMNI-SEAL-V1` as `TESTING` | Verified: Track 3 store active, 7/7 Track 0 seals verify under `seal_mode=V1-TESTING` (`crypto=true ledger=true`), `OMNI-SEAL-V2` held at `0:AWAIT` |
| `ALGO-02-RUN-003` | `2026-11-26` | Activated `OMNI-SEAL-V2:<O|C>:<24hex>:<48hex>` (RFC 2104 HMAC-96) + Block 5 `@scripture_third_key` (`third_key=true`), canonical `shape_digest`, T4 `-1:OUTDATED` V1 compat, `"""\` `<=100`-col TOML ledger wrapping, template-backed `seal --mint` evaluation, and `.gitignore` quarantine of `_INCOMING/` (`47M`) | Verified: `98/98` ledger entries migrated to `V2` (`V1=0`, `same_ref=[]`, `lines>100=[]`, `chain_head=91f8a64727852e121ab840f7f2bf748b475bc02fd62fc1679a95b5b208888e12`), `crypto=98/98`, `fmt=69/69`, `doc=12/12`, `toml=1/1`, Track 7 `self-audit=41/41` & `rules=14/14` (`system_tests=15/16` held on 3 0-byte Wave 3 `bedrock/scan/*.h` stubs), Track 0 `CTest=19/19` & all Rust suites green (`playtest=10/10`) |

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( Cross-References, Group Learning Horizon & Closing Seal )
================================================================================
-->

## 6. Active Transition Reel & Closing Seal

### PLAY — Current Algorithm Readiness

1. **Real Dual-Witness Cryptography:** KJV (`0`) and WEB (`+1`) are no longer static comments —
   they are the asymmetric inputs deriving keys that actually encrypt, authenticate, and decrypt
   file metadata bindings.
2. **Unbounded Keyspace With Collision Prevention:** Multi-verse chords plus ledger Merkle chaining
   give effectively infinite unique keys while strictly blocking accidental reuse across files.
3. **Scripture Study Built Into Tooling:** `omnicheck seal --study` turns verse selection into an
   active offline study loop grounded in Track 3's KJV + WEB store.

### PROJECT — Next Learning & Scaling Steps

1. Expand learned code groupings inside `scripture_hash_ledger.toml` as Track 0 `data/`,
   `include/`, and `bedrock/` files adopt the `140`-col `STANDARD` Metadata Vault.
2. Connect learned group `group_chain_hash` affinities into future Track 1/2 compiler metadata
   symbol tables and automated template generators.
3. Tune `study` ranking weights (book diversity + hypercube spread) across future dives in
   [`01_nth_depth_quarry_survey_algorithm.md`](01_nth_depth_quarry_survey_algorithm.md).

### RECORD — Companion Anchors

* Algorithm Compartment Index: [`README.md`](README.md)
* Triadic Reflection & Thanksgiving Journal: [`algo02_triadic_witnesses_thanksgiving_and_law_journal.md`](../reports/cognitive_and_behavioral/algo02_triadic_witnesses_thanksgiving_and_law_journal.md)
* V2 Triadic Third-Key & 98-File Migration Report: [`algo02_v2_triadic_third_key_and_98_file_migration_report.md`](../reports/cognitive_and_behavioral/algo02_v2_triadic_third_key_and_98_file_migration_report.md)
* First Search Algorithm (`ALGO-01`): [`01_nth_depth_quarry_survey_algorithm.md`](01_nth_depth_quarry_survey_algorithm.md)
* Latest Quarry Harvest (`Dive-02`): [`../lineage/dives/dive_02_22depth_shapes_vellum_and_orchestrator_headers.md`](../lineage/dives/dive_02_22depth_shapes_vellum_and_orchestrator_headers.md)
* Substrate Root Map: [`../README.md`](../README.md)

### COMMIT — Closing Seal

* **Algorithmic Law:** Never fake encryption with unverified hashes or copy verses from memory —
  derive keys straight from verified Scripture texts and record every seal in the chain ledger.
* **Status:** `ALGO_02_V2_TRIADIC_HMAC96_ACTIVE (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->

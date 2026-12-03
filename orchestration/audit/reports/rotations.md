# Rotations pass 90 (2026-12-03T06:51:54Z)

Master a80418a23 (last audited 3123c65ce, 12 commits). Result: quiet.

## What changed
- `apl_logic_diff.py 3123c65ce a80418a23`: 0 APL files touched.
- Non-test sim `.go`: none changed.
- Req changes: hunter BM/MM/LW (main presets, pet variants, race rows) wear the reranked Phase 0 gear
  (bd004f0d5); the rotations embedded in them are unchanged. The other req edits are `.meta.json` numbers
  from the report regeneration (4f9d0c887).
- Gate files (`sim/testdata/report_hashes.txt`, `tools/rotopt/phase0_content.json`) are report/content data, not rotation inputs.

## Checks
- Phase 0 trinket item: hunter trinkets are still 10455 / 13965 before and after; the APLs' on-use line
  names 10455 in all three hunter presets, so the trinket lines still match the gear.
- Open findings: none landed (no APL changed), so nothing moved to Resolved.
- Baseline unchanged (no sim change): `baseline_1a6cd9c_3000it_seed424242.tsv` stays.

## Optional
- None new. Earlier optional items stand (see `passes/rotations.md`).

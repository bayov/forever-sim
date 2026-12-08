# healer_rotations pass 46 (master a557c7f2e, 2026-12-08)

Result: **quiet**. Last audited 27934e88d.

## What changed

Watched files: `tools/healbench/req/shaman_restoration{,_raid}.json` (b91b0ccb7, Horde Restoration shaman chest
227024 -> 227016, Tunic of The Five Thunders, same enchant) and the shaman Phase 0 bis/shortlist/gear sets.
Engine: `sim/core/spell_result.go` (6b12ca689, no 1% spell miss floor under Forever), `sim/core/debuffs.go` and
`consumes.go` (65cedfe2c, item chance-on-hit strikes return no Judgement of Wisdom mana and roll no Dragonbreath
Chili; Juju Flurry and rage potions registration; coefficient comments), `sim/druid/thistle_tea.go` (no tea without
an energy bar). None of the engine changes reaches a healer, the bench tank or the Frost mage filler (the raid rows
of druid, paladin and priest are byte-identical, so the miss-floor change does not move the filler). No APL line,
encounter file or `tools/healbench/main.go` changed.

## Baseline

`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, `-carry`. 49 of 63 rows byte-identical; the 14
shaman rows moved, as the chest swap in their requests explains.

| request | carry delta range | notes |
|---|---|---|
| shaman_restoration (tank) | -0.001 to +0.017 | Golemagg 1.957 -> 1.974; Chromaggus 1.043 -> 1.051, mana left 1,479 -> 1,597 |
| shaman_restoration_raid | -0.014 to +0.027 | Golemagg 2.881 -> 2.908, Magmadar 2.045 -> 2.071; Broodlord other deaths 4.2% -> 4.6% |

The two rows over 0.02 come from the request change itself (gear), not a code change, so no finding. No floor
verdict flipped (shaman raid Broodlord 4.6% is the closest to the 5% floor). The known mana failures stand
unchanged: Discipline tank Chromaggus 0.913, OOM 104 s of 115 (-20261104-2); Holy tank Chromaggus 0.938, OOM
109 s (-20261125-1). Ragnaros tank rows (about 92-94% deaths) are the encounter's known unhealable state.

## Rotation lines

No rotation changed, so no new one-line A/B was run this pass; the open findings' measurements (Wild Growth gate
x0.75, -20261115-1; the priest mana patterns) still apply.

## Notes

- A fresh cloud session needs `make sim/core/proto/api.pb.go` before `go build ./tools/healbench`
  (setup.sh installs protoc but does not generate the Go protos).
- Ref `ref/healer_bench/summary.tsv` re-based on a557c7f2e.

# Rotations and resources: pass 98

- Master: 6069ef8be (last audited fec6eefac). Client 1.60.1.71309. Result: quiet (no new finding; one open finding updated).
- Gate: tools/rotopt/* (gear-pick rework, shortlist, item pool) and sim/common/item_sets/item_sets_pve.go changed.

## What changed (fec6eefac..6069ef8be)

| Change | Commit | Rotation effect |
|---|---|---|
| Bloodmail Regalia: Forever set rows (2: +10 AP, 3: bleed, 4: +5 resists, 5: 1.5% crit) | 8bc8a137d | No preset reaches it: the four Enhancement reqs wear one piece (Bloodmail Boots), no other req wears any (14611/14612/14614/14615/14616). |
| Mage Phase 0 re-rank (gear only), new Frost Horde race reqs (Orc/Troll/Undead) | 5b615e81b, 3289048df, 6df98de01 | Embedded rotations byte-identical to fec6eefac. Shared run vs published: Arcane +20.0, Frostfire +13.1, Fire +11.3, Frost +6.4. Trinkets: Frost now 10455 + Weakness Analyzer (272438), both on autocast; Frostfire 13968 + 272438 with a stale 10455 line (added to rotations-20261205-1). Fire, Frost, Frostfire still wear Robe of the Archmage. |
| Enhancement Phase 0 BiS (set combo, rings) | 68e86a240, 7b1165f5b | Gear only, rotations identical. vs published +15.1 to +18.0. |
| rotopt tooling, item pool, standards 42/pool rulings, briefs | many | None for rotations. |

- `apl_logic_diff.py fec6eefac 6069ef8be`: 0 APL files touched. The only non-test sim `.go` change is the
  Bloodmail set, which the presets don't reach. Baseline kept (baseline_d7ac19d_3000it_seed424242.tsv).
- No A/B runs needed: no rotation or reachable mechanic changed.

## Open findings

- rotations-20261206-1 (Shadowmeld lines in six reqs): those reqs untouched; open.
- rotations-20261205-1 (stale 10455 lines): open; mage__frostfire added.
- rotations-20261204-1 (Robe of the Archmage press rule): mages still wear 14152; open.

## Open items for the next pass

- `tools/audit/rotations/req_apl_drift.py`, named in pass 97's report, is not in the repo (never committed).
  This pass checked drift by hand for the seven changed reqs only (rotations unchanged). Recreate the helper.

## Optional

None this pass.

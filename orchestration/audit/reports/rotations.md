# Rotations and resources: pass 104

- Master: a557c7f2e (last audited 27934e88d). Client 1.60.1.71309. Result: quiet (no new finding).
- Gate: 19 watched files: gear pick rework reqs (melee, Enhancement, hunters, bear, healers) and the Forever proc fixes in sim.

## What I checked

| Check | Result |
|---|---|
| `apl_logic_diff.py 27934e88d a557c7f2e` | 0 APL files touched |
| req rotations | None changed; `races/shaman__enhancement-water-shield.Dwarf.json` is new (copy of the base rotation) |
| req consumes | Goblin Land Mine (`fillerExplosive`) added to Fury, Arms, six rogues, Ret/Shock Ret/Sub Holy; Juju Power for melee and hunters; Sapper for BM |
| sim `.go` | no 1% spell miss floor under Forever; item chance-on-hit strikes (SpellFlagItemProcHit) set off no Judgement of Wisdom or chili; Holy Strength lands one batch window late; Juju Flurry / rage potions / Thistle Tea registration fixes. None changes APL behaviour. |
| open findings 20261206-1, 20261205-1, 20261204-1 | Not landed: Shadowmeld and 10455 lines still in the reqs (feral, rogues, Enhancement, Sub Holy Undead) |

## Land Mine timing (rogues)

The rogue APLs cast Land Mine (4395) only right after a main-hand swing (`autoTimeToNext >= swing - 0.4s`), a gate
from when the throw restarted the swing timer. Since EV-0088 (2026-11-25) it doesn't, and the reqs now carry the mine.
Variant: drop the swing gate, keep Slice and Dice active. rogue__combat-swords, paired 20k, 8 blocks:

| s0 | 120 s | 180 s | 300 s |
|---|---|---|---|
| 1e6 | -0.22 ±0.26 | -0.11 ±0.27 | +0.30 ±0.16 |
| 2e8 | +0.00 ±0.27 | +0.17 ±0.26 | +0.32 ±0.18 |
| pooled | -0.11 | +0.03 | +0.31 |

No gain at 180 s: the gate is harmless (it costs at most one swing's wait). Not a finding. Warriors and paladins
autocast the mine (no APL line), as before.

## Baseline

New `ref/rotations/baseline_a557c7f_3000it_seed424242.tsv` (68 rows). Against 86100bc: Enhancement +2.6 to +3.2%
(re-picked trinkets and waist, proc fixes), Ret/Shock Ret/Sub Holy and duties +1.5% (Land Mine), casters and hunters
within 0.02%. All moves trace to gear/consumable commits or sim fixes, none to a rotation.

## Optional

- None new. Older optional items stand in `passes/rotations.md`.

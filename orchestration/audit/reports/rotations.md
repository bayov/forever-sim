# Rotations pass 91 (2026-12-03T18:57:56Z)

Master 39c0f8df0 (last audited 3154d8c4e). Result: quiet (no new findings).

## What changed
- `apl_logic_diff.py 3154d8c4e 39c0f8df0`: 0 APL files touched.
- Non-test sim `.go` (19 files): Fengus' Ferocity +115 spell power (buffs.go); Dec 1 hotfixes (15 health per
  Stamina, +25% healing potions, leveling food/drink); Blackhand's Breadth mark always lands; Grimstitch 5P
  also discounts Death Mark; Fingers of Frost once per Blizzard wave / Cone of Cold cast; Chain Lightning always
  spends Clearcasting; Chastise allowed in Shadowform; Genesis covers Hurricane/Tranquility; demon crit comment.

## Do the changed mechanics reach a rotation?
- Chain Lightning (421/930/2860/10605): in no shaman req rotation. Enhancement rotations don't cast it.
- Cone of Cold / Blizzard: in no mage req rotation.
- Chastise: in no priest req rotation (all three priest presets are Undead).
- Hurricane/Tranquility: not in the Balance rotations.
- So no APL needs a re-search from these; the moves are stat/item effects.

## Regression (regress.py, old CLI 3154d8c4e05d vs new 39c0f8df0fc5, same reqs, 3000 it, seed 424242, |diff|>0.3)
| group | diff |
|---|---|
| paladin (all 10 builds) | +1.8 to +5.8 (Fengus SP) |
| priest shadow / shadow-holy / smite | +3.1 / +3.1 / +3.4 (Fengus SP) |
| warlock affliction / destruction_fire + duties | +3.1 / +3.6 (Fengus SP) |
| rogue (5 builds) | +4.7 to +5.7 (Undead Touch of the Grave on 15 HP/Stamina, Grimstitch 5P) |
| shaman enhancement | -1.3 to +1.8 |
| warrior | -1.2 to +2.6 |
| hunter BM/MM | +0.7 to +1.0 |
Warrior/shaman/hunter rows are within run-to-run desync of a 3000-it single seed; nothing unexplained.

## Checks
- Open findings: rotations-20261126-3 (Might of Shahram stuns the stun-immune boss) still open: no StunImmune
  check in sim/common/item_effects.go. rotations-20261112-1 (rogue poison swap) still open: reqs keep
  mainHandPoison DeadlyPoison / offHandPoison InstantPoison.
- Baseline refreshed: `ref/rotations/baseline_39c0f8d_3000it_seed424242.tsv` (68 rows) replaces baseline_1a6cd9c.

## Optional
- None new. Earlier optional items stand (see `passes/rotations.md`).

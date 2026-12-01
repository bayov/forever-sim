# Rotations pass 88 (2026-12-01T00:54:01Z)

Master 9c69e1c64 (last audited 56d0bfbc3). Result: quiet, no new findings.

## What changed
- 9c69e1c64 Revelation: the 2026-11-25 hotfix (sim/common/enchant_effects.go). An area spell rolls once per wave; a
  channel's first tick spends the charge and only that tick crits. No APL or req rotation changed (`apl_logic_diff.py`: 0 files).
- Shared run vs published: Shadow -16.6 (-1.9%), Shadow-Holy -15.5, Arcane -8.0, Affliction builds -4.7 to -4.9;
  everything else within ±1.6.

## Rotation checks (no APL references the Revelation aura 1248805)
Paired `ab.py`, 20k it, 8 blocks, CLI 9c69e1c64, B-A at 120 / 180 / 300 s:

| preset | variant B | S0 1e6 | S0 2e8 | pooled | A at 180 |
|---|---|---|---|---|---|
| priest__shadow | wait for Mind Blast (<=1.5 s) instead of Mind Flay while Revelation is up | -0.57 / -0.60 / -0.61 | -0.59 / -0.61 / -0.56 | -0.58 / -0.61 / -0.59 | 845.4 |
| priest__shadow | same, <=0.8 s | +0.01 / +0.01 / +0.01 | +0.00 / +0.01 / -0.00 | flat | 845.4 |
| mage__arcane | Missile Barrage Arcane Missiles not while Revelation is up | -2.27 / -1.87 / -1.92 | -2.33 / -2.00 / -1.95 | -2.30 / -1.94 / -1.94 | 826.1 |

Conclusion: no Revelation-aware rotation line pays; the current APLs stand.

## Open findings re-checked
rotations-20261126-3 (Might of Shahram stun), -20261122-1 (Shock Ret order), -20261112-1 (rogue poisons): none landed; still open.

## Baseline
Refreshed to `ref/rotations/baseline_9c69e1c_3000it_seed424242.tsv` (replaces ab3fff7). Against ab3fff7 many presets moved
(Affliction -24, Shadow -17, Survival -14, Demonology -11, ...); those span every master since ab3fff7, not only this pass.

## Optional / notes
- Not a rotation item, for the gear side: with channels now critting on one tick, whether Shadow and Arcane still prefer
  Revelation over their other weapon enchant was not re-measured here.

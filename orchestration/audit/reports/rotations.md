# Rotations pass 89 (2026-12-02T19:35:52Z)

Master 1a6cd9c6e (last audited 3523065f4, 48 commits). Result: findings (no new finding; one re-measured, one withdrawn).

## What changed
- `apl_logic_diff.py 3523065f4 origin/master`: 0 APL files. Req changes: the four Balance presets' talents only
  (5532220115001301--555203, push 114344 rework, 8d1932fb5/780bf73c3).
- Sim: Balance rework (Starlight Wrath, Moon and Stars, Eclipse gives Wrath 7/13/20% crit, Moonkin +10% Arcane/Nature),
  haste rules (gear haste counts once, melee/ranged), one elixir per stat, Windfury Weapon's attacks no longer roll the
  totem, Seal of Command and Shank roll it, Deadly Poison on AP, Death Mark, Decimation's bonus at any health,
  Arcane Blast stack order, Frostfire Bolt DoT, Blood Fury, item proc rates (Chief's Enforcer, Destiny, Crusader's Wrath).

## Baseline moves (3000 it, seed 424242, vs baseline_9c69e1c)
| preset group | move |
|---|---|
| warrior arms (4) | -7.3 to -7.6% |
| hunters (7) | -3.9 to -6.2% (Lone Wolf -6.2, MM -4.8 to -5.6, BM -3.9 to -4.7) |
| enhancement (4) | -2.6 to -2.9% |
| shock ret, feral, elemental, fury, affliction | -1.1 to -1.4% |
| paladin non-shock, combat swords | +2.1 to +2.3% |
| demonology (3) | +2.8% (Decimation) |
| rogue seal fate, mutilate | +3.3 to +3.9% (Deadly Poison) |
| balance | +5.3%; balance-wrath +9.3 to +9.5% |
New baseline: `ref/rotations/baseline_1a6cd9c_3000it_seed424242.tsv`. Cause attribution of the Arms and hunter drops is
for the results/mechanics auditors (no APL changed; they come from gear-proc and haste rules).

## Rotation checks (paired ab.py, 20k it, 8 blocks, CLI 1a6cd9c6e, B-A at 120 / 180 / 300 s, S0 1e6)
| preset | variant | B-A |
|---|---|---|
| balance | no Eclipse Wrath weave | -78 / -81 / -81 |
| balance | weave at Eclipse <= 1 (from <= 2) | -2.9 / -3.1 / -2.9 |
| balance | weave at Eclipse <= 3 | -10.2 / -11.0 / -8.6 |
| balance | no Moonfire upkeep | -66 / -67 / -65 |
| balance | no Insect Swarm | -44 / -46 / -46 |
| balance-wrath | no Moonfire upkeep | -71 / -72 / -73 |
| balance-wrath | no Clearcasting Starfire | -8.3 / -8.4 / -8.4 |
| balance-wrath | no Insect Swarm | -53 / -54 / -54 |
| balance-wrath | Starfire while Eclipse is up | +45 / +45 / +43 (not a finding: the build is Wrath-only by design, "for a moonkin that would rather not weave"; it becomes the Starfire build) |
| enhancement-level60 | Flametongue Weapon imbue with own Windfury Totem (open item) | -84 / -86 / -89 |
The Balance APLs hold after the rework. Both Balance builds now share one talent string; the Wrath-only build sits
57 DPS under the Starfire build at 180 s (781 vs 838). The Enhancement Flametongue-imbue open item is answered: it loses.

## Open findings re-measured
- rotations-20261112-1 (rogue poison swap), both seed sets: Seal Fate Daggers +6.7, Seal Fate Swords +2.2, Subtlety +1.1
  at 180 s; Mutilate now loses (-3.6), Combat Daggers -3.6. Severity high -> medium, fix narrowed (findings file).
- rotations-20261122-1 (Shock Ret HoW/HS order): +1.0 / +1.2 / -0.55 pooled; duty-crusader flat. Withdrawn to Resolved.
- rotations-20261126-3 (Might of Shahram stun): still open, sim/common/item_effects.go:551 unchanged.

## Optional (under the bar)
- Shock Ret: Hammer of Wrath then Holy Strike after Consecration, +1.2 at 180 s, -0.55 at 300 s.
- Subtlety poison swap, +1.1 at 180 s (inside the rogue finding).

## Not done this pass
- Warrior and hunter rotations not re-searched after their 5-7.6% drops (haste and proc changes); Arms rage thresholds are
  already a pending item. Paladin re-timing for the hasted GCD still pending. Windfury main-hand timing item still pending.
- Phase 0 trinket check per class still pending.
- Tool change: `tools/audit/rotations/ab.py` gained `--req-b` (side B on another request, for imbue/poison swaps).

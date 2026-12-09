# Report: tank_mechanics, pass 55

- master bdc5bc098 (from 55c54a4ed), 2026-12-09. Result: quiet.
- Why due: 4 watched files changed, all in 5d35304c4 ("Sim: six rules settled by the user's Forever logs").
- Client: 1.60.1.71346, unchanged since pass 54. Forum threads not re-read (no new build; last read pass 54).

## What 5d35304c4 changed for tanks (read in full: rage.go, target.go, reckless_swings.go, talents.go)

| Rule | Before | Now | Tanks reached | Verdict | Tier |
|---|---|---|---|---|---|
| Rage from hits taken, which of our modifiers count | stance only (Def 0.9) | every damage taken modifier, before armor and block (`ForeverDamageTakenRageModsAll`) | Prot warrior (Shield Wall, Stoneform, Defensive Stance), Feral tank | right; settled | 1 (user's logs: Shield Wall 0.411 vs 0.401 damage share, 289 blocked hits 1.000) |
| Mana-using attacker | full Rage | 0.57, its Physical specials excepted (`Target.uses_mana`) | none today: no tools/encounters boss sets it | right as a rule; boss flags open | 1 (user's logs, 363 melee / 217 spell hits) |
| Unbridled Wrath | damaging specials minus a list | white hit mask only (white, totem, Heroic Strike, Cleave) | Prot warrior 5/5 in all three presets | right; resolves 20261117-1 | 1 (user's logs; EV-0148 agrees) |
| Reckless Swings, Heroic Strike / Cleave | a charge a cast, landed or not | none if it misses every target | Prot warrior (if cast) | right | 1 (user's logs, 0 of 19) |
| Warrior Flurry | two swings within 0.5 s spend one | each white swing spends its own under Forever | no prot preset takes Flurry | right | 1 (user's logs, 345 of 353) |

standards.md 21 already carries the new rage rule. docs/tank_warrior.md and docs/tank_druid.md hold no stale claim
of the old rules (tank_warrior.md:491 is history).

## Tests

`go test -tags=with_db ./sim/warrior/... ./sim/druid/... ./sim/core/ ./sim/paladin/protection/ ./sim/shaman/warden/`:
all pass except TestForeverWardenTank (open finding 20261206-1, unchanged). New rules are pinned:
TestForeverShieldWallCutsRage (tank_warrior), TestForeverUnbridledWrathOnAbilities, TestForeverRecklessSwings*,
the Flurry tests and the mana-attacker test in dps_warrior/forever_mechanics_test.go.

## Open item (no finding: no source either way)

Which tank encounter bosses use mana. Under 5d35304c4 a mana-using boss's melee gives 0.57 of the Rage; every
tools/encounters/*.json boss gives the full amount. No tier 1 or 2 source says whether Ragnaros, Onyxia, Vaelastrasz
and the rest have a mana bar. A Forever raid log of a warrior tanking one would settle it (verdicts.md Open).

## Findings

- New: none.
- Resolved: tank_mechanics-20261117-1 (Unbridled Wrath on Sunder Armor), by 5d35304c4.

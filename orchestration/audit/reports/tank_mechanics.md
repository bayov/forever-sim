# tank_mechanics pass 51

- master 86100bc47 (last pass aae89c250), client 1.60.1.71309 (no newer build), result: quiet.
- Watched file changed: sim/shaman/talents.go (ec95bcc0e Flurry, 86e2e0f32 Maelstrom Weapon). Also read
  sim/core/spell_outcome.go (105545876), not watched but it reaches every tank preset through the raid Windfury Totem.
- Blizzard: not re-scanned this pass (no client change); the Dec 4 tuning thread's blue posts are still owed.

## Changes read

| Commit | Change | Tank presets reached | Verdict | Tier |
|---|---|---|---|---|
| 105545876 | Windfury Totem's strike under Forever uses outcomeMeleeSpecialHitAndCrit: no glance, no DW miss penalty; in front: miss, dodge, parry, separate crit roll, block | all 10 tankbench requests carry raid Windfury Totem (warrior, paladin, bear, Warden) | right; Rage and procs stay a white swing's | user's logs Nov 14 - Dec 1 (tier 1 logs), matches wowsims/forever |
| ec95bcc0e | Flurry ignores crits from spells with SpellFlagSuppressEquipProcs (item proc strikes) | none: no tank preset takes Flurry (pass 26); Warden's Iceblade Hacker Frost 1298414 is already SpellFlagNoProcs | no tank effect | user's logs (tier 1 logs) |
| 86e2e0f32 | Maelstrom Weapon's Lightning Bolt bonus multiplies Concussion instead of adding | none (Enhancement Lightning Bolt) | no tank effect | client aura 108 behaviour |

## Tests

- `go test -tags=with_db ./sim/core/ -run 'Windfury|Glanc'`: pass.
- `./sim/warrior/... ./sim/paladin/protection/ ./sim/druid/... ./tools/tankscore/`: pass (dps_warrior/windfury_totem_test.go pins the no-glance strike).
- `./sim/shaman/warden/`: TestForeverWardenTank still fails (block 0.048, parry 0.048, block value 56); open finding 20261206-1, unchanged.
- No test checks the totem strike's in-front table (block, parry) for a tank; the shared special outcome is covered elsewhere, so not a finding.

## Engine

- Attack table: the totem strike's only change; boss attack table, threat, Rage, tank sheet and tank score files untouched.

## New findings

- None.

## Open items

- Re-scan the Dec 4 tuning thread (t/2438971) blue posts; went live 2026-12-07.
- Open findings unchanged: 20261207-1 (Libram of Law untested), 20261206-1 (Warden test red).

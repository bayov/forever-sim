# tank_fairness pass 43

Master bebbff3ab (last: c71804655, pass 42 audited 30f899428). Due: watched `sim/core/racials_forever.go` changed
(a2fd6e654: Touch of the Grave no longer rolls on the cast of an area spell such as Consecration; a third trigger rolls
on hits an area spell deals at the moment of its cast, EV-0115 / EV-0116). Also in range: `sim/shaman/windfury_weapon.go`
(comment only, b701f8b3d).

Quiet. The rule applies to every Undead caster alike and is sourced from logs; it barely moves the tanks.

## What I checked

| check | result |
|---|---|
| tank preset races (`tools/tankbench/req/*.json`) | paladin x3 and warrior x3 Undead; bear Night Elf / Tauren; Warden Troll / Tauren (no Touch of the Grave) |
| tankbench, six scoring bosses, 3,000 iterations, seed 1, the six Undead presets | built with `--tags=with_db` from the audit CLI tree at bebbff3ab |
| warrior rows | identical to pass 41 (no area dot in its APLs) |
| paladin rows | within about 2 sigma of pass 41 (table below) |
| requests, boss files, presets | unchanged since pass 41 |

| paladin preset (own weight) | pass 41 | pass 43 | ± | TPS | DTPS |
|---|---|---|---|---|---|
| Max threat (w 1/3) | 4052.5 | 4060.3 | 3.7 | 1959 -> 1961 | 445 -> 444 |
| Balanced (w 1) | 3289.3 | 3289.7 | 6.2 | 1862 -> 1862 | 421 -> 420 |
| Max survival (w 3) | 1652.8 | 1659.0 | 14.7 | 1495 -> 1493 | 378 -> 379 |

Baseline `ref/tank_fairness/summary.tsv`: the paladin rows replaced with pass 43's; the rest are pass 41's (unchanged code paths).

## Ranking (unchanged)

Bear, Warrior, Paladin, Warden at every weight: Max threat 5663 / 4823 / 4060 / 3409, Balanced 4082 / 3658 / 3290 / 2156,
Max survival 2086 / 1893 / 1659 / -283. See `orchestration/fairness_tanks.md`.

## Open findings, still open (none fixed in the range)

- -20261126-3 paladin Max threat build beats Balanced at w 1: re-measured, 3346.6 against 3281.0 (two seeds, 3,000
  iterations), +66 (2.0%, was +54).
- -20261126-2 price coverage of tank and healer picks.
- -20261125-1 bear Max threat build beats Balanced at w 1 (+53, pass 41; bear unaffected this pass).
- -20261124-1 Stoneform only cast by the warrior APLs.
- -20261105-1 paladin never drinks its potion.
- -20261104-2 paladin takes about half the warrior's damage (user calls a, b, c).
- -20261104-5 legacy warrior_protection.json still read.

No new findings.

Reproduce: build tankbench in `/tmp/audit-cache/cli/<sha>/tree` with `go build --tags=with_db -o $AUDIT_WORK/tank_fairness/tankbench ./tools/tankbench`
(a plain build has no item db), then `tools/audit/tank_fairness/bench.sh <dir> 3000 1 tools/tankbench/req/paladin_protection_*.json`
and `summary.py <dir>`.

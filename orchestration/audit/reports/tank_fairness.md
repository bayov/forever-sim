# tank_fairness pass 44

Master fb177b9cb (last: bebbff3ab, pass 43). Due: 19 watched files changed in 17 commits: the 14 tank Phase 0 lists
(f430903bd, ring re-rank after Don Rodrigo's Band opened to both factions), `sim/paladin/{holy_talents,items,soc}.go`
and `sim/shaman/healing.go` (9855e5fac, hotfix follow-up), and `orchestration/standards.md` (standards 43, the
already-owned pick rule, user 2026-12-02).

Quiet. No tank request, gear set, APL or code path a tank preset uses moved, so nothing was re-benched.

## What I checked

| change | reaches a tank preset? |
|---|---|
| tank bis lists, finger re-rank | no: Don Rodrigo's Band is infeasible, ranked not picked; no `gear_sets` or `tools/tankbench/req` file changed for any tank |
| standards 43, owned items | "owned Dec 2" notes on the four Warden lists only (shaman owned); no owned pick, Warden gear sets unchanged. A user ruling, so the class asymmetry it allows is settled |
| Oath of Light 5 -> 60 min | Holy talent; tank paladins run 05005 / 04 Holy, fights 180 s, no effect |
| Libram of Law on Seal of Command | no tank request wears Libram of Law (272435) |
| Riptide mana (client 70790 costs) | healer spell, not in the Warden APLs |
| replenish category 60 s CD (gems, Healthstones, Demonic Rune) | Warden's only conjured is the Demonic Rune, which keeps its own 2 min CD; nothing else shares |
| Mana Well as periodic energize | changes Innervate scaling only; no tank Innervate |
| Shahram stun on stun-immune bosses, Frightalon's Weakening Disease | neither item in a tank set |

Baseline `ref/tank_fairness/summary.tsv` unchanged (paladin rows pass 43, the rest pass 41).

## Ranking (unchanged)

Bear, Warrior, Paladin, Warden at every weight: Max threat 5663 / 4823 / 4060 / 3409, Balanced 4082 / 3658 / 3290 / 2156,
Max survival 2086 / 1893 / 1659 / -283. See `orchestration/fairness_tanks.md`.

## Open findings, still open (none fixed in the range)

- -20261126-3 paladin Max threat build beats Balanced at w 1 (+66, pass 43).
- -20261126-2 price coverage of tank and healer picks.
- -20261125-1 bear Max threat build beats Balanced at w 1 (+53, pass 41).
- -20261124-1 Stoneform only cast by the warrior APLs.
- -20261105-1 paladin never drinks its potion.
- -20261104-2 paladin takes about half the warrior's damage (user calls a, b, c).
- -20261104-5 legacy warrior_protection.json still read.

No new findings.

Reproduce: build tankbench in `/tmp/audit-cache/cli/<sha>/tree` with `go build --tags=with_db -o $AUDIT_WORK/tank_fairness/tankbench ./tools/tankbench`
(a plain build has no item db), then `tools/audit/tank_fairness/bench.sh <dir> 3000 1 tools/tankbench/req/<preset>.json`
and `summary.py <dir>`.

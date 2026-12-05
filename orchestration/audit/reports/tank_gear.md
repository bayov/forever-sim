# tank_gear pass 25 (master fb177b9)

Changed watched file: orchestration/standards.md (owned-items rule: items our characters hold may be picks even if infeasible or over the gold line; phase0_check.py skips them). No tank list rule change.

Since bebbff3: tank lists moved only by f430903bd (ring re-rank, Don Rodrigo's Band) and 984ba9d81 (content notes); both audited in the 2026-12-04 findings.

| preset | list score | faction |
|---|---|---|
| warrior balanced / max threat / max survival | 3668.03 / 4820.24 / 1889.92 | Undead Horde |
| paladin balanced / max threat / max survival | 3295.98 / 4053.48 / 1660.41 | Undead Horde |
| bear balanced / max threat / max survival | 4058.83 / 5658.79 / 2038.66 | NightElf Alliance / same / Tauren Horde |
| warden balanced / max threat / max survival | 2167.33 / 3403.16 / -277.61 | Troll / Troll / Tauren Horde |

- phase0_check.py: 34 flags, all tank flags the same kinds as open tank_gear-20261126-4 (noise); no new kinds.
- Requests: all 12 tankbench requests wear exactly their gear set; no synthetic ids.
- Other faction sets (4 alliance copies, 1 horde copy): differ only in faction-reward slots; no pick locked to the other faction per phase0_content.json.
- No new findings.

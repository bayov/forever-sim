# healer_gear pass 24 (master fb177b9cb, no sims)

Changed since bebbff3ab: standards.md (item 43 owned-items rule), paladin_holy gear set and both requests (finger 18103 -> 22433 Don Mauricio's Band of Domination, from the ring re-rank f430903bd).

| spec | list score | requests wear set | notes |
|---|---|---|---|
| druid_restoration | 151.7 | yes | neck 22659 still out (open -20271127-2) |
| paladin_holy | 145.88 | yes | ring changed; goldPerDps 1225.5 under line 2364.1; no modelled effect needed |
| priest_discipline | 134.28 | yes | unchanged |
| priest_holy | 157.67 | yes | unchanged |
| shaman_restoration | 151.1 | yes | unchanged |

phase0_check.py: only healer flag is the druid neck. No synthetic requests. Other-faction sets untouched by this diff. Lists were re-scored on sim 185c0b6f2a8c, so -20261126-1 (carry gap) not re-measured this pass.

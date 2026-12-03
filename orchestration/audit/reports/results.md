# Results pass 119 (master 39c0f8df0f, 2026-12-03)

Shared run (68 requests, 20k, seed 1) vs published (report re-sim 4f9d0c887): 46 of 68 moved over 0.5, all positive and small
(largest +6.2, +0.74%): rogues +5 to +6, paladins +3 to +5, warlocks +3 to +4, priests +3, warriors/hunters/mages under +1.

Cause, from commits since 4f9d0c887 that touch sim/: Fengus' Ferocity +115 spell power under Forever (fca2024a8, client 71091),
Grimstitch 5P also cheaper Death Mark (33f88f99b, client 71037). The Dec 1 hotfix (08ddfa19d: 15 health per Stamina, +25%
potions) moves only Undead presets, as its message says; 5f088bfe2 (+20% outdoor mob damage) is leveling only.
Paired 20k seed 1, binary at 4f9d0c887 vs master, same request:

| build | old | master | move |
|---|---|---|---|
| rogue__combat-daggers | 845.7 | 851.4 | +5.7 |
| paladin__level_60 | 953.5 | 957.8 | +4.3 |
| warlock__affliction | 930.5 | 933.6 | +3.1 |
| priest__shadow | 845.1 | 848.2 | +3.1 |
| warrior__fury | 976.5 | 977.4 | +0.9 |

Requests are unchanged since 4f9d0c887, so the report needs a re-sim for these moves (no finding; same as the usual lag).
Enhancement is within noise of published; results-20261203-1 (old ring/boots in four requests) is still open, unchanged.
Not rerun this pass: regen.py drift, unread_fields.py.

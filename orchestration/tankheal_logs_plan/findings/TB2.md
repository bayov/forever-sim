# TB2 findings: per-hit audit of tank abilities, logs vs own-gear sims (cache only, 0 WCL points)

Tool: `tools/warcraftlogs/wcltank_hits.py` (worktree agent-aa54bcd83ecc8aa51, uncommitted file; subcommands `extract`, `compare`, `stacks`).
Run: `extract log_tanks.json -o hits_logs.json` then `compare hits_logs.json tankheal/tank/logsimdump -o hits.md --flags-json flags.json`.
Full table: /tmp/claude-0/s/770519810663/scratchpad/impl/TB2/hits.md (per class: normal-hit size, crit %, crit multiple, glance %, tick size, per-cast, flags; plus log abilities the sim never uses).
Data: 52 log tank-kills (26 warrior, 13 paladin, 13 bear; no Warden shaman in the logs), each paired with its own-gear sim (logsimdump, 300 iterations). Normal hit = no crit, not blocked, boss targets only. "adj" = before armor: log mean `unmitigatedAmount` against sim mean / sim armor kept. No Warden shaman exists in the logs, so none audited.

## Headline numbers (log/sim, after armor, n = log normal hits, SE over tank pairs)

| ability | log/sim adj | n | note |
|---|---|---|---|
| Shield Slam (Block Value, no AP) | **1.01** ±0.01 | 328 | matches; also implied log BV = sim sheet BV +9 (median of 23 tanks) |
| Heroic Strike | 0.94 ±0.01 | 371 | AP signature |
| Revenge | 0.92 ±0.01 | 188 | AP |
| Warrior white (Melee) | 0.93 ±0.01 | 366 | AP |
| Warrior Windfury hit | 0.95 ±0.01 | 282 | AP |
| Thunder Clap | 0.98 ±0.02 | 137 | ok |
| Bear Maul / Primal Bite | 0.91 / 0.92 ±0.01 | 198 / 129 | AP |
| Bear Lacerate hit | **0.76** ±0.04 | 250 | stacks, see 2 |
| Bear Lacerate tick | 0.92 (raw 0.80) | 415 | |
| Bear white | 0.81 ±0.11 | 122 | noisy |
| Paladin Holy Strike | **0.85** ±0.03 | 179 | Holy |
| Paladin Judgement of Fury | **0.79** ±0.02 | 118 | Holy |
| Paladin Seal of Fury | **0.80** ±0.02 | 598 | Holy |
| Paladin Consecration tick | **0.86** ±0.02 | 855 | Holy |
| Paladin Holy Shield | **0.92** ±0.04 | 235 | Holy |
| Paladin white (Melee) | **0.81** ±0.03 | 278 | see 5 |
| Thorns / Retribution Aura (all classes) | **1.6-2.1 / 2.1-2.6** | 229-568 / 45-133 | see 1 |

Crit multiples match (2.00 physical and Holy specials, 1.50 Holy Shield, bear 2.2): no coefficient issue there.

## Findings, ordered by importance

1. **Curse of Recklessness does nothing in the bench (the CoR "bench choice" claim in tank_behavior gap 4.2 is moot), and the logs disagree with the sim's rule.**
   Sim dump boss auras: `Curse of Recklessness uptime 0.0`. `sim/core/debuffs.go:1133-1138` (comment) and `:1176` put CoR and Faerie Fire in one `minorArmorReductionEffectCategory` (505 each), so only one counts: the bench's boss armor is 3625 - 2250 - 505 = 870, kept **0.863**, not 0.938 as with CoR stacked. Logs: median kept 0.82 (warriors), 0.85 (paladins), 0.89 (bears); of 50 tank-kills 14 are >= 0.90 (CoR on top of FF, the 0.942 cluster = FF 505 + CoR 640 on 3731 armor). So real raids stack CoR and FF and CoR is 640 (Classic's value), against the sim's "Forever CoR no longer stacks with FF, 505". Either the sim's exclusivity comment is wrong (logs show stacking in ~28% of kills; a rule of "doesn't stack" is contradicted) or the logs' casters run something else; needs a rule decision (tank_rules / user). Effect size: kept 0.863 vs 0.960 = bench physical hits 10% below a CoR-stacked raid, 1.4% above the no-CoR log median (0.849). Verification asked for: white kept 0.849 without CoR / 0.942 with CoR reproduces (per-kill medians 0.82-0.89 here include Sunder ramp, and boss armor 3625 in the sim vs 3731 in the logs).
2. **Bear Lacerate hit 0.76: stacks, not a rule.** `sim/druid/bear_attacks.go:150,203`: hit = 0.2 x min(existing+1, 5) x weapon. Log bears' hits used a mean of **4.10** stacks (`wcltank_hits.py stacks`: 461 hits, 300 at 5 stacks, 42 at 2, 45 at 1), against the AP ratio 0.91 of Maul: 0.76/0.91 = 0.84 implies the sim's bear averages ~4.9. The sim's near-permanent 5 stacks is ideal play (log bears cast Lacerate 19/min vs 22.8). **No fix; document** (TB5).
3. **Holy damage is 8-21% below the sim across every Holy ability (JoF 0.79, SoF 0.80, HS 0.85, Consecration 0.86, Holy Shield 0.92), consistent with spell power, not a coefficient.** Log amount/unmitigated (the spell-power part) is 1.42 HS, 1.38 SoF, 1.32 JoF, 1.35 Consecration, 1.17 Holy Shield; the sim's implied bonus is 1.6-2.1x the logs' on all of them (the same ratio everywhere = a stat gap, a wrong coefficient would differ by ability). The bench paladin carries Flask of Supreme Power + Greater Arcane Elixir (`tools/tankbench/req/paladin_protection_*.json` consumes) while 11 of 13 log paladins ran Flask of the Titans and 2 of 13 an arcane elixir, plus Improved JotC in the bench raid. Under the ideal-play ruling this is the bench's choice and is right if the flask search picked it; but the Holy rate of the paladin's score (and its 0.64 DPS ratio) is partly this. **Handoff**: re-run the log paladins' own-gear sims with their consumables (Titans, no arcane elixir); if Holy lands within 5% the rules are right (TB4/TB9 can use it).
4. **Thorns and Retribution Aura are 1.6-2.6x the sim's.** `sim/core/buffs.go:860-884`: Forever Thorns = base 18, the comment says the hit also has 6% of the druid's spell power "we don't know it so use base"; logs show 33-37 a proc (+15-19 = ~250-310 spell power). Retribution Aura: `buffs.go:812-816` raid copy has bonusCoefficient 0; logs 42-56 vs 20-23. Cause: missing spell-power term (druid/paladin raid caster SP). Small (about 17 DPS each per tank at one swing/2.2 s; ~3% of a tank's damage and threat) but they are all tanks, ideal play too. Fix idea (tank_rules): give raid Thorns/Retribution a nominal caster SP in the bench (ideal raid: ~300) or scale by a raid parameter. **FIX candidate, small.**
5. **Crit rate below the sim on every ability, by 1-11 points.** Crit % log (sim): warrior white 20.5 (24.4), Shield Slam 16.5 (20.3), HS 18.8 (20.9), Revenge 20.0 (20.7); paladin white 18.0 (23.6), HS 13.1 (17.9), JoF 11.3 (17.7), SoF 13.3 (17.7), **Holy Shield 8.9 (20.0)**; bear Maul 23.8 (27.1), Lacerate 24.0 (26.6), Primal Bite 18.4 (27.0, n 148). SE about 1-2 points. Candidates: raid crit buffs in the logs (Leader of the Pack up 55% of warrior kills, Trueshot 47%, Moonkin 20%; the bench keeps all, per the ruling), and `sim/core/spell_result.go:325-332`: SpellCritChance has the level-63 suppression commented out ("TODO Classic verify crit suppression"), which affects the spell rows (Holy Shield, JoF, SoF). Holy Shield's 8.9% vs HS's 13.1% in the same logs is the clearest case. **Handoff to tank_rules (crit area)**.
6. **Physical AP-scaled hits are 6-9% below, Block-Value and flat ones match.** Shield Slam 1.01 but HS 0.94, Revenge 0.92, white 0.93, WF 0.95, Maul 0.91, Primal Bite 0.92: the bench's tank buffs (Juju Might/Power, Mongoose, Battle Shout improved, Trueshot, LotP 100%) against the logs' partial coverage (Battle Shout 85%, LotP 55%, Trueshot 47%). Raid buffs are kept under the ruling: **document only**.
7. **Glance rate 4-5 points higher in the sim** (share of hit+crit+glance): warrior 49.1 vs 45.3 (n 3,000+), paladin 52.5 vs 48.6, bear 48.4 vs 43.5; glance size matches the normal hit ratio (0.92 / 0.82 / 0.83). `sim/core/target.go:470` BaseGlanceChance = 0.1 + (defense - skill)*0.02 capped at 0.4; the sim's cap is 40% for everyone while log tanks with weapon skill above 300 would glance less. It moves white damage only a little (glance mult ~0.7): **MEASURE** weapon skill in logs before touching.
8. **Paladin white swing 0.81 while the paladin's Windfury hit (same AP) is 0.92**: a 10% gap not explained by AP. n = 278 (WF 80). Unresolved, check the sim's paladin white weapon damage (Seal of Fury's bonus applied to the swing?) before TB5.
9. **Cast sets differ (rotation, not per-hit; execution notes for TB4/TB5)**: log warriors Cleave 201 hits in 8 of 26 kills, Rend 93, Execute 47, Shield Bash 32 (none in the sim); log bears Swipe 115 in 8 of 13 (the sim never Swipes: a rotation question, Swipe 174 a hit); log paladins Seal of Righteousness 127 in 3 of 13 (the sim only Fury). The log sets are not ideal single-target play, so keep out under the ideal-play ruling, but Swipe could beat Maul under some rage regimes: ask the rotation owner.
10. **Per-cast ratios (log damage / casts) come out 0.58-0.93** for the same hit sizes: the biases the plan noted (casts counted on every target, damage only on bosses, non-boss phases): not used for flags. Holy Shield per-cast reads 1.28 (13 vs 66 "casts": the sim's Holy Shield action counts the aura cast and procs differently).

## Flag list (outside +-5%, n >= 30)

Real rule/bench items: CoR/FF exclusivity (1), Thorns, Retribution Aura (4), crit rates (5), glance rate (7), Holy abilities (3, consumables), paladin white (8). Explained, no change: Lacerate stacks (2), AP hits (6). Also flagged by the script but low n or procs: Frostbolt 0.73 (paladin, 20), Windfury Totem druid 0.94 ±0.11, Thorium Shield Spike 0.85 (warrior, 129, unarmored shield spike).

## Verified right

Crit multiples, Shield Slam (formula 655 + 2 x BV, matches), Thunder Clap, Holy Shield crit multiple 1.5, armor formula `1 - A/(A+400+85L)` (`sim/core/spell_resistances.go:120`): the bench's kept 0.863 matches Shield Slam's implied pre-armor.

## Memory-worthy
None from memory; nothing stored for this task.

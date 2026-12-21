# Tank rules against the logs: decisions and tasks (area tank_rules, prefix TR)

Inputs: tank_compare.md and its data in `tankheal/tank/` (avoid.json 149 tank-kills / 6,466 swings, log_tanks.json 52
full profiles, adump/ the own-gear sheets, stats.json the own-gear requests' stat stages). My checks are the scripts
`/tmp/claude-0/s/770519810663/scratchpad/tr_*.py` (tr_dodge.py, tr_boss2.py, tr_ht.py, tr_cond.py, tr_pmiss.py,
tr_ptal.py; they read the WCL cache with `wcl.SITE='forever'` and spend no points).

## Decisions

### Gap 1, boss crit: FIX (raid bosses), ASK (elites)

**The logs settle the test docs/tank_sim.md asked for, and the ruling ("go with Forever's until a log confirms it",
tank_sim.md:31) says to follow them, so this is a FIX, not a ruling to overturn.**

My recheck of the expected rates (Classic: 5% + 0.04% x (315 - Defense) = 5.6% - 0.04% x bonus Defense; table order
miss, dodge, parry, block, crit, crush, hit, as `newWeaponAttackTable` and `tank_sheet.go` have it):

| Class | Swings | Log crit | Classic at own Defense, table not full | What pushes crits off |
|---|---|---|---|---|
| Druid | 1,510 | 3.11% ± 0.45 | 3.03% | nothing: coverage ~35% |
| Paladin | 1,576 | 1.52% ± 0.31 | 1.22% (mean Defense 410) | nothing: miss+dodge+parry+block ~68% even with Holy Shield |
| Warrior | 3,380 | 0.62% ± 0.14 | 2.78% | Shield Block: with it up block is ~87%, so the table is full and crit, crush and hit all go. The logs' warriors crush 3.4% (excluding the two odd bosses below), i.e. a full table ~23% of swings; 0.23 x 2.79% = 0.64% |

Paladins by Defense: 2.96% at 350-399 (Classic 2.20%), 0.61% at 400-439 (0.74%), 0/378 at 440+. Excluding the two
odd bosses: druid 3.3% vs 2.94%, paladin 1.8% vs 1.06%, warrior 0.5%. Forever's rule (0 past 315 Defense) is out
for all three (p ~ 0).

**Reconciling the leveling evidence.** Leveling (notes.md:127): normal mobs 1-5 levels over us crit 4 in 745 (0.54%),
where Classic gives ~5.6%. Raid bosses 3 over crit at Classic's rate. Same level gap, different rate: the rule goes by
the mob's **classification** (normal vs boss), not the level gap. The sim's Target has no classification. Every
Forever raid boss is level 63 ("??"), and no normal mob a level-60 player meets is, so level >= 63 is an exact proxy
for "raid boss" today. Elites and dungeon bosses (levels 55-62) are unmeasured (ASK 1).

**Boss abilities.** The 52 full profiles show 0 crits in ~300 physical boss abilities (Rupture, Vicious Bite, Shoot,
Storm Leap, Charged Shot). Classic's table expects ~3, so p ~ 0.04: weak. Spells never crit (n ~ 800). Recommendation:
keep the one table for melee abilities (Classic: they share it), say in the doc that this is unconfirmed, and have
the TR1 implementor count ability crits on the 149-kill avoid set's kills if any are cached (free).

**Defense's value.** A level 63 boss's crit-immune Defense goes from 315 to 440. Bears and Wardens can't push crits
off, so for them every point to 440 is a stat again. Warriors push crits off in Shield Block, and paladins partly in
Holy Shield, so it's worth less there. The compare's `-classic-crit` bench (crit_impact.txt) has every preset losing
(Warden Balanced -75, Max survival -129; bear Max survival -63; plate -8 to -20), with no change in order at the
shipped gear. The presets were searched with Defense worth ~0 past 315, so the gear and talent search has to run
again (GEAR, a cross-area task).

**Who it touches.** The tank bench and sheet ("No crit at" 440), healbench, the healer scores (crit spikes on the
tank), the DPS Report's Tanking and Healing modes (stale anyway), raidDamage melee events on non-tanks (e.g.
Dusksong's Melee 1, 1% of non-tank damage). The leveling and dungeon sims don't change (no level-63 attackers).
The DPS mode changes only where a level-63 boss swings at a player: the report hashes will say.

### Gap 3, dodge above the logs: DOCUMENT (a request artifact, not a rule bug). One FIX in the tooling.

- **The dodge formula is right.** At each log tank's own combatantinfo agility (taken at the pull, Mongoose
  included for the 61% who had it), the sheet's dodge matches. Warriors: 14.5% log vs 14.2% sheet (n=2,469). Druids:
  26.0% vs 26.4% (n=1,196). These counts leave out two non-bench bosses, below. So base dodge, 0.05 dodge an Agility
  (base_stats.go:217), Defense 0.04% (character.go:392) and the -0.6% level gap all check out.
- **Where the 2.3-2.7 points come from.** The requests' agility is 42-51 above the log tanks' (mean; median 27).
  The requests' raid-buffed agility (Grace of Air, Kings, Gift of the Wild) already matches the logs' total at the
  pull (median difference 0-3.5), and the request then adds Elixir of the Mongoose (+27 with Kings), which only 61%
  of log tanks wore. Grace of Air shows on 0 of 52 log tanks, while Windfury Totem hits show on 50 of 52 (one air
  totem a shaman). So the real tanks' agility comes from buffs the bench doesn't name. The total agrees, so this is
  no rule to fix. ASK 2 covers it.
- **Miss is 1.6-2.2 points over the logs** on single-wield bosses: warriors 7.6% log vs 9.2% sheet, druids 6.9% vs
  9.1%. The sheet carries Insect Swarm or Scorpid Sting at 100% (2% off the boss's hit, exclusive,
  `debuffs.go:1523-1557`). The logs' raids keep Insect Swarm up 36% (median) and never Scorpid Sting. At 0.36 x 2%,
  the sheet gives 8.0% and 7.7%, which matches. This is part of the raid's debuffs (ASK 2), not a rule.
- **Two bosses miss far more:** Tracker Stillwind 26.9% (sheet 9.2%, n=420, every class), Time-Lost Battalion 13.9%
  (n=1,240). That looks like dual wield (+19% white miss) or a debuff. Neither is a bench boss, but they inflated the
  compare's class miss rates and hid the Insect Swarm effect. FIX in the tooling (TR3).
- **Paladin: miss +2.9 ± 1.0 (12.7% vs 9.7% expected at 36% Insect Swarm), dodge -1.7 ± 0.9 at their own agility.**
  Miss plus dodge (23.7%) agrees with the sheet's (22.4%) within noise. Checked and ruled out:
  - absorbs and immunes: the misses are hitType 0 with 0 amount and no absorb; only 1 immune (Divine Shield) in 396
    swings.
  - the paladin's auras, up against down: Holy Shield, Seal of Fury, Shieldsworn, Iron Creed, Redoubt, all z < 1.3.
  - talents: none with z > 1.
  - the spread over 27 players is broad; Soulforge Handguards come up at z 3.0 but confounded with Defense. Its
    tooltip is +3% block and +10 Defense, with no miss.

  It moves nothing scored: the paladin's kit doesn't care whether a swing missed or was dodged. DOCUMENT, with an
  optional cheap data task (TR4).

### Other rule-level items in tank_compare.md

- **What matches** (armor 0.84-1.03 of the own-gear sim's hits, block amounts 102/96 and 76/80, a bear's crush
  15.0%/15.0%, parry within 0.7): rules confirmed. DOCUMENT them in tank_sim.md as the 2026-12-21 log check.
- **The raid's debuffs on the boss** (TC 0.52, Demo 0.39, Roar, CoW and Scorpid ~0, Insect Swarm 0.36 against the
  bench's 100%) are environment, not rules. The encounters back their damage out through the bench's debuffs, so
  hit sizes and swing speed still match, but the 2% miss doesn't get backed out. ASK 2.
- **Druid and paladin white DTPS above their own-gear sims:** gap 1 explains it. TR1 should close the druid's (see
  its verify step).

## ASK the user

1. **Elites and dungeon bosses' crit** (the dungeon sim, dungeon healing, any level 55-62 elite). Options: (a) keep
   Forever's rule for anything below 63 until measured; (b) treat every elite as Classic's. **Recommend (a) plus
   TR2's measurement.** The leveling logs rule Classic out for normal mobs, and nothing yet tells elites apart.
2. **The bench's raid environment.** It buys +2.2-2.5% dodge (consumables and buffs past the logs' agility) and
   +1.2% miss (Insect Swarm or Scorpid Sting at 100%) over what real tanks have, and the encounter fit doesn't back
   that out. Options:
   - (a) keep the full raid as the scored setup, as the DPS presets play with full buffs, and say so in the report's
     Method text;
   - (b) also offer a "logs' raid" bench option (Insect Swarm 0.36, Scorpid Sting off, TC 0.5, Demo 0.4, Roar and
     CoW off) as a sensitivity run;
   - (c) make (b) the score and re-fit all four encounter files through it, which touches the healers' encounters
     too.

   **Recommend (a) now, (b) later if wanted** (TR5, M). (c) moves white damage taken by 1-2% and avoidance by ~1
   point for every tank alike, which isn't worth re-fitting the shared encounters for.

## Tasks

| id | title | owns | depends | size | report? |
|---|---|---|---|---|---|
| TR1 | Raid bosses crit at Classic's rate | sim/core/target.go, proto/common.proto (Target), sim/core/stats/stats.go, tools/tankbench/main.go, tools/dps_report/timing_cli.py, new sim/core/boss_crit_test.go, sim/warrior/tank_warrior/forever_test.go; shared docs: docs/tank_sim.md (sections "Forever's boss crit", "What tanks gear for", rulings line 31, open item 1090), docs/healing_sim.md:64, docs/tank_warrior.md:28, docs/tank_paladin.md:136, notes.md:127 | none | S | yes (Tanking, Healing; DPS if hashes move) |
| TR2 | Measure elite and dungeon-boss crit | new tools/warcraftlogs/wcltanks.py `trash` mode or a tools/logcheck flag; notes.md:127 | TR1 (for the override path) | M | no |
| TR3 | wcltanks compare: by boss, at the log's agility, debuff miss, per-swing buff state | tools/warcraftlogs/wcltanks.py (cmd_avoid, cmd_compare, new per-swing mode; shared with tank_behavior's TB1) | none | M | no |
| TR4 | Paladin miss/dodge split: more data (optional) | scratch plus one paragraph in docs/tank_paladin.md | TR3 | S | no |
| TR5 | "Logs' raid" bench option (only on ASK 2 (b)) | tools/tankbench/main.go (flag), tools/tankbench/req_logs/*.json or a flag-built debuff set; docs/tank_sim.md Encounters | ASK 2, TR1 (same main.go: run after) | M | no (sensitivity only) |

**TR1 spec.** In `newWeaponAttackTable`'s NPC branch (target.go ~519-527), under Forever a level >= 63 attacker keeps
Classic's base crit (`0.05 - levelDelta`, 5.6% against a level 60 player). A lower attacker keeps Forever's
`-levelDelta`. `classic_crit` still forces Classic's at any level. A new `Target.forever_crit` bool forces Forever's
(field 16, plumbed like classic_crit at target.go:225), so the old numbers can be reproduced. The bench's
`-classic-crit` becomes `-forever-crit` (update timing_cli.py BOOL_FLAGS). Comment it with the counts above.
Tests:
- the attack table: a 63 attacker against a 60 player at bonus Defense 0, 100 and 140 gives 5.6%, 1.6% and 0;
  a 62 attacker 0.4% and a 60 attacker 0;
- the tank sheet's `DefenseCritImmune` is 440 against a level 63 boss;
- forever_crit and classic_crit override as described;
- `forever_test.go`'s ClassicCrit cases still pass.

Rewrite the docs: "Forever's boss crit" becomes "settled 2026-12-21 for raid bosses" with the table above, the
leveling reconciliation (classification, with level 63 as the proxy), the abilities' 0 of ~300, and elites still
open. Fix the gear table row (Crit immune 440). The tank_paladin and tank_warrior lines (Eye for an Eye, crit
Enrage) say they're now live and name the owning designer.
Verify:
- `go test ./sim/core/... ./sim/warrior/... ./sim/paladin/... ./sim/druid/... ./sim/shaman/...`;
- the report hash test, listing the hashes that move;
- rerun the compare's own-gear log tanks (`tankbench` on tankheal/tank/treq with `-dump`): sim crit druid ~3.0%
  (log 3.11 ± 0.45), paladin ~1.2-1.5% (1.52 ± 0.31), warrior <= 0.9% (0.62 ± 0.14);
- druid white DTPS per tanking second moves toward the logs' on all four bosses.

**TR2 spec.** Find whether elites and dungeon bosses crit at Classic's rate. Route A (WCL, costs points): the boss
swings of elite trash fights (level 61-62) on tanks in the already-cached Hyjal reports, one DamageDone-as-Enemies
query a fight, counted by tank Defense as avoid does. Budget it within the shared 1000 points an hour. Route B (the
user's machine, free, needs it attached): the user's dungeon logs via `tools/dungeon_logs/extract.py` or
`logcheck -mobs`, swings on the party by mob NPC id, the NPC's classification joined from the mob database. Settle it
with ~300 swings at +2 or +3: Classic expects ~16 crits, Forever ~1. If elites are Classic, follow up with
classification on Target (the dungeon sim sets classic_crit on its elites), a new task.

**TR3 spec.** In `wcltanks.py`'s avoid and compare tables:
- split the outcome table by boss, and flag a boss whose miss is over 2x the sheet's (Tracker Stillwind,
  Time-Lost Battalion);
- add "sheet dodge at the log's agility" (sheet dodge - (final agility - combatantinfo agility) x 0.05%, from the
  stats breakdown);
- add the expected miss at the logs' Insect Swarm uptime;
- print the crit table by Defense bucket and with Shield Block up or down;
- **per-swing buff state (user, 2026-12-21):** read each tank's own aura events (applybuff/removebuff and
  refreshes, sourceID = the tank, plus the combatantinfo auras at the pull) and rebuild, for every boss white
  swing, which buffs were up at its timestamp. Use the buffs' known stats to get the tank's agility (and so
  sheet dodge), Defense and block chance at that swing: Elixir of the Mongoose, Kings, Mark/Gift of the Wild,
  agility and dodge procs (trinkets, enchants such as Crusader if a tank wears it), Shield Block, Holy Shield,
  Barkskin, Frenzied Regeneration's state, and any other aura the tanks show. Totems leave no aura events on
  Forever: treat Grace of Air as unknown and give the result with and without it. Then compare log vs sheet
  dodge, miss, block and crit swing by swing (sum of per-swing expectations against the observed outcomes),
  overall and split by buff state (e.g. Mongoose up vs fallen off, Shield Block up vs down). Report whether the
  pull-snapshot result (warrior 14.5 vs 14.2, druid 26.0 vs 26.4) holds and the paladin miss/dodge split.
  Fetch only the aura events the cache lacks, within the shared WCL budget (at most 350 points an hour, never
  retry a 429); say the points spent.

Verify: the snapshot parts reproduce this file's numbers from tankheal/tank/ with no API calls; the per-swing
part gives the same totals as the snapshot when every buff is held at its pull state.

**TR4 spec.** Run `wcltanks avoid` on more paladin kills (cheap: one query a kill, cache-first) to reach ~3,000
paladin swings, split the excess miss by Holy Shield, Seal and Righteous Fury uptime at each swing, and by gear set.
If it holds, ask for an in-game paladin character sheet (Dodge on the sheet) to check the paladin's agility to
dodge. Only then MODEL.

**TR5 spec.** On ASK 2 (b): a `-raid-logs` bench flag that sets the request's debuffs to the logs' uptimes. Check
whether the proto's debuffs take uptimes; if not, the scaled ones stay out. Report it beside the score, not in it.

## Waves

- **Wave 1 (parallel):** TR1, TR3.
- **Wave 2:** TR2 and TR4 (after TR3 for TR4), and TR5 if the user picks (b). Cross-area, after TR1:
  - **GEAR**: tank_behavior's gear and talent re-search of all 12 presets with Defense alive to 440, together with
    their rotation retunes, so the search runs once;
  - the healer areas' re-score of the healer presets on the crit-bearing tank damage;
  - the stand-in healer's healing needed moves with TR1, and the healers' bench uses the same encounters.
- **Wave 3:** regenerate the DPS Report's Tanking and Healing modes after GEAR and the healer re-scores (skill
  regenerate-dps-report, then `make dps-report-deploy`).

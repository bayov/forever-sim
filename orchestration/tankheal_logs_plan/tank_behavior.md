# Tank behaviour vs Warcraft Logs: what to fix and how (area tank_behavior, prefix TB)

Inputs: tank_compare.md gaps 2, 4, 5, "The raid's debuffs on the boss", and heal_compare.md G12 where it touches the
tank bench. Checks run for this design (scripts and outputs in
`/tmp/claude-0/s/770519810663/scratchpad/tankheal/plan/`: `tb_dmg.py`, `armor_scan.py`, `tb/run1.txt`, `tb/run2.txt`,
`tb/dump/`).

## Decisions per gap

### Gap 2: paladin Holy Shield 64% (log, while tanking) vs 96% (sim) — DOCUMENT + ASK Q1 (execution)

No rule lets the sim's paladin do what a player can't:
- Holy Shield (`sim/paladin/holy_shield.go:48-135`): 4 charges, 10 s duration, 10 s shared category cooldown (931),
  on the GCD, 240 mana at rank 4. Matches the client rows (docs/tank_paladin.md:97-98, "client | right").
  The log's cast lasts as long as the sim's (9.2 s vs 9.7 s a cast), so charge use is the same.
- Judgement (20271) is off the GCD and doesn't consume the seal (client, tank_paladin.md:96; `judgement.go:24`
  `SpellFlagCastTimeNoGCD`); Swift Judgement too. Consecration 8 s/8 s, Holy Strike 6 s with Shieldsworn, seal 30 s.
- **GCD budget**: perfect play needs Holy Shield 6 + Holy Strike 10 + Consecration 7.5 + seal ~2 = 25.5 GCDs/min of
  40 (64%). The sim casts 23.9/min, the logs' paladins ~18.7/min (4.2 + 7.6 + 4.9 + ~2). Neither is GCD-bound.
- **Mana**: the logs' paladins waste 0-11% of their mana at full (tank_compare gap 2), so they could afford more.
- The APL (`tools/tankbench/req/paladin_protection_balanced.json`) has reaction 200 ms, no queue delay, casts on cooldown.

So it's execution (players' priorities: Judgement 3.8/min vs 8.6, Holy Shield every 14 s). Ideal-play policy keeps the
preset; the size of what rests on it is the question Q1.

### Gap 4: log tanks deal 0.64-0.89 of the own-gear sim's damage — split; one FIX in the compare tool, two rule checks, a bench choice, the rest execution

Own-gear sim vs log, medians over the 52 tank-kills (`tb_dmg.py`):

| | Warrior (26) | Paladin (13) | Druid (13) |
|---|---|---|---|
| DPS ratio while tanking | 0.89 | 0.64 | 0.69 |
| Damage a cast, log/sim | Shield Slam 0.75, HS 0.87, Revenge 0.89, white 0.68 | Holy Strike 0.69, Consecration 0.62, white 0.69 | Lacerate 0.84, Primal Bite 0.73, white 0.60 |
| Casts/min while tanking, log/sim | SS 7.6/9.6, Sunder 11.5/15.7, HS 12.9/10.9 | HStrike 7.6/9.3, Consec 4.9/6.7, HShield 4.2/5.9, Judg 3.8/8.6 | Lacerate 19/22.8, Maul 16.6 (11.1 on Anara)/22.8, PB 7.0/9.5 |

(damage per cast is over the kill and the log's casts count every target, so it's biased low a little for the logs.)
What makes up the gap:

1. **FIX (tool): the compare's sim side drops glancing blows.** `tools/warcraftlogs/wcltanks.py:593-596` maps the
   sim's `OtherActionAttack` hits/crits/parries/blocks but not `glances` (40% of white swings: warrior Dusksong dump,
   3,689 of 9,266). So the sim's "own white" shares are of 60% of the swings: sim crit 27.7% (warrior) looks 10 points
   over the log's 17.7%, parry 14.7% vs 6.2%. Re-based on all swings the sim reads crit ~22%, parry ~5.7%. Also the log's
   own-white outcomes are over the whole kill (in front only while tanking), the sim's in front all fight. After the fix
   the remaining crit gap (~22 vs 17.7 ± 1.1, warrior) is small enough to be buffs; re-check it then.
2. **Bench choice, not rule: Curse of Recklessness.** The tanks' normal white hits on the boss in the cached events
   (`armor_scan.py`, 864 cache files) keep **0.849** of the unmitigated amount in most tank-kills: exactly 3,731 armor −
   5 Sunders (2,250) − Faerie Fire (505) = 976 (5500/(976+5500) = 0.849), with no CoR. A minority cluster at 0.95
   (CoR on too: 336 armor, 0.942). The bench has CoR 100% (logs: median 0, mean 0.46), so the bench's tanks hit
   physical attacks ~11% harder than most log tanks. This explains most of the warrior's per-cast gap (0.87-0.89 for
   HS/Revenge), and confirms the boss's 3,731 armor and the Sunder/FF values (a useful rule check: it passes).
   It matters for the threat curve only relative to D (below, Q3).
3. **To measure: the bear's and the paladin's per-hit gaps beyond armor.** Paladin Consecration 0.62 and Holy Strike
   0.69 per cast are Holy (no armor): spell power from the request's consumables vs the logs', or level-63 partial
   resists on Holy, or the cast count (Consecration "casts" vs ticks). The bear's white per swing 0.60 and Primal Bite
   0.73 are more than CoR's 0.90. TB2 measures per-hit sizes from the cache (free).
4. **To measure: Rage income from raid bosses.** `sim/core/rage.go:127-187` (ForeverDamageTakenRage) is fitted on
   leveling logs, attackers to level 60, with a 0.57 factor for mana users; the level-63 bosses are extrapolated
   (`foreverDamageTakenRageArmor(63)`) and whether Kathris/Anara count as mana users isn't checked. The logs' warriors
   Heroic Strike more than the sim (12.9 vs 10.9/min), so warrior Rage isn't short; the bears Maul on 47% of swings
   (log 11.1 Maul + 12.5 white) where the sim Mauls 96%. TB3 reads Rage from the logs' resource readings.
5. **Checked, right:** the bear's swing count (sim 30/min on Dusksong vs log 23.6 Maul+white) is Windfury: without the
   totem the sim's bear swings every 2.48 s (`tb/run2.txt`); WF's extra attack takes a queued Maul (+21 Mauls a fight)
   and 17.7 extra attacks, and the logs book WF's swings as "Windfury Totem" (present for 50 of 52 log tanks, so the
   bench's raid-wide Windfury is right). Positioning: the sim's tank stands in front all fight
   (`tankscore.go:295` for the partner too), real off-tanks too, so no change.
6. **Execution, the rest**: fewer casts of every button (warrior 0.8, paladin 0.6-0.8, bear 0.75-0.85 of the sim's).
   Score size, not simmed: the threat curve's slope (tank_sim.md "The threat curve") is 0.47 at 1,500 and 0.85 at 1,200,
   so the paladin's Balanced SafeDPS 1,935 × 0.64 = 1,240 is f 1,500 → 1,215, about −570 score (2 × f), i.e. the paladin
   would fall from first; the bear (2,300 × 0.69 = 1,590) loses ~−250; the warrior (2,222 × 0.89 = 1,980) ~−30. Q1.

### Gap 5: rotation choices — mostly the sim is right (ideal play); Last Stand is a model gap (Q2)

| Item | Logs | Sim | Decision |
|---|---|---|---|
| Warrior Demoralizing Shout | 0.7-0.9/min, 34% own uptime | `demo=0` (knob search; tank_warrior.md:523) | **DOCUMENT**: the search's choice under OwnDebuffs (the user's ruling 2026-11-02: the tank brings its own). Worth ~25 damage a swing (≈1.5% of white, ≈5 HPS of healing needed ≈ +9 score at Balanced) against a GCD and 10 Rage every 45 s: about even. Re-searched in the TB8 wave, since crits (tank_rules) change what boss AP is worth. |
| Bear Demoralizing Roar | 0.0/min | 93% (Balanced, `roarRefresh` 3 s), Max threat off | **DOCUMENT**: Balanced keeps it, +51.8/+46.3 in the re-tune (tank_druid.md:24). Real bears get a warrior's Shout instead, which OwnDebuffs takes off the bench for a bear (tankscore.go:340). Right as the ruling stands. |
| Barkskin 25% vs 8% (15% tanking), Shield Wall 4.7% vs 1.5% | saved for bad moments | on a timer / last 13-59 s of the fight | **DOCUMENT** now (a scoring run reads no health, tank_sim.md:1031). Becomes **MODEL** under Q2 (reactive buttons in the replay). |
| Last Stand | in half the logs' warrior talents, 6.5% uptime | in no preset: "the survival replay doesn't follow max health" (tank_warrior.md:235) | **ASK Q2 → MODEL TB6**. A real gap: the score can't value an emergency button, so the talent search can't pick it. Same for Shield Wall, Barkskin, Templar's Bulwark. |
| Frenzied Regeneration | 5% | Balanced none; Max survival at 80 Rage | **DOCUMENT** (search's choice). |
| Thunder Clap | warriors' own 35% (raid 52%) | 98% | **DOCUMENT**: ideal play, tc=1 searched; the non-warrior tanks' raid TC is Q3. |

### The bench raid's debuffs vs the logs — ASK Q3 (recommend keep, document)

The bench gives every tank-side debuff at 100% Improved (`tools/tankbench/req/*.json` `raid.debuffs`); logs: TC 0.52,
Demo 0.39, Roar 0, CoW 0, CoR 0 (mean 0.46), Scorpid never, FF 0.85, Sunder 0.96. What changing it would touch:
- **Damage taken**: nothing on average. `tools/encounters/from_logs.py:22-25, 428-440` backs the boss's weapon damage
  and swing out through the bench's debuffs (`tankbench -boss-stats`), so the files would have to be re-fitted through
  the new set. Only the marginal value of a tank's own debuffs (OwnDebuffs) changes: the fit puts back 100% of each
  debuff the logs had at 40-50%, so with no Demo the warrior faces the boss's real AP + 0.6 × Demo. Values of the knobs
  (the difference with and without) are linear and don't move.
- **Threat**: CoR (+11% physical, finding 2 above). But D, the threat curve's need, is simmed from the DPS Report's
  presets under the same full raid (`tools/threatneed`, `threat_need.json`), so dropping CoR for tanks alone would
  understate tanks against a D that kept it. Consistent options must move both: the paladin (mostly Holy threat) would
  gain against the physical tanks.
- **Machinery**: the proto's Debuffs have no uptime fraction (`proto/common.proto:964-1005`, booleans and tristates), so
  "TC 0.5" needs a new knob (uptime windows on the target) — the raid sim would want it too.
Options: (A) keep the full raid; document that the bench raid is ideal and the logs' raids keep half of it (recommended:
consistent with the DPS Report's ideal raid and with D, and the encounter fits are already right on average);
(B) logs' uptimes for the tank bench and D: model uptime fractions, re-fit the four encounters, re-run threatneed and
tell the heal bench (it reads the same files) — L, re-ranks tanks a little (paladin up); (C) binary middle: drop only
the debuffs the logs never have (Roar when a warrior isn't tanking, CoW, Scorpid) and re-fit — M, moves almost nothing
(they're fitted through), mostly cosmetic.

### Stand-in healer and G12 — DOCUMENT; ASK Q4

The tank bench heals at the logs' reactive rates per state (tank_sim.md "Healing needed on the reactive shape", since
2026-12-14), so the stand-in already follows the logs' healing; it has no absorbs (logs 0-7% of damage taken, paladins
24% on Gharalis n = 2). The user's 2026-11-02 ruling says tanks switch to the healing sim's healers once they heal.
G12 (`tools/healscore/healscore.go:674`, swap stretches only under role "tank") must be fixed (healer designers) before
any "both"-role run feeds the tank bench. Q4.

## Questions for the user

- **Q1. Should tank scoring model log-level execution?** Real tanks deal 0.89 (warrior), 0.69 (bear), 0.64 (paladin) of
  the sim's damage while tanking, and the paladin keeps Holy Shield 64% not 96%; at the logs' share the paladin's
  Balanced lead becomes a loss (~−570 score, estimate). Options: (A) keep ideal play, say so in the report's Method and
  the class docs with these factors; (B) A plus a "log execution" sensitivity per class (APL knobs set to the logs' cast
  rates) shown in the docs/report Method as "what the lead rests on", not ranked; (C) rank at log execution (needs the
  DPS side's execution too, since D is simmed from perfect DPS presets, else tanks are judged short against ideal DPS).
  **Recommend B.**
- **Q2. Model emergency cooldowns in the healing-needed replay?** Last Stand (half the logs' warriors), Shield Wall,
  Barkskin, Templar's Bulwark are pressed when health is low; the replay can't press them, so they score ~0 or on
  timers, and searches never take Last Stand. Options: (A) keep out, document; (B) replay-side reactive buttons: when
  replayed health falls under a threshold and the button is ready, apply it (damage cut on the replayed events or +max
  health), the APL drops those buttons; thresholds a preset knob. **Recommend B** (L; moves every survival score and
  Last Stand into reach of the talent search).
- **Q3. Should the bench raid's debuffs follow the logs?** **Recommend A** (keep full; document), see options above.
- **Q4. Switch the tank bench from the reactive stand-in to the healing sim's healers now (the 2026-11-02 ruling's
  trigger)?** **Recommend not yet**: the stand-in is fitted to the logs' per-state healing, while the heal bench has open
  gaps (heal_compare); do a one-off sensitivity after G12 and the healer fixes land.

## Tasks

| id | title | owns | depends | blocks | size | report? |
|---|---|---|---|---|---|---|
| TB1 | Compare tool: count the sim's glances; split log own-white by tanking | tools/warcraftlogs/wcltanks.py (shared with tank_rules if they touch it) | — | TB2, TB9 | S | no |
| TB2 | Per-hit audit of tank abilities vs logs (cache, free) | new tools/warcraftlogs/wcltank_hits.py | TB1 (shapes) | TB5, TB8 (if a rule turns up) | M | no (unless a fix follows) |
| TB3 | Rage income from raid bosses vs ForeverDamageTakenRage | new tools/warcraftlogs/wclrage.py; sim/core/rage.go + test only if it fails | — | TB8 | M | yes if rage.go changes |
| TB4 | Log-execution sensitivity variants (Q1 = B) | new tools/tankbench/logexec.py, tools/tankbench/req_logexec/ | Q1; TB8 | TB5 | M | Method text only |
| TB5 | Docs and Method text: ideal play, execution factors, debuffs, cooldowns | docs/tank_paladin.md, tank_warrior.md, tank_druid.md, docs/tank_sim.md (shared with tank_rules), tools/dps_report/tankheal.py Method text (shared) | TB1, TB2, TB4 (if B) | report deploy | S | text, deploy |
| TB6 | Reactive emergency cooldowns in the healing-needed replay (Q2 = B) | sim/core/tank_score.go, a new sim/core/tank_score_reactive.go + test, proto TankScoring fields (proto/*.proto shared), APL lines in tank req files (handed to TB8) | Q2; tank_rules crit fix (same replay inputs) | TB8 | L | yes |
| TB7 | Logs' debuff uptimes for bench + D, encounter re-fit (Q3 = B only) | proto Debuffs uptime, sim/core/debuffs.go, tools/tankbench/req/* raid.debuffs, tools/encounters/*.json via from_logs.py, tools/tankscore/threat_need.json | Q3; before TB8 | TB8, heal bench | L | yes |
| TB8 | Combined tank re-search and re-rank wave (with tank_rules) | tools/tankbench/req/*.json, ui/tank_*/presets.ts, gear sets, class docs' preset tables; split per class | tank_rules crit + dodge fixes, TB3 (if fix), TB6 (if Q2 = B), TB7 (if Q3 = B) | TB4, TB9, report regen | L | yes (regenerate + deploy) |
| TB9 | Re-run the WCL tank comparison on the new presets | scratch + tank_compare numbers into docs/tank_sim.md | TB1, TB8 | — | S | no |

### Specs

- **TB1.** In `wcltanks.py` `sim` (lines 593-596) add `('glance','glances')` mapped to `hit` (WCL's hitType 6 is
  already `hit`, line 41), so both sides share a denominator; in `measure` (line 229) also count `mine_t` while
  `tanking_now` and write `own_white_tanking`. Add a pytest on a synthetic dump. Verify: warrior own-gear sim crit
  share of all swings ~0.20-0.22 vs log 0.177; parry while tanking near the sim's sheet `bossParry` (9.9% warrior).
- **TB2.** From cached events (`~/.cache/forever-sim/wcl`, no points): per log tank and ability, normal-hit and tick sizes
  (no crit, not blocked) with the target's debuff state at the time (Sunder stacks, FF, CoR from the boss's debuff
  events), and the white kept ratio (`armor_scan.py` is the seed). Against the own-gear sims' per-hit averages
  (tankbench `-dump`). Report per ability: armor explained / resist / coefficient / buffs. Verify on white: 0.849 with
  Sunder 5 + FF and no CoR, 0.942 with CoR. If a coefficient or resist rule is off, hand a FIX to tank_rules with the
  numbers (n, ±).
- **TB3.** Pull 8-10 tank-kills' tank events with `includeResources` (Rage before/after each hit taken; estimate the
  points first, cache everything), fit Rage per hit taken against the rule at attacker level 63 (melee, specials,
  ticks; mana-user factor per boss), and Rage from damage dealt. Compare the own-gear sims' Rage income a minute. If off
  by > 2 SE, fix `rage.go` with a test and re-run the tank sims (and note DPS warriors' damage-taken Rage). Verify:
  the bear's Maul share and the warrior's HS rate in the own-gear sims move toward the logs'.
- **TB4.** Write per-class "log execution" variants of the final presets: paladin Holy Shield recast held to 14 s,
  Consecration 4.9/min, Judgement of Fury 3.8/min (APL conditions on time since last cast); warrior Shield Slam 7.6,
  Sunder 11.5/min; bear Maul only above a Rage that gives ~47% Maul swings, Lacerate 19/min. Bench at 1,000 fights,
  paired with the presets, four bosses; table of score, SafeDPS, healing needed. Verify the variants' cast rates land
  within 10% of the logs' (casts_per_min_tanking).
- **TB5.** docs/tank_paladin.md: its score assumes Holy Shield 96% (logs 64% while tanking), GCD/mana budgets above;
  tank_warrior.md: Demo Shout off by search, TC 98% vs 35%, Last Stand out (and Q2's answer); tank_druid.md: Roar kept by
  search vs logs 0, Barkskin; tank_sim.md: the raid-debuff section (CoR armor finding, D consistency), Q answers;
  tankheal.py Method: presets play perfectly, execution factors (and TB4's table if Q1 = B).
- **TB6.** In the replay (`tank_score.go` `replayFrom`/`leastHps`), give the tank its reactive buttons (Last Stand +30%
  max health and the health, 20 s, 3 min / 2 min with the T-set 5-piece; Shield Wall −60% 12 s with Improved Shield
  Wall's cooldown; Barkskin −20% Physical 15 s, 1 min; Templar's Bulwark absorb = health, 8 s, 5 min, Forbearance),
  each fired when replayed health < a per-preset threshold and ready. The engine records each event's school so the
  cut applies to the right ones. `replayFrom`'s restart assumes health grows with k; check monotonicity with buttons or
  drop the shortcut. The sim's APL leaves these buttons out (TB8 edits the req files). Tests: a spike that kills
  without Last Stand and not with it; k falls; flat-stream bosses too.
- **TB7.** Only if Q3 = B. Uptime fractions on Debuffs (proto + debuffs.go: on/off windows of the logs' mean length);
  bench requests at the logs' uptimes minus the tank's own (warrior/bear); `from_logs.py` re-fit of the four files
  through them (`-boss-stats`); `threatneed` re-run under the same debuffs; notify the heal designers (same files).
- **TB8.** One wave with tank_rules' re-search: gear first (Defense is worth something with crits), then talents
  (Last Stand if TB6), then the rotation knobs (demo, roar, tc, cooldown thresholds/TB6 thresholds), on the four bosses
  at the final objective, paired on two seeds as the 2026-12-14 re-tune; one implementor per class owning its req files
  and ui presets; then regenerate the report's Tanking mode and deploy.
- **TB9.** `wcltanks.py sim/compare` and `wclsim -tank-requests` on the new presets: block share, crits taken, dodge,
  the DPS ratio and cast rates; numbers into tank_sim.md.

## Waves

1. **Now, parallel**: TB1, TB2, TB3 (measurements; TB2 after TB1's small change or in the same worktree order), and the
   user's answers to Q1-Q4. tank_rules' crit and dodge fixes run in this wave too (their area).
2. **After answers**: TB6 (if Q2 = B), TB7 (if Q3 = B), any rule fix TB2/TB3 found.
3. **The combined re-search wave**: TB8 (with tank_rules), then report regeneration and deploy.
4. **After**: TB4 (if Q1 = B), TB9, then TB5 (docs and Method text, one deploy).

# Tank and healer fixes from the Warcraft Logs comparison (plan, 2026-12-21)

The logs comparison (`tank_compare.md`, `heal_compare.md`, 2026-12-21) found the gaps. Four designers decided
what to do with each one: `tank_rules.md`, `tank_behavior.md`, `heal_rules.md` and `heal_score.md`. This file
merges their decisions into one set of tasks. Task ids keep the designers' prefixes (TR, TB, HR, HS), and each
design file holds the full spec of its own tasks. The data and check scripts behind them are in this session's
scratchpad (`/tmp/claude-0/s/770519810663/scratchpad/{tankheal,hs,hr}/`, `tr_*.py`). That folder is not
permanent: an implementor in this session can read it, and a later session re-measures from the WCL cache.

## Decisions

| Gap | Decision |
|---|---|
| Raid bosses never crit tanks past 315 Defense; the logs show Classic's rate (druid 3.11% vs 3.03% expected, n=1,510; paladin 1.52%; warrior 0.62%, Shield Block pushing crits off) | FIX for level 63 bosses (TR1). This fulfills the 2026-11-02 ruling ("Forever's until a log confirms it"), so it isn't a new ruling. Elites: ruling 5 |
| Tank dodge 2.3 to 3.8 points above the logs | DOCUMENT. The formula matches at the tanks' own agility; the bench gives 27 to 51 more agility (Mongoose on every preset, 61% in the logs). Miss is 1.6 to 2.2 high: the bench keeps Insect Swarm up 100%, the logs 36%. Per-swing buff check added (TR3) |
| Paladin Holy Shield up 64% vs 96%, Consecration 47% vs 88% | DOCUMENT as execution. No rule lets the sim do more than a player (charges, cooldown and GCD match the client). Ruling 1 |
| Log tanks deal 0.64 to 0.89 of the sim's damage | Split: the compare tool skipped the sim's glancing blows (FIX, TB1); the bench's Curse of Recklessness is up 100% and the logs show none (kept: ruling 3); rage from level 63 bosses and per-hit numbers to measure (TB2, TB3); the rest is execution (ruling 1) |
| Tank rotation choices (Demo Shout, Demo Roar, Thunder Clap, Barkskin and Shield Wall timers) | DOCUMENT. Each is a search result that pays under the score |
| Last Stand on no preset, half the log warriors take it | MODEL (ruling 2): the survival replay doesn't follow max health, so no search can pick it |
| Flask of Supreme Power heals in the sim, not in game; wizard oils heal twice | FIX (HR1). DPS numbers unchanged (68 requests checked); 13 report hash lines move |
| Demonic Rune costs no life in the sim | FIX (HS2, with HR1: same file) |
| Spell ranks from the Ahn'Qiraj books used by 7 healer presets; 0 casts in the logs | FIX (HR2). The standards already ban them; the heal rank tables don't check |
| Insight enchant missing (64 of 99 log healers) | MODEL (HR3) |
| Mana Spring 5.5/s vs 2.2 to 4.0/s in logs | DOCUMENT. The rule matches the client; the gap is raid layout and totem coverage. Ruling 8 |
| Dispels not modelled (up to 25% of a healer's casts) | Left out (ruling 6): the stand-ins dispel |
| Prayer of Mending and Chain Heal jump anywhere | MODEL a jump reach (HR7, HR8). PoM triggering on heals is right (client proc flags) |
| Prayer of Mending crits 30.1% vs 17.7% for the same priests' other heals (n=1,956), no client source | Investigate (HR7, ruling 7) |
| The heal score barely moves with healing power or mana | MODEL. Cause: each role carries the logs' whole healer team, so the tank role has 3 to 4 times the healers it needs. Split the 4 healers between the roles (HS1, ruling 9) |
| Heals cancelled mid-cast 30 to 42% vs 10 to 21% | MODEL a per-preset StopCast, swept in the re-tune (HS1) |
| Priest, paladin, druid and shaman spell choices differ from the logs | RETUNE after the score fix (HS4 to HS7). Renew, Prayer of Healing, Light's Vigil and Wild Growth lost their screens because today's score pays nothing for mana |
| Potions and runes about 3 times the logs' rate | DOCUMENT as ideal play (ruling 1) |
| The unscored "both" healer role skips the tank-swap stretches | FIX (in HS1) |
| Innervate: the bench has none | MODEL: the bench's druids Innervate the team priest (HS1) |

## The user's rulings (2026-12-21)

The designers' questions, as the user answered them. Where the user gave no answer, the designers'
recommendation stands.

1. **Ideal play only.** No "log execution" variants (TB4 is dropped). The goal is to help a tank who plays
   almost ideally choose gear, spec and rotation. Keep out anything that is barely useful, so the benches
   don't need more iterations. Healers play ideally too: potions when needed, StopCast tuned per preset.
2. **Emergency cooldowns in the survival replay: yes (TB6)** (recommendation).
3. **Keep every raid buff and debuff**: raid members are assumed to play ideally too. TB7 and TR5 are dropped.
   The Method text says so.
4. **No real healers in the tank bench.** The stand-in stays, so tank sims stay light.
5. **Measure elite and dungeon-boss crit now, from Warcraft Logs (TR2, wave 1).**
6. **No dispels for now.** The stand-ins dispel. A healer's score should not depend on what one encounter
   asks it to dispel. Our bosses are examples of a damage profile, not a test of the healers on those
   encounters. HR4, HR5 and HR6 are dropped. Ruination stays out of Dusksong's raid side, and there is no
   GCD tax.
7. **Look into Prayer of Mending's crit gap (HR7)** before any rule goes in. HR9 waits on what HR7 finds.
8. **Mana Spring: every healer in range (5.5 mana a second)** (recommendation).
9. **20-player raids have 4 healers, not 5.** Split teams (HS1) divide those 4 between the scored roles by
   the logs' healing split: 1 on the tanks and 3 on the raid. On Dusksong the logs' tank share is about 2
   healers, so HS1 fits it within the 4 and reports what it chose. Both roles still score every healer preset.

## Fight length

The DPS fight is now 2:50 (`efbe2a32a`). The tank and healer benches keep each boss's own kill length from
the logs, and that commit leaves them alone. Only healbench's made-up profiles (default 180 s) follow 170 s,
in HS1. The Method text says the benches fight each boss's median kill.

## Shared files

Two tasks that write the same file are given to one implementor, or land one after the other:

- `tools/warcraftlogs/wcltanks.py`: TB1 and TR3 become **one task, T-CMP**.
- `sim/core/consumes.go`: HR1 and HS2 become **one task, H-CONS**.
- `sim/testdata/report_hashes.txt`: TR1, H-CONS and HR2 move hashes. Land them one at a time, and
  regenerate the hashes after each rebase (`go test -tags with_db`).
- `proto/*.proto`: TR1 (Target), HR8 (encounter reach), TB6 (TankScoring). Each adds fields to its own message; regenerate the `.pb.go` after each rebase.
- `tools/tankbench/main.go`: TR1.
- `tools/healbench/req/*.json`: HR2 swaps the ranks first; HS4 to HS7 re-tune after it.
- `sim/priest/healing.go`: HR8, then HR9.
- Docs: `docs/tank_sim.md` (TR1, TB5) and `docs/healing_sim.md` (TR1, HS1). Each task edits only its own section.

## Waves

**Wave 1: now.** Each task runs in its own worktree.

| Task | What | Owns | Size | Report |
|---|---|---|---|---|
| TR1 | Level 63 bosses crit at Classic's rate; `Target.forever_crit` brings back the old rule; bench `-forever-crit`; tests; docs | sim/core/target.go, proto/common.proto (Target), tools/tankbench/main.go, docs | S | Tanking and Healing; hashes |
| TR2 | Elite and dungeon-boss crit from Warcraft Logs (Hyjal trash, Forever dungeons) | new mode in tools/warcraftlogs/ (not wcltanks.py), docs | M | no, unless a rule follows |
| T-CMP | Compare tool: count the sim's glances, split by boss, sheet at the log's agility, expected miss at the logs' Insect Swarm, crit by Defense, **per-swing buff state** | tools/warcraftlogs/wcltanks.py | M | no |
| TB2 | Per-hit audit of tank abilities against the logs (cache, no WCL points) | new tools/warcraftlogs/wcltank_hits.py | M | only if a fix follows |
| TB3 | Rage from level 63 bosses against the rage rule | new tools/warcraftlogs/wclrage.py; sim/core/rage.go only if it fails | M | yes if fixed |
| H-CONS | Supreme Power damage only; wizard oils heal once; the Demonic Rune costs life | sim/core/consumes.go + test | S | 13 hash lines, no DPS change |
| HR2 | Ahn'Qiraj book ranks out under Forever; swap them in the healer requests | sim/core/spell_ranks.go, class tests, tools/healbench/req | S | Healing |
| HR3 | Insight enchant; the three enchant overrides that don't match the client | sim/common/enchant_effects.go, tools/database/enchant_overrides.go, db | M | no |
| HR7 | Prayer of Mending's crit gap; reach and the PoM and Chain Heal jump rules from cached positions | scratch, docs | S | no |
| HS3 | The logs' habits as variant switches in the healer class generators, plus a screen runner | orchestration/tools/healers/* | M | no |

**Wave 2:** HS1 (split teams of 4 healers, the both-role tank-swap fix, per-preset StopCast, Innervate on
the priest, mana and activity at the carry), HR8 (jump reach, after HR7), TB6 (emergency cooldowns, after
TR1), and any rule fix that TB2, TB3 or TR2 turns up.

**Wave 3:** HR9, Prayer of Mending's crit rule, only if HR7 finds it is a rule.

**Wave 4: re-search and re-tune, eight implementors in parallel**, once every rule fix above has landed:

- TB8, split by class: warrior, druid, paladin, Warden shaman. Each searches gear, then talents, then
  knobs, with Defense now worth something up to 440. It owns tools/tankbench/req/<class>_*, ui/tank_<class>
  and the class's tank doc.
- HS4 to HS7: priest, druid, paladin, shaman. Each re-screens consumables (Distilled Wisdom should now beat no
  flask by about 2 errors, which checks the new score), ranks, spell choices and StopCast. It owns
  tools/healbench/req/<class>_*, ui/<healer spec> and the class's healing doc.

**Wave 5: one implementor.** HS8 and the tank re-rank: regenerate the report's Tanking and Healing modes,
then deploy (`make dps-report-deploy`). Then TB9 (re-run the WCL tank compare on the new presets) and TB5
(docs and Method text: ideal play, the full raid), with one more deploy.

**R-RACIAL, before wave 5 (the user, 2026-12-21: "Add racial lines").** Healer rotations cast no active
racial (only the druid's Read Leyline), nor do the paladin, Warden and bear tank rotations; the race rows keep the
preset's rotation, so Dark Sacrifice, Berserking and the like count as nothing. Add a line per active racial,
gated on race, to every healer and tank rotation and its generator (ideal use: Dark Sacrifice when mana is short
and health allows, Berserking with the heavy-healing or threat window, Stoneform and the like where the tank's
own rotation would). Starts once wave 4's agents are done with those files.
Healer half done (2026-12-21): the healer and tank rotations already autocast every racial cooldown on
cooldown (Berserking, Blood Fury, Elune's Light, Eureka!, Stoneform), which bench_races sees; only Undead
Dark Sacrifice was never cast. It now is (mana under 30%, health 50%+), and the sim charges its 1600 health in
healing fights. Tank half: the tanks' autocast already fires their racials; left is only whether Stoneform
does better as an emergency button than on cooldown, a small check for the tank re-rank.

TB8 done (2026-12-22), all four tanks merged. Bear: Barkskin as the replay's button in all three presets,
Nordrassil's Ward and Frenzied Regeneration from 90 Rage in Max survival (+13 / +35 / +89). 440 Defense loses at
every bear preset. Left open: the `*_horde` bear lists weren't re-ranked (Tauren rows). Paladin: Templar's Bulwark
button at 25%, Elixir of Holy Power, Flask of Supreme Power and an Anticipation talent build for Max survival,
gear unchanged (+36 / +94 / +291). Left open: a fuller paladin RANK_ONLY run on a quiet machine. Every search ran
before the 2:50 change, which doesn't touch the tank benches.

The wave 5 regeneration also re-sims the DPS mode, and must record these changes that landed on master meanwhile
(from the user, 2026-12-21):
- Touch of the Grave (6ecfe4d, merged in 3af5ae5): the Undead racial now rolls on each landed direct hit, once
  per target, instead of once per cast when pressed. Misses roll nothing, bolts roll on impact, area attacks roll
  per target; DoT spells with no outcome (Siphon Life) still roll on the cast. The 20% and 30% chances are
  unchanged. Evidence: `notes.md` (Touch of the Grave) and `registerTouchOfTheGrave` in
  sim/core/racials_forever.go. It moved 25 Undead requests in sim/testdata/report_hashes.txt (paladin, shadow
  and smite priest, rogue, warlock); warrior and mage didn't move. Re-sim those and add a Changes tab line.
- Brain Hacker now rolls 200-300, same mean; nothing moved.
- `notes.md` updates and race detection in `tools/warcraftlogs`: no effect on the report.
- R-RAGE moved 10 warrior hashes by noise only (DPS changes of 1.5 or less).
- HR9 (provisional, measured): Prayer of Mending and Prayer of Healing heals crit at 1.6x, Inner Focus added after.

**Wave 5 done (2026-12-22), deployed.** HS8, the tank re-rank (Stoneform became a Dwarf emergency button), TB9, TB5,
the AQ-rank tooltips and all three modes regenerated, including today's rogue and hunter rulings and the 96 seen items.
Open for the user: the Warden preset's race (Tauren +13 at Balanced and Max threat), duplicate raid stand-ins (two
Mana Tides), and Stoneform at 35% untried for warrior and paladin. Still for a quiet machine: the warrior Phase 1 gear
re-rank, the Warden BiS lists, the bear `*_horde` lists and a fuller paladin RANK_ONLY run.

**Dropped by the rulings:** TB4, TB7, TR4, TR5, HR4, HR5, HR6.

## Rules for every implementor

- Work in your own worktree; copy the gitignored `sim/core/proto/*.pb.go` in, or regenerate them.
- Build and test with `-tags with_db`. Add tests for every rule change. Cite sources by tier.
- The machine has 4 cores and 15 GB, shared by about ten implementors: use `GOFLAGS=-p=2`, test only
  your packages, and keep sims small (200 iterations or fewer) unless the result needs more.
- WCL: 1000 points an hour, shared by everyone at once. Stay under the budget the orchestrator gives you,
  read the cache first, and never retry a 429.
- Commit on your branch with the session trailers; the orchestrator merges into master and pushes.
- Hand back: branch and commits, tests run, numbers before and after, and anything left for the user.

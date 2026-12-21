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
| Raid bosses never crit tanks past 315 Defense; the logs show Classic's rate (druid 3.11% vs 3.03% expected, n=1,510; paladin 1.52%; warrior 0.62%, Shield Block pushing crits off) | FIX for level 63 bosses (TR1). This fulfills the 2026-11-02 ruling ("Forever's until a log confirms it"), so it isn't a new ruling. Elites: Q5 |
| Tank dodge 2.3 to 3.8 points above the logs | DOCUMENT. The formula matches at the tanks' own agility; the bench gives 27 to 51 more agility (Mongoose on every preset, 61% in the logs). Miss is 1.6 to 2.2 high: the bench keeps Insect Swarm up 100%, the logs 36%. Per-swing buff check added (TR3) |
| Paladin Holy Shield up 64% vs 96%, Consecration 47% vs 88% | DOCUMENT as execution. No rule lets the sim do more than a player (charges, cooldown and GCD match the client). Q1 |
| Log tanks deal 0.64 to 0.89 of the sim's damage | Split: the compare tool skipped the sim's glancing blows (FIX, TB1); the bench's Curse of Recklessness is up 100% and the logs show none (Q3); rage from level 63 bosses and per-hit numbers to measure (TB2, TB3); the rest is execution (Q1) |
| Tank rotation choices (Demo Shout, Demo Roar, Thunder Clap, Barkskin and Shield Wall timers) | DOCUMENT. Each is a search result that pays under the score |
| Last Stand on no preset, half the log warriors take it | MODEL, if Q2: the survival replay doesn't follow max health, so no search can pick it |
| Flask of Supreme Power heals in the sim, not in game; wizard oils heal twice | FIX (HR1). DPS numbers unchanged (68 requests checked); 13 report hash lines move |
| Demonic Rune costs no life in the sim | FIX (HS2, with HR1: same file) |
| Spell ranks from the Ahn'Qiraj books used by 7 healer presets; 0 casts in the logs | FIX (HR2). The standards already ban them; the heal rank tables don't check |
| Insight enchant missing (64 of 99 log healers) | MODEL (HR3) |
| Mana Spring 5.5/s vs 2.2 to 4.0/s in logs | DOCUMENT. The rule matches the client; the gap is raid layout and totem coverage. Q8 |
| Dispels not modelled (up to 25% of a healer's casts) | MODEL as dispellable boss events (HR4 to HR6). Q6 |
| Prayer of Mending and Chain Heal jump anywhere | MODEL a jump reach (HR7, HR8). PoM triggering on heals is right (client proc flags) |
| Prayer of Mending crits 30.1% vs 17.7% for the same priests' other heals (n=1,956), no client source | Q7 |
| The heal score barely moves with healing power or mana | MODEL. Cause: each role carries the logs' whole healer team, so the tank role has 3 to 4 times the healers it needs. Split teams per role (HS1). Q9 |
| Heals cancelled mid-cast 30 to 42% vs 10 to 21% | MODEL a per-preset StopCast, swept in the re-tune (HS1) |
| Priest, paladin, druid and shaman spell choices differ from the logs | RETUNE after the score fix (HS4 to HS7). Renew, Prayer of Healing, Light's Vigil and Wild Growth lost their screens because today's score pays nothing for mana |
| Potions and runes about 3 times the logs' rate | DOCUMENT as ideal play (Q1) |
| The unscored "both" healer role skips the tank-swap stretches | FIX (in HS1) |
| Innervate: the bench has none | MODEL: the bench's druids Innervate the team priest (HS1) |

## Questions for the user

Each has the designers' recommendation in bold.

1. **Ideal play for tanks and healers?** The logs' tanks and healers play below the sim: Holy Shield,
   damage while tanking, potions, cancelled casts. (A) keep ideal play and say so on the report's Method
   tab; **(B) A, plus an unranked "log execution" variant per tank class (TB4)**; (C) rank at the logs'
   execution, which also needs DPS execution factors. Healers: **ideal play** (potions when needed, StopCast
   tuned per preset).
2. **Model emergency cooldowns in the tank survival replay?** Last Stand, Shield Wall, Barkskin and
   Templar's Bulwark would fire when health falls under a threshold. **Yes (TB6).**
3. **Should the bench raid's buffs and debuffs follow the logs?** The bench keeps every debuff up all the
   time: Curse of Recklessness, Insect Swarm, Demoralizing Shout and Roar. That gives tanks about 11% more
   physical damage, 2.3% more dodge and 1.2% more miss than real tanks. **Keep the full raid and say so; add a
   "logs' raid" sensitivity run later (TR5).** Following the logs means re-fitting every encounter file,
   healers' too (TB7).
4. **Move the tank bench's stand-in healer to the healing sim's healers?** **Not yet;** one sensitivity check
   after HS1 and the healer fixes.
5. **Elites and dungeon bosses' crit:** **keep Forever's low rule below level 63 until measured (TR2)**, or
   give every elite Classic's.
6. **Dispels:** **the bench's non-healers take the logs' non-healer share plus what no healer in the team can
   remove (Ruination without a druid)**, or the team takes those as deaths. Costs the sim can't see: **charge
   the logs' dispel rate as a GCD tax.**
7. **Prayer of Mending's crit:** **add it as a measured Forever rule (about 3,900 heals)** if no client source
   turns up in HR7, or document the gap.
8. **Mana Spring coverage:** **keep the ideal layout (5.5 mana/s)**, or use the logs' (about 3.5/s, 78% of
   healers).
9. **Split the healer teams per role?** This reverses the 2026-12-13 team of the logs' healer count. **Yes:**
   tank role 1 healer (Dusksong 2), raid role 3. Healing power and mana each move the raid score about 3
   errors instead of under 1. Tank carries fall to 0.6 to 1.1, so the page shows them as a ranking scale, and
   the tank role needs about twice the fights.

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
- `proto/*.proto`: TR1 (Target), HR5 (raid damage event, APL dispel), HR8 (encounter reach), TB6
  (TankScoring). Each adds fields to its own message; regenerate the `.pb.go` after each rebase.
- `tools/encounters/*.json`: HR6, and TB7 only if Q3 picks the logs' raid.
- `tools/tankbench/main.go`: TR1 first, then TR5.
- `tools/healbench/req/*.json`: HR2 swaps the ranks first; HS4 to HS7 re-tune after it.
- `sim/priest/healing.go`: HR8, then HR9.
- Docs: `docs/tank_sim.md` (TR1, TB5) and `docs/healing_sim.md` (TR1, HS1). Each task edits only its own section.

## Waves

**Wave 1: now. These need no ruling.** Each runs in its own worktree:

| Task | What | Owns | Size | Report |
|---|---|---|---|---|
| TR1 | Level 63 bosses crit at Classic's rate; `Target.forever_crit` brings back the old rule; bench `-forever-crit`; tests; docs | sim/core/target.go, proto/common.proto (Target), tools/tankbench/main.go, docs | S | Tanking and Healing; hashes |
| T-CMP | Compare tool: count the sim's glances, split by boss, sheet at the log's agility, expected miss at the logs' Insect Swarm, crit by Defense, **per-swing buff state** | tools/warcraftlogs/wcltanks.py | M | no |
| TB2 | Per-hit audit of tank abilities against the logs (cache, no WCL points) | new tools/warcraftlogs/wcltank_hits.py | M | only if a fix follows |
| TB3 | Rage from level 63 bosses against the rage rule | new wclrage.py; sim/core/rage.go only if it fails | M | yes if fixed |
| H-CONS | Supreme Power damage only; wizard oils heal once; the Demonic Rune costs life | sim/core/consumes.go + test | S | 13 hash lines, no DPS change |
| HR2 | Ahn'Qiraj book ranks out under Forever; swap them in the healer requests | sim/core/spell_ranks.go, class tests, tools/healbench/req | S | Healing |
| HR3 | Insight enchant; the three enchant overrides that don't match the client | sim/common/enchant_effects.go, tools/database/enchant_overrides.go, db | M | no |
| HR4 | Measure the dispellable debuffs (class, delay, outcome) | scratch, docs | S | no |
| HR7 | Measure reach, the PoM and Chain Heal jump rules and PoM's crit from cached positions | scratch, docs | S | no |
| HS3 | The logs' habits as variant switches in the healer class generators, plus a screen runner | orchestration/tools/healers/* | M | no |

**Wave 2: after your answers.**

| Task | What | Needs |
|---|---|---|
| HS1 | Split healer teams, the both-role tank-swap fix, per-preset StopCast, Innervate on the priest, mana and activity at the carry; A/B and timing | Q9 |
| HR5 | Dispellable boss events: proto, engine, class dispels, APL dispel action | HR4, Q6 |
| HR8 | Jump reach for PoM and Chain Heal (reach share 1 keeps today's behavior) | HR7 |
| TB6 | Emergency cooldowns in the tank survival replay | Q2, TR1 |
| TR2 | Measure elite and dungeon-boss crit | Q5, TR1 |
| TR4 | More paladin swings for the miss and dodge split (optional) | T-CMP |
| TB7 / TR5 | The logs' raid debuffs: re-fit encounters (TB7), or a sensitivity flag (TR5) | Q3 |
| fixes | Any rule fix TB2 or TB3 turns up | TB2, TB3 |

**Wave 3:** HR6, boss files with dispellable events, with Ruination back in (after HR5). HR9, PoM's crit rule
(Q7, after HR7 and HR8).

**Wave 4: re-search and re-tune, eight implementors in parallel**, once every rule fix above has landed:

- TB8, split by class: warrior, druid, paladin, Warden shaman. Each searches gear, then talents, then
  knobs, with Defense now worth something up to 440. It owns tools/tankbench/req/<class>_*, ui/tank_<class>
  and the class's tank doc.
- HS4 to HS7: priest, druid, paladin, shaman. Each re-screens consumables (Distilled Wisdom should now beat no
  flask by about 2 errors, which checks the new score), ranks, spell choices and StopCast. It owns
  tools/healbench/req/<class>_*, ui/<healer spec> and the class's healing doc.

**Wave 5: one implementor.** HS8 and the tank re-rank: regenerate the report's Tanking and Healing modes,
then deploy (`make dps-report-deploy`). Then TB4 (if Q1 is B), TB9 (re-run the WCL tank compare on the new
presets) and TB5 (docs and Method text), with one more deploy.

## Rules for every implementor

- Work in your own worktree; copy the gitignored `sim/core/proto/*.pb.go` in, or regenerate them.
- Build and test with `-tags with_db`. Add tests for every rule change. Cite sources by tier.
- WCL: 1000 points an hour, shared by everyone at once. Stay under the budget the orchestrator gives you,
  read the cache first, and never retry a 429.
- Commit on your branch with the session trailers; the orchestrator merges into master and pushes.
- Hand back: branch and commits, tests run, numbers before and after, and anything left for the user.

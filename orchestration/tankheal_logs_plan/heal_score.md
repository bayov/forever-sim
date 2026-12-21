# heal_score (HS): the healer score and the healer presets' behavior

Designer's plan, 2026-12-21. Inputs: `../heal_compare.md` (G1, G4-G8, G12), docs/healing_sim.md (What a healer
scores, The score 2026-12-13, The design audit 2026-12-14, A cheaper bench, Consumables, the rulings), the presets
in tools/healbench/req, docs/healing_paladin.md (the Dec 15 re-tune). Nothing was committed.

**Experiments run for this plan** (master 0a101f7b4 plus throwaway hacks, all in worktree agent-a2c6e9d0560b2a1cf,
not committed): healbench `-carry`, 400 fights, seed 101, the 4 Hyjal bosses, every preset in its role, each run in
three request sets that differ only in the flask, team-wide (presets and stand-ins): `ship` (Supreme Power, today
+150 healing through the G2 bug), `none` (no flask), `dw` (Distilled Wisdom, +2,000 mana). So ship − none is the
score's response to **+150 healing power** and dw − none its response to **+2,000 mana**. Scripts, requests and raw
outputs: `/tmp/claude-0/s/770519810663/scratchpad/hs/` (`exp*.sh`, `out_<design>_<set>_<role>_<boss>.txt`,
`tools/parse.py`, `tools/snr.py`, `atk_*.txt` = the presets simmed at the median carry). Hacks: `HEALSCALE_MODE=rate`
in `healscore.ScaleDamage`; `HEALSEAT=tank|raid` + `HEALSEAT_T` (seats in role both); the G12 one-line fix.

## Decisions per gap

| Gap | Decision | One line |
|---|---|---|
| G1 mana never binds | **MODEL + ASK-1** | Staff each scored role at its share of the logs' healing (tank 1, Dusksong 2; raid 3), keep size scaling; report mana and activity at the carry. |
| G4 potions/runes 3x the logs | **FIX (rune's life cost) + DOCUMENT (ideal timing), ASK-2** | The rune is mana-only in the sim (consumes.go:1767), the game charges 600-1000 life; potion timing stays ideal. |
| G8 stop-casting 30-42% vs 10-21% | **MODEL + ASK-2** | StopCast becomes each preset's own knob (bench default 0.5 today, healscore.go:135, :620), swept in the re-tune; the logs' rates are a diagnostic. |
| G5 priest mix | **RETUNE (after HS1 + heal_rules)** | Right under today's score (Renew -0.3 to -1%, PoH never cast), wrong under the game: the score paid nothing for mana. |
| G6 paladin mix | **RETUNE** | Same: Light's Vigil and Holy Shock gating were screened and lost under a score blind to mana (healing_paladin.md:403-421). |
| G7 druid mix | **RETUNE** | Same: Regrowth at <95% won +3.1% because topping everyone up at no mana price is what today's carry pays for. |
| Shaman Chain Heal overheal | **RETUNE after heal_rules' jump fix** | The overheal is a rule (jump targets, heal_rules); the preset's rank 3 downrank and HW/LHW lines are re-tune candidates. |
| G12 both role skips swap stretches | **FIX** | One condition (healscore.go:674): every role but raid. The role stays unscored (diagnostic). |
| Mana Tide | **DOCUMENT + A/B in HS1** | Raid teams keep the shaman stand-in; a 1-healer tank team has none (A/B a totem-only shaman in the healer party). |
| Innervate | **MODEL** | The bench's druids (preset and stand-in) Innervate the team healer who gains most (the priest), not themselves; 16 of 33 log priests got one (+26 mana/s). |
| Consumables (83/99 Distilled Wisdom) | **RETUNE** | Re-screen flask, food, oil per preset under the new score after heal_rules' flask/oil fix; Distilled Wisdom over no flask by ≥2 errors is the score's validity check. |

## G1: why mana never binds, measured

Two causes, and the first was not in heal_compare's list.

**1. Each scored role has the whole logs' team on part of the logs' healing.** The tank role uses
`healing.healers` (healers with ≥5% of the main tank's healing: 4, Dusksong 5) and the raid role
`raidHealing.healers` (4, Dusksong 5) (healscore.go:477-490). In the logs those are the same 4-5 healers doing both
jobs. From each file's `raidHealing` (hpsOnTanks / hpsOnOthers), the logs' healing split is:

| Boss | Healers | On tanks | Tank healers' worth | Raid healers' worth |
|---|---|---|---|---|
| Gharalis | 4 | 28% | 1.11 | 2.89 |
| Kathris | 4 | 27% | 1.08 | 2.92 |
| Dusksong | 5 | 34% | 1.68 | 3.32 |
| Anara | 4 | 29% | 1.18 | 2.82 |

So the tank role has 3-4x the logs' tank-healing capacity and the raid role 1.4-1.5x: the busy 12-36% and 93-99%
mana of the tank role, and the raid role's 54-83%. The unscored both role (everything on the logs' team) is the one
that looks like the logs at x1 (compare_pre.md: busy 0.85-0.92 except the priest 0.68, mana spent 96-126/s against
the logs' 94-142).

**2. Scaling the hits' size makes the carry a hit-size threshold.** At x1.3-1.9 the raid's 4,000-4,100 hits (Kathris
1269404/1269546, `tools/encounters/kathris.json`) near a cloth filler's health, so what decides is topping everyone
up before the next hit, which idle healers do whatever their healing power or mana. The death floor at the carry is
13-26% of fights on Anara and Dusksong.

**The A/B** (each cell: four-boss mean of the relative change over the presets in the role; "SE" is the median
paired error of two presets' carries on a boss, relative, the yardstick a ranking is read against):

| Design | Paired SE | +150 healing | +2,000 mana | Class spread |
|---|---|---|---|---|
| Today, raid | 0.77% | +0.8% (1.0 SE) | +0.5% (0.7 SE) | 2.5% (3.3 SE) |
| Today, tank | 2.20% | -0.1% (0) | +0.3% (0.1 SE) | 7.4% (3.4 SE) |
| 2x the kill, raid | 0.76% | +1.2% (1.5 SE) | +1.0% (1.3 SE) | 2.2% |
| Both role (logs' team, all damage, G12 fixed) | 0.83% | +0.9% (1.1 SE) | +0.9% (1.1 SE) | 2.0% |
| Seats in one fight, raid seat (T=1, Dusksong 2) | 0.96% | +1.5% (1.5 SE) | +1.6% (1.7 SE) | 4.9% |
| Seats in one fight, tank seat | 1.96% | +1.9% (1.0 SE) | +2.0% (1.0 SE) | 21% |
| Rate scaling (hits more often, same size), raid | 1.45% | +4.6% (3.2 SE) | +3.7% (2.5 SE) | 7.6% (5.2 SE) |
| Rate scaling, tank | 3.58% | +3.5% (1.0 SE) | +1.5% (0.4 SE) | 15% |
| Rate scaling, both | 1.78% | +3.6% (2.0 SE) | +3.3% (1.8 SE) | 6.2% |
| **Split teams, raid: 3 healers** | **0.75%** | **+2.4% (3.2 SE)** | **+2.3% (3.1 SE)** | **5.8% (7.6 SE)** |
| **Split teams, tank: 1 healer** | 3.24% | +3.4% (1.1 SE) | +4.8% (1.5 SE) | 29% (8.9 SE) |

(Split-team tank runs used 1 healer on Dusksong too; the design gives her 2.)

**Mana at the carry** (each preset simmed at its role's median carry, 300 fights, `atk_*.txt`; mana left, OOM time
when it ran dry):

- Today, raid: 1,500-5,460 left; the priest only reaches 1,496-1,817 on Dusksong and Gharalis.
- Split teams, raid: priest 468-1,748 (OOM at 142 s on Gharalis, 184 s on Dusksong), druid 613-3,231, paladin
  1,913-4,383, shaman 2,479-4,292.
- Today, tank: 5,200-7,930 left everywhere. Split, tank: 2,350-6,900, the priests running dry at 215-308 s on Anara.

Split teams alone make mana bind for the priest and nearly for the druid; the paladin and shaman still finish with
2-4k. The inputs heal_rules fixes (G2's phantom 174 healing, free runes, Mana Spring's reach) and the re-tune
(presets that spend what they have) close the rest.

**Recommendation (ASK-1, it changes the 2026-12-13 "logs' healer count" team, a change made at the user's
request):** split teams.

- Tank role: `max(1, round(healers × tank share))` = 1, Dusksong 2.
- Raid role: the rest = 3.
- Each role's team adds up to the logs' healer count, and the 2026-11-02 ruling (separate tank and raid healer scores,
  presets per role, damage carried at the encounter's fight length) holds.
- Size scaling, the lines (0.05 / 0.5) and the normalized mean stay as they are.

The alternatives, all measured above:

- **(b) Seats in one fight** (the preset's assignment inside the full raid). Weaker (1.5-1.7 SE) and about 1.5x the
  cost.
- **(c) Rate scaling on today's teams.** Strong (3.2 / 2.5 SE), but its paired error doubles, so it needs 4x the
  fights for the same ranking error. Worth one A/B on top of split teams in HS1, not as the default.
- **(d) Longer fights.** They don't help (+1.0-1.2%), and they would overturn "the encounter's own fight length".
- **(e) Score the both role.** It doesn't help in size mode (1.1 SE), and it would overturn the separate roles.

What the user should know about (a):

- **Tank carries fall below 1.** One healer carries 0.58-1.12 of the logs' tank damage at the 0.05 line. The carry is
  a ranking scale; the page must stop implying 1.00 is "held".
- **The tank role gets noisier.** At 400 fights its paired error is 3.2% against 2.2% today, so the report needs about
  2x the tank fights.
- **The 1-healer tank team has no Mana Tide** unless the preset is a shaman. HS1 A/Bs a totem-only shaman (Mana
  Spring and Mana Tide, no heals) in the healer party, as the raid's healer party would give.
- **Anara stays weakly sensitive** (+0.7-1.7%): 13-17% of its fights at the carry die to the floor. That is a
  property of the boss.

## G4 and G8: the logs' habits against ideal play (ASK-2)

**Recommendation: keep ideal play.**

- **Potions.** `makeManaConsumableMCD` (consumes.go:1767-1810) drinks when the missing mana covers the potion's
  top roll. That is ideal for a free potion. The logs' 0.8-1.3 a kill is economy, which the sim doesn't price.
- **Demonic Rune.** It costs 600-1000 life in the game, and the sim charges none (FIX, HS2). That is why it goes out
  1.9-2.0 times a fight where the logs use 0.3-0.55. With track_health, a rune taken at low health can kill a healer.
- **StopCast.** It is not a rule but the bench's blanket heuristic: `StopCast: 0.5` for every healer
  (healscore.go:135, applied at :620; heal_comm.go:130).
  - Move it into each preset's request, honored for presets and stand-ins alike, with `-stopcast` as an override
    (HS1).
  - Sweep {never, 0.5, 0.75, 0.9} per preset in the re-tune, under a score where mana now binds: cancelling saves
    mana and costs time.
  - The logs' cancel rates (druid 20.8%, priest 18.3%, shaman 15.7%, paladin 10.4%) are printed beside it as a
    diagnostic, not a target.

The other option is to fit potions, runes and StopCast to each class's log rates. That calibrates execution down,
against the standing rule, so do it only if the user wants the healers to play like the logs.

## G5-G7: are the presets wrong under the score or under the game?

**Under the game, and the score is the reason.** Every preset choice heal_compare flags was screened and won or tied
under today's score:

- **Priest** (healing_sim.md:724-766):
  - Renew in 5 variants loses 0.3-1.0%.
  - Prayer of Healing after Flash Heal is never cast.
  - Flash Heal 7 alone ships (+0.56%).
  - The raid APL is four lines: FH at the lowest under 35%, PW:S under 60%, PoM on cooldown, and FH on anyone missing
    half an FH.
- **Druid** (healing_sim.md:673-690): Regrowth at whoever is under 95% gained +3.1%. Wild Growth waits until the
  most hurt is missing a whole heal (`druid_restoration_raid.json` lines 5-6).
- **Paladin** (healing_paladin.md:403-421):
  - Light's Vigil is "not kept" in either role.
  - Holy Shock at whoever is under 90% (+0.5%) is the on-cooldown Holy Shock.
  - Light's Vigil is a 1.5 s, 1,340-mana cast that pays through party heals, so its value is mana-per-heal, which
    today's score doesn't price.

A score that moves 0.5-0.8% for +2,000 mana makes every mana-cheap tool (Renew, PoH, Rejuvenation, Wild Growth,
Light's Vigil, a downranked Chain Heal) lose to the fastest top-up. Under split teams the priest runs dry at 142-184 s
on two bosses, so its Flash Heal spam now has a price.

**How to re-tune.** Use hand variant screens through the class generators, the pipeline of 2026-12-14:
priest_tuning/rots.py + presets.sh, druid_restoration_apl.py, paladin_holy_requests.py, and the shaman's request and
UI APL by hand.

- **Bar:** a gain over 2 paired errors of the normalized four-boss mean, screened at 300 fights, confirmed at 800 on
  another seed.
- **Variants:**
  - the logs' habits as candidate blocks;
  - the StopCast sweep;
  - flask, food and oil;
  - top phase-1 ranks after heal_rules removes the AQ-book ranks (G10);
  - every gate ±20-25%, as before.
- **The logs' mix** (heal_compare's tables) is printed beside the winner as a sanity check, not a target.
- **Not rotopt:** its healer objective (`-heal-roles`) is a gear search, and its rotation knobs reach only the tank
  slots (healing_sim.md:1210-1237). A healer rotation optimizer is a separate, larger MODEL, not needed for this wave.

Candidate blocks per class (from heal_compare's post-tuning logs):

- **Priest (Holy raid, Holy and Discipline tank):**
  - Renew on the hurt without it, blanket or gated at 0.3-0.6 of its heal, ahead of or after FH;
  - PoH when 3+ of a group are hurt, and Inner Focus into PoH;
  - PW:S blanket on the hurt (15% of the logs' healing, 16.6 casts) and on tanks;
  - Greater Heal 5 on the tank;
  - FH gated tighter (0.7-1.0 of its heal).
  - Wait for heal_rules' PoM trigger and jump fix first, since PoM is 30% of the healing.
- **Druid:**
  - Rejuvenation first on the hurt without it, at rank 9 and rank 8 (the downrank, half the logs' casts);
  - Wild Growth on cooldown at 3+ hurt;
  - Regrowth as the filler at 0.6-0.95;
  - Swiftmend on a Rejuvenation target under 50%;
  - Innervate on the team priest (HS1 plumbs the target).
- **Paladin:**
  - Light's Vigil on the most hurt party, followed by the free Holy Shock;
  - Holy Shock only under 50-70%, not on cooldown;
  - FoL as the main heal at 0.5-0.7 of its heal (the logs' 53%);
  - HL 9 / HL 8 above half mana;
  - the Judgement/Seal of Wisdom lines if the class owner has them (the logs' GCDs).
- **Shaman:**
  - Chain Heal rank 3 (10622) first, rank 4 when 3+ are hurt (the logs: rank 3 is half the Chain Heal);
  - Healing Wave / Lesser Healing Wave on the lowest single target;
  - Riptide at the most hurt.
  - Wait for heal_rules' Chain Heal jump fix.

## Fight length (the coordinator's heads-up: the encounter length is going to 170 s)

Every place my area depends on fight length, and what each should do:

| Where | Today | Should |
|---|---|---|
| The score's fight: `healscore.Fight.Duration` = the logs' median kill (healscore.go:216-224, `raidHealing.fightSeconds[1]`: Gharalis 178, Kathris 261, Dusksong 310, Anara 139 s) | per boss | **Keep the logs' own kills.** The files' damage, stretches, gaps and timed events (Kathris's Shriek moved to 235 s, Dusksong's 310 s) are fitted to them; 170 s would cut Dusksong almost in half and reweight mana against throughput. If the other agent edits the boss files' `fightSeconds` or durations, the bench follows them automatically, so every carry moves: HS1's A/B and the re-tune must run after that change lands. |
| A made-up profile with no logs: healbench `-dur` default 180 (main.go:77), `Fight.Duration`'s fallback to the encounter's duration | 180 s | Follow the new 170 s default (unscored; consistency only). |
| A longer or mana-limited score | not proposed | 2x the kill was measured and doesn't help (+1.0-1.2%); no length dependency is added. |
| Potion and rune counts: 2 min cooldown | 2-3 uses at 139-310 s | Follow the logs' kills as above. At 170 s a healer gets 2 potions and 2 runes; the logs' 0.8-1.3 / 0.3-0.55 are per kill at the logs' lengths, so compare at those. |
| APL conditions on remaining time (the shaman's Mana Spring at ≥20 s left) | per fight | Follow whatever length the bench runs. |
| rotopt `-heal-roles` (healscore's Duration) | the logs' kills | Same as the first row. |
| The report's healer section beside a 170 s DPS fight | the logs' kills | Keep, and say on the Method card that the healer bench fights each boss's median kill, not the DPS report's 170 s. If the user wants healers at 170 s, that is a question for them; my recommendation is no. |

The re-tune wave (HS4-HS7) and the report refresh (HS8) depend on the 170 s change landing.

## Bench cost

Per sim, against today (healing_sim.md, A cheaper bench: about 60% of the time is the rotations' checks, mostly the
stand-ins').

| Design | Per sim | Fights for today's error | Net |
|---|---|---|---|
| Split teams, raid (3 healers vs 4-5) | about 0.8x | 1x | about 0.8x |
| Split teams, tank (1-2 healers vs 4-5) | about 0.4x | about 2x (3.2% vs 2.2% at 400) | about 0.8x |
| Seats in one fight | tank seat about 2.2x (full raid), raid about 1.1x | 1x / about 0.8x | about 1.5x |
| Rate scaling | 1x (a few more events) | about 4x | about 4x |
| 2x the kill | 2x | 1x | 2x |

The per-sim factors are estimates from the stand-in counts and the 2026-12-14 profile, not timings. HS1 times the
role runs (CPU seconds, as the cheaper-bench section did).

Split teams are about cost-neutral overall. The report should raise the tank role to about 2,000 fights (from 1,000)
and keep the raid's.

## Tasks

| id | title | owns | depends | blocks | size | report? |
|---|---|---|---|---|---|---|
| HS1 | Split teams per role + bench plumbing (G12, StopCast per preset, Innervate target, mana/active at the carry) | tools/healscore/healscore.go, healscore_test.go, tools/healbench/main.go, main_test.go, docs/healing_sim.md (score sections) | ASK-1 (and ASK-2 for the StopCast default) | HS4-HS8 | M | yes (every carry; regenerated in HS8) |
| HS2 | Demonic Rune costs life | sim/core/consumes.go (**shared with heal_rules' flask/oil fix**: same implementor or after it), a test file in sim/core | heal_rules' G2 task (file order) | HS4-HS7 | S | maybe: casters' DPS presets drinking runes; check sim/testdata/report_hashes.txt |
| HS3 | Variant blocks for the logs' habits in the class generators | orchestration/tools/healers/priest_tuning/rots.py, druid_restoration_apl.py, paladin_holy_requests.py, a shaman variant script (new) | none (code only, no shipped preset change) | HS4-HS7 | M | no |
| HS4 | Re-tune Holy and Discipline priests | tools/healbench/req/priest_*.json, ui/healing_priest APLs, docs/healing_priest.md | HS1, HS2, HS3, heal_rules (flask/oils, PoM rules, AQ ranks, Insight, Mana Spring, dispels if they land as a tax), the 170 s change | HS8 | L | yes |
| HS5 | Re-tune the Restoration druid | req/druid_restoration*.json, ui/restoration_druid/apls, docs/healing_druid.md | same, without PoM | HS8 | L | yes |
| HS6 | Re-tune the Holy paladin | req/paladin_holy*.json, ui/holy_paladin/apls, docs/healing_paladin.md | same | HS8 | L | yes |
| HS7 | Re-tune the Restoration shaman | req/shaman_restoration*.json, ui/restoration_shaman/apls, docs/healing_shaman.md | same + heal_rules' Chain Heal jumps | HS8 | L | yes |
| HS8 | Re-rank with the new stand-ins, then refresh the report's Healing mode | tools/dps_report/tankheal.py, tankheal_text/heal.md, ui/dps_report (healing method and help text), docs/healing_sim.md (re-tune section), sim/testdata/report_hashes.txt | HS4-HS7 | - | M | yes: regenerate and `make dps-report-deploy` |

### HS1 spec (split teams + bench plumbing)

- **Logs.** `Logs` gains `TankShare` = hpsOnTanks / (hpsOnTanks + hpsOnOthers) from `raidHealing`.
- **Healers.** `Healers()` (healscore.go:477) returns:
  - tank role: `max(1, round(RaidHealers × TankShare))`;
  - raid role: `RaidHealers` minus that;
  - both role: `RaidHealers`.
  - `-healers` still overrides. A new `-team logs` keeps the old counts as a reference (as `-line fights` and
    `-copies` do).
- **G12.** At :674, apply the stretches when `Role != "raid"`. The both role is unscored and stays a diagnostic.
- **StopCast.** A player's own `StopCastOverheal` from its request is kept. `Options.StopCast` applies only when
  `-stopcast` is given. Every shipped request gets an explicit 0.5, so numbers don't move.
- **Innervate.** In the bench, a druid preset or stand-in gets `InnervateTarget` = the first other healer by the
  order priest, paladin, shaman (self when alone). Their requests keep self for the UI. A test checks the aura lands
  on the priest.
- **Diagnostics.** Each bracket sim already reads ManaEnd and the casts. Add the mana left share and the active
  share at the carry (interpolated between the two lattice sims) as healbench columns. Have tankheal carry them
  (`manaAtCarry`, `activeAtCarry`) so the page shows when mana is not what decides.
- **A/B to land it** (400 fights, seeds 101 and 202, the 4 bosses, every preset):
  - (i) the split teams against today;
  - (ii) the split teams + a totem-only shaman stand-in in the tank role's healer party;
  - (iii) the split teams + rate scaling (port the `HEALSCALE_MODE` hack as `-scale-by rate`; ship only if it beats
    (i) on errors per CPU second).
- **Acceptance:**
  - on the four-boss mean, +150 healing and +2,000 mana (the ship/none/dw sets in the scratch dir) each move every
    role's mean by ≥2 paired errors;
  - the ranking is stable between seeds (rho as the design audit measured);
  - each role's CPU time is reported.
- **Tests:**
  - `TestSplitTeams`: Kathris 1/3, Dusksong 2/3;
  - G12's tank DTPS in the both role on Gharalis within 5% of the tank role's;
  - StopCast and Innervate plumbing.
- **Docs.** Rewrite "The score" with the A/B table above and the cost. The carry-cache entries for the old bench must
  not warm-start the new one: key the cache on the team.

### HS2 spec

- **The rule.** Demonic Rune (item 12662, its use spell in client data, cite it) costs 600-1000 life on use.
  `makeManaConsumableMCD` gains a life cost for 12662, booked as self-damage that track_health sees.
- **The gate.** ShouldActivate also requires health above the cost's top plus a margin, as a careful player would.
- **Tests.** The rune lowers health by 600-1000 and never kills its user.

### HS3 spec

Add each candidate block listed under G5-G7 to the class generator as a named switch, each off by default, so a
switch produces the shipped request byte for byte. Add a runner that screens a list of switches through healbench
at 300 fights with paired seeds and prints the normalized gain ± its paired error, as priest_tuning/bench.sh does.

### HS4-HS7 spec (one per class, run in parallel)

- **Bench.** The HS1 bench at the current date, against the old stand-ins.
- **Screens, in order:**
  - consumables: flask, food and oil, with the potion and rune;
  - ranks;
  - StopCast {never, 0.5, 0.75, 0.9};
  - HS3's blocks one at a time, then the best two or three together;
  - the gates ±20-25%.
- **Bar.** Keep a change only over 2 paired errors (300-fight screen, 800 confirm on seed 202). Both roles.
- **Report back:**
  - the shipped deltas;
  - the spell mix against the logs (heal_compare's post-tuning table);
  - mana and activity at the carry;
  - Distilled Wisdom against no flask, the validity check.
- **Regenerate** the UI APL from the same generator.

### HS8 spec

- **Re-rank.** Re-run every preset with the re-tuned stand-ins (each re-tuned preset is also a stand-in) on 2 seeds
  at 800 fights. If a stand-in's change moved another preset by over 2 errors, the class owner re-confirms (one
  pass, no loop).
- **Report runs.** `tankheal.py run heal` (and the races through bench_races.py), at 1,000 raid fights and about
  2,000 tank fights.
- **Page text.** Update the Method card and help:
  - the split teams;
  - a tank carry under 1 is a ranking scale;
  - mana and activity at the carry;
  - the healer bench fights each boss's median kill, not the DPS report's 170 s.
- **Ship.** Regenerate (regenerate-dps-report), update the report hashes, deploy (`make dps-report-deploy`).

### Waves

1. **Wave 1, now:**
   - HS1 (after ASK-1);
   - HS3;
   - HS2 after or inside heal_rules' consumables task (consumes.go is shared);
   - heal_rules' rule fixes in parallel.
2. **Wave 2, after wave 1, all of heal_rules' healer fixes and the 170 s change:** HS4, HS5, HS6, HS7 in parallel,
   each in its own worktree. They share no files; they only meet through the stand-ins, which HS8 reconciles.
3. **Wave 3:** HS8, the one combined re-rank and report refresh for the healers.

## Questions for the user

**ASK-1. The team in each scored role.**

- **The change.** Today each role has the logs' whole healer count (4-5) on part of the damage. The proposal is each
  role at its share of the logs' healing: tank 1 (Dusksong 2), raid 3. That reverses the 2026-12-13 team size, which
  was made at your request; the separate tank and raid scores stay.
- **Recommendation:** yes. It is the only change tested that makes both +150 healing and +2,000 mana move the score
  by ≥3 errors (raid), at no extra cost.
- **What comes with it:**
  - tank carries under 1;
  - about 2x the tank fights in the report;
  - no Mana Tide for a 1-healer tank team unless the totem-only shaman A/B ships.
- **Alternatives:**
  - seats in one fight;
  - rate scaling;
  - scoring the both role;
  - longer fights.

  Each is weaker or costlier, and the last two overturn rulings.

**ASK-2. The healers' habits: ideal play or the logs'?**

- **Recommendation: ideal play.**
  - Potions as needed.
  - The Demonic Rune with its life cost (a rule fix).
  - StopCast tuned per preset under the new score.
  - The logs' potion, rune and cancel rates shown as diagnostics only.
- **Alternative:** fit each class to its logs (potions 0.8-1.3, runes 0.3-0.55, cancels 10-21%).

## Memory

Nothing new to save. Nothing in memory bore on this task.

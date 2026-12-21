# Healers: Warcraft Logs against the sim (2026-12-21)

The data files are in `/tmp/claude-0/s/770519810663/scratchpad/tankheal/`:

- Logs: `heal_logs.json`, with its summary in `heal_logs.md`.
- Sims: `heal_sims*.json` (the logs' healers in the bench) and `heal_presets*.json` (the presets as they ship).
- Comparisons: `compare_pre.md` (pre-tuning sims, the fair one for these logs) and `compare.md` (the default date).
- Rank, flask and post-tuning results: `ranktable.out`, `flasktable.out` and the `*_post*` files.

The tooling is on branch `heal-logs-compare` (worktree agent-a50e150dfac070edf):

- `tools/warcraftlogs/wclheal.py`: `fetch`, `summary` and `compare`.
- `tools/wclsim/healers.go`: `wclsim heal`.
- Both READMEs.

## What was measured

### The logs

- **First kills.** There are 22 kills on the four bench bosses (Gharalis 3345, Kathris 3346, Dusksong 3340, Anara 3341), from Dec 12-13. Every healer in them was read, 99 healer-kills in all:
  - Priest 33 (WCL labels every priest Holy; none came out Discipline)
  - Druid 30
  - Shaman 19
  - Paladin 17

  For each healer, I read their own events with resources (each cast carries its mana and cost) and the auras on them. Each kill also contributed its Healing table, roles and deaths.
- **Post-tuning kills.** A second set from Dec 16 or later is in `heal_logs_post.json`, read with no auras; see the section on it below.
- **Which logs count.** These first kills predate the Dec 15 class tuning. So they are compared against sims at `FOREVER_DATE=2026-12-14`, which gives the game before the tuning.

### The sims

- **Own gear and talents.** `wclsim heal` sims each log healer on their own gear and talents, mapped with no gaps except the Insight enchant (G9). It uses the preset of their class for the role, with its rotation, consumables and race. The healing bench runs at the logs' healer count, on our boss file, in three roles: both, raid and tank. There are 300 iterations each.
- **Presets.** The presets were run as they ship, the same way.
- **Most like the logs.** "Both" is the role closest to the logs: their healers split about 30/70 between the tanks and the raid (paladins 47/53). Only 6 of 99 put more than 60% on the tanks.

## Points

These are the Warcraft Logs points I spent: about 445 in all.

- 158 in the 12:18 UTC hour.
- About 285 in the hour before, which the tank agent shared, at 492 of 1,000.

I hit no 429.

## Throughput by class

The table shows relative throughput: each healer's EHPS over the mean healer of their kill, as a median.

| | Log | Sim, own gear, pre-tuning | Sim, own gear, current | Presets, pre-tuning |
|---|---|---|---|---|
| Priest | **1.20** | 0.93 | 0.88 | 0.99 |
| Druid | 1.08 | 1.11 | 1.01 | 1.11 |
| Paladin | **0.67** | 0.87 | 0.86 | 0.94 |
| Shaman | **0.73** | 0.93 | 1.05 | 1.00 |

In the logs, priests lead and paladins and shamans trail. The sim flattens this. It puts priests below the mean and lifts paladins and shamans to about the mean.

## Ranked gaps

The gaps are ranked by how much they move the healers' scores and their order.

### G1. Mana never binds in the scored roles

- **Logs.** Healers end a kill with 12-24% of their mana (median by class). Priests and druids spend about 12 s under 10%, and they are 90-98% active.
- **Bench, tank role at ×1.** Healers end with 93-99% of their mana and are busy only 12-36% of the time.
- **Bench, raid role.** They end with 54-83%. At their carry scale (×1.2-1.97) they still finish with 3,800-6,900 mana (`ranktable.out`).
- **The score barely tells the classes apart.** The carry, which is the score, is nearly the same for every class:

  | Role and boss | Carry range |
  |---|---|
  | Raid, Kathris | 1.391-1.412 |
  | Raid, Dusksong | 1.413-1.437 |
  | Raid, Anara | 1.205-1.230 |
  | Raid, Gharalis | 1.874-1.969 |

  Apart from Gharalis, the spread between classes is about one carry SE (0.015-0.02). So healing per mana (3.3-4.8 EH per mana by class) carries no weight in the ranking, though in the logs it decides who runs out.
- **Throughput and mana don't move the score either.** In the flask bench (`flasktable.out`, 400 iterations, paired seeds), every preset and stand-in swapped Supreme Power for Distilled Wisdom. That cost them 150 healing power, about 35-45% of their sheet's, and gave them 2,000 more mana.
  - The mean carry per preset and role moved by −0.027 to +0.028.
  - EHPS moved by −3% to +3%.
  - Taking away the Demonic Rune as well moved the means by at most −0.024.

  So the healers on the bench are bound by demand, with idle GCDs and spare mana. The carry measures who reacts to the spikes in time and on whom, not healing per cast, per second or per mana.
- **n.** 99 log healer-kills, 36 rows each in the rank and flask benches.
- **Causes.** Each of these lowers spending or adds mana:
  - The healers are judged at the logs' median kill (`tools/healscore/healscore.go:216`).
  - The carry search scales damage only until deaths reach the line, and deaths come before mana runs out.
  - Consumables give more mana than the logs show (G4).
  - The flask is wrong (G2).
  - There are no dispel GCDs (G3).
  - The stop-casting saves mana (G8).
- **Fix.**
  1. Make the inputs honest first: G2, G3, G4 and G8.
  2. Then add a mana-bound score, such as the carry at a sustained duration of about 1.5-2× the kill, or a "carry at the logs' end-of-kill mana" check.
  3. Report the share of mana left at the carry next to the score, so it shows when mana is not what decides.

### G2. Flask of Supreme Power heals in the sim but not in the game, so every preset picks it

- **Logs.** 83 of 99 healers carry Flask of Distilled Wisdom (17627, +2,000 mana). One carries Supreme Power.
- **Presets.** All 9 healer presets take Flask of Supreme Power, chosen because it "scores best" (`docs/healing_sim.md:1150-1161`).
- **Client data.** Spell 17628's only effect is aura 13, MOD_DAMAGE_DONE: misc 126, +150. It has no aura 135 (healing done). The client's Greater Arcane Elixir 17539 has the same shape, and the sim already gives it SpellDamage only.
- **The bug.** `sim/core/consumes.go:68-71` gives Supreme Power `stats.SpellPower: 150`. `Spell.HealingPower` (`sim/core/spell_result.go:338-341`) adds SpellPower, so that is +150 healing.
- **A second bug of the same kind.**
  - `sim/core/consumes.go:286-293` gives Forever's wizard oils `SpellPower: N` and `HealingPower: N` both.
  - The client's Wizard Oil 25111 is aura 13 +24 and aura 135 +24, so 24 healing.
  - The sim gives 48: the oil's healing is counted twice. Brilliant Wizard Oil (25113) is the same, 36 → 72.
  - This affects the druid, shaman and paladin (tank) presets, and the priest (raid).
- **Effect.**
  - The presets get about +174 phantom healing power, against a sheet of 315-460.
  - That explains the sim's per-hit sizes at the same ranks: +7-15% over the logs (FH, HL, HW and Regrowth, n of a few thousand heals; `perhit.py`).
  - The presets also start each fight 2,000 mana short of what the logs' healers carry.
- **Flask swapped, damage unchanged.** With the flask swapped to Distilled Wisdom (`flasktable.out`), the carries moved by at most 0.09: Dusksong's tank druid +0.091, the tank paladin +0.068 and the tank priest −0.064. The means per preset moved by at most 0.028. So today the bug moves the scores little (G1), but it inflates every heal and hides 2,000 mana.
- **Fix (mechanics).**
  - Supreme Power → `SpellDamage: 150`.
  - Wizard oils → `SpellDamage: N` plus `HealingPower: N` under Forever, or `SpellPower: N` alone.
  - Then re-run the consumable choice: Distilled Wisdom will win, as it does in the logs.

### G3. Dispels are not modelled, though they take 10-25% of some healers' GCDs

- **Dusksong.**
  - Druids cast Remove Curse 51 times a fight, 25% of their GCDs.
  - The curse is Ruination, dispelled 202 times. It is the one-shot that the raid side of our boss file drops as "unhealable".
- **Anara.** Priests cast Dispel Magic 22 times a fight (18% of GCDs) and paladins Cleanse 12.6 (10%), on Lunar Mark and Umbral Mark.
- **Kathris.** Druids cast Remove Curse 21 times (12%), on Tortured Mind.
- **n.** 22 kills (`disp.py`).
- **Cause.** The engine has no dispellable debuffs. `tools/encounters/dusksong.json` treats Ruination as unhealable raid damage.
- **Fix.**
  1. Add dispellable debuff events to the encounter format, each with a dispel class (curse, magic) and a cost if left on: Ruination's damage, the marks' effect.
  2. Give each class a Dispel action in its APL.
  3. Score the deaths from undispelled debuffs.
- **Cheaper stopgap.** A per-boss GCD and mana tax per healer class, at the logs' rates.
- **Who is scored too high today.** Druids on Dusksong, and priests and paladins on Anara.

### G4. The sim drinks more potions and runes than the logs

- **Sim.** 1.5-1.9 Major Mana Potions and 1.9-2.0 Demonic Runes a fight, about 24 mana/s.
- **Logs.** 0.8-1.3 potions and 0.27-0.55 runes (no rune at all in about 70% of kills), about 7-10 mana/s.
- **n.** 99.
- **Cause.** The presets' `defaultPotion` and `defaultConjured` are used on cooldown (`tools/healbench/req/*.json` consumes).
- **Fix.** Use the potion once a fight in the bench and runes in a minority of fights, or treat both as costs (the potion and rune budget per raid). This matters once mana binds (G1).

### G5. The Priest is scored low: the spell mix is off and Prayer of Mending overheals

- **Throughput.** Log 1.20 vs sim 0.88-0.93 (table above), n=33. Post-tuning: log 1.08 vs sim 0.86-0.90, n=40.
- **PW:S.** After the tuning, PW:S is 15% of the logs' priest healing (16.6 casts a fight), against 5% in the sim.
- **Spell mix.**

  | | PoM | Renew | FH | PoH | GH | PW:S | Heal | Holy Binding |
  |---|---|---|---|---|---|---|---|---|
  | Logs | 34% | 27% | 16% | 9% | 5% | 4% | 3% | 2% |
  | Sim | 31% | 0 | 59% | 0 | | 3% | | 7% |

- **Activity.** The sim's priest is busy 0.69 of the time vs 0.98 active in the logs, and gains 87 mana/s vs 113.
- **Innervate.** 16 of 33 log priests got Innervate from druids: their unlogged regen was 82.5/s, against 56.5/s for those without. The bench has no Innervate on other healers.
- **Prayer of Mending.**

  | | Sim | Logs |
  |---|---|---|
  | Overheal | 42-46% | 25% |
  | Hits a cast | 3.3 | 4.13 |
  | Crit | 19-21% | 30% |

  - n = 1,956 log PoM heals.
  - In the sim, 16% of PoM heals were triggered by a heal, and those overheal by 79%.
  - In the logs, 6.6% of PoM heals land with another healer's direct heal, against a 1% baseline. So heals do trigger it in the game too (the tooltip agrees), but less often.
- **Causes.**
  - PoM triggers on any non-periodic heal the holder takes, `OnHealTaken` (`sim/priest/healing.go:578`).
  - It jumps to a random alive player with no PoM (`sim/priest/healing.go:601-620`), which sends it to full-health players, and it doesn't check another priest's PoM.
  - The raid APL (`tools/healbench/req/priest_holy_raid.json`) has no Renew or Prayer of Healing.
  - The crit gap of about 10 points is not explained. Check the PoM heal's crit chance and any Forever talent crit on it.
- **Fixes.**
  - Gate the heal trigger, for example on heals that take the holder to full or on the client's proc flags.
  - Jump to injured players first.
  - Add Renew and PoH lines to the raid APL. This is a preset change, so it is proposed only.
  - Give the bench an Innervate on a priest when a druid is present.

### G6. The Paladin is scored too high, and so was the Shaman before the tuning

- **Paladin.** Log 0.67 vs sim 0.86-0.94. n=17.
  - Holy Shock: 17.6 casts a fight in the sim vs 10.2 in the logs. Its crit is 54-64% vs 47%.
  - Light's Vigil is 5% of log healing and 0 in the sim.
  - The logs' paladins spend GCDs on melee and Judgement for Seal of Wisdom; their active time of 0.90 includes them.
  - Overheal: sim 23-36% vs log 19%.
  - Cause: the preset APL keeps Holy Shock on cooldown, which the logs don't, and there is no Light's Vigil (`tools/healbench/req/paladin_holy*.json`). G2's phantom power also inflates every Holy Light.
  - Post-tuning: log 0.75 vs sim 0.86-0.92 (n=13). The logs cast FoL 53% (75 casts), HL 19%, HS 16% (9.5 casts) and LV 12%. The sim casts FoL 39%, HL 38%, HS 23% (17.9 casts) and LV 0.
- **Shaman.** Log 0.73 vs sim 0.93-1.05, n=19.
  - After the tuning, log 1.04 vs sim 1.09 (n=11), so the throughput gap closed. Chain Heal's overheal (32% vs 14%) and the mana at the end of the kill (8% vs 56%) still differ.
  - Chain Heal overheal: log 28% vs sim 8-13%. Hits a cast: 2.80 vs 2.96. Share of healing: 69% vs 84%.
  - HW and LHW are 20% of log healing vs 4%.
  - Log shamans downrank Chain Heal to rank 10622 on 28% of casts.
  - Cause: Chain Heal's jumps go to the most hurt among everyone, all in reach (`sim/shaman/healing.go:256` with `core.MostHurtAmong`; the comment at :15-18 assumes everyone is in range). In the game they go to the nearest hurt within 12.5 yd, so they hit a full player more often.
  - Fix: jump to a random hurt player in the target's party or group, or weight by a stack model. Rotation lines for HW/LHW and the downrank are proposed.

### G7. The Druid's rotation is not the logs' rotation, though its throughput happens to match

- **Throughput.** Log 1.08 vs sim 1.01-1.11. n=30.
- **Spell mix.**

  | | Rejuv | Regrowth | WG | Bloom | Swiftmend |
  |---|---|---|---|---|---|
  | Logs | 45% (57 casts) | 22% | 14% | 10% | 8% |
  | Sim | 1% | 92% (50 casts) | 0 | | |

- **Mana and casts.** Sim druids end with 43-59% of their mana vs 12% in the logs, and cast 16 a minute vs 22.
- **After the tuning** (n=14). The logs give Rejuv 52% (61 casts, half of them at rank 8), WG 15% and Regrowth 15%, against the sim's Regrowth 92%. Druids cast 26 a minute in the logs vs 15 in the sim.
- **Cause.** In `tools/healbench/req/druid_restoration_raid.json`:
  - "Regrowth at whoever is under 95%" (:228) sits above Wild Growth (:263) and Rejuvenation (:328).
  - WG waits until the most hurt target is missing its whole expected heal.
- **Fix (preset, proposed).** Put Rejuv first on those without it and WG on cooldown at 3 or more hurt, with Regrowth as the filler. The druid's score will change once G1 makes mana bind.

### G8. Stop-casting is too eager

- **Cancelled cast-time heals.** Sim 30-42% vs logs 9-21%:
  - Druid 20.8%
  - Priest 18.3%
  - Shaman 15.7%
  - Paladin 10.4%

  n ≈ 4,560 begincasts.
- **Cause.** The bench gives every healer `StopCast: 0.5`, which cancels a cast once half of it would overheal (`tools/healscore/healscore.go:135`, applied at :620; `sim/core/heal_comm.go:130`). This saves mana and lowers overheal, and so feeds G1.
- **Fix.** Fit StopCast per class to the logs' cancel rates, probably 0.75-0.9.

### G9. The Insight weapon enchant is missing

- **Logs.** 64 of 99 healers carry enchant 8216. Its proc, 1248758, has a 35% chance on a spell cast with a 45 s cooldown and gives aura 1299796, +100% Spirit. Its uptime in the logs is 14-19%.
- **Sim.** Not implemented. `wclsim` reports "not found, left off".
- **Fix.** Implement the enchant: Spirit doubles while it is up, and Spirit is Forever's casting regen.

### G10. Presets use the AQ-book ranks; the logs never do

- **Presets.** 7 of 9 presets cast the 1.11 ranks from AQ books: HL 25292, Rejuv 25299, HT 25297, HW 25357, GH 25314 and Renew 25315.
- **Logs.** Not one 25xxx cast in 177 healer-kills, pre-tuning and post-tuning. Rejuv: 1,708 casts, all at or below rank 9841. HL ≤ 10329, HW ≤ 10396, GH ≤ 10965 and Renew ≤ 10929.
- **The client.** It has Libram: Holy Light IX (21290) and Tablet of Healing Wave X (21291), so these ranks come from AQ drops and phase 1 players don't have them.
- **Rank bench.** Swapping every preset and stand-in to the logs' top ranks (`ranktable.out`) moved the carries by at most 0.06 (Dusksong tank paladin +0.058, Anara tank priest −0.042). Most moved 0.01, within SE. So the scores barely move today, but per-cast sizes and mana costs differ.
- **Fix.** Drop the 25xxx ranks under the phase-1 sources rule (standard 8a) unless a phase-1 source is shown.

### G11. Mana Spring is too generous

- **Sim.** Mana Spring gives every healer 5.5-5.7 mana/s.
- **Logs.** 2.2-4.0/s.
- **n.** 99.
- **Cause.** The shaman stand-in's totem reaches every bench healer's party. In the logs, not every healer's party has a shaman.
- **Fix.** Place healers in parties as the logs do. This only matters once mana binds.

### G12. The "both" role ignores the tank-swap stretches

This role is not scored.

- **Tank DTPS on Gharalis and Kathris.**

  | | Gharalis | Kathris |
  |---|---|---|
  | Both role | 1,205 | 726 |
  | Tank role | 455 | 296 |

- **Cause.** `tools/healscore/healscore.go:674`: the swap stretches apply only when `b.O.Role == "tank"`.
- **Fix.** Apply them to every role but raid. This matters only if "both" becomes a scored role, which would be the role closest to the logs.

## Post-tuning kills

There are 18 kills from Dec 16 or later: 5 on Dusksong, 3 on Gharalis, 5 on Kathris and 5 on Anara. They hold 78 healer-kills:

- Priest 40
- Druid 14
- Paladin 13
- Shaman 11

They were simmed at the current date. The files are `heal_logs_post.json`, `heal_sims_post.json`, `compare_post.md`, `rel_post.out` and `mix_post.out`. These reports name some abilities with their rank. wclheal now strips the rank from the name and counts ranks by spell ID.

**Relative throughput.** The table gives medians, with quartiles in brackets.

| Class | Log | Sim, own gear (both role) | Sim, own gear (raid role) | Presets (both role) |
|---|---|---|---|---|
| Priest | 1.08 (0.92-1.24) | 0.86 | 0.90 | 0.94 |
| Druid | 1.01 | 0.97 | 0.92 | 1.02 |
| Paladin | 0.75 (0.60-0.85) | 0.86 | 0.88 | 0.92 |
| Shaman | 1.04 | 1.09 | 1.10 | 1.11 |

The tuning lifted the logs' shamans from 0.73 to 1.04, and the sim now matches them. The priest is still about 0.2 low and the paladin about 0.11-0.17 high.

**Spell mix in the post-tuning logs.**

- **Priest:**
  - PoM 31% (OH 21%)
  - Renew 25% (30 casts)
  - **PW:S 15%** (16.6 casts, absorbs)
  - FH 11%
  - GH 8%
  - PoH 7%
  - Heal 3%

  The sim gives FH 61% (46 casts), PoM 28% (OH 47%, crit 19% vs 25%) and PW:S 5%.
- **Druid:**
  - Rejuv 52% (61 casts; half at rank 8, a downrank)
  - WG 15%
  - Regrowth 15%
  - Bloom 10%
  - Swiftmend 8%

  The sim gives Regrowth 92%.
- **Paladin:**
  - FoL 53% (75 casts)
  - HL 19%
  - Holy Shock 16% (9.5 casts)
  - **Light's Vigil 12%**

  The sim gives FoL 39% (47 casts), HL 38%, Holy Shock 23% (17.9 casts) and LV 0. Light's Vigil is implemented (`sim/paladin/lights_vigil.go`), but no preset APL casts it.
- **Shaman:**
  - Chain Heal 71% (OH 32%; rank 3, 10622, is half of it)
  - Riptide 15% (16.5 casts)
  - HW 7%
  - LHW 4%
  - Healing Stream 3%

  The sim gives Chain Heal 74% (OH 14%), Riptide 23% (25.8 casts) and HW+LHW 4%.

**Mana at the end of the kill**, logs vs sim:

| Class | Log | Sim |
|---|---|---|
| Druid | 18% | 48% |
| Paladin | 26% | 50% |
| Priest | 15% | 14% |
| Shaman | 8% | 56% |

The priest is the only class whose mana binds in the sim. It is also busy only 0.68 of the time, against 0.94 active in the logs, so it runs out of mana while idle, a sign its APL is mana-starved rather than slow.

**Ranks.** None of the 78 healers cast a 25xxx rank (G10 holds: 0 of 177 healer-kills in all).


## What I couldn't measure

- **Healing power on the log side.** WCL's combatantinfo carries gear, and the auras show the consumables, but the sheet's healing power isn't logged. So per-hit sizes compare sims on mapped gear against logs, not stat against stat.
- **Totem auras and their party reach.** WCL logs no Mana Spring buff for each party. The logs' Mana Spring is from `resourcechange` events.
- **Innervate on the post-tuning set.** Those kills were fetched without the Buffs query, to save points.
- **Whether the 25xxx ranks are truly unobtainable now.** I inferred it from 0 casts in 121 healer-kills.
- **The PoM crit gap's cause.** Sim PoM crits 19% vs 25-30% in the logs, while the sim's other heals crit 2-6 points above the logs: Holy Shock 53-64% vs 47%, Chain Heal 25-28% vs 20%. The PoM heal goes through `directHeal` (`sim/priest/healing.go:312`), so it may lack a crit source the game's PoM heal (401863) gets.
- **PoM per hit after the tuning.** Sim/log is 1.10, consistent with G2's phantom 174 healing power at PoM's 0.429 coefficient.
- **Healers' movement and range.** Logs carry positions only in some events, and I didn't read them.

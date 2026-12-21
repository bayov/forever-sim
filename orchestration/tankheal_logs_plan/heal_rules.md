# heal_rules: the healing sim's game rules and inputs against the logs (task prefix HR)

Designer's worktree: /home/user/forever-sim/.claude/worktrees/agent-a6e69fa403423c2ff (master 0a101f7b4, nothing changed
or committed). Helper scripts and outputs: /tmp/claude-0/s/770519810663/scratchpad/hr/ (`se.py` dumps a spell's client
SpellEffect rows, `item.py` traces an item's use spell, `spaudit.py` audits every `stats.SpellPower` grant against client
auras 13/135, `pom3.py`/`pom4.py`/`pom_any.py` read the cached WCL priest events, `dps_orig.txt`/`dps_fix.txt` the report
check below). Client tables: ~/.cache/wow-data/wago/1.60.1.71346. All WCL reads here were from the cache (0 points).

Note for every implementor: the report hash test needs the db tag:
`cd sim && go test -tags=with_db -run TestRaidForeverReportHashesStable .` (without the tag it fails "No item with id").

## Decisions per gap

| Gap | Decision | One line |
|---|---|---|
| G2 flask | FIX | Client 17628 is aura 13 only (+150 damage); sim gives SpellPower (damage+healing). |
| G2 wizard oils | FIX | Client 25109/25110/25111/25113 are aura 13 N + aura 135 N; sim gives SpellPower N + HealingPower N = 2N healing. |
| G2 other grants | FIX (data, low impact) | Three enchant overrides disagree with the client; every other SpellPower grant checked is right. |
| G9 Insight | MODEL | Enchant 8216 (proc 1248758 → aura 1299796, +100% Spirit 10 s, 35%, 45 s ICD) is not in the db or the sim. |
| G10 AQ ranks | FIX | Standards 8a already bans AQ-book ranks; the heal rank tables ignore `IncludeAQRanks()`. |
| G11 Mana Spring | DOCUMENT (+ASK) | Rule matches the client; the gap is coverage/uptime in the raid, not the totem. |
| G3 dispels | MODEL (+ASK) | Extend RaidDamageEvent with a dispel type; add class dispels and an APL dispel action; Ruination comes back as dispellable. |
| G5 PoM heal trigger | DOCUMENT (keep) | Client proc flags and the tooltip both say heals trigger it; the sim's excess heal-triggers come from where PoM jumps. |
| G5 PoM jump | MODEL | "Within 20 yards" is not modelled (jumps anywhere at random); needs a reach model, measured from WCL positions. |
| G5 PoM crit | MEASURE → ASK | No client crit source explains +11 points; measure the shape, then ask whether a measured rule may go in. |
| G6 Chain Heal jump | MODEL | "Most hurt" is right for target type 45; the missing part is the jump radius (same reach model as PoM). |
| G8 stop-cast | DOCUMENT | Rule (free cancel decided a reaction time before the end on seen health) is the game's; the 0.5 threshold is heal_score's. |

## G2. Spell power that heals in the sim but not in the game

**Evidence (client 1.60.1.71346).**
- Flask of Supreme Power 13512 → spell 17628: one effect, aura 13 (MOD_DAMAGE_DONE) misc 126 bp 150. No aura 135. Same
  shape as Greater Arcane Elixir 17539, which the sim already gives `SpellDamage`.
- Wizard oils: item → enchant spell (25117/25119/25121/25122) → SpellItemEnchantment 2623/2626/2627/2628 → equip spells
  25109/25110/25111/25113, each aura 13 N **and** aura 135 N (Brilliant also aura 57 +1 crit). So Forever's oil is N damage
  and N healing.
- `sim/core/spell_result.go:338-341`: `HealingPower() = SpellPower + HealingPower (+ target bonus)`; damage
  (`:283-289`) = school + SpellPower + SpellDamage. So `SpellPower` is "damage and healing" and the item DB already uses
  that convention (`tools/database/forever_wowhead.go:107-112`).
- Bugs: `sim/core/consumes.go:68-71` (flask `SpellPower: 150` = +150 healing that doesn't exist) and
  `sim/core/consumes.go:286-293` (oils `SpellPower: N` + Forever `HealingPower: N` = 2N healing).
- Mana oils (`:294-308`) match the client (25114/25115/25116: aura 85 MP5 + aura 135 healing). Foods
  (Smoked Sagefish, Sagefish Delight, Nightfin Soup, Lobster Stew, Briny Seafood Stew: aura 227 → 1249520 aura 13 only) are
  correctly `SpellDamage`. Fengus' Ferocity's Forever SpellPower 115 is already sourced (`buffs.go:2462`).
- `spaudit.py` over all 72 `stats.SpellPower` grants in sim/: every one whose spell ID is nearby in the code has both aura 13
  and 135 (pvp/pve 23s → 14047, Briarwood Reed 1318326/7, Guard Captain 1318002-4, Draconic Infused Emblem 1318930,
  Phantomspeaker 1307334, druid/shaman relics, dungeon-set procs 27499/27775). The ones with no ID in reach are classic
  "damage and healing" set bonuses by their comments and synthetic trinkets; none is in a healer preset as a damage-only
  bonus that I could find. `scratchpad/hr/spaudit.out` lists them for HR1's implementor to spot-check.
- Enchants: `assets/db_inputs/forever_enchants.json` (client-generated) is right, but `tools/database/enchant_overrides.go`
  wins in db.json for three: 2605 Zandalar Signet of Mojo `SpellPower 18 + HealingPower 18` (client 9346: 18/18 → should be
  `SpellPower 18`), 2504 Enchant Weapon - Spell Power `SpellDamage 30` (Forever client 22747 has aura 135 30 too → `SpellPower
  30`), 2505 Healing Power `HealingPower 55` (client 22748: 135 55 + 13 19 → add `SpellDamage 19`). All three are ZG/MC
  (phase 4 / MC formula), no current preset uses them (only old ui/elemental_shaman phase_N gear sets), so it's data hygiene.

**DPS Report effect, verified.** With the flask and the four oils changed to `SpellDamage` (Forever oils keep `HealingPower
N`), all 68 report requests give the same DPS and the same player-0 HPS to 4 decimals (`scratchpad/hr/dps_orig.txt` vs
`dps_fix.txt`, identical). 13 of 68 result hashes move (shaman enhancement ×4, warlock ×9: non-DPS fields of the result,
e.g. stat splits in pets/logs), so `sim/testdata/report_hashes.txt` is rewritten in the same commit with the reason. No DPS
re-sim/deploy is needed for the Damage mode. Tank bench: the Protection paladin's Wizard Oil heals 24 less (negligible).

**Healing presets.** All 9 `tools/healbench/req/*.json` take Flask of Supreme Power; 6 take Wizard Oil (now worth 24
healing instead of 48, so Lesser Mana Oil's 20 healing + 10 MP5 likely wins). After HR1 the presets lose ~174 phantom
healing power (150 + 24) and should re-pick: Distilled Wisdom (+2,000 mana, as 83 of 99 log healers) is expected to win.
That re-pick is **heal_score's retune wave** (docs/healing_sim.md:1150-1161 "scores best" note goes with it).

## G9. Insight (weapon enchant 8216)

- Client: SpellItemEnchantment 8216 "Insight", effect 3 (equip spell) 1248758. 1248758: aura 42 (PROC_TRIGGER_SPELL) →
  1299796; SpellAuraOptions: ProcChance 35, ProcCategoryRecovery 45000 (45 s ICD), ProcTypeMask 0x14000 = done helpful magic
  spell (0x4000) + done harmful magic spell (0x10000), so direct heals, HoT applications and nukes, not periodic ticks.
  1299796: aura 137 (MOD_TOTAL_STAT_PERCENTAGE) bp 100, misc B 16 (bit 4 = Spirit), DurationIndex 1 = 10 s.
- Source: Formula: Enchant Weapon - Insight (249479, taught spell 1248757) sold by vendors 248199/256732 for 45 of
  currency 3402 (`forever_wowhead_recipes.json:812`), so phase 1, standards 8a fine.
- Logs: 64 of 99 healers carry it, uptime 14-19%. Expected sim uptime ≈ 10 / (45 + cast interval / 0.35) ≈ 17-20% for a
  90%-active healer, which is the check.
- Not in the db (`forever_enchants.json:356` has it with `"other": ["spell 1248758 aura 42"]`, stats `{}`), so wclsim says
  "not found, left off" (`tools/wclsim/main.go:660`).

## G10. AQ-book ranks

- Standards 8a (orchestration/standards.md:52, 13:35 ruling) already puts AQ-book ranks out; `core.IncludeAQRanks()`
  (`sim/core/config.go:12-14`) is false under Forever and 20 DPS spells honour it. The heal rank tables don't:
  `sim/paladin/healing.go:49` (HL IX 25292), `sim/priest/healing.go:74` (GH V 25314), `:98` (PoH V 25316), `:128` (Renew X
  25315), `sim/druid/healing.go:100` (HT XI 25297), `:140` (Rejuv XI 25299), `sim/shaman/healing.go:54` (HW X 25357).
  `KnowsRank` (`sim/core/spell_ranks.go:159`) only checks level.
- Obtainability: the books are client items 21284 (Codex of Greater Heal V), 21285 (Codex of Renew X), 21287 (Codex of
  Prayer of Healing V), 21290 (Libram: Holy Light IX), 21291 (Tablet of Healing Wave X), 21294 (Book of Healing Touch XI),
  21296 (Book of Rejuvenation XI). Their only source in our inputs is AtlasLoot Forever v1.6.5: drop in zone 3429 (Ruins of
  Ahn'Qiraj), "Class books". Not in Wowhead's Forever items, foreverchanges loot, revealed or seen-in-game lists. AQ isn't
  open (Forever is before Molten Core). Logs: 0 casts of any 25xxx rank in 177 healer-kills.
- So the presets must not use them. The phase-1 top ranks (the logs' maxima): HL 10329, GH 10965, PoH 10961, Renew 10929,
  HT 9889, Rejuv 9841, HW 10396.
- Effect today is small (rank bench `ranktable.out`: carries move ≤0.06, most ~0.01), but per-cast size and cost change.

## G11. Mana Spring

- Client: totems 5675/10495/10496/10497 summon; buffs 5677/10491/10493/10494 are effect 35 (APPLY_AREA_AURA_PARTY), aura 24
  (periodic energize) every 2000 ms, bp 4/6/8/10, radius index 10 (30 yd). The sim's table (`sim/core/buffs.go:2005-2009`:
  10/15/20/25 MP5; Restorative Totems ×1.25) and the shaman's own totem match. So 5.0/s, 6.25/s improved.
- The bench (`tools/healscore/healscore.go:547-573`) puts all healers in healer parties with the shaman stand-in second in
  `DefaultStandIns`, so every healer of the first healer party has a real totem all fight: 5.5-5.7/s.
- Logs (per healer, `mana.gains["Mana Spring"]/secs`): 77 of 99 healers get any; those who do get a median 3.53/s (p75 4.8,
  max 6.6 ≈ improved, fully up). Per class median including zeros: priest 2.56, druid 2.36, paladin 2.54, shaman 4.34. So
  ~22% of healers had no shaman in their party, and the rest ~60-70% uptime (water-slot swaps to Mana Tide / Healing Stream /
  cleansing totems, 30 yd reach, totem deaths).
- Not a rule or measurement error: a raid-layout and uptime difference. "Plays perfectly" favours the bench's layout
  (a shaman in the healers' party). DOCUMENT; it matters only once mana binds (G1). If the user wants log-like coverage, it
  is a bench layout knob in healscore.go (heal_score's file), or HR6's reach share at 30 yd applied to party auras.

## G3. Dispels

**Client data of the debuffs (SpellCategories.DispelType, SpellMisc duration):**

| Debuff | Spell | Type | Duration | Effect |
|---|---|---|---|---|
| Ruination (Dusksong) | 1272973 | Curse (2) | 10 s | aura 3 periodic every 10 s: one tick at the end (logs 9,471-11,027 Shadow, lethal) |
| Lunar Mark (Anara) | 1271351 | Magic (1) | permanent | aura 3 25 every 3 s, aura 61 scale; boss file: ends in Lunar Expulsion burst |
| Umbral Mark (Anara) | 1271352 | Magic (1) | permanent | aura 3 15 every 2 s; ends in Umbral Expulsion |
| Tortured Mind (Kathris) | 1289435 | Curse (2) | 12 s | aura 4 dummy (server effect); boss file has 1,863-3,749 hits |

**Logs (heal_logs.json `dispels`):** Dusksong druids Remove Curse 50.9 a kill (n=9 druid-kills); Anara priests Dispel
Magic 21.7 (n=9), paladins Cleanse 12.6 (n=5); Kathris druids Remove Curse 21.0 (n=4). Ruination: 202 dispels in 6 kills,
11 deaths of 12 undispelled targets in 2 kills (dusksong.json raidSource).

**Engine today:** no dispels anywhere in sim/ (no Remove Curse, Cleanse, Dispel Magic). `RaidDamageEvent`
(proto/common.proto:1290-1361) already has ticks, tick_seconds, share, healing_taken debuffs: a dispellable event is a small
extension. `tools/encounters/dusksong.json` leaves Ruination out of the raid side as unhealable (line 20 and raidSource).

**Design (recommended over the GCD tax, since the event machinery exists):**
1. Proto: `RaidDamageEvent.dispel_type` (Magic/Curse/Poison/Disease; none = today), `others_dispel_share` and
   `others_dispel_delay_seconds` (mean, spread): the share of applications non-healers (mages for curses) remove, and when.
   Optional `burst_on_end` min/max for the marks if HR5a shows the expulsion is the mark's end (and whether a dispel fires it).
2. Engine (sim/core/raid_damage.go): a landed dispellable event puts a per-player aura carrying the type; its scheduled ticks
   belong to the aura; a dispel removes the aura and cancels the remaining ticks. Others' share is an automatic removal after
   the drawn delay. Metrics: dispels per healer.
3. Class dispels (client data for cost, GCD, range): druid Remove Curse 2782, Abolish Poison 2893; priest Dispel Magic
   527/988, Abolish Disease 552; paladin Cleanse 4987, Purify 1152; shaman Cure Poison 526, Cure Disease 2870.
4. APL: a `castDispel` action (or a `DispelTarget` unit reference) ready when a raid member has a debuff the spell removes,
   seen after the reaction time, aiming at the one that expires soonest. The healer req lines that use it are heal_score's
   (priority is a choice).
5. Boss files: `tools/encounters/raid_from_logs.py` emits dispellable events instead of dropping them; regenerate dusksong
   (Ruination), anara (marks), kathris (Tortured Mind).

**Does a dispel make Ruination healable?** Yes. It is lethal only if nobody removes it within 10 s; with dispels it becomes
a healer responsibility (druids' GCDs, mages' share), and the deaths that remain are the undispelled ones, as in the logs.
Caveat: the carry search scales damage, and Ruination's deaths don't depend on the scale, only on dispel capacity; with
others' share set from the logs, a team still dies to it only when it lacks dispel capacity. Which team that should be is
the ASK below.

**Stopgap if HR5 slips:** a per-boss per-class GCD+mana tax at the logs' rates (druid 50.9/kill on Dusksong, 21/kill on
Kathris; priest 21.7 and paladin 12.6 on Anara). Not recommended as the end state: it charges the cost without the benefit.

## G5/G6. Prayer of Mending and Chain Heal rules

**PoM trigger (keep).** The PoM aura 1240849 (rank 1: 401877) has ProcTypeMask 0x800AAAA8: taken melee, ranged, spell
(0x20/0x200), **taken helpful spells (0x800, 0x8000)**, harmful (0x2000, 0x20000) and periodic (0x80000), CumulativeAura 5
(the charges), ProcChance 100. Tooltip 401859: "the next time they take damage or receive healing"; the wiki's: "or receive
non-periodic healing". So `OnHealTaken` (`sim/priest/healing.go:578-582`, non-periodic only) is the rule. Re-measured with
the sim's definition (any heal, the priest's own included, within 15 ms): 8.2% of 1,956 log PoM heals land with a direct heal
(baseline 1.0%), overheal 45% on those; the heal_compare's 6.6% left out the priest's own heals. The sim's 16% (79% overheal)
is high because PoM sits on players nobody damages (next point), so heals reach it first.

**PoM jump (model).** Tooltip: "jumps to a party or raid member within 20 yards". Client: jump spells 401880/1240918/1240919
are server dummies, target 22/30 (allies around), radius index 9 = 20 yd. Whether the server picks at random or prefers the
injured is not in the client. The sim (`sim/priest/healing.go:601-620`) picks any alive non-filler without a PoM at random,
the whole raid in reach. (heal_compare says it "doesn't check another priest's PoM": it does, the tag is shared, :611.)
Logs give target positions (`x`,`y`, resourceActor 2) on every heal event, so the 20-yd neighbourhood and the jump rule are
measurable from the cache.

**Chain Heal (model).** Client 1064/10622/10623: effect 10, ImplicitTarget 45 (chain-heal ally), 3 targets, amplitude 0.5.
Target type 45's server rule (TrinityCore-style cores) is the ally with the largest health deficit within the jump radius
of the previous target. The sim's `core.MostHurtAmong` (`sim/shaman/healing.go:256`, comment :15-18 "everyone is in reach")
has the deficit rule but no radius, so its jumps always find someone hurt: overheal 8-14% vs logs 28-32%. The same reach
model fixes both spells; the party restriction (`chainHealCandidates`, :296) is checked in HR6a.

**Reach model (recommended).** An encounter-level share of the raid within r yards of a player (12.5 and 20 yd, measured
per boss from WCL positions; default 1 = today's behaviour, so the DPS report and other benches don't move). A jump draws
its in-reach set from that share; PoM picks among it by the measured rule, Chain Heal the largest deficit among it. Later
the 30-yd share can serve party auras (Mana Spring, G11) if the user wants log-like coverage.

**PoM crit (measure, then ask).** Logs: PoM crits 30.1% (n=1,956) pre-tuning and 24.8% (n=1,928) post, against the same
priests' Flash/Greater/Heal/PoH at 17.7% / ~15%: +11 points. Per priest it is a fairly constant offset (27 priests; e.g. a
priest at 4% other-heal crit still crits PoM 31%, n=74), and by bearer class it's flat (warrior 30.0% n=577, paladin 30.3%,
druid 28.8%, shaman 30.2%, warlock 35.8%, hunter 21.5% n=65, self 21.7% n=46). Client: the only spellmods on the PoM heal's
mask [0,0,0,0x200000] are Inner Focus (+25% crit, consumed by the next cast) and Twin Disciplines (+5% damage done);
Holy Specialization's mask covers the cast 401859, not the heal, though the sim applies it to the heal
(`sim/priest/talents.go:170-179` via `healCodes`). So nothing in the client gives PoM +11. The logged heal IDs are
1313379/1313381 (per rank; same SpellMisc/class mask as 401863). Hypotheses to test: two crit rolls (1-(1-c)² = 32% at
c=17.7%, fits pre), a flat bonus, the bearer's crit. If none has a client source, a measured rule needs a user ruling.

## G8. Stop-casting (rule part only)

`sim/core/heal_comm.go:111-136`: a heal with a cast time is checked a reaction time before it ends and cancelled when the
seen deficit is under (1-StopCast) of the expected heal; `interruptHardcast` (`sim/core/gcd.go:111`) resets its cooldowns.
In the game a cancelled cast costs no mana and the GCD started at cast start has run out by then, so the mechanics are the
game's. The cancel rate (sim 30-42% vs logs 9-21%) comes from the 0.5 threshold every healer gets
(`tools/healscore/healscore.go:135`, :620), a player-behaviour knob: heal_score's. DOCUMENT. (A one-line check for whoever
retunes it: a cancelled cast neither spends mana nor restarts the five-second rule, `sim/core/mana.go:281-300`.)

## ASK the user

1. **Dispel duty in the bench.** Ruination is a curse only druids (and mages) remove. Options: (a) the bench's non-healers
   remove the logs' non-healer share and anything no team healer can remove, healers who can take their share (no
   composition penalty, a druid pays its GCDs); (b) only the logs' non-healer share, so a team without a druid takes the
   rest as deaths; (c) healers do all of it. **Recommend (a).**
2. **Debuffs whose cost the sim can't see** (Tortured Mind's dummy aura; the marks if dispelling doesn't change the
   expulsions): (a) model only measured costs, so an ideal APL may not dispel them; (b) charge the logs' dispel rate as a
   GCD tax because players do it. **Recommend (a) where HR5a finds a cost, (b) otherwise, documented as a choice.**
3. **PoM crit.** If HR7 finds no client source: (a) keep the client's rules and document the 11-point gap; (b) add a
   measured PoM crit rule (Forever measurement tier, n≈3,900). **Recommend (b), with the measurement in the docs and test.**
4. **Mana Spring coverage.** Keep the ideal layout (a shaman in the healers' party, 5.5/s) or the logs' (78% coverage,
   ~3.5/s)? **Recommend ideal** (standing "plays perfectly" rule); revisit when mana binds.

## Tasks

| id | title | owns | depends | size | report? |
|---|---|---|---|---|---|
| HR1 | Flask and wizard oils: damage only / Forever healing once | sim/core/consumes.go, consumes test, sim/testdata/report_hashes.txt (shared) | — | S | hashes only (13 lines; DPS unchanged) |
| HR2 | AQ-book heal ranks out under Forever | sim/core/spell_ranks.go (or config.go), class healing tests, tools/healbench/req/*.json rank IDs (shared with heal_score) | — | S | Healing mode; DPS none (verify) |
| HR3 | Insight enchant + three enchant overrides | sim/common/enchant_effects.go, tools/database/enchant_overrides.go, assets/database/db.* (generated, shared) | — | M | none (no preset has it yet) |
| HR4 | Measure dispellable debuffs (WCL, ≤60 points) | scratch only + a findings note in docs/healing_sim.md | — | S | no |
| HR5 | Dispellable debuffs: proto, engine, class dispels, APL action | proto/common.proto + proto/apl.proto (shared), sim/core/raid_damage.go, new sim/core/dispel*.go, class dispel spell files, APL action files | HR4 | L | none (fields default off) |
| HR6 | Boss files with dispellable events | tools/encounters/raid_from_logs.py, dusksong/anara/kathris.json (shared with tank areas) | HR5 | M | Healing/Tanking modes |
| HR7 | Measure reach, PoM jump rule, CH jump rule, PoM crit (cache, 0 points) | scratch + docs/healing_priest.md, healing_shaman.md notes | — | S | no |
| HR8 | Reach model for PoM and Chain Heal jumps | proto/common.proto (Encounter fields, shared), sim/core/heal_targets.go, sim/priest/healing.go, sim/shaman/healing.go, encounter JSON reach fields | HR7 (and HR6 for the JSONs) | M | none (default reach 1) |
| HR9 | PoM crit rule (only if the user rules 3b) | sim/priest/healing.go, priest tests | HR7, ASK 3, HR8 (same file) | S | Healing mode |

**Specs and checks:**
- **HR1.** Flask `SpellDamage: 150` (Classic too: vanilla 17628 is the same). Oils `SpellDamage: N` (+1% crit for
  Brilliant) and `HealingPower: N` under Forever only. Test: a Forever priest's `HealingPower()` is unchanged by the flask and
  +24 with Wizard Oil; damage power +150/+24. Run the hash test with `-tags=with_db`, rewrite report_hashes.txt with
  `RAID_FOREVER_HASHES=testdata/report_hashes.txt` (expect exactly the 13 lines above) and say why in the commit. Blocks
  heal_score's consumable re-pick (expect Distilled Wisdom; oil choice re-run).
- **HR2.** A core set of the seven AQ-book heal ranks (25292, 25314, 25315, 25316, 25297, 25299, 25357, with the book items
  and the AtlasLoot AQ20 source in the comment); `KnowsRank` false for them when `!env.IncludeAQRanks()`. Mechanical swap of
  those IDs in the healer req JSONs (and any tankbench/ui healer APL that names them) to 10329/10965/10929/10961/9889/9841/
  10396. Tests per class: a Forever level-60 healer doesn't know the rank, a Classic one does. Hash test (expect no move).
  Land before heal_score's retune wave, or fold the JSON swap into it if heal_score edits those files in wave 1.
- **HR3.** db: Insight 8216 as a weapon enchant (phase 1, formula 249479). Effect: proc on non-periodic helpful/harmful
  spell casts, 35%, 45 s ICD, 10 s aura 1299796 doubling Spirit (`NewDynamicMultiplyStat(Spirit, 2)`). Also set the three
  overrides to the client (2605 → SpellPower 18; 2504 → SpellPower 30 under Forever; 2505 + SpellDamage 19). Tests: proc
  chance/ICD/duration; a healer sim shows 17-20% uptime (logs 14-19%); wclsim maps 8216 (no "left off" in 64/99 healers).
  Blocks heal_score's enchant pick.
- **HR4.** For Ruination, Lunar/Umbral Mark, Tortured Mind on the 22 kills: applications per kill and per non-tank,
  dispels by class (healer vs not), time to dispel, what happens undispelled (deaths, damage) and whether a mark's dispel
  or end fires its Expulsion. Use the raid fetch cache first, then WCL Dispels events. Output: numbers for HR5/HR6 fields.
- **HR5.** As in "Design" 1-4. Tests: a curse event's tick is cancelled by Remove Curse; others' share removes the logs'
  fraction at the logs' delay; a dispel costs the client mana and a GCD; the APL action targets the soonest-expiring debuff.
  Hash test (expect no move).
- **HR6.** raid_from_logs.py emits dispellable events; regenerate the three files; check_files.py passes. Check: on
  Dusksong a druid preset spends ~25% of GCDs dispelling (logs 51/kill per druid at ~200 GCDs) and undispelled Ruination
  deaths match the logs' rate for a team like theirs. Blocks heal_score's dispel APL lines and its mana-bound score (G1).
- **HR7.** From cached heal events: per boss, the share of the raid within 12.5/20/30 yd of a player (positions of
  everyone healed within ±1 s); for each PoM jump the bearer's deficit rank among in-range players (random vs injured-first);
  for each Chain Heal jump whether it took the max deficit within 12.5 yd and whether it left the target's party; PoM crit
  regression (priest's other-heal crit, Holy Spec points, Inner Focus, bearer class; two-roll vs flat). Output: numbers and
  the rule for HR8/HR9; write the logs' PoM trigger share by the sim's definition (8.2% any heal incl. own).
- **HR8.** Encounter reach shares (default 1); a `core` helper that draws the in-reach set; PoM jump picks by HR7's rule
  among it, Chain Heal the max deficit among it. Tests: share 1 reproduces today's results bit for bit; share s limits the
  candidates. Check on the bench (both role, 300 iterations): PoM overheal toward 25% (now 42-46%), heal-triggered PoM share
  toward ~8% (now 16%), Chain Heal overheal toward 28-32% (now 8-14%), hits a cast 2.80 (now 2.96).
- **HR9.** Only on ruling 3b: the measured PoM heal crit rule with its source in the comment; test pins the rate.

**Waves.**
- Wave 1 (parallel): HR1, HR2, HR3, HR4, HR7. HR1 and HR2 both may touch report_hashes.txt: the second to land rebases and
  re-runs the hash test.
- Wave 2: HR5 (after HR4), HR8 (after HR7; its JSON fields can land after HR6 or as their own small commit).
- Wave 3: HR6 (after HR5), HR9 (after the ruling and HR8, same file).
- Then heal_score's retune wave (consumables, Insight, ranks, dispel lines, StopCast) and the Healing/Tanking mode re-sim
  and deploy (regenerate-dps-report).

**Not mine, flagged:** G4 potion/rune use and Innervate on priests (16/33 log priests got it: unlogged regen 82.5/s vs
56.5/s) are bench inputs for heal_score; G12 is heal_score's.

# Findings: tank_mechanics

## Open

### tank_mechanics-20261207-1: No test pins Libram of Law's 4% on the Judgements, now that the Max threat Protection paladin wears it
- severity: low (the mechanic matches the client and the Nov 25 hotfix; only the test is missing)
- affects: Protection paladin (tools/tankbench/req/paladin_protection_max_threat.json, ranged 272435, Seal of Righteousness)
- found: 2026-12-07, master aae89c250
- evidence: tier 1, client 1.60.1.71309 item 272435 equip spell 1291086 (aura 108, +4); hotfix t/2403040/16 adds Judgement of Command. Sim: sim/paladin/sor.go:93, soc.go:93, seal_of_fury.go:123 multiply by 1.04 when Ranged().ID == LibramOfLaw. No *_test.go under sim/ references LibramOfLaw or 272435 (grep), so a broken ID check or a dropped multiplier would pass every test. Pass 35 found it on no tank preset; the paladin re-rank (21f6386ae) puts it on Max threat.
- proposed fix: a test in sim/paladin/protection/ (or retribution/forever_items_test.go beside TestLibramOfInvocation) that casts Judgement of Righteousness, Fury and Command with and without 272435 on a fixed seed and wants a 1.04 ratio.
- needs: worker fix


### tank_mechanics-20261206-1: TestForeverWardenTank fails on master: the re-ranked Balanced Warden gear gives 4.8% block and 4.8% parry, under the test's 5% floor
- severity: low (no mechanic is wrong; a red test on master hides the next real Warden break)
- affects: Warden shaman (sim/shaman/warden/forever_test.go:466-467, tools/tankbench/req/shaman_warden_balanced.json)
- found: 2026-12-06, master ba4bd132d
- evidence: `go test -tags=with_db ./sim/shaman/warden/` -> "forever_test.go:467: block 0.048, parry 0.048 and block value 56, want a shield's block and Spirit Weapons' parry". fddbd4ac0 (Warden Balanced Phase 0 re-rank) swapped ten items in the request the test reads and drops its Defense: 5% base block/parry less 0.04% a missing Defense point against a level 63 boss gives 4.8% with about 305 Defense, so the shield (block value 56) and Spirit Weapons are there and the outcome table is right. The same run also shows TestEnhancement's TPS/DPS baselines drifting (336.276 -> 336.559 DPS), likely d1c2861b9's Maelstrom Weapon item-proc change (not tank scope).
- proposed fix: lower the floor to `sheet.Block < 0.04 || sheet.Parry < 0.04` (a Warden with no shield has 0 block, so the block check still catches that; the parry floor's margin against a missing Spirit Weapons is not measured), or pin the test to its own fixed gear instead of the bench request; regenerate the enhancement baselines.
- needs: worker fix
- pass 52 (2026-12-08, master a557c7f2e): 432aad6d2 swaps item 21532 for 20154 in the Balanced Warden request; the test still fails (block 0.048, parry 0.048, block value 55).

### tank_mechanics-20261205-2: Righteous Fury's two threat rows multiply (Holy x3.42) with no source for that; at 80% all threat, adding them instead (x2.7) takes 17% off the paladin's TPS and drops it below the warrior and bear
- severity: high (moves Protection paladin's place in the tank ranking; the reading itself may well be right)
- affects: Protection paladin (all three Level 60 presets; Max threat and Balanced now seal Righteousness, so nearly all their non-white threat is Holy); the same rule decides Defensive Stance x Defiance and Bear Form x Feral Instinct, smaller there
- found: 2026-12-05, master 001cdfc3c
- evidence: client 71309 (tier 1) gives 25780 two A_MOD_THREAT rows, #0 misc 2 (Holy) bp 90 and #4 misc 127 bp 33; Blizzard's Dec 4 post (t/2438971, tier 1 notes) raises the all-threat row to 80%. Neither says how two A_MOD_THREAT auras on one target combine. sim/paladin/righteous_fury.go:30-47 multiplies them ("each percent row is its own factor"; PseudoStats x1.8, Holy spells x1.9, Holy 3.42 in all), docs/tank_paladin.md:90 labels that "client", and verdicts.md has carried "how Righteous Fury's two multipliers stack" as open since pass 1. At 33% the two readings were 12% apart on Holy threat (2.53 vs 2.23); at 80% they are 27% apart (3.42 vs 2.7). Measured: patch `$AUDIT_WORK/tank_mechanics/rf_additive.patch` (Holy factor (1.8+0.9)/1.8 under Forever), tankbench -labeled 3000 iters, each request's own encounter: paladin_protection_max_threat (= Balanced) TPS 2054 -> 1704 (-17%), SafeDPS 2242 -> 1861, Balanced-weight score 3490 -> 2730 (warrior Balanced 3247, bear Balanced 3716, unchanged); paladin_protection_max_survival TPS 1573 -> 1314, score at w=3 1267 -> 714. Healing needed unchanged. No tier 1 or tier 2 source found for either reading; the sim's warrior and bear forms use the same multiply rule. Sure of the numbers, not of the server.
- proposed fix: rule which stacking the sim uses, or settle it from a log: a Protection paladin with Righteous Fury on a target dummy, threat per Holy damage (Consecration or Seal of Righteousness, no talents that change threat) is 3.42 if the rows multiply and 2.7 if they add. Until then relabel docs/tank_paladin.md:90 and righteous_fury.go "the multiply reading is the sim's call, not the client's".
- needs: user ruling
- pass 47 (2026-12-06, master d7ac19d25): Balanced moved to Seal of Fury (f370c4102), so two of three paladin presets now lean on the Holy factor (Seal of Fury 20418 + Judgement of Fury 20414: 632 of 1968 TPS in Balanced, tankbench 3,000 iterations). Still open.

### tank_mechanics-20261202-1: Greater Fortitude adds nothing beside Elixir of the Phalanx since the one-elixir-per-stat rule, yet every tank preset drinks both and the docs still price it
- severity: low (no score moves from removing it; the health and objective it was worth are already gone)
- affects: all twelve tank requests (Protection warrior, Protection paladin, Feral tank, Warden); docs/tank_sim.md:460, docs/tank_warrior.md:217-218, docs/tank_druid.md:221-222, docs/tank_paladin.md:339, :431
- found: 2026-12-02, master 1a6cd9c6e
- evidence: 98574786e (the user's ruling of 2026-12-01, wowsims/forever R-0054 / EV-0185) makes Elixir of the Phalanx's 400 Health and a Health elixir's count the stronger only (sim/core/consumes.go:804-820: `health = max(400, 400)`), so Elixir of Greater Fortitude (400) beside the Phalanx gives 0. Every tank request in tools/tankbench/req/ carries `armorElixir: ElixirOfThePhalanx` and `healthElixir: ElixirOfGreaterFortitude`. docs/tank_warrior.md:217 still prices Greater Fortitude at -26 / -58 / -131 objective (so health does reach the objective) and tank_sim.md:460 says every tank carries it (tank_fairness-20261104-1). Phalanx stays right over Superior Defense (it still has 50 more armor). Read from the code, not simmed (the gate gave this pass no sims).
- proposed fix: drop Greater Fortitude from the tank requests (or keep it and label it inert), relabel the docs' elixir lines "Greater Fortitude adds nothing beside the Phalanx (98574786e)", and re-measure the published tank objectives, which this rule and the Dec 1 Stamina change (08ddfa19d, 15 health a point) both moved.
- needs: worker fix

### tank_mechanics-20261124-4: A Dwarf Protection paladin or Warden never casts Stoneform: their APLs leave it to autocast, which a scoring run never fires
- severity: low (the warrior's Stoneform is worth -7 / +10 / +44 on the rotopt encounters, dfd015925; Dwarf is the paladin's last race by 100 to 365)
- affects: Protection paladin (Dwarf), Warden shaman (Dwarf); docs/tank_paladin.md race table
- found: 2026-11-24, master eceb090
- evidence: Stoneform registers as a CooldownTypeSurvival major cooldown (sim/core/racials_forever.go registerForeverStoneform). The paladin and Warden requests (tools/tankbench/req/paladin_protection_*.json, shaman_warden_*.json) have no 20594 line and rely on autocastOtherCooldowns, and `survivalCooldownDue` (sim/core/major_cooldown.go:152, apl_idle.go:360) returns false whenever `readsNoHealth()`, i.e. in every scoring run. So the -2 fix reaches the warrior only (its APLs carry an explicit line). Client 71091 leaves 20594 unchanged (tier 1).
- proposed fix: the warrior's line (castSpell 20594 when currentTime >= 20s) in the paladin and Warden Balanced and Max survival APLs, tuned as dfd015925 did for the warrior; then rerun their race tables.
- needs: worker fix

### tank_mechanics-20261124-3: No test pins the tank racial actives (Eureka!'s warrior scope, the level 60 APLs' racial lines)
- severity: low (all four checked correct this pass)
- affects: Protection warrior (Gnome, Night Elf, Orc, Troll)
- found: 2026-11-24, master c7e3b3e
- evidence: no *_test.go names Eureka! for a warrior, Elune's Light, Berserking's Forever 10% or Touch of the Grave; TestP1TankWarrior runs the "protection" APL as Orc (+Human), not the level60_* APLs that carry the racial lines. Eureka!'s warrior list in racials_forever_eureka.go is generated, and a regenerated list that gained or lost Shield Slam, Revenge or Heroic Strike would go unnoticed.
- proposed fix: a tank_warrior test that sims level60_balanced as Gnome / Night Elf / Orc / Troll and checks each racial is cast (2 / 1.5 / 2 / 1.5 a 180 s fight), and that Eureka! multiplies Shield Slam 23925, Revenge 11601 and Heroic Strike 11567 damage by 1.1 and cost by 0.9, and leaves Sunder 11597 alone.
- needs: worker fix
- update 2026-11-24 (pass 31, master eceb090): the new Stoneform and the tank-side Troll Regeneration tick have no test either; the only one is the leveling sim's TestLevelingTrollRegen (sim/shaman/enhancement/leveling_rest_test.go, 20% in combat). A test should check Stoneform's x0.9 Physical taken for 8 s and that a Troll tank's healing needed drops with the regen on.
- update 2026-11-25 (phase0-step4-publish, 4c26b4b66): the racial lines part is pinned: TestForeverTankRacialLines (sim/warrior/tank_warrior/racials_apl_test.go) sims the three level 60 Protection requests as Orc, Gnome, Troll, Night Elf, Dwarf and Human on a 170 s fight and checks Blood Fury 2, Eureka! 2, Berserking 1, Elune's Light 1, Stoneform 1 (0 in Max threat, which has no line), none for Human. Still open: Eureka!'s x1.1 damage / x0.9 cost scope, Stoneform's damage taken and the tank-side Troll Regeneration.

### tank_mechanics-20261108-1: No test pins a Warden shock's threat under the Stormstrike mark, now computed by hand
- severity: low (the code is right today; untested, not wrong)
- affects: Warden shaman (Earth Shock, Flame Shock, Frost Shock, Lightning Bolt, Chain Lightning under Stormstrike)
- found: 2026-11-08, master 9ba00c2dc
- evidence: 5a870eccc moves the mark out of DamageMultiplier into `applyStormstrike` (sim/shaman/stormstrike.go:144-151), which scales `result.Damage` after CalcDamage and redoes `result.Threat = spell.ThreatFromDamage(...)` itself. Read: correct, since ThreatFromDamage (sim/core/spell_result.go:100) is what CalcDamage uses at :428 and keeps Earth Shock's ThreatMultiplier and the Spirit Weapons / Rockbiter PseudoStats multiplier; Warden golden tps moved under 0.01 (TestWardenShaman.results). But the Warden threat tests (sim/shaman/warden/forever_test.go:263-271, :402) check only Stormstrike's own hit; nothing fails if a later edit drops the threat line, and Earth Shock under the mark would then generate threat for 1/1.2 of its damage (Earth Shock is the Warden's main threat spell). Sure of the read, not measured.
- proposed fix: a Warden test that casts Stormstrike then Earth Shock on a target and checks the shock's TotalHitThreat == damage x Earth Shock ThreatMultiplier x PseudoStats.ThreatMultiplier (and 1.2x a no-mark shock's damage).
- needs: worker fix

### tank_mechanics-20261107-1: Client 70862 now carries the notes' tank threat; sim comments and class docs still say the client disagrees
- severity: low (labels only; the sim already uses the new values, no DPS or score moves)
- affects: Protection warrior, Feral tank (bear); docs/tank_warrior.md, docs/tank_druid.md, sim/warrior/stances.go, sim/druid/bear.go
- found: 2026-11-07, master 12aa2796f
- evidence: `wago.py diff 1.60.1.70790+hf 1.60.1.70862+hf --by-spell`: 7376 Defensive Stance Passive #2 (aura 10 A_MOD_THREAT, misc 127) bp 30 -> 80; 21178 Bear Form (Passive2) #0 (aura 10, misc 127) bp 50 -> 115 (tier 1, client 70862). The sim's x1.8 (sim/warrior/stances.go:117) and x2.15 (sim/druid/bear.go:58) now match the client. Stale text: stances.go:109-114 ("7376 (30%)", "Clients 70753 and 70755 unchanged"), bear.go:50-57 ("50 in the hotfixed client", "21178 bp 50"), docs/tank_druid.md:22, :55, :418 ("21178 still says 50", "notes-only"), docs/tank_warrior.md:31 ("client 70753 and 70755 still 30%"). Defiance 12792 is still bp 15 in 70862, so its 7/13/20% stays notes-only.
- proposed fix: relabel both rows "client 70862 (tier 1)" and drop the "client still says" wording; keep Defiance's notes-only label. bearFormThreatMultiplier (1.5) stays for non-Forever envs.
- more evidence (pass 26, 2026-11-22, master 8b5137c6d): the same kind of stale label for the Warden. sim/shaman/stormstrike.go and talents.go were relabelled to "client 1.60.1.70959 carries it" (Stormstrike 100% / 8 s, Maelstrom Weapon PPM), but docs/tank_shaman.md:430 ("notes-only; client 70888 still has 150% and 6 s") and :464 ("no client row yet ... notes-only") still say the client disagrees. Relabel both "client 70959 (tier 1)". Values unchanged, no score moves.
- needs: worker fix

## Resolved

### tank_mechanics-20261117-1: Unbridled Wrath after push 114097 skips Sunder Armor (no damage), with no evidence for that limit
- severity: low (+0.3 to +0.4% objective at stake, measured)
- affects: Protection warrior (all three Level 60 presets take Unbridled Wrath 5/5)
- found: 2026-11-17, master 5f20dfdf4c
- evidence: ad1d7f469 `procsOnAbility` (sim/warrior/talents.go, applyUnbridledWrath) requires `result.Damage > 0`. Push 114097's mask 20 adds DONE_SPELL_MELEE_DMG_CLASS, which in the proc system fires on a landed melee-class spell whether or not it deals damage (tier 3: Classic Sunder Armor procs on-hit effects such as Thunderfury; the sim's own Forever Windfury Totem list includes Sunder). The only evidence cited, wowsims/forever EV-0138, is a Fury log (Heroic Strike, Cleave, Whirlwind) and says nothing about Sunder. Sunder is the prot warrior's most-cast ability (47-58 a fight). Patch `$AUDIT_WORK/tank_mechanics/uw_sunder.patch` (drop `&& result.Damage > 0`), tankbench 3000 iters -labeled: Max threat objective 3854 ± 8 -> 3866 ± 7, TPS 2049 -> 2053; Balanced 3140 ± 9 -> 3153 ± 8. Fairly sure of the reading, not sure of the server's behaviour.
- proposed fix: rule which value to use. Either (a) let non-damaging landed melee specials (Sunder Armor) proc it (drop `result.Damage > 0`), or (b) keep it and label it an assumption until a prot warrior log shows 12964 energizes after Sunders. The DPS specs' Sunder casts (if any) move the same way.
- needs: user ruling
- update 2026-11-20 (pass 25, master e6eaa9470): client 1.60.1.71037 now carries push 114097 in the bare build (tier 1): 12322 Unbridled Wrath SpellAuraOptions ProcTypeMask_0 4 -> 20 (also Flurry 12966 and Reckless Swings 1329555). The mask still doesn't say whether a non-damaging landed special counts, so the ruling stays open; the sim already uses mask 20.
- update 2026-11-24 (pass 29, master 566067a394): cd71e78c2 takes Shield Slam, Revenge and Shield Bash out of Unbridled Wrath from wowsims/forever's EV-0148 (a level 60 Protection warrior log, push 114122, tier 1.5 log): Shield Slam 0 of 977, Revenge 0 of 601, Thunder Clap 0 of 2,238, Shield Bash 0 of 44; only white swings, totem hits, Heroic Strike and Cleave roll it. EV-0148 does not count Sunder Armor, so it doesn't settle this, but with every other prot special at 0 it leans hard to (b): the sim's current exclusion of Sunder is the likely server behaviour. Suggest the ruling take (b) and relabel Sunder's exclusion 'by EV-0148's pattern, Sunder uncounted'; a Sunder count from the same log would close it.
- resolved: 2026-12-09, 5d35304c4 (the user's Forever logs, build 1.60.1, settle Unbridled Wrath to white swings, the totem's, Heroic Strike and Cleave only; applyUnbridledWrath now checks the white hit mask alone, so Sunder Armor procs nothing; TestForeverUnbridledWrathOnAbilities pins the ability side. The commit cites no Sunder count, the rule is "only" those four.)

### tank_mechanics-20261205-1: Battleplate of Glory's 3- and 5-piece changed in client 71309 (Challenging Shout -5 min, Last Stand -60 s); the sim and docs keep Intervene -10 s and Shield Wall -30 s
- severity: low (dormant: every Protection warrior preset wears two pieces, so only the 2-piece is live; no score moves today)
- affects: Protection warrior (ItemSetWarriorTankSyntheticPhase1, anyone wearing 5 pieces in the UI)
- found: 2026-12-05, master b15ab7057c
- evidence: client 1.60.1.71309+hf (tier 1), `wago.py diff 1.60.1.71139 1.60.1.71309 --by-spell`; `spellrows.py --mask`: 1301722 aura 107 misc 11 bp -60000 mask [0,524288,0,0] covers Last Stand 12975 (71139: -30000, mask [8192,0,0,0] = Shield Wall 871); 1301071 bp -300000 mask [524288,0,0,0] covers Challenging Shout 1161 (71139: -10000, mask word 1 0x10000, Intervene). sim/warrior/item_sets_pve.go:837-850 and docs/tank_warrior.md:96-98 still say Intervene -10 s and Shield Wall -30 s. The Max survival preset times Shield Wall (wallAt), so a 5-piece wearer would get a wrong Shield Wall cooldown. Same build: Druid Guardian T1 3P is Challenging Roar -5 min (1301005 mask word 2 = 5209) and 5P Barkskin -20 s (1301249, covers 22812); not simmed, no bear preset wears it.
- proposed fix: bonus 5 -> Last Stand 12975 CD -60 s, bonus 3 comment -> Challenging Shout -5 min (not simmed); update docs/tank_warrior.md:96-98. Patch (scratch, $AUDIT_WORK/tank_mechanics/battleplate_5p.patch): in bonus 5 replace `SpellID == 871` / `time.Second * 30` with `SpellID == 12975` / `time.Second * 60`.
- needs: worker fix
- resolved: 2026-12-05, 0b5449ddb (bonus 5 Last Stand 12975 -60 s, bonus 3 comment Challenging Shout; docs/tank_warrior.md:96-98; TestForeverBattleplateOfGloryFive)

### tank_mechanics-20261125-1: Lacerate's hit counted the stacks before the cast, so the first Lacerate hit for nothing
- severity: medium (bear presets +170 to +185 score at their weights, +45 to +51 TPS; 1000 iterations, six scoring bosses, default seed)
- affects: Feral tank (bear), all three presets; the bear report rows and round notes scores
- found: 2026-11-25, phase0-tankheal 1624c3d56
- evidence: sim/druid/bear_attacks.go Lacerate hit was 0.1 x existing stacks x weapon (the tooltip's "per existing application"). wowsims/forever EV-0040 (in-game test, rank 1, 15 landed hits; tier: their in-game measurement) reads 1:2:3:4:5 with the stacks after the cast, 7.80 and 8.57 a stack against 7.84 and 8.61 predicted. Our evidence_coverage.md had it as "match (shallow)".
- proposed fix: 0.1 x min(existing + 1, 5) x weapon (theirs).
- needs: worker fix
- fixed: 2026-11-25, 95962a7d3 (TestLacerate expects the stacks after the cast)
- resolved: 2026-11-25, 95962a7d3

### tank_mechanics-20261124-1: Troll Regeneration's in-combat health regen is missing; Troll tanks lose about 11 HPS of healing needed
- severity: high (moves the Troll warrior's place in the race table: Max survival +75, Balanced +25, measured)
- affects: every Troll tank (Protection warrior, Warden shaman); the warrior race tables in docs/tank_warrior.md and the report
- found: 2026-11-24, master c7e3b3e
- evidence: client 1.60.1.71037 Regeneration 20555 is aura 88 (MOD_HEALTH_REGEN_PERCENT) 20 and aura 116 (MOD_REGEN_DURING_COMBAT) 20 (tier 1; forever-wiki/racials.md: "20% of total Health regeneration will continue during combat", 10%/10% in 70338). `applyForeverRaceEffects` (sim/core/racials_forever.go, Troll case) gives Beast Slaying and Berserking only, and a tank fight has no health regen, so a Troll tank regens nothing in combat; docs/tank_warrior.md "The passives all apply" doesn't list it. Measured with a scratch patch ($AUDIT_WORK/tank_mechanics/troll_regen_stoneform.patch: a 2 s tick of `outOfCombatHealthRegen(class, level, Spirit)` x 1.2 x 0.2): warrior_protection_balanced as Troll, 6000 fights, -labeled seed 1: healing needed 384 -> 373, Max threat 3594 -> 3602, Balanced 3018 -> 3043, Max survival 1291 -> 1366. On the 1000-fight race run of the same request that takes Troll past Tauren, Orc and Gnome on Max survival (1265 -> about 1340, second after Night Elf among non-Undead) and level with Orc and Gnome on Balanced. The size rests on the Wrath Spirit-regen tables the leveling sim uses (beta ticks 0.65 to 1.35x them, sim/core/leveling_tables.go), so about +-35%. Related: the leveling sim's `trollHealthRegenMultiplier` 1.1 / `trollCombatHealthRegen` 0.1 are 70338's values; 71037 reads 20% / 20%.
- proposed fix: in the Troll case, a 2 s tick that heals 20% of 1.2x the Spirit regen (`outOfCombatHealthRegen`) while in combat, reading Spirit, not health (safe for the scoring replay); a DASH_RACIALS_OFF part "regen"; bump the leveling constants to 1.2 / 0.2. Then rerun the warrior and Warden race tables.
- needs: orchestrator fix
- resolved: 2026-11-24, 8d5fdd664 and 7a2311b36 (registerTrollRegeneration in sim/core/racials_forever.go: 20% of 1.2x the Spirit regen every 2 s from the first damage taken; leveling constants 1.2 / 0.2). Pass 31, Troll balanced request, 3000 fights labeled seed 1: healing needed 384 -> 373 with the regen off/on, Balanced 3022 -> 3047, Max survival 1294 -> 1370, as the finding measured. No tank-side test (see -3).

### tank_mechanics-20261124-2: Forever Stoneform (10% less physical damage for 8 s) isn't simmed, and the notes say the score couldn't value it
- severity: low (+3 Balanced, +7 Max survival on cooldown, measured; Dwarf stays last)
- affects: Dwarf Protection warrior and Protection paladin; docs/tank_warrior.md racial notes
- found: 2026-11-24, master c7e3b3e
- evidence: client 71037 Stoneform 20594: aura 87 (MOD_DAMAGE_PERCENT_TAKEN) -10 misc 1 (Physical), DurationIndex 31 (8 s), 180 s cooldown, 1.5 s GCD (tier 1). The Forever branch has no Stoneform (racials_forever.go: "a defensive cooldown the sim does not measure"; the Classic one in racials.go is +10% armor and Forever skips it). docs/tank_warrior.md says the defensive actives "aren't simmed, and the score couldn't value them anyway", but the score values Shield Wall the same way. Scratch patch (same file as -1), Stoneform on cooldown before Shield Wall, Dwarf balanced request, 6000 fights labeled: healing needed 385 -> 384, Max threat 3560 -> 3561, Balanced 2983 -> 2986, Max survival 1252 -> 1259 (1.5 casts a fight). A better timing may give a little more. Also stale: the Touch of the Grave comment in racials_forever.go still says "'Up to' reads as a cap ... upper bound" and "share a 1 sec cooldown"; the code and the notes now read "equal to" 5% and 15 s.
- proposed fix: a Forever Stoneform (physical damage taken x0.9, 8 s, 3 min, GCD) as a survival cooldown, an APL line in the tank warrior (and paladin) presets, and the notes' sentence reworded; refresh the Touch of the Grave comment.
- needs: orchestrator fix
- resolved: 2026-11-24, 8d5fdd664 and dfd015925 (registerForeverStoneform: Physical damage taken x0.9, 8 s, 3 min, GCD; warrior Balanced and Max survival cast it from 20 s). The paladin and Dwarf Warden half is left: tank_mechanics-20261124-4.

### tank_mechanics-20261112-2: Yellow attacks proccing Windfury Totem (mechanics-20261112-1, option b) would move every non-paladin tank preset by 3 to 21%
- severity: high (a user ruling's size on the tank scores; no sim is wrong until that ruling)
- affects: Protection warrior, Feral tank (bear), Warden shaman (all presets take the raid Windfury Totem); not the Protection paladin (it casts no Holy Strike)
- found: 2026-11-12, master 55cd92b09
- evidence: the Nov 11 hotfix note (t/2403040 post 8, tier 1) read as "Holy Strike activates Windfury Totem" (mechanics-20261112-1). The tank presets use no Holy Strike, so option (a) leaves them alone; option (b) (`sim/core/buffs.go:2168` back to ProcMaskMeleeMH) reaches Heroic Strike, Revenge, Shield Slam, Sunder, Maul and Stormstrike. Measured with `$AUDIT_WORK/tank_mechanics/wf_yellow.patch`, tankbench 3,000 iterations, seed 1, paired, objective at each preset's own weight (TPS): warrior Max threat 3568 -> 3794 (+6.3%, TPS 1898 -> 2015), Balanced 2893 -> 3081 (+6.5%), Max survival 1271 -> 1392 (+9.5%); bear Max threat 2411 -> 2802 (+16%, TPS 1360 -> 1569), Balanced 1650 -> 2005 (+21%), Max survival -128 -> 69; Warden Max threat 2177 -> 2234 (+2.6%), Balanced 924 -> 983, Max survival -1310 -> -1270. The tank order (warrior, bear, Warden) holds, but the gaps move. The Warden part is against our Nov 5-8 live logs (0 procs from about 2,770 Stormstrikes, buffs.go:2160), so a fix along (b) should still exclude Stormstrike; on-next-swing attacks (Heroic Strike, Maul) are the untested part. Sure of the measurement; the reading of the note is mechanics' (medium-high).
- proposed fix: none for tanks until the user rules on mechanics-20261112-1; if (b), re-score the tank presets and re-check their rotations (Heroic Strike and Maul gain the most). A warrior or bear log with the totem up would settle on-next-swing attacks.
- needs: user ruling
- fixed: 2026-11-12 (user ruling from the log audit, standards 17 rewritten; branch worktree-agent-ae7f460fe1b8d87f1): neither option. The user's log audit of Nov 6-11 (tools/logcheck/findings.md, 4,737 procs on 93 players) answers it: under Forever the totem rolls on white main hand swings and on every melee ability whose client spell requires a main hand weapon (Attributes_3 0x400) or is on next swing (Attributes_0 0x4), so Heroic Strike, Cleave, Sunder Armor, Revenge, Execute and Maul do, and Stormstrike, Holy Strike, Shield Slam, Bloodthirst, Whirlwind, Claw and Swipe don't. The sim reads the flags from the client (`Spell.ClientMainHand`, `RollsForeverWindfuryTotem` in sim/core/buffs.go; test sim/windfury_totem_rule_test.go). Paired 3,000 iterations, seed 1, mean over the 7 encounters (orchestration/round_notes_2026-11-11/windfury_rule.md): warrior SafeDPS Max threat 2101 -> 2310 (+9.9%), Balanced 2020 -> 2187 (+8.3%), Max survival 1682 -> 1788 (+6.3%); bear Max threat 1605 -> 1662 (+3.6%), Balanced 1508 -> 1558 (+3.4%), Max survival 1212 -> 1247 (+2.9%); Warden (Stormstrike) and paladin unchanged. Smaller than option (b) above because Stormstrike, Shield Slam and the Warden stay out. The tank rotations may want re-checking for Heroic Strike and Maul under the new rule (tank_rotations pass).
- resolved: 2026-11-13, verified pass 13 on master 71562a8b03 (windfuryTotemAbilityIds has Heroic Strike, Sunder, Cleave, Maul; not Shield Slam or any judgement; core and tank_warrior Windfury tests pass)

### tank_mechanics-20261112-1: Judgement of Fury, every Protection paladin preset's judgement, is still a melee special after the Nov 11 "Judgement is a Ranged Attack" hotfix
- severity: low (measured -1 to -12 objective, about 0.3%)
- affects: Protection paladin (Level 60 Max threat, Balanced, Max survival)
- found: 2026-11-12, master 55cd92b09
- evidence: same hotfix as mechanics-20261112-3 (t/2403040 post 8, tier 1), which names only Command and Righteousness; the tank presets judge Seal of Fury (20271 and Swift Judgement 1310994 with Seal of Fury 20423), whose damage spell is `sim/paladin/seal_of_fury.go:97-114` (DefenseType melee, ProcMaskMeleeMHSpecial, OutcomeMeleeSpecialNoBlockDodgeParry). With only its proc mask made ProcMaskRangedSpecial (`$AUDIT_WORK/tank_mechanics/jof_ranged_procmask.patch`), tankbench 3,000 iterations, seed 1, paired: Max threat 2602 -> 2594 (TPS 1304 -> 1301), Balanced 2134 -> 2125, Max survival 1019 -> 1018. Not measured: the ranged hit roll (Precision 20189 is A_MOD_HIT_CHANCE, aura 54, which covers ranged too, so hit should not move) and whether a ranged Judgement can be dodged (unstated).
- proposed fix: fold Judgement of Fury into mechanics-20261112-3's fix (ProcMaskRangedSpecial and a ranged outcome for the judgement damage spell), and re-score the paladin presets.
- needs: worker fix
- fixed: 2026-11-12, branch worktree-agent-aa37e74856d3a4fa3, with mechanics-20261112-3 (see there): Judgement of Fury (20414 and lower ranks) is a ranged special on the ranged attack table, still never dodged, parried or blocked (the hotfix names no such change), threat unchanged (TestJudgementOfFuryRanged pins 1.9 x 1.33 a point). docs/tank_paladin.md's Seal of Fury row says so. tankbench, 3,000 iterations, seed 1, paired, objective at each preset's own weight: Max threat 2602 -> 2594 (TPS 1304 -> 1301, SafeDPS 1401 -> 1398), Balanced 2134 -> 2125 (TPS 1275 -> 1273), Max survival 1019 -> 1018 (TPS 1221 -> 1218). The same as the proc mask alone: the ranged roll moves nothing for these builds (no melee weapon skill bonus, no weapon-only crit).
- resolved: 2026-11-13, verified pass 13 on master 71562a8b03 (f1c07e13a: rangedJudgement in sim/paladin/judgement.go covers Fury, Righteousness, Command; TestJudgementOfFuryRanged and TestJudgementsAreRanged pass with -tags=with_db)

### tank_mechanics-20261111-1: docs/tank_shaman.md still gives the Warden Stormstrike 150% / 6 s and Mental Dexterity 50 / 100 / 150%
- severity: low (labels only; the sim and its tests already use the Nov 10 values)
- affects: Warden shaman; docs/tank_shaman.md
- found: 2026-11-11, master 707ae92cc
- evidence: cb651085c / eb6c042a4 take Blizzard's class tuning of 2026-11-10 (hotfix article 24315281, forum thread 2404092; tier 1 notes, notes-only: no server row yet, client 1.60.1.70888 still 150 / 6000 ms): sim/shaman/stormstrike.go:29 StormstrikeWeaponDamagePercent 1.0 and :78 8 s cooldown; sim/shaman/talents.go:39 Mental Dexterity .33/.66/1; sim/shaman/warden/forever_test.go:177-179 and :300-301 now test those. Warden golden tps fell about 3% (e.g. 699.9 -> 677.2, TestWardenShaman.results). The class doc's audit still says the old values: docs/tank_shaman.md:369-370 ("Stormstrike 150% and 6 s, Mental Dexterity 50 / 100 / 150%", "Maelstrom Weapon 4 PPM a point"), :382-383 (tests read 50 / 100 / 150% and 6 s), :404 (sim column "150%, 6 s"), :425 (sim "50 / 100 / 150%", notes 50 / 100 / 150%). Sure of the read.
- proposed fix: update those rows to "100%, 8 s (Nov 10 tuning, notes-only; client 70888 still 150% / 6 s)" and "33 / 66 / 100% (Nov 10 tuning, notes-only)", and the Maelstrom line to 5 + rank PPM; the tests line to 33 / 66 / 100% and 8 s.
- needs: worker fix
- fixed: 2026-11-12, branch worktree-agent-abff4050d09a62836. docs/tank_shaman.md: the realignment line, the tests line, the Abilities Stormstrike row and the Talents rows (Mental Dexterity, Stormstrike, Flurry / Maelstrom Weapon) now give 100% and 8 s, 33 / 66 / 100% and (5 + rank) PPM, labelled the Nov 10 tuning, notes-only, client 70888 still 150% / 6 s; the presets table carries the re-tuned builds. tools/rotopt/shaman_tank.go's shock-over-Stormstrike comment notes the cut.
- resolved: 2026-11-13, verified pass 13 on master 71562a8b03 (docs/tank_shaman.md gives 100% / 8 s, the old values only as history)

### tank_mechanics-20261104-15: Goblin Sapper Charge and Goblin Land Mine are blocked in a form; the client allows them
- severity: high (bear Max threat score +158 / +189, about +6-7%; Balanced +134 / +169; Max survival +63 / +110; SafeDPS +85 / +99)
- affects: Feral tank (all three presets; they have Engineering). Possibly Feral cat DPS presets that use the sapper (not measured)
- found: 2026-11-04, master dc303b026
- evidence: client 1.60.1.70790+hf (tier 1): SpellShapeshiftForm 5 (Bear Form) and 8 (Dire Bear Form) Flags 0xd8, which includes CanUseItems 0x80 and CanUseEquippedItems 0x40. SpellMisc Attributes_0 is 0x0 for Goblin Sapper Charge 13241 and Goblin Land Mine 4100 (also for Ez-Thro Dynamite 23000 and the EZ-Thro rows), with no SpellShapeshift row. Only Dense Dynamite 23063, Thorium Grenade 19769, Iron Grenade 4068, Solid Dynamite 12419 and Holy Hand Grenade 1317268 carry SPELL_ATTR0_NOT_SHAPESHIFTED (0x10000). The sim blocks the sapper with `!character.IsShapeshifted()` (sim/core/consumes.go:1258-1259), cancels the form in its ModifyCast (:1351-1353), and blocks the land mine (:1304-1305). Its own comment at :1220-1222 says the sapper's row lacks the flag. docs/tank_druid.md:226-227 says "Explosives score 0: an item can't be used in a form". That holds only for the flagged explosives. The sim also throws the EZ-Thro Dark Bomb in form, and it scores -28 at Max threat, not 0. Measured with tankbench on a patched copy that drops the in-form block and the cancel: sapper added, 3,000 iterations, seeds 1 and 2. The patch and output are in the session scratch (not kept).
- proposed fix: gate each explosive's in-form use on its spell's Attributes_0 0x10000, as the EZ-Thro rows already do: allow the sapper and the land mine in form, and don't cancel the form. Add a test that a shapeshifted druid throws the sapper and not Dense Dynamite. Then the druid worker re-runs the bear's consumable A/B (sapper, land mine) and fixes docs/tank_druid.md:226-227.
- How sure: sure of the client rows and the sim's block. The score gain is measured on one preset family with two seeds.
- needs: orchestrator fix (sim/core/consumes.go), then worker fix (bear presets and doc)
- fixed: 2026-11-04, 22a7d79 (engine: explicit in-form list from the client's NOT_SHAPESHIFTED rows, TestExplosivesInForm), df0f99724 (bear presets take the sapper, no filler: +184 to +299 at own weight, 10k, seeds 1/2), e77fb293b (Feral cat DPS presets take the sapper, about +3 DPS at 180 s). The Warden takes it too (4745ce48d). The paladin and warrior presets carry no explosive (outside this fix; reported).

### tank_mechanics-20261104-16: Warden armor-trinket knobs partly inert; a latent health read in heal threat
- severity: low (no score is wrong today, but the search spends knob values on nothing)
- affects: Warden (tools/rotopt/shaman_tank.go), engine
- found: 2026-11-04, master dc303b026
- evidence:
  - sim/core/major_cooldown.go:398-403 classifies a cooldown by its stats against stats.Armor. The synthetic armor trinket 999216 (sim/shaman/forever_synthetic_trinkets.go:27) grants stats.BonusArmor, so it is typed CooldownTypeDPS, not Survival. autocastOtherCooldowns then fires it on cooldown when armorTrinket=0, which makes knob value 0 the same as 1 and contradicts the comment at shaman_tank.go:64-65.
  - trinketAt (shaman_tank.go:67-69, 154-166) uses SpellUsesLostByDelay with minTimeLeft fixed at 20 s. For trinketAt 5 to 15 the delay window is negative and "uses lost" is always above 0, so those values act like 0 except in the last 20 s. The preset's 25 works: used at the pull, held from 120 s, used at 155 s on a 180 s fight. It reads no health. No test covers trinketAt or SpellUsesLostByDelay.
  - spell.healingThreat (sim/core/spell_result.go:145) uses effectiveHealing, which reads the tank's current health. No tank preset casts a self heal that books threat in a scoring run today (Frenzied Regeneration uses GainHealth with no threat), so it is latent, as -14 was.
- proposed fix: classify BonusArmor as survival in major_cooldown.go (or tag the synthetic armor trinkets Survival); clamp trinketAt's search range to at least the 20 s minTimeLeft, or derive minTimeLeft from the knob; add a rotopt test for trinketAt; book heal threat from the raw heal in a scoring run.
- needs: orchestrator fix (engine), Warden worker (knob range, test)
- fixed: 2026-11-04, 464deda (BonusArmor counts as armor, so the armor trinkets are survival cooldowns; heldForLast uses min(trinketAt, 20 s) as minTimeLeft; healingThreat books the whole heal when the target reads no health; TestWardenArmorTrinketHold, TestHealingThreatReadsNoHealthInReplay). Re-checked the Warden's 25 s hold, 10k, seeds 1/2: every value from 0 to 30 loses at Balanced and Max survival (4745ce48d). The same fixed-minTimeLeft pattern is in the warrior DPS knobs (warrior_common.go trinketAt/racialAt/potionAt, 15 s), left for the DPS side.


### tank_mechanics-20261104-12: Mana gains make threat times the tank's threat multiplier, with no source
- severity: high (Balanced bear -2.9% with Judgement of Wisdom off; how much of it is wrong is unknown)
- affects: engine; Feral tank most (2.15× form), Protection paladin and Warden too
- found: 2026-11-04, master b38ff167d
- evidence: sim/core/mana.go:121-127 `manaGainThreat` books 0.5 threat a mana × `PseudoStats.ThreatMultiplier`, "the way Rage gains do". The Rage rule (rage.go:476-492) rests on wowsims/forever 913a5bcf69 and c48ea6cea3, the owner's in-game threat measurements (tier 2). Nothing measures mana; Classic gives resource-gain threat unmultiplied (tier 3). Added in 42f982678 (healing sim, 2026-11-02); pass 1 wrongly listed "Rage and mana gain threat" as right. The bear lives off it: the pre-pull shift's mana comes back from Judgement of Wisdom at the pull, and docs/tank_druid.md:163 credits "+62 at Balanced" of the shift to it. Measured (bear auditor, paired, 3,000 iterations, Balanced preset with vs without the JoW debuff): Balanced score 1844 → 1791 (-53), SafeDPS 1439 → 1409; Max threat 2533 → 2476. Unmultiplied mana threat would take roughly half of the -53 off (estimate, not run: needs a code edit), still about 1% of Balanced.
- proposed fix: either find a source for the multiplier on mana (a wowsims/forever measurement or a Forever log: a bear or paladin's threat on a JoW tick), or use the unmultiplied 0.5 a mana under Forever, as Classic, until one turns up. Then rebench the bear, paladin and Warden presets. If the user would rather keep the extrapolation, record it as a to-verify value like Revenge's.
- How sure: sure the multiplier on mana has no source; unsure what the game does.
- needs: orchestrator fix (or user ruling, to keep it as to-verify)
- fixed: 2026-11-04, 49f0218 (+ re-bench c5200fc). Forever mana-gain threat is 0.5 a mana with no threat multiplier, as Classic and wowsims/forever (its mana.go books gain*ThreatPerManaGained unmultiplied); to-verify note in mana.go and standards 40 (keep unmultiplied unless a log shows otherwise). TestBearManaGainThreat fails with the old multiplier (107.5 vs 50 for 100 mana in Bear Form). The Rage rule's multiplier keeps its source: wowsims/forever 913a5bcf6's message, "Owner's in-game threat measurements: ... Rage gained is 5 threat per rage, times the unit's threat multiplier" (no log attached; c48ea6cea3 only moves the booking to the gain). Re-bench, 1k, own weight six-boss mean: bear 2837.3/1867.5/-750.2 -> 2808.5/1839.0/-775.0, paladin 2785.0/2397.7/1363.3 -> 2761.0/2373.7/1339.5, Warden 2292.3/547.8/-4356.7 -> 2272.2/529.5/-4367.5 (Max threat/Balanced/Max survival).
- bear follow-up: 2026-11-04, ad93b95. With mana threat unmultiplied, Judgement of Wisdom is still worth 34 / 38 / 53 to the bear presets (Max threat / Balanced / Max survival, 3,000), and the pre-pull shift 25.6 / 25.5 / 22.0, all of it through JoW's mana (without JoW the shift changes nothing). Both stay; docs/tank_druid.md call 6.
- resolved: 2026-11-04, verified pass 3 on master dc303b026 (fix holds; named tests pass)

### tank_mechanics-20261104-13: Stale source labels and comments after round 2
- severity: low (docs and comments; no number moves)
- affects: Warden, bear, warrior, paladin docs
- found: 2026-11-04, master b38ff167d
- evidence:
  - Warden: hotfix push 113380 (wago.tools/hotfixes, region 91) puts Stormstrike's 150% (SpellEffect 1368308), its 6 s cooldown (SpellCooldowns 55241) and Earth Shock r7's base 531, 517-545 at 60 (SpellEffect 688559) in client data, yet sim/shaman/stormstrike.go:17-18 says they are "not in client 1.60.1.70753" and docs/tank_shaman.md rows 238 and 240 call them notes-only. The sim's values match the hotfix (tier 1).
  - Bear: sim/druid/bear_attacks.go:9-11 says each attack threatens for "the form's 1.5"; under Forever it is 2.15 and Primal Bite also ×2.
  - Warrior: docs/tank_warrior.md:213 calls the shield enchant "Superior Stamina (+9, enchant 1886)"; it is Enchant Shield - Greater Stamina (20017, enchant 1886, the id the bracer's Superior Stamina shares). tools/database/forever_enchants.go:94-96 says Superior Deflection is in "no preset yet"; 5d9a3aa18 put it on all three warrior presets.
  - Paladin: orchestration/round_70753/paladin.md:138 still says "(Templar's Bulwark magic: N only)", against :115, :210 and docs/tank_paladin.md:43 (N, C; 1311015 DispelType 1).
- proposed fix: cite push 113380 as tier 1 in the shaman rows and comment; reword the bear comment; "Greater Stamina (+9, enchant 1886)" and drop "no preset yet"; "N, C" at paladin.md:138.
- needs: worker fix
- fixed: 2026-11-04, 49f0218 (stormstrike.go and tank_shaman.md rows cite hotfix push 113380 as tier 1; bear_attacks.go comment; tank_warrior.md shield enchant; forever_enchants.go; round_70753/paladin.md:138).
- fixed (Warden part): 2026-11-04, 71a107e on tank-shaman-3 (the same stormstrike.go and doc citations), merged with 49f0218 in 6c73945.
- resolved: 2026-11-04, verified pass 3 on master dc303b026 (fix holds; named tests pass)

### tank_mechanics-20261104-14: Scoring-run guards with latent holes, and SoD encounters still double parry haste
- severity: low (latent; no preset or scored encounter hits them today)
- affects: engine, the tank score
- found: 2026-11-04, master b38ff167d
- evidence:
  - The replay doesn't follow max health down: damage events (sim/core/tank_score.go:47-52) carry no max health and `lives()` (:151) caps only on heals, while the live run now cuts health at unit.go:341 (0aed93989). Only a timed Last Stand would hit it today, and no preset casts one.
  - APL values `CurrentHealth`, `CurrentHealthPercent`, `HealthMissing` (apl_values_resources.go:40, 76, 145) read live health in a scoring run; `readsNoHealth` guards only major_cooldown.go:153 and racials.go:172. No preset or rotopt tank template uses them.
  - tools/encounters/sod/*.json (all 7) keep `parryHaste: true` on log-fitted swing gaps, so comparing Anniversary with SoD counts SoD's parry haste twice (about +5% DTPS). Kept for comparison only (docs/tank_sim.md:68), not scored.
- proposed fix: record maxHealth on replay damage events and cap there; have MakeTank reject (or warn on) health-reading APL values in a scoring run; set parryHaste false in the SoD copies as 87f28803b did for the top-level files.
- needs: orchestrator fix
- fixed: 2026-11-04, 0950b22. Replay damage events carry max health and cap on it (TestTankScoreReplayCapsAtMaxHealthDrop); CurrentHealth, CurrentHealthPercent and HealthMissing read full health in a scoring run (TestScoringRunAPLReadsNoHealth, all four tanks); tools/encounters/sod/*.json parryHaste false (fitted by the same from_logs.py from swing gaps that include parry haste).
- resolved: 2026-11-04, verified pass 3 on master dc303b026 (fix holds; named tests pass)

### tank_mechanics-20261104-11: Tank mechanics with no test that fails when they break
- severity: low (none known wrong except -6, -7, -8)
- affects: all four tanks, engine
- found: 2026-11-04, master f62bfc74b
- evidence:
  - Warrior: Unbridled Wrath (its rate, its Rage, which hits proc it); Blood Craze; Enrage's +2% a point; Heroic Strike's +138; a real block spending Shield Block's charges.
  - Paladin: Deflection; Improved Judgement and Judgement's 10 s and 6%; Divine Strength; Improved Seals on 20418 and 20414; Consecration's cost and cooldown; Holy Strike's 20 mana.
  - Bear: white-hit Rage (-7); Primal Bite's notes threat (-2); Thick Hide after a mid-fight Defense change; Rage-gain threat in Bear Form.
  - Warden: Lightning Shield not firing on an avoided swing; Stoneskin on a crit or crushing blow; Rockbiter on a dodged Stormstrike.
  - Engine: tank in front (-1); parry haste in a tank run; rolled crush vs the sheet; the block value formula; health invariance of a scoring run (-8); the cast-time no-avoidance rule (spell_outcome.go:673); tools/tankscore has no tests (OwnDebuffs, MakeTank, Score, PairedDiff); OutcomeEnemyMeleeSpecial under Forever's crit (only ClassicCrit is tested).
- proposed fix: add the tests, with the ones for -1, -2 and -7 first.
- needs: worker fix
- fixed (warrior list): 2026-11-04, 9173d087a: sim/warrior/tank_warrior/talents_test.go (Unbridled Wrath, Enrage, Blood Craze, Heroic Strike +138, Shield Block charges on real blocks). Other classes and engine: their workers'.
- fixed (paladin row only): 2026-11-04, 639590a. Deflection, Divine Strength (TestProtectionStatTalents), TestJudgementCooldownAndCost, TestImprovedSealsOnSealOfFury, TestConsecrationAndHolyStrikeCosts; each seen failing on a broken value.
- fixed (bear rows): 2026-11-04, bde6912 (TestBearWhiteHitRage, TestPrimalBite's 2×, TestThickHideDefenseChange, TestBearRageGainThreat); each seen failing on a broken value.
- fixed (Warden part): 2026-11-04, 952a7a4 (`TestForeverWardenAvoidedHits`: no orb on an avoided swing, no Rockbiter threat on an avoided Stormstrike, Stoneskin before the crit and crush multipliers).
- pass 2 (2026-11-04, master b38ff167d): the class rows hold (all named tests pass). Still open: engine part. TestMakeTankInFront and TestScoringRunReadsNoHealth now exist, but no test fails if parry haste stops firing for a MakeTank tank (proposed: DTPS with parryHaste on > off), TestScoringRunReadsNoHealth leaves out the warrior (the only tank with self health costs and a Shield Wall timer), and rolled crush vs the sheet, the block value formula, OwnDebuffs/Score/PairedDiff and Forever-crit OutcomeEnemyMeleeSpecial stay untested. Also TestReckoning has no periodic-crit case (holds today only through the core routing ticks to OnPeriodicDamageTaken, spell_result.go:607-613).
- needs (now): orchestrator fix (engine tests); paladin worker (Reckoning periodic case)
- fixed (engine part): 2026-11-04, 0950b22. TestMakeTankParryHaste, TestScoringRunReadsNoHealth with the warrior (its APL needed autocast and no pull potion for a cooldown to ever read health), TestForeverRolledOutcomesMatchSheet, TestBlockValueFormula, TestForeverBossMeleeAbilityForeverCrit, TestOwnDebuffs/TestMakeTankSetup/TestScore/TestPairedDiff, and TestReckoning's periodic case (20177 says non-periodic, so a periodic crit gives no charge); each seen failing on a broken value.
- resolved: 2026-11-04, verified pass 3 on master dc303b026 (fix holds; named tests pass)

### tank_mechanics-20261104-1: Every scored tank stands behind the boss: no boss parries or blocks, no parry haste
- severity: high
- affects: engine; all four tanks (tankbench, the tank score, rotopt tank fights)
- found: 2026-11-04, master f62bfc74b
- evidence: none of the 13 `tools/tankbench/req/*.json` set `inFrontOfTarget`, and `tankscore.MakeTank` (tools/tankscore/tankscore.go:90) doesn't either. The boss only parries or blocks the attacker `if InFrontOfTarget` (sim/core/spell_outcome.go:284, 314, 339), so it never parries a tank and parry haste (attack.go:1176) never fires. Encounter runs with `parryHaste` set true and false are identical to the last digit. Yet the tank sheet and docs/tank_sim.md:178 count the boss's dodge and parry "from the front". Measured with tankbench on the default boss, 3,000 iterations, behind → in front:

  | Preset | TPS | SafeDPS | DTPS | Balanced score |
  |---|---|---|---|---|
  | Warrior | 2147 → 1851 | 2205 → 1817 | 308 → 338 | 3590 → 2709 |
  | Paladin | 1228 → 1115 | 1319 → 1183 | 237 → 255 | 2066 → 1733 |
  | Bear | 1551 → 1314 | 1540 → 1220 | 349 → 381 | 2121 → 1366 |
  | Warden | 1391 → 1238 | 1478 → 1280 | 592 → 632 | 1274 → 768 |

  The paladin passes the bear on Balanced. The bear loses most, because all its threat is parryable melee.
  To reproduce: set `players[0].inFrontOfTarget=true` in a copy of a request, then run `tankbench -iters 3000 <req>`. No test checks that a scored tank is in front.
- proposed fix: in MakeTank, set `tank.InFrontOfTarget = true` (`ref/tank_mechanics/patches/engine_01_tank_in_front.patch`). Add a test asserting the boss parries the tank in a scoring run. Then rerun the tank presets, the tank knobs and the docs' numbers. Lands together with -3.
- How sure: high.
- needs: orchestrator fix
- fixed: 2026-11-04, 87f2880
- resolved: 2026-11-04, 87f28803b (pass 2: MakeTank and tankbench set InFrontOfTarget, all 13 requests too; TestMakeTankInFront; parry haste measured firing, bear Balanced DTPS 386 on vs 350 off)

### tank_mechanics-20261104-2: Primal Bite misses Forever's "threat roughly doubled"
- severity: high
- affects: druid (Feral tank, bear)
- found: 2026-11-04, master f62bfc74b
- evidence: Blizzard's development notes, post 4 (client 70170), say "Primal Bite: Threat generated by this ability has been roughly doubled." The saved copy is orchestration/audit/ref/client_update/sources/devnotes_post7_2026-10-26.txt:248, and the ledger logs it as DRU-70170-06 at orchestration/update_ledger.md:1530 ("text only"). The 70755 tooltip says "a high amount of threat", and no client row carries the value (tier 1, notes). The sim sets `ThreatMultiplier: 1` (sim/druid/bear_attacks.go:244). docs/tank_druid.md and docs/tank_sim.md:511 say "no row states" any extra threat; they missed the note. Primal Bite makes 246.5 of 1,550 TPS. Patched to 2× (tankbench, 1,000 iterations):

  | Preset | Balanced score | Max threat | SafeDPS |
  |---|---|---|---|
  | Balanced | 2134 → 2628 (+23%) | 2773 → 3268 | 1546 → 1794 |
  | Max survival | 2012 → 2459 | | |

- proposed fix: 2× under Forever only, as a notes-only value (standards 37). The patch is `ref/tank_mechanics/patches/bear_fix_primal_bite_threat.patch`. Then change bear_rules_test.go:517 from 2.15×damage to 2×2.15. Rerun the Lacerate and filler knobs.
- How sure: sure that the note applies and the sim omits it; moderately sure of exactly 2.0, since the note says "roughly".
- needs: worker fix
- fixed: 2026-11-04, bde6912 (2× under Forever, notes-only; TestPrimalBite asserts 2 × 2.15)
- resolved: 2026-11-04, bde691295 (pass 2: ThreatMultiplier 2.0 under Forever at bear_attacks.go:244, damage ×1, form 2.15 unchanged; the test uses literals)

### tank_mechanics-20261104-3: Anniversary encounter files count parry haste twice
- severity: high (once -1 lands; today parry haste never fires)
- affects: engine; all tanks on tools/encounters/*.json
- found: 2026-11-04, master f62bfc74b
- evidence: `from_logs.py:97-100` takes swingSpeed from the logs' mean swing gap, with parry haste already in it (docs/tank_sim.md:91). All 7 files in tools/encounters/ also set `parryHaste: true`. Chromaggus with the tank in front, parry haste on vs off:

  | Preset | DTPS | Healing needed |
  |---|---|---|
  | Warrior | 536 vs 512 (+4.7%) | 689 vs 649 (+6%) |
  | Paladin | 417 vs 401 | 506 vs 480 |
  | Bear | 629 vs 605 | — |
  | Warden | 970 vs 935 | — |

- proposed fix: set `parryHaste: false` in the 7 files (`ref/tank_mechanics/patches/engine_02_encounters_no_double_parry_haste.patch`). A better fix keeps the sim's parry haste and takes the logged tanks' parry haste out of the swing gap, but that needs the logs' parry counts.
- How sure: high.
- needs: orchestrator fix
- fixed: 2026-11-04, 87f2880
- resolved: 2026-11-04, 87f28803b (pass 2: all 7 tools/encounters/*.json parryHaste false, from_logs.py writes false; the SoD copies are in -14)

### tank_mechanics-20261104-4: Revenge's attack power ratio, 0.28 (log fit) vs 0.25 (70707 tooltip)
- severity: medium (high if 0.25 is confirmed)
- affects: warrior (Protection)
- found: 2026-11-04, master f62bfc74b
- evidence: the sim uses 0.28 (sim/warrior/revenge.go:183). Call 3 in docs/tank_warrior.md compares this with the tooltip's 22.5%. That is the Defensive Stance figure: 25% before the stance's 10% damage cut. wowsims/forever d7a38ae now uses 0.25 on every rank (tools/database/overrides/spell_overrides.go, about line 508). Their source is the tooltip, still to be measured. They dropped the 0.28 fit because its logs predate 70707. Under our tiers a tooltip alone doesn't change a value. At 0.25: Balanced 3590 → 3482 (−3.0%), Max survival −5.6%, TPS −2.7% (tankbench). Revenge is 32% of Balanced's TPS.
- proposed fix: a level 60 Revenge log taken after 70707 settles it. Until then, fix Call 3's framing (`ref/tank_mechanics/patches/warrior_revenge_ap_call_doc.patch`).
- How sure: unsure which value is right.
- needs: user ruling
- ruling: 2026-11-04, user: use 0.25 for now, with a to-verify note (a level 60 Revenge log after 70707 settles it). Worker fix: warrior.
- fixed: 2026-11-04, 53709995e: 0.25 on every rank, to verify in code and docs/tank_warrior.md.
- resolved: 2026-11-04, 53709995e (pass 2: RevengeAPCoefficientForever 0.25, revenge.go:15-33, to-verify note in code and docs/tank_warrior.md row 34 and Call 3; only rank 5 under Forever)

### tank_mechanics-20261104-5: Rockbiter's flat threat on Stormstrike: 72 × weapon speed or 72
- severity: medium
- affects: shaman (Warden)
- found: 2026-11-04, master f62bfc74b
- evidence: sim/shaman/rockbiter_weapon.go:62-71 gives every Stormstrike 72 × 2.9 = 209 threat, ×1.302 with Spirit Weapons. The designer note on 20871 says the points are "desired threat per second" (tier 1). That fits ×speed on white swings, but the passive also procs on specials (ProcTypeMask 20). wowsims/forever (weapon_imbues.go:277-286) multiplies specials by speed too; wowsims/sod gives them a flat 72. Both are tier 2 readings. A flat 72 would take about 35 TPS, 2.5% of Balanced's 1,387, off the Warden (tankbench, 200 iterations).
- proposed fix: none until a combat log shows one Stormstrike's threat. The patch for the flat case is `ref/tank_mechanics/patches/shaman_02_rockbiter_special_flat_CONDITIONAL.patch`.
- How sure: 50/50 on the mechanic; sure of the size.
- needs: user ruling
- ruling: 2026-11-04, the user left it to the orchestrator: keep 72 × weapon speed on specials too (wowsims/forever's reading, and the sim closest to Forever), with a to-verify note in docs/tank_shaman.md and the code (one Stormstrike's threat in a combat log settles it). Worker fix: shaman, the note only.
- fixed: 2026-11-04, 952a7a4 (to-verify note in sim/shaman/rockbiter_weapon.go) and dd4b82a (docs/tank_shaman.md, call (c)); no value change.
- resolved: 2026-11-04, 952a7a4d4 and dd4b82ad1 (pass 2: note at rockbiter_weapon.go:62-67 and docs/tank_shaman.md:149, value unchanged)

### tank_mechanics-20261104-6: Unbridled Wrath procs on Heroic Strike
- severity: medium
- affects: warrior (Protection; Fury DPS builds that use Heroic Strike too)
- found: 2026-11-04, master f62bfc74b
- evidence: 12322's proc mask is 4, melee auto attacks only (tier 1). The sim's Heroic Strike and Cleave carry the main-hand auto-attack proc flag (sim/warrior/heroic_strike_cleave.go:25, 79). The Unbridled Wrath check (sim/warrior/talents.go:239) looks only at that flag, so every landed Heroic Strike rolls for 1 Rage. wowsims/forever marks Heroic Strike special only. Patched, tankbench: Balanced 3590 → 3570 (−0.6%), Max survival 1953 → 1915 (−1.9%, about 2σ), Max threat 4377 → 4359.
- proposed fix: skip Unbridled Wrath on melee specials under Forever (`ref/tank_mechanics/patches/warrior_unbridled_wrath_heroic_strike.patch`). Rerun the DPS Report's Fury rows after.
- How sure: fairly sure.
- needs: worker fix
- fixed: 2026-11-04, 9173d087a: auto attacks only; test TestForeverTankUnbridledWrath. DPS presets (20k it.): Fury 1136.0 → 1134.9 (-0.10%), Fury 2H 1151.0 → 1150.8, Arms 1088.0 → 1088.3 (noise); TestP1DPSWarrior .results 1557.45 → 1553.30.
- resolved: 2026-11-04, 9173d087a (pass 2: talents.go:243 skips ProcMaskMeleeSpecial under Forever; TestForeverTankUnbridledWrath would fail on the old proc)

### tank_mechanics-20261104-7: The bear's white hits use Classic's damage Rage, and crits don't double it
- severity: medium (moves nothing today: the bear's Rage isn't binding)
- affects: druid (Feral tank)
- found: 2026-11-04, master f62bfc74b
- evidence: sim/druid/tank/tank.go:42-46 enables the Rage bar but never calls `EnableForeverNormalizedRage` or `AddCritDealtRageMultiplier(2)`. Only warrior.go:184-185 does. So rage.go:286 falls back to damage×7.5/c. Probe (go test -overlay): two swings give 13.18 Rage at +0 AP and 48.03 at +3000 AP. Standards 21 (settled) says 11.25 a swing, flat, and the Oct 8 notes double it on a crit. Scores today, base → fixed: Balanced 2134 → 2128, Max survival 2012 → 2006, Max threat 2101 → 2102 (noise). The "Rage from the swing ... right" row in docs/tank_druid.md is wrong.
- proposed fix: `ref/tank_mechanics/patches/bear_fix_bear_white_rage.patch` (in Initialize, under Forever). Add a test asserting 11.25 a swing, 22.5 on a crit, independent of AP.
- How sure: sure.
- needs: worker fix
- fixed: 2026-11-04, bde6912 (TestBearWhiteHitRage: 11.25 a landed swing, 22.5 a crit, at +0 and +3,000 AP)
- resolved: 2026-11-04, bde691295 (pass 2: only the Feral tank enables it, tank.go:74-80; auto swings only, 11.25 landed incl. glancing/blocked, 22.5 crit, 0 on miss/dodge/parry; Blood Frenzy +5 on top per 16958)

### tank_mechanics-20261104-8: Survival cooldowns and Berserking read health in a scoring run
- severity: low (latent: no preset hits it)
- affects: engine; tank score (paladin, bear and Warden APLs use autocastOtherCooldowns)
- found: 2026-11-04, master f62bfc74b
- evidence: two places hold survival cooldowns while `CurrentHealthPercent() > HpPercentForDefensives` (default 0): major_cooldown.go:140-141 and apl_idle.go:348. In a scoring run those cooldowns fire only once the tank's own health hits 0, which depends on the bench's HPS. Troll Berserking reads health too (racials.go:172). That breaks the rule that nothing in a scoring run reads the tank's health. Measured: Warden and warrior Balanced at 300, 600 and 5,000 HPS, and a bear with the 990815 trinket at 200, 400 and 3,000, all give identical SafeDPS, DTPS and healing needed. A gear search with an armor, dodge or health on-use item, a health potion, or Shield Wall on autocast could hit it.
- proposed fix: when `ts.replay`, skip survival cooldowns or force `HpPercentForDefensives = -1`, and give Berserking a fixed percentage. Or have tankscore reject requests that carry them. Add a test that SafeDPS and DTPS are equal at two HPS.
- needs: orchestrator fix
- fixed: 2026-11-04, 87f2880
- resolved: 2026-11-04, 87f28803b (pass 2: survivalCooldownDue false in a replay, Berserking fixed 10%; Onyxia at 300 and 5000 HPS gives identical warrior SafeDPS/DTPS/TMI; latent APL holes in -14)

### tank_mechanics-20261104-9: Reckoning ignores spell crits
- severity: low
- affects: paladin (Protection)
- found: 2026-11-04, master f62bfc74b
- evidence: 20177's proc mask is 0x202A8, which includes magic damage taken (tier 1). The sim reacts only to melee or ranged crits (sim/paladin/talents.go:233). Far under 1% at the settled 0.6% boss crit.
- proposed fix: drop the ProcMaskMeleeOrRanged gate for the crit branch only.
- needs: worker fix
- fixed: 2026-11-04, e9751cc. 20177's tooltip: "being the victim of a non-periodic critical strike"; TestReckoning fails on the old gate.
- resolved: 2026-11-04, e9751cc (pass 2: crits of any non-periodic kind charge, ticks route to OnPeriodicDamageTaken; TestReckoning fails with the old gate restored)

### tank_mechanics-20261104-10: Tank class docs: wrong tier labels and stale rows
- severity: low
- affects: shaman, druid, paladin, warrior docs (no sim change)
- found: 2026-11-04, master f62bfc74b
- evidence: in docs/tank_shaman.md, Earth Shock's ×2 threat rests on "wowsims/classic, vmangos". vmangos is never a source; wowsims/sod earth_shock.go:54 is a tier 2 source for the same 2. Rockbiter's white-hit threat is labeled tier 2, but 20871's designer note makes it tier 1. In docs/tank_druid.md, the white-hit Rage row is wrong (-7), and Swipe's 3% AP is tier 1 (post 4 notes, line 241), not tier 2. In orchestration/round_70753/paladin.md:114, Templar's Bulwark's dispel is "notes only", but 1311015 has DispelType 1 (Magic) in 70755+hf. In docs/tank_warrior.md, Call 3's framing is off (-4).
- proposed fix: `ref/tank_mechanics/patches/shaman_01_docs_tiers.patch` and `warrior_revenge_ap_call_doc.patch`; the druid and paladin lines by hand.
- needs: worker fix
- fixed (druid rows): 2026-11-04, bde6912 (white-hit Rage row, Swipe's 3% as tier 1, Primal Bite's notes threat in the table and calls)
- fixed (warrior row, Call 3): 2026-11-04, 53709995e. Shaman, druid and paladin rows are their workers'.
- fixed (paladin line only): 2026-11-04, 3f9c055. round_70753/paladin.md now says Templar's Bulwark's Magic is client data; docs/tank_paladin.md already had it as N, C.
- fixed (shaman part): 2026-11-04, 952a7a4 (shaman_01_docs_tiers.patch) and dd4b82a (the tier key no longer names vmangos).
- resolved: 2026-11-04, bde691295, 53709995e, 3f9c055, 952a7a4d4, dd4b82ad1 (pass 2: the rows hold; leftover stale labels found in pass 2 are -13)

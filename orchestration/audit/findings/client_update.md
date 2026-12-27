# Findings: Forever client updates

Format and rules: `orchestration/audit/PASS.md`. Newest first.

## Open

### client_update-20261227-2: Pets and the Summon Hawk hawk share the master's attack power (and demons its spell damage) against a creature type since Dec 23; the sim's pets get none
- severity: low (estimate, not measured: only against a typed target; with the Tier 1 4-piece 36 AP against Beasts, a few tenths of a percent of pet damage for Beast targets; Beastslayer scopes, Argent Avenger or Blessed Wizard Oil against Undead would add more, and no request wears those)
- affects: hunter pets and the hawk, warlock demons, against a typed target (race tables' Beast and Elemental columns, any user sim with a mob type); `sim/hunter/pet.go`, `sim/hunter/summon_hawk.go`, `sim/warlock/pet.go`
- found: 2026-12-27, master b0fbf9381
- evidence: foreverchanges.pro, hotfix of December 23 (server cache for client 71619, US 01:15 UTC, EU 04:48 UTC; no Blizzard note): "Hunter and warlock pets, and the hawk of the hunter talent Summon Hawk, now share their master's attack power against a type of creature ... Warlock pets also share their master's spell damage against a type of creature"; Hunter Pet Scaling, Warlock Pet Scaling and the hawk's scaling gain eight effects, one per creature type, with no amount (the server fills in the master's bonus). Server data (data_sources.md, "Which source wins"), so not ambiguous. In the sim, creature-type bonuses go into the owner's attack tables (`BonusAttackPowerTaken`, e.g. `sim/hunter/item_sets_pve.go:331-333`), and no pet code reads them. Ledger SHR-HF-55.
- proposed fix: under Forever, when a pet or the hawk is created, copy the owner's per-target `BonusAttackPowerTaken` (and, for demons, `BonusSpellDamageTaken` or the sim's per-mob-type spell damage) into the pet's attack tables, at the share the pet takes of the rest of its master's attack power if the server applies one (unknown; a typed-target pet log would tell).
- needs: worker fix

### client_update-20261209-2: Hunter pets' hit now comes from the hunter's ranged hit chance (Dec 8); the sim excludes ranged-only hit and gives 17/8 of it as spell hit
- severity: medium (estimate, not measured: the direction is unclear. Blizzard says pets "were gaining too much hit chance"; if the 17/8 spell hit is what went, Lightning Breath and other pet spells miss more; if ranged-only hit such as Biznick's Accurascope 3% now reaches the pet, melee hit rises)
- affects: every hunter request with a pet
- found: 2026-12-09, master cf33db4164
- evidence: Blizzard hotfixes December 8 (t/2403040 post 21, tier 1): "Fixed an issue where Hunter pets were not gaining the correct amount of hit from their master. Hunter pets were gaining too much hit chance, and now they gain hit chance from the Hunter's Ranged Hit Chance." `sim/hunter/pet.go:398-417` (makeStatInheritance): pet MeleeHit = hunter MeleeHit (ranged-only hit of Accurascope, Marksman Bands, Stoneshatter, Sash of the Grand Hunt left out), SpellHit = 17/8 of it (forever-bugs #394, wowsims/forever 9ce48b6aba, from pre-fix logs). Ledger HUN-HF-18.
- proposed fix: read a post-12-08 pet log (log-audit: pet melee and Lightning Breath miss rates against the hunter's ranged hit) before changing; the plain reading is pet melee hit = hunter ranged hit including ranged-only items, and spell hit no more than that.
- needs: worker fix (verify the reading first)

### client_update-20261209-3: Summon Hawk was "reduced by too much" on Dec 7; Blizzard's Dec 8 hotfix raises it again by an unstated amount
- severity: medium (estimate: the Dec 7 cut was 25%; a partial revert moves hunter requests that use Summon Hawk up by a fraction of what HUN-HF-17 took)
- affects: hunter requests that cast Summon Hawk
- found: 2026-12-09, master cf33db4164
- evidence: Blizzard hotfixes December 8 (t/2403040 post 21, tier 1): "Fixed an issue where Summon Hawk's damage was previously reduced by too much." Client 71346 still carries the Dec 7 rows (1293241/1293525/1293526/1293527 effect 0 base 24/35/64/81, effect 3 share 4), which the sim has (`sim/hunter/summon_hawk.go:25` 0.04, `forever_tuning_1204_test.go:96-105`). No number given. Ledger HUN-HF-19.
- proposed fix: find the new values in wago.tools hotfix rows (product wowf, pushes after 114804, SpellEffect rows 1313789/1314233/1314236/1314239/1314335-8) or the next client build; until then leave the Dec 7 values.
- update 2026-12-27 (pass 21, master b0fbf9381): clients 71542 and 71619 still carry the Dec 7 rows (1293527 effect 0 base 81, effect 3 share 4), and foreverchanges lists no Summon Hawk number through Dec 23; the hawk's swing is now fit to post-Dec 6 logs (`summon_hawk.go:40-64`). The dive bomb's revert amount is still unknown.
- needs: worker fix (number first)

### client_update-20261120-1: Execute's cast spell becomes Always Hit and suppresses procs in 71037; the sim's "avoided Execute keeps its extra rage" may no longer hold
- severity: low until verified (an estimate: if the extra rage is now spent on every Execute, Fury and Arms in execute phase lose a little rage on the 5-8% of Executes that are dodged or missed; well under 0.5%)
- affects: every warrior request (execute phase)
- found: 2026-11-20, master e6eaa94706
- evidence: client 71037 (`db2diff.py 70959 71037`, Warrior): Execute 5308/20658/20660/20661/20662, the dummy (effect 0 Effect 3) that triggers 26651 (effect 1 Effect 64), SpellMisc Attributes_3 1024 -> 459776 (adds 0x10000 Suppress Caster Procs, 0x20000 Suppress Target Procs, 0x40000 Always Hit; rank 20662 had the two suppress bits already) and Attributes_2 +0x100. Not in any Blizzard note. `sim/warrior/execute.go:41-60` models one hit-rolling special and, under Forever, keeps the extra rage when it is avoided (2ebdc14d6, from 36 avoided Executes in 70862 logs). An always-hitting dummy whose script spends the rage would end that; the client can't show which. Ledger WAR-U-16. Confidence: low that anything changed in game; the bits look like a fix for procs firing twice (dummy and damage spell).
- proposed fix: none until a warrior log after 2026-11-20 shows avoided Executes (log-audit: rage before and after a dodged or missed Execute 20647/26651); if they now spend it all, drop the Forever branch in execute.go.
- update 2026-11-24 (pass 16, master eceb090196): client 71091 carries push 114313 on the Execute casts (Attributes_3 0x70400 -> 0x60400: Suppress Caster Procs off again, Always Hit and Suppress Target Procs kept; Attributes_4 +0x800000 Suppress Weapon Procs). Blizzard's November 23 hotfixes add "Fixed an issue where a few spells and abilities were causing more weapon procs than intended". The 71037 logs after the push still showed about 1.81 Windfury rolls per Execute (`execute.go:15-28`, assumption `warr_exec_wf2`), so a log after 2026-11-23 should settle both the second roll and the avoided-Execute rage. Ledger WAR-HF-05.
- needs: worker fix (verify first)

### client_update-20261117-1: Windfury Totem's proc is a weapon-damage strike in 70959, not an extra white swing with a 2-charge attack power buff
- severity: medium (estimate, not measured; probably 0.5-2% on melee requests with Windfury Totem, sign unclear: a special strike can't glance, which raises it, and the lost second AP charge on the next white swing lowers it)
- affects: every melee request with Windfury Totem (warriors, rogues, Retribution, enhancement, feral); `sim/core/buffs.go`
- found: 2026-11-17, master 5f20dfdf4c
- evidence: client 70959 (`db2diff.py 70938 70959`, Shaman section): proc spells 8516/10608/10610 effect 0 aura 99 (+95/179/246 AP, ImplicitTarget 1) -> Effect 58 (weapon damage), ImplicitTarget 6 (the enemy); effect 1 (Effect 19, 1 extra attack) removed; SpellAuraOptions 246431/124422/124477 (2 charges) removed; DurationIndex 36 -> 0. The totem auras 8515/10609/10612 gain effect 1 (dummy, 95/179/246) and the tooltip "${$10612m2} extra melee attack power". Blizzard 11-16 (t/2403040 post 11): "Fixed an issue where Windfury Totem attacks were ignoring armor and had no internal cooldown" and "extra attacks to not generate Rage". The sim (`buffs.go:2195-2209`, CreateExtraAttackAuraCommon) still grants an extra white swing and a 1 s, 2-charge AP buff whose second charge can reach the next white swing. Ledger SHR-HF-01. Confidence: the client structure is clear; how the server rolls the strike (special table, procs, Flurry, rage formula) is not shown.
- proposed fix: under Forever, make the proc a main hand weapon-damage special with the rank's AP added to that strike only (no lingering buff), keeping rage and on-hit procs as Blizzard's notes say; check a post-11-17 log first (log-audit: are the totem hits SPELL_DAMAGE 10610 rather than swings, and do they glance?), then size with `dps_beforeafter.sh` on the Windfury Totem requests.
- update 2026-11-20 (pass 15, master e6eaa94706): not fixed. Client 71037 puts the proc spells 8516/10608/10610 in a new category 2619 "Windfury Totem Attack" with a 100 ms category cooldown (the 100 ms the sim has, SHR-HF-04). Blizzard's 11-17 hotfix (post 12) adds that Windfury Totem attacks no longer cost the shaman a Flurry stack, filed as mechanics-20261118-1.
- needs: worker fix

### client_update-20261117-4: The 11-13 item stat corrections are in client 70959 but not in the db
- severity: low (gear search only; no request or preset wears these items)
- affects: Darkspear Signet 272068-71, Bad Hat 260212, Channeler's Ring 272406, Blessed Band of Light 272407, Souvenir Sea Shell 274749, Militant's Band 271913/5, Pristine Scorpid Leggings 252606, the Premier PvP mail pieces
- found: 2026-11-17, master 5f20dfdf4c
- evidence: `items_diff.py 70938 70959`: Darkspear Signet StatPercentEditor_1 4316 -> 2000/1764/2142 (Mp5); `assets/database/db.json` still has 272068 at 9 Mp5 (expect about 4). Bad Hat bonusStat_4 88 removed, Channeler's Ring bonusStat_2 6 -> 45, Blessed Band bonusStat_4 31 removed. Blizzard 11-13 items section names the same corrections. Ledger SHR-U-24.
- proposed fix: re-pull the client items for 70959 (`update-sources`) and regenerate the db (together with client_update-20261110-2).
- update 2026-11-20 (pass 15, master e6eaa94706): still not in the db. Client 71037 adds more (`items_diff.py 70959 71037`, Blizzard 11-17 items): Whiteout Staff 19101 and Crackling Staff 19102 now the same stats (Crackling bonusStat_2 45 -> 7), Onyxia Blood Talisman 18406, Old Guard Retaliator 208222 (quality 2 -> 3), Spiritcaller Kilt/Gloves/Mantle/Boots 276538-41 gain stats, and 74 new ilvl 55-66 dungeon set pieces (Feralheart 226815-22, Darkmantle, Heroism, Beastmaster's, Deathmist, Soulforge, The Five Thunders). No request wears any of them. Ledger SHR-U-25.
- update 2026-12-27 (pass 21, master b0fbf9381): partly fixed. db.json now gives Darkspear Signet 272068 4 Mp5; Weakness Analyzer 272438 still 18 spell power and Serenity Field 272439 7 / 14 (client_update-20261110-2).
- needs: orchestrator fix

### client_update-20261110-2: Three ilvl 65 trinkets lose stats and Flamebreak Talisman's use weakens in 70888; the db still has the old values
- severity: low (no request or preset wears them; only the gear search sees them)
- affects: gear search (spell casters and expertise users); Adaptive Combat Assistant 272437, Weakness Analyzer 272438, Serenity Field 272439, Flamebreak Talisman 280071
- found: 2026-11-10, master da272241e5
- evidence: `items_diff.py 70862 70888`: StatPercentEditor 272437 expertise 7143 -> 3928, 272438 spell power 7857 -> 6428, 272439 15000/5000 -> 7500/2500; `assets/database/db.json` still has 2 expertise, 18 spell power, 7 SP / 14 healing (expect about 1, 15, 3-4 / 7). ItemEffect 232251-3 use cooldowns 90 s -> 300 / 360 / 360 s; Flamebreak's use 1315878 effect 1 (aura 29) 50 -> 33 and cooldown 180 -> 300 s (SpellEffect 1348471, SpellCooldowns 101402, ItemEffect 236650). None of the use effects is simulated (grep of `sim/` finds none of the IDs). Ledger SHR-U-21, SHR-U-22.
- proposed fix: re-pull the client items for 70888 (`update-sources`) and regenerate the db; model the use effects only if a preset ever wears one.
- update 2026-11-13 (pass 13, master 97da1cca5): partly fixed. `assets/database/db.json` now gives Adaptive Combat Assistant 1.1 expertise (the 70888 value), but Weakness Analyzer still 18 spell power (expect about 15) and Serenity Field still 7 SP / 14 healing (expect about 3-4 / 7). Client 70938 does not change these items again.
- needs: orchestrator fix

### client_update-20261105-1: Feral bleeds and Ferocious Bite use a flat x1.25 where client 70790 now has exact rank values
- severity: low (estimate, not measured: Bite at 5 combo points loses about 14 of its base damage, about 1% of a Bite and 0.1-0.2% of feral cat DPS; Rake ticks 0.5 lower; Rip within 0.3)
- affects: druid feral cat (every cat request)
- found: 2026-11-05, master a079415316
- evidence: 70790 SpellEffect rows (`db2diff.py 70755 70790`): Ferocious Bite 31018 effect 0 base 82 -> 102, per combo point 147 -> 181 (x1.231, the sim 147 x 1.25 = 183.75); 22829 70 -> 87, 128 -> 160; 22828 50 -> 62, 92 -> 115; 22827 32 -> 40, 59 -> 74; Rake 9904 61 -> 76 and 34 -> 42 a tick (the sim 76.25 and 42.5); Rip 9896 15 -> 19, 25.5 -> 31.9 (the sim 18.75, 31.875). Bite's energy effect (330 at rank 6) already matches `foreverDmgPerEnergy` 3.3. No BonusCoefficientFromAP changes in any row, so the x1.25 on the attack power parts stays notes-only. Sim: `sim/druid/tuning_70753.go` (`nov2BleedScale`), `ferocious_bite.go:125`, `rake.go:46`, `rip.go:52`. Ledger DRU-U-16.
- proposed fix: under Forever, give each rank table its 70790 values (base points, per combo point, Rake initial and tick, Rip base and per point) and keep `nov2BleedScale` only on the AP terms; size with `dps_beforeafter.sh` on the feral cat requests.
- needs: worker fix

### client_update-20261030-2: Missile Barrage's "missiles fire every 0.5 sec" effect becomes a dummy in 70707
- severity: low until verified (the sim's model matches the unchanged tooltip; if the server now fires the base 1 s ticks in a halved channel, arcane loses about half its Missile Barrage missiles)
- affects: mage Arcane (and any build that casts Arcane Missiles on Missile Barrage)
- found: 2026-10-30, master 36a772f
- evidence: 400589 SpellEffect 1045767 (effect 1): aura 107 op 19 (tick period) bp −500 mask 2048 → aura 4 (dummy), misc 0, mask 0. Effect 0 (−50% duration) and effect 2 (−100% cost) unchanged; the tooltip still says "missiles fire every ${$400588w2/10}.1 sec". A dummy usually means a server script does the job, so probably no change in game. Sim: `sim/mage/arcane_missiles.go:98` ("the same missiles every 0.5 sec"). Ledger MAGE-U-27.
- proposed fix: none unless a combat log shows 2-3 missiles in a Missile Barrage channel instead of 5; check the next arcane log (log-audit).
- needs: verify (combat log)
- 2026-10-30: the 70707 port (client_update-20261030-1) kept the sim's five missiles in half the time.

## Resolved

### client_update-20261227-1: Wildstalker Armor's 4-piece 36 attack power against Beasts now counts for shots (Dec 17); the sim gives it to melee only
- severity: low (estimate, not measured: 36 ranged attack power is about 1.5-2% of a level 60 hunter's, so under 1% of hunter DPS, and only against Beasts; the report's requests have no creature type, and the race tables' Beast target moves every race alike)
- affects: hunter requests with 4 or more Wildstalker pieces (beast-mastery, survival and lone-wolf wear 5) against a Beast target; `sim/hunter/item_sets_pve.go`
- found: 2026-12-27, master b0fbf9381
- evidence: client 71619 (`db2diff.py 71542 71619`, Hunter): 1301078 "Item - Tier 1 - Hunter 4P Bonus - AP vs. Beasts" gains effect 1 (SpellEffect 1380440, aura 131 ranged AP vs. creature, bp 36, misc 1 = Beast) beside effect 0 (aura 102, melee). foreverchanges.pro, hotfix of December 17 (server data, then the client): "For hunters, Wildstalker Armor's bonus against Beasts now counts for their shots"; it adds that Blizzard's notes later named the fix. `sim/hunter/item_sets_pve.go:321-335` adds 36 to `BonusAttackPowerTaken` of the MainHand and OffHand attack tables only, so the ranged attack table gets nothing. The other five Tier 1 sets (druid, paladin, rogue, shaman, warrior) gain the same aura 131, which none of them uses. Ledger HUN-HF-22.
- proposed fix: under Forever also add 36 to the hunter's `CastType_CastTypeRanged` attack table against Beasts (and the pet's, see client_update-20261227-2), with a test.
- needs: worker fix
- resolved: 2026-12-27, 870d6bafb (the hunter 4P adds the ranged attack table; TestWildstalkerBeastAttackPowerIsRangedToo. The pet side is client_update-20261227-2, still open)

### client_update-20261209-1: Blizzard's Dec 8 hotfix cuts pet auto attack damage by 20%; the sim's pet swings are fit to logs from before the fix
- severity: high (measured: hunter__beast-mastery -5.31%, survival -2.57%, marksmanship -1.95%; warlock__demonology -1.11%, warlock__destruction -1.00%; lone-wolf 0)
- affects: every hunter request with a pet, warlock requests with a demon (Succubus, Voidwalker); `sim/hunter/pet.go`, `sim/warlock/pet.go`
- found: 2026-12-09, master cf33db4164
- evidence: Blizzard hotfixes December 8 (t/2403040 post 21, Kaivax 2026-12-09 01:09 UTC, tier 1), Hunter and Warlock: "Pet auto attack damage reduced by 20%. This is a fix to a bug that caused pets to unintentionally receive an increase to the damage they dealt." Server side (client 71346 has no pet change). `sim/hunter/pet.go:178-190`: the swing is wowsims/forever's fit to logged Cat swings (71d4f46012, user ruling 2026-11-01), so it carries the bug; `sim/warlock/pet.go:48-57` Sayaad / Voidwalker swings likewise from pre-fix logs. Sized with a scratch CLI that multiplies every pet's main-hand auto damage (weapon and attack power part) by 0.8 (`sim/core/attack.go` MH ApplyEffects), `dps_beforeafter.sh`, 180 s, 20k iterations, seeds 1 and 1000003; table in `reports/client_update.md`. Ledger SHR-HF-25.
- proposed fix: under Forever, x0.8 on hunter-pet and demon auto attack damage (the whole swing, attack power included, as Blizzard words it), with a test; whether the hawk (HUN-HF-19) shares it is unknown. A post-12-08 pet log would confirm the factor.
- needs: worker fix (a Blizzard note; retires the pre-fix fit for the level 60 numbers, standards 41)
- resolved: 2026-12-27 (pass 21), 2ceb89b47 (2026-12-09) with push 114915's -17%: `ForeverPetAutoAttackMultiplier = 0.83` (`sim/hunter/pet.go:171-173`) and `ForeverDemonAutoAttackHotfix = 0.83` (`sim/warlock/pet.go:233`).

### client_update-20261209-4: Touch of the Grave drains 4% of max health since Dec 8; the sim still drains 5%
- severity: low (estimate, not measured: 20% of the drain, a few DPS on Undead requests; it undoes the gain from the Dec 1 Stamina hotfix that fairness-20261203-3 measured, so Undead race picks may move back)
- affects: Undead requests; fairness-20261203-3
- found: 2026-12-09, master cf33db4164
- evidence: Blizzard hotfixes December 8 (t/2403040 post 21, Races, tier 1): "Touch of the Grave now does 4% of the Undead's maximum health as damage (was 5%) ... making the damage dealt the same as before". `sim/core/racials_forever.go:630` `character.MaxHealth() * 0.05`. Ledger SHR-HF-26.
- proposed fix: under Forever, 0.04 (keep the heal; only healing grows); re-run the fairness race swap afterwards.
- needs: worker fix
- resolved: 2026-12-27 (pass 21), 2ceb89b47 (2026-12-09): `character.MaxHealth() * 0.04` (`sim/core/racials_forever.go:660`). Client 71542 writes the 4% into the tooltip (1260189, 1260201; ledger SHR-71542-01).

### client_update-20261126-2: Demons' melee crit was 0% until Blizzard's November 25 hotfix; the sim's 0.7% comes from those pre-fix logs, and the Succubus crit fix has no number
- severity: medium (estimate, not measured: a Succubus melee crit moving from 0.7% to about 5% or to the warlock's crit is several percent more pet melee damage on 7 warlock requests that summon a Succubus; the "5% higher crit" fix pulls the other way on whichever crit it means; net under 1% of warlock DPS, sign unclear)
- affects: warlock (the 7 tools/dps_report/req/warlock__*.json requests with `"summon": "Succubus"`; any demon build)
- found: 2026-11-26, master bfbee78fcc
- evidence: Blizzard hotfixes November 25 (t/2403040 post 16, tier 1), Warlock: "Fixed an issue where pets had 0% critical strike chance on melee basic attacks." and "Fixed an issue where Succubus and Incubus had 5% higher critical strike chance than intended." `sim/warlock/pet.go:258-283`: `demonMeleeCritPercent = 0.7` from wowsims/forever EV-0081 (three level 30 Succubus logs, 12 crits in 1,718 swings), adopted by the user's ruling of 2026-11-25; those logs predate the fix, so they measured the bug. Lash of Pain's 6.3% beside the warlock's 4.58% spell crit may be what the second line trims. Ledger WL-HF-07, WL-HF-08. Server side (nothing in client 71139).
- proposed fix: the hotfix retires the 0.7% (standards 41: a Blizzard note settles it without a ruling) but gives no new value. Get a post-11-25 Succubus log (log-audit) for melee and Lash of Pain crit; until then, the closest reading is the demon's own base melee crit (about 5%) for melee and the warlock's spell crit with no extra for Lash of Pain. Size with `dps_beforeafter.sh` on the Succubus requests.
- needs: worker fix (verify the number first)
- resolved: 2026-12-27 (pass 21), 5d35304c4: demons take the warlock's spell crit as melee and spell crit, from the user's post-hotfix logs (Succubus 10.28% of 2,888 swings), `sim/warlock/pet.go:340-369`.

### client_update-20261117-2: Heroic Strike and Cleave still spend Flurry stacks; Blizzard's 11-16 hotfix says they no longer do
- severity: medium (estimate, not measured: Fury presets that queue Heroic Strike every swing lose a Flurry stack per strike in the sim; about 1% on dual-wield Fury is plausible)
- affects: warrior Fury and Arms with Flurry (every warrior request that queues Heroic Strike or Cleave)
- found: 2026-11-17, master 5f20dfdf4c
- evidence: Blizzard 11-16 (t/2403040/11, posted 2026-11-17 02:17 UTC): "Fury: Fixed an issue where Flurry stacks were consumed by Cleave or Heroic Strike." `sim/warrior/talents.go:412-418` (makeFlurryConsumptionTrigger) removes a stack on any ProcMaskMeleeWhiteHit, which includes Heroic Strike and Cleave; ad1d7f469 kept that on wowsims/forever's EV-0138 log, build 70938, recorded 2026-11-16, before the hotfix was posted. Push 114097's ProcTypeMask 20 on Flurry 12966 does not settle it either way. Ledger WAR-HF-02.
- proposed fix: under Forever, only true white swings spend a Flurry stack; confirm with a warrior log after 2026-11-17 if one exists, then size with `dps_beforeafter.sh` on the warrior requests.
- update 2026-11-20 (pass 15): client 71037 carries push 114097 (Flurry 12966 ProcTypeMask_0 4 -> 20); no new evidence on which abilities spend a stack. Not fixed on master.
- needs: worker fix
- resolved: 2026-12-27 (pass 21), settled by the user's ruling of 2026-11-22 (a rule measured from a Forever log after the hotfix wins): a queued Heroic Strike or Cleave spends one charge a cast, `sim/warrior/talents.go:491-510`.

### client_update-20261030-4: Fengus' Ferocity has only dummy effects in 70707
- severity: low (no report request uses Dire Maul world buffs)
- affects: any build that turns on Fengus' Ferocity
- found: 2026-10-30, master 36a772f
- evidence: 22817 effects 0-3 (aura 99 +200 AP, 124 +200 RAP, 13 +230 spell damage, 135 healing) all become aura 4 in 70707. Either the buff is dead or a script applies it. Sim: `sim/core/buffs.go:2244` gives 200 AP and 200 RAP. Ledger SHR-U-16.
- proposed fix: none until confirmed in game; if it is dead, drop it under Forever.
- update 2026-11-24 (pass 16): Blizzard's November 23 hotfix fixes it "granting twice as much Spell Power as intended", and foreverchanges.pro (71091, "Found in the game") reads 115 spell damage and healing (was 230) with 200 AP unchanged, so the buff is live. In flight on `forever-update/2026-11-24-71091` (3f1c2708d: 115 spell damage and healing under Forever). Ledger SHR-HF-07.
- update 2026-11-26 (pass 18, master bfbee78fcc): client 71139 now carries the halving (22817 and 1304759 effects 2-3 230 -> 115 spell power). Still not on master: the fix (3f1c2708d) sits on `forever-update/2026-11-24-71091`, unmerged; `sim/core/buffs.go` ApplyFengusFerocity gives 200 AP and no spell power.
- needs: verify (in game)
- resolved: 2026-12-27 (pass 21): the buff is live (foreverchanges 71091) and master gives 200 AP, 200 RAP and 115 spell power under Forever (`sim/core/buffs.go` ApplyFengusFerocity, around line 2540).

### client_update-20261126-1: Summoned Hawks get about 5% more crit since Blizzard's November 25 hotfix; the sim keeps the pre-fix log value
- severity: medium (estimate, not measured: a hawk crit chance 5 points higher is roughly +3-4% hawk damage; with hawks a sizable share of a hawk build's damage that is about +0.3-1% on those requests)
- affects: hunter builds that summon hawks (`sim/hunter/summon_hawk.go`; the Beast Mastery requests in tools/dps_report/req/hunter__beast-mastery*.json if they take the hawk talent)
- found: 2026-11-26, master bfbee78fcc
- evidence: Blizzard hotfixes November 25 (t/2403040 post 16, Kaivax 2026-11-25 23:25 UTC, tier 1): "Fixed an issue where Summoned Hawks had ~5% less critical strike chance than intended." Server side (nothing in client 71139). `summon_hawk.go:56-71`: hawk MeleeCrit = 0.5 x the hunter's melee crit plus 2% a point of Ferocity, fitted to 4,340 pre-fix swings (b89878e6f9). Ledger HUN-HF-12.
- proposed fix: under Forever add 5% crit to the hawk (`stats.MeleeCrit += 5 * core.CritRatingPerCritChance`), citing the hotfix and the standards-41 rule that Blizzard's note settles it over the earlier log fit; confirm with a post-11-25 log if one comes in, then size with `dps_beforeafter.sh` on the hawk requests.
- needs: worker fix
- resolved: 2026-12-05 (pass 19), 0ad046879 (2026-12-01): the hawk crits as the tamed pet, all of the hunter's crit plus Ferocity (EV-0074, post-hotfix logs), `sim/hunter/summon_hawk.go:59-63`. The December 4 hotfix's Summon Hawk -25% is a separate change, in mechanics-20261205-1.

### client_update-20261124-1: Blizzard's Nov 23 hotfix halves the Darkmoon Faire buffs' power, but client 71091 still gives Sayge's fortunes 10%
- severity: low (no report request or preset takes a Sayge's fortune; a build that does would lose up to 5% damage if the fortunes are now 5%)
- affects: any build with Sayge's Dark Fortune (`IndividualBuffs.SaygesFortune`)
- found: 2026-11-24, master eceb090196
- evidence: Blizzard's November 23 hotfixes (read on foreverchanges.pro/patch-notes, November 23 "Spells"): "Fixed an issue where Darkmoon Faire buffs were granting twice as much power as intended", no numbers. Client 71091 (`spell.py 71091 23768` etc.): Sayge's Dark Fortune of Damage 23768 aura 79 still 10, Strength 23735 / Stamina 23737 / Armor 23767 still 10; no hotfix row for them in the client diff. Either the bug doubled a correct 10% on the server (the sim is right) or the intended value is 5% and is server side only. Sim: `sim/core/buffs.go:2451-2475`, 10%. Ledger SHR-HF-08. Confidence: low which reading is right.
- proposed fix: none until a Sayge's tooltip, a character sheet or a wago.tools/hotfixes row after 2026-11-23 shows the value; if 5%, set the Forever fortunes to 1.05 / 5%.
- needs: worker fix (verify first)
- resolved: 2026-11-26, bfbee78fcc (no sim change needed). Client 71139 shows the doubling: each fortune applied two 10% auras, the cast spell on the target (23768 aura 79 bp 10) and the self copy (1304769 aura 79 bp 10); 71139 turns the cast spells 23735-23738/23766-23769 into dummies (SpellEffect 696766 aura 79 -> 4) and keeps the copies at 10% (stat copies aura 80 -> 137, bp 10). The sim applies 10% once, which is the fixed value. Ledger SHR-HF-11. (mechanics-20261124-1 asks the same question; this answers it.)

### client_update-20261117-3: Darkmoon Card: Blue Dragon procs on 3% of spellcasts since 11-16; the sim uses 2%
- severity: low (no request or preset wears it)
- affects: casters wearing Darkmoon Card: Blue Dragon (gear search)
- found: 2026-11-17, master 5f20dfdf4c
- evidence: Blizzard 11-16 hotfix (foreverchanges, t/2403040/11 "Items"): "triggers on 3% of successful spellcasts instead of 2%"; `sim/common/item_effects.go:3198` ProcChance .02. Not in client 70959 (server side). Ledger SHR-HF-05.
- proposed fix: ProcChance 0.03 under Forever.
- needs: worker fix
- resolved: 2026-11-20, 3ec610c40 (ProcChance .03 under Forever, `sim/common/item_effects.go:3566`); client 71037 also has it (SpellAuraOptions 132982 ProcChance 2 -> 3).

### client_update-20261110-1: Arcane Concentration still rolls its full 10% on every Arcane Missiles missile; the 11-09 hotfix splits it across the channel
- severity: medium (measured -0.73% on mage__arcane, below 1%; other mage presets 0)
- affects: mage Arcane (mage__arcane; any build casting Arcane Missiles with the talent)
- found: 2026-11-10, master da272241e5
- evidence: Blizzard hotfixes of November 9 (forum thread 2403040, post 5, Kaivax, tier: Blizzard notes): "Arcane Concentration's activation chance now correctly splits across the cast and every bolt (was granting 10% on cast and per bolt)." Server side; no client row changed in 70888. Sim: `sim/mage/talents.go:290-302` rolls `procChance` (2% a point) on every missile tick (`SpellCode_MageArcaneMissilesTick`) behind a 1 s ICD. Scratch build giving each missile 1/5 of the chance (about 10% a full channel), `dps_beforeafter.sh`, 180 s, 20k iterations: mage__arcane 969.28 -> 962.07 (-0.74%, seed 1), 969.26 -> 962.25 (-0.72%, seed 1000003); mage__frostfire 0. Ledger MAGE-HF-02. How the server splits it (per missile 1/5, or 1/6 counting the cast) is not stated; either gives about the same result.
- proposed fix: under Forever, scale the chance on Arcane Missiles ticks to procChance / 5 (the total for a channel stays the talent's 10%); keep Classic as is. Check the next arcane log for Clearcasting per channel.
- needs: worker fix
- resolved: 2026-11-11, ad6884211 (`sim/mage/talents.go:284-320`: under Forever the cast and each missile roll procChance / (missiles + 1)). Seen by pass 13, 2026-11-13.

### client_update-20261103-3: Server hotfix push 113483 (2026-11-03 18:29Z, rogue tree and rogue spells) isn't in the ledger and is only partly read
- severity: high (TASKS.md measures its Mutilate line alone at +1.8% DPS on the Mutilate preset, 883.07 -> 898.69; its poison lines are likely larger)
- affects: rogue (every request; poisons, Mutilate, Shank, talent tree 1111)
- found: 2026-11-03, master f23ea25d2
- evidence: wago.tools/hotfixes (product wowf), search "enus 113483 ": 1418 rows, all region 91 (launch realms), build 70707, logged 2026-11-03 18:29Z. That is after pass 8's 17:52Z check. Rows read so far: TraitNodeXTraitNodeEntry 136304 deleted (node 110868 in tree 1111 -> entry 137866 -> definition 142620, Improved Distract 14084), new 139981 (node 113633 -> entry 141295) and 139983 (node 113635 -> entry 141297): two new rogue nodes, which are new in this push and absent from the 70755 tables; 20 TraitNodeGroupXTraitNode rows and 1 TraitNodeXTraitCond row deleted. TASKS.md:241 (the daily update) lists the push's SpellEffect lines: Instant Poison VI 175 -> 250, Deadly Poison V 180 -> 240, Deadly Poison IV 160 -> 240, Wound Poison 160 -> 240, Mind-numbing III 150 -> 225, Mutilate's flat bonus 33/48/67 -> 44/63/88, and Shank 1329283/1329549 with Flash of Steel 1329284 (-2500 ms, +15). The daily update said region 93; this pass sees the rows in region 91. Not read yet: the remaining SpellEffect/Trait rows. `hotfixes.py fetch 1.60.1.70707 SpellEffect TraitNodeEntry ... --refresh` was still running when the pass was stopped. Client 70755 is identical to 70753, so none of this is in the client tables.
- proposed fix: finish `python3 tools/sources/hotfixes.py fetch 1.60.1.70707 SpellEffect TraitNodeEntry TraitNodeXTraitNodeEntry TraitDefinition TraitDefinitionEffectPoints SpellMisc SpellCooldowns SpellPower SpellAuraOptions SpellName --refresh`, then `hotfixes.py apply` and `import_db2.py 1.60.1.70707+hf rogue`. Give each changed spell a ledger row, then land the values under Forever: the poisons (find what the effect rows drive), Mutilate (in the forever-update PR), Shank's real spell IDs and Flash of Steel, and the two new tree nodes. Re-sim the rogue requests.
- needs: worker fix
- resolved: 2026-11-04, 316a600 and e9185b1: every row of push 113483 read (2836 rows over regions 91 and 93 and builds 70707 and 70755, identical copies; `orchestration/round_70753/hotfix_113483.md`), ledger ROG-HF-01 to 06. The rogue tree is imported from 1.60.1.70707+hf (notes/rogue.json retired; Improved Distract gone, Relentless Strikes and Dual Wield Specialization new nodes, nine columns and five arrows moved, talent strings remapped, Subtlety's Quick Getaway point to Dirty Tricks). Shank on its real IDs 1329283 / 1329549, always hits, procs no poison, weapon enchant or Hack and Slash; Mutilate 44 / 63 / 88 at 90%, level 30 rank gone; Venom's +20% chance on Deadly and Wound only. The poison rows are only charges (0 DPS); no poison damage or AP coefficient is in the push, so the notes' doubled AP shares stay notes-only. At 180 s: Combat Swords 963.5 -> 958.6, Seal Fate Swords 957.0 -> 940.4, Combat Daggers 946.7 -> 949.8, Seal Fate Daggers 920.7 -> 903.4, Subtlety 881.7 -> 881.3, Mutilate 866.1 -> 858.3 (the TASKS.md +1.8% Mutilate estimate is offset by Shank no longer proccing poisons).

### client_update-20261103-2: Several round 70753 notes-only values are not gated under Forever (rogue, shaman, hunter, paladin), though standards 37 and rogue.md say they are
- severity: low (0 DPS under Forever; changes only what a Classic-ruleset sim of these classes computes)
- affects: rogue (most notes-only values), shaman (Enhancement and Elemental talents, the spell tables), hunter (Arcane Shot and Serpent Sting AP shares), paladin (Vengeance stacks)
- found: 2026-11-03, master f5c99ad018
- evidence: standards 37 says each notes-only value "is gated under Forever". Gated as required: druid (`tuning_70753.go` via `Env.IsForever()` in shred/claw/ravage/rip/rake/bite/starfire, Rend and Tear), warrior (Slam, Improved Tactical Mastery, 2H Spec, Bloodthrill, Flurry), warlock (Forever-only talents and spells), mage, paladin 2H Spec (`talents.go:300`), rogue poisons (`poisons.go:167,247`) and Poised. Not gated: rogue `sim/rogue/talents.go` Lethality 0.10 (:411), Relentless Strikes 4% a point a combo point (:71, Classic is 20% at 1 point), Seal Fate 33/66/100 (:164, Classic 20% a point), Aggression (:417), Coup de Grace (:423), Efficient Strikes (:429), Dual Wield Spec 25% (:41), Opportunity (:48); `mutilate.go:99` 0.9; `eviscerate.go:46` Flawless Execution 15; Shank registered for every ruleset (`rogue.go:150`, `shank.go` has no ruleset check); `ghostly_strike.go` 7 s; hunter `arcane_shot.go:19` 0.15 and `serpent_sting.go:22` 0.05 (round hunter.md says these files hold Forever values with no Classic branch); paladin `talents.go:333` Vengeance MaxStacks 5 (Classic's Vengeance is a different model already); shaman Lightning Overload (`lightning_overload.go:34`), Maelstrom 4 PPM (`talents.go:545`), Mental Dexterity (`talents.go:37`), Flurry (`talents.go` 1.06-1.30), Lightning Bolt / Chain Lightning / shock tables (shaman.md: "the fork keeps no Classic copy"). `orchestration/round_70753/rogue.md:137` states "All gated under Forever", which the code doesn't bear out. Several of these files already held ungated Forever beta values before the round (Lethality 0.04, Dual Wield 5%), so Classic was already off for them; Relentless Strikes and Seal Fate were Classic's values and change for Classic now. Every value matches the notes' text (checked line by line, all classes).
- proposed fix: either (a) rule that a talent or spell whose file is Forever-only (the talent trees are Forever's) counts as gated, and fix the wording in standards 37 and rogue.md; or (b) wrap the listed values in `Env.IsForever()` with the old value as the Classic branch (rogue Relentless Strikes and Seal Fate first, as those were Classic's before the round). No Forever number moves either way.
- needs: user ruling
- resolved: 2026-11-03, 13c34f2: option (b), every listed value wrapped in `Env.IsForever()`; outside Forever Classic's value (rogue Lethality, Relentless Strikes, Seal Fate, Dual Wield Specialization, Aggression, Improved Eviscerate; hunter shots; paladin Vengeance as Classic's 3% for 8 sec; shaman Lightning Bolt, Chain Lightning, Flurry), or the client's pre-notes value where Classic has no such mechanic (Mutilate, Flawless Execution, Lightning Overload, Maelstrom Weapon, Mental Dexterity, Totemic Call); Shank, the Ghostly Strike opener and Hemorrhage on Garrote are Forever only. report_hashes.txt and every golden unchanged.

### client_update-20261103-1: Poised (rogue and druid, new in 70753) is missing: 10 Energy off the first ability at the pull
- severity: low (estimated +0.1 to +0.3% DPS: 10 Energy once a fight, about a quarter of a builder in a 180 s fight; not measured, the sim has no Poised to toggle)
- affects: every rogue request (Combat Swords/Daggers, Mutilate, Seal Fate, and the humanoid variants), druid Feral cat requests
- found: 2026-11-03, master a0b306984d
- evidence: client 1.60.1.70753 adds Poised for rogues (passive 1328825, level 18, class set 8) and druids (passive 1328829, level 32, class set 7): "While at maximum Energy, and out of combat, reduce the Energy cost of your next ability by 10." The buff (1328826 rogue, 1328827 druid): aura 107 misc 14 (flat power cost) bp −10, ProcCharges 1, DurationIndex 21 (until used). foreverchanges.pro "Build 1.60.1.70753" lists it as new. No `Poised` anywhere in `sim/`. Ledger rows ROG-U-01, DRU-U-15. Not in Blizzard's notes, and nothing is checkable in game until launch.
- proposed fix: under Forever, give rogues (level 18+) and druids (level 32+) a one-charge Poised aura at the start of combat that takes 10 off the Energy cost of the next ability its class mask covers (EffectSpellClassMask: rogue 1328826 255727518 / 2099456 / 67108864, druid 1328827 8622080 / 536870912), gated on starting at max Energy; measure with `dps_beforeafter.sh` on the rogue and feral requests.
- needs: worker fix
- resolved: 2026-11-03, 35408c0af (druid, `sim/druid/poised.go`, level 32+) and 31ff01f80 (rogue, `sim/rogue/poised.go`, level 18+, with Composure's 5 a rank), both under `Env.IsForever()`; client and notes agree on 10 Energy.

### client_update-20261027-3: Amplify Curse no longer amplifies Bane of Agony in 70630
- severity: low (no preset or APL casts Amplify Curse)
- affects: warlock (Amplify Curse users only)
- found: 2026-10-27, master d3df924
- evidence: 70630 SpellEffect 695823 (18288 effect 0, aura 108 +50% all effects) EffectSpellClassMask_0 33792 → 32768: Bane of Agony (mask 1024) dropped, Curse of Weakness (32768) kept; new effect 1365363 −20 on Curse of Exhaustion (the 10-16 FC hotfix, WL-U-HF1). Bane of Agony 980-11713 gain an effect 1 aura 271 with base 0 and its own mask, nothing fills it in the client. Sim: `sim/warlock/curses.go:74` still multiplies Bane of Agony's base damage by 1.5 under Amplify Curse. Ledger WL-U-17.
- proposed fix: under Forever, don't let Amplify Curse touch Bane of Agony (or drop the option from the warlock APL actions).
- needs: none
- 2026-10-27: the 70630 mask reading holds, but 18288's 70630 description and Wowhead's Forever tooltip still name Bane of Agony, and every Agony rank gains a base-0 aura 271 effect (w2) that its new debuff text multiplies by, so the +50% looks moved onto Agony as a server-filled value, not removed. The sim keeps +50% (no preset casts Amplify Curse). needs: user ruling.
- 2026-10-27 (user): park it until a build takes Amplify Curse, then test in game (TASKS.md item of 2026-10-27). The sim keeps +50% of base meanwhile. needs: in-game test
- 2026-10-30 (70707): every Bane of Agony rank gains a third effect (index 2, dummy aura 4), and the tooltip's amplify term moves from $w2 to $w3, so the client still expects Amplify Curse to touch Agony through a scripted effect. 18288's mask is unchanged. Ledger WL-U-18. Still parked.
- resolved: 2026-11-03, round 70753 (warlock): Blizzard's development notes of 2026-11-02, "Amplify Curse now correctly affects Curse of Exhaustion and Bane of Agony" (foreverchanges.pro: "Now really works on Curse of Exhaustion and Bane of Agony, as its tooltip says"). The sim keeps +50% of Bane of Agony's base damage (sim/warlock/curses.go; TestWarlockAmplifyCurseAgony), and the round's talent search tries Amplify Curse.

### client_update-20261030-3: Efficiency now discounts Strider Kick
- severity: low (mana only; Survival builds with Efficiency)
- affects: hunter Survival (any build with Efficiency and Strider Kick)
- found: 2026-10-30, master 36a772f
- evidence: 70707 19416 effect 0 EffectSpellClassMask_2 8192 → 2105344, adding bit 0x200000, which is Strider Kick's (1317257; also SoD's Flanking Strike 415320). The sim says the opposite: `sim/hunter/strider_kick.go:13` "Efficiency doesn't", and `talents.go:61` leaves it out. Ledger HUN-U-13. Not measured; 3% a point off Strider Kick's 5.81% base mana every 8 s.
- proposed fix: under Forever add `SpellCode_HunterStriderKick` to Efficiency's list in `sim/hunter/talents.go:63` and fix the comment.
- needs: worker fix
- resolved: 2026-10-31, e1fcd57b7: Efficiency's list has Strider Kick (sim/hunter/talents.go); the hunter builds re-simmed.

### client_update-20261030-1: Client 70707 confirms the mage talent rework the user parked on 2026-10-29 (Critical Mass 3 ranks, Incineration 5, Arcane Focus gone, Precision on all spells, Accelerant on Arcane Wrath, Ice Lance cooldown, tree moves)
- severity: high (fire −3.5% from Critical Mass 5 → 3 alone, −2.4% with Incineration 5; every mage talent string changes)
- affects: mage, all four report builds (arcane, fire, frost, frostfire)
- found: 2026-10-30, master 36a772f
- evidence: client 1.60.1.70707 (wago.tools tables, sure): TraitNodeEntry 130513 Critical Mass MaxRanks 5 → 3 (curve 83083 now 2/4/6), 130525 Incineration 3 → 5 (curve 83095 adds 8/10), TraitNode 105814 Arcane Focus removed, 29438 renamed Precision with effect 0 aura 107 → 55 (2/4/6% hit, all spells), 11069 renamed Accelerant with mask word 1 4096 → 36864 (adds Arcane Wrath), Ice Lance 1312002 CategoryRecoveryTime 0 → 8000 (rank 1 only: ranks 2-6, the sim's 1240047 included, have no cooldown row), TraitDefinitions 135332 / 135339 swap Missile Barrage and Arcane Resilience (Missile Barrage to tier 2, Arcane Resilience to tier 1), Improved Fire Blast tier 1 → tier 3, Improved Channeling moves left, Frost Blast leaves the spellbook. foreverchanges.pro "Build 1.60.1.70707" says this build "puts the server's hotfixes of October 27 to 29 into the client files: the mage trees' rework, Ice Lance's 8 sec cooldown". Ledger rows MAGE-U-20 to MAGE-U-26. TASKS.md (2026-10-29 mage item) parked it "until a source confirms them (... or a newer client build)": this is that build. Measured (fire request edited in scratch, 180 s, 20k iterations, seeds 1 / 1000003): 1089.03 / 1088.66 → Critical Mass 3: 1051.59 / 1050.76 (−37.7, −3.5%); Critical Mass 3 + Incineration 5: 1063.87 / 1062.52 (−25.7, −2.4%), before re-spending the freed points. Arcane estimate: Arcane Focus 5 (5%) gives way to Precision 3 (6% on every school), so about +1% Arcane hit and 5 free points; not measured.
- proposed fix: under Forever, in `sim/mage/talents.go` drop Arcane Focus (102), widen Elemental Precision to every school (214), keep Incineration and Critical Mass per point (184, 195) but update their comments; Accelerant on Arcane Wrath (`arcane_wrath.go:64`, as `fireball.go:76`); Ice Lance's 8 s cooldown, at least for rank 1 (`ice_lance.go:72`; rank 6 needs FC's word or the game); regenerate `ui/core/talents/trees/mage.json` from 70707 (update-sources talent trees) and re-pick the four mage presets' talents (fire: 2 points out of Critical Mass, 2 into Incineration, Arcane Focus's 4 elsewhere; arcane: Arcane Focus's 5 elsewhere).
- needs: orchestrator fix (the user's parking condition is met; tell them)
- resolved: 2026-10-30, the sim takes 70707's mage tree (regenerated client/data/tree json and proto), drops Arcane Focus, gives Precision 2% a point to every school, puts Accelerant on Arcane Wrath and an 8 sec cooldown on every Ice Lance rank (user ruling "All ranks", assumption mage_ice_lance_cd). Presets re-searched at 180 s, 20k iterations, seeds 1 / 1000003: Fire 1101.0 → 1061.0, Frostfire 1096.4 → 1051.0, Arcane 901.6 → 915.5, Frost 946.6 → 908.3 (with new Frost knobs). forever-wiki/classes/mage.md "Client build 1.60.1.70707".

### client_update-20261028-2: Launch-realm hotfix puts Trueshot Aura ranks 1-4 at 15/22/30/40, which makes rank 5's 50 look intended (ruling hunter_tsa_hm_rank assumes 100)
- severity: high (−0.9% to −1.3% on three hunter presets if the ruling flips)
- affects: hunter BM, Lone Wolf, Marksmanship (Survival −0.09%); TSA is ranged-only under Forever, so no other class
- found: 2026-10-28, master 224b8a4
- evidence: foreverchanges.pro/patch-notes, "October 28, 2026 Hotfix" (read from the launch realms' hotfix cache, not in Blizzard's notes; FC tier, not checkable from the cloud since `tools/sources/dbcache.py` needs a local client): "Trueshot Aura: gives 15, 22, 30 and 40 ranged attack power by rank instead of 30, 40, 50 and 75". Rank 5 (20906) is not listed, so it stays 50 (client since 70338). With 15/22/30/40/50 the top rank sits on the curve, which undercuts the 2026-10-15 ruling that Blizzard would lift rank 5 to 100. Sim: `sim/core/buffs.go:1748-1751` (rank 5 = 100 by ruling; ranks 1-4 30/40/50/75, only matter below 60). Measured with ranks 15/22/30/40/50 (180 s, 20k iterations, paired seeds 1 and 1000003): beast-mastery 1150.37 → 1139.50 (−10.87, −0.94%), lone-wolf 1118.87 → 1104.50 (−14.37, −1.28%), marksmanship 1137.33 → 1124.58 (−12.75, −1.12%), survival 1029.84 → 1028.89 (−0.09%). Ledger HUN-HF-02.
- proposed fix: user re-rules hunter_tsa_hm_rank (keep 100, or take 50 now that the whole curve is half); either way set ranks 1-4 to 15/22/30/40 under Forever once confirmed in game or in a local DBCache read.
- needs: user ruling (and verify: FC-tier hotfix)
- resolved: 2026-10-28, user ruling ("Adopt both"): the sim takes the launch-realm hotfix, Trueshot Aura 15 / 22 / 30 / 40 / 50 and Aspect of the Hawk 15 / 22 / 30 / 38 / 47 / 55 with rank 6 cast at 60 (the hunter rotations name 14322 now); hunter_tsa_hm_rank one value.

### client_update-20261028-1: Launch-realm hotfix halves Aspect of the Hawk ranks 1-5 (rank 5 90 → 47), so rank 6's 55 becomes the best at 60
- severity: medium (−0.66% to −0.90% on three hunter presets)
- affects: hunter BM, Lone Wolf, Marksmanship (Survival 0)
- found: 2026-10-28, master 224b8a4
- evidence: foreverchanges.pro/patch-notes, "October 28, 2026 Hotfix" (launch-realm hotfix cache, FC tier, not in Blizzard's notes, not in client 70658's tables): "Aspect of the Hawk: gives 15, 22, 30, 38 and 47 ranged attack power by rank instead of 20, 35, 50, 70 and 90". Rank 6 (14322, 55) is not listed. Sim: `sim/hunter/aspects.go:46` rap 20/35/50/70/90/55/120 and `getMaxHawkRank` caps Forever at rank 5 (assuming rank 6 is worse). Measured with rank 5's value at 55, i.e. the hunter casting rank 6 (paired seeds, 20k): beast-mastery 1150.37 → 1142.76 (−7.61, −0.66%), lone-wolf 1118.87 → 1108.81 (−10.06, −0.90%), marksmanship 1137.33 → 1128.41 (−8.92, −0.78%), survival 0. Ledger HUN-HF-01.
- proposed fix: once confirmed, under Forever set ranks 1-5 to 15/22/30/38/47 and let `getMaxHawkRank` pick the best learned rank (rank 6, 55, from level 58) instead of capping at 5; fix the comment.
- needs: verify (in game or local DBCache read), then orchestrator fix
- resolved: 2026-10-28, user ruling ("Adopt both"): the sim takes the launch-realm hotfix, Trueshot Aura 15 / 22 / 30 / 40 / 50 and Aspect of the Hawk 15 / 22 / 30 / 38 / 47 / 55 with rank 6 cast at 60 (the hunter rotations name 14322 now); hunter_tsa_hm_rank one value.

### client_update-20261027-1: Missile Barrage no longer procs from Arcane Missiles hits (70630 tooltip)
- severity: high (−7.9% on mage__arcane if real)
- affects: mage Arcane (any build with Missile Barrage that casts Arcane Missiles)
- found: 2026-10-27, master d3df924
- evidence: client 70630 Spell 400588 Description_lang drops "your Arcane Missile hits a ${$m1/4}% chance" and adds Frost Blast to the ${$m1/2}% list. Its SpellEffect, SpellAuraOptions and SpellClassOptions rows are identical in 70532 and 70630 (the proc is scripted), so the tooltip is the only client evidence; not in Blizzard's notes or on foreverchanges yet. Sim: `sim/mage/talents.go` applyMissileBarrage `OnSpellHitDealt` rolls 5% a point on every missile that lands. Measured with that handler removed (180 s, 20k iterations, paired seeds 1 and 1000003): mage__arcane 982.50 → 904.74 and 982.47 → 905.06 (−77.6, −7.9%); mage__frostfire 0. Ledger MAGE-U-15. Fairly sure the tooltip reflects a server change (the same rewrite brings in the 10-16 Frost Blast hotfix), but unconfirmed.
- proposed fix: confirm in game (Missile Barrage procs during a channel) or in a combat log, then drop the `OnSpellHitDealt` roll under Forever, re-optimize the Arcane talents and rotation (Missile Barrage may no longer be worth its points), and rerun the Arcane presets.
- needs: user ruling (take the tooltip or verify first), then orchestrator fix
- 2026-10-27: still open; the mage re-check found no dev note withdrawing it and post /6 (10-16) explicitly added it. Recommendation stays: verify in game before changing.
- resolved: 2026-10-27, user ruling ("Missile Barrage should collapse to a single value assumption, doesn't proc"): the missiles never proc it under Forever (sim/mage/talents.go), and mage_am_missile_barrage is a one-value row; patch 0004 drops mage_am_mb.

### client_update-20261027-2: Spellstone gives Shadow damage only since 70630, the sim adds Fire too
- severity: low (−0.13% to −0.28%)
- affects: warlock affliction, demonology and destruction presets and their duty-curse variants (all on Spellstone)
- found: 2026-10-27, master d3df924
- evidence: client 70630 SpellEffect 1233765/1233768/1233770 (spells 1237162/1237164/1237165, "Increase Shadow Dam", the Spellstone ranks) EffectMiscValue_0 36 (Fire | Shadow) → 32 (Shadow); bp 14/17/21 and the 1/2/2% haste effect unchanged. Sim: `sim/warlock/talents.go` applyWeaponImbue adds `stats.FirePower` and `stats.ShadowPower`. Measured without the FirePower (paired seeds, 20k): affliction 1029.38 → 1027.87 (−1.51), demonology 1060.35 → 1058.98 (−1.37), destruction 1011.91 → 1009.12 (−2.79), the duty-curse variants the same, destruction_fire (Firestone) 0. Ledger WL-U-16.
- proposed fix: drop the FirePower line from the Spellstone case under Forever, fix the comment above `firestoneRanks`, update the goldens and the warlock presets' published DPS.
- needs: orchestrator fix
- resolved: 2026-10-27, d6fcdd3 (Spellstone Shadow only under Forever; goldens and wiki updated).

### client_update-20261027-4: Touch of the Grave's drain loses its "ignore caster modifiers" attribute in 70630
- severity: low (Undead presets; the drain is modelled at its 5% max-health cap, a few DPS at most; not measured)
- affects: every Undead preset
- found: 2026-10-27, master d3df924
- evidence: 70630 SpellMisc 813545 (spell 1260198): Attributes_3 0x20000000 → 0, Attributes_9 0x1000000 → 0, Attributes_10 0x2 → 0, Attributes_13 0x4000000 → 0; Attributes_4 0x100 and Attributes_6 0x28000000 (added with them in 70425) stay. 70425's notes said the drain no longer scales with Shadow increases on target or caster, which the sim models with `SpellFlagIgnoreModifiers` (`sim/core/racials_forever.go` registerTouchOfTheGrave). Which half of the 70425 attributes carried that rule is not known, so this may change nothing. Ledger SHR-U-15.
- proposed fix: check in a combat log whether the drain on a Shadowform priest or a Shadow Mastery warlock still equals 5% of max health; if it grows, drop the caster-side ignore under Forever.
- needs: user ruling (log check)
- resolved: 2026-10-27, no sim change needed: the drain keeps Attributes_6 0x28000000 (ignore caster damage and damage-taken modifiers) and has no spell power coefficient, so it still takes no modifier; comment added in 500e3a1.

### client_update-20261027-5: Dev notes post /7 (2026-10-26) racial pass, not in client 70630
- severity: medium (high once it lands: it moves the race tables and the Human, Orc, Dwarf, Tauren and Skyborne presets; estimated, not measured)
- affects: every preset of those races, the race tables, warlock and hunter pets (Orc Command)
- found: 2026-10-27, master d3df924
- evidence: Blizzard development notes topic 2360696 post /7 (Kaivax, 2026-10-26 20:35, edited 21:09; tier: official). Human Ruthless 2% → 1% crit, Human Spirit 5% → 10%; Dwarf Earth Fury (2% crit damage) removed, Artisan's Precision +1% hit added; Tauren Endurance only 5% health (no hit or crit damage); Orc Savage (1% crit) removed, Command +5% warlock and hunter pet damage; Skyborne Wind-Blessed Haste 3% → 2%, Read Leyline 50% for 15 sec (100% while Attuned). Client 70630 has none of it (no Artisan's Precision spell; Ruthless 20597, Savage 20574, Endurance 20550 rows unchanged). Sim: `sim/core/racials_forever.go` Human 2% crit and Spirit ×1.05, Dwarf and Tauren `critDamageBonus(1.02)`, Orc 1% crit, Skyborne ×1.03 haste. Rough size: −1% crit is about −0.7 to −1% DPS, +1% hit for a Dwarf below the cap about +1%. Ledger SHR-P7-01..05.
- proposed fix: wait for the client build or hotfix that carries it and read the values there, or apply it from the notes now if the user prefers; then rerun the race tables and the affected presets.
- needs: user ruling (apply from the notes or wait for the client)
- resolved: 2026-10-27, 500e3a1, the post /7 racial pass applied from the notes (user asked for the sim to follow them); UI text in tools/sources/racials_hotfix.json.

### client_update-20261021-1: Champion of the Light may be back to 20/40/60% of Intellect (unannounced 10-16 hotfix)
- severity: medium (high if confirmed: it is spell power for every paladin preset that takes the talent; not measured)
- affects: paladin sub Holy, undead and twist presets (any build with Champion of the Light)
- found: 2026-10-21, master 599f9de
- evidence: foreverchanges.pro/patch-notes "Hotfix-2026-10-16" (third party, tier: unconfirmed): "Champion of the Light gives spell damage equal to 20/40/60% of your Intellect again, as before October 15 (10/20/30%)". Not in Blizzard's notes. Client 70532 (identical to 70450) can't confirm: the ranks come from trait curve 110350, and the Curve tables aren't downloaded. Sim: `sim/paladin/talents.go:49` uses `{0, .1, .2, .3}` (PAL-70425-05). Ledger row PAL-U-HF1.
- proposed fix: verify in game (the character sheet's spell power with 3/3 vs 0/3) or with the client's Curve/CurvePoint rows for curve 110350 in a hotfixed export. If confirmed, change the multipliers to `.2,.4,.6` (Forever-gated) and rerun the paladin presets.
- needs: user ruling (in-game check) then orchestrator fix
- resolved: 2026-10-23 (on master by 99bd53a; client 70630 now carries the values). confirmed in wago.tools' hotfix table. Push 112842 (2026-10-20 09:51 on 70450) sets CurvePoint 331369-331371 of curve 110350 to 20 / 40 / 60, and curve 110350 is Champion of the Light's (TraitDefinition 142634 for spell 1311084, TraitDefinitionEffectPoints 24621). No later push touches it. Applied (Forever's curve only, `sim/paladin/talents.go`): +34 to +39 at 180 sec on the twist, sub Holy and undead presets; Shock doesn't take the talent.

### client_update-20261021-2: Oct 20 mage Frost hotfix (Piercing Ice removed, Elemental Precision 3x2%), not in the client
- severity: low (needs verify; if real it moves Frost DPS by several percent, since Piercing Ice is +6% Frost damage at 3/3)
- affects: mage Frost and Frostfire presets; Missile Barrage builds (Frost Blast trigger)
- found: 2026-10-21, master 599f9de
- evidence: foreverchanges.pro "Hotfix-2026-10-20" (Piercing Ice removed; Elemental Precision 5x1% -> 3x2%; Ice Barrier +10% absorb and, by FC's wording only, +3% Frost damage) and "Hotfix-2026-10-16" (Frost Blast can trigger Missile Barrage). Not in Blizzard's notes. Client 70532 still has Piercing Ice node 130502 (def 135303, 3 ranks) and Elemental Precision entry 130507 MaxRanks 5, so it is server side or not real. Sim: `sim/mage/talents.go:170-191`. Already a master task (TASKS.md, commit 599f9de). Ledger rows MAGE-U-HF1..HF5.
- proposed fix: as in TASKS.md. Confirm through the wago hotfix table or in game, re-import the mage tree, drop Piercing Ice, make Elemental Precision 2%/rank over 3 ranks, re-optimize the Frost talents, and size it with dps_beforeafter.sh on mage__frost and mage__frostfire.
- needs: orchestrator fix (after verify)
- resolved: 2026-10-23 (on master by 99bd53a; client 70630 now carries the values). confirmed in wago.tools' hotfix table (push of 2026-10-20 09:51 on 70450; the trait, curve, Spell and SpellEffect rows are in update_ledger.md MAGE-U-HF1..4) and wowsims/forever 983ea6fcc1. Frostbite and Permafrost also swapped columns. Applied: tree, proto, client/mage.json, Elemental Precision 2%/rank, Ice Barrier with the 3% while shielded and Frigid Power, the presets and the Frost rotation. At 180 sec Frostfire 1081.9 → 1041.5, Frost 843.9 → 820.8, Fire 1067.6 → 1094.3 and Arcane 964.7 → 981.9 (the last two put the freed points in Arcane Subtlety). HF5 (Frost Blast and Missile Barrage) is untouched. The same hotfix push also has curve 110350 at 20/40/60 (CurvePoint 331369-331371), which looks like client_update-20261021-1's Champion of the Light.

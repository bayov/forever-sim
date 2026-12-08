# Fairness between healers

The healer_fairness auditor keeps this current (`orchestration/audit/passes/healer_fairness.md`). It holds the
healer ranking in each role, its reasons and the open questions. Last pass: 50, 2026-12-08, master a557c7f2e: quiet; the Horde Restoration shaman's Tunic of The Five Thunders chest (b91b0ccb7) lifts the tank shaman 1.322 -> 1.328 (third to second, 0.002 over the druid, a tie) and the raid shaman 1.587 -> 1.592 (third to second, 0.001 over the druid, a tie); Forever's removed 1% spell miss floor, the item-proc JoW/Chili rules, Juju Flurry and rage potions reach no healer or the filler, the other 49 cells identical (`bench_a557c7f.tsv`); the page's `heal_builds.json` now matches the bench (-20261206-1 resolved). Pass 49, 2026-12-07, master 86100bc47: quiet; both priests now wear lists re-ranked on the shortlist process (e6ce6f1f0, 11148d47d, 1235c99bb; same picks but Greater Stats on the Disc chest, Greater Defense on the Holy back, the Holy wand), so all five specs share the gear method and -20261207-1 is resolved; tank Holy priest 1.314 -> 1.316, Disc 1.341, raid Holy 1.703 -> 1.701 (noise), the other 42 cells identical, order unchanged (`bench_86100bc.tsv`); the shaman Flurry and Maelstrom Weapon changes reach no healer. Pass 48, 2026-12-07, master aae89c250: findings; the Holy paladin's re-ranked Phase 0 list (072a86888, 2e9158975) lifts the tank paladin 1.299 -> 1.318 (fifth to fourth, the Holy priest now last at 1.314) and the raid paladin 1.570 -> 1.583; the other 49 cells identical (`bench_aae89c2.tsv`); every healer list predates the 12-07 skip and availability rulings, and the priests wear the skipped Belt of the Archmage the others could not pick (healer_fairness-20261207-2); Arcanum of Focus on the seven requests without it is noise (-0.003..+0.004). Pass 47, 2026-12-07, master d20ea619b: findings; the Restoration druid and shaman wear the 1206 Phase 0 re-rank (item pool and shortlist) and the Holy paladin and priests not yet, which alone reorders tank healers 2-4 (druid 1.311 -> 1.326, shaman 1.300 -> 1.322 pass the Holy priest 1.314; raid druid 1.605 -> 1.591, shaman 1.587), healer_fairness-20261207-1; the 35 other re-run cells identical (`bench_d20ea61.tsv`). Pass 46, 2026-12-06, master ba4bd132d: quiet; the Dec 7 hotfix rows' exact values (Holy Shock heal base points 137/187/276/384, Oath of Light per-level 10/2.917/5.75) move only the tank paladin, 6 cells by -0.003..+0.005 (1.298 -> 1.299, tied with the shaman 1.300); Improved Mind Flay and the shaman Maelstrom proc rule reach no healer; the other 57 cells identical (`bench_ba4bd13.tsv`). Pass 45, 2026-12-06, master 6069ef8be: findings; the Frost mage filler's Phase 0 re-rank (3289048df) lowers every raid healer 0.11-0.13 with the order unchanged, the tank row identical, and the page's raid carries are now stale (healer_fairness-20261206-1; `bench_6069ef8.tsv`). Pass 44, 2026-12-06, master d7ac19d25: quiet; the Shadowmeld-not-stealth fix (sim/druid/prowl.go, read only by Ravage) reaches no healer request, pass 43's table stands. Pass 43, 2026-12-05, master 001cdfc3c: quiet; the tank paladin's re-tune for the Dec 7 tuning (Holy Shock under 35%, main-heal gates 0.8x) lifts it 1.282 -> 1.298, 0.002 behind the shaman (a tie); the raid paladin and the other 56 cells identical, rankings unchanged; the page now matches the bench (`bench_001cdfc.tsv`). Pass 42, 2026-12-05, master dcd34ff4c: quiet; the Dec 4/7 class tuning's Holy Shock heal +20% and Oath of Light +50% lift the tank paladin 1.236 -> 1.282 (still last, 0.018 behind the shaman) and the raid paladin 1.677 -> 1.681 (no Oath line in the raid preset); the other 49 cells identical, rankings unchanged (`bench_dcd34ff.tsv`). Pass 41, 2026-12-05, master fb177b9cb: quiet; re-benched 42 cells (`bench_fb177b9.tsv`): the Holy paladin's Don Rodrigo's Band and 60 min Oath of Light (tank 1.236, raid 1.677, half the raid gain from each), the Riptide client mana (1 mana, tank shaman 1.300), and the raid filler's mana gem now sharing Demonic Rune's 60 s cooldown move the raid row by -0.014..+0.013 (Holy 1.824, druid 1.739, shaman 1.708, paladin 1.677); both rankings unchanged. Pass 40, 2026-12-04, master bebbff3ab: quiet, nothing reached a healer. Pass 39, 2026-12-03, master 39c0f8df0: findings; the Dec 1 hotfixes (08ddfa19d: 15 health per Stamina for players, +25% healing potions) lift every carry, tank +0.131..+0.166, raid +0.324..+0.398, and reorder both roles (tank Disc, Holy, druid, shaman, paladin; raid Holy, druid, shaman, paladin); the tank row built before the merge is pass 38's in every cell; the page's `heal_builds.json` predates it (healer_fairness-20261203-1); Genesis on Tranquility, Chastise and the shaman Clearcasting fix reach no healer request (`bench_39c0f8d.tsv`). Pass 38, 2026-12-02, master 1a6cd9c6e: quiet; one elixir per stat (98574786e) takes the bench tank's Greater Fortitude health beside the Phalanx (-400 HP, tank_mechanics-20261202-1), so every tank healer loses 0.032-0.040 alike, ranking unchanged; the raid row is identical but the shaman's -0.005 (RNG: Smokey's Lighter, which it wears, stopped rolling hit, 77f695752); the druid Balance rework and the Windfury changes reach no healer request (`bench_1a6cd9c.tsv`). Pass 37, 2026-12-01, master c4c24b024: quiet; weapon swaps keeping each weapon's imbue (009e4425a: core consumes, item_swaps, attack, character; the shaman weapon imbues) reach no healer request or the filler (none has an item swap), and all 63 cells re-benched identical to pass 35, so its table stands. Pass 36, 2026-11-27, master f4c45c3f9: quiet; only standards text (rogue filler talents, Shield Slam 2x) and a comment in the Talisman of Ascendance effect changed, no healer request, the filler or healer code, so pass 35's table stands. Pass 35, 2026-11-27, master 5ab589d85: quiet; every request now wears its gear set (d74a53261 synced the paladin and shaman, eef393de0 gave the druid its Phase 0 list), so -20261127-1 and -20261126-1 are resolved; the druid falls 1.255 -> 1.188, first to fourth tank healer, and 1.351 -> 1.340 in the raid (last of a three-way tie); the priest tank APLs (ff87e66b3) lift Disc 1.234 and Holy 1.200. Pass 34, 2026-11-27, master 34994816e: findings; all 63 cells identical to pass 33, but the Holy paladin and Restoration shaman healbench requests still wear the Armaments of Battle rewards (head and trinket, Band of Piety) that 6bd2d60a2 took out of their gear sets; on the current sets tank paladin 1.106 (+0.006), tank shaman 1.206 (+0.005), raid paladin 1.343, raid shaman 1.346, no rank change (healer_fairness-20261127-1). Pass 33, 2026-11-26, master f9fa79917: findings; seven of the nine requests now wear their spec's Phase 0 list (equipment only) and lost 0.038-0.075 tank carry, while the druid still wears its synthetic set and goes from fourth to first tank healer, and the page doesn't say so (healer_fairness-20261126-1). Pass 32, 2026-11-26, master ab3fff700: quiet; the leveling-only hit-from-behind branch in spell_result.go needs an Encounter.Leveling no healbench request has, so the pass 31 table stands. Pass 31, 2026-11-25, master 85691655a: quiet; re-benched all 63 cells after the wowsims/forever evidence batches (resists, item and set procs, Frost mage rules, tank threat and damage taken; no healer request, the filler request or the tank request changed): tank means move +0.001 to +0.005, raid +0.004 to +0.023 (Holy 1.448, paladin 1.392, shaman 1.372, druid 1.370), so the raid shaman passes the druid by 0.002, a tie inside noise; not attributed between the code changes. Pass 30, 2026-11-25, master 0404484fb: quiet; re-benched all 63 cells after warrior Rage from hits taken followed the stance (b4cab8498, the bench's tank is a warrior), Arcane Intellect and Divine Spirit overwriting Elixir of Greater Intellect and Elixir of Sages (f1942793d, every healer preset wears both under both buffs, so all lose them alike) and world buffs cut in raids (no healer request ticks one): means move -0.015 to +0.010, both rankings unchanged. Pass 28, 2026-11-24, master eceb09019: findings; Innervate scaling the MP5 (ed1df1d51) moves only the tank druid's Chromaggus (+0.010); the full re-bench found the whole raid row 1-3% lower since a6677362f because the filler mage left the synthetic set, which reorders druid and shaman (healer_fairness-20261124-1). Pass 25, 2026-11-22, master 7a6d1beb9: quiet; Wrack's on-grid SetTickPeriod (core dot.go, no HoT calls it), the Soulforge 4-piece sharing Lightforge's Crusader's Wrath, Flame Shock's hasted GCD and Maelstrom Weapon's Windfury Totem rule reach no healer preset; all 63 cells identical to pass 21. Pass 24, 2026-11-22, master 8b5137c6d: quiet; Two-Handed Weapon Specialization on the whole Holy school (Nov 19 hotfix) needs a two-handed main hand, which no Holy paladin preset has, and the shaman and buff changes are comments; all 63 cells identical to pass 21. Pass 23, 2026-11-20, master e07e8fdb8: quiet; the per-target crit mark (Blackhand's Breadth, `critChanceAgainst` in the crit rolls), item conditions, Tenets of the Silver Hand's Undead condition and Forever's Totem of Rage (2% shock damage) reach no healer preset, all 63 cells identical to pass 21. Pass 22, 2026-11-19, master 8f388c7f3: quiet; 65f0ea9d6's allocation-free Swiftmend HoT pick is behaviour-neutral, the druid's 14 cells identical to pass 21. Pass 21, 2026-11-18, master a6677362f: quiet; all 63 cells re-benched (`orchestration/audit/ref/healer_fairness/bench_a667736.tsv`) after 7199c8f9c made an idling healer see a hit a reaction time late instead of up to several wake-ups late: the presets that idle moved (tank shaman 1.257 -> 1.280, now first by 0.002; raid shaman 1.412 -> 1.390, Holy raid 1.461 -> 1.472, paladin raid 1.430 -> 1.418, druid raid 1.392 -> 1.385), the tank paladin and tank priests identical; the hasted spell GCD reaches no healer preset (no haste in their requests). Pass 20, 2026-11-18, master 8219f1083: quiet; Forever's hasted dot ticks (Hurricane, Volley) reach no HoT or healer channel, 28 cells (druid both roles, raid shaman, tank Holy priest) identical. Pass 19, 2026-11-18, master c198d81e3: quiet; Dark Inspiration's given form now drops for a party whose priest has the talent, and no healer preset has Shadow points or the party buff, so inert; 35 cells re-run (priest tank, every raid healer but the druid) identical. Pass 18, 2026-11-18, master 2f7e255af: quiet; the update_1117 items (Idol of Rejuvenation, Totem of Tides, Darkmoon Blue Dragon and Heroism) and the Holy Strike and Vampiric Embrace hotfixes reach no healer preset, 39 of 63 cells re-run identical; Idol of Rejuvenation and Totem of Tides screened as relics, neither beats the shipped one past noise. Pass 17, 2026-11-17, master 5f20dfdf4: quiet; Forever's Five Thunders set (1679) is worn by no healer preset, all 63 cells identical to pass 15. Pass 16, 2026-11-16, master f30078da1: quiet; standards 17 (Windfury Weapon and Totem cooldowns) and the item DB refresh reach no healer, all 63 cells identical to pass 15. Pass 15, 2026-11-15, master 25ce81de7: findings; Wild Growth's tick doubled (0.033 -> 0.066, client 70938) and the raid druid fell 1.414 -> 1.392, third to last, because its preset isn't re-tuned for it (healer_fairness-20261115-1); the other 56 cells identical (`orchestration/audit/ref/healer_fairness/bench_25ce81d.tsv`). Pass 12, 2026-11-13, master 97da1cca5: quiet; the Unsealed Wrath and Windfury extra-attack rules reach no healer, all 63 cells identical to pass 11. Pass 11, 2026-11-13, master 71562a8b0: quiet; the whole bench re-run after the tankheal merge (`orchestration/audit/ref/healer_fairness/bench_71562a8.tsv`), the 7 unchanged presets identical, the raid priest and paladin at their re-tuned 1.461 and 1.430, the table below now measured on master. Pass 9, 2026-11-12, master 4fb90c298: 1 new finding (the Holy priest raid preset keeps Inspiration, dead without a tank, instead of Twilight Focus: +0.021 raid carry, healer_fairness-20261112-1); the table below re-benched and confirmed, a talent screen of each class's likeliest swaps found no other gain. Pass 8, 2026-11-12, master cb0d928fd6: quiet (priest Shadow tree size and shaman Trial by Fire rename reach no healer preset; spot cells identical). Pass 7, 2026-11-11, master 707ae92cc5 (Nature's Swiftness on Wild Growth drops the raid druid to last, healer_fairness-20261111-1; other spot cells identical). Pass 6, master ca5e35c3f: shaman changes reach no healer. Pass 5, master 9ba00c2dc: whole-point rolls moved cells by at most 0.002; the raid shaman 1.395.
Details are in `orchestration/audit/reports/healer_fairness.md`; findings are in
`orchestration/audit/findings/healer_fairness.md`.

## The ranking (healbench carry, mean of the 7 boss files, 1,000 iterations, each file at its own length)

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Discipline priest 1.341 | Shaman 1.328 | Druid 1.326 | Paladin 1.318 | Holy priest 1.316 |
| Raid healer | Holy priest 1.701 | Shaman 1.592 | Druid 1.591 (awaiting re-tune for the 0.066 Wild Growth) | Paladin 1.583 | |

Measured on master a557c7f2e (pass 50, all 63 cells, seed 101, `orchestration/audit/ref/healer_fairness/bench_a557c7f.tsv`).
Only the shaman moved (tank -0.001..+0.017, raid -0.014..+0.027 per cell), by the Tunic of The Five Thunders chest. The page
(`heal_builds.json`) equals this row to the fourth decimal. Tank places 2-5 lie within 0.012 and raid places 2-4 within 0.009,
so those places are not settled. Open question: the druid and paladin lists were ranked with the user's skipped items held out
(healer_fairness-20261207-2). Pass 49 below:

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Discipline priest 1.341 | Druid 1.326 | Shaman 1.322 | Paladin 1.318 | Holy priest 1.316 |
| Raid healer | Holy priest 1.701 | Druid 1.591 (awaiting re-tune for the 0.066 Wild Growth) | Shaman 1.587 | Paladin 1.583 | |

Measured on master 86100bc47 (pass 49, all 63 cells, seed 101, `orchestration/audit/ref/healer_fairness/bench_86100bc.tsv`).
Only the priests moved (-0.011..+0.011 per cell), by their re-ranked lists, which kept the same picks. All five specs now wear
shortlist re-ranks. Tank places 2-5 lie within 0.010 and raid places 2-4 within 0.008, so those places are not settled. Open
questions: the druid, shaman and paladin lists were ranked with the user's skipped items held out, the priests' after the 12-07
ruling (healer_fairness-20261207-2); the page's `heal_builds.json` is stale (-20261206-1). Pass 48 below:

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Discipline priest 1.341 | Druid 1.326 | Shaman 1.322 | Paladin 1.318 | Holy priest 1.314 |
| Raid healer | Holy priest 1.703 | Druid 1.591 (awaiting re-tune for the 0.066 Wild Growth) | Shaman 1.587 | Paladin 1.583 | |

Measured on master aae89c250 (pass 48, all 63 cells, seed 101, `orchestration/audit/ref/healer_fairness/bench_aae89c2.tsv`).
Only the paladin moved, by its re-ranked Phase 0 list. Tank places 2-5 lie within 0.012 and raid places 2-4 within 0.008, so
those places are not settled. Open questions: the priests are not yet re-ranked (healer_fairness-20261207-1); none of the five
lists follows the 12-07 rulings (no user skips, the full Phase 0 pool: -20261207-2); the page's `heal_builds.json` is stale
(-20261206-1). Pass 47 below:

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Discipline priest 1.341 | Druid 1.326 | Shaman 1.322 | Holy priest 1.314 | Paladin 1.299 |
| Raid healer | Holy priest 1.703 | Druid 1.591 (awaiting re-tune for the 0.066 Wild Growth) | Shaman 1.587 | Paladin 1.570 | |

Measured on master d20ea619b (pass 47, all 63 cells, seed 101, `orchestration/audit/ref/healer_fairness/bench_d20ea61.tsv`).
Only the druid and shaman moved, by their re-ranked Phase 0 lists (1478d1f80, 8b99af933, 9b910ab67). Open question: the
Holy paladin and both priests are not yet re-ranked the same way (healer_fairness-20261207-1), so tank places 2-4 (within
0.012) compare two gear methods. The page's `heal_builds.json` predates both this and the filler change (-20261206-1).
Pass 46 below:

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Discipline priest 1.341 | Holy priest 1.314 | Druid 1.311 | Shaman 1.300 | Paladin 1.299 |
| Raid healer | Holy priest 1.703 | Druid 1.605 (awaiting re-tune for the 0.066 Wild Growth) | Shaman 1.586 | Paladin 1.570 | |

Measured on master ba4bd132d (pass 46, all 63 cells, seed 101, `orchestration/audit/ref/healer_fairness/bench_ba4bd13.tsv`); pass 45's
table but the tank paladin (1.298 -> 1.299 from the Dec 7 hotfix rows' exact Holy Shock and Oath of Light values).
The tank row is pass 43's in every cell. The raid row fell 0.111-0.134 because the raid role's filler (the DPS report's
Frost mage, which tracks the report's gear by the ruling on healer_fairness-20261124-1) took the re-ranked Phase 0 list
(3289048df); the old filler on the same binary gives pass 43's cells exactly. Raid spread 8.5% (1.570-1.703), order unchanged.
The page's `heal_builds.json` still shows pass 43's raid row (healer_fairness-20261206-1). Pass 43 below:

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Discipline priest 1.341 | Holy priest 1.314 | Druid 1.311 | Shaman 1.300 | Paladin 1.298 |
| Raid healer | Holy priest 1.824 | Druid 1.739 | Shaman 1.708 | Paladin 1.681 | |

Measured on master 001cdfc3c (pass 43, all 63 cells, seed 101, `orchestration/audit/ref/healer_fairness/bench_001cdfc.tsv`).
Only the tank paladin moved, by its re-tune (86a5026eb: Holy Shock under 35%, main-heal gates 0.8x): 1.282 -> 1.298,
EHPS 600 -> 607, now level with the shaman (0.002, noise). The page's `heal_builds.json` matches the bench. Pass 42 below:

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Discipline priest 1.341 | Holy priest 1.314 | Druid 1.311 | Shaman 1.300 | Paladin 1.282 |
| Raid healer | Holy priest 1.824 | Druid 1.739 (awaiting re-tune for the 0.066 Wild Growth) | Shaman 1.708 | Paladin 1.681 | |

Measured on master dcd34ff4c (pass 42, all 63 cells, seed 101, `orchestration/audit/ref/healer_fairness/bench_dcd34ff.tsv`).
Only the paladin moved: Holy Shock's base heal +20% and Oath of Light +50% (Dec 7 class tuning) take the tank paladin from
5% to 1.4% behind the shaman; the raid paladin swears no Oath (no tank in the raid role) and casts few Holy Shocks, so
+0.004. The page's `heal_builds.json` still shows 1.236 / 1.677 (no rank change). Pass 41 below:

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Discipline priest 1.341 | Holy priest 1.314 | Druid 1.311 | Shaman 1.300 | Paladin 1.236 |
| Raid healer | Holy priest 1.824 | Druid 1.739 | Shaman 1.708 | Paladin 1.677 | |

Measured on master fb177b9cb (pass 41, seed 101, `orchestration/audit/ref/healer_fairness/bench_fb177b9.tsv`; the tank
priests and tank druid carried over from pass 39, unchanged inputs). Tank: Disc leads by 0.027, Holy, druid and shaman
within 0.014, paladin 5% behind. Raid: Holy leads by 0.085, druid 0.031 over the shaman, paladin 0.031 behind; the raid
moves since pass 39 are mostly the Frost mage filler's mana gem now sharing Demonic Rune's 60 s cooldown (9855e5fac),
plus the paladin's ring (+0.005) and the shaman's Riptide mana. Pass 39 below:

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Discipline priest 1.341 | Holy priest 1.314 | Druid 1.311 | Shaman 1.299 | Paladin 1.232 |
| Raid healer | Holy priest 1.838 | Druid 1.726 | Shaman 1.720 | Paladin 1.667 | |

Measured on master 39c0f8df0 (pass 39, all 63 cells, seed 101, `orchestration/audit/ref/healer_fairness/bench_39c0f8d.tsv`),
after the Dec 1 hotfixes gave players 15 health per Stamina (08ddfa19d): the bench tank and raid fillers have more health,
so every carry rises, unevenly. Tank: Disc leads by 0.027, Holy, druid and shaman within 0.015, paladin 6% behind. Raid:
Holy leads by 0.112, druid and shaman tie (0.006), the paladin is 0.053 behind them. The page (`heal_builds.json`,
4f9d0c887) still shows the order before the hotfix (healer_fairness-20261203-1).
Pass 38 below (before the hotfix):

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Discipline priest 1.202 | Shaman 1.168 | Holy priest 1.166 | Druid 1.156 | Paladin 1.066 |
| Raid healer | Holy priest 1.440 | Paladin 1.343 | Shaman 1.341 | Druid 1.340 | |

Measured on master 1a6cd9c6e (pass 38, all 63 cells, seed 101, `orchestration/audit/ref/healer_fairness/bench_1a6cd9c.tsv`).
The tank row is 0.032-0.040 under pass 35's (`bench_5ab589d.tsv`: Disc 1.234, shaman 1.206, Holy 1.200, druid 1.188,
paladin 1.106, which the page's `ui/dps_report/data/heal_builds.json` still shows) because the bench tank lost 400 Health
to the one-elixir-per-stat rule; the raid row is pass 35's but the shaman (1.346 -> 1.341, RNG). All nine requests wear their spec's Phase 0 list (standards 43).
Tank: Discipline (a tank-only list) leads by 0.034; shaman, Holy and druid are within 0.012; the paladin is 8% behind the
next, cast-time bound. Raid: Holy leads by 0.097; the paladin, shaman and druid are a tie inside noise (0.003).
Pass 33-34 (master f9fa79917 / 34994816e, druid still synthetic, paladin and shaman requests stale): tank druid 1.255,
Disc 1.228, shaman 1.201, Holy 1.194, paladin 1.100; raid Holy 1.440, druid 1.351, shaman 1.348, paladin 1.343.
Pass 31 below (all synthetic sets):

| Role | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Tank healer | Shaman 1.276 | Holy priest 1.267 | Discipline priest 1.266 | Druid 1.255 | Paladin 1.151 |
| Raid healer | Holy priest 1.448 | Paladin 1.392 | Shaman 1.372 | Druid 1.370 (tied with the shaman) | |

Measured on master 85691655a (pass 31, all 63 cells, seed 101, `orchestration/audit/ref/healer_fairness/bench_8569165.tsv`).
Pass 30 (master 0404484fb, `bench_0404484.tsv`): tank shaman 1.274, Holy 1.266, Disc 1.263, druid 1.253, paladin 1.146; raid
Holy 1.425, paladin 1.388, druid 1.362, shaman 1.354.
Pass 28 (master eceb09019, `bench_eceb090.tsv`): tank shaman 1.280, Holy 1.278, Disc 1.272, druid 1.268, paladin 1.152; raid
Holy 1.432, paladin 1.387, druid 1.372, shaman 1.344.
The raid row fell because the bench's filler (`tools/dps_report/req/mage__frost.json`) moved off the synthetic set onto
Phase 0 gear (058a07457): with the old filler the raid row is Holy 1.473, paladin 1.418, shaman 1.395, druid 1.390
(`raid_oldfiller_eceb090.tsv`), so the healers didn't change, the raid around them did, unevenly (finding -20261124-1).
The tank row is pass 21's but for the druid's Chromaggus (+0.010 from Innervate now scaling its gear MP5, ed1df1d51).
Pass 21 (master a6677362f): tank as above (druid 1.267); raid Holy 1.472, paladin 1.418, shaman 1.390, druid 1.385.
 The top four tank healers are within 1%, so their order is
within seed noise. Before (pass 15-20 table): tank Holy 1.278, Disc 1.272, druid 1.269, shaman 1.257, paladin 1.152;
raid Holy 1.461, paladin 1.430, shaman 1.412, druid 1.392.

Confirmed on master 7a6d1beb9 (pass 25, all 63 cells identical), 8b5137c6d (pass 24, all 63 cells identical), e07e8fdb8 (pass 23, all 63 cells identical), 8219f1083 (pass 20, 28 cells: druid tank and raid, raid shaman, tank Holy priest, all identical), c198d81e3 (pass 19, 35 cells: priest tank, raid priest, paladin and shaman) and 2f7e255af (pass 18, 39 of 63 cells: all tank, raid druid), together all 63 identical; 5f20dfdf4 (pass 17) and f30078da1 (pass 16), all 63 cells identical, and 25ce81de7 (pass 15; only the raid druid moved). Before: master 97da1cca5 (pass 12) and 71562a8b0 (pass 11), all 63 cells. Re-benched on 4fb90c298 (pass 9, `orchestration/audit/ref/healer_bench/summary.tsv`); the two raid fixes of
2026-11-12 on top (seed 101, `orchestration/audit/ref/healer_fairness/retune_25f65da_s101.tsv`): the Holy raid
priest takes Twilight Focus for Inspiration, 1.440 -> 1.461 (finding -20261112-1), and the raid paladin is a Flash
of Light healer (6 and 4 at 0.7x, no Holy Light or Divine Favor), 1.400 -> 1.430 (finding -5); both on two seeds.
An enchant screen (head Lesser Arcanum of Voracity Spirit or Rumination for Intellect, legs Voracity Intellect for
the Mystic Rugged Armor Kit, a kit on the bare hands, chest Greater Stats; Holy tank, shaman raid and paladin tank,
seed 101) moved no mean by more than 0.006 either way, so the presets' enchants stay.

2026-11-12, on the new consumables (Consumables in `docs/healing_sim.md`), seed 101, after the healer_rotations
fixes of that day (druid tank NS at 45%, shaman raid NS held for an instant Healing Wave under 65%, the shaman
tank's dead Lesser Healing Wave 5 line dropped). The rows before them (master e05135ad3, old consumables): tank
druid 1.273, Holy 1.262, Discipline 1.261, shaman 1.242, paladin 1.176; raid druid 1.438, Holy 1.437, paladin
1.413, shaman 1.395.

## Why

- **Tank role: four of five within 1%** (pass 21; 3% before the healers' reaction-time fix 7199c8f9c) (2% before the druid's re-tune of e05135ad3). With the tank bench's raid kept (healer_fairness-20261104-1, fixed) and the
  gates re-tuned (-2, fixed), the Holy priest's lead over the shaman fell from +0.117 to +0.020. What is left is
  kit, chiefly Spiritual Healing. The tanks now face the boss, which lifted every column by 0.09-0.20 alike.
  - The paladin is 7% behind, last on 4 of 7 files, with mana to spare: its slow Holy Light is cast-time bound.
  - The Discipline priest runs out of mana on Chromaggus at carry (101 s; healer_rotations-20261104-2).
- **Druid presets re-tuned for Nature's Swiftness on Wild Growth** (healer_fairness-20261111-1, fixed in e05135ad3):
  9628e85b6 made Wild Growth instant under NS and the raid preset's autocast NS went on it (mean 1.437 -> 1.391).
  Both druid presets now hold NS on their own line (raid: instant Regrowth under 45%; tank: instant Healing Touch 11
  under 60%) and take Heart of the Wild 2 for Subtlety 2: raid 1.438, level first with the Holy priest; tank 1.273,
  first (+0.011). Both gains come from holding an emergency cooldown; the shaman's raid preset now holds its
  Nature's Swiftness too (2026-11-12, +0.020). Before 9628e85b6 the raid role was level but for the shaman (3% behind)
  and the paladin's preset. The paladin's raid preset lost
  0.03 to its own Holy Light lines; as a Flash of Light healer it is second, 1.430 (healer_fairness-20261104-5,
  fixed 2026-11-12). The Holy priest's raid lead (+0.031 over the paladin) is Twilight Focus on Vaelastrasz's
  raid-wide fire plus Prayer of Healing. The file decided the order (pass 6): the priest led Magmadar and Ragnaros, the
  druid Onyxia, Broodlord and Chromaggus, the paladin Golemagg.
- **Not the cause:**
  - Gear: all four sets at the same 902 weighted budget; slot 16 is stat-less for all.
  - Race: each class has its best legal race; the shaman's other races are within 0.002.
  - Talents (pass 9 screen, own role, 1,000 it): the shaman's Healing Focus (raid) and Ancestral Healing (tank)
    picks are right by 0.039 and 0.085, the druid's Nature's Splendor over Heart of the Wild 5 by 0.011 / 0.016. The
    Holy raid priest is the one raid preset without its pushback talent (Twilight Focus; the shaman, paladin and
    druid take Healing Focus, Spiritual Focus, Nature's Focus): -0.021, all of it Vaelastrasz (+0.137 with it).
  - Buffs, debuffs, encounter: identical in all 9 requests. Consumables: the same tier and slots in all 9, each
    preset's food and oil its own best by its objective (2026-11-12, healer_gear-20261112-1 to -3; Greater
    Cleric's Elixir, Supreme Power everywhere; Wicked Smoothie for the druid, Runn Tum Tuber Surprise for the
    rest; Wizard Oil, Lesser Mana Oil for the paladin raid and Holy tank presets; `docs/healing_sim.md`,
    Consumables). Before and after, 1,000 iterations seed 101: tank druid 1.237 -> 1.242, shaman 1.248 -> 1.257,
    paladin 1.149 -> 1.152, Holy 1.263 -> 1.278, Discipline 1.261 -> 1.272; raid druid 1.419 -> 1.414, shaman
    1.389 -> 1.392, paladin 1.394 -> 1.400, Holy 1.440 -> 1.440; the order in each role unchanged.
  - Mana: only the Disc tank preset on Chromaggus runs out at carry.

## Against the logs

The Anniversary kills bring about 5.1 priests, 3.0 shamans, 1.7 paladins and 1.2 druids per 11 healers. The boss
files keep no healing by class, so the sim's order can't be checked against the logs' (healer_fairness-20261104-4).

## Open questions

1. (Closed 2026-11-12: the shaman raid preset now holds Nature's Swiftness, +0.020 carry, healer_rotations-20261112-2.)
2. (Closed 2026-11-12: the paladin raid preset is a Flash of Light healer, 1.400 -> 1.430, finding -5.)
3. (Closed 2026-11-12: the Holy raid priest takes Twilight Focus 3 for Inspiration 3, 1.440 -> 1.461, finding -20261112-1.)
4. HPS by healer class in the boss files (finding -4), to check the order against the logs.
7. Whether the raid role's filler should be healbench's own, fixed request (finding -20261124-1).
6. The raid druid preset for the doubled Wild Growth (finding -20261115-1): a gate at the old threshold wins Vaelastrasz (+0.16) and loses Golemagg (-0.18), mean 1.394; it needs a rotation re-tune, and the tank preset may want a Wild Growth line.
8. (Closed 2026-11-27: the druid wears its Phase 0 list, eef393de0, and the page shows it; finding -20261126-1.)
10. Why the Stamina hotfix lifts the paladin least in the raid role (+0.324 against +0.379..+0.398) and most in the tank role (finding -20261203-1's numbers).
9. Whether one Phase 0 list for both roles (Holy, shaman, paladin, druid) against Discipline's tank-only list is the comparison we want: Disc leads Holy 0.034 in the tank role (0.034 again at pass 35, 1.234 against 1.200).
5. The classes' "Calls for the user" lists (`docs/healing_{priest,paladin,druid,shaman}.md`) are open rulings.

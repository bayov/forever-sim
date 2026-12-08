# Findings: healer_gear

## Open

### healer_gear-20261207-3: two healer lists wear an armor kit that Rugged Armor Kit strictly beats
- severity: low (1-2 Stamina and 8-16 armor a slot; carry effect below noise, not measured)
- affects: paladin_holy hands (Gordok's Handwraps, Heavy Armor Kit 17), druid_restoration chest (Feralheart Embrace, Thick Armor Kit 18)
- found: 2026-12-07, work tree on 15b2f29f (publish run 20261207-15b2f29)
- evidence: assets/database/db.json: Heavy Armor Kit 3 Sta + 24 armor, Thick 4 Sta + 32 armor, Rugged (1843) 5 Sta + 40 armor, all open, Rugged needs item level 35 (both items are 60). So the search kept a dominated enchant, i.e. it didn't resolve these slots past noise. (The shaman's plain Rugged kit on hands, 5 Sta against Mystic Rugged's 6 spell power, is a real trade, not flagged.)
- proposed fix: drop dominated enchants from the enchant candidates (or re-rank the enchant on those two slots) and copy into the requests.
- needs: worker fix

### healer_gear-20261126-1: The Holy priest and Holy paladin lists score about 1.4% above what their requests sim on the bench
- severity: low (1.9 and 1.7 points of carry; picks may be ranked on a biased estimate)
- affects: priest_holy (ui/healing_priest/bis/level60_phase0_priest_holy.bis.json), paladin_holy (ui/holy_paladin/bis/level60_phase0_paladin_holy.bis.json)
- found: 2026-11-26, phase0-tankheal 3e9748641
- evidence: tools/audit/healer_rotations/baseline.sh, 1,000 iterations, healbench's seed, 7 bosses per role, score = 100 x mean carry with the roles weighed alike: priest_holy (1.194 + 1.440) / 2 = 131.7 against the list's 133.59 (the spec notes' own step 9 also has 131.7); paladin_holy (1.100 + 1.343) / 2 = 122.2 against 123.91 (notes 123.4). shaman_restoration 127.5 against 127.63 and priest_discipline 122.8 against 122.23 match. Standards 43: the request sims to its list's score within noise (about 0.3 points here).
- new evidence (2026-12-06, master d7ac19d259): 86a5026eb retuned the paladin_holy requests for the Dec 7 tuning (equipment unchanged, requests still equal the gear set); phase0_check now flags paladin_holy list score 145.88 as -2.1% off the Healing bench's 148.94, so the list's score is stale after the retune. Other four healer rows within tolerance.
- new evidence (2026-12-07, master d20ea619): phase0_check also flags druid_restoration list 146.81 (-3.7% off the Healing bench 152.51) and shaman_restoration 145.74 (-3.1% off 150.39); the bench tgz (a1409d3ca, 12-05) predates the new lists (made 12-07), so it is likely just stale, not yet a list error. Recheck after the next bench refresh.
- new evidence (2026-12-07, master aae89c250): paladin_holy re-ranked (list 145.37, sim 6ccf655471ee); phase0_check still -2.4% off the bench 148.94, same stale-tgz pattern; recheck after the bench refresh.
- new evidence (2026-12-07, master 86100bc47): priest_holy re-ranked (list 150.64, sim f68f1d4f9cd5) and phase0_check now flags it -4.0% off the bench 156.90; druid -3.7%, shaman -3.1%, paladin -2.4%; all against the same pre-list bench tgz, recheck after its refresh. Priest requests equal the sets.
- new evidence (2026-12-07, work tree on 15b2f29f, uncommitted publish run 20261207-15b2f29): with the refreshed heal.tgz every healer list sits within 1% of the bench and phase0_check flags none: priest_holy 150.64 vs 150.85, priest_discipline 134.24 vs 134.06, paladin_holy 145.37 vs 145.04, druid_restoration 146.81 vs 145.81 (-0.7%), shaman_restoration 145.74 vs 145.46. Resolves when that publish lands on master.
- proposed fix: score the final set with the full carry at -heal-seed 101 and at healbench's seed; if healscore's linear estimate (docs/healing_sim.md, The rotopt objective) is what's off, re-rank the picks that won by less than the gap with the full carry.
- needs: worker fix


## Resolved

### healer_gear-20261207-2: the Holy paladin list wears Theramore Mantle (Alliance only) and has no Horde copy, so the Undead race rows wear it
- severity: low (Darkspear Mantle 272107, the Horde twin, has the same stats, so no number moves; the race rows name an item Undead can't get)
- affects: paladin_holy race rows Undead (tank and raid), `ui/holy_paladin/gear_sets/`
- found: 2026-12-07, work tree on 15b2f29f
- evidence: item_pool 271957 `faction: Alliance` (Theramore rep), in the set since 072a8688; no `level60_phase0_paladin_holy_horde.gear.json`, so tools/dps_report/heal/races.jsonl's Undead paladin rows have no factionSet. round notes phase0_tankheal_paladin_holy.md:97 ("no pick is a faction reward") predates the pick. db.json: 271957 and 272107 both 24 Sta, 12 SP, 25 healing, 553 armor.
- proposed fix: write the `_horde` copy with Darkspear Mantle in the shoulder (GEAR_ONLY, no re-rank needed).
- needs: worker fix
- resolved: 2026-12-08, 46034d83d (_horde copy with Darkspear Mantle 272107)


### healer_gear-20261207-1: the Restoration shaman (Horde) list keeps the Enhancement chest while its Alliance copy picked the Restoration one
- severity: low (about +0.3 points of 145.7, estimated from the round notes; may move the tank shaman level with the druid, 1.3224 vs 1.3256)
- affects: shaman_restoration (gear set, both requests), and step 5: the Alliance copy differs in a slot that holds no faction reward
- found: 2026-12-07, work tree on 15b2f29f
- evidence: set chest Chain of The Five Thunders 227024 (16 Str, 17 Sta, 17 Int, 18 SP; was pinned for Enhancement until 5db4926 `pinFor: ["enh"]`); `_alliance` chest Tunic of The Five Thunders 227016 (16 Sta, 16 Int, 15 Spi, 12 SP, 25 healing) since 69abf5b5 (+0.46, 144.35 -> 144.81). Horde shortlist ranks Tunic first (0.8) above Chain (0.6); round notes gear_rerank_shaman_1206.md:180 list Tunic +0.3 as an unconfirmed near-miss for Horde. Not measured here (no healbench binary; a build would compete with the running report build).
- proposed fix: RANK_ONLY chest for the Horde list (or take Tunic), copy into both requests, refresh the score.
- needs: worker fix
- resolved: 2026-12-08, a557c7f2e (set and both requests wear Tunic of The Five Thunders 227016; score 146.05)


### healer_gear-20271127-2: The Restoration druid list wears Medallion of the Dawn (22659), an Armaments of Battle reward ruled out of Forever
- severity: medium (neck slot of the only landed druid list and both druid requests; carry effect unmeasured)
- affects: druid_restoration (ui/restoration_druid/gear_sets/level60_phase0_druid_restoration.gear.json, tools/healbench/req/druid_restoration.json and _raid.json, bis json)
- found: 2026-11-27, master 5ab589d85
- evidence: python3 tools/audit/gear/phase0_check.py: "druid_restoration neck: Medallion of the Dawn (22659) is out: Quest: Epic Armaments of Battle - Friend of the Dawn, not in Forever (user, Nov 26)". The list (126.55, made 2026-11-26 on 11d2cc9c9b1b) was ranked before 6bd2d60a2 removed these rewards from the Holy paladin and Resto shaman sets; the druid set was not redone.
- new evidence (2026-12-06, master fec6eefac0): still open after the 12-04 re-rank (list score now 151.7); 22659 is in the gear set and both requests (grep -c 22659).
- proposed fix: re-rank the neck without 22659 (as done for paladin and shaman), copy the set into the two requests, refresh the score.
- needs: worker fix
- resolved: 2026-12-07, 1478d1f80 (master d20ea619; 22659 absent from the druid set and both requests)

### healer_gear-20261206-1: The Restoration druid and Restoration shaman lists wear Watcher's Signet of Brilliance (275977), which the pool now excludes
- severity: medium (finger slot of two lists, four requests and the shaman Alliance copy; carry effect unmeasured)
- affects: druid_restoration, shaman_restoration (gear sets, tools/healbench/req/{druid,shaman}_restoration{,_raid}.json, shaman alliance set)
- found: 2026-12-06, master 6069ef8bead9
- evidence: python3 tools/audit/gear/phase0_check.py: "275977 is excluded from the pool: Not in Phase 0 (user, 2026-12-06): no Watchers rings yet". grep -l 275977 hits both gear sets, the shaman alliance set and the four requests. Priest, paladin and Disc lists do not wear it.
- proposed fix: re-rank the finger slot without 275977 for both specs (with the 22659 neck fix for the druid), copy the sets into the requests, refresh scores.
- needs: worker fix
- resolved: 2026-12-07, 1478d1f80 and 9b910ab67 (master d20ea619; 275977 absent from both gear sets, the shaman Alliance set and the four requests)

### healer_gear-20271127-1: The Holy paladin and Restoration shaman requests still wear Armaments of Battle rewards that 6bd2d60a2 took out of the lists
- severity: medium (the requests the healbench and the race sims run are not the lists the report names; paladin_holy list score fell 123.91 to 122.89 in the re-rank)
- affects: paladin_holy (tools/healbench/req/paladin_holy.json and _raid.json), shaman_restoration (shaman_restoration.json and _raid.json)
- found: 2026-11-27, master 34994816e7
- evidence: python3 tools/audit/gear/phase0_check.py says both requests do not wear their gear sets. Commit 6bd2d60a2 (Armaments of Battle quests not in Forever) changed the sets: Holy paladin slot items 22689 (enchant 1505) -> 14140 (1503), 22678 -> 11832, 11832 -> 272438; Resto shaman 22681 -> 16058 (Alliance copy also 20717 -> 18527). The four requests still carry 22689, 22678, 22681 (ids from the removed quests' rewards, e.g. 22681 Feralheart Wrists is the 2269xx/226815 family in the db). Compared per slot with /tmp/audit-work/hg_cmp.py.
- proposed fix: copy each gear set into its two requests (the step the worker did in 7371cc06e / f9808629a), then rerun the healer bench and refresh the lists' reported carry.
- needs: worker fix
- resolved: 2026-11-27, d74a53261 (requests wear the lists; verified master 5ab589d85: all 9 requests equal their gear sets, none synthetic)

### healer_gear-20261112-1: all five healer presets waste the spell-damage elixir and food; Greater Cleric's Elixir and Sage's Tea heal
- severity: high (+1.0 to +2.0% damage carried on 8 of the 15 priest, paladin, shaman and druid cells measured, 0 on the rest)
- affects: Restoration druid, Restoration shaman, Holy paladin, Holy priest, Discipline priest (consumes in ui/*/presets.ts DefaultConsumes and tools/healbench/req/*.json)
- found: 2026-11-12, master 55cd92b09
- evidence: the presets carry Greater Arcane Elixir (spellPowerBuff) and Lobster Stew; sim/core/consumes.go:917 and :648 add stats.SpellDamage, which Spell.HealingPower (sim/core/spell_result.go:303) does not read (SpellPower + HealingPower only). Removing the Arcane Elixir changes nothing (carry identical, all five, chromaggus). Greater Cleric's Elixir (healingPowerBuff, +40 healing, consumes.go:949) and Sage's Tea (+44 healing, consumes.go:670) are in the sim and the UI (consumables.ts:443, :1049) and unused. Healbench -role tank -carry, 2000 iterations, paired seeds, base vs swap (Cleric's in place of Arcane, Sage's Tea in place of Lobster Stew): chromaggus carry druid 1.051 to 1.047, shaman 0.965 to 0.977 (+1.2%), paladin 0.915 to 0.929 (+1.4%), Holy priest 0.953 to 0.970 (+1.7%), Discipline 0.873 to 0.893 (+2.0%); golemagg druid 1.953 to 1.988 (+1.8%), shaman 1.916 to 1.950 (+1.8%), paladin +0.6%, Holy +1.1%, Disc +0.1%; onyxia shaman +1.6%, the rest within noise (about 0.01 carry). Files: AUDIT_WORK/healer_gear/sweep2.txt, sweep.py. Recipes: Greater Cleric's needs Alchemy 195 and a faction vendor (forever_wowhead_recipes.json id 250369), Sage's Tea recipe (249884, skill 250) lists no source in the cached page, so its obtainability is unverified. Whether the Cleric's elixir shares a slot with Mageblood or Sages in game is not modelled (no slot limit in the sim); the swap uses the Arcane Elixir's slot only.
- proposed fix: healingPowerBuff GreaterClericsElixir and drop spellPowerBuff in the five presets and healbench requests; food FoodSagesTea if its recipe is obtainable at launch (otherwise the best obtainable healing food); then re-run the healer bench.
- fixed: 2026-11-12, branch worktree-agent-a696a06ffd8dd9952. All 9 requests and the 4 UI presets take Greater Cleric's Elixir (healingPowerBuff) in place of the Greater Arcane Elixir; the sim gives each stat its own elixir slot and the client has no battle / guardian categories, so it stacks with Mageblood, Greater Intellect and Sages. Sage's Tea is out: its recipe (249884, and Sunny and Triage Tea's) still lists no source on Wowhead's Forever page (checked 2026-11-12); Prehistoric Pulled Raptor the same. Food by each preset's objective (mean carry of the 7 files in its role, tank 1,000 iterations seed 101, against no food, which is what Lobster Stew heals): druid Wicked Smoothie +0.24% (raid +0.50%), the rest Runn Tum Tuber Surprise (Holy +0.44%, Discipline +0.29%, shaman and paladin within 0.05% of the others). Kreeg's Stout Beatdown -0.30% to +0.17%, not taken. Whole requests before / after (1,000, seed 101, with -2 and -3): tank druid 1.237 / 1.242, shaman 1.248 / 1.257, paladin 1.149 / 1.152, Holy 1.263 / 1.278, Discipline 1.261 / 1.272; raid druid 1.419 / 1.414, shaman 1.389 / 1.392, paladin 1.394 / 1.400, Holy 1.440 / 1.440; ranks unchanged. docs/healing_sim.md, Consumables.

### healer_gear-20261112-2: Brilliant Wizard Oil heals more than Brilliant Mana Oil on the fights with spare mana
- severity: medium (+0.5 to +2.5% carry on golemagg and onyxia for shaman, Holy, Discipline; mana-starved chromaggus 0 to +1%; within noise on some cells)
- affects: all five healer presets (mainHandImbue BrilliantManaOil)
- found: 2026-11-12, master 55cd92b09
- evidence: Forever's wizard oils add healing equal to their spell power (consumes.go addForeverOilHealing; Brilliant 36 spell power + 36 healing + 1% crit = 72 healing) against Brilliant Mana Oil's 30 healing + 15 MP5. Healbench tank carry, 2000 iterations, swap vs swapBW: golemagg druid +0.4%, shaman 0, paladin +1.7%, Holy +0.9%, Disc +2.0%; onyxia druid +0.7%, shaman +0.8%, paladin 0, Holy +0.9%, Disc -0.3%; chromaggus druid +1.0%, shaman -0.3%, paladin +0.1%, Holy 0, Disc -0.9%. Mixed and near the noise (about 0.01 carry); not a clear win per cell, positive on average (+0.5%).
- proposed fix: re-measure with more seeds and the raid role before changing; if it holds, BrilliantWizardOil.
- fixed: 2026-11-12, branch worktree-agent-a696a06ffd8dd9952. Neither: both Brilliant oils are out under rule 8a, their formulas (20756, 20757) sold only by Rin'wosho, the Zandalar vendor, as the Mageblood Potion (added to the consumables pass's Out list). Among the legal oils, Wizard Oil (24 spell power + 24 healing) against Lesser Mana Oil (20 healing + 10 MP5), paired, tank 2,000 and raid 1,000 iterations, seeds 101 / 202, the Lesser Mana Oil's change in mean carry: druid tank -0.15% / -0.17%, raid 0.00% / -0.23%; shaman -0.37% / -0.40%, -0.31% / -0.28%; paladin tank -0.35% / -0.17%, raid +0.34% / +0.40%; Holy tank +0.15% / +0.10%, raid +0.05% / -0.18%; Discipline -0.18% / -0.15%. So Wizard Oil everywhere but the paladin raid and Holy tank presets, which take the Lesser Mana Oil (the UI gives those builds their own consumables). For the record, Brilliant Wizard against Brilliant Mana Oil was +0.3% to +1.7% except the Holy raid preset (-0.4%).

### healer_gear-20261112-3: Flask of Distilled Wisdom beats Supreme Power for the priests on mana-limited fights
- severity: medium (Holy +5.8%, Discipline +8.7% carry on Chromaggus; -0.5 to -2.4% on Onyxia and Golemagg)
- affects: Holy priest, Discipline priest (druid, shaman, paladin lose 0.3 to 3% with it everywhere except shaman Chromaggus +0.8%)
- found: 2026-11-12, master 55cd92b09
- evidence: Flask of Distilled Wisdom (+2000 mana, consumes.go:62) against Supreme Power (+150 spell power). Healbench tank carry, 2000 iterations, swapDW vs swap: Chromaggus (115 s, priests end with 830 and 406 mana, Holy out of mana in the 128 s) Holy 0.970 to 1.035, Discipline 0.893 to 0.971; Golemagg Holy 2.006 to 1.977, Disc 1.995 to 1.964; Onyxia Holy 1.378 to 1.382, Disc 1.363 to 1.342. The flask is one per preset while the best depends on the fight length, so a ruling is needed on how presets pick (per boss, or the mean over the seven bosses and both roles, not measured here: the raid role is slow on the shared machine).
- proposed fix: bench every boss and both roles with each flask and pick by the mean carry, as the objective for a healer preset; record the answer for the priests.
- fixed: 2026-11-12, branch worktree-agent-a696a06ffd8dd9952. Each preset takes the flask that scores best on its own objective, the mean carry of the 7 files in its role: Supreme Power for all 9. Distilled Wisdom's change, screen (tank 1,000, raid 500, seed 101): druid -0.15% / -0.29%, shaman -2.36% / +0.12%, paladin -1.39% / -1.21%, Holy -1.12% / -0.45%, Discipline -0.50%; the close ones again on the final consumables, seeds 101 / 202: druid tank -0.46% / -0.49%, raid -0.08% / -0.40%; shaman raid -0.50% / -0.58%; Holy raid -0.09% / -0.55%; Discipline -0.56% / -0.52%. Per fight it wins Chromaggus for both priests in the tank role (+0.075 carry) and Broodlord for Discipline (+0.02), and loses Golemagg and Magmadar by 0.04 to 0.07. No ruling needed.

# Online Phase 1 BiS lists

Made 2027-01-01 by `docs/online_bis` gathering. Item ids, names and links only, no guide text. `phase1.json` holds every set (one per source, set and spec key, ids from our db, best first, finger and trinket hold their two picks first). `diff.json` has the per-slot comparison with our Phase 1 lists. Sets marked `excludedFromStats` (pre-raid, older than 2026-12-16, partial or Classic-looking) stay in the file but are not counted below.

Wowhead Forever class guides (`wowhead.com/forever/guide/classes/<class>/<spec>/bis-gear`, 28 pages, first table per slot, dateModified 2026-12-16 to 2026-12-31) are included. Not usable: Icy Veins (has Forever pages under `/wow-forever/` but answers 403 to every client we tried) and LepreStore (boost shop, its guides copy third-party lists). Wowsims has presets for mage, rogue, warlock and warrior (DPS and Protection) only, and its `p1_*` warrior sets use Classic ids.

Item ids follow the page (its own id or link). Without an id the name is matched with the class filter, Forever copies before Classic ones, and the higher item level for crafted versus raid twins (noted as "version assumed" in the set notes). Classic ids with a Forever copy of the same item (Virtuous, Darkmantle, Sorcerer and other tier sets) are replaced by it, Totem of the Storm (23199) is Totem of the Maelstrom (272432, renamed in client build 1.60.1.71139), another class's twin (Royal Seal of Eldre'Thalas) becomes the set's class one, ids on our deny list (unreleased Classic PvP leftovers) are dropped, and faction twins follow the set's faction (sets that list both keep the Horde item). The comparison with our lists is by item id.

## Sources

| Source | Sets | Dates | Note |
|---|---|---|---|
| foreverwow.gg | 33 (0 flagged) | 2027-01-01 to 2027-01-01 | 32 pages, e.g. https://foreverwow.gg/druidbalance/ |
| wowhead.com/forever | 30 (2 flagged) | 2026-12-16 to 2026-12-31 | 28 pages, e.g. https://www.wowhead.com/forever/guide/classes/druid/balance/bis-gear |
| wowtbc.gg | 28 (0 flagged) | no date | 28 pages, e.g. https://wowtbc.gg/warcraftforever/bis-list/affliction-warlock/ |
| wowforeverbislist.com | 27 (0 flagged) | 2026-12-30 to 2026-12-30 | 21 pages, e.g. https://wowforeverbislist.com/raidp1/druid/balance/ |
| foreverchanges.pro | 27 (0 flagged) | no date | 22 pages, e.g. https://foreverchanges.pro/bis/level-60/druid/balance-raid |
| forever.bisbeard.com | 23 (0 flagged) | 2026-12-31 to 2026-12-31 | 14 pages, e.g. https://forever.bisbeard.com/guides/druid-phase-1-bis |
| mythicsim.com | 21 (1 flagged) | 2026-12-30 to 2026-12-30 (sim date; engine commit note 2027-01-01) | 21 pages, e.g. https://mythicsim.com/wow-forever/bis/affliction-warlock |
| lootguard.de | 21 (5 flagged) | 2026-12-13 to 2026-12-16 | 21 pages, e.g. https://www.lootguard.de/en/forever/bis/druid/balance |
| sixtysim.com | 20 (1 flagged) | 2026-12-25 to 2026-12-25 | 18 pages, e.g. https://sixtysim.com/guides/druid/feral-tank/gear/ |
| wowsims/forever | 17 (0 flagged) | 2027-01-01 to 2027-01-01 | 17 pages, e.g. https://github.com/wowsims/forever/blob/master/ui/specs/mage/dps/gear_sets/raidArcane.gear.json |
| kovarel.com | 15 (0 flagged) | 2026-12-31 to 2026-12-31 | 15 pages, e.g. https://kovarel.com/wow-forever/bis/druid/balance |
| mmonster.co | 15 (15 flagged) | 2026-12-11 to 2026-12-11 (mmonster), 2026-12-21 (wow.gg) | 5 pages, e.g. https://mmonster.co/wow-forever/guides/hunter/bis |
| wowforever.be | 13 (0 flagged) | 2026-12-24 to 2026-12-29 (page header date, no update stamp) | 11 pages, e.g. https://wowforever.be/bis/forever/p1/druid-balance/ |
| classicwowforever.com | 13 (0 flagged) | 2026-12-23 to 2026-12-28 | 13 pages, e.g. https://classicwowforever.com/bis-list/affliction-warlock/p1/ |
| skycoach.gg | 11 (0 flagged) | 2026-12-30 to 2026-12-30 | https://skycoach.gg/blog/wow-forever/articles/phase-1-bis-gear-guide |
| warcrafttavern.com | 10 (0 flagged) | no date | 2 pages, e.g. https://www.warcrafttavern.com/forever/guides/mage-tier-1-bis/ |
| zockify.com | 7 (1 flagged) | 2026-12-26 to 2026-12-26 | 7 pages, e.g. https://www.zockify.com/forever/druid/balance/ |
| talentsforever.com | 6 (0 flagged) | 2026-12-23 to 2026-12-23 (checked) | 4 pages, e.g. https://talentsforever.com/bis/arms-warrior |
| timesaver.gg | 5 (5 flagged) | 2026-12-28 to 2026-12-28 | 5 pages, e.g. https://timesaver.gg/tools/wow-forever/bis/druid/balance |
| method.gg | 4 (1 flagged) | 2026-12-13 to 2026-12-23 | 4 pages, e.g. https://www.method.gg/wow-forever/class-guides/balance-druid/bis-gear-and-stats |
| wowforeverbis.com | 4 (1 flagged) | 2026-12-23 to 2026-12-30 | 4 pages, e.g. https://wowforeverbis.com/bis/paladin/protection/ |
| wow.gg | 4 (2 flagged) | 2026-12-21 to 2026-12-21 | 4 pages, e.g. https://wow.gg/guides/wow-forever-discipline-priest |
| krazplayswow.com | 4 (0 flagged) | 2026-12-29 to 2026-12-29 | https://krazplayswow.com/bis/rogue/ |
| cfnboost.com | 3 (0 flagged) | no date | https://cfnboost.com/tools/wow-forever-bis-list/mage |
| wowforeverbuilds.com | 2 (2 flagged) | 2026-12-03 (last checked) to 2026-12-03 (last checked) | 2 pages, e.g. https://wowforeverbuilds.com/bis/elemental-shaman |
| wowsod.pro | 2 (0 flagged) | 2026-12-17 to 2026-12-17 | https://wowsod.pro/wow-forever/bis/warrior |
| kingboost.net | 2 (0 flagged) | 2026-12-30 to 2026-12-30 | https://kingboost.net/blog/wow-forever/wow-forever-warrior-bis-gear-guide/ |
| conquestcapped.com | 2 (1 flagged) | 2026-12-28 to 2026-12-28 | 2 pages, e.g. https://conquestcapped.com/guides/wow-forever/wow-forever-elemental-shaman-bis/ |
| wowforeverdb.net | 2 (0 flagged) | 2026-12-28 (reviewed) to 2026-12-28 (reviewed) | https://wowforeverdb.net/en/guides/priest-bis |
| theforeverera.com | 2 (0 flagged) | 2026-12-30 to 2026-12-30 | 2 pages, e.g. https://theforeverera.com/en/bis/priest/ |
| youtube | 2 (2 flagged) | 2026-11-21 to 2026-12-24 | 2 pages, e.g. https://www.youtube.com/watch?v=G_q02phNJR4 |
| expcarry.com | 1 (0 flagged) | 2026-12-28 to 2026-12-28 | https://expcarry.com/wow-forever-raid-bis |
| expcarry | 1 (0 flagged) | 2026-12-28 to 2026-12-28 | https://expcarry.com/wow-forever-raid-bis |
| wowcalc.net | 1 (0 flagged) | no date | https://wowcalc.net/en/forever/wiki/best-in-slot/priest/shadow |
| wow forever bis list | 1 (0 flagged) | 2026-12-30 to 2026-12-30 | https://wowforeverbislist.com/raidp1/druid/feral-dps/ |
| bisplanner.app | 1 (0 flagged) | 2027-01-01 to 2027-01-01 | https://bisplanner.app/bis/priest/holy/ |
| wowalmanac.com | 1 (1 flagged) | 2026-12-01 to 2026-12-01 | https://wowalmanac.com/en/guides/classes-paladin-protection-bis-gear/ |
| swingtimer.com | 1 (0 flagged) | 2026-12-28 to 2026-12-28 | https://swingtimer.com/bis/protection-paladin/ |
| rankedboost.com | 1 (1 flagged) | 2026-12-31 (data stamp) to 2026-12-31 (data stamp) | https://rankedboost.com/world-of-warcraft/forever/bis-list/druid/restoration/ |
| simplifiedforever.gg | 1 (1 flagged) | 2026-12-28 (game version 1.60.1.71619) to 2026-12-28 (game version 1.60.1.71619) | https://simplifiedforever.gg/guides/shaman/enhancement/tank/bis/ |
| the forever era | 1 (0 flagged) | 2026-12-30 to 2026-12-30 | https://theforeverera.com/en/bis/warlock/ |
| foreverlog.quest | 1 (1 flagged) | 2026-11-17 (snapshot check date) to 2026-11-17 (snapshot check date) | https://foreverlog.quest/bis/ |

foreverchanges.pro/foreverwow/wowtbc pages show no own date (foreverwow.gg: 2027-01-01, ForeverChanges data through the 2026-12-22 hotfix, wowtbc.gg none).

## Specs

| Spec | Online sets | Independent | Our list |
|---|---|---|---|
| affliction | 14 (+2 flagged) | 5 | level60_phase1_affliction.bis.json |
| arms | 13 (+1 flagged) | 11 | level60_phase1_arms.bis.json |
| balance | 14 (+1 flagged) | 11 | level60_phase1_balance.bis.json, level60_phase1_balance_horde.bis.json |
| demonology | 11 (+1 flagged) | 7 | level60_phase1_demonology.bis.json |
| destruction | 11 (+1 flagged) | 7 | level60_phase1_destruction.bis.json |
| druid_bear_balanced | 13 (+0 flagged) | 11 | level60_phase1_druid_bear_balanced.bis.json, level60_phase1_druid_bear_balanced_horde.bis.json |
| druid_bear_max_threat | 1 (+0 flagged) | 1 | level60_phase1_druid_bear_max_threat.bis.json, level60_phase1_druid_bear_max_threat_horde.bis.json |
| druid_restoration | 10 (+3 flagged) | 10 | none yet (diff pending) |
| ele | 10 (+2 flagged) | 5 | level60_phase1_ele.bis.json |
| enh | 8 (+3 flagged) | 8 | level60_phase1.bis.json |
| feral | 10 (+1 flagged) | 7 | level60_phase1_feral.bis.json, level60_phase1_feral_horde.bis.json |
| fury | 5 (+0 flagged) | 5 | level60_phase1_fury.bis.json |
| fury_dw | 14 (+1 flagged) | 12 | level60_phase1_fury_dw.bis.json |
| hunter_bm | 9 (+2 flagged) | 8 | level60_phase1_hunter_bm.bis.json |
| hunter_lw | 1 (+0 flagged) | 1 | level60_phase1_hunter_lw.bis.json |
| hunter_mm | 7 (+1 flagged) | 6 | level60_phase1_hunter_mm.bis.json |
| hunter_sv | 8 (+1 flagged) | 7 | level60_phase1_hunter_sv.bis.json |
| mage_arcane | 14 (+1 flagged) | 7 | level60_phase1_mage_arcane.bis.json |
| mage_fire | 14 (+1 flagged) | 10 | level60_phase1_mage_fire.bis.json |
| mage_frost | 13 (+1 flagged) | 10 | level60_phase1_mage_frost.bis.json |
| mage_frostfire | 4 (+0 flagged) | 4 | level60_phase1_mage_frostfire.bis.json |
| paladin_holy | 10 (+1 flagged) | 9 | level60_phase1_paladin_holy.bis.json |
| paladin_protection_balanced | 11 (+3 flagged) | 11 | level60_phase1_paladin_protection_balanced.bis.json |
| paladin_protection_max_threat | 1 (+0 flagged) | 1 | level60_phase1_paladin_protection_max_threat.bis.json |
| priest_discipline | 13 (+1 flagged) | 11 | level60_phase1_priest_discipline.bis.json |
| priest_holy | 14 (+0 flagged) | 13 | level60_phase1_priest_holy.bis.json |
| ret | 10 (+4 flagged) | 8 | level60_phase1_ret.bis.json |
| rogue_assassination | 14 (+1 flagged) | 13 | level60_phase1_rogue_assassination.bis.json |
| rogue_combat_daggers | 6 (+0 flagged) | 6 | level60_phase1_rogue_combat_daggers.bis.json |
| rogue_combat_swords | 14 (+1 flagged) | 12 | level60_phase1_rogue_combat_swords.bis.json |
| rogue_seal_fate_daggers | 1 (+0 flagged) | 1 | level60_phase1_rogue_seal_fate_daggers.bis.json |
| rogue_seal_fate_swords | 1 (+0 flagged) | 1 | level60_phase1_rogue_seal_fate_swords.bis.json |
| rogue_subtlety | 11 (+1 flagged) | 10 | level60_phase1_rogue_subtlety.bis.json |
| shadow | 11 (+2 flagged) | 5 | level60_phase1_shadow.bis.json |
| shaman_restoration | 9 (+1 flagged) | 9 | level60_phase1_shaman_restoration.bis.json |
| shaman_warden_balanced | 0 (+1 flagged) | 0 | level60_phase1_shaman_warden_balanced.bis.json, level60_phase1_shaman_warden_balanced_alliance.bis.json |
| smite | 1 (+0 flagged) | 1 | level60_phase1_smite.bis.json |
| warrior_protection_balanced | 10 (+3 flagged) | 8 | level60_phase1_warrior_protection_balanced.bis.json |
| warrior_protection_max_survival | 0 (+1 flagged) | 0 | level60_phase1_warrior_protection_max_survival.bis.json |
| warrior_protection_max_threat | 2 (+0 flagged) | 2 | level60_phase1_warrior_protection_max_threat.bis.json |

Independent counts merge copies: sets of one site, and sets whose picks match another site in all but one slot.

## Slots where most sites pick differently from us

One table per spec. Shown when the most picked online item is not one of our picks and at least 2 independent sets pick it. "Ours" is our pick, "loss" is what the online item costs in our list (blank when we never ranked it, see the last section).

### affliction

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| waist | Knowledge of the Timbermaw | Belt of the Archmage (18405) | 4/5 | 1.29 |
| mainhand | Eventide Blade | Soulrip Staff (278229) | 3/5 | 23.96 |

### arms

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Lionheart Helm | Thaloruun, Crown of the Wild King (278488) | 9/11 | 14.03 |
| back | Omenfur Pelt | Eskhandar's Pelt (18204) | 6/11 | 0 |
| wrist | Armplates of Dominion | Destructive Bindings (278948) | 6/11 | 0.52 |
| legs | Titanic Leggings | Mortal King Legguards (278486) | 10/11 | 18.7 |
| feet | Direclaw Greaves | Greaves of Glory (273947) | 4/11 | 2.53 |
| mainhand | Destiny | Temerabor, Greatsword of Reckoning (278478) | 6/11 | 3.34 |

### balance

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| hands | Gloves of Distant Self | Songwood Grasps (278941) | 9/11 |  |
| waist | Wildkeeper's Cord | Belt of the Archmage (18405) | 6/11 | 0.47 |
| mainhand | The Tangleclaw | Soulrip Staff (278229) | 8/11 | 20.02 |
| ranged | Idol of the Wild Court | Swarming Idol (272430) | 7/11 | 3.48 |

### demonology

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Crown of the Hollow Queen | Demonheart Skullcap (280887) | 4/7 | 3.85 |
| chest | Robe of Withered Boughs | Demonheart Robes (280883) | 4/7 | 4.55 |
| wrist | Bracers of the Unmade King | Black Court Bindings (279047) | 5/7 |  |
| waist | Knowledge of the Timbermaw | Belt of the Archmage (18405) | 6/7 | 6.97 |
| finger | Warden's Signet of Brilliance, Signet of Darkhallow | Band of the Bound Wyrm (278395) | 6/7 | 7.08 |
| mainhand | Eventide Blade | Soulrip Staff (278229) | 4/7 | 19.92 |

### destruction

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Crown of the Hollow Queen | Demonheart Skullcap (280887) | 2/7 | 3.59 |
| back | Decayer's Drape | Astral Veil (278539) | 4/7 | 0 |
| wrist | Bracers of the Unmade King | Black Court Bindings (279047) | 5/7 |  |
| waist | Knowledge of the Timbermaw | Belt of the Archmage (18405) | 6/7 | 5.37 |

### druid_bear_balanced

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Grovekeeper Headdress | Thaloruun, Crown of the Wild King (278488) | 6/11 | 15.85 |
| neck | Hunter's Trophy | Gorget of Remorse (278475) | 6/11 | 3.56 |
| shoulder | Grovekeeper Spaulders | Doomwarden Spaulders (278987) | 4/11 |  |
| back | Regent's Veil | Cloak of the Verdant Conclave (278446) | 8/11 | 3.75 |
| wrist | Nightwarden Bindings | Astral Bindings (278300) | 8/11 | 3.06 |
| hands | Grovekeeper Gauntlets | Talons of the Iron Raven (279503) | 5/11 | 9 |
| legs | Nightsaber Leggings | Greatbear Legguards (278958) | 3/11 | 2.58 |
| feet | Grovekeeper Treads | Ashleaf Treads (278409) | 5/11 | 5.52 |
| trinket | Chained Essence of Eranikus, Darkmoon Card: Heroism | Seed of Eternity (278208) | 5/11 | 3.11 |
| ranged | Enraged Idol | Idol of Brutality (23198) | 4/11 | 1.61 |

### ele

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Deepburn Mantle | Skyhowl Spaulder (278959) | 2/5 | 1.64 |
| waist | Starcaller Cord | Wildkeeper's Cord (278204) | 3/5 | 7.3 |
| mainhand | The Tangleclaw | Bandalar's Grasp (278209) | 3/5 | 5.88 |
| offhand | Ancient Cornerstone Grimoire | Crystalline Rampart (278658) | 2/5 | 18.47 |
| ranged | Totem of Thunder | Totem of the Maelstrom (272432) | 4/5 |  |

### enh

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Spiritcaller Spaulders | Spiritcaller Spaulders (273934) | 4/8 | 4.07 |
| back | Eskhandar's Pelt | Astral Veil (278539) | 5/8 | 0 |
| hands | Spiritcaller Grips | Talons of the Iron Raven (279503) | 2/8 |  |
| feet | Spiritcaller Treads | Spiritcaller Treads (273935) | 4/8 | 3.32 |
| ranged | Totem of Rage | Totem of the Maelstrom (272432) | 6/8 | 0.98 |

### feral

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Theramore Pauldrons, Darkspear Pauldrons | Twin Fang Mantle (278660) | 3/7 | 4.18 |
| back | Phantom Commander Cloak | Cloak of the Unerring (278412) | 5/7 | 3.13 |
| chest | Timbermaw Tunic | Vest of the Lightless Sky (278509) | 5/7 | 1.36 |

### fury

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Lionheart Helm | Thaloruun, Crown of the Wild King (278488) | 4/5 | 19.85 |
| shoulder | Shoulders of Glory | Pauldrons of Shattered Summits (278915) | 4/5 |  |
| back | Cloak of the Unerring | Eskhandar's Pelt (18204) | 4/5 | 0.97 |
| chest | Warplate of Burden | Vest of the Lightless Sky (278509) | 3/5 | 9.55 |
| wrist | Bracers of Royal Authority | Destructive Bindings (278948) | 3/5 |  |
| hands | Grips of Fading Life | Great-Horn Gauntlets (278537) | 2/5 | 8.25 |
| legs | Titanic Leggings | Mortal King Legguards (278486) | 4/5 | 23.05 |
| finger | Band of Fallen Ambition, Band of the Better Half | Ring of Last Light (278311) | 5/5 | 4.74 |
| trinket | Blackhand's Breadth, Heart of Wyrmthalak | Hand of Justice (11815) | 3/5 | 2.7 |
| mainhand | Wyr'raendor, the Rotcleaver | Deathbringer (17068) | 2/5 |  |
| offhand |  | Quel'Shalla, the Perfect Darkness (276786) | 3/5 |  |
| ranged | Bloodseeker | Crystalstring Hornbow (278666) | 4/5 | 4.65 |

### fury_dw

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Shoulders of Glory | Pauldrons of Shattered Summits (278915) | 8/12 |  |
| back | Eskhandar's Pelt | Cloak of the Unerring (278412) | 7/12 | 2.74 |
| wrist | Nightwarden Bindings | Destructive Bindings (278948) | 5/12 |  |
| hands | Grips of Fading Life | Great-Horn Gauntlets (278537) | 6/12 | 2.57 |
| legs | Titanic Leggings | Mortal King Legguards (278486) | 7/12 | 10.1 |
| feet | Greaves of Glory | Greaves of Glory (273947) | 6/12 | 2.05 |
| offhand | Sacred Glade Talwar | Quel'Shalla, the Perfect Darkness (276786) | 5/12 |  |

### hunter_bm

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Wildstalker's Spaulders | Wildstalker's Spaulders (273902) | 4/8 | 4.17 |
| back | Eskhandar's Pelt | Omenfur Pelt (278962) | 6/8 | -2.1 |
| wrist | Nightwarden Bindings | Kindred Bands (278499) | 4/8 | 0 |
| hands | Wildstalker's Gauntlets | Longwatch Handguards (278205) | 4/8 | 5.26 |
| feet | Wildstalker's Greaves | Wildstalker's Greaves (273903) | 4/8 | 14.47 |
| finger | Don Julio's Band, Gloomrunner's Ring | Band of Fallen Ambition (280212) | 6/8 | 0 |

### hunter_mm

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Black Dragonscale Helm | Crown of the Crescent Hunt (278302) | 3/6 | 9.9 |
| shoulder | Wildstalker's Spaulders | Wildstalker's Spaulders (273902) | 3/6 | 3.51 |
| back | Phantom Commander Cloak | Omenfur Pelt (278962) | 3/6 | 6.19 |
| feet | Wildstalker's Greaves | Wildstalker's Greaves (273903) | 3/6 | 12.07 |
| finger | Don Julio's Band, Band of Fallen Ambition | Loop of Lingering Echoes (278433) | 5/6 | 0 |

### hunter_sv

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Thaloruun, Crown of the Wild King | Wildstalker's Helm (280898) | 3/7 | 17.61 |
| back | Eskhandar's Pelt | Phantom Commander Cloak (278259) | 3/7 | 3.01 |
| chest | Wildstalker's Breastplate | Scarletfang Vest (278935) | 3/7 | 5.51 |
| legs | Wildstalker's Legguards | Leggings of Borrowed Flesh (278436) | 6/7 | 0.11 |
| mainhand | Deathbringer | Strataspike (278614) | 4/7 | 80 |
| ranged | Crystalstring Hornbow | Buriza-Do Kyanon (278957) | 4/7 |  |

### mage_arcane

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Tempestwing Circlet | Manaflare Crown (280455) | 5/7 | 3.75 |
| shoulder | Manaflare Mantle | Deepburn Mantle (278946) | 2/7 | 19.94 |
| back | Astral Veil | Decayer's Drape (278270) | 3/7 | 0 |
| hands | Manaflare Gloves | Gloves of Distant Self (278971) | 3/7 | 18.77 |
| waist | Knowledge of the Timbermaw | Belt of the Archmage (18405) | 5/7 | 10.4 |
| legs | Manaflare Pants | Moonscribe Trousers (278520) | 5/7 | 20.59 |
| ranged | Ritssyn's Wand of Bad Mojo | Wand of Forgotten Wails (278226) | 7/7 | 13.25 |

### mage_fire

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Manaflare Mantle | Deepburn Mantle (278946) | 4/10 | 7.19 |
| chest | Robe of the Archmage | Manaflare Robes (280450) | 7/10 | 15.45 |
| waist | Knowledge of the Timbermaw | Belt of the Archmage (18405) | 9/10 | 12.14 |
| legs | Manaflare Pants | Wildweave Pants (278389) | 4/10 | 16.82 |
| mainhand | Eventide Blade | Soulrip Staff (278229) | 4/10 | 7.65 |
| ranged | Ritssyn's Wand of Bad Mojo | Wand of Forgotten Wails (278226) | 10/10 | 14.67 |

### mage_frost

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| neck | King's Covenant | Shockseed Amulet (278546) | 5/10 | 0.6 |
| chest | Manaflare Robes | Robe of the Archmage (14152) | 4/10 | 11.29 |
| hands | Gloves of Distant Self | Manaflare Gloves (280451) | 6/10 | 11.66 |
| waist | Knowledge of the Timbermaw | Belt of the Archmage (18405) | 7/10 | 0 |
| legs | Manaflare Pants | Wildweave Pants (278389) | 4/10 | 23.21 |
| mainhand | Eventide Blade | Key to the Kingdom (228166) | 4/10 |  |
| ranged | Ritssyn's Wand of Bad Mojo | Wand of Forgotten Wails (278226) | 10/10 | 1.95 |

### mage_frostfire

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Manaflare Mantle | Manaflare Mantle (273906) | 3/4 | 2.66 |
| waist | Knowledge of the Timbermaw | Belt of the Archmage (18405) | 2/4 | 5.31 |
| legs | Dreadspun Legwraps | Manaflare Pants (273904) | 3/4 | 15.5 |
| trinket | Infernal Lasso, Weakness Analyzer | Prism of Duality (278304) | 2/4 | 5.35 |
| ranged | Ritssyn's Wand of Bad Mojo | Wand of Forgotten Wails (278226) | 3/4 | 6.99 |

### paladin_holy

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Justice Headpiece | Circlet of Preserved Moments (278940) | 4/9 | 2.72 |
| neck | Whisperchain Amulet | Umbrinoth's Heart (278913) | 7/9 | 1.7 |
| shoulder | Justice Epaulets | Spritewing Mantle (278263) | 4/9 | 5.61 |
| back | Cloak of Wild Majesty | Drape of the Black March (278917) | 5/9 | -0.34 |
| chest | Justice Tunic | Gloomhide Chestguard (278422) | 8/9 | 3.99 |
| wrist | Bracers of Unending Watch | Snowdrift Bindings (278321) | 6/9 | 6.54 |
| hands | Justice Gloves | Grips of Tortured Worlds (278923) | 5/9 | 3.06 |
| waist | Girdle of Living Granite | Grovemender's Cinch (278392) | 7/9 | 5.95 |
| legs | Justice Legplates | Chaps of Faded Reverie (278408) | 5/9 | 3.57 |
| finger | Watcher's Signet of Brilliance, Warden's Signet of Brilliance | Astraea's Promise (278498) | 8/9 | -0.26 |
| trinket | Cleansed Vilebranch Icon, Zarla's Snack Pouch | Burst of Knowledge (11832) | 4/9 | 1.87 |
| offhand | Evergreen Shield | Despair's End (278405) | 4/9 | 2.12 |
| ranged | Libram of Infusion | Libram of Economy (272436) | 4/9 | 2.21 |

### paladin_protection_balanced

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| chest | Warden's Resolve | Justice Chestguard (280941) | 6/11 | 3.11 |
| hands | Justice Handguards | Huntmaster's Gauntlets (278277) | 3/11 | 5.04 |
| waist | Primeval Beast Girdle | Rootbound Girdle (278240) | 6/11 | 0 |
| legs | Justice Legguards | Legguards of the Last Stand (278267) | 5/11 | 3.92 |
| mainhand | Blade of Necromancy | Sageblade (22383) | 5/11 |  |
| ranged | Steadfast Libram | Libram of Fervor (23203) | 7/11 |  |

### priest_discipline

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Virtuous Cowl | Circlet of Preserved Moments (278940) | 4/11 | -1.19 |
| neck | Locket of Forbidden Love | Umbrinoth's Heart (278913) | 6/11 |  |
| shoulder | Shroud of the Nathrezim | Pauldrons of Conviction (273926) | 4/11 | -0.43 |
| back | Deep Woodlands Cloak | Shroud of Vitality (278317) | 7/11 | 1.96 |
| chest | Devout Robe | Truefaith Vestments (14154) | 3/11 |  |
| wrist | Runecloth Cuffs | Shackles of Lost Sisters (278505) | 5/11 | 0 |
| hands | Handguards of Conviction | Last Seer's Handwraps (278508) | 4/11 | 1.87 |
| waist | Devout Belt | Belt of Restorative Gales (278272) | 9/11 | 0 |
| legs | Magister's Leggings | Lucid Slumber Leggings (278448) | 5/11 | 1.27 |
| feet | Boots of Conviction | Virtuous Sandals (226952) | 4/11 |  |
| finger | Seal of Rivendare, Dragonslayer's Signet | Astraea's Promise (278498) | 8/11 | 0 |
| trinket | Uther's Strength, Weakness Analyzer | Burst of Knowledge (11832) | 4/11 |  |
| mainhand | Gift of the Elven Magi | Matron's Call (278551) | 6/11 | 0 |
| offhand | Enthralled Sphere | Lei of the Lifegiver (19312) | 4/11 | 0 |
| ranged | Sorrow's Reflection | Torch of Light (279246) | 4/11 |  |

### priest_holy

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Pauldrons of Conviction | Pauldrons of Conviction (273926) | 5/13 | 2.35 |
| chest | Robes of Conviction | Robe of Unseen Whispers (278420) | 4/13 | 5.31 |
| hands | Gloves of Distant Self | Handguards of Conviction (273925) | 5/13 | 2.84 |
| feet | Footwraps of Serenity | Virtuous Sandals (226952) | 4/13 | 1.45 |
| trinket | Royal Seal of Eldre'Thalas, Darkmoon Card: Blue Dragon | Burst of Knowledge (11832) | 6/13 |  |
| ranged | Wand of Pale Light | Torch of Light (279246) | 7/13 | 3.06 |

### ret

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Lionheart Helm | Thaloruun, Crown of the Wild King (278488) | 6/8 | 23.97 |
| shoulder | Mantle of Desire | Pauldrons of Shattered Summits (278915) | 3/8 |  |
| back | Astral Veil | Cloak of the Verdant Conclave (278446) | 4/8 |  |
| chest | Justice Breastplate | Convergence Plate (278500) | 3/8 | 7.48 |
| wrist | Vambraces of Echoing Stone | Destructive Bindings (278948) | 5/8 |  |
| hands | Gloves of Distant Self | Talons of the Iron Raven (279503) | 4/8 | 11.62 |
| waist | Winterhide Cinch | Moonsplitter Cord (278308) | 5/8 | 4.21 |
| feet | Justice Greaves | Direclaw Greaves (278459) | 4/8 | 3.67 |
| mainhand | Abysswalker Greathammer | Wyr'raendor, the Rotcleaver (278217) | 4/8 | 5.89 |
| ranged | Libram of Law | Libram of Fervor (23203) | 4/8 |  |

### rogue_assassination

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| head | Grimstitch Mask | Thaloruun, Crown of the Wild King (278488) | 11/13 | 9.7 |
| shoulder | Grimstitch Spaulders | Grimstitch Spaulders (273930) | 7/13 | 3.45 |
| hands | Grimstitch Gloves | Grimstitch Gloves (273929) | 6/13 | 3.45 |
| legs | Grimstitch Pants | Grimstitch Pants (273928) | 7/13 | 3.81 |
| feet | Stillwater Striders | Grimstitch Boots (273931) | 6/13 | 4.25 |
| mainhand | Edge of Obsession | Secare'alas, Edge of Shattering Skies (278461) | 10/13 | 0.31 |
| offhand | Distracting Dagger | Felstriker (12590) | 7/13 | 3.49 |

### rogue_combat_daggers

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Grimstitch Spaulders | Grimstitch Spaulders (273930) | 2/6 | 3.88 |
| hands | Grimstitch Gloves | Grimstitch Gloves (273929) | 2/6 | 3.88 |
| legs | Grimstitch Pants | Grimstitch Pants (273928) | 3/6 | 4.43 |
| feet | Grimstitch Boots | Grimstitch Boots (273931) | 2/6 | 3.32 |
| mainhand | Edge of Obsession | Premier High Warlord's Razor (272596) | 2/6 |  |
| offhand | Deepscar Knucklebreaker | Rumination (278218) | 3/6 | 16.47 |
| ranged | Crystalstring Hornbow | Wraithfang Knives (278260) | 3/6 | 1.36 |

### rogue_combat_swords

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| neck | Seed of Unreason | Locket of Forbidden Love (279498) | 9/12 | 1.58 |
| shoulder | Grimstitch Spaulders | Grimstitch Spaulders (273930) | 5/12 | 4.25 |
| back | Omenfur Pelt | Eskhandar's Pelt (18204) | 8/12 | 1.12 |
| hands | Grimstitch Gloves | Grimstitch Gloves (273929) | 5/12 | 4.25 |
| legs | Grimstitch Pants | Grimstitch Pants (273928) | 6/12 | 5.31 |
| feet | Grimstitch Boots | Grimstitch Boots (273931) | 5/12 | 4.07 |
| offhand | Yjn'raathma, Sword of the Still Wind | Rumination (278218) | 9/12 | 7.92 |

### rogue_subtlety

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Grimstitch Spaulders | Grimstitch Spaulders (273930) | 6/10 | 3.86 |
| back | Phantom Commander Cloak | Eskhandar's Pelt (18204) | 4/10 | 0.19 |
| hands | Grimstitch Gloves | Grimstitch Gloves (273929) | 5/10 | 3.86 |
| legs | Grimstitch Pants | Grimstitch Pants (273928) | 6/10 | 4.74 |
| feet | Grimstitch Boots | Grimstitch Boots (273931) | 5/10 | 3.4 |
| mainhand | Edge of Obsession | Deathbringer (17068) | 7/10 |  |

### shadow

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| waist | Knowledge of the Timbermaw | Belt of the Archmage (18405) | 3/5 | 0.44 |
| trinket | Chained Essence of Eranikus, Weakness Analyzer | Prism of Duality (278304) | 3/5 | 4.33 |
| mainhand | Astralthorn Dagger | Dream's Divide (279513) | 2/5 | 7.94 |
| offhand | Tome of Shadow Force | Ancient Cornerstone Grimoire (17067) | 2/5 | 3.44 |
| ranged | Ritssyn's Wand of Bad Mojo | Wand of Forgotten Wails (278226) | 5/5 | 20.4 |

### shaman_restoration

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| neck | Whisperchain Amulet | Umbrinoth's Heart (278913) | 6/9 | -3.4 |
| shoulder | Spiritcaller Epaulets | Final Bloom Spaulders (278481) | 6/9 | -0.43 |
| back | Drape of the Black March | Shroud of Vitality (278317) | 5/9 | 0.94 |
| chest | Demonhide Harness | Gloomhide Chestguard (278422) | 8/9 | 0.17 |
| wrist | Dryad's Wrist Bindings | Bracers of Unending Watch (278978) | 2/9 |  |
| legs | Spiritcaller Pants | Chaps of Faded Reverie (278408) | 5/9 | -1.27 |
| feet | Rootbinder's Boots | Footpads of the Sisterhood (278522) | 4/9 | -0.17 |
| finger | Emerald Flame Ring, Warden's Signet of Brilliance | Astraea's Promise (278498) | 7/9 | -0.51 |
| trinket | Second Wind, Linken's Boomerang | Serenity Field (272439) | 4/9 | -1.36 |
| offhand | Rattlecage Buckler | Despair's End (278405) | 3/9 |  |
| ranged | Totem of Sustaining | Tidal Totem (272431) | 2/9 |  |

### warrior_protection_balanced

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Shoulders of Glory | Thundercrest Pauldrons (278297) | 4/8 | 3.63 |
| back | Omenfur Pelt | Regent's Veil (278550) | 4/8 | 1.8 |
| waist | Fallen World Girdle | Shattering Star Girdle (278303) | 6/8 | 4.28 |
| legs | Legplates of Glory | Mortal King Legguards (278486) | 5/8 | 13.41 |
| feet | Greaves of Glory | Sabatons of Glory (280906) | 5/8 | 3.55 |

### warrior_protection_max_threat

| Slot | Ours | Most picked online | Sets | Loss |
|---|---|---|---|---|
| shoulder | Shoulders of Glory | Thundercrest Pauldrons (278297) | 2/2 | 10.07 |
| legs | Legplates of Glory | Mortal King Legguards (278486) | 2/2 | 13.55 |
| offhand | The Immovable Object | Premier High Warlord's Shield Wall (272591) | 2/2 |  |

### druid_restoration

Our Phase 1 list is being ranked, the diff is pending. Its online sets are in `phase1.json`.

## Online picks our lists never ranked

Items some counted online set picks (slot 1, or the two finger and trinket picks) that appear in none of our lists for that spec. "Why" comes from `tools/rotopt/item_pool.json`. Items with an "in pool and eligible" reason are the most useful leads: the sim may never have scored them.

| Item | Id | Specs (independent sets) | Why we never ranked it |
|---|---|---|---|
| Destructive Bindings | 278948 | fury_dw (5), ret (5), rogue_assassination (5), rogue_combat_swords (4), druid_bear_balanced (3), fury (3) ... | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Shard of the Scale | 17064 | priest_discipline (3), shaman_restoration (3), shadow (2), affliction (1), balance (1), demonology (1) ... | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Pauldrons of Shattered Summits | 278915 | fury_dw (8), fury (4), ret (3) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Sageblade | 22383 | paladin_protection_balanced (5), demonology (2), mage_frost (2), destruction (1), mage_arcane (1), mage_fire (1) ... | phase 3 (hand check: Blacksmithing craft, plans from Ysondre and Taer) |
| Mindtap Talisman | 18371 | priest_holy (3), affliction (1), balance (1), demonology (1), destruction (1), hunter_sv (1) ... | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Key to the Kingdom | 228166 | mage_frost (4), mage_fire (3), mage_arcane (2), mage_frostfire (2), balance (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Deathbringer | 17068 | rogue_subtlety (7), fury (2), hunter_mm (1), rogue_assassination (1), rogue_seal_fate_swords (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Black Court Bindings | 279047 | demonology (5), destruction (5), affliction (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Libram of Fervor | 23203 | paladin_protection_balanced (7), ret (4) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Quel'Shalla, the Perfect Darkness | 276786 | fury_dw (5), fury (3), rogue_assassination (1), rogue_combat_daggers (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Burst of Knowledge | 11832 | priest_holy (6), priest_discipline (4) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Songwood Grasps | 278941 | balance (9) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Darkened Apotheosis Signet | 280213 | shaman_restoration (4), priest_discipline (3), mage_arcane (1), mage_fire (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Virtuous Bracers | 226949 | priest_discipline (4), priest_holy (4) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Runed Ring | 862 | affliction (1), balance (1), demonology (1), destruction (1), ele (1), mage_frost (1) ... | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Dragonslayer's Javelin | 228165 | fury_dw (2), arms (1), fury (1), rogue_assassination (1), rogue_combat_swords (1), rogue_subtlety (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Bark of the Scale | 278476 | affliction (1), balance (1), demonology (1), destruction (1), ele (1), shadow (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Cleansed Vilebranch Medallion | 270275 | druid_bear_balanced (1), fury_dw (1), hunter_bm (1), rogue_assassination (1), rogue_subtlety (1), warrior_protection_balanced (1) | faction: Alliance only |
| Robes of Insight | 940 | priest_discipline (2), priest_holy (2), paladin_holy (1), shaman_restoration (1) | in db, no pool row (ilvl 47, reqLevel 42, db phase 1): below the pool floor or not a level 60 item |
| Umbrinoth's Heart | 278913 | priest_discipline (6) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Truefaith Vestments | 14154 | priest_discipline (3), priest_holy (3) | profession: Tailoring to make (binds on pickup) |
| Votive Ring | 278519 | shaman_restoration (5), shadow (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Doomwarden Spaulders | 278987 | druid_bear_balanced (4), druid_bear_max_threat (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Vigilance Charm | 18370 | druid_bear_balanced (1), druid_bear_max_threat (1), paladin_protection_balanced (1), paladin_protection_max_threat (1), warrior_protection_balanced (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Prism of Duality | 278304 | paladin_holy (1), paladin_protection_balanced (1), priest_discipline (1), priest_holy (1), shaman_restoration (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Second Wind | 11819 | priest_holy (5) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Premier High Warlord's Razor | 272596 | rogue_assassination (2), rogue_combat_daggers (2), rogue_subtlety (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Despair's End | 278405 | shaman_restoration (3), demonology (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Glimmering Mithril Insignia | 10418 | druid_bear_balanced (4) | class-locked: Warrior/Paladin/Rogue; profession: Blacksmithing to wear |
| Idol of the Ursine Twins | 279251 | druid_bear_balanced (4) | doubtful source |
| Totem of the Maelstrom | 272432 | ele (4) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Arcanite Dragonling | 16022 | feral (1), hunter_bm (1), mage_frostfire (1), ret (1) | profession: Engineering to wear |
| Buriza-Do Kyanon | 278957 | hunter_sv (4) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Sayaadstep Sandals | 278556 | paladin_holy (2), priest_discipline (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Dreadbound Sabatons | 278974 | paladin_protection_balanced (3), paladin_protection_max_threat (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Virtuous Robe | 226945 | priest_discipline (2), priest_holy (2) | in db, no pool row (ilvl 60, reqLevel None, db phase 1): below the pool floor or not a level 60 item |
| Virtuous Sandals | 226952 | priest_discipline (4) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Taldramir, the Whispering Wood | 266153 | shaman_restoration (2), priest_discipline (1), priest_holy (1) | phase 2 (legendary from Molten Core) |
| Torch of Light | 279246 | priest_discipline (4) | doubtful source |
| Cloak of the Verdant Conclave | 278446 | ret (4) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Magni's Will | 12548 | arms (1), fury (1), fury_dw (1) | faction: Alliance only |
| Premier High Warlord's Greatsword | 272604 | arms (3) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Blackthorne Boots | 278501 | destruction (2), mage_frostfire (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Premier Warlord's Dragonhide Helmet | 272515 | druid_bear_balanced (3) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Ramstein's Lightning Bolts | 13515 | fury_dw (1), rogue_assassination (1), rogue_combat_swords (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Darklash Girdle | 278951 | hunter_bm (1), hunter_mm (1), hunter_sv (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Blood Guard's Silk Walkers | 227110 | mage_arcane (1), mage_fire (1), mage_frost (1) | in db, no pool row (ilvl 66, reqLevel 60, db phase 1): below the pool floor or not a level 60 item |
| Stagspeaker Sash | 279491 | priest_discipline (2), paladin_holy (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Adaptive Combat Assistant | 272437 | paladin_protection_balanced (2), ret (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Shockseed Amulet | 278546 | priest_discipline (1), priest_holy (1), shaman_restoration (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Serenity Field | 272439 | priest_discipline (3) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Jeweled Amulet of Cainwyn | 1443 | priest_holy (3) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Lieutenant Commander's Leather Shoulders | 227054 | rogue_combat_daggers (1), rogue_combat_swords (1), rogue_subtlety (1) | in db, no pool row (ilvl 71, reqLevel 60, db phase 1): below the pool floor or not a level 60 item |
| Premier High Warlord's Shield Wall | 272591 | warrior_protection_max_threat (2), warrior_protection_balanced (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Mooncrusher Handguards | 278924 | druid_bear_balanced (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Loop of Lingering Echoes | 278433 | druid_bear_balanced (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Ragged John's Neverending Cup | 15873 | druid_bear_balanced (1), paladin_protection_balanced (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Deceit | 228162 | druid_bear_balanced (1), warrior_protection_balanced (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Mark of Urs'endris | 263435 | druid_bear_balanced (1), druid_bear_max_threat (1) | in db, no pool row (ilvl 10, reqLevel None, db phase 1): below the pool floor or not a level 60 item |
| Cleansed Vilebranch Icon | 270276 | ele (1), paladin_protection_balanced (1) | faction: Alliance only |
| Talons of the Iron Raven | 279503 | enh (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Deepscar Knucklebreaker | 278555 | enh (1), fury (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Idol of the Dream | 220606 | feral (2) | profession: Enchanting to make (binds on pickup) |
| Armplates of Dominion | 278685 | fury_dw (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Premier High Warlord's Recurve | 272594 | hunter_bm (2) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Featherstorm Longbow | 278219 | hunter_sv (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Crystalheart Skullcap | 278914 | paladin_holy (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Legion Commander Mantle | 278922 | paladin_holy (1), priest_holy (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Kilt of Eternal Devotion | 278967 | paladin_holy (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Royal Seal of Eldre'Thalas | 18472 | paladin_holy (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Libram of the Wild Sky | 278278 | paladin_holy (1), paladin_protection_balanced (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Fallen World Girdle | 278926 | paladin_protection_balanced (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| The Lion Horn of Stormwind | 14557 | paladin_protection_balanced (1), warrior_protection_balanced (1) | doubtful source |
| Force Reactive Disk | 18168 | paladin_protection_balanced (1), warrior_protection_balanced (1) | phase 2 (hand check: Engineering 300 · schematic (18291) drops from M); profession: Engineering to wear |
| Tooth of Gnarr | 13141 | priest_discipline (1), shaman_restoration (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Cloak of Wild Majesty | 280205 | priest_discipline (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Specterskin Bracers | 278434 | priest_discipline (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Moonstep Slippers | 278306 | priest_discipline (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Bonecreeper Stylus | 13938 | priest_discipline (1), priest_holy (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Penelope's Rose | 15805 | priest_holy (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Bracers of Unending Watch | 278978 | shaman_restoration (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Premier High Warlord's Battle Mace | 272681 | shaman_restoration (2) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Tidal Totem | 272431 | shaman_restoration (2) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Earthshaker Sabatons | 278961 | arms (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Vaelorian's Clutches | 278264 | balance (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Premier General's Dragonhide Epaulets | 272516 | druid_bear_balanced (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Premier Warlord's Dragonhide Hauberk | 272514 | druid_bear_balanced (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Lava Belt | 19149 | druid_bear_balanced (1) | phase 2 (craft that needs a Molten Core material) |
| Premier General's Dragonhide Leggings | 272517 | druid_bear_balanced (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Ring of Protection | 15855 | druid_bear_balanced (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Right Tusk of Umbrinoth | 280573 | druid_bear_max_threat (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Gloomrunner's Ring | 278426 | feral (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Dreadmire Hatchet | 278227 | fury (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Rootbound Girdle | 278240 | fury_dw (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Greatbear Legguards | 278958 | fury_dw (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Temerabor, Greatsword of Reckoning | 278478 | fury_dw (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Left Tusk of Umbrinoth | 278990 | hunter_bm (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Tearfall Bracers | 13409 | mage_arcane (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Fire Ruby | 20036 | mage_fire (1) | phase 3 (Classic phase 3 content) |
| Arcane Crystal Pendant | 20037 | mage_frost (1) | phase 3 (Classic phase 3 content) |
| Last Seer's Handwraps | 278508 | mage_frost (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Eye of Orgrimmar | 12545 | mage_frost (1) | faction: Horde only |
| Defiance Waistcord | 278986 | mage_frostfire (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Rothide Handguards | 278430 | paladin_holy (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Lei of the Lifegiver | 19312 | paladin_holy (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Pit Lord Pauldrons | 278613 | paladin_protection_balanced (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Premier Warlord's Scaled Chestplate | 274238 | paladin_protection_balanced (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Sentinel's Lamellar Legguards | 237814 | paladin_protection_balanced (1) | in db, no pool row (ilvl 78, reqLevel 60, db phase 1): below the pool floor or not a level 60 item |
| Premier Knight-Champion's Chevalier Boots | 272781 | paladin_protection_balanced (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Don Julio's Band | 19325 | paladin_protection_balanced (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Signet of Darkhallow | 278981 | paladin_protection_balanced (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Talisman of Ascendance | 22678 | paladin_protection_balanced (1) | excluded: Quest: Epic Armaments of Battle - Friend of the Dawn · not in Forever: Quartermaster Miranda Breechlock has no |
| Tenets of the Silver Hand | 249397 | paladin_protection_balanced (1) | in db, no pool row (ilvl 25, reqLevel 20, db phase 1): below the pool floor or not a level 60 item |
| Libram of Divinity | 23201 | paladin_protection_balanced (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Rosewine Circle | 13178 | priest_discipline (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Ancient Cornerstone Grimoire | 17067 | priest_discipline (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Premier Grand Marshal's Tome of Restoration | 278157 | priest_holy (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Drape of the Black March | 278917 | ret (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Worldbreaker Belt | 278989 | ret (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Blade of Hanna | 2801 | ret (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Darkmantle Cap | 226829 | rogue_assassination (1) | in db, no pool row (ilvl 60, reqLevel 58, db phase 1): below the pool floor or not a level 60 item |
| Stormwraith's Talon | 278220 | rogue_assassination (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Premier Grand Marshal's Dirk | 272843 | rogue_combat_daggers (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Virtuous Gown | 226960 | shadow (1) | in db, no pool row (ilvl 60, reqLevel None, db phase 1): below the pool floor or not a level 60 item |
| Theramore Handwraps | 271945 | shadow (1) | faction: Alliance only |
| Blade of Eternal Darkness | 17780 | shadow (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Premier High Warlord's Spellblade | 272683 | shadow (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Snowdrift Bindings | 278321 | shaman_restoration (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Starfall Leggings | 278309 | shaman_restoration (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Jewel of the Guard Captain | 270225 | shaman_restoration (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Dormant Heart of the Mountain | 249473 | shaman_restoration (1) | profession: Enchanting to make (binds on pickup) |
| Polished Driftwood Icon | 249398 | shaman_restoration (1) | in db, no pool row (ilvl 25, reqLevel 20, db phase 1): below the pool floor or not a level 60 item |
| Totem of Elders | 278963 | shaman_restoration (1) | in pool and eligible but ranked nowhere in our list (we keep about 25 per slot) |
| Dryad's Wrist Bindings | 19597 | smite (1) | in db, no pool row (ilvl 45, reqLevel 40, db phase 2): below the pool floor or not a level 60 item |
| Legwraps of Gathering Flame | 278970 | smite (1) | doubtful source |
| Premier Warlord's Mortarplate Headpiece | 272507 | warrior_protection_balanced (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Premier Champion's Mortarplate Gauntlets | 272513 | warrior_protection_balanced (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |
| Premier High Warlord's Blade | 272452 | warrior_protection_balanced (1) | excluded: PvP rank gear: a separate honor grind, left out as before (open: does ruling 2 let it in?) |

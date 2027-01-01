# Shortlist: shaman_warden_balanced

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `40d5dae30fe78e23f79f`, in 13m7s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.0% (above 8% hit), Defense 351.0 (below 440 Defense), miss+dodge+parry+block 55.6% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 355.0 (below 440 Defense), miss+dodge+parry+block 54.8% (below uncrushable).

Weights per point (the six largest):

- current: Crit 5.9090, Expertise 5.8551, Parry 4.9786, MeleeHaste 4.3938, Dodge 3.9532, Block -2.1738
- below 8% hit: Hit 14.0554, Expertise 7.9618, Crit 6.7095, MeleeHaste 6.5708, Parry 5.8515, Dodge 5.3814
- above 8% hit: Crit 5.9090, Expertise 5.8551, Parry 4.9786, MeleeHaste 4.3938, Dodge 3.9532, Block -2.1738
- below 440 Defense: Parry 4.9372, Dodge 4.6681, Crit 4.5155, MeleeHaste 4.0992, Expertise 3.8695, SpellPenetration 0.8519
- above 440 Defense: MeleeHaste 3.8830, Crit 3.7466, Parry 3.5445, Dodge 2.8708, Expertise 2.6585, Block -1.5845
- below uncrushable: Dodge 10.8860, Parry 10.6057, Expertise 5.4207, Crit 5.1977, Block 4.1925, MeleeHaste 4.1916
- above uncrushable: Parry 6.8582, Dodge 5.6623, Crit 5.2100, MeleeHaste 3.7149, Expertise 3.0197, SpellPenetration 0.5978

## head (39 of 1923 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 32.6 |  |  |  | 32.6 | 62.0 | 32.6 | 49.1 | 34.8 | 42.5 | 34.3 | top |  |
| 2 | Starsong Circlet (278457) | 25.2 |  |  |  | 25.2 | 54.7 | 25.2 | 28.9 | 27.3 | 22.8 | 22.8 | top |  |
| 3 | Spiritcaller Headdress (280963) | 32.1 |  |  | 0.7 | 32.8 | 51.0 | 32.8 | 36.7 | 33.5 | 28.0 | 27.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 4 | Mask of the Unforgiven (13404) | 17.6 |  |  |  | 17.6 | 50.8 | 17.6 | 19.6 | 17.4 | 20.6 | 16.5 | top |  |
| 5 | Thaloruun, Crown of the Wild King (278488) | 39.7 |  |  |  | 39.7 | 50.0 | 39.7 | 45.5 | 34.4 | 44.9 | 37.4 | top, current |  |
| 6 | Helm of the Murkwatch (278417) | 28.4 |  |  |  | 28.4 | 49.9 | 28.4 | 31.6 | 29.9 | 23.9 | 23.9 | top |  |
| 7 | Mask of Festering Madness (278237) | 23.8 |  |  |  | 23.8 | 49.4 | 23.8 | 37.6 | 26.5 | 33.6 | 26.8 | top |  |
| 8 | Spiritcaller Crown (280957) | 38.0 |  |  | 2.8 | 40.6 | 46.6 | 40.6 | 41.6 | 38.4 | 35.5 | 33.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Howling Peak Helm (279515) | 32.1 |  |  |  | 32.1 | 42.4 | 32.1 | 46.5 | 33.8 | 39.8 | 32.8 | top |  |
| 10 | Roostkeeper's Visage (278273) | 33.1 |  |  |  | 33.1 | 43.8 | 33.1 | 37.8 | 34.2 | 40.0 | 30.6 | top |  |
| 11 | Outlaw's Collar (279253) | 33.5 |  |  |  | 33.5 | 43.0 | 33.5 | 43.3 | 34.5 | 38.8 | 34.0 | top |  |
| 12 | Helm of Narv (2245) | 31.6 |  |  |  | 31.6 | 39.7 | 31.6 | 42.5 | 34.9 | 35.1 | 30.8 | top, guide |  |
| 13 | Mask of the Dreadmother (278936) | 28.9 |  |  |  | 28.9 | 40.2 | 28.9 | 40.8 | 33.2 | 41.9 | 31.6 | top |  |
| 14 | Helmet of Ten Storms (16947) | 35.0 |  |  |  | 35.0 | 40.6 | 35.0 | 38.3 | 34.3 | 30.0 | 29.6 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Beaststalker's Cap (16677) | 27.1 |  |  | 2.0 | 29.1 | 37.4 | 29.1 | 40.4 | 31.1 | 34.1 | 29.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Black Dragonscale Helm (252605) | 31.3 |  |  |  | 31.3 | 40.1 | 31.3 | 40.4 | 27.8 | 36.5 | 30.6 | top |  |
| 17 | Dinofrill Casque (280019) | 31.4 |  |  |  | 31.4 | 39.0 | 31.4 | 40.0 | 31.7 | 34.1 | 29.9 | top, guide |  |
| 18 | Face of The Five Thunders (227021) | 33.1 |  |  | 1.6 | 34.7 | 39.5 | 34.7 | 35.8 | 32.8 | 30.1 | 30.1 | top |  |
| 19 | Crown of the Hollow Queen (278615) | 21.1 |  |  |  | 21.1 | 39.2 | 21.1 | 24.1 | 23.2 | 19.4 | 19.8 | top |  |
| 20 | Coif of The Five Thunders (227002) | 32.3 |  |  | 1.6 | 33.9 | 38.6 | 33.9 | 35.5 | 31.6 | 29.4 | 29.1 | top |  |
| 21 | Backwood Helm (18421) | 29.4 |  |  |  | 29.4 | 37.3 | 29.4 | 38.3 | 28.2 | 33.5 | 28.5 | top, guide |  |
| 22 | Phantomspeaker Mask (278450) | 32.9 |  |  |  | 32.9 | 38.2 | 32.9 | 34.6 | 31.4 | 27.6 | 27.6 | top |  |
| 24 | Savage Gladiator Helm (11729) | 25.6 |  |  | 3.0 | 28.6 | 34.5 | 28.6 | 36.4 | 31.0 | 30.1 | 27.1 | top, guide |  |
| 25 | Warbear Helm (252485) | 27.0 |  |  |  | 27.0 | 34.2 | 27.0 | 35.9 | 30.9 | 30.6 | 27.4 | top |  |
| 27 | Crown of Tyranny (13359) | 30.8 |  |  |  | 30.8 | 34.7 | 30.8 | 31.8 | 29.9 | 25.9 | 26.1 | top |  |
| 29 | Crown of The Five Thunders (227013) | 28.4 |  |  | 1.6 | 29.9 | 34.4 | 29.9 | 31.2 | 28.4 | 25.4 | 25.2 | top |  |
| 32 | Shadowcraft Cap (16707) | 20.4 |  |  | 2.0 | 22.4 | 29.6 | 22.4 | 33.0 | 25.1 | 29.1 | 24.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shapeshifter's Helm (270117) | 19.4 |  |  |  | 19.4 | 29.2 | 19.4 | 31.1 | 21.9 | 32.2 | 22.8 | top |  |
| 38 | Moon Guard Warhelm (278524) | 28.8 |  |  |  | 28.8 | 32.1 | 28.8 | 30.2 | 28.0 | 24.2 | 24.1 | top |  |
| 42 | Dreamcaller's Visage (278206) | 27.1 |  |  |  | 27.1 | 31.8 | 27.1 | 30.9 | 29.4 | 22.6 | 22.8 | top |  |
| 43 | Spiritcaller Helmet (280951) | 26.7 |  |  | 0.3 | 27.1 | 31.4 | 27.1 | 30.4 | 27.9 | 22.3 | 22.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Coif of Elements (16667) | 23.8 |  |  | 2.0 | 25.8 | 29.6 | 25.8 | 28.1 | 25.8 | 22.2 | 22.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Defias Enforcer's Mask (287019) | 21.3 |  |  |  | 21.3 | 25.9 | 21.3 | 21.1 | 19.9 | 18.9 | 16.7 | unvalued: set not in the sim |  |
| 96 | Dreadmist Mask (16698) | 15.4 |  |  | 2.0 | 17.4 | 21.1 | 17.4 | 19.6 | 19.1 | 16.0 | 16.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Wildheart Cowl (16720) | 14.9 |  |  | 3.0 | 17.9 | 20.9 | 17.9 | 19.8 | 18.4 | 16.1 | 16.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Crown (16686) | 14.4 |  |  | 2.0 | 16.5 | 20.0 | 16.5 | 18.2 | 17.1 | 15.2 | 15.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Crown (16693) | 13.5 |  |  | 2.0 | 15.6 | 18.9 | 15.6 | 17.6 | 16.9 | 14.2 | 14.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Twilight Cultist Cowl (20408) | 2.2 |  |  |  | 2.2 | 2.2 | 2.2 | 2.4 | 1.9 | 1.6 | 1.4 | unvalued: set not in the sim |  |
| 182 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (50 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 8.2 |  |  |  | 8.2 | 34.6 | 8.2 | 14.2 | 10.2 | 13.1 | 10.2 | top |  |
| 2 | Onyxia Tooth Pendant (18404) | 11.3 |  |  |  | 11.3 | 28.6 | 11.3 | 13.6 | 10.6 | 13.3 | 11.8 | top |  |
| 3 | Locket of Forbidden Love (279498) | 21.9 |  |  |  | 21.9 | 28.6 | 21.9 | 22.9 | 17.2 | 24.4 | 19.7 | top, current |  |
| 4 | Skywarden Pendant (278298) | 9.4 |  |  |  | 9.4 | 27.6 | 9.4 | 14.8 | 9.7 | 14.6 | 11.4 | top |  |
| 5 | Horn of Ve'han (275736) | 5.5 |  |  |  | 5.5 | 27.2 | 5.5 | 8.2 | 7.6 | 9.8 | 6.6 | top |  |
| 6 | Gorget of Remorse (278475) | 16.0 |  |  |  | 16.0 | 27.0 | 16.0 | 14.7 | 13.9 | 15.2 | 12.8 | top |  |
| 7 | Oath of Elune (278538) | 14.6 |  |  |  | 14.6 | 20.2 | 14.6 | 18.4 | 16.4 | 25.6 | 17.2 | top |  |
| 8 | Talisman of Evasion (13177) | 8.3 |  |  |  | 8.3 | 14.4 | 8.3 | 14.6 | 8.3 | 24.4 | 13.0 | top, guide |  |
| 9 | Star of Mystaria (12103) | 4.1 |  |  |  | 4.1 | 23.6 | 4.1 | 5.0 | 5.0 | 3.8 | 4.0 | top |  |
| 10 | Great Bear's Mark (278323) | 16.6 |  |  |  | 16.6 | 22.8 | 16.6 | 17.5 | 15.9 | 20.3 | 14.8 | top |  |
| 11 | King's Covenant (278495) | 6.0 |  |  |  | 6.0 | 22.6 | 6.0 | 6.2 | 6.2 | 5.8 | 6.0 | top |  |
| 12 | Nacreous Shell Necklace (22403) | 6.0 |  |  |  | 6.0 | 21.6 | 6.0 | 6.8 | 7.0 | 5.7 | 5.9 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 12.2 |  |  |  | 12.2 | 18.0 | 12.2 | 21.1 | 14.1 | 20.4 | 15.8 | top, guide |  |
| 14 | Everstaring Abomination Eye (284097) | 5.1 |  |  |  | 5.1 | 20.6 | 5.1 | 6.3 | 7.0 | 4.6 | 4.9 | top |  |
| 15 | Beads of Ogre Might (22150) | 5.3 |  |  |  | 5.3 | 20.2 | 5.3 | 5.8 | 6.0 | 5.0 | 5.2 | top |  |
| 16 | Evil Eye Pendant (18381) | 6.9 |  |  |  | 6.9 | 13.7 | 6.9 | 15.7 | 8.4 | 20.1 | 11.4 | top, guide |  |
| 17 | Pendant of Celerity (22340) | 3.1 |  |  |  | 3.1 | 19.6 | 3.1 | 7.4 | 3.5 | 7.5 | 5.0 | top |  |
| 18 | Verek's Collar (11755) | 9.1 |  |  |  | 9.1 | 12.7 | 9.1 | 11.3 | 9.2 | 18.6 | 11.4 | top, guide |  |
| 19 | Shockseed Amulet (278546) | 15.7 |  |  |  | 15.7 | 18.2 | 15.7 | 16.1 | 15.4 | 14.5 | 14.7 | top |  |
| 20 | Prismatic Pendant of Eluding (12048, suffix 1772) | 6.8 |  |  |  | 6.8 | 10.3 | 6.8 | 11.3 | 6.0 | 17.7 | 10.2 | top |  |
| 20 | Prismatic Pendant of the Beast (12048, suffix 990309) | 8.2 |  |  |  | 8.2 | 11.2 | 8.2 | 12.1 | 9.9 | 10.8 | 9.3 | top |  |
| 20 | Prismatic Pendant of the Monkey (12048, suffix 612) | 7.5 |  |  |  | 7.5 | 11.1 | 7.5 | 13.0 | 9.3 | 11.9 | 9.4 | top |  |
| 21 | Eskhandar's Collar (18205) | 13.0 |  |  | 2.0 | 15.1 | 17.2 | 15.1 | 14.6 | 14.2 | 13.8 | 14.2 | top |  |
| 22 | Sentimental Locket (276740) | 2.7 |  |  |  | 2.7 | 17.1 | 2.7 | 3.8 | 3.2 | 3.2 | 3.0 | top |  |
| 23 | Jungle Necklace of Eluding (12046, suffix 1769) | 6.5 |  |  |  | 6.5 | 9.8 | 6.5 | 10.6 | 5.7 | 16.9 | 9.7 | top |  |
| 24 | Whisperchain Amulet (278453) | 13.8 |  |  |  | 13.8 | 16.4 | 13.8 | 14.8 | 14.2 | 13.0 | 13.2 | top |  |
| 25 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 6.2 |  |  |  | 6.2 | 9.2 | 6.2 | 9.8 | 5.3 | 16.1 | 9.2 | top |  |
| 26 | Swamp Pendant of Eluding (12045, suffix 1768) | 6.2 |  |  |  | 6.2 | 9.2 | 6.2 | 9.8 | 5.3 | 16.1 | 9.2 | top |  |
| 27 | Sentinel's Medallion (19538) | 8.7 |  |  |  | 8.7 | 13.3 | 8.7 | 15.9 | 10.7 | 14.9 | 11.4 | top |  |
| 28 | Riptide Pendant (278933) | 13.8 |  |  |  | 13.8 | 15.8 | 13.8 | 13.0 | 12.6 | 12.8 | 13.1 | top |  |
| 29 | Arctic Pendant of Eluding (12044, suffix 1764) | 5.8 |  |  |  | 5.8 | 8.7 | 5.8 | 9.1 | 5.0 | 15.4 | 8.7 | top |  |
| 30 | Medallion of Grand Marshal Morris (13091) | 5.9 |  |  |  | 5.9 | 11.2 | 5.9 | 9.9 | 8.2 | 15.1 | 8.2 | top |  |
| 31 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 5.5 |  |  |  | 5.5 | 8.2 | 5.5 | 8.3 | 4.7 | 14.7 | 8.2 | top |  |
| 32 | Vermilion Necklace of Eluding (12027, suffix 1760) | 5.5 |  |  |  | 5.5 | 8.2 | 5.5 | 8.3 | 4.7 | 14.7 | 8.2 | top |  |
| 33 | Obsidian Pendant of Eluding (12035, suffix 1760) | 5.5 |  |  |  | 5.5 | 8.2 | 5.5 | 8.3 | 4.7 | 14.7 | 8.2 | top |  |
| 34 | Granite Necklace of Eluding (12036, suffix 1760) | 5.5 |  |  |  | 5.5 | 8.2 | 5.5 | 8.3 | 4.7 | 14.7 | 8.2 | top |  |
| 34 | Granite Necklace of the Monkey (12036, suffix 611) | 7.2 |  |  |  | 7.2 | 10.6 | 7.2 | 12.2 | 8.9 | 11.2 | 8.8 | top |  |
| 35 | Artifact Seeker's Pendant (277202) | 10.2 |  |  |  | 10.2 | 13.7 | 10.2 | 14.7 | 12.2 | 13.2 | 11.6 | top |  |
| 39 | Seed of Unreason (278271) | 11.5 |  |  |  | 11.5 | 13.2 | 11.5 | 10.1 | 8.7 | 10.8 | 10.8 | top |  |
| 40 | Sentinel's Medallion (19539) | 7.0 |  |  |  | 7.0 | 10.7 | 7.0 | 12.8 | 8.6 | 11.9 | 9.1 | top |  |
| 41 | Lady Maye's Pendant (14558) | 9.8 |  |  |  | 9.8 | 12.4 | 9.8 | 11.1 | 11.0 | 9.2 | 9.6 | top |  |
| 42 | Sunprism Pendant (20649) | 6.5 |  |  |  | 6.5 | 10.2 | 6.5 | 12.3 | 8.0 | 11.6 | 8.8 | top |  |
| 43 | Emberfury Talisman (12929) | 10.2 |  |  |  | 10.2 | 11.9 | 10.2 | 9.5 | 9.2 | 9.1 | 9.3 | top |  |
| 45 | Umbrinoth's Heart (278913) | 8.9 |  |  |  | 8.9 | 11.3 | 8.9 | 10.4 | 10.7 | 8.4 | 8.8 | top |  |
| 46 | Seal of the Expedition (271917) | 8.0 |  |  |  | 8.0 | 10.2 | 8.0 | 9.5 | 9.9 | 7.4 | 7.8 | top |  |
| 47 | Orb of the Darkmoon (19426) | 8.2 |  |  |  | 8.2 | 9.9 | 8.2 | 9.3 | 10.1 | 7.6 | 8.1 | top |  |
| 49 | Abyssal War Beads (20695) | 8.1 |  |  |  | 8.1 | 9.8 | 8.1 | 9.2 | 9.9 | 7.5 | 7.8 | top |  |
| 50 | Stormpike Soldier's Pendant (19097) | 7.9 |  |  |  | 7.9 | 9.6 | 7.9 | 9.1 | 9.7 | 7.3 | 7.7 | top |  |
| 51 | Mark of Fordring (15411) | 8.7 |  |  |  | 8.7 | 9.6 | 8.7 | 7.0 | 6.1 | 7.9 | 8.0 | top |  |
| 84 | Lei of Lilies (1315) | 3.8 |  |  |  | 3.8 | 5.0 | 3.8 | 4.8 | 5.3 | 3.4 | 3.6 | unvalued: unmodelled use |  |

## shoulder (47 of 1634 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 26.7 |  |  |  | 26.7 | 49.7 | 26.7 | 37.1 | 27.6 | 31.0 | 26.0 | top |  |
| 2 | Pauldrons of the Hollow God (278431) | 23.0 |  |  |  | 23.0 | 47.5 | 23.0 | 25.1 | 22.6 | 19.1 | 18.9 | top |  |
| 3 | Auroral Epaulets (278607) | 11.8 |  |  |  | 11.8 | 42.9 | 11.8 | 12.4 | 11.2 | 10.1 | 10.1 | top |  |
| 4 | Spiritcaller Spaulders (280956) | 34.0 |  |  | 2.8 | 36.8 | 42.5 | 36.8 | 36.7 | 33.1 | 32.0 | 29.2 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 5 | Theramore Epaulets (271956) | 30.1 |  |  |  | 30.1 | 39.0 | 30.1 | 42.0 | 29.1 | 37.6 | 30.6 | top |  |
| 6 | Deepburn Mantle (278946) | 17.9 |  |  |  | 17.9 | 41.6 | 17.9 | 17.6 | 17.1 | 15.7 | 16.0 | top |  |
| 7 | Highlander's Chain Pauldrons (20055) | 27.8 |  |  | 1.9 | 29.6 | 37.9 | 29.6 | 40.8 | 31.1 | 34.5 | 29.4 | top |  |
| 8 | Skullforged Pauldrons (278925) | 27.4 |  |  |  | 27.4 | 35.5 | 27.4 | 38.9 | 27.7 | 33.0 | 27.1 | top |  |
| 9 | Pauldrons of The Five Thunders (227003) | 20.2 |  |  | 1.6 | 21.8 | 38.6 | 21.8 | 23.6 | 21.9 | 18.2 | 18.1 | top |  |
| 10 | Spaulders of Lost Paths (278421) | 17.8 |  |  |  | 17.8 | 37.8 | 17.8 | 26.9 | 19.6 | 23.4 | 18.9 | top |  |
| 11 | Dreamless Sky Epaulets (278441) | 14.8 |  |  |  | 14.8 | 37.6 | 14.8 | 16.4 | 15.9 | 13.3 | 13.7 | top |  |
| 12 | Skyhowl Spaulder (278959) | 21.2 |  |  |  | 21.2 | 37.2 | 21.2 | 23.4 | 19.6 | 18.1 | 17.4 | top |  |
| 13 | Mantle of the Greatstag (278212) | 24.1 |  |  |  | 24.1 | 34.7 | 24.1 | 34.9 | 28.3 | 37.0 | 26.8 | top |  |
| 14 | Savage Gladiator Shoulders (277117) | 17.8 |  |  | 3.0 | 20.7 | 36.9 | 20.7 | 22.5 | 21.4 | 17.6 | 17.5 | top |  |
| 15 | Twin Fang Mantle (278660) | 22.7 |  |  |  | 22.7 | 36.0 | 22.7 | 30.4 | 24.0 | 26.9 | 23.4 | top |  |
| 16 | Spiritcaller Mantle (280962) | 31.0 |  |  | 0.7 | 31.6 | 36.0 | 31.6 | 32.6 | 29.8 | 26.4 | 26.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Highlander's Leather Shoulders (20059) | 24.6 |  |  | 1.9 | 26.4 | 33.0 | 26.4 | 36.0 | 27.8 | 31.1 | 26.4 | top |  |
| 18 | Theramore Pauldrons (271955) | 24.4 |  |  |  | 24.4 | 33.0 | 24.4 | 35.9 | 24.2 | 33.6 | 26.8 | top |  |
| 19 | Highlander's Mail Pauldrons (20056) | 26.9 |  |  | 0.9 | 27.9 | 34.0 | 27.9 | 34.8 | 28.8 | 28.6 | 25.9 | top |  |
| 20 | Truestrike Shoulders (12927) | 11.0 |  |  |  | 11.0 | 33.5 | 11.0 | 12.0 | 11.4 | 9.3 | 9.3 | top |  |
| 21 | Highlander's Lizardhide Shoulders (20060) | 25.1 |  |  | 0.9 | 26.1 | 32.1 | 26.1 | 33.3 | 27.0 | 28.1 | 25.0 | top |  |
| 22 | Spaulders of The Five Thunders (227019) | 26.1 |  |  | 1.6 | 27.7 | 32.4 | 27.7 | 27.4 | 24.2 | 23.9 | 21.4 | top |  |
| 23 | Stratholme Militia Shoulderguard (18742) | 21.0 |  |  |  | 21.0 | 27.9 | 21.0 | 31.9 | 21.7 | 27.6 | 21.8 | top |  |
| 24 | Spiritcaller Mantle (276540) | 27.2 |  |  | 0.7 | 27.9 | 31.6 | 27.9 | 28.6 | 26.0 | 23.3 | 23.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Spiritcaller Spaulders (273934) | 25.4 |  |  | 2.8 | 28.1 | 31.4 | 28.1 | 30.3 | 28.6 | 24.2 | 24.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Bone Golem Shoulders (18686) | 21.6 |  |  |  | 21.6 | 28.2 | 21.6 | 31.3 | 21.9 | 26.8 | 21.7 | top, guide |  |
| 28 | Beaststalker's Mantle (16679) | 20.9 |  |  | 2.0 | 22.8 | 28.1 | 22.8 | 29.8 | 24.2 | 24.3 | 21.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Demondash Spaulders (18320) | 21.1 |  |  |  | 21.1 | 26.3 | 21.1 | 28.7 | 22.0 | 24.1 | 20.4 | top |  |
| 31 | Gravesilk Mantle (278942) | 24.5 |  |  |  | 24.5 | 28.6 | 24.5 | 27.6 | 25.9 | 20.4 | 20.4 | top |  |
| 32 | Golem Fitted Pauldrons (22212) | 20.8 |  |  |  | 20.8 | 26.4 | 20.8 | 28.5 | 22.4 | 23.4 | 20.0 | top |  |
| 33 | Mantle of Malignant Ascension (279482) | 24.4 |  |  |  | 24.4 | 28.4 | 24.4 | 24.8 | 23.1 | 21.3 | 21.6 | top |  |
| 34 | Theramore Shoulderguards (272957) | 23.9 |  |  |  | 23.9 | 27.9 | 23.9 | 26.3 | 23.8 | 20.1 | 20.0 | top |  |
| 35 | Spiritcaller Epaulets (280944) | 23.8 |  |  | 0.3 | 24.1 | 27.6 | 24.1 | 26.7 | 24.4 | 19.8 | 19.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 36 | Sunken Spaulders (278442) | 23.1 |  |  |  | 23.1 | 27.4 | 23.1 | 23.9 | 22.0 | 20.1 | 20.4 | top |  |
| 37 | Shadowcraft Spaulders (16708) | 14.9 |  |  | 2.0 | 16.9 | 26.1 | 16.9 | 27.4 | 18.4 | 25.0 | 19.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Wyrmtongue Shoulders (13358) | 15.8 |  |  |  | 15.8 | 22.5 | 15.8 | 26.8 | 17.4 | 24.2 | 18.4 | top |  |
| 45 | Diemetradon Scale Spaulders (279903) | 22.8 |  |  |  | 22.8 | 25.9 | 22.8 | 24.4 | 23.1 | 18.8 | 18.9 | top |  |
| 50 | Pauldrons of Elements (16669) | 20.2 |  |  | 2.0 | 22.2 | 25.2 | 22.2 | 24.8 | 22.4 | 19.1 | 18.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Stormshroud Shoulders (15058) | 19.1 |  |  | 0.5 | 19.6 | 23.2 | 19.6 | 20.2 | 17.4 | 24.1 | 18.9 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Spiritcaller Epaulets (273938) | 20.6 |  |  | 0.3 | 20.9 | 24.0 | 20.9 | 23.2 | 21.3 | 17.1 | 17.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 61 | Mantle of The Five Thunders (227011) | 18.4 |  |  | 1.6 | 20.0 | 22.8 | 20.0 | 22.1 | 20.2 | 16.6 | 16.4 | set partner |  |
| 87 | Wildheart Spaulders (16718) | 12.8 |  |  | 3.0 | 15.8 | 18.4 | 15.8 | 17.4 | 16.3 | 14.1 | 14.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Mantle (16701) | 12.8 |  |  | 2.0 | 14.8 | 17.7 | 14.8 | 16.6 | 16.4 | 13.5 | 13.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Defias Enforcer's Shoulderpads (276741) | 15.1 |  |  |  | 15.1 | 17.2 | 15.1 | 15.6 | 14.8 | 13.1 | 13.2 | unvalued: set not in the sim |  |
| 112 | Magister's Mantle (16689) | 10.5 |  |  | 2.0 | 12.5 | 14.9 | 12.5 | 13.7 | 12.8 | 11.5 | 11.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Mantle (16695) | 8.6 |  |  | 2.0 | 10.7 | 12.8 | 10.7 | 11.8 | 10.7 | 9.8 | 9.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Twilight Cultist Mantle (20406) | 2.0 |  |  |  | 2.0 | 2.1 | 2.0 | 2.1 | 1.8 | 1.4 | 1.4 | unvalued: set not in the sim |  |

## back (32 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 11.4 |  |  |  | 11.4 | 35.0 | 11.4 | 20.1 | 13.2 | 18.4 | 14.1 | top |  |
| 2 | Eskhandar's Pelt (18204) | 13.3 |  |  | 2.0 | 15.3 | 31.4 | 15.3 | 14.8 | 14.1 | 13.8 | 13.9 | top |  |
| 3 | Regent's Veil (278550) | 13.1 |  |  |  | 13.1 | 31.3 | 13.1 | 16.2 | 16.1 | 15.6 | 13.1 | top |  |
| 4 | Cloak of the Unerring (278412) | 12.6 |  |  |  | 12.6 | 29.8 | 12.6 | 16.4 | 13.8 | 14.8 | 13.2 | top |  |
| 5 | Astral Veil (278539) | 11.2 |  |  |  | 11.2 | 28.9 | 11.2 | 12.4 | 12.4 | 10.1 | 10.4 | top |  |
| 6 | Shifting Cloak (18511) | 14.2 |  |  |  | 14.2 | 20.6 | 14.2 | 22.9 | 14.7 | 27.8 | 18.4 | top, guide |  |
| 7 | Cloak of the Verdant Conclave (278446) | 19.7 |  |  |  | 19.7 | 27.6 | 19.7 | 19.8 | 16.4 | 24.8 | 16.1 | top, current |  |
| 8 | Decayer's Drape (278270) | 10.9 |  |  |  | 10.9 | 26.4 | 10.9 | 12.9 | 11.8 | 10.2 | 10.1 | top |  |
| 9 | Stalwart Cloak (272415) | 10.0 |  |  |  | 10.0 | 25.6 | 10.0 | 11.4 | 11.3 | 8.2 | 8.2 | top |  |
| 10 | Howler's Furs (272414) | 7.8 |  |  |  | 7.8 | 22.9 | 7.8 | 8.3 | 8.2 | 7.0 | 7.0 | top |  |
| 11 | Arcanoweave Cloak (272411) | 6.0 |  |  |  | 6.0 | 21.1 | 6.0 | 6.4 | 5.9 | 5.5 | 5.5 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 14.7 |  |  |  | 14.7 | 19.6 | 14.7 | 20.6 | 16.1 | 18.6 | 16.1 | top |  |
| 13 | Phantom Commander Cloak (278259) | 10.1 |  |  |  | 10.1 | 15.7 | 10.1 | 19.9 | 10.6 | 19.7 | 13.8 | top |  |
| 14 | Cloak of Wild Majesty (280205) | 14.8 |  |  |  | 14.8 | 19.4 | 14.8 | 16.4 | 15.6 | 13.5 | 13.6 | top |  |
| 15 | Drape of the Black Thorn (278215) | 16.2 |  |  |  | 16.2 | 18.7 | 16.2 | 15.9 | 15.3 | 14.4 | 14.7 | top |  |
| 16 | Shadow Prowler's Cloak (22269) | 10.2 |  |  |  | 10.2 | 15.0 | 10.2 | 17.9 | 11.8 | 16.4 | 12.6 | top |  |
| 17 | Stoneskin Gargoyle Cape (13397) | 13.0 |  |  |  | 13.0 | 16.6 | 13.0 | 17.7 | 14.6 | 15.1 | 13.2 | top, guide |  |
| 18 | Cloak of the Tidemistress (276737) | 8.6 |  |  |  | 8.6 | 17.1 | 8.6 | 9.9 | 9.9 | 7.1 | 7.2 | top |  |
| 19 | Sapphiron Drape (17078) | 14.1 |  |  |  | 14.1 | 16.7 | 14.1 | 14.3 | 14.1 | 12.4 | 12.7 | top |  |
| 20 | Fel Cape (279269) | 14.1 |  |  |  | 14.1 | 16.6 | 14.1 | 14.2 | 13.8 | 12.2 | 12.5 | top |  |
| 21 | Predator's Shroud (287044) | 11.1 |  |  |  | 11.1 | 14.8 | 11.1 | 16.1 | 13.0 | 14.1 | 12.1 | top |  |
| 22 | Cloak of Flames (3475) | 1.8 |  |  |  | 1.8 | 15.8 | 1.8 | 1.9 | 1.5 | 1.2 | 1.1 | top |  |
| 23 | Blisterbane Wrap (12552) | 8.0 |  |  |  | 8.0 | 12.1 | 8.0 | 15.6 | 9.3 | 14.4 | 10.5 | top |  |
| 25 | Redoubt Cloak (18495) | 9.8 |  |  |  | 9.8 | 14.6 | 9.8 | 13.6 | 12.5 | 15.3 | 10.7 | top, guide |  |
| 26 | The Emperor's New Cape (11930) | 10.4 |  |  |  | 10.4 | 14.1 | 10.4 | 15.3 | 12.8 | 12.9 | 11.2 | top, guide |  |
| 27 | Chromatic Cloak (18509) | 13.1 |  |  |  | 13.1 | 15.2 | 13.1 | 14.2 | 13.0 | 12.1 | 11.9 | top |  |
| 28 | Cape of the Black Baron (13340) | 8.4 |  |  |  | 8.4 | 12.2 | 8.4 | 14.8 | 8.4 | 14.6 | 10.7 | top |  |
| 29 | Cloak of the Honor Guard (20073) | 11.2 |  |  |  | 11.2 | 13.9 | 11.2 | 14.2 | 12.2 | 12.6 | 11.4 | top |  |
| 38 | Blackveil Cape (11626) | 7.0 |  |  |  | 7.0 | 10.6 | 7.0 | 13.1 | 7.2 | 12.9 | 9.2 | top |  |
| 40 | Cloak of Earth and Sky (279270) | 10.6 |  |  |  | 10.6 | 12.7 | 10.6 | 12.2 | 12.8 | 9.4 | 9.8 | top |  |
| 41 | Bloodmoon Cloak (12967) | 9.6 |  |  |  | 9.6 | 12.8 | 9.6 | 11.9 | 12.2 | 11.1 | 9.2 | top |  |
| 42 | Phantasmal Cloak (18689) | 11.1 |  |  |  | 11.1 | 12.6 | 11.1 | 12.2 | 11.7 | 9.7 | 9.7 | top |  |

## chest (39 of 2521 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 25.6 |  |  |  | 25.6 | 65.3 | 25.6 | 40.0 | 22.5 | 39.8 | 27.1 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 45.0 |  |  |  | 45.0 | 56.5 | 45.0 | 57.5 | 43.1 | 50.4 | 43.2 | top, current |  |
| 3 | Wildfang Chainmail (278544) | 33.2 |  |  |  | 33.2 | 56.5 | 33.2 | 45.9 | 33.8 | 38.2 | 32.0 | top |  |
| 4 | Ritualforged Breastplate (280210) | 36.3 |  |  |  | 36.3 | 55.0 | 36.3 | 39.2 | 36.3 | 30.8 | 30.6 | top |  |
| 5 | Blightbark Hauberk (278251) | 28.4 |  |  |  | 28.4 | 54.8 | 28.4 | 31.2 | 28.6 | 23.2 | 23.1 | top |  |
| 6 | Tunic of the Restless (278449) | 26.2 |  |  |  | 26.2 | 54.5 | 26.2 | 43.0 | 30.0 | 37.6 | 29.6 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 32.6 |  |  |  | 32.6 | 54.3 | 32.6 | 39.6 | 30.6 | 37.1 | 32.6 | top |  |
| 8 | Furbolg Rib Protector (280084) | 24.1 |  |  |  | 24.1 | 51.9 | 24.1 | 34.6 | 25.2 | 28.9 | 23.6 | top, guide |  |
| 9 | Breastplate of Bloodthirst (12757) | 27.6 |  |  |  | 27.6 | 51.1 | 27.6 | 41.9 | 30.1 | 37.9 | 30.6 | top |  |
| 10 | Spiritcaller Armor (280955) | 42.3 |  |  | 2.8 | 45.0 | 50.4 | 45.0 | 46.5 | 42.3 | 38.6 | 38.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Onyxia Scale Breastplate (15141) | 41.8 |  |  |  | 41.8 | 49.7 | 41.8 | 49.5 | 39.0 | 41.6 | 37.2 | top |  |
| 12 | Dawn Armor (252483) | 24.1 |  |  |  | 24.1 | 48.0 | 24.1 | 38.9 | 22.4 | 37.8 | 28.1 | top |  |
| 13 | Savage Gladiator Chain (11726) | 37.0 |  |  | 3.0 | 40.0 | 47.0 | 40.0 | 46.0 | 37.4 | 40.8 | 37.0 | top, guide |  |
| 14 | Robe of Withered Boughs (278236) | 15.7 |  |  |  | 15.7 | 46.6 | 15.7 | 17.1 | 16.8 | 13.9 | 14.3 | top |  |
| 15 | Dreambound Husk (278429) | 31.3 |  |  |  | 31.3 | 42.8 | 31.3 | 42.8 | 34.2 | 45.6 | 33.9 | top |  |
| 16 | Spiritcaller Embrace (280961) | 39.1 |  |  | 0.7 | 39.8 | 45.1 | 39.8 | 41.6 | 38.0 | 33.0 | 32.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Beaststalker's Tunic (16674) | 30.2 |  |  | 2.0 | 32.2 | 40.5 | 32.2 | 43.6 | 33.0 | 37.1 | 31.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Breastplate of the Drowned Moon (278931) | 38.2 |  |  |  | 38.2 | 43.5 | 38.2 | 38.8 | 34.4 | 32.0 | 31.8 | top |  |
| 19 | Chain of the Dark Elder (278314) | 34.4 |  |  |  | 34.4 | 41.4 | 34.4 | 43.5 | 32.0 | 38.4 | 32.9 | top |  |
| 20 | Chain of The Five Thunders (227024) | 36.5 |  |  | 1.6 | 38.0 | 43.0 | 38.0 | 39.2 | 35.8 | 32.7 | 32.5 | top |  |
| 21 | Ogre Forged Hauberk (18530) | 33.5 |  |  |  | 33.5 | 41.6 | 33.5 | 42.7 | 31.8 | 37.5 | 32.1 | top, guide |  |
| 22 | Shadowcraft Tunic (16721) | 19.3 |  |  | 2.0 | 21.3 | 40.5 | 21.3 | 34.0 | 23.4 | 30.5 | 23.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Scales of the Devourer (282027) | 30.6 |  |  |  | 30.6 | 36.9 | 30.6 | 38.8 | 31.6 | 32.4 | 28.7 | top |  |
| 26 | Spiritcaller Breastplate (280950) | 32.1 |  |  | 0.3 | 32.4 | 37.1 | 32.4 | 36.0 | 32.9 | 26.5 | 26.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Breastplate of the Chosen (13090) | 28.7 |  |  |  | 28.7 | 35.2 | 28.7 | 37.0 | 28.9 | 30.7 | 26.8 | top |  |
| 28 | Tunic of The Five Thunders (227016) | 30.9 |  |  | 1.6 | 32.5 | 37.0 | 32.5 | 33.9 | 30.6 | 27.1 | 26.9 | top |  |
| 29 | Bloodmail Hauberk (14611) | 27.8 |  |  | 3.6 | 31.5 | 36.2 | 31.5 | 34.6 | 30.2 | 34.4 | 28.8 | top |  |
| 30 | Royal Decorated Armor (11820) | 28.2 |  |  |  | 28.2 | 34.4 | 28.2 | 36.2 | 30.3 | 29.1 | 26.1 | top |  |
| 34 | Vest of The Five Thunders (227004) | 29.9 |  |  | 1.6 | 31.5 | 35.8 | 31.5 | 35.5 | 31.2 | 27.1 | 26.5 | top |  |
| 39 | Vest of Elements (16666) | 27.5 |  |  | 2.0 | 29.5 | 33.3 | 29.5 | 32.4 | 29.3 | 25.1 | 24.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Songbird Blouse (13378) | 23.1 |  |  |  | 23.1 | 31.4 | 23.1 | 31.8 | 26.2 | 31.7 | 24.4 | top |  |
| 52 | Defias Enforcer's Chest (287020) | 19.9 |  |  |  | 19.9 | 26.8 | 19.9 | 30.4 | 21.1 | 27.8 | 22.1 | unvalued: set not in the sim |  |
| 82 | Stormshroud Armor (15056) | 21.4 |  |  | 0.5 | 21.9 | 25.2 | 21.9 | 20.2 | 15.8 | 25.9 | 20.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 101 | Dreadmist Robe (16700) | 17.0 |  |  | 2.0 | 19.1 | 22.9 | 19.1 | 22.2 | 21.1 | 17.5 | 17.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Wildheart Vest (16706) | 15.8 |  |  | 3.0 | 18.8 | 22.1 | 18.8 | 21.1 | 19.6 | 16.5 | 16.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Dragonscale Breastplate (8367) | 17.7 |  |  |  | 17.7 | 19.3 | 17.7 | 20.4 | 18.3 | 14.1 | 13.3 | unvalued: unmodelled use |  |
| 122 | Magister's Robes (16688) | 14.3 |  |  | 2.0 | 16.4 | 19.8 | 16.4 | 18.1 | 16.9 | 14.9 | 15.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Robe (16690) | 14.2 |  |  | 2.0 | 16.1 | 19.6 | 16.1 | 18.2 | 17.4 | 14.7 | 14.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 235 | Twilight Cultist Robe (20407) | 2.7 |  |  |  | 2.7 | 2.8 | 2.7 | 2.9 | 2.3 | 1.9 | 1.8 | unvalued: set not in the sim |  |

## wrist (43 of 1494 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 20.2 |  |  |  | 20.2 | 41.1 | 20.2 | 30.1 | 21.4 | 26.0 | 21.1 | top, current |  |
| 2 | Nightwarden Bindings (278977) | 13.2 |  |  |  | 13.2 | 40.0 | 13.2 | 22.4 | 14.9 | 20.3 | 15.6 | top |  |
| 3 | Stillwind's Bindings (278502) | 12.5 |  |  |  | 12.5 | 31.4 | 12.5 | 20.1 | 14.2 | 17.7 | 14.0 | top |  |
| 4 | Slashclaw Bracers (13211) | 10.2 |  |  |  | 10.2 | 27.0 | 10.2 | 14.3 | 10.8 | 11.6 | 9.7 | top, guide |  |
| 5 | Bracers of Unending Watch (278978) | 21.2 |  |  |  | 21.2 | 26.8 | 21.2 | 23.4 | 21.3 | 18.4 | 18.2 | top |  |
| 6 | Astral Bindings (278300) | 19.6 |  |  |  | 19.6 | 26.4 | 19.6 | 21.5 | 19.3 | 23.4 | 17.2 | top |  |
| 7 | Time-Forgotten Bindings (287041) | 10.6 |  |  |  | 10.6 | 26.1 | 10.6 | 12.1 | 11.6 | 8.4 | 8.5 | top |  |
| 8 | Dreamsap Wristguards (278542) | 9.9 |  |  |  | 9.9 | 25.9 | 9.9 | 11.1 | 10.5 | 8.7 | 8.8 | top |  |
| 9 | Blackmist Armguards (12966) | 9.8 |  |  |  | 9.8 | 25.6 | 9.8 | 12.1 | 11.7 | 9.0 | 9.0 | top |  |
| 10 | Vambraces of Echoing Stone (279494) | 21.9 |  |  |  | 21.9 | 24.8 | 21.9 | 21.9 | 19.9 | 18.6 | 18.6 | top |  |
| 11 | Sky-Shorn Bracers (278473) | 16.4 |  |  |  | 16.4 | 21.6 | 16.4 | 23.9 | 16.4 | 20.7 | 16.6 | top |  |
| 12 | Moonwake Bands (278210) | 8.0 |  |  |  | 8.0 | 23.6 | 8.0 | 9.2 | 9.4 | 7.1 | 7.4 | top |  |
| 13 | Forest Stalker's Bracers (19587) | 14.7 |  |  |  | 14.7 | 20.3 | 14.7 | 23.5 | 15.8 | 22.0 | 17.2 | top |  |
| 14 | Snowdrift Bindings (278321) | 19.2 |  |  |  | 19.2 | 22.6 | 19.2 | 20.4 | 18.6 | 16.4 | 16.4 | top |  |
| 15 | Beaststalker's Bindings (16681) | 13.1 |  |  | 2.0 | 15.1 | 19.6 | 15.1 | 22.5 | 16.0 | 19.9 | 16.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bracers of Natural Order (278458) | 19.1 |  |  |  | 19.1 | 21.8 | 19.1 | 20.6 | 19.2 | 16.7 | 16.6 | top |  |
| 17 | Black Court Bindings (279047) | 6.5 |  |  |  | 6.5 | 21.8 | 6.5 | 7.6 | 7.7 | 5.5 | 5.9 | top |  |
| 18 | Bands of the Abyss (278435) | 13.3 |  |  |  | 13.3 | 18.4 | 13.3 | 21.4 | 14.4 | 19.6 | 15.3 | top |  |
| 19 | Bracers of Elsewhere (278943) | 18.6 |  |  |  | 18.6 | 21.1 | 18.6 | 21.4 | 19.1 | 16.4 | 15.9 | top |  |
| 20 | Forest Stalker's Bracers (19589) | 12.8 |  |  |  | 12.8 | 17.8 | 12.8 | 20.7 | 13.8 | 19.4 | 15.1 | top |  |
| 21 | Tranquil Wristguards (279256) | 17.6 |  |  |  | 17.6 | 20.2 | 17.6 | 19.2 | 18.0 | 15.3 | 15.3 | top, guide |  |
| 22 | Shadowcraft Bracers (16710) | 10.0 |  |  | 2.0 | 11.9 | 16.4 | 11.9 | 19.1 | 13.2 | 17.6 | 13.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Bands of The Five Thunders (227017) | 15.3 |  |  | 1.6 | 16.9 | 19.1 | 16.9 | 18.2 | 17.1 | 14.8 | 14.8 | top |  |
| 24 | Rubicund Armguards (11679) | 13.7 |  |  |  | 13.7 | 17.4 | 13.7 | 18.7 | 15.2 | 15.2 | 13.3 | top, guide |  |
| 25 | Bindings of Elements (16671) | 10.3 |  |  | 2.0 | 12.3 | 18.2 | 12.3 | 13.6 | 12.6 | 10.5 | 10.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Marksman Bands (18296) | 12.1 |  |  |  | 12.1 | 15.9 | 12.1 | 18.2 | 12.9 | 15.6 | 12.4 | top |  |
| 27 | Bindings of The Five Thunders (227001) | 14.6 |  |  | 1.6 | 16.1 | 18.2 | 16.1 | 18.1 | 16.2 | 14.2 | 13.9 | top |  |
| 28 | Stormroot Bindings (278213) | 15.8 |  |  |  | 15.8 | 18.1 | 15.8 | 17.3 | 16.2 | 13.3 | 13.3 | top |  |
| 29 | Satyrhide Armbands (270125) | 11.4 |  |  |  | 11.4 | 15.6 | 11.4 | 17.9 | 11.1 | 16.0 | 12.2 | top |  |
| 30 | Blackmaw Bindings (287030) | 11.4 |  |  |  | 11.4 | 15.2 | 11.4 | 17.9 | 11.3 | 16.0 | 12.2 | top |  |
| 31 | Lordly Armguards (13135) | 13.6 |  |  |  | 13.6 | 16.9 | 13.6 | 17.8 | 14.0 | 14.9 | 13.1 | top |  |
| 37 | Windtalker's Wristguards (19582) | 15.1 |  |  |  | 15.1 | 16.9 | 15.1 | 16.1 | 14.7 | 12.8 | 12.8 | top |  |
| 41 | Rootsilk Cuffs (279511) | 14.2 |  |  |  | 14.2 | 16.8 | 14.2 | 15.9 | 15.2 | 12.1 | 12.2 | top |  |
| 42 | Deepfury Bracers (13120) | 9.7 |  |  |  | 9.7 | 13.8 | 9.7 | 16.5 | 10.3 | 15.4 | 11.6 | top |  |
| 43 | Spiritbound Wristguards (278257) | 14.0 |  |  |  | 14.0 | 16.2 | 14.0 | 15.7 | 14.6 | 11.6 | 11.6 | top |  |
| 44 | Bracers of the Unmade King (280208) | 13.5 |  |  |  | 13.5 | 16.2 | 13.5 | 15.8 | 15.2 | 12.6 | 12.7 | top |  |
| 48 | Magistrate's Cuffs (18726) | 10.8 |  |  |  | 10.8 | 15.6 | 10.8 | 14.6 | 13.3 | 16.0 | 11.3 | top |  |
| 51 | Demon Howl Wristguards (18394) | 13.4 |  |  |  | 13.4 | 15.4 | 13.4 | 15.2 | 14.8 | 11.2 | 11.2 | top |  |
| 53 | Bracers of The Five Thunders (227009) | 11.8 |  |  | 1.6 | 13.3 | 15.2 | 13.3 | 14.7 | 13.6 | 11.2 | 11.2 | set partner |  |
| 84 | Dreadmist Bracers (16703) | 8.2 |  |  | 2.0 | 10.2 | 12.3 | 10.2 | 11.5 | 11.4 | 9.4 | 9.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Wildheart Bracers (16714) | 7.2 |  |  | 3.0 | 10.2 | 11.5 | 10.2 | 10.7 | 9.5 | 9.5 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Bindings (16683) | 7.4 |  |  | 2.0 | 9.4 | 11.1 | 9.4 | 10.8 | 9.8 | 8.9 | 8.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Bracers (16697) | 6.2 |  |  | 2.0 | 8.2 | 9.8 | 8.2 | 9.2 | 9.0 | 7.5 | 7.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 1763 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 19.5 |  |  |  | 19.5 | 51.4 | 19.5 | 21.4 | 20.1 | 17.4 | 17.4 | top |  |
| 2 | Legionmaster's Handgrips (278988) | 27.3 |  |  |  | 27.3 | 47.2 | 27.3 | 28.6 | 25.5 | 23.2 | 22.9 | top |  |
| 3 | Gloves of Bitter Service (278464) | 22.8 |  |  |  | 22.8 | 46.5 | 22.8 | 26.0 | 22.4 | 30.1 | 21.2 | top |  |
| 4 | Thunderwake Handguards (278510) | 21.9 |  |  |  | 21.9 | 44.9 | 21.9 | 24.2 | 23.1 | 18.4 | 18.4 | top |  |
| 5 | Spiritcaller Grips (280952) | 24.9 |  |  | 2.8 | 27.6 | 44.8 | 27.6 | 29.4 | 27.4 | 23.9 | 23.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 6 | Talons of the Iron Raven (279503) | 31.2 |  |  |  | 31.2 | 42.8 | 31.2 | 35.0 | 26.6 | 39.7 | 27.4 | top, current |  |
| 7 | Voone's Vice Grips (13963) | 16.6 |  |  |  | 16.6 | 41.6 | 16.6 | 22.1 | 17.9 | 17.7 | 15.3 | top, guide |  |
| 8 | Spiritcaller Gloves (280958) | 21.9 |  |  | 0.7 | 22.6 | 40.0 | 22.6 | 24.9 | 23.1 | 18.8 | 18.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 9 | Skyfury Gauntlets (20133) | 21.9 |  |  |  | 21.9 | 38.6 | 21.9 | 22.1 | 20.3 | 18.1 | 18.1 | top |  |
| 10 | Longwatch Handguards (278205) | 26.1 |  |  |  | 26.1 | 34.5 | 26.1 | 37.1 | 23.4 | 34.6 | 27.4 | top |  |
| 11 | Mourning Handguards (279257) | 25.7 |  |  |  | 25.7 | 33.9 | 25.7 | 37.0 | 27.5 | 31.6 | 26.2 | top, guide |  |
| 12 | Gauntlets of The Five Thunders (227006) | 17.4 |  |  | 1.6 | 18.9 | 35.9 | 18.9 | 20.9 | 19.5 | 16.1 | 16.1 | top |  |
| 13 | Starbreaker Gauntlets (278496) | 31.6 |  |  |  | 31.6 | 35.4 | 31.6 | 31.6 | 28.4 | 27.6 | 27.2 | top |  |
| 14 | Spiritcaller Gloves (276539) | 19.1 |  |  | 0.7 | 19.7 | 35.2 | 19.7 | 21.8 | 20.2 | 16.4 | 16.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Gloves of Stolen Divinity (280209) | 25.2 |  |  |  | 25.2 | 32.9 | 25.2 | 34.4 | 24.6 | 32.5 | 27.0 | top |  |
| 16 | Theramore Gloves (271948) | 21.3 |  |  |  | 21.3 | 29.6 | 21.3 | 34.2 | 23.5 | 31.4 | 24.8 | top |  |
| 17 | Godhunter Grips (278390) | 20.6 |  |  |  | 20.6 | 34.2 | 20.6 | 30.1 | 22.3 | 27.3 | 22.6 | top |  |
| 18 | Gauntlets of Deftness (22410) | 21.6 |  |  |  | 21.6 | 28.2 | 21.6 | 31.8 | 22.2 | 27.1 | 21.8 | top, guide |  |
| 19 | Storm Gauntlets (12632) | 13.7 | 2.5 |  |  | 16.1 | 31.6 | 16.1 | 17.2 | 16.1 | 13.4 | 13.3 | top |  |
| 20 | Gauntlets of Accuracy (18349) | 12.3 |  |  |  | 12.3 | 30.4 | 12.3 | 19.4 | 11.9 | 16.7 | 12.5 | top |  |
| 21 | Soulwake Gauntlets (278438) | 26.0 |  |  |  | 26.0 | 30.1 | 26.0 | 27.2 | 25.1 | 21.7 | 21.8 | top |  |
| 22 | Quickdraw Gloves (18377) | 17.9 |  |  |  | 17.9 | 25.6 | 17.9 | 25.2 | 19.1 | 30.0 | 20.5 | top |  |
| 23 | Desertstalkers's Gauntlets (20713) | 21.1 |  |  |  | 21.1 | 27.4 | 21.1 | 29.9 | 22.5 | 25.2 | 21.1 | top |  |
| 24 | Theramore Handguards (271950) | 25.6 |  |  |  | 25.6 | 29.5 | 25.6 | 28.2 | 25.8 | 21.2 | 21.1 | top |  |
| 25 | Theramore Gloves (271949) | 18.1 |  |  |  | 18.1 | 25.1 | 18.1 | 29.0 | 19.9 | 26.8 | 21.0 | top |  |
| 26 | Bloodmail Gauntlets (14615) | 22.3 |  |  | 3.6 | 25.9 | 28.9 | 25.9 | 26.0 | 23.6 | 22.6 | 22.4 | top |  |
| 27 | Spiritcaller Grips (273933) | 22.9 |  |  | 2.8 | 25.6 | 28.7 | 25.6 | 27.4 | 25.7 | 22.4 | 22.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 28 | Gauntlets of Elements (16672) | 12.1 |  |  | 2.0 | 14.1 | 28.4 | 14.1 | 15.3 | 13.6 | 11.7 | 11.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Fists of The Five Thunders (227022) | 23.4 |  |  | 1.6 | 24.9 | 28.1 | 24.9 | 25.0 | 22.7 | 21.6 | 21.4 | top |  |
| 32 | Savage Gladiator Grips (11730) | 19.4 |  |  | 3.0 | 22.3 | 27.1 | 22.3 | 28.0 | 23.2 | 23.6 | 21.2 | top |  |
| 33 | Gemcutter's Grips (278918) | 25.1 |  |  |  | 25.1 | 27.8 | 25.1 | 24.6 | 22.8 | 21.0 | 20.8 | top |  |
| 34 | Beaststalker's Gloves (16676) | 17.9 |  |  | 2.0 | 19.9 | 25.3 | 19.9 | 27.5 | 20.6 | 23.4 | 19.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Spiritcaller Gauntlets (280949) | 23.2 |  |  | 0.3 | 23.6 | 27.4 | 23.6 | 25.9 | 23.8 | 19.8 | 19.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 36 | Gloves of Flourishing Grace (278407) | 22.4 |  |  |  | 22.4 | 27.1 | 22.4 | 23.6 | 23.1 | 20.0 | 20.6 | top |  |
| 37 | Dreadmist Wraps (16705) | 8.6 |  |  | 2.0 | 10.6 | 26.9 | 10.6 | 12.2 | 12.2 | 9.6 | 9.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Gloves of Unbound Thought (279485) | 22.6 |  |  |  | 22.6 | 26.8 | 22.6 | 23.1 | 21.6 | 19.9 | 20.2 | top |  |
| 41 | Scalegut Clenchers (275616) | 18.9 |  |  |  | 18.9 | 23.6 | 18.9 | 25.6 | 20.7 | 20.7 | 17.9 | guide |  |
| 43 | Plaguebat Fur Gloves (18744) | 15.8 |  |  |  | 15.8 | 22.6 | 15.8 | 25.4 | 19.0 | 24.2 | 17.9 | top |  |
| 45 | Stormshroud Gloves (21278) | 9.7 |  |  | 0.5 | 10.2 | 25.2 | 10.2 | 9.1 | 7.5 | 8.4 | 8.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 46 | Vaelorian's Clutches (278264) | 16.5 |  |  |  | 16.5 | 22.0 | 16.5 | 24.9 | 17.8 | 22.4 | 18.1 | top |  |
| 52 | Spiritcaller Gauntlets (273937) | 20.1 |  |  | 0.3 | 20.4 | 23.8 | 20.4 | 22.6 | 20.6 | 17.1 | 17.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 59 | Shadowcraft Gloves (16712) | 13.9 |  |  | 2.0 | 15.9 | 20.6 | 15.9 | 23.0 | 17.2 | 20.8 | 17.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Grasp of The Five Thunders (227014) | 15.2 |  |  | 1.6 | 16.7 | 19.1 | 16.7 | 18.6 | 17.1 | 14.0 | 13.9 | set partner |  |
| 142 | Magister's Gloves (16684) | 8.8 |  |  | 2.0 | 10.9 | 13.1 | 10.9 | 12.2 | 11.7 | 10.0 | 10.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Devout Gloves (16692) | 7.7 |  |  | 2.0 | 9.7 | 11.6 | 9.7 | 10.9 | 10.6 | 8.8 | 8.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Wildheart Gloves (16717) | 5.8 |  |  | 3.0 | 8.9 | 9.9 | 8.9 | 9.7 | 8.5 | 7.8 | 7.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 1608 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 23.9 |  |  |  | 23.9 | 37.5 | 23.9 | 40.5 | 27.7 | 44.9 | 29.9 | top, current |  |
| 2 | Lover's Guile (278965) | 19.9 |  |  |  | 19.9 | 43.7 | 19.9 | 30.3 | 21.9 | 27.4 | 22.2 | top |  |
| 3 | Moonsplitter Cord (278308) | 19.9 |  |  |  | 19.9 | 41.6 | 19.9 | 29.3 | 17.9 | 28.6 | 22.4 | top |  |
| 4 | Warbelt of the Wildlord (279497) | 26.5 |  |  |  | 26.5 | 41.4 | 26.5 | 28.6 | 26.8 | 23.2 | 23.2 | top |  |
| 5 | Waistband of Ala'ro (278320) | 22.5 |  |  |  | 22.5 | 40.3 | 22.5 | 25.0 | 23.9 | 19.1 | 19.2 | top |  |
| 6 | Wildkeeper's Cord (278204) | 13.8 |  |  |  | 13.8 | 37.8 | 13.8 | 15.8 | 15.3 | 12.2 | 12.4 | top |  |
| 7 | Belt of Endless Marches (278256) | 23.1 |  |  |  | 23.1 | 31.8 | 23.1 | 36.3 | 23.9 | 32.2 | 25.1 | top |  |
| 8 | Girdle of The Five Thunders (227018) | 17.8 |  |  | 1.6 | 19.4 | 35.9 | 19.4 | 20.9 | 19.4 | 16.8 | 16.7 | top |  |
| 9 | Blackmaw Chain Belt (280067) | 21.1 |  |  |  | 21.1 | 28.1 | 21.1 | 30.6 | 21.4 | 33.0 | 23.4 | top, guide |  |
| 10 | Marksman's Girdle (22232) | 13.6 |  |  |  | 13.6 | 32.9 | 13.6 | 23.1 | 13.4 | 20.8 | 15.1 | top |  |
| 11 | Girdle of Soothing Winds (278295) | 27.4 |  |  |  | 27.4 | 31.9 | 27.4 | 28.4 | 26.0 | 23.4 | 23.4 | top |  |
| 12 | Winterhide Cinch (278616) | 26.2 |  |  |  | 26.2 | 31.6 | 26.2 | 24.6 | 22.0 | 23.6 | 21.6 | top |  |
| 13 | Webwoven Sash (278659) | 14.0 |  |  |  | 14.0 | 31.2 | 14.0 | 15.8 | 15.8 | 12.6 | 13.1 | top |  |
| 14 | Belt of Faded Steps (278416) | 26.6 |  |  |  | 26.6 | 30.4 | 26.6 | 27.0 | 24.4 | 23.1 | 23.0 | top |  |
| 15 | Bloodmail Belt (14614) | 19.8 |  |  | 3.6 | 23.4 | 28.5 | 23.4 | 30.0 | 23.9 | 26.4 | 23.2 | top |  |
| 16 | Grovemender's Cinch (278392) | 25.6 |  |  |  | 25.6 | 29.5 | 25.6 | 26.1 | 23.5 | 21.7 | 21.6 | top |  |
| 17 | Starcaller Cord (279489) | 24.6 |  |  |  | 24.6 | 28.4 | 24.6 | 27.8 | 25.8 | 21.4 | 21.4 | top |  |
| 18 | Vosh'gajin's Strand (13962) | 17.4 |  |  |  | 17.4 | 23.2 | 17.4 | 19.6 | 15.3 | 28.1 | 18.6 | top |  |
| 19 | Warpwood Binding (18393) | 21.9 |  |  |  | 21.9 | 27.4 | 21.9 | 27.4 | 20.4 | 24.4 | 21.1 | top, guide |  |
| 20 | Cord of The Five Thunders (227008) | 22.1 |  |  | 1.6 | 23.7 | 27.1 | 23.7 | 24.0 | 21.8 | 20.3 | 20.3 | top |  |
| 21 | Sash of the Grand Hunt (22207) | 18.4 |  |  |  | 18.4 | 24.1 | 18.4 | 26.6 | 19.9 | 22.5 | 18.7 | top |  |
| 22 | Scalegut Belt (275617) | 18.3 |  |  |  | 18.3 | 23.6 | 18.3 | 26.1 | 20.1 | 21.7 | 18.2 | top, guide |  |
| 23 | Clutch of Andros (13956) | 9.5 |  |  |  | 9.5 | 26.0 | 9.5 | 10.9 | 10.3 | 8.6 | 8.8 | top |  |
| 25 | Dinosaur Hide Belt (287040) | 17.9 |  |  |  | 17.9 | 22.8 | 17.9 | 24.9 | 19.9 | 20.4 | 17.4 | top |  |
| 26 | Highlander's Chain Girdle (20043) | 20.8 |  |  | 1.9 | 22.6 | 24.9 | 22.6 | 22.2 | 20.2 | 19.4 | 19.2 | top |  |
| 27 | Highlander's Mail Girdle (20044) | 20.6 |  |  | 0.9 | 21.6 | 24.9 | 21.6 | 21.9 | 19.4 | 18.3 | 18.2 | top |  |
| 28 | Stormpike Mail Girdle (19092) | 17.9 |  |  |  | 17.9 | 23.1 | 17.9 | 24.8 | 18.9 | 20.7 | 17.6 | top, guide |  |
| 29 | Veilpiercer Girdle (280070) | 13.8 |  |  |  | 13.8 | 21.4 | 13.8 | 21.7 | 16.6 | 24.3 | 16.1 | top |  |
| 30 | Belt of the Trickster (22325) | 13.9 |  |  |  | 13.9 | 20.2 | 13.9 | 24.2 | 15.6 | 22.2 | 16.8 | top |  |
| 31 | Foresight Girdle of the Monkey (13387, suffix 621) | 16.6 |  |  |  | 16.6 | 21.6 | 16.6 | 24.2 | 18.0 | 20.2 | 16.6 | top |  |
| 34 | Sash of The Five Thunders (227010) | 18.7 |  |  | 1.6 | 20.2 | 23.4 | 20.2 | 21.6 | 19.8 | 17.2 | 17.2 | top |  |
| 35 | Beaststalker's Belt (16680) | 15.8 |  |  | 2.0 | 17.7 | 21.8 | 17.7 | 23.1 | 17.7 | 20.0 | 17.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Stormseeker's Girdle (272399) | 19.6 |  |  |  | 19.6 | 23.1 | 19.6 | 21.6 | 19.9 | 16.9 | 16.9 | top |  |
| 37 | Might of the Timbermaw (19044) | 16.1 |  |  |  | 16.1 | 20.8 | 16.1 | 22.7 | 16.8 | 21.1 | 17.6 | top |  |
| 40 | Shadowcraft Belt (16713) | 13.6 |  |  | 2.0 | 15.5 | 20.2 | 15.5 | 22.6 | 16.9 | 20.4 | 17.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Windseeker's Belt (272410) | 20.3 |  |  |  | 20.3 | 22.4 | 20.3 | 21.4 | 20.2 | 17.8 | 17.8 | top |  |
| 45 | Highlander's Leather Girdle (20045) | 17.8 |  |  | 1.9 | 19.6 | 21.6 | 19.6 | 19.0 | 17.1 | 17.1 | 16.9 | set partner |  |
| 46 | Highlander's Lizardhide Girdle (20046) | 17.6 |  |  | 0.9 | 18.6 | 21.6 | 18.6 | 18.6 | 16.4 | 16.0 | 15.9 | set partner |  |
| 59 | Cord of Elements (16673) | 15.8 |  |  | 2.0 | 17.8 | 20.1 | 17.8 | 19.5 | 17.1 | 15.8 | 15.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Wildheart Belt (16716) | 10.8 |  |  | 3.0 | 13.9 | 16.3 | 13.9 | 15.3 | 14.6 | 12.6 | 12.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Belt (16702) | 10.5 |  |  | 2.0 | 12.5 | 14.9 | 12.5 | 14.2 | 13.7 | 11.7 | 11.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Magister's Belt (16685) | 10.1 |  |  | 2.0 | 12.1 | 14.5 | 12.1 | 13.4 | 12.4 | 11.3 | 11.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Devout Belt (16696) | 7.8 |  |  | 2.0 | 9.8 | 11.9 | 9.8 | 10.8 | 9.9 | 9.2 | 9.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Chain Leggings (22748) | 35.6 |  |  |  | 35.6 | 60.8 | 35.6 | 51.2 | 35.1 | 46.0 | 36.9 | top |  |
| 2 | Prestor's Stride (278553) | 32.5 |  |  |  | 32.5 | 56.3 | 32.5 | 46.5 | 34.1 | 39.2 | 32.5 | top |  |
| 3 | Leggings of the White Summit (278319) | 28.4 |  |  |  | 28.4 | 50.9 | 28.4 | 29.4 | 28.6 | 24.9 | 25.3 | top |  |
| 4 | Nightsaber Leggings (279488) | 26.8 |  |  |  | 26.8 | 50.8 | 26.8 | 41.6 | 31.1 | 36.1 | 29.4 | top |  |
| 5 | Overgrowth Leggings (279516) | 31.4 |  |  |  | 31.4 | 50.5 | 31.4 | 34.8 | 32.8 | 26.4 | 26.6 | top |  |
| 6 | Dreadspun Legwraps (278934) | 24.3 |  |  |  | 24.3 | 50.0 | 24.3 | 26.8 | 25.5 | 22.4 | 22.6 | top |  |
| 7 | Dusksong Dungarees (278294) | 37.5 |  |  |  | 37.5 | 49.9 | 37.5 | 49.6 | 36.0 | 46.4 | 36.6 | top | yes |
| 8 | Legguards of the Chromatic Defier (12903) | 32.5 |  |  |  | 32.5 | 42.6 | 32.5 | 48.3 | 34.0 | 42.1 | 33.8 | top, guide |  |
| 9 | Greatbear Legguards (278958) | 34.5 |  |  |  | 34.5 | 47.9 | 34.5 | 44.4 | 35.5 | 47.0 | 34.4 | top |  |
| 10 | Spiritcaller Leggings (280954) | 39.2 |  |  | 2.8 | 42.0 | 47.0 | 42.0 | 43.2 | 39.6 | 36.2 | 36.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Leggings of Borrowed Flesh (278436) | 33.5 |  |  |  | 33.5 | 43.8 | 33.5 | 47.0 | 30.3 | 43.0 | 34.2 | top |  |
| 12 | Sentinel's Leather Pants (22749) | 33.6 |  |  |  | 33.6 | 44.2 | 33.6 | 47.0 | 35.1 | 41.9 | 35.0 | top |  |
| 13 | Wildweave Pants (278389) | 19.9 |  |  |  | 19.9 | 46.6 | 19.9 | 22.3 | 22.1 | 17.9 | 18.5 | top |  |
| 14 | Leggings of Ancient Council (278443) | 38.5 |  |  |  | 38.5 | 43.9 | 38.5 | 39.2 | 36.0 | 32.4 | 32.4 | top |  |
| 15 | Spiritcaller Leggings (273932) | 32.7 |  |  | 2.8 | 35.5 | 42.0 | 35.5 | 42.9 | 35.9 | 36.4 | 33.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Kilt of The Five Thunders (227005) | 23.4 |  |  | 1.6 | 25.1 | 42.5 | 25.1 | 27.4 | 25.1 | 20.9 | 20.8 | top |  |
| 17 | Spiritcaller Pants (280947) | 35.7 |  |  | 0.3 | 36.0 | 41.5 | 36.0 | 38.0 | 34.5 | 30.0 | 29.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 18 | Plaguehound Leggings (18736) | 18.4 |  |  |  | 18.4 | 40.6 | 18.4 | 32.2 | 20.0 | 29.6 | 22.0 | top |  |
| 19 | Leggings of Destruction (18524) | 32.6 |  |  |  | 32.6 | 40.2 | 32.6 | 40.0 | 32.1 | 34.0 | 30.4 | top, guide |  |
| 20 | Kaldorei Resistance Leggings (278511) | 33.1 |  |  |  | 33.1 | 39.6 | 33.1 | 40.1 | 33.8 | 33.1 | 30.4 | top |  |
| 21 | Moonscribe Trousers (278520) | 21.1 |  |  |  | 21.1 | 39.9 | 21.1 | 23.5 | 22.8 | 19.2 | 19.7 | top |  |
| 22 | Legguards of Bitter Cold (278611) | 35.1 |  |  |  | 35.1 | 39.9 | 35.1 | 36.1 | 32.6 | 30.2 | 30.0 | top |  |
| 23 | Blademaster Leggings (12963) | 21.7 |  |  |  | 21.7 | 39.8 | 21.7 | 21.9 | 16.2 | 33.3 | 22.6 | top |  |
| 24 | Spiritcaller Kilt (280960) | 34.0 |  |  | 0.7 | 34.6 | 39.6 | 34.6 | 37.9 | 35.4 | 29.1 | 29.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Sentinel's Lizardhide Pants (22750) | 32.4 |  |  |  | 32.4 | 39.6 | 32.4 | 39.5 | 33.8 | 33.4 | 30.9 | top |  |
| 26 | Beaststalker's Pants (16678) | 24.8 |  |  | 2.0 | 26.8 | 34.9 | 26.8 | 39.4 | 26.8 | 34.8 | 27.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Kilt of Eternal Devotion (278967) | 33.9 |  |  |  | 33.9 | 39.1 | 33.9 | 35.5 | 31.8 | 28.4 | 28.2 | top |  |
| 28 | Savage Gladiator Leggings (11728) | 26.4 |  |  | 3.0 | 29.2 | 36.0 | 29.2 | 39.0 | 30.8 | 33.6 | 28.9 | top |  |
| 29 | Leggings of Forgotten Duty (278248) | 28.4 |  |  |  | 28.4 | 39.0 | 28.4 | 34.4 | 30.4 | 38.9 | 28.1 | top |  |
| 30 | Bloodmail Legguards (14612) | 27.6 |  |  | 3.6 | 31.2 | 37.5 | 31.2 | 38.6 | 31.7 | 32.9 | 29.6 | top |  |
| 31 | Warstrife Leggings (11821) | 24.0 |  |  |  | 24.0 | 32.9 | 24.0 | 32.2 | 26.2 | 38.4 | 26.6 | top |  |
| 32 | Spiritcaller Pants (273936) | 31.1 |  |  | 0.3 | 31.5 | 36.2 | 31.5 | 33.0 | 29.9 | 26.2 | 26.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Tristam Legguards (12964) | 28.4 |  |  |  | 28.4 | 33.0 | 28.4 | 31.5 | 27.1 | 34.8 | 26.8 | top, guide |  |
| 36 | Spiritcaller Kilt (276538) | 29.0 |  |  | 0.7 | 29.6 | 34.0 | 29.6 | 32.5 | 30.4 | 24.9 | 25.0 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 37 | Legplates of The Five Thunders (227020) | 28.3 |  |  | 1.6 | 29.9 | 33.9 | 29.9 | 32.2 | 29.8 | 25.8 | 25.6 | set partner |  |
| 38 | Spearfisher's Waders (287031) | 22.9 |  |  |  | 22.9 | 29.9 | 22.9 | 31.9 | 20.9 | 33.1 | 23.9 | top |  |
| 41 | Shadowcraft Pants (16709) | 18.4 |  |  | 2.0 | 20.4 | 28.2 | 20.4 | 32.9 | 22.8 | 29.4 | 23.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Defias Enforcer's Legguards (276746) | 11.1 |  |  |  | 11.1 | 30.1 | 11.1 | 19.9 | 11.2 | 18.5 | 13.2 | unvalued: set not in the sim |  |
| 61 | Magister's Leggings (16687) | 11.4 |  |  | 2.0 | 13.4 | 28.8 | 13.4 | 15.2 | 14.8 | 12.1 | 12.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Leggings of The Five Thunders (227012) | 22.6 |  |  | 1.6 | 24.1 | 27.6 | 24.1 | 26.8 | 24.5 | 20.0 | 19.9 | set partner |  |
| 81 | Stormshroud Pants (15057) | 20.6 |  |  | 0.5 | 21.1 | 24.3 | 21.1 | 19.4 | 15.0 | 25.2 | 19.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 84 | Kilt of Elements (16668) | 20.2 |  |  | 2.0 | 22.2 | 25.0 | 22.2 | 24.6 | 21.7 | 18.8 | 18.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Wildheart Kilt (16719) | 17.6 |  |  | 3.0 | 20.6 | 23.8 | 20.6 | 22.6 | 21.5 | 18.6 | 18.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dreadmist Leggings (16699) | 13.2 |  |  | 2.0 | 15.3 | 18.4 | 15.3 | 17.4 | 17.1 | 13.8 | 14.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Devout Skirt (16694) | 11.5 |  |  | 2.0 | 13.6 | 16.4 | 13.6 | 15.4 | 14.9 | 12.2 | 12.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (45 of 1676 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 26.1 |  |  |  | 26.1 | 51.1 | 26.1 | 37.5 | 26.6 | 32.1 | 26.3 | top |  |
| 2 | Summitrider Footpads (278274) | 17.6 |  |  |  | 17.6 | 47.8 | 17.6 | 19.9 | 19.4 | 15.2 | 15.6 | top |  |
| 3 | Ashleaf Treads (278409) | 21.6 |  |  |  | 21.6 | 45.2 | 21.6 | 26.6 | 25.0 | 26.8 | 21.4 | top |  |
| 4 | Bloodmail Boots (14616) | 19.2 |  |  | 3.6 | 22.9 | 41.0 | 22.9 | 27.8 | 22.9 | 23.6 | 21.3 | top |  |
| 5 | Pulsewalker Boots (278919) | 28.2 |  |  |  | 28.2 | 36.4 | 28.2 | 38.8 | 27.2 | 34.8 | 28.4 | top, current |  |
| 6 | Stillwater Striders (278930) | 25.4 |  |  |  | 25.4 | 34.2 | 25.4 | 36.8 | 25.8 | 34.1 | 27.6 | top |  |
| 7 | Spiritcaller Treads (280953) | 30.1 |  |  | 2.8 | 32.9 | 36.3 | 32.9 | 33.0 | 29.9 | 28.4 | 28.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Windreaver Greaves (13967) | 15.7 |  |  |  | 15.7 | 35.1 | 15.7 | 24.9 | 15.2 | 22.0 | 16.5 | top |  |
| 9 | Foreststalker Treads (278480) | 25.0 |  |  |  | 25.0 | 33.0 | 25.0 | 34.5 | 25.6 | 31.4 | 26.3 | top |  |
| 10 | Boots of Hidden Tracks (278503) | 19.6 |  |  |  | 19.6 | 28.1 | 19.6 | 33.8 | 21.6 | 30.8 | 23.2 | top |  |
| 11 | Grovewalker Treads (278211) | 13.3 |  |  |  | 13.3 | 32.5 | 13.3 | 22.0 | 13.2 | 20.9 | 15.6 | top |  |
| 12 | Ash Covered Boots (18716) | 18.3 |  |  |  | 18.3 | 25.7 | 18.3 | 26.9 | 19.3 | 32.0 | 21.6 | top |  |
| 13 | Highlander's Chain Greaves (20050) | 21.6 |  |  | 1.9 | 23.4 | 29.6 | 23.4 | 31.9 | 24.9 | 26.9 | 22.9 | top, guide |  |
| 14 | Greaves of Withering Despair (22240) | 15.6 |  |  |  | 15.6 | 31.9 | 15.6 | 17.1 | 15.8 | 12.8 | 12.8 | top |  |
| 15 | Drudge Boots (21532) | 23.1 |  |  |  | 23.1 | 29.2 | 23.1 | 31.8 | 24.6 | 27.8 | 23.6 | top |  |
| 16 | Beaststalker's Boots (16675) | 19.2 |  |  | 2.0 | 21.1 | 27.6 | 21.1 | 31.5 | 22.0 | 27.6 | 22.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Highlander's Mail Greaves (20051) | 21.6 |  |  | 0.9 | 22.6 | 28.7 | 22.6 | 31.1 | 24.0 | 25.9 | 22.1 | top |  |
| 18 | Savage Gladiator Greaves (11731) | 20.1 |  |  | 3.0 | 23.1 | 28.4 | 23.1 | 30.9 | 24.0 | 26.9 | 22.9 | top, guide |  |
| 19 | Timmy's Galoshes (13402) | 20.6 |  |  |  | 20.6 | 27.0 | 20.6 | 29.9 | 21.4 | 25.6 | 20.9 | top, guide |  |
| 20 | Spiritcaller Treads (273935) | 23.6 |  |  | 2.8 | 26.4 | 29.5 | 26.4 | 28.2 | 26.4 | 22.9 | 22.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 21 | Spiritcaller Boots (280959) | 25.2 |  |  | 0.7 | 25.9 | 29.4 | 25.9 | 28.1 | 26.4 | 21.7 | 21.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Swiftdart Battleboots (13284) | 20.0 |  |  |  | 20.0 | 26.2 | 20.0 | 28.9 | 20.9 | 24.6 | 20.2 | top, guide |  |
| 23 | Octoclaw Chain Boots (280017) | 21.6 |  |  |  | 21.6 | 27.1 | 21.6 | 28.5 | 22.7 | 23.1 | 20.3 | top |  |
| 24 | Flickerstep Treads (278937) | 24.9 |  |  |  | 24.9 | 28.4 | 24.9 | 26.9 | 24.4 | 21.4 | 21.2 | top |  |
| 26 | Highlander's Leather Boots (20052) | 18.1 |  |  | 1.9 | 20.0 | 24.9 | 20.0 | 26.8 | 21.6 | 22.8 | 19.9 | top |  |
| 27 | Shadowcraft Boots (16711) | 14.2 |  |  | 2.0 | 16.2 | 26.5 | 16.2 | 26.2 | 17.7 | 23.9 | 18.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Treads of The Five Thunders (227023) | 21.8 |  |  | 1.6 | 23.3 | 26.4 | 23.3 | 25.4 | 23.5 | 20.1 | 20.1 | top |  |
| 30 | Spiritcaller Greaves (280945) | 22.6 |  |  | 0.3 | 22.9 | 26.2 | 22.9 | 25.3 | 23.3 | 18.8 | 18.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 31 | Snowrunners (278656) | 22.8 |  |  |  | 22.8 | 26.1 | 22.8 | 25.1 | 23.6 | 19.0 | 19.1 | top |  |
| 33 | Mongoose Boots (18506) | 15.0 |  |  |  | 15.0 | 21.6 | 15.0 | 25.9 | 16.6 | 23.6 | 17.8 | top |  |
| 34 | Wind Dancer Boots (13260) | 16.1 |  |  |  | 16.1 | 20.8 | 16.1 | 22.7 | 14.4 | 25.9 | 17.1 | top |  |
| 35 | Slippers of The Five Thunders (227007) | 20.9 |  |  | 1.6 | 22.4 | 25.7 | 22.4 | 24.6 | 22.9 | 19.1 | 19.1 | top |  |
| 36 | Spiritcaller Boots (276541) | 22.0 |  |  | 0.7 | 22.6 | 25.6 | 22.6 | 24.6 | 23.1 | 19.0 | 19.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 41 | Legionstriders (278266) | 22.4 |  |  |  | 22.4 | 25.1 | 22.4 | 24.0 | 21.6 | 18.9 | 18.7 | top |  |
| 44 | Boots of Ferocity (22472) | 16.8 |  |  |  | 16.8 | 23.4 | 16.8 | 23.9 | 18.8 | 24.8 | 18.4 | top |  |
| 46 | Highlander's Lizardhide Boots (20053) | 18.5 |  |  | 0.9 | 19.4 | 23.9 | 19.4 | 24.8 | 20.8 | 20.5 | 18.6 | set partner |  |
| 60 | Spiritcaller Greaves (273939) | 19.6 |  |  | 0.3 | 19.9 | 22.7 | 19.9 | 21.9 | 20.2 | 16.4 | 16.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 68 | Greaves of The Five Thunders (227015) | 17.1 |  |  | 1.6 | 18.6 | 21.5 | 18.6 | 20.9 | 19.0 | 15.6 | 15.4 | set partner |  |
| 84 | Boots of Elements (16670) | 13.4 |  |  | 2.0 | 15.4 | 18.4 | 15.4 | 20.1 | 14.9 | 16.9 | 14.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Dreadmist Sandals (16704) | 11.7 |  |  | 2.0 | 13.7 | 16.4 | 13.7 | 15.6 | 15.8 | 12.4 | 12.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Wildheart Boots (16715) | 10.2 |  |  | 3.0 | 13.3 | 15.4 | 13.3 | 14.9 | 14.2 | 11.8 | 11.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Defias Enforcer's Prowlers (287021) | 13.0 |  |  |  | 13.0 | 15.0 | 13.0 | 14.4 | 14.3 | 11.3 | 11.5 | unvalued: set not in the sim |  |
| 153 | Magister's Boots (16682) | 9.0 |  |  | 2.0 | 11.1 | 13.2 | 11.1 | 12.3 | 11.8 | 10.1 | 10.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Devout Sandals (16691) | 8.1 |  |  | 2.0 | 10.1 | 12.1 | 10.1 | 11.4 | 11.1 | 9.2 | 9.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Stormcloth Boots (10039) | 9.5 |  |  |  | 9.5 | 11.0 | 9.5 | 10.4 | 10.8 | 8.6 | 8.8 | unvalued: set not in the sim |  |

## finger (52 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 9.3 |  |  |  | 9.3 | 34.9 | 9.3 | 15.9 | 11.6 | 14.5 | 11.6 | top |  |
| 2 | Band of Fallen Ambition (280212) | 8.1 |  |  |  | 8.1 | 34.1 | 8.1 | 13.8 | 8.2 | 14.4 | 10.8 | top |  |
| 3 | Signet of Darkhallow (278981) | 10.1 |  |  |  | 10.1 | 29.1 | 10.1 | 11.8 | 11.3 | 9.8 | 9.9 | top |  |
| 4 | Don Julio's Band (19325) | 11.3 |  |  |  | 11.3 | 27.4 | 11.3 | 10.8 | 10.4 | 10.2 | 10.5 | top |  |
| 5 | Ring of Last Light (278311) | 12.7 |  |  |  | 12.7 | 25.9 | 12.7 | 11.9 | 11.6 | 11.7 | 11.9 | top |  |
| 6 | Cutthroat's Signet (272408) | 7.6 |  |  |  | 7.6 | 25.9 | 7.6 | 14.2 | 9.2 | 13.4 | 10.1 | top, guide |  |
| 7 | Band of the Bound Wyrm (278395) | 5.9 |  |  |  | 5.9 | 25.4 | 5.9 | 6.6 | 7.2 | 5.5 | 5.8 | top |  |
| 8 | Warden's Signet of Ferocity (275981) | 9.2 |  |  |  | 9.2 | 24.9 | 9.2 | 10.2 | 10.7 | 8.6 | 8.9 | top |  |
| 9 | The Uncertain Circle (278945) | 16.4 |  |  |  | 16.4 | 24.3 | 16.4 | 24.1 | 15.9 | 24.3 | 17.4 | top, current |  |
| 10 | Watcher's Signet of Ferocity (275976) | 8.3 |  |  |  | 8.3 | 23.9 | 8.3 | 9.2 | 9.8 | 7.8 | 8.2 | top |  |
| 11 | Warden's Signet of Vigilance (275984) | 15.6 |  |  |  | 15.6 | 23.2 | 15.6 | 17.9 | 15.9 | 21.9 | 14.3 | top, current |  |
| 12 | Tracker's Signet of Ferocity (275972) | 6.9 |  |  |  | 6.9 | 22.3 | 6.9 | 7.7 | 8.1 | 6.5 | 6.8 | top |  |
| 13 | Watcher's Signet of Vigilance (275980) | 14.8 |  |  |  | 14.8 | 22.2 | 14.8 | 16.9 | 14.8 | 21.2 | 13.6 | top, guide |  |
| 14 | Drakeclaw Band of Eluding (10795, suffix 1769) | 7.7 |  |  |  | 7.7 | 12.9 | 7.7 | 13.2 | 7.5 | 21.9 | 11.9 | top |  |
| 14 | Drakeclaw Band of the Monkey (10795, suffix 609) | 8.0 |  |  |  | 8.0 | 13.2 | 8.0 | 14.4 | 10.2 | 15.8 | 10.7 | top |  |
| 15 | Initiate's Signet of Ferocity (275968) | 6.1 |  |  |  | 6.1 | 21.4 | 6.1 | 6.8 | 7.2 | 5.7 | 6.0 | top |  |
| 16 | Ring of Root and Star (278506) | 15.3 |  |  |  | 15.3 | 21.1 | 15.3 | 15.7 | 14.2 | 18.1 | 12.9 | top |  |
| 17 | Venomvessel Ring (280015) | 4.2 |  |  |  | 4.2 | 20.9 | 4.2 | 5.3 | 5.9 | 3.9 | 4.1 | top |  |
| 18 | Rune Band of Wizardry (22339) | 5.5 |  |  |  | 5.5 | 20.6 | 5.5 | 5.8 | 6.7 | 4.8 | 5.0 | top |  |
| 19 | Tracker's Signet of Vigilance (275975) | 13.7 |  |  |  | 13.7 | 20.4 | 13.7 | 15.2 | 13.3 | 19.2 | 12.2 | top, guide |  |
| 20 | Nordrassil's Ward (279518) | 14.3 |  |  |  | 14.3 | 20.1 | 14.3 | 18.6 | 17.2 | 20.4 | 15.1 | top |  |
| 21 | Basaltus' Seal (278269) | 10.9 |  |  |  | 10.9 | 14.9 | 10.9 | 14.2 | 13.4 | 20.1 | 15.4 | top |  |
| 22 | Tarnished Elven Ring (18500) | 3.6 |  |  |  | 3.6 | 20.1 | 3.6 | 7.5 | 4.2 | 7.6 | 5.1 | top |  |
| 25 | Band of the Better Half (284716) | 15.2 |  |  |  | 15.2 | 18.9 | 15.2 | 13.3 | 12.2 | 14.4 | 11.8 | top |  |
| 26 | Nighthunt Signet (278547) | 13.0 |  |  |  | 13.0 | 17.2 | 13.0 | 17.8 | 14.5 | 16.5 | 14.6 | top |  |
| 27 | Prismatic Band of Eluding (12017, suffix 1772) | 6.8 |  |  |  | 6.8 | 10.3 | 6.8 | 11.3 | 6.0 | 17.7 | 10.2 | top |  |
| 28 | Initiate's Signet of Vigilance (275971) | 11.7 |  |  |  | 11.7 | 17.6 | 11.7 | 12.7 | 10.7 | 16.6 | 10.2 | top |  |
| 29 | Ring of Violet Diamonds (278921) | 13.8 |  |  |  | 13.8 | 17.2 | 13.8 | 11.9 | 10.3 | 13.2 | 11.0 | top |  |
| 30 | Jungle Ring of Eluding (12016, suffix 1770) | 6.5 |  |  |  | 6.5 | 9.8 | 6.5 | 10.6 | 5.7 | 16.9 | 9.7 | top |  |
| 31 | Ring of Awareness (272409) | 8.7 |  |  |  | 8.7 | 13.9 | 8.7 | 12.4 | 10.9 | 16.8 | 10.7 | top |  |
| 33 | Dragonslayer's Signet (18403) | 13.8 |  |  |  | 13.8 | 16.6 | 13.8 | 13.6 | 13.1 | 12.6 | 12.9 | top |  |
| 34 | Warden's Signet of Brilliance (275982) | 13.8 |  |  |  | 13.8 | 16.2 | 13.8 | 13.4 | 13.4 | 12.4 | 12.8 | top |  |
| 35 | Dark Iron Ring of Eluding (11945, suffix 1766) | 6.2 |  |  |  | 6.2 | 9.2 | 6.2 | 9.8 | 5.3 | 16.1 | 9.2 | top |  |
| 36 | Arctic Ring of Eluding (12014, suffix 1766) | 6.2 |  |  |  | 6.2 | 9.2 | 6.2 | 9.8 | 5.3 | 16.1 | 9.2 | top |  |
| 37 | Swamp Ring of Eluding (12015, suffix 1766) | 6.2 |  |  |  | 6.2 | 9.2 | 6.2 | 9.8 | 5.3 | 16.1 | 9.2 | top |  |
| 38 | Myrmidon's Signet (2246) | 11.5 |  |  |  | 11.5 | 15.1 | 11.5 | 15.8 | 13.8 | 14.1 | 12.7 | top, guide |  |
| 39 | Ezra's Seal of Authenticity (276396) | 9.8 |  |  |  | 9.8 | 13.2 | 9.8 | 12.1 | 11.0 | 15.7 | 11.2 | top |  |
| 40 | Innervating Band (18701) | 8.3 |  |  |  | 8.3 | 12.8 | 8.3 | 15.5 | 10.2 | 14.6 | 11.0 | top |  |
| 41 | Watcher's Signet of Brilliance (275977) | 12.6 |  |  |  | 12.6 | 14.8 | 12.6 | 12.1 | 11.9 | 11.3 | 11.8 | top |  |
| 42 | Band of the Steadfast Hero (22331) | 8.6 |  |  |  | 8.6 | 13.2 | 8.6 | 11.9 | 10.9 | 14.8 | 10.1 | top |  |
| 43 | Jasper Link of Eluding (11978, suffix 1760) | 5.5 |  |  |  | 5.5 | 8.2 | 5.5 | 8.3 | 4.7 | 14.7 | 8.2 | top |  |
| 45 | Opal Ring of the Monkey (11980, suffix 614) | 7.8 |  |  |  | 7.8 | 11.7 | 7.8 | 13.5 | 9.8 | 12.3 | 9.8 | top |  |
| 49 | Granite Ring of Eluding (12005, suffix 1760) | 5.5 |  |  |  | 5.5 | 8.2 | 5.5 | 8.3 | 4.7 | 14.7 | 8.2 | top |  |
| 50 | Protector's Band (19514) | 9.4 |  |  |  | 9.4 | 13.1 | 9.4 | 14.6 | 10.6 | 14.1 | 11.4 | top |  |
| 51 | Ring of Feral Hunger (279512) | 12.1 |  |  |  | 12.1 | 14.6 | 12.1 | 13.2 | 13.3 | 11.6 | 12.0 | top |  |
| 53 | Don Mauricio's Band of Domination (22433) | 11.8 |  |  |  | 11.8 | 14.0 | 11.8 | 11.3 | 11.2 | 10.7 | 11.1 | top |  |
| 61 | Magma Forged Band (22255) | 8.2 |  |  |  | 8.2 | 11.8 | 8.2 | 13.8 | 9.4 | 13.2 | 10.4 | top |  |
| 62 | Loop of Lingering Echoes (278433) | 11.7 |  |  |  | 11.7 | 13.4 | 11.7 | 10.2 | 8.8 | 10.9 | 11.0 | top |  |
| 63 | Don Rodrigo's Band (21563) | 11.4 |  |  |  | 11.4 | 13.0 | 11.4 | 11.7 | 9.9 | 10.8 | 10.5 | top |  |
| 65 | Band of Flesh (13373) | 10.1 |  |  |  | 10.1 | 12.6 | 10.1 | 12.8 | 12.1 | 10.4 | 10.0 | top |  |
| 71 | Ouroboros Ring (260216) | 10.3 |  |  |  | 10.3 | 11.8 | 10.3 | 11.5 | 11.4 | 8.8 | 8.9 | top |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 119 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormpike Insignia Rank 6 (17904) | 7.9 |  |  |  | 7.9 | 10.8 | 7.9 | 9.3 | 5.8 | 21.8 | 11.3 | top, guide: unmodelled use |  |
| 2 | Onyxia Blood Talisman (18406) | 7.5 |  |  |  | 7.5 | 12.1 | 7.5 | 10.2 | 7.1 | 20.6 | 11.2 | top |  |
| 3 | Prism of Duality (278304) | 0.0 | 0.1 |  |  | 0.1 | 17.1 | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 4.0 |  |  |  | 4.0 | 10.1 | 4.0 | 8.5 | 5.7 | 16.3 | 7.2 | top, guide |  |
| 5 | Seed of Eternity (278208) | 7.1 |  |  |  | 7.1 | 12.8 | 7.1 | 11.4 | 9.8 | 16.1 | 9.3 | top |  |
| 6 | Smolderweb's Eye (13213) | 0.3 |  |  |  | 0.3 | 14.3 | 0.3 | 0.2 | 0.1 | 0.2 | 0.1 | top |  |
| 7 | The Hanging Thread (278939) | 8.9 |  |  |  | 8.9 | 10.6 | 8.9 | 11.7 | 11.1 | 9.4 | 9.2 | top |  |
| 8 | Cleansed Vilebranch Medallion (270275) | 1.4 |  |  |  | 1.4 | 11.4 | 1.4 | 1.4 | 1.2 | 1.4 | 1.4 | top |  |
| 9 | Smotts' Compass (4130) | 4.0 |  |  |  | 4.0 | 5.4 | 4.0 | 4.7 | 2.9 | 10.9 | 5.7 | top |  |
| 10 | Mark of Tyranny (13966) | 4.0 |  |  |  | 4.0 | 5.4 | 4.0 | 4.7 | 2.9 | 10.9 | 5.7 | top, guide |  |
| 11 | Stormpike Insignia Rank 3 (17901) | 4.0 |  |  |  | 4.0 | 5.4 | 4.0 | 4.7 | 2.9 | 10.9 | 5.7 | top, unvalued: unmodelled use |  |
| 12 | Stormpike Insignia Rank 4 (17902) | 4.0 |  |  |  | 4.0 | 5.4 | 4.0 | 4.7 | 2.9 | 10.9 | 5.7 | top, unvalued: unmodelled use |  |
| 13 | Stormpike Insignia Rank 5 (17903) | 4.0 |  |  |  | 4.0 | 5.4 | 4.0 | 4.7 | 2.9 | 10.9 | 5.7 | top, unvalued: unmodelled use |  |
| 14 | Arena Grand Master (19024) | 4.0 |  |  |  | 4.0 | 5.4 | 4.0 | 4.7 | 2.9 | 10.9 | 5.7 | top, unvalued: unmodelled use |  |
| 15 | Adaptive Combat Assistant (272437) | 6.5 | 1.8 |  |  | 8.2 | 10.5 | 8.2 | 6.0 | 4.7 | 7.7 | 5.0 | top |  |
| 16 | Chained Essence of Eranikus (10455) | 0.0 | 10.2 |  |  | 10.2 | 10.2 | 10.2 | 10.2 | 10.2 | 10.2 | 10.2 | top, current |  |
| 17 | Inverted Stopwatch (278975) | 6.5 |  |  |  | 6.5 | 10.2 | 6.5 | 7.0 | 5.9 | 6.2 | 6.0 | top |  |
| 18 | The Lion Horn of Stormwind (14557) | 2.5 |  |  |  | 2.5 | 6.2 | 2.5 | 5.2 | 3.5 | 10.0 | 4.4 | top |  |
| 19 | Blackhand's Breadth (13965) | 5.9 | 2.7 |  |  | 8.6 | 9.4 | 8.6 | 7.2 | 6.5 | 7.9 | 7.9 | top, current |  |
| 20 | Infernal Lasso (219345) | 1.4 | 7.4 |  |  | 8.8 | 9.1 | 8.8 | 8.8 | 8.9 | 8.8 | 8.8 | top |  |
| 21 | Darkmoon Card: Heroism (19287) | 0.0 | 8.9 |  |  | 8.9 | 8.9 | 8.9 | 8.9 | 8.9 | 8.9 | 8.9 | top |  |
| 22 | Hand of Justice (11815) | 1.2 | 6.9 |  |  | 8.2 | 8.2 | 8.2 | 8.1 | 8.0 | 8.2 | 8.2 | top |  |
| 23 | Demon's Blood (10779) | 3.0 |  |  |  | 3.0 | 5.3 | 3.0 | 6.5 | 4.8 | 7.7 | 4.5 | top |  |
| 24 | Fingerbreaker Stamp (276743) | 1.9 |  |  |  | 1.9 | 4.7 | 1.9 | 4.0 | 2.6 | 7.5 | 3.3 | top |  |
| 25 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 7.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, unvalued: unmodelled use |  |
| 26 | Heart of Wyrmthalak (22321) | 0.0 | 7.0 |  |  | 7.0 | 7.0 | 7.0 | 7.0 | 7.0 | 7.0 | 7.0 | top |  |
| 27 | Scalding Flamehoof (280074) | 4.5 |  |  |  | 4.5 | 6.2 | 4.5 | 6.7 | 5.1 | 6.2 | 5.2 | top |  |
| 28 | Volunteer's Lucky Seal (271906) | 5.0 |  |  |  | 5.0 | 6.0 | 5.0 | 6.2 | 6.5 | 4.5 | 4.6 | top |  |
| 30 | Talisman of Arathor (20071) | 4.8 |  |  |  | 4.8 | 6.0 | 4.8 | 5.8 | 6.5 | 4.3 | 4.6 | top, unvalued: unmodelled use |  |
| 31 | Darkmoon Card: Maelstrom (19289) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | 5.4 | 5.4 | 5.4 | 5.4 | top |  |
| 32 | Talisman of Arathor (21117) | 4.0 |  |  |  | 4.0 | 5.0 | 4.0 | 4.8 | 5.4 | 3.6 | 3.9 | top, unvalued: unmodelled use |  |
| 33 | Enriched Seal (271903) | 3.7 |  |  |  | 3.7 | 5.0 | 3.7 | 4.8 | 5.3 | 3.5 | 3.7 | top |  |
| 34 | Ultra-Flash Shadow Reflector (18639) | 2.4 |  |  |  | 2.4 | 3.0 | 2.4 | 5.2 | 4.0 | 3.5 | 3.0 | unvalued: unmodelled use |  |
| 35 | Parachute-Priest Pager (274761) | 2.4 |  |  |  | 2.4 | 3.0 | 2.4 | 5.2 | 4.0 | 3.5 | 3.0 | top |  |
| 37 | Cleansed Vilebranch Icon (270276) | 4.4 |  |  |  | 4.4 | 5.0 | 4.4 | 3.7 | 3.4 | 4.0 | 4.0 | top |  |
| 38 | Guardian Talisman (1490) | 3.6 |  |  |  | 3.6 | 4.5 | 3.6 | 4.3 | 4.8 | 3.2 | 3.5 | top |  |
| 40 | Bolt's Charged Eyeball (280032) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top |  |
| 41 | Barov Peasant Caller (14023) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top |  |
| 52 | Vigilance Charm (18370) | 2.3 |  |  |  | 2.3 | 2.5 | 2.3 | 2.1 | 2.0 | 2.4 | 2.4 | guide |  |
| 68 | Heart of Noxxion (17744) | 0.8 |  |  |  | 0.8 | 0.6 | 0.8 | 0.6 | 0.3 | 0.5 | 0.4 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 111 | Thunderbrew's Boot Flask (744) | -0.1 |  |  |  | -0.1 | -0.1 | -0.1 | -0.0 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |
| 112 | Ankh of Life (1713) | -0.2 |  |  |  | -0.2 | -0.1 | -0.2 | -0.1 | -0.1 | -0.1 | -0.1 | unvalued: unmodelled use |  |

## mainhand (33 of 594 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 182.8 |  |  | 182.8 | 182.8 | 182.8 | 182.8 | 182.8 | 182.8 | 182.8 | top, current |  |
| 2 | Amalgamation Splitter (280207) | 8.0 |  | 66.4 |  | 74.4 | 78.7 | 74.4 | 81.2 | 76.2 | 80.2 | 76.9 | top |  |
| 3 | Greenhammer (279261) | 7.3 |  | 55.8 |  | 63.1 | 80.3 | 63.1 | 67.5 | 65.1 | 66.2 | 64.4 | top, guide |  |
| 4 | Stormwraith's Talon (278220) | 15.7 |  | 59.1 |  | 74.8 | 80.1 | 74.8 | 75.4 | 72.0 | 76.2 | 72.3 | top |  |
| 5 | Bandalar's Grasp (278209) | 19.9 |  | 41.5 |  | 61.5 | 79.9 | 61.5 | 62.2 | 63.3 | 60.5 | 61.4 | top |  |
| 6 | Dreadmire Hatchet (278227) | 5.5 |  | 71.6 |  | 77.2 | 78.0 | 77.2 | 77.5 | 77.8 | 77.0 | 77.2 | top |  |
| 7 | Deepscar Knucklebreaker (278555) | 6.8 |  | 70.0 |  | 76.8 | 77.8 | 76.8 | 76.4 | 76.2 | 76.2 | 76.3 | top |  |
| 8 | Deathbringer (17068) | 0.0 | 3.9 | 72.0 |  | 75.9 | 75.9 | 75.9 | 75.9 | 75.9 | 75.9 | 75.9 | top |  |
| 9 | Ironfoe (11684) | 0.0 | 24.4 | 51.2 |  | 75.7 | 75.7 | 75.7 | 75.7 | 75.7 | 75.7 | 75.7 | top, guide |  |
| 10 | Beastbreaker (278222) | 4.7 |  | 65.2 |  | 69.8 | 70.7 | 69.8 | 70.3 | 70.6 | 69.6 | 69.8 | top |  |
| 11 | Eskhandar's Right Claw (18203) | 0.0 | 8.4 | 60.0 | 2.0 | 70.4 | 70.4 | 70.4 | 70.4 | 70.4 | 70.4 | 70.4 | top |  |
| 12 | The Tangleclaw (278668) | 24.1 |  | 39.3 |  | 63.5 | 67.3 | 63.5 | 65.2 | 65.4 | 62.5 | 63.3 | top |  |
| 13 | Riftbite (278665) | 0.0 |  | 63.9 |  | 63.9 | 63.9 | 63.9 | 63.9 | 63.9 | 63.9 | 63.9 | top |  |
| 14 | Bagh Nakh (250618) | 6.1 |  | 50.6 |  | 56.6 | 60.3 | 56.6 | 62.6 | 57.9 | 62.2 | 59.0 | top |  |
| 15 | Secare'alas, Edge of Shattering Skies (278461) | 3.2 | 1.9 | 38.0 |  | 43.1 | 62.2 | 43.1 | 43.8 | 44.2 | 42.8 | 43.0 | top |  |
| 16 | Axe of the Deep Woods (811) | 0.0 | 11.4 | 50.7 |  | 62.1 | 62.1 | 62.1 | 62.1 | 62.1 | 62.1 | 62.1 | top |  |
| 17 | Guerrilla's Jagged Mace (271936) | 6.2 |  | 51.7 |  | 58.0 | 59.4 | 58.0 | 59.0 | 59.6 | 57.5 | 57.8 | top |  |
| 18 | Mass of McGowan (13006) | 6.3 |  | 51.2 |  | 57.5 | 58.6 | 57.5 | 58.2 | 58.5 | 57.1 | 57.4 | top |  |
| 19 | Stormstrike Hammer (19104) | 3.5 |  | 53.9 |  | 57.3 | 57.5 | 57.3 | 57.1 | 56.9 | 57.5 | 57.4 | top |  |
| 20 | Lightcrest Hammer (276419) | 0.0 | 14.6 | 42.5 |  | 57.1 | 57.1 | 57.1 | 57.1 | 57.1 | 57.1 | 57.1 | top |  |
| 21 | Cinderedge Crescent (280029) | 8.4 |  | 46.9 |  | 55.2 | 56.8 | 55.2 | 55.3 | 55.4 | 54.5 | 54.8 | top |  |
| 23 | Well Balanced Axe (18347) | 7.0 |  | 43.4 |  | 50.4 | 54.0 | 50.4 | 55.9 | 52.1 | 54.9 | 52.4 | top |  |
| 30 | Hand of Edward the Odd (2243) | 18.6 | 1.4 | 29.6 |  | 49.5 | 52.7 | 49.5 | 50.2 | 50.4 | 48.8 | 49.6 | guide |  |
| 51 | Masterwork Stormhammer (12794) | 0.0 | 4.2 | 41.6 |  | 45.9 | 45.9 | 45.9 | 45.9 | 45.9 | 45.9 | 45.9 | guide |  |
| 54 | Demonfork (12621) | 0.0 |  | 45.4 |  | 45.4 | 45.4 | 45.4 | 45.4 | 45.4 | 45.4 | 45.4 | unvalued: unmodelled chance on hit |  |
| 74 | Hurd Smasher (13198) | 0.0 |  | 39.4 |  | 39.4 | 39.4 | 39.4 | 39.4 | 39.4 | 39.4 | 39.4 | unvalued: unmodelled chance on hit |  |
| 82 | Fist of Stone (17733) | 4.3 |  | 30.9 |  | 35.2 | 36.4 | 35.2 | 36.2 | 36.8 | 34.8 | 35.0 | unvalued: unmodelled chance on hit |  |
| 83 | Serenity (12781) | 0.0 |  | 36.2 |  | 36.2 | 36.2 | 36.2 | 36.2 | 36.2 | 36.2 | 36.2 | unvalued: unmodelled chance on hit |  |
| 100 | Fist of Stone (17943) | 1.4 |  | 30.4 |  | 31.8 | 31.9 | 31.8 | 31.9 | 31.6 | 31.4 | 31.4 | unvalued: unmodelled chance on hit |  |
| 101 | Fist of the Damned (10804) | 0.6 |  | 29.1 |  | 29.6 | 30.6 | 29.6 | 30.4 | 29.9 | 31.6 | 30.1 | unvalued: unmodelled chance on hit |  |
| 140 | Keris of Zul'Serak (12582) | 0.0 | 1.9 | 14.8 |  | 16.6 | 16.6 | 16.6 | 16.6 | 16.6 | 16.6 | 16.6 | guide |  |
| 154 | Julie's Dagger (6660) | 0.0 |  | 7.6 |  | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | unvalued: unmodelled chance on hit |  |
| 159 | Enchanted Azsharite Felbane Dagger (10697) | 1.9 |  | 3.3 |  | 5.2 | 5.3 | 5.2 | 5.0 | 4.9 | 5.2 | 5.2 | unvalued: unmodelled use |  |

## offhand (64 of 2053 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 104.5 |  |  |  | 104.5 | 123.0 | 104.5 | 111.7 | 92.3 | 85.5 | 79.2 | top, top shield, current |  |
| 2 | Bulwark of Lost Seasons (278216) | 102.2 |  |  |  | 102.2 | 109.3 | 102.2 | 112.0 | 91.3 | 90.8 | 78.8 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 100.7 |  |  |  | 100.7 | 108.2 | 100.7 | 110.0 | 89.2 | 95.0 | 79.7 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 101.9 |  |  |  | 101.9 | 106.5 | 101.9 | 107.3 | 89.2 | 83.2 | 77.4 | top, top shield, guide |  |
| 5 | Observer's Shield (18485) | 80.2 |  |  |  | 80.2 | 97.7 | 80.2 | 85.8 | 70.2 | 65.4 | 60.3 | top, top shield |  |
| 6 | The Immovable Object (19321) | 88.5 |  |  |  | 88.5 | 91.3 | 88.5 | 94.8 | 78.5 | 76.3 | 70.0 | top, top shield |  |
| 7 | Draconian Deflector (12602) | 82.9 |  |  |  | 82.9 | 89.9 | 82.9 | 91.7 | 74.0 | 77.2 | 64.8 | top, top shield |  |
| 8 | Sacred Protector (16998) | 83.8 |  |  |  | 83.8 | 87.8 | 83.8 | 90.0 | 74.8 | 68.5 | 63.5 | top, top shield |  |
| 9 | Skullflame Shield (1168) | 81.8 | 1.2 |  |  | 83.0 | 85.1 | 83.0 | 89.4 | 72.2 | 67.7 | 61.8 | top, top shield, guide |  |
| 10 | Darrowshire Strongguard (14002) | 82.4 |  |  |  | 82.4 | 87.0 | 82.4 | 89.4 | 72.6 | 71.7 | 62.8 | top, top shield |  |
| 11 | Rattlecage Buckler (14528) | 82.8 |  |  |  | 82.8 | 86.3 | 82.8 | 89.3 | 73.2 | 68.1 | 62.8 | top, top shield |  |
| 12 | Triumphant Shield of the Monkey (15687, suffix 614) | 78.5 |  |  |  | 78.5 | 83.8 | 78.5 | 88.5 | 70.2 | 69.5 | 62.0 | top |  |
| 13 | Draconian Aegis of the Legion (22336) | 83.0 |  |  |  | 83.0 | 85.8 | 83.0 | 88.4 | 73.0 | 67.7 | 62.5 | top, top shield |  |
| 14 | Masterwork Shield of Blocking (10271, suffix 1678) | 64.7 |  |  |  | 64.7 | 74.2 | 64.7 | 79.3 | 56.5 | 76.9 | 55.0 | top, top shield |  |
| 14 | Masterwork Shield of the Monkey (10271, suffix 612) | 78.2 |  |  |  | 78.2 | 83.3 | 78.2 | 88.0 | 69.7 | 69.2 | 61.6 | top |  |
| 15 | Hyperion Shield of Blocking (10367, suffix 1678) | 64.7 |  |  |  | 64.7 | 74.2 | 64.7 | 79.3 | 56.5 | 76.9 | 55.0 | top, top shield |  |
| 15 | Hyperion Shield of the Monkey (10367, suffix 612) | 78.2 |  |  |  | 78.2 | 83.3 | 78.2 | 88.0 | 69.7 | 69.2 | 61.6 | top |  |
| 16 | Exalted Shield of Blocking (14982, suffix 1677) | 64.7 |  |  |  | 64.7 | 74.2 | 64.7 | 79.3 | 56.5 | 76.9 | 55.0 | top, top shield |  |
| 16 | Exalted Shield of the Monkey (14982, suffix 612) | 78.2 |  |  |  | 78.2 | 83.3 | 78.2 | 88.0 | 69.7 | 69.2 | 61.6 | top |  |
| 17 | Raptorscale Bulwark (280014) | 83.3 |  |  |  | 83.3 | 85.5 | 83.3 | 87.8 | 70.6 | 71.8 | 64.0 | top, top shield |  |
| 18 | Antique Bulwark (281637) | 79.0 |  |  |  | 79.0 | 85.5 | 79.0 | 87.2 | 71.5 | 72.0 | 61.6 | top |  |
| 19 | Crest of Supremacy (10835) | 78.0 |  |  |  | 78.0 | 84.5 | 78.0 | 87.2 | 69.5 | 71.7 | 61.9 | top |  |
| 20 | Mercurial Guard of Blocking (10158, suffix 1677) | 63.6 |  |  |  | 63.6 | 73.2 | 63.6 | 78.2 | 55.6 | 76.0 | 54.2 | top, top shield |  |
| 20 | Mercurial Guard of the Monkey (10158, suffix 612) | 77.0 |  |  |  | 77.0 | 82.2 | 77.0 | 87.0 | 68.8 | 68.2 | 60.8 | top |  |
| 21 | Dreadguard's Protector (18756) | 82.0 |  |  |  | 82.0 | 84.3 | 82.0 | 86.8 | 71.1 | 67.2 | 61.9 | top |  |
| 22 | Intricately Runed Shield (18696) | 81.1 |  |  |  | 81.1 | 83.3 | 81.1 | 86.5 | 71.2 | 70.1 | 64.2 | top, top shield |  |
| 23 | Avalanchion's Stony Hide (18673) | 80.5 |  |  |  | 80.5 | 83.5 | 80.5 | 86.4 | 72.0 | 67.8 | 62.5 | top |  |
| 24 | Husk of Nerub'enkan (13529) | 80.2 |  |  |  | 80.2 | 83.6 | 80.2 | 86.2 | 70.5 | 66.8 | 60.3 | top |  |
| 25 | Burrow Barricade (274418) | 80.1 |  |  |  | 80.1 | 83.3 | 80.1 | 86.0 | 71.5 | 64.8 | 59.9 | top |  |
| 26 | Argent Defender (13243) | 80.2 |  |  |  | 80.2 | 83.0 | 80.2 | 85.8 | 70.8 | 65.1 | 60.0 | top |  |
| 27 | Demon Guard of Blocking (10366, suffix 1675) | 64.8 |  |  |  | 64.8 | 72.3 | 64.8 | 76.7 | 56.3 | 70.8 | 53.4 | top |  |
| 29 | Plague Defiled Buckler (276456) | 79.7 |  |  |  | 79.7 | 82.2 | 79.7 | 84.8 | 69.9 | 64.8 | 59.9 | top |  |
| 32 | Bloodfur Bulwark (280063) | 73.8 |  |  |  | 73.8 | 80.1 | 73.8 | 84.5 | 65.7 | 74.6 | 60.7 | top |  |
| 35 | Heroic Guard of Blocking (15887, suffix 1676) | 63.9 |  |  |  | 63.9 | 71.3 | 63.9 | 75.7 | 55.5 | 70.2 | 52.8 | top |  |
| 39 | Barrier Shield (18499) | 72.5 |  |  |  | 72.5 | 77.6 | 72.5 | 82.4 | 62.6 | 74.5 | 60.0 | top |  |
| 90 | Scepter of Interminable Focus (22329) | 7.4 |  |  |  | 7.4 | 15.8 | 7.4 | 6.3 | 5.2 | 6.7 | 6.7 | top held |  |
| 91 | Skull of Burning Shadows (13524) | 1.2 |  |  |  | 1.2 | 15.6 | 1.2 | 2.5 | 2.0 | 1.8 | 1.5 | top held |  |
| 92 | Cloud Stone (17737) | 2.1 |  |  |  | 2.1 | 13.9 | 2.1 | 1.9 | 2.1 | 1.6 | 1.6 | top held |  |
| 93 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 7.8 |  |  |  | 7.8 | 11.7 | 7.8 | 13.5 | 9.8 | 12.3 | 9.8 | top held |  |
| 94 | Master's Rod of the Monkey (15942, suffix 614) | 7.8 |  |  |  | 7.8 | 11.7 | 7.8 | 13.5 | 9.8 | 12.3 | 9.8 | top held |  |
| 95 | Eternal Rod of the Monkey (15989, suffix 614) | 7.8 |  |  |  | 7.8 | 11.7 | 7.8 | 13.5 | 9.8 | 12.3 | 9.8 | top held |  |
| 96 | Despair's End (278405) | 10.6 |  |  |  | 10.6 | 13.3 | 10.6 | 12.2 | 12.6 | 9.8 | 10.3 | top held |  |
| 97 | Tome of Knowledge (13385) | 9.2 |  |  |  | 9.2 | 12.6 | 9.2 | 13.3 | 10.2 | 12.4 | 10.6 | top held |  |
| 98 | Elegant Scepter of Agility (15940, suffix 267) | 4.7 |  |  |  | 4.7 | 8.3 | 4.7 | 11.1 | 5.3 | 11.3 | 7.5 | top held |  |
| 98 | Elegant Scepter of the Monkey (15940, suffix 611) | 7.2 |  |  |  | 7.2 | 10.6 | 7.2 | 12.2 | 8.9 | 11.2 | 8.8 | top held |  |
| 99 | Bonecaster's Star of Agility (15986, suffix 267) | 4.7 |  |  |  | 4.7 | 8.3 | 4.7 | 11.1 | 5.3 | 11.3 | 7.5 | top held |  |
| 99 | Bonecaster's Star of the Monkey (15986, suffix 611) | 7.2 |  |  |  | 7.2 | 10.6 | 7.2 | 12.2 | 8.9 | 11.2 | 8.8 | top held |  |
| 100 | Astral Orb of Agility (15987, suffix 267) | 4.7 |  |  |  | 4.7 | 8.3 | 4.7 | 11.1 | 5.3 | 11.3 | 7.5 | top held |  |
| 100 | Astral Orb of the Monkey (15987, suffix 611) | 7.2 |  |  |  | 7.2 | 10.6 | 7.2 | 12.2 | 8.9 | 11.2 | 8.8 | top held |  |
| 101 | Resplendent Orb of Agility (15988, suffix 267) | 4.7 |  |  |  | 4.7 | 8.3 | 4.7 | 11.1 | 5.3 | 11.3 | 7.5 | top held |  |
| 101 | Resplendent Orb of the Monkey (15988, suffix 611) | 7.2 |  |  |  | 7.2 | 10.6 | 7.2 | 12.2 | 8.9 | 11.2 | 8.8 | top held |  |
| 102 | Insurgent's Manifesto (271932) | 9.7 |  |  |  | 9.7 | 12.1 | 9.7 | 11.2 | 11.9 | 8.9 | 9.3 | top held |  |
| 103 | Ancient Cornerstone Grimoire (17067) | 9.7 |  |  |  | 9.7 | 12.1 | 9.7 | 10.8 | 10.8 | 9.2 | 9.6 | top held, unvalued: unmodelled use |  |
| 107 | Councillor's Scepter of Agility (15939, suffix 212) | 4.4 |  |  |  | 4.4 | 7.8 | 4.4 | 10.3 | 5.0 | 10.6 | 7.0 | top held |  |
| 109 | Arachnidian Branch of Agility (15985, suffix 212) | 4.4 |  |  |  | 4.4 | 7.8 | 4.4 | 10.3 | 5.0 | 10.6 | 7.0 | top held |  |
| 113 | Insurgent's Manifesto (271933) | 7.7 |  |  |  | 7.7 | 9.7 | 7.7 | 9.1 | 9.6 | 7.1 | 7.5 | top held |  |
| 114 | Tome of the Lost (22253) | 7.8 |  |  |  | 7.8 | 9.6 | 7.8 | 8.7 | 9.0 | 7.3 | 7.7 | top held |  |
| 115 | Brightly Glowing Stone (18523) | 7.4 |  |  |  | 7.4 | 9.1 | 7.4 | 8.6 | 9.4 | 6.8 | 7.2 | top held |  |
| 117 | Faintly Glowing Orb (279912) | 7.0 |  |  |  | 7.0 | 8.7 | 7.0 | 8.3 | 9.1 | 6.5 | 6.8 | top held |  |
| 118 | Obsidian Bauble (18316) | 7.5 |  |  |  | 7.5 | 8.8 | 7.5 | 7.0 | 6.3 | 7.0 | 7.1 | top held |  |
| 121 | Book of the Dead (13353) | 6.0 |  |  |  | 6.0 | 8.1 | 6.0 | 7.2 | 7.0 | 5.7 | 6.0 | unvalued: unmodelled use |  |
| 131 | Furbolg Medicine Pouch (16768) | 4.0 |  |  |  | 4.0 | 5.0 | 4.0 | 4.8 | 5.4 | 3.6 | 3.9 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 1.0 |  |  |  | 1.0 | 1.2 | 1.0 | 1.1 | 1.1 | 0.9 | 1.0 | unvalued: unmodelled use |  |
| 162 | Lapidis Tankard of Tidesippe (4696) | -4.0 |  |  |  | -4.0 | -7.0 | -4.0 | -10.1 | -4.5 | -10.6 | -6.8 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 4.7 |  |  | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |


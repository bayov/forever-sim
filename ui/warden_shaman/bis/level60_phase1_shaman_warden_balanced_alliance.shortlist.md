# Shortlist: shaman_warden_balanced

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `40d5dae30fe78e23f79f`, in 13m7s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.0% (above 8% hit), Defense 351.0 (below 440 Defense), miss+dodge+parry+block 55.6% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 355.0 (below 440 Defense), miss+dodge+parry+block 54.8% (below uncrushable).

Weights per point (the six largest):

- current: Crit 11.8180, Expertise 11.7101, Parry 9.9572, MeleeHaste 8.7876, Dodge 7.9064, Block -4.3475
- below 8% hit: Hit 28.1108, Expertise 15.9235, Crit 13.4189, MeleeHaste 13.1415, Parry 11.7030, Dodge 10.7627
- above 8% hit: Crit 11.8180, Expertise 11.7101, Parry 9.9572, MeleeHaste 8.7876, Dodge 7.9064, Block -4.3475
- below 440 Defense: Parry 9.8745, Dodge 9.3363, Crit 9.0310, MeleeHaste 8.1984, Expertise 7.7391, SpellPenetration 1.7039
- above 440 Defense: MeleeHaste 7.7661, Crit 7.4931, Parry 7.0890, Dodge 5.7417, Expertise 5.3170, Block -3.1690
- below uncrushable: Dodge 21.7721, Parry 21.2114, Expertise 10.8414, Crit 10.3953, Block 8.3849, MeleeHaste 8.3832
- above uncrushable: Parry 13.7165, Dodge 11.3246, Crit 10.4201, MeleeHaste 7.4297, Expertise 6.0394, SpellPenetration 1.1955

## head (39 of 1923 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 65.3 |  |  |  | 65.3 | 124.1 | 65.3 | 98.2 | 69.6 | 85.0 | 68.6 | top |  |
| 2 | Starsong Circlet (278457) | 50.5 |  |  |  | 50.5 | 109.4 | 50.5 | 57.9 | 54.6 | 45.5 | 45.5 | top |  |
| 3 | Spiritcaller Headdress (280963) | 64.2 |  |  | 1.3 | 65.5 | 101.9 | 65.5 | 73.4 | 67.0 | 56.0 | 55.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 4 | Mask of the Unforgiven (13404) | 35.2 |  |  |  | 35.2 | 101.6 | 35.2 | 39.3 | 34.7 | 41.3 | 33.0 | top |  |
| 5 | Thaloruun, Crown of the Wild King (278488) | 79.4 |  |  |  | 79.4 | 99.9 | 79.4 | 90.9 | 68.8 | 89.7 | 74.8 | top, current |  |
| 6 | Helm of the Murkwatch (278417) | 56.7 |  |  |  | 56.7 | 99.7 | 56.7 | 63.3 | 59.8 | 47.7 | 47.9 | top |  |
| 7 | Mask of Festering Madness (278237) | 47.5 |  |  |  | 47.5 | 98.7 | 47.5 | 75.3 | 53.0 | 67.3 | 53.6 | top |  |
| 8 | Spiritcaller Crown (280957) | 75.9 |  |  | 5.5 | 81.3 | 93.2 | 81.3 | 83.2 | 76.7 | 71.0 | 67.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Howling Peak Helm (279515) | 64.2 |  |  |  | 64.2 | 84.8 | 64.2 | 92.9 | 67.5 | 79.5 | 65.6 | top |  |
| 10 | Roostkeeper's Visage (278273) | 66.3 |  |  |  | 66.3 | 87.6 | 66.3 | 75.5 | 68.5 | 80.1 | 61.1 | top |  |
| 11 | Outlaw's Collar (279253) | 66.9 |  |  |  | 66.9 | 86.1 | 66.9 | 86.6 | 69.1 | 77.6 | 67.9 | top |  |
| 12 | Helm of Narv (2245) | 63.1 |  |  |  | 63.1 | 79.4 | 63.1 | 85.0 | 69.7 | 70.2 | 61.5 | top, guide |  |
| 13 | Mask of the Dreadmother (278936) | 57.8 |  |  |  | 57.8 | 80.5 | 57.8 | 81.6 | 66.4 | 83.7 | 63.2 | top |  |
| 14 | Helmet of Ten Storms (16947) | 70.1 |  |  |  | 70.1 | 81.3 | 70.1 | 76.6 | 68.6 | 60.0 | 59.3 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Beaststalker's Cap (16677) | 54.3 |  |  | 4.0 | 58.3 | 74.7 | 58.3 | 80.8 | 62.2 | 68.3 | 58.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Black Dragonscale Helm (252605) | 62.6 |  |  |  | 62.6 | 80.3 | 62.6 | 80.8 | 55.5 | 73.0 | 61.3 | top |  |
| 17 | Dinofrill Casque (280019) | 62.7 |  |  |  | 62.7 | 78.1 | 62.7 | 79.9 | 63.4 | 68.3 | 59.7 | top, guide |  |
| 18 | Face of The Five Thunders (227021) | 66.3 |  |  | 3.1 | 69.4 | 78.9 | 69.4 | 71.5 | 65.6 | 60.3 | 60.2 | top |  |
| 19 | Crown of the Hollow Queen (278615) | 42.2 |  |  |  | 42.2 | 78.5 | 42.2 | 48.1 | 46.5 | 38.9 | 39.5 | top |  |
| 20 | Coif of The Five Thunders (227002) | 64.6 |  |  | 3.1 | 67.7 | 77.3 | 67.7 | 71.0 | 63.1 | 58.9 | 58.2 | top |  |
| 21 | Backwood Helm (18421) | 58.9 |  |  |  | 58.9 | 74.6 | 58.9 | 76.6 | 56.5 | 67.1 | 57.0 | top, guide |  |
| 22 | Phantomspeaker Mask (278450) | 65.7 |  |  |  | 65.7 | 76.4 | 65.7 | 69.3 | 62.8 | 55.2 | 55.1 | top |  |
| 24 | Savage Gladiator Helm (11729) | 51.2 |  |  | 5.9 | 57.1 | 69.1 | 57.1 | 72.8 | 62.0 | 60.2 | 54.3 | top, guide |  |
| 25 | Warbear Helm (252485) | 54.0 |  |  |  | 54.0 | 68.4 | 54.0 | 71.8 | 61.7 | 61.1 | 54.9 | top |  |
| 27 | Crown of Tyranny (13359) | 61.5 |  |  |  | 61.5 | 69.4 | 61.5 | 63.6 | 59.8 | 51.9 | 52.1 | top |  |
| 29 | Crown of The Five Thunders (227013) | 56.8 |  |  | 3.1 | 59.9 | 68.8 | 59.9 | 62.5 | 56.9 | 50.7 | 50.5 | top |  |
| 32 | Shadowcraft Cap (16707) | 40.7 |  |  | 4.0 | 44.7 | 59.2 | 44.7 | 66.0 | 50.3 | 58.1 | 48.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shapeshifter's Helm (270117) | 38.9 |  |  |  | 38.9 | 58.5 | 38.9 | 62.2 | 43.8 | 64.4 | 45.6 | top |  |
| 38 | Moon Guard Warhelm (278524) | 57.6 |  |  |  | 57.6 | 64.2 | 57.6 | 60.4 | 56.0 | 48.5 | 48.2 | top |  |
| 42 | Dreamcaller's Visage (278206) | 54.1 |  |  |  | 54.1 | 63.6 | 54.1 | 61.7 | 58.8 | 45.3 | 45.6 | top |  |
| 43 | Spiritcaller Helmet (280951) | 53.4 |  |  | 0.6 | 54.1 | 62.7 | 54.1 | 60.7 | 55.9 | 44.6 | 44.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Coif of Elements (16667) | 47.5 |  |  | 4.1 | 51.5 | 59.2 | 51.5 | 56.3 | 51.5 | 44.4 | 44.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Defias Enforcer's Mask (287019) | 42.6 |  |  |  | 42.6 | 51.7 | 42.6 | 42.3 | 39.7 | 37.7 | 33.4 | unvalued: set not in the sim |  |
| 96 | Dreadmist Mask (16698) | 30.8 |  |  | 4.1 | 34.9 | 42.3 | 34.9 | 39.1 | 38.1 | 32.0 | 32.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Wildheart Cowl (16720) | 29.8 |  |  | 6.1 | 35.9 | 41.9 | 35.9 | 39.5 | 36.8 | 32.3 | 32.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Crown (16686) | 28.9 |  |  | 4.1 | 33.0 | 40.0 | 33.0 | 36.4 | 34.3 | 30.4 | 30.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Crown (16693) | 27.0 |  |  | 4.1 | 31.1 | 37.9 | 31.1 | 35.1 | 33.7 | 28.4 | 29.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Twilight Cultist Cowl (20408) | 4.4 |  |  |  | 4.4 | 4.5 | 4.4 | 4.7 | 3.8 | 3.1 | 2.9 | unvalued: set not in the sim |  |
| 182 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (50 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 16.3 |  |  |  | 16.3 | 69.3 | 16.3 | 28.5 | 20.4 | 26.1 | 20.5 | top |  |
| 2 | Onyxia Tooth Pendant (18404) | 22.6 |  |  |  | 22.6 | 57.3 | 22.6 | 27.2 | 21.1 | 26.7 | 23.6 | top |  |
| 3 | Locket of Forbidden Love (279498) | 43.7 |  |  |  | 43.7 | 57.2 | 43.7 | 45.8 | 34.4 | 48.8 | 39.4 | top, current |  |
| 4 | Skywarden Pendant (278298) | 18.9 |  |  |  | 18.9 | 55.2 | 18.9 | 29.6 | 19.4 | 29.2 | 22.9 | top |  |
| 5 | Horn of Ve'han (275736) | 11.1 |  |  |  | 11.1 | 54.4 | 11.1 | 16.3 | 15.2 | 19.7 | 13.2 | top |  |
| 6 | Gorget of Remorse (278475) | 32.0 |  |  |  | 32.0 | 54.0 | 32.0 | 29.4 | 27.8 | 30.3 | 25.6 | top |  |
| 7 | Oath of Elune (278538) | 29.1 |  |  |  | 29.1 | 40.5 | 29.1 | 36.8 | 32.7 | 51.1 | 34.4 | top |  |
| 8 | Talisman of Evasion (13177) | 16.7 |  |  |  | 16.7 | 28.9 | 16.7 | 29.1 | 16.7 | 48.9 | 26.0 | top, guide |  |
| 9 | Star of Mystaria (12103) | 8.2 |  |  |  | 8.2 | 47.3 | 8.2 | 9.9 | 10.1 | 7.6 | 8.0 | top |  |
| 10 | Great Bear's Mark (278323) | 33.1 |  |  |  | 33.1 | 45.6 | 33.1 | 35.0 | 31.8 | 40.6 | 29.5 | top |  |
| 11 | King's Covenant (278495) | 12.1 |  |  |  | 12.1 | 45.1 | 12.1 | 12.5 | 12.4 | 11.6 | 12.1 | top |  |
| 12 | Nacreous Shell Necklace (22403) | 12.0 |  |  |  | 12.0 | 43.2 | 12.0 | 13.6 | 13.9 | 11.3 | 11.8 | top |  |
| 13 | Amulet of the Darkmoon (19491) | 24.5 |  |  |  | 24.5 | 36.0 | 24.5 | 42.2 | 28.2 | 40.7 | 31.5 | top, guide |  |
| 14 | Everstaring Abomination Eye (284097) | 10.2 |  |  |  | 10.2 | 41.1 | 10.2 | 12.6 | 13.9 | 9.2 | 9.8 | top |  |
| 15 | Beads of Ogre Might (22150) | 10.6 |  |  |  | 10.6 | 40.5 | 10.6 | 11.5 | 11.9 | 10.1 | 10.4 | top |  |
| 16 | Evil Eye Pendant (18381) | 13.8 |  |  |  | 13.8 | 27.4 | 13.8 | 31.4 | 16.8 | 40.2 | 22.8 | top, guide |  |
| 17 | Pendant of Celerity (22340) | 6.3 |  |  |  | 6.3 | 39.2 | 6.3 | 14.8 | 7.1 | 15.1 | 10.1 | top |  |
| 18 | Verek's Collar (11755) | 18.1 |  |  |  | 18.1 | 25.4 | 18.1 | 22.6 | 18.3 | 37.2 | 22.8 | top, guide |  |
| 19 | Shockseed Amulet (278546) | 31.3 |  |  |  | 31.3 | 36.5 | 31.3 | 32.2 | 30.8 | 29.0 | 29.4 | top |  |
| 20 | Prismatic Pendant of Eluding (12048, suffix 1772) | 13.6 |  |  |  | 13.6 | 20.7 | 13.6 | 22.7 | 12.1 | 35.4 | 20.4 | top |  |
| 20 | Prismatic Pendant of the Beast (12048, suffix 990309) | 16.3 |  |  |  | 16.3 | 22.3 | 16.3 | 24.2 | 19.9 | 21.6 | 18.6 | top |  |
| 20 | Prismatic Pendant of the Monkey (12048, suffix 612) | 14.9 |  |  |  | 14.9 | 22.2 | 14.9 | 26.0 | 18.6 | 23.8 | 18.8 | top |  |
| 21 | Eskhandar's Collar (18205) | 26.0 |  |  | 4.1 | 30.1 | 34.5 | 30.1 | 29.1 | 28.5 | 27.7 | 28.3 | top |  |
| 22 | Sentimental Locket (276740) | 5.4 |  |  |  | 5.4 | 34.2 | 5.4 | 7.6 | 6.4 | 6.5 | 6.0 | top |  |
| 23 | Jungle Necklace of Eluding (12046, suffix 1769) | 12.9 |  |  |  | 12.9 | 19.6 | 12.9 | 21.2 | 11.4 | 33.9 | 19.4 | top |  |
| 24 | Whisperchain Amulet (278453) | 27.5 |  |  |  | 27.5 | 32.7 | 27.5 | 29.7 | 28.5 | 26.0 | 26.3 | top |  |
| 25 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 12.3 |  |  |  | 12.3 | 18.5 | 12.3 | 19.7 | 10.7 | 32.3 | 18.4 | top |  |
| 26 | Swamp Pendant of Eluding (12045, suffix 1768) | 12.3 |  |  |  | 12.3 | 18.5 | 12.3 | 19.7 | 10.7 | 32.3 | 18.4 | top |  |
| 27 | Sentinel's Medallion (19538) | 17.4 |  |  |  | 17.4 | 26.7 | 17.4 | 31.9 | 21.4 | 29.9 | 22.8 | top |  |
| 28 | Riptide Pendant (278933) | 27.6 |  |  |  | 27.6 | 31.7 | 27.6 | 26.0 | 25.1 | 25.7 | 26.2 | top |  |
| 29 | Arctic Pendant of Eluding (12044, suffix 1764) | 11.7 |  |  |  | 11.7 | 17.4 | 11.7 | 18.2 | 10.0 | 30.8 | 17.4 | top |  |
| 30 | Medallion of Grand Marshal Morris (13091) | 11.8 |  |  |  | 11.8 | 22.5 | 11.8 | 19.9 | 16.3 | 30.1 | 16.4 | top |  |
| 31 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 11.0 |  |  |  | 11.0 | 16.3 | 11.0 | 16.7 | 9.3 | 29.3 | 16.4 | top |  |
| 32 | Vermilion Necklace of Eluding (12027, suffix 1760) | 11.0 |  |  |  | 11.0 | 16.3 | 11.0 | 16.7 | 9.3 | 29.3 | 16.4 | top |  |
| 33 | Obsidian Pendant of Eluding (12035, suffix 1760) | 11.0 |  |  |  | 11.0 | 16.3 | 11.0 | 16.7 | 9.3 | 29.3 | 16.4 | top |  |
| 34 | Granite Necklace of Eluding (12036, suffix 1760) | 11.0 |  |  |  | 11.0 | 16.3 | 11.0 | 16.7 | 9.3 | 29.3 | 16.4 | top |  |
| 34 | Granite Necklace of the Monkey (12036, suffix 611) | 14.3 |  |  |  | 14.3 | 21.1 | 14.3 | 24.5 | 17.9 | 22.3 | 17.7 | top |  |
| 35 | Artifact Seeker's Pendant (277202) | 20.3 |  |  |  | 20.3 | 27.3 | 20.3 | 29.3 | 24.3 | 26.5 | 23.1 | top |  |
| 39 | Seed of Unreason (278271) | 23.0 |  |  |  | 23.0 | 26.3 | 23.0 | 20.1 | 17.4 | 21.5 | 21.6 | top |  |
| 40 | Sentinel's Medallion (19539) | 13.9 |  |  |  | 13.9 | 21.3 | 13.9 | 25.5 | 17.1 | 23.9 | 18.2 | top |  |
| 41 | Lady Maye's Pendant (14558) | 19.6 |  |  |  | 19.6 | 24.9 | 19.6 | 22.1 | 22.0 | 18.5 | 19.2 | top |  |
| 42 | Sunprism Pendant (20649) | 13.1 |  |  |  | 13.1 | 20.3 | 13.1 | 24.6 | 16.0 | 23.2 | 17.5 | top |  |
| 43 | Emberfury Talisman (12929) | 20.4 |  |  |  | 20.4 | 23.9 | 20.4 | 19.0 | 18.4 | 18.2 | 18.7 | top |  |
| 45 | Umbrinoth's Heart (278913) | 17.9 |  |  |  | 17.9 | 22.6 | 17.9 | 20.8 | 21.4 | 16.8 | 17.6 | top |  |
| 46 | Seal of the Expedition (271917) | 16.0 |  |  |  | 16.0 | 20.5 | 16.0 | 19.0 | 19.9 | 14.8 | 15.5 | top |  |
| 47 | Orb of the Darkmoon (19426) | 16.4 |  |  |  | 16.4 | 19.9 | 16.4 | 18.6 | 20.1 | 15.2 | 16.1 | top |  |
| 49 | Abyssal War Beads (20695) | 16.2 |  |  |  | 16.2 | 19.6 | 16.2 | 18.5 | 19.8 | 15.0 | 15.7 | top |  |
| 50 | Stormpike Soldier's Pendant (19097) | 15.8 |  |  |  | 15.8 | 19.1 | 15.8 | 18.1 | 19.4 | 14.6 | 15.3 | top |  |
| 51 | Mark of Fordring (15411) | 17.3 |  |  |  | 17.3 | 19.2 | 17.3 | 14.1 | 12.2 | 15.8 | 15.9 | top |  |
| 84 | Lei of Lilies (1315) | 7.5 |  |  |  | 7.5 | 9.9 | 7.5 | 9.6 | 10.6 | 6.8 | 7.3 | unvalued: unmodelled use |  |

## shoulder (47 of 1634 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 53.4 |  |  |  | 53.4 | 99.4 | 53.4 | 74.3 | 55.2 | 62.0 | 52.0 | top |  |
| 2 | Pauldrons of the Hollow God (278431) | 46.0 |  |  |  | 46.0 | 95.0 | 46.0 | 50.2 | 45.2 | 38.2 | 37.9 | top |  |
| 3 | Auroral Epaulets (278607) | 23.6 |  |  |  | 23.6 | 85.7 | 23.6 | 24.9 | 22.4 | 20.2 | 20.1 | top |  |
| 4 | Spiritcaller Spaulders (280956) | 68.0 |  |  | 5.5 | 73.5 | 85.0 | 73.5 | 73.4 | 66.2 | 64.0 | 58.5 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 5 | Theramore Epaulets (271956) | 60.2 |  |  |  | 60.2 | 77.9 | 60.2 | 83.9 | 58.2 | 75.3 | 61.1 | top |  |
| 6 | Deepburn Mantle (278946) | 35.7 |  |  |  | 35.7 | 83.2 | 35.7 | 35.3 | 34.1 | 31.3 | 32.0 | top |  |
| 7 | Highlander's Chain Pauldrons (20055) | 55.6 |  |  | 3.7 | 59.2 | 75.7 | 59.2 | 81.5 | 62.1 | 69.0 | 58.7 | top |  |
| 8 | Skullforged Pauldrons (278925) | 54.7 |  |  |  | 54.7 | 71.1 | 54.7 | 77.7 | 55.4 | 66.1 | 54.3 | top |  |
| 9 | Pauldrons of The Five Thunders (227003) | 40.4 |  |  | 3.1 | 43.5 | 77.2 | 43.5 | 47.3 | 43.7 | 36.5 | 36.3 | top |  |
| 10 | Spaulders of Lost Paths (278421) | 35.5 |  |  |  | 35.5 | 75.6 | 35.5 | 53.9 | 39.3 | 46.7 | 37.7 | top |  |
| 11 | Dreamless Sky Epaulets (278441) | 29.7 |  |  |  | 29.7 | 75.3 | 29.7 | 32.9 | 31.8 | 26.7 | 27.4 | top |  |
| 12 | Skyhowl Spaulder (278959) | 42.4 |  |  |  | 42.4 | 74.5 | 42.4 | 46.7 | 39.2 | 36.2 | 34.7 | top |  |
| 13 | Mantle of the Greatstag (278212) | 48.3 |  |  |  | 48.3 | 69.4 | 48.3 | 69.7 | 56.6 | 74.1 | 53.6 | top |  |
| 14 | Savage Gladiator Shoulders (277117) | 35.6 |  |  | 5.9 | 41.4 | 73.8 | 41.4 | 45.0 | 42.7 | 35.2 | 35.0 | top |  |
| 15 | Twin Fang Mantle (278660) | 45.4 |  |  |  | 45.4 | 72.0 | 45.4 | 60.8 | 48.0 | 53.7 | 46.8 | top |  |
| 16 | Spiritcaller Mantle (280962) | 62.0 |  |  | 1.3 | 63.3 | 71.9 | 63.3 | 65.3 | 59.5 | 52.9 | 52.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Highlander's Leather Shoulders (20059) | 49.2 |  |  | 3.7 | 52.9 | 66.0 | 52.9 | 71.9 | 55.6 | 62.1 | 52.9 | top |  |
| 18 | Theramore Pauldrons (271955) | 48.7 |  |  |  | 48.7 | 66.1 | 48.7 | 71.7 | 48.4 | 67.2 | 53.6 | top |  |
| 19 | Highlander's Mail Pauldrons (20056) | 53.9 |  |  | 1.9 | 55.8 | 68.1 | 55.8 | 69.6 | 57.6 | 57.2 | 51.9 | top |  |
| 20 | Truestrike Shoulders (12927) | 22.0 |  |  |  | 22.0 | 66.9 | 22.0 | 24.0 | 22.8 | 18.6 | 18.6 | top |  |
| 21 | Highlander's Lizardhide Shoulders (20060) | 50.2 |  |  | 1.9 | 52.2 | 64.2 | 52.2 | 66.6 | 54.0 | 56.1 | 50.0 | top |  |
| 22 | Spaulders of The Five Thunders (227019) | 52.3 |  |  | 3.1 | 55.4 | 64.8 | 55.4 | 54.9 | 48.4 | 47.9 | 42.7 | top |  |
| 23 | Stratholme Militia Shoulderguard (18742) | 42.0 |  |  |  | 42.0 | 55.9 | 42.0 | 63.8 | 43.4 | 55.3 | 43.6 | top |  |
| 24 | Spiritcaller Mantle (276540) | 54.5 |  |  | 1.3 | 55.8 | 63.3 | 55.8 | 57.2 | 52.0 | 46.6 | 46.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Spiritcaller Spaulders (273934) | 50.7 |  |  | 5.5 | 56.2 | 62.9 | 56.2 | 60.6 | 57.1 | 48.5 | 48.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Bone Golem Shoulders (18686) | 43.1 |  |  |  | 43.1 | 56.4 | 43.1 | 62.6 | 43.9 | 53.5 | 43.4 | top, guide |  |
| 28 | Beaststalker's Mantle (16679) | 41.7 |  |  | 4.0 | 45.6 | 56.2 | 45.6 | 59.6 | 48.5 | 48.6 | 42.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Demondash Spaulders (18320) | 42.1 |  |  |  | 42.1 | 52.6 | 42.1 | 57.4 | 44.0 | 48.3 | 40.9 | top |  |
| 31 | Gravesilk Mantle (278942) | 49.0 |  |  |  | 49.0 | 57.1 | 49.0 | 55.2 | 51.7 | 40.7 | 40.8 | top |  |
| 32 | Golem Fitted Pauldrons (22212) | 41.6 |  |  |  | 41.6 | 52.8 | 41.6 | 57.0 | 44.7 | 46.7 | 40.0 | top |  |
| 33 | Mantle of Malignant Ascension (279482) | 48.7 |  |  |  | 48.7 | 56.8 | 48.7 | 49.5 | 46.2 | 42.6 | 43.1 | top |  |
| 34 | Theramore Shoulderguards (272957) | 47.9 |  |  |  | 47.9 | 55.7 | 47.9 | 52.6 | 47.6 | 40.3 | 40.0 | top |  |
| 35 | Spiritcaller Epaulets (280944) | 47.6 |  |  | 0.6 | 48.2 | 55.2 | 48.2 | 53.4 | 48.9 | 39.5 | 39.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 36 | Sunken Spaulders (278442) | 46.3 |  |  |  | 46.3 | 54.8 | 46.3 | 47.7 | 44.0 | 40.3 | 40.7 | top |  |
| 37 | Shadowcraft Spaulders (16708) | 29.9 |  |  | 4.0 | 33.9 | 52.2 | 33.9 | 54.7 | 36.8 | 50.0 | 38.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Wyrmtongue Shoulders (13358) | 31.7 |  |  |  | 31.7 | 45.0 | 31.7 | 53.6 | 34.9 | 48.5 | 36.9 | top |  |
| 45 | Diemetradon Scale Spaulders (279903) | 45.6 |  |  |  | 45.6 | 51.7 | 45.6 | 48.7 | 46.2 | 37.6 | 37.7 | top |  |
| 50 | Pauldrons of Elements (16669) | 40.4 |  |  | 4.1 | 44.4 | 50.5 | 44.4 | 49.6 | 44.9 | 38.2 | 37.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Stormshroud Shoulders (15058) | 38.1 |  |  | 1.0 | 39.1 | 46.4 | 39.1 | 40.4 | 34.7 | 48.1 | 37.8 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Spiritcaller Epaulets (273938) | 41.3 |  |  | 0.6 | 41.9 | 48.0 | 41.9 | 46.5 | 42.6 | 34.3 | 34.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 61 | Mantle of The Five Thunders (227011) | 36.9 |  |  | 3.1 | 40.0 | 45.6 | 40.0 | 44.3 | 40.4 | 33.2 | 32.8 | set partner |  |
| 87 | Wildheart Spaulders (16718) | 25.5 |  |  | 6.1 | 31.7 | 36.9 | 31.7 | 34.8 | 32.6 | 28.2 | 28.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Mantle (16701) | 25.6 |  |  | 4.1 | 29.7 | 35.4 | 29.7 | 33.1 | 32.7 | 27.0 | 27.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Defias Enforcer's Shoulderpads (276741) | 30.2 |  |  |  | 30.2 | 34.4 | 30.2 | 31.2 | 29.7 | 26.1 | 26.3 | unvalued: set not in the sim |  |
| 112 | Magister's Mantle (16689) | 21.0 |  |  | 4.1 | 25.0 | 29.9 | 25.0 | 27.3 | 25.5 | 23.0 | 23.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Devout Mantle (16695) | 17.2 |  |  | 4.1 | 21.3 | 25.6 | 21.3 | 23.5 | 21.4 | 19.6 | 19.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 175 | Twilight Cultist Mantle (20406) | 4.1 |  |  |  | 4.1 | 4.2 | 4.1 | 4.3 | 3.5 | 2.9 | 2.7 | unvalued: set not in the sim |  |

## back (32 of 1460 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 22.8 |  |  |  | 22.8 | 70.1 | 22.8 | 40.1 | 26.5 | 36.9 | 28.1 | top |  |
| 2 | Eskhandar's Pelt (18204) | 26.7 |  |  | 4.1 | 30.7 | 62.9 | 30.7 | 29.7 | 28.2 | 27.5 | 27.8 | top |  |
| 3 | Regent's Veil (278550) | 26.1 |  |  |  | 26.1 | 62.6 | 26.1 | 32.5 | 32.1 | 31.1 | 26.2 | top |  |
| 4 | Cloak of the Unerring (278412) | 25.1 |  |  |  | 25.1 | 59.6 | 25.1 | 32.9 | 27.5 | 29.5 | 26.3 | top |  |
| 5 | Astral Veil (278539) | 22.4 |  |  |  | 22.4 | 57.9 | 22.4 | 24.9 | 24.8 | 20.2 | 20.9 | top |  |
| 6 | Shifting Cloak (18511) | 28.3 |  |  |  | 28.3 | 41.1 | 28.3 | 45.9 | 29.3 | 55.6 | 36.8 | top, guide |  |
| 7 | Cloak of the Verdant Conclave (278446) | 39.4 |  |  |  | 39.4 | 55.1 | 39.4 | 39.6 | 32.7 | 49.5 | 32.2 | top, current |  |
| 8 | Decayer's Drape (278270) | 21.8 |  |  |  | 21.8 | 52.8 | 21.8 | 25.8 | 23.6 | 20.5 | 20.1 | top |  |
| 9 | Stalwart Cloak (272415) | 20.0 |  |  |  | 20.0 | 51.3 | 20.0 | 22.9 | 22.6 | 16.3 | 16.5 | top |  |
| 10 | Howler's Furs (272414) | 15.5 |  |  |  | 15.5 | 45.7 | 15.5 | 16.7 | 16.4 | 13.9 | 14.1 | top |  |
| 11 | Arcanoweave Cloak (272411) | 12.1 |  |  |  | 12.1 | 42.3 | 12.1 | 12.8 | 11.8 | 10.9 | 11.0 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 29.4 |  |  |  | 29.4 | 39.2 | 29.4 | 41.3 | 32.2 | 37.3 | 32.2 | top |  |
| 13 | Phantom Commander Cloak (278259) | 20.2 |  |  |  | 20.2 | 31.4 | 20.2 | 39.9 | 21.2 | 39.4 | 27.6 | top |  |
| 14 | Cloak of Wild Majesty (280205) | 29.5 |  |  |  | 29.5 | 38.9 | 29.5 | 32.9 | 31.2 | 27.0 | 27.2 | top |  |
| 15 | Drape of the Black Thorn (278215) | 32.4 |  |  |  | 32.4 | 37.4 | 32.4 | 31.8 | 30.6 | 28.8 | 29.3 | top |  |
| 16 | Shadow Prowler's Cloak (22269) | 20.4 |  |  |  | 20.4 | 30.0 | 20.4 | 35.8 | 23.7 | 32.9 | 25.1 | top |  |
| 17 | Stoneskin Gargoyle Cape (13397) | 26.0 |  |  |  | 26.0 | 33.1 | 26.0 | 35.4 | 29.2 | 30.2 | 26.4 | top, guide |  |
| 18 | Cloak of the Tidemistress (276737) | 17.2 |  |  |  | 17.2 | 34.2 | 17.2 | 19.8 | 19.8 | 14.2 | 14.4 | top |  |
| 19 | Sapphiron Drape (17078) | 28.2 |  |  |  | 28.2 | 33.4 | 28.2 | 28.7 | 28.2 | 24.8 | 25.4 | top |  |
| 20 | Fel Cape (279269) | 28.1 |  |  |  | 28.1 | 33.2 | 28.1 | 28.3 | 27.7 | 24.4 | 25.0 | top |  |
| 21 | Predator's Shroud (287044) | 22.1 |  |  |  | 22.1 | 29.6 | 22.1 | 32.3 | 26.0 | 28.1 | 24.1 | top |  |
| 22 | Cloak of Flames (3475) | 3.5 |  |  |  | 3.5 | 31.7 | 3.5 | 3.7 | 3.0 | 2.5 | 2.3 | top |  |
| 23 | Blisterbane Wrap (12552) | 16.0 |  |  |  | 16.0 | 24.2 | 16.0 | 31.1 | 18.6 | 28.9 | 21.0 | top |  |
| 25 | Redoubt Cloak (18495) | 19.5 |  |  |  | 19.5 | 29.2 | 19.5 | 27.1 | 25.0 | 30.6 | 21.3 | top, guide |  |
| 26 | The Emperor's New Cape (11930) | 20.8 |  |  |  | 20.8 | 28.1 | 20.8 | 30.6 | 25.5 | 25.8 | 22.3 | top, guide |  |
| 27 | Chromatic Cloak (18509) | 26.1 |  |  |  | 26.1 | 30.5 | 26.1 | 28.5 | 26.0 | 24.2 | 23.9 | top |  |
| 28 | Cape of the Black Baron (13340) | 16.8 |  |  |  | 16.8 | 24.3 | 16.8 | 29.5 | 16.9 | 29.1 | 21.3 | top |  |
| 29 | Cloak of the Honor Guard (20073) | 22.5 |  |  |  | 22.5 | 27.8 | 22.5 | 28.5 | 24.5 | 25.1 | 22.9 | top |  |
| 38 | Blackveil Cape (11626) | 14.1 |  |  |  | 14.1 | 21.1 | 14.1 | 26.1 | 14.5 | 25.8 | 18.5 | top |  |
| 40 | Cloak of Earth and Sky (279270) | 21.2 |  |  |  | 21.2 | 25.4 | 21.2 | 24.5 | 25.7 | 18.8 | 19.7 | top |  |
| 41 | Bloodmoon Cloak (12967) | 19.1 |  |  |  | 19.1 | 25.5 | 19.1 | 23.9 | 24.3 | 22.1 | 18.5 | top |  |
| 42 | Phantasmal Cloak (18689) | 22.2 |  |  |  | 22.2 | 25.1 | 22.2 | 24.3 | 23.4 | 19.3 | 19.4 | top |  |

## chest (39 of 2521 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 51.1 |  |  |  | 51.1 | 130.6 | 51.1 | 80.1 | 45.0 | 79.5 | 54.2 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 89.9 |  |  |  | 89.9 | 113.1 | 89.9 | 115.1 | 86.3 | 100.7 | 86.5 | top, current |  |
| 3 | Wildfang Chainmail (278544) | 66.4 |  |  |  | 66.4 | 112.9 | 66.4 | 91.7 | 67.6 | 76.5 | 64.1 | top |  |
| 4 | Ritualforged Breastplate (280210) | 72.6 |  |  |  | 72.6 | 110.0 | 72.6 | 78.4 | 72.6 | 61.6 | 61.3 | top |  |
| 5 | Blightbark Hauberk (278251) | 56.7 |  |  |  | 56.7 | 109.5 | 56.7 | 62.4 | 57.3 | 46.5 | 46.2 | top |  |
| 6 | Tunic of the Restless (278449) | 52.5 |  |  |  | 52.5 | 109.1 | 52.5 | 86.1 | 60.0 | 75.2 | 59.2 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 65.3 |  |  |  | 65.3 | 108.6 | 65.3 | 79.3 | 61.1 | 74.3 | 65.2 | top |  |
| 8 | Furbolg Rib Protector (280084) | 48.2 |  |  |  | 48.2 | 103.8 | 48.2 | 69.3 | 50.5 | 57.8 | 47.1 | top, guide |  |
| 9 | Breastplate of Bloodthirst (12757) | 55.3 |  |  |  | 55.3 | 102.3 | 55.3 | 83.8 | 60.2 | 75.7 | 61.3 | top |  |
| 10 | Spiritcaller Armor (280955) | 84.6 |  |  | 5.5 | 90.1 | 100.8 | 90.1 | 92.9 | 84.6 | 77.3 | 76.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Onyxia Scale Breastplate (15141) | 83.5 |  |  |  | 83.5 | 99.4 | 83.5 | 99.1 | 78.0 | 83.3 | 74.4 | top |  |
| 12 | Dawn Armor (252483) | 48.1 |  |  |  | 48.1 | 96.0 | 48.1 | 77.8 | 44.9 | 75.5 | 56.2 | top |  |
| 13 | Savage Gladiator Chain (11726) | 74.0 |  |  | 5.9 | 79.9 | 94.0 | 79.9 | 91.9 | 74.8 | 81.5 | 73.9 | top, guide |  |
| 14 | Robe of Withered Boughs (278236) | 31.3 |  |  |  | 31.3 | 93.2 | 31.3 | 34.3 | 33.6 | 27.9 | 28.6 | top |  |
| 15 | Dreambound Husk (278429) | 62.6 |  |  |  | 62.6 | 85.6 | 62.6 | 85.5 | 68.4 | 91.2 | 67.8 | top |  |
| 16 | Spiritcaller Embrace (280961) | 78.2 |  |  | 1.3 | 79.5 | 90.3 | 79.5 | 83.3 | 75.9 | 66.1 | 65.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Beaststalker's Tunic (16674) | 60.5 |  |  | 4.0 | 64.5 | 80.9 | 64.5 | 87.3 | 66.1 | 74.3 | 63.1 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Breastplate of the Drowned Moon (278931) | 76.5 |  |  |  | 76.5 | 87.0 | 76.5 | 77.5 | 68.8 | 64.1 | 63.6 | top |  |
| 19 | Chain of the Dark Elder (278314) | 68.7 |  |  |  | 68.7 | 82.8 | 68.7 | 86.9 | 64.0 | 76.7 | 65.8 | top |  |
| 20 | Chain of The Five Thunders (227024) | 73.0 |  |  | 3.1 | 76.1 | 85.9 | 76.1 | 78.4 | 71.5 | 65.4 | 65.1 | top |  |
| 21 | Ogre Forged Hauberk (18530) | 67.1 |  |  |  | 67.1 | 83.2 | 67.1 | 85.4 | 63.6 | 75.0 | 64.2 | top, guide |  |
| 22 | Shadowcraft Tunic (16721) | 38.6 |  |  | 4.0 | 42.6 | 80.9 | 42.6 | 68.1 | 46.8 | 61.0 | 47.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Scales of the Devourer (282027) | 61.3 |  |  |  | 61.3 | 73.7 | 61.3 | 77.6 | 63.1 | 64.8 | 57.4 | top |  |
| 26 | Spiritcaller Breastplate (280950) | 64.2 |  |  | 0.6 | 64.8 | 74.3 | 64.8 | 72.0 | 65.7 | 53.0 | 52.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Breastplate of the Chosen (13090) | 57.4 |  |  |  | 57.4 | 70.5 | 57.4 | 74.0 | 57.7 | 61.4 | 53.6 | top |  |
| 28 | Tunic of The Five Thunders (227016) | 61.9 |  |  | 3.1 | 65.0 | 73.9 | 65.0 | 67.8 | 61.2 | 54.3 | 53.9 | top |  |
| 29 | Bloodmail Hauberk (14611) | 55.6 |  |  | 7.3 | 63.0 | 72.5 | 63.0 | 69.3 | 60.5 | 68.7 | 57.6 | top |  |
| 30 | Royal Decorated Armor (11820) | 56.5 |  |  |  | 56.5 | 68.7 | 56.5 | 72.4 | 60.6 | 58.2 | 52.1 | top |  |
| 34 | Vest of The Five Thunders (227004) | 59.8 |  |  | 3.1 | 63.0 | 71.6 | 63.0 | 70.9 | 62.4 | 54.3 | 53.0 | top |  |
| 39 | Vest of Elements (16666) | 55.0 |  |  | 4.1 | 59.0 | 66.6 | 59.0 | 64.8 | 58.6 | 50.3 | 49.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Songbird Blouse (13378) | 46.2 |  |  |  | 46.2 | 62.8 | 46.2 | 63.6 | 52.4 | 63.4 | 48.8 | top |  |
| 52 | Defias Enforcer's Chest (287020) | 39.9 |  |  |  | 39.9 | 53.5 | 39.9 | 60.9 | 42.3 | 55.5 | 44.3 | unvalued: set not in the sim |  |
| 82 | Stormshroud Armor (15056) | 42.9 |  |  | 1.0 | 43.9 | 50.4 | 43.9 | 40.5 | 31.5 | 51.7 | 40.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 101 | Dreadmist Robe (16700) | 34.0 |  |  | 4.1 | 38.1 | 45.8 | 38.1 | 44.5 | 42.2 | 35.0 | 35.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Wildheart Vest (16706) | 31.5 |  |  | 6.1 | 37.6 | 44.1 | 37.6 | 42.1 | 39.3 | 33.0 | 33.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Dragonscale Breastplate (8367) | 35.4 |  |  |  | 35.4 | 38.6 | 35.4 | 40.7 | 36.6 | 28.1 | 26.6 | unvalued: unmodelled use |  |
| 122 | Magister's Robes (16688) | 28.7 |  |  | 4.1 | 32.7 | 39.5 | 32.7 | 36.2 | 33.9 | 29.9 | 30.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Robe (16690) | 28.3 |  |  | 4.1 | 32.3 | 39.2 | 32.3 | 36.4 | 34.7 | 29.3 | 29.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 235 | Twilight Cultist Robe (20407) | 5.4 |  |  |  | 5.4 | 5.6 | 5.4 | 5.7 | 4.6 | 3.8 | 3.5 | unvalued: set not in the sim |  |

## wrist (43 of 1494 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 40.5 |  |  |  | 40.5 | 82.2 | 40.5 | 60.2 | 42.9 | 52.0 | 42.3 | top, current |  |
| 2 | Nightwarden Bindings (278977) | 26.5 |  |  |  | 26.5 | 80.0 | 26.5 | 44.8 | 29.8 | 40.6 | 31.1 | top |  |
| 3 | Stillwind's Bindings (278502) | 25.0 |  |  |  | 25.0 | 62.8 | 25.0 | 40.1 | 28.3 | 35.4 | 28.0 | top |  |
| 4 | Slashclaw Bracers (13211) | 20.5 |  |  |  | 20.5 | 54.0 | 20.5 | 28.6 | 21.6 | 23.1 | 19.3 | top, guide |  |
| 5 | Bracers of Unending Watch (278978) | 42.5 |  |  |  | 42.5 | 53.6 | 42.5 | 46.7 | 42.6 | 36.8 | 36.5 | top |  |
| 6 | Astral Bindings (278300) | 39.2 |  |  |  | 39.2 | 52.8 | 39.2 | 43.0 | 38.6 | 46.8 | 34.5 | top |  |
| 7 | Time-Forgotten Bindings (287041) | 21.1 |  |  |  | 21.1 | 52.3 | 21.1 | 24.1 | 23.2 | 16.9 | 17.0 | top |  |
| 8 | Dreamsap Wristguards (278542) | 19.8 |  |  |  | 19.8 | 51.8 | 19.8 | 22.2 | 21.0 | 17.3 | 17.5 | top |  |
| 9 | Blackmist Armguards (12966) | 19.7 |  |  |  | 19.7 | 51.3 | 19.7 | 24.1 | 23.4 | 18.0 | 18.0 | top |  |
| 10 | Vambraces of Echoing Stone (279494) | 43.8 |  |  |  | 43.8 | 49.6 | 43.8 | 43.7 | 39.8 | 37.1 | 37.1 | top |  |
| 11 | Sky-Shorn Bracers (278473) | 32.7 |  |  |  | 32.7 | 43.2 | 32.7 | 47.8 | 32.8 | 41.4 | 33.3 | top |  |
| 12 | Moonwake Bands (278210) | 16.0 |  |  |  | 16.0 | 47.3 | 16.0 | 18.4 | 18.9 | 14.2 | 14.8 | top |  |
| 13 | Forest Stalker's Bracers (19587) | 29.4 |  |  |  | 29.4 | 40.6 | 29.4 | 47.0 | 31.6 | 44.0 | 34.4 | top |  |
| 14 | Snowdrift Bindings (278321) | 38.5 |  |  |  | 38.5 | 45.3 | 38.5 | 40.9 | 37.3 | 32.8 | 32.9 | top |  |
| 15 | Beaststalker's Bindings (16681) | 26.2 |  |  | 4.0 | 30.1 | 39.3 | 30.1 | 45.0 | 32.0 | 39.7 | 32.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bracers of Natural Order (278458) | 38.2 |  |  |  | 38.2 | 43.5 | 38.2 | 41.2 | 38.4 | 33.4 | 33.3 | top |  |
| 17 | Black Court Bindings (279047) | 13.1 |  |  |  | 13.1 | 43.5 | 13.1 | 15.2 | 15.4 | 10.9 | 11.8 | top |  |
| 18 | Bands of the Abyss (278435) | 26.7 |  |  |  | 26.7 | 36.9 | 26.7 | 42.8 | 28.9 | 39.2 | 30.7 | top |  |
| 19 | Bracers of Elsewhere (278943) | 37.2 |  |  |  | 37.2 | 42.1 | 37.2 | 42.7 | 38.1 | 32.7 | 31.9 | top |  |
| 20 | Forest Stalker's Bracers (19589) | 25.6 |  |  |  | 25.6 | 35.6 | 25.6 | 41.4 | 27.6 | 38.7 | 30.2 | top |  |
| 21 | Tranquil Wristguards (279256) | 35.2 |  |  |  | 35.2 | 40.4 | 35.2 | 38.4 | 36.0 | 30.7 | 30.7 | top, guide |  |
| 22 | Shadowcraft Bracers (16710) | 20.0 |  |  | 4.0 | 23.9 | 32.7 | 23.9 | 38.3 | 26.4 | 35.2 | 27.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Bands of The Five Thunders (227017) | 30.6 |  |  | 3.1 | 33.7 | 38.1 | 33.7 | 36.4 | 34.2 | 29.5 | 29.5 | top |  |
| 24 | Rubicund Armguards (11679) | 27.4 |  |  |  | 27.4 | 34.9 | 27.4 | 37.4 | 30.4 | 30.5 | 26.6 | top, guide |  |
| 25 | Bindings of Elements (16671) | 20.6 |  |  | 4.1 | 24.7 | 36.5 | 24.7 | 27.2 | 25.2 | 21.0 | 20.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Marksman Bands (18296) | 24.1 |  |  |  | 24.1 | 31.9 | 24.1 | 36.4 | 25.8 | 31.1 | 24.9 | top |  |
| 27 | Bindings of The Five Thunders (227001) | 29.1 |  |  | 3.1 | 32.2 | 36.4 | 32.2 | 36.2 | 32.4 | 28.4 | 27.8 | top |  |
| 28 | Stormroot Bindings (278213) | 31.7 |  |  |  | 31.7 | 36.1 | 31.7 | 34.6 | 32.5 | 26.6 | 26.7 | top |  |
| 29 | Satyrhide Armbands (270125) | 22.8 |  |  |  | 22.8 | 31.1 | 22.8 | 35.8 | 22.1 | 32.0 | 24.5 | top |  |
| 30 | Blackmaw Bindings (287030) | 22.9 |  |  |  | 22.9 | 30.5 | 22.9 | 35.7 | 22.7 | 32.0 | 24.5 | top |  |
| 31 | Lordly Armguards (13135) | 27.2 |  |  |  | 27.2 | 33.9 | 27.2 | 35.6 | 28.0 | 29.8 | 26.1 | top |  |
| 37 | Windtalker's Wristguards (19582) | 30.1 |  |  |  | 30.1 | 33.9 | 30.1 | 32.3 | 29.3 | 25.7 | 25.5 | top |  |
| 41 | Rootsilk Cuffs (279511) | 28.5 |  |  |  | 28.5 | 33.6 | 28.5 | 31.9 | 30.3 | 24.2 | 24.4 | top |  |
| 42 | Deepfury Bracers (13120) | 19.3 |  |  |  | 19.3 | 27.5 | 19.3 | 33.0 | 20.6 | 30.9 | 23.2 | top |  |
| 43 | Spiritbound Wristguards (278257) | 28.0 |  |  |  | 28.0 | 32.5 | 28.0 | 31.4 | 29.1 | 23.2 | 23.2 | top |  |
| 44 | Bracers of the Unmade King (280208) | 27.0 |  |  |  | 27.0 | 32.4 | 27.0 | 31.6 | 30.3 | 25.2 | 25.4 | top |  |
| 48 | Magistrate's Cuffs (18726) | 21.5 |  |  |  | 21.5 | 31.2 | 21.5 | 29.1 | 26.7 | 32.0 | 22.6 | top |  |
| 51 | Demon Howl Wristguards (18394) | 26.9 |  |  |  | 26.9 | 30.9 | 26.9 | 30.3 | 29.7 | 22.3 | 22.5 | top |  |
| 53 | Bracers of The Five Thunders (227009) | 23.5 |  |  | 3.1 | 26.6 | 30.4 | 26.6 | 29.4 | 27.2 | 22.5 | 22.4 | set partner |  |
| 84 | Dreadmist Bracers (16703) | 16.5 |  |  | 4.1 | 20.5 | 24.6 | 20.5 | 23.0 | 22.8 | 18.9 | 19.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Wildheart Bracers (16714) | 14.3 |  |  | 6.1 | 20.5 | 23.0 | 20.5 | 21.3 | 19.0 | 19.0 | 18.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Magister's Bindings (16683) | 14.8 |  |  | 4.1 | 18.8 | 22.2 | 18.8 | 21.6 | 19.7 | 17.8 | 17.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Bracers (16697) | 12.4 |  |  | 4.1 | 16.4 | 19.5 | 16.4 | 18.4 | 18.0 | 15.1 | 15.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (46 of 1763 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 39.0 |  |  |  | 39.0 | 102.7 | 39.0 | 42.9 | 40.2 | 34.7 | 34.9 | top |  |
| 2 | Legionmaster's Handgrips (278988) | 54.6 |  |  |  | 54.6 | 94.4 | 54.6 | 57.1 | 51.0 | 46.5 | 45.7 | top |  |
| 3 | Gloves of Bitter Service (278464) | 45.6 |  |  |  | 45.6 | 93.1 | 45.6 | 52.0 | 44.8 | 60.2 | 42.5 | top |  |
| 4 | Thunderwake Handguards (278510) | 43.7 |  |  |  | 43.7 | 89.8 | 43.7 | 48.5 | 46.2 | 36.7 | 36.9 | top |  |
| 5 | Spiritcaller Grips (280952) | 49.7 |  |  | 5.5 | 55.1 | 89.5 | 55.1 | 58.8 | 54.8 | 47.9 | 47.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 6 | Talons of the Iron Raven (279503) | 62.5 |  |  |  | 62.5 | 85.6 | 62.5 | 70.0 | 53.1 | 79.4 | 54.9 | top, current |  |
| 7 | Voone's Vice Grips (13963) | 33.1 |  |  |  | 33.1 | 83.2 | 33.1 | 44.3 | 35.7 | 35.4 | 30.7 | top, guide |  |
| 8 | Spiritcaller Gloves (280958) | 43.9 |  |  | 1.3 | 45.2 | 79.9 | 45.2 | 49.9 | 46.3 | 37.6 | 37.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 9 | Skyfury Gauntlets (20133) | 43.8 |  |  |  | 43.8 | 77.3 | 43.8 | 44.2 | 40.6 | 36.2 | 36.1 | top |  |
| 10 | Longwatch Handguards (278205) | 52.2 |  |  |  | 52.2 | 69.1 | 52.2 | 74.2 | 46.9 | 69.2 | 54.7 | top |  |
| 11 | Mourning Handguards (279257) | 51.4 |  |  |  | 51.4 | 67.7 | 51.4 | 74.1 | 55.0 | 63.1 | 52.5 | top, guide |  |
| 12 | Gauntlets of The Five Thunders (227006) | 34.8 |  |  | 3.1 | 37.9 | 71.8 | 37.9 | 41.9 | 39.0 | 32.2 | 32.2 | top |  |
| 13 | Starbreaker Gauntlets (278496) | 63.1 |  |  |  | 63.1 | 70.7 | 63.1 | 63.2 | 56.9 | 55.1 | 54.5 | top |  |
| 14 | Spiritcaller Gloves (276539) | 38.1 |  |  | 1.3 | 39.4 | 70.4 | 39.4 | 43.5 | 40.4 | 32.8 | 32.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Gloves of Stolen Divinity (280209) | 50.5 |  |  |  | 50.5 | 65.8 | 50.5 | 68.8 | 49.2 | 65.1 | 54.0 | top |  |
| 16 | Theramore Gloves (271948) | 42.6 |  |  |  | 42.6 | 59.2 | 42.6 | 68.4 | 47.0 | 62.9 | 49.5 | top |  |
| 17 | Godhunter Grips (278390) | 41.3 |  |  |  | 41.3 | 68.4 | 41.3 | 60.2 | 44.6 | 54.6 | 45.1 | top |  |
| 18 | Gauntlets of Deftness (22410) | 43.3 |  |  |  | 43.3 | 56.5 | 43.3 | 63.6 | 44.5 | 54.2 | 43.5 | top, guide |  |
| 19 | Storm Gauntlets (12632) | 27.3 | 4.9 |  |  | 32.2 | 63.1 | 32.2 | 34.5 | 32.3 | 26.9 | 26.7 | top |  |
| 20 | Gauntlets of Accuracy (18349) | 24.7 |  |  |  | 24.7 | 60.8 | 24.7 | 38.9 | 23.9 | 33.4 | 25.0 | top |  |
| 21 | Soulwake Gauntlets (278438) | 52.0 |  |  |  | 52.0 | 60.1 | 52.0 | 54.4 | 50.3 | 43.4 | 43.5 | top |  |
| 22 | Quickdraw Gloves (18377) | 35.8 |  |  |  | 35.8 | 51.3 | 35.8 | 50.5 | 38.1 | 60.0 | 41.0 | top |  |
| 23 | Desertstalkers's Gauntlets (20713) | 42.2 |  |  |  | 42.2 | 54.9 | 42.2 | 59.9 | 45.0 | 50.4 | 42.2 | top |  |
| 24 | Theramore Handguards (271950) | 51.3 |  |  |  | 51.3 | 59.0 | 51.3 | 56.4 | 51.5 | 42.4 | 42.1 | top |  |
| 25 | Theramore Gloves (271949) | 36.2 |  |  |  | 36.2 | 50.2 | 36.2 | 58.0 | 39.7 | 53.5 | 42.0 | top |  |
| 26 | Bloodmail Gauntlets (14615) | 44.6 |  |  | 7.3 | 51.9 | 57.8 | 51.9 | 52.0 | 47.1 | 45.3 | 44.9 | top |  |
| 27 | Spiritcaller Grips (273933) | 45.7 |  |  | 5.5 | 51.2 | 57.4 | 51.2 | 54.8 | 51.4 | 44.7 | 44.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 28 | Gauntlets of Elements (16672) | 24.1 |  |  | 4.1 | 28.1 | 56.8 | 28.1 | 30.7 | 27.2 | 23.3 | 22.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Fists of The Five Thunders (227022) | 46.7 |  |  | 3.1 | 49.9 | 56.1 | 49.9 | 50.0 | 45.4 | 43.1 | 42.9 | top |  |
| 32 | Savage Gladiator Grips (11730) | 38.7 |  |  | 5.9 | 44.6 | 54.1 | 44.6 | 56.0 | 46.4 | 47.2 | 42.5 | top |  |
| 33 | Gemcutter's Grips (278918) | 50.1 |  |  |  | 50.1 | 55.5 | 50.1 | 49.3 | 45.5 | 42.0 | 41.6 | top |  |
| 34 | Beaststalker's Gloves (16676) | 35.7 |  |  | 4.0 | 39.7 | 50.6 | 39.7 | 55.0 | 41.3 | 46.8 | 39.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Spiritcaller Gauntlets (280949) | 46.5 |  |  | 0.6 | 47.2 | 54.7 | 47.2 | 51.9 | 47.6 | 39.5 | 39.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 36 | Gloves of Flourishing Grace (278407) | 44.9 |  |  |  | 44.9 | 54.1 | 44.9 | 47.2 | 46.3 | 40.0 | 41.1 | top |  |
| 37 | Dreadmist Wraps (16705) | 17.2 |  |  | 4.1 | 21.2 | 53.7 | 21.2 | 24.5 | 24.3 | 19.2 | 19.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Gloves of Unbound Thought (279485) | 45.3 |  |  |  | 45.3 | 53.5 | 45.3 | 46.2 | 43.1 | 39.9 | 40.5 | top |  |
| 41 | Scalegut Clenchers (275616) | 37.8 |  |  |  | 37.8 | 47.3 | 37.8 | 51.2 | 41.4 | 41.4 | 35.9 | guide |  |
| 43 | Plaguebat Fur Gloves (18744) | 31.5 |  |  |  | 31.5 | 45.1 | 31.5 | 50.9 | 38.0 | 48.4 | 35.9 | top |  |
| 45 | Stormshroud Gloves (21278) | 19.4 |  |  | 1.0 | 20.5 | 50.4 | 20.5 | 18.1 | 15.0 | 16.8 | 16.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 46 | Vaelorian's Clutches (278264) | 33.0 |  |  |  | 33.0 | 44.0 | 33.0 | 49.7 | 35.6 | 44.7 | 36.1 | top |  |
| 52 | Spiritcaller Gauntlets (273937) | 40.3 |  |  | 0.6 | 40.9 | 47.5 | 40.9 | 45.1 | 41.3 | 34.3 | 34.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 59 | Shadowcraft Gloves (16712) | 27.9 |  |  | 4.0 | 31.9 | 41.3 | 31.9 | 46.0 | 34.4 | 41.5 | 34.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Grasp of The Five Thunders (227014) | 30.3 |  |  | 3.1 | 33.4 | 38.3 | 33.4 | 37.1 | 34.1 | 28.0 | 27.8 | set partner |  |
| 142 | Magister's Gloves (16684) | 17.7 |  |  | 4.1 | 21.8 | 26.1 | 21.8 | 24.4 | 23.4 | 20.0 | 20.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Devout Gloves (16692) | 15.3 |  |  | 4.1 | 19.3 | 23.1 | 19.3 | 21.9 | 21.2 | 17.6 | 17.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Wildheart Gloves (16717) | 11.7 |  |  | 6.1 | 17.8 | 19.9 | 17.8 | 19.3 | 17.0 | 15.7 | 15.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (43 of 1608 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 47.7 |  |  |  | 47.7 | 74.9 | 47.7 | 81.1 | 55.4 | 89.7 | 59.9 | top, current |  |
| 2 | Lover's Guile (278965) | 39.7 |  |  |  | 39.7 | 87.4 | 39.7 | 60.6 | 43.9 | 54.8 | 44.5 | top |  |
| 3 | Moonsplitter Cord (278308) | 39.9 |  |  |  | 39.9 | 83.2 | 39.9 | 58.6 | 35.9 | 57.3 | 44.8 | top |  |
| 4 | Warbelt of the Wildlord (279497) | 53.0 |  |  |  | 53.0 | 82.7 | 53.0 | 57.1 | 53.6 | 46.5 | 46.4 | top |  |
| 5 | Waistband of Ala'ro (278320) | 45.0 |  |  |  | 45.0 | 80.6 | 45.0 | 50.0 | 47.8 | 38.2 | 38.5 | top |  |
| 6 | Wildkeeper's Cord (278204) | 27.7 |  |  |  | 27.7 | 75.6 | 27.7 | 31.5 | 30.6 | 24.4 | 24.9 | top |  |
| 7 | Belt of Endless Marches (278256) | 46.2 |  |  |  | 46.2 | 63.6 | 46.2 | 72.6 | 47.8 | 64.4 | 50.3 | top |  |
| 8 | Girdle of The Five Thunders (227018) | 35.6 |  |  | 3.1 | 38.7 | 71.8 | 38.7 | 41.8 | 38.8 | 33.5 | 33.4 | top |  |
| 9 | Blackmaw Chain Belt (280067) | 42.3 |  |  |  | 42.3 | 56.2 | 42.3 | 61.2 | 42.8 | 66.1 | 46.9 | top, guide |  |
| 10 | Marksman's Girdle (22232) | 27.1 |  |  |  | 27.1 | 65.8 | 27.1 | 46.1 | 26.9 | 41.6 | 30.2 | top |  |
| 11 | Girdle of Soothing Winds (278295) | 54.9 |  |  |  | 54.9 | 63.9 | 54.9 | 56.9 | 52.0 | 46.8 | 46.9 | top |  |
| 12 | Winterhide Cinch (278616) | 52.5 |  |  |  | 52.5 | 63.2 | 52.5 | 49.2 | 44.0 | 47.1 | 43.1 | top |  |
| 13 | Webwoven Sash (278659) | 28.0 |  |  |  | 28.0 | 62.4 | 28.0 | 31.7 | 31.6 | 25.2 | 26.1 | top |  |
| 14 | Belt of Faded Steps (278416) | 53.2 |  |  |  | 53.2 | 60.7 | 53.2 | 54.0 | 48.9 | 46.2 | 46.0 | top |  |
| 15 | Bloodmail Belt (14614) | 39.5 |  |  | 7.3 | 46.9 | 57.0 | 46.9 | 60.0 | 47.9 | 52.7 | 46.4 | top |  |
| 16 | Grovemender's Cinch (278392) | 51.1 |  |  |  | 51.1 | 59.0 | 51.1 | 52.2 | 47.0 | 43.4 | 43.3 | top |  |
| 17 | Starcaller Cord (279489) | 49.3 |  |  |  | 49.3 | 56.9 | 49.3 | 55.5 | 51.5 | 42.9 | 42.8 | top |  |
| 18 | Vosh'gajin's Strand (13962) | 34.9 |  |  |  | 34.9 | 46.4 | 34.9 | 39.1 | 30.6 | 56.2 | 37.3 | top |  |
| 19 | Warpwood Binding (18393) | 43.7 |  |  |  | 43.7 | 54.7 | 43.7 | 54.7 | 40.7 | 48.9 | 42.1 | top, guide |  |
| 20 | Cord of The Five Thunders (227008) | 44.3 |  |  | 3.1 | 47.4 | 54.1 | 47.4 | 48.0 | 43.5 | 40.6 | 40.6 | top |  |
| 21 | Sash of the Grand Hunt (22207) | 36.9 |  |  |  | 36.9 | 48.3 | 36.9 | 53.3 | 39.8 | 45.0 | 37.4 | top |  |
| 22 | Scalegut Belt (275617) | 36.6 |  |  |  | 36.6 | 47.1 | 36.6 | 52.1 | 40.1 | 43.4 | 36.4 | top, guide |  |
| 23 | Clutch of Andros (13956) | 19.0 |  |  |  | 19.0 | 52.0 | 19.0 | 21.8 | 20.7 | 17.2 | 17.5 | top |  |
| 25 | Dinosaur Hide Belt (287040) | 35.7 |  |  |  | 35.7 | 45.6 | 35.7 | 49.9 | 39.7 | 40.9 | 34.9 | top |  |
| 26 | Highlander's Chain Girdle (20043) | 41.5 |  |  | 3.7 | 45.1 | 49.8 | 45.1 | 44.5 | 40.5 | 38.7 | 38.4 | top |  |
| 27 | Highlander's Mail Girdle (20044) | 41.2 |  |  | 1.9 | 43.1 | 49.7 | 43.1 | 43.7 | 38.9 | 36.6 | 36.4 | top |  |
| 28 | Stormpike Mail Girdle (19092) | 35.9 |  |  |  | 35.9 | 46.2 | 35.9 | 49.6 | 37.7 | 41.4 | 35.2 | top, guide |  |
| 29 | Veilpiercer Girdle (280070) | 27.6 |  |  |  | 27.6 | 42.8 | 27.6 | 43.4 | 33.3 | 48.6 | 32.2 | top |  |
| 30 | Belt of the Trickster (22325) | 27.8 |  |  |  | 27.8 | 40.4 | 27.8 | 48.5 | 31.1 | 44.5 | 33.5 | top |  |
| 31 | Foresight Girdle of the Monkey (13387, suffix 621) | 33.3 |  |  |  | 33.3 | 43.2 | 33.3 | 48.4 | 36.0 | 40.5 | 33.3 | top |  |
| 34 | Sash of The Five Thunders (227010) | 37.4 |  |  | 3.1 | 40.5 | 46.7 | 40.5 | 43.1 | 39.5 | 34.4 | 34.4 | top |  |
| 35 | Beaststalker's Belt (16680) | 31.5 |  |  | 4.0 | 35.4 | 43.6 | 35.4 | 46.3 | 35.4 | 40.0 | 34.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Stormseeker's Girdle (272399) | 39.3 |  |  |  | 39.3 | 46.3 | 39.3 | 43.3 | 39.7 | 33.7 | 33.7 | top |  |
| 37 | Might of the Timbermaw (19044) | 32.1 |  |  |  | 32.1 | 41.5 | 32.1 | 45.4 | 33.5 | 42.2 | 35.2 | top |  |
| 40 | Shadowcraft Belt (16713) | 27.1 |  |  | 4.0 | 31.0 | 40.5 | 31.0 | 45.1 | 33.7 | 40.9 | 34.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Windseeker's Belt (272410) | 40.6 |  |  |  | 40.6 | 44.9 | 40.6 | 42.9 | 40.4 | 35.6 | 35.5 | top |  |
| 45 | Highlander's Leather Girdle (20045) | 35.6 |  |  | 3.7 | 39.3 | 43.2 | 39.3 | 38.0 | 34.3 | 34.1 | 33.9 | set partner |  |
| 46 | Highlander's Lizardhide Girdle (20046) | 35.3 |  |  | 1.9 | 37.3 | 43.1 | 37.3 | 37.1 | 32.8 | 32.0 | 31.8 | set partner |  |
| 59 | Cord of Elements (16673) | 31.5 |  |  | 4.1 | 35.5 | 40.1 | 35.5 | 39.0 | 34.2 | 31.5 | 30.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Wildheart Belt (16716) | 21.6 |  |  | 6.1 | 27.8 | 32.6 | 27.8 | 30.7 | 29.1 | 25.1 | 25.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dreadmist Belt (16702) | 21.0 |  |  | 4.1 | 25.0 | 29.9 | 25.0 | 28.3 | 27.3 | 23.3 | 23.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Magister's Belt (16685) | 20.2 |  |  | 4.1 | 24.2 | 29.0 | 24.2 | 26.9 | 24.9 | 22.7 | 22.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Devout Belt (16696) | 15.6 |  |  | 4.1 | 19.6 | 23.8 | 19.6 | 21.7 | 19.9 | 18.3 | 18.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sentinel's Chain Leggings (22748) | 71.2 |  |  |  | 71.2 | 121.6 | 71.2 | 102.5 | 70.2 | 92.1 | 73.8 | top |  |
| 2 | Prestor's Stride (278553) | 64.9 |  |  |  | 64.9 | 112.6 | 64.9 | 92.9 | 68.2 | 78.5 | 64.9 | top |  |
| 3 | Leggings of the White Summit (278319) | 56.8 |  |  |  | 56.8 | 101.8 | 56.8 | 58.9 | 57.1 | 49.9 | 50.6 | top |  |
| 4 | Nightsaber Leggings (279488) | 53.6 |  |  |  | 53.6 | 101.6 | 53.6 | 83.3 | 62.1 | 72.3 | 58.9 | top |  |
| 5 | Overgrowth Leggings (279516) | 62.7 |  |  |  | 62.7 | 100.9 | 62.7 | 69.5 | 65.6 | 52.9 | 53.2 | top |  |
| 6 | Dreadspun Legwraps (278934) | 48.6 |  |  |  | 48.6 | 99.9 | 48.6 | 53.5 | 51.0 | 44.8 | 45.1 | top |  |
| 7 | Dusksong Dungarees (278294) | 74.9 |  |  |  | 74.9 | 99.7 | 74.9 | 99.3 | 72.1 | 92.7 | 73.3 | top | yes |
| 8 | Legguards of the Chromatic Defier (12903) | 65.1 |  |  |  | 65.1 | 85.2 | 65.1 | 96.6 | 68.0 | 84.2 | 67.6 | top, guide |  |
| 9 | Greatbear Legguards (278958) | 69.1 |  |  |  | 69.1 | 95.8 | 69.1 | 88.8 | 71.0 | 94.1 | 68.8 | top |  |
| 10 | Spiritcaller Leggings (280954) | 78.5 |  |  | 5.5 | 84.0 | 94.1 | 84.0 | 86.5 | 79.2 | 72.4 | 72.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Leggings of Borrowed Flesh (278436) | 66.9 |  |  |  | 66.9 | 87.6 | 66.9 | 94.0 | 60.6 | 85.9 | 68.4 | top |  |
| 12 | Sentinel's Leather Pants (22749) | 67.3 |  |  |  | 67.3 | 88.4 | 67.3 | 94.0 | 70.3 | 83.7 | 70.0 | top |  |
| 13 | Wildweave Pants (278389) | 39.8 |  |  |  | 39.8 | 93.2 | 39.8 | 44.6 | 44.1 | 35.9 | 37.0 | top |  |
| 14 | Leggings of Ancient Council (278443) | 76.9 |  |  |  | 76.9 | 87.7 | 76.9 | 78.5 | 71.9 | 64.8 | 64.8 | top |  |
| 15 | Spiritcaller Leggings (273932) | 65.4 |  |  | 5.5 | 70.9 | 84.0 | 70.9 | 85.7 | 71.7 | 72.7 | 66.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Kilt of The Five Thunders (227005) | 46.9 |  |  | 3.1 | 50.1 | 85.0 | 50.1 | 54.9 | 50.3 | 41.8 | 41.5 | top |  |
| 17 | Spiritcaller Pants (280947) | 71.4 |  |  | 0.6 | 72.1 | 82.9 | 72.1 | 76.1 | 69.1 | 60.0 | 59.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 18 | Plaguehound Leggings (18736) | 36.7 |  |  |  | 36.7 | 81.3 | 36.7 | 64.5 | 40.0 | 59.3 | 44.0 | top |  |
| 19 | Leggings of Destruction (18524) | 65.3 |  |  |  | 65.3 | 80.5 | 65.3 | 80.0 | 64.2 | 67.9 | 60.7 | top, guide |  |
| 20 | Kaldorei Resistance Leggings (278511) | 66.2 |  |  |  | 66.2 | 79.3 | 66.2 | 80.2 | 67.6 | 66.3 | 60.9 | top |  |
| 21 | Moonscribe Trousers (278520) | 42.1 |  |  |  | 42.1 | 79.8 | 42.1 | 47.0 | 45.5 | 38.4 | 39.4 | top |  |
| 22 | Legguards of Bitter Cold (278611) | 70.3 |  |  |  | 70.3 | 79.7 | 70.3 | 72.3 | 65.3 | 60.5 | 60.0 | top |  |
| 23 | Blademaster Leggings (12963) | 43.4 |  |  |  | 43.4 | 79.5 | 43.4 | 43.9 | 32.5 | 66.6 | 45.1 | top |  |
| 24 | Spiritcaller Kilt (280960) | 68.0 |  |  | 1.3 | 69.2 | 79.2 | 69.2 | 75.7 | 70.8 | 58.1 | 58.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Sentinel's Lizardhide Pants (22750) | 64.8 |  |  |  | 64.8 | 79.2 | 64.8 | 78.9 | 67.5 | 66.7 | 61.9 | top |  |
| 26 | Beaststalker's Pants (16678) | 49.5 |  |  | 4.0 | 53.5 | 69.7 | 53.5 | 78.7 | 53.6 | 69.6 | 55.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Kilt of Eternal Devotion (278967) | 67.7 |  |  |  | 67.7 | 78.3 | 67.7 | 70.9 | 63.5 | 56.7 | 56.4 | top |  |
| 28 | Savage Gladiator Leggings (11728) | 52.7 |  |  | 5.9 | 58.5 | 72.1 | 58.5 | 78.1 | 61.6 | 67.2 | 57.8 | top |  |
| 29 | Leggings of Forgotten Duty (278248) | 56.8 |  |  |  | 56.8 | 78.0 | 56.8 | 68.7 | 60.7 | 77.8 | 56.1 | top |  |
| 30 | Bloodmail Legguards (14612) | 55.2 |  |  | 7.3 | 62.5 | 74.9 | 62.5 | 77.2 | 63.4 | 65.7 | 59.2 | top |  |
| 31 | Warstrife Leggings (11821) | 48.0 |  |  |  | 48.0 | 65.8 | 48.0 | 64.4 | 52.4 | 76.7 | 53.3 | top |  |
| 32 | Spiritcaller Pants (273936) | 62.3 |  |  | 0.6 | 63.0 | 72.4 | 63.0 | 66.0 | 59.9 | 52.5 | 52.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Tristam Legguards (12964) | 56.8 |  |  |  | 56.8 | 66.1 | 56.8 | 63.0 | 54.2 | 69.6 | 53.6 | top, guide |  |
| 36 | Spiritcaller Kilt (276538) | 58.0 |  |  | 1.3 | 59.3 | 67.9 | 59.3 | 64.9 | 60.7 | 49.9 | 50.0 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 37 | Legplates of The Five Thunders (227020) | 56.6 |  |  | 3.1 | 59.7 | 67.7 | 59.7 | 64.5 | 59.6 | 51.5 | 51.3 | set partner |  |
| 38 | Spearfisher's Waders (287031) | 45.9 |  |  |  | 45.9 | 59.8 | 45.9 | 63.8 | 41.8 | 66.2 | 47.9 | top |  |
| 41 | Shadowcraft Pants (16709) | 36.9 |  |  | 4.0 | 40.9 | 56.4 | 40.9 | 65.7 | 45.5 | 58.9 | 46.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Defias Enforcer's Legguards (276746) | 22.2 |  |  |  | 22.2 | 60.2 | 22.2 | 39.9 | 22.4 | 37.0 | 26.4 | unvalued: set not in the sim |  |
| 61 | Magister's Leggings (16687) | 22.8 |  |  | 4.1 | 26.8 | 57.6 | 26.8 | 30.5 | 29.5 | 24.2 | 24.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Leggings of The Five Thunders (227012) | 45.1 |  |  | 3.1 | 48.2 | 55.2 | 48.2 | 53.5 | 49.0 | 40.0 | 39.7 | set partner |  |
| 81 | Stormshroud Pants (15057) | 41.2 |  |  | 1.0 | 42.2 | 48.6 | 42.2 | 38.7 | 30.0 | 50.4 | 39.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 84 | Kilt of Elements (16668) | 40.5 |  |  | 4.1 | 44.5 | 50.0 | 44.5 | 49.3 | 43.4 | 37.6 | 36.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Wildheart Kilt (16719) | 35.2 |  |  | 6.1 | 41.3 | 47.5 | 41.3 | 45.1 | 43.0 | 37.3 | 37.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dreadmist Leggings (16699) | 26.5 |  |  | 4.1 | 30.6 | 36.8 | 30.6 | 34.7 | 34.2 | 27.7 | 28.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Devout Skirt (16694) | 23.0 |  |  | 4.1 | 27.1 | 32.7 | 27.1 | 30.8 | 29.8 | 24.5 | 25.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (45 of 1676 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 52.2 |  |  |  | 52.2 | 102.2 | 52.2 | 75.1 | 53.3 | 64.3 | 52.6 | top |  |
| 2 | Summitrider Footpads (278274) | 35.1 |  |  |  | 35.1 | 95.6 | 35.1 | 39.9 | 38.7 | 30.5 | 31.2 | top |  |
| 3 | Ashleaf Treads (278409) | 43.1 |  |  |  | 43.1 | 90.5 | 43.1 | 53.3 | 50.0 | 53.6 | 42.9 | top |  |
| 4 | Bloodmail Boots (14616) | 38.4 |  |  | 7.3 | 45.7 | 82.0 | 45.7 | 55.6 | 45.8 | 47.1 | 42.6 | top |  |
| 5 | Pulsewalker Boots (278919) | 56.5 |  |  |  | 56.5 | 72.7 | 56.5 | 77.5 | 54.5 | 69.5 | 56.9 | top, current |  |
| 6 | Stillwater Striders (278930) | 50.8 |  |  |  | 50.8 | 68.5 | 50.8 | 73.6 | 51.6 | 68.2 | 55.3 | top |  |
| 7 | Spiritcaller Treads (280953) | 60.2 |  |  | 5.5 | 65.7 | 72.6 | 65.7 | 65.9 | 59.7 | 56.8 | 56.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Windreaver Greaves (13967) | 31.4 |  |  |  | 31.4 | 70.2 | 31.4 | 49.8 | 30.4 | 44.0 | 33.0 | top |  |
| 9 | Foreststalker Treads (278480) | 50.0 |  |  |  | 50.0 | 66.0 | 50.0 | 69.1 | 51.3 | 62.8 | 52.6 | top |  |
| 10 | Boots of Hidden Tracks (278503) | 39.1 |  |  |  | 39.1 | 56.3 | 39.1 | 67.5 | 43.3 | 61.5 | 46.4 | top |  |
| 11 | Grovewalker Treads (278211) | 26.6 |  |  |  | 26.6 | 64.9 | 26.6 | 44.0 | 26.3 | 41.7 | 31.1 | top |  |
| 12 | Ash Covered Boots (18716) | 36.6 |  |  |  | 36.6 | 51.4 | 36.6 | 53.9 | 38.6 | 64.1 | 43.1 | top |  |
| 13 | Highlander's Chain Greaves (20050) | 43.2 |  |  | 3.7 | 46.9 | 59.1 | 46.9 | 63.9 | 49.7 | 53.7 | 45.9 | top, guide |  |
| 14 | Greaves of Withering Despair (22240) | 31.2 |  |  |  | 31.2 | 63.8 | 31.2 | 34.3 | 31.6 | 25.7 | 25.6 | top |  |
| 15 | Drudge Boots (21532) | 46.1 |  |  |  | 46.1 | 58.4 | 46.1 | 63.6 | 49.2 | 55.6 | 47.2 | top |  |
| 16 | Beaststalker's Boots (16675) | 38.4 |  |  | 4.0 | 42.3 | 55.2 | 42.3 | 63.0 | 44.0 | 55.2 | 44.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Highlander's Mail Greaves (20051) | 43.2 |  |  | 1.9 | 45.2 | 57.4 | 45.2 | 62.2 | 48.0 | 51.9 | 44.2 | top |  |
| 18 | Savage Gladiator Greaves (11731) | 40.2 |  |  | 5.9 | 46.1 | 56.8 | 46.1 | 61.9 | 48.0 | 53.7 | 45.9 | top, guide |  |
| 19 | Timmy's Galoshes (13402) | 41.2 |  |  |  | 41.2 | 54.0 | 41.2 | 59.9 | 42.9 | 51.2 | 41.7 | top, guide |  |
| 20 | Spiritcaller Treads (273935) | 47.3 |  |  | 5.5 | 52.8 | 59.0 | 52.8 | 56.5 | 52.8 | 45.9 | 45.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 21 | Spiritcaller Boots (280959) | 50.5 |  |  | 1.3 | 51.8 | 58.7 | 51.8 | 56.3 | 52.7 | 43.4 | 43.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Swiftdart Battleboots (13284) | 40.0 |  |  |  | 40.0 | 52.4 | 40.0 | 57.9 | 41.7 | 49.3 | 40.4 | top, guide |  |
| 23 | Octoclaw Chain Boots (280017) | 43.1 |  |  |  | 43.1 | 54.3 | 43.1 | 57.0 | 45.4 | 46.3 | 40.6 | top |  |
| 24 | Flickerstep Treads (278937) | 49.9 |  |  |  | 49.9 | 56.7 | 49.9 | 53.9 | 48.8 | 42.9 | 42.4 | top |  |
| 26 | Highlander's Leather Boots (20052) | 36.3 |  |  | 3.7 | 40.0 | 49.7 | 40.0 | 53.6 | 43.1 | 45.6 | 39.7 | top |  |
| 27 | Shadowcraft Boots (16711) | 28.4 |  |  | 4.0 | 32.4 | 53.0 | 32.4 | 52.4 | 35.4 | 47.9 | 37.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Treads of The Five Thunders (227023) | 43.5 |  |  | 3.1 | 46.6 | 52.9 | 46.6 | 50.7 | 47.0 | 40.3 | 40.2 | top |  |
| 30 | Spiritcaller Greaves (280945) | 45.1 |  |  | 0.6 | 45.8 | 52.4 | 45.8 | 50.6 | 46.6 | 37.6 | 37.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 31 | Snowrunners (278656) | 45.5 |  |  |  | 45.5 | 52.3 | 45.5 | 50.2 | 47.1 | 38.0 | 38.1 | top |  |
| 33 | Mongoose Boots (18506) | 30.0 |  |  |  | 30.0 | 43.2 | 30.0 | 51.7 | 33.1 | 47.2 | 35.5 | top |  |
| 34 | Wind Dancer Boots (13260) | 32.2 |  |  |  | 32.2 | 41.6 | 32.2 | 45.4 | 28.8 | 51.7 | 34.3 | top |  |
| 35 | Slippers of The Five Thunders (227007) | 41.7 |  |  | 3.1 | 44.9 | 51.4 | 44.9 | 49.2 | 45.7 | 38.2 | 38.2 | top |  |
| 36 | Spiritcaller Boots (276541) | 44.0 |  |  | 1.3 | 45.3 | 51.3 | 45.3 | 49.2 | 46.1 | 38.0 | 38.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 41 | Legionstriders (278266) | 44.9 |  |  |  | 44.9 | 50.3 | 44.9 | 48.0 | 43.1 | 37.9 | 37.4 | top |  |
| 44 | Boots of Ferocity (22472) | 33.5 |  |  |  | 33.5 | 46.7 | 33.5 | 47.7 | 37.5 | 49.6 | 36.7 | top |  |
| 46 | Highlander's Lizardhide Boots (20053) | 37.0 |  |  | 1.9 | 38.9 | 47.9 | 38.9 | 49.5 | 41.5 | 41.0 | 37.1 | set partner |  |
| 60 | Spiritcaller Greaves (273939) | 39.1 |  |  | 0.6 | 39.7 | 45.4 | 39.7 | 43.9 | 40.4 | 32.7 | 32.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 68 | Greaves of The Five Thunders (227015) | 34.2 |  |  | 3.1 | 37.3 | 43.0 | 37.3 | 41.8 | 38.0 | 31.1 | 30.8 | set partner |  |
| 84 | Boots of Elements (16670) | 26.9 |  |  | 4.1 | 30.9 | 36.8 | 30.9 | 40.2 | 29.8 | 33.8 | 28.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Dreadmist Sandals (16704) | 23.3 |  |  | 4.1 | 27.4 | 32.7 | 27.4 | 31.2 | 31.7 | 24.8 | 25.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Wildheart Boots (16715) | 20.5 |  |  | 6.1 | 26.7 | 30.8 | 26.7 | 29.8 | 28.4 | 23.5 | 23.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Defias Enforcer's Prowlers (287021) | 26.0 |  |  |  | 26.0 | 30.0 | 26.0 | 28.8 | 28.6 | 22.6 | 23.0 | unvalued: set not in the sim |  |
| 153 | Magister's Boots (16682) | 18.0 |  |  | 4.1 | 22.1 | 26.4 | 22.1 | 24.6 | 23.5 | 20.2 | 20.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 159 | Devout Sandals (16691) | 16.1 |  |  | 4.1 | 20.2 | 24.1 | 20.2 | 22.9 | 22.2 | 18.3 | 18.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Stormcloth Boots (10039) | 19.0 |  |  |  | 19.0 | 22.0 | 19.0 | 20.8 | 21.6 | 17.1 | 17.6 | unvalued: set not in the sim |  |

## finger (52 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 18.6 |  |  |  | 18.6 | 69.7 | 18.6 | 31.9 | 23.2 | 29.0 | 23.1 | top |  |
| 2 | Band of Fallen Ambition (280212) | 16.1 |  |  |  | 16.1 | 68.2 | 16.1 | 27.6 | 16.3 | 28.8 | 21.6 | top |  |
| 3 | Signet of Darkhallow (278981) | 20.2 |  |  |  | 20.2 | 58.1 | 20.2 | 23.6 | 22.7 | 19.6 | 19.8 | top |  |
| 4 | Don Julio's Band (19325) | 22.7 |  |  |  | 22.7 | 54.7 | 22.7 | 21.5 | 20.8 | 20.5 | 21.0 | top |  |
| 5 | Ring of Last Light (278311) | 25.3 |  |  |  | 25.3 | 51.8 | 25.3 | 23.9 | 23.1 | 23.3 | 23.8 | top |  |
| 6 | Cutthroat's Signet (272408) | 15.2 |  |  |  | 15.2 | 51.7 | 15.2 | 28.5 | 18.5 | 26.9 | 20.2 | top, guide |  |
| 7 | Band of the Bound Wyrm (278395) | 11.8 |  |  |  | 11.8 | 50.7 | 11.8 | 13.2 | 14.3 | 10.9 | 11.5 | top |  |
| 8 | Warden's Signet of Ferocity (275981) | 18.3 |  |  |  | 18.3 | 49.8 | 18.3 | 20.3 | 21.3 | 17.2 | 17.9 | top |  |
| 9 | The Uncertain Circle (278945) | 32.7 |  |  |  | 32.7 | 48.6 | 32.7 | 48.3 | 31.9 | 48.6 | 34.8 | top, current |  |
| 10 | Watcher's Signet of Ferocity (275976) | 16.7 |  |  |  | 16.7 | 47.9 | 16.7 | 18.5 | 19.5 | 15.6 | 16.3 | top |  |
| 11 | Warden's Signet of Vigilance (275984) | 31.1 |  |  |  | 31.1 | 46.5 | 31.1 | 35.7 | 31.8 | 43.9 | 28.7 | top, current |  |
| 12 | Tracker's Signet of Ferocity (275972) | 13.8 |  |  |  | 13.8 | 44.6 | 13.8 | 15.4 | 16.2 | 12.9 | 13.5 | top |  |
| 13 | Watcher's Signet of Vigilance (275980) | 29.5 |  |  |  | 29.5 | 44.4 | 29.5 | 33.7 | 29.6 | 42.4 | 27.1 | top, guide |  |
| 14 | Drakeclaw Band of Eluding (10795, suffix 1769) | 15.4 |  |  |  | 15.4 | 25.8 | 15.4 | 26.4 | 14.9 | 43.9 | 23.8 | top |  |
| 14 | Drakeclaw Band of the Monkey (10795, suffix 609) | 16.0 |  |  |  | 16.0 | 26.3 | 16.0 | 28.8 | 20.3 | 31.6 | 21.4 | top |  |
| 15 | Initiate's Signet of Ferocity (275968) | 12.2 |  |  |  | 12.2 | 42.7 | 12.2 | 13.6 | 14.4 | 11.4 | 11.9 | top |  |
| 16 | Ring of Root and Star (278506) | 30.6 |  |  |  | 30.6 | 42.2 | 30.6 | 31.3 | 28.3 | 36.1 | 25.9 | top |  |
| 17 | Venomvessel Ring (280015) | 8.5 |  |  |  | 8.5 | 41.9 | 8.5 | 10.6 | 11.8 | 7.7 | 8.2 | top |  |
| 18 | Rune Band of Wizardry (22339) | 10.9 |  |  |  | 10.9 | 41.2 | 10.9 | 11.7 | 13.3 | 9.6 | 10.1 | top |  |
| 19 | Tracker's Signet of Vigilance (275975) | 27.3 |  |  |  | 27.3 | 40.9 | 27.3 | 30.5 | 26.6 | 38.5 | 24.5 | top, guide |  |
| 20 | Nordrassil's Ward (279518) | 28.6 |  |  |  | 28.6 | 40.2 | 28.6 | 37.3 | 34.4 | 40.8 | 30.1 | top |  |
| 21 | Basaltus' Seal (278269) | 21.9 |  |  |  | 21.9 | 29.9 | 21.9 | 28.3 | 26.9 | 40.3 | 30.9 | top |  |
| 22 | Tarnished Elven Ring (18500) | 7.2 |  |  |  | 7.2 | 40.2 | 7.2 | 15.1 | 8.3 | 15.2 | 10.2 | top |  |
| 25 | Band of the Better Half (284716) | 30.3 |  |  |  | 30.3 | 37.9 | 30.3 | 26.7 | 24.3 | 28.8 | 23.5 | top |  |
| 26 | Nighthunt Signet (278547) | 26.0 |  |  |  | 26.0 | 34.4 | 26.0 | 35.5 | 29.0 | 33.0 | 29.2 | top |  |
| 27 | Prismatic Band of Eluding (12017, suffix 1772) | 13.6 |  |  |  | 13.6 | 20.7 | 13.6 | 22.7 | 12.1 | 35.4 | 20.4 | top |  |
| 28 | Initiate's Signet of Vigilance (275971) | 23.4 |  |  |  | 23.4 | 35.3 | 23.4 | 25.3 | 21.4 | 33.1 | 20.3 | top |  |
| 29 | Ring of Violet Diamonds (278921) | 27.5 |  |  |  | 27.5 | 34.4 | 27.5 | 23.8 | 20.6 | 26.5 | 22.0 | top |  |
| 30 | Jungle Ring of Eluding (12016, suffix 1770) | 12.9 |  |  |  | 12.9 | 19.6 | 12.9 | 21.2 | 11.4 | 33.9 | 19.4 | top |  |
| 31 | Ring of Awareness (272409) | 17.3 |  |  |  | 17.3 | 27.9 | 17.3 | 24.9 | 21.9 | 33.6 | 21.4 | top |  |
| 33 | Dragonslayer's Signet (18403) | 27.5 |  |  |  | 27.5 | 33.3 | 27.5 | 27.1 | 26.1 | 25.1 | 25.8 | top |  |
| 34 | Warden's Signet of Brilliance (275982) | 27.5 |  |  |  | 27.5 | 32.4 | 27.5 | 26.8 | 26.9 | 24.9 | 25.7 | top |  |
| 35 | Dark Iron Ring of Eluding (11945, suffix 1766) | 12.3 |  |  |  | 12.3 | 18.5 | 12.3 | 19.7 | 10.7 | 32.3 | 18.4 | top |  |
| 36 | Arctic Ring of Eluding (12014, suffix 1766) | 12.3 |  |  |  | 12.3 | 18.5 | 12.3 | 19.7 | 10.7 | 32.3 | 18.4 | top |  |
| 37 | Swamp Ring of Eluding (12015, suffix 1766) | 12.3 |  |  |  | 12.3 | 18.5 | 12.3 | 19.7 | 10.7 | 32.3 | 18.4 | top |  |
| 38 | Myrmidon's Signet (2246) | 23.0 |  |  |  | 23.0 | 30.2 | 23.0 | 31.6 | 27.7 | 28.1 | 25.3 | top, guide |  |
| 39 | Ezra's Seal of Authenticity (276396) | 19.5 |  |  |  | 19.5 | 26.5 | 19.5 | 24.1 | 22.0 | 31.3 | 22.4 | top |  |
| 40 | Innervating Band (18701) | 16.6 |  |  |  | 16.6 | 25.7 | 16.6 | 31.0 | 20.3 | 29.1 | 22.0 | top |  |
| 41 | Watcher's Signet of Brilliance (275977) | 25.2 |  |  |  | 25.2 | 29.6 | 25.2 | 24.2 | 23.9 | 22.7 | 23.5 | top |  |
| 42 | Band of the Steadfast Hero (22331) | 17.2 |  |  |  | 17.2 | 26.3 | 17.2 | 23.8 | 21.9 | 29.5 | 20.2 | top |  |
| 43 | Jasper Link of Eluding (11978, suffix 1760) | 11.0 |  |  |  | 11.0 | 16.3 | 11.0 | 16.7 | 9.3 | 29.3 | 16.4 | top |  |
| 45 | Opal Ring of the Monkey (11980, suffix 614) | 15.7 |  |  |  | 15.7 | 23.3 | 15.7 | 27.0 | 19.7 | 24.6 | 19.5 | top |  |
| 49 | Granite Ring of Eluding (12005, suffix 1760) | 11.0 |  |  |  | 11.0 | 16.3 | 11.0 | 16.7 | 9.3 | 29.3 | 16.4 | top |  |
| 50 | Protector's Band (19514) | 18.8 |  |  |  | 18.8 | 26.1 | 18.8 | 29.2 | 21.2 | 28.1 | 22.9 | top |  |
| 51 | Ring of Feral Hunger (279512) | 24.2 |  |  |  | 24.2 | 29.1 | 24.2 | 26.4 | 26.7 | 23.2 | 24.0 | top |  |
| 53 | Don Mauricio's Band of Domination (22433) | 23.7 |  |  |  | 23.7 | 28.0 | 23.7 | 22.7 | 22.4 | 21.4 | 22.1 | top |  |
| 61 | Magma Forged Band (22255) | 16.3 |  |  |  | 16.3 | 23.7 | 16.3 | 27.6 | 18.8 | 26.5 | 20.8 | top |  |
| 62 | Loop of Lingering Echoes (278433) | 23.4 |  |  |  | 23.4 | 26.8 | 23.4 | 20.5 | 17.7 | 21.9 | 22.0 | top |  |
| 63 | Don Rodrigo's Band (21563) | 22.8 |  |  |  | 22.8 | 26.0 | 22.8 | 23.4 | 19.9 | 21.6 | 21.0 | top |  |
| 65 | Band of Flesh (13373) | 20.2 |  |  |  | 20.2 | 25.2 | 20.2 | 25.5 | 24.2 | 20.9 | 20.0 | top |  |
| 71 | Ouroboros Ring (260216) | 20.6 |  |  |  | 20.6 | 23.7 | 20.6 | 23.0 | 22.8 | 17.7 | 17.9 | top |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 119 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stormpike Insignia Rank 6 (17904) | 15.8 |  |  |  | 15.8 | 21.5 | 15.8 | 18.7 | 11.5 | 43.5 | 22.6 | top, guide: unmodelled use |  |
| 2 | Onyxia Blood Talisman (18406) | 15.0 |  |  |  | 15.0 | 24.1 | 15.0 | 20.4 | 14.2 | 41.3 | 22.5 | top |  |
| 3 | Prism of Duality (278304) | 0.0 | 0.3 |  |  | 0.3 | 34.1 | 0.3 | 0.3 | 0.3 | 0.3 | 0.3 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 8.1 |  |  |  | 8.1 | 20.1 | 8.1 | 17.0 | 11.4 | 32.6 | 14.3 | top, guide |  |
| 5 | Seed of Eternity (278208) | 14.2 |  |  |  | 14.2 | 25.6 | 14.2 | 22.8 | 19.6 | 32.3 | 18.7 | top |  |
| 6 | Smolderweb's Eye (13213) | 0.7 |  |  |  | 0.7 | 28.6 | 0.7 | 0.5 | 0.3 | 0.4 | 0.3 | top |  |
| 7 | The Hanging Thread (278939) | 17.9 |  |  |  | 17.9 | 21.2 | 17.9 | 23.3 | 22.2 | 18.8 | 18.5 | top |  |
| 8 | Cleansed Vilebranch Medallion (270275) | 2.9 |  |  |  | 2.9 | 22.8 | 2.9 | 2.8 | 2.5 | 2.9 | 2.9 | top |  |
| 9 | Smotts' Compass (4130) | 7.9 |  |  |  | 7.9 | 10.8 | 7.9 | 9.3 | 5.7 | 21.8 | 11.3 | top |  |
| 10 | Mark of Tyranny (13966) | 7.9 |  |  |  | 7.9 | 10.8 | 7.9 | 9.3 | 5.7 | 21.8 | 11.3 | top, guide |  |
| 11 | Stormpike Insignia Rank 3 (17901) | 7.9 |  |  |  | 7.9 | 10.8 | 7.9 | 9.3 | 5.7 | 21.8 | 11.3 | top, unvalued: unmodelled use |  |
| 12 | Stormpike Insignia Rank 4 (17902) | 7.9 |  |  |  | 7.9 | 10.8 | 7.9 | 9.3 | 5.7 | 21.8 | 11.3 | top, unvalued: unmodelled use |  |
| 13 | Stormpike Insignia Rank 5 (17903) | 7.9 |  |  |  | 7.9 | 10.8 | 7.9 | 9.3 | 5.7 | 21.8 | 11.3 | top, unvalued: unmodelled use |  |
| 14 | Arena Grand Master (19024) | 7.9 |  |  |  | 7.9 | 10.8 | 7.9 | 9.3 | 5.7 | 21.8 | 11.3 | top, unvalued: unmodelled use |  |
| 15 | Adaptive Combat Assistant (272437) | 12.9 | 3.5 |  |  | 16.3 | 21.0 | 16.3 | 12.0 | 9.3 | 15.4 | 10.1 | top |  |
| 16 | Chained Essence of Eranikus (10455) | 0.0 | 20.5 |  |  | 20.5 | 20.5 | 20.5 | 20.5 | 20.5 | 20.5 | 20.5 | top, current |  |
| 17 | Inverted Stopwatch (278975) | 13.0 |  |  |  | 13.0 | 20.3 | 13.0 | 13.9 | 11.8 | 12.5 | 12.1 | top |  |
| 18 | The Lion Horn of Stormwind (14557) | 5.0 |  |  |  | 5.0 | 12.4 | 5.0 | 10.5 | 7.0 | 20.0 | 8.8 | top |  |
| 19 | Blackhand's Breadth (13965) | 11.8 | 5.4 |  |  | 17.2 | 18.8 | 17.2 | 14.5 | 12.9 | 15.8 | 15.8 | top, current |  |
| 20 | Infernal Lasso (219345) | 2.9 | 14.8 |  |  | 17.7 | 18.1 | 17.7 | 17.7 | 17.9 | 17.6 | 17.7 | top |  |
| 21 | Darkmoon Card: Heroism (19287) | 0.0 | 17.9 |  |  | 17.9 | 17.9 | 17.9 | 17.9 | 17.9 | 17.9 | 17.9 | top |  |
| 22 | Hand of Justice (11815) | 2.5 | 13.8 |  |  | 16.3 | 16.4 | 16.3 | 16.1 | 15.9 | 16.3 | 16.3 | top |  |
| 23 | Demon's Blood (10779) | 6.1 |  |  |  | 6.1 | 10.6 | 6.1 | 13.0 | 9.5 | 15.3 | 8.9 | top |  |
| 24 | Fingerbreaker Stamp (276743) | 3.7 |  |  |  | 3.7 | 9.3 | 3.7 | 7.9 | 5.3 | 15.0 | 6.6 | top |  |
| 25 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 14.1 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, unvalued: unmodelled use |  |
| 26 | Heart of Wyrmthalak (22321) | 0.0 | 14.0 |  |  | 14.0 | 14.0 | 14.0 | 14.0 | 14.0 | 14.0 | 14.0 | top |  |
| 27 | Scalding Flamehoof (280074) | 9.0 |  |  |  | 9.0 | 12.5 | 9.0 | 13.3 | 10.2 | 12.3 | 10.5 | top |  |
| 28 | Volunteer's Lucky Seal (271906) | 9.9 |  |  |  | 9.9 | 12.1 | 9.9 | 12.3 | 13.1 | 9.0 | 9.2 | top |  |
| 30 | Talisman of Arathor (20071) | 9.6 |  |  |  | 9.6 | 12.1 | 9.6 | 11.6 | 12.9 | 8.7 | 9.2 | top, unvalued: unmodelled use |  |
| 31 | Darkmoon Card: Maelstrom (19289) | 0.0 | 10.8 |  |  | 10.8 | 10.8 | 10.8 | 10.8 | 10.8 | 10.8 | 10.8 | top |  |
| 32 | Talisman of Arathor (21117) | 8.0 |  |  |  | 8.0 | 10.1 | 8.0 | 9.7 | 10.8 | 7.2 | 7.7 | top, unvalued: unmodelled use |  |
| 33 | Enriched Seal (271903) | 7.4 |  |  |  | 7.4 | 9.9 | 7.4 | 9.7 | 10.6 | 6.9 | 7.4 | top |  |
| 34 | Ultra-Flash Shadow Reflector (18639) | 4.8 |  |  |  | 4.8 | 5.9 | 4.8 | 10.3 | 8.0 | 7.1 | 6.0 | unvalued: unmodelled use |  |
| 35 | Parachute-Priest Pager (274761) | 4.8 |  |  |  | 4.8 | 5.9 | 4.8 | 10.3 | 8.0 | 7.1 | 6.0 | top |  |
| 37 | Cleansed Vilebranch Icon (270276) | 8.8 |  |  |  | 8.8 | 9.9 | 8.8 | 7.4 | 6.8 | 7.9 | 8.1 | top |  |
| 38 | Guardian Talisman (1490) | 7.2 |  |  |  | 7.2 | 9.1 | 7.2 | 8.7 | 9.7 | 6.5 | 6.9 | top |  |
| 40 | Bolt's Charged Eyeball (280032) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | 8.3 | top |  |
| 41 | Barov Peasant Caller (14023) | 0.0 | 8.1 |  |  | 8.1 | 8.1 | 8.1 | 8.1 | 8.1 | 8.1 | 8.1 | top |  |
| 52 | Vigilance Charm (18370) | 4.6 |  |  |  | 4.6 | 4.9 | 4.6 | 4.3 | 4.0 | 4.8 | 4.7 | guide |  |
| 68 | Heart of Noxxion (17744) | 1.6 |  |  |  | 1.6 | 1.1 | 1.6 | 1.1 | 0.6 | 0.9 | 0.8 | unvalued: unmodelled use |  |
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
| 111 | Thunderbrew's Boot Flask (744) | -0.3 |  |  |  | -0.3 | -0.1 | -0.3 | -0.0 | -0.1 | -0.2 | -0.2 | unvalued: unmodelled use |  |
| 112 | Ankh of Life (1713) | -0.4 |  |  |  | -0.4 | -0.2 | -0.4 | -0.1 | -0.1 | -0.3 | -0.3 | unvalued: unmodelled use |  |

## mainhand (33 of 594 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 365.6 |  |  | 365.6 | 365.6 | 365.6 | 365.6 | 365.6 | 365.6 | 365.6 | top, current |  |
| 2 | Amalgamation Splitter (280207) | 16.0 |  | 132.8 |  | 148.8 | 157.4 | 148.8 | 162.3 | 152.5 | 160.5 | 153.8 | top |  |
| 3 | Greenhammer (279261) | 14.6 |  | 111.6 |  | 126.2 | 160.6 | 126.2 | 135.1 | 130.2 | 132.3 | 128.8 | top, guide |  |
| 4 | Stormwraith's Talon (278220) | 31.4 |  | 118.2 |  | 149.6 | 160.2 | 149.6 | 150.8 | 143.9 | 152.3 | 144.6 | top |  |
| 5 | Bandalar's Grasp (278209) | 39.8 |  | 83.1 |  | 122.9 | 159.8 | 122.9 | 124.5 | 126.6 | 120.9 | 122.8 | top |  |
| 6 | Dreadmire Hatchet (278227) | 11.1 |  | 143.2 |  | 154.3 | 156.1 | 154.3 | 155.1 | 155.5 | 154.0 | 154.3 | top |  |
| 7 | Deepscar Knucklebreaker (278555) | 13.7 |  | 139.9 |  | 153.6 | 155.7 | 153.6 | 152.8 | 152.3 | 152.5 | 152.7 | top |  |
| 8 | Deathbringer (17068) | 0.0 | 7.7 | 144.0 |  | 151.8 | 151.8 | 151.8 | 151.8 | 151.8 | 151.8 | 151.8 | top |  |
| 9 | Ironfoe (11684) | 0.0 | 48.9 | 102.4 |  | 151.3 | 151.3 | 151.3 | 151.3 | 151.3 | 151.3 | 151.3 | top, guide |  |
| 10 | Beastbreaker (278222) | 9.4 |  | 130.4 |  | 139.7 | 141.4 | 139.7 | 140.7 | 141.2 | 139.2 | 139.5 | top |  |
| 11 | Eskhandar's Right Claw (18203) | 0.0 | 16.8 | 119.9 | 4.1 | 140.8 | 140.8 | 140.8 | 140.8 | 140.8 | 140.8 | 140.8 | top |  |
| 12 | The Tangleclaw (278668) | 48.3 |  | 78.6 |  | 126.9 | 134.6 | 126.9 | 130.5 | 130.8 | 125.1 | 126.6 | top |  |
| 13 | Riftbite (278665) | 0.0 |  | 127.7 |  | 127.7 | 127.7 | 127.7 | 127.7 | 127.7 | 127.7 | 127.7 | top |  |
| 14 | Bagh Nakh (250618) | 12.2 |  | 101.2 |  | 113.3 | 120.6 | 113.3 | 125.3 | 115.8 | 124.4 | 118.1 | top |  |
| 15 | Secare'alas, Edge of Shattering Skies (278461) | 6.4 | 3.9 | 75.9 |  | 86.2 | 124.4 | 86.2 | 87.5 | 88.4 | 85.5 | 85.9 | top |  |
| 16 | Axe of the Deep Woods (811) | 0.0 | 22.9 | 101.4 |  | 124.2 | 124.2 | 124.2 | 124.2 | 124.2 | 124.2 | 124.2 | top |  |
| 17 | Guerrilla's Jagged Mace (271936) | 12.5 |  | 103.4 |  | 115.9 | 118.7 | 115.9 | 118.0 | 119.2 | 114.9 | 115.5 | top |  |
| 18 | Mass of McGowan (13006) | 12.6 |  | 102.4 |  | 114.9 | 117.3 | 114.9 | 116.4 | 117.1 | 114.3 | 114.8 | top |  |
| 19 | Stormstrike Hammer (19104) | 6.9 |  | 107.7 |  | 114.6 | 115.0 | 114.6 | 114.2 | 113.7 | 114.9 | 114.8 | top |  |
| 20 | Lightcrest Hammer (276419) | 0.0 | 29.2 | 85.0 |  | 114.2 | 114.2 | 114.2 | 114.2 | 114.2 | 114.2 | 114.2 | top |  |
| 21 | Cinderedge Crescent (280029) | 16.8 |  | 93.7 |  | 110.5 | 113.6 | 110.5 | 110.6 | 110.7 | 109.0 | 109.5 | top |  |
| 23 | Well Balanced Axe (18347) | 14.1 |  | 86.7 |  | 100.8 | 108.0 | 100.8 | 111.8 | 104.2 | 109.8 | 104.7 | top |  |
| 30 | Hand of Edward the Odd (2243) | 37.1 | 2.9 | 59.1 |  | 99.1 | 105.4 | 99.1 | 100.4 | 100.7 | 97.6 | 99.2 | guide |  |
| 51 | Masterwork Stormhammer (12794) | 0.0 | 8.3 | 83.3 |  | 91.7 | 91.7 | 91.7 | 91.7 | 91.7 | 91.7 | 91.7 | guide |  |
| 54 | Demonfork (12621) | 0.0 |  | 90.7 |  | 90.7 | 90.7 | 90.7 | 90.7 | 90.7 | 90.7 | 90.7 | unvalued: unmodelled chance on hit |  |
| 74 | Hurd Smasher (13198) | 0.0 |  | 78.7 |  | 78.7 | 78.7 | 78.7 | 78.7 | 78.7 | 78.7 | 78.7 | unvalued: unmodelled chance on hit |  |
| 82 | Fist of Stone (17733) | 8.6 |  | 61.7 |  | 70.4 | 72.7 | 70.4 | 72.4 | 73.5 | 69.5 | 70.1 | unvalued: unmodelled chance on hit |  |
| 83 | Serenity (12781) | 0.0 |  | 72.5 |  | 72.5 | 72.5 | 72.5 | 72.5 | 72.5 | 72.5 | 72.5 | unvalued: unmodelled chance on hit |  |
| 100 | Fist of Stone (17943) | 2.8 |  | 60.8 |  | 63.6 | 63.7 | 63.6 | 63.8 | 63.2 | 62.8 | 62.7 | unvalued: unmodelled chance on hit |  |
| 101 | Fist of the Damned (10804) | 1.2 |  | 58.1 |  | 59.3 | 61.2 | 59.3 | 60.7 | 59.8 | 63.1 | 60.3 | unvalued: unmodelled chance on hit |  |
| 140 | Keris of Zul'Serak (12582) | 0.0 | 3.7 | 29.5 |  | 33.2 | 33.2 | 33.2 | 33.2 | 33.2 | 33.2 | 33.2 | guide |  |
| 154 | Julie's Dagger (6660) | 0.0 |  | 15.2 |  | 15.2 | 15.2 | 15.2 | 15.2 | 15.2 | 15.2 | 15.2 | unvalued: unmodelled chance on hit |  |
| 159 | Enchanted Azsharite Felbane Dagger (10697) | 3.8 |  | 6.6 |  | 10.3 | 10.6 | 10.3 | 10.1 | 9.8 | 10.3 | 10.3 | unvalued: unmodelled use |  |

## offhand (64 of 2053 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 209.0 |  |  |  | 209.0 | 246.1 | 209.0 | 223.3 | 184.7 | 170.9 | 158.4 | top, top shield, current |  |
| 2 | Bulwark of Lost Seasons (278216) | 204.4 |  |  |  | 204.4 | 218.7 | 204.4 | 223.9 | 182.7 | 181.6 | 157.6 | top, top shield |  |
| 3 | Barrow Bastion (278992) | 201.3 |  |  |  | 201.3 | 216.3 | 201.3 | 220.0 | 178.5 | 190.0 | 159.3 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 203.8 |  |  |  | 203.8 | 213.0 | 203.8 | 214.7 | 178.5 | 166.3 | 154.8 | top, top shield, guide |  |
| 5 | Observer's Shield (18485) | 160.5 |  |  |  | 160.5 | 195.4 | 160.5 | 171.6 | 140.4 | 130.8 | 120.6 | top, top shield |  |
| 6 | The Immovable Object (19321) | 177.1 |  |  |  | 177.1 | 182.7 | 177.1 | 189.7 | 157.1 | 152.7 | 140.0 | top, top shield |  |
| 7 | Draconian Deflector (12602) | 165.8 |  |  |  | 165.8 | 179.8 | 165.8 | 183.4 | 148.0 | 154.3 | 129.7 | top, top shield |  |
| 8 | Sacred Protector (16998) | 167.6 |  |  |  | 167.6 | 175.5 | 167.6 | 180.1 | 149.5 | 137.0 | 127.0 | top, top shield |  |
| 9 | Skullflame Shield (1168) | 163.6 | 2.5 |  |  | 166.0 | 170.2 | 166.0 | 178.8 | 144.3 | 135.3 | 123.5 | top, top shield, guide |  |
| 10 | Darrowshire Strongguard (14002) | 164.8 |  |  |  | 164.8 | 174.0 | 164.8 | 178.8 | 145.2 | 143.3 | 125.6 | top, top shield |  |
| 11 | Rattlecage Buckler (14528) | 165.5 |  |  |  | 165.5 | 172.6 | 165.5 | 178.6 | 146.3 | 136.2 | 125.5 | top, top shield |  |
| 12 | Triumphant Shield of the Monkey (15687, suffix 614) | 157.1 |  |  |  | 157.1 | 167.6 | 157.1 | 177.1 | 140.5 | 139.1 | 123.9 | top |  |
| 13 | Draconian Aegis of the Legion (22336) | 166.0 |  |  |  | 166.0 | 171.6 | 166.0 | 176.8 | 146.0 | 135.4 | 125.1 | top, top shield |  |
| 14 | Masterwork Shield of Blocking (10271, suffix 1678) | 129.4 |  |  |  | 129.4 | 148.4 | 129.4 | 158.7 | 113.0 | 153.8 | 110.1 | top, top shield |  |
| 14 | Masterwork Shield of the Monkey (10271, suffix 612) | 156.3 |  |  |  | 156.3 | 166.6 | 156.3 | 176.1 | 139.4 | 138.4 | 123.2 | top |  |
| 15 | Hyperion Shield of Blocking (10367, suffix 1678) | 129.4 |  |  |  | 129.4 | 148.4 | 129.4 | 158.7 | 113.0 | 153.8 | 110.1 | top, top shield |  |
| 15 | Hyperion Shield of the Monkey (10367, suffix 612) | 156.3 |  |  |  | 156.3 | 166.6 | 156.3 | 176.1 | 139.4 | 138.4 | 123.2 | top |  |
| 16 | Exalted Shield of Blocking (14982, suffix 1677) | 129.4 |  |  |  | 129.4 | 148.4 | 129.4 | 158.7 | 113.0 | 153.8 | 110.1 | top, top shield |  |
| 16 | Exalted Shield of the Monkey (14982, suffix 612) | 156.3 |  |  |  | 156.3 | 166.6 | 156.3 | 176.1 | 139.4 | 138.4 | 123.2 | top |  |
| 17 | Raptorscale Bulwark (280014) | 166.7 |  |  |  | 166.7 | 171.1 | 166.7 | 175.5 | 141.2 | 143.5 | 127.9 | top, top shield |  |
| 18 | Antique Bulwark (281637) | 157.9 |  |  |  | 157.9 | 171.1 | 157.9 | 174.5 | 142.9 | 144.0 | 123.3 | top |  |
| 19 | Crest of Supremacy (10835) | 156.0 |  |  |  | 156.0 | 169.1 | 156.0 | 174.4 | 139.1 | 143.3 | 123.8 | top |  |
| 20 | Mercurial Guard of Blocking (10158, suffix 1677) | 127.3 |  |  |  | 127.3 | 146.3 | 127.3 | 156.4 | 111.2 | 151.9 | 108.4 | top, top shield |  |
| 20 | Mercurial Guard of the Monkey (10158, suffix 612) | 154.1 |  |  |  | 154.1 | 164.5 | 154.1 | 173.9 | 137.6 | 136.5 | 121.5 | top |  |
| 21 | Dreadguard's Protector (18756) | 163.9 |  |  |  | 163.9 | 168.7 | 163.9 | 173.6 | 142.2 | 134.4 | 123.8 | top |  |
| 22 | Intricately Runed Shield (18696) | 162.2 |  |  |  | 162.2 | 166.6 | 162.2 | 173.1 | 142.4 | 140.2 | 128.3 | top, top shield |  |
| 23 | Avalanchion's Stony Hide (18673) | 160.9 |  |  |  | 160.9 | 167.0 | 160.9 | 172.8 | 144.0 | 135.5 | 124.9 | top |  |
| 24 | Husk of Nerub'enkan (13529) | 160.5 |  |  |  | 160.5 | 167.2 | 160.5 | 172.3 | 141.0 | 133.6 | 120.6 | top |  |
| 25 | Burrow Barricade (274418) | 160.2 |  |  |  | 160.2 | 166.7 | 160.2 | 172.0 | 142.9 | 129.5 | 119.8 | top |  |
| 26 | Argent Defender (13243) | 160.4 |  |  |  | 160.4 | 166.0 | 160.4 | 171.7 | 141.5 | 130.2 | 119.9 | top |  |
| 27 | Demon Guard of Blocking (10366, suffix 1675) | 129.6 |  |  |  | 129.6 | 144.7 | 129.6 | 153.4 | 112.6 | 141.7 | 106.7 | top |  |
| 29 | Plague Defiled Buckler (276456) | 159.4 |  |  |  | 159.4 | 164.5 | 159.4 | 169.6 | 139.8 | 129.6 | 119.7 | top |  |
| 32 | Bloodfur Bulwark (280063) | 147.7 |  |  |  | 147.7 | 160.2 | 147.7 | 169.0 | 131.4 | 149.2 | 121.4 | top |  |
| 35 | Heroic Guard of Blocking (15887, suffix 1676) | 127.7 |  |  |  | 127.7 | 142.6 | 127.7 | 151.3 | 110.9 | 140.3 | 105.5 | top |  |
| 39 | Barrier Shield (18499) | 145.0 |  |  |  | 145.0 | 155.2 | 145.0 | 164.8 | 125.2 | 149.1 | 120.0 | top |  |
| 90 | Scepter of Interminable Focus (22329) | 14.8 |  |  |  | 14.8 | 31.7 | 14.8 | 12.6 | 10.4 | 13.3 | 13.4 | top held |  |
| 91 | Skull of Burning Shadows (13524) | 2.4 |  |  |  | 2.4 | 31.1 | 2.4 | 5.1 | 4.0 | 3.5 | 3.0 | top held |  |
| 92 | Cloud Stone (17737) | 4.2 |  |  |  | 4.2 | 27.9 | 4.2 | 3.9 | 4.2 | 3.3 | 3.3 | top held |  |
| 93 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 15.7 |  |  |  | 15.7 | 23.3 | 15.7 | 27.0 | 19.7 | 24.6 | 19.5 | top held |  |
| 94 | Master's Rod of the Monkey (15942, suffix 614) | 15.7 |  |  |  | 15.7 | 23.3 | 15.7 | 27.0 | 19.7 | 24.6 | 19.5 | top held |  |
| 95 | Eternal Rod of the Monkey (15989, suffix 614) | 15.7 |  |  |  | 15.7 | 23.3 | 15.7 | 27.0 | 19.7 | 24.6 | 19.5 | top held |  |
| 96 | Despair's End (278405) | 21.1 |  |  |  | 21.1 | 26.6 | 21.1 | 24.3 | 25.1 | 19.7 | 20.7 | top held |  |
| 97 | Tome of Knowledge (13385) | 18.3 |  |  |  | 18.3 | 25.1 | 18.3 | 26.6 | 20.4 | 24.8 | 21.2 | top held |  |
| 98 | Elegant Scepter of Agility (15940, suffix 267) | 9.4 |  |  |  | 9.4 | 16.6 | 9.4 | 22.2 | 10.6 | 22.7 | 15.1 | top held |  |
| 98 | Elegant Scepter of the Monkey (15940, suffix 611) | 14.3 |  |  |  | 14.3 | 21.1 | 14.3 | 24.5 | 17.9 | 22.3 | 17.7 | top held |  |
| 99 | Bonecaster's Star of Agility (15986, suffix 267) | 9.4 |  |  |  | 9.4 | 16.6 | 9.4 | 22.2 | 10.6 | 22.7 | 15.1 | top held |  |
| 99 | Bonecaster's Star of the Monkey (15986, suffix 611) | 14.3 |  |  |  | 14.3 | 21.1 | 14.3 | 24.5 | 17.9 | 22.3 | 17.7 | top held |  |
| 100 | Astral Orb of Agility (15987, suffix 267) | 9.4 |  |  |  | 9.4 | 16.6 | 9.4 | 22.2 | 10.6 | 22.7 | 15.1 | top held |  |
| 100 | Astral Orb of the Monkey (15987, suffix 611) | 14.3 |  |  |  | 14.3 | 21.1 | 14.3 | 24.5 | 17.9 | 22.3 | 17.7 | top held |  |
| 101 | Resplendent Orb of Agility (15988, suffix 267) | 9.4 |  |  |  | 9.4 | 16.6 | 9.4 | 22.2 | 10.6 | 22.7 | 15.1 | top held |  |
| 101 | Resplendent Orb of the Monkey (15988, suffix 611) | 14.3 |  |  |  | 14.3 | 21.1 | 14.3 | 24.5 | 17.9 | 22.3 | 17.7 | top held |  |
| 102 | Insurgent's Manifesto (271932) | 19.3 |  |  |  | 19.3 | 24.2 | 19.3 | 22.5 | 23.9 | 17.8 | 18.7 | top held |  |
| 103 | Ancient Cornerstone Grimoire (17067) | 19.3 |  |  |  | 19.3 | 24.1 | 19.3 | 21.6 | 21.7 | 18.3 | 19.1 | top held, unvalued: unmodelled use |  |
| 107 | Councillor's Scepter of Agility (15939, suffix 212) | 8.8 |  |  |  | 8.8 | 15.5 | 8.8 | 20.7 | 9.9 | 21.1 | 14.1 | top held |  |
| 109 | Arachnidian Branch of Agility (15985, suffix 212) | 8.8 |  |  |  | 8.8 | 15.5 | 8.8 | 20.7 | 9.9 | 21.1 | 14.1 | top held |  |
| 113 | Insurgent's Manifesto (271933) | 15.4 |  |  |  | 15.4 | 19.4 | 15.4 | 18.1 | 19.2 | 14.2 | 15.0 | top held |  |
| 114 | Tome of the Lost (22253) | 15.6 |  |  |  | 15.6 | 19.2 | 15.6 | 17.4 | 18.0 | 14.7 | 15.4 | top held |  |
| 115 | Brightly Glowing Stone (18523) | 14.8 |  |  |  | 14.8 | 18.2 | 14.8 | 17.2 | 18.9 | 13.5 | 14.4 | top held |  |
| 117 | Faintly Glowing Orb (279912) | 14.1 |  |  |  | 14.1 | 17.4 | 14.1 | 16.6 | 18.1 | 12.9 | 13.7 | top held |  |
| 118 | Obsidian Bauble (18316) | 14.9 |  |  |  | 14.9 | 17.7 | 14.9 | 14.0 | 12.7 | 13.9 | 14.2 | top held |  |
| 121 | Book of the Dead (13353) | 12.1 |  |  |  | 12.1 | 16.1 | 12.1 | 14.4 | 14.1 | 11.4 | 11.9 | unvalued: unmodelled use |  |
| 131 | Furbolg Medicine Pouch (16768) | 8.0 |  |  |  | 8.0 | 10.1 | 8.0 | 9.7 | 10.8 | 7.2 | 7.7 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 2.0 |  |  |  | 2.0 | 2.4 | 2.0 | 2.2 | 2.2 | 1.9 | 2.0 | unvalued: unmodelled use |  |
| 162 | Lapidis Tankard of Tidesippe (4696) | -7.9 |  |  |  | -7.9 | -14.1 | -7.9 | -20.1 | -9.0 | -21.1 | -13.5 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 9.4 |  |  | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | 9.4 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |


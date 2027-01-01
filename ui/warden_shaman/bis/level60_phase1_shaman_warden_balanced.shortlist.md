# Shortlist: shaman_warden_balanced

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `6c21ea31d118ac81b006`, in 5m28s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 9.3% (above 8% hit), Defense 368.0 (below 440 Defense), miss+dodge+parry+block 61.9% (below uncrushable).

Final set: hit 8.3% (above 8% hit), Defense 380.0 (below 440 Defense), miss+dodge+parry+block 62.4% (below uncrushable).

Weights per point (the six largest):

- current: Parry 4.5461, Dodge 4.2210, Crit 3.7836, MeleeHaste 3.6749, Block -1.6169, Expertise 1.5489
- below 8% hit: Hit 11.7188, Parry 4.6187, Crit 4.4589, Dodge 4.2011, MeleeHaste 3.3192, Expertise 2.9514
- above 8% hit: Parry 4.5461, Dodge 4.2210, Crit 3.7836, MeleeHaste 3.6749, Block -1.6169, Expertise 1.5489
- below 440 Defense: Parry 7.0683, Dodge 6.8591, Expertise 5.1280, Crit 4.3410, MeleeHaste 4.2127, Block 1.5972
- above 440 Defense: Parry 6.9437, Dodge 6.5659, Crit 4.4766, MeleeHaste 3.4668, Expertise 3.0729, Defense 0.6956
- below uncrushable: Parry 7.3163, Dodge 6.3455, Crit 4.0419, MeleeHaste 3.8957, Block 1.8819, Defense 0.8926
- above uncrushable: Parry 14.4055, Dodge 14.3464, Block 8.3921, MeleeHaste 4.8087, Crit 4.0332, Defense 1.8236

## head (43 of 1927 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 46.7 |  |  |  | 46.7 | 66.4 | 46.7 | 49.7 | 40.4 | 38.8 | 59.8 | top, current |  |
| 2 | Hood of Fractured Halls (278972) | 34.9 |  |  |  | 34.9 | 58.0 | 34.9 | 37.0 | 30.7 | 29.5 | 43.0 | top |  |
| 3 | Mask of the Dreadmother (278936) | 42.7 |  |  |  | 42.7 | 44.7 | 42.7 | 50.5 | 36.2 | 35.5 | 55.9 | top |  |
| 4 | Howling Peak Helm (279515) | 44.6 |  |  |  | 44.6 | 48.2 | 44.6 | 47.2 | 38.2 | 37.2 | 55.4 | top |  |
| 5 | Mask of Festering Madness (278237) | 35.2 |  |  |  | 35.2 | 53.2 | 35.2 | 38.0 | 31.3 | 28.8 | 46.0 | top |  |
| 6 | Starsong Circlet (278457) | 28.0 |  |  |  | 28.0 | 52.9 | 28.0 | 31.3 | 24.6 | 23.1 | 26.3 | top |  |
| 7 | Spiritcaller Headdress (280963) | 35.7 |  |  | 0.7 | 36.4 | 51.3 | 36.4 | 40.1 | 31.0 | 29.6 | 33.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 8 | Roostkeeper's Visage (278273) | 40.4 |  |  |  | 40.4 | 40.5 | 40.4 | 51.2 | 34.4 | 30.5 | 46.2 | top |  |
| 9 | Outlaw's Collar (279253) | 42.6 |  |  |  | 42.6 | 44.8 | 42.6 | 45.9 | 37.8 | 33.8 | 49.1 | top |  |
| 10 | Thaloruun, Crown of the Wild King (278488) | 40.0 |  |  |  | 40.0 | 45.8 | 40.0 | 46.5 | 38.9 | 33.1 | 48.2 | top |  |
| 11 | Black Dragonscale Helm (252605) | 36.5 |  |  |  | 36.5 | 41.5 | 36.5 | 38.5 | 33.1 | 34.4 | 47.6 | top |  |
| 12 | Helm of the Murkwatch (278417) | 34.7 |  |  |  | 34.7 | 47.1 | 34.7 | 35.7 | 27.4 | 26.6 | 30.2 | top |  |
| 13 | Helm of Narv (2245) | 43.4 |  |  |  | 43.4 | 43.9 | 43.4 | 46.0 | 36.0 | 32.9 | 46.8 | top, guide |  |
| 14 | Beaststalker's Cap (16677) | 37.9 |  |  | 2.0 | 39.8 | 41.9 | 39.8 | 42.1 | 33.9 | 32.4 | 46.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Shapeshifter's Helm (270117) | 30.6 |  |  |  | 30.6 | 34.2 | 30.6 | 36.2 | 26.8 | 27.3 | 45.7 | top |  |
| 16 | Spiritcaller Crown (280957) | 39.5 |  |  | 1.8 | 41.4 | 41.2 | 41.4 | 45.3 | 35.2 | 31.6 | 36.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 17 | Mask of the Unforgiven (13404) | 21.4 |  |  |  | 21.4 | 44.9 | 21.4 | 25.9 | 18.3 | 18.0 | 25.1 | top |  |
| 18 | Backwood Helm (18421) | 36.4 |  |  |  | 36.4 | 39.7 | 36.4 | 39.0 | 32.3 | 31.0 | 44.1 | top, guide |  |
| 19 | Dinofrill Casque (280019) | 39.7 |  |  |  | 39.7 | 41.2 | 39.7 | 42.5 | 34.2 | 31.4 | 43.9 | top, guide |  |
| 20 | Helmet of Ten Storms (16947) | 40.2 |  |  |  | 40.2 | 38.5 | 40.2 | 42.1 | 32.9 | 31.5 | 35.0 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Triumphant Skullcap of Agility (15684, suffix 370) | 27.2 |  |  |  | 27.2 | 32.7 | 27.2 | 29.4 | 24.8 | 24.6 | 40.9 | top |  |
| 22 | Masterwork Circlet of Agility (10272, suffix 370) | 27.0 |  |  |  | 27.0 | 32.5 | 27.0 | 29.3 | 24.7 | 24.5 | 40.7 | top |  |
| 23 | Shadowcraft Cap (16707) | 30.2 |  |  | 2.0 | 32.1 | 34.6 | 32.1 | 34.4 | 28.2 | 25.9 | 39.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Mercurial Circlet of Agility (10160, suffix 369) | 26.3 |  |  |  | 26.3 | 31.6 | 26.3 | 28.5 | 24.0 | 23.8 | 39.5 | top |  |
| 25 | Magnificent Helmet of Agility (15670, suffix 369) | 26.1 |  |  |  | 26.1 | 31.4 | 26.1 | 28.3 | 23.9 | 23.7 | 39.3 | top |  |
| 26 | Warbear Helm (252485) | 37.0 |  |  |  | 37.0 | 37.1 | 37.0 | 39.2 | 30.9 | 27.7 | 39.2 | top |  |
| 27 | Face of The Five Thunders (227021) | 35.2 |  |  | 1.7 | 36.9 | 36.7 | 36.9 | 38.3 | 31.5 | 30.8 | 33.6 | top |  |
| 28 | Savage Gladiator Helm (11729) | 34.6 |  |  | 1.7 | 36.3 | 36.1 | 36.3 | 38.2 | 30.0 | 27.7 | 37.5 | top, guide |  |
| 30 | Crown of the Hollow Queen (278615) | 24.1 |  |  |  | 24.1 | 38.0 | 24.1 | 26.1 | 20.9 | 19.8 | 22.6 | top |  |
| 31 | Phantomspeaker Mask (278450) | 36.5 |  |  |  | 36.5 | 35.6 | 36.5 | 37.9 | 30.1 | 29.5 | 33.0 | top |  |
| 33 | Coif of The Five Thunders (227002) | 32.7 |  |  | 1.7 | 34.4 | 37.4 | 34.4 | 37.0 | 30.5 | 30.4 | 32.9 | top |  |
| 35 | Skyfury Helm (20134) | 34.8 |  |  |  | 34.8 | 34.4 | 34.8 | 36.7 | 29.8 | 28.5 | 31.5 | top |  |
| 49 | Spiritcaller Helmet (280951) | 33.1 |  |  | 0.5 | 33.6 | 31.9 | 33.6 | 34.7 | 26.5 | 25.5 | 29.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Crown of The Five Thunders (227013) | 31.2 |  |  | 1.7 | 32.8 | 32.2 | 32.8 | 34.2 | 27.6 | 26.9 | 29.9 | set partner |  |
| 66 | Coif of Elements (16667) | 27.7 |  |  | 2.2 | 29.9 | 29.2 | 29.9 | 30.6 | 24.4 | 24.7 | 27.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Defias Enforcer's Mask (287019) | 20.8 |  |  |  | 20.8 | 20.5 | 20.8 | 25.1 | 18.2 | 12.7 | 16.9 | unvalued: set not in the sim |  |
| 109 | Dreadmist Mask (16698) | 19.2 |  |  | 2.2 | 21.4 | 20.7 | 21.4 | 21.8 | 17.8 | 17.4 | 20.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Wildheart Cowl (16720) | 17.7 |  |  | 3.1 | 20.8 | 20.5 | 20.8 | 21.3 | 17.5 | 17.5 | 19.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Crown (16693) | 16.9 |  |  | 2.2 | 19.1 | 18.5 | 19.1 | 19.5 | 15.8 | 15.6 | 18.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Magister's Crown (16686) | 17.1 |  |  | 2.2 | 19.3 | 19.0 | 19.3 | 19.4 | 16.1 | 16.6 | 18.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | The Postmaster's Band (13390) | 16.7 |  |  | 1.4 | 18.2 | 18.0 | 18.2 | 18.4 | 15.2 | 15.4 | 17.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 185 | Twilight Cultist Cowl (20408) | 2.4 |  |  |  | 2.4 | 2.3 | 2.4 | 2.5 | 1.8 | 2.0 | 2.0 | unvalued: set not in the sim |  |
| 186 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (41 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talisman of Evasion (13177) | 13.6 |  |  |  | 13.6 | 16.2 | 13.6 | 20.2 | 15.5 | 16.3 | 34.4 | top, guide |  |
| 2 | Hunter's Trophy (278980) | 13.6 |  |  |  | 13.6 | 33.8 | 13.6 | 14.7 | 12.1 | 10.7 | 18.6 | top |  |
| 3 | Oath of Elune (278538) | 20.3 |  |  |  | 20.3 | 19.5 | 20.3 | 26.4 | 19.6 | 18.6 | 33.1 | top |  |
| 4 | Evil Eye Pendant (18381) | 14.3 |  |  |  | 14.3 | 18.5 | 14.3 | 19.3 | 13.8 | 14.8 | 29.8 | top, guide |  |
| 5 | Amulet of the Darkmoon (19491) | 18.9 |  |  |  | 18.9 | 22.3 | 18.9 | 20.5 | 17.7 | 16.3 | 28.0 | top, guide |  |
| 6 | Skywarden Pendant (278298) | 13.1 |  |  |  | 13.1 | 27.3 | 13.1 | 14.4 | 12.7 | 11.5 | 19.5 | top |  |
| 7 | Onyxia Tooth Pendant (18404) | 12.6 |  |  |  | 12.6 | 25.7 | 12.6 | 13.9 | 12.2 | 10.8 | 15.8 | top |  |
| 8 | Horn of Ve'han (275736) | 9.9 |  |  |  | 9.9 | 24.9 | 9.9 | 13.0 | 8.0 | 7.9 | 13.6 | top |  |
| 9 | Prismatic Pendant of Eluding (12048, suffix 1772) | 9.5 |  |  |  | 9.5 | 11.4 | 9.5 | 12.7 | 11.9 | 11.5 | 24.6 | top |  |
| 9 | Prismatic Pendant of the Defender (12048, suffix 990423) | 11.4 |  |  |  | 11.4 | 11.0 | 11.4 | 14.0 | 9.2 | 8.9 | 13.8 | top |  |
| 9 | Prismatic Pendant of the Monkey (12048, suffix 613) | 12.4 |  |  |  | 12.4 | 13.4 | 12.4 | 13.4 | 10.9 | 9.5 | 16.3 | top |  |
| 10 | Locket of Forbidden Love (279498) | 19.0 |  |  |  | 19.0 | 22.6 | 19.0 | 24.4 | 20.2 | 14.6 | 23.3 | top, current | yes |
| 11 | Great Bear's Mark (278323) | 17.2 |  |  |  | 17.2 | 18.2 | 17.2 | 24.1 | 15.9 | 11.7 | 20.0 | top |  |
| 12 | Verek's Collar (11755) | 11.8 |  |  |  | 11.8 | 11.8 | 11.8 | 16.4 | 12.9 | 12.6 | 24.1 | top, guide |  |
| 13 | Jungle Necklace of Eluding (12046, suffix 1769) | 8.9 |  |  |  | 8.9 | 10.6 | 8.9 | 12.1 | 11.3 | 10.9 | 23.4 | top |  |
| 14 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 8.3 |  |  |  | 8.3 | 9.8 | 8.3 | 11.4 | 10.7 | 10.3 | 22.3 | top |  |
| 15 | Swamp Pendant of Eluding (12045, suffix 1767) | 8.3 |  |  |  | 8.3 | 9.8 | 8.3 | 11.4 | 10.7 | 10.3 | 22.3 | top |  |
| 16 | Scout's Medallion (19534) | 14.7 |  |  |  | 14.7 | 16.9 | 14.7 | 16.0 | 13.4 | 12.0 | 21.6 | top |  |
| 17 | Medallion of Grand Marshal Morris (13091) | 12.1 |  |  |  | 12.1 | 12.8 | 12.1 | 18.0 | 10.1 | 11.4 | 21.4 | top |  |
| 18 | Arctic Pendant of Eluding (12044, suffix 1764) | 7.7 |  |  |  | 7.7 | 9.0 | 7.7 | 10.8 | 10.2 | 9.8 | 21.2 | top |  |
| 19 | Star of Mystaria (12103) | 5.6 |  |  |  | 5.6 | 20.4 | 5.6 | 5.8 | 4.5 | 4.0 | 5.1 | top |  |
| 20 | King's Covenant (278495) | 6.3 |  |  |  | 6.3 | 20.2 | 6.3 | 6.2 | 5.9 | 6.4 | 6.5 | top |  |
| 21 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 10.1 | 9.6 | 9.2 | 20.0 | top |  |
| 22 | Vermilion Necklace of Eluding (12027, suffix 1760) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 10.1 | 9.6 | 9.2 | 20.0 | top |  |
| 23 | Obsidian Pendant of Eluding (12035, suffix 1760) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 10.1 | 9.6 | 9.2 | 20.0 | top |  |
| 24 | Granite Necklace of Eluding (12036, suffix 1760) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 10.1 | 9.6 | 9.2 | 20.0 | top |  |
| 25 | Pendant of Celerity (22340) | 5.8 |  |  |  | 5.8 | 19.7 | 5.8 | 6.5 | 6.0 | 5.7 | 11.4 | top |  |
| 26 | Gorget of Remorse (278475) | 13.1 |  |  |  | 13.1 | 19.6 | 13.1 | 17.5 | 12.7 | 7.5 | 10.9 | top |  |
| 27 | Nacreous Shell Necklace (22403) | 7.5 |  |  |  | 7.5 | 19.0 | 7.5 | 7.6 | 6.2 | 5.9 | 6.8 | top |  |
| 30 | Marble Necklace of Eluding (12034, suffix 1757) | 6.6 |  |  |  | 6.6 | 7.4 | 6.6 | 9.5 | 9.0 | 8.6 | 18.9 | top |  |
| 31 | Everstaring Abomination Eye (284097) | 7.7 |  |  |  | 7.7 | 18.3 | 7.7 | 8.2 | 5.9 | 4.5 | 6.1 | top |  |
| 32 | Shockseed Amulet (278546) | 14.7 |  |  |  | 14.7 | 17.7 | 14.7 | 17.2 | 14.6 | 12.7 | 14.3 | top |  |
| 33 | Beads of Ogre Might (22150) | 6.2 |  |  |  | 6.2 | 17.6 | 6.2 | 6.4 | 5.2 | 4.5 | 5.2 | top |  |
| 35 | Artifact Seeker's Pendant (277202) | 14.6 |  |  |  | 14.6 | 15.3 | 14.6 | 15.6 | 12.7 | 11.2 | 17.1 | top |  |
| 36 | Whisperchain Amulet (278453) | 15.5 |  |  |  | 15.5 | 14.7 | 15.5 | 16.9 | 13.8 | 11.4 | 12.6 | top |  |
| 38 | Woven Ivy Necklace (19159) | 12.3 |  |  |  | 12.3 | 13.4 | 12.3 | 13.2 | 11.0 | 9.8 | 15.9 | top |  |
| 39 | Mark of Captivity (287024) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | 14.9 | 9.7 | 9.5 | 15.3 | top |  |
| 41 | Eskhandar's Collar (18205) | 12.8 |  |  | 0.9 | 13.7 | 13.5 | 13.7 | 14.6 | 12.6 | 11.0 | 12.2 | top |  |
| 42 | Riptide Pendant (278933) | 12.8 |  |  |  | 12.8 | 13.1 | 12.8 | 13.7 | 12.1 | 10.8 | 11.8 | top |  |
| 44 | Lady Maye's Pendant (14558) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | 12.1 | 9.8 | 9.7 | 11.2 | top |  |
| 82 | Lei of Lilies (1315) | 6.0 |  |  |  | 6.0 | 5.2 | 6.0 | 6.4 | 4.6 | 3.5 | 5.0 | unvalued: unmodelled use |  |

## shoulder (46 of 1639 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 36.2 |  |  |  | 36.2 | 51.3 | 36.2 | 38.2 | 30.5 | 29.8 | 42.9 | top |  |
| 2 | Mantle of the Greatstag (278212) | 37.1 |  |  |  | 37.1 | 38.9 | 37.1 | 45.1 | 31.3 | 31.2 | 50.3 | top |  |
| 3 | Darkspear Epaulets (272106) | 38.8 |  |  |  | 38.8 | 43.6 | 38.8 | 42.0 | 35.1 | 33.3 | 50.3 | top, guide |  |
| 4 | Defiler's Chain Pauldrons (20158) | 38.1 |  |  | 1.4 | 39.5 | 41.7 | 39.5 | 41.6 | 33.5 | 32.5 | 46.6 | top, guide |  |
| 5 | Skullforged Pauldrons (278925) | 37.0 |  |  |  | 37.0 | 40.3 | 37.0 | 39.0 | 31.7 | 31.5 | 46.0 | top |  |
| 6 | Darkspear Pauldrons (272105) | 32.5 |  |  |  | 32.5 | 37.5 | 32.5 | 35.4 | 30.3 | 28.2 | 44.9 | top |  |
| 7 | Pauldrons of the Hollow God (278431) | 26.6 |  |  |  | 26.6 | 43.5 | 26.6 | 27.1 | 21.1 | 21.8 | 23.8 | top |  |
| 8 | Doomwarden Spaulders (278987) | 32.6 |  |  |  | 32.6 | 33.5 | 32.6 | 43.0 | 28.5 | 23.9 | 37.4 | top |  |
| 9 | Defiler's Leather Shoulders (20194) | 33.2 |  |  | 1.4 | 34.6 | 36.8 | 34.6 | 36.7 | 29.8 | 28.1 | 40.4 | top |  |
| 10 | Spiritcaller Spaulders (280956) | 33.4 |  |  | 1.8 | 35.2 | 35.6 | 35.2 | 40.1 | 30.7 | 26.2 | 31.0 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Spaulders of Lost Paths (278421) | 26.3 |  |  |  | 26.3 | 40.0 | 26.3 | 28.2 | 22.7 | 20.8 | 33.0 | top |  |
| 12 | Stratholme Militia Shoulderguard (18742) | 29.8 |  |  |  | 29.8 | 33.3 | 29.8 | 31.8 | 26.0 | 25.3 | 39.2 | top |  |
| 13 | Auroral Epaulets (278607) | 12.7 |  |  |  | 12.7 | 38.1 | 12.7 | 12.8 | 10.8 | 11.7 | 12.1 | top |  |
| 14 | Skyhowl Spaulder (278959) | 20.4 |  |  |  | 20.4 | 37.7 | 20.4 | 23.3 | 18.8 | 19.5 | 20.7 | top |  |
| 15 | Defiler's Mail Pauldrons (20203) | 34.3 |  |  | 1.4 | 35.7 | 36.3 | 35.7 | 37.2 | 29.7 | 28.9 | 37.6 | top |  |
| 16 | Bone Golem Shoulders (18686) | 29.6 |  |  |  | 29.6 | 32.5 | 29.6 | 31.4 | 25.5 | 25.1 | 37.5 | top, guide |  |
| 17 | Twin Fang Mantle (278660) | 29.5 |  |  |  | 29.5 | 37.2 | 29.5 | 31.0 | 25.5 | 24.4 | 34.5 | top |  |
| 18 | Pauldrons of The Five Thunders (227003) | 23.7 |  |  | 1.7 | 25.4 | 36.4 | 25.4 | 26.0 | 20.5 | 20.6 | 22.4 | top |  |
| 19 | Deepburn Mantle (278946) | 18.4 |  |  |  | 18.4 | 36.3 | 18.4 | 19.4 | 16.5 | 15.3 | 16.5 | top |  |
| 20 | Defiler's Lizardhide Shoulders (20175) | 32.2 |  |  | 1.2 | 33.4 | 34.4 | 33.4 | 34.9 | 28.2 | 27.1 | 36.3 | top |  |
| 21 | Spiritcaller Mantle (280962) | 33.8 |  |  | 0.7 | 34.4 | 33.6 | 34.4 | 35.8 | 28.7 | 28.0 | 30.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Spiritcaller Spaulders (273934) | 29.1 |  |  | 1.8 | 30.9 | 31.3 | 30.9 | 35.3 | 27.0 | 22.9 | 27.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 23 | Shadowcraft Spaulders (16708) | 23.1 |  |  | 2.0 | 25.1 | 31.1 | 25.1 | 27.0 | 22.8 | 21.6 | 35.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Wyrmtongue Shoulders (13358) | 24.5 |  |  |  | 24.5 | 28.2 | 24.5 | 26.5 | 22.1 | 20.7 | 34.9 | top |  |
| 25 | Dreamless Sky Epaulets (278441) | 17.7 |  |  |  | 17.7 | 33.8 | 17.7 | 17.9 | 14.5 | 14.5 | 16.2 | top |  |
| 26 | Spaulders of the Unseen (13116) | 22.9 |  |  |  | 22.9 | 26.7 | 22.9 | 24.7 | 20.8 | 19.9 | 33.3 | top |  |
| 27 | Savage Gladiator Shoulders (277117) | 21.4 |  |  | 1.7 | 23.1 | 33.2 | 23.1 | 23.9 | 18.3 | 17.3 | 19.2 | set partner |  |
| 28 | Beaststalker's Mantle (16679) | 28.4 |  |  | 2.0 | 30.3 | 30.8 | 30.3 | 31.9 | 25.2 | 24.0 | 32.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Demondash Spaulders (18320) | 28.2 |  |  |  | 28.2 | 29.7 | 28.2 | 29.9 | 23.8 | 22.6 | 32.3 | top |  |
| 30 | Masterwork Pauldrons of Agility (10274, suffix 363) | 22.1 |  |  |  | 22.1 | 26.2 | 22.1 | 23.9 | 19.9 | 19.9 | 32.1 | top |  |
| 32 | Golem Fitted Pauldrons (22212) | 28.7 |  |  |  | 28.7 | 29.5 | 28.7 | 30.3 | 23.7 | 22.4 | 32.0 | top |  |
| 35 | Spiritcaller Mantle (276540) | 29.4 |  |  | 0.7 | 30.1 | 29.3 | 30.1 | 31.3 | 25.2 | 24.4 | 26.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 36 | Gravesilk Mantle (278942) | 30.4 |  |  |  | 30.4 | 28.5 | 30.4 | 31.3 | 23.7 | 22.8 | 26.1 | top |  |
| 37 | Spaulders of The Five Thunders (227019) | 24.8 |  |  | 1.7 | 26.5 | 27.1 | 26.5 | 30.7 | 23.3 | 19.6 | 23.4 | top |  |
| 40 | Spiritcaller Epaulets (280944) | 28.9 |  |  | 0.5 | 29.4 | 27.8 | 29.4 | 30.3 | 23.1 | 22.6 | 25.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 46 | Darkspear Shoulderguards (272958) | 27.9 |  |  |  | 27.9 | 27.1 | 27.9 | 28.4 | 22.1 | 22.8 | 25.1 | top |  |
| 47 | Stormshroud Shoulders (15058) | 20.0 |  |  | 0.4 | 20.5 | 19.7 | 20.5 | 24.2 | 20.5 | 18.9 | 28.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 56 | Pauldrons of Elements (16669) | 23.0 |  |  | 2.2 | 25.3 | 25.9 | 25.3 | 27.0 | 21.0 | 20.5 | 23.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Spiritcaller Epaulets (273938) | 25.1 |  |  | 0.5 | 25.6 | 24.2 | 25.6 | 26.4 | 20.1 | 19.6 | 22.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 71 | Mantle of The Five Thunders (227011) | 22.3 |  |  | 1.7 | 24.0 | 22.9 | 24.0 | 24.7 | 19.1 | 18.9 | 21.3 | set partner |  |
| 97 | Wildheart Spaulders (16718) | 15.4 |  |  | 3.1 | 18.5 | 18.0 | 18.5 | 18.8 | 15.4 | 15.5 | 17.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Mantle (16701) | 16.0 |  |  | 2.2 | 18.3 | 17.3 | 18.3 | 18.6 | 15.0 | 14.5 | 16.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Defias Enforcer's Shoulderpads (276741) | 16.4 |  |  |  | 16.4 | 15.7 | 16.4 | 17.3 | 13.8 | 12.5 | 14.0 | unvalued: set not in the sim |  |
| 132 | Magister's Mantle (16689) | 12.2 |  |  | 2.2 | 14.4 | 14.3 | 14.4 | 14.4 | 12.2 | 12.7 | 13.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 144 | Devout Mantle (16695) | 10.0 |  |  | 2.2 | 12.3 | 12.3 | 12.3 | 12.4 | 10.5 | 11.0 | 12.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Twilight Cultist Mantle (20406) | 2.3 |  |  |  | 2.3 | 2.2 | 2.3 | 2.3 | 1.7 | 1.8 | 1.9 | unvalued: set not in the sim |  |

## back (38 of 1462 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Shifting Cloak (18511) | 20.8 |  |  |  | 20.8 | 23.5 | 20.8 | 24.8 | 21.7 | 20.3 | 38.8 | top, guide |  |
| 2 | Omenfur Pelt (278962) | 18.4 |  |  |  | 18.4 | 36.4 | 18.4 | 20.0 | 16.7 | 15.3 | 26.6 | top |  |
| 3 | Regent's Veil (278550) | 18.9 |  |  |  | 18.9 | 29.3 | 18.9 | 21.9 | 15.0 | 13.8 | 19.8 | top |  |
| 4 | Cloak of the Unerring (278412) | 16.3 |  |  |  | 16.3 | 28.7 | 16.3 | 17.2 | 14.1 | 12.9 | 18.2 | top |  |
| 5 | Phantom Commander Cloak (278259) | 16.3 |  |  |  | 16.3 | 21.3 | 16.3 | 17.9 | 16.1 | 15.6 | 28.7 | top |  |
| 6 | Cloak of the Verdant Conclave (278446) | 17.9 |  |  |  | 17.9 | 20.4 | 17.9 | 28.0 | 17.7 | 12.4 | 23.1 | top, current |  |
| 7 | Decayer's Drape (278270) | 10.4 |  |  |  | 10.4 | 26.8 | 10.4 | 13.3 | 10.6 | 9.5 | 10.9 | top |  |
| 8 | Astral Veil (278539) | 13.6 |  |  |  | 13.6 | 26.2 | 13.6 | 13.8 | 11.2 | 10.9 | 12.2 | top |  |
| 9 | Eskhandar's Pelt (18204) | 13.0 |  |  | 0.9 | 13.9 | 25.5 | 13.9 | 14.9 | 12.7 | 11.3 | 12.4 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 19.8 |  |  |  | 19.8 | 21.4 | 19.8 | 20.9 | 17.4 | 16.6 | 24.4 | top |  |
| 11 | Shadow Prowler's Cloak (22269) | 16.5 |  |  |  | 16.5 | 18.9 | 16.5 | 17.8 | 14.9 | 13.7 | 23.7 | top |  |
| 12 | Stalwart Cloak (272415) | 13.2 |  |  |  | 13.2 | 23.4 | 13.2 | 13.8 | 9.9 | 8.8 | 10.4 | top |  |
| 13 | Redoubt Cloak (18495) | 16.2 |  |  |  | 16.2 | 15.7 | 16.2 | 20.7 | 12.9 | 12.9 | 21.0 | top, guide |  |
| 14 | Blisterbane Wrap (12552) | 13.6 |  |  |  | 13.6 | 16.1 | 13.6 | 15.0 | 12.7 | 11.6 | 20.4 | top |  |
| 15 | Cape of the Black Baron (13340) | 12.2 |  |  |  | 12.2 | 15.6 | 12.2 | 13.3 | 12.0 | 11.6 | 20.2 | top |  |
| 16 | Howler's Furs (272414) | 8.9 |  |  |  | 8.9 | 20.2 | 8.9 | 9.2 | 7.3 | 6.6 | 7.4 | top |  |
| 17 | Stoneskin Gargoyle Cape (13397) | 17.9 |  |  |  | 17.9 | 18.3 | 17.9 | 19.0 | 15.1 | 13.7 | 19.8 | top, guide |  |
| 18 | Predator's Shroud (287044) | 16.2 |  |  |  | 16.2 | 16.8 | 16.2 | 17.2 | 13.8 | 12.3 | 18.9 | top |  |
| 19 | Arcanoweave Cloak (272411) | 6.5 |  |  |  | 6.5 | 18.7 | 6.5 | 6.4 | 5.6 | 6.2 | 6.4 | top |  |
| 20 | Dark Phantom Cape (13122) | 10.3 |  |  |  | 10.3 | 13.5 | 10.3 | 11.4 | 10.2 | 9.8 | 18.5 | top |  |
| 21 | Blackveil Cape (11626) | 10.8 |  |  |  | 10.8 | 13.9 | 10.8 | 11.8 | 10.6 | 10.3 | 18.5 | top |  |
| 22 | Master's Cloak of Agility (10249, suffix 267) | 10.3 |  |  |  | 10.3 | 13.4 | 10.3 | 11.3 | 10.1 | 9.8 | 18.3 | top |  |
| 23 | Adventurer's Cape of Agility (10258, suffix 267) | 10.3 |  |  |  | 10.3 | 13.4 | 10.3 | 11.3 | 10.1 | 9.8 | 18.3 | top |  |
| 24 | Masterwork Cape of Agility (10267, suffix 267) | 10.3 |  |  |  | 10.3 | 13.4 | 10.3 | 11.3 | 10.1 | 9.8 | 18.3 | top |  |
| 25 | Supreme Cape of Agility (15437, suffix 267) | 10.3 |  |  |  | 10.3 | 13.4 | 10.3 | 11.3 | 10.1 | 9.8 | 18.3 | top |  |
| 26 | Mighty Cloak of Agility (10148, suffix 267) | 10.2 |  |  |  | 10.2 | 13.4 | 10.2 | 11.3 | 10.1 | 9.7 | 18.3 | top |  |
| 27 | Mercurial Cloak of Agility (10159, suffix 267) | 10.2 |  |  |  | 10.2 | 13.4 | 10.2 | 11.3 | 10.1 | 9.7 | 18.3 | top |  |
| 29 | Cloak of Wild Majesty (280205) | 17.3 |  |  |  | 17.3 | 15.7 | 17.3 | 17.7 | 13.4 | 14.1 | 16.9 | top |  |
| 30 | The Emperor's New Cape (11930) | 15.9 |  |  |  | 15.9 | 15.9 | 15.9 | 16.9 | 13.2 | 11.5 | 17.7 | top, guide |  |
| 31 | Drape of the Black Thorn (278215) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | 17.5 | 14.6 | 12.8 | 14.3 | top |  |
| 40 | Bloodmoon Cloak (12967) | 14.2 |  |  |  | 14.2 | 13.0 | 14.2 | 16.6 | 11.3 | 10.0 | 14.6 | top |  |
| 41 | Drape of the Black March (278917) | 15.5 |  |  |  | 15.5 | 16.0 | 15.5 | 16.6 | 14.6 | 13.6 | 14.6 | top |  |
| 42 | Fel Cape (279269) | 15.2 |  |  |  | 15.2 | 14.3 | 15.2 | 16.3 | 13.1 | 11.2 | 12.9 | top |  |
| 43 | Cloak of Warding (18413) | 12.3 |  |  |  | 12.3 | 12.6 | 12.3 | 15.4 | 9.7 | 11.1 | 16.1 | top |  |
| 44 | Chromatic Cloak (18509) | 14.6 |  |  |  | 14.6 | 13.6 | 14.6 | 16.0 | 12.8 | 10.6 | 11.7 | top |  |
| 53 | Sapphiron Drape (17078) | 15.0 |  |  |  | 15.0 | 15.1 | 15.0 | 15.6 | 13.3 | 12.6 | 13.9 | top |  |
| 54 | Deathguard's Cloak (20068) | 14.3 |  |  |  | 14.3 | 14.7 | 14.3 | 15.0 | 12.3 | 11.1 | 15.1 | top |  |
| 57 | Cloak of Earth and Sky (279270) | 14.3 |  |  |  | 14.3 | 13.3 | 14.3 | 14.9 | 11.5 | 9.9 | 12.1 | top |  |

## chest (44 of 2525 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cuirass of the Broken Oath (278275) | 55.1 |  |  |  | 55.1 | 59.3 | 55.1 | 58.7 | 48.5 | 46.6 | 65.1 | top, current |  |
| 2 | Scarletfang Vest (278935) | 31.9 |  |  |  | 31.9 | 64.6 | 31.9 | 38.6 | 32.1 | 27.4 | 51.4 | top |  |
| 3 | Warhide Vest (278973) | 51.3 |  |  |  | 51.3 | 55.0 | 51.3 | 54.2 | 43.5 | 42.6 | 62.2 | top |  |
| 4 | Tunic of the Restless (278449) | 40.7 |  |  |  | 40.7 | 59.7 | 40.7 | 44.0 | 35.6 | 32.5 | 52.3 | top |  |
| 5 | Dreambound Husk (278429) | 44.0 |  |  |  | 44.0 | 47.1 | 44.0 | 52.7 | 37.9 | 38.5 | 59.5 | top |  |
| 6 | Wildfang Chainmail (278544) | 44.5 |  |  |  | 44.5 | 59.1 | 44.5 | 46.8 | 37.5 | 37.1 | 52.8 | top |  |
| 7 | Breastplate of Bloodthirst (12757) | 39.3 |  |  |  | 39.3 | 55.5 | 39.3 | 42.2 | 35.0 | 32.7 | 51.4 | top |  |
| 8 | Furbolg Rib Protector (280084) | 33.7 |  |  |  | 33.7 | 53.6 | 33.7 | 36.0 | 28.5 | 27.1 | 40.5 | top, guide |  |
| 9 | Dawn Armor (252483) | 32.7 |  |  |  | 32.7 | 52.6 | 32.7 | 36.0 | 32.0 | 31.0 | 52.2 | top |  |
| 10 | Onyxia Scale Breastplate (15141) | 48.5 |  |  |  | 48.5 | 50.9 | 48.5 | 51.3 | 41.6 | 40.9 | 52.6 | top |  |
| 11 | Vest of the Lightless Sky (278509) | 37.0 |  |  |  | 37.0 | 52.5 | 37.0 | 39.8 | 34.2 | 32.1 | 44.1 | top |  |
| 12 | Ritualforged Breastplate (280210) | 41.6 |  |  |  | 41.6 | 52.1 | 41.6 | 42.7 | 33.4 | 33.2 | 36.4 | top |  |
| 13 | Blightbark Hauberk (278251) | 33.7 |  |  |  | 33.7 | 51.5 | 33.7 | 34.7 | 26.8 | 26.7 | 29.7 | top |  |
| 14 | Beaststalker's Tunic (16674) | 40.4 |  |  | 2.0 | 42.3 | 45.2 | 42.3 | 44.7 | 36.3 | 35.4 | 50.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Spiritcaller Armor (280955) | 45.4 |  |  | 1.8 | 47.2 | 46.4 | 47.2 | 48.9 | 39.6 | 39.0 | 42.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Chain of the Dark Elder (278314) | 40.2 |  |  |  | 40.2 | 45.3 | 40.2 | 42.0 | 35.6 | 37.1 | 48.8 | top |  |
| 17 | Ogre Forged Hauberk (18530) | 40.5 |  |  |  | 40.5 | 44.0 | 40.5 | 43.3 | 35.8 | 34.6 | 48.0 | top, guide |  |
| 18 | Savage Gladiator Chain (11726) | 41.8 |  |  | 1.7 | 43.5 | 45.6 | 43.5 | 46.4 | 38.5 | 36.5 | 46.8 | top, guide |  |
| 19 | Spiritcaller Embrace (280961) | 43.6 |  |  | 0.7 | 44.3 | 43.2 | 44.3 | 46.0 | 36.6 | 35.6 | 39.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Shadowcraft Tunic (16721) | 29.8 |  |  | 2.0 | 31.8 | 45.3 | 31.8 | 34.2 | 28.6 | 26.8 | 43.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Masterwork Breastplate of Agility (10266, suffix 371) | 30.4 |  |  |  | 30.4 | 36.0 | 30.4 | 32.9 | 27.4 | 27.3 | 44.2 | top |  |
| 22 | Triumphant Chestpiece of Agility (15680, suffix 371) | 30.4 |  |  |  | 30.4 | 36.0 | 30.4 | 32.9 | 27.4 | 27.3 | 44.2 | top |  |
| 23 | Mercurial Breastplate of Agility (10157, suffix 371) | 30.2 |  |  |  | 30.2 | 35.9 | 30.2 | 32.7 | 27.3 | 27.2 | 44.1 | top |  |
| 24 | Magnificent Breastplate of Agility (15669, suffix 370) | 29.3 |  |  |  | 29.3 | 34.7 | 29.3 | 31.6 | 26.4 | 26.3 | 42.6 | top |  |
| 25 | Impenetrable Breastplate of Agility (15660, suffix 370) | 29.1 |  |  |  | 29.1 | 34.5 | 29.1 | 31.4 | 26.3 | 26.1 | 42.5 | top |  |
| 28 | Chain of The Five Thunders (227024) | 38.8 |  |  | 1.7 | 40.5 | 40.2 | 40.5 | 41.9 | 34.3 | 33.9 | 36.6 | top |  |
| 29 | Scales of the Devourer (282027) | 38.8 |  |  |  | 38.8 | 40.5 | 38.8 | 40.8 | 32.7 | 31.5 | 41.8 | top |  |
| 31 | Bloodmail Hauberk (14611) | 32.4 |  |  | 2.4 | 34.8 | 33.4 | 34.8 | 38.2 | 31.0 | 30.6 | 41.3 | top |  |
| 33 | Breastplate of the Drowned Moon (278931) | 39.6 |  |  |  | 39.6 | 39.9 | 39.6 | 41.1 | 33.7 | 33.9 | 36.2 | top |  |
| 35 | Spiritcaller Breastplate (280950) | 39.0 |  |  | 0.5 | 39.5 | 37.4 | 39.5 | 40.8 | 31.0 | 30.3 | 34.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 39 | Royal Decorated Armor (11820) | 37.5 |  |  |  | 37.5 | 37.2 | 37.5 | 39.5 | 30.5 | 28.3 | 38.3 | top |  |
| 48 | Vest of The Five Thunders (227004) | 32.4 |  |  | 1.7 | 34.0 | 38.1 | 34.0 | 37.4 | 29.3 | 29.3 | 32.7 | set partner |  |
| 49 | Defias Enforcer's Chest (287020) | 28.0 |  |  |  | 28.0 | 31.8 | 28.0 | 30.1 | 25.2 | 23.9 | 37.7 | unvalued: set not in the sim |  |
| 52 | Tunic of The Five Thunders (227016) | 34.0 |  |  | 1.7 | 35.6 | 34.9 | 35.6 | 37.2 | 29.8 | 29.1 | 32.2 | set partner |  |
| 62 | Vest of Elements (16666) | 30.9 |  |  | 2.2 | 33.2 | 34.3 | 33.2 | 34.8 | 27.6 | 27.9 | 30.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Stormshroud Armor (15056) | 18.1 |  |  | 0.4 | 18.6 | 19.6 | 18.6 | 22.5 | 20.7 | 19.9 | 28.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 107 | Dreadmist Robe (16700) | 20.2 |  |  | 2.2 | 22.5 | 23.8 | 22.5 | 24.6 | 19.2 | 17.9 | 21.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Dragonscale Breastplate (8367) | 22.0 |  |  |  | 22.0 | 19.8 | 22.0 | 23.7 | 17.5 | 15.4 | 17.2 | unvalued: unmodelled use |  |
| 115 | Wildheart Vest (16706) | 19.6 |  |  | 3.1 | 22.6 | 21.8 | 22.6 | 23.2 | 18.5 | 18.3 | 21.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Cadaverous Armor (14637) | 19.8 |  |  | 0.8 | 20.6 | 20.2 | 20.6 | 22.5 | 18.7 | 17.8 | 23.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 142 | The Postmaster's Tunic (13388) | 18.7 |  |  | 1.4 | 20.1 | 19.7 | 20.1 | 20.5 | 16.7 | 16.5 | 18.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 143 | Devout Robe (16690) | 17.6 |  |  | 2.2 | 19.8 | 19.2 | 19.8 | 20.2 | 16.4 | 16.2 | 18.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Magister's Robes (16688) | 17.0 |  |  | 2.2 | 19.2 | 19.0 | 19.2 | 19.3 | 16.1 | 16.6 | 18.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 238 | Twilight Cultist Robe (20407) | 3.0 |  |  |  | 3.0 | 2.9 | 3.0 | 3.1 | 2.2 | 2.4 | 2.5 | unvalued: set not in the sim |  |

## wrist (41 of 1496 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 28.6 |  |  |  | 28.6 | 43.0 | 28.6 | 30.4 | 24.7 | 23.9 | 36.5 | top, current |  |
| 2 | Nightwarden Bindings (278977) | 20.7 |  |  |  | 20.7 | 41.2 | 20.7 | 22.4 | 18.6 | 17.2 | 29.2 | top |  |
| 3 | Destructive Bindings (278948) | 23.5 |  |  |  | 23.5 | 36.7 | 23.5 | 24.8 | 19.7 | 19.8 | 28.5 | top |  |
| 4 | Stillwind's Bindings (278502) | 19.1 |  |  |  | 19.1 | 32.8 | 19.1 | 20.5 | 16.7 | 15.4 | 25.2 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 21.2 |  |  |  | 21.2 | 24.7 | 21.2 | 22.9 | 19.5 | 18.4 | 30.1 | top |  |
| 6 | Astral Bindings (278300) | 22.0 |  |  |  | 22.0 | 22.6 | 22.0 | 29.3 | 19.4 | 15.7 | 25.0 | top |  |
| 7 | Sky-Shorn Bracers (278473) | 22.3 |  |  |  | 22.3 | 24.8 | 22.3 | 23.6 | 19.4 | 19.4 | 29.0 | top |  |
| 8 | Beaststalker's Bindings (16681) | 19.3 |  |  | 2.0 | 21.2 | 23.4 | 21.2 | 22.7 | 18.8 | 17.9 | 27.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Bands of the Abyss (278435) | 19.5 |  |  |  | 19.5 | 22.5 | 19.5 | 21.0 | 17.7 | 16.6 | 27.2 | top |  |
| 10 | Slashclaw Bracers (13211) | 14.3 |  |  |  | 14.3 | 26.7 | 14.3 | 15.3 | 11.9 | 11.3 | 16.5 | top, guide |  |
| 11 | Forest Stalker's Bracers (19589) | 18.7 |  |  |  | 18.7 | 21.8 | 18.7 | 20.1 | 17.1 | 16.2 | 26.7 | top |  |
| 12 | Bracers of Unending Watch (278978) | 24.4 |  |  |  | 24.4 | 22.0 | 24.4 | 25.1 | 18.6 | 19.8 | 23.0 | top |  |
| 13 | Shadowcraft Bracers (16710) | 15.7 |  |  | 2.0 | 17.7 | 20.1 | 17.7 | 19.0 | 16.1 | 15.2 | 24.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Time-Forgotten Bindings (287041) | 13.8 |  |  |  | 13.8 | 24.0 | 13.8 | 14.4 | 10.4 | 9.3 | 11.1 | top |  |
| 15 | Dreamsap Wristguards (278542) | 12.0 |  |  |  | 12.0 | 23.6 | 12.0 | 12.3 | 9.8 | 9.7 | 11.2 | top |  |
| 16 | Bracers of Elsewhere (278943) | 19.3 |  |  |  | 19.3 | 23.6 | 19.3 | 22.4 | 17.4 | 16.6 | 18.7 | top |  |
| 17 | Blackmist Armguards (12966) | 13.4 |  |  |  | 13.4 | 23.5 | 13.4 | 14.2 | 10.4 | 8.8 | 10.2 | top |  |
| 18 | Vambraces of Echoing Stone (279494) | 22.4 |  |  |  | 22.4 | 22.8 | 22.4 | 23.4 | 19.5 | 19.1 | 20.4 | top |  |
| 19 | Blackmaw Bindings (287030) | 16.0 |  |  |  | 16.0 | 19.2 | 16.0 | 17.2 | 14.7 | 14.6 | 23.0 | top |  |
| 20 | Satyrhide Armbands (270125) | 15.8 |  |  |  | 15.8 | 18.7 | 15.8 | 16.9 | 14.3 | 14.6 | 22.9 | top |  |
| 21 | Snowdrift Bindings (278321) | 21.5 |  |  |  | 21.5 | 20.8 | 21.5 | 22.2 | 17.6 | 17.4 | 19.4 | top |  |
| 22 | Bracers of Natural Order (278458) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | 22.2 | 17.6 | 17.4 | 19.2 | top |  |
| 23 | Pyremail Wristguards of Agility (11765, suffix 267) | 14.5 |  |  |  | 14.5 | 17.5 | 14.5 | 15.7 | 13.3 | 13.2 | 22.0 | top |  |
| 24 | Marksman Bands (18296) | 17.4 |  |  |  | 17.4 | 19.0 | 17.4 | 18.7 | 15.0 | 14.2 | 22.0 | top |  |
| 25 | Magistrate's Cuffs (18726) | 17.3 |  |  |  | 17.3 | 16.7 | 17.3 | 21.8 | 13.7 | 13.7 | 21.9 | top |  |
| 26 | Deepfury Bracers (13120) | 14.6 |  |  |  | 14.6 | 17.4 | 14.6 | 15.8 | 13.5 | 12.9 | 21.9 | top |  |
| 27 | Moonwake Bands (278210) | 10.5 |  |  |  | 10.5 | 21.8 | 10.5 | 10.9 | 8.6 | 7.7 | 9.2 | top |  |
| 28 | Masterwork Bracers of Agility (10265, suffix 267) | 14.4 |  |  |  | 14.4 | 17.4 | 14.4 | 15.6 | 13.2 | 13.1 | 21.8 | top |  |
| 29 | Triumphant Bracers of Agility (15679, suffix 267) | 14.3 |  |  |  | 14.3 | 17.3 | 14.3 | 15.5 | 13.1 | 13.0 | 21.7 | top |  |
| 32 | Tranquil Wristguards (279256) | 20.4 |  |  |  | 20.4 | 19.4 | 20.4 | 21.0 | 16.3 | 15.8 | 17.8 | top, guide |  |
| 33 | Rubicund Armguards (11679) | 19.2 |  |  |  | 19.2 | 19.3 | 19.2 | 20.3 | 15.7 | 14.5 | 20.8 | top, guide |  |
| 38 | Malefic Bracers (18700) | 17.4 |  |  |  | 17.4 | 17.3 | 17.4 | 19.5 | 14.2 | 13.0 | 20.0 | top |  |
| 41 | Bands of The Five Thunders (227017) | 17.7 |  |  | 1.7 | 19.3 | 18.8 | 19.3 | 19.8 | 15.9 | 15.8 | 17.2 | top |  |
| 42 | Bindings of The Five Thunders (227001) | 15.5 |  |  | 1.7 | 17.2 | 19.5 | 17.2 | 19.1 | 15.1 | 14.9 | 16.5 | top |  |
| 45 | Stormroot Bindings (278213) | 18.9 |  |  |  | 18.9 | 18.4 | 18.9 | 19.4 | 15.3 | 15.0 | 16.8 | top |  |
| 59 | Bindings of Elements (16671) | 12.5 |  |  | 2.2 | 14.8 | 17.8 | 14.8 | 15.2 | 12.1 | 12.0 | 13.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Bracers of The Five Thunders (227009) | 14.3 |  |  | 1.7 | 16.0 | 15.4 | 16.0 | 16.4 | 12.9 | 12.8 | 14.4 | set partner |  |
| 96 | Dreadmist Bracers (16703) | 10.6 |  |  | 2.2 | 12.8 | 12.2 | 12.8 | 13.1 | 10.7 | 10.2 | 11.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Bindings (16683) | 8.0 |  |  | 2.2 | 10.2 | 11.8 | 10.2 | 11.4 | 9.4 | 9.2 | 10.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Wildheart Bracers (16714) | 7.4 |  |  | 3.1 | 10.5 | 10.8 | 10.5 | 10.4 | 9.3 | 10.1 | 10.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Devout Bracers (16697) | 8.0 |  |  | 2.2 | 10.2 | 9.9 | 10.2 | 10.5 | 8.7 | 8.3 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (47 of 1768 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Longwatch Handguards (278205) | 32.4 |  |  |  | 32.4 | 38.6 | 32.4 | 35.0 | 30.5 | 30.4 | 46.4 | top |  |
| 2 | Legionmaster's Handgrips (278988) | 26.9 |  |  |  | 26.9 | 44.8 | 26.9 | 30.3 | 24.5 | 23.1 | 25.1 | top |  |
| 3 | Felclaw Gauntlets (278655) | 35.8 |  |  |  | 35.8 | 38.8 | 35.8 | 38.0 | 30.7 | 29.8 | 44.5 | top |  |
| 4 | Mourning Handguards (279257) | 36.0 |  |  |  | 36.0 | 38.5 | 36.0 | 38.2 | 30.7 | 29.4 | 43.9 | top, guide |  |
| 5 | Raider Gloves (272099) | 31.5 |  |  |  | 31.5 | 35.9 | 31.5 | 33.9 | 28.5 | 26.6 | 43.6 | top |  |
| 6 | Songwood Grasps (278941) | 22.6 |  |  |  | 22.6 | 43.2 | 22.6 | 23.0 | 17.6 | 18.5 | 21.3 | top |  |
| 7 | Talons of the Iron Raven (279503) | 30.7 |  |  |  | 30.7 | 35.9 | 30.7 | 43.1 | 30.1 | 23.1 | 40.6 | top, current |  |
| 8 | Thunderwake Handguards (278510) | 26.6 |  |  |  | 26.6 | 41.7 | 26.6 | 27.4 | 21.0 | 20.3 | 22.7 | top |  |
| 9 | Gloves of Stolen Divinity (280209) | 31.4 |  |  |  | 31.4 | 35.8 | 31.4 | 34.0 | 29.3 | 27.5 | 41.3 | top |  |
| 10 | Mooncrusher Handguards (278924) | 31.7 |  |  |  | 31.7 | 32.5 | 31.7 | 41.2 | 27.6 | 23.4 | 35.6 | top |  |
| 11 | Gloves of Bitter Service (278464) | 26.7 |  |  |  | 26.7 | 41.1 | 26.7 | 36.0 | 23.5 | 21.5 | 34.1 | top |  |
| 12 | Spiritcaller Grips (280952) | 28.4 |  |  | 1.8 | 30.2 | 41.0 | 30.2 | 30.9 | 24.7 | 24.5 | 26.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Quickdraw Gloves (18377) | 25.7 |  |  |  | 25.7 | 27.6 | 25.7 | 31.9 | 23.5 | 24.2 | 40.6 | top |  |
| 14 | Voone's Vice Grips (13963) | 22.8 |  |  |  | 22.8 | 40.4 | 22.8 | 24.1 | 18.5 | 17.2 | 24.2 | top, guide |  |
| 15 | Gauntlets of Deftness (22410) | 30.2 |  |  |  | 30.2 | 33.1 | 30.2 | 32.2 | 26.0 | 25.3 | 38.2 | top, guide |  |
| 16 | Spiritcaller Gloves (280958) | 26.6 |  |  | 0.7 | 27.3 | 37.8 | 27.3 | 28.2 | 21.8 | 21.2 | 24.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Godhunter Grips (278390) | 28.4 |  |  |  | 28.4 | 37.2 | 28.4 | 30.3 | 25.2 | 23.6 | 36.1 | top |  |
| 18 | Raider Gloves (272100) | 26.6 |  |  |  | 26.6 | 30.5 | 26.6 | 28.7 | 24.1 | 22.6 | 37.0 | top |  |
| 19 | Spiritcaller Grips (273933) | 24.5 |  |  | 1.8 | 26.3 | 36.1 | 26.3 | 27.0 | 21.6 | 21.4 | 23.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 20 | Desertstalkers's Gauntlets (20713) | 29.3 |  |  |  | 29.3 | 31.0 | 29.3 | 31.1 | 24.8 | 23.7 | 34.9 | top |  |
| 21 | Skyfury Gauntlets (20133) | 23.2 |  |  |  | 23.2 | 34.5 | 23.2 | 24.4 | 19.6 | 18.6 | 20.1 | top |  |
| 22 | Gauntlets of The Five Thunders (227006) | 21.0 |  |  | 1.7 | 22.7 | 33.6 | 22.7 | 23.3 | 18.3 | 18.1 | 20.3 | top |  |
| 23 | Starbreaker Gauntlets (278496) | 32.2 |  |  |  | 32.2 | 32.9 | 32.2 | 33.3 | 28.0 | 28.1 | 29.8 | top |  |
| 24 | Spiritcaller Gloves (276539) | 23.2 |  |  | 0.7 | 23.8 | 33.3 | 23.8 | 24.6 | 19.0 | 18.5 | 21.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Plaguebat Fur Gloves (18744) | 25.6 |  |  |  | 25.6 | 26.9 | 25.6 | 29.7 | 21.8 | 20.4 | 32.9 | top |  |
| 27 | Beaststalker's Gloves (16676) | 24.7 |  |  | 2.0 | 26.7 | 28.6 | 26.7 | 28.2 | 23.1 | 22.4 | 32.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Raider Handguards (272101) | 30.3 |  |  |  | 30.3 | 29.1 | 30.3 | 31.0 | 23.8 | 24.0 | 26.6 | top |  |
| 29 | Masterwork Gauntlets of Agility (10268, suffix 363) | 20.4 |  |  |  | 20.4 | 24.6 | 20.4 | 22.1 | 18.7 | 18.5 | 30.7 | top |  |
| 30 | Triumphant Gauntlets of Agility (15682, suffix 363) | 20.4 |  |  |  | 20.4 | 24.6 | 20.4 | 22.1 | 18.7 | 18.5 | 30.7 | top |  |
| 31 | Vaelorian's Clutches (278264) | 23.3 |  |  |  | 23.3 | 25.9 | 23.3 | 24.9 | 20.7 | 19.4 | 30.5 | top |  |
| 32 | Soulwake Gauntlets (278438) | 29.0 |  |  |  | 29.0 | 28.0 | 29.0 | 30.5 | 24.1 | 22.6 | 25.6 | top |  |
| 33 | Slaghide Gauntlets of the Monkey (13258, suffix 624) | 25.1 |  |  |  | 25.1 | 26.6 | 25.1 | 26.8 | 21.3 | 19.9 | 30.1 | top |  |
| 37 | Savage Gladiator Grips (11730) | 25.2 |  |  | 1.7 | 26.9 | 27.4 | 26.9 | 28.1 | 22.5 | 21.9 | 29.0 | top |  |
| 38 | Spiritcaller Gauntlets (280949) | 27.8 |  |  | 0.5 | 28.2 | 26.8 | 28.2 | 28.9 | 22.3 | 22.3 | 25.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 39 | Scalegut Clenchers (275616) | 26.4 |  |  |  | 26.4 | 26.5 | 26.4 | 28.0 | 21.6 | 19.8 | 28.4 | guide |  |
| 42 | Shadowcraft Gloves (16712) | 19.9 |  |  | 2.0 | 21.8 | 24.1 | 21.8 | 23.3 | 19.7 | 18.4 | 27.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Gauntlets of Elements (16672) | 14.1 |  |  | 2.2 | 16.4 | 26.7 | 16.4 | 16.8 | 13.4 | 13.8 | 15.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Fists of The Five Thunders (227022) | 23.8 |  |  | 1.7 | 25.5 | 25.6 | 25.5 | 26.6 | 22.2 | 21.8 | 23.3 | set partner |  |
| 56 | Bloodmail Gauntlets (14615) | 22.6 |  |  | 2.4 | 25.0 | 24.8 | 25.0 | 26.1 | 21.7 | 21.3 | 22.8 | set partner |  |
| 63 | Spiritcaller Gauntlets (273937) | 24.1 |  |  | 0.5 | 24.5 | 23.3 | 24.5 | 25.1 | 19.4 | 19.3 | 21.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 74 | Dreadmist Wraps (16705) | 11.7 |  |  | 2.2 | 13.9 | 24.6 | 13.9 | 14.4 | 11.3 | 10.4 | 12.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Grasp of The Five Thunders (227014) | 18.5 |  |  | 1.7 | 20.1 | 19.5 | 20.1 | 20.8 | 16.2 | 16.0 | 18.3 | set partner |  |
| 104 | Stormshroud Gloves (21278) | 8.0 |  |  | 0.4 | 8.5 | 20.7 | 8.5 | 9.2 | 8.1 | 7.9 | 8.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 130 | Cadaverous Gloves (14640) | 14.4 |  |  | 0.8 | 15.2 | 14.7 | 15.2 | 15.7 | 12.6 | 11.9 | 13.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 142 | Magister's Gloves (16684) | 11.1 |  |  | 2.2 | 13.3 | 13.0 | 13.3 | 13.6 | 11.3 | 11.1 | 12.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Devout Gloves (16692) | 9.8 |  |  | 2.2 | 12.1 | 11.8 | 12.1 | 12.4 | 10.2 | 9.8 | 11.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Wildheart Gloves (16717) | 6.8 |  |  | 3.1 | 9.8 | 10.2 | 9.8 | 10.1 | 8.7 | 9.1 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (45 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 39.7 |  |  |  | 39.7 | 45.6 | 39.7 | 49.0 | 35.5 | 36.0 | 63.6 | top, current |  |
| 2 | Darklash Girdle (278951) | 38.7 |  |  |  | 38.7 | 42.4 | 38.7 | 41.4 | 34.5 | 33.2 | 47.9 | top |  |
| 3 | Belt of Endless Marches (278256) | 33.2 |  |  |  | 33.2 | 38.1 | 33.2 | 35.5 | 29.6 | 29.1 | 46.2 | top |  |
| 4 | Lover's Guile (278965) | 28.6 |  |  |  | 28.6 | 45.7 | 28.6 | 30.6 | 25.4 | 23.5 | 37.2 | top |  |
| 5 | Blackmaw Chain Belt (280067) | 29.1 |  |  |  | 29.1 | 31.2 | 29.1 | 33.5 | 28.0 | 26.5 | 45.6 | top, guide |  |
| 6 | Moonsplitter Cord (278308) | 24.9 |  |  |  | 24.9 | 42.3 | 24.9 | 27.0 | 24.4 | 24.1 | 38.1 | top |  |
| 7 | Warbelt of the Wildlord (279497) | 30.1 |  |  |  | 30.1 | 38.5 | 30.1 | 30.9 | 24.4 | 24.0 | 26.5 | top |  |
| 8 | Waistband of Ala'ro (278320) | 27.5 |  |  |  | 27.5 | 37.8 | 27.5 | 28.2 | 21.7 | 21.0 | 23.6 | top |  |
| 9 | Marksman's Girdle (22232) | 20.2 |  |  |  | 20.2 | 36.1 | 20.2 | 21.8 | 18.5 | 18.2 | 30.6 | top |  |
| 10 | Vosh'gajin's Strand (13962) | 20.0 |  |  |  | 20.0 | 20.8 | 20.0 | 26.9 | 20.7 | 20.8 | 35.1 | top |  |
| 11 | Veilpiercer Girdle (280070) | 23.3 |  |  |  | 23.3 | 25.0 | 23.3 | 29.6 | 19.8 | 20.1 | 34.8 | top |  |
| 12 | Wildkeeper's Cord (278204) | 17.4 |  |  |  | 17.4 | 34.4 | 17.4 | 17.8 | 14.0 | 13.3 | 15.5 | top |  |
| 13 | Girdle of The Five Thunders (227018) | 20.5 |  |  | 1.7 | 22.2 | 33.2 | 22.2 | 22.7 | 18.1 | 18.0 | 19.7 | top |  |
| 14 | Belt of the Trickster (22325) | 22.0 |  |  |  | 22.0 | 25.6 | 22.0 | 23.8 | 20.0 | 18.7 | 32.2 | top |  |
| 15 | Bloodmail Belt (14614) | 25.5 |  |  | 2.4 | 27.9 | 29.6 | 27.9 | 29.2 | 24.2 | 23.7 | 32.1 | top |  |
| 16 | Sash of the Grand Hunt (22207) | 26.1 |  |  |  | 26.1 | 27.7 | 26.1 | 27.7 | 22.1 | 20.9 | 31.3 | top |  |
| 17 | Warpwood Binding (18393) | 25.8 |  |  |  | 25.8 | 28.2 | 25.8 | 27.7 | 23.2 | 22.2 | 30.9 | top, guide |  |
| 18 | Girdle of Soothing Winds (278295) | 29.7 |  |  |  | 29.7 | 29.1 | 29.7 | 30.8 | 24.8 | 24.3 | 26.8 | top |  |
| 19 | Scalegut Belt (275617) | 26.2 |  |  |  | 26.2 | 27.2 | 26.2 | 27.9 | 22.0 | 20.2 | 30.3 | top, guide |  |
| 20 | Starcaller Cord (279489) | 27.8 |  |  |  | 27.8 | 29.8 | 27.8 | 30.1 | 23.5 | 22.8 | 25.5 | top |  |
| 21 | Foresight Girdle of Agility (13387, suffix 362) | 19.5 |  |  |  | 19.5 | 23.5 | 19.5 | 21.2 | 17.8 | 17.7 | 29.3 | top |  |
| 21 | Foresight Girdle of the Monkey (13387, suffix 622) | 23.8 |  |  |  | 23.8 | 24.8 | 23.8 | 25.3 | 19.9 | 18.6 | 27.6 | top |  |
| 22 | Masterwork Girdle of Agility (10269, suffix 362) | 19.0 |  |  |  | 19.0 | 22.9 | 19.0 | 20.6 | 17.4 | 17.2 | 28.8 | top |  |
| 23 | Mercurial Girdle of Agility (10154, suffix 362) | 18.8 |  |  |  | 18.8 | 22.8 | 18.8 | 20.4 | 17.3 | 17.1 | 28.7 | top |  |
| 24 | Belt of Faded Steps (278416) | 27.4 |  |  |  | 27.4 | 27.1 | 27.4 | 28.6 | 23.4 | 22.8 | 24.8 | top |  |
| 25 | Triumphant Girdle of Agility (15683, suffix 362) | 18.7 |  |  |  | 18.7 | 22.7 | 18.7 | 20.3 | 17.2 | 17.0 | 28.6 | top |  |
| 26 | Frostwolf Mail Belt (19088) | 24.4 |  |  |  | 24.4 | 25.6 | 24.4 | 25.7 | 20.5 | 19.9 | 28.4 | top, guide |  |
| 27 | Webwoven Sash (278659) | 17.6 |  |  |  | 17.6 | 28.3 | 17.6 | 17.9 | 14.1 | 13.4 | 15.5 | top |  |
| 28 | Dinosaur Hide Belt (287040) | 25.4 |  |  |  | 25.4 | 25.9 | 25.4 | 27.0 | 21.0 | 19.2 | 28.1 | top |  |
| 29 | Grovemender's Cinch (278392) | 26.9 |  |  |  | 26.9 | 26.8 | 26.9 | 27.9 | 22.8 | 22.7 | 24.6 | top |  |
| 31 | Shadowcraft Belt (16713) | 19.4 |  |  | 2.0 | 21.4 | 23.7 | 21.4 | 22.9 | 19.3 | 18.1 | 27.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Winterhide Cinch (278616) | 22.9 |  |  |  | 22.9 | 23.9 | 22.9 | 27.2 | 21.5 | 17.2 | 20.9 | top |  |
| 37 | Beaststalker's Belt (16680) | 20.3 |  |  | 2.0 | 22.3 | 24.0 | 22.3 | 23.4 | 19.5 | 19.3 | 26.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Cord of The Five Thunders (227008) | 23.0 |  |  | 1.7 | 24.7 | 24.6 | 24.7 | 25.7 | 21.3 | 21.0 | 22.6 | top |  |
| 51 | Sash of The Five Thunders (227010) | 21.2 |  |  | 1.7 | 22.9 | 22.2 | 22.9 | 23.8 | 19.0 | 18.5 | 20.8 | set partner |  |
| 52 | Defiler's Mail Girdle (20195) | 21.4 |  |  | 1.4 | 22.8 | 22.4 | 22.8 | 23.8 | 19.5 | 19.2 | 20.9 | set partner |  |
| 57 | Defiler's Chain Girdle (20150) | 20.7 |  |  | 1.4 | 22.1 | 21.9 | 22.1 | 23.2 | 19.3 | 18.3 | 19.6 | set partner |  |
| 82 | Cord of Elements (16673) | 16.6 |  |  | 2.2 | 18.8 | 20.6 | 18.8 | 20.3 | 16.4 | 16.7 | 18.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Cadaverous Belt (14636) | 16.4 |  |  | 0.8 | 17.2 | 16.4 | 17.2 | 19.0 | 15.7 | 14.5 | 19.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 90 | Defiler's Lizardhide Girdle (20171) | 17.7 |  |  | 1.2 | 18.9 | 18.8 | 18.9 | 19.7 | 16.4 | 16.3 | 17.7 | set partner |  |
| 93 | Defiler's Leather Girdle (20190) | 17.0 |  |  | 1.4 | 18.4 | 18.6 | 18.4 | 19.4 | 16.5 | 15.7 | 16.6 | set partner |  |
| 111 | Wildheart Belt (16716) | 13.3 |  |  | 3.1 | 16.4 | 15.9 | 16.4 | 16.7 | 13.7 | 13.6 | 15.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Dreadmist Belt (16702) | 12.5 |  |  | 2.2 | 14.8 | 15.3 | 14.8 | 15.6 | 12.8 | 12.4 | 14.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Magister's Belt (16685) | 11.2 |  |  | 2.2 | 13.5 | 14.3 | 13.5 | 14.0 | 11.8 | 12.2 | 13.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Devout Belt (16696) | 9.1 |  |  | 2.2 | 11.4 | 11.4 | 11.4 | 11.4 | 9.8 | 10.2 | 11.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (48 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 47.3 |  |  |  | 47.3 | 65.1 | 47.3 | 51.1 | 42.7 | 40.6 | 62.4 | top, current | yes |
| 2 | Prestor's Stride (278553) | 45.0 |  |  |  | 45.0 | 59.9 | 45.0 | 47.7 | 38.2 | 36.9 | 54.7 | top |  |
| 3 | Leggings of Borrowed Flesh (278436) | 41.7 |  |  |  | 41.7 | 48.8 | 41.7 | 44.7 | 38.4 | 38.8 | 57.9 | top |  |
| 4 | Legguards of the Chromatic Defier (12903) | 45.3 |  |  |  | 45.3 | 50.0 | 45.3 | 48.6 | 39.9 | 38.0 | 57.9 | top, guide |  |
| 5 | Greatbear Legguards (278958) | 43.9 |  |  |  | 43.9 | 47.4 | 43.9 | 55.2 | 39.0 | 34.7 | 57.0 | top |  |
| 6 | Outrider's Leather Pants (22740) | 45.2 |  |  |  | 45.2 | 48.9 | 45.2 | 48.8 | 40.1 | 36.7 | 55.6 | top |  |
| 7 | Nightsaber Leggings (279488) | 40.7 |  |  |  | 40.7 | 55.3 | 40.7 | 43.7 | 35.1 | 31.8 | 50.9 | top |  |
| 8 | Dusksong Dungarees (278294) | 44.7 |  |  |  | 44.7 | 49.5 | 44.7 | 52.5 | 41.8 | 33.8 | 53.5 | top |  |
| 9 | Warstrife Leggings (11821) | 34.0 |  |  |  | 34.0 | 34.3 | 34.0 | 41.9 | 31.1 | 30.3 | 51.2 | top |  |
| 10 | Beaststalker's Pants (16678) | 34.2 |  |  | 2.0 | 36.2 | 41.1 | 36.2 | 38.6 | 32.4 | 32.1 | 48.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Leggings of Forgotten Duty (278248) | 37.2 |  |  |  | 37.2 | 38.1 | 37.2 | 48.0 | 31.5 | 30.6 | 47.3 | top |  |
| 12 | Overgrowth Leggings (279516) | 37.9 |  |  |  | 37.9 | 47.8 | 37.9 | 38.8 | 29.9 | 29.4 | 32.8 | top |  |
| 13 | Plaguehound Leggings (18736) | 28.8 |  |  |  | 28.8 | 45.8 | 28.8 | 31.3 | 26.4 | 25.0 | 43.1 | top |  |
| 14 | Spearfisher's Waders (287031) | 29.2 |  |  |  | 29.2 | 32.5 | 29.2 | 32.7 | 27.8 | 28.6 | 45.7 | top |  |
| 15 | Spiritcaller Leggings (280954) | 42.2 |  |  | 1.8 | 44.0 | 43.2 | 44.0 | 45.6 | 37.0 | 36.2 | 39.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Leggings of Freedom and Sorrow (270115) | 31.7 |  |  |  | 31.7 | 34.3 | 31.7 | 38.1 | 27.2 | 26.8 | 45.4 | top |  |
| 17 | Leggings of the White Summit (278319) | 31.4 |  |  |  | 31.4 | 45.0 | 31.4 | 33.1 | 26.3 | 23.6 | 26.7 | top |  |
| 18 | Dreadspun Legwraps (278934) | 28.3 |  |  |  | 28.3 | 44.6 | 28.3 | 29.9 | 24.1 | 21.6 | 23.9 | top |  |
| 19 | Tristam Legguards (12964) | 32.8 |  |  |  | 32.8 | 31.0 | 32.8 | 37.8 | 30.6 | 29.0 | 43.3 | top, guide |  |
| 20 | Leggings of Destruction (18524) | 39.8 |  |  |  | 39.8 | 41.0 | 39.8 | 42.2 | 34.0 | 32.3 | 43.1 | top, guide |  |
| 21 | Masterwork Legplates of Agility (10273, suffix 371) | 28.6 |  |  |  | 28.6 | 34.3 | 28.6 | 30.9 | 26.0 | 25.8 | 42.7 | top |  |
| 22 | Savage Gladiator Leggings (11728) | 35.5 |  |  | 1.7 | 37.2 | 39.1 | 37.2 | 39.4 | 31.8 | 30.1 | 42.6 | top |  |
| 23 | Leggings of Ancient Council (278443) | 40.9 |  |  |  | 40.9 | 40.6 | 40.9 | 42.6 | 34.6 | 33.7 | 36.6 | top |  |
| 24 | Spiritcaller Pants (280947) | 40.2 |  |  | 0.5 | 40.7 | 39.2 | 40.7 | 42.4 | 33.4 | 32.2 | 36.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 25 | Cured Staghide Leggings (276339) | 28.0 |  |  |  | 28.0 | 30.8 | 28.0 | 34.7 | 24.2 | 24.6 | 42.4 | top |  |
| 26 | Kaldorei Resistance Leggings (278511) | 40.6 |  |  |  | 40.6 | 41.0 | 40.6 | 42.4 | 33.5 | 32.7 | 41.5 | top |  |
| 27 | Wildweave Pants (278389) | 24.4 |  |  |  | 24.4 | 42.3 | 24.4 | 24.8 | 19.8 | 19.2 | 22.0 | top |  |
| 28 | Spiritcaller Kilt (280960) | 40.5 |  |  | 0.7 | 41.2 | 39.6 | 41.2 | 42.2 | 32.9 | 32.5 | 36.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 29 | Shadowcraft Pants (16709) | 28.8 |  |  | 2.0 | 30.8 | 34.7 | 30.8 | 33.2 | 27.7 | 25.8 | 42.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Outrider's Lizardhide Pants (22741) | 39.9 |  |  |  | 39.9 | 40.9 | 39.9 | 41.4 | 33.6 | 32.7 | 41.8 | top |  |
| 35 | Kilt of The Five Thunders (227005) | 27.8 |  |  | 1.7 | 29.5 | 40.4 | 29.5 | 30.3 | 23.8 | 23.8 | 26.4 | top |  |
| 36 | Spiritcaller Leggings (273932) | 36.7 |  |  | 1.8 | 38.6 | 37.9 | 38.6 | 40.1 | 32.7 | 31.7 | 34.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 37 | Bloodmail Legguards (14612) | 34.7 |  |  | 2.4 | 37.1 | 38.2 | 37.1 | 38.7 | 31.4 | 30.8 | 40.1 | top |  |
| 38 | Outrider's Mail Leggings (22676) | 38.3 |  |  |  | 38.3 | 37.2 | 38.3 | 39.8 | 31.6 | 30.5 | 34.3 | top |  |
| 43 | Kilt of Eternal Devotion (278967) | 37.0 |  |  |  | 37.0 | 36.4 | 37.0 | 38.3 | 30.6 | 30.5 | 33.7 | top |  |
| 49 | Spiritcaller Pants (273936) | 34.7 |  |  | 0.5 | 35.2 | 33.9 | 35.2 | 36.7 | 29.0 | 27.9 | 31.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 55 | Spiritcaller Kilt (276538) | 34.6 |  |  | 0.7 | 35.3 | 33.9 | 35.3 | 36.2 | 28.2 | 27.8 | 31.0 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 57 | Legplates of The Five Thunders (227020) | 32.4 |  |  | 1.7 | 34.1 | 33.1 | 34.1 | 34.9 | 27.7 | 27.7 | 30.3 | set partner |  |
| 68 | Defias Enforcer's Legguards (276746) | 17.1 |  |  |  | 17.1 | 32.8 | 17.1 | 18.6 | 16.0 | 15.7 | 27.5 | unvalued: set not in the sim |  |
| 88 | Leggings of The Five Thunders (227012) | 27.4 |  |  | 1.7 | 29.0 | 27.8 | 29.0 | 29.9 | 23.1 | 22.8 | 25.9 | set partner |  |
| 103 | Stormshroud Pants (15057) | 17.2 |  |  | 0.4 | 17.6 | 18.7 | 17.6 | 21.5 | 20.0 | 19.2 | 27.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 106 | Magister's Leggings (16687) | 14.6 |  |  | 2.2 | 16.8 | 26.8 | 16.8 | 17.3 | 14.0 | 13.4 | 15.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Kilt of Elements (16668) | 22.5 |  |  | 2.2 | 24.7 | 26.5 | 24.7 | 26.5 | 21.0 | 21.3 | 23.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Cadaverous Leggings (14638) | 23.0 |  |  | 0.8 | 23.8 | 22.5 | 23.8 | 25.9 | 20.9 | 19.3 | 25.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 114 | Wildheart Kilt (16719) | 20.8 |  |  | 3.1 | 23.9 | 23.3 | 23.9 | 24.5 | 20.0 | 19.5 | 22.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Dreadmist Leggings (16699) | 17.1 |  |  | 2.2 | 19.3 | 18.6 | 19.3 | 19.9 | 16.1 | 15.2 | 17.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 154 | The Postmaster's Trousers (13389) | 16.8 |  |  | 1.4 | 18.2 | 17.8 | 18.2 | 18.5 | 15.1 | 14.8 | 17.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 162 | Devout Skirt (16694) | 14.8 |  |  | 2.2 | 17.0 | 16.5 | 17.0 | 17.5 | 14.2 | 13.6 | 16.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 35.6 |  |  |  | 35.6 | 53.0 | 35.6 | 37.7 | 30.6 | 30.4 | 44.8 | top |  |
| 2 | Pulsewalker Boots (278919) | 36.1 |  |  |  | 36.1 | 40.2 | 36.1 | 39.0 | 32.5 | 30.8 | 46.0 | top, current | yes |
| 3 | Stillwater Striders (278930) | 34.0 |  |  |  | 34.0 | 38.4 | 34.0 | 36.9 | 31.3 | 28.8 | 45.4 | top |  |
| 4 | Boots of Hidden Tracks (278503) | 30.6 |  |  |  | 30.6 | 35.6 | 30.6 | 33.2 | 27.8 | 26.1 | 44.5 | top |  |
| 5 | Ash Covered Boots (18716) | 26.5 |  |  |  | 26.5 | 28.2 | 26.5 | 32.3 | 25.7 | 24.6 | 44.3 | top |  |
| 6 | Ashleaf Treads (278409) | 30.3 |  |  |  | 30.3 | 43.3 | 30.3 | 35.9 | 24.4 | 23.8 | 34.1 | top |  |
| 7 | Summitrider Footpads (278274) | 22.1 |  |  |  | 22.1 | 43.2 | 22.1 | 22.7 | 17.6 | 16.7 | 19.5 | top |  |
| 8 | Foreststalker Treads (278480) | 32.8 |  |  |  | 32.8 | 35.9 | 32.8 | 35.5 | 29.6 | 27.0 | 41.0 | top |  |
| 9 | Bloodmail Boots (14616) | 24.0 |  |  | 2.4 | 26.4 | 38.8 | 26.4 | 27.5 | 22.3 | 22.1 | 28.2 | top |  |
| 10 | Beaststalker's Boots (16675) | 27.6 |  |  | 2.0 | 29.5 | 32.8 | 29.5 | 31.5 | 26.1 | 25.2 | 38.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Windreaver Greaves (13967) | 22.1 |  |  |  | 22.1 | 37.8 | 22.1 | 23.8 | 19.9 | 20.0 | 31.7 | top |  |
| 12 | Drudge Boots (21532) | 31.6 |  |  |  | 31.6 | 33.3 | 31.6 | 33.7 | 27.3 | 25.0 | 37.3 | top |  |
| 13 | Wind Dancer Boots (13260) | 20.9 |  |  |  | 20.9 | 23.2 | 20.9 | 24.8 | 21.1 | 20.9 | 36.6 | top |  |
| 14 | Defiler's Chain Greaves (20154) | 29.9 |  |  | 1.4 | 31.3 | 32.6 | 31.3 | 33.0 | 26.4 | 25.2 | 35.9 | top, guide |  |
| 15 | Defiler's Mail Greaves (20199) | 29.9 |  |  | 1.4 | 31.3 | 32.6 | 31.3 | 33.0 | 26.4 | 25.2 | 35.9 | top |  |
| 16 | Timmy's Galoshes (13402) | 28.6 |  |  |  | 28.6 | 31.1 | 28.6 | 30.4 | 24.6 | 23.9 | 35.8 | top, guide |  |
| 17 | Grovewalker Treads (278211) | 18.8 |  |  |  | 18.8 | 34.9 | 18.8 | 20.4 | 17.8 | 17.6 | 29.1 | top |  |
| 18 | Swiftdart Battleboots (13284) | 27.8 |  |  |  | 27.8 | 30.0 | 27.8 | 29.4 | 23.7 | 23.1 | 34.4 | top, guide |  |
| 19 | Mongoose Boots (18506) | 23.5 |  |  |  | 23.5 | 27.3 | 23.5 | 25.4 | 21.3 | 20.0 | 34.1 | top |  |
| 20 | Spiritcaller Treads (280953) | 30.8 |  |  | 1.8 | 32.6 | 32.8 | 32.6 | 33.9 | 28.3 | 27.9 | 29.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 21 | Savage Gladiator Greaves (11731) | 27.2 |  |  | 1.7 | 28.9 | 30.7 | 28.9 | 30.6 | 24.9 | 23.7 | 33.9 | top, guide |  |
| 22 | Shadowcraft Boots (16711) | 22.1 |  |  | 2.0 | 24.1 | 31.0 | 24.1 | 25.9 | 21.9 | 20.7 | 33.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Boots of Ferocity (22472) | 24.5 |  |  |  | 24.5 | 26.2 | 24.5 | 29.1 | 21.0 | 21.0 | 33.2 | top |  |
| 24 | Fleetfoot Greaves (11627) | 24.4 |  |  |  | 24.4 | 27.6 | 24.4 | 26.1 | 21.5 | 21.0 | 32.9 | top |  |
| 25 | Swiftwalker Boots (12553) | 22.4 |  |  |  | 22.4 | 26.1 | 22.4 | 24.2 | 20.4 | 19.3 | 32.2 | top |  |
| 27 | Octoclaw Chain Boots (280017) | 28.8 |  |  |  | 28.8 | 29.3 | 28.8 | 30.2 | 23.7 | 22.9 | 31.4 | top |  |
| 30 | Spiritcaller Boots (280959) | 29.9 |  |  | 0.7 | 30.6 | 29.6 | 30.6 | 31.4 | 24.6 | 24.3 | 26.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 32 | Spiritcaller Treads (273935) | 27.2 |  |  | 1.8 | 29.0 | 29.2 | 29.0 | 30.2 | 25.3 | 24.9 | 26.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 37 | Defiler's Leather Boots (20186) | 24.9 |  |  | 1.4 | 26.3 | 27.2 | 26.3 | 27.8 | 22.4 | 20.8 | 29.5 | top |  |
| 41 | Flickerstep Treads (278937) | 28.1 |  |  |  | 28.1 | 27.1 | 28.1 | 28.8 | 22.5 | 22.6 | 24.9 | top |  |
| 43 | Spiritcaller Greaves (280945) | 27.4 |  |  | 0.5 | 27.8 | 26.5 | 27.8 | 28.7 | 22.0 | 21.5 | 24.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 46 | Snowrunners (278656) | 27.3 |  |  |  | 27.3 | 26.1 | 27.3 | 28.0 | 21.6 | 21.3 | 23.6 | top |  |
| 47 | Treads of The Five Thunders (227023) | 25.3 |  |  | 1.7 | 26.9 | 26.4 | 26.9 | 27.6 | 22.0 | 21.8 | 24.1 | set partner |  |
| 49 | Spiritcaller Boots (276541) | 26.1 |  |  | 0.7 | 26.8 | 25.9 | 26.8 | 27.4 | 21.5 | 21.3 | 23.5 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 55 | Slippers of The Five Thunders (227007) | 24.8 |  |  | 1.7 | 26.5 | 25.9 | 26.5 | 27.1 | 21.5 | 21.6 | 24.0 | set partner |  |
| 58 | Defiler's Lizardhide Boots (20167) | 24.2 |  |  | 1.2 | 25.4 | 25.6 | 25.4 | 26.6 | 21.2 | 20.0 | 26.7 | set partner |  |
| 73 | Spiritcaller Greaves (273939) | 23.7 |  |  | 0.5 | 24.2 | 23.0 | 24.2 | 25.0 | 19.1 | 18.7 | 21.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 84 | Boots of Elements (16670) | 17.2 |  |  | 2.2 | 19.5 | 21.7 | 19.5 | 20.6 | 17.3 | 17.5 | 23.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Greaves of The Five Thunders (227015) | 21.0 |  |  | 1.7 | 22.7 | 21.9 | 22.7 | 23.4 | 18.2 | 17.9 | 20.6 | set partner |  |
| 100 | Cadaverous Walkers (14641) | 20.0 |  |  | 0.8 | 20.8 | 19.0 | 20.8 | 21.7 | 16.4 | 14.7 | 17.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 125 | Dreadmist Sandals (16704) | 15.5 |  |  | 2.2 | 17.8 | 16.6 | 17.8 | 18.4 | 14.5 | 13.2 | 15.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | The Postmaster's Treads (13391) | 15.5 |  |  | 1.4 | 16.9 | 16.1 | 16.9 | 17.3 | 13.8 | 13.2 | 15.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 142 | Wildheart Boots (16715) | 13.1 |  |  | 3.1 | 16.2 | 15.5 | 16.2 | 16.7 | 13.4 | 12.9 | 14.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Defias Enforcer's Prowlers (287021) | 15.9 |  |  |  | 15.9 | 14.6 | 15.9 | 16.6 | 12.6 | 11.2 | 13.0 | unvalued: set not in the sim |  |
| 162 | Magister's Boots (16682) | 11.1 |  |  | 2.2 | 13.3 | 13.2 | 13.3 | 13.6 | 11.3 | 11.3 | 12.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 165 | Devout Sandals (16691) | 10.5 |  |  | 2.2 | 12.7 | 12.3 | 12.7 | 13.1 | 10.7 | 10.2 | 12.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Stormcloth Boots (10039) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | 12.5 | 10.1 | 9.3 | 10.4 | unvalued: set not in the sim |  |

## finger (52 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 15.3 |  |  |  | 15.3 | 34.4 | 15.3 | 16.6 | 13.6 | 11.9 | 20.6 | top |  |
| 2 | Band of Fallen Ambition (280212) | 11.1 |  |  |  | 11.1 | 33.4 | 11.1 | 12.1 | 11.3 | 11.1 | 19.0 | top |  |
| 3 | Drakeclaw Band of Eluding (10795, suffix 1769) | 12.1 |  |  |  | 12.1 | 14.3 | 12.1 | 17.5 | 14.1 | 14.5 | 30.7 | top |  |
| 3 | Drakeclaw Band of the Monkey (10795, suffix 610) | 14.4 |  |  |  | 14.4 | 15.9 | 14.4 | 17.5 | 12.6 | 12.2 | 22.0 | top |  |
| 3 | Drakeclaw Band of the Monkey (10795, suffix 609) | 14.4 |  |  |  | 14.4 | 16.2 | 14.4 | 17.6 | 12.8 | 12.4 | 22.7 | top |  |
| 4 | The Uncertain Circle (278945) | 20.2 |  |  |  | 20.2 | 24.6 | 20.2 | 25.1 | 20.1 | 15.0 | 29.4 | top, current | yes |
| 5 | Warden's Signet of Vigilance (275984) | 19.2 |  |  |  | 19.2 | 19.9 | 19.2 | 27.9 | 17.1 | 13.1 | 24.5 | top, current | yes |
| 6 | Signet of Darkhallow (278981) | 10.7 |  |  |  | 10.7 | 27.5 | 10.7 | 12.4 | 10.1 | 9.4 | 10.8 | top |  |
| 7 | Cutthroat's Signet (272408) | 12.9 |  |  |  | 12.9 | 26.9 | 12.9 | 14.1 | 11.9 | 10.8 | 19.5 | top, guide |  |
| 8 | Nordrassil's Ward (279518) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | 26.8 | 17.4 | 17.4 | 26.8 | top |  |
| 9 | Watcher's Signet of Vigilance (275980) | 17.4 |  |  |  | 17.4 | 18.4 | 17.4 | 26.0 | 15.8 | 12.1 | 23.2 | top, guide |  |
| 10 | Prismatic Band of Eluding (12017, suffix 1772) | 9.5 |  |  |  | 9.5 | 11.4 | 9.5 | 12.7 | 11.9 | 11.5 | 24.6 | top |  |
| 11 | Basaltus' Seal (278269) | 16.4 |  |  |  | 16.4 | 16.1 | 16.4 | 21.0 | 13.6 | 16.4 | 24.4 | top |  |
| 12 | Jungle Ring of Eluding (12016, suffix 1771) | 8.9 |  |  |  | 8.9 | 10.6 | 8.9 | 12.1 | 11.3 | 10.9 | 23.4 | top |  |
| 13 | Tracker's Signet of Vigilance (275975) | 15.4 |  |  |  | 15.4 | 16.4 | 15.4 | 23.4 | 14.2 | 10.5 | 20.4 | top, guide |  |
| 14 | Warden's Signet of Ferocity (275981) | 11.8 |  |  |  | 11.8 | 22.6 | 11.8 | 12.3 | 9.7 | 8.2 | 9.7 | top |  |
| 15 | Don Julio's Band (19325) | 10.9 |  |  |  | 10.9 | 22.5 | 10.9 | 11.8 | 10.1 | 8.7 | 9.7 | top |  |
| 16 | Band of the Bound Wyrm (278395) | 7.6 |  |  |  | 7.6 | 22.5 | 7.6 | 7.8 | 6.3 | 5.6 | 6.4 | top |  |
| 17 | Ring of Awareness (272409) | 14.5 |  |  |  | 14.5 | 15.1 | 14.5 | 20.0 | 12.2 | 13.1 | 22.5 | top |  |
| 18 | Dark Iron Ring of Eluding (11945, suffix 1766) | 8.3 |  |  |  | 8.3 | 9.8 | 8.3 | 11.4 | 10.7 | 10.3 | 22.3 | top |  |
| 19 | Arctic Ring of Eluding (12014, suffix 1766) | 8.3 |  |  |  | 8.3 | 9.8 | 8.3 | 11.4 | 10.7 | 10.3 | 22.3 | top |  |
| 20 | Swamp Ring of Eluding (12015, suffix 1766) | 8.3 |  |  |  | 8.3 | 9.8 | 8.3 | 11.4 | 10.7 | 10.3 | 22.3 | top |  |
| 21 | Ring of Root and Star (278506) | 15.1 |  |  |  | 15.1 | 15.9 | 15.1 | 21.7 | 14.2 | 9.5 | 16.9 | top |  |
| 22 | Ring of Last Light (278311) | 11.9 |  |  |  | 11.9 | 21.4 | 11.9 | 12.8 | 11.2 | 9.8 | 10.9 | top |  |
| 23 | Watcher's Signet of Ferocity (275976) | 10.2 |  |  |  | 10.2 | 21.1 | 10.2 | 10.6 | 8.4 | 7.0 | 8.4 | top |  |
| 24 | Innervating Band (18701) | 14.1 |  |  |  | 14.1 | 16.4 | 14.1 | 15.4 | 13.0 | 11.7 | 21.1 | top |  |
| 25 | Nighthunt Signet (278547) | 17.2 |  |  |  | 17.2 | 18.9 | 17.2 | 18.0 | 15.5 | 14.7 | 21.1 | top |  |
| 26 | Jasper Link of Eluding (11978, suffix 1760) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 10.1 | 9.6 | 9.2 | 20.0 | top |  |
| 28 | Opal Ring of Eluding (11980, suffix 1760) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 10.1 | 9.6 | 9.2 | 20.0 | top |  |
| 31 | Obsidian Band of Eluding (12004, suffix 1760) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 10.1 | 9.6 | 9.2 | 20.0 | top |  |
| 32 | Granite Ring of Eluding (12005, suffix 1760) | 7.1 |  |  |  | 7.1 | 8.2 | 7.1 | 10.1 | 9.6 | 9.2 | 20.0 | top |  |
| 33 | Ezra's Seal of Authenticity (276396) | 13.3 |  |  |  | 13.3 | 12.8 | 13.3 | 16.7 | 12.4 | 11.8 | 19.8 | top |  |
| 34 | Tarnished Elven Ring (18500) | 5.9 |  |  |  | 5.9 | 19.8 | 5.9 | 6.8 | 6.5 | 5.8 | 11.4 | top |  |
| 35 | Tracker's Signet of Ferocity (275972) | 8.5 |  |  |  | 8.5 | 19.5 | 8.5 | 8.9 | 7.0 | 5.8 | 7.0 | top |  |
| 36 | Initiate's Signet of Vigilance (275971) | 12.2 |  |  |  | 12.2 | 13.5 | 12.2 | 19.5 | 11.7 | 8.2 | 16.8 | top |  |
| 37 | Band of the Steadfast Hero (22331) | 13.9 |  |  |  | 13.9 | 14.0 | 13.9 | 18.3 | 11.5 | 11.8 | 19.5 | top |  |
| 44 | Purified Loop (278927) | 14.1 |  |  |  | 14.1 | 13.8 | 14.1 | 17.9 | 11.4 | 11.6 | 18.8 | top |  |
| 45 | Initiate's Signet of Ferocity (275968) | 7.6 |  |  |  | 7.6 | 18.7 | 7.6 | 7.9 | 6.2 | 5.2 | 6.2 | top |  |
| 46 | Venomvessel Ring (280015) | 6.6 |  |  |  | 6.6 | 18.5 | 6.6 | 7.0 | 5.0 | 3.8 | 5.3 | top |  |
| 47 | Legionnaire's Band (19510) | 13.4 |  |  |  | 13.4 | 15.3 | 13.4 | 14.4 | 12.4 | 11.4 | 18.4 | top |  |
| 50 | Rune Band of Wizardry (22339) | 6.6 |  |  |  | 6.6 | 18.1 | 6.6 | 7.0 | 5.8 | 4.9 | 5.6 | top |  |
| 51 | Myrmidon's Signet (2246) | 16.2 |  |  |  | 16.2 | 16.4 | 16.2 | 17.2 | 13.8 | 12.0 | 17.7 | top, guide |  |
| 52 | Ring of Demonic Potency (18315) | 11.5 |  |  |  | 11.5 | 11.5 | 11.5 | 15.8 | 9.3 | 9.7 | 17.3 | top |  |
| 53 | Channeler's Ring (272406) | 4.6 |  |  |  | 4.6 | 16.8 | 4.6 | 4.5 | 4.1 | 4.8 | 5.1 | top |  |
| 56 | Naglering (11669) | 12.2 | 0.3 |  |  | 12.5 | 12.1 | 12.5 | 15.7 | 10.0 | 10.1 | 15.8 | top |  |
| 57 | Warden's Signet of Brilliance (275982) | 14.9 |  |  |  | 14.9 | 14.9 | 14.9 | 15.8 | 13.5 | 11.9 | 13.3 | top |  |
| 58 | Band of the Better Half (284716) | 11.1 |  |  |  | 11.1 | 12.4 | 11.1 | 15.7 | 11.5 | 6.2 | 9.6 | top |  |
| 62 | Dragonslayer's Signet (18403) | 13.9 |  |  |  | 13.9 | 13.9 | 13.9 | 14.7 | 12.6 | 11.6 | 13.1 | top |  |
| 63 | Band of Flesh (13373) | 13.9 |  |  |  | 13.9 | 13.1 | 13.9 | 14.6 | 11.2 | 9.7 | 13.1 | top |  |
| 64 | Ring of Feral Hunger (279512) | 14.1 |  |  |  | 14.1 | 13.8 | 14.1 | 14.3 | 11.9 | 11.3 | 12.8 | top |  |
| 104 | The Postmaster's Seal (13392) | 6.6 |  |  | 1.4 | 8.1 | 8.1 | 8.1 | 8.3 | 7.1 | 6.6 | 7.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (53 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 10.9 |  |  |  | 10.9 | 12.1 | 10.9 | 18.0 | 12.5 | 14.5 | 29.4 | top |  |
| 2 | Vigilance Charm (18370) | 1.8 | 26.7 |  |  | 28.6 | 28.9 | 28.6 | 28.6 | 28.6 | 28.7 | 28.7 | top, current |  |
| 3 | Frostwolf Insignia Rank 6 (17909) | 8.4 |  |  |  | 8.4 | 8.4 | 8.4 | 13.7 | 13.1 | 12.7 | 28.7 | top, guide: unmodelled use |  |
| 4 | Defender's Grip Stabilizer (272440) | 10.3 | 2.7 |  |  | 13.0 | 14.8 | 13.0 | 20.4 | 11.7 | 14.3 | 26.4 | top, current |  |
| 5 | Seed of Eternity (278208) | 13.8 |  |  |  | 13.8 | 14.3 | 13.8 | 19.9 | 11.4 | 12.4 | 22.7 | top |  |
| 6 | The Lion Horn of Stormwind (14557) | 6.3 | 5.3 |  |  | 11.7 | 12.8 | 11.7 | 16.2 | 10.9 | 12.5 | 19.9 | top |  |
| 7 | Arena Grand Master (19024) | 4.2 | 2.9 |  |  | 7.2 | 7.1 | 7.2 | 9.8 | 9.5 | 9.3 | 17.3 | top |  |
| 8 | Mark of Tyranny (13966) | 4.2 | 1.4 |  |  | 5.6 | 5.6 | 5.6 | 8.3 | 8.0 | 7.7 | 15.7 | top, guide |  |
| 9 | Prism of Duality (278304) | 0.0 | 1.4 |  |  | 1.4 | 15.4 | 1.4 | 1.4 | 1.4 | 1.4 | 1.4 | top |  |
| 10 | Smotts' Compass (4130) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 6.9 | 6.6 | 6.3 | 14.3 | top |  |
| 11 | Frostwolf Insignia Rank 3 (17906) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 6.9 | 6.6 | 6.3 | 14.3 | top, unvalued: unmodelled use |  |
| 12 | Frostwolf Insignia Rank 4 (17907) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 6.9 | 6.6 | 6.3 | 14.3 | top, unvalued: unmodelled use |  |
| 13 | Frostwolf Insignia Rank 5 (17908) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 6.9 | 6.6 | 6.3 | 14.3 | top, unvalued: unmodelled use |  |
| 14 | The Hanging Thread (278939) | 12.3 |  |  |  | 12.3 | 10.9 | 12.3 | 13.2 | 10.1 | 8.0 | 8.8 | top |  |
| 15 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 12.9 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 16 | Smolderweb's Eye (13213) | 0.3 |  |  |  | 0.3 | 12.0 | 0.3 | 0.4 | 0.3 | 0.2 | 0.3 | top |  |
| 17 | Defiler's Talisman (21115) | 5.9 | 4.8 |  |  | 10.7 | 9.7 | 10.7 | 11.0 | 9.2 | 8.2 | 9.3 | top |  |
| 18 | Fingerbreaker Stamp (276743) | 4.7 |  |  |  | 4.7 | 5.6 | 4.7 | 8.2 | 4.2 | 5.4 | 10.9 | top |  |
| 19 | Defiler's Talisman (20072) | 7.1 | 3.3 |  |  | 10.4 | 9.3 | 10.4 | 10.8 | 8.7 | 7.5 | 8.7 | top |  |
| 20 | Cannonball Runner (13382) | 0.0 | 4.9 |  |  | 4.9 | 10.8 | 4.9 | 4.9 | 4.9 | 4.9 | 4.9 | top |  |
| 21 | Demon's Blood (10779) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | 9.9 | 5.8 | 5.5 | 9.1 | top |  |
| 22 | Rune of the Guard Captain (19120) | 1.2 |  |  |  | 1.2 | 9.6 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | top |  |
| 23 | Adaptive Combat Assistant (272437) | 1.7 | 3.4 |  |  | 5.1 | 6.7 | 5.1 | 9.1 | 6.8 | 2.8 | 4.9 | top |  |
| 24 | Darkmoon Card: Heroism (19287) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | 8.8 | top |  |
| 25 | Force of Will (11810) | 3.2 | 1.3 |  |  | 4.5 | 5.1 | 4.5 | 6.8 | 4.1 | 4.9 | 8.6 | top |  |
| 26 | Blackhand's Breadth (13965) | 3.8 | 3.9 |  |  | 7.7 | 8.4 | 7.7 | 8.3 | 8.4 | 8.0 | 8.0 | top |  |
| 27 | Shen'dralar Relic (277559) | 7.6 |  |  |  | 7.6 | 6.3 | 7.6 | 8.4 | 6.2 | 4.4 | 5.5 | top |  |
| 28 | Scalding Flamehoof (280074) | 6.3 |  |  |  | 6.3 | 7.0 | 6.3 | 6.7 | 5.7 | 5.3 | 8.2 | top |  |
| 29 | Chained Essence of Eranikus (10455) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | 8.0 | 8.0 | 8.0 | 8.0 | top, guide |  |
| 30 | Flamebreak Talisman (280071) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.6 | 7.8 | top |  |
| 31 | Relentless Raider's Seal (272060) | 7.2 |  |  |  | 7.2 | 6.0 | 7.2 | 7.8 | 5.7 | 4.2 | 5.4 | top |  |
| 32 | Inverted Stopwatch (278975) | 6.4 |  |  |  | 6.4 | 4.8 | 6.4 | 6.5 | 4.4 | 6.1 | 7.8 | top |  |
| 33 | Behemoth Bones (280065) | 2.9 | 3.4 |  |  | 6.3 | 6.8 | 6.3 | 6.3 | 6.3 | 6.3 | 6.3 | top |  |
| 37 | Ultra-Flash Shadow Reflector (18639) | 5.1 |  |  |  | 5.1 | 3.9 | 5.1 | 5.9 | 4.0 | 2.6 | 2.4 | unvalued: unmodelled use |  |
| 80 | Heart of Noxxion (17744) | 0.8 |  |  |  | 0.8 | 0.7 | 0.8 | 0.9 | 0.7 | 0.6 | 0.8 | unvalued: unmodelled use |  |
| 87 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.3 | unvalued: unmodelled use |  |
| 91 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 110 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 117 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (36 of 600 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 169.5 |  |  | 169.5 | 169.5 | 169.5 | 169.5 | 169.5 | 169.5 | 169.5 | top, current |  |
| 2 | Amalgamation Splitter (280207) | 13.5 | 15.8 | 60.2 |  | 89.5 | 91.6 | 89.5 | 90.7 | 88.4 | 87.1 | 96.0 | top |  |
| 3 | Stormwraith's Talon (278220) | 13.6 |  | 68.8 |  | 82.4 | 84.5 | 82.4 | 87.4 | 82.9 | 77.4 | 84.1 | top |  |
| 4 | Deathbringer (17068) | 0.0 | 10.1 | 71.0 |  | 81.2 | 81.2 | 81.2 | 81.2 | 81.2 | 81.2 | 81.2 | top |  |
| 5 | Greenhammer (279261) | 11.8 |  | 56.5 |  | 68.3 | 80.5 | 68.3 | 69.2 | 66.6 | 65.2 | 71.0 | top, guide |  |
| 6 | Bandalar's Grasp (278209) | 21.9 |  | 41.6 |  | 63.5 | 79.1 | 63.5 | 63.5 | 61.9 | 62.1 | 62.7 | top |  |
| 7 | Ironfoe (11684) | 0.0 | 30.0 | 47.9 |  | 77.9 | 77.9 | 77.9 | 77.9 | 77.9 | 77.9 | 77.9 | top, guide |  |
| 8 | Deepscar Knucklebreaker (278555) | 6.4 |  | 66.3 |  | 72.7 | 72.8 | 72.7 | 73.1 | 72.3 | 71.6 | 72.1 | top |  |
| 9 | The Tangleclaw (278668) | 25.2 |  | 41.5 |  | 66.7 | 72.3 | 66.7 | 68.2 | 65.7 | 65.6 | 66.9 | top |  |
| 10 | Dreadmire Hatchet (278227) | 6.4 |  | 65.6 |  | 72.0 | 71.7 | 72.0 | 72.2 | 71.0 | 70.4 | 71.1 | top |  |
| 11 | Bagh Nakh (250618) | 10.6 |  | 49.7 |  | 60.3 | 62.5 | 60.3 | 61.3 | 59.7 | 58.9 | 66.7 | top |  |
| 12 | Eskhandar's Right Claw (18203) | 0.0 | 10.0 | 54.3 | 0.9 | 65.3 | 65.3 | 65.3 | 65.3 | 65.3 | 65.3 | 65.3 | top |  |
| 13 | Beastbreaker (278222) | 5.7 |  | 58.9 |  | 64.6 | 64.2 | 64.6 | 64.8 | 63.6 | 62.9 | 63.6 | top |  |
| 14 | Secare'alas, Edge of Shattering Skies (278461) | 4.8 | 5.5 | 38.4 |  | 48.6 | 63.1 | 48.6 | 48.8 | 47.4 | 46.6 | 47.5 | top |  |
| 15 | Edge of Obsession (278670) | 11.8 |  | 44.4 |  | 56.2 | 58.6 | 56.2 | 57.3 | 55.5 | 54.5 | 63.0 | top |  |
| 16 | Riftbite (278665) | 0.0 |  | 58.4 |  | 58.4 | 58.4 | 58.4 | 58.4 | 58.4 | 58.4 | 58.4 | top |  |
| 17 | Darkspear Skirmisher's Bludgeon (272091) | 8.6 |  | 49.2 |  | 57.9 | 56.8 | 57.9 | 58.3 | 56.0 | 54.7 | 56.0 | top |  |
| 18 | Mass of McGowan (13006) | 7.8 |  | 49.0 |  | 56.8 | 56.1 | 56.8 | 57.1 | 55.4 | 54.4 | 55.5 | top |  |
| 19 | Axe of the Deep Woods (811) | 0.0 | 9.7 | 47.2 |  | 56.9 | 56.9 | 56.9 | 56.9 | 56.9 | 56.9 | 56.9 | top |  |
| 20 | Demon's Claw of the Channeler (15240, suffix 990630) | 16.0 |  | 38.1 |  | 54.1 | 55.3 | 54.1 | 54.4 | 52.5 | 51.9 | 53.1 | top |  |
| 20 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 16.1 |  | 38.1 |  | 54.3 | 55.7 | 54.3 | 54.2 | 52.7 | 52.9 | 53.7 | top |  |
| 21 | Cinderedge Crescent (280029) | 9.0 |  | 45.9 |  | 54.9 | 54.5 | 54.9 | 55.5 | 53.8 | 52.6 | 53.6 | top |  |
| 23 | Deceit (228162) | 9.6 |  | 36.5 |  | 46.1 | 45.2 | 46.1 | 49.0 | 47.1 | 46.0 | 54.9 | top |  |
| 24 | Well Balanced Axe (18347) | 11.8 |  | 38.2 |  | 49.9 | 51.4 | 49.9 | 50.9 | 48.8 | 47.6 | 54.7 | top |  |
| 25 | Frostbite (19103) | 2.8 |  | 50.8 |  | 53.6 | 54.0 | 53.6 | 53.6 | 53.6 | 53.7 | 53.7 | top |  |
| 37 | Hand of Edward the Odd (2243) | 19.6 | -0.5 | 27.0 |  | 46.1 | 49.4 | 46.1 | 45.9 | 45.1 | 46.2 | 46.9 | guide |  |
| 54 | Demonfork (12621) | 0.0 |  | 45.4 |  | 45.4 | 45.4 | 45.4 | 45.4 | 45.4 | 45.4 | 45.4 | unvalued: unmodelled chance on hit |  |
| 70 | Masterwork Stormhammer (12794) | 0.0 | 5.1 | 36.2 |  | 41.3 | 41.3 | 41.3 | 41.3 | 41.3 | 41.3 | 41.3 | guide |  |
| 82 | Serenity (12781) | 0.0 |  | 38.9 |  | 38.9 | 38.9 | 38.9 | 38.9 | 38.9 | 38.9 | 38.9 | unvalued: unmodelled chance on hit |  |
| 99 | Hurd Smasher (13198) | 0.0 |  | 34.7 |  | 34.7 | 34.7 | 34.7 | 34.7 | 34.7 | 34.7 | 34.7 | unvalued: unmodelled chance on hit |  |
| 109 | Fist of Stone (17733) | 6.5 |  | 25.8 |  | 32.3 | 31.3 | 32.3 | 32.7 | 30.8 | 29.6 | 30.9 | unvalued: unmodelled chance on hit |  |
| 115 | Fist of the Damned (10804) | 1.6 |  | 28.3 |  | 29.9 | 30.2 | 29.9 | 31.1 | 29.7 | 30.1 | 32.0 | unvalued: unmodelled chance on hit |  |
| 125 | Fist of Stone (17943) | 1.6 |  | 26.7 |  | 28.2 | 28.2 | 28.2 | 28.3 | 27.8 | 27.9 | 28.0 | unvalued: unmodelled chance on hit |  |
| 151 | Keris of Zul'Serak (12582) | 0.0 | 1.0 | 18.0 |  | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | 18.9 | guide |  |
| 169 | Julie's Dagger (6660) | 0.0 |  | 10.8 |  | 10.8 | 10.8 | 10.8 | 10.8 | 10.8 | 10.8 | 10.8 | unvalued: unmodelled chance on hit |  |
| 171 | Enchanted Azsharite Felbane Dagger (10697) | 1.5 |  | 8.1 |  | 9.6 | 9.8 | 9.6 | 9.6 | 9.6 | 9.6 | 9.6 | unvalued: unmodelled use |  |

## offhand (68 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bulwark of Lost Seasons (278216) | 119.2 |  |  |  | 119.2 | 114.7 | 119.2 | 129.3 | 90.6 | 102.5 | 116.6 | top, top shield | yes |
| 2 | Barrow Bastion (278992) | 116.6 |  |  |  | 116.6 | 111.9 | 116.6 | 128.0 | 91.9 | 102.0 | 122.3 | top, top shield |  |
| 3 | Crystalline Rampart (278658) | 117.6 |  |  |  | 117.6 | 124.6 | 117.6 | 122.9 | 89.5 | 100.6 | 107.4 | top, top shield, current |  |
| 4 | Evergreen Shield (279262) | 112.9 |  |  |  | 112.9 | 108.2 | 112.9 | 118.7 | 86.9 | 95.7 | 102.3 | top, top shield, guide |  |
| 5 | Masterwork Shield of Blocking (10271, suffix 1678) | 74.4 |  |  |  | 74.4 | 79.0 | 74.4 | 91.2 | 61.5 | 78.1 | 108.2 | top, top shield |  |
| 5 | Masterwork Shield of the Defender (10271, suffix 990423) | 90.0 |  |  |  | 90.0 | 86.4 | 90.0 | 96.6 | 68.5 | 77.1 | 86.1 | top |  |
| 5 | Masterwork Shield of the Monkey (10271, suffix 612) | 91.0 |  |  |  | 91.0 | 89.1 | 91.0 | 96.0 | 70.3 | 78.0 | 89.3 | top |  |
| 6 | Hyperion Shield of Blocking (10367, suffix 1678) | 74.4 |  |  |  | 74.4 | 79.0 | 74.4 | 91.2 | 61.5 | 78.1 | 108.2 | top, top shield |  |
| 6 | Hyperion Shield of the Defender (10367, suffix 990423) | 90.0 |  |  |  | 90.0 | 86.4 | 90.0 | 96.6 | 68.5 | 77.1 | 86.1 | top |  |
| 6 | Hyperion Shield of the Monkey (10367, suffix 613) | 91.0 |  |  |  | 91.0 | 88.8 | 91.0 | 95.9 | 70.1 | 77.7 | 88.6 | top |  |
| 6 | Hyperion Shield of the Monkey (10367, suffix 612) | 91.0 |  |  |  | 91.0 | 89.1 | 91.0 | 96.0 | 70.3 | 78.0 | 89.3 | top |  |
| 7 | Exalted Shield of Blocking (14982, suffix 1678) | 74.4 |  |  |  | 74.4 | 79.0 | 74.4 | 91.2 | 61.5 | 78.1 | 108.2 | top, top shield |  |
| 7 | Exalted Shield of the Defender (14982, suffix 990423) | 90.0 |  |  |  | 90.0 | 86.4 | 90.0 | 96.6 | 68.5 | 77.1 | 86.1 | top |  |
| 7 | Exalted Shield of the Monkey (14982, suffix 613) | 91.0 |  |  |  | 91.0 | 88.8 | 91.0 | 95.9 | 70.1 | 77.7 | 88.6 | top |  |
| 7 | Exalted Shield of the Monkey (14982, suffix 612) | 91.0 |  |  |  | 91.0 | 89.1 | 91.0 | 96.0 | 70.3 | 78.0 | 89.3 | top |  |
| 8 | Draconian Deflector (12602) | 97.7 |  |  |  | 97.7 | 94.9 | 97.7 | 107.9 | 74.6 | 85.5 | 100.0 | top, top shield |  |
| 9 | Mercurial Guard of Blocking (10158, suffix 1678) | 73.2 |  |  |  | 73.2 | 77.9 | 73.2 | 89.9 | 60.6 | 77.0 | 107.0 | top, top shield |  |
| 9 | Mercurial Guard of the Monkey (10158, suffix 612) | 89.8 |  |  |  | 89.8 | 88.0 | 89.8 | 94.7 | 69.4 | 76.9 | 88.1 | top |  |
| 10 | The Immovable Object (19321) | 100.6 |  |  |  | 100.6 | 95.4 | 100.6 | 106.2 | 75.9 | 87.9 | 94.9 | top, top shield |  |
| 11 | Darrowshire Strongguard (14002) | 95.0 |  |  |  | 95.0 | 91.3 | 95.0 | 102.4 | 72.1 | 81.8 | 91.9 | top, top shield |  |
| 12 | Antique Bulwark (281637) | 93.3 |  |  |  | 93.3 | 89.9 | 93.3 | 102.2 | 71.1 | 80.1 | 92.9 | top, top shield |  |
| 13 | Sacred Protector (16998) | 95.4 |  |  |  | 95.4 | 90.5 | 95.4 | 99.9 | 72.0 | 80.4 | 86.4 | top, top shield |  |
| 14 | Bloodfur Bulwark (280063) | 85.3 |  |  |  | 85.3 | 84.6 | 85.3 | 96.5 | 66.8 | 80.7 | 99.5 | top, top shield |  |
| 15 | Barrier Shield (18499) | 82.3 |  |  |  | 82.3 | 82.5 | 82.3 | 93.5 | 64.5 | 80.8 | 99.0 | top, top shield |  |
| 16 | Skullflame Shield (1168) | 92.2 | 1.6 |  |  | 93.8 | 89.5 | 93.8 | 98.6 | 71.1 | 80.2 | 84.8 | top, top shield, guide |  |
| 17 | Rattlecage Buckler (14528) | 93.8 |  |  |  | 93.8 | 89.5 | 93.8 | 98.3 | 71.1 | 79.9 | 85.1 | top, top shield |  |
| 18 | Crest of Supremacy (10835) | 90.9 |  |  |  | 90.9 | 89.3 | 90.9 | 98.1 | 70.3 | 79.3 | 92.1 | top |  |
| 19 | Observer's Shield (18485) | 90.2 |  |  |  | 90.2 | 97.9 | 90.2 | 94.3 | 68.2 | 77.3 | 82.6 | top, top shield |  |
| 20 | Draconian Aegis of the Legion (22336) | 93.2 |  |  |  | 93.2 | 89.5 | 93.2 | 97.6 | 70.9 | 79.9 | 85.0 | top |  |
| 21 | Demon Guard of Blocking (10366, suffix 1675) | 73.7 |  |  |  | 73.7 | 76.5 | 73.7 | 87.1 | 59.7 | 74.0 | 97.5 | top |  |
| 22 | Husk of Nerub'enkan (13529) | 91.6 |  |  |  | 91.6 | 87.3 | 91.6 | 97.2 | 69.3 | 77.7 | 85.2 | top |  |
| 23 | Raptorscale Bulwark (280014) | 91.2 |  |  |  | 91.2 | 88.0 | 91.2 | 97.1 | 71.5 | 81.3 | 90.2 | top, top shield |  |
| 24 | Avalanchion's Stony Hide (18673) | 91.9 |  |  |  | 91.9 | 86.9 | 91.9 | 96.8 | 69.3 | 78.5 | 84.7 | top |  |
| 25 | Triumphant Shield of the Defender (15687, suffix 990423) | 90.0 |  |  |  | 90.0 | 86.4 | 90.0 | 96.6 | 68.5 | 77.1 | 86.1 | top |  |
| 25 | Triumphant Shield of the Monkey (15687, suffix 614) | 91.6 |  |  |  | 91.6 | 89.6 | 91.6 | 96.6 | 70.7 | 78.3 | 89.7 | top |  |
| 26 | Heroic Guard of Blocking (15887, suffix 1675) | 72.6 |  |  |  | 72.6 | 75.5 | 72.6 | 86.0 | 58.9 | 73.2 | 96.6 | top |  |
| 27 | Intricately Runed Shield (18696) | 91.4 |  |  |  | 91.4 | 87.2 | 91.4 | 96.4 | 69.2 | 81.0 | 86.9 | top, top shield |  |
| 28 | Burrow Barricade (274418) | 91.4 |  |  |  | 91.4 | 86.5 | 91.4 | 95.8 | 68.8 | 76.2 | 81.9 | top |  |
| 30 | Dreadguard's Protector (18756) | 90.6 |  |  |  | 90.6 | 87.2 | 90.6 | 95.0 | 69.1 | 78.1 | 83.0 | top |  |
| 32 | Engraved Wall of Blocking (10363, suffix 1674) | 70.3 |  |  |  | 70.3 | 73.2 | 70.3 | 83.6 | 57.2 | 71.0 | 94.3 | top |  |
| 33 | Glorious Shield of Blocking (14973, suffix 1674) | 70.3 |  |  |  | 70.3 | 73.2 | 70.3 | 83.6 | 57.2 | 71.0 | 94.3 | top |  |
| 36 | Emerald Shield of Blocking (10365, suffix 1674) | 69.1 |  |  |  | 69.1 | 72.2 | 69.1 | 82.3 | 56.3 | 70.0 | 93.2 | top |  |
| 41 | Ornate Shield of Blocking (10362, suffix 1674) | 68.0 |  |  |  | 68.0 | 71.0 | 68.0 | 81.1 | 55.4 | 68.9 | 92.0 | top |  |
| 92 | High Councillor's Scepter of Agility (15941, suffix 358) | 9.4 |  |  |  | 9.4 | 12.8 | 9.4 | 10.4 | 9.6 | 9.1 | 18.2 | top held |  |
| 92 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 13.0 |  |  |  | 13.0 | 14.2 | 13.0 | 14.0 | 11.5 | 10.1 | 17.5 | top held |  |
| 93 | Master's Rod of Agility (15942, suffix 358) | 9.4 |  |  |  | 9.4 | 12.8 | 9.4 | 10.4 | 9.6 | 9.1 | 18.2 | top held |  |
| 93 | Master's Rod of the Monkey (15942, suffix 614) | 13.0 |  |  |  | 13.0 | 14.2 | 13.0 | 14.0 | 11.5 | 10.1 | 17.5 | top held |  |
| 94 | Eternal Rod of Agility (15989, suffix 358) | 9.4 |  |  |  | 9.4 | 12.8 | 9.4 | 10.4 | 9.6 | 9.1 | 18.2 | top held |  |
| 94 | Eternal Rod of the Monkey (15989, suffix 614) | 13.0 |  |  |  | 13.0 | 14.2 | 13.0 | 14.0 | 11.5 | 10.1 | 17.5 | top held |  |
| 95 | Elegant Scepter of Agility (15940, suffix 267) | 8.8 |  |  |  | 8.8 | 12.0 | 8.8 | 9.8 | 9.0 | 8.6 | 17.1 | top held |  |
| 95 | Elegant Scepter of the Monkey (15940, suffix 611) | 11.8 |  |  |  | 11.8 | 12.9 | 11.8 | 12.7 | 10.5 | 9.2 | 15.9 | top held |  |
| 96 | Bonecaster's Star of Agility (15986, suffix 267) | 8.8 |  |  |  | 8.8 | 12.0 | 8.8 | 9.8 | 9.0 | 8.6 | 17.1 | top held |  |
| 96 | Bonecaster's Star of the Monkey (15986, suffix 611) | 11.8 |  |  |  | 11.8 | 12.9 | 11.8 | 12.7 | 10.5 | 9.2 | 15.9 | top held |  |
| 97 | Astral Orb of Agility (15987, suffix 267) | 8.8 |  |  |  | 8.8 | 12.0 | 8.8 | 9.8 | 9.0 | 8.6 | 17.1 | top held |  |
| 97 | Astral Orb of the Monkey (15987, suffix 611) | 11.8 |  |  |  | 11.8 | 12.9 | 11.8 | 12.7 | 10.5 | 9.2 | 15.9 | top held |  |
| 98 | Resplendent Orb of Agility (15988, suffix 267) | 8.8 |  |  |  | 8.8 | 12.0 | 8.8 | 9.8 | 9.0 | 8.6 | 17.1 | top held |  |
| 98 | Resplendent Orb of the Monkey (15988, suffix 611) | 11.8 |  |  |  | 11.8 | 12.9 | 11.8 | 12.7 | 10.5 | 9.2 | 15.9 | top held |  |
| 99 | Ancient Cornerstone Grimoire (17067) | 11.6 | 4.4 |  |  | 16.1 | 16.2 | 16.1 | 16.2 | 14.3 | 14.2 | 15.6 | top held |  |
| 100 | Tome of Knowledge (13385) | 12.6 |  |  |  | 12.6 | 13.9 | 12.6 | 13.3 | 11.3 | 10.7 | 16.2 | top held |  |
| 102 | Councillor's Scepter of Agility (15939, suffix 212) | 8.2 |  |  |  | 8.2 | 11.2 | 8.2 | 9.1 | 8.4 | 8.0 | 15.9 | top held |  |
| 104 | Arachnidian Branch of Agility (15985, suffix 212) | 8.2 |  |  |  | 8.2 | 11.2 | 8.2 | 9.1 | 8.4 | 8.0 | 15.9 | top held |  |
| 107 | Despair's End (278405) | 13.7 |  |  |  | 13.7 | 12.8 | 13.7 | 14.0 | 11.0 | 10.2 | 12.0 | top held |  |
| 108 | Skull of Burning Shadows (13524) | 2.5 |  |  |  | 2.5 | 13.7 | 2.5 | 2.9 | 2.0 | 1.3 | 1.4 | top held |  |
| 113 | Tome of the Darkspear Prophecy (272087) | 13.1 |  |  |  | 13.1 | 11.8 | 13.1 | 13.5 | 10.3 | 9.0 | 10.9 | top held |  |
| 114 | Book of the Dead (13353) | 7.9 | 4.7 |  |  | 12.6 | 12.2 | 12.6 | 12.8 | 11.0 | 10.8 | 12.3 | top held |  |
| 133 | Furbolg Medicine Pouch (16768) | 5.9 |  |  |  | 5.9 | 5.0 | 5.9 | 6.2 | 4.5 | 3.5 | 4.5 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 1.1 |  |  |  | 1.1 | 1.4 | 1.1 | 1.2 | 1.1 | 1.1 | 1.3 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -7.7 |  |  |  | -7.7 | -10.6 | -7.7 | -8.6 | -7.9 | -7.4 | -15.3 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | 4.0 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 1.2 |  |  | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |


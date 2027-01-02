# Shortlist: druid_bear_balanced

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `aaff7fa55247239943b4`, in 4m5s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 6.4% (below 8% hit), Defense 444.0 (above 440 Defense).

Final set: hit 7.6% (below 8% hit), Defense 432.0 (below 440 Defense).

Weights per point (the six largest):

- current: Hit 6.7697, Crit 6.1362, Expertise 6.0103, MeleeHaste 3.3287, Dodge 1.9608, Strength 0.4369
- below 8% hit: Hit 9.6485, Expertise 7.7806, Crit 5.8938, MeleeHaste 4.0320, Dodge 1.9473, Agility 0.4583
- above 8% hit: Expertise 5.2688, Crit 4.7360, MeleeHaste 3.1318, Dodge 2.2215, Defense 0.5536, Agility 0.4900
- below 440 Defense: Hit 8.3549, Crit 6.7010, MeleeHaste 3.5615, Dodge 3.5030, Expertise 1.5447, Defense 0.9717
- above 440 Defense: Hit 6.8959, Expertise 5.8279, Crit 5.6554, MeleeHaste 3.0351, Dodge 2.2057, Strength 0.4369

## head (38 of 1257 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thaloruun, Crown of the Wild King (278488) | 57.2 |  |  |  | 57.2 | 60.7 | 55.5 | 60.1 | 55.0 | top |  |
| 2 | Hood of Fractured Halls (278972) | 51.2 |  |  |  | 51.2 | 58.2 | 41.6 | 60.2 | 50.1 | top |  |
| 3 | Mask of Festering Madness (278237) | 44.0 |  |  |  | 44.0 | 50.0 | 38.8 | 54.4 | 42.6 | top |  |
| 4 | Grovekeeper Headdress (280986) | 40.4 |  |  | 4.5 | 44.9 | 44.6 | 45.4 | 53.7 | 43.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 5 | Mask of the Dreadmother (278936) | 43.1 |  |  |  | 43.1 | 44.2 | 45.0 | 53.4 | 41.1 | top |  |
| 6 | Roostkeeper's Visage (278273) | 47.3 |  |  |  | 47.3 | 48.7 | 46.7 | 50.3 | 45.4 | top |  |
| 7 | Outlaw's Collar (279253) | 42.8 |  |  |  | 42.8 | 44.3 | 42.3 | 50.3 | 40.7 | top, guide |  |
| 8 | Premier Field Marshal's Beasthide Helmet (272760) | 41.1 |  |  | 3.4 | 44.5 | 45.5 | 44.4 | 48.0 | 43.6 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 9 | Feralheart Faceguard (226801) | 39.7 |  |  | 1.5 | 41.2 | 42.2 | 41.9 | 47.4 | 39.9 | top, guide |  |
| 10 | Mask of the Unforgiven (13404) | 39.1 |  |  |  | 39.1 | 44.6 | 25.4 | 47.2 | 37.9 | top, guide |  |
| 11 | Feralheart Cap (226792) | 39.8 |  |  | 1.5 | 41.3 | 42.8 | 40.7 | 46.9 | 39.7 | top |  |
| 12 | Grovekeeper Antlers (280992) | 39.5 |  |  | 2.3 | 41.8 | 43.3 | 42.0 | 46.5 | 40.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Warbear Helm (252485) | 38.7 |  |  |  | 38.7 | 40.2 | 39.2 | 43.3 | 37.6 | top, guide |  |
| 14 | Starsong Circlet (278457) | 36.2 |  |  |  | 36.2 | 41.6 | 23.2 | 39.9 | 35.3 | top |  |
| 15 | Eye of Rend (12587) | 38.4 |  |  |  | 38.4 | 39.8 | 32.4 | 41.1 | 37.3 | top |  |
| 16 | Helm of Fire (8348) | 21.1 | 14.4 |  |  | 35.5 | 36.9 | 36.9 | 40.8 | 34.5 | top |  |
| 17 | Grovekeeper Cowl (280998) | 32.0 |  |  | 5.0 | 37.0 | 40.0 | 29.5 | 39.5 | 36.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 18 | Shadowcraft Cap (16707) | 30.3 |  |  | 2.5 | 32.8 | 34.6 | 34.4 | 39.1 | 31.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Scarlet Executioner's Guise (284086) | 34.1 |  |  |  | 34.1 | 38.8 | 23.8 | 37.5 | 33.8 | top |  |
| 20 | Premier Beasthide Shroud (272733) | 31.2 |  |  | 3.9 | 35.1 | 36.0 | 35.1 | 37.9 | 34.4 | top |  |
| 21 | Ghostshroud (11925) | 30.6 |  |  |  | 30.6 | 32.5 | 32.1 | 36.7 | 29.4 | top |  |
| 22 | Tattered Leather Hood (18698) | 31.3 |  |  |  | 31.3 | 35.1 | 25.5 | 36.5 | 30.6 | top, guide |  |
| 24 | Bone Ring Helm (14539) | 29.7 |  |  |  | 29.7 | 30.3 | 30.0 | 34.1 | 28.7 | top, guide |  |
| 27 | Premier Field Marshal's Lunarhide Helmet (273394) | 28.8 |  |  | 3.4 | 32.2 | 32.6 | 31.2 | 33.2 | 31.6 | top |  |
| 33 | Defias Enforcer's Mask (287019) | 30.3 |  |  |  | 30.3 | 32.5 | 28.9 | 26.8 | 29.8 | guide: set not in the sim |  |
| 35 | Premier Field Marshal's Dreamhide Helmet (273402) | 27.8 |  |  | 3.4 | 31.1 | 31.5 | 30.2 | 32.2 | 30.6 | top |  |
| 44 | Feralheart Headdress (226786) | 26.0 |  |  | 1.5 | 27.5 | 27.5 | 25.3 | 29.0 | 26.5 | set partner |  |
| 45 | Feralheart Cowl (226773) | 25.7 |  |  | 1.5 | 27.2 | 27.2 | 25.0 | 28.7 | 26.2 | set partner |  |
| 50 | Stormrage Cover (16900) | 25.3 |  |  |  | 25.3 | 26.0 | 24.5 | 26.8 | 24.7 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Grovekeeper Cover (280977) | 24.2 |  |  |  | 24.2 | 24.3 | 23.1 | 25.1 | 23.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 63 | Premier Dreamhide Headguard (273374) | 21.8 |  |  | 1.1 | 23.0 | 23.2 | 22.3 | 23.9 | 22.5 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 64 | Wildheart Cowl (16720) | 19.7 |  |  | 2.5 | 22.1 | 22.5 | 21.3 | 22.9 | 21.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Dreadmist Mask (16698) | 12.1 |  |  | 0.7 | 12.8 | 13.1 | 12.2 | 13.0 | 12.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | The Postmaster's Band (13390) | 10.3 |  |  | 2.0 | 12.3 | 12.6 | 11.8 | 12.6 | 12.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 106 | Devout Crown (16693) | 11.4 |  |  | 0.7 | 12.1 | 12.4 | 11.5 | 12.4 | 11.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Crown (16686) | 10.5 |  |  | 0.7 | 11.2 | 11.5 | 10.6 | 11.4 | 11.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Twilight Cultist Cowl (20408) | 6.0 |  |  |  | 6.0 | 6.1 | 5.8 | 6.5 | 5.8 | unvalued: set not in the sim |  |
| 139 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (30 of 623 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gorget of Remorse (278475) | 22.1 |  |  |  | 22.1 | 25.7 | 17.7 | 17.8 | 21.9 | top |  |
| 2 | Hunter's Trophy (278980) | 19.1 |  |  |  | 19.1 | 24.6 | 10.2 | 24.7 | 18.8 | top, current | yes |
| 3 | Locket of Forbidden Love (279498) | 22.4 |  |  |  | 22.4 | 24.6 | 20.5 | 21.3 | 21.1 | top |  |
| 4 | Onyxia Tooth Pendant (18404) | 18.2 |  |  |  | 18.2 | 21.5 | 11.2 | 22.2 | 17.7 | top |  |
| 5 | Skywarden Pendant (278298) | 16.8 |  |  |  | 16.8 | 20.6 | 11.1 | 22.0 | 16.2 | top |  |
| 6 | Great Bear's Mark (278323) | 18.7 |  |  |  | 18.7 | 20.5 | 18.3 | 16.8 | 18.1 | top |  |
| 7 | Amulet of the Darkmoon (19491) | 14.9 |  |  |  | 14.9 | 16.5 | 16.8 | 19.8 | 14.2 | top, guide |  |
| 8 | Horn of Ve'han (275736) | 14.2 |  |  |  | 14.2 | 17.8 | 6.6 | 19.0 | 14.0 | top, guide |  |
| 9 | Oath of Elune (278538) | 13.6 |  |  |  | 13.6 | 13.5 | 14.2 | 17.7 | 13.4 | top |  |
| 10 | Riptide Pendant (278933) | 16.9 |  |  |  | 16.9 | 16.9 | 15.1 | 17.3 | 16.4 | top |  |
| 11 | Eskhandar's Collar (18205) | 14.4 |  |  | 2.1 | 16.5 | 16.4 | 14.9 | 17.0 | 16.0 | top |  |
| 12 | Beads of Ogre Might (22150) | 13.8 |  |  |  | 13.8 | 16.8 | 7.3 | 15.3 | 13.9 | top, guide |  |
| 13 | Evil Eye Pendant (18381) | 8.7 |  |  |  | 8.7 | 9.6 | 11.2 | 16.4 | 7.5 | top, guide |  |
| 14 | Star of Mystaria (12103) | 11.2 |  |  |  | 11.2 | 15.0 | 2.8 | 13.2 | 11.4 | top |  |
| 15 | Pendant of Celerity (22340) | 10.6 |  |  |  | 10.6 | 14.2 | 5.3 | 14.8 | 10.3 | top |  |
| 16 | Talisman of Evasion (13177) | 7.6 |  |  |  | 7.6 | 7.9 | 9.5 | 14.5 | 6.9 | top, guide |  |
| 17 | Everstaring Abomination Eye (284097) | 11.1 |  |  |  | 11.1 | 14.0 | 4.7 | 12.6 | 11.2 | top |  |
| 18 | Sentimental Locket (276740) | 10.5 |  |  |  | 10.5 | 13.8 | 4.3 | 12.5 | 10.7 | top |  |
| 19 | Seed of Unreason (278271) | 13.3 |  |  |  | 13.3 | 13.3 | 11.6 | 13.7 | 12.8 | top |  |
| 20 | Artifact Seeker's Pendant (277202) | 11.6 |  |  |  | 11.6 | 12.4 | 12.3 | 13.6 | 11.3 | top |  |
| 21 | Sentinel's Medallion (19538) | 9.0 |  |  |  | 9.0 | 10.2 | 10.6 | 12.9 | 8.5 | top |  |
| 22 | Whisperchain Amulet (278453) | 11.2 |  |  |  | 11.2 | 11.4 | 10.0 | 12.2 | 10.8 | top |  |
| 23 | Nacreous Shell Necklace (22403) | 9.2 |  |  |  | 9.2 | 12.2 | 2.7 | 10.7 | 9.3 | top |  |
| 24 | Medallion of Grand Marshal Morris (13091) | 6.6 |  |  |  | 6.6 | 6.2 | 7.8 | 12.0 | 5.7 | guide |  |
| 25 | Mark of Fordring (15411) | 11.2 |  |  |  | 11.2 | 11.1 | 9.7 | 11.7 | 10.7 | top |  |
| 26 | Mark of Captivity (287024) | 8.7 |  |  |  | 8.7 | 8.6 | 9.2 | 11.4 | 8.2 | top |  |
| 27 | Prismatic Pendant of the Tiger (12048, suffix 697) | 8.6 |  |  |  | 8.6 | 9.5 | 9.6 | 11.4 | 8.1 | top |  |
| 29 | Shockseed Amulet (278546) | 10.8 |  |  |  | 10.8 | 10.5 | 8.8 | 11.1 | 10.0 | top |  |
| 32 | Granite Necklace of the Tiger (12036, suffix 696) | 8.2 |  |  |  | 8.2 | 9.1 | 9.1 | 10.7 | 7.8 | top |  |
| 75 | Lei of Lilies (1315) | 3.3 |  |  |  | 3.3 | 3.4 | 3.2 | 3.3 | 3.3 | unvalued: unmodelled use |  |

## shoulder (39 of 1118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 37.9 |  |  | 4.5 | 42.5 | 43.2 | 43.7 | 50.7 | 40.7 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Mantle of the Greatstag (278212) | 35.8 |  |  |  | 35.8 | 36.5 | 37.6 | 45.7 | 33.8 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 32.6 |  |  | 4.5 | 37.2 | 37.7 | 38.0 | 44.0 | 35.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Doomwarden Spaulders (278987) | 41.8 |  |  |  | 41.8 | 44.0 | 41.2 | 42.5 | 40.2 | top |  |
| 5 | Highlander's Leather Shoulders (20059) | 35.1 |  |  | 2.4 | 37.5 | 39.1 | 38.7 | 43.5 | 36.4 | top |  |
| 6 | Theramore Pauldrons (271955) | 34.5 |  |  |  | 34.5 | 36.5 | 35.6 | 43.3 | 32.5 | top |  |
| 7 | Twin Fang Mantle (278660) | 37.2 |  |  |  | 37.2 | 40.2 | 34.6 | 42.6 | 36.2 | top |  |
| 8 | Spaulders of Lost Paths (278421) | 33.6 |  |  |  | 33.6 | 37.8 | 28.5 | 40.9 | 32.4 | top |  |
| 9 | Premier Marshal's Beasthide Spaulders (272758) | 33.7 |  |  | 3.4 | 37.1 | 38.0 | 37.0 | 40.2 | 36.3 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 10 | Grovekeeper Mantle (280993) | 33.9 |  |  | 2.3 | 36.2 | 37.2 | 36.0 | 39.6 | 35.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 11 | Highlander's Lizardhide Shoulders (20060) | 33.0 |  |  | 0.8 | 33.8 | 35.0 | 34.1 | 38.0 | 32.8 | top |  |
| 12 | Feralheart Pauldrons (226798) | 30.6 |  |  | 1.5 | 32.1 | 32.7 | 32.8 | 37.9 | 30.9 | top, guide |  |
| 13 | Truestrike Shoulders (12927) | 30.5 |  |  |  | 30.5 | 35.1 | 20.4 | 33.8 | 30.2 | top, guide |  |
| 14 | Auroral Epaulets (278607) | 28.5 |  |  |  | 28.5 | 34.7 | 14.6 | 32.9 | 28.2 | top |  |
| 15 | Grovekeeper Mantle (273890) | 29.4 |  |  | 2.3 | 31.7 | 32.5 | 31.4 | 34.5 | 30.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 16 | Shadowcraft Spaulders (16708) | 24.8 |  |  | 2.5 | 27.3 | 29.7 | 28.0 | 34.4 | 26.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Feralheart Epaulets (226790) | 28.0 |  |  | 1.5 | 29.5 | 30.5 | 29.2 | 33.3 | 28.5 | top |  |
| 18 | Death's Clutch (14503) | 28.2 |  |  |  | 28.2 | 31.0 | 24.8 | 32.6 | 27.5 | top |  |
| 19 | Golden Mantle of the Dawn (19058) | 28.8 |  |  |  | 28.8 | 30.0 | 29.3 | 32.6 | 28.0 | top |  |
| 20 | Deepburn Mantle (278946) | 27.9 |  |  |  | 27.9 | 32.1 | 16.7 | 31.5 | 27.3 | top |  |
| 21 | Wyrmtongue Shoulders (13358) | 24.7 |  |  |  | 24.7 | 26.6 | 26.8 | 31.7 | 23.4 | top |  |
| 22 | Premier Beasthide Epaulets (272732) | 25.1 |  |  | 3.9 | 29.0 | 29.7 | 28.8 | 31.1 | 28.4 | top |  |
| 23 | Premier Marshal's Lunarhide Spaulders (273392) | 26.2 |  |  | 3.4 | 29.6 | 29.8 | 28.7 | 30.7 | 29.1 | top |  |
| 27 | Premier Marshal's Dreamhide Spaulders (273400) | 24.5 |  |  | 3.4 | 27.8 | 28.1 | 27.1 | 28.9 | 27.3 | top |  |
| 28 | Feralheart Spaulders (226778) | 23.6 |  |  | 1.5 | 25.1 | 28.2 | 18.1 | 27.6 | 24.7 | set partner |  |
| 29 | Stormshroud Shoulders (15058) | 24.1 |  |  | 0.7 | 24.8 | 24.7 | 23.3 | 27.9 | 24.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 35 | Grovekeeper Shoulderpads (280999) | 21.6 |  |  | 5.0 | 26.6 | 26.6 | 24.8 | 27.3 | 25.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 36 | Atal'ai Spaulders of the Bear (10783, suffix 1215) | 22.7 |  |  |  | 22.7 | 22.9 | 22.0 | 23.6 | 22.3 | guide |  |
| 42 | Defias Enforcer's Shoulderpads (276741) | 23.8 |  |  |  | 23.8 | 24.0 | 22.5 | 25.0 | 23.2 | unvalued: set not in the sim |  |
| 44 | Grovekeeper Shoulderpads (273886) | 19.0 |  |  | 5.0 | 24.1 | 24.0 | 22.4 | 24.6 | 22.9 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 60 | Grovekeeper Pauldrons (280976) | 21.0 |  |  |  | 21.0 | 21.1 | 20.1 | 21.9 | 20.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 61 | Premier Dreamhide Shoulders (273375) | 18.9 |  |  | 1.1 | 20.0 | 20.2 | 19.4 | 20.9 | 19.6 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 65 | Feralheart Mantle (226785) | 17.1 |  |  | 1.5 | 18.6 | 18.9 | 18.0 | 19.5 | 18.2 | set partner |  |
| 66 | Grovekeeper Pauldrons (273894) | 18.4 |  |  |  | 18.4 | 18.5 | 17.6 | 19.3 | 17.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 67 | Wildheart Spaulders (16718) | 15.3 |  |  | 2.5 | 17.8 | 18.1 | 17.2 | 18.6 | 17.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Mantle (16701) | 11.0 |  |  | 0.7 | 11.7 | 11.9 | 11.2 | 12.0 | 11.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Magister's Mantle (16689) | 8.4 |  |  | 0.7 | 9.1 | 9.3 | 8.6 | 9.3 | 8.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Devout Mantle (16695) | 7.7 |  |  | 0.7 | 8.4 | 8.6 | 8.0 | 8.7 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Twilight Cultist Mantle (20406) | 5.5 |  |  |  | 5.5 | 5.6 | 5.4 | 6.0 | 5.3 | unvalued: set not in the sim |  |

## back (28 of 1478 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 23.8 |  |  |  | 23.8 | 29.0 | 17.3 | 30.9 | 23.1 | top, guide |  |
| 2 | Cloak of the Unerring (278412) | 25.6 |  |  |  | 25.6 | 29.2 | 19.5 | 29.3 | 25.3 | top | yes |
| 3 | Eskhandar's Pelt (18204) | 24.1 |  |  | 2.1 | 26.2 | 29.0 | 18.1 | 28.7 | 25.7 | top |  |
| 4 | Cloak of the Verdant Conclave (278446) | 25.4 |  |  |  | 25.4 | 28.2 | 24.8 | 22.5 | 24.3 | top |  |
| 5 | Regent's Veil (278550) | 23.5 |  |  |  | 23.5 | 26.4 | 17.2 | 27.5 | 23.1 | top, current |  |
| 6 | Howler's Furs (272414) | 19.3 |  |  |  | 19.3 | 22.4 | 12.6 | 21.2 | 19.3 | top, guide |  |
| 7 | Phantom Commander Cloak (278259) | 15.7 |  |  |  | 15.7 | 17.6 | 18.0 | 22.1 | 14.6 | top |  |
| 8 | Shifting Cloak (18511) | 15.7 |  |  |  | 15.7 | 17.0 | 17.6 | 22.0 | 15.1 | top |  |
| 9 | Drape of the Black Thorn (278215) | 21.0 |  |  |  | 21.0 | 21.0 | 19.2 | 21.9 | 20.4 | top |  |
| 10 | Shroud of Bygone Thrones (278514) | 17.9 |  |  |  | 17.9 | 19.0 | 18.6 | 20.9 | 17.3 | top |  |
| 11 | Stalwart Cloak (272415) | 17.7 |  |  |  | 17.7 | 20.6 | 11.1 | 19.7 | 17.7 | top, guide |  |
| 12 | Astral Veil (278539) | 15.9 |  |  |  | 15.9 | 19.2 | 8.6 | 17.9 | 15.8 | top |  |
| 13 | Cloak of the Honor Guard (20073) | 17.0 |  |  |  | 17.0 | 17.6 | 17.1 | 18.6 | 16.6 | top |  |
| 14 | Stoneskin Gargoyle Cape (13397) | 16.2 |  |  |  | 16.2 | 16.9 | 16.6 | 18.6 | 15.7 | top, guide |  |
| 15 | Drape of the Black March (278917) | 17.2 |  |  |  | 17.2 | 16.9 | 14.8 | 18.4 | 16.3 | top |  |
| 16 | Cape of the Black Baron (13340) | 13.9 |  |  |  | 13.9 | 15.2 | 15.3 | 18.2 | 13.2 | top |  |
| 17 | Shadow Prowler's Cloak (22269) | 13.4 |  |  |  | 13.4 | 14.7 | 14.9 | 17.9 | 12.6 | top |  |
| 18 | Decayer's Drape (278270) | 14.8 |  |  |  | 14.8 | 17.6 | 7.4 | 16.4 | 14.2 | top |  |
| 19 | Fel Cape (279269) | 16.2 |  |  |  | 16.2 | 16.1 | 14.6 | 17.1 | 15.6 | top |  |
| 20 | Predator's Shroud (287044) | 14.3 |  |  |  | 14.3 | 15.2 | 15.0 | 17.0 | 13.8 | top |  |
| 21 | Chromatic Cloak (18509) | 15.0 |  |  |  | 15.0 | 15.3 | 13.7 | 16.4 | 14.5 | top |  |
| 22 | Redoubt Cloak (18495) | 12.2 |  |  |  | 12.2 | 12.1 | 12.9 | 16.4 | 11.5 | guide |  |
| 23 | Pale Moon Cloak (18734) | 14.9 |  |  |  | 14.9 | 16.3 | 12.9 | 16.1 | 14.8 | top |  |
| 24 | Premier Sergeant's Cloak (272578) | 13.4 |  |  |  | 13.4 | 14.2 | 13.9 | 15.7 | 13.0 | top |  |
| 25 | Premier Sergeant's Cloak (272698) | 13.4 |  |  |  | 13.4 | 14.2 | 13.9 | 15.7 | 13.0 | top |  |
| 28 | Phantasmal Cloak (18689) | 14.8 |  |  |  | 14.8 | 14.9 | 14.3 | 15.1 | 14.6 | top |  |
| 34 | Shroud of Domination (22337) | 14.4 |  |  |  | 14.4 | 14.6 | 13.9 | 14.6 | 14.2 | top |  |
| 40 | Cloak of Warding (18413) | 10.4 |  |  |  | 10.4 | 10.0 | 10.7 | 13.7 | 9.8 | guide |  |

## chest (33 of 1843 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Vest of the Lightless Sky (278509) | 56.7 |  |  |  | 56.7 | 61.0 | 49.2 | 65.2 | 54.7 | top |  |
| 2 | Scarletfang Vest (278935) | 54.2 |  |  |  | 54.2 | 65.0 | 44.3 | 64.0 | 52.1 | top |  |
| 3 | Dreambound Husk (278429) | 52.0 |  |  |  | 52.0 | 53.1 | 53.7 | 63.4 | 49.7 | top |  |
| 4 | Grovekeeper Armor (280988) | 47.0 |  |  | 4.5 | 51.6 | 52.5 | 52.6 | 60.7 | 49.4 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 5 | Breastplate of Bloodthirst (12757) | 50.0 |  |  |  | 50.0 | 55.5 | 45.9 | 60.5 | 48.4 | top |  |
| 6 | Tunic of the Restless (278449) | 48.1 |  |  |  | 48.1 | 54.8 | 42.7 | 60.3 | 46.4 | top |  |
| 7 | Dawn Armor (252483) | 44.9 |  |  |  | 44.9 | 50.5 | 40.6 | 58.2 | 42.5 | top |  |
| 8 | Grovekeeper Leathers (280994) | 46.1 |  |  | 2.3 | 48.4 | 50.4 | 49.3 | 55.4 | 46.7 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Feralheart Armor (226804) | 44.7 |  |  | 1.5 | 46.2 | 47.2 | 47.1 | 53.5 | 44.7 | top, guide |  |
| 10 | Timbermaw Tunic (252484) | 45.3 |  |  |  | 45.3 | 46.9 | 44.8 | 51.8 | 43.5 | top, guide |  |
| 11 | Premier Field Marshal's Beasthide Breastplate (272761) | 45.4 |  |  | 3.4 | 48.7 | 49.0 | 46.1 | 50.7 | 47.5 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 12 | Feralheart Tunic (226795) | 42.3 |  |  | 1.5 | 43.8 | 45.2 | 43.0 | 49.5 | 42.1 | top |  |
| 13 | Shadowcraft Tunic (16721) | 36.4 |  |  | 2.5 | 38.9 | 43.4 | 36.1 | 48.3 | 37.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Grovekeeper Vest (281000) | 37.5 |  |  | 5.0 | 42.5 | 46.4 | 33.1 | 45.9 | 41.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Premier Field Marshal's Lunarhide Breastplate (273395) | 38.5 |  |  | 3.4 | 41.8 | 42.0 | 39.3 | 43.8 | 40.6 | top |  |
| 16 | Songbird Blouse (13378) | 36.0 |  |  |  | 36.0 | 36.8 | 37.1 | 43.6 | 34.4 | top, guide |  |
| 17 | Tombstone Breastplate (13944) | 38.1 |  |  |  | 38.1 | 37.9 | 34.6 | 40.5 | 36.6 | top |  |
| 18 | Defias Enforcer's Chest (287020) | 33.0 |  |  |  | 33.0 | 35.0 | 34.7 | 39.9 | 31.7 | top, unvalued: set not in the sim |  |
| 19 | Ghansurok Hide Tunic (275708) | 30.9 |  |  |  | 30.9 | 32.7 | 32.8 | 38.9 | 29.1 | top |  |
| 20 | Premier Beasthide Tunic (272730) | 32.7 |  |  | 3.9 | 36.6 | 36.9 | 35.0 | 38.0 | 35.8 | top |  |
| 21 | Cadaverous Armor (14637) | 32.4 |  |  | 3.3 | 35.7 | 36.2 | 34.9 | 37.7 | 35.2 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 27 | Premier Field Marshal's Dreamhide Breastplate (273403) | 31.8 |  |  | 3.4 | 35.2 | 35.6 | 34.2 | 36.6 | 34.5 | top |  |
| 34 | Stormshroud Armor (15056) | 29.8 |  |  | 0.7 | 30.5 | 30.1 | 27.5 | 34.5 | 29.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 49 | Grovekeeper Chestguard (280974) | 29.1 |  |  |  | 29.1 | 29.3 | 27.8 | 30.4 | 28.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 54 | Feralheart Embrace (226783) | 26.5 |  |  | 1.5 | 28.0 | 28.1 | 27.1 | 29.5 | 27.4 | set partner |  |
| 59 | Premier Dreamhide Tunic (273380) | 24.9 |  |  | 1.1 | 26.0 | 26.3 | 25.2 | 27.2 | 25.5 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 61 | Feralheart Vest (226776) | 24.2 |  |  | 1.5 | 25.7 | 25.9 | 23.9 | 26.6 | 24.4 | set partner |  |
| 65 | Wildheart Vest (16706) | 21.4 |  |  | 2.5 | 23.8 | 24.2 | 23.0 | 25.0 | 23.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Dreadmist Robe (16700) | 15.7 |  |  | 0.7 | 16.5 | 16.7 | 15.3 | 16.7 | 15.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | The Postmaster's Tunic (13388) | 12.9 |  |  | 2.0 | 14.9 | 15.2 | 14.3 | 15.3 | 14.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 132 | Devout Robe (16690) | 13.1 |  |  | 0.7 | 13.8 | 14.1 | 13.2 | 14.2 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Magister's Robes (16688) | 11.8 |  |  | 0.7 | 12.6 | 12.9 | 11.9 | 12.9 | 12.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Twilight Cultist Robe (20407) | 7.3 |  |  |  | 7.3 | 7.4 | 7.1 | 8.0 | 7.1 | unvalued: set not in the sim |  |

## wrist (32 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 33.2 |  |  |  | 33.2 | 38.2 | 26.7 | 38.7 | 32.3 | top | yes |
| 2 | Nightwarden Bindings (278977) | 29.7 |  |  |  | 29.7 | 35.6 | 21.9 | 37.7 | 28.8 | top, current |  |
| 3 | Stillwind's Bindings (278502) | 25.4 |  |  |  | 25.4 | 29.6 | 20.4 | 31.6 | 24.6 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 22.9 |  |  |  | 22.9 | 24.6 | 24.5 | 28.5 | 21.9 | top |  |
| 5 | Astral Bindings (278300) | 26.5 |  |  |  | 26.5 | 28.1 | 26.1 | 26.3 | 25.5 | top |  |
| 6 | Bands of the Abyss (278435) | 20.8 |  |  |  | 20.8 | 22.4 | 22.3 | 26.0 | 19.9 | top |  |
| 7 | Premier Knight-Captain's Beasthide Bracers (272754) | 23.5 |  |  |  | 23.5 | 24.3 | 23.6 | 25.9 | 22.9 | top |  |
| 8 | Forest Stalker's Bracers (19589) | 19.9 |  |  |  | 19.9 | 21.4 | 21.3 | 24.8 | 19.0 | top |  |
| 9 | Feralheart Wristguards (226796) | 19.5 |  |  | 1.5 | 21.0 | 21.5 | 21.5 | 24.5 | 20.3 | top, guide |  |
| 10 | Blackmist Armguards (12966) | 21.2 |  |  |  | 21.2 | 24.4 | 14.6 | 23.6 | 21.1 | top, guide |  |
| 11 | Feralheart Bands (226788) | 18.1 |  |  | 1.5 | 19.6 | 20.4 | 19.9 | 22.1 | 19.0 | top |  |
| 12 | Bracers of the Eclipse (18375) | 18.7 |  |  |  | 18.7 | 19.8 | 19.4 | 21.9 | 18.1 | top |  |
| 13 | Shadowcraft Bracers (16710) | 14.8 |  |  | 2.5 | 17.3 | 18.5 | 18.7 | 21.7 | 16.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Wristguards of Renown (22204) | 18.1 |  |  |  | 18.1 | 19.1 | 18.8 | 21.2 | 17.5 | top |  |
| 15 | Dreamsap Wristguards (278542) | 17.8 |  |  |  | 17.8 | 20.9 | 11.1 | 20.0 | 17.6 | top |  |
| 16 | Yeti Hide Bracers (19113) | 18.1 |  |  |  | 18.1 | 18.9 | 18.6 | 20.7 | 17.5 | top |  |
| 17 | Deepfury Bracers (13120) | 15.4 |  |  |  | 15.4 | 16.6 | 16.7 | 19.8 | 14.6 | top |  |
| 18 | Magistrate's Cuffs (18726) | 14.9 |  |  |  | 14.9 | 14.8 | 15.5 | 19.3 | 14.0 | top |  |
| 19 | Malefic Bracers (18700) | 15.3 |  |  |  | 15.3 | 15.8 | 15.9 | 18.5 | 14.7 | top, guide |  |
| 20 | Premier Beasthide Armsplints (272707) | 16.6 |  |  |  | 16.6 | 17.1 | 16.6 | 18.2 | 16.2 | top |  |
| 21 | Warpwood Bracers (270124) | 15.0 |  |  |  | 15.0 | 15.9 | 15.7 | 18.1 | 14.3 | top |  |
| 22 | Black Court Bindings (279047) | 14.9 |  |  |  | 14.9 | 17.8 | 8.3 | 16.8 | 14.8 | top |  |
| 27 | Moonwake Bands (278210) | 14.3 |  |  |  | 14.3 | 17.2 | 7.8 | 16.2 | 14.3 | top |  |
| 29 | Premier Knight-Captain's Lunarhide Bracers (273389) | 16.0 |  |  |  | 16.0 | 16.3 | 15.5 | 16.6 | 15.7 | top |  |
| 32 | Premier Knight-Captain's Dreamhide Bracers (273397) | 15.7 |  |  |  | 15.7 | 16.0 | 15.2 | 16.2 | 15.4 | top |  |
| 34 | Wild Wristguards (275739) | 15.6 |  |  |  | 15.6 | 15.8 | 15.1 | 16.1 | 15.3 | top |  |
| 50 | Feralheart Wraps (226775) | 10.3 |  |  | 1.5 | 11.8 | 12.0 | 11.4 | 12.3 | 11.6 | set partner |  |
| 51 | Feralheart Bindings (226782) | 10.3 |  |  | 1.5 | 11.8 | 12.0 | 11.4 | 12.3 | 11.5 | set partner |  |
| 54 | Wildheart Bracers (16714) | 9.2 |  |  | 2.5 | 11.6 | 11.8 | 11.2 | 12.0 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Dreadmist Bracers (16703) | 6.8 |  |  | 0.7 | 7.5 | 7.7 | 7.2 | 7.6 | 7.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Devout Bracers (16697) | 5.8 |  |  | 0.7 | 6.5 | 6.6 | 6.2 | 6.6 | 6.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Magister's Bindings (16683) | 5.7 |  |  | 0.7 | 6.4 | 6.5 | 5.8 | 6.4 | 6.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (38 of 1178 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 44.8 |  |  |  | 44.8 | 49.2 | 44.5 | 43.3 | 42.9 | top |  |
| 2 | Gloves of Bitter Service (278464) | 42.6 |  |  |  | 42.6 | 47.1 | 35.5 | 47.1 | 41.2 | top |  |
| 3 | Gloves of Stolen Divinity (280209) | 37.0 |  |  |  | 37.0 | 38.7 | 37.3 | 44.2 | 35.2 | top |  |
| 4 | Grovekeeper Gauntlets (280991) | 37.8 |  |  | 4.5 | 42.4 | 44.1 | 41.7 | 43.2 | 40.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 5 | Godhunter Grips (278390) | 36.0 |  |  |  | 36.0 | 39.2 | 34.1 | 42.6 | 34.9 | top |  |
| 6 | Mooncrusher Handguards (278924) | 39.0 |  |  |  | 39.0 | 40.9 | 38.3 | 39.4 | 37.6 | top |  |
| 7 | Premier Lieutenant Commander's Beasthide Gauntlets (272757) | 33.0 |  |  | 3.4 | 36.4 | 37.4 | 36.6 | 39.8 | 35.6 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 8 | Theramore Gloves (271948) | 31.8 |  |  |  | 31.8 | 34.2 | 34.1 | 39.7 | 30.4 | top |  |
| 9 | Songwood Grasps (278941) | 32.8 |  |  |  | 32.8 | 39.2 | 20.0 | 37.0 | 32.4 | top |  |
| 10 | Grovekeeper Gauntlets (273897) | 32.3 |  |  | 4.5 | 36.9 | 38.3 | 36.2 | 37.4 | 35.6 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 11 | Grovekeeper Mitts (280997) | 31.1 |  |  | 2.3 | 33.3 | 34.8 | 34.0 | 38.2 | 32.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Feralheart Grips (226802) | 27.7 |  |  | 1.5 | 29.2 | 29.7 | 30.5 | 37.1 | 28.2 | top, guide |  |
| 13 | Theramore Gloves (271949) | 27.4 |  |  |  | 27.4 | 29.4 | 29.4 | 34.2 | 26.2 | top |  |
| 14 | Grovekeeper Mitts (273889) | 27.1 |  |  | 2.3 | 29.4 | 30.7 | 30.0 | 33.6 | 28.4 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Devilsaur Gauntlets (15063) | 24.4 |  |  | 6.8 | 31.2 | 31.2 | 29.3 | 32.5 | 30.4 | top |  |
| 16 | Vaelorian's Clutches (278264) | 26.7 |  |  |  | 26.7 | 28.3 | 28.0 | 32.1 | 25.7 | top |  |
| 17 | Timbermaw Brawlers (19049) | 27.7 |  |  |  | 27.7 | 29.1 | 28.5 | 32.1 | 26.8 | top |  |
| 18 | Quickdraw Gloves (18377) | 23.9 |  |  |  | 23.9 | 24.5 | 25.2 | 31.3 | 22.7 | top |  |
| 19 | Premier Beasthide Gloves (272709) | 23.4 |  |  | 3.9 | 27.3 | 28.0 | 27.4 | 29.6 | 26.7 | top |  |
| 20 | Shadowcraft Gloves (16712) | 22.6 |  |  | 2.5 | 25.1 | 26.4 | 26.1 | 29.5 | 24.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Slaghide Gauntlets of the Tiger (13258, suffix 710) | 24.5 |  |  |  | 24.5 | 25.7 | 25.4 | 29.1 | 23.6 | guide |  |
| 21 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 24.4 |  |  |  | 24.4 | 25.7 | 25.5 | 29.3 | 23.5 | top |  |
| 22 | Feralheart Fists (226793) | 23.6 |  |  | 1.5 | 25.1 | 26.3 | 25.7 | 28.8 | 24.3 | top |  |
| 25 | Stormshroud Gloves (21278) | 23.3 |  |  | 0.7 | 24.0 | 26.8 | 16.0 | 27.1 | 23.3 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 27 | Cadaverous Gloves (14640) | 22.5 |  |  | 3.3 | 25.8 | 26.1 | 25.1 | 26.6 | 25.4 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 28 | Grovekeeper Handguards (280965) | 25.0 |  |  |  | 25.0 | 24.8 | 22.7 | 26.3 | 23.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 29 | Premier Lieutenant Commander's Lunarhide Gauntlets (273391) | 22.0 |  |  | 3.4 | 25.4 | 25.7 | 24.7 | 26.2 | 25.0 | top |  |
| 31 | Premier Lieutenant Commander's Dreamhide Gauntlets (273399) | 21.4 |  |  | 3.4 | 24.7 | 25.1 | 24.0 | 25.5 | 24.3 | set partner |  |
| 35 | Grovekeeper Grips (281003) | 18.9 |  |  | 5.0 | 23.9 | 24.0 | 23.0 | 24.6 | 23.3 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 38 | Grovekeeper Handguards (273893) | 22.7 |  |  |  | 22.7 | 22.5 | 20.5 | 23.9 | 21.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Grovekeeper Grips (273885) | 16.6 |  |  | 5.0 | 21.6 | 21.7 | 20.8 | 22.2 | 21.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 61 | Dreadmist Wraps (16705) | 16.2 |  |  | 0.7 | 16.9 | 19.9 | 10.2 | 18.7 | 16.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Premier Dreamhide Gloves (273377) | 16.6 |  |  | 1.1 | 17.7 | 17.9 | 17.1 | 18.4 | 17.3 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 78 | Feralheart Hands (226777) | 14.1 |  |  | 1.5 | 15.6 | 15.8 | 15.1 | 16.3 | 15.3 | set partner |  |
| 81 | Feralheart Gauntlets (226784) | 13.8 |  |  | 1.5 | 15.3 | 15.5 | 14.8 | 16.0 | 14.9 | set partner |  |
| 95 | Wildheart Gloves (16717) | 10.1 |  |  | 2.5 | 12.6 | 12.7 | 12.2 | 13.3 | 12.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Magister's Gloves (16684) | 7.8 |  |  | 0.7 | 8.5 | 8.7 | 8.1 | 8.7 | 8.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Gloves (16692) | 7.7 |  |  | 0.7 | 8.5 | 8.6 | 8.1 | 8.7 | 8.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (32 of 973 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 35.0 |  |  |  | 35.0 | 36.7 | 38.8 | 49.2 | 32.5 | top, current | yes |
| 2 | Lover's Guile (278965) | 38.0 |  |  |  | 38.0 | 43.3 | 32.0 | 46.1 | 36.9 | top |  |
| 3 | Moonsplitter Cord (278308) | 32.8 |  |  |  | 32.8 | 37.5 | 27.2 | 42.0 | 31.2 | top |  |
| 4 | Shifter's Belt (272396) | 28.8 |  |  |  | 28.8 | 31.0 | 30.9 | 35.8 | 27.6 | top, guide |  |
| 5 | Feralheart Waistguard (226797) | 26.9 |  |  | 1.5 | 28.4 | 29.1 | 29.7 | 35.3 | 27.1 | top, guide |  |
| 6 | Winterhide Cinch (278616) | 32.6 |  |  |  | 32.6 | 34.4 | 29.8 | 29.8 | 31.6 | top |  |
| 7 | Premier Knight-Captain's Beasthide Waistguard (272756) | 30.0 |  |  |  | 30.0 | 31.1 | 30.2 | 33.2 | 29.2 | top |  |
| 8 | Feralheart Girdle (226789) | 26.5 |  |  | 1.5 | 28.0 | 31.0 | 23.9 | 32.3 | 27.3 | top, guide |  |
| 9 | Might of the Timbermaw (19044) | 26.4 |  |  |  | 26.4 | 27.8 | 27.2 | 30.6 | 25.5 | top |  |
| 10 | Highlander's Leather Girdle (20045) | 26.0 |  |  | 2.4 | 28.4 | 28.4 | 26.4 | 29.8 | 27.6 | top |  |
| 11 | Wildkeeper's Cord (278204) | 25.2 |  |  |  | 25.2 | 29.7 | 15.2 | 28.3 | 25.0 | top |  |
| 12 | Shadowcraft Belt (16713) | 21.5 |  |  | 2.5 | 23.9 | 25.2 | 25.0 | 28.2 | 23.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Veilpiercer Girdle (280070) | 20.4 |  |  |  | 20.4 | 20.8 | 22.1 | 28.2 | 19.0 | top |  |
| 14 | Vosh'gajin's Strand (13962) | 21.7 |  |  |  | 21.7 | 21.3 | 21.0 | 27.9 | 20.6 | top |  |
| 15 | Girdle of Beastial Fury (11686) | 23.7 |  |  |  | 23.7 | 23.9 | 23.9 | 27.6 | 22.9 | top |  |
| 16 | Cloudrunner Girdle (13252) | 23.0 |  |  |  | 23.0 | 24.1 | 23.9 | 27.5 | 22.1 | top, guide |  |
| 17 | Belt of the Trickster (22325) | 20.6 |  |  |  | 20.6 | 22.4 | 22.7 | 27.1 | 19.5 | top |  |
| 18 | Serpentine Sash (13118) | 22.7 |  |  |  | 22.7 | 24.0 | 23.7 | 27.0 | 21.9 | top |  |
| 19 | Cadaverous Belt (14636) | 22.0 |  |  | 3.3 | 25.3 | 25.7 | 24.8 | 26.7 | 25.1 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 20 | Dinosaur Hide Belt (287040) | 22.2 |  |  |  | 22.2 | 23.1 | 23.0 | 26.2 | 21.5 | top, guide |  |
| 22 | Frostbite Girdle (14502) | 21.4 |  |  |  | 21.4 | 22.7 | 22.6 | 26.0 | 20.5 | top |  |
| 23 | Stormpike Leather Girdle (19093) | 22.7 |  |  |  | 22.7 | 23.7 | 23.2 | 25.9 | 22.0 | top |  |
| 24 | Premier Beasthide Girdle (272711) | 22.5 |  |  |  | 22.5 | 23.3 | 22.6 | 24.7 | 22.0 | top |  |
| 28 | Highlander's Leather Girdle (20115) | 21.4 |  |  |  | 21.4 | 21.3 | 19.6 | 22.7 | 20.7 | top |  |
| 31 | Feralheart Sash (226772) | 19.4 |  |  | 1.5 | 20.9 | 20.9 | 18.9 | 22.1 | 20.1 | set partner |  |
| 32 | Highlander's Lizardhide Girdle (20046) | 19.6 |  |  | 0.8 | 20.3 | 20.2 | 18.3 | 21.6 | 19.5 | set partner |  |
| 36 | Hivethrasher's Girdle (275614) | 18.8 |  |  |  | 18.8 | 19.4 | 19.0 | 21.2 | 18.1 | guide |  |
| 62 | Feralheart Cord (226780) | 13.9 |  |  | 1.5 | 15.4 | 15.6 | 14.9 | 16.0 | 15.0 | set partner |  |
| 72 | Wildheart Belt (16716) | 12.1 |  |  | 2.5 | 14.6 | 14.8 | 14.0 | 15.1 | 14.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Belt (16702) | 8.0 |  |  | 0.7 | 8.7 | 8.9 | 8.2 | 8.8 | 8.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Magister's Belt (16685) | 6.8 |  |  | 0.7 | 7.5 | 7.7 | 6.9 | 7.5 | 7.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Belt (16696) | 6.0 |  |  | 0.7 | 6.7 | 6.9 | 6.3 | 6.8 | 6.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (39 of 1323 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 47.1 |  |  | 4.5 | 51.6 | 52.9 | 53.3 | 61.9 | 49.4 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Greatbear Legguards (278958) | 49.4 |  |  |  | 49.4 | 52.3 | 50.5 | 55.2 | 47.2 | top, current | yes |
| 3 | Nightsaber Leggings (279488) | 44.6 |  |  |  | 44.6 | 49.9 | 40.6 | 54.9 | 43.1 | top |  |
| 4 | Leggings of the White Summit (278319) | 50.9 |  |  |  | 50.9 | 54.9 | 40.3 | 54.8 | 50.0 | top |  |
| 5 | Grovekeeper Leggings (273896) | 40.3 |  |  | 4.5 | 44.9 | 45.9 | 46.3 | 53.6 | 43.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 6 | Dusksong Dungarees (278294) | 48.7 |  |  |  | 48.7 | 53.2 | 49.2 | 53.5 | 46.4 | top |  |
| 7 | Sentinel's Leather Pants (22749) | 43.7 |  |  |  | 43.7 | 45.8 | 44.6 | 53.0 | 41.6 | top |  |
| 8 | Premier Marshal's Beasthide Legguards (272759) | 43.4 |  |  | 3.4 | 46.8 | 48.0 | 47.2 | 52.5 | 46.0 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 9 | Leggings of Forgotten Duty (278248) | 43.9 |  |  |  | 43.9 | 44.7 | 44.3 | 50.5 | 42.0 | top |  |
| 10 | Feralheart Legguards (226799) | 39.8 |  |  | 1.5 | 41.3 | 42.1 | 42.5 | 49.7 | 39.6 | top, guide |  |
| 11 | Grovekeeper Kilt (280995) | 41.7 |  |  | 2.3 | 44.0 | 45.6 | 44.3 | 49.2 | 42.6 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Plaguehound Leggings (18736) | 35.7 |  |  |  | 35.7 | 41.0 | 32.2 | 46.3 | 34.2 | top |  |
| 13 | Sentinel's Lizardhide Pants (22750) | 39.7 |  |  |  | 39.7 | 40.9 | 39.4 | 43.3 | 38.8 | top |  |
| 14 | Grovekeeper Kilt (273888) | 36.5 |  |  | 2.3 | 38.8 | 40.1 | 38.9 | 43.2 | 37.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Blademaster Leggings (12963) | 36.2 |  |  |  | 36.2 | 39.1 | 28.4 | 42.7 | 35.8 | top |  |
| 16 | Warbear Woolies (15065) | 36.6 |  |  |  | 36.6 | 38.5 | 37.7 | 42.2 | 35.5 | top, guide |  |
| 17 | Devilsaur Leggings (15062) | 33.2 |  |  | 6.8 | 40.0 | 40.2 | 37.8 | 41.7 | 39.0 | top |  |
| 18 | Premier Marshal's Lunarhide Legguards (273393) | 36.0 |  |  | 3.4 | 39.4 | 39.5 | 36.9 | 41.1 | 38.2 | top |  |
| 19 | Warstrife Leggings (11821) | 32.1 |  |  |  | 32.1 | 32.7 | 33.4 | 40.4 | 31.0 | top, guide |  |
| 20 | Shadowcraft Pants (16709) | 28.5 |  |  | 2.5 | 31.0 | 33.1 | 33.2 | 38.6 | 29.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Premier Beasthide Leggings (272731) | 30.9 |  |  | 3.9 | 34.8 | 35.5 | 34.7 | 37.9 | 34.2 | top |  |
| 23 | Dreadspun Legwraps (278934) | 32.8 |  |  |  | 32.8 | 37.5 | 21.7 | 36.8 | 32.2 | top |  |
| 24 | Feralheart Trousers (226791) | 31.9 |  |  | 1.5 | 33.4 | 34.6 | 33.5 | 37.0 | 32.5 | top |  |
| 25 | Cadaverous Leggings (14638) | 31.4 |  |  | 3.3 | 34.7 | 35.2 | 34.0 | 36.5 | 34.3 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 26 | Defias Enforcer's Legguards (276746) | 27.6 |  |  |  | 27.6 | 32.2 | 23.0 | 35.5 | 26.6 | unvalued: set not in the sim |  |
| 28 | Premier Marshal's Dreamhide Legguards (273401) | 30.7 |  |  | 3.4 | 34.1 | 34.5 | 33.1 | 35.3 | 33.5 | set partner |  |
| 35 | Grovekeeper Trousers (281001) | 26.5 |  |  | 5.0 | 31.5 | 31.7 | 30.3 | 32.6 | 30.7 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 39 | Stormshroud Pants (15057) | 27.4 |  |  | 0.7 | 28.1 | 27.7 | 25.2 | 31.9 | 27.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 51 | Grovekeeper Trousers (273884) | 22.9 |  |  | 5.0 | 28.0 | 28.1 | 26.9 | 28.9 | 27.2 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 58 | Wildheart Kilt (16719) | 24.4 |  |  | 2.5 | 26.9 | 27.3 | 26.0 | 27.8 | 26.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Grovekeeper Legguards (280971) | 26.5 |  |  |  | 26.5 | 26.7 | 25.3 | 27.6 | 25.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 71 | Premier Dreamhide Leggings (273373) | 22.9 |  |  | 1.1 | 24.0 | 24.4 | 23.3 | 25.0 | 23.6 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 77 | Grovekeeper Legguards (273892) | 22.9 |  |  |  | 22.9 | 23.0 | 21.9 | 23.8 | 22.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 83 | Feralheart Pants (226787) | 20.5 |  |  | 1.5 | 22.0 | 22.3 | 21.2 | 23.0 | 21.4 | set partner |  |
| 85 | Feralheart Kilt (226779) | 19.8 |  |  | 1.5 | 21.3 | 21.6 | 20.6 | 22.4 | 20.8 | set partner |  |
| 92 | Magister's Leggings (16687) | 17.5 |  |  | 0.7 | 18.2 | 21.1 | 12.1 | 20.1 | 18.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | The Postmaster's Trousers (13389) | 11.5 |  |  | 2.0 | 13.5 | 13.8 | 13.0 | 13.8 | 13.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 128 | Dreadmist Leggings (16699) | 12.4 |  |  | 0.7 | 13.1 | 13.4 | 12.6 | 13.5 | 12.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Devout Skirt (16694) | 11.4 |  |  | 0.7 | 12.2 | 12.4 | 11.7 | 12.5 | 11.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (39 of 1118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 37.5 |  |  | 4.5 | 42.0 | 44.2 | 37.0 | 48.6 | 40.8 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Ashleaf Treads (278409) | 40.9 |  |  |  | 40.9 | 44.4 | 33.5 | 48.1 | 39.8 | top |  |
| 3 | Stillwater Striders (278930) | 34.8 |  |  |  | 34.8 | 36.8 | 35.7 | 43.3 | 32.9 | top |  |
| 4 | Grovekeeper Treads (273899) | 32.8 |  |  | 4.5 | 37.4 | 39.2 | 32.9 | 43.1 | 36.3 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 5 | Grovekeeper Sandals (280996) | 33.4 |  |  | 2.3 | 35.7 | 37.4 | 36.9 | 42.0 | 34.2 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 6 | Foreststalker Treads (278480) | 33.9 |  |  |  | 33.9 | 35.5 | 34.3 | 41.0 | 32.2 | top |  |
| 7 | Drudge Boots (21532) | 35.0 |  |  |  | 35.0 | 36.1 | 35.5 | 40.3 | 33.4 | top |  |
| 8 | Grovewalker Treads (278211) | 31.7 |  |  |  | 31.7 | 36.4 | 27.1 | 39.6 | 30.6 | top |  |
| 9 | Premier Knight-Champion's Beasthide Boots (272768) | 32.5 |  |  | 3.4 | 35.8 | 37.0 | 36.0 | 39.3 | 35.0 | top, unvalued: Field Marshal's Sanctuary: 3 piece bonus not modelled |  |
| 10 | Boots of Hidden Tracks (278503) | 30.0 |  |  |  | 30.0 | 32.5 | 32.8 | 39.0 | 28.4 | top |  |
| 11 | Summitrider Footpads (278274) | 32.8 |  |  |  | 32.8 | 38.5 | 20.0 | 36.7 | 32.5 | top |  |
| 12 | Grovekeeper Sandals (273891) | 29.0 |  |  | 2.3 | 31.3 | 32.8 | 32.3 | 36.7 | 30.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Feralheart Treads (226803) | 29.9 |  |  | 1.5 | 31.4 | 32.2 | 31.9 | 35.8 | 30.5 | top, guide |  |
| 14 | Grovekeeper Stompers (281002) | 26.5 |  |  | 5.0 | 31.5 | 34.5 | 24.3 | 34.0 | 31.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Shadowcraft Boots (16711) | 24.0 |  |  | 2.5 | 26.5 | 29.1 | 26.5 | 33.3 | 25.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Boots of Ferocity (22472) | 26.8 |  |  |  | 26.8 | 27.5 | 27.9 | 33.3 | 25.5 | top, guide |  |
| 17 | Highlander's Leather Boots (20052) | 26.0 |  |  | 2.4 | 28.4 | 29.5 | 29.1 | 32.5 | 27.6 | top |  |
| 18 | Dunestalker's Boots (20715) | 26.0 |  |  |  | 26.0 | 27.7 | 27.6 | 31.9 | 24.9 | top |  |
| 19 | Ash Covered Boots (18716) | 23.8 |  |  |  | 23.8 | 24.8 | 25.4 | 31.3 | 22.9 | top, guide |  |
| 20 | Premier Beasthide Footwraps (272705) | 25.0 |  |  | 3.9 | 28.9 | 29.7 | 28.8 | 31.2 | 28.3 | top |  |
| 21 | Feralheart Walkers (226794) | 26.0 |  |  | 1.5 | 27.5 | 28.7 | 27.9 | 31.2 | 26.7 | top |  |
| 22 | Grovekeeper Stompers (273887) | 23.5 |  |  | 5.0 | 28.5 | 31.1 | 22.0 | 30.7 | 28.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 23 | Dawn Treaders (19052) | 26.1 |  |  |  | 26.1 | 27.5 | 27.1 | 30.6 | 25.2 | top |  |
| 27 | Highlander's Lizardhide Boots (20053) | 24.6 |  |  | 0.8 | 25.3 | 26.2 | 25.5 | 28.3 | 24.7 | set partner |  |
| 29 | Cadaverous Walkers (14641) | 23.6 |  |  | 3.3 | 26.8 | 27.1 | 26.2 | 27.7 | 26.4 | top, guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 31 | Premier Knight-Champion's Lunarhide Boots (273396) | 23.3 |  |  | 3.4 | 26.7 | 27.0 | 25.9 | 27.5 | 26.2 | top |  |
| 33 | Premier Knight-Champion's Dreamhide Boots (273404) | 22.6 |  |  | 3.4 | 26.0 | 26.3 | 25.2 | 26.9 | 25.5 | set partner |  |
| 58 | Defias Enforcer's Prowlers (287021) | 20.8 |  |  |  | 20.8 | 21.1 | 20.2 | 21.6 | 20.5 | unvalued: set not in the sim |  |
| 63 | Grovekeeper Boots (280967) | 19.9 |  |  |  | 19.9 | 20.0 | 18.9 | 20.6 | 19.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 70 | Premier Dreamhide Footwraps (273379) | 17.5 |  |  | 1.1 | 18.7 | 18.9 | 18.1 | 19.4 | 18.3 | unvalued: Lieutenant Commander's Refuge: 4 piece bonus not modelled |  |
| 74 | Feralheart Galoshes (226774) | 16.0 |  |  | 1.5 | 17.5 | 17.7 | 16.9 | 18.3 | 17.1 | set partner |  |
| 75 | Feralheart Sandals (226781) | 15.9 |  |  | 1.5 | 17.4 | 17.7 | 16.9 | 18.3 | 17.0 | set partner |  |
| 76 | Grovekeeper Boots (273895) | 17.5 |  |  |  | 17.5 | 17.6 | 16.6 | 18.1 | 16.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 77 | Wildheart Boots (16715) | 14.4 |  |  | 2.5 | 16.9 | 17.1 | 16.4 | 17.7 | 16.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | The Postmaster's Treads (13391) | 10.6 |  |  | 2.0 | 12.6 | 12.8 | 12.1 | 12.8 | 12.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 106 | Dreadmist Sandals (16704) | 11.3 |  |  | 0.7 | 12.0 | 12.2 | 11.6 | 12.3 | 11.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Devout Sandals (16691) | 8.7 |  |  | 0.7 | 9.4 | 9.5 | 9.0 | 9.7 | 9.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Magister's Boots (16682) | 8.0 |  |  | 0.7 | 8.8 | 8.9 | 8.4 | 9.0 | 8.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Stormcloth Boots (10039) | 7.6 |  |  |  | 7.6 | 7.7 | 7.4 | 7.9 | 7.5 | unvalued: set not in the sim |  |

## finger (37 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 23.2 |  |  |  | 23.2 | 29.0 | 14.3 | 29.2 | 22.8 | top | yes |
| 2 | Gloomrunner's Ring (278426) | 19.4 |  |  |  | 19.4 | 24.8 | 11.2 | 25.1 | 19.1 | top, current | yes |
| 3 | Ring of Last Light (278311) | 20.1 |  |  |  | 20.1 | 22.3 | 13.4 | 21.8 | 19.7 | top |  |
| 4 | Warden's Signet of Ferocity (275981) | 18.6 |  |  |  | 18.6 | 21.7 | 11.9 | 20.0 | 18.7 | top |  |
| 5 | Don Julio's Band (19325) | 19.0 |  |  |  | 19.0 | 21.7 | 11.1 | 21.0 | 18.6 | top, guide |  |
| 6 | Band of the Better Half (284716) | 18.4 |  |  |  | 18.4 | 20.7 | 17.2 | 12.9 | 18.2 | top |  |
| 7 | The Uncertain Circle (278945) | 17.0 |  |  |  | 17.0 | 20.2 | 18.4 | 18.2 | 16.1 | top |  |
| 8 | Watcher's Signet of Ferocity (275976) | 16.9 |  |  |  | 16.9 | 20.1 | 10.3 | 18.4 | 17.1 | top |  |
| 9 | Cutthroat's Signet (272408) | 14.8 |  |  |  | 14.8 | 18.8 | 9.9 | 20.0 | 14.4 | top, guide |  |
| 10 | Nordrassil's Ward (279518) | 14.8 |  |  |  | 14.8 | 14.5 | 15.5 | 19.1 | 14.1 | top, current |  |
| 11 | Ring of Root and Star (278506) | 16.4 |  |  |  | 16.4 | 18.3 | 15.8 | 13.5 | 15.8 | top |  |
| 12 | Tracker's Signet of Ferocity (275972) | 15.1 |  |  |  | 15.1 | 18.2 | 8.6 | 16.6 | 15.2 | top |  |
| 13 | Warden's Signet of Vigilance (275984) | 15.7 |  |  |  | 15.7 | 17.3 | 15.9 | 15.6 | 14.8 | top, guide |  |
| 14 | Initiate's Signet of Ferocity (275968) | 14.0 |  |  |  | 14.0 | 17.0 | 7.5 | 15.5 | 14.1 | top |  |
| 15 | Watcher's Signet of Vigilance (275980) | 14.7 |  |  |  | 14.7 | 16.2 | 14.9 | 14.6 | 13.8 | top |  |
| 16 | Blackstone Ring (17713) | 12.7 |  |  |  | 12.7 | 15.7 | 6.2 | 14.2 | 12.8 | top |  |
| 17 | Ring of Awareness (272409) | 10.6 |  |  |  | 10.6 | 10.4 | 11.6 | 15.5 | 9.8 | top, guide |  |
| 18 | Band of the Bound Wyrm (278395) | 11.5 |  |  |  | 11.5 | 15.2 | 3.2 | 13.5 | 11.6 | top |  |
| 19 | Tracker's Signet of Vigilance (275975) | 13.6 |  |  |  | 13.6 | 15.2 | 13.7 | 12.9 | 12.8 | top |  |
| 20 | Tarnished Elven Ring (18500) | 10.8 |  |  |  | 10.8 | 14.3 | 5.3 | 15.1 | 10.5 | top |  |
| 21 | Signet of Darkhallow (278981) | 11.6 |  |  |  | 11.6 | 15.1 | 3.3 | 13.2 | 11.4 | top |  |
| 22 | Protector's Band (19514) | 12.1 |  |  |  | 12.1 | 13.1 | 13.0 | 14.8 | 11.7 | top |  |
| 23 | Myrmidon's Signet (2246) | 13.1 |  |  |  | 13.1 | 13.8 | 13.6 | 14.8 | 12.9 | top |  |
| 24 | Basaltus' Seal (278269) | 11.5 |  |  |  | 11.5 | 11.4 | 12.0 | 14.6 | 10.9 | top |  |
| 26 | Drakeclaw Band of the Tiger (10795, suffix 694) | 9.4 |  |  |  | 9.4 | 10.1 | 10.9 | 14.2 | 8.7 | top |  |
| 27 | Loop of Lingering Echoes (278433) | 13.7 |  |  |  | 13.7 | 13.7 | 11.9 | 14.1 | 13.2 | top |  |
| 28 | Band of the Steadfast Hero (22331) | 10.0 |  |  |  | 10.0 | 9.9 | 10.7 | 13.8 | 9.4 | guide |  |
| 29 | Initiate's Signet of Vigilance (275971) | 11.9 |  |  |  | 11.9 | 13.5 | 11.8 | 10.7 | 11.2 | top |  |
| 30 | Magma Forged Band (22255) | 10.0 |  |  |  | 10.0 | 11.0 | 11.1 | 13.0 | 9.5 | top |  |
| 31 | Nighthunt Signet (278547) | 10.8 |  |  |  | 10.8 | 11.7 | 11.5 | 12.9 | 10.4 | top |  |
| 44 | Band of Flesh (13373) | 10.0 |  |  |  | 10.0 | 10.3 | 10.1 | 10.8 | 9.9 | guide |  |
| 53 | Ring of Demonic Potency (18315) | 6.3 |  |  |  | 6.3 | 6.1 | 7.1 | 10.1 | 5.7 | guide |  |
| 60 | Ouroboros Ring (260216) | 9.8 |  |  |  | 9.8 | 9.7 | 9.5 | 9.8 | 9.8 | guide |  |
| 81 | Naglering (11669) | 6.9 | -1.1 |  |  | 5.7 | 5.5 | 6.3 | 8.5 | 5.3 | guide |  |
| 89 | Ring of Protection (15855) | 6.6 |  |  |  | 6.6 | 6.4 | 6.4 | 6.8 | 6.6 | guide |  |
| 108 | The Postmaster's Seal (13392) | 2.0 |  |  | 2.0 | 4.0 | 4.1 | 4.0 | 4.0 | 4.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 161 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (56 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 16.9 |  |  | 16.9 | 16.9 | 16.9 | 16.9 | 16.9 | top, guide |  |
| 2 | Adaptive Combat Assistant (272437) | 6.6 | 6.4 |  |  | 13.0 | 14.9 | 12.2 | 8.1 | 12.8 | top, guide |  |
| 3 | Blackhand's Breadth (13965) | 6.1 | 7.5 |  |  | 13.6 | 13.4 | 12.2 | 14.2 | 13.2 | top |  |
| 4 | Cannonball Runner (13382) | 3.4 | 9.2 |  |  | 12.5 | 14.0 | 9.4 | 13.3 | 12.6 | top, guide |  |
| 5 | Seed of Eternity (278208) | 7.6 |  |  |  | 7.6 | 7.2 | 8.8 | 13.0 | 6.7 | top, current | yes |
| 6 | The Lion Horn of Stormwind (14557) | 3.4 | 5.1 |  |  | 8.4 | 8.1 | 9.5 | 12.8 | 7.7 | top, guide |  |
| 7 | Defender's Grip Stabilizer (272440) | 5.5 |  |  |  | 5.5 | 5.0 | 7.2 | 12.6 | 4.3 | top, current | yes |
| 8 | Prism of Duality (278304) | 8.1 |  |  |  | 8.1 | 11.6 | 0.5 | 10.0 | 8.3 | top |  |
| 9 | The Hanging Thread (278939) | 10.3 |  |  |  | 10.3 | 11.0 | 10.5 | 10.9 | 10.4 | top |  |
| 10 | Left Tusk of Umbrinoth (278990) | 7.4 |  |  |  | 7.4 | 10.6 | 0.5 | 9.2 | 7.6 | top |  |
| 11 | Eye of the Beast (13968) | 6.1 | 3.5 |  |  | 9.6 | 9.4 | 8.2 | 10.2 | 9.2 | top |  |
| 12 | Smolderweb's Eye (13213) | 7.1 |  |  |  | 7.1 | 9.8 | 0.6 | 8.6 | 7.1 | top |  |
| 13 | Arena Grand Master (19024) | 2.0 | 6.1 |  |  | 8.1 | 8.1 | 8.4 | 9.6 | 8.3 | top |  |
| 14 | Darkmoon Card: Maelstrom (19289) | 0.0 | 9.6 |  |  | 9.6 | 9.6 | 9.6 | 9.6 | 9.6 | top, guide |  |
| 15 | Cleansed Vilebranch Medallion (270275) | 7.5 |  |  |  | 7.5 | 9.6 | 3.0 | 8.6 | 7.6 | top, guide |  |
| 16 | Vigilance Charm (18370) | 4.4 | 5.0 |  |  | 9.4 | 9.5 | 9.2 | 9.3 | 9.4 | top, guide |  |
| 17 | Behemoth Bones (280065) | 6.6 | 2.2 |  |  | 8.8 | 9.0 | 8.6 | 8.8 | 8.8 | top |  |
| 18 | Highborne Research Tablet (260205) | 0.0 | 9.0 |  |  | 9.0 | 9.0 | 9.0 | 9.0 | 9.0 | top, guide |  |
| 19 | Right Tusk of Umbrinoth (280573) | 6.6 |  |  |  | 6.6 | 8.6 | 5.8 | 1.7 | 6.4 | top |  |
| 20 | Heart of Wyrmthalak (22321) | 0.0 | 8.4 |  |  | 8.4 | 8.5 | 8.4 | 8.4 | 8.5 | top, guide |  |
| 21 | Lucky Shovelnose Tuft (280060) | 4.8 | 3.3 |  |  | 8.1 | 8.2 | 7.9 | 8.0 | 8.1 | top |  |
| 22 | Hand of Justice (11815) | 2.3 | 5.5 |  |  | 7.9 | 8.0 | 7.8 | 7.9 | 7.9 | top, guide |  |
| 23 | Thunderbrew's Boot Flask (744) | -0.0 | 7.8 |  |  | 7.8 | 7.8 | 7.8 | 7.8 | 7.8 | top |  |
| 25 | Infernal Lasso (219345) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | 7.7 | 7.7 | top |  |
| 26 | Talisman of Arathor (20071) | 4.0 | 3.3 |  |  | 7.3 | 7.3 | 7.2 | 7.3 | 7.3 | top |  |
| 27 | Stormpike Insignia Rank 6 (17904) | 3.9 |  |  |  | 3.9 | 3.9 | 4.4 | 7.0 | 4.4 | unvalued: unmodelled use |  |
| 38 | Mark of the Chosen (17774) | 0.0 | 4.6 |  |  | 4.6 | 4.6 | 4.6 | 4.6 | 4.6 | guide |  |
| 42 | Force of Will (11810) | 1.7 | 0.4 |  |  | 2.1 | 2.0 | 2.6 | 4.3 | 1.8 | guide |  |
| 47 | Mark of Tyranny (13966) | 2.0 | 0.2 |  |  | 2.1 | 2.1 | 2.4 | 3.7 | 2.4 | guide |  |
| 50 | Stormpike Insignia Rank 3 (17901) | 2.0 |  |  |  | 2.0 | 1.9 | 2.2 | 3.5 | 2.2 | unvalued: unmodelled use |  |
| 51 | Stormpike Insignia Rank 4 (17902) | 2.0 |  |  |  | 2.0 | 1.9 | 2.2 | 3.5 | 2.2 | unvalued: unmodelled use |  |
| 52 | Stormpike Insignia Rank 5 (17903) | 2.0 |  |  |  | 2.0 | 1.9 | 2.2 | 3.5 | 2.2 | unvalued: unmodelled use |  |
| 56 | Smoking Heart of the Mountain (11811) | 1.0 | 1.8 |  |  | 2.8 | 2.9 | 2.8 | 3.0 | 2.7 | guide |  |
| 58 | Bolt's Charged Eyeball (280032) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | 3.0 | guide |  |
| 60 | Ultra-Flash Shadow Reflector (18639) | 1.5 |  |  |  | 1.5 | 2.2 | 2.1 | 2.5 | 1.6 | unvalued: unmodelled use |  |
| 64 | Heart of the Scale (13164) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | 1.9 | 1.9 | guide |  |
| 78 | Heart of Noxxion (17744) | 0.8 |  |  |  | 0.8 | 0.5 | 0.5 | 0.6 | 0.5 | unvalued: unmodelled use |  |
| 83 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.1 | unvalued: unmodelled use |  |
| 86 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 94 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 104 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 111 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 112 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 119 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (59 of 925 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 8.9 | 56.5 |  |  | 65.4 | 65.9 | 65.7 | 66.6 | 65.2 | top, top two-hand, guide |  |
| 2 | Halberd of Regret (278228) | 27.2 |  |  |  | 27.2 | 28.3 | 29.6 | 36.2 | 25.9 | top, top two-hand, current | yes |
| 3 | Drazhuul, Harvester of Empires (278678) | 27.1 |  |  |  | 27.1 | 32.0 | 16.4 | 29.4 | 27.3 | top, top two-hand |  |
| 4 | Beastslayer's Trident (279910) | 20.7 |  |  |  | 20.7 | 27.4 | 13.4 | 30.0 | 19.9 | top, top two-hand |  |
| 5 | Sorlandris, Branch of a Thousand Shapes (278477) | 23.5 |  |  |  | 23.5 | 25.8 | 25.6 | 29.6 | 22.5 | top, top two-hand |  |
| 6 | Legionite Glaive (250619) | 23.4 |  |  |  | 23.4 | 27.9 | 18.5 | 29.1 | 22.9 | top, top two-hand |  |
| 7 | Tuskblade Halberd (280059) | 23.3 |  |  |  | 23.3 | 28.0 | 23.2 | 18.0 | 22.4 | top, top two-hand, guide |  |
| 8 | Strataspike (278614) | 20.6 |  |  |  | 20.6 | 22.5 | 21.5 | 27.3 | 19.2 | top, top two-hand |  |
| 9 | The Unstoppable Force (19323) | 25.8 |  |  |  | 25.8 | 25.6 | 22.6 | 26.7 | 24.8 | top, top two-hand, guide: unmodelled chance on hit |  |
| 10 | Premier Grand Marshal's Battle Hammer (272848) | 26.4 |  |  |  | 26.4 | 26.5 | 24.4 | 26.7 | 25.9 | top, top two-hand |  |
| 11 | Premier Grand Marshal's Glaive (272849) | 26.4 |  |  |  | 26.4 | 26.5 | 24.4 | 26.7 | 25.9 | top, top two-hand |  |
| 12 | Worldspine Maul (278427) | 26.4 |  |  |  | 26.4 | 26.5 | 24.4 | 26.7 | 25.9 | top, top two-hand |  |
| 13 | Ancient Verdict (278991) | 22.6 |  |  |  | 22.6 | 22.3 | 22.6 | 26.0 | 21.7 | top, top two-hand |  |
| 14 | Ice Barbed Spear (19106) | 20.3 |  |  |  | 20.3 | 22.2 | 22.3 | 25.6 | 19.5 | top, top two-hand |  |
| 15 | Impervious Giant (11921) | 22.7 |  |  |  | 22.7 | 25.2 | 14.1 | 25.1 | 22.1 | top, guide |  |
| 16 | Thorium Poleaxe (250615) | 18.5 |  |  |  | 18.5 | 20.6 | 21.0 | 24.9 | 17.6 | top |  |
| 17 | Bear Poking Stick (274419) | 17.4 |  |  |  | 17.4 | 19.5 | 19.8 | 23.6 | 16.5 | top |  |
| 18 | Soulrip Staff (278229) | 21.8 |  |  |  | 21.8 | 21.6 | 18.6 | 22.6 | 20.9 | top |  |
| 19 | Hammer of Thundering Hooves (280018) | 22.3 |  |  |  | 22.3 | 22.3 | 20.4 | 22.6 | 21.8 | top |  |
| 20 | Ironbark Staff (20069) | 21.3 |  |  |  | 21.3 | 20.8 | 18.1 | 22.4 | 20.4 | top |  |
| 21 | Unyielding Maul (18531) | 15.4 |  |  |  | 15.4 | 14.7 | 16.5 | 21.7 | 14.4 | top, guide |  |
| 22 | Abysswalker Greathammer (280206) | 20.1 | 1.1 |  |  | 21.2 | 21.6 | 20.6 | 20.9 | 21.2 | top |  |
| 23 | Pylon Poker (287046) | 17.7 |  |  |  | 17.7 | 20.8 | 11.0 | 19.1 | 17.8 | top |  |
| 24 | Reforged Atal'ai Spear (286645) | 19.1 |  |  |  | 19.1 | 19.1 | 17.3 | 19.5 | 18.6 | top |  |
| 30 | Stoneraven (13059) | 15.6 |  |  |  | 15.6 | 16.8 | 16.7 | 18.9 | 15.1 | top |  |
| 35 | Stormwraith's Talon (278220) | 15.6 |  |  |  | 15.6 | 18.0 | 14.7 | 12.5 | 15.0 | top one-hand |  |
| 40 | Greenhammer (279261) | 13.8 |  |  |  | 13.8 | 17.4 | 8.3 | 17.4 | 13.6 | top one-hand, guide |  |
| 46 | Secare'alas, Edge of Shattering Skies (278461) | 11.5 | 1.3 |  |  | 12.8 | 16.6 | 4.5 | 14.8 | 13.0 | top one-hand |  |
| 58 | Dream's Divide (279513) | 10.5 |  |  |  | 10.5 | 13.5 | 4.0 | 12.0 | 10.6 | top one-hand |  |
| 60 | Mastersmith's Hammer (18048) | 10.1 |  |  |  | 10.1 | 13.0 | 3.7 | 11.6 | 10.2 | top one-hand |  |
| 62 | Shadowblade (2163) | 8.7 | 0.7 |  |  | 9.4 | 12.7 | 3.6 | 12.3 | 9.3 | top one-hand |  |
| 63 | Bandalar's Grasp (278209) | 9.4 |  |  |  | 9.4 | 12.6 | 2.4 | 11.2 | 9.6 | top one-hand |  |
| 67 | Premier Grand Marshal's Dirk (272843) | 11.8 |  |  |  | 11.8 | 11.9 | 10.9 | 12.0 | 11.6 | top one-hand |  |
| 68 | Premier Grand Marshal's Right Hand Blade (272844) | 11.8 |  |  |  | 11.8 | 11.9 | 10.9 | 12.0 | 11.6 | top one-hand |  |
| 69 | Premier Grand Marshal's Punisher (272847) | 11.8 |  |  |  | 11.8 | 11.9 | 10.9 | 12.0 | 11.6 | top one-hand |  |
| 71 | Lefty's Brass Knuckle (22317) | 8.1 |  |  |  | 8.1 | 9.1 | 9.2 | 11.1 | 7.6 | top one-hand |  |
| 72 | Flame Wrath (11809) | 10.0 | 0.8 |  |  | 10.8 | 11.0 | 10.6 | 10.7 | 10.8 | guide |  |
| 73 | Edge of Obsession (278670) | 7.3 |  |  |  | 7.3 | 8.4 | 8.8 | 11.0 | 6.8 | top one-hand |  |
| 79 | Sageclaw (20070) | 9.5 |  |  |  | 9.5 | 9.3 | 8.0 | 10.1 | 9.0 | top one-hand |  |
| 82 | Tunnelweb Pincer (280085) | 8.0 |  |  |  | 8.0 | 8.4 | 8.1 | 10.0 | 7.5 | top one-hand |  |
| 85 | Scarlet Kris (5267) | 7.1 |  |  |  | 7.1 | 7.9 | 8.1 | 9.7 | 6.8 | top one-hand |  |
| 91 | Bloodfist (11744) | 4.3 | 4.4 |  |  | 8.7 | 8.8 | 8.6 | 8.7 | 8.7 | top one-hand |  |
| 100 | Enchanted Azsharite Felbane Staff (10698) | 7.8 |  |  |  | 7.8 | 8.1 | 7.6 | 7.7 | 7.8 | unvalued: unmodelled use |  |
| 116 | Spire of the Stoneshaper (12532) | 6.9 |  |  |  | 6.9 | 7.1 | 6.5 | 6.6 | 6.9 | unvalued: unmodelled use |  |
| 121 | Hammer of the Titans (12796) | 6.6 |  |  |  | 6.6 | 6.7 | 6.3 | 6.4 | 6.6 | unvalued: unmodelled chance on hit |  |
| 173 | Fist of Stone (17733) | 3.7 |  |  |  | 3.7 | 3.7 | 3.6 | 3.6 | 3.7 | unvalued: unmodelled chance on hit |  |
| 175 | Enchanted Azsharite Felbane Dagger (10697) | 3.5 |  |  |  | 3.5 | 3.6 | 3.4 | 3.5 | 3.5 | unvalued: unmodelled use |  |
| 204 | Eskhandar's Right Claw (18203) | 0.0 | 0.0 |  | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | 2.1 | set partner |  |
| 209 | Fist of the Damned (10804) | 0.8 |  |  |  | 0.8 | 0.8 | 1.1 | 1.9 | 0.7 | unvalued: unmodelled chance on hit |  |
| 221 | Fist of Stone (17943) | 1.0 |  |  |  | 1.0 | 0.9 | 0.9 | 1.0 | 1.0 | unvalued: unmodelled chance on hit |  |
| 242 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.0 | 0.1 | unvalued: unmodelled chance on hit |  |
| 245 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 246 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 248 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 250 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 251 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 252 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 253 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 257 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (25 of 728 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 9.0 |  |  |  | 9.0 | 10.0 | 10.0 | 11.8 | 8.6 | top |  |
| 2 | Master's Rod of the Tiger (15942, suffix 699) | 9.0 |  |  |  | 9.0 | 10.0 | 10.0 | 11.8 | 8.6 | top |  |
| 3 | Eternal Rod of the Tiger (15989, suffix 699) | 9.0 |  |  |  | 9.0 | 10.0 | 10.0 | 11.8 | 8.6 | top |  |
| 4 | Tome of Knowledge (13385) | 9.3 |  |  |  | 9.3 | 10.1 | 9.9 | 11.2 | 9.0 | top |  |
| 5 | Scepter of Interminable Focus (22329) | 9.6 |  |  |  | 9.6 | 10.9 | 5.0 | 10.9 | 9.2 | top |  |
| 6 | Skull of Burning Shadows (13524) | 7.5 |  |  |  | 7.5 | 10.8 | 1.5 | 9.6 | 7.8 | top |  |
| 7 | Elegant Scepter of the Tiger (15940, suffix 696) | 8.2 |  |  |  | 8.2 | 9.1 | 9.1 | 10.7 | 7.8 | top |  |
| 8 | Bonecaster's Star of the Tiger (15986, suffix 696) | 8.2 |  |  |  | 8.2 | 9.1 | 9.1 | 10.7 | 7.8 | top |  |
| 9 | Astral Orb of the Tiger (15987, suffix 696) | 8.2 |  |  |  | 8.2 | 9.1 | 9.1 | 10.7 | 7.8 | top |  |
| 10 | Resplendent Orb of the Tiger (15988, suffix 696) | 8.2 |  |  |  | 8.2 | 9.1 | 9.1 | 10.7 | 7.8 | top |  |
| 11 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 7.4 |  |  |  | 7.4 | 8.1 | 8.2 | 9.6 | 7.0 | top |  |
| 12 | Duskwoven Branch of the Tiger (15936, suffix 693) | 7.4 |  |  |  | 7.4 | 8.1 | 8.2 | 9.6 | 7.0 | top |  |
| 13 | Mystical Orb of the Tiger (15938, suffix 693) | 7.4 |  |  |  | 7.4 | 8.1 | 8.2 | 9.6 | 7.0 | top |  |
| 14 | Councillor's Scepter of the Tiger (15939, suffix 693) | 7.4 |  |  |  | 7.4 | 8.1 | 8.2 | 9.6 | 7.0 | top |  |
| 15 | Opulent Scepter of the Tiger (15984, suffix 693) | 7.4 |  |  |  | 7.4 | 8.1 | 8.2 | 9.6 | 7.0 | top |  |
| 16 | Arachnidian Branch of the Tiger (15985, suffix 693) | 7.4 |  |  |  | 7.4 | 8.1 | 8.2 | 9.6 | 7.0 | top |  |
| 17 | Gossamer Rod of the Tiger (7557, suffix 690) | 6.5 |  |  |  | 6.5 | 7.2 | 7.3 | 8.6 | 6.2 | top |  |
| 18 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 6.5 |  |  |  | 6.5 | 7.2 | 7.3 | 8.6 | 6.2 | top |  |
| 19 | Gaea's Scepter of the Tiger (15983, suffix 690) | 6.5 |  |  |  | 6.5 | 7.2 | 7.3 | 8.6 | 6.2 | top |  |
| 20 | Cloud Stone (17737) | 5.7 |  |  |  | 5.7 | 8.0 | 0.3 | 7.0 | 5.8 | top |  |
| 21 | Premier Grand Marshal's Tome of Power (278158) | 6.5 |  |  |  | 6.5 | 6.6 | 6.2 | 6.2 | 6.5 | top |  |
| 23 | Insurgent's Manifesto (271932) | 5.7 |  |  |  | 5.7 | 5.9 | 5.5 | 5.6 | 5.7 | top |  |
| 32 | Furbolg Medicine Pouch (16768) | 3.3 |  |  |  | 3.3 | 3.4 | 3.2 | 3.3 | 3.3 | unvalued: unmodelled use |  |
| 64 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | 0.0 | -0.0 | -0.0 | unvalued: unmodelled use |  |
| 75 | Lapidis Tankard of Tidesippe (4696) | -5.7 |  |  |  | -5.7 | -6.8 | -7.3 | -9.6 | -5.1 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | 1.9 | 1.9 | top, current |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 0.6 |  |  | 0.6 | 0.6 | 0.6 | 0.6 | 0.6 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of the Moon (23197) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide | yes |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Swarming Idol (272430) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |


# Shortlist: druid_bear_balanced

Made 2027-01-02 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a6609a21460ba0831a0e`, in 3m29s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.4% (below 8% hit), Defense 434.0 (below 440 Defense).

Final set: hit 7.0% (below 8% hit), Defense 429.0 (below 440 Defense).

Weights per point (the six largest):

- current: Crit 5.9827, Expertise 4.7870, Dodge 4.3835, Hit 2.9898, MeleeHaste 2.5255, Defense 0.7672
- below 8% hit: Hit 12.6200, Expertise 10.4679, Crit 8.2314, Dodge 3.1011, MeleeHaste 2.7812, Defense 0.6394
- above 8% hit: Expertise 5.6846, Crit 5.6764, Dodge 3.7053, MeleeHaste 2.6546, Defense 0.7670, Agility 0.6610
- below 440 Defense: Crit 7.0328, Expertise 5.9320, Dodge 3.8312, Hit 3.0216, MeleeHaste 2.4795, Defense 0.9001
- above 440 Defense: Crit 6.1047, Expertise 5.5744, Hit 3.2445, MeleeHaste 2.1376, Dodge 1.5336, Agility 0.4879

## head (42 of 1259 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Thaloruun, Crown of the Wild King (278488) | 59.7 |  |  |  | 59.7 | 69.9 | 61.7 | 64.5 | 57.3 | top |  |
| 2 | Hood of Fractured Halls (278972) | 48.5 |  |  |  | 48.5 | 65.8 | 45.9 | 50.8 | 45.6 | top |  |
| 3 | Mask of Festering Madness (278237) | 45.2 |  |  |  | 45.2 | 57.3 | 44.2 | 47.7 | 41.4 | top |  |
| 4 | Grovekeeper Headdress (280986) | 46.7 |  |  | 6.1 | 52.7 | 49.2 | 51.7 | 55.2 | 44.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 5 | Roostkeeper's Visage (278273) | 49.9 |  |  |  | 49.9 | 52.7 | 50.4 | 54.2 | 44.9 | top |  |
| 6 | Mask of the Unforgiven (13404) | 33.3 |  |  |  | 33.3 | 53.2 | 28.0 | 36.5 | 30.5 | top, guide |  |
| 7 | Mask of the Dreadmother (278936) | 49.3 |  |  |  | 49.3 | 47.8 | 50.2 | 52.9 | 42.8 | top |  |
| 8 | Outlaw's Collar (279253) | 46.6 |  |  |  | 46.6 | 48.8 | 47.6 | 51.0 | 42.6 | top, guide |  |
| 9 | Premier Warlord's Dragonhide Helmet (272515) | 43.4 |  |  | 3.5 | 46.9 | 45.8 | 47.3 | 49.4 | 43.7 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 10 | Feralheart Faceguard (226801) | 43.4 |  |  | 1.5 | 44.8 | 43.6 | 45.4 | 47.6 | 40.3 | top, guide |  |
| 11 | Feralheart Cap (226792) | 42.6 |  |  | 1.5 | 44.0 | 46.8 | 44.9 | 47.0 | 41.2 | top |  |
| 12 | Grovekeeper Antlers (280992) | 42.1 |  |  | 2.0 | 44.1 | 44.5 | 45.1 | 46.1 | 41.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Helm of Fire (8348) | 24.3 | 19.6 |  |  | 43.9 | 43.7 | 45.2 | 45.5 | 41.1 | top |  |
| 14 | Starsong Circlet (278457) | 28.6 |  |  |  | 28.6 | 44.8 | 24.1 | 30.5 | 26.4 | top |  |
| 15 | Eye of Rend (12587) | 36.3 |  |  |  | 36.3 | 44.1 | 34.4 | 39.1 | 35.1 | top |  |
| 16 | Warbear Helm (252485) | 41.4 |  |  |  | 41.4 | 41.0 | 42.3 | 43.9 | 38.3 | top, guide |  |
| 17 | Scarlet Executioner's Guise (284086) | 28.3 |  |  |  | 28.3 | 43.8 | 24.7 | 29.0 | 27.9 | top |  |
| 18 | Shadowcraft Cap (16707) | 34.2 |  |  | 2.5 | 36.7 | 36.4 | 38.2 | 38.9 | 33.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Grovekeeper Cowl (280998) | 27.7 |  |  | 2.9 | 30.6 | 38.7 | 27.9 | 32.4 | 28.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 20 | Premier Dragonhide Helm (272471) | 32.6 |  |  | 4.2 | 36.8 | 36.1 | 37.1 | 38.6 | 34.3 | top |  |
| 21 | Tattered Leather Hood (18698) | 29.4 |  |  |  | 29.4 | 37.9 | 27.6 | 31.4 | 26.9 | top, guide |  |
| 22 | Ghostshroud (11925) | 34.6 |  |  |  | 34.6 | 34.8 | 35.9 | 36.7 | 31.4 | top |  |
| 23 | Defias Enforcer's Mask (287019) | 29.3 |  |  |  | 29.3 | 34.5 | 30.1 | 31.7 | 28.7 | guide: set not in the sim |  |
| 24 | Bone Ring Helm (14539) | 32.0 |  |  |  | 32.0 | 30.2 | 32.1 | 34.5 | 28.3 | top, guide |  |
| 26 | Shapeshifter's Helm (270117) | 31.7 |  |  |  | 31.7 | 30.7 | 33.1 | 34.4 | 26.3 | top |  |
| 27 | Premier Warlord's Wyrmhide Helmet (273406) | 28.5 |  |  | 3.5 | 32.0 | 30.0 | 31.7 | 34.3 | 29.6 | top |  |
| 28 | Supreme Crown of the Tiger (15439, suffix 723) | 31.8 |  |  |  | 31.8 | 33.3 | 33.4 | 33.1 | 29.2 | top |  |
| 29 | Premier Warlord's Kodohide Helmet (273414) | 27.5 |  |  | 3.5 | 31.0 | 29.0 | 30.7 | 33.2 | 28.6 | set partner |  |
| 31 | Blue Suede Hat (252482) | 31.1 |  |  |  | 31.1 | 32.0 | 32.3 | 32.5 | 28.6 | top |  |
| 32 | Horns of Varrox (280076) | 30.9 |  |  |  | 30.9 | 31.3 | 30.4 | 32.3 | 29.5 | top |  |
| 41 | Feralheart Headdress (226786) | 25.5 |  |  | 1.5 | 26.9 | 28.2 | 26.5 | 29.4 | 25.3 | set partner |  |
| 42 | Feralheart Cowl (226773) | 25.1 |  |  | 1.5 | 26.6 | 27.9 | 26.2 | 29.0 | 25.0 | set partner |  |
| 50 | Stormrage Cover (16900) | 25.4 |  |  |  | 25.4 | 24.5 | 25.0 | 27.3 | 23.3 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Grovekeeper Cover (280977) | 23.7 |  |  |  | 23.7 | 22.2 | 23.5 | 25.4 | 21.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 62 | Premier Kodohide Headguard (272641) | 21.6 |  |  | 1.2 | 22.8 | 21.3 | 22.6 | 24.5 | 20.9 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 65 | Wildheart Cowl (16720) | 19.3 |  |  | 2.5 | 21.7 | 21.4 | 21.7 | 22.9 | 20.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Mask (16698) | 11.7 |  |  | 0.6 | 12.3 | 11.6 | 12.2 | 13.3 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Devout Crown (16693) | 11.0 |  |  | 0.6 | 11.6 | 11.0 | 11.5 | 12.5 | 10.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | The Postmaster's Band (13390) | 9.9 |  |  | 1.2 | 11.1 | 10.7 | 11.0 | 11.9 | 10.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 115 | Magister's Crown (16686) | 10.1 |  |  | 0.6 | 10.6 | 10.3 | 10.6 | 11.4 | 9.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Twilight Cultist Cowl (20408) | 5.9 |  |  |  | 5.9 | 5.8 | 5.9 | 6.3 | 5.4 | unvalued: set not in the sim |  |
| 141 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (33 of 626 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Locket of Forbidden Love (279498) | 22.9 |  |  |  | 22.9 | 31.8 | 24.1 | 26.4 | 22.7 | top |  |
| 2 | Hunter's Trophy (278980) | 15.4 |  |  |  | 15.4 | 30.7 | 12.4 | 16.3 | 14.5 | top, current | yes |
| 3 | Gorget of Remorse (278475) | 19.0 |  |  |  | 19.0 | 30.3 | 18.6 | 20.6 | 19.9 | top |  |
| 4 | Onyxia Tooth Pendant (18404) | 15.8 |  |  |  | 15.8 | 27.4 | 13.4 | 17.3 | 15.3 | top |  |
| 5 | Skywarden Pendant (278298) | 15.5 |  |  |  | 15.5 | 26.4 | 13.9 | 16.8 | 14.5 | top |  |
| 6 | Great Bear's Mark (278323) | 19.3 |  |  |  | 19.3 | 24.2 | 20.0 | 21.6 | 18.2 | top |  |
| 7 | Horn of Ve'han (275736) | 11.1 |  |  |  | 11.1 | 22.5 | 7.8 | 12.2 | 9.5 | top, guide |  |
| 8 | Amulet of the Darkmoon (19491) | 18.8 |  |  |  | 18.8 | 19.5 | 20.2 | 19.8 | 17.0 | top, guide |  |
| 9 | Beads of Ogre Might (22150) | 10.3 |  |  |  | 10.3 | 20.2 | 7.7 | 10.4 | 10.5 | top, guide |  |
| 10 | Riptide Pendant (278933) | 16.9 |  |  |  | 16.9 | 19.6 | 16.5 | 18.1 | 17.0 | top |  |
| 11 | Pendant of Celerity (22340) | 8.8 |  |  |  | 8.8 | 18.8 | 7.1 | 9.2 | 8.1 | top |  |
| 12 | Eskhandar's Collar (18205) | 14.5 |  |  | 1.9 | 16.4 | 18.7 | 16.0 | 17.8 | 16.4 | top |  |
| 13 | Oath of Elune (278538) | 17.8 |  |  |  | 17.8 | 15.4 | 17.0 | 18.5 | 13.0 | top |  |
| 14 | Star of Mystaria (12103) | 6.2 |  |  |  | 6.2 | 18.5 | 3.0 | 6.5 | 6.4 | top |  |
| 15 | Sentimental Locket (276740) | 7.4 |  |  |  | 7.4 | 17.7 | 4.7 | 7.5 | 7.8 | top |  |
| 16 | Seed of Unreason (278271) | 13.4 |  |  |  | 13.4 | 16.6 | 13.1 | 14.3 | 13.8 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 7.4 |  |  |  | 7.4 | 16.3 | 4.8 | 7.9 | 7.3 | top |  |
| 18 | Evil Eye Pendant (18381) | 14.0 |  |  |  | 14.0 | 13.7 | 15.3 | 15.5 | 10.4 | top, guide |  |
| 19 | Nacreous Shell Necklace (22403) | 5.3 |  |  |  | 5.3 | 14.7 | 2.8 | 5.6 | 5.4 | top |  |
| 20 | Mark of Fordring (15411) | 11.3 |  |  |  | 11.3 | 14.2 | 11.0 | 12.3 | 11.6 | top |  |
| 21 | Talisman of Evasion (13177) | 13.6 |  |  |  | 13.6 | 11.9 | 13.6 | 14.2 | 8.1 | top, guide |  |
| 22 | Artifact Seeker's Pendant (277202) | 13.3 |  |  |  | 13.3 | 13.4 | 13.8 | 14.0 | 12.4 | top |  |
| 23 | King's Covenant (278495) | 3.3 |  |  |  | 3.3 | 13.9 | 0.6 | 3.3 | 3.6 | top |  |
| 24 | Whisperchain Amulet (278453) | 11.8 |  |  |  | 11.8 | 13.7 | 11.1 | 13.5 | 11.6 | top |  |
| 25 | Scout's Medallion (19534) | 12.0 |  |  |  | 12.0 | 12.1 | 13.2 | 13.0 | 10.4 | top |  |
| 26 | Shockseed Amulet (278546) | 10.4 |  |  |  | 10.4 | 12.1 | 10.0 | 12.0 | 9.8 | top |  |
| 27 | Woven Ivy Necklace (19159) | 11.2 |  |  |  | 11.2 | 11.4 | 11.9 | 11.9 | 10.2 | top |  |
| 28 | Verek's Collar (11755) | 11.7 |  |  |  | 11.7 | 10.0 | 10.9 | 11.7 | 7.8 | top |  |
| 29 | Prismatic Pendant of the Tiger (12048, suffix 697) | 10.8 |  |  |  | 10.8 | 11.7 | 11.7 | 11.1 | 10.0 | top |  |
| 31 | Medallion of Grand Marshal Morris (13091) | 10.0 |  |  |  | 10.0 | 8.4 | 10.0 | 11.6 | 6.6 | guide |  |
| 32 | Conqueror's Medallion (12059) | 11.0 |  |  |  | 11.0 | 11.2 | 11.3 | 11.5 | 10.4 | top |  |
| 34 | Granite Necklace of the Tiger (12036, suffix 696) | 10.2 |  |  |  | 10.2 | 11.1 | 11.0 | 10.5 | 9.5 | top |  |
| 77 | Lei of Lilies (1315) | 3.3 |  |  |  | 3.3 | 2.8 | 3.3 | 3.7 | 3.1 | unvalued: unmodelled use |  |

## shoulder (41 of 1120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Spaulders (280987) | 42.8 |  |  | 6.1 | 48.8 | 47.3 | 49.5 | 51.9 | 43.3 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Doomwarden Spaulders (278987) | 43.4 |  |  |  | 43.4 | 48.4 | 44.2 | 47.6 | 39.6 | top |  |
| 3 | Grovekeeper Spaulders (273898) | 36.5 |  |  | 6.1 | 42.6 | 41.2 | 43.0 | 45.2 | 37.9 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Mantle of the Greatstag (278212) | 41.6 |  |  |  | 41.6 | 39.7 | 42.4 | 45.1 | 35.3 | top |  |
| 5 | Defiler's Leather Shoulders (20194) | 39.0 |  |  | 2.7 | 41.7 | 41.4 | 42.9 | 43.7 | 37.8 | top, guide |  |
| 6 | Twin Fang Mantle (278660) | 37.9 |  |  |  | 37.9 | 43.2 | 37.7 | 39.7 | 35.3 | top |  |
| 7 | Darkspear Pauldrons (272105) | 39.5 |  |  |  | 39.5 | 41.9 | 41.4 | 42.9 | 35.6 | top, guide |  |
| 8 | Spaulders of Lost Paths (278421) | 33.2 |  |  |  | 33.2 | 42.2 | 32.0 | 35.2 | 30.0 | top |  |
| 9 | Premier General's Dragonhide Epaulets (272516) | 35.2 |  |  | 3.5 | 38.8 | 37.8 | 39.1 | 40.9 | 35.9 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 10 | Auroral Epaulets (278607) | 20.2 |  |  |  | 20.2 | 40.2 | 15.0 | 21.1 | 19.4 | top |  |
| 11 | Grovekeeper Mantle (280993) | 35.6 |  |  | 2.0 | 37.6 | 37.5 | 38.2 | 39.4 | 35.0 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Truestrike Shoulders (12927) | 24.9 |  |  |  | 24.9 | 39.2 | 21.1 | 25.9 | 24.1 | top, guide |  |
| 13 | Defiler's Lizardhide Shoulders (20175) | 35.6 |  |  | 1.2 | 36.8 | 36.4 | 37.5 | 38.5 | 33.5 | top |  |
| 14 | Deepburn Mantle (278946) | 22.0 |  |  |  | 22.0 | 37.9 | 17.9 | 23.9 | 21.4 | top |  |
| 15 | Feralheart Pauldrons (226798) | 33.9 |  |  | 1.5 | 35.3 | 34.2 | 35.8 | 37.6 | 31.2 | top, guide |  |
| 16 | Grovekeeper Mantle (273890) | 30.7 |  |  | 2.0 | 32.7 | 32.6 | 33.1 | 34.2 | 30.5 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Death's Clutch (14503) | 27.7 |  |  |  | 27.7 | 33.7 | 27.0 | 29.1 | 25.7 | top |  |
| 18 | Feralheart Epaulets (226790) | 29.7 |  |  | 1.5 | 31.1 | 32.5 | 31.7 | 33.1 | 29.0 | top |  |
| 19 | Shadowcraft Spaulders (16708) | 28.3 |  |  | 2.5 | 30.8 | 32.8 | 32.0 | 32.6 | 27.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Golden Mantle of the Dawn (19058) | 31.0 |  |  |  | 31.0 | 30.8 | 31.7 | 32.7 | 28.5 | top |  |
| 21 | Wyrmhide Spaulders (12082) | 17.6 |  |  |  | 17.6 | 32.1 | 13.9 | 18.2 | 17.0 | top |  |
| 22 | Premier Dragonhide Spaulders (272469) | 26.0 |  |  | 4.2 | 30.1 | 29.6 | 30.4 | 31.7 | 28.2 | top |  |
| 23 | Premier General's Wyrmhide Epaulets (273407) | 26.1 |  |  | 3.5 | 29.6 | 27.6 | 29.3 | 31.5 | 27.0 | top |  |
| 24 | Wyrmtongue Shoulders (13358) | 29.1 |  |  |  | 29.1 | 29.1 | 30.9 | 31.0 | 25.6 | top |  |
| 25 | Dark Warder's Pauldrons (22241) | 28.5 |  |  |  | 28.5 | 29.1 | 29.9 | 30.0 | 25.9 | top |  |
| 26 | Feralheart Spaulders (226778) | 19.5 |  |  | 1.5 | 20.9 | 29.9 | 18.4 | 22.1 | 19.7 | set partner |  |
| 27 | Premier General's Kodohide Epaulets (273415) | 24.2 |  |  | 3.5 | 27.8 | 26.1 | 27.5 | 29.7 | 25.7 | set partner |  |
| 31 | Stormshroud Shoulders (15058) | 26.2 |  |  | 0.8 | 27.0 | 27.1 | 25.9 | 28.6 | 22.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 36 | Atal'ai Spaulders of the Monkey (10783, suffix 620) | 24.6 |  |  |  | 24.6 | 23.8 | 25.5 | 26.2 | 21.5 | guide |  |
| 38 | Defias Enforcer's Shoulderpads (276741) | 23.9 |  |  |  | 23.9 | 24.9 | 23.7 | 25.4 | 22.8 | unvalued: set not in the sim |  |
| 41 | Grovekeeper Shoulderpads (280999) | 20.7 |  |  | 2.9 | 23.6 | 22.6 | 23.5 | 25.1 | 21.1 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 52 | Grovekeeper Shoulderpads (273886) | 18.2 |  |  | 2.9 | 21.1 | 20.2 | 21.0 | 22.4 | 18.8 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 56 | Grovekeeper Pauldrons (280976) | 20.6 |  |  |  | 20.6 | 19.4 | 20.4 | 22.0 | 18.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 61 | Premier Kodohide Shoulders (272642) | 18.7 |  |  | 1.2 | 19.8 | 18.6 | 19.7 | 21.3 | 18.2 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 66 | Feralheart Mantle (226785) | 16.8 |  |  | 1.5 | 18.3 | 17.5 | 18.2 | 19.5 | 16.8 | set partner |  |
| 67 | Grovekeeper Pauldrons (273894) | 18.1 |  |  |  | 18.1 | 17.0 | 17.9 | 19.3 | 16.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 70 | Wildheart Spaulders (16718) | 15.0 |  |  | 2.5 | 17.5 | 16.9 | 17.4 | 18.5 | 16.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Mantle (16701) | 10.7 |  |  | 0.6 | 11.3 | 10.6 | 11.2 | 12.2 | 10.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Magister's Mantle (16689) | 8.0 |  |  | 0.6 | 8.6 | 8.4 | 8.6 | 9.2 | 7.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Devout Mantle (16695) | 7.4 |  |  | 0.6 | 8.0 | 7.8 | 7.9 | 8.5 | 7.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Twilight Cultist Mantle (20406) | 5.5 |  |  |  | 5.5 | 5.3 | 5.5 | 5.8 | 4.9 | unvalued: set not in the sim |  |

## back (30 of 1479 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 22.4 |  |  |  | 22.4 | 34.9 | 20.6 | 23.7 | 20.4 | top, guide |  |
| 2 | Cloak of the Verdant Conclave (278446) | 25.9 |  |  |  | 25.9 | 34.0 | 27.2 | 29.2 | 24.3 | top | yes |
| 3 | Eskhandar's Pelt (18204) | 20.3 |  |  | 1.9 | 22.2 | 33.9 | 19.4 | 23.9 | 22.0 | top |  |
| 4 | Cloak of the Unerring (278412) | 23.2 |  |  |  | 23.2 | 33.3 | 21.2 | 24.1 | 22.3 | top |  |
| 5 | Regent's Veil (278550) | 21.1 |  |  |  | 21.1 | 29.5 | 18.4 | 22.7 | 19.1 | top, current |  |
| 6 | Howler's Furs (272414) | 15.8 |  |  |  | 15.8 | 25.6 | 13.2 | 16.2 | 15.6 | top, guide |  |
| 7 | Drape of the Black Thorn (278215) | 21.1 |  |  |  | 21.1 | 23.3 | 20.7 | 22.8 | 20.7 | top |  |
| 8 | Stalwart Cloak (272415) | 14.1 |  |  |  | 14.1 | 22.5 | 11.4 | 14.9 | 13.0 | top, guide |  |
| 9 | Phantom Commander Cloak (278259) | 20.2 |  |  |  | 20.2 | 21.2 | 22.2 | 21.4 | 17.8 | top |  |
| 10 | Shifting Cloak (18511) | 21.4 |  |  |  | 21.4 | 20.2 | 22.1 | 22.1 | 16.4 | top |  |
| 11 | Astral Veil (278539) | 11.5 |  |  |  | 11.5 | 21.6 | 8.7 | 12.2 | 11.1 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 20.0 |  |  |  | 20.0 | 20.4 | 20.8 | 21.0 | 18.4 | top |  |
| 13 | Drape of the Black March (278917) | 16.8 |  |  |  | 16.8 | 19.8 | 16.3 | 19.0 | 16.3 | top |  |
| 14 | Decayer's Drape (278270) | 10.4 |  |  |  | 10.4 | 19.7 | 8.0 | 11.1 | 9.4 | top |  |
| 15 | Deathguard's Cloak (20068) | 18.3 |  |  |  | 18.3 | 18.7 | 18.6 | 19.0 | 17.3 | top |  |
| 16 | Stoneskin Gargoyle Cape (13397) | 17.8 |  |  |  | 17.8 | 17.5 | 18.3 | 18.8 | 16.2 | top, guide |  |
| 17 | Cape of the Black Baron (13340) | 17.0 |  |  |  | 17.0 | 18.0 | 18.3 | 17.7 | 15.4 | top |  |
| 18 | Fel Cape (279269) | 16.1 |  |  |  | 16.1 | 17.4 | 15.6 | 18.0 | 15.3 | top |  |
| 19 | Shadow Prowler's Cloak (22269) | 16.5 |  |  |  | 16.5 | 16.5 | 17.8 | 17.7 | 14.4 | top |  |
| 20 | Chromatic Cloak (18509) | 15.6 |  |  |  | 15.6 | 17.6 | 14.9 | 17.5 | 15.1 | top |  |
| 21 | Pale Moon Cloak (18734) | 14.5 |  |  |  | 14.5 | 17.5 | 13.4 | 15.3 | 14.0 | top |  |
| 22 | Predator's Shroud (287044) | 16.2 |  |  |  | 16.2 | 16.0 | 16.8 | 17.3 | 14.7 | top |  |
| 25 | Redoubt Cloak (18495) | 14.6 |  |  |  | 14.6 | 12.9 | 14.5 | 16.4 | 11.5 | top, guide |  |
| 26 | Premier Sergeant's Cloak (272578) | 14.9 |  |  |  | 14.9 | 15.2 | 15.5 | 15.7 | 13.7 | top |  |
| 27 | Premier Sergeant's Cloak (272698) | 14.9 |  |  |  | 14.9 | 15.2 | 15.5 | 15.7 | 13.7 | top |  |
| 29 | Blackveil Cape (11626) | 14.3 |  |  |  | 14.3 | 15.1 | 15.5 | 15.0 | 12.8 | top |  |
| 30 | Phantasmal Cloak (18689) | 14.9 |  |  |  | 14.9 | 14.6 | 14.8 | 15.5 | 14.0 | top |  |
| 31 | Blisterbane Wrap (12552) | 14.2 |  |  |  | 14.2 | 14.7 | 15.3 | 15.2 | 12.4 | top |  |
| 33 | Shroud of Domination (22337) | 14.4 |  |  |  | 14.4 | 14.9 | 14.4 | 14.8 | 14.1 | top |  |
| 53 | Cloak of Warding (18413) | 12.3 |  |  |  | 12.3 | 10.8 | 12.1 | 13.2 | 9.2 | guide |  |

## chest (37 of 1843 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 52.5 |  |  |  | 52.5 | 78.9 | 51.7 | 56.4 | 48.6 | top |  |
| 2 | Vest of the Lightless Sky (278509) | 56.1 |  |  |  | 56.1 | 69.9 | 54.6 | 59.8 | 53.2 | top |  |
| 3 | Dreambound Husk (278429) | 58.6 |  |  |  | 58.6 | 57.9 | 59.5 | 62.4 | 51.6 | top |  |
| 4 | Tunic of the Restless (278449) | 49.7 |  |  |  | 49.7 | 62.2 | 48.7 | 53.0 | 44.9 | top |  |
| 5 | Breastplate of Bloodthirst (12757) | 51.9 |  |  |  | 51.9 | 62.1 | 51.6 | 54.6 | 47.6 | top |  |
| 6 | Grovekeeper Armor (280988) | 52.2 |  |  | 6.1 | 58.2 | 56.6 | 59.0 | 61.8 | 52.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 7 | Dawn Armor (252483) | 48.0 |  |  |  | 48.0 | 60.8 | 48.3 | 51.5 | 43.3 | top |  |
| 8 | Grovekeeper Leathers (280994) | 50.1 |  |  | 2.0 | 52.1 | 52.4 | 53.7 | 54.7 | 47.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 9 | Feralheart Armor (226804) | 48.9 |  |  | 1.5 | 50.4 | 48.8 | 51.0 | 53.5 | 44.8 | top, guide |  |
| 10 | Timbermaw Tunic (252484) | 48.6 |  |  |  | 48.6 | 52.9 | 49.8 | 51.1 | 46.0 | top, guide |  |
| 11 | Premier Warlord's Dragonhide Hauberk (272514) | 45.0 |  |  | 3.5 | 48.6 | 49.4 | 47.9 | 52.2 | 46.0 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 12 | Feralheart Tunic (226795) | 44.8 |  |  | 1.5 | 46.3 | 48.8 | 47.1 | 49.4 | 43.3 | top |  |
| 13 | Shadowcraft Tunic (16721) | 38.3 |  |  | 2.5 | 40.8 | 48.4 | 40.9 | 43.3 | 36.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Grovekeeper Vest (281000) | 32.1 |  |  | 2.9 | 35.0 | 45.9 | 31.6 | 36.9 | 32.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Premier Warlord's Wyrmhide Hauberk (273405) | 37.9 |  |  | 3.5 | 41.5 | 41.8 | 40.9 | 45.0 | 38.8 | top |  |
| 16 | Songbird Blouse (13378) | 40.3 |  |  |  | 40.3 | 39.0 | 40.9 | 43.2 | 35.2 | top, guide |  |
| 17 | Tombstone Breastplate (13944) | 37.7 |  |  |  | 37.7 | 41.9 | 37.0 | 41.1 | 36.3 | top |  |
| 18 | Defias Enforcer's Chest (287020) | 37.3 |  |  |  | 37.3 | 38.0 | 39.0 | 39.3 | 33.9 | top, unvalued: set not in the sim |  |
| 19 | Premier Dragonhide Breastplate (272472) | 32.5 |  |  | 4.2 | 36.6 | 36.8 | 36.3 | 39.0 | 34.7 | top |  |
| 20 | Ghansurok Hide Tunic (275708) | 35.8 |  |  |  | 35.8 | 35.6 | 37.8 | 38.0 | 31.5 | top |  |
| 21 | Robe of Withered Boughs (278236) | 19.1 |  |  |  | 19.1 | 37.7 | 14.1 | 20.1 | 18.4 | top |  |
| 22 | Premier Warlord's Kodohide Hauberk (273413) | 31.5 |  |  | 3.5 | 35.1 | 33.0 | 34.8 | 37.5 | 32.3 | top |  |
| 24 | Cadaverous Armor (14637) | 34.1 |  |  | 1.8 | 35.9 | 35.9 | 35.4 | 36.6 | 33.1 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 25 | Adventurer's Tunic of the Tiger (10264, suffix 723) | 34.9 |  |  |  | 34.9 | 36.3 | 36.5 | 36.4 | 32.1 | top |  |
| 26 | Supreme Breastplate of the Tiger (15442, suffix 723) | 34.9 |  |  |  | 34.9 | 36.3 | 36.5 | 36.4 | 32.1 | top |  |
| 29 | Nightbrace Tunic (12603) | 34.8 |  |  |  | 34.8 | 35.7 | 34.9 | 36.2 | 32.8 | top |  |
| 32 | Stormshroud Armor (15056) | 31.7 |  |  | 0.8 | 32.4 | 35.3 | 31.2 | 34.9 | 28.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Grovekeeper Chestguard (280974) | 28.5 |  |  |  | 28.5 | 26.9 | 28.3 | 30.5 | 26.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 53 | Feralheart Embrace (226783) | 26.3 |  |  | 1.5 | 27.8 | 26.1 | 27.6 | 29.4 | 24.9 | set partner |  |
| 58 | Premier Kodohide Chestpiece (272626) | 24.6 |  |  | 1.2 | 25.8 | 24.2 | 25.6 | 27.7 | 23.6 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 62 | Feralheart Vest (226776) | 23.2 |  |  | 1.5 | 24.6 | 23.7 | 24.7 | 26.4 | 21.8 | set partner |  |
| 65 | Wildheart Vest (16706) | 20.9 |  |  | 2.5 | 23.4 | 22.5 | 23.3 | 24.9 | 21.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Dreadmist Robe (16700) | 15.1 |  |  | 0.6 | 15.7 | 14.8 | 15.6 | 17.0 | 14.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | The Postmaster's Tunic (13388) | 12.6 |  |  | 1.2 | 13.7 | 13.1 | 13.6 | 14.7 | 12.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 137 | Devout Robe (16690) | 12.7 |  |  | 0.6 | 13.3 | 12.7 | 13.2 | 14.3 | 12.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Magister's Robes (16688) | 11.4 |  |  | 0.6 | 12.0 | 11.6 | 11.9 | 12.8 | 11.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 167 | Twilight Cultist Robe (20407) | 7.2 |  |  |  | 7.2 | 7.1 | 7.3 | 7.7 | 6.6 | unvalued: set not in the sim |  |

## wrist (31 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 27.7 |  |  |  | 27.7 | 42.1 | 25.5 | 29.3 | 25.2 | top, current | yes |
| 2 | Destructive Bindings (278948) | 30.3 |  |  |  | 30.3 | 41.5 | 28.5 | 31.5 | 28.2 | top |  |
| 3 | Stillwind's Bindings (278502) | 24.5 |  |  |  | 24.5 | 33.9 | 23.2 | 26.0 | 22.2 | top |  |
| 4 | Astral Bindings (278300) | 27.5 |  |  |  | 27.5 | 31.3 | 28.1 | 30.3 | 25.1 | top |  |
| 5 | Forest Stalker's Bracers (19587) | 26.6 |  |  |  | 26.6 | 27.3 | 28.1 | 28.0 | 24.1 | top |  |
| 6 | Blackmist Armguards (12966) | 17.8 |  |  |  | 17.8 | 27.1 | 15.1 | 18.8 | 17.1 | top, guide |  |
| 7 | Premier Legionnaire's Dragonhide Bracers (272518) | 24.9 |  |  |  | 24.9 | 24.6 | 25.3 | 26.3 | 23.1 | top |  |
| 8 | Bands of the Abyss (278435) | 24.3 |  |  |  | 24.3 | 24.7 | 25.6 | 25.6 | 21.8 | top |  |
| 9 | Forest Stalker's Bracers (19589) | 23.2 |  |  |  | 23.2 | 23.8 | 24.6 | 24.5 | 21.0 | top |  |
| 10 | Feralheart Wristguards (226796) | 21.5 |  |  | 1.5 | 23.0 | 22.3 | 23.3 | 24.5 | 20.6 | top, guide |  |
| 11 | Dreamsap Wristguards (278542) | 13.8 |  |  |  | 13.8 | 23.0 | 11.3 | 14.6 | 13.1 | top |  |
| 12 | Feralheart Bands (226788) | 19.5 |  |  | 1.5 | 21.0 | 21.3 | 21.6 | 22.0 | 19.5 | top |  |
| 13 | Bracers of the Eclipse (18375) | 20.9 |  |  |  | 20.9 | 21.2 | 21.6 | 21.9 | 19.3 | top |  |
| 14 | Shadowcraft Bracers (16710) | 17.7 |  |  | 2.5 | 20.2 | 20.2 | 21.4 | 21.4 | 18.0 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Wristguards of Renown (22204) | 20.1 |  |  |  | 20.1 | 20.3 | 20.8 | 21.2 | 18.4 | top |  |
| 16 | Yeti Hide Bracers (19113) | 19.7 |  |  |  | 19.7 | 19.5 | 20.2 | 20.8 | 18.0 | top |  |
| 17 | Black Court Bindings (279047) | 11.1 |  |  |  | 11.1 | 20.1 | 8.5 | 11.7 | 10.6 | top |  |
| 18 | Deepfury Bracers (13120) | 18.3 |  |  |  | 18.3 | 18.7 | 19.5 | 19.3 | 16.3 | top |  |
| 19 | Moonwake Bands (278210) | 10.5 |  |  |  | 10.5 | 19.5 | 7.9 | 11.1 | 10.1 | top |  |
| 20 | Magistrate's Cuffs (18726) | 17.3 |  |  |  | 17.3 | 15.5 | 17.2 | 19.2 | 13.9 | top |  |
| 21 | Malefic Bracers (18700) | 17.2 |  |  |  | 17.2 | 16.2 | 17.5 | 18.6 | 14.9 | top, guide |  |
| 22 | Premier Dragonhide Armguards (272582) | 17.4 |  |  |  | 17.4 | 17.0 | 17.6 | 18.5 | 16.1 | top |  |
| 23 | Warpwood Bracers (270124) | 16.9 |  |  |  | 16.9 | 17.6 | 17.7 | 17.6 | 15.5 | top |  |
| 24 | Adventurer's Bracers of the Tiger (10256, suffix 696) | 16.6 |  |  |  | 16.6 | 17.4 | 17.4 | 17.3 | 15.3 | top |  |
| 25 | Mighty Armsplints of the Tiger (10147, suffix 696) | 16.5 |  |  |  | 16.5 | 17.3 | 17.3 | 17.2 | 15.2 | top |  |
| 53 | Feralheart Wraps (226775) | 10.1 |  |  | 1.5 | 11.6 | 11.1 | 11.5 | 12.3 | 10.7 | set partner |  |
| 54 | Feralheart Bindings (226782) | 10.1 |  |  | 1.5 | 11.6 | 11.1 | 11.5 | 12.3 | 10.7 | set partner |  |
| 56 | Wildheart Bracers (16714) | 8.9 |  |  | 2.5 | 11.4 | 11.7 | 11.4 | 11.7 | 10.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Dreadmist Bracers (16703) | 6.7 |  |  | 0.6 | 7.2 | 6.8 | 7.2 | 7.8 | 6.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Devout Bracers (16697) | 5.6 |  |  | 0.6 | 6.2 | 5.9 | 6.2 | 6.7 | 5.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Magister's Bindings (16683) | 5.3 |  |  | 0.6 | 5.9 | 5.7 | 5.9 | 6.4 | 5.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (39 of 1181 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 46.7 |  |  |  | 46.7 | 57.7 | 49.2 | 51.3 | 43.8 | top |  |
| 2 | Gloves of Bitter Service (278464) | 40.8 |  |  |  | 40.8 | 54.7 | 38.7 | 44.2 | 37.2 | top |  |
| 3 | Grovekeeper Gauntlets (280991) | 39.5 |  |  | 6.1 | 45.6 | 50.2 | 46.3 | 49.3 | 42.0 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 4 | Mooncrusher Handguards (278924) | 40.4 |  |  |  | 40.4 | 45.0 | 41.2 | 44.2 | 36.8 | top |  |
| 5 | Gloves of Stolen Divinity (280209) | 41.1 |  |  |  | 41.1 | 44.0 | 42.5 | 44.0 | 37.9 | top |  |
| 6 | Grovekeeper Gauntlets (273897) | 33.6 |  |  | 6.1 | 39.6 | 43.4 | 40.2 | 42.7 | 36.8 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Godhunter Grips (278390) | 37.8 |  |  |  | 37.8 | 43.3 | 38.0 | 39.7 | 35.0 | top |  |
| 8 | Songwood Grasps (278941) | 24.6 |  |  |  | 24.6 | 42.4 | 19.9 | 25.7 | 23.2 | top |  |
| 9 | Premier Champion's Dragonhide Gloves (272520) | 35.0 |  |  | 3.5 | 38.6 | 38.0 | 39.1 | 40.5 | 35.8 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 10 | Raider Gloves (272099) | 37.1 |  |  |  | 37.1 | 37.7 | 39.2 | 39.2 | 33.4 | top |  |
| 11 | Grovekeeper Mitts (280997) | 33.9 |  |  | 2.0 | 35.9 | 36.2 | 37.1 | 37.7 | 33.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Feralheart Grips (226802) | 33.9 |  |  | 1.5 | 35.3 | 33.0 | 35.1 | 37.0 | 28.4 | top, guide |  |
| 13 | Raider Gloves (272100) | 31.9 |  |  |  | 31.9 | 32.5 | 33.7 | 33.7 | 28.7 | top, guide |  |
| 14 | Grovekeeper Mitts (273889) | 29.7 |  |  | 2.0 | 31.6 | 31.8 | 32.6 | 33.2 | 29.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 15 | Timbermaw Brawlers (19049) | 30.5 |  |  |  | 30.5 | 31.5 | 31.6 | 31.7 | 28.4 | top |  |
| 16 | Vaelorian's Clutches (278264) | 30.0 |  |  |  | 30.0 | 30.3 | 31.3 | 31.7 | 27.2 | top |  |
| 17 | Stormshroud Gloves (21278) | 19.2 |  |  | 0.8 | 20.0 | 31.6 | 17.2 | 21.7 | 19.4 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 18 | Quickdraw Gloves (18377) | 28.9 |  |  |  | 28.9 | 27.4 | 29.1 | 30.8 | 23.3 | top |  |
| 19 | Premier Dragonhide Grips (272614) | 24.6 |  |  | 4.2 | 28.7 | 28.3 | 29.1 | 30.2 | 26.9 | top |  |
| 20 | Devilsaur Gauntlets (15063) | 24.5 |  |  | 3.0 | 27.4 | 29.7 | 27.0 | 29.2 | 26.6 | top |  |
| 21 | Shadowcraft Gloves (16712) | 25.3 |  |  | 2.5 | 27.8 | 28.0 | 28.9 | 29.2 | 25.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Plaguebat Fur Gloves (18744) | 26.4 |  |  |  | 26.4 | 25.8 | 27.1 | 28.7 | 22.6 | top |  |
| 23 | Slaghide Gauntlets of the Tiger (13258, suffix 709) | 27.5 |  |  |  | 27.5 | 28.1 | 28.6 | 28.5 | 24.8 | top, guide |  |
| 24 | Feralheart Fists (226793) | 25.8 |  |  | 1.5 | 27.2 | 27.7 | 28.1 | 28.5 | 25.1 | top |  |
| 25 | Panic Hands (260211) | 27.0 |  |  |  | 27.0 | 27.4 | 28.0 | 28.4 | 24.9 | top |  |
| 26 | Premier Champion's Wyrmhide Gloves (273411) | 21.8 |  |  | 3.5 | 25.3 | 23.8 | 25.1 | 27.1 | 23.4 | set partner |  |
| 28 | Grovekeeper Handguards (280965) | 24.5 |  |  |  | 24.5 | 25.6 | 24.0 | 26.8 | 22.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 30 | Premier Champion's Kodohide Gloves (273419) | 21.1 |  |  | 3.5 | 24.7 | 23.2 | 24.4 | 26.4 | 22.8 | set partner |  |
| 31 | Cadaverous Gloves (14640) | 22.9 |  |  | 1.8 | 24.7 | 25.0 | 24.6 | 25.4 | 23.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 33 | Grovekeeper Handguards (273893) | 22.2 |  |  |  | 22.2 | 23.5 | 21.8 | 24.4 | 20.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Grovekeeper Grips (281003) | 18.5 |  |  | 2.9 | 21.4 | 20.3 | 21.2 | 22.7 | 19.7 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 51 | Dreadmist Wraps (16705) | 12.2 |  |  | 0.6 | 12.8 | 21.8 | 10.3 | 13.6 | 12.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Grovekeeper Grips (273885) | 16.3 |  |  | 2.9 | 19.2 | 18.2 | 19.0 | 20.3 | 17.7 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 64 | Premier Kodohide Gauntlets (272464) | 16.4 |  |  | 1.2 | 17.5 | 16.4 | 17.4 | 18.8 | 16.1 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 80 | Feralheart Hands (226777) | 13.8 |  |  | 1.5 | 15.3 | 14.6 | 15.2 | 16.3 | 14.1 | set partner |  |
| 82 | Feralheart Gauntlets (226784) | 13.5 |  |  | 1.5 | 15.0 | 14.3 | 14.9 | 15.9 | 13.8 | set partner |  |
| 97 | Wildheart Gloves (16717) | 9.9 |  |  | 2.5 | 12.3 | 12.2 | 12.4 | 12.9 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Magister's Gloves (16684) | 7.6 |  |  | 0.6 | 8.2 | 7.8 | 8.1 | 8.8 | 7.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Devout Gloves (16692) | 7.6 |  |  | 0.6 | 8.2 | 7.7 | 8.1 | 8.8 | 7.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (31 of 974 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 37.5 |  |  |  | 37.5 | 49.4 | 36.2 | 39.5 | 34.7 | top |  |
| 2 | Cord of Ancient Burden (278497) | 44.1 |  |  |  | 44.1 | 42.9 | 46.2 | 47.9 | 36.5 | top, current | yes |
| 3 | Moonsplitter Cord (278308) | 33.3 |  |  |  | 33.3 | 45.9 | 32.5 | 35.9 | 30.5 | top |  |
| 4 | Winterhide Cinch (278616) | 31.2 |  |  |  | 31.2 | 38.5 | 31.6 | 34.3 | 30.9 | top |  |
| 5 | Shifter's Belt (272396) | 33.5 |  |  |  | 33.5 | 34.4 | 35.4 | 35.3 | 30.4 | top, guide |  |
| 6 | Feralheart Waistguard (226797) | 31.1 |  |  | 1.5 | 32.5 | 31.5 | 33.1 | 34.9 | 28.2 | top, guide |  |
| 7 | Feralheart Girdle (226789) | 25.6 |  |  | 1.5 | 27.1 | 34.1 | 26.1 | 28.3 | 25.3 | top, guide |  |
| 8 | Premier Legionnaire's Dragonhide Belt (272521) | 31.9 |  |  |  | 31.9 | 31.5 | 32.5 | 33.7 | 29.5 | top |  |
| 9 | Wildkeeper's Cord (278204) | 19.3 |  |  |  | 19.3 | 32.9 | 15.5 | 20.4 | 18.4 | top |  |
| 10 | Defiler's Leather Girdle (20190) | 26.2 |  |  | 2.7 | 28.8 | 31.1 | 28.4 | 30.5 | 27.8 | top |  |
| 11 | Might of the Timbermaw (19044) | 29.1 |  |  |  | 29.1 | 30.2 | 30.2 | 30.3 | 27.2 | top |  |
| 12 | Shadowcraft Belt (16713) | 24.2 |  |  | 2.5 | 26.7 | 26.9 | 27.7 | 28.0 | 24.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Vosh'gajin's Strand (13962) | 25.9 |  |  |  | 25.9 | 25.6 | 24.9 | 28.0 | 20.2 | top |  |
| 14 | Veilpiercer Girdle (280070) | 25.0 |  |  |  | 25.0 | 23.3 | 25.6 | 27.5 | 20.1 | top |  |
| 15 | Girdle of Beastial Fury (11686) | 26.0 |  |  |  | 26.0 | 25.8 | 25.9 | 27.5 | 23.4 | top |  |
| 16 | Serpentine Sash (13118) | 25.4 |  |  |  | 25.4 | 25.5 | 26.5 | 26.9 | 23.1 | top |  |
| 17 | Cloudrunner Girdle (13252) | 25.8 |  |  |  | 25.8 | 26.3 | 26.9 | 26.8 | 23.2 | top, guide |  |
| 18 | Belt of the Trickster (22325) | 24.9 |  |  |  | 24.9 | 25.0 | 26.6 | 26.6 | 21.8 | top |  |
| 19 | Dinosaur Hide Belt (287040) | 24.7 |  |  |  | 24.7 | 23.5 | 25.4 | 26.3 | 21.6 | top, guide |  |
| 20 | Frostwolf Leather Belt (19089) | 24.6 |  |  |  | 24.6 | 24.6 | 25.3 | 26.0 | 22.7 | top |  |
| 21 | Frostbite Girdle (14502) | 24.3 |  |  |  | 24.3 | 24.0 | 25.4 | 25.9 | 21.7 | top |  |
| 22 | Cadaverous Belt (14636) | 23.6 |  |  | 1.8 | 25.4 | 25.0 | 24.9 | 25.9 | 23.1 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 24 | Premier Dragonhide Waistband (272463) | 23.7 |  |  |  | 23.7 | 23.4 | 24.0 | 25.0 | 22.0 | top |  |
| 30 | Feralheart Sash (226772) | 18.9 |  |  | 1.5 | 20.4 | 22.1 | 20.0 | 22.4 | 19.4 | set partner |  |
| 33 | Defiler's Lizardhide Girdle (20171) | 19.2 |  |  | 1.2 | 20.4 | 22.0 | 20.0 | 22.2 | 19.1 | set partner |  |
| 36 | Hivethrasher's Girdle (275614) | 20.1 |  |  |  | 20.1 | 19.0 | 20.5 | 21.6 | 18.0 | guide |  |
| 65 | Feralheart Cord (226780) | 13.6 |  |  | 1.5 | 15.1 | 14.4 | 15.0 | 16.1 | 13.9 | set partner |  |
| 74 | Wildheart Belt (16716) | 11.8 |  |  | 2.5 | 14.3 | 13.8 | 14.2 | 15.1 | 13.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Dreadmist Belt (16702) | 7.7 |  |  | 0.6 | 8.3 | 7.8 | 8.2 | 8.9 | 7.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Magister's Belt (16685) | 6.4 |  |  | 0.6 | 7.0 | 6.8 | 6.9 | 7.4 | 6.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Belt (16696) | 5.7 |  |  | 0.6 | 6.3 | 6.2 | 6.2 | 6.7 | 5.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (39 of 1321 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Leggings (280989) | 53.3 |  |  | 6.1 | 59.3 | 58.3 | 60.5 | 62.8 | 53.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 2 | Dusksong Dungarees (278294) | 53.4 |  |  |  | 53.4 | 61.9 | 55.8 | 58.7 | 49.8 | top |  |
| 3 | Leggings of the White Summit (278319) | 45.8 |  |  |  | 45.8 | 60.0 | 42.1 | 48.7 | 44.4 | top |  |
| 4 | Greatbear Legguards (278958) | 54.3 |  |  |  | 54.3 | 58.5 | 56.1 | 59.1 | 48.6 | top, guide | yes |
| 5 | Nightsaber Leggings (279488) | 46.2 |  |  |  | 46.2 | 55.0 | 45.8 | 49.4 | 41.6 | top, current |  |
| 6 | Grovekeeper Leggings (273896) | 45.6 |  |  | 6.1 | 51.7 | 50.8 | 52.7 | 54.6 | 46.2 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 7 | Premier General's Dragonhide Leggings (272517) | 48.1 |  |  | 3.5 | 51.7 | 49.6 | 51.6 | 53.6 | 45.4 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 8 | Outrider's Leather Pants (22740) | 49.1 |  |  |  | 49.1 | 50.3 | 50.8 | 53.1 | 44.0 | top |  |
| 9 | Leggings of Forgotten Duty (278248) | 48.1 |  |  |  | 48.1 | 48.9 | 48.3 | 52.1 | 42.1 | top |  |
| 10 | Feralheart Legguards (226799) | 44.6 |  |  | 1.5 | 46.1 | 44.3 | 46.6 | 49.5 | 40.4 | top, guide |  |
| 11 | Grovekeeper Kilt (280995) | 44.5 |  |  | 2.0 | 46.5 | 46.7 | 47.6 | 48.7 | 43.1 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 12 | Plaguehound Leggings (18736) | 37.7 |  |  |  | 37.7 | 47.6 | 37.6 | 40.0 | 33.6 | top |  |
| 13 | Blademaster Leggings (12963) | 37.2 |  |  |  | 37.2 | 46.7 | 33.0 | 37.9 | 30.6 | top |  |
| 14 | Dreadspun Legwraps (278934) | 27.6 |  |  |  | 27.6 | 43.6 | 23.1 | 30.1 | 26.7 | top |  |
| 15 | Outrider's Lizardhide Pants (22741) | 41.5 |  |  |  | 41.5 | 41.4 | 42.0 | 43.4 | 38.3 | top, guide |  |
| 16 | Grovekeeper Kilt (273888) | 38.9 |  |  | 2.0 | 40.9 | 41.0 | 41.8 | 42.9 | 37.9 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 17 | Premier General's Wyrmhide Leggings (273408) | 35.5 |  |  | 3.5 | 39.0 | 39.5 | 38.4 | 42.4 | 36.6 | top |  |
| 18 | Warbear Woolies (15065) | 40.2 |  |  |  | 40.2 | 41.5 | 41.6 | 41.8 | 37.5 | top, guide |  |
| 19 | Warstrife Leggings (11821) | 38.3 |  |  |  | 38.3 | 35.4 | 38.0 | 40.4 | 30.8 | top, guide |  |
| 20 | Devilsaur Leggings (15062) | 33.4 |  |  | 3.0 | 36.4 | 38.9 | 36.0 | 38.5 | 35.2 | top |  |
| 21 | Premier Dragonhide Trousers (272470) | 33.0 |  |  | 4.2 | 37.2 | 35.8 | 37.1 | 38.8 | 33.5 | top |  |
| 22 | Shadowcraft Pants (16709) | 33.3 |  |  | 2.5 | 35.7 | 35.6 | 37.7 | 38.0 | 31.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Defias Enforcer's Legguards (276746) | 27.6 |  |  |  | 27.6 | 37.6 | 26.8 | 29.1 | 24.8 | top, unvalued: set not in the sim |  |
| 25 | Feralheart Trousers (226791) | 33.6 |  |  | 1.5 | 35.1 | 35.2 | 35.8 | 36.8 | 32.6 | top |  |
| 26 | Premier General's Kodohide Leggings (273416) | 30.4 |  |  | 3.5 | 34.0 | 31.8 | 33.6 | 36.4 | 31.3 | set partner |  |
| 27 | Cadaverous Leggings (14638) | 33.0 |  |  | 1.8 | 34.9 | 34.3 | 34.3 | 35.8 | 32.0 | top, unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 34 | Stormshroud Pants (15057) | 29.3 |  |  | 0.8 | 30.1 | 33.0 | 28.8 | 32.4 | 26.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 42 | Grovekeeper Trousers (281001) | 26.0 |  |  | 2.9 | 28.9 | 27.4 | 28.7 | 30.7 | 26.6 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 55 | Wildheart Kilt (16719) | 24.1 |  |  | 2.5 | 26.6 | 26.4 | 26.5 | 27.8 | 25.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Grovekeeper Legguards (280971) | 26.0 |  |  |  | 26.0 | 24.4 | 25.8 | 27.8 | 23.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 60 | Grovekeeper Trousers (273884) | 22.5 |  |  | 2.9 | 25.4 | 24.1 | 25.2 | 26.9 | 23.4 | unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 71 | Premier Kodohide Leggings (272627) | 22.7 |  |  | 1.2 | 23.8 | 22.3 | 23.6 | 25.6 | 21.9 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 77 | Grovekeeper Legguards (273892) | 22.5 |  |  |  | 22.5 | 21.1 | 22.3 | 24.0 | 20.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 83 | Feralheart Pants (226787) | 20.1 |  |  | 1.5 | 21.5 | 20.6 | 21.5 | 23.0 | 19.8 | set partner |  |
| 85 | Magister's Leggings (16687) | 13.9 |  |  | 0.6 | 14.4 | 22.5 | 12.1 | 15.4 | 13.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Feralheart Kilt (226779) | 19.4 |  |  | 1.5 | 20.9 | 20.0 | 20.8 | 22.2 | 19.1 | set partner |  |
| 124 | Dreadmist Leggings (16699) | 12.2 |  |  | 0.6 | 12.8 | 12.0 | 12.7 | 13.8 | 11.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | The Postmaster's Trousers (13389) | 11.2 |  |  | 1.2 | 12.3 | 11.7 | 12.3 | 13.2 | 11.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 130 | Devout Skirt (16694) | 11.2 |  |  | 0.6 | 11.8 | 11.1 | 11.7 | 12.6 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (39 of 1120 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Treads (280990) | 37.1 |  |  | 6.1 | 43.2 | 49.3 | 41.0 | 45.6 | 39.1 | top, current: Grovekeeper Rage: 3 piece bonus not modelled | yes |
| 2 | Ashleaf Treads (278409) | 39.1 |  |  |  | 39.1 | 48.9 | 35.9 | 41.8 | 35.1 | top |  |
| 3 | Grovekeeper Treads (273899) | 32.5 |  |  | 6.1 | 38.6 | 43.9 | 36.6 | 40.7 | 35.0 | top, guide: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 4 | Stillwater Striders (278930) | 39.7 |  |  |  | 39.7 | 41.7 | 41.4 | 43.1 | 35.8 | top |  |
| 5 | Summitrider Footpads (278274) | 25.3 |  |  |  | 25.3 | 42.5 | 20.4 | 26.8 | 24.0 | top |  |
| 6 | Grovewalker Treads (278211) | 31.8 |  |  |  | 31.8 | 42.4 | 31.0 | 33.2 | 29.2 | top |  |
| 7 | Grovekeeper Sandals (280996) | 37.3 |  |  | 2.0 | 39.3 | 39.6 | 40.8 | 41.3 | 35.8 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 8 | Foreststalker Treads (278480) | 37.8 |  |  |  | 37.8 | 39.5 | 39.1 | 41.1 | 34.2 | top |  |
| 9 | Drudge Boots (21532) | 38.1 |  |  |  | 38.1 | 37.8 | 39.2 | 40.1 | 34.7 | top |  |
| 10 | Premier Centurion's Dragonhide Boots (272519) | 34.3 |  |  | 3.5 | 37.9 | 37.4 | 38.5 | 39.9 | 35.2 | top, unvalued: Warlord's Sanctuary: 3 piece bonus not modelled |  |
| 11 | Boots of Hidden Tracks (278503) | 35.8 |  |  |  | 35.8 | 35.9 | 38.2 | 38.2 | 31.4 | top |  |
| 12 | Grovekeeper Sandals (273891) | 32.3 |  |  | 2.0 | 34.3 | 34.6 | 35.6 | 36.1 | 31.3 | top, unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 13 | Feralheart Treads (226803) | 32.3 |  |  | 1.5 | 33.8 | 32.8 | 34.2 | 36.0 | 30.6 | top, guide |  |
| 14 | Grovekeeper Stompers (281002) | 22.4 |  |  | 2.9 | 25.3 | 33.8 | 22.6 | 26.6 | 23.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Defiler's Leather Boots (20186) | 28.5 |  |  | 2.7 | 31.2 | 30.7 | 32.0 | 32.8 | 28.3 | top |  |
| 16 | Boots of Ferocity (22472) | 30.6 |  |  |  | 30.6 | 29.9 | 31.2 | 32.7 | 26.6 | top, guide |  |
| 17 | Shadowcraft Boots (16711) | 26.9 |  |  | 2.5 | 29.4 | 32.3 | 30.3 | 31.1 | 26.3 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Premier Dragonhide Boots (272462) | 26.1 |  |  | 4.2 | 30.2 | 30.0 | 30.6 | 31.7 | 28.4 | top |  |
| 19 | Dunestalker's Boots (20715) | 29.7 |  |  |  | 29.7 | 30.1 | 31.2 | 31.4 | 26.8 | top |  |
| 20 | Ash Covered Boots (18716) | 29.7 |  |  |  | 29.7 | 27.6 | 30.0 | 31.1 | 23.3 | top, guide |  |
| 21 | Feralheart Walkers (226794) | 28.0 |  |  | 1.5 | 29.4 | 29.7 | 30.3 | 30.9 | 27.2 | top |  |
| 22 | Dawn Treaders (19052) | 28.8 |  |  |  | 28.8 | 28.7 | 29.9 | 30.6 | 26.3 | top |  |
| 23 | Grovekeeper Stompers (273887) | 19.7 |  |  | 2.9 | 22.7 | 30.3 | 20.3 | 23.8 | 21.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 27 | Defiler's Lizardhide Boots (20167) | 26.2 |  |  | 1.2 | 27.4 | 26.8 | 27.9 | 28.9 | 24.9 | top |  |
| 28 | Premier Centurion's Wyrmhide Boots (273410) | 23.0 |  |  | 3.5 | 26.6 | 25.0 | 26.3 | 28.4 | 24.6 | set partner |  |
| 30 | Premier Centurion's Kodohide Boots (273418) | 22.3 |  |  | 3.5 | 25.9 | 24.4 | 25.7 | 27.6 | 23.9 | set partner |  |
| 33 | Cadaverous Walkers (14641) | 23.8 |  |  | 1.8 | 25.6 | 24.8 | 25.4 | 26.9 | 23.9 | guide: Cadaverous Garb: 2 piece bonus not modelled |  |
| 55 | Defias Enforcer's Prowlers (287021) | 21.0 |  |  |  | 21.0 | 20.7 | 20.9 | 22.0 | 19.9 | unvalued: set not in the sim |  |
| 65 | Grovekeeper Boots (280967) | 19.4 |  |  |  | 19.4 | 18.4 | 19.2 | 20.7 | 17.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 70 | Premier Kodohide Treads (272606) | 17.3 |  |  | 1.2 | 18.5 | 17.4 | 18.3 | 19.8 | 17.0 | unvalued: Champion's Refuge: 4 piece bonus not modelled |  |
| 74 | Grovekeeper Boots (273895) | 17.1 |  |  |  | 17.1 | 16.2 | 16.9 | 18.2 | 15.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 75 | Feralheart Galoshes (226774) | 15.6 |  |  | 1.5 | 17.1 | 16.4 | 17.0 | 18.2 | 15.7 | set partner |  |
| 76 | Feralheart Sandals (226781) | 15.6 |  |  | 1.5 | 17.1 | 16.3 | 17.0 | 18.2 | 15.7 | set partner |  |
| 78 | Wildheart Boots (16715) | 14.2 |  |  | 2.5 | 16.6 | 16.0 | 16.6 | 17.7 | 15.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Dreadmist Sandals (16704) | 11.2 |  |  | 0.6 | 11.8 | 10.8 | 11.6 | 12.7 | 10.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | The Postmaster's Treads (13391) | 10.3 |  |  | 1.2 | 11.5 | 10.8 | 11.4 | 12.4 | 10.6 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 124 | Devout Sandals (16691) | 8.5 |  |  | 0.6 | 9.1 | 8.6 | 9.0 | 9.7 | 8.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Magister's Boots (16682) | 7.8 |  |  | 0.6 | 8.4 | 8.0 | 8.4 | 9.0 | 7.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Stormcloth Boots (10039) | 7.6 |  |  |  | 7.6 | 7.0 | 7.5 | 8.2 | 6.9 | unvalued: set not in the sim |  |

## finger (40 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 19.9 |  |  |  | 19.9 | 36.8 | 17.1 | 20.4 | 19.4 | top | yes |
| 2 | Gloomrunner's Ring (278426) | 16.4 |  |  |  | 16.4 | 30.6 | 13.6 | 17.4 | 15.2 | top, current | yes |
| 3 | Ring of Last Light (278311) | 17.0 |  |  |  | 17.0 | 27.2 | 14.7 | 18.4 | 17.3 | top |  |
| 4 | Don Julio's Band (19325) | 15.2 |  |  |  | 15.2 | 26.9 | 12.3 | 16.6 | 15.4 | top, guide |  |
| 5 | The Uncertain Circle (278945) | 19.9 |  |  |  | 19.9 | 25.2 | 22.3 | 22.1 | 18.5 | top |  |
| 6 | Warden's Signet of Ferocity (275981) | 15.2 |  |  |  | 15.2 | 25.0 | 12.6 | 15.6 | 15.3 | top |  |
| 7 | Band of the Better Half (284716) | 17.1 |  |  |  | 17.1 | 24.4 | 18.0 | 18.7 | 18.1 | top |  |
| 8 | Cutthroat's Signet (272408) | 13.8 |  |  |  | 13.8 | 23.5 | 12.4 | 14.6 | 12.6 | top, guide |  |
| 9 | Watcher's Signet of Ferocity (275976) | 13.5 |  |  |  | 13.5 | 23.3 | 10.9 | 13.9 | 13.7 | top |  |
| 10 | Ring of Root and Star (278506) | 16.5 |  |  |  | 16.5 | 21.9 | 17.3 | 18.7 | 15.7 | top |  |
| 11 | Tracker's Signet of Ferocity (275972) | 11.6 |  |  |  | 11.6 | 21.3 | 9.0 | 11.9 | 11.8 | top |  |
| 12 | Warden's Signet of Vigilance (275984) | 17.3 |  |  |  | 17.3 | 21.0 | 18.0 | 20.2 | 15.0 | top, current |  |
| 13 | Watcher's Signet of Vigilance (275980) | 16.3 |  |  |  | 16.3 | 20.2 | 17.1 | 19.1 | 14.0 | top |  |
| 14 | Initiate's Signet of Ferocity (275968) | 10.5 |  |  |  | 10.5 | 20.1 | 7.9 | 10.8 | 10.6 | top |  |
| 15 | Nordrassil's Ward (279518) | 17.8 |  |  |  | 17.8 | 15.9 | 17.5 | 19.4 | 14.3 | top |  |
| 16 | Tarnished Elven Ring (18500) | 8.7 |  |  |  | 8.7 | 19.3 | 7.3 | 9.3 | 8.1 | top |  |
| 17 | Blackstone Ring (17713) | 9.1 |  |  |  | 9.1 | 19.0 | 6.6 | 9.3 | 9.4 | top |  |
| 18 | Tracker's Signet of Vigilance (275975) | 14.9 |  |  |  | 14.9 | 19.0 | 15.6 | 17.4 | 13.0 | top |  |
| 19 | Band of the Bound Wyrm (278395) | 6.6 |  |  |  | 6.6 | 18.7 | 3.3 | 6.9 | 6.7 | top |  |
| 20 | Signet of Darkhallow (278981) | 6.6 |  |  |  | 6.6 | 17.9 | 3.7 | 7.1 | 6.4 | top |  |
| 21 | Initiate's Signet of Vigilance (275971) | 12.8 |  |  |  | 12.8 | 17.2 | 13.6 | 15.1 | 11.3 | top |  |
| 22 | Loop of Lingering Echoes (278433) | 13.8 |  |  |  | 13.8 | 17.1 | 13.5 | 14.7 | 14.2 | top |  |
| 25 | Myrmidon's Signet (2246) | 14.6 |  |  |  | 14.6 | 14.6 | 15.0 | 15.4 | 13.7 | top |  |
| 26 | Ring of Awareness (272409) | 13.8 |  |  |  | 13.8 | 12.6 | 13.7 | 15.3 | 10.7 | top, guide |  |
| 27 | Legionnaire's Band (19510) | 14.4 |  |  |  | 14.4 | 15.0 | 15.2 | 15.0 | 13.4 | top |  |
| 29 | Basaltus' Seal (278269) | 13.6 |  |  |  | 13.6 | 12.6 | 13.5 | 14.9 | 11.4 | top |  |
| 30 | Band of the Steadfast Hero (22331) | 12.5 |  |  |  | 12.5 | 11.4 | 12.4 | 13.8 | 10.0 | guide |  |
| 31 | Drakeclaw Band of the Tiger (10795, suffix 694) | 12.8 |  |  |  | 12.8 | 13.2 | 13.7 | 13.7 | 10.8 | top |  |
| 32 | Painweaver Band (13098) | 11.5 |  |  |  | 11.5 | 13.6 | 11.1 | 12.8 | 11.4 | top |  |
| 33 | Magma Forged Band (22255) | 12.4 |  |  |  | 12.4 | 12.9 | 13.3 | 13.0 | 11.2 | top |  |
| 35 | Nighthunt Signet (278547) | 12.5 |  |  |  | 12.5 | 13.0 | 13.2 | 13.2 | 11.6 | top |  |
| 37 | Innervating Band (18701) | 11.7 |  |  |  | 11.7 | 11.8 | 12.9 | 12.6 | 10.1 | top |  |
| 47 | Band of Flesh (13373) | 10.8 |  |  |  | 10.8 | 10.2 | 10.8 | 11.4 | 9.9 | guide |  |
| 55 | Naglering (11669) | 8.7 | 1.2 |  |  | 9.9 | 8.5 | 9.8 | 11.0 | 7.7 | guide |  |
| 58 | Ouroboros Ring (260216) | 10.0 |  |  |  | 10.0 | 9.3 | 9.8 | 10.4 | 9.2 | guide |  |
| 64 | Ring of Demonic Potency (18315) | 8.7 |  |  |  | 8.7 | 7.3 | 8.6 | 10.0 | 6.2 | guide |  |
| 79 | Thrall's Resolve (12544) | 8.8 |  |  |  | 8.8 | 8.1 | 8.6 | 9.1 | 7.8 | guide |  |
| 92 | Ring of Protection (15855) | 6.9 |  |  |  | 6.9 | 5.7 | 6.6 | 7.2 | 5.7 | guide |  |
| 129 | The Postmaster's Seal (13392) | 2.0 |  |  | 1.2 | 3.2 | 2.9 | 3.1 | 3.4 | 3.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 163 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (58 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 18.7 |  |  | 18.7 | 18.7 | 18.7 | 18.7 | 18.7 | top, guide |  |
| 2 | Cannonball Runner (13382) | 1.5 | 12.0 |  |  | 13.5 | 18.4 | 12.3 | 13.6 | 13.7 | top, guide |  |
| 3 | Blackhand's Breadth (13965) | 6.0 | 8.0 |  |  | 13.9 | 16.2 | 13.6 | 15.0 | 14.1 | top | yes |
| 4 | Adaptive Combat Assistant (272437) | 5.3 | 4.4 |  |  | 9.6 | 15.9 | 10.6 | 10.9 | 10.5 | top, guide |  |
| 5 | Prism of Duality (278304) | 3.6 |  |  |  | 3.6 | 15.1 | 0.6 | 3.6 | 3.9 | top |  |
| 6 | Vigilance Charm (18370) | 4.4 | 9.5 |  |  | 13.9 | 14.4 | 13.9 | 13.8 | 14.1 | top, guide |  |
| 7 | Left Tusk of Umbrinoth (278990) | 3.3 |  |  |  | 3.3 | 13.9 | 0.6 | 3.3 | 3.6 | top |  |
| 8 | Eye of the Beast (13968) | 6.0 | 5.1 |  |  | 11.1 | 13.4 | 10.8 | 12.2 | 11.3 | top |  |
| 9 | Smolderweb's Eye (13213) | 3.3 |  |  |  | 3.3 | 12.8 | 0.8 | 3.3 | 3.5 | top |  |
| 10 | Seed of Eternity (278208) | 11.0 |  |  |  | 11.0 | 9.3 | 10.9 | 12.7 | 7.5 | top, current |  |
| 11 | The Hanging Thread (278939) | 11.7 |  |  |  | 11.7 | 12.4 | 11.2 | 12.2 | 11.7 | top |  |
| 12 | Rune of the Guard Captain (19120) | 5.0 |  |  |  | 5.0 | 12.1 | 3.2 | 4.9 | 5.3 | top |  |
| 13 | Defender's Grip Stabilizer (272440) | 10.0 |  |  |  | 10.0 | 8.3 | 10.0 | 11.7 | 5.7 | top, current | yes |
| 14 | Right Tusk of Umbrinoth (280573) | 5.3 |  |  |  | 5.3 | 11.5 | 6.3 | 6.5 | 6.1 | top |  |
| 15 | Darkmoon Card: Heroism (19287) | 0.0 | 10.6 |  |  | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | top |  |
| 16 | Everlook Pathcarver (274759) | 1.2 | 9.4 |  |  | 10.5 | 10.2 | 10.4 | 10.4 | 10.4 | top |  |
| 17 | Arena Grand Master (19024) | 4.4 | 6.1 |  |  | 10.5 | 9.2 | 9.8 | 9.9 | 7.6 | top |  |
| 18 | Infernal Lasso (219345) | 0.0 | 10.3 |  |  | 10.3 | 10.3 | 10.3 | 10.3 | 10.3 | top |  |
| 19 | Behemoth Bones (280065) | 7.0 | 2.3 |  |  | 9.3 | 10.2 | 9.3 | 9.2 | 9.6 | top |  |
| 20 | Darkmoon Card: Maelstrom (19289) | 0.0 | 9.9 |  |  | 9.9 | 9.9 | 9.9 | 9.9 | 9.9 | top, guide |  |
| 21 | Heart of Wyrmthalak (22321) | 0.1 | 9.8 |  |  | 9.9 | 9.8 | 9.8 | 9.8 | 9.9 | top, guide |  |
| 22 | Everlook Delivery Bot (274760) | 0.0 | 8.9 |  |  | 8.9 | 8.9 | 8.9 | 8.9 | 8.9 | top |  |
| 23 | Frostwolf Insignia Rank 6 (17909) | 8.8 |  |  |  | 8.8 | 6.2 | 7.4 | 7.7 | 3.1 | top, guide: unmodelled use |  |
| 24 | The Lion Horn of Stormwind (14557) | 6.1 | 1.5 |  |  | 7.6 | 6.6 | 7.6 | 8.7 | 5.0 | top, guide |  |
| 25 | Hand of Justice (11815) | 2.5 | 5.7 |  |  | 8.1 | 8.4 | 8.1 | 8.1 | 8.2 | top, guide |  |
| 26 | Flamebreak Talisman (280071) | 0.1 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | top |  |
| 27 | Defiler's Talisman (20072) | 4.0 | 3.4 |  |  | 7.4 | 6.8 | 7.3 | 7.8 | 7.1 | top, guide |  |
| 29 | Smokey's Lighter (13171) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | 7.2 | 7.2 | top |  |
| 37 | Mark of Tyranny (13966) | 4.4 | 1.0 |  |  | 5.4 | 4.1 | 4.7 | 4.8 | 2.5 | guide |  |
| 40 | Force of Will (11810) | 3.1 | 1.2 |  |  | 4.2 | 3.7 | 4.2 | 4.8 | 2.9 | guide |  |
| 43 | Frostwolf Insignia Rank 3 (17906) | 4.4 |  |  |  | 4.4 | 3.1 | 3.7 | 3.8 | 1.5 | unvalued: unmodelled use |  |
| 44 | Frostwolf Insignia Rank 4 (17907) | 4.4 |  |  |  | 4.4 | 3.1 | 3.7 | 3.8 | 1.5 | unvalued: unmodelled use |  |
| 45 | Frostwolf Insignia Rank 5 (17908) | 4.4 |  |  |  | 4.4 | 3.1 | 3.7 | 3.8 | 1.5 | unvalued: unmodelled use |  |
| 51 | Smoking Heart of the Mountain (11811) | 1.4 | 2.4 |  |  | 3.9 | 3.9 | 3.6 | 3.9 | 3.8 | guide |  |
| 54 | Mark of the Chosen (17774) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | 3.7 | 3.7 | guide |  |
| 56 | Ultra-Flash Shadow Reflector (18639) | 2.9 |  |  |  | 2.9 | 3.5 | 2.4 | 3.2 | 2.9 | unvalued: unmodelled use |  |
| 59 | Bolt's Charged Eyeball (280032) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | 3.5 | 3.5 | guide |  |
| 61 | Heart of the Scale (13164) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | 3.3 | guide |  |
| 76 | Heart of Noxxion (17744) | 0.7 |  |  |  | 0.7 | 0.5 | 0.6 | 0.6 | 0.6 | unvalued: unmodelled use |  |
| 79 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | guide |  |
| 90 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 115 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (65 of 931 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manual Crowd Pummeler (9449) | 10.0 | 69.1 |  |  | 79.0 | 80.1 | 79.4 | 79.1 | 78.9 | top, top two-hand, guide |  |
| 2 | Drazhuul, Harvester of Empires (278678) | 21.2 |  |  |  | 21.2 | 37.2 | 17.1 | 21.6 | 21.6 | top, top two-hand |  |
| 3 | Halberd of Regret (278228) | 34.0 |  |  |  | 34.0 | 32.8 | 34.2 | 37.1 | 29.0 | top, top two-hand, current | yes |
| 4 | Beastslayer's Trident (279910) | 19.8 |  |  |  | 19.8 | 36.2 | 18.0 | 20.9 | 17.9 | top, top two-hand |  |
| 5 | Legionite Glaive (250619) | 23.3 |  |  |  | 23.3 | 34.9 | 22.2 | 23.7 | 22.6 | top, top two-hand |  |
| 6 | Tuskblade Halberd (280059) | 23.7 |  |  |  | 23.7 | 34.7 | 26.5 | 27.2 | 23.6 | top, top two-hand, guide |  |
| 7 | Impervious Giant (11921) | 18.8 |  |  |  | 18.8 | 30.7 | 15.7 | 21.0 | 18.6 | top, top two-hand, guide |  |
| 8 | The Unstoppable Force (19323) | 25.6 |  |  |  | 25.6 | 30.3 | 24.9 | 28.2 | 25.7 | top, top two-hand, guide: unmodelled chance on hit |  |
| 9 | Sorlandris, Branch of a Thousand Shapes (278477) | 28.4 |  |  |  | 28.4 | 29.4 | 30.3 | 29.9 | 25.9 | top, top two-hand |  |
| 10 | Premier High Warlord's Pulverizer (272601) | 26.5 |  |  |  | 26.5 | 28.0 | 25.8 | 28.7 | 26.0 | top, top two-hand |  |
| 11 | Premier High Warlord's Pig Sticker (272602) | 26.5 |  |  |  | 26.5 | 28.0 | 25.8 | 28.7 | 26.0 | top, top two-hand |  |
| 12 | Worldspine Maul (278427) | 26.5 |  |  |  | 26.5 | 28.3 | 25.9 | 28.5 | 26.1 | top, top two-hand |  |
| 13 | Strataspike (278614) | 25.2 |  |  |  | 25.2 | 27.9 | 26.8 | 27.7 | 22.7 | top, top two-hand |  |
| 14 | Ancient Verdict (278991) | 25.2 |  |  |  | 25.2 | 23.6 | 24.8 | 26.9 | 22.3 | top, top two-hand |  |
| 15 | Ice Barbed Spear (19106) | 24.6 |  |  |  | 24.6 | 25.1 | 26.2 | 26.0 | 22.4 | top, top two-hand |  |
| 16 | Thorium Poleaxe (250615) | 23.6 |  |  |  | 23.6 | 24.7 | 25.5 | 24.8 | 21.3 | top, top two-hand |  |
| 17 | Enchanted Battlehammer (12776) | 6.0 |  |  |  | 6.0 | 25.4 | 1.1 | 6.1 | 6.5 | top |  |
| 18 | Hammer of Thundering Hooves (280018) | 22.3 |  |  |  | 22.3 | 25.0 | 21.8 | 23.8 | 22.4 | top |  |
| 19 | Pylon Poker (287046) | 14.0 |  |  |  | 14.0 | 25.0 | 11.6 | 13.9 | 14.7 | top |  |
| 20 | Soulrip Staff (278229) | 21.4 |  |  |  | 21.4 | 24.7 | 20.5 | 24.5 | 20.9 | top |  |
| 21 | Bear Poking Stick (274419) | 22.5 |  |  |  | 22.5 | 23.6 | 24.3 | 23.6 | 20.2 | top |  |
| 22 | Ironbark Staff (20220) | 21.1 |  |  |  | 21.1 | 24.3 | 20.2 | 23.9 | 20.1 | top |  |
| 23 | Stormwraith's Talon (278220) | 15.4 |  |  |  | 15.4 | 22.5 | 16.7 | 17.8 | 15.5 | top one-hand |  |
| 24 | Abysswalker Greathammer (280206) | 20.3 | 1.4 |  |  | 21.8 | 22.0 | 21.5 | 22.5 | 21.6 | top |  |
| 25 | Reforged Atal'ai Spear (286645) | 19.1 |  |  |  | 19.1 | 21.7 | 18.6 | 20.5 | 19.2 | top |  |
| 26 | Unyielding Maul (18531) | 19.6 |  |  |  | 19.6 | 16.3 | 19.2 | 21.6 | 14.1 | top, guide |  |
| 28 | Secare'alas, Edge of Shattering Skies (278461) | 6.6 | 2.6 |  |  | 9.2 | 21.3 | 5.9 | 9.5 | 9.3 | top one-hand |  |
| 31 | Greenhammer (279261) | 11.6 |  |  |  | 11.6 | 21.0 | 9.7 | 12.4 | 10.9 | top one-hand, guide |  |
| 32 | Fierce Mauler of the Tiger (15266, suffix 720) | 18.4 |  |  |  | 18.4 | 20.0 | 19.8 | 18.9 | 17.1 | top |  |
| 33 | Brutehammer of the Tiger (15267, suffix 720) | 18.4 |  |  |  | 18.4 | 20.0 | 19.8 | 18.9 | 17.1 | top |  |
| 50 | Shadowblade (2163) | 5.9 | 1.0 |  |  | 6.8 | 16.7 | 4.8 | 7.1 | 6.7 | top one-hand |  |
| 52 | Dream's Divide (279513) | 6.7 |  |  |  | 6.7 | 15.8 | 4.1 | 7.1 | 6.7 | top one-hand |  |
| 54 | Bandalar's Grasp (278209) | 5.3 |  |  |  | 5.3 | 15.6 | 2.5 | 5.6 | 5.4 | top one-hand |  |
| 56 | Mastersmith's Hammer (18048) | 6.4 |  |  |  | 6.4 | 15.5 | 3.8 | 6.7 | 6.3 | top one-hand |  |
| 66 | Swiftstrike Cudgel (11964) | 5.3 |  |  |  | 5.3 | 13.2 | 3.7 | 5.5 | 5.0 | top one-hand |  |
| 68 | Premier High Warlord's Razor (272596) | 12.0 |  |  |  | 12.0 | 13.0 | 11.7 | 12.9 | 11.9 | top one-hand |  |
| 69 | Premier High Warlord's Right Claw (272597) | 12.0 |  |  |  | 12.0 | 13.0 | 11.7 | 12.9 | 11.9 | top one-hand |  |
| 70 | Premier High Warlord's Bludgeon (272600) | 12.0 |  |  |  | 12.0 | 13.0 | 11.7 | 12.9 | 11.9 | top one-hand |  |
| 72 | Flame Wrath (11809) | 10.1 | 1.9 |  |  | 12.0 | 11.7 | 11.9 | 12.5 | 11.7 | guide |  |
| 74 | Lefty's Brass Knuckle (22317) | 10.5 |  |  |  | 10.5 | 11.4 | 11.5 | 10.9 | 9.5 | top one-hand |  |
| 78 | Edge of Obsession (278670) | 10.1 |  |  |  | 10.1 | 10.3 | 11.2 | 10.9 | 8.7 | top one-hand |  |
| 79 | Mindfang (20214) | 9.4 |  |  |  | 9.4 | 11.1 | 9.0 | 10.8 | 9.2 | top one-hand |  |
| 84 | Tooth of the Matriarch (280021) | 9.2 |  |  |  | 9.2 | 10.6 | 9.8 | 10.0 | 8.3 | top one-hand |  |
| 86 | Tunnelweb Pincer (280085) | 9.3 |  |  |  | 9.3 | 10.1 | 9.7 | 10.3 | 8.5 | top one-hand |  |
| 87 | Scout's Blade (19542) | 9.2 |  |  |  | 9.2 | 9.4 | 10.2 | 9.9 | 7.9 | top one-hand |  |
| 88 | Bagh Nakh (250618) | 9.2 |  |  |  | 9.2 | 9.4 | 10.2 | 9.9 | 7.9 | top one-hand |  |
| 90 | King Mosh's Tooth (286613) | 9.0 |  |  |  | 9.0 | 9.8 | 9.9 | 9.4 | 8.1 | top one-hand |  |
| 91 | Scarlet Kris (5267) | 9.1 |  |  |  | 9.1 | 9.0 | 9.9 | 9.9 | 8.0 | top one-hand |  |
| 98 | Enchanted Azsharite Felbane Staff (10698) | 8.2 |  |  |  | 8.2 | 9.2 | 8.2 | 8.0 | 8.5 | unvalued: unmodelled use |  |
| 120 | Hammer of the Titans (12796) | 6.6 |  |  |  | 6.6 | 7.5 | 6.6 | 6.5 | 6.9 | unvalued: unmodelled chance on hit |  |
| 121 | Spire of the Stoneshaper (12532) | 6.7 |  |  |  | 6.7 | 5.9 | 6.6 | 7.5 | 6.2 | unvalued: unmodelled use |  |
| 170 | Enchanted Azsharite Felbane Dagger (10697) | 3.7 |  |  |  | 3.7 | 4.2 | 3.7 | 3.6 | 3.8 | unvalued: unmodelled use |  |
| 176 | Fist of Stone (17733) | 3.7 |  |  |  | 3.7 | 3.1 | 3.6 | 4.1 | 3.4 | unvalued: unmodelled chance on hit |  |
| 190 | Eskhandar's Right Claw (18203) | 0.0 | 1.2 |  | 1.9 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | set partner |  |
| 215 | Fist of the Damned (10804) | 1.5 |  |  |  | 1.5 | 1.3 | 1.5 | 1.8 | 0.9 | unvalued: unmodelled chance on hit |  |
| 222 | Fist of Stone (17943) | 1.0 |  |  |  | 1.0 | 0.8 | 1.0 | 1.0 | 0.8 | unvalued: unmodelled chance on hit |  |
| 242 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 246 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 247 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 249 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 251 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 252 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 253 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 254 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 258 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 724 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scepter of Interminable Focus (22329) | 7.5 |  |  |  | 7.5 | 14.6 | 5.9 | 8.5 | 7.7 | top |  |
| 2 | Skull of Burning Shadows (13524) | 4.5 |  |  |  | 4.5 | 14.4 | 1.7 | 4.6 | 4.7 | top |  |
| 3 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 11.2 |  |  |  | 11.2 | 12.2 | 12.1 | 11.6 | 10.4 | top |  |
| 4 | Master's Rod of the Tiger (15942, suffix 699) | 11.2 |  |  |  | 11.2 | 12.2 | 12.1 | 11.6 | 10.4 | top |  |
| 5 | Eternal Rod of the Tiger (15989, suffix 699) | 11.2 |  |  |  | 11.2 | 12.2 | 12.1 | 11.6 | 10.4 | top |  |
| 6 | Tome of Knowledge (13385) | 10.9 |  |  |  | 10.9 | 11.3 | 11.4 | 11.4 | 10.1 | top |  |
| 7 | Elegant Scepter of the Tiger (15940, suffix 696) | 10.2 |  |  |  | 10.2 | 11.1 | 11.0 | 10.5 | 9.5 | top |  |
| 8 | Bonecaster's Star of the Tiger (15986, suffix 696) | 10.2 |  |  |  | 10.2 | 11.1 | 11.0 | 10.5 | 9.5 | top |  |
| 9 | Astral Orb of the Tiger (15987, suffix 696) | 10.2 |  |  |  | 10.2 | 11.1 | 11.0 | 10.5 | 9.5 | top |  |
| 10 | Resplendent Orb of the Tiger (15988, suffix 696) | 10.2 |  |  |  | 10.2 | 11.1 | 11.0 | 10.5 | 9.5 | top |  |
| 11 | Cloud Stone (17737) | 2.3 |  |  |  | 2.3 | 10.7 | 0.6 | 2.6 | 2.5 | top |  |
| 12 | Abjurer's Crystal of the Tiger (9944, suffix 693) | 9.2 |  |  |  | 9.2 | 10.0 | 9.9 | 9.5 | 8.5 | top |  |
| 13 | Duskwoven Branch of the Tiger (15936, suffix 693) | 9.2 |  |  |  | 9.2 | 10.0 | 9.9 | 9.5 | 8.5 | top |  |
| 14 | Mystical Orb of the Tiger (15938, suffix 693) | 9.2 |  |  |  | 9.2 | 10.0 | 9.9 | 9.5 | 8.5 | top |  |
| 15 | Councillor's Scepter of the Tiger (15939, suffix 693) | 9.2 |  |  |  | 9.2 | 10.0 | 9.9 | 9.5 | 8.5 | top |  |
| 16 | Opulent Scepter of the Tiger (15984, suffix 693) | 9.2 |  |  |  | 9.2 | 10.0 | 9.9 | 9.5 | 8.5 | top |  |
| 17 | Arachnidian Branch of the Tiger (15985, suffix 693) | 9.2 |  |  |  | 9.2 | 10.0 | 9.9 | 9.5 | 8.5 | top |  |
| 18 | Gossamer Rod of the Tiger (7557, suffix 690) | 8.2 |  |  |  | 8.2 | 8.9 | 8.8 | 8.4 | 7.6 | top |  |
| 19 | Bloodwoven Rod of the Tiger (15982, suffix 690) | 8.2 |  |  |  | 8.2 | 8.9 | 8.8 | 8.4 | 7.6 | top |  |
| 20 | Gaea's Scepter of the Tiger (15983, suffix 690) | 8.2 |  |  |  | 8.2 | 8.9 | 8.8 | 8.4 | 7.6 | top |  |
| 21 | Premier High Warlord's Tome of Destruction (272685) | 6.4 |  |  |  | 6.4 | 5.6 | 6.2 | 7.1 | 5.9 | top |  |
| 22 | Drakestone of the Falcon (10796, suffix 441) | 5.8 |  |  |  | 5.8 | 6.2 | 6.6 | 6.2 | 4.9 | top |  |
| 23 | Tome of the Darkspear Prophecy (272087) | 5.7 |  |  |  | 5.7 | 4.9 | 5.6 | 6.3 | 5.3 | top |  |
| 33 | Furbolg Medicine Pouch (16768) | 3.4 |  |  |  | 3.4 | 2.9 | 3.3 | 3.7 | 3.1 | unvalued: unmodelled use |  |
| 63 | Testament of Hope (13315) | -0.0 |  |  |  | -0.0 | -0.0 | -0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Lapidis Tankard of Tidesippe (4696) | -8.7 |  |  |  | -8.7 | -9.2 | -9.9 | -9.2 | -7.3 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Enraged Idol (272428) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | 3.7 | 3.7 | top, current |  |
| 2 | Idol of the Ursine Twins (279251) | 0.0 | 1.1 |  |  | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | top, guide |  |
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


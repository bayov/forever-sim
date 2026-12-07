# Shortlist: shaman_warden_max_threat

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `345a64b5980a164cf91b`, in 4m45s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 11.0% (above 8% hit), Defense 309.0 (below 440 Defense).

Final set: hit 11.0% (above 8% hit), Defense 309.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 69.6286, Crit 16.8508, Parry 16.3791, Hit 15.6612, Dodge 12.9485, SpellPenetration 2.8722
- below 8% hit: Expertise 78.9014, Hit 59.2233, Parry 15.3725, Crit 12.7473, Dodge 11.8037, SpellPenetration 2.9107
- above 8% hit: Expertise 70.5834, Hit 17.4057, Crit 16.4920, Parry 16.1774, Dodge 12.7238, SpellPenetration 2.7826
- below 440 Defense: Expertise 70.9299, Crit 17.0897, Hit 16.1771, Parry 12.0468, Dodge 8.3689, SpellPenetration 3.0336
- above 440 Defense: Expertise 70.5555, Parry 21.6684, Crit 17.6410, Dodge 17.3433, Hit 16.2588, SpellPenetration 3.0649

## head (35 of 1903 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 76.4 |  |  |  | 76.4 | 158.5 | 79.1 | 71.2 | 80.6 | top |  |
| 2 | Scarlet Executioner's Guise (284086) | 60.6 |  |  |  | 60.6 | 124.4 | 63.1 | 60.9 | 60.8 | top |  |
| 3 | Blue Dragonscale Helm (252604) | 81.2 |  |  |  | 81.2 | 121.4 | 81.9 | 76.8 | 76.5 | top |  |
| 4 | Defias Enforcer's Mask (287019) | 112.8 |  |  |  | 112.8 | 120.5 | 113.7 | 110.8 | 109.8 | top, unvalued: set not in the sim |  |
| 5 | Black Dragonscale Helm (252605) | 114.1 |  |  |  | 114.1 | 100.5 | 111.9 | 103.5 | 115.8 | top, current | yes |
| 6 | Coif of The Five Thunders (227002) | 107.0 |  |  | 7.2 | 114.2 | 106.4 | 112.5 | 108.3 | 107.9 | top |  |
| 7 | Face of The Five Thunders (227021) | 105.2 |  |  | 7.2 | 112.4 | 104.5 | 111.3 | 106.7 | 106.2 | top |  |
| 8 | Carrion Scorpid Helm (18479) | 63.8 |  |  |  | 63.8 | 105.1 | 65.0 | 59.0 | 58.4 | top |  |
| 9 | Tattered Leather Hood (18698) | 64.8 |  |  |  | 64.8 | 104.0 | 66.1 | 57.9 | 62.8 | top |  |
| 10 | Braincage (12549) | 59.9 |  |  |  | 59.9 | 102.0 | 61.2 | 56.0 | 55.2 | top |  |
| 11 | Outlaw's Collar (279253) | 100.1 |  |  |  | 100.1 | 85.6 | 98.5 | 88.9 | 100.8 | top |  |
| 12 | Chief Architect's Monocle (11839) | 57.9 |  |  |  | 57.9 | 99.8 | 59.2 | 55.5 | 54.5 | top |  |
| 13 | Skyfury Helm (20134) | 98.2 |  |  |  | 98.2 | 89.4 | 97.3 | 92.8 | 92.5 | top |  |
| 14 | Spellweaver's Turban (22267) | 55.1 |  |  |  | 55.1 | 95.8 | 56.0 | 54.1 | 53.5 | top |  |
| 15 | Beaststalker's Cap (16677) | 85.9 |  |  | 6.6 | 92.5 | 84.1 | 91.2 | 80.5 | 91.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Crown of The Five Thunders (227013) | 84.3 |  |  | 7.2 | 91.5 | 84.7 | 90.5 | 85.0 | 83.9 | top |  |
| 17 | Backwood Helm (18421) | 91.2 |  |  |  | 91.2 | 79.3 | 89.6 | 80.6 | 91.3 | top, guide |  |
| 18 | Helm of Narv (2245) | 91.2 |  |  |  | 91.2 | 83.2 | 90.3 | 79.1 | 88.5 | top, guide |  |
| 19 | Eye of Rend (12587) | 75.7 |  |  |  | 75.7 | 89.8 | 76.0 | 73.2 | 73.6 | top |  |
| 20 | Dinofrill Casque (280019) | 86.4 |  |  |  | 86.4 | 75.5 | 85.2 | 75.4 | 85.0 | top, guide |  |
| 21 | Coif of Elements (16667) | 79.0 |  |  | 7.4 | 86.4 | 83.1 | 85.6 | 80.5 | 79.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Warbear Helm (252485) | 85.4 |  |  |  | 85.4 | 78.4 | 84.6 | 76.5 | 83.6 | top |  |
| 23 | Shapeshifter's Helm (270117) | 71.2 |  |  |  | 71.2 | 63.5 | 69.6 | 59.2 | 79.9 | top |  |
| 24 | Crown of Tyranny (13359) | 79.8 |  |  |  | 79.8 | 73.6 | 79.3 | 74.2 | 74.4 | top |  |
| 25 | Cap of the Scarlet Savant (12752) | 78.9 |  |  |  | 78.9 | 69.0 | 77.8 | 75.5 | 75.5 | top |  |
| 26 | Helm of Latent Power (18807) | 78.4 |  |  |  | 78.4 | 71.7 | 77.4 | 72.7 | 72.0 | top |  |
| 27 | Shadowcraft Cap (16707) | 68.9 |  |  | 6.3 | 75.2 | 67.3 | 74.2 | 65.9 | 76.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Savage Gladiator Helm (11729) | 71.0 |  |  |  | 71.0 | 65.4 | 70.4 | 61.6 | 67.7 | guide: set not in the sim |  |
| 34 | Dreadmist Mask (16698) | 61.8 |  |  | 7.2 | 69.0 | 66.0 | 68.2 | 65.1 | 63.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Wildheart Cowl (16720) | 55.6 |  |  | 12.4 | 68.1 | 65.8 | 67.6 | 64.6 | 63.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Magister's Crown (16686) | 60.7 |  |  | 7.2 | 67.9 | 65.0 | 67.0 | 64.5 | 63.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | The Postmaster's Band (13390) | 59.8 |  |  | 6.1 | 65.9 | 62.9 | 65.1 | 62.6 | 61.2 | set partner |  |
| 56 | Devout Crown (16693) | 54.0 |  |  | 7.2 | 61.2 | 58.9 | 60.6 | 57.7 | 56.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Twilight Cultist Cowl (20408) | 3.7 |  |  |  | 3.7 | 3.7 | 3.7 | 3.0 | 3.0 | unvalued: set not in the sim |  |
| 162 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (28 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 36.5 |  |  |  | 36.5 | 92.6 | 38.5 | 33.3 | 40.6 | top |  |
| 2 | Star of Mystaria (12103) | 36.3 |  |  |  | 36.3 | 92.3 | 38.4 | 35.8 | 35.2 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 41.3 |  |  |  | 41.3 | 83.5 | 42.7 | 40.5 | 40.0 | top |  |
| 4 | Beads of Ogre Might (22150) | 35.2 |  |  |  | 35.2 | 77.9 | 37.0 | 35.5 | 35.4 | top |  |
| 5 | Everstaring Abomination Eye (284097) | 29.4 |  |  |  | 29.4 | 72.5 | 31.1 | 28.2 | 27.5 | top |  |
| 6 | Pendant of Celerity (22340) | 31.8 |  |  |  | 31.8 | 72.0 | 33.1 | 29.7 | 35.7 | top |  |
| 7 | Sentimental Locket (276740) | 23.6 |  |  |  | 23.6 | 66.7 | 25.3 | 24.5 | 24.7 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 52.1 |  |  |  | 52.1 | 44.8 | 51.2 | 46.4 | 57.3 | top, current | yes |
| 9 | Talisman of Evasion (13177) | 33.1 |  |  |  | 33.1 | 28.9 | 32.1 | 23.3 | 46.2 | top, guide |  |
| 10 | Evil Eye Pendant (18381) | 32.7 |  |  |  | 32.7 | 27.2 | 31.5 | 25.1 | 44.7 | top, guide |  |
| 11 | Lady Maye's Pendant (14558) | 43.6 |  |  |  | 43.6 | 41.4 | 43.0 | 41.5 | 40.5 | top |  |
| 12 | Artifact Seeker's Pendant (277202) | 37.3 |  |  |  | 37.3 | 33.6 | 36.9 | 33.9 | 38.1 | top |  |
| 13 | Scout's Medallion (19534) | 34.4 |  |  |  | 34.4 | 29.0 | 33.6 | 29.1 | 37.5 | top |  |
| 14 | Verek's Collar (11755) | 30.4 |  |  |  | 30.4 | 28.6 | 30.0 | 23.7 | 37.1 | top, guide |  |
| 15 | Prismatic Pendant of Eluding (12048, suffix 1772) | 27.5 |  |  |  | 27.5 | 23.3 | 26.8 | 20.5 | 34.8 | top |  |
| 16 | Orb of the Darkmoon (19426) | 34.5 |  |  |  | 34.5 | 32.3 | 33.9 | 32.7 | 31.7 | top |  |
| 17 | Beads of Ogre Mojo (22149) | 34.5 |  |  |  | 34.5 | 32.5 | 33.9 | 32.9 | 32.2 | top |  |
| 18 | Emberfury Talisman (12929) | 33.7 |  |  |  | 33.7 | 28.8 | 33.2 | 33.2 | 32.6 | top |  |
| 19 | Museum Keeper's Chain (281636) | 33.1 |  |  |  | 33.1 | 31.3 | 32.6 | 31.3 | 30.5 | top |  |
| 20 | Woven Ivy Necklace (19159) | 31.5 |  |  |  | 31.5 | 27.7 | 31.0 | 28.1 | 33.1 | top |  |
| 21 | Jungle Necklace of Eluding (12046, suffix 1769) | 25.9 |  |  |  | 25.9 | 22.0 | 25.3 | 19.2 | 32.9 | top |  |
| 22 | Barbed Thorn Necklace (18289) | 32.2 |  |  |  | 32.2 | 30.2 | 31.7 | 30.7 | 30.1 | top |  |
| 23 | Archlight Talisman (15856) | 32.1 |  |  |  | 32.1 | 30.3 | 31.6 | 30.5 | 29.9 | top |  |
| 24 | Mark of Fordring (15411) | 30.4 |  |  |  | 30.4 | 25.6 | 30.0 | 31.3 | 32.0 | top |  |
| 26 | Granite Necklace of the Tiger (12036, suffix 696) | 27.5 |  |  |  | 27.5 | 23.5 | 27.0 | 25.4 | 31.4 | top |  |
| 27 | Conqueror's Medallion (12059) | 31.1 |  |  |  | 31.1 | 28.5 | 30.8 | 28.9 | 31.2 | top |  |
| 31 | Vision of Voodress (19608) | 29.4 |  |  |  | 29.4 | 28.2 | 29.3 | 28.1 | 27.2 | top |  |
| 83 | Lei of Lilies (1315) | 11.5 |  |  |  | 11.5 | 11.2 | 11.6 | 10.2 | 9.2 | unvalued: unmodelled use |  |

## shoulder (37 of 1614 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of The Five Thunders (227019) | 130.1 |  |  | 7.2 | 137.3 | 144.1 | 137.7 | 133.7 | 132.8 | top, current | yes |
| 2 | Pauldrons of The Five Thunders (227003) | 77.2 |  |  | 7.2 | 84.5 | 125.1 | 85.4 | 79.3 | 78.6 | top |  |
| 3 | Truestrike Shoulders (12927) | 53.7 |  |  |  | 53.7 | 118.0 | 56.3 | 52.3 | 52.1 | top |  |
| 4 | Spaulders of Containment (287022) | 109.9 |  |  |  | 109.9 | 117.9 | 110.8 | 107.0 | 106.2 | top |  |
| 5 | Hermit's Pauldron (275737) | 51.1 |  |  |  | 51.1 | 106.7 | 53.3 | 49.1 | 49.0 | top |  |
| 6 | Savage Gladiator Shoulders (277117) | 59.3 |  |  |  | 59.3 | 101.5 | 61.0 | 55.3 | 54.9 | top, unvalued: set not in the sim |  |
| 7 | Wyrmhide Spaulders (12082) | 36.4 |  |  |  | 36.4 | 101.3 | 39.0 | 36.1 | 36.4 | top |  |
| 8 | Defiler's Chain Pauldrons (20158) | 88.9 |  |  | 7.0 | 95.9 | 87.3 | 94.5 | 83.8 | 94.6 | top, guide |  |
| 9 | Darkspear Epaulets (272106) | 91.1 |  |  |  | 91.1 | 77.1 | 89.4 | 78.8 | 94.9 | top, guide |  |
| 10 | Defiler's Mail Pauldrons (20203) | 85.6 |  |  | 7.0 | 92.6 | 86.8 | 91.7 | 83.9 | 88.5 | top |  |
| 11 | Death's Clutch (14503) | 66.4 |  |  |  | 66.4 | 87.6 | 66.7 | 61.4 | 66.9 | top |  |
| 12 | Soulstealer Mantle (13374) | 45.1 |  |  |  | 45.1 | 87.5 | 46.5 | 44.1 | 43.8 | top |  |
| 13 | Darkspear Pauldrons (272105) | 81.4 |  |  |  | 81.4 | 67.6 | 79.7 | 71.1 | 87.1 | top |  |
| 14 | Defiler's Leather Shoulders (20194) | 77.2 |  |  | 7.0 | 84.2 | 76.4 | 83.2 | 74.8 | 85.0 | top |  |
| 15 | Defiler's Lizardhide Shoulders (20175) | 81.5 |  |  | 2.7 | 84.2 | 77.9 | 83.3 | 76.1 | 82.4 | top |  |
| 16 | Darkspear Shoulderguards (272958) | 78.6 |  |  |  | 78.6 | 75.1 | 77.6 | 72.0 | 70.9 | top |  |
| 17 | Naga Scale Spaulders (279829) | 40.2 |  |  |  | 40.2 | 74.3 | 41.5 | 36.0 | 35.4 | top |  |
| 18 | Bone Golem Shoulders (18686) | 70.1 |  |  |  | 70.1 | 62.4 | 68.8 | 60.1 | 70.8 | top, guide |  |
| 19 | Stratholme Militia Shoulderguard (18742) | 67.4 |  |  |  | 67.4 | 59.1 | 66.2 | 57.0 | 69.5 | top |  |
| 20 | Darkspear Shoulders (272104) | 67.8 |  |  |  | 67.8 | 64.7 | 67.0 | 62.9 | 61.6 | top |  |
| 21 | Pauldrons of Elements (16669) | 59.4 |  |  | 7.4 | 66.8 | 65.1 | 66.3 | 61.8 | 60.9 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Beaststalker's Mantle (16679) | 59.6 |  |  | 6.6 | 66.2 | 61.2 | 65.5 | 57.5 | 62.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Shadowcraft Spaulders (16708) | 55.3 |  |  | 6.3 | 61.6 | 62.4 | 60.8 | 53.1 | 65.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Defiler's Epaulets (20176) | 61.8 |  |  | 2.7 | 64.5 | 61.9 | 63.9 | 59.3 | 57.6 | top |  |
| 25 | Darkspear Shoulderpads (272103) | 63.5 |  |  |  | 63.5 | 60.5 | 62.7 | 59.5 | 58.2 | top |  |
| 26 | Demondash Spaulders (18320) | 62.2 |  |  |  | 62.2 | 56.2 | 61.5 | 54.1 | 61.9 | top |  |
| 27 | Golden Mantle of the Dawn (19058) | 60.4 |  |  |  | 60.4 | 55.1 | 59.8 | 54.0 | 59.8 | top |  |
| 29 | Mantle of The Five Thunders (227011) | 52.6 |  |  | 7.2 | 59.8 | 57.8 | 59.3 | 54.2 | 52.9 | set partner |  |
| 30 | Wyrmtongue Shoulders (13358) | 55.1 |  |  |  | 55.1 | 46.8 | 54.0 | 46.1 | 59.3 | top |  |
| 33 | Wildheart Spaulders (16718) | 45.6 |  |  | 12.4 | 58.0 | 56.1 | 57.5 | 54.6 | 53.4 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Stormshroud Shoulders (15058) | 49.4 |  |  | 3.5 | 52.9 | 47.1 | 52.3 | 45.4 | 54.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 43 | Dreadmist Mantle (16701) | 46.8 |  |  | 7.2 | 54.0 | 51.8 | 53.4 | 50.7 | 49.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Necropile Mantle (14633) | 44.0 |  |  | 8.7 | 52.7 | 50.7 | 52.2 | 49.1 | 47.7 | set partner |  |
| 52 | Magister's Mantle (16689) | 43.8 |  |  | 7.2 | 51.0 | 48.9 | 50.4 | 48.5 | 47.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Devout Mantle (16695) | 37.3 |  |  | 7.2 | 44.5 | 42.9 | 44.1 | 42.4 | 41.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Defias Enforcer's Shoulderpads (276741) | 43.0 |  |  |  | 43.0 | 39.6 | 42.7 | 40.7 | 40.6 | unvalued: set not in the sim |  |
| 155 | Twilight Cultist Mantle (20406) | 3.4 |  |  |  | 3.4 | 3.4 | 3.4 | 2.7 | 2.7 | unvalued: set not in the sim |  |

## back (35 of 1448 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 44.2 |  |  |  | 44.2 | 85.9 | 45.3 | 43.6 | 43.4 | top |  |
| 2 | Howler's Furs (272414) | 41.1 |  |  |  | 41.1 | 83.6 | 42.8 | 40.7 | 40.6 | top |  |
| 3 | Stalwart Cloak (272415) | 37.3 |  |  |  | 37.3 | 80.3 | 39.0 | 34.4 | 33.9 | top |  |
| 4 | Cloak of Flames (3475) | 21.2 |  |  |  | 21.2 | 64.7 | 22.9 | 21.5 | 20.9 | top |  |
| 5 | Shifting Cloak (18511) | 51.4 |  |  |  | 51.4 | 44.1 | 50.3 | 40.7 | 59.3 | top, current |  |
| 6 | Cloak of the Tidemistress (276737) | 26.7 |  |  |  | 26.7 | 48.0 | 27.6 | 24.1 | 23.6 | top |  |
| 7 | Windserpent Scaled Cloak (284866) | 25.9 |  |  |  | 25.9 | 44.3 | 26.3 | 23.2 | 29.1 | top |  |
| 8 | Cape of the Black Baron (13340) | 37.3 |  |  |  | 37.3 | 31.7 | 36.6 | 33.3 | 42.3 | top |  |
| 9 | Pale Moon Cloak (18734) | 29.6 |  |  |  | 29.6 | 41.7 | 30.1 | 28.2 | 27.8 | top |  |
| 10 | Shadow Prowler's Cloak (22269) | 37.6 |  |  |  | 37.6 | 31.9 | 36.8 | 31.7 | 40.7 | top |  |
| 11 | Stoneskin Gargoyle Cape (13397) | 40.6 |  |  |  | 40.6 | 36.9 | 40.1 | 35.9 | 40.1 | top, guide |  |
| 12 | Deathguard's Cloak (20068) | 39.9 |  |  |  | 39.9 | 36.9 | 39.6 | 37.4 | 40.1 | top |  |
| 13 | Tattered Kirin Tor Cloak (286994) | 18.7 |  |  |  | 18.7 | 40.0 | 19.4 | 18.3 | 18.2 | top |  |
| 14 | Predator's Shroud (287044) | 37.0 |  |  |  | 37.0 | 33.2 | 36.5 | 32.6 | 37.3 | top |  |
| 15 | Hide of the Wild (18510) | 37.0 |  |  |  | 37.0 | 35.0 | 36.4 | 34.8 | 34.1 | top |  |
| 16 | Blackveil Cape (11626) | 32.0 |  |  |  | 32.0 | 26.9 | 31.3 | 28.2 | 36.4 | top |  |
| 17 | Fel Cape (279269) | 36.0 |  |  |  | 36.0 | 31.3 | 35.6 | 33.6 | 33.4 | top |  |
| 18 | Cloak of Earth and Sky (279270) | 35.9 |  |  |  | 35.9 | 34.1 | 35.5 | 32.9 | 31.5 | top |  |
| 19 | Shroud of Arcane Mastery (22330) | 35.8 |  |  |  | 35.8 | 35.1 | 35.3 | 34.3 | 33.8 | top |  |
| 20 | Regal Direhorn Drape (280045) | 35.5 |  |  |  | 35.5 | 33.6 | 35.2 | 33.8 | 33.3 | top |  |
| 21 | Shroud of the Exile (15421) | 34.4 |  |  |  | 34.4 | 32.6 | 33.9 | 32.4 | 31.5 | top |  |
| 22 | Chromatic Cloak (18509) | 34.2 |  |  |  | 34.2 | 29.7 | 33.9 | 33.3 | 32.2 | top |  |
| 23 | Blisterbane Wrap (12552) | 29.6 |  |  |  | 29.6 | 24.4 | 28.9 | 24.8 | 33.5 | top |  |
| 24 | Master's Cloak of the Tiger (10249, suffix 696) | 29.8 |  |  |  | 29.8 | 25.8 | 29.3 | 27.2 | 33.3 | top |  |
| 25 | Adventurer's Cape of the Tiger (10258, suffix 696) | 29.8 |  |  |  | 29.8 | 25.8 | 29.3 | 27.2 | 33.3 | top |  |
| 26 | Masterwork Cape of the Tiger (10267, suffix 696) | 29.8 |  |  |  | 29.8 | 25.8 | 29.3 | 27.2 | 33.3 | top |  |
| 27 | Supreme Cape of the Tiger (15437, suffix 696) | 29.8 |  |  |  | 29.8 | 25.8 | 29.3 | 27.2 | 33.3 | top |  |
| 28 | Cloak of the Cosmos (18389) | 33.2 |  |  |  | 33.2 | 31.6 | 32.8 | 31.2 | 30.5 | top |  |
| 29 | Cloak of the Fleshborer (280062) | 32.7 |  |  |  | 32.7 | 29.7 | 32.3 | 29.9 | 32.9 | top |  |
| 30 | The Emperor's New Cape (11930) | 31.7 |  |  |  | 31.7 | 28.4 | 31.3 | 27.0 | 31.0 | top, guide |  |
| 31 | Phantasmal Cloak (18689) | 31.4 |  |  |  | 31.4 | 30.3 | 31.4 | 29.3 | 29.0 | top |  |
| 32 | Royal Tribunal Cloak (13376) | 31.4 |  |  |  | 31.4 | 29.9 | 30.9 | 29.6 | 29.0 | top |  |
| 37 | Heliotrope Cloak (18496) | 31.1 |  |  |  | 31.1 | 26.4 | 30.5 | 30.4 | 30.8 | top |  |
| 39 | Redoubt Cloak (18495) | 26.3 |  |  |  | 26.3 | 25.4 | 25.8 | 20.1 | 30.2 | guide |  |
| 56 | Horseman's Unyielding Shroud (284100) | 29.8 |  |  |  | 29.8 | 28.6 | 29.8 | 28.3 | 27.9 | unvalued: set not in the sim |  |

## chest (35 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Furbolg Rib Protector (280084) | 91.0 |  |  |  | 91.0 | 148.7 | 92.6 | 80.4 | 91.8 | top, guide |  |
| 2 | Robes of Dark Summons (280057) | 68.9 |  |  |  | 68.9 | 145.0 | 71.5 | 66.6 | 66.0 | top |  |
| 3 | Dawn Armor (252483) | 103.4 |  |  |  | 103.4 | 130.1 | 102.9 | 92.1 | 114.6 | top |  |
| 4 | Onyxia Scale Breastplate (15141) | 126.7 |  |  |  | 126.7 | 114.7 | 125.2 | 115.1 | 122.6 | top, current |  |
| 5 | Chain of The Five Thunders (227024) | 113.4 |  |  | 7.2 | 120.6 | 112.2 | 119.3 | 113.9 | 113.6 | top |  |
| 6 | Cutthroat Chestguard (276739) | 71.6 |  |  |  | 71.6 | 113.3 | 73.2 | 66.4 | 65.9 | top |  |
| 7 | Shadowcraft Tunic (16721) | 79.3 |  |  | 6.3 | 85.5 | 110.9 | 85.6 | 75.2 | 89.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Savage Gladiator Chain (11726) | 106.0 |  |  |  | 106.0 | 93.2 | 104.7 | 96.7 | 105.4 | top, guide: set not in the sim |  |
| 9 | Vest of The Five Thunders (227004) | 98.1 |  |  | 7.2 | 105.3 | 102.0 | 103.9 | 98.4 | 97.0 | top |  |
| 10 | Beaststalker's Tunic (16674) | 96.8 |  |  | 6.6 | 103.4 | 94.2 | 102.1 | 91.3 | 102.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Ogre Forged Hauberk (18530) | 102.3 |  |  |  | 102.3 | 89.7 | 100.7 | 91.3 | 103.2 | top, guide |  |
| 12 | Timbermaw Tunic (252484) | 94.3 |  |  |  | 94.3 | 82.0 | 93.0 | 89.3 | 101.1 | top |  |
| 13 | Scales of the Devourer (282027) | 95.8 |  |  |  | 95.8 | 87.9 | 94.6 | 85.9 | 93.6 | top |  |
| 14 | Tunic of The Five Thunders (227016) | 88.4 |  |  | 7.2 | 95.6 | 88.7 | 94.6 | 88.2 | 87.2 | top |  |
| 15 | Vest of Elements (16666) | 87.8 |  |  | 7.4 | 95.2 | 91.5 | 94.0 | 88.2 | 87.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Breastplate of Bloodthirst (12757) | 92.8 |  |  |  | 92.8 | 81.9 | 91.8 | 84.5 | 94.0 | top |  |
| 17 | Wildthorn Mail (12624) | 51.1 |  |  |  | 51.1 | 93.2 | 52.5 | 46.8 | 46.7 | top |  |
| 18 | Breastplate of the Chosen (13090) | 92.2 |  |  |  | 92.2 | 85.0 | 91.2 | 82.4 | 89.6 | top |  |
| 19 | Bloodmail Hauberk (14611) | 79.8 |  |  | 9.8 | 89.6 | 86.3 | 89.0 | 78.9 | 86.8 | top |  |
| 20 | Alanna's Embrace (13314) | 87.3 |  |  |  | 87.3 | 83.7 | 85.8 | 83.2 | 81.9 | top |  |
| 21 | Spitfire Breastplate (20479) | 83.0 |  |  |  | 83.0 | 75.0 | 81.5 | 73.4 | 82.0 | top |  |
| 22 | Atal'ai Breastplate of the Falcon (10784, suffix 464) | 77.2 |  |  |  | 77.2 | 69.6 | 75.9 | 68.9 | 78.8 | top |  |
| 23 | Songbird Blouse (13378) | 72.5 |  |  |  | 72.5 | 67.0 | 71.5 | 62.1 | 78.0 | top |  |
| 24 | Royal Decorated Armor (11820) | 76.2 |  |  |  | 76.2 | 70.4 | 75.6 | 66.0 | 72.2 | top |  |
| 27 | Defias Enforcer's Chest (287020) | 71.8 |  |  |  | 71.8 | 62.9 | 70.6 | 63.4 | 76.1 | unvalued: set not in the sim |  |
| 31 | Tunic of the Crescent Moon (22409) | 71.9 |  |  |  | 71.9 | 65.3 | 70.9 | 67.5 | 66.7 | top |  |
| 45 | Magister's Robes (16688) | 60.2 |  |  | 7.2 | 67.4 | 64.5 | 66.5 | 64.0 | 62.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | The Postmaster's Tunic (13388) | 61.1 |  |  | 6.1 | 67.2 | 64.1 | 66.4 | 63.4 | 61.9 | set partner |  |
| 48 | Dreadmist Robe (16700) | 59.6 |  |  | 7.2 | 66.8 | 65.1 | 66.2 | 62.9 | 61.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Necropile Robe (14626) | 58.0 |  |  | 8.7 | 66.6 | 63.9 | 66.0 | 62.0 | 60.2 | set partner |  |
| 51 | Wildheart Vest (16706) | 52.9 |  |  | 12.4 | 65.4 | 63.4 | 64.9 | 60.7 | 59.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Stormshroud Armor (15056) | 56.3 |  |  | 3.5 | 59.8 | 50.2 | 58.8 | 53.7 | 63.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 65 | Devout Robe (16690) | 55.1 |  |  | 7.2 | 62.3 | 59.9 | 61.7 | 58.6 | 56.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 172 | Dragonscale Breastplate (8367) | 33.1 |  |  |  | 33.1 | 32.4 | 33.0 | 28.8 | 27.1 | unvalued: unmodelled use |  |
| 215 | Twilight Cultist Robe (20407) | 4.6 |  |  |  | 4.6 | 4.5 | 4.5 | 3.6 | 3.6 | unvalued: set not in the sim |  |

## wrist (29 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Slashclaw Bracers (13211) | 44.1 |  |  |  | 44.1 | 84.9 | 45.5 | 39.9 | 43.5 | top, guide |  |
| 2 | Blackmist Armguards (12966) | 39.0 |  |  |  | 39.0 | 81.8 | 40.7 | 37.2 | 36.8 | top |  |
| 3 | Time-Forgotten Bindings (287041) | 38.5 |  |  |  | 38.5 | 81.4 | 40.2 | 35.4 | 34.7 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 56.3 |  |  |  | 56.3 | 48.9 | 55.4 | 49.8 | 60.9 | top, current |  |
| 5 | Bands of The Five Thunders (227017) | 49.9 |  |  | 7.2 | 57.2 | 54.9 | 56.7 | 53.9 | 53.4 | top |  |
| 6 | Bindings of Elements (16671) | 36.0 |  |  | 7.4 | 43.4 | 55.3 | 43.6 | 40.5 | 39.6 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Bindings of The Five Thunders (227001) | 47.7 |  |  | 7.2 | 54.9 | 53.3 | 54.2 | 51.8 | 51.3 | top |  |
| 8 | Forest Stalker's Bracers (19589) | 49.2 |  |  |  | 49.2 | 42.6 | 48.3 | 43.4 | 53.2 | top |  |
| 9 | Beaststalker's Bindings (16681) | 41.1 |  |  | 6.6 | 47.7 | 42.2 | 46.9 | 40.9 | 49.4 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Windtalker's Wristguards (19582) | 48.7 |  |  |  | 48.7 | 46.8 | 48.4 | 46.1 | 45.6 | top |  |
| 11 | Lordly Armguards (13135) | 45.3 |  |  |  | 45.3 | 41.7 | 44.8 | 40.7 | 44.2 | top |  |
| 12 | Blackmaw Bindings (287030) | 42.5 |  |  |  | 42.5 | 36.8 | 41.6 | 36.8 | 44.8 | top |  |
| 13 | Shadowcraft Bracers (16710) | 35.5 |  |  | 6.3 | 41.8 | 36.4 | 41.0 | 36.1 | 44.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Satyrhide Armbands (270125) | 41.9 |  |  |  | 41.9 | 36.5 | 41.0 | 36.1 | 44.2 | top |  |
| 15 | Bracers of the Eclipse (18375) | 42.3 |  |  |  | 42.3 | 37.9 | 41.7 | 38.2 | 43.8 | top |  |
| 16 | Spitfire Bracers (20481) | 43.6 |  |  |  | 43.6 | 39.2 | 42.8 | 38.8 | 43.6 | top |  |
| 17 | Dryad's Wrist Bindings (19595) | 43.3 |  |  |  | 43.3 | 40.7 | 42.6 | 41.1 | 40.1 | top |  |
| 18 | Bracers of The Five Thunders (227009) | 35.7 |  |  | 7.2 | 42.9 | 41.5 | 42.6 | 39.4 | 38.4 | top |  |
| 19 | Wildheart Bracers (16714) | 30.5 |  |  | 12.4 | 42.9 | 41.5 | 42.5 | 41.7 | 41.5 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Necropile Cuffs (14629) | 33.8 |  |  | 8.7 | 42.4 | 40.9 | 42.1 | 39.9 | 39.0 | top |  |
| 21 | Wristguards of Renown (22204) | 40.8 |  |  |  | 40.8 | 36.5 | 40.3 | 36.5 | 42.1 | top |  |
| 22 | Windtalker's Wristguards (19583) | 41.6 |  |  |  | 41.6 | 40.0 | 41.4 | 39.5 | 39.1 | top |  |
| 23 | Pyremail Wristguards of the Falcon (11765, suffix 443) | 40.3 |  |  |  | 40.3 | 36.2 | 39.6 | 36.0 | 40.8 | top |  |
| 24 | Deepfury Bracers (13120) | 36.9 |  |  |  | 36.9 | 31.4 | 36.1 | 31.8 | 40.6 | top |  |
| 25 | Yeti Hide Bracers (19113) | 39.6 |  |  |  | 39.6 | 35.9 | 39.1 | 35.1 | 39.3 | top |  |
| 26 | Rubicund Armguards (11679) | 39.1 |  |  |  | 39.1 | 35.6 | 38.6 | 33.3 | 37.4 | guide |  |
| 30 | Dreadmist Bracers (16703) | 30.7 |  |  | 7.2 | 37.9 | 36.5 | 37.5 | 35.7 | 34.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Magister's Bindings (16683) | 29.6 |  |  | 7.2 | 36.9 | 36.0 | 36.4 | 35.5 | 34.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Devout Bracers (16697) | 23.6 |  |  | 7.2 | 30.8 | 29.8 | 30.5 | 29.1 | 28.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (36 of 1739 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 54.1 | 107.2 |  |  | 161.3 | 202.9 | 162.6 | 158.0 | 157.7 | top, current |  |
| 2 | Voone's Vice Grips (13963) | 66.3 |  |  |  | 66.3 | 127.9 | 68.4 | 60.0 | 64.9 | top, guide |  |
| 3 | Gauntlets of The Five Thunders (227006) | 70.5 |  |  | 7.2 | 77.8 | 119.0 | 78.9 | 73.3 | 72.2 | top |  |
| 4 | Skyfury Gauntlets (20133) | 73.8 |  |  |  | 73.8 | 111.4 | 74.7 | 69.7 | 69.8 | top |  |
| 5 | Edgemaster's Handguards (14551) | 81.5 |  | 17.5 |  | 99.0 | 108.1 | 99.9 | 97.8 | 97.6 | top |  |
| 6 | Gauntlets of Elements (16672) | 50.4 |  |  | 7.4 | 57.8 | 95.6 | 59.1 | 54.6 | 53.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Dreadmist Wraps (16705) | 43.7 |  |  | 7.2 | 51.0 | 93.6 | 52.5 | 48.8 | 47.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Gauntlets of Accuracy (18349) | 54.5 |  |  |  | 54.5 | 92.7 | 55.4 | 48.2 | 56.7 | top |  |
| 9 | Compound Gloves (287018) | 44.9 |  |  |  | 44.9 | 87.0 | 46.4 | 42.7 | 42.1 | top |  |
| 10 | Raider Gloves (272099) | 78.5 |  |  |  | 78.5 | 68.1 | 77.2 | 68.6 | 84.0 | top |  |
| 11 | Mourning Handguards (279257) | 83.9 |  |  |  | 83.9 | 75.2 | 82.6 | 72.4 | 83.8 | top, guide |  |
| 12 | Grimm's Packing Gloves (276395) | 39.0 |  |  |  | 39.0 | 81.8 | 40.7 | 36.3 | 35.5 | top |  |
| 13 | Stormshroud Gloves (21278) | 39.0 |  |  | 3.5 | 42.4 | 81.8 | 43.8 | 41.8 | 42.5 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 14 | Fists of The Five Thunders (227022) | 71.3 |  |  | 7.2 | 78.5 | 72.0 | 77.6 | 74.7 | 74.8 | top |  |
| 15 | Raider Handguards (272101) | 77.4 |  |  |  | 77.4 | 74.1 | 76.6 | 70.1 | 69.0 | top |  |
| 16 | Darkspinner Claws (13532) | 37.6 |  |  |  | 37.6 | 76.2 | 39.1 | 34.0 | 33.7 | top |  |
| 17 | Bloodmail Gauntlets (14615) | 64.4 |  |  | 9.8 | 74.2 | 68.4 | 73.6 | 70.6 | 70.8 | top |  |
| 18 | Raider Gloves (272100) | 67.0 |  |  |  | 67.0 | 58.1 | 65.9 | 58.6 | 71.8 | top |  |
| 19 | Quickdraw Gloves (18377) | 62.9 |  |  |  | 62.9 | 57.9 | 61.7 | 52.2 | 71.7 | top |  |
| 20 | Gauntlets of Deftness (22410) | 66.7 |  |  |  | 66.7 | 58.9 | 65.5 | 56.3 | 67.7 | top, guide |  |
| 21 | Desertstalkers's Gauntlets (20713) | 66.4 |  |  |  | 66.4 | 59.7 | 65.4 | 57.1 | 65.7 | top |  |
| 22 | Timbermaw Brawlers (19049) | 61.8 |  |  |  | 61.8 | 55.4 | 61.1 | 56.8 | 65.0 | top |  |
| 23 | Beaststalker's Gloves (16676) | 58.3 |  |  | 6.6 | 64.9 | 59.0 | 64.0 | 56.9 | 64.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Wastewalker's Gauntlets (20712) | 63.9 |  |  |  | 63.9 | 58.8 | 63.2 | 57.3 | 62.4 | top |  |
| 25 | Stonerender Gauntlets (17007) | 63.5 |  |  |  | 63.5 | 60.7 | 63.1 | 60.3 | 59.9 | top |  |
| 26 | Raider Handguards (272102) | 63.3 |  |  |  | 63.3 | 60.6 | 62.6 | 57.2 | 56.3 | top |  |
| 27 | Gordok's Gauntlets (18367) | 63.0 |  |  |  | 63.0 | 56.9 | 62.1 | 58.7 | 58.6 | top |  |
| 28 | Devilsaur Gauntlets (15063) | 46.6 |  |  | 15.7 | 62.3 | 57.1 | 61.9 | 60.8 | 61.2 | top |  |
| 29 | Savage Gladiator Grips (11730) | 60.9 |  |  |  | 60.9 | 56.2 | 60.1 | 54.0 | 58.6 | unvalued: set not in the sim |  |
| 30 | Gordok's Gloves (18368) | 59.5 |  |  |  | 59.5 | 51.4 | 58.5 | 54.4 | 59.6 | top |  |
| 33 | Shadowcraft Gloves (16712) | 50.2 |  |  | 6.3 | 56.4 | 50.7 | 55.7 | 50.6 | 58.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Grasp of The Five Thunders (227014) | 46.1 |  |  | 7.2 | 53.3 | 51.5 | 52.9 | 48.7 | 47.4 | set partner |  |
| 48 | Scalegut Clenchers (275616) | 49.8 |  |  |  | 49.8 | 45.2 | 49.2 | 41.8 | 47.4 | guide |  |
| 77 | Magister's Gloves (16684) | 36.0 |  |  | 7.2 | 43.3 | 41.6 | 42.8 | 41.0 | 39.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Devout Gloves (16692) | 29.6 |  |  | 7.2 | 36.8 | 35.6 | 36.5 | 34.7 | 33.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Wildheart Gloves (16717) | 22.8 |  |  | 12.4 | 35.3 | 34.3 | 35.0 | 33.5 | 32.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (32 of 1593 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Girdle of The Five Thunders (227018) | 71.8 |  |  | 7.2 | 79.1 | 120.2 | 80.3 | 75.6 | 75.1 | top, current | yes |
| 2 | Marksman's Girdle (22232) | 61.8 |  |  |  | 61.8 | 98.0 | 62.5 | 54.3 | 66.7 | top |  |
| 3 | Ban'thok Sash (11662) | 52.3 |  |  |  | 52.3 | 94.0 | 53.6 | 50.5 | 49.8 | top |  |
| 4 | Clutch of Andros (13956) | 50.9 |  |  |  | 50.9 | 93.1 | 52.2 | 48.9 | 48.1 | top |  |
| 5 | Bloodmail Belt (14614) | 66.6 |  |  | 9.8 | 76.4 | 70.5 | 75.5 | 69.6 | 76.3 | top |  |
| 6 | Cord of The Five Thunders (227008) | 67.3 |  |  | 7.2 | 74.5 | 68.2 | 73.6 | 70.2 | 70.0 | top |  |
| 7 | Blackmaw Chain Belt (280067) | 64.5 |  |  |  | 64.5 | 57.0 | 63.4 | 51.4 | 70.0 | top, guide |  |
| 8 | Belt of the Archmage (18405) | 69.4 |  |  |  | 69.4 | 62.4 | 68.2 | 66.8 | 66.4 | top |  |
| 9 | Stormseeker's Girdle (272399) | 68.4 |  |  |  | 68.4 | 65.3 | 67.5 | 63.3 | 62.2 | top |  |
| 10 | Windseeker's Belt (272410) | 67.5 |  |  |  | 67.5 | 64.2 | 67.0 | 64.5 | 64.3 | top |  |
| 11 | Warpwood Binding (18393) | 65.9 |  |  |  | 65.9 | 56.6 | 64.8 | 58.9 | 66.7 | top, guide |  |
| 12 | Defiler's Mail Girdle (20195) | 59.1 |  |  | 7.0 | 66.1 | 60.6 | 65.4 | 61.9 | 61.8 | top |  |
| 13 | Might of the Timbermaw (19044) | 61.0 |  |  |  | 61.0 | 54.6 | 60.2 | 56.1 | 64.4 | top |  |
| 14 | Defiler's Chain Girdle (20150) | 57.0 |  |  | 7.0 | 64.0 | 58.4 | 63.5 | 61.3 | 61.7 | top |  |
| 15 | Sash of The Five Thunders (227010) | 55.7 |  |  | 7.2 | 63.0 | 59.1 | 62.3 | 58.3 | 57.3 | top |  |
| 16 | Cord of Elements (16673) | 53.9 |  |  | 7.4 | 61.4 | 59.6 | 60.8 | 58.5 | 57.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Beaststalker's Belt (16680) | 54.3 |  |  | 6.6 | 60.9 | 56.1 | 60.2 | 55.2 | 60.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Verek's Leash (22242) | 60.2 |  |  |  | 60.2 | 55.5 | 59.3 | 55.0 | 58.7 | top |  |
| 19 | Defiler's Leather Girdle (20190) | 51.0 |  |  | 7.0 | 58.0 | 52.6 | 57.6 | 56.3 | 56.8 | top |  |
| 20 | Vosh'gajin's Strand (13962) | 48.7 |  |  |  | 48.7 | 42.9 | 47.7 | 39.3 | 57.8 | top |  |
| 21 | Ketharas' Linked Belt (275741) | 57.8 |  |  |  | 57.8 | 54.9 | 57.0 | 53.2 | 52.4 | top |  |
| 22 | Shadowcraft Belt (16713) | 49.5 |  |  | 6.3 | 55.7 | 50.0 | 55.0 | 50.1 | 57.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Frostwolf Mail Belt (19088) | 57.3 |  |  |  | 57.3 | 52.0 | 56.5 | 49.8 | 56.1 | top, guide |  |
| 24 | Sash of the Grand Hunt (22207) | 57.2 |  |  |  | 57.2 | 51.1 | 56.3 | 48.8 | 57.0 | top |  |
| 25 | Girdle of Insight (18504) | 57.2 |  |  |  | 57.2 | 54.3 | 56.3 | 53.8 | 52.8 | top |  |
| 26 | Defiler's Cloth Girdle (20163) | 54.2 |  |  | 2.7 | 56.9 | 50.9 | 56.1 | 54.0 | 54.0 | top |  |
| 27 | Defiler's Lizardhide Girdle (20171) | 53.2 |  |  | 2.7 | 55.9 | 50.5 | 55.2 | 52.7 | 52.7 | top |  |
| 35 | Wildheart Belt (16716) | 39.5 |  |  | 12.4 | 52.0 | 50.3 | 51.5 | 49.0 | 47.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Scalegut Belt (275617) | 51.3 |  |  |  | 51.3 | 45.8 | 50.6 | 43.0 | 50.6 | guide |  |
| 41 | Magister's Belt (16685) | 43.4 |  |  | 7.2 | 50.6 | 48.7 | 49.9 | 48.6 | 47.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Dreadmist Belt (16702) | 42.2 |  |  | 7.2 | 49.4 | 47.6 | 48.8 | 47.0 | 45.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Devout Belt (16696) | 35.1 |  |  | 7.2 | 42.3 | 40.7 | 41.8 | 40.5 | 39.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (35 of 1976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 125.8 |  |  |  | 125.8 | 152.5 | 125.4 | 110.9 | 131.7 | top, current |  |
| 2 | Kilt of The Five Thunders (227005) | 88.1 |  |  | 7.2 | 95.4 | 135.7 | 96.3 | 89.1 | 87.8 | top |  |
| 3 | Outrider's Lizardhide Pants (22741) | 116.7 |  |  |  | 116.7 | 109.0 | 115.4 | 108.3 | 112.7 | top |  |
| 4 | Blademaster Leggings (12963) | 80.0 |  |  |  | 80.0 | 116.4 | 80.9 | 70.4 | 89.2 | top |  |
| 5 | Plaguehound Leggings (18736) | 82.3 |  |  |  | 82.3 | 115.2 | 82.5 | 71.8 | 89.3 | top |  |
| 6 | Legguards of the Chromatic Defier (12903) | 106.2 |  |  |  | 106.2 | 93.9 | 104.4 | 92.3 | 109.5 | top, guide |  |
| 7 | Outrider's Leather Pants (22740) | 103.2 |  |  |  | 103.2 | 88.5 | 101.5 | 89.7 | 105.7 | top |  |
| 8 | Outrider's Mail Leggings (22676) | 102.8 |  |  |  | 102.8 | 95.8 | 101.9 | 96.0 | 94.8 | top |  |
| 9 | Magister's Leggings (16687) | 57.4 |  |  | 7.2 | 64.7 | 102.0 | 65.8 | 62.0 | 60.3 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Defias Enforcer's Legguards (276746) | 62.1 |  |  |  | 62.1 | 98.6 | 62.8 | 56.5 | 66.9 | top, unvalued: set not in the sim |  |
| 11 | Bloodmail Legguards (14612) | 88.7 |  |  | 9.8 | 98.5 | 91.9 | 97.5 | 89.7 | 96.1 | top |  |
| 12 | Legplates of The Five Thunders (227020) | 90.0 |  |  | 7.2 | 97.2 | 93.4 | 96.4 | 90.9 | 90.1 | top |  |
| 13 | Pristine Scorpid Leggings (252606) | 96.6 |  |  |  | 96.6 | 87.9 | 95.1 | 92.9 | 93.6 | top |  |
| 14 | Beaststalker's Pants (16678) | 86.3 |  |  | 6.6 | 92.9 | 82.7 | 91.4 | 81.4 | 96.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Leggings of Destruction (18524) | 95.1 |  |  |  | 95.1 | 84.5 | 93.7 | 84.5 | 92.2 | top, guide |  |
| 16 | Silvermoon Leggings (18378) | 88.7 |  |  |  | 88.7 | 83.5 | 87.4 | 80.6 | 82.7 | top |  |
| 17 | Ironfeather Leggings (252486) | 86.6 |  |  |  | 86.6 | 78.2 | 84.9 | 83.6 | 83.5 | top |  |
| 18 | Windscale Sarong (10842) | 43.9 |  |  |  | 43.9 | 86.4 | 45.5 | 41.3 | 40.1 | top |  |
| 19 | Outrider's Silk Leggings (22747) | 86.3 |  |  |  | 86.3 | 82.0 | 85.2 | 79.9 | 77.9 | top |  |
| 20 | Warbear Woolies (15065) | 81.3 |  |  |  | 81.3 | 73.0 | 80.3 | 74.8 | 85.4 | top |  |
| 21 | Spearfisher's Waders (287031) | 78.3 |  |  |  | 78.3 | 70.2 | 76.8 | 65.6 | 82.9 | top |  |
| 22 | Warstrife Leggings (11821) | 72.5 |  |  |  | 72.5 | 67.3 | 71.5 | 58.3 | 81.3 | top |  |
| 23 | Savage Gladiator Leggings (11728) | 79.4 |  |  |  | 79.4 | 71.7 | 78.4 | 69.2 | 79.3 | top, unvalued: set not in the sim |  |
| 24 | Red Dragonscale Leggings (252603) | 78.3 |  |  |  | 78.3 | 74.5 | 77.1 | 72.6 | 72.0 | top |  |
| 25 | Tristam Legguards (12964) | 76.6 |  |  |  | 76.6 | 72.9 | 76.1 | 64.4 | 77.4 | guide |  |
| 26 | Devilsaur Leggings (15062) | 61.7 |  |  | 15.7 | 77.4 | 71.5 | 76.9 | 75.5 | 75.8 | top |  |
| 27 | Wildheart Kilt (16719) | 62.5 |  |  | 12.4 | 74.9 | 72.2 | 74.4 | 71.3 | 70.0 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Shadowcraft Pants (16709) | 64.8 |  |  | 6.3 | 71.1 | 61.9 | 69.8 | 60.8 | 74.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Leggings of The Five Thunders (227012) | 65.9 |  |  | 7.2 | 73.1 | 70.6 | 72.5 | 66.3 | 64.6 | set partner |  |
| 33 | Kilt of Elements (16668) | 65.3 |  |  | 7.4 | 72.7 | 70.2 | 71.9 | 67.5 | 66.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Necropile Leggings (14632) | 56.1 |  |  | 8.7 | 64.8 | 62.4 | 64.3 | 60.4 | 58.5 | set partner |  |
| 56 | Stormshroud Pants (15057) | 54.8 |  |  | 3.5 | 58.3 | 48.8 | 57.3 | 52.5 | 62.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 61 | The Postmaster's Trousers (13389) | 54.8 |  |  | 6.1 | 60.9 | 58.3 | 60.2 | 57.5 | 55.8 | set partner |  |
| 76 | Dreadmist Leggings (16699) | 50.4 |  |  | 7.2 | 57.6 | 55.3 | 57.0 | 54.0 | 52.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Devout Skirt (16694) | 44.6 |  |  | 7.2 | 51.8 | 49.8 | 51.3 | 48.6 | 46.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (36 of 1648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 75.2 |  |  | 9.8 | 85.0 | 124.2 | 86.1 | 79.2 | 83.6 | top, current | yes |
| 2 | Windreaver Greaves (13967) | 67.3 |  |  |  | 67.3 | 103.6 | 67.9 | 59.3 | 71.3 | top |  |
| 3 | Greaves of Withering Despair (22240) | 61.7 |  |  |  | 61.7 | 103.2 | 62.9 | 57.7 | 57.1 | top |  |
| 4 | Kayser's Boots of Precision (22231) | 55.5 |  |  |  | 55.5 | 97.3 | 56.8 | 53.2 | 52.4 | top |  |
| 5 | Treads of The Five Thunders (227023) | 70.3 |  |  | 7.2 | 77.5 | 74.5 | 76.9 | 72.7 | 71.6 | top |  |
| 6 | Slippers of The Five Thunders (227007) | 69.2 |  |  | 7.2 | 76.4 | 73.1 | 75.5 | 70.7 | 69.3 | top |  |
| 7 | Drudge Boots (21532) | 71.7 |  |  |  | 71.7 | 64.4 | 70.8 | 63.5 | 72.8 | top |  |
| 8 | Defiler's Chain Greaves (20154) | 64.9 |  |  | 7.0 | 71.9 | 65.6 | 70.9 | 62.4 | 70.5 | top, guide |  |
| 9 | Defiler's Mail Greaves (20199) | 64.9 |  |  | 7.0 | 71.9 | 65.6 | 70.9 | 62.4 | 70.5 | top |  |
| 10 | Beaststalker's Boots (16675) | 60.8 |  |  | 6.6 | 67.4 | 59.5 | 66.2 | 57.6 | 69.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Timmy's Galoshes (13402) | 66.4 |  |  |  | 66.4 | 59.1 | 65.2 | 56.8 | 66.9 | top, guide |  |
| 12 | Shadowcraft Boots (16711) | 54.6 |  |  | 6.3 | 60.8 | 66.3 | 60.3 | 52.9 | 64.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Ash Covered Boots (18716) | 57.7 |  |  |  | 57.7 | 51.5 | 56.6 | 45.0 | 65.7 | top |  |
| 14 | Octoclaw Chain Boots (280017) | 65.4 |  |  |  | 65.4 | 60.2 | 64.6 | 56.8 | 62.4 | top |  |
| 15 | Swiftdart Battleboots (13284) | 64.3 |  |  |  | 64.3 | 57.4 | 63.2 | 55.1 | 64.5 | top, guide |  |
| 16 | Savage Gladiator Greaves (11731) | 61.4 |  |  |  | 61.4 | 55.1 | 60.6 | 53.4 | 61.9 | top, guide: set not in the sim |  |
| 17 | Dunestalker's Boots (20715) | 58.2 |  |  |  | 58.2 | 50.7 | 57.2 | 50.9 | 61.8 | top |  |
| 18 | Boots of Ferocity (22472) | 55.5 |  |  |  | 55.5 | 50.9 | 54.6 | 47.5 | 61.7 | top |  |
| 19 | Defiler's Leather Boots (20186) | 54.6 |  |  | 7.0 | 61.6 | 56.4 | 61.0 | 54.6 | 61.1 | top |  |
| 20 | Defiler's Lizardhide Boots (20167) | 57.5 |  |  | 2.7 | 60.2 | 56.0 | 59.6 | 54.0 | 58.0 | top |  |
| 21 | Swiftwalker Boots (12553) | 54.5 |  |  |  | 54.5 | 46.7 | 53.4 | 46.8 | 58.9 | top |  |
| 22 | Fleetfoot Greaves (11627) | 56.7 |  |  |  | 56.7 | 49.5 | 55.6 | 48.0 | 58.9 | top |  |
| 23 | Greaves of The Five Thunders (227015) | 51.4 |  |  | 7.2 | 58.6 | 56.7 | 58.2 | 53.4 | 51.6 | top |  |
| 24 | Dawn Treaders (19052) | 57.8 |  |  |  | 57.8 | 51.8 | 57.0 | 50.8 | 58.5 | top |  |
| 26 | Bloodshot Greaves (10846) | 57.8 |  |  |  | 57.8 | 54.1 | 57.2 | 51.5 | 54.3 | top |  |
| 28 | Odious Greaves (18379) | 55.0 |  |  |  | 55.0 | 53.1 | 54.8 | 49.9 | 49.1 | top |  |
| 32 | Necropile Boots (14631) | 44.6 |  |  | 8.7 | 53.3 | 51.1 | 52.8 | 50.0 | 48.7 | set partner |  |
| 37 | Boots of Elements (16670) | 44.7 |  |  | 7.4 | 52.2 | 47.7 | 51.4 | 46.6 | 51.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | The Postmaster's Treads (13391) | 45.1 |  |  | 6.1 | 51.1 | 49.1 | 50.6 | 47.9 | 46.7 | set partner |  |
| 46 | Defiler's Cloth Boots (20159) | 47.4 |  |  | 2.7 | 50.1 | 48.0 | 49.6 | 45.6 | 44.7 | set partner |  |
| 61 | Dreadmist Sandals (16704) | 39.0 |  |  | 7.2 | 46.2 | 44.5 | 45.9 | 42.9 | 41.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Wildheart Boots (16715) | 33.2 |  |  | 12.4 | 45.6 | 44.3 | 45.3 | 42.5 | 41.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Magister's Boots (16682) | 37.4 |  |  | 7.2 | 44.7 | 42.9 | 44.2 | 42.4 | 41.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Sandals (16691) | 29.9 |  |  | 7.2 | 37.2 | 35.9 | 36.9 | 34.8 | 33.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Defias Enforcer's Prowlers (287021) | 37.0 |  |  |  | 37.0 | 35.6 | 36.9 | 34.4 | 33.9 | unvalued: set not in the sim |  |
| 124 | Stormcloth Boots (10039) | 34.8 |  |  |  | 34.8 | 32.7 | 34.3 | 32.5 | 31.9 | unvalued: set not in the sim |  |

## finger (33 of 963 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 49.9 |  |  |  | 49.9 | 88.7 | 51.3 | 49.8 | 50.0 | top, current | yes |
| 2 | Cutthroat's Signet (272408) | 46.4 |  |  |  | 46.4 | 84.9 | 47.5 | 42.2 | 50.1 | top, current | yes |
| 3 | Channeler's Ring (272406) | 41.3 |  |  |  | 41.3 | 83.3 | 42.5 | 41.1 | 40.9 | top |  |
| 4 | Rune Band of Wizardry (22339) | 36.1 |  |  |  | 36.1 | 78.3 | 37.5 | 35.5 | 35.1 | top |  |
| 5 | Venomvessel Ring (280015) | 29.2 |  |  |  | 29.2 | 76.8 | 31.2 | 28.3 | 27.6 | top |  |
| 6 | Blackstone Ring (17713) | 32.1 |  |  |  | 32.1 | 75.0 | 33.9 | 32.4 | 32.3 | top |  |
| 7 | Tarnished Elven Ring (18500) | 31.8 |  |  |  | 31.8 | 72.0 | 33.1 | 29.7 | 35.7 | top |  |
| 8 | Ring of Demonic Guile (18314) | 27.8 |  |  |  | 27.8 | 70.9 | 29.3 | 28.1 | 27.5 | top |  |
| 9 | Magus Ring (13283) | 30.6 |  |  |  | 30.6 | 51.5 | 31.3 | 29.4 | 28.6 | top |  |
| 10 | Signet of the Soulless Rider (284102) | 24.5 |  |  |  | 24.5 | 45.5 | 25.4 | 25.5 | 25.4 | top, unvalued: set not in the sim |  |
| 11 | Legionnaire's Band (19510) | 39.4 |  |  |  | 39.4 | 34.8 | 38.9 | 36.2 | 42.5 | top |  |
| 12 | Drakeclaw Band of Eluding (10795, suffix 1769) | 30.7 |  |  |  | 30.7 | 26.6 | 29.8 | 21.9 | 41.8 | top |  |
| 12 | Drakeclaw Band of the Falcon (10795, suffix 441) | 31.5 |  |  |  | 31.5 | 27.4 | 30.6 | 26.5 | 38.3 | top |  |
| 13 | Myrmidon's Signet (2246) | 41.0 |  |  |  | 41.0 | 37.4 | 40.6 | 37.5 | 41.0 | top, guide |  |
| 14 | Don Mauricio's Band of Domination (22433) | 38.3 |  |  |  | 38.3 | 32.9 | 37.6 | 37.0 | 37.0 | top |  |
| 15 | Don Rodrigo's Band (21563) | 37.3 |  |  |  | 37.3 | 33.2 | 36.5 | 37.6 | 38.0 | top |  |
| 16 | Ring of Awareness (272409) | 30.0 |  |  |  | 30.0 | 28.8 | 29.4 | 24.5 | 38.0 | top |  |
| 17 | Magma Forged Band (22255) | 34.4 |  |  |  | 34.4 | 29.7 | 33.8 | 30.7 | 37.6 | top |  |
| 18 | Innervating Band (18701) | 33.4 |  |  |  | 33.4 | 28.0 | 32.6 | 28.2 | 36.7 | top |  |
| 19 | Eagle's Head Signet (260217) | 32.6 |  |  |  | 32.6 | 27.5 | 31.8 | 28.7 | 36.5 | top |  |
| 20 | Ezra's Seal of Authenticity (276396) | 32.4 |  |  |  | 32.4 | 30.8 | 32.1 | 27.5 | 36.2 | top |  |
| 21 | Prismatic Band of Eluding (12017, suffix 1773) | 27.5 |  |  |  | 27.5 | 23.3 | 26.8 | 20.5 | 34.8 | top |  |
| 22 | Opal Ring of the Tiger (11980, suffix 699) | 30.2 |  |  |  | 30.2 | 25.8 | 29.7 | 27.9 | 34.6 | top |  |
| 23 | Legionnaire's Band (19511) | 31.9 |  |  |  | 31.9 | 28.1 | 31.5 | 29.3 | 34.5 | top |  |
| 24 | Blood of the Martyr (17045) | 34.1 |  |  |  | 34.1 | 32.3 | 33.6 | 32.3 | 31.5 | top |  |
| 25 | Deep Rooted Ring (19109) | 34.1 |  |  |  | 34.1 | 32.3 | 33.6 | 32.3 | 31.5 | top |  |
| 26 | Band of the Steadfast Hero (22331) | 28.5 |  |  |  | 28.5 | 27.3 | 28.0 | 23.7 | 34.0 | top |  |
| 27 | Queen Guard's Royal Seal (284282) | 31.4 |  |  |  | 31.4 | 27.9 | 31.0 | 29.2 | 33.8 | top |  |
| 29 | Eye of Orgrimmar (12545) | 32.4 |  |  |  | 32.4 | 30.6 | 31.6 | 32.2 | 32.0 | top |  |
| 30 | Painweaver Band (13098) | 32.2 |  |  |  | 32.2 | 27.5 | 31.8 | 31.6 | 31.8 | top |  |
| 37 | Cyclopean Band (11824) | 30.4 |  |  |  | 30.4 | 28.8 | 30.1 | 29.2 | 28.5 | top |  |
| 39 | The Postmaster's Seal (13392) | 24.1 |  |  | 6.1 | 30.2 | 28.7 | 29.8 | 29.0 | 28.1 | top |  |
| 127 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 107 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 125.0 |  |  | 125.0 | 125.0 | 125.0 | 125.0 | 125.0 | top, current |  |
| 2 | Adaptive Combat Assistant (272437) | 76.6 | 24.3 |  |  | 100.9 | 111.1 | 101.9 | 102.3 | 101.9 | top, current |  |
| 3 | Smolderweb's Eye (13213) | 15.7 |  |  |  | 15.7 | 59.2 | 17.4 | 16.2 | 16.3 | top |  |
| 4 | Rune of the Guard Captain (19120) | 18.2 |  |  |  | 18.2 | 48.4 | 19.5 | 19.0 | 19.1 | top |  |
| 5 | Heart of Wyrmthalak (22321) | 4.8 | 37.3 |  |  | 42.1 | 42.1 | 42.1 | 42.8 | 41.6 | top |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 25.9 |  |  |  | 25.9 | 23.6 | 25.4 | 16.7 | 34.7 | top, guide: unmodelled use |  |
| 7 | Darkmoon Card: Maelstrom (19289) | 0.0 | 31.1 |  |  | 31.1 | 31.1 | 31.1 | 31.1 | 31.1 | top |  |
| 8 | Cannonball Runner (13382) | 7.8 |  |  |  | 7.8 | 29.6 | 8.7 | 8.1 | 8.1 | top, unvalued: unmodelled use |  |
| 9 | Defender's Grip Stabilizer (272440) | 15.7 |  |  |  | 15.7 | 15.0 | 14.8 | 8.9 | 28.9 | top, guide |  |
| 10 | Hand of Justice (11815) | 6.2 | 20.6 |  |  | 26.9 | 26.6 | 26.9 | 27.2 | 27.3 | top |  |
| 11 | Second Wind (11819) | 5.1 | 15.9 |  |  | 21.0 | 20.6 | 20.9 | 20.9 | 20.9 | top |  |
| 12 | Scalding Flamehoof (280074) | 20.1 |  |  |  | 20.1 | 18.2 | 19.8 | 18.6 | 20.6 | top |  |
| 13 | Bolt's Charged Eyeball (280032) | 0.0 | 19.1 |  |  | 19.1 | 19.1 | 19.1 | 19.1 | 19.1 | top |  |
| 14 | Behemoth Bones (280065) | 17.7 |  |  |  | 17.7 | 16.8 | 17.7 | 18.6 | 18.8 | top |  |
| 15 | Royal Seal of Eldre'Thalas (18471) | 18.5 |  |  |  | 18.5 | 17.0 | 18.1 | 18.3 | 18.0 | top |  |
| 16 | The Lion Horn of Stormwind (14557) | 9.7 |  |  |  | 9.7 | 9.2 | 9.1 | 5.5 | 17.8 | top |  |
| 17 | Smotts' Compass (4130) | 12.9 |  |  |  | 12.9 | 11.8 | 12.7 | 8.4 | 17.3 | top |  |
| 18 | Mark of Tyranny (13966) | 12.9 |  |  |  | 12.9 | 11.8 | 12.7 | 8.4 | 17.3 | top, guide |  |
| 19 | Frostwolf Insignia Rank 3 (17906) | 12.9 |  |  |  | 12.9 | 11.8 | 12.7 | 8.4 | 17.3 | top, unvalued: unmodelled use |  |
| 20 | Frostwolf Insignia Rank 4 (17907) | 12.9 |  |  |  | 12.9 | 11.8 | 12.7 | 8.4 | 17.3 | top, unvalued: unmodelled use |  |
| 21 | Frostwolf Insignia Rank 5 (17908) | 12.9 |  |  |  | 12.9 | 11.8 | 12.7 | 8.4 | 17.3 | top, unvalued: unmodelled use |  |
| 22 | Arena Grand Master (19024) | 12.9 |  |  |  | 12.9 | 11.8 | 12.7 | 8.4 | 17.3 | top, unvalued: unmodelled use |  |
| 23 | Jewel of the Guard Captain (270225) | 16.6 |  |  |  | 16.6 | 13.9 | 16.3 | 16.6 | 16.8 | top |  |
| 24 | Counterattack Lodestone (18537) | 15.6 |  |  |  | 15.6 | 14.8 | 15.6 | 16.4 | 16.6 | top |  |
| 25 | Briarwood Reed (12930) | 15.4 |  |  |  | 15.4 | 14.1 | 15.0 | 15.1 | 15.0 | top |  |
| 26 | Lucky Shovelnose Tuft (280060) | 13.5 |  |  |  | 13.5 | 12.8 | 13.5 | 14.1 | 13.8 | top |  |
| 29 | Darkmoon Card: Heroism (19287) | 0.0 | 12.8 |  |  | 12.8 | 12.8 | 12.8 | 12.8 | 12.8 | top |  |
| 30 | Mark of the Chosen (17774) | 0.0 | 12.5 |  |  | 12.5 | 12.5 | 12.5 | 12.5 | 12.5 | top |  |
| 31 | Thaelemaches' Talisman (276337) | 11.6 |  |  |  | 11.6 | 11.1 | 11.6 | 12.4 | 11.9 | top |  |
| 32 | Defiler's Talisman (20072) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | 10.6 | 10.0 | unvalued: unmodelled use |  |
| 33 | Vigilance Charm (18370) | 11.3 |  |  |  | 11.3 | 10.7 | 11.3 | 11.9 | 12.0 | guide |  |
| 38 | Defiler's Talisman (21115) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | 8.8 | 8.4 | unvalued: unmodelled use |  |
| 43 | Hyper-Radiant Flame Reflector (18638) | 6.6 |  |  |  | 6.6 | 6.6 | 6.6 | 7.6 | 5.9 | unvalued: unmodelled use |  |
| 48 | Ankh of Life (1713) | 1.1 |  |  |  | 1.1 | 1.1 | 1.2 | 1.1 | 0.6 | unvalued: unmodelled use |  |
| 54 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 56 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (34 of 583 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 780.4 |  |  | 780.4 | 780.4 | 780.4 | 780.4 | 780.4 | top, current |  |
| 2 | Ironfoe (11684) | 0.0 | 121.7 | 173.2 |  | 294.9 | 294.9 | 294.9 | 294.9 | 294.9 | top, guide |  |
| 3 | Greenhammer (279261) | 40.7 |  | 196.3 |  | 237.0 | 277.5 | 238.4 | 233.9 | 238.1 | top, guide |  |
| 4 | Axe of the Deep Woods (811) | 0.0 | 35.9 | 180.0 |  | 215.9 | 215.9 | 215.9 | 215.9 | 215.9 | top |  |
| 5 | Bagh Nakh (250618) | 26.1 |  | 183.0 |  | 209.0 | 204.5 | 208.4 | 205.0 | 212.4 | top |  |
| 6 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 75.1 |  | 136.1 |  | 211.2 | 205.8 | 209.6 | 209.2 | 208.3 | top |  |
| 7 | Darkspear Skirmisher's Bludgeon (272091) | 18.9 |  | 191.2 |  | 210.0 | 209.3 | 210.0 | 208.7 | 208.1 | top |  |
| 8 | Mass of McGowan (13006) | 21.4 |  | 186.8 |  | 208.2 | 207.3 | 208.2 | 207.4 | 207.1 | top |  |
| 9 | Frostbite (19103) | 17.0 |  | 188.2 |  | 205.2 | 204.3 | 205.1 | 206.0 | 206.2 | top |  |
| 10 | Lightcrest Hammer (276419) | 0.0 | 60.3 | 143.5 |  | 203.7 | 203.7 | 203.7 | 203.7 | 203.7 | top |  |
| 11 | Ripsaw (9478) | 5.2 | 73.4 | 119.9 |  | 198.4 | 198.2 | 198.4 | 198.7 | 198.8 | top |  |
| 12 | Bloody Claws of Attack (280068) | 12.6 |  | 180.2 |  | 192.8 | 190.5 | 192.6 | 193.1 | 193.5 | top |  |
| 13 | Tooth of Eranikus (10837) | 22.4 |  | 125.3 |  | 147.7 | 190.9 | 149.5 | 148.6 | 148.7 | top |  |
| 14 | Bonechill Hammer (14487) | 0.0 | 33.8 | 152.4 |  | 186.2 | 186.2 | 186.2 | 186.2 | 186.2 | top |  |
| 15 | Flurry Axe (871) | 0.0 | 89.4 | 96.8 |  | 186.2 | 186.2 | 186.2 | 186.2 | 186.2 | top |  |
| 16 | Cold Forged Hammer (20648) | 15.9 |  | 170.1 |  | 186.0 | 185.4 | 185.8 | 185.1 | 184.4 | top |  |
| 17 | Cinderedge Crescent (280029) | 25.8 |  | 158.2 |  | 184.1 | 181.3 | 183.9 | 183.3 | 183.2 | top |  |
| 18 | Willey's Back Scratcher (22404) | 20.5 |  | 162.3 |  | 182.8 | 182.0 | 182.8 | 181.7 | 181.2 | top |  |
| 19 | Warlord's Axe of the Sorcerer (15238, suffix 990629) | 68.8 |  | 109.7 |  | 178.5 | 173.5 | 177.0 | 176.6 | 175.7 | top |  |
| 20 | Mastersmith's Hammer (18048) | 95.6 |  | 44.9 |  | 140.5 | 178.0 | 140.5 | 138.5 | 137.7 | top |  |
| 21 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 68.8 |  | 109.2 |  | 178.0 | 173.0 | 176.5 | 176.0 | 175.2 | top |  |
| 22 | Crystal-Infused Cleaver (279908) | 16.1 |  | 161.3 |  | 177.4 | 175.0 | 177.2 | 177.8 | 177.8 | top |  |
| 23 | Hammer of the Vesper (18683) | 21.2 |  | 155.9 |  | 177.1 | 176.2 | 177.1 | 176.0 | 175.5 | top |  |
| 26 | Hand of Edward the Odd (2243) | 108.5 | 1.0 | 64.2 |  | 173.8 | 165.6 | 171.3 | 171.8 | 170.4 | guide |  |
| 31 | Demonfork (12621) | 0.0 |  | 170.8 |  | 170.8 | 170.8 | 170.8 | 170.8 | 170.8 | unvalued: unmodelled chance on hit |  |
| 53 | Masterwork Stormhammer (12794) | 0.0 | 11.7 | 134.5 |  | 146.2 | 146.2 | 146.2 | 146.2 | 146.2 | guide |  |
| 61 | Serenity (12781) | 0.0 |  | 136.9 |  | 136.9 | 136.9 | 136.9 | 136.9 | 136.9 | unvalued: unmodelled chance on hit |  |
| 72 | Hurd Smasher (13198) | 0.0 |  | 123.9 |  | 123.9 | 123.9 | 123.9 | 123.9 | 123.9 | unvalued: unmodelled chance on hit |  |
| 88 | Fist of Stone (17733) | 11.6 |  | 97.3 |  | 108.9 | 108.6 | 109.0 | 107.5 | 106.8 | unvalued: unmodelled chance on hit |  |
| 89 | Fist of the Damned (10804) | 2.4 |  | 101.7 |  | 104.1 | 104.0 | 104.0 | 103.0 | 106.1 | unvalued: unmodelled chance on hit |  |
| 95 | Fist of Stone (17943) | 2.4 |  | 96.2 |  | 98.6 | 98.6 | 98.6 | 98.1 | 98.1 | unvalued: unmodelled chance on hit |  |
| 127 | Keris of Zul'Serak (12582) | 0.0 | 8.1 | 27.2 |  | 35.4 | 35.4 | 35.4 | 35.4 | 35.4 | guide |  |
| 142 | Julie's Dagger (6660) | 0.0 |  | 12.9 |  | 12.9 | 12.9 | 12.9 | 12.9 | 12.9 | unvalued: unmodelled chance on hit |  |
| 146 | Enchanted Azsharite Felbane Dagger (10697) | 9.4 |  | 1.1 |  | 10.5 | 10.0 | 10.4 | 10.9 | 11.0 | unvalued: unmodelled use |  |

## offhand (42 of 2045 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 164.9 |  |  |  | 164.9 | 204.6 | 165.7 | 139.0 | 140.5 | top, top shield |  |
| 2 | Blackskull Shield (1169) | 188.5 |  |  |  | 188.5 | 195.1 | 188.9 | 166.4 | 167.5 | top, top shield |  |
| 3 | Evergreen Shield (279262) | 189.8 |  |  |  | 189.8 | 181.1 | 188.5 | 158.3 | 160.4 | top, top shield, current |  |
| 4 | Draconian Aegis of the Legion (22336) | 155.3 |  |  |  | 155.3 | 150.5 | 154.2 | 128.3 | 129.9 | top, top shield |  |
| 5 | Rhombeard Protector (13205) | 155.1 |  |  |  | 155.1 | 150.5 | 154.0 | 129.4 | 130.7 | top, top shield |  |
| 6 | Sacred Protector (16998) | 154.6 |  |  |  | 154.6 | 150.6 | 153.8 | 126.9 | 128.1 | top, top shield |  |
| 7 | Crest of Supremacy (10835) | 154.0 |  |  |  | 154.0 | 148.0 | 152.6 | 125.9 | 138.6 | top, top shield |  |
| 8 | Rattlecage Buckler (14528) | 154.0 |  |  |  | 154.0 | 149.7 | 153.0 | 127.2 | 128.6 | top, top shield |  |
| 9 | Skullflame Shield (1168) | 139.5 | 14.2 |  |  | 153.7 | 150.5 | 153.0 | 127.2 | 128.4 | top, top shield, guide |  |
| 10 | The Immovable Object (19321) | 153.5 |  |  |  | 153.5 | 149.5 | 152.8 | 124.8 | 126.9 | top, top shield |  |
| 11 | Dreadguard's Protector (18756) | 153.1 |  |  |  | 153.1 | 149.0 | 152.5 | 128.1 | 130.2 | top, top shield |  |
| 12 | Raptorscale Bulwark (280014) | 153.1 |  |  |  | 153.1 | 148.8 | 152.3 | 125.5 | 133.4 | top, top shield |  |
| 13 | Draconian Deflector (12602) | 151.8 |  |  |  | 151.8 | 148.0 | 150.5 | 120.3 | 136.7 | top, top shield |  |
| 14 | Masterwork Shield of the Falcon (10271, suffix 446) | 149.7 |  |  |  | 149.7 | 142.6 | 148.3 | 122.8 | 131.0 | top, top shield |  |
| 15 | Hyperion Shield of the Falcon (10367, suffix 446) | 149.7 |  |  |  | 149.7 | 142.6 | 148.3 | 122.8 | 131.0 | top, top shield |  |
| 16 | Exalted Shield of the Falcon (14982, suffix 446) | 149.7 |  |  |  | 149.7 | 142.6 | 148.3 | 122.8 | 131.0 | top, top shield |  |
| 17 | Triumphant Shield of the Sorcerer (15687, suffix 990403) | 146.3 |  |  |  | 146.3 | 142.2 | 145.3 | 121.3 | 122.6 | top |  |
| 17 | Triumphant Shield of the Tiger (15687, suffix 699) | 149.3 |  |  |  | 149.3 | 142.1 | 148.1 | 123.4 | 132.0 | top, top shield |  |
| 18 | Mercurial Guard of the Falcon (10158, suffix 446) | 147.9 |  |  |  | 147.9 | 140.8 | 146.6 | 121.4 | 129.5 | top |  |
| 19 | Plague Defiled Buckler (276456) | 145.4 |  |  |  | 145.4 | 141.2 | 144.4 | 119.5 | 121.0 | top |  |
| 20 | Wall of the Dead (1979) | 144.2 |  |  |  | 144.2 | 140.4 | 143.6 | 119.6 | 120.9 | top |  |
| 22 | Demon Guard of the Tiger (10366, suffix 696) | 143.0 |  |  |  | 143.0 | 136.3 | 141.9 | 118.0 | 125.9 | top |  |
| 24 | Antique Bulwark (281637) | 142.9 |  |  |  | 142.9 | 139.2 | 141.7 | 113.1 | 126.7 | top |  |
| 88 | Skull of Burning Shadows (13524) | 19.4 |  |  |  | 19.4 | 62.9 | 21.1 | 20.4 | 19.5 | top held |  |
| 89 | Cloud Stone (17737) | 21.9 |  |  |  | 21.9 | 56.3 | 23.1 | 22.0 | 21.9 | top held |  |
| 91 | Scepter of Interminable Focus (22329) | 34.8 |  |  |  | 34.8 | 52.0 | 35.2 | 35.0 | 35.1 | top held |  |
| 92 | Tome of Knowledge (13385) | 39.4 |  |  |  | 39.4 | 35.6 | 38.9 | 36.4 | 40.8 | top held |  |
| 93 | Tome of the Lost (22253) | 34.8 |  |  |  | 34.8 | 32.6 | 34.2 | 33.2 | 32.5 | top held |  |
| 94 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 30.2 |  |  |  | 30.2 | 25.8 | 29.7 | 27.9 | 34.6 | top held |  |
| 95 | Master's Rod of the Tiger (15942, suffix 699) | 30.2 |  |  |  | 30.2 | 25.8 | 29.7 | 27.9 | 34.6 | top held |  |
| 96 | Eternal Rod of the Sorcerer (15989, suffix 990403) | 27.3 |  |  |  | 27.3 | 25.9 | 26.9 | 25.9 | 25.2 | top held |  |
| 96 | Eternal Rod of the Tiger (15989, suffix 699) | 30.2 |  |  |  | 30.2 | 25.8 | 29.7 | 27.9 | 34.6 | top held |  |
| 97 | Obsidian Bauble (18316) | 34.3 |  |  |  | 34.3 | 30.6 | 33.6 | 33.9 | 33.9 | top held |  |
| 98 | Tome of the Darkspear Prophecy (272087) | 33.6 |  |  |  | 33.6 | 32.0 | 33.3 | 31.0 | 30.0 | top held |  |
| 99 | Elegant Scepter of the Tiger (15940, suffix 696) | 27.5 |  |  |  | 27.5 | 23.5 | 27.0 | 25.4 | 31.4 | top held |  |
| 100 | Bonecaster's Star of the Tiger (15986, suffix 696) | 27.5 |  |  |  | 27.5 | 23.5 | 27.0 | 25.4 | 31.4 | top held |  |
| 101 | Astral Orb of the Tiger (15987, suffix 696) | 27.5 |  |  |  | 27.5 | 23.5 | 27.0 | 25.4 | 31.4 | top held |  |
| 103 | Spellbound Tome (18695) | 30.5 |  |  |  | 30.5 | 29.6 | 30.0 | 29.5 | 29.0 | top held |  |
| 104 | Therazane's Touch (19315) | 29.8 |  |  |  | 29.8 | 27.3 | 29.0 | 29.3 | 29.1 | top held |  |
| 112 | Book of the Dead (13353) | 26.6 |  |  |  | 26.6 | 25.5 | 26.3 | 25.0 | 23.9 | unvalued: unmodelled use |  |
| 139 | Furbolg Medicine Pouch (16768) | 10.1 |  |  |  | 10.1 | 9.8 | 10.1 | 8.8 | 8.4 | unvalued: unmodelled use |  |
| 154 | Lapidis Tankard of Tidesippe (4696) | -16.9 |  |  |  | -16.9 | -12.1 | -16.2 | -13.1 | -22.7 | unvalued: unmodelled use |  |

## ranged (8 of 8 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 19.9 |  |  | 19.9 | 19.9 | 19.9 | 19.9 | 19.9 | top, current |  |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |


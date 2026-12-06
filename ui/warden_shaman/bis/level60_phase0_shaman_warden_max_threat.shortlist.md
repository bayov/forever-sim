# Shortlist: shaman_warden_max_threat

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `edb396d204d0a883a61e`, in 14m18s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 324.0 (below 440 Defense).

Final set: hit 9.0% (above 8% hit), Defense 325.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 43.0563, Crit 20.5838, Parry 17.6491, Hit 16.5008, Dodge 13.4558, SpellPenetration 3.2504
- below 8% hit: Hit 52.5046, Expertise 47.9706, Crit 20.1417, Parry 17.3983, Dodge 13.9727, SpellPenetration 3.0423
- above 8% hit: Expertise 43.7828, Crit 20.9101, Hit 18.1245, Parry 17.7653, Dodge 13.4824, SpellPenetration 3.1916
- below 440 Defense: Expertise 45.2151, Crit 21.4952, Parry 19.5675, Dodge 15.9540, Hit 15.5515, SpellPenetration 3.0313
- above 440 Defense: Expertise 45.2615, Crit 21.1255, Parry 17.5946, Hit 16.4770, Dodge 13.3433, SpellPenetration 3.1997

## head (34 of 1899 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Mask of the Unforgiven (13404) | 77.9 |  |  |  | 77.9 | 149.0 | 81.5 | 75.7 | 77.4 | top |  |
| 2 | Black Dragonscale Helm (252605) | 113.8 |  |  |  | 113.8 | 113.4 | 115.7 | 119.6 | 114.7 | top | yes |
| 3 | Blue Dragonscale Helm (252604) | 78.0 |  |  |  | 78.0 | 112.8 | 80.4 | 75.0 | 75.5 | top |  |
| 4 | Scarlet Executioner's Guise (284086) | 58.7 |  |  |  | 58.7 | 111.8 | 61.1 | 57.1 | 59.0 | top |  |
| 5 | Coif of The Five Thunders (227002) | 103.3 |  |  | 6.8 | 110.1 | 108.0 | 111.2 | 108.2 | 108.6 | top |  |
| 6 | Face of The Five Thunders (227021) | 99.0 |  |  | 6.8 | 105.8 | 103.9 | 106.8 | 104.7 | 105.3 | top, current |  |
| 7 | Outlaw's Collar (279253) | 97.7 |  |  |  | 97.7 | 97.1 | 98.6 | 101.8 | 99.0 | top |  |
| 8 | Tattered Leather Hood (18698) | 58.6 |  |  |  | 58.6 | 94.6 | 60.4 | 58.0 | 58.5 | top |  |
| 9 | Skyfury Helm (20134) | 93.7 |  |  |  | 93.7 | 92.3 | 94.5 | 92.9 | 93.7 | top |  |
| 10 | Carrion Scorpid Helm (18479) | 59.0 |  |  |  | 59.0 | 94.1 | 60.8 | 54.9 | 56.5 | top |  |
| 11 | Backwood Helm (18421) | 89.7 |  |  |  | 89.7 | 89.5 | 90.8 | 92.9 | 89.5 | top, guide |  |
| 12 | Eye of Rend (12587) | 75.1 |  |  |  | 75.1 | 91.8 | 76.4 | 74.8 | 76.0 | top |  |
| 13 | Braincage (12549) | 55.2 |  |  |  | 55.2 | 91.2 | 57.4 | 52.8 | 53.9 | top |  |
| 14 | Spellweaver's Turban (22267) | 53.9 |  |  |  | 53.9 | 88.5 | 56.0 | 51.7 | 52.6 | top |  |
| 15 | Chief Architect's Monocle (11839) | 52.2 |  |  |  | 52.2 | 88.2 | 54.6 | 51.5 | 52.9 | top |  |
| 16 | Beaststalker's Cap (16677) | 78.6 |  |  | 5.6 | 84.2 | 84.4 | 85.0 | 86.7 | 83.8 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Crown of The Five Thunders (227013) | 78.5 |  |  | 6.8 | 85.3 | 84.5 | 86.3 | 83.4 | 83.9 | top |  |
| 18 | Dinofrill Casque (280019) | 83.4 |  |  |  | 83.4 | 83.1 | 84.1 | 85.2 | 82.8 | top, guide |  |
| 19 | Defias Enforcer's Mask (287019) | 78.9 |  |  |  | 78.9 | 83.2 | 79.6 | 79.8 | 81.3 | top, unvalued: set not in the sim |  |
| 20 | Helm of Narv (2245) | 81.5 |  |  |  | 81.5 | 81.1 | 81.9 | 82.7 | 81.2 | top, guide |  |
| 21 | Cap of the Scarlet Savant (12752) | 78.4 |  |  |  | 78.4 | 77.4 | 79.6 | 79.8 | 79.9 | top |  |
| 22 | Coif of Elements (16667) | 69.5 |  |  | 6.6 | 76.1 | 75.3 | 76.9 | 74.2 | 74.9 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 23 | Warbear Helm (252485) | 75.0 |  |  |  | 75.0 | 74.3 | 75.3 | 76.8 | 76.4 | top |  |
| 24 | Helm of Latent Power (18807) | 74.5 |  |  |  | 74.5 | 73.5 | 75.5 | 72.8 | 73.0 | top |  |
| 25 | Crown of Tyranny (13359) | 74.4 |  |  |  | 74.4 | 73.1 | 74.7 | 72.8 | 74.0 | top |  |
| 26 | Shapeshifter's Helm (270117) | 67.9 |  |  |  | 67.9 | 67.5 | 68.6 | 72.2 | 68.6 | top |  |
| 28 | Shadowcraft Cap (16707) | 63.0 |  |  | 5.5 | 68.5 | 68.5 | 69.0 | 71.8 | 69.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Savage Gladiator Helm (11729) | 62.8 |  |  |  | 62.8 | 62.5 | 63.0 | 62.9 | 62.1 | guide: set not in the sim |  |
| 49 | Magister's Crown (16686) | 53.3 |  |  | 6.6 | 59.9 | 59.3 | 60.9 | 60.3 | 60.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Dreadmist Mask (16698) | 52.9 |  |  | 6.6 | 59.5 | 58.9 | 60.3 | 59.0 | 59.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Wildheart Cowl (16720) | 47.7 |  |  | 11.5 | 59.2 | 58.9 | 59.9 | 58.6 | 59.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Devout Crown (16693) | 45.6 |  |  | 6.6 | 52.2 | 51.9 | 53.0 | 51.9 | 52.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Twilight Cultist Cowl (20408) | 3.5 |  |  |  | 3.5 | 3.5 | 3.5 | 3.0 | 2.9 | unvalued: set not in the sim |  |
| 158 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (29 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 35.0 |  |  |  | 35.0 | 81.5 | 37.1 | 33.7 | 35.1 | top |  |
| 2 | Star of Mystaria (12103) | 33.9 |  |  |  | 33.9 | 80.7 | 36.2 | 32.6 | 34.3 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 38.8 |  |  |  | 38.8 | 74.3 | 40.8 | 37.8 | 39.1 | top |  |
| 4 | Pendant of Celerity (22340) | 33.6 |  |  |  | 33.6 | 69.7 | 35.4 | 35.3 | 34.3 | top |  |
| 5 | Beads of Ogre Might (22150) | 33.3 |  |  |  | 33.3 | 68.8 | 34.9 | 32.6 | 34.1 | top |  |
| 6 | Everstaring Abomination Eye (284097) | 25.9 |  |  |  | 25.9 | 61.9 | 27.5 | 24.3 | 26.1 | top |  |
| 7 | Sentimental Locket (276740) | 24.0 |  |  |  | 24.0 | 59.7 | 25.6 | 23.4 | 24.4 | top |  |
| 8 | Amulet of the Darkmoon (19491) | 50.3 |  |  |  | 50.3 | 50.0 | 50.7 | 55.3 | 52.4 | top, current | yes |
| 9 | Talisman of Evasion (13177) | 35.0 |  |  |  | 35.0 | 35.1 | 35.1 | 40.0 | 35.3 | top, guide |  |
| 10 | Evil Eye Pendant (18381) | 34.8 |  |  |  | 34.8 | 34.4 | 35.1 | 39.3 | 35.7 | top, guide |  |
| 11 | Lady Maye's Pendant (14558) | 37.9 |  |  |  | 37.9 | 37.3 | 38.6 | 38.3 | 38.7 | top |  |
| 12 | Scout's Medallion (19534) | 32.8 |  |  |  | 32.8 | 32.9 | 33.1 | 36.3 | 33.9 | top |  |
| 13 | Emberfury Talisman (12929) | 35.0 |  |  |  | 35.0 | 34.3 | 35.4 | 35.0 | 35.7 | top |  |
| 14 | Artifact Seeker's Pendant (277202) | 33.2 |  |  |  | 33.2 | 32.9 | 33.4 | 35.1 | 34.6 | top |  |
| 15 | Mark of Fordring (15411) | 33.4 |  |  |  | 33.4 | 32.4 | 33.7 | 34.9 | 34.7 | top, current |  |
| 16 | Prismatic Pendant of Eluding (12048, suffix 1772) | 28.9 |  |  |  | 28.9 | 29.4 | 29.1 | 33.7 | 29.4 | top |  |
| 16 | Prismatic Pendant of the Falcon (12048, suffix 444) | 29.2 |  |  |  | 29.2 | 29.3 | 29.8 | 32.7 | 30.4 | top |  |
| 16 | Prismatic Pendant of the Tiger (12048, suffix 697) | 29.5 |  |  |  | 29.5 | 29.1 | 29.7 | 32.9 | 30.9 | top |  |
| 17 | Jungle Necklace of Eluding (12046, suffix 1769) | 27.1 |  |  |  | 27.1 | 27.7 | 27.3 | 31.8 | 27.6 | top |  |
| 18 | Verek's Collar (11755) | 28.7 |  |  |  | 28.7 | 28.7 | 28.7 | 31.4 | 29.1 | top, guide |  |
| 19 | Woven Ivy Necklace (19159) | 28.9 |  |  |  | 28.9 | 28.7 | 29.1 | 31.1 | 30.1 | top |  |
| 20 | Beads of Ogre Mojo (22149) | 30.5 |  |  |  | 30.5 | 29.8 | 31.0 | 30.6 | 30.9 | top |  |
| 21 | Vermilion Necklace of the Tiger (12027, suffix 696) | 27.8 |  |  |  | 27.8 | 27.4 | 28.0 | 30.9 | 29.1 | top |  |
| 22 | Granite Necklace of the Tiger (12036, suffix 696) | 27.8 |  |  |  | 27.8 | 27.4 | 28.0 | 30.9 | 29.1 | top |  |
| 23 | Orb of the Darkmoon (19426) | 30.0 |  |  |  | 30.0 | 29.1 | 30.3 | 29.1 | 29.8 | top |  |
| 24 | Tempest Talisman (18317) | 29.0 |  |  |  | 29.0 | 28.5 | 29.5 | 30.1 | 29.8 | top |  |
| 27 | Barbed Thorn Necklace (18289) | 28.9 |  |  |  | 28.9 | 28.0 | 29.3 | 28.6 | 28.8 | top |  |
| 29 | Museum Keeper's Chain (281636) | 28.5 |  |  |  | 28.5 | 27.9 | 28.9 | 28.4 | 28.9 | top |  |
| 86 | Lei of Lilies (1315) | 7.5 |  |  |  | 7.5 | 7.6 | 7.5 | 6.8 | 7.7 | unvalued: unmodelled use |  |

## shoulder (37 of 1614 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of The Five Thunders (227003) | 71.7 |  |  | 6.8 | 78.5 | 113.6 | 80.7 | 75.0 | 76.3 | top |  |
| 2 | Spaulders of The Five Thunders (227019) | 96.9 |  |  | 6.8 | 103.6 | 107.7 | 104.8 | 103.9 | 104.5 | top, current | yes |
| 3 | Truestrike Shoulders (12927) | 50.8 |  |  |  | 50.8 | 104.3 | 53.3 | 48.4 | 50.6 | top |  |
| 4 | Darkspear Epaulets (272106) | 92.7 |  |  |  | 92.7 | 92.4 | 93.5 | 97.5 | 92.4 | top, guide |  |
| 5 | Hermit's Pauldron (275737) | 49.6 |  |  |  | 49.6 | 96.0 | 51.8 | 46.6 | 48.0 | top |  |
| 6 | Defiler's Chain Pauldrons (20158) | 82.0 |  |  | 6.6 | 88.6 | 88.7 | 89.5 | 91.3 | 88.2 | top, guide |  |
| 7 | Wyrmhide Spaulders (12082) | 36.9 |  |  |  | 36.9 | 90.7 | 39.4 | 34.9 | 36.3 | top |  |
| 8 | Darkspear Pauldrons (272105) | 83.5 |  |  |  | 83.5 | 83.3 | 84.4 | 89.8 | 84.8 | top |  |
| 9 | Savage Gladiator Shoulders (277117) | 53.7 |  |  |  | 53.7 | 89.2 | 55.3 | 50.4 | 52.4 | top, unvalued: set not in the sim |  |
| 10 | Defiler's Mail Pauldrons (20203) | 76.9 |  |  | 6.6 | 83.5 | 83.0 | 84.2 | 83.9 | 83.1 | top |  |
| 11 | Death's Clutch (14503) | 62.4 |  |  |  | 62.4 | 83.7 | 63.9 | 64.0 | 63.3 | top |  |
| 12 | Spaulders of Containment (287022) | 77.3 |  |  |  | 77.3 | 81.8 | 78.0 | 77.3 | 78.4 | top |  |
| 13 | Defiler's Leather Shoulders (20194) | 72.0 |  |  | 6.6 | 78.5 | 78.0 | 78.9 | 81.0 | 78.7 | top |  |
| 14 | Soulstealer Mantle (13374) | 43.0 |  |  |  | 43.0 | 78.9 | 45.2 | 42.6 | 43.4 | top |  |
| 15 | Defiler's Lizardhide Shoulders (20175) | 74.2 |  |  | 2.4 | 76.6 | 76.0 | 77.2 | 78.1 | 76.9 | top |  |
| 16 | Darkspear Shoulderguards (272958) | 70.0 |  |  |  | 70.0 | 69.1 | 71.0 | 68.0 | 68.3 | top |  |
| 17 | Bone Golem Shoulders (18686) | 66.6 |  |  |  | 66.6 | 66.7 | 67.4 | 69.6 | 66.2 | top, guide |  |
| 18 | Stratholme Militia Shoulderguard (18742) | 65.1 |  |  |  | 65.1 | 65.2 | 65.7 | 68.5 | 64.6 | top |  |
| 19 | Shadowcraft Spaulders (16708) | 54.4 |  |  | 5.5 | 59.9 | 67.3 | 60.7 | 64.0 | 60.4 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Naga Scale Spaulders (279829) | 35.6 |  |  |  | 35.6 | 64.4 | 36.9 | 32.3 | 33.8 | top |  |
| 21 | Darkspear Shoulders (272104) | 59.0 |  |  |  | 59.0 | 58.3 | 59.9 | 58.3 | 58.9 | top |  |
| 22 | Pauldrons of Elements (16669) | 52.3 |  |  | 6.6 | 58.9 | 58.3 | 59.3 | 56.6 | 57.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 23 | Beaststalker's Mantle (16679) | 53.1 |  |  | 5.6 | 58.7 | 58.9 | 59.2 | 58.9 | 57.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Demondash Spaulders (18320) | 57.8 |  |  |  | 57.8 | 57.5 | 58.1 | 59.2 | 57.3 | top |  |
| 25 | Spaulders of the Unseen (13116) | 54.0 |  |  |  | 54.0 | 54.1 | 54.5 | 58.6 | 54.6 | top |  |
| 26 | Wyrmtongue Shoulders (13358) | 53.8 |  |  |  | 53.8 | 53.9 | 54.3 | 58.3 | 54.3 | top |  |
| 28 | Defiler's Epaulets (20176) | 53.0 |  |  | 2.4 | 55.4 | 54.7 | 56.1 | 53.5 | 54.5 | top |  |
| 29 | Stormshroud Shoulders (15058) | 49.5 |  |  | 4.7 | 54.3 | 54.3 | 54.6 | 56.1 | 53.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 30 | Darkspear Shoulderpads (272103) | 54.9 |  |  |  | 54.9 | 54.3 | 55.8 | 54.9 | 55.5 | top |  |
| 31 | Mantle of the Timbermaw (19050) | 54.7 |  |  |  | 54.7 | 53.5 | 55.6 | 55.5 | 55.0 | top |  |
| 42 | Mantle of The Five Thunders (227011) | 45.3 |  |  | 6.8 | 52.1 | 51.8 | 52.6 | 49.5 | 50.2 | set partner |  |
| 44 | Wildheart Spaulders (16718) | 39.4 |  |  | 11.5 | 50.9 | 50.6 | 51.6 | 50.2 | 50.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Dreadmist Mantle (16701) | 40.1 |  |  | 6.6 | 46.7 | 46.1 | 47.3 | 46.2 | 46.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Magister's Mantle (16689) | 38.7 |  |  | 6.6 | 45.3 | 44.9 | 46.1 | 45.6 | 45.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Defias Enforcer's Shoulderpads (276741) | 39.7 |  |  |  | 39.7 | 38.9 | 39.8 | 39.2 | 40.0 | unvalued: set not in the sim |  |
| 82 | Devout Mantle (16695) | 32.5 |  |  | 6.6 | 39.1 | 39.0 | 39.8 | 39.3 | 39.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Twilight Cultist Mantle (20406) | 3.2 |  |  |  | 3.2 | 3.2 | 3.2 | 2.7 | 2.7 | unvalued: set not in the sim |  |

## back (32 of 1447 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 43.4 |  |  |  | 43.4 | 78.6 | 45.4 | 42.3 | 43.0 | top, current |  |
| 2 | Howler's Furs (272414) | 38.5 |  |  |  | 38.5 | 73.9 | 40.1 | 37.5 | 39.1 | top |  |
| 3 | Stalwart Cloak (272415) | 33.4 |  |  |  | 33.4 | 69.4 | 35.1 | 30.8 | 32.5 | top |  |
| 4 | Cloak of Flames (3475) | 22.0 |  |  |  | 22.0 | 58.1 | 23.7 | 20.2 | 21.7 | top |  |
| 5 | Shifting Cloak (18511) | 50.9 |  |  |  | 50.9 | 51.5 | 51.3 | 57.1 | 51.6 | top, current | yes |
| 6 | Windserpent Scaled Cloak (284866) | 27.2 |  |  |  | 27.2 | 45.3 | 28.2 | 29.1 | 27.6 | top |  |
| 7 | Cape of the Black Baron (13340) | 38.0 |  |  |  | 38.0 | 37.7 | 38.3 | 42.1 | 39.3 | top |  |
| 8 | Cloak of the Tidemistress (276737) | 22.9 |  |  |  | 22.9 | 40.8 | 23.7 | 21.0 | 22.2 | top |  |
| 9 | Shadow Prowler's Cloak (22269) | 36.3 |  |  |  | 36.3 | 36.4 | 36.6 | 39.7 | 37.1 | top |  |
| 10 | Stoneskin Gargoyle Cape (13397) | 36.3 |  |  |  | 36.3 | 36.0 | 36.5 | 37.3 | 36.7 | top, guide |  |
| 11 | Deathguard's Cloak (20068) | 35.9 |  |  |  | 35.9 | 35.2 | 36.0 | 37.1 | 37.0 | top |  |
| 12 | Blackveil Cape (11626) | 32.6 |  |  |  | 32.6 | 32.5 | 32.9 | 36.2 | 33.6 | top |  |
| 13 | Pale Moon Cloak (18734) | 25.5 |  |  |  | 25.5 | 35.9 | 26.0 | 24.8 | 25.9 | top |  |
| 14 | Chromatic Cloak (18509) | 35.1 |  |  |  | 35.1 | 34.6 | 35.4 | 34.4 | 35.5 | top |  |
| 15 | Fel Cape (279269) | 34.7 |  |  |  | 34.7 | 34.2 | 35.0 | 34.5 | 35.1 | top |  |
| 16 | Predator's Shroud (287044) | 33.1 |  |  |  | 33.1 | 33.0 | 33.3 | 34.8 | 33.9 | top |  |
| 17 | Heliotrope Cloak (18496) | 33.4 |  |  |  | 33.4 | 32.9 | 34.0 | 34.5 | 34.0 | top |  |
| 18 | Blisterbane Wrap (12552) | 30.0 |  |  |  | 30.0 | 30.1 | 30.3 | 33.5 | 30.7 | top |  |
| 19 | Hide of the Wild (18510) | 32.7 |  |  |  | 32.7 | 32.1 | 33.2 | 32.3 | 32.6 | top |  |
| 20 | Shroud of Arcane Mastery (22330) | 32.9 |  |  |  | 32.9 | 32.0 | 33.0 | 31.7 | 32.9 | top |  |
| 21 | Master's Cloak of the Falcon (10249, suffix 443) | 29.7 |  |  |  | 29.7 | 29.7 | 30.2 | 32.5 | 30.5 | top |  |
| 21 | Master's Cloak of the Tiger (10249, suffix 696) | 29.9 |  |  |  | 29.9 | 29.6 | 30.1 | 32.8 | 31.0 | top |  |
| 22 | Adventurer's Cape of the Falcon (10258, suffix 443) | 29.7 |  |  |  | 29.7 | 29.7 | 30.2 | 32.5 | 30.5 | top |  |
| 22 | Adventurer's Cape of the Tiger (10258, suffix 696) | 29.9 |  |  |  | 29.9 | 29.6 | 30.1 | 32.8 | 31.0 | top |  |
| 23 | Masterwork Cape of the Tiger (10267, suffix 696) | 29.9 |  |  |  | 29.9 | 29.6 | 30.1 | 32.8 | 31.0 | top |  |
| 24 | Supreme Cape of the Tiger (15437, suffix 696) | 29.9 |  |  |  | 29.9 | 29.6 | 30.1 | 32.8 | 31.0 | top |  |
| 25 | Dark Phantom Cape (13122) | 28.0 |  |  |  | 28.0 | 28.2 | 28.3 | 31.6 | 28.7 | top |  |
| 29 | Regal Direhorn Drape (280045) | 31.2 |  |  |  | 31.2 | 30.2 | 31.3 | 30.5 | 31.3 | top |  |
| 31 | Shroud of the Exile (15421) | 30.1 |  |  |  | 30.1 | 29.5 | 30.5 | 29.6 | 30.0 | top |  |
| 48 | The Emperor's New Cape (11930) | 27.4 |  |  |  | 27.4 | 27.5 | 27.6 | 28.4 | 27.8 | guide |  |
| 63 | Horseman's Unyielding Shroud (284100) | 24.9 |  |  |  | 24.9 | 24.4 | 24.9 | 24.6 | 25.6 | unvalued: set not in the sim |  |
| 71 | Redoubt Cloak (18495) | 22.2 |  |  |  | 22.2 | 21.7 | 22.2 | 21.7 | 21.9 | guide |  |

## chest (32 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dawn Armor (252483) | 110.8 |  |  |  | 110.8 | 146.6 | 113.5 | 118.9 | 112.2 | top |  |
| 2 | Furbolg Rib Protector (280084) | 88.4 |  |  |  | 88.4 | 142.5 | 91.3 | 88.7 | 87.0 | top, guide |  |
| 3 | Robes of Dark Summons (280057) | 65.3 |  |  |  | 65.3 | 129.1 | 68.5 | 61.9 | 64.3 | top |  |
| 4 | Onyxia Scale Breastplate (15141) | 121.9 |  |  |  | 121.9 | 121.0 | 123.0 | 122.2 | 120.6 | top, current | yes |
| 5 | Chain of The Five Thunders (227024) | 106.9 |  |  | 6.8 | 113.7 | 111.7 | 114.7 | 112.1 | 112.6 | top, current |  |
| 6 | Shadowcraft Tunic (16721) | 77.0 |  |  | 5.5 | 82.6 | 111.7 | 84.4 | 86.4 | 82.9 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Savage Gladiator Chain (11726) | 105.2 |  |  |  | 105.2 | 103.9 | 105.9 | 107.1 | 105.0 | top, guide: set not in the sim |  |
| 8 | Ogre Forged Hauberk (18530) | 101.2 |  |  |  | 101.2 | 100.5 | 102.2 | 104.5 | 100.9 | top, guide |  |
| 9 | Timbermaw Tunic (252484) | 97.0 |  |  |  | 97.0 | 95.2 | 97.7 | 102.8 | 99.3 | top |  |
| 10 | Cutthroat Chestguard (276739) | 64.3 |  |  |  | 64.3 | 99.7 | 65.9 | 60.5 | 62.8 | top |  |
| 11 | Beaststalker's Tunic (16674) | 90.1 |  |  | 5.6 | 95.7 | 95.5 | 96.5 | 98.4 | 95.2 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Vest of The Five Thunders (227004) | 90.0 |  |  | 6.8 | 96.8 | 95.1 | 97.5 | 92.8 | 94.2 | top |  |
| 13 | Breastplate of Bloodthirst (12757) | 93.2 |  |  |  | 93.2 | 92.3 | 93.9 | 95.7 | 93.7 | top |  |
| 14 | Tunic of The Five Thunders (227016) | 82.5 |  |  | 6.8 | 89.3 | 88.4 | 90.3 | 86.7 | 87.1 | top |  |
| 15 | Scales of the Devourer (282027) | 89.0 |  |  |  | 89.0 | 87.7 | 89.5 | 89.4 | 87.7 | top |  |
| 16 | Vest of Elements (16666) | 80.1 |  |  | 6.6 | 86.7 | 85.2 | 87.5 | 83.3 | 84.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 17 | Breastplate of the Chosen (13090) | 84.3 |  |  |  | 84.3 | 83.9 | 85.1 | 85.6 | 83.8 | top |  |
| 18 | Wildthorn Mail (12624) | 49.0 |  |  |  | 49.0 | 84.4 | 50.7 | 44.9 | 45.9 | top |  |
| 19 | Bloodmail Hauberk (14611) | 71.7 |  |  | 9.8 | 81.5 | 81.4 | 82.0 | 81.4 | 79.7 | top |  |
| 20 | Spitfire Breastplate (20479) | 79.8 |  |  |  | 79.8 | 79.3 | 80.8 | 81.3 | 78.0 | top |  |
| 21 | Alanna's Embrace (13314) | 79.6 |  |  |  | 79.6 | 77.4 | 80.2 | 77.5 | 79.3 | top |  |
| 22 | Atal'ai Breastplate of the Falcon (10784, suffix 464) | 74.9 |  |  |  | 74.9 | 74.6 | 75.8 | 78.2 | 74.8 | top |  |
| 23 | Masterwork Breastplate of the Tiger (10266, suffix 723) | 72.1 |  |  |  | 72.1 | 71.4 | 72.5 | 75.2 | 71.6 | top |  |
| 26 | Defias Enforcer's Chest (287020) | 69.0 |  |  |  | 69.0 | 68.6 | 69.5 | 73.8 | 70.3 | unvalued: set not in the sim |  |
| 27 | Tombstone Breastplate (13944) | 72.1 |  |  |  | 72.1 | 70.7 | 72.8 | 72.6 | 72.7 | top |  |
| 28 | Stormshroud Armor (15056) | 63.7 |  |  | 4.7 | 68.4 | 68.0 | 69.1 | 71.4 | 67.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Magister's Robes (16688) | 52.7 |  |  | 6.6 | 59.3 | 58.8 | 60.3 | 59.4 | 59.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Dreadmist Robe (16700) | 51.0 |  |  | 6.6 | 57.6 | 57.0 | 58.1 | 56.3 | 57.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Wildheart Vest (16706) | 44.4 |  |  | 11.5 | 55.9 | 55.9 | 56.6 | 54.6 | 55.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Devout Robe (16690) | 46.6 |  |  | 6.6 | 53.2 | 52.9 | 54.0 | 52.8 | 53.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Dragonscale Breastplate (8367) | 29.2 |  |  |  | 29.2 | 29.2 | 29.3 | 25.4 | 26.9 | unvalued: unmodelled use |  |
| 214 | Twilight Cultist Robe (20407) | 4.3 |  |  |  | 4.3 | 4.3 | 4.3 | 3.6 | 3.6 | unvalued: set not in the sim |  |

## wrist (29 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Slashclaw Bracers (13211) | 42.3 |  |  |  | 42.3 | 78.5 | 44.1 | 41.5 | 41.5 | top, guide |  |
| 2 | Blackmist Armguards (12966) | 35.3 |  |  |  | 35.3 | 71.1 | 36.9 | 33.4 | 35.2 | top |  |
| 3 | Time-Forgotten Bindings (287041) | 34.5 |  |  |  | 34.5 | 70.5 | 36.1 | 31.6 | 33.3 | top |  |
| 4 | Forest Stalker's Bracers (19587) | 54.7 |  |  |  | 54.7 | 54.3 | 55.1 | 59.2 | 56.1 | top | yes |
| 5 | Forest Stalker's Bracers (19589) | 47.8 |  |  |  | 47.8 | 47.5 | 48.2 | 51.8 | 49.0 | top |  |
| 6 | Bands of The Five Thunders (227017) | 44.3 |  |  | 6.8 | 51.1 | 50.3 | 51.5 | 50.1 | 50.7 | top, current |  |
| 7 | Bindings of The Five Thunders (227001) | 44.2 |  |  | 6.8 | 50.9 | 49.9 | 51.2 | 49.0 | 49.8 | top |  |
| 8 | Bindings of Elements (16671) | 31.8 |  |  | 6.6 | 38.4 | 49.0 | 39.2 | 36.7 | 37.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 9 | Beaststalker's Bindings (16681) | 39.6 |  |  | 5.6 | 45.2 | 45.3 | 45.5 | 47.5 | 45.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Blackmaw Bindings (287030) | 42.6 |  |  |  | 42.6 | 42.3 | 43.1 | 44.8 | 42.0 | top |  |
| 11 | Satyrhide Armbands (270125) | 41.6 |  |  |  | 41.6 | 41.6 | 42.1 | 44.5 | 41.6 | top |  |
| 12 | Windtalker's Wristguards (19582) | 43.0 |  |  |  | 43.0 | 42.3 | 43.3 | 42.3 | 43.1 | top |  |
| 13 | Spitfire Bracers (20481) | 41.9 |  |  |  | 41.9 | 41.7 | 42.5 | 43.2 | 41.4 | top |  |
| 14 | Shadowcraft Bracers (16710) | 34.6 |  |  | 5.5 | 40.1 | 40.2 | 40.4 | 43.1 | 40.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Lordly Armguards (13135) | 41.1 |  |  |  | 41.1 | 40.9 | 41.5 | 41.9 | 41.2 | top |  |
| 16 | Bracers of the Eclipse (18375) | 39.5 |  |  |  | 39.5 | 39.1 | 39.7 | 41.7 | 40.4 | top |  |
| 17 | Pyremail Wristguards of the Falcon (11765, suffix 443) | 39.7 |  |  |  | 39.7 | 39.8 | 40.2 | 41.0 | 39.7 | top |  |
| 18 | Deepfury Bracers (13120) | 36.6 |  |  |  | 36.6 | 36.5 | 36.9 | 40.0 | 37.3 | top |  |
| 19 | Wristguards of Renown (22204) | 37.9 |  |  |  | 37.9 | 37.6 | 38.1 | 39.9 | 38.7 | top |  |
| 20 | Wildheart Bracers (16714) | 27.9 |  |  | 11.5 | 39.4 | 39.0 | 39.9 | 39.8 | 39.8 | top, unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dryad's Wrist Bindings (19595) | 38.6 |  |  |  | 38.6 | 37.7 | 39.2 | 37.9 | 38.3 | top |  |
| 22 | Bracers of The Five Thunders (227009) | 30.6 |  |  | 6.8 | 37.4 | 37.2 | 37.8 | 35.9 | 36.3 | top |  |
| 23 | Masterwork Bracers of the Tiger (10265, suffix 696) | 35.8 |  |  |  | 35.8 | 35.5 | 36.0 | 37.8 | 35.9 | top |  |
| 24 | Triumphant Bracers of the Tiger (15679, suffix 696) | 35.7 |  |  |  | 35.7 | 35.4 | 35.9 | 37.7 | 35.8 | top |  |
| 26 | Windtalker's Wristguards (19583) | 36.8 |  |  |  | 36.8 | 36.1 | 37.0 | 36.2 | 36.8 | top |  |
| 33 | Rubicund Armguards (11679) | 34.7 |  |  |  | 34.7 | 34.7 | 34.9 | 35.1 | 34.3 | guide |  |
| 42 | Magister's Bindings (16683) | 26.4 |  |  | 6.6 | 33.0 | 32.6 | 33.3 | 32.6 | 33.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Dreadmist Bracers (16703) | 25.6 |  |  | 6.6 | 32.2 | 32.0 | 32.6 | 31.9 | 32.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Devout Bracers (16697) | 19.5 |  |  | 6.6 | 26.1 | 26.0 | 26.4 | 25.7 | 26.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (35 of 1737 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 51.6 | 117.4 |  |  | 169.0 | 204.2 | 170.8 | 165.6 | 166.8 | top, current | yes |
| 2 | Voone's Vice Grips (13963) | 63.1 |  |  |  | 63.1 | 117.1 | 65.7 | 61.5 | 61.9 | top, guide |  |
| 3 | Skyfury Gauntlets (20133) | 73.4 |  |  |  | 73.4 | 108.3 | 75.6 | 70.6 | 71.7 | top, current |  |
| 4 | Gauntlets of The Five Thunders (227006) | 64.2 |  |  | 6.8 | 71.0 | 106.5 | 73.2 | 68.1 | 69.6 | top |  |
| 5 | Gauntlets of Accuracy (18349) | 55.1 |  |  |  | 55.1 | 91.3 | 57.0 | 56.0 | 54.0 | top |  |
| 6 | Gauntlets of Elements (16672) | 46.7 |  |  | 6.6 | 53.3 | 85.5 | 55.1 | 50.6 | 51.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 7 | Stormshroud Gloves (21278) | 43.1 |  |  | 4.7 | 47.9 | 83.4 | 49.8 | 46.9 | 47.4 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 8 | Raider Gloves (272099) | 75.4 |  |  |  | 75.4 | 75.1 | 76.0 | 81.4 | 77.1 | top |  |
| 9 | Dreadmist Wraps (16705) | 38.4 |  |  | 6.6 | 45.0 | 81.1 | 46.9 | 43.3 | 45.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Mourning Handguards (279257) | 77.7 |  |  |  | 77.7 | 77.8 | 78.6 | 81.0 | 77.8 | top, guide |  |
| 11 | Fists of The Five Thunders (227022) | 69.1 |  |  | 6.8 | 75.9 | 74.6 | 76.6 | 75.3 | 75.5 | top |  |
| 12 | Compound Gloves (287018) | 40.7 |  |  |  | 40.7 | 76.2 | 42.5 | 38.6 | 40.3 | top |  |
| 13 | Bloodmail Gauntlets (14615) | 62.3 |  |  | 9.8 | 72.1 | 71.1 | 72.7 | 71.7 | 72.0 | top |  |
| 14 | Raider Gloves (272100) | 64.5 |  |  |  | 64.5 | 64.3 | 65.0 | 69.7 | 66.0 | top |  |
| 15 | Grimm's Packing Gloves (276395) | 33.6 |  |  |  | 33.6 | 69.5 | 35.2 | 31.3 | 33.4 | top |  |
| 16 | Raider Handguards (272101) | 68.5 |  |  |  | 68.5 | 67.7 | 69.3 | 65.7 | 66.2 | top |  |
| 17 | Darkspinner Claws (13532) | 34.4 |  |  |  | 34.4 | 66.8 | 35.9 | 31.3 | 32.6 | top |  |
| 18 | Gauntlets of Deftness (22410) | 63.7 |  |  |  | 63.7 | 63.9 | 64.3 | 66.4 | 62.9 | top, guide |  |
| 19 | Devilsaur Gauntlets (15063) | 46.5 |  |  | 16.5 | 63.0 | 62.0 | 63.3 | 63.3 | 63.6 | top |  |
| 20 | Desertstalkers's Gauntlets (20713) | 61.3 |  |  |  | 61.3 | 61.3 | 61.9 | 63.4 | 61.0 | top |  |
| 21 | Quickdraw Gloves (18377) | 59.5 |  |  |  | 59.5 | 59.0 | 59.9 | 62.9 | 59.9 | top |  |
| 22 | Timbermaw Brawlers (19049) | 58.7 |  |  |  | 58.7 | 57.9 | 59.0 | 62.1 | 60.3 | top |  |
| 23 | Gordok's Gauntlets (18367) | 61.4 |  |  |  | 61.4 | 60.4 | 62.1 | 60.3 | 60.4 | top |  |
| 24 | Gordok's Gloves (18368) | 59.4 |  |  |  | 59.4 | 59.0 | 60.2 | 61.8 | 60.2 | top |  |
| 25 | Beaststalker's Gloves (16676) | 53.9 |  |  | 5.6 | 59.5 | 59.6 | 60.1 | 61.2 | 59.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Wastewalker's Gauntlets (20712) | 58.4 |  |  |  | 58.4 | 58.1 | 58.9 | 59.5 | 58.3 | top |  |
| 27 | Spitfire Gauntlets (20480) | 57.1 |  |  |  | 57.1 | 56.7 | 57.8 | 58.6 | 56.2 | top |  |
| 28 | Stonerender Gauntlets (17007) | 57.0 |  |  |  | 57.0 | 55.7 | 57.3 | 56.1 | 56.9 | top |  |
| 30 | Savage Gladiator Grips (11730) | 54.9 |  |  |  | 54.9 | 54.7 | 55.4 | 55.7 | 54.7 | unvalued: set not in the sim |  |
| 32 | Shadowcraft Gloves (16712) | 46.8 |  |  | 5.5 | 52.3 | 52.1 | 52.6 | 55.0 | 53.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Grasp of The Five Thunders (227014) | 39.4 |  |  | 6.8 | 46.2 | 46.0 | 46.7 | 44.1 | 44.7 | set partner |  |
| 59 | Scalegut Clenchers (275616) | 44.2 |  |  |  | 44.2 | 44.3 | 44.5 | 44.5 | 43.4 | guide |  |
| 95 | Magister's Gloves (16684) | 30.5 |  |  | 6.6 | 37.1 | 36.9 | 37.7 | 36.8 | 37.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Wildheart Gloves (16717) | 19.8 |  |  | 11.5 | 31.3 | 31.3 | 31.7 | 30.6 | 30.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Devout Gloves (16692) | 24.5 |  |  | 6.6 | 31.1 | 31.0 | 31.5 | 30.5 | 31.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (29 of 1593 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Girdle of The Five Thunders (227018) | 66.3 |  |  | 6.8 | 73.1 | 108.3 | 75.1 | 70.8 | 72.4 | top, current | yes |
| 2 | Marksman's Girdle (22232) | 63.8 |  |  |  | 63.8 | 99.9 | 65.9 | 66.6 | 63.3 | top |  |
| 3 | Ban'thok Sash (11662) | 48.4 |  |  |  | 48.4 | 83.8 | 50.5 | 47.0 | 48.4 | top |  |
| 4 | Clutch of Andros (13956) | 46.1 |  |  |  | 46.1 | 82.0 | 48.3 | 45.3 | 46.7 | top |  |
| 5 | Bloodmail Belt (14614) | 61.7 |  |  | 9.8 | 71.5 | 71.0 | 72.0 | 73.5 | 71.9 | top |  |
| 6 | Cord of The Five Thunders (227008) | 65.1 |  |  | 6.8 | 71.9 | 70.9 | 72.8 | 71.2 | 71.2 | top, current |  |
| 7 | Warpwood Binding (18393) | 66.7 |  |  |  | 66.7 | 66.3 | 67.5 | 69.2 | 66.7 | top, guide |  |
| 8 | Belt of the Archmage (18405) | 67.3 |  |  |  | 67.3 | 65.9 | 68.4 | 67.9 | 67.9 | top |  |
| 9 | Blackmaw Chain Belt (280067) | 62.3 |  |  |  | 62.3 | 62.9 | 62.7 | 67.0 | 61.7 | top, guide |  |
| 10 | Defiler's Mail Girdle (20195) | 56.9 |  |  | 6.6 | 63.5 | 63.0 | 64.3 | 63.1 | 63.1 | top |  |
| 11 | Defiler's Chain Girdle (20150) | 56.0 |  |  | 6.6 | 62.5 | 61.4 | 62.9 | 62.1 | 62.5 | top |  |
| 12 | Stormseeker's Girdle (272399) | 60.8 |  |  |  | 60.8 | 60.0 | 61.7 | 59.6 | 59.9 | top |  |
| 13 | Windseeker's Belt (272410) | 61.4 |  |  |  | 61.4 | 59.7 | 61.6 | 60.2 | 61.0 | top |  |
| 14 | Might of the Timbermaw (19044) | 57.9 |  |  |  | 57.9 | 57.1 | 58.2 | 61.5 | 59.6 | top |  |
| 15 | Defiler's Leather Girdle (20190) | 51.1 |  |  | 6.6 | 57.7 | 56.6 | 58.0 | 57.7 | 58.0 | top |  |
| 16 | Sash of The Five Thunders (227010) | 50.6 |  |  | 6.8 | 57.3 | 56.9 | 58.0 | 55.9 | 56.4 | top |  |
| 17 | Beaststalker's Belt (16680) | 50.3 |  |  | 5.6 | 55.9 | 55.7 | 56.4 | 57.4 | 55.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Defiler's Cloth Girdle (20163) | 54.1 |  |  | 2.4 | 56.5 | 55.4 | 57.2 | 56.0 | 55.9 | top |  |
| 19 | Verek's Leash (22242) | 55.9 |  |  |  | 55.9 | 55.1 | 56.4 | 56.5 | 55.6 | top |  |
| 20 | Cord of Elements (16673) | 49.0 |  |  | 6.6 | 55.6 | 54.8 | 56.0 | 54.5 | 55.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 21 | Defiler's Lizardhide Girdle (20171) | 52.1 |  |  | 2.4 | 54.5 | 54.0 | 55.3 | 54.6 | 54.5 | top |  |
| 22 | Sash of the Grand Hunt (22207) | 52.9 |  |  |  | 52.9 | 53.0 | 53.4 | 54.9 | 52.6 | top |  |
| 23 | Shadowcraft Belt (16713) | 46.1 |  |  | 5.5 | 51.6 | 51.5 | 52.0 | 54.4 | 52.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Frostwolf Mail Belt (19088) | 52.6 |  |  |  | 52.6 | 52.6 | 53.2 | 54.2 | 52.4 | guide |  |
| 38 | Scalegut Belt (275617) | 46.7 |  |  |  | 46.7 | 46.8 | 47.0 | 48.0 | 46.2 | guide |  |
| 47 | Magister's Belt (16685) | 38.9 |  |  | 6.6 | 45.5 | 44.9 | 46.2 | 45.7 | 46.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Wildheart Belt (16716) | 33.5 |  |  | 11.5 | 45.1 | 44.9 | 45.6 | 44.6 | 45.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Dreadmist Belt (16702) | 36.7 |  |  | 6.6 | 43.3 | 42.7 | 43.8 | 42.8 | 43.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Devout Belt (16696) | 30.5 |  |  | 6.6 | 37.1 | 36.9 | 37.7 | 37.4 | 37.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (32 of 1976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 127.9 |  |  |  | 127.9 | 163.6 | 130.5 | 133.3 | 127.7 | top | yes |
| 2 | Kilt of The Five Thunders (227005) | 80.5 |  |  | 6.8 | 87.3 | 122.5 | 89.7 | 83.3 | 84.8 | top, current |  |
| 3 | Blademaster Leggings (12963) | 84.4 |  |  |  | 84.4 | 120.5 | 86.4 | 88.6 | 84.0 | top |  |
| 4 | Plaguehound Leggings (18736) | 82.7 |  |  |  | 82.7 | 118.9 | 84.9 | 87.9 | 83.5 | top |  |
| 5 | Legguards of the Chromatic Defier (12903) | 101.9 |  |  |  | 101.9 | 101.7 | 102.8 | 107.0 | 102.2 | top, guide |  |
| 6 | Outrider's Lizardhide Pants (22741) | 104.9 |  |  |  | 104.9 | 103.6 | 105.9 | 106.4 | 105.9 | top |  |
| 7 | Outrider's Leather Pants (22740) | 100.6 |  |  |  | 100.6 | 100.3 | 101.5 | 105.7 | 101.4 | top |  |
| 8 | Defias Enforcer's Legguards (276746) | 64.7 |  |  |  | 64.7 | 100.9 | 66.8 | 66.9 | 65.1 | top, unvalued: set not in the sim |  |
| 9 | Pristine Scorpid Leggings (252606) | 96.9 |  |  |  | 96.9 | 93.9 | 97.7 | 95.3 | 94.9 | top |  |
| 10 | Outrider's Mail Leggings (22676) | 94.7 |  |  |  | 94.7 | 93.5 | 95.7 | 93.0 | 94.1 | top |  |
| 11 | Beaststalker's Pants (16678) | 83.4 |  |  | 5.6 | 89.0 | 89.0 | 89.9 | 93.6 | 88.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Leggings of Destruction (18524) | 91.0 |  |  |  | 91.0 | 90.6 | 92.0 | 92.6 | 90.5 | top, guide |  |
| 13 | Bloodmail Legguards (14612) | 81.0 |  |  | 9.8 | 90.7 | 90.1 | 91.4 | 92.1 | 90.7 | top |  |
| 14 | Magister's Leggings (16687) | 50.8 |  |  | 6.6 | 57.4 | 89.6 | 59.4 | 55.8 | 57.4 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Ironfeather Leggings (252486) | 86.4 |  |  |  | 86.4 | 84.2 | 87.7 | 86.4 | 85.6 | top |  |
| 16 | Legplates of The Five Thunders (227020) | 79.8 |  |  | 6.8 | 86.6 | 85.3 | 87.3 | 84.7 | 85.7 | top |  |
| 17 | Spearfisher's Waders (287031) | 76.8 |  |  |  | 76.8 | 77.3 | 77.8 | 81.9 | 76.1 | top |  |
| 18 | Silvermoon Leggings (18378) | 80.8 |  |  |  | 80.8 | 79.7 | 81.6 | 79.0 | 78.9 | top |  |
| 19 | Warbear Woolies (15065) | 77.0 |  |  |  | 77.0 | 76.0 | 77.4 | 81.5 | 79.1 | top |  |
| 20 | Devilsaur Leggings (15062) | 59.9 |  |  | 16.5 | 76.4 | 75.1 | 76.8 | 76.7 | 77.3 | top |  |
| 21 | Outrider's Silk Leggings (22747) | 74.8 |  |  |  | 74.8 | 73.5 | 75.7 | 72.7 | 73.9 | top |  |
| 22 | Savage Gladiator Leggings (11728) | 73.5 |  |  |  | 73.5 | 73.1 | 73.9 | 75.5 | 73.2 | top, unvalued: set not in the sim |  |
| 23 | Windscale Sarong (10842) | 39.7 |  |  |  | 39.7 | 75.5 | 41.5 | 36.8 | 38.5 | top |  |
| 25 | Masterwork Legplates of the Tiger (10273, suffix 723) | 69.4 |  |  |  | 69.4 | 68.7 | 69.8 | 72.9 | 69.3 | top |  |
| 28 | Shadowcraft Pants (16709) | 61.5 |  |  | 5.5 | 67.0 | 67.3 | 67.5 | 71.5 | 67.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Tristam Legguards (12964) | 69.6 |  |  |  | 69.6 | 69.6 | 69.7 | 70.8 | 68.1 | guide |  |
| 30 | Stormshroud Pants (15057) | 62.3 |  |  | 4.7 | 67.0 | 66.6 | 67.7 | 70.2 | 66.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 36 | Kilt of Elements (16668) | 59.2 |  |  | 6.6 | 65.8 | 64.9 | 66.3 | 62.7 | 63.4 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 37 | Wildheart Kilt (16719) | 54.0 |  |  | 11.5 | 65.5 | 64.8 | 66.1 | 64.7 | 65.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Leggings of The Five Thunders (227012) | 56.6 |  |  | 6.8 | 63.4 | 63.1 | 64.1 | 60.3 | 61.2 | set partner |  |
| 97 | Dreadmist Leggings (16699) | 42.0 |  |  | 6.6 | 48.6 | 48.2 | 49.2 | 47.6 | 48.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Devout Skirt (16694) | 37.0 |  |  | 6.6 | 43.6 | 43.4 | 44.2 | 42.8 | 43.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (32 of 1647 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bloodmail Boots (14616) | 71.0 |  |  | 9.8 | 80.8 | 116.4 | 82.9 | 80.4 | 80.3 | top | yes |
| 2 | Windreaver Greaves (13967) | 68.6 |  |  |  | 68.6 | 104.8 | 70.8 | 71.1 | 67.9 | top |  |
| 3 | Greaves of Withering Despair (22240) | 57.1 |  |  |  | 57.1 | 92.6 | 59.2 | 54.3 | 55.6 | top, current |  |
| 4 | Kayser's Boots of Precision (22231) | 50.4 |  |  |  | 50.4 | 86.1 | 52.6 | 49.3 | 50.7 | top |  |
| 5 | Shadowcraft Boots (16711) | 53.7 |  |  | 5.5 | 59.2 | 70.1 | 60.1 | 63.1 | 59.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Treads of The Five Thunders (227023) | 62.6 |  |  | 6.8 | 69.3 | 68.1 | 69.9 | 67.3 | 68.2 | top, current |  |
| 7 | Slippers of The Five Thunders (227007) | 61.3 |  |  | 6.8 | 68.0 | 67.1 | 68.8 | 65.7 | 66.2 | top |  |
| 8 | Drudge Boots (21532) | 65.8 |  |  |  | 65.8 | 65.3 | 66.1 | 68.8 | 66.8 | top |  |
| 9 | Beaststalker's Boots (16675) | 58.8 |  |  | 5.6 | 64.4 | 64.5 | 64.9 | 67.7 | 63.9 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Defiler's Chain Greaves (20154) | 59.5 |  |  | 6.6 | 66.1 | 66.2 | 66.6 | 67.6 | 65.5 | top, guide |  |
| 11 | Defiler's Mail Greaves (20199) | 59.5 |  |  | 6.6 | 66.1 | 66.2 | 66.6 | 67.6 | 65.5 | top |  |
| 12 | Timmy's Galoshes (13402) | 62.6 |  |  |  | 62.6 | 62.7 | 63.2 | 65.3 | 62.3 | top, guide |  |
| 13 | Swiftdart Battleboots (13284) | 60.4 |  |  |  | 60.4 | 60.5 | 61.1 | 62.9 | 60.1 | top, guide |  |
| 14 | Ash Covered Boots (18716) | 55.4 |  |  |  | 55.4 | 55.8 | 55.7 | 60.0 | 55.3 | top |  |
| 15 | Dunestalker's Boots (20715) | 55.9 |  |  |  | 55.9 | 55.7 | 56.3 | 59.9 | 56.9 | top |  |
| 16 | Octoclaw Chain Boots (280017) | 58.9 |  |  |  | 58.9 | 58.9 | 59.6 | 59.7 | 58.3 | top |  |
| 17 | Savage Gladiator Greaves (11731) | 57.4 |  |  |  | 57.4 | 57.1 | 57.7 | 59.3 | 57.2 | top, guide: set not in the sim |  |
| 18 | Fleetfoot Greaves (11627) | 55.1 |  |  |  | 55.1 | 55.3 | 55.7 | 58.4 | 54.8 | top |  |
| 19 | Swiftwalker Boots (12553) | 53.3 |  |  |  | 53.3 | 53.3 | 53.8 | 57.8 | 54.2 | top |  |
| 20 | Defiler's Leather Boots (20186) | 49.8 |  |  | 6.6 | 56.4 | 56.1 | 56.6 | 57.7 | 56.4 | top |  |
| 21 | Mongoose Boots (18506) | 52.4 |  |  |  | 52.4 | 52.6 | 52.9 | 57.1 | 53.0 | top |  |
| 22 | Apprentice's Protective Treads (280078) | 54.1 |  |  |  | 54.1 | 53.8 | 54.7 | 56.5 | 54.6 | top |  |
| 24 | Defiler's Lizardhide Boots (20167) | 51.3 |  |  | 2.4 | 53.7 | 53.4 | 54.1 | 54.3 | 53.7 | top |  |
| 32 | Greaves of The Five Thunders (227015) | 43.8 |  |  | 6.8 | 50.6 | 50.4 | 51.1 | 48.0 | 48.8 | set partner |  |
| 36 | Boots of Elements (16670) | 43.2 |  |  | 6.6 | 49.8 | 49.4 | 50.2 | 49.8 | 48.0 | unvalued: The Elements: 4 piece bonus not modelled, 5 piece bonus clashes, 8 piece bonus not modelled |  |
| 67 | Defiler's Cloth Boots (20159) | 40.6 |  |  | 2.4 | 43.0 | 42.4 | 43.4 | 41.2 | 42.0 | set partner |  |
| 85 | Magister's Boots (16682) | 32.2 |  |  | 6.6 | 38.8 | 38.4 | 39.3 | 38.4 | 38.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Wildheart Boots (16715) | 27.3 |  |  | 11.5 | 38.9 | 38.8 | 39.2 | 37.6 | 38.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Sandals (16704) | 31.8 |  |  | 6.6 | 38.5 | 38.1 | 38.8 | 37.3 | 38.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Devout Sandals (16691) | 24.5 |  |  | 6.6 | 31.1 | 31.1 | 31.5 | 30.4 | 31.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Stormcloth Boots (10039) | 31.1 |  |  |  | 31.1 | 30.0 | 31.3 | 29.9 | 30.3 | unvalued: set not in the sim |  |
| 125 | Defias Enforcer's Prowlers (287021) | 30.9 |  |  |  | 30.9 | 30.4 | 31.0 | 30.0 | 31.2 | unvalued: set not in the sim |  |

## finger (30 of 976 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 51.1 |  |  |  | 51.1 | 86.3 | 53.0 | 50.9 | 52.2 | top |  |
| 2 | Cutthroat's Signet (272408) | 46.1 |  |  |  | 46.1 | 82.2 | 48.0 | 48.5 | 47.2 | top, guide |  |
| 3 | Warden's Signet of Ferocity (275981) | 43.1 |  |  |  | 43.1 | 78.5 | 44.8 | 42.4 | 44.4 | top |  |
| 4 | Watcher's Signet of Ferocity (275976) | 40.5 |  |  |  | 40.5 | 75.9 | 42.1 | 39.6 | 41.6 | top |  |
| 5 | Channeler's Ring (272406) | 40.1 |  |  |  | 40.1 | 75.6 | 42.2 | 39.7 | 40.5 | top, current |  |
| 6 | Tracker's Signet of Ferocity (275972) | 36.1 |  |  |  | 36.1 | 71.6 | 37.7 | 35.2 | 37.0 | top |  |
| 7 | Warden's Signet of Vigilance (275984) | 66.2 |  |  |  | 66.2 | 70.5 | 66.9 | 68.2 | 68.6 | top, guide | yes |
| 8 | Rune Band of Wizardry (22339) | 34.5 |  |  |  | 34.5 | 69.8 | 36.2 | 33.0 | 34.3 | top |  |
| 9 | Tarnished Elven Ring (18500) | 33.6 |  |  |  | 33.6 | 69.7 | 35.4 | 35.3 | 34.3 | top |  |
| 10 | Watcher's Signet of Vigilance (275980) | 64.8 |  |  |  | 64.8 | 69.1 | 65.5 | 66.9 | 67.1 | top, current | yes |
| 11 | Initiate's Signet of Ferocity (275968) | 33.4 |  |  |  | 33.4 | 69.0 | 35.0 | 32.5 | 34.2 | top |  |
| 12 | Tracker's Signet of Vigilance (275975) | 62.1 |  |  |  | 62.1 | 66.5 | 62.8 | 64.2 | 64.4 | top, current |  |
| 13 | Blackstone Ring (17713) | 30.6 |  |  |  | 30.6 | 66.2 | 32.2 | 29.8 | 31.3 | top |  |
| 14 | Venomvessel Ring (280015) | 26.2 |  |  |  | 26.2 | 65.9 | 28.0 | 24.5 | 26.3 | top |  |
| 15 | Ring of Demonic Guile (18314) | 27.2 |  |  |  | 27.2 | 63.1 | 29.1 | 26.5 | 27.5 | top |  |
| 16 | Initiate's Signet of Vigilance (275971) | 57.9 |  |  |  | 57.9 | 62.4 | 58.6 | 60.1 | 60.2 | top |  |
| 17 | Warden's Signet of Brilliance (275982) | 46.1 |  |  |  | 46.1 | 44.8 | 46.6 | 46.2 | 46.5 | top |  |
| 18 | Magus Ring (13283) | 26.6 |  |  |  | 26.6 | 44.6 | 27.8 | 26.3 | 27.3 | top |  |
| 19 | Watcher's Signet of Brilliance (275977) | 42.7 |  |  |  | 42.7 | 41.5 | 43.2 | 42.9 | 43.1 | top, current |  |
| 20 | Don Rodrigo's Band (21563) | 41.1 |  |  |  | 41.1 | 39.6 | 41.1 | 40.6 | 41.5 | top |  |
| 21 | Signet of the Soulless Rider (284102) | 23.4 |  |  |  | 23.4 | 40.9 | 24.3 | 23.6 | 24.4 | top, unvalued: set not in the sim |  |
| 22 | Legionnaire's Band (19510) | 37.3 |  |  |  | 37.3 | 36.8 | 37.5 | 40.4 | 39.0 | top |  |
| 23 | Don Mauricio's Band of Domination (22433) | 38.7 |  |  |  | 38.7 | 37.7 | 39.1 | 39.0 | 39.2 | top |  |
| 24 | Myrmidon's Signet (2246) | 35.7 |  |  |  | 35.7 | 35.3 | 35.9 | 37.4 | 37.3 | top, guide |  |
| 25 | Drakeclaw Band of Eluding (10795, suffix 1769) | 32.4 |  |  |  | 32.4 | 32.6 | 32.5 | 37.3 | 32.7 | top |  |
| 26 | Tracker's Signet of Brilliance (275973) | 36.3 |  |  |  | 36.3 | 35.3 | 36.7 | 36.7 | 36.7 | top |  |
| 27 | Eagle's Head Signet (260217) | 32.5 |  |  |  | 32.5 | 32.6 | 33.0 | 36.5 | 33.8 | top |  |
| 28 | Magma Forged Band (22255) | 33.0 |  |  |  | 33.0 | 32.7 | 33.2 | 36.2 | 34.4 | top |  |
| 29 | Innervating Band (18701) | 32.1 |  |  |  | 32.1 | 32.1 | 32.4 | 35.6 | 33.2 | top |  |
| 140 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (57 of 103 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 121.1 |  |  | 121.1 | 121.1 | 121.1 | 121.1 | 121.1 | top, current | yes |
| 2 | Eye of the Beast (13968) | 20.6 | 71.7 |  |  | 92.3 | 91.9 | 92.6 | 93.2 | 92.9 | top |  |
| 3 | Blackhand's Breadth (13965) | 20.6 | 66.8 |  |  | 87.3 | 86.9 | 87.7 | 88.3 | 87.9 | top |  |
| 4 | Adaptive Combat Assistant (272437) | 47.4 | 23.0 |  |  | 70.4 | 75.8 | 71.2 | 72.8 | 72.8 | top, current | yes |
| 5 | Everlook Delivery Bot (274760) | 0.0 | 56.6 |  |  | 56.6 | 56.6 | 56.6 | 56.6 | 56.6 | top |  |
| 6 | Smolderweb's Eye (13213) | 16.5 |  |  |  | 16.5 | 52.5 | 18.1 | 15.6 | 16.5 | top |  |
| 7 | Rune of the Guard Captain (19120) | 18.4 |  |  |  | 18.4 | 43.4 | 19.6 | 18.1 | 18.9 | top |  |
| 8 | Flamebreak Talisman (280071) | 6.7 | 36.3 |  |  | 43.0 | 43.1 | 43.1 | 42.0 | 43.3 | top |  |
| 9 | Heart of Wyrmthalak (22321) | 5.1 | 32.4 |  |  | 37.5 | 37.5 | 37.6 | 36.7 | 37.7 | top |  |
| 10 | Golden Banana (270226) | 0.0 | 37.7 |  |  | 37.7 | 37.7 | 37.7 | 37.7 | 37.7 | top |  |
| 11 | Everlook Pathcarver (274759) | 0.0 | 37.2 |  |  | 37.2 | 37.2 | 37.2 | 37.2 | 37.2 | top |  |
| 12 | Frostwolf Insignia Rank 6 (17909) | 26.9 |  |  |  | 26.9 | 27.9 | 27.0 | 31.9 | 26.7 | top, guide: unmodelled use |  |
| 13 | Darkmoon Card: Maelstrom (19289) | 0.0 | 27.5 |  |  | 27.5 | 27.5 | 27.5 | 27.5 | 27.5 | top |  |
| 14 | Hand of Justice (11815) | 5.9 | 20.5 |  |  | 26.4 | 26.1 | 26.4 | 26.6 | 26.7 | top |  |
| 15 | Cannonball Runner (13382) | 8.3 |  |  |  | 8.3 | 26.3 | 9.1 | 7.8 | 8.2 | top, unvalued: unmodelled use |  |
| 16 | Smokey's Lighter (13171) | 0.0 | 26.2 |  |  | 26.2 | 26.2 | 26.2 | 26.2 | 26.2 | top |  |
| 17 | Weakness Analyzer (272438) | 18.0 | 6.7 |  |  | 24.7 | 23.9 | 24.9 | 24.5 | 24.4 | top |  |
| 18 | Scalding Flamehoof (280074) | 18.2 |  |  |  | 18.2 | 18.1 | 18.4 | 19.5 | 19.0 | top |  |
| 19 | Jewel of the Guard Captain (270225) | 18.3 |  |  |  | 18.3 | 17.7 | 18.5 | 18.6 | 18.4 | top |  |
| 20 | Second Wind (11819) | 5.0 | 13.5 |  |  | 18.5 | 18.3 | 18.6 | 18.5 | 18.4 | top |  |
| 21 | Royal Seal of Eldre'Thalas (18471) | 18.0 |  |  |  | 18.0 | 17.2 | 18.2 | 17.8 | 17.7 | top |  |
| 22 | Defender's Grip Stabilizer (272440) | 16.9 |  |  |  | 16.9 | 16.0 | 16.9 | 17.9 | 16.7 | top, guide |  |
| 23 | Behemoth Bones (280065) | 16.7 |  |  |  | 16.7 | 16.1 | 16.7 | 17.5 | 17.8 | top |  |
| 25 | Mark of Tyranny (13966) | 13.5 |  |  |  | 13.5 | 14.0 | 13.5 | 16.0 | 13.3 | guide |  |
| 26 | Frostwolf Insignia Rank 3 (17906) | 13.5 |  |  |  | 13.5 | 14.0 | 13.5 | 16.0 | 13.3 | unvalued: unmodelled use |  |
| 27 | Frostwolf Insignia Rank 4 (17907) | 13.5 |  |  |  | 13.5 | 14.0 | 13.5 | 16.0 | 13.3 | unvalued: unmodelled use |  |
| 28 | Frostwolf Insignia Rank 5 (17908) | 13.5 |  |  |  | 13.5 | 14.0 | 13.5 | 16.0 | 13.3 | unvalued: unmodelled use |  |
| 29 | Arena Grand Master (19024) | 13.5 |  |  |  | 13.5 | 14.0 | 13.5 | 16.0 | 13.3 | unvalued: unmodelled use |  |
| 35 | Vigilance Charm (18370) | 10.7 |  |  |  | 10.7 | 10.2 | 10.7 | 11.2 | 11.3 | guide |  |
| 42 | Defiler's Talisman (20072) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | 8.0 | 8.7 | unvalued: unmodelled use |  |
| 48 | Hyper-Radiant Flame Reflector (18638) | 7.1 |  |  |  | 7.1 | 7.1 | 7.1 | 6.0 | 7.4 | unvalued: unmodelled use |  |
| 49 | Defiler's Talisman (21115) | 7.1 |  |  |  | 7.1 | 7.1 | 7.1 | 6.6 | 7.3 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (34 of 582 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 772.7 |  |  | 772.7 | 772.7 | 772.7 | 772.7 | 772.7 | top, current | yes |
| 2 | Ironfoe (11684) | 0.0 | 125.3 | 164.4 |  | 289.7 | 289.7 | 289.7 | 289.7 | 289.7 | top, guide |  |
| 3 | Greenhammer (279261) | 38.7 |  | 185.9 |  | 224.6 | 260.7 | 226.4 | 225.3 | 225.4 | top, guide |  |
| 4 | Axe of the Deep Woods (811) | 0.0 | 35.5 | 166.5 |  | 202.0 | 202.0 | 202.0 | 202.0 | 202.0 | top |  |
| 5 | Bagh Nakh (250618) | 25.8 |  | 168.7 |  | 194.5 | 194.6 | 194.8 | 197.7 | 195.5 | top |  |
| 6 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 70.6 |  | 123.5 |  | 194.2 | 191.5 | 195.1 | 193.6 | 193.6 | top |  |
| 7 | Lightcrest Hammer (276419) | 0.0 | 56.2 | 136.3 |  | 192.5 | 192.5 | 192.5 | 192.5 | 192.5 | top |  |
| 8 | Frostbite (19103) | 16.0 |  | 174.1 |  | 190.1 | 189.4 | 190.1 | 190.9 | 191.1 | top |  |
| 9 | Ripsaw (9478) | 4.9 | 75.6 | 109.9 |  | 190.4 | 190.2 | 190.4 | 190.6 | 190.7 | top |  |
| 10 | Darkspear Skirmisher's Bludgeon (272091) | 14.6 |  | 173.7 |  | 188.3 | 188.0 | 188.3 | 187.9 | 188.8 | top |  |
| 11 | Mass of McGowan (13006) | 17.7 |  | 169.2 |  | 186.9 | 186.5 | 186.9 | 187.0 | 187.8 | top |  |
| 12 | Bloody Claws of Attack (280068) | 14.2 |  | 172.2 |  | 186.4 | 186.1 | 186.6 | 187.1 | 187.0 | top |  |
| 13 | Cold Forged Hammer (20648) | 13.1 |  | 164.9 |  | 178.0 | 178.0 | 178.3 | 178.1 | 178.4 | top |  |
| 14 | Tooth of Eranikus (10837) | 22.9 |  | 119.5 |  | 142.4 | 178.1 | 144.0 | 141.7 | 142.7 | top |  |
| 15 | Bonechill Hammer (14487) | 0.0 | 32.9 | 144.8 |  | 177.7 | 177.7 | 177.7 | 177.7 | 177.7 | top |  |
| 16 | Cinderedge Crescent (280029) | 24.3 |  | 149.3 |  | 173.6 | 173.0 | 173.7 | 173.9 | 174.4 | top |  |
| 17 | Crystal-Infused Cleaver (279908) | 16.9 |  | 156.0 |  | 173.0 | 172.6 | 173.2 | 173.6 | 173.7 | top |  |
| 18 | Bloodfist (11744) | 10.2 | 63.7 | 98.7 |  | 172.6 | 172.4 | 172.6 | 172.6 | 173.1 | top |  |
| 19 | Willey's Back Scratcher (22404) | 16.4 |  | 155.2 |  | 171.5 | 171.2 | 171.6 | 171.4 | 172.3 | top |  |
| 20 | Hammer of the Vesper (18683) | 17.0 |  | 152.0 |  | 169.0 | 168.7 | 169.0 | 168.9 | 169.8 | top |  |
| 21 | Felstone Reaver of the Sorcerer (15239, suffix 990629) | 64.6 |  | 102.6 |  | 167.2 | 164.8 | 168.1 | 166.6 | 166.7 | top |  |
| 22 | Hand of Edward the Odd (2243) | 103.8 | 2.4 | 60.3 |  | 166.5 | 162.4 | 168.0 | 165.8 | 165.4 | guide |  |
| 24 | Hammer of the Northern Wind (810) | 0.0 | 41.5 | 125.5 |  | 167.0 | 167.0 | 167.0 | 167.0 | 167.0 | top |  |
| 32 | Annihilator (12798) | 6.9 |  | 149.0 |  | 155.9 | 155.6 | 155.9 | 156.2 | 156.4 | current |  |
| 34 | Demonfork (12621) | 0.0 |  | 155.1 |  | 155.1 | 155.1 | 155.1 | 155.1 | 155.1 | unvalued: unmodelled chance on hit |  |
| 51 | Masterwork Stormhammer (12794) | 0.0 | 12.8 | 126.0 |  | 138.8 | 138.8 | 138.8 | 138.8 | 138.8 | guide |  |
| 57 | Serenity (12781) | 0.0 |  | 132.9 |  | 132.9 | 132.9 | 132.9 | 132.9 | 132.9 | unvalued: unmodelled chance on hit |  |
| 74 | Hurd Smasher (13198) | 0.0 |  | 114.1 |  | 114.1 | 114.1 | 114.1 | 114.1 | 114.1 | unvalued: unmodelled chance on hit |  |
| 90 | Fist of Stone (17733) | 7.9 |  | 89.7 |  | 97.6 | 97.6 | 97.6 | 97.0 | 97.8 | unvalued: unmodelled chance on hit |  |
| 91 | Fist of the Damned (10804) | 2.6 |  | 94.3 |  | 96.9 | 96.8 | 96.9 | 97.1 | 96.9 | unvalued: unmodelled chance on hit |  |
| 100 | Fist of Stone (17943) | 2.2 |  | 87.7 |  | 90.0 | 90.0 | 90.0 | 89.6 | 89.6 | unvalued: unmodelled chance on hit |  |
| 127 | Keris of Zul'Serak (12582) | 0.0 | 6.7 | 26.8 |  | 33.5 | 33.5 | 33.5 | 33.5 | 33.5 | guide |  |
| 135 | Julie's Dagger (6660) | 0.0 |  | 23.0 |  | 23.0 | 23.0 | 23.0 | 23.0 | 23.0 | unvalued: unmodelled chance on hit |  |
| 148 | Enchanted Azsharite Felbane Dagger (10697) | 8.9 |  | 4.5 |  | 13.3 | 13.0 | 13.4 | 13.8 | 13.9 | unvalued: unmodelled use |  |

## offhand (43 of 2043 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Observer's Shield (18485) | 154.4 |  |  |  | 154.4 | 190.3 | 156.5 | 136.9 | 137.9 | top, top shield |  |
| 2 | Evergreen Shield (279262) | 179.7 |  |  |  | 179.7 | 178.9 | 180.2 | 159.7 | 160.0 | top, top shield, current | yes |
| 3 | Skullflame Shield (1168) | 131.7 | 26.4 |  |  | 158.1 | 158.1 | 158.2 | 139.1 | 139.6 | top, top shield, guide |  |
| 4 | Rhombeard Protector (13205) | 145.1 |  |  |  | 145.1 | 144.6 | 145.7 | 128.6 | 128.3 | top, top shield |  |
| 5 | Raptorscale Bulwark (280014) | 145.4 |  |  |  | 145.4 | 144.7 | 145.5 | 129.7 | 128.5 | top, top shield |  |
| 6 | Draconian Aegis of the Legion (22336) | 145.0 |  |  |  | 145.0 | 144.1 | 145.2 | 126.9 | 127.1 | top, top shield |  |
| 7 | Crest of Supremacy (10835) | 144.8 |  |  |  | 144.8 | 144.1 | 145.1 | 131.4 | 130.0 | top, top shield |  |
| 8 | Draconian Deflector (12602) | 143.2 |  |  |  | 143.2 | 142.4 | 143.2 | 125.6 | 125.5 | top, top shield, current |  |
| 9 | Rattlecage Buckler (14528) | 142.6 |  |  |  | 142.6 | 142.4 | 143.1 | 125.6 | 125.7 | top, top shield |  |
| 10 | Dreadguard's Protector (18756) | 142.9 |  |  |  | 142.9 | 142.1 | 142.9 | 126.4 | 126.8 | top, top shield |  |
| 11 | Masterwork Shield of the Falcon (10271, suffix 446) | 142.3 |  |  |  | 142.3 | 142.3 | 142.9 | 129.7 | 127.3 | top, top shield |  |
| 12 | Hyperion Shield of the Falcon (10367, suffix 446) | 142.3 |  |  |  | 142.3 | 142.3 | 142.9 | 129.7 | 127.3 | top, top shield |  |
| 13 | Exalted Shield of the Falcon (14982, suffix 446) | 142.3 |  |  |  | 142.3 | 142.3 | 142.9 | 129.7 | 127.3 | top, top shield |  |
| 14 | Triumphant Shield of the Tiger (15687, suffix 699) | 142.6 |  |  |  | 142.6 | 142.2 | 142.8 | 130.0 | 127.9 | top, top shield |  |
| 15 | Sacred Protector (16998) | 141.2 |  |  |  | 141.2 | 141.2 | 141.6 | 123.8 | 124.5 | top |  |
| 16 | Mercurial Guard of the Falcon (10158, suffix 446) | 140.6 |  |  |  | 140.6 | 140.7 | 141.2 | 128.3 | 125.9 | top |  |
| 17 | The Immovable Object (19321) | 141.1 |  |  |  | 141.1 | 141.1 | 141.2 | 122.2 | 123.4 | top |  |
| 18 | Demon Guard of the Falcon (10366, suffix 443) | 136.3 |  |  |  | 136.3 | 136.3 | 136.8 | 123.8 | 121.6 | top |  |
| 18 | Demon Guard of the Tiger (10366, suffix 696) | 136.5 |  |  |  | 136.5 | 136.1 | 136.7 | 124.1 | 122.1 | top |  |
| 19 | Plague Defiled Buckler (276456) | 135.3 |  |  |  | 135.3 | 134.6 | 135.4 | 118.0 | 118.2 | top |  |
| 20 | Magnificent Guard of the Falcon (15675, suffix 443) | 134.7 |  |  |  | 134.7 | 134.7 | 135.2 | 122.5 | 120.3 | top |  |
| 20 | Magnificent Guard of the Tiger (15675, suffix 696) | 135.0 |  |  |  | 135.0 | 134.6 | 135.2 | 122.8 | 120.8 | top |  |
| 21 | Heroic Guard of the Falcon (15887, suffix 443) | 134.7 |  |  |  | 134.7 | 134.7 | 135.2 | 122.5 | 120.3 | top |  |
| 21 | Heroic Guard of the Tiger (15887, suffix 696) | 135.0 |  |  |  | 135.0 | 134.6 | 135.2 | 122.8 | 120.8 | top |  |
| 87 | Skull of Burning Shadows (13524) | 20.4 |  |  |  | 20.4 | 56.5 | 22.1 | 18.9 | 20.6 | top held |  |
| 88 | Scepter of Interminable Focus (22329) | 37.4 |  |  |  | 37.4 | 55.0 | 38.8 | 38.1 | 38.3 | top held |  |
| 89 | Cloud Stone (17737) | 21.5 |  |  |  | 21.5 | 50.3 | 23.1 | 21.2 | 21.9 | top held |  |
| 90 | Tome of Knowledge (13385) | 36.2 |  |  |  | 36.2 | 35.9 | 36.6 | 38.8 | 37.8 | top held |  |
| 91 | Obsidian Bauble (18316) | 34.7 |  |  |  | 34.7 | 33.7 | 35.3 | 35.4 | 35.1 | top held |  |
| 92 | High Councillor's Scepter of the Tiger (15941, suffix 699) | 30.5 |  |  |  | 30.5 | 30.2 | 30.8 | 34.0 | 32.1 | top held |  |
| 93 | Master's Rod of the Tiger (15942, suffix 699) | 30.5 |  |  |  | 30.5 | 30.2 | 30.8 | 34.0 | 32.1 | top held |  |
| 94 | Eternal Rod of the Tiger (15989, suffix 699) | 30.5 |  |  |  | 30.5 | 30.2 | 30.8 | 34.0 | 32.1 | top held |  |
| 95 | Tome of the Lost (22253) | 31.0 |  |  |  | 31.0 | 30.1 | 31.4 | 30.7 | 31.1 | top held |  |
| 96 | Elegant Scepter of the Falcon (15940, suffix 443) | 27.5 |  |  |  | 27.5 | 27.6 | 28.0 | 30.7 | 28.7 | top held |  |
| 96 | Elegant Scepter of the Tiger (15940, suffix 696) | 27.8 |  |  |  | 27.8 | 27.4 | 28.0 | 30.9 | 29.1 | top held |  |
| 97 | Bonecaster's Star of the Tiger (15986, suffix 696) | 27.8 |  |  |  | 27.8 | 27.4 | 28.0 | 30.9 | 29.1 | top held |  |
| 98 | Astral Orb of the Falcon (15987, suffix 443) | 27.5 |  |  |  | 27.5 | 27.6 | 28.0 | 30.7 | 28.7 | top held |  |
| 98 | Astral Orb of the Tiger (15987, suffix 696) | 27.8 |  |  |  | 27.8 | 27.4 | 28.0 | 30.9 | 29.1 | top held |  |
| 99 | Resplendent Orb of the Tiger (15988, suffix 696) | 27.8 |  |  |  | 27.8 | 27.4 | 28.0 | 30.9 | 29.1 | top held |  |
| 103 | Therazane's Touch (19315) | 29.0 |  |  |  | 29.0 | 27.6 | 29.3 | 28.6 | 28.5 | top held |  |
| 114 | Book of the Dead (13353) | 21.6 |  |  |  | 21.6 | 21.6 | 22.0 | 21.9 | 22.4 | unvalued: unmodelled use |  |
| 138 | Furbolg Medicine Pouch (16768) | 7.1 |  |  |  | 7.1 | 7.1 | 7.1 | 6.6 | 7.3 | unvalued: unmodelled use |  |
| 152 | Lapidis Tankard of Tidesippe (4696) | -20.0 |  |  |  | -20.0 | -20.0 | -20.1 | -23.9 | -20.8 | unvalued: unmodelled use |  |

## ranged (7 of 7 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 20.7 |  |  | 20.7 | 20.7 | 20.7 | 20.7 | 20.7 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, current |  |
| 7 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |


# Shortlist: shaman_warden_balanced

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `3f0f32f7a5e690bb3ccc`, in 0s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 11.0% (above 8% hit), Defense 355.0 (below 440 Defense), miss+dodge+parry+block 58.9% (below uncrushable).

Final set: hit 8.0% (at 8% hit), Defense 351.0 (below 440 Defense), miss+dodge+parry+block 55.9% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 8.5372, Crit 6.0483, Dodge 4.7069, Parry 4.1238, MeleeHaste 3.7101, Block 0.8827
- below 8% hit: Hit 12.7956, Expertise 5.3307, MeleeHaste 4.7340, Crit 4.5055, Parry 3.8714, Dodge 3.2474
- above 8% hit: Expertise 8.5372, Crit 6.0483, Dodge 4.7069, Parry 4.1238, MeleeHaste 3.7101, Block 0.8827
- below 440 Defense: Parry 8.1804, Dodge 7.9572, Expertise 6.3375, Crit 4.6941, MeleeHaste 2.9117, Block 2.7097
- above 440 Defense: Expertise 7.0839, Crit 4.7329, MeleeHaste 4.3091, Parry 3.9444, Dodge 3.5838, Agility 0.5622
- below uncrushable: Dodge 8.0488, Parry 8.0109, Expertise 7.6117, Crit 6.1243, MeleeHaste 3.6808, Block 2.5760
- above uncrushable: Expertise 7.6879, Dodge 5.5763, Parry 5.2131, Crit 5.0907, MeleeHaste 3.5183, SpellPenetration 0.7588

## head (37 of 1926 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Crescent Hunt (278302) | 43.8 |  |  |  | 43.8 | 57.1 | 43.8 | 38.5 | 38.5 | 38.5 | 36.6 | top, current |  |
| 2 | Starsong Circlet (278457) | 29.4 |  |  |  | 29.4 | 53.4 | 29.4 | 24.0 | 24.1 | 23.7 | 25.9 | top |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 50.0 |  |  |  | 50.0 | 43.1 | 50.0 | 42.4 | 43.5 | 46.1 | 42.5 | top | yes |
| 4 | Spiritcaller Headdress (280963) | 35.5 |  |  | 0.8 | 36.2 | 49.4 | 36.2 | 29.4 | 29.8 | 28.1 | 31.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 5 | Helm of the Murkwatch (278417) | 32.2 |  |  |  | 32.2 | 47.2 | 32.2 | 26.1 | 27.2 | 24.1 | 26.9 | top |  |
| 6 | Mask of Festering Madness (278237) | 33.3 |  |  |  | 33.3 | 46.5 | 33.3 | 30.3 | 29.8 | 30.6 | 28.3 | top |  |
| 7 | Spiritcaller Crown (280957) | 43.5 |  |  | 2.9 | 46.4 | 43.8 | 46.4 | 38.4 | 40.3 | 37.7 | 39.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Mask of the Unforgiven (13404) | 19.8 |  |  |  | 19.8 | 43.0 | 19.8 | 17.2 | 16.4 | 18.8 | 16.2 | top |  |
| 9 | Outlaw's Collar (279253) | 42.5 |  |  |  | 42.5 | 38.0 | 42.5 | 35.0 | 35.9 | 37.2 | 35.0 | top |  |
| 10 | Howling Peak Helm (279515) | 42.1 |  |  |  | 42.1 | 39.2 | 42.1 | 36.8 | 36.9 | 36.5 | 35.3 | top |  |
| 11 | Roostkeeper's Visage (278273) | 40.6 |  |  |  | 40.6 | 36.8 | 40.6 | 35.4 | 34.8 | 37.6 | 34.0 | top |  |
| 12 | Helm of Narv (2245) | 39.5 |  |  |  | 39.5 | 37.5 | 39.5 | 33.0 | 34.1 | 31.9 | 32.5 | top, guide |  |
| 13 | Crown of the Hollow Queen (278615) | 25.4 |  |  |  | 25.4 | 39.0 | 25.4 | 20.9 | 21.1 | 21.1 | 22.6 | top |  |
| 14 | Helmet of Ten Storms (16947) | 39.0 |  |  |  | 39.0 | 37.0 | 39.0 | 32.2 | 32.4 | 30.9 | 32.6 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Black Dragonscale Helm (252605) | 38.8 |  |  |  | 38.8 | 35.1 | 38.8 | 34.4 | 33.8 | 35.8 | 33.4 | top |  |
| 16 | Face of The Five Thunders (227021) | 36.5 |  |  | 1.9 | 38.4 | 36.8 | 38.4 | 31.9 | 32.9 | 31.7 | 32.5 | top |  |
| 17 | Dinofrill Casque (280019) | 38.1 |  |  |  | 38.1 | 34.4 | 38.1 | 31.5 | 32.4 | 31.9 | 31.1 | top, guide |  |
| 18 | Coif of The Five Thunders (227002) | 35.5 |  |  | 1.9 | 37.5 | 36.2 | 37.5 | 31.1 | 31.3 | 31.4 | 32.6 | top |  |
| 19 | Mask of the Dreadmother (278936) | 37.5 |  |  |  | 37.5 | 35.5 | 37.5 | 34.8 | 33.0 | 36.5 | 31.3 | top |  |
| 20 | Beaststalker's Cap (16677) | 35.1 |  |  | 2.2 | 37.4 | 35.0 | 37.4 | 32.2 | 32.6 | 31.7 | 31.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Skyfury Helm (20134) | 36.5 |  |  |  | 36.5 | 33.8 | 36.5 | 29.3 | 30.4 | 29.6 | 29.9 | top |  |
| 22 | Phantomspeaker Mask (278450) | 36.5 |  |  |  | 36.5 | 34.4 | 36.5 | 29.2 | 30.2 | 28.7 | 30.4 | top |  |
| 23 | Backwood Helm (18421) | 36.5 |  |  |  | 36.5 | 32.6 | 36.5 | 31.1 | 31.2 | 31.9 | 30.2 | top, guide |  |
| 24 | Warbear Helm (252485) | 34.5 |  |  |  | 34.5 | 33.3 | 34.5 | 28.7 | 29.9 | 28.6 | 28.2 | top |  |
| 25 | Tattered Leather Hood (18698) | 22.9 |  |  |  | 22.9 | 34.4 | 22.9 | 18.4 | 19.4 | 18.1 | 18.4 | top |  |
| 26 | Savage Gladiator Helm (11729) | 31.3 |  |  | 2.4 | 33.6 | 32.1 | 33.6 | 28.1 | 29.2 | 27.1 | 27.6 | top, guide |  |
| 27 | Crown of The Five Thunders (227013) | 31.4 |  |  | 1.9 | 33.3 | 31.2 | 33.3 | 27.0 | 27.9 | 26.7 | 27.9 | set partner |  |
| 35 | Spiritcaller Helmet (280951) | 30.1 |  |  | 0.5 | 30.6 | 29.8 | 30.6 | 24.4 | 25.4 | 22.6 | 25.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 36 | Shadowcraft Cap (16707) | 28.2 |  |  | 2.2 | 30.4 | 28.6 | 30.4 | 26.6 | 26.9 | 27.0 | 25.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Coif of Elements (16667) | 26.8 |  |  | 2.4 | 29.1 | 28.9 | 29.1 | 24.5 | 25.2 | 23.1 | 24.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Defias Enforcer's Mask (287019) | 26.2 |  |  |  | 26.2 | 22.9 | 26.2 | 20.2 | 22.0 | 20.6 | 22.2 | unvalued: set not in the sim |  |
| 81 | Dreadmist Mask (16698) | 19.0 |  |  | 2.4 | 21.4 | 21.6 | 21.4 | 17.9 | 18.4 | 17.9 | 18.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Wildheart Cowl (16720) | 17.6 |  |  | 3.5 | 21.1 | 21.1 | 21.1 | 18.0 | 18.4 | 17.6 | 18.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Magister's Crown (16686) | 17.6 |  |  | 2.4 | 19.9 | 20.2 | 19.9 | 17.0 | 17.3 | 17.1 | 17.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Devout Crown (16693) | 16.8 |  |  | 2.4 | 19.1 | 19.2 | 19.1 | 15.9 | 16.4 | 15.9 | 16.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 184 | Twilight Cultist Cowl (20408) | 2.0 |  |  |  | 2.0 | 1.9 | 2.0 | 1.6 | 1.8 | 1.2 | 1.6 | unvalued: set not in the sim |  |
| 185 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (34 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 12.7 |  |  |  | 12.7 | 32.1 | 12.7 | 11.2 | 11.2 | 11.8 | 10.7 | top |  |
| 2 | Locket of Forbidden Love (279498) | 28.6 |  |  |  | 28.6 | 22.2 | 28.6 | 22.9 | 23.9 | 26.9 | 24.5 | top | yes |
| 3 | Onyxia Tooth Pendant (18404) | 14.2 |  |  |  | 14.2 | 24.9 | 14.2 | 11.8 | 11.9 | 13.6 | 11.9 | top |  |
| 4 | Skywarden Pendant (278298) | 13.8 |  |  |  | 13.8 | 24.8 | 13.8 | 12.3 | 12.1 | 13.8 | 11.7 | top |  |
| 5 | Gorget of Remorse (278475) | 20.7 |  |  |  | 20.7 | 23.9 | 20.7 | 16.1 | 17.7 | 17.6 | 17.8 | top |  |
| 6 | Horn of Ve'han (275736) | 7.5 |  |  |  | 7.5 | 23.6 | 7.5 | 7.2 | 6.3 | 8.1 | 6.2 | top |  |
| 7 | King's Covenant (278495) | 7.5 |  |  |  | 7.5 | 22.1 | 7.5 | 7.2 | 7.0 | 7.4 | 7.3 | top |  |
| 8 | Star of Mystaria (12103) | 5.4 |  |  |  | 5.4 | 22.1 | 5.4 | 4.2 | 4.3 | 4.2 | 4.5 | top |  |
| 9 | Great Bear's Mark (278323) | 22.0 |  |  |  | 22.0 | 18.6 | 22.0 | 18.6 | 18.8 | 20.9 | 18.9 | top, current |  |
| 10 | Oath of Elune (278538) | 18.2 |  |  |  | 18.2 | 16.4 | 18.2 | 20.0 | 15.1 | 20.9 | 16.7 | top |  |
| 11 | Nacreous Shell Necklace (22403) | 7.6 |  |  |  | 7.6 | 20.6 | 7.6 | 6.2 | 6.5 | 6.4 | 6.7 | top |  |
| 12 | Beads of Ogre Might (22150) | 6.3 |  |  |  | 6.3 | 19.4 | 6.3 | 5.2 | 5.5 | 5.2 | 5.5 | top |  |
| 13 | Everstaring Abomination Eye (284097) | 6.6 |  |  |  | 6.6 | 19.4 | 6.6 | 4.7 | 5.2 | 4.6 | 5.2 | top |  |
| 14 | Amulet of the Darkmoon (19491) | 18.9 |  |  |  | 18.9 | 17.6 | 18.9 | 17.4 | 17.2 | 18.7 | 16.1 | top, guide |  |
| 15 | Talisman of Evasion (13177) | 12.3 |  |  |  | 12.3 | 9.8 | 12.3 | 17.1 | 10.8 | 18.8 | 12.4 | top, guide |  |
| 16 | Shockseed Amulet (278546) | 18.0 |  |  |  | 18.0 | 17.1 | 18.0 | 14.2 | 14.3 | 16.0 | 15.8 | top |  |
| 17 | Pendant of Celerity (22340) | 6.0 |  |  |  | 6.0 | 17.9 | 6.0 | 6.0 | 5.6 | 6.7 | 5.2 | top |  |
| 18 | Sentimental Locket (276740) | 3.3 |  |  |  | 3.3 | 16.6 | 3.3 | 4.0 | 3.1 | 3.5 | 3.1 | top |  |
| 19 | Eskhandar's Collar (18205) | 14.7 |  |  | 1.9 | 16.6 | 15.2 | 16.6 | 13.4 | 14.0 | 14.8 | 14.3 | top |  |
| 20 | Evil Eye Pendant (18381) | 12.2 |  |  |  | 12.2 | 10.5 | 12.2 | 14.0 | 11.6 | 16.3 | 10.9 | top, guide |  |
| 21 | Whisperchain Amulet (278453) | 16.1 |  |  |  | 16.1 | 15.0 | 16.1 | 13.7 | 13.2 | 14.4 | 13.8 | top |  |
| 22 | Riptide Pendant (278933) | 15.4 |  |  |  | 15.4 | 14.2 | 15.4 | 12.4 | 13.0 | 14.0 | 12.8 | top |  |
| 23 | Verek's Collar (11755) | 11.2 |  |  |  | 11.2 | 9.6 | 11.2 | 14.1 | 9.2 | 14.8 | 11.0 | top, guide |  |
| 24 | Artifact Seeker's Pendant (277202) | 14.1 |  |  |  | 14.1 | 13.6 | 14.1 | 12.1 | 12.4 | 12.6 | 11.7 | top |  |
| 25 | Prismatic Pendant of Eluding (12048, suffix 1772) | 10.1 |  |  |  | 10.1 | 7.9 | 10.1 | 13.3 | 8.7 | 14.0 | 10.3 | top |  |
| 25 | Prismatic Pendant of the Monkey (12048, suffix 612) | 11.6 |  |  |  | 11.6 | 10.7 | 11.6 | 10.2 | 10.2 | 10.8 | 9.7 | top |  |
| 26 | Scout's Medallion (19534) | 13.9 |  |  |  | 13.9 | 12.8 | 13.9 | 12.6 | 12.5 | 13.4 | 11.8 | top |  |
| 27 | Jungle Necklace of Eluding (12046, suffix 1769) | 9.4 |  |  |  | 9.4 | 7.3 | 9.4 | 12.8 | 8.1 | 13.3 | 9.8 | top |  |
| 28 | Lady Maye's Pendant (14558) | 12.3 |  |  |  | 12.3 | 12.7 | 12.3 | 10.2 | 10.6 | 10.6 | 11.0 | top |  |
| 29 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 8.8 |  |  |  | 8.8 | 6.8 | 8.8 | 12.2 | 7.5 | 12.7 | 9.2 | top |  |
| 30 | Swamp Pendant of Eluding (12045, suffix 1767) | 8.8 |  |  |  | 8.8 | 6.8 | 8.8 | 12.2 | 7.5 | 12.7 | 9.2 | top |  |
| 31 | Seed of Unreason (278271) | 12.6 |  |  |  | 12.6 | 11.4 | 12.6 | 10.8 | 10.8 | 12.6 | 11.4 | top |  |
| 33 | Woven Ivy Necklace (19159) | 11.9 |  |  |  | 11.9 | 11.3 | 11.9 | 10.4 | 10.6 | 11.1 | 10.0 | top |  |
| 90 | Lei of Lilies (1315) | 5.2 |  |  |  | 5.2 | 5.0 | 5.2 | 3.6 | 4.0 | 3.6 | 4.0 | unvalued: unmodelled use |  |

## shoulder (43 of 1637 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spaulders of the King's Hunt (278410) | 33.8 |  |  |  | 33.8 | 45.5 | 33.8 | 29.1 | 29.4 | 28.3 | 28.0 | top |  |
| 2 | Pauldrons of the Hollow God (278431) | 25.4 |  |  |  | 25.4 | 44.2 | 25.4 | 21.1 | 21.7 | 19.4 | 21.5 | top |  |
| 3 | Spiritcaller Spaulders (280956) | 39.5 |  |  | 2.9 | 42.4 | 38.6 | 42.4 | 34.8 | 36.6 | 34.5 | 36.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 4 | Auroral Epaulets (278607) | 13.2 |  |  |  | 13.2 | 40.2 | 13.2 | 11.8 | 11.8 | 11.2 | 11.8 | top |  |
| 5 | Darkspear Epaulets (272106) | 38.4 |  |  |  | 38.4 | 33.9 | 38.4 | 33.5 | 33.4 | 34.5 | 31.8 | top, guide |  |
| 6 | Deepburn Mantle (278946) | 20.1 |  |  |  | 20.1 | 38.0 | 20.1 | 16.4 | 16.9 | 17.4 | 17.2 | top |  |
| 7 | Defiler's Chain Pauldrons (20158) | 35.6 |  |  | 2.1 | 37.8 | 35.5 | 37.8 | 32.8 | 33.0 | 32.2 | 31.8 | top, current |  |
| 8 | Pauldrons of The Five Thunders (227003) | 22.2 |  |  | 1.9 | 24.2 | 36.6 | 24.2 | 20.3 | 20.9 | 18.6 | 20.6 | top |  |
| 9 | Skyhowl Spaulder (278959) | 22.7 |  |  |  | 22.7 | 36.1 | 22.7 | 19.5 | 18.9 | 18.4 | 20.4 | top |  |
| 10 | Dreamless Sky Epaulets (278441) | 17.8 |  |  |  | 17.8 | 36.0 | 17.8 | 15.0 | 15.3 | 14.8 | 15.7 | top |  |
| 11 | Skullforged Pauldrons (278925) | 35.1 |  |  |  | 35.1 | 32.6 | 35.1 | 30.8 | 30.8 | 30.2 | 29.4 | top |  |
| 12 | Spaulders of Lost Paths (278421) | 23.9 |  |  |  | 23.9 | 34.8 | 23.9 | 20.7 | 20.9 | 20.9 | 19.8 | top |  |
| 13 | Defiler's Mail Pauldrons (20203) | 32.5 |  |  | 2.1 | 34.6 | 33.3 | 34.6 | 29.4 | 30.1 | 28.4 | 29.0 | top |  |
| 14 | Twin Fang Mantle (278660) | 29.1 |  |  |  | 29.1 | 34.5 | 29.1 | 25.4 | 25.8 | 25.6 | 24.4 | top |  |
| 15 | Spiritcaller Mantle (280962) | 33.6 |  |  | 0.8 | 34.4 | 32.3 | 34.4 | 27.8 | 28.8 | 27.4 | 28.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Savage Gladiator Shoulders (277117) | 19.2 |  |  | 2.4 | 21.6 | 33.9 | 21.6 | 17.6 | 18.6 | 15.9 | 17.6 | top |  |
| 17 | Defiler's Leather Shoulders (20194) | 31.2 |  |  | 2.1 | 33.4 | 31.6 | 33.4 | 29.3 | 29.7 | 28.8 | 28.3 | top |  |
| 18 | Darkspear Pauldrons (272105) | 33.0 |  |  |  | 33.0 | 28.9 | 33.0 | 29.1 | 28.9 | 31.2 | 27.7 | top |  |
| 19 | Spaulders of The Five Thunders (227019) | 30.6 |  |  | 1.9 | 32.5 | 29.1 | 32.5 | 26.5 | 28.0 | 26.2 | 27.9 | top |  |
| 20 | Defiler's Lizardhide Shoulders (20175) | 30.8 |  |  | 1.3 | 32.0 | 30.8 | 32.0 | 27.6 | 28.1 | 26.9 | 27.2 | top |  |
| 21 | Mantle of the Greatstag (278212) | 31.6 |  |  |  | 31.6 | 29.6 | 31.6 | 29.8 | 27.6 | 31.5 | 26.3 | top |  |
| 22 | Truestrike Shoulders (12927) | 12.1 |  |  |  | 12.1 | 31.1 | 12.1 | 9.8 | 10.3 | 8.9 | 10.0 | top |  |
| 23 | Spiritcaller Spaulders (273934) | 27.9 |  |  | 2.9 | 30.8 | 30.6 | 30.8 | 25.7 | 26.8 | 24.2 | 25.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 24 | Spiritcaller Mantle (276540) | 29.4 |  |  | 0.8 | 30.2 | 28.1 | 30.2 | 24.3 | 25.2 | 24.2 | 25.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 26 | Beaststalker's Mantle (16679) | 25.7 |  |  | 2.2 | 27.9 | 26.4 | 27.9 | 23.6 | 24.2 | 22.6 | 23.2 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Bone Golem Shoulders (18686) | 27.9 |  |  |  | 27.9 | 25.8 | 27.9 | 24.6 | 24.6 | 24.2 | 23.4 | top, guide |  |
| 28 | Stratholme Militia Shoulderguard (18742) | 27.9 |  |  |  | 27.9 | 25.5 | 27.9 | 24.9 | 24.7 | 24.6 | 23.2 | top |  |
| 29 | Gravesilk Mantle (278942) | 27.6 |  |  |  | 27.6 | 26.9 | 27.6 | 21.9 | 23.0 | 20.1 | 22.6 | top |  |
| 30 | Mantle of Malignant Ascension (279482) | 27.4 |  |  |  | 27.4 | 26.1 | 27.4 | 22.7 | 23.2 | 23.4 | 23.7 | top |  |
| 32 | Spiritcaller Epaulets (280944) | 26.3 |  |  | 0.5 | 26.9 | 26.1 | 26.9 | 21.6 | 22.5 | 19.9 | 22.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Darkspear Shoulderguards (272958) | 26.8 |  |  |  | 26.8 | 26.5 | 26.8 | 22.1 | 22.8 | 20.6 | 22.7 | top |  |
| 35 | Demondash Spaulders (18320) | 26.1 |  |  |  | 26.1 | 24.5 | 26.1 | 22.5 | 22.9 | 21.7 | 21.4 | top |  |
| 39 | Pauldrons of Elements (16669) | 22.4 |  |  | 2.4 | 24.8 | 24.6 | 24.8 | 20.2 | 20.7 | 19.0 | 20.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Shadowcraft Spaulders (16708) | 21.8 |  |  | 2.2 | 24.0 | 24.4 | 24.0 | 22.0 | 21.8 | 22.6 | 20.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Spiritcaller Epaulets (273938) | 22.8 |  |  | 0.5 | 23.4 | 22.8 | 23.4 | 18.8 | 19.6 | 17.2 | 19.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 54 | Mantle of The Five Thunders (227011) | 20.4 |  |  | 1.9 | 22.4 | 21.8 | 22.4 | 18.4 | 19.1 | 16.7 | 18.7 | set partner |  |
| 59 | Stormshroud Shoulders (15058) | 20.9 |  |  | 0.8 | 21.8 | 18.4 | 21.8 | 21.1 | 17.4 | 21.8 | 19.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 79 | Wildheart Spaulders (16718) | 14.9 |  |  | 3.5 | 18.5 | 18.4 | 18.5 | 15.8 | 16.1 | 15.2 | 16.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Dreadmist Mantle (16701) | 15.4 |  |  | 2.4 | 17.9 | 17.9 | 17.9 | 14.9 | 15.4 | 14.7 | 15.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Defias Enforcer's Shoulderpads (276741) | 16.6 |  |  |  | 16.6 | 15.8 | 16.6 | 13.2 | 14.0 | 13.2 | 13.8 | unvalued: set not in the sim |  |
| 107 | Magister's Mantle (16689) | 12.6 |  |  | 2.4 | 14.9 | 15.1 | 14.9 | 12.9 | 13.1 | 12.9 | 13.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Devout Mantle (16695) | 10.5 |  |  | 2.4 | 12.8 | 12.9 | 12.8 | 11.2 | 11.2 | 11.2 | 11.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Twilight Cultist Mantle (20406) | 1.9 |  |  |  | 1.9 | 1.8 | 1.9 | 1.6 | 1.6 | 1.1 | 1.4 | unvalued: set not in the sim |  |

## back (29 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 17.4 |  |  |  | 17.4 | 32.5 | 17.4 | 15.7 | 15.6 | 16.4 | 14.7 | top |  |
| 2 | Cloak of the Unerring (278412) | 16.1 |  |  |  | 16.1 | 28.4 | 16.1 | 13.8 | 14.3 | 14.1 | 13.3 | top |  |
| 3 | Regent's Veil (278550) | 16.0 |  |  |  | 16.0 | 28.4 | 16.0 | 13.6 | 13.4 | 13.8 | 12.9 | top |  |
| 4 | Astral Veil (278539) | 13.5 |  |  |  | 13.5 | 27.9 | 13.5 | 11.3 | 11.7 | 11.2 | 11.8 | top |  |
| 5 | Eskhandar's Pelt (18204) | 14.6 |  |  | 1.9 | 16.5 | 27.8 | 16.5 | 13.3 | 13.9 | 14.4 | 14.1 | top |  |
| 6 | Decayer's Drape (278270) | 12.7 |  |  |  | 12.7 | 26.4 | 12.7 | 10.3 | 9.9 | 10.7 | 11.7 | top |  |
| 7 | Cloak of the Verdant Conclave (278446) | 26.4 |  |  |  | 26.4 | 20.7 | 26.4 | 22.6 | 22.5 | 25.7 | 22.9 | top, current | yes |
| 8 | Stalwart Cloak (272415) | 11.2 |  |  |  | 11.2 | 23.6 | 11.2 | 8.4 | 9.2 | 7.5 | 8.8 | top |  |
| 9 | Shifting Cloak (18511) | 20.4 |  |  |  | 20.4 | 17.4 | 20.4 | 22.3 | 17.7 | 23.1 | 18.9 | top, guide |  |
| 10 | Howler's Furs (272414) | 8.8 |  |  |  | 8.8 | 21.8 | 8.8 | 7.2 | 7.7 | 7.0 | 7.6 | top |  |
| 11 | Arcanoweave Cloak (272411) | 7.1 |  |  |  | 7.1 | 20.1 | 7.1 | 6.5 | 6.4 | 6.4 | 6.6 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 19.9 |  |  |  | 19.9 | 19.1 | 19.9 | 17.4 | 17.6 | 18.1 | 16.9 | top |  |
| 13 | Drape of the Black Thorn (278215) | 18.0 |  |  |  | 18.0 | 16.6 | 18.0 | 14.2 | 14.9 | 15.3 | 15.2 | top |  |
| 14 | Phantom Commander Cloak (278259) | 16.6 |  |  |  | 16.6 | 14.7 | 16.6 | 16.3 | 15.5 | 17.4 | 14.5 | top |  |
| 15 | Stoneskin Gargoyle Cape (13397) | 16.7 |  |  |  | 16.7 | 15.9 | 16.7 | 14.1 | 14.5 | 13.9 | 13.7 | top, guide |  |
| 16 | Sapphiron Drape (17078) | 16.6 |  |  |  | 16.6 | 15.8 | 16.6 | 13.6 | 13.7 | 14.1 | 14.2 | top |  |
| 17 | Cloak of Wild Majesty (280205) | 15.9 |  |  |  | 15.9 | 16.2 | 15.9 | 12.8 | 14.6 | 13.3 | 13.9 | top |  |
| 18 | Cloak of the Tidemistress (276737) | 9.8 |  |  |  | 9.8 | 15.8 | 9.8 | 7.2 | 8.0 | 6.5 | 7.6 | top |  |
| 19 | Fel Cape (279269) | 15.8 |  |  |  | 15.8 | 14.1 | 15.8 | 11.8 | 12.6 | 12.8 | 12.7 | top |  |
| 20 | Pale Moon Cloak (18734) | 11.4 |  |  |  | 11.4 | 15.8 | 11.4 | 10.2 | 9.8 | 9.4 | 9.6 | top |  |
| 21 | Shadow Prowler's Cloak (22269) | 15.5 |  |  |  | 15.5 | 14.1 | 15.5 | 14.0 | 13.9 | 14.7 | 13.1 | top |  |
| 22 | Predator's Shroud (287044) | 15.1 |  |  |  | 15.1 | 14.3 | 15.1 | 12.8 | 13.2 | 13.1 | 12.6 | top |  |
| 23 | Chromatic Cloak (18509) | 14.7 |  |  |  | 14.7 | 13.4 | 14.7 | 12.6 | 11.9 | 13.0 | 12.4 | top |  |
| 25 | The Emperor's New Cape (11930) | 14.2 |  |  |  | 14.2 | 13.4 | 14.2 | 11.7 | 12.2 | 11.8 | 11.6 | top, guide |  |
| 26 | Deathguard's Cloak (20068) | 14.1 |  |  |  | 14.1 | 13.9 | 14.1 | 12.2 | 12.5 | 12.2 | 12.2 | top |  |
| 27 | Cloak of Earth and Sky (279270) | 13.2 |  |  |  | 13.2 | 13.2 | 13.2 | 10.3 | 10.9 | 10.0 | 11.0 | top |  |
| 28 | Cape of the Black Baron (13340) | 12.7 |  |  |  | 12.7 | 11.6 | 12.7 | 12.4 | 11.9 | 13.2 | 11.3 | top |  |
| 29 | Blisterbane Wrap (12552) | 12.7 |  |  |  | 12.7 | 11.7 | 12.7 | 12.6 | 11.6 | 12.9 | 11.1 | top |  |
| 31 | Redoubt Cloak (18495) | 12.4 |  |  |  | 12.4 | 11.7 | 12.4 | 11.7 | 10.4 | 12.6 | 10.2 | top, guide |  |

## chest (38 of 2523 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 38.7 |  |  |  | 38.7 | 57.2 | 38.7 | 35.1 | 34.9 | 37.6 | 33.5 | top |  |
| 2 | Cuirass of the Broken Oath (278275) | 55.0 |  |  |  | 55.0 | 49.5 | 55.0 | 46.7 | 47.1 | 47.9 | 45.7 | top, current | yes |
| 3 | Ritualforged Breastplate (280210) | 39.9 |  |  |  | 39.9 | 52.5 | 39.9 | 33.2 | 34.5 | 30.7 | 33.2 | top |  |
| 4 | Wildfang Chainmail (278544) | 41.7 |  |  |  | 41.7 | 51.6 | 41.7 | 36.0 | 36.2 | 35.0 | 34.7 | top |  |
| 5 | Blightbark Hauberk (278251) | 31.4 |  |  |  | 31.4 | 51.4 | 31.4 | 25.8 | 26.8 | 23.4 | 26.2 | top |  |
| 6 | Tunic of the Restless (278449) | 37.1 |  |  |  | 37.1 | 51.0 | 37.1 | 33.9 | 32.9 | 33.8 | 31.2 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 39.6 |  |  |  | 39.6 | 48.6 | 39.6 | 34.1 | 34.5 | 36.2 | 33.0 | top |  |
| 8 | Spiritcaller Armor (280955) | 45.6 |  |  | 2.9 | 48.5 | 46.6 | 48.5 | 40.3 | 41.7 | 39.5 | 40.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Breastplate of Bloodthirst (12757) | 37.9 |  |  |  | 37.9 | 48.2 | 37.9 | 33.8 | 33.9 | 34.5 | 31.6 | top |  |
| 10 | Onyxia Scale Breastplate (15141) | 48.0 |  |  |  | 48.0 | 44.2 | 48.0 | 40.5 | 41.2 | 39.8 | 39.5 | top |  |
| 11 | Furbolg Rib Protector (280084) | 30.6 |  |  |  | 30.6 | 47.2 | 30.6 | 26.4 | 26.7 | 25.4 | 24.9 | top, guide |  |
| 12 | Savage Gladiator Chain (11726) | 42.6 |  |  | 2.4 | 45.0 | 40.9 | 45.0 | 38.0 | 38.8 | 38.6 | 37.3 | top, guide |  |
| 13 | Robe of Withered Boughs (278236) | 18.6 |  |  |  | 18.6 | 44.5 | 18.6 | 15.8 | 16.1 | 15.4 | 16.4 | top |  |
| 14 | Spiritcaller Embrace (280961) | 42.6 |  |  | 0.8 | 43.4 | 41.1 | 43.4 | 35.1 | 36.4 | 34.1 | 36.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Dawn Armor (252483) | 34.1 |  |  |  | 34.1 | 42.0 | 34.1 | 31.8 | 30.7 | 34.4 | 29.1 | top |  |
| 16 | Chain of The Five Thunders (227024) | 39.8 |  |  | 1.9 | 41.7 | 40.0 | 41.7 | 34.6 | 35.8 | 34.0 | 35.1 | top |  |
| 17 | Breastplate of the Drowned Moon (278931) | 41.3 |  |  |  | 41.3 | 38.5 | 41.3 | 33.9 | 34.7 | 33.7 | 34.9 | top |  |
| 18 | Chain of the Dark Elder (278314) | 41.2 |  |  |  | 41.2 | 39.8 | 41.2 | 37.6 | 37.5 | 36.9 | 35.4 | top |  |
| 19 | Ogre Forged Hauberk (18530) | 40.6 |  |  |  | 40.6 | 36.7 | 40.6 | 34.8 | 35.1 | 35.3 | 33.6 | top, guide |  |
| 20 | Beaststalker's Tunic (16674) | 38.1 |  |  | 2.2 | 40.4 | 38.0 | 40.4 | 35.3 | 35.6 | 34.5 | 33.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dreambound Husk (278429) | 39.5 |  |  |  | 39.5 | 37.6 | 39.5 | 37.8 | 35.4 | 39.6 | 33.2 | top |  |
| 22 | Shadowcraft Tunic (16721) | 27.9 |  |  | 2.2 | 30.1 | 37.8 | 30.1 | 27.2 | 26.9 | 27.6 | 25.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Scales of the Devourer (282027) | 36.7 |  |  |  | 36.7 | 35.2 | 36.7 | 31.6 | 32.4 | 30.3 | 30.4 | top |  |
| 26 | Spiritcaller Breastplate (280950) | 35.5 |  |  | 0.5 | 36.0 | 35.0 | 36.0 | 28.9 | 30.1 | 26.4 | 29.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Tunic of The Five Thunders (227016) | 33.8 |  |  | 1.9 | 35.6 | 33.4 | 35.6 | 28.9 | 29.9 | 28.1 | 29.8 | top |  |
| 28 | Vest of The Five Thunders (227004) | 33.3 |  |  | 1.9 | 35.2 | 35.5 | 35.2 | 29.1 | 29.1 | 27.7 | 30.7 | top |  |
| 29 | Breastplate of the Chosen (13090) | 34.8 |  |  |  | 34.8 | 33.1 | 34.8 | 29.9 | 30.4 | 28.8 | 28.8 | top |  |
| 31 | Bloodmail Hauberk (14611) | 30.8 |  |  | 2.9 | 33.6 | 31.5 | 33.6 | 31.8 | 28.4 | 29.9 | 29.6 | top |  |
| 33 | Vest of Elements (16666) | 30.4 |  |  | 2.4 | 32.7 | 32.6 | 32.7 | 27.4 | 27.9 | 25.7 | 28.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Timbermaw Tunic (252484) | 31.2 |  |  |  | 31.2 | 28.6 | 31.2 | 28.5 | 28.2 | 30.2 | 26.6 | top |  |
| 55 | Defias Enforcer's Chest (287020) | 27.3 |  |  |  | 27.3 | 25.4 | 27.3 | 24.7 | 24.6 | 25.2 | 22.9 | unvalued: set not in the sim |  |
| 77 | Stormshroud Armor (15056) | 22.1 |  |  | 0.8 | 23.0 | 18.0 | 23.0 | 22.5 | 18.4 | 24.4 | 20.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 90 | Dreadmist Robe (16700) | 20.6 |  |  | 2.4 | 22.9 | 23.3 | 22.9 | 18.4 | 18.7 | 18.4 | 20.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Wildheart Vest (16706) | 18.6 |  |  | 3.5 | 22.1 | 21.8 | 22.1 | 18.4 | 18.9 | 17.6 | 19.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Magister's Robes (16688) | 17.4 |  |  | 2.4 | 19.8 | 19.9 | 19.8 | 16.9 | 17.1 | 16.9 | 17.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Devout Robe (16690) | 17.3 |  |  | 2.4 | 19.7 | 19.8 | 19.7 | 16.4 | 16.9 | 16.2 | 17.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Dragonscale Breastplate (8367) | 18.8 |  |  |  | 18.8 | 17.8 | 18.8 | 16.0 | 14.9 | 13.1 | 14.8 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 2.5 |  |  |  | 2.5 | 2.4 | 2.5 | 2.0 | 2.1 | 1.6 | 1.9 | unvalued: set not in the sim |  |

## wrist (35 of 1495 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Kindred Bands (278499) | 27.0 |  |  |  | 27.0 | 37.8 | 27.0 | 23.7 | 23.7 | 23.7 | 22.6 | top, current | yes |
| 2 | Nightwarden Bindings (278977) | 19.4 |  |  |  | 19.4 | 36.9 | 19.4 | 17.5 | 17.4 | 18.0 | 16.2 | top |  |
| 3 | Stillwind's Bindings (278502) | 17.6 |  |  |  | 17.6 | 28.9 | 17.6 | 15.5 | 15.6 | 15.8 | 14.7 | top |  |
| 4 | Astral Bindings (278300) | 25.0 |  |  |  | 25.0 | 21.6 | 25.0 | 21.2 | 21.2 | 22.9 | 21.1 | top |  |
| 5 | Slashclaw Bracers (13211) | 12.8 |  |  |  | 12.8 | 24.6 | 12.8 | 10.8 | 11.1 | 10.2 | 10.4 | top, guide |  |
| 6 | Dreamsap Wristguards (278542) | 11.8 |  |  |  | 11.8 | 24.6 | 11.8 | 9.8 | 10.1 | 9.4 | 10.2 | top |  |
| 7 | Blackmist Armguards (12966) | 11.6 |  |  |  | 11.6 | 24.4 | 11.6 | 9.8 | 9.7 | 8.8 | 9.4 | top |  |
| 8 | Time-Forgotten Bindings (287041) | 11.7 |  |  |  | 11.7 | 24.1 | 11.7 | 8.8 | 9.6 | 7.7 | 9.1 | top |  |
| 9 | Vambraces of Echoing Stone (279494) | 23.8 |  |  |  | 23.8 | 22.2 | 23.8 | 19.6 | 20.1 | 19.9 | 20.2 | top |  |
| 10 | Moonwake Bands (278210) | 9.9 |  |  |  | 9.9 | 22.8 | 9.9 | 8.1 | 8.4 | 7.8 | 8.4 | top |  |
| 11 | Bracers of Unending Watch (278978) | 21.7 |  |  |  | 21.7 | 21.7 | 21.7 | 17.4 | 19.8 | 17.1 | 18.4 | top |  |
| 12 | Snowdrift Bindings (278321) | 21.6 |  |  |  | 21.6 | 20.5 | 21.6 | 17.3 | 17.9 | 17.1 | 18.1 | top |  |
| 13 | Bracers of Natural Order (278458) | 21.4 |  |  |  | 21.4 | 21.4 | 21.4 | 17.9 | 18.6 | 16.9 | 17.9 | top |  |
| 14 | Bracers of Elsewhere (278943) | 20.8 |  |  |  | 20.8 | 21.4 | 20.8 | 16.9 | 16.7 | 16.4 | 18.3 | top |  |
| 15 | Sky-Shorn Bracers (278473) | 21.4 |  |  |  | 21.4 | 19.8 | 21.4 | 19.1 | 18.9 | 18.9 | 18.1 | top |  |
| 16 | Forest Stalker's Bracers (19587) | 20.9 |  |  |  | 20.9 | 19.4 | 20.9 | 19.2 | 19.1 | 19.9 | 17.7 | top |  |
| 17 | Black Court Bindings (279047) | 7.9 |  |  |  | 7.9 | 20.8 | 7.9 | 5.8 | 6.4 | 5.5 | 6.3 | top |  |
| 18 | Beaststalker's Bindings (16681) | 17.8 |  |  | 2.2 | 20.1 | 18.4 | 20.1 | 18.0 | 18.0 | 17.9 | 16.9 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Tranquil Wristguards (279256) | 19.6 |  |  |  | 19.6 | 19.6 | 19.6 | 16.1 | 16.9 | 15.2 | 16.1 | top, guide |  |
| 20 | Bands of The Five Thunders (227017) | 17.1 |  |  | 1.9 | 19.1 | 19.1 | 19.1 | 16.1 | 16.8 | 15.3 | 16.2 | top |  |
| 21 | Bands of the Abyss (278435) | 18.9 |  |  |  | 18.9 | 17.5 | 18.9 | 17.2 | 17.1 | 17.8 | 16.2 | top |  |
| 22 | Bindings of The Five Thunders (227001) | 16.2 |  |  | 1.9 | 18.1 | 18.4 | 18.1 | 15.1 | 15.1 | 14.6 | 16.1 | top |  |
| 23 | Forest Stalker's Bracers (19589) | 18.4 |  |  |  | 18.4 | 17.0 | 18.4 | 16.9 | 16.7 | 17.6 | 15.6 | top |  |
| 24 | Stormroot Bindings (278213) | 17.8 |  |  |  | 17.8 | 17.6 | 17.8 | 14.8 | 15.2 | 13.9 | 15.1 | top |  |
| 25 | Bindings of Elements (16671) | 11.7 |  |  | 2.4 | 14.0 | 17.6 | 14.0 | 11.8 | 12.1 | 10.9 | 12.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Rubicund Armguards (11679) | 17.3 |  |  |  | 17.3 | 16.2 | 17.3 | 14.3 | 14.8 | 13.8 | 14.1 | top, guide |  |
| 27 | Shadowcraft Bracers (16710) | 14.8 |  |  | 2.2 | 17.0 | 15.6 | 17.0 | 15.6 | 15.4 | 16.1 | 14.7 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Bracers of the Unmade King (280208) | 16.2 |  |  |  | 16.2 | 16.9 | 16.2 | 13.1 | 13.2 | 13.3 | 14.4 | top |  |
| 40 | Blackmaw Bindings (287030) | 15.6 |  |  |  | 15.6 | 14.2 | 15.6 | 14.6 | 14.2 | 14.6 | 13.4 | top |  |
| 41 | Satyrhide Armbands (270125) | 15.5 |  |  |  | 15.5 | 14.1 | 15.5 | 14.3 | 13.9 | 14.4 | 13.2 | top |  |
| 42 | Bracers of The Five Thunders (227009) | 13.2 |  |  | 1.9 | 15.2 | 14.9 | 15.2 | 12.6 | 13.1 | 11.7 | 12.9 | set partner |  |
| 72 | Dreadmist Bracers (16703) | 10.2 |  |  | 2.4 | 12.6 | 12.6 | 12.6 | 10.5 | 10.8 | 10.4 | 11.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Wildheart Bracers (16714) | 8.1 |  |  | 3.5 | 11.7 | 11.8 | 11.7 | 10.7 | 10.7 | 10.6 | 10.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Magister's Bindings (16683) | 8.9 |  |  | 2.4 | 11.3 | 11.7 | 11.3 | 9.5 | 9.4 | 9.8 | 10.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Bracers (16697) | 7.7 |  |  | 2.4 | 10.1 | 10.1 | 10.1 | 8.6 | 8.8 | 8.4 | 8.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (43 of 1765 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 20.9 |  |  |  | 20.9 | 45.5 | 20.9 | 17.1 | 19.1 | 17.1 | 18.2 | top |  |
| 2 | Legionmaster's Handgrips (278988) | 29.4 |  |  |  | 29.4 | 43.5 | 29.4 | 23.7 | 23.9 | 23.8 | 25.1 | top |  |
| 3 | Spiritcaller Grips (280952) | 27.2 |  |  | 2.9 | 30.1 | 42.9 | 30.1 | 25.6 | 26.5 | 24.3 | 25.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 4 | Thunderwake Handguards (278510) | 24.6 |  |  |  | 24.6 | 42.2 | 24.6 | 19.9 | 20.9 | 18.4 | 20.5 | top |  |
| 5 | Talons of the Iron Raven (279503) | 42.0 |  |  |  | 42.0 | 34.4 | 42.0 | 36.6 | 36.6 | 40.4 | 36.4 | top | yes |
| 6 | Gloves of Bitter Service (278464) | 28.4 |  |  |  | 28.4 | 39.1 | 28.4 | 25.9 | 24.6 | 28.0 | 24.1 | top |  |
| 7 | Voone's Vice Grips (13963) | 20.2 |  |  |  | 20.2 | 38.0 | 20.2 | 16.6 | 17.2 | 15.7 | 16.2 | top, guide |  |
| 8 | Spiritcaller Gloves (280958) | 24.6 |  |  | 0.8 | 25.3 | 37.6 | 25.3 | 20.6 | 21.4 | 19.2 | 21.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 9 | Skyfury Gauntlets (20133) | 23.4 |  |  |  | 23.4 | 34.2 | 23.4 | 18.6 | 19.4 | 18.4 | 19.2 | top |  |
| 10 | Starbreaker Gauntlets (278496) | 34.2 |  |  |  | 34.2 | 32.6 | 34.2 | 28.8 | 29.4 | 28.8 | 28.9 | top |  |
| 11 | Gauntlets of The Five Thunders (227006) | 19.7 |  |  | 1.9 | 21.6 | 34.1 | 21.6 | 17.9 | 18.6 | 16.8 | 18.4 | top |  |
| 12 | Longwatch Handguards (278205) | 34.0 |  |  |  | 34.0 | 29.8 | 34.0 | 30.7 | 30.0 | 32.5 | 28.9 | top |  |
| 13 | Mourning Handguards (279257) | 33.7 |  |  |  | 33.7 | 31.4 | 33.7 | 29.1 | 29.4 | 28.9 | 28.1 | top, current |  |
| 14 | Spiritcaller Gloves (276539) | 21.3 |  |  | 0.8 | 22.1 | 33.2 | 22.1 | 18.0 | 18.7 | 16.8 | 18.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Gloves of Stolen Divinity (280209) | 32.9 |  |  |  | 32.9 | 29.5 | 32.9 | 28.9 | 28.9 | 30.9 | 27.6 | top |  |
| 16 | Godhunter Grips (278390) | 27.7 |  |  |  | 27.7 | 32.6 | 27.7 | 24.6 | 24.9 | 25.1 | 23.1 | top |  |
| 17 | Raider Gloves (272099) | 30.4 |  |  |  | 30.4 | 28.2 | 30.4 | 27.6 | 27.4 | 28.4 | 25.6 | top |  |
| 18 | Storm Gauntlets (12632) | 14.7 | 2.6 |  |  | 17.2 | 29.8 | 17.2 | 14.8 | 15.2 | 13.4 | 14.8 | top |  |
| 19 | Soulwake Gauntlets (278438) | 28.8 |  |  |  | 28.8 | 26.6 | 28.8 | 22.6 | 23.6 | 22.3 | 23.5 | top |  |
| 20 | Raider Handguards (272101) | 28.4 |  |  |  | 28.4 | 27.9 | 28.4 | 23.1 | 24.1 | 21.2 | 23.6 | top |  |
| 21 | Spiritcaller Grips (273933) | 25.3 |  |  | 2.9 | 28.2 | 28.1 | 28.2 | 23.9 | 24.8 | 22.8 | 24.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 22 | Gauntlets of Deftness (22410) | 28.1 |  |  |  | 28.1 | 25.7 | 28.1 | 24.6 | 24.7 | 24.1 | 23.2 | top, guide |  |
| 24 | Desertstalkers's Gauntlets (20713) | 27.2 |  |  |  | 27.2 | 25.4 | 27.2 | 23.4 | 23.6 | 23.0 | 22.6 | top |  |
| 25 | Fists of The Five Thunders (227022) | 25.2 |  |  | 1.9 | 27.2 | 25.5 | 27.2 | 22.6 | 23.2 | 22.8 | 23.0 | top |  |
| 26 | Albinofur Grips (280026) | 23.8 |  | 3.1 |  | 26.9 | 25.4 | 26.9 | 22.9 | 23.6 | 22.1 | 22.4 | top |  |
| 27 | Gemcutter's Grips (278918) | 26.7 |  |  |  | 26.7 | 24.5 | 26.7 | 21.6 | 22.1 | 21.1 | 21.4 | top |  |
| 28 | Bloodmail Gauntlets (14615) | 23.9 |  |  | 2.9 | 26.7 | 24.9 | 26.7 | 22.1 | 22.8 | 22.3 | 22.4 | top |  |
| 29 | Gauntlets of Elements (16672) | 13.2 |  |  | 2.4 | 15.6 | 26.6 | 15.6 | 13.2 | 13.5 | 12.1 | 13.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Spiritcaller Gauntlets (280949) | 25.9 |  |  | 0.5 | 26.4 | 26.1 | 26.4 | 21.5 | 22.4 | 20.2 | 22.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Savage Gladiator Grips (11730) | 23.7 |  |  | 2.4 | 26.1 | 24.9 | 26.1 | 22.3 | 22.8 | 21.7 | 21.9 | top |  |
| 35 | Raider Gloves (272100) | 25.8 |  |  |  | 25.8 | 23.9 | 25.8 | 23.4 | 23.2 | 24.2 | 21.7 | top |  |
| 36 | Gloves of Unbound Thought (279485) | 25.8 |  |  |  | 25.8 | 24.4 | 25.8 | 21.1 | 21.6 | 22.1 | 22.1 | top |  |
| 37 | Dreadmist Wraps (16705) | 10.7 |  |  | 2.4 | 13.1 | 25.7 | 13.1 | 10.6 | 11.1 | 10.3 | 11.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Beaststalker's Gloves (16676) | 23.2 |  |  | 2.2 | 25.4 | 23.8 | 25.4 | 22.3 | 22.4 | 21.9 | 21.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Quickdraw Gloves (18377) | 23.1 |  |  |  | 23.1 | 21.1 | 23.1 | 24.1 | 20.2 | 25.4 | 20.6 | top |  |
| 44 | Scalegut Clenchers (275616) | 23.4 |  |  |  | 23.4 | 21.9 | 23.4 | 19.3 | 19.9 | 18.6 | 18.9 | guide |  |
| 47 | Spiritcaller Gauntlets (273937) | 22.4 |  |  | 0.5 | 22.9 | 22.6 | 22.9 | 18.6 | 19.4 | 17.6 | 19.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 57 | Stormshroud Gloves (21278) | 9.7 |  |  | 0.8 | 10.4 | 21.4 | 10.4 | 8.4 | 8.6 | 9.1 | 8.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 59 | Shadowcraft Gloves (16712) | 19.1 |  |  | 2.2 | 21.4 | 20.1 | 21.4 | 19.2 | 19.3 | 19.5 | 18.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Grasp of The Five Thunders (227014) | 17.1 |  |  | 1.9 | 19.1 | 18.6 | 19.1 | 15.8 | 16.2 | 14.5 | 16.1 | set partner |  |
| 129 | Magister's Gloves (16684) | 11.0 |  |  | 2.4 | 13.4 | 13.4 | 13.4 | 11.3 | 11.6 | 11.3 | 11.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 146 | Devout Gloves (16692) | 9.6 |  |  | 2.4 | 11.9 | 11.9 | 11.9 | 10.1 | 10.3 | 9.9 | 10.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Wildheart Gloves (16717) | 6.8 |  |  | 3.5 | 10.3 | 10.2 | 10.3 | 9.3 | 9.2 | 8.8 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (41 of 1611 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Lover's Guile (278965) | 27.4 |  |  |  | 27.4 | 41.0 | 27.4 | 24.4 | 24.6 | 25.0 | 22.9 | top |  |
| 2 | Warbelt of the Wildlord (279497) | 29.6 |  |  |  | 29.6 | 39.9 | 29.6 | 24.6 | 25.8 | 23.3 | 24.6 | top |  |
| 3 | Waistband of Ala'ro (278320) | 25.6 |  |  |  | 25.6 | 38.2 | 25.6 | 20.8 | 21.8 | 19.4 | 21.4 | top |  |
| 4 | Cord of Ancient Burden (278497) | 34.6 |  |  |  | 34.6 | 31.4 | 34.6 | 34.6 | 31.2 | 37.7 | 29.6 | top, current | yes |
| 5 | Moonsplitter Cord (278308) | 27.3 |  |  |  | 27.3 | 36.5 | 27.3 | 24.9 | 24.1 | 27.4 | 23.6 | top |  |
| 6 | Wildkeeper's Cord (278204) | 16.6 |  |  |  | 16.6 | 35.8 | 16.6 | 13.5 | 13.9 | 13.0 | 14.1 | top |  |
| 7 | Girdle of The Five Thunders (227018) | 19.7 |  |  | 1.9 | 21.6 | 34.4 | 21.6 | 18.2 | 18.9 | 17.1 | 18.4 | top |  |
| 8 | Belt of Endless Marches (278256) | 32.0 |  |  |  | 32.0 | 29.4 | 32.0 | 28.9 | 28.4 | 29.4 | 27.1 | top |  |
| 9 | Winterhide Cinch (278616) | 31.1 |  |  |  | 31.1 | 26.8 | 31.1 | 24.5 | 25.9 | 26.6 | 26.4 | top |  |
| 10 | Girdle of Soothing Winds (278295) | 30.4 |  |  |  | 30.4 | 28.6 | 30.4 | 24.4 | 25.3 | 24.6 | 25.5 | top |  |
| 11 | Webwoven Sash (278659) | 17.0 |  |  |  | 17.0 | 30.0 | 17.0 | 13.8 | 14.3 | 13.6 | 14.6 | top |  |
| 12 | Marksman's Girdle (22232) | 19.1 |  |  |  | 19.1 | 29.7 | 19.1 | 17.9 | 17.4 | 17.9 | 16.1 | top |  |
| 13 | Belt of Faded Steps (278416) | 28.9 |  |  |  | 28.9 | 27.3 | 28.9 | 23.5 | 24.4 | 23.8 | 23.9 | top |  |
| 14 | Starcaller Cord (279489) | 28.1 |  |  |  | 28.1 | 28.4 | 28.1 | 23.0 | 23.4 | 22.1 | 24.3 | top |  |
| 15 | Grovemender's Cinch (278392) | 28.1 |  |  |  | 28.1 | 26.3 | 28.1 | 22.9 | 23.4 | 23.0 | 23.7 | top |  |
| 16 | Blackmaw Chain Belt (280067) | 27.5 |  |  |  | 27.5 | 24.1 | 27.5 | 27.8 | 23.6 | 27.6 | 24.3 | top, guide |  |
| 17 | Bloodmail Belt (14614) | 24.6 |  |  | 2.9 | 27.6 | 26.4 | 27.6 | 24.4 | 24.6 | 24.1 | 23.4 | top |  |
| 18 | Warpwood Binding (18393) | 26.5 |  |  |  | 26.5 | 23.4 | 26.5 | 22.4 | 22.6 | 23.4 | 22.0 | top, guide |  |
| 19 | Cord of The Five Thunders (227008) | 24.1 |  |  | 1.9 | 26.1 | 24.3 | 26.1 | 21.4 | 22.1 | 21.8 | 22.2 | top |  |
| 20 | Ban'thok Sash (11662) | 11.7 |  |  |  | 11.7 | 24.6 | 11.7 | 9.6 | 9.9 | 9.5 | 10.1 | top |  |
| 21 | Defiler's Mail Girdle (20195) | 22.3 |  |  | 2.1 | 24.5 | 22.5 | 24.5 | 19.8 | 20.4 | 20.1 | 20.6 | top |  |
| 22 | Clutch of Andros (13956) | 11.6 |  |  |  | 11.6 | 24.4 | 11.6 | 9.2 | 9.6 | 9.2 | 9.8 | top |  |
| 23 | Sash of the Grand Hunt (22207) | 24.1 |  |  |  | 24.1 | 22.4 | 24.1 | 20.6 | 20.9 | 20.4 | 19.9 | top |  |
| 24 | Defiler's Chain Girdle (20150) | 21.9 |  |  | 2.1 | 24.1 | 22.3 | 24.1 | 19.9 | 20.6 | 19.9 | 20.4 | top |  |
| 25 | Vosh'gajin's Strand (13962) | 19.8 |  |  |  | 19.8 | 16.0 | 19.8 | 21.6 | 16.1 | 23.6 | 18.1 | top |  |
| 26 | Scalegut Belt (275617) | 23.4 |  |  |  | 23.4 | 21.8 | 23.4 | 19.8 | 20.2 | 19.4 | 19.1 | top, guide |  |
| 27 | Frostwolf Mail Belt (19088) | 22.8 |  |  |  | 22.8 | 21.4 | 22.8 | 19.5 | 19.8 | 19.1 | 19.0 | top, guide |  |
| 28 | Sash of The Five Thunders (227010) | 20.9 |  |  | 1.9 | 22.8 | 21.6 | 22.8 | 18.6 | 19.2 | 18.1 | 19.2 | top |  |
| 30 | Windseeker's Belt (272410) | 22.3 |  |  |  | 22.3 | 22.6 | 22.3 | 19.1 | 19.8 | 17.9 | 18.6 | top |  |
| 31 | Stormseeker's Girdle (272399) | 22.4 |  |  |  | 22.4 | 22.3 | 22.4 | 18.6 | 19.1 | 17.6 | 19.2 | top |  |
| 32 | Beaststalker's Belt (16680) | 19.8 |  |  | 2.2 | 21.9 | 20.9 | 21.9 | 19.6 | 19.6 | 19.1 | 18.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Might of the Timbermaw (19044) | 21.2 |  |  |  | 21.2 | 20.4 | 21.2 | 19.2 | 19.4 | 19.7 | 17.9 | top |  |
| 37 | Shadowcraft Belt (16713) | 18.8 |  |  | 2.2 | 21.0 | 19.8 | 21.0 | 18.9 | 18.9 | 19.2 | 17.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Defiler's Leather Girdle (20190) | 18.8 |  |  | 2.1 | 20.9 | 19.3 | 20.9 | 17.4 | 18.0 | 17.9 | 18.0 | set partner |  |
| 43 | Defiler's Lizardhide Girdle (20171) | 19.2 |  |  | 1.3 | 20.5 | 18.6 | 20.5 | 16.6 | 17.0 | 17.2 | 17.4 | set partner |  |
| 48 | Veilpiercer Girdle (280070) | 18.9 |  |  |  | 18.9 | 17.2 | 18.9 | 18.6 | 16.4 | 20.1 | 15.8 | top |  |
| 49 | Cord of Elements (16673) | 17.4 |  |  | 2.4 | 19.9 | 19.9 | 19.9 | 16.8 | 16.9 | 16.2 | 17.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Wildheart Belt (16716) | 12.9 |  |  | 3.5 | 16.4 | 16.4 | 16.4 | 14.0 | 14.3 | 13.7 | 14.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Dreadmist Belt (16702) | 12.9 |  |  | 2.4 | 15.3 | 15.6 | 15.3 | 12.9 | 13.1 | 12.9 | 13.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Magister's Belt (16685) | 12.2 |  |  | 2.4 | 14.6 | 14.9 | 14.6 | 12.6 | 12.6 | 12.8 | 13.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Devout Belt (16696) | 9.7 |  |  | 2.4 | 12.0 | 12.1 | 12.0 | 10.4 | 10.5 | 10.6 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 46.4 |  |  |  | 46.4 | 53.9 | 46.4 | 40.7 | 40.5 | 41.9 | 38.5 | top, current | yes |
| 2 | Prestor's Stride (278553) | 41.9 |  |  |  | 41.9 | 51.7 | 41.9 | 36.2 | 36.5 | 35.6 | 34.8 | top |  |
| 3 | Dusksong Dungarees (278294) | 50.6 |  |  |  | 50.6 | 43.5 | 50.6 | 44.1 | 43.5 | 46.5 | 43.2 | top |  |
| 4 | Overgrowth Leggings (279516) | 35.5 |  |  |  | 35.5 | 47.9 | 35.5 | 28.9 | 30.1 | 26.9 | 29.7 | top |  |
| 5 | Nightsaber Leggings (279488) | 37.3 |  |  |  | 37.3 | 47.3 | 37.3 | 32.1 | 32.6 | 32.5 | 30.8 | top |  |
| 6 | Dreadspun Legwraps (278934) | 28.4 |  |  |  | 28.4 | 46.7 | 28.4 | 24.1 | 23.8 | 24.4 | 24.4 | top |  |
| 7 | Leggings of the White Summit (278319) | 31.6 |  |  |  | 31.6 | 46.6 | 31.6 | 24.9 | 26.5 | 25.2 | 25.6 | top |  |
| 8 | Greatbear Legguards (278958) | 45.8 |  |  |  | 45.8 | 40.5 | 45.8 | 40.9 | 39.9 | 43.8 | 38.7 | top |  |
| 9 | Spiritcaller Leggings (280954) | 42.5 |  |  | 2.9 | 45.4 | 43.5 | 45.4 | 37.6 | 39.0 | 37.1 | 38.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Wildweave Pants (278389) | 24.1 |  |  |  | 24.1 | 44.9 | 24.1 | 19.9 | 20.6 | 19.6 | 20.9 | top |  |
| 11 | Outrider's Leather Pants (22740) | 44.0 |  |  |  | 44.0 | 39.5 | 44.0 | 37.4 | 37.9 | 38.9 | 36.3 | top |  |
| 12 | Leggings of Borrowed Flesh (278436) | 43.0 |  |  |  | 43.0 | 38.1 | 43.0 | 38.7 | 37.9 | 40.1 | 36.5 | top |  |
| 13 | Legguards of the Chromatic Defier (12903) | 43.0 |  |  |  | 43.0 | 39.8 | 43.0 | 38.6 | 37.9 | 38.2 | 35.9 | top, guide |  |
| 14 | Leggings of Ancient Council (278443) | 42.0 |  |  |  | 42.0 | 39.3 | 42.0 | 34.0 | 35.2 | 34.0 | 35.2 | top |  |
| 15 | Spiritcaller Leggings (273932) | 38.8 |  |  | 2.9 | 41.6 | 40.5 | 41.6 | 36.1 | 36.9 | 35.3 | 35.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Kilt of The Five Thunders (227005) | 26.1 |  |  | 1.9 | 28.1 | 40.4 | 28.1 | 23.4 | 24.1 | 21.5 | 23.8 | top |  |
| 17 | Spiritcaller Pants (280947) | 39.2 |  |  | 0.5 | 39.7 | 37.3 | 39.7 | 31.6 | 32.9 | 31.0 | 32.8 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 18 | Outrider's Lizardhide Pants (22741) | 39.4 |  |  |  | 39.4 | 38.8 | 39.4 | 33.6 | 34.5 | 33.1 | 33.3 | top |  |
| 19 | Leggings of Destruction (18524) | 39.0 |  |  |  | 39.0 | 35.5 | 39.0 | 32.2 | 33.0 | 32.5 | 32.1 | top, guide |  |
| 20 | Kaldorei Resistance Leggings (278511) | 39.0 |  |  |  | 39.0 | 37.8 | 39.0 | 32.9 | 33.9 | 31.5 | 32.1 | top |  |
| 21 | Moonscribe Trousers (278520) | 25.6 |  |  |  | 25.6 | 38.9 | 25.6 | 21.4 | 21.9 | 21.4 | 22.6 | top |  |
| 22 | Spiritcaller Kilt (280960) | 37.9 |  |  | 0.8 | 38.6 | 38.3 | 38.6 | 31.9 | 33.0 | 29.9 | 32.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 23 | Outrider's Mail Leggings (22676) | 38.4 |  |  |  | 38.4 | 36.2 | 38.4 | 30.6 | 31.9 | 30.2 | 31.4 | top |  |
| 24 | Legguards of Bitter Cold (278611) | 38.0 |  |  |  | 38.0 | 36.2 | 38.0 | 31.1 | 32.4 | 30.6 | 31.3 | top |  |
| 26 | Kilt of Eternal Devotion (278967) | 37.3 |  |  |  | 37.3 | 35.2 | 37.3 | 30.2 | 31.1 | 29.6 | 31.2 | top |  |
| 27 | Bloodmail Legguards (14612) | 33.2 |  |  | 2.9 | 36.0 | 34.8 | 36.0 | 31.2 | 31.9 | 30.3 | 30.4 | top |  |
| 28 | Savage Gladiator Leggings (11728) | 33.0 |  |  | 2.4 | 35.4 | 33.4 | 35.4 | 30.8 | 31.4 | 30.0 | 29.4 | set partner |  |
| 29 | Beaststalker's Pants (16678) | 33.0 |  |  | 2.2 | 35.2 | 32.5 | 35.2 | 32.1 | 31.7 | 31.9 | 30.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Leggings of Forgotten Duty (278248) | 34.8 |  |  |  | 34.8 | 32.1 | 34.8 | 32.4 | 30.3 | 34.5 | 29.2 | top |  |
| 31 | Spiritcaller Pants (273936) | 34.1 |  |  | 0.5 | 34.6 | 32.4 | 34.6 | 27.5 | 28.6 | 27.2 | 28.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Legplates of The Five Thunders (227020) | 31.4 |  |  | 1.9 | 33.3 | 33.1 | 33.3 | 27.9 | 28.9 | 26.2 | 28.1 | set partner |  |
| 34 | Spiritcaller Kilt (276538) | 32.4 |  |  | 0.8 | 33.1 | 32.9 | 33.1 | 27.3 | 28.4 | 25.6 | 28.1 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 35 | Warstrife Leggings (11821) | 30.1 |  |  |  | 30.1 | 27.2 | 30.1 | 30.9 | 25.6 | 31.7 | 26.4 | top |  |
| 38 | Tristam Legguards (12964) | 31.2 |  |  |  | 31.2 | 28.5 | 31.2 | 31.3 | 25.9 | 29.4 | 28.1 | top, guide |  |
| 45 | Shadowcraft Pants (16709) | 26.9 |  |  | 2.2 | 29.2 | 26.7 | 29.2 | 26.2 | 26.1 | 26.9 | 24.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Magister's Leggings (16687) | 14.1 |  |  | 2.4 | 16.5 | 27.9 | 16.5 | 13.7 | 14.1 | 13.5 | 14.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Defias Enforcer's Legguards (276746) | 16.4 |  |  |  | 16.4 | 27.2 | 16.4 | 15.7 | 15.1 | 16.0 | 13.9 | unvalued: set not in the sim |  |
| 56 | Leggings of The Five Thunders (227012) | 25.2 |  |  | 1.9 | 27.1 | 26.4 | 27.1 | 22.1 | 23.0 | 20.2 | 22.6 | set partner |  |
| 69 | Kilt of Elements (16668) | 22.4 |  |  | 2.4 | 24.8 | 24.6 | 24.8 | 20.8 | 20.9 | 19.4 | 21.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Wildheart Kilt (16719) | 20.5 |  |  | 3.5 | 24.1 | 24.1 | 24.1 | 20.4 | 21.1 | 19.9 | 20.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Stormshroud Pants (15057) | 21.4 |  |  | 0.8 | 22.1 | 17.2 | 22.1 | 21.8 | 17.7 | 23.9 | 20.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 132 | Dreadmist Leggings (16699) | 16.4 |  |  | 2.4 | 18.9 | 18.9 | 18.9 | 15.6 | 16.1 | 15.4 | 16.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Devout Skirt (16694) | 14.3 |  |  | 2.4 | 16.8 | 16.7 | 16.8 | 13.9 | 14.3 | 13.7 | 14.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (41 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Boots of Emerald Lightning (278444) | 33.9 |  |  |  | 33.9 | 46.8 | 33.9 | 29.8 | 29.8 | 29.4 | 28.4 | top, current |  |
| 2 | Summitrider Footpads (278274) | 20.9 |  |  |  | 20.9 | 45.1 | 20.9 | 16.8 | 17.5 | 16.1 | 17.6 | top |  |
| 3 | Ashleaf Treads (278409) | 25.7 |  |  |  | 25.7 | 40.4 | 25.7 | 22.9 | 22.1 | 23.4 | 21.1 | top |  |
| 4 | Bloodmail Boots (14616) | 22.8 |  |  | 2.9 | 25.6 | 37.4 | 25.6 | 22.2 | 22.7 | 21.4 | 21.6 | top |  |
| 5 | Pulsewalker Boots (278919) | 35.8 |  |  |  | 35.8 | 31.6 | 35.8 | 31.0 | 31.0 | 32.0 | 29.6 | top | yes |
| 6 | Spiritcaller Treads (280953) | 32.1 |  |  | 2.9 | 35.0 | 33.4 | 35.0 | 29.6 | 30.4 | 29.6 | 29.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 7 | Stillwater Striders (278930) | 34.2 |  |  |  | 34.2 | 30.2 | 34.2 | 29.8 | 29.8 | 31.8 | 28.6 | top |  |
| 8 | Foreststalker Treads (278480) | 32.8 |  |  |  | 32.8 | 29.1 | 32.8 | 27.9 | 28.1 | 29.6 | 27.1 | top |  |
| 9 | Windreaver Greaves (13967) | 21.1 |  |  |  | 21.1 | 31.6 | 21.1 | 19.4 | 18.9 | 19.2 | 17.6 | top |  |
| 10 | Grovewalker Treads (278211) | 18.9 |  |  |  | 18.9 | 29.9 | 18.9 | 18.1 | 17.5 | 18.6 | 16.1 | top |  |
| 11 | Greaves of Withering Despair (22240) | 17.2 |  |  |  | 17.2 | 29.7 | 17.2 | 14.0 | 14.6 | 12.8 | 14.3 | top |  |
| 12 | Defiler's Chain Greaves (20154) | 27.4 |  |  | 2.1 | 29.6 | 27.8 | 29.6 | 25.5 | 25.9 | 24.8 | 24.8 | top, guide |  |
| 13 | Defiler's Mail Greaves (20199) | 27.4 |  |  | 2.1 | 29.6 | 27.8 | 29.6 | 25.5 | 25.9 | 24.8 | 24.8 | top |  |
| 14 | Drudge Boots (21532) | 29.3 |  |  |  | 29.3 | 27.7 | 29.3 | 25.3 | 25.8 | 25.8 | 24.3 | top |  |
| 15 | Spiritcaller Treads (273935) | 26.1 |  |  | 2.9 | 28.9 | 28.9 | 28.9 | 24.5 | 25.4 | 23.2 | 24.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Boots of Hidden Tracks (278503) | 28.9 |  |  |  | 28.9 | 26.1 | 28.9 | 26.4 | 25.9 | 27.2 | 24.3 | top |  |
| 17 | Spiritcaller Boots (280959) | 28.0 |  |  | 0.8 | 28.8 | 28.5 | 28.8 | 23.9 | 24.8 | 22.3 | 24.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Beaststalker's Boots (16675) | 25.7 |  |  | 2.2 | 27.9 | 25.6 | 27.9 | 25.1 | 25.0 | 24.9 | 23.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Savage Gladiator Greaves (11731) | 25.4 |  |  | 2.4 | 27.8 | 26.1 | 27.8 | 24.4 | 24.8 | 23.9 | 23.2 | top, guide |  |
| 20 | Flickerstep Treads (278937) | 27.4 |  |  |  | 27.4 | 27.2 | 27.4 | 22.6 | 23.6 | 21.1 | 22.6 | top |  |
| 21 | Timmy's Galoshes (13402) | 26.9 |  |  |  | 26.9 | 24.9 | 26.9 | 23.5 | 23.6 | 23.1 | 22.4 | top, guide |  |
| 22 | Octoclaw Chain Boots (280017) | 26.6 |  |  |  | 26.6 | 25.1 | 26.6 | 22.3 | 22.8 | 21.5 | 21.9 | top |  |
| 23 | Ash Covered Boots (18716) | 24.3 |  |  |  | 24.3 | 21.2 | 24.3 | 25.7 | 20.8 | 26.4 | 21.9 | top |  |
| 24 | Treads of The Five Thunders (227023) | 24.3 |  |  | 1.9 | 26.2 | 26.1 | 26.2 | 22.1 | 22.8 | 20.8 | 22.2 | top |  |
| 25 | Swiftdart Battleboots (13284) | 26.0 |  |  |  | 26.0 | 24.1 | 26.0 | 22.6 | 22.8 | 22.4 | 21.6 | top, guide |  |
| 27 | Slippers of The Five Thunders (227007) | 23.6 |  |  | 1.9 | 25.6 | 25.4 | 25.6 | 21.5 | 22.1 | 20.1 | 21.9 | top |  |
| 28 | Spiritcaller Greaves (280945) | 25.1 |  |  | 0.5 | 25.6 | 25.0 | 25.6 | 20.6 | 21.5 | 19.1 | 21.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 30 | Spiritcaller Boots (276541) | 24.4 |  |  | 0.8 | 25.2 | 25.0 | 25.2 | 20.9 | 21.7 | 19.6 | 21.4 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 31 | Defiler's Leather Boots (20186) | 23.0 |  |  | 2.1 | 25.1 | 23.9 | 25.1 | 21.8 | 22.2 | 21.2 | 21.2 | top |  |
| 32 | Shadowcraft Boots (16711) | 20.8 |  |  | 2.2 | 23.1 | 24.9 | 23.1 | 21.1 | 20.9 | 21.6 | 19.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Defiler's Lizardhide Boots (20167) | 22.7 |  |  | 1.3 | 24.0 | 23.1 | 24.0 | 20.3 | 20.9 | 19.7 | 20.2 | set partner |  |
| 51 | Spiritcaller Greaves (273939) | 21.6 |  |  | 0.5 | 22.2 | 21.7 | 22.2 | 17.9 | 18.7 | 16.6 | 18.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 54 | Boots of Ferocity (22472) | 21.6 |  |  |  | 21.6 | 20.4 | 21.6 | 20.4 | 19.2 | 21.4 | 18.1 | top |  |
| 60 | Greaves of The Five Thunders (227015) | 19.4 |  |  | 1.9 | 21.3 | 20.7 | 21.3 | 17.4 | 18.0 | 16.0 | 17.9 | set partner |  |
| 82 | Boots of Elements (16670) | 16.4 |  |  | 2.4 | 18.9 | 17.7 | 18.9 | 17.2 | 17.0 | 16.4 | 16.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Dreadmist Sandals (16704) | 14.3 |  |  | 2.4 | 16.8 | 16.7 | 16.8 | 13.6 | 14.3 | 13.3 | 14.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Wildheart Boots (16715) | 12.2 |  |  | 3.5 | 15.7 | 15.4 | 15.7 | 13.2 | 13.6 | 12.6 | 13.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Defias Enforcer's Prowlers (287021) | 14.8 |  |  |  | 14.8 | 14.8 | 14.8 | 11.7 | 12.6 | 11.0 | 12.2 | unvalued: set not in the sim |  |
| 140 | Magister's Boots (16682) | 11.2 |  |  | 2.4 | 13.5 | 13.6 | 13.5 | 11.6 | 11.8 | 11.5 | 12.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Devout Sandals (16691) | 10.1 |  |  | 2.4 | 12.4 | 12.3 | 12.4 | 10.3 | 10.7 | 10.2 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 164 | Stormcloth Boots (10039) | 11.3 |  |  |  | 11.3 | 11.5 | 11.3 | 9.6 | 9.8 | 9.2 | 9.8 | unvalued: set not in the sim |  |

## finger (42 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 14.3 |  |  |  | 14.3 | 32.4 | 14.3 | 12.4 | 12.6 | 13.2 | 11.9 | top, current |  |
| 2 | Band of Fallen Ambition (280212) | 12.3 |  |  |  | 12.3 | 32.1 | 12.3 | 12.3 | 11.8 | 13.4 | 10.8 | top |  |
| 3 | Signet of Darkhallow (278981) | 12.4 |  |  |  | 12.4 | 28.6 | 12.4 | 10.3 | 10.2 | 10.9 | 11.6 | top |  |
| 4 | The Uncertain Circle (278945) | 25.6 |  |  |  | 25.6 | 21.1 | 25.6 | 22.0 | 22.5 | 24.4 | 22.1 | top | yes |
| 5 | Band of the Bound Wyrm (278395) | 7.3 |  |  |  | 7.3 | 24.2 | 7.3 | 6.1 | 6.4 | 6.1 | 6.5 | top |  |
| 6 | Warden's Signet of Ferocity (275981) | 11.0 |  |  |  | 11.0 | 24.1 | 11.0 | 8.9 | 9.5 | 8.9 | 9.5 | top |  |
| 7 | Don Julio's Band (19325) | 12.7 |  |  |  | 12.7 | 24.1 | 12.7 | 9.9 | 10.3 | 11.3 | 10.7 | top |  |
| 8 | Cutthroat's Signet (272408) | 12.3 |  |  |  | 12.3 | 24.0 | 12.3 | 11.2 | 11.1 | 12.1 | 10.5 | top, guide |  |
| 9 | Watcher's Signet of Ferocity (275976) | 10.1 |  |  |  | 10.1 | 23.1 | 10.1 | 8.1 | 8.7 | 8.1 | 8.7 | top |  |
| 10 | Ring of Last Light (278311) | 14.1 |  |  |  | 14.1 | 23.1 | 14.1 | 11.2 | 11.8 | 12.8 | 11.7 | top |  |
| 11 | Warden's Signet of Vigilance (275984) | 21.4 |  |  |  | 21.4 | 17.6 | 21.4 | 18.6 | 17.9 | 21.2 | 18.4 | top, current | yes |
| 12 | Tracker's Signet of Ferocity (275972) | 8.3 |  |  |  | 8.3 | 21.4 | 8.3 | 6.7 | 7.2 | 6.7 | 7.2 | top |  |
| 13 | Ring of Root and Star (278506) | 20.6 |  |  |  | 20.6 | 16.9 | 20.6 | 16.9 | 17.4 | 19.1 | 17.8 | top |  |
| 14 | Watcher's Signet of Vigilance (275980) | 20.4 |  |  |  | 20.4 | 16.6 | 20.4 | 17.9 | 17.1 | 20.5 | 17.6 | top, guide |  |
| 15 | Initiate's Signet of Ferocity (275968) | 7.3 |  |  |  | 7.3 | 20.4 | 7.3 | 5.8 | 6.3 | 5.8 | 6.3 | top |  |
| 16 | Band of the Better Half (284716) | 19.9 |  |  |  | 19.9 | 16.4 | 19.9 | 15.6 | 17.1 | 17.2 | 17.2 | top |  |
| 17 | Rune Band of Wizardry (22339) | 7.0 |  |  |  | 7.0 | 19.6 | 7.0 | 5.7 | 5.6 | 5.5 | 5.8 | top |  |
| 18 | Venomvessel Ring (280015) | 5.6 |  |  |  | 5.6 | 19.6 | 5.6 | 4.0 | 4.5 | 4.0 | 4.4 | top |  |
| 19 | Tracker's Signet of Vigilance (275975) | 18.9 |  |  |  | 18.9 | 15.2 | 18.9 | 16.4 | 15.9 | 18.9 | 16.4 | top, guide |  |
| 20 | Channeler's Ring (272406) | 5.6 |  |  |  | 5.6 | 18.7 | 5.6 | 5.1 | 5.0 | 5.4 | 5.4 | top |  |
| 21 | Blackstone Ring (17713) | 5.3 |  |  |  | 5.3 | 18.4 | 5.3 | 4.5 | 4.7 | 4.5 | 4.7 | top |  |
| 22 | Tarnished Elven Ring (18500) | 6.7 |  |  |  | 6.7 | 18.2 | 6.7 | 6.5 | 5.7 | 6.8 | 5.5 | top |  |
| 23 | Ring of Violet Diamonds (278921) | 18.1 |  |  |  | 18.1 | 15.6 | 18.1 | 15.4 | 16.0 | 17.1 | 16.7 | top |  |
| 24 | Nighthunt Signet (278547) | 17.8 |  |  |  | 17.8 | 17.6 | 17.8 | 16.0 | 16.1 | 16.9 | 15.7 | top |  |
| 25 | Nordrassil's Ward (279518) | 17.6 |  |  |  | 17.6 | 16.9 | 17.6 | 16.3 | 15.1 | 17.2 | 14.5 | top |  |
| 26 | Drakeclaw Band of Eluding (10795, suffix 1769) | 11.3 |  |  |  | 11.3 | 8.9 | 11.3 | 15.6 | 9.8 | 16.9 | 11.6 | top |  |
| 27 | Basaltus' Seal (278269) | 13.1 |  |  |  | 13.1 | 12.7 | 13.1 | 12.8 | 12.1 | 16.6 | 14.7 | top |  |
| 28 | Initiate's Signet of Vigilance (275971) | 16.4 |  |  |  | 16.4 | 12.7 | 16.4 | 14.2 | 13.8 | 16.6 | 14.3 | top |  |
| 29 | Dragonslayer's Signet (18403) | 16.0 |  |  |  | 16.0 | 14.7 | 16.0 | 12.7 | 13.1 | 14.2 | 13.7 | top |  |
| 30 | Warden's Signet of Brilliance (275982) | 15.8 |  |  |  | 15.8 | 14.6 | 15.8 | 12.7 | 13.2 | 14.1 | 13.6 | top |  |
| 31 | Myrmidon's Signet (2246) | 15.5 |  |  |  | 15.5 | 15.2 | 15.5 | 13.0 | 13.6 | 13.4 | 12.8 | top, guide |  |
| 33 | Ring of Feral Hunger (279512) | 14.8 |  |  |  | 14.8 | 15.4 | 14.8 | 12.6 | 13.1 | 12.8 | 12.9 | top |  |
| 34 | Watcher's Signet of Brilliance (275977) | 14.4 |  |  |  | 14.4 | 13.1 | 14.4 | 11.5 | 11.9 | 12.9 | 12.3 | top |  |
| 35 | Prismatic Band of Eluding (12017, suffix 1772) | 10.1 |  |  |  | 10.1 | 7.9 | 10.1 | 13.3 | 8.7 | 14.0 | 10.3 | top |  |
| 36 | Ring of Awareness (272409) | 11.3 |  |  |  | 11.3 | 10.8 | 11.3 | 12.1 | 10.1 | 13.8 | 9.8 | top |  |
| 38 | Legionnaire's Band (19510) | 13.6 |  |  |  | 13.6 | 13.0 | 13.6 | 12.4 | 12.4 | 13.2 | 11.6 | top |  |
| 39 | Don Mauricio's Band of Domination (22433) | 13.5 |  |  |  | 13.5 | 12.2 | 13.5 | 10.7 | 11.1 | 12.1 | 11.4 | top |  |
| 40 | Innervating Band (18701) | 13.4 |  |  |  | 13.4 | 12.2 | 13.4 | 12.2 | 12.1 | 13.1 | 11.4 | top |  |
| 41 | Jungle Ring of Eluding (12016, suffix 1771) | 9.4 |  |  |  | 9.4 | 7.3 | 9.4 | 12.8 | 8.1 | 13.3 | 9.8 | top |  |
| 42 | Ezra's Seal of Authenticity (276396) | 12.1 |  |  |  | 12.1 | 11.3 | 12.1 | 12.7 | 10.2 | 13.3 | 10.8 | top |  |
| 43 | Loop of Lingering Echoes (278433) | 12.8 |  |  |  | 12.8 | 11.7 | 12.8 | 11.1 | 11.0 | 12.8 | 11.7 | top |  |
| 164 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.0 | 1.1 |  |  | 1.1 | 16.5 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | top |  |
| 2 | Frostwolf Insignia Rank 6 (17909) | 9.4 |  |  |  | 9.4 | 6.5 | 9.4 | 15.9 | 7.2 | 16.1 | 11.2 | top, guide: unmodelled use |  |
| 3 | Onyxia Blood Talisman (18406) | 8.0 |  |  |  | 8.0 | 7.0 | 8.0 | 13.9 | 7.5 | 15.2 | 8.8 | top |  |
| 4 | Smolderweb's Eye (13213) | 0.2 |  |  |  | 0.2 | 12.9 | 0.2 | 0.1 | 0.1 | 0.2 | 0.1 | top |  |
| 5 | Seed of Eternity (278208) | 9.8 |  |  |  | 9.8 | 9.0 | 9.8 | 10.8 | 8.5 | 12.6 | 8.4 | top |  |
| 6 | The Hanging Thread (278939) | 11.1 |  |  |  | 11.1 | 11.9 | 11.1 | 10.8 | 9.7 | 9.9 | 10.1 | top |  |
| 7 | Defender's Grip Stabilizer (272440) | 6.2 |  |  |  | 6.2 | 5.2 | 6.2 | 9.3 | 5.8 | 11.8 | 5.8 | top, guide |  |
| 8 | Blackhand's Breadth (13965) | 6.0 | 5.3 |  |  | 11.3 | 9.8 | 11.3 | 10.0 | 10.1 | 11.4 | 10.4 | top | yes |
| 9 | Rune of the Guard Captain (19120) | 1.6 |  |  |  | 1.6 | 10.8 | 1.6 | 1.6 | 1.6 | 1.6 | 1.6 | top |  |
| 10 | Chained Essence of Eranikus (10455) | 0.0 | 10.6 |  |  | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | 10.6 | top, current | yes |
| 11 | Adaptive Combat Assistant (272437) | 9.4 | 1.2 |  |  | 10.6 | 7.0 | 10.6 | 8.2 | 9.0 | 9.6 | 9.7 | top, current |  |
| 12 | Heart of Wyrmthalak (22321) | 0.0 | 8.2 |  |  | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | 8.2 | top |  |
| 13 | Smotts' Compass (4130) | 4.7 |  |  |  | 4.7 | 3.2 | 4.7 | 8.0 | 3.6 | 8.1 | 5.6 | top |  |
| 14 | Mark of Tyranny (13966) | 4.7 |  |  |  | 4.7 | 3.2 | 4.7 | 8.0 | 3.6 | 8.1 | 5.6 | top, guide |  |
| 15 | Frostwolf Insignia Rank 3 (17906) | 4.7 |  |  |  | 4.7 | 3.2 | 4.7 | 8.0 | 3.6 | 8.1 | 5.6 | top, unvalued: unmodelled use |  |
| 16 | Frostwolf Insignia Rank 4 (17907) | 4.7 |  |  |  | 4.7 | 3.2 | 4.7 | 8.0 | 3.6 | 8.1 | 5.6 | top, unvalued: unmodelled use |  |
| 17 | Frostwolf Insignia Rank 5 (17908) | 4.7 |  |  |  | 4.7 | 3.2 | 4.7 | 8.0 | 3.6 | 8.1 | 5.6 | top, unvalued: unmodelled use |  |
| 18 | Arena Grand Master (19024) | 4.7 |  |  |  | 4.7 | 3.2 | 4.7 | 8.0 | 3.6 | 8.1 | 5.6 | top, unvalued: unmodelled use |  |
| 19 | The Lion Horn of Stormwind (14557) | 3.8 |  |  |  | 3.8 | 3.2 | 3.8 | 5.8 | 3.6 | 7.2 | 3.5 | top |  |
| 20 | Darkmoon Card: Maelstrom (19289) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | 6.8 | top |  |
| 21 | Demon's Blood (10779) | 4.5 |  |  |  | 4.5 | 4.7 | 4.5 | 6.7 | 4.0 | 6.6 | 4.4 | top |  |
| 22 | Shen'dralar Relic (277559) | 6.5 |  |  |  | 6.5 | 6.4 | 6.5 | 5.5 | 4.9 | 5.0 | 5.2 | top |  |
| 23 | Darkmoon Card: Heroism (19287) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | 6.5 | top |  |
| 24 | Scalding Flamehoof (280074) | 6.5 |  |  |  | 6.5 | 6.2 | 6.5 | 5.8 | 5.8 | 6.1 | 5.5 | top |  |
| 25 | Infernal Lasso (219345) | 1.8 | 4.5 |  |  | 6.2 | 6.4 | 6.2 | 6.2 | 6.2 | 6.2 | 6.2 | top |  |
| 26 | Cannonball Runner (13382) | 0.0 |  |  |  | 0.0 | 6.4 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, unvalued: unmodelled use |  |
| 27 | Relentless Raider's Seal (272060) | 6.2 |  |  |  | 6.2 | 6.1 | 6.2 | 4.9 | 4.8 | 4.6 | 5.0 | top |  |
| 28 | Defiler's Talisman (20072) | 6.0 |  |  |  | 6.0 | 6.0 | 6.0 | 4.3 | 4.8 | 4.2 | 4.8 | top, unvalued: unmodelled use |  |
| 29 | Inverted Stopwatch (278975) | 4.9 |  |  |  | 4.9 | 5.2 | 4.9 | 3.8 | 5.8 | 4.8 | 4.6 | top |  |
| 30 | Mark of the Chosen (17774) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | 5.6 | top |  |
| 32 | Hand of Justice (11815) | 1.4 | 3.9 |  |  | 5.3 | 5.4 | 5.3 | 5.2 | 5.2 | 5.3 | 5.3 | top |  |
| 33 | Ultra-Flash Shadow Reflector (18639) | 3.4 |  |  |  | 3.4 | 4.1 | 3.4 | 5.1 | 3.0 | 4.0 | 3.5 | unvalued: unmodelled use |  |
| 36 | Defiler's Talisman (21115) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | 3.6 | 4.0 | 3.5 | 4.0 | top, unvalued: unmodelled use |  |
| 37 | Darkspear Voodoo Seal (272061) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | 3.5 | 3.9 | 3.5 | 4.0 | top |  |
| 39 | Royal Seal of Eldre'Thalas (18471) | 4.5 |  |  |  | 4.5 | 4.8 | 4.5 | 4.3 | 4.2 | 4.7 | 4.4 | top |  |
| 53 | Vigilance Charm (18370) | 2.5 |  |  |  | 2.5 | 2.8 | 2.5 | 2.5 | 2.5 | 2.5 | 2.2 | guide |  |
| 70 | Heart of Noxxion (17744) | 0.5 |  |  |  | 0.5 | 0.3 | 0.5 | 0.3 | 0.3 | 0.6 | 0.4 | unvalued: unmodelled use |  |
| 74 | Ankh of Life (1713) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.1 | -0.0 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 76 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 103 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 109 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (33 of 599 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 196.4 |  |  | 196.4 | 196.4 | 196.4 | 196.4 | 196.4 | 196.4 | 196.4 | top, current | yes |
| 2 | Stormwraith's Talon (278220) | 21.6 |  | 64.1 |  | 85.7 | 80.8 | 85.7 | 81.0 | 82.1 | 83.4 | 82.6 | top |  |
| 3 | Greenhammer (279261) | 10.8 |  | 61.2 |  | 72.0 | 84.2 | 72.0 | 70.3 | 70.5 | 70.8 | 70.2 | top, guide |  |
| 4 | Bandalar's Grasp (278209) | 24.6 |  | 43.1 |  | 67.8 | 83.7 | 67.8 | 66.3 | 66.2 | 66.8 | 66.8 | top |  |
| 5 | Deepscar Knucklebreaker (278555) | 7.7 |  | 73.5 |  | 81.1 | 80.5 | 81.1 | 79.7 | 79.9 | 80.4 | 80.1 | top |  |
| 6 | Amalgamation Splitter (280207) | 12.8 |  | 68.0 |  | 80.9 | 79.8 | 80.9 | 79.7 | 79.5 | 80.5 | 79.0 | top |  |
| 7 | Dreadmire Hatchet (278227) | 6.5 |  | 74.0 |  | 80.5 | 80.8 | 80.5 | 79.5 | 79.8 | 79.5 | 79.4 | top |  |
| 8 | Deathbringer (17068) | 0.0 | 4.8 | 75.6 |  | 80.5 | 80.5 | 80.5 | 80.5 | 80.5 | 80.5 | 80.5 | top |  |
| 9 | Eskhandar's Right Claw (18203) | 0.0 | 9.4 | 64.8 | 1.9 | 76.1 | 76.1 | 76.1 | 76.1 | 76.1 | 76.1 | 76.1 | top |  |
| 10 | Ironfoe (11684) | 0.0 | 21.0 | 51.8 |  | 72.8 | 72.8 | 72.8 | 72.8 | 72.8 | 72.8 | 72.8 | top, guide |  |
| 11 | Beastbreaker (278222) | 5.6 |  | 65.0 |  | 70.7 | 70.8 | 70.7 | 69.6 | 69.9 | 69.6 | 69.9 | top |  |
| 12 | The Tangleclaw (278668) | 29.8 |  | 38.2 |  | 68.0 | 70.5 | 68.0 | 65.6 | 65.0 | 66.5 | 67.0 | top |  |
| 13 | Secare'alas, Edge of Shattering Skies (278461) | 4.0 | 2.8 | 41.0 |  | 47.9 | 64.5 | 47.9 | 46.7 | 47.0 | 46.6 | 47.0 | top |  |
| 14 | Riftbite (278665) | 0.0 |  | 64.2 |  | 64.2 | 64.2 | 64.2 | 64.2 | 64.2 | 64.2 | 64.2 | top |  |
| 15 | Bagh Nakh (250618) | 10.2 |  | 52.7 |  | 63.0 | 61.9 | 63.0 | 62.3 | 62.0 | 63.1 | 61.5 | top |  |
| 16 | Demon's Claw of the Sorcerer (15240, suffix 990637) | 17.9 |  | 44.0 |  | 61.9 | 63.0 | 61.9 | 60.4 | 60.4 | 60.8 | 61.0 | top |  |
| 17 | Axe of the Deep Woods (811) | 0.0 | 9.7 | 51.6 |  | 61.3 | 61.3 | 61.3 | 61.3 | 61.3 | 61.3 | 61.3 | top |  |
| 18 | Matron's Call (278551) | 19.4 |  | 39.5 |  | 58.8 | 60.0 | 58.8 | 57.0 | 57.0 | 57.3 | 57.6 | top |  |
| 19 | Frostbite (19103) | 3.8 |  | 55.2 |  | 59.0 | 59.4 | 59.0 | 58.9 | 59.0 | 59.0 | 58.5 | top |  |
| 20 | Cinderedge Crescent (280029) | 9.7 |  | 49.6 |  | 59.4 | 58.7 | 59.4 | 57.2 | 57.6 | 57.9 | 57.8 | top |  |
| 21 | Darkspear Skirmisher's Bludgeon (272091) | 7.8 |  | 50.9 |  | 58.8 | 58.8 | 58.8 | 56.8 | 57.4 | 56.8 | 57.3 | top |  |
| 23 | Flurry Axe (871) | 0.0 | 25.6 | 31.5 |  | 57.1 | 57.1 | 57.1 | 57.1 | 57.1 | 57.1 | 57.1 | top |  |
| 40 | Hand of Edward the Odd (2243) | 23.2 | 0.7 | 27.1 |  | 51.0 | 52.9 | 51.0 | 50.1 | 49.5 | 50.8 | 50.6 | guide |  |
| 58 | Masterwork Stormhammer (12794) | 0.0 | 3.9 | 42.6 |  | 46.5 | 46.5 | 46.5 | 46.5 | 46.5 | 46.5 | 46.5 | guide |  |
| 72 | Demonfork (12621) | 0.0 |  | 43.5 |  | 43.5 | 43.5 | 43.5 | 43.5 | 43.5 | 43.5 | 43.5 | unvalued: unmodelled chance on hit |  |
| 82 | Hurd Smasher (13198) | 0.0 |  | 39.5 |  | 39.5 | 39.5 | 39.5 | 39.5 | 39.5 | 39.5 | 39.5 | unvalued: unmodelled chance on hit |  |
| 94 | Fist of Stone (17733) | 5.6 |  | 30.7 |  | 36.2 | 36.2 | 36.2 | 34.6 | 35.1 | 34.6 | 35.1 | unvalued: unmodelled chance on hit |  |
| 98 | Serenity (12781) | 0.0 |  | 35.5 |  | 35.5 | 35.5 | 35.5 | 35.5 | 35.5 | 35.5 | 35.5 | unvalued: unmodelled chance on hit |  |
| 104 | Fist of the Damned (10804) | 0.9 |  | 32.2 |  | 33.2 | 33.0 | 33.2 | 33.7 | 33.1 | 34.0 | 33.1 | unvalued: unmodelled chance on hit |  |
| 115 | Fist of Stone (17943) | 1.3 |  | 31.1 |  | 32.5 | 32.4 | 32.5 | 32.2 | 32.2 | 31.9 | 32.1 | unvalued: unmodelled chance on hit |  |
| 148 | Keris of Zul'Serak (12582) | 0.0 | 1.5 | 15.8 |  | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | 17.2 | guide |  |
| 157 | Julie's Dagger (6660) | 0.0 |  | 13.7 |  | 13.7 | 13.7 | 13.7 | 13.7 | 13.7 | 13.7 | 13.7 | unvalued: unmodelled chance on hit |  |
| 163 | Enchanted Azsharite Felbane Dagger (10697) | 2.1 |  | 8.3 |  | 10.4 | 10.6 | 10.4 | 10.4 | 10.4 | 10.4 | 10.4 | unvalued: unmodelled use |  |

## offhand (47 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 100.5 |  |  |  | 100.5 | 106.5 | 100.5 | 82.4 | 86.5 | 71.3 | 86.4 | top, top shield | yes |
| 2 | Bulwark of Lost Seasons (278216) | 98.2 |  |  |  | 98.2 | 90.5 | 98.2 | 82.3 | 84.5 | 72.4 | 83.9 | top, top shield |  |
| 3 | Evergreen Shield (279262) | 97.8 |  |  |  | 97.8 | 89.8 | 97.8 | 79.2 | 83.5 | 70.0 | 83.2 | top, top shield, guide |  |
| 4 | Barrow Bastion (278992) | 97.5 |  |  |  | 97.5 | 88.8 | 97.5 | 85.0 | 83.2 | 75.7 | 84.5 | top, top shield, current |  |
| 5 | Observer's Shield (18485) | 76.5 |  |  |  | 76.5 | 83.8 | 76.5 | 62.5 | 65.7 | 53.8 | 65.6 | top, top shield |  |
| 6 | The Immovable Object (19321) | 83.6 |  |  |  | 83.6 | 77.3 | 83.6 | 68.2 | 72.3 | 61.2 | 75.0 | top, top shield |  |
| 7 | Sacred Protector (16998) | 80.6 |  |  |  | 80.6 | 75.0 | 80.6 | 65.3 | 69.0 | 56.4 | 68.8 | top, top shield |  |
| 8 | Draconian Deflector (12602) | 79.8 |  |  |  | 79.8 | 73.2 | 79.8 | 68.2 | 68.9 | 61.0 | 68.6 | top, top shield |  |
| 9 | Rattlecage Buckler (14528) | 79.3 |  |  |  | 79.3 | 74.2 | 79.3 | 65.7 | 68.2 | 56.5 | 68.5 | top, top shield |  |
| 10 | Skullflame Shield (1168) | 76.6 | 2.7 |  |  | 79.3 | 73.7 | 79.3 | 66.5 | 68.7 | 56.2 | 68.5 | top, top shield, guide |  |
| 11 | Draconian Aegis of the Legion (22336) | 79.0 |  |  |  | 79.0 | 73.6 | 79.0 | 64.9 | 68.2 | 55.9 | 68.0 | top, top shield |  |
| 12 | Darrowshire Strongguard (14002) | 78.3 |  |  |  | 78.3 | 72.0 | 78.3 | 65.3 | 67.3 | 57.3 | 67.1 | top |  |
| 13 | Triumphant Shield of the Monkey (15687, suffix 614) | 77.8 |  |  |  | 77.8 | 71.5 | 77.8 | 64.3 | 67.2 | 56.8 | 66.7 | top |  |
| 14 | Dreadguard's Protector (18756) | 77.5 |  |  |  | 77.5 | 72.2 | 77.5 | 63.9 | 67.2 | 55.0 | 66.3 | top |  |
| 15 | Raptorscale Bulwark (280014) | 77.4 |  |  |  | 77.4 | 71.7 | 77.4 | 66.7 | 67.2 | 57.9 | 67.5 | top |  |
| 16 | Masterwork Shield of Blocking (10271, suffix 1678) | 72.2 |  |  |  | 72.2 | 62.0 | 72.2 | 67.5 | 57.8 | 59.0 | 59.2 | top, top shield |  |
| 16 | Masterwork Shield of the Monkey (10271, suffix 612) | 77.2 |  |  |  | 77.2 | 71.0 | 77.2 | 63.9 | 66.8 | 56.4 | 66.2 | top |  |
| 17 | Hyperion Shield of Blocking (10367, suffix 1678) | 72.2 |  |  |  | 72.2 | 62.0 | 72.2 | 67.5 | 57.8 | 59.0 | 59.2 | top, top shield |  |
| 17 | Hyperion Shield of the Monkey (10367, suffix 612) | 77.2 |  |  |  | 77.2 | 71.0 | 77.2 | 63.9 | 66.8 | 56.4 | 66.2 | top |  |
| 18 | Exalted Shield of Blocking (14982, suffix 1678) | 72.2 |  |  |  | 72.2 | 62.0 | 72.2 | 67.5 | 57.8 | 59.0 | 59.2 | top, top shield |  |
| 18 | Exalted Shield of the Monkey (14982, suffix 612) | 77.2 |  |  |  | 77.2 | 71.0 | 77.2 | 63.9 | 66.8 | 56.4 | 66.2 | top |  |
| 19 | Crest of Supremacy (10835) | 76.9 |  |  |  | 76.9 | 71.0 | 76.9 | 65.2 | 66.7 | 58.5 | 66.0 | top, top shield |  |
| 20 | Avalanchion's Stony Hide (18673) | 76.6 |  |  |  | 76.6 | 71.0 | 76.6 | 62.1 | 65.9 | 54.8 | 67.0 | top |  |
| 21 | Antique Bulwark (281637) | 76.6 |  |  |  | 76.6 | 70.6 | 76.6 | 64.6 | 65.8 | 57.5 | 65.3 | top |  |
| 23 | Mercurial Guard of Blocking (10158, suffix 1678) | 71.2 |  |  |  | 71.2 | 61.0 | 71.2 | 66.7 | 57.0 | 58.2 | 58.3 | top, top shield |  |
| 23 | Mercurial Guard of the Monkey (10158, suffix 612) | 76.2 |  |  |  | 76.2 | 70.2 | 76.2 | 63.1 | 66.0 | 55.6 | 65.3 | top |  |
| 24 | Intricately Runed Shield (18696) | 76.2 |  |  |  | 76.2 | 70.5 | 76.2 | 62.6 | 66.3 | 56.4 | 69.0 | top, top shield |  |
| 29 | Bloodfur Bulwark (280063) | 75.4 |  |  |  | 75.4 | 67.2 | 75.4 | 65.5 | 62.8 | 58.2 | 65.2 | top |  |
| 42 | Barrier Shield (18499) | 72.6 |  |  |  | 72.6 | 64.2 | 72.6 | 63.9 | 60.9 | 57.4 | 64.5 | top |  |
| 92 | Skull of Burning Shadows (13524) | 1.7 |  |  |  | 1.7 | 14.8 | 1.7 | 2.5 | 1.5 | 1.9 | 1.8 | top held |  |
| 93 | Despair's End (278405) | 13.3 |  |  |  | 13.3 | 13.6 | 13.3 | 10.7 | 11.2 | 10.9 | 11.5 | top held |  |
| 94 | Scepter of Interminable Focus (22329) | 8.2 |  |  |  | 8.2 | 13.1 | 8.2 | 6.5 | 6.5 | 8.2 | 7.1 | top held |  |
| 95 | Tome of Knowledge (13385) | 12.8 |  |  |  | 12.8 | 12.4 | 12.8 | 11.4 | 11.5 | 12.2 | 11.1 | top held |  |
| 96 | Ancient Cornerstone Grimoire (17067) | 12.3 |  |  |  | 12.3 | 12.8 | 12.3 | 10.6 | 10.7 | 10.9 | 11.2 | top held, unvalued: unmodelled use |  |
| 97 | Cloud Stone (17737) | 2.8 |  |  |  | 2.8 | 12.7 | 2.8 | 2.3 | 1.8 | 2.1 | 2.3 | top held |  |
| 98 | Tome of the Darkspear Prophecy (272087) | 12.2 |  |  |  | 12.2 | 12.3 | 12.2 | 9.4 | 10.1 | 9.4 | 10.2 | top held |  |
| 99 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 12.1 |  |  |  | 12.1 | 11.2 | 12.1 | 10.6 | 10.7 | 11.2 | 10.1 | top held |  |
| 100 | Master's Rod of the Monkey (15942, suffix 614) | 12.1 |  |  |  | 12.1 | 11.2 | 12.1 | 10.6 | 10.7 | 11.2 | 10.1 | top held |  |
| 101 | Eternal Rod of the Monkey (15989, suffix 614) | 12.1 |  |  |  | 12.1 | 11.2 | 12.1 | 10.6 | 10.7 | 11.2 | 10.1 | top held |  |
| 102 | Elegant Scepter of the Monkey (15940, suffix 611) | 11.0 |  |  |  | 11.0 | 10.2 | 11.0 | 9.6 | 9.7 | 10.2 | 9.2 | top held |  |
| 103 | Bonecaster's Star of the Monkey (15986, suffix 611) | 11.0 |  |  |  | 11.0 | 10.2 | 11.0 | 9.6 | 9.7 | 10.2 | 9.2 | top held |  |
| 104 | Astral Orb of the Monkey (15987, suffix 611) | 11.0 |  |  |  | 11.0 | 10.2 | 11.0 | 9.6 | 9.7 | 10.2 | 9.2 | top held |  |
| 105 | Resplendent Orb of the Monkey (15988, suffix 611) | 11.0 |  |  |  | 11.0 | 10.2 | 11.0 | 9.6 | 9.7 | 10.2 | 9.2 | top held |  |
| 123 | Book of the Dead (13353) | 8.0 |  |  |  | 8.0 | 8.1 | 8.0 | 6.3 | 6.5 | 6.5 | 6.9 | unvalued: unmodelled use |  |
| 136 | Furbolg Medicine Pouch (16768) | 5.0 |  |  |  | 5.0 | 5.0 | 5.0 | 3.6 | 4.0 | 3.5 | 4.0 | unvalued: unmodelled use |  |
| 152 | Testament of Hope (13315) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | 1.3 | 1.2 | 1.4 | 1.4 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -7.5 |  |  |  | -7.5 | -6.3 | -7.5 | -7.8 | -7.3 | -8.6 | -6.5 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | 5.7 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Thunder (228176) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of the Maelstrom (272432) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |


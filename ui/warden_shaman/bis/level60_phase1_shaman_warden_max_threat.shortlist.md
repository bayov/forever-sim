# Shortlist: shaman_warden_max_threat

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `0cd53db95c25f92073ec`, in 5m32s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.2% (above 8% hit), Defense 353.0 (below 440 Defense), miss+dodge+parry+block 55.4% (below uncrushable).

Final set: hit 8.2% (above 8% hit), Defense 353.0 (below 440 Defense), miss+dodge+parry+block 55.0% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 5.1884, Crit 3.3186, MeleeHaste 2.6728, Block -0.8085, Parry 0.5791, SpellPenetration 0.4115
- below 8% hit: Hit 9.7836, Expertise 6.6800, MeleeHaste 3.2130, Crit 2.9538, Parry 1.2133, Dodge 1.0029
- above 8% hit: Expertise 5.1884, Crit 3.3186, MeleeHaste 2.6728, Block -0.8085, Parry 0.5791, SpellPenetration 0.4115
- below 440 Defense: Expertise 4.1953, Crit 3.1750, MeleeHaste 2.6497, Parry 1.8918, Dodge 1.6460, Block 0.6530
- above 440 Defense: Crit 3.2322, Expertise 3.0700, MeleeHaste 2.2734, Parry 2.0474, Dodge 1.7664, SpellHaste 0.5248
- below uncrushable: Expertise 5.2607, Crit 3.5747, MeleeHaste 2.7665, Parry 2.3812, Dodge 1.8284, Block 0.6332
- above uncrushable: Parry 5.5176, Dodge 4.9583, Expertise 4.9313, Block 4.0858, Crit 3.4557, MeleeHaste 2.6729

## head (47 of 1927 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 14.1 |  |  |  | 14.1 | 35.9 | 14.1 | 14.8 | 15.2 | 13.0 | 12.5 | top |  |
| 2 | Hood of Fractured Halls (278972) | 14.0 |  |  |  | 14.0 | 31.7 | 14.0 | 16.5 | 16.3 | 15.8 | 18.7 | top |  |
| 3 | Spiritcaller Headdress (280963) | 16.6 |  |  | 0.5 | 17.1 | 30.9 | 17.1 | 17.6 | 18.1 | 15.8 | 15.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 4 | Crown of the Crescent Hunt (278302) | 16.4 |  |  |  | 16.4 | 29.9 | 16.4 | 20.3 | 20.2 | 19.3 | 24.0 | top |  |
| 5 | Mask of the Unforgiven (13404) | 8.4 |  |  |  | 8.4 | 28.3 | 8.4 | 9.9 | 9.6 | 9.7 | 11.7 | top |  |
| 6 | Thaloruun, Crown of the Wild King (278488) | 23.4 |  |  |  | 23.4 | 25.1 | 23.4 | 24.4 | 23.0 | 25.8 | 28.2 | top |  |
| 7 | Helm of the Murkwatch (278417) | 14.6 |  |  |  | 14.6 | 28.1 | 14.6 | 15.8 | 16.0 | 14.0 | 13.0 | top |  |
| 8 | Spiritcaller Crown (280957) | 21.3 |  |  | 2.0 | 23.4 | 26.4 | 23.4 | 23.0 | 22.4 | 22.5 | 21.4 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Crown of the Hollow Queen (278615) | 12.2 |  |  |  | 12.2 | 25.3 | 12.2 | 13.0 | 13.4 | 11.4 | 11.0 | top |  |
| 10 | Mask of Festering Madness (278237) | 12.3 |  |  |  | 12.3 | 24.4 | 12.3 | 15.7 | 15.4 | 14.9 | 19.2 | top |  |
| 11 | Mask of the Dreadmother (278936) | 14.3 |  |  |  | 14.3 | 15.9 | 14.3 | 18.7 | 17.7 | 17.6 | 23.5 | top |  |
| 12 | Roostkeeper's Visage (278273) | 17.9 |  |  |  | 17.9 | 21.2 | 17.9 | 20.3 | 18.5 | 19.8 | 23.4 | top |  |
| 13 | Howling Peak Helm (279515) | 16.1 |  |  |  | 16.1 | 17.1 | 16.1 | 19.6 | 19.6 | 18.4 | 22.3 | top |  |
| 14 | Black Dragonscale Helm (252605) | 16.3 |  |  |  | 16.3 | 17.7 | 16.3 | 19.0 | 18.8 | 18.8 | 21.8 | top |  |
| 15 | Outlaw's Collar (279253) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | 19.8 | 20.2 | 19.0 | 21.8 | top |  |
| 16 | Blue Dragonscale Helm (252604) | 10.1 |  |  |  | 10.1 | 21.6 | 10.1 | 10.3 | 10.4 | 9.9 | 9.5 | top |  |
| 17 | Coif of The Five Thunders (227002) | 17.2 |  |  | 1.0 | 18.2 | 21.3 | 18.2 | 18.7 | 19.1 | 17.7 | 17.0 | top |  |
| 18 | Scarlet Executioner's Guise (284086) | 5.7 |  |  |  | 5.7 | 21.0 | 5.7 | 6.4 | 5.5 | 6.2 | 5.7 | top |  |
| 19 | Face of The Five Thunders (227021) | 17.4 |  |  | 1.0 | 18.4 | 19.7 | 18.4 | 18.9 | 19.3 | 18.1 | 17.2 | top |  |
| 20 | Backwood Helm (18421) | 15.0 |  |  |  | 15.0 | 15.2 | 15.0 | 17.7 | 17.4 | 17.2 | 19.6 | top, guide |  |
| 21 | Helmet of Ten Storms (16947) | 17.5 |  |  |  | 17.5 | 18.8 | 17.5 | 19.2 | 19.5 | 17.2 | 16.3 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Carrion Scorpid Helm (18479) | 9.0 |  |  |  | 9.0 | 19.4 | 9.0 | 9.1 | 9.4 | 8.3 | 7.8 | top |  |
| 23 | Dinofrill Casque (280019) | 15.5 |  |  |  | 15.5 | 15.3 | 15.5 | 17.5 | 17.8 | 16.8 | 18.8 | top, guide |  |
| 24 | Shapeshifter's Helm (270117) | 9.7 |  |  |  | 9.7 | 11.1 | 9.7 | 13.7 | 12.9 | 13.2 | 18.8 | top |  |
| 25 | Beaststalker's Cap (16677) | 13.5 |  |  | 0.8 | 14.3 | 15.1 | 14.3 | 17.3 | 17.2 | 16.1 | 18.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Helm of Narv (2245) | 15.5 |  |  |  | 15.5 | 15.9 | 15.5 | 17.9 | 18.1 | 16.4 | 18.6 | top, guide |  |
| 27 | Tattered Leather Hood (18698) | 8.6 |  |  |  | 8.6 | 18.5 | 8.6 | 10.1 | 10.5 | 8.9 | 10.1 | top |  |
| 28 | Phantomspeaker Mask (278450) | 16.9 |  |  |  | 16.9 | 18.2 | 16.9 | 18.2 | 18.3 | 16.8 | 15.6 | top |  |
| 29 | Skyfury Helm (20134) | 17.3 |  |  |  | 17.3 | 17.8 | 17.3 | 18.1 | 18.0 | 17.3 | 16.2 | top |  |
| 30 | Braincage (12549) | 7.1 |  |  |  | 7.1 | 17.9 | 7.1 | 7.9 | 7.8 | 7.0 | 6.5 | top |  |
| 32 | Crown of The Five Thunders (227013) | 14.7 |  |  | 1.0 | 15.7 | 16.6 | 15.7 | 16.9 | 16.8 | 15.7 | 14.7 | top |  |
| 33 | Triumphant Skullcap of Agility (15684, suffix 370) | 9.2 |  |  |  | 9.2 | 9.3 | 9.2 | 12.0 | 11.5 | 12.4 | 16.8 | top |  |
| 34 | Tempestwing Circlet (278280) | 15.3 |  |  |  | 15.3 | 16.8 | 15.3 | 16.4 | 16.6 | 15.4 | 14.8 | top |  |
| 35 | Masterwork Circlet of Agility (10272, suffix 370) | 9.2 |  |  |  | 9.2 | 9.2 | 9.2 | 11.9 | 11.4 | 12.3 | 16.7 | top |  |
| 39 | Shadowcraft Cap (16707) | 10.7 |  |  | 0.8 | 11.5 | 11.7 | 11.5 | 14.6 | 14.1 | 13.5 | 16.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Savage Gladiator Helm (11729) | 12.4 |  |  | 1.8 | 14.2 | 14.5 | 14.2 | 15.8 | 16.1 | 14.6 | 15.9 | guide |  |
| 45 | Spiritcaller Helmet (280951) | 13.5 |  |  | 0.2 | 13.7 | 15.1 | 13.7 | 15.7 | 15.7 | 13.6 | 12.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 49 | Crown of Tyranny (13359) | 15.0 |  |  |  | 15.0 | 15.2 | 15.0 | 14.7 | 15.4 | 13.9 | 13.2 | top |  |
| 52 | Coif of Elements (16667) | 12.3 |  |  | 1.0 | 13.3 | 15.1 | 13.3 | 14.5 | 14.4 | 13.1 | 12.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Defias Enforcer's Mask (287019) | 12.9 |  |  |  | 12.9 | 14.8 | 12.9 | 12.2 | 11.3 | 12.2 | 11.4 | unvalued: set not in the sim |  |
| 94 | Wildheart Cowl (16720) | 8.1 |  |  | 1.6 | 9.7 | 11.0 | 9.7 | 11.3 | 10.8 | 9.9 | 9.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Dreadmist Mask (16698) | 8.7 |  |  | 0.9 | 9.7 | 11.2 | 9.7 | 11.0 | 11.0 | 9.5 | 9.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | The Postmaster's Band (13390) | 8.1 |  |  | 1.1 | 9.1 | 10.8 | 9.1 | 10.3 | 10.3 | 9.1 | 8.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 105 | Magister's Crown (16686) | 8.0 |  |  | 0.9 | 8.9 | 10.7 | 8.9 | 9.7 | 10.1 | 8.5 | 8.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Crown (16693) | 7.5 |  |  | 0.9 | 8.5 | 9.9 | 8.5 | 10.0 | 9.8 | 8.5 | 7.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Twilight Cultist Cowl (20408) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | 0.9 | 0.9 | 0.9 | 0.8 | unvalued: set not in the sim |  |
| 186 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (39 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 4.4 |  |  |  | 4.4 | 20.1 | 4.4 | 5.9 | 5.9 | 5.5 | 7.4 | top |  |
| 2 | Gorget of Remorse (278475) | 10.8 |  |  |  | 10.8 | 17.8 | 10.8 | 9.7 | 8.7 | 10.3 | 9.9 | top |  |
| 3 | Locket of Forbidden Love (279498) | 14.0 |  |  |  | 14.0 | 15.0 | 14.0 | 14.1 | 13.0 | 15.3 | 16.4 | top, current | yes |
| 4 | King's Covenant (278495) | 4.4 |  |  |  | 4.4 | 16.3 | 4.4 | 4.5 | 4.5 | 4.4 | 4.4 | top |  |
| 5 | Horn of Ve'han (275736) | 2.5 |  |  |  | 2.5 | 15.8 | 2.5 | 3.9 | 3.6 | 3.5 | 5.4 | top |  |
| 6 | Onyxia Tooth Pendant (18404) | 6.2 |  |  |  | 6.2 | 15.6 | 6.2 | 7.0 | 7.0 | 7.1 | 8.0 | top |  |
| 7 | Star of Mystaria (12103) | 2.3 |  |  |  | 2.3 | 15.4 | 2.3 | 2.9 | 2.9 | 2.3 | 2.1 | top |  |
| 8 | Skywarden Pendant (278298) | 5.3 |  |  |  | 5.3 | 14.9 | 5.3 | 6.7 | 6.6 | 6.7 | 8.8 | top |  |
| 9 | Nacreous Shell Necklace (22403) | 3.5 |  |  |  | 3.5 | 14.0 | 3.5 | 3.9 | 4.0 | 3.3 | 3.2 | top |  |
| 10 | Talisman of Evasion (13177) | 2.2 |  |  |  | 2.2 | 3.8 | 2.2 | 6.1 | 5.4 | 6.5 | 13.5 | top, guide |  |
| 11 | Beads of Ogre Might (22150) | 3.0 |  |  |  | 3.0 | 13.0 | 3.0 | 3.1 | 3.1 | 2.7 | 2.6 | top |  |
| 12 | Great Bear's Mark (278323) | 10.6 |  |  |  | 10.6 | 12.9 | 10.6 | 11.1 | 9.7 | 11.5 | 13.0 | top |  |
| 13 | Oath of Elune (278538) | 5.2 |  |  |  | 5.2 | 7.0 | 5.2 | 8.4 | 8.3 | 7.8 | 12.7 | top |  |
| 14 | Evil Eye Pendant (18381) | 3.5 |  |  |  | 3.5 | 4.3 | 3.5 | 6.8 | 5.8 | 7.2 | 12.6 | top, guide |  |
| 15 | Everstaring Abomination Eye (284097) | 2.6 |  |  |  | 2.6 | 12.5 | 2.6 | 3.2 | 3.3 | 2.4 | 2.1 | top |  |
| 16 | Amulet of the Darkmoon (19491) | 6.9 |  |  |  | 6.9 | 7.2 | 6.9 | 9.1 | 8.8 | 8.9 | 12.0 | top, guide |  |
| 17 | Pendant of Celerity (22340) | 1.9 |  |  |  | 1.9 | 11.6 | 1.9 | 2.9 | 2.7 | 3.1 | 4.8 | top |  |
| 18 | Sentimental Locket (276740) | 1.4 |  |  |  | 1.4 | 11.4 | 1.4 | 1.8 | 1.8 | 1.4 | 1.6 | top |  |
| 19 | Shockseed Amulet (278546) | 9.2 |  |  |  | 9.2 | 10.8 | 9.2 | 9.3 | 9.6 | 8.8 | 8.5 | top |  |
| 20 | Prismatic Pendant of Eluding (12048, suffix 1772) | 1.7 |  |  |  | 1.7 | 2.7 | 1.7 | 4.3 | 4.2 | 4.6 | 9.2 | top |  |
| 21 | Verek's Collar (11755) | 2.6 |  |  |  | 2.6 | 4.0 | 2.6 | 5.1 | 4.9 | 5.0 | 9.2 | top, guide |  |
| 22 | Medallion of Grand Marshal Morris (13091) | 2.4 |  |  |  | 2.4 | 3.6 | 2.4 | 5.1 | 4.1 | 4.9 | 8.9 | top |  |
| 23 | Jungle Necklace of Eluding (12046, suffix 1769) | 1.5 |  |  |  | 1.5 | 2.5 | 1.5 | 4.0 | 3.9 | 4.3 | 8.8 | top |  |
| 24 | Scout's Medallion (19534) | 4.8 |  |  |  | 4.8 | 4.8 | 4.8 | 6.6 | 6.5 | 6.2 | 8.6 | top |  |
| 25 | Eskhandar's Collar (18205) | 7.1 |  |  | 1.2 | 8.3 | 8.2 | 8.3 | 8.4 | 8.6 | 8.2 | 7.9 | top |  |
| 26 | Whisperchain Amulet (278453) | 7.4 |  |  |  | 7.4 | 7.4 | 7.4 | 8.0 | 8.4 | 7.2 | 7.2 | top |  |
| 27 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 1.3 |  |  |  | 1.3 | 2.3 | 1.3 | 3.7 | 3.7 | 4.0 | 8.3 | top |  |
| 28 | Swamp Pendant of Eluding (12045, suffix 1767) | 1.3 |  |  |  | 1.3 | 2.3 | 1.3 | 3.7 | 3.7 | 4.0 | 8.3 | top |  |
| 29 | Arctic Pendant of Eluding (12044, suffix 1764) | 1.1 |  |  |  | 1.1 | 2.1 | 1.1 | 3.4 | 3.4 | 3.7 | 7.8 | top |  |
| 30 | Riptide Pendant (278933) | 7.7 |  |  |  | 7.7 | 7.8 | 7.7 | 7.7 | 7.8 | 7.7 | 7.4 | top |  |
| 35 | Artifact Seeker's Pendant (277202) | 5.5 |  |  |  | 5.5 | 5.8 | 5.5 | 6.6 | 6.7 | 6.0 | 7.2 | top |  |
| 36 | Seed of Unreason (278271) | 6.7 |  |  |  | 6.7 | 7.2 | 6.7 | 6.7 | 6.6 | 7.0 | 6.9 | top |  |
| 37 | Lady Maye's Pendant (14558) | 5.7 |  |  |  | 5.7 | 6.9 | 5.7 | 6.3 | 6.6 | 5.4 | 5.2 | top |  |
| 45 | Umbrinoth's Heart (278913) | 5.5 |  |  |  | 5.5 | 6.4 | 5.5 | 6.5 | 6.4 | 5.4 | 5.1 | top |  |
| 46 | Orb of the Darkmoon (19426) | 5.3 |  |  |  | 5.3 | 6.0 | 5.3 | 5.9 | 5.8 | 5.2 | 4.9 | top |  |
| 47 | Emberfury Talisman (12929) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | 5.7 | 6.0 | 5.7 | 5.5 | top |  |
| 48 | Barbed Thorn Necklace (18289) | 4.8 |  |  |  | 4.8 | 5.8 | 4.8 | 5.1 | 5.3 | 4.6 | 4.5 | top |  |
| 52 | Mark of Fordring (15411) | 5.0 |  |  |  | 5.0 | 4.9 | 5.0 | 4.8 | 4.8 | 5.3 | 5.2 | top |  |
| 84 | Lei of Lilies (1315) | 2.2 |  |  |  | 2.2 | 2.2 | 2.2 | 3.1 | 2.8 | 2.3 | 1.9 | unvalued: unmodelled use |  |

## shoulder (49 of 1639 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 6.9 |  |  |  | 6.9 | 28.7 | 6.9 | 7.0 | 7.0 | 6.8 | 6.6 | top |  |
| 2 | Pauldrons of the Hollow God (278431) | 11.7 |  |  |  | 11.7 | 28.0 | 11.7 | 12.2 | 12.5 | 11.1 | 10.6 | top |  |
| 3 | Deepburn Mantle (278946) | 10.2 |  |  |  | 10.2 | 25.4 | 10.2 | 10.2 | 10.5 | 10.1 | 9.7 | top |  |
| 4 | Skyhowl Spaulder (278959) | 11.7 |  |  |  | 11.7 | 25.4 | 11.7 | 11.7 | 11.7 | 11.2 | 10.7 | top |  |
| 5 | Spiritcaller Spaulders (280956) | 19.7 |  |  | 2.0 | 21.7 | 24.8 | 21.7 | 20.9 | 20.0 | 21.0 | 20.0 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 6 | Spaulders of the King's Hunt (278410) | 13.0 |  |  |  | 13.0 | 24.6 | 13.0 | 15.5 | 15.5 | 14.6 | 17.2 | top |  |
| 7 | Dreamless Sky Epaulets (278441) | 8.5 |  |  |  | 8.5 | 23.7 | 8.5 | 9.0 | 9.3 | 8.0 | 7.8 | top |  |
| 8 | Pauldrons of The Five Thunders (227003) | 10.3 |  |  | 1.0 | 11.3 | 22.3 | 11.3 | 11.6 | 11.9 | 10.7 | 10.2 | top |  |
| 9 | Spiritcaller Spaulders (273934) | 17.3 |  |  | 2.0 | 19.3 | 22.1 | 19.3 | 18.6 | 17.7 | 18.8 | 17.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Darkspear Epaulets (272106) | 15.2 |  |  |  | 15.2 | 14.9 | 15.2 | 18.0 | 17.8 | 18.1 | 22.0 | top, guide |  |
| 11 | Doomwarden Spaulders (278987) | 16.6 |  |  |  | 16.6 | 19.9 | 16.6 | 18.0 | 16.0 | 18.3 | 21.0 | top |  |
| 12 | Mantle of the Greatstag (278212) | 11.6 |  |  |  | 11.6 | 13.2 | 11.6 | 15.9 | 14.9 | 15.0 | 20.9 | top |  |
| 13 | Truestrike Shoulders (12927) | 5.4 |  |  |  | 5.4 | 20.4 | 5.4 | 5.5 | 5.6 | 5.0 | 4.7 | top |  |
| 14 | Savage Gladiator Shoulders (277117) | 8.3 |  |  | 1.8 | 10.1 | 20.2 | 10.1 | 10.3 | 10.5 | 9.5 | 8.9 | top |  |
| 15 | Darkspear Pauldrons (272105) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | 15.7 | 15.5 | 15.8 | 19.9 | top |  |
| 16 | Defiler's Chain Pauldrons (20158) | 13.7 |  |  | 1.0 | 14.8 | 15.6 | 14.8 | 17.4 | 17.5 | 16.3 | 19.1 | top, guide |  |
| 17 | Hermit's Pauldron (275737) | 5.8 |  |  |  | 5.8 | 18.8 | 5.8 | 6.2 | 5.7 | 6.0 | 5.4 | top |  |
| 18 | Spaulders of The Five Thunders (227019) | 15.3 |  |  | 1.0 | 16.3 | 18.8 | 16.3 | 15.5 | 14.6 | 15.8 | 15.0 | top |  |
| 19 | Skullforged Pauldrons (278925) | 13.5 |  |  |  | 13.5 | 14.6 | 13.5 | 16.3 | 16.2 | 15.6 | 18.7 | top |  |
| 20 | Spaulders of Lost Paths (278421) | 8.8 |  |  |  | 8.8 | 18.7 | 8.8 | 10.9 | 10.9 | 10.3 | 13.0 | top |  |
| 21 | Twin Fang Mantle (278660) | 11.9 |  |  |  | 11.9 | 17.9 | 11.9 | 13.9 | 13.8 | 13.1 | 15.0 | top |  |
| 22 | Defiler's Leather Shoulders (20194) | 12.4 |  |  | 1.0 | 13.4 | 13.8 | 13.4 | 15.5 | 15.3 | 14.8 | 17.3 | top |  |
| 23 | Wyrmhide Spaulders (12082) | 2.4 |  |  |  | 2.4 | 17.2 | 2.4 | 2.3 | 2.3 | 2.3 | 2.2 | top |  |
| 24 | Spiritcaller Mantle (280962) | 15.7 |  |  | 0.5 | 16.2 | 17.2 | 16.2 | 16.5 | 17.1 | 15.7 | 14.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Defiler's Mail Pauldrons (20203) | 13.5 |  |  | 1.0 | 14.5 | 15.7 | 14.5 | 16.6 | 16.8 | 15.2 | 16.1 | top |  |
| 26 | Stratholme Militia Shoulderguard (18742) | 10.4 |  |  |  | 10.4 | 10.7 | 10.4 | 12.9 | 12.7 | 12.5 | 15.8 | top |  |
| 27 | Defiler's Lizardhide Shoulders (20175) | 12.6 |  |  | 0.7 | 13.3 | 14.3 | 13.3 | 15.0 | 15.1 | 14.0 | 15.5 | top |  |
| 28 | Bone Golem Shoulders (18686) | 10.6 |  |  |  | 10.6 | 11.3 | 10.6 | 12.9 | 12.8 | 12.4 | 15.2 | top, guide |  |
| 29 | Spiritcaller Mantle (276540) | 13.8 |  |  | 0.5 | 14.2 | 15.0 | 14.2 | 14.5 | 15.0 | 13.8 | 13.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 31 | Mantle of Malignant Ascension (279482) | 13.6 |  |  |  | 13.6 | 14.9 | 13.6 | 13.9 | 14.3 | 13.3 | 12.8 | top |  |
| 32 | Spaulders of Containment (287022) | 12.9 |  |  |  | 12.9 | 14.7 | 12.9 | 12.1 | 11.2 | 12.4 | 11.5 | top |  |
| 34 | Shadowcraft Spaulders (16708) | 7.7 |  |  | 0.8 | 8.5 | 10.5 | 8.5 | 10.9 | 10.7 | 10.7 | 14.2 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Wyrmtongue Shoulders (13358) | 8.1 |  |  |  | 8.1 | 8.2 | 8.1 | 10.7 | 10.5 | 10.5 | 14.1 | top |  |
| 36 | Darkspear Shoulderguards (272958) | 12.2 |  |  |  | 12.2 | 14.0 | 12.2 | 12.8 | 13.2 | 11.6 | 11.0 | top |  |
| 38 | Gravesilk Mantle (278942) | 12.1 |  |  |  | 12.1 | 13.3 | 12.1 | 13.1 | 13.7 | 11.5 | 10.6 | top |  |
| 39 | Spaulders of the Unseen (13116) | 7.8 |  |  |  | 7.8 | 8.0 | 7.8 | 10.3 | 10.0 | 10.1 | 13.6 | top |  |
| 41 | Spiritcaller Epaulets (280944) | 11.8 |  |  | 0.2 | 12.0 | 13.2 | 12.0 | 13.2 | 13.1 | 11.6 | 10.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 42 | Sunken Spaulders (278442) | 12.1 |  |  |  | 12.1 | 13.1 | 12.1 | 12.7 | 13.2 | 11.8 | 11.3 | top |  |
| 47 | Beaststalker's Mantle (16679) | 10.1 |  |  | 0.8 | 10.9 | 11.4 | 10.9 | 12.8 | 12.8 | 11.7 | 12.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Pauldrons of Elements (16669) | 9.9 |  |  | 1.0 | 11.0 | 12.9 | 11.0 | 11.8 | 11.8 | 10.4 | 9.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Stormshroud Shoulders (15058) | 7.5 |  |  | 0.3 | 7.8 | 8.5 | 7.8 | 9.5 | 10.0 | 9.4 | 12.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 64 | Spiritcaller Epaulets (273938) | 10.2 |  |  | 0.2 | 10.4 | 11.4 | 10.4 | 11.4 | 11.4 | 10.0 | 9.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 68 | Mantle of The Five Thunders (227011) | 9.1 |  |  | 1.0 | 10.1 | 11.0 | 10.1 | 11.1 | 11.0 | 9.9 | 9.1 | set partner |  |
| 87 | Wildheart Spaulders (16718) | 6.8 |  |  | 1.6 | 8.3 | 9.4 | 8.3 | 9.2 | 9.2 | 8.2 | 7.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Dreadmist Mantle (16701) | 6.9 |  |  | 0.9 | 7.9 | 8.9 | 7.9 | 8.4 | 8.8 | 7.3 | 7.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Magister's Mantle (16689) | 5.8 |  |  | 0.9 | 6.7 | 8.0 | 6.7 | 7.3 | 7.5 | 6.5 | 6.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Defias Enforcer's Shoulderpads (276741) | 7.7 |  |  |  | 7.7 | 7.9 | 7.7 | 7.8 | 8.0 | 7.3 | 6.9 | unvalued: set not in the sim |  |
| 131 | Devout Mantle (16695) | 4.8 |  |  | 0.9 | 5.8 | 6.9 | 5.8 | 6.7 | 6.6 | 5.9 | 5.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Twilight Cultist Mantle (20406) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | 0.7 | unvalued: set not in the sim |  |

## back (37 of 1462 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 6.5 |  |  |  | 6.5 | 19.4 | 6.5 | 6.7 | 6.8 | 6.0 | 5.7 | top |  |
| 2 | Omenfur Pelt (278962) | 6.0 |  |  |  | 6.0 | 18.8 | 6.0 | 8.1 | 8.0 | 7.8 | 10.7 | top |  |
| 3 | Astral Veil (278539) | 6.5 |  |  |  | 6.5 | 18.4 | 6.5 | 6.9 | 7.1 | 6.1 | 5.9 | top |  |
| 4 | Eskhandar's Pelt (18204) | 7.0 |  |  | 1.2 | 8.3 | 17.9 | 8.3 | 8.3 | 8.5 | 8.1 | 7.8 | top |  |
| 5 | Cloak of the Verdant Conclave (278446) | 13.2 |  |  |  | 13.2 | 16.7 | 13.2 | 13.5 | 11.0 | 14.9 | 17.0 | top, current |  |
| 6 | Cloak of the Unerring (278412) | 6.7 |  |  |  | 6.7 | 16.9 | 6.7 | 7.6 | 7.6 | 7.2 | 8.1 | top |  |
| 7 | Regent's Veil (278550) | 6.3 |  |  |  | 6.3 | 16.7 | 6.3 | 7.7 | 7.6 | 6.6 | 7.9 | top |  |
| 8 | Shifting Cloak (18511) | 5.5 |  |  |  | 5.5 | 6.5 | 5.5 | 9.0 | 9.0 | 9.0 | 14.8 | top, guide |  |
| 9 | Arcanoweave Cloak (272411) | 3.8 |  |  |  | 3.8 | 14.5 | 3.8 | 3.9 | 3.9 | 3.8 | 3.7 | top |  |
| 10 | Stalwart Cloak (272415) | 4.5 |  |  |  | 4.5 | 14.4 | 4.5 | 4.8 | 5.1 | 4.0 | 3.6 | top |  |
| 11 | Howler's Furs (272414) | 4.1 |  |  |  | 4.1 | 14.2 | 4.1 | 4.2 | 4.2 | 3.8 | 3.6 | top |  |
| 12 | Phantom Commander Cloak (278259) | 5.7 |  |  |  | 5.7 | 5.8 | 5.7 | 8.1 | 7.6 | 8.4 | 12.3 | top |  |
| 13 | Shroud of Bygone Thrones (278514) | 8.0 |  |  |  | 8.0 | 8.8 | 8.0 | 9.6 | 9.5 | 8.9 | 10.5 | top |  |
| 14 | Cloak of Flames (3475) | 0.7 |  |  |  | 0.7 | 10.5 | 0.7 | 0.7 | 0.7 | 0.7 | 0.6 | top |  |
| 15 | Cloak of Wild Majesty (280205) | 8.5 |  |  |  | 8.5 | 10.2 | 8.5 | 9.3 | 9.4 | 8.4 | 7.9 | top |  |
| 16 | Drape of the Black March (278917) | 9.3 |  |  |  | 9.3 | 9.3 | 9.3 | 9.3 | 9.6 | 9.4 | 9.0 | top |  |
| 17 | Shadow Prowler's Cloak (22269) | 5.4 |  |  |  | 5.4 | 5.4 | 5.4 | 7.2 | 7.1 | 7.0 | 9.5 | top |  |
| 18 | Cape of the Black Baron (13340) | 4.8 |  |  |  | 4.8 | 5.0 | 4.8 | 6.3 | 5.9 | 6.5 | 9.0 | top |  |
| 19 | Sapphiron Drape (17078) | 8.0 |  |  |  | 8.0 | 8.9 | 8.0 | 8.3 | 8.6 | 7.8 | 7.6 | top |  |
| 20 | Drape of the Black Thorn (278215) | 8.6 |  |  |  | 8.6 | 8.6 | 8.6 | 8.7 | 8.9 | 8.4 | 8.0 | top |  |
| 21 | Cloak of the Tidemistress (276737) | 3.9 |  |  |  | 3.9 | 8.9 | 3.9 | 4.2 | 4.5 | 3.4 | 3.1 | top |  |
| 22 | Blisterbane Wrap (12552) | 4.2 |  |  |  | 4.2 | 4.3 | 4.2 | 6.1 | 5.9 | 5.9 | 8.5 | top |  |
| 23 | Redoubt Cloak (18495) | 4.3 |  |  |  | 4.3 | 5.2 | 4.3 | 6.4 | 5.9 | 5.7 | 8.3 | top, guide |  |
| 24 | Blackveil Cape (11626) | 4.1 |  |  |  | 4.1 | 4.2 | 4.1 | 5.7 | 5.2 | 5.9 | 8.1 | top |  |
| 25 | Stoneskin Gargoyle Cape (13397) | 6.6 |  |  |  | 6.6 | 6.8 | 6.6 | 7.7 | 7.7 | 7.0 | 8.1 | top, guide |  |
| 26 | Pale Moon Cloak (18734) | 4.7 |  |  |  | 4.7 | 8.0 | 4.7 | 5.4 | 5.6 | 4.3 | 4.3 | top |  |
| 27 | Shroud of Arcane Mastery (22330) | 5.4 |  |  |  | 5.4 | 7.9 | 5.4 | 5.9 | 6.0 | 4.8 | 4.6 | top |  |
| 28 | Dark Phantom Cape (13122) | 3.4 |  |  |  | 3.4 | 3.5 | 3.4 | 5.3 | 4.8 | 5.4 | 7.8 | top |  |
| 29 | Fel Cape (279269) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | 7.3 | 7.7 | 6.9 | 6.5 | top |  |
| 30 | Predator's Shroud (287044) | 5.8 |  |  |  | 5.8 | 5.9 | 5.8 | 7.0 | 7.0 | 6.3 | 7.6 | top |  |
| 32 | Adventurer's Cape of Agility (10258, suffix 267) | 3.4 |  |  |  | 3.4 | 3.4 | 3.4 | 4.9 | 4.6 | 5.1 | 7.6 | top |  |
| 38 | Chromatic Cloak (18509) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | 7.2 | 7.5 | 6.4 | 6.4 | top |  |
| 39 | Windserpent Scaled Cloak (284866) | 2.3 |  |  |  | 2.3 | 7.2 | 2.3 | 3.4 | 3.2 | 3.5 | 5.2 | top |  |
| 47 | Cloak of Earth and Sky (279270) | 6.1 |  |  |  | 6.1 | 6.7 | 6.1 | 7.1 | 7.0 | 6.0 | 5.5 | top |  |
| 48 | Deathguard's Cloak (20068) | 6.0 |  |  |  | 6.0 | 6.4 | 6.0 | 6.7 | 6.7 | 6.2 | 6.9 | top |  |
| 50 | The Emperor's New Cape (11930) | 5.2 |  |  |  | 5.2 | 5.3 | 5.2 | 6.4 | 6.6 | 5.6 | 6.7 | guide |  |
| 61 | Regal Direhorn Drape (280045) | 5.6 |  |  |  | 5.6 | 6.3 | 5.6 | 5.8 | 5.9 | 5.2 | 5.0 | top |  |

## chest (43 of 2525 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 15.7 |  |  |  | 15.7 | 37.0 | 15.7 | 18.5 | 16.6 | 20.2 | 26.1 | top |  |
| 2 | Blightbark Hauberk (278251) | 14.6 |  |  |  | 14.6 | 32.0 | 14.6 | 15.7 | 15.7 | 14.3 | 13.3 | top |  |
| 3 | Ritualforged Breastplate (280210) | 18.6 |  |  |  | 18.6 | 30.4 | 18.6 | 19.0 | 19.3 | 17.7 | 16.8 | top |  |
| 4 | Robe of Withered Boughs (278236) | 9.1 |  |  |  | 9.1 | 30.3 | 9.1 | 9.5 | 9.8 | 8.7 | 8.4 | top |  |
| 5 | Cuirass of the Broken Oath (278275) | 22.6 |  |  |  | 22.6 | 23.1 | 22.6 | 25.9 | 26.0 | 25.3 | 28.8 | top, current |  |
| 6 | Vest of the Lightless Sky (278509) | 17.4 |  |  |  | 17.4 | 27.2 | 17.4 | 19.2 | 19.0 | 19.4 | 21.8 | top |  |
| 7 | Wildfang Chainmail (278544) | 16.2 |  |  |  | 16.2 | 27.1 | 16.2 | 19.2 | 19.2 | 18.2 | 21.3 | top |  |
| 8 | Furbolg Rib Protector (280084) | 11.5 |  |  |  | 11.5 | 26.3 | 11.5 | 13.8 | 13.7 | 13.2 | 15.9 | top, guide |  |
| 9 | Dreambound Husk (278429) | 15.6 |  |  |  | 15.6 | 17.8 | 15.6 | 20.2 | 18.7 | 19.7 | 26.2 | top |  |
| 10 | Tunic of the Restless (278449) | 13.2 |  |  |  | 13.2 | 26.1 | 13.2 | 17.2 | 17.1 | 16.0 | 21.0 | top |  |
| 11 | Spiritcaller Armor (280955) | 21.5 |  |  | 2.0 | 23.6 | 25.2 | 23.6 | 23.9 | 24.3 | 22.9 | 21.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Robes of Dark Summons (280057) | 6.8 |  |  |  | 6.8 | 25.2 | 6.8 | 7.1 | 7.4 | 6.3 | 6.0 | top |  |
| 13 | Warhide Vest (278973) | 18.5 |  |  |  | 18.5 | 19.6 | 18.5 | 22.2 | 22.2 | 21.0 | 25.0 | top |  |
| 14 | Breastplate of Bloodthirst (12757) | 14.5 |  |  |  | 14.5 | 24.7 | 14.5 | 17.8 | 17.5 | 17.2 | 21.6 | top |  |
| 15 | Onyxia Scale Breastplate (15141) | 20.9 |  |  |  | 20.9 | 21.7 | 20.9 | 23.3 | 22.8 | 22.6 | 23.8 | top |  |
| 16 | Dawn Armor (252483) | 12.9 |  |  |  | 12.9 | 22.4 | 12.9 | 16.5 | 15.9 | 17.5 | 23.4 | top |  |
| 17 | Savage Gladiator Chain (11726) | 18.7 |  |  | 1.8 | 20.4 | 20.4 | 20.4 | 21.8 | 21.9 | 21.7 | 23.2 | top, guide |  |
| 18 | Chain of the Dark Elder (278314) | 18.4 |  |  |  | 18.4 | 20.5 | 18.4 | 20.4 | 19.8 | 20.5 | 23.1 | top |  |
| 19 | Spiritcaller Embrace (280961) | 20.0 |  |  | 0.5 | 20.5 | 21.9 | 20.5 | 21.4 | 21.7 | 20.0 | 18.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Ogre Forged Hauberk (18530) | 16.9 |  |  |  | 16.9 | 17.2 | 16.9 | 19.1 | 19.0 | 18.9 | 21.5 | top, guide |  |
| 21 | Breastplate of the Drowned Moon (278931) | 20.0 |  |  |  | 20.0 | 21.5 | 20.0 | 20.2 | 20.7 | 19.7 | 18.7 | top |  |
| 22 | Chain of The Five Thunders (227024) | 18.9 |  |  | 1.0 | 19.9 | 21.4 | 19.9 | 20.2 | 20.6 | 19.5 | 18.6 | top |  |
| 23 | Vest of The Five Thunders (227004) | 15.6 |  |  | 1.0 | 16.6 | 20.9 | 16.6 | 17.9 | 17.8 | 16.0 | 15.0 | top |  |
| 24 | Cutthroat Chestguard (276739) | 10.6 |  |  |  | 10.6 | 20.9 | 10.6 | 10.8 | 11.1 | 9.8 | 9.1 | top |  |
| 25 | Beaststalker's Tunic (16674) | 15.1 |  |  | 0.8 | 15.9 | 16.8 | 15.9 | 18.8 | 18.6 | 17.9 | 20.7 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Timbermaw Tunic (252484) | 14.1 |  |  |  | 14.1 | 14.5 | 14.1 | 15.6 | 14.9 | 16.5 | 19.2 | top |  |
| 27 | Shadowcraft Tunic (16721) | 10.1 |  |  | 0.8 | 10.8 | 18.8 | 10.8 | 14.4 | 13.7 | 13.8 | 17.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Starshaper Vestments (278307) | 16.5 |  |  |  | 16.5 | 18.3 | 16.5 | 16.9 | 17.4 | 16.1 | 15.5 | top |  |
| 29 | Scales of the Devourer (282027) | 15.7 |  |  |  | 15.7 | 16.7 | 15.7 | 17.3 | 17.3 | 16.6 | 18.3 | top |  |
| 33 | Vest of Elements (16666) | 14.2 |  |  | 1.0 | 15.2 | 18.0 | 15.2 | 15.7 | 16.1 | 14.4 | 13.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Tunic of The Five Thunders (227016) | 15.7 |  |  | 1.0 | 16.7 | 17.6 | 16.7 | 17.8 | 17.8 | 16.7 | 15.6 | top |  |
| 36 | Spiritcaller Breastplate (280950) | 15.8 |  |  | 0.2 | 16.0 | 17.6 | 16.0 | 17.6 | 17.6 | 15.5 | 14.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 49 | Bloodmail Hauberk (14611) | 11.5 |  |  | 1.2 | 12.7 | 14.8 | 12.7 | 15.2 | 15.6 | 14.1 | 16.3 | set partner |  |
| 52 | Defias Enforcer's Chest (287020) | 10.5 |  |  |  | 10.5 | 10.9 | 10.5 | 12.9 | 12.6 | 12.7 | 16.1 | unvalued: set not in the sim |  |
| 72 | Stormshroud Armor (15056) | 9.0 |  |  | 0.3 | 9.3 | 9.6 | 9.3 | 10.6 | 10.8 | 11.6 | 14.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 91 | Dreadmist Robe (16700) | 9.0 |  |  | 0.9 | 9.9 | 12.5 | 9.9 | 11.3 | 11.4 | 9.4 | 8.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Wildheart Vest (16706) | 8.2 |  |  | 1.6 | 9.8 | 10.9 | 9.8 | 11.4 | 11.1 | 9.9 | 9.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | The Postmaster's Tunic (13388) | 8.7 |  |  | 1.1 | 9.8 | 11.4 | 9.8 | 10.9 | 11.0 | 9.6 | 9.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 115 | Magister's Robes (16688) | 8.1 |  |  | 0.9 | 9.0 | 10.7 | 9.0 | 10.1 | 10.2 | 8.9 | 8.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Cadaverous Armor (14637) | 8.4 |  |  | 0.2 | 8.6 | 9.8 | 8.6 | 9.5 | 9.4 | 9.1 | 10.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 124 | Devout Robe (16690) | 7.8 |  |  | 0.9 | 8.7 | 10.1 | 8.7 | 10.2 | 10.1 | 8.7 | 8.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Dragonscale Breastplate (8367) | 7.5 |  |  |  | 7.5 | 7.6 | 7.5 | 8.1 | 8.4 | 7.0 | 6.6 | unvalued: unmodelled use |  |
| 240 | Twilight Cultist Robe (20407) | 1.1 |  |  |  | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | 1.1 | 1.0 | unvalued: set not in the sim |  |

## wrist (44 of 1496 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 10.2 |  |  |  | 10.2 | 22.1 | 10.2 | 11.6 | 11.5 | 11.2 | 12.7 | top |  |
| 2 | Nightwarden Bindings (278977) | 6.9 |  |  |  | 6.9 | 21.6 | 6.9 | 9.0 | 8.9 | 8.7 | 11.7 | top |  |
| 3 | Kindred Bands (278499) | 10.2 |  |  |  | 10.2 | 20.5 | 10.2 | 12.5 | 12.5 | 11.9 | 14.7 | top, current |  |
| 4 | Dreamsap Wristguards (278542) | 5.6 |  |  |  | 5.6 | 16.3 | 5.6 | 6.5 | 6.3 | 5.7 | 5.3 | top |  |
| 5 | Stillwind's Bindings (278502) | 6.3 |  |  |  | 6.3 | 16.2 | 6.3 | 8.1 | 8.1 | 7.7 | 10.0 | top |  |
| 6 | Moonwake Bands (278210) | 4.8 |  |  |  | 4.8 | 15.1 | 4.8 | 5.6 | 5.4 | 4.8 | 4.4 | top |  |
| 7 | Slashclaw Bracers (13211) | 5.0 |  |  |  | 5.0 | 14.9 | 5.0 | 6.3 | 6.0 | 5.8 | 6.5 | top, guide |  |
| 8 | Time-Forgotten Bindings (287041) | 4.8 |  |  |  | 4.8 | 14.7 | 4.8 | 5.3 | 5.4 | 4.5 | 4.0 | top |  |
| 9 | Blackmist Armguards (12966) | 4.7 |  |  |  | 4.7 | 14.7 | 4.7 | 5.3 | 5.5 | 4.2 | 4.1 | top |  |
| 10 | Astral Bindings (278300) | 11.5 |  |  |  | 11.5 | 13.8 | 11.5 | 12.4 | 11.0 | 12.5 | 14.3 | top |  |
| 11 | Bracers of Elsewhere (278943) | 10.0 |  |  |  | 10.0 | 13.4 | 10.0 | 10.4 | 10.5 | 9.2 | 8.8 | top |  |
| 12 | Bracers of Unending Watch (278978) | 11.2 |  |  |  | 11.2 | 13.1 | 11.2 | 11.7 | 12.1 | 10.8 | 10.3 | top |  |
| 13 | Forest Stalker's Bracers (19587) | 7.9 |  |  |  | 7.9 | 8.2 | 7.9 | 10.0 | 9.7 | 9.9 | 12.9 | top |  |
| 14 | Black Court Bindings (279047) | 2.9 |  |  |  | 2.9 | 12.7 | 2.9 | 3.1 | 3.3 | 2.5 | 2.3 | top |  |
| 15 | Vambraces of Echoing Stone (279494) | 11.9 |  |  |  | 11.9 | 12.6 | 11.9 | 11.9 | 12.1 | 11.7 | 11.2 | top |  |
| 16 | Sky-Shorn Bracers (278473) | 8.2 |  |  |  | 8.2 | 8.8 | 8.2 | 10.0 | 9.9 | 9.7 | 11.9 | top |  |
| 17 | Bands of the Abyss (278435) | 7.1 |  |  |  | 7.1 | 7.3 | 7.1 | 9.0 | 8.7 | 8.8 | 11.5 | top |  |
| 18 | Forest Stalker's Bracers (19589) | 6.9 |  |  |  | 6.9 | 7.1 | 6.9 | 8.8 | 8.5 | 8.7 | 11.4 | top |  |
| 19 | Bracers of Natural Order (278458) | 10.0 |  |  |  | 10.0 | 11.2 | 10.0 | 10.3 | 10.4 | 9.5 | 9.1 | top |  |
| 20 | Bracers of the Unmade King (280208) | 8.3 |  |  |  | 8.3 | 11.0 | 8.3 | 8.9 | 9.1 | 7.7 | 7.4 | top |  |
| 21 | Beaststalker's Bindings (16681) | 6.5 |  |  | 0.8 | 7.3 | 7.4 | 7.3 | 9.0 | 8.9 | 8.8 | 11.0 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Bindings of The Five Thunders (227001) | 7.6 |  |  | 1.0 | 8.6 | 10.9 | 8.6 | 8.9 | 9.1 | 8.0 | 7.7 | top |  |
| 23 | Snowdrift Bindings (278321) | 9.8 |  |  |  | 9.8 | 10.7 | 9.8 | 10.3 | 10.6 | 9.4 | 8.9 | top |  |
| 24 | Blackmaw Bindings (287030) | 6.3 |  |  |  | 6.3 | 6.6 | 6.3 | 7.9 | 7.5 | 8.0 | 10.1 | top |  |
| 25 | Bands of The Five Thunders (227017) | 7.9 |  |  | 1.0 | 8.9 | 9.9 | 8.9 | 9.2 | 9.4 | 8.5 | 8.2 | top |  |
| 26 | Shadowcraft Bracers (16710) | 5.2 |  |  | 0.8 | 6.0 | 6.0 | 6.0 | 7.6 | 7.5 | 7.5 | 9.8 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Bindings of Elements (16671) | 5.2 |  |  | 1.0 | 6.3 | 9.8 | 6.3 | 7.0 | 6.9 | 6.3 | 5.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Tranquil Wristguards (279256) | 8.8 |  |  |  | 8.8 | 9.7 | 8.8 | 9.2 | 9.3 | 8.3 | 7.8 | top, guide |  |
| 29 | Stormroot Bindings (278213) | 8.5 |  |  |  | 8.5 | 9.6 | 8.5 | 9.0 | 9.1 | 8.3 | 7.8 | top |  |
| 30 | Satyrhide Armbands (270125) | 5.8 |  |  |  | 5.8 | 6.2 | 5.8 | 7.4 | 7.1 | 7.4 | 9.6 | top |  |
| 31 | Deepfury Bracers (13120) | 5.1 |  |  |  | 5.1 | 5.3 | 5.1 | 6.8 | 6.5 | 6.8 | 9.2 | top |  |
| 32 | Pyremail Wristguards of Agility (11765, suffix 267) | 4.9 |  |  |  | 4.9 | 5.0 | 4.9 | 6.4 | 6.1 | 6.7 | 9.0 | top |  |
| 33 | Masterwork Bracers of Agility (10265, suffix 267) | 4.9 |  |  |  | 4.9 | 4.9 | 4.9 | 6.4 | 6.1 | 6.6 | 8.9 | top |  |
| 34 | Triumphant Bracers of Agility (15679, suffix 267) | 4.9 |  |  |  | 4.9 | 4.9 | 4.9 | 6.3 | 6.1 | 6.6 | 8.9 | top |  |
| 41 | Windtalker's Wristguards (19582) | 7.7 |  |  |  | 7.7 | 8.6 | 7.7 | 8.3 | 8.0 | 7.5 | 7.1 | top |  |
| 43 | Lordly Armguards (13135) | 7.0 |  |  |  | 7.0 | 7.5 | 7.0 | 8.4 | 8.1 | 7.7 | 8.5 | top |  |
| 45 | Spiritbound Wristguards (278257) | 7.3 |  |  |  | 7.3 | 8.1 | 7.3 | 8.4 | 8.1 | 7.3 | 6.7 | top |  |
| 49 | Rubicund Armguards (11679) | 6.6 |  |  |  | 6.6 | 6.8 | 6.6 | 7.8 | 7.9 | 7.0 | 8.0 | guide |  |
| 55 | Rootsilk Cuffs (279511) | 7.1 |  |  |  | 7.1 | 8.0 | 7.1 | 7.6 | 7.9 | 6.6 | 6.2 | top |  |
| 57 | Bracers of The Five Thunders (227009) | 6.0 |  |  | 1.0 | 7.0 | 7.7 | 7.0 | 7.8 | 7.7 | 7.0 | 6.4 | set partner |  |
| 82 | Magister's Bindings (16683) | 4.1 |  |  | 0.9 | 5.0 | 6.7 | 5.0 | 5.8 | 5.7 | 4.9 | 4.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Wildheart Bracers (16714) | 3.9 |  |  | 1.6 | 5.5 | 6.4 | 5.5 | 5.7 | 5.7 | 5.4 | 5.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Dreadmist Bracers (16703) | 4.5 |  |  | 0.9 | 5.4 | 6.1 | 5.4 | 6.1 | 6.2 | 5.2 | 5.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Devout Bracers (16697) | 3.5 |  |  | 0.9 | 4.4 | 5.0 | 4.4 | 5.2 | 5.1 | 4.5 | 4.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (51 of 1768 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 10.9 |  |  |  | 10.9 | 31.5 | 10.9 | 11.4 | 11.8 | 10.5 | 10.1 | top |  |
| 2 | Storm Gauntlets (12632) | 7.0 | 13.9 |  |  | 20.9 | 31.4 | 20.9 | 20.9 | 21.1 | 20.6 | 20.2 | top |  |
| 3 | Legionmaster's Handgrips (278988) | 14.6 |  |  |  | 14.6 | 28.8 | 14.6 | 14.5 | 14.8 | 14.0 | 13.3 | top |  |
| 4 | Talons of the Iron Raven (279503) | 20.2 |  |  |  | 20.2 | 24.5 | 20.2 | 21.1 | 17.9 | 23.0 | 26.5 | top, current |  |
| 5 | Gloves of Bitter Service (278464) | 12.8 |  |  |  | 12.8 | 26.4 | 12.8 | 14.7 | 12.8 | 15.0 | 18.4 | top |  |
| 6 | Thunderwake Handguards (278510) | 11.2 |  |  |  | 11.2 | 26.1 | 11.2 | 11.6 | 12.0 | 10.4 | 9.8 | top |  |
| 7 | Spiritcaller Grips (280952) | 12.8 |  |  | 2.0 | 14.8 | 26.1 | 14.8 | 15.1 | 15.3 | 14.2 | 13.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Spiritcaller Grips (273933) | 11.0 |  |  | 2.0 | 13.1 | 23.1 | 13.1 | 13.3 | 13.5 | 12.5 | 12.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Spiritcaller Gloves (280958) | 11.2 |  |  | 0.5 | 11.7 | 22.7 | 11.7 | 12.8 | 12.8 | 11.4 | 10.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Voone's Vice Grips (13963) | 7.8 |  |  |  | 7.8 | 22.6 | 7.8 | 8.9 | 9.1 | 8.2 | 9.3 | top, guide |  |
| 11 | Skyfury Gauntlets (20133) | 11.2 |  |  |  | 11.2 | 21.1 | 11.2 | 11.1 | 11.5 | 10.9 | 10.2 | top |  |
| 12 | Longwatch Handguards (278205) | 13.6 |  |  |  | 13.6 | 13.9 | 13.6 | 16.4 | 16.0 | 16.9 | 21.1 | top |  |
| 13 | Gauntlets of The Five Thunders (227006) | 9.0 |  |  | 1.0 | 10.0 | 20.9 | 10.0 | 10.8 | 10.9 | 9.7 | 9.1 | top |  |
| 14 | Spiritcaller Gloves (276539) | 9.7 |  |  | 0.5 | 10.2 | 20.1 | 10.2 | 11.1 | 11.1 | 9.9 | 9.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Mooncrusher Handguards (278924) | 16.1 |  |  |  | 16.1 | 19.1 | 16.1 | 17.3 | 15.5 | 17.5 | 19.9 | top |  |
| 16 | Gloves of Stolen Divinity (280209) | 13.6 |  |  |  | 13.6 | 13.5 | 13.6 | 15.9 | 15.6 | 16.0 | 19.3 | top |  |
| 17 | Starbreaker Gauntlets (278496) | 17.1 |  |  |  | 17.1 | 18.6 | 17.1 | 17.2 | 17.3 | 16.9 | 16.2 | top |  |
| 18 | Raider Gloves (272099) | 11.3 |  |  |  | 11.3 | 11.6 | 11.3 | 14.4 | 14.0 | 14.0 | 18.2 | top |  |
| 19 | Felclaw Gauntlets (278655) | 12.8 |  |  |  | 12.8 | 13.5 | 12.8 | 15.6 | 15.5 | 14.7 | 17.9 | top |  |
| 20 | Mourning Handguards (279257) | 12.8 |  |  |  | 12.8 | 13.6 | 12.8 | 15.6 | 15.6 | 14.5 | 17.5 | top, guide |  |
| 21 | Mirewoven Mitts (278413) | 4.8 |  |  |  | 4.8 | 17.2 | 4.8 | 5.9 | 5.8 | 4.8 | 4.3 | top |  |
| 22 | Gauntlets of Elements (16672) | 6.1 |  |  | 1.0 | 7.2 | 16.7 | 7.2 | 8.1 | 7.7 | 7.4 | 6.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Quickdraw Gloves (18377) | 7.8 |  |  |  | 7.8 | 9.7 | 7.8 | 11.5 | 10.9 | 11.2 | 16.7 | top |  |
| 24 | Grips of Influence (278552) | 11.0 |  |  |  | 11.0 | 16.4 | 11.0 | 11.8 | 11.8 | 10.2 | 10.0 | top |  |
| 25 | Godhunter Grips (278390) | 10.9 |  |  |  | 10.9 | 16.3 | 10.9 | 13.1 | 12.9 | 12.7 | 15.5 | top |  |
| 26 | Gauntlets of Accuracy (18349) | 6.2 |  |  |  | 6.2 | 16.1 | 6.2 | 8.3 | 7.6 | 8.3 | 10.3 | top |  |
| 27 | Dreadmist Wraps (16705) | 4.5 |  |  | 0.9 | 5.5 | 15.7 | 5.5 | 6.6 | 6.5 | 5.4 | 5.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Raider Gloves (272100) | 9.6 |  |  |  | 9.6 | 9.9 | 9.6 | 12.2 | 11.9 | 11.9 | 15.5 | top |  |
| 29 | Gauntlets of Deftness (22410) | 10.6 |  |  |  | 10.6 | 10.9 | 10.6 | 12.9 | 12.7 | 12.4 | 15.3 | top, guide |  |
| 32 | Stormshroud Gloves (21278) | 4.9 |  |  | 0.3 | 5.2 | 14.7 | 5.2 | 5.0 | 5.1 | 5.4 | 5.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 34 | Raider Handguards (272101) | 12.8 |  |  |  | 12.8 | 14.4 | 12.8 | 13.3 | 13.7 | 12.0 | 11.3 | top |  |
| 35 | Soulwake Gauntlets (278438) | 13.3 |  |  |  | 13.3 | 13.7 | 13.3 | 14.3 | 14.3 | 13.2 | 12.2 | top |  |
| 36 | Desertstalkers's Gauntlets (20713) | 10.4 |  |  |  | 10.4 | 11.0 | 10.4 | 12.5 | 12.6 | 11.7 | 13.9 | top |  |
| 37 | Fists of The Five Thunders (227022) | 12.2 |  |  | 1.0 | 13.2 | 13.8 | 13.2 | 13.3 | 13.5 | 13.0 | 12.4 | top |  |
| 38 | Grips of Tortured Worlds (278923) | 12.9 |  |  |  | 12.9 | 13.8 | 12.9 | 12.7 | 13.7 | 12.3 | 12.0 | top |  |
| 39 | Gloves of Unbound Thought (279485) | 12.4 |  |  |  | 12.4 | 13.6 | 12.4 | 12.9 | 13.3 | 12.2 | 11.7 | top |  |
| 40 | Plaguebat Fur Gloves (18744) | 7.5 |  |  |  | 7.5 | 8.1 | 7.5 | 10.6 | 10.3 | 9.6 | 13.4 | top |  |
| 41 | Spiritcaller Gauntlets (280949) | 11.5 |  |  | 0.2 | 11.7 | 13.3 | 11.7 | 12.4 | 12.8 | 11.0 | 10.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 42 | Gloves of Flourishing Grace (278407) | 12.0 |  |  |  | 12.0 | 12.7 | 12.0 | 12.6 | 13.2 | 11.4 | 10.9 | top |  |
| 43 | Beaststalker's Gloves (16676) | 9.0 |  |  | 0.8 | 9.8 | 10.4 | 9.8 | 12.1 | 11.8 | 11.3 | 13.1 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Bloodmail Gauntlets (14615) | 11.2 |  |  | 1.2 | 12.4 | 12.9 | 12.4 | 12.6 | 12.8 | 12.3 | 11.7 | top |  |
| 45 | Savage Gladiator Grips (11730) | 9.6 |  |  | 1.8 | 11.3 | 12.1 | 11.3 | 12.7 | 12.8 | 11.8 | 12.9 | top |  |
| 47 | Gemcutter's Grips (278918) | 12.5 |  |  |  | 12.5 | 12.7 | 12.5 | 12.5 | 12.5 | 12.4 | 11.7 | top |  |
| 55 | Shadowcraft Gloves (16712) | 7.5 |  |  | 0.8 | 8.3 | 8.5 | 8.3 | 10.4 | 9.9 | 9.9 | 11.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Spiritcaller Gauntlets (273937) | 9.9 |  |  | 0.2 | 10.1 | 11.5 | 10.1 | 10.7 | 11.1 | 9.5 | 9.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 70 | Scalegut Clenchers (275616) | 9.0 |  |  |  | 9.0 | 9.1 | 9.0 | 10.4 | 10.6 | 9.5 | 10.8 | guide |  |
| 82 | Grasp of The Five Thunders (227014) | 7.8 |  |  | 1.0 | 8.8 | 9.7 | 8.8 | 10.0 | 9.7 | 8.9 | 8.1 | set partner |  |
| 128 | Cadaverous Gloves (14640) | 6.6 |  |  | 0.2 | 6.8 | 7.4 | 6.8 | 6.9 | 6.9 | 6.5 | 6.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 135 | Magister's Gloves (16684) | 5.1 |  |  | 0.9 | 6.0 | 7.0 | 6.0 | 7.2 | 6.9 | 6.2 | 5.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Devout Gloves (16692) | 4.4 |  |  | 0.9 | 5.3 | 6.0 | 5.3 | 6.5 | 6.2 | 5.6 | 5.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 150 | Wildheart Gloves (16717) | 3.4 |  |  | 1.6 | 4.9 | 5.6 | 4.9 | 6.1 | 5.5 | 5.6 | 5.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (45 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 11.9 |  |  |  | 11.9 | 13.4 | 11.9 | 17.8 | 16.2 | 17.6 | 26.6 | top |  |
| 2 | Wildkeeper's Cord (278204) | 7.7 |  |  |  | 7.7 | 23.5 | 7.7 | 8.7 | 9.1 | 7.5 | 7.0 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 13.7 |  |  |  | 13.7 | 23.1 | 13.7 | 14.1 | 14.3 | 13.1 | 12.4 | top |  |
| 4 | Waistband of Ala'ro (278320) | 11.6 |  |  |  | 11.6 | 22.8 | 11.6 | 12.2 | 12.6 | 10.8 | 10.2 | top |  |
| 5 | Lover's Guile (278965) | 10.5 |  |  |  | 10.5 | 22.5 | 10.5 | 12.9 | 12.7 | 12.4 | 15.6 | top |  |
| 6 | Darklash Girdle (278951) | 15.8 |  |  |  | 15.8 | 16.2 | 15.8 | 18.5 | 18.5 | 18.0 | 21.1 | top, current |  |
| 7 | Moonsplitter Cord (278308) | 10.9 |  |  |  | 10.9 | 20.9 | 10.9 | 13.5 | 13.2 | 14.0 | 17.8 | top |  |
| 8 | Girdle of The Five Thunders (227018) | 9.0 |  |  | 1.0 | 10.0 | 20.9 | 10.0 | 10.4 | 10.5 | 9.6 | 9.1 | top |  |
| 9 | Belt of Endless Marches (278256) | 12.0 |  |  |  | 12.0 | 12.7 | 12.0 | 15.6 | 15.0 | 15.0 | 19.1 | top |  |
| 10 | Webwoven Sash (278659) | 7.6 |  |  |  | 7.6 | 18.6 | 7.6 | 8.3 | 8.7 | 7.1 | 6.8 | top |  |
| 11 | Winterhide Cinch (278616) | 15.7 |  |  |  | 15.7 | 17.6 | 15.7 | 15.1 | 14.4 | 15.5 | 14.8 | top |  |
| 12 | Blackmaw Chain Belt (280067) | 8.4 |  |  |  | 8.4 | 9.5 | 8.4 | 12.0 | 12.1 | 11.7 | 17.3 | top, guide |  |
| 13 | Marksman's Girdle (22232) | 6.9 |  |  |  | 6.9 | 16.7 | 6.9 | 9.2 | 8.8 | 9.4 | 12.6 | top |  |
| 14 | Starcaller Cord (279489) | 13.3 |  |  |  | 13.3 | 16.4 | 13.3 | 13.8 | 14.2 | 12.4 | 11.8 | top |  |
| 15 | Ban'thok Sash (11662) | 5.4 |  |  |  | 5.4 | 16.1 | 5.4 | 5.8 | 6.0 | 5.0 | 4.8 | top |  |
| 16 | Clutch of Andros (13956) | 4.9 |  |  |  | 4.9 | 15.6 | 4.9 | 5.5 | 5.8 | 4.5 | 4.3 | top |  |
| 17 | Girdle of Soothing Winds (278295) | 14.2 |  |  |  | 14.2 | 15.2 | 14.2 | 14.7 | 15.2 | 13.7 | 13.0 | top |  |
| 18 | Vosh'gajin's Strand (13962) | 6.5 |  |  |  | 6.5 | 7.8 | 6.5 | 9.6 | 9.2 | 9.9 | 15.2 | top |  |
| 19 | Grovemender's Cinch (278392) | 13.4 |  |  |  | 13.4 | 14.4 | 13.4 | 13.7 | 14.1 | 13.1 | 12.5 | top |  |
| 20 | Belt of Faded Steps (278416) | 13.6 |  |  |  | 13.6 | 14.4 | 13.6 | 13.9 | 14.1 | 13.3 | 12.7 | top |  |
| 21 | Veilpiercer Girdle (280070) | 6.5 |  |  |  | 6.5 | 7.6 | 6.5 | 10.2 | 9.1 | 9.6 | 14.2 | top |  |
| 22 | Warpwood Binding (18393) | 11.1 |  |  |  | 11.1 | 11.1 | 11.1 | 12.5 | 12.6 | 12.5 | 14.2 | top, guide |  |
| 23 | Bloodmail Belt (14614) | 10.1 |  |  | 1.2 | 11.3 | 12.0 | 11.3 | 12.8 | 12.7 | 12.3 | 13.9 | top |  |
| 24 | Cord of The Five Thunders (227008) | 11.5 |  |  | 1.0 | 12.5 | 13.2 | 12.5 | 12.7 | 13.1 | 12.3 | 11.7 | top |  |
| 25 | Belt of the Trickster (22325) | 7.3 |  |  |  | 7.3 | 7.3 | 7.3 | 9.7 | 9.5 | 9.5 | 13.0 | top |  |
| 26 | Sash of the Grand Hunt (22207) | 9.1 |  |  |  | 9.1 | 9.5 | 9.1 | 11.0 | 11.0 | 10.3 | 12.4 | top |  |
| 27 | Might of the Timbermaw (19044) | 8.7 |  |  |  | 8.7 | 9.2 | 8.7 | 10.3 | 9.9 | 10.1 | 12.2 | top |  |
| 28 | Windseeker's Belt (272410) | 10.9 |  |  |  | 10.9 | 12.0 | 10.9 | 10.9 | 10.9 | 10.5 | 10.0 | top |  |
| 29 | Foresight Girdle of Agility (13387, suffix 362) | 6.6 |  |  |  | 6.6 | 6.7 | 6.6 | 8.6 | 8.2 | 8.9 | 12.0 | top |  |
| 30 | Defiler's Mail Girdle (20195) | 10.2 |  |  | 1.0 | 11.3 | 11.8 | 11.3 | 11.6 | 12.0 | 11.1 | 10.5 | top |  |
| 36 | Belt of the Archmage (18405) | 10.7 |  |  |  | 10.7 | 11.7 | 10.7 | 11.0 | 11.4 | 10.6 | 10.2 | top |  |
| 37 | Scalegut Belt (275617) | 8.9 |  |  |  | 8.9 | 9.0 | 8.9 | 10.6 | 10.7 | 9.8 | 11.7 | guide |  |
| 38 | Shadowcraft Belt (16713) | 7.3 |  |  | 0.8 | 8.1 | 8.4 | 8.1 | 10.3 | 9.7 | 9.8 | 11.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Defiler's Chain Girdle (20150) | 10.5 |  |  | 1.0 | 11.5 | 11.6 | 11.5 | 11.4 | 11.5 | 11.3 | 10.8 | top |  |
| 40 | Sash of The Five Thunders (227010) | 9.6 |  |  | 1.0 | 10.6 | 11.3 | 10.6 | 11.5 | 11.5 | 10.6 | 9.8 | top |  |
| 41 | Beaststalker's Belt (16680) | 8.1 |  |  | 0.8 | 9.0 | 9.7 | 9.0 | 10.8 | 10.3 | 10.2 | 11.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Frostwolf Mail Belt (19088) | 8.8 |  |  |  | 8.8 | 9.5 | 8.8 | 10.5 | 10.6 | 9.7 | 11.4 | guide |  |
| 46 | Cord of Elements (16673) | 8.1 |  |  | 1.0 | 9.2 | 11.2 | 9.2 | 9.9 | 9.7 | 9.0 | 8.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Defiler's Leather Girdle (20190) | 9.2 |  |  | 1.0 | 10.2 | 10.3 | 10.2 | 10.1 | 10.1 | 10.2 | 9.7 | set partner |  |
| 63 | Defiler's Lizardhide Girdle (20171) | 9.0 |  |  | 0.7 | 9.6 | 10.1 | 9.6 | 9.9 | 10.2 | 9.6 | 9.1 | set partner |  |
| 97 | Dreadmist Belt (16702) | 6.0 |  |  | 0.9 | 7.0 | 8.4 | 7.0 | 7.9 | 7.8 | 6.8 | 6.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Wildheart Belt (16716) | 5.8 |  |  | 1.6 | 7.3 | 8.3 | 7.3 | 8.3 | 8.3 | 7.3 | 6.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Cadaverous Belt (14636) | 6.4 |  |  | 0.2 | 6.6 | 7.6 | 6.6 | 7.6 | 7.7 | 7.1 | 8.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 101 | Magister's Belt (16685) | 5.7 |  |  | 0.9 | 6.6 | 8.3 | 6.6 | 7.2 | 7.3 | 6.3 | 6.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Devout Belt (16696) | 4.4 |  |  | 0.9 | 5.4 | 6.5 | 5.4 | 6.3 | 6.2 | 5.5 | 5.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (49 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 11.2 |  |  |  | 11.2 | 28.8 | 11.2 | 12.0 | 12.5 | 10.6 | 10.2 | top |  |
| 2 | Dreadspun Legwraps (278934) | 13.2 |  |  |  | 13.2 | 28.8 | 13.2 | 14.2 | 14.8 | 12.7 | 12.5 | top |  |
| 3 | Greatbear Legguards (278958) | 19.3 |  |  |  | 19.3 | 22.5 | 19.3 | 22.7 | 20.6 | 22.8 | 28.4 | top |  |
| 4 | Dusksong Dungarees (278294) | 21.5 |  |  |  | 21.5 | 23.0 | 21.5 | 24.2 | 23.0 | 24.2 | 28.2 | top, current | yes |
| 5 | Overgrowth Leggings (279516) | 16.1 |  |  |  | 16.1 | 27.8 | 16.1 | 16.8 | 17.4 | 15.1 | 14.2 | top |  |
| 6 | Outrider's Chain Leggings (22673) | 18.0 |  |  |  | 18.0 | 27.5 | 18.0 | 21.7 | 21.4 | 21.7 | 26.9 | top |  |
| 7 | Leggings of the White Summit (278319) | 14.5 |  |  |  | 14.5 | 27.5 | 14.5 | 14.8 | 15.2 | 13.8 | 13.1 | top |  |
| 8 | Prestor's Stride (278553) | 16.0 |  |  |  | 16.0 | 26.6 | 16.0 | 19.3 | 19.3 | 18.2 | 21.8 | top |  |
| 9 | Leggings of Borrowed Flesh (278436) | 17.2 |  |  |  | 17.2 | 17.9 | 17.2 | 20.7 | 20.2 | 21.0 | 25.9 | top |  |
| 10 | Kilt of The Five Thunders (227005) | 12.0 |  |  | 1.0 | 13.0 | 24.3 | 13.0 | 14.0 | 14.0 | 12.7 | 11.9 | top |  |
| 11 | Moonscribe Trousers (278520) | 12.0 |  |  |  | 12.0 | 24.1 | 12.0 | 12.9 | 13.4 | 11.3 | 11.0 | top |  |
| 12 | Legguards of the Chromatic Defier (12903) | 16.3 |  |  |  | 16.3 | 16.9 | 16.3 | 20.0 | 19.7 | 19.3 | 24.0 | top, guide |  |
| 13 | Outrider's Leather Pants (22740) | 17.2 |  |  |  | 17.2 | 16.9 | 17.2 | 20.4 | 20.5 | 19.7 | 23.7 | top |  |
| 14 | Spiritcaller Leggings (280954) | 20.1 |  |  | 2.0 | 22.1 | 23.6 | 22.1 | 22.4 | 22.8 | 21.5 | 20.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Nightsaber Leggings (279488) | 13.5 |  |  |  | 13.5 | 23.4 | 13.5 | 17.0 | 17.1 | 15.8 | 19.9 | top |  |
| 16 | Leggings of Forgotten Duty (278248) | 14.7 |  |  |  | 14.7 | 17.7 | 14.7 | 18.0 | 16.2 | 17.6 | 22.7 | top |  |
| 17 | Leggings of Ancient Council (278443) | 20.2 |  |  |  | 20.2 | 21.4 | 20.2 | 20.4 | 21.0 | 19.7 | 18.7 | top |  |
| 18 | Spiritcaller Leggings (273932) | 17.6 |  |  | 2.0 | 19.7 | 20.8 | 19.7 | 19.9 | 20.2 | 19.1 | 18.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Beaststalker's Pants (16678) | 12.7 |  |  | 0.8 | 13.6 | 14.3 | 13.6 | 17.1 | 16.3 | 16.7 | 20.4 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Spiritcaller Kilt (280960) | 17.5 |  |  | 0.5 | 18.0 | 20.2 | 18.0 | 18.6 | 19.2 | 16.9 | 16.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Warstrife Leggings (11821) | 9.6 |  |  |  | 9.6 | 11.6 | 9.6 | 14.0 | 13.7 | 13.3 | 20.0 | top |  |
| 22 | Spiritcaller Pants (280947) | 18.0 |  |  | 0.2 | 18.2 | 19.3 | 18.2 | 19.5 | 19.6 | 17.9 | 16.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 23 | Outrider's Lizardhide Pants (22741) | 17.3 |  |  |  | 17.3 | 19.3 | 17.3 | 19.5 | 19.3 | 18.0 | 18.9 | top |  |
| 24 | Plaguehound Leggings (18736) | 9.5 |  |  |  | 9.5 | 19.4 | 9.5 | 12.8 | 12.4 | 12.7 | 17.5 | top |  |
| 25 | Outrider's Mail Leggings (22676) | 17.5 |  |  |  | 17.5 | 18.7 | 17.5 | 18.8 | 19.3 | 17.3 | 16.1 | top |  |
| 26 | Kilt of Eternal Devotion (278967) | 17.4 |  |  |  | 17.4 | 18.9 | 17.4 | 18.6 | 18.7 | 17.3 | 16.2 | top |  |
| 27 | Legguards of Bitter Cold (278611) | 17.8 |  |  |  | 17.8 | 18.9 | 17.8 | 18.1 | 18.3 | 17.3 | 16.4 | top |  |
| 29 | Leggings of Destruction (18524) | 16.2 |  |  |  | 16.2 | 16.6 | 16.2 | 18.1 | 18.4 | 17.2 | 18.8 | top, guide |  |
| 30 | Savage Gladiator Leggings (11728) | 13.0 |  |  | 1.8 | 14.8 | 15.2 | 14.8 | 16.9 | 16.8 | 16.2 | 18.6 | top |  |
| 31 | Leggings of Freedom and Sorrow (270115) | 9.3 |  |  |  | 9.3 | 10.3 | 9.3 | 13.3 | 12.5 | 12.7 | 18.3 | top |  |
| 32 | Kaldorei Resistance Leggings (278511) | 16.5 |  |  |  | 16.5 | 17.9 | 16.5 | 18.1 | 18.3 | 16.9 | 17.8 | top |  |
| 33 | Spearfisher's Waders (287031) | 9.7 |  |  |  | 9.7 | 11.5 | 9.7 | 13.1 | 13.0 | 13.1 | 18.2 | top |  |
| 35 | Pristine Scorpid Leggings (252606) | 16.1 |  |  |  | 16.1 | 17.4 | 16.1 | 15.6 | 15.5 | 16.2 | 15.6 | top |  |
| 36 | Spiritcaller Kilt (276538) | 14.9 |  |  | 0.5 | 15.4 | 17.3 | 15.4 | 16.0 | 16.5 | 14.5 | 13.8 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 38 | Magister's Leggings (16687) | 6.4 |  |  | 0.9 | 7.4 | 17.2 | 7.4 | 9.0 | 8.6 | 7.6 | 7.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Bloodmail Legguards (14612) | 13.8 |  |  | 1.2 | 15.0 | 16.1 | 15.0 | 16.7 | 16.7 | 15.8 | 17.1 | set partner |  |
| 40 | Spiritcaller Pants (273936) | 15.7 |  |  | 0.2 | 15.9 | 16.7 | 15.9 | 16.9 | 17.1 | 15.6 | 14.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 41 | Legplates of The Five Thunders (227020) | 14.3 |  |  | 1.0 | 15.4 | 17.1 | 15.4 | 15.9 | 16.1 | 14.6 | 13.9 | set partner |  |
| 43 | Shadowcraft Pants (16709) | 9.7 |  |  | 0.8 | 10.5 | 10.6 | 10.5 | 14.1 | 13.4 | 13.4 | 17.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Tristam Legguards (12964) | 10.7 |  |  |  | 10.7 | 12.7 | 10.7 | 13.3 | 13.7 | 12.6 | 16.6 | guide |  |
| 56 | Defias Enforcer's Legguards (276746) | 5.7 |  |  |  | 5.7 | 15.5 | 5.7 | 7.7 | 7.4 | 8.1 | 11.2 | unvalued: set not in the sim |  |
| 75 | Kilt of Elements (16668) | 10.6 |  |  | 1.0 | 11.7 | 14.0 | 11.7 | 13.0 | 12.5 | 11.8 | 10.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Stormshroud Pants (15057) | 8.6 |  |  | 0.3 | 9.0 | 9.3 | 9.0 | 10.2 | 10.5 | 11.2 | 13.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 77 | Leggings of The Five Thunders (227012) | 11.3 |  |  | 1.0 | 12.3 | 13.5 | 12.3 | 13.7 | 13.5 | 12.1 | 11.2 | set partner |  |
| 98 | Wildheart Kilt (16719) | 9.5 |  |  | 1.6 | 11.1 | 12.4 | 11.1 | 12.3 | 12.0 | 11.0 | 10.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Cadaverous Leggings (14638) | 9.1 |  |  | 0.2 | 9.3 | 10.5 | 9.3 | 10.4 | 10.5 | 9.5 | 10.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 134 | The Postmaster's Trousers (13389) | 7.8 |  |  | 1.1 | 8.8 | 10.2 | 8.8 | 10.2 | 10.0 | 8.9 | 8.3 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 136 | Dreadmist Leggings (16699) | 7.6 |  |  | 0.9 | 8.5 | 9.6 | 8.5 | 10.2 | 9.8 | 8.6 | 8.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Devout Skirt (16694) | 6.6 |  |  | 0.9 | 7.5 | 8.6 | 7.5 | 9.2 | 8.8 | 7.8 | 7.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (50 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 9.4 |  |  |  | 9.4 | 29.2 | 9.4 | 10.6 | 10.7 | 9.1 | 8.5 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 13.0 |  |  |  | 13.0 | 25.7 | 13.0 | 15.8 | 15.7 | 15.1 | 18.2 | top, current | yes |
| 3 | Ashleaf Treads (278409) | 10.3 |  |  |  | 10.3 | 23.4 | 10.3 | 12.7 | 12.2 | 11.5 | 14.3 | top |  |
| 4 | Bloodmail Boots (14616) | 9.4 |  |  | 1.2 | 10.6 | 21.2 | 10.6 | 11.8 | 11.8 | 11.2 | 12.0 | top |  |
| 5 | Pulsewalker Boots (278919) | 14.3 |  |  |  | 14.3 | 14.0 | 14.3 | 16.7 | 16.6 | 16.8 | 20.2 | top |  |
| 6 | Stillwater Striders (278930) | 13.3 |  |  |  | 13.3 | 13.0 | 13.3 | 16.2 | 16.1 | 16.1 | 20.0 | top |  |
| 7 | Spiritcaller Treads (280953) | 15.7 |  |  | 2.0 | 17.8 | 18.9 | 17.8 | 17.8 | 18.0 | 17.5 | 16.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Greaves of Withering Despair (22240) | 7.8 |  |  |  | 7.8 | 18.4 | 7.8 | 8.1 | 8.3 | 7.3 | 6.9 | top |  |
| 9 | Foreststalker Treads (278480) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | 15.4 | 15.4 | 15.0 | 18.0 | top |  |
| 10 | Boots of Hidden Tracks (278503) | 10.1 |  |  |  | 10.1 | 10.2 | 10.1 | 13.5 | 13.1 | 13.2 | 18.0 | top |  |
| 11 | Windreaver Greaves (13967) | 7.7 |  |  |  | 7.7 | 17.8 | 7.7 | 9.8 | 9.4 | 10.0 | 13.0 | top |  |
| 12 | Grovewalker Treads (278211) | 7.1 |  |  |  | 7.1 | 17.2 | 7.1 | 9.1 | 8.6 | 9.5 | 12.7 | top |  |
| 13 | Ash Covered Boots (18716) | 7.0 |  |  |  | 7.0 | 8.4 | 7.0 | 11.0 | 10.8 | 10.7 | 16.9 | top |  |
| 14 | Shriekstep Slippers (278463) | 3.3 |  |  |  | 3.3 | 16.9 | 3.3 | 3.7 | 3.7 | 3.2 | 3.1 | top |  |
| 15 | Spiritcaller Treads (273935) | 14.0 |  |  | 2.0 | 16.0 | 16.9 | 16.0 | 16.0 | 16.2 | 15.8 | 15.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Kayser's Boots of Precision (22231) | 5.7 |  |  |  | 5.7 | 16.4 | 5.7 | 6.3 | 6.6 | 5.3 | 5.0 | top |  |
| 17 | Phasewalkers (278301) | 12.0 |  |  |  | 12.0 | 16.2 | 12.0 | 12.2 | 12.2 | 11.5 | 11.1 | top |  |
| 18 | Beaststalker's Boots (16675) | 9.5 |  |  | 0.8 | 10.3 | 10.5 | 10.3 | 12.6 | 12.5 | 12.4 | 15.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Drudge Boots (21532) | 11.7 |  |  |  | 11.7 | 12.1 | 11.7 | 13.7 | 13.7 | 12.9 | 15.3 | top |  |
| 20 | Spiritcaller Boots (280959) | 13.1 |  |  | 0.5 | 13.6 | 15.2 | 13.6 | 14.0 | 14.4 | 12.8 | 12.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Savage Gladiator Greaves (11731) | 10.0 |  |  | 1.8 | 11.7 | 12.0 | 11.7 | 13.4 | 13.3 | 13.0 | 15.0 | top, guide |  |
| 22 | Defiler's Chain Greaves (20154) | 10.5 |  |  | 1.0 | 11.6 | 12.0 | 11.6 | 13.5 | 13.6 | 12.7 | 14.7 | top, guide |  |
| 23 | Defiler's Mail Greaves (20199) | 10.5 |  |  | 1.0 | 11.6 | 12.0 | 11.6 | 13.5 | 13.6 | 12.7 | 14.7 | top |  |
| 24 | Timmy's Galoshes (13402) | 10.2 |  |  |  | 10.2 | 10.7 | 10.2 | 12.4 | 12.3 | 11.8 | 14.4 | top, guide |  |
| 25 | Wind Dancer Boots (13260) | 6.0 |  |  |  | 6.0 | 7.1 | 6.0 | 9.6 | 8.9 | 9.6 | 14.2 | top |  |
| 26 | Boots of Ferocity (22472) | 8.3 |  |  |  | 8.3 | 9.3 | 8.3 | 10.9 | 10.2 | 10.5 | 14.1 | top |  |
| 27 | Swiftdart Battleboots (13284) | 9.9 |  |  |  | 9.9 | 10.4 | 9.9 | 12.0 | 12.0 | 11.4 | 13.8 | top, guide |  |
| 28 | Flickerstep Treads (278937) | 12.4 |  |  |  | 12.4 | 13.8 | 12.4 | 12.8 | 13.0 | 11.8 | 11.2 | top |  |
| 29 | Mongoose Boots (18506) | 7.8 |  |  |  | 7.8 | 7.8 | 7.8 | 10.3 | 10.1 | 10.1 | 13.8 | top |  |
| 30 | Treads of The Five Thunders (227023) | 11.3 |  |  | 1.0 | 12.3 | 13.7 | 12.3 | 13.1 | 13.4 | 12.1 | 11.3 | top |  |
| 31 | Slippers of The Five Thunders (227007) | 11.1 |  |  | 1.0 | 12.1 | 13.6 | 12.1 | 13.1 | 13.0 | 11.9 | 11.2 | top |  |
| 32 | Shadowcraft Boots (16711) | 7.3 |  |  | 0.8 | 8.1 | 11.1 | 8.1 | 10.4 | 10.2 | 10.2 | 13.5 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Spiritcaller Boots (276541) | 11.5 |  |  | 0.5 | 11.9 | 13.4 | 11.9 | 12.3 | 12.6 | 11.3 | 10.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 37 | Snowrunners (278656) | 11.6 |  |  |  | 11.6 | 13.0 | 11.6 | 12.1 | 12.5 | 10.9 | 10.3 | top |  |
| 40 | Footpads of Secret Trysts (278966) | 11.6 |  |  |  | 11.6 | 12.4 | 11.6 | 12.8 | 12.4 | 12.0 | 11.2 | top |  |
| 42 | Spiritcaller Greaves (280945) | 11.3 |  |  | 0.2 | 11.5 | 12.7 | 11.5 | 12.6 | 12.6 | 11.2 | 10.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 43 | Defiler's Leather Boots (20186) | 9.0 |  |  | 1.0 | 10.1 | 10.3 | 10.1 | 11.5 | 11.6 | 10.8 | 12.4 | set partner |  |
| 45 | Legionstriders (278266) | 11.1 |  |  |  | 11.1 | 12.3 | 11.1 | 11.4 | 11.4 | 10.6 | 10.0 | top |  |
| 59 | Greaves of The Five Thunders (227015) | 8.7 |  |  | 1.0 | 9.7 | 10.7 | 9.7 | 11.3 | 11.0 | 10.0 | 9.0 | set partner |  |
| 61 | Defiler's Lizardhide Boots (20167) | 9.2 |  |  | 0.7 | 9.9 | 10.5 | 9.9 | 11.1 | 11.3 | 10.2 | 11.1 | set partner |  |
| 66 | Spiritcaller Greaves (273939) | 9.8 |  |  | 0.2 | 10.0 | 11.0 | 10.0 | 10.9 | 10.9 | 9.7 | 9.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 70 | Boots of Elements (16670) | 7.3 |  |  | 1.0 | 8.3 | 8.9 | 8.3 | 10.0 | 9.2 | 9.8 | 10.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | The Postmaster's Treads (13391) | 6.7 |  |  | 1.1 | 7.7 | 8.8 | 7.7 | 8.6 | 8.8 | 7.4 | 7.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 120 | Cadaverous Walkers (14641) | 7.8 |  |  | 0.2 | 8.0 | 8.3 | 8.0 | 8.3 | 8.6 | 7.2 | 6.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 126 | Dreadmist Sandals (16704) | 6.3 |  |  | 0.9 | 7.3 | 8.0 | 7.3 | 8.3 | 8.3 | 7.0 | 6.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Wildheart Boots (16715) | 5.4 |  |  | 1.6 | 7.0 | 7.6 | 7.0 | 8.2 | 7.9 | 7.1 | 6.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 143 | Magister's Boots (16682) | 5.3 |  |  | 0.9 | 6.2 | 7.2 | 6.2 | 7.3 | 7.0 | 6.4 | 6.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 155 | Defias Enforcer's Prowlers (287021) | 6.5 |  |  |  | 6.5 | 6.8 | 6.5 | 6.7 | 6.9 | 5.9 | 5.5 | unvalued: set not in the sim |  |
| 158 | Devout Sandals (16691) | 4.5 |  |  | 0.9 | 5.5 | 6.1 | 5.5 | 6.7 | 6.4 | 5.7 | 5.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 162 | Stormcloth Boots (10039) | 5.8 |  |  |  | 5.8 | 6.6 | 5.8 | 6.0 | 6.2 | 5.4 | 5.2 | unvalued: set not in the sim |  |

## finger (45 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 4.9 |  |  |  | 4.9 | 20.9 | 4.9 | 6.3 | 5.9 | 6.6 | 9.0 | top |  |
| 2 | Signet of Darkhallow (278981) | 6.3 |  |  |  | 6.3 | 20.4 | 6.3 | 6.7 | 6.8 | 5.8 | 5.6 | top |  |
| 3 | Gloomrunner's Ring (278426) | 5.0 |  |  |  | 5.0 | 19.7 | 5.0 | 6.6 | 6.6 | 6.1 | 8.1 | top |  |
| 4 | Band of the Bound Wyrm (278395) | 3.6 |  |  |  | 3.6 | 16.9 | 3.6 | 3.8 | 3.9 | 3.4 | 3.3 | top |  |
| 5 | Don Julio's Band (19325) | 6.2 |  |  |  | 6.2 | 15.8 | 6.2 | 6.3 | 6.4 | 6.1 | 5.9 | top |  |
| 6 | The Uncertain Circle (278945) | 10.8 |  |  |  | 10.8 | 12.1 | 10.8 | 12.2 | 11.1 | 12.8 | 15.8 | top, current | yes |
| 7 | Warden's Signet of Ferocity (275981) | 5.2 |  |  |  | 5.2 | 15.4 | 5.2 | 5.5 | 5.6 | 4.7 | 4.5 | top |  |
| 8 | Ring of Last Light (278311) | 7.0 |  |  |  | 7.0 | 14.7 | 7.0 | 7.0 | 7.2 | 7.0 | 6.7 | top |  |
| 9 | Watcher's Signet of Ferocity (275976) | 4.5 |  |  |  | 4.5 | 14.7 | 4.5 | 4.8 | 4.9 | 4.1 | 3.9 | top |  |
| 10 | Warden's Signet of Vigilance (275984) | 9.8 |  |  |  | 9.8 | 12.2 | 9.8 | 11.2 | 9.6 | 11.3 | 14.0 | top, current | yes |
| 11 | Cutthroat's Signet (272408) | 4.2 |  |  |  | 4.2 | 14.0 | 4.2 | 5.8 | 5.7 | 5.6 | 7.9 | top, guide |  |
| 12 | Tracker's Signet of Ferocity (275972) | 3.7 |  |  |  | 3.7 | 13.8 | 3.7 | 3.9 | 4.0 | 3.4 | 3.2 | top |  |
| 13 | Channeler's Ring (272406) | 2.9 |  |  |  | 2.9 | 13.6 | 2.9 | 3.2 | 3.2 | 2.9 | 2.9 | top |  |
| 14 | Watcher's Signet of Vigilance (275980) | 9.2 |  |  |  | 9.2 | 11.6 | 9.2 | 10.5 | 8.9 | 10.8 | 13.6 | top, guide |  |
| 15 | Rune Band of Wizardry (22339) | 3.3 |  |  |  | 3.3 | 13.5 | 3.3 | 3.4 | 3.5 | 3.1 | 2.9 | top |  |
| 16 | Ring of Violet Diamonds (278921) | 10.5 |  |  |  | 10.5 | 13.4 | 10.5 | 9.7 | 8.5 | 10.7 | 10.3 | top |  |
| 17 | Initiate's Signet of Ferocity (275968) | 3.3 |  |  |  | 3.3 | 13.3 | 3.3 | 3.5 | 3.6 | 2.9 | 2.8 | top |  |
| 18 | Venomvessel Ring (280015) | 2.3 |  |  |  | 2.3 | 13.1 | 2.3 | 3.0 | 2.9 | 2.2 | 1.9 | top |  |
| 19 | Band of the Better Half (284716) | 10.8 |  |  |  | 10.8 | 13.0 | 10.8 | 9.7 | 8.4 | 10.6 | 10.0 | top |  |
| 20 | Blackstone Ring (17713) | 2.5 |  |  |  | 2.5 | 12.5 | 2.5 | 2.6 | 2.6 | 2.3 | 2.2 | top |  |
| 21 | Tracker's Signet of Vigilance (275975) | 8.7 |  |  |  | 8.7 | 11.0 | 8.7 | 9.7 | 8.1 | 10.1 | 12.5 | top, guide |  |
| 22 | Ring of Root and Star (278506) | 10.1 |  |  |  | 10.1 | 12.4 | 10.1 | 10.3 | 8.8 | 10.7 | 11.8 | top |  |
| 23 | Drakeclaw Band of Eluding (10795, suffix 1769) | 1.9 |  |  |  | 1.9 | 3.4 | 1.9 | 5.4 | 4.9 | 5.8 | 11.9 | top |  |
| 26 | Initiate's Signet of Vigilance (275971) | 7.8 |  |  |  | 7.8 | 10.0 | 7.8 | 8.5 | 6.9 | 9.1 | 11.1 | top |  |
| 27 | Nordrassil's Ward (279518) | 6.7 |  |  |  | 6.7 | 7.8 | 6.7 | 9.0 | 8.4 | 8.2 | 11.1 | top |  |
| 28 | Basaltus' Seal (278269) | 5.0 |  |  |  | 5.0 | 5.9 | 5.0 | 6.9 | 6.6 | 8.0 | 10.4 | top |  |
| 29 | Nighthunt Signet (278547) | 7.8 |  |  |  | 7.8 | 8.8 | 7.8 | 9.1 | 9.0 | 8.6 | 10.0 | top |  |
| 30 | Ring of Awareness (272409) | 4.0 |  |  |  | 4.0 | 5.3 | 4.0 | 6.5 | 5.6 | 6.1 | 9.7 | top |  |
| 31 | Prismatic Band of Eluding (12017, suffix 1772) | 1.7 |  |  |  | 1.7 | 2.7 | 1.7 | 4.3 | 4.2 | 4.6 | 9.2 | top |  |
| 32 | Warden's Signet of Brilliance (275982) | 8.3 |  |  |  | 8.3 | 8.6 | 8.3 | 8.4 | 8.8 | 8.2 | 7.9 | top |  |
| 33 | Jungle Ring of Eluding (12016, suffix 1771) | 1.5 |  |  |  | 1.5 | 2.5 | 1.5 | 4.0 | 3.9 | 4.3 | 8.8 | top |  |
| 34 | Don Rodrigo's Band (21563) | 6.6 |  |  |  | 6.6 | 8.7 | 6.6 | 6.6 | 6.7 | 6.3 | 6.1 | top |  |
| 36 | Ring of Binding (18813) | 4.5 |  |  |  | 4.5 | 6.0 | 4.5 | 5.8 | 4.6 | 6.1 | 8.5 | top |  |
| 37 | Innervating Band (18701) | 4.6 |  |  |  | 4.6 | 4.6 | 4.6 | 6.3 | 6.2 | 6.0 | 8.5 | top |  |
| 38 | Dragonslayer's Signet (18403) | 7.7 |  |  |  | 7.7 | 8.1 | 7.7 | 8.0 | 8.4 | 7.6 | 7.3 | top |  |
| 39 | Ring of Feral Hunger (279512) | 7.2 |  |  |  | 7.2 | 8.4 | 7.2 | 7.6 | 7.7 | 6.8 | 6.7 | top |  |
| 40 | Dark Iron Ring of Eluding (11945, suffix 1766) | 1.3 |  |  |  | 1.3 | 2.3 | 1.3 | 3.7 | 3.7 | 4.0 | 8.3 | top |  |
| 41 | Arctic Ring of Eluding (12014, suffix 1766) | 1.3 |  |  |  | 1.3 | 2.3 | 1.3 | 3.7 | 3.7 | 4.0 | 8.3 | top |  |
| 48 | Watcher's Signet of Brilliance (275977) | 7.3 |  |  |  | 7.3 | 7.5 | 7.3 | 7.4 | 7.7 | 7.3 | 7.0 | top |  |
| 51 | Myrmidon's Signet (2246) | 6.2 |  |  |  | 6.2 | 6.5 | 6.2 | 7.3 | 7.4 | 6.5 | 7.5 | top, guide |  |
| 59 | Loop of Lingering Echoes (278433) | 6.9 |  |  |  | 6.9 | 7.3 | 6.9 | 6.9 | 6.7 | 7.1 | 7.0 | top |  |
| 60 | Don Mauricio's Band of Domination (22433) | 6.8 |  |  |  | 6.8 | 6.8 | 6.8 | 6.8 | 7.1 | 6.7 | 6.5 | top |  |
| 70 | Tracker's Signet of Brilliance (275973) | 6.3 |  |  |  | 6.3 | 6.2 | 6.3 | 6.3 | 6.5 | 6.3 | 6.0 | top |  |
| 86 | The Postmaster's Seal (13392) | 3.5 |  |  | 1.1 | 4.5 | 5.1 | 4.5 | 5.3 | 5.0 | 4.7 | 4.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (54 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.0 | 0.8 |  |  | 0.8 | 12.5 | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | top |  |
| 2 | Onyxia Blood Talisman (18406) | 1.4 |  |  |  | 1.4 | 3.0 | 1.4 | 4.7 | 4.0 | 5.5 | 11.8 | top |  |
| 3 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 10.8 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Defender's Grip Stabilizer (272440) | 1.4 | 0.5 |  |  | 1.9 | 3.4 | 1.9 | 5.1 | 3.7 | 5.3 | 10.7 | top, guide |  |
| 5 | Adaptive Combat Assistant (272437) | 5.7 | 2.8 |  |  | 8.5 | 10.1 | 8.5 | 7.4 | 6.1 | 8.6 | 8.2 | top, current |  |
| 6 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 2.0 | 0.0 | 3.3 | 3.5 | 3.7 | 9.9 | top, guide: unmodelled use |  |
| 7 | Smolderweb's Eye (13213) | 0.1 |  |  |  | 0.1 | 9.9 | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | top |  |
| 8 | Seed of Eternity (278208) | 3.0 |  |  |  | 3.0 | 4.2 | 3.0 | 5.7 | 4.8 | 5.3 | 9.3 | top, current |  |
| 9 | Arena Grand Master (19024) | 0.0 | 4.0 |  |  | 4.0 | 5.0 | 4.0 | 5.7 | 5.8 | 5.8 | 9.0 | top |  |
| 10 | The Lion Horn of Stormwind (14557) | 0.8 | 2.2 |  |  | 3.0 | 3.9 | 3.0 | 5.0 | 4.2 | 5.2 | 8.5 | top |  |
| 11 | Cannonball Runner (13382) | 0.0 | 3.1 |  |  | 3.1 | 8.0 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | top |  |
| 12 | Rune of the Guard Captain (19120) | 0.9 |  |  |  | 0.9 | 7.9 | 0.9 | 0.9 | 0.8 | 0.9 | 0.9 | top |  |
| 13 | Right Tusk of Umbrinoth (280573) | 5.7 |  |  |  | 5.7 | 7.3 | 5.7 | 4.6 | 3.4 | 5.8 | 5.4 | top |  |
| 14 | Mark of Tyranny (13966) | 0.0 | 1.7 |  |  | 1.8 | 2.7 | 1.8 | 3.4 | 3.5 | 3.6 | 6.7 | top, guide |  |
| 15 | Vigilance Charm (18370) | 1.4 | 4.5 |  |  | 5.9 | 6.1 | 5.9 | 5.9 | 5.8 | 6.0 | 6.0 | top, guide |  |
| 16 | Defiler's Talisman (20072) | 2.3 | 3.0 |  |  | 5.3 | 5.3 | 5.3 | 5.6 | 5.8 | 4.9 | 4.8 | top |  |
| 17 | The Hanging Thread (278939) | 4.6 |  |  |  | 4.6 | 5.1 | 4.6 | 5.5 | 5.7 | 4.2 | 4.5 | top |  |
| 18 | Inverted Stopwatch (278975) | 4.0 |  |  |  | 4.0 | 5.2 | 4.0 | 4.1 | 4.2 | 4.1 | 4.0 | top |  |
| 19 | Blackhand's Breadth (13965) | 3.3 | 1.5 |  |  | 4.9 | 4.5 | 4.9 | 4.7 | 4.8 | 5.1 | 5.0 | top |  |
| 20 | Smotts' Compass (4130) | 0.0 |  |  |  | 0.0 | 1.0 | 0.0 | 1.6 | 1.8 | 1.8 | 5.0 | top |  |
| 21 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 1.0 | 0.0 | 1.6 | 1.8 | 1.8 | 5.0 | top, unvalued: unmodelled use |  |
| 22 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 1.0 | 0.0 | 1.6 | 1.8 | 1.8 | 5.0 | top, unvalued: unmodelled use |  |
| 23 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 1.0 | 0.0 | 1.6 | 1.8 | 1.8 | 5.0 | top, unvalued: unmodelled use |  |
| 24 | Behemoth Bones (280065) | 2.2 | 2.3 |  |  | 4.6 | 4.9 | 4.6 | 4.5 | 4.3 | 4.6 | 4.6 | top |  |
| 25 | Heart of Wyrmthalak (22321) | 0.0 | 4.7 |  |  | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | top |  |
| 26 | Fingerbreaker Stamp (276743) | 0.6 |  |  |  | 0.6 | 1.3 | 0.6 | 2.1 | 1.5 | 2.2 | 4.7 | top |  |
| 27 | Defiler's Talisman (21115) | 2.0 | 2.3 |  |  | 4.2 | 4.3 | 4.2 | 4.4 | 4.7 | 3.9 | 3.8 | top |  |
| 28 | Chained Essence of Eranikus (10455) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top, guide |  |
| 30 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | 3.9 | 3.9 | 3.9 | 3.9 | top |  |
| 31 | Scalding Flamehoof (280074) | 2.6 |  |  |  | 2.6 | 2.9 | 2.6 | 3.4 | 3.2 | 3.1 | 3.7 | top |  |
| 32 | Lifestone (833) | 0.0 | 3.6 |  |  | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | top |  |
| 33 | Weakness Analyzer (272438) | 2.5 | 0.4 |  |  | 2.9 | 3.5 | 2.9 | 2.9 | 2.9 | 2.9 | 2.9 | top |  |
| 35 | Royal Seal of Eldre'Thalas (18471) | 2.9 |  |  |  | 2.9 | 3.5 | 2.9 | 2.7 | 2.8 | 2.8 | 2.8 | top |  |
| 36 | Hand of Justice (11815) | 0.8 | 2.5 |  |  | 3.3 | 3.4 | 3.3 | 3.3 | 3.2 | 3.3 | 3.3 | top |  |
| 52 | Ultra-Flash Shadow Reflector (18639) | 0.9 |  |  |  | 0.9 | 1.1 | 0.9 | 1.9 | 2.0 | 0.8 | 1.4 | unvalued: unmodelled use |  |
| 76 | Heart of Noxxion (17744) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | 0.2 | 0.3 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 80 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 82 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (33 of 600 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 140.3 |  |  | 140.3 | 140.3 | 140.3 | 140.3 | 140.3 | 140.3 | 140.3 | top, current |  |
| 2 | Deathbringer (17068) | 0.0 | 7.7 | 65.0 |  | 72.7 | 72.7 | 72.7 | 72.7 | 72.7 | 72.7 | 72.7 | top |  |
| 3 | Amalgamation Splitter (280207) | 4.4 | 10.5 | 52.4 |  | 67.4 | 67.4 | 67.4 | 69.0 | 68.9 | 68.7 | 71.0 | top |  |
| 4 | Bandalar's Grasp (278209) | 14.7 |  | 42.2 |  | 56.9 | 70.8 | 56.9 | 56.8 | 56.9 | 56.7 | 56.6 | top |  |
| 5 | Ironfoe (11684) | 0.0 | 24.2 | 44.5 |  | 68.8 | 68.8 | 68.8 | 68.8 | 68.8 | 68.8 | 68.8 | top, guide |  |
| 6 | Deepscar Knucklebreaker (278555) | 3.8 |  | 64.8 |  | 68.6 | 68.6 | 68.6 | 68.6 | 68.6 | 68.5 | 68.4 | top |  |
| 7 | Stormwraith's Talon (278220) | 10.6 |  | 54.3 |  | 65.0 | 66.5 | 65.0 | 64.7 | 63.6 | 65.5 | 66.0 | top |  |
| 8 | Dreadmire Hatchet (278227) | 3.1 |  | 62.4 |  | 65.4 | 65.7 | 65.4 | 65.6 | 65.6 | 65.3 | 65.2 | top |  |
| 9 | Greenhammer (279261) | 3.8 |  | 49.4 |  | 53.3 | 63.1 | 53.3 | 54.4 | 54.4 | 53.8 | 55.0 | top, guide |  |
| 10 | The Tangleclaw (278668) | 17.2 |  | 40.2 |  | 57.5 | 62.5 | 57.5 | 57.6 | 57.8 | 57.0 | 56.9 | top |  |
| 11 | Axe of the Deep Woods (811) | 0.0 | 12.3 | 45.0 |  | 57.3 | 57.3 | 57.3 | 57.3 | 57.3 | 57.3 | 57.3 | top |  |
| 12 | Secare'alas, Edge of Shattering Skies (278461) | 1.6 | 7.2 | 33.8 |  | 42.5 | 55.3 | 42.5 | 42.7 | 42.9 | 42.3 | 42.2 | top |  |
| 13 | Beastbreaker (278222) | 2.6 |  | 52.3 |  | 54.9 | 55.1 | 54.9 | 55.0 | 55.0 | 54.6 | 54.5 | top |  |
| 14 | Eskhandar's Right Claw (18203) | 0.0 | 6.7 | 46.9 | 1.2 | 54.7 | 54.7 | 54.7 | 54.7 | 54.7 | 54.7 | 54.7 | top |  |
| 15 | Lightcrest Hammer (276419) | 0.0 | 15.5 | 37.6 |  | 53.1 | 53.1 | 53.1 | 53.1 | 53.1 | 53.1 | 53.1 | top |  |
| 16 | Bagh Nakh (250618) | 3.4 |  | 46.2 |  | 49.6 | 49.6 | 49.6 | 51.1 | 50.9 | 51.0 | 53.1 | top |  |
| 17 | Darkspear Skirmisher's Bludgeon (272091) | 3.3 |  | 48.8 |  | 52.1 | 52.2 | 52.1 | 52.3 | 52.5 | 51.6 | 51.4 | top |  |
| 18 | Mass of McGowan (13006) | 3.4 |  | 48.5 |  | 51.9 | 52.2 | 51.9 | 52.1 | 52.2 | 51.6 | 51.5 | top |  |
| 19 | Frostbite (19103) | 2.1 |  | 48.4 |  | 50.5 | 50.8 | 50.5 | 50.5 | 50.3 | 50.6 | 50.6 | top |  |
| 20 | Matron's Call (278551) | 10.9 |  | 37.6 |  | 48.5 | 50.7 | 48.5 | 49.2 | 49.1 | 48.6 | 48.3 | top |  |
| 21 | Crystal-Infused Cleaver (279908) | 2.6 |  | 45.8 |  | 48.5 | 48.5 | 48.5 | 48.8 | 48.5 | 48.9 | 48.7 | top |  |
| 22 | Cold Forged Hammer (20648) | 2.1 |  | 45.9 |  | 48.0 | 48.4 | 48.0 | 48.6 | 48.8 | 48.0 | 47.8 | top |  |
| 35 | Demonfork (12621) | 0.0 |  | 44.1 |  | 44.1 | 44.1 | 44.1 | 44.1 | 44.1 | 44.1 | 44.1 | unvalued: unmodelled chance on hit |  |
| 36 | Hand of Edward the Odd (2243) | 14.1 | 0.1 | 26.0 |  | 40.2 | 43.7 | 40.2 | 40.8 | 40.5 | 40.5 | 40.3 | guide |  |
| 69 | Serenity (12781) | 0.0 |  | 37.3 |  | 37.3 | 37.3 | 37.3 | 37.3 | 37.3 | 37.3 | 37.3 | unvalued: unmodelled chance on hit |  |
| 74 | Masterwork Stormhammer (12794) | 0.0 | 4.9 | 31.4 |  | 36.3 | 36.3 | 36.3 | 36.3 | 36.3 | 36.3 | 36.3 | guide |  |
| 104 | Hurd Smasher (13198) | 0.0 |  | 28.6 |  | 28.6 | 28.6 | 28.6 | 28.6 | 28.6 | 28.6 | 28.6 | unvalued: unmodelled chance on hit |  |
| 111 | Fist of the Damned (10804) | 0.2 |  | 26.1 |  | 26.3 | 26.5 | 26.3 | 26.8 | 26.6 | 26.8 | 27.6 | unvalued: unmodelled chance on hit |  |
| 121 | Fist of Stone (17733) | 2.2 |  | 22.2 |  | 24.5 | 24.5 | 24.5 | 24.9 | 25.0 | 24.2 | 24.0 | unvalued: unmodelled chance on hit |  |
| 131 | Fist of Stone (17943) | 0.6 |  | 21.7 |  | 22.3 | 22.3 | 22.3 | 22.3 | 22.3 | 22.3 | 22.2 | unvalued: unmodelled chance on hit |  |
| 141 | Keris of Zul'Serak (12582) | 0.0 | 3.8 | 14.2 |  | 18.0 | 18.0 | 18.0 | 18.0 | 18.0 | 18.0 | 18.0 | guide |  |
| 164 | Enchanted Azsharite Felbane Dagger (10697) | 1.2 |  | 7.3 |  | 8.5 | 8.7 | 8.5 | 8.5 | 8.4 | 8.5 | 8.5 | unvalued: unmodelled use |  |
| 168 | Julie's Dagger (6660) | 0.0 |  | 7.1 |  | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | 7.1 | unvalued: unmodelled chance on hit |  |

## offhand (68 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 44.3 |  |  |  | 44.3 | 55.8 | 44.3 | 43.6 | 44.4 | 46.2 | 42.7 | top, top shield, current | yes |
| 2 | Barrow Bastion (278992) | 39.5 |  |  |  | 39.5 | 41.7 | 39.5 | 41.8 | 42.1 | 44.4 | 46.7 | top, top shield |  |
| 3 | Masterwork Shield of Blocking (10271, suffix 1678) | 27.1 |  |  |  | 27.1 | 28.2 | 27.1 | 32.0 | 30.2 | 34.7 | 46.0 | top, top shield |  |
| 3 | Masterwork Shield of the Monkey (10271, suffix 612) | 32.6 |  |  |  | 32.6 | 33.0 | 32.6 | 33.1 | 33.5 | 35.4 | 34.7 | top |  |
| 4 | Hyperion Shield of Blocking (10367, suffix 1678) | 27.1 |  |  |  | 27.1 | 28.2 | 27.1 | 32.0 | 30.2 | 34.7 | 46.0 | top, top shield |  |
| 4 | Hyperion Shield of the Monkey (10367, suffix 612) | 32.6 |  |  |  | 32.6 | 33.0 | 32.6 | 33.1 | 33.5 | 35.4 | 34.7 | top |  |
| 5 | Exalted Shield of Blocking (14982, suffix 1678) | 27.1 |  |  |  | 27.1 | 28.2 | 27.1 | 32.0 | 30.2 | 34.7 | 46.0 | top, top shield |  |
| 5 | Exalted Shield of the Monkey (14982, suffix 612) | 32.6 |  |  |  | 32.6 | 33.0 | 32.6 | 33.1 | 33.5 | 35.4 | 34.7 | top |  |
| 6 | Mercurial Guard of Blocking (10158, suffix 1678) | 26.6 |  |  |  | 26.6 | 27.8 | 26.6 | 31.6 | 29.7 | 34.2 | 45.6 | top, top shield |  |
| 7 | Bulwark of Lost Seasons (278216) | 41.6 |  |  |  | 41.6 | 43.1 | 41.6 | 42.7 | 42.7 | 45.6 | 45.3 | top, top shield |  |
| 8 | Evergreen Shield (279262) | 43.2 |  |  |  | 43.2 | 43.7 | 43.2 | 42.3 | 43.2 | 45.0 | 41.5 | top, top shield, guide |  |
| 9 | Observer's Shield (18485) | 33.2 |  |  |  | 33.2 | 44.1 | 33.2 | 32.7 | 33.4 | 34.7 | 32.0 | top, top shield |  |
| 10 | Demon Guard of Blocking (10366, suffix 1675) | 27.0 |  |  |  | 27.0 | 28.0 | 27.0 | 30.5 | 29.2 | 33.1 | 41.1 | top, top shield |  |
| 11 | Heroic Guard of Blocking (15887, suffix 1675) | 26.6 |  |  |  | 26.6 | 27.6 | 26.6 | 30.1 | 28.8 | 32.7 | 40.7 | top, top shield |  |
| 12 | Barrier Shield (18499) | 29.2 |  |  |  | 29.2 | 29.8 | 29.2 | 31.3 | 30.8 | 35.8 | 40.2 | top |  |
| 13 | Bloodfur Bulwark (280063) | 30.2 |  |  |  | 30.2 | 30.8 | 30.2 | 32.5 | 32.2 | 35.7 | 40.0 | top |  |
| 14 | Engraved Wall of Blocking (10363, suffix 1674) | 25.8 |  |  |  | 25.8 | 26.8 | 25.8 | 29.3 | 28.0 | 31.8 | 39.8 | top |  |
| 15 | Glorious Shield of Blocking (14973, suffix 1674) | 25.8 |  |  |  | 25.8 | 26.8 | 25.8 | 29.3 | 28.0 | 31.8 | 39.8 | top |  |
| 16 | The Immovable Object (19321) | 36.0 |  |  |  | 36.0 | 36.5 | 36.0 | 35.5 | 36.4 | 39.5 | 36.5 | top, top shield |  |
| 17 | Emerald Shield of Blocking (10365, suffix 1674) | 25.4 |  |  |  | 25.4 | 26.4 | 25.4 | 28.9 | 27.6 | 31.3 | 39.4 | top |  |
| 18 | Draconian Deflector (12602) | 33.6 |  |  |  | 33.6 | 35.2 | 33.6 | 35.2 | 34.8 | 37.9 | 39.2 | top, top shield |  |
| 19 | Ornate Shield of Blocking (10362, suffix 1674) | 25.0 |  |  |  | 25.0 | 26.0 | 25.0 | 28.5 | 27.2 | 30.8 | 38.9 | top |  |
| 20 | Templar Shield of Blocking (10364, suffix 1674) | 25.0 |  |  |  | 25.0 | 26.0 | 25.0 | 28.5 | 27.2 | 30.8 | 38.9 | top |  |
| 21 | Lofty Shield of Blocking (14930, suffix 1673) | 24.4 |  |  |  | 24.4 | 25.4 | 24.4 | 28.0 | 26.6 | 30.2 | 38.3 | top |  |
| 22 | High Chief's Shield of Blocking (14964, suffix 1673) | 24.0 |  |  |  | 24.0 | 25.0 | 24.0 | 27.6 | 26.2 | 29.7 | 37.9 | top |  |
| 27 | Draconian Aegis of the Legion (22336) | 35.0 |  |  |  | 35.0 | 36.0 | 35.0 | 34.2 | 34.7 | 36.6 | 33.8 | top, top shield |  |
| 28 | Intricately Runed Shield (18696) | 33.2 |  |  |  | 33.2 | 33.8 | 33.2 | 32.6 | 33.3 | 36.6 | 34.0 | top, top shield |  |
| 29 | Crest of Supremacy (10835) | 32.6 |  |  |  | 32.6 | 34.0 | 32.6 | 33.9 | 33.7 | 36.1 | 36.6 | top, top shield |  |
| 30 | Raptorscale Bulwark (280014) | 33.5 |  |  |  | 33.5 | 34.6 | 33.5 | 33.2 | 33.6 | 36.4 | 35.6 | top, top shield |  |
| 33 | Darrowshire Strongguard (14002) | 33.5 |  |  |  | 33.5 | 34.5 | 33.5 | 33.9 | 34.0 | 36.4 | 35.6 | top, top shield |  |
| 34 | Antique Bulwark (281637) | 32.2 |  |  |  | 32.2 | 33.6 | 32.2 | 33.6 | 33.4 | 35.6 | 36.2 | top |  |
| 35 | Sacred Protector (16998) | 34.8 |  |  |  | 34.8 | 35.7 | 34.8 | 34.4 | 35.2 | 36.1 | 33.2 | top, top shield |  |
| 36 | Rattlecage Buckler (14528) | 34.5 |  |  |  | 34.5 | 35.7 | 34.5 | 34.3 | 34.9 | 36.0 | 33.4 | top, top shield |  |
| 38 | Dreadguard's Protector (18756) | 34.2 |  |  |  | 34.2 | 35.1 | 34.2 | 33.3 | 33.7 | 36.0 | 33.2 | top, top shield |  |
| 40 | Skullflame Shield (1168) | 33.1 | 0.7 |  |  | 33.8 | 34.4 | 33.8 | 33.3 | 33.8 | 35.7 | 33.0 | top, top shield, guide |  |
| 41 | Rhombeard Protector (13205) | 33.6 |  |  |  | 33.6 | 35.1 | 33.6 | 33.3 | 33.5 | 35.6 | 32.8 | top |  |
| 42 | Triumphant Shield of the Monkey (15687, suffix 614) | 32.8 |  |  |  | 32.8 | 33.2 | 32.8 | 33.3 | 33.7 | 35.6 | 34.8 | top |  |
| 44 | Blackskull Shield (1169) | 33.5 |  |  |  | 33.5 | 35.4 | 33.5 | 31.8 | 31.1 | 34.7 | 31.9 | top, top shield |  |
| 46 | Avalanchion's Stony Hide (18673) | 33.0 |  |  |  | 33.0 | 33.4 | 33.0 | 32.5 | 33.3 | 35.2 | 32.5 | top |  |
| 49 | Plague Defiled Buckler (276456) | 33.4 |  |  |  | 33.4 | 34.2 | 33.4 | 32.5 | 33.2 | 34.9 | 32.1 | top |  |
| 56 | Burrow Barricade (274418) | 32.9 |  |  |  | 32.9 | 33.4 | 32.9 | 32.3 | 33.1 | 34.1 | 31.2 | top |  |
| 92 | Skull of Burning Shadows (13524) | 0.5 |  |  |  | 0.5 | 10.3 | 0.5 | 1.0 | 1.0 | 0.5 | 0.7 | top held |  |
| 93 | Scepter of Interminable Focus (22329) | 4.4 |  |  |  | 4.4 | 9.3 | 4.4 | 4.8 | 4.6 | 4.9 | 4.6 | top held |  |
| 94 | Cloud Stone (17737) | 1.1 |  |  |  | 1.1 | 9.2 | 1.1 | 1.3 | 1.3 | 1.1 | 1.1 | top held |  |
| 95 | High Councillor's Scepter of Agility (15941, suffix 358) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | 4.7 | 4.4 | 4.9 | 7.6 | top held |  |
| 95 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 5.6 | 5.6 | 5.1 | 6.9 | top held |  |
| 96 | Master's Rod of Agility (15942, suffix 358) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | 4.7 | 4.4 | 4.9 | 7.6 | top held |  |
| 96 | Master's Rod of the Monkey (15942, suffix 614) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 5.6 | 5.6 | 5.1 | 6.9 | top held |  |
| 97 | Eternal Rod of Agility (15989, suffix 358) | 3.0 |  |  |  | 3.0 | 3.0 | 3.0 | 4.7 | 4.4 | 4.9 | 7.6 | top held |  |
| 97 | Eternal Rod of the Monkey (15989, suffix 614) | 4.2 |  |  |  | 4.2 | 4.2 | 4.2 | 5.6 | 5.6 | 5.1 | 6.9 | top held |  |
| 98 | Elegant Scepter of Agility (15940, suffix 267) | 2.8 |  |  |  | 2.8 | 2.8 | 2.8 | 4.4 | 4.1 | 4.6 | 7.1 | top held |  |
| 99 | Bonecaster's Star of Agility (15986, suffix 267) | 2.8 |  |  |  | 2.8 | 2.8 | 2.8 | 4.4 | 4.1 | 4.6 | 7.1 | top held |  |
| 99 | Bonecaster's Star of the Monkey (15986, suffix 611) | 3.8 |  |  |  | 3.8 | 3.8 | 3.8 | 5.1 | 5.1 | 4.7 | 6.3 | top held |  |
| 100 | Astral Orb of Agility (15987, suffix 267) | 2.8 |  |  |  | 2.8 | 2.8 | 2.8 | 4.4 | 4.1 | 4.6 | 7.1 | top held |  |
| 100 | Astral Orb of the Monkey (15987, suffix 611) | 3.8 |  |  |  | 3.8 | 3.8 | 3.8 | 5.1 | 5.1 | 4.7 | 6.3 | top held |  |
| 101 | Resplendent Orb of Agility (15988, suffix 267) | 2.8 |  |  |  | 2.8 | 2.8 | 2.8 | 4.4 | 4.1 | 4.6 | 7.1 | top held |  |
| 102 | Tome of Knowledge (13385) | 5.1 |  |  |  | 5.1 | 5.7 | 5.1 | 6.3 | 6.2 | 5.9 | 7.1 | top held |  |
| 103 | Despair's End (278405) | 6.0 |  |  |  | 6.0 | 7.0 | 6.0 | 6.6 | 6.9 | 5.5 | 5.3 | top held |  |
| 104 | Ancient Cornerstone Grimoire (17067) | 6.2 | -0.6 |  |  | 5.6 | 7.0 | 5.6 | 6.4 | 6.4 | 5.6 | 5.3 | top held |  |
| 106 | Councillor's Scepter of Agility (15939, suffix 212) | 2.6 |  |  |  | 2.6 | 2.6 | 2.6 | 4.1 | 3.8 | 4.3 | 6.7 | top held |  |
| 108 | Arachnidian Branch of Agility (15985, suffix 212) | 2.6 |  |  |  | 2.6 | 2.6 | 2.6 | 4.1 | 3.8 | 4.3 | 6.7 | top held |  |
| 111 | Tome of the Darkspear Prophecy (272087) | 5.2 |  |  |  | 5.2 | 5.9 | 5.2 | 5.8 | 6.1 | 4.7 | 4.5 | top held |  |
| 113 | Tome of the Lost (22253) | 4.9 |  |  |  | 4.9 | 5.8 | 4.9 | 5.2 | 5.3 | 4.6 | 4.5 | top held |  |
| 117 | Spellbound Tome (18695) | 3.9 |  |  |  | 3.9 | 5.6 | 3.9 | 4.4 | 4.5 | 3.5 | 3.4 | top held |  |
| 118 | Obsidian Bauble (18316) | 4.8 |  |  |  | 4.8 | 5.5 | 4.8 | 4.9 | 4.9 | 4.9 | 4.8 | top held |  |
| 140 | Furbolg Medicine Pouch (16768) | 2.0 |  |  |  | 2.0 | 2.0 | 2.0 | 2.2 | 2.4 | 1.6 | 1.5 | unvalued: unmodelled use |  |
| 151 | Testament of Hope (13315) | 0.9 |  |  |  | 0.9 | 1.1 | 0.9 | 1.1 | 1.0 | 1.1 | 1.0 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -2.0 |  |  |  | -2.0 | -1.7 | -2.0 | -2.7 | -2.9 | -3.3 | -6.1 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | top, current | yes |
| 2 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of the Maelstrom (272432) | 0.0 | -0.0 |  |  | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | -0.0 | top |  |


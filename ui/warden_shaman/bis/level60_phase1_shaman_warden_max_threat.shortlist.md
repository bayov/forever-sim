# Shortlist: shaman_warden_max_threat

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `93738a63de78ddefb5dd`, in 5m48s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 10.0% (above 8% hit), Defense 328.0 (below 440 Defense), miss+dodge+parry+block 52.0% (below uncrushable).

Final set: hit 8.2% (above 8% hit), Defense 343.0 (below 440 Defense), miss+dodge+parry+block 54.2% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 5.2039, MeleeHaste 3.5335, Parry 3.0593, Dodge 2.6925, Crit 2.4973, Block 1.7507
- below 8% hit: Hit 7.8947, Expertise 4.6902, Crit 3.5308, Dodge 3.0064, Parry 2.9838, MeleeHaste 2.3461
- above 8% hit: Expertise 5.2039, MeleeHaste 3.5335, Parry 3.0593, Dodge 2.6925, Crit 2.4973, Block 1.7507
- below 440 Defense: Expertise 4.9214, MeleeHaste 2.8783, Crit 2.5987, Parry 0.8766, SpellHaste 0.6030, Dodge 0.5067
- above 440 Defense: Expertise 4.8900, Crit 2.7546, MeleeHaste 2.6199, Parry 1.4599, Dodge 1.2964, SpellPenetration 0.4572
- below uncrushable: Expertise 5.2506, MeleeHaste 3.3910, Crit 2.4994, Parry 2.0222, Dodge 1.6523, SpellHaste 1.2797
- above uncrushable: Parry 5.7983, Dodge 5.5056, Expertise 5.2062, Block 4.6703, MeleeHaste 3.4726, Crit 2.5075

## head (42 of 1927 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 18.0 |  |  |  | 18.0 | 33.8 | 18.0 | 13.7 | 16.4 | 16.0 | 15.8 | top |  |
| 2 | Crown of the Crescent Hunt (278302) | 21.4 |  |  |  | 21.4 | 32.6 | 21.4 | 13.9 | 19.3 | 19.9 | 26.2 | top |  |
| 3 | Hood of Fractured Halls (278972) | 17.4 |  |  |  | 17.4 | 31.7 | 17.4 | 12.4 | 16.0 | 16.5 | 20.4 | top |  |
| 4 | Spiritcaller Headdress (280963) | 21.2 |  |  | 0.5 | 21.8 | 31.3 | 21.8 | 16.5 | 19.6 | 19.1 | 19.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 5 | Roostkeeper's Visage (278273) | 25.6 |  |  |  | 25.6 | 25.1 | 25.6 | 18.9 | 19.7 | 22.6 | 28.7 | top |  |
| 6 | Helm of the Murkwatch (278417) | 19.1 |  |  |  | 19.1 | 28.5 | 19.1 | 14.3 | 17.4 | 16.5 | 16.5 | top |  |
| 7 | Thaloruun, Crown of the Wild King (278488) | 25.2 |  |  |  | 25.2 | 27.4 | 25.2 | 20.5 | 23.6 | 24.4 | 28.3 | top, current |  |
| 8 | Mask of the Unforgiven (13404) | 11.5 |  |  |  | 11.5 | 28.1 | 11.5 | 8.4 | 8.9 | 9.8 | 13.3 | top |  |
| 9 | Mask of the Dreadmother (278936) | 21.7 |  |  |  | 21.7 | 22.0 | 21.7 | 14.5 | 16.5 | 19.2 | 27.7 | top |  |
| 10 | Spiritcaller Crown (280957) | 25.4 |  |  | 1.9 | 27.3 | 27.4 | 27.3 | 22.7 | 25.0 | 25.2 | 24.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 11 | Mask of Festering Madness (278237) | 16.1 |  |  |  | 16.1 | 26.8 | 16.1 | 10.7 | 14.2 | 15.1 | 20.7 | top |  |
| 12 | Howling Peak Helm (279515) | 20.9 |  |  |  | 20.9 | 21.5 | 20.9 | 13.9 | 19.1 | 19.4 | 24.7 | top |  |
| 13 | Crown of the Hollow Queen (278615) | 15.4 |  |  |  | 15.4 | 24.2 | 15.4 | 11.9 | 14.4 | 14.0 | 13.8 | top |  |
| 14 | Outlaw's Collar (279253) | 20.8 |  |  |  | 20.8 | 23.3 | 20.8 | 14.8 | 18.8 | 19.2 | 23.0 | top |  |
| 15 | Coif of The Five Thunders (227002) | 19.8 |  |  | 1.3 | 21.1 | 22.9 | 21.1 | 17.3 | 20.3 | 19.2 | 19.2 | top |  |
| 16 | Helmet of Ten Storms (16947) | 21.9 |  |  |  | 21.9 | 22.6 | 21.9 | 17.0 | 20.5 | 18.7 | 19.6 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Face of The Five Thunders (227021) | 20.2 |  |  | 1.3 | 21.5 | 22.6 | 21.5 | 17.6 | 20.3 | 19.5 | 19.5 | top |  |
| 18 | Black Dragonscale Helm (252605) | 18.2 |  |  |  | 18.2 | 19.2 | 18.2 | 13.6 | 18.3 | 17.6 | 22.1 | top |  |
| 19 | Helm of Narv (2245) | 20.8 |  |  |  | 20.8 | 21.8 | 20.8 | 14.1 | 17.9 | 18.5 | 21.7 | top, guide |  |
| 20 | Beaststalker's Cap (16677) | 17.9 |  |  | 1.4 | 19.3 | 19.8 | 19.3 | 13.2 | 17.6 | 17.6 | 21.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Shapeshifter's Helm (270117) | 14.7 |  |  |  | 14.7 | 14.7 | 14.7 | 9.1 | 11.7 | 13.4 | 21.2 | top |  |
| 22 | Skyfury Helm (20134) | 19.6 |  |  |  | 19.6 | 21.1 | 19.6 | 15.8 | 18.6 | 17.3 | 17.4 | top |  |
| 23 | Dinofrill Casque (280019) | 19.1 |  |  |  | 19.1 | 20.9 | 19.1 | 13.5 | 17.0 | 17.3 | 20.4 | top, guide |  |
| 24 | Phantomspeaker Mask (278450) | 20.3 |  |  |  | 20.3 | 20.8 | 20.3 | 15.7 | 19.4 | 17.7 | 17.9 | top |  |
| 26 | Backwood Helm (18421) | 17.8 |  |  |  | 17.8 | 19.2 | 17.8 | 12.6 | 16.7 | 16.3 | 20.3 | top, guide |  |
| 29 | Crown of Tyranny (13359) | 17.8 |  |  |  | 17.8 | 19.7 | 17.8 | 14.3 | 15.7 | 15.8 | 15.2 | top |  |
| 31 | Warbear Helm (252485) | 18.5 |  |  |  | 18.5 | 19.5 | 18.5 | 12.9 | 16.0 | 16.7 | 19.0 | top |  |
| 32 | Crown of The Five Thunders (227013) | 17.4 |  |  | 1.3 | 18.7 | 19.3 | 18.7 | 14.8 | 17.9 | 16.4 | 16.6 | top |  |
| 33 | Dreamcaller's Visage (278206) | 18.9 |  |  |  | 18.9 | 18.3 | 18.9 | 13.1 | 16.7 | 16.0 | 16.0 | top |  |
| 34 | Savage Gladiator Helm (11729) | 16.7 |  |  | 1.3 | 18.1 | 18.8 | 18.1 | 12.8 | 15.7 | 16.1 | 18.2 | guide |  |
| 35 | Spiritcaller Helmet (280951) | 18.2 |  |  | 0.3 | 18.6 | 17.6 | 18.6 | 13.1 | 17.0 | 15.7 | 16.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 39 | Shadowcraft Cap (16707) | 14.3 |  |  | 1.1 | 15.4 | 16.0 | 15.4 | 10.2 | 13.8 | 14.1 | 18.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Tempestwing Circlet (278280) | 16.8 |  |  |  | 16.8 | 18.0 | 16.8 | 13.9 | 16.9 | 15.6 | 15.6 | top |  |
| 46 | Coif of Elements (16667) | 15.5 |  |  | 1.4 | 16.9 | 16.6 | 16.9 | 13.2 | 16.1 | 15.0 | 15.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Defias Enforcer's Mask (287019) | 15.4 |  |  |  | 15.4 | 15.3 | 15.4 | 12.5 | 13.6 | 14.0 | 13.7 | unvalued: set not in the sim |  |
| 92 | Dreadmist Mask (16698) | 11.3 |  |  | 1.4 | 12.7 | 12.2 | 12.7 | 9.8 | 12.4 | 11.4 | 11.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Wildheart Cowl (16720) | 10.4 |  |  | 2.0 | 12.4 | 11.7 | 12.4 | 9.6 | 12.3 | 10.9 | 11.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Crown (16686) | 10.0 |  |  | 1.4 | 11.4 | 11.0 | 11.4 | 9.2 | 11.4 | 10.7 | 10.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Devout Crown (16693) | 9.9 |  |  | 1.4 | 11.3 | 10.6 | 11.3 | 8.5 | 11.2 | 10.0 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | The Postmaster's Band (13390) | 10.2 |  |  | 1.1 | 11.3 | 10.8 | 11.3 | 8.9 | 11.3 | 10.3 | 10.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 185 | Twilight Cultist Cowl (20408) | 1.1 |  |  |  | 1.1 | 1.2 | 1.1 | 0.9 | 1.0 | 0.9 | 0.9 | unvalued: set not in the sim |  |
| 186 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (41 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 6.0 |  |  |  | 6.0 | 19.1 | 6.0 | 3.6 | 5.3 | 5.8 | 8.0 | top |  |
| 2 | Gorget of Remorse (278475) | 12.2 |  |  |  | 12.2 | 16.1 | 12.2 | 10.6 | 11.0 | 11.7 | 11.4 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 6.7 |  |  |  | 6.7 | 15.9 | 6.7 | 5.0 | 6.2 | 6.3 | 7.6 | top |  |
| 4 | Locket of Forbidden Love (279498) | 14.2 |  |  |  | 14.2 | 15.7 | 14.2 | 12.0 | 13.6 | 14.0 | 15.8 | top, current |  |
| 5 | Oath of Elune (278538) | 11.5 |  |  |  | 11.5 | 11.7 | 11.5 | 6.4 | 7.6 | 9.1 | 15.7 | top |  |
| 6 | Great Bear's Mark (278323) | 13.9 |  |  |  | 13.9 | 13.4 | 13.9 | 10.9 | 11.2 | 12.8 | 15.5 | top |  |
| 7 | Horn of Ve'han (275736) | 5.2 |  |  |  | 5.2 | 15.3 | 5.2 | 3.1 | 3.2 | 4.3 | 7.1 | top |  |
| 8 | Skywarden Pendant (278298) | 6.0 |  |  |  | 6.0 | 14.8 | 6.0 | 4.0 | 5.6 | 6.0 | 8.5 | top |  |
| 9 | Talisman of Evasion (13177) | 7.1 |  |  |  | 7.1 | 7.3 | 7.1 | 2.8 | 3.8 | 5.7 | 14.8 | top, guide |  |
| 10 | King's Covenant (278495) | 4.7 |  |  |  | 4.7 | 13.6 | 4.7 | 4.4 | 4.7 | 4.7 | 4.8 | top |  |
| 11 | Evil Eye Pendant (18381) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | 3.3 | 4.1 | 6.1 | 13.4 | top, guide |  |
| 12 | Star of Mystaria (12103) | 3.3 |  |  |  | 3.3 | 13.3 | 3.3 | 2.2 | 3.2 | 2.7 | 2.8 | top |  |
| 13 | Nacreous Shell Necklace (22403) | 4.5 |  |  |  | 4.5 | 12.4 | 4.5 | 3.5 | 4.3 | 4.2 | 4.1 | top |  |
| 14 | Amulet of the Darkmoon (19491) | 8.7 |  |  |  | 8.7 | 9.5 | 8.7 | 5.6 | 7.8 | 8.7 | 12.4 | top, guide |  |
| 15 | Shockseed Amulet (278546) | 10.1 |  |  |  | 10.1 | 12.2 | 10.1 | 8.3 | 9.5 | 9.2 | 9.1 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 4.1 |  |  |  | 4.1 | 12.0 | 4.1 | 2.6 | 3.5 | 3.3 | 3.2 | top |  |
| 17 | Beads of Ogre Might (22150) | 3.6 |  |  |  | 3.6 | 11.7 | 3.6 | 2.9 | 3.2 | 3.2 | 3.1 | top |  |
| 18 | Medallion of Grand Marshal Morris (13091) | 6.5 |  |  |  | 6.5 | 5.9 | 6.5 | 3.7 | 3.1 | 5.2 | 11.1 | top |  |
| 19 | Verek's Collar (11755) | 7.0 |  |  |  | 7.0 | 7.2 | 7.0 | 3.4 | 4.3 | 5.3 | 10.9 | top, guide |  |
| 20 | Pendant of Celerity (22340) | 2.2 |  |  |  | 2.2 | 10.4 | 2.2 | 1.2 | 2.1 | 2.5 | 4.5 | top |  |
| 21 | Whisperchain Amulet (278453) | 8.9 |  |  |  | 8.9 | 10.2 | 8.9 | 7.4 | 8.1 | 7.7 | 8.3 | top |  |
| 22 | Sentimental Locket (276740) | 2.1 |  |  |  | 2.1 | 10.2 | 2.1 | 2.0 | 1.8 | 1.7 | 2.4 | top |  |
| 23 | Prismatic Pendant of Eluding (12048, suffix 1772) | 4.7 |  |  |  | 4.7 | 5.3 | 4.7 | 1.5 | 3.2 | 3.9 | 9.6 | top |  |
| 24 | Eskhandar's Collar (18205) | 7.5 |  |  | 0.6 | 8.1 | 9.4 | 8.1 | 7.0 | 7.6 | 7.5 | 7.3 | top |  |
| 25 | Riptide Pendant (278933) | 7.9 |  |  |  | 7.9 | 9.3 | 7.9 | 7.0 | 7.6 | 7.5 | 7.3 | top |  |
| 26 | Scout's Medallion (19534) | 6.4 |  |  |  | 6.4 | 6.9 | 6.4 | 3.7 | 5.6 | 6.2 | 9.1 | top |  |
| 27 | Jungle Necklace of Eluding (12046, suffix 1769) | 4.5 |  |  |  | 4.5 | 5.0 | 4.5 | 1.4 | 3.0 | 3.6 | 9.1 | top |  |
| 28 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 4.3 |  |  |  | 4.3 | 4.8 | 4.3 | 1.3 | 2.8 | 3.4 | 8.7 | top |  |
| 29 | Swamp Pendant of Eluding (12045, suffix 1767) | 4.3 |  |  |  | 4.3 | 4.8 | 4.3 | 1.3 | 2.8 | 3.4 | 8.7 | top |  |
| 30 | Mark of Captivity (287024) | 6.5 |  |  |  | 6.5 | 6.3 | 6.5 | 4.3 | 4.3 | 5.4 | 8.3 | top |  |
| 31 | Artifact Seeker's Pendant (277202) | 7.3 |  |  |  | 7.3 | 7.8 | 7.3 | 5.0 | 6.4 | 6.8 | 8.2 | top |  |
| 32 | Arctic Pendant of Eluding (12044, suffix 1764) | 4.0 |  |  |  | 4.0 | 4.5 | 4.0 | 1.2 | 2.6 | 3.1 | 8.2 | top |  |
| 42 | Lady Maye's Pendant (14558) | 7.2 |  |  |  | 7.2 | 7.1 | 7.2 | 5.6 | 7.1 | 6.7 | 6.6 | top |  |
| 43 | Umbrinoth's Heart (278913) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | 5.3 | 6.9 | 6.3 | 6.4 | top |  |
| 44 | Emberfury Talisman (12929) | 5.9 |  |  |  | 5.9 | 7.1 | 5.9 | 5.0 | 5.6 | 5.4 | 5.3 | top |  |
| 46 | Seed of Unreason (278271) | 5.9 |  |  |  | 5.9 | 7.1 | 5.9 | 5.8 | 6.4 | 5.9 | 6.0 | top |  |
| 47 | Orb of the Darkmoon (19426) | 6.7 |  |  |  | 6.7 | 6.8 | 6.7 | 5.2 | 6.2 | 6.0 | 6.0 | top |  |
| 51 | Museum Keeper's Chain (281636) | 6.0 |  |  |  | 6.0 | 6.0 | 6.0 | 4.6 | 5.7 | 5.5 | 5.4 | top |  |
| 52 | Barbed Thorn Necklace (18289) | 5.9 |  |  |  | 5.9 | 6.0 | 5.9 | 4.8 | 5.5 | 5.5 | 5.4 | top |  |
| 55 | Beads of Ogre Mojo (22149) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | 4.5 | 5.5 | 5.3 | 5.2 | top |  |
| 89 | Lei of Lilies (1315) | 3.4 |  |  |  | 3.4 | 3.1 | 3.4 | 2.0 | 3.1 | 2.5 | 2.7 | unvalued: unmodelled use |  |

## shoulder (46 of 1639 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of the Hollow God (278431) | 14.6 |  |  |  | 14.6 | 26.4 | 14.6 | 11.4 | 13.7 | 13.0 | 13.0 | top |  |
| 2 | Spaulders of the King's Hunt (278410) | 17.0 |  |  |  | 17.0 | 26.2 | 17.0 | 11.5 | 15.4 | 15.5 | 19.2 | top |  |
| 3 | Doomwarden Spaulders (278987) | 22.8 |  |  |  | 22.8 | 22.1 | 22.8 | 17.4 | 18.0 | 20.3 | 25.3 | top |  |
| 4 | Spiritcaller Spaulders (280956) | 23.0 |  |  | 1.9 | 24.9 | 24.8 | 24.9 | 21.0 | 23.0 | 23.2 | 22.9 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 5 | Mantle of the Greatstag (278212) | 18.8 |  |  |  | 18.8 | 18.8 | 18.8 | 12.2 | 13.6 | 16.4 | 24.9 | top |  |
| 6 | Auroral Epaulets (278607) | 7.8 |  |  |  | 7.8 | 24.5 | 7.8 | 6.7 | 7.6 | 7.3 | 7.4 | top |  |
| 7 | Deepburn Mantle (278946) | 11.1 |  |  |  | 11.1 | 24.4 | 11.1 | 9.5 | 10.4 | 10.3 | 10.1 | top |  |
| 8 | Skyhowl Spaulder (278959) | 13.7 |  |  |  | 13.7 | 23.1 | 13.7 | 11.0 | 12.9 | 12.3 | 12.5 | top |  |
| 9 | Pauldrons of The Five Thunders (227003) | 13.0 |  |  | 1.3 | 14.3 | 22.3 | 14.3 | 11.4 | 13.1 | 12.7 | 12.6 | top |  |
| 10 | Darkspear Epaulets (272106) | 17.9 |  |  |  | 17.9 | 19.9 | 17.9 | 12.4 | 16.3 | 16.9 | 22.2 | top, guide |  |
| 11 | Spiritcaller Spaulders (273934) | 20.2 |  |  | 1.9 | 22.1 | 22.0 | 22.1 | 18.7 | 20.4 | 20.6 | 20.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Defiler's Chain Pauldrons (20158) | 18.0 |  |  | 1.3 | 19.2 | 19.7 | 19.2 | 13.4 | 17.6 | 17.7 | 21.6 | top, guide |  |
| 13 | Dreamless Sky Epaulets (278441) | 10.5 |  |  |  | 10.5 | 21.5 | 10.5 | 8.3 | 10.1 | 9.7 | 9.6 | top |  |
| 14 | Savage Gladiator Shoulders (277117) | 11.0 |  |  | 1.3 | 12.3 | 20.6 | 12.3 | 9.6 | 10.8 | 10.7 | 10.5 | top |  |
| 15 | Skullforged Pauldrons (278925) | 17.3 |  |  |  | 17.3 | 17.7 | 17.3 | 11.7 | 16.0 | 16.1 | 20.5 | top |  |
| 16 | Spaulders of Lost Paths (278421) | 11.8 |  |  |  | 11.8 | 20.4 | 11.8 | 7.5 | 10.2 | 10.9 | 14.4 | top |  |
| 17 | Spiritcaller Mantle (280962) | 18.5 |  |  | 0.5 | 19.0 | 20.1 | 19.0 | 15.2 | 17.7 | 17.1 | 16.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Darkspear Pauldrons (272105) | 14.9 |  |  |  | 14.9 | 16.9 | 14.9 | 10.2 | 13.7 | 14.4 | 19.7 | top |  |
| 19 | Twin Fang Mantle (278660) | 14.9 |  |  |  | 14.9 | 19.6 | 14.9 | 10.8 | 13.7 | 14.0 | 16.7 | top |  |
| 20 | Defiler's Leather Shoulders (20194) | 15.8 |  |  | 1.3 | 17.0 | 18.0 | 17.0 | 12.2 | 15.1 | 15.7 | 19.1 | top |  |
| 21 | Spaulders of The Five Thunders (227019) | 17.8 |  |  | 1.3 | 19.1 | 18.8 | 19.1 | 16.1 | 17.7 | 17.7 | 17.5 | top |  |
| 22 | Defiler's Mail Pauldrons (20203) | 17.7 |  |  | 1.3 | 19.0 | 18.9 | 19.0 | 13.7 | 17.4 | 17.0 | 19.1 | top |  |
| 23 | Truestrike Shoulders (12927) | 6.9 |  |  |  | 6.9 | 19.0 | 6.9 | 5.3 | 6.0 | 5.9 | 5.8 | top |  |
| 24 | Defiler's Lizardhide Shoulders (20175) | 16.1 |  |  | 1.1 | 17.1 | 17.7 | 17.1 | 12.6 | 15.6 | 15.7 | 17.9 | top |  |
| 25 | Spiritcaller Mantle (276540) | 16.0 |  |  | 0.5 | 16.5 | 17.6 | 16.5 | 13.3 | 15.5 | 14.9 | 14.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 27 | Stratholme Militia Shoulderguard (18742) | 13.4 |  |  |  | 13.4 | 14.0 | 13.4 | 8.7 | 12.0 | 12.5 | 16.9 | top |  |
| 28 | Bone Golem Shoulders (18686) | 13.6 |  |  |  | 13.6 | 14.1 | 13.6 | 9.1 | 12.5 | 12.7 | 16.5 | top, guide |  |
| 29 | Gravesilk Mantle (278942) | 16.4 |  |  |  | 16.4 | 16.1 | 16.4 | 11.8 | 14.7 | 14.0 | 14.0 | top |  |
| 30 | Mantle of Malignant Ascension (279482) | 15.2 |  |  |  | 15.2 | 16.3 | 15.2 | 12.7 | 14.6 | 14.0 | 13.9 | top |  |
| 31 | Spiritcaller Epaulets (280944) | 15.4 |  |  | 0.3 | 15.8 | 15.4 | 15.8 | 11.6 | 14.5 | 13.5 | 13.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Beaststalker's Mantle (16679) | 13.6 |  |  | 1.4 | 15.0 | 15.2 | 15.0 | 10.5 | 13.5 | 13.3 | 15.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Spaulders of Containment (287022) | 15.4 |  |  |  | 15.4 | 15.2 | 15.4 | 12.5 | 13.7 | 14.0 | 13.7 | top |  |
| 35 | Darkspear Shoulderguards (272958) | 15.4 |  |  |  | 15.4 | 15.2 | 15.4 | 11.9 | 14.5 | 13.7 | 13.6 | top |  |
| 37 | Shadowcraft Spaulders (16708) | 10.0 |  |  | 1.1 | 11.1 | 13.4 | 11.1 | 7.2 | 9.9 | 10.7 | 15.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Demondash Spaulders (18320) | 13.4 |  |  |  | 13.4 | 14.1 | 13.4 | 9.2 | 11.7 | 12.1 | 14.8 | top |  |
| 42 | Pauldrons of Elements (16669) | 13.0 |  |  | 1.4 | 14.4 | 14.7 | 14.4 | 10.9 | 13.3 | 12.5 | 12.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Defiler's Epaulets (20176) | 13.4 |  |  | 1.1 | 14.4 | 14.0 | 14.4 | 10.7 | 13.3 | 12.7 | 12.7 | set partner |  |
| 48 | Spiritcaller Epaulets (273938) | 13.4 |  |  | 0.3 | 13.7 | 13.4 | 13.7 | 10.1 | 12.6 | 11.7 | 11.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Stormshroud Shoulders (15058) | 11.1 |  |  | 0.6 | 11.7 | 13.2 | 11.7 | 7.8 | 9.6 | 9.6 | 13.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 53 | Mantle of The Five Thunders (227011) | 12.0 |  |  | 1.3 | 13.2 | 12.9 | 13.2 | 10.0 | 12.4 | 11.4 | 11.5 | set partner |  |
| 84 | Wildheart Spaulders (16718) | 8.7 |  |  | 2.0 | 10.7 | 10.3 | 10.7 | 8.5 | 10.4 | 9.6 | 9.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Mantle (16701) | 9.1 |  |  | 1.4 | 10.5 | 10.4 | 10.5 | 8.2 | 9.8 | 9.5 | 9.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Defias Enforcer's Shoulderpads (276741) | 9.0 |  |  |  | 9.0 | 9.9 | 9.0 | 7.2 | 8.1 | 8.0 | 7.8 | unvalued: set not in the sim |  |
| 116 | Magister's Mantle (16689) | 7.2 |  |  | 1.4 | 8.5 | 8.3 | 8.5 | 7.0 | 8.6 | 8.0 | 8.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Devout Mantle (16695) | 6.0 |  |  | 1.4 | 7.4 | 6.9 | 7.4 | 5.9 | 7.7 | 6.8 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Twilight Cultist Mantle (20406) | 1.1 |  |  |  | 1.1 | 1.1 | 1.1 | 0.8 | 0.9 | 0.9 | 0.9 | unvalued: set not in the sim |  |

## back (36 of 1462 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cloak of the Verdant Conclave (278446) | 16.8 |  |  |  | 16.8 | 15.8 | 16.8 | 13.6 | 13.5 | 15.6 | 19.6 | top, current | yes |
| 2 | Omenfur Pelt (278962) | 8.0 |  |  |  | 8.0 | 18.9 | 8.0 | 4.8 | 7.0 | 7.7 | 11.2 | top |  |
| 3 | Regent's Veil (278550) | 10.1 |  |  |  | 10.1 | 18.0 | 10.1 | 6.8 | 7.6 | 8.5 | 10.6 | top |  |
| 4 | Decayer's Drape (278270) | 8.1 |  |  |  | 8.1 | 17.6 | 8.1 | 6.2 | 7.3 | 7.2 | 7.2 | top |  |
| 5 | Eskhandar's Pelt (18204) | 7.4 |  |  | 0.6 | 8.0 | 17.2 | 8.0 | 6.9 | 7.6 | 7.3 | 7.2 | top |  |
| 6 | Cloak of the Unerring (278412) | 8.4 |  |  |  | 8.4 | 16.9 | 8.4 | 6.2 | 7.5 | 7.9 | 9.1 | top |  |
| 7 | Astral Veil (278539) | 8.1 |  |  |  | 8.1 | 16.9 | 8.1 | 6.4 | 7.6 | 7.4 | 7.3 | top |  |
| 8 | Shifting Cloak (18511) | 9.8 |  |  |  | 9.8 | 10.7 | 9.8 | 4.7 | 7.6 | 8.6 | 15.8 | top, guide |  |
| 9 | Stalwart Cloak (272415) | 6.6 |  |  |  | 6.6 | 14.6 | 6.6 | 4.6 | 5.5 | 5.4 | 5.2 | top |  |
| 10 | Howler's Furs (272414) | 5.0 |  |  |  | 5.0 | 13.2 | 5.0 | 4.0 | 4.4 | 4.4 | 4.3 | top |  |
| 11 | Cloak of Wild Majesty (280205) | 12.4 |  |  |  | 12.4 | 10.4 | 12.4 | 9.2 | 10.0 | 11.4 | 11.5 | top |  |
| 12 | Arcanoweave Cloak (272411) | 4.3 |  |  |  | 4.3 | 12.2 | 4.3 | 3.7 | 4.3 | 4.1 | 4.1 | top |  |
| 13 | Phantom Commander Cloak (278259) | 6.7 |  |  |  | 6.7 | 7.5 | 6.7 | 4.0 | 6.2 | 7.1 | 11.8 | top |  |
| 14 | Shroud of Bygone Thrones (278514) | 10.1 |  |  |  | 10.1 | 10.5 | 10.1 | 7.1 | 9.4 | 9.6 | 11.7 | top |  |
| 15 | Drape of the Black March (278917) | 9.3 |  |  |  | 9.3 | 10.9 | 9.3 | 8.2 | 9.2 | 8.7 | 8.6 | top |  |
| 16 | Redoubt Cloak (18495) | 8.5 |  |  |  | 8.5 | 8.1 | 8.5 | 5.2 | 5.4 | 6.9 | 10.9 | top, guide |  |
| 17 | Drape of the Black Thorn (278215) | 9.4 |  |  |  | 9.4 | 10.8 | 9.4 | 7.8 | 8.7 | 8.5 | 8.3 | top |  |
| 18 | Shadow Prowler's Cloak (22269) | 7.2 |  |  |  | 7.2 | 7.7 | 7.2 | 4.3 | 6.3 | 6.9 | 10.0 | top |  |
| 19 | Cloak of the Tidemistress (276737) | 5.7 |  |  |  | 5.7 | 9.8 | 5.7 | 4.0 | 4.8 | 4.7 | 4.5 | top |  |
| 20 | Pale Moon Cloak (18734) | 7.0 |  |  |  | 7.0 | 9.7 | 7.0 | 5.4 | 5.9 | 5.7 | 6.3 | top |  |
| 21 | Sapphiron Drape (17078) | 9.1 |  |  |  | 9.1 | 9.7 | 9.1 | 7.6 | 8.8 | 8.5 | 8.5 | top |  |
| 22 | Fel Cape (279269) | 8.3 |  |  |  | 8.3 | 9.5 | 8.3 | 6.5 | 7.5 | 7.3 | 7.1 | top |  |
| 23 | Chromatic Cloak (18509) | 8.1 |  |  |  | 8.1 | 9.4 | 8.1 | 6.6 | 7.2 | 6.7 | 7.4 | top |  |
| 24 | Stoneskin Gargoyle Cape (13397) | 8.7 |  |  |  | 8.7 | 9.2 | 8.7 | 6.0 | 7.6 | 7.9 | 9.3 | top, guide |  |
| 25 | Blisterbane Wrap (12552) | 5.7 |  |  |  | 5.7 | 6.3 | 5.7 | 3.5 | 5.1 | 5.5 | 9.0 | top |  |
| 27 | Predator's Shroud (287044) | 7.7 |  |  |  | 7.7 | 8.2 | 7.7 | 5.1 | 6.7 | 7.1 | 8.7 | top |  |
| 28 | Cape of the Black Baron (13340) | 5.4 |  |  |  | 5.4 | 6.0 | 5.4 | 3.6 | 5.1 | 5.6 | 8.7 | top |  |
| 29 | Cloak of Earth and Sky (279270) | 8.3 |  |  |  | 8.3 | 8.3 | 8.3 | 5.9 | 7.5 | 7.0 | 7.1 | top |  |
| 30 | Shroud of Arcane Mastery (22330) | 7.2 |  |  |  | 7.2 | 8.2 | 7.2 | 5.1 | 6.6 | 6.2 | 6.2 | top |  |
| 31 | The Emperor's New Cape (11930) | 7.5 |  |  |  | 7.5 | 7.8 | 7.5 | 4.7 | 6.3 | 6.7 | 8.0 | top, guide |  |
| 32 | Deathguard's Cloak (20068) | 7.5 |  |  |  | 7.5 | 8.0 | 7.5 | 5.6 | 6.6 | 6.9 | 7.7 | top |  |
| 33 | Cloak of Warding (18413) | 6.1 |  |  |  | 6.1 | 5.8 | 6.1 | 4.1 | 4.1 | 4.9 | 8.0 | top |  |
| 35 | Adventurer's Cape of the Defender (10258, suffix 990424) | 6.7 |  |  |  | 6.7 | 6.6 | 6.7 | 4.5 | 4.8 | 5.6 | 7.9 | top |  |
| 49 | Phantasmal Cloak (18689) | 7.1 |  |  |  | 7.1 | 7.4 | 7.1 | 5.5 | 6.2 | 6.2 | 6.0 | top |  |
| 50 | Regal Direhorn Drape (280045) | 7.0 |  |  |  | 7.0 | 7.4 | 7.0 | 5.6 | 6.2 | 6.3 | 6.1 | top |  |
| 64 | Hide of the Wild (18510) | 6.7 |  |  |  | 6.7 | 6.7 | 6.7 | 5.3 | 6.3 | 6.1 | 6.0 | top |  |

## chest (42 of 2525 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 18.0 |  |  |  | 18.0 | 34.4 | 18.0 | 12.6 | 16.6 | 18.2 | 25.9 | top |  |
| 2 | Ritualforged Breastplate (280210) | 23.0 |  |  |  | 23.0 | 31.5 | 23.0 | 18.3 | 20.9 | 20.5 | 20.3 | top |  |
| 3 | Blightbark Hauberk (278251) | 18.6 |  |  |  | 18.6 | 31.1 | 18.6 | 14.2 | 17.1 | 16.1 | 16.2 | top |  |
| 4 | Dreambound Husk (278429) | 23.1 |  |  |  | 23.1 | 23.4 | 23.1 | 16.0 | 17.5 | 20.6 | 30.2 | top |  |
| 5 | Cuirass of the Broken Oath (278275) | 26.8 |  |  |  | 26.8 | 29.1 | 26.8 | 19.4 | 24.9 | 24.9 | 30.1 | top, current | yes |
| 6 | Tunic of the Restless (278449) | 18.1 |  |  |  | 18.1 | 29.6 | 18.1 | 11.6 | 15.8 | 16.6 | 23.4 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 19.1 |  |  |  | 19.1 | 29.6 | 19.1 | 14.9 | 17.9 | 18.2 | 21.7 | top |  |
| 8 | Wildfang Chainmail (278544) | 21.0 |  |  |  | 21.0 | 29.4 | 21.0 | 14.3 | 19.2 | 19.2 | 23.7 | top |  |
| 9 | Spiritcaller Armor (280955) | 25.1 |  |  | 1.9 | 27.0 | 28.4 | 27.0 | 22.3 | 25.3 | 24.6 | 24.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Furbolg Rib Protector (280084) | 15.2 |  |  |  | 15.2 | 27.9 | 15.2 | 10.0 | 13.2 | 13.8 | 17.7 | top, guide |  |
| 11 | Warhide Vest (278973) | 24.0 |  |  |  | 24.0 | 24.7 | 24.0 | 16.1 | 21.8 | 22.1 | 27.8 | top |  |
| 12 | Breastplate of Bloodthirst (12757) | 18.4 |  |  |  | 18.4 | 27.6 | 18.4 | 12.4 | 16.4 | 17.5 | 23.1 | top |  |
| 13 | Robe of Withered Boughs (278236) | 11.2 |  |  |  | 11.2 | 27.1 | 11.2 | 9.0 | 10.5 | 10.3 | 10.1 | top |  |
| 14 | Onyxia Scale Breastplate (15141) | 24.9 |  |  |  | 24.9 | 26.3 | 24.9 | 18.5 | 23.1 | 22.3 | 25.5 | top |  |
| 15 | Spiritcaller Embrace (280961) | 23.9 |  |  | 0.5 | 24.4 | 25.4 | 24.4 | 19.2 | 22.8 | 21.6 | 21.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Savage Gladiator Chain (11726) | 21.3 |  |  | 1.3 | 22.6 | 25.1 | 22.6 | 17.8 | 20.8 | 20.9 | 23.5 | top, guide |  |
| 17 | Chain of The Five Thunders (227024) | 21.9 |  |  | 1.3 | 23.2 | 24.5 | 23.2 | 19.2 | 21.8 | 21.1 | 20.9 | top |  |
| 18 | Dawn Armor (252483) | 14.2 |  |  |  | 14.2 | 24.3 | 14.2 | 9.4 | 13.4 | 14.4 | 22.0 | top |  |
| 19 | Chain of the Dark Elder (278314) | 21.1 |  |  |  | 21.1 | 22.1 | 21.1 | 16.6 | 20.0 | 20.2 | 24.2 | top |  |
| 20 | Breastplate of the Drowned Moon (278931) | 22.4 |  |  |  | 22.4 | 24.0 | 22.4 | 18.5 | 21.4 | 20.3 | 20.3 | top |  |
| 21 | Robes of Dark Summons (280057) | 8.9 |  |  |  | 8.9 | 23.4 | 8.9 | 6.9 | 7.8 | 7.9 | 7.6 | top |  |
| 22 | Beaststalker's Tunic (16674) | 19.4 |  |  | 1.4 | 20.8 | 21.3 | 20.8 | 14.7 | 19.0 | 19.1 | 23.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Ogre Forged Hauberk (18530) | 19.8 |  |  |  | 19.8 | 21.6 | 19.8 | 14.5 | 18.3 | 18.4 | 22.4 | top, guide |  |
| 25 | Vest of The Five Thunders (227004) | 19.8 |  |  | 1.3 | 21.1 | 22.1 | 21.1 | 16.0 | 19.9 | 18.5 | 18.7 | top |  |
| 26 | Shadowcraft Tunic (16721) | 13.3 |  |  | 1.1 | 14.4 | 21.3 | 14.4 | 9.1 | 13.0 | 13.5 | 18.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Spiritcaller Breastplate (280950) | 20.8 |  |  | 0.3 | 21.1 | 20.6 | 21.1 | 15.5 | 19.4 | 18.0 | 18.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 28 | Songbird Blouse (13378) | 17.0 |  |  |  | 17.0 | 17.2 | 17.0 | 11.4 | 13.1 | 14.9 | 20.8 | top |  |
| 29 | Scales of the Devourer (282027) | 19.7 |  |  |  | 19.7 | 20.7 | 19.7 | 14.6 | 17.4 | 17.9 | 20.5 | top |  |
| 30 | Tunic of The Five Thunders (227016) | 18.7 |  |  | 1.3 | 20.0 | 20.7 | 20.0 | 15.8 | 19.0 | 17.5 | 17.7 | top |  |
| 31 | Starshaper Vestments (278307) | 18.8 |  |  |  | 18.8 | 19.9 | 18.8 | 15.6 | 18.0 | 17.3 | 17.2 | top |  |
| 32 | Bloodmail Hauberk (14611) | 17.8 |  |  | 1.3 | 19.2 | 19.2 | 19.2 | 12.9 | 16.3 | 16.0 | 19.9 | top |  |
| 33 | Vest of Elements (16666) | 17.8 |  |  | 1.4 | 19.2 | 19.7 | 19.2 | 15.1 | 17.8 | 17.1 | 17.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Defias Enforcer's Chest (287020) | 13.1 |  |  |  | 13.1 | 14.1 | 13.1 | 8.9 | 11.7 | 12.5 | 16.9 | unvalued: set not in the sim |  |
| 85 | Dreadmist Robe (16700) | 12.3 |  |  | 1.4 | 13.7 | 14.0 | 13.7 | 9.9 | 12.9 | 11.9 | 11.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Stormshroud Armor (15056) | 10.7 |  |  | 0.6 | 11.2 | 13.6 | 11.2 | 8.5 | 9.9 | 9.6 | 13.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 102 | Wildheart Vest (16706) | 11.0 |  |  | 2.0 | 13.0 | 12.3 | 13.0 | 9.7 | 12.6 | 11.2 | 11.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 113 | Cadaverous Armor (14637) | 11.2 |  |  | 0.4 | 11.6 | 12.3 | 11.6 | 8.8 | 9.9 | 10.0 | 11.8 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 117 | The Postmaster's Tunic (13388) | 11.1 |  |  | 1.1 | 12.3 | 11.9 | 12.3 | 9.6 | 11.9 | 11.1 | 11.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 123 | Devout Robe (16690) | 10.2 |  |  | 1.4 | 11.6 | 11.0 | 11.6 | 8.8 | 11.5 | 10.3 | 10.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 124 | Magister's Robes (16688) | 10.1 |  |  | 1.4 | 11.5 | 11.0 | 11.5 | 9.1 | 11.6 | 10.5 | 10.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Dragonscale Breastplate (8367) | 10.8 |  |  |  | 10.8 | 11.1 | 10.8 | 8.0 | 9.0 | 8.7 | 9.8 | unvalued: unmodelled use |  |
| 240 | Twilight Cultist Robe (20407) | 1.4 |  |  |  | 1.4 | 1.4 | 1.4 | 1.1 | 1.2 | 1.1 | 1.2 | unvalued: set not in the sim |  |

## wrist (40 of 1496 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 14.5 |  |  |  | 14.5 | 21.7 | 14.5 | 10.3 | 11.3 | 13.8 | 16.0 | top |  |
| 2 | Kindred Bands (278499) | 13.2 |  |  |  | 13.2 | 21.6 | 13.2 | 8.7 | 12.0 | 12.3 | 16.1 | top, current | yes |
| 3 | Nightwarden Bindings (278977) | 9.0 |  |  |  | 9.0 | 21.5 | 9.0 | 5.5 | 7.9 | 8.6 | 12.3 | top |  |
| 4 | Astral Bindings (278300) | 15.8 |  |  |  | 15.8 | 15.2 | 15.8 | 12.0 | 12.4 | 14.1 | 17.4 | top |  |
| 5 | Stillwind's Bindings (278502) | 8.5 |  |  |  | 8.5 | 16.9 | 8.5 | 5.3 | 7.4 | 7.9 | 10.8 | top |  |
| 6 | Bracers of Unending Watch (278978) | 16.4 |  |  |  | 16.4 | 14.0 | 16.4 | 12.2 | 12.9 | 14.9 | 14.9 | top |  |
| 7 | Blackmist Armguards (12966) | 6.9 |  |  |  | 6.9 | 15.1 | 6.9 | 5.2 | 5.8 | 5.7 | 6.0 | top |  |
| 8 | Time-Forgotten Bindings (287041) | 6.9 |  |  |  | 6.9 | 14.8 | 6.9 | 4.7 | 5.9 | 5.6 | 5.5 | top |  |
| 9 | Dreamsap Wristguards (278542) | 7.1 |  |  |  | 7.1 | 14.8 | 7.1 | 5.4 | 6.9 | 6.2 | 6.4 | top |  |
| 10 | Slashclaw Bracers (13211) | 6.8 |  |  |  | 6.8 | 14.7 | 6.8 | 4.3 | 6.0 | 5.8 | 7.3 | top, guide |  |
| 11 | Vambraces of Echoing Stone (279494) | 13.0 |  |  |  | 13.0 | 14.3 | 13.0 | 11.0 | 12.4 | 11.9 | 11.8 | top |  |
| 12 | Bracers of Elsewhere (278943) | 12.7 |  |  |  | 12.7 | 14.2 | 12.7 | 9.5 | 11.5 | 11.1 | 11.0 | top |  |
| 13 | Moonwake Bands (278210) | 6.3 |  |  |  | 6.3 | 14.1 | 6.3 | 4.6 | 5.8 | 5.4 | 5.5 | top |  |
| 14 | Forest Stalker's Bracers (19587) | 9.8 |  |  |  | 9.8 | 10.6 | 9.8 | 6.5 | 8.8 | 9.6 | 13.3 | top |  |
| 15 | Sky-Shorn Bracers (278473) | 10.3 |  |  |  | 10.3 | 10.6 | 10.3 | 6.9 | 9.6 | 9.7 | 12.8 | top |  |
| 16 | Bracers of Natural Order (278458) | 12.2 |  |  |  | 12.2 | 12.5 | 12.2 | 9.8 | 11.3 | 11.0 | 10.9 | top |  |
| 17 | Black Court Bindings (279047) | 4.2 |  |  |  | 4.2 | 12.3 | 4.2 | 2.9 | 3.5 | 3.5 | 3.4 | top |  |
| 18 | Beaststalker's Bindings (16681) | 8.5 |  |  | 1.4 | 9.9 | 10.4 | 9.9 | 6.8 | 8.9 | 9.3 | 12.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Snowdrift Bindings (278321) | 11.8 |  |  |  | 11.8 | 12.2 | 11.8 | 9.3 | 11.3 | 10.6 | 10.5 | top |  |
| 20 | Bands of the Abyss (278435) | 8.9 |  |  |  | 8.9 | 9.6 | 8.9 | 5.8 | 7.9 | 8.6 | 11.9 | top |  |
| 21 | Forest Stalker's Bracers (19589) | 8.6 |  |  |  | 8.6 | 9.3 | 8.6 | 5.7 | 7.7 | 8.4 | 11.7 | top |  |
| 22 | Bindings of The Five Thunders (227001) | 9.6 |  |  | 1.3 | 10.9 | 11.7 | 10.9 | 8.5 | 10.2 | 9.7 | 9.7 | top |  |
| 23 | Bracers of the Unmade King (280208) | 10.6 |  |  |  | 10.6 | 11.5 | 10.6 | 8.1 | 9.8 | 9.5 | 9.4 | top |  |
| 24 | Tranquil Wristguards (279256) | 11.2 |  |  |  | 11.2 | 11.4 | 11.2 | 8.7 | 10.2 | 9.9 | 9.7 | top, guide |  |
| 25 | Bands of The Five Thunders (227017) | 9.9 |  |  | 1.3 | 11.2 | 11.3 | 11.2 | 9.1 | 10.4 | 10.1 | 10.0 | top |  |
| 26 | Magistrate's Cuffs (18726) | 9.0 |  |  |  | 9.0 | 8.7 | 9.0 | 5.6 | 5.9 | 7.3 | 11.3 | top |  |
| 27 | Stormroot Bindings (278213) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | 8.3 | 9.8 | 9.5 | 9.5 | top |  |
| 28 | Shadowcraft Bracers (16710) | 6.8 |  |  | 1.1 | 7.9 | 8.4 | 7.9 | 5.2 | 7.1 | 7.6 | 10.6 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Bindings of Elements (16671) | 6.9 |  |  | 1.4 | 8.3 | 10.4 | 8.3 | 6.4 | 7.9 | 7.2 | 7.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Blackmaw Bindings (287030) | 7.5 |  |  |  | 7.5 | 7.9 | 7.5 | 5.1 | 7.0 | 7.2 | 10.2 | top |  |
| 31 | Satyrhide Armbands (270125) | 7.1 |  |  |  | 7.1 | 7.4 | 7.1 | 4.6 | 6.7 | 6.9 | 9.8 | top |  |
| 32 | Spiritbound Wristguards (278257) | 9.6 |  |  |  | 9.6 | 9.2 | 9.6 | 6.9 | 8.9 | 8.1 | 8.3 | top |  |
| 35 | Rubicund Armguards (11679) | 9.1 |  |  |  | 9.1 | 9.4 | 9.1 | 6.0 | 7.9 | 8.1 | 9.5 | guide |  |
| 37 | Rootsilk Cuffs (279511) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | 7.0 | 8.6 | 8.2 | 8.1 | top |  |
| 38 | Windtalker's Wristguards (19582) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | 7.3 | 8.7 | 8.2 | 8.2 | top |  |
| 42 | Bracers of The Five Thunders (227009) | 7.9 |  |  | 1.3 | 9.1 | 8.9 | 9.1 | 7.0 | 8.7 | 7.9 | 8.1 | top |  |
| 73 | Dreadmist Bracers (16703) | 6.0 |  |  | 1.4 | 7.4 | 7.2 | 7.4 | 5.8 | 7.1 | 6.7 | 6.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Magister's Bindings (16683) | 5.4 |  |  | 1.4 | 6.8 | 7.0 | 6.8 | 5.2 | 6.7 | 6.0 | 6.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Wildheart Bracers (16714) | 4.5 |  |  | 2.0 | 6.5 | 6.3 | 6.5 | 5.7 | 6.6 | 6.2 | 6.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Devout Bracers (16697) | 4.7 |  |  | 1.4 | 6.1 | 5.8 | 6.1 | 4.7 | 5.9 | 5.3 | 5.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (48 of 1768 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Talons of the Iron Raven (279503) | 24.7 |  |  |  | 24.7 | 23.9 | 24.7 | 19.7 | 20.8 | 23.4 | 29.4 | top | yes |
| 2 | Storm Gauntlets (12632) | 8.7 | 12.0 |  |  | 20.8 | 28.9 | 20.8 | 18.9 | 19.7 | 19.7 | 19.6 | top, current |  |
| 3 | Legionmaster's Handgrips (278988) | 16.7 |  |  |  | 16.7 | 28.7 | 16.7 | 13.5 | 15.3 | 14.8 | 14.8 | top |  |
| 4 | Songwood Grasps (278941) | 15.3 |  |  |  | 15.3 | 28.5 | 15.3 | 11.6 | 12.5 | 14.1 | 14.0 | top |  |
| 5 | Gloves of Bitter Service (278464) | 18.2 |  |  |  | 18.2 | 26.2 | 18.2 | 13.7 | 13.7 | 16.2 | 21.9 | top |  |
| 6 | Spiritcaller Grips (280952) | 15.7 |  |  | 1.9 | 17.6 | 25.8 | 17.6 | 14.4 | 16.2 | 16.0 | 15.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 7 | Thunderwake Handguards (278510) | 14.5 |  |  |  | 14.5 | 25.8 | 14.5 | 11.1 | 13.0 | 12.7 | 12.5 | top |  |
| 8 | Mooncrusher Handguards (278924) | 21.8 |  |  |  | 21.8 | 21.2 | 21.8 | 16.7 | 17.3 | 19.4 | 23.9 | top |  |
| 9 | Voone's Vice Grips (13963) | 10.6 |  |  |  | 10.6 | 22.9 | 10.6 | 7.1 | 9.1 | 9.3 | 10.9 | top, guide |  |
| 10 | Spiritcaller Grips (273933) | 13.6 |  |  | 1.9 | 15.4 | 22.9 | 15.4 | 12.7 | 14.3 | 14.1 | 14.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Spiritcaller Gloves (280958) | 14.5 |  |  | 0.5 | 15.0 | 22.7 | 15.0 | 11.3 | 13.9 | 13.1 | 13.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 12 | Skyfury Gauntlets (20133) | 12.7 |  |  |  | 12.7 | 22.0 | 12.7 | 10.4 | 11.6 | 11.3 | 11.1 | top |  |
| 13 | Gauntlets of The Five Thunders (227006) | 11.6 |  |  | 1.3 | 12.9 | 20.6 | 12.9 | 9.9 | 12.1 | 11.3 | 11.4 | top |  |
| 14 | Longwatch Handguards (278205) | 15.1 |  |  |  | 15.1 | 16.7 | 15.1 | 10.7 | 14.6 | 14.8 | 20.4 | top |  |
| 15 | Starbreaker Gauntlets (278496) | 18.9 |  |  |  | 18.9 | 20.2 | 18.9 | 16.1 | 18.1 | 17.5 | 17.4 | top |  |
| 16 | Spiritcaller Gloves (276539) | 12.6 |  |  | 0.5 | 13.1 | 20.0 | 13.1 | 9.9 | 12.1 | 11.4 | 11.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 17 | Felclaw Gauntlets (278655) | 16.6 |  |  |  | 16.6 | 17.2 | 16.6 | 11.0 | 15.1 | 15.4 | 19.7 | top |  |
| 18 | Mourning Handguards (279257) | 16.9 |  |  |  | 16.9 | 17.4 | 16.9 | 11.2 | 15.2 | 15.5 | 19.6 | top, guide |  |
| 19 | Quickdraw Gloves (18377) | 13.4 |  |  |  | 13.4 | 13.4 | 13.4 | 8.2 | 9.9 | 11.6 | 19.3 | top |  |
| 20 | Raider Gloves (272099) | 14.4 |  |  |  | 14.4 | 15.5 | 14.4 | 9.4 | 12.8 | 13.9 | 19.1 | top |  |
| 21 | Gloves of Stolen Divinity (280209) | 15.3 |  |  |  | 15.3 | 17.4 | 15.3 | 11.2 | 14.2 | 14.8 | 19.1 | top |  |
| 22 | Godhunter Grips (278390) | 13.7 |  |  |  | 13.7 | 18.7 | 13.7 | 9.5 | 12.2 | 13.0 | 16.7 | top |  |
| 23 | Soulwake Gauntlets (278438) | 16.0 |  |  |  | 16.0 | 16.8 | 16.0 | 12.2 | 14.9 | 13.7 | 13.8 | top |  |
| 24 | Gauntlets of Deftness (22410) | 13.7 |  |  |  | 13.7 | 14.3 | 13.7 | 9.0 | 12.2 | 12.6 | 16.6 | top, guide |  |
| 26 | Raider Handguards (272101) | 16.3 |  |  |  | 16.3 | 16.3 | 16.3 | 12.5 | 15.0 | 14.4 | 14.2 | top |  |
| 27 | Raider Gloves (272100) | 12.2 |  |  |  | 12.2 | 13.1 | 12.2 | 8.0 | 10.9 | 11.8 | 16.3 | top |  |
| 29 | Plaguebat Fur Gloves (18744) | 12.1 |  |  |  | 12.1 | 12.4 | 12.1 | 7.8 | 9.4 | 10.4 | 16.0 | top |  |
| 30 | Fists of The Five Thunders (227022) | 13.5 |  |  | 1.3 | 14.8 | 16.0 | 14.8 | 12.6 | 14.1 | 13.6 | 13.5 | top |  |
| 32 | Gauntlets of Elements (16672) | 7.8 |  |  | 1.4 | 9.2 | 15.9 | 9.2 | 7.1 | 8.9 | 7.9 | 8.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Grips of Tortured Worlds (278923) | 13.9 |  |  |  | 13.9 | 15.7 | 13.9 | 12.0 | 13.6 | 13.3 | 12.8 | top |  |
| 35 | Desertstalkers's Gauntlets (20713) | 13.7 |  |  |  | 13.7 | 14.2 | 13.7 | 9.2 | 12.3 | 12.6 | 15.6 | top |  |
| 36 | Gloves of Flourishing Grace (278407) | 14.4 |  |  |  | 14.4 | 15.5 | 14.4 | 11.3 | 13.5 | 12.9 | 12.6 | top |  |
| 37 | Gemcutter's Grips (278918) | 13.9 |  |  |  | 13.9 | 15.4 | 13.9 | 11.6 | 12.9 | 12.6 | 12.6 | top |  |
| 38 | Dreadmist Wraps (16705) | 6.5 |  |  | 1.4 | 7.9 | 15.3 | 7.9 | 5.7 | 7.5 | 6.7 | 6.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Spiritcaller Gauntlets (280949) | 14.8 |  |  | 0.3 | 15.2 | 15.0 | 15.2 | 11.6 | 14.1 | 13.5 | 13.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 42 | Bloodmail Gauntlets (14615) | 12.5 |  |  | 1.3 | 13.8 | 15.0 | 13.8 | 11.7 | 13.2 | 12.6 | 12.6 | top |  |
| 43 | Gloves of Unbound Thought (279485) | 14.0 |  |  |  | 14.0 | 15.0 | 14.0 | 11.6 | 13.7 | 13.0 | 12.8 | top |  |
| 44 | Beaststalker's Gloves (16676) | 11.8 |  |  | 1.4 | 13.2 | 13.3 | 13.2 | 9.1 | 12.3 | 12.0 | 15.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Savage Gladiator Grips (11730) | 12.5 |  |  | 1.3 | 13.8 | 14.1 | 13.8 | 10.1 | 12.6 | 12.6 | 14.2 | top |  |
| 46 | Stormshroud Gloves (21278) | 4.5 |  |  | 0.6 | 5.0 | 14.0 | 5.0 | 4.6 | 5.0 | 4.7 | 4.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Spiritcaller Gauntlets (273937) | 12.8 |  |  | 0.3 | 13.2 | 13.0 | 13.2 | 10.0 | 12.3 | 11.7 | 11.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 55 | Shadowcraft Gloves (16712) | 9.6 |  |  | 1.1 | 10.7 | 11.1 | 10.7 | 7.4 | 9.9 | 9.9 | 12.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Scalegut Clenchers (275616) | 12.3 |  |  |  | 12.3 | 12.8 | 12.3 | 8.1 | 10.5 | 10.9 | 12.9 | guide |  |
| 72 | Grasp of The Five Thunders (227014) | 10.2 |  |  | 1.3 | 11.5 | 11.1 | 11.5 | 8.6 | 10.9 | 9.8 | 10.1 | set partner |  |
| 120 | Cadaverous Gloves (14640) | 7.9 |  |  | 0.4 | 8.3 | 8.8 | 8.3 | 6.8 | 7.5 | 7.4 | 7.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 133 | Magister's Gloves (16684) | 6.7 |  |  | 1.4 | 8.0 | 7.6 | 8.0 | 6.2 | 8.0 | 7.1 | 7.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 148 | Devout Gloves (16692) | 5.9 |  |  | 1.4 | 7.3 | 6.8 | 7.3 | 5.4 | 7.2 | 6.3 | 6.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 156 | Wildheart Gloves (16717) | 4.2 |  |  | 2.0 | 6.2 | 5.6 | 6.2 | 4.9 | 6.5 | 5.4 | 5.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (45 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 18.9 |  |  |  | 18.9 | 19.2 | 18.9 | 11.4 | 13.8 | 17.3 | 29.5 | top |  |
| 2 | Lover's Guile (278965) | 13.4 |  |  |  | 13.4 | 23.8 | 13.4 | 8.9 | 11.9 | 12.7 | 16.7 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 16.9 |  |  |  | 16.9 | 23.7 | 16.9 | 13.5 | 15.4 | 15.2 | 15.0 | top, current |  |
| 4 | Waistband of Ala'ro (278320) | 15.1 |  |  |  | 15.1 | 23.1 | 15.1 | 11.5 | 13.6 | 13.3 | 13.0 | top |  |
| 5 | Darklash Girdle (278951) | 18.8 |  |  |  | 18.8 | 20.4 | 18.8 | 13.4 | 17.6 | 17.6 | 21.9 | top | yes |
| 6 | Wildkeeper's Cord (278204) | 10.4 |  |  |  | 10.4 | 21.8 | 10.4 | 7.5 | 9.5 | 9.0 | 9.1 | top |  |
| 7 | Moonsplitter Cord (278308) | 11.7 |  |  |  | 11.7 | 21.1 | 11.7 | 8.3 | 11.6 | 11.9 | 16.8 | top |  |
| 8 | Girdle of The Five Thunders (227018) | 11.3 |  |  | 1.3 | 12.6 | 20.7 | 12.6 | 10.2 | 11.7 | 11.4 | 11.2 | top |  |
| 9 | Belt of Endless Marches (278256) | 15.2 |  |  |  | 15.2 | 15.6 | 15.2 | 9.7 | 14.2 | 14.4 | 20.0 | top |  |
| 10 | Blackmaw Chain Belt (280067) | 13.9 |  |  |  | 13.9 | 14.8 | 13.9 | 7.7 | 11.0 | 11.9 | 19.0 | top, guide |  |
| 11 | Webwoven Sash (278659) | 10.0 |  |  |  | 10.0 | 17.9 | 10.0 | 7.6 | 9.3 | 9.0 | 8.8 | top |  |
| 12 | Starcaller Cord (279489) | 16.8 |  |  |  | 16.8 | 17.8 | 16.8 | 12.9 | 15.4 | 14.9 | 14.7 | top |  |
| 13 | Winterhide Cinch (278616) | 17.0 |  |  |  | 17.0 | 17.7 | 17.0 | 14.6 | 16.3 | 16.1 | 15.9 | top |  |
| 14 | Girdle of Soothing Winds (278295) | 16.6 |  |  |  | 16.6 | 17.5 | 16.6 | 13.2 | 15.8 | 14.9 | 14.7 | top |  |
| 15 | Marksman's Girdle (22232) | 8.6 |  |  |  | 8.6 | 17.0 | 8.6 | 5.2 | 7.8 | 8.3 | 12.7 | top |  |
| 16 | Veilpiercer Girdle (280070) | 11.7 |  |  |  | 11.7 | 11.2 | 11.7 | 6.9 | 8.0 | 9.8 | 16.8 | top |  |
| 17 | Belt of Faded Steps (278416) | 15.4 |  |  |  | 15.4 | 16.6 | 15.4 | 12.7 | 14.6 | 14.0 | 13.9 | top |  |
| 18 | Vosh'gajin's Strand (13962) | 11.4 |  |  |  | 11.4 | 12.4 | 11.4 | 7.0 | 7.9 | 9.2 | 16.6 | top |  |
| 19 | Grovemender's Cinch (278392) | 15.2 |  |  |  | 15.2 | 16.2 | 15.2 | 12.4 | 14.6 | 13.8 | 13.7 | top |  |
| 20 | Bloodmail Belt (14614) | 12.6 |  |  | 1.3 | 13.9 | 14.4 | 13.9 | 10.4 | 12.8 | 13.0 | 15.3 | top |  |
| 21 | Cord of The Five Thunders (227008) | 13.0 |  |  | 1.3 | 14.2 | 15.3 | 14.2 | 11.9 | 13.7 | 13.0 | 12.9 | top |  |
| 22 | Ban'thok Sash (11662) | 6.9 |  |  |  | 6.9 | 14.8 | 6.9 | 5.4 | 6.5 | 6.3 | 6.2 | top |  |
| 23 | Warpwood Binding (18393) | 12.7 |  |  |  | 12.7 | 14.1 | 12.7 | 9.4 | 11.9 | 11.8 | 14.4 | top, guide |  |
| 24 | Nagmara's Whipping Belt (11866) | 11.0 |  |  |  | 11.0 | 10.6 | 11.0 | 7.2 | 7.2 | 9.1 | 14.3 | top |  |
| 26 | Defiler's Chain Girdle (20150) | 11.4 |  |  | 1.3 | 12.7 | 14.1 | 12.7 | 10.8 | 11.8 | 11.5 | 11.4 | top |  |
| 27 | Sash of the Grand Hunt (22207) | 12.1 |  |  |  | 12.1 | 12.6 | 12.1 | 8.0 | 10.7 | 11.0 | 13.9 | top |  |
| 28 | Defiler's Mail Girdle (20195) | 11.7 |  |  | 1.3 | 12.9 | 13.8 | 12.9 | 10.6 | 12.5 | 11.7 | 11.6 | top |  |
| 29 | Windseeker's Belt (272410) | 12.9 |  |  |  | 12.9 | 13.6 | 12.9 | 10.7 | 11.7 | 11.8 | 11.6 | top |  |
| 30 | Belt of the Trickster (22325) | 9.4 |  |  |  | 9.4 | 10.2 | 9.4 | 5.7 | 8.4 | 9.2 | 13.5 | top |  |
| 31 | Scalegut Belt (275617) | 12.0 |  |  |  | 12.0 | 12.6 | 12.0 | 7.8 | 10.3 | 10.8 | 13.4 | top, guide |  |
| 32 | Sash of The Five Thunders (227010) | 11.7 |  |  | 1.3 | 13.0 | 13.2 | 13.0 | 10.2 | 12.5 | 11.4 | 11.6 | top |  |
| 33 | Frostwolf Mail Belt (19088) | 11.6 |  |  |  | 11.6 | 11.9 | 11.6 | 7.9 | 10.6 | 10.6 | 12.9 | guide |  |
| 34 | Stormseeker's Girdle (272399) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | 10.0 | 12.3 | 11.6 | 11.5 | top |  |
| 35 | Beaststalker's Belt (16680) | 10.2 |  |  | 1.4 | 11.6 | 11.7 | 11.6 | 8.5 | 11.0 | 10.6 | 12.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Shadowcraft Belt (16713) | 9.4 |  |  | 1.1 | 10.5 | 10.9 | 10.5 | 7.2 | 9.7 | 9.8 | 12.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Belt of the Archmage (18405) | 11.6 |  |  |  | 11.6 | 12.6 | 11.6 | 9.9 | 11.5 | 10.9 | 10.8 | top |  |
| 40 | Defiler's Cloth Girdle (20163) | 10.2 |  |  | 1.1 | 11.3 | 12.4 | 11.3 | 9.7 | 10.9 | 10.4 | 10.4 | top |  |
| 44 | Defiler's Leather Girdle (20190) | 9.6 |  |  | 1.3 | 10.9 | 12.3 | 10.9 | 9.6 | 10.3 | 10.0 | 9.9 | set partner |  |
| 49 | Cord of Elements (16673) | 10.1 |  |  | 1.4 | 11.4 | 11.7 | 11.4 | 9.0 | 11.1 | 10.2 | 10.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Defiler's Lizardhide Girdle (20171) | 9.9 |  |  | 1.1 | 10.9 | 11.7 | 10.9 | 9.1 | 10.8 | 10.0 | 10.0 | set partner |  |
| 76 | Cadaverous Belt (14636) | 9.2 |  |  | 0.4 | 9.6 | 10.2 | 9.6 | 6.9 | 8.0 | 8.2 | 9.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 92 | Wildheart Belt (16716) | 7.6 |  |  | 2.0 | 9.6 | 9.1 | 9.6 | 7.5 | 9.4 | 8.6 | 8.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Dreadmist Belt (16702) | 7.8 |  |  | 1.4 | 9.2 | 9.2 | 9.2 | 7.1 | 8.9 | 8.2 | 8.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Magister's Belt (16685) | 7.0 |  |  | 1.4 | 8.4 | 8.4 | 8.4 | 6.8 | 8.4 | 7.9 | 7.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Devout Belt (16696) | 5.6 |  |  | 1.4 | 7.0 | 6.4 | 7.0 | 5.5 | 7.3 | 6.4 | 6.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (48 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Greatbear Legguards (278958) | 26.8 |  |  |  | 26.8 | 26.5 | 26.8 | 19.3 | 21.3 | 24.3 | 32.7 | top |  |
| 2 | Outrider's Chain Leggings (22673) | 21.6 |  |  |  | 21.6 | 31.8 | 21.6 | 14.7 | 19.5 | 20.4 | 27.3 | top |  |
| 3 | Dusksong Dungarees (278294) | 25.9 |  |  |  | 25.9 | 27.6 | 25.9 | 19.6 | 23.4 | 24.1 | 30.4 | top, current |  |
| 4 | Prestor's Stride (278553) | 21.1 |  |  |  | 21.1 | 29.7 | 21.1 | 13.9 | 18.8 | 19.3 | 24.3 | top |  |
| 5 | Dreadspun Legwraps (278934) | 16.2 |  |  |  | 16.2 | 29.4 | 16.2 | 13.2 | 14.9 | 14.3 | 14.9 | top |  |
| 6 | Leggings of the White Summit (278319) | 17.3 |  |  |  | 17.3 | 29.2 | 17.3 | 13.8 | 15.6 | 15.4 | 15.0 | top |  |
| 7 | Overgrowth Leggings (279516) | 20.7 |  |  |  | 20.7 | 28.8 | 20.7 | 15.9 | 18.9 | 18.3 | 18.0 | top |  |
| 8 | Leggings of Forgotten Duty (278248) | 22.5 |  |  |  | 22.5 | 22.0 | 22.5 | 16.2 | 16.4 | 19.6 | 27.6 | top |  |
| 9 | Nightsaber Leggings (279488) | 18.5 |  |  |  | 18.5 | 27.5 | 18.5 | 11.6 | 16.0 | 17.0 | 22.3 | top |  |
| 10 | Wildweave Pants (278389) | 14.5 |  |  |  | 14.5 | 27.1 | 14.5 | 11.1 | 13.4 | 13.0 | 12.8 | top |  |
| 11 | Spiritcaller Leggings (280954) | 23.4 |  |  | 1.9 | 25.3 | 26.7 | 25.3 | 20.9 | 23.6 | 23.0 | 22.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Legguards of the Chromatic Defier (12903) | 20.9 |  |  |  | 20.9 | 22.1 | 20.9 | 14.1 | 18.7 | 19.5 | 26.1 | top, guide |  |
| 13 | Leggings of Borrowed Flesh (278436) | 19.5 |  |  |  | 19.5 | 21.2 | 19.5 | 13.8 | 18.8 | 18.9 | 25.6 | top |  |
| 14 | Outrider's Leather Pants (22740) | 21.3 |  |  |  | 21.3 | 23.4 | 21.3 | 14.5 | 19.0 | 19.7 | 25.0 | top |  |
| 15 | Leggings of Ancient Council (278443) | 23.1 |  |  |  | 23.1 | 24.9 | 23.1 | 18.9 | 21.6 | 20.8 | 20.6 | top |  |
| 16 | Kilt of The Five Thunders (227005) | 15.4 |  |  | 1.3 | 16.6 | 24.3 | 16.6 | 12.9 | 15.6 | 14.6 | 14.7 | top |  |
| 17 | Warstrife Leggings (11821) | 17.8 |  |  |  | 17.8 | 18.2 | 17.8 | 10.4 | 12.6 | 14.7 | 23.8 | top |  |
| 18 | Spiritcaller Leggings (273932) | 20.4 |  |  | 1.9 | 22.3 | 23.7 | 22.3 | 18.5 | 20.8 | 20.3 | 20.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 19 | Spiritcaller Kilt (280960) | 22.2 |  |  | 0.5 | 22.7 | 22.9 | 22.7 | 17.7 | 20.7 | 20.3 | 20.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Spiritcaller Pants (280947) | 21.8 |  |  | 0.3 | 22.2 | 22.8 | 22.2 | 17.0 | 20.9 | 19.4 | 19.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 21 | Moonscribe Trousers (278520) | 15.0 |  |  |  | 15.0 | 22.7 | 15.0 | 11.8 | 14.5 | 13.8 | 13.6 | top |  |
| 22 | Outrider's Lizardhide Pants (22741) | 21.6 |  |  |  | 21.6 | 21.9 | 21.6 | 16.2 | 20.2 | 19.7 | 21.7 | top |  |
| 24 | Outrider's Mail Leggings (22676) | 21.4 |  |  |  | 21.4 | 21.9 | 21.4 | 16.3 | 20.0 | 18.8 | 18.9 | top |  |
| 25 | Legguards of Bitter Cold (278611) | 20.5 |  |  |  | 20.5 | 21.9 | 20.5 | 16.7 | 19.3 | 18.5 | 18.3 | top |  |
| 26 | Beaststalker's Pants (16678) | 15.9 |  |  | 1.4 | 17.3 | 17.8 | 17.3 | 11.8 | 16.2 | 16.3 | 21.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Kaldorei Resistance Leggings (278511) | 20.9 |  |  |  | 20.9 | 21.6 | 20.9 | 15.6 | 19.0 | 18.9 | 20.7 | top |  |
| 28 | Kilt of Eternal Devotion (278967) | 20.6 |  |  |  | 20.6 | 21.2 | 20.6 | 16.2 | 19.8 | 18.2 | 18.4 | top |  |
| 29 | Leggings of Destruction (18524) | 19.7 |  |  |  | 19.7 | 21.2 | 19.7 | 14.3 | 18.1 | 17.9 | 20.5 | top, guide |  |
| 31 | Leggings of Freedom and Sorrow (270115) | 15.1 |  |  |  | 15.1 | 15.2 | 15.1 | 9.2 | 11.1 | 13.4 | 21.1 | top |  |
| 32 | Savage Gladiator Leggings (11728) | 16.9 |  |  | 1.3 | 18.2 | 19.2 | 18.2 | 13.0 | 16.1 | 16.7 | 20.1 | top |  |
| 33 | Spiritcaller Pants (273936) | 18.8 |  |  | 0.3 | 19.2 | 19.9 | 19.2 | 14.8 | 18.1 | 16.8 | 16.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Cabochon-Stitched Leggings (278663) | 18.6 |  |  |  | 18.6 | 19.9 | 18.6 | 15.0 | 17.4 | 16.9 | 16.8 | top |  |
| 36 | Tristam Legguards (12964) | 17.8 |  |  |  | 17.8 | 18.8 | 17.8 | 11.2 | 13.8 | 14.2 | 19.7 | guide |  |
| 37 | Spiritcaller Kilt (276538) | 19.0 |  |  | 0.5 | 19.5 | 19.6 | 19.5 | 15.1 | 17.8 | 17.4 | 17.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 38 | Bloodmail Legguards (14612) | 17.4 |  |  | 1.3 | 18.7 | 19.3 | 18.7 | 14.0 | 17.2 | 17.2 | 19.5 | set partner |  |
| 39 | Legplates of The Five Thunders (227020) | 17.9 |  |  | 1.3 | 19.2 | 19.4 | 19.2 | 15.4 | 17.8 | 17.3 | 17.1 | top |  |
| 42 | Pristine Scorpid Leggings (252606) | 16.8 |  |  |  | 16.8 | 18.5 | 16.8 | 15.1 | 15.9 | 15.7 | 15.8 | top |  |
| 43 | Shadowcraft Pants (16709) | 13.0 |  |  | 1.1 | 14.1 | 14.6 | 14.1 | 8.8 | 12.8 | 13.1 | 18.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Magister's Leggings (16687) | 8.6 |  |  | 1.4 | 10.0 | 16.5 | 10.0 | 7.4 | 9.8 | 8.6 | 8.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Leggings of The Five Thunders (227012) | 14.8 |  |  | 1.3 | 16.1 | 15.7 | 16.1 | 12.1 | 15.1 | 13.8 | 14.0 | set partner |  |
| 61 | Defias Enforcer's Legguards (276746) | 7.3 |  |  |  | 7.3 | 15.8 | 7.3 | 4.2 | 6.4 | 7.1 | 11.1 | unvalued: set not in the sim |  |
| 69 | Kilt of Elements (16668) | 13.4 |  |  | 1.4 | 14.8 | 14.8 | 14.8 | 11.3 | 14.2 | 12.8 | 13.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Wildheart Kilt (16719) | 12.1 |  |  | 2.0 | 14.1 | 13.9 | 14.1 | 11.1 | 13.4 | 12.6 | 12.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Cadaverous Leggings (14638) | 12.8 |  |  | 0.4 | 13.2 | 13.9 | 13.2 | 9.6 | 11.0 | 11.2 | 12.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 99 | Stormshroud Pants (15057) | 10.2 |  |  | 0.6 | 10.8 | 13.2 | 10.8 | 8.2 | 9.5 | 9.3 | 13.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 133 | Dreadmist Leggings (16699) | 10.1 |  |  | 1.4 | 11.5 | 11.0 | 11.5 | 8.6 | 11.1 | 10.0 | 10.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | The Postmaster's Trousers (13389) | 10.0 |  |  | 1.1 | 11.1 | 10.6 | 11.1 | 8.5 | 11.0 | 9.9 | 10.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 155 | Devout Skirt (16694) | 8.8 |  |  | 1.4 | 10.2 | 9.5 | 10.2 | 7.5 | 10.1 | 8.8 | 9.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (51 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 12.5 |  |  |  | 12.5 | 27.2 | 12.5 | 9.2 | 11.6 | 10.8 | 10.8 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 16.6 |  |  |  | 16.6 | 26.6 | 16.6 | 11.2 | 15.4 | 15.5 | 19.9 | top, current |  |
| 3 | Ashleaf Treads (278409) | 16.3 |  |  |  | 16.3 | 25.7 | 16.3 | 11.3 | 12.0 | 13.8 | 18.2 | top |  |
| 4 | Bloodmail Boots (14616) | 12.0 |  |  | 1.3 | 13.3 | 21.5 | 13.3 | 10.0 | 12.2 | 12.2 | 13.7 | top |  |
| 5 | Spiritcaller Treads (280953) | 17.5 |  |  | 1.9 | 19.4 | 20.8 | 19.4 | 16.6 | 18.4 | 18.0 | 17.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 6 | Pulsewalker Boots (278919) | 16.8 |  |  |  | 16.8 | 18.7 | 16.8 | 11.7 | 15.3 | 15.7 | 20.5 | top |  |
| 7 | Stillwater Striders (278930) | 15.8 |  |  |  | 15.8 | 17.8 | 15.8 | 10.8 | 14.4 | 15.1 | 20.1 | top |  |
| 8 | Ash Covered Boots (18716) | 13.0 |  |  |  | 13.0 | 13.7 | 13.0 | 6.9 | 9.5 | 11.0 | 19.1 | top |  |
| 9 | Spiritcaller Treads (273935) | 15.4 |  |  | 1.9 | 17.3 | 18.7 | 17.3 | 14.9 | 16.5 | 16.1 | 16.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Boots of Hidden Tracks (278503) | 13.2 |  |  |  | 13.2 | 14.2 | 13.2 | 8.0 | 11.7 | 12.7 | 18.7 | top |  |
| 11 | Foreststalker Treads (278480) | 15.6 |  |  |  | 15.6 | 17.4 | 15.6 | 10.8 | 14.1 | 14.6 | 18.6 | top |  |
| 12 | Windreaver Greaves (13967) | 9.5 |  |  |  | 9.5 | 18.0 | 9.5 | 6.1 | 8.7 | 9.2 | 13.3 | top |  |
| 13 | Greaves of Withering Despair (22240) | 10.0 |  |  |  | 10.0 | 17.9 | 10.0 | 7.6 | 9.1 | 8.7 | 8.6 | top |  |
| 14 | Drudge Boots (21532) | 14.9 |  |  |  | 14.9 | 15.9 | 14.9 | 10.3 | 13.1 | 14.0 | 17.2 | top |  |
| 15 | Spiritcaller Boots (280959) | 16.5 |  |  | 0.5 | 17.0 | 17.2 | 17.0 | 13.4 | 15.5 | 15.2 | 15.1 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Grovewalker Treads (278211) | 8.3 |  |  |  | 8.3 | 17.0 | 8.3 | 5.6 | 7.7 | 8.4 | 12.5 | top |  |
| 17 | Beaststalker's Boots (16675) | 12.2 |  |  | 1.4 | 13.6 | 14.3 | 13.6 | 9.3 | 12.3 | 12.9 | 17.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Defiler's Chain Greaves (20154) | 14.0 |  |  | 1.3 | 15.2 | 15.7 | 15.2 | 10.6 | 13.7 | 13.9 | 16.8 | top, guide |  |
| 19 | Defiler's Mail Greaves (20199) | 14.0 |  |  | 1.3 | 15.2 | 15.7 | 15.2 | 10.6 | 13.7 | 13.9 | 16.8 | top |  |
| 20 | Boots of Ferocity (22472) | 12.4 |  |  |  | 12.4 | 12.6 | 12.4 | 8.3 | 9.5 | 11.1 | 16.3 | top |  |
| 21 | Savage Gladiator Greaves (11731) | 12.8 |  |  | 1.3 | 14.1 | 14.9 | 14.1 | 10.1 | 12.6 | 13.1 | 15.9 | top, guide |  |
| 22 | Timmy's Galoshes (13402) | 13.2 |  |  |  | 13.2 | 13.7 | 13.2 | 8.8 | 12.0 | 12.2 | 15.8 | top, guide |  |
| 23 | Treads of The Five Thunders (227023) | 14.4 |  |  | 1.3 | 15.7 | 15.6 | 15.7 | 12.3 | 14.5 | 14.0 | 14.1 | top |  |
| 24 | Flickerstep Treads (278937) | 15.4 |  |  |  | 15.4 | 15.6 | 15.4 | 12.1 | 14.2 | 13.7 | 13.6 | top |  |
| 25 | Phasewalkers (278301) | 14.1 |  |  |  | 14.1 | 15.5 | 14.1 | 11.3 | 13.4 | 12.8 | 12.9 | top |  |
| 26 | Slippers of The Five Thunders (227007) | 14.0 |  |  | 1.3 | 15.3 | 15.1 | 15.3 | 12.0 | 14.4 | 13.5 | 13.7 | top |  |
| 27 | Swiftdart Battleboots (13284) | 12.8 |  |  |  | 12.8 | 13.3 | 12.8 | 8.5 | 11.6 | 11.9 | 15.2 | top, guide |  |
| 28 | Kayser's Boots of Precision (22231) | 7.5 |  |  |  | 7.5 | 15.2 | 7.5 | 5.6 | 7.2 | 6.7 | 6.6 | top |  |
| 29 | Spiritcaller Boots (276541) | 14.4 |  |  | 0.5 | 14.9 | 15.1 | 14.9 | 11.8 | 13.6 | 13.4 | 13.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 30 | Spiritcaller Greaves (280945) | 14.7 |  |  | 0.3 | 15.1 | 14.8 | 15.1 | 11.2 | 13.9 | 13.0 | 13.1 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 31 | Snowrunners (278656) | 14.9 |  |  |  | 14.9 | 15.1 | 14.9 | 11.5 | 13.5 | 13.1 | 13.0 | top |  |
| 32 | Wind Dancer Boots (13260) | 10.3 |  |  |  | 10.3 | 10.6 | 10.3 | 5.2 | 8.3 | 8.3 | 15.0 | top |  |
| 33 | Potent Treads (279906) | 12.3 |  |  |  | 12.3 | 11.9 | 12.3 | 8.5 | 9.4 | 10.6 | 14.6 | top |  |
| 35 | Boots of Gentle Rain (279492) | 14.5 |  |  |  | 14.5 | 13.8 | 14.5 | 10.3 | 13.1 | 12.3 | 12.5 | top |  |
| 36 | Shadowcraft Boots (16711) | 9.6 |  |  | 1.1 | 10.7 | 13.8 | 10.7 | 6.9 | 9.6 | 10.3 | 14.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Defiler's Leather Boots (20186) | 11.9 |  |  | 1.3 | 13.1 | 13.8 | 13.1 | 9.3 | 11.6 | 12.0 | 14.2 | set partner |  |
| 43 | Legionstriders (278266) | 13.5 |  |  |  | 13.5 | 13.8 | 13.5 | 10.7 | 12.4 | 11.9 | 11.8 | top |  |
| 44 | Footpads of Secret Trysts (278966) | 13.1 |  |  |  | 13.1 | 13.7 | 13.1 | 10.4 | 12.9 | 11.6 | 11.9 | top |  |
| 46 | Defiler's Lizardhide Boots (20167) | 12.0 |  |  | 1.1 | 13.1 | 13.5 | 13.1 | 9.6 | 11.8 | 11.9 | 13.3 | set partner |  |
| 49 | Spiritcaller Greaves (273939) | 12.8 |  |  | 0.3 | 13.1 | 12.9 | 13.1 | 9.7 | 12.1 | 11.3 | 11.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Greaves of The Five Thunders (227015) | 11.7 |  |  | 1.3 | 13.0 | 12.3 | 13.0 | 9.5 | 12.3 | 10.9 | 11.4 | set partner |  |
| 69 | Defiler's Cloth Boots (20159) | 10.7 |  |  | 1.1 | 11.7 | 11.8 | 11.7 | 9.0 | 10.6 | 10.4 | 10.1 | set partner |  |
| 75 | Boots of Elements (16670) | 8.8 |  |  | 1.4 | 10.2 | 10.3 | 10.2 | 7.6 | 9.7 | 9.2 | 11.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Cadaverous Walkers (14641) | 10.5 |  |  | 0.4 | 10.9 | 11.2 | 10.9 | 8.1 | 9.3 | 9.3 | 9.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 104 | Dreadmist Sandals (16704) | 8.7 |  |  | 1.4 | 10.1 | 10.0 | 10.1 | 7.6 | 9.3 | 8.8 | 8.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | The Postmaster's Treads (13391) | 8.9 |  |  | 1.1 | 10.0 | 9.8 | 10.0 | 7.6 | 9.5 | 8.9 | 8.9 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 120 | Wildheart Boots (16715) | 7.4 |  |  | 2.0 | 9.4 | 8.9 | 9.4 | 7.1 | 9.0 | 8.0 | 8.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 130 | Defias Enforcer's Prowlers (287021) | 8.5 |  |  |  | 8.5 | 8.9 | 8.5 | 6.4 | 7.3 | 7.3 | 7.1 | unvalued: set not in the sim |  |
| 145 | Magister's Boots (16682) | 6.7 |  |  | 1.4 | 8.1 | 7.7 | 8.1 | 6.3 | 8.1 | 7.2 | 7.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Stormcloth Boots (10039) | 7.3 |  |  |  | 7.3 | 7.5 | 7.3 | 5.8 | 6.5 | 6.6 | 6.4 | unvalued: set not in the sim |  |
| 159 | Devout Sandals (16691) | 6.2 |  |  | 1.4 | 7.5 | 7.0 | 7.5 | 5.6 | 7.4 | 6.5 | 6.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## finger (44 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloomrunner's Ring (278426) | 6.9 |  |  |  | 6.9 | 19.2 | 6.9 | 4.1 | 6.0 | 6.5 | 8.9 | top |  |
| 2 | Band of Fallen Ambition (280212) | 5.3 |  |  |  | 5.3 | 18.6 | 5.3 | 3.8 | 5.1 | 5.7 | 8.6 | top |  |
| 3 | Signet of Darkhallow (278981) | 7.8 |  |  |  | 7.8 | 18.1 | 7.8 | 6.0 | 7.3 | 7.1 | 7.0 | top |  |
| 4 | Warden's Signet of Vigilance (275984) | 14.5 |  |  |  | 14.5 | 13.6 | 14.5 | 10.6 | 10.7 | 12.8 | 17.3 | top, current |  |
| 5 | Watcher's Signet of Vigilance (275980) | 13.6 |  |  |  | 13.6 | 12.7 | 13.6 | 9.9 | 10.0 | 12.1 | 16.6 | top, guide |  |
| 6 | The Uncertain Circle (278945) | 12.8 |  |  |  | 12.8 | 13.1 | 12.8 | 9.2 | 11.6 | 12.7 | 16.5 | top, current |  |
| 7 | Don Julio's Band (19325) | 6.4 |  |  |  | 6.4 | 15.5 | 6.4 | 5.5 | 6.1 | 5.9 | 5.7 | top |  |
| 8 | Tracker's Signet of Vigilance (275975) | 12.6 |  |  |  | 12.6 | 11.7 | 12.6 | 9.3 | 9.4 | 11.2 | 15.2 | top, guide |  |
| 9 | Band of the Bound Wyrm (278395) | 4.6 |  |  |  | 4.6 | 15.1 | 4.6 | 3.7 | 4.1 | 4.2 | 4.1 | top |  |
| 10 | Warden's Signet of Ferocity (275981) | 6.7 |  |  |  | 6.7 | 15.0 | 6.7 | 5.2 | 5.9 | 6.0 | 5.7 | top |  |
| 11 | Ring of Last Light (278311) | 7.2 |  |  |  | 7.2 | 14.8 | 7.2 | 6.3 | 6.9 | 6.7 | 6.6 | top |  |
| 12 | Nordrassil's Ward (279518) | 11.6 |  |  |  | 11.6 | 11.3 | 11.6 | 7.6 | 7.9 | 9.7 | 14.2 | top |  |
| 13 | Ring of Root and Star (278506) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | 10.3 | 10.6 | 12.0 | 14.1 | top |  |
| 14 | Watcher's Signet of Ferocity (275976) | 5.8 |  |  |  | 5.8 | 14.0 | 5.8 | 4.5 | 5.1 | 5.1 | 4.9 | top |  |
| 15 | Cutthroat's Signet (272408) | 5.6 |  |  |  | 5.6 | 14.0 | 5.6 | 3.2 | 4.9 | 5.5 | 8.2 | top, guide |  |
| 16 | Initiate's Signet of Vigilance (275971) | 10.9 |  |  |  | 10.9 | 10.1 | 10.9 | 8.3 | 8.2 | 9.9 | 13.3 | top |  |
| 17 | Tracker's Signet of Ferocity (275972) | 4.8 |  |  |  | 4.8 | 13.0 | 4.8 | 3.7 | 4.2 | 4.3 | 4.1 | top |  |
| 18 | Drakeclaw Band of Eluding (10795, suffix 1769) | 6.2 |  |  |  | 6.2 | 6.5 | 6.2 | 2.3 | 3.5 | 5.0 | 12.9 | top |  |
| 19 | Basaltus' Seal (278269) | 8.6 |  |  |  | 8.6 | 8.4 | 8.6 | 6.0 | 6.2 | 9.3 | 12.9 | top |  |
| 20 | Initiate's Signet of Ferocity (275968) | 4.3 |  |  |  | 4.3 | 12.4 | 4.3 | 3.3 | 3.7 | 3.8 | 3.6 | top |  |
| 21 | Rune Band of Wizardry (22339) | 4.1 |  |  |  | 4.1 | 12.2 | 4.1 | 3.3 | 3.7 | 3.8 | 3.8 | top |  |
| 22 | Venomvessel Ring (280015) | 3.6 |  |  |  | 3.6 | 12.1 | 3.6 | 2.2 | 3.1 | 2.8 | 2.8 | top |  |
| 23 | Ring of Awareness (272409) | 8.1 |  |  |  | 8.1 | 7.7 | 8.1 | 5.2 | 4.8 | 6.8 | 12.0 | top |  |
| 24 | Band of the Better Half (284716) | 11.8 |  |  |  | 11.8 | 11.5 | 11.8 | 10.4 | 10.8 | 11.4 | 11.2 | top |  |
| 26 | Ring of Violet Diamonds (278921) | 10.8 |  |  |  | 10.8 | 10.5 | 10.8 | 10.2 | 10.7 | 10.9 | 10.9 | top |  |
| 28 | Nighthunt Signet (278547) | 9.4 |  |  |  | 9.4 | 9.9 | 9.4 | 7.1 | 8.9 | 9.2 | 10.9 | top |  |
| 29 | Ring of Binding (18813) | 7.3 |  |  |  | 7.3 | 6.8 | 7.3 | 5.5 | 5.0 | 6.3 | 10.6 | top |  |
| 31 | Band of the Steadfast Hero (22331) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | 5.0 | 4.9 | 6.5 | 10.5 | top |  |
| 32 | Warden's Signet of Brilliance (275982) | 9.1 |  |  |  | 9.1 | 10.4 | 9.1 | 7.7 | 8.5 | 8.4 | 8.2 | top |  |
| 33 | Purified Loop (278927) | 7.7 |  |  |  | 7.7 | 7.2 | 7.7 | 4.9 | 5.4 | 6.5 | 9.9 | top |  |
| 34 | Ezra's Seal of Authenticity (276396) | 7.6 |  |  |  | 7.6 | 7.8 | 7.6 | 4.6 | 5.3 | 6.2 | 9.7 | top |  |
| 35 | Prismatic Band of Eluding (12017, suffix 1772) | 4.7 |  |  |  | 4.7 | 5.3 | 4.7 | 1.5 | 3.2 | 3.9 | 9.6 | top |  |
| 36 | Dragonslayer's Signet (18403) | 8.5 |  |  |  | 8.5 | 9.4 | 8.5 | 7.0 | 8.3 | 7.8 | 7.7 | top |  |
| 37 | Don Rodrigo's Band (21563) | 6.8 |  |  |  | 6.8 | 9.3 | 6.8 | 5.5 | 6.5 | 6.1 | 6.1 | top |  |
| 38 | Jungle Ring of Eluding (12016, suffix 1771) | 4.5 |  |  |  | 4.5 | 5.0 | 4.5 | 1.4 | 3.0 | 3.6 | 9.1 | top |  |
| 40 | Ring of Demonic Potency (18315) | 6.1 |  |  |  | 6.1 | 5.7 | 6.1 | 3.6 | 3.5 | 5.0 | 9.0 | top |  |
| 41 | Watcher's Signet of Brilliance (275977) | 7.7 |  |  |  | 7.7 | 9.0 | 7.7 | 6.7 | 7.3 | 7.2 | 7.1 | top |  |
| 42 | Ring of Feral Hunger (279512) | 8.7 |  |  |  | 8.7 | 8.9 | 8.7 | 7.1 | 8.2 | 8.1 | 8.0 | top |  |
| 44 | Myrmidon's Signet (2246) | 8.3 |  |  |  | 8.3 | 8.8 | 8.3 | 5.8 | 7.2 | 7.6 | 8.8 | top, guide |  |
| 49 | Don Mauricio's Band of Domination (22433) | 7.1 |  |  |  | 7.1 | 8.4 | 7.1 | 6.1 | 6.8 | 6.6 | 6.5 | top |  |
| 69 | Loop of Lingering Echoes (278433) | 6.1 |  |  |  | 6.1 | 7.2 | 6.1 | 6.0 | 6.5 | 6.1 | 6.1 | top |  |
| 74 | Astraea's Promise (278498) | 6.8 |  |  |  | 6.8 | 6.4 | 6.8 | 5.0 | 6.7 | 5.9 | 6.1 | top |  |
| 91 | The Postmaster's Seal (13392) | 4.4 |  |  | 1.1 | 5.5 | 5.4 | 5.5 | 4.4 | 5.4 | 4.9 | 5.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (66 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 7.0 |  |  |  | 7.0 | 6.4 | 7.0 | 2.7 | 2.6 | 4.9 | 13.4 | top |  |
| 2 | Defender's Grip Stabilizer (272440) | 5.7 |  |  |  | 5.7 | 4.8 | 5.7 | 2.9 | 1.8 | 4.5 | 12.3 | top, guide |  |
| 3 | Seed of Eternity (278208) | 7.4 |  |  |  | 7.4 | 6.9 | 7.4 | 4.3 | 3.9 | 6.0 | 11.8 | top |  |
| 4 | Frostwolf Insignia Rank 6 (17909) | 5.4 |  |  |  | 5.4 | 6.0 | 5.4 | 1.0 | 2.6 | 3.3 | 11.0 | top, guide: unmodelled use |  |
| 5 | Prism of Duality (278304) | 0.0 | 1.2 |  |  | 1.2 | 10.7 | 1.2 | 1.2 | 1.2 | 1.2 | 1.2 | top |  |
| 6 | The Lion Horn of Stormwind (14557) | 3.5 | 2.3 |  |  | 5.9 | 5.3 | 5.9 | 4.1 | 3.4 | 5.1 | 9.9 | top |  |
| 7 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 8.7 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Smolderweb's Eye (13213) | 0.1 |  |  |  | 0.1 | 8.0 | 0.1 | 0.1 | 0.1 | 0.1 | 0.2 | top |  |
| 9 | Adaptive Combat Assistant (272437) | 5.7 | 1.9 |  |  | 7.6 | 7.0 | 7.6 | 7.3 | 7.2 | 7.6 | 7.6 | top, current |  |
| 10 | Inverted Stopwatch (278975) | 7.2 |  |  |  | 7.2 | 4.4 | 7.2 | 5.2 | 4.3 | 7.0 | 7.2 | top |  |
| 11 | The Hanging Thread (278939) | 6.8 |  |  |  | 6.8 | 7.2 | 6.8 | 5.6 | 5.8 | 5.5 | 6.5 | top |  |
| 12 | Rune of the Guard Captain (19120) | 0.9 |  |  |  | 0.9 | 6.5 | 0.9 | 0.9 | 0.8 | 0.9 | 0.9 | top |  |
| 13 | Vigilance Charm (18370) | 1.4 | 4.9 |  |  | 6.3 | 6.4 | 6.3 | 6.3 | 6.2 | 6.3 | 6.3 | top, guide |  |
| 14 | Cannonball Runner (13382) | 0.0 | 2.3 |  |  | 2.3 | 6.2 | 2.3 | 2.3 | 2.3 | 2.3 | 2.3 | top |  |
| 15 | Demon's Blood (10779) | 3.6 |  |  |  | 3.6 | 3.5 | 3.6 | 2.6 | 2.0 | 2.5 | 6.1 | top |  |
| 16 | Heart of Wyrmthalak (22321) | 0.2 | 5.6 |  |  | 5.8 | 5.8 | 5.8 | 5.6 | 5.6 | 5.7 | 5.6 | top |  |
| 17 | Right Tusk of Umbrinoth (280573) | 5.7 |  |  |  | 5.7 | 5.2 | 5.7 | 5.4 | 5.4 | 5.8 | 5.7 | top |  |
| 18 | Blackhand's Breadth (13965) | 2.5 | 2.2 |  |  | 4.7 | 5.8 | 4.7 | 4.8 | 5.0 | 4.7 | 4.8 | top |  |
| 19 | Fingerbreaker Stamp (276743) | 2.6 |  |  |  | 2.6 | 2.2 | 2.6 | 1.3 | 0.8 | 2.1 | 5.7 | top |  |
| 20 | Smotts' Compass (4130) | 2.7 |  |  |  | 2.7 | 3.0 | 2.7 | 0.5 | 1.3 | 1.7 | 5.5 | top |  |
| 21 | Mark of Tyranny (13966) | 2.7 |  |  |  | 2.7 | 3.0 | 2.7 | 0.5 | 1.3 | 1.7 | 5.5 | top, guide |  |
| 22 | Frostwolf Insignia Rank 3 (17906) | 2.7 |  |  |  | 2.7 | 3.0 | 2.7 | 0.5 | 1.3 | 1.7 | 5.5 | top, unvalued: unmodelled use |  |
| 23 | Frostwolf Insignia Rank 4 (17907) | 2.7 |  |  |  | 2.7 | 3.0 | 2.7 | 0.5 | 1.3 | 1.7 | 5.5 | top, unvalued: unmodelled use |  |
| 24 | Frostwolf Insignia Rank 5 (17908) | 2.7 |  |  |  | 2.7 | 3.0 | 2.7 | 0.5 | 1.3 | 1.7 | 5.5 | top, unvalued: unmodelled use |  |
| 25 | Arena Grand Master (19024) | 2.7 |  |  |  | 2.7 | 3.0 | 2.7 | 0.5 | 1.3 | 1.7 | 5.5 | top, unvalued: unmodelled use |  |
| 26 | Shen'dralar Relic (277559) | 3.9 |  |  |  | 3.9 | 4.1 | 3.9 | 2.8 | 3.2 | 3.1 | 3.6 | top |  |
| 27 | Darkmoon Card: Maelstrom (19289) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | 4.1 | top |  |
| 28 | Scalding Flamehoof (280074) | 3.3 |  |  |  | 3.3 | 3.3 | 3.3 | 2.3 | 3.2 | 3.1 | 4.0 | top |  |
| 30 | Relentless Raider's Seal (272060) | 3.7 |  |  |  | 3.7 | 3.9 | 3.7 | 2.6 | 3.0 | 3.0 | 3.2 | top |  |
| 31 | Hand of Justice (11815) | 0.7 | 3.0 |  |  | 3.7 | 3.8 | 3.7 | 3.7 | 3.7 | 3.7 | 3.7 | top |  |
| 32 | Chained Essence of Eranikus (10455) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | top, guide |  |
| 33 | Defiler's Talisman (20072) | 3.7 |  |  |  | 3.7 | 3.8 | 3.7 | 2.4 | 3.0 | 3.0 | 2.8 | top, unvalued: unmodelled use |  |
| 34 | Darkspear Voodoo Seal (272061) | 3.6 |  |  |  | 3.6 | 3.2 | 3.6 | 1.9 | 3.0 | 2.8 | 2.9 | top |  |
| 35 | Defiler's Talisman (21115) | 3.1 |  |  |  | 3.1 | 3.1 | 3.1 | 2.0 | 2.5 | 2.5 | 2.4 | unvalued: unmodelled use |  |
| 36 | Royal Seal of Eldre'Thalas (18471) | 2.9 |  |  |  | 2.9 | 3.1 | 2.9 | 2.7 | 2.7 | 3.0 | 3.1 | top |  |
| 37 | Ultra-Flash Shadow Reflector (18639) | 2.5 |  |  |  | 2.5 | 2.7 | 2.5 | 2.2 | 2.0 | 1.5 | 3.0 | unvalued: unmodelled use |  |
| 41 | Weakness Analyzer (272438) | 2.6 | 0.2 |  |  | 2.8 | 2.9 | 2.8 | 2.6 | 2.7 | 2.8 | 2.8 | top |  |
| 42 | Second Wind (11819) | 0.7 | 2.1 |  |  | 2.9 | 2.9 | 2.9 | 2.8 | 2.8 | 2.9 | 2.9 | top |  |
| 45 | Bolt's Charged Eyeball (280032) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | top |  |
| 57 | Eye of the Beast (13968) | 2.5 | -2.1 |  |  | 0.4 | 1.4 | 0.4 | 0.5 | 0.6 | 0.4 | 0.4 | current |  |
| 70 | Ankh of Life (1713) | 0.3 |  |  |  | 0.3 | -0.0 | 0.3 | -0.0 | 0.5 | 0.0 | 0.3 | unvalued: unmodelled use |  |
| 76 | Heart of Noxxion (17744) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 78 | Hyper-Radiant Flame Reflector (18638) | 0.3 |  |  |  | 0.3 | 0.3 | 0.3 | 0.0 | 0.0 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 82 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 100 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 102 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 105 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 106 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 107 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 114 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (32 of 600 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 127.7 |  |  | 127.7 | 127.7 | 127.7 | 127.7 | 127.7 | 127.7 | 127.7 | top, current | yes |
| 2 | Amalgamation Splitter (280207) | 5.9 | 10.2 | 48.1 |  | 64.2 | 64.7 | 64.2 | 61.7 | 63.5 | 64.0 | 66.7 | top |  |
| 3 | Stormwraith's Talon (278220) | 11.7 |  | 52.2 |  | 63.9 | 64.1 | 63.9 | 61.9 | 63.0 | 63.5 | 64.5 | top |  |
| 4 | Deathbringer (17068) | 0.0 | 10.0 | 52.8 |  | 62.8 | 62.8 | 62.8 | 62.8 | 62.8 | 62.8 | 62.8 | top |  |
| 5 | Bandalar's Grasp (278209) | 16.1 |  | 35.7 |  | 51.7 | 61.4 | 51.7 | 50.3 | 50.9 | 51.4 | 51.3 | top |  |
| 6 | Deepscar Knucklebreaker (278555) | 3.9 |  | 56.3 |  | 60.2 | 60.8 | 60.2 | 59.7 | 60.0 | 59.9 | 59.8 | top |  |
| 7 | Ironfoe (11684) | 0.0 | 21.2 | 38.8 |  | 60.0 | 60.0 | 60.0 | 60.0 | 60.0 | 60.0 | 60.0 | top, guide |  |
| 8 | Dreadmire Hatchet (278227) | 3.8 |  | 54.8 |  | 58.5 | 58.8 | 58.5 | 57.8 | 58.1 | 58.2 | 58.1 | top |  |
| 9 | Eskhandar's Right Claw (18203) | 0.0 | 6.2 | 50.8 | 0.6 | 57.6 | 57.6 | 57.6 | 57.6 | 57.6 | 57.6 | 57.6 | top |  |
| 10 | Greenhammer (279261) | 5.5 |  | 42.9 |  | 48.3 | 56.6 | 48.3 | 46.2 | 47.6 | 47.9 | 49.3 | top, guide |  |
| 11 | Secare'alas, Edge of Shattering Skies (278461) | 2.4 | 5.6 | 37.0 |  | 45.1 | 55.4 | 45.1 | 44.2 | 44.6 | 44.7 | 44.5 | top |  |
| 12 | The Tangleclaw (278668) | 19.2 |  | 33.3 |  | 52.5 | 54.2 | 52.5 | 50.2 | 51.7 | 51.9 | 51.9 | top |  |
| 13 | Beastbreaker (278222) | 3.2 |  | 48.7 |  | 51.9 | 52.1 | 51.9 | 51.2 | 51.5 | 51.6 | 51.4 | top |  |
| 14 | Riftbite (278665) | 0.0 |  | 51.1 |  | 51.1 | 51.1 | 51.1 | 51.1 | 51.1 | 51.1 | 51.1 | top |  |
| 15 | Flurry Axe (871) | 0.0 | 20.1 | 27.8 |  | 48.0 | 48.0 | 48.0 | 48.0 | 48.0 | 48.0 | 48.0 | top |  |
| 16 | Bagh Nakh (250618) | 4.4 |  | 39.9 |  | 44.3 | 44.8 | 44.3 | 42.4 | 43.9 | 44.4 | 46.9 | top |  |
| 17 | Lightcrest Hammer (276419) | 0.0 | 14.4 | 32.1 |  | 46.5 | 46.5 | 46.5 | 46.5 | 46.5 | 46.5 | 46.5 | top |  |
| 18 | Hand of Edward the Odd (2243) | 15.1 | 0.7 | 29.9 |  | 45.8 | 46.1 | 45.8 | 44.4 | 45.8 | 45.5 | 45.8 | top, guide |  |
| 19 | Edge of Obsession (278670) | 5.0 |  | 38.3 |  | 43.2 | 43.7 | 43.2 | 41.1 | 42.7 | 43.2 | 46.0 | top |  |
| 20 | Frostbite (19103) | 2.1 |  | 42.1 |  | 44.2 | 44.4 | 44.2 | 44.2 | 44.1 | 44.2 | 44.2 | top |  |
| 21 | Axe of the Deep Woods (811) | 0.0 | 5.6 | 38.7 |  | 44.4 | 44.4 | 44.4 | 44.4 | 44.4 | 44.4 | 44.4 | top |  |
| 24 | Bloody Claws of Attack (280068) | 1.7 |  | 40.7 |  | 42.4 | 43.0 | 42.4 | 42.5 | 42.5 | 42.4 | 42.4 | top |  |
| 42 | Masterwork Stormhammer (12794) | 0.0 | 3.8 | 35.6 |  | 39.3 | 39.3 | 39.3 | 39.3 | 39.3 | 39.3 | 39.3 | guide |  |
| 69 | Hurd Smasher (13198) | 0.0 |  | 34.0 |  | 34.0 | 34.0 | 34.0 | 34.0 | 34.0 | 34.0 | 34.0 | unvalued: unmodelled chance on hit |  |
| 71 | Demonfork (12621) | 0.0 |  | 34.0 |  | 34.0 | 34.0 | 34.0 | 34.0 | 34.0 | 34.0 | 34.0 | unvalued: unmodelled chance on hit |  |
| 95 | Fist of Stone (17733) | 3.5 |  | 27.0 |  | 30.5 | 30.5 | 30.5 | 29.2 | 30.0 | 29.8 | 29.8 | unvalued: unmodelled chance on hit |  |
| 101 | Serenity (12781) | 0.0 |  | 29.8 |  | 29.8 | 29.8 | 29.8 | 29.8 | 29.8 | 29.8 | 29.8 | unvalued: unmodelled chance on hit |  |
| 112 | Fist of Stone (17943) | 0.7 |  | 27.6 |  | 28.3 | 28.3 | 28.3 | 28.1 | 28.2 | 28.2 | 28.2 | unvalued: unmodelled chance on hit |  |
| 125 | Fist of the Damned (10804) | 0.9 |  | 23.9 |  | 24.8 | 24.7 | 24.8 | 24.4 | 24.2 | 24.6 | 25.8 | unvalued: unmodelled chance on hit |  |
| 146 | Keris of Zul'Serak (12582) | 0.0 | -0.3 | 20.8 |  | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | 20.6 | guide |  |
| 151 | Julie's Dagger (6660) | 0.0 |  | 19.4 |  | 19.4 | 19.4 | 19.4 | 19.4 | 19.4 | 19.4 | 19.4 | unvalued: unmodelled chance on hit |  |
| 159 | Enchanted Azsharite Felbane Dagger (10697) | 1.1 |  | 15.9 |  | 17.0 | 17.1 | 17.0 | 17.0 | 17.0 | 17.0 | 17.0 | unvalued: unmodelled use |  |

## offhand (62 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 56.2 |  |  |  | 56.2 | 64.9 | 56.2 | 43.1 | 49.6 | 51.0 | 51.5 | top, top shield, current |  |
| 2 | Barrow Bastion (278992) | 55.4 |  |  |  | 55.4 | 56.1 | 55.4 | 39.7 | 45.6 | 48.8 | 56.6 | top, top shield |  |
| 3 | Bulwark of Lost Seasons (278216) | 56.1 |  |  |  | 56.1 | 56.3 | 56.1 | 41.5 | 46.8 | 50.1 | 55.3 | top, top shield |  |
| 4 | Evergreen Shield (279262) | 53.9 |  |  |  | 53.9 | 55.8 | 53.9 | 41.5 | 47.4 | 48.7 | 49.0 | top, top shield, guide |  |
| 5 | Masterwork Shield of Blocking (10271, suffix 1678) | 45.0 |  |  |  | 45.0 | 46.1 | 45.0 | 28.6 | 33.2 | 36.6 | 54.0 | top, top shield |  |
| 6 | Hyperion Shield of Blocking (10367, suffix 1678) | 45.0 |  |  |  | 45.0 | 46.1 | 45.0 | 28.6 | 33.2 | 36.6 | 54.0 | top, top shield |  |
| 7 | Exalted Shield of Blocking (14982, suffix 1678) | 45.0 |  |  |  | 45.0 | 46.1 | 45.0 | 28.6 | 33.2 | 36.6 | 54.0 | top, top shield |  |
| 8 | Mercurial Guard of Blocking (10158, suffix 1678) | 44.4 |  |  |  | 44.4 | 45.5 | 44.4 | 28.2 | 32.8 | 36.1 | 53.4 | top, top shield |  |
| 9 | Observer's Shield (18485) | 42.4 |  |  |  | 42.4 | 50.7 | 42.4 | 32.3 | 37.5 | 38.4 | 38.9 | top, top shield |  |
| 10 | Demon Guard of Blocking (10366, suffix 1675) | 42.2 |  |  |  | 42.2 | 43.1 | 42.2 | 28.0 | 32.3 | 35.1 | 48.2 | top, top shield |  |
| 11 | Bloodfur Bulwark (280063) | 44.4 |  |  |  | 44.4 | 45.3 | 44.4 | 30.7 | 35.7 | 39.1 | 48.0 | top, top shield |  |
| 12 | Heroic Guard of Blocking (15887, suffix 1675) | 41.6 |  |  |  | 41.6 | 42.6 | 41.6 | 27.6 | 31.9 | 34.7 | 47.8 | top |  |
| 13 | Draconian Deflector (12602) | 46.2 |  |  |  | 46.2 | 46.2 | 46.2 | 33.9 | 37.7 | 41.2 | 47.6 | top, top shield |  |
| 14 | Barrier Shield (18499) | 42.6 |  |  |  | 42.6 | 43.4 | 42.6 | 29.7 | 34.4 | 38.4 | 47.5 | top |  |
| 15 | The Immovable Object (19321) | 46.5 |  |  |  | 46.5 | 47.2 | 46.5 | 35.3 | 40.7 | 44.0 | 44.5 | top, top shield |  |
| 16 | Engraved Wall of Blocking (10363, suffix 1674) | 40.6 |  |  |  | 40.6 | 41.6 | 40.6 | 26.8 | 31.0 | 33.6 | 46.7 | top |  |
| 17 | Glorious Shield of Blocking (14973, suffix 1674) | 40.6 |  |  |  | 40.6 | 41.6 | 40.6 | 26.8 | 31.0 | 33.6 | 46.7 | top |  |
| 18 | Emerald Shield of Blocking (10365, suffix 1674) | 40.1 |  |  |  | 40.1 | 41.0 | 40.1 | 26.4 | 30.5 | 33.1 | 46.2 | top |  |
| 19 | Ornate Shield of Blocking (10362, suffix 1674) | 39.5 |  |  |  | 39.5 | 40.5 | 39.5 | 26.0 | 30.0 | 32.6 | 45.7 | top |  |
| 20 | Templar Shield of Blocking (10364, suffix 1674) | 39.5 |  |  |  | 39.5 | 40.5 | 39.5 | 26.0 | 30.0 | 32.6 | 45.7 | top |  |
| 21 | Sacred Protector (16998) | 44.9 |  |  |  | 44.9 | 45.4 | 44.9 | 33.9 | 39.4 | 40.5 | 40.8 | top, top shield |  |
| 22 | Draconian Aegis of the Legion (22336) | 44.3 |  |  |  | 44.3 | 45.1 | 44.3 | 34.1 | 38.8 | 40.3 | 40.7 | top, top shield |  |
| 23 | Lofty Shield of Blocking (14930, suffix 1673) | 38.9 |  |  |  | 38.9 | 39.8 | 38.9 | 25.5 | 29.4 | 31.9 | 45.0 | top |  |
| 24 | Rattlecage Buckler (14528) | 44.3 |  |  |  | 44.3 | 44.8 | 44.3 | 34.0 | 39.1 | 40.0 | 41.0 | top, top shield |  |
| 25 | Darrowshire Strongguard (14002) | 44.4 |  |  |  | 44.4 | 44.7 | 44.4 | 33.1 | 37.4 | 40.0 | 43.4 | top |  |
| 26 | High Chief's Shield of Blocking (14964, suffix 1673) | 38.4 |  |  |  | 38.4 | 39.3 | 38.4 | 25.1 | 29.0 | 31.4 | 44.5 | top |  |
| 27 | Skullflame Shield (1168) | 42.9 | 0.8 |  |  | 43.6 | 44.3 | 43.6 | 33.5 | 37.9 | 39.0 | 40.3 | top, top shield, guide |  |
| 28 | Antique Bulwark (281637) | 44.1 |  |  |  | 44.1 | 44.2 | 44.1 | 32.4 | 36.3 | 39.2 | 44.3 | top |  |
| 31 | Raptorscale Bulwark (280014) | 43.2 |  |  |  | 43.2 | 44.0 | 43.2 | 32.6 | 37.2 | 39.1 | 41.9 | top |  |
| 32 | Dreadguard's Protector (18756) | 43.0 |  |  |  | 43.0 | 43.9 | 43.0 | 33.3 | 37.7 | 39.2 | 39.6 | top |  |
| 33 | Crest of Supremacy (10835) | 42.9 |  |  |  | 42.9 | 43.3 | 42.9 | 31.9 | 36.6 | 38.9 | 43.5 | top |  |
| 34 | Avalanchion's Stony Hide (18673) | 42.8 |  |  |  | 42.8 | 43.4 | 42.8 | 32.3 | 37.2 | 39.5 | 39.8 | top |  |
| 35 | Burrow Barricade (274418) | 42.7 |  |  |  | 42.7 | 43.4 | 42.7 | 32.1 | 37.0 | 38.2 | 38.4 | top |  |
| 39 | Intricately Runed Shield (18696) | 42.4 |  |  |  | 42.4 | 43.1 | 42.4 | 32.5 | 37.3 | 40.4 | 40.9 | top, top shield |  |
| 40 | Triumphant Shield of the Monkey (15687, suffix 614) | 42.1 |  |  |  | 42.1 | 43.1 | 42.1 | 31.2 | 36.8 | 38.6 | 41.1 | top |  |
| 41 | Plague Defiled Buckler (276456) | 42.3 |  |  |  | 42.3 | 43.0 | 42.3 | 32.4 | 37.0 | 38.5 | 38.9 | top |  |
| 42 | Argent Defender (13243) | 42.3 |  |  |  | 42.3 | 43.0 | 42.3 | 32.0 | 36.8 | 38.1 | 38.5 | top |  |
| 47 | Rhombeard Protector (13205) | 42.2 |  |  |  | 42.2 | 42.4 | 42.2 | 32.5 | 37.7 | 38.4 | 39.1 | top, top shield |  |
| 51 | Blackskull Shield (1169) | 41.5 |  |  |  | 41.5 | 41.5 | 41.5 | 32.4 | 36.4 | 37.6 | 37.9 | top |  |
| 92 | Skull of Burning Shadows (13524) | 1.4 |  |  |  | 1.4 | 9.4 | 1.4 | 1.1 | 1.0 | 0.8 | 1.5 | top held |  |
| 93 | Ancient Cornerstone Grimoire (17067) | 7.6 | 1.3 |  |  | 8.8 | 8.6 | 8.8 | 7.3 | 8.7 | 8.2 | 8.3 | top held |  |
| 94 | Scepter of Interminable Focus (22329) | 3.8 |  |  |  | 3.8 | 8.4 | 3.8 | 3.5 | 4.4 | 3.6 | 3.8 | top held |  |
| 95 | Despair's End (278405) | 7.9 |  |  |  | 7.9 | 7.9 | 7.9 | 6.0 | 7.4 | 7.2 | 7.0 | top held |  |
| 96 | Tome of Knowledge (13385) | 6.4 |  |  |  | 6.4 | 6.7 | 6.4 | 4.5 | 6.1 | 6.2 | 7.8 | top held |  |
| 97 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 5.8 |  |  |  | 5.8 | 6.2 | 5.8 | 3.5 | 5.0 | 5.5 | 7.6 | top held |  |
| 98 | Master's Rod of the Monkey (15942, suffix 614) | 5.8 |  |  |  | 5.8 | 6.2 | 5.8 | 3.5 | 5.0 | 5.5 | 7.6 | top held |  |
| 99 | Eternal Rod of the Monkey (15989, suffix 614) | 5.8 |  |  |  | 5.8 | 6.2 | 5.8 | 3.5 | 5.0 | 5.5 | 7.6 | top held |  |
| 100 | Tome of the Darkspear Prophecy (272087) | 7.3 |  |  |  | 7.3 | 7.4 | 7.3 | 5.3 | 6.5 | 6.4 | 6.2 | top held |  |
| 101 | Cloud Stone (17737) | 1.2 |  |  |  | 1.2 | 7.3 | 1.2 | 1.0 | 1.5 | 1.2 | 1.4 | top held |  |
| 102 | Elegant Scepter of the Monkey (15940, suffix 611) | 5.3 |  |  |  | 5.3 | 5.7 | 5.3 | 3.2 | 4.6 | 5.0 | 6.9 | top held |  |
| 103 | Bonecaster's Star of the Monkey (15986, suffix 611) | 5.3 |  |  |  | 5.3 | 5.7 | 5.3 | 3.2 | 4.6 | 5.0 | 6.9 | top held |  |
| 104 | Astral Orb of the Monkey (15987, suffix 611) | 5.3 |  |  |  | 5.3 | 5.7 | 5.3 | 3.2 | 4.6 | 5.0 | 6.9 | top held |  |
| 105 | Resplendent Orb of the Monkey (15988, suffix 611) | 5.3 |  |  |  | 5.3 | 5.7 | 5.3 | 3.2 | 4.6 | 5.0 | 6.9 | top held |  |
| 112 | Tome of the Lost (22253) | 6.0 |  |  |  | 6.0 | 6.1 | 6.0 | 4.9 | 5.6 | 5.6 | 5.5 | top held |  |
| 113 | Brightly Glowing Stone (18523) | 5.7 |  |  |  | 5.7 | 5.9 | 5.7 | 4.2 | 4.9 | 5.0 | 4.8 | top held |  |
| 114 | Tome of the Darkspear Prophecy (272088) | 5.8 |  |  |  | 5.8 | 5.9 | 5.8 | 4.2 | 5.2 | 5.1 | 4.9 | top held |  |
| 115 | Faintly Glowing Orb (279912) | 5.8 |  |  |  | 5.8 | 5.8 | 5.8 | 4.1 | 5.1 | 4.9 | 4.9 | top held |  |
| 118 | Book of the Dead (13353) | 4.7 | 0.8 |  |  | 5.5 | 5.0 | 5.5 | 4.0 | 5.6 | 4.9 | 5.0 | top held |  |
| 123 | Obsidian Bauble (18316) | 4.7 |  |  |  | 4.7 | 5.1 | 4.7 | 4.3 | 4.9 | 4.7 | 4.7 | top held |  |
| 138 | Furbolg Medicine Pouch (16768) | 3.1 |  |  |  | 3.1 | 3.1 | 3.1 | 2.0 | 2.5 | 2.5 | 2.4 | unvalued: unmodelled use |  |
| 151 | Testament of Hope (13315) | 1.0 |  |  |  | 1.0 | 0.9 | 1.0 | 0.8 | 1.0 | 0.9 | 1.0 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -2.3 |  |  |  | -2.3 | -3.2 | -2.3 | -1.2 | -1.7 | -3.0 | -5.7 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | top, current |  |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | 0.2 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |


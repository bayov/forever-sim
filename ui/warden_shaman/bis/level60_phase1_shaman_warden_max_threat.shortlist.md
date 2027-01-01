# Shortlist: shaman_warden_max_threat

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `571c8349f566d09bd75b`, in 5m36s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.2% (above 8% hit), Defense 343.0 (below 440 Defense), miss+dodge+parry+block 54.2% (below uncrushable).

Final set: hit 8.2% (above 8% hit), Defense 353.0 (below 440 Defense), miss+dodge+parry+block 55.4% (below uncrushable).

Weights per point (the six largest):

- current: Expertise 4.7371, Crit 3.0078, MeleeHaste 2.4723, Parry 1.4588, Dodge 1.1813, Block -0.6793
- below 8% hit: Hit 9.2495, Expertise 6.9333, MeleeHaste 3.9522, Crit 3.2671, Parry 1.1890, Block -0.8015
- above 8% hit: Expertise 4.7371, Crit 3.0078, MeleeHaste 2.4723, Parry 1.4588, Dodge 1.1813, Block -0.6793
- below 440 Defense: Expertise 4.0949, Crit 2.8174, MeleeHaste 2.1988, Parry 1.3436, Dodge 1.2956, SpellPenetration 0.4167
- above 440 Defense: Expertise 3.9461, Crit 3.3038, MeleeHaste 2.4645, Dodge 2.0238, Parry 1.9192, SpellHaste 0.8273
- below uncrushable: Expertise 4.7212, Parry 3.3537, Dodge 3.0765, Crit 3.0077, MeleeHaste 2.4690, Block 1.2435
- above uncrushable: Parry 6.1792, Dodge 5.9017, Expertise 4.6525, Block 4.0495, Crit 3.0071, MeleeHaste 2.4237

## head (42 of 1927 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 16.1 |  |  |  | 16.1 | 35.4 | 16.1 | 14.4 | 14.5 | 15.5 | 15.7 | top |  |
| 2 | Hood of Fractured Halls (278972) | 17.8 |  |  |  | 17.8 | 33.8 | 17.8 | 14.3 | 16.0 | 18.1 | 19.8 | top |  |
| 3 | Crown of the Crescent Hunt (278302) | 22.2 |  |  |  | 22.2 | 33.6 | 22.2 | 17.0 | 19.4 | 22.5 | 25.3 | top |  |
| 4 | Spiritcaller Headdress (280963) | 18.9 |  |  | 0.5 | 19.4 | 31.2 | 19.4 | 17.1 | 17.3 | 18.2 | 18.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 5 | Helm of the Murkwatch (278417) | 17.4 |  |  |  | 17.4 | 28.9 | 17.4 | 14.9 | 15.4 | 15.8 | 16.1 | top |  |
| 6 | Thaloruun, Crown of the Wild King (278488) | 25.5 |  |  |  | 25.5 | 28.6 | 25.5 | 21.5 | 23.5 | 25.9 | 27.5 | top |  |
| 7 | Mask of the Unforgiven (13404) | 9.5 |  |  |  | 9.5 | 28.2 | 9.5 | 8.9 | 8.8 | 10.0 | 12.4 | top |  |
| 8 | Mask of Festering Madness (278237) | 16.5 |  |  |  | 16.5 | 27.5 | 16.5 | 12.8 | 14.6 | 17.0 | 19.3 | top |  |
| 9 | Spiritcaller Crown (280957) | 23.3 |  |  | 1.3 | 24.7 | 27.4 | 24.7 | 21.6 | 21.8 | 23.0 | 23.2 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Roostkeeper's Visage (278273) | 20.3 |  |  |  | 20.3 | 22.7 | 20.3 | 18.6 | 17.3 | 21.3 | 25.5 | top |  |
| 11 | Crown of the Hollow Queen (278615) | 14.3 |  |  |  | 14.3 | 25.3 | 14.3 | 12.7 | 13.0 | 13.9 | 13.9 | top |  |
| 12 | Mask of the Dreadmother (278936) | 18.3 |  |  |  | 18.3 | 18.5 | 18.3 | 16.0 | 16.0 | 20.1 | 25.1 | top |  |
| 13 | Howling Peak Helm (279515) | 21.8 |  |  |  | 21.8 | 21.2 | 21.8 | 16.7 | 19.1 | 21.8 | 24.2 | top |  |
| 14 | Black Dragonscale Helm (252605) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | 16.7 | 20.1 | 21.6 | 23.7 | top |  |
| 15 | Coif of The Five Thunders (227002) | 19.6 |  |  | 1.2 | 20.8 | 22.6 | 20.8 | 18.3 | 19.6 | 19.8 | 20.2 | top |  |
| 16 | Outlaw's Collar (279253) | 20.5 |  |  |  | 20.5 | 20.8 | 20.5 | 16.7 | 18.5 | 20.6 | 22.1 | top |  |
| 17 | Blue Dragonscale Helm (252604) | 12.0 |  |  |  | 12.0 | 21.6 | 12.0 | 10.3 | 11.0 | 11.0 | 11.4 | top |  |
| 18 | Face of The Five Thunders (227021) | 19.6 |  |  | 1.2 | 20.9 | 21.6 | 20.9 | 18.2 | 19.3 | 19.5 | 19.8 | top |  |
| 19 | Helmet of Ten Storms (16947) | 21.1 |  |  |  | 21.1 | 21.3 | 21.1 | 17.9 | 19.5 | 18.9 | 19.6 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Beaststalker's Cap (16677) | 17.9 |  |  | 1.1 | 19.1 | 18.7 | 19.1 | 15.1 | 16.8 | 18.8 | 20.6 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Scarlet Executioner's Guise (284086) | 6.1 |  |  |  | 6.1 | 20.4 | 6.1 | 5.6 | 5.9 | 5.7 | 6.2 | top |  |
| 22 | Backwood Helm (18421) | 18.6 |  |  |  | 18.6 | 18.4 | 18.6 | 14.9 | 17.0 | 18.5 | 20.3 | top, guide |  |
| 23 | Tattered Leather Hood (18698) | 10.9 |  |  |  | 10.9 | 20.1 | 10.9 | 8.7 | 9.0 | 10.5 | 11.1 | top |  |
| 24 | Shapeshifter's Helm (270117) | 14.0 |  |  |  | 14.0 | 13.4 | 14.0 | 11.4 | 12.4 | 15.8 | 20.0 | top |  |
| 25 | Phantomspeaker Mask (278450) | 19.8 |  |  |  | 19.8 | 20.0 | 19.8 | 16.8 | 18.2 | 18.1 | 18.6 | top |  |
| 26 | Helm of Narv (2245) | 19.2 |  |  |  | 19.2 | 19.4 | 19.2 | 15.5 | 16.4 | 18.6 | 20.0 | top, guide |  |
| 28 | Skyfury Helm (20134) | 19.0 |  |  |  | 19.0 | 19.7 | 19.0 | 16.5 | 17.8 | 17.6 | 18.0 | top |  |
| 29 | Dinofrill Casque (280019) | 18.5 |  |  |  | 18.5 | 18.7 | 18.5 | 15.0 | 16.4 | 18.0 | 19.4 | top, guide |  |
| 31 | Crown of The Five Thunders (227013) | 16.9 |  |  | 1.2 | 18.1 | 18.4 | 18.1 | 15.7 | 16.8 | 16.7 | 17.2 | top |  |
| 33 | Tempestwing Circlet (278280) | 17.6 |  |  |  | 17.6 | 18.1 | 17.6 | 15.3 | 16.9 | 17.0 | 17.1 | top |  |
| 35 | Shadowcraft Cap (16707) | 14.0 |  |  | 1.1 | 15.1 | 15.0 | 15.1 | 12.2 | 13.4 | 15.4 | 17.2 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Spiritcaller Helmet (280951) | 16.8 |  |  | 0.4 | 17.2 | 16.7 | 17.2 | 14.3 | 15.0 | 15.5 | 16.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 42 | Savage Gladiator Helm (11729) | 15.2 |  |  | 1.4 | 16.6 | 16.8 | 16.6 | 13.7 | 14.3 | 15.8 | 16.8 | guide |  |
| 43 | Coif of Elements (16667) | 15.0 |  |  | 1.3 | 16.4 | 16.5 | 16.4 | 14.0 | 14.9 | 15.1 | 15.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Defias Enforcer's Mask (287019) | 13.3 |  |  |  | 13.3 | 16.0 | 13.3 | 11.6 | 11.3 | 12.5 | 12.3 | unvalued: set not in the sim |  |
| 83 | Dreadmist Mask (16698) | 11.1 |  |  | 1.3 | 12.4 | 12.5 | 12.4 | 10.7 | 11.4 | 11.9 | 12.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Wildheart Cowl (16720) | 10.3 |  |  | 2.0 | 12.3 | 12.2 | 12.3 | 10.7 | 11.5 | 11.6 | 12.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Magister's Crown (16686) | 10.5 |  |  | 1.3 | 11.9 | 11.8 | 11.9 | 10.0 | 11.0 | 11.4 | 11.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | The Postmaster's Band (13390) | 10.4 |  |  | 1.1 | 11.5 | 11.5 | 11.5 | 9.9 | 10.7 | 11.0 | 11.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 102 | Devout Crown (16693) | 9.9 |  |  | 1.3 | 11.2 | 11.1 | 11.2 | 9.6 | 10.4 | 10.7 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Twilight Cultist Cowl (20408) | 1.0 |  |  |  | 1.0 | 1.0 | 1.0 | 0.8 | 0.9 | 0.8 | 0.9 | unvalued: set not in the sim |  |
| 186 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (42 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 6.1 |  |  |  | 6.1 | 20.8 | 6.1 | 4.6 | 5.2 | 6.6 | 7.4 | top |  |
| 2 | Gorget of Remorse (278475) | 10.7 |  |  |  | 10.7 | 18.4 | 10.7 | 9.4 | 9.1 | 10.5 | 10.2 | top |  |
| 3 | Locket of Forbidden Love (279498) | 14.5 |  |  |  | 14.5 | 17.0 | 14.5 | 12.3 | 13.4 | 14.9 | 15.5 | top, current |  |
| 4 | Onyxia Tooth Pendant (18404) | 7.0 |  |  |  | 7.0 | 16.4 | 7.0 | 5.8 | 6.6 | 7.2 | 7.6 | top |  |
| 5 | Skywarden Pendant (278298) | 6.7 |  |  |  | 6.7 | 15.9 | 6.7 | 5.2 | 6.2 | 7.4 | 8.4 | top |  |
| 6 | King's Covenant (278495) | 4.9 |  |  |  | 4.9 | 15.6 | 4.9 | 4.6 | 4.8 | 4.9 | 4.9 | top |  |
| 7 | Horn of Ve'han (275736) | 3.5 |  |  |  | 3.5 | 15.4 | 3.5 | 3.4 | 2.9 | 4.3 | 6.1 | top |  |
| 8 | Star of Mystaria (12103) | 3.1 |  |  |  | 3.1 | 15.0 | 3.1 | 2.5 | 2.7 | 2.9 | 3.0 | top |  |
| 9 | Oath of Elune (278538) | 7.6 |  |  |  | 7.6 | 7.4 | 7.6 | 7.4 | 7.5 | 10.2 | 14.8 | top |  |
| 10 | Talisman of Evasion (13177) | 4.9 |  |  |  | 4.9 | 4.2 | 4.9 | 4.7 | 5.4 | 8.5 | 14.4 | top, guide |  |
| 11 | Nacreous Shell Necklace (22403) | 4.4 |  |  |  | 4.4 | 13.8 | 4.4 | 3.8 | 3.9 | 4.2 | 4.1 | top |  |
| 12 | Great Bear's Mark (278323) | 11.3 |  |  |  | 11.3 | 13.7 | 11.3 | 10.3 | 9.6 | 12.0 | 13.7 | top |  |
| 13 | Beads of Ogre Might (22150) | 3.2 |  |  |  | 3.2 | 12.8 | 3.2 | 2.9 | 2.8 | 3.0 | 2.9 | top |  |
| 14 | Everstaring Abomination Eye (284097) | 3.1 |  |  |  | 3.1 | 12.4 | 3.1 | 2.7 | 2.6 | 2.9 | 2.8 | top |  |
| 15 | Evil Eye Pendant (18381) | 6.0 |  |  |  | 6.0 | 5.6 | 6.0 | 5.1 | 5.5 | 8.3 | 12.3 | top, guide |  |
| 16 | Pendant of Celerity (22340) | 3.0 |  |  |  | 3.0 | 12.0 | 3.0 | 2.0 | 2.7 | 3.6 | 4.4 | top |  |
| 17 | Amulet of the Darkmoon (19491) | 9.3 |  |  |  | 9.3 | 9.3 | 9.3 | 7.2 | 8.3 | 10.3 | 11.7 | top, guide |  |
| 18 | Sentimental Locket (276740) | 2.0 |  |  |  | 2.0 | 11.4 | 2.0 | 1.8 | 2.1 | 1.6 | 1.8 | top |  |
| 19 | Shockseed Amulet (278546) | 9.3 |  |  |  | 9.3 | 11.2 | 9.3 | 8.7 | 9.0 | 9.3 | 9.3 | top |  |
| 20 | Verek's Collar (11755) | 4.3 |  |  |  | 4.3 | 4.1 | 4.3 | 4.3 | 4.8 | 6.7 | 10.7 | top, guide |  |
| 21 | Prismatic Pendant of Eluding (12048, suffix 1772) | 3.8 |  |  |  | 3.8 | 3.3 | 3.8 | 3.1 | 4.4 | 6.3 | 9.8 | top |  |
| 22 | Medallion of Grand Marshal Morris (13091) | 3.9 |  |  |  | 3.9 | 3.7 | 3.9 | 4.3 | 3.4 | 5.8 | 9.7 | top |  |
| 23 | Jungle Necklace of Eluding (12046, suffix 1769) | 3.5 |  |  |  | 3.5 | 3.0 | 3.5 | 2.9 | 4.2 | 5.9 | 9.4 | top |  |
| 24 | Fire Opal Necklace of Eluding (11946, suffix 1766) | 3.3 |  |  |  | 3.3 | 2.7 | 3.3 | 2.7 | 3.9 | 5.6 | 8.9 | top |  |
| 25 | Swamp Pendant of Eluding (12045, suffix 1767) | 3.3 |  |  |  | 3.3 | 2.7 | 3.3 | 2.7 | 3.9 | 5.6 | 8.9 | top |  |
| 26 | Whisperchain Amulet (278453) | 8.2 |  |  |  | 8.2 | 8.8 | 8.2 | 7.5 | 8.0 | 7.6 | 7.6 | top |  |
| 27 | Arctic Pendant of Eluding (12044, suffix 1764) | 3.0 |  |  |  | 3.0 | 2.5 | 3.0 | 2.5 | 3.6 | 5.2 | 8.5 | top |  |
| 28 | Scout's Medallion (19534) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | 5.0 | 5.9 | 7.4 | 8.5 | top |  |
| 29 | Riptide Pendant (278933) | 7.7 |  |  |  | 7.7 | 8.5 | 7.7 | 7.1 | 7.5 | 7.6 | 7.5 | top |  |
| 30 | Eskhandar's Collar (18205) | 7.2 |  |  | 0.6 | 7.8 | 8.4 | 7.8 | 7.2 | 7.5 | 7.6 | 7.4 | top |  |
| 31 | Quicksilver Pendant of Eluding (12026, suffix 1760) | 2.7 |  |  |  | 2.7 | 2.2 | 2.7 | 2.3 | 3.4 | 4.9 | 8.1 | top |  |
| 33 | Obsidian Pendant of Eluding (12035, suffix 1760) | 2.7 |  |  |  | 2.7 | 2.2 | 2.7 | 2.3 | 3.4 | 4.9 | 8.1 | top |  |
| 34 | Granite Necklace of Eluding (12036, suffix 1760) | 2.7 |  |  |  | 2.7 | 2.2 | 2.7 | 2.3 | 3.4 | 4.9 | 8.1 | top |  |
| 38 | Seed of Unreason (278271) | 7.0 |  |  |  | 7.0 | 7.6 | 7.0 | 6.3 | 7.2 | 7.0 | 7.0 | top |  |
| 39 | Artifact Seeker's Pendant (277202) | 6.9 |  |  |  | 6.9 | 7.1 | 6.9 | 5.6 | 6.0 | 7.1 | 7.6 | top |  |
| 40 | Lady Maye's Pendant (14558) | 7.4 |  |  |  | 7.4 | 7.4 | 7.4 | 6.2 | 6.7 | 7.2 | 7.0 | top |  |
| 42 | Umbrinoth's Heart (278913) | 6.7 |  |  |  | 6.7 | 6.8 | 6.7 | 5.8 | 6.1 | 6.5 | 6.5 | top |  |
| 44 | Woven Ivy Necklace (19159) | 5.8 |  |  |  | 5.8 | 5.9 | 5.8 | 4.6 | 5.1 | 6.2 | 6.8 | top |  |
| 46 | Orb of the Darkmoon (19426) | 5.8 |  |  |  | 5.8 | 6.3 | 5.8 | 5.4 | 5.3 | 5.6 | 5.6 | top |  |
| 47 | Emberfury Talisman (12929) | 5.7 |  |  |  | 5.7 | 6.2 | 5.7 | 5.2 | 5.6 | 5.5 | 5.4 | top |  |
| 49 | Barbed Thorn Necklace (18289) | 5.6 |  |  |  | 5.6 | 6.0 | 5.6 | 5.0 | 5.1 | 5.4 | 5.3 | top |  |
| 93 | Lei of Lilies (1315) | 2.7 |  |  |  | 2.7 | 2.6 | 2.7 | 2.3 | 2.3 | 2.4 | 2.6 | unvalued: unmodelled use |  |

## shoulder (45 of 1639 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Pauldrons of the Hollow God (278431) | 14.2 |  |  |  | 14.2 | 28.3 | 14.2 | 12.0 | 12.7 | 12.9 | 13.2 | top |  |
| 2 | Auroral Epaulets (278607) | 7.9 |  |  |  | 7.9 | 27.8 | 7.9 | 7.0 | 7.4 | 7.4 | 7.6 | top |  |
| 3 | Spaulders of the King's Hunt (278410) | 17.3 |  |  |  | 17.3 | 27.1 | 17.3 | 13.4 | 15.1 | 17.0 | 18.7 | top |  |
| 4 | Spiritcaller Spaulders (280956) | 21.2 |  |  | 1.3 | 22.6 | 25.6 | 22.6 | 19.6 | 19.8 | 21.1 | 21.3 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 5 | Deepburn Mantle (278946) | 10.6 |  |  |  | 10.6 | 25.4 | 10.6 | 9.7 | 10.0 | 10.1 | 10.0 | top |  |
| 6 | Skyhowl Spaulder (278959) | 13.0 |  |  |  | 13.0 | 24.8 | 13.0 | 11.7 | 12.2 | 12.4 | 13.0 | top |  |
| 7 | Dreamless Sky Epaulets (278441) | 10.4 |  |  |  | 10.4 | 23.6 | 10.4 | 8.9 | 9.4 | 9.8 | 9.8 | top |  |
| 8 | Pauldrons of The Five Thunders (227003) | 12.1 |  |  | 1.2 | 13.3 | 22.9 | 13.3 | 11.6 | 11.9 | 12.1 | 12.3 | top |  |
| 9 | Spiritcaller Spaulders (273934) | 18.6 |  |  | 1.3 | 19.9 | 22.7 | 19.9 | 17.4 | 17.5 | 18.6 | 18.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 10 | Doomwarden Spaulders (278987) | 18.3 |  |  |  | 18.3 | 21.3 | 18.3 | 16.7 | 15.6 | 19.1 | 22.6 | top |  |
| 11 | Mantle of the Greatstag (278212) | 15.3 |  |  |  | 15.3 | 15.2 | 15.3 | 13.6 | 13.2 | 17.2 | 22.4 | top |  |
| 12 | Darkspear Epaulets (272106) | 18.9 |  |  |  | 18.9 | 18.7 | 18.9 | 14.9 | 17.1 | 19.2 | 21.5 | top, guide |  |
| 13 | Spaulders of Lost Paths (278421) | 11.6 |  |  |  | 11.6 | 20.6 | 11.6 | 8.9 | 9.9 | 11.8 | 13.3 | top |  |
| 14 | Defiler's Chain Pauldrons (20158) | 18.3 |  |  | 0.8 | 19.1 | 18.6 | 19.1 | 15.0 | 16.7 | 18.8 | 20.6 | top, guide |  |
| 15 | Savage Gladiator Shoulders (277117) | 9.4 |  |  | 1.4 | 10.8 | 20.4 | 10.8 | 9.4 | 9.4 | 9.6 | 9.7 | top |  |
| 16 | Spaulders of The Five Thunders (227019) | 16.5 |  |  | 1.2 | 17.7 | 20.3 | 17.7 | 15.3 | 15.6 | 16.6 | 16.7 | top |  |
| 17 | Skullforged Pauldrons (278925) | 18.3 |  |  |  | 18.3 | 17.8 | 18.3 | 14.1 | 16.2 | 18.3 | 20.3 | top |  |
| 18 | Truestrike Shoulders (12927) | 6.0 |  |  |  | 6.0 | 20.2 | 6.0 | 5.2 | 5.2 | 5.3 | 5.4 | top |  |
| 19 | Twin Fang Mantle (278660) | 15.1 |  |  |  | 15.1 | 19.9 | 15.1 | 12.2 | 13.5 | 15.1 | 16.2 | top |  |
| 20 | Darkspear Pauldrons (272105) | 16.2 |  |  |  | 16.2 | 16.1 | 16.2 | 12.7 | 14.8 | 17.0 | 19.2 | top |  |
| 21 | Spiritcaller Mantle (280962) | 17.8 |  |  | 0.5 | 18.3 | 18.8 | 18.3 | 15.8 | 16.7 | 16.8 | 17.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Hermit's Pauldron (275737) | 6.4 |  |  |  | 6.4 | 18.6 | 6.4 | 5.6 | 5.8 | 5.5 | 6.0 | top |  |
| 23 | Defiler's Mail Pauldrons (20203) | 17.3 |  |  | 0.8 | 18.1 | 17.8 | 18.1 | 14.6 | 15.9 | 17.3 | 18.4 | top |  |
| 24 | Defiler's Leather Shoulders (20194) | 15.4 |  |  | 0.8 | 16.2 | 16.3 | 16.2 | 13.1 | 14.2 | 16.0 | 17.6 | top |  |
| 25 | Defiler's Lizardhide Shoulders (20175) | 15.9 |  |  | 0.5 | 16.4 | 16.5 | 16.4 | 13.3 | 14.5 | 15.9 | 16.9 | top |  |
| 27 | Spiritcaller Mantle (276540) | 15.5 |  |  | 0.5 | 15.9 | 16.4 | 15.9 | 13.8 | 14.6 | 14.6 | 14.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 29 | Stratholme Militia Shoulderguard (18742) | 14.0 |  |  |  | 14.0 | 13.7 | 14.0 | 10.7 | 12.3 | 14.3 | 16.2 | top |  |
| 30 | Bone Golem Shoulders (18686) | 14.4 |  |  |  | 14.4 | 14.0 | 14.4 | 11.0 | 12.7 | 14.4 | 16.1 | top, guide |  |
| 32 | Mantle of Malignant Ascension (279482) | 15.2 |  |  |  | 15.2 | 15.9 | 15.2 | 13.4 | 14.3 | 14.4 | 14.4 | top |  |
| 33 | Darkspear Shoulderguards (272958) | 15.1 |  |  |  | 15.1 | 15.2 | 15.1 | 12.6 | 13.5 | 13.8 | 14.0 | top |  |
| 34 | Gravesilk Mantle (278942) | 14.9 |  |  |  | 14.9 | 14.8 | 14.9 | 12.4 | 12.8 | 13.4 | 13.7 | top |  |
| 35 | Beaststalker's Mantle (16679) | 13.0 |  |  | 1.1 | 14.1 | 13.9 | 14.1 | 11.4 | 12.3 | 13.5 | 14.6 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Spiritcaller Epaulets (280944) | 14.2 |  |  | 0.4 | 14.6 | 14.6 | 14.6 | 12.3 | 12.9 | 13.1 | 13.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 37 | Sunken Spaulders (278442) | 14.2 |  |  |  | 14.2 | 14.5 | 14.2 | 12.1 | 13.2 | 13.3 | 13.4 | top |  |
| 39 | Shadowcraft Spaulders (16708) | 10.7 |  |  | 1.1 | 11.8 | 13.3 | 11.8 | 9.1 | 10.5 | 12.5 | 14.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Pauldrons of Elements (16669) | 11.9 |  |  | 1.3 | 13.3 | 14.1 | 13.3 | 11.4 | 12.0 | 12.3 | 12.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Stormshroud Shoulders (15058) | 9.0 |  |  | 0.7 | 9.8 | 9.7 | 9.8 | 8.9 | 10.0 | 11.0 | 13.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Spiritcaller Epaulets (273938) | 12.3 |  |  | 0.4 | 12.7 | 12.7 | 12.7 | 10.7 | 11.2 | 11.4 | 11.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 57 | Mantle of The Five Thunders (227011) | 11.1 |  |  | 1.2 | 12.3 | 12.3 | 12.3 | 10.5 | 11.0 | 11.1 | 11.5 | set partner |  |
| 75 | Wildheart Spaulders (16718) | 8.6 |  |  | 2.0 | 10.6 | 10.5 | 10.6 | 9.2 | 9.8 | 10.0 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Dreadmist Mantle (16701) | 8.6 |  |  | 1.3 | 9.9 | 10.1 | 9.9 | 8.6 | 9.0 | 9.4 | 9.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Magister's Mantle (16689) | 7.6 |  |  | 1.3 | 8.9 | 8.9 | 8.9 | 7.6 | 8.3 | 8.6 | 8.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Defias Enforcer's Shoulderpads (276741) | 8.2 |  |  |  | 8.2 | 8.8 | 8.2 | 7.3 | 7.4 | 7.6 | 7.5 | unvalued: set not in the sim |  |
| 119 | Devout Mantle (16695) | 6.6 |  |  | 1.3 | 7.9 | 7.7 | 7.9 | 6.7 | 7.5 | 7.6 | 7.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Twilight Cultist Mantle (20406) | 0.9 |  |  |  | 0.9 | 1.0 | 0.9 | 0.8 | 0.8 | 0.8 | 0.8 | unvalued: set not in the sim |  |

## back (33 of 1462 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Omenfur Pelt (278962) | 8.5 |  |  |  | 8.5 | 20.2 | 8.5 | 6.3 | 7.4 | 9.2 | 10.5 | top |  |
| 2 | Decayer's Drape (278270) | 6.9 |  |  |  | 6.9 | 18.5 | 6.9 | 6.6 | 6.4 | 7.0 | 7.1 | top |  |
| 3 | Astral Veil (278539) | 7.7 |  |  |  | 7.7 | 18.2 | 7.7 | 6.7 | 6.9 | 7.3 | 7.2 | top |  |
| 4 | Cloak of the Unerring (278412) | 8.0 |  |  |  | 8.0 | 17.6 | 8.0 | 6.7 | 7.1 | 8.0 | 8.5 | top |  |
| 5 | Eskhandar's Pelt (18204) | 7.2 |  |  | 0.6 | 7.8 | 17.6 | 7.8 | 7.1 | 7.5 | 7.4 | 7.4 | top |  |
| 6 | Cloak of the Verdant Conclave (278446) | 13.8 |  |  |  | 13.8 | 17.4 | 13.8 | 12.6 | 11.8 | 14.8 | 17.5 | top, current |  |
| 7 | Regent's Veil (278550) | 7.6 |  |  |  | 7.6 | 17.1 | 7.6 | 6.9 | 6.4 | 7.8 | 9.2 | top |  |
| 8 | Shifting Cloak (18511) | 8.8 |  |  |  | 8.8 | 8.2 | 8.8 | 7.0 | 8.7 | 11.4 | 15.6 | top, guide |  |
| 9 | Stalwart Cloak (272415) | 5.3 |  |  |  | 5.3 | 14.7 | 5.3 | 4.4 | 4.3 | 4.6 | 4.6 | top |  |
| 10 | Howler's Furs (272414) | 4.4 |  |  |  | 4.4 | 14.1 | 4.4 | 3.9 | 3.9 | 4.1 | 4.1 | top |  |
| 11 | Arcanoweave Cloak (272411) | 4.5 |  |  |  | 4.5 | 14.0 | 4.5 | 4.0 | 4.3 | 4.3 | 4.4 | top |  |
| 12 | Shroud of Bygone Thrones (278514) | 10.4 |  |  |  | 10.4 | 10.5 | 10.4 | 8.3 | 9.3 | 10.7 | 11.5 | top |  |
| 13 | Phantom Commander Cloak (278259) | 8.3 |  |  |  | 8.3 | 8.0 | 8.3 | 6.0 | 7.6 | 9.5 | 11.4 | top |  |
| 14 | Cloak of Wild Majesty (280205) | 9.9 |  |  |  | 9.9 | 11.0 | 9.9 | 8.5 | 9.7 | 9.5 | 9.5 | top |  |
| 15 | Drape of the Black March (278917) | 9.6 |  |  |  | 9.6 | 10.2 | 9.6 | 8.6 | 9.5 | 9.3 | 9.3 | top |  |
| 16 | Cloak of Flames (3475) | 0.8 |  |  |  | 0.8 | 10.1 | 0.8 | 0.7 | 0.7 | 0.6 | 0.7 | top |  |
| 17 | Sapphiron Drape (17078) | 9.1 |  |  |  | 9.1 | 9.6 | 9.1 | 8.0 | 8.5 | 8.7 | 8.7 | top |  |
| 18 | Drape of the Black Thorn (278215) | 8.9 |  |  |  | 8.9 | 9.6 | 8.9 | 8.0 | 8.4 | 8.4 | 8.3 | top |  |
| 19 | Redoubt Cloak (18495) | 5.8 |  |  |  | 5.8 | 5.7 | 5.8 | 5.6 | 4.8 | 6.7 | 9.4 | top, guide |  |
| 20 | Shadow Prowler's Cloak (22269) | 7.6 |  |  |  | 7.6 | 7.3 | 7.6 | 5.6 | 6.6 | 8.2 | 9.4 | top |  |
| 21 | Cloak of the Tidemistress (276737) | 4.6 |  |  |  | 4.6 | 9.3 | 4.6 | 3.9 | 3.7 | 4.0 | 3.9 | top |  |
| 22 | Pale Moon Cloak (18734) | 5.9 |  |  |  | 5.9 | 9.0 | 5.9 | 5.2 | 5.3 | 5.1 | 5.2 | top |  |
| 23 | Stoneskin Gargoyle Cape (13397) | 8.1 |  |  |  | 8.1 | 8.3 | 8.1 | 6.6 | 7.0 | 8.0 | 8.6 | top, guide |  |
| 24 | Cape of the Black Baron (13340) | 6.5 |  |  |  | 6.5 | 6.4 | 6.5 | 4.9 | 6.0 | 7.2 | 8.5 | top |  |
| 25 | Blisterbane Wrap (12552) | 6.4 |  |  |  | 6.4 | 6.2 | 6.4 | 4.8 | 5.9 | 6.9 | 8.2 | top |  |
| 26 | Predator's Shroud (287044) | 7.3 |  |  |  | 7.3 | 7.4 | 7.3 | 5.8 | 6.3 | 7.4 | 8.0 | top |  |
| 29 | Fel Cape (279269) | 7.5 |  |  |  | 7.5 | 7.9 | 7.5 | 6.6 | 6.9 | 7.0 | 6.9 | top |  |
| 30 | Chromatic Cloak (18509) | 7.5 |  |  |  | 7.5 | 7.8 | 7.5 | 6.6 | 7.3 | 6.6 | 6.7 | top |  |
| 31 | Blackveil Cape (11626) | 5.7 |  |  |  | 5.7 | 5.6 | 5.7 | 4.3 | 5.3 | 6.4 | 7.7 | top |  |
| 32 | Deathguard's Cloak (20068) | 7.1 |  |  |  | 7.1 | 7.4 | 7.1 | 6.0 | 6.3 | 7.0 | 7.3 | top |  |
| 33 | Dark Phantom Cape (13122) | 5.2 |  |  |  | 5.2 | 4.9 | 5.2 | 3.7 | 4.8 | 6.0 | 7.3 | top |  |
| 34 | Cloak of Earth and Sky (279270) | 7.0 |  |  |  | 7.0 | 7.3 | 7.0 | 6.3 | 6.1 | 6.5 | 6.6 | top |  |
| 35 | The Emperor's New Cape (11930) | 6.8 |  |  |  | 6.8 | 6.7 | 6.8 | 5.3 | 5.7 | 6.8 | 7.3 | guide |  |

## chest (40 of 2525 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 19.8 |  |  |  | 19.8 | 40.0 | 19.8 | 15.0 | 17.4 | 21.3 | 24.6 | top |  |
| 2 | Blightbark Hauberk (278251) | 17.2 |  |  |  | 17.2 | 32.4 | 17.2 | 14.8 | 15.3 | 15.5 | 16.0 | top |  |
| 3 | Ritualforged Breastplate (280210) | 21.3 |  |  |  | 21.3 | 31.6 | 21.3 | 18.4 | 19.0 | 19.4 | 19.7 | top |  |
| 4 | Wildfang Chainmail (278544) | 21.6 |  |  |  | 21.6 | 30.4 | 21.6 | 16.8 | 19.0 | 21.2 | 23.4 | top |  |
| 5 | Cuirass of the Broken Oath (278275) | 27.9 |  |  |  | 27.9 | 27.8 | 27.9 | 22.4 | 25.4 | 27.6 | 30.0 | top, current |  |
| 6 | Tunic of the Restless (278449) | 18.3 |  |  |  | 18.3 | 30.0 | 18.3 | 14.0 | 16.1 | 18.6 | 21.3 | top |  |
| 7 | Vest of the Lightless Sky (278509) | 19.8 |  |  |  | 19.8 | 29.8 | 19.8 | 16.6 | 18.5 | 19.9 | 21.4 | top |  |
| 8 | Robe of Withered Boughs (278236) | 10.6 |  |  |  | 10.6 | 29.7 | 10.6 | 9.4 | 9.6 | 10.1 | 10.0 | top |  |
| 9 | Furbolg Rib Protector (280084) | 14.9 |  |  |  | 14.9 | 28.6 | 14.9 | 11.6 | 12.8 | 14.6 | 16.4 | top, guide |  |
| 10 | Breastplate of Bloodthirst (12757) | 18.7 |  |  |  | 18.7 | 28.0 | 18.7 | 14.7 | 16.5 | 19.4 | 21.7 | top |  |
| 11 | Dreambound Husk (278429) | 19.6 |  |  |  | 19.6 | 20.0 | 19.6 | 17.6 | 17.5 | 21.7 | 27.6 | top |  |
| 12 | Warhide Vest (278973) | 24.7 |  |  |  | 24.7 | 24.1 | 24.7 | 19.1 | 21.7 | 24.5 | 27.1 | top |  |
| 13 | Spiritcaller Armor (280955) | 24.2 |  |  | 1.3 | 25.5 | 26.5 | 25.5 | 22.2 | 23.4 | 23.6 | 23.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Dawn Armor (252483) | 17.0 |  |  |  | 17.0 | 25.9 | 17.0 | 12.9 | 15.8 | 18.6 | 21.8 | top |  |
| 15 | Onyxia Scale Breastplate (15141) | 24.9 |  |  |  | 24.9 | 25.1 | 24.9 | 20.5 | 22.7 | 23.6 | 25.6 | top |  |
| 16 | Robes of Dark Summons (280057) | 7.6 |  |  |  | 7.6 | 24.8 | 7.6 | 6.8 | 6.6 | 7.0 | 6.9 | top |  |
| 17 | Chain of the Dark Elder (278314) | 22.5 |  |  |  | 22.5 | 23.1 | 22.5 | 18.5 | 20.7 | 22.2 | 24.3 | top |  |
| 18 | Spiritcaller Embrace (280961) | 22.8 |  |  | 0.5 | 23.2 | 23.8 | 23.2 | 20.1 | 21.1 | 21.2 | 21.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 19 | Chain of The Five Thunders (227024) | 21.2 |  |  | 1.2 | 22.4 | 23.4 | 22.4 | 19.7 | 20.7 | 20.8 | 21.1 | top |  |
| 20 | Breastplate of the Drowned Moon (278931) | 22.4 |  |  |  | 22.4 | 23.2 | 22.4 | 19.4 | 20.9 | 20.7 | 21.1 | top |  |
| 21 | Savage Gladiator Chain (11726) | 21.1 |  |  | 1.4 | 22.5 | 23.2 | 22.5 | 19.1 | 20.8 | 21.7 | 23.1 | top, guide |  |
| 22 | Beaststalker's Tunic (16674) | 19.6 |  |  | 1.1 | 20.8 | 20.5 | 20.8 | 16.6 | 18.5 | 20.4 | 22.5 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Ogre Forged Hauberk (18530) | 20.5 |  |  |  | 20.5 | 20.6 | 20.5 | 16.6 | 18.7 | 20.2 | 22.1 | top, guide |  |
| 24 | Shadowcraft Tunic (16721) | 13.8 |  |  | 1.1 | 15.0 | 21.9 | 15.0 | 11.6 | 13.3 | 15.7 | 18.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Vest of The Five Thunders (227004) | 18.6 |  |  | 1.2 | 19.8 | 21.9 | 19.8 | 17.3 | 18.2 | 18.7 | 19.4 | top |  |
| 27 | Bloodmail Hauberk (14611) | 15.3 |  |  | 1.6 | 16.9 | 16.4 | 16.9 | 14.5 | 15.9 | 17.3 | 20.6 | top |  |
| 28 | Spiritcaller Breastplate (280950) | 19.2 |  |  | 0.4 | 19.6 | 19.5 | 19.6 | 16.5 | 17.2 | 17.5 | 18.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 29 | Starshaper Vestments (278307) | 18.6 |  |  |  | 18.6 | 19.5 | 18.6 | 16.4 | 17.4 | 17.7 | 17.7 | top |  |
| 30 | Tunic of The Five Thunders (227016) | 18.0 |  |  | 1.2 | 19.2 | 19.5 | 19.2 | 16.7 | 17.8 | 17.6 | 18.1 | top |  |
| 31 | Vest of Elements (16666) | 16.7 |  |  | 1.3 | 18.1 | 19.3 | 18.1 | 15.7 | 16.4 | 16.8 | 17.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Defias Enforcer's Chest (287020) | 13.6 |  |  |  | 13.6 | 13.6 | 13.6 | 10.6 | 12.1 | 14.2 | 16.0 | unvalued: set not in the sim |  |
| 64 | Stormshroud Armor (15056) | 9.9 |  |  | 0.7 | 10.6 | 10.7 | 10.6 | 9.9 | 11.6 | 11.9 | 14.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 79 | Dreadmist Robe (16700) | 11.3 |  |  | 1.3 | 12.7 | 13.7 | 12.7 | 10.9 | 11.5 | 12.2 | 12.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Wildheart Vest (16706) | 10.6 |  |  | 2.0 | 12.5 | 12.3 | 12.5 | 10.8 | 11.5 | 11.7 | 12.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | The Postmaster's Tunic (13388) | 10.9 |  |  | 1.1 | 12.0 | 12.1 | 12.0 | 10.4 | 11.0 | 11.4 | 11.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 107 | Magister's Robes (16688) | 10.5 |  |  | 1.3 | 11.9 | 11.8 | 11.9 | 10.1 | 11.1 | 11.4 | 11.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Cadaverous Armor (14637) | 9.6 |  |  | 0.4 | 10.0 | 10.6 | 10.0 | 9.0 | 9.5 | 10.1 | 11.6 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 113 | Devout Robe (16690) | 10.2 |  |  | 1.3 | 11.5 | 11.4 | 11.5 | 9.8 | 10.6 | 11.0 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Dragonscale Breastplate (8367) | 9.4 |  |  |  | 9.4 | 9.4 | 9.4 | 7.6 | 8.0 | 7.4 | 7.9 | unvalued: unmodelled use |  |
| 240 | Twilight Cultist Robe (20407) | 1.3 |  |  |  | 1.3 | 1.3 | 1.3 | 1.0 | 1.1 | 1.0 | 1.1 | unvalued: set not in the sim |  |

## wrist (40 of 1496 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 12.1 |  |  |  | 12.1 | 23.5 | 12.1 | 9.9 | 11.6 | 12.2 | 13.0 | top |  |
| 2 | Nightwarden Bindings (278977) | 9.5 |  |  |  | 9.5 | 23.1 | 9.5 | 7.1 | 8.2 | 10.1 | 11.6 | top |  |
| 3 | Kindred Bands (278499) | 13.8 |  |  |  | 13.8 | 22.7 | 13.8 | 10.6 | 12.1 | 14.0 | 15.6 | top, current |  |
| 4 | Stillwind's Bindings (278502) | 8.6 |  |  |  | 8.6 | 17.6 | 8.6 | 6.5 | 7.4 | 8.9 | 10.1 | top |  |
| 5 | Dreamsap Wristguards (278542) | 6.9 |  |  |  | 6.9 | 16.2 | 6.9 | 5.9 | 6.3 | 6.4 | 6.6 | top |  |
| 6 | Slashclaw Bracers (13211) | 6.4 |  |  |  | 6.4 | 15.5 | 6.4 | 5.1 | 5.6 | 6.2 | 7.0 | top, guide |  |
| 7 | Astral Bindings (278300) | 12.6 |  |  |  | 12.6 | 14.8 | 12.6 | 11.5 | 10.7 | 13.2 | 15.4 | top |  |
| 8 | Blackmist Armguards (12966) | 5.7 |  |  |  | 5.7 | 15.2 | 5.7 | 5.0 | 5.0 | 4.9 | 5.0 | top |  |
| 9 | Time-Forgotten Bindings (287041) | 5.7 |  |  |  | 5.7 | 15.0 | 5.7 | 4.8 | 4.7 | 4.9 | 5.0 | top |  |
| 10 | Moonwake Bands (278210) | 5.4 |  |  |  | 5.4 | 15.0 | 5.4 | 4.9 | 4.9 | 5.1 | 5.2 | top |  |
| 11 | Bracers of Unending Watch (278978) | 12.9 |  |  |  | 12.9 | 14.4 | 12.9 | 11.0 | 12.4 | 12.0 | 12.0 | top |  |
| 12 | Bracers of Elsewhere (278943) | 11.2 |  |  |  | 11.2 | 13.6 | 11.2 | 10.1 | 10.2 | 10.8 | 11.1 | top |  |
| 13 | Vambraces of Echoing Stone (279494) | 12.8 |  |  |  | 12.8 | 13.5 | 12.8 | 11.4 | 12.0 | 11.9 | 12.1 | top |  |
| 14 | Sky-Shorn Bracers (278473) | 11.3 |  |  |  | 11.3 | 10.9 | 11.3 | 8.6 | 10.0 | 11.4 | 12.8 | top |  |
| 15 | Black Court Bindings (279047) | 3.4 |  |  |  | 3.4 | 12.7 | 3.4 | 2.8 | 2.7 | 3.0 | 2.9 | top |  |
| 16 | Forest Stalker's Bracers (19587) | 10.4 |  |  |  | 10.4 | 10.4 | 10.4 | 8.1 | 9.3 | 11.1 | 12.7 | top |  |
| 17 | Bracers of Natural Order (278458) | 11.5 |  |  |  | 11.5 | 12.1 | 11.5 | 10.0 | 10.3 | 10.7 | 10.8 | top |  |
| 18 | Snowdrift Bindings (278321) | 11.7 |  |  |  | 11.7 | 11.9 | 11.7 | 9.8 | 10.7 | 10.8 | 10.9 | top |  |
| 19 | Bindings of The Five Thunders (227001) | 8.9 |  |  | 1.2 | 10.1 | 11.4 | 10.1 | 9.0 | 9.3 | 9.7 | 9.9 | top |  |
| 20 | Beaststalker's Bindings (16681) | 8.7 |  |  | 1.1 | 9.8 | 9.6 | 9.8 | 7.8 | 8.7 | 10.1 | 11.3 | top, guide: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Bands of the Abyss (278435) | 9.4 |  |  |  | 9.4 | 9.3 | 9.4 | 7.2 | 8.3 | 9.9 | 11.3 | top |  |
| 22 | Bracers of the Unmade King (280208) | 9.7 |  |  |  | 9.7 | 11.3 | 9.7 | 8.7 | 8.9 | 9.6 | 9.6 | top |  |
| 23 | Forest Stalker's Bracers (19589) | 9.1 |  |  |  | 9.1 | 9.1 | 9.1 | 7.1 | 8.2 | 9.8 | 11.2 | top |  |
| 24 | Bands of The Five Thunders (227017) | 9.2 |  |  | 1.2 | 10.5 | 10.8 | 10.5 | 9.2 | 9.5 | 9.7 | 9.8 | top |  |
| 25 | Tranquil Wristguards (279256) | 10.3 |  |  |  | 10.3 | 10.7 | 10.3 | 8.8 | 9.1 | 9.5 | 9.5 | top, guide |  |
| 26 | Bindings of Elements (16671) | 6.4 |  |  | 1.3 | 7.8 | 10.5 | 7.8 | 6.8 | 7.1 | 7.1 | 7.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Stormroot Bindings (278213) | 9.8 |  |  |  | 9.8 | 10.2 | 9.8 | 8.6 | 8.8 | 9.0 | 9.2 | top |  |
| 28 | Shadowcraft Bracers (16710) | 7.2 |  |  | 1.1 | 8.4 | 8.1 | 8.4 | 6.5 | 7.4 | 8.9 | 10.1 | top, unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Blackmaw Bindings (287030) | 8.2 |  |  |  | 8.2 | 8.1 | 8.2 | 6.4 | 7.5 | 8.5 | 9.9 | top |  |
| 30 | Satyrhide Armbands (270125) | 8.2 |  |  |  | 8.2 | 7.9 | 8.2 | 6.1 | 7.4 | 8.5 | 9.8 | top |  |
| 31 | Magistrate's Cuffs (18726) | 6.3 |  |  |  | 6.3 | 6.2 | 6.3 | 5.9 | 5.2 | 7.1 | 9.8 | top |  |
| 34 | Windtalker's Wristguards (19582) | 8.9 |  |  |  | 8.9 | 9.3 | 8.9 | 7.7 | 8.1 | 8.1 | 8.4 | top |  |
| 37 | Spiritbound Wristguards (278257) | 8.8 |  |  |  | 8.8 | 8.9 | 8.8 | 7.5 | 7.9 | 8.0 | 8.3 | top |  |
| 38 | Rubicund Armguards (11679) | 8.5 |  |  |  | 8.5 | 8.4 | 8.5 | 6.7 | 7.2 | 8.2 | 8.8 | guide |  |
| 39 | Rootsilk Cuffs (279511) | 8.7 |  |  |  | 8.7 | 8.8 | 8.7 | 7.3 | 7.6 | 7.9 | 8.0 | top |  |
| 45 | Bracers of The Five Thunders (227009) | 7.3 |  |  | 1.2 | 8.5 | 8.5 | 8.5 | 7.4 | 7.8 | 7.8 | 8.1 | top |  |
| 69 | Magister's Bindings (16683) | 5.2 |  |  | 1.3 | 6.6 | 7.2 | 6.6 | 5.8 | 6.2 | 6.5 | 6.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 71 | Dreadmist Bracers (16703) | 5.7 |  |  | 1.3 | 7.1 | 7.1 | 7.1 | 6.1 | 6.4 | 6.7 | 6.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Wildheart Bracers (16714) | 5.0 |  |  | 2.0 | 7.0 | 7.0 | 7.0 | 6.1 | 6.7 | 6.8 | 6.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Devout Bracers (16697) | 4.4 |  |  | 1.3 | 5.8 | 5.7 | 5.8 | 5.1 | 5.4 | 5.5 | 5.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (48 of 1768 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 12.6 |  |  |  | 12.6 | 31.5 | 12.6 | 10.9 | 12.0 | 11.9 | 11.8 | top |  |
| 2 | Storm Gauntlets (12632) | 7.7 | 13.6 |  |  | 21.3 | 31.0 | 21.3 | 20.4 | 20.3 | 20.4 | 20.6 | top |  |
| 3 | Legionmaster's Handgrips (278988) | 15.3 |  |  |  | 15.3 | 28.8 | 15.3 | 13.9 | 14.3 | 14.4 | 14.7 | top |  |
| 4 | Talons of the Iron Raven (279503) | 21.9 |  |  |  | 21.9 | 26.5 | 21.9 | 19.2 | 19.0 | 23.2 | 26.7 | top, current |  |
| 5 | Gloves of Bitter Service (278464) | 14.4 |  |  |  | 14.4 | 26.7 | 14.4 | 13.5 | 12.5 | 15.7 | 19.7 | top |  |
| 6 | Thunderwake Handguards (278510) | 13.1 |  |  |  | 13.1 | 26.5 | 13.1 | 11.2 | 11.4 | 11.8 | 11.9 | top |  |
| 7 | Spiritcaller Grips (280952) | 14.6 |  |  | 1.3 | 16.0 | 25.9 | 16.0 | 14.0 | 14.4 | 14.7 | 15.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Voone's Vice Grips (13963) | 9.7 |  |  |  | 9.7 | 23.6 | 9.7 | 7.7 | 8.2 | 9.2 | 10.0 | top, guide |  |
| 9 | Spiritcaller Gloves (280958) | 13.4 |  |  | 0.5 | 13.9 | 23.3 | 13.9 | 11.9 | 12.3 | 12.6 | 13.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Spiritcaller Grips (273933) | 12.6 |  |  | 1.3 | 13.9 | 22.8 | 13.9 | 12.2 | 12.6 | 12.9 | 13.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Skyfury Gauntlets (20133) | 11.8 |  |  |  | 11.8 | 21.7 | 11.8 | 10.5 | 10.9 | 10.7 | 10.9 | top |  |
| 12 | Gauntlets of The Five Thunders (227006) | 10.9 |  |  | 1.2 | 12.1 | 21.5 | 12.1 | 10.4 | 10.9 | 11.1 | 11.4 | top |  |
| 13 | Mooncrusher Handguards (278924) | 17.7 |  |  |  | 17.7 | 20.5 | 17.7 | 16.0 | 15.1 | 18.2 | 21.3 | top |  |
| 14 | Longwatch Handguards (278205) | 17.6 |  |  |  | 17.6 | 17.3 | 17.6 | 13.6 | 16.5 | 18.3 | 20.8 | top |  |
| 15 | Spiritcaller Gloves (276539) | 11.6 |  |  | 0.5 | 12.1 | 20.6 | 12.1 | 10.4 | 10.8 | 11.0 | 11.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Starbreaker Gauntlets (278496) | 18.8 |  |  |  | 18.8 | 19.9 | 18.8 | 16.6 | 17.7 | 17.6 | 17.9 | top |  |
| 17 | Felclaw Gauntlets (278655) | 17.2 |  |  |  | 17.2 | 16.8 | 17.2 | 13.2 | 15.1 | 17.2 | 19.2 | top |  |
| 18 | Mourning Handguards (279257) | 17.2 |  |  |  | 17.2 | 16.8 | 17.2 | 13.3 | 15.0 | 17.2 | 19.0 | top, guide |  |
| 19 | Gloves of Stolen Divinity (280209) | 16.3 |  |  |  | 16.3 | 16.6 | 16.3 | 13.2 | 15.1 | 17.0 | 18.7 | top |  |
| 20 | Godhunter Grips (278390) | 13.8 |  |  |  | 13.8 | 18.6 | 13.8 | 11.0 | 12.2 | 14.2 | 15.7 | top |  |
| 21 | Quickdraw Gloves (18377) | 11.3 |  |  |  | 11.3 | 10.9 | 11.3 | 9.9 | 10.5 | 13.6 | 18.4 | top |  |
| 22 | Raider Gloves (272099) | 15.0 |  |  |  | 15.0 | 14.9 | 15.0 | 11.6 | 13.3 | 15.9 | 18.1 | top |  |
| 23 | Gauntlets of Accuracy (18349) | 8.4 |  |  |  | 8.4 | 17.3 | 8.4 | 6.4 | 7.6 | 8.5 | 10.2 | top |  |
| 24 | Mirewoven Mitts (278413) | 6.3 |  |  |  | 6.3 | 17.2 | 6.3 | 5.2 | 5.6 | 5.8 | 6.0 | top |  |
| 25 | Gauntlets of Elements (16672) | 7.5 |  |  | 1.3 | 8.9 | 17.1 | 8.9 | 7.7 | 8.2 | 8.0 | 8.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Dreadmist Wraps (16705) | 5.8 |  |  | 1.3 | 7.2 | 16.3 | 7.2 | 6.2 | 6.5 | 6.7 | 6.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Gauntlets of Deftness (22410) | 14.1 |  |  |  | 14.1 | 13.7 | 14.1 | 10.8 | 12.3 | 14.1 | 15.9 | top, guide |  |
| 30 | Raider Handguards (272101) | 15.5 |  |  |  | 15.5 | 15.7 | 15.5 | 13.0 | 13.6 | 13.9 | 14.2 | top |  |
| 32 | Raider Gloves (272100) | 12.8 |  |  |  | 12.8 | 12.7 | 12.8 | 9.8 | 11.3 | 13.5 | 15.4 | top |  |
| 33 | Soulwake Gauntlets (278438) | 14.9 |  |  |  | 14.9 | 15.3 | 14.9 | 12.9 | 13.7 | 13.6 | 13.9 | top |  |
| 34 | Fists of The Five Thunders (227022) | 13.3 |  |  | 1.2 | 14.6 | 15.2 | 14.6 | 12.9 | 13.7 | 13.6 | 13.8 | top |  |
| 35 | Grips of Tortured Worlds (278923) | 14.6 |  |  |  | 14.6 | 15.2 | 14.6 | 12.5 | 13.8 | 14.0 | 13.7 | top |  |
| 36 | Desertstalkers's Gauntlets (20713) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | 10.7 | 12.0 | 13.7 | 15.0 | top |  |
| 37 | Stormshroud Gloves (21278) | 4.8 |  |  | 0.7 | 5.5 | 15.0 | 5.5 | 5.0 | 5.5 | 5.2 | 5.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 39 | Gloves of Unbound Thought (279485) | 14.2 |  |  |  | 14.2 | 14.8 | 14.2 | 12.4 | 13.4 | 13.6 | 13.6 | top |  |
| 40 | Spiritcaller Gauntlets (280949) | 14.3 |  |  | 0.4 | 14.6 | 14.7 | 14.6 | 12.2 | 12.9 | 13.3 | 13.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 41 | Beaststalker's Gloves (16676) | 12.1 |  |  | 1.1 | 13.2 | 12.8 | 13.2 | 10.5 | 11.8 | 13.1 | 14.5 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Bloodmail Gauntlets (14615) | 12.4 |  |  | 1.6 | 14.0 | 14.5 | 14.0 | 12.4 | 13.2 | 13.1 | 13.3 | top |  |
| 45 | Plaguebat Fur Gloves (18744) | 10.8 |  |  |  | 10.8 | 10.6 | 10.8 | 8.9 | 9.6 | 11.3 | 14.1 | top |  |
| 46 | Savage Gladiator Grips (11730) | 12.3 |  |  | 1.4 | 13.6 | 13.6 | 13.6 | 11.2 | 12.1 | 13.2 | 14.0 | set partner |  |
| 52 | Spiritcaller Gauntlets (273937) | 12.3 |  |  | 0.4 | 12.7 | 12.7 | 12.7 | 10.6 | 11.2 | 11.6 | 11.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 54 | Shadowcraft Gloves (16712) | 9.7 |  |  | 1.1 | 10.8 | 10.8 | 10.8 | 8.8 | 9.8 | 11.1 | 12.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Scalegut Clenchers (275616) | 11.3 |  |  |  | 11.3 | 11.2 | 11.3 | 8.9 | 9.5 | 10.8 | 11.7 | guide |  |
| 71 | Grasp of The Five Thunders (227014) | 9.5 |  |  | 1.2 | 10.7 | 10.7 | 10.7 | 9.3 | 9.8 | 9.8 | 10.2 | set partner |  |
| 124 | Cadaverous Gloves (14640) | 7.2 |  |  | 0.4 | 7.6 | 8.1 | 7.6 | 6.7 | 6.8 | 6.9 | 6.9 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 129 | Magister's Gloves (16684) | 6.6 |  |  | 1.3 | 7.9 | 7.8 | 7.9 | 6.9 | 7.4 | 7.6 | 7.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | Devout Gloves (16692) | 5.6 |  |  | 1.3 | 7.0 | 6.9 | 7.0 | 6.1 | 6.5 | 6.6 | 6.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Wildheart Gloves (16717) | 4.4 |  |  | 2.0 | 6.4 | 6.2 | 6.4 | 5.7 | 6.2 | 6.0 | 6.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (44 of 1613 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Cord of Ancient Burden (278497) | 16.9 |  |  |  | 16.9 | 16.4 | 16.9 | 14.3 | 15.0 | 20.2 | 27.0 | top |  |
| 2 | Lover's Guile (278965) | 13.5 |  |  |  | 13.5 | 24.7 | 13.5 | 10.6 | 11.9 | 14.1 | 15.7 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 15.7 |  |  |  | 15.7 | 23.9 | 15.7 | 13.6 | 14.0 | 14.5 | 14.6 | top |  |
| 4 | Waistband of Ala'ro (278320) | 13.8 |  |  |  | 13.8 | 23.4 | 13.8 | 11.8 | 12.1 | 12.6 | 12.6 | top |  |
| 5 | Wildkeeper's Cord (278204) | 9.7 |  |  |  | 9.7 | 23.4 | 9.7 | 8.1 | 8.4 | 9.0 | 9.2 | top |  |
| 6 | Moonsplitter Cord (278308) | 14.3 |  |  |  | 14.3 | 23.2 | 14.3 | 11.0 | 13.6 | 15.4 | 17.4 | top |  |
| 7 | Darklash Girdle (278951) | 20.0 |  |  |  | 20.0 | 19.8 | 20.0 | 15.8 | 18.2 | 20.1 | 22.0 | top, current |  |
| 8 | Girdle of The Five Thunders (227018) | 10.6 |  |  | 1.2 | 11.8 | 21.5 | 11.8 | 10.3 | 10.7 | 10.9 | 11.0 | top |  |
| 9 | Belt of Endless Marches (278256) | 16.8 |  |  |  | 16.8 | 16.1 | 16.8 | 12.7 | 15.0 | 17.4 | 19.9 | top |  |
| 10 | Winterhide Cinch (278616) | 16.5 |  |  |  | 16.5 | 19.1 | 16.5 | 14.3 | 15.1 | 15.9 | 15.8 | top |  |
| 11 | Webwoven Sash (278659) | 9.4 |  |  |  | 9.4 | 18.9 | 9.4 | 8.0 | 8.4 | 8.9 | 8.8 | top |  |
| 12 | Blackmaw Chain Belt (280067) | 12.3 |  |  |  | 12.3 | 11.7 | 12.3 | 9.8 | 11.6 | 14.3 | 18.5 | top, guide |  |
| 13 | Marksman's Girdle (22232) | 9.7 |  |  |  | 9.7 | 18.4 | 9.7 | 7.1 | 8.6 | 10.3 | 12.3 | top |  |
| 14 | Starcaller Cord (279489) | 15.4 |  |  |  | 15.4 | 17.1 | 15.4 | 13.5 | 13.8 | 14.5 | 14.7 | top |  |
| 15 | Girdle of Soothing Winds (278295) | 16.4 |  |  |  | 16.4 | 16.8 | 16.4 | 14.0 | 15.1 | 15.2 | 15.3 | top |  |
| 16 | Vosh'gajin's Strand (13962) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | 8.3 | 9.0 | 11.2 | 16.4 | top |  |
| 17 | Ban'thok Sash (11662) | 6.5 |  |  |  | 6.5 | 16.0 | 6.5 | 5.6 | 5.8 | 6.2 | 6.1 | top |  |
| 18 | Belt of Faded Steps (278416) | 15.2 |  |  |  | 15.2 | 15.8 | 15.2 | 13.1 | 14.1 | 14.2 | 14.3 | top |  |
| 19 | Grovemender's Cinch (278392) | 15.3 |  |  |  | 15.3 | 15.7 | 15.3 | 13.1 | 14.2 | 14.2 | 14.4 | top |  |
| 20 | Clutch of Andros (13956) | 6.6 |  |  |  | 6.6 | 15.7 | 6.6 | 5.3 | 5.9 | 6.2 | 6.2 | top |  |
| 21 | Bloodmail Belt (14614) | 12.7 |  |  | 1.6 | 14.4 | 14.5 | 14.4 | 11.9 | 13.0 | 14.2 | 15.3 | top |  |
| 22 | Veilpiercer Girdle (280070) | 9.2 |  |  |  | 9.2 | 8.8 | 9.2 | 8.3 | 8.0 | 10.9 | 15.2 | top |  |
| 23 | Cord of The Five Thunders (227008) | 12.9 |  |  | 1.2 | 14.2 | 14.6 | 14.2 | 12.4 | 13.3 | 13.2 | 13.4 | top |  |
| 24 | Warpwood Binding (18393) | 13.3 |  |  |  | 13.3 | 13.4 | 13.3 | 10.8 | 12.3 | 13.2 | 14.4 | top, guide |  |
| 25 | Sash of the Grand Hunt (22207) | 12.0 |  |  |  | 12.0 | 11.8 | 12.0 | 9.3 | 10.4 | 12.0 | 13.2 | top |  |
| 26 | Stormseeker's Girdle (272399) | 12.8 |  |  |  | 12.8 | 12.9 | 12.8 | 10.7 | 11.5 | 11.8 | 11.9 | top |  |
| 27 | Windseeker's Belt (272410) | 11.7 |  |  |  | 11.7 | 12.8 | 11.7 | 10.6 | 10.6 | 10.9 | 11.0 | top |  |
| 28 | Defiler's Mail Girdle (20195) | 11.8 |  |  | 0.8 | 12.6 | 12.7 | 12.6 | 10.7 | 11.8 | 11.7 | 11.8 | top |  |
| 29 | Belt of the Trickster (22325) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | 7.5 | 8.9 | 11.0 | 12.7 | top |  |
| 30 | Beaststalker's Belt (16680) | 10.5 |  |  | 1.1 | 11.7 | 11.5 | 11.7 | 9.6 | 10.7 | 11.5 | 12.7 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Frostwolf Mail Belt (19088) | 11.8 |  |  |  | 11.8 | 11.5 | 11.8 | 9.2 | 10.3 | 11.6 | 12.6 | guide |  |
| 33 | Sash of The Five Thunders (227010) | 11.3 |  |  | 1.2 | 12.5 | 12.6 | 12.5 | 10.8 | 11.5 | 11.5 | 11.8 | top |  |
| 34 | Belt of the Archmage (18405) | 12.0 |  |  |  | 12.0 | 12.5 | 12.0 | 10.6 | 11.5 | 11.6 | 11.5 | top |  |
| 35 | Defiler's Chain Girdle (20150) | 10.9 |  |  | 0.8 | 11.7 | 12.4 | 11.7 | 10.5 | 11.0 | 10.8 | 10.9 | set partner |  |
| 36 | Scalegut Belt (275617) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | 8.9 | 9.6 | 11.2 | 12.3 | guide |  |
| 37 | Shadowcraft Belt (16713) | 9.5 |  |  | 1.1 | 10.6 | 10.6 | 10.6 | 8.7 | 9.6 | 11.0 | 12.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Cord of Elements (16673) | 9.9 |  |  | 1.3 | 11.2 | 12.0 | 11.2 | 9.7 | 10.4 | 10.6 | 11.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Defiler's Lizardhide Girdle (20171) | 10.3 |  |  | 0.5 | 10.9 | 11.0 | 10.9 | 9.3 | 10.3 | 10.2 | 10.3 | set partner |  |
| 56 | Defiler's Leather Girdle (20190) | 9.4 |  |  | 0.8 | 10.2 | 10.9 | 10.2 | 9.2 | 9.8 | 9.5 | 9.6 | set partner |  |
| 73 | Cadaverous Belt (14636) | 7.6 |  |  | 0.4 | 7.9 | 8.3 | 7.9 | 7.2 | 7.5 | 8.3 | 9.7 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 76 | Wildheart Belt (16716) | 7.5 |  |  | 2.0 | 9.5 | 9.4 | 9.5 | 8.2 | 8.8 | 9.0 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 82 | Dreadmist Belt (16702) | 7.5 |  |  | 1.3 | 8.8 | 9.3 | 8.8 | 7.8 | 8.2 | 8.6 | 8.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Magister's Belt (16685) | 7.4 |  |  | 1.3 | 8.7 | 9.1 | 8.7 | 7.5 | 8.2 | 8.5 | 8.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Devout Belt (16696) | 6.1 |  |  | 1.3 | 7.5 | 7.3 | 7.5 | 6.3 | 7.1 | 7.2 | 7.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 2005 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Chain Leggings (22673) | 22.8 |  |  |  | 22.8 | 31.8 | 22.8 | 17.8 | 20.5 | 23.3 | 26.4 | top |  |
| 2 | Prestor's Stride (278553) | 21.3 |  |  |  | 21.3 | 30.1 | 21.3 | 16.4 | 18.5 | 21.1 | 23.4 | top |  |
| 3 | Dreadspun Legwraps (278934) | 15.3 |  |  |  | 15.3 | 29.9 | 15.3 | 13.5 | 14.4 | 14.0 | 14.2 | top |  |
| 4 | Greatbear Legguards (278958) | 22.9 |  |  |  | 22.9 | 25.3 | 22.9 | 20.0 | 19.8 | 24.7 | 29.6 | top |  |
| 5 | Overgrowth Leggings (279516) | 19.2 |  |  |  | 19.2 | 28.9 | 19.2 | 16.3 | 16.8 | 17.4 | 17.6 | top |  |
| 6 | Wildweave Pants (278389) | 13.6 |  |  |  | 13.6 | 28.9 | 13.6 | 11.7 | 12.2 | 12.9 | 12.8 | top |  |
| 7 | Leggings of the White Summit (278319) | 15.5 |  |  |  | 15.5 | 28.6 | 15.5 | 13.7 | 14.0 | 14.4 | 14.3 | top |  |
| 8 | Dusksong Dungarees (278294) | 25.7 |  |  |  | 25.7 | 28.1 | 25.7 | 20.9 | 23.2 | 25.6 | 28.0 | top, current |  |
| 9 | Nightsaber Leggings (279488) | 18.0 |  |  |  | 18.0 | 27.0 | 18.0 | 13.9 | 15.4 | 18.4 | 20.5 | top |  |
| 10 | Leggings of Borrowed Flesh (278436) | 22.5 |  |  |  | 22.5 | 22.0 | 22.5 | 17.4 | 20.9 | 23.1 | 26.2 | top |  |
| 11 | Kilt of The Five Thunders (227005) | 14.4 |  |  | 1.2 | 15.6 | 25.1 | 15.6 | 13.5 | 14.1 | 14.2 | 14.7 | top |  |
| 12 | Spiritcaller Leggings (280954) | 22.4 |  |  | 1.3 | 23.7 | 24.7 | 23.7 | 20.7 | 21.8 | 22.0 | 22.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Leggings of Forgotten Duty (278248) | 17.3 |  |  |  | 17.3 | 18.8 | 17.3 | 16.4 | 15.1 | 19.1 | 24.6 | top |  |
| 14 | Legguards of the Chromatic Defier (12903) | 21.7 |  |  |  | 21.7 | 21.4 | 21.7 | 16.7 | 19.2 | 21.8 | 24.6 | top, guide |  |
| 15 | Moonscribe Trousers (278520) | 15.0 |  |  |  | 15.0 | 24.5 | 15.0 | 12.7 | 13.6 | 14.3 | 14.3 | top |  |
| 16 | Outrider's Leather Pants (22740) | 21.3 |  |  |  | 21.3 | 21.3 | 21.3 | 16.9 | 19.0 | 21.7 | 23.8 | top |  |
| 17 | Leggings of Ancient Council (278443) | 22.3 |  |  |  | 22.3 | 23.3 | 22.3 | 19.5 | 20.6 | 20.6 | 20.8 | top |  |
| 18 | Warstrife Leggings (11821) | 13.4 |  |  |  | 13.4 | 13.1 | 13.4 | 12.1 | 12.5 | 16.2 | 22.3 | top |  |
| 19 | Plaguehound Leggings (18736) | 13.4 |  |  |  | 13.4 | 22.2 | 13.4 | 9.9 | 11.8 | 14.5 | 17.0 | top |  |
| 20 | Spiritcaller Kilt (280960) | 20.7 |  |  | 0.5 | 21.1 | 21.7 | 21.1 | 18.1 | 18.7 | 19.3 | 19.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Outrider's Lizardhide Pants (22741) | 21.2 |  |  |  | 21.2 | 21.7 | 21.2 | 17.7 | 19.2 | 20.6 | 21.6 | top |  |
| 22 | Spiritcaller Leggings (273932) | 19.4 |  |  | 1.3 | 20.8 | 21.7 | 20.8 | 18.2 | 19.1 | 19.3 | 19.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 23 | Spiritcaller Pants (280947) | 20.9 |  |  | 0.4 | 21.3 | 21.5 | 21.3 | 18.1 | 19.3 | 19.4 | 19.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 24 | Beaststalker's Pants (16678) | 17.2 |  |  | 1.1 | 18.3 | 17.8 | 18.3 | 14.4 | 16.6 | 18.7 | 21.3 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Legguards of Bitter Cold (278611) | 19.9 |  |  |  | 19.9 | 20.8 | 19.9 | 17.2 | 18.3 | 18.4 | 18.6 | top |  |
| 26 | Outrider's Mail Leggings (22676) | 20.7 |  |  |  | 20.7 | 20.7 | 20.7 | 17.3 | 18.7 | 19.1 | 19.5 | top |  |
| 27 | Kilt of Eternal Devotion (278967) | 20.4 |  |  |  | 20.4 | 20.7 | 20.4 | 17.4 | 18.8 | 18.8 | 19.3 | top |  |
| 28 | Kaldorei Resistance Leggings (278511) | 20.2 |  |  |  | 20.2 | 20.6 | 20.2 | 16.6 | 17.8 | 19.2 | 20.2 | top |  |
| 29 | Leggings of Destruction (18524) | 19.7 |  |  |  | 19.7 | 19.7 | 19.7 | 16.0 | 17.7 | 19.0 | 20.2 | top, guide |  |
| 30 | Spearfisher's Waders (287031) | 14.4 |  |  |  | 14.4 | 13.6 | 14.4 | 11.3 | 13.8 | 16.0 | 20.1 | top |  |
| 31 | Tristam Legguards (12964) | 13.7 |  |  |  | 13.7 | 13.7 | 13.7 | 12.2 | 13.3 | 15.1 | 19.5 | guide |  |
| 32 | Bloodmail Legguards (14612) | 17.3 |  |  | 1.6 | 18.9 | 19.0 | 18.9 | 15.6 | 16.9 | 18.3 | 19.4 | top |  |
| 34 | Savage Gladiator Leggings (11728) | 16.3 |  |  | 1.4 | 17.6 | 17.8 | 17.6 | 14.4 | 15.5 | 17.3 | 18.9 | set partner |  |
| 35 | Legplates of The Five Thunders (227020) | 16.9 |  |  | 1.2 | 18.1 | 18.7 | 18.1 | 15.6 | 16.3 | 16.7 | 16.9 | set partner |  |
| 36 | Spiritcaller Pants (273936) | 18.1 |  |  | 0.4 | 18.5 | 18.7 | 18.5 | 15.8 | 16.9 | 16.9 | 17.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 38 | Spiritcaller Kilt (276538) | 17.6 |  |  | 0.5 | 18.1 | 18.6 | 18.1 | 15.6 | 16.0 | 16.5 | 16.8 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 43 | Magister's Leggings (16687) | 8.2 |  |  | 1.3 | 9.6 | 17.8 | 9.6 | 8.3 | 8.9 | 9.1 | 9.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Shadowcraft Pants (16709) | 13.4 |  |  | 1.1 | 14.5 | 14.1 | 14.5 | 11.3 | 12.9 | 15.2 | 17.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Defias Enforcer's Legguards (276746) | 8.2 |  |  |  | 8.2 | 17.1 | 8.2 | 5.9 | 7.3 | 8.9 | 10.7 | unvalued: set not in the sim |  |
| 61 | Leggings of The Five Thunders (227012) | 13.8 |  |  | 1.2 | 15.0 | 15.0 | 15.0 | 12.8 | 13.4 | 13.5 | 14.1 | set partner |  |
| 64 | Kilt of Elements (16668) | 12.7 |  |  | 1.3 | 14.1 | 14.9 | 14.1 | 12.3 | 13.0 | 13.0 | 13.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Stormshroud Pants (15057) | 9.5 |  |  | 0.7 | 10.2 | 10.3 | 10.2 | 9.5 | 11.3 | 11.6 | 14.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 79 | Wildheart Kilt (16719) | 11.4 |  |  | 2.0 | 13.4 | 13.7 | 13.4 | 11.8 | 12.3 | 12.6 | 12.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Cadaverous Leggings (14638) | 10.6 |  |  | 0.4 | 11.0 | 11.5 | 11.0 | 9.8 | 10.1 | 11.0 | 12.4 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 133 | The Postmaster's Trousers (13389) | 9.9 |  |  | 1.1 | 10.9 | 10.9 | 10.9 | 9.5 | 10.1 | 10.4 | 10.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 137 | Dreadmist Leggings (16699) | 9.4 |  |  | 1.3 | 10.8 | 10.8 | 10.8 | 9.5 | 9.9 | 10.2 | 10.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Devout Skirt (16694) | 8.4 |  |  | 1.3 | 9.8 | 9.6 | 9.8 | 8.5 | 9.1 | 9.3 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (49 of 1679 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 11.5 |  |  |  | 11.5 | 29.2 | 11.5 | 9.8 | 10.2 | 10.6 | 10.8 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 17.7 |  |  |  | 17.7 | 28.3 | 17.7 | 13.5 | 15.6 | 17.7 | 19.7 | top, current |  |
| 3 | Ashleaf Treads (278409) | 12.5 |  |  |  | 12.5 | 23.9 | 12.5 | 11.5 | 10.7 | 13.1 | 16.2 | top |  |
| 4 | Bloodmail Boots (14616) | 11.8 |  |  | 1.6 | 13.5 | 22.8 | 13.5 | 11.2 | 12.1 | 12.9 | 13.8 | top |  |
| 5 | Pulsewalker Boots (278919) | 17.6 |  |  |  | 17.6 | 17.5 | 17.6 | 13.9 | 15.9 | 17.8 | 19.9 | top |  |
| 6 | Windreaver Greaves (13967) | 10.7 |  |  |  | 10.7 | 19.5 | 10.7 | 8.0 | 9.5 | 11.0 | 12.9 | top |  |
| 7 | Stillwater Striders (278930) | 16.7 |  |  |  | 16.7 | 16.6 | 16.7 | 13.1 | 15.2 | 17.4 | 19.5 | top |  |
| 8 | Spiritcaller Treads (280953) | 17.1 |  |  | 1.3 | 18.4 | 19.4 | 18.4 | 16.4 | 17.3 | 17.2 | 17.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Greaves of Withering Despair (22240) | 9.3 |  |  |  | 9.3 | 18.7 | 9.3 | 7.8 | 8.1 | 8.3 | 8.5 | top |  |
| 10 | Grovewalker Treads (278211) | 9.5 |  |  |  | 9.5 | 18.7 | 9.5 | 7.3 | 8.7 | 10.3 | 12.1 | top |  |
| 11 | Ash Covered Boots (18716) | 10.6 |  |  |  | 10.6 | 10.0 | 10.6 | 8.9 | 10.2 | 13.3 | 18.3 | top |  |
| 12 | Foreststalker Treads (278480) | 15.9 |  |  |  | 15.9 | 15.9 | 15.9 | 12.7 | 14.4 | 16.3 | 17.9 | top |  |
| 13 | Boots of Hidden Tracks (278503) | 14.1 |  |  |  | 14.1 | 13.7 | 14.1 | 10.5 | 12.4 | 15.2 | 17.6 | top |  |
| 14 | Spiritcaller Treads (273935) | 15.1 |  |  | 1.3 | 16.5 | 17.3 | 16.5 | 14.6 | 15.5 | 15.4 | 15.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Kayser's Boots of Precision (22231) | 7.4 |  |  |  | 7.4 | 16.6 | 7.4 | 6.1 | 6.6 | 7.0 | 6.9 | top |  |
| 16 | Shriekstep Slippers (278463) | 4.7 |  |  |  | 4.7 | 16.5 | 4.7 | 3.7 | 4.4 | 4.4 | 4.6 | top |  |
| 17 | Spiritcaller Boots (280959) | 15.2 |  |  | 0.5 | 15.7 | 16.3 | 15.7 | 13.6 | 13.9 | 14.3 | 14.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Phasewalkers (278301) | 13.7 |  |  |  | 13.7 | 16.1 | 13.7 | 12.2 | 12.9 | 13.2 | 13.7 | top |  |
| 19 | Beaststalker's Boots (16675) | 12.8 |  |  | 1.1 | 13.9 | 13.6 | 13.9 | 10.8 | 12.3 | 14.2 | 16.0 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Drudge Boots (21532) | 14.5 |  |  |  | 14.5 | 14.6 | 14.5 | 11.6 | 12.5 | 14.5 | 15.9 | top |  |
| 21 | Defiler's Chain Greaves (20154) | 13.8 |  |  | 0.8 | 14.5 | 14.3 | 14.5 | 11.5 | 12.7 | 14.2 | 15.5 | top, guide |  |
| 22 | Defiler's Mail Greaves (20199) | 13.8 |  |  | 0.8 | 14.5 | 14.3 | 14.5 | 11.5 | 12.7 | 14.2 | 15.5 | top |  |
| 23 | Timmy's Galoshes (13402) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | 10.5 | 12.0 | 13.7 | 15.3 | top, guide |  |
| 24 | Wind Dancer Boots (13260) | 9.1 |  |  |  | 9.1 | 8.4 | 9.1 | 7.4 | 9.2 | 10.9 | 15.2 | top |  |
| 25 | Flickerstep Treads (278937) | 14.7 |  |  |  | 14.7 | 15.1 | 14.7 | 12.4 | 13.1 | 13.4 | 13.6 | top |  |
| 26 | Savage Gladiator Greaves (11731) | 12.5 |  |  | 1.4 | 13.9 | 14.0 | 13.9 | 11.3 | 12.3 | 13.8 | 15.1 | top, guide |  |
| 27 | Treads of The Five Thunders (227023) | 13.5 |  |  | 1.2 | 14.7 | 14.9 | 14.7 | 12.7 | 13.2 | 13.6 | 14.0 | top |  |
| 28 | Boots of Ferocity (22472) | 10.7 |  |  |  | 10.7 | 10.7 | 10.7 | 9.3 | 9.4 | 11.8 | 14.9 | top |  |
| 29 | Swiftdart Battleboots (13284) | 13.3 |  |  |  | 13.3 | 12.9 | 13.3 | 10.2 | 11.6 | 13.2 | 14.8 | top, guide |  |
| 30 | Slippers of The Five Thunders (227007) | 13.3 |  |  | 1.2 | 14.5 | 14.8 | 14.5 | 12.6 | 13.2 | 13.3 | 13.7 | top |  |
| 31 | Spiritcaller Boots (276541) | 13.3 |  |  | 0.5 | 13.8 | 14.3 | 13.8 | 12.0 | 12.2 | 12.6 | 12.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 32 | Snowrunners (278656) | 13.7 |  |  |  | 13.7 | 14.2 | 13.7 | 11.7 | 12.1 | 12.4 | 12.6 | top |  |
| 33 | Octoclaw Chain Boots (280017) | 13.7 |  |  |  | 13.7 | 13.5 | 13.7 | 10.8 | 11.9 | 13.2 | 14.1 | top |  |
| 34 | Spiritcaller Greaves (280945) | 13.6 |  |  | 0.4 | 14.0 | 14.1 | 14.0 | 11.9 | 12.4 | 12.6 | 13.0 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 35 | Shadowcraft Boots (16711) | 10.2 |  |  | 1.1 | 11.3 | 13.8 | 11.3 | 8.7 | 10.0 | 12.0 | 13.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Footpads of Secret Trysts (278966) | 12.9 |  |  |  | 12.9 | 13.3 | 12.9 | 11.5 | 12.3 | 12.2 | 12.5 | top |  |
| 44 | Defiler's Leather Boots (20186) | 11.3 |  |  | 0.8 | 12.0 | 12.1 | 12.0 | 9.8 | 10.4 | 11.8 | 12.7 | set partner |  |
| 50 | Defiler's Lizardhide Boots (20167) | 11.5 |  |  | 0.5 | 12.1 | 12.1 | 12.1 | 9.9 | 10.6 | 11.6 | 12.3 | set partner |  |
| 51 | Spiritcaller Greaves (273939) | 11.7 |  |  | 0.4 | 12.1 | 12.2 | 12.1 | 10.3 | 10.7 | 10.9 | 11.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 52 | Greaves of The Five Thunders (227015) | 10.9 |  |  | 1.2 | 12.2 | 11.9 | 12.2 | 10.3 | 11.0 | 11.0 | 11.7 | set partner |  |
| 66 | Boots of Elements (16670) | 8.9 |  |  | 1.3 | 10.3 | 10.3 | 10.3 | 8.8 | 9.6 | 10.0 | 11.3 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Cadaverous Walkers (14641) | 8.8 |  |  | 0.4 | 9.1 | 9.6 | 9.1 | 7.9 | 7.8 | 8.2 | 8.1 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 102 | The Postmaster's Treads (13391) | 8.4 |  |  | 1.1 | 9.5 | 9.5 | 9.5 | 8.2 | 8.6 | 9.0 | 9.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 115 | Dreadmist Sandals (16704) | 7.7 |  |  | 1.3 | 9.0 | 9.1 | 9.0 | 7.9 | 8.0 | 8.5 | 8.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 125 | Wildheart Boots (16715) | 6.8 |  |  | 2.0 | 8.8 | 8.7 | 8.8 | 7.7 | 8.1 | 8.2 | 8.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Magister's Boots (16682) | 6.7 |  |  | 1.3 | 8.1 | 8.0 | 8.1 | 7.1 | 7.6 | 7.7 | 8.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Defias Enforcer's Prowlers (287021) | 7.2 |  |  |  | 7.2 | 7.7 | 7.2 | 6.3 | 6.2 | 6.6 | 6.5 | unvalued: set not in the sim |  |
| 159 | Devout Sandals (16691) | 5.8 |  |  | 1.3 | 7.2 | 7.0 | 7.2 | 6.3 | 6.7 | 6.8 | 7.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 161 | Stormcloth Boots (10039) | 6.4 |  |  |  | 6.4 | 6.9 | 6.4 | 5.8 | 5.7 | 6.0 | 5.9 | unvalued: set not in the sim |  |

## finger (45 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 6.4 |  |  |  | 6.4 | 21.3 | 6.4 | 5.0 | 6.0 | 7.3 | 8.4 | top |  |
| 2 | Gloomrunner's Ring (278426) | 6.9 |  |  |  | 6.9 | 20.6 | 6.9 | 5.2 | 5.9 | 7.4 | 8.2 | top |  |
| 3 | Signet of Darkhallow (278981) | 7.2 |  |  |  | 7.2 | 19.8 | 7.2 | 6.5 | 6.7 | 7.3 | 7.3 | top |  |
| 4 | Band of the Bound Wyrm (278395) | 4.0 |  |  |  | 4.0 | 16.4 | 4.0 | 3.7 | 3.5 | 3.8 | 3.7 | top |  |
| 5 | Don Julio's Band (19325) | 6.2 |  |  |  | 6.2 | 16.0 | 6.2 | 5.7 | 6.0 | 6.0 | 5.9 | top |  |
| 6 | Warden's Signet of Ferocity (275981) | 5.7 |  |  |  | 5.7 | 15.5 | 5.7 | 5.1 | 5.0 | 5.4 | 5.2 | top |  |
| 7 | The Uncertain Circle (278945) | 13.0 |  |  |  | 13.0 | 14.7 | 13.0 | 10.1 | 11.1 | 13.9 | 15.3 | top, current |  |
| 8 | Warden's Signet of Vigilance (275984) | 11.0 |  |  |  | 11.0 | 13.1 | 11.0 | 10.1 | 9.1 | 12.2 | 15.1 | top, current |  |
| 9 | Cutthroat's Signet (272408) | 6.0 |  |  |  | 6.0 | 15.1 | 6.0 | 4.4 | 5.2 | 6.7 | 7.7 | top, guide |  |
| 10 | Ring of Last Light (278311) | 7.0 |  |  |  | 7.0 | 15.0 | 7.0 | 6.4 | 6.8 | 6.8 | 6.7 | top |  |
| 11 | Watcher's Signet of Ferocity (275976) | 5.0 |  |  |  | 5.0 | 14.7 | 5.0 | 4.4 | 4.3 | 4.7 | 4.5 | top |  |
| 12 | Watcher's Signet of Vigilance (275980) | 10.3 |  |  |  | 10.3 | 12.4 | 10.3 | 9.5 | 8.5 | 11.5 | 14.5 | top, guide |  |
| 13 | Tracker's Signet of Ferocity (275972) | 4.1 |  |  |  | 4.1 | 13.7 | 4.1 | 3.7 | 3.6 | 3.9 | 3.7 | top |  |
| 14 | Band of the Better Half (284716) | 10.5 |  |  |  | 10.5 | 13.7 | 10.5 | 9.3 | 9.1 | 10.4 | 10.2 | top |  |
| 15 | Ring of Violet Diamonds (278921) | 10.8 |  |  |  | 10.8 | 13.6 | 10.8 | 9.7 | 9.9 | 10.8 | 10.8 | top |  |
| 16 | Tracker's Signet of Vigilance (275975) | 9.6 |  |  |  | 9.6 | 11.7 | 9.6 | 8.9 | 8.0 | 10.7 | 13.2 | top, guide |  |
| 17 | Rune Band of Wizardry (22339) | 3.6 |  |  |  | 3.6 | 13.2 | 3.6 | 3.2 | 3.1 | 3.4 | 3.3 | top |  |
| 18 | Initiate's Signet of Ferocity (275968) | 3.6 |  |  |  | 3.6 | 13.2 | 3.6 | 3.2 | 3.1 | 3.4 | 3.3 | top |  |
| 19 | Ring of Root and Star (278506) | 10.6 |  |  |  | 10.6 | 13.2 | 10.6 | 9.5 | 8.9 | 11.1 | 12.4 | top |  |
| 20 | Channeler's Ring (272406) | 3.8 |  |  |  | 3.8 | 13.1 | 3.8 | 3.2 | 3.7 | 3.8 | 3.9 | top |  |
| 21 | Venomvessel Ring (280015) | 2.7 |  |  |  | 2.7 | 12.9 | 2.7 | 2.4 | 2.3 | 2.5 | 2.5 | top |  |
| 22 | Drakeclaw Band of Eluding (10795, suffix 1769) | 4.5 |  |  |  | 4.5 | 3.8 | 4.5 | 4.1 | 5.0 | 7.6 | 12.7 | top |  |
| 23 | Nordrassil's Ward (279518) | 8.4 |  |  |  | 8.4 | 8.5 | 8.4 | 8.0 | 7.2 | 9.4 | 12.5 | top |  |
| 26 | Initiate's Signet of Vigilance (275971) | 8.4 |  |  |  | 8.4 | 10.5 | 8.4 | 7.8 | 7.0 | 9.4 | 11.6 | top |  |
| 27 | Basaltus' Seal (278269) | 6.3 |  |  |  | 6.3 | 6.5 | 6.3 | 6.1 | 5.6 | 8.8 | 11.5 | top |  |
| 29 | Nighthunt Signet (278547) | 9.7 |  |  |  | 9.7 | 10.0 | 9.7 | 8.1 | 8.9 | 10.1 | 10.7 | top |  |
| 30 | Ring of Awareness (272409) | 5.5 |  |  |  | 5.5 | 5.5 | 5.5 | 5.6 | 4.8 | 7.1 | 10.6 | top |  |
| 31 | Prismatic Band of Eluding (12017, suffix 1772) | 3.8 |  |  |  | 3.8 | 3.3 | 3.8 | 3.1 | 4.4 | 6.3 | 9.8 | top |  |
| 32 | Jungle Ring of Eluding (12016, suffix 1771) | 3.5 |  |  |  | 3.5 | 3.0 | 3.5 | 2.9 | 4.2 | 5.9 | 9.4 | top |  |
| 33 | Warden's Signet of Brilliance (275982) | 8.6 |  |  |  | 8.6 | 9.3 | 8.6 | 7.9 | 8.2 | 8.3 | 8.1 | top |  |
| 34 | Band of the Steadfast Hero (22331) | 5.4 |  |  |  | 5.4 | 5.4 | 5.4 | 5.3 | 4.6 | 6.5 | 9.2 | top |  |
| 35 | Ezra's Seal of Authenticity (276396) | 5.3 |  |  |  | 5.3 | 5.4 | 5.3 | 5.1 | 5.1 | 6.7 | 9.1 | top |  |
| 36 | Purified Loop (278927) | 5.8 |  |  |  | 5.8 | 5.7 | 5.8 | 5.4 | 5.0 | 6.8 | 9.0 | top |  |
| 37 | Dark Iron Ring of Eluding (11945, suffix 1766) | 3.3 |  |  |  | 3.3 | 2.7 | 3.3 | 2.7 | 3.9 | 5.6 | 8.9 | top |  |
| 38 | Arctic Ring of Eluding (12014, suffix 1766) | 3.3 |  |  |  | 3.3 | 2.7 | 3.3 | 2.7 | 3.9 | 5.6 | 8.9 | top |  |
| 40 | Dragonslayer's Signet (18403) | 8.6 |  |  |  | 8.6 | 8.9 | 8.6 | 7.5 | 8.2 | 8.3 | 8.2 | top |  |
| 41 | Ring of Feral Hunger (279512) | 8.3 |  |  |  | 8.3 | 8.9 | 8.3 | 7.3 | 7.6 | 8.1 | 8.0 | top |  |
| 44 | Don Rodrigo's Band (21563) | 6.3 |  |  |  | 6.3 | 8.7 | 6.3 | 6.1 | 6.4 | 6.7 | 6.8 | top |  |
| 46 | Legionnaire's Band (19510) | 6.8 |  |  |  | 6.8 | 7.0 | 6.8 | 5.4 | 6.1 | 7.3 | 8.1 | top |  |
| 47 | Watcher's Signet of Brilliance (275977) | 7.4 |  |  |  | 7.4 | 8.1 | 7.4 | 6.9 | 7.2 | 7.2 | 7.1 | top |  |
| 55 | Myrmidon's Signet (2246) | 7.6 |  |  |  | 7.6 | 7.8 | 7.6 | 6.3 | 6.5 | 7.7 | 8.0 | top, guide |  |
| 58 | Loop of Lingering Echoes (278433) | 7.1 |  |  |  | 7.1 | 7.7 | 7.1 | 6.5 | 7.4 | 7.1 | 7.1 | top |  |
| 66 | Don Mauricio's Band of Domination (22433) | 6.9 |  |  |  | 6.9 | 7.4 | 6.9 | 6.3 | 6.6 | 6.7 | 6.5 | top |  |
| 88 | The Postmaster's Seal (13392) | 4.0 |  |  | 1.1 | 5.1 | 5.3 | 5.1 | 4.8 | 4.9 | 5.0 | 5.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 166 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (54 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Blood Talisman (18406) | 3.4 |  |  |  | 3.4 | 2.9 | 3.4 | 3.6 | 3.6 | 6.8 | 12.8 | top |  |
| 2 | Prism of Duality (278304) | 0.0 | 0.8 |  |  | 0.8 | 11.9 | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | top |  |
| 3 | Defender's Grip Stabilizer (272440) | 3.0 | 1.0 |  |  | 4.0 | 3.6 | 4.0 | 4.8 | 3.8 | 6.6 | 11.8 | top, guide |  |
| 4 | Frostwolf Insignia Rank 6 (17909) | 2.4 |  |  |  | 2.4 | 1.6 | 2.4 | 2.6 | 4.0 | 6.2 | 11.8 | top, guide: unmodelled use |  |
| 5 | Seed of Eternity (278208) | 4.6 |  |  |  | 4.6 | 4.4 | 4.6 | 4.8 | 3.9 | 6.4 | 10.3 | top | yes |
| 6 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 10.2 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Arena Grand Master (19024) | 1.2 | 4.0 |  |  | 5.2 | 4.8 | 5.2 | 5.3 | 6.0 | 7.1 | 9.9 | top |  |
| 8 | Smolderweb's Eye (13213) | 0.1 |  |  |  | 0.1 | 9.3 | 0.1 | 0.1 | 0.1 | 0.1 | 0.1 | top |  |
| 9 | The Lion Horn of Stormwind (14557) | 1.8 | 2.2 |  |  | 4.0 | 3.8 | 4.0 | 4.5 | 3.9 | 5.6 | 8.8 | top |  |
| 10 | Adaptive Combat Assistant (272437) | 5.2 | 1.0 |  |  | 6.2 | 8.6 | 6.2 | 5.5 | 5.3 | 6.2 | 6.1 | top, current | yes |
| 11 | Cannonball Runner (13382) | 0.0 | 3.1 |  |  | 3.1 | 7.7 | 3.1 | 3.1 | 3.1 | 3.1 | 3.1 | top |  |
| 12 | Mark of Tyranny (13966) | 1.2 | 1.7 |  |  | 2.9 | 2.5 | 2.9 | 3.0 | 3.8 | 4.8 | 7.6 | top, guide |  |
| 13 | Right Tusk of Umbrinoth (280573) | 5.2 |  |  |  | 5.2 | 7.6 | 5.2 | 4.5 | 4.3 | 5.2 | 5.1 | top |  |
| 14 | Rune of the Guard Captain (19120) | 0.9 |  |  |  | 0.9 | 7.5 | 0.9 | 0.9 | 0.9 | 0.9 | 0.9 | top |  |
| 15 | The Hanging Thread (278939) | 5.9 |  |  |  | 5.9 | 6.4 | 5.9 | 5.3 | 5.7 | 5.1 | 5.3 | top |  |
| 16 | Vigilance Charm (18370) | 1.4 | 4.5 |  |  | 5.9 | 6.2 | 5.9 | 5.8 | 5.9 | 5.9 | 5.9 | top, guide |  |
| 17 | Smotts' Compass (4130) | 1.2 |  |  |  | 1.2 | 0.8 | 1.2 | 1.3 | 2.0 | 3.1 | 5.9 | top |  |
| 18 | Frostwolf Insignia Rank 3 (17906) | 1.2 |  |  |  | 1.2 | 0.8 | 1.2 | 1.3 | 2.0 | 3.1 | 5.9 | top, unvalued: unmodelled use |  |
| 19 | Frostwolf Insignia Rank 4 (17907) | 1.2 |  |  |  | 1.2 | 0.8 | 1.2 | 1.3 | 2.0 | 3.1 | 5.9 | top, unvalued: unmodelled use |  |
| 20 | Frostwolf Insignia Rank 5 (17908) | 1.2 |  |  |  | 1.2 | 0.8 | 1.2 | 1.3 | 2.0 | 3.1 | 5.9 | top, unvalued: unmodelled use |  |
| 21 | Defiler's Talisman (20072) | 2.8 | 3.0 |  |  | 5.7 | 5.8 | 5.7 | 5.3 | 5.2 | 5.5 | 5.3 | top |  |
| 22 | Inverted Stopwatch (278975) | 4.2 |  |  |  | 4.2 | 5.6 | 4.2 | 3.6 | 4.9 | 4.2 | 4.1 | top |  |
| 23 | Fingerbreaker Stamp (276743) | 1.4 |  |  |  | 1.4 | 1.2 | 1.4 | 1.7 | 1.3 | 2.6 | 5.0 | top |  |
| 24 | Behemoth Bones (280065) | 2.2 | 2.3 |  |  | 4.5 | 4.9 | 4.5 | 4.5 | 4.5 | 4.5 | 4.5 | top |  |
| 25 | Blackhand's Breadth (13965) | 3.0 | 1.5 |  |  | 4.5 | 4.8 | 4.5 | 4.4 | 4.8 | 4.5 | 4.5 | top |  |
| 26 | Heart of Wyrmthalak (22321) | 0.0 | 4.7 |  |  | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | 4.7 | top |  |
| 27 | Defiler's Talisman (21115) | 2.3 | 2.3 |  |  | 4.6 | 4.7 | 4.6 | 4.2 | 4.1 | 4.4 | 4.3 | top |  |
| 28 | Demon's Blood (10779) | 2.6 |  |  |  | 2.6 | 2.5 | 2.6 | 2.6 | 2.7 | 2.7 | 4.7 | top |  |
| 29 | Chained Essence of Eranikus (10455) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | 4.2 | top, guide |  |
| 30 | Scalding Flamehoof (280074) | 3.5 |  |  |  | 3.5 | 3.5 | 3.5 | 2.8 | 3.2 | 3.7 | 4.0 | top |  |
| 31 | Darkmoon Card: Maelstrom (19289) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | 3.9 | 3.9 | 3.9 | 3.9 | top |  |
| 33 | Lifestone (833) | 0.0 | 3.6 |  |  | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | 3.6 | top |  |
| 35 | Hand of Justice (11815) | 0.8 | 2.5 |  |  | 3.3 | 3.4 | 3.3 | 3.3 | 3.3 | 3.3 | 3.3 | top |  |
| 45 | Ultra-Flash Shadow Reflector (18639) | 2.2 |  |  |  | 2.2 | 2.2 | 2.2 | 2.0 | 2.5 | 1.4 | 1.8 | unvalued: unmodelled use |  |
| 53 | Eye of the Beast (13968) | 3.0 | -1.2 |  |  | 1.8 | 2.0 | 1.8 | 1.6 | 2.1 | 1.8 | 1.8 | current |  |
| 76 | Heart of Noxxion (17744) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | 0.2 | 0.2 | 0.2 | 0.3 | unvalued: unmodelled use |  |
| 80 | Hyper-Radiant Flame Reflector (18638) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (34 of 600 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Iceblade Hacker (13952) | 0.0 | 141.7 |  |  | 141.7 | 141.7 | 141.7 | 141.7 | 141.7 | 141.7 | 141.7 | top, current |  |
| 2 | Deathbringer (17068) | 0.0 | 8.1 | 64.9 |  | 73.1 | 73.1 | 73.1 | 73.1 | 73.1 | 73.1 | 73.1 | top |  |
| 3 | Stormwraith's Talon (278220) | 11.0 |  | 57.9 |  | 68.9 | 71.5 | 68.9 | 67.2 | 67.5 | 69.0 | 69.3 | top |  |
| 4 | Ironfoe (11684) | 0.0 | 23.4 | 47.4 |  | 70.8 | 70.8 | 70.8 | 70.8 | 70.8 | 70.8 | 70.8 | top, guide |  |
| 5 | Amalgamation Splitter (280207) | 6.2 | 8.3 | 53.0 |  | 67.5 | 67.3 | 67.5 | 65.9 | 66.7 | 68.2 | 69.2 | top |  |
| 6 | Bandalar's Grasp (278209) | 15.2 |  | 40.8 |  | 56.0 | 68.3 | 56.0 | 55.6 | 55.4 | 55.9 | 55.8 | top |  |
| 7 | Greenhammer (279261) | 5.1 |  | 51.4 |  | 56.5 | 65.7 | 56.5 | 55.4 | 55.7 | 56.8 | 57.3 | top, guide |  |
| 8 | Deepscar Knucklebreaker (278555) | 3.8 |  | 61.1 |  | 64.9 | 65.3 | 64.9 | 64.6 | 64.8 | 64.8 | 64.8 | top |  |
| 9 | Dreadmire Hatchet (278227) | 3.3 |  | 60.9 |  | 64.2 | 64.6 | 64.2 | 63.9 | 63.9 | 64.1 | 64.0 | top |  |
| 10 | The Tangleclaw (278668) | 18.3 |  | 42.6 |  | 60.9 | 64.2 | 60.9 | 60.2 | 60.2 | 61.0 | 61.0 | top |  |
| 11 | Secare'alas, Edge of Shattering Skies (278461) | 1.9 | 5.9 | 38.8 |  | 46.5 | 58.6 | 46.5 | 46.2 | 46.1 | 46.4 | 46.2 | top |  |
| 12 | Eskhandar's Right Claw (18203) | 0.0 | 5.9 | 51.0 | 0.6 | 57.6 | 57.6 | 57.6 | 57.6 | 57.6 | 57.6 | 57.6 | top |  |
| 13 | Beastbreaker (278222) | 2.8 |  | 54.2 |  | 57.0 | 57.2 | 57.0 | 56.7 | 56.6 | 56.8 | 56.7 | top |  |
| 14 | Axe of the Deep Woods (811) | 0.0 | 13.4 | 43.4 |  | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | 56.8 | top |  |
| 15 | Lightcrest Hammer (276419) | 0.0 | 14.2 | 40.7 |  | 54.9 | 54.9 | 54.9 | 54.9 | 54.9 | 54.9 | 54.9 | top |  |
| 16 | Matron's Call (278551) | 11.9 |  | 38.8 |  | 50.7 | 51.9 | 50.7 | 50.1 | 50.1 | 50.5 | 50.6 | top |  |
| 17 | Bonechill Hammer (14487) | 0.0 | 8.6 | 42.7 |  | 51.3 | 51.3 | 51.3 | 51.3 | 51.3 | 51.3 | 51.3 | top |  |
| 18 | Darkspear Skirmisher's Bludgeon (272091) | 3.7 |  | 47.1 |  | 50.8 | 51.1 | 50.8 | 50.4 | 50.2 | 50.6 | 50.4 | top |  |
| 19 | Mass of McGowan (13006) | 3.7 |  | 46.6 |  | 50.4 | 50.7 | 50.4 | 49.9 | 49.9 | 50.2 | 50.1 | top |  |
| 20 | Bagh Nakh (250618) | 5.0 |  | 44.0 |  | 49.0 | 48.8 | 49.0 | 47.6 | 48.4 | 49.7 | 50.7 | top |  |
| 21 | Riftbite (278665) | 0.0 |  | 50.1 |  | 50.1 | 50.1 | 50.1 | 50.1 | 50.1 | 50.1 | 50.1 | top |  |
| 23 | Cinderedge Crescent (280029) | 4.7 |  | 44.5 |  | 49.3 | 49.6 | 49.3 | 48.8 | 48.9 | 49.1 | 48.9 | top |  |
| 26 | Ripsaw (9478) | 0.6 | 18.1 | 30.2 |  | 48.9 | 49.0 | 48.9 | 48.9 | 48.9 | 48.9 | 48.9 | top |  |
| 34 | Hand of Edward the Odd (2243) | 15.3 | -0.5 | 29.0 |  | 43.8 | 45.5 | 43.8 | 43.1 | 43.5 | 43.8 | 44.0 | guide |  |
| 46 | Demonfork (12621) | 0.0 |  | 42.1 |  | 42.1 | 42.1 | 42.1 | 42.1 | 42.1 | 42.1 | 42.1 | unvalued: unmodelled chance on hit |  |
| 72 | Masterwork Stormhammer (12794) | 0.0 | 1.7 | 36.4 |  | 38.1 | 38.1 | 38.1 | 38.1 | 38.1 | 38.1 | 38.1 | guide |  |
| 74 | Serenity (12781) | 0.0 |  | 37.4 |  | 37.4 | 37.4 | 37.4 | 37.4 | 37.4 | 37.4 | 37.4 | unvalued: unmodelled chance on hit |  |
| 102 | Hurd Smasher (13198) | 0.0 |  | 31.2 |  | 31.2 | 31.2 | 31.2 | 31.2 | 31.2 | 31.2 | 31.2 | unvalued: unmodelled chance on hit |  |
| 108 | Fist of the Damned (10804) | 0.5 |  | 28.8 |  | 29.3 | 29.2 | 29.3 | 29.4 | 29.2 | 29.7 | 30.5 | unvalued: unmodelled chance on hit |  |
| 125 | Fist of Stone (17733) | 2.7 |  | 23.6 |  | 26.3 | 26.3 | 26.3 | 25.9 | 25.8 | 26.0 | 26.0 | unvalued: unmodelled chance on hit |  |
| 129 | Fist of Stone (17943) | 0.7 |  | 24.2 |  | 24.8 | 24.8 | 24.8 | 24.7 | 24.7 | 24.7 | 24.7 | unvalued: unmodelled chance on hit |  |
| 146 | Keris of Zul'Serak (12582) | 0.0 | 3.0 | 16.4 |  | 19.4 | 19.4 | 19.4 | 19.4 | 19.4 | 19.4 | 19.4 | guide |  |
| 160 | Enchanted Azsharite Felbane Dagger (10697) | 1.2 |  | 12.6 |  | 13.8 | 14.0 | 13.8 | 13.7 | 13.8 | 13.8 | 13.8 | unvalued: unmodelled use |  |
| 167 | Julie's Dagger (6660) | 0.0 |  | 10.1 |  | 10.1 | 10.1 | 10.1 | 10.1 | 10.1 | 10.1 | 10.1 | unvalued: unmodelled chance on hit |  |

## offhand (65 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 51.0 |  |  |  | 51.0 | 60.7 | 51.0 | 42.4 | 43.9 | 44.9 | 48.8 | top, top shield, current |  |
| 2 | Barrow Bastion (278992) | 47.0 |  |  |  | 47.0 | 46.6 | 47.0 | 39.7 | 41.0 | 44.3 | 53.1 | top, top shield |  |
| 3 | Bulwark of Lost Seasons (278216) | 48.5 |  |  |  | 48.5 | 48.5 | 48.5 | 40.9 | 41.4 | 44.1 | 51.1 | top, top shield |  |
| 4 | Masterwork Shield of Blocking (10271, suffix 1678) | 31.6 |  |  |  | 31.6 | 31.5 | 31.6 | 27.7 | 26.6 | 35.2 | 49.4 | top, top shield |  |
| 4 | Masterwork Shield of the Falcon (10271, suffix 446) | 37.9 |  |  |  | 37.9 | 37.7 | 37.9 | 30.7 | 32.8 | 34.4 | 38.3 | top |  |
| 4 | Masterwork Shield of the Monkey (10271, suffix 612) | 38.2 |  |  |  | 38.2 | 38.2 | 38.2 | 31.1 | 32.7 | 34.5 | 38.3 | top |  |
| 5 | Hyperion Shield of Blocking (10367, suffix 1678) | 31.6 |  |  |  | 31.6 | 31.5 | 31.6 | 27.7 | 26.6 | 35.2 | 49.4 | top, top shield |  |
| 5 | Hyperion Shield of the Falcon (10367, suffix 446) | 37.9 |  |  |  | 37.9 | 37.7 | 37.9 | 30.7 | 32.8 | 34.4 | 38.3 | top |  |
| 5 | Hyperion Shield of the Monkey (10367, suffix 612) | 38.2 |  |  |  | 38.2 | 38.2 | 38.2 | 31.1 | 32.7 | 34.5 | 38.3 | top |  |
| 6 | Exalted Shield of Blocking (14982, suffix 1678) | 31.6 |  |  |  | 31.6 | 31.5 | 31.6 | 27.7 | 26.6 | 35.2 | 49.4 | top, top shield |  |
| 6 | Exalted Shield of the Falcon (14982, suffix 446) | 37.9 |  |  |  | 37.9 | 37.7 | 37.9 | 30.7 | 32.8 | 34.4 | 38.3 | top |  |
| 6 | Exalted Shield of the Monkey (14982, suffix 612) | 38.2 |  |  |  | 38.2 | 38.2 | 38.2 | 31.1 | 32.7 | 34.5 | 38.3 | top |  |
| 7 | Evergreen Shield (279262) | 48.6 |  |  |  | 48.6 | 49.3 | 48.6 | 40.7 | 42.2 | 42.8 | 46.3 | top, top shield, guide |  |
| 8 | Mercurial Guard of Blocking (10158, suffix 1678) | 31.2 |  |  |  | 31.2 | 31.0 | 31.2 | 27.3 | 26.2 | 34.7 | 48.9 | top, top shield |  |
| 9 | Observer's Shield (18485) | 38.7 |  |  |  | 38.7 | 47.9 | 38.7 | 31.8 | 33.3 | 34.0 | 37.1 | top, top shield |  |
| 10 | Demon Guard of Blocking (10366, suffix 1675) | 31.4 |  |  |  | 31.4 | 31.4 | 31.4 | 27.1 | 26.5 | 33.0 | 44.4 | top, top shield |  |
| 11 | Bloodfur Bulwark (280063) | 35.1 |  |  |  | 35.1 | 35.0 | 35.1 | 29.7 | 29.6 | 35.3 | 44.2 | top, top shield |  |
| 12 | Heroic Guard of Blocking (15887, suffix 1675) | 30.9 |  |  |  | 30.9 | 30.9 | 30.9 | 26.8 | 26.1 | 32.7 | 44.0 | top |  |
| 13 | Barrier Shield (18499) | 33.9 |  |  |  | 33.9 | 33.7 | 33.9 | 28.7 | 28.8 | 34.7 | 44.0 | top |  |
| 14 | Draconian Deflector (12602) | 39.5 |  |  |  | 39.5 | 39.4 | 39.5 | 33.6 | 33.8 | 36.7 | 43.9 | top, top shield |  |
| 15 | Engraved Wall of Blocking (10363, suffix 1674) | 30.0 |  |  |  | 30.0 | 30.0 | 30.0 | 26.0 | 25.3 | 31.8 | 43.0 | top |  |
| 16 | Glorious Shield of Blocking (14973, suffix 1674) | 30.0 |  |  |  | 30.0 | 30.0 | 30.0 | 26.0 | 25.3 | 31.8 | 43.0 | top |  |
| 17 | Emerald Shield of Blocking (10365, suffix 1674) | 29.5 |  |  |  | 29.5 | 29.5 | 29.5 | 25.6 | 24.9 | 31.3 | 42.5 | top |  |
| 18 | Ornate Shield of Blocking (10362, suffix 1674) | 29.0 |  |  |  | 29.0 | 29.0 | 29.0 | 25.2 | 24.5 | 30.9 | 42.0 | top |  |
| 19 | Templar Shield of Blocking (10364, suffix 1674) | 29.0 |  |  |  | 29.0 | 29.0 | 29.0 | 25.2 | 24.5 | 30.9 | 42.0 | top |  |
| 20 | The Immovable Object (19321) | 41.4 |  |  |  | 41.4 | 41.5 | 41.4 | 34.2 | 35.3 | 37.6 | 41.4 | top, top shield |  |
| 21 | Lofty Shield of Blocking (14930, suffix 1673) | 28.4 |  |  |  | 28.4 | 28.4 | 28.4 | 24.7 | 23.9 | 30.3 | 41.4 | top |  |
| 22 | Crest of Supremacy (10835) | 38.6 |  |  |  | 38.6 | 38.5 | 38.6 | 32.1 | 33.3 | 35.5 | 40.9 | top, top shield |  |
| 24 | Antique Bulwark (281637) | 37.8 |  |  |  | 37.8 | 37.7 | 37.8 | 32.0 | 32.2 | 34.7 | 40.8 | top |  |
| 25 | Rattlecage Buckler (14528) | 40.4 |  |  |  | 40.4 | 40.5 | 40.4 | 33.3 | 34.9 | 35.3 | 38.6 | top, top shield |  |
| 26 | Sacred Protector (16998) | 40.4 |  |  |  | 40.4 | 40.4 | 40.4 | 33.2 | 34.5 | 35.4 | 38.5 | top, top shield |  |
| 29 | Draconian Aegis of the Legion (22336) | 39.8 |  |  |  | 39.8 | 40.3 | 39.8 | 33.2 | 34.2 | 34.9 | 38.1 | top, top shield |  |
| 30 | Darrowshire Strongguard (14002) | 38.8 |  |  |  | 38.8 | 38.7 | 38.8 | 32.5 | 33.1 | 34.9 | 40.2 | top |  |
| 32 | Skullflame Shield (1168) | 38.4 | 1.5 |  |  | 39.9 | 40.0 | 39.9 | 33.2 | 34.6 | 34.5 | 38.1 | top, top shield, guide |  |
| 33 | Raptorscale Bulwark (280014) | 38.4 |  |  |  | 38.4 | 38.5 | 38.4 | 31.9 | 33.4 | 34.8 | 39.9 | top |  |
| 36 | Blackskull Shield (1169) | 37.2 |  |  |  | 37.2 | 39.5 | 37.2 | 30.8 | 31.6 | 32.6 | 35.2 | top |  |
| 37 | Dreadguard's Protector (18756) | 38.8 |  |  |  | 38.8 | 39.3 | 38.8 | 32.3 | 33.4 | 34.1 | 37.3 | top |  |
| 40 | Rhombeard Protector (13205) | 38.9 |  |  |  | 38.9 | 39.0 | 38.9 | 32.3 | 33.9 | 34.4 | 37.7 | top, top shield |  |
| 42 | Triumphant Shield of the Monkey (15687, suffix 614) | 38.5 |  |  |  | 38.5 | 38.4 | 38.5 | 31.3 | 32.9 | 34.7 | 38.5 | top |  |
| 44 | Intricately Runed Shield (18696) | 38.0 |  |  |  | 38.0 | 38.2 | 38.0 | 31.5 | 32.6 | 34.7 | 38.3 | top |  |
| 45 | Plague Defiled Buckler (276456) | 37.9 |  |  |  | 37.9 | 38.3 | 37.9 | 31.6 | 32.5 | 33.2 | 36.3 | top |  |
| 92 | Skull of Burning Shadows (13524) | 1.1 |  |  |  | 1.1 | 10.4 | 1.1 | 1.0 | 1.3 | 0.7 | 0.9 | top held |  |
| 93 | Scepter of Interminable Focus (22329) | 4.7 |  |  |  | 4.7 | 9.4 | 4.7 | 4.1 | 5.0 | 4.7 | 4.8 | top held |  |
| 94 | Cloud Stone (17737) | 1.7 |  |  |  | 1.7 | 9.0 | 1.7 | 1.2 | 1.5 | 1.6 | 1.6 | top held |  |
| 95 | Tome of Knowledge (13385) | 6.8 |  |  |  | 6.8 | 6.8 | 6.8 | 5.4 | 6.2 | 7.2 | 7.7 | top held |  |
| 96 | Despair's End (278405) | 7.4 |  |  |  | 7.4 | 7.6 | 7.4 | 6.3 | 6.6 | 7.1 | 6.9 | top held |  |
| 97 | Ancient Cornerstone Grimoire (17067) | 7.5 | -0.8 |  |  | 6.8 | 7.0 | 6.8 | 5.9 | 6.3 | 6.6 | 6.6 | top held |  |
| 98 | High Councillor's Scepter of the Monkey (15941, suffix 614) | 5.8 |  |  |  | 5.8 | 5.7 | 5.8 | 4.4 | 5.0 | 6.2 | 7.0 | top held |  |
| 99 | Master's Rod of the Monkey (15942, suffix 614) | 5.8 |  |  |  | 5.8 | 5.7 | 5.8 | 4.4 | 5.0 | 6.2 | 7.0 | top held |  |
| 100 | Eternal Rod of the Monkey (15989, suffix 614) | 5.8 |  |  |  | 5.8 | 5.7 | 5.8 | 4.4 | 5.0 | 6.2 | 7.0 | top held |  |
| 101 | Tome of the Darkspear Prophecy (272087) | 6.4 |  |  |  | 6.4 | 6.6 | 6.4 | 5.4 | 5.4 | 6.0 | 5.8 | top held |  |
| 102 | Elegant Scepter of Agility (15940, suffix 267) | 4.4 |  |  |  | 4.4 | 4.2 | 4.4 | 3.1 | 4.0 | 5.3 | 6.5 | top held |  |
| 102 | Elegant Scepter of the Monkey (15940, suffix 611) | 5.3 |  |  |  | 5.3 | 5.2 | 5.3 | 4.0 | 4.5 | 5.7 | 6.3 | top held |  |
| 103 | Bonecaster's Star of Agility (15986, suffix 267) | 4.4 |  |  |  | 4.4 | 4.2 | 4.4 | 3.1 | 4.0 | 5.3 | 6.5 | top held |  |
| 103 | Bonecaster's Star of the Monkey (15986, suffix 611) | 5.3 |  |  |  | 5.3 | 5.2 | 5.3 | 4.0 | 4.5 | 5.7 | 6.3 | top held |  |
| 104 | Astral Orb of Agility (15987, suffix 267) | 4.4 |  |  |  | 4.4 | 4.2 | 4.4 | 3.1 | 4.0 | 5.3 | 6.5 | top held |  |
| 104 | Astral Orb of the Monkey (15987, suffix 611) | 5.3 |  |  |  | 5.3 | 5.2 | 5.3 | 4.0 | 4.5 | 5.7 | 6.3 | top held |  |
| 105 | Resplendent Orb of Agility (15988, suffix 267) | 4.4 |  |  |  | 4.4 | 4.2 | 4.4 | 3.1 | 4.0 | 5.3 | 6.5 | top held |  |
| 110 | Tome of the Lost (22253) | 5.7 |  |  |  | 5.7 | 6.0 | 5.7 | 5.1 | 5.2 | 5.5 | 5.4 | top held |  |
| 112 | Spellbound Tome (18695) | 5.1 |  |  |  | 5.1 | 5.8 | 5.1 | 4.3 | 4.7 | 5.2 | 5.2 | top held |  |
| 115 | Obsidian Bauble (18316) | 5.3 |  |  |  | 5.3 | 5.6 | 5.3 | 4.8 | 5.3 | 5.3 | 5.3 | top held |  |
| 119 | Tome of the Darkspear Prophecy (272088) | 5.1 |  |  |  | 5.1 | 5.2 | 5.1 | 4.3 | 4.3 | 4.8 | 4.6 | top held |  |
| 141 | Furbolg Medicine Pouch (16768) | 2.3 |  |  |  | 2.3 | 2.4 | 2.3 | 2.0 | 1.8 | 2.1 | 2.0 | unvalued: unmodelled use |  |
| 151 | Testament of Hope (13315) | 1.0 |  |  |  | 1.0 | 1.0 | 1.0 | 1.0 | 1.0 | 1.0 | 1.0 | unvalued: unmodelled use |  |
| 160 | Lapidis Tankard of Tidesippe (4696) | -3.2 |  |  |  | -3.2 | -3.1 | -3.2 | -2.0 | -2.6 | -4.1 | -5.0 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | total below uncrushable | total above uncrushable | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | 2.7 | top, current |  |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | 0.8 | top |  |
| 3 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Burning Totem (272433) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of Elders (278963) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |


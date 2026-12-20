# Shortlist: enh

Made 2026-12-20 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `bcda5730b122ae25e97f`, in 45s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.9% (below 8% hit).

Final set: hit 7.9% (below 8% hit).

Weights per point (the six largest):

- current: Crit 9.6065, Expertise 6.6307, MeleeHaste 6.2882, Hit 0.9330, SpellPenetration 0.9251, Intellect 0.5651
- below 8% hit: Hit 18.2414, Crit 9.6002, MeleeHaste 6.1272, Expertise 5.9930, SpellPenetration 0.8756, Intellect 0.5927
- above 8% hit: Crit 10.0291, Expertise 6.8191, MeleeHaste 6.3818, SpellPenetration 0.9250, Intellect 0.5600, Strength 0.5072

## head (39 of 1926 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 25.6 |  |  |  | 25.6 | 56.3 | 23.8 | top |  |
| 2 | Mask of the Unforgiven (13404) | 11.5 |  |  |  | 11.5 | 46.1 | 10.0 | top, guide |  |
| 3 | Crown of the Hollow Queen (278615) | 25.8 |  |  |  | 25.8 | 42.9 | 24.8 | top |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 41.6 |  |  |  | 41.6 | 40.6 | 42.7 | top, current | yes |
| 5 | Crown of the Crescent Hunt (278302) | 19.4 |  |  |  | 19.4 | 42.6 | 18.4 | top |  |
| 6 | Helm of the Murkwatch (278417) | 20.8 |  |  |  | 20.8 | 41.9 | 19.5 | top |  |
| 7 | Spiritcaller Headdress (280963) | 22.8 |  |  | 1.9 | 24.7 | 41.6 | 23.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 8 | Scarlet Executioner's Guise (284086) | 14.6 |  |  |  | 14.6 | 40.5 | 13.1 | top, guide |  |
| 9 | Tempestwing Circlet (278280) | 39.0 |  |  |  | 39.0 | 39.6 | 39.4 | top |  |
| 10 | Black Dragonscale Helm (252605) | 37.8 |  |  |  | 37.8 | 39.1 | 38.3 | top, guide |  |
| 11 | Blue Dragonscale Helm (252604) | 21.4 |  |  |  | 21.4 | 38.7 | 20.4 | top, guide |  |
| 12 | Coif of The Five Thunders (227002) | 35.1 |  |  | 3.1 | 38.3 | 38.4 | 38.6 | top, guide |  |
| 13 | Spiritcaller Crown (280957) | 31.9 |  |  | 5.5 | 37.5 | 36.5 | 37.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Hood of Twisted Renewal (278247) | 36.7 |  |  |  | 36.7 | 37.6 | 37.3 | top |  |
| 15 | Face of The Five Thunders (227021) | 33.5 |  |  | 3.1 | 36.6 | 36.5 | 36.9 | top, guide |  |
| 16 | Mask of Festering Madness (278237) | 14.9 |  |  |  | 14.9 | 35.7 | 14.1 | top |  |
| 17 | Chief Architect's Monocle (11839) | 14.7 |  |  |  | 14.7 | 32.7 | 13.6 | top |  |
| 18 | Spellweaver's Turban (22267) | 15.3 |  |  |  | 15.3 | 32.3 | 14.3 | top |  |
| 19 | Skyfury Helm (20134) | 31.1 |  |  |  | 31.1 | 31.3 | 31.5 | top, guide |  |
| 20 | Cap of the Scarlet Savant (12752) | 30.5 |  |  |  | 30.5 | 31.1 | 31.3 | top |  |
| 22 | Eye of Rend (12587) | 22.5 |  |  |  | 22.5 | 30.8 | 22.7 | guide |  |
| 23 | Phantomspeaker Mask (278450) | 29.0 |  |  |  | 29.0 | 29.8 | 29.2 | top |  |
| 24 | Crown of The Five Thunders (227013) | 24.7 |  |  | 3.1 | 27.8 | 28.5 | 28.0 | top |  |
| 25 | Helmet of Ten Storms (16947) | 27.6 |  |  |  | 27.6 | 28.4 | 27.8 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Circlet of Preserved Moments (278940) | 26.6 |  |  |  | 26.6 | 26.8 | 26.5 | top |  |
| 27 | Cowl of Winter's Grace (278313) | 26.4 |  |  |  | 26.4 | 26.7 | 26.7 | top |  |
| 28 | Coif of Elements (16667) | 22.2 |  |  | 3.0 | 25.2 | 25.8 | 25.0 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Magister's Crown (16686) | 21.5 |  |  | 2.5 | 23.9 | 24.6 | 23.8 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Helm of Latent Power (18807) | 24.0 |  |  |  | 24.0 | 24.4 | 24.2 | top |  |
| 35 | Wildheart Cowl (16720) | 17.6 |  |  | 4.8 | 22.4 | 23.3 | 22.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Dreadmist Mask (16698) | 19.5 |  |  | 2.5 | 22.0 | 22.6 | 21.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Devout Crown (16693) | 17.4 |  |  | 2.5 | 19.8 | 20.8 | 19.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Spiritcaller Helmet (280951) | 16.8 |  |  | 1.1 | 17.9 | 18.6 | 17.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 79 | Beaststalker's Cap (16677) | 14.1 |  |  | 2.3 | 16.5 | 17.2 | 16.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Defias Enforcer's Mask (287019) | 13.7 |  |  |  | 13.7 | 12.7 | 13.9 | unvalued: set not in the sim |  |
| 119 | Savage Gladiator Helm (11729) | 7.9 |  |  | 5.3 | 13.1 | 13.1 | 13.3 | set partner |  |
| 124 | Shadowcraft Cap (16707) | 10.2 |  |  | 2.3 | 12.6 | 13.0 | 12.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 184 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 15.5 |  |  |  | 15.5 | 34.2 | 14.5 | top |  |
| 2 | Hunter's Trophy (278980) | 5.3 |  |  |  | 5.3 | 33.1 | 4.0 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 12.8 |  |  |  | 12.8 | 30.2 | 12.3 | top |  |
| 4 | Star of Mystaria (12103) | 5.6 |  |  |  | 5.6 | 28.5 | 4.3 | top, guide |  |
| 5 | Skywarden Pendant (278298) | 9.9 |  |  |  | 9.9 | 27.3 | 9.3 | top |  |
| 6 | Nacreous Shell Necklace (22403) | 9.2 |  |  |  | 9.2 | 26.5 | 8.2 | top, guide |  |
| 7 | Locket of Forbidden Love (279498) | 24.2 |  |  |  | 24.2 | 23.7 | 25.2 | top, current | yes |
| 8 | Horn of Ve'han (275736) | 1.2 |  |  |  | 1.2 | 23.7 | 0.0 | top, guide |  |
| 9 | Beads of Ogre Might (22150) | 6.6 |  |  |  | 6.6 | 23.6 | 5.6 | top, guide |  |
| 10 | Gorget of Remorse (278475) | 16.1 |  |  |  | 16.1 | 23.5 | 15.9 | top |  |
| 11 | Seed of Unreason (278271) | 23.1 |  |  |  | 23.1 | 23.0 | 23.5 | top |  |
| 12 | Sentimental Locket (276740) | 4.5 |  |  |  | 4.5 | 21.6 | 3.6 | top, guide |  |
| 13 | Pendant of Celerity (22340) | 4.1 |  |  |  | 4.1 | 21.5 | 3.3 | top, guide |  |
| 14 | Shockseed Amulet (278546) | 18.5 |  |  |  | 18.5 | 18.1 | 19.0 | top |  |
| 15 | Everstaring Abomination Eye (284097) | 1.3 |  |  |  | 1.3 | 18.8 | 0.3 | top |  |
| 16 | Riptide Pendant (278933) | 18.2 |  |  |  | 18.2 | 17.9 | 18.7 | top |  |
| 17 | Eskhandar's Collar (18205) | 14.8 |  |  | 3.0 | 17.8 | 17.5 | 18.2 | top |  |
| 18 | Mark of Fordring (15411) | 15.7 |  |  |  | 15.7 | 15.4 | 16.1 | top, guide |  |
| 19 | Lady Maye's Pendant (14558) | 15.3 |  |  |  | 15.3 | 15.6 | 15.2 | top, guide |  |
| 20 | Tempest Talisman (18317) | 14.2 |  |  |  | 14.2 | 14.5 | 14.5 | top |  |
| 21 | Jeweled Amulet of Cainwyn (1443) | 13.3 |  |  |  | 13.3 | 13.9 | 13.1 | top |  |
| 22 | Whisperchain Amulet (278453) | 12.9 |  |  |  | 12.9 | 12.7 | 13.3 | top |  |
| 23 | Great Bear's Mark (278323) | 12.7 |  |  |  | 12.7 | 11.8 | 12.9 | top |  |
| 24 | Emberfury Talisman (12929) | 12.1 |  |  |  | 12.1 | 12.0 | 12.5 | top |  |
| 25 | Beads of Ogre Mojo (22149) | 12.1 |  |  |  | 12.1 | 12.2 | 12.1 | top |  |
| 26 | Demon Worshipper's Necklace (287035) | 11.9 |  |  |  | 11.9 | 12.0 | 11.8 | top |  |
| 27 | Umbrinoth's Heart (278913) | 11.7 |  |  |  | 11.7 | 12.0 | 11.5 | top |  |
| 28 | Prismatic Pendant of the Gorilla (12048, suffix 952) | 11.3 |  |  |  | 11.3 | 11.4 | 11.2 | top |  |
| 29 | Amulet of the Darkmoon (19491) | 11.1 |  |  |  | 11.1 | 11.1 | 11.4 | top, guide |  |
| 94 | Lei of Lilies (1315) | 0.9 |  |  |  | 0.9 | 1.3 | 0.8 | unvalued: unmodelled use |  |

## shoulder (48 of 1637 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 18.3 |  |  |  | 18.3 | 54.4 | 16.3 | top |  |
| 2 | Pauldrons of the Hollow God (278431) | 21.2 |  |  |  | 21.2 | 47.5 | 19.7 | top |  |
| 3 | Deepburn Mantle (278946) | 21.7 |  |  |  | 21.7 | 47.1 | 20.7 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 20.7 |  |  |  | 20.7 | 45.0 | 19.3 | top |  |
| 5 | Skyhowl Spaulder (278959) | 23.3 |  |  |  | 23.3 | 40.1 | 22.3 | top |  |
| 6 | Pauldrons of The Five Thunders (227003) | 15.5 |  |  | 3.1 | 18.6 | 35.9 | 17.7 | top, guide |  |
| 7 | Spaulders of the King's Hunt (278410) | 15.6 |  |  |  | 15.6 | 35.2 | 14.7 | top |  |
| 8 | Spiritcaller Spaulders (280956) | 27.9 |  |  | 5.5 | 33.5 | 32.5 | 33.6 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 9 | Truestrike Shoulders (12927) | 7.0 |  |  |  | 7.0 | 32.8 | 5.6 | top, guide |  |
| 10 | Soulstealer Mantle (13374) | 13.4 |  |  |  | 13.4 | 31.3 | 12.3 | top |  |
| 11 | Hermit's Pauldron (275737) | 8.1 |  |  |  | 8.1 | 30.7 | 6.8 | top, guide |  |
| 12 | Mantle of Malignant Ascension (279482) | 29.7 |  |  |  | 29.7 | 29.7 | 30.1 | top |  |
| 13 | Wyrmhide Spaulders (12082) | 4.2 |  |  |  | 4.2 | 30.1 | 2.8 | top, guide |  |
| 14 | Spiritcaller Spaulders (273934) | 24.3 |  |  | 5.5 | 29.8 | 29.0 | 30.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 15 | Twin Fang Mantle (278660) | 20.8 |  |  |  | 20.8 | 29.5 | 20.4 | top |  |
| 16 | Spritewing Mantle (278263) | 28.4 |  |  |  | 28.4 | 28.9 | 28.7 | top |  |
| 17 | Savage Gladiator Shoulders (277117) | 6.5 |  |  | 5.3 | 11.8 | 28.8 | 10.8 | top, guide |  |
| 18 | Spiritcaller Mantle (280962) | 25.2 |  |  | 1.9 | 27.1 | 27.3 | 27.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 19 | Sunken Spaulders (278442) | 25.3 |  |  |  | 25.3 | 25.8 | 25.6 | top |  |
| 20 | Death's Clutch (14503) | 14.5 |  |  |  | 14.5 | 25.0 | 14.0 | top, guide |  |
| 21 | Spaulders of The Five Thunders (227019) | 21.2 |  |  | 3.1 | 24.3 | 23.6 | 24.5 | top, guide |  |
| 22 | Mantle of the Timbermaw (19050) | 23.9 |  |  |  | 23.9 | 24.0 | 24.3 | top, guide |  |
| 24 | Spiritcaller Mantle (276540) | 21.9 |  |  | 1.9 | 23.8 | 23.9 | 24.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Ironfeather Shoulders (15067) | 18.0 |  |  | 4.1 | 22.1 | 22.5 | 21.9 | top |  |
| 26 | Shroud of the Nathrezim (18720) | 22.0 |  |  |  | 22.0 | 22.5 | 22.3 | top |  |
| 27 | Darkspear Shoulderguards (272958) | 21.8 |  |  |  | 21.8 | 22.3 | 21.7 | top |  |
| 28 | Defiler's Mail Pauldrons (20203) | 19.2 |  |  | 1.9 | 21.1 | 21.5 | 21.1 | top, guide |  |
| 29 | Darkspear Shoulderpads (272103) | 20.2 |  |  |  | 20.2 | 20.7 | 20.1 | top |  |
| 30 | Darkspear Shoulders (272104) | 20.2 |  |  |  | 20.2 | 20.7 | 20.1 | top |  |
| 31 | Final Bloom Spaulders (278481) | 19.5 |  |  |  | 19.5 | 19.7 | 19.4 | top |  |
| 34 | Darkspear Epaulets (272106) | 18.2 |  |  |  | 18.2 | 18.5 | 19.0 | guide |  |
| 35 | Defiler's Lizardhide Shoulders (20175) | 17.7 |  |  | 1.1 | 18.8 | 18.9 | 18.9 | set partner |  |
| 36 | Wildheart Spaulders (16718) | 13.5 |  |  | 4.8 | 18.4 | 18.9 | 18.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Magister's Mantle (16689) | 15.7 |  |  | 2.5 | 18.2 | 18.6 | 18.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Defiler's Chain Pauldrons (20158) | 16.0 |  |  | 1.9 | 17.9 | 18.6 | 18.1 | set partner |  |
| 41 | Devout Mantle (16695) | 14.1 |  |  | 2.5 | 16.5 | 17.3 | 16.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Defiler's Epaulets (20176) | 15.4 |  |  | 1.1 | 16.5 | 16.7 | 16.3 | set partner |  |
| 45 | Pauldrons of Elements (16669) | 13.2 |  |  | 3.0 | 16.2 | 16.6 | 16.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Spiritcaller Epaulets (280944) | 14.0 |  |  | 1.1 | 15.1 | 15.7 | 14.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Dreadmist Mantle (16701) | 13.0 |  |  | 2.5 | 15.5 | 15.7 | 15.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Defiler's Leather Shoulders (20194) | 12.8 |  |  | 1.9 | 14.7 | 14.6 | 14.9 | set partner |  |
| 60 | Mantle of The Five Thunders (227011) | 11.0 |  |  | 3.1 | 14.1 | 14.6 | 13.9 | set partner |  |
| 74 | Spiritcaller Epaulets (273938) | 11.9 |  |  | 1.1 | 13.0 | 13.6 | 12.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 78 | Shadowcraft Spaulders (16708) | 7.2 |  |  | 2.3 | 9.6 | 13.3 | 9.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Defias Enforcer's Shoulderpads (276741) | 11.4 |  |  |  | 11.4 | 11.1 | 11.6 | unvalued: set not in the sim |  |
| 112 | Stormshroud Shoulders (15058) | 9.6 |  |  | 0.9 | 10.5 | 10.5 | 11.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 116 | Beaststalker's Mantle (16679) | 7.9 |  |  | 2.3 | 10.3 | 10.7 | 10.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (31 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 14.3 |  |  | 3.0 | 17.3 | 34.4 | 16.8 | top |  |
| 2 | Astral Veil (278539) | 14.5 |  |  |  | 14.5 | 33.4 | 13.4 | top, current | yes |
| 3 | Omenfur Pelt (278962) | 7.0 |  |  |  | 7.0 | 29.7 | 6.0 | top |  |
| 4 | Arcanoweave Cloak (272411) | 12.0 |  |  |  | 12.0 | 29.3 | 11.1 | top, guide |  |
| 5 | Decayer's Drape (278270) | 12.1 |  |  |  | 12.1 | 28.9 | 11.2 | top |  |
| 6 | Cloak of the Unerring (278412) | 11.3 |  |  |  | 11.3 | 28.3 | 10.4 | top |  |
| 7 | Howler's Furs (272414) | 7.5 |  |  |  | 7.5 | 24.5 | 6.6 | top, guide |  |
| 8 | Regent's Veil (278550) | 4.5 |  |  |  | 4.5 | 21.6 | 3.6 | top |  |
| 9 | Sapphiron Drape (17078) | 18.4 |  |  |  | 18.4 | 18.4 | 18.6 | top |  |
| 10 | Cloak of Flames (3475) | 0.9 |  |  |  | 0.9 | 18.2 | 0.0 | top |  |
| 11 | Stalwart Cloak (272415) | 0.9 |  |  |  | 0.9 | 18.2 | 0.0 | top |  |
| 12 | Cloak of Wild Majesty (280205) | 17.7 |  |  |  | 17.7 | 17.9 | 17.8 | top |  |
| 13 | Drape of the Black Thorn (278215) | 16.2 |  |  |  | 16.2 | 15.9 | 16.6 | top |  |
| 14 | Cloak of the Verdant Conclave (278446) | 15.7 |  |  |  | 15.7 | 14.4 | 16.0 | top |  |
| 15 | Heliotrope Cloak (18496) | 15.3 |  |  |  | 15.3 | 15.5 | 15.6 | top, guide |  |
| 16 | Shroud of Bygone Thrones (278514) | 15.3 |  |  |  | 15.3 | 15.5 | 15.4 | top |  |
| 17 | Tattered Kirin Tor Cloak (286994) | 5.0 |  |  |  | 5.0 | 13.9 | 4.5 | top |  |
| 18 | Windserpent Scaled Cloak (284866) | 3.7 |  |  |  | 3.7 | 12.4 | 3.3 | top |  |
| 19 | Royal Tribunal Cloak (13376) | 11.1 |  |  |  | 11.1 | 11.4 | 11.0 | top |  |
| 20 | Hide of the Wild (18510) | 11.4 |  |  |  | 11.4 | 11.4 | 11.4 | top |  |
| 21 | Shroud of the Exile (15421) | 11.0 |  |  |  | 11.0 | 11.2 | 10.9 | top |  |
| 22 | Cloak of the Cosmos (18389) | 10.8 |  |  |  | 10.8 | 11.0 | 10.7 | top |  |
| 23 | Master's Cloak of the Gorilla (10249, suffix 951) | 10.7 |  |  |  | 10.7 | 10.8 | 10.7 | top |  |
| 24 | Adventurer's Cape of the Gorilla (10258, suffix 951) | 10.7 |  |  |  | 10.7 | 10.8 | 10.7 | top |  |
| 25 | Masterwork Cape of the Gorilla (10267, suffix 951) | 10.7 |  |  |  | 10.7 | 10.8 | 10.7 | top |  |
| 26 | Supreme Cape of the Gorilla (15437, suffix 951) | 10.7 |  |  |  | 10.7 | 10.8 | 10.7 | top |  |
| 27 | Fel Cape (279269) | 10.2 |  |  |  | 10.2 | 10.2 | 10.6 | top |  |
| 33 | Pale Moon Cloak (18734) | 4.8 |  |  |  | 4.8 | 9.8 | 4.6 | guide |  |
| 53 | Cape of the Black Baron (13340) | 9.5 |  |  |  | 9.5 | 9.4 | 9.7 | guide |  |
| 59 | Cloak of the Fleshborer (280062) | 8.7 |  |  |  | 8.7 | 9.0 | 8.7 | guide |  |
| 68 | Shroud of Domination (22337) | 8.6 |  |  |  | 8.6 | 8.3 | 8.6 | guide |  |

## chest (43 of 2524 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 21.3 |  |  |  | 21.3 | 55.6 | 20.1 | top |  |
| 2 | Robe of Withered Boughs (278236) | 21.0 |  |  |  | 21.0 | 55.4 | 19.1 | top |  |
| 3 | Vest of the Lightless Sky (278509) | 32.7 |  |  |  | 32.7 | 49.7 | 32.7 | top |  |
| 4 | Blightbark Hauberk (278251) | 21.4 |  |  |  | 21.4 | 49.3 | 19.7 | top |  |
| 5 | Ritualforged Breastplate (280210) | 29.5 |  |  |  | 29.5 | 46.3 | 28.5 | top |  |
| 6 | Spiritcaller Armor (280955) | 37.4 |  |  | 5.5 | 42.9 | 42.8 | 43.3 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 7 | Robes of Dark Summons (280057) | 10.3 |  |  |  | 10.3 | 41.1 | 8.6 | top |  |
| 8 | Dawn Armor (252483) | 22.4 |  |  |  | 22.4 | 40.1 | 22.3 | top, guide |  |
| 9 | Breastplate of the Drowned Moon (278931) | 38.5 |  |  |  | 38.5 | 38.6 | 39.0 | top |  |
| 10 | Wildfang Chainmail (278544) | 20.7 |  |  |  | 20.7 | 38.9 | 19.9 | top |  |
| 11 | Chain of The Five Thunders (227024) | 34.7 |  |  | 3.1 | 37.8 | 37.6 | 38.2 | top, guide |  |
| 12 | Chain of the Dark Elder (278314) | 37.7 |  |  |  | 37.7 | 37.4 | 37.8 | top |  |
| 13 | Starshaper Vestments (278307) | 36.3 |  |  |  | 36.3 | 36.2 | 36.6 | top |  |
| 14 | Breastplate of Bloodthirst (12757) | 18.8 |  |  |  | 18.8 | 36.1 | 18.2 | top |  |
| 15 | Cuirass of the Broken Oath (278275) | 33.2 |  |  |  | 33.2 | 34.0 | 34.1 | top |  |
| 16 | Furbolg Rib Protector (280084) | 7.8 |  |  |  | 7.8 | 34.0 | 6.6 | top |  |
| 17 | Tunic of the Restless (278449) | 11.1 |  |  |  | 11.1 | 33.9 | 10.3 | top |  |
| 18 | Savage Gladiator Chain (11726) | 27.0 |  |  | 5.3 | 32.2 | 32.0 | 33.1 | top, guide |  |
| 19 | Timbermaw Tunic (252484) | 32.1 |  |  |  | 32.1 | 31.6 | 32.7 | top, guide |  |
| 20 | Spiritcaller Embrace (280961) | 30.4 |  |  | 1.9 | 32.3 | 32.7 | 32.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Gloomhide Chestguard (278422) | 31.9 |  |  |  | 31.9 | 32.4 | 32.0 | top |  |
| 22 | Onyxia Scale Breastplate (15141) | 30.8 |  |  |  | 30.8 | 31.4 | 31.2 | top, guide |  |
| 23 | Vest of Unshackled Beasts (278541) | 29.9 |  |  |  | 29.9 | 29.8 | 29.9 | top |  |
| 24 | Vest of The Five Thunders (227004) | 26.0 |  |  | 3.1 | 29.1 | 29.5 | 28.9 | top, guide |  |
| 25 | Tunic of The Five Thunders (227016) | 24.5 |  |  | 3.1 | 27.6 | 28.2 | 27.8 | top |  |
| 26 | Shadowcraft Tunic (16721) | 9.8 |  |  | 2.3 | 12.1 | 26.6 | 11.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Tombstone Breastplate (13944) | 25.3 |  |  |  | 25.3 | 25.0 | 26.1 | top, guide |  |
| 28 | Vest of Elements (16666) | 22.6 |  |  | 3.0 | 25.6 | 25.6 | 25.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Cutthroat Chestguard (276739) | 8.4 |  |  |  | 8.4 | 25.4 | 7.5 | guide |  |
| 30 | Alanna's Embrace (13314) | 25.4 |  |  |  | 25.4 | 25.2 | 25.3 | top |  |
| 31 | Ogre Forged Hauberk (18530) | 24.6 |  |  |  | 24.6 | 24.8 | 25.2 | top, guide |  |
| 32 | Magister's Robes (16688) | 21.2 |  |  | 2.5 | 23.7 | 24.5 | 23.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ironfeather Breastplate (15066) | 17.1 |  |  | 4.1 | 21.2 | 21.9 | 20.9 | set partner |  |
| 43 | Beaststalker's Tunic (16674) | 18.5 |  |  | 2.3 | 20.8 | 21.4 | 21.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Stormshroud Armor (15056) | 19.2 |  |  | 0.9 | 20.1 | 20.1 | 21.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 47 | Devout Robe (16690) | 17.4 |  |  | 2.5 | 19.8 | 20.8 | 19.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Spiritcaller Breastplate (280950) | 18.5 |  |  | 1.1 | 19.6 | 20.5 | 19.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 57 | Wildheart Vest (16706) | 14.2 |  |  | 4.8 | 19.0 | 20.0 | 18.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Bloodmail Hauberk (14611) | 14.9 |  |  | 4.2 | 19.0 | 19.2 | 18.9 | set partner |  |
| 68 | Dreadmist Robe (16700) | 15.3 |  |  | 2.5 | 17.7 | 18.4 | 17.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 136 | Defias Enforcer's Chest (287020) | 14.1 |  |  |  | 14.1 | 14.1 | 14.4 | unvalued: set not in the sim |  |
| 228 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (34 of 1504 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 7.5 |  |  |  | 7.5 | 33.6 | 6.3 | top |  |
| 2 | Kindred Bands (278499) | 13.2 |  |  |  | 13.2 | 31.0 | 12.5 | top |  |
| 3 | Dreamsap Wristguards (278542) | 12.2 |  |  |  | 12.2 | 29.8 | 11.1 | top |  |
| 4 | Moonwake Bands (278210) | 7.8 |  |  |  | 7.8 | 25.2 | 6.8 | top |  |
| 5 | Vambraces of Echoing Stone (279494) | 23.0 |  |  |  | 23.0 | 22.8 | 23.4 | top, current | yes |
| 6 | Stillwind's Bindings (278502) | 5.7 |  |  |  | 5.7 | 23.2 | 5.0 | top |  |
| 7 | Black Court Bindings (279047) | 5.8 |  |  |  | 5.8 | 22.9 | 4.9 | top |  |
| 8 | Slashclaw Bracers (13211) | 3.7 |  |  |  | 3.7 | 21.3 | 2.8 | top, guide |  |
| 9 | Blackmist Armguards (12966) | 3.5 |  |  |  | 3.5 | 20.7 | 2.5 | top, guide |  |
| 10 | Time-Forgotten Bindings (287041) | 1.2 |  |  |  | 1.2 | 18.7 | 0.3 | top |  |
| 11 | Bracers of Unending Watch (278978) | 18.4 |  |  |  | 18.4 | 18.3 | 18.5 | top |  |
| 12 | Snowdrift Bindings (278321) | 18.0 |  |  |  | 18.0 | 18.4 | 18.1 | top |  |
| 13 | Bracers of Natural Order (278458) | 18.0 |  |  |  | 18.0 | 17.8 | 18.0 | top |  |
| 14 | Wildheart Bracers (16714) | 12.2 |  |  | 4.8 | 17.1 | 17.3 | 17.0 | top, guide: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Bands of The Five Thunders (227017) | 13.3 |  |  | 3.1 | 16.5 | 16.3 | 16.4 | top, guide |  |
| 16 | Bindings of Elements (16671) | 7.5 |  |  | 3.0 | 10.5 | 16.1 | 10.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Bindings of The Five Thunders (227001) | 12.3 |  |  | 3.1 | 15.4 | 15.4 | 15.3 | top |  |
| 18 | Bracers of Elsewhere (278943) | 15.3 |  |  |  | 15.3 | 15.0 | 15.3 | top |  |
| 19 | Bracers of the Unmade King (280208) | 14.3 |  |  |  | 14.3 | 14.2 | 14.3 | top |  |
| 20 | Dryad's Wrist Bindings (19595) | 14.0 |  |  |  | 14.0 | 14.0 | 13.9 | top |  |
| 21 | Windtalker's Wristguards (19582) | 13.9 |  |  |  | 13.9 | 13.9 | 13.8 | top, guide |  |
| 22 | Tranquil Wristguards (279256) | 13.8 |  |  |  | 13.8 | 13.7 | 13.7 | top, guide |  |
| 23 | Stormroot Bindings (278213) | 13.0 |  |  |  | 13.0 | 12.9 | 12.9 | top |  |
| 24 | Sky-Shorn Bracers (278473) | 12.1 |  |  |  | 12.1 | 12.7 | 12.3 | top |  |
| 25 | Magister's Bindings (16683) | 9.6 |  |  | 2.5 | 12.0 | 12.4 | 11.9 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Spitfire Bracers (20481) | 11.8 |  |  |  | 11.8 | 12.2 | 11.8 | top |  |
| 27 | Dryad's Wrist Bindings (19596) | 12.0 |  |  |  | 12.0 | 11.9 | 11.9 | top |  |
| 29 | Forest Stalker's Bracers (19587) | 11.6 |  |  |  | 11.6 | 11.6 | 11.9 | top, guide |  |
| 30 | Bracers of The Five Thunders (227009) | 8.2 |  |  | 3.1 | 11.3 | 11.8 | 11.2 | set partner |  |
| 31 | Windtalker's Wristguards (19583) | 11.7 |  |  |  | 11.7 | 11.7 | 11.7 | top |  |
| 33 | Dreadmist Bracers (16703) | 8.6 |  |  | 2.5 | 11.0 | 11.4 | 10.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Devout Bracers (16697) | 6.8 |  |  | 2.5 | 9.2 | 9.7 | 9.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Beaststalker's Bindings (16681) | 4.8 |  |  | 2.3 | 7.1 | 7.3 | 7.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Shadowcraft Bracers (16710) | 4.8 |  |  | 2.3 | 7.1 | 7.3 | 7.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (43 of 1775 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 23.0 |  |  |  | 23.0 | 55.8 | 21.3 | top |  |
| 2 | Spiritcaller Grips (280952) | 21.6 |  |  | 5.5 | 27.1 | 44.2 | 26.1 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 3 | Legionmaster's Handgrips (278988) | 23.9 |  |  |  | 23.9 | 44.0 | 23.2 | top |  |
| 4 | Spiritcaller Grips (273933) | 18.5 |  |  | 5.5 | 24.1 | 39.4 | 23.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 5 | Thunderwake Handguards (278510) | 15.2 |  |  |  | 15.2 | 39.3 | 13.8 | top |  |
| 6 | Spiritcaller Gloves (280958) | 15.8 |  |  | 1.9 | 17.7 | 35.5 | 16.6 | top, guide: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Gauntlets of The Five Thunders (227006) | 14.3 |  |  | 3.1 | 17.4 | 35.1 | 16.4 | top |  |
| 8 | Starbreaker Gauntlets (278496) | 34.0 |  |  |  | 34.0 | 33.7 | 34.4 | top |  |
| 9 | Gloves of Distant Self (278971) | 33.7 |  |  |  | 33.7 | 33.7 | 34.3 | top |  |
| 10 | Gloves of Bitter Service (278464) | 16.0 |  |  |  | 16.0 | 34.1 | 15.1 | top |  |
| 11 | Skyfury Gauntlets (20133) | 16.3 |  |  |  | 16.3 | 33.3 | 15.8 | top, guide |  |
| 12 | Spiritcaller Gloves (276539) | 13.6 |  |  | 1.9 | 15.5 | 31.5 | 14.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 13 | Mirewoven Mitts (278413) | 9.7 |  |  |  | 9.7 | 31.0 | 8.4 | top |  |
| 14 | Voone's Vice Grips (13963) | 4.3 |  |  |  | 4.3 | 30.3 | 3.0 | top, guide |  |
| 15 | Gauntlets of Elements (16672) | 9.9 |  |  | 3.0 | 12.9 | 29.1 | 11.9 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Stormshroud Gloves (21278) | 10.5 |  |  | 0.9 | 11.5 | 28.8 | 11.0 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 17 | Gloves of Unbound Thought (279485) | 28.3 |  |  |  | 28.3 | 28.5 | 28.6 | top |  |
| 18 | Storm Gauntlets (12632) | 8.3 | 2.3 |  |  | 10.7 | 27.6 | 9.7 | top |  |
| 19 | Dreadmist Wraps (16705) | 6.9 |  |  | 2.5 | 9.3 | 27.3 | 8.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Talons of the Iron Raven (279503) | 26.6 |  |  |  | 26.6 | 25.0 | 27.1 | top |  |
| 21 | Fists of The Five Thunders (227022) | 23.5 |  |  | 3.1 | 26.6 | 26.5 | 27.0 | top, guide |  |
| 22 | Longwatch Handguards (278205) | 25.6 |  |  |  | 25.6 | 26.2 | 26.3 | top |  |
| 23 | Bloodmail Gauntlets (14615) | 20.8 |  |  | 4.2 | 25.0 | 25.0 | 25.4 | top, guide |  |
| 26 | Gloves of Stolen Divinity (280209) | 23.2 |  |  |  | 23.2 | 23.2 | 23.9 | top |  |
| 27 | Grips of Influence (278552) | 22.7 |  |  |  | 22.7 | 22.4 | 22.6 | top |  |
| 29 | Gloves of Flourishing Grace (278407) | 21.6 |  |  |  | 21.6 | 21.8 | 22.0 | top |  |
| 30 | Gemcutter's Grips (278918) | 20.2 |  |  |  | 20.2 | 19.8 | 20.7 | top |  |
| 31 | Gordok's Gauntlets (18367) | 19.8 |  |  |  | 19.8 | 19.8 | 20.2 | top |  |
| 32 | Soulwake Gauntlets (278438) | 18.8 |  |  |  | 18.8 | 19.3 | 19.1 | top |  |
| 33 | Spiritcaller Gauntlets (280949) | 17.7 |  |  | 1.1 | 18.8 | 19.2 | 18.7 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Raider Handwraps (272097) | 18.5 |  |  |  | 18.5 | 19.1 | 18.4 | top |  |
| 35 | Brightspark Gloves (18387) | 18.6 |  |  |  | 18.6 | 19.1 | 19.0 | top |  |
| 37 | Gordok's Gloves (18368) | 18.1 |  |  |  | 18.1 | 18.5 | 18.6 | top, guide |  |
| 41 | Savage Gladiator Grips (11730) | 12.2 |  |  | 5.3 | 17.4 | 17.8 | 17.5 | set partner |  |
| 43 | Devilsaur Gauntlets (15063) | 16.2 |  |  | 0.9 | 17.1 | 16.8 | 17.5 | guide |  |
| 44 | Spiritcaller Gauntlets (273937) | 15.2 |  |  | 1.1 | 16.3 | 16.7 | 16.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 49 | Timbermaw Brawlers (19049) | 15.1 |  |  |  | 15.1 | 14.8 | 15.3 | guide |  |
| 57 | Magister's Gloves (16684) | 11.7 |  |  | 2.5 | 14.1 | 14.7 | 13.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Grasp of The Five Thunders (227014) | 10.6 |  |  | 3.1 | 13.7 | 14.4 | 13.5 | set partner |  |
| 75 | Beaststalker's Gloves (16676) | 10.7 |  |  | 2.3 | 13.1 | 13.8 | 13.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Wildheart Gloves (16717) | 8.0 |  |  | 4.8 | 12.8 | 13.6 | 12.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Shadowcraft Gloves (16712) | 9.7 |  |  | 2.3 | 12.1 | 12.3 | 12.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Gloves (16692) | 8.8 |  |  | 2.5 | 11.2 | 11.8 | 11.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1621 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 25.6 |  |  |  | 25.6 | 43.5 | 25.3 | top, current | yes |
| 2 | Wildkeeper's Cord (278204) | 15.2 |  |  |  | 15.2 | 41.2 | 13.7 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 24.4 |  |  |  | 24.4 | 37.9 | 23.6 | top |  |
| 4 | Girdle of The Five Thunders (227018) | 15.5 |  |  | 3.1 | 18.6 | 35.9 | 17.6 | top, guide |  |
| 5 | Lover's Guile (278965) | 13.9 |  |  |  | 13.9 | 34.6 | 13.0 | top |  |
| 6 | Waistband of Ala'ro (278320) | 17.1 |  |  |  | 17.1 | 34.4 | 16.1 | top |  |
| 7 | Webwoven Sash (278659) | 15.3 |  |  |  | 15.3 | 32.8 | 14.3 | top |  |
| 8 | Winterhide Cinch (278616) | 29.5 |  |  |  | 29.5 | 29.0 | 30.0 | top |  |
| 9 | Clutch of Andros (13956) | 11.7 |  |  |  | 11.7 | 29.5 | 10.6 | top, guide |  |
| 10 | Ban'thok Sash (11662) | 11.5 |  |  |  | 11.5 | 28.9 | 10.5 | top |  |
| 11 | Belt of the Archmage (18405) | 26.9 |  |  |  | 26.9 | 26.9 | 27.2 | top, guide |  |
| 12 | Belt of Faded Steps (278416) | 26.6 |  |  |  | 26.6 | 26.6 | 27.0 | top |  |
| 13 | Grovemender's Cinch (278392) | 26.5 |  |  |  | 26.5 | 26.7 | 26.8 | top |  |
| 14 | Girdle of Soothing Winds (278295) | 26.4 |  |  |  | 26.4 | 26.7 | 26.7 | top |  |
| 15 | Marksman's Girdle (22232) | 8.1 |  |  |  | 8.1 | 25.6 | 7.3 | top, guide |  |
| 16 | Cord of The Five Thunders (227008) | 22.0 |  |  | 3.1 | 25.2 | 25.3 | 25.5 | top |  |
| 17 | Defiler's Mail Girdle (20195) | 19.2 |  |  | 1.9 | 21.1 | 21.6 | 21.5 | top |  |
| 18 | Starcaller Cord (279489) | 21.5 |  |  |  | 21.5 | 21.3 | 21.5 | top |  |
| 19 | Defiler's Lizardhide Girdle (20171) | 19.2 |  |  | 1.1 | 20.3 | 20.8 | 20.7 | top |  |
| 20 | Stormseeker's Girdle (272399) | 20.1 |  |  |  | 20.1 | 20.5 | 20.0 | top |  |
| 21 | Defiler's Cloth Girdle (20163) | 18.7 |  |  | 1.1 | 19.9 | 19.8 | 20.3 | top |  |
| 22 | Defiler's Chain Girdle (20150) | 17.6 |  |  | 1.9 | 19.5 | 19.2 | 19.9 | top |  |
| 23 | Defiler's Leather Girdle (20190) | 17.6 |  |  | 1.9 | 19.5 | 19.2 | 19.9 | top |  |
| 24 | Cincture of Possession (278428) | 19.8 |  |  |  | 19.8 | 19.7 | 19.8 | top |  |
| 25 | Cord of Elements (16673) | 16.4 |  |  | 3.0 | 19.4 | 19.8 | 19.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Girdle of Insight (18504) | 19.2 |  |  |  | 19.2 | 19.5 | 19.1 | top, guide |  |
| 27 | Bloodmail Belt (14614) | 15.0 |  |  | 4.2 | 19.2 | 19.3 | 19.3 | top |  |
| 28 | Sash of The Five Thunders (227010) | 15.4 |  |  | 3.1 | 18.5 | 19.0 | 18.5 | set partner |  |
| 29 | Ferocity of the Timbermaw (227805) | 18.6 |  |  |  | 18.6 | 18.2 | 18.8 | top |  |
| 30 | Windseeker's Belt (272410) | 18.7 |  |  |  | 18.7 | 17.9 | 18.8 | top, guide |  |
| 31 | Magister's Belt (16685) | 15.7 |  |  | 2.5 | 18.1 | 18.5 | 18.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Warpwood Binding (18393) | 17.2 |  |  |  | 17.2 | 17.4 | 17.7 | guide |  |
| 37 | Wildheart Belt (16716) | 11.9 |  |  | 4.8 | 16.7 | 17.3 | 16.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Devout Belt (16696) | 13.5 |  |  | 2.5 | 16.0 | 16.7 | 15.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Dreadmist Belt (16702) | 13.1 |  |  | 2.5 | 15.6 | 16.0 | 15.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Beaststalker's Belt (16680) | 13.0 |  |  | 2.3 | 15.4 | 15.8 | 15.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Verek's Leash (22242) | 15.3 |  |  |  | 15.3 | 15.2 | 15.4 | guide |  |
| 49 | Might of the Timbermaw (19044) | 15.1 |  |  |  | 15.1 | 14.8 | 15.3 | guide |  |
| 85 | Shadowcraft Belt (16713) | 9.7 |  |  | 2.3 | 12.1 | 12.3 | 12.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (44 of 2006 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 24.5 |  |  |  | 24.5 | 52.2 | 22.9 | top |  |
| 2 | Dreadspun Legwraps (278934) | 25.3 |  |  |  | 25.3 | 51.1 | 24.3 | top |  |
| 3 | Moonscribe Trousers (278520) | 29.7 |  |  |  | 29.7 | 47.4 | 28.6 | top |  |
| 4 | Leggings of the White Summit (278319) | 22.0 |  |  |  | 22.0 | 44.0 | 21.2 | top |  |
| 5 | Miststalker Leggings (278414) | 40.8 |  |  |  | 40.8 | 40.4 | 41.6 | top |  |
| 6 | Overgrowth Leggings (279516) | 23.9 |  |  |  | 23.9 | 41.3 | 22.9 | top |  |
| 7 | Spiritcaller Leggings (280954) | 34.7 |  |  | 5.5 | 40.2 | 40.0 | 40.6 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 8 | Outrider's Chain Leggings (22673) | 21.7 |  |  |  | 21.7 | 39.4 | 21.6 | top |  |
| 9 | Kilt of The Five Thunders (227005) | 18.5 |  |  | 3.1 | 21.6 | 39.3 | 20.5 | top |  |
| 10 | Spiritcaller Leggings (273932) | 30.0 |  |  | 5.5 | 35.6 | 35.3 | 36.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 11 | Leggings of Ancient Council (278443) | 35.2 |  |  |  | 35.2 | 35.0 | 35.8 | top |  |
| 12 | Ironfeather Leggings (252486) | 35.4 |  |  |  | 35.4 | 35.2 | 35.7 | top, guide |  |
| 13 | Prestor's Stride (278553) | 17.7 |  |  |  | 17.7 | 35.7 | 17.0 | top |  |
| 14 | Pristine Scorpid Leggings (252606) | 34.3 |  |  |  | 34.3 | 33.2 | 34.8 | top, guide |  |
| 15 | Blademaster Leggings (12963) | 16.2 |  |  |  | 16.2 | 33.2 | 15.7 | top, guide |  |
| 16 | Legguards of Bitter Cold (278611) | 32.4 |  |  |  | 32.4 | 32.3 | 32.7 | top |  |
| 17 | Leggings of Borrowed Flesh (278436) | 31.7 |  |  |  | 31.7 | 32.6 | 32.4 | top |  |
| 18 | Kilt of Eternal Devotion (278967) | 31.8 |  |  |  | 31.8 | 32.5 | 31.9 | top |  |
| 19 | Magister's Leggings (16687) | 13.5 |  |  | 2.5 | 16.0 | 32.4 | 14.8 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Outrider's Lizardhide Pants (22741) | 31.8 |  |  |  | 31.8 | 32.1 | 31.8 | top |  |
| 22 | Outrider's Mail Leggings (22676) | 30.4 |  |  |  | 30.4 | 30.7 | 30.6 | top |  |
| 23 | Spiritcaller Pants (280947) | 27.1 |  |  | 1.1 | 28.2 | 29.0 | 28.3 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 24 | Cabochon-Stitched Leggings (278663) | 28.5 |  |  |  | 28.5 | 28.3 | 28.8 | top |  |
| 26 | Spiritcaller Kilt (280960) | 25.6 |  |  | 1.9 | 27.5 | 27.5 | 27.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 28 | Legplates of The Five Thunders (227020) | 23.9 |  |  | 3.1 | 27.0 | 26.9 | 26.9 | top, guide |  |
| 29 | Red Dragonscale Leggings (252603) | 26.3 |  |  |  | 26.3 | 26.8 | 26.2 | top |  |
| 30 | Dusksong Dungarees (278294) | 25.5 |  |  |  | 25.5 | 25.1 | 26.5 | top |  |
| 31 | Chaps of Faded Reverie (278408) | 25.9 |  |  |  | 25.9 | 26.3 | 25.7 | top |  |
| 32 | Spiritcaller Pants (273936) | 24.0 |  |  | 1.1 | 25.1 | 25.8 | 25.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Legwraps of Gathering Flame (278970) | 25.4 |  |  |  | 25.4 | 25.6 | 25.7 | top |  |
| 34 | Defias Enforcer's Legguards (276746) | 7.3 |  |  |  | 7.3 | 24.8 | 6.6 | unvalued: set not in the sim |  |
| 36 | Bloodmail Legguards (14612) | 19.9 |  |  | 4.2 | 24.1 | 24.3 | 24.2 | guide |  |
| 38 | Spiritcaller Kilt (276538) | 21.8 |  |  | 1.9 | 23.7 | 23.7 | 23.7 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 39 | Wildheart Kilt (16719) | 18.1 |  |  | 4.8 | 23.0 | 23.3 | 22.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Devilsaur Leggings (15062) | 20.4 |  |  | 0.9 | 21.3 | 20.9 | 21.8 | guide |  |
| 49 | Stormshroud Pants (15057) | 19.2 |  |  | 0.9 | 20.1 | 20.1 | 21.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 50 | Kilt of Elements (16668) | 17.3 |  |  | 3.0 | 20.3 | 20.9 | 20.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Beaststalker's Pants (16678) | 17.7 |  |  | 2.3 | 20.1 | 20.8 | 20.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Warbear Woolies (15065) | 19.9 |  |  |  | 19.9 | 19.5 | 20.2 | guide |  |
| 75 | Leggings of The Five Thunders (227012) | 14.3 |  |  | 3.1 | 17.4 | 18.1 | 17.1 | set partner |  |
| 80 | Dreadmist Leggings (16699) | 14.1 |  |  | 2.5 | 16.6 | 17.3 | 16.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Savage Gladiator Leggings (11728) | 11.8 |  |  | 5.3 | 17.1 | 17.0 | 17.3 | set partner |  |
| 95 | Devout Skirt (16694) | 13.2 |  |  | 2.5 | 15.7 | 16.5 | 15.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 139 | Shadowcraft Pants (16709) | 8.9 |  |  | 2.3 | 11.2 | 11.8 | 11.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 1688 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 16.7 |  |  |  | 16.7 | 50.0 | 14.7 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 18.9 |  |  |  | 18.9 | 40.4 | 17.9 | top |  |
| 3 | Shriekstep Slippers (278463) | 13.4 |  |  |  | 13.4 | 36.3 | 12.1 | top |  |
| 4 | Spiritcaller Treads (280953) | 30.0 |  |  | 5.5 | 35.6 | 35.2 | 36.0 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 5 | Bloodmail Boots (14616) | 13.7 |  |  | 4.2 | 17.9 | 35.3 | 17.0 | top, guide |  |
| 6 | Spiritcaller Treads (273935) | 26.6 |  |  | 5.5 | 32.2 | 31.9 | 32.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 7 | Kayser's Boots of Precision (22231) | 12.7 |  |  |  | 12.7 | 30.5 | 11.7 | top, guide |  |
| 8 | Grovewalker Treads (278211) | 12.4 |  |  |  | 12.4 | 29.7 | 11.7 | top |  |
| 9 | Ashleaf Treads (278409) | 9.2 |  |  |  | 9.2 | 29.7 | 8.1 | top |  |
| 10 | Greaves of Withering Despair (22240) | 11.1 |  |  |  | 11.1 | 28.5 | 10.1 | top, guide |  |
| 11 | Windreaver Greaves (13967) | 9.6 |  |  |  | 9.6 | 27.2 | 8.9 | top, guide |  |
| 12 | Phasewalkers (278301) | 25.7 |  |  |  | 25.7 | 25.4 | 25.7 | top |  |
| 13 | Footpads of Secret Trysts (278966) | 24.3 |  |  |  | 24.3 | 24.7 | 24.5 | top |  |
| 14 | Treads of The Five Thunders (227023) | 19.0 |  |  | 3.1 | 22.1 | 22.0 | 22.0 | top, guide |  |
| 15 | Slippers of The Five Thunders (227007) | 18.3 |  |  | 3.1 | 21.5 | 21.8 | 21.3 | top |  |
| 16 | Footwraps of Serenity (278455) | 21.0 |  |  |  | 21.0 | 21.6 | 21.2 | top |  |
| 17 | Flickerstep Treads (278937) | 21.3 |  |  |  | 21.3 | 21.3 | 21.2 | top |  |
| 18 | Sayaadstep Sandals (278556) | 20.1 |  |  |  | 20.1 | 20.9 | 19.9 | top |  |
| 19 | Spiritcaller Boots (280959) | 18.8 |  |  | 1.9 | 20.8 | 20.6 | 20.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 20 | Footpads of Final Judgment (278976) | 19.4 |  |  |  | 19.4 | 19.5 | 19.3 | top |  |
| 21 | Stillwater Striders (278930) | 17.9 |  |  |  | 17.9 | 18.2 | 18.6 | top |  |
| 22 | Legionstriders (278266) | 18.5 |  |  |  | 18.5 | 18.4 | 18.5 | top |  |
| 23 | Spiritcaller Boots (276541) | 16.5 |  |  | 1.9 | 18.4 | 18.2 | 18.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 24 | Pulsewalker Boots (278919) | 17.3 |  |  |  | 17.3 | 17.5 | 18.0 | top |  |
| 25 | Foreststalker Treads (278480) | 16.3 |  |  |  | 16.3 | 16.5 | 17.0 | top |  |
| 26 | Footwraps of the Fallen Watch (278254) | 16.5 |  |  |  | 16.5 | 16.8 | 16.3 | top |  |
| 27 | Dragonrider Boots (18102) | 16.4 |  |  |  | 16.4 | 16.5 | 16.4 | top |  |
| 29 | Greaves of The Five Thunders (227015) | 11.9 |  |  | 3.1 | 15.0 | 15.7 | 14.7 | set partner |  |
| 30 | Spiritcaller Greaves (280945) | 14.1 |  |  | 1.1 | 15.2 | 15.6 | 15.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 31 | Magister's Boots (16682) | 12.5 |  |  | 2.5 | 14.9 | 15.5 | 14.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Savage Gladiator Greaves (11731) | 9.4 |  |  | 5.3 | 14.6 | 14.6 | 14.8 | set partner |  |
| 39 | Shadowcraft Boots (16711) | 7.0 |  |  | 2.3 | 9.3 | 14.7 | 9.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Spiritcaller Greaves (273939) | 12.0 |  |  | 1.1 | 13.1 | 13.5 | 12.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 57 | Wildheart Boots (16715) | 7.8 |  |  | 4.8 | 12.6 | 13.2 | 12.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Boots of Elements (16670) | 9.7 |  |  | 3.0 | 12.7 | 12.9 | 12.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Defiler's Lizardhide Boots (20167) | 10.8 |  |  | 1.1 | 12.0 | 12.1 | 12.0 | set partner |  |
| 90 | Defiler's Chain Greaves (20154) | 9.3 |  |  | 1.9 | 11.2 | 11.6 | 11.4 | set partner |  |
| 91 | Defiler's Mail Greaves (20199) | 9.3 |  |  | 1.9 | 11.2 | 11.6 | 11.4 | set partner |  |
| 94 | Scalegut Treaders (275618) | 11.5 |  |  |  | 11.5 | 11.2 | 11.6 | guide |  |
| 96 | Devout Sandals (16691) | 8.3 |  |  | 2.5 | 10.8 | 11.5 | 10.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Beaststalker's Boots (16675) | 8.4 |  |  | 2.3 | 10.8 | 11.1 | 11.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Dreadmist Sandals (16704) | 8.3 |  |  | 2.5 | 10.7 | 11.0 | 10.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Defiler's Cloth Boots (20159) | 9.5 |  |  | 1.1 | 10.6 | 10.6 | 10.5 | set partner |  |
| 123 | Defiler's Leather Boots (20186) | 7.6 |  |  | 1.9 | 9.5 | 9.5 | 9.7 | set partner |  |
| 150 | Stormcloth Boots (10039) | 6.9 |  |  |  | 6.9 | 6.5 | 6.9 | unvalued: set not in the sim |  |
| 157 | Defias Enforcer's Prowlers (287021) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | unvalued: set not in the sim |  |

## finger (37 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 14.1 |  |  |  | 14.1 | 41.6 | 12.8 | top, current | yes |
| 2 | Signet of Darkhallow (278981) | 15.6 |  |  |  | 15.6 | 36.1 | 14.4 | top |  |
| 3 | Gloomrunner's Ring (278426) | 5.6 |  |  |  | 5.6 | 31.7 | 4.3 | top |  |
| 4 | Don Julio's Band (19325) | 13.8 |  |  |  | 13.8 | 31.0 | 13.3 | top, guide |  |
| 5 | Channeler's Ring (272406) | 12.5 |  |  |  | 12.5 | 30.1 | 11.5 | top, guide |  |
| 6 | Ring of Last Light (278311) | 16.4 |  |  |  | 16.4 | 30.0 | 16.1 | top |  |
| 7 | Band of the Bound Wyrm (278395) | 7.4 |  |  |  | 7.4 | 29.6 | 6.2 | top |  |
| 8 | Warden's Signet of Ferocity (275981) | 8.9 |  |  |  | 8.9 | 25.9 | 8.0 | top, guide |  |
| 9 | Ring of Violet Diamonds (278921) | 25.7 |  |  |  | 25.7 | 24.7 | 25.8 | top, current | yes |
| 10 | Ring of Demonic Guile (18314) | 7.4 |  |  |  | 7.4 | 25.0 | 6.4 | top, guide |  |
| 11 | Watcher's Signet of Ferocity (275976) | 8.0 |  |  |  | 8.0 | 25.0 | 7.0 | top |  |
| 12 | Loop of Lingering Echoes (278433) | 23.6 |  |  |  | 23.6 | 23.5 | 24.0 | top |  |
| 13 | Tracker's Signet of Ferocity (275972) | 6.6 |  |  |  | 6.6 | 23.6 | 5.6 | top |  |
| 14 | Rune Band of Wizardry (22339) | 6.3 |  |  |  | 6.3 | 23.3 | 5.4 | top, guide |  |
| 15 | Cutthroat's Signet (272408) | 5.4 |  |  |  | 5.4 | 22.9 | 4.6 | top, guide |  |
| 16 | Blackstone Ring (17713) | 5.6 |  |  |  | 5.6 | 22.7 | 4.7 | top, guide |  |
| 17 | Initiate's Signet of Ferocity (275968) | 5.6 |  |  |  | 5.6 | 22.7 | 4.7 | top |  |
| 18 | Tarnished Elven Ring (18500) | 4.1 |  |  |  | 4.1 | 21.5 | 3.3 | top |  |
| 19 | Venomvessel Ring (280015) | 1.6 |  |  |  | 1.6 | 20.9 | 0.5 | top, guide |  |
| 20 | Dragonslayer's Signet (18403) | 18.7 |  |  |  | 18.7 | 18.9 | 19.1 | top |  |
| 21 | Nighthunt Signet (278547) | 17.7 |  |  |  | 17.7 | 17.6 | 17.8 | top |  |
| 22 | Ring of Feral Hunger (279512) | 17.6 |  |  |  | 17.6 | 17.3 | 17.5 | top |  |
| 23 | Band of the Better Half (284716) | 17.1 |  |  |  | 17.1 | 15.9 | 17.3 | top, guide |  |
| 24 | Warden's Signet of Brilliance (275982) | 16.6 |  |  |  | 16.6 | 16.3 | 17.0 | top |  |
| 27 | Watcher's Signet of Brilliance (275977) | 15.8 |  |  |  | 15.8 | 15.5 | 16.2 | top |  |
| 28 | Don Rodrigo's Band (21563) | 14.2 |  |  |  | 14.2 | 14.0 | 14.7 | top |  |
| 29 | Don Mauricio's Band of Domination (22433) | 14.1 |  |  |  | 14.1 | 13.9 | 14.6 | top |  |
| 30 | Tracker's Signet of Brilliance (275973) | 13.7 |  |  |  | 13.7 | 13.5 | 14.1 | top |  |
| 31 | Amalgam's Band (22326) | 13.6 |  |  |  | 13.6 | 13.8 | 14.0 | top, guide |  |
| 32 | Initiate's Signet of Brilliance (275969) | 12.9 |  |  |  | 12.9 | 12.7 | 13.3 | top |  |
| 33 | Seal of Rivendare (13345) | 12.9 |  |  |  | 12.9 | 13.2 | 12.8 | top |  |
| 34 | Eye of Orgrimmar (12545) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 35 | Jereman's Bauble (275738) | 12.8 |  |  |  | 12.8 | 13.0 | 12.7 | top |  |
| 37 | Painweaver Band (13098) | 12.4 |  |  |  | 12.4 | 12.3 | 12.8 | top, guide |  |
| 39 | The Uncertain Circle (278945) | 12.4 |  |  |  | 12.4 | 12.0 | 12.8 | top |  |
| 40 | Engraved Band (260219) | 12.5 |  |  |  | 12.5 | 12.5 | 12.6 | guide |  |
| 149 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |

## trinket (63 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 1.1 | 2.5 |  |  | 3.6 | 24.4 | 2.5 | top, current | yes |
| 2 | Smolderweb's Eye (13213) | 0.9 |  |  |  | 0.9 | 18.2 | 0.0 | top, guide |  |
| 3 | Heart of Wyrmthalak (22321) | 0.0 | 17.9 |  |  | 17.9 | 17.9 | 17.9 | top, current | yes |
| 4 | Rune of the Guard Captain (19120) | 3.9 |  |  |  | 3.9 | 15.9 | 3.3 | top, guide |  |
| 5 | Blackhand's Breadth (13965) | 9.6 | 4.7 |  |  | 14.3 | 14.3 | 14.8 | top, guide |  |
| 6 | Darkmoon Card: Maelstrom (19289) | 0.0 | 13.9 |  |  | 13.9 | 13.9 | 13.9 | top, guide |  |
| 7 | Hand of Justice (11815) | 2.8 | 10.5 |  |  | 13.3 | 13.2 | 13.4 | top, guide |  |
| 8 | Cannonball Runner (13382) | 0.5 | 3.2 |  |  | 3.7 | 12.4 | 3.2 | top, guide |  |
| 9 | Eye of the Beast (13968) | 9.6 | 0.9 |  |  | 10.5 | 10.5 | 10.9 | top |  |
| 10 | Inverted Stopwatch (278975) | 10.0 |  |  |  | 10.0 | 9.8 | 10.2 | top |  |
| 11 | Jewel of the Guard Captain (270225) | 8.1 |  |  |  | 8.1 | 7.9 | 8.3 | top, guide |  |
| 12 | Behemoth Bones (280065) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top, guide |  |
| 13 | Weakness Analyzer (272438) | 7.4 | 0.2 |  |  | 7.6 | 7.3 | 7.7 | top, guide |  |
| 14 | Royal Seal of Eldre'Thalas (18471) | 7.4 |  |  |  | 7.4 | 7.1 | 7.4 | top |  |
| 15 | Adaptive Combat Assistant (272437) | 7.3 | -0.3 |  |  | 7.0 | 6.3 | 7.2 | top, guide |  |
| 16 | Counterattack Lodestone (18537) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top, guide |  |
| 17 | The Hanging Thread (278939) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top |  |
| 18 | Lucky Shovelnose Tuft (280060) | 6.3 |  |  |  | 6.3 | 6.3 | 6.1 | top, guide |  |
| 19 | Briarwood Reed (12930) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | top |  |
| 20 | Scalding Flamehoof (280074) | 5.8 |  |  |  | 5.8 | 6.0 | 5.8 | top, guide |  |
| 21 | Chained Essence of Eranikus (10455) | 0.0 | 5.9 |  |  | 5.9 | 5.9 | 5.9 | top, guide |  |
| 22 | Infernal Lasso (219345) | 3.3 | 2.5 |  |  | 5.8 | 5.6 | 5.8 | top |  |
| 23 | Vigilance Charm (18370) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | top, guide |  |
| 24 | Zarla's Snack Pouch (276744) | 4.5 |  |  |  | 4.5 | 4.3 | 4.5 | top |  |
| 31 | Smokey's Lighter (13171) | 0.0 | 2.6 |  |  | 2.6 | 2.6 | 2.6 | guide |  |
| 32 | Burst of Knowledge (11832) | 1.6 | 0.8 |  |  | 2.5 | 2.5 | 2.3 | guide |  |
| 40 | Flamebreak Talisman (280071) | 0.0 | 1.1 |  |  | 1.1 | 1.1 | 1.1 | guide |  |
| 41 | Ankh of Life (1713) | 0.7 |  |  |  | 0.7 | 1.1 | 0.6 | unvalued: unmodelled use |  |
| 46 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 58 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 118 | Mindtap Talisman (18371) | 1.2 | -14.4 |  |  | -13.1 | -13.1 | -13.2 | guide |  |

## mainhand (52 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chopper (278669) | 20.1 |  | -9.7 |  | 10.4 | 37.1 | 9.3 | top, top two-hand |  |
| 2 | Wyr'raendor, the Rotcleaver (278217) | 14.7 | 15.7 |  |  | 30.4 | 29.8 | 30.4 | top, top two-hand, current | yes |
| 3 | Abysswalker Greathammer (280206) | 13.7 | 15.5 | -1.5 |  | 27.7 | 27.1 | 27.7 | top, top two-hand |  |
| 4 | Worldspine Maul (278427) | 29.0 |  | -4.8 |  | 24.1 | 23.3 | 24.6 | top, top two-hand |  |
| 5 | Sorlandris, Branch of a Thousand Shapes (278477) | 25.6 |  | -27.3 |  | -1.7 | -1.3 | -1.4 | top, top two-hand |  |
| 6 | Parallax (278671) | 68.5 |  | -70.0 |  | -1.6 | -2.9 | -1.4 | top, top two-hand |  |
| 7 | Soulrip Staff (278229) | 70.2 | 0.5 | -73.2 |  | -2.5 | -3.9 | -1.7 | top, top two-hand |  |
| 8 | Flameslash Crescent (280056) | 25.2 |  | -54.5 |  | -29.4 | -3.6 | -30.4 | top, top two-hand, guide |  |
| 9 | Treant's Bane (18538) | 24.3 | 20.2 | -52.5 |  | -8.0 | -8.2 | -7.1 | top, top two-hand, guide |  |
| 10 | The Unstoppable Force (19323) | 28.3 |  | -37.1 |  | -8.8 | -9.2 | -7.9 | top, top two-hand, guide: unmodelled chance on hit |  |
| 11 | Forest Defender's Axe (279260) | 20.6 |  | -28.7 |  | -8.1 | -9.0 | -8.1 | top, top two-hand, guide |  |
| 12 | Gallowsbough (278664) | 57.6 |  | -66.5 |  | -8.9 | -9.2 | -8.4 | top |  |
| 13 | Brain Hacker (1263) | 9.6 | 13.6 | -39.3 |  | -16.1 | -16.1 | -15.7 | top, guide |  |
| 14 | Pylon Poker (287046) | 14.6 |  | -54.5 |  | -39.9 | -22.7 | -40.9 | top |  |
| 15 | Ironbark Staff (20220) | 63.8 |  | -88.5 |  | -24.7 | -26.0 | -23.9 | top |  |
| 16 | Stormcarver (250617) | 20.7 |  | -45.2 |  | -24.4 | -25.3 | -24.4 | top, guide |  |
| 17 | Ancient Verdict (278991) | 10.1 |  | -35.7 |  | -25.6 | -26.0 | -25.6 | top |  |
| 18 | The Blackrock Slicer (13285) | 0.0 | 24.0 | -50.3 |  | -26.3 | -26.3 | -26.3 | top, guide |  |
| 19 | Seeping Willow (12969) | 0.0 | 18.4 | -45.1 |  | -26.7 | -26.7 | -26.7 | top, guide |  |
| 20 | Arcanite Reaper (12784) | 14.5 |  | -41.5 |  | -26.9 | -27.6 | -26.9 | top, guide |  |
| 21 | Brutehammer of Magic (15267, suffix 990707) | 38.8 |  | -65.8 |  | -27.0 | -27.3 | -27.1 | top |  |
| 22 | Taran Icebreaker (2915) | 0.0 | 21.9 | -50.4 |  | -28.5 | -28.5 | -28.5 | top |  |
| 25 | Hammer of Thundering Hooves (280018) | 21.8 |  | -53.3 |  | -31.5 | -32.1 | -31.1 | guide |  |
| 27 | Hammer of the Titans (12796) | 7.6 |  | -41.6 |  | -34.0 | -34.3 | -34.0 | unvalued: unmodelled chance on hit |  |
| 32 | Bonecrusher (18420) | 22.8 |  | -62.4 |  | -39.6 | -40.2 | -39.2 | guide |  |
| 68 | Dark Iron Pulverizer (11608) | 0.0 |  | -64.9 |  | -64.9 | -64.9 | -64.9 | unvalued: unmodelled chance on hit |  |
| 79 | Spire of the Stoneshaper (12532) | 35.9 |  | -108.0 |  | -72.1 | -72.8 | -72.1 | unvalued: unmodelled use |  |
| 85 | Princess Theradras' Scepter (17766) | 0.0 |  | -74.7 |  | -74.7 | -74.7 | -74.7 | unvalued: unmodelled chance on hit |  |
| 88 | Ironfoe (11684) | 0.0 | 53.5 | -129.2 |  | -75.7 | -75.7 | -75.7 | top one-hand |  |
| 89 | Deathbringer (17068) | 0.0 | 8.4 | -85.6 |  | -77.1 | -77.1 | -77.1 | top one-hand |  |
| 91 | The Judge's Gavel (12528) | 0.0 |  | -79.4 |  | -79.4 | -79.4 | -79.4 | unvalued: unmodelled chance on hit |  |
| 92 | Enchanted Azsharite Felbane Staff (10698) | 9.4 |  | -89.3 |  | -79.9 | -80.3 | -79.9 | unvalued: unmodelled use |  |
| 93 | Deepscar Knucklebreaker (278555) | 9.0 |  | -90.3 |  | -81.3 | -81.5 | -81.1 | top one-hand |  |
| 97 | Dreadmire Hatchet (278227) | 6.1 |  | -90.0 |  | -83.9 | -84.2 | -83.9 | top one-hand |  |
| 102 | Bleakwood Hew (12769) | 5.6 |  | -91.1 |  | -85.5 | -85.7 | -85.5 | unvalued: unmodelled chance on hit |  |
| 111 | Bandalar's Grasp (278209) | 41.3 |  | -151.2 |  | -109.9 | -92.8 | -110.9 | top one-hand |  |
| 112 | Dark Iron Sunderer (11607) | 0.0 |  | -94.4 |  | -94.4 | -94.4 | -94.4 | unvalued: unmodelled chance on hit |  |
| 117 | Greenhammer (279261) | 3.5 |  | -119.6 |  | -116.1 | -98.8 | -117.0 | top one-hand |  |
| 118 | Stormwraith's Talon (278220) | 14.0 |  | -117.7 |  | -103.7 | -104.3 | -103.2 | top one-hand |  |
| 125 | Axe of the Deep Woods (811) | 0.0 | 12.6 | -120.0 |  | -107.4 | -107.4 | -107.4 | top one-hand |  |
| 129 | Frostbite (19103) | 7.6 |  | -117.3 |  | -109.7 | -110.0 | -109.7 | top one-hand |  |
| 130 | The Tangleclaw (278668) | 47.6 |  | -159.2 |  | -111.6 | -113.4 | -111.6 | top one-hand |  |
| 132 | Mass of McGowan (13006) | 5.1 |  | -120.7 |  | -115.6 | -115.8 | -115.6 | top one-hand |  |
| 140 | Demonfork (12621) | 0.0 |  | -126.4 |  | -126.4 | -126.4 | -126.4 | unvalued: unmodelled chance on hit |  |
| 167 | Eskhandar's Right Claw (18203) | 0.0 | 11.7 | -151.5 | 3.0 | -136.8 | -136.8 | -136.8 | set partner |  |
| 178 | Serenity (12781) | 0.0 |  | -143.5 |  | -143.5 | -143.5 | -143.5 | unvalued: unmodelled chance on hit |  |
| 231 | Hurd Smasher (13198) | 0.0 |  | -176.3 |  | -176.3 | -176.3 | -176.3 | unvalued: unmodelled chance on hit |  |
| 244 | Fist of the Damned (10804) | 0.0 |  | -184.2 |  | -184.2 | -184.2 | -184.2 | unvalued: unmodelled chance on hit |  |
| 251 | Fist of Stone (17733) | 0.3 |  | -187.8 |  | -187.5 | -187.4 | -187.6 | unvalued: unmodelled chance on hit |  |
| 252 | Fist of Stone (17943) | 0.0 |  | -187.5 |  | -187.5 | -187.5 | -187.5 | unvalued: unmodelled chance on hit |  |
| 281 | Enchanted Azsharite Felbane Dagger (10697) | 4.2 |  | -207.8 |  | -203.6 | -203.7 | -203.5 | unvalued: unmodelled use |  |
| 293 | Julie's Dagger (6660) | 0.0 |  | -212.7 |  | -212.7 | -212.7 | -212.7 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 15.0 |  |  |  | 15.0 | 32.2 | 14.0 | top, top shield |  |
| 2 | Observer's Shield (18485) | 8.8 |  |  |  | 8.8 | 26.5 | 7.8 | top, top shield |  |
| 3 | Scepter of Interminable Focus (22329) | 15.1 |  |  |  | 15.1 | 24.2 | 14.9 | top, top held |  |
| 4 | Cloud Stone (17737) | 5.3 |  |  |  | 5.3 | 19.3 | 4.5 | top, top held |  |
| 5 | Skull of Burning Shadows (13524) | 0.9 |  |  |  | 0.9 | 18.2 | 0.0 | top, top held |  |
| 6 | Ancient Cornerstone Grimoire (17067) | 17.0 |  |  |  | 17.0 | 17.1 | 16.8 | top, top held, unvalued: unmodelled use |  |
| 7 | Obsidian Bauble (18316) | 16.1 |  |  |  | 16.1 | 16.0 | 16.2 | top, top held |  |
| 8 | Rhombeard Protector (13205) | 13.3 |  |  |  | 13.3 | 13.6 | 13.1 | top, top shield |  |
| 9 | Evergreen Shield (279262) | 12.9 |  |  |  | 12.9 | 12.7 | 13.3 | top, top shield |  |
| 10 | Vial of Vile Liquid (284228) | 12.1 |  |  |  | 12.1 | 12.5 | 12.3 | top, top held |  |
| 11 | Despair's End (278405) | 11.9 |  |  |  | 11.9 | 12.0 | 11.8 | top, top held |  |
| 12 | Therazane's Touch (19315) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top, top held |  |
| 13 | Triumphant Shield of the Gorilla (15687, suffix 954) | 11.8 |  |  |  | 11.8 | 11.9 | 11.7 | top, top shield |  |
| 14 | High Councillor's Scepter of the Gorilla (15941, suffix 954) | 11.8 |  |  |  | 11.8 | 11.9 | 11.7 | top, top held |  |
| 15 | Master's Rod of the Gorilla (15942, suffix 954) | 11.8 |  |  |  | 11.8 | 11.9 | 11.7 | top, top held |  |
| 16 | Eternal Rod of the Gorilla (15989, suffix 954) | 11.8 |  |  |  | 11.8 | 11.9 | 11.7 | top, top held |  |
| 17 | Mercurial Guard of the Gorilla (10158, suffix 952) | 11.3 |  |  |  | 11.3 | 11.4 | 11.2 | top, top shield |  |
| 18 | Masterwork Shield of the Gorilla (10271, suffix 952) | 11.3 |  |  |  | 11.3 | 11.4 | 11.2 | top, top shield |  |
| 19 | Hyperion Shield of the Gorilla (10367, suffix 952) | 11.3 |  |  |  | 11.3 | 11.4 | 11.2 | top, top shield |  |
| 20 | Exalted Shield of the Gorilla (14982, suffix 952) | 11.3 |  |  |  | 11.3 | 11.4 | 11.2 | top, top shield |  |
| 21 | Tome of the Lost (22253) | 11.4 |  |  |  | 11.4 | 11.2 | 11.3 | top, top held |  |
| 22 | Tome of Knowledge (13385) | 11.1 |  |  |  | 11.1 | 11.3 | 11.2 | top |  |
| 23 | Spellbound Tome (18695) | 10.9 |  |  |  | 10.9 | 11.2 | 10.8 | top |  |
| 24 | Demon Guard of the Gorilla (10366, suffix 951) | 10.7 |  |  |  | 10.7 | 10.8 | 10.7 | top shield |  |
| 27 | Heroic Guard of the Gorilla (15887, suffix 951) | 10.7 |  |  |  | 10.7 | 10.8 | 10.7 | top shield |  |
| 34 | Book of the Dead (13353) | 9.7 |  |  |  | 9.7 | 10.4 | 9.6 | unvalued: unmodelled use |  |
| 112 | Testament of Hope (13315) | 2.8 |  |  |  | 2.8 | 2.8 | 2.7 | unvalued: unmodelled use |  |
| 148 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -1.0 |  |  |  | -1.0 | -0.6 | -1.3 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | top, guide |  |
| 3 | Burning Totem (272433) | 0.0 | 2.0 |  |  | 2.0 | 2.0 | 2.0 | top, guide |  |
| 4 | Totem of Thunder (228176) | 0.0 | 0.9 |  |  | 0.9 | 0.9 | 0.9 | top |  |
| 5 | Totem of Elders (278963) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | top |  |
| 6 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


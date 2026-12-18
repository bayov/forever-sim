# Shortlist: enh

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c1537191ffb5db653d78`, in 46s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.7% (below 8% hit).

Final set: hit 7.7% (below 8% hit).

Weights per point (the six largest):

- current: Expertise 9.9531, Crit 9.5422, MeleeHaste 6.4007, Hit 2.9163, SpellPenetration 0.9619, SpellHaste 0.6475
- below 8% hit: Hit 18.9065, Crit 10.3109, Expertise 9.4054, MeleeHaste 6.6223, SpellPenetration 0.9129, Intellect 0.5805
- above 8% hit: Expertise 10.1836, Crit 9.7789, MeleeHaste 6.3346, SpellPenetration 0.9696, Intellect 0.5400, Strength 0.4919

## head (39 of 1926 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 29.3 |  |  |  | 29.3 | 57.5 | 23.9 | top |  |
| 2 | Mask of the Unforgiven (13404) | 15.4 |  |  |  | 15.4 | 48.1 | 9.8 | top, guide |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 44.4 |  |  |  | 44.4 | 45.9 | 45.3 | top, current | yes |
| 4 | Crown of the Crescent Hunt (278302) | 21.9 |  |  |  | 21.9 | 45.2 | 18.3 | top |  |
| 5 | Crown of the Hollow Queen (278615) | 27.9 |  |  |  | 27.9 | 43.5 | 24.6 | top |  |
| 6 | Spiritcaller Headdress (280963) | 24.9 |  |  | 2.9 | 27.9 | 43.4 | 24.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Helm of the Murkwatch (278417) | 23.2 |  |  |  | 23.2 | 42.5 | 19.0 | top |  |
| 8 | Scarlet Executioner's Guise (284086) | 17.2 |  |  |  | 17.2 | 41.2 | 12.4 | top, guide |  |
| 9 | Black Dragonscale Helm (252605) | 37.7 |  |  |  | 37.7 | 40.6 | 37.3 | top, guide |  |
| 10 | Tempestwing Circlet (278280) | 38.9 |  |  |  | 38.9 | 40.4 | 38.4 | top |  |
| 11 | Spiritcaller Crown (280957) | 34.2 |  |  | 5.6 | 39.8 | 38.8 | 39.7 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Blue Dragonscale Helm (252604) | 23.4 |  |  |  | 23.4 | 39.2 | 20.1 | top, guide |  |
| 13 | Coif of The Five Thunders (227002) | 35.2 |  |  | 3.1 | 38.3 | 38.9 | 37.9 | top, guide |  |
| 14 | Hood of Twisted Renewal (278247) | 36.7 |  |  |  | 36.7 | 38.8 | 36.1 | top |  |
| 15 | Mask of Festering Madness (278237) | 17.1 |  |  |  | 17.1 | 38.0 | 14.0 | top |  |
| 16 | Face of The Five Thunders (227021) | 33.1 |  |  | 3.1 | 36.2 | 36.7 | 35.9 | top, guide |  |
| 17 | Chief Architect's Monocle (11839) | 16.7 |  |  |  | 16.7 | 33.1 | 13.1 | top |  |
| 18 | Spellweaver's Turban (22267) | 17.3 |  |  |  | 17.3 | 33.1 | 14.1 | top |  |
| 19 | Cap of the Scarlet Savant (12752) | 30.4 |  |  |  | 30.4 | 32.2 | 30.4 | top |  |
| 20 | Skyfury Helm (20134) | 30.7 |  |  |  | 30.7 | 32.0 | 30.4 | top, guide |  |
| 21 | Eye of Rend (12587) | 23.1 |  |  |  | 23.1 | 32.0 | 22.0 | guide |  |
| 23 | Phantomspeaker Mask (278450) | 29.0 |  |  |  | 29.0 | 30.3 | 28.2 | top |  |
| 24 | Crown of The Five Thunders (227013) | 24.7 |  |  | 3.1 | 27.8 | 29.1 | 27.1 | top |  |
| 25 | Helmet of Ten Storms (16947) | 27.6 |  |  |  | 27.6 | 28.9 | 26.9 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Cowl of Winter's Grace (278313) | 26.3 |  |  |  | 26.3 | 27.2 | 26.1 | top |  |
| 27 | Circlet of Preserved Moments (278940) | 26.6 |  |  |  | 26.6 | 26.5 | 26.0 | top |  |
| 29 | Coif of Elements (16667) | 22.1 |  |  | 3.0 | 25.1 | 25.5 | 24.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Helm of Latent Power (18807) | 24.0 |  |  |  | 24.0 | 25.0 | 23.5 | top |  |
| 33 | Magister's Crown (16686) | 21.5 |  |  | 2.5 | 23.9 | 24.2 | 23.2 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Wildheart Cowl (16720) | 17.6 |  |  | 4.7 | 22.3 | 23.0 | 21.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Dreadmist Mask (16698) | 19.5 |  |  | 2.5 | 22.0 | 22.4 | 21.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Devout Crown (16693) | 17.4 |  |  | 2.5 | 19.9 | 20.5 | 18.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Spiritcaller Helmet (280951) | 16.7 |  |  | 1.1 | 17.8 | 18.6 | 16.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 64 | Beaststalker's Cap (16677) | 14.1 |  |  | 2.3 | 16.4 | 18.2 | 16.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Defias Enforcer's Mask (287019) | 16.8 |  |  |  | 16.8 | 15.9 | 17.0 | unvalued: set not in the sim |  |
| 115 | Shadowcraft Cap (16707) | 10.2 |  |  | 2.3 | 12.5 | 14.1 | 12.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Savage Gladiator Helm (11729) | 7.8 |  |  | 5.5 | 13.2 | 13.9 | 13.4 | set partner |  |
| 181 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 184 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hunter's Trophy (278980) | 8.5 |  |  |  | 8.5 | 34.9 | 4.0 | top |  |
| 2 | King's Covenant (278495) | 17.7 |  |  |  | 17.7 | 34.9 | 14.4 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 14.7 |  |  |  | 14.7 | 31.9 | 12.1 | top |  |
| 4 | Star of Mystaria (12103) | 8.2 |  |  |  | 8.2 | 29.3 | 4.0 | top, guide |  |
| 5 | Skywarden Pendant (278298) | 11.8 |  |  |  | 11.8 | 29.1 | 9.2 | top |  |
| 6 | Locket of Forbidden Love (279498) | 27.5 |  |  |  | 27.5 | 28.8 | 28.2 | top, current | yes |
| 7 | Gorget of Remorse (278475) | 20.4 |  |  |  | 20.4 | 27.3 | 19.4 | top |  |
| 8 | Nacreous Shell Necklace (22403) | 11.1 |  |  |  | 11.1 | 27.1 | 8.0 | top, guide |  |
| 9 | Horn of Ve'han (275736) | 3.8 |  |  |  | 3.8 | 24.6 | 0.0 | top, guide |  |
| 10 | Beads of Ogre Might (22150) | 8.4 |  |  |  | 8.4 | 24.1 | 5.5 | top, guide |  |
| 11 | Seed of Unreason (278271) | 22.8 |  |  |  | 22.8 | 23.4 | 22.8 | top |  |
| 12 | Pendant of Celerity (22340) | 6.1 |  |  |  | 6.1 | 22.8 | 3.3 | top, guide |  |
| 13 | Sentimental Locket (276740) | 6.3 |  |  |  | 6.3 | 22.2 | 3.4 | top, guide |  |
| 14 | Everstaring Abomination Eye (284097) | 3.3 |  |  |  | 3.3 | 19.5 | 0.2 | top |  |
| 15 | Shockseed Amulet (278546) | 18.6 |  |  |  | 18.6 | 18.9 | 18.9 | top |  |
| 16 | Eskhandar's Collar (18205) | 14.5 |  |  | 3.3 | 17.8 | 18.4 | 18.0 | top |  |
| 17 | Riptide Pendant (278933) | 17.9 |  |  |  | 17.9 | 18.3 | 18.1 | top |  |
| 18 | Great Bear's Mark (278323) | 15.8 |  |  |  | 15.8 | 15.1 | 16.1 | top |  |
| 19 | Mark of Fordring (15411) | 15.4 |  |  |  | 15.4 | 16.0 | 15.7 | top, guide |  |
| 20 | Lady Maye's Pendant (14558) | 15.3 |  |  |  | 15.3 | 15.3 | 14.8 | top, guide |  |
| 21 | Tempest Talisman (18317) | 14.1 |  |  |  | 14.1 | 15.1 | 14.1 | top |  |
| 22 | Jeweled Amulet of Cainwyn (1443) | 13.3 |  |  |  | 13.3 | 13.7 | 12.5 | top |  |
| 23 | Whisperchain Amulet (278453) | 12.8 |  |  |  | 12.8 | 13.5 | 13.1 | top |  |
| 24 | Emberfury Talisman (12929) | 12.0 |  |  |  | 12.0 | 12.7 | 12.3 | top |  |
| 25 | Beads of Ogre Mojo (22149) | 12.1 |  |  |  | 12.1 | 12.1 | 11.9 | top |  |
| 26 | Amulet of the Darkmoon (19491) | 11.0 |  |  |  | 11.0 | 12.1 | 11.3 | top, guide |  |
| 27 | Umbrinoth's Heart (278913) | 11.7 |  |  |  | 11.7 | 11.9 | 11.2 | top |  |
| 28 | Demon Worshipper's Necklace (287035) | 11.9 |  |  |  | 11.9 | 11.9 | 11.6 | top |  |
| 29 | Prismatic Pendant of the Gorilla (12048, suffix 952) | 11.1 |  |  |  | 11.1 | 11.1 | 10.9 | top |  |
| 94 | Lei of Lilies (1315) | 1.0 |  |  |  | 1.0 | 1.4 | 0.5 | unvalued: unmodelled use |  |

## shoulder (48 of 1637 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 22.5 |  |  |  | 22.5 | 55.7 | 16.2 | top |  |
| 2 | Deepburn Mantle (278946) | 24.6 |  |  |  | 24.6 | 48.9 | 20.5 | top |  |
| 3 | Pauldrons of the Hollow God (278431) | 24.2 |  |  |  | 24.2 | 48.2 | 19.3 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 23.5 |  |  |  | 23.5 | 45.7 | 18.9 | top |  |
| 5 | Skyhowl Spaulder (278959) | 25.5 |  |  |  | 25.5 | 40.8 | 22.4 | top |  |
| 6 | Spaulders of the King's Hunt (278410) | 17.8 |  |  |  | 17.8 | 36.9 | 14.5 | top |  |
| 7 | Spiritcaller Spaulders (280956) | 31.3 |  |  | 5.6 | 36.9 | 35.9 | 36.9 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 8 | Pauldrons of The Five Thunders (227003) | 17.5 |  |  | 3.1 | 20.6 | 36.4 | 17.4 | top, guide |  |
| 9 | Truestrike Shoulders (12927) | 9.8 |  |  |  | 9.8 | 33.6 | 5.5 | top, guide |  |
| 10 | Soulstealer Mantle (13374) | 15.3 |  |  |  | 15.3 | 31.7 | 11.9 | top |  |
| 11 | Hermit's Pauldron (275737) | 10.5 |  |  |  | 10.5 | 31.4 | 6.4 | top, guide |  |
| 12 | Wyrmhide Spaulders (12082) | 7.1 |  |  |  | 7.1 | 31.0 | 2.7 | top, guide |  |
| 13 | Twin Fang Mantle (278660) | 21.5 |  |  |  | 21.5 | 30.2 | 20.0 | top |  |
| 14 | Mantle of Malignant Ascension (279482) | 29.7 |  |  |  | 29.7 | 30.2 | 29.6 | top |  |
| 15 | Savage Gladiator Shoulders (277117) | 8.3 |  |  | 5.5 | 13.8 | 29.6 | 10.9 | top, guide |  |
| 16 | Spritewing Mantle (278263) | 28.3 |  |  |  | 28.3 | 29.3 | 28.0 | top |  |
| 17 | Spiritcaller Mantle (280962) | 25.2 |  |  | 2.9 | 28.1 | 28.8 | 28.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Spaulders of The Five Thunders (227019) | 24.4 |  |  | 3.1 | 27.4 | 26.7 | 27.4 | top, guide |  |
| 19 | Sunken Spaulders (278442) | 25.3 |  |  |  | 25.3 | 26.2 | 25.0 | top |  |
| 20 | Spaulders of Lost Paths (278421) | 8.7 |  |  |  | 8.7 | 25.9 | 6.0 | top |  |
| 21 | Death's Clutch (14503) | 15.5 |  |  |  | 15.5 | 25.8 | 13.7 | guide |  |
| 22 | Spiritcaller Mantle (276540) | 21.8 |  |  | 2.9 | 24.7 | 25.5 | 24.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 23 | Mantle of the Timbermaw (19050) | 23.9 |  |  |  | 23.9 | 24.5 | 23.8 | top, guide |  |
| 24 | Shroud of the Nathrezim (18720) | 22.0 |  |  |  | 22.0 | 23.1 | 21.6 | top |  |
| 25 | Spiritcaller Spaulders (273934) | 17.0 |  |  | 5.6 | 22.6 | 22.3 | 22.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 26 | Ironfeather Shoulders (15067) | 18.0 |  |  | 4.1 | 22.1 | 22.3 | 21.4 | top |  |
| 27 | Darkspear Shoulderguards (272958) | 21.8 |  |  |  | 21.8 | 22.0 | 21.2 | top |  |
| 28 | Defiler's Mail Pauldrons (20203) | 18.9 |  |  | 2.0 | 20.9 | 21.9 | 20.3 | top, guide |  |
| 30 | Darkspear Epaulets (272106) | 18.2 |  |  |  | 18.2 | 20.8 | 18.8 | guide |  |
| 31 | Darkspear Shoulderpads (272103) | 20.2 |  |  |  | 20.2 | 20.4 | 19.5 | top |  |
| 32 | Darkspear Shoulders (272104) | 20.2 |  |  |  | 20.2 | 20.4 | 19.5 | top |  |
| 34 | Defiler's Chain Pauldrons (20158) | 16.0 |  |  | 2.0 | 18.0 | 19.7 | 17.9 | set partner |  |
| 36 | Defiler's Lizardhide Shoulders (20175) | 17.4 |  |  | 1.3 | 18.7 | 19.4 | 18.6 | set partner |  |
| 37 | Wildheart Spaulders (16718) | 13.6 |  |  | 4.7 | 18.3 | 18.7 | 17.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Magister's Mantle (16689) | 15.7 |  |  | 2.5 | 18.2 | 18.4 | 17.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Devout Mantle (16695) | 14.1 |  |  | 2.5 | 16.6 | 17.1 | 15.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Defiler's Epaulets (20176) | 15.2 |  |  | 1.3 | 16.5 | 16.7 | 15.8 | set partner |  |
| 45 | Pauldrons of Elements (16669) | 13.2 |  |  | 3.0 | 16.2 | 16.4 | 15.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Spiritcaller Epaulets (280944) | 14.1 |  |  | 1.1 | 15.2 | 15.6 | 14.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 49 | Defiler's Leather Shoulders (20194) | 12.6 |  |  | 2.0 | 14.6 | 15.6 | 14.9 | set partner |  |
| 51 | Dreadmist Mantle (16701) | 13.0 |  |  | 2.5 | 15.5 | 15.5 | 15.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Shadowcraft Spaulders (16708) | 7.6 |  |  | 2.3 | 9.9 | 14.6 | 9.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Mantle of The Five Thunders (227011) | 11.0 |  |  | 3.1 | 14.1 | 14.5 | 13.4 | set partner |  |
| 77 | Spiritcaller Epaulets (273938) | 12.0 |  |  | 1.1 | 13.1 | 13.5 | 12.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 105 | Stormshroud Shoulders (15058) | 9.5 |  |  | 1.0 | 10.6 | 11.4 | 10.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 106 | Beaststalker's Mantle (16679) | 7.9 |  |  | 2.3 | 10.2 | 11.3 | 10.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 107 | Defias Enforcer's Shoulderpads (276741) | 11.1 |  |  |  | 11.1 | 11.3 | 11.3 | unvalued: set not in the sim |  |
| 178 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (31 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 16.1 |  |  | 3.3 | 19.3 | 36.0 | 16.7 | top |  |
| 2 | Astral Veil (278539) | 16.7 |  |  |  | 16.7 | 34.1 | 13.3 | top, current | yes |
| 3 | Omenfur Pelt (278962) | 9.6 |  |  |  | 9.6 | 31.6 | 6.0 | top |  |
| 4 | Arcanoweave Cloak (272411) | 14.0 |  |  |  | 14.0 | 29.8 | 10.9 | top, guide |  |
| 5 | Decayer's Drape (278270) | 14.3 |  |  |  | 14.3 | 29.7 | 11.5 | top |  |
| 6 | Cloak of the Unerring (278412) | 13.0 |  |  |  | 13.0 | 29.2 | 10.2 | top |  |
| 7 | Howler's Furs (272414) | 9.3 |  |  |  | 9.3 | 25.0 | 6.4 | top, guide |  |
| 8 | Regent's Veil (278550) | 6.3 |  |  |  | 6.3 | 22.2 | 3.4 | top |  |
| 9 | Cloak of the Verdant Conclave (278446) | 20.8 |  |  |  | 20.8 | 19.8 | 21.2 | top |  |
| 10 | Cloak of Flames (3475) | 2.9 |  |  |  | 2.9 | 18.9 | 0.0 | top |  |
| 11 | Stalwart Cloak (272415) | 2.9 |  |  |  | 2.9 | 18.9 | 0.0 | top |  |
| 12 | Sapphiron Drape (17078) | 18.4 |  |  |  | 18.4 | 18.6 | 18.3 | top |  |
| 13 | Cloak of Wild Majesty (280205) | 18.2 |  |  |  | 18.2 | 18.2 | 17.3 | top |  |
| 14 | Drape of the Black Thorn (278215) | 15.9 |  |  |  | 15.9 | 16.4 | 16.2 | top |  |
| 15 | Heliotrope Cloak (18496) | 15.2 |  |  |  | 15.2 | 16.1 | 15.2 | top, guide |  |
| 16 | Shroud of Bygone Thrones (278514) | 15.1 |  |  |  | 15.1 | 15.9 | 15.0 | top |  |
| 17 | Tattered Kirin Tor Cloak (286994) | 6.0 |  |  |  | 6.0 | 14.1 | 4.3 | top |  |
| 18 | Windserpent Scaled Cloak (284866) | 4.7 |  |  |  | 4.7 | 13.4 | 3.3 | top |  |
| 19 | Hide of the Wild (18510) | 11.4 |  |  |  | 11.4 | 11.3 | 11.2 | top |  |
| 20 | Royal Tribunal Cloak (13376) | 11.1 |  |  |  | 11.1 | 11.3 | 10.7 | top |  |
| 21 | Shroud of the Exile (15421) | 11.0 |  |  |  | 11.0 | 11.2 | 10.6 | top |  |
| 23 | Cloak of the Cosmos (18389) | 10.8 |  |  |  | 10.8 | 10.9 | 10.5 | top |  |
| 24 | Fel Cape (279269) | 10.1 |  |  |  | 10.1 | 10.9 | 10.4 | top |  |
| 25 | Master's Cloak of the Gorilla (10249, suffix 951) | 10.5 |  |  |  | 10.5 | 10.5 | 10.3 | top |  |
| 26 | Adventurer's Cape of the Gorilla (10258, suffix 951) | 10.5 |  |  |  | 10.5 | 10.5 | 10.3 | top |  |
| 27 | Masterwork Cape of the Gorilla (10267, suffix 951) | 10.5 |  |  |  | 10.5 | 10.5 | 10.3 | top |  |
| 28 | Supreme Cape of the Gorilla (15437, suffix 951) | 10.5 |  |  |  | 10.5 | 10.5 | 10.3 | top |  |
| 30 | Cape of the Black Baron (13340) | 9.3 |  |  |  | 9.3 | 10.2 | 9.6 | guide |  |
| 33 | Pale Moon Cloak (18734) | 5.3 |  |  |  | 5.3 | 9.9 | 4.4 | guide |  |
| 58 | Cloak of the Fleshborer (280062) | 8.6 |  |  |  | 8.6 | 9.2 | 8.4 | guide |  |
| 69 | Shroud of Domination (22337) | 8.3 |  |  |  | 8.3 | 8.0 | 8.4 | guide |  |

## chest (43 of 2524 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 28.9 |  |  |  | 28.9 | 63.0 | 23.9 | top |  |
| 2 | Robe of Withered Boughs (278236) | 25.0 |  |  |  | 25.0 | 56.6 | 18.9 | top |  |
| 3 | Vest of the Lightless Sky (278509) | 34.3 |  |  |  | 34.3 | 52.2 | 32.0 | top |  |
| 4 | Blightbark Hauberk (278251) | 24.6 |  |  |  | 24.6 | 50.3 | 19.2 | top |  |
| 5 | Ritualforged Breastplate (280210) | 31.1 |  |  |  | 31.1 | 46.5 | 27.9 | top |  |
| 6 | Dawn Armor (252483) | 24.3 |  |  |  | 24.3 | 43.7 | 22.2 | top, guide |  |
| 7 | Spiritcaller Armor (280955) | 37.0 |  |  | 5.6 | 42.5 | 42.9 | 42.3 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 8 | Robes of Dark Summons (280057) | 13.9 |  |  |  | 13.9 | 42.3 | 8.7 | top |  |
| 9 | Wildfang Chainmail (278544) | 22.7 |  |  |  | 22.7 | 40.7 | 19.6 | top |  |
| 10 | Breastplate of the Drowned Moon (278931) | 38.4 |  |  |  | 38.4 | 39.4 | 38.3 | top |  |
| 11 | Breastplate of Bloodthirst (12757) | 20.5 |  |  |  | 20.5 | 38.2 | 18.1 | top |  |
| 12 | Chain of the Dark Elder (278314) | 37.2 |  |  |  | 37.2 | 37.9 | 37.2 | top |  |
| 13 | Chain of The Five Thunders (227024) | 34.4 |  |  | 3.1 | 37.5 | 37.8 | 37.3 | top, guide |  |
| 14 | Tunic of the Restless (278449) | 13.7 |  |  |  | 13.7 | 36.7 | 10.4 | top |  |
| 15 | Starshaper Vestments (278307) | 36.2 |  |  |  | 36.2 | 36.6 | 36.0 | top |  |
| 16 | Cuirass of the Broken Oath (278275) | 33.1 |  |  |  | 33.1 | 36.5 | 33.4 | top |  |
| 17 | Furbolg Rib Protector (280084) | 10.8 |  |  |  | 10.8 | 36.2 | 6.7 | top |  |
| 18 | Spiritcaller Embrace (280961) | 30.4 |  |  | 2.9 | 33.3 | 34.2 | 32.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 19 | Savage Gladiator Chain (11726) | 26.6 |  |  | 5.5 | 32.1 | 33.9 | 32.7 | top, guide |  |
| 20 | Gloomhide Chestguard (278422) | 31.8 |  |  |  | 31.8 | 32.9 | 31.1 | top |  |
| 21 | Timbermaw Tunic (252484) | 31.5 |  |  |  | 31.5 | 32.9 | 32.0 | top, guide |  |
| 22 | Onyxia Scale Breastplate (15141) | 30.5 |  |  |  | 30.5 | 32.6 | 30.2 | top, guide |  |
| 23 | Vest of Unshackled Beasts (278541) | 30.1 |  |  |  | 30.1 | 29.7 | 29.7 | top |  |
| 24 | Vest of The Five Thunders (227004) | 26.2 |  |  | 3.1 | 29.3 | 29.5 | 28.4 | top, guide |  |
| 25 | Tunic of The Five Thunders (227016) | 24.5 |  |  | 3.1 | 27.6 | 28.8 | 27.0 | top |  |
| 26 | Shadowcraft Tunic (16721) | 11.4 |  |  | 2.3 | 13.7 | 28.6 | 11.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Ogre Forged Hauberk (18530) | 24.4 |  |  |  | 24.4 | 26.5 | 24.7 | top, guide |  |
| 28 | Tombstone Breastplate (13944) | 25.0 |  |  |  | 25.0 | 26.3 | 25.5 | top, guide |  |
| 29 | Cutthroat Chestguard (276739) | 10.2 |  |  |  | 10.2 | 25.9 | 7.3 | guide |  |
| 30 | Vest of Elements (16666) | 22.7 |  |  | 3.0 | 25.7 | 25.4 | 25.2 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Alanna's Embrace (13314) | 25.6 |  |  |  | 25.6 | 25.2 | 25.2 | top |  |
| 33 | Magister's Robes (16688) | 21.3 |  |  | 2.5 | 23.7 | 24.2 | 22.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Beaststalker's Tunic (16674) | 18.4 |  |  | 2.3 | 20.6 | 22.3 | 20.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Ironfeather Breastplate (15066) | 17.2 |  |  | 4.1 | 21.3 | 21.9 | 20.2 | set partner |  |
| 42 | Stormshroud Armor (15056) | 19.1 |  |  | 1.0 | 20.1 | 21.7 | 20.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Devout Robe (16690) | 17.4 |  |  | 2.5 | 19.9 | 20.5 | 18.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Spiritcaller Breastplate (280950) | 18.6 |  |  | 1.1 | 19.7 | 20.4 | 18.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 57 | Wildheart Vest (16706) | 14.2 |  |  | 4.7 | 19.0 | 19.8 | 17.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Bloodmail Hauberk (14611) | 14.6 |  |  | 4.1 | 18.6 | 18.8 | 18.0 | set partner |  |
| 69 | Dreadmist Robe (16700) | 15.4 |  |  | 2.5 | 17.9 | 18.3 | 17.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Defias Enforcer's Chest (287020) | 13.9 |  |  |  | 13.9 | 15.2 | 14.2 | unvalued: set not in the sim |  |
| 228 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (34 of 1504 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 10.5 |  |  |  | 10.5 | 35.8 | 6.4 | top |  |
| 2 | Kindred Bands (278499) | 15.2 |  |  |  | 15.2 | 32.7 | 12.3 | top, current | yes |
| 3 | Dreamsap Wristguards (278542) | 14.2 |  |  |  | 14.2 | 30.4 | 10.7 | top |  |
| 4 | Moonwake Bands (278210) | 9.9 |  |  |  | 9.9 | 25.9 | 6.6 | top |  |
| 5 | Stillwind's Bindings (278502) | 7.7 |  |  |  | 7.7 | 24.8 | 5.0 | top |  |
| 6 | Black Court Bindings (279047) | 7.7 |  |  |  | 7.7 | 23.5 | 4.8 | top |  |
| 7 | Vambraces of Echoing Stone (279494) | 23.0 |  |  |  | 23.0 | 23.4 | 23.1 | top, current |  |
| 8 | Slashclaw Bracers (13211) | 5.7 |  |  |  | 5.7 | 22.5 | 2.7 | top, guide |  |
| 9 | Blackmist Armguards (12966) | 5.4 |  |  |  | 5.4 | 21.3 | 2.5 | top, guide |  |
| 10 | Time-Forgotten Bindings (287041) | 3.2 |  |  |  | 3.2 | 19.4 | 0.2 | top |  |
| 11 | Bracers of Unending Watch (278978) | 18.9 |  |  |  | 18.9 | 18.8 | 18.1 | top |  |
| 12 | Snowdrift Bindings (278321) | 18.0 |  |  |  | 18.0 | 18.5 | 17.6 | top |  |
| 13 | Bracers of Natural Order (278458) | 17.8 |  |  |  | 17.8 | 17.4 | 17.5 | top |  |
| 14 | Wildheart Bracers (16714) | 12.2 |  |  | 4.7 | 16.9 | 17.0 | 16.5 | top, guide: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Bands of The Five Thunders (227017) | 13.2 |  |  | 3.1 | 16.3 | 16.1 | 16.1 | top, guide |  |
| 16 | Bindings of Elements (16671) | 8.1 |  |  | 3.0 | 11.1 | 16.2 | 9.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Bracers of Elsewhere (278943) | 15.5 |  |  |  | 15.5 | 15.1 | 15.4 | top |  |
| 18 | Bindings of The Five Thunders (227001) | 12.4 |  |  | 3.1 | 15.5 | 15.3 | 15.2 | top |  |
| 19 | Bracers of the Unmade King (280208) | 14.4 |  |  |  | 14.4 | 14.2 | 14.2 | top |  |
| 20 | Astral Bindings (278300) | 13.9 |  |  |  | 13.9 | 13.2 | 14.1 | top |  |
| 21 | Dryad's Wrist Bindings (19595) | 14.0 |  |  |  | 14.0 | 13.9 | 13.7 | top |  |
| 22 | Windtalker's Wristguards (19582) | 13.6 |  |  |  | 13.6 | 13.6 | 13.2 | top, guide |  |
| 23 | Tranquil Wristguards (279256) | 13.5 |  |  |  | 13.5 | 13.3 | 13.3 | top, guide |  |
| 24 | Sky-Shorn Bracers (278473) | 12.1 |  |  |  | 12.1 | 13.4 | 12.0 | top |  |
| 25 | Stormroot Bindings (278213) | 13.0 |  |  |  | 13.0 | 12.9 | 12.7 | top |  |
| 26 | Spitfire Bracers (20481) | 11.8 |  |  |  | 11.8 | 12.7 | 11.5 | top |  |
| 27 | Forest Stalker's Bracers (19587) | 11.5 |  |  |  | 11.5 | 12.6 | 11.8 | top, guide |  |
| 28 | Magister's Bindings (16683) | 9.7 |  |  | 2.5 | 12.1 | 12.4 | 11.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Dryad's Wrist Bindings (19596) | 12.0 |  |  |  | 12.0 | 11.9 | 11.7 | top |  |
| 31 | Bracers of The Five Thunders (227009) | 8.3 |  |  | 3.1 | 11.3 | 11.7 | 10.8 | set partner |  |
| 34 | Dreadmist Bracers (16703) | 8.6 |  |  | 2.5 | 11.1 | 11.3 | 10.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Devout Bracers (16697) | 6.8 |  |  | 2.5 | 9.3 | 9.6 | 8.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Beaststalker's Bindings (16681) | 4.8 |  |  | 2.3 | 7.1 | 8.1 | 7.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Shadowcraft Bracers (16710) | 4.8 |  |  | 2.3 | 7.1 | 8.1 | 7.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (42 of 1775 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 27.2 |  |  |  | 27.2 | 57.3 | 20.9 | top |  |
| 2 | Legionmaster's Handgrips (278988) | 26.3 |  |  |  | 26.3 | 45.7 | 23.2 | top |  |
| 3 | Spiritcaller Grips (280952) | 23.3 |  |  | 5.6 | 28.9 | 44.5 | 25.7 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 4 | Thunderwake Handguards (278510) | 18.0 |  |  |  | 18.0 | 40.1 | 13.7 | top |  |
| 5 | Gloves of Bitter Service (278464) | 20.5 |  |  |  | 20.5 | 37.3 | 17.5 | top |  |
| 6 | Spiritcaller Gloves (280958) | 17.8 |  |  | 2.9 | 20.8 | 37.0 | 17.1 | top, guide: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Gauntlets of The Five Thunders (227006) | 16.3 |  |  | 3.1 | 19.4 | 35.7 | 15.9 | top |  |
| 8 | Skyfury Gauntlets (20133) | 18.2 |  |  |  | 18.2 | 34.7 | 15.6 | top, guide |  |
| 9 | Gloves of Distant Self (278971) | 33.6 |  |  |  | 33.6 | 34.6 | 33.6 | top |  |
| 10 | Starbreaker Gauntlets (278496) | 33.6 |  |  |  | 33.6 | 33.9 | 33.5 | top |  |
| 11 | Talons of the Iron Raven (279503) | 32.9 |  |  |  | 32.9 | 32.1 | 33.6 | top |  |
| 12 | Spiritcaller Gloves (276539) | 15.5 |  |  | 2.9 | 18.4 | 33.0 | 15.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 13 | Voone's Vice Grips (13963) | 7.3 |  |  |  | 7.3 | 31.9 | 3.0 | top, guide |  |
| 14 | Mirewoven Mitts (278413) | 12.1 |  |  |  | 12.1 | 31.7 | 7.9 | top |  |
| 15 | Stormshroud Gloves (21278) | 12.5 |  |  | 1.0 | 13.5 | 30.3 | 10.8 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 16 | Gauntlets of Elements (16672) | 11.8 |  |  | 3.0 | 14.8 | 29.6 | 11.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Gloves of Unbound Thought (279485) | 28.2 |  |  |  | 28.2 | 29.0 | 28.0 | top |  |
| 18 | Storm Gauntlets (12632) | 10.3 | 3.0 |  |  | 13.3 | 29.0 | 10.4 | top |  |
| 19 | Longwatch Handguards (278205) | 25.5 |  |  |  | 25.5 | 28.4 | 25.8 | top |  |
| 20 | Dreadmist Wraps (16705) | 8.9 |  |  | 2.5 | 11.4 | 27.9 | 7.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Fists of The Five Thunders (227022) | 23.3 |  |  | 3.1 | 26.4 | 27.0 | 26.4 | top, guide |  |
| 23 | Bloodmail Gauntlets (14615) | 20.6 |  |  | 4.1 | 24.6 | 25.4 | 24.7 | top, guide |  |
| 25 | Gloves of Stolen Divinity (280209) | 23.0 |  |  |  | 23.0 | 25.0 | 23.5 | top |  |
| 26 | Spiritcaller Grips (273933) | 19.1 |  |  | 5.6 | 24.7 | 24.4 | 24.4 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 28 | Grips of Influence (278552) | 23.0 |  |  |  | 23.0 | 22.5 | 22.8 | top |  |
| 29 | Gloves of Flourishing Grace (278407) | 21.6 |  |  |  | 21.6 | 22.4 | 21.5 | top |  |
| 30 | Gordok's Gauntlets (18367) | 19.7 |  |  |  | 19.7 | 20.4 | 19.7 | top |  |
| 31 | Gemcutter's Grips (278918) | 19.8 |  |  |  | 19.8 | 20.2 | 20.1 | top |  |
| 32 | Soulwake Gauntlets (278438) | 18.8 |  |  |  | 18.8 | 20.0 | 18.4 | top |  |
| 33 | Gordok's Gloves (18368) | 18.1 |  |  |  | 18.1 | 19.6 | 18.2 | guide |  |
| 34 | Brightspark Gloves (18387) | 18.6 |  |  |  | 18.6 | 19.6 | 18.4 | top |  |
| 35 | Devilsaur Gauntlets (15063) | 15.9 |  |  | 2.9 | 18.8 | 19.3 | 19.1 | top, guide |  |
| 36 | Spiritcaller Gauntlets (280949) | 17.7 |  |  | 1.1 | 18.8 | 19.0 | 18.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 40 | Savage Gladiator Grips (11730) | 12.1 |  |  | 5.5 | 17.6 | 18.3 | 17.4 | set partner |  |
| 46 | Spiritcaller Gauntlets (273937) | 15.2 |  |  | 1.1 | 16.3 | 16.4 | 15.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 50 | Timbermaw Brawlers (19049) | 14.8 |  |  |  | 14.8 | 15.3 | 15.0 | guide |  |
| 58 | Magister's Gloves (16684) | 11.7 |  |  | 2.5 | 14.2 | 14.6 | 13.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Beaststalker's Gloves (16676) | 10.8 |  |  | 2.3 | 13.0 | 14.5 | 12.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Grasp of The Five Thunders (227014) | 10.7 |  |  | 3.1 | 13.7 | 14.3 | 12.9 | set partner |  |
| 79 | Wildheart Gloves (16717) | 8.1 |  |  | 4.7 | 12.8 | 13.5 | 12.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Shadowcraft Gloves (16712) | 9.6 |  |  | 2.3 | 11.9 | 13.0 | 11.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Devout Gloves (16692) | 8.8 |  |  | 2.5 | 11.3 | 11.8 | 10.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1621 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 27.5 |  |  |  | 27.5 | 46.1 | 24.8 | top, current | yes |
| 2 | Wildkeeper's Cord (278204) | 18.0 |  |  |  | 18.0 | 42.2 | 13.1 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 25.5 |  |  |  | 25.5 | 37.9 | 23.0 | top |  |
| 4 | Lover's Guile (278965) | 16.1 |  |  |  | 16.1 | 36.5 | 12.9 | top |  |
| 5 | Girdle of The Five Thunders (227018) | 17.3 |  |  | 3.1 | 20.4 | 36.2 | 17.2 | top, guide |  |
| 6 | Waistband of Ala'ro (278320) | 19.1 |  |  |  | 19.1 | 34.9 | 15.8 | top |  |
| 7 | Webwoven Sash (278659) | 17.3 |  |  |  | 17.3 | 33.3 | 14.0 | top |  |
| 8 | Winterhide Cinch (278616) | 32.2 |  |  |  | 32.2 | 32.4 | 32.4 | top |  |
| 9 | Clutch of Andros (13956) | 13.7 |  |  |  | 13.7 | 29.9 | 10.3 | top, guide |  |
| 10 | Ban'thok Sash (11662) | 13.5 |  |  |  | 13.5 | 29.4 | 10.4 | top |  |
| 11 | Marksman's Girdle (22232) | 10.0 |  |  |  | 10.0 | 27.6 | 7.2 | top, guide |  |
| 12 | Belt of the Archmage (18405) | 26.8 |  |  |  | 26.8 | 27.4 | 26.7 | top, guide |  |
| 13 | Grovemender's Cinch (278392) | 26.4 |  |  |  | 26.4 | 27.2 | 26.2 | top |  |
| 14 | Girdle of Soothing Winds (278295) | 26.3 |  |  |  | 26.3 | 27.2 | 26.1 | top |  |
| 15 | Belt of Faded Steps (278416) | 26.3 |  |  |  | 26.3 | 26.9 | 26.2 | top |  |
| 16 | Cord of The Five Thunders (227008) | 22.0 |  |  | 3.1 | 25.1 | 25.8 | 25.0 | top |  |
| 17 | Defiler's Mail Girdle (20195) | 19.1 |  |  | 2.0 | 21.2 | 22.2 | 21.0 | top |  |
| 18 | Starcaller Cord (279489) | 21.6 |  |  |  | 21.6 | 21.3 | 21.3 | top |  |
| 19 | Defiler's Lizardhide Girdle (20171) | 19.1 |  |  | 1.3 | 20.4 | 21.4 | 20.2 | top |  |
| 20 | Defiler's Cloth Girdle (20163) | 18.7 |  |  | 1.3 | 19.9 | 20.5 | 20.1 | top |  |
| 21 | Stormseeker's Girdle (272399) | 20.1 |  |  |  | 20.1 | 20.2 | 19.6 | top |  |
| 22 | Cincture of Possession (278428) | 20.0 |  |  |  | 20.0 | 19.7 | 19.7 | top |  |
| 24 | Defiler's Chain Girdle (20150) | 17.3 |  |  | 2.0 | 19.3 | 19.7 | 19.5 | top |  |
| 25 | Defiler's Leather Girdle (20190) | 17.3 |  |  | 2.0 | 19.3 | 19.7 | 19.5 | top |  |
| 26 | Bloodmail Belt (14614) | 14.8 |  |  | 4.1 | 18.9 | 19.6 | 18.8 | top |  |
| 27 | Cord of Elements (16673) | 16.4 |  |  | 3.0 | 19.4 | 19.6 | 18.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Sash of The Five Thunders (227010) | 15.4 |  |  | 3.1 | 18.4 | 19.2 | 17.9 | set partner |  |
| 29 | Girdle of Insight (18504) | 19.2 |  |  |  | 19.2 | 19.2 | 18.6 | top, guide |  |
| 30 | Ferocity of the Timbermaw (227805) | 18.2 |  |  |  | 18.2 | 18.9 | 18.5 | top |  |
| 31 | Warpwood Binding (18393) | 17.1 |  |  |  | 17.1 | 18.9 | 17.4 | guide |  |
| 33 | Windseeker's Belt (272410) | 18.3 |  |  |  | 18.3 | 17.6 | 18.4 | guide |  |
| 34 | Magister's Belt (16685) | 15.7 |  |  | 2.5 | 18.2 | 18.3 | 17.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Wildheart Belt (16716) | 11.9 |  |  | 4.7 | 16.6 | 17.1 | 15.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Devout Belt (16696) | 13.5 |  |  | 2.5 | 16.0 | 16.5 | 15.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Beaststalker's Belt (16680) | 12.9 |  |  | 2.3 | 15.2 | 16.2 | 14.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Dreadmist Belt (16702) | 13.2 |  |  | 2.5 | 15.6 | 15.9 | 15.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Verek's Leash (22242) | 15.2 |  |  |  | 15.2 | 15.5 | 15.1 | guide |  |
| 49 | Might of the Timbermaw (19044) | 14.8 |  |  |  | 14.8 | 15.3 | 15.0 | guide |  |
| 71 | Shadowcraft Belt (16713) | 9.6 |  |  | 2.3 | 11.9 | 13.0 | 11.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 2006 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 27.6 |  |  |  | 27.6 | 53.0 | 22.5 | top |  |
| 2 | Dreadspun Legwraps (278934) | 28.2 |  |  |  | 28.2 | 52.7 | 23.9 | top |  |
| 3 | Moonscribe Trousers (278520) | 31.7 |  |  |  | 31.7 | 47.7 | 28.0 | top, current |  |
| 4 | Leggings of the White Summit (278319) | 24.1 |  |  |  | 24.1 | 45.2 | 20.6 | top |  |
| 5 | Outrider's Chain Leggings (22673) | 23.7 |  |  |  | 23.7 | 42.9 | 21.5 | top |  |
| 6 | Miststalker Leggings (278414) | 40.7 |  |  |  | 40.7 | 41.7 | 40.9 | top |  |
| 7 | Overgrowth Leggings (279516) | 25.9 |  |  |  | 25.9 | 41.7 | 22.5 | top |  |
| 8 | Spiritcaller Leggings (280954) | 34.3 |  |  | 5.6 | 39.9 | 40.3 | 39.7 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 9 | Kilt of The Five Thunders (227005) | 20.5 |  |  | 3.1 | 23.6 | 39.7 | 20.0 | top |  |
| 10 | Prestor's Stride (278553) | 19.7 |  |  |  | 19.7 | 37.8 | 16.8 | top |  |
| 11 | Leggings of Ancient Council (278443) | 35.1 |  |  |  | 35.1 | 35.9 | 35.2 | top |  |
| 12 | Ironfeather Leggings (252486) | 35.3 |  |  |  | 35.3 | 35.7 | 35.2 | top, guide |  |
| 13 | Leggings of Borrowed Flesh (278436) | 31.7 |  |  |  | 31.7 | 35.0 | 31.8 | top |  |
| 14 | Blademaster Leggings (12963) | 17.9 |  |  |  | 17.9 | 34.4 | 15.2 | top, guide |  |
| 15 | Pristine Scorpid Leggings (252606) | 34.0 |  |  |  | 34.0 | 33.7 | 34.3 | top, guide |  |
| 16 | Kilt of Eternal Devotion (278967) | 31.7 |  |  |  | 31.7 | 33.0 | 31.0 | top |  |
| 17 | Magister's Leggings (16687) | 15.3 |  |  | 2.5 | 17.8 | 32.9 | 14.2 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Legguards of Bitter Cold (278611) | 31.9 |  |  |  | 31.9 | 32.4 | 31.7 | top |  |
| 19 | Outrider's Lizardhide Pants (22741) | 31.5 |  |  |  | 31.5 | 32.2 | 30.9 | top |  |
| 20 | Leggings of Overwhelming Power (279495) | 15.2 |  |  |  | 15.2 | 31.4 | 11.9 | top |  |
| 21 | Dusksong Dungarees (278294) | 29.1 |  |  |  | 29.1 | 31.2 | 30.0 | top |  |
| 22 | Spiritcaller Leggings (273932) | 25.1 |  |  | 5.6 | 30.7 | 31.2 | 30.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 23 | Outrider's Mail Leggings (22676) | 29.9 |  |  |  | 29.9 | 31.0 | 29.2 | top |  |
| 26 | Spiritcaller Pants (280947) | 27.1 |  |  | 1.1 | 28.2 | 29.5 | 27.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 27 | Cabochon-Stitched Leggings (278663) | 28.4 |  |  |  | 28.4 | 28.8 | 28.4 | top |  |
| 28 | Spiritcaller Kilt (280960) | 25.6 |  |  | 2.9 | 28.5 | 28.2 | 28.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 29 | Defias Enforcer's Legguards (276746) | 9.3 |  |  |  | 9.3 | 26.7 | 6.7 | unvalued: set not in the sim |  |
| 30 | Legplates of The Five Thunders (227020) | 23.6 |  |  | 3.1 | 26.7 | 26.4 | 26.2 | top, guide |  |
| 31 | Red Dragonscale Leggings (252603) | 26.3 |  |  |  | 26.3 | 26.4 | 25.6 | top |  |
| 32 | Spiritcaller Pants (273936) | 23.9 |  |  | 1.1 | 25.1 | 26.3 | 24.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Chaps of Faded Reverie (278408) | 25.7 |  |  |  | 25.7 | 26.1 | 24.5 | top |  |
| 34 | Legwraps of Gathering Flame (278970) | 25.3 |  |  |  | 25.3 | 26.1 | 25.2 | top |  |
| 35 | Spiritcaller Kilt (276538) | 21.8 |  |  | 2.9 | 24.8 | 24.5 | 24.3 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 37 | Bloodmail Legguards (14612) | 19.7 |  |  | 4.1 | 23.7 | 24.5 | 23.6 | guide |  |
| 42 | Devilsaur Leggings (15062) | 20.0 |  |  | 2.9 | 22.9 | 23.3 | 23.2 | guide |  |
| 44 | Wildheart Kilt (16719) | 18.0 |  |  | 4.7 | 22.7 | 22.9 | 22.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Beaststalker's Pants (16678) | 17.7 |  |  | 2.3 | 20.0 | 22.2 | 19.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Stormshroud Pants (15057) | 19.1 |  |  | 1.0 | 20.1 | 21.7 | 20.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 52 | Kilt of Elements (16668) | 17.5 |  |  | 3.0 | 20.4 | 20.9 | 19.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Warbear Woolies (15065) | 19.5 |  |  |  | 19.5 | 20.2 | 19.8 | guide |  |
| 71 | Savage Gladiator Leggings (11728) | 11.6 |  |  | 5.5 | 17.1 | 18.1 | 17.4 | set partner |  |
| 73 | Leggings of The Five Thunders (227012) | 14.3 |  |  | 3.1 | 17.4 | 18.0 | 16.5 | set partner |  |
| 86 | Dreadmist Leggings (16699) | 14.2 |  |  | 2.5 | 16.7 | 17.2 | 15.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Skirt (16694) | 13.3 |  |  | 2.5 | 15.7 | 16.4 | 14.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 131 | Shadowcraft Pants (16709) | 8.9 |  |  | 2.3 | 11.2 | 13.3 | 11.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 1688 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 20.5 |  |  |  | 20.5 | 51.1 | 14.3 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 21.3 |  |  |  | 21.3 | 42.3 | 17.6 | top |  |
| 3 | Shriekstep Slippers (278463) | 15.9 |  |  |  | 15.9 | 37.0 | 11.7 | top |  |
| 4 | Bloodmail Boots (14616) | 15.5 |  |  | 4.1 | 19.6 | 36.1 | 16.6 | top, guide |  |
| 5 | Spiritcaller Treads (280953) | 29.7 |  |  | 5.6 | 35.3 | 35.6 | 35.3 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 6 | Grovewalker Treads (278211) | 14.2 |  |  |  | 14.2 | 31.4 | 11.6 | top |  |
| 7 | Kayser's Boots of Precision (22231) | 14.7 |  |  |  | 14.7 | 30.9 | 11.4 | top, guide |  |
| 8 | Ashleaf Treads (278409) | 11.3 |  |  |  | 11.3 | 30.2 | 7.9 | top |  |
| 9 | Windreaver Greaves (13967) | 11.6 |  |  |  | 11.6 | 29.0 | 8.9 | top, guide |  |
| 10 | Greaves of Withering Despair (22240) | 13.1 |  |  |  | 13.1 | 29.0 | 9.9 | top, guide |  |
| 11 | Phasewalkers (278301) | 25.9 |  |  |  | 25.9 | 25.4 | 25.6 | top |  |
| 12 | Footpads of Secret Trysts (278966) | 24.3 |  |  |  | 24.3 | 25.4 | 23.7 | top |  |
| 13 | Spiritcaller Treads (273935) | 19.0 |  |  | 5.6 | 24.5 | 24.2 | 24.3 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Footwraps of Serenity (278455) | 21.0 |  |  |  | 21.0 | 22.3 | 20.5 | top |  |
| 15 | Spiritcaller Boots (280959) | 18.9 |  |  | 2.9 | 21.8 | 21.5 | 21.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 16 | Treads of The Five Thunders (227023) | 18.7 |  |  | 3.1 | 21.8 | 21.7 | 21.2 | top, guide |  |
| 17 | Slippers of The Five Thunders (227007) | 18.4 |  |  | 3.1 | 21.5 | 21.6 | 20.8 | top |  |
| 18 | Flickerstep Treads (278937) | 20.9 |  |  |  | 20.9 | 20.8 | 20.5 | top |  |
| 19 | Sayaadstep Sandals (278556) | 20.2 |  |  |  | 20.2 | 20.6 | 19.3 | top |  |
| 20 | Stillwater Striders (278930) | 17.9 |  |  |  | 17.9 | 20.5 | 18.5 | top |  |
| 21 | Pulsewalker Boots (278919) | 17.2 |  |  |  | 17.2 | 19.7 | 17.8 | top |  |
| 22 | Spiritcaller Boots (276541) | 16.5 |  |  | 2.9 | 19.4 | 19.1 | 19.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 23 | Footpads of Final Judgment (278976) | 19.4 |  |  |  | 19.4 | 19.3 | 18.9 | top |  |
| 24 | Foreststalker Treads (278480) | 16.3 |  |  |  | 16.3 | 18.5 | 16.8 | top |  |
| 25 | Legionstriders (278266) | 18.1 |  |  |  | 18.1 | 17.9 | 17.9 | top |  |
| 26 | Footwraps of the Fallen Watch (278254) | 16.5 |  |  |  | 16.5 | 16.7 | 15.8 | top |  |
| 27 | Dragonrider Boots (18102) | 16.4 |  |  |  | 16.4 | 16.4 | 16.1 | top |  |
| 28 | Shadowcraft Boots (16711) | 7.6 |  |  | 2.3 | 9.9 | 16.1 | 9.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Greaves of The Five Thunders (227015) | 11.9 |  |  | 3.1 | 14.9 | 15.7 | 13.9 | set partner |  |
| 31 | Savage Gladiator Greaves (11731) | 9.2 |  |  | 5.5 | 14.7 | 15.6 | 14.9 | set partner |  |
| 32 | Spiritcaller Greaves (280945) | 14.1 |  |  | 1.1 | 15.2 | 15.5 | 14.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Magister's Boots (16682) | 12.5 |  |  | 2.5 | 15.0 | 15.4 | 14.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Boots of Elements (16670) | 9.7 |  |  | 3.0 | 12.7 | 13.6 | 12.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Spiritcaller Greaves (273939) | 12.0 |  |  | 1.1 | 13.1 | 13.4 | 12.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 62 | Wildheart Boots (16715) | 7.8 |  |  | 4.7 | 12.6 | 13.1 | 11.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Defiler's Chain Greaves (20154) | 9.3 |  |  | 2.0 | 11.3 | 12.5 | 11.3 | set partner |  |
| 76 | Defiler's Mail Greaves (20199) | 9.3 |  |  | 2.0 | 11.3 | 12.5 | 11.3 | set partner |  |
| 77 | Defiler's Lizardhide Boots (20167) | 10.7 |  |  | 1.3 | 12.0 | 12.5 | 11.9 | set partner |  |
| 85 | Beaststalker's Boots (16675) | 8.4 |  |  | 2.3 | 10.7 | 12.2 | 10.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Devout Sandals (16691) | 8.4 |  |  | 2.5 | 10.9 | 11.4 | 10.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Scalegut Treaders (275618) | 11.2 |  |  |  | 11.2 | 11.4 | 11.3 | guide |  |
| 107 | Dreadmist Sandals (16704) | 8.3 |  |  | 2.5 | 10.8 | 11.0 | 10.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Defiler's Cloth Boots (20159) | 9.5 |  |  | 1.3 | 10.7 | 10.6 | 10.5 | set partner |  |
| 121 | Defiler's Leather Boots (20186) | 7.5 |  |  | 2.0 | 9.5 | 10.2 | 9.7 | set partner |  |
| 157 | Stormcloth Boots (10039) | 6.9 |  |  |  | 6.9 | 6.6 | 7.0 | unvalued: set not in the sim |  |
| 165 | Defias Enforcer's Prowlers (287021) | 6.3 |  |  |  | 6.3 | 6.1 | 6.4 | unvalued: set not in the sim |  |

## finger (36 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 17.0 |  |  |  | 17.0 | 43.2 | 12.6 | top, current | yes |
| 2 | Signet of Darkhallow (278981) | 18.1 |  |  |  | 18.1 | 36.9 | 14.4 | top |  |
| 3 | Gloomrunner's Ring (278426) | 8.5 |  |  |  | 8.5 | 33.4 | 4.3 | top |  |
| 4 | Don Julio's Band (19325) | 15.6 |  |  |  | 15.6 | 32.3 | 13.0 | top, guide |  |
| 5 | Ring of Last Light (278311) | 17.8 |  |  |  | 17.8 | 31.1 | 15.7 | top |  |
| 6 | Channeler's Ring (272406) | 14.5 |  |  |  | 14.5 | 30.6 | 11.3 | top, guide |  |
| 7 | Band of the Bound Wyrm (278395) | 10.0 |  |  |  | 10.0 | 30.5 | 6.2 | top |  |
| 8 | Ring of Violet Diamonds (278921) | 28.8 |  |  |  | 28.8 | 27.8 | 28.9 | top, current | yes |
| 9 | Warden's Signet of Ferocity (275981) | 10.6 |  |  |  | 10.6 | 26.3 | 7.7 | top, guide |  |
| 10 | Ring of Demonic Guile (18314) | 9.3 |  |  |  | 9.3 | 25.6 | 5.8 | top, guide |  |
| 11 | Watcher's Signet of Ferocity (275976) | 9.7 |  |  |  | 9.7 | 25.4 | 6.8 | top |  |
| 12 | Cutthroat's Signet (272408) | 7.4 |  |  |  | 7.4 | 24.4 | 4.7 | top, guide |  |
| 13 | Tracker's Signet of Ferocity (275972) | 8.4 |  |  |  | 8.4 | 24.1 | 5.5 | top |  |
| 14 | Rune Band of Wizardry (22339) | 8.3 |  |  |  | 8.3 | 24.0 | 5.4 | top, guide |  |
| 15 | Loop of Lingering Echoes (278433) | 23.2 |  |  |  | 23.2 | 23.8 | 23.3 | top |  |
| 16 | Blackstone Ring (17713) | 7.5 |  |  |  | 7.5 | 23.3 | 4.6 | top, guide |  |
| 17 | Initiate's Signet of Ferocity (275968) | 7.5 |  |  |  | 7.5 | 23.3 | 4.6 | top |  |
| 18 | Tarnished Elven Ring (18500) | 6.1 |  |  |  | 6.1 | 22.8 | 3.3 | top |  |
| 19 | Venomvessel Ring (280015) | 3.8 |  |  |  | 3.8 | 21.6 | 0.3 | top, guide |  |
| 20 | Band of the Better Half (284716) | 20.8 |  |  |  | 20.8 | 19.8 | 21.1 | top, guide |  |
| 21 | Dragonslayer's Signet (18403) | 18.6 |  |  |  | 18.6 | 19.4 | 18.6 | top |  |
| 22 | Nighthunt Signet (278547) | 17.6 |  |  |  | 17.6 | 17.9 | 17.5 | top |  |
| 23 | Ring of Feral Hunger (279512) | 17.4 |  |  |  | 17.4 | 17.0 | 17.2 | top |  |
| 25 | Warden's Signet of Brilliance (275982) | 16.5 |  |  |  | 16.5 | 17.0 | 16.8 | top |  |
| 27 | The Uncertain Circle (278945) | 15.4 |  |  |  | 15.4 | 16.3 | 15.9 | top |  |
| 28 | Watcher's Signet of Brilliance (275977) | 15.7 |  |  |  | 15.7 | 16.2 | 16.0 | top |  |
| 29 | Don Rodrigo's Band (21563) | 14.4 |  |  |  | 14.4 | 14.9 | 14.6 | top |  |
| 30 | Ring of Root and Star (278506) | 14.4 |  |  |  | 14.4 | 13.6 | 14.6 | top |  |
| 31 | Don Mauricio's Band of Domination (22433) | 14.1 |  |  |  | 14.1 | 14.6 | 14.3 | top |  |
| 32 | Amalgam's Band (22326) | 13.4 |  |  |  | 13.4 | 14.5 | 13.3 | top, guide |  |
| 33 | Tracker's Signet of Brilliance (275973) | 13.7 |  |  |  | 13.7 | 14.2 | 13.9 | top |  |
| 34 | Initiate's Signet of Brilliance (275969) | 12.8 |  |  |  | 12.8 | 13.5 | 13.1 | top |  |
| 35 | Eye of Orgrimmar (12545) | 13.3 |  |  |  | 13.3 | 13.0 | 13.2 | top |  |
| 37 | Painweaver Band (13098) | 12.3 |  |  |  | 12.3 | 12.9 | 12.5 | guide |  |
| 41 | Engraved Band (260219) | 12.3 |  |  |  | 12.3 | 12.7 | 12.1 | guide |  |
| 149 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |

## trinket (64 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 9.5 | 14.8 |  |  | 24.4 | 25.1 | 24.6 | top, current | yes |
| 2 | Prism of Duality (278304) | 3.5 | 1.2 |  |  | 4.7 | 23.8 | 1.2 | top |  |
| 3 | Smolderweb's Eye (13213) | 2.9 |  |  |  | 2.9 | 18.9 | 0.0 | top, guide |  |
| 4 | Heart of Wyrmthalak (22321) | 0.0 | 17.1 |  |  | 17.1 | 17.1 | 17.1 | top, current | yes |
| 5 | Rune of the Guard Captain (19120) | 5.2 |  |  |  | 5.2 | 16.3 | 3.2 | top, guide |  |
| 6 | Darkmoon Card: Maelstrom (19289) | 0.0 | 15.9 |  |  | 15.9 | 15.9 | 15.9 | top, guide |  |
| 7 | Hand of Justice (11815) | 2.7 | 10.3 |  |  | 13.0 | 12.9 | 13.0 | top, guide |  |
| 8 | Adaptive Combat Assistant (272437) | 10.9 | 0.2 |  |  | 11.1 | 10.5 | 11.4 | top, guide |  |
| 9 | Infernal Lasso (219345) | 3.3 | 7.8 |  |  | 11.1 | 11.0 | 11.1 | top |  |
| 10 | Inverted Stopwatch (278975) | 10.6 |  |  |  | 10.6 | 10.5 | 9.8 | top |  |
| 11 | Cannonball Runner (13382) | 1.5 |  |  |  | 1.5 | 9.5 | 0.0 | top, guide: unmodelled use |  |
| 12 | Barov Peasant Caller (14022) | 0.0 | 9.0 |  |  | 9.0 | 9.0 | 9.0 | top |  |
| 13 | Jewel of the Guard Captain (270225) | 8.1 |  |  |  | 8.1 | 8.3 | 8.2 | top, guide |  |
| 14 | Behemoth Bones (280065) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top, guide |  |
| 15 | Royal Seal of Eldre'Thalas (18471) | 7.4 |  |  |  | 7.4 | 7.1 | 7.4 | top |  |
| 16 | Eye of the Beast (13968) | 9.5 | -3.4 |  |  | 6.2 | 6.9 | 6.4 | top |  |
| 17 | Counterattack Lodestone (18537) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | top, guide |  |
| 18 | The Hanging Thread (278939) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | top |  |
| 19 | Briarwood Reed (12930) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | top |  |
| 20 | Lucky Shovelnose Tuft (280060) | 6.1 |  |  |  | 6.1 | 6.2 | 5.8 | top, guide |  |
| 21 | Scalding Flamehoof (280074) | 5.8 |  |  |  | 5.8 | 6.1 | 5.6 | top, guide |  |
| 22 | Chained Essence of Eranikus (10455) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top, guide |  |
| 23 | Bolt's Charged Eyeball (280032) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 24 | Vigilance Charm (18370) | 4.9 |  |  |  | 4.9 | 4.7 | 4.9 | top, guide |  |
| 26 | Weakness Analyzer (272438) | 7.4 | -3.0 |  |  | 4.4 | 4.0 | 4.4 | guide |  |
| 30 | Smokey's Lighter (13171) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | guide |  |
| 36 | Burst of Knowledge (11832) | 1.4 |  |  |  | 1.4 | 1.8 | 0.8 | guide |  |
| 40 | Flamebreak Talisman (280071) | 0.0 | 1.1 |  |  | 1.1 | 1.1 | 1.1 | guide |  |
| 41 | Ankh of Life (1713) | 0.8 |  |  |  | 0.8 | 1.1 | 0.4 | unvalued: unmodelled use |  |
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
| 118 | Mindtap Talisman (18371) | 1.0 | -30.7 |  |  | -29.7 | -29.3 | -30.1 | guide |  |

## mainhand (52 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chopper (278669) | 23.1 |  | -11.0 |  | 12.1 | 38.6 | 7.8 | top, top two-hand |  |
| 2 | Wyr'raendor, the Rotcleaver (278217) | 14.2 | 21.9 |  |  | 36.1 | 35.6 | 36.2 | top, top two-hand, current | yes |
| 3 | Abysswalker Greathammer (280206) | 13.2 | 23.9 | -2.2 |  | 34.9 | 34.4 | 34.9 | top, top two-hand |  |
| 4 | Worldspine Maul (278427) | 28.5 |  | -6.0 |  | 22.5 | 22.5 | 22.9 | top, top two-hand |  |
| 5 | Soulrip Staff (278229) | 70.1 | 1.2 | -73.6 |  | -2.3 | -2.3 | -2.1 | top, top two-hand |  |
| 6 | Flameslash Crescent (280056) | 27.7 |  | -54.7 |  | -27.0 | -2.5 | -31.3 | top, top two-hand, guide |  |
| 7 | Parallax (278671) | 69.2 |  | -72.9 |  | -3.7 | -5.1 | -5.4 | top, top two-hand |  |
| 8 | Treant's Bane (18538) | 24.0 | 26.0 | -55.3 |  | -5.3 | -4.0 | -4.9 | top, top two-hand, guide |  |
| 9 | Sorlandris, Branch of a Thousand Shapes (278477) | 25.4 |  | -32.8 |  | -7.4 | -5.8 | -7.4 | top, top two-hand |  |
| 10 | The Unstoppable Force (19323) | 27.9 |  | -36.4 |  | -8.5 | -7.3 | -8.0 | top, top two-hand, guide: unmodelled chance on hit |  |
| 11 | Gallowsbough (278664) | 57.5 |  | -66.5 |  | -9.0 | -8.5 | -9.3 | top, top two-hand |  |
| 12 | Forest Defender's Axe (279260) | 20.3 |  | -29.9 |  | -9.6 | -10.5 | -9.5 | top, guide |  |
| 13 | Brain Hacker (1263) | 9.5 | 13.2 | -39.4 |  | -16.6 | -15.8 | -16.3 | top, guide |  |
| 14 | Pylon Poker (287046) | 16.2 |  | -52.0 |  | -35.8 | -19.9 | -39.2 | top |  |
| 15 | Ironbark Staff (20220) | 63.8 |  | -86.4 |  | -22.6 | -22.5 | -22.3 | top |  |
| 16 | Stormcarver (250617) | 20.5 |  | -44.1 |  | -23.6 | -24.4 | -23.5 | top, guide |  |
| 17 | The Blackrock Slicer (13285) | 0.0 | 23.9 | -48.1 |  | -24.2 | -24.2 | -24.2 | top, guide |  |
| 18 | Ancient Verdict (278991) | 9.8 |  | -34.7 |  | -24.9 | -25.3 | -24.8 | top |  |
| 19 | Taran Icebreaker (2915) | 0.0 | 21.0 | -46.1 |  | -25.1 | -25.1 | -25.1 | top |  |
| 20 | Arcanite Reaper (12784) | 14.1 |  | -39.5 |  | -25.4 | -25.9 | -25.3 | top, guide |  |
| 21 | Brutehammer of Magic (15267, suffix 990707) | 38.9 |  | -64.4 |  | -25.6 | -26.2 | -26.2 | top |  |
| 22 | Seeping Willow (12969) | 0.0 | 18.2 | -44.0 |  | -25.8 | -25.8 | -25.8 | top, guide |  |
| 26 | Hammer of Thundering Hooves (280018) | 21.3 |  | -53.5 |  | -32.2 | -31.9 | -32.0 | guide |  |
| 27 | Hammer of the Titans (12796) | 7.3 |  | -39.6 |  | -32.3 | -32.5 | -32.2 | unvalued: unmodelled chance on hit |  |
| 37 | Bonecrusher (18420) | 22.3 |  | -64.8 |  | -42.5 | -42.2 | -42.2 | guide |  |
| 67 | Dark Iron Pulverizer (11608) | 0.0 |  | -62.8 |  | -62.8 | -62.8 | -62.8 | unvalued: unmodelled chance on hit |  |
| 77 | Spire of the Stoneshaper (12532) | 35.9 |  | -105.3 |  | -69.4 | -70.3 | -69.6 | unvalued: unmodelled use |  |
| 81 | Princess Theradras' Scepter (17766) | 0.0 |  | -72.4 |  | -72.4 | -72.4 | -72.4 | unvalued: unmodelled chance on hit |  |
| 88 | The Judge's Gavel (12528) | 0.0 |  | -77.0 |  | -77.0 | -77.0 | -77.0 | unvalued: unmodelled chance on hit |  |
| 89 | Ironfoe (11684) | 0.0 | 50.9 | -129.5 |  | -78.6 | -78.6 | -78.6 | top one-hand |  |
| 90 | Deathbringer (17068) | 0.0 | 7.6 | -86.3 |  | -78.7 | -78.7 | -78.7 | top one-hand |  |
| 93 | Enchanted Azsharite Felbane Staff (10698) | 9.1 |  | -89.9 |  | -80.9 | -81.2 | -80.8 | unvalued: unmodelled use |  |
| 98 | Deepscar Knucklebreaker (278555) | 8.9 |  | -92.2 |  | -83.3 | -83.1 | -83.2 | top one-hand |  |
| 103 | Dreadmire Hatchet (278227) | 5.9 |  | -91.8 |  | -85.9 | -86.1 | -85.9 | top one-hand |  |
| 107 | Bleakwood Hew (12769) | 5.4 |  | -93.0 |  | -87.7 | -87.9 | -87.6 | unvalued: unmodelled chance on hit |  |
| 111 | Bandalar's Grasp (278209) | 43.5 |  | -148.8 |  | -105.3 | -89.6 | -108.3 | top one-hand |  |
| 113 | Dark Iron Sunderer (11607) | 0.0 |  | -94.8 |  | -94.8 | -94.8 | -94.8 | unvalued: unmodelled chance on hit |  |
| 116 | Greenhammer (279261) | 5.5 |  | -119.6 |  | -114.1 | -97.5 | -116.9 | top one-hand |  |
| 119 | Stormwraith's Talon (278220) | 17.6 |  | -121.6 |  | -104.0 | -103.8 | -103.5 | top one-hand |  |
| 124 | Axe of the Deep Woods (811) | 0.0 | 13.6 | -120.8 |  | -107.2 | -107.2 | -107.2 | top one-hand |  |
| 128 | Frostbite (19103) | 7.3 |  | -118.1 |  | -110.8 | -111.1 | -110.7 | top one-hand |  |
| 129 | The Tangleclaw (278668) | 47.7 |  | -159.7 |  | -111.9 | -113.8 | -111.9 | top one-hand |  |
| 131 | Mass of McGowan (13006) | 4.9 |  | -120.1 |  | -115.2 | -115.4 | -115.2 | top one-hand |  |
| 141 | Demonfork (12621) | 0.0 |  | -125.7 |  | -125.7 | -125.7 | -125.7 | unvalued: unmodelled chance on hit |  |
| 169 | Eskhandar's Right Claw (18203) | 0.0 | 11.8 | -154.2 | 3.3 | -139.1 | -139.1 | -139.1 | set partner |  |
| 178 | Serenity (12781) | 0.0 |  | -144.6 |  | -144.6 | -144.6 | -144.6 | unvalued: unmodelled chance on hit |  |
| 231 | Hurd Smasher (13198) | 0.0 |  | -177.2 |  | -177.2 | -177.2 | -177.2 | unvalued: unmodelled chance on hit |  |
| 244 | Fist of the Damned (10804) | 0.0 |  | -183.9 |  | -183.9 | -183.9 | -183.9 | unvalued: unmodelled chance on hit |  |
| 254 | Fist of Stone (17733) | 0.3 |  | -188.4 |  | -188.0 | -187.9 | -188.2 | unvalued: unmodelled chance on hit |  |
| 255 | Fist of Stone (17943) | 0.0 |  | -188.0 |  | -188.0 | -188.0 | -188.0 | unvalued: unmodelled chance on hit |  |
| 284 | Enchanted Azsharite Felbane Dagger (10697) | 4.1 |  | -208.3 |  | -204.3 | -204.4 | -204.2 | unvalued: unmodelled use |  |
| 294 | Julie's Dagger (6660) | 0.0 |  | -212.2 |  | -212.2 | -212.2 | -212.2 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 16.9 |  |  |  | 16.9 | 32.7 | 13.8 | top, top shield |  |
| 2 | Observer's Shield (18485) | 10.8 |  |  |  | 10.8 | 27.0 | 7.6 | top shield, top |  |
| 3 | Scepter of Interminable Focus (22329) | 16.0 |  |  |  | 16.0 | 25.1 | 14.4 | top, top held |  |
| 4 | Cloud Stone (17737) | 6.9 |  |  |  | 6.9 | 19.8 | 4.3 | top, top held |  |
| 5 | Skull of Burning Shadows (13524) | 2.9 |  |  |  | 2.9 | 18.9 | 0.0 | top, top held |  |
| 6 | Ancient Cornerstone Grimoire (17067) | 17.0 |  |  |  | 17.0 | 17.0 | 16.5 | top, top held, unvalued: unmodelled use |  |
| 7 | Obsidian Bauble (18316) | 16.0 |  |  |  | 16.0 | 16.3 | 16.0 | top, top held |  |
| 8 | Rhombeard Protector (13205) | 13.3 |  |  |  | 13.3 | 13.5 | 12.8 | top, top shield |  |
| 9 | Evergreen Shield (279262) | 12.8 |  |  |  | 12.8 | 13.5 | 13.1 | top, top shield |  |
| 10 | Vial of Vile Liquid (284228) | 12.1 |  |  |  | 12.1 | 12.7 | 11.9 | top, top held |  |
| 11 | Therazane's Touch (19315) | 11.9 |  |  |  | 11.9 | 11.4 | 12.0 | top, top held |  |
| 12 | Despair's End (278405) | 11.9 |  |  |  | 11.9 | 11.9 | 11.6 | top, top held |  |
| 13 | Triumphant Shield of the Gorilla (15687, suffix 954) | 11.6 |  |  |  | 11.6 | 11.6 | 11.4 | top, top shield |  |
| 14 | High Councillor's Scepter of the Gorilla (15941, suffix 954) | 11.6 |  |  |  | 11.6 | 11.6 | 11.4 | top, top held |  |
| 15 | Master's Rod of the Gorilla (15942, suffix 954) | 11.6 |  |  |  | 11.6 | 11.6 | 11.4 | top, top held |  |
| 16 | Eternal Rod of the Gorilla (15989, suffix 954) | 11.6 |  |  |  | 11.6 | 11.6 | 11.4 | top, top held |  |
| 17 | Tome of Knowledge (13385) | 11.0 |  |  |  | 11.0 | 11.5 | 10.9 | top |  |
| 18 | Tome of the Lost (22253) | 11.4 |  |  |  | 11.4 | 11.1 | 11.2 | top, top held |  |
| 19 | Spellbound Tome (18695) | 11.0 |  |  |  | 11.0 | 11.1 | 10.6 | top |  |
| 20 | Mercurial Guard of the Gorilla (10158, suffix 952) | 11.1 |  |  |  | 11.1 | 11.1 | 10.9 | top, top shield |  |
| 21 | Masterwork Shield of the Gorilla (10271, suffix 952) | 11.1 |  |  |  | 11.1 | 11.1 | 10.9 | top, top shield |  |
| 22 | Hyperion Shield of the Gorilla (10367, suffix 952) | 11.1 |  |  |  | 11.1 | 11.1 | 10.9 | top, top shield |  |
| 23 | Exalted Shield of the Gorilla (14982, suffix 952) | 11.1 |  |  |  | 11.1 | 11.1 | 10.9 | top, top shield |  |
| 25 | Demon Guard of the Gorilla (10366, suffix 951) | 10.5 |  |  |  | 10.5 | 10.5 | 10.3 | top shield |  |
| 28 | Heroic Guard of the Gorilla (15887, suffix 951) | 10.5 |  |  |  | 10.5 | 10.5 | 10.3 | top shield |  |
| 34 | Book of the Dead (13353) | 9.8 |  |  |  | 9.8 | 10.2 | 9.1 | unvalued: unmodelled use |  |
| 112 | Testament of Hope (13315) | 2.8 |  |  |  | 2.8 | 2.8 | 2.7 | unvalued: unmodelled use |  |
| 148 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -0.9 |  |  |  | -0.9 | -1.5 | -1.8 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of the Maelstrom (272432) | 0.0 | 9.3 |  |  | 9.3 | 9.3 | 9.3 | top, current | yes |
| 2 | Totem of Rage (22395) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | top, guide |  |
| 3 | Burning Totem (272433) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | top, guide |  |
| 4 | Totem of Elders (278963) | 0.0 | 1.4 |  |  | 1.4 | 1.4 | 1.4 | top |  |
| 5 | Totem of Thunder (228176) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | top |  |
| 6 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


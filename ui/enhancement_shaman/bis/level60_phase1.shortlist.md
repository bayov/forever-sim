# Shortlist: enh

Made 2026-12-20 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `b6dd33650a30e27fb44e`, in 1m6s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.9% (below 8% hit).

Final set: hit 7.9% (below 8% hit).

Weights per point (the six largest):

- current: Crit 10.3270, MeleeHaste 7.1676, Expertise 7.1420, Hit 0.9406, SpellPenetration 0.9116, SpellHaste 0.7370
- below 8% hit: Hit 18.1588, Crit 9.3178, MeleeHaste 6.4469, Expertise 6.3038, SpellHaste 0.9863, SpellPenetration 0.8587
- above 8% hit: Crit 10.1537, Expertise 7.5522, MeleeHaste 7.1842, SpellPenetration 0.9111, SpellHaste 0.7627, Intellect 0.5763

## head (40 of 1926 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 25.8 |  |  |  | 25.8 | 55.7 | 24.0 | top |  |
| 2 | Mask of the Unforgiven (13404) | 12.2 |  |  |  | 12.2 | 45.6 | 10.2 | top, guide |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 44.4 |  |  |  | 44.4 | 40.6 | 44.2 | top, current | yes |
| 4 | Crown of the Crescent Hunt (278302) | 21.7 |  |  |  | 21.7 | 42.3 | 19.7 | top |  |
| 5 | Crown of the Hollow Queen (278615) | 26.2 |  |  |  | 26.2 | 42.3 | 25.0 | top |  |
| 6 | Spiritcaller Headdress (280963) | 23.0 |  |  | 1.9 | 24.9 | 41.1 | 23.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Helm of the Murkwatch (278417) | 21.3 |  |  |  | 21.3 | 41.1 | 20.0 | top |  |
| 8 | Tempestwing Circlet (278280) | 40.8 |  |  |  | 40.8 | 38.3 | 40.3 | top |  |
| 9 | Black Dragonscale Helm (252605) | 40.7 |  |  |  | 40.7 | 37.9 | 39.7 | top, guide |  |
| 10 | Scarlet Executioner's Guise (284086) | 14.7 |  |  |  | 14.7 | 40.0 | 13.5 | top, guide |  |
| 11 | Coif of The Five Thunders (227002) | 36.4 |  |  | 3.2 | 39.6 | 37.4 | 39.1 | top, guide |  |
| 12 | Hood of Twisted Renewal (278247) | 38.8 |  |  |  | 38.8 | 36.0 | 38.3 | top |  |
| 13 | Spiritcaller Crown (280957) | 32.6 |  |  | 5.4 | 38.0 | 36.2 | 38.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Blue Dragonscale Helm (252604) | 21.8 |  |  |  | 21.8 | 38.2 | 20.7 | top, guide |  |
| 15 | Face of The Five Thunders (227021) | 34.5 |  |  | 3.2 | 37.7 | 35.8 | 37.4 | top, guide |  |
| 16 | Mask of Festering Madness (278237) | 16.6 |  |  |  | 16.6 | 35.8 | 15.0 | top |  |
| 17 | Skyfury Helm (20134) | 32.5 |  |  |  | 32.5 | 30.3 | 32.2 | top, guide |  |
| 18 | Cap of the Scarlet Savant (12752) | 32.4 |  |  |  | 32.4 | 30.0 | 31.8 | top |  |
| 19 | Chief Architect's Monocle (11839) | 15.3 |  |  |  | 15.3 | 32.0 | 14.1 | top |  |
| 20 | Spellweaver's Turban (22267) | 15.4 |  |  |  | 15.4 | 31.9 | 14.6 | top |  |
| 21 | Phantomspeaker Mask (278450) | 30.4 |  |  |  | 30.4 | 28.6 | 30.1 | top |  |
| 22 | Eye of Rend (12587) | 23.5 |  |  |  | 23.5 | 30.3 | 22.8 | top, guide |  |
| 24 | Crown of The Five Thunders (227013) | 25.9 |  |  | 3.2 | 29.1 | 27.4 | 28.9 | top |  |
| 25 | Helmet of Ten Storms (16947) | 29.0 |  |  |  | 29.0 | 27.2 | 28.6 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Cowl of Winter's Grace (278313) | 27.6 |  |  |  | 27.6 | 25.9 | 27.2 | top |  |
| 27 | Circlet of Preserved Moments (278940) | 27.2 |  |  |  | 27.2 | 26.1 | 26.9 | top |  |
| 28 | Coif of Elements (16667) | 22.8 |  |  | 3.0 | 25.8 | 24.9 | 25.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Helm of Latent Power (18807) | 25.1 |  |  |  | 25.1 | 23.5 | 24.9 | top |  |
| 31 | Magister's Crown (16686) | 22.2 |  |  | 2.5 | 24.7 | 23.8 | 24.3 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Crown of the Ogre King (18526) | 24.1 |  |  |  | 24.1 | 22.5 | 23.9 | top |  |
| 39 | Wildheart Cowl (16720) | 18.2 |  |  | 4.8 | 23.0 | 22.3 | 23.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Dreadmist Mask (16698) | 20.1 |  |  | 2.5 | 22.6 | 21.7 | 22.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Devout Crown (16693) | 18.0 |  |  | 2.5 | 20.5 | 19.8 | 20.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Spiritcaller Helmet (280951) | 17.1 |  |  | 1.2 | 18.4 | 17.9 | 18.4 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 71 | Beaststalker's Cap (16677) | 15.7 |  |  | 2.3 | 18.1 | 16.8 | 17.6 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Defias Enforcer's Mask (287019) | 14.2 |  |  |  | 14.2 | 13.0 | 14.6 | unvalued: set not in the sim |  |
| 113 | Savage Gladiator Helm (11729) | 8.6 |  |  | 5.8 | 14.4 | 13.7 | 14.2 | set partner |  |
| 118 | Shadowcraft Cap (16707) | 11.6 |  |  | 2.3 | 13.9 | 12.8 | 13.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 184 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 15.7 |  |  |  | 15.7 | 33.9 | 14.6 | top |  |
| 2 | Hunter's Trophy (278980) | 6.1 |  |  |  | 6.1 | 33.1 | 4.4 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 13.9 |  |  |  | 13.9 | 29.8 | 12.7 | top |  |
| 4 | Star of Mystaria (12103) | 5.8 |  |  |  | 5.8 | 28.0 | 4.6 | top, guide |  |
| 5 | Skywarden Pendant (278298) | 11.1 |  |  |  | 11.1 | 27.2 | 9.8 | top |  |
| 6 | Locket of Forbidden Love (279498) | 26.5 |  |  |  | 26.5 | 23.6 | 26.4 | top, current | yes |
| 7 | Nacreous Shell Necklace (22403) | 9.3 |  |  |  | 9.3 | 26.2 | 8.3 | top, guide |  |
| 8 | Seed of Unreason (278271) | 24.1 |  |  |  | 24.1 | 22.5 | 23.8 | top |  |
| 9 | Gorget of Remorse (278475) | 16.6 |  |  |  | 16.6 | 23.9 | 16.5 | top |  |
| 10 | Horn of Ve'han (275736) | 1.2 |  |  |  | 1.2 | 23.6 | 0.0 | top, guide |  |
| 11 | Beads of Ogre Might (22150) | 6.6 |  |  |  | 6.6 | 23.5 | 5.6 | top, guide |  |
| 12 | Sentimental Locket (276740) | 4.5 |  |  |  | 4.5 | 21.6 | 3.5 | top, guide |  |
| 13 | Pendant of Celerity (22340) | 4.8 |  |  |  | 4.8 | 21.5 | 3.6 | top, guide |  |
| 14 | Shockseed Amulet (278546) | 19.2 |  |  |  | 19.2 | 17.8 | 19.1 | top |  |
| 15 | Riptide Pendant (278933) | 18.9 |  |  |  | 18.9 | 17.6 | 18.8 | top |  |
| 16 | Eskhandar's Collar (18205) | 15.5 |  |  | 3.3 | 18.8 | 17.6 | 18.7 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 1.3 |  |  |  | 1.3 | 18.5 | 0.5 | top |  |
| 18 | Mark of Fordring (15411) | 16.4 |  |  |  | 16.4 | 15.2 | 16.3 | top, guide |  |
| 19 | Lady Maye's Pendant (14558) | 15.7 |  |  |  | 15.7 | 15.1 | 15.5 | top, guide |  |
| 20 | Tempest Talisman (18317) | 15.1 |  |  |  | 15.1 | 13.9 | 14.9 | top |  |
| 21 | Jeweled Amulet of Cainwyn (1443) | 13.7 |  |  |  | 13.7 | 13.2 | 13.6 | top |  |
| 22 | Great Bear's Mark (278323) | 13.2 |  |  |  | 13.2 | 12.1 | 13.6 | top |  |
| 23 | Whisperchain Amulet (278453) | 13.6 |  |  |  | 13.6 | 12.5 | 13.4 | top |  |
| 24 | Emberfury Talisman (12929) | 12.8 |  |  |  | 12.8 | 11.7 | 12.6 | top |  |
| 25 | Beads of Ogre Mojo (22149) | 12.4 |  |  |  | 12.4 | 11.9 | 12.3 | top |  |
| 26 | Amulet of the Darkmoon (19491) | 12.3 |  |  |  | 12.3 | 11.2 | 12.0 | top, guide |  |
| 27 | Demon Worshipper's Necklace (287035) | 12.2 |  |  |  | 12.2 | 11.7 | 12.0 | top |  |
| 28 | Umbrinoth's Heart (278913) | 12.0 |  |  |  | 12.0 | 11.5 | 12.0 | top |  |
| 29 | Prismatic Pendant of the Gorilla (12048, suffix 952) | 11.5 |  |  |  | 11.5 | 11.1 | 11.4 | top |  |
| 94 | Lei of Lilies (1315) | 1.0 |  |  |  | 1.0 | 1.0 | 1.2 | unvalued: unmodelled use |  |

## shoulder (47 of 1637 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 18.5 |  |  |  | 18.5 | 54.0 | 16.5 | top |  |
| 2 | Pauldrons of the Hollow God (278431) | 21.8 |  |  |  | 21.8 | 46.8 | 20.1 | top |  |
| 3 | Deepburn Mantle (278946) | 22.4 |  |  |  | 22.4 | 46.7 | 20.8 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 21.1 |  |  |  | 21.1 | 44.4 | 19.6 | top |  |
| 5 | Skyhowl Spaulder (278959) | 23.5 |  |  |  | 23.5 | 39.7 | 22.4 | top |  |
| 6 | Pauldrons of The Five Thunders (227003) | 15.8 |  |  | 3.2 | 19.0 | 35.6 | 17.9 | top, guide |  |
| 7 | Spaulders of the King's Hunt (278410) | 17.1 |  |  |  | 17.1 | 34.9 | 15.6 | top |  |
| 8 | Spiritcaller Spaulders (280956) | 28.8 |  |  | 5.4 | 34.1 | 32.4 | 34.5 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 9 | Truestrike Shoulders (12927) | 7.0 |  |  |  | 7.0 | 32.6 | 5.6 | top, guide |  |
| 10 | Mantle of Malignant Ascension (279482) | 30.8 |  |  |  | 30.8 | 29.0 | 30.5 | top |  |
| 11 | Spiritcaller Spaulders (273934) | 25.0 |  |  | 5.4 | 30.4 | 28.8 | 30.7 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Soulstealer Mantle (13374) | 13.9 |  |  |  | 13.9 | 30.6 | 12.7 | top |  |
| 13 | Hermit's Pauldron (275737) | 8.2 |  |  |  | 8.2 | 30.3 | 7.1 | top, guide |  |
| 14 | Wyrmhide Spaulders (12082) | 4.2 |  |  |  | 4.2 | 29.9 | 2.8 | top, guide |  |
| 15 | Spritewing Mantle (278263) | 29.7 |  |  |  | 29.7 | 28.0 | 29.2 | top |  |
| 16 | Savage Gladiator Shoulders (277117) | 6.5 |  |  | 5.8 | 12.3 | 29.3 | 11.4 | top, guide |  |
| 17 | Twin Fang Mantle (278660) | 21.9 |  |  |  | 21.9 | 29.2 | 21.1 | top |  |
| 18 | Spiritcaller Mantle (280962) | 26.3 |  |  | 1.9 | 28.2 | 26.6 | 27.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 19 | Sunken Spaulders (278442) | 26.6 |  |  |  | 26.6 | 24.9 | 26.1 | top |  |
| 20 | Spaulders of The Five Thunders (227019) | 22.0 |  |  | 3.2 | 25.1 | 23.7 | 25.4 | top, guide |  |
| 21 | Mantle of the Timbermaw (19050) | 25.0 |  |  |  | 25.0 | 23.3 | 24.6 | top, guide |  |
| 22 | Spiritcaller Mantle (276540) | 22.9 |  |  | 1.9 | 24.8 | 23.3 | 24.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 23 | Death's Clutch (14503) | 15.3 |  |  |  | 15.3 | 24.8 | 14.5 | top, guide |  |
| 25 | Shroud of the Nathrezim (18720) | 23.2 |  |  |  | 23.2 | 21.6 | 22.9 | top |  |
| 26 | Ironfeather Shoulders (15067) | 18.5 |  |  | 4.1 | 22.6 | 21.8 | 22.4 | top |  |
| 27 | Darkspear Shoulderguards (272958) | 22.5 |  |  |  | 22.5 | 21.6 | 22.1 | top |  |
| 28 | Defiler's Mail Pauldrons (20203) | 20.1 |  |  | 2.3 | 22.3 | 21.4 | 22.0 | top, guide |  |
| 29 | Darkspear Shoulderpads (272103) | 20.8 |  |  |  | 20.8 | 20.0 | 20.5 | top |  |
| 30 | Darkspear Shoulders (272104) | 20.8 |  |  |  | 20.8 | 20.0 | 20.5 | top |  |
| 32 | Darkspear Epaulets (272106) | 20.7 |  |  |  | 20.7 | 18.4 | 20.0 | top, guide |  |
| 34 | Defiler's Chain Pauldrons (20158) | 17.7 |  |  | 2.3 | 19.9 | 18.6 | 19.3 | set partner |  |
| 36 | Defiler's Lizardhide Shoulders (20175) | 18.7 |  |  | 1.1 | 19.8 | 18.7 | 19.4 | set partner |  |
| 37 | Wildheart Spaulders (16718) | 14.0 |  |  | 4.8 | 18.8 | 18.3 | 18.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Magister's Mantle (16689) | 16.2 |  |  | 2.5 | 18.7 | 18.1 | 18.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Devout Mantle (16695) | 14.6 |  |  | 2.5 | 17.1 | 16.5 | 16.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Defiler's Epaulets (20176) | 15.6 |  |  | 1.1 | 16.7 | 16.3 | 16.6 | set partner |  |
| 46 | Pauldrons of Elements (16669) | 13.6 |  |  | 3.0 | 16.6 | 16.0 | 16.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Defiler's Leather Shoulders (20194) | 13.9 |  |  | 2.3 | 16.2 | 15.1 | 15.8 | set partner |  |
| 50 | Dreadmist Mantle (16701) | 13.4 |  |  | 2.5 | 15.8 | 15.3 | 15.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Spiritcaller Epaulets (280944) | 14.5 |  |  | 1.2 | 15.7 | 15.1 | 15.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 60 | Mantle of The Five Thunders (227011) | 11.3 |  |  | 3.2 | 14.5 | 14.0 | 14.5 | set partner |  |
| 76 | Spiritcaller Epaulets (273938) | 12.3 |  |  | 1.2 | 13.6 | 13.1 | 13.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 78 | Shadowcraft Spaulders (16708) | 8.6 |  |  | 2.3 | 10.9 | 13.4 | 10.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Defias Enforcer's Shoulderpads (276741) | 11.7 |  |  |  | 11.7 | 10.9 | 11.6 | unvalued: set not in the sim |  |
| 108 | Stormshroud Shoulders (15058) | 10.3 |  |  | 0.8 | 11.2 | 10.1 | 11.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 109 | Beaststalker's Mantle (16679) | 8.8 |  |  | 2.3 | 11.1 | 10.5 | 10.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (32 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 15.0 |  |  | 3.3 | 18.4 | 34.4 | 17.2 | top |  |
| 2 | Astral Veil (278539) | 14.7 |  |  |  | 14.7 | 33.1 | 13.6 | top, current | yes |
| 3 | Omenfur Pelt (278962) | 8.1 |  |  |  | 8.1 | 29.7 | 6.5 | top |  |
| 4 | Arcanoweave Cloak (272411) | 12.2 |  |  |  | 12.2 | 29.0 | 11.2 | top, guide |  |
| 5 | Decayer's Drape (278270) | 12.1 |  |  |  | 12.1 | 28.7 | 11.1 | top |  |
| 6 | Cloak of the Unerring (278412) | 11.7 |  |  |  | 11.7 | 28.3 | 10.7 | top |  |
| 7 | Howler's Furs (272414) | 7.5 |  |  |  | 7.5 | 24.4 | 6.6 | top, guide |  |
| 8 | Regent's Veil (278550) | 4.5 |  |  |  | 4.5 | 21.6 | 3.5 | top |  |
| 9 | Cloak of Wild Majesty (280205) | 19.3 |  |  |  | 19.3 | 18.4 | 19.3 | top |  |
| 10 | Sapphiron Drape (17078) | 19.0 |  |  |  | 19.0 | 17.9 | 18.8 | top |  |
| 11 | Cloak of Flames (3475) | 0.9 |  |  |  | 0.9 | 18.2 | 0.0 | top |  |
| 12 | Stalwart Cloak (272415) | 0.9 |  |  |  | 0.9 | 18.2 | 0.0 | top |  |
| 13 | Cloak of the Verdant Conclave (278446) | 16.5 |  |  |  | 16.5 | 14.9 | 17.1 | top |  |
| 14 | Drape of the Black Thorn (278215) | 16.9 |  |  |  | 16.9 | 15.6 | 16.7 | top |  |
| 15 | Shroud of Bygone Thrones (278514) | 16.3 |  |  |  | 16.3 | 15.3 | 15.9 | top |  |
| 16 | Heliotrope Cloak (18496) | 16.2 |  |  |  | 16.2 | 15.0 | 15.9 | top, guide |  |
| 17 | Tattered Kirin Tor Cloak (286994) | 5.2 |  |  |  | 5.2 | 13.6 | 4.6 | top |  |
| 18 | Windserpent Scaled Cloak (284866) | 4.3 |  |  |  | 4.3 | 12.4 | 3.6 | top |  |
| 19 | Hide of the Wild (18510) | 11.6 |  |  |  | 11.6 | 11.1 | 11.5 | top |  |
| 20 | Royal Tribunal Cloak (13376) | 11.5 |  |  |  | 11.5 | 11.0 | 11.3 | top |  |
| 21 | Shroud of the Exile (15421) | 11.3 |  |  |  | 11.3 | 10.8 | 11.2 | top |  |
| 22 | Phantom Commander Cloak (278259) | 11.1 |  |  |  | 11.1 | 10.0 | 10.7 | top |  |
| 23 | Cloak of the Cosmos (18389) | 11.1 |  |  |  | 11.1 | 10.7 | 10.9 | top |  |
| 24 | Master's Cloak of the Gorilla (10249, suffix 951) | 10.9 |  |  |  | 10.9 | 10.5 | 10.8 | top |  |
| 25 | Adventurer's Cape of the Gorilla (10258, suffix 951) | 10.9 |  |  |  | 10.9 | 10.5 | 10.8 | top |  |
| 26 | Masterwork Cape of the Gorilla (10267, suffix 951) | 10.9 |  |  |  | 10.9 | 10.5 | 10.8 | top |  |
| 27 | Supreme Cape of the Gorilla (15437, suffix 951) | 10.9 |  |  |  | 10.9 | 10.5 | 10.8 | top |  |
| 28 | Fel Cape (279269) | 10.9 |  |  |  | 10.9 | 9.9 | 10.8 | top |  |
| 29 | Cape of the Black Baron (13340) | 10.4 |  |  |  | 10.4 | 9.5 | 10.1 | guide |  |
| 53 | Pale Moon Cloak (18734) | 4.8 |  |  |  | 4.8 | 9.8 | 4.6 | guide |  |
| 57 | Cloak of the Fleshborer (280062) | 9.3 |  |  |  | 9.3 | 8.7 | 9.1 | guide |  |
| 68 | Shroud of Domination (22337) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | guide |  |

## chest (43 of 2524 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 24.3 |  |  |  | 24.3 | 56.0 | 22.1 | top |  |
| 2 | Robe of Withered Boughs (278236) | 21.3 |  |  |  | 21.3 | 54.9 | 19.3 | top |  |
| 3 | Vest of the Lightless Sky (278509) | 35.0 |  |  |  | 35.0 | 49.3 | 33.4 | top |  |
| 4 | Blightbark Hauberk (278251) | 21.8 |  |  |  | 21.8 | 48.5 | 20.3 | top |  |
| 5 | Ritualforged Breastplate (280210) | 29.8 |  |  |  | 29.8 | 45.9 | 28.7 | top |  |
| 6 | Spiritcaller Armor (280955) | 38.6 |  |  | 5.4 | 44.0 | 41.8 | 43.5 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 7 | Robes of Dark Summons (280057) | 10.3 |  |  |  | 10.3 | 40.9 | 8.6 | top |  |
| 8 | Breastplate of the Drowned Moon (278931) | 40.1 |  |  |  | 40.1 | 37.6 | 39.6 | top |  |
| 9 | Dawn Armor (252483) | 25.4 |  |  |  | 25.4 | 39.9 | 23.6 | top, guide |  |
| 10 | Chain of the Dark Elder (278314) | 39.2 |  |  |  | 39.2 | 37.0 | 38.7 | top |  |
| 11 | Chain of The Five Thunders (227024) | 35.8 |  |  | 3.2 | 39.0 | 36.9 | 38.6 | top, guide |  |
| 12 | Wildfang Chainmail (278544) | 22.7 |  |  |  | 22.7 | 38.4 | 21.0 | top |  |
| 13 | Starshaper Vestments (278307) | 37.5 |  |  |  | 37.5 | 35.3 | 37.1 | top |  |
| 14 | Cuirass of the Broken Oath (278275) | 36.4 |  |  |  | 36.4 | 33.3 | 35.4 | top |  |
| 15 | Breastplate of Bloodthirst (12757) | 20.6 |  |  |  | 20.6 | 36.2 | 19.2 | top |  |
| 16 | Savage Gladiator Chain (11726) | 28.9 |  |  | 5.8 | 34.7 | 32.2 | 34.2 | top, guide |  |
| 17 | Tunic of the Restless (278449) | 13.1 |  |  |  | 13.1 | 34.0 | 11.3 | top |  |
| 18 | Furbolg Rib Protector (280084) | 9.1 |  |  |  | 9.1 | 34.0 | 7.3 | top |  |
| 19 | Timbermaw Tunic (252484) | 33.9 |  |  |  | 33.9 | 31.4 | 33.4 | top, guide |  |
| 20 | Spiritcaller Embrace (280961) | 31.6 |  |  | 1.9 | 33.5 | 31.6 | 33.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Gloomhide Chestguard (278422) | 33.1 |  |  |  | 33.1 | 31.2 | 32.9 | top |  |
| 22 | Onyxia Scale Breastplate (15141) | 32.8 |  |  |  | 32.8 | 30.5 | 32.4 | top, guide |  |
| 23 | Vest of Unshackled Beasts (278541) | 30.4 |  |  |  | 30.4 | 29.1 | 30.1 | top |  |
| 24 | Vest of The Five Thunders (227004) | 26.6 |  |  | 3.2 | 29.7 | 28.6 | 29.6 | top, guide |  |
| 25 | Tunic of The Five Thunders (227016) | 25.7 |  |  | 3.2 | 28.8 | 27.2 | 28.6 | top |  |
| 26 | Ogre Forged Hauberk (18530) | 26.7 |  |  |  | 26.7 | 24.5 | 26.1 | top, guide |  |
| 27 | Tombstone Breastplate (13944) | 26.7 |  |  |  | 26.7 | 24.5 | 26.4 | top, guide |  |
| 28 | Shadowcraft Tunic (16721) | 11.5 |  |  | 2.3 | 13.8 | 26.4 | 12.7 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Vest of Elements (16666) | 23.0 |  |  | 3.0 | 26.0 | 25.1 | 25.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Alanna's Embrace (13314) | 25.8 |  |  |  | 25.8 | 24.6 | 25.5 | top |  |
| 31 | Cutthroat Chestguard (276739) | 8.4 |  |  |  | 8.4 | 25.3 | 7.5 | guide |  |
| 32 | Magister's Robes (16688) | 22.0 |  |  | 2.5 | 24.4 | 23.5 | 24.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Beaststalker's Tunic (16674) | 20.1 |  |  | 2.3 | 22.5 | 21.0 | 22.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Ironfeather Breastplate (15066) | 17.6 |  |  | 4.1 | 21.7 | 20.9 | 21.8 | set partner |  |
| 47 | Stormshroud Armor (15056) | 20.7 |  |  | 0.8 | 21.5 | 19.5 | 21.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 55 | Devout Robe (16690) | 18.0 |  |  | 2.5 | 20.5 | 19.8 | 20.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Spiritcaller Breastplate (280950) | 19.2 |  |  | 1.2 | 20.4 | 19.6 | 20.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 57 | Bloodmail Hauberk (14611) | 15.1 |  |  | 4.6 | 19.7 | 19.3 | 19.6 | set partner |  |
| 62 | Wildheart Vest (16706) | 14.8 |  |  | 4.8 | 19.6 | 19.0 | 19.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Robe (16700) | 15.8 |  |  | 2.5 | 18.2 | 17.6 | 18.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Defias Enforcer's Chest (287020) | 15.5 |  |  |  | 15.5 | 14.2 | 15.1 | unvalued: set not in the sim |  |
| 228 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (34 of 1504 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 8.7 |  |  |  | 8.7 | 33.6 | 6.9 | top |  |
| 2 | Kindred Bands (278499) | 14.7 |  |  |  | 14.7 | 30.8 | 13.2 | top |  |
| 3 | Dreamsap Wristguards (278542) | 12.5 |  |  |  | 12.5 | 29.2 | 11.6 | top |  |
| 4 | Moonwake Bands (278210) | 7.9 |  |  |  | 7.9 | 24.8 | 7.1 | top |  |
| 5 | Vambraces of Echoing Stone (279494) | 23.9 |  |  |  | 23.9 | 22.3 | 23.6 | top, current | yes |
| 6 | Stillwind's Bindings (278502) | 6.7 |  |  |  | 6.7 | 23.2 | 5.5 | top |  |
| 7 | Black Court Bindings (279047) | 5.8 |  |  |  | 5.8 | 22.8 | 4.8 | top |  |
| 8 | Slashclaw Bracers (13211) | 4.2 |  |  |  | 4.2 | 21.1 | 3.2 | top, guide |  |
| 9 | Blackmist Armguards (12966) | 3.5 |  |  |  | 3.5 | 20.6 | 2.5 | top, guide |  |
| 10 | Bracers of Unending Watch (278978) | 20.3 |  |  |  | 20.3 | 19.2 | 20.2 | top |  |
| 11 | Snowdrift Bindings (278321) | 18.8 |  |  |  | 18.8 | 17.8 | 18.5 | top |  |
| 12 | Time-Forgotten Bindings (287041) | 1.3 |  |  |  | 1.3 | 18.5 | 0.4 | top |  |
| 13 | Bracers of Natural Order (278458) | 18.3 |  |  |  | 18.3 | 17.5 | 18.1 | top |  |
| 14 | Wildheart Bracers (16714) | 12.6 |  |  | 4.8 | 17.4 | 16.9 | 17.2 | top, guide: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Bands of The Five Thunders (227017) | 13.5 |  |  | 3.2 | 16.7 | 16.1 | 16.6 | top, guide |  |
| 16 | Bindings of The Five Thunders (227001) | 12.5 |  |  | 3.2 | 15.7 | 15.1 | 15.5 | top |  |
| 17 | Bindings of Elements (16671) | 7.7 |  |  | 3.0 | 10.7 | 15.6 | 10.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Bracers of Elsewhere (278943) | 15.4 |  |  |  | 15.4 | 14.7 | 15.3 | top |  |
| 19 | Bracers of the Unmade King (280208) | 14.6 |  |  |  | 14.6 | 13.9 | 14.4 | top |  |
| 20 | Dryad's Wrist Bindings (19595) | 14.2 |  |  |  | 14.2 | 13.6 | 14.2 | top |  |
| 21 | Windtalker's Wristguards (19582) | 14.1 |  |  |  | 14.1 | 13.5 | 14.1 | top, guide |  |
| 22 | Tranquil Wristguards (279256) | 14.0 |  |  |  | 14.0 | 13.4 | 13.9 | top, guide |  |
| 23 | Sky-Shorn Bracers (278473) | 13.4 |  |  |  | 13.4 | 12.4 | 12.9 | top |  |
| 24 | Stormroot Bindings (278213) | 13.1 |  |  |  | 13.1 | 12.6 | 13.1 | top |  |
| 25 | Forest Stalker's Bracers (19587) | 12.8 |  |  |  | 12.8 | 11.7 | 12.5 | top, guide |  |
| 26 | Spitfire Bracers (20481) | 12.6 |  |  |  | 12.6 | 11.8 | 12.5 | top |  |
| 27 | Magister's Bindings (16683) | 9.9 |  |  | 2.5 | 12.3 | 11.9 | 12.2 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Dryad's Wrist Bindings (19596) | 12.1 |  |  |  | 12.1 | 11.6 | 12.1 | top |  |
| 30 | Windtalker's Wristguards (19583) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top |  |
| 33 | Bracers of The Five Thunders (227009) | 8.5 |  |  | 3.2 | 11.7 | 11.3 | 11.7 | set partner |  |
| 34 | Dreadmist Bracers (16703) | 8.9 |  |  | 2.5 | 11.3 | 11.0 | 11.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Devout Bracers (16697) | 7.0 |  |  | 2.5 | 9.5 | 9.2 | 9.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Beaststalker's Bindings (16681) | 5.7 |  |  | 2.3 | 8.1 | 7.4 | 7.8 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Shadowcraft Bracers (16710) | 5.7 |  |  | 2.3 | 8.1 | 7.4 | 7.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (42 of 1775 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 24.6 |  |  |  | 24.6 | 56.2 | 22.7 | top |  |
| 2 | Spiritcaller Grips (280952) | 21.9 |  |  | 5.4 | 27.2 | 43.6 | 26.2 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 3 | Legionmaster's Handgrips (278988) | 24.5 |  |  |  | 24.5 | 43.5 | 23.3 | top |  |
| 4 | Thunderwake Handguards (278510) | 15.4 |  |  |  | 15.4 | 38.9 | 14.0 | top |  |
| 5 | Spiritcaller Grips (273933) | 18.7 |  |  | 5.4 | 24.1 | 38.9 | 23.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 6 | Gloves of Distant Self (278971) | 35.2 |  |  |  | 35.2 | 32.8 | 34.7 | top |  |
| 7 | Starbreaker Gauntlets (278496) | 35.0 |  |  |  | 35.0 | 33.0 | 34.7 | top |  |
| 8 | Spiritcaller Gloves (280958) | 16.2 |  |  | 1.9 | 18.1 | 34.7 | 17.2 | top, guide: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 9 | Gauntlets of The Five Thunders (227006) | 14.7 |  |  | 3.2 | 17.9 | 34.5 | 16.9 | top |  |
| 10 | Gloves of Bitter Service (278464) | 16.4 |  |  |  | 16.4 | 34.2 | 15.7 | top |  |
| 11 | Skyfury Gauntlets (20133) | 17.0 |  |  |  | 17.0 | 33.0 | 15.9 | top, guide |  |
| 12 | Spiritcaller Gloves (276539) | 14.0 |  |  | 1.9 | 15.9 | 30.8 | 15.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 13 | Mirewoven Mitts (278413) | 10.0 |  |  |  | 10.0 | 30.3 | 8.9 | top |  |
| 14 | Voone's Vice Grips (13963) | 4.9 |  |  |  | 4.9 | 30.3 | 3.3 | top, guide |  |
| 15 | Storm Gauntlets (12632) | 8.3 | 4.4 |  |  | 12.7 | 29.6 | 11.8 | top |  |
| 16 | Gloves of Unbound Thought (279485) | 29.5 |  |  |  | 29.5 | 27.7 | 29.1 | top |  |
| 17 | Talons of the Iron Raven (279503) | 28.2 |  |  |  | 28.2 | 25.7 | 28.9 | top |  |
| 18 | Gauntlets of Elements (16672) | 10.3 |  |  | 3.0 | 13.3 | 28.4 | 12.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Longwatch Handguards (278205) | 28.3 |  |  |  | 28.3 | 25.8 | 27.5 | top |  |
| 20 | Stormshroud Gloves (21278) | 11.3 |  |  | 0.8 | 12.1 | 28.3 | 11.0 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 21 | Fists of The Five Thunders (227022) | 24.5 |  |  | 3.2 | 27.6 | 26.0 | 27.3 | top, guide |  |
| 22 | Dreadmist Wraps (16705) | 7.2 |  |  | 2.5 | 9.6 | 26.6 | 8.7 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Bloodmail Gauntlets (14615) | 21.8 |  |  | 4.6 | 26.4 | 25.0 | 26.1 | top, guide |  |
| 24 | Gloves of Stolen Divinity (280209) | 25.3 |  |  |  | 25.3 | 23.0 | 24.7 | top |  |
| 27 | Grips of Influence (278552) | 22.9 |  |  |  | 22.9 | 21.9 | 22.8 | top |  |
| 28 | Gloves of Flourishing Grace (278407) | 22.7 |  |  |  | 22.7 | 21.2 | 22.3 | top |  |
| 30 | Gemcutter's Grips (278918) | 20.9 |  |  |  | 20.9 | 19.5 | 20.8 | top |  |
| 31 | Gordok's Gauntlets (18367) | 20.7 |  |  |  | 20.7 | 19.3 | 20.4 | top |  |
| 32 | Soulwake Gauntlets (278438) | 19.8 |  |  |  | 19.8 | 18.4 | 19.7 | top |  |
| 33 | Brightspark Gloves (18387) | 19.8 |  |  |  | 19.8 | 18.4 | 19.4 | top |  |
| 34 | Gordok's Gloves (18368) | 19.7 |  |  |  | 19.7 | 18.0 | 19.2 | top, guide |  |
| 35 | Spiritcaller Gauntlets (280949) | 18.2 |  |  | 1.2 | 19.5 | 18.8 | 19.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 38 | Savage Gladiator Grips (11730) | 13.0 |  |  | 5.8 | 18.8 | 18.1 | 18.5 | set partner |  |
| 42 | Devilsaur Gauntlets (15063) | 16.9 |  |  | 0.9 | 17.8 | 16.5 | 17.7 | guide |  |
| 45 | Spiritcaller Gauntlets (273937) | 15.7 |  |  | 1.2 | 16.9 | 16.3 | 16.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 49 | Timbermaw Brawlers (19049) | 16.0 |  |  |  | 16.0 | 14.9 | 15.7 | guide |  |
| 64 | Magister's Gloves (16684) | 12.1 |  |  | 2.5 | 14.5 | 14.0 | 14.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Beaststalker's Gloves (16676) | 11.9 |  |  | 2.3 | 14.3 | 13.4 | 14.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Grasp of The Five Thunders (227014) | 11.0 |  |  | 3.2 | 14.1 | 13.7 | 14.2 | set partner |  |
| 84 | Wildheart Gloves (16717) | 8.3 |  |  | 4.8 | 13.1 | 12.8 | 13.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Shadowcraft Gloves (16712) | 10.6 |  |  | 2.3 | 13.0 | 12.1 | 12.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Devout Gloves (16692) | 9.1 |  |  | 2.5 | 11.5 | 11.2 | 11.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (40 of 1621 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 28.1 |  |  |  | 28.1 | 42.9 | 26.4 | top, current | yes |
| 2 | Wildkeeper's Cord (278204) | 15.3 |  |  |  | 15.3 | 40.8 | 13.9 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 24.7 |  |  |  | 24.7 | 37.5 | 23.8 | top |  |
| 4 | Girdle of The Five Thunders (227018) | 15.8 |  |  | 3.2 | 18.9 | 35.5 | 17.9 | top, guide |  |
| 5 | Lover's Guile (278965) | 15.2 |  |  |  | 15.2 | 34.7 | 13.7 | top |  |
| 6 | Waistband of Ala'ro (278320) | 17.4 |  |  |  | 17.4 | 33.9 | 16.3 | top |  |
| 7 | Webwoven Sash (278659) | 15.7 |  |  |  | 15.7 | 32.3 | 14.6 | top |  |
| 8 | Winterhide Cinch (278616) | 31.0 |  |  |  | 31.0 | 28.7 | 31.0 | top |  |
| 9 | Clutch of Andros (13956) | 12.1 |  |  |  | 12.1 | 28.9 | 10.9 | top, guide |  |
| 10 | Ban'thok Sash (11662) | 11.8 |  |  |  | 11.8 | 28.5 | 10.7 | top |  |
| 11 | Belt of the Archmage (18405) | 28.0 |  |  |  | 28.0 | 26.2 | 27.6 | top, guide |  |
| 12 | Belt of Faded Steps (278416) | 27.7 |  |  |  | 27.7 | 26.0 | 27.3 | top |  |
| 13 | Grovemender's Cinch (278392) | 27.7 |  |  |  | 27.7 | 26.0 | 27.3 | top |  |
| 14 | Girdle of Soothing Winds (278295) | 27.6 |  |  |  | 27.6 | 25.9 | 27.2 | top |  |
| 15 | Cord of The Five Thunders (227008) | 23.1 |  |  | 3.2 | 26.2 | 24.7 | 25.9 | top |  |
| 16 | Marksman's Girdle (22232) | 9.3 |  |  |  | 9.3 | 25.7 | 8.0 | top, guide |  |
| 17 | Defiler's Mail Girdle (20195) | 20.3 |  |  | 2.3 | 22.6 | 21.2 | 22.2 | top |  |
| 18 | Starcaller Cord (279489) | 21.8 |  |  |  | 21.8 | 20.9 | 21.7 | top |  |
| 19 | Defiler's Lizardhide Girdle (20171) | 20.3 |  |  | 1.1 | 21.4 | 20.0 | 21.0 | top |  |
| 20 | Stormseeker's Girdle (272399) | 20.7 |  |  |  | 20.7 | 19.9 | 20.4 | top |  |
| 21 | Defiler's Cloth Girdle (20163) | 19.6 |  |  | 1.1 | 20.7 | 19.3 | 20.5 | top |  |
| 22 | Bloodmail Belt (14614) | 16.0 |  |  | 4.6 | 20.6 | 19.6 | 20.3 | top |  |
| 23 | Defiler's Chain Girdle (20150) | 18.3 |  |  | 2.3 | 20.5 | 19.2 | 20.4 | top |  |
| 24 | Defiler's Leather Girdle (20190) | 18.3 |  |  | 2.3 | 20.5 | 19.2 | 20.4 | top |  |
| 25 | Cincture of Possession (278428) | 20.1 |  |  |  | 20.1 | 19.2 | 19.9 | top |  |
| 26 | Cord of Elements (16673) | 16.9 |  |  | 3.0 | 19.9 | 19.2 | 19.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Girdle of Insight (18504) | 19.7 |  |  |  | 19.7 | 18.9 | 19.4 | top, guide |  |
| 28 | Belt of Endless Marches (278256) | 19.7 |  |  |  | 19.7 | 18.1 | 19.1 | top |  |
| 29 | Ferocity of the Timbermaw (227805) | 19.7 |  |  |  | 19.7 | 18.3 | 19.4 | top |  |
| 30 | Sash of The Five Thunders (227010) | 16.1 |  |  | 3.2 | 19.2 | 18.3 | 19.1 | set partner |  |
| 31 | Warpwood Binding (18393) | 18.8 |  |  |  | 18.8 | 17.1 | 18.3 | guide |  |
| 32 | Windseeker's Belt (272410) | 18.7 |  |  |  | 18.7 | 17.9 | 18.7 | guide |  |
| 33 | Magister's Belt (16685) | 16.2 |  |  | 2.5 | 18.6 | 18.0 | 18.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Wildheart Belt (16716) | 12.3 |  |  | 4.8 | 17.1 | 16.6 | 17.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Devout Belt (16696) | 14.0 |  |  | 2.5 | 16.5 | 15.9 | 16.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Beaststalker's Belt (16680) | 13.9 |  |  | 2.3 | 16.3 | 15.4 | 16.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Might of the Timbermaw (19044) | 16.0 |  |  |  | 16.0 | 14.9 | 15.7 | guide |  |
| 46 | Verek's Leash (22242) | 16.0 |  |  |  | 16.0 | 15.1 | 15.7 | guide |  |
| 47 | Dreadmist Belt (16702) | 13.5 |  |  | 2.5 | 15.9 | 15.4 | 15.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Shadowcraft Belt (16713) | 10.6 |  |  | 2.3 | 13.0 | 12.1 | 12.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (44 of 2006 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 25.0 |  |  |  | 25.0 | 51.5 | 23.2 | top |  |
| 2 | Dreadspun Legwraps (278934) | 26.2 |  |  |  | 26.2 | 50.4 | 24.6 | top |  |
| 3 | Moonscribe Trousers (278520) | 30.5 |  |  |  | 30.5 | 46.5 | 29.1 | top |  |
| 4 | Leggings of the White Summit (278319) | 22.7 |  |  |  | 22.7 | 43.6 | 21.3 | top |  |
| 5 | Miststalker Leggings (278414) | 42.5 |  |  |  | 42.5 | 39.5 | 42.0 | top |  |
| 6 | Spiritcaller Leggings (280954) | 35.8 |  |  | 5.4 | 41.2 | 39.1 | 40.8 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 7 | Overgrowth Leggings (279516) | 24.4 |  |  |  | 24.4 | 40.6 | 23.2 | top |  |
| 8 | Outrider's Chain Leggings (22673) | 24.7 |  |  |  | 24.7 | 39.3 | 22.9 | top |  |
| 9 | Kilt of The Five Thunders (227005) | 18.9 |  |  | 3.2 | 22.1 | 38.5 | 21.1 | top |  |
| 10 | Leggings of Ancient Council (278443) | 36.6 |  |  |  | 36.6 | 34.2 | 36.2 | top |  |
| 11 | Ironfeather Leggings (252486) | 36.5 |  |  |  | 36.5 | 34.4 | 36.2 | top, guide |  |
| 12 | Spiritcaller Leggings (273932) | 31.0 |  |  | 5.4 | 36.4 | 34.5 | 36.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Prestor's Stride (278553) | 19.7 |  |  |  | 19.7 | 35.4 | 18.1 | top |  |
| 14 | Pristine Scorpid Leggings (252606) | 35.0 |  |  |  | 35.0 | 32.9 | 34.9 | top, guide |  |
| 15 | Leggings of Borrowed Flesh (278436) | 34.9 |  |  |  | 34.9 | 32.0 | 33.9 | top |  |
| 16 | Legguards of Bitter Cold (278611) | 33.5 |  |  |  | 33.5 | 31.6 | 33.1 | top |  |
| 17 | Kilt of Eternal Devotion (278967) | 33.2 |  |  |  | 33.2 | 31.3 | 32.8 | top |  |
| 18 | Outrider's Lizardhide Pants (22741) | 33.0 |  |  |  | 33.0 | 31.4 | 32.7 | top |  |
| 19 | Blademaster Leggings (12963) | 16.9 |  |  |  | 16.9 | 32.9 | 15.8 | top, guide |  |
| 20 | Outrider's Mail Leggings (22676) | 31.4 |  |  |  | 31.4 | 29.9 | 31.1 | top |  |
| 21 | Magister's Leggings (16687) | 14.0 |  |  | 2.5 | 16.4 | 31.4 | 15.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Spiritcaller Pants (280947) | 28.4 |  |  | 1.2 | 29.6 | 27.9 | 29.4 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 24 | Cabochon-Stitched Leggings (278663) | 29.5 |  |  |  | 29.5 | 27.6 | 29.2 | top |  |
| 25 | Dusksong Dungarees (278294) | 28.5 |  |  |  | 28.5 | 25.3 | 28.3 | top |  |
| 27 | Spiritcaller Kilt (280960) | 26.1 |  |  | 1.9 | 28.0 | 26.9 | 27.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 29 | Legplates of The Five Thunders (227020) | 24.3 |  |  | 3.2 | 27.5 | 26.5 | 27.2 | top, guide |  |
| 30 | Red Dragonscale Leggings (252603) | 27.1 |  |  |  | 27.1 | 26.0 | 26.7 | top |  |
| 31 | Legwraps of Gathering Flame (278970) | 26.5 |  |  |  | 26.5 | 24.8 | 26.1 | top |  |
| 32 | Spiritcaller Pants (273936) | 25.2 |  |  | 1.2 | 26.4 | 24.8 | 26.2 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Chaps of Faded Reverie (278408) | 26.3 |  |  |  | 26.3 | 25.6 | 26.1 | top |  |
| 34 | Bloodmail Legguards (14612) | 21.0 |  |  | 4.6 | 25.6 | 24.4 | 25.2 | guide |  |
| 35 | Defias Enforcer's Legguards (276746) | 8.6 |  |  |  | 8.6 | 24.9 | 7.3 | unvalued: set not in the sim |  |
| 38 | Spiritcaller Kilt (276538) | 22.3 |  |  | 1.9 | 24.2 | 23.2 | 24.0 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 42 | Wildheart Kilt (16719) | 18.5 |  |  | 4.8 | 23.3 | 22.6 | 23.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Devilsaur Leggings (15062) | 21.1 |  |  | 0.9 | 22.0 | 20.6 | 21.9 | guide |  |
| 46 | Beaststalker's Pants (16678) | 19.7 |  |  | 2.3 | 22.0 | 20.4 | 21.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Stormshroud Pants (15057) | 20.7 |  |  | 0.8 | 21.5 | 19.5 | 21.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 51 | Warbear Woolies (15065) | 21.0 |  |  |  | 21.0 | 19.6 | 20.7 | guide |  |
| 55 | Kilt of Elements (16668) | 17.7 |  |  | 3.0 | 20.7 | 20.0 | 20.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 69 | Savage Gladiator Leggings (11728) | 13.0 |  |  | 5.8 | 18.8 | 17.7 | 18.4 | set partner |  |
| 78 | Leggings of The Five Thunders (227012) | 14.7 |  |  | 3.2 | 17.9 | 17.3 | 17.9 | set partner |  |
| 92 | Dreadmist Leggings (16699) | 14.6 |  |  | 2.5 | 17.0 | 16.4 | 17.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Devout Skirt (16694) | 13.7 |  |  | 2.5 | 16.1 | 15.6 | 16.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Shadowcraft Pants (16709) | 10.5 |  |  | 2.3 | 12.8 | 11.6 | 12.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 1688 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 17.1 |  |  |  | 17.1 | 49.2 | 15.3 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 20.7 |  |  |  | 20.7 | 40.0 | 18.9 | top |  |
| 3 | Spiritcaller Treads (280953) | 31.0 |  |  | 5.4 | 36.4 | 34.5 | 36.1 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 4 | Shriekstep Slippers (278463) | 13.9 |  |  |  | 13.9 | 35.7 | 12.4 | top |  |
| 5 | Bloodmail Boots (14616) | 14.4 |  |  | 4.6 | 19.1 | 35.5 | 17.9 | top, guide |  |
| 6 | Spiritcaller Treads (273935) | 27.5 |  |  | 5.4 | 32.9 | 31.2 | 32.6 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 7 | Kayser's Boots of Precision (22231) | 13.2 |  |  |  | 13.2 | 29.9 | 12.0 | top, guide |  |
| 8 | Grovewalker Treads (278211) | 13.7 |  |  |  | 13.7 | 29.7 | 12.3 | top |  |
| 9 | Ashleaf Treads (278409) | 9.2 |  |  |  | 9.2 | 29.6 | 8.1 | top |  |
| 10 | Greaves of Withering Despair (22240) | 11.3 |  |  |  | 11.3 | 28.1 | 10.3 | top, guide |  |
| 11 | Windreaver Greaves (13967) | 10.9 |  |  |  | 10.9 | 27.2 | 9.6 | top, guide |  |
| 12 | Phasewalkers (278301) | 26.1 |  |  |  | 26.1 | 24.9 | 25.9 | top |  |
| 13 | Footpads of Secret Trysts (278966) | 25.4 |  |  |  | 25.4 | 23.7 | 25.3 | top |  |
| 14 | Treads of The Five Thunders (227023) | 19.2 |  |  | 3.2 | 22.3 | 21.7 | 22.3 | top, guide |  |
| 15 | Footwraps of Serenity (278455) | 22.1 |  |  |  | 22.1 | 20.6 | 22.0 | top |  |
| 16 | Slippers of The Five Thunders (227007) | 18.8 |  |  | 3.2 | 21.9 | 21.2 | 21.9 | top |  |
| 17 | Flickerstep Treads (278937) | 21.7 |  |  |  | 21.7 | 20.9 | 21.5 | top |  |
| 18 | Spiritcaller Boots (280959) | 19.2 |  |  | 1.9 | 21.1 | 20.2 | 20.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 19 | Sayaadstep Sandals (278556) | 20.8 |  |  |  | 20.8 | 20.0 | 20.6 | top |  |
| 20 | Stillwater Striders (278930) | 20.3 |  |  |  | 20.3 | 18.1 | 19.6 | top |  |
| 21 | Footpads of Final Judgment (278976) | 19.8 |  |  |  | 19.8 | 19.0 | 19.6 | top |  |
| 22 | Pulsewalker Boots (278919) | 19.5 |  |  |  | 19.5 | 17.4 | 18.9 | top |  |
| 23 | Legionstriders (278266) | 18.8 |  |  |  | 18.8 | 18.0 | 18.6 | top |  |
| 24 | Spiritcaller Boots (276541) | 16.7 |  |  | 1.9 | 18.6 | 17.9 | 18.5 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 25 | Foreststalker Treads (278480) | 18.4 |  |  |  | 18.4 | 16.4 | 17.8 | top |  |
| 26 | Footwraps of the Fallen Watch (278254) | 16.8 |  |  |  | 16.8 | 16.1 | 16.8 | top |  |
| 27 | Dragonrider Boots (18102) | 16.8 |  |  |  | 16.8 | 16.1 | 16.6 | top |  |
| 29 | Savage Gladiator Greaves (11731) | 10.3 |  |  | 5.8 | 16.1 | 15.2 | 15.8 | set partner |  |
| 30 | Spiritcaller Greaves (280945) | 14.5 |  |  | 1.2 | 15.7 | 15.1 | 15.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 31 | Greaves of The Five Thunders (227015) | 12.2 |  |  | 3.2 | 15.4 | 15.0 | 15.5 | set partner |  |
| 32 | Magister's Boots (16682) | 12.9 |  |  | 2.5 | 15.3 | 14.8 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Shadowcraft Boots (16711) | 8.3 |  |  | 2.3 | 10.7 | 14.9 | 10.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Spiritcaller Greaves (273939) | 12.3 |  |  | 1.2 | 13.6 | 13.1 | 13.5 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 57 | Boots of Elements (16670) | 10.3 |  |  | 3.0 | 13.3 | 12.6 | 13.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Wildheart Boots (16715) | 8.1 |  |  | 4.8 | 12.9 | 12.6 | 13.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 70 | Defiler's Chain Greaves (20154) | 10.5 |  |  | 2.3 | 12.7 | 11.8 | 12.3 | set partner |  |
| 71 | Defiler's Mail Greaves (20199) | 10.5 |  |  | 2.3 | 12.7 | 11.8 | 12.3 | set partner |  |
| 80 | Defiler's Lizardhide Boots (20167) | 11.5 |  |  | 1.1 | 12.6 | 11.9 | 12.4 | set partner |  |
| 88 | Beaststalker's Boots (16675) | 9.8 |  |  | 2.3 | 12.1 | 11.1 | 11.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Scalegut Treaders (275618) | 12.0 |  |  |  | 12.0 | 11.2 | 11.8 | guide |  |
| 105 | Devout Sandals (16691) | 8.7 |  |  | 2.5 | 11.1 | 10.8 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Dreadmist Sandals (16704) | 8.5 |  |  | 2.5 | 10.9 | 10.6 | 11.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | Defiler's Cloth Boots (20159) | 9.6 |  |  | 1.1 | 10.7 | 10.3 | 10.6 | set partner |  |
| 114 | Defiler's Leather Boots (20186) | 8.3 |  |  | 2.3 | 10.6 | 9.9 | 10.4 | set partner |  |
| 158 | Stormcloth Boots (10039) | 6.9 |  |  |  | 6.9 | 6.5 | 6.9 | unvalued: set not in the sim |  |
| 162 | Defias Enforcer's Prowlers (287021) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | unvalued: set not in the sim |  |

## finger (36 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 15.0 |  |  |  | 15.0 | 41.5 | 13.2 | top, current | yes |
| 2 | Signet of Darkhallow (278981) | 15.7 |  |  |  | 15.7 | 35.7 | 14.5 | top |  |
| 3 | Gloomrunner's Ring (278426) | 6.4 |  |  |  | 6.4 | 31.6 | 4.7 | top |  |
| 4 | Don Julio's Band (19325) | 14.5 |  |  |  | 14.5 | 30.6 | 13.4 | top, guide |  |
| 5 | Ring of Last Light (278311) | 17.1 |  |  |  | 17.1 | 29.7 | 16.2 | top |  |
| 6 | Channeler's Ring (272406) | 12.9 |  |  |  | 12.9 | 29.6 | 11.8 | top, guide |  |
| 7 | Band of the Bound Wyrm (278395) | 7.4 |  |  |  | 7.4 | 29.5 | 6.2 | top |  |
| 8 | Ring of Violet Diamonds (278921) | 26.4 |  |  |  | 26.4 | 24.7 | 26.7 | top, current | yes |
| 9 | Warden's Signet of Ferocity (275981) | 8.9 |  |  |  | 8.9 | 25.8 | 8.0 | top, guide |  |
| 10 | Watcher's Signet of Ferocity (275976) | 8.0 |  |  |  | 8.0 | 24.9 | 7.0 | top |  |
| 11 | Ring of Demonic Guile (18314) | 7.5 |  |  |  | 7.5 | 24.7 | 6.5 | top, guide |  |
| 12 | Loop of Lingering Echoes (278433) | 24.5 |  |  |  | 24.5 | 23.0 | 24.3 | top |  |
| 13 | Tracker's Signet of Ferocity (275972) | 6.6 |  |  |  | 6.6 | 23.5 | 5.6 | top |  |
| 14 | Rune Band of Wizardry (22339) | 6.3 |  |  |  | 6.3 | 23.2 | 5.3 | top, guide |  |
| 15 | Cutthroat's Signet (272408) | 6.3 |  |  |  | 6.3 | 22.9 | 5.1 | top, guide |  |
| 16 | Blackstone Ring (17713) | 5.6 |  |  |  | 5.6 | 22.6 | 4.7 | top, guide |  |
| 17 | Initiate's Signet of Ferocity (275968) | 5.6 |  |  |  | 5.6 | 22.6 | 4.7 | top |  |
| 18 | Tarnished Elven Ring (18500) | 4.8 |  |  |  | 4.8 | 21.5 | 3.6 | top |  |
| 19 | Venomvessel Ring (280015) | 1.6 |  |  |  | 1.6 | 20.5 | 0.7 | top, guide |  |
| 20 | Dragonslayer's Signet (18403) | 19.7 |  |  |  | 19.7 | 18.3 | 19.4 | top |  |
| 21 | Nighthunt Signet (278547) | 18.5 |  |  |  | 18.5 | 17.4 | 18.2 | top |  |
| 22 | Band of the Better Half (284716) | 17.7 |  |  |  | 17.7 | 16.3 | 18.2 | top, guide |  |
| 23 | Ring of Feral Hunger (279512) | 17.8 |  |  |  | 17.8 | 17.1 | 17.7 | top |  |
| 24 | Warden's Signet of Brilliance (275982) | 17.3 |  |  |  | 17.3 | 16.0 | 17.1 | top |  |
| 25 | Watcher's Signet of Brilliance (275977) | 16.5 |  |  |  | 16.5 | 15.2 | 16.3 | top |  |
| 28 | Don Rodrigo's Band (21563) | 14.9 |  |  |  | 14.9 | 13.6 | 14.7 | top |  |
| 29 | Don Mauricio's Band of Domination (22433) | 14.8 |  |  |  | 14.8 | 13.6 | 14.7 | top |  |
| 30 | Tracker's Signet of Brilliance (275973) | 14.4 |  |  |  | 14.4 | 13.2 | 14.3 | top |  |
| 31 | Amalgam's Band (22326) | 14.4 |  |  |  | 14.4 | 13.4 | 14.2 | top, guide |  |
| 32 | The Uncertain Circle (278945) | 14.1 |  |  |  | 14.1 | 12.4 | 14.1 | top |  |
| 33 | Initiate's Signet of Brilliance (275969) | 13.6 |  |  |  | 13.6 | 12.5 | 13.4 | top |  |
| 34 | Eye of Orgrimmar (12545) | 13.3 |  |  |  | 13.3 | 12.7 | 13.3 | top |  |
| 35 | Seal of Rivendare (13345) | 13.3 |  |  |  | 13.3 | 12.8 | 13.1 | top |  |
| 36 | Painweaver Band (13098) | 13.1 |  |  |  | 13.1 | 12.0 | 13.0 | guide |  |
| 39 | Engraved Band (260219) | 12.9 |  |  |  | 12.9 | 12.1 | 12.9 | guide |  |
| 149 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |

## trinket (63 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 1.1 | 3.9 |  |  | 5.0 | 25.6 | 3.9 | top, current | yes |
| 2 | Smolderweb's Eye (13213) | 0.9 |  |  |  | 0.9 | 18.2 | 0.0 | top, guide |  |
| 3 | Rune of the Guard Captain (19120) | 3.9 |  |  |  | 3.9 | 15.9 | 3.3 | top, guide |  |
| 4 | Darkmoon Card: Maelstrom (19289) | 0.0 | 15.7 |  |  | 15.7 | 15.7 | 15.7 | top, guide |  |
| 5 | Heart of Wyrmthalak (22321) | 0.0 | 15.5 |  |  | 15.5 | 15.5 | 15.5 | top, current | yes |
| 6 | Blackhand's Breadth (13965) | 10.3 | 5.0 |  |  | 15.3 | 14.3 | 15.1 | top, guide |  |
| 7 | Hand of Justice (11815) | 2.8 | 11.5 |  |  | 14.3 | 14.2 | 14.3 | top, guide |  |
| 8 | Cannonball Runner (13382) | 0.5 | 3.2 |  |  | 3.7 | 12.3 | 3.2 | top, guide |  |
| 9 | Inverted Stopwatch (278975) | 11.9 |  |  |  | 11.9 | 11.1 | 11.9 | top |  |
| 10 | Eye of the Beast (13968) | 10.3 | 1.5 |  |  | 11.8 | 10.8 | 11.6 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 7.9 | 0.2 |  |  | 8.1 | 7.2 | 8.5 | top, guide |  |
| 12 | Jewel of the Guard Captain (270225) | 8.4 |  |  |  | 8.4 | 7.8 | 8.4 | top, guide |  |
| 13 | Behemoth Bones (280065) | 8.0 |  |  |  | 8.0 | 7.6 | 8.0 | top, guide |  |
| 14 | Weakness Analyzer (272438) | 7.4 | 0.3 |  |  | 7.7 | 7.4 | 7.7 | top, guide |  |
| 15 | Royal Seal of Eldre'Thalas (18471) | 7.4 |  |  |  | 7.4 | 7.0 | 7.4 | top |  |
| 16 | Counterattack Lodestone (18537) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top, guide |  |
| 17 | The Hanging Thread (278939) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top |  |
| 18 | Lucky Shovelnose Tuft (280060) | 6.3 |  |  |  | 6.3 | 6.0 | 6.4 | top, guide |  |
| 19 | Infernal Lasso (219345) | 3.3 | 3.1 |  |  | 6.4 | 6.2 | 6.4 | top |  |
| 20 | Scalding Flamehoof (280074) | 6.2 |  |  |  | 6.2 | 5.8 | 6.1 | top, guide |  |
| 21 | Briarwood Reed (12930) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | top |  |
| 22 | Chained Essence of Eranikus (10455) | 0.0 | 5.9 |  |  | 5.9 | 5.9 | 5.9 | top, guide |  |
| 23 | Bolt's Charged Eyeball (280032) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 24 | Vigilance Charm (18370) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | top, guide |  |
| 30 | Smokey's Lighter (13171) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | guide |  |
| 32 | Burst of Knowledge (11832) | 1.4 | 1.1 |  |  | 2.5 | 2.8 | 2.6 | guide |  |
| 37 | Flamebreak Talisman (280071) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | guide |  |
| 44 | Ankh of Life (1713) | 0.8 |  |  |  | 0.8 | 0.8 | 0.9 | unvalued: unmodelled use |  |
| 47 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 59 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 99 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 118 | Mindtap Talisman (18371) | 1.0 | -14.6 |  |  | -13.6 | -13.4 | -13.5 | guide |  |

## mainhand (52 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chopper (278669) | 22.5 |  | -12.2 |  | 10.3 | 34.3 | 8.0 | top, top two-hand |  |
| 2 | Wyr'raendor, the Rotcleaver (278217) | 14.7 | 16.5 |  |  | 31.1 | 30.5 | 31.2 | top, top two-hand, current | yes |
| 3 | Abysswalker Greathammer (280206) | 13.7 | 15.6 | -1.1 |  | 28.1 | 27.5 | 28.1 | top, top two-hand |  |
| 4 | Worldspine Maul (278427) | 29.7 |  | -3.4 |  | 26.2 | 24.4 | 26.1 | top, top two-hand |  |
| 5 | Parallax (278671) | 71.4 |  | -72.3 |  | -0.9 | -4.1 | -1.0 | top, top two-hand |  |
| 6 | Soulrip Staff (278229) | 72.1 | 0.3 | -73.5 |  | -1.1 | -5.4 | -1.7 | top, top two-hand |  |
| 7 | Sorlandris, Branch of a Thousand Shapes (278477) | 27.6 |  | -29.6 |  | -2.0 | -3.9 | -2.7 | top, top two-hand |  |
| 8 | Flameslash Crescent (280056) | 26.1 |  | -56.6 |  | -30.6 | -6.3 | -32.2 | top, top two-hand, guide |  |
| 9 | Forest Defender's Axe (279260) | 20.6 |  | -27.3 |  | -6.7 | -7.7 | -6.7 | top, top two-hand, guide |  |
| 10 | The Unstoppable Force (19323) | 29.8 |  | -37.2 |  | -7.4 | -9.8 | -7.7 | top, top two-hand, guide: unmodelled chance on hit |  |
| 11 | Treant's Bane (18538) | 25.7 | 20.7 | -54.0 |  | -7.5 | -9.8 | -7.9 | top, top two-hand, guide |  |
| 12 | Gallowsbough (278664) | 59.4 |  | -67.5 |  | -8.1 | -11.5 | -8.7 | top |  |
| 13 | Brain Hacker (1263) | 10.3 | 13.5 | -38.0 |  | -14.1 | -15.2 | -14.3 | top, guide |  |
| 14 | Pylon Poker (287046) | 14.7 |  | -53.0 |  | -38.3 | -21.7 | -39.1 | top |  |
| 15 | Ancient Verdict (278991) | 10.1 |  | -33.5 |  | -23.4 | -23.8 | -23.4 | top |  |
| 16 | Stormcarver (250617) | 20.7 |  | -44.8 |  | -24.0 | -24.9 | -24.0 | top, guide |  |
| 17 | The Blackrock Slicer (13285) | 0.0 | 22.8 | -47.0 |  | -24.2 | -24.2 | -24.2 | top, guide |  |
| 18 | Arcanite Reaper (12784) | 14.5 |  | -38.8 |  | -24.3 | -24.9 | -24.3 | top, guide |  |
| 19 | Ironbark Staff (20220) | 65.6 |  | -89.9 |  | -24.3 | -28.4 | -24.8 | top |  |
| 20 | Seeping Willow (12969) | 0.0 | 19.5 | -44.7 |  | -25.1 | -25.1 | -25.1 | top, guide |  |
| 21 | Taran Icebreaker (2915) | 0.0 | 20.7 | -47.1 |  | -26.5 | -26.5 | -26.5 | top |  |
| 22 | Brutehammer of Magic (15267, suffix 990707) | 39.5 |  | -67.0 |  | -27.5 | -29.2 | -27.8 | top |  |
| 26 | Hammer of Thundering Hooves (280018) | 22.5 |  | -53.5 |  | -31.1 | -32.6 | -31.2 | guide |  |
| 27 | Hammer of the Titans (12796) | 7.6 |  | -39.0 |  | -31.4 | -31.7 | -31.4 | unvalued: unmodelled chance on hit |  |
| 32 | Bonecrusher (18420) | 23.5 |  | -63.1 |  | -39.6 | -41.1 | -39.7 | guide |  |
| 68 | Dark Iron Pulverizer (11608) | 0.0 |  | -64.8 |  | -64.8 | -64.8 | -64.8 | unvalued: unmodelled chance on hit |  |
| 76 | Spire of the Stoneshaper (12532) | 36.3 |  | -106.7 |  | -70.4 | -72.0 | -70.6 | unvalued: unmodelled use |  |
| 84 | Princess Theradras' Scepter (17766) | 0.0 |  | -72.5 |  | -72.5 | -72.5 | -72.5 | unvalued: unmodelled chance on hit |  |
| 88 | Ironfoe (11684) | 0.0 | 54.0 | -129.8 |  | -75.8 | -75.8 | -75.8 | top one-hand |  |
| 89 | Deathbringer (17068) | 0.0 | 8.3 | -85.0 |  | -76.6 | -76.6 | -76.6 | top one-hand |  |
| 90 | The Judge's Gavel (12528) | 0.0 |  | -77.2 |  | -77.2 | -77.2 | -77.2 | unvalued: unmodelled chance on hit |  |
| 92 | Enchanted Azsharite Felbane Staff (10698) | 9.4 |  | -88.9 |  | -79.6 | -80.0 | -79.6 | unvalued: unmodelled use |  |
| 95 | Deepscar Knucklebreaker (278555) | 9.4 |  | -91.6 |  | -82.2 | -82.9 | -82.3 | top one-hand |  |
| 101 | Dreadmire Hatchet (278227) | 6.1 |  | -90.8 |  | -84.7 | -85.0 | -84.7 | top one-hand |  |
| 103 | Bleakwood Hew (12769) | 5.6 |  | -91.9 |  | -86.4 | -86.6 | -86.4 | unvalued: unmodelled chance on hit |  |
| 111 | Bandalar's Grasp (278209) | 41.3 |  | -150.9 |  | -109.6 | -92.5 | -110.6 | top one-hand |  |
| 112 | Dark Iron Sunderer (11607) | 0.0 |  | -94.2 |  | -94.2 | -94.2 | -94.2 | unvalued: unmodelled chance on hit |  |
| 117 | Greenhammer (279261) | 4.0 |  | -119.8 |  | -115.8 | -98.9 | -116.9 | top one-hand |  |
| 118 | Stormwraith's Talon (278220) | 15.3 |  | -118.5 |  | -103.2 | -104.9 | -103.0 | top one-hand |  |
| 124 | Axe of the Deep Woods (811) | 0.0 | 13.5 | -120.8 |  | -107.3 | -107.3 | -107.3 | top one-hand |  |
| 129 | Frostbite (19103) | 7.6 |  | -118.1 |  | -110.5 | -110.8 | -110.5 | top one-hand |  |
| 130 | The Tangleclaw (278668) | 47.7 |  | -160.2 |  | -112.5 | -114.7 | -112.5 | top one-hand |  |
| 131 | Mass of McGowan (13006) | 5.1 |  | -120.3 |  | -115.3 | -115.5 | -115.3 | top one-hand |  |
| 140 | Demonfork (12621) | 0.0 |  | -126.1 |  | -126.1 | -126.1 | -126.1 | unvalued: unmodelled chance on hit |  |
| 169 | Eskhandar's Right Claw (18203) | 0.0 | 10.9 | -153.4 | 3.3 | -139.1 | -139.1 | -139.1 | set partner |  |
| 178 | Serenity (12781) | 0.0 |  | -144.3 |  | -144.3 | -144.3 | -144.3 | unvalued: unmodelled chance on hit |  |
| 231 | Hurd Smasher (13198) | 0.0 |  | -177.2 |  | -177.2 | -177.2 | -177.2 | unvalued: unmodelled chance on hit |  |
| 245 | Fist of the Damned (10804) | 0.0 |  | -185.8 |  | -185.8 | -185.8 | -185.8 | unvalued: unmodelled chance on hit |  |
| 251 | Fist of Stone (17733) | 0.3 |  | -188.8 |  | -188.4 | -188.5 | -188.4 | unvalued: unmodelled chance on hit |  |
| 252 | Fist of Stone (17943) | 0.0 |  | -188.4 |  | -188.4 | -188.4 | -188.4 | unvalued: unmodelled chance on hit |  |
| 282 | Enchanted Azsharite Felbane Dagger (10697) | 4.2 |  | -209.7 |  | -205.5 | -205.7 | -205.5 | unvalued: unmodelled use |  |
| 295 | Julie's Dagger (6660) | 0.0 |  | -215.2 |  | -215.2 | -215.2 | -215.2 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 15.2 |  |  |  | 15.2 | 31.8 | 14.2 | top, top shield |  |
| 2 | Observer's Shield (18485) | 9.2 |  |  |  | 9.2 | 26.1 | 8.1 | top, top shield |  |
| 3 | Scepter of Interminable Focus (22329) | 16.0 |  |  |  | 16.0 | 23.4 | 15.4 | top, top held |  |
| 4 | Cloud Stone (17737) | 5.5 |  |  |  | 5.5 | 19.1 | 4.6 | top, top held |  |
| 5 | Skull of Burning Shadows (13524) | 0.9 |  |  |  | 0.9 | 18.2 | 0.0 | top, top held |  |
| 6 | Ancient Cornerstone Grimoire (17067) | 17.3 |  |  |  | 17.3 | 16.6 | 17.2 | top, top held, unvalued: unmodelled use |  |
| 7 | Obsidian Bauble (18316) | 16.6 |  |  |  | 16.6 | 15.6 | 16.4 | top, top held |  |
| 8 | Rhombeard Protector (13205) | 13.6 |  |  |  | 13.6 | 13.1 | 13.5 | top, top shield |  |
| 9 | Evergreen Shield (279262) | 13.6 |  |  |  | 13.6 | 12.5 | 13.4 | top, top shield |  |
| 10 | Vial of Vile Liquid (284228) | 12.8 |  |  |  | 12.8 | 12.0 | 12.6 | top, top held |  |
| 11 | Despair's End (278405) | 12.2 |  |  |  | 12.2 | 11.7 | 12.0 | top, top held |  |
| 12 | Triumphant Shield of the Gorilla (15687, suffix 954) | 12.0 |  |  |  | 12.0 | 11.6 | 11.9 | top, top shield |  |
| 13 | High Councillor's Scepter of the Gorilla (15941, suffix 954) | 12.0 |  |  |  | 12.0 | 11.6 | 11.9 | top, top held |  |
| 14 | Master's Rod of the Gorilla (15942, suffix 954) | 12.0 |  |  |  | 12.0 | 11.6 | 11.9 | top, top held |  |
| 15 | Eternal Rod of the Gorilla (15989, suffix 954) | 12.0 |  |  |  | 12.0 | 11.6 | 11.9 | top, top held |  |
| 16 | Therazane's Touch (19315) | 11.9 |  |  |  | 11.9 | 11.4 | 11.9 | top, top held |  |
| 17 | Tome of Knowledge (13385) | 11.8 |  |  |  | 11.8 | 11.1 | 11.6 | top, top held |  |
| 18 | Mercurial Guard of the Gorilla (10158, suffix 952) | 11.5 |  |  |  | 11.5 | 11.1 | 11.4 | top, top shield |  |
| 19 | Masterwork Shield of the Gorilla (10271, suffix 952) | 11.5 |  |  |  | 11.5 | 11.1 | 11.4 | top, top shield |  |
| 20 | Hyperion Shield of the Gorilla (10367, suffix 952) | 11.5 |  |  |  | 11.5 | 11.1 | 11.4 | top, top shield |  |
| 21 | Exalted Shield of the Gorilla (14982, suffix 952) | 11.5 |  |  |  | 11.5 | 11.1 | 11.4 | top, top shield |  |
| 22 | Tome of the Lost (22253) | 11.5 |  |  |  | 11.5 | 11.0 | 11.4 | top |  |
| 23 | Spellbound Tome (18695) | 11.2 |  |  |  | 11.2 | 10.8 | 11.0 | top |  |
| 24 | Demon Guard of the Gorilla (10366, suffix 951) | 10.9 |  |  |  | 10.9 | 10.5 | 10.8 | top shield |  |
| 27 | Heroic Guard of the Gorilla (15887, suffix 951) | 10.9 |  |  |  | 10.9 | 10.5 | 10.8 | top shield |  |
| 39 | Book of the Dead (13353) | 10.1 |  |  |  | 10.1 | 9.7 | 10.1 | unvalued: unmodelled use |  |
| 112 | Testament of Hope (13315) | 2.8 |  |  |  | 2.8 | 2.7 | 2.9 | unvalued: unmodelled use |  |
| 148 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -1.7 |  |  |  | -1.7 | -1.2 | -1.3 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | top, guide |  |
| 3 | Burning Totem (272433) | 0.0 | 3.1 |  |  | 3.1 | 3.1 | 3.1 | top, guide |  |
| 4 | Totem of Elders (278963) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | top |  |
| 5 | Totem of Thunder (228176) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | top |  |
| 6 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


# Shortlist: enh

Made 2026-12-21 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d848dfe48bfa07cf5334`, in 48s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.9% (below 8% hit).

Final set: hit 7.9% (below 8% hit).

Weights per point (the six largest):

- current: Crit 9.6823, Expertise 6.8838, MeleeHaste 6.3793, SpellPenetration 0.8863, Hit 0.7879, SpellHaste 0.5197
- below 8% hit: Hit 17.3620, Crit 9.3455, Expertise 5.8298, MeleeHaste 5.8155, SpellPenetration 0.8417, Intellect 0.5038
- above 8% hit: Crit 10.1665, Expertise 6.7976, MeleeHaste 6.6847, SpellPenetration 0.8876, SpellHaste 0.7302, Intellect 0.5240

## head (40 of 1926 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 24.5 |  |  |  | 24.5 | 53.5 | 23.3 | top |  |
| 2 | Mask of the Unforgiven (13404) | 11.3 |  |  |  | 11.3 | 44.1 | 10.2 | top, guide |  |
| 3 | Thaloruun, Crown of the Wild King (278488) | 41.7 |  |  |  | 41.7 | 39.9 | 42.8 | top, current | yes |
| 4 | Crown of the Hollow Queen (278615) | 24.6 |  |  |  | 24.6 | 40.4 | 24.1 | top |  |
| 5 | Crown of the Crescent Hunt (278302) | 18.2 |  |  |  | 18.2 | 40.2 | 18.0 | top |  |
| 6 | Spiritcaller Headdress (280963) | 21.8 |  |  | 1.8 | 23.6 | 39.4 | 23.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 7 | Helm of the Murkwatch (278417) | 19.1 |  |  |  | 19.1 | 38.7 | 18.5 | top |  |
| 8 | Tempestwing Circlet (278280) | 37.1 |  |  |  | 37.1 | 36.2 | 38.3 | top |  |
| 9 | Scarlet Executioner's Guise (284086) | 13.2 |  |  |  | 13.2 | 37.9 | 12.2 | top, guide |  |
| 10 | Coif of The Five Thunders (227002) | 33.8 |  |  | 2.9 | 36.6 | 35.6 | 37.5 | top, guide |  |
| 11 | Black Dragonscale Helm (252605) | 35.6 |  |  |  | 35.6 | 35.4 | 37.1 | top, guide |  |
| 12 | Spiritcaller Crown (280957) | 31.3 |  |  | 5.0 | 36.3 | 34.6 | 36.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Blue Dragonscale Helm (252604) | 20.3 |  |  |  | 20.3 | 36.3 | 19.8 | top, guide |  |
| 14 | Hood of Twisted Renewal (278247) | 34.7 |  |  |  | 34.7 | 34.0 | 36.2 | top |  |
| 15 | Face of The Five Thunders (227021) | 32.2 |  |  | 2.9 | 35.1 | 34.1 | 35.9 | top, guide |  |
| 16 | Mask of Festering Madness (278237) | 14.5 |  |  |  | 14.5 | 34.6 | 14.1 | top |  |
| 17 | Cap of the Scarlet Savant (12752) | 29.6 |  |  |  | 29.6 | 28.8 | 30.8 | top |  |
| 18 | Skyfury Helm (20134) | 29.7 |  |  |  | 29.7 | 28.9 | 30.7 | top, guide |  |
| 19 | Spellweaver's Turban (22267) | 14.4 |  |  |  | 14.4 | 30.6 | 13.8 | top |  |
| 20 | Eye of Rend (12587) | 22.4 |  |  |  | 22.4 | 29.9 | 22.8 | top, guide |  |
| 21 | Chief Architect's Monocle (11839) | 13.0 |  |  |  | 13.0 | 29.5 | 12.6 | top |  |
| 22 | Phantomspeaker Mask (278450) | 26.9 |  |  |  | 26.9 | 26.5 | 27.9 | top |  |
| 24 | Crown of The Five Thunders (227013) | 22.9 |  |  | 2.9 | 25.8 | 25.4 | 26.7 | top |  |
| 25 | Helmet of Ten Storms (16947) | 25.6 |  |  |  | 25.6 | 25.2 | 26.6 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Cowl of Winter's Grace (278313) | 25.4 |  |  |  | 25.4 | 24.7 | 26.1 | top |  |
| 27 | Circlet of Preserved Moments (278940) | 25.2 |  |  |  | 25.2 | 24.5 | 25.6 | top |  |
| 29 | Coif of Elements (16667) | 20.2 |  |  | 3.0 | 23.2 | 22.9 | 23.7 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Helm of Latent Power (18807) | 22.6 |  |  |  | 22.6 | 22.1 | 23.4 | top |  |
| 31 | Ragefury Eyepatch (11735) | 22.4 |  |  |  | 22.4 | 21.6 | 23.3 | top |  |
| 32 | Magister's Crown (16686) | 19.8 |  |  | 2.5 | 22.3 | 21.9 | 22.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Wildheart Cowl (16720) | 15.3 |  |  | 4.8 | 20.1 | 20.1 | 20.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Dreadmist Mask (16698) | 17.5 |  |  | 2.5 | 20.0 | 19.8 | 20.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Devout Crown (16693) | 15.1 |  |  | 2.5 | 17.6 | 17.6 | 18.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Beaststalker's Cap (16677) | 12.9 |  |  | 2.3 | 15.2 | 15.6 | 15.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Spiritcaller Helmet (280951) | 13.8 |  |  | 0.9 | 14.7 | 14.9 | 15.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 105 | Defias Enforcer's Mask (287019) | 13.9 |  |  |  | 13.9 | 12.5 | 13.8 | unvalued: set not in the sim |  |
| 108 | Savage Gladiator Helm (11729) | 7.8 |  |  | 5.3 | 13.1 | 13.1 | 13.3 | set partner |  |
| 120 | Shadowcraft Cap (16707) | 9.3 |  |  | 2.3 | 11.6 | 12.1 | 12.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 181 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 184 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 15.1 |  |  |  | 15.1 | 32.8 | 14.3 | top |  |
| 2 | Hunter's Trophy (278980) | 5.0 |  |  |  | 5.0 | 31.7 | 4.0 | top |  |
| 3 | Onyxia Tooth Pendant (18404) | 12.7 |  |  |  | 12.7 | 29.0 | 12.5 | top |  |
| 4 | Skywarden Pendant (278298) | 9.7 |  |  |  | 9.7 | 26.3 | 9.4 | top |  |
| 5 | Star of Mystaria (12103) | 4.6 |  |  |  | 4.6 | 26.2 | 3.7 | top, guide |  |
| 6 | Locket of Forbidden Love (279498) | 24.5 |  |  |  | 24.5 | 23.1 | 25.4 | top, current | yes |
| 7 | Nacreous Shell Necklace (22403) | 8.6 |  |  |  | 8.6 | 24.9 | 7.9 | top, guide |  |
| 8 | Seed of Unreason (278271) | 22.6 |  |  |  | 22.6 | 21.9 | 23.3 | top |  |
| 9 | Gorget of Remorse (278475) | 16.5 |  |  |  | 16.5 | 23.2 | 16.0 | top |  |
| 10 | Beads of Ogre Might (22150) | 6.4 |  |  |  | 6.4 | 22.7 | 5.6 | top, guide |  |
| 11 | Horn of Ve'han (275736) | 1.0 |  |  |  | 1.0 | 22.6 | 0.0 | top, guide |  |
| 12 | Sentimental Locket (276740) | 4.3 |  |  |  | 4.3 | 20.7 | 3.5 | top, guide |  |
| 13 | Pendant of Celerity (22340) | 3.9 |  |  |  | 3.9 | 20.7 | 3.3 | top, guide |  |
| 14 | Shockseed Amulet (278546) | 18.5 |  |  |  | 18.5 | 17.8 | 19.0 | top |  |
| 15 | Riptide Pendant (278933) | 18.2 |  |  |  | 18.2 | 17.5 | 18.7 | top |  |
| 16 | Eskhandar's Collar (18205) | 14.8 |  |  | 3.1 | 17.9 | 17.3 | 18.3 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 0.8 |  |  |  | 0.8 | 17.5 | 0.1 | top |  |
| 18 | Mark of Fordring (15411) | 15.7 |  |  |  | 15.7 | 15.1 | 16.2 | top, guide |  |
| 19 | Lady Maye's Pendant (14558) | 14.2 |  |  |  | 14.2 | 13.9 | 14.5 | top, guide |  |
| 20 | Tempest Talisman (18317) | 13.6 |  |  |  | 13.6 | 13.3 | 14.2 | top |  |
| 21 | Whisperchain Amulet (278453) | 13.0 |  |  |  | 13.0 | 12.5 | 13.5 | top |  |
| 22 | Great Bear's Mark (278323) | 12.9 |  |  |  | 12.9 | 11.6 | 12.8 | top |  |
| 23 | Emberfury Talisman (12929) | 12.2 |  |  |  | 12.2 | 11.7 | 12.6 | top |  |
| 24 | Jeweled Amulet of Cainwyn (1443) | 11.7 |  |  |  | 11.7 | 11.6 | 12.0 | top |  |
| 25 | Beads of Ogre Mojo (22149) | 11.5 |  |  |  | 11.5 | 11.2 | 11.7 | top |  |
| 26 | Demon Worshipper's Necklace (287035) | 11.2 |  |  |  | 11.2 | 10.9 | 11.4 | top |  |
| 27 | Amulet of the Darkmoon (19491) | 11.0 |  |  |  | 11.0 | 11.1 | 11.3 | top, guide |  |
| 28 | Prismatic Pendant of the Gorilla (12048, suffix 952) | 10.6 |  |  |  | 10.6 | 10.4 | 10.8 | top |  |
| 29 | Umbrinoth's Heart (278913) | 10.5 |  |  |  | 10.5 | 10.4 | 10.7 | top |  |
| 94 | Lei of Lilies (1315) | -0.0 |  |  |  | -0.0 | 0.3 | 0.2 | unvalued: unmodelled use |  |

## shoulder (48 of 1637 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 17.5 |  |  |  | 17.5 | 51.8 | 16.0 | top |  |
| 2 | Deepburn Mantle (278946) | 21.6 |  |  |  | 21.6 | 45.7 | 20.9 | top |  |
| 3 | Pauldrons of the Hollow God (278431) | 19.8 |  |  |  | 19.8 | 44.2 | 19.0 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 19.5 |  |  |  | 19.5 | 42.2 | 18.6 | top |  |
| 5 | Skyhowl Spaulder (278959) | 22.4 |  |  |  | 22.4 | 38.2 | 21.8 | top |  |
| 6 | Pauldrons of The Five Thunders (227003) | 14.8 |  |  | 2.9 | 17.6 | 33.8 | 17.0 | top, guide |  |
| 7 | Spaulders of the King's Hunt (278410) | 14.5 |  |  |  | 14.5 | 32.9 | 14.2 | top |  |
| 8 | Spiritcaller Spaulders (280956) | 27.5 |  |  | 5.0 | 32.5 | 30.7 | 32.6 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 9 | Truestrike Shoulders (12927) | 6.8 |  |  |  | 6.8 | 31.4 | 5.6 | top, guide |  |
| 10 | Mantle of Malignant Ascension (279482) | 29.0 |  |  |  | 29.0 | 28.1 | 29.7 | top |  |
| 11 | Spiritcaller Spaulders (273934) | 24.0 |  |  | 5.0 | 29.0 | 27.3 | 29.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 12 | Wyrmhide Spaulders (12082) | 4.0 |  |  |  | 4.0 | 28.7 | 2.8 | top, guide |  |
| 13 | Hermit's Pauldron (275737) | 7.1 |  |  |  | 7.1 | 28.6 | 6.2 | top, guide |  |
| 14 | Soulstealer Mantle (13374) | 12.0 |  |  |  | 12.0 | 28.4 | 11.5 | top |  |
| 15 | Twin Fang Mantle (278660) | 19.9 |  |  |  | 19.9 | 28.0 | 20.0 | top |  |
| 16 | Savage Gladiator Shoulders (277117) | 6.3 |  |  | 5.3 | 11.6 | 28.0 | 10.9 | top, guide |  |
| 17 | Spritewing Mantle (278263) | 27.1 |  |  |  | 27.1 | 26.4 | 27.9 | top |  |
| 18 | Spiritcaller Mantle (280962) | 24.5 |  |  | 1.8 | 26.3 | 25.6 | 27.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 19 | Sunken Spaulders (278442) | 24.2 |  |  |  | 24.2 | 23.6 | 25.0 | top |  |
| 20 | Mantle of the Timbermaw (19050) | 23.3 |  |  |  | 23.3 | 22.6 | 24.0 | top, guide |  |
| 21 | Spiritcaller Mantle (276540) | 21.3 |  |  | 1.8 | 23.1 | 22.5 | 23.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 22 | Spaulders of The Five Thunders (227019) | 20.8 |  |  | 2.9 | 23.7 | 22.2 | 23.8 | top, guide |  |
| 23 | Death's Clutch (14503) | 13.7 |  |  |  | 13.7 | 23.6 | 13.6 | top, guide |  |
| 25 | Shroud of the Nathrezim (18720) | 20.7 |  |  |  | 20.7 | 20.3 | 21.5 | top |  |
| 26 | Ironfeather Shoulders (15067) | 16.4 |  |  | 4.1 | 20.5 | 20.3 | 20.9 | top |  |
| 27 | Darkspear Shoulderguards (272958) | 20.4 |  |  |  | 20.4 | 19.9 | 20.8 | top |  |
| 28 | Defiler's Mail Pauldrons (20203) | 17.4 |  |  | 1.9 | 19.3 | 19.3 | 19.8 | top, guide |  |
| 29 | Darkspear Pauldrons (272105) | 18.1 |  |  |  | 18.1 | 18.3 | 19.1 | top |  |
| 30 | Darkspear Epaulets (272106) | 18.1 |  |  |  | 18.1 | 18.3 | 19.1 | top, guide |  |
| 31 | Darkspear Shoulderpads (272103) | 18.7 |  |  |  | 18.7 | 18.3 | 19.1 | top |  |
| 32 | Darkspear Shoulders (272104) | 18.7 |  |  |  | 18.7 | 18.3 | 19.1 | top |  |
| 33 | Defiler's Lizardhide Shoulders (20175) | 16.8 |  |  | 1.1 | 18.0 | 17.8 | 18.4 | set partner |  |
| 36 | Defiler's Chain Pauldrons (20158) | 14.9 |  |  | 1.9 | 16.8 | 17.1 | 17.5 | set partner |  |
| 38 | Magister's Mantle (16689) | 14.5 |  |  | 2.5 | 17.0 | 16.7 | 17.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Wildheart Spaulders (16718) | 12.1 |  |  | 4.8 | 16.9 | 16.8 | 17.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Devout Mantle (16695) | 12.4 |  |  | 2.5 | 14.8 | 14.8 | 15.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Pauldrons of Elements (16669) | 11.9 |  |  | 3.0 | 14.9 | 14.8 | 15.2 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Defiler's Epaulets (20176) | 13.7 |  |  | 1.1 | 14.8 | 14.6 | 15.2 | set partner |  |
| 48 | Dreadmist Mantle (16701) | 12.2 |  |  | 2.5 | 14.7 | 14.4 | 14.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Defiler's Leather Shoulders (20194) | 12.6 |  |  | 1.9 | 14.5 | 14.5 | 14.9 | set partner |  |
| 59 | Spiritcaller Epaulets (280944) | 12.3 |  |  | 0.9 | 13.2 | 13.2 | 13.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 69 | Shadowcraft Spaulders (16708) | 7.0 |  |  | 2.3 | 9.4 | 13.1 | 9.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Mantle of The Five Thunders (227011) | 9.5 |  |  | 2.9 | 12.4 | 12.4 | 12.7 | set partner |  |
| 83 | Spiritcaller Epaulets (273938) | 10.4 |  |  | 0.9 | 11.4 | 11.4 | 11.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 85 | Defias Enforcer's Shoulderpads (276741) | 11.3 |  |  |  | 11.3 | 10.9 | 11.6 | unvalued: set not in the sim |  |
| 96 | Stormshroud Shoulders (15058) | 9.7 |  |  | 1.1 | 10.8 | 10.5 | 11.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 116 | Beaststalker's Mantle (16679) | 7.0 |  |  | 2.3 | 9.3 | 9.6 | 9.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 178 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (31 of 1461 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 14.2 |  |  | 3.1 | 17.3 | 33.3 | 17.0 | top |  |
| 2 | Astral Veil (278539) | 13.8 |  |  |  | 13.8 | 31.6 | 13.1 | top, current | yes |
| 3 | Omenfur Pelt (278962) | 6.7 |  |  |  | 6.7 | 28.5 | 6.0 | top |  |
| 4 | Decayer's Drape (278270) | 11.8 |  |  |  | 11.8 | 27.9 | 11.1 | top |  |
| 5 | Arcanoweave Cloak (272411) | 11.5 |  |  |  | 11.5 | 27.7 | 10.8 | top, guide |  |
| 6 | Cloak of the Unerring (278412) | 11.0 |  |  |  | 11.0 | 27.4 | 10.4 | top |  |
| 7 | Howler's Furs (272414) | 7.3 |  |  |  | 7.3 | 23.6 | 6.5 | top, guide |  |
| 8 | Regent's Veil (278550) | 4.3 |  |  |  | 4.3 | 20.7 | 3.5 | top |  |
| 9 | Sapphiron Drape (17078) | 17.9 |  |  |  | 17.9 | 17.3 | 18.3 | top |  |
| 10 | Cloak of Wild Majesty (280205) | 17.1 |  |  |  | 17.1 | 15.6 | 17.8 | top |  |
| 11 | Cloak of Flames (3475) | 0.8 |  |  |  | 0.8 | 17.4 | 0.0 | top |  |
| 12 | Stalwart Cloak (272415) | 0.8 |  |  |  | 0.8 | 17.4 | 0.0 | top |  |
| 13 | Drape of the Black Thorn (278215) | 16.2 |  |  |  | 16.2 | 15.6 | 16.7 | top |  |
| 14 | Cloak of the Verdant Conclave (278446) | 16.0 |  |  |  | 16.0 | 14.1 | 15.9 | top |  |
| 15 | Heliotrope Cloak (18496) | 14.8 |  |  |  | 14.8 | 14.4 | 15.4 | top, guide |  |
| 16 | Shroud of Bygone Thrones (278514) | 14.6 |  |  |  | 14.6 | 14.5 | 14.9 | top |  |
| 17 | Tattered Kirin Tor Cloak (286994) | 4.5 |  |  |  | 4.5 | 12.7 | 4.2 | top |  |
| 18 | Windserpent Scaled Cloak (284866) | 3.5 |  |  |  | 3.5 | 12.0 | 3.3 | top |  |
| 19 | Hide of the Wild (18510) | 10.9 |  |  |  | 10.9 | 10.6 | 11.0 | top |  |
| 20 | Fel Cape (279269) | 10.3 |  |  |  | 10.3 | 9.9 | 10.8 | top |  |
| 21 | Royal Tribunal Cloak (13376) | 10.2 |  |  |  | 10.2 | 10.0 | 10.5 | top |  |
| 22 | Shroud of the Exile (15421) | 10.1 |  |  |  | 10.1 | 9.9 | 10.3 | top |  |
| 23 | Master's Cloak of the Gorilla (10249, suffix 951) | 10.1 |  |  |  | 10.1 | 9.8 | 10.3 | top |  |
| 24 | Adventurer's Cape of the Gorilla (10258, suffix 951) | 10.1 |  |  |  | 10.1 | 9.8 | 10.3 | top |  |
| 25 | Masterwork Cape of the Gorilla (10267, suffix 951) | 10.1 |  |  |  | 10.1 | 9.8 | 10.3 | top |  |
| 26 | Supreme Cape of the Gorilla (15437, suffix 951) | 10.1 |  |  |  | 10.1 | 9.8 | 10.3 | top |  |
| 27 | Cloak of the Cosmos (18389) | 10.0 |  |  |  | 10.0 | 9.8 | 10.2 | top |  |
| 31 | Cape of the Black Baron (13340) | 9.3 |  |  |  | 9.3 | 9.4 | 9.6 | guide |  |
| 33 | Pale Moon Cloak (18734) | 4.8 |  |  |  | 4.8 | 9.5 | 4.5 | guide |  |
| 57 | Shroud of Domination (22337) | 8.5 |  |  |  | 8.5 | 8.2 | 8.5 | guide |  |
| 59 | Cloak of the Fleshborer (280062) | 7.9 |  |  |  | 7.9 | 8.0 | 8.2 | guide |  |

## chest (43 of 2524 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 21.0 |  |  |  | 21.0 | 53.7 | 20.1 | top |  |
| 2 | Robe of Withered Boughs (278236) | 20.1 |  |  |  | 20.1 | 52.6 | 18.7 | top |  |
| 3 | Vest of the Lightless Sky (278509) | 32.5 |  |  |  | 32.5 | 48.4 | 32.8 | top |  |
| 4 | Blightbark Hauberk (278251) | 19.6 |  |  |  | 19.6 | 45.7 | 18.7 | top |  |
| 5 | Ritualforged Breastplate (280210) | 28.5 |  |  |  | 28.5 | 44.1 | 27.9 | top |  |
| 6 | Spiritcaller Armor (280955) | 36.3 |  |  | 5.0 | 41.3 | 40.1 | 42.1 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 7 | Robes of Dark Summons (280057) | 10.1 |  |  |  | 10.1 | 39.5 | 8.7 | top |  |
| 8 | Dawn Armor (252483) | 22.0 |  |  |  | 22.0 | 38.9 | 22.5 | top, guide |  |
| 9 | Breastplate of the Drowned Moon (278931) | 37.4 |  |  |  | 37.4 | 36.3 | 38.5 | top |  |
| 10 | Chain of The Five Thunders (227024) | 33.8 |  |  | 2.9 | 36.7 | 35.6 | 37.4 | top, guide |  |
| 11 | Chain of the Dark Elder (278314) | 36.5 |  |  |  | 36.5 | 35.8 | 37.2 | top |  |
| 12 | Starshaper Vestments (278307) | 35.3 |  |  |  | 35.3 | 34.1 | 36.1 | top |  |
| 13 | Wildfang Chainmail (278544) | 19.2 |  |  |  | 19.2 | 36.0 | 19.2 | top |  |
| 14 | Breastplate of Bloodthirst (12757) | 18.4 |  |  |  | 18.4 | 35.1 | 18.2 | top |  |
| 15 | Cuirass of the Broken Oath (278275) | 32.1 |  |  |  | 32.1 | 32.0 | 33.7 | top |  |
| 16 | Savage Gladiator Chain (11726) | 26.9 |  |  | 5.3 | 32.3 | 31.7 | 33.3 | top, guide |  |
| 17 | Tunic of the Restless (278449) | 10.7 |  |  |  | 10.7 | 32.8 | 10.3 | top |  |
| 18 | Timbermaw Tunic (252484) | 31.9 |  |  |  | 31.9 | 31.2 | 32.7 | top, guide |  |
| 19 | Furbolg Rib Protector (280084) | 7.4 |  |  |  | 7.4 | 32.6 | 6.7 | top |  |
| 20 | Spiritcaller Embrace (280961) | 28.9 |  |  | 1.8 | 30.7 | 30.0 | 31.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Gloomhide Chestguard (278422) | 29.9 |  |  |  | 29.9 | 29.3 | 30.9 | top |  |
| 22 | Onyxia Scale Breastplate (15141) | 29.0 |  |  |  | 29.0 | 28.8 | 30.2 | top, guide |  |
| 23 | Vest of Unshackled Beasts (278541) | 28.6 |  |  |  | 28.6 | 27.6 | 28.9 | top |  |
| 24 | Vest of The Five Thunders (227004) | 23.8 |  |  | 2.9 | 26.7 | 26.2 | 27.1 | top, guide |  |
| 25 | Tunic of The Five Thunders (227016) | 22.8 |  |  | 2.9 | 25.7 | 25.3 | 26.5 | top |  |
| 26 | Tombstone Breastplate (13944) | 25.4 |  |  |  | 25.4 | 24.5 | 26.4 | top, guide |  |
| 27 | Ogre Forged Hauberk (18530) | 24.0 |  |  |  | 24.0 | 23.8 | 25.0 | top, guide |  |
| 28 | Shadowcraft Tunic (16721) | 8.8 |  |  | 2.3 | 11.1 | 25.0 | 11.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Vest of Elements (16666) | 21.5 |  |  | 3.0 | 24.5 | 23.9 | 24.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Cutthroat Chestguard (276739) | 8.2 |  |  |  | 8.2 | 24.5 | 7.4 | guide |  |
| 31 | Alanna's Embrace (13314) | 24.1 |  |  |  | 24.1 | 23.4 | 24.4 | top |  |
| 33 | Magister's Robes (16688) | 19.2 |  |  | 2.5 | 21.7 | 21.5 | 22.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Stormshroud Armor (15056) | 19.4 |  |  | 1.1 | 20.5 | 19.8 | 21.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 40 | Beaststalker's Tunic (16674) | 17.2 |  |  | 2.3 | 19.5 | 19.8 | 20.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Ironfeather Breastplate (15066) | 14.8 |  |  | 4.1 | 18.9 | 19.0 | 19.4 | set partner |  |
| 61 | Devout Robe (16690) | 15.1 |  |  | 2.5 | 17.6 | 17.6 | 18.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Spiritcaller Breastplate (280950) | 16.2 |  |  | 0.9 | 17.1 | 17.1 | 17.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 65 | Bloodmail Hauberk (14611) | 13.2 |  |  | 4.0 | 17.2 | 17.1 | 17.5 | set partner |  |
| 74 | Wildheart Vest (16706) | 11.8 |  |  | 4.8 | 16.7 | 16.8 | 17.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Dreadmist Robe (16700) | 13.4 |  |  | 2.5 | 15.8 | 15.8 | 16.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Defias Enforcer's Chest (287020) | 13.9 |  |  |  | 13.9 | 14.0 | 14.3 | unvalued: set not in the sim |  |
| 228 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 237 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (35 of 1504 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nightwarden Bindings (278977) | 7.1 |  |  |  | 7.1 | 32.3 | 6.3 | top |  |
| 2 | Kindred Bands (278499) | 12.3 |  |  |  | 12.3 | 29.2 | 12.1 | top |  |
| 3 | Dreamsap Wristguards (278542) | 10.8 |  |  |  | 10.8 | 27.3 | 10.3 | top |  |
| 4 | Moonwake Bands (278210) | 7.0 |  |  |  | 7.0 | 23.5 | 6.3 | top |  |
| 5 | Vambraces of Echoing Stone (279494) | 22.8 |  |  |  | 22.8 | 22.0 | 23.4 | top, current | yes |
| 6 | Stillwind's Bindings (278502) | 5.5 |  |  |  | 5.5 | 22.3 | 5.0 | top |  |
| 7 | Black Court Bindings (279047) | 5.7 |  |  |  | 5.7 | 22.2 | 4.9 | top |  |
| 8 | Slashclaw Bracers (13211) | 3.0 |  |  |  | 3.0 | 19.8 | 2.4 | top, guide |  |
| 9 | Blackmist Armguards (12966) | 3.3 |  |  |  | 3.3 | 19.8 | 2.5 | top, guide |  |
| 10 | Bracers of Unending Watch (278978) | 18.2 |  |  |  | 18.2 | 16.2 | 19.0 | top |  |
| 11 | Bracers of Natural Order (278458) | 17.4 |  |  |  | 17.4 | 16.8 | 17.5 | top |  |
| 12 | Snowdrift Bindings (278321) | 17.0 |  |  |  | 17.0 | 16.6 | 17.5 | top |  |
| 13 | Time-Forgotten Bindings (287041) | 0.8 |  |  |  | 0.8 | 17.5 | 0.1 | top |  |
| 14 | Wildheart Bracers (16714) | 11.4 |  |  | 4.8 | 16.2 | 15.9 | 16.4 | top, guide: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Bands of The Five Thunders (227017) | 12.8 |  |  | 2.9 | 15.7 | 15.3 | 15.8 | top, guide |  |
| 16 | Bracers of Elsewhere (278943) | 14.7 |  |  |  | 14.7 | 14.2 | 14.8 | top |  |
| 17 | Bindings of The Five Thunders (227001) | 11.6 |  |  | 2.9 | 14.4 | 14.1 | 14.6 | top |  |
| 18 | Bindings of Elements (16671) | 6.4 |  |  | 3.0 | 9.4 | 14.4 | 9.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Bracers of the Unmade King (280208) | 13.6 |  |  |  | 13.6 | 13.2 | 13.8 | top |  |
| 20 | Dryad's Wrist Bindings (19595) | 13.2 |  |  |  | 13.2 | 12.8 | 13.4 | top |  |
| 21 | Tranquil Wristguards (279256) | 13.1 |  |  |  | 13.1 | 12.7 | 13.3 | top, guide |  |
| 22 | Windtalker's Wristguards (19582) | 12.9 |  |  |  | 12.9 | 12.6 | 13.1 | top, guide |  |
| 23 | Stormroot Bindings (278213) | 12.2 |  |  |  | 12.2 | 11.9 | 12.4 | top |  |
| 24 | Forest Stalker's Bracers (19587) | 11.5 |  |  |  | 11.5 | 11.6 | 11.8 | top, guide |  |
| 25 | Sky-Shorn Bracers (278473) | 11.3 |  |  |  | 11.3 | 11.5 | 11.8 | top |  |
| 26 | Dryad's Wrist Bindings (19596) | 11.3 |  |  |  | 11.3 | 11.0 | 11.5 | top |  |
| 27 | Astral Bindings (278300) | 11.2 |  |  |  | 11.2 | 10.1 | 11.1 | top |  |
| 28 | Magister's Bindings (16683) | 8.4 |  |  | 2.5 | 10.9 | 10.8 | 11.1 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Spitfire Bracers (20481) | 10.7 |  |  |  | 10.7 | 10.8 | 11.1 | top |  |
| 30 | Windtalker's Wristguards (19583) | 11.0 |  |  |  | 11.0 | 10.7 | 11.1 | top |  |
| 34 | Dreadmist Bracers (16703) | 7.7 |  |  | 2.5 | 10.2 | 10.1 | 10.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Bracers of The Five Thunders (227009) | 7.1 |  |  | 2.9 | 9.9 | 10.0 | 10.2 | set partner |  |
| 71 | Devout Bracers (16697) | 5.7 |  |  | 2.5 | 8.2 | 8.3 | 8.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Beaststalker's Bindings (16681) | 4.7 |  |  | 2.3 | 7.0 | 7.3 | 7.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Shadowcraft Bracers (16710) | 4.7 |  |  | 2.3 | 7.0 | 7.3 | 7.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (43 of 1775 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 22.4 |  |  |  | 22.4 | 52.1 | 21.6 | top |  |
| 2 | Legionmaster's Handgrips (278988) | 23.7 |  |  |  | 23.7 | 42.6 | 23.2 | top |  |
| 3 | Spiritcaller Grips (280952) | 20.7 |  |  | 5.0 | 25.7 | 41.6 | 25.1 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 4 | Thunderwake Handguards (278510) | 14.5 |  |  |  | 14.5 | 37.2 | 13.5 | top |  |
| 5 | Spiritcaller Grips (273933) | 17.8 |  |  | 5.0 | 22.8 | 37.1 | 22.2 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 6 | Gloves of Distant Self (278971) | 33.0 |  |  |  | 33.0 | 31.9 | 34.0 | top |  |
| 7 | Starbreaker Gauntlets (278496) | 33.1 |  |  |  | 33.1 | 32.0 | 33.8 | top |  |
| 8 | Gloves of Bitter Service (278464) | 15.9 |  |  |  | 15.9 | 32.9 | 15.0 | top |  |
| 9 | Spiritcaller Gloves (280958) | 14.1 |  |  | 1.8 | 16.0 | 32.4 | 15.5 | top, guide: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Skyfury Gauntlets (20133) | 16.3 |  |  |  | 16.3 | 32.2 | 16.0 | top, guide |  |
| 11 | Gauntlets of The Five Thunders (227006) | 12.9 |  |  | 2.9 | 15.7 | 32.2 | 15.3 | top |  |
| 12 | Voone's Vice Grips (13963) | 4.0 |  |  |  | 4.0 | 29.0 | 3.0 | top, guide |  |
| 13 | Spiritcaller Gloves (276539) | 12.2 |  |  | 1.8 | 14.0 | 28.8 | 13.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 14 | Mirewoven Mitts (278413) | 8.1 |  |  |  | 8.1 | 28.1 | 7.5 | top |  |
| 15 | Gloves of Unbound Thought (279485) | 27.3 |  |  |  | 27.3 | 26.5 | 28.1 | top |  |
| 16 | Stormshroud Gloves (21278) | 10.5 |  |  | 1.1 | 11.6 | 27.8 | 11.3 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 17 | Storm Gauntlets (12632) | 8.2 | 2.5 |  |  | 10.7 | 27.0 | 9.9 | top |  |
| 18 | Talons of the Iron Raven (279503) | 26.9 |  |  |  | 26.9 | 24.6 | 27.0 | top |  |
| 19 | Fists of The Five Thunders (227022) | 23.0 |  |  | 2.9 | 25.9 | 25.1 | 26.5 | top, guide |  |
| 20 | Gauntlets of Elements (16672) | 8.3 |  |  | 3.0 | 11.3 | 26.3 | 10.9 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Longwatch Handguards (278205) | 24.8 |  |  |  | 24.8 | 24.8 | 26.0 | top |  |
| 22 | Bloodmail Gauntlets (14615) | 20.3 |  |  | 4.0 | 24.3 | 23.7 | 24.9 | top, guide |  |
| 23 | Dreadmist Wraps (16705) | 5.4 |  |  | 2.5 | 7.9 | 24.6 | 7.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Gloves of Stolen Divinity (280209) | 23.1 |  |  |  | 23.1 | 22.9 | 24.0 | top |  |
| 27 | Grips of Influence (278552) | 21.7 |  |  |  | 21.7 | 20.9 | 21.9 | top |  |
| 29 | Gloves of Flourishing Grace (278407) | 21.0 |  |  |  | 21.0 | 20.3 | 21.6 | top |  |
| 30 | Gemcutter's Grips (278918) | 20.2 |  |  |  | 20.2 | 19.4 | 20.7 | top |  |
| 31 | Gordok's Gauntlets (18367) | 19.3 |  |  |  | 19.3 | 18.7 | 20.0 | top |  |
| 32 | Brightspark Gloves (18387) | 17.8 |  |  |  | 17.8 | 17.4 | 18.6 | top |  |
| 33 | Gordok's Gloves (18368) | 17.6 |  |  |  | 17.6 | 17.4 | 18.4 | top, guide |  |
| 34 | Soulwake Gauntlets (278438) | 17.6 |  |  |  | 17.6 | 17.3 | 18.3 | top |  |
| 35 | Spiritcaller Gauntlets (280949) | 16.4 |  |  | 0.9 | 17.3 | 17.0 | 17.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 37 | Devilsaur Gauntlets (15063) | 16.2 |  |  | 0.8 | 17.0 | 16.4 | 17.5 | guide |  |
| 39 | Stonerender Gauntlets (17007) | 17.3 |  |  |  | 17.3 | 16.7 | 17.4 | top |  |
| 41 | Savage Gladiator Grips (11730) | 11.4 |  |  | 5.3 | 16.8 | 16.8 | 17.1 | set partner |  |
| 45 | Spiritcaller Gauntlets (273937) | 14.0 |  |  | 0.9 | 14.9 | 14.7 | 15.2 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 46 | Timbermaw Brawlers (19049) | 14.9 |  |  |  | 14.9 | 14.7 | 15.2 | guide |  |
| 76 | Magister's Gloves (16684) | 10.0 |  |  | 2.5 | 12.5 | 12.6 | 12.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Beaststalker's Gloves (16676) | 9.5 |  |  | 2.3 | 11.8 | 12.2 | 12.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Grasp of The Five Thunders (227014) | 8.9 |  |  | 2.9 | 11.8 | 11.9 | 12.1 | set partner |  |
| 100 | Shadowcraft Gloves (16712) | 8.9 |  |  | 2.3 | 11.2 | 11.5 | 11.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Wildheart Gloves (16717) | 6.2 |  |  | 4.8 | 11.0 | 11.3 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 127 | Devout Gloves (16692) | 7.2 |  |  | 2.5 | 9.6 | 9.8 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (39 of 1621 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 24.6 |  |  |  | 24.6 | 41.2 | 25.0 | top, current | yes |
| 2 | Wildkeeper's Cord (278204) | 13.5 |  |  |  | 13.5 | 38.2 | 12.6 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 23.5 |  |  |  | 23.5 | 36.0 | 23.1 | top |  |
| 4 | Girdle of The Five Thunders (227018) | 14.7 |  |  | 2.9 | 17.6 | 33.7 | 17.0 | top, guide |  |
| 5 | Lover's Guile (278965) | 13.5 |  |  |  | 13.5 | 33.5 | 13.0 | top |  |
| 6 | Waistband of Ala'ro (278320) | 16.2 |  |  |  | 16.2 | 32.3 | 15.6 | top |  |
| 7 | Webwoven Sash (278659) | 14.3 |  |  |  | 14.3 | 30.6 | 13.8 | top |  |
| 8 | Winterhide Cinch (278616) | 29.0 |  |  |  | 29.0 | 27.4 | 29.6 | top |  |
| 9 | Ban'thok Sash (11662) | 10.8 |  |  |  | 10.8 | 27.1 | 10.2 | top |  |
| 10 | Clutch of Andros (13956) | 10.5 |  |  |  | 10.5 | 26.9 | 10.0 | top, guide |  |
| 11 | Belt of the Archmage (18405) | 26.1 |  |  |  | 26.1 | 25.3 | 26.8 | top, guide |  |
| 12 | Belt of Faded Steps (278416) | 25.9 |  |  |  | 25.9 | 25.1 | 26.5 | top |  |
| 13 | Grovemender's Cinch (278392) | 25.6 |  |  |  | 25.6 | 24.8 | 26.3 | top |  |
| 14 | Girdle of Soothing Winds (278295) | 25.4 |  |  |  | 25.4 | 24.7 | 26.1 | top |  |
| 15 | Cord of The Five Thunders (227008) | 21.4 |  |  | 2.9 | 24.2 | 23.6 | 24.9 | top |  |
| 16 | Marksman's Girdle (22232) | 7.4 |  |  |  | 7.4 | 24.4 | 7.1 | top, guide |  |
| 17 | Defiler's Mail Girdle (20195) | 18.4 |  |  | 1.9 | 20.3 | 19.8 | 21.0 | top |  |
| 18 | Starcaller Cord (279489) | 20.6 |  |  |  | 20.6 | 20.0 | 20.9 | top |  |
| 19 | Defiler's Cloth Girdle (20163) | 18.5 |  |  | 1.1 | 19.6 | 19.0 | 20.2 | top |  |
| 20 | Defiler's Lizardhide Girdle (20171) | 18.4 |  |  | 1.1 | 19.5 | 19.0 | 20.2 | top |  |
| 21 | Defiler's Chain Girdle (20150) | 17.6 |  |  | 1.9 | 19.5 | 18.8 | 20.0 | top |  |
| 22 | Defiler's Leather Girdle (20190) | 17.6 |  |  | 1.9 | 19.5 | 18.8 | 20.0 | top |  |
| 23 | Stormseeker's Girdle (272399) | 18.9 |  |  |  | 18.9 | 18.4 | 19.2 | top |  |
| 24 | Cincture of Possession (278428) | 18.8 |  |  |  | 18.8 | 18.2 | 19.0 | top |  |
| 25 | Bloodmail Belt (14614) | 14.4 |  |  | 4.0 | 18.4 | 18.3 | 18.7 | top |  |
| 26 | Ferocity of the Timbermaw (227805) | 18.4 |  |  |  | 18.4 | 18.1 | 18.7 | top |  |
| 27 | Windseeker's Belt (272410) | 18.7 |  |  |  | 18.7 | 17.9 | 18.7 | top, guide |  |
| 28 | Cord of Elements (16673) | 15.0 |  |  | 3.0 | 18.0 | 17.7 | 18.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Girdle of Insight (18504) | 17.9 |  |  |  | 17.9 | 17.5 | 18.3 | guide |  |
| 30 | Warpwood Binding (18393) | 16.8 |  |  |  | 16.8 | 16.7 | 17.6 | guide |  |
| 31 | Sash of The Five Thunders (227010) | 13.9 |  |  | 2.9 | 16.8 | 16.7 | 17.4 | set partner |  |
| 32 | Magister's Belt (16685) | 14.5 |  |  | 2.5 | 17.0 | 16.7 | 17.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Wildheart Belt (16716) | 10.3 |  |  | 4.8 | 15.1 | 15.1 | 15.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Might of the Timbermaw (19044) | 14.9 |  |  |  | 14.9 | 14.7 | 15.2 | guide |  |
| 44 | Verek's Leash (22242) | 14.8 |  |  |  | 14.8 | 14.5 | 15.1 | guide |  |
| 48 | Devout Belt (16696) | 11.9 |  |  | 2.5 | 14.3 | 14.3 | 14.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Dreadmist Belt (16702) | 11.7 |  |  | 2.5 | 14.2 | 14.1 | 14.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Beaststalker's Belt (16680) | 11.7 |  |  | 2.3 | 14.1 | 14.2 | 14.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Shadowcraft Belt (16713) | 8.9 |  |  | 2.3 | 11.2 | 11.5 | 11.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 2006 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 23.1 |  |  |  | 23.1 | 49.0 | 22.2 | top |  |
| 2 | Dreadspun Legwraps (278934) | 24.6 |  |  |  | 24.6 | 48.7 | 24.1 | top |  |
| 3 | Moonscribe Trousers (278520) | 27.9 |  |  |  | 27.9 | 43.7 | 27.5 | top |  |
| 4 | Leggings of the White Summit (278319) | 21.7 |  |  |  | 21.7 | 42.5 | 21.2 | top |  |
| 5 | Miststalker Leggings (278414) | 40.4 |  |  |  | 40.4 | 38.9 | 41.5 | top |  |
| 6 | Spiritcaller Leggings (280954) | 33.8 |  |  | 5.0 | 38.7 | 37.6 | 39.5 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 7 | Overgrowth Leggings (279516) | 22.7 |  |  |  | 22.7 | 38.6 | 22.2 | top |  |
| 8 | Outrider's Chain Leggings (22673) | 21.4 |  |  |  | 21.4 | 38.3 | 21.8 | top |  |
| 9 | Kilt of The Five Thunders (227005) | 16.8 |  |  | 2.9 | 19.7 | 36.0 | 19.2 | top |  |
| 10 | Leggings of Ancient Council (278443) | 34.6 |  |  |  | 34.6 | 33.4 | 35.5 | top |  |
| 11 | Ironfeather Leggings (252486) | 34.6 |  |  |  | 34.6 | 33.4 | 35.3 | top, guide |  |
| 12 | Spiritcaller Leggings (273932) | 29.4 |  |  | 5.0 | 34.4 | 33.4 | 35.0 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 13 | Pristine Scorpid Leggings (252606) | 34.4 |  |  |  | 34.4 | 33.0 | 34.9 | top, guide |  |
| 14 | Prestor's Stride (278553) | 16.6 |  |  |  | 16.6 | 33.5 | 16.5 | top |  |
| 15 | Legguards of Bitter Cold (278611) | 31.4 |  |  |  | 31.4 | 30.4 | 32.1 | top |  |
| 16 | Blademaster Leggings (12963) | 16.0 |  |  |  | 16.0 | 32.1 | 15.7 | top, guide |  |
| 17 | Leggings of Borrowed Flesh (278436) | 30.4 |  |  |  | 30.4 | 30.5 | 31.8 | top |  |
| 18 | Kilt of Eternal Devotion (278967) | 29.6 |  |  |  | 29.6 | 29.1 | 30.7 | top |  |
| 19 | Outrider's Lizardhide Pants (22741) | 29.9 |  |  |  | 29.9 | 29.5 | 30.6 | top |  |
| 20 | Outrider's Mail Leggings (22676) | 28.0 |  |  |  | 28.0 | 27.5 | 29.0 | top |  |
| 21 | Magister's Leggings (16687) | 11.2 |  |  | 2.5 | 13.7 | 28.8 | 13.5 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Cabochon-Stitched Leggings (278663) | 27.9 |  |  |  | 27.9 | 26.9 | 28.6 | top |  |
| 25 | Spiritcaller Pants (280947) | 25.0 |  |  | 0.9 | 26.0 | 25.6 | 26.9 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 26 | Dusksong Dungarees (278294) | 25.7 |  |  |  | 25.7 | 24.7 | 26.6 | top |  |
| 27 | Spiritcaller Kilt (280960) | 24.4 |  |  | 1.8 | 26.3 | 25.6 | 26.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 29 | Legplates of The Five Thunders (227020) | 22.8 |  |  | 2.9 | 25.6 | 25.0 | 25.9 | top, guide |  |
| 30 | Legwraps of Gathering Flame (278970) | 24.5 |  |  |  | 24.5 | 23.8 | 25.3 | top |  |
| 31 | Red Dragonscale Leggings (252603) | 24.6 |  |  |  | 24.6 | 24.0 | 25.0 | top |  |
| 32 | Spiritcaller Pants (273936) | 22.3 |  |  | 0.9 | 23.2 | 22.8 | 24.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 33 | Defias Enforcer's Legguards (276746) | 7.0 |  |  |  | 7.0 | 24.0 | 6.7 | unvalued: set not in the sim |  |
| 35 | Bloodmail Legguards (14612) | 18.9 |  |  | 4.0 | 22.9 | 22.7 | 23.4 | guide |  |
| 37 | Spiritcaller Kilt (276538) | 20.8 |  |  | 1.8 | 22.7 | 22.1 | 23.0 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 41 | Devilsaur Leggings (15062) | 20.4 |  |  | 0.8 | 21.2 | 20.4 | 21.7 | guide |  |
| 43 | Wildheart Kilt (16719) | 16.5 |  |  | 4.8 | 21.3 | 21.0 | 21.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Stormshroud Pants (15057) | 19.4 |  |  | 1.1 | 20.5 | 19.8 | 21.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 48 | Warbear Woolies (15065) | 19.7 |  |  |  | 19.7 | 19.4 | 20.0 | guide |  |
| 54 | Beaststalker's Pants (16678) | 16.2 |  |  | 2.3 | 18.6 | 19.1 | 19.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Kilt of Elements (16668) | 15.2 |  |  | 3.0 | 18.2 | 18.2 | 18.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Savage Gladiator Leggings (11728) | 11.7 |  |  | 5.3 | 17.0 | 17.0 | 17.3 | set partner |  |
| 86 | Leggings of The Five Thunders (227012) | 12.3 |  |  | 2.9 | 15.2 | 15.2 | 15.6 | set partner |  |
| 100 | Dreadmist Leggings (16699) | 12.1 |  |  | 2.5 | 14.6 | 14.7 | 15.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Devout Skirt (16694) | 11.0 |  |  | 2.5 | 13.4 | 13.6 | 13.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 140 | Shadowcraft Pants (16709) | 7.8 |  |  | 2.3 | 10.1 | 10.8 | 10.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (46 of 1688 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 14.9 |  |  |  | 14.9 | 46.3 | 13.8 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 17.5 |  |  |  | 17.5 | 37.7 | 17.3 | top |  |
| 3 | Spiritcaller Treads (280953) | 29.5 |  |  | 5.0 | 34.5 | 33.5 | 35.1 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled | yes |
| 4 | Shriekstep Slippers (278463) | 12.2 |  |  |  | 12.2 | 33.5 | 11.4 | top |  |
| 5 | Bloodmail Boots (14616) | 12.9 |  |  | 4.0 | 16.9 | 33.4 | 16.4 | top, guide |  |
| 6 | Spiritcaller Treads (273935) | 26.2 |  |  | 5.0 | 31.2 | 30.3 | 31.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 7 | Grovewalker Treads (278211) | 12.1 |  |  |  | 12.1 | 28.8 | 11.7 | top |  |
| 8 | Ashleaf Treads (278409) | 9.0 |  |  |  | 9.0 | 28.5 | 8.0 | top |  |
| 9 | Kayser's Boots of Precision (22231) | 11.6 |  |  |  | 11.6 | 28.0 | 11.1 | top, guide |  |
| 10 | Greaves of Withering Despair (22240) | 10.4 |  |  |  | 10.4 | 26.7 | 9.8 | top, guide |  |
| 11 | Windreaver Greaves (13967) | 9.1 |  |  |  | 9.1 | 26.0 | 8.7 | top, guide |  |
| 12 | Phasewalkers (278301) | 24.7 |  |  |  | 24.7 | 23.8 | 24.9 | top |  |
| 13 | Footpads of Secret Trysts (278966) | 22.6 |  |  |  | 22.6 | 22.3 | 23.5 | top |  |
| 14 | Treads of The Five Thunders (227023) | 17.6 |  |  | 2.9 | 20.4 | 20.0 | 20.7 | top, guide |  |
| 15 | Flickerstep Treads (278937) | 20.2 |  |  |  | 20.2 | 19.7 | 20.5 | top |  |
| 16 | Footwraps of Serenity (278455) | 19.4 |  |  |  | 19.4 | 19.2 | 20.3 | top |  |
| 17 | Spiritcaller Boots (280959) | 18.2 |  |  | 1.8 | 20.0 | 19.4 | 20.2 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 18 | Slippers of The Five Thunders (227007) | 16.8 |  |  | 2.9 | 19.7 | 19.4 | 20.1 | top |  |
| 19 | Stillwater Striders (278930) | 17.8 |  |  |  | 17.8 | 17.9 | 18.8 | top |  |
| 20 | Footpads of Final Judgment (278976) | 18.4 |  |  |  | 18.4 | 17.9 | 18.6 | top |  |
| 21 | Sayaadstep Sandals (278556) | 18.1 |  |  |  | 18.1 | 17.9 | 18.6 | top |  |
| 22 | Pulsewalker Boots (278919) | 17.2 |  |  |  | 17.2 | 17.3 | 18.1 | top |  |
| 23 | Spiritcaller Boots (276541) | 15.9 |  |  | 1.8 | 17.8 | 17.3 | 17.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 24 | Legionstriders (278266) | 17.7 |  |  |  | 17.7 | 17.2 | 17.9 | top |  |
| 25 | Foreststalker Treads (278480) | 16.2 |  |  |  | 16.2 | 16.3 | 17.2 | top |  |
| 26 | Dragonrider Boots (18102) | 15.6 |  |  |  | 15.6 | 15.2 | 15.8 | top |  |
| 27 | Snowrunners (278656) | 15.3 |  |  |  | 15.3 | 14.8 | 15.5 | top |  |
| 29 | Savage Gladiator Greaves (11731) | 9.2 |  |  | 5.3 | 14.5 | 14.6 | 14.8 | set partner |  |
| 31 | Shadowcraft Boots (16711) | 6.8 |  |  | 2.3 | 9.1 | 14.5 | 9.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Spiritcaller Greaves (280945) | 12.5 |  |  | 0.9 | 13.4 | 13.3 | 13.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 39 | Magister's Boots (16682) | 10.9 |  |  | 2.5 | 13.3 | 13.3 | 13.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Greaves of The Five Thunders (227015) | 9.5 |  |  | 2.9 | 12.4 | 12.7 | 12.9 | set partner |  |
| 60 | Boots of Elements (16670) | 8.6 |  |  | 3.0 | 11.6 | 11.8 | 12.0 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Spiritcaller Greaves (273939) | 10.7 |  |  | 0.9 | 11.6 | 11.5 | 11.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 70 | Defiler's Lizardhide Boots (20167) | 10.3 |  |  | 1.1 | 11.4 | 11.4 | 11.7 | set partner |  |
| 74 | Scalegut Treaders (275618) | 11.3 |  |  |  | 11.3 | 11.1 | 11.5 | guide |  |
| 76 | Wildheart Boots (16715) | 6.2 |  |  | 4.8 | 11.0 | 11.2 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Defiler's Chain Greaves (20154) | 8.8 |  |  | 1.9 | 10.7 | 10.9 | 11.1 | set partner |  |
| 88 | Defiler's Mail Greaves (20199) | 8.8 |  |  | 1.9 | 10.7 | 10.9 | 11.1 | set partner |  |
| 92 | Beaststalker's Boots (16675) | 8.1 |  |  | 2.3 | 10.4 | 10.8 | 10.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Defiler's Cloth Boots (20159) | 9.0 |  |  | 1.1 | 10.2 | 9.9 | 10.3 | set partner |  |
| 105 | Dreadmist Sandals (16704) | 7.3 |  |  | 2.5 | 9.8 | 9.7 | 10.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Defiler's Leather Boots (20186) | 7.5 |  |  | 1.9 | 9.4 | 9.4 | 9.6 | set partner |  |
| 116 | Devout Sandals (16691) | 6.7 |  |  | 2.5 | 9.2 | 9.4 | 9.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Stormcloth Boots (10039) | 6.9 |  |  |  | 6.9 | 6.5 | 6.9 | unvalued: set not in the sim |  |
| 155 | Defias Enforcer's Prowlers (287021) | 6.5 |  |  |  | 6.5 | 6.2 | 6.5 | unvalued: set not in the sim |  |

## finger (35 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 13.7 |  |  |  | 13.7 | 40.1 | 12.7 | top, current | yes |
| 2 | Signet of Darkhallow (278981) | 14.8 |  |  |  | 14.8 | 34.2 | 14.0 | top |  |
| 3 | Gloomrunner's Ring (278426) | 5.2 |  |  |  | 5.2 | 30.3 | 4.3 | top |  |
| 4 | Don Julio's Band (19325) | 13.7 |  |  |  | 13.7 | 29.8 | 13.4 | top, guide |  |
| 5 | Ring of Last Light (278311) | 16.3 |  |  |  | 16.3 | 29.0 | 16.2 | top |  |
| 6 | Band of the Bound Wyrm (278395) | 7.2 |  |  |  | 7.2 | 28.5 | 6.2 | top |  |
| 7 | Channeler's Ring (272406) | 11.6 |  |  |  | 11.6 | 28.0 | 11.1 | top, guide |  |
| 8 | Ring of Violet Diamonds (278921) | 25.4 |  |  |  | 25.4 | 23.7 | 25.4 | top, current | yes |
| 9 | Warden's Signet of Ferocity (275981) | 8.7 |  |  |  | 8.7 | 24.9 | 7.9 | top, guide |  |
| 10 | Watcher's Signet of Ferocity (275976) | 7.8 |  |  |  | 7.8 | 24.0 | 7.0 | top |  |
| 11 | Loop of Lingering Echoes (278433) | 23.1 |  |  |  | 23.1 | 22.3 | 23.7 | top |  |
| 12 | Tracker's Signet of Ferocity (275972) | 6.4 |  |  |  | 6.4 | 22.7 | 5.6 | top |  |
| 13 | Ring of Demonic Guile (18314) | 5.9 |  |  |  | 5.9 | 22.6 | 5.4 | top, guide |  |
| 14 | Rune Band of Wizardry (22339) | 6.2 |  |  |  | 6.2 | 22.5 | 5.4 | top, guide |  |
| 15 | Cutthroat's Signet (272408) | 5.2 |  |  |  | 5.2 | 22.0 | 4.7 | top, guide |  |
| 16 | Blackstone Ring (17713) | 5.4 |  |  |  | 5.4 | 21.8 | 4.7 | top, guide |  |
| 17 | Initiate's Signet of Ferocity (275968) | 5.4 |  |  |  | 5.4 | 21.8 | 4.7 | top |  |
| 18 | Tarnished Elven Ring (18500) | 3.9 |  |  |  | 3.9 | 20.7 | 3.3 | top |  |
| 19 | Venomvessel Ring (280015) | 0.9 |  |  |  | 0.9 | 19.3 | 0.1 | top, guide |  |
| 20 | Dragonslayer's Signet (18403) | 18.2 |  |  |  | 18.2 | 17.7 | 18.8 | top |  |
| 21 | Nighthunt Signet (278547) | 17.2 |  |  |  | 17.2 | 16.9 | 17.5 | top |  |
| 22 | Band of the Better Half (284716) | 17.3 |  |  |  | 17.3 | 15.7 | 17.2 | top, guide |  |
| 23 | Warden's Signet of Brilliance (275982) | 16.7 |  |  |  | 16.7 | 16.1 | 17.2 | top |  |
| 24 | Ring of Feral Hunger (279512) | 17.0 |  |  |  | 17.0 | 16.4 | 17.1 | top |  |
| 25 | Watcher's Signet of Brilliance (275977) | 15.9 |  |  |  | 15.9 | 15.3 | 16.4 | top |  |
| 28 | Don Mauricio's Band of Domination (22433) | 14.2 |  |  |  | 14.2 | 13.7 | 14.7 | top |  |
| 29 | Don Rodrigo's Band (21563) | 14.1 |  |  |  | 14.1 | 13.6 | 14.6 | top |  |
| 30 | Tracker's Signet of Brilliance (275973) | 13.8 |  |  |  | 13.8 | 13.3 | 14.3 | top |  |
| 31 | Initiate's Signet of Brilliance (275969) | 13.0 |  |  |  | 13.0 | 12.5 | 13.5 | top |  |
| 32 | Amalgam's Band (22326) | 12.8 |  |  |  | 12.8 | 12.5 | 13.4 | top, guide |  |
| 33 | Painweaver Band (13098) | 12.5 |  |  |  | 12.5 | 12.0 | 13.0 | top, guide |  |
| 34 | Eye of Orgrimmar (12545) | 12.8 |  |  |  | 12.8 | 12.3 | 12.9 | top |  |
| 35 | The Uncertain Circle (278945) | 12.4 |  |  |  | 12.4 | 11.8 | 12.8 | top |  |
| 36 | Engraved Band (260219) | 11.9 |  |  |  | 11.9 | 11.6 | 12.2 | guide |  |
| 149 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |

## trinket (62 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.9 | 2.8 |  |  | 3.7 | 23.6 | 2.8 | top, current | yes |
| 2 | Smolderweb's Eye (13213) | 0.8 |  |  |  | 0.8 | 17.4 | 0.0 | top, guide |  |
| 3 | Blackhand's Breadth (13965) | 9.7 | 6.9 |  |  | 16.6 | 16.3 | 17.1 | top, guide |  |
| 4 | Heart of Wyrmthalak (22321) | 0.0 | 17.0 |  |  | 17.0 | 17.0 | 17.0 | top, current | yes |
| 5 | Rune of the Guard Captain (19120) | 3.8 |  |  |  | 3.8 | 15.3 | 3.3 | top, guide |  |
| 6 | Darkmoon Card: Maelstrom (19289) | 0.0 | 14.3 |  |  | 14.3 | 14.3 | 14.3 | top, guide |  |
| 7 | Hand of Justice (11815) | 2.8 | 10.6 |  |  | 13.4 | 13.3 | 13.4 | top, guide |  |
| 8 | Cannonball Runner (13382) | 0.4 | 4.6 |  |  | 5.0 | 13.3 | 4.6 | top, guide |  |
| 9 | Eye of the Beast (13968) | 9.7 | 1.2 |  |  | 10.9 | 10.5 | 11.4 | top |  |
| 10 | Inverted Stopwatch (278975) | 10.3 |  |  |  | 10.3 | 8.4 | 11.1 | top |  |
| 11 | Adaptive Combat Assistant (272437) | 7.6 | 0.8 |  |  | 8.4 | 7.2 | 8.3 | top, guide |  |
| 12 | Jewel of the Guard Captain (270225) | 8.1 |  |  |  | 8.1 | 7.8 | 8.4 | top, guide |  |
| 13 | Chained Essence of Eranikus (10455) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, guide |  |
| 14 | Behemoth Bones (280065) | 7.9 |  |  |  | 7.9 | 7.6 | 7.9 | top, guide |  |
| 15 | Weakness Analyzer (272438) | 7.4 | 0.3 |  |  | 7.7 | 7.4 | 7.7 | top, guide |  |
| 16 | Royal Seal of Eldre'Thalas (18471) | 7.4 |  |  |  | 7.4 | 7.1 | 7.4 | top |  |
| 17 | Infernal Lasso (219345) | 3.3 | 3.7 |  |  | 7.0 | 6.9 | 7.0 | top |  |
| 18 | Counterattack Lodestone (18537) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top, guide |  |
| 19 | The Hanging Thread (278939) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top |  |
| 20 | Briarwood Reed (12930) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | top |  |
| 21 | Lucky Shovelnose Tuft (280060) | 5.5 |  |  |  | 5.5 | 5.5 | 5.6 | top, guide |  |
| 22 | Scalding Flamehoof (280074) | 5.3 |  |  |  | 5.3 | 5.3 | 5.5 | top, guide |  |
| 23 | Vigilance Charm (18370) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | top, guide |  |
| 29 | Smokey's Lighter (13171) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | guide |  |
| 33 | Flamebreak Talisman (280071) | 0.0 | 2.6 |  |  | 2.6 | 2.6 | 2.6 | guide |  |
| 42 | Burst of Knowledge (11832) | 0.1 | -0.2 |  |  | -0.0 | 0.3 | 0.2 | guide |  |
| 44 | Ankh of Life (1713) | -0.0 |  |  |  | -0.0 | 0.2 | 0.1 | unvalued: unmodelled use |  |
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
| 118 | Mindtap Talisman (18371) | 0.1 | -21.8 |  |  | -21.7 | -21.5 | -21.6 | guide |  |

## mainhand (52 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chopper (278669) | 18.8 |  | -10.8 |  | 8.1 | 33.4 | 7.7 | top, top two-hand |  |
| 2 | Wyr'raendor, the Rotcleaver (278217) | 14.6 | 15.1 |  |  | 29.6 | 29.0 | 29.7 | top, top two-hand, current | yes |
| 3 | Abysswalker Greathammer (280206) | 13.5 | 15.3 | -2.4 |  | 26.4 | 25.9 | 26.4 | top, top two-hand |  |
| 4 | Worldspine Maul (278427) | 29.0 |  | -7.0 |  | 22.0 | 20.8 | 22.5 | top, top two-hand |  |
| 5 | Parallax (278671) | 67.1 |  | -72.0 |  | -5.0 | -9.4 | -3.4 | top, top two-hand |  |
| 6 | Soulrip Staff (278229) | 69.5 | 0.1 | -75.9 |  | -6.3 | -8.8 | -4.9 | top, top two-hand |  |
| 7 | Flameslash Crescent (280056) | 24.5 |  | -55.2 |  | -30.7 | -6.6 | -31.3 | top, top two-hand, guide |  |
| 8 | Sorlandris, Branch of a Thousand Shapes (278477) | 24.5 |  | -32.0 |  | -7.5 | -7.5 | -6.8 | top, top two-hand |  |
| 9 | The Unstoppable Force (19323) | 28.4 |  | -38.1 |  | -9.7 | -10.8 | -8.7 | top, top two-hand, guide: unmodelled chance on hit |  |
| 10 | Forest Defender's Axe (279260) | 20.6 |  | -30.1 |  | -9.5 | -10.4 | -9.5 | top, top two-hand, guide |  |
| 11 | Gallowsbough (278664) | 56.0 |  | -68.2 |  | -12.1 | -14.0 | -10.9 | top, top two-hand |  |
| 12 | Treant's Bane (18538) | 24.4 | 20.3 | -57.3 |  | -12.6 | -13.5 | -11.7 | top, guide |  |
| 13 | Brain Hacker (1263) | 9.7 | 14.4 | -41.1 |  | -17.1 | -17.4 | -16.6 | top, guide |  |
| 14 | The Blackrock Slicer (13285) | 0.0 | 24.8 | -47.5 |  | -22.7 | -22.7 | -22.7 | top, guide |  |
| 15 | Stormcarver (250617) | 20.7 |  | -45.7 |  | -24.9 | -25.8 | -24.9 | top, guide |  |
| 16 | Ironbark Staff (20220) | 63.4 |  | -90.8 |  | -27.5 | -29.8 | -26.2 | top |  |
| 17 | Pylon Poker (287046) | 13.3 |  | -56.5 |  | -43.1 | -26.8 | -43.7 | top |  |
| 18 | Arcanite Reaper (12784) | 14.4 |  | -41.4 |  | -27.0 | -27.6 | -27.0 | top, guide |  |
| 19 | Seeping Willow (12969) | 0.0 | 18.2 | -45.6 |  | -27.3 | -27.3 | -27.3 | top, guide |  |
| 20 | Ancient Verdict (278991) | 10.0 |  | -37.4 |  | -27.4 | -27.8 | -27.4 | top |  |
| 21 | Taran Icebreaker (2915) | 0.0 | 21.7 | -49.6 |  | -27.9 | -27.9 | -27.9 | top |  |
| 22 | Brutehammer of Magic (15267, suffix 990707) | 37.4 |  | -66.9 |  | -29.5 | -30.7 | -29.1 | top |  |
| 26 | Hammer of Thundering Hooves (280018) | 21.7 |  | -54.9 |  | -33.2 | -34.0 | -32.7 | guide |  |
| 27 | Hammer of the Titans (12796) | 7.5 |  | -41.6 |  | -34.0 | -34.3 | -34.0 | unvalued: unmodelled chance on hit |  |
| 33 | Bonecrusher (18420) | 22.7 |  | -65.3 |  | -42.6 | -43.5 | -42.1 | guide |  |
| 65 | Dark Iron Pulverizer (11608) | 0.0 |  | -64.3 |  | -64.3 | -64.3 | -64.3 | unvalued: unmodelled chance on hit |  |
| 78 | Spire of the Stoneshaper (12532) | 35.1 |  | -110.0 |  | -74.9 | -76.2 | -74.6 | unvalued: unmodelled use |  |
| 82 | Princess Theradras' Scepter (17766) | 0.0 |  | -76.0 |  | -76.0 | -76.0 | -76.0 | unvalued: unmodelled chance on hit |  |
| 87 | Ironfoe (11684) | 0.0 | 55.6 | -134.0 |  | -78.4 | -78.4 | -78.4 | top one-hand |  |
| 88 | The Judge's Gavel (12528) | 0.0 |  | -80.7 |  | -80.7 | -80.7 | -80.7 | unvalued: unmodelled chance on hit |  |
| 91 | Deathbringer (17068) | 0.0 | 8.5 | -90.6 |  | -82.1 | -82.1 | -82.1 | top one-hand |  |
| 93 | Enchanted Azsharite Felbane Staff (10698) | 9.3 |  | -93.7 |  | -84.4 | -84.8 | -84.4 | unvalued: unmodelled use |  |
| 97 | Deepscar Knucklebreaker (278555) | 9.0 |  | -96.3 |  | -87.3 | -87.6 | -87.0 | top one-hand |  |
| 103 | Dreadmire Hatchet (278227) | 6.0 |  | -96.4 |  | -90.4 | -90.6 | -90.4 | top one-hand |  |
| 106 | Bleakwood Hew (12769) | 5.5 |  | -96.3 |  | -90.8 | -91.0 | -90.8 | unvalued: unmodelled chance on hit |  |
| 111 | Bandalar's Grasp (278209) | 41.3 |  | -154.9 |  | -113.6 | -97.1 | -114.4 | top one-hand |  |
| 112 | Dark Iron Sunderer (11607) | 0.0 |  | -97.8 |  | -97.8 | -97.8 | -97.8 | unvalued: unmodelled chance on hit |  |
| 117 | Greenhammer (279261) | 3.3 |  | -124.3 |  | -121.0 | -104.3 | -121.6 | top one-hand |  |
| 122 | Stormwraith's Talon (278220) | 14.3 |  | -124.0 |  | -109.7 | -110.9 | -109.4 | top one-hand |  |
| 126 | Axe of the Deep Woods (811) | 0.0 | 13.1 | -126.2 |  | -113.1 | -113.1 | -113.1 | top one-hand |  |
| 128 | Frostbite (19103) | 7.5 |  | -123.4 |  | -115.9 | -116.2 | -115.9 | top one-hand |  |
| 129 | The Tangleclaw (278668) | 47.2 |  | -163.8 |  | -116.6 | -118.6 | -116.4 | top one-hand |  |
| 131 | Mass of McGowan (13006) | 5.0 |  | -125.9 |  | -120.9 | -121.1 | -120.9 | top one-hand |  |
| 140 | Demonfork (12621) | 0.0 |  | -131.6 |  | -131.6 | -131.6 | -131.6 | unvalued: unmodelled chance on hit |  |
| 175 | Eskhandar's Right Claw (18203) | 0.0 | 11.3 | -162.9 | 3.1 | -148.5 | -148.5 | -148.5 | set partner |  |
| 178 | Serenity (12781) | 0.0 |  | -149.2 |  | -149.2 | -149.2 | -149.2 | unvalued: unmodelled chance on hit |  |
| 229 | Hurd Smasher (13198) | 0.0 |  | -185.6 |  | -185.6 | -185.6 | -185.6 | unvalued: unmodelled chance on hit |  |
| 243 | Fist of the Damned (10804) | 0.0 |  | -193.0 |  | -193.0 | -193.0 | -193.0 | unvalued: unmodelled chance on hit |  |
| 251 | Fist of Stone (17733) | -0.0 |  | -196.7 |  | -196.7 | -196.6 | -196.7 | unvalued: unmodelled chance on hit |  |
| 252 | Fist of Stone (17943) | 0.0 |  | -196.7 |  | -196.7 | -196.7 | -196.7 | unvalued: unmodelled chance on hit |  |
| 283 | Enchanted Azsharite Felbane Dagger (10697) | 4.2 |  | -219.6 |  | -215.4 | -215.6 | -215.4 | unvalued: unmodelled use |  |
| 295 | Julie's Dagger (6660) | 0.0 |  | -224.1 |  | -224.1 | -224.1 | -224.1 | unvalued: unmodelled chance on hit |  |

## offhand (29 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 14.2 |  |  |  | 14.2 | 30.4 | 13.6 | top, top shield |  |
| 2 | Observer's Shield (18485) | 7.9 |  |  |  | 7.9 | 24.4 | 7.3 | top, top shield |  |
| 3 | Scepter of Interminable Focus (22329) | 14.2 |  |  |  | 14.2 | 22.2 | 14.4 | top, top held |  |
| 4 | Cloud Stone (17737) | 4.7 |  |  |  | 4.7 | 17.9 | 4.2 | top, top held |  |
| 5 | Skull of Burning Shadows (13524) | 0.8 |  |  |  | 0.8 | 17.4 | 0.0 | top, top held |  |
| 6 | Ancient Cornerstone Grimoire (17067) | 15.8 |  |  |  | 15.8 | 15.5 | 16.1 | top, top held, unvalued: unmodelled use |  |
| 7 | Obsidian Bauble (18316) | 15.6 |  |  |  | 15.6 | 15.1 | 16.0 | top, top held |  |
| 8 | Evergreen Shield (279262) | 13.0 |  |  |  | 13.0 | 12.5 | 13.5 | top, top shield |  |
| 9 | Rhombeard Protector (13205) | 12.1 |  |  |  | 12.1 | 11.9 | 12.4 | top, top shield |  |
| 10 | Therazane's Touch (19315) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | top, top held |  |
| 11 | Vial of Vile Liquid (284228) | 11.5 |  |  |  | 11.5 | 11.2 | 11.9 | top, top held |  |
| 12 | Despair's End (278405) | 11.2 |  |  |  | 11.2 | 10.9 | 11.4 | top, top held |  |
| 13 | Triumphant Shield of the Gorilla (15687, suffix 954) | 11.1 |  |  |  | 11.1 | 10.8 | 11.3 | top, top shield |  |
| 14 | High Councillor's Scepter of the Gorilla (15941, suffix 954) | 11.1 |  |  |  | 11.1 | 10.8 | 11.3 | top, top held |  |
| 15 | Master's Rod of the Gorilla (15942, suffix 954) | 11.1 |  |  |  | 11.1 | 10.8 | 11.3 | top, top held |  |
| 16 | Eternal Rod of the Gorilla (15989, suffix 954) | 11.1 |  |  |  | 11.1 | 10.8 | 11.3 | top, top held |  |
| 17 | Tome of the Lost (22253) | 11.0 |  |  |  | 11.0 | 10.6 | 11.1 | top, top held |  |
| 18 | Tome of Knowledge (13385) | 10.6 |  |  |  | 10.6 | 10.5 | 10.9 | top |  |
| 19 | Mercurial Guard of the Gorilla (10158, suffix 952) | 10.6 |  |  |  | 10.6 | 10.4 | 10.8 | top, top shield |  |
| 20 | Masterwork Shield of the Gorilla (10271, suffix 952) | 10.6 |  |  |  | 10.6 | 10.4 | 10.8 | top, top shield |  |
| 21 | Hyperion Shield of the Gorilla (10367, suffix 952) | 10.6 |  |  |  | 10.6 | 10.4 | 10.8 | top, top shield |  |
| 22 | Exalted Shield of the Gorilla (14982, suffix 952) | 10.6 |  |  |  | 10.6 | 10.4 | 10.8 | top, top shield |  |
| 23 | Demon Guard of the Gorilla (10366, suffix 951) | 10.1 |  |  |  | 10.1 | 9.8 | 10.3 | top shield |  |
| 26 | Heroic Guard of the Gorilla (15887, suffix 951) | 10.1 |  |  |  | 10.1 | 9.8 | 10.3 | top shield |  |
| 29 | Astral Orb of the Gorilla (15987, suffix 951) | 10.1 |  |  |  | 10.1 | 9.8 | 10.3 | top |  |
| 59 | Book of the Dead (13353) | 8.3 |  |  |  | 8.3 | 8.4 | 8.6 | unvalued: unmodelled use |  |
| 112 | Testament of Hope (13315) | 2.5 |  |  |  | 2.5 | 2.5 | 2.5 | unvalued: unmodelled use |  |
| 148 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -2.1 |  |  |  | -2.1 | -2.1 | -2.2 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of Rage (22395) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | top, current | yes |
| 2 | Totem of the Maelstrom (272432) | 0.0 | 3.3 |  |  | 3.3 | 3.3 | 3.3 | top, guide |  |
| 3 | Burning Totem (272433) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | top, guide |  |
| 4 | Totem of Thunder (228176) | 0.0 | 0.9 |  |  | 0.9 | 0.9 | 0.9 | top |  |
| 5 | Totem of Elders (278963) | 0.0 | 0.6 |  |  | 0.6 | 0.6 | 0.6 | top |  |
| 6 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


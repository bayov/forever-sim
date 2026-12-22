# Shortlist: enh

Made 2026-12-22 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c2c3de5959853ecbe911`, in 34s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 7.8% (below 8% hit).

Final set: hit 7.8% (below 8% hit).

Weights per point (the six largest):

- current: Crit 10.2868, MeleeHaste 7.3776, Expertise 7.0154, Hit 2.0859, SpellPenetration 0.8867, Intellect 0.5204
- below 8% hit: Hit 17.8166, Crit 9.8693, Expertise 6.6673, MeleeHaste 6.3464, SpellPenetration 0.8455, SpellHaste 0.7107
- above 8% hit: Crit 10.5064, MeleeHaste 7.4364, Expertise 7.1080, SpellPenetration 0.8947, SpellHaste 0.5302, Intellect 0.5280

## head (43 of 1927 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 26.9 |  |  |  | 26.9 | 54.3 | 23.3 | top |  |
| 2 | Hood of Fractured Halls (278972) | 27.9 |  |  |  | 27.9 | 53.7 | 24.6 | top |  |
| 3 | Mask of the Unforgiven (13404) | 14.5 |  |  |  | 14.5 | 45.5 | 10.5 | top, guide |  |
| 4 | Thaloruun, Crown of the Wild King (278488) | 44.1 |  |  |  | 44.1 | 42.3 | 44.7 | top, current |  |
| 5 | Crown of the Crescent Hunt (278302) | 22.0 |  |  |  | 22.0 | 41.8 | 19.7 | top |  |
| 6 | Crown of the Hollow Queen (278615) | 26.0 |  |  |  | 26.0 | 40.8 | 24.2 | top |  |
| 7 | Spiritcaller Headdress (280963) | 23.2 |  |  | 2.5 | 25.6 | 40.5 | 23.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 8 | Helm of the Murkwatch (278417) | 21.0 |  |  |  | 21.0 | 39.2 | 18.7 | top |  |
| 9 | Tempestwing Circlet (278280) | 38.4 |  |  |  | 38.4 | 37.0 | 39.0 | top |  |
| 10 | Scarlet Executioner's Guise (284086) | 15.5 |  |  |  | 15.5 | 38.7 | 12.5 | top, guide |  |
| 11 | Black Dragonscale Helm (252605) | 38.0 |  |  |  | 38.0 | 36.6 | 38.7 | top, guide |  |
| 12 | Coif of The Five Thunders (227002) | 34.6 |  |  | 2.9 | 37.5 | 36.2 | 38.0 | top, guide |  |
| 13 | Hood of Twisted Renewal (278247) | 36.4 |  |  |  | 36.4 | 35.1 | 37.1 | top |  |
| 14 | Blue Dragonscale Helm (252604) | 21.7 |  |  |  | 21.7 | 36.7 | 19.8 | top, guide |  |
| 15 | Spiritcaller Crown (280957) | 31.6 |  |  | 4.6 | 36.2 | 34.9 | 36.5 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 16 | Face of The Five Thunders (227021) | 33.1 |  |  | 2.9 | 36.0 | 34.7 | 36.4 | top, guide |  |
| 17 | Mask of Festering Madness (278237) | 17.8 |  |  |  | 17.8 | 36.1 | 15.5 | top |  |
| 18 | Cap of the Scarlet Savant (12752) | 31.0 |  |  |  | 31.0 | 29.8 | 31.6 | top |  |
| 19 | Skyfury Helm (20134) | 31.0 |  |  |  | 31.0 | 29.8 | 31.5 | top, guide |  |
| 20 | Spellweaver's Turban (22267) | 15.9 |  |  |  | 15.9 | 31.1 | 13.9 | top |  |
| 21 | Eye of Rend (12587) | 24.0 |  |  |  | 24.0 | 31.0 | 23.3 | top, guide |  |
| 22 | Chief Architect's Monocle (11839) | 14.6 |  |  |  | 14.6 | 30.0 | 12.7 | top |  |
| 23 | Phantomspeaker Mask (278450) | 28.0 |  |  |  | 28.0 | 27.0 | 28.5 | top, conditional |  |
| 25 | Crown of The Five Thunders (227013) | 24.0 |  |  | 2.9 | 26.9 | 26.1 | 27.3 | top |  |
| 26 | Helmet of Ten Storms (16947) | 26.7 |  |  |  | 26.7 | 25.8 | 27.2 | top, unvalued: The Ten Storms: 3 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Cowl of Winter's Grace (278313) | 26.2 |  |  |  | 26.2 | 25.2 | 26.5 | top |  |
| 28 | Circlet of Preserved Moments (278940) | 25.5 |  |  |  | 25.5 | 24.5 | 25.7 | top |  |
| 30 | Ragefury Eyepatch (11735) | 23.6 |  |  |  | 23.6 | 22.6 | 24.0 | top |  |
| 31 | Helm of Latent Power (18807) | 23.6 |  |  |  | 23.6 | 22.7 | 24.0 | top |  |
| 32 | Coif of Elements (16667) | 20.7 |  |  | 3.0 | 23.6 | 23.0 | 23.9 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Outlaw's Collar (279253) | 23.3 |  |  |  | 23.3 | 22.4 | 23.8 | top |  |
| 35 | Magister's Crown (16686) | 20.1 |  |  | 2.5 | 22.6 | 21.9 | 22.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Wildheart Cowl (16720) | 15.9 |  |  | 4.8 | 20.7 | 20.2 | 20.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Dreadmist Mask (16698) | 18.0 |  |  | 2.5 | 20.4 | 19.8 | 20.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Moon Guard Warhelm (278524) | 18.7 |  |  |  | 18.7 | 17.9 | 18.8 | conditional |  |
| 59 | Devout Crown (16693) | 15.6 |  |  | 2.5 | 18.1 | 17.7 | 18.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Beaststalker's Cap (16677) | 14.4 |  |  | 2.3 | 16.7 | 16.2 | 17.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 83 | Spiritcaller Helmet (280951) | 14.5 |  |  | 0.9 | 15.4 | 15.0 | 15.6 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 105 | Savage Gladiator Helm (11729) | 8.5 |  |  | 5.6 | 14.2 | 13.9 | 14.3 | set partner |  |
| 108 | Defias Enforcer's Mask (287019) | 14.0 |  |  |  | 14.0 | 13.4 | 14.1 | unvalued: set not in the sim |  |
| 112 | Shadowcraft Cap (16707) | 10.8 |  |  | 2.3 | 13.1 | 12.8 | 13.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 182 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 185 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (32 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 16.5 |  |  |  | 16.5 | 33.2 | 14.3 | top |  |
| 2 | Hunter's Trophy (278980) | 7.9 |  |  |  | 7.9 | 32.8 | 4.6 | top, conditional |  |
| 3 | Onyxia Tooth Pendant (18404) | 15.0 |  |  |  | 15.0 | 30.2 | 13.2 | top |  |
| 4 | Skywarden Pendant (278298) | 12.1 |  |  |  | 12.1 | 27.5 | 10.3 | top |  |
| 5 | Star of Mystaria (12103) | 6.5 |  |  |  | 6.5 | 26.8 | 3.9 | top, guide |  |
| 6 | Locket of Forbidden Love (279498) | 26.2 |  |  |  | 26.2 | 25.1 | 26.7 | top, current |  |
| 7 | Nacreous Shell Necklace (22403) | 10.0 |  |  |  | 10.0 | 25.4 | 7.9 | top, guide |  |
| 8 | Gorget of Remorse (278475) | 17.2 |  |  |  | 17.2 | 24.3 | 16.3 | top |  |
| 9 | Seed of Unreason (278271) | 23.4 |  |  |  | 23.4 | 22.5 | 23.7 | top |  |
| 10 | Beads of Ogre Might (22150) | 7.7 |  |  |  | 7.7 | 23.2 | 5.6 | top, guide |  |
| 11 | Horn of Ve'han (275736) | 2.7 |  |  |  | 2.7 | 23.2 | 0.0 | top, guide |  |
| 12 | Pendant of Celerity (22340) | 5.8 |  |  |  | 5.8 | 21.4 | 3.8 | top, guide |  |
| 13 | Sentimental Locket (276740) | 5.6 |  |  |  | 5.6 | 21.2 | 3.5 | top, guide |  |
| 14 | Shockseed Amulet (278546) | 19.1 |  |  |  | 19.1 | 18.3 | 19.4 | top |  |
| 15 | Riptide Pendant (278933) | 18.8 |  |  |  | 18.8 | 18.1 | 19.1 | top |  |
| 16 | Eskhandar's Collar (18205) | 15.4 |  |  | 3.4 | 18.8 | 18.2 | 19.0 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 2.2 |  |  |  | 2.2 | 18.0 | 0.1 | top |  |
| 18 | Mark of Fordring (15411) | 16.3 |  |  |  | 16.3 | 15.7 | 16.6 | top, guide |  |
| 19 | Tempest Talisman (18317) | 14.3 |  |  |  | 14.3 | 13.8 | 14.6 | top |  |
| 20 | Lady Maye's Pendant (14558) | 14.4 |  |  |  | 14.4 | 13.9 | 14.6 | top, guide |  |
| 21 | Whisperchain Amulet (278453) | 13.6 |  |  |  | 13.6 | 13.0 | 13.8 | top |  |
| 22 | Great Bear's Mark (278323) | 13.1 |  |  |  | 13.1 | 12.5 | 13.2 | top |  |
| 23 | Emberfury Talisman (12929) | 12.8 |  |  |  | 12.8 | 12.2 | 13.0 | top |  |
| 24 | Amulet of the Darkmoon (19491) | 12.2 |  |  |  | 12.2 | 11.7 | 12.4 | top, guide |  |
| 25 | Jeweled Amulet of Cainwyn (1443) | 12.0 |  |  |  | 12.0 | 11.7 | 12.2 | top |  |
| 26 | Beads of Ogre Mojo (22149) | 11.6 |  |  |  | 11.6 | 11.2 | 11.7 | top |  |
| 27 | Demon Worshipper's Necklace (287035) | 11.3 |  |  |  | 11.3 | 10.9 | 11.4 | top, conditional |  |
| 28 | Umbrinoth's Heart (278913) | 10.8 |  |  |  | 10.8 | 10.4 | 10.9 | top |  |
| 29 | Prismatic Pendant of the Gorilla (12048, suffix 952) | 10.8 |  |  |  | 10.8 | 10.4 | 10.9 | top |  |
| 43 | Courier's Clasp (279833) | 8.6 |  |  |  | 8.6 | 8.3 | 8.7 | conditional |  |
| 94 | Lei of Lilies (1315) | 0.3 |  |  |  | 0.3 | 0.4 | 0.3 | unvalued: unmodelled use |  |
| 109 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (49 of 1639 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 20.3 |  |  |  | 20.3 | 52.7 | 16.0 | top |  |
| 2 | Deepburn Mantle (278946) | 24.1 |  |  |  | 24.1 | 46.8 | 21.2 | top |  |
| 3 | Pauldrons of the Hollow God (278431) | 22.0 |  |  |  | 22.0 | 44.9 | 19.0 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 21.4 |  |  |  | 21.4 | 42.8 | 18.7 | top |  |
| 5 | Skyhowl Spaulder (278959) | 23.8 |  |  |  | 23.8 | 38.6 | 21.8 | top |  |
| 6 | Pauldrons of The Five Thunders (227003) | 16.1 |  |  | 2.9 | 19.1 | 34.3 | 17.1 | top, guide |  |
| 7 | Spaulders of the King's Hunt (278410) | 17.2 |  |  |  | 17.2 | 34.0 | 15.2 | top, conditional |  |
| 8 | Spiritcaller Spaulders (280956) | 27.8 |  |  | 4.6 | 32.4 | 31.3 | 32.7 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 9 | Truestrike Shoulders (12927) | 8.7 |  |  |  | 8.7 | 32.1 | 5.6 | top, guide |  |
| 10 | Mantle of Malignant Ascension (279482) | 29.7 |  |  |  | 29.7 | 28.6 | 30.1 | top |  |
| 11 | Wyrmhide Spaulders (12082) | 5.9 |  |  |  | 5.9 | 29.4 | 2.8 | top, guide |  |
| 12 | Hermit's Pauldron (275737) | 9.0 |  |  |  | 9.0 | 29.3 | 6.4 | top, guide |  |
| 13 | Spiritcaller Spaulders (273934) | 24.2 |  |  | 4.6 | 28.8 | 27.8 | 29.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Soulstealer Mantle (13374) | 13.5 |  |  |  | 13.5 | 28.9 | 11.6 | top |  |
| 15 | Savage Gladiator Shoulders (277117) | 7.6 |  |  | 5.6 | 13.3 | 28.8 | 11.2 | top, guide |  |
| 16 | Twin Fang Mantle (278660) | 21.6 |  |  |  | 21.6 | 28.7 | 20.8 | top |  |
| 17 | Spritewing Mantle (278263) | 27.9 |  |  |  | 27.9 | 26.9 | 28.4 | top |  |
| 18 | Spiritcaller Mantle (280962) | 25.2 |  |  | 2.5 | 27.7 | 26.7 | 28.0 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 19 | Sunken Spaulders (278442) | 25.0 |  |  |  | 25.0 | 24.1 | 25.4 | top |  |
| 20 | Spiritcaller Mantle (276540) | 22.0 |  |  | 2.5 | 24.5 | 23.6 | 24.8 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Mantle of the Timbermaw (19050) | 24.0 |  |  |  | 24.0 | 23.1 | 24.4 | top, guide |  |
| 22 | Spaulders of Lost Paths (278421) | 8.9 |  |  |  | 8.9 | 24.3 | 6.9 | top |  |
| 23 | Spaulders of The Five Thunders (227019) | 21.1 |  |  | 2.9 | 24.0 | 23.1 | 24.2 | top, guide |  |
| 24 | Death's Clutch (14503) | 15.3 |  |  |  | 15.3 | 24.2 | 14.2 | top, guide |  |
| 25 | Shroud of the Nathrezim (18720) | 21.6 |  |  |  | 21.6 | 20.9 | 22.0 | top |  |
| 26 | Ironfeather Shoulders (15067) | 16.7 |  |  | 4.1 | 20.8 | 20.3 | 21.1 | top |  |
| 27 | Defiler's Mail Pauldrons (20203) | 18.4 |  |  | 2.3 | 20.7 | 20.1 | 20.9 | top, guide |  |
| 28 | Darkspear Pauldrons (272105) | 20.4 |  |  |  | 20.4 | 19.6 | 20.9 | top |  |
| 29 | Darkspear Epaulets (272106) | 20.4 |  |  |  | 20.4 | 19.6 | 20.9 | top, guide |  |
| 30 | Darkspear Shoulderguards (272958) | 20.6 |  |  |  | 20.6 | 19.9 | 20.9 | top |  |
| 31 | Darkspear Shoulderpads (272103) | 19.0 |  |  |  | 19.0 | 18.3 | 19.2 | top |  |
| 32 | Darkspear Shoulders (272104) | 19.0 |  |  |  | 19.0 | 18.3 | 19.2 | top |  |
| 33 | Defiler's Lizardhide Shoulders (20175) | 17.8 |  |  | 1.1 | 18.9 | 18.2 | 19.1 | set partner |  |
| 35 | Defiler's Chain Pauldrons (20158) | 16.4 |  |  | 2.3 | 18.7 | 18.1 | 19.0 | set partner |  |
| 38 | Magister's Mantle (16689) | 14.7 |  |  | 2.5 | 17.2 | 16.7 | 17.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Wildheart Spaulders (16718) | 12.4 |  |  | 4.8 | 17.2 | 16.8 | 17.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Defiler's Leather Shoulders (20194) | 13.8 |  |  | 2.3 | 16.1 | 15.5 | 16.3 | set partner |  |
| 46 | Devout Mantle (16695) | 12.7 |  |  | 2.5 | 15.2 | 14.8 | 15.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Pauldrons of Elements (16669) | 12.2 |  |  | 3.0 | 15.2 | 14.8 | 15.4 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Defiler's Epaulets (20176) | 14.0 |  |  | 1.1 | 15.1 | 14.7 | 15.2 | set partner |  |
| 51 | Dreadmist Mantle (16701) | 12.3 |  |  | 2.5 | 14.8 | 14.3 | 14.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Shadowcraft Spaulders (16708) | 8.7 |  |  | 2.3 | 11.0 | 13.9 | 10.8 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Spiritcaller Epaulets (280944) | 12.7 |  |  | 0.9 | 13.6 | 13.2 | 13.8 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 74 | Mantle of The Five Thunders (227011) | 9.9 |  |  | 2.9 | 12.8 | 12.5 | 12.9 | set partner |  |
| 86 | Stormshroud Shoulders (15058) | 10.3 |  |  | 1.4 | 11.7 | 11.3 | 11.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 87 | Spiritcaller Epaulets (273938) | 10.8 |  |  | 0.9 | 11.7 | 11.4 | 11.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 88 | Defias Enforcer's Shoulderpads (276741) | 11.7 |  |  |  | 11.7 | 11.2 | 11.8 | unvalued: set not in the sim |  |
| 115 | Beaststalker's Mantle (16679) | 7.9 |  |  | 2.3 | 10.2 | 10.0 | 10.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 180 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (30 of 1462 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eskhandar's Pelt (18204) | 16.1 |  |  | 3.4 | 19.5 | 34.7 | 17.6 | top, conditional |  |
| 2 | Astral Veil (278539) | 15.3 |  |  |  | 15.3 | 32.1 | 13.1 | top, current |  |
| 3 | Omenfur Pelt (278962) | 9.5 |  |  |  | 9.5 | 29.7 | 6.9 | top |  |
| 4 | Decayer's Drape (278270) | 13.1 |  |  |  | 13.1 | 28.3 | 11.1 | top |  |
| 5 | Arcanoweave Cloak (272411) | 12.8 |  |  |  | 12.8 | 28.1 | 10.8 | top, guide |  |
| 6 | Cloak of the Unerring (278412) | 12.8 |  |  |  | 12.8 | 28.1 | 10.8 | top |  |
| 7 | Howler's Furs (272414) | 8.6 |  |  |  | 8.6 | 24.1 | 6.6 | top, guide |  |
| 8 | Drape of the Black March (278917) | 22.3 |  |  |  | 22.3 | 21.4 | 22.6 | top |  |
| 9 | Regent's Veil (278550) | 5.6 |  |  |  | 5.6 | 21.2 | 3.5 | top |  |
| 10 | Sapphiron Drape (17078) | 18.3 |  |  |  | 18.3 | 17.6 | 18.5 | top |  |
| 11 | Cloak of Wild Majesty (280205) | 18.2 |  |  |  | 18.2 | 17.1 | 18.5 | top |  |
| 12 | Cloak of Flames (3475) | 2.1 |  |  |  | 2.1 | 17.8 | 0.0 | top |  |
| 13 | Stalwart Cloak (272415) | 2.1 |  |  |  | 2.1 | 17.8 | 0.0 | top |  |
| 14 | Drape of the Black Thorn (278215) | 16.8 |  |  |  | 16.8 | 16.1 | 17.1 | top |  |
| 15 | Cloak of the Verdant Conclave (278446) | 16.3 |  |  |  | 16.3 | 15.5 | 16.4 | top |  |
| 16 | Heliotrope Cloak (18496) | 15.5 |  |  |  | 15.5 | 14.9 | 15.8 | top, guide |  |
| 17 | Shroud of Bygone Thrones (278514) | 15.4 |  |  |  | 15.4 | 14.8 | 15.6 | top |  |
| 18 | Tattered Kirin Tor Cloak (286994) | 5.2 |  |  |  | 5.2 | 12.9 | 4.2 | top |  |
| 19 | Windserpent Scaled Cloak (284866) | 4.8 |  |  |  | 4.8 | 12.5 | 3.8 | top |  |
| 20 | Phantom Commander Cloak (278259) | 11.0 |  |  |  | 11.0 | 10.6 | 11.2 | top |  |
| 21 | Fel Cape (279269) | 10.9 |  |  |  | 10.9 | 10.4 | 11.1 | top |  |
| 22 | Hide of the Wild (18510) | 11.0 |  |  |  | 11.0 | 10.5 | 11.1 | top |  |
| 23 | Royal Tribunal Cloak (13376) | 10.4 |  |  |  | 10.4 | 10.0 | 10.5 | top |  |
| 24 | Chromatic Cloak (18509) | 10.3 |  |  |  | 10.3 | 9.9 | 10.5 | top |  |
| 25 | Cape of the Black Baron (13340) | 10.3 |  |  |  | 10.3 | 9.9 | 10.5 | top, guide |  |
| 26 | Shroud of the Exile (15421) | 10.3 |  |  |  | 10.3 | 9.9 | 10.4 | top |  |
| 28 | Adventurer's Cape of the Gorilla (10258, suffix 951) | 10.2 |  |  |  | 10.2 | 9.9 | 10.3 | top |  |
| 34 | Pale Moon Cloak (18734) | 5.2 |  |  |  | 5.2 | 9.7 | 4.5 | guide |  |
| 58 | Cloak of the Fleshborer (280062) | 8.5 |  |  |  | 8.5 | 8.2 | 8.6 | guide |  |
| 59 | Shroud of Domination (22337) | 8.6 |  |  |  | 8.6 | 8.2 | 8.6 | guide |  |

## chest (43 of 2526 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Scarletfang Vest (278935) | 26.2 |  |  |  | 26.2 | 56.7 | 22.4 | top |  |
| 2 | Robe of Withered Boughs (278236) | 22.8 |  |  |  | 22.8 | 53.5 | 18.7 | top |  |
| 3 | Vest of the Lightless Sky (278509) | 35.9 |  |  |  | 35.9 | 50.3 | 34.3 | top |  |
| 4 | Blightbark Hauberk (278251) | 22.0 |  |  |  | 22.0 | 46.5 | 18.9 | top, conditional |  |
| 5 | Ritualforged Breastplate (280210) | 29.9 |  |  |  | 29.9 | 44.6 | 28.0 | top |  |
| 6 | Spiritcaller Armor (280955) | 37.1 |  |  | 4.6 | 41.8 | 40.3 | 42.2 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 7 | Dawn Armor (252483) | 26.3 |  |  |  | 26.3 | 41.1 | 24.7 | top, guide |  |
| 8 | Robes of Dark Summons (280057) | 12.4 |  |  |  | 12.4 | 40.3 | 8.7 | top |  |
| 9 | Breastplate of the Drowned Moon (278931) | 38.5 |  |  |  | 38.5 | 37.0 | 39.1 | top |  |
| 10 | Chain of the Dark Elder (278314) | 37.9 |  |  |  | 37.9 | 36.5 | 38.3 | top |  |
| 11 | Chain of The Five Thunders (227024) | 34.6 |  |  | 2.9 | 37.5 | 36.2 | 37.9 | top, guide |  |
| 12 | Wildfang Chainmail (278544) | 22.2 |  |  |  | 22.2 | 37.2 | 20.5 | top, conditional |  |
| 13 | Breastplate of Bloodthirst (12757) | 21.6 |  |  |  | 21.6 | 36.5 | 19.8 | top |  |
| 14 | Starshaper Vestments (278307) | 36.0 |  |  |  | 36.0 | 34.6 | 36.5 | top |  |
| 15 | Cuirass of the Broken Oath (278275) | 35.0 |  |  |  | 35.0 | 33.6 | 35.7 | top |  |
| 16 | Savage Gladiator Chain (11726) | 28.8 |  |  | 5.6 | 34.4 | 33.3 | 34.9 | top, guide |  |
| 17 | Tunic of the Restless (278449) | 14.4 |  |  |  | 14.4 | 34.4 | 11.9 | top, conditional |  |
| 18 | Timbermaw Tunic (252484) | 33.7 |  |  |  | 33.7 | 32.3 | 34.1 | top, guide |  |
| 19 | Furbolg Rib Protector (280084) | 10.7 |  |  |  | 10.7 | 34.0 | 7.7 | top |  |
| 20 | Spiritcaller Embrace (280961) | 29.8 |  |  | 2.5 | 32.3 | 31.2 | 32.7 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 21 | Onyxia Scale Breastplate (15141) | 31.0 |  |  |  | 31.0 | 29.9 | 31.6 | top, guide |  |
| 22 | Gloomhide Chestguard (278422) | 31.0 |  |  |  | 31.0 | 29.8 | 31.4 | top |  |
| 23 | Vest of Unshackled Beasts (278541) | 28.7 |  |  |  | 28.7 | 27.6 | 29.0 | top, conditional |  |
| 24 | Vest of The Five Thunders (227004) | 24.2 |  |  | 2.9 | 27.2 | 26.3 | 27.4 | top, guide |  |
| 25 | Tunic of The Five Thunders (227016) | 23.8 |  |  | 2.9 | 26.7 | 25.9 | 27.2 | top |  |
| 26 | Tombstone Breastplate (13944) | 26.6 |  |  |  | 26.6 | 25.5 | 27.1 | top, guide |  |
| 27 | Ogre Forged Hauberk (18530) | 26.0 |  |  |  | 26.0 | 25.0 | 26.5 | top, guide |  |
| 28 | Shadowcraft Tunic (16721) | 11.7 |  |  | 2.3 | 14.0 | 26.3 | 12.6 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Cutthroat Chestguard (276739) | 9.5 |  |  |  | 9.5 | 25.0 | 7.5 | guide |  |
| 30 | Vest of Elements (16666) | 21.6 |  |  | 3.0 | 24.6 | 23.8 | 24.8 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Warhide Vest (278973) | 22.4 |  |  |  | 22.4 | 21.6 | 22.8 | conditional |  |
| 35 | Stormshroud Armor (15056) | 20.6 |  |  | 1.4 | 22.0 | 21.2 | 22.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 36 | Magister's Robes (16688) | 19.7 |  |  | 2.5 | 22.1 | 21.5 | 22.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Beaststalker's Tunic (16674) | 18.8 |  |  | 2.3 | 21.1 | 20.5 | 21.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Ironfeather Breastplate (15066) | 15.4 |  |  | 4.1 | 19.5 | 19.1 | 19.8 | set partner |  |
| 64 | Devout Robe (16690) | 15.6 |  |  | 2.5 | 18.1 | 17.7 | 18.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Bloodmail Hauberk (14611) | 13.6 |  |  | 4.5 | 18.0 | 17.6 | 18.2 | set partner |  |
| 67 | Spiritcaller Breastplate (280950) | 16.7 |  |  | 0.9 | 17.7 | 17.2 | 17.9 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 77 | Wildheart Vest (16706) | 12.4 |  |  | 4.8 | 17.2 | 16.9 | 17.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Robe (16700) | 13.8 |  |  | 2.5 | 16.2 | 15.8 | 16.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Defias Enforcer's Chest (287020) | 15.3 |  |  |  | 15.3 | 14.7 | 15.5 | unvalued: set not in the sim |  |
| 230 | Dragonscale Breastplate (8367) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 239 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (36 of 1505 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Destructive Bindings (278948) | 21.1 |  |  |  | 21.1 | 37.1 | 19.1 | top, current |  |
| 2 | Nightwarden Bindings (278977) | 10.3 |  |  |  | 10.3 | 33.6 | 7.3 | top |  |
| 3 | Kindred Bands (278499) | 15.0 |  |  |  | 15.0 | 30.2 | 13.1 | top |  |
| 4 | Dreamsap Wristguards (278542) | 12.4 |  |  |  | 12.4 | 27.8 | 10.5 | top |  |
| 5 | Moonwake Bands (278210) | 8.5 |  |  |  | 8.5 | 24.0 | 6.5 | top |  |
| 6 | Vambraces of Echoing Stone (279494) | 23.4 |  |  |  | 23.4 | 22.4 | 23.7 | top |  |
| 7 | Stillwind's Bindings (278502) | 7.7 |  |  |  | 7.7 | 23.2 | 5.8 | top |  |
| 8 | Black Court Bindings (279047) | 7.0 |  |  |  | 7.0 | 22.6 | 4.9 | top |  |
| 9 | Slashclaw Bracers (13211) | 4.9 |  |  |  | 4.9 | 20.6 | 2.9 | top, guide |  |
| 10 | Blackmist Armguards (12966) | 4.6 |  |  |  | 4.6 | 20.2 | 2.5 | top, guide |  |
| 11 | Bracers of Unending Watch (278978) | 19.5 |  |  |  | 19.5 | 18.1 | 19.8 | top |  |
| 12 | Time-Forgotten Bindings (287041) | 2.2 |  |  |  | 2.2 | 17.9 | 0.1 | top |  |
| 13 | Snowdrift Bindings (278321) | 17.5 |  |  |  | 17.5 | 16.9 | 17.8 | top |  |
| 14 | Bracers of Natural Order (278458) | 17.5 |  |  |  | 17.5 | 16.8 | 17.6 | top |  |
| 15 | Wildheart Bracers (16714) | 11.6 |  |  | 4.8 | 16.4 | 15.9 | 16.5 | top, guide: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Bracers of the Unmade King (280208) | 16.3 |  |  |  | 16.3 | 15.7 | 16.5 | top |  |
| 17 | Bands of The Five Thunders (227017) | 12.9 |  |  | 2.9 | 15.8 | 15.3 | 15.9 | top, guide |  |
| 18 | Bracers of Elsewhere (278943) | 14.8 |  |  |  | 14.8 | 14.2 | 14.9 | top |  |
| 19 | Bindings of The Five Thunders (227001) | 11.7 |  |  | 2.9 | 14.6 | 14.1 | 14.7 | top |  |
| 20 | Bindings of Elements (16671) | 7.0 |  |  | 3.0 | 10.0 | 14.6 | 9.5 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Dryad's Wrist Bindings (19595) | 13.3 |  |  |  | 13.3 | 12.9 | 13.5 | top |  |
| 22 | Tranquil Wristguards (279256) | 13.3 |  |  |  | 13.3 | 12.8 | 13.4 | top, guide |  |
| 23 | Windtalker's Wristguards (19582) | 13.2 |  |  |  | 13.2 | 12.7 | 13.3 | top, guide |  |
| 24 | Forest Stalker's Bracers (19587) | 12.7 |  |  |  | 12.7 | 12.2 | 12.9 | top, guide |  |
| 25 | Sky-Shorn Bracers (278473) | 12.4 |  |  |  | 12.4 | 12.0 | 12.6 | top, conditional |  |
| 26 | Stormroot Bindings (278213) | 12.4 |  |  |  | 12.4 | 11.9 | 12.5 | top |  |
| 27 | Spitfire Bracers (20481) | 11.5 |  |  |  | 11.5 | 11.1 | 11.7 | top |  |
| 28 | Dryad's Wrist Bindings (19596) | 11.5 |  |  |  | 11.5 | 11.0 | 11.6 | top |  |
| 29 | Astral Bindings (278300) | 11.3 |  |  |  | 11.3 | 10.8 | 11.5 | top |  |
| 30 | Magister's Bindings (16683) | 8.6 |  |  | 2.5 | 11.1 | 10.8 | 11.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Dreadmist Bracers (16703) | 7.9 |  |  | 2.5 | 10.3 | 10.1 | 10.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Bracers of The Five Thunders (227009) | 7.4 |  |  | 2.9 | 10.3 | 10.1 | 10.4 | set partner |  |
| 46 | Bands of the Abyss (278435) | 10.1 |  |  |  | 10.1 | 9.7 | 10.3 | conditional |  |
| 73 | Devout Bracers (16697) | 6.0 |  |  | 2.5 | 8.5 | 8.3 | 8.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Beaststalker's Bindings (16681) | 5.6 |  |  | 2.3 | 8.0 | 7.8 | 8.1 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Shadowcraft Bracers (16710) | 5.6 |  |  | 2.3 | 8.0 | 7.8 | 8.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (45 of 1778 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 25.9 |  |  |  | 25.9 | 54.4 | 22.1 | top |  |
| 2 | Legionmaster's Handgrips (278988) | 25.8 |  |  |  | 25.8 | 43.7 | 23.6 | top |  |
| 3 | Spiritcaller Grips (280952) | 22.1 |  |  | 4.6 | 26.8 | 41.7 | 24.8 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 4 | Thunderwake Handguards (278510) | 16.4 |  |  |  | 16.4 | 37.9 | 13.5 | top |  |
| 5 | Spiritcaller Grips (273933) | 19.1 |  |  | 4.6 | 23.7 | 37.2 | 21.9 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 6 | Gloves of Distant Self (278971) | 34.0 |  |  |  | 34.0 | 32.7 | 34.5 | top |  |
| 7 | Starbreaker Gauntlets (278496) | 33.9 |  |  |  | 33.9 | 32.6 | 34.3 | top |  |
| 8 | Gloves of Bitter Service (278464) | 17.5 |  |  |  | 17.5 | 34.1 | 15.3 | top |  |
| 9 | Spiritcaller Gloves (280958) | 15.8 |  |  | 2.5 | 18.3 | 33.6 | 16.4 | top, guide: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 10 | Skyfury Gauntlets (20133) | 18.1 |  |  |  | 18.1 | 33.2 | 16.3 | top, guide |  |
| 11 | Gauntlets of The Five Thunders (227006) | 14.5 |  |  | 2.9 | 17.4 | 32.7 | 15.5 | top |  |
| 12 | Grips of Tortured Worlds (278923) | 31.6 |  |  |  | 31.6 | 30.4 | 32.1 | top |  |
| 13 | Voone's Vice Grips (13963) | 6.5 |  |  |  | 6.5 | 30.0 | 3.5 | top, guide |  |
| 14 | Spiritcaller Gloves (276539) | 13.7 |  |  | 2.5 | 16.2 | 29.9 | 14.4 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Stormshroud Gloves (21278) | 12.4 |  |  | 1.4 | 13.8 | 29.1 | 11.9 | top, guide: Stormshroud Armor: 3 piece bonus not modelled |  |
| 16 | Mirewoven Mitts (278413) | 10.0 |  |  |  | 10.0 | 28.7 | 7.7 | top |  |
| 17 | Gloves of Unbound Thought (279485) | 28.1 |  |  |  | 28.1 | 27.0 | 28.5 | top |  |
| 18 | Talons of the Iron Raven (279503) | 27.9 |  |  |  | 27.9 | 26.6 | 28.2 | top |  |
| 19 | Longwatch Handguards (278205) | 27.2 |  |  |  | 27.2 | 26.2 | 27.8 | top |  |
| 20 | Storm Gauntlets (12632) | 9.5 | 2.2 |  |  | 11.7 | 27.1 | 9.6 | top |  |
| 21 | Fists of The Five Thunders (227022) | 23.7 |  |  | 2.9 | 26.6 | 25.7 | 27.0 | top, guide |  |
| 22 | Gauntlets of Elements (16672) | 9.8 |  |  | 3.0 | 12.8 | 26.8 | 11.1 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Bloodmail Gauntlets (14615) | 21.0 |  |  | 4.5 | 25.5 | 24.7 | 25.8 | top, guide |  |
| 24 | Gloves of Stolen Divinity (280209) | 25.1 |  |  |  | 25.1 | 24.1 | 25.5 | top |  |
| 25 | Dreadmist Wraps (16705) | 7.0 |  |  | 2.5 | 9.5 | 25.1 | 7.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Godhunter Grips (278390) | 17.3 |  |  |  | 17.3 | 24.5 | 16.4 | conditional |  |
| 29 | Gloves of Flourishing Grace (278407) | 21.7 |  |  |  | 21.7 | 20.9 | 22.0 | top |  |
| 30 | Grips of Influence (278552) | 21.8 |  |  |  | 21.8 | 20.9 | 22.0 | top |  |
| 31 | Gemcutter's Grips (278918) | 20.9 |  |  |  | 20.9 | 20.0 | 21.1 | top, conditional |  |
| 32 | Gordok's Gauntlets (18367) | 20.0 |  |  |  | 20.0 | 19.2 | 20.3 | top |  |
| 33 | Gordok's Gloves (18368) | 18.9 |  |  |  | 18.9 | 18.2 | 19.3 | top, guide |  |
| 34 | Devilsaur Gauntlets (15063) | 16.8 |  |  | 2.1 | 18.9 | 18.2 | 19.1 | top, guide |  |
| 35 | Brightspark Gloves (18387) | 18.6 |  |  |  | 18.6 | 17.9 | 19.0 | top |  |
| 37 | Savage Gladiator Grips (11730) | 12.1 |  |  | 5.6 | 17.8 | 17.4 | 18.0 | set partner |  |
| 39 | Spiritcaller Gauntlets (280949) | 16.6 |  |  | 0.9 | 17.5 | 16.9 | 17.7 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 46 | Timbermaw Brawlers (19049) | 15.8 |  |  |  | 15.8 | 15.2 | 16.0 | guide |  |
| 48 | Felclaw Gauntlets (278655) | 15.6 |  |  |  | 15.6 | 15.0 | 15.9 | conditional |  |
| 53 | Spiritcaller Gauntlets (273937) | 14.2 |  |  | 0.9 | 15.1 | 14.6 | 15.3 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 78 | Beaststalker's Gloves (16676) | 10.7 |  |  | 2.3 | 13.0 | 12.7 | 13.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Magister's Gloves (16684) | 10.4 |  |  | 2.5 | 12.9 | 12.6 | 13.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Shadowcraft Gloves (16712) | 10.0 |  |  | 2.3 | 12.3 | 12.0 | 12.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Grasp of The Five Thunders (227014) | 9.3 |  |  | 2.9 | 12.3 | 12.0 | 12.4 | set partner |  |
| 109 | Wildheart Gloves (16717) | 6.7 |  |  | 4.8 | 11.5 | 11.4 | 11.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Vaelorian's Clutches (278264) | 11.4 |  |  |  | 11.4 | 11.0 | 11.6 | conditional |  |
| 132 | Devout Gloves (16692) | 7.6 |  |  | 2.5 | 10.0 | 9.9 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (41 of 1623 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonsplitter Cord (278308) | 28.2 |  |  |  | 28.2 | 42.9 | 26.6 | top, current |  |
| 2 | Wildkeeper's Cord (278204) | 15.7 |  |  |  | 15.7 | 38.9 | 12.7 | top |  |
| 3 | Warbelt of the Wildlord (279497) | 24.7 |  |  |  | 24.7 | 36.4 | 23.2 | top |  |
| 4 | Lover's Guile (278965) | 16.4 |  |  |  | 16.4 | 34.8 | 14.1 | top |  |
| 5 | Girdle of The Five Thunders (227018) | 16.1 |  |  | 2.9 | 19.1 | 34.3 | 17.1 | top, guide |  |
| 6 | Waistband of Ala'ro (278320) | 17.6 |  |  |  | 17.6 | 32.7 | 15.7 | top |  |
| 7 | Webwoven Sash (278659) | 15.8 |  |  |  | 15.8 | 31.0 | 13.8 | top, conditional |  |
| 8 | Winterhide Cinch (278616) | 29.9 |  |  |  | 29.9 | 28.7 | 30.3 | top |  |
| 9 | Ban'thok Sash (11662) | 12.2 |  |  |  | 12.2 | 27.6 | 10.2 | top |  |
| 10 | Clutch of Andros (13956) | 12.0 |  |  |  | 12.0 | 27.4 | 10.0 | top, guide |  |
| 11 | Belt of the Archmage (18405) | 26.8 |  |  |  | 26.8 | 25.8 | 27.2 | top, guide |  |
| 12 | Belt of Faded Steps (278416) | 26.6 |  |  |  | 26.6 | 25.6 | 27.0 | top |  |
| 13 | Darklash Girdle (278951) | 26.4 |  |  |  | 26.4 | 25.4 | 26.9 | top |  |
| 14 | Grovemender's Cinch (278392) | 26.3 |  |  |  | 26.3 | 25.3 | 26.7 | top |  |
| 15 | Girdle of Soothing Winds (278295) | 26.2 |  |  |  | 26.2 | 25.2 | 26.5 | top |  |
| 16 | Marksman's Girdle (22232) | 10.1 |  |  |  | 10.1 | 25.5 | 8.2 | top, guide |  |
| 17 | Cord of The Five Thunders (227008) | 22.1 |  |  | 2.9 | 25.0 | 24.2 | 25.4 | top |  |
| 18 | Defiance Waistcord (278986) | 21.4 |  |  |  | 21.4 | 20.7 | 21.8 | top |  |
| 19 | Defiler's Mail Girdle (20195) | 19.1 |  |  | 2.3 | 21.4 | 20.7 | 21.8 | top |  |
| 20 | Starcaller Cord (279489) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 21 | Defiler's Chain Girdle (20150) | 18.2 |  |  | 2.3 | 20.5 | 19.8 | 20.8 | top |  |
| 22 | Defiler's Leather Girdle (20190) | 18.2 |  |  | 2.3 | 20.5 | 19.8 | 20.8 | top |  |
| 23 | Defiler's Lizardhide Girdle (20171) | 19.1 |  |  | 1.1 | 20.2 | 19.5 | 20.6 | top |  |
| 24 | Defiler's Cloth Girdle (20163) | 19.2 |  |  | 1.1 | 20.3 | 19.5 | 20.6 | top |  |
| 25 | Bloodmail Belt (14614) | 15.2 |  |  | 4.5 | 19.7 | 19.1 | 19.9 | top |  |
| 26 | Ferocity of the Timbermaw (227805) | 19.5 |  |  |  | 19.5 | 18.7 | 19.7 | top |  |
| 27 | Stormseeker's Girdle (272399) | 19.1 |  |  |  | 19.1 | 18.4 | 19.3 | top |  |
| 28 | Cincture of Possession (278428) | 18.9 |  |  |  | 18.9 | 18.2 | 19.1 | top |  |
| 29 | Windseeker's Belt (272410) | 18.7 |  |  |  | 18.7 | 17.9 | 18.7 | guide |  |
| 30 | Warpwood Binding (18393) | 18.3 |  |  |  | 18.3 | 17.6 | 18.7 | guide |  |
| 32 | Cord of Elements (16673) | 15.3 |  |  | 3.0 | 18.3 | 17.8 | 18.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Girdle of Insight (18504) | 18.1 |  |  |  | 18.1 | 17.5 | 18.3 | guide |  |
| 34 | Sash of The Five Thunders (227010) | 14.6 |  |  | 2.9 | 17.5 | 17.0 | 17.8 | set partner |  |
| 35 | Magister's Belt (16685) | 14.7 |  |  | 2.5 | 17.2 | 16.6 | 17.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Might of the Timbermaw (19044) | 15.8 |  |  |  | 15.8 | 15.2 | 16.0 | guide |  |
| 43 | Wildheart Belt (16716) | 10.7 |  |  | 4.8 | 15.5 | 15.2 | 15.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Verek's Leash (22242) | 15.4 |  |  |  | 15.4 | 14.8 | 15.5 | guide |  |
| 47 | Beaststalker's Belt (16680) | 12.7 |  |  | 2.3 | 15.0 | 14.6 | 15.2 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Devout Belt (16696) | 12.2 |  |  | 2.5 | 14.7 | 14.3 | 14.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Dreadmist Belt (16702) | 12.0 |  |  | 2.5 | 14.5 | 14.1 | 14.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Shadowcraft Belt (16713) | 10.0 |  |  | 2.3 | 12.3 | 12.0 | 12.5 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (44 of 2006 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dreadspun Legwraps (278934) | 27.3 |  |  |  | 27.3 | 49.9 | 24.5 | top |  |
| 2 | Wildweave Pants (278389) | 25.4 |  |  |  | 25.4 | 49.7 | 22.2 | top |  |
| 3 | Moonscribe Trousers (278520) | 29.4 |  |  |  | 29.4 | 44.2 | 27.6 | top |  |
| 4 | Leggings of the White Summit (278319) | 24.1 |  |  |  | 24.1 | 43.7 | 21.6 | top |  |
| 5 | Miststalker Leggings (278414) | 41.6 |  |  |  | 41.6 | 40.0 | 42.2 | top |  |
| 6 | Outrider's Chain Leggings (22673) | 25.5 |  |  |  | 25.5 | 40.3 | 24.0 | top |  |
| 7 | Spiritcaller Leggings (280954) | 34.6 |  |  | 4.6 | 39.2 | 37.9 | 39.6 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 8 | Overgrowth Leggings (279516) | 24.1 |  |  |  | 24.1 | 39.0 | 22.2 | top |  |
| 9 | Kilt of The Five Thunders (227005) | 18.4 |  |  | 2.9 | 21.4 | 36.5 | 19.5 | top |  |
| 10 | Leggings of Ancient Council (278443) | 35.6 |  |  |  | 35.6 | 34.2 | 36.1 | top |  |
| 11 | Ironfeather Leggings (252486) | 35.3 |  |  |  | 35.3 | 33.9 | 35.7 | top, guide |  |
| 12 | Pristine Scorpid Leggings (252606) | 35.0 |  |  |  | 35.0 | 33.5 | 35.3 | top, guide |  |
| 13 | Spiritcaller Leggings (273932) | 30.1 |  |  | 4.6 | 34.8 | 33.6 | 35.1 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 14 | Prestor's Stride (278553) | 19.7 |  |  |  | 19.7 | 34.8 | 17.9 | top, conditional |  |
| 15 | Leggings of Borrowed Flesh (278436) | 33.3 |  |  |  | 33.3 | 32.0 | 33.9 | top |  |
| 16 | Blademaster Leggings (12963) | 18.0 |  |  |  | 18.0 | 33.1 | 16.1 | top, guide |  |
| 17 | Legguards of Bitter Cold (278611) | 32.2 |  |  |  | 32.2 | 31.0 | 32.6 | top, conditional |  |
| 18 | Outrider's Lizardhide Pants (22741) | 31.0 |  |  |  | 31.0 | 29.9 | 31.3 | top |  |
| 19 | Kilt of Eternal Devotion (278967) | 30.7 |  |  |  | 30.7 | 29.6 | 31.2 | top |  |
| 20 | Outrider's Mail Leggings (22676) | 29.1 |  |  |  | 29.1 | 28.1 | 29.5 | top |  |
| 21 | Magister's Leggings (16687) | 13.0 |  |  | 2.5 | 15.4 | 29.3 | 13.8 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Cabochon-Stitched Leggings (278663) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 24 | Dusksong Dungarees (278294) | 28.2 |  |  |  | 28.2 | 27.0 | 28.7 | top |  |
| 27 | Spiritcaller Pants (280947) | 26.1 |  |  | 0.9 | 27.1 | 26.2 | 27.5 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 28 | Spiritcaller Kilt (280960) | 24.6 |  |  | 2.5 | 27.1 | 26.2 | 27.3 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 29 | Legplates of The Five Thunders (227020) | 23.0 |  |  | 2.9 | 25.9 | 25.0 | 26.1 | top, guide |  |
| 30 | Legwraps of Gathering Flame (278970) | 25.3 |  |  |  | 25.3 | 24.3 | 25.7 | top |  |
| 31 | Red Dragonscale Leggings (252603) | 24.9 |  |  |  | 24.9 | 24.0 | 25.2 | top |  |
| 32 | Defias Enforcer's Legguards (276746) | 9.6 |  |  |  | 9.6 | 25.1 | 7.7 | unvalued: set not in the sim |  |
| 33 | Spiritcaller Pants (273936) | 23.3 |  |  | 0.9 | 24.2 | 23.4 | 24.6 | top, unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 34 | Bloodmail Legguards (14612) | 19.9 |  |  | 4.5 | 24.3 | 23.6 | 24.6 | guide |  |
| 35 | Kaldorei Resistance Leggings (278511) | 23.7 |  |  |  | 23.7 | 22.8 | 23.9 | conditional |  |
| 37 | Spiritcaller Kilt (276538) | 21.0 |  |  | 2.5 | 23.5 | 22.7 | 23.7 | unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 38 | Devilsaur Leggings (15062) | 21.0 |  |  | 2.1 | 23.1 | 22.3 | 23.4 | guide |  |
| 40 | Stormshroud Pants (15057) | 20.6 |  |  | 1.4 | 22.0 | 21.2 | 22.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 44 | Wildheart Kilt (16719) | 16.9 |  |  | 4.8 | 21.7 | 21.1 | 21.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Warbear Woolies (15065) | 20.9 |  |  |  | 20.9 | 20.1 | 21.1 | guide |  |
| 50 | Beaststalker's Pants (16678) | 18.2 |  |  | 2.3 | 20.6 | 20.0 | 20.9 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Kilt of Elements (16668) | 15.7 |  |  | 3.0 | 18.7 | 18.2 | 18.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Savage Gladiator Leggings (11728) | 12.8 |  |  | 5.6 | 18.5 | 18.0 | 18.6 | set partner |  |
| 88 | Leggings of The Five Thunders (227012) | 12.8 |  |  | 2.9 | 15.7 | 15.3 | 15.9 | set partner |  |
| 102 | Dreadmist Leggings (16699) | 12.6 |  |  | 2.5 | 15.1 | 14.7 | 15.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Devout Skirt (16694) | 11.5 |  |  | 2.5 | 14.0 | 13.7 | 14.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 132 | Shadowcraft Pants (16709) | 9.7 |  |  | 2.3 | 12.0 | 11.7 | 12.3 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (47 of 1688 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 17.7 |  |  |  | 17.7 | 47.2 | 14.0 | top |  |
| 2 | Boots of Emerald Lightning (278444) | 20.7 |  |  |  | 20.7 | 38.9 | 18.5 | top |  |
| 3 | Spiritcaller Treads (280953) | 30.2 |  |  | 4.6 | 34.9 | 33.7 | 35.2 | top, current: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 4 | Bloodmail Boots (14616) | 14.8 |  |  | 4.5 | 19.3 | 34.6 | 17.4 | top, guide |  |
| 5 | Shriekstep Slippers (278463) | 14.0 |  |  |  | 14.0 | 34.1 | 11.5 | top |  |
| 6 | Spiritcaller Treads (273935) | 26.9 |  |  | 4.6 | 31.5 | 30.4 | 31.8 | top, unvalued: The Spiritcaller's Rage: 3 piece bonus not modelled |  |
| 7 | Grovewalker Treads (278211) | 14.6 |  |  |  | 14.6 | 29.9 | 12.8 | top |  |
| 8 | Ashleaf Treads (278409) | 10.6 |  |  |  | 10.6 | 29.1 | 8.1 | top |  |
| 9 | Kayser's Boots of Precision (22231) | 13.1 |  |  |  | 13.1 | 28.4 | 11.2 | top, guide |  |
| 10 | Greaves of Withering Despair (22240) | 11.8 |  |  |  | 11.8 | 27.2 | 9.8 | top, guide |  |
| 11 | Windreaver Greaves (13967) | 11.7 |  |  |  | 11.7 | 27.1 | 9.8 | top, guide |  |
| 12 | Phasewalkers (278301) | 24.8 |  |  |  | 24.8 | 23.8 | 25.0 | top |  |
| 13 | Footpads of Secret Trysts (278966) | 23.7 |  |  |  | 23.7 | 22.9 | 24.1 | top |  |
| 14 | Spiritcaller Boots (280959) | 18.3 |  |  | 2.5 | 20.8 | 20.0 | 20.9 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 15 | Treads of The Five Thunders (227023) | 17.9 |  |  | 2.9 | 20.8 | 20.1 | 20.9 | top, guide |  |
| 16 | Footwraps of Serenity (278455) | 20.5 |  |  |  | 20.5 | 19.8 | 20.9 | top |  |
| 17 | Flickerstep Treads (278937) | 20.4 |  |  |  | 20.4 | 19.7 | 20.6 | top, conditional |  |
| 18 | Stillwater Striders (278930) | 20.1 |  |  |  | 20.1 | 19.3 | 20.5 | top, conditional |  |
| 19 | Slippers of The Five Thunders (227007) | 17.2 |  |  | 2.9 | 20.1 | 19.5 | 20.3 | top |  |
| 20 | Pulsewalker Boots (278919) | 19.3 |  |  |  | 19.3 | 18.5 | 19.7 | top, conditional |  |
| 21 | Sayaadstep Sandals (278556) | 18.6 |  |  |  | 18.6 | 18.0 | 18.8 | top |  |
| 22 | Footpads of Final Judgment (278976) | 18.5 |  |  |  | 18.5 | 17.8 | 18.7 | top, conditional |  |
| 23 | Spiritcaller Boots (276541) | 16.0 |  |  | 2.5 | 18.5 | 17.9 | 18.6 | top, unvalued: The Spiritcaller's Storm: 3 piece bonus not modelled |  |
| 24 | Foreststalker Treads (278480) | 18.2 |  |  |  | 18.2 | 17.5 | 18.6 | top |  |
| 25 | Legionstriders (278266) | 17.9 |  |  |  | 17.9 | 17.2 | 18.0 | top, conditional |  |
| 26 | Savage Gladiator Greaves (11731) | 10.2 |  |  | 5.6 | 15.8 | 15.4 | 16.0 | top |  |
| 27 | Dragonrider Boots (18102) | 15.7 |  |  |  | 15.7 | 15.1 | 15.9 | top |  |
| 28 | Snowrunners (278656) | 15.4 |  |  |  | 15.4 | 14.8 | 15.5 | conditional |  |
| 29 | Footwraps of the Fallen Watch (278254) | 15.3 |  |  |  | 15.3 | 14.8 | 15.5 | conditional |  |
| 30 | Shadowcraft Boots (16711) | 8.5 |  |  | 2.3 | 10.9 | 15.3 | 10.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Spiritcaller Greaves (280945) | 12.9 |  |  | 0.9 | 13.8 | 13.4 | 14.0 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 39 | Magister's Boots (16682) | 11.2 |  |  | 2.5 | 13.7 | 13.4 | 13.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Greaves of The Five Thunders (227015) | 10.1 |  |  | 2.9 | 13.0 | 12.8 | 13.2 | set partner |  |
| 54 | Boots of Elements (16670) | 9.5 |  |  | 3.0 | 12.5 | 12.2 | 12.6 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Defiler's Chain Greaves (20154) | 9.8 |  |  | 2.3 | 12.1 | 11.8 | 12.3 | set partner |  |
| 64 | Defiler's Mail Greaves (20199) | 9.8 |  |  | 2.3 | 12.1 | 11.8 | 12.3 | set partner |  |
| 67 | Defiler's Lizardhide Boots (20167) | 10.9 |  |  | 1.1 | 12.0 | 11.6 | 12.2 | set partner |  |
| 68 | Spiritcaller Greaves (273939) | 11.0 |  |  | 0.9 | 11.9 | 11.6 | 12.1 | unvalued: Spiritcaller Restoration (Tier 1): 3 piece bonus not modelled |  |
| 72 | Beaststalker's Boots (16675) | 9.5 |  |  | 2.3 | 11.8 | 11.4 | 12.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Scalegut Treaders (275618) | 11.9 |  |  |  | 11.9 | 11.4 | 12.0 | guide |  |
| 87 | Wildheart Boots (16715) | 6.6 |  |  | 4.8 | 11.4 | 11.3 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Defiler's Leather Boots (20186) | 8.2 |  |  | 2.3 | 10.6 | 10.2 | 10.7 | set partner |  |
| 111 | Defiler's Cloth Boots (20159) | 9.1 |  |  | 1.1 | 10.2 | 9.9 | 10.3 | set partner |  |
| 114 | Dreadmist Sandals (16704) | 7.5 |  |  | 2.5 | 10.0 | 9.8 | 10.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Devout Sandals (16691) | 7.2 |  |  | 2.5 | 9.6 | 9.5 | 9.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 157 | Stormcloth Boots (10039) | 6.9 |  |  |  | 6.9 | 6.5 | 6.9 | unvalued: set not in the sim |  |
| 161 | Defias Enforcer's Prowlers (287021) | 6.5 |  |  |  | 6.5 | 6.3 | 6.6 | unvalued: set not in the sim |  |

## finger (35 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of Fallen Ambition (280212) | 16.7 |  |  |  | 16.7 | 41.3 | 13.5 | top, current |  |
| 2 | Signet of Darkhallow (278981) | 16.4 |  |  |  | 16.4 | 34.7 | 14.0 | top |  |
| 3 | Gloomrunner's Ring (278426) | 8.0 |  |  |  | 8.0 | 31.4 | 5.0 | top |  |
| 4 | Don Julio's Band (19325) | 15.6 |  |  |  | 15.6 | 30.8 | 13.8 | top, guide |  |
| 5 | Ring of Last Light (278311) | 18.0 |  |  |  | 18.0 | 29.9 | 16.6 | top |  |
| 6 | Band of the Bound Wyrm (278395) | 8.9 |  |  |  | 8.9 | 29.1 | 6.2 | top, conditional |  |
| 7 | Channeler's Ring (272406) | 13.1 |  |  |  | 13.1 | 28.4 | 11.1 | top, guide |  |
| 8 | Ring of Violet Diamonds (278921) | 25.6 |  |  |  | 25.6 | 24.5 | 25.8 | top, current |  |
| 9 | Warden's Signet of Ferocity (275981) | 10.2 |  |  |  | 10.2 | 25.7 | 8.2 | top, guide |  |
| 10 | Watcher's Signet of Ferocity (275976) | 9.1 |  |  |  | 9.1 | 24.5 | 7.0 | top |  |
| 11 | Loop of Lingering Echoes (278433) | 23.8 |  |  |  | 23.8 | 22.9 | 24.1 | top, conditional |  |
| 12 | Tracker's Signet of Ferocity (275972) | 7.7 |  |  |  | 7.7 | 23.2 | 5.6 | top |  |
| 13 | Ring of Demonic Guile (18314) | 7.5 |  |  |  | 7.5 | 23.1 | 5.5 | top, guide |  |
| 14 | Rune Band of Wizardry (22339) | 7.4 |  |  |  | 7.4 | 22.9 | 5.4 | top, guide |  |
| 15 | Cutthroat's Signet (272408) | 7.4 |  |  |  | 7.4 | 22.9 | 5.4 | top, guide |  |
| 16 | Blackstone Ring (17713) | 6.7 |  |  |  | 6.7 | 22.3 | 4.7 | top, guide |  |
| 17 | Initiate's Signet of Ferocity (275968) | 6.7 |  |  |  | 6.7 | 22.3 | 4.7 | top |  |
| 18 | Tarnished Elven Ring (18500) | 5.8 |  |  |  | 5.8 | 21.4 | 3.8 | top |  |
| 19 | Venomvessel Ring (280015) | 2.5 |  |  |  | 2.5 | 19.8 | 0.2 | top, guide |  |
| 20 | Dragonslayer's Signet (18403) | 18.9 |  |  |  | 18.9 | 18.2 | 19.2 | top |  |
| 21 | Nighthunt Signet (278547) | 17.8 |  |  |  | 17.8 | 17.1 | 18.0 | top |  |
| 22 | Warden's Signet of Brilliance (275982) | 17.7 |  |  |  | 17.7 | 17.0 | 17.9 | top |  |
| 23 | Band of the Better Half (284716) | 17.5 |  |  |  | 17.5 | 16.7 | 17.6 | top, guide |  |
| 24 | Ring of Feral Hunger (279512) | 17.1 |  |  |  | 17.1 | 16.4 | 17.2 | top |  |
| 25 | Watcher's Signet of Brilliance (275977) | 16.5 |  |  |  | 16.5 | 15.8 | 16.7 | top |  |
| 28 | Don Mauricio's Band of Domination (22433) | 14.8 |  |  |  | 14.8 | 14.2 | 15.0 | top |  |
| 29 | Don Rodrigo's Band (21563) | 14.7 |  |  |  | 14.7 | 14.1 | 15.0 | top |  |
| 30 | Tracker's Signet of Brilliance (275973) | 14.4 |  |  |  | 14.4 | 13.8 | 14.6 | top |  |
| 31 | The Uncertain Circle (278945) | 13.8 |  |  |  | 13.8 | 13.2 | 14.1 | top |  |
| 32 | Amalgam's Band (22326) | 13.6 |  |  |  | 13.6 | 13.1 | 13.8 | top, guide |  |
| 33 | Initiate's Signet of Brilliance (275969) | 13.6 |  |  |  | 13.6 | 13.0 | 13.8 | top |  |
| 34 | Painweaver Band (13098) | 13.1 |  |  |  | 13.1 | 12.6 | 13.3 | top, guide |  |
| 35 | Eye of Orgrimmar (12545) | 12.8 |  |  |  | 12.8 | 12.3 | 12.9 | top |  |
| 36 | Engraved Band (260219) | 12.4 |  |  |  | 12.4 | 11.9 | 12.6 | guide |  |
| 149 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide: unmodelled use |  |

## trinket (71 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 2.5 | 1.9 |  |  | 4.4 | 23.2 | 1.9 | top, conditional |  |
| 2 | Left Tusk of Umbrinoth (278990) | 2.3 |  |  |  | 2.3 | 19.6 | 0.0 | top, conditional |  |
| 3 | Blackhand's Breadth (13965) | 10.3 | 8.4 |  |  | 18.6 | 18.2 | 18.9 | top, guide |  |
| 4 | Smolderweb's Eye (13213) | 2.1 |  |  |  | 2.1 | 17.8 | 0.0 | top, guide |  |
| 5 | Heart of Wyrmthalak (22321) | 0.0 | 16.5 |  |  | 16.5 | 16.5 | 16.5 | top, current | yes |
| 6 | Rune of the Guard Captain (19120) | 4.7 |  |  |  | 4.7 | 15.6 | 3.3 | top, guide |  |
| 7 | Darkmoon Card: Maelstrom (19289) | 0.0 | 14.1 |  |  | 14.1 | 14.1 | 14.1 | top, current | yes |
| 8 | Hand of Justice (11815) | 2.8 | 10.9 |  |  | 13.7 | 13.6 | 13.7 | top, guide |  |
| 9 | Cannonball Runner (13382) | 1.0 | 4.4 |  |  | 5.4 | 13.3 | 4.4 | top, guide |  |
| 10 | Inverted Stopwatch (278975) | 11.7 |  |  |  | 11.7 | 10.6 | 11.9 | top |  |
| 11 | Eye of the Beast (13968) | 10.3 | 0.5 |  |  | 10.8 | 10.3 | 11.0 | top |  |
| 12 | Jewel of the Guard Captain (270225) | 8.4 |  |  |  | 8.4 | 8.1 | 8.6 | top, guide |  |
| 13 | Chained Essence of Eranikus (10455) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, guide |  |
| 14 | Weakness Analyzer (272438) | 7.4 | 0.5 |  |  | 8.0 | 7.6 | 8.0 | top, guide |  |
| 15 | Behemoth Bones (280065) | 7.9 |  |  |  | 7.9 | 7.6 | 8.0 | top, guide |  |
| 16 | Right Tusk of Umbrinoth (280573) | 7.7 |  |  |  | 7.7 | 7.3 | 7.8 | top, conditional |  |
| 17 | Adaptive Combat Assistant (272437) | 7.7 | -0.3 |  |  | 7.4 | 7.0 | 7.5 | top, guide |  |
| 18 | Royal Seal of Eldre'Thalas (18471) | 7.4 |  |  |  | 7.4 | 7.1 | 7.4 | top, conditional |  |
| 19 | Infernal Lasso (219345) | 3.3 | 3.9 |  |  | 7.2 | 7.0 | 7.2 | top |  |
| 20 | Counterattack Lodestone (18537) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top, guide |  |
| 21 | The Hanging Thread (278939) | 7.0 |  |  |  | 7.0 | 6.7 | 7.0 | top |  |
| 22 | Briarwood Reed (12930) | 6.2 |  |  |  | 6.2 | 5.9 | 6.2 | top, conditional |  |
| 23 | Lucky Shovelnose Tuft (280060) | 5.7 |  |  |  | 5.7 | 5.6 | 5.8 | top, guide |  |
| 24 | Scalding Flamehoof (280074) | 5.7 |  |  |  | 5.7 | 5.5 | 5.8 | top, guide |  |
| 25 | Vigilance Charm (18370) | 5.0 |  |  |  | 5.0 | 4.8 | 5.1 | top, guide |  |
| 29 | Bolt's Charged Eyeball (280032) | 0.0 | 4.0 |  |  | 4.0 | 4.0 | 4.0 | conditional |  |
| 32 | Flamebreak Talisman (280071) | 0.0 | 3.0 |  |  | 3.0 | 3.0 | 3.0 | guide |  |
| 34 | Golden Banana (270226) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | conditional |  |
| 35 | Smokey's Lighter (13171) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | guide |  |
| 37 | Second Wind (11819) | 2.1 | 0.3 |  |  | 2.4 | 2.3 | 2.4 | conditional |  |
| 38 | Draconic Infused Emblem (22268) | 0.0 | 2.2 |  |  | 2.2 | 2.2 | 2.2 | conditional |  |
| 41 | Burst of Knowledge (11832) | 0.5 | 0.0 |  |  | 0.5 | 0.6 | 0.4 | guide |  |
| 46 | Ankh of Life (1713) | 0.2 |  |  |  | 0.2 | 0.3 | 0.3 | unvalued: unmodelled use |  |
| 49 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 61 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 89 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 92 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 93 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 101 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 115 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 117 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 121 | Mindtap Talisman (18371) | 0.3 | -22.5 |  |  | -22.1 | -22.1 | -22.2 | guide |  |

## mainhand (60 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackmaw Chopper (278669) | 23.0 |  | -12.7 |  | 10.3 | 33.1 | 7.5 | top, top two-hand |  |
| 2 | Wyr'raendor, the Rotcleaver (278217) | 14.6 | 14.1 |  |  | 28.8 | 28.2 | 28.8 | top, top two-hand, current |  |
| 3 | Abysswalker Greathammer (280206) | 13.6 | 15.7 | -2.7 |  | 26.7 | 26.1 | 26.7 | top, top two-hand, conditional |  |
| 4 | Worldspine Maul (278427) | 29.6 |  | -7.6 |  | 22.0 | 20.8 | 22.3 | top, top two-hand |  |
| 5 | Parallax (278671) | 69.2 |  | -75.7 |  | -6.5 | -10.2 | -5.9 | top, top two-hand |  |
| 6 | Flameslash Crescent (280056) | 27.1 |  | -56.8 |  | -29.7 | -7.0 | -32.5 | top, top two-hand, guide |  |
| 7 | Soulrip Staff (278229) | 70.8 | 0.1 | -78.7 |  | -7.8 | -10.7 | -7.1 | top, top two-hand, conditional |  |
| 8 | The Unstoppable Force (19323) | 29.6 |  | -39.5 |  | -9.8 | -11.0 | -9.4 | top, top two-hand, guide: unmodelled chance on hit |  |
| 9 | Forest Defender's Axe (279260) | 20.6 |  | -30.9 |  | -10.3 | -11.2 | -10.3 | top, top two-hand, guide |  |
| 10 | Sorlandris, Branch of a Thousand Shapes (278477) | 26.3 |  | -37.1 |  | -10.8 | -11.8 | -10.4 | top, top two-hand |  |
| 11 | Gallowsbough (278664) | 57.2 |  | -70.6 |  | -13.4 | -15.7 | -12.8 | top, top two-hand |  |
| 12 | Treant's Bane (18538) | 25.6 | 21.0 | -61.6 |  | -15.0 | -16.0 | -14.5 | top, guide |  |
| 13 | Brain Hacker (1263) | 10.3 | 13.7 | -42.0 |  | -18.0 | -18.5 | -17.8 | top, guide |  |
| 14 | The Blackrock Slicer (13285) | 0.0 | 24.2 | -48.6 |  | -24.4 | -24.4 | -24.4 | top, guide |  |
| 15 | Stormcarver (250617) | 20.7 |  | -45.7 |  | -25.0 | -25.8 | -24.9 | top, guide |  |
| 16 | Taran Icebreaker (2915) | 0.0 | 22.1 | -47.4 |  | -25.3 | -25.3 | -25.3 | top |  |
| 17 | Arcanite Reaper (12784) | 14.5 |  | -40.2 |  | -25.8 | -26.3 | -25.7 | top, guide |  |
| 18 | Pylon Poker (287046) | 15.0 |  | -58.7 |  | -43.7 | -28.4 | -45.7 | top |  |
| 19 | Seeping Willow (12969) | 0.0 | 17.2 | -45.6 |  | -28.4 | -28.4 | -28.4 | top, guide |  |
| 20 | Ironbark Staff (20220) | 64.6 |  | -94.0 |  | -29.5 | -32.1 | -28.8 | top |  |
| 21 | Ancient Verdict (278991) | 10.1 |  | -39.2 |  | -29.1 | -29.5 | -29.1 | top |  |
| 22 | Slavedriver's Cane (13372) | 14.6 |  | -44.3 |  | -29.7 | -30.3 | -29.7 | top |  |
| 26 | Hammer of the Titans (12796) | 7.6 |  | -40.4 |  | -32.8 | -33.1 | -32.8 | unvalued: unmodelled chance on hit |  |
| 28 | Hammer of Thundering Hooves (280018) | 22.4 |  | -56.2 |  | -33.8 | -34.7 | -33.5 | guide |  |
| 35 | Bonecrusher (18420) | 23.4 |  | -66.7 |  | -43.3 | -44.2 | -43.0 | guide |  |
| 64 | Dark Iron Pulverizer (11608) | 0.0 |  | -64.6 |  | -64.6 | -64.6 | -64.6 | unvalued: unmodelled chance on hit |  |
| 78 | Cannibal's Cleaver (286641) | 4.0 |  | -79.6 |  | -75.7 | -75.8 | -75.7 | conditional |  |
| 81 | Spire of the Stoneshaper (12532) | 35.2 |  | -112.5 |  | -77.3 | -78.8 | -77.1 | unvalued: unmodelled use |  |
| 82 | Princess Theradras' Scepter (17766) | 0.0 |  | -77.9 |  | -77.9 | -77.9 | -77.9 | unvalued: unmodelled chance on hit |  |
| 86 | Angerforge's Battle Axe (11816) | 11.1 | 11.8 | -102.9 |  | -80.1 | -80.5 | -80.0 | conditional |  |
| 87 | Ironfoe (11684) | 0.0 | 56.6 | -136.6 |  | -80.0 | -80.0 | -80.0 | top one-hand |  |
| 88 | The Judge's Gavel (12528) | 0.0 |  | -82.6 |  | -82.6 | -82.6 | -82.6 | unvalued: unmodelled chance on hit |  |
| 90 | Deathbringer (17068) | 0.0 | 7.5 | -90.3 |  | -82.7 | -82.7 | -82.7 | top one-hand |  |
| 94 | Enchanted Azsharite Felbane Staff (10698) | 9.3 |  | -95.0 |  | -85.7 | -86.0 | -85.6 | unvalued: unmodelled use |  |
| 99 | Deepscar Knucklebreaker (278555) | 9.3 |  | -99.1 |  | -89.7 | -90.1 | -89.6 | top one-hand, conditional |  |
| 105 | Dreadmire Hatchet (278227) | 6.0 |  | -98.7 |  | -92.6 | -92.9 | -92.6 | top one-hand, conditional |  |
| 106 | Bleakwood Hew (12769) | 5.5 |  | -98.7 |  | -93.1 | -93.3 | -93.1 | unvalued: unmodelled chance on hit |  |
| 112 | Bandalar's Grasp (278209) | 42.6 |  | -157.6 |  | -115.0 | -99.4 | -117.2 | top one-hand, conditional |  |
| 113 | Dark Iron Sunderer (11607) | 0.0 |  | -100.3 |  | -100.3 | -100.3 | -100.3 | unvalued: unmodelled chance on hit |  |
| 117 | Greenhammer (279261) | 5.1 |  | -126.0 |  | -120.9 | -105.3 | -122.9 | top one-hand |  |
| 120 | Stormwraith's Talon (278220) | 15.1 |  | -126.4 |  | -111.2 | -111.9 | -111.0 | top one-hand |  |
| 125 | Axe of the Deep Woods (811) | 0.0 | 13.7 | -128.6 |  | -115.0 | -115.0 | -115.0 | top one-hand |  |
| 128 | Frostbite (19103) | 7.6 |  | -125.9 |  | -118.3 | -118.6 | -118.3 | top one-hand |  |
| 129 | The Tangleclaw (278668) | 47.2 |  | -167.2 |  | -120.0 | -122.0 | -119.8 | top one-hand, conditional |  |
| 131 | Mass of McGowan (13006) | 5.0 |  | -127.3 |  | -122.3 | -122.5 | -122.3 | top one-hand |  |
| 136 | Lightcrest Hammer (276419) | 0.0 | 20.6 | -148.8 |  | -128.2 | -128.2 | -128.2 | conditional |  |
| 138 | Demonfork (12621) | 0.0 |  | -133.1 |  | -133.1 | -133.1 | -133.1 | unvalued: unmodelled chance on hit |  |
| 173 | Beastbreaker (278222) | 4.2 |  | -153.5 |  | -149.3 | -149.4 | -149.3 | conditional |  |
| 174 | Secare'alas, Edge of Shattering Skies (278461) | 2.7 | 2.8 | -177.6 |  | -172.1 | -151.6 | -174.8 | conditional |  |
| 176 | Serenity (12781) | 0.0 |  | -152.1 |  | -152.1 | -152.1 | -152.1 | unvalued: unmodelled chance on hit |  |
| 177 | Eskhandar's Right Claw (18203) | 0.0 | 11.6 | -167.1 | 3.4 | -152.1 | -152.1 | -152.1 | set partner |  |
| 179 | Wraith Scythe (11920) | 0.0 | 8.8 | -161.4 |  | -152.6 | -152.6 | -152.6 | conditional |  |
| 215 | Hedgecutter (18498) | 2.5 | 3.8 | -186.2 |  | -179.9 | -180.0 | -179.9 | conditional |  |
| 228 | Hurd Smasher (13198) | 0.0 |  | -188.7 |  | -188.7 | -188.7 | -188.7 | unvalued: unmodelled chance on hit |  |
| 241 | Fist of the Damned (10804) | 0.0 |  | -195.7 |  | -195.7 | -195.7 | -195.7 | unvalued: unmodelled chance on hit |  |
| 250 | Fist of Stone (17733) | 0.1 |  | -200.0 |  | -199.9 | -199.9 | -199.9 | unvalued: unmodelled chance on hit |  |
| 251 | Fist of Stone (17943) | 0.0 |  | -199.9 |  | -199.9 | -199.9 | -199.9 | unvalued: unmodelled chance on hit |  |
| 273 | Pip's Skinner (12709) | 4.7 |  | -218.1 |  | -213.5 | -213.6 | -213.4 | conditional |  |
| 283 | Enchanted Azsharite Felbane Dagger (10697) | 4.2 |  | -224.1 |  | -219.9 | -220.1 | -219.9 | unvalued: unmodelled use |  |
| 296 | Julie's Dagger (6660) | 0.0 |  | -228.9 |  | -228.9 | -228.9 | -228.9 | unvalued: unmodelled chance on hit |  |

## offhand (30 of 2051 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crystalline Rampart (278658) | 15.6 |  |  |  | 15.6 | 30.8 | 13.7 | top, top shield |  |
| 2 | Observer's Shield (18485) | 9.4 |  |  |  | 9.4 | 24.9 | 7.4 | top, top shield |  |
| 3 | Scepter of Interminable Focus (22329) | 15.6 |  |  |  | 15.6 | 23.0 | 14.9 | top, top held |  |
| 4 | Cloud Stone (17737) | 5.8 |  |  |  | 5.8 | 18.3 | 4.2 | top, top held |  |
| 5 | Skull of Burning Shadows (13524) | 2.1 |  |  |  | 2.1 | 17.8 | 0.0 | top, top held |  |
| 6 | Ancient Cornerstone Grimoire (17067) | 16.1 |  |  |  | 16.1 | 15.5 | 16.2 | top, top held, unvalued: unmodelled use |  |
| 7 | Obsidian Bauble (18316) | 16.0 |  |  |  | 16.0 | 15.4 | 16.2 | top, top held |  |
| 8 | Evergreen Shield (279262) | 13.6 |  |  |  | 13.6 | 13.0 | 13.8 | top, top shield |  |
| 9 | Rhombeard Protector (13205) | 12.4 |  |  |  | 12.4 | 11.9 | 12.5 | top, top shield |  |
| 10 | Vial of Vile Liquid (284228) | 11.9 |  |  |  | 11.9 | 11.5 | 12.1 | top, top held |  |
| 11 | Therazane's Touch (19315) | 11.9 |  |  |  | 11.9 | 11.4 | 12.0 | top, top held |  |
| 12 | Despair's End (278405) | 11.3 |  |  |  | 11.3 | 10.9 | 11.4 | top, top held |  |
| 13 | Triumphant Shield of the Gorilla (15687, suffix 954) | 11.3 |  |  |  | 11.3 | 10.9 | 11.4 | top, top shield |  |
| 14 | High Councillor's Scepter of the Gorilla (15941, suffix 954) | 11.3 |  |  |  | 11.3 | 10.9 | 11.4 | top, top held |  |
| 15 | Master's Rod of the Gorilla (15942, suffix 954) | 11.3 |  |  |  | 11.3 | 10.9 | 11.4 | top, top held |  |
| 16 | Eternal Rod of the Gorilla (15989, suffix 954) | 11.3 |  |  |  | 11.3 | 10.9 | 11.4 | top, top held |  |
| 17 | Tome of Knowledge (13385) | 11.2 |  |  |  | 11.2 | 10.8 | 11.3 | top, top held |  |
| 18 | Tome of the Lost (22253) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | top |  |
| 19 | Mercurial Guard of the Gorilla (10158, suffix 952) | 10.8 |  |  |  | 10.8 | 10.4 | 10.9 | top, top shield |  |
| 20 | Masterwork Shield of the Gorilla (10271, suffix 952) | 10.8 |  |  |  | 10.8 | 10.4 | 10.9 | top, top shield |  |
| 21 | Hyperion Shield of the Gorilla (10367, suffix 952) | 10.8 |  |  |  | 10.8 | 10.4 | 10.9 | top, top shield |  |
| 22 | Exalted Shield of the Gorilla (14982, suffix 952) | 10.8 |  |  |  | 10.8 | 10.4 | 10.9 | top, top shield |  |
| 23 | Demon Guard of the Gorilla (10366, suffix 951) | 10.2 |  |  |  | 10.2 | 9.9 | 10.3 | top shield |  |
| 26 | Heroic Guard of the Gorilla (15887, suffix 951) | 10.2 |  |  |  | 10.2 | 9.9 | 10.3 | top shield |  |
| 29 | Astral Orb of the Gorilla (15987, suffix 951) | 10.2 |  |  |  | 10.2 | 9.9 | 10.3 | top |  |
| 58 | Book of the Dead (13353) | 8.6 |  |  |  | 8.6 | 8.4 | 8.8 | unvalued: unmodelled use |  |
| 73 | Draconian Aegis of the Legion (22336) | 7.4 |  |  |  | 7.4 | 7.1 | 7.4 | conditional |  |
| 113 | Testament of Hope (13315) | 2.6 |  |  |  | 2.6 | 2.5 | 2.6 | unvalued: unmodelled use |  |
| 148 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 159 | Lapidis Tankard of Tidesippe (4696) | -2.7 |  |  |  | -2.7 | -2.5 | -2.8 | unvalued: unmodelled use |  |

## ranged (9 of 9 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Totem of the Maelstrom (272432) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top, guide |  |
| 2 | Totem of Rage (22395) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top, current |  |
| 3 | Burning Totem (272433) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | top, guide |  |
| 4 | Totem of Elders (278963) | 0.0 | 2.2 |  |  | 2.2 | 2.2 | 2.2 | top, conditional |  |
| 5 | Totem of Tides (22345) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Totem of Sustaining (23200) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Tidal Totem (272431) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Totem of The Undergrove (278440) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, conditional |  |
| 9 | Totem of Urgency (279249) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


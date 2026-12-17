# Shortlist: balance

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `f75855eb34d6380b6ac0`, in 0s. Each slot keeps the top 25 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 8.0% (below 16% spell hit).

Final set: spell hit 16.4% (above 16% spell hit).

Weights per point (the six largest):

- current: Hit 8.0888, Crit 6.9408, SpellHaste 1.9050, SpellPenetration 1.4222, SpellPower 0.7764, SpellDamage 0.7764
- below 16% spell hit: Hit 9.1077, Crit 7.3762, SpellHaste 2.6469, SpellPenetration 1.5155, SpellPower 0.8146, SpellDamage 0.8146
- above 16% spell hit: Crit 7.3757, SpellHaste 2.2784, SpellPenetration 1.5709, SpellPower 0.8456, SpellDamage 0.8456, ArcanePower 0.5585

## head (43 of 1246 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 45.8 |  |  |  | 45.8 | 49.3 | 34.1 | top | yes |
| 2 | Crown of the Hollow Queen (278615) | 37.2 |  |  |  | 37.2 | 39.7 | 31.6 | top |  |
| 3 | Spellweaver's Turban (22267) | 33.7 |  |  |  | 33.7 | 36.0 | 27.9 | top, guide |  |
| 4 | Feralheart Cowl (226773) | 29.4 |  |  | 3.0 | 32.4 | 34.0 | 34.8 | top, current |  |
| 5 | Tempestwing Circlet (278280) | 29.5 |  |  |  | 29.5 | 31.1 | 31.7 | top |  |
| 6 | Circlet of Preserved Moments (278940) | 25.8 |  |  |  | 25.8 | 27.1 | 28.0 | top |  |
| 7 | Master's Hat of Magic (10250, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top, guide |  |
| 8 | Adventurer's Bandana of Magic (10261, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 9 | Eternal Crown of Magic (14332, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 10 | Supreme Crown of Magic (15439, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 11 | High Councillor's Circlet of Magic (10139, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 12 | Mighty Helmet of Magic (10150, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 13 | Nightshade Helmet of Magic (10226, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 14 | Celestial Crown of Magic (14312, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 15 | Resplendent Circlet of Magic (14322, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 16 | Grand Crown of Magic (15193, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 17 | Crimson Felt Hat (18727) | 24.6 |  |  |  | 24.6 | 25.8 | 26.7 | top, guide |  |
| 18 | Hood of Twisted Renewal (278247) | 24.5 |  |  |  | 24.5 | 25.9 | 26.1 | top |  |
| 19 | Mask of the Unforgiven (13404) | 23.1 |  |  |  | 23.1 | 25.6 | 7.4 | top, guide |  |
| 20 | Elegant Circlet of Magic (10219, suffix 990537) | 23.3 |  |  |  | 23.3 | 24.4 | 25.4 | top |  |
| 21 | Bonecaster's Crown of Magic (14307, suffix 990537) | 23.3 |  |  |  | 23.3 | 24.4 | 25.4 | top |  |
| 22 | Peerless Headband of Magic (15430, suffix 990537) | 23.3 |  |  |  | 23.3 | 24.4 | 25.4 | top |  |
| 23 | Councillor's Circlet of Magic (10097, suffix 990527) | 22.5 |  |  |  | 22.5 | 23.6 | 24.5 | top |  |
| 24 | Wanderer's Hat of Magic (10111, suffix 990527) | 22.5 |  |  |  | 22.5 | 23.6 | 24.5 | top |  |
| 25 | Praetorian Coif of Magic (15185, suffix 990527) | 22.5 |  |  |  | 22.5 | 23.6 | 24.5 | top |  |
| 28 | Arachnidian Circlet of Magic (14293, suffix 990298) | 21.7 |  |  |  | 21.7 | 22.8 | 23.7 | top |  |
| 30 | Living Crown (252561) | 21.7 |  |  |  | 21.7 | 22.8 | 23.5 | guide |  |
| 37 | Feralheart Headdress (226786) | 17.7 |  |  | 3.0 | 20.6 | 21.6 | 21.9 | set partner |  |
| 38 | Soothsayer's Headdress (17740) | 19.8 |  |  |  | 19.8 | 20.8 | 21.5 | guide |  |
| 39 | Helm of the New Moon (22407) | 19.7 |  |  |  | 19.7 | 20.6 | 21.3 | guide |  |
| 43 | Ragnar's Favorite Hat (270123) | 19.6 |  |  |  | 19.6 | 20.8 | 16.9 | guide |  |
| 46 | Dreadmist Mask (16698) | 13.8 |  |  | 4.7 | 18.5 | 19.2 | 19.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | The Postmaster's Band (13390) | 14.8 |  |  | 2.3 | 17.2 | 17.9 | 18.4 | set partner |  |
| 49 | Magister's Crown (16686) | 12.4 |  |  | 4.7 | 17.0 | 17.6 | 18.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Devout Crown (16693) | 8.5 |  |  | 4.7 | 13.2 | 13.6 | 13.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Feralheart Cap (226792) | 8.7 |  |  | 3.0 | 11.7 | 12.2 | 12.2 | set partner |  |
| 71 | Wildheart Cowl (16720) | 6.4 |  |  | 4.7 | 11.1 | 11.4 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Stormrage Cover (16900) | 4.0 |  |  |  | 4.0 | 4.2 | 4.1 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Feralheart Faceguard (226801) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 109 | Shadowcraft Cap (16707) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 114 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 117 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 127 | Defias Enforcer's Mask (287019) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (34 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 30.6 |  |  |  | 30.6 | 32.8 | 23.6 | top | yes |
| 2 | Shockseed Amulet (278546) | 22.9 |  |  |  | 22.9 | 24.1 | 24.8 | top |  |
| 3 | Orb of the Darkmoon (19426) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top, current |  |
| 4 | Nacreous Shell Necklace (22403) | 16.1 |  |  |  | 16.1 | 17.5 | 8.7 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 15.0 |  |  |  | 15.0 | 16.5 | 7.4 | top |  |
| 6 | Hunter's Trophy (278980) | 12.9 |  |  |  | 12.9 | 14.6 | 0.0 | top |  |
| 7 | Whisperchain Amulet (278453) | 13.2 |  |  |  | 13.2 | 13.9 | 14.1 | top |  |
| 8 | Skywarden Pendant (278298) | 11.6 |  |  |  | 11.6 | 12.8 | 3.7 | top |  |
| 9 | Star of Mystaria (12103) | 11.4 |  |  |  | 11.4 | 12.8 | 0.9 | top, guide |  |
| 10 | Beads of Ogre Mojo (22149) | 11.6 |  |  |  | 11.6 | 12.2 | 12.6 | top |  |
| 11 | Emberfury Talisman (12929) | 11.6 |  |  |  | 11.6 | 12.3 | 12.4 | top, guide |  |
| 12 | Umbrinoth's Heart (278913) | 11.4 |  |  |  | 11.4 | 11.9 | 12.3 | top |  |
| 13 | Horn of Ve'han (275736) | 10.5 |  |  |  | 10.5 | 11.8 | 0.0 | top |  |
| 14 | Lady Maye's Pendant (14558) | 11.0 |  |  |  | 11.0 | 11.5 | 11.8 | top, guide |  |
| 15 | Illegible Dogtags (274384) | 10.6 |  |  |  | 10.6 | 11.1 | 11.5 | top |  |
| 16 | Archlight Talisman (15856) | 10.6 |  |  |  | 10.6 | 11.1 | 11.5 | top |  |
| 17 | Locket of Forbidden Love (279498) | 10.4 |  |  |  | 10.4 | 11.1 | 11.1 | top |  |
| 18 | Demon Worshipper's Necklace (287035) | 10.2 |  |  |  | 10.2 | 10.7 | 11.0 | top |  |
| 19 | Museum Keeper's Chain (281636) | 9.8 |  |  |  | 9.8 | 10.3 | 10.6 | top |  |
| 20 | Frost's Whisper Pendant (281281) | 9.3 |  |  |  | 9.3 | 9.8 | 10.1 | top |  |
| 21 | Tempest Talisman (18317) | 9.3 |  |  |  | 9.3 | 9.8 | 9.9 | top |  |
| 22 | Eskhandar's Collar (18205) | 6.9 |  |  | 2.4 | 9.4 | 9.8 | 9.8 | top |  |
| 23 | Animated Chain Necklace (18723) | 8.5 |  |  |  | 8.5 | 9.0 | 9.3 | top |  |
| 24 | Beads of Ogre Might (22150) | 8.1 |  |  |  | 8.1 | 9.1 | 0.0 | top |  |
| 25 | Pendant of Celerity (22340) | 8.1 |  |  |  | 8.1 | 9.1 | 0.0 | top |  |
| 27 | Everstaring Abomination Eye (284097) | 8.1 |  |  |  | 8.1 | 9.1 | 0.0 | top |  |
| 28 | Seed of Unreason (278271) | 8.1 |  |  |  | 8.1 | 8.6 | 8.6 | top |  |
| 29 | Braided Seer Stones (282019) | 7.8 |  |  |  | 7.8 | 8.1 | 8.5 | top |  |
| 30 | Feardred's Cleansed Amulet (259892) | 7.0 |  |  |  | 7.0 | 7.3 | 7.6 | top |  |
| 31 | Jeweled Amulet of Cainwyn (1443) | 7.0 |  |  |  | 7.0 | 7.3 | 7.5 | top |  |
| 32 | High Order Pendant (281286) | 6.8 |  |  |  | 6.8 | 7.2 | 7.4 | top |  |
| 33 | Mark of Fordring (15411) | 6.9 |  |  |  | 6.9 | 7.4 | 7.4 | top |  |
| 73 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Lady Alizabeth's Pendant (13002) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## shoulder (46 of 1110 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 39.3 |  |  |  | 39.3 | 42.2 | 29.4 | top | yes |
| 2 | Auroral Epaulets (278607) | 38.4 |  |  |  | 38.4 | 41.6 | 23.3 | top, guide |  |
| 3 | Dreamless Sky Epaulets (278441) | 30.1 |  |  |  | 30.1 | 32.4 | 20.3 | top |  |
| 4 | Mantle of Malignant Ascension (279482) | 29.9 |  |  |  | 29.9 | 31.5 | 32.3 | top |  |
| 5 | Feralheart Spaulders (226778) | 24.4 |  |  | 3.0 | 27.4 | 29.2 | 20.7 | top, current |  |
| 6 | Grovekeeper Shoulderpads (280999) | 21.8 |  |  |  | 21.8 | 23.0 | 23.8 | top, guide: set not in the sim |  |
| 7 | Mantle of the Timbermaw (19050) | 21.8 |  |  |  | 21.8 | 23.0 | 23.5 | top, guide |  |
| 8 | Ironfeather Shoulders (15067) | 14.2 |  |  | 7.8 | 22.0 | 22.7 | 23.1 | top, guide |  |
| 9 | Master's Mantle of Magic (10253, suffix 990447) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top |  |
| 10 | Adventurer's Shoulders of Magic (10263, suffix 990447) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top |  |
| 11 | Eternal Spaulders of Magic (14335, suffix 990447) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top |  |
| 12 | Supreme Shoulders of Magic (15441, suffix 990447) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top |  |
| 13 | Argent Shoulders (19059) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top, guide |  |
| 14 | Grovekeeper Shoulderpads (273886) | 19.2 |  |  |  | 19.2 | 20.3 | 21.0 | top, guide: set not in the sim |  |
| 15 | High Councillor's Mantle of Magic (10142, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 16 | Mighty Spaulders of Magic (10153, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 17 | Elegant Mantle of Magic (10210, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 18 | Nightshade Spaulders of Magic (10228, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 19 | Resplendent Epaulets of Magic (14325, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 20 | Spritewing Mantle (278263) | 18.0 |  |  |  | 18.0 | 19.0 | 19.3 | top |  |
| 21 | Burial Shawl (18681) | 17.6 |  |  |  | 17.6 | 18.4 | 19.0 | top, guide |  |
| 22 | Celestial Pauldrons of Magic (14316, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 23 | Peerless Shoulders of Magic (15432, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 24 | Grand Shoulders of Magic (15693, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 29 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 38 | Dreadmist Mantle (16701) | 10.5 |  |  | 4.7 | 15.1 | 15.6 | 16.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Halycon's Muzzle (13961) | 14.1 |  |  |  | 14.1 | 14.8 | 15.2 | guide |  |
| 42 | Highlander's Epaulets (20061) | 11.5 |  |  | 2.4 | 13.9 | 14.5 | 14.8 | set partner |  |
| 43 | Magister's Mantle (16689) | 9.0 |  |  | 4.7 | 13.7 | 14.1 | 14.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Theramore Shoulders (271954) | 12.8 |  |  |  | 12.8 | 13.4 | 13.8 | guide |  |
| 48 | Truestrike Shoulders (12927) | 12.1 |  |  |  | 12.1 | 13.7 | 0.0 | guide |  |
| 54 | Wildheart Spaulders (16718) | 7.7 |  |  | 4.7 | 12.4 | 12.8 | 13.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Devout Mantle (16695) | 5.8 |  |  | 4.7 | 10.5 | 10.7 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Feralheart Mantle (226785) | 7.1 |  |  | 3.0 | 10.1 | 10.4 | 10.6 | set partner |  |
| 64 | Grovekeeper Pauldrons (280976) | 9.6 |  |  |  | 9.6 | 10.0 | 10.3 | unvalued: set not in the sim |  |
| 71 | Grovekeeper Pauldrons (273894) | 7.8 |  |  |  | 7.8 | 8.1 | 8.4 | unvalued: set not in the sim |  |
| 73 | Feralheart Epaulets (226790) | 4.9 |  |  | 3.0 | 7.9 | 8.2 | 8.1 | set partner |  |
| 76 | Stormshroud Shoulders (15058) | 6.9 |  |  |  | 6.9 | 7.4 | 7.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 82 | Defias Enforcer's Shoulderpads (276741) | 3.5 |  |  |  | 3.5 | 3.7 | 3.7 | unvalued: set not in the sim |  |
| 83 | Feralheart Pauldrons (226798) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 91 | Grovekeeper Mantle (280993) | 1.8 |  |  |  | 1.8 | 1.9 | 1.9 | unvalued: set not in the sim |  |
| 92 | Shadowcraft Spaulders (16708) | 1.6 |  |  |  | 1.6 | 1.8 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Grovekeeper Mantle (273890) | 1.5 |  |  |  | 1.5 | 1.6 | 1.6 | unvalued: set not in the sim |  |
| 119 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 123 | Grovekeeper Spaulders (273898) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 125 | Grovekeeper Spaulders (280987) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (31 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 27.6 |  |  |  | 27.6 | 29.7 | 21.4 | top | yes |
| 2 | Astral Veil (278539) | 24.9 |  |  |  | 24.9 | 26.8 | 17.4 | top |  |
| 3 | Arcanoweave Cloak (272411) | 21.5 |  |  |  | 21.5 | 23.2 | 14.6 | top, current |  |
| 4 | Sapphiron Drape (17078) | 18.9 |  |  |  | 18.9 | 19.8 | 20.4 | top |  |
| 5 | Eskhandar's Pelt (18204) | 15.0 |  |  | 2.4 | 17.5 | 18.9 | 9.8 | top |  |
| 6 | Master's Cloak of Magic (10249, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top, guide |  |
| 7 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 8 | Masterwork Cape of Magic (10267, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 9 | Supreme Cape of Magic (15437, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 10 | High Councillor's Cloak of Magic (10138, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 11 | Mighty Cloak of Magic (10148, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 12 | Mercurial Cloak of Magic (10159, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 13 | Elegant Cloak of Magic (10212, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 14 | Nightshade Cloak of Magic (10224, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 15 | Eternal Cloak of Magic (14331, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 16 | Magnificent Cloak of Magic (15671, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 17 | Triumphant Cloak of Magic (15681, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 18 | Hide of the Wild (18510) | 12.1 |  |  |  | 12.1 | 12.7 | 13.2 | top, guide |  |
| 19 | Cloak of Wild Majesty (280205) | 11.9 |  |  |  | 11.9 | 13.1 | 13.1 | top |  |
| 20 | Councillor's Cloak of Magic (10098, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 22 | Ornate Cloak of Magic (10120, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 23 | Engraved Cape of Magic (10231, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 24 | Celestial Cape of Magic (14313, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 26 | Grand Cloak of Magic (15190, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 28 | Impenetrable Cloak of Magic (15661, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 29 | Amplifying Cloak (18350) | 11.7 |  |  |  | 11.7 | 12.2 | 12.7 | top, guide |  |
| 30 | Cloak of Earth and Sky (279270) | 11.7 |  |  |  | 11.7 | 12.2 | 12.7 | top, guide |  |
| 31 | Spritecaster Cape (11623) | 11.6 |  |  |  | 11.6 | 12.2 | 12.6 | guide |  |
| 41 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 10.4 |  |  |  | 10.4 | 11.1 | 11.7 | guide |  |
| 42 | Shroud of the Exile (15421) | 10.6 |  |  |  | 10.6 | 11.1 | 11.5 | guide |  |
| 53 | Cloak of the Cosmos (18389) | 7.2 |  |  |  | 7.2 | 7.6 | 7.8 | guide |  |

## chest (46 of 1836 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 41.0 |  |  |  | 41.0 | 44.3 | 27.0 | top |  |
| 2 | Starshaper Vestments (278307) | 37.6 |  |  |  | 37.6 | 39.5 | 40.6 | top | yes |
| 3 | Feralheart Vest (226776) | 31.0 |  |  | 3.0 | 34.0 | 35.7 | 36.8 | top, current |  |
| 4 | Vest of Unshackled Beasts (278541) | 33.3 |  |  |  | 33.3 | 35.1 | 36.3 | top |  |
| 5 | Darlissa's Embrace (278964) | 31.8 |  |  |  | 31.8 | 33.5 | 34.8 | top |  |
| 6 | Robes of Dark Summons (280057) | 30.9 |  |  |  | 30.9 | 33.5 | 17.8 | top, guide |  |
| 7 | Alanna's Embrace (13314) | 27.5 |  |  |  | 27.5 | 29.0 | 30.0 | top, guide |  |
| 8 | Grovekeeper Vest (281000) | 27.7 |  |  |  | 27.7 | 29.9 | 18.6 | top, guide: set not in the sim |  |
| 9 | Master's Vest of Magic (10246, suffix 990589) | 26.4 |  |  |  | 26.4 | 27.7 | 28.7 | top, guide |  |
| 10 | Master's Robe of Magic (10254, suffix 990589) | 26.4 |  |  |  | 26.4 | 27.7 | 28.7 | top |  |
| 11 | Adventurer's Tunic of Magic (10264, suffix 990589) | 26.4 |  |  |  | 26.4 | 27.7 | 28.7 | top |  |
| 12 | Eternal Chestguard of Magic (14328, suffix 990589) | 26.4 |  |  |  | 26.4 | 27.7 | 28.7 | top |  |
| 13 | Eternal Wraps of Magic (14336, suffix 990589) | 26.4 |  |  |  | 26.4 | 27.7 | 28.7 | top |  |
| 14 | Supreme Breastplate of Magic (15442, suffix 990589) | 26.4 |  |  |  | 26.4 | 27.7 | 28.7 | top |  |
| 15 | High Councillor's Tunic of Magic (10135, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 16 | High Councillor's Robe of Magic (10143, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 17 | Mighty Tunic of Magic (10151, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 18 | Nightshade Tunic of Magic (10220, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 19 | Resplendent Tunic of Magic (14318, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 20 | Resplendent Robes of Magic (14326, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 21 | Ironfeather Breastplate (15066) | 17.9 |  |  | 7.8 | 25.6 | 26.5 | 27.1 | top, guide |  |
| 22 | Elegant Robes of Magic (10215, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 23 | Elegant Tunic of Magic (10218, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 24 | Celestial Tunic of Magic (14308, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 25 | Celestial Silk Robes of Magic (14317, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 26 | Grand Breastplate of Magic (15195, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 27 | Peerless Armor of Magic (15433, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 33 | Robe of Everlasting Night (18385) | 22.6 |  |  |  | 22.6 | 23.7 | 24.6 | guide |  |
| 46 | Fernpulse Jerkin (15786) | 21.2 |  |  |  | 21.2 | 22.3 | 23.1 | guide |  |
| 50 | Chestplate of Tranquility (18373) | 20.4 |  |  |  | 20.4 | 21.4 | 22.1 | guide |  |
| 57 | Tunic of the Crescent Moon (22409) | 20.1 |  |  |  | 20.1 | 21.2 | 21.7 | guide |  |
| 61 | The Postmaster's Tunic (13388) | 16.5 |  |  | 2.3 | 18.9 | 19.7 | 20.2 | set partner |  |
| 65 | Magister's Robes (16688) | 12.9 |  |  | 4.7 | 17.6 | 18.2 | 18.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 80 | Feralheart Embrace (226783) | 11.4 |  |  | 3.0 | 14.4 | 14.9 | 15.3 | set partner |  |
| 83 | Stormshroud Armor (15056) | 13.9 |  |  |  | 13.9 | 14.8 | 14.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 85 | Devout Robe (16690) | 8.5 |  |  | 4.7 | 13.2 | 13.6 | 13.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Grovekeeper Chestguard (280974) | 12.1 |  |  |  | 12.1 | 12.7 | 13.1 | unvalued: set not in the sim |  |
| 89 | Dreadmist Robe (16700) | 7.0 |  |  | 4.7 | 11.6 | 12.0 | 12.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Feralheart Tunic (226795) | 8.5 |  |  | 3.0 | 11.5 | 12.0 | 12.0 | set partner |  |
| 98 | Wildheart Vest (16706) | 5.7 |  |  | 4.7 | 10.3 | 10.6 | 10.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Shadowcraft Tunic (16721) | 6.5 |  |  |  | 6.5 | 7.3 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Feralheart Armor (226804) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 123 | Grovekeeper Leathers (280994) | 1.9 |  |  |  | 1.9 | 2.0 | 2.0 | unvalued: set not in the sim |  |
| 164 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 169 | Grovekeeper Armor (280988) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 172 | Defias Enforcer's Chest (287020) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (45 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 19.7 |  |  |  | 19.7 | 21.3 | 12.7 | top |  |
| 2 | Dreamsap Wristguards (278542) | 18.7 |  |  |  | 18.7 | 20.2 | 11.5 | top |  |
| 3 | Dryad's Wrist Bindings (19595) | 18.1 |  |  |  | 18.1 | 19.0 | 19.7 | top, current | yes |
| 4 | Dryad's Wrist Bindings (19596) | 16.3 |  |  |  | 16.3 | 17.1 | 17.7 | top |  |
| 5 | Bracers of the Unmade King (280208) | 15.8 |  |  |  | 15.8 | 16.6 | 17.2 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 7 | Mighty Armsplints of Magic (10147, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top, guide |  |
| 8 | Master's Bracers of Magic (10248, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top, guide |  |
| 9 | Adventurer's Bracers of Magic (10256, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 10 | Eternal Bindings of Magic (14330, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 11 | Supreme Bracers of Magic (15436, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 12 | Nightwarden Bindings (278977) | 12.1 |  |  |  | 12.1 | 13.7 | 0.0 | top |  |
| 13 | Elegant Bracers of Magic (10213, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 14 | Nightshade Armguards of Magic (10223, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 15 | Resplendent Bracelets of Magic (14320, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 16 | Grand Armguards of Magic (15188, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 17 | Councillor's Cuffs of Magic (10096, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 18 | Wanderer's Bracers of Magic (10107, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 19 | Mystical Bracers of Magic (10173, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 20 | Cinderhide Armsplints of Magic (11764, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 21 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 22 | Celestial Bindings of Magic (14311, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 23 | Peerless Bracers of Magic (15425, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 24 | Duskwoven Bracers of Magic (10059, suffix 990205) | 10.9 |  |  |  | 10.9 | 11.4 | 11.8 | top |  |
| 26 | Arachnidian Bracelets of Magic (14291, suffix 990205) | 10.9 |  |  |  | 10.9 | 11.4 | 11.8 | top |  |
| 27 | Praetorian Wristbands of Magic (15182, suffix 990205) | 10.9 |  |  |  | 10.9 | 11.4 | 11.8 | top |  |
| 28 | Jadefire Bracelets of Magic (15387, suffix 990205) | 10.9 |  |  |  | 10.9 | 11.4 | 11.8 | top |  |
| 29 | Shackles of Lost Sisters (278505) | 10.9 |  |  |  | 10.9 | 11.4 | 11.8 | top |  |
| 30 | Darkwater Bracers of Arcane Wrath (10800, suffix 1813) | 10.4 |  |  |  | 10.4 | 11.1 | 11.7 | guide |  |
| 32 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 10.4 |  |  |  | 10.4 | 11.1 | 11.7 | guide |  |
| 33 | Sublime Wristguards (18497) | 10.6 |  |  |  | 10.6 | 11.1 | 11.5 | guide |  |
| 34 | Feralheart Wraps (226775) | 7.6 |  |  | 3.0 | 10.6 | 11.0 | 11.2 | guide |  |
| 36 | Runecloth Cuffs (254123) | 9.8 |  |  |  | 9.8 | 10.3 | 10.6 | guide |  |
| 37 | Dreadmist Bracers (16703) | 5.3 |  |  | 4.7 | 9.9 | 10.2 | 10.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Runic Leather Bracers (15092) | 9.0 |  |  |  | 9.0 | 9.5 | 9.8 | guide |  |
| 40 | Magister's Bindings (16683) | 4.5 |  |  | 4.7 | 9.2 | 9.4 | 9.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Feralheart Bindings (226782) | 5.8 |  |  | 3.0 | 8.8 | 9.1 | 9.3 | set partner |  |
| 43 | Wildheart Bracers (16714) | 4.2 |  |  | 4.7 | 8.9 | 9.1 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Devout Bracers (16697) | 4.1 |  |  | 4.7 | 8.8 | 9.0 | 9.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Blackmist Armguards (12966) | 8.1 |  |  |  | 8.1 | 9.1 | 0.0 | guide |  |
| 58 | Sacred Bangle (260183) | 6.2 |  |  |  | 6.2 | 6.5 | 6.8 | guide |  |
| 66 | Feralheart Bands (226788) | 1.1 |  |  | 3.0 | 4.1 | 4.2 | 4.2 | set partner |  |
| 67 | Feralheart Wristguards (226796) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 87 | Shadowcraft Bracers (16710) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Malefic Bracers (18700) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## hands (45 of 1170 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 33.6 |  |  |  | 33.6 | 37.0 | 20.0 | top |  |
| 2 | Gloves of Distant Self (278971) | 31.9 |  |  |  | 31.9 | 33.6 | 34.3 | top | yes |
| 3 | Grips of Influence (278552) | 27.1 |  |  |  | 27.1 | 28.7 | 29.7 | top |  |
| 4 | Gloves of Unbound Thought (279485) | 23.5 |  |  |  | 23.5 | 24.7 | 25.3 | top |  |
| 5 | Sandworm Skin Gloves (20716) | 21.6 |  |  |  | 21.6 | 22.7 | 23.5 | top |  |
| 6 | Grovekeeper Grips (281003) | 19.9 |  |  |  | 19.9 | 20.9 | 21.6 | top, guide: set not in the sim |  |
| 7 | Master's Gloves of Magic (10251, suffix 990447) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top, guide |  |
| 8 | Adventurer's Gloves of Magic (10260, suffix 990447) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top |  |
| 9 | Eternal Gloves of Magic (14333, suffix 990447) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top |  |
| 10 | Supreme Gloves of Magic (15438, suffix 990447) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top, guide |  |
| 11 | Feralheart Hands (226777) | 16.4 |  |  | 3.0 | 19.4 | 20.2 | 20.8 | top, current |  |
| 12 | Hands of Power (13253) | 19.0 |  |  |  | 19.0 | 19.9 | 20.7 | top, guide |  |
| 13 | High Councillor's Gloves of Magic (10140, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 14 | Mighty Gauntlets of Magic (10149, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 15 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 16 | Grand Gauntlets of Magic (15192, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 17 | Grovekeeper Grips (273885) | 17.3 |  |  |  | 17.3 | 18.2 | 18.8 | top, guide: set not in the sim |  |
| 18 | Elegant Gloves of Magic (10214, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 19 | Nightshade Gloves of Magic (10225, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 20 | Celestial Handwraps of Magic (14314, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 21 | Peerless Gloves of Magic (15429, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 22 | Earth Warder's Gloves (21318) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 23 | Compound Gloves (287018) | 16.6 |  |  |  | 16.6 | 18.1 | 9.3 | top, guide |  |
| 24 | Councillor's Gloves of Magic (10099, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 25 | Wanderer's Gloves of Magic (10110, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 26 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 27 | Gloves of Flourishing Grace (278407) | 16.5 |  |  |  | 16.5 | 17.4 | 17.7 | top |  |
| 29 | Slaghide Gauntlets of Arcane Wrath (13258, suffix 1820) | 15.4 |  |  |  | 15.4 | 16.5 | 17.3 | guide |  |
| 34 | Stormshroud Gloves (21278) | 15.0 |  |  |  | 15.0 | 16.5 | 7.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 41 | Grovekeeper Handguards (280965) | 14.4 |  |  |  | 14.4 | 15.2 | 15.4 | unvalued: set not in the sim |  |
| 42 | Withering Grips (280064) | 14.0 |  |  |  | 14.0 | 14.6 | 15.1 | guide |  |
| 45 | Dreadmist Wraps (16705) | 9.2 |  |  | 4.7 | 13.9 | 15.0 | 5.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Grovekeeper Handguards (273893) | 12.5 |  |  |  | 12.5 | 13.2 | 13.3 | unvalued: set not in the sim |  |
| 50 | Magister's Gloves (16684) | 7.2 |  |  | 4.7 | 11.9 | 12.2 | 12.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Ogreseer Fists (11665) | 11.4 |  |  |  | 11.4 | 11.9 | 12.3 | guide |  |
| 57 | Feralheart Gauntlets (226784) | 7.6 |  |  | 3.0 | 10.6 | 11.0 | 11.2 | set partner |  |
| 61 | Devout Gloves (16692) | 5.2 |  |  | 4.7 | 9.8 | 10.1 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Wildheart Gloves (16717) | 4.3 |  |  | 4.7 | 8.9 | 9.1 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Feralheart Fists (226793) | 1.3 |  |  | 3.0 | 4.3 | 4.3 | 4.3 | set partner |  |
| 88 | Feralheart Grips (226802) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 91 | Grovekeeper Mitts (280997) | 1.7 |  |  |  | 1.7 | 1.7 | 1.7 | unvalued: set not in the sim |  |
| 98 | Grovekeeper Mitts (273889) | 1.4 |  |  |  | 1.4 | 1.5 | 1.5 | unvalued: set not in the sim |  |
| 113 | Shadowcraft Gloves (16712) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 133 | Grovekeeper Gauntlets (273897) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 137 | Grovekeeper Gauntlets (280991) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## waist (40 of 966 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildkeeper's Cord (278204) | 26.0 |  |  |  | 26.0 | 28.2 | 15.0 | top, guide | yes |
| 2 | Belt of the Archmage (18405) | 24.5 |  |  |  | 24.5 | 25.8 | 26.4 | top, guide |  |
| 3 | Cincture of Possession (278428) | 20.8 |  |  |  | 20.8 | 21.9 | 22.7 | top |  |
| 4 | Highlander's Cloth Girdle (20047) | 18.6 |  |  | 2.4 | 21.0 | 22.0 | 22.4 | top |  |
| 5 | Webwoven Sash (278659) | 20.2 |  |  |  | 20.2 | 21.8 | 13.1 | top |  |
| 6 | Feralheart Sash (226772) | 17.3 |  |  | 3.0 | 20.3 | 21.2 | 21.5 | top, current |  |
| 7 | Ban'thok Sash (11662) | 18.7 |  |  |  | 18.7 | 20.2 | 11.5 | top, guide |  |
| 8 | High Councillor's Sash of Magic (10144, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 9 | Master's Belt of Magic (10255, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top, guide |  |
| 10 | Adventurer's Belt of Magic (10259, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 11 | Eternal Cord of Magic (14337, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 12 | Supreme Sash of Magic (15434, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 13 | Belt of Restorative Gales (278272) | 17.5 |  |  |  | 17.5 | 18.3 | 18.9 | top |  |
| 14 | Mighty Girdle of Magic (10145, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 15 | Elegant Belt of Magic (10216, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 16 | Nightshade Girdle of Magic (10221, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 17 | Resplendent Belt of Magic (14327, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 18 | Moonsplitter Cord (278308) | 16.7 |  |  |  | 16.7 | 18.2 | 9.1 | top |  |
| 19 | Bonecaster's Belt of Magic (14304, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 20 | Celestial Belt of Magic (14309, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 21 | Grand Belt of Magic (15191, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 22 | Peerless Belt of Magic (15428, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 23 | Councillor's Sash of Magic (10103, suffix 990433) | 15.5 |  |  |  | 15.5 | 16.3 | 16.9 | top |  |
| 24 | Wanderer's Belt of Magic (10109, suffix 990433) | 15.5 |  |  |  | 15.5 | 16.3 | 16.9 | top |  |
| 25 | Mystical Belt of Magic (10180, suffix 990433) | 15.5 |  |  |  | 15.5 | 16.3 | 16.9 | top |  |
| 26 | Swashbuckler's Belt of Magic (10190, suffix 990433) | 15.5 |  |  |  | 15.5 | 16.3 | 16.9 | top |  |
| 27 | Praetorian Girdle of Magic (15180, suffix 990433) | 15.5 |  |  |  | 15.5 | 16.3 | 16.9 | top |  |
| 28 | Jadefire Belt of Magic (15388, suffix 990433) | 15.5 |  |  |  | 15.5 | 16.3 | 16.9 | top |  |
| 29 | Elunite Cord (272401) | 15.5 |  |  |  | 15.5 | 16.3 | 16.7 | top, guide |  |
| 33 | Girdle of Insight (18504) | 14.6 |  |  |  | 14.6 | 15.3 | 15.8 | guide |  |
| 34 | Dreadmist Belt (16702) | 10.2 |  |  | 4.7 | 14.9 | 15.4 | 15.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Magister's Belt (16685) | 9.5 |  |  | 4.7 | 14.2 | 14.7 | 15.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Crystallized Girdle (12606) | 12.5 |  |  |  | 12.5 | 13.1 | 13.5 | guide |  |
| 50 | Elunar Belt (260182) | 10.1 |  |  |  | 10.1 | 10.6 | 11.0 | guide |  |
| 53 | Feralheart Girdle (226789) | 7.1 |  |  | 3.0 | 10.1 | 10.8 | 4.5 | set partner |  |
| 54 | Devout Belt (16696) | 5.7 |  |  | 4.7 | 10.3 | 10.6 | 10.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Feralheart Cord (226780) | 7.1 |  |  | 3.0 | 10.1 | 10.4 | 10.6 | set partner |  |
| 56 | Wildheart Belt (16716) | 5.3 |  |  | 4.7 | 9.9 | 10.2 | 10.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Feralheart Waistguard (226797) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 95 | Shadowcraft Belt (16713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (46 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Miststalker Leggings (278414) | 43.4 |  |  |  | 43.4 | 45.7 | 46.8 | top | yes |
| 2 | Ironfeather Leggings (252486) | 38.7 |  |  |  | 38.7 | 40.7 | 41.9 | top, current |  |
| 3 | Dreadspun Legwraps (278934) | 36.7 |  |  |  | 36.7 | 39.5 | 26.5 | top |  |
| 4 | Wildweave Pants (278389) | 36.6 |  |  |  | 36.6 | 39.4 | 25.6 | top |  |
| 5 | Moonscribe Trousers (278520) | 32.4 |  |  |  | 32.4 | 34.6 | 26.3 | top |  |
| 6 | Cabochon-Stitched Leggings (278663) | 30.3 |  |  |  | 30.3 | 31.9 | 32.8 | top |  |
| 7 | High Councillor's Pants of Magic (10141, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 8 | Mighty Leggings of Magic (10152, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top, guide |  |
| 9 | Master's Leggings of Magic (10252, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top, guide |  |
| 10 | Adventurer's Legguards of Magic (10262, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 11 | Eternal Sarong of Magic (14334, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 12 | Supreme Leggings of Magic (15440, suffix 990558) | 25.6 |  |  |  | 25.6 | 26.9 | 27.9 | top |  |
| 13 | Elegant Leggings of Magic (10217, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top, guide |  |
| 14 | Nightshade Leggings of Magic (10227, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 15 | Grand Legguards of Magic (15194, suffix 990568) | 24.8 |  |  |  | 24.8 | 26.1 | 27.1 | top |  |
| 16 | Skyshroud Leggings (13170) | 24.8 |  |  |  | 24.8 | 26.1 | 27.0 | top, guide |  |
| 17 | Feralheart Kilt (226779) | 21.5 |  |  | 3.0 | 24.4 | 25.5 | 26.3 | top, guide |  |
| 18 | Sentinel's Silk Leggings (22752) | 24.2 |  |  |  | 24.2 | 25.4 | 26.2 | top |  |
| 19 | Leggings of Arcana (12756) | 23.5 |  |  |  | 23.5 | 24.7 | 25.5 | top |  |
| 20 | Celestial Kilt of Magic (14315, suffix 990537) | 23.3 |  |  |  | 23.3 | 24.4 | 25.4 | top |  |
| 21 | Resplendent Sarong of Magic (14324, suffix 990537) | 23.3 |  |  |  | 23.3 | 24.4 | 25.4 | top |  |
| 22 | Peerless Leggings of Magic (15431, suffix 990537) | 23.3 |  |  |  | 23.3 | 24.4 | 25.4 | top |  |
| 23 | Councillor's Pants of Magic (10101, suffix 990527) | 22.5 |  |  |  | 22.5 | 23.6 | 24.5 | top |  |
| 24 | Wanderer's Leggings of Magic (10112, suffix 990527) | 22.5 |  |  |  | 22.5 | 23.6 | 24.5 | top |  |
| 25 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 22.5 |  |  |  | 22.5 | 23.6 | 24.5 | top |  |
| 34 | Grovekeeper Trousers (281001) | 20.7 |  |  |  | 20.7 | 21.7 | 22.4 | guide: set not in the sim |  |
| 40 | Luminary Kilt (11823) | 19.6 |  |  |  | 19.6 | 20.6 | 21.3 | guide |  |
| 45 | Magister's Leggings (16687) | 14.6 |  |  | 4.7 | 19.3 | 20.6 | 12.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Grovekeeper Trousers (273884) | 18.7 |  |  |  | 18.7 | 19.7 | 20.3 | guide: set not in the sim |  |
| 58 | Dreadmist Leggings (16699) | 11.1 |  |  | 4.7 | 15.8 | 16.3 | 16.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | The Postmaster's Trousers (13389) | 12.7 |  |  | 2.3 | 15.0 | 15.6 | 16.0 | set partner |  |
| 68 | Ghostloom Leggings (14545) | 14.0 |  |  |  | 14.0 | 14.6 | 15.1 | guide |  |
| 69 | Stormshroud Pants (15057) | 13.9 |  |  |  | 13.9 | 14.8 | 14.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 71 | Grovekeeper Legguards (280971) | 12.9 |  |  |  | 12.9 | 13.5 | 13.9 | unvalued: set not in the sim |  |
| 73 | Feralheart Pants (226787) | 9.8 |  |  | 3.0 | 12.8 | 13.3 | 13.6 | set partner |  |
| 76 | Devout Skirt (16694) | 8.1 |  |  | 4.7 | 12.8 | 13.2 | 13.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Wildheart Kilt (16719) | 8.0 |  |  | 4.7 | 12.7 | 13.1 | 13.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Grovekeeper Legguards (273892) | 11.0 |  |  |  | 11.0 | 11.5 | 11.8 | unvalued: set not in the sim |  |
| 96 | Defias Enforcer's Legguards (276746) | 8.1 |  |  |  | 8.1 | 9.1 | 0.0 | unvalued: set not in the sim |  |
| 108 | Feralheart Trousers (226791) | 1.5 |  |  | 3.0 | 4.5 | 4.6 | 4.6 | set partner |  |
| 109 | Feralheart Legguards (226799) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 111 | Grovekeeper Kilt (280995) | 2.3 |  |  |  | 2.3 | 2.4 | 2.4 | unvalued: set not in the sim |  |
| 114 | Grovekeeper Kilt (273888) | 2.0 |  |  |  | 2.0 | 2.1 | 2.1 | unvalued: set not in the sim |  |
| 127 | Shadowcraft Pants (16709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Grovekeeper Leggings (273896) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 153 | Grovekeeper Leggings (280989) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## feet (47 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 28.2 |  |  |  | 28.2 | 30.7 | 13.8 | top | yes |
| 2 | Footpads of Secret Trysts (278966) | 23.0 |  |  |  | 23.0 | 24.2 | 24.8 | top |  |
| 3 | Feralheart Galoshes (226774) | 19.1 |  |  | 3.0 | 22.1 | 23.1 | 23.7 | top, current |  |
| 4 | Grovekeeper Stompers (281002) | 21.5 |  |  |  | 21.5 | 23.2 | 14.6 | top, guide: set not in the sim |  |
| 5 | Master's Boots of Magic (10247, suffix 990447) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top |  |
| 6 | Supreme Shoes of Magic (15435, suffix 990447) | 19.4 |  |  |  | 19.4 | 20.4 | 21.1 | top, guide |  |
| 7 | Grovekeeper Stompers (273887) | 18.9 |  |  |  | 18.9 | 20.4 | 12.6 | top, guide: set not in the sim |  |
| 8 | Footpads of Final Judgment (278976) | 18.7 |  |  |  | 18.7 | 19.7 | 20.3 | top |  |
| 9 | Waterspout Boots (18322) | 18.1 |  |  |  | 18.1 | 19.0 | 19.7 | top, guide |  |
| 10 | High Councillor's Boots of Magic (10137, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 11 | Mighty Boots of Magic (10146, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 12 | Adventurer's Boots of Magic (10257, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 13 | Eternal Boots of Magic (14329, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 14 | Grand Boots of Magic (15189, suffix 990454) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top |  |
| 15 | Elegant Boots of Magic (10211, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 16 | Nightshade Boots of Magic (10222, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 17 | Celestial Slippers of Magic (14310, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 18 | Resplendent Boots of Magic (14319, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 19 | Peerless Boots of Magic (15426, suffix 990392) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 20 | Venomspew Footpads (275606) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top |  |
| 21 | Bileblister Boots (275612) | 17.1 |  |  |  | 17.1 | 17.9 | 18.6 | top, guide |  |
| 22 | Omnicast Boots (11822) | 17.1 |  |  |  | 17.1 | 17.9 | 18.5 | top, guide |  |
| 23 | Footwraps of the Fallen Watch (278254) | 16.5 |  |  |  | 16.5 | 17.4 | 17.9 | top |  |
| 24 | Councillor's Boots of Magic (10095, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 25 | Wanderer's Boots of Magic (10106, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 26 | Praetorian Boots of Magic (15181, suffix 990428) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top |  |
| 27 | Dragonrider Boots (18102) | 16.0 |  |  |  | 16.0 | 16.8 | 17.4 | top |  |
| 28 | Footwraps of Serenity (278455) | 16.1 |  |  |  | 16.1 | 17.0 | 17.3 | top |  |
| 40 | Kayser's Boots of Precision (22231) | 13.5 |  |  |  | 13.5 | 14.8 | 5.8 | guide |  |
| 44 | Magister's Boots (16682) | 8.8 |  |  | 4.7 | 13.4 | 13.9 | 14.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Highlander's Cloth Boots (20054) | 10.3 |  |  | 2.4 | 12.8 | 13.3 | 13.6 | set partner |  |
| 48 | Dreadmist Sandals (16704) | 7.9 |  |  | 4.7 | 12.5 | 12.9 | 13.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | The Postmaster's Treads (13391) | 8.9 |  |  | 2.3 | 11.2 | 11.7 | 11.9 | set partner |  |
| 53 | Grovekeeper Boots (280967) | 10.8 |  |  |  | 10.8 | 11.4 | 11.7 | unvalued: set not in the sim |  |
| 54 | Stormcloth Boots (10039) | 10.7 |  |  |  | 10.7 | 11.1 | 11.4 | unvalued: set not in the sim |  |
| 56 | Feralheart Sandals (226781) | 7.1 |  |  | 3.0 | 10.1 | 10.4 | 10.6 | set partner |  |
| 59 | Grovekeeper Boots (273895) | 8.9 |  |  |  | 8.9 | 9.3 | 9.6 | unvalued: set not in the sim |  |
| 60 | Devout Sandals (16691) | 4.4 |  |  | 4.7 | 9.1 | 9.3 | 9.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Wildheart Boots (16715) | 4.3 |  |  | 4.7 | 8.9 | 9.1 | 9.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Grovekeeper Treads (280990) | 6.5 |  |  |  | 6.5 | 7.3 | 0.0 | unvalued: set not in the sim |  |
| 82 | Grovekeeper Treads (273899) | 5.7 |  |  |  | 5.7 | 6.4 | 0.0 | unvalued: set not in the sim |  |
| 85 | Feralheart Walkers (226794) | 1.5 |  |  | 3.0 | 4.5 | 4.6 | 4.6 | set partner |  |
| 88 | Feralheart Treads (226803) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 89 | Shadowcraft Boots (16711) | 2.4 |  |  |  | 2.4 | 2.7 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Grovekeeper Sandals (280996) | 1.0 |  |  |  | 1.0 | 1.1 | 1.1 | unvalued: set not in the sim |  |
| 101 | Grovekeeper Sandals (273891) | 0.9 |  |  |  | 0.9 | 0.9 | 0.9 | unvalued: set not in the sim |  |
| 144 | Defias Enforcer's Prowlers (287021) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (33 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 27.5 |  |  |  | 27.5 | 29.7 | 19.4 | top | yes |
| 2 | Band of the Bound Wyrm (278395) | 22.2 |  |  |  | 22.2 | 24.1 | 12.7 | top | yes |
| 3 | Warden's Signet of Brilliance (275982) | 20.1 |  |  |  | 20.1 | 21.2 | 21.8 | top, guide |  |
| 4 | Paradox Band (279499) | 18.4 |  |  |  | 18.4 | 19.6 | 20.7 | top |  |
| 5 | Watcher's Signet of Brilliance (275977) | 18.6 |  |  |  | 18.6 | 19.6 | 20.1 | top |  |
| 6 | Rune Band of Wizardry (22339) | 18.2 |  |  |  | 18.2 | 19.7 | 11.0 | top, current |  |
| 7 | Songstone of Ironforge (12543) | 17.7 |  |  |  | 17.7 | 18.6 | 19.3 | top, guide |  |
| 8 | Channeler's Ring (272406) | 16.9 |  |  |  | 16.9 | 18.3 | 9.5 | top, current |  |
| 9 | Ring of Violet Diamonds (278921) | 16.0 |  |  |  | 16.0 | 16.8 | 17.4 | top |  |
| 10 | Don Mauricio's Band of Domination (22433) | 15.5 |  |  |  | 15.5 | 16.3 | 16.7 | top, guide |  |
| 11 | Don Julio's Band (19325) | 15.0 |  |  |  | 15.0 | 16.5 | 7.4 | top, guide |  |
| 12 | Maiden's Circle (13001) | 14.9 |  |  |  | 14.9 | 15.6 | 16.2 | top, guide |  |
| 13 | Tracker's Signet of Brilliance (275973) | 14.7 |  |  |  | 14.7 | 15.5 | 15.8 | top |  |
| 14 | Don Rodrigo's Band (21563) | 14.1 |  |  |  | 14.1 | 15.0 | 15.2 | top |  |
| 15 | Dragonslayer's Signet (18403) | 13.8 |  |  |  | 13.8 | 14.6 | 14.8 | top |  |
| 16 | Ring of Last Light (278311) | 13.4 |  |  |  | 13.4 | 14.7 | 7.4 | top |  |
| 17 | Band of Fallen Ambition (280212) | 12.9 |  |  |  | 12.9 | 14.6 | 0.0 | top |  |
| 18 | Jereman's Bauble (275738) | 13.1 |  |  |  | 13.1 | 13.7 | 14.2 | top, guide |  |
| 19 | Band of the Damned (276073) | 13.1 |  |  |  | 13.1 | 13.7 | 14.2 | top, guide |  |
| 20 | Initiate's Signet of Brilliance (275969) | 13.2 |  |  |  | 13.2 | 13.9 | 14.1 | top |  |
| 21 | The Postmaster's Seal (13392) | 10.5 |  |  | 2.3 | 12.8 | 13.3 | 13.7 | top, guide |  |
| 22 | Gloomrunner's Ring (278426) | 12.1 |  |  |  | 12.1 | 13.7 | 0.0 | top |  |
| 23 | Nighthunt Signet (278547) | 11.9 |  |  |  | 11.9 | 12.5 | 12.9 | top |  |
| 24 | Astraea's Promise (278498) | 11.5 |  |  |  | 11.5 | 12.1 | 12.5 | top |  |
| 25 | Ring of Feral Hunger (279512) | 11.4 |  |  |  | 11.4 | 11.9 | 12.3 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 11.2 |  |  |  | 11.2 | 11.8 | 12.2 | top |  |
| 27 | Lorekeeper's Ring (19522) | 10.9 |  |  |  | 10.9 | 11.4 | 11.8 | top |  |
| 28 | Blood of the Martyr (17045) | 10.6 |  |  |  | 10.6 | 11.1 | 11.5 | top |  |
| 29 | Deep Rooted Ring (19109) | 10.6 |  |  |  | 10.6 | 11.1 | 11.5 | top |  |
| 30 | Fordring's Seal (16058) | 10.1 |  |  |  | 10.1 | 10.6 | 10.9 | top |  |
| 32 | Ring of Demonic Guile (18314) | 9.4 |  |  |  | 9.4 | 10.4 | 1.3 | guide |  |
| 50 | Runed Ring of Intellect (862, suffix 214) | 7.2 |  |  |  | 7.2 | 7.6 | 7.8 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (64 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 6.9 | 14.8 |  |  | 21.8 | 22.2 | 22.2 | top, current |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 19.3 |  |  | 19.3 | 19.3 | 19.3 | top, current | yes |
| 3 | Weakness Analyzer (272438) | 14.0 | 1.4 |  |  | 15.4 | 16.1 | 16.7 | top, guide | yes |
| 4 | Prism of Duality (278304) | 9.7 | 3.8 |  |  | 13.5 | 14.8 | 3.8 | top |  |
| 5 | Blackhand's Breadth (13965) | 6.9 | 6.8 |  |  | 13.8 | 14.2 | 14.2 | top |  |
| 6 | Briarwood Reed (12930) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top, guide |  |
| 7 | Infernal Lasso (219345) | 6.2 | 3.9 |  |  | 10.1 | 10.4 | 10.7 | top, guide |  |
| 8 | Cleansed Vilebranch Icon (270276) | 9.7 |  |  |  | 9.7 | 10.2 | 10.5 | top, guide |  |
| 9 | Zarla's Snack Pouch (276744) | 8.5 |  |  |  | 8.5 | 9.0 | 9.3 | top, guide |  |
| 10 | Smolderweb's Eye (13213) | 8.1 |  |  |  | 8.1 | 9.1 | 0.0 | top, guide |  |
| 11 | Draconic Infused Emblem (22268) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | top, guide |  |
| 12 | Barov Peasant Caller (14023) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 13 | Cleansed Vilebranch Medallion (270275) | 5.7 |  |  |  | 5.7 | 6.4 | 0.0 | top, guide |  |
| 14 | Everlook Delivery Bot (274760) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | top |  |
| 15 | Bolt's Charged Eyeball (280032) | 0.0 | 6.2 |  |  | 6.2 | 6.2 | 6.2 | top |  |
| 16 | Royal Seal of Eldre'Thalas (18470) | 5.4 |  |  |  | 5.4 | 5.7 | 5.9 | top |  |
| 17 | Serenity Field (272439) | 5.4 | -0.0 |  |  | 5.4 | 5.7 | 5.9 | top |  |
| 18 | Everlook Pathcarver (274759) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 19 | Uther's Strength (11302) | 4.7 |  |  |  | 4.7 | 4.9 | 5.1 | top |  |
| 20 | Smokey's Lighter (13171) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 21 | Cannonball Runner (13382) | 4.0 |  |  |  | 4.0 | 4.6 | 0.0 | top, unvalued: unmodelled use |  |
| 22 | Second Wind (11819) | 3.9 |  |  |  | 3.9 | 4.1 | 4.2 | top |  |
| 23 | Inverted Stopwatch (278975) | 2.9 |  |  |  | 2.9 | 4.0 | 3.4 | top |  |
| 24 | Linken's Boomerang (11905) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | top |  |
| 25 | Scalding Flamehoof (280074) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | top |  |
| 26 | Golden Banana (270226) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | top |  |
| 27 | Burst of Knowledge (11832) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 31 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, unvalued: unmodelled use |  |
| 33 | Thunderbrew's Boot Flask (744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 34 | Alchemist's Stone (13503) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 35 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 100 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (44 of 885 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 92.4 | 0.7 |  |  | 93.1 | 97.8 | 100.8 | top, top two-hand |  |
| 2 | Ironbark Staff (20069) | 84.1 |  |  |  | 84.1 | 88.5 | 91.2 | top, top two-hand, guide |  |
| 3 | Parallax (278671) | 83.1 |  |  |  | 83.1 | 88.5 | 90.8 | top, top two-hand |  |
| 4 | Bandalar's Grasp (278209) | 85.0 |  |  |  | 85.0 | 89.9 | 82.9 | top, top one-hand | yes |
| 5 | The Tangleclaw (278668) | 81.4 |  |  |  | 81.4 | 85.5 | 88.6 | top, top one-hand |  |
| 6 | Astralthorn Dagger (278454) | 80.4 |  |  |  | 80.4 | 84.4 | 87.6 | top, top one-hand |  |
| 7 | Dream's Divide (279513) | 78.9 |  |  |  | 78.9 | 83.4 | 77.0 | top, top one-hand |  |
| 8 | Sageclaw (20070) | 75.3 |  |  |  | 75.3 | 79.1 | 81.8 | top, top one-hand, current |  |
| 9 | Headmaster's Charge (13937) | 69.9 | 2.4 |  |  | 72.3 | 75.8 | 78.5 | top, top two-hand, guide |  |
| 10 | Hand of Edward the Odd (2243) | 71.5 |  |  |  | 71.5 | 75.1 | 77.8 | top, top one-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 66.9 |  |  |  | 66.9 | 70.3 | 72.8 | top, top two-hand, guide |  |
| 12 | Rod of the Ogre Magi (18534) | 65.4 |  |  |  | 65.4 | 68.7 | 70.9 | top, top two-hand, guide |  |
| 13 | Lord Valthalak's Staff of Command (22335) | 66.7 |  |  |  | 66.7 | 70.6 | 63.7 | top, top two-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 64.4 |  |  |  | 64.4 | 67.6 | 69.8 | top, top two-hand, guide |  |
| 15 | Staff of Sorrow (280082) | 65.3 |  |  |  | 65.3 | 69.4 | 57.8 | top, top two-hand, guide |  |
| 16 | Witchblade (13964) | 62.6 |  |  |  | 62.6 | 65.8 | 68.2 | top, top one-hand, guide |  |
| 17 | Hand of the Zealous (276397) | 61.8 |  |  |  | 61.8 | 64.9 | 67.0 | top, top two-hand, guide |  |
| 18 | Gallowsbough (278664) | 61.9 |  |  |  | 61.9 | 65.1 | 66.9 | top, top two-hand |  |
| 19 | Crackling Staff (19102) | 60.6 |  |  |  | 60.6 | 63.6 | 65.9 | top, top two-hand, guide |  |
| 20 | Grove Subjugator's Blade (287034) | 59.7 |  |  |  | 59.7 | 62.8 | 64.9 | top, top one-hand, guide |  |
| 21 | Mastersmith's Hammer (18048) | 60.9 |  |  |  | 60.9 | 64.5 | 57.5 | top, top one-hand, guide |  |
| 22 | Trindlehaven Staff (13161) | 57.5 |  |  |  | 57.5 | 60.4 | 62.5 | top, top two-hand |  |
| 23 | Clever Expeditionary's Spellblade (271928) | 57.3 |  |  |  | 57.3 | 60.1 | 62.3 | top, top one-hand, guide |  |
| 24 | Kindling Stave (11750) | 55.1 |  |  |  | 55.1 | 57.9 | 59.7 | top |  |
| 25 | Dancing Sliver (15854) | 54.3 |  |  |  | 54.3 | 57.0 | 59.1 | top |  |
| 26 | Wisepaw Totem (274420) | 54.2 |  |  |  | 54.2 | 56.9 | 58.9 | top |  |
| 27 | Energetic Rod (18321) | 53.4 |  |  |  | 53.4 | 56.1 | 58.2 | top one-hand, top, guide |  |
| 28 | Blade of Eternal Darkness (17780) | 48.1 | 4.6 |  |  | 52.7 | 55.1 | 57.0 | top one-hand, guide |  |
| 29 | Spire of the Stoneshaper (12532) | 51.9 |  |  |  | 51.9 | 54.4 | 56.4 | unvalued: unmodelled use |  |
| 82 | Impervious Giant (11921) | 18.5 |  |  |  | 18.5 | 20.2 | 11.1 | guide |  |
| 87 | The Unstoppable Force (19323) | 13.9 |  |  |  | 13.9 | 14.8 | 14.8 | unvalued: unmodelled chance on hit |  |
| 106 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 2.4 | 2.4 | 2.4 | 2.4 | set partner |  |
| 124 | Fist of Stone (17733) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 130 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 137 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 138 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 140 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 142 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 150 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 156 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 161 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 168 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 183 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 184 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (32 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 22.5 |  |  |  | 22.5 | 23.6 | 24.5 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 18.1 |  |  |  | 18.1 | 19.0 | 19.6 | top, unvalued: unmodelled use |  |
| 3 | Spirit of Aquementas (11904) | 16.3 |  |  |  | 16.3 | 17.1 | 17.8 | top, guide |  |
| 4 | Obsidian Bauble (18316) | 16.3 |  |  |  | 16.3 | 17.1 | 17.6 | top, guide |  |
| 5 | Tome of Arcane Domination (19308) | 15.4 |  |  |  | 15.4 | 16.5 | 17.3 | top, guide |  |
| 6 | Tome of the Lost (22253) | 14.9 |  |  |  | 14.9 | 15.6 | 16.2 | top, guide |  |
| 7 | High Councillor's Scepter of Magic (15941, suffix 990400) | 14.8 |  |  |  | 14.8 | 15.5 | 16.1 | top |  |
| 8 | Master's Rod of Magic (15942, suffix 990400) | 14.8 |  |  |  | 14.8 | 15.5 | 16.1 | top |  |
| 9 | Eternal Rod of Magic (15989, suffix 990400) | 14.8 |  |  |  | 14.8 | 15.5 | 16.1 | top |  |
| 10 | Elegant Scepter of Magic (15940, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 11 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 12 | Astral Orb of Magic (15987, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 13 | Resplendent Orb of Magic (15988, suffix 990410) | 14.0 |  |  |  | 14.0 | 14.7 | 15.2 | top |  |
| 14 | Mystical Orb of Magic (15938, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 15 | Councillor's Scepter of Magic (15939, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 16 | Opulent Scepter of Magic (15984, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 17 | Arachnidian Branch of Magic (15985, suffix 990225) | 12.4 |  |  |  | 12.4 | 13.0 | 13.5 | top |  |
| 18 | Scepter of Interminable Focus (22329) | 12.0 |  |  |  | 12.0 | 13.0 | 8.4 | top, guide |  |
| 19 | Abjurer's Crystal of Magic (9944, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 20 | Duskwoven Branch of Magic (15936, suffix 990235) | 11.6 |  |  |  | 11.6 | 12.2 | 12.7 | top |  |
| 21 | Gossamer Rod of Magic (7557, suffix 990205) | 10.9 |  |  |  | 10.9 | 11.4 | 11.8 | top |  |
| 22 | Bloodwoven Rod of Magic (15982, suffix 990205) | 10.9 |  |  |  | 10.9 | 11.4 | 11.8 | top |  |
| 23 | Gaea's Scepter of Magic (15983, suffix 990205) | 10.9 |  |  |  | 10.9 | 11.4 | 11.8 | top |  |
| 24 | Drakestone of Arcane Wrath (10796, suffix 1813) | 10.4 |  |  |  | 10.4 | 11.1 | 11.7 | top |  |
| 25 | Glowing Black Orb (20694) | 10.6 |  |  |  | 10.6 | 11.1 | 11.5 | top |  |
| 26 | Gryphon Rider's Crop (270112) | 10.2 |  |  |  | 10.2 | 10.7 | 11.1 | top |  |
| 30 | Milli's Lexicon (18536) | 8.5 |  |  |  | 8.5 | 9.0 | 9.3 | guide |  |
| 37 | Penelope's Rose (15805) | 6.8 |  |  |  | 6.8 | 7.2 | 7.4 | guide |  |
| 43 | Testament of Hope (13315) | 4.7 |  |  |  | 4.7 | 4.9 | 5.1 | unvalued: unmodelled use |  |
| 49 | Book of the Dead (13353) | 1.9 |  |  |  | 1.9 | 2.0 | 2.0 | unvalued: unmodelled use |  |
| 59 | Lapidis Tankard of Tidesippe (4696) | 0.6 |  |  |  | 0.6 | 0.7 | 0.7 | guide: unmodelled use |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Moon (23197) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | top, guide | yes |
| 2 | Swarming Idol (272430) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | top, current |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Enraged Idol (272428) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of the Ursine Twins (279251) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


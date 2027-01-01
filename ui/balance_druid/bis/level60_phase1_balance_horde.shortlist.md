# Shortlist: balance

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `db5be4b09cf49c6fd0b8`, in 25s. Each slot keeps the top 25 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 17.6% (above 17% spell hit).

Final set: spell hit 16.1% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 7.8770, SpellHaste 1.9540, SpellPenetration 1.5405, SpellPower 0.8554, SpellDamage 0.8554, ArcanePower 0.5616
- below 17% spell hit: Hit 7.9837, Crit 7.3662, SpellPenetration 1.4355, SpellHaste 1.1709, SpellPower 0.8349, SpellDamage 0.8349
- above 17% spell hit: Crit 7.8770, SpellHaste 1.9540, SpellPenetration 1.5405, SpellPower 0.8554, SpellDamage 0.8554, ArcanePower 0.5616

## head (46 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 34.5 |  |  |  | 34.5 | 47.5 | 34.5 | top, current |  |
| 2 | Crown of the Hollow Queen (278615) | 32.2 |  |  |  | 32.2 | 39.0 | 32.2 | top |  |
| 3 | Feralheart Cowl (226773) | 32.9 |  |  | 3.3 | 36.2 | 34.8 | 36.2 | top, guide |  |
| 4 | Spellweaver's Turban (22267) | 28.3 |  |  |  | 28.3 | 35.5 | 28.3 | top, guide |  |
| 5 | Tempestwing Circlet (278280) | 33.2 |  |  |  | 33.2 | 31.6 | 33.2 | top |  |
| 6 | Grovekeeper Cowl (280998) | 19.5 |  |  | 5.9 | 25.4 | 32.7 | 25.4 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 7 | Circlet of Preserved Moments (278940) | 28.7 |  |  |  | 28.7 | 27.8 | 28.7 | top |  |
| 8 | Master's Hat of Magic (10250, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top, guide |  |
| 9 | Adventurer's Bandana of Magic (10261, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 10 | Eternal Crown of Magic (14332, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 11 | Supreme Crown of Magic (15439, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 12 | Hood of Twisted Renewal (278247) | 27.7 |  |  |  | 27.7 | 26.1 | 27.7 | top |  |
| 13 | High Councillor's Circlet of Magic (10139, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 14 | Mighty Helmet of Magic (10150, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 15 | Nightshade Helmet of Magic (10226, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 16 | Celestial Crown of Magic (14312, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 17 | Resplendent Circlet of Magic (14322, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 18 | Grand Crown of Magic (15193, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 19 | Crimson Felt Hat (18727) | 27.2 |  |  |  | 27.2 | 26.4 | 27.2 | top, guide |  |
| 20 | Elegant Circlet of Magic (10219, suffix 990537) | 25.7 |  |  |  | 25.7 | 25.0 | 25.7 | top |  |
| 21 | Bonecaster's Crown of Magic (14307, suffix 990537) | 25.7 |  |  |  | 25.7 | 25.0 | 25.7 | top |  |
| 22 | Peerless Headband of Magic (15430, suffix 990537) | 25.7 |  |  |  | 25.7 | 25.0 | 25.7 | top |  |
| 23 | Councillor's Circlet of Magic (10097, suffix 990527) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top |  |
| 24 | Wanderer's Hat of Magic (10111, suffix 990527) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top |  |
| 25 | Praetorian Coif of Magic (15185, suffix 990527) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top |  |
| 26 | Living Crown (252561) | 24.1 |  |  |  | 24.1 | 23.3 | 24.1 | guide |  |
| 31 | Mask of the Unforgiven (13404) | 7.9 |  |  |  | 7.9 | 23.3 | 7.9 | guide |  |
| 32 | The Postmaster's Band (13390) | 16.6 |  |  | 6.6 | 23.2 | 22.5 | 23.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 33 | Feralheart Headdress (226786) | 19.9 |  |  | 3.3 | 23.2 | 22.2 | 23.2 | set partner |  |
| 40 | Soothsayer's Headdress (17740) | 22.0 |  |  |  | 22.0 | 21.3 | 22.0 | guide |  |
| 41 | Helm of the New Moon (22407) | 21.8 |  |  |  | 21.8 | 21.1 | 21.8 | guide |  |
| 46 | Ragnar's Favorite Hat (270123) | 17.1 |  |  |  | 17.1 | 20.7 | 17.1 | guide |  |
| 47 | Dreadmist Mask (16698) | 15.5 |  |  | 5.1 | 20.6 | 20.0 | 20.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Magister's Crown (16686) | 14.0 |  |  | 5.1 | 19.1 | 18.4 | 19.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Devout Crown (16693) | 9.7 |  |  | 5.1 | 14.8 | 14.3 | 14.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Grovekeeper Cover (280977) | 12.2 |  |  | 1.9 | 14.1 | 13.6 | 14.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 68 | Feralheart Cap (226792) | 10.0 |  |  | 3.3 | 13.3 | 12.6 | 13.3 | set partner |  |
| 71 | Wildheart Cowl (16720) | 7.3 |  |  | 5.1 | 12.5 | 12.1 | 12.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Stormrage Cover (16900) | 4.7 |  |  |  | 4.7 | 4.3 | 4.7 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Feralheart Faceguard (226801) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 97 | Grovekeeper Antlers (280992) | 3.0 |  |  |  | 3.0 | 2.7 | 3.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 115 | Shadowcraft Cap (16707) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 122 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 131 | Grovekeeper Headdress (280986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 134 | Defias Enforcer's Mask (287019) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (32 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 24.0 |  |  |  | 24.0 | 32.1 | 24.0 | top, current |  |
| 2 | Shockseed Amulet (278546) | 25.3 |  |  |  | 25.3 | 24.2 | 25.3 | top |  |
| 3 | Orb of the Darkmoon (19426) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 8.9 |  |  |  | 8.9 | 16.6 | 8.9 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 7.9 |  |  |  | 7.9 | 15.3 | 7.9 | top |  |
| 6 | Whisperchain Amulet (278453) | 14.7 |  |  |  | 14.7 | 14.0 | 14.7 | top |  |
| 7 | Emberfury Talisman (12929) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top, guide |  |
| 8 | Beads of Ogre Mojo (22149) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top |  |
| 9 | Hunter's Trophy (278980) | 0.0 |  |  |  | 0.0 | 12.8 | 0.0 | top, conditional |  |
| 10 | Umbrinoth's Heart (278913) | 12.7 |  |  |  | 12.7 | 12.2 | 12.7 | top |  |
| 11 | Lady Maye's Pendant (14558) | 12.3 |  |  |  | 12.3 | 11.8 | 12.3 | top, guide |  |
| 12 | Conqueror's Pendant (270126) | 12.2 |  |  |  | 12.2 | 11.8 | 12.2 | top |  |
| 13 | Locket of Forbidden Love (279498) | 11.8 |  |  |  | 11.8 | 11.0 | 11.8 | top |  |
| 14 | Archlight Talisman (15856) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 15 | Illegible Dogtags (274384) | 11.7 |  |  |  | 11.7 | 11.4 | 11.7 | top |  |
| 16 | Skywarden Pendant (278298) | 3.9 |  |  |  | 3.9 | 11.7 | 3.9 | top |  |
| 17 | Demon Worshipper's Necklace (287035) | 11.4 |  |  |  | 11.4 | 11.0 | 11.4 | top, conditional |  |
| 18 | Star of Mystaria (12103) | 1.1 |  |  |  | 1.1 | 11.3 | 1.1 | top, guide |  |
| 19 | Museum Keeper's Chain (281636) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | top |  |
| 20 | Tempest Talisman (18317) | 10.5 |  |  |  | 10.5 | 9.9 | 10.5 | top |  |
| 21 | Eskhandar's Collar (18205) | 7.9 |  |  | 2.6 | 10.5 | 9.9 | 10.5 | top |  |
| 22 | Horn of Ve'han (275736) | 0.0 |  |  |  | 0.0 | 10.4 | 0.0 | top |  |
| 23 | Frost's Whisper Pendant (281281) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 24 | Animated Chain Necklace (18723) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top |  |
| 25 | Seed of Unreason (278271) | 9.2 |  |  |  | 9.2 | 8.6 | 9.2 | top |  |
| 26 | Braided Seer Stones (282019) | 8.6 |  |  |  | 8.6 | 8.4 | 8.6 | top |  |
| 27 | Courier's Clasp (279833) | 8.4 |  |  |  | 8.4 | 8.1 | 8.4 | top, conditional |  |
| 32 | Jeweled Amulet of Cainwyn (1443) | 7.9 |  |  |  | 7.9 | 7.5 | 7.9 | top |  |
| 33 | Mark of Fordring (15411) | 7.9 |  |  |  | 7.9 | 7.4 | 7.9 | top |  |
| 72 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Lady Alizabeth's Pendant (13002) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 105 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (47 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 30.1 |  |  |  | 30.1 | 41.0 | 30.1 | top, current |  |
| 2 | Auroral Epaulets (278607) | 23.8 |  |  |  | 23.8 | 39.8 | 23.8 | top, guide |  |
| 3 | Mantle of Malignant Ascension (279482) | 33.4 |  |  |  | 33.4 | 32.1 | 33.4 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 20.8 |  |  |  | 20.8 | 31.3 | 20.8 | top |  |
| 5 | Grovekeeper Shoulderpads (280999) | 24.1 |  |  | 5.9 | 30.1 | 29.0 | 30.1 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Feralheart Spaulders (226778) | 18.1 |  |  | 3.3 | 21.4 | 28.8 | 21.4 | top, guide |  |
| 7 | Grovekeeper Shoulderpads (273886) | 21.2 |  |  | 5.9 | 27.2 | 26.2 | 27.2 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Ironfeather Shoulders (15067) | 15.9 |  |  | 8.6 | 24.4 | 23.8 | 24.4 | top, guide |  |
| 9 | Mantle of the Timbermaw (19050) | 24.4 |  |  |  | 24.4 | 23.3 | 24.4 | top, guide |  |
| 10 | Argent Shoulders (19059) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top, guide |  |
| 11 | Master's Mantle of Magic (10253, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top |  |
| 12 | Adventurer's Shoulders of Magic (10263, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top |  |
| 13 | Eternal Spaulders of Magic (14335, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top |  |
| 14 | Supreme Shoulders of Magic (15441, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top |  |
| 15 | Spritewing Mantle (278263) | 20.4 |  |  |  | 20.4 | 19.3 | 20.4 | top |  |
| 16 | High Councillor's Mantle of Magic (10142, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 17 | Mighty Spaulders of Magic (10153, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 18 | Elegant Mantle of Magic (10210, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 19 | Nightshade Spaulders of Magic (10228, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 20 | Resplendent Epaulets of Magic (14325, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 21 | Burial Shawl (18681) | 19.5 |  |  |  | 19.5 | 18.9 | 19.5 | top, guide |  |
| 22 | Celestial Pauldrons of Magic (14316, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 23 | Peerless Shoulders of Magic (15432, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 24 | Grand Shoulders of Magic (15693, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 25 | Sunken Spaulders (278442) | 18.1 |  |  |  | 18.1 | 17.1 | 18.1 | top |  |
| 30 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 34 | Dreadmist Mantle (16701) | 11.7 |  |  | 5.1 | 16.8 | 16.4 | 16.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Halycon's Muzzle (13961) | 15.7 |  |  |  | 15.7 | 15.1 | 15.7 | guide |  |
| 43 | Defiler's Epaulets (20176) | 12.9 |  |  | 2.6 | 15.4 | 14.9 | 15.4 | set partner |  |
| 44 | Magister's Mantle (16689) | 10.2 |  |  | 5.1 | 15.3 | 14.8 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Darkspear Shoulders (272104) | 14.4 |  |  |  | 14.4 | 13.7 | 14.4 | guide |  |
| 49 | Wildheart Spaulders (16718) | 8.7 |  |  | 5.1 | 13.9 | 13.4 | 13.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Grovekeeper Pauldrons (280976) | 10.7 |  |  | 1.9 | 12.6 | 12.2 | 12.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 59 | Truestrike Shoulders (12927) | 0.0 |  |  |  | 0.0 | 12.0 | 0.0 | guide |  |
| 61 | Devout Mantle (16695) | 6.6 |  |  | 5.1 | 11.8 | 11.4 | 11.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Feralheart Mantle (226785) | 8.0 |  |  | 3.3 | 11.3 | 10.9 | 11.3 | set partner |  |
| 66 | Grovekeeper Pauldrons (273894) | 8.7 |  |  | 1.9 | 10.6 | 10.3 | 10.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 72 | Feralheart Epaulets (226790) | 5.6 |  |  | 3.3 | 8.9 | 8.5 | 8.9 | set partner |  |
| 76 | Stormshroud Shoulders (15058) | 7.9 |  |  |  | 7.9 | 7.4 | 7.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 84 | Defias Enforcer's Shoulderpads (276741) | 3.9 |  |  |  | 3.9 | 3.7 | 3.9 | unvalued: set not in the sim |  |
| 86 | Feralheart Pauldrons (226798) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 93 | Grovekeeper Mantle (280993) | 2.1 |  |  |  | 2.1 | 1.9 | 2.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 95 | Grovekeeper Mantle (273890) | 1.8 |  |  |  | 1.8 | 1.6 | 1.8 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 97 | Shadowcraft Spaulders (16708) | 0.0 |  |  |  | 0.0 | 1.6 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 125 | Grovekeeper Spaulders (273898) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 128 | Grovekeeper Spaulders (280987) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## back (30 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 21.4 |  |  |  | 21.4 | 28.5 | 21.4 | top, current |  |
| 2 | Astral Veil (278539) | 17.8 |  |  |  | 17.8 | 26.0 | 17.8 | top |  |
| 3 | Arcanoweave Cloak (272411) | 14.9 |  |  |  | 14.9 | 22.4 | 14.9 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 21.0 |  |  |  | 21.0 | 20.2 | 21.0 | top |  |
| 5 | Drape of the Black March (278917) | 20.4 |  |  |  | 20.4 | 19.4 | 20.4 | top |  |
| 6 | Eskhandar's Pelt (18204) | 7.9 |  |  | 2.6 | 10.5 | 17.9 | 10.5 | top, conditional |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top, guide |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 11 | High Councillor's Cloak of Magic (10138, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 12 | Mighty Cloak of Magic (10148, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 13 | Mercurial Cloak of Magic (10159, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 14 | Elegant Cloak of Magic (10212, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 15 | Nightshade Cloak of Magic (10224, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 16 | Eternal Cloak of Magic (14331, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 17 | Magnificent Cloak of Magic (15671, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 18 | Triumphant Cloak of Magic (15681, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 19 | Hide of the Wild (18510) | 13.5 |  |  |  | 13.5 | 13.1 | 13.5 | top, guide |  |
| 20 | Cloak of Wild Majesty (280205) | 13.0 |  |  |  | 13.0 | 11.9 | 13.0 | top |  |
| 21 | Spritecaster Cape (11623) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top, guide |  |
| 22 | Cloak of Earth and Sky (279270) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top, guide |  |
| 23 | Amplifying Cloak (18350) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top, guide |  |
| 24 | Councillor's Cloak of Magic (10098, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 27 | Engraved Cape of Magic (10231, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 28 | Celestial Cape of Magic (14313, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 30 | Grand Cloak of Magic (15190, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 41 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | guide |  |
| 42 | Shroud of the Exile (15421) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | guide |  |
| 51 | Cloak of the Cosmos (18389) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | guide |  |

## chest (48 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 27.5 |  |  |  | 27.5 | 42.7 | 27.5 | top |  |
| 2 | Starshaper Vestments (278307) | 41.9 |  |  |  | 41.9 | 40.3 | 41.9 | top, current |  |
| 3 | Feralheart Vest (226776) | 34.2 |  |  | 3.3 | 37.5 | 36.1 | 37.5 | top, guide |  |
| 4 | Vest of Unshackled Beasts (278541) | 36.9 |  |  |  | 36.9 | 35.4 | 36.9 | top, conditional |  |
| 5 | Darlissa's Embrace (278964) | 34.9 |  |  |  | 34.9 | 33.7 | 34.9 | top |  |
| 6 | Grovekeeper Vest (281000) | 19.2 |  |  | 5.9 | 25.1 | 34.8 | 25.1 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 7 | Robes of Dark Summons (280057) | 18.0 |  |  |  | 18.0 | 31.9 | 18.0 | top, guide |  |
| 8 | Alanna's Embrace (13314) | 30.4 |  |  |  | 30.4 | 29.1 | 30.4 | top, guide |  |
| 9 | Master's Vest of Magic (10246, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.4 | 29.1 | top, guide |  |
| 10 | Master's Robe of Magic (10254, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.4 | 29.1 | top |  |
| 11 | Adventurer's Tunic of Magic (10264, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.4 | 29.1 | top |  |
| 12 | Eternal Chestguard of Magic (14328, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.4 | 29.1 | top |  |
| 13 | Eternal Wraps of Magic (14336, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.4 | 29.1 | top |  |
| 14 | Supreme Breastplate of Magic (15442, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.4 | 29.1 | top |  |
| 15 | Ironfeather Breastplate (15066) | 19.8 |  |  | 8.6 | 28.4 | 27.7 | 28.4 | top, guide |  |
| 16 | High Councillor's Tunic of Magic (10135, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 17 | High Councillor's Robe of Magic (10143, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 18 | Mighty Tunic of Magic (10151, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 19 | Nightshade Tunic of Magic (10220, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 20 | Resplendent Tunic of Magic (14318, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 21 | Resplendent Robes of Magic (14326, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 22 | Elegant Robes of Magic (10215, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 23 | Elegant Tunic of Magic (10218, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 24 | Celestial Tunic of Magic (14308, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 25 | Celestial Silk Robes of Magic (14317, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 26 | Grand Breastplate of Magic (15195, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 27 | Peerless Armor of Magic (15433, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 33 | Robe of Everlasting Night (18385) | 25.1 |  |  |  | 25.1 | 24.3 | 25.1 | guide |  |
| 34 | The Postmaster's Tunic (13388) | 18.4 |  |  | 6.6 | 25.0 | 24.3 | 25.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 47 | Fernpulse Jerkin (15786) | 23.5 |  |  |  | 23.5 | 22.8 | 23.5 | guide |  |
| 51 | Chestplate of Tranquility (18373) | 22.7 |  |  |  | 22.7 | 21.9 | 22.7 | guide |  |
| 53 | Tunic of the Crescent Moon (22409) | 22.5 |  |  |  | 22.5 | 21.5 | 22.5 | guide |  |
| 64 | Magister's Robes (16688) | 14.5 |  |  | 5.1 | 19.7 | 19.0 | 19.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Feralheart Embrace (226783) | 12.7 |  |  | 3.3 | 16.0 | 15.5 | 16.0 | set partner |  |
| 82 | Stormshroud Armor (15056) | 15.8 |  |  |  | 15.8 | 14.7 | 15.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 83 | Grovekeeper Chestguard (280974) | 13.6 |  |  | 1.9 | 15.6 | 15.0 | 15.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 86 | Devout Robe (16690) | 9.7 |  |  | 5.1 | 14.8 | 14.3 | 14.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Feralheart Tunic (226795) | 9.7 |  |  | 3.3 | 13.0 | 12.3 | 13.0 | set partner |  |
| 90 | Dreadmist Robe (16700) | 7.8 |  |  | 5.1 | 13.0 | 12.3 | 13.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Wildheart Vest (16706) | 6.5 |  |  | 5.1 | 11.6 | 11.2 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Tunic of the Restless (278449) | 0.0 |  |  |  | 0.0 | 10.4 | 0.0 | conditional |  |
| 112 | Shadowcraft Tunic (16721) | 0.0 |  |  |  | 0.0 | 6.4 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Feralheart Armor (226804) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 123 | Grovekeeper Leathers (280994) | 2.3 |  |  |  | 2.3 | 2.1 | 2.3 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 156 | Cadaverous Armor (14637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 165 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 170 | Grovekeeper Armor (280988) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 172 | Defias Enforcer's Chest (287020) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (45 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 21.8 |  |  |  | 21.8 | 21.0 | 21.8 | top, current |  |
| 2 | Moonwake Bands (278210) | 12.9 |  |  |  | 12.9 | 20.5 | 12.9 | top |  |
| 3 | Dryad's Wrist Bindings (19595) | 20.0 |  |  |  | 20.0 | 19.5 | 20.0 | top |  |
| 4 | Dreamsap Wristguards (278542) | 11.8 |  |  |  | 11.8 | 19.4 | 11.8 | top |  |
| 5 | Dryad's Wrist Bindings (19596) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 7 | Mighty Armsplints of Magic (10147, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top, guide |  |
| 8 | Master's Bracers of Magic (10248, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top, guide |  |
| 9 | Adventurer's Bracers of Magic (10256, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 10 | Eternal Bindings of Magic (14330, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 11 | Supreme Bracers of Magic (15436, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 12 | Elegant Bracers of Magic (10213, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 13 | Nightshade Armguards of Magic (10223, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 14 | Resplendent Bracelets of Magic (14320, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 15 | Grand Armguards of Magic (15188, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 16 | Councillor's Cuffs of Magic (10096, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 17 | Wanderer's Bracers of Magic (10107, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 18 | Mystical Bracers of Magic (10173, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 19 | Cinderhide Armsplints of Magic (11764, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 20 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 21 | Celestial Bindings of Magic (14311, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 22 | Peerless Bracers of Magic (15425, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 23 | Shackles of Lost Sisters (278505) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 24 | Duskwoven Bracers of Magic (10059, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 26 | Arachnidian Bracelets of Magic (14291, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 28 | Jadefire Bracelets of Magic (15387, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 29 | Nightwarden Bindings (278977) | 0.0 |  |  |  | 0.0 | 12.0 | 0.0 | top |  |
| 30 | Feralheart Wraps (226775) | 8.5 |  |  | 3.3 | 11.8 | 11.5 | 11.8 | guide |  |
| 31 | Darkwater Bracers of Arcane Wrath (10800, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | guide |  |
| 33 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | guide |  |
| 34 | Sublime Wristguards (18497) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | guide |  |
| 36 | Dreadmist Bracers (16703) | 6.0 |  |  | 5.1 | 11.1 | 10.8 | 11.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Runecloth Cuffs (254123) | 10.9 |  |  |  | 10.9 | 10.6 | 10.9 | guide |  |
| 39 | Magister's Bindings (16683) | 5.1 |  |  | 5.1 | 10.2 | 9.8 | 10.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Runic Leather Bracers (15092) | 10.1 |  |  |  | 10.1 | 9.7 | 10.1 | guide |  |
| 42 | Wildheart Bracers (16714) | 4.8 |  |  | 5.1 | 10.0 | 9.7 | 10.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Feralheart Bindings (226782) | 6.5 |  |  | 3.3 | 9.8 | 9.5 | 9.8 | set partner |  |
| 44 | Devout Bracers (16697) | 4.7 |  |  | 5.1 | 9.8 | 9.6 | 9.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Blackmist Armguards (12966) | 0.0 |  |  |  | 0.0 | 8.0 | 0.0 | guide |  |
| 59 | Sacred Bangle (260183) | 6.9 |  |  |  | 6.9 | 6.7 | 6.9 | guide |  |
| 65 | Feralheart Bands (226788) | 1.4 |  |  | 3.3 | 4.7 | 4.5 | 4.7 | set partner |  |
| 68 | Feralheart Wristguards (226796) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 87 | Shadowcraft Bracers (16710) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Malefic Bracers (18700) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 101 | Bands of the Abyss (278435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## hands (47 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 35.6 |  |  |  | 35.6 | 34.1 | 35.6 | top, current |  |
| 2 | Songwood Grasps (278941) | 20.0 |  |  |  | 20.0 | 33.8 | 20.0 | top |  |
| 3 | Grips of Influence (278552) | 29.8 |  |  |  | 29.8 | 28.4 | 29.8 | top |  |
| 4 | Grovekeeper Grips (281003) | 22.1 |  |  | 5.9 | 28.0 | 27.3 | 28.0 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Gloves of Unbound Thought (279485) | 26.3 |  |  |  | 26.3 | 25.1 | 26.3 | top |  |
| 6 | Grovekeeper Grips (273885) | 19.2 |  |  | 5.9 | 25.2 | 24.6 | 25.2 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 7 | Grips of Tortured Worlds (278923) | 24.7 |  |  |  | 24.7 | 23.4 | 24.7 | top |  |
| 8 | Sandworm Skin Gloves (20716) | 23.9 |  |  |  | 23.9 | 23.2 | 23.9 | top |  |
| 9 | Feralheart Hands (226777) | 18.2 |  |  | 3.3 | 21.5 | 20.9 | 21.5 | top, guide |  |
| 10 | Master's Gloves of Magic (10251, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top, guide |  |
| 11 | Adventurer's Gloves of Magic (10260, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top |  |
| 12 | Eternal Gloves of Magic (14333, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top |  |
| 13 | Supreme Gloves of Magic (15438, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top, guide |  |
| 14 | Hands of Power (13253) | 21.1 |  |  |  | 21.1 | 20.4 | 21.1 | top, guide |  |
| 15 | High Councillor's Gloves of Magic (10140, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 16 | Mighty Gauntlets of Magic (10149, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 17 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 18 | Grand Gauntlets of Magic (15192, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 19 | Elegant Gloves of Magic (10214, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 20 | Nightshade Gloves of Magic (10225, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 21 | Celestial Handwraps of Magic (14314, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 22 | Peerless Gloves of Magic (15429, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 23 | Earth Warder's Gloves (21318) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 24 | Gloves of Flourishing Grace (278407) | 18.6 |  |  |  | 18.6 | 17.6 | 18.6 | top |  |
| 25 | Grovekeeper Handguards (280965) | 16.3 |  |  | 1.9 | 18.2 | 17.3 | 18.2 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 28 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 30 | Slaghide Gauntlets of Arcane Wrath (13258, suffix 1820) | 17.4 |  |  |  | 17.4 | 16.9 | 17.4 | guide |  |
| 31 | Compound Gloves (287018) | 9.4 |  |  |  | 9.4 | 17.2 | 9.4 | guide |  |
| 41 | Grovekeeper Handguards (273893) | 14.1 |  |  | 1.9 | 16.1 | 15.3 | 16.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Withering Grips (280064) | 15.5 |  |  |  | 15.5 | 15.0 | 15.5 | guide |  |
| 44 | Stormshroud Gloves (21278) | 7.9 |  |  |  | 7.9 | 15.3 | 7.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 46 | Dreadmist Wraps (16705) | 1.4 |  |  | 5.1 | 6.5 | 14.4 | 6.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Magister's Gloves (16684) | 8.1 |  |  | 5.1 | 13.3 | 12.9 | 13.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Ogreseer Fists (11665) | 12.7 |  |  |  | 12.7 | 12.2 | 12.7 | guide |  |
| 53 | Feralheart Gauntlets (226784) | 8.5 |  |  | 3.3 | 11.8 | 11.5 | 11.8 | set partner |  |
| 60 | Devout Gloves (16692) | 5.8 |  |  | 5.1 | 11.0 | 10.7 | 11.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Wildheart Gloves (16717) | 4.8 |  |  | 5.1 | 10.0 | 9.7 | 10.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Feralheart Fists (226793) | 1.5 |  |  | 3.3 | 4.8 | 4.7 | 4.8 | set partner |  |
| 89 | Godhunter Grips (278390) | 0.0 |  |  |  | 0.0 | 4.0 | 0.0 | conditional |  |
| 92 | Feralheart Grips (226802) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 96 | Grovekeeper Mitts (280997) | 2.0 |  |  |  | 2.0 | 1.8 | 2.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 102 | Grovekeeper Mitts (273889) | 1.7 |  |  |  | 1.7 | 1.5 | 1.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 120 | Shadowcraft Gloves (16712) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 123 | Cadaverous Gloves (14640) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 138 | Grovekeeper Gauntlets (273897) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 140 | Vaelorian's Clutches (278264) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 143 | Grovekeeper Gauntlets (280991) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## waist (40 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of the Archmage (18405) | 27.4 |  |  |  | 27.4 | 26.3 | 27.4 | top, guide | yes |
| 2 | Wildkeeper's Cord (278204) | 15.4 |  |  |  | 15.4 | 26.8 | 15.4 | top, current |  |
| 3 | Defiler's Cloth Girdle (20163) | 20.8 |  |  | 2.6 | 23.3 | 22.5 | 23.3 | top |  |
| 4 | Cincture of Possession (278428) | 23.0 |  |  |  | 23.0 | 21.9 | 23.0 | top |  |
| 5 | Feralheart Sash (226772) | 19.4 |  |  | 3.3 | 22.7 | 21.8 | 22.7 | top, guide |  |
| 6 | Webwoven Sash (278659) | 13.5 |  |  |  | 13.5 | 21.0 | 13.5 | top, conditional |  |
| 7 | High Councillor's Sash of Magic (10144, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 8 | Master's Belt of Magic (10255, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top, guide |  |
| 9 | Adventurer's Belt of Magic (10259, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 10 | Eternal Cord of Magic (14337, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 11 | Supreme Sash of Magic (15434, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 12 | Belt of Restorative Gales (278272) | 19.4 |  |  |  | 19.4 | 18.8 | 19.4 | top |  |
| 13 | Ban'thok Sash (11662) | 11.8 |  |  |  | 11.8 | 19.4 | 11.8 | top, guide |  |
| 14 | Defiance Waistcord (278986) | 19.1 |  |  |  | 19.1 | 18.2 | 19.1 | top |  |
| 15 | Mighty Girdle of Magic (10145, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 16 | Elegant Belt of Magic (10216, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 17 | Nightshade Girdle of Magic (10221, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 18 | Resplendent Belt of Magic (14327, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 19 | Bonecaster's Belt of Magic (14304, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 20 | Celestial Belt of Magic (14309, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 21 | Grand Belt of Magic (15191, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 22 | Peerless Belt of Magic (15428, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 23 | Elunite Cord (272401) | 17.3 |  |  |  | 17.3 | 16.7 | 17.3 | top, guide |  |
| 24 | Moonsplitter Cord (278308) | 9.8 |  |  |  | 9.8 | 17.1 | 9.8 | top |  |
| 25 | Councillor's Sash of Magic (10103, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 27 | Mystical Belt of Magic (10180, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 28 | Swashbuckler's Belt of Magic (10190, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 29 | Praetorian Girdle of Magic (15180, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 30 | Jadefire Belt of Magic (15388, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 32 | Dreadmist Belt (16702) | 11.4 |  |  | 5.1 | 16.5 | 16.0 | 16.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Girdle of Insight (18504) | 16.3 |  |  |  | 16.3 | 15.7 | 16.3 | guide |  |
| 37 | Magister's Belt (16685) | 10.7 |  |  | 5.1 | 15.8 | 15.3 | 15.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Crystallized Girdle (12606) | 14.0 |  |  |  | 14.0 | 13.5 | 14.0 | guide |  |
| 48 | Devout Belt (16696) | 6.5 |  |  | 5.1 | 11.6 | 11.2 | 11.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Feralheart Cord (226780) | 8.0 |  |  | 3.3 | 11.3 | 10.9 | 11.3 | set partner |  |
| 53 | Wildheart Belt (16716) | 6.0 |  |  | 5.1 | 11.1 | 10.8 | 11.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Feralheart Girdle (226789) | 1.7 |  |  | 3.3 | 5.0 | 10.4 | 5.0 | set partner |  |
| 79 | Feralheart Waistguard (226797) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 96 | Shadowcraft Belt (16713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Cadaverous Belt (14636) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |

## legs (45 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Miststalker Leggings (278414) | 48.4 |  |  |  | 48.4 | 46.4 | 48.4 | top, current |  |
| 2 | Ironfeather Leggings (252486) | 43.1 |  |  |  | 43.1 | 41.6 | 43.1 | top, guide |  |
| 3 | Dreadspun Legwraps (278934) | 27.4 |  |  |  | 27.4 | 38.2 | 27.4 | top |  |
| 4 | Wildweave Pants (278389) | 26.3 |  |  |  | 26.3 | 38.2 | 26.3 | top |  |
| 5 | Moonscribe Trousers (278520) | 27.1 |  |  |  | 27.1 | 34.1 | 27.1 | top |  |
| 6 | Cabochon-Stitched Leggings (278663) | 33.8 |  |  |  | 33.8 | 32.5 | 33.8 | top |  |
| 7 | Grovekeeper Trousers (281001) | 23.0 |  |  | 5.9 | 29.0 | 28.2 | 29.0 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | High Councillor's Pants of Magic (10141, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 9 | Mighty Leggings of Magic (10152, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top, guide |  |
| 10 | Master's Leggings of Magic (10252, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top, guide |  |
| 11 | Adventurer's Legguards of Magic (10262, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 12 | Eternal Sarong of Magic (14334, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 13 | Supreme Leggings of Magic (15440, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.6 | 28.2 | top |  |
| 14 | Skyshroud Leggings (13170) | 27.5 |  |  |  | 27.5 | 26.7 | 27.5 | top, guide |  |
| 15 | Elegant Leggings of Magic (10217, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top, guide |  |
| 16 | Nightshade Leggings of Magic (10227, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 17 | Grand Legguards of Magic (15194, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 18 | Feralheart Kilt (226779) | 23.8 |  |  | 3.3 | 27.1 | 26.4 | 27.1 | top, guide |  |
| 19 | Outrider's Silk Leggings (22747) | 26.8 |  |  |  | 26.8 | 26.0 | 26.8 | top |  |
| 20 | Grovekeeper Trousers (273884) | 20.9 |  |  | 5.9 | 26.8 | 26.1 | 26.8 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Leggings of Arcana (12756) | 26.2 |  |  |  | 26.2 | 25.3 | 26.2 | top |  |
| 22 | Celestial Kilt of Magic (14315, suffix 990537) | 25.7 |  |  |  | 25.7 | 25.0 | 25.7 | top |  |
| 23 | Resplendent Sarong of Magic (14324, suffix 990537) | 25.7 |  |  |  | 25.7 | 25.0 | 25.7 | top |  |
| 24 | Peerless Leggings of Magic (15431, suffix 990537) | 25.7 |  |  |  | 25.7 | 25.0 | 25.7 | top |  |
| 27 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top |  |
| 41 | Luminary Kilt (11823) | 21.9 |  |  |  | 21.9 | 21.1 | 21.9 | guide |  |
| 47 | The Postmaster's Trousers (13389) | 14.2 |  |  | 6.6 | 20.7 | 20.2 | 20.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 49 | Magister's Leggings (16687) | 8.3 |  |  | 5.1 | 13.4 | 20.2 | 13.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Dreadmist Leggings (16699) | 12.4 |  |  | 5.1 | 17.6 | 17.1 | 17.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Grovekeeper Legguards (280971) | 14.5 |  |  | 1.9 | 16.4 | 15.8 | 16.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 65 | Stormshroud Pants (15057) | 15.8 |  |  |  | 15.8 | 14.7 | 15.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 66 | Ghostloom Leggings (14545) | 15.6 |  |  |  | 15.6 | 15.0 | 15.6 | guide |  |
| 70 | Feralheart Pants (226787) | 11.0 |  |  | 3.3 | 14.3 | 13.8 | 14.3 | set partner |  |
| 71 | Devout Skirt (16694) | 9.2 |  |  | 5.1 | 14.3 | 13.9 | 14.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Grovekeeper Legguards (273892) | 12.3 |  |  | 1.9 | 14.2 | 13.7 | 14.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 73 | Wildheart Kilt (16719) | 9.0 |  |  | 5.1 | 14.1 | 13.7 | 14.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Defias Enforcer's Legguards (276746) | 0.0 |  |  |  | 0.0 | 8.0 | 0.0 | unvalued: set not in the sim |  |
| 107 | Feralheart Trousers (226791) | 1.8 |  |  | 3.3 | 5.1 | 4.9 | 5.1 | set partner |  |
| 108 | Feralheart Legguards (226799) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 110 | Grovekeeper Kilt (280995) | 2.7 |  |  |  | 2.7 | 2.5 | 2.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 113 | Grovekeeper Kilt (273888) | 2.4 |  |  |  | 2.4 | 2.2 | 2.4 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 125 | Shadowcraft Pants (16709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Cadaverous Leggings (14638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 147 | Grovekeeper Leggings (273896) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 151 | Grovekeeper Leggings (280989) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## feet (47 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 14.3 |  |  |  | 14.3 | 28.9 | 14.3 | top, current |  |
| 2 | Grovekeeper Stompers (281002) | 15.0 |  |  | 5.9 | 20.9 | 28.4 | 20.9 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Footpads of Secret Trysts (278966) | 25.7 |  |  |  | 25.7 | 24.6 | 25.7 | top |  |
| 4 | Grovekeeper Stompers (273887) | 13.0 |  |  | 5.9 | 18.9 | 25.6 | 18.9 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Feralheart Galoshes (226774) | 21.3 |  |  | 3.3 | 24.6 | 23.9 | 24.6 | top, guide |  |
| 6 | Master's Boots of Magic (10247, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top |  |
| 7 | Supreme Shoes of Magic (15435, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.9 | 21.4 | top, guide |  |
| 8 | Footpads of Final Judgment (278976) | 20.8 |  |  |  | 20.8 | 20.1 | 20.8 | top, conditional |  |
| 9 | Waterspout Boots (18322) | 20.0 |  |  |  | 20.0 | 19.5 | 20.0 | top, guide |  |
| 10 | High Councillor's Boots of Magic (10137, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 11 | Mighty Boots of Magic (10146, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 12 | Adventurer's Boots of Magic (10257, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 13 | Eternal Boots of Magic (14329, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 14 | Grand Boots of Magic (15189, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 15 | Omnicast Boots (11822) | 18.9 |  |  |  | 18.9 | 18.3 | 18.9 | top, guide |  |
| 16 | Venomspew Footpads (275606) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 17 | Bileblister Boots (275612) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top, guide |  |
| 18 | Elegant Boots of Magic (10211, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 19 | Nightshade Boots of Magic (10222, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 20 | Celestial Slippers of Magic (14310, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 21 | Resplendent Boots of Magic (14319, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 22 | Peerless Boots of Magic (15426, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top |  |
| 23 | Footwraps of the Fallen Watch (278254) | 18.4 |  |  |  | 18.4 | 17.8 | 18.4 | top, conditional |  |
| 24 | Footwraps of Serenity (278455) | 18.1 |  |  |  | 18.1 | 17.2 | 18.1 | top |  |
| 25 | Councillor's Boots of Magic (10095, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 27 | Praetorian Boots of Magic (15181, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 34 | The Postmaster's Treads (13391) | 10.0 |  |  | 6.6 | 16.5 | 16.1 | 16.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 41 | Magister's Boots (16682) | 9.8 |  |  | 5.1 | 15.0 | 14.6 | 15.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Grovekeeper Boots (280967) | 12.2 |  |  | 1.9 | 14.1 | 13.6 | 14.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Defiler's Cloth Boots (20159) | 11.5 |  |  | 2.6 | 14.1 | 13.7 | 14.1 | set partner |  |
| 46 | Dreadmist Sandals (16704) | 8.8 |  |  | 5.1 | 13.9 | 13.6 | 13.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Kayser's Boots of Precision (22231) | 6.1 |  |  |  | 6.1 | 13.8 | 6.1 | guide |  |
| 54 | Grovekeeper Boots (273895) | 10.0 |  |  | 1.9 | 12.0 | 11.5 | 12.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Stormcloth Boots (10039) | 11.5 |  |  |  | 11.5 | 11.3 | 11.5 | unvalued: set not in the sim |  |
| 56 | Feralheart Sandals (226781) | 8.0 |  |  | 3.3 | 11.3 | 10.9 | 11.3 | set partner |  |
| 59 | Devout Sandals (16691) | 5.0 |  |  | 5.1 | 10.1 | 9.8 | 10.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Wildheart Boots (16715) | 4.8 |  |  | 5.1 | 9.9 | 9.7 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Stillwater Striders (278930) | 7.9 |  |  |  | 7.9 | 7.4 | 7.9 | conditional |  |
| 83 | Grovekeeper Treads (280990) | 0.0 |  |  |  | 0.0 | 6.4 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 85 | Grovekeeper Treads (273899) | 0.0 |  |  |  | 0.0 | 5.6 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 86 | Feralheart Walkers (226794) | 1.8 |  |  | 3.3 | 5.1 | 4.9 | 5.1 | set partner |  |
| 89 | Feralheart Treads (226803) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 90 | Shadowcraft Boots (16711) | 0.0 |  |  |  | 0.0 | 2.4 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Grovekeeper Sandals (280996) | 1.2 |  |  |  | 1.2 | 1.1 | 1.2 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 104 | Grovekeeper Sandals (273891) | 1.1 |  |  |  | 1.1 | 1.0 | 1.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 122 | Cadaverous Walkers (14641) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 146 | Defias Enforcer's Prowlers (287021) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (34 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 19.7 |  |  |  | 19.7 | 28.5 | 19.7 | top, current |  |
| 2 | Warden's Signet of Brilliance (275982) | 23.3 |  |  |  | 23.3 | 22.4 | 23.3 | top, guide |  |
| 3 | Band of the Bound Wyrm (278395) | 12.8 |  |  |  | 12.8 | 22.9 | 12.8 | top, current |  |
| 4 | Paradox Band (279499) | 20.8 |  |  |  | 20.8 | 20.1 | 20.8 | top |  |
| 5 | Watcher's Signet of Brilliance (275977) | 20.7 |  |  |  | 20.7 | 19.9 | 20.7 | top |  |
| 6 | Eye of Orgrimmar (12545) | 19.5 |  |  |  | 19.5 | 18.9 | 19.5 | top, guide |  |
| 7 | Rune Band of Wizardry (22339) | 11.1 |  |  |  | 11.1 | 18.8 | 11.1 | top, guide |  |
| 8 | The Postmaster's Seal (13392) | 11.6 |  |  | 6.6 | 18.2 | 17.8 | 18.2 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 9 | Ring of Violet Diamonds (278921) | 17.8 |  |  |  | 17.8 | 17.2 | 17.8 | top |  |
| 10 | Channeler's Ring (272406) | 9.8 |  |  |  | 9.8 | 17.4 | 9.8 | top, guide |  |
| 11 | Don Mauricio's Band of Domination (22433) | 17.3 |  |  |  | 17.3 | 16.6 | 17.3 | top, guide |  |
| 12 | Maiden's Circle (13001) | 16.5 |  |  |  | 16.5 | 16.0 | 16.5 | top, guide |  |
| 13 | Tracker's Signet of Brilliance (275973) | 16.4 |  |  |  | 16.4 | 15.7 | 16.4 | top |  |
| 14 | Don Rodrigo's Band (21563) | 15.6 |  |  |  | 15.6 | 14.5 | 15.6 | top |  |
| 15 | Dragonslayer's Signet (18403) | 15.5 |  |  |  | 15.5 | 14.7 | 15.5 | top |  |
| 16 | Don Julio's Band (19325) | 7.9 |  |  |  | 7.9 | 15.3 | 7.9 | top, guide |  |
| 17 | Initiate's Signet of Brilliance (275969) | 14.7 |  |  |  | 14.7 | 14.0 | 14.7 | top |  |
| 18 | Jereman's Bauble (275738) | 14.5 |  |  |  | 14.5 | 14.0 | 14.5 | top, guide |  |
| 19 | Band of the Damned (276073) | 14.5 |  |  |  | 14.5 | 14.0 | 14.5 | top, guide |  |
| 20 | Ring of Last Light (278311) | 7.9 |  |  |  | 7.9 | 13.8 | 7.9 | top |  |
| 21 | Nighthunt Signet (278547) | 13.2 |  |  |  | 13.2 | 12.8 | 13.2 | top |  |
| 22 | Astraea's Promise (278498) | 12.8 |  |  |  | 12.8 | 12.4 | 12.8 | top |  |
| 23 | Band of Fallen Ambition (280212) | 0.0 |  |  |  | 0.0 | 12.8 | 0.0 | top |  |
| 24 | Ring of Feral Hunger (279512) | 12.6 |  |  |  | 12.6 | 12.2 | 12.6 | top |  |
| 25 | Darkened Apotheosis Signet (280213) | 12.5 |  |  |  | 12.5 | 12.1 | 12.5 | top |  |
| 26 | Advisor's Ring (19518) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 28 | Blood of the Martyr (17045) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 29 | Deep Rooted Ring (19109) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 30 | Fordring's Seal (16058) | 11.2 |  |  |  | 11.2 | 10.8 | 11.2 | top |  |
| 31 | Warden's Signet of Resolve (275983) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 37 | Ring of Demonic Guile (18314) | 1.5 |  |  |  | 1.5 | 9.4 | 1.5 | guide |  |
| 38 | Loop of Lingering Echoes (278433) | 9.2 |  |  |  | 9.2 | 8.6 | 9.2 | conditional |  |
| 43 | Runed Ring of Intellect (862, suffix 214) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (73 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.0 | 9.9 |  |  | 9.9 | 19.5 | 9.9 | top, current |  |
| 2 | Weakness Analyzer (272438) | 15.4 | 1.1 |  |  | 16.5 | 16.2 | 16.5 | top, current |  |
| 3 | Briarwood Reed (12930) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top, guide |  |
| 4 | Blackhand's Breadth (13965) | 7.9 | 4.4 |  |  | 12.3 | 11.8 | 12.3 | top, conditional |  |
| 5 | Cannonball Runner (13382) | 0.0 | 7.3 |  |  | 7.3 | 11.3 | 7.3 | top, conditional |  |
| 6 | Jewel of the Guard Captain (270225) | 10.8 |  |  |  | 10.8 | 10.4 | 10.8 | top, guide |  |
| 7 | Infernal Lasso (219345) | 6.8 | 3.7 |  |  | 10.5 | 10.3 | 10.5 | top, guide |  |
| 8 | Bolt's Charged Eyeball (280032) | 0.0 | 10.5 |  |  | 10.5 | 10.5 | 10.5 | top, conditional |  |
| 9 | Chained Essence of Eranikus (10455) | 0.0 | 10.1 |  |  | 10.1 | 10.1 | 10.1 | top, conditional |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 9.6 |  |  | 9.6 | 9.6 | 9.6 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top, guide |  |
| 12 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 8.8 | 0.0 | top, conditional |  |
| 13 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 8.0 | 0.0 | top, guide |  |
| 14 | Eye of the Beast (13968) | 7.9 |  |  |  | 7.9 | 7.4 | 7.9 | top, guide |  |
| 15 | Serenity Field (272439) | 6.0 | 0.0 |  |  | 6.0 | 5.9 | 6.0 | top |  |
| 16 | Royal Seal of Eldre'Thalas (18470) | 6.0 |  |  |  | 6.0 | 5.8 | 6.0 | top |  |
| 17 | Rune of the Guard Captain (19120) | 0.0 |  |  |  | 0.0 | 5.6 | 0.0 | top, guide |  |
| 18 | Uther's Strength (11302) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 4.6 |  |  | 4.6 | 4.6 | 4.6 | top, conditional |  |
| 20 | Second Wind (11819) | 4.3 | 0.0 |  |  | 4.3 | 4.2 | 4.3 | top, conditional |  |
| 21 | Barov Peasant Caller (14022) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | top |  |
| 22 | Everlook Delivery Bot (274760) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | top |  |
| 23 | Inverted Stopwatch (278975) | 2.9 |  |  |  | 2.9 | 1.8 | 2.9 | top |  |
| 24 | Everlook Pathcarver (274759) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | top |  |
| 25 | Linken's Boomerang (11905) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | top |  |
| 26 | Adaptive Combat Assistant (272437) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | top |  |
| 27 | Scalding Flamehoof (280074) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | top |  |
| 28 | Golden Banana (270226) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | top, conditional |  |
| 31 | Burst of Knowledge (11832) | 0.0 | -0.0 |  |  | 0.0 | -0.0 | 0.0 | guide |  |
| 34 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 48 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 50 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 70 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 82 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 100 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 110 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 112 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 115 | Flamebreak Talisman (280071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 116 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## mainhand (56 of 919 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 102.5 | 2.7 |  |  | 105.1 | 101.8 | 105.1 | top, top two-hand, conditional |  |
| 2 | Key to the Kingdom (228166) | 102.9 |  |  |  | 102.9 | 99.5 | 102.9 | top, top two-hand |  |
| 3 | Ironbark Staff (20220) | 93.3 |  |  |  | 93.3 | 90.3 | 93.3 | top, top two-hand, guide |  |
| 4 | Parallax (278671) | 91.5 |  |  |  | 91.5 | 87.6 | 91.5 | top, top two-hand |  |
| 5 | Bandalar's Grasp (278209) | 83.8 |  |  |  | 83.8 | 90.6 | 83.8 | top, top one-hand, current | yes |
| 6 | The Tangleclaw (278668) | 89.7 |  |  |  | 89.7 | 87.2 | 89.7 | top, top one-hand, conditional |  |
| 7 | Astralthorn Dagger (278454) | 88.5 |  |  |  | 88.5 | 86.1 | 88.5 | top, top one-hand |  |
| 8 | Dream's Divide (279513) | 78.0 |  |  |  | 78.0 | 84.1 | 78.0 | top, top one-hand |  |
| 9 | Mindfang (20214) | 83.2 |  |  |  | 83.2 | 80.8 | 83.2 | top, top one-hand |  |
| 10 | Headmaster's Charge (13937) | 77.0 | 3.3 |  |  | 80.3 | 78.4 | 80.3 | top, top two-hand, guide |  |
| 11 | Hand of Edward the Odd (2243) | 79.0 |  |  |  | 79.0 | 76.9 | 79.0 | top, top one-hand, guide |  |
| 12 | Nanaya's Control Spire (280023) | 73.7 |  |  |  | 73.7 | 71.3 | 73.7 | top, top two-hand, guide |  |
| 13 | Rod of the Ogre Magi (18534) | 72.5 |  |  |  | 72.5 | 70.2 | 72.5 | top, top two-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 71.4 |  |  |  | 71.4 | 69.1 | 71.4 | top, top two-hand, guide |  |
| 15 | Lord Valthalak's Staff of Command (22335) | 64.8 |  |  |  | 64.8 | 71.0 | 64.8 | top, top two-hand, guide |  |
| 16 | Staff of Sorrow (280082) | 58.8 |  |  |  | 58.8 | 69.1 | 58.8 | top, top two-hand, guide |  |
| 17 | Witchblade (13964) | 69.0 |  |  |  | 69.0 | 67.0 | 69.0 | top, top one-hand, guide |  |
| 18 | Gallowsbough (278664) | 68.8 |  |  |  | 68.8 | 66.4 | 68.8 | top, top two-hand |  |
| 19 | Hand of the Zealous (276397) | 68.5 |  |  |  | 68.5 | 66.3 | 68.5 | top, top two-hand, guide |  |
| 20 | Whiteout Staff (19101) | 67.1 |  |  |  | 67.1 | 65.2 | 67.1 | top, top two-hand, guide |  |
| 21 | Grove Subjugator's Blade (287034) | 66.0 |  |  |  | 66.0 | 64.1 | 66.0 | top, top one-hand, guide |  |
| 22 | Mastersmith's Hammer (18048) | 58.2 |  |  |  | 58.2 | 64.8 | 58.2 | top, top one-hand, guide |  |
| 23 | Trindlehaven Staff (13161) | 63.7 |  |  |  | 63.7 | 61.9 | 63.7 | top |  |
| 24 | Darkspear Insurgent's Spellblade (272083) | 63.3 |  |  |  | 63.3 | 61.6 | 63.3 | top, top one-hand |  |
| 25 | Kindling Stave (11750) | 61.0 |  |  |  | 61.0 | 59.1 | 61.0 | top |  |
| 26 | Dancing Sliver (15854) | 60.0 |  |  |  | 60.0 | 58.4 | 60.0 | top |  |
| 27 | Wisepaw Totem (274420) | 59.9 |  |  |  | 59.9 | 58.3 | 59.9 | top |  |
| 28 | Elderwild Construction Hammer (281586) | 59.7 |  |  |  | 59.7 | 58.1 | 59.7 | top one-hand |  |
| 29 | Blade of Eternal Darkness (17780) | 53.0 | 5.9 |  |  | 58.9 | 57.7 | 58.9 | top one-hand, guide |  |
| 30 | Energetic Rod (18321) | 58.9 |  |  |  | 58.9 | 57.5 | 58.9 | top one-hand, guide |  |
| 32 | Spire of the Stoneshaper (12532) | 57.3 |  |  |  | 57.3 | 55.8 | 57.3 | unvalued: unmodelled use |  |
| 85 | Impervious Giant (11921) | 11.8 |  |  |  | 11.8 | 19.0 | 11.8 | guide |  |
| 90 | The Unstoppable Force (19323) | 15.8 |  |  |  | 15.8 | 14.7 | 15.8 | unvalued: unmodelled chance on hit |  |
| 94 | Secare'alas, Edge of Shattering Skies (278461) | 0.0 |  |  |  | 0.0 | 10.4 | 0.0 | conditional |  |
| 100 | Bonecrusher (18420) | 7.9 |  |  |  | 7.9 | 7.4 | 7.9 | conditional |  |
| 109 | Deepscar Knucklebreaker (278555) | 3.9 |  |  |  | 3.9 | 3.7 | 3.9 | conditional |  |
| 113 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 2.6 | 2.6 | 2.6 | 2.6 | set partner |  |
| 134 | Fist of Stone (17733) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 140 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 142 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 148 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 149 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 152 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 155 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 164 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 165 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 170 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 172 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 177 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 178 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 187 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 204 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 205 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 241 | Lightcrest Hammer (276419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 243 | Beastbreaker (278222) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 249 | Abysswalker Greathammer (280206) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## offhand (31 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 20.1 | 16.4 |  |  | 36.5 | 35.9 | 36.5 | top, current |  |
| 2 | Therazane's Touch (19315) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top, guide |  |
| 3 | Book of the Dead (13353) | 2.3 | 16.4 |  |  | 18.7 | 18.5 | 18.7 | top |  |
| 4 | Obsidian Bauble (18316) | 18.1 |  |  |  | 18.1 | 17.4 | 18.1 | top, guide |  |
| 5 | Spirit of Aquementas (11904) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top, guide |  |
| 6 | Tome of Arcane Domination (19308) | 17.4 |  |  |  | 17.4 | 16.9 | 17.4 | top, guide |  |
| 7 | Tome of the Lost (22253) | 16.5 |  |  |  | 16.5 | 16.0 | 16.5 | top, guide |  |
| 8 | High Councillor's Scepter of Magic (15941, suffix 990400) | 16.3 |  |  |  | 16.3 | 15.9 | 16.3 | top |  |
| 9 | Master's Rod of Magic (15942, suffix 990400) | 16.3 |  |  |  | 16.3 | 15.9 | 16.3 | top |  |
| 10 | Eternal Rod of Magic (15989, suffix 990400) | 16.3 |  |  |  | 16.3 | 15.9 | 16.3 | top |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 15 | Mystical Orb of Magic (15938, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 16 | Councillor's Scepter of Magic (15939, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 17 | Opulent Scepter of Magic (15984, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 18 | Arachnidian Branch of Magic (15985, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top |  |
| 19 | Abjurer's Crystal of Magic (9944, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 20 | Duskwoven Branch of Magic (15936, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 21 | Scepter of Interminable Focus (22329) | 9.1 |  |  |  | 9.1 | 12.5 | 9.1 | top, guide |  |
| 22 | Gossamer Rod of Magic (7557, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 23 | Bloodwoven Rod of Magic (15982, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 24 | Gaea's Scepter of Magic (15983, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 25 | Drakestone of Arcane Wrath (10796, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 26 | Glowing Black Orb (20694) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 30 | Milli's Lexicon (18536) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | guide |  |
| 37 | Penelope's Rose (15805) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | guide |  |
| 45 | Testament of Hope (13315) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | unvalued: unmodelled use |  |
| 56 | Lapidis Tankard of Tidesippe (4696) | 0.8 |  |  |  | 0.8 | 0.7 | 0.8 | guide: unmodelled use |  |
| 65 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Wild Court (278460) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | top, current |  |
| 2 | Swarming Idol (272430) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | top, guide |  |
| 3 | Idol of the Moon (23197) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | top, guide |  |
| 4 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Enraged Idol (272428) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, conditional |  |
| 11 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of the Ursine Twins (279251) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


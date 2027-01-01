# Shortlist: balance

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `61d67c4a7aae7ac4ef0b`, in 28s. Each slot keeps the top 25 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 17.6% (above 17% spell hit).

Final set: spell hit 16.1% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 7.7744, SpellPenetration 1.5553, SpellPower 0.8642, SpellDamage 0.8642, SpellHaste 0.7421, ArcanePower 0.5671
- below 17% spell hit: Hit 8.3760, Crit 7.3150, SpellPenetration 1.5075, SpellPower 0.8423, SpellDamage 0.8423, SpellHaste 0.6606
- above 17% spell hit: Crit 7.7744, SpellPenetration 1.5553, SpellPower 0.8642, SpellDamage 0.8642, SpellHaste 0.7421, ArcanePower 0.5671

## head (46 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 34.6 |  |  |  | 34.6 | 48.9 | 34.6 | top, current |  |
| 2 | Crown of the Hollow Queen (278615) | 32.2 |  |  |  | 32.2 | 39.9 | 32.2 | top |  |
| 3 | Spellweaver's Turban (22267) | 28.5 |  |  |  | 28.5 | 36.2 | 28.5 | top, guide |  |
| 4 | Feralheart Cowl (226773) | 32.8 |  |  | 3.3 | 36.1 | 35.2 | 36.1 | top, guide |  |
| 5 | Grovekeeper Cowl (280998) | 19.4 |  |  | 5.6 | 25.0 | 33.1 | 25.0 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Tempestwing Circlet (278280) | 32.8 |  |  |  | 32.8 | 31.9 | 32.8 | top |  |
| 7 | Circlet of Preserved Moments (278940) | 28.7 |  |  |  | 28.7 | 28.2 | 28.7 | top |  |
| 8 | Master's Hat of Magic (10250, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top, guide |  |
| 9 | Adventurer's Bandana of Magic (10261, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 10 | Eternal Crown of Magic (14332, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 11 | Supreme Crown of Magic (15439, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 12 | High Councillor's Circlet of Magic (10139, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 13 | Mighty Helmet of Magic (10150, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 14 | Nightshade Helmet of Magic (10226, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 15 | Celestial Crown of Magic (14312, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 16 | Resplendent Circlet of Magic (14322, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 17 | Grand Crown of Magic (15193, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 18 | Crimson Felt Hat (18727) | 27.3 |  |  |  | 27.3 | 26.8 | 27.3 | top, guide |  |
| 19 | Hood of Twisted Renewal (278247) | 27.3 |  |  |  | 27.3 | 26.3 | 27.3 | top |  |
| 20 | Elegant Circlet of Magic (10219, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.3 | 25.9 | top |  |
| 21 | Bonecaster's Crown of Magic (14307, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.3 | 25.9 | top |  |
| 22 | Peerless Headband of Magic (15430, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.3 | 25.9 | top |  |
| 23 | Councillor's Circlet of Magic (10097, suffix 990527) | 25.1 |  |  |  | 25.1 | 24.4 | 25.1 | top |  |
| 24 | Wanderer's Hat of Magic (10111, suffix 990527) | 25.1 |  |  |  | 25.1 | 24.4 | 25.1 | top |  |
| 25 | Praetorian Coif of Magic (15185, suffix 990527) | 25.1 |  |  |  | 25.1 | 24.4 | 25.1 | top |  |
| 30 | Living Crown (252561) | 24.1 |  |  |  | 24.1 | 23.7 | 24.1 | guide |  |
| 31 | Mask of the Unforgiven (13404) | 7.8 |  |  |  | 7.8 | 24.1 | 7.8 | guide |  |
| 34 | The Postmaster's Band (13390) | 16.4 |  |  | 6.6 | 23.1 | 22.9 | 23.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 35 | Feralheart Headdress (226786) | 19.7 |  |  | 3.3 | 23.0 | 22.4 | 23.0 | set partner |  |
| 40 | Soothsayer's Headdress (17740) | 22.0 |  |  |  | 22.0 | 21.6 | 22.0 | guide |  |
| 41 | Helm of the New Moon (22407) | 21.8 |  |  |  | 21.8 | 21.4 | 21.8 | guide |  |
| 46 | Ragnar's Favorite Hat (270123) | 17.3 |  |  |  | 17.3 | 21.0 | 17.3 | guide |  |
| 47 | Dreadmist Mask (16698) | 15.3 |  |  | 5.2 | 20.5 | 20.4 | 20.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Magister's Crown (16686) | 13.7 |  |  | 5.2 | 18.8 | 18.8 | 18.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Devout Crown (16693) | 9.4 |  |  | 5.2 | 14.6 | 14.6 | 14.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Grovekeeper Cover (280977) | 12.1 |  |  | 2.0 | 14.0 | 13.9 | 14.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 68 | Feralheart Cap (226792) | 9.7 |  |  | 3.3 | 13.0 | 12.7 | 13.0 | set partner |  |
| 72 | Wildheart Cowl (16720) | 7.1 |  |  | 5.2 | 12.3 | 12.4 | 12.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Stormrage Cover (16900) | 4.4 |  |  |  | 4.4 | 4.6 | 4.4 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Feralheart Faceguard (226801) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 95 | Grovekeeper Antlers (280992) | 2.8 |  |  |  | 2.8 | 2.9 | 2.8 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 113 | Shadowcraft Cap (16707) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 121 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 129 | Grovekeeper Headdress (280986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 132 | Defias Enforcer's Mask (287019) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (32 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 24.2 |  |  |  | 24.2 | 32.8 | 24.2 | top, current |  |
| 2 | Shockseed Amulet (278546) | 25.4 |  |  |  | 25.4 | 24.5 | 25.4 | top |  |
| 3 | Orb of the Darkmoon (19426) | 19.0 |  |  |  | 19.0 | 18.6 | 19.0 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 8.9 |  |  |  | 8.9 | 17.1 | 8.9 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 7.8 |  |  |  | 7.8 | 15.7 | 7.8 | top |  |
| 6 | Whisperchain Amulet (278453) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 7 | Hunter's Trophy (278980) | 0.0 |  |  |  | 0.0 | 13.4 | 0.0 | top, conditional |  |
| 8 | Emberfury Talisman (12929) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top, guide |  |
| 9 | Beads of Ogre Mojo (22149) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | top |  |
| 10 | Umbrinoth's Heart (278913) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | top |  |
| 11 | Lady Maye's Pendant (14558) | 12.1 |  |  |  | 12.1 | 12.0 | 12.1 | top, guide |  |
| 12 | Skywarden Pendant (278298) | 3.9 |  |  |  | 3.9 | 12.0 | 3.9 | top |  |
| 13 | Star of Mystaria (12103) | 1.0 |  |  |  | 1.0 | 11.9 | 1.0 | top, guide |  |
| 14 | Illegible Dogtags (274384) | 11.8 |  |  |  | 11.8 | 11.5 | 11.8 | top |  |
| 15 | Archlight Talisman (15856) | 11.8 |  |  |  | 11.8 | 11.6 | 11.8 | top |  |
| 16 | Locket of Forbidden Love (279498) | 11.7 |  |  |  | 11.7 | 11.0 | 11.7 | top |  |
| 17 | Demon Worshipper's Necklace (287035) | 11.3 |  |  |  | 11.3 | 11.2 | 11.3 | top, conditional |  |
| 18 | Museum Keeper's Chain (281636) | 10.9 |  |  |  | 10.9 | 10.7 | 10.9 | top |  |
| 19 | Horn of Ve'han (275736) | 0.0 |  |  |  | 0.0 | 10.9 | 0.0 | top |  |
| 20 | Eskhandar's Collar (18205) | 7.8 |  |  | 2.7 | 10.5 | 10.0 | 10.5 | top |  |
| 21 | Frost's Whisper Pendant (281281) | 10.4 |  |  |  | 10.4 | 10.1 | 10.4 | top |  |
| 22 | Tempest Talisman (18317) | 10.3 |  |  |  | 10.3 | 9.9 | 10.3 | top |  |
| 23 | Animated Chain Necklace (18723) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top |  |
| 24 | Seed of Unreason (278271) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | top |  |
| 25 | Braided Seer Stones (282019) | 8.7 |  |  |  | 8.7 | 8.5 | 8.7 | top |  |
| 30 | Feardred's Cleansed Amulet (259892) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top |  |
| 31 | Mark of Fordring (15411) | 7.8 |  |  |  | 7.8 | 7.3 | 7.8 | top |  |
| 32 | Riptide Pendant (278933) | 7.8 |  |  |  | 7.8 | 7.3 | 7.8 | top |  |
| 33 | Jeweled Amulet of Cainwyn (1443) | 7.7 |  |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 73 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Lady Alizabeth's Pendant (13002) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 103 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (46 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 30.2 |  |  |  | 30.2 | 41.8 | 30.2 | top, current |  |
| 2 | Auroral Epaulets (278607) | 23.9 |  |  |  | 23.9 | 40.9 | 23.9 | top, guide |  |
| 3 | Mantle of Malignant Ascension (279482) | 33.3 |  |  |  | 33.3 | 32.4 | 33.3 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 20.8 |  |  |  | 20.8 | 32.2 | 20.8 | top |  |
| 5 | Grovekeeper Shoulderpads (280999) | 24.1 |  |  | 5.6 | 29.7 | 29.2 | 29.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Feralheart Spaulders (226778) | 18.1 |  |  | 3.3 | 21.4 | 29.5 | 21.4 | top, guide |  |
| 7 | Grovekeeper Shoulderpads (273886) | 21.2 |  |  | 5.6 | 26.8 | 26.4 | 26.8 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Ironfeather Shoulders (15067) | 15.7 |  |  | 8.6 | 24.4 | 24.2 | 24.4 | top, guide |  |
| 9 | Mantle of the Timbermaw (19050) | 24.3 |  |  |  | 24.3 | 23.5 | 24.3 | top, guide |  |
| 10 | Argent Shoulders (19059) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top, guide |  |
| 11 | Master's Mantle of Magic (10253, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top |  |
| 12 | Adventurer's Shoulders of Magic (10263, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top |  |
| 13 | Eternal Spaulders of Magic (14335, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top |  |
| 14 | Supreme Shoulders of Magic (15441, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top |  |
| 15 | Spritewing Mantle (278263) | 20.0 |  |  |  | 20.0 | 19.5 | 20.0 | top |  |
| 16 | High Councillor's Mantle of Magic (10142, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 17 | Mighty Spaulders of Magic (10153, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 18 | Elegant Mantle of Magic (10210, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 19 | Nightshade Spaulders of Magic (10228, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 20 | Resplendent Epaulets of Magic (14325, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 21 | Burial Shawl (18681) | 19.5 |  |  |  | 19.5 | 19.2 | 19.5 | top, guide |  |
| 22 | Celestial Pauldrons of Magic (14316, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 23 | Peerless Shoulders of Magic (15432, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 24 | Grand Shoulders of Magic (15693, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 29 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top |  |
| 34 | Dreadmist Mantle (16701) | 11.6 |  |  | 5.2 | 16.8 | 16.6 | 16.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Halycon's Muzzle (13961) | 15.6 |  |  |  | 15.6 | 15.4 | 15.6 | guide |  |
| 43 | Highlander's Epaulets (20061) | 12.7 |  |  | 2.7 | 15.4 | 15.3 | 15.4 | set partner |  |
| 44 | Magister's Mantle (16689) | 10.0 |  |  | 5.2 | 15.1 | 15.1 | 15.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Theramore Shoulders (271954) | 14.1 |  |  |  | 14.1 | 14.0 | 14.1 | guide |  |
| 51 | Wildheart Spaulders (16718) | 8.6 |  |  | 5.2 | 13.7 | 13.7 | 13.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Grovekeeper Pauldrons (280976) | 10.6 |  |  | 2.0 | 12.6 | 12.5 | 12.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 57 | Truestrike Shoulders (12927) | 0.0 |  |  |  | 0.0 | 12.6 | 0.0 | guide |  |
| 61 | Devout Mantle (16695) | 6.4 |  |  | 5.2 | 11.6 | 11.6 | 11.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Feralheart Mantle (226785) | 7.9 |  |  | 3.3 | 11.2 | 11.2 | 11.2 | set partner |  |
| 66 | Grovekeeper Pauldrons (273894) | 8.6 |  |  | 2.0 | 10.6 | 10.5 | 10.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 71 | Feralheart Epaulets (226790) | 5.4 |  |  | 3.3 | 8.7 | 8.6 | 8.7 | set partner |  |
| 76 | Stormshroud Shoulders (15058) | 7.8 |  |  |  | 7.8 | 7.3 | 7.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 83 | Defias Enforcer's Shoulderpads (276741) | 3.9 |  |  |  | 3.9 | 3.7 | 3.9 | unvalued: set not in the sim |  |
| 84 | Feralheart Pauldrons (226798) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 93 | Grovekeeper Mantle (280993) | 1.9 |  |  |  | 1.9 | 2.0 | 1.9 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 95 | Grovekeeper Mantle (273890) | 1.7 |  |  |  | 1.7 | 1.7 | 1.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 96 | Shadowcraft Spaulders (16708) | 0.0 |  |  |  | 0.0 | 1.7 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 124 | Grovekeeper Spaulders (273898) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 127 | Grovekeeper Spaulders (280987) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## back (30 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 21.6 |  |  |  | 21.6 | 29.4 | 21.6 | top, current |  |
| 2 | Astral Veil (278539) | 17.8 |  |  |  | 17.8 | 26.7 | 17.8 | top |  |
| 3 | Arcanoweave Cloak (272411) | 14.9 |  |  |  | 14.9 | 23.0 | 14.9 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 21.0 |  |  |  | 21.0 | 20.4 | 21.0 | top |  |
| 5 | Drape of the Black March (278917) | 20.3 |  |  |  | 20.3 | 19.4 | 20.3 | top |  |
| 6 | Eskhandar's Pelt (18204) | 7.8 |  |  | 2.7 | 10.5 | 18.4 | 10.5 | top, conditional |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top, guide |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 11 | High Councillor's Cloak of Magic (10138, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 12 | Mighty Cloak of Magic (10148, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 13 | Mercurial Cloak of Magic (10159, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 14 | Elegant Cloak of Magic (10212, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 15 | Nightshade Cloak of Magic (10224, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 16 | Eternal Cloak of Magic (14331, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 17 | Magnificent Cloak of Magic (15671, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 18 | Triumphant Cloak of Magic (15681, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 19 | Hide of the Wild (18510) | 13.5 |  |  |  | 13.5 | 13.2 | 13.5 | top, guide |  |
| 20 | Cloak of Earth and Sky (279270) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | top, guide |  |
| 21 | Amplifying Cloak (18350) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | top, guide |  |
| 22 | Councillor's Cloak of Magic (10098, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 25 | Engraved Cape of Magic (10231, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 26 | Celestial Cape of Magic (14313, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 28 | Grand Cloak of Magic (15190, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 30 | Impenetrable Cloak of Magic (15661, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 31 | Spritecaster Cape (11623) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | top, guide |  |
| 40 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | guide |  |
| 42 | Shroud of the Exile (15421) | 11.8 |  |  |  | 11.8 | 11.6 | 11.8 | guide |  |
| 54 | Cloak of the Cosmos (18389) | 8.0 |  |  |  | 8.0 | 7.9 | 8.0 | guide |  |

## chest (48 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 27.6 |  |  |  | 27.6 | 43.8 | 27.6 | top |  |
| 2 | Starshaper Vestments (278307) | 41.8 |  |  |  | 41.8 | 40.7 | 41.8 | top, current |  |
| 3 | Feralheart Vest (226776) | 34.3 |  |  | 3.3 | 37.6 | 36.9 | 37.6 | top, guide |  |
| 4 | Vest of Unshackled Beasts (278541) | 36.9 |  |  |  | 36.9 | 36.2 | 36.9 | top, conditional |  |
| 5 | Grovekeeper Vest (281000) | 19.1 |  |  | 5.6 | 24.7 | 35.3 | 24.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Darlissa's Embrace (278964) | 35.3 |  |  |  | 35.3 | 34.3 | 35.3 | top |  |
| 7 | Robes of Dark Summons (280057) | 18.1 |  |  |  | 18.1 | 32.8 | 18.1 | top, guide |  |
| 8 | Alanna's Embrace (13314) | 30.4 |  |  |  | 30.4 | 29.8 | 30.4 | top, guide |  |
| 9 | Master's Vest of Magic (10246, suffix 990589) | 29.4 |  |  |  | 29.4 | 28.6 | 29.4 | top, guide |  |
| 10 | Master's Robe of Magic (10254, suffix 990589) | 29.4 |  |  |  | 29.4 | 28.6 | 29.4 | top |  |
| 11 | Adventurer's Tunic of Magic (10264, suffix 990589) | 29.4 |  |  |  | 29.4 | 28.6 | 29.4 | top |  |
| 12 | Eternal Chestguard of Magic (14328, suffix 990589) | 29.4 |  |  |  | 29.4 | 28.6 | 29.4 | top |  |
| 13 | Eternal Wraps of Magic (14336, suffix 990589) | 29.4 |  |  |  | 29.4 | 28.6 | 29.4 | top |  |
| 14 | Supreme Breastplate of Magic (15442, suffix 990589) | 29.4 |  |  |  | 29.4 | 28.6 | 29.4 | top |  |
| 15 | High Councillor's Tunic of Magic (10135, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 16 | High Councillor's Robe of Magic (10143, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 17 | Mighty Tunic of Magic (10151, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 18 | Nightshade Tunic of Magic (10220, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 19 | Resplendent Tunic of Magic (14318, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 20 | Resplendent Robes of Magic (14326, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 21 | Ironfeather Breastplate (15066) | 19.9 |  |  | 8.6 | 28.5 | 28.2 | 28.5 | top, guide |  |
| 22 | Elegant Robes of Magic (10215, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 23 | Elegant Tunic of Magic (10218, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 24 | Celestial Tunic of Magic (14308, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 25 | Celestial Silk Robes of Magic (14317, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 26 | Grand Breastplate of Magic (15195, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 27 | Peerless Armor of Magic (15433, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 33 | Robe of Everlasting Night (18385) | 25.1 |  |  |  | 25.1 | 24.6 | 25.1 | guide |  |
| 40 | The Postmaster's Tunic (13388) | 18.3 |  |  | 6.6 | 25.0 | 24.7 | 25.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 47 | Fernpulse Jerkin (15786) | 23.6 |  |  |  | 23.6 | 23.1 | 23.6 | guide |  |
| 51 | Chestplate of Tranquility (18373) | 22.7 |  |  |  | 22.7 | 22.3 | 22.7 | guide |  |
| 59 | Tunic of the Crescent Moon (22409) | 22.4 |  |  |  | 22.4 | 21.7 | 22.4 | guide |  |
| 65 | Magister's Robes (16688) | 14.3 |  |  | 5.2 | 19.4 | 19.4 | 19.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Feralheart Embrace (226783) | 12.6 |  |  | 3.3 | 15.9 | 15.8 | 15.9 | set partner |  |
| 84 | Stormshroud Armor (15056) | 15.5 |  |  |  | 15.5 | 14.6 | 15.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 85 | Grovekeeper Chestguard (280974) | 13.5 |  |  | 2.0 | 15.4 | 15.3 | 15.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 86 | Devout Robe (16690) | 9.4 |  |  | 5.2 | 14.6 | 14.6 | 14.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Robe (16700) | 7.6 |  |  | 5.2 | 12.8 | 12.8 | 12.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Feralheart Tunic (226795) | 9.5 |  |  | 3.3 | 12.8 | 12.4 | 12.8 | set partner |  |
| 96 | Wildheart Vest (16706) | 6.3 |  |  | 5.2 | 11.5 | 11.5 | 11.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Tunic of the Restless (278449) | 0.0 |  |  |  | 0.0 | 10.9 | 0.0 | conditional |  |
| 112 | Shadowcraft Tunic (16721) | 0.0 |  |  |  | 0.0 | 6.7 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Feralheart Armor (226804) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 124 | Grovekeeper Leathers (280994) | 2.1 |  |  |  | 2.1 | 2.2 | 2.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 156 | Cadaverous Armor (14637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 165 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 170 | Grovekeeper Armor (280988) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 172 | Defias Enforcer's Chest (287020) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (45 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 21.9 |  |  |  | 21.9 | 21.4 | 21.9 | top, current |  |
| 2 | Moonwake Bands (278210) | 13.0 |  |  |  | 13.0 | 21.0 | 13.0 | top |  |
| 3 | Dryad's Wrist Bindings (19595) | 20.1 |  |  |  | 20.1 | 19.7 | 20.1 | top |  |
| 4 | Dreamsap Wristguards (278542) | 11.8 |  |  |  | 11.8 | 20.0 | 11.8 | top |  |
| 5 | Dryad's Wrist Bindings (19596) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 7 | Mighty Armsplints of Magic (10147, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top, guide |  |
| 8 | Master's Bracers of Magic (10248, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top, guide |  |
| 9 | Adventurer's Bracers of Magic (10256, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 10 | Eternal Bindings of Magic (14330, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 11 | Supreme Bracers of Magic (15436, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 12 | Elegant Bracers of Magic (10213, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 13 | Nightshade Armguards of Magic (10223, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 14 | Resplendent Bracelets of Magic (14320, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 15 | Grand Armguards of Magic (15188, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 16 | Councillor's Cuffs of Magic (10096, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 17 | Wanderer's Bracers of Magic (10107, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 18 | Mystical Bracers of Magic (10173, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 19 | Cinderhide Armsplints of Magic (11764, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 20 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 21 | Celestial Bindings of Magic (14311, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 22 | Peerless Bracers of Magic (15425, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 23 | Nightwarden Bindings (278977) | 0.0 |  |  |  | 0.0 | 12.6 | 0.0 | top |  |
| 24 | Shackles of Lost Sisters (278505) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 25 | Duskwoven Bracers of Magic (10059, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 27 | Arachnidian Bracelets of Magic (14291, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 29 | Jadefire Bracelets of Magic (15387, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 30 | Darkwater Bracers of Arcane Wrath (10800, suffix 1813) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | guide |  |
| 32 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | guide |  |
| 33 | Feralheart Wraps (226775) | 8.5 |  |  | 3.3 | 11.8 | 11.7 | 11.8 | guide |  |
| 34 | Sublime Wristguards (18497) | 11.8 |  |  |  | 11.8 | 11.6 | 11.8 | guide |  |
| 36 | Dreadmist Bracers (16703) | 5.9 |  |  | 5.2 | 11.0 | 11.0 | 11.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Runecloth Cuffs (254123) | 10.9 |  |  |  | 10.9 | 10.7 | 10.9 | guide |  |
| 39 | Magister's Bindings (16683) | 4.9 |  |  | 5.2 | 10.1 | 10.1 | 10.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Runic Leather Bracers (15092) | 10.0 |  |  |  | 10.0 | 9.9 | 10.0 | guide |  |
| 42 | Wildheart Bracers (16714) | 4.7 |  |  | 5.2 | 9.9 | 9.9 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Feralheart Bindings (226782) | 6.5 |  |  | 3.3 | 9.8 | 9.7 | 9.8 | set partner |  |
| 44 | Devout Bracers (16697) | 4.6 |  |  | 5.2 | 9.8 | 9.7 | 9.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Blackmist Armguards (12966) | 0.0 |  |  |  | 0.0 | 8.4 | 0.0 | guide |  |
| 59 | Sacred Bangle (260183) | 6.9 |  |  |  | 6.9 | 6.8 | 6.9 | guide |  |
| 65 | Feralheart Bands (226788) | 1.2 |  |  | 3.3 | 4.6 | 4.6 | 4.6 | set partner |  |
| 68 | Feralheart Wristguards (226796) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 88 | Shadowcraft Bracers (16710) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Malefic Bracers (18700) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 101 | Bands of the Abyss (278435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## hands (47 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 35.5 |  |  |  | 35.5 | 34.4 | 35.5 | top, current |  |
| 2 | Songwood Grasps (278941) | 18.8 |  |  |  | 18.8 | 34.3 | 18.8 | top |  |
| 3 | Grips of Influence (278552) | 29.9 |  |  |  | 29.9 | 29.3 | 29.9 | top |  |
| 4 | Grovekeeper Grips (281003) | 22.1 |  |  | 5.6 | 27.7 | 27.3 | 27.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Gloves of Unbound Thought (279485) | 26.1 |  |  |  | 26.1 | 25.4 | 26.1 | top |  |
| 6 | Grovekeeper Grips (273885) | 19.2 |  |  | 5.6 | 24.8 | 24.5 | 24.8 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 7 | Grips of Tortured Worlds (278923) | 24.3 |  |  |  | 24.3 | 23.5 | 24.3 | top |  |
| 8 | Sandworm Skin Gloves (20716) | 24.0 |  |  |  | 24.0 | 23.5 | 24.0 | top |  |
| 9 | Master's Gloves of Magic (10251, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top, guide |  |
| 10 | Adventurer's Gloves of Magic (10260, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top |  |
| 11 | Eternal Gloves of Magic (14333, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top |  |
| 12 | Supreme Gloves of Magic (15438, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top, guide |  |
| 13 | Feralheart Hands (226777) | 18.2 |  |  | 3.3 | 21.6 | 21.3 | 21.6 | top, guide |  |
| 14 | Hands of Power (13253) | 21.1 |  |  |  | 21.1 | 20.7 | 21.1 | top, guide |  |
| 15 | High Councillor's Gloves of Magic (10140, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 16 | Mighty Gauntlets of Magic (10149, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 17 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 18 | Grand Gauntlets of Magic (15192, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 19 | Elegant Gloves of Magic (10214, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 20 | Nightshade Gloves of Magic (10225, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 21 | Celestial Handwraps of Magic (14314, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 22 | Peerless Gloves of Magic (15429, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 23 | Earth Warder's Gloves (21318) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 24 | Gloves of Flourishing Grace (278407) | 18.4 |  |  |  | 18.4 | 17.8 | 18.4 | top |  |
| 27 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top |  |
| 28 | Grovekeeper Handguards (280965) | 16.1 |  |  | 2.0 | 18.0 | 17.5 | 18.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 30 | Compound Gloves (287018) | 9.5 |  |  |  | 9.5 | 17.6 | 9.5 | guide |  |
| 31 | Slaghide Gauntlets of Arcane Wrath (13258, suffix 1820) | 17.6 |  |  |  | 17.6 | 17.0 | 17.6 | guide |  |
| 41 | Grovekeeper Handguards (273893) | 13.9 |  |  | 2.0 | 15.9 | 15.4 | 15.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Stormshroud Gloves (21278) | 7.8 |  |  |  | 7.8 | 15.7 | 7.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 43 | Withering Grips (280064) | 15.5 |  |  |  | 15.5 | 15.2 | 15.5 | guide |  |
| 46 | Dreadmist Wraps (16705) | 1.3 |  |  | 5.2 | 6.5 | 14.9 | 6.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Magister's Gloves (16684) | 8.0 |  |  | 5.2 | 13.2 | 13.2 | 13.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Ogreseer Fists (11665) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | guide |  |
| 54 | Feralheart Gauntlets (226784) | 8.5 |  |  | 3.3 | 11.8 | 11.7 | 11.8 | set partner |  |
| 60 | Devout Gloves (16692) | 5.7 |  |  | 5.2 | 10.9 | 10.9 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Wildheart Gloves (16717) | 4.7 |  |  | 5.2 | 9.9 | 9.9 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Feralheart Fists (226793) | 1.4 |  |  | 3.3 | 4.7 | 4.8 | 4.7 | set partner |  |
| 87 | Godhunter Grips (278390) | 0.0 |  |  |  | 0.0 | 4.2 | 0.0 | conditional |  |
| 89 | Feralheart Grips (226802) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 92 | Grovekeeper Mitts (280997) | 1.8 |  |  |  | 1.8 | 1.9 | 1.8 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 99 | Grovekeeper Mitts (273889) | 1.5 |  |  |  | 1.5 | 1.6 | 1.5 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 116 | Shadowcraft Gloves (16712) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Cadaverous Gloves (14640) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 135 | Grovekeeper Gauntlets (273897) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 137 | Vaelorian's Clutches (278264) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 140 | Grovekeeper Gauntlets (280991) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## waist (42 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildkeeper's Cord (278204) | 15.4 |  |  |  | 15.4 | 27.7 | 15.4 | top, current |  |
| 2 | Belt of the Archmage (18405) | 27.3 |  |  |  | 27.3 | 26.5 | 27.3 | top, guide | yes |
| 3 | Highlander's Cloth Girdle (20047) | 20.7 |  |  | 2.7 | 23.4 | 22.7 | 23.4 | top |  |
| 4 | Cincture of Possession (278428) | 23.0 |  |  |  | 23.0 | 22.5 | 23.0 | top |  |
| 5 | Feralheart Sash (226772) | 19.2 |  |  | 3.3 | 22.6 | 21.9 | 22.6 | top, guide |  |
| 6 | Webwoven Sash (278659) | 13.5 |  |  |  | 13.5 | 21.7 | 13.5 | top, conditional |  |
| 7 | Ban'thok Sash (11662) | 11.8 |  |  |  | 11.8 | 19.9 | 11.8 | top, guide |  |
| 8 | High Councillor's Sash of Magic (10144, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 9 | Master's Belt of Magic (10255, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top, guide |  |
| 10 | Adventurer's Belt of Magic (10259, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 11 | Eternal Cord of Magic (14337, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 12 | Supreme Sash of Magic (15434, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 13 | Belt of Restorative Gales (278272) | 19.4 |  |  |  | 19.4 | 19.1 | 19.4 | top |  |
| 14 | Mighty Girdle of Magic (10145, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 15 | Elegant Belt of Magic (10216, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 16 | Nightshade Girdle of Magic (10221, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 17 | Resplendent Belt of Magic (14327, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 18 | Defiance Waistcord (278986) | 19.0 |  |  |  | 19.0 | 18.4 | 19.0 | top |  |
| 19 | Bonecaster's Belt of Magic (14304, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top |  |
| 20 | Celestial Belt of Magic (14309, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top |  |
| 21 | Grand Belt of Magic (15191, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top |  |
| 22 | Peerless Belt of Magic (15428, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top |  |
| 23 | Moonsplitter Cord (278308) | 9.6 |  |  |  | 9.6 | 17.6 | 9.6 | top |  |
| 24 | Councillor's Sash of Magic (10103, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 25 | Wanderer's Belt of Magic (10109, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 26 | Mystical Belt of Magic (10180, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 27 | Swashbuckler's Belt of Magic (10190, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 28 | Praetorian Girdle of Magic (15180, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 29 | Jadefire Belt of Magic (15388, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 30 | Elunite Cord (272401) | 17.2 |  |  |  | 17.2 | 17.0 | 17.2 | top, guide |  |
| 32 | Dreadmist Belt (16702) | 11.3 |  |  | 5.2 | 16.5 | 16.3 | 16.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Girdle of Insight (18504) | 16.1 |  |  |  | 16.1 | 16.0 | 16.1 | guide |  |
| 37 | Magister's Belt (16685) | 10.5 |  |  | 5.2 | 15.7 | 15.6 | 15.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Crystallized Girdle (12606) | 13.9 |  |  |  | 13.9 | 13.7 | 13.9 | guide |  |
| 48 | Devout Belt (16696) | 6.2 |  |  | 5.2 | 11.4 | 11.5 | 11.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Elunar Belt (260182) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | guide |  |
| 52 | Feralheart Cord (226780) | 7.9 |  |  | 3.3 | 11.2 | 11.2 | 11.2 | set partner |  |
| 55 | Wildheart Belt (16716) | 5.8 |  |  | 5.2 | 11.0 | 11.1 | 11.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Feralheart Girdle (226789) | 1.5 |  |  | 3.3 | 4.9 | 10.8 | 4.9 | set partner |  |
| 79 | Feralheart Waistguard (226797) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 96 | Shadowcraft Belt (16713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 104 | Cadaverous Belt (14636) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |

## legs (45 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Miststalker Leggings (278414) | 48.3 |  |  |  | 48.3 | 46.7 | 48.3 | top, current |  |
| 2 | Ironfeather Leggings (252486) | 43.1 |  |  |  | 43.1 | 41.9 | 43.1 | top, guide |  |
| 3 | Wildweave Pants (278389) | 26.2 |  |  |  | 26.2 | 39.2 | 26.2 | top |  |
| 4 | Dreadspun Legwraps (278934) | 27.3 |  |  |  | 27.3 | 39.0 | 27.3 | top |  |
| 5 | Moonscribe Trousers (278520) | 26.9 |  |  |  | 26.9 | 34.9 | 26.9 | top |  |
| 6 | Cabochon-Stitched Leggings (278663) | 33.8 |  |  |  | 33.8 | 32.8 | 33.8 | top |  |
| 7 | Grovekeeper Trousers (281001) | 23.0 |  |  | 5.6 | 28.6 | 28.2 | 28.6 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | High Councillor's Pants of Magic (10141, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 9 | Mighty Leggings of Magic (10152, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top, guide |  |
| 10 | Master's Leggings of Magic (10252, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top, guide |  |
| 11 | Adventurer's Legguards of Magic (10262, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 12 | Eternal Sarong of Magic (14334, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 13 | Supreme Leggings of Magic (15440, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 14 | Elegant Leggings of Magic (10217, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top, guide |  |
| 15 | Nightshade Leggings of Magic (10227, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 16 | Grand Legguards of Magic (15194, suffix 990568) | 27.7 |  |  |  | 27.7 | 27.0 | 27.7 | top |  |
| 17 | Skyshroud Leggings (13170) | 27.6 |  |  |  | 27.6 | 27.0 | 27.6 | top, guide |  |
| 18 | Feralheart Kilt (226779) | 23.8 |  |  | 3.3 | 27.2 | 26.8 | 27.2 | top, guide |  |
| 19 | Sentinel's Silk Leggings (22752) | 26.8 |  |  |  | 26.8 | 26.4 | 26.8 | top |  |
| 20 | Grovekeeper Trousers (273884) | 20.8 |  |  | 5.6 | 26.4 | 26.1 | 26.4 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Leggings of Arcana (12756) | 26.2 |  |  |  | 26.2 | 25.7 | 26.2 | top |  |
| 22 | Celestial Kilt of Magic (14315, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.3 | 25.9 | top |  |
| 23 | Resplendent Sarong of Magic (14324, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.3 | 25.9 | top |  |
| 24 | Peerless Leggings of Magic (15431, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.3 | 25.9 | top |  |
| 27 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 25.1 |  |  |  | 25.1 | 24.4 | 25.1 | top |  |
| 41 | Luminary Kilt (11823) | 21.8 |  |  |  | 21.8 | 21.5 | 21.8 | guide |  |
| 46 | Magister's Leggings (16687) | 8.2 |  |  | 5.2 | 13.4 | 20.9 | 13.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | The Postmaster's Trousers (13389) | 14.0 |  |  | 6.6 | 20.7 | 20.5 | 20.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 59 | Dreadmist Leggings (16699) | 12.3 |  |  | 5.2 | 17.5 | 17.4 | 17.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Grovekeeper Legguards (280971) | 14.3 |  |  | 2.0 | 16.3 | 16.2 | 16.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 67 | Stormshroud Pants (15057) | 15.5 |  |  |  | 15.5 | 14.6 | 15.5 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 68 | Ghostloom Leggings (14545) | 15.5 |  |  |  | 15.5 | 15.3 | 15.5 | guide |  |
| 71 | Feralheart Pants (226787) | 10.9 |  |  | 3.3 | 14.2 | 14.1 | 14.2 | set partner |  |
| 72 | Devout Skirt (16694) | 9.0 |  |  | 5.2 | 14.2 | 14.2 | 14.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Grovekeeper Legguards (273892) | 12.2 |  |  | 2.0 | 14.1 | 14.0 | 14.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 75 | Wildheart Kilt (16719) | 8.9 |  |  | 5.2 | 14.1 | 14.0 | 14.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 97 | Defias Enforcer's Legguards (276746) | 0.0 |  |  |  | 0.0 | 8.4 | 0.0 | unvalued: set not in the sim |  |
| 108 | Feralheart Trousers (226791) | 1.7 |  |  | 3.3 | 5.0 | 5.1 | 5.0 | set partner |  |
| 109 | Feralheart Legguards (226799) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 111 | Grovekeeper Kilt (280995) | 2.5 |  |  |  | 2.5 | 2.6 | 2.5 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 114 | Grovekeeper Kilt (273888) | 2.2 |  |  |  | 2.2 | 2.3 | 2.2 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 127 | Shadowcraft Pants (16709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Cadaverous Leggings (14638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 149 | Grovekeeper Leggings (273896) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 153 | Grovekeeper Leggings (280989) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## feet (47 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 14.2 |  |  |  | 14.2 | 29.9 | 14.2 | top, current |  |
| 2 | Grovekeeper Stompers (281002) | 14.9 |  |  | 5.6 | 20.5 | 28.7 | 20.5 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Grovekeeper Stompers (273887) | 12.9 |  |  | 5.6 | 18.5 | 25.9 | 18.5 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Footpads of Secret Trysts (278966) | 25.6 |  |  |  | 25.6 | 24.8 | 25.6 | top |  |
| 5 | Feralheart Galoshes (226774) | 21.2 |  |  | 3.3 | 24.6 | 24.2 | 24.6 | top, guide |  |
| 6 | Master's Boots of Magic (10247, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top |  |
| 7 | Supreme Shoes of Magic (15435, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top, guide |  |
| 8 | Footpads of Final Judgment (278976) | 20.8 |  |  |  | 20.8 | 20.5 | 20.8 | top, conditional |  |
| 9 | Waterspout Boots (18322) | 20.1 |  |  |  | 20.1 | 19.7 | 20.1 | top, guide |  |
| 10 | High Councillor's Boots of Magic (10137, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 11 | Mighty Boots of Magic (10146, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 12 | Adventurer's Boots of Magic (10257, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 13 | Eternal Boots of Magic (14329, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 14 | Grand Boots of Magic (15189, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.4 | 19.9 | top |  |
| 15 | Venomspew Footpads (275606) | 19.0 |  |  |  | 19.0 | 18.6 | 19.0 | top |  |
| 16 | Bileblister Boots (275612) | 19.0 |  |  |  | 19.0 | 18.6 | 19.0 | top, guide |  |
| 17 | Elegant Boots of Magic (10211, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 18 | Nightshade Boots of Magic (10222, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 19 | Celestial Slippers of Magic (14310, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 20 | Resplendent Boots of Magic (14319, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 21 | Peerless Boots of Magic (15426, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 22 | Omnicast Boots (11822) | 18.9 |  |  |  | 18.9 | 18.6 | 18.9 | top, guide |  |
| 23 | Footwraps of the Fallen Watch (278254) | 18.4 |  |  |  | 18.4 | 18.1 | 18.4 | top, conditional |  |
| 24 | Councillor's Boots of Magic (10095, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top |  |
| 25 | Wanderer's Boots of Magic (10106, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top |  |
| 26 | Praetorian Boots of Magic (15181, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top |  |
| 34 | The Postmaster's Treads (13391) | 9.9 |  |  | 6.6 | 16.5 | 16.4 | 16.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 41 | Magister's Boots (16682) | 9.7 |  |  | 5.2 | 14.9 | 14.8 | 14.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Kayser's Boots of Precision (22231) | 6.0 |  |  |  | 6.0 | 14.4 | 6.0 | guide |  |
| 45 | Highlander's Cloth Boots (20054) | 11.5 |  |  | 2.7 | 14.2 | 14.0 | 14.2 | set partner |  |
| 46 | Dreadmist Sandals (16704) | 8.8 |  |  | 5.2 | 14.0 | 13.8 | 14.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Grovekeeper Boots (280967) | 12.0 |  |  | 2.0 | 13.9 | 13.9 | 13.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 54 | Grovekeeper Boots (273895) | 9.8 |  |  | 2.0 | 11.8 | 11.7 | 11.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Stormcloth Boots (10039) | 11.7 |  |  |  | 11.7 | 11.5 | 11.7 | unvalued: set not in the sim |  |
| 56 | Feralheart Sandals (226781) | 7.9 |  |  | 3.3 | 11.2 | 11.2 | 11.2 | set partner |  |
| 59 | Devout Sandals (16691) | 4.9 |  |  | 5.2 | 10.1 | 10.1 | 10.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Wildheart Boots (16715) | 4.7 |  |  | 5.2 | 9.9 | 9.9 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Stillwater Striders (278930) | 7.8 |  |  |  | 7.8 | 7.3 | 7.8 | conditional |  |
| 81 | Grovekeeper Treads (280990) | 0.0 |  |  |  | 0.0 | 6.7 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 84 | Grovekeeper Treads (273899) | 0.0 |  |  |  | 0.0 | 5.9 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 85 | Feralheart Walkers (226794) | 1.7 |  |  | 3.3 | 5.0 | 5.1 | 5.0 | set partner |  |
| 88 | Feralheart Treads (226803) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 89 | Shadowcraft Boots (16711) | 0.0 |  |  |  | 0.0 | 2.5 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Grovekeeper Sandals (280996) | 1.1 |  |  |  | 1.1 | 1.2 | 1.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 101 | Grovekeeper Sandals (273891) | 1.0 |  |  |  | 1.0 | 1.0 | 1.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 120 | Cadaverous Walkers (14641) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 144 | Defias Enforcer's Prowlers (287021) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (34 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 19.7 |  |  |  | 19.7 | 29.4 | 19.7 | top, current |  |
| 2 | Band of the Bound Wyrm (278395) | 13.0 |  |  |  | 13.0 | 23.5 | 13.0 | top, current |  |
| 3 | Warden's Signet of Brilliance (275982) | 23.3 |  |  |  | 23.3 | 22.5 | 23.3 | top, guide |  |
| 4 | Paradox Band (279499) | 21.0 |  |  |  | 21.0 | 20.3 | 21.0 | top |  |
| 5 | Watcher's Signet of Brilliance (275977) | 20.7 |  |  |  | 20.7 | 19.9 | 20.7 | top |  |
| 6 | Songstone of Ironforge (12543) | 19.6 |  |  |  | 19.6 | 19.2 | 19.6 | top, guide |  |
| 7 | Rune Band of Wizardry (22339) | 11.2 |  |  |  | 11.2 | 19.3 | 11.2 | top, guide |  |
| 8 | The Postmaster's Seal (13392) | 11.7 |  |  | 6.6 | 18.3 | 18.0 | 18.3 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 9 | Channeler's Ring (272406) | 9.7 |  |  |  | 9.7 | 18.0 | 9.7 | top, guide |  |
| 10 | Ring of Violet Diamonds (278921) | 17.8 |  |  |  | 17.8 | 17.5 | 17.8 | top |  |
| 11 | Don Mauricio's Band of Domination (22433) | 17.3 |  |  |  | 17.3 | 16.6 | 17.3 | top, guide |  |
| 12 | Maiden's Circle (13001) | 16.5 |  |  |  | 16.5 | 16.2 | 16.5 | top, guide |  |
| 13 | Tracker's Signet of Brilliance (275973) | 16.4 |  |  |  | 16.4 | 15.7 | 16.4 | top |  |
| 14 | Don Julio's Band (19325) | 7.8 |  |  |  | 7.8 | 15.7 | 7.8 | top, guide |  |
| 15 | Don Rodrigo's Band (21563) | 15.6 |  |  |  | 15.6 | 14.9 | 15.6 | top |  |
| 16 | Dragonslayer's Signet (18403) | 15.3 |  |  |  | 15.3 | 14.8 | 15.3 | top |  |
| 17 | Initiate's Signet of Brilliance (275969) | 14.7 |  |  |  | 14.7 | 14.1 | 14.7 | top |  |
| 18 | Jereman's Bauble (275738) | 14.5 |  |  |  | 14.5 | 14.3 | 14.5 | top, guide |  |
| 19 | Band of the Damned (276073) | 14.5 |  |  |  | 14.5 | 14.3 | 14.5 | top, guide |  |
| 20 | Ring of Last Light (278311) | 7.8 |  |  |  | 7.8 | 14.0 | 7.8 | top |  |
| 21 | Band of Fallen Ambition (280212) | 0.0 |  |  |  | 0.0 | 13.4 | 0.0 | top |  |
| 22 | Nighthunt Signet (278547) | 13.2 |  |  |  | 13.2 | 13.0 | 13.2 | top |  |
| 23 | Astraea's Promise (278498) | 12.8 |  |  |  | 12.8 | 12.6 | 12.8 | top |  |
| 24 | Ring of Feral Hunger (279512) | 12.6 |  |  |  | 12.6 | 12.4 | 12.6 | top |  |
| 25 | Gloomrunner's Ring (278426) | 0.0 |  |  |  | 0.0 | 12.6 | 0.0 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 12.5 |  |  |  | 12.5 | 12.3 | 12.5 | top |  |
| 27 | Lorekeeper's Ring (19522) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 28 | Blood of the Martyr (17045) | 11.8 |  |  |  | 11.8 | 11.6 | 11.8 | top |  |
| 29 | Deep Rooted Ring (19109) | 11.8 |  |  |  | 11.8 | 11.6 | 11.8 | top |  |
| 30 | Warden's Signet of Resolve (275983) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | top |  |
| 34 | Ring of Demonic Guile (18314) | 1.4 |  |  |  | 1.4 | 9.9 | 1.4 | guide |  |
| 39 | Loop of Lingering Echoes (278433) | 9.0 |  |  |  | 9.0 | 8.6 | 9.0 | conditional |  |
| 50 | Runed Ring of Intellect (862, suffix 214) | 8.0 |  |  |  | 8.0 | 7.9 | 8.0 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (75 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.0 | 10.3 |  |  | 10.3 | 20.4 | 10.3 | top, current |  |
| 2 | Weakness Analyzer (272438) | 15.6 | 0.7 |  |  | 16.2 | 15.8 | 16.2 | top, current |  |
| 3 | Briarwood Reed (12930) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top, guide |  |
| 4 | Blackhand's Breadth (13965) | 7.8 | 4.2 |  |  | 12.0 | 11.5 | 12.0 | top, conditional |  |
| 5 | Infernal Lasso (219345) | 6.9 | 3.9 |  |  | 10.8 | 10.6 | 10.8 | top, guide |  |
| 6 | Cleansed Vilebranch Icon (270276) | 10.8 |  |  |  | 10.8 | 10.4 | 10.8 | top, guide |  |
| 7 | Cannonball Runner (13382) | 0.0 | 6.3 |  |  | 6.3 | 10.5 | 6.3 | top, conditional |  |
| 8 | Chained Essence of Eranikus (10455) | 0.0 | 10.1 |  |  | 10.1 | 10.1 | 10.1 | top, conditional |  |
| 9 | Draconic Infused Emblem (22268) | 0.0 | 9.7 |  |  | 9.7 | 9.7 | 9.7 | top, guide |  |
| 10 | Zarla's Snack Pouch (276744) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top, guide |  |
| 11 | Bolt's Charged Eyeball (280032) | 0.0 | 9.3 |  |  | 9.3 | 9.3 | 9.3 | top, conditional |  |
| 12 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 9.2 | 0.0 | top, conditional |  |
| 13 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 8.4 | 0.0 | top, guide |  |
| 14 | Eye of the Beast (13968) | 7.8 |  |  |  | 7.8 | 7.3 | 7.8 | top, guide |  |
| 15 | Serenity Field (272439) | 6.0 | 0.0 |  |  | 6.1 | 5.9 | 6.1 | top |  |
| 16 | Royal Seal of Eldre'Thalas (18470) | 6.0 |  |  |  | 6.0 | 5.9 | 6.0 | top |  |
| 17 | Cleansed Vilebranch Medallion (270275) | 0.0 |  |  |  | 0.0 | 5.9 | 0.0 | top, guide |  |
| 18 | Uther's Strength (11302) | 5.2 |  |  |  | 5.2 | 5.1 | 5.2 | top |  |
| 19 | Second Wind (11819) | 4.3 | 0.0 |  |  | 4.4 | 4.2 | 4.4 | top, conditional |  |
| 20 | Barov Peasant Caller (14023) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | top |  |
| 21 | Everlook Delivery Bot (274760) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | top |  |
| 22 | Smokey's Lighter (13171) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | top, conditional |  |
| 23 | Everlook Pathcarver (274759) | 0.0 | 1.7 |  |  | 1.7 | 1.7 | 1.7 | top |  |
| 24 | Linken's Boomerang (11905) | 0.0 | 1.2 |  |  | 1.2 | 1.2 | 1.2 | top |  |
| 25 | Inverted Stopwatch (278975) | 1.1 |  |  |  | 1.1 | 1.0 | 1.1 | top |  |
| 26 | Adaptive Combat Assistant (272437) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | top |  |
| 27 | Scalding Flamehoof (280074) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | top |  |
| 28 | Burst of Knowledge (11832) | 0.0 | 0.0 |  |  | 0.1 | 0.1 | 0.1 | guide |  |
| 30 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 0.1 |  |  | 0.1 | 0.1 | 0.1 | top |  |
| 33 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 35 | Thunderbrew's Boot Flask (744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Golden Banana (270226) | 0.0 | 0.0 |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 38 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 50 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 52 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 72 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 84 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 98 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 103 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 112 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 114 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 117 | Flamebreak Talisman (280071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 118 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## mainhand (55 of 912 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 102.9 | 3.8 |  |  | 106.6 | 103.7 | 106.6 | top, top two-hand, conditional |  |
| 2 | Key to the Kingdom (228166) | 103.5 |  |  |  | 103.5 | 100.8 | 103.5 | top, top two-hand |  |
| 3 | Ironbark Staff (20069) | 93.7 |  |  |  | 93.7 | 90.9 | 93.7 | top, top two-hand, guide |  |
| 4 | Bandalar's Grasp (278209) | 84.7 |  |  |  | 84.7 | 91.8 | 84.7 | top, top one-hand, current | yes |
| 5 | The Tangleclaw (278668) | 90.5 |  |  |  | 90.5 | 88.2 | 90.5 | top, top one-hand, conditional |  |
| 6 | Parallax (278671) | 89.7 |  |  |  | 89.7 | 87.5 | 89.7 | top, top two-hand |  |
| 7 | Astralthorn Dagger (278454) | 89.4 |  |  |  | 89.4 | 87.1 | 89.4 | top, top one-hand |  |
| 8 | Dream's Divide (279513) | 78.7 |  |  |  | 78.7 | 85.2 | 78.7 | top, top one-hand |  |
| 9 | Sageclaw (20070) | 83.8 |  |  |  | 83.8 | 81.4 | 83.8 | top, top one-hand, guide |  |
| 10 | Headmaster's Charge (13937) | 77.8 | 3.2 |  |  | 81.0 | 79.1 | 81.0 | top, top two-hand, guide |  |
| 11 | Hand of Edward the Odd (2243) | 79.6 |  |  |  | 79.6 | 77.7 | 79.6 | top, top one-hand, guide |  |
| 12 | Nanaya's Control Spire (280023) | 74.2 |  |  |  | 74.2 | 72.5 | 74.2 | top, top two-hand, guide |  |
| 13 | Rod of the Ogre Magi (18534) | 72.8 |  |  |  | 72.8 | 70.9 | 72.8 | top, top two-hand, guide |  |
| 14 | Lord Valthalak's Staff of Command (22335) | 65.1 |  |  |  | 65.1 | 72.1 | 65.1 | top, top two-hand, guide |  |
| 15 | Stoneflower Staff (18353) | 71.6 |  |  |  | 71.6 | 69.8 | 71.6 | top, top two-hand, guide |  |
| 16 | Staff of Sorrow (280082) | 59.2 |  |  |  | 59.2 | 70.4 | 59.2 | top, top two-hand, guide |  |
| 17 | Witchblade (13964) | 69.6 |  |  |  | 69.6 | 67.8 | 69.6 | top, top one-hand, guide |  |
| 18 | Gallowsbough (278664) | 68.8 |  |  |  | 68.8 | 67.0 | 68.8 | top, top two-hand |  |
| 19 | Hand of the Zealous (276397) | 68.8 |  |  |  | 68.8 | 66.9 | 68.8 | top, top two-hand, guide |  |
| 20 | Crackling Staff (19102) | 67.4 |  |  |  | 67.4 | 66.0 | 67.4 | top, top two-hand, guide |  |
| 21 | Grove Subjugator's Blade (287034) | 66.5 |  |  |  | 66.5 | 64.6 | 66.5 | top, top one-hand, guide |  |
| 22 | Mastersmith's Hammer (18048) | 58.8 |  |  |  | 58.8 | 65.7 | 58.8 | top one-hand, top, guide |  |
| 23 | Trindlehaven Staff (13161) | 64.0 |  |  |  | 64.0 | 62.7 | 64.0 | top |  |
| 24 | Clever Expeditionary's Spellblade (271928) | 63.8 |  |  |  | 63.8 | 62.3 | 63.8 | top, top one-hand, guide |  |
| 25 | Kindling Stave (11750) | 61.3 |  |  |  | 61.3 | 59.6 | 61.3 | top |  |
| 26 | Dancing Sliver (15854) | 60.5 |  |  |  | 60.5 | 59.1 | 60.5 | top |  |
| 27 | Wisepaw Totem (274420) | 60.2 |  |  |  | 60.2 | 58.9 | 60.2 | top |  |
| 28 | Blade of Eternal Darkness (17780) | 53.6 | 6.0 |  |  | 59.6 | 58.3 | 59.6 | top one-hand, guide |  |
| 29 | Energetic Rod (18321) | 59.5 |  |  |  | 59.5 | 58.0 | 59.5 | top one-hand, guide |  |
| 31 | Spire of the Stoneshaper (12532) | 57.7 |  |  |  | 57.7 | 56.4 | 57.7 | unvalued: unmodelled use |  |
| 83 | Impervious Giant (11921) | 11.7 |  |  |  | 11.7 | 19.3 | 11.7 | guide |  |
| 88 | The Unstoppable Force (19323) | 15.5 |  |  |  | 15.5 | 14.6 | 15.5 | unvalued: unmodelled chance on hit |  |
| 92 | Secare'alas, Edge of Shattering Skies (278461) | 0.0 |  |  |  | 0.0 | 10.9 | 0.0 | conditional |  |
| 98 | Bonecrusher (18420) | 7.8 |  |  |  | 7.8 | 7.3 | 7.8 | conditional |  |
| 107 | Deepscar Knucklebreaker (278555) | 3.9 |  |  |  | 3.9 | 3.7 | 3.9 | conditional |  |
| 111 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 2.7 | 2.7 | 2.7 | 2.7 | set partner |  |
| 129 | Fist of Stone (17733) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 135 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 137 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 143 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 144 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 147 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 149 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 158 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 159 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 164 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 166 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 171 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 172 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 181 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 197 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 198 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 233 | Lightcrest Hammer (276419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 236 | Beastbreaker (278222) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 242 | Abysswalker Greathammer (280206) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## offhand (31 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 20.1 | 16.4 |  |  | 36.5 | 36.2 | 36.5 | top, current |  |
| 2 | Therazane's Touch (19315) | 25.1 |  |  |  | 25.1 | 24.4 | 25.1 | top, guide |  |
| 3 | Book of the Dead (13353) | 2.1 | 16.4 |  |  | 18.5 | 18.6 | 18.5 | top |  |
| 4 | Spirit of Aquementas (11904) | 18.1 |  |  |  | 18.1 | 17.7 | 18.1 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 18.1 |  |  |  | 18.1 | 17.6 | 18.1 | top, guide |  |
| 6 | Tome of Arcane Domination (19308) | 17.6 |  |  |  | 17.6 | 17.0 | 17.6 | top, guide |  |
| 7 | Tome of the Lost (22253) | 16.5 |  |  |  | 16.5 | 16.2 | 16.5 | top, guide |  |
| 8 | High Councillor's Scepter of Magic (15941, suffix 990400) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top |  |
| 9 | Master's Rod of Magic (15942, suffix 990400) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top |  |
| 10 | Eternal Rod of Magic (15989, suffix 990400) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 15.6 |  |  |  | 15.6 | 15.2 | 15.6 | top |  |
| 15 | Mystical Orb of Magic (15938, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 16 | Councillor's Scepter of Magic (15939, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 17 | Opulent Scepter of Magic (15984, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 18 | Arachnidian Branch of Magic (15985, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 19 | Abjurer's Crystal of Magic (9944, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 20 | Duskwoven Branch of Magic (15936, suffix 990235) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top |  |
| 21 | Scepter of Interminable Focus (22329) | 8.9 |  |  |  | 8.9 | 12.7 | 8.9 | top, guide |  |
| 22 | Gossamer Rod of Magic (7557, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 23 | Bloodwoven Rod of Magic (15982, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 24 | Gaea's Scepter of Magic (15983, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 25 | Drakestone of Arcane Wrath (10796, suffix 1813) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 26 | Glowing Black Orb (20694) | 11.8 |  |  |  | 11.8 | 11.6 | 11.8 | top |  |
| 31 | Milli's Lexicon (18536) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | guide |  |
| 38 | Penelope's Rose (15805) | 7.6 |  |  |  | 7.6 | 7.5 | 7.6 | guide |  |
| 45 | Testament of Hope (13315) | 5.2 |  |  |  | 5.2 | 5.1 | 5.2 | unvalued: unmodelled use |  |
| 59 | Lapidis Tankard of Tidesippe (4696) | 0.7 |  |  |  | 0.7 | 0.8 | 0.7 | guide: unmodelled use |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Wild Court (278460) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | top, current |  |
| 2 | Swarming Idol (272430) | 0.0 | 4.6 |  |  | 4.6 | 4.6 | 4.6 | top, guide |  |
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


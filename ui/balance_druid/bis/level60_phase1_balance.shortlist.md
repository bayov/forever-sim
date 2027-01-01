# Shortlist: balance

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `4a08697619cacbc9644e`, in 21s. Each slot keeps the top 25 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.9% (below 17% spell hit).

Final set: spell hit 17.6% (above 17% spell hit).

Weights per point (the six largest):

- current: Crit 7.4479, SpellPenetration 1.5097, SpellHaste 0.9700, SpellPower 0.8631, SpellDamage 0.8631, Hit 0.7382
- below 17% spell hit: Hit 8.6775, Crit 6.9974, SpellPenetration 1.5190, SpellHaste 1.3168, SpellPower 0.8412, SpellDamage 0.8412
- above 17% spell hit: Crit 7.4309, SpellPenetration 1.5147, SpellPower 0.8643, SpellDamage 0.8643, SpellHaste 0.7317, ArcanePower 0.5676

## head (46 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 36.0 |  |  |  | 36.0 | 49.3 | 34.7 | top, current |  |
| 2 | Crown of the Hollow Queen (278615) | 33.2 |  |  |  | 33.2 | 40.0 | 32.5 | top |  |
| 3 | Spellweaver's Turban (22267) | 29.2 |  |  |  | 29.2 | 36.5 | 28.5 | top, guide |  |
| 4 | Feralheart Cowl (226773) | 32.8 |  |  | 3.3 | 36.1 | 34.6 | 36.2 | top, guide |  |
| 5 | Grovekeeper Cowl (280998) | 20.6 |  |  | 6.0 | 26.5 | 33.5 | 25.8 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Tempestwing Circlet (278280) | 33.0 |  |  |  | 33.0 | 31.1 | 33.0 | top |  |
| 7 | Circlet of Preserved Moments (278940) | 29.2 |  |  |  | 29.2 | 27.8 | 29.3 | top |  |
| 8 | Master's Hat of Magic (10250, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top, guide |  |
| 9 | Adventurer's Bandana of Magic (10261, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 10 | Eternal Crown of Magic (14332, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 11 | Supreme Crown of Magic (15439, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 12 | High Councillor's Circlet of Magic (10139, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 13 | Mighty Helmet of Magic (10150, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 14 | Nightshade Helmet of Magic (10226, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 15 | Celestial Crown of Magic (14312, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 16 | Resplendent Circlet of Magic (14322, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 17 | Grand Crown of Magic (15193, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 18 | Crimson Felt Hat (18727) | 27.5 |  |  |  | 27.5 | 26.6 | 27.6 | top, guide |  |
| 19 | Hood of Twisted Renewal (278247) | 27.1 |  |  |  | 27.1 | 25.4 | 27.1 | top |  |
| 20 | Elegant Circlet of Magic (10219, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.2 | 25.9 | top |  |
| 21 | Bonecaster's Crown of Magic (14307, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.2 | 25.9 | top |  |
| 22 | Peerless Headband of Magic (15430, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.2 | 25.9 | top |  |
| 23 | Councillor's Circlet of Magic (10097, suffix 990527) | 25.0 |  |  |  | 25.0 | 24.4 | 25.1 | top |  |
| 24 | Wanderer's Hat of Magic (10111, suffix 990527) | 25.0 |  |  |  | 25.0 | 24.4 | 25.1 | top |  |
| 25 | Praetorian Coif of Magic (15185, suffix 990527) | 25.0 |  |  |  | 25.0 | 24.4 | 25.1 | top |  |
| 26 | Living Crown (252561) | 24.5 |  |  |  | 24.5 | 23.5 | 24.6 | guide |  |
| 27 | Mask of the Unforgiven (13404) | 8.9 |  |  |  | 8.9 | 24.4 | 7.4 | guide |  |
| 32 | The Postmaster's Band (13390) | 17.0 |  |  | 6.6 | 23.6 | 22.6 | 23.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 35 | Feralheart Headdress (226786) | 19.7 |  |  | 3.3 | 23.0 | 21.9 | 23.0 | set partner |  |
| 40 | Soothsayer's Headdress (17740) | 22.3 |  |  |  | 22.3 | 21.4 | 22.3 | guide |  |
| 41 | Helm of the New Moon (22407) | 22.1 |  |  |  | 22.1 | 21.2 | 22.2 | guide |  |
| 46 | Ragnar's Favorite Hat (270123) | 17.6 |  |  |  | 17.6 | 21.2 | 17.3 | guide |  |
| 47 | Dreadmist Mask (16698) | 15.8 |  |  | 5.2 | 21.0 | 20.0 | 21.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Magister's Crown (16686) | 14.4 |  |  | 5.2 | 19.5 | 18.4 | 19.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Devout Crown (16693) | 9.9 |  |  | 5.2 | 15.1 | 14.3 | 15.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Grovekeeper Cover (280977) | 12.4 |  |  | 1.9 | 14.4 | 13.7 | 14.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 71 | Feralheart Cap (226792) | 9.7 |  |  | 3.3 | 13.0 | 12.2 | 13.0 | set partner |  |
| 72 | Wildheart Cowl (16720) | 7.6 |  |  | 5.2 | 12.8 | 12.1 | 12.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Stormrage Cover (16900) | 5.1 |  |  |  | 5.1 | 4.2 | 5.1 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Feralheart Faceguard (226801) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 95 | Grovekeeper Antlers (280992) | 3.2 |  |  |  | 3.2 | 2.7 | 3.2 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 113 | Shadowcraft Cap (16707) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 121 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 129 | Grovekeeper Headdress (280986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 132 | Defias Enforcer's Mask (287019) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (35 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 25.1 |  |  |  | 25.1 | 33.1 | 24.3 | top, current |  |
| 2 | Shockseed Amulet (278546) | 24.9 |  |  |  | 24.9 | 24.2 | 24.9 | top |  |
| 3 | Orb of the Darkmoon (19426) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 9.8 |  |  |  | 9.8 | 17.3 | 9.1 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 8.2 |  |  |  | 8.2 | 15.7 | 7.4 | top |  |
| 6 | Whisperchain Amulet (278453) | 14.4 |  |  |  | 14.4 | 13.7 | 14.3 | top |  |
| 7 | Hunter's Trophy (278980) | 1.2 |  |  |  | 1.2 | 13.9 | 0.0 | top, conditional |  |
| 8 | Beads of Ogre Mojo (22149) | 13.2 |  |  |  | 13.2 | 12.5 | 13.2 | top |  |
| 9 | Umbrinoth's Heart (278913) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | top |  |
| 10 | Emberfury Talisman (12929) | 12.6 |  |  |  | 12.6 | 12.0 | 12.6 | top, guide |  |
| 11 | Lady Maye's Pendant (14558) | 12.6 |  |  |  | 12.6 | 11.8 | 12.6 | top, guide |  |
| 12 | Star of Mystaria (12103) | 2.1 |  |  |  | 2.1 | 12.2 | 1.1 | top, guide |  |
| 13 | Skywarden Pendant (278298) | 4.5 |  |  |  | 4.5 | 12.2 | 3.7 | top |  |
| 14 | Archlight Talisman (15856) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | top |  |
| 15 | Illegible Dogtags (274384) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 16 | Demon Worshipper's Necklace (287035) | 11.6 |  |  |  | 11.6 | 11.0 | 11.6 | top, conditional |  |
| 17 | Horn of Ve'han (275736) | 1.0 |  |  |  | 1.0 | 11.3 | 0.0 | top |  |
| 18 | Locket of Forbidden Love (279498) | 11.2 |  |  |  | 11.2 | 10.5 | 11.1 | top |  |
| 19 | Museum Keeper's Chain (281636) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | top |  |
| 20 | Frost's Whisper Pendant (281281) | 10.4 |  |  |  | 10.4 | 10.1 | 10.4 | top |  |
| 21 | Eskhandar's Collar (18205) | 7.4 |  |  | 2.8 | 10.2 | 9.8 | 10.2 | top |  |
| 22 | Tempest Talisman (18317) | 10.2 |  |  |  | 10.2 | 9.5 | 10.1 | top |  |
| 23 | Animated Chain Necklace (18723) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top |  |
| 24 | Seed of Unreason (278271) | 8.9 |  |  |  | 8.9 | 8.2 | 8.9 | top |  |
| 25 | Everstaring Abomination Eye (284097) | 0.7 |  |  |  | 0.7 | 8.7 | 0.0 | top |  |
| 26 | Beads of Ogre Might (22150) | 0.7 |  |  |  | 0.7 | 8.7 | 0.0 | top |  |
| 29 | Braided Seer Stones (282019) | 8.6 |  |  |  | 8.6 | 8.4 | 8.7 | top |  |
| 30 | Jeweled Amulet of Cainwyn (1443) | 8.1 |  |  |  | 8.1 | 7.5 | 8.1 | top |  |
| 31 | High Order Pendant (281286) | 7.8 |  |  |  | 7.8 | 7.3 | 7.8 | top |  |
| 32 | Feardred's Cleansed Amulet (259892) | 7.8 |  |  |  | 7.8 | 7.6 | 7.8 | top |  |
| 33 | Elder Magus Pendant (18397) | 7.7 |  |  |  | 7.7 | 7.2 | 7.7 | top |  |
| 34 | Mark of Fordring (15411) | 7.4 |  |  |  | 7.4 | 7.0 | 7.4 | top |  |
| 73 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 74 | Lady Alizabeth's Pendant (13002) | 0.0 |  |  |  | 0.0 | 0.1 | 0.0 | guide |  |
| 103 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (46 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 31.0 |  |  |  | 31.0 | 41.9 | 29.9 | top, current |  |
| 2 | Auroral Epaulets (278607) | 25.6 |  |  |  | 25.6 | 41.4 | 24.1 | top, guide |  |
| 3 | Mantle of Malignant Ascension (279482) | 33.3 |  |  |  | 33.3 | 31.8 | 33.4 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 22.2 |  |  |  | 22.2 | 32.3 | 21.2 | top |  |
| 5 | Grovekeeper Shoulderpads (280999) | 24.3 |  |  | 6.0 | 30.2 | 29.4 | 30.3 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Feralheart Spaulders (226778) | 19.1 |  |  | 3.3 | 22.4 | 29.6 | 21.7 | top, guide |  |
| 7 | Grovekeeper Shoulderpads (273886) | 21.4 |  |  | 6.0 | 27.3 | 26.6 | 27.4 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Ironfeather Shoulders (15067) | 16.2 |  |  | 8.6 | 24.8 | 23.9 | 24.9 | top, guide |  |
| 9 | Mantle of the Timbermaw (19050) | 24.2 |  |  |  | 24.2 | 23.0 | 24.2 | top, guide |  |
| 10 | Argent Shoulders (19059) | 21.6 |  |  |  | 21.6 | 21.1 | 21.6 | top, guide |  |
| 11 | Master's Mantle of Magic (10253, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top |  |
| 12 | Adventurer's Shoulders of Magic (10263, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top |  |
| 13 | Eternal Spaulders of Magic (14335, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top |  |
| 14 | Supreme Shoulders of Magic (15441, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top |  |
| 15 | Spritewing Mantle (278263) | 20.3 |  |  |  | 20.3 | 18.9 | 20.3 | top |  |
| 16 | Burial Shawl (18681) | 19.9 |  |  |  | 19.9 | 18.9 | 19.9 | top, guide |  |
| 17 | High Councillor's Mantle of Magic (10142, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 18 | Mighty Spaulders of Magic (10153, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 19 | Elegant Mantle of Magic (10210, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 20 | Nightshade Spaulders of Magic (10228, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 21 | Resplendent Epaulets of Magic (14325, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 22 | Celestial Pauldrons of Magic (14316, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 23 | Peerless Shoulders of Magic (15432, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 24 | Grand Shoulders of Magic (15693, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 29 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.2 | top |  |
| 34 | Dreadmist Mantle (16701) | 11.9 |  |  | 5.2 | 17.1 | 16.4 | 17.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Halycon's Muzzle (13961) | 16.0 |  |  |  | 16.0 | 15.1 | 16.0 | guide |  |
| 42 | Highlander's Epaulets (20061) | 13.1 |  |  | 2.8 | 15.9 | 15.2 | 15.9 | set partner |  |
| 44 | Magister's Mantle (16689) | 10.5 |  |  | 5.2 | 15.7 | 14.8 | 15.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Theramore Shoulders (271954) | 14.7 |  |  |  | 14.7 | 13.7 | 14.8 | guide |  |
| 50 | Wildheart Spaulders (16718) | 9.0 |  |  | 5.2 | 14.1 | 13.5 | 14.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Truestrike Shoulders (12927) | 1.1 |  |  |  | 1.1 | 13.0 | 0.0 | guide |  |
| 57 | Grovekeeper Pauldrons (280976) | 10.9 |  |  | 1.9 | 12.9 | 12.3 | 12.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 60 | Devout Mantle (16695) | 6.9 |  |  | 5.2 | 12.0 | 11.4 | 12.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Feralheart Mantle (226785) | 8.2 |  |  | 3.3 | 11.5 | 11.0 | 11.5 | set partner |  |
| 66 | Grovekeeper Pauldrons (273894) | 8.9 |  |  | 1.9 | 10.8 | 10.3 | 10.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 71 | Feralheart Epaulets (226790) | 5.5 |  |  | 3.3 | 8.8 | 8.3 | 8.8 | set partner |  |
| 77 | Stormshroud Shoulders (15058) | 7.4 |  |  |  | 7.4 | 7.0 | 7.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 83 | Defias Enforcer's Shoulderpads (276741) | 3.7 |  |  |  | 3.7 | 3.5 | 3.7 | unvalued: set not in the sim |  |
| 85 | Feralheart Pauldrons (226798) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 93 | Grovekeeper Mantle (280993) | 2.3 |  |  |  | 2.3 | 1.9 | 2.3 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 95 | Grovekeeper Mantle (273890) | 1.9 |  |  |  | 1.9 | 1.6 | 1.9 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 97 | Shadowcraft Spaulders (16708) | 0.1 |  |  |  | 0.1 | 1.7 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 124 | Grovekeeper Spaulders (273898) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 127 | Grovekeeper Spaulders (280987) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## back (29 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 22.1 |  |  |  | 22.1 | 29.7 | 21.4 | top, current |  |
| 2 | Astral Veil (278539) | 18.8 |  |  |  | 18.8 | 26.9 | 18.0 | top |  |
| 3 | Arcanoweave Cloak (272411) | 15.8 |  |  |  | 15.8 | 23.2 | 15.1 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 21.0 |  |  |  | 21.0 | 20.1 | 21.1 | top |  |
| 5 | Drape of the Black March (278917) | 19.9 |  |  |  | 19.9 | 18.9 | 19.9 | top |  |
| 6 | Eskhandar's Pelt (18204) | 8.2 |  |  | 2.8 | 11.0 | 18.4 | 10.2 | top, conditional |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top, guide |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 11 | High Councillor's Cloak of Magic (10138, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 12 | Mighty Cloak of Magic (10148, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 13 | Mercurial Cloak of Magic (10159, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 14 | Elegant Cloak of Magic (10212, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 15 | Nightshade Cloak of Magic (10224, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 16 | Eternal Cloak of Magic (14331, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 17 | Magnificent Cloak of Magic (15671, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 18 | Triumphant Cloak of Magic (15681, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 19 | Hide of the Wild (18510) | 13.7 |  |  |  | 13.7 | 13.1 | 13.7 | top, guide |  |
| 20 | Spritecaster Cape (11623) | 13.1 |  |  |  | 13.1 | 12.6 | 13.1 | top, guide |  |
| 21 | Amplifying Cloak (18350) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | top, guide |  |
| 22 | Cloak of Earth and Sky (279270) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | top, guide |  |
| 23 | Councillor's Cloak of Magic (10098, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 26 | Engraved Cape of Magic (10231, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 27 | Celestial Cape of Magic (14313, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 29 | Grand Cloak of Magic (15190, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 41 | Shroud of the Exile (15421) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | guide |  |
| 42 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | guide |  |
| 54 | Cloak of the Cosmos (18389) | 8.3 |  |  |  | 8.3 | 7.7 | 8.3 | guide |  |

## chest (48 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 29.3 |  |  |  | 29.3 | 44.2 | 27.9 | top |  |
| 2 | Starshaper Vestments (278307) | 41.9 |  |  |  | 41.9 | 40.1 | 42.0 | top, current |  |
| 3 | Feralheart Vest (226776) | 34.4 |  |  | 3.3 | 37.7 | 36.7 | 37.8 | top, guide |  |
| 4 | Vest of Unshackled Beasts (278541) | 37.2 |  |  |  | 37.2 | 35.9 | 37.2 | top, conditional |  |
| 5 | Grovekeeper Vest (281000) | 20.5 |  |  | 6.0 | 26.4 | 35.8 | 25.5 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Darlissa's Embrace (278964) | 35.0 |  |  |  | 35.0 | 34.3 | 35.0 | top |  |
| 7 | Robes of Dark Summons (280057) | 19.5 |  |  |  | 19.5 | 33.3 | 18.2 | top, guide |  |
| 8 | Alanna's Embrace (13314) | 30.6 |  |  |  | 30.6 | 29.6 | 30.7 | top, guide |  |
| 9 | Master's Vest of Magic (10246, suffix 990589) | 29.3 |  |  |  | 29.3 | 28.6 | 29.4 | top, guide |  |
| 10 | Master's Robe of Magic (10254, suffix 990589) | 29.3 |  |  |  | 29.3 | 28.6 | 29.4 | top |  |
| 11 | Adventurer's Tunic of Magic (10264, suffix 990589) | 29.3 |  |  |  | 29.3 | 28.6 | 29.4 | top |  |
| 12 | Eternal Chestguard of Magic (14328, suffix 990589) | 29.3 |  |  |  | 29.3 | 28.6 | 29.4 | top |  |
| 13 | Eternal Wraps of Magic (14336, suffix 990589) | 29.3 |  |  |  | 29.3 | 28.6 | 29.4 | top |  |
| 14 | Supreme Breastplate of Magic (15442, suffix 990589) | 29.3 |  |  |  | 29.3 | 28.6 | 29.4 | top |  |
| 15 | Ironfeather Breastplate (15066) | 20.1 |  |  | 8.6 | 28.7 | 28.0 | 28.8 | top, guide |  |
| 16 | High Councillor's Tunic of Magic (10135, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 17 | High Councillor's Robe of Magic (10143, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 18 | Mighty Tunic of Magic (10151, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 19 | Nightshade Tunic of Magic (10220, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 20 | Resplendent Tunic of Magic (14318, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 21 | Resplendent Robes of Magic (14326, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 22 | Elegant Robes of Magic (10215, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 23 | Elegant Tunic of Magic (10218, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 24 | Celestial Tunic of Magic (14308, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 25 | Celestial Silk Robes of Magic (14317, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 26 | Grand Breastplate of Magic (15195, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 27 | Peerless Armor of Magic (15433, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 33 | Robe of Everlasting Night (18385) | 25.4 |  |  |  | 25.4 | 24.5 | 25.5 | guide |  |
| 34 | The Postmaster's Tunic (13388) | 18.8 |  |  | 6.6 | 25.4 | 24.4 | 25.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 47 | Fernpulse Jerkin (15786) | 23.7 |  |  |  | 23.7 | 22.9 | 23.8 | guide |  |
| 51 | Chestplate of Tranquility (18373) | 23.1 |  |  |  | 23.1 | 22.0 | 23.1 | guide |  |
| 59 | Tunic of the Crescent Moon (22409) | 22.4 |  |  |  | 22.4 | 21.2 | 22.4 | guide |  |
| 64 | Magister's Robes (16688) | 14.9 |  |  | 5.2 | 20.1 | 19.0 | 20.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Feralheart Embrace (226783) | 13.0 |  |  | 3.3 | 16.3 | 15.6 | 16.3 | set partner |  |
| 80 | Grovekeeper Chestguard (280974) | 13.9 |  |  | 1.9 | 15.9 | 15.0 | 15.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 84 | Devout Robe (16690) | 9.9 |  |  | 5.2 | 15.1 | 14.3 | 15.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Stormshroud Armor (15056) | 14.9 |  |  |  | 14.9 | 14.0 | 14.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 89 | Dreadmist Robe (16700) | 7.9 |  |  | 5.2 | 13.1 | 12.6 | 13.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Feralheart Tunic (226795) | 9.4 |  |  | 3.3 | 12.7 | 11.9 | 12.7 | set partner |  |
| 96 | Wildheart Vest (16706) | 6.7 |  |  | 5.2 | 11.9 | 11.3 | 11.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Tunic of the Restless (278449) | 1.0 |  |  |  | 1.0 | 11.3 | 0.0 | conditional |  |
| 112 | Shadowcraft Tunic (16721) | 0.6 |  |  |  | 0.6 | 7.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Feralheart Armor (226804) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 124 | Grovekeeper Leathers (280994) | 2.4 |  |  |  | 2.4 | 2.0 | 2.4 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 133 | Cadaverous Armor (14637) | 0.0 |  |  | 0.3 | 0.3 | 0.3 | 0.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 166 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 171 | Grovekeeper Armor (280988) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 173 | Defias Enforcer's Chest (287020) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (45 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 22.0 |  |  |  | 22.0 | 21.3 | 22.0 | top, current |  |
| 2 | Moonwake Bands (278210) | 13.7 |  |  |  | 13.7 | 21.3 | 13.0 | top |  |
| 3 | Dryad's Wrist Bindings (19595) | 20.3 |  |  |  | 20.3 | 19.6 | 20.3 | top |  |
| 4 | Dreamsap Wristguards (278542) | 12.7 |  |  |  | 12.7 | 20.1 | 12.0 | top |  |
| 5 | Dryad's Wrist Bindings (19596) | 18.2 |  |  |  | 18.2 | 17.6 | 18.3 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 7 | Mighty Armsplints of Magic (10147, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top, guide |  |
| 8 | Master's Bracers of Magic (10248, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top, guide |  |
| 9 | Adventurer's Bracers of Magic (10256, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 10 | Eternal Bindings of Magic (14330, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 11 | Supreme Bracers of Magic (15436, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 12 | Elegant Bracers of Magic (10213, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 13 | Nightshade Armguards of Magic (10223, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 14 | Resplendent Bracelets of Magic (14320, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 15 | Grand Armguards of Magic (15188, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 16 | Nightwarden Bindings (278977) | 1.1 |  |  |  | 1.1 | 13.0 | 0.0 | top |  |
| 17 | Councillor's Cuffs of Magic (10096, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 18 | Wanderer's Bracers of Magic (10107, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 19 | Mystical Bracers of Magic (10173, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 20 | Cinderhide Armsplints of Magic (11764, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 21 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 22 | Celestial Bindings of Magic (14311, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 23 | Peerless Bracers of Magic (15425, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 24 | Shackles of Lost Sisters (278505) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 25 | Duskwoven Bracers of Magic (10059, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 27 | Arachnidian Bracelets of Magic (14291, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 29 | Jadefire Bracelets of Magic (15387, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 30 | Feralheart Wraps (226775) | 8.7 |  |  | 3.3 | 12.0 | 11.5 | 12.0 | guide |  |
| 31 | Sublime Wristguards (18497) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | guide |  |
| 32 | Darkwater Bracers of Arcane Wrath (10800, suffix 1813) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | guide |  |
| 34 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | guide |  |
| 36 | Dreadmist Bracers (16703) | 6.1 |  |  | 5.2 | 11.3 | 10.9 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Runecloth Cuffs (254123) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | guide |  |
| 40 | Magister's Bindings (16683) | 5.1 |  |  | 5.2 | 10.3 | 10.0 | 10.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Runic Leather Bracers (15092) | 10.3 |  |  |  | 10.3 | 9.7 | 10.3 | guide |  |
| 42 | Wildheart Bracers (16714) | 5.0 |  |  | 5.2 | 10.2 | 9.7 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Feralheart Bindings (226782) | 6.6 |  |  | 3.3 | 10.0 | 9.6 | 10.0 | set partner |  |
| 44 | Devout Bracers (16697) | 4.8 |  |  | 5.2 | 9.9 | 9.6 | 9.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Blackmist Armguards (12966) | 0.7 |  |  |  | 0.7 | 8.7 | 0.0 | guide |  |
| 59 | Sacred Bangle (260183) | 6.9 |  |  |  | 6.9 | 6.7 | 6.9 | guide |  |
| 65 | Feralheart Bands (226788) | 1.5 |  |  | 3.3 | 4.8 | 4.5 | 4.8 | set partner |  |
| 68 | Feralheart Wristguards (226796) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 88 | Shadowcraft Bracers (16710) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Malefic Bracers (18700) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 101 | Bands of the Abyss (278435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## hands (48 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 20.7 |  |  |  | 20.7 | 35.4 | 19.1 | top |  |
| 2 | Gloves of Distant Self (278971) | 35.3 |  |  |  | 35.3 | 33.6 | 35.4 | top, current |  |
| 3 | Grips of Influence (278552) | 29.9 |  |  |  | 29.9 | 29.2 | 29.9 | top |  |
| 4 | Grovekeeper Grips (281003) | 22.4 |  |  | 6.0 | 28.4 | 27.4 | 28.4 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Gloves of Unbound Thought (279485) | 26.2 |  |  |  | 26.2 | 24.8 | 26.2 | top |  |
| 6 | Grovekeeper Grips (273885) | 19.5 |  |  | 6.0 | 25.5 | 24.6 | 25.5 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 7 | Grips of Tortured Worlds (278923) | 24.4 |  |  |  | 24.4 | 22.8 | 24.4 | top |  |
| 8 | Sandworm Skin Gloves (20716) | 24.1 |  |  |  | 24.1 | 23.4 | 24.1 | top |  |
| 9 | Feralheart Hands (226777) | 18.5 |  |  | 3.3 | 21.8 | 21.1 | 21.9 | top, guide |  |
| 10 | Master's Gloves of Magic (10251, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top, guide |  |
| 11 | Adventurer's Gloves of Magic (10260, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top |  |
| 12 | Eternal Gloves of Magic (14333, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top |  |
| 13 | Supreme Gloves of Magic (15438, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top, guide |  |
| 14 | Hands of Power (13253) | 21.3 |  |  |  | 21.3 | 20.6 | 21.4 | top, guide |  |
| 15 | High Councillor's Gloves of Magic (10140, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 16 | Mighty Gauntlets of Magic (10149, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 17 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 18 | Grand Gauntlets of Magic (15192, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 19 | Elegant Gloves of Magic (10214, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 20 | Nightshade Gloves of Magic (10225, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 21 | Celestial Handwraps of Magic (14314, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 22 | Peerless Gloves of Magic (15429, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 23 | Earth Warder's Gloves (21318) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 24 | Gloves of Flourishing Grace (278407) | 18.3 |  |  |  | 18.3 | 17.3 | 18.3 | top |  |
| 25 | Hands of the Ancestors (278947) | 18.1 |  |  |  | 18.1 | 17.3 | 18.2 | top |  |
| 28 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.2 | top |  |
| 29 | Grovekeeper Handguards (280965) | 16.1 |  |  | 1.9 | 18.0 | 17.0 | 18.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 30 | Compound Gloves (287018) | 10.2 |  |  |  | 10.2 | 17.9 | 9.5 | top, guide |  |
| 31 | Slaghide Gauntlets of Arcane Wrath (13258, suffix 1820) | 17.6 |  |  |  | 17.6 | 17.0 | 17.6 | guide |  |
| 41 | Grovekeeper Handguards (273893) | 13.9 |  |  | 1.9 | 15.8 | 14.9 | 15.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 42 | Withering Grips (280064) | 15.8 |  |  |  | 15.8 | 15.1 | 15.8 | guide |  |
| 43 | Stormshroud Gloves (21278) | 8.2 |  |  |  | 8.2 | 15.7 | 7.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 46 | Dreadmist Wraps (16705) | 2.2 |  |  | 5.2 | 7.4 | 15.1 | 6.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Magister's Gloves (16684) | 8.3 |  |  | 5.2 | 13.5 | 13.0 | 13.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Ogreseer Fists (11665) | 12.9 |  |  |  | 12.9 | 12.3 | 12.9 | guide |  |
| 55 | Feralheart Gauntlets (226784) | 8.7 |  |  | 3.3 | 12.0 | 11.6 | 12.0 | set partner |  |
| 61 | Devout Gloves (16692) | 6.0 |  |  | 5.2 | 11.1 | 10.8 | 11.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Wildheart Gloves (16717) | 4.9 |  |  | 5.2 | 10.1 | 9.8 | 10.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Feralheart Fists (226793) | 1.6 |  |  | 3.3 | 4.9 | 4.7 | 5.0 | set partner |  |
| 87 | Godhunter Grips (278390) | 0.4 |  |  |  | 0.4 | 4.3 | 0.0 | conditional |  |
| 89 | Feralheart Grips (226802) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 92 | Grovekeeper Mitts (280997) | 2.1 |  |  |  | 2.1 | 1.7 | 2.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 99 | Grovekeeper Mitts (273889) | 1.8 |  |  |  | 1.8 | 1.5 | 1.8 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 112 | Cadaverous Gloves (14640) | 0.0 |  |  | 0.3 | 0.3 | 0.3 | 0.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 115 | Shadowcraft Gloves (16712) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Grovekeeper Gauntlets (273897) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 136 | Vaelorian's Clutches (278264) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 139 | Grovekeeper Gauntlets (280991) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## waist (41 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildkeeper's Cord (278204) | 16.7 |  |  |  | 16.7 | 28.0 | 15.6 | top, current |  |
| 2 | Belt of the Archmage (18405) | 27.3 |  |  |  | 27.3 | 25.9 | 27.3 | top, guide |  |
| 3 | Highlander's Cloth Girdle (20047) | 20.5 |  |  | 2.8 | 23.3 | 22.3 | 23.3 | top |  |
| 4 | Cincture of Possession (278428) | 23.1 |  |  |  | 23.1 | 22.3 | 23.1 | top |  |
| 5 | Feralheart Sash (226772) | 19.2 |  |  | 3.3 | 22.5 | 21.4 | 22.5 | top, guide |  |
| 6 | Webwoven Sash (278659) | 14.6 |  |  |  | 14.6 | 21.7 | 13.8 | top, conditional |  |
| 7 | Ban'thok Sash (11662) | 12.7 |  |  |  | 12.7 | 20.1 | 12.0 | top, guide |  |
| 8 | High Councillor's Sash of Magic (10144, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 9 | Master's Belt of Magic (10255, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top, guide |  |
| 10 | Adventurer's Belt of Magic (10259, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 11 | Eternal Cord of Magic (14337, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 12 | Supreme Sash of Magic (15434, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 13 | Belt of Restorative Gales (278272) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 14 | Mighty Girdle of Magic (10145, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 15 | Elegant Belt of Magic (10216, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 16 | Nightshade Girdle of Magic (10221, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 17 | Resplendent Belt of Magic (14327, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 18 | Defiance Waistcord (278986) | 18.9 |  |  |  | 18.9 | 17.9 | 18.9 | top |  |
| 19 | Bonecaster's Belt of Magic (14304, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.2 | top |  |
| 20 | Celestial Belt of Magic (14309, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.2 | top |  |
| 21 | Grand Belt of Magic (15191, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.2 | top |  |
| 22 | Peerless Belt of Magic (15428, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.2 | top |  |
| 23 | Elunite Cord (272401) | 17.7 |  |  |  | 17.7 | 16.6 | 17.7 | top, guide |  |
| 24 | Moonsplitter Cord (278308) | 10.3 |  |  |  | 10.3 | 17.4 | 9.5 | top |  |
| 25 | Councillor's Sash of Magic (10103, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 27 | Mystical Belt of Magic (10180, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 28 | Swashbuckler's Belt of Magic (10190, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 29 | Praetorian Girdle of Magic (15180, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 30 | Jadefire Belt of Magic (15388, suffix 990433) | 17.3 |  |  |  | 17.3 | 16.8 | 17.3 | top |  |
| 32 | Dreadmist Belt (16702) | 11.6 |  |  | 5.2 | 16.7 | 16.2 | 16.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Girdle of Insight (18504) | 16.7 |  |  |  | 16.7 | 15.7 | 16.7 | guide |  |
| 36 | Magister's Belt (16685) | 11.0 |  |  | 5.2 | 16.1 | 15.4 | 16.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Crystallized Girdle (12606) | 14.3 |  |  |  | 14.3 | 13.5 | 14.3 | guide |  |
| 48 | Devout Belt (16696) | 6.7 |  |  | 5.2 | 11.9 | 11.2 | 11.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Feralheart Cord (226780) | 8.2 |  |  | 3.3 | 11.5 | 11.0 | 11.5 | set partner |  |
| 52 | Wildheart Belt (16716) | 6.2 |  |  | 5.2 | 11.4 | 10.8 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Elunar Belt (260182) | 11.2 |  |  |  | 11.2 | 11.0 | 11.3 | guide |  |
| 56 | Feralheart Girdle (226789) | 2.3 |  |  | 3.3 | 5.6 | 10.9 | 5.1 | set partner |  |
| 79 | Feralheart Waistguard (226797) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 95 | Cadaverous Belt (14636) | 0.0 |  |  | 0.3 | 0.3 | 0.3 | 0.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 97 | Shadowcraft Belt (16713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Miststalker Leggings (278414) | 47.9 |  |  |  | 47.9 | 45.9 | 47.9 | top, current |  |
| 2 | Ironfeather Leggings (252486) | 43.2 |  |  |  | 43.2 | 41.4 | 43.2 | top, guide |  |
| 3 | Wildweave Pants (278389) | 27.9 |  |  |  | 27.9 | 39.4 | 26.7 | top |  |
| 4 | Dreadspun Legwraps (278934) | 28.3 |  |  |  | 28.3 | 39.0 | 27.2 | top |  |
| 5 | Moonscribe Trousers (278520) | 28.4 |  |  |  | 28.4 | 34.8 | 27.7 | top |  |
| 6 | Cabochon-Stitched Leggings (278663) | 33.7 |  |  |  | 33.7 | 32.3 | 33.7 | top |  |
| 7 | Grovekeeper Trousers (281001) | 23.4 |  |  | 6.0 | 29.4 | 28.3 | 29.4 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | High Councillor's Pants of Magic (10141, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 9 | Mighty Leggings of Magic (10152, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top, guide |  |
| 10 | Master's Leggings of Magic (10252, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top, guide |  |
| 11 | Adventurer's Legguards of Magic (10262, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 12 | Eternal Sarong of Magic (14334, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 13 | Supreme Leggings of Magic (15440, suffix 990558) | 28.5 |  |  |  | 28.5 | 27.8 | 28.5 | top |  |
| 14 | Skyshroud Leggings (13170) | 27.8 |  |  |  | 27.8 | 26.8 | 27.9 | top, guide |  |
| 15 | Elegant Leggings of Magic (10217, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top, guide |  |
| 16 | Nightshade Leggings of Magic (10227, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 17 | Grand Legguards of Magic (15194, suffix 990568) | 27.6 |  |  |  | 27.6 | 26.9 | 27.7 | top |  |
| 18 | Feralheart Kilt (226779) | 24.2 |  |  | 3.3 | 27.5 | 26.5 | 27.5 | top, guide |  |
| 19 | Sentinel's Silk Leggings (22752) | 27.3 |  |  |  | 27.3 | 26.1 | 27.3 | top |  |
| 20 | Grovekeeper Trousers (273884) | 21.2 |  |  | 6.0 | 27.2 | 26.2 | 27.2 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Leggings of Arcana (12756) | 26.6 |  |  |  | 26.6 | 25.5 | 26.6 | top |  |
| 22 | Celestial Kilt of Magic (14315, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.2 | 25.9 | top |  |
| 23 | Resplendent Sarong of Magic (14324, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.2 | 25.9 | top |  |
| 24 | Peerless Leggings of Magic (15431, suffix 990537) | 25.9 |  |  |  | 25.9 | 25.2 | 25.9 | top |  |
| 27 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 25.0 |  |  |  | 25.0 | 24.4 | 25.1 | top |  |
| 41 | Luminary Kilt (11823) | 22.2 |  |  |  | 22.2 | 21.2 | 22.3 | guide |  |
| 46 | The Postmaster's Trousers (13389) | 14.5 |  |  | 6.6 | 21.1 | 20.3 | 21.1 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 49 | Magister's Leggings (16687) | 9.2 |  |  | 5.2 | 14.3 | 20.9 | 13.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Dreadmist Leggings (16699) | 12.6 |  |  | 5.2 | 17.8 | 17.2 | 17.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Grovekeeper Legguards (280971) | 14.8 |  |  | 1.9 | 16.8 | 15.9 | 16.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 66 | Ghostloom Leggings (14545) | 15.9 |  |  |  | 15.9 | 15.1 | 15.9 | guide |  |
| 70 | Stormshroud Pants (15057) | 14.9 |  |  |  | 14.9 | 14.0 | 14.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 72 | Feralheart Pants (226787) | 11.2 |  |  | 3.3 | 14.6 | 13.9 | 14.6 | set partner |  |
| 73 | Grovekeeper Legguards (273892) | 12.6 |  |  | 1.9 | 14.5 | 13.8 | 14.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 74 | Devout Skirt (16694) | 9.4 |  |  | 5.2 | 14.5 | 14.0 | 14.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Wildheart Kilt (16719) | 9.2 |  |  | 5.2 | 14.4 | 13.8 | 14.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Defias Enforcer's Legguards (276746) | 0.7 |  |  |  | 0.7 | 8.7 | 0.0 | unvalued: set not in the sim |  |
| 107 | Feralheart Trousers (226791) | 2.0 |  |  | 3.3 | 5.3 | 4.9 | 5.3 | set partner |  |
| 109 | Feralheart Legguards (226799) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 111 | Grovekeeper Kilt (280995) | 2.9 |  |  |  | 2.9 | 2.4 | 2.9 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 114 | Grovekeeper Kilt (273888) | 2.6 |  |  |  | 2.6 | 2.1 | 2.6 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 124 | Cadaverous Leggings (14638) | 0.0 |  |  | 0.3 | 0.3 | 0.3 | 0.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 128 | Shadowcraft Pants (16709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Grovekeeper Leggings (273896) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 153 | Grovekeeper Leggings (280989) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## feet (47 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 15.9 |  |  |  | 15.9 | 30.3 | 14.6 | top, current |  |
| 2 | Grovekeeper Stompers (281002) | 16.0 |  |  | 6.0 | 21.9 | 29.2 | 21.2 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Grovekeeper Stompers (273887) | 13.8 |  |  | 6.0 | 19.8 | 26.3 | 19.2 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Footpads of Secret Trysts (278966) | 25.5 |  |  |  | 25.5 | 24.4 | 25.5 | top |  |
| 5 | Feralheart Galoshes (226774) | 21.6 |  |  | 3.3 | 24.9 | 24.0 | 24.9 | top, guide |  |
| 6 | Master's Boots of Magic (10247, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top |  |
| 7 | Supreme Shoes of Magic (15435, suffix 990447) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top, guide |  |
| 8 | Footpads of Final Judgment (278976) | 21.2 |  |  |  | 21.2 | 20.2 | 21.2 | top, conditional |  |
| 9 | Waterspout Boots (18322) | 20.3 |  |  |  | 20.3 | 19.6 | 20.3 | top, guide |  |
| 10 | High Councillor's Boots of Magic (10137, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 11 | Mighty Boots of Magic (10146, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 12 | Adventurer's Boots of Magic (10257, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 13 | Eternal Boots of Magic (14329, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 14 | Grand Boots of Magic (15189, suffix 990454) | 19.9 |  |  |  | 19.9 | 19.3 | 19.9 | top |  |
| 15 | Omnicast Boots (11822) | 19.2 |  |  |  | 19.2 | 18.4 | 19.2 | top, guide |  |
| 16 | Venomspew Footpads (275606) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 17 | Bileblister Boots (275612) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top, guide |  |
| 18 | Elegant Boots of Magic (10211, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 19 | Nightshade Boots of Magic (10222, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 20 | Celestial Slippers of Magic (14310, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 21 | Resplendent Boots of Magic (14319, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 22 | Peerless Boots of Magic (15426, suffix 990392) | 19.0 |  |  |  | 19.0 | 18.5 | 19.0 | top |  |
| 23 | Footwraps of the Fallen Watch (278254) | 18.7 |  |  |  | 18.7 | 17.9 | 18.7 | top, conditional |  |
| 24 | Dragonrider Boots (18102) | 18.1 |  |  |  | 18.1 | 17.3 | 18.2 | top |  |
| 25 | Councillor's Boots of Magic (10095, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.2 | top |  |
| 27 | Praetorian Boots of Magic (15181, suffix 990428) | 18.1 |  |  |  | 18.1 | 17.7 | 18.2 | top |  |
| 34 | The Postmaster's Treads (13391) | 10.2 |  |  | 6.6 | 16.8 | 16.2 | 16.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 42 | Magister's Boots (16682) | 10.1 |  |  | 5.2 | 15.2 | 14.7 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Grovekeeper Boots (280967) | 12.5 |  |  | 1.9 | 14.5 | 13.5 | 14.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 45 | Highlander's Cloth Boots (20054) | 11.7 |  |  | 2.8 | 14.4 | 13.9 | 14.4 | set partner |  |
| 46 | Kayser's Boots of Precision (22231) | 7.1 |  |  |  | 7.1 | 14.4 | 6.4 | guide |  |
| 47 | Dreadmist Sandals (16704) | 8.9 |  |  | 5.2 | 14.1 | 13.7 | 14.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Grovekeeper Boots (273895) | 10.3 |  |  | 1.9 | 12.3 | 11.5 | 12.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Stormcloth Boots (10039) | 11.7 |  |  |  | 11.7 | 11.4 | 11.7 | unvalued: set not in the sim |  |
| 56 | Feralheart Sandals (226781) | 8.2 |  |  | 3.3 | 11.5 | 11.0 | 11.5 | set partner |  |
| 60 | Devout Sandals (16691) | 5.1 |  |  | 5.2 | 10.3 | 9.9 | 10.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Wildheart Boots (16715) | 4.9 |  |  | 5.2 | 10.1 | 9.8 | 10.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 78 | Stillwater Striders (278930) | 7.4 |  |  |  | 7.4 | 7.0 | 7.4 | conditional |  |
| 80 | Grovekeeper Treads (280990) | 0.6 |  |  |  | 0.6 | 6.9 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 84 | Grovekeeper Treads (273899) | 0.5 |  |  |  | 0.5 | 6.1 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 85 | Feralheart Walkers (226794) | 2.0 |  |  | 3.3 | 5.3 | 4.9 | 5.3 | set partner |  |
| 88 | Feralheart Treads (226803) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 89 | Shadowcraft Boots (16711) | 0.2 |  |  |  | 0.2 | 2.6 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Grovekeeper Sandals (280996) | 1.3 |  |  |  | 1.3 | 1.1 | 1.3 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 101 | Grovekeeper Sandals (273891) | 1.1 |  |  |  | 1.1 | 0.9 | 1.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 105 | Cadaverous Walkers (14641) | 0.0 |  |  | 0.3 | 0.3 | 0.3 | 0.3 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 144 | Defias Enforcer's Prowlers (287021) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (35 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 20.7 |  |  |  | 20.7 | 29.6 | 19.8 | top, current |  |
| 2 | Band of the Bound Wyrm (278395) | 13.9 |  |  |  | 13.9 | 23.9 | 13.0 | top, current |  |
| 3 | Warden's Signet of Brilliance (275982) | 23.0 |  |  |  | 23.0 | 22.1 | 23.0 | top, guide |  |
| 4 | Paradox Band (279499) | 21.0 |  |  |  | 21.0 | 20.2 | 21.0 | top |  |
| 5 | Watcher's Signet of Brilliance (275977) | 20.4 |  |  |  | 20.4 | 19.6 | 20.4 | top |  |
| 6 | Songstone of Ironforge (12543) | 19.7 |  |  |  | 19.7 | 19.1 | 19.7 | top, guide |  |
| 7 | Rune Band of Wizardry (22339) | 12.0 |  |  |  | 12.0 | 19.6 | 11.2 | top, guide |  |
| 8 | The Postmaster's Seal (13392) | 11.7 |  |  | 6.6 | 18.3 | 18.0 | 18.4 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 9 | Channeler's Ring (272406) | 10.8 |  |  |  | 10.8 | 18.1 | 10.1 | top, guide |  |
| 10 | Ring of Violet Diamonds (278921) | 18.0 |  |  |  | 18.0 | 17.3 | 18.0 | top |  |
| 11 | Don Mauricio's Band of Domination (22433) | 16.9 |  |  |  | 16.9 | 16.3 | 16.9 | top, guide |  |
| 12 | Maiden's Circle (13001) | 16.7 |  |  |  | 16.7 | 16.1 | 16.7 | top, guide |  |
| 13 | Tracker's Signet of Brilliance (275973) | 16.1 |  |  |  | 16.1 | 15.4 | 16.1 | top |  |
| 14 | Don Julio's Band (19325) | 8.2 |  |  |  | 8.2 | 15.7 | 7.4 | top, guide |  |
| 15 | Dragonslayer's Signet (18403) | 15.3 |  |  |  | 15.3 | 14.3 | 15.3 | top |  |
| 16 | Don Rodrigo's Band (21563) | 15.0 |  |  |  | 15.0 | 14.6 | 15.0 | top |  |
| 17 | Jereman's Bauble (275738) | 14.7 |  |  |  | 14.7 | 14.1 | 14.8 | top, guide |  |
| 18 | Band of the Damned (276073) | 14.7 |  |  |  | 14.7 | 14.1 | 14.8 | top, guide |  |
| 19 | Initiate's Signet of Brilliance (275969) | 14.4 |  |  |  | 14.4 | 13.7 | 14.3 | top |  |
| 20 | Ring of Last Light (278311) | 8.0 |  |  |  | 8.0 | 13.9 | 7.4 | top |  |
| 21 | Band of Fallen Ambition (280212) | 1.2 |  |  |  | 1.2 | 13.9 | 0.0 | top |  |
| 22 | Nighthunt Signet (278547) | 13.4 |  |  |  | 13.4 | 12.8 | 13.4 | top |  |
| 23 | Astraea's Promise (278498) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 24 | Gloomrunner's Ring (278426) | 1.1 |  |  |  | 1.1 | 13.0 | 0.0 | top |  |
| 25 | Ring of Feral Hunger (279512) | 12.8 |  |  |  | 12.8 | 12.3 | 12.9 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 12.7 |  |  |  | 12.7 | 12.1 | 12.7 | top |  |
| 27 | Lorekeeper's Ring (19522) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 28 | Blood of the Martyr (17045) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | top |  |
| 29 | Deep Rooted Ring (19109) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | top |  |
| 30 | Fordring's Seal (16058) | 11.3 |  |  |  | 11.3 | 10.9 | 11.3 | top |  |
| 31 | Warden's Signet of Resolve (275983) | 11.2 |  |  |  | 11.2 | 11.0 | 11.3 | top |  |
| 34 | Ring of Demonic Guile (18314) | 2.4 |  |  |  | 2.4 | 10.0 | 1.6 | guide |  |
| 40 | Loop of Lingering Echoes (278433) | 8.9 |  |  |  | 8.9 | 8.2 | 8.9 | conditional |  |
| 50 | Runed Ring of Intellect (862, suffix 214) | 8.3 |  |  |  | 8.3 | 7.7 | 8.3 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (74 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.9 | 10.3 |  |  | 11.2 | 20.8 | 10.3 | top, conditional | yes |
| 2 | Weakness Analyzer (272438) | 15.5 | 1.7 |  |  | 17.2 | 16.9 | 17.3 | top, guide | yes |
| 3 | Briarwood Reed (12930) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top, guide |  |
| 4 | Blackhand's Breadth (13965) | 7.4 | 5.1 |  |  | 12.5 | 12.1 | 12.5 | top, conditional |  |
| 5 | Cannonball Runner (13382) | 0.4 | 7.8 |  |  | 8.2 | 12.2 | 7.8 | top, current |  |
| 6 | Infernal Lasso (219345) | 6.9 | 4.9 |  |  | 11.8 | 11.6 | 11.8 | top, guide |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 11.4 |  |  | 11.4 | 11.4 | 11.4 | top, current |  |
| 8 | Cleansed Vilebranch Icon (270276) | 10.6 |  |  |  | 10.6 | 10.2 | 10.6 | top, guide |  |
| 9 | Draconic Infused Emblem (22268) | 0.0 | 9.7 |  |  | 9.7 | 9.7 | 9.7 | top, guide |  |
| 10 | Left Tusk of Umbrinoth (278990) | 0.8 |  |  |  | 0.8 | 9.5 | 0.0 | top, conditional |  |
| 11 | Zarla's Snack Pouch (276744) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | top, guide |  |
| 12 | Eye of the Beast (13968) | 7.4 | 1.7 |  |  | 9.1 | 8.7 | 9.1 | top, guide |  |
| 13 | Smolderweb's Eye (13213) | 0.7 |  |  |  | 0.7 | 8.7 | 0.0 | top, guide |  |
| 14 | Bolt's Charged Eyeball (280032) | 0.0 | 8.6 |  |  | 8.6 | 8.6 | 8.6 | top, conditional |  |
| 15 | Serenity Field (272439) | 6.0 | 0.1 |  |  | 6.1 | 5.9 | 6.1 | top |  |
| 16 | Cleansed Vilebranch Medallion (270275) | 0.5 |  |  |  | 0.5 | 6.1 | 0.0 | top, guide |  |
| 17 | Royal Seal of Eldre'Thalas (18470) | 6.0 |  |  |  | 6.0 | 5.9 | 6.1 | top |  |
| 18 | Uther's Strength (11302) | 5.2 |  |  |  | 5.2 | 5.0 | 5.2 | top |  |
| 19 | Second Wind (11819) | 4.3 | 0.0 |  |  | 4.3 | 4.2 | 4.4 | top, conditional |  |
| 20 | Everlook Delivery Bot (274760) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | top |  |
| 21 | Barov Peasant Caller (14023) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | top |  |
| 22 | Smokey's Lighter (13171) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top, conditional |  |
| 23 | Everlook Pathcarver (274759) | 0.0 | 2.1 |  |  | 2.1 | 2.1 | 2.1 | top |  |
| 24 | Inverted Stopwatch (278975) | 1.5 |  |  |  | 1.5 | 2.0 | 1.1 | top |  |
| 25 | Linken's Boomerang (11905) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | top |  |
| 26 | Scalding Flamehoof (280074) | 0.7 |  |  |  | 0.7 | 0.5 | 0.7 | top |  |
| 27 | Golden Banana (270226) | 0.0 | 0.4 |  |  | 0.4 | 0.4 | 0.4 | top, conditional |  |
| 28 | Adaptive Combat Assistant (272437) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | top |  |
| 29 | Burst of Knowledge (11832) | 0.0 | 0.0 |  |  | 0.0 | 0.1 | 0.0 | guide |  |
| 33 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 35 | Thunderbrew's Boot Flask (744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 117 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 122 | Flamebreak Talisman (280071) | 0.0 | -0.5 |  |  | -0.5 | -0.5 | -0.5 | conditional |  |

## mainhand (54 of 910 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 102.6 | 4.7 |  |  | 107.2 | 103.6 | 107.3 | top, top two-hand, conditional |  |
| 2 | Ironbark Staff (20069) | 93.3 |  |  |  | 93.3 | 90.0 | 93.4 | top, top two-hand, guide |  |
| 3 | Bandalar's Grasp (278209) | 85.4 |  |  |  | 85.4 | 92.0 | 84.7 | top, top one-hand, current | yes |
| 4 | Parallax (278671) | 90.6 |  |  |  | 90.6 | 88.4 | 90.2 | top, top two-hand |  |
| 5 | The Tangleclaw (278668) | 90.4 |  |  |  | 90.4 | 88.1 | 90.5 | top, top one-hand, conditional |  |
| 6 | Astralthorn Dagger (278454) | 89.1 |  |  |  | 89.1 | 87.0 | 89.2 | top, top one-hand |  |
| 7 | Dream's Divide (279513) | 79.5 |  |  |  | 79.5 | 85.3 | 78.9 | top, top one-hand |  |
| 8 | Sageclaw (20070) | 83.4 |  |  |  | 83.4 | 81.0 | 83.5 | top, top one-hand, guide |  |
| 9 | Headmaster's Charge (13937) | 77.7 | 3.3 |  |  | 81.0 | 79.1 | 81.1 | top, top two-hand, guide |  |
| 10 | Hand of Edward the Odd (2243) | 79.8 |  |  |  | 79.8 | 77.5 | 79.9 | top, top one-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 74.3 |  |  |  | 74.3 | 72.3 | 74.4 | top, top two-hand, guide |  |
| 12 | Rod of the Ogre Magi (18534) | 72.8 |  |  |  | 72.8 | 70.3 | 72.9 | top, top two-hand, guide |  |
| 13 | Lord Valthalak's Staff of Command (22335) | 66.3 |  |  |  | 66.3 | 72.0 | 65.6 | top, top two-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 71.8 |  |  |  | 71.8 | 69.1 | 71.8 | top, top two-hand, guide |  |
| 15 | Staff of Sorrow (280082) | 60.5 |  |  |  | 60.5 | 70.6 | 59.5 | top, top two-hand, guide |  |
| 16 | Witchblade (13964) | 69.5 |  |  |  | 69.5 | 67.7 | 69.6 | top, top one-hand, guide |  |
| 17 | Gallowsbough (278664) | 69.0 |  |  |  | 69.0 | 66.1 | 69.1 | top, top two-hand |  |
| 18 | Hand of the Zealous (276397) | 68.7 |  |  |  | 68.7 | 66.3 | 68.8 | top, top two-hand, guide |  |
| 19 | Crackling Staff (19102) | 67.9 |  |  |  | 67.9 | 65.6 | 68.0 | top, top two-hand, guide |  |
| 20 | Grove Subjugator's Blade (287034) | 66.1 |  |  |  | 66.1 | 64.2 | 66.2 | top, top one-hand, guide |  |
| 21 | Mastersmith's Hammer (18048) | 59.4 |  |  |  | 59.4 | 65.9 | 58.8 | top one-hand, top, guide |  |
| 22 | Trindlehaven Staff (13161) | 64.5 |  |  |  | 64.5 | 62.3 | 64.6 | top, top two-hand |  |
| 23 | Clever Expeditionary's Spellblade (271928) | 63.9 |  |  |  | 63.9 | 62.0 | 64.0 | top, top one-hand, guide |  |
| 24 | Kindling Stave (11750) | 61.2 |  |  |  | 61.2 | 59.1 | 61.2 | top |  |
| 25 | Wisepaw Totem (274420) | 60.7 |  |  |  | 60.7 | 58.6 | 60.8 | top |  |
| 26 | Dancing Sliver (15854) | 60.7 |  |  |  | 60.7 | 58.9 | 60.8 | top |  |
| 27 | Energetic Rod (18321) | 59.5 |  |  |  | 59.5 | 57.9 | 59.6 | top one-hand, top, guide |  |
| 28 | Blade of Eternal Darkness (17780) | 53.5 | 5.7 |  |  | 59.2 | 57.9 | 59.3 | top one-hand, guide |  |
| 30 | Spire of the Stoneshaper (12532) | 58.0 |  |  |  | 58.0 | 56.1 | 58.1 | unvalued: unmodelled use |  |
| 83 | Impervious Giant (11921) | 11.9 |  |  |  | 11.9 | 19.2 | 11.1 | guide |  |
| 87 | The Unstoppable Force (19323) | 14.9 |  |  |  | 14.9 | 14.0 | 14.9 | unvalued: unmodelled chance on hit |  |
| 91 | Secare'alas, Edge of Shattering Skies (278461) | 1.0 |  |  |  | 1.0 | 11.3 | 0.0 | conditional |  |
| 97 | Bonecrusher (18420) | 7.4 |  |  |  | 7.4 | 7.0 | 7.4 | conditional |  |
| 107 | Deepscar Knucklebreaker (278555) | 3.7 |  |  |  | 3.7 | 3.5 | 3.7 | conditional |  |
| 110 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 2.8 | 2.8 | 2.8 | 2.8 | set partner |  |
| 128 | Fist of Stone (17733) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 134 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 136 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 142 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 143 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 146 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 148 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 157 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 158 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 163 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 165 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 170 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 171 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 180 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 196 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 197 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 231 | Lightcrest Hammer (276419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 234 | Beastbreaker (278222) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 240 | Abysswalker Greathammer (280206) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## offhand (31 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 20.4 | 16.4 |  |  | 36.8 | 36.0 | 36.9 | top, current | yes |
| 2 | Therazane's Touch (19315) | 25.0 |  |  |  | 25.0 | 24.4 | 25.1 | top, guide |  |
| 3 | Book of the Dead (13353) | 2.4 | 16.4 |  |  | 18.9 | 18.5 | 18.9 | top |  |
| 4 | Spirit of Aquementas (11904) | 18.1 |  |  |  | 18.1 | 17.7 | 18.2 | top, guide |  |
| 5 | Obsidian Bauble (18316) | 18.1 |  |  |  | 18.1 | 17.3 | 18.1 | top, guide |  |
| 6 | Tome of Arcane Domination (19308) | 17.6 |  |  |  | 17.6 | 17.0 | 17.6 | top, guide |  |
| 7 | Tome of the Lost (22253) | 16.7 |  |  |  | 16.7 | 16.1 | 16.7 | top, guide |  |
| 8 | High Councillor's Scepter of Magic (15941, suffix 990400) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top |  |
| 9 | Master's Rod of Magic (15942, suffix 990400) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top |  |
| 10 | Eternal Rod of Magic (15989, suffix 990400) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 15 | Mystical Orb of Magic (15938, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 16 | Councillor's Scepter of Magic (15939, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 17 | Opulent Scepter of Magic (15984, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 18 | Arachnidian Branch of Magic (15985, suffix 990225) | 13.8 |  |  |  | 13.8 | 13.5 | 13.8 | top |  |
| 19 | Abjurer's Crystal of Magic (9944, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 20 | Duskwoven Branch of Magic (15936, suffix 990235) | 12.9 |  |  |  | 12.9 | 12.6 | 13.0 | top |  |
| 21 | Scepter of Interminable Focus (22329) | 9.1 |  |  |  | 9.1 | 12.4 | 8.7 | top, guide |  |
| 22 | Gossamer Rod of Magic (7557, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 23 | Bloodwoven Rod of Magic (15982, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 24 | Gaea's Scepter of Magic (15983, suffix 990205) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 25 | Glowing Black Orb (20694) | 12.0 |  |  |  | 12.0 | 11.4 | 12.0 | top |  |
| 26 | Drakestone of Arcane Wrath (10796, suffix 1813) | 11.9 |  |  |  | 11.9 | 11.5 | 11.9 | top |  |
| 31 | Milli's Lexicon (18536) | 9.5 |  |  |  | 9.5 | 9.3 | 9.5 | guide |  |
| 38 | Penelope's Rose (15805) | 7.8 |  |  |  | 7.8 | 7.4 | 7.9 | guide |  |
| 46 | Testament of Hope (13315) | 5.2 |  |  |  | 5.2 | 5.1 | 5.2 | unvalued: unmodelled use |  |
| 59 | Lapidis Tankard of Tidesippe (4696) | 0.8 |  |  |  | 0.8 | 0.7 | 0.8 | guide: unmodelled use |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Wild Court (278460) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | top, current |  |
| 2 | Idol of the Moon (23197) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | top, guide |  |
| 3 | Swarming Idol (272430) | 0.0 | 2.2 |  |  | 2.2 | 2.2 | 2.2 | top, guide |  |
| 4 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Enraged Idol (272428) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, conditional |  |
| 11 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of the Ursine Twins (279251) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


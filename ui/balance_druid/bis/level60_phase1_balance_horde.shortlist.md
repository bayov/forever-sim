# Shortlist: balance

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `0e23dffb6bcf2309b94e`, in 20s. Each slot keeps the top 25 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.9% (below 17% spell hit).

Final set: spell hit 17.6% (above 17% spell hit).

Weights per point (the six largest):

- current: Crit 8.0522, SpellHaste 2.0465, SpellPenetration 1.4981, SpellPower 0.8549, SpellDamage 0.8549, ArcanePower 0.5617
- below 17% spell hit: Hit 8.7460, Crit 7.5489, SpellHaste 1.7066, SpellPenetration 1.5142, SpellPower 0.8333, SpellDamage 0.8333
- above 17% spell hit: Crit 8.1109, SpellHaste 1.9483, SpellPenetration 1.5007, SpellPower 0.8558, SpellDamage 0.8558, ArcanePower 0.5625

## head (46 of 1253 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 35.0 |  |  |  | 35.0 | 49.4 | 34.2 | top, current |  |
| 2 | Crown of the Hollow Queen (278615) | 32.3 |  |  |  | 32.3 | 40.1 | 31.9 | top |  |
| 3 | Spellweaver's Turban (22267) | 28.8 |  |  |  | 28.8 | 36.3 | 28.3 | top, guide |  |
| 4 | Feralheart Cowl (226773) | 32.8 |  |  | 3.3 | 36.1 | 35.2 | 36.2 | top, guide |  |
| 5 | Grovekeeper Cowl (280998) | 19.7 |  |  | 6.0 | 25.7 | 33.7 | 25.2 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Tempestwing Circlet (278280) | 33.1 |  |  |  | 33.1 | 32.1 | 33.3 | top |  |
| 7 | Circlet of Preserved Moments (278940) | 28.4 |  |  |  | 28.4 | 28.0 | 28.5 | top |  |
| 8 | Master's Hat of Magic (10250, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top, guide |  |
| 9 | Adventurer's Bandana of Magic (10261, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 10 | Eternal Crown of Magic (14332, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 11 | Supreme Crown of Magic (15439, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 12 | Hood of Twisted Renewal (278247) | 27.7 |  |  |  | 27.7 | 26.7 | 27.9 | top |  |
| 13 | High Councillor's Circlet of Magic (10139, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 14 | Mighty Helmet of Magic (10150, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 15 | Nightshade Helmet of Magic (10226, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 16 | Celestial Crown of Magic (14312, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 17 | Resplendent Circlet of Magic (14322, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 18 | Grand Crown of Magic (15193, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 19 | Crimson Felt Hat (18727) | 27.1 |  |  |  | 27.1 | 26.5 | 27.1 | top, guide |  |
| 20 | Elegant Circlet of Magic (10219, suffix 990537) | 25.6 |  |  |  | 25.6 | 25.0 | 25.7 | top |  |
| 21 | Bonecaster's Crown of Magic (14307, suffix 990537) | 25.6 |  |  |  | 25.6 | 25.0 | 25.7 | top |  |
| 22 | Peerless Headband of Magic (15430, suffix 990537) | 25.6 |  |  |  | 25.6 | 25.0 | 25.7 | top |  |
| 23 | Mask of the Unforgiven (13404) | 9.1 |  |  |  | 9.1 | 25.0 | 8.1 | top, guide |  |
| 24 | Councillor's Circlet of Magic (10097, suffix 990527) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top |  |
| 25 | Wanderer's Hat of Magic (10111, suffix 990527) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top |  |
| 26 | Praetorian Coif of Magic (15185, suffix 990527) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top |  |
| 27 | Living Crown (252561) | 23.9 |  |  |  | 23.9 | 23.5 | 24.0 | guide |  |
| 32 | Feralheart Headdress (226786) | 19.9 |  |  | 3.3 | 23.2 | 22.5 | 23.3 | set partner |  |
| 35 | The Postmaster's Band (13390) | 16.3 |  |  | 6.6 | 22.9 | 22.7 | 23.0 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 40 | Soothsayer's Headdress (17740) | 21.8 |  |  |  | 21.8 | 21.4 | 21.8 | guide |  |
| 41 | Helm of the New Moon (22407) | 21.6 |  |  |  | 21.6 | 21.2 | 21.7 | guide |  |
| 46 | Ragnar's Favorite Hat (270123) | 17.4 |  |  |  | 17.4 | 21.0 | 17.1 | guide |  |
| 47 | Dreadmist Mask (16698) | 15.2 |  |  | 5.1 | 20.3 | 20.2 | 20.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Magister's Crown (16686) | 13.6 |  |  | 5.1 | 18.7 | 18.7 | 18.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Devout Crown (16693) | 9.4 |  |  | 5.1 | 14.5 | 14.5 | 14.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Grovekeeper Cover (280977) | 12.0 |  |  | 1.9 | 13.9 | 13.8 | 14.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 67 | Feralheart Cap (226792) | 10.0 |  |  | 3.3 | 13.3 | 12.9 | 13.4 | set partner |  |
| 72 | Wildheart Cowl (16720) | 7.1 |  |  | 5.1 | 12.2 | 12.3 | 12.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Stormrage Cover (16900) | 4.4 |  |  |  | 4.4 | 4.6 | 4.5 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Feralheart Faceguard (226801) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 97 | Grovekeeper Antlers (280992) | 2.8 |  |  |  | 2.8 | 2.9 | 2.8 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 115 | Shadowcraft Cap (16707) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 122 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 131 | Grovekeeper Headdress (280986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 134 | Defias Enforcer's Mask (287019) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (32 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 24.5 |  |  |  | 24.5 | 33.0 | 24.0 | top, current |  |
| 2 | Shockseed Amulet (278546) | 25.4 |  |  |  | 25.4 | 24.6 | 25.5 | top |  |
| 3 | Orb of the Darkmoon (19426) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 9.3 |  |  |  | 9.3 | 17.4 | 8.8 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 8.6 |  |  |  | 8.6 | 16.3 | 8.1 | top |  |
| 6 | Whisperchain Amulet (278453) | 14.9 |  |  |  | 14.9 | 14.2 | 15.0 | top |  |
| 7 | Hunter's Trophy (278980) | 0.9 |  |  |  | 0.9 | 14.0 | 0.0 | top, conditional |  |
| 8 | Emberfury Talisman (12929) | 13.2 |  |  |  | 13.2 | 12.5 | 13.2 | top, guide |  |
| 9 | Beads of Ogre Mojo (22149) | 12.8 |  |  |  | 12.8 | 12.6 | 12.8 | top |  |
| 10 | Umbrinoth's Heart (278913) | 12.5 |  |  |  | 12.5 | 12.3 | 12.6 | top |  |
| 11 | Skywarden Pendant (278298) | 4.6 |  |  |  | 4.6 | 12.5 | 4.1 | top |  |
| 12 | Star of Mystaria (12103) | 1.7 |  |  |  | 1.7 | 12.4 | 1.0 | top, guide |  |
| 13 | Locket of Forbidden Love (279498) | 12.1 |  |  |  | 12.1 | 11.3 | 12.2 | top |  |
| 14 | Conqueror's Pendant (270126) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top |  |
| 15 | Lady Maye's Pendant (14558) | 12.0 |  |  |  | 12.0 | 11.9 | 12.1 | top, guide |  |
| 16 | Illegible Dogtags (274384) | 11.7 |  |  |  | 11.7 | 11.4 | 11.7 | top |  |
| 17 | Archlight Talisman (15856) | 11.7 |  |  |  | 11.7 | 11.5 | 11.7 | top |  |
| 18 | Horn of Ve'han (275736) | 0.7 |  |  |  | 0.7 | 11.4 | 0.0 | top |  |
| 19 | Demon Worshipper's Necklace (287035) | 11.2 |  |  |  | 11.2 | 11.1 | 11.3 | top, conditional |  |
| 20 | Museum Keeper's Chain (281636) | 10.8 |  |  |  | 10.8 | 10.6 | 10.8 | top |  |
| 21 | Eskhandar's Collar (18205) | 8.1 |  |  | 2.6 | 10.6 | 10.1 | 10.7 | top |  |
| 22 | Tempest Talisman (18317) | 10.6 |  |  |  | 10.6 | 10.1 | 10.7 | top |  |
| 23 | Frost's Whisper Pendant (281281) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | top |  |
| 24 | Animated Chain Necklace (18723) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top |  |
| 25 | Seed of Unreason (278271) | 9.3 |  |  |  | 9.3 | 8.9 | 9.4 | top |  |
| 30 | Braided Seer Stones (282019) | 8.6 |  |  |  | 8.6 | 8.4 | 8.6 | top |  |
| 31 | Courier's Clasp (279833) | 8.2 |  |  |  | 8.2 | 8.1 | 8.3 | top, conditional |  |
| 32 | Mark of Fordring (15411) | 8.1 |  |  |  | 8.1 | 7.5 | 8.1 | top |  |
| 33 | Riptide Pendant (278933) | 8.1 |  |  |  | 8.1 | 7.5 | 8.1 | top |  |
| 72 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Lady Alizabeth's Pendant (13002) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 105 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (47 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 31.1 |  |  |  | 31.1 | 42.3 | 30.4 | top, current |  |
| 2 | Auroral Epaulets (278607) | 24.7 |  |  |  | 24.7 | 41.5 | 23.7 | top, guide |  |
| 3 | Mantle of Malignant Ascension (279482) | 33.4 |  |  |  | 33.4 | 32.4 | 33.5 | top |  |
| 4 | Dreamless Sky Epaulets (278441) | 21.3 |  |  |  | 21.3 | 32.5 | 20.7 | top |  |
| 5 | Grovekeeper Shoulderpads (280999) | 23.7 |  |  | 6.0 | 29.7 | 29.5 | 29.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Feralheart Spaulders (226778) | 18.4 |  |  | 3.3 | 21.7 | 29.6 | 21.3 | top, guide |  |
| 7 | Grovekeeper Shoulderpads (273886) | 20.8 |  |  | 6.0 | 26.8 | 26.7 | 26.9 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Mantle of the Timbermaw (19050) | 24.4 |  |  |  | 24.4 | 23.6 | 24.5 | top, guide |  |
| 9 | Ironfeather Shoulders (15067) | 15.6 |  |  | 8.6 | 24.2 | 24.0 | 24.2 | top, guide |  |
| 10 | Argent Shoulders (19059) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top, guide |  |
| 11 | Master's Mantle of Magic (10253, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top |  |
| 12 | Adventurer's Shoulders of Magic (10263, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top |  |
| 13 | Eternal Spaulders of Magic (14335, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top |  |
| 14 | Supreme Shoulders of Magic (15441, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top |  |
| 15 | Spritewing Mantle (278263) | 20.2 |  |  |  | 20.2 | 19.7 | 20.4 | top |  |
| 16 | High Councillor's Mantle of Magic (10142, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 17 | Mighty Spaulders of Magic (10153, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 18 | Elegant Mantle of Magic (10210, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 19 | Nightshade Spaulders of Magic (10228, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 20 | Resplendent Epaulets of Magic (14325, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 21 | Burial Shawl (18681) | 19.3 |  |  |  | 19.3 | 19.0 | 19.4 | top, guide |  |
| 22 | Celestial Pauldrons of Magic (14316, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 23 | Peerless Shoulders of Magic (15432, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 24 | Grand Shoulders of Magic (15693, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 25 | Sunken Spaulders (278442) | 18.0 |  |  |  | 18.0 | 17.4 | 18.1 | top |  |
| 30 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 34 | Dreadmist Mantle (16701) | 11.5 |  |  | 5.1 | 16.6 | 16.5 | 16.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Halycon's Muzzle (13961) | 15.5 |  |  |  | 15.5 | 15.3 | 15.5 | guide |  |
| 43 | Defiler's Epaulets (20176) | 12.7 |  |  | 2.6 | 15.3 | 15.1 | 15.3 | set partner |  |
| 44 | Magister's Mantle (16689) | 9.9 |  |  | 5.1 | 15.0 | 15.0 | 15.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Darkspear Shoulders (272104) | 14.0 |  |  |  | 14.0 | 13.9 | 14.1 | guide |  |
| 51 | Wildheart Spaulders (16718) | 8.5 |  |  | 5.1 | 13.6 | 13.6 | 13.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Truestrike Shoulders (12927) | 0.8 |  |  |  | 0.8 | 13.1 | 0.0 | guide |  |
| 57 | Grovekeeper Pauldrons (280976) | 10.6 |  |  | 1.9 | 12.5 | 12.4 | 12.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 62 | Devout Mantle (16695) | 6.4 |  |  | 5.1 | 11.5 | 11.6 | 11.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Feralheart Mantle (226785) | 7.8 |  |  | 3.3 | 11.1 | 11.1 | 11.2 | set partner |  |
| 66 | Grovekeeper Pauldrons (273894) | 8.6 |  |  | 1.9 | 10.5 | 10.4 | 10.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 72 | Feralheart Epaulets (226790) | 5.6 |  |  | 3.3 | 8.9 | 8.7 | 8.9 | set partner |  |
| 76 | Stormshroud Shoulders (15058) | 8.1 |  |  |  | 8.1 | 7.5 | 8.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 84 | Defias Enforcer's Shoulderpads (276741) | 4.0 |  |  |  | 4.0 | 3.8 | 4.1 | unvalued: set not in the sim |  |
| 85 | Feralheart Pauldrons (226798) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 93 | Grovekeeper Mantle (280993) | 1.9 |  |  |  | 1.9 | 2.0 | 2.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 95 | Grovekeeper Mantle (273890) | 1.7 |  |  |  | 1.7 | 1.8 | 1.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 96 | Shadowcraft Spaulders (16708) | 0.1 |  |  |  | 0.1 | 1.7 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 125 | Grovekeeper Spaulders (273898) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 128 | Grovekeeper Spaulders (280987) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## back (30 of 1474 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 21.7 |  |  |  | 21.7 | 29.7 | 21.2 | top, current |  |
| 2 | Astral Veil (278539) | 18.2 |  |  |  | 18.2 | 26.9 | 17.7 | top |  |
| 3 | Arcanoweave Cloak (272411) | 15.3 |  |  |  | 15.3 | 23.2 | 14.8 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 20.9 |  |  |  | 20.9 | 20.4 | 21.0 | top |  |
| 5 | Drape of the Black March (278917) | 20.6 |  |  |  | 20.6 | 19.7 | 20.7 | top |  |
| 6 | Eskhandar's Pelt (18204) | 8.6 |  |  | 2.6 | 11.2 | 18.9 | 10.7 | top, conditional |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top, guide |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 11 | High Councillor's Cloak of Magic (10138, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 12 | Mighty Cloak of Magic (10148, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 13 | Mercurial Cloak of Magic (10159, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 14 | Elegant Cloak of Magic (10212, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 15 | Nightshade Cloak of Magic (10224, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 16 | Eternal Cloak of Magic (14331, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 17 | Magnificent Cloak of Magic (15671, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 18 | Triumphant Cloak of Magic (15681, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 19 | Hide of the Wild (18510) | 13.4 |  |  |  | 13.4 | 13.1 | 13.4 | top, guide |  |
| 20 | Cloak of Wild Majesty (280205) | 13.0 |  |  |  | 13.0 | 12.5 | 12.9 | top |  |
| 21 | Amplifying Cloak (18350) | 12.8 |  |  |  | 12.8 | 12.5 | 12.9 | top, guide |  |
| 22 | Cloak of Earth and Sky (279270) | 12.8 |  |  |  | 12.8 | 12.5 | 12.9 | top, guide |  |
| 23 | Spritecaster Cape (11623) | 12.8 |  |  |  | 12.8 | 12.6 | 12.8 | top, guide |  |
| 24 | Councillor's Cloak of Magic (10098, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 27 | Engraved Cape of Magic (10231, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 28 | Celestial Cape of Magic (14313, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 30 | Grand Cloak of Magic (15190, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 41 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | guide |  |
| 42 | Shroud of the Exile (15421) | 11.7 |  |  |  | 11.7 | 11.5 | 11.7 | guide |  |
| 59 | Cloak of the Cosmos (18389) | 7.9 |  |  |  | 7.9 | 7.9 | 8.0 | guide |  |

## chest (48 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 28.4 |  |  |  | 28.4 | 44.2 | 27.4 | top |  |
| 2 | Starshaper Vestments (278307) | 41.8 |  |  |  | 41.8 | 40.6 | 41.9 | top, current |  |
| 3 | Feralheart Vest (226776) | 33.7 |  |  | 3.3 | 37.0 | 36.7 | 37.1 | top, guide |  |
| 4 | Vest of Unshackled Beasts (278541) | 36.3 |  |  |  | 36.3 | 35.9 | 36.4 | top, conditional |  |
| 5 | Grovekeeper Vest (281000) | 19.6 |  |  | 6.0 | 25.6 | 36.0 | 25.0 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Darlissa's Embrace (278964) | 34.6 |  |  |  | 34.6 | 34.1 | 34.7 | top |  |
| 7 | Robes of Dark Summons (280057) | 18.9 |  |  |  | 18.9 | 33.2 | 18.0 | top, guide |  |
| 8 | Alanna's Embrace (13314) | 29.9 |  |  |  | 29.9 | 29.7 | 30.0 | top, guide |  |
| 9 | Master's Vest of Magic (10246, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.3 | 29.1 | top, guide |  |
| 10 | Master's Robe of Magic (10254, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.3 | 29.1 | top |  |
| 11 | Adventurer's Tunic of Magic (10264, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.3 | 29.1 | top |  |
| 12 | Eternal Chestguard of Magic (14328, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.3 | 29.1 | top |  |
| 13 | Eternal Wraps of Magic (14336, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.3 | 29.1 | top |  |
| 14 | Supreme Breastplate of Magic (15442, suffix 990589) | 29.1 |  |  |  | 29.1 | 28.3 | 29.1 | top |  |
| 15 | Ironfeather Breastplate (15066) | 19.7 |  |  | 8.6 | 28.2 | 27.9 | 28.3 | top, guide |  |
| 16 | High Councillor's Tunic of Magic (10135, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 17 | High Councillor's Robe of Magic (10143, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 18 | Mighty Tunic of Magic (10151, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 19 | Nightshade Tunic of Magic (10220, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 20 | Resplendent Tunic of Magic (14318, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 21 | Resplendent Robes of Magic (14326, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 22 | Elegant Robes of Magic (10215, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 23 | Elegant Tunic of Magic (10218, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 24 | Celestial Tunic of Magic (14308, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 25 | Celestial Silk Robes of Magic (14317, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 26 | Grand Breastplate of Magic (15195, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 27 | Peerless Armor of Magic (15433, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 33 | Robe of Everlasting Night (18385) | 24.9 |  |  |  | 24.9 | 24.4 | 25.0 | guide |  |
| 40 | The Postmaster's Tunic (13388) | 18.2 |  |  | 6.6 | 24.7 | 24.5 | 24.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 47 | Fernpulse Jerkin (15786) | 23.3 |  |  |  | 23.3 | 22.8 | 23.4 | guide |  |
| 52 | Tunic of the Crescent Moon (22409) | 22.6 |  |  |  | 22.6 | 21.8 | 22.7 | guide |  |
| 53 | Chestplate of Tranquility (18373) | 22.5 |  |  |  | 22.5 | 22.1 | 22.5 | guide |  |
| 66 | Magister's Robes (16688) | 14.2 |  |  | 5.1 | 19.3 | 19.2 | 19.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Stormshroud Armor (15056) | 16.1 |  |  |  | 16.1 | 15.1 | 16.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 81 | Feralheart Embrace (226783) | 12.5 |  |  | 3.3 | 15.8 | 15.7 | 15.9 | set partner |  |
| 85 | Grovekeeper Chestguard (280974) | 13.4 |  |  | 1.9 | 15.3 | 15.2 | 15.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 86 | Devout Robe (16690) | 9.4 |  |  | 5.1 | 14.5 | 14.5 | 14.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Feralheart Tunic (226795) | 9.7 |  |  | 3.3 | 13.0 | 12.6 | 13.1 | set partner |  |
| 90 | Dreadmist Robe (16700) | 7.4 |  |  | 5.1 | 12.6 | 12.8 | 12.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 96 | Wildheart Vest (16706) | 6.2 |  |  | 5.1 | 11.4 | 11.4 | 11.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Tunic of the Restless (278449) | 0.7 |  |  |  | 0.7 | 11.4 | 0.0 | conditional |  |
| 112 | Shadowcraft Tunic (16721) | 0.4 |  |  |  | 0.4 | 7.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 116 | Feralheart Armor (226804) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 123 | Grovekeeper Leathers (280994) | 2.1 |  |  |  | 2.1 | 2.2 | 2.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 133 | Cadaverous Armor (14637) | 0.0 |  |  | 0.2 | 0.2 | 0.2 | 0.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 166 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 171 | Grovekeeper Armor (280988) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 173 | Defias Enforcer's Chest (287020) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (45 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 21.6 |  |  |  | 21.6 | 21.3 | 21.6 | top, current |  |
| 2 | Moonwake Bands (278210) | 13.4 |  |  |  | 13.4 | 21.3 | 12.9 | top |  |
| 3 | Dreamsap Wristguards (278542) | 12.2 |  |  |  | 12.2 | 20.2 | 11.7 | top |  |
| 4 | Dryad's Wrist Bindings (19595) | 19.9 |  |  |  | 19.9 | 19.5 | 20.0 | top |  |
| 5 | Dryad's Wrist Bindings (19596) | 17.9 |  |  |  | 17.9 | 17.6 | 18.0 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 7 | Mighty Armsplints of Magic (10147, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top, guide |  |
| 8 | Master's Bracers of Magic (10248, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top, guide |  |
| 9 | Adventurer's Bracers of Magic (10256, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 10 | Eternal Bindings of Magic (14330, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 11 | Supreme Bracers of Magic (15436, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 12 | Elegant Bracers of Magic (10213, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 13 | Nightshade Armguards of Magic (10223, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 14 | Resplendent Bracelets of Magic (14320, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 15 | Grand Armguards of Magic (15188, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 16 | Nightwarden Bindings (278977) | 0.8 |  |  |  | 0.8 | 13.1 | 0.0 | top |  |
| 17 | Councillor's Cuffs of Magic (10096, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 18 | Wanderer's Bracers of Magic (10107, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 19 | Mystical Bracers of Magic (10173, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 20 | Cinderhide Armsplints of Magic (11764, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 21 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 22 | Celestial Bindings of Magic (14311, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 23 | Peerless Bracers of Magic (15425, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 24 | Shackles of Lost Sisters (278505) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 25 | Duskwoven Bracers of Magic (10059, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 27 | Arachnidian Bracelets of Magic (14291, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 29 | Jadefire Bracelets of Magic (15387, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 30 | Darkwater Bracers of Arcane Wrath (10800, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | guide |  |
| 32 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | guide |  |
| 33 | Feralheart Wraps (226775) | 8.4 |  |  | 3.3 | 11.7 | 11.6 | 11.7 | guide |  |
| 34 | Sublime Wristguards (18497) | 11.7 |  |  |  | 11.7 | 11.5 | 11.7 | guide |  |
| 37 | Dreadmist Bracers (16703) | 5.8 |  |  | 5.1 | 10.9 | 10.9 | 11.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Runecloth Cuffs (254123) | 10.8 |  |  |  | 10.8 | 10.6 | 10.8 | guide |  |
| 40 | Magister's Bindings (16683) | 4.8 |  |  | 5.1 | 9.9 | 10.1 | 10.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Runic Leather Bracers (15092) | 9.9 |  |  |  | 9.9 | 9.8 | 10.0 | guide |  |
| 42 | Wildheart Bracers (16714) | 4.7 |  |  | 5.1 | 9.8 | 9.8 | 9.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Feralheart Bindings (226782) | 6.4 |  |  | 3.3 | 9.7 | 9.6 | 9.7 | set partner |  |
| 44 | Devout Bracers (16697) | 4.6 |  |  | 5.1 | 9.7 | 9.7 | 9.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Blackmist Armguards (12966) | 0.5 |  |  |  | 0.5 | 8.7 | 0.0 | guide |  |
| 59 | Sacred Bangle (260183) | 6.8 |  |  |  | 6.8 | 6.7 | 6.9 | guide |  |
| 65 | Feralheart Bands (226788) | 1.3 |  |  | 3.3 | 4.6 | 4.6 | 4.6 | set partner |  |
| 68 | Feralheart Wristguards (226796) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 87 | Shadowcraft Bracers (16710) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Malefic Bracers (18700) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 101 | Bands of the Abyss (278435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## hands (46 of 1175 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 21.0 |  |  |  | 21.0 | 35.9 | 19.9 | top |  |
| 2 | Gloves of Distant Self (278971) | 35.7 |  |  |  | 35.7 | 34.5 | 35.8 | top, current |  |
| 3 | Grips of Influence (278552) | 29.3 |  |  |  | 29.3 | 29.2 | 29.4 | top |  |
| 4 | Grovekeeper Grips (281003) | 21.9 |  |  | 6.0 | 27.9 | 27.5 | 27.9 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Gloves of Unbound Thought (279485) | 26.2 |  |  |  | 26.2 | 25.5 | 26.4 | top |  |
| 6 | Grovekeeper Grips (273885) | 19.0 |  |  | 6.0 | 25.0 | 24.7 | 25.1 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 7 | Grips of Tortured Worlds (278923) | 24.7 |  |  |  | 24.7 | 23.8 | 24.8 | top |  |
| 8 | Sandworm Skin Gloves (20716) | 23.8 |  |  |  | 23.8 | 23.2 | 23.8 | top |  |
| 9 | Feralheart Hands (226777) | 18.1 |  |  | 3.3 | 21.4 | 21.1 | 21.4 | top, guide |  |
| 10 | Master's Gloves of Magic (10251, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top, guide |  |
| 11 | Adventurer's Gloves of Magic (10260, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top |  |
| 12 | Eternal Gloves of Magic (14333, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top |  |
| 13 | Supreme Gloves of Magic (15438, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top, guide |  |
| 14 | Hands of Power (13253) | 20.9 |  |  |  | 20.9 | 20.5 | 21.0 | top, guide |  |
| 15 | High Councillor's Gloves of Magic (10140, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 16 | Mighty Gauntlets of Magic (10149, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 17 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 18 | Grand Gauntlets of Magic (15192, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 19 | Elegant Gloves of Magic (10214, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 20 | Nightshade Gloves of Magic (10225, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 21 | Celestial Handwraps of Magic (14314, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 22 | Peerless Gloves of Magic (15429, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 23 | Earth Warder's Gloves (21318) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 24 | Gloves of Flourishing Grace (278407) | 18.6 |  |  |  | 18.6 | 17.9 | 18.7 | top |  |
| 25 | Grovekeeper Handguards (280965) | 16.3 |  |  | 1.9 | 18.2 | 17.7 | 18.3 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 29 | Compound Gloves (287018) | 9.9 |  |  |  | 9.9 | 17.9 | 9.4 | top, guide |  |
| 31 | Slaghide Gauntlets of Arcane Wrath (13258, suffix 1820) | 17.4 |  |  |  | 17.4 | 16.8 | 17.4 | guide |  |
| 36 | Stormshroud Gloves (21278) | 8.6 |  |  |  | 8.6 | 16.3 | 8.1 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 42 | Grovekeeper Handguards (273893) | 14.1 |  |  | 1.9 | 16.1 | 15.6 | 16.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 43 | Withering Grips (280064) | 15.3 |  |  |  | 15.3 | 15.1 | 15.4 | guide |  |
| 46 | Dreadmist Wraps (16705) | 1.8 |  |  | 5.1 | 6.9 | 15.2 | 6.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Magister's Gloves (16684) | 8.0 |  |  | 5.1 | 13.1 | 13.0 | 13.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Ogreseer Fists (11665) | 12.5 |  |  |  | 12.5 | 12.3 | 12.6 | guide |  |
| 54 | Feralheart Gauntlets (226784) | 8.4 |  |  | 3.3 | 11.7 | 11.6 | 11.7 | set partner |  |
| 60 | Devout Gloves (16692) | 5.7 |  |  | 5.1 | 10.8 | 10.8 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Wildheart Gloves (16717) | 4.7 |  |  | 5.1 | 9.8 | 9.8 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Feralheart Fists (226793) | 1.4 |  |  | 3.3 | 4.7 | 4.8 | 4.7 | set partner |  |
| 88 | Godhunter Grips (278390) | 0.3 |  |  |  | 0.3 | 4.4 | 0.0 | conditional |  |
| 92 | Feralheart Grips (226802) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 96 | Grovekeeper Mitts (280997) | 1.8 |  |  |  | 1.8 | 1.9 | 1.8 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 102 | Grovekeeper Mitts (273889) | 1.5 |  |  |  | 1.5 | 1.6 | 1.6 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 117 | Cadaverous Gloves (14640) | 0.0 |  |  | 0.2 | 0.2 | 0.2 | 0.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 121 | Shadowcraft Gloves (16712) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 138 | Grovekeeper Gauntlets (273897) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 140 | Vaelorian's Clutches (278264) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 143 | Grovekeeper Gauntlets (280991) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## waist (41 of 968 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildkeeper's Cord (278204) | 16.0 |  |  |  | 16.0 | 28.1 | 15.3 | top, current |  |
| 2 | Belt of the Archmage (18405) | 27.4 |  |  |  | 27.4 | 26.6 | 27.5 | top, guide |  |
| 3 | Defiler's Cloth Girdle (20163) | 20.9 |  |  | 2.6 | 23.5 | 22.7 | 23.5 | top |  |
| 4 | Feralheart Sash (226772) | 19.4 |  |  | 3.3 | 22.7 | 22.1 | 22.8 | top, guide |  |
| 5 | Cincture of Possession (278428) | 22.5 |  |  |  | 22.5 | 22.4 | 22.6 | top |  |
| 6 | Webwoven Sash (278659) | 13.9 |  |  |  | 13.9 | 21.9 | 13.4 | top, conditional |  |
| 7 | Ban'thok Sash (11662) | 12.2 |  |  |  | 12.2 | 20.2 | 11.7 | top, guide |  |
| 8 | High Councillor's Sash of Magic (10144, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 9 | Master's Belt of Magic (10255, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top, guide |  |
| 10 | Adventurer's Belt of Magic (10259, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 11 | Eternal Cord of Magic (14337, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 12 | Supreme Sash of Magic (15434, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 13 | Belt of Restorative Gales (278272) | 19.2 |  |  |  | 19.2 | 18.9 | 19.3 | top |  |
| 14 | Defiance Waistcord (278986) | 19.2 |  |  |  | 19.2 | 18.5 | 19.3 | top |  |
| 15 | Mighty Girdle of Magic (10145, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 16 | Elegant Belt of Magic (10216, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 17 | Nightshade Girdle of Magic (10221, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 18 | Resplendent Belt of Magic (14327, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 19 | Moonsplitter Cord (278308) | 10.4 |  |  |  | 10.4 | 18.2 | 10.0 | top |  |
| 20 | Bonecaster's Belt of Magic (14304, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 21 | Celestial Belt of Magic (14309, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 22 | Grand Belt of Magic (15191, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 23 | Peerless Belt of Magic (15428, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 24 | Councillor's Sash of Magic (10103, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 25 | Wanderer's Belt of Magic (10109, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 26 | Mystical Belt of Magic (10180, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 27 | Swashbuckler's Belt of Magic (10190, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 28 | Praetorian Girdle of Magic (15180, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 29 | Jadefire Belt of Magic (15388, suffix 990433) | 17.1 |  |  |  | 17.1 | 16.7 | 17.1 | top |  |
| 30 | Elunite Cord (272401) | 17.0 |  |  |  | 17.0 | 16.8 | 17.1 | top, guide |  |
| 33 | Dreadmist Belt (16702) | 11.2 |  |  | 5.1 | 16.3 | 16.2 | 16.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Girdle of Insight (18504) | 16.0 |  |  |  | 16.0 | 15.9 | 16.1 | guide |  |
| 37 | Magister's Belt (16685) | 10.4 |  |  | 5.1 | 15.5 | 15.5 | 15.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Crystallized Girdle (12606) | 13.8 |  |  |  | 13.8 | 13.6 | 13.8 | guide |  |
| 50 | Devout Belt (16696) | 6.2 |  |  | 5.1 | 11.3 | 11.4 | 11.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Feralheart Cord (226780) | 7.8 |  |  | 3.3 | 11.1 | 11.1 | 11.2 | set partner |  |
| 55 | Feralheart Girdle (226789) | 1.9 |  |  | 3.3 | 5.2 | 11.0 | 4.9 | set partner |  |
| 56 | Wildheart Belt (16716) | 5.8 |  |  | 5.1 | 10.9 | 11.0 | 11.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Feralheart Waistguard (226797) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 95 | Cadaverous Belt (14636) | 0.0 |  |  | 0.2 | 0.2 | 0.2 | 0.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 97 | Shadowcraft Belt (16713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (45 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Miststalker Leggings (278414) | 48.6 |  |  |  | 48.6 | 46.9 | 48.7 | top, current |  |
| 2 | Ironfeather Leggings (252486) | 43.0 |  |  |  | 43.0 | 41.8 | 43.2 | top, guide |  |
| 3 | Dreadspun Legwraps (278934) | 28.2 |  |  |  | 28.2 | 39.6 | 27.5 | top |  |
| 4 | Wildweave Pants (278389) | 26.9 |  |  |  | 26.9 | 39.6 | 26.1 | top |  |
| 5 | Moonscribe Trousers (278520) | 27.2 |  |  |  | 27.2 | 35.1 | 26.8 | top |  |
| 6 | Cabochon-Stitched Leggings (278663) | 33.8 |  |  |  | 33.8 | 32.8 | 33.9 | top |  |
| 7 | Grovekeeper Trousers (281001) | 22.8 |  |  | 6.0 | 28.7 | 28.4 | 28.8 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | High Councillor's Pants of Magic (10141, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 9 | Mighty Leggings of Magic (10152, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top, guide |  |
| 10 | Master's Leggings of Magic (10252, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top, guide |  |
| 11 | Adventurer's Legguards of Magic (10262, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 12 | Eternal Sarong of Magic (14334, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 13 | Supreme Leggings of Magic (15440, suffix 990558) | 28.2 |  |  |  | 28.2 | 27.5 | 28.2 | top |  |
| 14 | Elegant Leggings of Magic (10217, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top, guide |  |
| 15 | Nightshade Leggings of Magic (10227, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 16 | Grand Legguards of Magic (15194, suffix 990568) | 27.4 |  |  |  | 27.4 | 26.7 | 27.4 | top |  |
| 17 | Skyshroud Leggings (13170) | 27.3 |  |  |  | 27.3 | 26.8 | 27.4 | top, guide |  |
| 18 | Feralheart Kilt (226779) | 23.6 |  |  | 3.3 | 26.9 | 26.5 | 27.0 | top, guide |  |
| 19 | Outrider's Silk Leggings (22747) | 26.6 |  |  |  | 26.6 | 26.1 | 26.7 | top |  |
| 20 | Grovekeeper Trousers (273884) | 20.6 |  |  | 6.0 | 26.6 | 26.3 | 26.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 21 | Leggings of Arcana (12756) | 25.9 |  |  |  | 25.9 | 25.5 | 26.0 | top |  |
| 22 | Celestial Kilt of Magic (14315, suffix 990537) | 25.6 |  |  |  | 25.6 | 25.0 | 25.7 | top |  |
| 23 | Resplendent Sarong of Magic (14324, suffix 990537) | 25.6 |  |  |  | 25.6 | 25.0 | 25.7 | top |  |
| 24 | Peerless Leggings of Magic (15431, suffix 990537) | 25.6 |  |  |  | 25.6 | 25.0 | 25.7 | top |  |
| 27 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top |  |
| 41 | Luminary Kilt (11823) | 21.6 |  |  |  | 21.6 | 21.3 | 21.7 | guide |  |
| 46 | Magister's Leggings (16687) | 8.6 |  |  | 5.1 | 13.7 | 21.1 | 13.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | The Postmaster's Trousers (13389) | 13.9 |  |  | 6.6 | 20.5 | 20.3 | 20.5 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 58 | Dreadmist Leggings (16699) | 12.2 |  |  | 5.1 | 17.4 | 17.2 | 17.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Stormshroud Pants (15057) | 16.1 |  |  |  | 16.1 | 15.1 | 16.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 65 | Grovekeeper Legguards (280971) | 14.2 |  |  | 1.9 | 16.1 | 16.0 | 16.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 67 | Ghostloom Leggings (14545) | 15.4 |  |  |  | 15.4 | 15.2 | 15.5 | guide |  |
| 70 | Feralheart Pants (226787) | 10.8 |  |  | 3.3 | 14.1 | 14.0 | 14.2 | set partner |  |
| 71 | Devout Skirt (16694) | 9.0 |  |  | 5.1 | 14.1 | 14.0 | 14.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Grovekeeper Legguards (273892) | 12.1 |  |  | 1.9 | 14.0 | 13.9 | 14.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 75 | Wildheart Kilt (16719) | 8.8 |  |  | 5.1 | 13.9 | 13.9 | 14.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Defias Enforcer's Legguards (276746) | 0.5 |  |  |  | 0.5 | 8.7 | 0.0 | unvalued: set not in the sim |  |
| 107 | Feralheart Trousers (226791) | 1.7 |  |  | 3.3 | 5.0 | 5.1 | 5.0 | set partner |  |
| 108 | Feralheart Legguards (226799) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 110 | Grovekeeper Kilt (280995) | 2.5 |  |  |  | 2.5 | 2.6 | 2.6 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 113 | Grovekeeper Kilt (273888) | 2.2 |  |  |  | 2.2 | 2.3 | 2.3 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 123 | Cadaverous Leggings (14638) | 0.0 |  |  | 0.2 | 0.2 | 0.2 | 0.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 126 | Shadowcraft Pants (16709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Grovekeeper Leggings (273896) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 151 | Grovekeeper Leggings (280989) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## feet (47 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 15.1 |  |  |  | 15.1 | 30.5 | 14.1 | top, current |  |
| 2 | Grovekeeper Stompers (281002) | 15.3 |  |  | 6.0 | 21.3 | 29.3 | 20.8 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Grovekeeper Stompers (273887) | 13.3 |  |  | 6.0 | 19.3 | 26.5 | 18.8 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Footpads of Secret Trysts (278966) | 25.7 |  |  |  | 25.7 | 24.9 | 25.8 | top |  |
| 5 | Feralheart Galoshes (226774) | 21.1 |  |  | 3.3 | 24.4 | 24.0 | 24.4 | top, guide |  |
| 6 | Master's Boots of Magic (10247, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top |  |
| 7 | Supreme Shoes of Magic (15435, suffix 990447) | 21.4 |  |  |  | 21.4 | 20.8 | 21.4 | top, guide |  |
| 8 | Footpads of Final Judgment (278976) | 20.6 |  |  |  | 20.6 | 20.3 | 20.7 | top, conditional |  |
| 9 | Waterspout Boots (18322) | 19.9 |  |  |  | 19.9 | 19.5 | 20.0 | top, guide |  |
| 10 | High Councillor's Boots of Magic (10137, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 11 | Mighty Boots of Magic (10146, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 12 | Adventurer's Boots of Magic (10257, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 13 | Eternal Boots of Magic (14329, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 14 | Grand Boots of Magic (15189, suffix 990454) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 15 | Venomspew Footpads (275606) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 16 | Bileblister Boots (275612) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top, guide |  |
| 17 | Elegant Boots of Magic (10211, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 18 | Nightshade Boots of Magic (10222, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 19 | Celestial Slippers of Magic (14310, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 20 | Resplendent Boots of Magic (14319, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 21 | Peerless Boots of Magic (15426, suffix 990392) | 18.8 |  |  |  | 18.8 | 18.3 | 18.8 | top |  |
| 22 | Omnicast Boots (11822) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top, guide |  |
| 23 | Footwraps of the Fallen Watch (278254) | 18.2 |  |  |  | 18.2 | 17.9 | 18.3 | top, conditional |  |
| 24 | Footwraps of Serenity (278455) | 18.2 |  |  |  | 18.2 | 17.5 | 18.3 | top |  |
| 25 | Councillor's Boots of Magic (10095, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 27 | Praetorian Boots of Magic (15181, suffix 990428) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top |  |
| 34 | The Postmaster's Treads (13391) | 9.8 |  |  | 6.6 | 16.3 | 16.3 | 16.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 41 | Magister's Boots (16682) | 9.7 |  |  | 5.1 | 14.8 | 14.7 | 14.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Kayser's Boots of Precision (22231) | 6.5 |  |  |  | 6.5 | 14.7 | 6.0 | guide |  |
| 46 | Defiler's Cloth Boots (20159) | 11.4 |  |  | 2.6 | 14.0 | 13.8 | 14.0 | set partner |  |
| 47 | Grovekeeper Boots (280967) | 11.9 |  |  | 1.9 | 13.8 | 13.8 | 13.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 48 | Dreadmist Sandals (16704) | 8.7 |  |  | 5.1 | 13.8 | 13.7 | 13.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 54 | Grovekeeper Boots (273895) | 9.8 |  |  | 1.9 | 11.7 | 11.7 | 11.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Stormcloth Boots (10039) | 11.5 |  |  |  | 11.5 | 11.3 | 11.5 | unvalued: set not in the sim |  |
| 56 | Feralheart Sandals (226781) | 7.8 |  |  | 3.3 | 11.1 | 11.1 | 11.2 | set partner |  |
| 60 | Devout Sandals (16691) | 4.8 |  |  | 5.1 | 10.0 | 10.0 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Wildheart Boots (16715) | 4.7 |  |  | 5.1 | 9.8 | 9.8 | 9.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Stillwater Striders (278930) | 8.1 |  |  |  | 8.1 | 7.5 | 8.1 | conditional |  |
| 81 | Grovekeeper Treads (280990) | 0.4 |  |  |  | 0.4 | 7.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 84 | Grovekeeper Treads (273899) | 0.4 |  |  |  | 0.4 | 6.1 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 86 | Feralheart Walkers (226794) | 1.7 |  |  | 3.3 | 5.0 | 5.1 | 5.0 | set partner |  |
| 89 | Feralheart Treads (226803) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 90 | Shadowcraft Boots (16711) | 0.2 |  |  |  | 0.2 | 2.6 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Grovekeeper Sandals (280996) | 1.1 |  |  |  | 1.1 | 1.2 | 1.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 104 | Grovekeeper Sandals (273891) | 1.0 |  |  |  | 1.0 | 1.0 | 1.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 108 | Cadaverous Walkers (14641) | 0.0 |  |  | 0.2 | 0.2 | 0.2 | 0.2 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 146 | Defias Enforcer's Prowlers (287021) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (34 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 20.1 |  |  |  | 20.1 | 29.7 | 19.5 | top, current |  |
| 2 | Band of the Bound Wyrm (278395) | 13.5 |  |  |  | 13.5 | 23.9 | 12.8 | top, current |  |
| 3 | Warden's Signet of Brilliance (275982) | 23.4 |  |  |  | 23.4 | 22.5 | 23.5 | top, guide |  |
| 4 | Watcher's Signet of Brilliance (275977) | 20.9 |  |  |  | 20.9 | 20.0 | 20.9 | top |  |
| 5 | Paradox Band (279499) | 20.8 |  |  |  | 20.8 | 20.1 | 20.8 | top |  |
| 6 | Rune Band of Wizardry (22339) | 11.6 |  |  |  | 11.6 | 19.6 | 11.1 | top, guide |  |
| 7 | Eye of Orgrimmar (12545) | 19.4 |  |  |  | 19.4 | 19.1 | 19.4 | top, guide |  |
| 8 | Channeler's Ring (272406) | 10.2 |  |  |  | 10.2 | 18.3 | 9.7 | top, guide |  |
| 9 | The Postmaster's Seal (13392) | 11.6 |  |  | 6.6 | 18.1 | 17.8 | 18.1 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | Ring of Violet Diamonds (278921) | 17.6 |  |  |  | 17.6 | 17.3 | 17.7 | top |  |
| 11 | Don Mauricio's Band of Domination (22433) | 17.5 |  |  |  | 17.5 | 16.7 | 17.5 | top, guide |  |
| 12 | Tracker's Signet of Brilliance (275973) | 16.6 |  |  |  | 16.6 | 15.9 | 16.7 | top |  |
| 13 | Maiden's Circle (13001) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top, guide |  |
| 14 | Don Julio's Band (19325) | 8.6 |  |  |  | 8.6 | 16.3 | 8.1 | top, guide |  |
| 15 | Dragonslayer's Signet (18403) | 15.6 |  |  |  | 15.6 | 15.0 | 15.7 | top |  |
| 16 | Don Rodrigo's Band (21563) | 15.5 |  |  |  | 15.5 | 15.1 | 15.6 | top |  |
| 17 | Initiate's Signet of Brilliance (275969) | 14.9 |  |  |  | 14.9 | 14.2 | 15.0 | top |  |
| 18 | Ring of Last Light (278311) | 8.5 |  |  |  | 8.5 | 14.5 | 8.1 | top |  |
| 19 | Jereman's Bauble (275738) | 14.4 |  |  |  | 14.4 | 14.1 | 14.4 | top, guide |  |
| 20 | Band of the Damned (276073) | 14.4 |  |  |  | 14.4 | 14.1 | 14.4 | top, guide |  |
| 21 | Band of Fallen Ambition (280212) | 0.9 |  |  |  | 0.9 | 14.0 | 0.0 | top |  |
| 22 | Gloomrunner's Ring (278426) | 0.8 |  |  |  | 0.8 | 13.1 | 0.0 | top |  |
| 23 | Nighthunt Signet (278547) | 13.1 |  |  |  | 13.1 | 12.8 | 13.1 | top |  |
| 24 | Astraea's Promise (278498) | 12.7 |  |  |  | 12.7 | 12.5 | 12.7 | top |  |
| 25 | Ring of Feral Hunger (279512) | 12.5 |  |  |  | 12.5 | 12.3 | 12.5 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 12.4 |  |  |  | 12.4 | 12.1 | 12.4 | top |  |
| 27 | Advisor's Ring (19518) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 28 | Blood of the Martyr (17045) | 11.7 |  |  |  | 11.7 | 11.5 | 11.7 | top |  |
| 29 | Deep Rooted Ring (19109) | 11.7 |  |  |  | 11.7 | 11.5 | 11.7 | top |  |
| 30 | Warden's Signet of Resolve (275983) | 11.1 |  |  |  | 11.1 | 10.9 | 11.1 | top |  |
| 34 | Ring of Demonic Guile (18314) | 2.0 |  |  |  | 2.0 | 10.2 | 1.5 | guide |  |
| 38 | Loop of Lingering Echoes (278433) | 9.3 |  |  |  | 9.3 | 8.9 | 9.4 | conditional |  |
| 53 | Runed Ring of Intellect (862, suffix 214) | 7.9 |  |  |  | 7.9 | 7.9 | 8.0 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (72 of 121 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.6 | 9.9 |  |  | 10.5 | 20.4 | 9.9 | top, conditional | yes |
| 2 | Weakness Analyzer (272438) | 15.4 | 2.3 |  |  | 17.7 | 17.3 | 17.7 | top, guide | yes |
| 3 | Blackhand's Breadth (13965) | 8.1 | 5.5 |  |  | 13.5 | 13.0 | 13.6 | top, conditional |  |
| 4 | Briarwood Reed (12930) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top, guide |  |
| 5 | Cannonball Runner (13382) | 0.3 | 7.5 |  |  | 7.7 | 11.8 | 7.5 | top, current |  |
| 6 | Infernal Lasso (219345) | 6.8 | 4.6 |  |  | 11.5 | 11.3 | 11.5 | top, guide |  |
| 7 | Chained Essence of Eranikus (10455) | 0.0 | 11.1 |  |  | 11.1 | 11.1 | 11.1 | top, current |  |
| 8 | Jewel of the Guard Captain (270225) | 10.9 |  |  |  | 10.9 | 10.4 | 10.9 | top, guide |  |
| 9 | Left Tusk of Umbrinoth (278990) | 0.6 |  |  |  | 0.6 | 9.6 | 0.0 | top, conditional |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 9.6 |  |  | 9.6 | 9.6 | 9.6 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 9.4 |  |  |  | 9.4 | 9.2 | 9.4 | top, guide |  |
| 12 | Eye of the Beast (13968) | 8.1 | 1.0 |  |  | 9.1 | 8.6 | 9.1 | top, guide |  |
| 13 | Smolderweb's Eye (13213) | 0.5 |  |  |  | 0.5 | 8.7 | 0.0 | top, guide |  |
| 14 | Bolt's Charged Eyeball (280032) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | top, conditional |  |
| 15 | Rune of the Guard Captain (19120) | 0.4 |  |  |  | 0.4 | 6.1 | 0.0 | top, guide |  |
| 16 | Royal Seal of Eldre'Thalas (18470) | 6.0 |  |  |  | 6.0 | 5.8 | 6.0 | top |  |
| 17 | Serenity Field (272439) | 6.0 | -0.1 |  |  | 5.9 | 5.7 | 5.9 | top |  |
| 18 | Uther's Strength (11302) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | top |  |
| 19 | Everlook Delivery Bot (274760) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 20 | Smokey's Lighter (13171) | 0.0 | 4.7 |  |  | 4.7 | 4.7 | 4.7 | top, conditional |  |
| 21 | Second Wind (11819) | 4.3 | 0.1 |  |  | 4.4 | 4.3 | 4.4 | top, conditional |  |
| 22 | Barov Peasant Caller (14022) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | top |  |
| 23 | Inverted Stopwatch (278975) | 3.1 |  |  |  | 3.1 | 2.6 | 2.9 | top |  |
| 24 | Everlook Pathcarver (274759) | 0.0 | 2.3 |  |  | 2.3 | 2.3 | 2.3 | top |  |
| 25 | Scalding Flamehoof (280074) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | top |  |
| 26 | Linken's Boomerang (11905) | 0.0 | 0.5 |  |  | 0.5 | 0.5 | 0.5 | top |  |
| 27 | Golden Banana (270226) | 0.0 | 0.1 |  |  | 0.1 | 0.1 | 0.1 | top, conditional |  |
| 28 | Burst of Knowledge (11832) | 0.1 | 0.0 |  |  | 0.1 | 0.1 | 0.1 | top, guide |  |
| 32 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 47 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 49 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 69 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 81 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 94 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 99 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 109 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 111 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 114 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 120 | Flamebreak Talisman (280071) | 0.0 | -0.5 |  |  | -0.5 | -0.5 | -0.5 | conditional |  |

## mainhand (55 of 917 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 102.5 | 3.9 |  |  | 106.4 | 103.4 | 106.6 | top, top two-hand, conditional |  |
| 2 | Ironbark Staff (20220) | 93.4 |  |  |  | 93.4 | 90.6 | 93.7 | top, top two-hand, guide |  |
| 3 | Parallax (278671) | 91.4 |  |  |  | 91.4 | 88.8 | 91.4 | top, top two-hand |  |
| 4 | Bandalar's Grasp (278209) | 84.4 |  |  |  | 84.4 | 91.3 | 83.9 | top, top one-hand, current | yes |
| 5 | The Tangleclaw (278668) | 89.4 |  |  |  | 89.4 | 87.4 | 89.5 | top, top one-hand, conditional |  |
| 6 | Astralthorn Dagger (278454) | 88.3 |  |  |  | 88.3 | 86.2 | 88.4 | top, top one-hand |  |
| 7 | Dream's Divide (279513) | 78.4 |  |  |  | 78.4 | 84.8 | 78.0 | top, top one-hand |  |
| 8 | Mindfang (20214) | 83.3 |  |  |  | 83.3 | 80.9 | 83.4 | top, top one-hand |  |
| 9 | Headmaster's Charge (13937) | 77.0 | 2.9 |  |  | 79.9 | 78.0 | 80.0 | top, top two-hand, guide |  |
| 10 | Hand of Edward the Odd (2243) | 78.8 |  |  |  | 78.8 | 76.9 | 78.9 | top, top one-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 73.2 |  |  |  | 73.2 | 71.9 | 73.4 | top, top two-hand, guide |  |
| 12 | Rod of the Ogre Magi (18534) | 72.4 |  |  |  | 72.4 | 70.5 | 72.6 | top, top two-hand, guide |  |
| 13 | Lord Valthalak's Staff of Command (22335) | 65.0 |  |  |  | 65.0 | 71.8 | 64.6 | top, top two-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 71.2 |  |  |  | 71.2 | 69.4 | 71.4 | top, top two-hand, guide |  |
| 15 | Staff of Sorrow (280082) | 59.3 |  |  |  | 59.3 | 70.3 | 58.6 | top, top two-hand, guide |  |
| 16 | Gallowsbough (278664) | 68.7 |  |  |  | 68.7 | 66.8 | 68.9 | top, top two-hand |  |
| 17 | Witchblade (13964) | 68.7 |  |  |  | 68.7 | 67.2 | 68.8 | top, top one-hand, guide |  |
| 18 | Hand of the Zealous (276397) | 68.4 |  |  |  | 68.4 | 66.6 | 68.6 | top, top two-hand, guide |  |
| 19 | Whiteout Staff (19101) | 66.7 |  |  |  | 66.7 | 65.3 | 66.9 | top, top two-hand, guide |  |
| 20 | Grove Subjugator's Blade (287034) | 66.2 |  |  |  | 66.2 | 64.2 | 66.3 | top, top one-hand, guide |  |
| 21 | Mastersmith's Hammer (18048) | 58.7 |  |  |  | 58.7 | 65.4 | 58.2 | top one-hand, top, guide |  |
| 22 | Trindlehaven Staff (13161) | 63.4 |  |  |  | 63.4 | 62.0 | 63.5 | top, top two-hand |  |
| 23 | Darkspear Insurgent's Spellblade (272083) | 63.1 |  |  |  | 63.1 | 61.6 | 63.2 | top, top one-hand |  |
| 24 | Kindling Stave (11750) | 61.0 |  |  |  | 61.0 | 59.3 | 61.2 | top |  |
| 25 | Dancing Sliver (15854) | 59.9 |  |  |  | 59.9 | 58.5 | 59.9 | top |  |
| 26 | Wisepaw Totem (274420) | 59.6 |  |  |  | 59.6 | 58.4 | 59.8 | top |  |
| 27 | Elderwild Construction Hammer (281586) | 59.5 |  |  |  | 59.5 | 58.1 | 59.6 | top, top one-hand |  |
| 28 | Energetic Rod (18321) | 58.8 |  |  |  | 58.8 | 57.4 | 58.9 | top one-hand, guide |  |
| 29 | Blade of Eternal Darkness (17780) | 53.0 | 5.7 |  |  | 58.7 | 57.3 | 58.7 | top one-hand, guide |  |
| 31 | Spire of the Stoneshaper (12532) | 57.1 |  |  |  | 57.1 | 55.8 | 57.2 | unvalued: unmodelled use |  |
| 84 | Impervious Giant (11921) | 12.6 |  |  |  | 12.6 | 20.1 | 12.2 | guide |  |
| 88 | The Unstoppable Force (19323) | 16.1 |  |  |  | 16.1 | 15.1 | 16.2 | unvalued: unmodelled chance on hit |  |
| 93 | Secare'alas, Edge of Shattering Skies (278461) | 0.7 |  |  |  | 0.7 | 11.4 | 0.0 | conditional |  |
| 99 | Bonecrusher (18420) | 8.1 |  |  |  | 8.1 | 7.5 | 8.1 | conditional |  |
| 108 | Deepscar Knucklebreaker (278555) | 4.0 |  |  |  | 4.0 | 3.8 | 4.1 | conditional |  |
| 112 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 2.6 | 2.6 | 2.6 | 2.6 | set partner |  |
| 133 | Fist of Stone (17733) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 139 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 141 | Blight (7959) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 147 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 148 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 151 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 154 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 163 | Smoldering Claw (12243) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 164 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 169 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 171 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 176 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 177 | Darkspear (12802) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 186 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 203 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 204 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 239 | Lightcrest Hammer (276419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 241 | Beastbreaker (278222) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 247 | Abysswalker Greathammer (280206) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## offhand (31 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 19.9 | 16.4 |  |  | 36.4 | 36.0 | 36.4 | top, current | yes |
| 2 | Therazane's Touch (19315) | 24.8 |  |  |  | 24.8 | 24.2 | 24.8 | top, guide |  |
| 3 | Book of the Dead (13353) | 2.1 | 16.4 |  |  | 18.5 | 18.6 | 18.6 | top |  |
| 4 | Obsidian Bauble (18316) | 18.1 |  |  |  | 18.1 | 17.6 | 18.2 | top, guide |  |
| 5 | Spirit of Aquementas (11904) | 18.0 |  |  |  | 18.0 | 17.5 | 18.0 | top, guide |  |
| 6 | Tome of Arcane Domination (19308) | 17.4 |  |  |  | 17.4 | 16.8 | 17.5 | top, guide |  |
| 7 | Tome of the Lost (22253) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top, guide |  |
| 8 | High Councillor's Scepter of Magic (15941, suffix 990400) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 9 | Master's Rod of Magic (15942, suffix 990400) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 10 | Eternal Rod of Magic (15989, suffix 990400) | 16.2 |  |  |  | 16.2 | 15.8 | 16.3 | top |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 15.4 |  |  |  | 15.4 | 15.0 | 15.4 | top |  |
| 15 | Mystical Orb of Magic (15938, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 16 | Councillor's Scepter of Magic (15939, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 17 | Opulent Scepter of Magic (15984, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 18 | Arachnidian Branch of Magic (15985, suffix 990225) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top |  |
| 19 | Scepter of Interminable Focus (22329) | 9.4 |  |  |  | 9.4 | 13.1 | 9.3 | top, guide |  |
| 20 | Abjurer's Crystal of Magic (9944, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 21 | Duskwoven Branch of Magic (15936, suffix 990235) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top |  |
| 22 | Gossamer Rod of Magic (7557, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 23 | Bloodwoven Rod of Magic (15982, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 24 | Gaea's Scepter of Magic (15983, suffix 990205) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 25 | Drakestone of Arcane Wrath (10796, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 26 | Glowing Black Orb (20694) | 11.7 |  |  |  | 11.7 | 11.5 | 11.7 | top |  |
| 30 | Milli's Lexicon (18536) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | guide |  |
| 38 | Penelope's Rose (15805) | 7.5 |  |  |  | 7.5 | 7.5 | 7.6 | guide |  |
| 44 | Testament of Hope (13315) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | unvalued: unmodelled use |  |
| 56 | Lapidis Tankard of Tidesippe (4696) | 0.7 |  |  |  | 0.7 | 0.8 | 0.7 | guide: unmodelled use |  |
| 65 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Wild Court (278460) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | top, current |  |
| 2 | Swarming Idol (272430) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | top, guide |  |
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


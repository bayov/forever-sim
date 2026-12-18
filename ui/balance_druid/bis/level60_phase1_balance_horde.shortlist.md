# Shortlist: balance

Made 2026-12-18 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c7212d1da00a5142db8a`, in 1m48s. Each slot keeps the top 25 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.4% (above 16% spell hit).

Final set: spell hit 16.4% (above 16% spell hit).

Weights per point (the six largest):

- current: Crit 7.8781, Hit 3.0769, SpellHaste 1.6593, SpellPenetration 1.5369, SpellPower 0.8408, SpellDamage 0.8408
- below 16% spell hit: Hit 9.9510, Crit 7.5975, SpellHaste 2.2974, SpellPenetration 1.4754, SpellPower 0.8137, SpellDamage 0.8137
- above 16% spell hit: Crit 7.7819, SpellPenetration 1.5500, SpellHaste 1.4662, SpellPower 0.8459, SpellDamage 0.8459, ArcanePower 0.5596

## head (46 of 1252 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 39.8 |  |  |  | 39.8 | 51.3 | 34.6 | top, current |  |
| 2 | Crown of the Hollow Queen (278615) | 35.1 |  |  |  | 35.1 | 41.3 | 32.4 | top |  |
| 3 | Spellweaver's Turban (22267) | 31.0 |  |  |  | 31.0 | 37.0 | 28.0 | top, guide |  |
| 4 | Grovekeeper Cowl (280998) | 22.7 |  |  | 7.1 | 29.8 | 36.6 | 27.0 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Feralheart Cowl (226773) | 32.9 |  |  | 3.3 | 36.2 | 35.6 | 36.4 | top, guide |  |
| 6 | Tempestwing Circlet (278280) | 33.4 |  |  |  | 33.4 | 33.0 | 33.6 | top |  |
| 7 | Circlet of Preserved Moments (278940) | 28.7 |  |  |  | 28.7 | 28.5 | 29.1 | top |  |
| 8 | Hood of Twisted Renewal (278247) | 28.0 |  |  |  | 28.0 | 27.7 | 28.1 | top |  |
| 9 | Master's Hat of Magic (10250, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top, guide |  |
| 10 | Adventurer's Bandana of Magic (10261, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 11 | Eternal Crown of Magic (14332, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 12 | Supreme Crown of Magic (15439, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 13 | Mask of the Unforgiven (13404) | 14.0 |  |  |  | 14.0 | 27.5 | 7.8 | top, guide |  |
| 14 | Crimson Felt Hat (18727) | 27.0 |  |  |  | 27.0 | 26.4 | 27.2 | top, guide |  |
| 15 | High Councillor's Circlet of Magic (10139, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 16 | Mighty Helmet of Magic (10150, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 17 | Nightshade Helmet of Magic (10226, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 18 | Celestial Crown of Magic (14312, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 19 | Resplendent Circlet of Magic (14322, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 20 | Grand Crown of Magic (15193, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 21 | Elegant Circlet of Magic (10219, suffix 990537) | 25.2 |  |  |  | 25.2 | 24.4 | 25.4 | top |  |
| 22 | Bonecaster's Crown of Magic (14307, suffix 990537) | 25.2 |  |  |  | 25.2 | 24.4 | 25.4 | top |  |
| 23 | Peerless Headband of Magic (15430, suffix 990537) | 25.2 |  |  |  | 25.2 | 24.4 | 25.4 | top |  |
| 24 | Councillor's Circlet of Magic (10097, suffix 990527) | 24.4 |  |  |  | 24.4 | 23.6 | 24.5 | top |  |
| 25 | Wanderer's Hat of Magic (10111, suffix 990527) | 24.4 |  |  |  | 24.4 | 23.6 | 24.5 | top |  |
| 26 | Praetorian Coif of Magic (15185, suffix 990527) | 24.4 |  |  |  | 24.4 | 23.6 | 24.5 | top |  |
| 27 | Living Crown (252561) | 24.2 |  |  |  | 24.2 | 23.9 | 24.5 | top, guide |  |
| 32 | Feralheart Headdress (226786) | 20.1 |  |  | 3.3 | 23.5 | 23.3 | 23.6 | set partner |  |
| 36 | Soothsayer's Headdress (17740) | 21.9 |  |  |  | 21.9 | 21.6 | 22.2 | guide |  |
| 37 | Helm of the New Moon (22407) | 21.8 |  |  |  | 21.8 | 21.5 | 22.0 | guide |  |
| 42 | Ragnar's Favorite Hat (270123) | 18.4 |  |  |  | 18.4 | 21.2 | 16.9 | guide |  |
| 46 | Dreadmist Mask (16698) | 15.7 |  |  | 5.0 | 20.8 | 20.9 | 21.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | The Postmaster's Band (13390) | 16.9 |  |  | 2.5 | 19.4 | 19.6 | 19.7 | set partner |  |
| 49 | Magister's Crown (16686) | 14.3 |  |  | 5.0 | 19.3 | 19.6 | 19.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Devout Crown (16693) | 10.1 |  |  | 5.0 | 15.1 | 15.5 | 15.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Grovekeeper Cover (280977) | 12.6 |  |  | 1.9 | 14.5 | 14.7 | 14.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 70 | Feralheart Cap (226792) | 10.2 |  |  | 3.3 | 13.5 | 13.5 | 13.6 | set partner |  |
| 72 | Wildheart Cowl (16720) | 7.8 |  |  | 5.0 | 12.8 | 13.2 | 13.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Stormrage Cover (16900) | 5.5 |  |  |  | 5.5 | 6.2 | 5.8 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Grovekeeper Antlers (280992) | 3.3 |  |  |  | 3.3 | 3.7 | 3.5 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 97 | Feralheart Faceguard (226801) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 114 | Shadowcraft Cap (16707) | 0.1 |  |  |  | 0.1 | 0.2 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 121 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 130 | Grovekeeper Headdress (280986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 133 | Defias Enforcer's Mask (287019) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (34 of 625 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 27.1 |  |  |  | 27.1 | 34.0 | 23.9 | top, current |  |
| 2 | Shockseed Amulet (278546) | 25.1 |  |  |  | 25.1 | 24.2 | 25.1 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 12.0 |  |  |  | 12.0 | 18.8 | 9.0 | top, guide |  |
| 4 | Orb of the Darkmoon (19426) | 18.6 |  |  |  | 18.6 | 18.0 | 18.7 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 11.0 |  |  |  | 11.0 | 17.5 | 7.8 | top |  |
| 6 | Hunter's Trophy (278980) | 4.9 |  |  |  | 4.9 | 15.9 | 0.0 | top |  |
| 7 | Whisperchain Amulet (278453) | 14.6 |  |  |  | 14.6 | 14.1 | 14.5 | top |  |
| 8 | Star of Mystaria (12103) | 5.2 |  |  |  | 5.2 | 14.4 | 1.3 | top, guide |  |
| 9 | Skywarden Pendant (278298) | 7.0 |  |  |  | 7.0 | 13.7 | 3.9 | top |  |
| 10 | Beads of Ogre Mojo (22149) | 12.9 |  |  |  | 12.9 | 12.8 | 13.1 | top |  |
| 11 | Horn of Ve'han (275736) | 4.0 |  |  |  | 4.0 | 12.9 | 0.0 | top |  |
| 12 | Emberfury Talisman (12929) | 12.9 |  |  |  | 12.9 | 12.5 | 12.9 | top, guide |  |
| 13 | Umbrinoth's Heart (278913) | 12.7 |  |  |  | 12.7 | 12.6 | 12.9 | top |  |
| 14 | Lady Maye's Pendant (14558) | 12.4 |  |  |  | 12.4 | 12.5 | 12.7 | top, guide |  |
| 15 | Conqueror's Pendant (270126) | 12.2 |  |  |  | 12.2 | 12.0 | 12.3 | top |  |
| 16 | Archlight Talisman (15856) | 11.8 |  |  |  | 11.8 | 11.6 | 11.9 | top |  |
| 17 | Locket of Forbidden Love (279498) | 11.8 |  |  |  | 11.8 | 11.4 | 11.7 | top |  |
| 18 | Illegible Dogtags (274384) | 11.6 |  |  |  | 11.6 | 11.3 | 11.7 | top |  |
| 19 | Demon Worshipper's Necklace (287035) | 11.4 |  |  |  | 11.4 | 11.4 | 11.6 | top |  |
| 20 | Museum Keeper's Chain (281636) | 10.9 |  |  |  | 10.9 | 10.8 | 11.1 | top |  |
| 21 | Tempest Talisman (18317) | 10.6 |  |  |  | 10.6 | 10.4 | 10.6 | top |  |
| 22 | Eskhandar's Collar (18205) | 7.9 |  |  | 2.5 | 10.4 | 10.1 | 10.3 | top |  |
| 23 | Frost's Whisper Pendant (281281) | 10.1 |  |  |  | 10.1 | 9.8 | 10.2 | top |  |
| 24 | Everstaring Abomination Eye (284097) | 3.1 |  |  |  | 3.1 | 10.0 | 0.1 | top |  |
| 25 | Beads of Ogre Might (22150) | 3.1 |  |  |  | 3.1 | 10.0 | 0.0 | top |  |
| 26 | Pendant of Celerity (22340) | 3.1 |  |  |  | 3.1 | 10.0 | 0.0 | top |  |
| 28 | Seed of Unreason (278271) | 9.4 |  |  |  | 9.4 | 9.3 | 9.4 | top |  |
| 29 | Animated Chain Necklace (18723) | 9.3 |  |  |  | 9.3 | 9.1 | 9.4 | top |  |
| 30 | Courier's Clasp (279833) | 8.5 |  |  |  | 8.5 | 8.5 | 8.6 | top |  |
| 31 | Braided Seer Stones (282019) | 8.5 |  |  |  | 8.5 | 8.3 | 8.5 | top |  |
| 32 | Jeweled Amulet of Cainwyn (1443) | 8.2 |  |  |  | 8.2 | 8.4 | 8.4 | top |  |
| 33 | Mark of Fordring (15411) | 7.9 |  |  |  | 7.9 | 7.6 | 7.8 | top |  |
| 72 | Lei of Lilies (1315) | 0.2 |  |  |  | 0.2 | 0.2 | 0.1 | unvalued: unmodelled use |  |
| 73 | Lady Alizabeth's Pendant (13002) | 0.2 |  |  |  | 0.2 | 0.2 | 0.1 | guide |  |

## shoulder (46 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 30.0 |  |  |  | 30.0 | 43.9 | 23.8 | top, guide |  |
| 2 | Deepburn Mantle (278946) | 34.4 |  |  |  | 34.4 | 43.7 | 29.8 | top, current |  |
| 3 | Dreamless Sky Epaulets (278441) | 25.1 |  |  |  | 25.1 | 34.6 | 21.1 | top |  |
| 4 | Mantle of Malignant Ascension (279482) | 33.3 |  |  |  | 33.3 | 32.6 | 33.5 | top |  |
| 5 | Grovekeeper Shoulderpads (280999) | 24.1 |  |  | 7.1 | 31.2 | 30.8 | 31.6 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Feralheart Spaulders (226778) | 21.1 |  |  | 3.3 | 24.4 | 31.0 | 21.5 | top, guide |  |
| 7 | Grovekeeper Shoulderpads (273886) | 21.3 |  |  | 7.1 | 28.4 | 28.0 | 28.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Ironfeather Shoulders (15067) | 16.0 |  |  | 8.4 | 24.4 | 24.5 | 24.7 | top, guide |  |
| 9 | Mantle of the Timbermaw (19050) | 24.3 |  |  |  | 24.3 | 23.9 | 24.5 | top, guide |  |
| 10 | Argent Shoulders (19059) | 21.1 |  |  |  | 21.1 | 20.5 | 21.2 | top, guide |  |
| 11 | Master's Mantle of Magic (10253, suffix 990447) | 21.0 |  |  |  | 21.0 | 20.3 | 21.1 | top |  |
| 12 | Adventurer's Shoulders of Magic (10263, suffix 990447) | 21.0 |  |  |  | 21.0 | 20.3 | 21.1 | top |  |
| 13 | Eternal Spaulders of Magic (14335, suffix 990447) | 21.0 |  |  |  | 21.0 | 20.3 | 21.1 | top |  |
| 14 | Supreme Shoulders of Magic (15441, suffix 990447) | 21.0 |  |  |  | 21.0 | 20.3 | 21.1 | top |  |
| 15 | Spritewing Mantle (278263) | 20.6 |  |  |  | 20.6 | 20.6 | 20.9 | top |  |
| 16 | Burial Shawl (18681) | 19.5 |  |  |  | 19.5 | 19.3 | 19.8 | top, guide |  |
| 17 | High Councillor's Mantle of Magic (10142, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 18 | Mighty Spaulders of Magic (10153, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 19 | Elegant Mantle of Magic (10210, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 20 | Nightshade Spaulders of Magic (10228, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 21 | Resplendent Epaulets of Magic (14325, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 22 | Celestial Pauldrons of Magic (14316, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 23 | Peerless Shoulders of Magic (15432, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 24 | Grand Shoulders of Magic (15693, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 25 | Sunken Spaulders (278442) | 18.3 |  |  |  | 18.3 | 18.2 | 18.5 | top |  |
| 31 | Dreadmist Mantle (16701) | 11.8 |  |  | 5.0 | 16.8 | 16.8 | 17.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Halycon's Muzzle (13961) | 15.8 |  |  |  | 15.8 | 15.8 | 16.1 | guide |  |
| 42 | Defiler's Epaulets (20176) | 13.0 |  |  | 2.5 | 15.6 | 15.7 | 15.8 | set partner |  |
| 43 | Magister's Mantle (16689) | 10.4 |  |  | 5.0 | 15.4 | 15.7 | 15.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Darkspear Shoulders (272104) | 14.6 |  |  |  | 14.6 | 14.8 | 14.9 | guide |  |
| 47 | Truestrike Shoulders (12927) | 4.6 |  |  |  | 4.6 | 14.9 | 0.0 | guide |  |
| 49 | Wildheart Spaulders (16718) | 9.0 |  |  | 5.0 | 14.0 | 14.2 | 14.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Grovekeeper Pauldrons (280976) | 11.0 |  |  | 1.9 | 12.9 | 13.1 | 13.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 60 | Devout Mantle (16695) | 7.0 |  |  | 5.0 | 12.0 | 12.4 | 12.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Feralheart Mantle (226785) | 8.2 |  |  | 3.3 | 11.5 | 11.6 | 11.7 | set partner |  |
| 65 | Grovekeeper Pauldrons (273894) | 9.0 |  |  | 1.9 | 10.9 | 11.0 | 11.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 72 | Feralheart Epaulets (226790) | 5.8 |  |  | 3.3 | 9.1 | 9.2 | 9.2 | set partner |  |
| 76 | Stormshroud Shoulders (15058) | 7.9 |  |  |  | 7.9 | 7.6 | 7.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 83 | Defias Enforcer's Shoulderpads (276741) | 3.9 |  |  |  | 3.9 | 3.8 | 3.9 | unvalued: set not in the sim |  |
| 86 | Feralheart Pauldrons (226798) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 91 | Grovekeeper Mantle (280993) | 2.3 |  |  |  | 2.3 | 2.6 | 2.5 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 93 | Grovekeeper Mantle (273890) | 2.0 |  |  |  | 2.0 | 2.2 | 2.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 96 | Shadowcraft Spaulders (16708) | 0.6 |  |  |  | 0.6 | 2.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 124 | Grovekeeper Spaulders (273898) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 126 | Grovekeeper Spaulders (280987) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## back (30 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 24.2 |  |  |  | 24.2 | 30.3 | 21.3 | top, current |  |
| 2 | Astral Veil (278539) | 21.0 |  |  |  | 21.0 | 28.3 | 17.8 | top |  |
| 3 | Arcanoweave Cloak (272411) | 17.9 |  |  |  | 17.9 | 24.5 | 15.0 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 20.9 |  |  |  | 20.9 | 20.5 | 21.1 | top |  |
| 5 | Eskhandar's Pelt (18204) | 11.0 |  |  | 2.5 | 13.5 | 20.1 | 10.3 | top |  |
| 6 | Master's Cloak of Magic (10249, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top, guide |  |
| 7 | Adventurer's Cape of Magic (10258, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 8 | Masterwork Cape of Magic (10267, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 9 | Supreme Cape of Magic (15437, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 10 | Hide of the Wild (18510) | 13.4 |  |  |  | 13.4 | 13.3 | 13.6 | top, guide |  |
| 11 | High Councillor's Cloak of Magic (10138, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 12 | Mighty Cloak of Magic (10148, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 13 | Mercurial Cloak of Magic (10159, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 14 | Elegant Cloak of Magic (10212, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 15 | Nightshade Cloak of Magic (10224, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 16 | Eternal Cloak of Magic (14331, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 17 | Magnificent Cloak of Magic (15671, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 18 | Triumphant Cloak of Magic (15681, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 19 | Cloak of Wild Majesty (280205) | 12.8 |  |  |  | 12.8 | 13.4 | 12.8 | top |  |
| 20 | Spritecaster Cape (11623) | 12.8 |  |  |  | 12.8 | 12.6 | 13.0 | top, guide |  |
| 21 | Omenfur Pelt (278962) | 4.0 |  |  |  | 4.0 | 12.9 | 0.0 | top |  |
| 22 | Cloak of Earth and Sky (279270) | 12.8 |  |  |  | 12.8 | 12.4 | 12.8 | top, guide |  |
| 23 | Amplifying Cloak (18350) | 12.8 |  |  |  | 12.8 | 12.4 | 12.8 | top, guide |  |
| 24 | Councillor's Cloak of Magic (10098, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 27 | Engraved Cape of Magic (10231, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 28 | Celestial Cape of Magic (14313, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 30 | Grand Cloak of Magic (15190, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 33 | Shroud of the Exile (15421) | 11.8 |  |  |  | 11.8 | 11.7 | 12.0 | guide |  |
| 34 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.3 | 11.9 | guide |  |
| 54 | Cloak of the Cosmos (18389) | 8.2 |  |  |  | 8.2 | 8.3 | 8.4 | guide |  |

## chest (46 of 1836 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 33.4 |  |  |  | 33.4 | 46.6 | 27.5 | top |  |
| 2 | Starshaper Vestments (278307) | 41.7 |  |  |  | 41.7 | 40.8 | 42.0 | top, current |  |
| 3 | Grovekeeper Vest (281000) | 23.3 |  |  | 7.1 | 30.4 | 39.3 | 26.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Feralheart Vest (226776) | 34.1 |  |  | 3.3 | 37.4 | 36.7 | 37.8 | top, guide |  |
| 5 | Vest of Unshackled Beasts (278541) | 36.7 |  |  |  | 36.7 | 36.1 | 37.2 | top |  |
| 6 | Robes of Dark Summons (280057) | 23.2 |  |  |  | 23.2 | 35.0 | 17.8 | top, guide |  |
| 7 | Darlissa's Embrace (278964) | 34.4 |  |  |  | 34.4 | 33.3 | 34.7 | top |  |
| 8 | Alanna's Embrace (13314) | 30.4 |  |  |  | 30.4 | 29.8 | 30.8 | top, guide |  |
| 9 | Master's Vest of Magic (10246, suffix 990589) | 28.6 |  |  |  | 28.6 | 27.7 | 28.8 | top, guide |  |
| 10 | Master's Robe of Magic (10254, suffix 990589) | 28.6 |  |  |  | 28.6 | 27.7 | 28.8 | top |  |
| 11 | Adventurer's Tunic of Magic (10264, suffix 990589) | 28.6 |  |  |  | 28.6 | 27.7 | 28.8 | top |  |
| 12 | Eternal Chestguard of Magic (14328, suffix 990589) | 28.6 |  |  |  | 28.6 | 27.7 | 28.8 | top |  |
| 13 | Eternal Wraps of Magic (14336, suffix 990589) | 28.6 |  |  |  | 28.6 | 27.7 | 28.8 | top |  |
| 14 | Supreme Breastplate of Magic (15442, suffix 990589) | 28.6 |  |  |  | 28.6 | 27.7 | 28.8 | top |  |
| 15 | Ironfeather Breastplate (15066) | 20.0 |  |  | 8.4 | 28.4 | 28.2 | 28.5 | top, guide |  |
| 16 | High Councillor's Tunic of Magic (10135, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 17 | High Councillor's Robe of Magic (10143, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 18 | Mighty Tunic of Magic (10151, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 19 | Nightshade Tunic of Magic (10220, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 20 | Resplendent Tunic of Magic (14318, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 21 | Resplendent Robes of Magic (14326, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 22 | Elegant Robes of Magic (10215, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 23 | Elegant Tunic of Magic (10218, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 24 | Celestial Tunic of Magic (14308, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 25 | Celestial Silk Robes of Magic (14317, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 26 | Grand Breastplate of Magic (15195, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 27 | Peerless Armor of Magic (15433, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 33 | Robe of Everlasting Night (18385) | 24.9 |  |  |  | 24.9 | 24.5 | 25.2 | guide |  |
| 46 | Fernpulse Jerkin (15786) | 23.2 |  |  |  | 23.2 | 22.7 | 23.4 | guide |  |
| 47 | Chestplate of Tranquility (18373) | 22.7 |  |  |  | 22.7 | 22.5 | 23.1 | guide |  |
| 51 | Tunic of the Crescent Moon (22409) | 22.6 |  |  |  | 22.6 | 22.2 | 22.7 | guide |  |
| 58 | The Postmaster's Tunic (13388) | 18.6 |  |  | 2.5 | 21.1 | 21.1 | 21.4 | set partner |  |
| 64 | Magister's Robes (16688) | 14.9 |  |  | 5.0 | 19.9 | 20.2 | 20.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Feralheart Embrace (226783) | 12.9 |  |  | 3.3 | 16.3 | 16.3 | 16.4 | set partner |  |
| 79 | Grovekeeper Chestguard (280974) | 14.0 |  |  | 1.9 | 15.9 | 16.1 | 16.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 83 | Stormshroud Armor (15056) | 15.8 |  |  |  | 15.8 | 15.2 | 15.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 84 | Devout Robe (16690) | 10.1 |  |  | 5.0 | 15.1 | 15.5 | 15.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Robe (16700) | 8.2 |  |  | 5.0 | 13.3 | 13.6 | 13.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Feralheart Tunic (226795) | 10.0 |  |  | 3.3 | 13.3 | 13.3 | 13.3 | set partner |  |
| 94 | Wildheart Vest (16706) | 6.9 |  |  | 5.0 | 12.0 | 12.4 | 12.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Shadowcraft Tunic (16721) | 2.6 |  |  |  | 2.6 | 8.2 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Feralheart Armor (226804) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 122 | Grovekeeper Leathers (280994) | 2.5 |  |  |  | 2.5 | 2.8 | 2.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 165 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 170 | Grovekeeper Armor (280988) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 172 | Defias Enforcer's Chest (287020) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (41 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 15.8 |  |  |  | 15.8 | 22.3 | 12.8 | top |  |
| 2 | Dreamsap Wristguards (278542) | 15.0 |  |  |  | 15.0 | 21.8 | 12.0 | top |  |
| 3 | Dryad's Wrist Bindings (19595) | 19.9 |  |  |  | 19.9 | 19.5 | 20.1 | top, current | yes |
| 4 | Dryad's Wrist Bindings (19596) | 17.9 |  |  |  | 17.9 | 17.5 | 18.0 | top |  |
| 5 | Bracers of the Unmade King (280208) | 17.4 |  |  |  | 17.4 | 17.1 | 17.6 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 7 | Mighty Armsplints of Magic (10147, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top, guide |  |
| 8 | Master's Bracers of Magic (10248, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top, guide |  |
| 9 | Adventurer's Bracers of Magic (10256, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 10 | Eternal Bindings of Magic (14330, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 11 | Supreme Bracers of Magic (15436, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 12 | Nightwarden Bindings (278977) | 4.6 |  |  |  | 4.6 | 14.9 | 0.0 | top |  |
| 13 | Elegant Bracers of Magic (10213, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 14 | Nightshade Armguards of Magic (10223, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 15 | Resplendent Bracelets of Magic (14320, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 16 | Grand Armguards of Magic (15188, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 17 | Councillor's Cuffs of Magic (10096, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 18 | Wanderer's Bracers of Magic (10107, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 19 | Mystical Bracers of Magic (10173, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 20 | Cinderhide Armsplints of Magic (11764, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 21 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 22 | Celestial Bindings of Magic (14311, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 23 | Peerless Bracers of Magic (15425, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 24 | Feralheart Wraps (226775) | 8.7 |  |  | 3.3 | 12.0 | 12.1 | 12.1 | top, guide |  |
| 25 | Sublime Wristguards (18497) | 11.8 |  |  |  | 11.8 | 11.7 | 12.0 | top, guide |  |
| 26 | Shackles of Lost Sisters (278505) | 11.9 |  |  |  | 11.9 | 11.6 | 12.0 | top |  |
| 32 | Darkwater Bracers of Arcane Wrath (10800, suffix 1813) | 11.7 |  |  |  | 11.7 | 11.2 | 11.8 | guide |  |
| 34 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 11.7 |  |  |  | 11.7 | 11.2 | 11.8 | guide |  |
| 36 | Dreadmist Bracers (16703) | 6.1 |  |  | 5.0 | 11.1 | 11.2 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Runecloth Cuffs (254123) | 10.9 |  |  |  | 10.9 | 10.8 | 11.1 | guide |  |
| 38 | Magister's Bindings (16683) | 5.3 |  |  | 5.0 | 10.4 | 10.5 | 10.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Wildheart Bracers (16714) | 5.0 |  |  | 5.0 | 10.1 | 10.3 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Runic Leather Bracers (15092) | 10.1 |  |  |  | 10.1 | 10.0 | 10.2 | guide |  |
| 42 | Feralheart Bindings (226782) | 6.7 |  |  | 3.3 | 10.0 | 10.1 | 10.1 | set partner |  |
| 43 | Devout Bracers (16697) | 4.8 |  |  | 5.0 | 9.9 | 10.0 | 9.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Blackmist Armguards (12966) | 3.1 |  |  |  | 3.1 | 10.0 | 0.0 | guide |  |
| 58 | Sacred Bangle (260183) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | guide |  |
| 64 | Feralheart Bands (226788) | 1.5 |  |  | 3.3 | 4.8 | 5.0 | 4.9 | set partner |  |
| 67 | Feralheart Wristguards (226796) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 86 | Shadowcraft Bracers (16710) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Malefic Bracers (18700) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## hands (43 of 1173 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 25.5 |  |  |  | 25.5 | 38.9 | 19.7 | top |  |
| 2 | Gloves of Distant Self (278971) | 35.5 |  |  |  | 35.5 | 34.7 | 35.7 | top, current |  |
| 3 | Grips of Influence (278552) | 29.8 |  |  |  | 29.8 | 29.1 | 30.1 | top |  |
| 4 | Grovekeeper Grips (281003) | 22.0 |  |  | 7.1 | 29.1 | 28.8 | 29.4 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Gloves of Unbound Thought (279485) | 26.4 |  |  |  | 26.4 | 26.0 | 26.6 | top |  |
| 6 | Grovekeeper Grips (273885) | 19.2 |  |  | 7.1 | 26.2 | 26.0 | 26.5 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 7 | Sandworm Skin Gloves (20716) | 23.5 |  |  |  | 23.5 | 22.9 | 23.7 | top |  |
| 8 | Feralheart Hands (226777) | 18.3 |  |  | 3.3 | 21.6 | 21.4 | 21.8 | top, guide |  |
| 9 | Master's Gloves of Magic (10251, suffix 990447) | 21.0 |  |  |  | 21.0 | 20.3 | 21.1 | top, guide |  |
| 10 | Adventurer's Gloves of Magic (10260, suffix 990447) | 21.0 |  |  |  | 21.0 | 20.3 | 21.1 | top |  |
| 11 | Eternal Gloves of Magic (14333, suffix 990447) | 21.0 |  |  |  | 21.0 | 20.3 | 21.1 | top |  |
| 12 | Supreme Gloves of Magic (15438, suffix 990447) | 21.0 |  |  |  | 21.0 | 20.3 | 21.1 | top, guide |  |
| 13 | Hands of Power (13253) | 20.9 |  |  |  | 20.9 | 20.5 | 21.1 | top, guide |  |
| 14 | High Councillor's Gloves of Magic (10140, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 15 | Mighty Gauntlets of Magic (10149, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 16 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 17 | Grand Gauntlets of Magic (15192, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 18 | Compound Gloves (287018) | 12.3 |  |  |  | 12.3 | 18.9 | 9.3 | top, guide |  |
| 19 | Gloves of Flourishing Grace (278407) | 18.6 |  |  |  | 18.6 | 18.3 | 18.7 | top |  |
| 20 | Elegant Gloves of Magic (10214, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 21 | Nightshade Gloves of Magic (10225, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 22 | Celestial Handwraps of Magic (14314, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 23 | Peerless Gloves of Magic (15429, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 24 | Earth Warder's Gloves (21318) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 25 | Grovekeeper Handguards (280965) | 16.5 |  |  | 1.9 | 18.4 | 18.3 | 18.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 26 | Hands of the Ancestors (278947) | 18.0 |  |  |  | 18.0 | 17.9 | 18.2 | top |  |
| 30 | Stormshroud Gloves (21278) | 11.0 |  |  |  | 11.0 | 17.5 | 7.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 31 | Slaghide Gauntlets of Arcane Wrath (13258, suffix 1820) | 17.2 |  |  |  | 17.2 | 16.5 | 17.3 | guide |  |
| 36 | Dreadmist Wraps (16705) | 4.7 |  |  | 5.0 | 9.8 | 16.9 | 6.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Grovekeeper Handguards (273893) | 14.3 |  |  | 1.9 | 16.3 | 16.1 | 16.3 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 43 | Withering Grips (280064) | 15.5 |  |  |  | 15.5 | 15.3 | 15.7 | guide |  |
| 48 | Magister's Gloves (16684) | 8.4 |  |  | 5.0 | 13.4 | 13.6 | 13.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Ogreseer Fists (11665) | 12.7 |  |  |  | 12.7 | 12.6 | 12.9 | guide |  |
| 53 | Feralheart Gauntlets (226784) | 8.8 |  |  | 3.3 | 12.1 | 12.2 | 12.2 | set partner |  |
| 58 | Devout Gloves (16692) | 6.1 |  |  | 5.0 | 11.1 | 11.2 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Wildheart Gloves (16717) | 5.1 |  |  | 5.0 | 10.1 | 10.3 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Feralheart Fists (226793) | 1.8 |  |  | 3.3 | 5.1 | 5.3 | 5.2 | set partner |  |
| 91 | Feralheart Grips (226802) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 95 | Grovekeeper Mitts (280997) | 2.2 |  |  |  | 2.2 | 2.4 | 2.3 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 101 | Grovekeeper Mitts (273889) | 1.8 |  |  |  | 1.8 | 2.1 | 2.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 119 | Shadowcraft Gloves (16712) | 0.1 |  |  |  | 0.1 | 0.2 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 137 | Grovekeeper Gauntlets (273897) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 141 | Grovekeeper Gauntlets (280991) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## waist (39 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildkeeper's Cord (278204) | 20.1 |  |  |  | 20.1 | 30.2 | 15.6 | top, current |  |
| 2 | Belt of the Archmage (18405) | 27.4 |  |  |  | 27.4 | 26.9 | 27.5 | top, guide |  |
| 3 | Webwoven Sash (278659) | 16.7 |  |  |  | 16.7 | 23.5 | 13.8 | top |  |
| 4 | Cincture of Possession (278428) | 23.0 |  |  |  | 23.0 | 22.6 | 23.3 | top |  |
| 5 | Defiler's Cloth Girdle (20163) | 20.7 |  |  | 2.5 | 23.2 | 22.6 | 23.2 | top |  |
| 6 | Feralheart Sash (226772) | 19.5 |  |  | 3.3 | 22.8 | 22.5 | 22.9 | top, guide |  |
| 7 | Ban'thok Sash (11662) | 14.8 |  |  |  | 14.8 | 21.6 | 11.9 | top, guide |  |
| 8 | Moonsplitter Cord (278308) | 13.1 |  |  |  | 13.1 | 20.0 | 10.1 | top |  |
| 9 | Belt of Restorative Gales (278272) | 19.5 |  |  |  | 19.5 | 19.3 | 19.7 | top |  |
| 10 | High Councillor's Sash of Magic (10144, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 11 | Master's Belt of Magic (10255, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top, guide |  |
| 12 | Adventurer's Belt of Magic (10259, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 13 | Eternal Cord of Magic (14337, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 14 | Supreme Sash of Magic (15434, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 15 | Mighty Girdle of Magic (10145, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 16 | Elegant Belt of Magic (10216, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 17 | Nightshade Girdle of Magic (10221, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 18 | Resplendent Belt of Magic (14327, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 19 | Elunite Cord (272401) | 17.5 |  |  |  | 17.5 | 17.5 | 17.8 | top, guide |  |
| 20 | Bonecaster's Belt of Magic (14304, suffix 990428) | 17.7 |  |  |  | 17.7 | 17.1 | 17.8 | top |  |
| 21 | Celestial Belt of Magic (14309, suffix 990428) | 17.7 |  |  |  | 17.7 | 17.1 | 17.8 | top |  |
| 22 | Grand Belt of Magic (15191, suffix 990428) | 17.7 |  |  |  | 17.7 | 17.1 | 17.8 | top |  |
| 23 | Peerless Belt of Magic (15428, suffix 990428) | 17.7 |  |  |  | 17.7 | 17.1 | 17.8 | top |  |
| 24 | Frostwolf Cloth Belt (19090) | 16.8 |  |  |  | 16.8 | 16.5 | 17.0 | top |  |
| 25 | Councillor's Sash of Magic (10103, suffix 990433) | 16.8 |  |  |  | 16.8 | 16.3 | 16.9 | top |  |
| 27 | Mystical Belt of Magic (10180, suffix 990433) | 16.8 |  |  |  | 16.8 | 16.3 | 16.9 | top |  |
| 28 | Swashbuckler's Belt of Magic (10190, suffix 990433) | 16.8 |  |  |  | 16.8 | 16.3 | 16.9 | top |  |
| 29 | Praetorian Girdle of Magic (15180, suffix 990433) | 16.8 |  |  |  | 16.8 | 16.3 | 16.9 | top |  |
| 30 | Jadefire Belt of Magic (15388, suffix 990433) | 16.8 |  |  |  | 16.8 | 16.3 | 16.9 | top |  |
| 31 | Girdle of Insight (18504) | 16.5 |  |  |  | 16.5 | 16.5 | 16.8 | guide |  |
| 32 | Dreadmist Belt (16702) | 11.5 |  |  | 5.0 | 16.6 | 16.6 | 16.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Magister's Belt (16685) | 10.9 |  |  | 5.0 | 16.0 | 16.1 | 16.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Crystallized Girdle (12606) | 14.2 |  |  |  | 14.2 | 14.2 | 14.4 | guide |  |
| 47 | Feralheart Girdle (226789) | 4.0 |  |  | 3.3 | 7.3 | 12.3 | 5.3 | set partner |  |
| 48 | Devout Belt (16696) | 6.8 |  |  | 5.0 | 11.8 | 12.2 | 12.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Feralheart Cord (226780) | 8.2 |  |  | 3.3 | 11.6 | 11.7 | 11.7 | set partner |  |
| 54 | Wildheart Belt (16716) | 6.3 |  |  | 5.0 | 11.4 | 11.6 | 11.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 79 | Feralheart Waistguard (226797) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 95 | Shadowcraft Belt (16713) | 0.1 |  |  |  | 0.1 | 0.2 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (44 of 1315 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Miststalker Leggings (278414) | 48.0 |  |  |  | 48.0 | 46.7 | 48.1 | top, current |  |
| 2 | Ironfeather Leggings (252486) | 42.8 |  |  |  | 42.8 | 41.9 | 43.1 | top, guide |  |
| 3 | Wildweave Pants (278389) | 31.1 |  |  |  | 31.1 | 41.8 | 26.6 | top |  |
| 4 | Dreadspun Legwraps (278934) | 31.8 |  |  |  | 31.8 | 41.5 | 27.3 | top |  |
| 5 | Moonscribe Trousers (278520) | 30.3 |  |  |  | 30.3 | 37.1 | 27.7 | top |  |
| 6 | Cabochon-Stitched Leggings (278663) | 33.6 |  |  |  | 33.6 | 32.8 | 33.8 | top |  |
| 7 | Grovekeeper Trousers (281001) | 23.2 |  |  | 7.1 | 30.3 | 30.1 | 30.6 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Grovekeeper Trousers (273884) | 21.0 |  |  | 7.1 | 28.0 | 27.9 | 28.3 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 9 | High Councillor's Pants of Magic (10141, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 10 | Mighty Leggings of Magic (10152, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top, guide |  |
| 11 | Master's Leggings of Magic (10252, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top, guide |  |
| 12 | Adventurer's Legguards of Magic (10262, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 13 | Eternal Sarong of Magic (14334, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 14 | Supreme Leggings of Magic (15440, suffix 990558) | 27.7 |  |  |  | 27.7 | 26.9 | 27.9 | top |  |
| 15 | Skyshroud Leggings (13170) | 27.2 |  |  |  | 27.2 | 26.7 | 27.5 | top, guide |  |
| 16 | Feralheart Kilt (226779) | 23.8 |  |  | 3.3 | 27.1 | 26.8 | 27.4 | top, guide |  |
| 17 | Outrider's Silk Leggings (22747) | 26.8 |  |  |  | 26.8 | 26.5 | 27.1 | top |  |
| 18 | Elegant Leggings of Magic (10217, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top, guide |  |
| 19 | Nightshade Leggings of Magic (10227, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 20 | Grand Legguards of Magic (15194, suffix 990568) | 26.9 |  |  |  | 26.9 | 26.0 | 27.1 | top |  |
| 21 | Leggings of Arcana (12756) | 26.3 |  |  |  | 26.3 | 26.1 | 26.6 | top |  |
| 22 | Celestial Kilt of Magic (14315, suffix 990537) | 25.2 |  |  |  | 25.2 | 24.4 | 25.4 | top |  |
| 23 | Resplendent Sarong of Magic (14324, suffix 990537) | 25.2 |  |  |  | 25.2 | 24.4 | 25.4 | top |  |
| 24 | Peerless Leggings of Magic (15431, suffix 990537) | 25.2 |  |  |  | 25.2 | 24.4 | 25.4 | top |  |
| 27 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 24.4 |  |  |  | 24.4 | 23.6 | 24.5 | top |  |
| 38 | Magister's Leggings (16687) | 11.4 |  |  | 5.0 | 16.4 | 22.8 | 13.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Luminary Kilt (11823) | 21.9 |  |  |  | 21.9 | 21.8 | 22.2 | guide |  |
| 57 | Dreadmist Leggings (16699) | 12.7 |  |  | 5.0 | 17.7 | 17.8 | 17.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | The Postmaster's Trousers (13389) | 14.4 |  |  | 2.5 | 17.0 | 17.1 | 17.2 | set partner |  |
| 60 | Grovekeeper Legguards (280971) | 14.8 |  |  | 1.9 | 16.7 | 16.9 | 17.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 65 | Ghostloom Leggings (14545) | 15.9 |  |  |  | 15.9 | 15.9 | 16.1 | guide |  |
| 68 | Stormshroud Pants (15057) | 15.8 |  |  |  | 15.8 | 15.2 | 15.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 70 | Feralheart Pants (226787) | 11.3 |  |  | 3.3 | 14.6 | 14.7 | 14.8 | set partner |  |
| 71 | Grovekeeper Legguards (273892) | 12.6 |  |  | 1.9 | 14.5 | 14.7 | 14.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 72 | Devout Skirt (16694) | 9.5 |  |  | 5.0 | 14.5 | 14.7 | 14.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Wildheart Kilt (16719) | 9.2 |  |  | 5.0 | 14.3 | 14.4 | 14.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Defias Enforcer's Legguards (276746) | 3.1 |  |  |  | 3.1 | 10.0 | 0.0 | unvalued: set not in the sim |  |
| 106 | Feralheart Trousers (226791) | 2.1 |  |  | 3.3 | 5.4 | 5.7 | 5.5 | set partner |  |
| 109 | Grovekeeper Kilt (280995) | 3.0 |  |  |  | 3.0 | 3.4 | 3.2 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 110 | Feralheart Legguards (226799) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 114 | Grovekeeper Kilt (273888) | 2.7 |  |  |  | 2.7 | 3.0 | 2.8 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 125 | Shadowcraft Pants (16709) | 0.2 |  |  |  | 0.2 | 0.2 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Grovekeeper Leggings (273896) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 151 | Grovekeeper Leggings (280989) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## feet (45 of 1114 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 20.2 |  |  |  | 20.2 | 33.3 | 14.6 | top, current |  |
| 2 | Grovekeeper Stompers (281002) | 18.2 |  |  | 7.1 | 25.2 | 32.1 | 22.4 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Grovekeeper Stompers (273887) | 15.8 |  |  | 7.1 | 22.9 | 29.0 | 20.3 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Footpads of Secret Trysts (278966) | 25.7 |  |  |  | 25.7 | 25.2 | 25.8 | top |  |
| 5 | Feralheart Galoshes (226774) | 21.3 |  |  | 3.3 | 24.6 | 24.4 | 24.9 | top, guide |  |
| 6 | Master's Boots of Magic (10247, suffix 990447) | 21.0 |  |  |  | 21.0 | 20.3 | 21.1 | top |  |
| 7 | Supreme Shoes of Magic (15435, suffix 990447) | 21.0 |  |  |  | 21.0 | 20.3 | 21.1 | top, guide |  |
| 8 | Footpads of Final Judgment (278976) | 20.8 |  |  |  | 20.8 | 20.6 | 21.1 | top |  |
| 9 | Waterspout Boots (18322) | 19.9 |  |  |  | 19.9 | 19.5 | 20.1 | top, guide |  |
| 10 | High Councillor's Boots of Magic (10137, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 11 | Mighty Boots of Magic (10146, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 12 | Adventurer's Boots of Magic (10257, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 13 | Eternal Boots of Magic (14329, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 14 | Grand Boots of Magic (15189, suffix 990454) | 19.3 |  |  |  | 19.3 | 18.7 | 19.5 | top |  |
| 15 | Omnicast Boots (11822) | 18.8 |  |  |  | 18.8 | 18.5 | 19.0 | top, guide |  |
| 16 | Venomspew Footpads (275606) | 18.6 |  |  |  | 18.6 | 18.0 | 18.7 | top |  |
| 17 | Bileblister Boots (275612) | 18.6 |  |  |  | 18.6 | 18.0 | 18.7 | top, guide |  |
| 18 | Footwraps of the Fallen Watch (278254) | 18.4 |  |  |  | 18.4 | 18.3 | 18.7 | top |  |
| 19 | Elegant Boots of Magic (10211, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 20 | Nightshade Boots of Magic (10222, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 21 | Celestial Slippers of Magic (14310, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 22 | Resplendent Boots of Magic (14319, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 23 | Peerless Boots of Magic (15426, suffix 990392) | 18.5 |  |  |  | 18.5 | 17.9 | 18.6 | top |  |
| 24 | Footwraps of Serenity (278455) | 18.3 |  |  |  | 18.3 | 18.1 | 18.3 | top |  |
| 25 | Dragonrider Boots (18102) | 17.8 |  |  |  | 17.8 | 17.6 | 18.1 | top |  |
| 26 | Councillor's Boots of Magic (10095, suffix 990428) | 17.7 |  |  |  | 17.7 | 17.1 | 17.8 | top |  |
| 34 | Kayser's Boots of Precision (22231) | 9.4 |  |  |  | 9.4 | 16.6 | 6.6 | guide |  |
| 43 | Magister's Boots (16682) | 10.1 |  |  | 5.0 | 15.1 | 15.2 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Grovekeeper Boots (280967) | 12.4 |  |  | 1.9 | 14.3 | 14.5 | 14.6 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Defiler's Cloth Boots (20159) | 11.4 |  |  | 2.5 | 14.0 | 13.8 | 14.1 | set partner |  |
| 48 | Dreadmist Sandals (16704) | 8.8 |  |  | 5.0 | 13.9 | 13.8 | 14.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | The Postmaster's Treads (13391) | 10.1 |  |  | 2.5 | 12.7 | 12.7 | 12.8 | set partner |  |
| 52 | Grovekeeper Boots (273895) | 10.2 |  |  | 1.9 | 12.2 | 12.4 | 12.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Feralheart Sandals (226781) | 8.3 |  |  | 3.3 | 11.7 | 11.9 | 11.8 | set partner |  |
| 57 | Stormcloth Boots (10039) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | unvalued: set not in the sim |  |
| 59 | Devout Sandals (16691) | 5.2 |  |  | 5.0 | 10.3 | 10.4 | 10.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Wildheart Boots (16715) | 5.1 |  |  | 5.0 | 10.1 | 10.2 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Grovekeeper Treads (280990) | 2.5 |  |  |  | 2.5 | 8.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 82 | Grovekeeper Treads (273899) | 2.2 |  |  |  | 2.2 | 7.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 86 | Feralheart Walkers (226794) | 2.1 |  |  | 3.3 | 5.4 | 5.7 | 5.5 | set partner |  |
| 89 | Feralheart Treads (226803) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 90 | Shadowcraft Boots (16711) | 0.9 |  |  |  | 0.9 | 3.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 102 | Grovekeeper Sandals (280996) | 1.3 |  |  |  | 1.3 | 1.5 | 1.4 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 105 | Grovekeeper Sandals (273891) | 1.2 |  |  |  | 1.2 | 1.3 | 1.2 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 146 | Defias Enforcer's Prowlers (287021) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (34 of 1000 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 23.3 |  |  |  | 23.3 | 31.1 | 19.8 | top, current |  |
| 2 | Band of the Bound Wyrm (278395) | 16.6 |  |  |  | 16.6 | 25.1 | 12.7 | top, current |  |
| 3 | Warden's Signet of Brilliance (275982) | 22.2 |  |  |  | 22.2 | 21.4 | 22.2 | top, guide |  |
| 4 | Paradox Band (279499) | 20.5 |  |  |  | 20.5 | 19.7 | 20.7 | top |  |
| 5 | Rune Band of Wizardry (22339) | 14.0 |  |  |  | 14.0 | 20.5 | 11.0 | top, guide |  |
| 6 | Watcher's Signet of Brilliance (275977) | 20.5 |  |  |  | 20.5 | 19.8 | 20.5 | top |  |
| 7 | Channeler's Ring (272406) | 13.0 |  |  |  | 13.0 | 19.9 | 10.1 | top, guide |  |
| 8 | Eye of Orgrimmar (12545) | 19.4 |  |  |  | 19.4 | 18.9 | 19.6 | top, guide |  |
| 9 | Ring of Violet Diamonds (278921) | 17.6 |  |  |  | 17.6 | 17.3 | 17.8 | top |  |
| 10 | Don Julio's Band (19325) | 11.0 |  |  |  | 11.0 | 17.5 | 7.8 | top, guide |  |
| 11 | Don Mauricio's Band of Domination (22433) | 17.1 |  |  |  | 17.1 | 16.5 | 17.1 | top, guide |  |
| 12 | Maiden's Circle (13001) | 16.4 |  |  |  | 16.4 | 16.0 | 16.5 | top, guide |  |
| 13 | Tracker's Signet of Brilliance (275973) | 16.3 |  |  |  | 16.3 | 15.7 | 16.2 | top |  |
| 14 | Band of Fallen Ambition (280212) | 4.9 |  |  |  | 4.9 | 15.9 | 0.0 | top |  |
| 15 | Dragonslayer's Signet (18403) | 15.6 |  |  |  | 15.6 | 15.3 | 15.7 | top |  |
| 16 | Don Rodrigo's Band (21563) | 15.6 |  |  |  | 15.6 | 15.0 | 15.5 | top |  |
| 17 | Ring of Last Light (278311) | 10.3 |  |  |  | 10.3 | 15.6 | 7.8 | top |  |
| 18 | Gloomrunner's Ring (278426) | 4.6 |  |  |  | 4.6 | 14.9 | 0.0 | top |  |
| 19 | Jereman's Bauble (275738) | 14.5 |  |  |  | 14.5 | 14.4 | 14.7 | top, guide |  |
| 20 | Band of the Damned (276073) | 14.5 |  |  |  | 14.5 | 14.4 | 14.7 | top, guide |  |
| 21 | Initiate's Signet of Brilliance (275969) | 14.6 |  |  |  | 14.6 | 14.1 | 14.5 | top |  |
| 22 | The Postmaster's Seal (13392) | 11.6 |  |  | 2.5 | 14.1 | 13.9 | 14.2 | top, guide |  |
| 23 | Nighthunt Signet (278547) | 13.1 |  |  |  | 13.1 | 12.9 | 13.3 | top |  |
| 24 | Astraea's Promise (278498) | 12.9 |  |  |  | 12.9 | 12.9 | 13.1 | top |  |
| 25 | Ring of Feral Hunger (279512) | 12.6 |  |  |  | 12.6 | 12.4 | 12.8 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 12.4 |  |  |  | 12.4 | 12.3 | 12.6 | top |  |
| 27 | Ring of Demonic Guile (18314) | 4.9 |  |  |  | 4.9 | 12.0 | 1.9 | guide |  |
| 28 | Advisor's Ring (19518) | 11.9 |  |  |  | 11.9 | 11.6 | 12.0 | top |  |
| 29 | Blood of the Martyr (17045) | 11.8 |  |  |  | 11.8 | 11.6 | 11.9 | top |  |
| 30 | Deep Rooted Ring (19109) | 11.8 |  |  |  | 11.8 | 11.6 | 11.9 | top |  |
| 31 | Fordring's Seal (16058) | 11.1 |  |  |  | 11.1 | 10.9 | 11.2 | top |  |
| 32 | Votive Ring (278519) | 11.0 |  |  |  | 11.0 | 11.0 | 11.2 | top |  |
| 50 | Runed Ring of Intellect (862, suffix 214) | 8.2 |  |  |  | 8.2 | 8.3 | 8.4 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (63 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 19.3 |  |  | 19.3 | 19.3 | 19.3 | top, current | yes |
| 2 | Prism of Duality (278304) | 3.7 | 4.6 |  |  | 8.3 | 16.5 | 4.6 | top |  |
| 3 | Weakness Analyzer (272438) | 15.1 | 1.1 |  |  | 16.3 | 15.8 | 16.3 | top, current | yes |
| 4 | Blackhand's Breadth (13965) | 7.9 | 7.5 |  |  | 15.3 | 15.1 | 15.2 | top |  |
| 5 | Infernal Lasso (219345) | 6.7 | 8.3 |  |  | 15.1 | 14.9 | 15.1 | top, guide |  |
| 6 | Briarwood Reed (12930) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top, guide |  |
| 7 | Jewel of the Guard Captain (270225) | 10.7 |  |  |  | 10.7 | 10.3 | 10.7 | top, guide |  |
| 8 | Bolt's Charged Eyeball (280032) | 0.0 | 10.3 |  |  | 10.3 | 10.3 | 10.3 | top |  |
| 9 | Smolderweb's Eye (13213) | 3.1 |  |  |  | 3.1 | 10.0 | 0.0 | top, guide |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 9.4 |  |  | 9.4 | 9.4 | 9.4 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 9.2 |  |  |  | 9.2 | 9.0 | 9.3 | top, guide |  |
| 12 | Eye of the Beast (13968) | 7.9 | 1.4 |  |  | 9.3 | 9.0 | 9.2 | top, guide |  |
| 13 | Barov Peasant Caller (14022) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 14 | Rune of the Guard Captain (19120) | 2.2 |  |  |  | 2.2 | 7.0 | 0.0 | top, guide |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 16 | Everlook Pathcarver (274759) | 0.0 | 6.5 |  |  | 6.5 | 6.5 | 6.5 | top |  |
| 17 | Royal Seal of Eldre'Thalas (18470) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | top |  |
| 18 | Serenity Field (272439) | 5.9 | -0.0 |  |  | 5.9 | 5.7 | 5.9 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | top |  |
| 20 | Uther's Strength (11302) | 5.0 |  |  |  | 5.0 | 4.9 | 5.1 | top |  |
| 21 | Cannonball Runner (13382) | 1.5 |  |  |  | 1.5 | 5.0 | 0.0 | top, unvalued: unmodelled use |  |
| 22 | Second Wind (11819) | 4.2 |  |  |  | 4.2 | 4.1 | 4.2 | top |  |
| 23 | Inverted Stopwatch (278975) | 2.5 |  |  |  | 2.5 | 3.4 | 2.2 | top |  |
| 24 | Linken's Boomerang (11905) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | top |  |
| 25 | Adaptive Combat Assistant (272437) | 0.0 | 0.9 |  |  | 0.9 | 0.9 | 0.9 | top |  |
| 26 | Scalding Flamehoof (280074) | 0.7 |  |  |  | 0.7 | 0.8 | 0.7 | top |  |
| 27 | Golden Banana (270226) | 0.0 | 0.6 |  |  | 0.6 | 0.6 | 0.6 | top |  |
| 28 | Burst of Knowledge (11832) | 0.2 |  |  |  | 0.2 | 0.4 | 0.2 | top, guide |  |
| 32 | Ankh of Life (1713) | 0.1 |  |  |  | 0.1 | 0.2 | 0.1 | unvalued: unmodelled use |  |
| 36 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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
| 69 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Defiler's Talisman (20072) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Defiler's Talisman (21115) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 94 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 99 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (45 of 889 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 101.3 | 1.1 |  |  | 102.5 | 99.6 | 103.0 | top, top two-hand |  |
| 2 | Ironbark Staff (20220) | 92.2 |  |  |  | 92.2 | 89.6 | 92.7 | top, top two-hand, guide |  |
| 3 | Bandalar's Grasp (278209) | 85.8 |  |  |  | 85.8 | 90.7 | 82.9 | top, top one-hand, current |  |
| 4 | Parallax (278671) | 90.0 |  |  |  | 90.0 | 89.2 | 90.4 | top, top two-hand |  |
| 5 | The Tangleclaw (278668) | 88.3 |  |  |  | 88.3 | 85.7 | 89.0 | top, top one-hand |  |
| 6 | Astralthorn Dagger (278454) | 87.0 |  |  |  | 87.0 | 84.2 | 87.6 | top, top one-hand |  |
| 7 | Dream's Divide (279513) | 79.9 |  |  |  | 79.9 | 84.5 | 77.4 | top, top one-hand |  |
| 8 | Mindfang (20214) | 81.9 |  |  |  | 81.9 | 79.2 | 82.2 | top, top one-hand |  |
| 9 | Headmaster's Charge (13937) | 75.9 | 2.3 |  |  | 78.2 | 75.9 | 78.6 | top, top two-hand, guide |  |
| 10 | Hand of Edward the Odd (2243) | 78.0 |  |  |  | 78.0 | 75.8 | 78.5 | top, top one-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 73.1 |  |  |  | 73.1 | 71.3 | 73.8 | top, top two-hand, guide |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 67.1 |  |  |  | 67.1 | 72.5 | 64.6 | top, top two-hand, guide |  |
| 13 | Rod of the Ogre Magi (18534) | 71.9 |  |  |  | 71.9 | 70.1 | 72.3 | top, top two-hand, guide |  |
| 14 | Staff of Sorrow (280082) | 62.8 |  |  |  | 62.8 | 71.8 | 58.7 | top, top two-hand, guide |  |
| 15 | Stoneflower Staff (18353) | 70.7 |  |  |  | 70.7 | 69.0 | 71.3 | top, top two-hand, guide |  |
| 16 | Gallowsbough (278664) | 68.4 |  |  |  | 68.4 | 67.0 | 68.9 | top, top two-hand |  |
| 17 | Witchblade (13964) | 68.0 |  |  |  | 68.0 | 66.0 | 68.5 | top, top one-hand, guide |  |
| 18 | Hand of the Zealous (276397) | 67.7 |  |  |  | 67.7 | 65.9 | 68.1 | top, top two-hand, guide |  |
| 19 | Whiteout Staff (19101) | 66.4 |  |  |  | 66.4 | 64.9 | 67.0 | top, top two-hand, guide |  |
| 20 | Mastersmith's Hammer (18048) | 60.2 |  |  |  | 60.2 | 65.3 | 57.5 | top, top one-hand, guide |  |
| 21 | Grove Subjugator's Blade (287034) | 64.9 |  |  |  | 64.9 | 62.8 | 65.2 | top, top one-hand, guide |  |
| 22 | Trindlehaven Staff (13161) | 63.2 |  |  |  | 63.2 | 61.9 | 63.8 | top, top two-hand |  |
| 23 | Darkspear Insurgent's Spellblade (272083) | 62.4 |  |  |  | 62.4 | 60.7 | 62.9 | top, top one-hand |  |
| 24 | Kindling Stave (11750) | 60.3 |  |  |  | 60.3 | 58.7 | 60.7 | top |  |
| 25 | Wisepaw Totem (274420) | 59.3 |  |  |  | 59.3 | 58.0 | 59.9 | top |  |
| 26 | Dancing Sliver (15854) | 59.5 |  |  |  | 59.5 | 58.0 | 59.9 | top |  |
| 27 | Elderwild Construction Hammer (281586) | 58.9 |  |  |  | 58.9 | 57.3 | 59.3 | top one-hand, top |  |
| 28 | Blade of Eternal Darkness (17780) | 52.1 | 6.4 |  |  | 58.6 | 56.9 | 58.9 | top one-hand, guide |  |
| 29 | Energetic Rod (18321) | 58.0 |  |  |  | 58.0 | 56.3 | 58.4 | top one-hand, guide |  |
| 30 | Spire of the Stoneshaper (12532) | 56.6 |  |  |  | 56.6 | 55.3 | 57.2 | unvalued: unmodelled use |  |
| 84 | Impervious Giant (11921) | 14.9 |  |  |  | 14.9 | 21.3 | 11.7 | guide |  |
| 89 | The Unstoppable Force (19323) | 15.8 |  |  |  | 15.8 | 15.2 | 15.6 | unvalued: unmodelled chance on hit |  |
| 109 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 2.5 | 2.5 | 2.5 | 2.5 | set partner |  |
| 125 | Fist of Stone (17733) | 0.1 |  |  |  | 0.1 | 0.1 | 0.0 | unvalued: unmodelled chance on hit |  |
| 132 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 139 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 140 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 142 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 145 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 153 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 159 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 164 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 171 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 187 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 188 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (32 of 722 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 24.4 |  |  |  | 24.4 | 23.6 | 24.5 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 20.1 |  |  |  | 20.1 | 19.8 | 20.3 | top, unvalued: unmodelled use |  |
| 3 | Obsidian Bauble (18316) | 18.1 |  |  |  | 18.1 | 17.7 | 18.2 | top, guide |  |
| 4 | Spirit of Aquementas (11904) | 17.7 |  |  |  | 17.7 | 17.1 | 17.8 | top, guide |  |
| 5 | Tome of Arcane Domination (19308) | 17.3 |  |  |  | 17.3 | 16.6 | 17.4 | top, guide |  |
| 6 | Tome of the Lost (22253) | 16.3 |  |  |  | 16.3 | 16.0 | 16.5 | top, guide |  |
| 7 | High Councillor's Scepter of Magic (15941, suffix 990400) | 16.0 |  |  |  | 16.0 | 15.5 | 16.1 | top |  |
| 8 | Master's Rod of Magic (15942, suffix 990400) | 16.0 |  |  |  | 16.0 | 15.5 | 16.1 | top |  |
| 9 | Eternal Rod of Magic (15989, suffix 990400) | 16.0 |  |  |  | 16.0 | 15.5 | 16.1 | top |  |
| 10 | Elegant Scepter of Magic (15940, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 11 | Bonecaster's Star of Magic (15986, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 12 | Astral Orb of Magic (15987, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 13 | Resplendent Orb of Magic (15988, suffix 990410) | 15.1 |  |  |  | 15.1 | 14.6 | 15.2 | top |  |
| 14 | Scepter of Interminable Focus (22329) | 10.8 |  |  |  | 10.8 | 14.2 | 9.3 | top, guide |  |
| 15 | Mystical Orb of Magic (15938, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 16 | Councillor's Scepter of Magic (15939, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 17 | Opulent Scepter of Magic (15984, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 18 | Arachnidian Branch of Magic (15985, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.0 | 13.5 | top |  |
| 19 | Abjurer's Crystal of Magic (9944, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 20 | Duskwoven Branch of Magic (15936, suffix 990235) | 12.6 |  |  |  | 12.6 | 12.2 | 12.7 | top |  |
| 21 | Glowing Black Orb (20694) | 11.8 |  |  |  | 11.8 | 11.6 | 11.9 | top |  |
| 22 | Gossamer Rod of Magic (7557, suffix 990205) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 23 | Bloodwoven Rod of Magic (15982, suffix 990205) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 24 | Gaea's Scepter of Magic (15983, suffix 990205) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 25 | Drakestone of Arcane Wrath (10796, suffix 1813) | 11.7 |  |  |  | 11.7 | 11.2 | 11.8 | top |  |
| 26 | Despair's End (278405) | 11.4 |  |  |  | 11.4 | 11.4 | 11.6 | top |  |
| 30 | Milli's Lexicon (18536) | 9.4 |  |  |  | 9.4 | 9.2 | 9.5 | guide |  |
| 37 | Penelope's Rose (15805) | 7.8 |  |  |  | 7.8 | 7.9 | 8.0 | guide |  |
| 44 | Testament of Hope (13315) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | unvalued: unmodelled use |  |
| 47 | Book of the Dead (13353) | 2.6 |  |  |  | 2.6 | 3.0 | 2.7 | unvalued: unmodelled use |  |
| 56 | Lapidis Tankard of Tidesippe (4696) | 1.0 |  |  |  | 1.0 | 1.2 | 1.0 | guide: unmodelled use |  |
| 65 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Moon (23197) | 0.0 | 3.6 |  |  | 3.6 | 3.6 | 3.6 | top, current |  |
| 2 | Swarming Idol (272430) | 0.0 | 0.0 |  |  | 0.0 | 0.0 | 0.0 | top, guide |  |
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


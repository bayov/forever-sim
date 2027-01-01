# Shortlist: balance

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `7c781ec550ad7947e64a`, in 32s. Each slot keeps the top 25 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.4% (below 17% spell hit).

Final set: spell hit 16.9% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 7.8437, Hit 2.4041, SpellPenetration 1.5478, SpellHaste 1.3802, SpellPower 0.8455, SpellDamage 0.8455
- below 17% spell hit: Hit 9.8572, Crit 7.1231, SpellHaste 1.8955, SpellPenetration 1.5617, SpellPower 0.8256, SpellDamage 0.8256
- above 17% spell hit: Crit 7.9257, SpellHaste 1.8005, SpellPenetration 1.5487, SpellPower 0.8494, SpellDamage 0.8494, ArcanePower 0.5621

## head (46 of 1251 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 39.0 |  |  |  | 39.0 | 51.8 | 34.7 | top, current | yes |
| 2 | Crown of the Hollow Queen (278615) | 34.9 |  |  |  | 34.9 | 41.6 | 32.5 | top |  |
| 3 | Spellweaver's Turban (22267) | 30.4 |  |  |  | 30.4 | 37.2 | 28.1 | top, guide |  |
| 4 | Feralheart Cowl (226773) | 33.3 |  |  | 3.3 | 36.6 | 35.1 | 36.6 | top, guide |  |
| 5 | Grovekeeper Cowl (280998) | 22.5 |  |  | 6.4 | 28.9 | 35.8 | 26.4 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Tempestwing Circlet (278280) | 34.0 |  |  |  | 34.0 | 32.2 | 33.9 | top |  |
| 7 | Circlet of Preserved Moments (278940) | 29.4 |  |  |  | 29.4 | 28.5 | 29.3 | top |  |
| 8 | Hood of Twisted Renewal (278247) | 28.4 |  |  |  | 28.4 | 26.5 | 28.4 | top |  |
| 9 | Master's Hat of Magic (10250, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top, guide |  |
| 10 | Adventurer's Bandana of Magic (10261, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 11 | Eternal Crown of Magic (14332, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 12 | Supreme Crown of Magic (15439, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 13 | Crimson Felt Hat (18727) | 27.3 |  |  |  | 27.3 | 26.6 | 27.3 | top, guide |  |
| 14 | High Councillor's Circlet of Magic (10139, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 15 | Mighty Helmet of Magic (10150, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 16 | Nightshade Helmet of Magic (10226, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 17 | Celestial Crown of Magic (14312, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 18 | Resplendent Circlet of Magic (14322, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 19 | Grand Crown of Magic (15193, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 20 | Mask of the Unforgiven (13404) | 12.7 |  |  |  | 12.7 | 26.8 | 7.9 | top, guide |  |
| 21 | Elegant Circlet of Magic (10219, suffix 990537) | 25.4 |  |  |  | 25.4 | 24.8 | 25.5 | top |  |
| 22 | Bonecaster's Crown of Magic (14307, suffix 990537) | 25.4 |  |  |  | 25.4 | 24.8 | 25.5 | top |  |
| 23 | Peerless Headband of Magic (15430, suffix 990537) | 25.4 |  |  |  | 25.4 | 24.8 | 25.5 | top |  |
| 24 | Councillor's Circlet of Magic (10097, suffix 990527) | 24.5 |  |  |  | 24.5 | 23.9 | 24.6 | top |  |
| 25 | Wanderer's Hat of Magic (10111, suffix 990527) | 24.5 |  |  |  | 24.5 | 23.9 | 24.6 | top |  |
| 26 | Praetorian Coif of Magic (15185, suffix 990527) | 24.5 |  |  |  | 24.5 | 23.9 | 24.6 | top |  |
| 27 | Living Crown (252561) | 24.6 |  |  |  | 24.6 | 23.9 | 24.5 | top, guide |  |
| 28 | The Postmaster's Band (13390) | 17.4 |  |  | 6.5 | 23.9 | 23.3 | 23.7 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 33 | Feralheart Headdress (226786) | 20.4 |  |  | 3.3 | 23.7 | 22.6 | 23.7 | set partner |  |
| 37 | Soothsayer's Headdress (17740) | 22.3 |  |  |  | 22.3 | 21.7 | 22.3 | guide |  |
| 38 | Helm of the New Moon (22407) | 22.1 |  |  |  | 22.1 | 21.5 | 22.1 | guide |  |
| 43 | Ragnar's Favorite Hat (270123) | 18.1 |  |  |  | 18.1 | 21.4 | 17.0 | guide |  |
| 44 | Dreadmist Mask (16698) | 16.2 |  |  | 5.1 | 21.3 | 20.7 | 21.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Magister's Crown (16686) | 14.9 |  |  | 5.1 | 20.0 | 19.4 | 19.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Devout Crown (16693) | 10.5 |  |  | 5.1 | 15.6 | 15.2 | 15.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Grovekeeper Cover (280977) | 12.9 |  |  | 1.9 | 14.8 | 14.4 | 14.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 71 | Feralheart Cap (226792) | 10.4 |  |  | 3.3 | 13.8 | 12.9 | 13.7 | set partner |  |
| 73 | Wildheart Cowl (16720) | 8.1 |  |  | 5.1 | 13.2 | 12.8 | 13.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Stormrage Cover (16900) | 6.0 |  |  |  | 6.0 | 5.6 | 5.7 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Grovekeeper Antlers (280992) | 3.7 |  |  |  | 3.7 | 3.5 | 3.6 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 96 | Feralheart Faceguard (226801) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 113 | Shadowcraft Cap (16707) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 121 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 129 | Grovekeeper Headdress (280986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 132 | Defias Enforcer's Mask (287019) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (36 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 26.6 |  |  |  | 26.6 | 34.2 | 24.0 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 25.2 |  |  |  | 25.2 | 24.2 | 25.3 | top |  |
| 3 | Orb of the Darkmoon (19426) | 18.7 |  |  |  | 18.7 | 18.2 | 18.7 | top, guide |  |
| 4 | Nacreous Shell Necklace (22403) | 11.5 |  |  |  | 11.5 | 18.7 | 9.1 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 10.2 |  |  |  | 10.2 | 17.0 | 7.9 | top |  |
| 6 | Hunter's Trophy (278980) | 3.8 |  |  |  | 3.8 | 15.8 | 0.0 | top, conditional |  |
| 7 | Whisperchain Amulet (278453) | 14.6 |  |  |  | 14.6 | 13.7 | 14.7 | top |  |
| 8 | Star of Mystaria (12103) | 4.5 |  |  |  | 4.5 | 14.1 | 1.3 | top, guide |  |
| 9 | Skywarden Pendant (278298) | 6.3 |  |  |  | 6.3 | 13.4 | 4.0 | top |  |
| 10 | Beads of Ogre Mojo (22149) | 13.2 |  |  |  | 13.2 | 12.8 | 13.2 | top |  |
| 11 | Emberfury Talisman (12929) | 12.9 |  |  |  | 12.9 | 12.1 | 13.0 | top, guide |  |
| 12 | Umbrinoth's Heart (278913) | 12.9 |  |  |  | 12.9 | 12.6 | 12.9 | top |  |
| 13 | Lady Maye's Pendant (14558) | 12.8 |  |  |  | 12.8 | 12.4 | 12.7 | top, guide |  |
| 14 | Horn of Ve'han (275736) | 3.1 |  |  |  | 3.1 | 12.8 | 0.0 | top |  |
| 15 | Archlight Talisman (15856) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 16 | Locket of Forbidden Love (279498) | 11.8 |  |  |  | 11.8 | 10.7 | 11.9 | top |  |
| 17 | Illegible Dogtags (274384) | 11.7 |  |  |  | 11.7 | 11.4 | 11.8 | top |  |
| 18 | Demon Worshipper's Necklace (287035) | 11.7 |  |  |  | 11.7 | 11.4 | 11.7 | top, conditional |  |
| 19 | Museum Keeper's Chain (281636) | 11.2 |  |  |  | 11.2 | 10.8 | 11.1 | top |  |
| 20 | Tempest Talisman (18317) | 10.7 |  |  |  | 10.7 | 9.9 | 10.7 | top |  |
| 21 | Eskhandar's Collar (18205) | 7.8 |  |  | 2.6 | 10.5 | 9.7 | 10.5 | top |  |
| 22 | Frost's Whisper Pendant (281281) | 10.1 |  |  |  | 10.1 | 9.9 | 10.2 | top |  |
| 23 | Everstaring Abomination Eye (284097) | 2.4 |  |  |  | 2.4 | 9.9 | 0.0 | top |  |
| 24 | Beads of Ogre Might (22150) | 2.4 |  |  |  | 2.4 | 9.9 | 0.0 | top |  |
| 25 | Pendant of Celerity (22340) | 2.4 |  |  |  | 2.4 | 9.9 | 0.0 | top |  |
| 26 | Sentimental Locket (276740) | 2.4 |  |  |  | 2.4 | 9.9 | 0.0 | top |  |
| 27 | Seed of Unreason (278271) | 9.5 |  |  |  | 9.5 | 8.7 | 9.5 | top |  |
| 28 | Animated Chain Necklace (18723) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top |  |
| 29 | Braided Seer Stones (282019) | 8.5 |  |  |  | 8.5 | 8.3 | 8.6 | top |  |
| 30 | Jeweled Amulet of Cainwyn (1443) | 8.5 |  |  |  | 8.5 | 8.2 | 8.4 | top |  |
| 31 | High Order Pendant (281286) | 8.0 |  |  |  | 8.0 | 7.7 | 7.9 | top |  |
| 32 | Mark of Fordring (15411) | 7.8 |  |  |  | 7.8 | 7.1 | 7.9 | top |  |
| 33 | Riptide Pendant (278933) | 7.8 |  |  |  | 7.8 | 7.1 | 7.9 | top |  |
| 73 | Lei of Lilies (1315) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 74 | Lady Alizabeth's Pendant (13002) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | guide |  |
| 103 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (47 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 28.9 |  |  |  | 28.9 | 43.9 | 23.9 | top, guide |  |
| 2 | Deepburn Mantle (278946) | 33.4 |  |  |  | 33.4 | 43.4 | 30.0 | top, current | yes |
| 3 | Dreamless Sky Epaulets (278441) | 24.7 |  |  |  | 24.7 | 34.5 | 21.2 | top |  |
| 4 | Mantle of Malignant Ascension (279482) | 33.6 |  |  |  | 33.6 | 32.2 | 33.7 | top |  |
| 5 | Grovekeeper Shoulderpads (280999) | 24.6 |  |  | 6.4 | 31.1 | 30.6 | 31.0 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Feralheart Spaulders (226778) | 20.7 |  |  | 3.3 | 24.0 | 31.0 | 21.6 | top, guide |  |
| 7 | Grovekeeper Shoulderpads (273886) | 21.7 |  |  | 6.4 | 28.1 | 27.8 | 28.1 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Ironfeather Shoulders (15067) | 16.5 |  |  | 8.5 | 24.9 | 24.4 | 24.8 | top, guide |  |
| 9 | Mantle of the Timbermaw (19050) | 24.6 |  |  |  | 24.6 | 23.4 | 24.7 | top, guide |  |
| 10 | Argent Shoulders (19059) | 21.2 |  |  |  | 21.2 | 20.7 | 21.3 | top, guide |  |
| 11 | Master's Mantle of Magic (10253, suffix 990447) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top |  |
| 12 | Adventurer's Shoulders of Magic (10263, suffix 990447) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top |  |
| 13 | Eternal Spaulders of Magic (14335, suffix 990447) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top |  |
| 14 | Supreme Shoulders of Magic (15441, suffix 990447) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top |  |
| 15 | Spritewing Mantle (278263) | 21.1 |  |  |  | 21.1 | 19.9 | 21.0 | top |  |
| 16 | Burial Shawl (18681) | 19.9 |  |  |  | 19.9 | 19.3 | 19.8 | top, guide |  |
| 17 | High Councillor's Mantle of Magic (10142, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 18 | Mighty Spaulders of Magic (10153, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 19 | Elegant Mantle of Magic (10210, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 20 | Nightshade Spaulders of Magic (10228, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 21 | Resplendent Epaulets of Magic (14325, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 22 | Sunken Spaulders (278442) | 18.7 |  |  |  | 18.7 | 17.6 | 18.6 | top |  |
| 23 | Celestial Pauldrons of Magic (14316, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 24 | Peerless Shoulders of Magic (15432, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 25 | Grand Shoulders of Magic (15693, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 31 | Dreadmist Mantle (16701) | 12.1 |  |  | 5.1 | 17.2 | 16.8 | 17.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Halycon's Muzzle (13961) | 16.2 |  |  |  | 16.2 | 15.7 | 16.1 | guide |  |
| 43 | Highlander's Epaulets (20061) | 13.4 |  |  | 2.6 | 16.0 | 15.6 | 15.9 | set partner |  |
| 44 | Magister's Mantle (16689) | 10.9 |  |  | 5.1 | 15.9 | 15.5 | 15.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Theramore Shoulders (271954) | 15.2 |  |  |  | 15.2 | 14.6 | 15.0 | guide |  |
| 47 | Necropile Mantle (14633) | 9.7 |  |  | 5.2 | 14.9 | 14.6 | 14.8 | set partner |  |
| 49 | Truestrike Shoulders (12927) | 3.6 |  |  |  | 3.6 | 14.8 | 0.0 | guide |  |
| 51 | Wildheart Spaulders (16718) | 9.3 |  |  | 5.1 | 14.4 | 14.1 | 14.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Grovekeeper Pauldrons (280976) | 11.3 |  |  | 1.9 | 13.2 | 12.8 | 13.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 61 | Devout Mantle (16695) | 7.4 |  |  | 5.1 | 12.4 | 12.1 | 12.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Feralheart Mantle (226785) | 8.4 |  |  | 3.3 | 11.7 | 11.5 | 11.7 | set partner |  |
| 66 | Grovekeeper Pauldrons (273894) | 9.2 |  |  | 1.9 | 11.1 | 10.8 | 11.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 72 | Feralheart Epaulets (226790) | 6.0 |  |  | 3.3 | 9.3 | 8.8 | 9.2 | set partner |  |
| 76 | Stormshroud Shoulders (15058) | 7.8 |  |  |  | 7.8 | 7.1 | 7.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 84 | Defias Enforcer's Shoulderpads (276741) | 3.9 |  |  |  | 3.9 | 3.6 | 4.0 | unvalued: set not in the sim |  |
| 87 | Feralheart Pauldrons (226798) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 93 | Grovekeeper Mantle (280993) | 2.6 |  |  |  | 2.6 | 2.5 | 2.5 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 95 | Grovekeeper Mantle (273890) | 2.2 |  |  |  | 2.2 | 2.1 | 2.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 97 | Shadowcraft Spaulders (16708) | 0.5 |  |  |  | 0.5 | 2.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 124 | Grovekeeper Spaulders (273898) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 127 | Grovekeeper Spaulders (280987) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## back (30 of 1473 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 23.7 |  |  |  | 23.7 | 30.9 | 21.3 | top, current | yes |
| 2 | Astral Veil (278539) | 20.6 |  |  |  | 20.6 | 28.3 | 17.9 | top |  |
| 3 | Arcanoweave Cloak (272411) | 17.4 |  |  |  | 17.4 | 24.5 | 15.0 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 21.2 |  |  |  | 21.2 | 20.4 | 21.2 | top |  |
| 5 | Drape of the Black March (278917) | 20.5 |  |  |  | 20.5 | 19.2 | 20.6 | top |  |
| 6 | Eskhandar's Pelt (18204) | 10.2 |  |  | 2.6 | 12.9 | 19.6 | 10.5 | top, conditional |  |
| 7 | Master's Cloak of Magic (10249, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top, guide |  |
| 8 | Adventurer's Cape of Magic (10258, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 9 | Masterwork Cape of Magic (10267, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 10 | Supreme Cape of Magic (15437, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 11 | Hide of the Wild (18510) | 13.7 |  |  |  | 13.7 | 13.3 | 13.7 | top, guide |  |
| 12 | High Councillor's Cloak of Magic (10138, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 13 | Mighty Cloak of Magic (10148, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 14 | Mercurial Cloak of Magic (10159, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 15 | Elegant Cloak of Magic (10212, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 16 | Nightshade Cloak of Magic (10224, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 17 | Eternal Cloak of Magic (14331, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 18 | Magnificent Cloak of Magic (15671, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 19 | Triumphant Cloak of Magic (15681, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 20 | Cloak of Wild Majesty (280205) | 12.8 |  |  |  | 12.8 | 12.9 | 13.1 | top |  |
| 21 | Spritecaster Cape (11623) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | top, guide |  |
| 22 | Cloak of Earth and Sky (279270) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top, guide |  |
| 23 | Amplifying Cloak (18350) | 12.8 |  |  |  | 12.8 | 12.5 | 12.8 | top, guide |  |
| 24 | Omenfur Pelt (278962) | 3.1 |  |  |  | 3.1 | 12.8 | 0.0 | top |  |
| 25 | Councillor's Cloak of Magic (10098, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 28 | Engraved Cape of Magic (10231, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 29 | Celestial Cape of Magic (14313, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 34 | Shroud of the Exile (15421) | 12.1 |  |  |  | 12.1 | 11.7 | 12.0 | guide |  |
| 35 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.4 | 11.9 | guide |  |
| 54 | Cloak of the Cosmos (18389) | 8.5 |  |  |  | 8.5 | 8.2 | 8.4 | guide |  |

## chest (49 of 1837 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 32.4 |  |  |  | 32.4 | 46.6 | 27.6 | top |  |
| 2 | Starshaper Vestments (278307) | 42.2 |  |  |  | 42.2 | 40.5 | 42.2 | top, current | yes |
| 3 | Grovekeeper Vest (281000) | 22.9 |  |  | 6.4 | 29.3 | 38.4 | 26.1 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Feralheart Vest (226776) | 34.6 |  |  | 3.3 | 37.9 | 37.3 | 37.9 | top, guide |  |
| 5 | Vest of Unshackled Beasts (278541) | 37.4 |  |  |  | 37.4 | 36.6 | 37.3 | top, conditional |  |
| 6 | Robes of Dark Summons (280057) | 22.1 |  |  |  | 22.1 | 35.1 | 17.8 | top, guide |  |
| 7 | Darlissa's Embrace (278964) | 34.7 |  |  |  | 34.7 | 34.1 | 34.8 | top |  |
| 8 | Alanna's Embrace (13314) | 30.9 |  |  |  | 30.9 | 30.3 | 30.8 | top, guide |  |
| 9 | Master's Vest of Magic (10246, suffix 990589) | 28.7 |  |  |  | 28.7 | 28.1 | 28.9 | top, guide |  |
| 10 | Master's Robe of Magic (10254, suffix 990589) | 28.7 |  |  |  | 28.7 | 28.1 | 28.9 | top |  |
| 11 | Adventurer's Tunic of Magic (10264, suffix 990589) | 28.7 |  |  |  | 28.7 | 28.1 | 28.9 | top |  |
| 12 | Eternal Chestguard of Magic (14328, suffix 990589) | 28.7 |  |  |  | 28.7 | 28.1 | 28.9 | top |  |
| 13 | Eternal Wraps of Magic (14336, suffix 990589) | 28.7 |  |  |  | 28.7 | 28.1 | 28.9 | top |  |
| 14 | Supreme Breastplate of Magic (15442, suffix 990589) | 28.7 |  |  |  | 28.7 | 28.1 | 28.9 | top |  |
| 15 | Ironfeather Breastplate (15066) | 20.2 |  |  | 8.5 | 28.7 | 28.1 | 28.6 | top, guide |  |
| 16 | High Councillor's Tunic of Magic (10135, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 17 | High Councillor's Robe of Magic (10143, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 18 | Mighty Tunic of Magic (10151, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 19 | Nightshade Tunic of Magic (10220, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 20 | Resplendent Tunic of Magic (14318, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 21 | Resplendent Robes of Magic (14326, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 22 | Elegant Robes of Magic (10215, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 23 | Elegant Tunic of Magic (10218, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 24 | Celestial Tunic of Magic (14308, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 25 | Celestial Silk Robes of Magic (14317, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 26 | Grand Breastplate of Magic (15195, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 27 | Peerless Armor of Magic (15433, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 28 | The Postmaster's Tunic (13388) | 19.0 |  |  | 6.5 | 25.5 | 24.9 | 25.4 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 34 | Robe of Everlasting Night (18385) | 25.3 |  |  |  | 25.3 | 24.6 | 25.3 | guide |  |
| 47 | Fernpulse Jerkin (15786) | 23.5 |  |  |  | 23.5 | 22.9 | 23.5 | guide |  |
| 48 | Chestplate of Tranquility (18373) | 23.2 |  |  |  | 23.2 | 22.5 | 23.1 | guide |  |
| 53 | Tunic of the Crescent Moon (22409) | 22.8 |  |  |  | 22.8 | 21.7 | 22.9 | guide |  |
| 65 | Magister's Robes (16688) | 15.4 |  |  | 5.1 | 20.5 | 19.9 | 20.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 66 | Necropile Robe (14626) | 15.0 |  |  | 5.2 | 20.2 | 19.7 | 20.1 | set partner |  |
| 78 | Feralheart Embrace (226783) | 13.2 |  |  | 3.3 | 16.6 | 16.1 | 16.5 | set partner |  |
| 80 | Grovekeeper Chestguard (280974) | 14.4 |  |  | 1.9 | 16.3 | 15.8 | 16.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 83 | Stormshroud Armor (15056) | 15.7 |  |  |  | 15.7 | 14.2 | 15.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 85 | Devout Robe (16690) | 10.5 |  |  | 5.1 | 15.6 | 15.2 | 15.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Dreadmist Robe (16700) | 8.6 |  |  | 5.1 | 13.7 | 13.5 | 13.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Feralheart Tunic (226795) | 10.2 |  |  | 3.3 | 13.5 | 12.6 | 13.5 | set partner |  |
| 92 | Tunic of the Restless (278449) | 3.1 |  |  |  | 3.1 | 12.8 | 0.0 | conditional |  |
| 96 | Wildheart Vest (16706) | 7.3 |  |  | 5.1 | 12.3 | 12.0 | 12.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Shadowcraft Tunic (16721) | 2.0 |  |  |  | 2.0 | 8.0 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 121 | Feralheart Armor (226804) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 124 | Grovekeeper Leathers (280994) | 2.8 |  |  |  | 2.8 | 2.6 | 2.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 133 | Cadaverous Armor (14637) | 0.0 |  |  | 1.0 | 1.0 | 1.0 | 1.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 166 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 171 | Grovekeeper Armor (280988) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 173 | Defias Enforcer's Chest (287020) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (43 of 957 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 15.2 |  |  |  | 15.2 | 22.3 | 12.8 | top |  |
| 2 | Bracers of the Unmade King (280208) | 22.1 |  |  |  | 22.1 | 21.7 | 22.1 | top | yes |
| 3 | Dreamsap Wristguards (278542) | 14.5 |  |  |  | 14.5 | 21.6 | 12.0 | top |  |
| 4 | Dryad's Wrist Bindings (19595) | 20.1 |  |  |  | 20.1 | 19.6 | 20.2 | top, current |  |
| 5 | Dryad's Wrist Bindings (19596) | 18.1 |  |  |  | 18.1 | 17.6 | 18.1 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 7 | Mighty Armsplints of Magic (10147, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top, guide |  |
| 8 | Master's Bracers of Magic (10248, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top, guide |  |
| 9 | Adventurer's Bracers of Magic (10256, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 10 | Eternal Bindings of Magic (14330, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 11 | Supreme Bracers of Magic (15436, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 12 | Nightwarden Bindings (278977) | 3.6 |  |  |  | 3.6 | 14.8 | 0.0 | top |  |
| 13 | Elegant Bracers of Magic (10213, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 14 | Nightshade Armguards of Magic (10223, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 15 | Resplendent Bracelets of Magic (14320, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 16 | Grand Armguards of Magic (15188, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 17 | Destructive Bindings (278948) | 4.2 |  |  |  | 4.2 | 12.9 | 2.0 | top |  |
| 18 | Councillor's Cuffs of Magic (10096, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 19 | Wanderer's Bracers of Magic (10107, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 20 | Mystical Bracers of Magic (10173, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 21 | Cinderhide Armsplints of Magic (11764, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 22 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 23 | Celestial Bindings of Magic (14311, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 24 | Peerless Bracers of Magic (15425, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 25 | Necropile Cuffs (14629) | 7.1 |  |  | 5.2 | 12.3 | 12.1 | 12.3 | top |  |
| 26 | Feralheart Wraps (226775) | 8.9 |  |  | 3.3 | 12.2 | 11.9 | 12.1 | top, guide |  |
| 27 | Sublime Wristguards (18497) | 12.1 |  |  |  | 12.1 | 11.7 | 12.0 | top, guide |  |
| 34 | Darkwater Bracers of Arcane Wrath (10800, suffix 1813) | 11.7 |  |  |  | 11.7 | 11.4 | 11.8 | guide |  |
| 36 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 11.7 |  |  |  | 11.7 | 11.4 | 11.8 | guide |  |
| 37 | Dreadmist Bracers (16703) | 6.3 |  |  | 5.1 | 11.4 | 11.2 | 11.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Runecloth Cuffs (254123) | 11.2 |  |  |  | 11.2 | 10.8 | 11.1 | guide |  |
| 39 | Magister's Bindings (16683) | 5.6 |  |  | 5.1 | 10.6 | 10.5 | 10.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Wildheart Bracers (16714) | 5.3 |  |  | 5.1 | 10.4 | 10.2 | 10.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Runic Leather Bracers (15092) | 10.3 |  |  |  | 10.3 | 10.0 | 10.3 | guide |  |
| 43 | Feralheart Bindings (226782) | 6.8 |  |  | 3.3 | 10.1 | 9.9 | 10.1 | set partner |  |
| 44 | Devout Bracers (16697) | 4.9 |  |  | 5.1 | 10.0 | 9.8 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Blackmist Armguards (12966) | 2.4 |  |  |  | 2.4 | 9.9 | 0.0 | guide |  |
| 59 | Sacred Bangle (260183) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | guide |  |
| 65 | Feralheart Bands (226788) | 1.7 |  |  | 3.3 | 5.0 | 4.9 | 4.9 | set partner |  |
| 68 | Feralheart Wristguards (226796) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 88 | Shadowcraft Bracers (16710) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Malefic Bracers (18700) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 101 | Bands of the Abyss (278435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## hands (46 of 1172 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 24.2 |  |  |  | 24.2 | 38.4 | 20.1 | top |  |
| 2 | Gloves of Distant Self (278971) | 35.9 |  |  |  | 35.9 | 34.1 | 36.0 | top, current | yes |
| 3 | Grips of Influence (278552) | 30.2 |  |  |  | 30.2 | 29.8 | 30.2 | top |  |
| 4 | Grovekeeper Grips (281003) | 22.4 |  |  | 6.4 | 28.9 | 28.2 | 28.8 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Gloves of Unbound Thought (279485) | 26.8 |  |  |  | 26.8 | 25.5 | 26.8 | top |  |
| 6 | Grovekeeper Grips (273885) | 19.5 |  |  | 6.4 | 25.9 | 25.4 | 25.9 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 7 | Grips of Tortured Worlds (278923) | 25.2 |  |  |  | 25.2 | 23.7 | 25.2 | top |  |
| 8 | Sandworm Skin Gloves (20716) | 23.8 |  |  |  | 23.8 | 23.2 | 23.8 | top |  |
| 9 | Feralheart Hands (226777) | 18.6 |  |  | 3.3 | 21.9 | 21.4 | 21.8 | top, guide |  |
| 10 | Master's Gloves of Magic (10251, suffix 990447) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top, guide |  |
| 11 | Adventurer's Gloves of Magic (10260, suffix 990447) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top |  |
| 12 | Eternal Gloves of Magic (14333, suffix 990447) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top |  |
| 13 | Supreme Gloves of Magic (15438, suffix 990447) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top, guide |  |
| 14 | Hands of Power (13253) | 21.2 |  |  |  | 21.2 | 20.6 | 21.2 | top, guide |  |
| 15 | High Councillor's Gloves of Magic (10140, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 16 | Mighty Gauntlets of Magic (10149, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 17 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 18 | Grand Gauntlets of Magic (15192, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 19 | Compound Gloves (287018) | 11.7 |  |  |  | 11.7 | 18.9 | 9.3 | top, guide |  |
| 20 | Gloves of Flourishing Grace (278407) | 18.9 |  |  |  | 18.9 | 17.8 | 18.9 | top |  |
| 21 | Grovekeeper Handguards (280965) | 16.8 |  |  | 1.9 | 18.7 | 17.7 | 18.7 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 22 | Elegant Gloves of Magic (10214, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 23 | Nightshade Gloves of Magic (10225, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 24 | Celestial Handwraps of Magic (14314, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 25 | Peerless Gloves of Magic (15429, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 26 | Earth Warder's Gloves (21318) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 31 | Slaghide Gauntlets of Arcane Wrath (13258, suffix 1820) | 17.3 |  |  |  | 17.3 | 16.8 | 17.4 | guide |  |
| 36 | Stormshroud Gloves (21278) | 10.2 |  |  |  | 10.2 | 17.0 | 7.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 37 | Dreadmist Wraps (16705) | 4.2 |  |  | 5.1 | 9.3 | 16.6 | 6.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Grovekeeper Handguards (273893) | 14.5 |  |  | 1.9 | 16.5 | 15.5 | 16.5 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 44 | Withering Grips (280064) | 15.8 |  |  |  | 15.8 | 15.3 | 15.7 | guide |  |
| 49 | Magister's Gloves (16684) | 8.6 |  |  | 5.1 | 13.7 | 13.4 | 13.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Ogreseer Fists (11665) | 12.9 |  |  |  | 12.9 | 12.6 | 12.9 | guide |  |
| 55 | Feralheart Gauntlets (226784) | 8.9 |  |  | 3.3 | 12.3 | 12.0 | 12.2 | set partner |  |
| 59 | Devout Gloves (16692) | 6.2 |  |  | 5.1 | 11.3 | 11.1 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Wildheart Gloves (16717) | 5.2 |  |  | 5.1 | 10.3 | 10.1 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Feralheart Fists (226793) | 1.9 |  |  | 3.3 | 5.2 | 5.1 | 5.1 | set partner |  |
| 86 | Godhunter Grips (278390) | 1.2 |  |  |  | 1.2 | 4.9 | 0.0 | conditional |  |
| 89 | Feralheart Grips (226802) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 92 | Grovekeeper Mitts (280997) | 2.4 |  |  |  | 2.4 | 2.3 | 2.3 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 99 | Grovekeeper Mitts (273889) | 2.0 |  |  |  | 2.0 | 1.9 | 2.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 112 | Cadaverous Gloves (14640) | 0.0 |  |  | 1.0 | 1.0 | 1.0 | 1.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 117 | Shadowcraft Gloves (16712) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 135 | Grovekeeper Gauntlets (273897) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 137 | Vaelorian's Clutches (278264) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 140 | Grovekeeper Gauntlets (280991) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## waist (41 of 967 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildkeeper's Cord (278204) | 19.3 |  |  |  | 19.3 | 30.0 | 15.7 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 27.7 |  |  |  | 27.7 | 26.4 | 27.8 | top, guide |  |
| 3 | Highlander's Cloth Girdle (20047) | 20.8 |  |  | 2.6 | 23.4 | 22.4 | 23.5 | top |  |
| 4 | Webwoven Sash (278659) | 16.4 |  |  |  | 16.4 | 23.4 | 13.9 | top, conditional |  |
| 5 | Cincture of Possession (278428) | 23.4 |  |  |  | 23.4 | 23.0 | 23.3 | top |  |
| 6 | Feralheart Sash (226772) | 19.7 |  |  | 3.3 | 23.1 | 22.0 | 23.1 | top, guide |  |
| 7 | Ban'thok Sash (11662) | 14.4 |  |  |  | 14.4 | 21.5 | 12.0 | top, guide |  |
| 8 | Belt of Restorative Gales (278272) | 19.8 |  |  |  | 19.8 | 19.2 | 19.8 | top |  |
| 9 | High Councillor's Sash of Magic (10144, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 10 | Master's Belt of Magic (10255, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top, guide |  |
| 11 | Adventurer's Belt of Magic (10259, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 12 | Eternal Cord of Magic (14337, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 13 | Supreme Sash of Magic (15434, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 14 | Defiance Waistcord (278986) | 19.5 |  |  |  | 19.5 | 18.4 | 19.5 | top |  |
| 15 | Moonsplitter Cord (278308) | 12.7 |  |  |  | 12.7 | 19.3 | 10.2 | top |  |
| 16 | Mighty Girdle of Magic (10145, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 17 | Elegant Belt of Magic (10216, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 18 | Nightshade Girdle of Magic (10221, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 19 | Resplendent Belt of Magic (14327, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 20 | Elunite Cord (272401) | 18.0 |  |  |  | 18.0 | 17.4 | 17.9 | top, guide |  |
| 21 | Bonecaster's Belt of Magic (14304, suffix 990428) | 17.8 |  |  |  | 17.8 | 17.3 | 17.8 | top |  |
| 22 | Celestial Belt of Magic (14309, suffix 990428) | 17.8 |  |  |  | 17.8 | 17.3 | 17.8 | top |  |
| 23 | Grand Belt of Magic (15191, suffix 990428) | 17.8 |  |  |  | 17.8 | 17.3 | 17.8 | top |  |
| 24 | Peerless Belt of Magic (15428, suffix 990428) | 17.8 |  |  |  | 17.8 | 17.3 | 17.8 | top |  |
| 25 | Stormpike Cloth Girdle (19094) | 17.1 |  |  |  | 17.1 | 16.6 | 17.1 | top |  |
| 26 | Councillor's Sash of Magic (10103, suffix 990433) | 16.9 |  |  |  | 16.9 | 16.5 | 17.0 | top |  |
| 28 | Mystical Belt of Magic (10180, suffix 990433) | 16.9 |  |  |  | 16.9 | 16.5 | 17.0 | top |  |
| 30 | Praetorian Girdle of Magic (15180, suffix 990433) | 16.9 |  |  |  | 16.9 | 16.5 | 17.0 | top |  |
| 31 | Jadefire Belt of Magic (15388, suffix 990433) | 16.9 |  |  |  | 16.9 | 16.5 | 17.0 | top |  |
| 32 | Girdle of Insight (18504) | 17.0 |  |  |  | 17.0 | 16.4 | 16.8 | top, guide |  |
| 33 | Dreadmist Belt (16702) | 11.8 |  |  | 5.1 | 16.9 | 16.6 | 16.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Magister's Belt (16685) | 11.4 |  |  | 5.1 | 16.4 | 16.1 | 16.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Crystallized Girdle (12606) | 14.6 |  |  |  | 14.6 | 14.1 | 14.5 | guide |  |
| 48 | Devout Belt (16696) | 7.2 |  |  | 5.1 | 12.2 | 11.9 | 12.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Feralheart Girdle (226789) | 3.7 |  |  | 3.3 | 7.0 | 12.1 | 5.3 | set partner |  |
| 54 | Feralheart Cord (226780) | 8.5 |  |  | 3.3 | 11.8 | 11.5 | 11.7 | set partner |  |
| 55 | Wildheart Belt (16716) | 6.6 |  |  | 5.1 | 11.7 | 11.4 | 11.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Elunar Belt (260182) | 11.1 |  |  |  | 11.1 | 10.8 | 11.1 | guide |  |
| 80 | Feralheart Waistguard (226797) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 95 | Cadaverous Belt (14636) | 0.0 |  |  | 1.0 | 1.0 | 1.0 | 1.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 97 | Shadowcraft Belt (16713) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (46 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Miststalker Leggings (278414) | 48.4 |  |  |  | 48.4 | 46.1 | 48.6 | top, current | yes |
| 2 | Ironfeather Leggings (252486) | 43.3 |  |  |  | 43.3 | 41.7 | 43.4 | top, guide |  |
| 3 | Wildweave Pants (278389) | 30.6 |  |  |  | 30.6 | 41.7 | 26.7 | top |  |
| 4 | Dreadspun Legwraps (278934) | 31.1 |  |  |  | 31.1 | 41.0 | 27.5 | top |  |
| 5 | Moonscribe Trousers (278520) | 30.3 |  |  |  | 30.3 | 36.9 | 27.8 | top |  |
| 6 | Cabochon-Stitched Leggings (278663) | 33.9 |  |  |  | 33.9 | 32.5 | 34.0 | top |  |
| 7 | Grovekeeper Trousers (281001) | 23.7 |  |  | 6.4 | 30.1 | 29.4 | 30.0 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | High Councillor's Pants of Magic (10141, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 9 | Mighty Leggings of Magic (10152, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top, guide |  |
| 10 | Master's Leggings of Magic (10252, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top, guide |  |
| 11 | Adventurer's Legguards of Magic (10262, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 12 | Eternal Sarong of Magic (14334, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 13 | Supreme Leggings of Magic (15440, suffix 990558) | 27.9 |  |  |  | 27.9 | 27.2 | 28.0 | top |  |
| 14 | Grovekeeper Trousers (273884) | 21.4 |  |  | 6.4 | 27.8 | 27.2 | 27.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 15 | Skyshroud Leggings (13170) | 27.6 |  |  |  | 27.6 | 26.9 | 27.6 | top, guide |  |
| 16 | Feralheart Kilt (226779) | 24.2 |  |  | 3.3 | 27.5 | 26.8 | 27.5 | top, guide |  |
| 17 | Sentinel's Silk Leggings (22752) | 27.3 |  |  |  | 27.3 | 26.5 | 27.2 | top |  |
| 18 | Elegant Leggings of Magic (10217, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top, guide |  |
| 19 | Nightshade Leggings of Magic (10227, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 20 | Grand Legguards of Magic (15194, suffix 990568) | 27.1 |  |  |  | 27.1 | 26.4 | 27.2 | top |  |
| 21 | Leggings of Arcana (12756) | 26.7 |  |  |  | 26.7 | 26.0 | 26.7 | top |  |
| 22 | Celestial Kilt of Magic (14315, suffix 990537) | 25.4 |  |  |  | 25.4 | 24.8 | 25.5 | top |  |
| 23 | Resplendent Sarong of Magic (14324, suffix 990537) | 25.4 |  |  |  | 25.4 | 24.8 | 25.5 | top |  |
| 24 | Peerless Leggings of Magic (15431, suffix 990537) | 25.4 |  |  |  | 25.4 | 24.8 | 25.5 | top |  |
| 27 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 24.5 |  |  |  | 24.5 | 23.9 | 24.6 | top |  |
| 38 | Magister's Leggings (16687) | 11.0 |  |  | 5.1 | 16.1 | 22.5 | 13.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Luminary Kilt (11823) | 22.4 |  |  |  | 22.4 | 21.7 | 22.3 | guide |  |
| 44 | The Postmaster's Trousers (13389) | 14.8 |  |  | 6.5 | 21.3 | 20.8 | 21.2 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 58 | Dreadmist Leggings (16699) | 12.9 |  |  | 5.1 | 18.0 | 17.6 | 17.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Grovekeeper Legguards (280971) | 15.2 |  |  | 1.9 | 17.1 | 16.6 | 17.0 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 66 | Ghostloom Leggings (14545) | 16.2 |  |  |  | 16.2 | 15.7 | 16.1 | guide |  |
| 69 | Stormshroud Pants (15057) | 15.7 |  |  |  | 15.7 | 14.2 | 15.9 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 71 | Necropile Leggings (14632) | 10.2 |  |  | 5.2 | 15.4 | 15.0 | 15.3 | set partner |  |
| 72 | Feralheart Pants (226787) | 11.6 |  |  | 3.3 | 14.9 | 14.5 | 14.8 | set partner |  |
| 73 | Grovekeeper Legguards (273892) | 13.0 |  |  | 1.9 | 14.9 | 14.4 | 14.8 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 74 | Devout Skirt (16694) | 9.7 |  |  | 5.1 | 14.8 | 14.5 | 14.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Wildheart Kilt (16719) | 9.5 |  |  | 5.1 | 14.5 | 14.2 | 14.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Defias Enforcer's Legguards (276746) | 2.4 |  |  |  | 2.4 | 9.9 | 0.0 | unvalued: set not in the sim |  |
| 107 | Feralheart Trousers (226791) | 2.3 |  |  | 3.3 | 5.6 | 5.5 | 5.5 | set partner |  |
| 110 | Grovekeeper Kilt (280995) | 3.3 |  |  |  | 3.3 | 3.2 | 3.2 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 111 | Feralheart Legguards (226799) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 114 | Grovekeeper Kilt (273888) | 3.0 |  |  |  | 3.0 | 2.8 | 2.8 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 124 | Cadaverous Leggings (14638) | 0.0 |  |  | 1.0 | 1.0 | 1.0 | 1.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 128 | Shadowcraft Pants (16709) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Grovekeeper Leggings (273896) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 153 | Grovekeeper Leggings (280989) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## feet (47 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 19.3 |  |  |  | 19.3 | 33.0 | 14.6 | top, current | yes |
| 2 | Grovekeeper Stompers (281002) | 17.8 |  |  | 6.4 | 24.2 | 31.2 | 21.8 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Grovekeeper Stompers (273887) | 15.5 |  |  | 6.4 | 21.9 | 28.2 | 19.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Footpads of Secret Trysts (278966) | 25.9 |  |  |  | 25.9 | 24.7 | 26.0 | top |  |
| 5 | Feralheart Galoshes (226774) | 21.7 |  |  | 3.3 | 25.0 | 24.4 | 24.9 | top, guide |  |
| 6 | Footpads of Final Judgment (278976) | 21.3 |  |  |  | 21.3 | 20.7 | 21.2 | top, conditional |  |
| 7 | Master's Boots of Magic (10247, suffix 990447) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top |  |
| 8 | Supreme Shoes of Magic (15435, suffix 990447) | 21.1 |  |  |  | 21.1 | 20.6 | 21.2 | top, guide |  |
| 9 | Waterspout Boots (18322) | 20.2 |  |  |  | 20.2 | 19.6 | 20.2 | top, guide |  |
| 10 | High Councillor's Boots of Magic (10137, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 11 | Mighty Boots of Magic (10146, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 12 | Adventurer's Boots of Magic (10257, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 13 | Eternal Boots of Magic (14329, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 14 | Grand Boots of Magic (15189, suffix 990454) | 19.4 |  |  |  | 19.4 | 19.0 | 19.5 | top |  |
| 15 | Omnicast Boots (11822) | 19.1 |  |  |  | 19.1 | 18.6 | 19.1 | top, guide |  |
| 16 | Footwraps of the Fallen Watch (278254) | 18.8 |  |  |  | 18.8 | 18.2 | 18.7 | top, conditional |  |
| 17 | Venomspew Footpads (275606) | 18.7 |  |  |  | 18.7 | 18.2 | 18.7 | top |  |
| 18 | Bileblister Boots (275612) | 18.7 |  |  |  | 18.7 | 18.2 | 18.7 | top, guide |  |
| 19 | Elegant Boots of Magic (10211, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 20 | Nightshade Boots of Magic (10222, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 21 | Celestial Slippers of Magic (14310, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 22 | Resplendent Boots of Magic (14319, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 23 | Peerless Boots of Magic (15426, suffix 990392) | 18.6 |  |  |  | 18.6 | 18.2 | 18.7 | top |  |
| 24 | Footwraps of Serenity (278455) | 18.5 |  |  |  | 18.5 | 17.4 | 18.5 | top |  |
| 25 | Dragonrider Boots (18102) | 18.2 |  |  |  | 18.2 | 17.7 | 18.1 | top |  |
| 26 | Necropile Boots (14631) | 12.9 |  |  | 5.2 | 18.1 | 17.7 | 18.1 | top |  |
| 34 | The Postmaster's Treads (13391) | 10.4 |  |  | 6.5 | 16.9 | 16.6 | 16.8 | unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 35 | Kayser's Boots of Precision (22231) | 9.1 |  |  |  | 9.1 | 16.3 | 6.6 | guide |  |
| 44 | Magister's Boots (16682) | 10.3 |  |  | 5.1 | 15.4 | 15.1 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Grovekeeper Boots (280967) | 12.9 |  |  | 1.9 | 14.8 | 14.4 | 14.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 47 | Highlander's Cloth Boots (20054) | 11.6 |  |  | 2.6 | 14.3 | 13.9 | 14.2 | set partner |  |
| 49 | Dreadmist Sandals (16704) | 9.0 |  |  | 5.1 | 14.1 | 13.8 | 14.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Grovekeeper Boots (273895) | 10.7 |  |  | 1.9 | 12.6 | 12.2 | 12.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 55 | Feralheart Sandals (226781) | 8.5 |  |  | 3.3 | 11.9 | 11.6 | 11.8 | set partner |  |
| 57 | Stormcloth Boots (10039) | 11.4 |  |  |  | 11.4 | 11.2 | 11.4 | unvalued: set not in the sim |  |
| 59 | Devout Sandals (16691) | 5.4 |  |  | 5.1 | 10.4 | 10.2 | 10.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Wildheart Boots (16715) | 5.2 |  |  | 5.1 | 10.3 | 10.1 | 10.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Stillwater Striders (278930) | 7.8 |  |  |  | 7.8 | 7.1 | 7.9 | conditional |  |
| 76 | Grovekeeper Treads (280990) | 1.9 |  |  |  | 1.9 | 7.9 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 81 | Grovekeeper Treads (273899) | 1.7 |  |  |  | 1.7 | 6.9 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 85 | Feralheart Walkers (226794) | 2.3 |  |  | 3.3 | 5.6 | 5.5 | 5.5 | set partner |  |
| 88 | Feralheart Treads (226803) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 89 | Shadowcraft Boots (16711) | 0.7 |  |  |  | 0.7 | 3.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Grovekeeper Sandals (280996) | 1.5 |  |  |  | 1.5 | 1.4 | 1.4 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 101 | Grovekeeper Sandals (273891) | 1.3 |  |  |  | 1.3 | 1.2 | 1.2 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 104 | Cadaverous Walkers (14641) | 0.0 |  |  | 1.0 | 1.0 | 1.0 | 1.0 | unvalued: Cadaverous Garb: 2 piece bonus not modelled |  |
| 144 | Defias Enforcer's Prowlers (287021) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (35 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 22.7 |  |  |  | 22.7 | 31.3 | 19.8 | top, current | yes |
| 2 | Band of the Bound Wyrm (278395) | 15.8 |  |  |  | 15.8 | 25.2 | 12.7 | top, current | yes |
| 3 | Warden's Signet of Brilliance (275982) | 23.1 |  |  |  | 23.1 | 22.0 | 23.2 | top, guide |  |
| 4 | Paradox Band (279499) | 20.7 |  |  |  | 20.7 | 20.0 | 20.8 | top |  |
| 5 | Watcher's Signet of Brilliance (275977) | 20.5 |  |  |  | 20.5 | 19.5 | 20.7 | top |  |
| 6 | Rune Band of Wizardry (22339) | 13.4 |  |  |  | 13.4 | 20.6 | 11.0 | top, guide |  |
| 7 | Channeler's Ring (272406) | 12.6 |  |  |  | 12.6 | 19.7 | 10.1 | top, guide |  |
| 8 | Songstone of Ironforge (12543) | 19.6 |  |  |  | 19.6 | 19.2 | 19.6 | top, guide |  |
| 9 | The Postmaster's Seal (13392) | 11.6 |  |  | 6.5 | 18.1 | 17.8 | 18.1 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | Ring of Violet Diamonds (278921) | 17.9 |  |  |  | 17.9 | 17.4 | 17.9 | top |  |
| 11 | Don Mauricio's Band of Domination (22433) | 17.1 |  |  |  | 17.1 | 16.2 | 17.3 | top, guide |  |
| 12 | Don Julio's Band (19325) | 10.2 |  |  |  | 10.2 | 17.0 | 7.9 | top, guide |  |
| 13 | Maiden's Circle (13001) | 16.6 |  |  |  | 16.6 | 16.1 | 16.6 | top, guide |  |
| 14 | Tracker's Signet of Brilliance (275973) | 16.3 |  |  |  | 16.3 | 15.4 | 16.4 | top |  |
| 15 | Dragonslayer's Signet (18403) | 15.8 |  |  |  | 15.8 | 14.8 | 15.8 | top |  |
| 16 | Band of Fallen Ambition (280212) | 3.8 |  |  |  | 3.8 | 15.8 | 0.0 | top |  |
| 17 | Don Rodrigo's Band (21563) | 15.6 |  |  |  | 15.6 | 14.9 | 15.7 | top |  |
| 18 | Ring of Last Light (278311) | 9.8 |  |  |  | 9.8 | 15.0 | 7.9 | top |  |
| 19 | Gloomrunner's Ring (278426) | 3.6 |  |  |  | 3.6 | 14.8 | 0.0 | top |  |
| 20 | Jereman's Bauble (275738) | 14.8 |  |  |  | 14.8 | 14.4 | 14.7 | top, guide |  |
| 21 | Band of the Damned (276073) | 14.8 |  |  |  | 14.8 | 14.4 | 14.7 | top, guide |  |
| 22 | Initiate's Signet of Brilliance (275969) | 14.6 |  |  |  | 14.6 | 13.7 | 14.7 | top |  |
| 23 | Nighthunt Signet (278547) | 13.3 |  |  |  | 13.3 | 13.0 | 13.3 | top |  |
| 24 | Astraea's Promise (278498) | 13.1 |  |  |  | 13.1 | 12.8 | 13.1 | top |  |
| 25 | Ring of Feral Hunger (279512) | 12.9 |  |  |  | 12.9 | 12.5 | 12.8 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 12.7 |  |  |  | 12.7 | 12.3 | 12.6 | top |  |
| 27 | Blood of the Martyr (17045) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 28 | Deep Rooted Ring (19109) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 29 | Lorekeeper's Ring (19522) | 11.9 |  |  |  | 11.9 | 11.6 | 12.0 | top |  |
| 30 | Ring of Demonic Guile (18314) | 4.4 |  |  |  | 4.4 | 11.7 | 1.9 | guide |  |
| 31 | Fordring's Seal (16058) | 11.3 |  |  |  | 11.3 | 11.0 | 11.3 | top |  |
| 32 | Votive Ring (278519) | 11.2 |  |  |  | 11.2 | 10.9 | 11.2 | top |  |
| 45 | Loop of Lingering Echoes (278433) | 9.5 |  |  |  | 9.5 | 8.7 | 9.5 | conditional |  |
| 50 | Runed Ring of Intellect (862, suffix 214) | 8.5 |  |  |  | 8.5 | 8.2 | 8.4 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (74 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 2.9 | 9.7 |  |  | 12.6 | 21.5 | 9.7 | top, conditional |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 19.3 |  |  | 19.3 | 19.3 | 19.3 | top, current | yes |
| 3 | Cannonball Runner (13382) | 1.2 | 13.3 |  |  | 14.5 | 18.2 | 13.3 | top, conditional | yes |
| 4 | Weakness Analyzer (272438) | 15.2 | 1.6 |  |  | 16.8 | 16.4 | 16.8 | top, current |  |
| 5 | Blackhand's Breadth (13965) | 7.8 | 7.9 |  |  | 15.7 | 15.0 | 15.8 | top, conditional |  |
| 6 | Infernal Lasso (219345) | 6.8 | 7.5 |  |  | 14.2 | 14.1 | 14.3 | top, guide |  |
| 7 | Briarwood Reed (12930) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top, guide |  |
| 8 | Left Tusk of Umbrinoth (278990) | 2.6 |  |  |  | 2.6 | 10.8 | 0.0 | top, conditional |  |
| 9 | Cleansed Vilebranch Icon (270276) | 10.7 |  |  |  | 10.7 | 10.2 | 10.8 | top, guide |  |
| 10 | Smolderweb's Eye (13213) | 2.4 |  |  |  | 2.4 | 9.9 | 0.0 | top, guide |  |
| 11 | Eye of the Beast (13968) | 7.8 | 1.7 |  |  | 9.6 | 8.9 | 9.7 | top, guide |  |
| 12 | Draconic Infused Emblem (22268) | 0.0 | 9.4 |  |  | 9.4 | 9.4 | 9.4 | top, guide |  |
| 13 | Zarla's Snack Pouch (276744) | 9.3 |  |  |  | 9.3 | 9.1 | 9.3 | top, guide |  |
| 14 | Bolt's Charged Eyeball (280032) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, conditional |  |
| 15 | Barov Peasant Caller (14023) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 16 | Cleansed Vilebranch Medallion (270275) | 1.7 |  |  |  | 1.7 | 6.9 | 0.0 | top, guide |  |
| 17 | Everlook Delivery Bot (274760) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 18 | Royal Seal of Eldre'Thalas (18470) | 5.9 |  |  |  | 5.9 | 5.8 | 5.9 | top |  |
| 19 | Serenity Field (272439) | 5.9 | -0.0 |  |  | 5.9 | 5.8 | 5.9 | top |  |
| 20 | Uther's Strength (11302) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | top |  |
| 21 | Everlook Pathcarver (274759) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 22 | Second Wind (11819) | 4.2 |  |  |  | 4.2 | 4.1 | 4.2 | top, conditional |  |
| 23 | Smokey's Lighter (13171) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top, conditional |  |
| 24 | Inverted Stopwatch (278975) | 2.1 |  |  |  | 2.1 | 2.8 | 2.7 | top |  |
| 25 | Linken's Boomerang (11905) | 0.0 | 2.3 |  |  | 2.3 | 2.3 | 2.3 | top |  |
| 26 | Scalding Flamehoof (280074) | 0.8 |  |  |  | 0.8 | 0.7 | 0.7 | top |  |
| 27 | Golden Banana (270226) | 0.0 | 0.4 |  |  | 0.4 | 0.4 | 0.4 | top, conditional |  |
| 28 | Adaptive Combat Assistant (272437) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | top |  |
| 29 | Burst of Knowledge (11832) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | guide |  |
| 34 | Ankh of Life (1713) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 36 | Thunderbrew's Boot Flask (744) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |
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
| 122 | Flamebreak Talisman (280071) | 0.0 | -0.0 |  |  | -0.0 | -0.0 | -0.0 | conditional |  |

## mainhand (54 of 910 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 102.1 | 5.4 |  |  | 107.5 | 103.9 | 107.9 | top, top two-hand, conditional |  |
| 2 | Ironbark Staff (20069) | 92.9 |  |  |  | 92.9 | 89.5 | 93.3 | top, top two-hand, guide |  |
| 3 | Bandalar's Grasp (278209) | 85.5 |  |  |  | 85.5 | 91.7 | 83.2 | top, top one-hand, current | yes |
| 4 | Parallax (278671) | 90.4 |  |  |  | 90.4 | 89.2 | 91.4 | top, top two-hand |  |
| 5 | The Tangleclaw (278668) | 89.0 |  |  |  | 89.0 | 87.0 | 89.3 | top, top one-hand, conditional |  |
| 6 | Astralthorn Dagger (278454) | 87.5 |  |  |  | 87.5 | 85.6 | 87.9 | top, top one-hand |  |
| 7 | Dream's Divide (279513) | 79.8 |  |  |  | 79.8 | 85.4 | 77.7 | top, top one-hand |  |
| 8 | Sageclaw (20070) | 82.2 |  |  |  | 82.2 | 79.8 | 82.7 | top, top one-hand, guide |  |
| 9 | Headmaster's Charge (13937) | 76.2 | 2.9 |  |  | 79.2 | 77.4 | 79.5 | top, top two-hand, guide |  |
| 10 | Hand of Edward the Odd (2243) | 78.6 |  |  |  | 78.6 | 76.6 | 78.8 | top, top one-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 73.9 |  |  |  | 73.9 | 72.3 | 74.0 | top, top two-hand, guide |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 67.2 |  |  |  | 67.2 | 73.0 | 64.9 | top, top two-hand, guide |  |
| 13 | Rod of the Ogre Magi (18534) | 72.5 |  |  |  | 72.5 | 70.1 | 72.7 | top, top two-hand, guide |  |
| 14 | Staff of Sorrow (280082) | 62.4 |  |  |  | 62.4 | 72.0 | 58.9 | top, top two-hand, guide |  |
| 15 | Stoneflower Staff (18353) | 71.5 |  |  |  | 71.5 | 69.1 | 71.7 | top, top two-hand, guide |  |
| 16 | Gallowsbough (278664) | 69.3 |  |  |  | 69.3 | 66.7 | 69.4 | top, top two-hand |  |
| 17 | Witchblade (13964) | 68.6 |  |  |  | 68.6 | 67.1 | 68.8 | top, top one-hand, guide |  |
| 18 | Hand of the Zealous (276397) | 68.3 |  |  |  | 68.3 | 66.1 | 68.5 | top, top two-hand, guide |  |
| 19 | Crackling Staff (19102) | 67.2 |  |  |  | 67.2 | 65.5 | 67.3 | top, top two-hand, guide |  |
| 20 | Mastersmith's Hammer (18048) | 59.9 |  |  |  | 59.9 | 66.0 | 57.8 | top one-hand, top, guide |  |
| 21 | Grove Subjugator's Blade (287034) | 65.3 |  |  |  | 65.3 | 63.2 | 65.6 | top, top one-hand, guide |  |
| 22 | Trindlehaven Staff (13161) | 64.0 |  |  |  | 64.0 | 62.3 | 64.0 | top, top two-hand |  |
| 23 | Clever Expeditionary's Spellblade (271928) | 63.0 |  |  |  | 63.0 | 61.4 | 63.1 | top, top one-hand, guide |  |
| 24 | Kindling Stave (11750) | 60.8 |  |  |  | 60.8 | 58.8 | 61.0 | top |  |
| 25 | Wisepaw Totem (274420) | 60.1 |  |  |  | 60.1 | 58.5 | 60.2 | top |  |
| 26 | Dancing Sliver (15854) | 59.9 |  |  |  | 59.9 | 58.4 | 60.1 | top |  |
| 28 | Energetic Rod (18321) | 58.4 |  |  |  | 58.4 | 57.0 | 58.7 | top one-hand, guide |  |
| 29 | Blade of Eternal Darkness (17780) | 52.4 | 5.4 |  |  | 57.8 | 56.6 | 58.1 | top one-hand, guide |  |
| 30 | Spire of the Stoneshaper (12532) | 57.3 |  |  |  | 57.3 | 55.8 | 57.4 | unvalued: unmodelled use |  |
| 82 | Impervious Giant (11921) | 14.2 |  |  |  | 14.2 | 20.5 | 11.9 | guide |  |
| 87 | The Unstoppable Force (19323) | 15.7 |  |  |  | 15.7 | 14.2 | 15.9 | unvalued: unmodelled chance on hit |  |
| 90 | Secare'alas, Edge of Shattering Skies (278461) | 3.1 |  |  |  | 3.1 | 12.8 | 0.0 | conditional |  |
| 97 | Bonecrusher (18420) | 7.8 |  |  |  | 7.8 | 7.1 | 7.9 | conditional |  |
| 107 | Deepscar Knucklebreaker (278555) | 3.9 |  |  |  | 3.9 | 3.6 | 4.0 | conditional |  |
| 112 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 2.6 | 2.6 | 2.6 | 2.6 | set partner |  |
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
| 1 | Ancient Cornerstone Grimoire (17067) | 20.4 | 31.5 |  |  | 51.9 | 51.4 | 51.9 | top | yes |
| 2 | Book of the Dead (13353) | 2.9 | 31.5 |  |  | 34.4 | 34.2 | 34.3 | top |  |
| 3 | Therazane's Touch (19315) | 24.5 |  |  |  | 24.5 | 23.9 | 24.6 | top, current |  |
| 4 | Obsidian Bauble (18316) | 18.3 |  |  |  | 18.3 | 17.5 | 18.3 | top, guide |  |
| 5 | Spirit of Aquementas (11904) | 17.8 |  |  |  | 17.8 | 17.3 | 17.8 | top, guide |  |
| 6 | Tome of Arcane Domination (19308) | 17.4 |  |  |  | 17.4 | 16.8 | 17.5 | top, guide |  |
| 7 | Tome of the Lost (22253) | 16.5 |  |  |  | 16.5 | 16.1 | 16.5 | top, guide |  |
| 8 | High Councillor's Scepter of Magic (15941, suffix 990400) | 16.1 |  |  |  | 16.1 | 15.7 | 16.1 | top |  |
| 9 | Master's Rod of Magic (15942, suffix 990400) | 16.1 |  |  |  | 16.1 | 15.7 | 16.1 | top |  |
| 10 | Eternal Rod of Magic (15989, suffix 990400) | 16.1 |  |  |  | 16.1 | 15.7 | 16.1 | top |  |
| 11 | Elegant Scepter of Magic (15940, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 12 | Bonecaster's Star of Magic (15986, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 13 | Astral Orb of Magic (15987, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 14 | Resplendent Orb of Magic (15988, suffix 990410) | 15.2 |  |  |  | 15.2 | 14.9 | 15.3 | top |  |
| 15 | Mystical Orb of Magic (15938, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 16 | Councillor's Scepter of Magic (15939, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 17 | Opulent Scepter of Magic (15984, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 18 | Arachnidian Branch of Magic (15985, suffix 990225) | 13.5 |  |  |  | 13.5 | 13.2 | 13.6 | top |  |
| 19 | Scepter of Interminable Focus (22329) | 10.6 |  |  |  | 10.6 | 13.5 | 9.4 | top, guide |  |
| 20 | Abjurer's Crystal of Magic (9944, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 21 | Duskwoven Branch of Magic (15936, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.4 | 12.7 | top |  |
| 22 | Glowing Black Orb (20694) | 12.0 |  |  |  | 12.0 | 11.7 | 12.0 | top |  |
| 23 | Gossamer Rod of Magic (7557, suffix 990205) | 11.8 |  |  |  | 11.8 | 11.6 | 11.9 | top |  |
| 24 | Bloodwoven Rod of Magic (15982, suffix 990205) | 11.8 |  |  |  | 11.8 | 11.6 | 11.9 | top |  |
| 25 | Gaea's Scepter of Magic (15983, suffix 990205) | 11.8 |  |  |  | 11.8 | 11.6 | 11.9 | top |  |
| 26 | Drakestone of Arcane Wrath (10796, suffix 1813) | 11.7 |  |  |  | 11.7 | 11.4 | 11.8 | top |  |
| 32 | Milli's Lexicon (18536) | 9.5 |  |  |  | 9.5 | 9.2 | 9.5 | guide |  |
| 38 | Penelope's Rose (15805) | 8.0 |  |  |  | 8.0 | 7.8 | 8.0 | guide |  |
| 46 | Testament of Hope (13315) | 5.1 |  |  |  | 5.1 | 5.0 | 5.1 | unvalued: unmodelled use |  |
| 59 | Lapidis Tankard of Tidesippe (4696) | 1.1 |  |  |  | 1.1 | 1.0 | 1.0 | guide: unmodelled use |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Wild Court (278460) | 0.0 | 7.2 |  |  | 7.2 | 7.2 | 7.2 | top, conditional | yes |
| 2 | Idol of the Moon (23197) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | top, current |  |
| 3 | Swarming Idol (272430) | 0.0 | 3.4 |  |  | 3.4 | 3.4 | 3.4 | top, guide |  |
| 4 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Enraged Idol (272428) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Primal Attraction (278969) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, conditional |  |
| 11 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 12 | Idol of the Ursine Twins (279251) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


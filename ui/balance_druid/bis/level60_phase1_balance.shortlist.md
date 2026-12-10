# Shortlist: balance

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `faa031248367df5891ae`, in 17s. Each slot keeps the top 25 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 9.3% (below 16% spell hit).

Final set: spell hit 9.9% (below 16% spell hit).

Weights per point (the six largest):

- current: Hit 9.0205, Crit 6.8061, SpellPenetration 1.4471, SpellPower 0.7849, SpellDamage 0.7849, ArcanePower 0.5045
- below 16% spell hit: Hit 9.0241, Crit 7.3456, SpellPenetration 1.5207, SpellPower 0.8143, SpellDamage 0.8143, ArcanePower 0.5307
- above 16% spell hit: Crit 7.4015, SpellPenetration 1.5764, SpellPower 0.8452, SpellDamage 0.8452, ArcanePower 0.5582, NaturePower 0.2870

## head (46 of 1248 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spellweaver's Turban (22267) | 34.9 |  |  |  | 34.9 | 35.9 | 27.9 | top, guide |  |
| 2 | Feralheart Cowl (226773) | 29.5 |  |  | 3.0 | 32.6 | 34.0 | 34.9 | top, current | yes |
| 3 | Grovekeeper Cowl (280998) | 25.7 |  |  | 8.2 | 33.9 | 34.7 | 26.2 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Starsong Circlet (278457) | 31.3 |  |  |  | 31.3 | 32.6 | 33.8 | top |  |
| 5 | Crown of the Hollow Queen (278615) | 29.4 |  |  |  | 29.4 | 30.7 | 31.8 | top |  |
| 6 | Master's Hat of Magic (10250, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top, guide |  |
| 7 | Adventurer's Bandana of Magic (10261, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 8 | Eternal Crown of Magic (14332, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 9 | Supreme Crown of Magic (15439, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 10 | High Councillor's Circlet of Magic (10139, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 11 | Mighty Helmet of Magic (10150, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 12 | Nightshade Helmet of Magic (10226, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 13 | Celestial Crown of Magic (14312, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 14 | Resplendent Circlet of Magic (14322, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 15 | Grand Crown of Magic (15193, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 16 | Crimson Felt Hat (18727) | 24.8 |  |  |  | 24.8 | 25.8 | 26.8 | top, guide |  |
| 17 | Mask of the Unforgiven (13404) | 24.8 |  |  |  | 24.8 | 25.4 | 7.4 | top, guide |  |
| 18 | Elegant Circlet of Magic (10219, suffix 990537) | 23.5 |  |  |  | 23.5 | 24.4 | 25.4 | top |  |
| 19 | Bonecaster's Crown of Magic (14307, suffix 990537) | 23.5 |  |  |  | 23.5 | 24.4 | 25.4 | top |  |
| 20 | Peerless Headband of Magic (15430, suffix 990537) | 23.5 |  |  |  | 23.5 | 24.4 | 25.4 | top |  |
| 21 | Councillor's Circlet of Magic (10097, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 22 | Wanderer's Hat of Magic (10111, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 23 | Praetorian Coif of Magic (15185, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 24 | Mystical Headwrap of Magic (10175, suffix 990298) | 22.0 |  |  |  | 22.0 | 22.8 | 23.7 | top |  |
| 26 | Arachnidian Circlet of Magic (14293, suffix 990298) | 22.0 |  |  |  | 22.0 | 22.8 | 23.7 | top |  |
| 27 | Jadefire Cap of Magic (15391, suffix 990298) | 22.0 |  |  |  | 22.0 | 22.8 | 23.7 | top |  |
| 28 | Living Crown (252561) | 21.9 |  |  |  | 21.9 | 22.8 | 23.7 | top, guide |  |
| 32 | Feralheart Headdress (226786) | 17.6 |  |  | 3.0 | 20.7 | 21.7 | 22.1 | set partner |  |
| 37 | Soothsayer's Headdress (17740) | 20.0 |  |  |  | 20.0 | 20.8 | 21.6 | guide |  |
| 38 | Helm of the New Moon (22407) | 19.9 |  |  |  | 19.9 | 20.7 | 21.4 | guide |  |
| 42 | Ragnar's Favorite Hat (270123) | 20.2 |  |  |  | 20.2 | 20.8 | 16.9 | guide |  |
| 44 | Dreadmist Mask (16698) | 14.0 |  |  | 4.7 | 18.7 | 19.3 | 19.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | The Postmaster's Band (13390) | 15.0 |  |  | 2.4 | 17.4 | 18.0 | 18.5 | set partner |  |
| 47 | Magister's Crown (16686) | 12.5 |  |  | 4.7 | 17.2 | 17.8 | 18.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Devout Crown (16693) | 8.6 |  |  | 4.7 | 13.3 | 13.7 | 14.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Grovekeeper Cover (280977) | 10.8 |  |  | 1.8 | 12.6 | 13.1 | 13.5 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 68 | Feralheart Cap (226792) | 8.6 |  |  | 3.0 | 11.6 | 12.3 | 12.4 | set partner |  |
| 71 | Wildheart Cowl (16720) | 6.5 |  |  | 4.7 | 11.2 | 11.5 | 11.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Stormrage Cover (16900) | 4.0 |  |  |  | 4.0 | 4.3 | 4.4 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Feralheart Faceguard (226801) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 92 | Grovekeeper Antlers (280992) | 2.5 |  |  |  | 2.5 | 2.6 | 2.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 110 | Shadowcraft Cap (16707) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 118 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 126 | Grovekeeper Headdress (280986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 129 | Defias Enforcer's Mask (287019) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (34 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 26.3 |  |  |  | 26.3 | 27.2 | 22.5 | top | yes |
| 2 | Orb of the Darkmoon (19426) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top, current |  |
| 3 | Nacreous Shell Necklace (22403) | 17.1 |  |  |  | 17.1 | 17.5 | 8.7 | top, guide |  |
| 4 | Onyxia Tooth Pendant (18404) | 15.8 |  |  |  | 15.8 | 16.4 | 7.4 | top |  |
| 5 | Shockseed Amulet (278546) | 12.4 |  |  |  | 12.4 | 13.3 | 13.5 | top |  |
| 6 | Whisperchain Amulet (278453) | 12.3 |  |  |  | 12.3 | 13.0 | 13.3 | top |  |
| 7 | Star of Mystaria (12103) | 12.6 |  |  |  | 12.6 | 12.7 | 1.0 | top, guide |  |
| 8 | Beads of Ogre Mojo (22149) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 9 | Emberfury Talisman (12929) | 11.5 |  |  |  | 11.5 | 12.2 | 12.5 | top, guide |  |
| 10 | Lady Maye's Pendant (14558) | 11.1 |  |  |  | 11.1 | 11.6 | 12.0 | top, guide |  |
| 11 | Horn of Ve'han (275736) | 11.7 |  |  |  | 11.7 | 11.7 | 0.0 | top |  |
| 12 | Illegible Dogtags (274384) | 10.7 |  |  |  | 10.7 | 11.1 | 11.6 | top |  |
| 13 | Archlight Talisman (15856) | 10.7 |  |  |  | 10.7 | 11.2 | 11.5 | top |  |
| 14 | Demon Worshipper's Necklace (287035) | 10.3 |  |  |  | 10.3 | 10.8 | 11.1 | top |  |
| 15 | Museum Keeper's Chain (281636) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 16 | Frost's Whisper Pendant (281281) | 9.4 |  |  |  | 9.4 | 9.8 | 10.1 | top |  |
| 17 | Tempest Talisman (18317) | 9.2 |  |  |  | 9.2 | 9.8 | 9.9 | top |  |
| 18 | Eskhandar's Collar (18205) | 6.8 |  |  | 2.3 | 9.1 | 9.6 | 9.7 | top |  |
| 19 | Animated Chain Necklace (18723) | 8.6 |  |  |  | 8.6 | 9.0 | 9.3 | top |  |
| 20 | Beads of Ogre Might (22150) | 9.0 |  |  |  | 9.0 | 9.0 | 0.0 | top |  |
| 21 | Pendant of Celerity (22340) | 9.0 |  |  |  | 9.0 | 9.0 | 0.0 | top |  |
| 22 | Sentimental Locket (276740) | 9.0 |  |  |  | 9.0 | 9.0 | 0.0 | top |  |
| 23 | Skywarden Pendant (278298) | 9.0 |  |  |  | 9.0 | 9.0 | 0.0 | top |  |
| 24 | Everstaring Abomination Eye (284097) | 9.0 |  |  |  | 9.0 | 9.0 | 0.0 | top |  |
| 25 | Braided Seer Stones (282019) | 7.9 |  |  |  | 7.9 | 8.1 | 8.5 | top |  |
| 26 | Feardred's Cleansed Amulet (259892) | 7.1 |  |  |  | 7.1 | 7.3 | 7.6 | top |  |
| 27 | Jeweled Amulet of Cainwyn (1443) | 7.0 |  |  |  | 7.0 | 7.4 | 7.6 | top |  |
| 28 | High Order Pendant (281286) | 6.9 |  |  |  | 6.9 | 7.2 | 7.5 | top |  |
| 29 | Mark of Fordring (15411) | 6.8 |  |  |  | 6.8 | 7.3 | 7.4 | top |  |
| 30 | Seed of Unreason (278271) | 6.8 |  |  |  | 6.8 | 7.3 | 7.4 | top |  |
| 31 | Riptide Pendant (278933) | 6.8 |  |  |  | 6.8 | 7.3 | 7.4 | top |  |
| 32 | Elder Magus Pendant (18397) | 6.8 |  |  |  | 6.8 | 7.1 | 7.3 | top |  |
| 70 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Lady Alizabeth's Pendant (13002) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## shoulder (43 of 1108 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 32.1 |  |  |  | 32.1 | 33.1 | 24.9 | top |  |
| 2 | Grovekeeper Shoulderpads (280999) | 20.4 |  |  | 8.2 | 28.6 | 29.6 | 30.3 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Feralheart Spaulders (226778) | 25.5 |  |  | 3.0 | 28.5 | 29.2 | 20.8 | top, current | yes |
| 4 | Dreamless Sky Epaulets (278441) | 27.0 |  |  |  | 27.0 | 27.8 | 19.4 | top |  |
| 5 | Mantle of the Timbermaw (19050) | 21.8 |  |  |  | 21.8 | 23.0 | 23.6 | top, guide |  |
| 6 | Ironfeather Shoulders (15067) | 14.4 |  |  | 7.8 | 22.2 | 22.8 | 23.3 | top, guide |  |
| 7 | Master's Mantle of Magic (10253, suffix 990447) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top |  |
| 8 | Adventurer's Shoulders of Magic (10263, suffix 990447) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top |  |
| 9 | Eternal Spaulders of Magic (14335, suffix 990447) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top |  |
| 10 | Supreme Shoulders of Magic (15441, suffix 990447) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top |  |
| 11 | Argent Shoulders (19059) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top, guide |  |
| 12 | Grovekeeper Shoulderpads (273886) | 19.5 |  |  |  | 19.5 | 20.4 | 21.1 | top, guide |  |
| 13 | High Councillor's Mantle of Magic (10142, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 14 | Mighty Spaulders of Magic (10153, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 15 | Elegant Mantle of Magic (10210, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 16 | Nightshade Spaulders of Magic (10228, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 17 | Resplendent Epaulets of Magic (14325, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 18 | Burial Shawl (18681) | 17.8 |  |  |  | 17.8 | 18.5 | 19.2 | top, guide |  |
| 19 | Celestial Pauldrons of Magic (14316, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 20 | Peerless Shoulders of Magic (15432, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 21 | Grand Shoulders of Magic (15693, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 22 | Councillor's Shoulders of Magic (10100, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 24 | Mystical Mantle of Magic (10172, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 25 | Swashbuckler's Shoulderpads of Magic (10189, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 26 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 31 | Dreadmist Mantle (16701) | 10.6 |  |  | 4.7 | 15.3 | 15.7 | 16.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Halycon's Muzzle (13961) | 14.2 |  |  |  | 14.2 | 14.8 | 15.4 | guide |  |
| 39 | Highlander's Epaulets (20061) | 11.6 |  |  | 2.3 | 13.9 | 14.4 | 14.8 | set partner |  |
| 40 | Magister's Mantle (16689) | 9.1 |  |  | 4.7 | 13.8 | 14.3 | 14.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Theramore Shoulders (271954) | 12.9 |  |  |  | 12.9 | 13.5 | 13.9 | guide |  |
| 47 | Truestrike Shoulders (12927) | 13.5 |  |  |  | 13.5 | 13.5 | 0.0 | guide |  |
| 52 | Wildheart Spaulders (16718) | 7.8 |  |  | 4.7 | 12.5 | 12.9 | 13.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Grovekeeper Pauldrons (280976) | 8.7 |  |  | 1.8 | 10.5 | 10.9 | 11.2 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 58 | Devout Mantle (16695) | 5.9 |  |  | 4.7 | 10.6 | 10.9 | 11.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Feralheart Mantle (226785) | 7.2 |  |  | 3.0 | 10.2 | 10.5 | 10.8 | set partner |  |
| 71 | Feralheart Epaulets (226790) | 4.8 |  |  | 3.0 | 7.8 | 8.2 | 8.3 | set partner |  |
| 74 | Stormshroud Shoulders (15058) | 6.8 |  |  |  | 6.8 | 7.3 | 7.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 80 | Defias Enforcer's Shoulderpads (276741) | 3.4 |  |  |  | 3.4 | 3.7 | 3.7 | unvalued: set not in the sim |  |
| 81 | Feralheart Pauldrons (226798) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 89 | Grovekeeper Mantle (280993) | 1.7 |  |  |  | 1.7 | 1.8 | 1.8 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 90 | Shadowcraft Spaulders (16708) | 1.8 |  |  |  | 1.8 | 1.8 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 118 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 123 | Grovekeeper Spaulders (280987) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## back (32 of 1471 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 25.3 |  |  |  | 25.3 | 26.0 | 16.6 | top, current | yes |
| 2 | Arcanoweave Cloak (272411) | 22.6 |  |  |  | 22.6 | 23.2 | 14.6 | top, guide |  |
| 3 | Decayer's Drape (278270) | 19.2 |  |  |  | 19.2 | 19.7 | 11.0 | top |  |
| 4 | Sapphiron Drape (17078) | 17.4 |  |  |  | 17.4 | 18.2 | 18.8 | top |  |
| 5 | Eskhandar's Pelt (18204) | 15.8 |  |  | 2.3 | 18.1 | 18.7 | 9.7 | top |  |
| 6 | Master's Cloak of Magic (10249, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top, guide |  |
| 7 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 8 | Masterwork Cape of Magic (10267, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 9 | Supreme Cape of Magic (15437, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 10 | High Councillor's Cloak of Magic (10138, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 11 | Mighty Cloak of Magic (10148, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 12 | Mercurial Cloak of Magic (10159, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 13 | Elegant Cloak of Magic (10212, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 14 | Nightshade Cloak of Magic (10224, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 15 | Eternal Cloak of Magic (14331, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 16 | Magnificent Cloak of Magic (15671, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 17 | Triumphant Cloak of Magic (15681, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 18 | Hide of the Wild (18510) | 12.3 |  |  |  | 12.3 | 12.8 | 13.2 | top, guide |  |
| 19 | Councillor's Cloak of Magic (10098, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 21 | Ornate Cloak of Magic (10120, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 22 | Engraved Cape of Magic (10231, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 23 | Celestial Cape of Magic (14313, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 25 | Grand Cloak of Magic (15190, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 26 | Peerless Cloak of Magic (15427, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 27 | Impenetrable Cloak of Magic (15661, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 28 | Amplifying Cloak (18350) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top, guide |  |
| 29 | Cloak of Earth and Sky (279270) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top, guide |  |
| 30 | Spritecaster Cape (11623) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top, guide |  |
| 39 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 10.6 |  |  |  | 10.6 | 11.1 | 11.7 | guide |  |
| 40 | Shroud of the Exile (15421) | 10.7 |  |  |  | 10.7 | 11.2 | 11.5 | guide |  |
| 50 | Cloak of the Cosmos (18389) | 7.3 |  |  |  | 7.3 | 7.6 | 7.9 | guide |  |
| 138 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (46 of 1835 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Vest (226776) | 31.4 |  |  | 3.0 | 34.4 | 35.8 | 37.0 | top, current | yes |
| 2 | Grovekeeper Vest (281000) | 27.2 |  |  | 8.2 | 35.4 | 36.0 | 25.8 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Robes of Dark Summons (280057) | 32.7 |  |  |  | 32.7 | 33.3 | 17.7 | top, guide |  |
| 4 | Alanna's Embrace (13314) | 27.9 |  |  |  | 27.9 | 29.1 | 30.1 | top, guide |  |
| 5 | Master's Vest of Magic (10246, suffix 990589) | 26.7 |  |  |  | 26.7 | 27.7 | 28.7 | top, guide |  |
| 6 | Master's Robe of Magic (10254, suffix 990589) | 26.7 |  |  |  | 26.7 | 27.7 | 28.7 | top |  |
| 7 | Adventurer's Tunic of Magic (10264, suffix 990589) | 26.7 |  |  |  | 26.7 | 27.7 | 28.7 | top |  |
| 8 | Eternal Chestguard of Magic (14328, suffix 990589) | 26.7 |  |  |  | 26.7 | 27.7 | 28.7 | top |  |
| 9 | Eternal Wraps of Magic (14336, suffix 990589) | 26.7 |  |  |  | 26.7 | 27.7 | 28.7 | top |  |
| 10 | Supreme Breastplate of Magic (15442, suffix 990589) | 26.7 |  |  |  | 26.7 | 27.7 | 28.7 | top |  |
| 11 | High Councillor's Tunic of Magic (10135, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 12 | High Councillor's Robe of Magic (10143, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 13 | Mighty Tunic of Magic (10151, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 14 | Nightshade Tunic of Magic (10220, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 15 | Resplendent Tunic of Magic (14318, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 16 | Resplendent Robes of Magic (14326, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 17 | Robe of Withered Boughs (278236) | 25.7 |  |  |  | 25.7 | 26.8 | 27.7 | top |  |
| 18 | Ironfeather Breastplate (15066) | 18.0 |  |  | 7.8 | 25.9 | 26.6 | 27.3 | top, guide |  |
| 19 | Scarletfang Vest (278935) | 26.7 |  |  |  | 26.7 | 27.2 | 9.5 | top |  |
| 20 | Elegant Robes of Magic (10215, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 21 | Elegant Tunic of Magic (10218, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 22 | Celestial Tunic of Magic (14308, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 23 | Celestial Silk Robes of Magic (14317, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 24 | Grand Breastplate of Magic (15195, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 25 | Peerless Armor of Magic (15433, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 26 | Starshaper Vestments (278307) | 24.9 |  |  |  | 24.9 | 26.3 | 27.0 | top |  |
| 27 | Vest of Unshackled Beasts (278541) | 24.6 |  |  |  | 24.6 | 25.7 | 26.6 | top |  |
| 33 | Robe of Everlasting Night (18385) | 22.9 |  |  |  | 22.9 | 23.8 | 24.6 | guide |  |
| 46 | Fernpulse Jerkin (15786) | 21.4 |  |  |  | 21.4 | 22.3 | 23.1 | guide |  |
| 50 | Chestplate of Tranquility (18373) | 20.6 |  |  |  | 20.6 | 21.5 | 22.3 | guide |  |
| 57 | Tunic of the Crescent Moon (22409) | 20.1 |  |  |  | 20.1 | 21.2 | 21.8 | guide |  |
| 61 | The Postmaster's Tunic (13388) | 16.7 |  |  | 2.4 | 19.1 | 19.8 | 20.4 | set partner |  |
| 64 | Magister's Robes (16688) | 13.0 |  |  | 4.7 | 17.7 | 18.4 | 18.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Feralheart Embrace (226783) | 11.5 |  |  | 3.0 | 14.5 | 15.0 | 15.4 | set partner |  |
| 80 | Stormshroud Armor (15056) | 13.6 |  |  |  | 13.6 | 14.7 | 14.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 81 | Grovekeeper Chestguard (280974) | 12.0 |  |  | 1.8 | 13.8 | 14.3 | 14.7 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 82 | Devout Robe (16690) | 8.6 |  |  | 4.7 | 13.3 | 13.7 | 14.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Dreadmist Robe (16700) | 7.1 |  |  | 4.7 | 11.8 | 12.2 | 12.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Feralheart Tunic (226795) | 8.4 |  |  | 3.0 | 11.4 | 12.0 | 12.1 | set partner |  |
| 95 | Wildheart Vest (16706) | 5.7 |  |  | 4.7 | 10.4 | 10.7 | 10.9 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 110 | Shadowcraft Tunic (16721) | 7.2 |  |  |  | 7.2 | 7.2 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Feralheart Armor (226804) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 122 | Grovekeeper Leathers (280994) | 1.8 |  |  |  | 1.8 | 1.9 | 2.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 163 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 168 | Grovekeeper Armor (280988) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 171 | Defias Enforcer's Chest (287020) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (43 of 953 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dreamsap Wristguards (278542) | 19.7 |  |  |  | 19.7 | 20.2 | 11.5 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19595) | 18.3 |  |  |  | 18.3 | 19.0 | 19.7 | top |  |
| 3 | Dryad's Wrist Bindings (19596) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 4 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 5 | Mighty Armsplints of Magic (10147, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top, guide |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top, guide |  |
| 7 | Adventurer's Bracers of Magic (10256, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 8 | Eternal Bindings of Magic (14330, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 9 | Supreme Bracers of Magic (15436, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 10 | Moonwake Bands (278210) | 13.1 |  |  |  | 13.1 | 13.6 | 14.1 | top |  |
| 11 | Elegant Bracers of Magic (10213, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 12 | Nightshade Armguards of Magic (10223, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 13 | Resplendent Bracelets of Magic (14320, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 14 | Grand Armguards of Magic (15188, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 15 | Councillor's Cuffs of Magic (10096, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 16 | Wanderer's Bracers of Magic (10107, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 17 | Mystical Bracers of Magic (10173, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 18 | Cinderhide Armsplints of Magic (11764, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 19 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 20 | Celestial Bindings of Magic (14311, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 21 | Peerless Bracers of Magic (15425, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 22 | Duskwoven Bracers of Magic (10059, suffix 990205) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 24 | Arachnidian Bracelets of Magic (14291, suffix 990205) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 25 | Praetorian Wristbands of Magic (15182, suffix 990205) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 26 | Jadefire Bracelets of Magic (15387, suffix 990205) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 27 | Shackles of Lost Sisters (278505) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 28 | Darkwater Bracers of Arcane Wrath (10800, suffix 1813) | 10.6 |  |  |  | 10.6 | 11.1 | 11.7 | guide |  |
| 30 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 10.6 |  |  |  | 10.6 | 11.1 | 11.7 | guide |  |
| 31 | Sublime Wristguards (18497) | 10.7 |  |  |  | 10.7 | 11.2 | 11.5 | guide |  |
| 32 | Feralheart Wraps (226775) | 7.7 |  |  | 3.0 | 10.7 | 11.0 | 11.3 | guide |  |
| 34 | Runecloth Cuffs (254123) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | guide |  |
| 35 | Dreadmist Bracers (16703) | 5.3 |  |  | 4.7 | 10.1 | 10.3 | 10.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Runic Leather Bracers (15092) | 9.1 |  |  |  | 9.1 | 9.5 | 9.9 | guide |  |
| 38 | Magister's Bindings (16683) | 4.6 |  |  | 4.7 | 9.3 | 9.5 | 9.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Wildheart Bracers (16714) | 4.3 |  |  | 4.7 | 9.0 | 9.2 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Feralheart Bindings (226782) | 5.9 |  |  | 3.0 | 8.9 | 9.1 | 9.4 | set partner |  |
| 42 | Devout Bracers (16697) | 4.2 |  |  | 4.7 | 8.9 | 9.1 | 9.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Blackmist Armguards (12966) | 9.0 |  |  |  | 9.0 | 9.0 | 0.0 | guide |  |
| 55 | Sacred Bangle (260183) | 6.3 |  |  |  | 6.3 | 6.5 | 6.8 | guide |  |
| 61 | Feralheart Bands (226788) | 1.2 |  |  | 3.0 | 4.2 | 4.3 | 4.3 | set partner |  |
| 64 | Feralheart Wristguards (226796) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 84 | Shadowcraft Bracers (16710) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Malefic Bracers (18700) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## hands (42 of 1167 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Grips (281003) | 19.3 |  |  | 8.2 | 27.5 | 28.3 | 29.1 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 2 | Sandworm Skin Gloves (20716) | 21.8 |  |  |  | 21.8 | 22.7 | 23.5 | top |  |
| 3 | Master's Gloves of Magic (10251, suffix 990447) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top, guide |  |
| 4 | Adventurer's Gloves of Magic (10260, suffix 990447) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top |  |
| 5 | Eternal Gloves of Magic (14333, suffix 990447) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top |  |
| 6 | Supreme Gloves of Magic (15438, suffix 990447) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top, guide |  |
| 7 | Feralheart Hands (226777) | 16.6 |  |  | 3.0 | 19.6 | 20.3 | 20.9 | top, current | yes |
| 8 | Hands of Power (13253) | 19.2 |  |  |  | 19.2 | 20.0 | 20.7 | top, guide |  |
| 9 | High Councillor's Gloves of Magic (10140, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 10 | Mighty Gauntlets of Magic (10149, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 11 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 12 | Grand Gauntlets of Magic (15192, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 13 | Grovekeeper Grips (273885) | 17.5 |  |  |  | 17.5 | 18.2 | 18.9 | top, guide |  |
| 14 | Elegant Gloves of Magic (10214, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 15 | Nightshade Gloves of Magic (10225, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 16 | Celestial Handwraps of Magic (14314, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 17 | Peerless Gloves of Magic (15429, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 18 | Earth Warder's Gloves (21318) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 19 | Compound Gloves (287018) | 17.7 |  |  |  | 17.7 | 18.0 | 9.3 | top, guide |  |
| 20 | Councillor's Gloves of Magic (10099, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 21 | Wanderer's Gloves of Magic (10110, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 22 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 23 | Gloves of Unbound Thought (279485) | 16.2 |  |  |  | 16.2 | 17.0 | 17.5 | top |  |
| 24 | Hands of the Ancestors (278947) | 16.2 |  |  |  | 16.2 | 16.9 | 17.5 | top |  |
| 25 | Slaghide Gauntlets of Arcane Wrath (13258, suffix 1820) | 15.6 |  |  |  | 15.6 | 16.5 | 17.3 | top, guide |  |
| 29 | Jadefire Gloves of Magic (15393, suffix 990433) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top |  |
| 30 | Gloves of Flourishing Grace (278407) | 15.5 |  |  |  | 15.5 | 16.5 | 16.8 | top |  |
| 31 | Devilsaur Gauntlets (15063) | 6.8 |  |  | 9.0 | 15.8 | 16.4 | 16.4 | top |  |
| 32 | Stormshroud Gloves (21278) | 15.8 |  |  |  | 15.8 | 16.4 | 7.4 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 38 | Grovekeeper Handguards (280965) | 12.8 |  |  | 1.8 | 14.6 | 15.4 | 15.6 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 39 | Withering Grips (280064) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | guide |  |
| 42 | Dreadmist Wraps (16705) | 10.2 |  |  | 4.7 | 14.9 | 15.0 | 6.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Magister's Gloves (16684) | 7.3 |  |  | 4.7 | 12.0 | 12.3 | 12.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Ogreseer Fists (11665) | 11.5 |  |  |  | 11.5 | 12.0 | 12.4 | guide |  |
| 54 | Feralheart Gauntlets (226784) | 7.7 |  |  | 3.0 | 10.7 | 11.0 | 11.3 | set partner |  |
| 58 | Devout Gloves (16692) | 5.2 |  |  | 4.7 | 9.9 | 10.2 | 10.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Wildheart Gloves (16717) | 4.3 |  |  | 4.7 | 9.0 | 9.2 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Feralheart Fists (226793) | 1.3 |  |  | 3.0 | 4.3 | 4.4 | 4.4 | set partner |  |
| 84 | Feralheart Grips (226802) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 91 | Grovekeeper Mitts (280997) | 1.5 |  |  |  | 1.5 | 1.7 | 1.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 112 | Shadowcraft Gloves (16712) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Grovekeeper Gauntlets (280991) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## waist (38 of 965 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of the Archmage (18405) | 24.6 |  |  |  | 24.6 | 25.8 | 26.6 | top, guide |  |
| 2 | Highlander's Cloth Girdle (20047) | 18.6 |  |  | 2.3 | 20.9 | 21.9 | 22.4 | top |  |
| 3 | Feralheart Sash (226772) | 17.2 |  |  | 3.0 | 20.3 | 21.3 | 21.7 | top, current | yes |
| 4 | Ban'thok Sash (11662) | 19.7 |  |  |  | 19.7 | 20.2 | 11.5 | top, guide |  |
| 5 | Webwoven Sash (278659) | 19.2 |  |  |  | 19.2 | 19.6 | 11.0 | top |  |
| 6 | High Councillor's Sash of Magic (10144, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 7 | Master's Belt of Magic (10255, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top, guide |  |
| 8 | Adventurer's Belt of Magic (10259, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 9 | Eternal Cord of Magic (14337, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 10 | Supreme Sash of Magic (15434, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 11 | Mighty Girdle of Magic (10145, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 12 | Elegant Belt of Magic (10216, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 13 | Nightshade Girdle of Magic (10221, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 14 | Resplendent Belt of Magic (14327, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 15 | Belt of Restorative Gales (278272) | 16.7 |  |  |  | 16.7 | 17.4 | 18.0 | top |  |
| 16 | Bonecaster's Belt of Magic (14304, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 17 | Celestial Belt of Magic (14309, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 18 | Grand Belt of Magic (15191, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 19 | Peerless Belt of Magic (15428, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 20 | Councillor's Sash of Magic (10103, suffix 990433) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top |  |
| 21 | Wanderer's Belt of Magic (10109, suffix 990433) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top |  |
| 22 | Mystical Belt of Magic (10180, suffix 990433) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top |  |
| 23 | Swashbuckler's Belt of Magic (10190, suffix 990433) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top |  |
| 24 | Praetorian Girdle of Magic (15180, suffix 990433) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top |  |
| 25 | Jadefire Belt of Magic (15388, suffix 990433) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top |  |
| 26 | Elunite Cord (272401) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top, guide |  |
| 27 | Moonsplitter Cord (278308) | 15.5 |  |  |  | 15.5 | 16.5 | 16.9 | top |  |
| 31 | Girdle of Insight (18504) | 14.7 |  |  |  | 14.7 | 15.4 | 15.9 | guide |  |
| 32 | Dreadmist Belt (16702) | 10.3 |  |  | 4.7 | 15.0 | 15.5 | 15.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Magister's Belt (16685) | 9.7 |  |  | 4.7 | 14.4 | 14.8 | 15.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Crystallized Girdle (12606) | 12.7 |  |  |  | 12.7 | 13.2 | 13.7 | guide |  |
| 50 | Elunar Belt (260182) | 10.2 |  |  |  | 10.2 | 10.6 | 11.0 | guide |  |
| 52 | Devout Belt (16696) | 5.7 |  |  | 4.7 | 10.4 | 10.7 | 10.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Feralheart Girdle (226789) | 7.7 |  |  | 3.0 | 10.7 | 10.9 | 4.6 | set partner |  |
| 54 | Feralheart Cord (226780) | 7.2 |  |  | 3.0 | 10.2 | 10.5 | 10.8 | set partner |  |
| 55 | Wildheart Belt (16716) | 5.3 |  |  | 4.7 | 10.0 | 10.3 | 10.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Feralheart Waistguard (226797) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 94 | Shadowcraft Belt (16713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (43 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironfeather Leggings (252486) | 39.0 |  |  |  | 39.0 | 40.8 | 42.1 | top, current | yes |
| 2 | Miststalker Leggings (278414) | 38.4 |  |  |  | 38.4 | 40.3 | 41.5 | top |  |
| 3 | Wildweave Pants (278389) | 32.4 |  |  |  | 32.4 | 33.4 | 25.2 | top |  |
| 4 | Grovekeeper Trousers (281001) | 19.9 |  |  | 8.2 | 28.1 | 28.9 | 29.6 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | High Councillor's Pants of Magic (10141, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 6 | Mighty Leggings of Magic (10152, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top, guide |  |
| 7 | Master's Leggings of Magic (10252, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top, guide |  |
| 8 | Adventurer's Legguards of Magic (10262, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 9 | Eternal Sarong of Magic (14334, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 10 | Supreme Leggings of Magic (15440, suffix 990558) | 25.9 |  |  |  | 25.9 | 26.9 | 27.9 | top |  |
| 11 | Elegant Leggings of Magic (10217, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top, guide |  |
| 12 | Nightshade Leggings of Magic (10227, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 13 | Grand Legguards of Magic (15194, suffix 990568) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top |  |
| 14 | Skyshroud Leggings (13170) | 25.1 |  |  |  | 25.1 | 26.1 | 27.0 | top, guide |  |
| 15 | Feralheart Kilt (226779) | 21.7 |  |  | 3.0 | 24.7 | 25.6 | 26.4 | top, guide |  |
| 16 | Sentinel's Silk Leggings (22752) | 24.4 |  |  |  | 24.4 | 25.4 | 26.3 | top |  |
| 17 | Moonscribe Trousers (278520) | 24.4 |  |  |  | 24.4 | 25.5 | 26.3 | top |  |
| 18 | Leggings of Arcana (12756) | 23.8 |  |  |  | 23.8 | 24.7 | 25.6 | top |  |
| 19 | Celestial Kilt of Magic (14315, suffix 990537) | 23.5 |  |  |  | 23.5 | 24.4 | 25.4 | top |  |
| 20 | Resplendent Sarong of Magic (14324, suffix 990537) | 23.5 |  |  |  | 23.5 | 24.4 | 25.4 | top |  |
| 21 | Peerless Leggings of Magic (15431, suffix 990537) | 23.5 |  |  |  | 23.5 | 24.4 | 25.4 | top |  |
| 22 | Dreadspun Legwraps (278934) | 23.3 |  |  |  | 23.3 | 24.4 | 25.2 | top |  |
| 23 | Councillor's Pants of Magic (10101, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 24 | Wanderer's Leggings of Magic (10112, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 25 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 38 | Luminary Kilt (11823) | 19.9 |  |  |  | 19.9 | 20.7 | 21.4 | guide |  |
| 43 | Magister's Leggings (16687) | 15.6 |  |  | 4.7 | 20.3 | 20.6 | 12.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Grovekeeper Trousers (273884) | 18.9 |  |  |  | 18.9 | 19.7 | 20.4 | guide |  |
| 55 | Dreadmist Leggings (16699) | 11.2 |  |  | 4.7 | 15.9 | 16.4 | 16.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Devilsaur Leggings (15062) | 6.8 |  |  | 9.0 | 15.8 | 16.4 | 16.4 | set partner |  |
| 58 | The Postmaster's Trousers (13389) | 12.8 |  |  | 2.4 | 15.1 | 15.7 | 16.2 | set partner |  |
| 65 | Ghostloom Leggings (14545) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | guide |  |
| 66 | Stormshroud Pants (15057) | 13.6 |  |  |  | 13.6 | 14.7 | 14.8 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 67 | Grovekeeper Legguards (280971) | 12.0 |  |  | 1.8 | 13.8 | 14.3 | 14.7 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 70 | Feralheart Pants (226787) | 9.9 |  |  | 3.0 | 12.9 | 13.4 | 13.7 | set partner |  |
| 73 | Devout Skirt (16694) | 8.2 |  |  | 4.7 | 12.9 | 13.3 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Wildheart Kilt (16719) | 8.1 |  |  | 4.7 | 12.8 | 13.2 | 13.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 93 | Defias Enforcer's Legguards (276746) | 9.0 |  |  |  | 9.0 | 9.0 | 0.0 | unvalued: set not in the sim |  |
| 106 | Feralheart Trousers (226791) | 1.6 |  |  | 3.0 | 4.6 | 4.7 | 4.7 | set partner |  |
| 107 | Feralheart Legguards (226799) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 111 | Grovekeeper Kilt (280995) | 2.2 |  |  |  | 2.2 | 2.3 | 2.4 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 126 | Shadowcraft Pants (16709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 152 | Grovekeeper Leggings (280989) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## feet (43 of 1109 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Stompers (281002) | 21.7 |  |  | 8.2 | 29.9 | 30.4 | 21.9 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 2 | Feralheart Galoshes (226774) | 19.3 |  |  | 3.0 | 22.3 | 23.1 | 23.9 | top, current | yes |
| 3 | Master's Boots of Magic (10247, suffix 990447) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top |  |
| 4 | Supreme Shoes of Magic (15435, suffix 990447) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top, guide |  |
| 5 | Grovekeeper Stompers (273887) | 19.9 |  |  |  | 19.9 | 20.4 | 12.7 | top, guide |  |
| 6 | Waterspout Boots (18322) | 18.3 |  |  |  | 18.3 | 19.0 | 19.7 | top, guide |  |
| 7 | High Councillor's Boots of Magic (10137, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 8 | Mighty Boots of Magic (10146, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 9 | Adventurer's Boots of Magic (10257, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 10 | Eternal Boots of Magic (14329, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 11 | Grand Boots of Magic (15189, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.4 | top |  |
| 12 | Elegant Boots of Magic (10211, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 13 | Nightshade Boots of Magic (10222, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 14 | Celestial Slippers of Magic (14310, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 15 | Resplendent Boots of Magic (14319, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 16 | Peerless Boots of Magic (15426, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 17 | Venomspew Footpads (275606) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 18 | Bileblister Boots (275612) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top, guide |  |
| 19 | Omnicast Boots (11822) | 17.2 |  |  |  | 17.2 | 17.9 | 18.6 | top, guide |  |
| 20 | Summitrider Footpads (278274) | 18.0 |  |  |  | 18.0 | 18.2 | 2.0 | top |  |
| 21 | Councillor's Boots of Magic (10095, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 22 | Wanderer's Boots of Magic (10106, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 23 | Praetorian Boots of Magic (15181, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top |  |
| 24 | Dragonrider Boots (18102) | 16.2 |  |  |  | 16.2 | 16.9 | 17.5 | top |  |
| 25 | Mystical Boots of Magic (10179, suffix 990433) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top |  |
| 27 | Bonecaster's Boots of Magic (14299, suffix 990433) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top |  |
| 28 | Jadefire Sabatons of Magic (15389, suffix 990433) | 15.7 |  |  |  | 15.7 | 16.3 | 16.9 | top |  |
| 36 | Kayser's Boots of Precision (22231) | 14.5 |  |  |  | 14.5 | 14.8 | 5.9 | guide |  |
| 38 | Magister's Boots (16682) | 8.9 |  |  | 4.7 | 13.6 | 14.0 | 14.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Highlander's Cloth Boots (20054) | 10.5 |  |  | 2.3 | 12.8 | 13.2 | 13.6 | set partner |  |
| 43 | Dreadmist Sandals (16704) | 8.0 |  |  | 4.7 | 12.7 | 13.0 | 13.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Grovekeeper Boots (280967) | 10.0 |  |  | 1.8 | 11.8 | 12.3 | 12.6 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 46 | The Postmaster's Treads (13391) | 9.0 |  |  | 2.4 | 11.4 | 11.8 | 12.1 | set partner |  |
| 49 | Stormcloth Boots (10039) | 10.8 |  |  |  | 10.8 | 11.1 | 11.4 | unvalued: set not in the sim |  |
| 52 | Feralheart Sandals (226781) | 7.2 |  |  | 3.0 | 10.2 | 10.5 | 10.8 | set partner |  |
| 56 | Devout Sandals (16691) | 4.4 |  |  | 4.7 | 9.1 | 9.3 | 9.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Wildheart Boots (16715) | 4.3 |  |  | 4.7 | 9.0 | 9.2 | 9.4 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Grovekeeper Treads (280990) | 7.2 |  |  |  | 7.2 | 7.2 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 80 | Feralheart Walkers (226794) | 1.6 |  |  | 3.0 | 4.6 | 4.7 | 4.7 | set partner |  |
| 83 | Feralheart Treads (226803) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 84 | Shadowcraft Boots (16711) | 2.7 |  |  |  | 2.7 | 2.7 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Grovekeeper Sandals (280996) | 1.0 |  |  |  | 1.0 | 1.1 | 1.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 141 | Defias Enforcer's Prowlers (287021) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (33 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 21.8 |  |  |  | 21.8 | 22.2 | 11.8 | top, current | yes |
| 2 | Warden's Signet of Brilliance (275982) | 20.1 |  |  |  | 20.1 | 21.2 | 21.8 | top, current | yes |
| 3 | Watcher's Signet of Brilliance (275977) | 18.6 |  |  |  | 18.6 | 19.6 | 20.1 | top |  |
| 4 | Rune Band of Wizardry (22339) | 19.2 |  |  |  | 19.2 | 19.6 | 11.0 | top, guide |  |
| 5 | Songstone of Ironforge (12543) | 17.9 |  |  |  | 17.9 | 18.7 | 19.4 | top, guide |  |
| 6 | Channeler's Ring (272406) | 17.9 |  |  |  | 17.9 | 18.3 | 9.6 | top, guide |  |
| 7 | Don Mauricio's Band of Domination (22433) | 15.4 |  |  |  | 15.4 | 16.3 | 16.7 | top, guide |  |
| 8 | Don Julio's Band (19325) | 15.8 |  |  |  | 15.8 | 16.4 | 7.4 | top, guide |  |
| 9 | Maiden's Circle (13001) | 15.0 |  |  |  | 15.0 | 15.6 | 16.2 | top, guide |  |
| 10 | Ring of Violet Diamonds (278921) | 14.9 |  |  |  | 14.9 | 15.5 | 16.1 | top |  |
| 11 | Tracker's Signet of Brilliance (275973) | 14.7 |  |  |  | 14.7 | 15.5 | 15.9 | top |  |
| 12 | Don Rodrigo's Band (21563) | 14.0 |  |  |  | 14.0 | 14.9 | 15.3 | top |  |
| 13 | Dragonslayer's Signet (18403) | 13.7 |  |  |  | 13.7 | 14.6 | 14.9 | top |  |
| 14 | Jereman's Bauble (275738) | 13.2 |  |  |  | 13.2 | 13.7 | 14.2 | top, guide |  |
| 15 | Band of the Damned (276073) | 13.2 |  |  |  | 13.2 | 13.7 | 14.2 | top, guide |  |
| 16 | Initiate's Signet of Brilliance (275969) | 13.1 |  |  |  | 13.1 | 13.9 | 14.2 | top |  |
| 17 | The Postmaster's Seal (13392) | 10.6 |  |  | 2.4 | 12.9 | 13.4 | 13.8 | top, guide |  |
| 18 | Gloomrunner's Ring (278426) | 13.5 |  |  |  | 13.5 | 13.5 | 0.0 | top |  |
| 19 | Ring of Feral Hunger (279512) | 11.5 |  |  |  | 11.5 | 12.0 | 12.4 | top |  |
| 20 | Lorekeeper's Ring (19522) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 21 | Blood of the Martyr (17045) | 10.7 |  |  |  | 10.7 | 11.2 | 11.5 | top |  |
| 22 | Deep Rooted Ring (19109) | 10.7 |  |  |  | 10.7 | 11.2 | 11.5 | top |  |
| 23 | Darkened Apotheosis Signet (280213) | 10.5 |  |  |  | 10.5 | 10.9 | 11.3 | top |  |
| 24 | Astraea's Promise (278498) | 10.2 |  |  |  | 10.2 | 10.6 | 11.0 | top |  |
| 25 | Fordring's Seal (16058) | 10.2 |  |  |  | 10.2 | 10.6 | 11.0 | top |  |
| 26 | Votive Ring (278519) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 27 | Ring of Demonic Guile (18314) | 10.3 |  |  |  | 10.3 | 10.4 | 1.4 | top, guide |  |
| 28 | Lorekeeper's Ring (19523) | 9.4 |  |  |  | 9.4 | 9.8 | 10.1 | top |  |
| 29 | Warden's Signet of Resolve (275983) | 9.4 |  |  |  | 9.4 | 9.8 | 10.1 | top |  |
| 46 | Runed Ring of Intellect (862, suffix 214) | 7.3 |  |  |  | 7.3 | 7.6 | 7.9 | guide |  |
| 80 | Signet of the Soulless Rider (284102) | 4.5 |  |  |  | 4.5 | 4.5 | 0.0 | unvalued: set not in the sim |  |
| 120 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 161 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (65 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 6.8 | 16.7 |  |  | 23.5 | 24.0 | 24.1 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 19.3 |  |  | 19.3 | 19.3 | 19.3 | top, current | yes |
| 3 | Weakness Analyzer (272438) | 14.1 | 1.4 |  |  | 15.5 | 16.0 | 16.6 | top, guide |  |
| 4 | Blackhand's Breadth (13965) | 6.8 | 6.7 |  |  | 13.6 | 14.1 | 14.1 | top |  |
| 5 | Briarwood Reed (12930) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top, guide |  |
| 6 | Prism of Duality (278304) | 10.8 |  |  |  | 10.8 | 10.8 | 0.0 | top |  |
| 7 | Cleansed Vilebranch Icon (270276) | 9.7 |  |  |  | 9.7 | 10.2 | 10.5 | top, guide |  |
| 8 | Zarla's Snack Pouch (276744) | 8.6 |  |  |  | 8.6 | 9.0 | 9.3 | top, guide |  |
| 9 | Smolderweb's Eye (13213) | 9.0 |  |  |  | 9.0 | 9.0 | 0.0 | top, guide |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 8.1 |  |  | 8.1 | 8.1 | 8.1 | top, guide |  |
| 11 | Bolt's Charged Eyeball (280032) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 12 | Barov Peasant Caller (14023) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 7.5 |  |  | 7.5 | 7.5 | 7.5 | top |  |
| 14 | Everlook Pathcarver (274759) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 15 | Infernal Lasso (219345) | 6.3 |  |  |  | 6.3 | 6.5 | 6.8 | top, guide: unmodelled use |  |
| 16 | Cleansed Vilebranch Medallion (270275) | 6.3 |  |  |  | 6.3 | 6.3 | 0.0 | top, guide |  |
| 17 | Royal Seal of Eldre'Thalas (18470) | 5.5 |  |  |  | 5.5 | 5.7 | 5.9 | top |  |
| 18 | Serenity Field (272439) | 5.5 | -0.0 |  |  | 5.5 | 5.7 | 5.9 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 20 | Uther's Strength (11302) | 4.7 |  |  |  | 4.7 | 4.9 | 5.1 | top |  |
| 21 | Cannonball Runner (13382) | 4.5 |  |  |  | 4.5 | 4.5 | 0.0 | top, unvalued: unmodelled use |  |
| 22 | Second Wind (11819) | 3.9 |  |  |  | 3.9 | 4.1 | 4.2 | top |  |
| 23 | Linken's Boomerang (11905) | 0.0 | 1.2 |  |  | 1.2 | 1.2 | 1.2 | top |  |
| 24 | Scalding Flamehoof (280074) | 0.5 |  |  |  | 0.5 | 0.6 | 0.6 | top |  |
| 25 | Golden Banana (270226) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | top |  |
| 26 | Adaptive Combat Assistant (272437) | 0.0 | 0.1 |  |  | 0.1 | 0.1 | 0.1 | top |  |
| 28 | Burst of Knowledge (11832) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 32 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 0.0 |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 33 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, unvalued: unmodelled use |  |
| 35 | Thunderbrew's Boot Flask (744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Alchemist's Stone (13503) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 37 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 97 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 102 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (43 of 881 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20069) | 84.6 |  |  |  | 84.6 | 88.4 | 91.3 | top, top two-hand, guide |  |
| 2 | Astralthorn Dagger (278454) | 81.0 |  |  |  | 81.0 | 84.1 | 87.3 | top, top one-hand |  |
| 3 | The Tangleclaw (278668) | 79.2 |  |  |  | 79.2 | 82.2 | 85.3 | top, top one-hand |  |
| 4 | Dream's Divide (279513) | 81.3 |  |  |  | 81.3 | 84.1 | 77.9 | top, top one-hand, current | yes |
| 5 | Sageclaw (20070) | 75.9 |  |  |  | 75.9 | 79.0 | 81.8 | top, top one-hand, guide |  |
| 6 | Soulrip Staff (278229) | 75.7 |  |  |  | 75.7 | 78.6 | 81.6 | top, top two-hand |  |
| 7 | Bandalar's Grasp (278209) | 73.8 |  |  |  | 73.8 | 76.5 | 79.5 | top, top one-hand |  |
| 8 | Headmaster's Charge (13937) | 70.6 | 2.1 |  |  | 72.8 | 75.4 | 78.2 | top, top two-hand, guide |  |
| 9 | Hand of Edward the Odd (2243) | 72.3 |  |  |  | 72.3 | 75.1 | 77.9 | top, top one-hand, guide |  |
| 10 | Nanaya's Control Spire (280023) | 67.7 |  |  |  | 67.7 | 70.4 | 73.0 | top, top two-hand, guide |  |
| 11 | Rod of the Ogre Magi (18534) | 65.9 |  |  |  | 65.9 | 68.7 | 71.1 | top, top two-hand, guide |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 68.2 |  |  |  | 68.2 | 70.6 | 63.8 | top, top two-hand, guide |  |
| 13 | Stoneflower Staff (18353) | 64.8 |  |  |  | 64.8 | 67.7 | 69.9 | top, top two-hand, guide |  |
| 14 | Staff of Sorrow (280082) | 67.3 |  |  |  | 67.3 | 69.4 | 57.9 | top, top two-hand, guide |  |
| 15 | Witchblade (13964) | 63.3 |  |  |  | 63.3 | 65.8 | 68.3 | top, top one-hand, guide |  |
| 16 | Hand of the Zealous (276397) | 62.2 |  |  |  | 62.2 | 64.9 | 67.1 | top, top two-hand, guide |  |
| 17 | Crackling Staff (19102) | 61.3 |  |  |  | 61.3 | 63.7 | 66.1 | top, top two-hand, guide |  |
| 18 | Grove Subjugator's Blade (287034) | 60.2 |  |  |  | 60.2 | 62.7 | 64.9 | top, top one-hand, guide |  |
| 19 | Mastersmith's Hammer (18048) | 62.4 |  |  |  | 62.4 | 64.4 | 57.5 | top, top one-hand, guide |  |
| 20 | Trindlehaven Staff (13161) | 58.2 |  |  |  | 58.2 | 60.5 | 62.7 | top, top two-hand |  |
| 21 | Clever Expeditionary's Spellblade (271928) | 57.9 |  |  |  | 57.9 | 60.1 | 62.4 | top, top one-hand, guide |  |
| 22 | Kindling Stave (11750) | 55.4 |  |  |  | 55.4 | 57.9 | 59.8 | top, top two-hand |  |
| 23 | Dancing Sliver (15854) | 54.9 |  |  |  | 54.9 | 57.0 | 59.2 | top, top two-hand |  |
| 24 | Wisepaw Totem (274420) | 54.8 |  |  |  | 54.8 | 56.9 | 59.0 | top |  |
| 25 | Energetic Rod (18321) | 54.0 |  |  |  | 54.0 | 56.1 | 58.2 | top, top one-hand, guide |  |
| 26 | Spire of the Stoneshaper (12532) | 52.4 |  |  |  | 52.4 | 54.5 | 56.5 | unvalued: unmodelled use |  |
| 27 | Blade of Eternal Darkness (17780) | 48.7 | 4.0 |  |  | 52.7 | 54.5 | 56.4 | top one-hand, guide |  |
| 79 | Impervious Giant (11921) | 19.2 |  |  |  | 19.2 | 20.0 | 11.1 | guide |  |
| 84 | The Unstoppable Force (19323) | 13.6 |  |  |  | 13.6 | 14.7 | 14.8 | unvalued: unmodelled chance on hit |  |
| 103 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 2.3 | 2.3 | 2.3 | 2.3 | set partner |  |
| 121 | Fist of Stone (17733) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 127 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 134 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 135 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 137 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 139 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 147 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 153 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 158 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 165 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 171 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 180 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 181 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (31 of 725 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 17.5 |  |  |  | 17.5 | 18.2 | 18.9 | top, unvalued: unmodelled use |  |
| 3 | Spirit of Aquementas (11904) | 16.5 |  |  |  | 16.5 | 17.1 | 17.7 | top, guide |  |
| 4 | Obsidian Bauble (18316) | 16.3 |  |  |  | 16.3 | 17.1 | 17.6 | top, guide |  |
| 5 | Tome of Arcane Domination (19308) | 15.6 |  |  |  | 15.6 | 16.5 | 17.3 | top, guide |  |
| 6 | Tome of the Lost (22253) | 15.0 |  |  |  | 15.0 | 15.6 | 16.2 | top, guide |  |
| 7 | High Councillor's Scepter of Magic (15941, suffix 990400) | 14.9 |  |  |  | 14.9 | 15.5 | 16.1 | top |  |
| 8 | Master's Rod of Magic (15942, suffix 990400) | 14.9 |  |  |  | 14.9 | 15.5 | 16.1 | top |  |
| 9 | Eternal Rod of Magic (15989, suffix 990400) | 14.9 |  |  |  | 14.9 | 15.5 | 16.1 | top |  |
| 10 | Elegant Scepter of Magic (15940, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 11 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 12 | Astral Orb of Magic (15987, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 13 | Resplendent Orb of Magic (15988, suffix 990410) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 14 | Mystical Orb of Magic (15938, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 15 | Councillor's Scepter of Magic (15939, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 16 | Opulent Scepter of Magic (15984, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 17 | Arachnidian Branch of Magic (15985, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 18 | Scepter of Interminable Focus (22329) | 12.4 |  |  |  | 12.4 | 13.0 | 8.5 | top, guide |  |
| 19 | Abjurer's Crystal of Magic (9944, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 20 | Duskwoven Branch of Magic (15936, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 21 | Gossamer Rod of Magic (7557, suffix 990205) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 22 | Bloodwoven Rod of Magic (15982, suffix 990205) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 23 | Gaea's Scepter of Magic (15983, suffix 990205) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 24 | Drakestone of Arcane Wrath (10796, suffix 1813) | 10.6 |  |  |  | 10.6 | 11.1 | 11.7 | top |  |
| 25 | Glowing Black Orb (20694) | 10.7 |  |  |  | 10.7 | 11.2 | 11.5 | top |  |
| 26 | Gryphon Rider's Crop (270112) | 10.3 |  |  |  | 10.3 | 10.7 | 11.1 | top |  |
| 30 | Milli's Lexicon (18536) | 8.6 |  |  |  | 8.6 | 9.0 | 9.3 | guide |  |
| 37 | Penelope's Rose (15805) | 6.9 |  |  |  | 6.9 | 7.2 | 7.5 | guide |  |
| 48 | Book of the Dead (13353) | 1.9 |  |  |  | 1.9 | 2.1 | 2.1 | unvalued: unmodelled use |  |
| 58 | Lapidis Tankard of Tidesippe (4696) | 0.6 |  |  |  | 0.6 | 0.7 | 0.7 | guide: unmodelled use |  |
| 68 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Moon (23197) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | top, guide | yes |
| 2 | Swarming Idol (272430) | 0.0 | 2.0 |  |  | 2.0 | 2.0 | 2.0 | top, current |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Enraged Idol (272428) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of the Ursine Twins (279251) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


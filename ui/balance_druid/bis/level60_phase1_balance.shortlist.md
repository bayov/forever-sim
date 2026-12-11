# Shortlist: balance

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `446c0f542858e926621b`, in 49s. Each slot keeps the top 25 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 9.9% (below 16% spell hit).

Final set: spell hit 9.9% (below 16% spell hit).

Weights per point (the six largest):

- current: Hit 10.1073, Crit 7.0063, SpellPenetration 1.4550, SpellPower 0.7879, SpellDamage 0.7879, ArcanePower 0.5093
- below 16% spell hit: Hit 9.3484, Crit 7.5864, SpellPenetration 1.5085, SpellPower 0.8137, SpellDamage 0.8137, ArcanePower 0.5320
- above 16% spell hit: Crit 6.9780, SpellPenetration 1.5756, SpellPower 0.8459, SpellDamage 0.8459, ArcanePower 0.5597, NaturePower 0.2862

## head (46 of 1248 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Spellweaver's Turban (22267) | 36.1 |  |  |  | 36.1 | 36.2 | 27.9 | top, guide |  |
| 2 | Grovekeeper Cowl (280998) | 27.5 |  |  | 7.6 | 35.2 | 34.9 | 26.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Feralheart Cowl (226773) | 30.4 |  |  | 3.0 | 33.4 | 34.7 | 34.8 | top, current | yes |
| 4 | Starsong Circlet (278457) | 31.9 |  |  |  | 31.9 | 32.9 | 34.1 | top |  |
| 5 | Crown of the Hollow Queen (278615) | 30.1 |  |  |  | 30.1 | 31.0 | 32.1 | top |  |
| 6 | Master's Hat of Magic (10250, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top, guide |  |
| 7 | Adventurer's Bandana of Magic (10261, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 8 | Eternal Crown of Magic (14332, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 9 | Supreme Crown of Magic (15439, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 10 | Mask of the Unforgiven (13404) | 27.2 |  |  |  | 27.2 | 26.3 | 7.0 | top, guide |  |
| 11 | High Councillor's Circlet of Magic (10139, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 12 | Mighty Helmet of Magic (10150, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 13 | Nightshade Helmet of Magic (10226, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 14 | Celestial Crown of Magic (14312, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 15 | Resplendent Circlet of Magic (14322, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 16 | Grand Crown of Magic (15193, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 17 | Crimson Felt Hat (18727) | 25.3 |  |  |  | 25.3 | 26.0 | 26.9 | top, guide |  |
| 18 | Elegant Circlet of Magic (10219, suffix 990537) | 23.6 |  |  |  | 23.6 | 24.4 | 25.4 | top |  |
| 19 | Bonecaster's Crown of Magic (14307, suffix 990537) | 23.6 |  |  |  | 23.6 | 24.4 | 25.4 | top |  |
| 20 | Peerless Headband of Magic (15430, suffix 990537) | 23.6 |  |  |  | 23.6 | 24.4 | 25.4 | top |  |
| 21 | Councillor's Circlet of Magic (10097, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 22 | Wanderer's Hat of Magic (10111, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 23 | Praetorian Coif of Magic (15185, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 24 | Living Crown (252561) | 22.6 |  |  |  | 22.6 | 23.3 | 24.0 | top, guide |  |
| 27 | Arachnidian Circlet of Magic (14293, suffix 990298) | 22.1 |  |  |  | 22.1 | 22.8 | 23.7 | top |  |
| 28 | Jadefire Cap of Magic (15391, suffix 990298) | 22.1 |  |  |  | 22.1 | 22.8 | 23.7 | top |  |
| 29 | Tempestwing Circlet (278280) | 22.0 |  |  |  | 22.0 | 23.1 | 22.3 | top |  |
| 32 | Feralheart Headdress (226786) | 18.4 |  |  | 3.0 | 21.4 | 22.3 | 22.0 | set partner |  |
| 37 | Soothsayer's Headdress (17740) | 20.5 |  |  |  | 20.5 | 21.1 | 21.8 | guide |  |
| 38 | Helm of the New Moon (22407) | 20.4 |  |  |  | 20.4 | 21.0 | 21.6 | guide |  |
| 42 | Ragnar's Favorite Hat (270123) | 20.8 |  |  |  | 20.8 | 20.9 | 16.9 | guide |  |
| 44 | Dreadmist Mask (16698) | 14.7 |  |  | 4.7 | 19.5 | 19.8 | 20.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | The Postmaster's Band (13390) | 15.9 |  |  | 2.4 | 18.2 | 18.6 | 19.0 | set partner |  |
| 47 | Magister's Crown (16686) | 13.5 |  |  | 4.7 | 18.2 | 18.5 | 18.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Devout Crown (16693) | 9.4 |  |  | 4.7 | 14.1 | 14.3 | 14.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Grovekeeper Cover (280977) | 11.4 |  |  | 1.8 | 13.2 | 13.5 | 13.7 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 68 | Feralheart Cap (226792) | 9.3 |  |  | 3.0 | 12.3 | 12.9 | 12.2 | set partner |  |
| 71 | Wildheart Cowl (16720) | 7.2 |  |  | 4.7 | 11.9 | 12.0 | 12.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Stormrage Cover (16900) | 5.0 |  |  |  | 5.0 | 5.0 | 4.8 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Grovekeeper Antlers (280992) | 3.1 |  |  |  | 3.1 | 3.1 | 3.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 93 | Feralheart Faceguard (226801) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 111 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 115 | Shadowcraft Cap (16707) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 125 | Grovekeeper Headdress (280986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 129 | Defias Enforcer's Mask (287019) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (34 of 619 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 27.4 |  |  |  | 27.4 | 27.6 | 22.7 | top, current | yes |
| 2 | Orb of the Darkmoon (19426) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top, guide |  |
| 3 | Nacreous Shell Necklace (22403) | 18.5 |  |  |  | 18.5 | 18.0 | 8.9 | top, guide |  |
| 4 | Onyxia Tooth Pendant (18404) | 17.1 |  |  |  | 17.1 | 16.9 | 7.0 | top |  |
| 5 | Star of Mystaria (12103) | 14.3 |  |  |  | 14.3 | 13.3 | 1.1 | top, guide |  |
| 6 | Shockseed Amulet (278546) | 13.0 |  |  |  | 13.0 | 13.7 | 13.3 | top |  |
| 7 | Whisperchain Amulet (278453) | 12.5 |  |  |  | 12.5 | 13.3 | 12.9 | top |  |
| 8 | Horn of Ve'han (275736) | 13.1 |  |  |  | 13.1 | 12.2 | 0.0 | top |  |
| 9 | Beads of Ogre Mojo (22149) | 12.2 |  |  |  | 12.2 | 12.5 | 12.9 | top |  |
| 10 | Emberfury Talisman (12929) | 11.7 |  |  |  | 11.7 | 12.5 | 12.1 | top, guide |  |
| 11 | Lady Maye's Pendant (14558) | 11.7 |  |  |  | 11.7 | 12.0 | 12.3 | top, guide |  |
| 12 | Archlight Talisman (15856) | 11.1 |  |  |  | 11.1 | 11.4 | 11.7 | top |  |
| 13 | Illegible Dogtags (274384) | 10.9 |  |  |  | 10.9 | 11.2 | 11.6 | top |  |
| 14 | Demon Worshipper's Necklace (287035) | 10.8 |  |  |  | 10.8 | 11.1 | 11.3 | top |  |
| 15 | Museum Keeper's Chain (281636) | 10.3 |  |  |  | 10.3 | 10.6 | 10.9 | top |  |
| 16 | Tempest Talisman (18317) | 9.6 |  |  |  | 9.6 | 10.2 | 9.6 | top |  |
| 17 | Eskhandar's Collar (18205) | 7.0 |  |  | 2.6 | 9.6 | 10.2 | 9.5 | top |  |
| 18 | Frost's Whisper Pendant (281281) | 9.5 |  |  |  | 9.5 | 9.8 | 10.2 | top |  |
| 19 | Beads of Ogre Might (22150) | 10.1 |  |  |  | 10.1 | 9.3 | 0.0 | top |  |
| 20 | Pendant of Celerity (22340) | 10.1 |  |  |  | 10.1 | 9.3 | 0.0 | top |  |
| 21 | Sentimental Locket (276740) | 10.1 |  |  |  | 10.1 | 9.3 | 0.0 | top |  |
| 22 | Skywarden Pendant (278298) | 10.1 |  |  |  | 10.1 | 9.3 | 0.0 | top |  |
| 23 | Everstaring Abomination Eye (284097) | 10.1 |  |  |  | 10.1 | 9.3 | 0.0 | top |  |
| 24 | Animated Chain Necklace (18723) | 8.7 |  |  |  | 8.7 | 9.0 | 9.3 | top |  |
| 25 | Braided Seer Stones (282019) | 7.9 |  |  |  | 7.9 | 8.1 | 8.5 | top |  |
| 26 | Jeweled Amulet of Cainwyn (1443) | 7.6 |  |  |  | 7.6 | 7.8 | 7.9 | top |  |
| 27 | High Order Pendant (281286) | 7.3 |  |  |  | 7.3 | 7.5 | 7.6 | top |  |
| 28 | Feardred's Cleansed Amulet (259892) | 7.1 |  |  |  | 7.1 | 7.3 | 7.6 | top |  |
| 29 | Mark of Fordring (15411) | 7.0 |  |  |  | 7.0 | 7.6 | 7.0 | top |  |
| 30 | Seed of Unreason (278271) | 7.0 |  |  |  | 7.0 | 7.6 | 7.0 | top |  |
| 31 | Riptide Pendant (278933) | 7.0 |  |  |  | 7.0 | 7.6 | 7.0 | top |  |
| 32 | Elder Magus Pendant (18397) | 7.1 |  |  |  | 7.1 | 7.3 | 7.5 | top |  |
| 70 | Lei of Lilies (1315) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Lady Alizabeth's Pendant (13002) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## shoulder (47 of 1108 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 34.0 |  |  |  | 34.0 | 33.9 | 25.3 | top |  |
| 2 | Feralheart Spaulders (226778) | 27.0 |  |  | 3.0 | 30.0 | 29.8 | 21.0 | top, current | yes |
| 3 | Grovekeeper Shoulderpads (280999) | 21.1 |  |  | 7.6 | 28.7 | 29.3 | 30.0 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Grovekeeper Shoulderpads (273886) | 20.1 |  |  | 7.6 | 27.7 | 28.3 | 29.0 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Dreamless Sky Epaulets (278441) | 28.8 |  |  |  | 28.8 | 28.5 | 19.7 | top |  |
| 6 | Ironfeather Shoulders (15067) | 15.1 |  |  | 7.9 | 22.9 | 23.3 | 23.7 | top, guide |  |
| 7 | Mantle of the Timbermaw (19050) | 22.5 |  |  |  | 22.5 | 23.5 | 23.4 | top, guide |  |
| 8 | Master's Mantle of Magic (10253, suffix 990447) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top |  |
| 9 | Adventurer's Shoulders of Magic (10263, suffix 990447) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top |  |
| 10 | Eternal Spaulders of Magic (14335, suffix 990447) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top |  |
| 11 | Supreme Shoulders of Magic (15441, suffix 990447) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top |  |
| 12 | Argent Shoulders (19059) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top, guide |  |
| 13 | High Councillor's Mantle of Magic (10142, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 14 | Mighty Spaulders of Magic (10153, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 15 | Elegant Mantle of Magic (10210, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 16 | Nightshade Spaulders of Magic (10228, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 17 | Resplendent Epaulets of Magic (14325, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 18 | Burial Shawl (18681) | 18.3 |  |  |  | 18.3 | 18.9 | 19.4 | top, guide |  |
| 19 | Celestial Pauldrons of Magic (14316, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 20 | Peerless Shoulders of Magic (15432, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 21 | Grand Shoulders of Magic (15693, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 22 | Councillor's Shoulders of Magic (10100, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 24 | Mystical Mantle of Magic (10172, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 25 | Swashbuckler's Shoulderpads of Magic (10189, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 26 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 30 | Dreadmist Mantle (16701) | 11.1 |  |  | 4.7 | 15.8 | 16.1 | 16.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Halycon's Muzzle (13961) | 14.9 |  |  |  | 14.9 | 15.3 | 15.7 | guide |  |
| 39 | Highlander's Epaulets (20061) | 12.2 |  |  | 2.6 | 14.8 | 15.1 | 15.4 | set partner |  |
| 41 | Truestrike Shoulders (12927) | 15.2 |  |  |  | 15.2 | 14.0 | 0.0 | guide |  |
| 42 | Magister's Mantle (16689) | 9.9 |  |  | 4.7 | 14.6 | 14.8 | 14.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Theramore Shoulders (271954) | 13.8 |  |  |  | 13.8 | 14.1 | 14.4 | guide |  |
| 50 | Necropile Mantle (14633) | 8.9 |  |  | 4.2 | 13.1 | 13.3 | 13.6 | set partner |  |
| 53 | Wildheart Spaulders (16718) | 8.4 |  |  | 4.7 | 13.2 | 13.3 | 13.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Grovekeeper Pauldrons (280976) | 9.2 |  |  | 1.8 | 11.0 | 11.2 | 11.4 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 58 | Devout Mantle (16695) | 6.5 |  |  | 4.7 | 11.3 | 11.4 | 11.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Feralheart Mantle (226785) | 7.6 |  |  | 3.0 | 10.6 | 10.8 | 11.0 | set partner |  |
| 62 | Grovekeeper Pauldrons (273894) | 8.2 |  |  | 1.8 | 10.0 | 10.2 | 10.4 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 69 | Feralheart Epaulets (226790) | 5.3 |  |  | 3.0 | 8.3 | 8.6 | 8.2 | set partner |  |
| 75 | Stormshroud Shoulders (15058) | 7.0 |  |  |  | 7.0 | 7.6 | 7.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 80 | Defias Enforcer's Shoulderpads (276741) | 3.5 |  |  |  | 3.5 | 3.8 | 3.5 | unvalued: set not in the sim |  |
| 81 | Feralheart Pauldrons (226798) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 89 | Grovekeeper Mantle (280993) | 2.1 |  |  |  | 2.1 | 2.1 | 2.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 90 | Shadowcraft Spaulders (16708) | 2.0 |  |  |  | 2.0 | 1.9 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 92 | Grovekeeper Mantle (273890) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 117 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 121 | Grovekeeper Spaulders (273898) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 123 | Grovekeeper Spaulders (280987) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## back (31 of 1471 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 26.9 |  |  |  | 26.9 | 26.5 | 16.8 | top, current | yes |
| 2 | Arcanoweave Cloak (272411) | 24.0 |  |  |  | 24.0 | 23.7 | 14.8 | top, guide |  |
| 3 | Decayer's Drape (278270) | 20.3 |  |  |  | 20.3 | 19.9 | 11.0 | top |  |
| 4 | Eskhandar's Pelt (18204) | 17.1 |  |  | 2.6 | 19.7 | 19.5 | 9.5 | top |  |
| 5 | Sapphiron Drape (17078) | 17.9 |  |  |  | 17.9 | 18.6 | 18.7 | top |  |
| 6 | Master's Cloak of Magic (10249, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top, guide |  |
| 7 | Adventurer's Cape of Magic (10258, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 8 | Masterwork Cape of Magic (10267, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 9 | Supreme Cape of Magic (15437, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 10 | High Councillor's Cloak of Magic (10138, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 11 | Mighty Cloak of Magic (10148, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 12 | Mercurial Cloak of Magic (10159, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 13 | Elegant Cloak of Magic (10212, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 14 | Nightshade Cloak of Magic (10224, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 15 | Eternal Cloak of Magic (14331, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 16 | Magnificent Cloak of Magic (15671, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 17 | Triumphant Cloak of Magic (15681, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 18 | Hide of the Wild (18510) | 12.6 |  |  |  | 12.6 | 13.0 | 13.4 | top, guide |  |
| 19 | Spritecaster Cape (11623) | 12.0 |  |  |  | 12.0 | 12.4 | 12.8 | top, guide |  |
| 20 | Cloak of Earth and Sky (279270) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top, guide |  |
| 21 | Councillor's Cloak of Magic (10098, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 23 | Ornate Cloak of Magic (10120, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 24 | Engraved Cape of Magic (10231, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 25 | Celestial Cape of Magic (14313, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 27 | Grand Cloak of Magic (15190, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 29 | Impenetrable Cloak of Magic (15661, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 30 | Amplifying Cloak (18350) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top, guide |  |
| 39 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 10.7 |  |  |  | 10.7 | 11.2 | 11.8 | guide |  |
| 40 | Shroud of the Exile (15421) | 11.1 |  |  |  | 11.1 | 11.4 | 11.7 | guide |  |
| 50 | Cloak of the Cosmos (18389) | 7.8 |  |  |  | 7.8 | 8.0 | 8.1 | guide |  |
| 137 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (47 of 1835 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Feralheart Vest (226776) | 32.1 |  |  | 3.0 | 35.1 | 36.1 | 37.3 | top, current | yes |
| 2 | Grovekeeper Vest (281000) | 29.1 |  |  | 7.6 | 36.7 | 36.3 | 25.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Robes of Dark Summons (280057) | 34.7 |  |  |  | 34.7 | 33.9 | 17.8 | top, guide |  |
| 4 | Alanna's Embrace (13314) | 28.6 |  |  |  | 28.6 | 29.5 | 30.5 | top, guide |  |
| 5 | Scarletfang Vest (278935) | 28.9 |  |  |  | 28.9 | 27.7 | 9.5 | top |  |
| 6 | Master's Vest of Magic (10246, suffix 990589) | 26.8 |  |  |  | 26.8 | 27.7 | 28.8 | top, guide |  |
| 7 | Master's Robe of Magic (10254, suffix 990589) | 26.8 |  |  |  | 26.8 | 27.7 | 28.8 | top |  |
| 8 | Adventurer's Tunic of Magic (10264, suffix 990589) | 26.8 |  |  |  | 26.8 | 27.7 | 28.8 | top |  |
| 9 | Eternal Chestguard of Magic (14328, suffix 990589) | 26.8 |  |  |  | 26.8 | 27.7 | 28.8 | top |  |
| 10 | Eternal Wraps of Magic (14336, suffix 990589) | 26.8 |  |  |  | 26.8 | 27.7 | 28.8 | top |  |
| 11 | Supreme Breastplate of Magic (15442, suffix 990589) | 26.8 |  |  |  | 26.8 | 27.7 | 28.8 | top |  |
| 12 | Robe of Withered Boughs (278236) | 26.4 |  |  |  | 26.4 | 27.2 | 28.0 | top |  |
| 13 | High Councillor's Tunic of Magic (10135, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 14 | High Councillor's Robe of Magic (10143, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 15 | Mighty Tunic of Magic (10151, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 16 | Nightshade Tunic of Magic (10220, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 17 | Resplendent Tunic of Magic (14318, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 18 | Resplendent Robes of Magic (14326, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 19 | Ironfeather Breastplate (15066) | 18.5 |  |  | 7.9 | 26.4 | 26.9 | 27.5 | top, guide |  |
| 20 | Starshaper Vestments (278307) | 26.2 |  |  |  | 26.2 | 27.2 | 27.0 | top |  |
| 21 | Elegant Robes of Magic (10215, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 22 | Elegant Tunic of Magic (10218, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 23 | Celestial Tunic of Magic (14308, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 24 | Celestial Silk Robes of Magic (14317, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 25 | Grand Breastplate of Magic (15195, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 26 | Peerless Armor of Magic (15433, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 27 | Vest of Unshackled Beasts (278541) | 25.5 |  |  |  | 25.5 | 26.2 | 27.0 | top |  |
| 33 | Robe of Everlasting Night (18385) | 23.4 |  |  |  | 23.4 | 24.1 | 24.9 | guide |  |
| 46 | Fernpulse Jerkin (15786) | 21.8 |  |  |  | 21.8 | 22.4 | 23.2 | guide |  |
| 50 | Chestplate of Tranquility (18373) | 21.4 |  |  |  | 21.4 | 21.9 | 22.6 | guide |  |
| 57 | Tunic of the Crescent Moon (22409) | 20.8 |  |  |  | 20.8 | 21.7 | 21.5 | guide |  |
| 61 | The Postmaster's Tunic (13388) | 17.4 |  |  | 2.4 | 19.8 | 20.2 | 20.7 | set partner |  |
| 64 | Magister's Robes (16688) | 14.0 |  |  | 4.7 | 18.7 | 19.0 | 19.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Necropile Robe (14626) | 13.8 |  |  | 4.2 | 18.0 | 18.4 | 18.8 | set partner |  |
| 77 | Feralheart Embrace (226783) | 12.0 |  |  | 3.0 | 15.1 | 15.4 | 15.7 | set partner |  |
| 80 | Stormshroud Armor (15056) | 14.0 |  |  |  | 14.0 | 15.2 | 14.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 81 | Grovekeeper Chestguard (280974) | 12.7 |  |  | 1.8 | 14.5 | 14.8 | 15.0 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 82 | Devout Robe (16690) | 9.4 |  |  | 4.7 | 14.1 | 14.3 | 14.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 86 | Dreadmist Robe (16700) | 7.8 |  |  | 4.7 | 12.5 | 12.6 | 12.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Feralheart Tunic (226795) | 8.9 |  |  | 3.0 | 12.0 | 12.5 | 11.9 | set partner |  |
| 95 | Wildheart Vest (16706) | 6.4 |  |  | 4.7 | 11.1 | 11.2 | 11.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 105 | Shadowcraft Tunic (16721) | 8.1 |  |  |  | 8.1 | 7.5 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Feralheart Armor (226804) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 122 | Grovekeeper Leathers (280994) | 2.3 |  |  |  | 2.3 | 2.3 | 2.2 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 163 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 168 | Grovekeeper Armor (280988) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 171 | Defias Enforcer's Chest (287020) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (44 of 953 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dreamsap Wristguards (278542) | 21.2 |  |  |  | 21.2 | 20.7 | 11.7 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19595) | 18.6 |  |  |  | 18.6 | 19.2 | 19.9 | top |  |
| 3 | Dryad's Wrist Bindings (19596) | 16.7 |  |  |  | 16.7 | 17.2 | 17.9 | top |  |
| 4 | High Councillor's Bracers of Magic (10136, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 5 | Mighty Armsplints of Magic (10147, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top, guide |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top, guide |  |
| 7 | Adventurer's Bracers of Magic (10256, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 8 | Eternal Bindings of Magic (14330, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 9 | Supreme Bracers of Magic (15436, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 10 | Moonwake Bands (278210) | 13.4 |  |  |  | 13.4 | 13.8 | 14.3 | top |  |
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
| 28 | Darkwater Bracers of Arcane Wrath (10800, suffix 1813) | 10.7 |  |  |  | 10.7 | 11.2 | 11.8 | guide |  |
| 30 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 10.7 |  |  |  | 10.7 | 11.2 | 11.8 | guide |  |
| 31 | Sublime Wristguards (18497) | 11.1 |  |  |  | 11.1 | 11.4 | 11.7 | top, guide |  |
| 32 | Feralheart Wraps (226775) | 8.1 |  |  | 3.0 | 11.1 | 11.3 | 11.5 | top, guide |  |
| 33 | Necropile Cuffs (14629) | 6.5 |  |  | 4.2 | 10.7 | 10.9 | 11.0 | set partner |  |
| 34 | Runecloth Cuffs (254123) | 10.3 |  |  |  | 10.3 | 10.6 | 10.9 | guide |  |
| 35 | Dreadmist Bracers (16703) | 5.7 |  |  | 4.7 | 10.4 | 10.6 | 10.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Blackmist Armguards (12966) | 10.1 |  |  |  | 10.1 | 9.3 | 0.0 | guide |  |
| 39 | Runic Leather Bracers (15092) | 9.5 |  |  |  | 9.5 | 9.8 | 10.0 | guide |  |
| 40 | Magister's Bindings (16683) | 5.0 |  |  | 4.7 | 9.7 | 9.8 | 9.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Wildheart Bracers (16714) | 4.8 |  |  | 4.7 | 9.5 | 9.6 | 9.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Feralheart Bindings (226782) | 6.2 |  |  | 3.0 | 9.2 | 9.4 | 9.5 | set partner |  |
| 43 | Devout Bracers (16697) | 4.4 |  |  | 4.7 | 9.2 | 9.3 | 9.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Sacred Bangle (260183) | 6.3 |  |  |  | 6.3 | 6.5 | 6.8 | guide |  |
| 61 | Feralheart Bands (226788) | 1.5 |  |  | 3.0 | 4.5 | 4.5 | 4.4 | set partner |  |
| 64 | Feralheart Wristguards (226796) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 83 | Shadowcraft Bracers (16710) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Malefic Bracers (18700) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## hands (43 of 1167 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Grips (281003) | 19.9 |  |  | 7.6 | 27.6 | 28.1 | 28.7 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 2 | Grovekeeper Grips (273885) | 18.0 |  |  | 7.6 | 25.7 | 26.2 | 26.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Sandworm Skin Gloves (20716) | 22.1 |  |  |  | 22.1 | 22.8 | 23.6 | top |  |
| 4 | Master's Gloves of Magic (10251, suffix 990447) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top, guide |  |
| 5 | Adventurer's Gloves of Magic (10260, suffix 990447) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top |  |
| 6 | Eternal Gloves of Magic (14333, suffix 990447) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top |  |
| 7 | Supreme Gloves of Magic (15438, suffix 990447) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top, guide |  |
| 8 | Feralheart Hands (226777) | 17.1 |  |  | 3.0 | 20.1 | 20.6 | 21.1 | top, current | yes |
| 9 | Hands of Power (13253) | 19.6 |  |  |  | 19.6 | 20.2 | 20.9 | top, guide |  |
| 10 | High Councillor's Gloves of Magic (10140, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 11 | Mighty Gauntlets of Magic (10149, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 12 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 13 | Grand Gauntlets of Magic (15192, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 14 | Compound Gloves (287018) | 18.8 |  |  |  | 18.8 | 18.3 | 9.3 | top, guide |  |
| 15 | Elegant Gloves of Magic (10214, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 16 | Nightshade Gloves of Magic (10225, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 17 | Celestial Handwraps of Magic (14314, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 18 | Peerless Gloves of Magic (15429, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 19 | Earth Warder's Gloves (21318) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 20 | Councillor's Gloves of Magic (10099, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 21 | Wanderer's Gloves of Magic (10110, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 22 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 23 | Gloves of Unbound Thought (279485) | 17.2 |  |  |  | 17.2 | 17.8 | 17.7 | top |  |
| 24 | Hands of the Ancestors (278947) | 16.8 |  |  |  | 16.8 | 17.2 | 17.7 | top |  |
| 25 | Devilsaur Gauntlets (15063) | 7.0 |  |  | 10.1 | 17.1 | 17.7 | 17.1 | top |  |
| 26 | Slaghide Gauntlets of Arcane Wrath (13258, suffix 1820) | 15.8 |  |  |  | 15.8 | 16.5 | 17.4 | top, guide |  |
| 27 | Stormshroud Gloves (21278) | 17.1 |  |  |  | 17.1 | 16.9 | 7.0 | top, unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 33 | Dreadmist Wraps (16705) | 11.6 |  |  | 4.7 | 16.3 | 15.5 | 6.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Grovekeeper Handguards (280965) | 13.5 |  |  | 1.8 | 15.3 | 16.0 | 15.5 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 40 | Grovekeeper Handguards (273893) | 13.0 |  |  | 1.8 | 14.8 | 15.5 | 15.0 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 41 | Withering Grips (280064) | 14.5 |  |  |  | 14.5 | 15.0 | 15.4 | guide |  |
| 47 | Magister's Gloves (16684) | 7.8 |  |  | 4.7 | 12.5 | 12.7 | 12.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Ogreseer Fists (11665) | 11.9 |  |  |  | 11.9 | 12.2 | 12.6 | guide |  |
| 54 | Feralheart Gauntlets (226784) | 8.1 |  |  | 3.0 | 11.1 | 11.3 | 11.5 | set partner |  |
| 58 | Devout Gloves (16692) | 5.6 |  |  | 4.7 | 10.3 | 10.4 | 10.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Wildheart Gloves (16717) | 4.6 |  |  | 4.7 | 9.3 | 9.4 | 9.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Feralheart Fists (226793) | 1.6 |  |  | 3.0 | 4.6 | 4.6 | 4.6 | set partner |  |
| 84 | Feralheart Grips (226802) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 91 | Grovekeeper Mitts (280997) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 95 | Grovekeeper Mitts (273889) | 1.8 |  |  |  | 1.8 | 1.8 | 1.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 117 | Shadowcraft Gloves (16712) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 128 | Grovekeeper Gauntlets (273897) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 132 | Grovekeeper Gauntlets (280991) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## waist (40 of 965 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Belt of the Archmage (18405) | 25.3 |  |  |  | 25.3 | 26.4 | 26.4 | top, guide |  |
| 2 | Highlander's Cloth Girdle (20047) | 19.0 |  |  | 2.6 | 21.6 | 22.5 | 22.3 | top |  |
| 3 | Feralheart Sash (226772) | 17.9 |  |  | 3.0 | 21.0 | 21.8 | 21.5 | top, current | yes |
| 4 | Ban'thok Sash (11662) | 21.2 |  |  |  | 21.2 | 20.7 | 11.7 | top, guide |  |
| 5 | Webwoven Sash (278659) | 20.3 |  |  |  | 20.3 | 19.9 | 11.0 | top |  |
| 6 | High Councillor's Sash of Magic (10144, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 7 | Master's Belt of Magic (10255, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top, guide |  |
| 8 | Adventurer's Belt of Magic (10259, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 9 | Eternal Cord of Magic (14337, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 10 | Supreme Sash of Magic (15434, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 11 | Mighty Girdle of Magic (10145, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 12 | Elegant Belt of Magic (10216, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 13 | Nightshade Girdle of Magic (10221, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 14 | Resplendent Belt of Magic (14327, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 15 | Belt of Restorative Gales (278272) | 17.2 |  |  |  | 17.2 | 17.7 | 18.3 | top |  |
| 16 | Bonecaster's Belt of Magic (14304, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 17 | Celestial Belt of Magic (14309, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 18 | Grand Belt of Magic (15191, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 19 | Peerless Belt of Magic (15428, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 20 | Wildkeeper's Cord (278204) | 17.4 |  |  |  | 17.4 | 16.3 | 2.2 | top |  |
| 21 | Elunite Cord (272401) | 16.5 |  |  |  | 16.5 | 16.9 | 17.3 | top, guide |  |
| 22 | Councillor's Sash of Magic (10103, suffix 990433) | 15.8 |  |  |  | 15.8 | 16.3 | 16.9 | top |  |
| 23 | Wanderer's Belt of Magic (10109, suffix 990433) | 15.8 |  |  |  | 15.8 | 16.3 | 16.9 | top |  |
| 24 | Mystical Belt of Magic (10180, suffix 990433) | 15.8 |  |  |  | 15.8 | 16.3 | 16.9 | top |  |
| 25 | Swashbuckler's Belt of Magic (10190, suffix 990433) | 15.8 |  |  |  | 15.8 | 16.3 | 16.9 | top |  |
| 26 | Praetorian Girdle of Magic (15180, suffix 990433) | 15.8 |  |  |  | 15.8 | 16.3 | 16.9 | top |  |
| 27 | Jadefire Belt of Magic (15388, suffix 990433) | 15.8 |  |  |  | 15.8 | 16.3 | 16.9 | top |  |
| 28 | Stormpike Cloth Girdle (19094) | 15.8 |  |  |  | 15.8 | 16.3 | 16.8 | top |  |
| 29 | Moonsplitter Cord (278308) | 15.7 |  |  |  | 15.7 | 16.6 | 16.4 | top |  |
| 30 | Girdle of Insight (18504) | 15.5 |  |  |  | 15.5 | 15.9 | 16.3 | guide |  |
| 31 | Dreadmist Belt (16702) | 10.8 |  |  | 4.7 | 15.5 | 15.8 | 16.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Magister's Belt (16685) | 10.4 |  |  | 4.7 | 15.1 | 15.3 | 15.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Crystallized Girdle (12606) | 13.3 |  |  |  | 13.3 | 13.6 | 14.0 | guide |  |
| 46 | Feralheart Girdle (226789) | 8.9 |  |  | 3.0 | 11.9 | 11.3 | 4.7 | set partner |  |
| 51 | Devout Belt (16696) | 6.4 |  |  | 4.7 | 11.1 | 11.2 | 11.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Elunar Belt (260182) | 10.2 |  |  |  | 10.2 | 10.6 | 11.0 | guide |  |
| 54 | Feralheart Cord (226780) | 7.6 |  |  | 3.0 | 10.6 | 10.8 | 11.0 | set partner |  |
| 55 | Wildheart Belt (16716) | 5.9 |  |  | 4.7 | 10.6 | 10.7 | 10.8 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Feralheart Waistguard (226797) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 102 | Shadowcraft Belt (16713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (47 of 1316 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironfeather Leggings (252486) | 39.9 |  |  |  | 39.9 | 41.4 | 41.9 | top, current | yes |
| 2 | Miststalker Leggings (278414) | 39.6 |  |  |  | 39.6 | 41.1 | 41.5 | top |  |
| 3 | Wildweave Pants (278389) | 34.3 |  |  |  | 34.3 | 34.2 | 25.6 | top |  |
| 4 | Grovekeeper Trousers (281001) | 20.6 |  |  | 7.6 | 28.2 | 28.8 | 29.4 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Grovekeeper Trousers (273884) | 19.6 |  |  | 7.6 | 27.3 | 27.8 | 28.4 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | High Councillor's Pants of Magic (10141, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 7 | Mighty Leggings of Magic (10152, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top, guide |  |
| 8 | Master's Leggings of Magic (10252, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top, guide |  |
| 9 | Adventurer's Legguards of Magic (10262, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 10 | Eternal Sarong of Magic (14334, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 11 | Supreme Leggings of Magic (15440, suffix 990558) | 26.0 |  |  |  | 26.0 | 26.9 | 27.9 | top |  |
| 12 | Skyshroud Leggings (13170) | 25.6 |  |  |  | 25.6 | 26.4 | 27.3 | top, guide |  |
| 13 | Elegant Leggings of Magic (10217, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top, guide |  |
| 14 | Nightshade Leggings of Magic (10227, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 15 | Grand Legguards of Magic (15194, suffix 990568) | 25.2 |  |  |  | 25.2 | 26.0 | 27.1 | top |  |
| 16 | Moonscribe Trousers (278520) | 25.5 |  |  |  | 25.5 | 26.2 | 26.8 | top |  |
| 17 | Feralheart Kilt (226779) | 22.3 |  |  | 3.0 | 25.3 | 25.9 | 26.7 | top, guide |  |
| 18 | Sentinel's Silk Leggings (22752) | 25.1 |  |  |  | 25.1 | 25.9 | 26.7 | top |  |
| 19 | Leggings of Arcana (12756) | 24.5 |  |  |  | 24.5 | 25.2 | 26.0 | top |  |
| 20 | Celestial Kilt of Magic (14315, suffix 990537) | 23.6 |  |  |  | 23.6 | 24.4 | 25.4 | top |  |
| 21 | Resplendent Sarong of Magic (14324, suffix 990537) | 23.6 |  |  |  | 23.6 | 24.4 | 25.4 | top |  |
| 22 | Peerless Leggings of Magic (15431, suffix 990537) | 23.6 |  |  |  | 23.6 | 24.4 | 25.4 | top |  |
| 23 | Dreadspun Legwraps (278934) | 23.6 |  |  |  | 23.6 | 24.7 | 24.7 | top |  |
| 24 | Councillor's Pants of Magic (10101, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 26 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top |  |
| 31 | Cabochon-Stitched Leggings (278663) | 22.7 |  |  |  | 22.7 | 23.7 | 23.4 | top |  |
| 39 | Magister's Leggings (16687) | 17.0 |  |  | 4.7 | 21.8 | 21.3 | 13.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Luminary Kilt (11823) | 20.6 |  |  |  | 20.6 | 21.1 | 21.7 | guide |  |
| 55 | Devilsaur Leggings (15062) | 7.0 |  |  | 10.1 | 17.1 | 17.7 | 17.1 | set partner |  |
| 57 | Dreadmist Leggings (16699) | 11.7 |  |  | 4.7 | 16.4 | 16.8 | 17.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | The Postmaster's Trousers (13389) | 13.5 |  |  | 2.4 | 15.8 | 16.2 | 16.5 | set partner |  |
| 65 | Ghostloom Leggings (14545) | 14.7 |  |  |  | 14.7 | 15.1 | 15.5 | guide |  |
| 66 | Stormshroud Pants (15057) | 14.0 |  |  |  | 14.0 | 15.2 | 14.0 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 67 | Grovekeeper Legguards (280971) | 12.7 |  |  | 1.8 | 14.5 | 14.8 | 15.0 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 69 | Grovekeeper Legguards (273892) | 11.7 |  |  | 1.8 | 13.5 | 13.8 | 14.0 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 70 | Feralheart Pants (226787) | 10.5 |  |  | 3.0 | 13.5 | 13.7 | 14.0 | set partner |  |
| 74 | Devout Skirt (16694) | 8.7 |  |  | 4.7 | 13.5 | 13.7 | 13.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Necropile Leggings (14632) | 9.2 |  |  | 4.2 | 13.4 | 13.7 | 13.8 | set partner |  |
| 76 | Wildheart Kilt (16719) | 8.6 |  |  | 4.7 | 13.3 | 13.5 | 13.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 91 | Defias Enforcer's Legguards (276746) | 10.1 |  |  |  | 10.1 | 9.3 | 0.0 | unvalued: set not in the sim |  |
| 106 | Feralheart Trousers (226791) | 1.9 |  |  | 3.0 | 5.0 | 5.0 | 4.9 | set partner |  |
| 107 | Feralheart Legguards (226799) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 111 | Grovekeeper Kilt (280995) | 2.7 |  |  |  | 2.7 | 2.7 | 2.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 113 | Grovekeeper Kilt (273888) | 2.6 |  |  |  | 2.6 | 2.6 | 2.5 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 140 | Shadowcraft Pants (16709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 147 | Grovekeeper Leggings (273896) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 152 | Grovekeeper Leggings (280989) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## feet (46 of 1109 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Grovekeeper Stompers (281002) | 23.2 |  |  | 7.6 | 30.9 | 30.5 | 21.5 | top, unvalued: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 2 | Grovekeeper Stompers (273887) | 21.3 |  |  | 7.6 | 28.9 | 28.6 | 20.5 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Feralheart Galoshes (226774) | 19.9 |  |  | 3.0 | 22.9 | 23.5 | 24.1 | top, current | yes |
| 4 | Master's Boots of Magic (10247, suffix 990447) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top |  |
| 5 | Supreme Shoes of Magic (15435, suffix 990447) | 19.7 |  |  |  | 19.7 | 20.3 | 21.1 | top, guide |  |
| 6 | Summitrider Footpads (278274) | 20.5 |  |  |  | 20.5 | 19.1 | 2.2 | top |  |
| 7 | Waterspout Boots (18322) | 18.6 |  |  |  | 18.6 | 19.2 | 19.9 | top, guide |  |
| 8 | High Councillor's Boots of Magic (10137, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 9 | Mighty Boots of Magic (10146, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 10 | Adventurer's Boots of Magic (10257, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 11 | Eternal Boots of Magic (14329, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 12 | Grand Boots of Magic (15189, suffix 990454) | 18.1 |  |  |  | 18.1 | 18.7 | 19.5 | top |  |
| 13 | Omnicast Boots (11822) | 17.7 |  |  |  | 17.7 | 18.2 | 18.8 | top, guide |  |
| 14 | Elegant Boots of Magic (10211, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 15 | Nightshade Boots of Magic (10222, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 16 | Celestial Slippers of Magic (14310, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 17 | Resplendent Boots of Magic (14319, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 18 | Peerless Boots of Magic (15426, suffix 990392) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 19 | Venomspew Footpads (275606) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top |  |
| 20 | Bileblister Boots (275612) | 17.3 |  |  |  | 17.3 | 17.9 | 18.6 | top, guide |  |
| 21 | Councillor's Boots of Magic (10095, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 22 | Wanderer's Boots of Magic (10106, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 23 | Praetorian Boots of Magic (15181, suffix 990428) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top |  |
| 24 | Dragonrider Boots (18102) | 16.8 |  |  |  | 16.8 | 17.2 | 17.7 | top |  |
| 27 | Bonecaster's Boots of Magic (14299, suffix 990433) | 15.8 |  |  |  | 15.8 | 16.3 | 16.9 | top |  |
| 28 | Jadefire Sabatons of Magic (15389, suffix 990433) | 15.8 |  |  |  | 15.8 | 16.3 | 16.9 | top |  |
| 29 | Necropile Boots (14631) | 11.9 |  |  | 4.2 | 16.1 | 16.4 | 16.8 | top |  |
| 30 | Kayser's Boots of Precision (22231) | 16.2 |  |  |  | 16.2 | 15.5 | 6.2 | top, guide |  |
| 38 | Magister's Boots (16682) | 9.4 |  |  | 4.7 | 14.1 | 14.3 | 14.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Highlander's Cloth Boots (20054) | 10.7 |  |  | 2.6 | 13.3 | 13.6 | 14.0 | set partner |  |
| 42 | Dreadmist Sandals (16704) | 8.2 |  |  | 4.7 | 12.9 | 13.2 | 13.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Grovekeeper Boots (280967) | 10.8 |  |  | 1.8 | 12.6 | 12.8 | 13.0 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 46 | The Postmaster's Treads (13391) | 9.5 |  |  | 2.4 | 11.9 | 12.1 | 12.3 | set partner |  |
| 50 | Grovekeeper Boots (273895) | 9.7 |  |  | 1.8 | 11.5 | 11.7 | 11.8 | unvalued: Grovekeeper (Restoration): 3 piece bonus not modelled |  |
| 51 | Stormcloth Boots (10039) | 10.8 |  |  |  | 10.8 | 11.0 | 11.3 | unvalued: set not in the sim |  |
| 54 | Feralheart Sandals (226781) | 7.6 |  |  | 3.0 | 10.6 | 10.8 | 11.0 | set partner |  |
| 56 | Devout Sandals (16691) | 4.8 |  |  | 4.7 | 9.5 | 9.6 | 9.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Wildheart Boots (16715) | 4.6 |  |  | 4.7 | 9.3 | 9.4 | 9.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Grovekeeper Treads (280990) | 8.1 |  |  |  | 8.1 | 7.5 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 76 | Grovekeeper Treads (273899) | 7.1 |  |  |  | 7.1 | 6.5 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 80 | Feralheart Walkers (226794) | 1.9 |  |  | 3.0 | 5.0 | 5.0 | 4.9 | set partner |  |
| 83 | Shadowcraft Boots (16711) | 3.0 |  |  |  | 3.0 | 2.8 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Feralheart Treads (226803) | 0.0 |  |  | 3.0 | 3.0 | 3.0 | 3.0 | set partner |  |
| 95 | Grovekeeper Sandals (280996) | 1.3 |  |  |  | 1.3 | 1.3 | 1.3 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 97 | Grovekeeper Sandals (273891) | 1.1 |  |  |  | 1.1 | 1.1 | 1.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 141 | Defias Enforcer's Prowlers (287021) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (34 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 23.2 |  |  |  | 23.2 | 22.6 | 11.8 | top, current | yes |
| 2 | Warden's Signet of Brilliance (275982) | 20.4 |  |  |  | 20.4 | 21.4 | 21.4 | top, current | yes |
| 3 | Rune Band of Wizardry (22339) | 20.3 |  |  |  | 20.3 | 19.9 | 11.0 | top, guide |  |
| 4 | Watcher's Signet of Brilliance (275977) | 18.8 |  |  |  | 18.8 | 19.8 | 19.7 | top |  |
| 5 | Songstone of Ironforge (12543) | 18.2 |  |  |  | 18.2 | 18.8 | 19.5 | top, guide |  |
| 6 | Channeler's Ring (272406) | 19.5 |  |  |  | 19.5 | 18.9 | 9.8 | top, guide |  |
| 7 | Don Julio's Band (19325) | 17.1 |  |  |  | 17.1 | 16.9 | 7.0 | top, guide |  |
| 8 | Don Mauricio's Band of Domination (22433) | 15.7 |  |  |  | 15.7 | 16.5 | 16.3 | top, guide |  |
| 9 | Maiden's Circle (13001) | 15.3 |  |  |  | 15.3 | 15.8 | 16.3 | top, guide |  |
| 10 | Ring of Violet Diamonds (278921) | 15.0 |  |  |  | 15.0 | 15.5 | 16.1 | top |  |
| 11 | Tracker's Signet of Brilliance (275973) | 14.9 |  |  |  | 14.9 | 15.7 | 15.4 | top |  |
| 12 | Gloomrunner's Ring (278426) | 15.2 |  |  |  | 15.2 | 14.0 | 0.0 | top |  |
| 13 | Don Rodrigo's Band (21563) | 14.3 |  |  |  | 14.3 | 15.1 | 14.9 | top |  |
| 14 | Dragonslayer's Signet (18403) | 14.3 |  |  |  | 14.3 | 15.1 | 14.6 | top |  |
| 15 | Jereman's Bauble (275738) | 13.6 |  |  |  | 13.6 | 14.0 | 14.4 | top, guide |  |
| 16 | Band of the Damned (276073) | 13.6 |  |  |  | 13.6 | 14.0 | 14.4 | top, guide |  |
| 17 | Initiate's Signet of Brilliance (275969) | 13.3 |  |  |  | 13.3 | 14.1 | 13.7 | top |  |
| 18 | The Postmaster's Seal (13392) | 10.7 |  |  | 2.4 | 13.1 | 13.4 | 13.8 | top, guide |  |
| 19 | Ring of Feral Hunger (279512) | 11.9 |  |  |  | 11.9 | 12.2 | 12.6 | top |  |
| 20 | Lorekeeper's Ring (19522) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 21 | Ring of Demonic Guile (18314) | 11.7 |  |  |  | 11.7 | 11.0 | 1.6 | top, guide |  |
| 22 | Blood of the Martyr (17045) | 11.1 |  |  |  | 11.1 | 11.4 | 11.7 | top |  |
| 23 | Deep Rooted Ring (19109) | 11.1 |  |  |  | 11.1 | 11.4 | 11.7 | top |  |
| 24 | Darkened Apotheosis Signet (280213) | 10.7 |  |  |  | 10.7 | 11.1 | 11.4 | top |  |
| 25 | Venomvessel Ring (280015) | 11.1 |  |  |  | 11.1 | 10.3 | 0.0 | top |  |
| 26 | Fordring's Seal (16058) | 10.4 |  |  |  | 10.4 | 10.7 | 11.1 | top |  |
| 27 | Astraea's Promise (278498) | 10.2 |  |  |  | 10.2 | 10.6 | 11.0 | top |  |
| 28 | Votive Ring (278519) | 10.3 |  |  |  | 10.3 | 10.6 | 10.9 | top |  |
| 29 | Lorekeeper's Ring (19523) | 9.5 |  |  |  | 9.5 | 9.8 | 10.2 | top |  |
| 30 | Warden's Signet of Resolve (275983) | 9.5 |  |  |  | 9.5 | 9.8 | 10.2 | top |  |
| 46 | Runed Ring of Intellect (862, suffix 214) | 7.8 |  |  |  | 7.8 | 8.0 | 8.1 | guide |  |
| 77 | Signet of the Soulless Rider (284102) | 5.1 |  |  |  | 5.1 | 4.7 | 0.0 | unvalued: set not in the sim |  |
| 115 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 161 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (64 of 119 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 7.0 | 15.1 |  |  | 22.1 | 22.7 | 22.1 | top, current | yes |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 19.3 |  |  | 19.3 | 19.3 | 19.3 | top, current | yes |
| 3 | Weakness Analyzer (272438) | 14.2 | 1.3 |  |  | 15.5 | 16.0 | 16.5 | top, guide |  |
| 4 | Blackhand's Breadth (13965) | 7.0 | 6.6 |  |  | 13.6 | 14.2 | 13.6 | top |  |
| 5 | Briarwood Reed (12930) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top, guide |  |
| 6 | Prism of Duality (278304) | 12.1 |  |  |  | 12.1 | 11.2 | 0.0 | top |  |
| 7 | Cleansed Vilebranch Icon (270276) | 9.8 |  |  |  | 9.8 | 10.3 | 10.3 | top, guide |  |
| 8 | Smolderweb's Eye (13213) | 10.1 |  |  |  | 10.1 | 9.3 | 0.0 | top, guide |  |
| 9 | Bolt's Charged Eyeball (280032) | 0.0 | 10.0 |  |  | 10.0 | 10.0 | 10.0 | top |  |
| 10 | Zarla's Snack Pouch (276744) | 8.7 |  |  |  | 8.7 | 9.0 | 9.3 | top, guide |  |
| 11 | Draconic Infused Emblem (22268) | 0.0 | 8.3 |  |  | 8.3 | 8.3 | 8.3 | top, guide |  |
| 12 | Barov Peasant Caller (14023) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 13 | Cleansed Vilebranch Medallion (270275) | 7.1 |  |  |  | 7.1 | 6.5 | 0.0 | top, guide |  |
| 14 | Infernal Lasso (219345) | 6.3 |  |  |  | 6.3 | 6.5 | 6.8 | top, guide: unmodelled use |  |
| 15 | Everlook Pathcarver (274759) | 0.0 | 6.6 |  |  | 6.6 | 6.6 | 6.6 | top |  |
| 16 | Smokey's Lighter (13171) | 0.0 | 6.2 |  |  | 6.2 | 6.2 | 6.2 | top |  |
| 17 | Royal Seal of Eldre'Thalas (18470) | 5.5 |  |  |  | 5.5 | 5.7 | 5.9 | top |  |
| 18 | Serenity Field (272439) | 5.5 | -0.0 |  |  | 5.5 | 5.7 | 5.9 | top |  |
| 19 | Everlook Delivery Bot (274760) | 0.0 | 5.9 |  |  | 5.9 | 5.9 | 5.9 | top |  |
| 20 | Uther's Strength (11302) | 4.7 |  |  |  | 4.7 | 4.9 | 5.1 | top |  |
| 21 | Cannonball Runner (13382) | 5.1 |  |  |  | 5.1 | 4.7 | 0.0 | top, unvalued: unmodelled use |  |
| 22 | Second Wind (11819) | 3.9 |  |  |  | 3.9 | 4.1 | 4.2 | top |  |
| 23 | Linken's Boomerang (11905) | 0.0 | 1.6 |  |  | 1.6 | 1.6 | 1.6 | top |  |
| 24 | Adaptive Combat Assistant (272437) | 0.0 | 1.5 |  |  | 1.5 | 1.5 | 1.5 | top |  |
| 25 | Scalding Flamehoof (280074) | 0.6 |  |  |  | 0.6 | 0.6 | 0.6 | top |  |
| 26 | Golden Banana (270226) | 0.0 | 0.2 |  |  | 0.2 | 0.2 | 0.2 | top |  |
| 27 | Thunderbrew's Boot Flask (744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 28 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 30 | Ankh of Life (1713) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, unvalued: unmodelled use |  |
| 31 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 32 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 34 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Burst of Knowledge (11832) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 43 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 45 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Alchemist's Stone (13503) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 47 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top, unvalued: unmodelled use |  |
| 55 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (43 of 881 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20069) | 85.8 |  |  |  | 85.8 | 89.2 | 90.7 | top, top two-hand, guide |  |
| 2 | Astralthorn Dagger (278454) | 81.3 |  |  |  | 81.3 | 84.0 | 87.4 | top, top one-hand |  |
| 3 | The Tangleclaw (278668) | 79.7 |  |  |  | 79.7 | 82.3 | 85.5 | top, top one-hand |  |
| 4 | Dream's Divide (279513) | 82.9 |  |  |  | 82.9 | 84.5 | 78.1 | top, top one-hand, current | yes |
| 5 | Soulrip Staff (278229) | 76.5 |  |  |  | 76.5 | 78.9 | 81.9 | top, top two-hand |  |
| 6 | Sageclaw (20070) | 76.3 |  |  |  | 76.3 | 79.2 | 81.4 | top, top one-hand, guide |  |
| 7 | Bandalar's Grasp (278209) | 74.1 |  |  |  | 74.1 | 76.5 | 79.5 | top, top one-hand |  |
| 8 | Headmaster's Charge (13937) | 70.9 | 2.6 |  |  | 73.5 | 75.8 | 78.7 | top, top two-hand, guide |  |
| 9 | Hand of Edward the Odd (2243) | 73.0 |  |  |  | 73.0 | 75.3 | 78.2 | top, top one-hand, guide |  |
| 10 | Nanaya's Control Spire (280023) | 68.5 |  |  |  | 68.5 | 70.7 | 73.3 | top, top two-hand, guide |  |
| 11 | Lord Valthalak's Staff of Command (22335) | 70.2 |  |  |  | 70.2 | 71.3 | 64.2 | top, top two-hand, guide |  |
| 12 | Rod of the Ogre Magi (18534) | 67.0 |  |  |  | 67.0 | 69.4 | 71.0 | top, top two-hand, guide |  |
| 13 | Staff of Sorrow (280082) | 69.6 |  |  |  | 69.6 | 70.2 | 58.2 | top, top two-hand, guide |  |
| 14 | Stoneflower Staff (18353) | 66.0 |  |  |  | 66.0 | 68.4 | 69.9 | top, top two-hand, guide |  |
| 15 | Witchblade (13964) | 63.8 |  |  |  | 63.8 | 65.9 | 68.5 | top, top one-hand, guide |  |
| 16 | Hand of the Zealous (276397) | 63.2 |  |  |  | 63.2 | 65.5 | 67.0 | top, top two-hand, guide |  |
| 17 | Crackling Staff (19102) | 62.3 |  |  |  | 62.3 | 64.3 | 66.5 | top, top two-hand, guide |  |
| 18 | Mastersmith's Hammer (18048) | 63.7 |  |  |  | 63.7 | 64.7 | 57.5 | top, top one-hand, guide |  |
| 19 | Grove Subjugator's Blade (287034) | 60.6 |  |  |  | 60.6 | 62.9 | 64.5 | top, top one-hand, guide |  |
| 20 | Trindlehaven Staff (13161) | 59.2 |  |  |  | 59.2 | 61.0 | 63.1 | top, top two-hand |  |
| 21 | Clever Expeditionary's Spellblade (271928) | 58.5 |  |  |  | 58.5 | 60.4 | 62.6 | top, top one-hand, guide |  |
| 22 | Kindling Stave (11750) | 56.2 |  |  |  | 56.2 | 58.3 | 59.6 | top, top two-hand |  |
| 23 | Wisepaw Totem (274420) | 55.7 |  |  |  | 55.7 | 57.4 | 59.4 | top, top two-hand |  |
| 24 | Dancing Sliver (15854) | 55.5 |  |  |  | 55.5 | 57.3 | 59.4 | top |  |
| 25 | Energetic Rod (18321) | 54.4 |  |  |  | 54.4 | 56.1 | 58.3 | top, top one-hand, guide |  |
| 26 | Spire of the Stoneshaper (12532) | 53.2 |  |  |  | 53.2 | 54.8 | 56.8 | unvalued: unmodelled use |  |
| 27 | Blade of Eternal Darkness (17780) | 48.8 | 4.3 |  |  | 53.2 | 54.8 | 56.8 | top one-hand, guide |  |
| 79 | Impervious Giant (11921) | 20.6 |  |  |  | 20.6 | 20.7 | 10.5 | guide |  |
| 84 | The Unstoppable Force (19323) | 14.0 |  |  |  | 14.0 | 15.2 | 14.0 | unvalued: unmodelled chance on hit |  |
| 104 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 2.6 | 2.6 | 2.6 | 2.6 | set partner |  |
| 116 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 123 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 124 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 126 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 128 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 136 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 142 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 147 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 156 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 162 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 172 | Fist of Stone (17733) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 174 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 175 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (31 of 725 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 22.8 |  |  |  | 22.8 | 23.6 | 24.5 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 18.0 |  |  |  | 18.0 | 18.5 | 19.1 | top, unvalued: unmodelled use |  |
| 3 | Spirit of Aquementas (11904) | 16.5 |  |  |  | 16.5 | 17.1 | 17.8 | top, guide |  |
| 4 | Obsidian Bauble (18316) | 16.8 |  |  |  | 16.8 | 17.5 | 17.6 | top, guide |  |
| 5 | Tome of Arcane Domination (19308) | 15.8 |  |  |  | 15.8 | 16.5 | 17.4 | top, guide |  |
| 6 | Tome of the Lost (22253) | 15.3 |  |  |  | 15.3 | 15.8 | 16.3 | top, guide |  |
| 7 | High Councillor's Scepter of Magic (15941, suffix 990400) | 15.0 |  |  |  | 15.0 | 15.5 | 16.1 | top |  |
| 8 | Master's Rod of Magic (15942, suffix 990400) | 15.0 |  |  |  | 15.0 | 15.5 | 16.1 | top |  |
| 9 | Eternal Rod of Magic (15989, suffix 990400) | 15.0 |  |  |  | 15.0 | 15.5 | 16.1 | top |  |
| 10 | Elegant Scepter of Magic (15940, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 11 | Bonecaster's Star of Magic (15986, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 12 | Astral Orb of Magic (15987, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 13 | Resplendent Orb of Magic (15988, suffix 990410) | 14.2 |  |  |  | 14.2 | 14.6 | 15.2 | top |  |
| 14 | Scepter of Interminable Focus (22329) | 13.4 |  |  |  | 13.4 | 13.6 | 8.2 | top, guide |  |
| 15 | Mystical Orb of Magic (15938, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 16 | Councillor's Scepter of Magic (15939, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 17 | Opulent Scepter of Magic (15984, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 18 | Arachnidian Branch of Magic (15985, suffix 990225) | 12.6 |  |  |  | 12.6 | 13.0 | 13.5 | top |  |
| 19 | Abjurer's Crystal of Magic (9944, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 20 | Duskwoven Branch of Magic (15936, suffix 990235) | 11.8 |  |  |  | 11.8 | 12.2 | 12.7 | top |  |
| 21 | Gossamer Rod of Magic (7557, suffix 990205) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 22 | Bloodwoven Rod of Magic (15982, suffix 990205) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 23 | Gaea's Scepter of Magic (15983, suffix 990205) | 11.0 |  |  |  | 11.0 | 11.4 | 11.8 | top |  |
| 24 | Drakestone of Arcane Wrath (10796, suffix 1813) | 10.7 |  |  |  | 10.7 | 11.2 | 11.8 | top |  |
| 25 | Glowing Black Orb (20694) | 11.1 |  |  |  | 11.1 | 11.4 | 11.7 | top |  |
| 26 | Despair's End (278405) | 10.8 |  |  |  | 10.8 | 11.1 | 11.3 | top |  |
| 32 | Milli's Lexicon (18536) | 8.7 |  |  |  | 8.7 | 9.0 | 9.3 | guide |  |
| 37 | Penelope's Rose (15805) | 7.3 |  |  |  | 7.3 | 7.5 | 7.6 | guide |  |
| 48 | Book of the Dead (13353) | 2.4 |  |  |  | 2.4 | 2.4 | 2.3 | unvalued: unmodelled use |  |
| 58 | Lapidis Tankard of Tidesippe (4696) | 0.8 |  |  |  | 0.8 | 0.8 | 0.8 | guide: unmodelled use |  |
| 66 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (11 of 11 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Moon (23197) | 0.0 | 3.5 |  |  | 3.5 | 3.5 | 3.5 | top, current | yes |
| 2 | Swarming Idol (272430) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | top, guide |  |
| 3 | Idol of Ferocity (22397) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Idol of Rejuvenation (22398) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Idol of Brutality (23198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Howling Idol (272427) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 7 | Enraged Idol (272428) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Idol of Synthesis (272429) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 9 | Idol of the Wild Court (278460) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Idol of Swiftness (279250) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |
| 11 | Idol of the Ursine Twins (279251) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | top |  |


# Shortlist: balance

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `a6fdb3822e31b618a6d8`, in 37s. Each slot keeps the top 25 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.4% (above 16% spell hit).

Final set: spell hit 16.4% (above 16% spell hit).

Weights per point (the six largest):

- current: Crit 7.6418, Hit 3.0615, SpellPenetration 1.5509, SpellPower 0.8489, SpellDamage 0.8489, SpellHaste 0.7860
- below 16% spell hit: Hit 10.0501, Crit 7.9677, SpellPenetration 1.4949, SpellHaste 1.3935, SpellPower 0.8216, SpellDamage 0.8216
- above 16% spell hit: Crit 7.5839, SpellPenetration 1.5678, SpellPower 0.8541, SpellDamage 0.8541, ArcanePower 0.5646, SpellHaste 0.4590

## head (46 of 1250 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Starsong Circlet (278457) | 40.0 |  |  |  | 40.0 | 52.0 | 35.0 | top, current | yes |
| 2 | Crown of the Hollow Queen (278615) | 35.3 |  |  |  | 35.3 | 41.9 | 32.8 | top |  |
| 3 | Spellweaver's Turban (22267) | 31.1 |  |  |  | 31.1 | 37.2 | 28.2 | top, guide |  |
| 4 | Grovekeeper Cowl (280998) | 22.7 |  |  | 7.1 | 29.8 | 37.0 | 27.3 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Feralheart Cowl (226773) | 32.7 |  |  | 3.3 | 36.1 | 36.3 | 36.5 | top, guide |  |
| 6 | Tempestwing Circlet (278280) | 33.1 |  |  |  | 33.1 | 34.0 | 33.7 | top |  |
| 7 | Circlet of Preserved Moments (278940) | 28.9 |  |  |  | 28.9 | 29.0 | 29.6 | top |  |
| 8 | Hood of Twisted Renewal (278247) | 27.5 |  |  |  | 27.5 | 28.6 | 27.9 | top |  |
| 9 | Master's Hat of Magic (10250, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top, guide |  |
| 10 | Adventurer's Bandana of Magic (10261, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 11 | Eternal Crown of Magic (14332, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 12 | Supreme Crown of Magic (15439, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 13 | Mask of the Unforgiven (13404) | 13.8 |  |  |  | 13.8 | 28.1 | 7.6 | top, guide |  |
| 14 | Crimson Felt Hat (18727) | 27.2 |  |  |  | 27.2 | 26.7 | 27.5 | top, guide |  |
| 15 | High Councillor's Circlet of Magic (10139, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 16 | Mighty Helmet of Magic (10150, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 17 | Nightshade Helmet of Magic (10226, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 18 | Celestial Crown of Magic (14312, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 19 | Resplendent Circlet of Magic (14322, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 20 | Grand Crown of Magic (15193, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 21 | Elegant Circlet of Magic (10219, suffix 990537) | 25.5 |  |  |  | 25.5 | 24.6 | 25.6 | top |  |
| 22 | Bonecaster's Crown of Magic (14307, suffix 990537) | 25.5 |  |  |  | 25.5 | 24.6 | 25.6 | top |  |
| 23 | Peerless Headband of Magic (15430, suffix 990537) | 25.5 |  |  |  | 25.5 | 24.6 | 25.6 | top |  |
| 24 | Living Crown (252561) | 24.2 |  |  |  | 24.2 | 24.2 | 24.8 | top, guide |  |
| 25 | Councillor's Circlet of Magic (10097, suffix 990527) | 24.6 |  |  |  | 24.6 | 23.8 | 24.8 | top |  |
| 26 | Wanderer's Hat of Magic (10111, suffix 990527) | 24.6 |  |  |  | 24.6 | 23.8 | 24.8 | top |  |
| 27 | Praetorian Coif of Magic (15185, suffix 990527) | 24.6 |  |  |  | 24.6 | 23.8 | 24.8 | top |  |
| 32 | Feralheart Headdress (226786) | 19.8 |  |  | 3.3 | 23.2 | 23.8 | 23.5 | set partner |  |
| 36 | Soothsayer's Headdress (17740) | 22.0 |  |  |  | 22.0 | 21.9 | 22.5 | guide |  |
| 37 | Helm of the New Moon (22407) | 21.9 |  |  |  | 21.9 | 21.7 | 22.3 | guide |  |
| 42 | Ragnar's Favorite Hat (270123) | 18.5 |  |  |  | 18.5 | 21.5 | 17.1 | guide |  |
| 43 | Dreadmist Mask (16698) | 15.7 |  |  | 5.1 | 20.8 | 21.2 | 21.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Magister's Crown (16686) | 14.3 |  |  | 5.1 | 19.4 | 20.1 | 20.1 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | The Postmaster's Band (13390) | 16.9 |  |  | 2.5 | 19.4 | 19.9 | 20.1 | set partner |  |
| 60 | Devout Crown (16693) | 10.0 |  |  | 5.1 | 15.1 | 15.7 | 15.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Grovekeeper Cover (280977) | 12.5 |  |  | 1.9 | 14.4 | 14.7 | 14.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 68 | Feralheart Cap (226792) | 9.9 |  |  | 3.3 | 13.3 | 14.1 | 13.5 | set partner |  |
| 72 | Wildheart Cowl (16720) | 7.6 |  |  | 5.1 | 12.7 | 13.2 | 13.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 90 | Stormrage Cover (16900) | 5.3 |  |  |  | 5.3 | 6.4 | 5.9 | unvalued: Stormrage Raiment: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 94 | Grovekeeper Antlers (280992) | 3.3 |  |  |  | 3.3 | 4.0 | 3.7 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 96 | Feralheart Faceguard (226801) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 112 | Shadowcraft Cap (16707) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 117 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 120 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 128 | Grovekeeper Headdress (280986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 131 | Defias Enforcer's Mask (287019) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (36 of 622 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 27.3 |  |  |  | 27.3 | 34.4 | 24.2 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 25.0 |  |  |  | 25.0 | 24.8 | 25.1 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 12.0 |  |  |  | 12.0 | 19.0 | 9.2 | top, guide |  |
| 4 | Orb of the Darkmoon (19426) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top, guide |  |
| 5 | Onyxia Tooth Pendant (18404) | 10.7 |  |  |  | 10.7 | 18.0 | 7.6 | top |  |
| 6 | Hunter's Trophy (278980) | 4.9 |  |  |  | 4.9 | 16.1 | 0.0 | top |  |
| 7 | Whisperchain Amulet (278453) | 14.4 |  |  |  | 14.4 | 14.5 | 14.4 | top |  |
| 8 | Star of Mystaria (12103) | 5.2 |  |  |  | 5.2 | 14.5 | 1.3 | top, guide |  |
| 9 | Skywarden Pendant (278298) | 6.9 |  |  |  | 6.9 | 14.0 | 3.8 | top |  |
| 10 | Beads of Ogre Mojo (22149) | 13.0 |  |  |  | 13.0 | 13.1 | 13.3 | top |  |
| 11 | Horn of Ve'han (275736) | 4.0 |  |  |  | 4.0 | 13.1 | 0.0 | top |  |
| 12 | Umbrinoth's Heart (278913) | 12.7 |  |  |  | 12.7 | 12.7 | 13.0 | top |  |
| 13 | Lady Maye's Pendant (14558) | 12.5 |  |  |  | 12.5 | 12.8 | 12.9 | top, guide |  |
| 14 | Emberfury Talisman (12929) | 12.7 |  |  |  | 12.7 | 12.9 | 12.7 | top, guide |  |
| 15 | Archlight Talisman (15856) | 11.8 |  |  |  | 11.8 | 11.8 | 12.1 | top |  |
| 16 | Locket of Forbidden Love (279498) | 11.5 |  |  |  | 11.5 | 12.0 | 11.4 | top |  |
| 17 | Illegible Dogtags (274384) | 11.7 |  |  |  | 11.7 | 11.5 | 11.8 | top |  |
| 18 | Demon Worshipper's Necklace (287035) | 11.5 |  |  |  | 11.5 | 11.6 | 11.8 | top |  |
| 19 | Museum Keeper's Chain (281636) | 11.0 |  |  |  | 11.0 | 11.0 | 11.3 | top |  |
| 20 | Tempest Talisman (18317) | 10.4 |  |  |  | 10.4 | 10.8 | 10.4 | top |  |
| 21 | Eskhandar's Collar (18205) | 7.6 |  |  | 2.7 | 10.3 | 10.6 | 10.3 | top |  |
| 22 | Frost's Whisper Pendant (281281) | 10.2 |  |  |  | 10.2 | 9.9 | 10.2 | top |  |
| 23 | Everstaring Abomination Eye (284097) | 3.1 |  |  |  | 3.1 | 10.1 | 0.0 | top |  |
| 24 | Beads of Ogre Might (22150) | 3.1 |  |  |  | 3.1 | 10.1 | 0.0 | top |  |
| 25 | Pendant of Celerity (22340) | 3.1 |  |  |  | 3.1 | 10.1 | 0.0 | top |  |
| 26 | Sentimental Locket (276740) | 3.1 |  |  |  | 3.1 | 10.1 | 0.0 | top |  |
| 27 | Seed of Unreason (278271) | 9.1 |  |  |  | 9.1 | 9.8 | 9.3 | top |  |
| 28 | Animated Chain Necklace (18723) | 9.4 |  |  |  | 9.4 | 9.1 | 9.4 | top |  |
| 29 | Braided Seer Stones (282019) | 8.5 |  |  |  | 8.5 | 8.3 | 8.6 | top |  |
| 30 | Jeweled Amulet of Cainwyn (1443) | 8.1 |  |  |  | 8.1 | 8.5 | 8.5 | top |  |
| 31 | High Order Pendant (281286) | 7.8 |  |  |  | 7.8 | 7.9 | 8.0 | top |  |
| 32 | Mark of Fordring (15411) | 7.6 |  |  |  | 7.6 | 8.0 | 7.6 | top |  |
| 34 | Elder Magus Pendant (18397) | 7.6 |  |  |  | 7.6 | 7.8 | 7.9 | top |  |
| 35 | Feardred's Cleansed Amulet (259892) | 7.7 |  |  |  | 7.7 | 7.4 | 7.7 | top |  |
| 73 | Lei of Lilies (1315) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: unmodelled use |  |
| 74 | Lady Alizabeth's Pendant (13002) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | guide |  |

## shoulder (46 of 1110 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Auroral Epaulets (278607) | 30.1 |  |  |  | 30.1 | 44.5 | 24.1 | top, guide |  |
| 2 | Deepburn Mantle (278946) | 34.3 |  |  |  | 34.3 | 44.4 | 29.8 | top, current | yes |
| 3 | Dreamless Sky Epaulets (278441) | 25.2 |  |  |  | 25.2 | 35.1 | 21.5 | top |  |
| 4 | Mantle of Malignant Ascension (279482) | 33.2 |  |  |  | 33.2 | 33.3 | 33.6 | top |  |
| 5 | Grovekeeper Shoulderpads (280999) | 24.3 |  |  | 7.1 | 31.4 | 31.3 | 31.9 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Feralheart Spaulders (226778) | 21.2 |  |  | 3.3 | 24.5 | 31.4 | 21.8 | top, guide |  |
| 7 | Grovekeeper Shoulderpads (273886) | 21.4 |  |  | 7.1 | 28.5 | 28.4 | 29.0 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Ironfeather Shoulders (15067) | 16.1 |  |  | 8.5 | 24.5 | 24.8 | 25.1 | top, guide |  |
| 9 | Mantle of the Timbermaw (19050) | 24.2 |  |  |  | 24.2 | 24.5 | 24.5 | top, guide |  |
| 10 | Argent Shoulders (19059) | 21.3 |  |  |  | 21.3 | 20.6 | 21.4 | top, guide |  |
| 11 | Master's Mantle of Magic (10253, suffix 990447) | 21.2 |  |  |  | 21.2 | 20.5 | 21.4 | top |  |
| 12 | Adventurer's Shoulders of Magic (10263, suffix 990447) | 21.2 |  |  |  | 21.2 | 20.5 | 21.4 | top |  |
| 13 | Eternal Spaulders of Magic (14335, suffix 990447) | 21.2 |  |  |  | 21.2 | 20.5 | 21.4 | top |  |
| 14 | Supreme Shoulders of Magic (15441, suffix 990447) | 21.2 |  |  |  | 21.2 | 20.5 | 21.4 | top |  |
| 15 | Spritewing Mantle (278263) | 20.4 |  |  |  | 20.4 | 21.3 | 21.0 | top |  |
| 16 | Burial Shawl (18681) | 19.6 |  |  |  | 19.6 | 19.6 | 20.1 | top, guide |  |
| 17 | High Councillor's Mantle of Magic (10142, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 18 | Mighty Spaulders of Magic (10153, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 19 | Elegant Mantle of Magic (10210, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 20 | Nightshade Spaulders of Magic (10228, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 21 | Resplendent Epaulets of Magic (14325, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 22 | Sunken Spaulders (278442) | 18.0 |  |  |  | 18.0 | 18.9 | 18.5 | top |  |
| 23 | Celestial Pauldrons of Magic (14316, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 24 | Peerless Shoulders of Magic (15432, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 25 | Grand Shoulders of Magic (15693, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 31 | Dreadmist Mantle (16701) | 11.8 |  |  | 5.1 | 16.9 | 17.1 | 17.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Halycon's Muzzle (13961) | 15.9 |  |  |  | 15.9 | 16.1 | 16.4 | guide |  |
| 42 | Highlander's Epaulets (20061) | 13.1 |  |  | 2.7 | 15.7 | 16.0 | 16.2 | set partner |  |
| 43 | Magister's Mantle (16689) | 10.4 |  |  | 5.1 | 15.5 | 16.0 | 16.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Theramore Shoulders (271954) | 14.6 |  |  |  | 14.6 | 15.2 | 15.3 | guide |  |
| 47 | Truestrike Shoulders (12927) | 4.6 |  |  |  | 4.6 | 15.1 | 0.0 | guide |  |
| 49 | Wildheart Spaulders (16718) | 8.9 |  |  | 5.1 | 14.0 | 14.4 | 14.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Grovekeeper Pauldrons (280976) | 10.9 |  |  | 1.9 | 12.9 | 13.1 | 13.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 60 | Devout Mantle (16695) | 6.9 |  |  | 5.1 | 12.0 | 12.6 | 12.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 62 | Feralheart Mantle (226785) | 8.1 |  |  | 3.3 | 11.5 | 11.7 | 11.8 | set partner |  |
| 65 | Grovekeeper Pauldrons (273894) | 8.9 |  |  | 1.9 | 10.8 | 11.0 | 11.1 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 70 | Feralheart Epaulets (226790) | 5.6 |  |  | 3.3 | 8.9 | 9.5 | 9.2 | set partner |  |
| 76 | Stormshroud Shoulders (15058) | 7.6 |  |  |  | 7.6 | 8.0 | 7.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 82 | Defias Enforcer's Shoulderpads (276741) | 3.8 |  |  |  | 3.8 | 4.0 | 3.8 | unvalued: set not in the sim |  |
| 85 | Feralheart Pauldrons (226798) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 91 | Grovekeeper Mantle (280993) | 2.3 |  |  |  | 2.3 | 2.8 | 2.6 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 93 | Grovekeeper Mantle (273890) | 2.0 |  |  |  | 2.0 | 2.4 | 2.2 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 96 | Shadowcraft Spaulders (16708) | 0.6 |  |  |  | 0.6 | 2.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 123 | Grovekeeper Spaulders (273898) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 125 | Grovekeeper Spaulders (280987) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## back (31 of 1472 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 24.4 |  |  |  | 24.4 | 30.7 | 21.5 | top, current | yes |
| 2 | Astral Veil (278539) | 21.1 |  |  |  | 21.1 | 28.6 | 18.1 | top |  |
| 3 | Arcanoweave Cloak (272411) | 18.0 |  |  |  | 18.0 | 24.8 | 15.2 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 20.9 |  |  |  | 20.9 | 21.0 | 21.2 | top |  |
| 5 | Eskhandar's Pelt (18204) | 10.7 |  |  | 2.7 | 13.4 | 20.7 | 10.3 | top |  |
| 6 | Master's Cloak of Magic (10249, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top, guide |  |
| 7 | Adventurer's Cape of Magic (10258, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 8 | Masterwork Cape of Magic (10267, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 9 | Supreme Cape of Magic (15437, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 10 | Hide of the Wild (18510) | 13.5 |  |  |  | 13.5 | 13.5 | 13.8 | top, guide |  |
| 11 | High Councillor's Cloak of Magic (10138, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 12 | Mighty Cloak of Magic (10148, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 13 | Mercurial Cloak of Magic (10159, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 14 | Elegant Cloak of Magic (10212, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 15 | Nightshade Cloak of Magic (10224, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 16 | Eternal Cloak of Magic (14331, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 17 | Magnificent Cloak of Magic (15671, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 18 | Triumphant Cloak of Magic (15681, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 19 | Spritecaster Cape (11623) | 12.9 |  |  |  | 12.9 | 12.7 | 13.1 | top, guide |  |
| 20 | Omenfur Pelt (278962) | 4.0 |  |  |  | 4.0 | 13.1 | 0.0 | top |  |
| 21 | Amplifying Cloak (18350) | 12.8 |  |  |  | 12.8 | 12.4 | 12.9 | top, guide |  |
| 22 | Cloak of Earth and Sky (279270) | 12.8 |  |  |  | 12.8 | 12.4 | 12.9 | top, guide |  |
| 23 | Councillor's Cloak of Magic (10098, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 26 | Engraved Cape of Magic (10231, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 27 | Celestial Cape of Magic (14313, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 29 | Grand Cloak of Magic (15190, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 31 | Impenetrable Cloak of Magic (15661, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 32 | Cloak of Wild Majesty (280205) | 12.0 |  |  |  | 12.0 | 12.6 | 11.9 | top |  |
| 33 | Shroud of the Exile (15421) | 11.9 |  |  |  | 11.9 | 11.9 | 12.1 | guide |  |
| 42 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.4 | 11.9 | guide |  |
| 53 | Cloak of the Cosmos (18389) | 8.2 |  |  |  | 8.2 | 8.5 | 8.6 | guide |  |

## chest (46 of 1836 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 33.6 |  |  |  | 33.6 | 47.1 | 27.9 | top |  |
| 2 | Starshaper Vestments (278307) | 41.7 |  |  |  | 41.7 | 41.7 | 42.2 | top, current | yes |
| 3 | Grovekeeper Vest (281000) | 23.3 |  |  | 7.1 | 30.4 | 39.6 | 26.9 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Feralheart Vest (226776) | 34.3 |  |  | 3.3 | 37.7 | 37.2 | 38.3 | top, guide |  |
| 5 | Vest of Unshackled Beasts (278541) | 37.0 |  |  |  | 37.0 | 36.7 | 37.7 | top |  |
| 6 | Robes of Dark Summons (280057) | 23.3 |  |  |  | 23.3 | 35.3 | 17.9 | top, guide |  |
| 7 | Darlissa's Embrace (278964) | 34.8 |  |  |  | 34.8 | 33.6 | 35.0 | top |  |
| 8 | Alanna's Embrace (13314) | 30.6 |  |  |  | 30.6 | 30.3 | 31.2 | top, guide |  |
| 9 | Master's Vest of Magic (10246, suffix 990589) | 28.9 |  |  |  | 28.9 | 27.9 | 29.0 | top, guide |  |
| 10 | Master's Robe of Magic (10254, suffix 990589) | 28.9 |  |  |  | 28.9 | 27.9 | 29.0 | top |  |
| 11 | Adventurer's Tunic of Magic (10264, suffix 990589) | 28.9 |  |  |  | 28.9 | 27.9 | 29.0 | top |  |
| 12 | Eternal Chestguard of Magic (14328, suffix 990589) | 28.9 |  |  |  | 28.9 | 27.9 | 29.0 | top |  |
| 13 | Eternal Wraps of Magic (14336, suffix 990589) | 28.9 |  |  |  | 28.9 | 27.9 | 29.0 | top |  |
| 14 | Supreme Breastplate of Magic (15442, suffix 990589) | 28.9 |  |  |  | 28.9 | 27.9 | 29.0 | top |  |
| 15 | Ironfeather Breastplate (15066) | 19.9 |  |  | 8.5 | 28.4 | 28.2 | 28.8 | top, guide |  |
| 16 | High Councillor's Tunic of Magic (10135, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 17 | High Councillor's Robe of Magic (10143, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 18 | Mighty Tunic of Magic (10151, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 19 | Nightshade Tunic of Magic (10220, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 20 | Resplendent Tunic of Magic (14318, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 21 | Resplendent Robes of Magic (14326, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 22 | Elegant Robes of Magic (10215, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 23 | Elegant Tunic of Magic (10218, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 24 | Celestial Tunic of Magic (14308, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 25 | Celestial Silk Robes of Magic (14317, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 26 | Grand Breastplate of Magic (15195, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 27 | Peerless Armor of Magic (15433, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 33 | Robe of Everlasting Night (18385) | 25.1 |  |  |  | 25.1 | 24.8 | 25.5 | guide |  |
| 46 | Fernpulse Jerkin (15786) | 23.4 |  |  |  | 23.4 | 22.9 | 23.7 | guide |  |
| 47 | Chestplate of Tranquility (18373) | 22.8 |  |  |  | 22.8 | 22.9 | 23.4 | guide |  |
| 51 | Tunic of the Crescent Moon (22409) | 22.4 |  |  |  | 22.4 | 22.7 | 22.7 | guide |  |
| 59 | The Postmaster's Tunic (13388) | 18.6 |  |  | 2.5 | 21.2 | 21.3 | 21.7 | set partner |  |
| 64 | Magister's Robes (16688) | 14.8 |  |  | 5.1 | 19.9 | 20.5 | 20.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Feralheart Embrace (226783) | 12.9 |  |  | 3.3 | 16.2 | 16.4 | 16.6 | set partner |  |
| 78 | Grovekeeper Chestguard (280974) | 13.9 |  |  | 1.9 | 15.8 | 16.2 | 16.4 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 82 | Stormshroud Armor (15056) | 15.3 |  |  |  | 15.3 | 15.9 | 15.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 84 | Devout Robe (16690) | 10.0 |  |  | 5.1 | 15.1 | 15.7 | 15.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Dreadmist Robe (16700) | 8.2 |  |  | 5.1 | 13.2 | 13.8 | 13.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Feralheart Tunic (226795) | 9.7 |  |  | 3.3 | 13.0 | 13.7 | 13.2 | set partner |  |
| 95 | Wildheart Vest (16706) | 6.8 |  |  | 5.1 | 11.9 | 12.4 | 12.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 108 | Shadowcraft Tunic (16721) | 2.5 |  |  |  | 2.5 | 8.1 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 122 | Feralheart Armor (226804) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 123 | Grovekeeper Leathers (280994) | 2.5 |  |  |  | 2.5 | 3.0 | 2.8 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 165 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 170 | Grovekeeper Armor (280988) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 172 | Defias Enforcer's Chest (287020) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (42 of 956 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonwake Bands (278210) | 15.9 |  |  |  | 15.9 | 22.4 | 12.9 | top |  |
| 2 | Dreamsap Wristguards (278542) | 14.9 |  |  |  | 14.9 | 21.9 | 12.2 | top |  |
| 3 | Dryad's Wrist Bindings (19595) | 20.0 |  |  |  | 20.0 | 19.7 | 20.3 | top, current | yes |
| 4 | Dryad's Wrist Bindings (19596) | 18.0 |  |  |  | 18.0 | 17.6 | 18.2 | top |  |
| 5 | Bracers of the Unmade King (280208) | 17.5 |  |  |  | 17.5 | 17.3 | 17.9 | top |  |
| 6 | High Councillor's Bracers of Magic (10136, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 7 | Mighty Armsplints of Magic (10147, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top, guide |  |
| 8 | Master's Bracers of Magic (10248, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top, guide |  |
| 9 | Adventurer's Bracers of Magic (10256, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 10 | Eternal Bindings of Magic (14330, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 11 | Supreme Bracers of Magic (15436, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 12 | Nightwarden Bindings (278977) | 4.6 |  |  |  | 4.6 | 15.1 | 0.0 | top |  |
| 13 | Elegant Bracers of Magic (10213, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 14 | Nightshade Armguards of Magic (10223, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 15 | Resplendent Bracelets of Magic (14320, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 16 | Grand Armguards of Magic (15188, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 17 | Councillor's Cuffs of Magic (10096, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 18 | Wanderer's Bracers of Magic (10107, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 19 | Mystical Bracers of Magic (10173, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 20 | Cinderhide Armsplints of Magic (11764, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 21 | Bonecaster's Bindings of Magic (14301, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 22 | Celestial Bindings of Magic (14311, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 23 | Peerless Bracers of Magic (15425, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 24 | Feralheart Wraps (226775) | 8.6 |  |  | 3.3 | 12.0 | 12.1 | 12.3 | top, guide |  |
| 25 | Sublime Wristguards (18497) | 11.9 |  |  |  | 11.9 | 11.9 | 12.1 | top, guide |  |
| 26 | Shackles of Lost Sisters (278505) | 11.9 |  |  |  | 11.9 | 11.6 | 12.0 | top |  |
| 29 | Arachnidian Bracelets of Magic (14291, suffix 990205) | 11.9 |  |  |  | 11.9 | 11.5 | 12.0 | top |  |
| 32 | Darkwater Bracers of Arcane Wrath (10800, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.3 | 11.9 | guide |  |
| 34 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.3 | 11.9 | guide |  |
| 36 | Dreadmist Bracers (16703) | 6.1 |  |  | 5.1 | 11.2 | 11.4 | 11.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Runecloth Cuffs (254123) | 11.0 |  |  |  | 11.0 | 11.0 | 11.3 | guide |  |
| 38 | Magister's Bindings (16683) | 5.3 |  |  | 5.1 | 10.4 | 10.7 | 10.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Wildheart Bracers (16714) | 5.0 |  |  | 5.1 | 10.1 | 10.5 | 10.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Runic Leather Bracers (15092) | 10.1 |  |  |  | 10.1 | 10.2 | 10.4 | guide |  |
| 42 | Feralheart Bindings (226782) | 6.6 |  |  | 3.3 | 9.9 | 10.1 | 10.2 | set partner |  |
| 43 | Blackmist Armguards (12966) | 3.1 |  |  |  | 3.1 | 10.1 | 0.0 | guide |  |
| 46 | Devout Bracers (16697) | 4.8 |  |  | 5.1 | 9.9 | 10.0 | 10.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 58 | Sacred Bangle (260183) | 6.8 |  |  |  | 6.8 | 6.6 | 6.9 | guide |  |
| 64 | Feralheart Bands (226788) | 1.5 |  |  | 3.3 | 4.8 | 5.1 | 5.0 | set partner |  |
| 68 | Feralheart Wristguards (226796) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 87 | Shadowcraft Bracers (16710) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 89 | Malefic Bracers (18700) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## hands (43 of 1170 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Songwood Grasps (278941) | 24.7 |  |  |  | 24.7 | 38.5 | 18.9 | top |  |
| 2 | Gloves of Distant Self (278971) | 35.3 |  |  |  | 35.3 | 35.7 | 35.7 | top, current | yes |
| 3 | Grips of Influence (278552) | 30.0 |  |  |  | 30.0 | 29.5 | 30.5 | top |  |
| 4 | Grovekeeper Grips (281003) | 22.2 |  |  | 7.1 | 29.2 | 29.2 | 29.7 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 5 | Grovekeeper Grips (273885) | 19.3 |  |  | 7.1 | 26.4 | 26.3 | 26.8 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 6 | Gloves of Unbound Thought (279485) | 26.2 |  |  |  | 26.2 | 26.7 | 26.7 | top |  |
| 7 | Sandworm Skin Gloves (20716) | 23.7 |  |  |  | 23.7 | 23.2 | 24.0 | top |  |
| 8 | Feralheart Hands (226777) | 18.3 |  |  | 3.3 | 21.6 | 21.6 | 22.0 | top, guide |  |
| 9 | Hands of Power (13253) | 21.0 |  |  |  | 21.0 | 20.7 | 21.4 | top, guide |  |
| 10 | Master's Gloves of Magic (10251, suffix 990447) | 21.2 |  |  |  | 21.2 | 20.5 | 21.4 | top, guide |  |
| 11 | Adventurer's Gloves of Magic (10260, suffix 990447) | 21.2 |  |  |  | 21.2 | 20.5 | 21.4 | top |  |
| 12 | Eternal Gloves of Magic (14333, suffix 990447) | 21.2 |  |  |  | 21.2 | 20.5 | 21.4 | top |  |
| 13 | Supreme Gloves of Magic (15438, suffix 990447) | 21.2 |  |  |  | 21.2 | 20.5 | 21.4 | top, guide |  |
| 14 | High Councillor's Gloves of Magic (10140, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 15 | Mighty Gauntlets of Magic (10149, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 16 | Resplendent Gauntlets of Magic (14323, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 17 | Grand Gauntlets of Magic (15192, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 18 | Compound Gloves (287018) | 12.4 |  |  |  | 12.4 | 19.1 | 9.4 | top, guide |  |
| 19 | Gloves of Flourishing Grace (278407) | 18.4 |  |  |  | 18.4 | 19.0 | 18.7 | top |  |
| 20 | Grovekeeper Handguards (280965) | 16.3 |  |  | 1.9 | 18.2 | 18.9 | 18.5 | top, unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 21 | Elegant Gloves of Magic (10214, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 22 | Nightshade Gloves of Magic (10225, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 23 | Celestial Handwraps of Magic (14314, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 24 | Peerless Gloves of Magic (15429, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 25 | Earth Warder's Gloves (21318) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 26 | Hands of the Ancestors (278947) | 18.0 |  |  |  | 18.0 | 18.0 | 18.4 | top |  |
| 27 | Stormshroud Gloves (21278) | 10.7 |  |  |  | 10.7 | 18.0 | 7.6 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 31 | Slaghide Gauntlets of Arcane Wrath (13258, suffix 1820) | 17.4 |  |  |  | 17.4 | 16.6 | 17.5 | guide |  |
| 36 | Dreadmist Wraps (16705) | 4.6 |  |  | 5.1 | 9.7 | 17.0 | 6.8 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Grovekeeper Handguards (273893) | 14.1 |  |  | 1.9 | 16.0 | 16.6 | 16.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 43 | Withering Grips (280064) | 15.6 |  |  |  | 15.6 | 15.5 | 15.9 | guide |  |
| 48 | Magister's Gloves (16684) | 8.3 |  |  | 5.1 | 13.4 | 13.7 | 13.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Ogreseer Fists (11665) | 12.7 |  |  |  | 12.7 | 12.7 | 13.0 | guide |  |
| 54 | Feralheart Gauntlets (226784) | 8.7 |  |  | 3.3 | 12.0 | 12.1 | 12.3 | set partner |  |
| 58 | Devout Gloves (16692) | 6.0 |  |  | 5.1 | 11.1 | 11.3 | 11.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Wildheart Gloves (16717) | 5.0 |  |  | 5.1 | 10.1 | 10.2 | 10.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 84 | Feralheart Fists (226793) | 1.7 |  |  | 3.3 | 5.0 | 5.3 | 5.2 | set partner |  |
| 88 | Feralheart Grips (226802) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 91 | Grovekeeper Mitts (280997) | 2.1 |  |  |  | 2.1 | 2.6 | 2.4 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 98 | Grovekeeper Mitts (273889) | 1.8 |  |  |  | 1.8 | 2.2 | 2.1 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 115 | Shadowcraft Gloves (16712) | 0.1 |  |  |  | 0.1 | 0.0 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 134 | Grovekeeper Gauntlets (273897) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 138 | Grovekeeper Gauntlets (280991) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## waist (40 of 966 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildkeeper's Cord (278204) | 20.1 |  |  |  | 20.1 | 30.5 | 15.8 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 27.3 |  |  |  | 27.3 | 27.6 | 27.6 | top, guide |  |
| 3 | Webwoven Sash (278659) | 16.7 |  |  |  | 16.7 | 23.9 | 14.1 | top |  |
| 4 | Cincture of Possession (278428) | 23.1 |  |  |  | 23.1 | 23.0 | 23.6 | top |  |
| 5 | Highlander's Cloth Girdle (20047) | 20.5 |  |  | 2.7 | 23.2 | 23.3 | 23.3 | top |  |
| 6 | Feralheart Sash (226772) | 19.3 |  |  | 3.3 | 22.6 | 23.1 | 22.9 | top, guide |  |
| 7 | Ban'thok Sash (11662) | 14.9 |  |  |  | 14.9 | 21.9 | 12.1 | top, guide |  |
| 8 | Moonsplitter Cord (278308) | 12.8 |  |  |  | 12.8 | 20.6 | 10.0 | top |  |
| 9 | Belt of Restorative Gales (278272) | 19.5 |  |  |  | 19.5 | 19.5 | 20.0 | top |  |
| 10 | High Councillor's Sash of Magic (10144, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 11 | Master's Belt of Magic (10255, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top, guide |  |
| 12 | Adventurer's Belt of Magic (10259, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 13 | Eternal Cord of Magic (14337, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 14 | Supreme Sash of Magic (15434, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 15 | Mighty Girdle of Magic (10145, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 16 | Elegant Belt of Magic (10216, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 17 | Nightshade Girdle of Magic (10221, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 18 | Resplendent Belt of Magic (14327, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 19 | Elunite Cord (272401) | 17.5 |  |  |  | 17.5 | 17.9 | 18.1 | top, guide |  |
| 20 | Bonecaster's Belt of Magic (14304, suffix 990428) | 17.8 |  |  |  | 17.8 | 17.3 | 17.9 | top |  |
| 21 | Celestial Belt of Magic (14309, suffix 990428) | 17.8 |  |  |  | 17.8 | 17.3 | 17.9 | top |  |
| 22 | Grand Belt of Magic (15191, suffix 990428) | 17.8 |  |  |  | 17.8 | 17.3 | 17.9 | top |  |
| 23 | Peerless Belt of Magic (15428, suffix 990428) | 17.8 |  |  |  | 17.8 | 17.3 | 17.9 | top |  |
| 24 | Stormpike Cloth Girdle (19094) | 16.9 |  |  |  | 16.9 | 16.8 | 17.2 | top |  |
| 25 | Girdle of Insight (18504) | 16.5 |  |  |  | 16.5 | 16.9 | 17.1 | top, guide |  |
| 26 | Councillor's Sash of Magic (10103, suffix 990433) | 17.0 |  |  |  | 17.0 | 16.4 | 17.1 | top |  |
| 28 | Mystical Belt of Magic (10180, suffix 990433) | 17.0 |  |  |  | 17.0 | 16.4 | 17.1 | top |  |
| 29 | Swashbuckler's Belt of Magic (10190, suffix 990433) | 17.0 |  |  |  | 17.0 | 16.4 | 17.1 | top |  |
| 30 | Praetorian Girdle of Magic (15180, suffix 990433) | 17.0 |  |  |  | 17.0 | 16.4 | 17.1 | top |  |
| 31 | Jadefire Belt of Magic (15388, suffix 990433) | 17.0 |  |  |  | 17.0 | 16.4 | 17.1 | top |  |
| 32 | Dreadmist Belt (16702) | 11.5 |  |  | 5.1 | 16.6 | 16.8 | 17.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Magister's Belt (16685) | 10.9 |  |  | 5.1 | 16.0 | 16.5 | 16.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Crystallized Girdle (12606) | 14.2 |  |  |  | 14.2 | 14.5 | 14.7 | guide |  |
| 47 | Feralheart Girdle (226789) | 4.0 |  |  | 3.3 | 7.3 | 12.5 | 5.4 | set partner |  |
| 48 | Devout Belt (16696) | 6.7 |  |  | 5.1 | 11.8 | 12.4 | 12.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Feralheart Cord (226780) | 8.2 |  |  | 3.3 | 11.5 | 11.8 | 11.8 | set partner |  |
| 54 | Wildheart Belt (16716) | 6.2 |  |  | 5.1 | 11.3 | 11.8 | 11.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 57 | Elunar Belt (260182) | 11.1 |  |  |  | 11.1 | 10.7 | 11.2 | guide |  |
| 81 | Feralheart Waistguard (226797) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 95 | Shadowcraft Belt (16713) | 0.1 |  |  |  | 0.1 | 0.0 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (44 of 1317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Miststalker Leggings (278414) | 47.8 |  |  |  | 47.8 | 47.9 | 48.2 | top, current | yes |
| 2 | Ironfeather Leggings (252486) | 42.9 |  |  |  | 42.9 | 42.8 | 43.4 | top, guide |  |
| 3 | Wildweave Pants (278389) | 31.3 |  |  |  | 31.3 | 42.4 | 27.0 | top |  |
| 4 | Dreadspun Legwraps (278934) | 31.7 |  |  |  | 31.7 | 42.3 | 27.4 | top |  |
| 5 | Moonscribe Trousers (278520) | 30.4 |  |  |  | 30.4 | 37.8 | 28.2 | top |  |
| 6 | Cabochon-Stitched Leggings (278663) | 33.5 |  |  |  | 33.5 | 33.6 | 33.9 | top |  |
| 7 | Grovekeeper Trousers (281001) | 23.2 |  |  | 7.1 | 30.3 | 30.4 | 30.9 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 8 | Grovekeeper Trousers (273884) | 21.0 |  |  | 7.1 | 28.1 | 28.2 | 28.6 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 9 | High Councillor's Pants of Magic (10141, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 10 | Mighty Leggings of Magic (10152, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top, guide |  |
| 11 | Master's Leggings of Magic (10252, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top, guide |  |
| 12 | Adventurer's Legguards of Magic (10262, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 13 | Eternal Sarong of Magic (14334, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 14 | Supreme Leggings of Magic (15440, suffix 990558) | 28.0 |  |  |  | 28.0 | 27.1 | 28.2 | top |  |
| 15 | Skyshroud Leggings (13170) | 27.4 |  |  |  | 27.4 | 27.0 | 27.9 | top, guide |  |
| 16 | Feralheart Kilt (226779) | 23.9 |  |  | 3.3 | 27.2 | 27.1 | 27.7 | top, guide |  |
| 17 | Sentinel's Silk Leggings (22752) | 26.9 |  |  |  | 26.9 | 26.8 | 27.5 | top |  |
| 18 | Elegant Leggings of Magic (10217, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top, guide |  |
| 19 | Nightshade Leggings of Magic (10227, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 20 | Grand Legguards of Magic (15194, suffix 990568) | 27.2 |  |  |  | 27.2 | 26.3 | 27.3 | top |  |
| 21 | Leggings of Arcana (12756) | 26.3 |  |  |  | 26.3 | 26.3 | 26.9 | top |  |
| 22 | Celestial Kilt of Magic (14315, suffix 990537) | 25.5 |  |  |  | 25.5 | 24.6 | 25.6 | top |  |
| 23 | Resplendent Sarong of Magic (14324, suffix 990537) | 25.5 |  |  |  | 25.5 | 24.6 | 25.6 | top |  |
| 24 | Peerless Leggings of Magic (15431, suffix 990537) | 25.5 |  |  |  | 25.5 | 24.6 | 25.6 | top |  |
| 27 | Bonecaster's Sarong of Magic (14305, suffix 990527) | 24.6 |  |  |  | 24.6 | 23.8 | 24.8 | top |  |
| 38 | Magister's Leggings (16687) | 11.3 |  |  | 5.1 | 16.4 | 22.9 | 14.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Luminary Kilt (11823) | 22.0 |  |  |  | 22.0 | 22.1 | 22.6 | guide |  |
| 57 | Dreadmist Leggings (16699) | 12.6 |  |  | 5.1 | 17.7 | 17.8 | 18.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | The Postmaster's Trousers (13389) | 14.4 |  |  | 2.5 | 16.9 | 17.3 | 17.5 | set partner |  |
| 61 | Grovekeeper Legguards (280971) | 14.7 |  |  | 1.9 | 16.7 | 17.1 | 17.2 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 64 | Ghostloom Leggings (14545) | 15.8 |  |  |  | 15.8 | 16.1 | 16.3 | guide |  |
| 69 | Stormshroud Pants (15057) | 15.3 |  |  |  | 15.3 | 15.9 | 15.2 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 71 | Grovekeeper Legguards (273892) | 12.5 |  |  | 1.9 | 14.5 | 14.8 | 14.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 72 | Feralheart Pants (226787) | 11.2 |  |  | 3.3 | 14.5 | 14.8 | 14.9 | set partner |  |
| 73 | Devout Skirt (16694) | 9.4 |  |  | 5.1 | 14.5 | 14.7 | 14.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Wildheart Kilt (16719) | 9.2 |  |  | 5.1 | 14.3 | 14.5 | 14.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 95 | Defias Enforcer's Legguards (276746) | 3.1 |  |  |  | 3.1 | 10.1 | 0.0 | unvalued: set not in the sim |  |
| 107 | Feralheart Trousers (226791) | 2.0 |  |  | 3.3 | 5.3 | 5.7 | 5.6 | set partner |  |
| 110 | Grovekeeper Kilt (280995) | 3.0 |  |  |  | 3.0 | 3.6 | 3.4 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 112 | Feralheart Legguards (226799) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 114 | Grovekeeper Kilt (273888) | 2.6 |  |  |  | 2.6 | 3.2 | 3.0 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 127 | Shadowcraft Pants (16709) | 0.1 |  |  |  | 0.1 | 0.1 | 0.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 149 | Grovekeeper Leggings (273896) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 153 | Grovekeeper Leggings (280989) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |

## feet (45 of 1112 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Summitrider Footpads (278274) | 20.2 |  |  |  | 20.2 | 33.6 | 14.8 | top, current | yes |
| 2 | Grovekeeper Stompers (281002) | 18.2 |  |  | 7.1 | 25.2 | 32.3 | 22.6 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 3 | Grovekeeper Stompers (273887) | 15.8 |  |  | 7.1 | 22.9 | 29.2 | 20.5 | top, guide: Grovekeeper Eclipse: 3 piece bonus not modelled |  |
| 4 | Footpads of Secret Trysts (278966) | 25.5 |  |  |  | 25.5 | 25.6 | 25.8 | top |  |
| 5 | Feralheart Galoshes (226774) | 21.4 |  |  | 3.3 | 24.7 | 24.6 | 25.1 | top, guide |  |
| 6 | Footpads of Final Judgment (278976) | 21.0 |  |  |  | 21.0 | 21.0 | 21.5 | top |  |
| 7 | Master's Boots of Magic (10247, suffix 990447) | 21.2 |  |  |  | 21.2 | 20.5 | 21.4 | top |  |
| 8 | Supreme Shoes of Magic (15435, suffix 990447) | 21.2 |  |  |  | 21.2 | 20.5 | 21.4 | top, guide |  |
| 9 | Waterspout Boots (18322) | 20.0 |  |  |  | 20.0 | 19.7 | 20.3 | top, guide |  |
| 10 | High Councillor's Boots of Magic (10137, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 11 | Mighty Boots of Magic (10146, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 12 | Adventurer's Boots of Magic (10257, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 13 | Eternal Boots of Magic (14329, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 14 | Grand Boots of Magic (15189, suffix 990454) | 19.5 |  |  |  | 19.5 | 18.9 | 19.6 | top |  |
| 15 | Omnicast Boots (11822) | 19.0 |  |  |  | 19.0 | 18.8 | 19.3 | top, guide |  |
| 16 | Footwraps of the Fallen Watch (278254) | 18.5 |  |  |  | 18.5 | 18.4 | 18.9 | top |  |
| 17 | Venomspew Footpads (275606) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 18 | Bileblister Boots (275612) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top, guide |  |
| 19 | Elegant Boots of Magic (10211, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 20 | Nightshade Boots of Magic (10222, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 21 | Celestial Slippers of Magic (14310, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 22 | Resplendent Boots of Magic (14319, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 23 | Peerless Boots of Magic (15426, suffix 990392) | 18.7 |  |  |  | 18.7 | 18.1 | 18.8 | top |  |
| 24 | Footwraps of Serenity (278455) | 18.0 |  |  |  | 18.0 | 18.4 | 18.3 | top |  |
| 25 | Dragonrider Boots (18102) | 17.9 |  |  |  | 17.9 | 18.0 | 18.4 | top |  |
| 26 | Councillor's Boots of Magic (10095, suffix 990428) | 17.8 |  |  |  | 17.8 | 17.3 | 17.9 | top |  |
| 34 | Kayser's Boots of Precision (22231) | 9.4 |  |  |  | 9.4 | 16.9 | 6.8 | guide |  |
| 43 | Magister's Boots (16682) | 10.0 |  |  | 5.1 | 15.1 | 15.3 | 15.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 45 | Grovekeeper Boots (280967) | 12.4 |  |  | 1.9 | 14.4 | 14.9 | 14.9 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 46 | Highlander's Cloth Boots (20054) | 11.5 |  |  | 2.7 | 14.2 | 14.1 | 14.4 | set partner |  |
| 48 | Dreadmist Sandals (16704) | 8.8 |  |  | 5.1 | 13.9 | 13.9 | 14.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | The Postmaster's Treads (13391) | 10.1 |  |  | 2.5 | 12.7 | 12.9 | 13.1 | set partner |  |
| 52 | Grovekeeper Boots (273895) | 10.2 |  |  | 1.9 | 12.2 | 12.7 | 12.7 | unvalued: Grovekeeper Raiment: 3 piece bonus not modelled |  |
| 56 | Feralheart Sandals (226781) | 8.2 |  |  | 3.3 | 11.5 | 11.8 | 11.9 | set partner |  |
| 57 | Stormcloth Boots (10039) | 11.4 |  |  |  | 11.4 | 11.1 | 11.5 | unvalued: set not in the sim |  |
| 59 | Devout Sandals (16691) | 5.1 |  |  | 5.1 | 10.2 | 10.4 | 10.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 61 | Wildheart Boots (16715) | 5.0 |  |  | 5.1 | 10.0 | 10.2 | 10.3 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Grovekeeper Treads (280990) | 2.4 |  |  |  | 2.4 | 8.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 81 | Grovekeeper Treads (273899) | 2.1 |  |  |  | 2.1 | 7.0 | 0.0 | unvalued: Grovekeeper Rage: 3 piece bonus not modelled |  |
| 85 | Feralheart Walkers (226794) | 2.0 |  |  | 3.3 | 5.3 | 5.7 | 5.6 | set partner |  |
| 88 | Feralheart Treads (226803) | 0.0 |  |  | 3.3 | 3.3 | 3.3 | 3.3 | set partner |  |
| 89 | Shadowcraft Boots (16711) | 0.9 |  |  |  | 0.9 | 3.0 | 0.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 99 | Grovekeeper Sandals (280996) | 1.3 |  |  |  | 1.3 | 1.6 | 1.5 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 101 | Grovekeeper Sandals (273891) | 1.2 |  |  |  | 1.2 | 1.4 | 1.3 | unvalued: Grovekeeper Ferocity: 3 piece bonus not modelled |  |
| 144 | Defias Enforcer's Prowlers (287021) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## finger (34 of 998 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 23.4 |  |  |  | 23.4 | 31.5 | 20.0 | top, current | yes |
| 2 | Band of the Bound Wyrm (278395) | 16.7 |  |  |  | 16.7 | 25.4 | 12.8 | top, current | yes |
| 3 | Warden's Signet of Brilliance (275982) | 22.1 |  |  |  | 22.1 | 21.9 | 22.1 | top, guide |  |
| 4 | Paradox Band (279499) | 20.7 |  |  |  | 20.7 | 19.9 | 20.9 | top |  |
| 5 | Rune Band of Wizardry (22339) | 14.1 |  |  |  | 14.1 | 20.7 | 11.1 | top, guide |  |
| 6 | Watcher's Signet of Brilliance (275977) | 20.4 |  |  |  | 20.4 | 20.3 | 20.4 | top |  |
| 7 | Channeler's Ring (272406) | 13.0 |  |  |  | 13.0 | 20.2 | 10.3 | top, guide |  |
| 8 | Songstone of Ironforge (12543) | 19.5 |  |  |  | 19.5 | 19.2 | 19.8 | top, guide |  |
| 9 | Ring of Violet Diamonds (278921) | 17.8 |  |  |  | 17.8 | 17.6 | 18.1 | top |  |
| 10 | Don Julio's Band (19325) | 10.7 |  |  |  | 10.7 | 18.0 | 7.6 | top, guide |  |
| 11 | Don Mauricio's Band of Domination (22433) | 17.0 |  |  |  | 17.0 | 17.0 | 17.0 | top, guide |  |
| 12 | Maiden's Circle (13001) | 16.5 |  |  |  | 16.5 | 16.2 | 16.7 | top, guide |  |
| 13 | Tracker's Signet of Brilliance (275973) | 16.1 |  |  |  | 16.1 | 16.2 | 16.1 | top |  |
| 14 | Band of Fallen Ambition (280212) | 4.9 |  |  |  | 4.9 | 16.1 | 0.0 | top |  |
| 15 | Ring of Last Light (278311) | 10.1 |  |  |  | 10.1 | 16.0 | 7.6 | top |  |
| 16 | Dragonslayer's Signet (18403) | 15.4 |  |  |  | 15.4 | 15.9 | 15.6 | top |  |
| 17 | Don Rodrigo's Band (21563) | 15.4 |  |  |  | 15.4 | 15.4 | 15.4 | top |  |
| 18 | Gloomrunner's Ring (278426) | 4.6 |  |  |  | 4.6 | 15.1 | 0.0 | top |  |
| 19 | Jereman's Bauble (275738) | 14.6 |  |  |  | 14.6 | 14.5 | 14.9 | top, guide |  |
| 20 | Band of the Damned (276073) | 14.6 |  |  |  | 14.6 | 14.5 | 14.9 | top, guide |  |
| 21 | Initiate's Signet of Brilliance (275969) | 14.4 |  |  |  | 14.4 | 14.5 | 14.4 | top |  |
| 22 | The Postmaster's Seal (13392) | 11.6 |  |  | 2.5 | 14.1 | 13.9 | 14.3 | top, guide |  |
| 23 | Nighthunt Signet (278547) | 13.2 |  |  |  | 13.2 | 13.1 | 13.4 | top |  |
| 24 | Astraea's Promise (278498) | 12.9 |  |  |  | 12.9 | 12.9 | 13.2 | top |  |
| 25 | Ring of Feral Hunger (279512) | 12.7 |  |  |  | 12.7 | 12.7 | 13.0 | top |  |
| 26 | Darkened Apotheosis Signet (280213) | 12.5 |  |  |  | 12.5 | 12.5 | 12.8 | top |  |
| 27 | Ring of Demonic Guile (18314) | 4.8 |  |  |  | 4.8 | 12.1 | 1.9 | guide |  |
| 28 | Blood of the Martyr (17045) | 11.8 |  |  |  | 11.8 | 11.8 | 12.1 | top |  |
| 29 | Deep Rooted Ring (19109) | 11.8 |  |  |  | 11.8 | 11.8 | 12.1 | top |  |
| 30 | Lorekeeper's Ring (19522) | 12.0 |  |  |  | 12.0 | 11.6 | 12.0 | top |  |
| 31 | Fordring's Seal (16058) | 11.2 |  |  |  | 11.2 | 11.0 | 11.4 | top |  |
| 32 | Votive Ring (278519) | 11.0 |  |  |  | 11.0 | 11.1 | 11.3 | top |  |
| 49 | Runed Ring of Intellect (862, suffix 214) | 8.2 |  |  |  | 8.2 | 8.5 | 8.6 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (64 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 19.3 |  |  | 19.3 | 19.3 | 19.3 | top, current | yes |
| 2 | Weakness Analyzer (272438) | 15.3 | 1.2 |  |  | 16.4 | 15.9 | 16.5 | top, current | yes |
| 3 | Prism of Duality (278304) | 3.7 | 4.1 |  |  | 7.8 | 16.2 | 4.1 | top |  |
| 4 | Blackhand's Breadth (13965) | 7.6 | 6.2 |  |  | 13.9 | 14.2 | 13.8 | top |  |
| 5 | Infernal Lasso (219345) | 6.8 | 6.9 |  |  | 13.7 | 13.5 | 13.8 | top, guide |  |
| 6 | Briarwood Reed (12930) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top, guide |  |
| 7 | Cleansed Vilebranch Icon (270276) | 10.6 |  |  |  | 10.6 | 10.6 | 10.6 | top, guide |  |
| 8 | Smolderweb's Eye (13213) | 3.1 |  |  |  | 3.1 | 10.1 | 0.0 | top, guide |  |
| 9 | Bolt's Charged Eyeball (280032) | 0.0 | 9.7 |  |  | 9.7 | 9.7 | 9.7 | top |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 9.4 |  |  | 9.4 | 9.4 | 9.4 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 9.3 |  |  |  | 9.3 | 9.0 | 9.4 | top, guide |  |
| 12 | Eye of the Beast (13968) | 7.6 | 0.6 |  |  | 8.2 | 8.5 | 8.1 | top, guide |  |
| 13 | Barov Peasant Caller (14023) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 14 | Cleansed Vilebranch Medallion (270275) | 2.1 |  |  |  | 2.1 | 7.0 | 0.0 | top, guide |  |
| 15 | Everlook Delivery Bot (274760) | 0.0 | 6.3 |  |  | 6.3 | 6.3 | 6.3 | top |  |
| 16 | Royal Seal of Eldre'Thalas (18470) | 5.9 |  |  |  | 5.9 | 5.8 | 6.0 | top |  |
| 17 | Serenity Field (272439) | 5.9 | -0.0 |  |  | 5.9 | 5.7 | 6.0 | top |  |
| 18 | Everlook Pathcarver (274759) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 19 | Uther's Strength (11302) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | top |  |
| 20 | Cannonball Runner (13382) | 1.5 |  |  |  | 1.5 | 5.0 | 0.0 | top, unvalued: unmodelled use |  |
| 21 | Smokey's Lighter (13171) | 0.0 | 4.9 |  |  | 4.9 | 4.9 | 4.9 | top |  |
| 22 | Second Wind (11819) | 4.2 |  |  |  | 4.2 | 4.1 | 4.3 | top |  |
| 23 | Inverted Stopwatch (278975) | 1.2 |  |  |  | 1.2 | 2.1 | 0.7 | top |  |
| 24 | Linken's Boomerang (11905) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | top |  |
| 25 | Adaptive Combat Assistant (272437) | 0.0 | 1.5 |  |  | 1.5 | 1.5 | 1.5 | top |  |
| 26 | Scalding Flamehoof (280074) | 0.7 |  |  |  | 0.7 | 0.8 | 0.8 | top |  |
| 27 | Golden Banana (270226) | 0.0 | 0.4 |  |  | 0.4 | 0.4 | 0.4 | top |  |
| 28 | Burst of Knowledge (11832) | 0.1 |  |  |  | 0.1 | 0.2 | 0.2 | top, guide |  |
| 33 | Ankh of Life (1713) | 0.1 |  |  |  | 0.1 | 0.0 | 0.1 | unvalued: unmodelled use |  |
| 35 | Thunderbrew's Boot Flask (744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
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

## mainhand (44 of 885 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 101.6 | 0.4 |  |  | 102.0 | 100.6 | 102.8 | top, top two-hand |  |
| 2 | Ironbark Staff (20069) | 92.5 |  |  |  | 92.5 | 91.2 | 93.1 | top, top two-hand, guide |  |
| 3 | Bandalar's Grasp (278209) | 86.6 |  |  |  | 86.6 | 91.6 | 83.7 | top, top one-hand, current | yes |
| 4 | The Tangleclaw (278668) | 89.2 |  |  |  | 89.2 | 86.6 | 89.9 | top, top one-hand |  |
| 5 | Parallax (278671) | 88.9 |  |  |  | 88.9 | 88.4 | 89.4 | top, top two-hand |  |
| 6 | Astralthorn Dagger (278454) | 87.8 |  |  |  | 87.8 | 85.0 | 88.4 | top, top one-hand |  |
| 7 | Dream's Divide (279513) | 80.6 |  |  |  | 80.6 | 85.4 | 78.2 | top, top one-hand |  |
| 8 | Sageclaw (20070) | 82.3 |  |  |  | 82.3 | 80.3 | 82.7 | top, top one-hand, guide |  |
| 9 | Headmaster's Charge (13937) | 76.5 | 2.6 |  |  | 79.1 | 76.7 | 79.6 | top, top two-hand, guide |  |
| 10 | Hand of Edward the Odd (2243) | 78.6 |  |  |  | 78.6 | 76.6 | 79.3 | top, top one-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 73.7 |  |  |  | 73.7 | 72.1 | 74.6 | top, top two-hand, guide |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 67.6 |  |  |  | 67.6 | 73.4 | 65.4 | top, top two-hand, guide |  |
| 13 | Rod of the Ogre Magi (18534) | 72.1 |  |  |  | 72.1 | 71.1 | 72.9 | top, top two-hand, guide |  |
| 14 | Staff of Sorrow (280082) | 63.2 |  |  |  | 63.2 | 72.4 | 59.3 | top, top two-hand, guide |  |
| 15 | Stoneflower Staff (18353) | 71.0 |  |  |  | 71.0 | 70.2 | 71.8 | top, top two-hand, guide |  |
| 16 | Gallowsbough (278664) | 68.5 |  |  |  | 68.5 | 68.4 | 69.4 | top, top two-hand |  |
| 17 | Witchblade (13964) | 68.6 |  |  |  | 68.6 | 66.7 | 69.3 | top, top one-hand, guide |  |
| 18 | Hand of the Zealous (276397) | 68.0 |  |  |  | 68.0 | 67.0 | 68.6 | top, top two-hand, guide |  |
| 19 | Crackling Staff (19102) | 66.9 |  |  |  | 66.9 | 65.8 | 67.9 | top, top two-hand, guide |  |
| 20 | Mastersmith's Hammer (18048) | 60.8 |  |  |  | 60.8 | 65.9 | 58.1 | top, top one-hand, guide |  |
| 21 | Grove Subjugator's Blade (287034) | 65.3 |  |  |  | 65.3 | 63.8 | 65.6 | top, top one-hand, guide |  |
| 22 | Trindlehaven Staff (13161) | 63.6 |  |  |  | 63.6 | 62.6 | 64.6 | top, top two-hand |  |
| 23 | Clever Expeditionary's Spellblade (271928) | 63.0 |  |  |  | 63.0 | 61.4 | 63.6 | top, top one-hand, guide |  |
| 24 | Kindling Stave (11750) | 60.6 |  |  |  | 60.6 | 59.6 | 61.1 | top |  |
| 25 | Wisepaw Totem (274420) | 59.8 |  |  |  | 59.8 | 58.8 | 60.7 | top |  |
| 26 | Dancing Sliver (15854) | 59.8 |  |  |  | 59.8 | 58.4 | 60.5 | top |  |
| 27 | Blade of Eternal Darkness (17780) | 52.6 | 6.6 |  |  | 59.3 | 57.6 | 59.6 | top one-hand, top, guide |  |
| 28 | Energetic Rod (18321) | 58.5 |  |  |  | 58.5 | 56.9 | 59.0 | top one-hand, guide |  |
| 29 | Spire of the Stoneshaper (12532) | 57.1 |  |  |  | 57.1 | 56.0 | 57.8 | unvalued: unmodelled use |  |
| 82 | Impervious Giant (11921) | 14.5 |  |  |  | 14.5 | 22.0 | 11.4 | guide |  |
| 87 | The Unstoppable Force (19323) | 15.3 |  |  |  | 15.3 | 15.9 | 15.2 | unvalued: unmodelled chance on hit |  |
| 107 | Eskhandar's Right Claw (18203) | 0.0 |  |  | 2.7 | 2.7 | 2.7 | 2.7 | set partner |  |
| 121 | Fist of Stone (17733) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 128 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 135 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 136 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 138 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 140 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 148 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 154 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 159 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 166 | Hurd Smasher (13198) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 181 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 182 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (32 of 726 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 24.6 |  |  |  | 24.6 | 23.8 | 24.8 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 20.2 |  |  |  | 20.2 | 20.1 | 20.6 | top, unvalued: unmodelled use |  |
| 3 | Obsidian Bauble (18316) | 18.0 |  |  |  | 18.0 | 18.1 | 18.3 | top, guide |  |
| 4 | Spirit of Aquementas (11904) | 17.8 |  |  |  | 17.8 | 17.3 | 17.9 | top, guide |  |
| 5 | Tome of Arcane Domination (19308) | 17.4 |  |  |  | 17.4 | 16.7 | 17.6 | top, guide |  |
| 6 | Tome of the Lost (22253) | 16.4 |  |  |  | 16.4 | 16.2 | 16.7 | top, guide |  |
| 7 | High Councillor's Scepter of Magic (15941, suffix 990400) | 16.1 |  |  |  | 16.1 | 15.6 | 16.2 | top |  |
| 8 | Master's Rod of Magic (15942, suffix 990400) | 16.1 |  |  |  | 16.1 | 15.6 | 16.2 | top |  |
| 9 | Eternal Rod of Magic (15989, suffix 990400) | 16.1 |  |  |  | 16.1 | 15.6 | 16.2 | top |  |
| 10 | Elegant Scepter of Magic (15940, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 11 | Bonecaster's Star of Magic (15986, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 12 | Astral Orb of Magic (15987, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 13 | Resplendent Orb of Magic (15988, suffix 990410) | 15.3 |  |  |  | 15.3 | 14.8 | 15.4 | top |  |
| 14 | Scepter of Interminable Focus (22329) | 10.5 |  |  |  | 10.5 | 14.6 | 9.1 | top, guide |  |
| 15 | Mystical Orb of Magic (15938, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 16 | Councillor's Scepter of Magic (15939, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 17 | Opulent Scepter of Magic (15984, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 18 | Arachnidian Branch of Magic (15985, suffix 990225) | 13.6 |  |  |  | 13.6 | 13.1 | 13.7 | top |  |
| 19 | Abjurer's Crystal of Magic (9944, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 20 | Duskwoven Branch of Magic (15936, suffix 990235) | 12.7 |  |  |  | 12.7 | 12.3 | 12.8 | top |  |
| 21 | Glowing Black Orb (20694) | 11.8 |  |  |  | 11.8 | 11.8 | 12.1 | top |  |
| 22 | Gossamer Rod of Magic (7557, suffix 990205) | 11.9 |  |  |  | 11.9 | 11.5 | 12.0 | top |  |
| 23 | Bloodwoven Rod of Magic (15982, suffix 990205) | 11.9 |  |  |  | 11.9 | 11.5 | 12.0 | top |  |
| 24 | Gaea's Scepter of Magic (15983, suffix 990205) | 11.9 |  |  |  | 11.9 | 11.5 | 12.0 | top |  |
| 25 | Drakestone of Arcane Wrath (10796, suffix 1813) | 11.8 |  |  |  | 11.8 | 11.3 | 11.9 | top |  |
| 26 | Despair's End (278405) | 11.5 |  |  |  | 11.5 | 11.6 | 11.8 | top |  |
| 32 | Milli's Lexicon (18536) | 9.4 |  |  |  | 9.4 | 9.2 | 9.5 | guide |  |
| 37 | Penelope's Rose (15805) | 7.8 |  |  |  | 7.8 | 8.0 | 8.1 | guide |  |
| 45 | Testament of Hope (13315) | 5.1 |  |  |  | 5.1 | 4.9 | 5.1 | unvalued: unmodelled use |  |
| 48 | Book of the Dead (13353) | 2.5 |  |  |  | 2.5 | 3.0 | 2.8 | unvalued: unmodelled use |  |
| 59 | Lapidis Tankard of Tidesippe (4696) | 0.9 |  |  |  | 0.9 | 1.1 | 1.0 | guide: unmodelled use |  |
| 69 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (12 of 12 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Idol of the Moon (23197) | 0.0 | 3.6 |  |  | 3.6 | 3.6 | 3.6 | top, current | yes |
| 2 | Swarming Idol (272430) | 0.0 | 0.8 |  |  | 0.8 | 0.8 | 0.8 | top, guide |  |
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


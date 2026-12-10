# Shortlist: mage_frostfire

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `16c9ee9730dc9468ef73`, in 1m34s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 14.3% (below 16% spell hit).

Final set: spell hit 16.4% (above 16% spell hit).

Weights per point (the six largest):

- current: Hit 11.1355, Crit 10.3944, SpellPenetration 1.5892, SpellPower 0.7063, SpellDamage 0.7063, FirePower 0.6923
- below 16% spell hit: Hit 11.2491, Crit 10.5163, SpellPenetration 1.5639, SpellPower 0.6949, SpellDamage 0.6949, FirePower 0.6812
- above 16% spell hit: Crit 11.4140, SpellPenetration 1.6471, SpellPower 0.7310, SpellDamage 0.7310, FirePower 0.7162, Intellect 0.4391

## head (30 of 418 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Crown (280455) | 37.8 |  |  | 9.6 | 47.5 | 47.7 | 50.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Crown (226935) | 40.0 |  |  | 3.7 | 43.7 | 43.9 | 46.4 | top, current |  |
| 3 | Netherwind Crown (16914) | 35.4 |  |  |  | 35.4 | 35.4 | 37.3 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 4 | Eye of Flame (3075) | 35.1 |  |  |  | 35.1 | 34.7 | 36.4 | top |  |
| 5 | Spellweaver's Turban (22267) | 36.1 |  |  |  | 36.1 | 35.7 | 25.7 | top, guide |  |
| 6 | Tempestwing Circlet (278280) | 32.7 |  |  |  | 32.7 | 33.3 | 35.6 | top |  |
| 7 | Hood of Twisted Renewal (278247) | 31.9 |  |  |  | 31.9 | 32.3 | 34.6 | top |  |
| 8 | Crown of the Hollow Queen (278615) | 32.4 |  |  |  | 32.4 | 32.4 | 34.0 | top |  |
| 9 | Cap of the Scarlet Savant (12752) | 28.8 |  |  |  | 28.8 | 29.4 | 31.6 | top |  |
| 10 | Eternal Crown of Fiery Wrath (14332, suffix 1903) | 28.4 |  |  |  | 28.4 | 27.9 | 29.4 | top |  |
| 11 | High Councillor's Circlet of Fiery Wrath (10139, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 12 | Master's Hat of Fiery Wrath (10250, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 13 | Celestial Crown of Fiery Wrath (14312, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 14 | Resplendent Circlet of Fiery Wrath (14322, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 15 | Crimson Felt Hat (18727) | 26.5 |  |  |  | 26.5 | 26.2 | 27.5 | top, guide |  |
| 16 | Elegant Circlet of Fiery Wrath (10219, suffix 1900) | 25.6 |  |  |  | 25.6 | 25.2 | 26.5 | top |  |
| 17 | Bonecaster's Crown of Fiery Wrath (14307, suffix 1900) | 25.6 |  |  |  | 25.6 | 25.2 | 26.5 | top |  |
| 18 | Crown of the Ogre King (18526) | 24.6 |  |  |  | 24.6 | 24.8 | 26.4 | top |  |
| 19 | Dreadmist Mask (16698) | 20.6 |  |  | 4.2 | 24.9 | 25.0 | 26.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Councillor's Circlet of Fiery Wrath (10097, suffix 1899) | 24.9 |  |  |  | 24.9 | 24.5 | 25.8 | top |  |
| 21 | Mystical Headwrap of Fiery Wrath (10175, suffix 1899) | 24.9 |  |  |  | 24.9 | 24.5 | 25.8 | top |  |
| 22 | Arachnidian Circlet of Fiery Wrath (14293, suffix 1899) | 24.9 |  |  |  | 24.9 | 24.5 | 25.8 | top |  |
| 23 | The Postmaster's Band (13390) | 21.9 |  |  | 2.5 | 24.4 | 24.5 | 25.6 | top, guide |  |
| 24 | Magister's Crown (16686) | 19.7 |  |  | 4.2 | 24.0 | 24.4 | 25.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Cowl of Dark Ambition (280072) | 21.2 |  |  |  | 21.2 | 21.3 | 22.4 | guide |  |
| 29 | Devout Crown (16693) | 16.5 |  |  | 4.3 | 20.8 | 21.0 | 21.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Ironweave Cowl (22302) | 13.8 |  |  |  | 13.8 | 13.9 | 14.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 43 | Mooncloth Circlet (14140) | 14.0 |  |  |  | 14.0 | 13.6 | 14.3 | guide |  |
| 63 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 382 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Onyxia Tooth Pendant (18404) | 21.5 |  |  |  | 21.5 | 21.8 | 11.4 | top | yes |
| 2 | Nacreous Shell Necklace (22403) | 20.7 |  |  |  | 20.7 | 20.8 | 10.1 | top, current |  |
| 3 | Shockseed Amulet (278546) | 19.2 |  |  |  | 19.2 | 19.4 | 20.7 | top |  |
| 4 | Star of Mystaria (12103) | 18.2 |  |  |  | 18.2 | 18.4 | 3.9 | top |  |
| 5 | Orb of the Darkmoon (19426) | 16.6 |  |  |  | 16.6 | 16.2 | 17.1 | top, guide |  |
| 6 | Whisperchain Amulet (278453) | 15.3 |  |  |  | 15.3 | 15.4 | 16.5 | top |  |
| 7 | Lady Maye's Pendant (14558) | 15.3 |  |  |  | 15.3 | 15.6 | 16.4 | top, guide |  |
| 8 | Tempest Talisman (18317) | 15.0 |  |  |  | 15.0 | 15.1 | 16.2 | top |  |
| 9 | Emberfury Talisman (12929) | 14.6 |  |  |  | 14.6 | 14.7 | 15.8 | top |  |
| 10 | Beads of Ogre Mojo (22149) | 14.0 |  |  |  | 14.0 | 14.0 | 14.8 | top, guide |  |
| 11 | Horn of Ve'han (275736) | 14.5 |  |  |  | 14.5 | 14.6 | 0.0 | top |  |
| 12 | Demon Worshipper's Necklace (287035) | 13.0 |  |  |  | 13.0 | 13.1 | 13.7 | top |  |
| 13 | Jeweled Amulet of Cainwyn (1443) | 12.7 |  |  |  | 12.7 | 12.9 | 13.5 | top |  |
| 14 | Archlight Talisman (15856) | 12.5 |  |  |  | 12.5 | 12.5 | 13.2 | top |  |
| 15 | Seed of Unreason (278271) | 11.6 |  |  |  | 11.6 | 11.6 | 12.5 | top |  |
| 16 | Museum Keeper's Chain (281636) | 11.8 |  |  |  | 11.8 | 11.8 | 12.4 | top |  |
| 17 | Everstaring Abomination Eye (284097) | 11.9 |  |  |  | 11.9 | 12.0 | 0.7 | top |  |
| 18 | Mark of Fordring (15411) | 10.4 |  |  |  | 10.4 | 10.5 | 11.4 | top |  |
| 19 | Eskhandar's Collar (18205) | 10.4 |  |  |  | 10.4 | 10.5 | 11.4 | top |  |
| 20 | Riptide Pendant (278933) | 10.4 |  |  |  | 10.4 | 10.5 | 11.4 | top |  |
| 21 | Illegible Dogtags (274384) | 10.8 |  |  |  | 10.8 | 10.7 | 11.3 | top |  |
| 22 | Beads of Ogre Might (22150) | 11.1 |  |  |  | 11.1 | 11.2 | 0.0 | top |  |
| 23 | Pendant of Celerity (22340) | 11.1 |  |  |  | 11.1 | 11.2 | 0.0 | top |  |
| 24 | Sentimental Locket (276740) | 11.1 |  |  |  | 11.1 | 11.2 | 0.0 | top |  |
| 26 | Prismatic Pendant of the Elder (12048, suffix 990397) | 9.9 |  |  |  | 9.9 | 10.0 | 10.5 | top |  |
| 27 | Elder Magus Pendant (18397) | 9.8 |  |  |  | 9.8 | 9.9 | 10.4 | top |  |
| 28 | Pebble of Kajaro (19599) | 9.7 |  |  |  | 9.7 | 9.8 | 10.2 | top |  |
| 67 | Lei of Lilies (1315) | 2.0 |  |  |  | 2.0 | 1.8 | 1.8 | unvalued: unmodelled use |  |
| 68 | Lady Alizabeth's Pendant (13002) | 2.0 |  |  |  | 2.0 | 1.8 | 1.8 | guide |  |

## shoulder (29 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Mantle (280454) | 32.6 |  |  | 9.6 | 42.2 | 42.3 | 32.1 | top, guide: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Rugged Mantle of the Timbermaw (227808) | 35.4 |  |  |  | 35.4 | 35.5 | 37.7 | top, current |  |
| 3 | Dreamless Sky Epaulets (278441) | 32.4 |  |  |  | 32.4 | 32.7 | 22.5 | top |  |
| 4 | Manaflare Mantle (273906) | 30.3 |  |  |  | 30.3 | 30.4 | 21.4 | top |  |
| 5 | Mantle of the Timbermaw (19050) | 27.6 |  |  |  | 27.6 | 27.8 | 29.5 | top, guide |  |
| 6 | Sorcerer's Mantle (226936) | 21.7 |  |  | 3.7 | 25.4 | 25.8 | 27.2 | top, guide |  |
| 7 | Shroud of the Nathrezim (18720) | 22.8 |  |  |  | 22.8 | 23.0 | 24.5 | top |  |
| 8 | Spritewing Mantle (278263) | 21.6 |  |  |  | 21.6 | 21.9 | 23.4 | top |  |
| 9 | Burial Shawl (18681) | 20.5 |  |  |  | 20.5 | 20.6 | 21.6 | top |  |
| 10 | Master's Mantle of Fiery Wrath (10253, suffix 1895) | 20.8 |  |  |  | 20.8 | 20.4 | 21.5 | top |  |
| 11 | Eternal Spaulders of Fiery Wrath (14335, suffix 1895) | 20.8 |  |  |  | 20.8 | 20.4 | 21.5 | top |  |
| 12 | Highlander's Epaulets (20061) | 16.8 |  |  | 3.4 | 20.1 | 20.3 | 21.2 | top |  |
| 13 | High Councillor's Mantle of Fiery Wrath (10142, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 14 | Elegant Mantle of Fiery Wrath (10210, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 15 | Resplendent Epaulets of Fiery Wrath (14325, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 16 | Theramore Shoulderpads (271953) | 19.2 |  |  |  | 19.2 | 19.6 | 20.6 | top |  |
| 17 | Soulstealer Mantle (13374) | 19.9 |  |  |  | 19.9 | 20.4 | 9.7 | top |  |
| 18 | Magister's Mantle (16689) | 14.4 |  |  | 4.2 | 18.7 | 19.0 | 19.7 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Sunderseer Mantle (13185) | 18.6 |  |  |  | 18.6 | 18.7 | 19.6 | top |  |
| 20 | Celestial Pauldrons of Fiery Wrath (14316, suffix 1893) | 18.7 |  |  |  | 18.7 | 18.4 | 19.3 | top |  |
| 21 | Argent Shoulders (19059) | 18.6 |  |  |  | 18.6 | 18.2 | 19.1 | top, guide |  |
| 23 | Dreadmist Mantle (16701) | 13.8 |  |  | 4.2 | 18.0 | 18.1 | 18.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Devout Mantle (16695) | 12.4 |  |  | 4.3 | 16.7 | 17.0 | 17.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Elder Wizard's Mantle (13013) | 15.7 |  |  |  | 15.7 | 16.0 | 16.8 | guide |  |
| 31 | Necropile Mantle (14633) | 11.9 |  |  | 4.2 | 16.1 | 16.1 | 16.7 | set partner |  |
| 36 | Diabolic Mantle (18757) | 13.6 |  |  |  | 13.6 | 13.4 | 14.2 | guide |  |
| 42 | Ironweave Mantle (22305) | 10.7 |  |  |  | 10.7 | 10.8 | 11.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 52 | Boreal Mantle (11782) | 3.6 |  |  |  | 3.6 | 3.7 | 3.9 | guide |  |
| 56 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (28 of 992 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 29.0 |  |  |  | 29.0 | 29.1 | 17.5 | top, current | yes |
| 2 | Arcanoweave Cloak (272411) | 25.6 |  |  |  | 25.6 | 25.7 | 15.2 | top, guide |  |
| 3 | Decayer's Drape (278270) | 22.3 |  |  |  | 22.3 | 22.2 | 11.5 | top |  |
| 4 | Sapphiron Drape (17078) | 20.9 |  |  |  | 20.9 | 21.0 | 22.2 | top |  |
| 5 | Eskhandar's Pelt (18204) | 21.5 |  |  |  | 21.5 | 21.8 | 11.4 | top |  |
| 6 | Archivist Cape of Fiery Wrath (13386, suffix 1889) | 16.0 |  |  |  | 16.0 | 15.8 | 16.7 | top |  |
| 7 | Heliotrope Cloak (18496) | 14.4 |  |  |  | 14.4 | 14.7 | 15.8 | top |  |
| 8 | High Councillor's Cloak of Fiery Wrath (10138, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 9 | Master's Cloak of Fiery Wrath (10249, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 10 | Adventurer's Cape of Fiery Wrath (10258, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 11 | Masterwork Cape of Fiery Wrath (10267, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 12 | Mageflame Cloak (13007) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 13 | Eternal Cloak of Fiery Wrath (14331, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 14 | Supreme Cape of Fiery Wrath (15437, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 15 | Hide of the Wild (18510) | 13.9 |  |  |  | 13.9 | 13.9 | 14.6 | top, guide |  |
| 16 | Mighty Cloak of Fiery Wrath (10148, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 17 | Mercurial Cloak of Fiery Wrath (10159, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 18 | Elegant Cloak of Fiery Wrath (10212, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 19 | Nightshade Cloak of Fiery Wrath (10224, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 20 | Resplendent Cloak of Fiery Wrath (14321, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 21 | Magnificent Cloak of Fiery Wrath (15671, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 22 | Triumphant Cloak of Fiery Wrath (15681, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 23 | Shroud of the Exile (15421) | 13.4 |  |  |  | 13.4 | 13.4 | 14.0 | guide |  |
| 34 | Spritecaster Cape (11623) | 13.1 |  |  |  | 13.1 | 13.0 | 13.6 | guide |  |
| 37 | Amplifying Cloak (18350) | 12.4 |  |  |  | 12.4 | 12.1 | 12.7 | guide |  |
| 51 | Sunborne Cape (12113) | 10.8 |  |  |  | 10.8 | 10.5 | 11.1 | guide |  |
| 68 | Frostweaver Cape (12968) | 5.4 |  |  |  | 5.4 | 5.6 | 5.9 | guide |  |
| 136 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (31 of 900 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Robes (280450) | 42.8 |  |  | 9.6 | 52.4 | 52.7 | 42.2 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Robe of the Archmage (14152) | 43.4 | 0.1 |  |  | 43.5 | 43.4 | 46.0 | top, current |  |
| 3 | Sorcerer's Robes (226932) | 30.7 |  |  | 3.7 | 34.3 | 34.4 | 35.9 | top, guide |  |
| 4 | Robes of Dark Summons (280057) | 34.9 |  |  |  | 34.9 | 34.8 | 15.4 | top, guide |  |
| 5 | Alanna's Embrace (13314) | 32.2 |  |  |  | 32.2 | 32.2 | 33.8 | top |  |
| 6 | Vest of Unshackled Beasts (278541) | 30.6 |  |  |  | 30.6 | 30.8 | 32.4 | top |  |
| 7 | Robe of Withered Boughs (278236) | 28.0 |  |  |  | 28.0 | 27.9 | 29.4 | top |  |
| 8 | Master's Vest of Fiery Wrath (10246, suffix 1903) | 28.4 |  |  |  | 28.4 | 27.9 | 29.4 | top |  |
| 9 | Master's Robe of Fiery Wrath (10254, suffix 1903) | 28.4 |  |  |  | 28.4 | 27.9 | 29.4 | top |  |
| 10 | Eternal Chestguard of Fiery Wrath (14328, suffix 1903) | 28.4 |  |  |  | 28.4 | 27.9 | 29.4 | top |  |
| 11 | Eternal Wraps of Fiery Wrath (14336, suffix 1903) | 28.4 |  |  |  | 28.4 | 27.9 | 29.4 | top |  |
| 12 | Robes of Fiery Devastation (279266) | 27.6 |  |  |  | 27.6 | 27.7 | 29.2 | top, guide |  |
| 13 | High Councillor's Tunic of Fiery Wrath (10135, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 14 | High Councillor's Robe of Fiery Wrath (10143, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 15 | Resplendent Tunic of Fiery Wrath (14318, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 16 | Resplendent Robes of Fiery Wrath (14326, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 17 | Elegant Robes of Fiery Wrath (10215, suffix 1901) | 27.0 |  |  |  | 27.0 | 26.6 | 27.9 | top |  |
| 18 | Elegant Tunic of Fiery Wrath (10218, suffix 1901) | 27.0 |  |  |  | 27.0 | 26.6 | 27.9 | top |  |
| 19 | Celestial Tunic of Fiery Wrath (14308, suffix 1901) | 27.0 |  |  |  | 27.0 | 26.6 | 27.9 | top |  |
| 20 | Celestial Silk Robes of Fiery Wrath (14317, suffix 1901) | 27.0 |  |  |  | 27.0 | 26.6 | 27.9 | top |  |
| 23 | Bonecaster's Shroud of Fiery Wrath (14303, suffix 1900) | 25.6 |  |  |  | 25.6 | 25.2 | 26.5 | top |  |
| 25 | Magister's Robes (16688) | 20.7 |  |  | 4.2 | 24.9 | 25.2 | 26.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Robe of Everlasting Night (18385) | 24.9 |  |  |  | 24.9 | 24.8 | 26.1 | guide |  |
| 32 | The Postmaster's Tunic (13388) | 22.0 |  |  | 2.5 | 24.5 | 24.5 | 25.6 | set partner |  |
| 44 | Necropile Robe (14626) | 16.9 |  |  | 4.2 | 21.2 | 21.1 | 21.9 | set partner |  |
| 45 | Devout Robe (16690) | 16.5 |  |  | 4.3 | 20.8 | 21.0 | 21.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Dreadmist Robe (16700) | 14.4 |  |  | 4.2 | 18.7 | 18.9 | 19.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Ironweave Robe (22301) | 10.8 |  |  |  | 10.8 | 11.0 | 11.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 81 | Robe of Winter Night (14136) | 5.3 |  |  |  | 5.3 | 5.6 | 5.9 | guide |  |
| 96 | Freezing Lich Robes (14340) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | guide |  |
| 99 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 337 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Court Bindings (279047) | 34.0 |  |  |  | 34.0 | 33.7 | 23.6 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19595) | 19.6 |  |  |  | 19.6 | 19.5 | 20.4 | top |  |
| 3 | Sorcerer's Bindings (226929) | 15.3 |  |  | 3.7 | 19.0 | 19.0 | 19.8 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19596) | 17.3 |  |  |  | 17.3 | 17.1 | 18.0 | top |  |
| 5 | Moonwake Bands (278210) | 16.1 |  |  |  | 16.1 | 16.0 | 16.8 | top |  |
| 6 | High Councillor's Bracers of Fiery Wrath (10136, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 7 | Elegant Bracers of Fiery Wrath (10213, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 8 | Master's Bracers of Fiery Wrath (10248, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 9 | Flameweave Cuffs of Fiery Wrath (11766, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 10 | Tearfall Bracers of Fiery Wrath (13409, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 11 | Eternal Bindings of Fiery Wrath (14330, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 12 | Celestial Bindings of Fiery Wrath (14311, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 13 | Resplendent Bracelets of Fiery Wrath (14320, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 14 | Magister's Bindings (16683) | 9.1 |  |  | 4.2 | 13.4 | 13.5 | 14.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Necropile Cuffs (14629) | 9.1 |  |  | 4.2 | 13.4 | 13.5 | 13.9 | top |  |
| 16 | Sublime Wristguards (18497) | 13.2 |  |  |  | 13.2 | 13.2 | 13.9 | top, guide |  |
| 17 | Councillor's Cuffs of Fiery Wrath (10096, suffix 1887) | 13.2 |  |  |  | 13.2 | 12.9 | 13.6 | top |  |
| 18 | Mystical Bracers of Fiery Wrath (10173, suffix 1887) | 13.2 |  |  |  | 13.2 | 12.9 | 13.6 | top |  |
| 19 | Bonecaster's Bindings of Fiery Wrath (14301, suffix 1887) | 13.2 |  |  |  | 13.2 | 12.9 | 13.6 | top |  |
| 20 | Dreadmist Bracers (16703) | 8.6 |  |  | 4.2 | 12.8 | 12.9 | 13.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Netherflame Cuffs (254065) | 12.4 |  |  |  | 12.4 | 12.4 | 13.0 | guide |  |
| 22 | Runecloth Cuffs (254123) | 11.8 |  |  |  | 11.8 | 11.8 | 12.4 | guide |  |
| 26 | Devout Bracers (16697) | 7.3 |  |  | 4.3 | 11.7 | 11.6 | 12.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Manacle Cuffs (11962) | 10.9 |  |  |  | 10.9 | 11.1 | 11.7 | guide |  |
| 32 | Ironweave Bracers (22313) | 8.8 |  |  |  | 8.8 | 9.0 | 3.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 35 | Shallow Bindings (275390) | 7.8 |  |  |  | 7.8 | 7.6 | 8.0 | guide |  |
| 49 | Netherfroth Cuffs (254063) | 3.6 |  |  |  | 3.6 | 3.7 | 3.9 | guide |  |

## hands (28 of 380 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Gloves (280451) | 28.8 |  |  | 9.6 | 38.5 | 38.6 | 28.2 | top, guide: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Gauntlets (226930) | 26.4 |  |  | 3.7 | 30.1 | 30.2 | 19.7 | top, current |  |
| 3 | Inferno Gloves (18408) | 26.4 |  |  |  | 26.4 | 26.2 | 27.6 | top, guide |  |
| 4 | Manaflare Gloves (273905) | 26.1 |  |  |  | 26.1 | 26.2 | 16.9 | top |  |
| 5 | Sandworm Skin Gloves (20716) | 21.1 |  |  |  | 21.1 | 20.8 | 21.9 | top |  |
| 6 | Hands of Power (13253) | 20.9 |  |  |  | 20.9 | 20.7 | 21.7 | top, guide |  |
| 7 | High Councillor's Gloves of Fiery Wrath (10140, suffix 1895) | 20.8 |  |  |  | 20.8 | 20.4 | 21.5 | top |  |
| 8 | Master's Gloves of Fiery Wrath (10251, suffix 1895) | 20.8 |  |  |  | 20.8 | 20.4 | 21.5 | top |  |
| 9 | Eternal Gloves of Fiery Wrath (14333, suffix 1895) | 20.8 |  |  |  | 20.8 | 20.4 | 21.5 | top |  |
| 10 | Dreadmist Wraps (16705) | 16.6 |  |  | 4.2 | 20.8 | 20.9 | 9.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Elegant Gloves of Fiery Wrath (10214, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 12 | Atal'ai Gloves of Fiery Wrath (10787, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 13 | Celestial Handwraps of Fiery Wrath (14314, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 14 | Resplendent Gauntlets of Fiery Wrath (14323, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 15 | Fiery Gloves (254099) | 18.2 |  |  |  | 18.2 | 18.1 | 19.0 | top |  |
| 16 | Compound Gloves (287018) | 18.9 |  |  |  | 18.9 | 18.9 | 8.0 | top |  |
| 17 | Councillor's Gloves of Fiery Wrath (10099, suffix 1892) | 18.0 |  |  |  | 18.0 | 17.7 | 18.6 | top |  |
| 18 | Bonecaster's Gloves of Fiery Wrath (14302, suffix 1892) | 18.0 |  |  |  | 18.0 | 17.7 | 18.6 | top |  |
| 19 | Last Seer's Handwraps (278508) | 17.5 |  |  |  | 17.5 | 17.6 | 18.5 | top |  |
| 20 | Brightspark Gloves (18387) | 16.8 |  |  |  | 16.8 | 17.2 | 18.4 | top |  |
| 21 | Gordok's Handwraps (18369) | 16.6 |  |  |  | 16.6 | 16.6 | 17.7 | top |  |
| 22 | Theramore Handwraps (271945) | 16.4 |  |  |  | 16.4 | 16.8 | 17.7 | top |  |
| 23 | Mana Shaping Handwraps (22256) | 16.6 |  |  |  | 16.6 | 16.5 | 17.4 | top |  |
| 24 | Magister's Gloves (16684) | 12.4 |  |  | 4.2 | 16.6 | 16.6 | 17.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Devout Gloves (16692) | 9.7 |  |  | 4.3 | 14.1 | 14.0 | 14.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Ironweave Gloves (22304) | 9.2 |  |  |  | 9.2 | 9.3 | 9.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 51 | Shivery Handwraps (18693) | 6.2 |  |  |  | 6.2 | 6.3 | 6.6 | guide |  |
| 56 | Frothing Gloves (254097) | 5.3 |  |  |  | 5.3 | 5.4 | 5.6 | guide |  |

## waist (29 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 37.6 |  |  |  | 37.6 | 37.8 | 27.9 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 30.9 |  |  |  | 30.9 | 31.1 | 33.1 | top, guide |  |
| 3 | Highlander's Cloth Girdle (20047) | 22.7 |  |  | 3.4 | 26.1 | 26.1 | 27.7 | top |  |
| 4 | Magician's Cord (272393) | 23.0 |  |  |  | 23.0 | 23.2 | 24.4 | top, guide |  |
| 5 | Ban'thok Sash (11662) | 23.6 |  |  |  | 23.6 | 23.8 | 13.2 | top, guide |  |
| 6 | Webwoven Sash (278659) | 23.4 |  |  |  | 23.4 | 23.1 | 12.4 | top |  |
| 7 | Sorcerer's Belt (226934) | 18.1 |  |  | 3.7 | 21.8 | 21.9 | 22.8 | top, guide |  |
| 8 | Belt of Restorative Gales (278272) | 20.8 |  |  |  | 20.8 | 20.7 | 21.7 | top |  |
| 9 | Master's Belt of Fiery Wrath (10255, suffix 1895) | 20.8 |  |  |  | 20.8 | 20.4 | 21.5 | top |  |
| 10 | Eternal Cord of Fiery Wrath (14337, suffix 1895) | 20.8 |  |  |  | 20.8 | 20.4 | 21.5 | top |  |
| 11 | High Councillor's Sash of Fiery Wrath (10144, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 12 | Elegant Belt of Fiery Wrath (10216, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 13 | Resplendent Belt of Fiery Wrath (14327, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 14 | Magister's Belt (16685) | 14.9 |  |  | 4.2 | 19.1 | 19.4 | 20.2 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Highlander's Cloth Girdle (20097) | 18.7 |  |  |  | 18.7 | 18.9 | 20.2 | top |  |
| 16 | Dreadmist Belt (16702) | 14.7 |  |  | 4.2 | 18.9 | 19.0 | 19.7 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Clutch of Andros (13956) | 18.7 |  |  |  | 18.7 | 19.2 | 8.3 | top |  |
| 18 | Cincture of Possession (278428) | 18.1 |  |  |  | 18.1 | 18.1 | 19.1 | top |  |
| 19 | Dustfeather Sash (12589) | 17.9 |  |  |  | 17.9 | 18.0 | 19.0 | top |  |
| 20 | Bonecaster's Belt of Fiery Wrath (14304, suffix 1892) | 18.0 |  |  |  | 18.0 | 17.7 | 18.6 | top |  |
| 21 | Celestial Belt of Fiery Wrath (14309, suffix 1892) | 18.0 |  |  |  | 18.0 | 17.7 | 18.6 | top |  |
| 22 | Deeproar Cord (280011) | 17.0 |  |  |  | 17.0 | 17.2 | 18.4 | top |  |
| 23 | Fiery Waistcord (254085) | 16.7 |  |  |  | 16.7 | 16.7 | 17.6 | top, guide |  |
| 27 | Devout Belt (16696) | 12.0 |  |  | 4.3 | 16.3 | 16.5 | 17.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Sash of the Burning Heart (11807) | 15.0 |  |  |  | 15.0 | 14.9 | 15.6 | guide |  |
| 31 | Thuzadin Sash (18740) | 14.7 |  |  |  | 14.7 | 14.7 | 15.4 | guide |  |
| 41 | Oddly Magical Belt (18475) | 11.3 |  |  |  | 11.3 | 11.1 | 11.7 | guide |  |
| 46 | Ironweave Belt (22306) | 9.2 |  |  |  | 9.2 | 9.3 | 9.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 57 | Frothing Waistcord (254083) | 3.9 |  |  |  | 3.9 | 4.0 | 4.2 | guide |  |

## legs (28 of 420 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Pants (280453) | 32.1 |  |  | 9.6 | 41.7 | 41.6 | 43.2 | top, guide: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Wildweave Pants (278389) | 38.7 |  |  |  | 38.7 | 38.9 | 29.1 | top | yes |
| 3 | Sorcerer's Leggings (226933) | 32.4 |  |  | 3.7 | 36.1 | 36.1 | 25.9 | top, current |  |
| 4 | Moonscribe Trousers (278520) | 32.0 |  |  |  | 32.0 | 32.2 | 33.8 | top |  |
| 5 | Manaflare Pants (273904) | 30.8 |  |  |  | 30.8 | 30.7 | 32.3 | top |  |
| 6 | Sentinel's Silk Leggings (22752) | 28.7 |  |  |  | 28.7 | 28.6 | 30.0 | top |  |
| 7 | Master's Leggings of Fiery Wrath (10252, suffix 1903) | 28.4 |  |  |  | 28.4 | 27.9 | 29.4 | top |  |
| 8 | Dreadspun Legwraps (278934) | 27.8 |  |  |  | 27.8 | 27.5 | 29.2 | top |  |
| 9 | High Councillor's Pants of Fiery Wrath (10141, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 10 | Elegant Leggings of Fiery Wrath (10217, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 11 | Eternal Sarong of Fiery Wrath (14334, suffix 1902) | 27.7 |  |  |  | 27.7 | 27.2 | 28.6 | top |  |
| 12 | Magister's Leggings (16687) | 23.7 |  |  | 4.2 | 27.9 | 28.0 | 18.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Skyshroud Leggings (13170) | 26.0 |  |  |  | 26.0 | 25.9 | 27.2 | top, guide |  |
| 14 | Councillor's Pants of Fiery Wrath (10101, suffix 1900) | 25.6 |  |  |  | 25.6 | 25.2 | 26.5 | top |  |
| 15 | Celestial Kilt of Fiery Wrath (14315, suffix 1900) | 25.6 |  |  |  | 25.6 | 25.2 | 26.5 | top |  |
| 16 | Resplendent Sarong of Fiery Wrath (14324, suffix 1900) | 25.6 |  |  |  | 25.6 | 25.2 | 26.5 | top |  |
| 17 | Mystical Leggings of Fiery Wrath (10177, suffix 1899) | 24.9 |  |  |  | 24.9 | 24.5 | 25.8 | top |  |
| 18 | Arachnidian Legguards of Fiery Wrath (14295, suffix 1899) | 24.9 |  |  |  | 24.9 | 24.5 | 25.8 | top |  |
| 19 | Bonecaster's Sarong of Fiery Wrath (14305, suffix 1899) | 24.9 |  |  |  | 24.9 | 24.5 | 25.8 | top |  |
| 20 | Cindercloth Pants (14045) | 22.8 |  |  |  | 22.8 | 22.7 | 23.9 | top |  |
| 21 | Duskwoven Pants of Fiery Wrath (10064, suffix 1897) | 22.8 |  |  |  | 22.8 | 22.5 | 23.6 | top |  |
| 23 | Spiritshroud Leggings (12965) | 21.9 |  |  |  | 21.9 | 21.8 | 22.9 | guide |  |
| 24 | The Postmaster's Trousers (13389) | 19.1 |  |  | 2.5 | 21.6 | 21.7 | 22.6 | set partner |  |
| 27 | Dreadmist Leggings (16699) | 16.8 |  |  | 4.2 | 21.0 | 20.9 | 21.7 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Devout Skirt (16694) | 14.6 |  |  | 4.3 | 19.0 | 18.9 | 19.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Necropile Leggings (14632) | 14.4 |  |  | 4.2 | 18.6 | 18.7 | 19.4 | set partner |  |
| 35 | Leggings of Curation (280025) | 18.2 |  |  |  | 18.2 | 17.8 | 18.9 | guide |  |
| 38 | Ironweave Pants (22303) | 17.1 |  |  |  | 17.1 | 17.5 | 6.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (30 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 23.9 |  |  | 9.6 | 33.5 | 33.4 | 34.6 | top, guide: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Sandals (226931) | 22.6 |  |  | 3.7 | 26.3 | 26.3 | 27.4 | top, current |  |
| 3 | Manaflare Boots (273907) | 22.0 |  |  |  | 22.0 | 22.0 | 23.1 | top |  |
| 4 | Kayser's Boots of Precision (22231) | 21.1 |  |  |  | 21.1 | 21.5 | 10.8 | top, guide |  |
| 5 | Master's Boots of Fiery Wrath (10247, suffix 1895) | 20.8 |  |  |  | 20.8 | 20.4 | 21.5 | top |  |
| 6 | Fire Striders (13369) | 20.7 |  |  |  | 20.7 | 20.4 | 21.4 | top, guide |  |
| 7 | High Councillor's Boots of Fiery Wrath (10137, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 8 | Eternal Boots of Fiery Wrath (14329, suffix 1894) | 20.1 |  |  |  | 20.1 | 19.8 | 20.8 | top |  |
| 9 | Dragonrider Boots (18102) | 19.1 |  |  |  | 19.1 | 19.2 | 20.2 | top, guide |  |
| 10 | Omnicast Boots (11822) | 18.9 |  |  |  | 18.9 | 18.9 | 19.9 | top, guide |  |
| 11 | Elegant Boots of Fiery Wrath (10211, suffix 1893) | 18.7 |  |  |  | 18.7 | 18.4 | 19.3 | top |  |
| 12 | Celestial Slippers of Fiery Wrath (14310, suffix 1893) | 18.7 |  |  |  | 18.7 | 18.4 | 19.3 | top |  |
| 13 | Resplendent Boots of Fiery Wrath (14319, suffix 1893) | 18.7 |  |  |  | 18.7 | 18.4 | 19.3 | top |  |
| 14 | Necropile Boots (14631) | 14.3 |  |  | 4.2 | 18.6 | 18.5 | 19.2 | top |  |
| 15 | Magister's Boots (16682) | 13.8 |  |  | 4.2 | 18.0 | 18.0 | 18.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Councillor's Boots of Fiery Wrath (10095, suffix 1892) | 18.0 |  |  |  | 18.0 | 17.7 | 18.6 | top |  |
| 17 | Footwraps of Serenity (278455) | 17.6 |  |  |  | 17.6 | 17.4 | 18.6 | top |  |
| 18 | Fiery Sandals (254111) | 17.4 |  |  |  | 17.4 | 17.4 | 18.3 | top, guide |  |
| 19 | Mystical Boots of Fiery Wrath (10179, suffix 1891) | 16.6 |  |  |  | 16.6 | 16.3 | 17.2 | top |  |
| 20 | Bonecaster's Boots of Fiery Wrath (14299, suffix 1891) | 16.6 |  |  |  | 16.6 | 16.3 | 17.2 | top |  |
| 21 | Venomspew Footpads (275606) | 16.6 |  |  |  | 16.6 | 16.2 | 17.1 | top |  |
| 25 | The Postmaster's Treads (13391) | 13.1 |  |  | 2.5 | 15.6 | 15.7 | 16.4 | set partner |  |
| 26 | Ironweave Boots (22311) | 15.5 |  |  |  | 15.5 | 15.8 | 4.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 29 | Highlander's Cloth Boots (20054) | 11.7 |  |  | 3.4 | 15.1 | 15.1 | 15.7 | set partner |  |
| 32 | Dreadmist Sandals (16704) | 10.5 |  |  | 4.2 | 14.7 | 14.6 | 15.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Devout Sandals (16691) | 9.0 |  |  | 4.3 | 13.4 | 13.3 | 13.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Stormcloth Boots (10039) | 5.7 |  |  |  | 5.7 | 5.6 | 5.8 | unvalued: set not in the sim |  |
| 60 | Riptide Shoes (18307) | 3.9 |  |  |  | 3.9 | 4.1 | 4.3 | guide |  |
| 61 | Frothing Sandals (254109) | 3.9 |  |  |  | 3.9 | 4.0 | 4.2 | guide |  |
| 69 | Rime-encrusted Boots (279268) | 2.6 |  |  |  | 2.6 | 2.4 | 2.5 | guide |  |

## finger (29 of 627 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 22.4 |  |  |  | 22.4 | 22.3 | 23.8 | top, guide | yes |
| 2 | Channeler's Ring (272406) | 23.1 |  |  |  | 23.1 | 23.3 | 12.7 | top, current |  |
| 3 | Band of the Bound Wyrm (278395) | 23.3 |  |  |  | 23.3 | 23.2 | 10.2 | top, current | yes |
| 4 | Watcher's Signet of Brilliance (275977) | 21.0 |  |  |  | 21.0 | 20.9 | 22.4 | top |  |
| 5 | Don Julio's Band (19325) | 21.5 |  |  |  | 21.5 | 21.8 | 11.4 | top |  |
| 6 | Flaming Band of Intellect (12926, suffix 176) | 20.6 |  |  |  | 20.6 | 20.5 | 21.6 | top, guide |  |
| 7 | Dragonslayer's Signet (18403) | 19.7 |  |  |  | 19.7 | 20.0 | 21.4 | top |  |
| 8 | Rune Band of Wizardry (22339) | 20.3 |  |  |  | 20.3 | 20.3 | 9.5 | top, guide |  |
| 9 | Don Rodrigo's Band (21563) | 18.3 |  |  |  | 18.3 | 18.3 | 19.6 | top |  |
| 10 | Songstone of Ironforge (12543) | 18.7 |  |  |  | 18.7 | 18.6 | 19.5 | top, guide |  |
| 11 | Don Mauricio's Band of Domination (22433) | 18.2 |  |  |  | 18.2 | 18.2 | 19.5 | top, guide |  |
| 12 | Tracker's Signet of Brilliance (275973) | 17.5 |  |  |  | 17.5 | 17.5 | 18.7 | top |  |
| 13 | Initiate's Signet of Brilliance (275969) | 16.0 |  |  |  | 16.0 | 16.1 | 17.3 | top |  |
| 14 | Maiden's Circle (13001) | 16.3 |  |  |  | 16.3 | 16.1 | 17.0 | top, guide |  |
| 15 | Ring of Demonic Guile (18314) | 16.6 |  |  |  | 16.6 | 16.9 | 6.0 | top, guide |  |
| 16 | Gloomrunner's Ring (278426) | 16.7 |  |  |  | 16.7 | 16.9 | 0.0 | top |  |
| 17 | Jereman's Bauble (275738) | 15.9 |  |  |  | 15.9 | 15.9 | 16.6 | top, guide |  |
| 18 | Band of the Damned (276073) | 15.8 |  |  |  | 15.8 | 15.7 | 16.5 | top, guide |  |
| 19 | Amalgam's Band (22326) | 13.9 |  |  |  | 13.9 | 14.1 | 15.3 | top |  |
| 20 | Loop of Lingering Echoes (278433) | 13.6 |  |  |  | 13.6 | 13.9 | 14.9 | top |  |
| 21 | The Postmaster's Seal (13392) | 11.9 |  |  | 2.5 | 14.4 | 14.2 | 14.8 | top, guide |  |
| 22 | Ring of Feral Hunger (279512) | 13.2 |  |  |  | 13.2 | 13.2 | 13.9 | top |  |
| 23 | Ring of Violet Diamonds (278921) | 13.4 |  |  |  | 13.4 | 13.2 | 13.9 | top |  |
| 24 | Votive Ring (278519) | 13.2 |  |  |  | 13.2 | 13.1 | 13.8 | top |  |
| 26 | Band of Rumination (18103) | 12.3 |  |  |  | 12.3 | 12.3 | 13.4 | top |  |
| 27 | Seal of Rivendare (13345) | 12.4 |  |  |  | 12.4 | 12.7 | 13.3 | top |  |
| 78 | Signet of the Soulless Rider (284102) | 6.7 |  |  |  | 6.7 | 6.7 | 1.1 | unvalued: set not in the sim |  |
| 119 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 158 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (60 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 10.4 | 11.4 |  |  | 21.8 | 22.0 | 22.8 | top |  |
| 2 | Eye of the Beast (13968) | 10.4 | 8.1 |  |  | 18.5 | 18.7 | 19.6 | top, current |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top | yes |
| 4 | Weakness Analyzer (272438) | 12.7 | 2.6 |  |  | 15.3 | 15.1 | 15.7 | top, current | yes |
| 5 | Prism of Duality (278304) | 13.4 |  |  |  | 13.4 | 13.5 | 0.0 | top |  |
| 6 | Cleansed Vilebranch Icon (270276) | 10.8 |  |  |  | 10.8 | 10.8 | 11.6 | top, guide |  |
| 7 | Smolderweb's Eye (13213) | 11.1 |  |  |  | 11.1 | 11.2 | 0.0 | top, guide |  |
| 8 | Briarwood Reed (12930) | 10.6 |  |  |  | 10.6 | 10.4 | 11.0 | top, guide |  |
| 9 | Zarla's Snack Pouch (276744) | 7.8 |  |  |  | 7.8 | 7.6 | 8.0 | top, guide |  |
| 10 | Cleansed Vilebranch Medallion (270275) | 7.8 |  |  |  | 7.8 | 7.9 | 0.0 | top, guide |  |
| 11 | Barov Peasant Caller (14023) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 12 | Draconic Infused Emblem (22268) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | top |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 14 | Cannonball Runner (13382) | 5.6 |  |  |  | 5.6 | 5.6 | 0.0 | top, unvalued: unmodelled use |  |
| 15 | Serenity Field (272439) | 4.9 |  |  |  | 4.9 | 4.9 | 5.1 | top |  |
| 16 | Uther's Strength (11302) | 4.2 |  |  |  | 4.2 | 4.2 | 4.4 | top |  |
| 17 | Smokey's Lighter (13171) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | top |  |
| 18 | Shard of the Scale (17064) | 3.7 |  |  |  | 3.7 | 3.6 | 4.0 | top |  |
| 19 | Linken's Boomerang (11905) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | top |  |
| 20 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | top |  |
| 21 | Second Wind (11819) | 3.5 | 0.1 |  |  | 3.6 | 3.5 | 3.7 | top |  |
| 22 | Burst of Knowledge (11832) | 3.0 | 0.1 |  |  | 3.0 | 3.0 | 3.3 | top |  |
| 23 | Everlook Pathcarver (274759) | 0.0 | 2.7 |  |  | 2.7 | 2.7 | 2.7 | top |  |
| 25 | Mindtap Talisman (18371) | 2.2 |  |  |  | 2.2 | 2.2 | 2.4 | top |  |
| 30 | Ankh of Life (1713) | 1.6 |  |  |  | 1.6 | 1.4 | 1.5 | unvalued: unmodelled use |  |
| 33 | Thunderbrew's Boot Flask (744) | 1.0 |  |  |  | 1.0 | 1.0 | 1.0 | unvalued: unmodelled use |  |
| 36 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 48 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (39 of 621 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Elemental Mage Staff (944) | 93.7 |  |  |  | 93.7 | 92.9 | 97.7 | top, top two-hand, current | yes |
| 2 | Ironbark Staff (20069) | 88.9 |  |  |  | 88.9 | 88.4 | 93.7 | top, top two-hand |  |
| 3 | Eventide Blade (278221) | 76.8 |  |  |  | 76.8 | 75.8 | 80.1 | top, top one-hand |  |
| 4 | Soulrip Staff (278229) | 76.4 |  |  |  | 76.4 | 75.3 | 79.1 | top, top two-hand |  |
| 5 | Dream's Divide (279513) | 78.2 |  |  |  | 78.2 | 77.4 | 69.6 | top, top one-hand |  |
| 6 | Sageclaw (20070) | 72.5 |  |  |  | 72.5 | 71.7 | 75.7 | top, top one-hand |  |
| 7 | Rod of the Ogre Magi (18534) | 70.7 |  |  |  | 70.7 | 70.2 | 74.2 | top, top two-hand |  |
| 8 | Nanaya's Control Spire (280023) | 70.6 |  |  |  | 70.6 | 69.9 | 73.7 | top, top two-hand |  |
| 9 | Stoneflower Staff (18353) | 69.4 |  |  |  | 69.4 | 69.2 | 73.1 | top, top two-hand |  |
| 10 | Headmaster's Charge (13937) | 66.2 | 4.3 |  |  | 70.5 | 69.2 | 72.5 | top, top two-hand |  |
| 11 | Staff of Sorrow (280082) | 72.0 |  |  |  | 72.0 | 71.5 | 57.4 | top, top two-hand |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 70.4 |  |  |  | 70.4 | 70.1 | 61.9 | top, top two-hand |  |
| 13 | Crackling Staff (19102) | 62.2 |  |  |  | 62.2 | 61.9 | 65.1 | top, top two-hand |  |
| 14 | Trindlehaven Staff (13161) | 61.7 |  |  |  | 61.7 | 61.3 | 64.6 | top, top two-hand |  |
| 15 | Wit's Edge (276632) | 61.8 |  |  |  | 61.8 | 60.9 | 64.1 | top, top one-hand |  |
| 16 | Witchblade (13964) | 60.4 |  |  |  | 60.4 | 59.6 | 62.7 | top, top one-hand, guide |  |
| 17 | Kindling Stave (11750) | 57.6 |  |  |  | 57.6 | 57.2 | 60.5 | top |  |
| 18 | Flarethorn (22266) | 58.1 |  |  |  | 58.1 | 57.3 | 60.2 | top, top one-hand, guide |  |
| 19 | Grove Subjugator's Blade (287034) | 57.1 |  |  |  | 57.1 | 56.6 | 59.9 | top, top one-hand, guide |  |
| 20 | Gallowsbough (278664) | 56.1 |  |  |  | 56.1 | 55.8 | 58.6 | top |  |
| 21 | Dancing Sliver (15854) | 56.6 |  |  |  | 56.6 | 55.7 | 58.5 | top |  |
| 23 | Clever Expeditionary's Spellblade (271928) | 55.9 |  |  |  | 55.9 | 55.2 | 58.1 | top one-hand |  |
| 24 | Inventor's Focal Sword (17719) | 52.8 |  |  |  | 52.8 | 52.2 | 55.3 | top one-hand |  |
| 26 | Spire of the Stoneshaper (12532) | 52.0 |  |  |  | 52.0 | 51.6 | 54.3 | unvalued: unmodelled use |  |
| 27 | Blade of Eternal Darkness (17780) | 43.8 | 7.4 |  |  | 51.1 | 50.4 | 52.7 | top one-hand |  |
| 28 | Mind Carver (18396) | 50.9 |  |  |  | 50.9 | 50.0 | 52.6 | guide |  |
| 29 | Blade of Necromancy (22332) | 50.9 |  |  |  | 50.9 | 50.0 | 52.6 | guide |  |
| 30 | Arbiter's Blade (11784) | 52.2 |  |  |  | 52.2 | 51.7 | 46.1 | top one-hand, guide |  |
| 87 | Ironwood Blade (279259) | 11.1 |  |  |  | 11.1 | 11.2 | 0.0 | guide |  |
| 105 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 107 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 111 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 112 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 115 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 116 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 121 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 150 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 166 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 195 | Blade of Senseless Slaughter (284101) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## offhand (25 of 569 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of Fiery Arcana (19311) | 25.6 |  |  |  | 25.6 | 25.2 | 26.5 | top, guide |  |
| 2 | Ancient Cornerstone Grimoire (17067) | 20.6 |  |  |  | 20.6 | 20.6 | 21.6 | top, unvalued: unmodelled use |  |
| 3 | Therazane's Touch (19315) | 20.5 |  |  |  | 20.5 | 20.2 | 21.2 | top |  |
| 4 | Obsidian Bauble (18316) | 19.4 |  |  |  | 19.4 | 19.4 | 20.6 | top, guide |  |
| 5 | Scepter of Interminable Focus (22329) | 20.2 |  |  |  | 20.2 | 20.4 | 15.9 | top |  |
| 6 | High Councillor's Scepter of Fiery Wrath (15941, suffix 1890) | 15.9 |  |  |  | 15.9 | 15.7 | 16.5 | top |  |
| 7 | Master's Rod of Fiery Wrath (15942, suffix 1890) | 15.9 |  |  |  | 15.9 | 15.7 | 16.5 | top |  |
| 8 | Eternal Rod of Fiery Wrath (15989, suffix 1890) | 15.9 |  |  |  | 15.9 | 15.7 | 16.5 | top |  |
| 9 | Tome of the Lost (22253) | 15.5 |  |  |  | 15.5 | 15.4 | 16.2 | top, guide |  |
| 10 | Spirit of Aquementas (11904) | 14.8 |  |  |  | 14.8 | 14.6 | 15.4 | top, guide |  |
| 11 | Drakestone of Fiery Wrath (10796, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 12 | Mystical Orb of Fiery Wrath (15938, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 13 | Councillor's Scepter of Fiery Wrath (15939, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 14 | Elegant Scepter of Fiery Wrath (15940, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 15 | Bonecaster's Star of Fiery Wrath (15986, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 16 | Astral Orb of Fiery Wrath (15987, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 17 | Resplendent Orb of Fiery Wrath (15988, suffix 1889) | 14.5 |  |  |  | 14.5 | 14.3 | 15.0 | top |  |
| 18 | Duskwoven Branch of Fiery Wrath (15936, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 19 | Opulent Scepter of Fiery Wrath (15984, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 20 | Arachnidian Branch of Fiery Wrath (15985, suffix 1888) | 13.8 |  |  |  | 13.8 | 13.6 | 14.3 | top |  |
| 31 | Penelope's Rose (15805) | 10.6 |  |  |  | 10.6 | 10.7 | 11.2 | guide |  |
| 42 | Book of the Dead (13353) | 7.3 |  |  |  | 7.3 | 7.5 | 7.8 | unvalued: unmodelled use |  |
| 54 | Lapidis Tankard of Tidesippe (4696) | 4.1 |  |  |  | 4.1 | 4.0 | 4.1 | unvalued: unmodelled use |  |
| 55 | Tome of the Ice Lord (19310) | 3.6 |  |  |  | 3.6 | 3.8 | 4.0 | guide |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (22 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 12.0 |  |  |  | 12.0 | 12.0 | 12.6 | top |  |
| 2 | Sorrow's Reflection (278667) | 10.1 |  |  |  | 10.1 | 10.1 | 10.8 | top |  |
| 3 | Bonecreeper Stylus (13938) | 9.8 |  |  |  | 9.8 | 9.7 | 10.2 | top, guide |  |
| 4 | Pyric Caduceus (11748) | 9.4 |  |  |  | 9.4 | 9.2 | 9.7 | top |  |
| 5 | Oblivion's Touch (18761) | 9.1 |  |  |  | 9.1 | 9.2 | 9.7 | top, guide |  |
| 6 | Lunar Wand of Fiery Wrath (15283, suffix 1883) | 9.0 |  |  |  | 9.0 | 8.9 | 9.3 | top |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 7.8 |  |  |  | 7.8 | 7.6 | 8.0 | top, current | yes |
| 8 | Glowstar Rod of Fiery Wrath (15281, suffix 1882) | 7.6 |  |  |  | 7.6 | 7.5 | 7.9 | top |  |
| 9 | Dragon Finger of Fiery Wrath (15282, suffix 1882) | 7.6 |  |  |  | 7.6 | 7.5 | 7.9 | top |  |
| 10 | Felflick's Fire Flicker (275837) | 7.2 |  |  |  | 7.2 | 7.1 | 7.5 | top |  |
| 11 | Tidesong Wand (276735) | 6.8 |  |  |  | 6.8 | 6.9 | 7.5 | top |  |
| 12 | Ivory Wand of Fiery Wrath (15279, suffix 1881) | 6.9 |  |  |  | 6.9 | 6.8 | 7.2 | top |  |
| 13 | Wizard's Hand of Fiery Wrath (15280, suffix 1881) | 6.9 |  |  |  | 6.9 | 6.8 | 7.2 | top |  |
| 14 | Lethtendris's Wand (18301) | 6.4 |  |  |  | 6.4 | 6.3 | 6.6 | top |  |
| 15 | Greater Eternal Wand (249237) | 6.4 |  |  |  | 6.4 | 6.3 | 6.6 | top |  |
| 16 | Sparklance Wand (280031) | 5.7 |  |  |  | 5.7 | 5.7 | 6.2 | top |  |
| 17 | Lesser Eternal Wand (249232) | 5.7 |  |  |  | 5.7 | 5.6 | 5.8 | top |  |
| 18 | Torch of Light (279246) | 5.7 |  |  |  | 5.7 | 5.5 | 5.7 | top, guide |  |
| 19 | Wand of Eternal Light (22254) | 5.3 |  |  |  | 5.3 | 5.3 | 5.6 | top |  |
| 20 | Satyr's Touch (287036) | 5.6 |  |  |  | 5.6 | 5.6 | 0.0 | top |  |
| 21 | Wand of Pale Light (278305) | 4.9 |  |  |  | 4.9 | 4.9 | 5.1 | top |  |
| 29 | Wand of Biting Cold (19108) | 0.2 |  |  |  | 0.2 | 0.2 | 0.2 | guide |  |


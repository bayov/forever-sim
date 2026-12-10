# Shortlist: mage_arcane

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `720498262495fe308891`, in 33s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 12.0% (below 16% spell hit).

Final set: spell hit 16.3% (above 16% spell hit).

Weights per point (the six largest):

- current: Hit 9.1258, Crit 6.2559, SpellPenetration 1.3561, SpellPower 0.5611, SpellDamage 0.5611, Intellect 0.5396
- below 16% spell hit: Hit 9.3681, Crit 6.4748, SpellPenetration 1.3719, SpellPower 0.5669, SpellDamage 0.5669, Intellect 0.5611
- above 16% spell hit: Crit 6.7451, SpellPenetration 1.4252, SpellPower 0.5918, SpellDamage 0.5918, Intellect 0.5807, ArcanePower 0.4937

## head (26 of 418 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Crown (226935) | 35.6 |  |  | 3.2 | 38.8 | 39.7 | 41.1 | top, current | yes |
| 2 | Manaflare Crown (280455) | 32.7 |  |  | 4.3 | 37.0 | 37.9 | 39.2 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Netherwind Crown (16914) | 33.1 |  |  |  | 33.1 | 34.5 | 35.6 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 4 | Crown of the Hollow Queen (278615) | 30.1 |  |  |  | 30.1 | 30.7 | 31.9 | top |  |
| 5 | Tempestwing Circlet (278280) | 29.0 |  |  |  | 29.0 | 30.0 | 31.1 | top |  |
| 6 | Spellweaver's Turban (22267) | 29.0 |  |  |  | 29.0 | 29.7 | 21.1 | top, guide |  |
| 7 | Hood of Twisted Renewal (278247) | 26.0 |  |  |  | 26.0 | 27.3 | 28.2 | top |  |
| 8 | Magister's Crown (16686) | 22.4 |  |  | 3.4 | 25.7 | 26.4 | 27.3 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | The Postmaster's Band (13390) | 22.9 |  |  | 2.4 | 25.3 | 26.2 | 27.0 | top, guide |  |
| 10 | Dreadmist Mask (16698) | 21.5 |  |  | 3.4 | 24.9 | 25.7 | 26.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Starfire Tiara (12604) | 23.6 |  |  |  | 23.6 | 24.2 | 25.3 | top |  |
| 12 | Cap of the Scarlet Savant (12752) | 23.3 |  |  |  | 23.3 | 24.2 | 25.1 | top |  |
| 13 | Crimson Felt Hat (18727) | 23.2 |  |  |  | 23.2 | 23.8 | 24.8 | top, guide |  |
| 14 | Devout Crown (16693) | 18.4 |  |  | 3.4 | 21.8 | 22.6 | 23.2 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Chief Architect's Monocle (11839) | 22.4 |  |  |  | 22.4 | 23.2 | 14.3 | top |  |
| 16 | Crown of the Ogre King (18526) | 21.4 |  |  |  | 21.4 | 22.3 | 23.0 | top |  |
| 17 | Cowl of Dark Ambition (280072) | 20.4 |  |  |  | 20.4 | 20.9 | 21.7 | top, guide |  |
| 18 | Runecloth Headband (13866) | 19.2 |  |  |  | 19.2 | 19.7 | 20.5 | top |  |
| 19 | Eternal Crown of Arcane Wrath (14332, suffix 1827) | 19.1 |  |  |  | 19.1 | 19.3 | 20.2 | top |  |
| 20 | High Councillor's Circlet of Arcane Wrath (10139, suffix 1826) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 22 | Celestial Crown of Arcane Wrath (14312, suffix 1826) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 24 | Dreamweave Circlet (10041) | 18.4 |  |  |  | 18.4 | 19.0 | 19.7 | top |  |
| 40 | Ironweave Cowl (22302) | 14.3 |  |  |  | 14.3 | 14.7 | 15.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 47 | Mooncloth Circlet (14140) | 11.1 |  |  |  | 11.1 | 11.5 | 11.8 | guide |  |
| 63 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (25 of 382 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nacreous Shell Necklace (22403) | 18.5 |  |  |  | 18.5 | 19.0 | 10.0 | top, current | yes |
| 2 | Lady Maye's Pendant (14558) | 16.4 |  |  |  | 16.4 | 16.9 | 17.5 | top, guide |  |
| 3 | Star of Mystaria (12103) | 16.4 |  |  |  | 16.4 | 17.0 | 4.9 | top, guide |  |
| 4 | Shockseed Amulet (278546) | 15.7 |  |  |  | 15.7 | 16.2 | 16.8 | top |  |
| 5 | Onyxia Tooth Pendant (18404) | 15.4 |  |  |  | 15.4 | 15.8 | 6.7 | top |  |
| 6 | Jeweled Amulet of Cainwyn (1443) | 14.1 |  |  |  | 14.1 | 14.7 | 15.2 | top |  |
| 7 | Beads of Ogre Mojo (22149) | 13.8 |  |  |  | 13.8 | 14.1 | 14.7 | top, guide |  |
| 8 | Demon Worshipper's Necklace (287035) | 13.2 |  |  |  | 13.2 | 13.5 | 14.1 | top |  |
| 9 | Orb of the Darkmoon (19426) | 13.2 |  |  |  | 13.2 | 13.4 | 14.0 | top, guide |  |
| 10 | Archlight Talisman (15856) | 12.1 |  |  |  | 12.1 | 12.4 | 12.9 | top |  |
| 11 | Museum Keeper's Chain (281636) | 11.6 |  |  |  | 11.6 | 11.8 | 12.3 | top |  |
| 12 | Horn of Ve'han (275736) | 11.9 |  |  |  | 11.9 | 12.2 | 0.0 | top |  |
| 13 | Tempest Talisman (18317) | 11.2 |  |  |  | 11.2 | 11.7 | 12.1 | top |  |
| 14 | Prismatic Pendant of the Elder (12048, suffix 990397) | 10.6 |  |  |  | 10.6 | 11.0 | 11.4 | top |  |
| 15 | Whisperchain Amulet (278453) | 10.2 |  |  |  | 10.2 | 10.4 | 10.9 | top |  |
| 16 | Elder Magus Pendant (18397) | 10.0 |  |  |  | 10.0 | 10.4 | 10.8 | top |  |
| 17 | Pebble of Kajaro (19599) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 18 | Vermilion Necklace of the Elder (12027, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 19 | Granite Necklace of the Elder (12036, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 20 | Jungle Necklace of the Elder (12046, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 21 | High Order Pendant (281286) | 9.9 |  |  |  | 9.9 | 10.1 | 10.5 | top |  |
| 22 | Emberfury Talisman (12929) | 9.6 |  |  |  | 9.6 | 9.9 | 10.3 | top |  |
| 24 | Illegible Dogtags (274384) | 9.5 |  |  |  | 9.5 | 9.6 | 10.0 | top |  |
| 67 | Lei of Lilies (1315) | 1.5 |  |  |  | 1.5 | 1.8 | 1.8 | unvalued: unmodelled use |  |
| 68 | Lady Alizabeth's Pendant (13002) | 1.5 |  |  |  | 1.5 | 1.8 | 1.8 | guide |  |

## shoulder (25 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Mantle (280454) | 29.4 |  |  | 4.3 | 33.7 | 34.4 | 25.8 | top, guide: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Rugged Mantle of the Timbermaw (227808) | 29.5 |  |  |  | 29.5 | 30.2 | 31.4 | top, current |  |
| 3 | Dreamless Sky Epaulets (278441) | 30.1 |  |  |  | 30.1 | 30.8 | 22.3 | top |  |
| 4 | Manaflare Mantle (273906) | 27.4 |  |  |  | 27.4 | 28.0 | 20.4 | top |  |
| 5 | Mantle of the Timbermaw (19050) | 22.8 |  |  |  | 22.8 | 23.4 | 24.4 | top, guide |  |
| 6 | Sorcerer's Mantle (226936) | 18.8 |  |  | 3.2 | 22.0 | 22.6 | 23.4 | top, guide |  |
| 7 | Theramore Shoulderpads (271953) | 21.3 |  |  |  | 21.3 | 22.0 | 22.8 | top |  |
| 8 | Soulstealer Mantle (13374) | 21.0 |  |  |  | 21.0 | 21.7 | 12.8 | top, guide |  |
| 9 | Shroud of the Nathrezim (18720) | 19.6 |  |  |  | 19.6 | 20.4 | 21.1 | top, guide |  |
| 10 | Burial Shawl (18681) | 19.9 |  |  |  | 19.9 | 20.3 | 21.1 | top, guide |  |
| 11 | Magister's Mantle (16689) | 16.4 |  |  | 3.4 | 19.7 | 20.2 | 20.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Sunderseer Mantle (13185) | 18.9 |  |  |  | 18.9 | 19.5 | 20.2 | top, guide |  |
| 13 | Highlander's Epaulets (20061) | 16.3 |  |  | 2.0 | 18.3 | 19.2 | 19.7 | top |  |
| 14 | Spritewing Mantle (278263) | 18.3 |  |  |  | 18.3 | 18.9 | 19.6 | top |  |
| 15 | Thuzadin Mantle (22412) | 18.1 |  |  |  | 18.1 | 18.6 | 19.3 | top, guide |  |
| 16 | Devout Mantle (16695) | 14.5 |  |  | 3.4 | 17.9 | 18.5 | 19.0 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Dreadmist Mantle (16701) | 14.3 |  |  | 3.4 | 17.6 | 18.0 | 18.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Rotgrip Mantle (17732) | 17.0 |  |  |  | 17.0 | 17.5 | 18.1 | top, guide |  |
| 19 | Elder Wizard's Mantle (13013) | 17.0 |  |  |  | 17.0 | 17.5 | 18.1 | top |  |
| 20 | Necropile Mantle (14633) | 11.9 |  |  | 3.9 | 15.8 | 16.3 | 16.7 | top |  |
| 21 | Kentic Amice (11624) | 15.5 |  |  |  | 15.5 | 16.0 | 16.5 | top |  |
| 22 | Runecloth Shoulders (13867) | 14.8 |  |  |  | 14.8 | 15.2 | 15.8 | guide |  |
| 23 | Argent Shoulders (19059) | 14.7 |  |  |  | 14.7 | 15.0 | 15.6 | guide |  |
| 37 | Ironweave Mantle (22305) | 11.0 |  |  |  | 11.0 | 11.3 | 11.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 56 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (27 of 992 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 25.5 |  |  |  | 25.5 | 26.1 | 16.5 | top | yes |
| 2 | Arcanoweave Cloak (272411) | 22.4 |  |  |  | 22.4 | 22.9 | 14.1 | top, current |  |
| 3 | Sapphiron Drape (17078) | 18.0 |  |  |  | 18.0 | 18.5 | 19.2 | top |  |
| 4 | Decayer's Drape (278270) | 18.6 |  |  |  | 18.6 | 19.0 | 10.0 | top |  |
| 5 | Eskhandar's Pelt (18204) | 15.4 |  |  |  | 15.4 | 15.8 | 6.7 | top |  |
| 6 | Hide of the Wild (18510) | 13.3 |  |  |  | 13.3 | 13.5 | 14.1 | top, guide |  |
| 7 | Shroud of the Exile (15421) | 12.8 |  |  |  | 12.8 | 13.3 | 13.7 | top, guide |  |
| 8 | Shroud of Vitality (278317) | 11.9 |  |  |  | 11.9 | 12.4 | 12.8 | top |  |
| 9 | Heliotrope Cloak (18496) | 11.7 |  |  |  | 11.7 | 12.1 | 12.6 | top |  |
| 10 | Spritecaster Cape (11623) | 11.7 |  |  |  | 11.7 | 12.0 | 12.5 | top, guide |  |
| 11 | Cloak of the Cosmos (18389) | 11.5 |  |  |  | 11.5 | 11.8 | 12.3 | top |  |
| 12 | Royal Tribunal Cloak (13376) | 11.4 |  |  |  | 11.4 | 11.8 | 12.3 | top, guide |  |
| 13 | Shroud of Arcane Mastery (22330) | 10.8 |  |  |  | 10.8 | 11.1 | 11.5 | top |  |
| 14 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 10.2 |  |  |  | 10.2 | 10.7 | 11.1 | top |  |
| 15 | Master's Cloak of Magic (10249, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.2 | 10.7 | top |  |
| 15 | Master's Cloak of the Elder (10249, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 16 | Adventurer's Cape of Magic (10258, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.2 | 10.7 | top |  |
| 16 | Adventurer's Cape of the Elder (10258, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 17 | Masterwork Cape of Magic (10267, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.2 | 10.7 | top |  |
| 17 | Masterwork Cape of the Elder (10267, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 18 | Supreme Cape of Magic (15437, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.2 | 10.7 | top |  |
| 18 | Supreme Cape of the Elder (15437, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 19 | Amplifying Cloak (18350) | 9.8 |  |  |  | 9.8 | 10.2 | 10.5 | top, guide |  |
| 20 | High Councillor's Cloak of Arcane Wrath (10138, suffix 1813) | 9.8 |  |  |  | 9.8 | 9.9 | 10.4 | top |  |
| 22 | Mercurial Cloak of Arcane Wrath (10159, suffix 1813) | 9.8 |  |  |  | 9.8 | 9.9 | 10.4 | top |  |
| 23 | Eternal Cloak of Arcane Wrath (14331, suffix 1813) | 9.8 |  |  |  | 9.8 | 9.9 | 10.4 | top |  |
| 135 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (31 of 899 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Archmage (14152) | 35.2 | 1.5 |  |  | 36.6 | 37.3 | 38.8 | top, guide | yes |
| 2 | Sorcerer's Robes (226932) | 30.4 |  |  | 3.2 | 33.5 | 34.5 | 35.6 | top, current |  |
| 3 | Alanna's Embrace (13314) | 30.5 |  |  |  | 30.5 | 31.1 | 32.4 | top, guide |  |
| 4 | Vest of Unshackled Beasts (278541) | 30.4 |  |  |  | 30.4 | 31.1 | 32.3 | top |  |
| 5 | Robes of Dark Summons (280057) | 28.2 |  |  |  | 28.2 | 28.8 | 12.4 | top, guide |  |
| 6 | Magister's Robes (16688) | 22.7 |  |  | 3.4 | 26.0 | 26.9 | 27.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Robe of Withered Boughs (278236) | 26.0 |  |  |  | 26.0 | 26.5 | 27.6 | top |  |
| 8 | The Postmaster's Tunic (13388) | 21.9 |  |  | 2.4 | 24.3 | 25.0 | 25.9 | top |  |
| 9 | Robe of Everlasting Night (18385) | 22.7 |  |  |  | 22.7 | 23.2 | 24.1 | top, guide |  |
| 10 | Devout Robe (16690) | 18.4 |  |  | 3.4 | 21.8 | 22.6 | 23.2 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Robes of the Royal Crown (11924) | 20.3 |  |  |  | 20.3 | 20.9 | 21.7 | top, guide |  |
| 12 | Necropile Robe (14626) | 16.1 |  |  | 3.9 | 20.1 | 20.6 | 21.2 | top |  |
| 13 | Shaper's Robe (287037) | 19.7 |  |  |  | 19.7 | 20.4 | 21.2 | top |  |
| 14 | Dreadmist Robe (16700) | 16.4 |  |  | 3.4 | 19.8 | 20.5 | 21.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Luxurious Smoking Jacket (276394) | 19.3 |  |  |  | 19.3 | 19.7 | 20.5 | top |  |
| 16 | Robe of Unseen Whispers (278420) | 18.9 |  |  |  | 18.9 | 19.8 | 20.4 | top |  |
| 17 | High Councillor's Tunic of Arcane Wrath (10135, suffix 1827) | 19.1 |  |  |  | 19.1 | 19.3 | 20.2 | top |  |
| 18 | High Councillor's Robe of Arcane Wrath (10143, suffix 1827) | 19.1 |  |  |  | 19.1 | 19.3 | 20.2 | top |  |
| 19 | Master's Vest of Magic (10246, suffix 990589) | 19.1 |  |  |  | 19.1 | 19.3 | 20.1 | top |  |
| 19 | Master's Vest of the Elder (10246, suffix 990586) | 18.7 |  |  |  | 18.7 | 19.5 | 20.1 | top |  |
| 20 | Master's Robe of Arcane Wrath (10254, suffix 1827) | 19.1 |  |  |  | 19.1 | 19.3 | 20.2 | top |  |
| 20 | Master's Robe of Magic (10254, suffix 990589) | 19.1 |  |  |  | 19.1 | 19.3 | 20.1 | top |  |
| 20 | Master's Robe of the Elder (10254, suffix 990586) | 18.7 |  |  |  | 18.7 | 19.5 | 20.1 | top |  |
| 21 | Eternal Chestguard of Arcane Wrath (14328, suffix 1827) | 19.1 |  |  |  | 19.1 | 19.3 | 20.2 | top |  |
| 21 | Eternal Chestguard of Magic (14328, suffix 990589) | 19.1 |  |  |  | 19.1 | 19.3 | 20.1 | top |  |
| 21 | Eternal Chestguard of the Elder (14328, suffix 990586) | 18.7 |  |  |  | 18.7 | 19.5 | 20.1 | top |  |
| 22 | Eternal Wraps of Arcane Wrath (14336, suffix 1827) | 19.1 |  |  |  | 19.1 | 19.3 | 20.2 | top |  |
| 22 | Eternal Wraps of Magic (14336, suffix 990589) | 19.1 |  |  |  | 19.1 | 19.3 | 20.1 | top |  |
| 22 | Eternal Wraps of the Elder (14336, suffix 990586) | 18.7 |  |  |  | 18.7 | 19.5 | 20.1 | top |  |
| 66 | Ironweave Robe (22301) | 12.2 |  |  |  | 12.2 | 12.5 | 13.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 98 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (26 of 337 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Bindings (226929) | 14.7 |  |  | 3.2 | 17.9 | 18.2 | 18.8 | top, current |  |
| 2 | Dryad's Wrist Bindings (19595) | 17.4 |  |  |  | 17.4 | 17.8 | 18.5 | top, guide | yes |
| 3 | Moonwake Bands (278210) | 15.0 |  |  |  | 15.0 | 15.6 | 16.1 | top |  |
| 4 | Dryad's Wrist Bindings (19596) | 15.1 |  |  |  | 15.1 | 15.4 | 16.0 | top |  |
| 5 | Magister's Bindings (16683) | 10.3 |  |  | 3.4 | 13.7 | 14.1 | 14.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Necropile Cuffs (14629) | 9.7 |  |  | 3.9 | 13.7 | 14.0 | 14.4 | top |  |
| 7 | Sublime Wristguards (18497) | 12.7 |  |  |  | 12.7 | 13.1 | 13.6 | top, guide |  |
| 8 | Dreadmist Bracers (16703) | 9.3 |  |  | 3.4 | 12.6 | 13.0 | 13.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Manacle Cuffs (11962) | 12.0 |  |  |  | 12.0 | 12.4 | 12.9 | top, guide |  |
| 10 | Black Court Bindings (279047) | 12.3 |  |  |  | 12.3 | 12.6 | 3.2 | top |  |
| 11 | Runecloth Cuffs (254123) | 11.6 |  |  |  | 11.6 | 11.8 | 12.3 | top, guide |  |
| 12 | Funeral Cuffs (12626) | 10.9 |  |  |  | 10.9 | 11.3 | 11.7 | top |  |
| 13 | Devout Bracers (16697) | 7.6 |  |  | 3.4 | 10.9 | 11.3 | 11.6 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Rootsilk Cuffs (279511) | 10.4 |  |  |  | 10.4 | 10.7 | 11.1 | top |  |
| 15 | Nethershine Cuffs (254069) | 10.3 |  |  |  | 10.3 | 10.6 | 11.1 | top, guide |  |
| 16 | Aristocratic Cuffs (12546) | 10.3 |  |  |  | 10.3 | 10.7 | 11.1 | top |  |
| 17 | High Councillor's Bracers of Magic (10136, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.2 | 10.7 | top |  |
| 17 | High Councillor's Bracers of the Elder (10136, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 18 | Master's Bracers of Magic (10248, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.2 | 10.7 | top |  |
| 18 | Master's Bracers of the Elder (10248, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 19 | Eternal Bindings of Magic (14330, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.2 | 10.7 | top |  |
| 19 | Eternal Bindings of the Elder (14330, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 20 | Elegant Bracers of Arcane Wrath (10213, suffix 1813) | 9.8 |  |  |  | 9.8 | 9.9 | 10.4 | top |  |
| 21 | Flameweave Cuffs of Arcane Wrath (11766, suffix 1813) | 9.8 |  |  |  | 9.8 | 9.9 | 10.4 | top |  |
| 23 | Orphic Bracers (18337) | 9.6 |  |  |  | 9.6 | 10.0 | 10.3 | top |  |
| 30 | Ironweave Bracers (22313) | 8.9 |  |  |  | 8.9 | 9.2 | 4.6 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (26 of 379 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Gauntlets (226930) | 24.3 |  |  | 3.2 | 27.5 | 28.3 | 19.5 | top, current | yes |
| 2 | Manaflare Gloves (273905) | 24.1 |  |  |  | 24.1 | 24.9 | 17.0 | top |  |
| 3 | Theramore Handwraps (271945) | 19.1 |  |  |  | 19.1 | 19.7 | 20.4 | top |  |
| 4 | Last Seer's Handwraps (278508) | 18.5 |  |  |  | 18.5 | 19.2 | 19.9 | top |  |
| 5 | Hands of Power (13253) | 18.6 |  |  |  | 18.6 | 19.1 | 19.8 | top, guide |  |
| 6 | Dreadmist Wraps (16705) | 15.4 |  |  | 3.4 | 18.8 | 19.5 | 10.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Sandworm Skin Gloves (20716) | 17.8 |  |  |  | 17.8 | 18.1 | 18.9 | top |  |
| 8 | Theramore Handwraps (271946) | 16.3 |  |  |  | 16.3 | 16.9 | 17.5 | top |  |
| 9 | Magister's Gloves (16684) | 12.9 |  |  | 3.4 | 16.3 | 16.9 | 17.3 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Mana Shaping Handwraps (22256) | 15.6 |  |  |  | 15.6 | 16.1 | 16.7 | top |  |
| 11 | Golden Gloves (254103) | 15.0 |  |  |  | 15.0 | 15.5 | 16.1 | top, guide |  |
| 12 | Brightspark Gloves (18387) | 14.9 |  |  |  | 14.9 | 15.5 | 16.0 | top |  |
| 13 | Mooncloth Gloves (18409) | 14.8 |  |  |  | 14.8 | 15.2 | 15.8 | top |  |
| 14 | Shadowy Laced Handwraps (18730) | 14.6 |  |  |  | 14.6 | 15.3 | 15.8 | top |  |
| 15 | Compound Gloves (287018) | 15.3 |  |  |  | 15.3 | 15.6 | 6.5 | top, guide |  |
| 16 | Hands of the Exalted Herald (12554) | 13.9 |  |  |  | 13.9 | 14.4 | 14.9 | top |  |
| 17 | Master's Gloves of Arcane Wrath (10251, suffix 1819) | 13.9 |  |  |  | 13.9 | 14.1 | 14.8 | top |  |
| 17 | Master's Gloves of Magic (10251, suffix 990447) | 14.0 |  |  |  | 14.0 | 14.2 | 14.8 | top |  |
| 18 | Eternal Gloves of Arcane Wrath (14333, suffix 1819) | 13.9 |  |  |  | 13.9 | 14.1 | 14.8 | top |  |
| 18 | Eternal Gloves of Magic (14333, suffix 990447) | 14.0 |  |  |  | 14.0 | 14.2 | 14.8 | top |  |
| 19 | High Councillor's Gloves of Arcane Wrath (10140, suffix 1818) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 20 | Resplendent Gauntlets of Arcane Wrath (14323, suffix 1818) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 21 | Devout Gloves (16692) | 9.9 |  |  | 3.4 | 13.3 | 13.9 | 14.2 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Desert Bloom Gloves (20717) | 12.7 |  |  |  | 12.7 | 13.1 | 13.6 | top |  |
| 23 | Runecloth Gloves (13863) | 12.5 |  |  |  | 12.5 | 12.9 | 13.4 | guide |  |
| 36 | Ironweave Gloves (22304) | 10.0 |  |  |  | 10.0 | 10.3 | 10.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (25 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 35.0 |  |  |  | 35.0 | 35.9 | 27.6 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 26.1 |  |  |  | 26.1 | 26.8 | 27.9 | top, guide |  |
| 3 | Magician's Cord (272393) | 23.6 |  |  |  | 23.6 | 24.2 | 25.2 | top, guide |  |
| 4 | Sorcerer's Belt (226934) | 17.8 |  |  | 3.2 | 21.0 | 21.4 | 22.1 | top, guide |  |
| 5 | Ban'thok Sash (11662) | 21.3 |  |  |  | 21.3 | 21.8 | 12.9 | top, guide |  |
| 6 | Magister's Belt (16685) | 16.6 |  |  | 3.4 | 20.0 | 20.5 | 21.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Belt of Restorative Gales (278272) | 19.6 |  |  |  | 19.6 | 20.3 | 21.0 | top |  |
| 8 | Highlander's Cloth Girdle (20047) | 17.3 |  |  | 2.0 | 19.3 | 19.8 | 20.5 | top |  |
| 9 | Clutch of Andros (13956) | 19.4 |  |  |  | 19.4 | 20.0 | 11.0 | top |  |
| 10 | Webwoven Sash (278659) | 18.9 |  |  |  | 18.9 | 19.7 | 10.6 | top |  |
| 11 | Dustfeather Sash (12589) | 18.3 |  |  |  | 18.3 | 18.8 | 19.5 | top |  |
| 12 | Dreadmist Belt (16702) | 14.9 |  |  | 3.4 | 18.2 | 18.8 | 19.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Cincture of Possession (278428) | 17.7 |  |  |  | 17.7 | 18.1 | 18.8 | top |  |
| 14 | Devout Belt (16696) | 14.0 |  |  | 3.4 | 17.3 | 18.0 | 18.4 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Stormpike Cloth Girdle (19094) | 15.5 |  |  |  | 15.5 | 15.8 | 16.5 | top, guide |  |
| 16 | Wisdom of the Timbermaw (19047) | 14.6 |  |  |  | 14.6 | 15.2 | 15.7 | top |  |
| 17 | Stagspeaker Sash (279491) | 14.2 |  |  |  | 14.2 | 15.0 | 15.4 | top |  |
| 18 | Deeproar Cord (280011) | 14.2 |  |  |  | 14.2 | 14.9 | 15.4 | top |  |
| 19 | Thuzadin Sash (18740) | 14.3 |  |  |  | 14.3 | 14.9 | 15.4 | top |  |
| 20 | Highlander's Cloth Girdle (20097) | 14.0 |  |  |  | 14.0 | 14.4 | 15.0 | top |  |
| 21 | Golden Waistcord (254089) | 13.7 |  |  |  | 13.7 | 14.0 | 14.6 | top, guide |  |
| 22 | Dawnspire Cord (12466) | 13.6 |  |  |  | 13.6 | 14.1 | 14.6 | top |  |
| 25 | Eternal Cord of Arcane Wrath (14337, suffix 1818) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 35 | Mana-infused Cord (279267) | 11.1 |  |  |  | 11.1 | 11.6 | 12.0 | guide |  |
| 42 | Ironweave Belt (22306) | 10.0 |  |  |  | 10.0 | 10.3 | 10.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (25 of 419 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 36.1 |  |  |  | 36.1 | 37.0 | 28.7 | top | yes |
| 2 | Moonscribe Trousers (278520) | 32.3 |  |  |  | 32.3 | 33.4 | 34.6 | top |  |
| 3 | Sorcerer's Leggings (226933) | 29.5 |  |  | 3.2 | 32.7 | 33.6 | 25.0 | top, current |  |
| 4 | Manaflare Pants (273904) | 29.2 |  |  |  | 29.2 | 30.0 | 31.1 | top |  |
| 5 | Sentinel's Silk Leggings (22752) | 27.0 |  |  |  | 27.0 | 27.8 | 28.8 | top, guide |  |
| 6 | Magister's Leggings (16687) | 22.4 |  |  | 3.4 | 25.7 | 26.7 | 18.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Skyshroud Leggings (13170) | 23.3 |  |  |  | 23.3 | 23.7 | 24.7 | top, guide |  |
| 8 | The Postmaster's Trousers (13389) | 19.6 |  |  | 2.4 | 22.0 | 22.8 | 23.5 | top |  |
| 9 | Spiritshroud Leggings (12965) | 20.9 |  |  |  | 20.9 | 21.7 | 22.4 | top, guide |  |
| 10 | Dreadspun Legwraps (278934) | 20.1 |  |  |  | 20.1 | 20.8 | 21.6 | top |  |
| 11 | Dreadmist Leggings (16699) | 16.4 |  |  | 3.4 | 19.8 | 20.6 | 21.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Sacred Cloth Leggings (18745) | 19.3 |  |  |  | 19.3 | 20.1 | 20.7 | top |  |
| 13 | Necropile Leggings (14632) | 15.4 |  |  | 3.9 | 19.4 | 20.0 | 20.6 | top |  |
| 14 | Lucid Slumber Leggings (278448) | 18.7 |  |  |  | 18.7 | 19.6 | 20.2 | top |  |
| 15 | Padre's Trousers (18386) | 18.3 |  |  |  | 18.3 | 19.5 | 20.0 | top |  |
| 16 | High Councillor's Pants of Arcane Wrath (10141, suffix 1826) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 17 | Master's Leggings of Arcane Wrath (10252, suffix 1826) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 18 | Eternal Sarong of Arcane Wrath (14334, suffix 1826) | 18.6 |  |  |  | 18.6 | 18.8 | 19.7 | top |  |
| 19 | Devout Skirt (16694) | 14.9 |  |  | 3.4 | 18.3 | 19.1 | 19.6 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Spellshock Leggings (9484) | 18.3 |  |  |  | 18.3 | 18.6 | 19.4 | top |  |
| 21 | Elegant Leggings of Arcane Wrath (10217, suffix 1825) | 18.1 |  |  |  | 18.1 | 18.3 | 19.3 | top |  |
| 24 | Ironweave Pants (22303) | 17.2 |  |  |  | 17.2 | 17.8 | 8.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 31 | Incanter's Pantaloons (270127) | 15.4 |  |  |  | 15.4 | 16.3 | 16.8 | guide |  |
| 40 | Leggings of Curation (280025) | 13.1 |  |  |  | 13.1 | 14.0 | 14.3 | guide |  |
| 48 | Runecloth Pants (13865) | 9.9 |  |  |  | 9.9 | 10.4 | 10.7 | guide |  |

## feet (28 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 21.6 |  |  | 4.3 | 25.9 | 26.3 | 27.2 | top, guide: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Sandals (226931) | 21.5 |  |  | 3.2 | 24.7 | 25.4 | 26.2 | top, current |  |
| 3 | Kayser's Boots of Precision (22231) | 21.1 |  |  |  | 21.1 | 21.7 | 12.8 | top, guide |  |
| 4 | Manaflare Boots (273907) | 20.0 |  |  |  | 20.0 | 20.3 | 21.2 | top |  |
| 5 | Dragonrider Boots (18102) | 18.7 |  |  |  | 18.7 | 19.2 | 19.9 | top, guide |  |
| 6 | Omnicast Boots (11822) | 17.7 |  |  |  | 17.7 | 18.1 | 18.8 | top, guide |  |
| 7 | Necropile Boots (14631) | 13.6 |  |  | 3.9 | 17.6 | 18.0 | 18.5 | top |  |
| 8 | Magister's Boots (16682) | 14.0 |  |  | 3.4 | 17.4 | 18.0 | 18.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | The Postmaster's Treads (13391) | 13.8 |  |  | 2.4 | 16.2 | 16.7 | 17.2 | top |  |
| 10 | Ironweave Boots (22311) | 15.1 |  |  |  | 15.1 | 15.5 | 6.4 | top, guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 11 | Wolfrunner Shoes (13101) | 14.4 |  |  |  | 14.4 | 14.9 | 15.4 | top |  |
| 12 | Blackthorne Boots (278501) | 14.3 |  |  |  | 14.3 | 14.9 | 15.4 | top |  |
| 13 | Golden Sandals (254115) | 14.2 |  |  |  | 14.2 | 14.4 | 15.1 | top, guide |  |
| 14 | High Councillor's Boots of Arcane Wrath (10137, suffix 1819) | 13.9 |  |  |  | 13.9 | 14.1 | 14.8 | top |  |
| 15 | Master's Boots of Arcane Wrath (10247, suffix 1819) | 13.9 |  |  |  | 13.9 | 14.1 | 14.8 | top |  |
| 15 | Master's Boots of Magic (10247, suffix 990447) | 14.0 |  |  |  | 14.0 | 14.2 | 14.8 | top |  |
| 16 | Eternal Boots of Arcane Wrath (14329, suffix 1819) | 13.9 |  |  |  | 13.9 | 14.1 | 14.8 | top |  |
| 17 | Ogreseer Tower Boots (13282) | 13.4 |  |  |  | 13.4 | 14.0 | 14.4 | top |  |
| 18 | Mooncloth Boots (15802) | 13.4 |  |  |  | 13.4 | 14.0 | 14.4 | top |  |
| 19 | Elegant Boots of Arcane Wrath (10211, suffix 1818) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 20 | Celestial Slippers of Arcane Wrath (14310, suffix 1818) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 21 | Resplendent Boots of Arcane Wrath (14319, suffix 1818) | 13.5 |  |  |  | 13.5 | 13.6 | 14.3 | top |  |
| 22 | Venomspew Footpads (275606) | 13.2 |  |  |  | 13.2 | 13.4 | 14.0 | top |  |
| 23 | Dreadmist Sandals (16704) | 9.8 |  |  | 3.4 | 13.2 | 13.6 | 13.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Highlander's Cloth Boots (20054) | 11.0 |  |  | 2.0 | 13.0 | 13.3 | 13.7 | set partner |  |
| 26 | Devout Sandals (16691) | 9.4 |  |  | 3.4 | 12.7 | 13.3 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Ghostweave Boots (254129) | 10.3 |  |  |  | 10.3 | 10.7 | 11.0 | guide |  |
| 60 | Stormcloth Boots (10039) | 4.5 |  |  |  | 4.5 | 4.5 | 4.7 | unvalued: set not in the sim |  |

## finger (29 of 627 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Channeler's Ring (272406) | 21.7 |  |  |  | 21.7 | 22.3 | 13.5 | top, current | yes |
| 2 | Band of the Bound Wyrm (278395) | 18.8 |  |  |  | 18.8 | 19.2 | 8.3 | top | yes |
| 3 | Songstone of Ironforge (12543) | 16.6 |  |  |  | 16.6 | 16.9 | 17.6 | top, current |  |
| 4 | Dragonslayer's Signet (18403) | 16.1 |  |  |  | 16.1 | 16.6 | 17.3 | top |  |
| 5 | Warden's Signet of Brilliance (275982) | 15.8 |  |  |  | 15.8 | 16.1 | 16.8 | top, guide |  |
| 6 | Rune Band of Wizardry (22339) | 16.4 |  |  |  | 16.4 | 16.7 | 7.7 | top, guide |  |
| 7 | Jereman's Bauble (275738) | 15.1 |  |  |  | 15.1 | 15.5 | 16.1 | top, guide |  |
| 8 | Band of the Damned (276073) | 15.0 |  |  |  | 15.0 | 15.4 | 16.0 | top, guide |  |
| 9 | Ring of Demonic Guile (18314) | 14.9 |  |  |  | 14.9 | 15.9 | 6.6 | top, guide |  |
| 10 | Don Julio's Band (19325) | 15.4 |  |  |  | 15.4 | 15.8 | 6.7 | top |  |
| 11 | Watcher's Signet of Brilliance (275977) | 14.7 |  |  |  | 14.7 | 15.0 | 15.6 | top |  |
| 12 | Maiden's Circle (13001) | 14.5 |  |  |  | 14.5 | 14.9 | 15.4 | top, guide |  |
| 13 | Seal of Rivendare (13345) | 13.7 |  |  |  | 13.7 | 14.1 | 14.6 | top, guide |  |
| 14 | Gloomrunner's Ring (278426) | 13.7 |  |  |  | 13.7 | 14.1 | 0.0 | top |  |
| 15 | Don Rodrigo's Band (21563) | 13.0 |  |  |  | 13.0 | 13.3 | 13.9 | top |  |
| 16 | Votive Ring (278519) | 12.7 |  |  |  | 12.7 | 13.2 | 13.6 | top |  |
| 17 | Ring of Feral Hunger (279512) | 12.7 |  |  |  | 12.7 | 13.0 | 13.5 | top |  |
| 18 | Nighthunt Signet (278547) | 12.6 |  |  |  | 12.6 | 12.9 | 13.4 | top |  |
| 19 | The Postmaster's Seal (13392) | 10.1 |  |  | 2.4 | 12.5 | 12.9 | 13.3 | top |  |
| 20 | Don Mauricio's Band of Domination (22433) | 12.4 |  |  |  | 12.4 | 12.7 | 13.3 | top, guide |  |
| 21 | Blood of the Martyr (17045) | 12.1 |  |  |  | 12.1 | 12.4 | 12.9 | top, guide |  |
| 22 | Deep Rooted Ring (19109) | 12.1 |  |  |  | 12.1 | 12.4 | 12.9 | top |  |
| 23 | Tracker's Signet of Brilliance (275973) | 11.9 |  |  |  | 11.9 | 12.1 | 12.7 | top |  |
| 24 | Runed Ring of Intellect (862, suffix 214) | 11.5 |  |  |  | 11.5 | 11.8 | 12.3 | top |  |
| 26 | Initiate's Signet of Brilliance (275969) | 10.7 |  |  |  | 10.7 | 11.0 | 11.5 | top |  |
| 46 | Tarnished Elven Ring (18500) | 9.1 |  |  |  | 9.1 | 9.4 | 0.0 | guide |  |
| 84 | Signet of the Soulless Rider (284102) | 5.5 |  |  |  | 5.5 | 5.8 | 1.1 | unvalued: set not in the sim |  |
| 118 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 158 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (63 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Eye of the Beast (13968) | 6.3 | 10.9 |  |  | 17.2 | 17.4 | 17.7 | top, current |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.9 |  |  | 16.9 | 16.9 | 16.9 | top, current | yes |
| 3 | Blackhand's Breadth (13965) | 6.3 | 7.2 |  |  | 13.4 | 13.7 | 13.9 | top |  |
| 4 | Prism of Duality (278304) | 11.0 |  |  |  | 11.0 | 11.2 | 0.0 | top |  |
| 5 | Royal Seal of Eldre'Thalas (18468) | 10.2 |  |  |  | 10.2 | 10.7 | 11.1 | top, guide |  |
| 6 | Weakness Analyzer (272438) | 10.1 | -0.0 |  |  | 10.1 | 10.2 | 10.6 | top, guide | yes |
| 7 | Smolderweb's Eye (13213) | 9.1 |  |  |  | 9.1 | 9.4 | 0.0 | top, guide |  |
| 8 | Briarwood Reed (12930) | 8.4 |  |  |  | 8.4 | 8.5 | 8.9 | top, guide |  |
| 9 | Draconic Infused Emblem (22268) | 0.0 | 8.4 |  |  | 8.4 | 8.4 | 8.4 | top, guide |  |
| 10 | Cleansed Vilebranch Icon (270276) | 7.6 |  |  |  | 7.6 | 7.8 | 8.1 | top, guide |  |
| 11 | Barov Peasant Caller (14023) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 12 | Cleansed Vilebranch Medallion (270275) | 6.4 |  |  |  | 6.4 | 6.6 | 0.0 | top, guide |  |
| 13 | Zarla's Snack Pouch (276744) | 6.2 |  |  |  | 6.2 | 6.2 | 6.5 | top, guide |  |
| 14 | Second Wind (11819) | 2.8 | 2.7 |  |  | 5.5 | 5.5 | 5.7 | top |  |
| 15 | Burst of Knowledge (11832) | 0.8 | 3.3 |  |  | 4.2 | 5.1 | 4.8 | top |  |
| 16 | Cannonball Runner (13382) | 4.6 |  |  |  | 4.6 | 4.7 | 0.0 | top, unvalued: unmodelled use |  |
| 17 | Everlook Delivery Bot (274760) | 0.0 | 4.3 |  |  | 4.3 | 4.3 | 4.3 | top |  |
| 18 | Uther's Strength (11302) | 3.4 |  |  |  | 3.4 | 3.4 | 3.6 | top |  |
| 19 | Bolt's Charged Eyeball (280032) | 0.0 | 3.2 |  |  | 3.2 | 3.2 | 3.2 | top |  |
| 20 | Serenity Field (272439) | 3.9 | -1.2 |  |  | 2.7 | 2.7 | 2.9 | top |  |
| 21 | Scalding Flamehoof (280074) | 2.6 |  |  |  | 2.6 | 2.7 | 2.8 | top |  |
| 22 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 2.4 |  |  | 2.4 | 2.4 | 2.4 | top |  |
| 23 | Shard of the Scale (17064) | 1.1 |  |  |  | 1.1 | 2.2 | 1.9 | top |  |
| 24 | Everlook Pathcarver (274759) | 0.0 | 2.1 |  |  | 2.1 | 2.1 | 2.1 | top |  |
| 25 | Ankh of Life (1713) | 1.2 |  |  |  | 1.2 | 1.5 | 1.4 | unvalued: unmodelled use |  |
| 31 | Thunderbrew's Boot Flask (744) | 0.8 |  |  |  | 0.8 | 1.0 | 1.0 | unvalued: unmodelled use |  |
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
| 81 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 82 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 97 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (37 of 621 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20069) | 70.0 |  |  |  | 70.0 | 71.3 | 74.3 | top, top two-hand, current |  |
| 2 | Soulrip Staff (278229) | 64.0 |  |  |  | 64.0 | 65.5 | 68.0 | top, top two-hand |  |
| 3 | Headmaster's Charge (13937) | 52.5 | 9.9 |  |  | 62.4 | 63.4 | 65.5 | top, top two-hand, guide |  |
| 4 | Dream's Divide (279513) | 64.0 |  |  |  | 64.0 | 64.9 | 57.9 | top, top one-hand | yes |
| 5 | Nanaya's Control Spire (280023) | 59.5 |  |  |  | 59.5 | 61.2 | 63.5 | top, top two-hand, guide |  |
| 6 | Staff of Sorrow (280082) | 61.0 |  |  |  | 61.0 | 62.4 | 50.3 | top, top two-hand, guide |  |
| 7 | Eventide Blade (278221) | 59.0 |  |  |  | 59.0 | 59.8 | 62.4 | top, top one-hand |  |
| 8 | Rod of the Ogre Magi (18534) | 58.6 |  |  |  | 58.6 | 59.9 | 62.3 | top, top two-hand, guide |  |
| 9 | Stoneflower Staff (18353) | 58.5 |  |  |  | 58.5 | 59.6 | 62.1 | top, top two-hand, guide |  |
| 10 | Lord Valthalak's Staff of Command (22335) | 60.9 |  |  |  | 60.9 | 62.0 | 54.8 | top, top two-hand, guide |  |
| 11 | Sageclaw (20070) | 55.6 |  |  |  | 55.6 | 56.4 | 58.8 | top, top one-hand, guide |  |
| 12 | Crackling Staff (19102) | 55.0 |  |  |  | 55.0 | 56.0 | 58.3 | top, top two-hand |  |
| 13 | Trindlehaven Staff (13161) | 53.4 |  |  |  | 53.4 | 55.0 | 57.1 | top, top two-hand |  |
| 14 | Gallowsbough (278664) | 51.4 |  |  |  | 51.4 | 52.8 | 54.8 | top, top two-hand |  |
| 15 | Wit's Edge (276632) | 50.5 |  |  |  | 50.5 | 51.1 | 53.2 | top, top one-hand, guide |  |
| 16 | Witchblade (13964) | 50.1 |  |  |  | 50.1 | 50.8 | 53.0 | top, top one-hand, guide |  |
| 17 | Wisepaw Totem (274420) | 49.4 |  |  |  | 49.4 | 50.3 | 52.4 | top |  |
| 18 | Dancing Sliver (15854) | 47.6 |  |  |  | 47.6 | 48.8 | 50.7 | top |  |
| 19 | Clever Expeditionary's Spellblade (271928) | 46.8 |  |  |  | 46.8 | 47.6 | 49.6 | top, top one-hand, guide |  |
| 20 | Kindling Stave (11750) | 46.4 |  |  |  | 46.4 | 47.2 | 49.2 | top |  |
| 22 | Spire of the Stoneshaper (12532) | 45.1 |  |  |  | 45.1 | 45.8 | 47.7 | unvalued: unmodelled use |  |
| 25 | Grove Subjugator's Blade (287034) | 43.4 |  |  |  | 43.4 | 43.8 | 45.8 | top one-hand, guide |  |
| 29 | Blade of Eternal Darkness (17780) | 34.8 | 7.0 |  |  | 41.8 | 42.1 | 43.7 | top one-hand |  |
| 30 | Arbiter's Blade (11784) | 42.7 |  |  |  | 42.7 | 43.4 | 38.4 | top one-hand, guide |  |
| 31 | Mind Carver (18396) | 40.4 |  |  |  | 40.4 | 40.8 | 42.6 | top one-hand, guide |  |
| 32 | Blade of Necromancy (22332) | 40.4 |  |  |  | 40.4 | 40.8 | 42.6 | top one-hand |  |
| 83 | Ironwood Blade (279259) | 9.1 |  |  |  | 9.1 | 9.4 | 0.0 | guide |  |
| 105 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 107 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 111 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 112 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 115 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 116 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 121 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 149 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 165 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 194 | Blade of Senseless Slaughter (284101) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## offhand (30 of 569 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 19.5 |  |  |  | 19.5 | 20.0 | 20.8 | top, unvalued: unmodelled use | yes |
| 2 | Obsidian Bauble (18316) | 16.4 |  |  |  | 16.4 | 16.8 | 17.5 | top, guide |  |
| 3 | Therazane's Touch (19315) | 16.3 |  |  |  | 16.3 | 16.4 | 17.2 | top, guide |  |
| 4 | Scepter of Interminable Focus (22329) | 16.0 |  |  |  | 16.0 | 16.6 | 12.3 | top |  |
| 5 | Tome of Arcane Domination (19308) | 14.7 |  |  |  | 14.7 | 15.2 | 15.9 | top, guide |  |
| 6 | Tome of the Lost (22253) | 13.9 |  |  |  | 13.9 | 14.1 | 14.7 | top, guide |  |
| 7 | Despair's End (278405) | 13.2 |  |  |  | 13.2 | 13.5 | 14.1 | top |  |
| 8 | Glowing Black Orb (20694) | 12.1 |  |  |  | 12.1 | 12.4 | 12.9 | top |  |
| 9 | Spirit of Aquementas (11904) | 11.8 |  |  |  | 11.8 | 11.9 | 12.4 | top, guide |  |
| 10 | Spellbound Tome (18695) | 11.3 |  |  |  | 11.3 | 11.7 | 12.1 | top |  |
| 11 | Cloud Stone (17737) | 11.6 |  |  |  | 11.6 | 12.0 | 4.6 | top |  |
| 12 | Penelope's Rose (15805) | 10.9 |  |  |  | 10.9 | 11.4 | 11.7 | top, guide |  |
| 13 | High Councillor's Scepter of Arcane Wrath (15941, suffix 1814) | 10.7 |  |  |  | 10.7 | 10.8 | 11.4 | top |  |
| 13 | High Councillor's Scepter of the Elder (15941, suffix 990397) | 10.6 |  |  |  | 10.6 | 11.0 | 11.4 | top |  |
| 14 | Master's Rod of Arcane Wrath (15942, suffix 1814) | 10.7 |  |  |  | 10.7 | 10.8 | 11.4 | top |  |
| 14 | Master's Rod of the Elder (15942, suffix 990397) | 10.6 |  |  |  | 10.6 | 11.0 | 11.4 | top |  |
| 15 | Eternal Rod of Arcane Wrath (15989, suffix 1814) | 10.7 |  |  |  | 10.7 | 10.8 | 11.4 | top |  |
| 15 | Eternal Rod of the Elder (15989, suffix 990397) | 10.6 |  |  |  | 10.6 | 11.0 | 11.4 | top |  |
| 16 | Gryphon Rider's Crop (270112) | 10.5 |  |  |  | 10.5 | 10.7 | 11.2 | top |  |
| 17 | Vial of Vile Liquid (284228) | 10.1 |  |  |  | 10.1 | 10.5 | 10.9 | top |  |
| 18 | Elegant Scepter of Magic (15940, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.2 | 10.7 | top |  |
| 18 | Elegant Scepter of the Elder (15940, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 19 | Bonecaster's Star of Magic (15986, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.2 | 10.7 | top |  |
| 19 | Bonecaster's Star of the Elder (15986, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 20 | Astral Orb of Magic (15987, suffix 990410) | 10.1 |  |  |  | 10.1 | 10.2 | 10.7 | top |  |
| 20 | Astral Orb of the Elder (15987, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 21 | Resplendent Orb of the Elder (15988, suffix 990406) | 9.9 |  |  |  | 9.9 | 10.3 | 10.7 | top |  |
| 25 | Book of the Dead (13353) | 9.1 |  |  |  | 9.1 | 9.6 | 9.9 | unvalued: unmodelled use |  |
| 51 | Lapidis Tankard of Tidesippe (4696) | 4.3 |  |  |  | 4.3 | 4.8 | 4.8 | unvalued: unmodelled use |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 11.1 |  |  |  | 11.1 | 11.3 | 11.8 | top | yes |
| 2 | Bonecreeper Stylus (13938) | 8.9 |  |  |  | 8.9 | 9.0 | 9.4 | top, guide |  |
| 3 | Oblivion's Touch (18761) | 8.8 |  |  |  | 8.8 | 9.0 | 9.4 | top, current |  |
| 4 | Wand of Arcane Potency (18338) | 7.4 |  |  |  | 7.4 | 7.5 | 7.9 | top |  |
| 5 | Sorrow's Reflection (278667) | 7.1 |  |  |  | 7.1 | 7.2 | 7.5 | top |  |
| 6 | Sparklance Wand (280031) | 6.8 |  |  |  | 6.8 | 7.0 | 7.3 | top |  |
| 7 | Lunar Wand of Magic (15283, suffix 990144) | 6.2 |  |  |  | 6.2 | 6.2 | 6.5 | top |  |
| 8 | Ritssyn's Wand of Bad Mojo (22408) | 6.2 |  |  |  | 6.2 | 6.2 | 6.5 | top, guide |  |
| 9 | Felflick's Fire Flicker (275837) | 5.8 |  |  |  | 5.8 | 5.9 | 6.2 | top, guide |  |
| 10 | Tidesong Wand (276735) | 5.3 |  |  |  | 5.3 | 5.5 | 5.7 | top |  |
| 11 | Wand of Eternal Light (22254) | 5.1 |  |  |  | 5.1 | 5.5 | 5.6 | top |  |
| 12 | Glowstar Rod of the Elder (15281, suffix 990194) | 5.2 |  |  |  | 5.2 | 5.4 | 5.6 | top |  |
| 13 | Dragon Finger of the Elder (15282, suffix 990194) | 5.2 |  |  |  | 5.2 | 5.4 | 5.6 | top |  |
| 14 | Lethtendris's Wand (18301) | 5.0 |  |  |  | 5.0 | 5.1 | 5.3 | top |  |
| 15 | Greater Eternal Wand (249237) | 5.0 |  |  |  | 5.0 | 5.1 | 5.3 | top |  |
| 16 | Ivory Wand of the Elder (15279, suffix 990186) | 4.7 |  |  |  | 4.7 | 4.9 | 5.0 | top |  |
| 17 | Wizard's Hand of the Elder (15280, suffix 990186) | 4.7 |  |  |  | 4.7 | 4.9 | 5.0 | top |  |
| 18 | Torch of Light (279246) | 4.5 |  |  |  | 4.5 | 4.7 | 4.9 | top, guide |  |
| 19 | Lesser Eternal Wand (249232) | 4.5 |  |  |  | 4.5 | 4.5 | 4.7 | top |  |
| 20 | Satyr's Touch (287036) | 4.6 |  |  |  | 4.6 | 4.7 | 0.0 | top |  |
| 21 | Wand of Pale Light (278305) | 3.9 |  |  |  | 3.9 | 4.0 | 4.1 | top |  |


# Shortlist: mage_arcane

Made 2027-01-01 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `cfc523d63a6b79e755b2`, in 32s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.6% (below 17% spell hit).

Final set: spell hit 16.8% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 6.5099, SpellHaste -5.0545, Hit 2.1627, SpellPenetration 1.6415, SpellPower 0.6536, SpellDamage 0.6536
- below 17% spell hit: Hit 10.3034, Crit 6.6462, SpellHaste -5.1475, SpellPenetration 1.5987, Intellect 0.6641, SpellPower 0.6352
- above 17% spell hit: Crit 6.3900, SpellHaste -5.1955, SpellPenetration 1.6514, SpellPower 0.6565, SpellDamage 0.6565, Intellect 0.6011

## head (25 of 419 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Crown (280455) | 38.5 |  |  | 8.3 | 46.8 | 47.8 | 46.8 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Sorcerer's Crown (226935) | 40.2 |  |  | 4.5 | 44.7 | 45.9 | 44.6 | top, guide |  |
| 3 | Crown of the Hollow Queen (278615) | 36.9 |  |  |  | 36.9 | 45.5 | 34.8 | top |  |
| 4 | Tempestwing Circlet (278280) | 41.3 |  |  |  | 41.3 | 43.2 | 41.3 | top, current |  |
| 5 | Netherwind Crown (16914) | 38.7 |  |  |  | 38.7 | 40.3 | 38.5 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 6 | Hood of Twisted Renewal (278247) | 35.8 |  |  |  | 35.8 | 37.6 | 35.6 | top |  |
| 7 | Circlet of Preserved Moments (278940) | 34.6 |  |  |  | 34.6 | 35.7 | 34.7 | top |  |
| 8 | Spellweaver's Turban (22267) | 26.2 |  |  |  | 26.2 | 34.0 | 24.1 | top, guide |  |
| 9 | The Postmaster's Band (13390) | 26.7 |  |  | 5.0 | 31.7 | 33.2 | 31.8 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | Magister's Crown (16686) | 25.2 |  |  | 4.3 | 29.5 | 31.2 | 29.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Dreadmist Mask (16698) | 25.2 |  |  | 3.9 | 29.1 | 30.6 | 29.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Devout Crown (16693) | 21.8 |  |  | 4.6 | 26.4 | 28.1 | 26.5 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Crimson Felt Hat (18727) | 27.5 |  |  |  | 27.5 | 27.8 | 27.6 | top, guide |  |
| 14 | Headdress of Enduring Faith (278318) | 25.4 |  |  |  | 25.4 | 27.3 | 25.5 | top |  |
| 15 | Chief Architect's Monocle (11839) | 17.1 |  |  |  | 17.1 | 26.9 | 15.0 | top |  |
| 16 | Cap of the Scarlet Savant (12752) | 25.0 |  |  |  | 25.0 | 26.6 | 24.8 | top |  |
| 17 | Crown of the Ogre King (18526) | 24.7 |  |  |  | 24.7 | 26.0 | 24.7 | top |  |
| 18 | Starfire Tiara (12604) | 23.5 |  |  |  | 23.5 | 24.1 | 23.7 | top |  |
| 19 | Cowl of Dark Ambition (280072) | 23.3 |  |  |  | 23.3 | 24.0 | 23.4 | top, guide |  |
| 20 | Runecloth Headband (13866) | 21.8 |  |  |  | 21.8 | 22.8 | 21.9 | top |  |
| 21 | Dreamweave Circlet (10041) | 22.0 |  |  |  | 22.0 | 22.5 | 22.1 | top |  |
| 28 | Ironweave Cowl (22302) | 16.2 |  |  | 4.7 | 20.9 | 21.6 | 20.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 48 | Mooncloth Circlet (14140) | 13.9 |  |  |  | 13.9 | 14.0 | 14.0 | guide |  |
| 64 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (29 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 23.6 |  |  |  | 23.6 | 32.5 | 21.3 | top, current |  |
| 2 | Nacreous Shell Necklace (22403) | 12.9 |  |  |  | 12.9 | 21.3 | 10.7 | top, guide |  |
| 3 | Shockseed Amulet (278546) | 21.2 |  |  |  | 21.2 | 21.0 | 21.2 | top |  |
| 4 | Lady Maye's Pendant (14558) | 18.6 |  |  |  | 18.6 | 19.6 | 18.6 | top, guide |  |
| 5 | Star of Mystaria (12103) | 8.3 |  |  |  | 8.3 | 19.5 | 5.5 | top, guide |  |
| 6 | Jeweled Amulet of Cainwyn (1443) | 16.6 |  |  |  | 16.6 | 17.9 | 16.7 | top |  |
| 7 | Umbrinoth's Heart (278913) | 16.6 |  |  |  | 16.6 | 17.2 | 16.6 | top |  |
| 8 | Onyxia Tooth Pendant (18404) | 8.7 |  |  |  | 8.7 | 16.9 | 6.4 | top |  |
| 9 | Hunter's Trophy (278980) | 3.5 |  |  |  | 3.5 | 16.5 | 0.0 | top, conditional |  |
| 10 | Beads of Ogre Mojo (22149) | 15.7 |  |  |  | 15.7 | 16.2 | 15.7 | top, guide |  |
| 11 | Orb of the Darkmoon (19426) | 15.9 |  |  |  | 15.9 | 15.7 | 16.0 | top, guide |  |
| 12 | Demon Worshipper's Necklace (287035) | 15.0 |  |  |  | 15.0 | 15.6 | 15.0 | top, conditional |  |
| 13 | Archlight Talisman (15856) | 13.9 |  |  |  | 13.9 | 14.3 | 13.9 | top |  |
| 14 | Museum Keeper's Chain (281636) | 13.2 |  |  |  | 13.2 | 13.6 | 13.2 | top |  |
| 15 | Skywarden Pendant (278298) | 5.4 |  |  |  | 5.4 | 13.6 | 3.2 | top |  |
| 16 | Horn of Ve'han (275736) | 2.8 |  |  |  | 2.8 | 13.4 | 0.0 | top |  |
| 17 | Prismatic Pendant of the Elder (12048, suffix 990397) | 12.4 |  |  |  | 12.4 | 13.3 | 12.5 | top |  |
| 18 | Tempest Talisman (18317) | 12.5 |  |  |  | 12.5 | 13.2 | 12.5 | top |  |
| 19 | Seed of Unreason (278271) | 11.9 |  |  |  | 11.9 | 12.6 | 11.8 | top |  |
| 20 | Elder Magus Pendant (18397) | 11.9 |  |  |  | 11.9 | 12.6 | 11.9 | top |  |
| 21 | Vermilion Necklace of the Elder (12027, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 22 | Granite Necklace of the Elder (12036, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 23 | Jungle Necklace of the Elder (12046, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 24 | Pebble of Kajaro (19599) | 11.7 |  |  |  | 11.7 | 12.3 | 11.8 | top |  |
| 25 | High Order Pendant (281286) | 11.2 |  |  |  | 11.2 | 11.8 | 11.2 | top |  |
| 26 | Whisperchain Amulet (278453) | 11.7 |  |  |  | 11.7 | 11.7 | 11.6 | top |  |
| 72 | Lei of Lilies (1315) | 2.8 |  |  |  | 2.8 | 3.2 | 2.9 | unvalued: unmodelled use |  |
| 73 | Lady Alizabeth's Pendant (13002) | 2.8 |  |  |  | 2.8 | 3.2 | 2.9 | guide |  |
| 102 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (26 of 370 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Mantle (280454) | 27.6 |  |  | 8.3 | 35.9 | 44.5 | 33.8 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Dreamless Sky Epaulets (278441) | 28.2 |  |  |  | 28.2 | 40.4 | 25.2 | top |  |
| 3 | Manaflare Mantle (273906) | 24.2 |  |  | 8.3 | 32.5 | 40.2 | 30.7 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 4 | Deepburn Mantle (278946) | 26.7 |  |  |  | 26.7 | 38.6 | 23.5 | top |  |
| 5 | Rugged Mantle of the Timbermaw (227808) | 33.2 |  |  |  | 33.2 | 33.8 | 33.1 | top |  |
| 6 | Spritewing Mantle (278263) | 28.7 |  |  |  | 28.7 | 30.3 | 28.6 | top |  |
| 7 | Sorcerer's Mantle (226936) | 20.7 |  |  | 4.5 | 25.2 | 26.2 | 25.1 | top, guide |  |
| 8 | Mantle of the Timbermaw (19050) | 25.4 |  |  |  | 25.4 | 26.1 | 25.4 | top, guide |  |
| 9 | Theramore Shoulderpads (271953) | 24.1 |  |  |  | 24.1 | 25.6 | 24.1 | top |  |
| 10 | Soulstealer Mantle (13374) | 15.4 |  |  |  | 15.4 | 24.9 | 13.2 | top, guide |  |
| 11 | Magister's Mantle (16689) | 18.4 |  |  | 4.3 | 22.7 | 23.9 | 22.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Sunderseer Mantle (13185) | 22.4 |  |  |  | 22.4 | 23.5 | 22.5 | top, guide |  |
| 13 | Shroud of the Nathrezim (18720) | 22.2 |  |  |  | 22.2 | 23.4 | 22.1 | top, guide |  |
| 14 | Burial Shawl (18681) | 22.7 |  |  |  | 22.7 | 23.3 | 22.7 | top, guide |  |
| 15 | Devout Mantle (16695) | 16.9 |  |  | 4.6 | 21.5 | 23.0 | 21.6 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Legion Commander Mantle (278922) | 21.9 |  |  |  | 21.9 | 22.8 | 21.9 | top |  |
| 17 | Highlander's Epaulets (20061) | 18.9 |  |  | 2.3 | 21.2 | 22.4 | 21.0 | top |  |
| 18 | Thuzadin Mantle (22412) | 20.6 |  |  |  | 20.6 | 21.5 | 20.7 | top, guide |  |
| 19 | Dreadmist Mantle (16701) | 16.2 |  |  | 3.9 | 20.1 | 20.9 | 20.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Elder Wizard's Mantle (13013) | 19.2 |  |  |  | 19.2 | 20.3 | 19.2 | top |  |
| 21 | Rotgrip Mantle (17732) | 19.3 |  |  |  | 19.3 | 20.2 | 19.4 | top, guide |  |
| 22 | Necropile Mantle (14633) | 14.2 |  |  | 4.6 | 18.8 | 19.6 | 18.9 | set partner |  |
| 25 | Argent Shoulders (19059) | 17.6 |  |  |  | 17.6 | 17.4 | 17.7 | guide |  |
| 26 | Ironweave Mantle (22305) | 12.5 |  |  | 4.7 | 17.2 | 17.7 | 17.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Runecloth Shoulders (13867) | 16.9 |  |  |  | 16.9 | 17.6 | 16.9 | guide |  |
| 58 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (26 of 995 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 20.8 |  |  |  | 20.8 | 30.0 | 18.5 | top |  |
| 2 | Decayer's Drape (278270) | 20.8 |  |  |  | 20.8 | 28.5 | 18.8 | top, current |  |
| 3 | Arcanoweave Cloak (272411) | 17.4 |  |  |  | 17.4 | 25.8 | 15.3 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 21.6 |  |  |  | 21.6 | 22.1 | 21.6 | top |  |
| 5 | Drape of the Black March (278917) | 19.3 |  |  |  | 19.3 | 19.7 | 19.1 | top |  |
| 6 | Eskhandar's Pelt (18204) | 8.7 |  |  |  | 8.7 | 16.9 | 6.4 | top, conditional |  |
| 7 | Shroud of the Exile (15421) | 15.2 |  |  |  | 15.2 | 15.7 | 15.2 | top, guide |  |
| 8 | Hide of the Wild (18510) | 15.2 |  |  |  | 15.2 | 15.5 | 15.2 | top, guide |  |
| 9 | Shroud of Vitality (278317) | 14.9 |  |  |  | 14.9 | 15.4 | 14.9 | top |  |
| 10 | Spritecaster Cape (11623) | 13.9 |  |  |  | 13.9 | 14.1 | 13.9 | top, guide |  |
| 11 | Royal Tribunal Cloak (13376) | 12.9 |  |  |  | 12.9 | 13.8 | 12.9 | top, guide |  |
| 12 | Cloak of the Cosmos (18389) | 13.0 |  |  |  | 13.0 | 13.7 | 13.0 | top |  |
| 13 | Omenfur Pelt (278962) | 2.8 |  |  |  | 2.8 | 13.4 | 0.0 | top |  |
| 14 | Heliotrope Cloak (18496) | 12.5 |  |  |  | 12.5 | 13.3 | 12.4 | top |  |
| 15 | Shroud of Arcane Mastery (22330) | 12.6 |  |  |  | 12.6 | 13.0 | 12.6 | top |  |
| 16 | Amplifying Cloak (18350) | 12.4 |  |  |  | 12.4 | 12.5 | 12.5 | top, guide |  |
| 17 | Master's Cloak of Magic (10249, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 17 | Master's Cloak of the Elder (10249, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 18 | Adventurer's Cape of Magic (10258, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 18 | Adventurer's Cape of the Elder (10258, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 19 | Masterwork Cape of Magic (10267, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 19 | Masterwork Cape of the Elder (10267, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 20 | Supreme Cape of Magic (15437, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 20 | Supreme Cape of the Elder (15437, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 21 | Expeditionary's Cape (271907) | 10.7 |  |  |  | 10.7 | 11.9 | 10.8 | top |  |
| 31 | Runecloth Cloak (13860) | 10.7 |  |  |  | 10.7 | 11.0 | 10.7 | top |  |

## chest (26 of 901 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Robes (280450) | 32.9 |  |  | 8.3 | 41.2 | 51.8 | 38.6 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Robe of Withered Boughs (278236) | 31.1 |  |  |  | 31.1 | 47.6 | 26.9 | top |  |
| 3 | Robe of the Archmage (14152) | 39.9 | 2.4 |  |  | 42.3 | 42.4 | 42.3 | top, guide |  |
| 4 | Vest of Unshackled Beasts (278541) | 41.6 |  |  |  | 41.6 | 42.3 | 41.8 | top, conditional |  |
| 5 | Sorcerer's Robes (226932) | 35.7 |  |  | 4.5 | 40.2 | 41.5 | 40.4 | top, guide |  |
| 6 | Alanna's Embrace (13314) | 35.3 |  |  |  | 35.3 | 35.9 | 35.4 | top, guide |  |
| 7 | Magister's Robes (16688) | 26.2 |  |  | 4.3 | 30.4 | 32.2 | 30.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Robes of Dark Summons (280057) | 17.6 |  |  |  | 17.6 | 31.9 | 13.8 | top, guide |  |
| 9 | The Postmaster's Tunic (13388) | 25.6 |  |  | 5.0 | 30.7 | 31.8 | 30.8 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | Darlissa's Embrace (278964) | 29.5 |  |  |  | 29.5 | 28.6 | 29.6 | top |  |
| 11 | Devout Robe (16690) | 21.8 |  |  | 4.6 | 26.4 | 28.1 | 26.5 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Robe of Everlasting Night (18385) | 26.4 |  |  |  | 26.4 | 26.8 | 26.5 | top, guide |  |
| 13 | Robe of Unseen Whispers (278420) | 25.5 |  |  |  | 25.5 | 26.7 | 25.6 | top |  |
| 14 | Dreadmist Robe (16700) | 19.4 |  |  | 3.9 | 23.3 | 24.8 | 23.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Robes of the Royal Crown (11924) | 24.1 |  |  |  | 24.1 | 24.7 | 24.2 | top, guide |  |
| 16 | Necropile Robe (14626) | 19.3 |  |  | 4.6 | 23.9 | 24.7 | 24.0 | top |  |
| 17 | Shaper's Robe (287037) | 23.6 |  |  |  | 23.6 | 24.5 | 23.7 | top |  |
| 18 | Master's Vest of Magic (10246, suffix 990589) | 22.2 |  |  |  | 22.2 | 21.6 | 22.3 | top |  |
| 19 | Master's Robe of Magic (10254, suffix 990589) | 22.2 |  |  |  | 22.2 | 21.6 | 22.3 | top |  |
| 19 | Master's Robe of the Elder (10254, suffix 990586) | 22.0 |  |  |  | 22.0 | 23.5 | 22.1 | top |  |
| 20 | Eternal Chestguard of Magic (14328, suffix 990589) | 22.2 |  |  |  | 22.2 | 21.6 | 22.3 | top |  |
| 20 | Eternal Chestguard of the Elder (14328, suffix 990586) | 22.0 |  |  |  | 22.0 | 23.5 | 22.1 | top |  |
| 21 | Eternal Wraps of Magic (14336, suffix 990589) | 22.2 |  |  |  | 22.2 | 21.6 | 22.3 | top |  |
| 21 | Eternal Wraps of the Elder (14336, suffix 990586) | 22.0 |  |  |  | 22.0 | 23.5 | 22.1 | top |  |
| 47 | Ironweave Robe (22301) | 13.9 |  |  | 4.7 | 18.6 | 19.4 | 18.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (25 of 339 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 23.9 |  |  |  | 23.9 | 24.2 | 24.0 | top, current |  |
| 2 | Moonwake Bands (278210) | 14.2 |  |  |  | 14.2 | 22.4 | 12.1 | top |  |
| 3 | Sorcerer's Bindings (226929) | 17.1 |  |  | 4.5 | 21.6 | 22.0 | 21.7 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19595) | 20.5 |  |  |  | 20.5 | 20.8 | 20.6 | top, guide |  |
| 5 | Dryad's Wrist Bindings (19596) | 17.8 |  |  |  | 17.8 | 17.9 | 17.9 | top |  |
| 6 | Black Court Bindings (279047) | 9.8 |  |  |  | 9.8 | 17.6 | 7.6 | top |  |
| 7 | Magister's Bindings (16683) | 12.2 |  |  | 4.3 | 16.5 | 17.3 | 16.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Necropile Cuffs (14629) | 11.3 |  |  | 4.6 | 15.9 | 16.6 | 16.0 | top |  |
| 9 | Sublime Wristguards (18497) | 15.0 |  |  |  | 15.0 | 15.5 | 15.0 | top, guide |  |
| 10 | Dreadmist Bracers (16703) | 10.8 |  |  | 3.9 | 14.7 | 15.5 | 14.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Ironweave Bracers (22313) | 5.9 |  |  | 4.7 | 10.6 | 15.2 | 9.5 | top, guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Devout Bracers (16697) | 9.3 |  |  | 4.6 | 13.9 | 14.6 | 13.9 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Manacle Cuffs (11962) | 13.6 |  |  |  | 13.6 | 14.4 | 13.6 | top, guide |  |
| 14 | Runecloth Cuffs (254123) | 13.2 |  |  |  | 13.2 | 13.6 | 13.2 | top, guide |  |
| 15 | Specterskin Bracers (278434) | 13.0 |  |  |  | 13.0 | 13.6 | 13.1 | top |  |
| 16 | Funeral Cuffs (12626) | 12.3 |  |  |  | 12.3 | 13.1 | 12.4 | top |  |
| 17 | Aristocratic Cuffs (12546) | 11.6 |  |  |  | 11.6 | 12.5 | 11.6 | top |  |
| 18 | Rootsilk Cuffs (279511) | 11.8 |  |  |  | 11.8 | 12.4 | 11.8 | top |  |
| 19 | High Councillor's Bracers of Magic (10136, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 19 | High Councillor's Bracers of the Elder (10136, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 20 | Master's Bracers of Magic (10248, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 21 | Eternal Bindings of Magic (14330, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 21 | Eternal Bindings of the Elder (14330, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 22 | Shackles of Lost Sisters (278505) | 11.6 |  |  |  | 11.6 | 11.6 | 11.7 | top |  |
| 24 | Nethershine Cuffs (254069) | 10.6 |  |  |  | 10.6 | 11.1 | 10.7 | guide |  |

## hands (25 of 383 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Gloves (280451) | 24.0 |  |  | 8.3 | 32.4 | 42.3 | 30.1 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Manaflare Gloves (273905) | 20.7 |  |  | 8.3 | 29.0 | 37.2 | 27.2 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Gloves of Distant Self (278971) | 35.7 |  |  |  | 35.7 | 36.5 | 35.6 | top |  |
| 4 | Sorcerer's Gauntlets (226930) | 20.1 |  |  | 4.5 | 24.6 | 33.6 | 22.5 | top, guide |  |
| 5 | Grips of Tortured Worlds (278923) | 28.0 |  |  |  | 28.0 | 29.1 | 27.8 | top |  |
| 6 | Dreadmist Wraps (16705) | 10.2 |  |  | 3.9 | 14.1 | 23.1 | 12.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Last Seer's Handwraps (278508) | 21.7 |  |  |  | 21.7 | 23.0 | 21.8 | top |  |
| 8 | Theramore Handwraps (271945) | 21.4 |  |  |  | 21.4 | 23.0 | 21.5 | top |  |
| 9 | Mirewoven Mitts (278413) | 12.0 |  |  |  | 12.0 | 22.9 | 9.5 | top |  |
| 10 | Gloves of Flourishing Grace (278407) | 21.5 |  |  |  | 21.5 | 22.3 | 21.4 | top |  |
| 11 | Hands of Power (13253) | 21.9 |  |  |  | 21.9 | 22.3 | 22.0 | top, guide |  |
| 12 | Magister's Gloves (16684) | 15.6 |  |  | 4.3 | 19.9 | 20.9 | 19.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Sandworm Skin Gloves (20716) | 20.7 |  |  |  | 20.7 | 20.5 | 20.7 | top |  |
| 14 | Theramore Handwraps (271946) | 18.4 |  |  |  | 18.4 | 19.7 | 18.4 | top |  |
| 15 | Mana Shaping Handwraps (22256) | 18.4 |  |  |  | 18.4 | 18.9 | 18.5 | top |  |
| 16 | Devout Gloves (16692) | 12.5 |  |  | 4.6 | 17.0 | 18.0 | 17.1 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Shadowy Laced Handwraps (18730) | 16.9 |  |  |  | 16.9 | 17.8 | 16.7 | top |  |
| 18 | Mooncloth Gloves (18409) | 16.8 |  |  |  | 16.8 | 17.6 | 16.8 | top |  |
| 19 | Hands of the Exalted Herald (12554) | 16.6 |  |  |  | 16.6 | 17.5 | 16.7 | top |  |
| 20 | Compound Gloves (287018) | 9.4 |  |  |  | 9.4 | 17.3 | 7.2 | top, guide |  |
| 22 | Master's Gloves of Magic (10251, suffix 990447) | 16.3 |  |  |  | 16.3 | 15.9 | 16.4 | top |  |
| 23 | Eternal Gloves of Magic (14333, suffix 990447) | 16.3 |  |  |  | 16.3 | 15.9 | 16.4 | top |  |
| 24 | Ironweave Gloves (22304) | 11.5 |  |  | 4.7 | 16.2 | 16.8 | 16.3 | top, unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Golden Gloves (254103) | 15.6 |  |  |  | 15.6 | 16.2 | 15.6 | guide |  |
| 28 | Runecloth Gloves (13863) | 14.9 |  |  |  | 14.9 | 15.5 | 15.0 | guide |  |

## waist (24 of 334 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 31.7 |  |  |  | 31.7 | 40.8 | 29.6 | top, current |  |
| 2 | Belt of the Archmage (18405) | 29.2 |  |  |  | 29.2 | 30.0 | 29.1 | top, guide |  |
| 3 | Webwoven Sash (278659) | 20.3 |  |  |  | 20.3 | 29.2 | 18.2 | top, conditional |  |
| 4 | Cincture of Possession (278428) | 27.6 |  |  |  | 27.6 | 28.1 | 27.7 | top |  |
| 5 | Magician's Cord (272393) | 26.8 |  |  |  | 26.8 | 28.0 | 26.9 | top, guide |  |
| 6 | Belt of Restorative Gales (278272) | 24.9 |  |  |  | 24.9 | 25.8 | 25.0 | top |  |
| 7 | Defiance Waistcord (278986) | 24.5 |  |  |  | 24.5 | 25.6 | 24.4 | top |  |
| 8 | Sorcerer's Belt (226934) | 20.5 |  |  | 4.5 | 25.0 | 25.6 | 25.1 | top, guide |  |
| 9 | Ban'thok Sash (11662) | 16.0 |  |  |  | 16.0 | 24.6 | 13.9 | top, guide |  |
| 10 | Magister's Belt (16685) | 18.8 |  |  | 4.3 | 23.1 | 24.2 | 23.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Clutch of Andros (13956) | 13.6 |  |  |  | 13.6 | 22.9 | 11.4 | top |  |
| 12 | Dreadmist Belt (16702) | 17.6 |  |  | 3.9 | 21.5 | 22.4 | 21.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Devout Belt (16696) | 16.3 |  |  | 4.6 | 20.9 | 22.3 | 21.0 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Highlander's Cloth Girdle (20047) | 19.3 |  |  | 2.3 | 21.6 | 21.8 | 21.5 | top |  |
| 15 | Dustfeather Sash (12589) | 21.0 |  |  |  | 21.0 | 21.8 | 21.1 | top |  |
| 16 | Stagspeaker Sash (279491) | 17.9 |  |  |  | 17.9 | 18.9 | 18.0 | top |  |
| 17 | Sash of the Broodmother (278548) | 17.7 |  |  |  | 17.7 | 18.3 | 17.8 | top |  |
| 18 | Wisdom of the Timbermaw (19047) | 17.3 |  |  |  | 17.3 | 18.2 | 17.4 | top |  |
| 19 | Stormpike Cloth Girdle (19094) | 17.8 |  |  |  | 17.8 | 18.1 | 17.8 | top, guide |  |
| 20 | Thuzadin Sash (18740) | 17.1 |  |  |  | 17.1 | 17.9 | 17.2 | top |  |
| 21 | Deeproar Cord (280011) | 16.3 |  |  |  | 16.3 | 17.6 | 16.3 | top |  |
| 22 | Ironweave Belt (22306) | 11.5 |  |  | 4.7 | 16.2 | 16.8 | 16.3 | top, unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Golden Waistcord (254089) | 13.5 |  |  |  | 13.5 | 13.9 | 13.5 | guide |  |
| 44 | Mana-infused Cord (279267) | 11.8 |  |  |  | 11.8 | 12.1 | 11.9 | guide |  |

## legs (26 of 421 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Moonscribe Trousers (278520) | 38.4 |  |  |  | 38.4 | 48.1 | 36.3 | top |  |
| 2 | Manaflare Pants (280453) | 38.5 |  |  | 8.3 | 46.8 | 47.8 | 47.0 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Wildweave Pants (278389) | 33.7 |  |  |  | 33.7 | 47.6 | 30.3 | top |  |
| 4 | Manaflare Pants (273904) | 34.4 |  |  | 8.3 | 42.7 | 43.5 | 42.8 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 5 | Dreadspun Legwraps (278934) | 29.5 |  |  |  | 29.5 | 42.1 | 26.2 | top |  |
| 6 | Sorcerer's Leggings (226933) | 26.2 |  |  | 4.5 | 30.7 | 39.8 | 28.7 | top, guide |  |
| 7 | Sentinel's Silk Leggings (22752) | 31.6 |  |  |  | 31.6 | 32.5 | 31.7 | top, guide |  |
| 8 | Magister's Leggings (16687) | 19.5 |  |  | 4.3 | 23.7 | 32.3 | 21.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | The Postmaster's Trousers (13389) | 23.3 |  |  | 5.0 | 28.3 | 29.7 | 28.4 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | Lucid Slumber Leggings (278448) | 28.1 |  |  |  | 28.1 | 29.3 | 28.2 | top |  |
| 11 | Legwraps of Gathering Flame (278970) | 26.5 |  |  |  | 26.5 | 27.5 | 26.5 | top |  |
| 12 | Skyshroud Leggings (13170) | 26.8 |  |  |  | 26.8 | 27.0 | 26.9 | top, guide |  |
| 13 | Spiritshroud Leggings (12965) | 25.0 |  |  |  | 25.0 | 26.1 | 25.1 | top, guide |  |
| 14 | Dreadmist Leggings (16699) | 20.2 |  |  | 3.9 | 24.1 | 25.3 | 24.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Ironweave Pants (22303) | 11.2 |  |  | 4.7 | 15.9 | 25.0 | 13.7 | top, unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Devout Skirt (16694) | 18.5 |  |  | 4.6 | 23.1 | 24.5 | 23.3 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Necropile Leggings (14632) | 18.3 |  |  | 4.6 | 22.9 | 24.2 | 23.0 | top |  |
| 18 | Sacred Cloth Leggings (18745) | 22.8 |  |  |  | 22.8 | 24.0 | 22.9 | top |  |
| 19 | Padre's Trousers (18386) | 21.4 |  |  |  | 21.4 | 23.0 | 20.9 | top |  |
| 20 | Leggings of Overwhelming Power (279495) | 13.0 |  |  |  | 13.0 | 22.3 | 10.8 | top |  |
| 21 | High Councillor's Pants of Magic (10141, suffix 990558) | 21.6 |  |  |  | 21.6 | 21.0 | 21.7 | top |  |
| 23 | Master's Leggings of Magic (10252, suffix 990558) | 21.6 |  |  |  | 21.6 | 21.0 | 21.7 | top |  |
| 24 | Eternal Sarong of Magic (14334, suffix 990558) | 21.6 |  |  |  | 21.6 | 21.0 | 21.7 | top |  |
| 34 | Incanter's Pantaloons (270127) | 18.1 |  |  |  | 18.1 | 19.0 | 17.7 | guide |  |
| 43 | Leggings of Curation (280025) | 15.9 |  |  |  | 15.9 | 16.1 | 15.4 | guide |  |
| 51 | Runecloth Pants (13865) | 12.9 |  |  |  | 12.9 | 13.1 | 13.0 | guide |  |

## feet (28 of 389 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 26.1 |  |  | 8.3 | 34.4 | 34.7 | 34.5 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Manaflare Boots (273907) | 22.9 |  |  | 8.3 | 31.3 | 31.5 | 31.3 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Sorcerer's Sandals (226931) | 25.4 |  |  | 4.5 | 29.9 | 30.8 | 30.0 | top, guide |  |
| 4 | Sayaadstep Sandals (278556) | 25.6 |  |  |  | 25.6 | 27.2 | 25.7 | top |  |
| 5 | Shriekstep Slippers (278463) | 14.2 |  |  |  | 14.2 | 26.0 | 11.4 | top |  |
| 6 | Footpads of Final Judgment (278976) | 25.1 |  |  |  | 25.1 | 26.0 | 25.2 | top, conditional |  |
| 7 | Kayser's Boots of Precision (22231) | 15.6 |  |  |  | 15.6 | 24.8 | 13.4 | top, guide |  |
| 8 | Footwraps of Serenity (278455) | 23.0 |  |  |  | 23.0 | 24.1 | 23.0 | top |  |
| 9 | Footwraps of the Fallen Watch (278254) | 23.1 |  |  |  | 23.1 | 23.9 | 23.2 | top, conditional |  |
| 10 | Ironweave Boots (22311) | 8.8 |  |  | 4.7 | 13.5 | 22.3 | 11.3 | top, guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Magister's Boots (16682) | 16.9 |  |  | 4.3 | 21.2 | 22.2 | 21.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Dragonrider Boots (18102) | 21.4 |  |  |  | 21.4 | 22.1 | 21.4 | top, guide |  |
| 13 | The Postmaster's Treads (13391) | 16.0 |  |  | 5.0 | 21.0 | 21.9 | 21.1 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 14 | Necropile Boots (14631) | 16.2 |  |  | 4.6 | 20.8 | 21.4 | 20.9 | top |  |
| 15 | Omnicast Boots (11822) | 20.3 |  |  |  | 20.3 | 20.7 | 20.3 | top, guide |  |
| 16 | Blackthorne Boots (278501) | 17.1 |  |  |  | 17.1 | 17.9 | 17.2 | top |  |
| 17 | Wolfrunner Shoes (13101) | 17.2 |  |  |  | 17.2 | 17.9 | 17.2 | top |  |
| 18 | Moonstep Slippers (278306) | 16.5 |  |  |  | 16.5 | 17.8 | 16.0 | top |  |
| 19 | Devout Sandals (16691) | 11.8 |  |  | 4.6 | 16.4 | 17.4 | 16.5 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Mooncloth Boots (15802) | 16.1 |  |  |  | 16.1 | 17.1 | 16.1 | top |  |
| 21 | Ogreseer Tower Boots (13282) | 16.1 |  |  |  | 16.1 | 17.1 | 16.2 | top |  |
| 22 | Master's Boots of Magic (10247, suffix 990447) | 16.3 |  |  |  | 16.3 | 15.9 | 16.4 | top |  |
| 23 | Dreadmist Sandals (16704) | 12.0 |  |  | 3.9 | 15.9 | 16.4 | 15.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Venomspew Footpads (275606) | 15.9 |  |  |  | 15.9 | 15.7 | 16.0 | top |  |
| 32 | Highlander's Cloth Boots (20054) | 12.6 |  |  | 2.3 | 15.0 | 15.2 | 15.0 | set partner |  |
| 34 | Golden Sandals (254115) | 13.9 |  |  |  | 13.9 | 14.3 | 13.9 | guide |  |
| 41 | Ghostweave Boots (254129) | 12.9 |  |  |  | 12.9 | 12.9 | 13.0 | guide |  |
| 66 | Stormcloth Boots (10039) | 5.2 |  |  |  | 5.2 | 5.1 | 5.3 | unvalued: set not in the sim |  |

## finger (30 of 633 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 23.4 |  |  |  | 23.4 | 33.3 | 20.9 | top, current |  |
| 2 | Channeler's Ring (272406) | 16.5 |  |  |  | 16.5 | 25.3 | 14.3 | top, current |  |
| 3 | Band of the Bound Wyrm (278395) | 12.6 |  |  |  | 12.6 | 22.9 | 9.8 | top, conditional |  |
| 4 | Songstone of Ironforge (12543) | 19.3 |  |  |  | 19.3 | 19.3 | 19.3 | top, guide |  |
| 5 | Ring of Violet Diamonds (278921) | 18.4 |  |  |  | 18.4 | 18.7 | 18.5 | top |  |
| 6 | Rune Band of Wizardry (22339) | 10.7 |  |  |  | 10.7 | 18.6 | 8.5 | top, guide |  |
| 7 | Astraea's Promise (278498) | 17.7 |  |  |  | 17.7 | 18.5 | 17.8 | top |  |
| 8 | Dragonslayer's Signet (18403) | 17.7 |  |  |  | 17.7 | 18.4 | 17.6 | top |  |
| 9 | Jereman's Bauble (275738) | 17.7 |  |  |  | 17.7 | 18.3 | 17.8 | top, guide |  |
| 10 | Warden's Signet of Brilliance (275982) | 18.3 |  |  |  | 18.3 | 18.1 | 18.2 | top, guide |  |
| 11 | Ring of Demonic Guile (18314) | 9.0 |  |  |  | 9.0 | 18.1 | 6.6 | top, guide |  |
| 12 | Band of the Damned (276073) | 17.5 |  |  |  | 17.5 | 18.1 | 17.6 | top, guide |  |
| 13 | The Postmaster's Seal (13392) | 12.5 |  |  | 5.0 | 17.6 | 17.8 | 17.6 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 14 | Maiden's Circle (13001) | 17.1 |  |  |  | 17.1 | 17.3 | 17.2 | top, guide |  |
| 15 | Don Julio's Band (19325) | 8.7 |  |  |  | 8.7 | 16.9 | 6.4 | top |  |
| 16 | Band of Fallen Ambition (280212) | 3.5 |  |  |  | 3.5 | 16.5 | 0.0 | top |  |
| 17 | Seal of Rivendare (13345) | 15.4 |  |  |  | 15.4 | 16.4 | 15.5 | top, guide |  |
| 18 | Watcher's Signet of Brilliance (275977) | 16.3 |  |  |  | 16.3 | 16.2 | 16.2 | top |  |
| 19 | Votive Ring (278519) | 15.3 |  |  |  | 15.3 | 15.9 | 15.3 | top |  |
| 20 | Paradox Band (279499) | 15.7 |  |  |  | 15.7 | 15.4 | 15.7 | top |  |
| 21 | Gloomrunner's Ring (278426) | 3.2 |  |  |  | 3.2 | 15.5 | 0.0 | top |  |
| 22 | Ring of Feral Hunger (279512) | 14.5 |  |  |  | 14.5 | 14.9 | 14.5 | top |  |
| 24 | Don Rodrigo's Band (21563) | 14.7 |  |  |  | 14.7 | 14.6 | 14.6 | top |  |
| 26 | Blood of the Martyr (17045) | 13.9 |  |  |  | 13.9 | 14.3 | 13.9 | top, guide |  |
| 28 | Darkened Apotheosis Signet (280213) | 13.9 |  |  |  | 13.9 | 14.2 | 13.9 | top |  |
| 29 | Nighthunt Signet (278547) | 14.0 |  |  |  | 14.0 | 14.2 | 14.0 | top |  |
| 31 | Don Mauricio's Band of Domination (22433) | 13.7 |  |  |  | 13.7 | 13.6 | 13.6 | guide |  |
| 37 | Loop of Lingering Echoes (278433) | 11.9 |  |  |  | 11.9 | 12.6 | 11.8 | conditional |  |
| 56 | Tarnished Elven Ring (18500) | 2.2 |  |  |  | 2.2 | 10.3 | 0.0 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (72 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 2.6 | 9.5 |  |  | 12.1 | 21.9 | 9.5 | top, conditional | yes |
| 2 | Weakness Analyzer (272438) | 11.8 | 0.5 |  |  | 12.3 | 11.9 | 12.3 | top, current | yes |
| 3 | Cannonball Runner (13382) | 1.1 | 7.0 |  |  | 8.1 | 12.2 | 7.0 | top, conditional |  |
| 4 | Left Tusk of Umbrinoth (278990) | 2.4 |  |  |  | 2.4 | 11.3 | 0.0 | top, conditional |  |
| 5 | Chained Essence of Eranikus (10455) | 0.0 | 11.3 |  |  | 11.3 | 11.3 | 11.3 | top, current |  |
| 6 | Blackhand's Breadth (13965) | 6.5 | 4.0 |  |  | 10.5 | 10.7 | 10.4 | top, conditional |  |
| 7 | Draconic Infused Emblem (22268) | 0.0 | 10.3 |  |  | 10.3 | 10.3 | 10.3 | top, guide |  |
| 8 | Smolderweb's Eye (13213) | 2.2 |  |  |  | 2.2 | 10.3 | 0.0 | top, guide |  |
| 9 | Royal Seal of Eldre'Thalas (18468) | 9.8 |  |  |  | 9.8 | 9.9 | 9.5 | top, guide |  |
| 10 | Briarwood Reed (12930) | 9.8 |  |  |  | 9.8 | 9.5 | 9.8 | top, guide |  |
| 11 | Infernal Lasso (219345) | 5.2 | 4.4 |  |  | 9.7 | 9.5 | 9.7 | top, guide |  |
| 12 | Cleansed Vilebranch Icon (270276) | 8.5 |  |  |  | 8.5 | 8.4 | 8.4 | top, guide |  |
| 13 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 8.4 |  |  | 8.4 | 8.4 | 8.4 | top |  |
| 14 | Zarla's Snack Pouch (276744) | 7.2 |  |  |  | 7.2 | 7.0 | 7.2 | top, guide |  |
| 15 | Cleansed Vilebranch Medallion (270275) | 1.5 |  |  |  | 1.5 | 7.2 | 0.0 | top, guide |  |
| 16 | Eye of the Beast (13968) | 6.5 | 0.5 |  |  | 7.0 | 7.2 | 6.9 | top, guide |  |
| 17 | Burst of Knowledge (11832) | 1.7 | 4.3 |  |  | 6.0 | 6.7 | 5.4 | top |  |
| 18 | Bolt's Charged Eyeball (280032) | 0.0 | 6.7 |  |  | 6.7 | 6.7 | 6.7 | top, conditional |  |
| 19 | Serenity Field (272439) | 4.6 | 1.0 |  |  | 5.6 | 5.4 | 5.6 | top |  |
| 20 | Second Wind (11819) | 3.3 | 1.6 |  |  | 4.9 | 4.8 | 4.9 | top, conditional |  |
| 21 | Everlook Delivery Bot (274760) | 0.0 | 4.5 |  |  | 4.5 | 4.5 | 4.5 | top |  |
| 22 | Barov Peasant Caller (14023) | 0.0 | 4.1 |  |  | 4.1 | 4.1 | 4.1 | top |  |
| 23 | Uther's Strength (11302) | 3.9 |  |  |  | 3.9 | 3.8 | 3.9 | top |  |
| 25 | Ankh of Life (1713) | 2.2 |  |  |  | 2.2 | 2.5 | 2.3 | unvalued: unmodelled use |  |
| 28 | Golden Banana (270226) | 0.0 | 2.2 |  |  | 2.2 | 2.2 | 2.2 | conditional |  |
| 30 | Thunderbrew's Boot Flask (744) | 1.5 |  |  |  | 1.5 | 1.7 | 1.5 | unvalued: unmodelled use |  |
| 32 | Smokey's Lighter (13171) | 0.0 | 1.4 |  |  | 1.4 | 1.4 | 1.4 | conditional |  |
| 36 | Flamebreak Talisman (280071) | 0.0 | 0.3 |  |  | 0.3 | 0.3 | 0.3 | conditional |  |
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
| 83 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 84 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 92 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 98 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 99 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 103 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 112 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 114 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 117 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## mainhand (43 of 631 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 88.5 | 7.1 |  |  | 95.6 | 95.3 | 95.7 | top, top two-hand, conditional |  |
| 2 | Ironbark Staff (20069) | 79.5 |  |  |  | 79.5 | 79.1 | 79.6 | top, top two-hand |  |
| 3 | Headmaster's Charge (13937) | 62.6 | 11.4 |  |  | 74.0 | 72.8 | 74.3 | top, top two-hand, guide |  |
| 4 | Dream's Divide (279513) | 65.2 |  |  |  | 65.2 | 72.1 | 63.3 | top, top one-hand, current |  |
| 5 | Staff of Sorrow (280082) | 59.3 |  |  |  | 59.3 | 71.8 | 56.4 | top, top two-hand, guide |  |
| 6 | Eventide Blade (278221) | 70.6 |  |  |  | 70.6 | 68.9 | 70.7 | top, top one-hand, conditional | yes |
| 7 | Nanaya's Control Spire (280023) | 69.9 |  |  |  | 69.9 | 70.0 | 69.6 | top, top two-hand, guide |  |
| 8 | Lord Valthalak's Staff of Command (22335) | 61.8 |  |  |  | 61.8 | 70.0 | 59.9 | top, top two-hand, guide |  |
| 9 | Gallowsbough (278664) | 68.9 |  |  |  | 68.9 | 70.0 | 68.9 | top, top two-hand |  |
| 10 | Parallax (278671) | 69.8 |  |  |  | 69.8 | 69.8 | 69.5 | top, top two-hand |  |
| 11 | Astralthorn Dagger (278454) | 69.0 |  |  |  | 69.0 | 67.0 | 69.3 | top, top one-hand |  |
| 12 | Rod of the Ogre Magi (18534) | 67.6 |  |  |  | 67.6 | 68.0 | 67.8 | top, top two-hand, guide |  |
| 13 | Stoneflower Staff (18353) | 66.7 |  |  |  | 66.7 | 67.0 | 66.8 | top, top two-hand, guide |  |
| 14 | Sageclaw (20070) | 64.0 |  |  |  | 64.0 | 62.5 | 64.2 | top, top one-hand, guide |  |
| 15 | Crackling Staff (19102) | 63.4 |  |  |  | 63.4 | 63.6 | 63.6 | top, top two-hand |  |
| 16 | Trindlehaven Staff (13161) | 62.1 |  |  |  | 62.1 | 62.9 | 61.8 | top, top two-hand |  |
| 17 | Wit's Edge (276632) | 59.0 |  |  |  | 59.0 | 57.7 | 59.2 | top, top one-hand, guide |  |
| 18 | Witchblade (13964) | 58.4 |  |  |  | 58.4 | 57.4 | 58.7 | top, top one-hand, guide |  |
| 19 | Dancing Sliver (15854) | 57.1 |  |  |  | 57.1 | 57.3 | 57.4 | top |  |
| 20 | Wisepaw Totem (274420) | 57.0 |  |  |  | 57.0 | 57.2 | 57.2 | top |  |
| 21 | Clever Expeditionary's Spellblade (271928) | 54.6 |  |  |  | 54.6 | 54.1 | 54.8 | top one-hand, guide |  |
| 25 | Spire of the Stoneshaper (12532) | 52.0 |  |  |  | 52.0 | 51.9 | 52.2 | unvalued: unmodelled use |  |
| 29 | Blade of Eternal Darkness (17780) | 40.5 | 9.0 |  |  | 49.5 | 48.4 | 49.7 | top one-hand |  |
| 30 | Grove Subjugator's Blade (287034) | 49.1 |  |  |  | 49.1 | 47.7 | 49.1 | top one-hand, guide |  |
| 32 | Arbiter's Blade (11784) | 43.7 |  |  |  | 43.7 | 48.6 | 42.4 | top one-hand, guide |  |
| 34 | Mind Carver (18396) | 47.1 |  |  |  | 47.1 | 45.7 | 47.3 | guide |  |
| 35 | Blade of Necromancy (22332) | 47.1 |  |  |  | 47.1 | 45.7 | 47.3 | top one-hand |  |
| 81 | Secare'alas, Edge of Shattering Skies (278461) | 2.8 |  |  |  | 2.8 | 13.4 | 0.0 | conditional |  |
| 84 | Yjn'raathma, Sword of the Still Wind (278224) | 2.4 |  |  |  | 2.4 | 11.3 | 0.0 | conditional |  |
| 89 | Ironwood Blade (279259) | 2.2 |  |  |  | 2.2 | 10.3 | 0.0 | guide |  |
| 112 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 114 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 118 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 119 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 121 | Enchanted Azsharite Felbane Sword (10696) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 122 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 123 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 128 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 140 | Pip's Skinner (12709) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 151 | Argent Avenger (13246) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 156 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 170 | Fiendish Machete (18310) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 172 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (28 of 570 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 23.4 | 16.5 |  |  | 40.0 | 40.6 | 40.1 | top, current | yes |
| 2 | Book of the Dead (13353) | 10.9 | 16.5 |  |  | 27.4 | 28.6 | 27.5 | top |  |
| 3 | Therazane's Touch (19315) | 19.0 |  |  |  | 19.0 | 18.4 | 19.0 | top, guide |  |
| 4 | Obsidian Bauble (18316) | 18.5 |  |  |  | 18.5 | 18.8 | 18.5 | top, guide |  |
| 5 | Scepter of Interminable Focus (22329) | 13.9 |  |  |  | 13.9 | 18.8 | 12.7 | top |  |
| 6 | Tome of the Lost (22253) | 16.0 |  |  |  | 16.0 | 16.1 | 16.0 | top, guide |  |
| 7 | Despair's End (278405) | 15.0 |  |  |  | 15.0 | 15.6 | 15.0 | top |  |
| 8 | Glowing Black Orb (20694) | 13.9 |  |  |  | 13.9 | 14.3 | 13.9 | top |  |
| 9 | Penelope's Rose (15805) | 13.1 |  |  |  | 13.1 | 13.9 | 13.1 | top, guide |  |
| 10 | Spellbound Tome (18695) | 12.9 |  |  |  | 12.9 | 13.8 | 12.9 | top |  |
| 11 | Tome of Arcane Domination (19308) | 13.8 |  |  |  | 13.8 | 13.8 | 13.6 | top, guide |  |
| 12 | Spirit of Aquementas (11904) | 13.7 |  |  |  | 13.7 | 13.3 | 13.8 | top, guide |  |
| 13 | Cloud Stone (17737) | 6.5 |  |  |  | 6.5 | 13.6 | 4.8 | top |  |
| 14 | High Councillor's Scepter of the Elder (15941, suffix 990397) | 12.4 |  |  |  | 12.4 | 13.3 | 12.5 | top |  |
| 15 | Master's Rod of the Elder (15942, suffix 990397) | 12.4 |  |  |  | 12.4 | 13.3 | 12.5 | top |  |
| 16 | Eternal Rod of the Elder (15989, suffix 990397) | 12.4 |  |  |  | 12.4 | 13.3 | 12.5 | top |  |
| 17 | Elegant Scepter of Magic (15940, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 17 | Elegant Scepter of the Elder (15940, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 18 | Bonecaster's Star of Magic (15986, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 18 | Bonecaster's Star of the Elder (15986, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 19 | Astral Orb of Magic (15987, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 19 | Astral Orb of the Elder (15987, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 20 | Resplendent Orb of Magic (15988, suffix 990410) | 11.8 |  |  |  | 11.8 | 11.4 | 11.8 | top |  |
| 20 | Resplendent Orb of the Elder (15988, suffix 990406) | 11.7 |  |  |  | 11.7 | 12.4 | 11.7 | top |  |
| 21 | Gryphon Rider's Crop (270112) | 12.0 |  |  |  | 12.0 | 12.3 | 12.1 | top |  |
| 50 | Lapidis Tankard of Tidesippe (4696) | 6.0 |  |  |  | 6.0 | 6.7 | 6.1 | unvalued: unmodelled use |  |
| 58 | Testament of Hope (13315) | 4.9 |  |  |  | 4.9 | 4.9 | 4.9 | unvalued: unmodelled use |  |
| 71 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (22 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 13.4 |  |  |  | 13.4 | 13.5 | 13.4 | top |  |
| 2 | Oblivion's Touch (18761) | 10.1 |  |  |  | 10.1 | 10.4 | 10.1 | top, guide |  |
| 3 | Bonecreeper Stylus (13938) | 10.2 |  |  |  | 10.2 | 10.3 | 10.2 | top, guide |  |
| 4 | Sorrow's Reflection (278667) | 8.5 |  |  |  | 8.5 | 8.4 | 8.4 | top |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 7.2 |  |  |  | 7.2 | 7.0 | 7.2 | top |  |
| 5 | Lunar Wand of the Elder (15283, suffix 990229) | 6.9 |  |  |  | 6.9 | 7.4 | 6.9 | top |  |
| 6 | Ritssyn's Wand of Bad Mojo (22408) | 7.2 |  |  |  | 7.2 | 7.0 | 7.2 | top, current |  |
| 7 | Sparklance Wand (280031) | 7.0 |  |  |  | 7.0 | 7.1 | 6.9 | top |  |
| 8 | Felflick's Fire Flicker (275837) | 6.9 |  |  |  | 6.9 | 6.7 | 6.9 | top, guide |  |
| 9 | Wand of Arcane Potency (18338) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | top |  |
| 10 | Glowstar Rod of the Elder (15281, suffix 990194) | 6.1 |  |  |  | 6.1 | 6.5 | 6.1 | top |  |
| 11 | Dragon Finger of the Elder (15282, suffix 990194) | 6.1 |  |  |  | 6.1 | 6.5 | 6.1 | top |  |
| 12 | Wand of Eternal Light (22254) | 6.0 |  |  |  | 6.0 | 6.5 | 5.9 | top |  |
| 13 | Torch of Light (279246) | 6.0 |  |  |  | 6.0 | 6.1 | 6.0 | top, guide |  |
| 14 | Tidesong Wand (276735) | 5.7 |  |  |  | 5.7 | 6.0 | 5.6 | top |  |
| 15 | Lethtendris's Wand (18301) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | top |  |
| 16 | Greater Eternal Wand (249237) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | top |  |
| 17 | Ivory Wand of the Elder (15279, suffix 990186) | 5.5 |  |  |  | 5.5 | 5.9 | 5.5 | top |  |
| 18 | Wizard's Hand of the Elder (15280, suffix 990186) | 5.5 |  |  |  | 5.5 | 5.9 | 5.5 | top |  |
| 19 | Lesser Eternal Wand (249232) | 5.2 |  |  |  | 5.2 | 5.1 | 5.3 | top |  |
| 20 | Wand of Pale Light (278305) | 5.2 |  |  |  | 5.2 | 5.1 | 5.3 | top |  |
| 21 | Satyr's Touch (287036) | 1.1 |  |  |  | 1.1 | 5.2 | 0.0 | top |  |


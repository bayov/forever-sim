# Shortlist: mage_arcane

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `f49bd076dd0fb714f22a`, in 1m20s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 17.1% (above 17% spell hit).

Final set: spell hit 16.6% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 7.1138, SpellHaste -4.6525, SpellPenetration 1.7369, SpellPower 0.6211, SpellDamage 0.6211, Intellect 0.5938
- below 17% spell hit: Hit 10.7685, Crit 6.9813, SpellHaste -3.7768, SpellPenetration 1.6852, SpellPower 0.6000, SpellDamage 0.6000
- above 17% spell hit: Crit 7.1138, SpellHaste -4.6525, SpellPenetration 1.7369, SpellPower 0.6211, SpellDamage 0.6211, Intellect 0.5938

## head (25 of 419 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Crown (280455) | 38.1 |  |  | 8.0 | 46.1 | 45.5 | 46.1 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Sorcerer's Crown (226935) | 40.2 |  |  | 4.3 | 44.5 | 43.9 | 44.5 | top, guide |  |
| 3 | Crown of the Hollow Queen (278615) | 33.9 |  |  |  | 33.9 | 44.0 | 33.9 | top |  |
| 4 | Tempestwing Circlet (278280) | 41.8 |  |  |  | 41.8 | 41.4 | 41.8 | top | yes |
| 5 | Netherwind Crown (16914) | 38.2 |  |  |  | 38.2 | 37.2 | 38.2 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 6 | Hood of Twisted Renewal (278247) | 37.3 |  |  |  | 37.3 | 36.9 | 37.3 | top |  |
| 7 | Spellweaver's Turban (22267) | 23.6 |  |  |  | 23.6 | 33.6 | 23.6 | top, guide |  |
| 8 | Circlet of Preserved Moments (278940) | 33.4 |  |  |  | 33.4 | 33.0 | 33.4 | top |  |
| 9 | The Postmaster's Band (13390) | 26.5 |  |  | 4.8 | 31.3 | 31.1 | 31.3 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | Dreadmist Mask (16698) | 25.2 |  |  | 3.7 | 28.9 | 28.8 | 28.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Magister's Crown (16686) | 24.6 |  |  | 4.0 | 28.6 | 28.6 | 28.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Crimson Felt Hat (18727) | 26.9 |  |  |  | 26.9 | 26.4 | 26.9 | top, guide |  |
| 13 | Headdress of Enduring Faith (278318) | 26.3 |  |  |  | 26.3 | 26.3 | 26.3 | top |  |
| 14 | Devout Crown (16693) | 22.1 |  |  | 4.0 | 26.2 | 26.2 | 26.2 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Crown of the Ogre King (18526) | 26.1 |  |  |  | 26.1 | 25.9 | 26.1 | top |  |
| 16 | Cap of the Scarlet Savant (12752) | 26.1 |  |  |  | 26.1 | 26.0 | 26.1 | top |  |
| 17 | Chief Architect's Monocle (11839) | 15.0 |  |  |  | 15.0 | 25.9 | 15.0 | top |  |
| 18 | Starfire Tiara (12604) | 23.2 |  |  |  | 23.2 | 22.9 | 23.2 | top |  |
| 19 | Cowl of Dark Ambition (280072) | 22.5 |  |  |  | 22.5 | 22.2 | 22.5 | top, guide |  |
| 20 | Dreamweave Circlet (10041) | 21.8 |  |  |  | 21.8 | 21.4 | 21.8 | top |  |
| 21 | Bad Hat (260212) | 21.5 |  |  |  | 21.5 | 21.4 | 21.5 | top |  |
| 29 | Ironweave Cowl (22302) | 15.7 |  |  | 4.7 | 20.4 | 20.2 | 20.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 49 | Mooncloth Circlet (14140) | 14.1 |  |  |  | 14.1 | 13.8 | 14.1 | guide |  |
| 64 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 20.3 |  |  |  | 20.3 | 31.6 | 20.3 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 21.6 |  |  |  | 21.6 | 21.0 | 21.6 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 10.3 |  |  |  | 10.3 | 21.0 | 10.3 | top, guide |  |
| 4 | Star of Mystaria (12103) | 5.8 |  |  |  | 5.8 | 19.9 | 5.8 | top, guide |  |
| 5 | Lady Maye's Pendant (14558) | 18.1 |  |  |  | 18.1 | 18.0 | 18.1 | top, guide |  |
| 6 | Onyxia Tooth Pendant (18404) | 7.1 |  |  |  | 7.1 | 17.7 | 7.1 | top |  |
| 7 | Hunter's Trophy (278980) | 0.0 |  |  |  | 0.0 | 17.2 | 0.0 | top, conditional |  |
| 8 | Jeweled Amulet of Cainwyn (1443) | 16.8 |  |  |  | 16.8 | 16.8 | 16.8 | top |  |
| 9 | Umbrinoth's Heart (278913) | 16.6 |  |  |  | 16.6 | 16.4 | 16.6 | top |  |
| 10 | Orb of the Darkmoon (19426) | 15.5 |  |  |  | 15.5 | 15.1 | 15.5 | top, guide |  |
| 11 | Beads of Ogre Mojo (22149) | 15.2 |  |  |  | 15.2 | 15.0 | 15.2 | top, guide |  |
| 12 | Demon Worshipper's Necklace (287035) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top, conditional |  |
| 13 | Skywarden Pendant (278298) | 3.6 |  |  |  | 3.6 | 14.3 | 3.6 | top |  |
| 14 | Horn of Ve'han (275736) | 0.0 |  |  |  | 0.0 | 14.0 | 0.0 | top |  |
| 15 | Archlight Talisman (15856) | 13.4 |  |  |  | 13.4 | 13.2 | 13.4 | top |  |
| 16 | Tempest Talisman (18317) | 13.3 |  |  |  | 13.3 | 13.2 | 13.3 | top |  |
| 17 | Museum Keeper's Chain (281636) | 12.8 |  |  |  | 12.8 | 12.6 | 12.8 | top |  |
| 18 | Prismatic Pendant of the Elder (12048, suffix 990397) | 12.5 |  |  |  | 12.5 | 12.5 | 12.5 | top |  |
| 19 | Seed of Unreason (278271) | 12.5 |  |  |  | 12.5 | 12.4 | 12.5 | top |  |
| 20 | Everstaring Abomination Eye (284097) | 1.4 |  |  |  | 1.4 | 12.2 | 1.4 | top |  |
| 21 | Whisperchain Amulet (278453) | 12.1 |  |  |  | 12.1 | 11.8 | 12.1 | top |  |
| 22 | Elder Magus Pendant (18397) | 11.9 |  |  |  | 11.9 | 11.9 | 11.9 | top |  |
| 23 | Pebble of Kajaro (19599) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 24 | Vermilion Necklace of the Elder (12027, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 25 | Granite Necklace of the Elder (12036, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 26 | Jungle Necklace of the Elder (12046, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 27 | Amulet of the Redeemed (22327) | 10.9 |  |  |  | 10.9 | 10.9 | 10.9 | top |  |
| 69 | Lei of Lilies (1315) | 3.5 |  |  |  | 3.5 | 3.6 | 3.5 | unvalued: unmodelled use |  |
| 70 | Lady Alizabeth's Pendant (13002) | 3.5 |  |  |  | 3.5 | 3.6 | 3.5 | guide |  |
| 102 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (26 of 370 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Mantle (280454) | 25.2 |  |  | 8.0 | 33.2 | 43.5 | 33.2 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Manaflare Mantle (273906) | 22.1 |  |  | 8.0 | 30.1 | 39.4 | 30.1 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Dreamless Sky Epaulets (278441) | 24.3 |  |  |  | 24.3 | 39.1 | 24.3 | top |  |
| 4 | Deepburn Mantle (278946) | 23.3 |  |  |  | 23.3 | 38.7 | 23.3 | top |  |
| 5 | Rugged Mantle of the Timbermaw (227808) | 32.8 |  |  |  | 32.8 | 32.2 | 32.8 | top |  |
| 6 | Spritewing Mantle (278263) | 28.8 |  |  |  | 28.8 | 28.6 | 28.8 | top |  |
| 7 | Mantle of the Timbermaw (19050) | 25.4 |  |  |  | 25.4 | 25.0 | 25.4 | top, guide |  |
| 8 | Sorcerer's Mantle (226936) | 21.0 |  |  | 4.3 | 25.2 | 25.0 | 25.2 | top, guide |  |
| 9 | Soulstealer Mantle (13374) | 13.1 |  |  |  | 13.1 | 24.0 | 13.1 | top, guide |  |
| 10 | Theramore Shoulderpads (271953) | 23.5 |  |  |  | 23.5 | 23.4 | 23.5 | top |  |
| 11 | Sunderseer Mantle (13185) | 22.9 |  |  |  | 22.9 | 22.6 | 22.9 | top, guide |  |
| 12 | Shroud of the Nathrezim (18720) | 22.8 |  |  |  | 22.8 | 22.7 | 22.8 | top, guide |  |
| 13 | Magister's Mantle (16689) | 18.0 |  |  | 4.0 | 22.0 | 22.0 | 22.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Burial Shawl (18681) | 21.9 |  |  |  | 21.9 | 21.6 | 21.9 | top, guide |  |
| 15 | Legion Commander Mantle (278922) | 21.2 |  |  |  | 21.2 | 21.0 | 21.2 | top |  |
| 16 | Devout Mantle (16695) | 17.1 |  |  | 4.0 | 21.1 | 21.2 | 21.1 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Highlander's Epaulets (20061) | 18.8 |  |  | 2.3 | 21.1 | 20.4 | 21.1 | top |  |
| 18 | Thuzadin Mantle (22412) | 20.0 |  |  |  | 20.0 | 19.8 | 20.0 | top, guide |  |
| 19 | Dreadmist Mantle (16701) | 15.7 |  |  | 3.7 | 19.5 | 19.3 | 19.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Shoulders of the First Priestess (279487) | 19.0 |  |  |  | 19.0 | 18.9 | 19.0 | top |  |
| 21 | Rotgrip Mantle (17732) | 18.8 |  |  |  | 18.8 | 18.6 | 18.8 | top, guide |  |
| 24 | Necropile Mantle (14633) | 14.2 |  |  | 3.5 | 17.8 | 17.7 | 17.8 | set partner |  |
| 25 | Argent Shoulders (19059) | 17.2 |  |  |  | 17.2 | 16.7 | 17.2 | guide |  |
| 26 | Ironweave Mantle (22305) | 12.1 |  |  | 4.7 | 16.8 | 16.6 | 16.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Runecloth Shoulders (13867) | 16.4 |  |  |  | 16.4 | 16.2 | 16.4 | guide |  |
| 58 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (22 of 995 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 17.7 |  |  |  | 17.7 | 29.2 | 17.7 | top, current |  |
| 2 | Decayer's Drape (278270) | 18.6 |  |  |  | 18.6 | 28.8 | 18.6 | top | yes |
| 3 | Arcanoweave Cloak (272411) | 14.7 |  |  |  | 14.7 | 25.2 | 14.7 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 21.3 |  |  |  | 21.3 | 20.9 | 21.3 | top |  |
| 5 | Drape of the Black March (278917) | 19.8 |  |  |  | 19.8 | 19.5 | 19.8 | top |  |
| 6 | Eskhandar's Pelt (18204) | 7.1 |  |  |  | 7.1 | 17.7 | 7.1 | top, conditional |  |
| 7 | Shroud of Vitality (278317) | 15.1 |  |  |  | 15.1 | 14.9 | 15.1 | top |  |
| 8 | Shroud of the Exile (15421) | 15.0 |  |  |  | 15.0 | 14.9 | 15.0 | top, guide |  |
| 9 | Hide of the Wild (18510) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top, guide |  |
| 10 | Omenfur Pelt (278962) | 0.0 |  |  |  | 0.0 | 14.0 | 0.0 | top |  |
| 11 | Spritecaster Cape (11623) | 13.7 |  |  |  | 13.7 | 13.4 | 13.7 | top, guide |  |
| 12 | Heliotrope Cloak (18496) | 13.1 |  |  |  | 13.1 | 13.0 | 13.1 | top |  |
| 13 | Shroud of Arcane Mastery (22330) | 12.9 |  |  |  | 12.9 | 12.7 | 12.9 | top |  |
| 14 | Cloak of the Cosmos (18389) | 12.7 |  |  |  | 12.7 | 12.6 | 12.7 | top |  |
| 15 | Amplifying Cloak (18350) | 12.6 |  |  |  | 12.6 | 12.3 | 12.6 | top, guide |  |
| 16 | Royal Tribunal Cloak (13376) | 12.6 |  |  |  | 12.6 | 12.6 | 12.6 | top, guide |  |
| 17 | Master's Cloak of the Elder (10249, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 18 | Adventurer's Cape of the Elder (10258, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 19 | Masterwork Cape of the Elder (10267, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 20 | Supreme Cape of the Elder (15437, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 21 | Expeditionary's Cape (271907) | 10.9 |  |  |  | 10.9 | 11.0 | 10.9 | top |  |
| 31 | Elegant Cloak of the Elder (10212, suffix 990222) | 10.5 |  |  |  | 10.5 | 10.4 | 10.5 | top |  |

## chest (23 of 901 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Robes (280450) | 30.2 |  |  | 8.0 | 38.2 | 50.6 | 38.2 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Robe of Withered Boughs (278236) | 25.8 |  |  |  | 25.8 | 46.7 | 25.8 | top |  |
| 3 | Robe of the Archmage (14152) | 39.1 | 2.0 |  |  | 41.1 | 40.1 | 41.1 | top, current |  |
| 4 | Vest of Unshackled Beasts (278541) | 41.0 |  |  |  | 41.0 | 40.2 | 41.0 | top, conditional |  |
| 5 | Sorcerer's Robes (226932) | 36.1 |  |  | 4.3 | 40.3 | 39.9 | 40.3 | top, guide |  |
| 6 | Alanna's Embrace (13314) | 34.8 |  |  |  | 34.8 | 34.2 | 34.8 | top, guide |  |
| 7 | Robes of Dark Summons (280057) | 13.0 |  |  |  | 13.0 | 32.0 | 13.0 | top, guide |  |
| 8 | The Postmaster's Tunic (13388) | 25.4 |  |  | 4.8 | 30.2 | 29.9 | 30.2 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 9 | Magister's Robes (16688) | 26.0 |  |  | 4.0 | 29.9 | 29.9 | 29.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Darlissa's Embrace (278964) | 29.1 |  |  |  | 29.1 | 28.1 | 29.1 | top |  |
| 11 | Devout Robe (16690) | 22.1 |  |  | 4.0 | 26.2 | 26.2 | 26.2 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Robe of Unseen Whispers (278420) | 25.7 |  |  |  | 25.7 | 25.5 | 25.7 | top |  |
| 13 | Robe of Everlasting Night (18385) | 25.7 |  |  |  | 25.7 | 25.2 | 25.7 | top, guide |  |
| 14 | Robes of the Royal Crown (11924) | 24.1 |  |  |  | 24.1 | 23.7 | 24.1 | top, guide |  |
| 15 | Dreadmist Robe (16700) | 20.0 |  |  | 3.7 | 23.8 | 23.7 | 23.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Shaper's Robe (287037) | 23.6 |  |  |  | 23.6 | 23.3 | 23.6 | top |  |
| 17 | Necropile Robe (14626) | 19.3 |  |  | 3.5 | 22.8 | 22.6 | 22.8 | top |  |
| 18 | Master's Vest of the Elder (10246, suffix 990586) | 22.1 |  |  |  | 22.1 | 22.0 | 22.1 | top |  |
| 19 | Master's Robe of the Elder (10254, suffix 990586) | 22.1 |  |  |  | 22.1 | 22.0 | 22.1 | top |  |
| 20 | Eternal Chestguard of the Elder (14328, suffix 990586) | 22.1 |  |  |  | 22.1 | 22.0 | 22.1 | top |  |
| 21 | Eternal Wraps of the Elder (14336, suffix 990586) | 22.1 |  |  |  | 22.1 | 22.0 | 22.1 | top |  |
| 42 | Ironweave Robe (22301) | 14.1 |  |  | 4.7 | 18.8 | 18.7 | 18.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (23 of 339 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bracers of the Unmade King (280208) | 23.5 |  |  |  | 23.5 | 23.0 | 23.5 | top | yes |
| 2 | Moonwake Bands (278210) | 12.1 |  |  |  | 12.1 | 22.6 | 12.1 | top |  |
| 3 | Sorcerer's Bindings (226929) | 17.2 |  |  | 4.3 | 21.5 | 21.2 | 21.5 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19595) | 20.1 |  |  |  | 20.1 | 19.7 | 20.1 | top, current |  |
| 5 | Black Court Bindings (279047) | 7.2 |  |  |  | 7.2 | 17.6 | 7.2 | top |  |
| 6 | Dryad's Wrist Bindings (19596) | 17.4 |  |  |  | 17.4 | 17.0 | 17.4 | top |  |
| 7 | Magister's Bindings (16683) | 12.6 |  |  | 4.0 | 16.6 | 16.6 | 16.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Ironweave Bracers (22313) | 4.8 |  |  | 4.7 | 9.4 | 14.8 | 9.4 | top, guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Sublime Wristguards (18497) | 14.8 |  |  |  | 14.8 | 14.6 | 14.8 | top, guide |  |
| 10 | Necropile Cuffs (14629) | 11.2 |  |  | 3.5 | 14.7 | 14.7 | 14.7 | top |  |
| 11 | Dreadmist Bracers (16703) | 10.8 |  |  | 3.7 | 14.5 | 14.5 | 14.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Devout Bracers (16697) | 9.6 |  |  | 4.0 | 13.6 | 13.6 | 13.6 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Manacle Cuffs (11962) | 13.3 |  |  |  | 13.3 | 13.2 | 13.3 | top, guide |  |
| 14 | Specterskin Bracers (278434) | 12.9 |  |  |  | 12.9 | 12.8 | 12.9 | top |  |
| 15 | Runecloth Cuffs (254123) | 12.8 |  |  |  | 12.8 | 12.6 | 12.8 | top, guide |  |
| 16 | Funeral Cuffs (12626) | 12.0 |  |  |  | 12.0 | 12.0 | 12.0 | top |  |
| 17 | Shackles of Lost Sisters (278505) | 11.8 |  |  |  | 11.8 | 11.5 | 11.8 | top |  |
| 18 | High Councillor's Bracers of the Elder (10136, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 19 | Master's Bracers of the Elder (10248, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 20 | Eternal Bindings of the Elder (14330, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 21 | Rootsilk Cuffs (279511) | 11.5 |  |  |  | 11.5 | 11.4 | 11.5 | top |  |
| 22 | Aristocratic Cuffs (12546) | 11.4 |  |  |  | 11.4 | 11.4 | 11.4 | top |  |
| 23 | Nethershine Cuffs (254069) | 10.6 |  |  |  | 10.6 | 10.5 | 10.6 | guide |  |

## hands (25 of 383 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Gloves (280451) | 21.6 |  |  | 8.0 | 29.6 | 41.3 | 29.6 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Manaflare Gloves (273905) | 18.7 |  |  | 8.0 | 26.7 | 36.2 | 26.7 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Gloves of Distant Self (278971) | 35.7 |  |  |  | 35.7 | 35.1 | 35.7 | top |  |
| 4 | Sorcerer's Gauntlets (226930) | 17.9 |  |  | 4.3 | 22.1 | 32.7 | 22.1 | top, guide |  |
| 5 | Grips of Tortured Worlds (278923) | 27.6 |  |  |  | 27.6 | 27.3 | 27.6 | top |  |
| 6 | Dreadmist Wraps (16705) | 8.6 |  |  | 3.7 | 12.4 | 23.2 | 12.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Mirewoven Mitts (278413) | 9.9 |  |  |  | 9.9 | 23.0 | 9.9 | top |  |
| 8 | Last Seer's Handwraps (278508) | 21.7 |  |  |  | 21.7 | 21.6 | 21.7 | top |  |
| 9 | Gloves of Flourishing Grace (278407) | 21.6 |  |  |  | 21.6 | 21.4 | 21.6 | top |  |
| 10 | Hands of Power (13253) | 21.5 |  |  |  | 21.5 | 21.1 | 21.5 | top, guide |  |
| 11 | Theramore Handwraps (271945) | 21.0 |  |  |  | 21.0 | 21.0 | 21.0 | top |  |
| 12 | Magister's Gloves (16684) | 16.0 |  |  | 4.0 | 19.9 | 19.9 | 19.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Sandworm Skin Gloves (20716) | 19.7 |  |  |  | 19.7 | 19.2 | 19.7 | top |  |
| 14 | Mana Shaping Handwraps (22256) | 18.1 |  |  |  | 18.1 | 17.9 | 18.1 | top |  |
| 15 | Theramore Handwraps (271946) | 18.0 |  |  |  | 18.0 | 18.0 | 18.0 | top |  |
| 16 | Compound Gloves (287018) | 6.8 |  |  |  | 6.8 | 17.4 | 6.8 | top, guide |  |
| 17 | Devout Gloves (16692) | 13.0 |  |  | 4.0 | 17.1 | 17.1 | 17.1 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Hands of the Exalted Herald (12554) | 16.8 |  |  |  | 16.8 | 16.6 | 16.8 | top |  |
| 19 | Shadowy Laced Handwraps (18730) | 16.7 |  |  |  | 16.7 | 16.1 | 16.7 | top |  |
| 20 | Brightspark Gloves (18387) | 16.6 |  |  |  | 16.6 | 16.6 | 16.6 | top |  |
| 21 | Ironweave Gloves (22304) | 11.7 |  |  | 4.7 | 16.4 | 16.3 | 16.4 | top, unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Mooncloth Gloves (18409) | 16.3 |  |  |  | 16.3 | 16.2 | 16.3 | top |  |
| 24 | Eternal Gloves of the Elder (14333, suffix 990444) | 16.0 |  |  |  | 16.0 | 15.9 | 16.0 | top |  |
| 25 | Golden Gloves (254103) | 15.5 |  |  |  | 15.5 | 15.3 | 15.5 | guide |  |
| 28 | Runecloth Gloves (13863) | 14.9 |  |  |  | 14.9 | 14.7 | 14.9 | guide |  |

## waist (24 of 334 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 28.6 |  |  |  | 28.6 | 39.0 | 28.6 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 29.0 |  |  |  | 29.0 | 28.6 | 29.0 | top, guide |  |
| 3 | Webwoven Sash (278659) | 17.6 |  |  |  | 17.6 | 28.2 | 17.6 | top, conditional |  |
| 4 | Cincture of Possession (278428) | 27.5 |  |  |  | 27.5 | 27.0 | 27.5 | top |  |
| 5 | Magician's Cord (272393) | 26.1 |  |  |  | 26.1 | 25.8 | 26.1 | top, guide |  |
| 6 | Defiance Waistcord (278986) | 25.5 |  |  |  | 25.5 | 25.3 | 25.5 | top |  |
| 7 | Belt of Restorative Gales (278272) | 24.9 |  |  |  | 24.9 | 24.5 | 24.9 | top |  |
| 8 | Sorcerer's Belt (226934) | 20.4 |  |  | 4.3 | 24.6 | 24.3 | 24.6 | top, guide |  |
| 9 | Ban'thok Sash (11662) | 13.4 |  |  |  | 13.4 | 24.0 | 13.4 | top, guide |  |
| 10 | Magister's Belt (16685) | 18.6 |  |  | 4.0 | 22.5 | 22.4 | 22.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Clutch of Andros (13956) | 11.3 |  |  |  | 11.3 | 22.2 | 11.3 | top |  |
| 12 | Highlander's Cloth Girdle (20047) | 19.4 |  |  | 2.3 | 21.7 | 21.3 | 21.7 | top |  |
| 13 | Dreadmist Belt (16702) | 17.8 |  |  | 3.7 | 21.5 | 21.3 | 21.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Dustfeather Sash (12589) | 20.9 |  |  |  | 20.9 | 20.6 | 20.9 | top |  |
| 15 | Devout Belt (16696) | 16.5 |  |  | 4.0 | 20.5 | 20.6 | 20.5 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Stagspeaker Sash (279491) | 18.5 |  |  |  | 18.5 | 18.4 | 18.5 | top |  |
| 17 | Sash of the Broodmother (278548) | 17.6 |  |  |  | 17.6 | 17.4 | 17.6 | top |  |
| 18 | Deeproar Cord (280011) | 17.5 |  |  |  | 17.5 | 17.5 | 17.5 | top |  |
| 19 | Wisdom of the Timbermaw (19047) | 17.3 |  |  |  | 17.3 | 17.1 | 17.3 | top |  |
| 20 | Thuzadin Sash (18740) | 17.2 |  |  |  | 17.2 | 17.0 | 17.2 | top |  |
| 21 | Stormpike Cloth Girdle (19094) | 17.1 |  |  |  | 17.1 | 16.8 | 17.1 | top, guide |  |
| 22 | Ironweave Belt (22306) | 11.7 |  |  | 4.7 | 16.4 | 16.3 | 16.4 | top, unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Golden Waistcord (254089) | 13.0 |  |  |  | 13.0 | 12.8 | 13.0 | guide |  |
| 42 | Mana-infused Cord (279267) | 12.3 |  |  |  | 12.3 | 12.1 | 12.3 | guide |  |

## legs (25 of 421 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Pants (280453) | 38.6 |  |  | 8.0 | 46.6 | 46.0 | 46.6 | top, guide: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Wildweave Pants (278389) | 29.2 |  |  |  | 29.2 | 46.0 | 29.2 | top, current |  |
| 3 | Moonscribe Trousers (278520) | 35.1 |  |  |  | 35.1 | 45.5 | 35.1 | top |  |
| 4 | Manaflare Pants (273904) | 34.5 |  |  | 8.0 | 42.5 | 41.9 | 42.5 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 5 | Dreadspun Legwraps (278934) | 26.1 |  |  |  | 26.1 | 41.7 | 26.1 | top |  |
| 6 | Sorcerer's Leggings (226933) | 23.9 |  |  | 4.3 | 28.1 | 38.6 | 28.1 | top, guide |  |
| 7 | Magister's Leggings (16687) | 18.2 |  |  | 4.0 | 22.2 | 31.8 | 22.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Sentinel's Silk Leggings (22752) | 31.0 |  |  |  | 31.0 | 30.6 | 31.0 | top, guide |  |
| 9 | The Postmaster's Trousers (13389) | 23.5 |  |  | 4.8 | 28.2 | 28.1 | 28.2 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | Lucid Slumber Leggings (278448) | 28.2 |  |  |  | 28.2 | 27.9 | 28.2 | top |  |
| 11 | Legwraps of Gathering Flame (278970) | 26.5 |  |  |  | 26.5 | 26.2 | 26.5 | top |  |
| 12 | Skyshroud Leggings (13170) | 25.8 |  |  |  | 25.8 | 25.2 | 25.8 | top, guide |  |
| 13 | Spiritshroud Leggings (12965) | 25.1 |  |  |  | 25.1 | 24.8 | 25.1 | top, guide |  |
| 14 | Dreadmist Leggings (16699) | 20.7 |  |  | 3.7 | 24.4 | 24.3 | 24.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Ironweave Pants (22303) | 8.9 |  |  | 4.7 | 13.6 | 24.4 | 13.6 | top, unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Devout Skirt (16694) | 19.3 |  |  | 4.0 | 23.3 | 23.3 | 23.3 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Sacred Cloth Leggings (18745) | 22.8 |  |  |  | 22.8 | 22.6 | 22.8 | top |  |
| 18 | Necropile Leggings (14632) | 18.5 |  |  | 3.5 | 22.0 | 22.0 | 22.0 | top |  |
| 19 | Leggings of Overwhelming Power (279495) | 10.7 |  |  |  | 10.7 | 21.6 | 10.7 | top |  |
| 20 | Padre's Trousers (18386) | 21.5 |  |  |  | 21.5 | 20.5 | 21.5 | top |  |
| 21 | Ghostweave Pants (14144) | 20.8 |  |  |  | 20.8 | 20.3 | 20.8 | top |  |
| 23 | Elegant Leggings of the Elder (10217, suffix 990553) | 20.7 |  |  |  | 20.7 | 20.6 | 20.7 | top |  |
| 34 | Incanter's Pantaloons (270127) | 18.0 |  |  |  | 18.0 | 17.1 | 18.0 | guide |  |
| 43 | Leggings of Curation (280025) | 15.9 |  |  |  | 15.9 | 14.5 | 15.9 | guide |  |
| 49 | Runecloth Pants (13865) | 13.4 |  |  |  | 13.4 | 13.1 | 13.4 | guide |  |

## feet (27 of 389 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 25.1 |  |  | 8.0 | 33.1 | 32.6 | 33.1 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Manaflare Boots (273907) | 22.1 |  |  | 8.0 | 30.0 | 29.6 | 30.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Sorcerer's Sandals (226931) | 25.1 |  |  | 4.3 | 29.4 | 29.1 | 29.4 | top, guide |  |
| 4 | Sayaadstep Sandals (278556) | 25.5 |  |  |  | 25.5 | 25.4 | 25.5 | top |  |
| 5 | Shriekstep Slippers (278463) | 11.3 |  |  |  | 11.3 | 25.4 | 11.3 | top |  |
| 6 | Footpads of Final Judgment (278976) | 24.3 |  |  |  | 24.3 | 24.0 | 24.3 | top, conditional |  |
| 7 | Footwraps of Serenity (278455) | 24.1 |  |  |  | 24.1 | 23.8 | 24.1 | top |  |
| 8 | Kayser's Boots of Precision (22231) | 13.2 |  |  |  | 13.2 | 24.0 | 13.2 | top, guide |  |
| 9 | Footwraps of the Fallen Watch (278254) | 22.9 |  |  |  | 22.9 | 22.6 | 22.9 | top, conditional |  |
| 10 | Ironweave Boots (22311) | 6.5 |  |  | 4.7 | 11.2 | 22.0 | 11.2 | top, guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Magister's Boots (16682) | 17.2 |  |  | 4.0 | 21.2 | 21.1 | 21.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Dragonrider Boots (18102) | 20.7 |  |  |  | 20.7 | 20.4 | 20.7 | top, guide |  |
| 13 | The Postmaster's Treads (13391) | 15.9 |  |  | 4.8 | 20.7 | 20.6 | 20.7 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 14 | Necropile Boots (14631) | 16.1 |  |  | 3.5 | 19.7 | 19.5 | 19.7 | top |  |
| 15 | Omnicast Boots (11822) | 19.5 |  |  |  | 19.5 | 19.2 | 19.5 | top, guide |  |
| 16 | Wolfrunner Shoes (13101) | 17.2 |  |  |  | 17.2 | 17.0 | 17.2 | top |  |
| 17 | Blackthorne Boots (278501) | 17.2 |  |  |  | 17.2 | 17.0 | 17.2 | top |  |
| 18 | Moonstep Slippers (278306) | 16.7 |  |  |  | 16.7 | 15.7 | 16.7 | top |  |
| 19 | Devout Sandals (16691) | 12.4 |  |  | 4.0 | 16.4 | 16.5 | 16.4 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Ogreseer Tower Boots (13282) | 16.4 |  |  |  | 16.4 | 16.3 | 16.4 | top |  |
| 21 | Mooncloth Boots (15802) | 16.3 |  |  |  | 16.3 | 16.3 | 16.3 | top |  |
| 22 | Master's Boots of the Elder (10247, suffix 990444) | 16.0 |  |  |  | 16.0 | 15.9 | 16.0 | top |  |
| 23 | Dreadmist Sandals (16704) | 12.1 |  |  | 3.7 | 15.8 | 15.7 | 15.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Highlander's Cloth Boots (20054) | 12.2 |  |  | 2.3 | 14.5 | 14.3 | 14.5 | set partner |  |
| 34 | Golden Sandals (254115) | 13.4 |  |  |  | 13.4 | 13.2 | 13.4 | guide |  |
| 35 | Ghostweave Boots (254129) | 13.0 |  |  |  | 13.0 | 12.7 | 13.0 | guide |  |
| 66 | Stormcloth Boots (10039) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | unvalued: set not in the sim |  |

## finger (31 of 633 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 20.5 |  |  |  | 20.5 | 33.0 | 20.5 | top, current | yes |
| 2 | Channeler's Ring (272406) | 13.9 |  |  |  | 13.9 | 24.6 | 13.9 | top, current | yes |
| 3 | Band of the Bound Wyrm (278395) | 9.3 |  |  |  | 9.3 | 23.0 | 9.3 | top, conditional |  |
| 4 | Songstone of Ironforge (12543) | 18.8 |  |  |  | 18.8 | 18.4 | 18.8 | top, guide |  |
| 5 | Rune Band of Wizardry (22339) | 8.1 |  |  |  | 8.1 | 18.6 | 8.1 | top, guide |  |
| 6 | Warden's Signet of Brilliance (275982) | 18.3 |  |  |  | 18.3 | 17.8 | 18.3 | top, guide |  |
| 7 | Dragonslayer's Signet (18403) | 18.0 |  |  |  | 18.0 | 17.8 | 18.0 | top |  |
| 8 | Astraea's Promise (278498) | 17.9 |  |  |  | 17.9 | 17.7 | 17.9 | top |  |
| 9 | Don Julio's Band (19325) | 7.1 |  |  |  | 7.1 | 17.7 | 7.1 | top |  |
| 10 | Ring of Violet Diamonds (278921) | 17.7 |  |  |  | 17.7 | 17.4 | 17.7 | top |  |
| 11 | Ring of Demonic Guile (18314) | 7.2 |  |  |  | 7.2 | 17.5 | 7.2 | top, guide |  |
| 12 | Jereman's Bauble (275738) | 17.5 |  |  |  | 17.5 | 17.3 | 17.5 | top, guide |  |
| 13 | The Postmaster's Seal (13392) | 12.7 |  |  | 4.8 | 17.4 | 17.2 | 17.4 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 14 | Band of the Damned (276073) | 17.3 |  |  |  | 17.3 | 17.0 | 17.3 | top, guide |  |
| 15 | Band of Fallen Ambition (280212) | 0.0 |  |  |  | 0.0 | 17.2 | 0.0 | top |  |
| 16 | Maiden's Circle (13001) | 16.7 |  |  |  | 16.7 | 16.4 | 16.7 | top, guide |  |
| 17 | Watcher's Signet of Brilliance (275977) | 16.4 |  |  |  | 16.4 | 16.0 | 16.4 | top |  |
| 18 | Gloomrunner's Ring (278426) | 0.0 |  |  |  | 0.0 | 16.2 | 0.0 | top |  |
| 19 | Don Rodrigo's Band (21563) | 15.8 |  |  |  | 15.8 | 15.4 | 15.8 | top |  |
| 20 | Ring of Last Light (278311) | 7.1 |  |  |  | 7.1 | 15.6 | 7.1 | top |  |
| 21 | Votive Ring (278519) | 15.4 |  |  |  | 15.4 | 15.2 | 15.4 | top |  |
| 22 | Seal of Rivendare (13345) | 15.1 |  |  |  | 15.1 | 15.0 | 15.1 | top, guide |  |
| 23 | Paradox Band (279499) | 14.9 |  |  |  | 14.9 | 14.5 | 14.9 | top |  |
| 25 | Ring of Feral Hunger (279512) | 14.0 |  |  |  | 14.0 | 13.8 | 14.0 | top |  |
| 27 | Don Mauricio's Band of Domination (22433) | 13.9 |  |  |  | 13.9 | 13.6 | 13.9 | top, guide |  |
| 28 | Nighthunt Signet (278547) | 13.4 |  |  |  | 13.4 | 13.2 | 13.4 | top |  |
| 29 | Darkened Apotheosis Signet (280213) | 13.4 |  |  |  | 13.4 | 13.2 | 13.4 | top |  |
| 30 | Blood of the Martyr (17045) | 13.4 |  |  |  | 13.4 | 13.2 | 13.4 | guide |  |
| 36 | Loop of Lingering Echoes (278433) | 12.5 |  |  |  | 12.5 | 12.4 | 12.5 | conditional |  |
| 49 | Tarnished Elven Ring (18500) | 0.0 |  |  |  | 0.0 | 10.8 | 0.0 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (73 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 0.0 | 8.5 |  |  | 8.5 | 21.5 | 8.5 | top, conditional |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 21.2 |  |  | 21.2 | 21.2 | 21.2 | top, current | yes |
| 3 | Cannonball Runner (13382) | 0.0 | 12.7 |  |  | 12.7 | 18.1 | 12.7 | top, conditional |  |
| 4 | Blackhand's Breadth (13965) | 7.1 | 9.5 |  |  | 16.6 | 16.5 | 16.6 | top, conditional |  |
| 5 | Weakness Analyzer (272438) | 11.2 | 1.3 |  |  | 12.4 | 12.1 | 12.4 | top, current | yes |
| 6 | Left Tusk of Umbrinoth (278990) | 0.0 |  |  |  | 0.0 | 11.8 | 0.0 | top, conditional |  |
| 7 | Smolderweb's Eye (13213) | 0.0 |  |  |  | 0.0 | 10.8 | 0.0 | top, guide |  |
| 8 | Draconic Infused Emblem (22268) | 0.0 | 9.9 |  |  | 9.9 | 9.9 | 9.9 | top, guide |  |
| 9 | Royal Seal of Eldre'Thalas (18468) | 9.7 |  |  |  | 9.7 | 9.0 | 9.7 | top, guide |  |
| 10 | Briarwood Reed (12930) | 9.3 |  |  |  | 9.3 | 9.0 | 9.3 | top, guide |  |
| 11 | Infernal Lasso (219345) | 5.0 | 4.2 |  |  | 9.2 | 9.0 | 9.2 | top, guide |  |
| 12 | Cleansed Vilebranch Icon (270276) | 8.5 |  |  |  | 8.5 | 8.3 | 8.5 | top, guide |  |
| 13 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 8.4 |  |  | 8.4 | 8.4 | 8.4 | top |  |
| 14 | Barov Peasant Caller (14023) | 0.0 | 8.1 |  |  | 8.1 | 8.1 | 8.1 | top |  |
| 15 | Cleansed Vilebranch Medallion (270275) | 0.0 |  |  |  | 0.0 | 7.5 | 0.0 | top, guide |  |
| 16 | Zarla's Snack Pouch (276744) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | top, guide |  |
| 17 | Everlook Delivery Bot (274760) | 0.0 | 6.4 |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 18 | Eye of the Beast (13968) | 7.1 | -0.9 |  |  | 6.2 | 6.1 | 6.2 | top, guide |  |
| 19 | Burst of Knowledge (11832) | 2.5 | 2.8 |  |  | 5.3 | 4.3 | 5.3 | top |  |
| 20 | Serenity Field (272439) | 4.3 | 0.7 |  |  | 5.0 | 4.9 | 5.0 | top |  |
| 21 | Second Wind (11819) | 3.1 | 1.3 |  |  | 4.4 | 4.3 | 4.4 | top, conditional |  |
| 22 | Everlook Pathcarver (274759) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 23 | Uther's Strength (11302) | 3.7 |  |  |  | 3.7 | 3.6 | 3.7 | top |  |
| 25 | Smokey's Lighter (13171) | 0.0 | 2.9 |  |  | 2.9 | 2.9 | 2.9 | conditional |  |
| 26 | Ankh of Life (1713) | 2.8 |  |  |  | 2.8 | 2.8 | 2.8 | unvalued: unmodelled use |  |
| 29 | Thunderbrew's Boot Flask (744) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | unvalued: unmodelled use |  |
| 31 | Bolt's Charged Eyeball (280032) | 0.0 | 1.9 |  |  | 1.9 | 1.9 | 1.9 | conditional |  |
| 34 | Golden Banana (270226) | 0.0 | 0.6 |  |  | 0.6 | 0.6 | 0.6 | conditional |  |
| 36 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 41 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 48 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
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
| 69 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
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
| 88 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 90 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 96 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 97 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 101 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 110 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 112 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 115 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 121 | Flamebreak Talisman (280071) | 0.0 | -0.8 |  |  | -0.8 | -0.8 | -0.8 | conditional |  |

## mainhand (43 of 631 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 86.4 | 4.4 |  |  | 90.8 | 88.6 | 90.8 | top, top two-hand, conditional |  |
| 2 | Ironbark Staff (20069) | 77.8 |  |  |  | 77.8 | 75.8 | 77.8 | top, top two-hand |  |
| 3 | Headmaster's Charge (13937) | 60.6 | 9.7 |  |  | 70.3 | 68.4 | 70.3 | top, top two-hand, guide |  |
| 4 | Staff of Sorrow (280082) | 54.8 |  |  |  | 54.8 | 69.7 | 54.8 | top, top two-hand, guide |  |
| 5 | Dream's Divide (279513) | 60.1 |  |  |  | 60.1 | 69.0 | 60.1 | top, top one-hand, current | yes |
| 6 | Nanaya's Control Spire (280023) | 68.6 |  |  |  | 68.6 | 66.0 | 68.6 | top, top two-hand, guide |  |
| 7 | Eventide Blade (278221) | 68.0 |  |  |  | 68.0 | 65.8 | 68.0 | top, top one-hand, conditional |  |
| 8 | Parallax (278671) | 67.7 |  |  |  | 67.7 | 67.0 | 67.7 | top, top two-hand |  |
| 9 | Gallowsbough (278664) | 67.6 |  |  |  | 67.6 | 66.3 | 67.6 | top, top two-hand |  |
| 10 | Lord Valthalak's Staff of Command (22335) | 57.2 |  |  |  | 57.2 | 66.6 | 57.2 | top, top two-hand, guide |  |
| 11 | Rod of the Ogre Magi (18534) | 66.3 |  |  |  | 66.3 | 64.8 | 66.3 | top, top two-hand, guide |  |
| 12 | Astralthorn Dagger (278454) | 66.1 |  |  |  | 66.1 | 63.9 | 66.1 | top, top one-hand |  |
| 13 | Stoneflower Staff (18353) | 64.8 |  |  |  | 64.8 | 63.4 | 64.8 | top, top two-hand, guide |  |
| 14 | Sageclaw (20070) | 61.8 |  |  |  | 61.8 | 59.8 | 61.8 | top, top one-hand, guide |  |
| 15 | Crackling Staff (19102) | 60.8 |  |  |  | 60.8 | 59.4 | 60.8 | top, top two-hand |  |
| 16 | Trindlehaven Staff (13161) | 60.2 |  |  |  | 60.2 | 58.1 | 60.2 | top, top two-hand |  |
| 17 | Wit's Edge (276632) | 57.0 |  |  |  | 57.0 | 55.2 | 57.0 | top, top one-hand, guide |  |
| 18 | Witchblade (13964) | 56.4 |  |  |  | 56.4 | 54.7 | 56.4 | top, top one-hand, guide |  |
| 19 | Dancing Sliver (15854) | 56.2 |  |  |  | 56.2 | 54.9 | 56.2 | top |  |
| 20 | Wisepaw Totem (274420) | 54.6 |  |  |  | 54.6 | 53.4 | 54.6 | top |  |
| 21 | Clever Expeditionary's Spellblade (271928) | 52.4 |  |  |  | 52.4 | 51.0 | 52.4 | top one-hand, guide |  |
| 26 | Spire of the Stoneshaper (12532) | 49.8 |  |  |  | 49.8 | 48.6 | 49.8 | unvalued: unmodelled use |  |
| 29 | Blade of Eternal Darkness (17780) | 38.5 | 9.2 |  |  | 47.7 | 46.4 | 47.7 | top one-hand |  |
| 30 | Grove Subjugator's Blade (287034) | 47.0 |  |  |  | 47.0 | 45.4 | 47.0 | top one-hand, guide |  |
| 32 | Arbiter's Blade (11784) | 40.2 |  |  |  | 40.2 | 46.5 | 40.2 | top one-hand, guide |  |
| 34 | Mind Carver (18396) | 44.7 |  |  |  | 44.7 | 43.2 | 44.7 | guide |  |
| 35 | Blade of Necromancy (22332) | 44.7 |  |  |  | 44.7 | 43.2 | 44.7 | top one-hand |  |
| 81 | Secare'alas, Edge of Shattering Skies (278461) | 0.0 |  |  |  | 0.0 | 14.0 | 0.0 | conditional |  |
| 83 | Yjn'raathma, Sword of the Still Wind (278224) | 0.0 |  |  |  | 0.0 | 11.8 | 0.0 | conditional |  |
| 86 | Ironwood Blade (279259) | 0.0 |  |  |  | 0.0 | 10.8 | 0.0 | guide |  |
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

## offhand (24 of 570 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 23.0 | 31.7 |  |  | 54.7 | 54.3 | 54.7 | top, current | yes |
| 2 | Book of the Dead (13353) | 11.3 | 31.7 |  |  | 42.9 | 43.0 | 42.9 | top |  |
| 3 | Scepter of Interminable Focus (22329) | 13.7 |  |  |  | 13.7 | 19.1 | 13.7 | top |  |
| 4 | Obsidian Bauble (18316) | 18.2 |  |  |  | 18.2 | 17.9 | 18.2 | top, guide |  |
| 5 | Therazane's Touch (19315) | 18.0 |  |  |  | 18.0 | 17.4 | 18.0 | top, guide |  |
| 6 | Tome of the Lost (22253) | 15.3 |  |  |  | 15.3 | 15.0 | 15.3 | top, guide |  |
| 7 | Despair's End (278405) | 14.6 |  |  |  | 14.6 | 14.4 | 14.6 | top |  |
| 8 | Cloud Stone (17737) | 4.8 |  |  |  | 4.8 | 13.4 | 4.8 | top |  |
| 9 | Tome of Arcane Domination (19308) | 13.4 |  |  |  | 13.4 | 12.7 | 13.4 | top, guide |  |
| 10 | Glowing Black Orb (20694) | 13.4 |  |  |  | 13.4 | 13.2 | 13.4 | top |  |
| 11 | Penelope's Rose (15805) | 13.2 |  |  |  | 13.2 | 13.2 | 13.2 | top, guide |  |
| 12 | Spirit of Aquementas (11904) | 13.0 |  |  |  | 13.0 | 12.6 | 13.0 | top, guide |  |
| 13 | Spellbound Tome (18695) | 13.0 |  |  |  | 13.0 | 13.0 | 13.0 | top |  |
| 14 | High Councillor's Scepter of the Elder (15941, suffix 990397) | 12.5 |  |  |  | 12.5 | 12.5 | 12.5 | top |  |
| 15 | Master's Rod of the Elder (15942, suffix 990397) | 12.5 |  |  |  | 12.5 | 12.5 | 12.5 | top |  |
| 16 | Eternal Rod of the Elder (15989, suffix 990397) | 12.5 |  |  |  | 12.5 | 12.5 | 12.5 | top |  |
| 17 | Elegant Scepter of the Elder (15940, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 18 | Bonecaster's Star of the Elder (15986, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 19 | Astral Orb of the Elder (15987, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 20 | Resplendent Orb of the Elder (15988, suffix 990406) | 11.7 |  |  |  | 11.7 | 11.6 | 11.7 | top |  |
| 21 | Gryphon Rider's Crop (270112) | 11.6 |  |  |  | 11.6 | 11.4 | 11.6 | top |  |
| 47 | Lapidis Tankard of Tidesippe (4696) | 6.7 |  |  |  | 6.7 | 6.8 | 6.7 | unvalued: unmodelled use |  |
| 56 | Testament of Hope (13315) | 4.9 |  |  |  | 4.9 | 4.8 | 4.9 | unvalued: unmodelled use |  |
| 71 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 12.9 |  |  |  | 12.9 | 12.6 | 12.9 | top, current |  |
| 2 | Bonecreeper Stylus (13938) | 9.8 |  |  |  | 9.8 | 9.6 | 9.8 | top, guide |  |
| 3 | Oblivion's Touch (18761) | 9.7 |  |  |  | 9.7 | 9.6 | 9.7 | top, guide |  |
| 4 | Sorrow's Reflection (278667) | 8.5 |  |  |  | 8.5 | 8.3 | 8.5 | top |  |
| 5 | Sparklance Wand (280031) | 7.3 |  |  |  | 7.3 | 7.2 | 7.3 | top |  |
| 6 | Lunar Wand of the Elder (15283, suffix 990229) | 7.0 |  |  |  | 7.0 | 6.9 | 7.0 | top |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 6.8 |  |  |  | 6.8 | 6.6 | 6.8 | top, guide | yes |
| 8 | Felflick's Fire Flicker (275837) | 6.7 |  |  |  | 6.7 | 6.5 | 6.7 | top, guide |  |
| 9 | Wand of Arcane Potency (18338) | 6.4 |  |  |  | 6.4 | 6.3 | 6.4 | top |  |
| 10 | Torch of Light (279246) | 6.3 |  |  |  | 6.3 | 6.2 | 6.3 | top, guide |  |
| 11 | Glowstar Rod of the Elder (15281, suffix 990194) | 6.1 |  |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 12 | Dragon Finger of the Elder (15282, suffix 990194) | 6.1 |  |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 13 | Wand of Eternal Light (22254) | 6.1 |  |  |  | 6.1 | 5.8 | 6.1 | top |  |
| 14 | Tidesong Wand (276735) | 5.9 |  |  |  | 5.9 | 5.9 | 5.9 | top |  |
| 15 | Lethtendris's Wand (18301) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top |  |
| 16 | Greater Eternal Wand (249237) | 5.6 |  |  |  | 5.6 | 5.4 | 5.6 | top |  |
| 17 | Ivory Wand of the Elder (15279, suffix 990186) | 5.5 |  |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 18 | Wizard's Hand of the Elder (15280, suffix 990186) | 5.5 |  |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 19 | Satyr's Touch (287036) | 0.0 |  |  |  | 0.0 | 5.4 | 0.0 | top |  |
| 20 | Lesser Eternal Wand (249232) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | top |  |
| 21 | Wand of Pale Light (278305) | 5.0 |  |  |  | 5.0 | 4.8 | 5.0 | top |  |


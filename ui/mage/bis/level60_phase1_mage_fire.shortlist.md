# Shortlist: mage_fire

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `7438c17409a754393206`, in 29s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.3% (above 16% spell hit).

Final set: spell hit 15.9% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 8.4838, Hit 5.1141, SpellPenetration 1.5882, SpellPower 0.7328, SpellDamage 0.7328, FirePower 0.6776
- below 16% spell hit: Hit 11.4649, Crit 7.5894, SpellPenetration 1.5157, SpellPower 0.7035, SpellDamage 0.7035, FirePower 0.6499
- above 16% spell hit: Crit 7.6347, SpellPenetration 1.6076, SpellPower 0.7406, SpellDamage 0.7406, FirePower 0.6845, MP5 0.3979

## head (29 of 418 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Crown (226935) | 38.6 |  |  | 5.3 | 43.9 | 41.7 | 41.8 | top, guide |  |
| 2 | Manaflare Crown (280455) | 36.7 |  |  | 5.3 | 41.9 | 39.8 | 40.0 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Netherwind Crown (16914) | 37.6 |  |  |  | 37.6 | 35.5 | 35.2 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 4 | Spellweaver's Turban (22267) | 32.1 |  |  |  | 32.1 | 37.0 | 26.4 | top, guide |  |
| 5 | Eye of Flame (3075) | 35.3 |  |  |  | 35.3 | 33.5 | 34.4 | top, guide |  |
| 6 | Crown of the Hollow Queen (278615) | 33.2 |  |  |  | 33.2 | 31.8 | 32.4 | top |  |
| 7 | Tempestwing Circlet (278280) | 30.1 |  |  |  | 30.1 | 28.0 | 27.3 | top |  |
| 8 | Hood of Twisted Renewal (278247) | 29.9 |  |  |  | 29.9 | 26.9 | 25.6 | top |  |
| 9 | Crimson Felt Hat (18727) | 28.2 |  |  |  | 28.2 | 26.7 | 27.1 | top, guide |  |
| 10 | Eternal Crown of Fiery Wrath (14332, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.6 | 28.1 | top |  |
| 11 | High Councillor's Circlet of Fiery Wrath (10139, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 12 | Master's Hat of Fiery Wrath (10250, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 13 | Celestial Crown of Fiery Wrath (14312, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 14 | Resplendent Circlet of Fiery Wrath (14322, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 15 | Dreadmist Mask (16698) | 22.1 |  |  | 4.4 | 26.5 | 25.1 | 24.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | The Postmaster's Band (13390) | 23.2 |  |  | 2.7 | 25.8 | 24.5 | 23.8 | top, guide |  |
| 17 | Elegant Circlet of Fiery Wrath (10219, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.0 | 25.3 | top |  |
| 18 | Bonecaster's Crown of Fiery Wrath (14307, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.0 | 25.3 | top |  |
| 19 | Cap of the Scarlet Savant (12752) | 25.0 |  |  |  | 25.0 | 22.8 | 22.1 | top |  |
| 20 | Magister's Crown (16686) | 20.1 |  |  | 4.7 | 24.8 | 23.9 | 23.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Councillor's Circlet of Fiery Wrath (10097, suffix 1899) | 24.4 |  |  |  | 24.4 | 23.4 | 24.6 | top |  |
| 22 | Mystical Headwrap of Fiery Wrath (10175, suffix 1899) | 24.4 |  |  |  | 24.4 | 23.4 | 24.6 | top |  |
| 23 | Arachnidian Circlet of Fiery Wrath (14293, suffix 1899) | 24.4 |  |  |  | 24.4 | 23.4 | 24.6 | top |  |
| 25 | Devout Crown (16693) | 18.0 |  |  | 4.6 | 22.6 | 21.4 | 20.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Cowl of Dark Ambition (280072) | 21.8 |  |  |  | 21.8 | 20.9 | 21.0 | guide |  |
| 39 | Mooncloth Circlet (14140) | 15.7 |  |  |  | 15.7 | 14.6 | 14.9 | guide |  |
| 45 | Ironweave Cowl (22302) | 14.1 |  |  |  | 14.1 | 13.4 | 13.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 63 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 384 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 25.4 |  |  |  | 25.4 | 28.3 | 21.9 | top | yes |
| 2 | Nacreous Shell Necklace (22403) | 14.9 |  |  |  | 14.9 | 20.8 | 9.4 | top, current |  |
| 3 | Onyxia Tooth Pendant (18404) | 13.6 |  |  |  | 13.6 | 19.1 | 7.6 | top |  |
| 4 | Star of Mystaria (12103) | 11.0 |  |  |  | 11.0 | 18.8 | 3.4 | top, guide |  |
| 5 | Orb of the Darkmoon (19426) | 17.9 |  |  |  | 17.9 | 16.9 | 17.5 | top, guide |  |
| 6 | Shockseed Amulet (278546) | 17.3 |  |  |  | 17.3 | 15.9 | 15.9 | top |  |
| 7 | Lady Maye's Pendant (14558) | 15.7 |  |  |  | 15.7 | 15.0 | 14.6 | top, guide |  |
| 8 | Horn of Ve'han (275736) | 6.6 |  |  |  | 6.6 | 14.9 | 0.0 | top |  |
| 9 | Beads of Ogre Mojo (22149) | 14.3 |  |  |  | 14.3 | 13.7 | 13.7 | top, guide |  |
| 10 | Jeweled Amulet of Cainwyn (1443) | 13.8 |  |  |  | 13.8 | 12.9 | 12.1 | top |  |
| 11 | Tempest Talisman (18317) | 13.7 |  |  |  | 13.7 | 12.4 | 12.1 | top |  |
| 12 | Whisperchain Amulet (278453) | 13.6 |  |  |  | 13.6 | 12.5 | 12.8 | top |  |
| 13 | Demon Worshipper's Necklace (287035) | 13.3 |  |  |  | 13.3 | 12.7 | 12.6 | top |  |
| 14 | Emberfury Talisman (12929) | 12.9 |  |  |  | 12.9 | 11.8 | 12.1 | top, guide |  |
| 15 | Archlight Talisman (15856) | 12.8 |  |  |  | 12.8 | 12.2 | 12.3 | top |  |
| 16 | Everstaring Abomination Eye (284097) | 6.4 |  |  |  | 6.4 | 12.5 | 0.9 | top |  |
| 17 | Museum Keeper's Chain (281636) | 12.1 |  |  |  | 12.1 | 11.5 | 11.5 | top |  |
| 18 | Beads of Ogre Might (22150) | 5.1 |  |  |  | 5.1 | 11.5 | 0.0 | top |  |
| 19 | Pendant of Celerity (22340) | 5.1 |  |  |  | 5.1 | 11.5 | 0.0 | top |  |
| 20 | Sentimental Locket (276740) | 5.1 |  |  |  | 5.1 | 11.5 | 0.0 | top |  |
| 22 | Illegible Dogtags (274384) | 11.1 |  |  |  | 11.1 | 10.7 | 11.0 | top |  |
| 23 | Prismatic Pendant of the Elder (12048, suffix 990397) | 10.7 |  |  |  | 10.7 | 10.0 | 9.6 | top |  |
| 24 | Elder Magus Pendant (18397) | 10.6 |  |  |  | 10.6 | 10.0 | 9.6 | top |  |
| 25 | Pebble of Kajaro (19599) | 10.4 |  |  |  | 10.4 | 9.8 | 9.5 | top |  |
| 26 | Seed of Unreason (278271) | 10.4 |  |  |  | 10.4 | 9.2 | 9.0 | top |  |
| 28 | Granite Necklace of the Elder (12036, suffix 990406) | 10.1 |  |  |  | 10.1 | 9.5 | 9.1 | top |  |
| 29 | Jungle Necklace of the Elder (12046, suffix 990406) | 10.1 |  |  |  | 10.1 | 9.5 | 9.1 | top |  |
| 31 | Animated Chain Necklace (18723) | 9.6 |  |  |  | 9.6 | 9.0 | 9.2 | top |  |
| 64 | Lei of Lilies (1315) | 3.2 |  |  |  | 3.2 | 2.7 | 2.3 | unvalued: unmodelled use |  |
| 65 | Lady Alizabeth's Pendant (13002) | 3.2 |  |  |  | 3.2 | 2.7 | 2.3 | guide |  |

## shoulder (30 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Mantle (280454) | 26.9 |  |  | 5.3 | 32.2 | 37.6 | 26.5 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Rugged Mantle of the Timbermaw (227808) | 34.3 |  |  |  | 34.3 | 32.3 | 32.7 | top |  |
| 3 | Dreamless Sky Epaulets (278441) | 27.0 |  |  |  | 27.0 | 32.4 | 20.9 | top |  |
| 4 | Manaflare Mantle (273906) | 25.3 |  |  |  | 25.3 | 30.1 | 20.1 | top |  |
| 5 | Mantle of the Timbermaw (19050) | 26.1 |  |  |  | 26.1 | 24.5 | 24.6 | top, guide |  |
| 6 | Sorcerer's Mantle (226936) | 20.0 |  |  | 5.3 | 25.3 | 23.9 | 23.5 | top, guide |  |
| 7 | Shroud of the Nathrezim (18720) | 21.8 |  |  |  | 21.8 | 20.0 | 19.5 | top, guide |  |
| 8 | Burial Shawl (18681) | 21.1 |  |  |  | 21.1 | 20.2 | 20.2 | top, guide |  |
| 9 | Highlander's Epaulets (20061) | 17.8 |  |  | 2.9 | 20.7 | 19.6 | 19.2 | top |  |
| 10 | Master's Mantle of Fiery Wrath (10253, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.5 | 20.5 | top |  |
| 11 | Eternal Spaulders of Fiery Wrath (14335, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.5 | 20.5 | top |  |
| 12 | Spritewing Mantle (278263) | 20.0 |  |  |  | 20.0 | 18.5 | 18.3 | top |  |
| 13 | High Councillor's Mantle of Fiery Wrath (10142, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 14 | Elegant Mantle of Fiery Wrath (10210, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 15 | Resplendent Epaulets of Fiery Wrath (14325, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 16 | Argent Shoulders (19059) | 19.8 |  |  |  | 19.8 | 18.8 | 19.6 | top, guide |  |
| 17 | Soulstealer Mantle (13374) | 13.9 |  |  |  | 13.9 | 19.8 | 7.5 | top, guide |  |
| 18 | Sunderseer Mantle (13185) | 19.8 |  |  |  | 19.8 | 18.6 | 18.2 | top, guide |  |
| 19 | Theramore Shoulderpads (271953) | 19.6 |  |  |  | 19.6 | 18.7 | 18.0 | top |  |
| 20 | Magister's Mantle (16689) | 14.7 |  |  | 4.7 | 19.4 | 18.7 | 18.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Celestial Pauldrons of Fiery Wrath (14316, suffix 1893) | 18.3 |  |  |  | 18.3 | 17.5 | 18.5 | top |  |
| 22 | Dreadmist Mantle (16701) | 14.1 |  |  | 4.4 | 18.5 | 17.8 | 17.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Thuzadin Mantle (22412) | 18.2 |  |  |  | 18.2 | 17.4 | 17.2 | guide |  |
| 24 | Devout Mantle (16695) | 13.3 |  |  | 4.6 | 17.9 | 17.0 | 16.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Necropile Mantle (14633) | 12.9 |  |  | 4.6 | 17.5 | 16.7 | 16.4 | set partner |  |
| 30 | Rotgrip Mantle (17732) | 16.7 |  |  |  | 16.7 | 16.0 | 15.7 | guide |  |
| 35 | Runecloth Shoulders (13867) | 14.8 |  |  |  | 14.8 | 14.1 | 14.0 | guide |  |
| 36 | Diabolic Mantle (18757) | 14.3 |  |  |  | 14.3 | 13.3 | 13.6 | guide |  |
| 43 | Ironweave Mantle (22305) | 11.0 |  |  |  | 11.0 | 10.5 | 10.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 56 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (27 of 993 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 22.8 |  |  |  | 22.8 | 29.1 | 16.7 | top, current |  |
| 2 | Arcanoweave Cloak (272411) | 20.0 |  |  |  | 20.0 | 25.8 | 14.6 | top, guide |  |
| 3 | Decayer's Drape (278270) | 16.2 |  |  |  | 16.2 | 22.1 | 11.3 | top |  |
| 4 | Sapphiron Drape (17078) | 20.4 |  |  |  | 20.4 | 19.2 | 19.4 | top |  |
| 5 | Eskhandar's Pelt (18204) | 13.6 |  |  |  | 13.6 | 19.1 | 7.6 | top |  |
| 6 | Archivist Cape of Fiery Wrath (13386, suffix 1889) | 16.5 |  |  |  | 16.5 | 15.4 | 16.0 | top |  |
| 7 | Shroud of Vitality (278317) | 14.6 |  |  |  | 14.6 | 13.6 | 13.4 | top |  |
| 8 | High Councillor's Cloak of Fiery Wrath (10138, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 9 | Master's Cloak of Fiery Wrath (10249, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 10 | Adventurer's Cape of Fiery Wrath (10258, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 11 | Masterwork Cape of Fiery Wrath (10267, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 12 | Mageflame Cloak (13007) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top, guide |  |
| 13 | Eternal Cloak of Fiery Wrath (14331, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 14 | Supreme Cape of Fiery Wrath (15437, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 15 | Shroud of the Exile (15421) | 14.3 |  |  |  | 14.3 | 13.5 | 13.3 | top, guide |  |
| 16 | Hide of the Wild (18510) | 14.3 |  |  |  | 14.3 | 13.7 | 13.8 | top |  |
| 17 | Amplifying Cloak (18350) | 14.0 |  |  |  | 14.0 | 13.1 | 13.2 | top, guide |  |
| 18 | Spritecaster Cape (11623) | 14.0 |  |  |  | 14.0 | 13.2 | 13.3 | top, guide |  |
| 19 | Mighty Cloak of Fiery Wrath (10148, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 20 | Mercurial Cloak of Fiery Wrath (10159, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 21 | Elegant Cloak of Fiery Wrath (10212, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 22 | Nightshade Cloak of Fiery Wrath (10224, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 23 | Resplendent Cloak of Fiery Wrath (14321, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 24 | Magnificent Cloak of Fiery Wrath (15671, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 25 | Triumphant Cloak of Fiery Wrath (15681, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 43 | Sunborne Cape (12113) | 11.6 |  |  |  | 11.6 | 10.7 | 10.9 | guide |  |
| 137 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (30 of 900 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Robes (280450) | 34.8 |  |  | 5.3 | 40.0 | 45.2 | 32.8 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Robe of the Archmage (14152) | 42.6 | 1.1 |  |  | 43.7 | 41.4 | 42.4 | top, current | yes |
| 3 | Sorcerer's Robes (226932) | 32.1 |  |  | 5.3 | 37.3 | 35.6 | 35.3 | top |  |
| 4 | Robes of Dark Summons (280057) | 24.6 |  |  |  | 24.6 | 35.4 | 15.6 | top, guide |  |
| 5 | Alanna's Embrace (13314) | 32.8 |  |  |  | 32.8 | 31.4 | 31.9 | top, guide |  |
| 6 | Vest of Unshackled Beasts (278541) | 31.1 |  |  |  | 31.1 | 29.7 | 29.9 | top |  |
| 7 | Robe of Withered Boughs (278236) | 28.8 |  |  |  | 28.8 | 27.6 | 28.0 | top |  |
| 8 | Master's Vest of Fiery Wrath (10246, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.6 | 28.1 | top |  |
| 9 | Master's Robe of Fiery Wrath (10254, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.6 | 28.1 | top |  |
| 10 | Eternal Chestguard of Fiery Wrath (14328, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.6 | 28.1 | top |  |
| 11 | Eternal Wraps of Fiery Wrath (14336, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.6 | 28.1 | top |  |
| 12 | High Councillor's Tunic of Fiery Wrath (10135, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 13 | High Councillor's Robe of Fiery Wrath (10143, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 14 | Resplendent Tunic of Fiery Wrath (14318, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 15 | Resplendent Robes of Fiery Wrath (14326, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 16 | Robes of Fiery Devastation (279266) | 27.2 |  |  |  | 27.2 | 26.0 | 25.9 | top, guide |  |
| 17 | Elegant Robes of Fiery Wrath (10215, suffix 1901) | 26.4 |  |  |  | 26.4 | 25.3 | 26.7 | top |  |
| 18 | Elegant Tunic of Fiery Wrath (10218, suffix 1901) | 26.4 |  |  |  | 26.4 | 25.3 | 26.7 | top |  |
| 19 | Celestial Tunic of Fiery Wrath (14308, suffix 1901) | 26.4 |  |  |  | 26.4 | 25.3 | 26.7 | top |  |
| 20 | Celestial Silk Robes of Fiery Wrath (14317, suffix 1901) | 26.4 |  |  |  | 26.4 | 25.3 | 26.7 | top |  |
| 21 | Magister's Robes (16688) | 21.7 |  |  | 4.7 | 26.5 | 25.3 | 24.3 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Robe of Everlasting Night (18385) | 26.1 |  |  |  | 26.1 | 24.8 | 25.2 | guide |  |
| 23 | The Postmaster's Tunic (13388) | 23.4 |  |  | 2.7 | 26.0 | 24.7 | 24.3 | set partner |  |
| 26 | Bonecaster's Shroud of Fiery Wrath (14303, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.0 | 25.3 | top |  |
| 33 | Robes of the Royal Crown (11924) | 23.3 |  |  |  | 23.3 | 22.0 | 22.1 | guide |  |
| 38 | Necropile Robe (14626) | 18.4 |  |  | 4.6 | 23.0 | 21.8 | 21.6 | set partner |  |
| 39 | Devout Robe (16690) | 18.0 |  |  | 4.6 | 22.6 | 21.4 | 20.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Dreadmist Robe (16700) | 15.3 |  |  | 4.4 | 19.7 | 18.7 | 17.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Ironweave Robe (22301) | 10.8 |  |  |  | 10.8 | 10.3 | 9.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 99 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 338 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Court Bindings (279047) | 27.5 |  |  |  | 27.5 | 32.9 | 22.6 | top, current |  |
| 2 | Dryad's Wrist Bindings (19595) | 20.8 |  |  |  | 20.8 | 19.8 | 20.1 | top, guide |  |
| 3 | Sorcerer's Bindings (226929) | 15.5 |  |  | 5.3 | 20.8 | 20.1 | 20.3 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19596) | 18.4 |  |  |  | 18.4 | 17.4 | 17.8 | top |  |
| 5 | Moonwake Bands (278210) | 17.6 |  |  |  | 17.6 | 16.5 | 16.3 | top |  |
| 6 | Magister's Bindings (16683) | 9.7 |  |  | 4.7 | 14.4 | 13.8 | 13.3 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | High Councillor's Bracers of Fiery Wrath (10136, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 8 | Elegant Bracers of Fiery Wrath (10213, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 9 | Master's Bracers of Fiery Wrath (10248, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top, guide |  |
| 10 | Flameweave Cuffs of Fiery Wrath (11766, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 11 | Tearfall Bracers of Fiery Wrath (13409, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 12 | Eternal Bindings of Fiery Wrath (14330, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 13 | Necropile Cuffs (14629) | 9.7 |  |  | 4.6 | 14.2 | 13.7 | 13.4 | top |  |
| 14 | Sublime Wristguards (18497) | 14.1 |  |  |  | 14.1 | 13.3 | 13.2 | top, guide |  |
| 15 | Celestial Bindings of Fiery Wrath (14311, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 16 | Resplendent Bracelets of Fiery Wrath (14320, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 17 | Dreadmist Bracers (16703) | 9.2 |  |  | 4.4 | 13.5 | 13.0 | 12.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Shackles of Lost Sisters (278505) | 13.1 |  |  |  | 13.1 | 12.2 | 12.4 | top |  |
| 19 | Councillor's Cuffs of Fiery Wrath (10096, suffix 1887) | 12.9 |  |  |  | 12.9 | 12.3 | 13.0 | top |  |
| 20 | Mystical Bracers of Fiery Wrath (10173, suffix 1887) | 12.9 |  |  |  | 12.9 | 12.3 | 13.0 | top |  |
| 21 | Bonecaster's Bindings of Fiery Wrath (14301, suffix 1887) | 12.9 |  |  |  | 12.9 | 12.3 | 13.0 | top |  |
| 22 | Devout Bracers (16697) | 8.3 |  |  | 4.6 | 12.9 | 12.3 | 11.8 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Netherflame Cuffs (254065) | 12.7 |  |  |  | 12.7 | 12.0 | 12.0 | guide |  |
| 24 | Runecloth Cuffs (254123) | 12.1 |  |  |  | 12.1 | 11.5 | 11.5 | guide |  |
| 27 | Manacle Cuffs (11962) | 11.1 |  |  |  | 11.1 | 10.6 | 10.3 | guide |  |
| 35 | Ironweave Bracers (22313) | 5.8 |  |  |  | 5.8 | 8.8 | 2.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 38 | Shallow Bindings (275390) | 8.1 |  |  |  | 8.1 | 7.7 | 8.1 | guide |  |

## hands (26 of 381 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Gloves (280451) | 24.2 |  |  | 5.3 | 29.4 | 34.6 | 22.7 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Gauntlets (226930) | 21.5 |  |  | 5.3 | 26.7 | 32.1 | 20.3 | top, guide |  |
| 3 | Manaflare Gloves (273905) | 21.9 |  |  |  | 21.9 | 26.6 | 15.9 | top |  |
| 4 | Inferno Gloves (18408) | 26.0 |  |  |  | 26.0 | 24.9 | 25.6 | top, guide |  |
| 5 | Hands of Power (13253) | 22.2 |  |  |  | 22.2 | 21.0 | 21.3 | top, guide |  |
| 6 | Dreadmist Wraps (16705) | 11.7 |  |  | 4.4 | 16.1 | 21.8 | 9.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Sandworm Skin Gloves (20716) | 21.8 |  |  |  | 21.8 | 20.9 | 21.7 | top |  |
| 8 | High Councillor's Gloves of Fiery Wrath (10140, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.5 | 20.5 | top |  |
| 9 | Master's Gloves of Fiery Wrath (10251, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.5 | 20.5 | top |  |
| 10 | Eternal Gloves of Fiery Wrath (14333, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.5 | 20.5 | top |  |
| 11 | Gloves of Flourishing Grace (278407) | 20.3 |  |  |  | 20.3 | 18.9 | 18.7 | top |  |
| 12 | Elegant Gloves of Fiery Wrath (10214, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 13 | Atal'ai Gloves of Fiery Wrath (10787, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 14 | Celestial Handwraps of Fiery Wrath (14314, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 15 | Resplendent Gauntlets of Fiery Wrath (14323, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 16 | Compound Gloves (287018) | 13.2 |  |  |  | 13.2 | 19.2 | 8.1 | top, guide |  |
| 17 | Last Seer's Handwraps (278508) | 18.6 |  |  |  | 18.6 | 17.5 | 16.8 | top |  |
| 18 | Fiery Gloves (254099) | 18.6 |  |  |  | 18.6 | 17.6 | 17.6 | top |  |
| 19 | Magister's Gloves (16684) | 13.8 |  |  | 4.7 | 18.5 | 17.5 | 16.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Councillor's Gloves of Fiery Wrath (10099, suffix 1892) | 17.6 |  |  |  | 17.6 | 16.9 | 17.8 | top |  |
| 21 | Bonecaster's Gloves of Fiery Wrath (14302, suffix 1892) | 17.6 |  |  |  | 17.6 | 16.9 | 17.8 | top |  |
| 22 | Mana Shaping Handwraps (22256) | 17.6 |  |  |  | 17.6 | 16.7 | 16.7 | top |  |
| 24 | Mystical Gloves of Fiery Wrath (10176, suffix 1891) | 16.3 |  |  |  | 16.3 | 15.6 | 16.4 | top |  |
| 26 | Devout Gloves (16692) | 11.3 |  |  | 4.6 | 16.0 | 15.0 | 14.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Runecloth Gloves (13863) | 14.3 |  |  |  | 14.3 | 13.5 | 13.3 | guide |  |
| 49 | Ironweave Gloves (22304) | 9.2 |  |  |  | 9.2 | 8.7 | 8.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (27 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 32.2 |  |  |  | 32.2 | 37.4 | 26.0 | top, current |  |
| 2 | Belt of the Archmage (18405) | 29.5 |  |  |  | 29.5 | 27.7 | 27.9 | top, guide |  |
| 3 | Webwoven Sash (278659) | 19.8 |  |  |  | 19.8 | 24.9 | 13.3 | top |  |
| 4 | Highlander's Cloth Girdle (20047) | 21.1 |  |  | 2.9 | 24.1 | 22.6 | 22.9 | top |  |
| 5 | Ban'thok Sash (11662) | 17.9 |  |  |  | 17.9 | 23.7 | 12.3 | top, guide |  |
| 6 | Sorcerer's Belt (226934) | 18.4 |  |  | 5.3 | 23.7 | 22.9 | 23.0 | top, guide |  |
| 7 | Magician's Cord (272393) | 23.5 |  |  |  | 23.5 | 22.5 | 22.2 | top, guide |  |
| 8 | Belt of Restorative Gales (278272) | 22.6 |  |  |  | 22.6 | 21.2 | 21.0 | top |  |
| 9 | Master's Belt of Fiery Wrath (10255, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.5 | 20.5 | top |  |
| 10 | Eternal Cord of Fiery Wrath (14337, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.5 | 20.5 | top |  |
| 11 | Dreadmist Belt (16702) | 15.7 |  |  | 4.4 | 20.1 | 19.2 | 18.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Magister's Belt (16685) | 15.1 |  |  | 4.7 | 19.9 | 19.2 | 18.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | High Councillor's Sash of Fiery Wrath (10144, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 14 | Elegant Belt of Fiery Wrath (10216, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 15 | Resplendent Belt of Fiery Wrath (14327, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 16 | Clutch of Andros (13956) | 12.7 |  |  |  | 12.7 | 18.7 | 6.4 | top |  |
| 17 | Cincture of Possession (278428) | 18.3 |  |  |  | 18.3 | 17.4 | 17.6 | top |  |
| 18 | Dustfeather Sash (12589) | 18.2 |  |  |  | 18.2 | 17.3 | 17.3 | top |  |
| 19 | Bonecaster's Belt of Fiery Wrath (14304, suffix 1892) | 17.6 |  |  |  | 17.6 | 16.9 | 17.8 | top |  |
| 20 | Celestial Belt of Fiery Wrath (14309, suffix 1892) | 17.6 |  |  |  | 17.6 | 16.9 | 17.8 | top |  |
| 21 | Devout Belt (16696) | 12.9 |  |  | 4.6 | 17.5 | 16.7 | 15.7 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Stormpike Cloth Girdle (19094) | 17.2 |  |  |  | 17.2 | 16.5 | 16.7 | top, guide |  |
| 25 | Fiery Waistcord (254085) | 16.5 |  |  |  | 16.5 | 15.8 | 16.1 | guide |  |
| 26 | Councillor's Sash of Fiery Wrath (10103, suffix 1891) | 16.3 |  |  |  | 16.3 | 15.6 | 16.4 | top |  |
| 27 | Mystical Belt of Fiery Wrath (10180, suffix 1891) | 16.3 |  |  |  | 16.3 | 15.6 | 16.4 | top |  |
| 32 | Sash of the Burning Heart (11807) | 15.7 |  |  |  | 15.7 | 14.7 | 14.5 | guide |  |
| 46 | Ironweave Belt (22306) | 9.2 |  |  |  | 9.2 | 8.7 | 8.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (30 of 420 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Pants (280453) | 33.5 |  |  | 5.3 | 38.8 | 37.0 | 37.2 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Wildweave Pants (278389) | 33.4 |  |  |  | 33.4 | 38.5 | 27.1 | top |  |
| 3 | Sorcerer's Leggings (226933) | 27.8 |  |  | 5.3 | 33.1 | 38.2 | 26.5 | top, guide |  |
| 4 | Moonscribe Trousers (278520) | 33.6 |  |  |  | 33.6 | 31.9 | 31.3 | top |  |
| 5 | Manaflare Pants (273904) | 32.2 |  |  |  | 32.2 | 30.5 | 30.7 | top |  |
| 6 | Sentinel's Silk Leggings (22752) | 30.3 |  |  |  | 30.3 | 28.7 | 28.7 | top, guide |  |
| 7 | Magister's Leggings (16687) | 20.3 |  |  | 4.7 | 25.0 | 29.4 | 18.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Dreadspun Legwraps (278934) | 28.2 |  |  |  | 28.2 | 25.9 | 26.2 | top |  |
| 9 | Master's Leggings of Fiery Wrath (10252, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.6 | 28.1 | top |  |
| 10 | High Councillor's Pants of Fiery Wrath (10141, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 11 | Elegant Leggings of Fiery Wrath (10217, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 12 | Eternal Sarong of Fiery Wrath (14334, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.0 | 27.4 | top |  |
| 13 | Skyshroud Leggings (13170) | 26.8 |  |  |  | 26.8 | 25.7 | 26.3 | top, guide |  |
| 14 | Councillor's Pants of Fiery Wrath (10101, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.0 | 25.3 | top |  |
| 15 | Celestial Kilt of Fiery Wrath (14315, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.0 | 25.3 | top |  |
| 16 | Resplendent Sarong of Fiery Wrath (14324, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.0 | 25.3 | top |  |
| 17 | Mystical Leggings of Fiery Wrath (10177, suffix 1899) | 24.4 |  |  |  | 24.4 | 23.4 | 24.6 | top |  |
| 18 | Arachnidian Legguards of Fiery Wrath (14295, suffix 1899) | 24.4 |  |  |  | 24.4 | 23.4 | 24.6 | top |  |
| 19 | Bonecaster's Sarong of Fiery Wrath (14305, suffix 1899) | 24.4 |  |  |  | 24.4 | 23.4 | 24.6 | top |  |
| 20 | Spiritshroud Leggings (12965) | 23.8 |  |  |  | 23.8 | 22.3 | 21.9 | top, guide |  |
| 21 | The Postmaster's Trousers (13389) | 20.8 |  |  | 2.7 | 23.5 | 22.1 | 21.4 | set partner |  |
| 23 | Dreadmist Leggings (16699) | 18.9 |  |  | 4.4 | 23.3 | 21.9 | 21.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Duskwoven Pants of Fiery Wrath (10064, suffix 1897) | 22.4 |  |  |  | 22.4 | 21.4 | 22.6 | top |  |
| 25 | Opulent Leggings of Fiery Wrath (14283, suffix 1897) | 22.4 |  |  |  | 22.4 | 21.4 | 22.6 | top |  |
| 27 | Devout Skirt (16694) | 16.8 |  |  | 4.6 | 21.5 | 20.1 | 19.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Necropile Leggings (14632) | 15.7 |  |  | 4.6 | 20.2 | 19.2 | 18.4 | set partner |  |
| 35 | Leggings of Curation (280025) | 20.0 |  |  |  | 20.0 | 18.6 | 19.1 | guide |  |
| 37 | Incanter's Pantaloons (270127) | 18.3 |  |  |  | 18.3 | 17.0 | 16.8 | guide |  |
| 39 | Ironweave Pants (22303) | 11.1 |  |  |  | 11.1 | 17.2 | 5.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 44 | Runecloth Pants (13865) | 14.6 |  |  |  | 14.6 | 13.4 | 13.4 | guide |  |

## feet (30 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 24.6 |  |  | 5.3 | 29.9 | 28.8 | 29.3 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Sandals (226931) | 24.2 |  |  | 5.3 | 29.4 | 28.1 | 27.9 | top, guide |  |
| 3 | Manaflare Boots (273907) | 22.7 |  |  |  | 22.7 | 21.8 | 22.2 | top |  |
| 4 | Kayser's Boots of Precision (22231) | 15.3 |  |  |  | 15.3 | 21.1 | 9.1 | top, guide |  |
| 5 | Fire Striders (13369) | 20.7 |  |  |  | 20.7 | 19.7 | 20.6 | top, guide |  |
| 6 | Master's Boots of Fiery Wrath (10247, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.5 | 20.5 | top |  |
| 7 | Necropile Boots (14631) | 15.5 |  |  | 4.6 | 20.1 | 19.1 | 19.0 | top |  |
| 8 | Magister's Boots (16682) | 15.2 |  |  | 4.7 | 20.0 | 18.9 | 18.3 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | High Councillor's Boots of Fiery Wrath (10137, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 10 | Eternal Boots of Fiery Wrath (14329, suffix 1894) | 19.6 |  |  |  | 19.6 | 18.8 | 19.9 | top |  |
| 11 | Dragonrider Boots (18102) | 19.6 |  |  |  | 19.6 | 18.7 | 18.8 | top, guide |  |
| 12 | Omnicast Boots (11822) | 19.5 |  |  |  | 19.5 | 18.6 | 18.9 | top, guide |  |
| 13 | Elegant Boots of Fiery Wrath (10211, suffix 1893) | 18.3 |  |  |  | 18.3 | 17.5 | 18.5 | top |  |
| 14 | Celestial Slippers of Fiery Wrath (14310, suffix 1893) | 18.3 |  |  |  | 18.3 | 17.5 | 18.5 | top |  |
| 15 | Resplendent Boots of Fiery Wrath (14319, suffix 1893) | 18.3 |  |  |  | 18.3 | 17.5 | 18.5 | top |  |
| 16 | Venomspew Footpads (275606) | 17.9 |  |  |  | 17.9 | 16.9 | 17.5 | top |  |
| 17 | Councillor's Boots of Fiery Wrath (10095, suffix 1892) | 17.6 |  |  |  | 17.6 | 16.9 | 17.8 | top |  |
| 18 | Footwraps of Serenity (278455) | 17.3 |  |  |  | 17.3 | 15.6 | 15.4 | top |  |
| 19 | Fiery Sandals (254111) | 17.2 |  |  |  | 17.2 | 16.4 | 16.7 | top, guide |  |
| 20 | Shriekstep Slippers (278463) | 10.0 |  |  |  | 10.0 | 17.0 | 2.7 | top |  |
| 21 | Footwraps of the Fallen Watch (278254) | 17.0 |  |  |  | 17.0 | 15.9 | 16.2 | top |  |
| 22 | The Postmaster's Treads (13391) | 13.9 |  |  | 2.7 | 16.6 | 15.8 | 15.3 | top |  |
| 23 | Mystical Boots of Fiery Wrath (10179, suffix 1891) | 16.3 |  |  |  | 16.3 | 15.6 | 16.4 | top |  |
| 24 | Bonecaster's Boots of Fiery Wrath (14299, suffix 1891) | 16.3 |  |  |  | 16.3 | 15.6 | 16.4 | top |  |
| 27 | Dreadmist Sandals (16704) | 11.6 |  |  | 4.4 | 16.0 | 15.2 | 15.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Ironweave Boots (22311) | 9.5 |  |  |  | 9.5 | 15.6 | 3.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 32 | Devout Sandals (16691) | 10.6 |  |  | 4.6 | 15.2 | 14.3 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Highlander's Cloth Boots (20054) | 12.0 |  |  | 2.9 | 14.9 | 14.4 | 14.5 | set partner |  |
| 35 | Ghostweave Boots (254129) | 14.5 |  |  |  | 14.5 | 13.6 | 13.8 | guide |  |
| 53 | Stormcloth Boots (10039) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | unvalued: set not in the sim |  |

## finger (31 of 629 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 16.4 |  |  |  | 16.4 | 23.6 | 10.4 | top, current | yes |
| 2 | Channeler's Ring (272406) | 17.3 |  |  |  | 17.3 | 23.1 | 11.4 | top, current | yes |
| 3 | Warden's Signet of Brilliance (275982) | 20.9 |  |  |  | 20.9 | 19.5 | 20.2 | top, guide |  |
| 4 | Rune Band of Wizardry (22339) | 14.6 |  |  |  | 14.6 | 20.6 | 9.6 | top, guide |  |
| 5 | Flaming Band of Intellect (12926, suffix 176) | 20.3 |  |  |  | 20.3 | 19.4 | 19.8 | top, guide |  |
| 6 | Watcher's Signet of Brilliance (275977) | 19.5 |  |  |  | 19.5 | 18.1 | 18.7 | top |  |
| 7 | Songstone of Ironforge (12543) | 19.2 |  |  |  | 19.2 | 18.4 | 18.9 | top, guide |  |
| 8 | Don Julio's Band (19325) | 13.6 |  |  |  | 13.6 | 19.1 | 7.6 | top |  |
| 9 | Dragonslayer's Signet (18403) | 18.0 |  |  |  | 18.0 | 16.7 | 16.6 | top |  |
| 10 | Maiden's Circle (13001) | 17.3 |  |  |  | 17.3 | 16.4 | 16.6 | top, guide |  |
| 11 | Gloomrunner's Ring (278426) | 7.7 |  |  |  | 7.7 | 17.2 | 0.0 | top |  |
| 12 | Ring of Demonic Guile (18314) | 11.3 |  |  |  | 11.3 | 17.1 | 5.0 | top, guide |  |
| 13 | Jereman's Bauble (275738) | 16.9 |  |  |  | 16.9 | 16.0 | 15.9 | top, guide |  |
| 14 | Band of the Damned (276073) | 16.7 |  |  |  | 16.7 | 15.8 | 15.8 | top, guide |  |
| 15 | Don Mauricio's Band of Domination (22433) | 16.5 |  |  |  | 16.5 | 15.3 | 15.8 | top, guide |  |
| 16 | Don Rodrigo's Band (21563) | 16.4 |  |  |  | 16.4 | 15.2 | 15.7 | top |  |
| 17 | The Postmaster's Seal (13392) | 13.3 |  |  | 2.7 | 16.0 | 15.1 | 15.2 | top |  |
| 18 | Tracker's Signet of Brilliance (275973) | 15.8 |  |  |  | 15.8 | 14.6 | 15.0 | top |  |
| 19 | Votive Ring (278519) | 14.4 |  |  |  | 14.4 | 13.5 | 13.2 | top |  |
| 20 | Initiate's Signet of Brilliance (275969) | 14.3 |  |  |  | 14.3 | 13.2 | 13.6 | top |  |
| 21 | Venomvessel Ring (280015) | 7.6 |  |  |  | 7.6 | 14.2 | 1.4 | top |  |
| 22 | Ring of Violet Diamonds (278921) | 13.9 |  |  |  | 13.9 | 13.4 | 14.1 | top |  |
| 23 | Astraea's Promise (278498) | 13.6 |  |  |  | 13.6 | 12.5 | 12.5 | top |  |
| 24 | Ring of Feral Hunger (279512) | 13.5 |  |  |  | 13.5 | 12.9 | 13.0 | top |  |
| 25 | Blood of the Martyr (17045) | 12.8 |  |  |  | 12.8 | 12.2 | 12.3 | top |  |
| 26 | Deep Rooted Ring (19109) | 12.8 |  |  |  | 12.8 | 12.2 | 12.3 | top |  |
| 27 | Seal of Rivendare (13345) | 12.7 |  |  |  | 12.7 | 12.1 | 11.7 | guide |  |
| 29 | Lorekeeper's Ring (19522) | 12.5 |  |  |  | 12.5 | 11.6 | 12.0 | top |  |
| 78 | Signet of the Soulless Rider (284102) | 4.5 |  |  |  | 4.5 | 7.3 | 1.4 | unvalued: set not in the sim |  |
| 120 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 160 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (63 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, current | yes |
| 2 | Bolt's Charged Eyeball (280032) | 0.0 | 14.4 |  |  | 14.4 | 14.4 | 14.4 | top |  |
| 3 | Weakness Analyzer (272438) | 13.2 | 0.7 |  |  | 13.9 | 13.3 | 14.0 | top, current | yes |
| 4 | Blackhand's Breadth (13965) | 8.5 | 5.3 |  |  | 13.8 | 12.9 | 13.0 | top |  |
| 5 | Prism of Duality (278304) | 6.1 |  |  |  | 6.1 | 13.8 | 0.0 | top |  |
| 6 | Smolderweb's Eye (13213) | 5.1 |  |  |  | 5.1 | 11.5 | 0.0 | top, guide |  |
| 7 | Briarwood Reed (12930) | 11.0 |  |  |  | 11.0 | 10.6 | 11.1 | top, guide |  |
| 8 | Cleansed Vilebranch Icon (270276) | 10.1 |  |  |  | 10.1 | 9.4 | 9.7 | top, guide |  |
| 9 | Eye of the Beast (13968) | 8.5 | 0.6 |  |  | 9.1 | 8.2 | 8.3 | top, guide |  |
| 10 | Draconic Infused Emblem (22268) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 8.1 |  |  |  | 8.1 | 7.7 | 8.1 | top, guide |  |
| 12 | Cleansed Vilebranch Medallion (270275) | 3.6 |  |  |  | 3.6 | 8.0 | 0.0 | top, guide |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 14 | Barov Peasant Caller (14023) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 15 | Everlook Pathcarver (274759) | 0.0 | 6.1 |  |  | 6.1 | 6.1 | 6.1 | top |  |
| 16 | Infernal Lasso (219345) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top, guide: unmodelled use |  |
| 17 | Cannonball Runner (13382) | 2.6 |  |  |  | 2.6 | 5.7 | 0.0 | top, unvalued: unmodelled use |  |
| 18 | Shard of the Scale (17064) | 5.6 |  |  |  | 5.6 | 4.5 | 4.0 | top |  |
| 19 | Smokey's Lighter (13171) | 0.0 | 5.6 |  |  | 5.6 | 5.6 | 5.6 | top |  |
| 20 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 5.4 |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 21 | Serenity Field (272439) | 5.1 | -0.2 |  |  | 5.0 | 4.8 | 5.0 | top |  |
| 22 | Uther's Strength (11302) | 4.4 |  |  |  | 4.4 | 4.2 | 4.4 | top |  |
| 23 | Burst of Knowledge (11832) | 4.5 | -0.3 |  |  | 4.2 | 3.3 | 2.9 | top |  |
| 24 | Second Wind (11819) | 3.7 | -0.0 |  |  | 3.6 | 3.5 | 3.7 | top |  |
| 29 | Ankh of Life (1713) | 2.6 |  |  |  | 2.6 | 2.2 | 1.8 | unvalued: unmodelled use |  |
| 32 | Thunderbrew's Boot Flask (744) | 1.7 |  |  |  | 1.7 | 1.4 | 1.2 | unvalued: unmodelled use |  |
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
| 82 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 83 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 91 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 97 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 98 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 102 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (36 of 626 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Elemental Mage Staff (944) | 90.9 |  |  |  | 90.9 | 87.0 | 90.1 | top, top two-hand, guide |  |
| 2 | Ironbark Staff (20069) | 87.5 |  |  |  | 87.5 | 82.8 | 85.5 | top, top two-hand |  |
| 3 | Soulrip Staff (278229) | 81.6 |  |  |  | 81.6 | 77.4 | 79.4 | top, top two-hand |  |
| 4 | Dream's Divide (279513) | 74.6 |  |  |  | 74.6 | 78.1 | 69.8 | top, top one-hand, current | yes |
| 5 | Astralthorn Dagger (278454) | 76.8 |  |  |  | 76.8 | 73.7 | 77.7 | top, top one-hand |  |
| 6 | Eventide Blade (278221) | 77.4 |  |  |  | 77.4 | 73.7 | 77.3 | top, top one-hand |  |
| 7 | Nanaya's Control Spire (280023) | 73.8 |  |  |  | 73.8 | 70.1 | 72.2 | top, top two-hand, guide |  |
| 8 | Headmaster's Charge (13937) | 70.3 | 3.0 |  |  | 73.3 | 69.9 | 72.7 | top, top two-hand, guide |  |
| 9 | Staff of Sorrow (280082) | 66.6 |  |  |  | 66.6 | 73.1 | 57.2 | top, top two-hand, guide |  |
| 10 | Sageclaw (20070) | 73.0 |  |  |  | 73.0 | 69.5 | 72.8 | top, top one-hand, guide |  |
| 11 | Rod of the Ogre Magi (18534) | 71.6 |  |  |  | 71.6 | 67.8 | 69.4 | top, top two-hand, guide |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 66.3 |  |  |  | 66.3 | 70.1 | 60.4 | top, top two-hand, guide |  |
| 13 | Stoneflower Staff (18353) | 69.4 |  |  |  | 69.4 | 66.0 | 67.6 | top, top two-hand, guide |  |
| 14 | Trindlehaven Staff (13161) | 64.7 |  |  |  | 64.7 | 61.4 | 62.7 | top, top two-hand |  |
| 15 | Crackling Staff (19102) | 64.2 |  |  |  | 64.2 | 61.6 | 63.3 | top, top two-hand |  |
| 16 | Wit's Edge (276632) | 63.8 |  |  |  | 63.8 | 61.2 | 64.2 | top, top one-hand, guide |  |
| 17 | Witchblade (13964) | 62.3 |  |  |  | 62.3 | 59.8 | 62.5 | top, top one-hand, guide |  |
| 18 | Dancing Sliver (15854) | 60.9 |  |  |  | 60.9 | 57.6 | 58.9 | top |  |
| 19 | Gallowsbough (278664) | 59.5 |  |  |  | 59.5 | 56.4 | 56.7 | top |  |
| 20 | Clever Expeditionary's Spellblade (271928) | 58.2 |  |  |  | 58.2 | 55.7 | 57.8 | top, top one-hand, guide |  |
| 23 | Flarethorn (22266) | 56.9 |  |  |  | 56.9 | 54.5 | 57.1 | top one-hand, top, guide |  |
| 24 | Grove Subjugator's Blade (287034) | 56.2 |  |  |  | 56.2 | 53.6 | 56.5 | top one-hand, guide |  |
| 25 | Blade of Eternal Darkness (17780) | 45.4 | 10.3 |  |  | 55.7 | 53.9 | 56.2 | top one-hand |  |
| 27 | Spire of the Stoneshaper (12532) | 53.7 |  |  |  | 53.7 | 51.5 | 53.2 | unvalued: unmodelled use |  |
| 31 | Arbiter's Blade (11784) | 49.6 |  |  |  | 49.6 | 52.1 | 46.1 | guide |  |
| 83 | Ironwood Blade (279259) | 5.1 |  |  |  | 5.1 | 11.5 | 0.0 | guide |  |
| 108 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 110 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 114 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 115 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 118 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 119 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 124 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 153 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 169 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 200 | Blade of Senseless Slaughter (284101) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## offhand (25 of 569 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of Fiery Arcana (19311) | 25.1 |  |  |  | 25.1 | 24.0 | 25.3 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 21.8 |  |  |  | 21.8 | 20.6 | 20.6 | top, unvalued: unmodelled use |  |
| 3 | Therazane's Touch (19315) | 21.3 |  |  |  | 21.3 | 20.4 | 21.5 | top |  |
| 4 | Obsidian Bauble (18316) | 18.8 |  |  |  | 18.8 | 17.8 | 18.0 | top, guide |  |
| 5 | Scepter of Interminable Focus (22329) | 16.0 |  |  |  | 16.0 | 17.8 | 11.6 | top, guide |  |
| 6 | Tome of the Lost (22253) | 16.0 |  |  |  | 16.0 | 15.3 | 15.7 | top, guide |  |
| 7 | High Councillor's Scepter of Fiery Wrath (15941, suffix 1890) | 15.6 |  |  |  | 15.6 | 14.9 | 15.7 | top |  |
| 8 | Master's Rod of Fiery Wrath (15942, suffix 1890) | 15.6 |  |  |  | 15.6 | 14.9 | 15.7 | top |  |
| 9 | Eternal Rod of Fiery Wrath (15989, suffix 1890) | 15.6 |  |  |  | 15.6 | 14.9 | 15.7 | top |  |
| 10 | Spirit of Aquementas (11904) | 15.4 |  |  |  | 15.4 | 14.8 | 15.6 | top, guide |  |
| 11 | Drakestone of Fiery Wrath (10796, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 12 | Mystical Orb of Fiery Wrath (15938, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 13 | Councillor's Scepter of Fiery Wrath (15939, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 14 | Elegant Scepter of Fiery Wrath (15940, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 15 | Bonecaster's Star of Fiery Wrath (15986, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 16 | Astral Orb of Fiery Wrath (15987, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 17 | Resplendent Orb of Fiery Wrath (15988, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.6 | 14.4 | top |  |
| 18 | Duskwoven Branch of Fiery Wrath (15936, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 19 | Opulent Scepter of Fiery Wrath (15984, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 20 | Arachnidian Branch of Fiery Wrath (15985, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 22 | Abjurer's Crystal of Fiery Wrath (9944, suffix 1887) | 12.9 |  |  |  | 12.9 | 12.3 | 13.0 | top |  |
| 26 | Penelope's Rose (15805) | 11.7 |  |  |  | 11.7 | 10.9 | 10.4 | guide |  |
| 42 | Book of the Dead (13353) | 8.2 |  |  |  | 8.2 | 7.5 | 6.6 | unvalued: unmodelled use |  |
| 50 | Lapidis Tankard of Tidesippe (4696) | 5.5 |  |  |  | 5.5 | 4.8 | 4.1 | unvalued: unmodelled use |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 12.3 |  |  |  | 12.3 | 11.8 | 12.0 | top |  |
| 2 | Bonecreeper Stylus (13938) | 10.1 |  |  |  | 10.1 | 9.6 | 9.8 | top, guide |  |
| 3 | Pyric Caduceus (11748) | 9.5 |  |  |  | 9.5 | 9.0 | 9.4 | top, guide |  |
| 4 | Oblivion's Touch (18761) | 9.4 |  |  |  | 9.4 | 9.0 | 9.0 | top, guide |  |
| 5 | Sorrow's Reflection (278667) | 9.4 |  |  |  | 9.4 | 8.7 | 9.0 | top |  |
| 6 | Lunar Wand of Fiery Wrath (15283, suffix 1883) | 8.8 |  |  |  | 8.8 | 8.4 | 8.9 | top |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 8.1 |  |  |  | 8.1 | 7.7 | 8.1 | top, current |  |
| 8 | Felflick's Fire Flicker (275837) | 7.5 |  |  |  | 7.5 | 7.1 | 7.5 | top, guide |  |
| 9 | Glowstar Rod of Fiery Wrath (15281, suffix 1882) | 7.5 |  |  |  | 7.5 | 7.1 | 7.5 | top |  |
| 10 | Dragon Finger of Fiery Wrath (15282, suffix 1882) | 7.5 |  |  |  | 7.5 | 7.1 | 7.5 | top |  |
| 11 | Ivory Wand of Fiery Wrath (15279, suffix 1881) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | top |  |
| 12 | Wizard's Hand of Fiery Wrath (15280, suffix 1881) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | top |  |
| 13 | Torch of Light (279246) | 6.8 |  |  |  | 6.8 | 6.2 | 6.1 | top, guide |  |
| 14 | Lethtendris's Wand (18301) | 6.6 |  |  |  | 6.6 | 6.3 | 6.7 | top |  |
| 15 | Greater Eternal Wand (249237) | 6.6 |  |  |  | 6.6 | 6.3 | 6.7 | top |  |
| 16 | Lesser Eternal Wand (249232) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top |  |
| 17 | Tidesong Wand (276735) | 5.8 |  |  |  | 5.8 | 5.3 | 5.2 | top |  |
| 18 | Satyr's Touch (287036) | 2.6 |  |  |  | 2.6 | 5.7 | 0.0 | top, guide |  |
| 19 | Wand of Eternal Light (22254) | 5.7 |  |  |  | 5.7 | 5.3 | 5.1 | top |  |
| 20 | Sparklance Wand (280031) | 5.5 |  |  |  | 5.5 | 4.9 | 4.8 | top |  |
| 21 | Wand of Pale Light (278305) | 5.1 |  |  |  | 5.1 | 4.9 | 5.2 | top |  |


# Shortlist: mage_frostfire

Made 2026-12-10 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `4601f9ae6c839579e7ec`, in 55s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.4% (above 16% spell hit).

Final set: spell hit 16.0% (at 16% spell hit).

Weights per point (the six largest):

- current: Crit 10.4037, Hit 3.8054, SpellPenetration 1.6452, SpellPower 0.7320, SpellDamage 0.7320, FirePower 0.7158
- below 16% spell hit: Hit 11.9204, Crit 9.9051, SpellPenetration 1.5766, SpellPower 0.7008, SpellDamage 0.7008, FirePower 0.6856
- above 16% spell hit: Crit 10.0508, SpellPenetration 1.6578, SpellPower 0.7385, SpellDamage 0.7385, FirePower 0.7219, MP5 0.3477

## head (29 of 418 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Crown (280455) | 35.8 |  |  | 9.8 | 45.6 | 45.4 | 46.5 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Sorcerer's Crown (226935) | 37.4 |  |  | 3.9 | 41.3 | 41.4 | 42.5 | top, guide |  |
| 3 | Spellweaver's Turban (22267) | 28.8 |  |  |  | 28.8 | 36.4 | 25.5 | top, guide |  |
| 4 | Eye of Flame (3075) | 34.1 |  |  |  | 34.1 | 33.8 | 35.1 | top |  |
| 5 | Netherwind Crown (16914) | 31.8 |  |  |  | 31.8 | 32.7 | 34.0 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 6 | Crown of the Hollow Queen (278615) | 31.0 |  |  |  | 31.0 | 30.9 | 32.2 | top |  |
| 7 | Tempestwing Circlet (278280) | 29.5 |  |  |  | 29.5 | 29.9 | 30.4 | top |  |
| 8 | Eternal Crown of Fiery Wrath (14332, suffix 1903) | 29.3 |  |  |  | 29.3 | 28.1 | 29.6 | top |  |
| 9 | Hood of Twisted Renewal (278247) | 27.9 |  |  |  | 27.9 | 28.9 | 28.7 | top |  |
| 10 | High Councillor's Circlet of Fiery Wrath (10139, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 11 | Master's Hat of Fiery Wrath (10250, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 12 | Celestial Crown of Fiery Wrath (14312, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 13 | Resplendent Circlet of Fiery Wrath (14322, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 14 | Elegant Circlet of Fiery Wrath (10219, suffix 1900) | 26.5 |  |  |  | 26.5 | 25.4 | 26.7 | top |  |
| 15 | Bonecaster's Crown of Fiery Wrath (14307, suffix 1900) | 26.5 |  |  |  | 26.5 | 25.4 | 26.7 | top |  |
| 16 | Cap of the Scarlet Savant (12752) | 26.2 |  |  |  | 26.2 | 26.3 | 26.5 | top |  |
| 17 | Crimson Felt Hat (18727) | 25.3 |  |  |  | 25.3 | 25.3 | 26.2 | top, guide |  |
| 18 | Councillor's Circlet of Fiery Wrath (10097, suffix 1899) | 25.8 |  |  |  | 25.8 | 24.7 | 26.0 | top |  |
| 19 | Mystical Headwrap of Fiery Wrath (10175, suffix 1899) | 25.8 |  |  |  | 25.8 | 24.7 | 26.0 | top |  |
| 20 | Arachnidian Circlet of Fiery Wrath (14293, suffix 1899) | 25.8 |  |  |  | 25.8 | 24.7 | 26.0 | top |  |
| 22 | Dreadmist Mask (16698) | 17.2 |  |  | 4.4 | 21.6 | 23.0 | 23.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | The Postmaster's Band (13390) | 18.4 |  |  | 2.3 | 20.7 | 22.1 | 22.3 | guide |  |
| 27 | Magister's Crown (16686) | 16.1 |  |  | 4.4 | 20.5 | 21.8 | 22.2 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Cowl of Dark Ambition (280072) | 19.7 |  |  |  | 19.7 | 19.9 | 20.7 | guide |  |
| 32 | Devout Crown (16693) | 12.6 |  |  | 4.4 | 17.0 | 18.7 | 18.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Mooncloth Circlet (14140) | 13.4 |  |  |  | 13.4 | 13.5 | 13.8 | guide |  |
| 44 | Ironweave Cowl (22302) | 12.1 |  |  |  | 12.1 | 12.6 | 12.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 63 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (30 of 384 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 23.3 |  |  |  | 23.3 | 27.9 | 21.7 | top | yes |
| 2 | Onyxia Tooth Pendant (18404) | 14.2 |  |  |  | 14.2 | 21.8 | 10.1 | top, current |  |
| 3 | Nacreous Shell Necklace (22403) | 12.5 |  |  |  | 12.5 | 20.8 | 9.2 | top, guide |  |
| 4 | Star of Mystaria (12103) | 7.3 |  |  |  | 7.3 | 18.5 | 2.9 | top |  |
| 5 | Shockseed Amulet (278546) | 18.0 |  |  |  | 18.0 | 17.9 | 18.2 | top |  |
| 6 | Orb of the Darkmoon (19426) | 16.6 |  |  |  | 16.6 | 16.3 | 16.9 | top, guide |  |
| 7 | Whisperchain Amulet (278453) | 15.5 |  |  |  | 15.5 | 14.8 | 15.2 | top |  |
| 8 | Horn of Ve'han (275736) | 4.9 |  |  |  | 4.9 | 15.5 | 0.0 | top |  |
| 9 | Emberfury Talisman (12929) | 14.8 |  |  |  | 14.8 | 14.1 | 14.5 | top |  |
| 10 | Lady Maye's Pendant (14558) | 13.2 |  |  |  | 13.2 | 13.9 | 14.2 | top, guide |  |
| 11 | Tempest Talisman (18317) | 13.9 |  |  |  | 13.9 | 13.9 | 14.0 | top |  |
| 12 | Beads of Ogre Mojo (22149) | 12.7 |  |  |  | 12.7 | 13.0 | 13.5 | top, guide |  |
| 13 | Everstaring Abomination Eye (284097) | 4.2 |  |  |  | 4.2 | 12.6 | 0.5 | top |  |
| 14 | Demon Worshipper's Necklace (287035) | 11.5 |  |  |  | 11.5 | 11.9 | 12.3 | top |  |
| 15 | Archlight Talisman (15856) | 11.5 |  |  |  | 11.5 | 11.7 | 12.1 | top |  |
| 16 | Beads of Ogre Might (22150) | 3.8 |  |  |  | 3.8 | 11.9 | 0.0 | top |  |
| 17 | Pendant of Celerity (22340) | 3.8 |  |  |  | 3.8 | 11.9 | 0.0 | top |  |
| 18 | Sentimental Locket (276740) | 3.8 |  |  |  | 3.8 | 11.9 | 0.0 | top |  |
| 19 | Skywarden Pendant (278298) | 3.8 |  |  |  | 3.8 | 11.9 | 0.0 | top |  |
| 20 | Museum Keeper's Chain (281636) | 10.7 |  |  |  | 10.7 | 11.0 | 11.3 | top |  |
| 21 | Jeweled Amulet of Cainwyn (1443) | 9.9 |  |  |  | 9.9 | 11.1 | 11.1 | top |  |
| 22 | Seed of Unreason (278271) | 11.0 |  |  |  | 11.0 | 10.9 | 10.8 | top |  |
| 23 | Illegible Dogtags (274384) | 10.6 |  |  |  | 10.6 | 10.4 | 10.9 | top |  |
| 24 | Mark of Fordring (15411) | 10.4 |  |  |  | 10.4 | 9.9 | 10.1 | top |  |
| 25 | Eskhandar's Collar (18205) | 10.4 |  |  |  | 10.4 | 9.9 | 10.1 | top |  |
| 26 | Riptide Pendant (278933) | 10.4 |  |  |  | 10.4 | 9.9 | 10.1 | top |  |
| 27 | Elder Magus Pendant (18397) | 8.3 |  |  |  | 8.3 | 8.9 | 9.0 | top |  |
| 30 | Frost's Whisper Pendant (281281) | 8.8 |  |  |  | 8.8 | 8.4 | 8.9 | top |  |
| 69 | Lei of Lilies (1315) | 1.0 |  |  |  | 1.0 | 1.6 | 1.3 | unvalued: unmodelled use |  |
| 70 | Lady Alizabeth's Pendant (13002) | 1.0 |  |  |  | 1.0 | 1.6 | 1.3 | guide |  |

## shoulder (30 of 368 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Mantle (280454) | 24.1 |  |  | 9.8 | 33.9 | 42.1 | 30.9 | top, current: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Rugged Mantle of the Timbermaw (227808) | 34.2 |  |  |  | 34.2 | 33.7 | 34.8 | top, guide |  |
| 3 | Dreamless Sky Epaulets (278441) | 23.3 |  |  |  | 23.3 | 31.8 | 20.6 | top |  |
| 4 | Manaflare Mantle (273906) | 22.7 |  |  |  | 22.7 | 30.0 | 20.1 | top |  |
| 5 | Mantle of the Timbermaw (19050) | 26.3 |  |  |  | 26.3 | 26.0 | 26.8 | top, guide |  |
| 6 | Sorcerer's Mantle (226936) | 19.8 |  |  | 3.9 | 23.7 | 23.9 | 24.3 | top, guide |  |
| 7 | Master's Mantle of Fiery Wrath (10253, suffix 1895) | 21.5 |  |  |  | 21.5 | 20.6 | 21.7 | top |  |
| 8 | Eternal Spaulders of Fiery Wrath (14335, suffix 1895) | 21.5 |  |  |  | 21.5 | 20.6 | 21.7 | top |  |
| 9 | Shroud of the Nathrezim (18720) | 20.4 |  |  |  | 20.4 | 20.9 | 21.1 | top |  |
| 10 | High Councillor's Mantle of Fiery Wrath (10142, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 11 | Elegant Mantle of Fiery Wrath (10210, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 12 | Resplendent Epaulets of Fiery Wrath (14325, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 13 | Spritewing Mantle (278263) | 20.0 |  |  |  | 20.0 | 20.1 | 20.5 | top |  |
| 14 | Burial Shawl (18681) | 18.9 |  |  |  | 18.9 | 19.2 | 19.9 | top |  |
| 15 | Celestial Pauldrons of Fiery Wrath (14316, suffix 1893) | 19.3 |  |  |  | 19.3 | 18.5 | 19.5 | top |  |
| 16 | Soulstealer Mantle (13374) | 9.7 |  |  |  | 9.7 | 19.1 | 7.1 | top |  |
| 17 | Argent Shoulders (19059) | 18.8 |  |  |  | 18.8 | 18.3 | 19.1 | top, guide |  |
| 18 | Highlander's Epaulets (20061) | 14.3 |  |  | 3.1 | 17.4 | 18.2 | 18.8 | top |  |
| 19 | Councillor's Shoulders of Fiery Wrath (10100, suffix 1892) | 18.6 |  |  |  | 18.6 | 17.8 | 18.8 | top |  |
| 20 | Mystical Mantle of Fiery Wrath (10172, suffix 1892) | 18.6 |  |  |  | 18.6 | 17.8 | 18.8 | top |  |
| 21 | Bonecaster's Spaulders of Fiery Wrath (14298, suffix 1892) | 18.6 |  |  |  | 18.6 | 17.8 | 18.8 | top |  |
| 23 | Magister's Mantle (16689) | 11.8 |  |  | 4.4 | 16.2 | 17.1 | 17.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Dreadmist Mantle (16701) | 12.1 |  |  | 4.4 | 16.5 | 17.0 | 17.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Devout Mantle (16695) | 9.2 |  |  | 4.4 | 13.6 | 15.0 | 14.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Necropile Mantle (14633) | 10.1 |  |  | 4.0 | 14.2 | 14.9 | 15.0 | set partner |  |
| 34 | Elder Wizard's Mantle (13013) | 13.4 |  |  |  | 13.4 | 14.2 | 14.6 | guide |  |
| 35 | Diabolic Mantle (18757) | 13.4 |  |  |  | 13.4 | 13.0 | 14.0 | guide |  |
| 42 | Ironweave Mantle (22305) | 9.5 |  |  |  | 9.5 | 9.9 | 10.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 52 | Boreal Mantle (11782) | 2.6 |  |  |  | 2.6 | 3.0 | 3.0 | guide |  |
| 56 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (29 of 993 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 20.1 |  |  |  | 20.1 | 29.0 | 16.5 | top, current |  |
| 2 | Arcanoweave Cloak (272411) | 17.7 |  |  |  | 17.7 | 25.7 | 14.4 | top, guide |  |
| 3 | Decayer's Drape (278270) | 15.3 |  |  |  | 15.3 | 23.0 | 11.6 | top |  |
| 4 | Eskhandar's Pelt (18204) | 14.2 |  |  |  | 14.2 | 21.8 | 10.1 | top |  |
| 5 | Sapphiron Drape (17078) | 19.9 |  |  |  | 19.9 | 19.7 | 20.4 | top |  |
| 6 | Archivist Cape of Fiery Wrath (13386, suffix 1889) | 16.0 |  |  |  | 16.0 | 15.5 | 16.6 | top |  |
| 7 | High Councillor's Cloak of Fiery Wrath (10138, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 8 | Master's Cloak of Fiery Wrath (10249, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 9 | Adventurer's Cape of Fiery Wrath (10258, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 10 | Masterwork Cape of Fiery Wrath (10267, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 11 | Mageflame Cloak (13007) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 12 | Eternal Cloak of Fiery Wrath (14331, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 13 | Supreme Cape of Fiery Wrath (15437, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 14 | Mighty Cloak of Fiery Wrath (10148, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 15 | Mercurial Cloak of Fiery Wrath (10159, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 16 | Elegant Cloak of Fiery Wrath (10212, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 17 | Nightshade Cloak of Fiery Wrath (10224, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 18 | Resplendent Cloak of Fiery Wrath (14321, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 19 | Magnificent Cloak of Fiery Wrath (15671, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 20 | Triumphant Cloak of Fiery Wrath (15681, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 26 | Bonecaster's Cape of Fiery Wrath (14300, suffix 1887) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 27 | Celestial Cape of Fiery Wrath (14313, suffix 1887) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 31 | Hide of the Wild (18510) | 12.9 |  |  |  | 12.9 | 13.1 | 13.6 | guide |  |
| 34 | Spritecaster Cape (11623) | 12.3 |  |  |  | 12.3 | 12.4 | 12.8 | guide |  |
| 35 | Shroud of the Exile (15421) | 11.9 |  |  |  | 11.9 | 12.4 | 12.7 | guide |  |
| 37 | Amplifying Cloak (18350) | 11.9 |  |  |  | 11.9 | 12.0 | 12.3 | guide |  |
| 48 | Sunborne Cape (12113) | 10.4 |  |  |  | 10.4 | 10.3 | 10.9 | guide |  |
| 73 | Frostweaver Cape (12968) | 3.7 |  |  |  | 3.7 | 4.4 | 4.4 | guide |  |
| 137 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (32 of 900 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Robes (280450) | 33.3 |  |  | 9.8 | 43.1 | 51.7 | 39.4 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Robe of the Archmage (14152) | 42.9 | 0.5 |  |  | 43.4 | 42.4 | 44.0 | top, guide |  |
| 3 | Robes of Dark Summons (280057) | 22.2 |  |  |  | 22.2 | 36.2 | 15.5 | top, guide |  |
| 4 | Sorcerer's Robes (226932) | 27.4 |  |  | 3.9 | 31.3 | 32.3 | 33.0 | top, guide |  |
| 5 | Alanna's Embrace (13314) | 30.4 |  |  |  | 30.4 | 30.5 | 31.7 | top |  |
| 6 | Vest of Unshackled Beasts (278541) | 28.1 |  |  |  | 28.1 | 28.6 | 29.6 | top |  |
| 7 | Master's Vest of Fiery Wrath (10246, suffix 1903) | 29.3 |  |  |  | 29.3 | 28.1 | 29.6 | top |  |
| 8 | Master's Robe of Fiery Wrath (10254, suffix 1903) | 29.3 |  |  |  | 29.3 | 28.1 | 29.6 | top |  |
| 9 | Eternal Chestguard of Fiery Wrath (14328, suffix 1903) | 29.3 |  |  |  | 29.3 | 28.1 | 29.6 | top |  |
| 10 | Eternal Wraps of Fiery Wrath (14336, suffix 1903) | 29.3 |  |  |  | 29.3 | 28.1 | 29.6 | top |  |
| 11 | High Councillor's Tunic of Fiery Wrath (10135, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 12 | High Councillor's Robe of Fiery Wrath (10143, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 13 | Resplendent Tunic of Fiery Wrath (14318, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 14 | Resplendent Robes of Fiery Wrath (14326, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 15 | Elegant Robes of Fiery Wrath (10215, suffix 1901) | 27.9 |  |  |  | 27.9 | 26.7 | 28.2 | top |  |
| 16 | Elegant Tunic of Fiery Wrath (10218, suffix 1901) | 27.9 |  |  |  | 27.9 | 26.7 | 28.2 | top |  |
| 17 | Celestial Tunic of Fiery Wrath (14308, suffix 1901) | 27.9 |  |  |  | 27.9 | 26.7 | 28.2 | top |  |
| 18 | Celestial Silk Robes of Fiery Wrath (14317, suffix 1901) | 27.9 |  |  |  | 27.9 | 26.7 | 28.2 | top |  |
| 19 | Robe of Withered Boughs (278236) | 26.5 |  |  |  | 26.5 | 26.5 | 27.6 | top |  |
| 22 | Bonecaster's Shroud of Fiery Wrath (14303, suffix 1900) | 26.5 |  |  |  | 26.5 | 25.4 | 26.7 | top |  |
| 23 | Bonecaster's Vest of Fiery Wrath (14306, suffix 1900) | 26.5 |  |  |  | 26.5 | 25.4 | 26.7 | top |  |
| 24 | Robes of Fiery Devastation (279266) | 25.1 |  |  |  | 25.1 | 25.6 | 26.5 | top, guide |  |
| 29 | Robe of Everlasting Night (18385) | 23.6 |  |  |  | 23.6 | 23.7 | 24.6 | guide |  |
| 37 | Magister's Robes (16688) | 16.8 |  |  | 4.4 | 21.2 | 22.8 | 22.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | The Postmaster's Tunic (13388) | 19.2 |  |  | 2.3 | 21.6 | 22.5 | 22.9 | set partner |  |
| 46 | Necropile Robe (14626) | 15.0 |  |  | 4.0 | 19.0 | 19.7 | 20.0 | set partner |  |
| 49 | Devout Robe (16690) | 12.6 |  |  | 4.4 | 17.0 | 18.7 | 18.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Dreadmist Robe (16700) | 11.3 |  |  | 4.4 | 15.6 | 17.0 | 17.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 72 | Ironweave Robe (22301) | 9.0 |  |  |  | 9.0 | 9.6 | 9.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 81 | Robe of Winter Night (14136) | 3.9 |  |  |  | 3.9 | 4.5 | 4.5 | guide |  |
| 96 | Freezing Lich Robes (14340) | 0.5 |  |  |  | 0.5 | 0.5 | 0.5 | guide |  |
| 99 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (29 of 338 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Court Bindings (279047) | 27.4 |  |  |  | 27.4 | 34.5 | 23.8 | top, current |  |
| 2 | Dryad's Wrist Bindings (19595) | 18.7 |  |  |  | 18.7 | 18.8 | 19.4 | top |  |
| 3 | Sorcerer's Bindings (226929) | 14.4 |  |  | 3.9 | 18.3 | 18.3 | 18.9 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19596) | 16.7 |  |  |  | 16.7 | 16.6 | 17.2 | top |  |
| 5 | Moonwake Bands (278210) | 14.5 |  |  |  | 14.5 | 15.1 | 15.3 | top |  |
| 6 | High Councillor's Bracers of Fiery Wrath (10136, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 7 | Elegant Bracers of Fiery Wrath (10213, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 8 | Master's Bracers of Fiery Wrath (10248, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 9 | Flameweave Cuffs of Fiery Wrath (11766, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 10 | Tearfall Bracers of Fiery Wrath (13409, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 11 | Eternal Bindings of Fiery Wrath (14330, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 12 | Celestial Bindings of Fiery Wrath (14311, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 13 | Resplendent Bracelets of Fiery Wrath (14320, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 14 | Councillor's Cuffs of Fiery Wrath (10096, suffix 1887) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 15 | Mystical Bracers of Fiery Wrath (10173, suffix 1887) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 16 | Bonecaster's Bindings of Fiery Wrath (14301, suffix 1887) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 17 | Sublime Wristguards (18497) | 11.9 |  |  |  | 11.9 | 12.3 | 12.6 | top, guide |  |
| 18 | Magister's Bindings (16683) | 7.2 |  |  | 4.4 | 11.6 | 12.4 | 12.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Necropile Cuffs (14629) | 7.6 |  |  | 4.0 | 11.6 | 12.2 | 12.3 | top |  |
| 20 | Duskwoven Bracers of Fiery Wrath (10059, suffix 1886) | 12.2 |  |  |  | 12.2 | 11.7 | 12.3 | top |  |
| 21 | Arachnidian Bracelets of Fiery Wrath (14291, suffix 1886) | 12.2 |  |  |  | 12.2 | 11.7 | 12.3 | top |  |
| 22 | Netherflame Cuffs (254065) | 11.5 |  |  |  | 11.5 | 11.7 | 12.1 | guide |  |
| 23 | Dreadmist Bracers (16703) | 7.0 |  |  | 4.4 | 11.3 | 12.0 | 12.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Runecloth Cuffs (254123) | 10.7 |  |  |  | 10.7 | 11.0 | 11.3 | guide |  |
| 26 | Devout Bracers (16697) | 5.7 |  |  | 4.4 | 10.1 | 10.9 | 10.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Manacle Cuffs (11962) | 9.2 |  |  |  | 9.2 | 9.8 | 10.0 | guide |  |
| 32 | Ironweave Bracers (22313) | 4.1 |  |  |  | 4.1 | 8.6 | 2.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 33 | Shallow Bindings (275390) | 8.1 |  |  |  | 8.1 | 7.7 | 8.1 | guide |  |
| 50 | Netherfroth Cuffs (254063) | 2.4 |  |  |  | 2.4 | 3.0 | 2.9 | guide |  |

## hands (28 of 381 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Gloves (280451) | 19.1 |  |  | 9.8 | 28.9 | 37.9 | 26.2 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Gauntlets (226930) | 17.0 |  |  | 3.9 | 20.8 | 29.7 | 18.0 | top, guide |  |
| 3 | Inferno Gloves (18408) | 26.0 |  |  |  | 26.0 | 25.5 | 26.7 | top, guide |  |
| 4 | Manaflare Gloves (273905) | 17.4 |  |  |  | 17.4 | 25.5 | 15.0 | top |  |
| 5 | High Councillor's Gloves of Fiery Wrath (10140, suffix 1895) | 21.5 |  |  |  | 21.5 | 20.6 | 21.7 | top |  |
| 6 | Master's Gloves of Fiery Wrath (10251, suffix 1895) | 21.5 |  |  |  | 21.5 | 20.6 | 21.7 | top |  |
| 7 | Eternal Gloves of Fiery Wrath (14333, suffix 1895) | 21.5 |  |  |  | 21.5 | 20.6 | 21.7 | top |  |
| 8 | Sandworm Skin Gloves (20716) | 21.1 |  |  |  | 21.1 | 20.5 | 21.5 | top |  |
| 9 | Elegant Gloves of Fiery Wrath (10214, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 10 | Atal'ai Gloves of Fiery Wrath (10787, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 11 | Celestial Handwraps of Fiery Wrath (14314, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 12 | Resplendent Gauntlets of Fiery Wrath (14323, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 13 | Gloves of Flourishing Grace (278407) | 20.5 |  |  |  | 20.5 | 20.4 | 20.9 | top |  |
| 14 | Dreadmist Wraps (16705) | 7.2 |  |  | 4.4 | 11.6 | 20.7 | 8.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Hands of Power (13253) | 19.8 |  |  |  | 19.8 | 19.9 | 20.6 | top, guide |  |
| 16 | Compound Gloves (287018) | 11.9 |  |  |  | 11.9 | 19.6 | 8.1 | top |  |
| 17 | Councillor's Gloves of Fiery Wrath (10099, suffix 1892) | 18.6 |  |  |  | 18.6 | 17.8 | 18.8 | top |  |
| 18 | Bonecaster's Gloves of Fiery Wrath (14302, suffix 1892) | 18.6 |  |  |  | 18.6 | 17.8 | 18.8 | top |  |
| 19 | Fiery Gloves (254099) | 16.8 |  |  |  | 16.8 | 17.1 | 17.6 | top |  |
| 20 | Mystical Gloves of Fiery Wrath (10176, suffix 1891) | 17.2 |  |  |  | 17.2 | 16.5 | 17.3 | top |  |
| 21 | Duskwoven Gloves of Fiery Wrath (10062, suffix 1890) | 16.5 |  |  |  | 16.5 | 15.8 | 16.6 | top |  |
| 22 | Opulent Gloves of Fiery Wrath (14282, suffix 1890) | 16.5 |  |  |  | 16.5 | 15.8 | 16.6 | top |  |
| 23 | Arachnidian Gloves of Fiery Wrath (14294, suffix 1890) | 16.5 |  |  |  | 16.5 | 15.8 | 16.6 | top |  |
| 28 | Magister's Gloves (16684) | 9.8 |  |  | 4.4 | 14.2 | 15.4 | 15.3 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Devout Gloves (16692) | 7.5 |  |  | 4.4 | 11.9 | 13.0 | 12.8 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Ironweave Gloves (22304) | 7.9 |  |  |  | 7.9 | 8.3 | 8.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 53 | Shivery Handwraps (18693) | 4.1 |  |  |  | 4.1 | 5.1 | 4.9 | guide |  |
| 58 | Frothing Gloves (254097) | 3.5 |  |  |  | 3.5 | 4.4 | 4.2 | guide |  |

## waist (31 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 28.0 |  |  |  | 28.0 | 36.6 | 25.5 | top, current |  |
| 2 | Belt of the Archmage (18405) | 29.3 |  |  |  | 29.3 | 29.1 | 30.0 | top, guide |  |
| 3 | Highlander's Cloth Girdle (20047) | 22.3 |  |  | 3.1 | 25.4 | 24.8 | 25.4 | top |  |
| 4 | Webwoven Sash (278659) | 14.9 |  |  |  | 14.9 | 23.6 | 11.7 | top |  |
| 5 | Ban'thok Sash (11662) | 15.3 |  |  |  | 15.3 | 23.6 | 12.1 | top, guide |  |
| 6 | Magician's Cord (272393) | 20.4 |  |  |  | 20.4 | 21.1 | 21.7 | top, guide |  |
| 7 | Master's Belt of Fiery Wrath (10255, suffix 1895) | 21.5 |  |  |  | 21.5 | 20.6 | 21.7 | top |  |
| 8 | Eternal Cord of Fiery Wrath (14337, suffix 1895) | 21.5 |  |  |  | 21.5 | 20.6 | 21.7 | top |  |
| 9 | Sorcerer's Belt (226934) | 16.8 |  |  | 3.9 | 20.6 | 20.9 | 21.5 | top, guide |  |
| 10 | High Councillor's Sash of Fiery Wrath (10144, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 11 | Elegant Belt of Fiery Wrath (10216, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 12 | Resplendent Belt of Fiery Wrath (14327, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 13 | Belt of Restorative Gales (278272) | 18.6 |  |  |  | 18.6 | 19.4 | 19.7 | top |  |
| 14 | Bonecaster's Belt of Fiery Wrath (14304, suffix 1892) | 18.6 |  |  |  | 18.6 | 17.8 | 18.8 | top |  |
| 15 | Celestial Belt of Fiery Wrath (14309, suffix 1892) | 18.6 |  |  |  | 18.6 | 17.8 | 18.8 | top |  |
| 16 | Highlander's Cloth Girdle (20097) | 18.3 |  |  |  | 18.3 | 17.8 | 18.3 | top |  |
| 17 | Clutch of Andros (13956) | 8.9 |  |  |  | 8.9 | 18.1 | 6.1 | top |  |
| 18 | Dreadmist Belt (16702) | 12.6 |  |  | 4.4 | 17.0 | 17.8 | 18.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Magister's Belt (16685) | 12.4 |  |  | 4.4 | 16.8 | 17.7 | 18.0 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Cincture of Possession (278428) | 16.8 |  |  |  | 16.8 | 17.0 | 17.6 | top |  |
| 21 | Councillor's Sash of Fiery Wrath (10103, suffix 1891) | 17.2 |  |  |  | 17.2 | 16.5 | 17.3 | top |  |
| 22 | Mystical Belt of Fiery Wrath (10180, suffix 1891) | 17.2 |  |  |  | 17.2 | 16.5 | 17.3 | top |  |
| 23 | Dustfeather Sash (12589) | 16.1 |  |  |  | 16.1 | 16.6 | 17.1 | top |  |
| 24 | Fiery Waistcord (254085) | 16.0 |  |  |  | 16.0 | 16.0 | 16.6 | guide |  |
| 26 | Arachnidian Girdle of Fiery Wrath (14289, suffix 1890) | 16.5 |  |  |  | 16.5 | 15.8 | 16.6 | top |  |
| 29 | Devout Belt (16696) | 8.9 |  |  | 4.4 | 13.3 | 14.7 | 14.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Sash of the Burning Heart (11807) | 13.4 |  |  |  | 13.4 | 13.9 | 14.2 | guide |  |
| 31 | Thuzadin Sash (18740) | 12.7 |  |  |  | 12.7 | 13.5 | 13.7 | guide |  |
| 37 | Oddly Magical Belt (18475) | 11.7 |  |  |  | 11.7 | 11.2 | 11.8 | guide |  |
| 45 | Ironweave Belt (22306) | 7.9 |  |  |  | 7.9 | 8.3 | 8.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 58 | Frothing Waistcord (254083) | 2.7 |  |  |  | 2.7 | 3.2 | 3.2 | guide |  |

## legs (28 of 420 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Pants (280453) | 29.6 |  |  | 9.8 | 39.4 | 40.0 | 40.9 | top, guide: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Wildweave Pants (278389) | 29.0 |  |  |  | 29.0 | 37.6 | 26.6 | top, current |  |
| 3 | Sorcerer's Leggings (226933) | 22.8 |  |  | 3.9 | 26.6 | 35.5 | 24.0 | top, guide |  |
| 4 | Moonscribe Trousers (278520) | 28.0 |  |  |  | 28.0 | 29.4 | 30.0 | top |  |
| 5 | Manaflare Pants (273904) | 28.6 |  |  |  | 28.6 | 29.0 | 29.9 | top |  |
| 6 | Master's Leggings of Fiery Wrath (10252, suffix 1903) | 29.3 |  |  |  | 29.3 | 28.1 | 29.6 | top |  |
| 7 | High Councillor's Pants of Fiery Wrath (10141, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 8 | Elegant Leggings of Fiery Wrath (10217, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 9 | Eternal Sarong of Fiery Wrath (14334, suffix 1902) | 28.6 |  |  |  | 28.6 | 27.4 | 28.9 | top |  |
| 10 | Sentinel's Silk Leggings (22752) | 26.3 |  |  |  | 26.3 | 26.9 | 27.6 | top |  |
| 11 | Dreadspun Legwraps (278934) | 27.1 |  |  |  | 27.1 | 26.8 | 27.3 | top |  |
| 12 | Magister's Leggings (16687) | 14.0 |  |  | 4.4 | 18.4 | 27.2 | 16.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Councillor's Pants of Fiery Wrath (10101, suffix 1900) | 26.5 |  |  |  | 26.5 | 25.4 | 26.7 | top |  |
| 14 | Celestial Kilt of Fiery Wrath (14315, suffix 1900) | 26.5 |  |  |  | 26.5 | 25.4 | 26.7 | top |  |
| 15 | Resplendent Sarong of Fiery Wrath (14324, suffix 1900) | 26.5 |  |  |  | 26.5 | 25.4 | 26.7 | top |  |
| 16 | Skyshroud Leggings (13170) | 25.2 |  |  |  | 25.2 | 24.9 | 26.0 | top, guide |  |
| 17 | Mystical Leggings of Fiery Wrath (10177, suffix 1899) | 25.8 |  |  |  | 25.8 | 24.7 | 26.0 | top |  |
| 18 | Arachnidian Legguards of Fiery Wrath (14295, suffix 1899) | 25.8 |  |  |  | 25.8 | 24.7 | 26.0 | top |  |
| 19 | Bonecaster's Sarong of Fiery Wrath (14305, suffix 1899) | 25.8 |  |  |  | 25.8 | 24.7 | 26.0 | top |  |
| 20 | Duskwoven Pants of Fiery Wrath (10064, suffix 1897) | 23.6 |  |  |  | 23.6 | 22.6 | 23.8 | top |  |
| 21 | Opulent Leggings of Fiery Wrath (14283, suffix 1897) | 23.6 |  |  |  | 23.6 | 22.6 | 23.8 | top |  |
| 26 | Spiritshroud Leggings (12965) | 19.3 |  |  |  | 19.3 | 20.2 | 20.6 | guide |  |
| 28 | The Postmaster's Trousers (13389) | 15.9 |  |  | 2.3 | 18.2 | 19.6 | 19.7 | set partner |  |
| 29 | Dreadmist Leggings (16699) | 14.0 |  |  | 4.4 | 18.3 | 19.6 | 19.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Leggings of Curation (280025) | 17.8 |  |  |  | 17.8 | 17.3 | 18.7 | guide |  |
| 33 | Devout Skirt (16694) | 11.4 |  |  | 4.4 | 15.8 | 17.3 | 17.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Ironweave Pants (22303) | 7.8 |  |  |  | 7.8 | 16.8 | 4.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 38 | Necropile Leggings (14632) | 11.5 |  |  | 4.0 | 15.5 | 16.8 | 16.7 | set partner |  |

## feet (31 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 23.0 |  |  | 9.8 | 32.8 | 32.6 | 33.6 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Sandals (226931) | 20.4 |  |  | 3.9 | 24.3 | 25.0 | 25.5 | top, guide |  |
| 3 | Manaflare Boots (273907) | 21.3 |  |  |  | 21.3 | 21.1 | 22.0 | top |  |
| 4 | Master's Boots of Fiery Wrath (10247, suffix 1895) | 21.5 |  |  |  | 21.5 | 20.6 | 21.7 | top |  |
| 5 | Fire Striders (13369) | 21.1 |  |  |  | 21.1 | 20.4 | 21.4 | top, guide |  |
| 6 | High Councillor's Boots of Fiery Wrath (10137, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 7 | Eternal Boots of Fiery Wrath (14329, suffix 1894) | 20.8 |  |  |  | 20.8 | 19.9 | 20.9 | top |  |
| 8 | Kayser's Boots of Precision (22231) | 11.6 |  |  |  | 11.6 | 20.6 | 8.7 | top, guide |  |
| 9 | Elegant Boots of Fiery Wrath (10211, suffix 1893) | 19.3 |  |  |  | 19.3 | 18.5 | 19.5 | top |  |
| 10 | Celestial Slippers of Fiery Wrath (14310, suffix 1893) | 19.3 |  |  |  | 19.3 | 18.5 | 19.5 | top |  |
| 11 | Resplendent Boots of Fiery Wrath (14319, suffix 1893) | 19.3 |  |  |  | 19.3 | 18.5 | 19.5 | top |  |
| 12 | Councillor's Boots of Fiery Wrath (10095, suffix 1892) | 18.6 |  |  |  | 18.6 | 17.8 | 18.8 | top |  |
| 13 | Omnicast Boots (11822) | 17.9 |  |  |  | 17.9 | 17.9 | 18.6 | top, guide |  |
| 14 | Dragonrider Boots (18102) | 17.5 |  |  |  | 17.5 | 17.8 | 18.4 | top, guide |  |
| 15 | Necropile Boots (14631) | 12.8 |  |  | 4.0 | 16.8 | 17.3 | 17.6 | top |  |
| 16 | Fiery Sandals (254111) | 16.7 |  |  |  | 16.7 | 16.6 | 17.3 | top, guide |  |
| 17 | Mystical Boots of Fiery Wrath (10179, suffix 1891) | 17.2 |  |  |  | 17.2 | 16.5 | 17.3 | top |  |
| 18 | Bonecaster's Boots of Fiery Wrath (14299, suffix 1891) | 17.2 |  |  |  | 17.2 | 16.5 | 17.3 | top |  |
| 19 | Venomspew Footpads (275606) | 16.6 |  |  |  | 16.6 | 16.3 | 16.9 | top |  |
| 20 | Magister's Boots (16682) | 11.3 |  |  | 4.4 | 15.7 | 16.8 | 16.7 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Footwraps of Serenity (278455) | 16.7 |  |  |  | 16.7 | 16.6 | 16.7 | top |  |
| 24 | Arachnidian Footpads of Fiery Wrath (14290, suffix 1890) | 16.5 |  |  |  | 16.5 | 15.8 | 16.6 | top |  |
| 26 | Ironweave Boots (22311) | 6.8 |  |  |  | 6.8 | 15.5 | 3.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 28 | Highlander's Cloth Boots (20054) | 10.9 |  |  | 3.1 | 14.1 | 14.1 | 14.6 | set partner |  |
| 29 | The Postmaster's Treads (13391) | 11.0 |  |  | 2.3 | 13.4 | 14.2 | 14.3 | set partner |  |
| 30 | Dreadmist Sandals (16704) | 9.1 |  |  | 4.4 | 13.5 | 14.1 | 14.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Devout Sandals (16691) | 6.8 |  |  | 4.4 | 11.1 | 12.3 | 12.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 52 | Stormcloth Boots (10039) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | unvalued: set not in the sim |  |
| 60 | Riptide Shoes (18307) | 2.8 |  |  |  | 2.8 | 3.3 | 3.3 | guide |  |
| 61 | Frothing Sandals (254109) | 2.7 |  |  |  | 2.7 | 3.2 | 3.2 | guide |  |
| 68 | Rime-encrusted Boots (279268) | 1.5 |  |  |  | 1.5 | 2.2 | 1.9 | guide |  |

## finger (30 of 629 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Band of the Bound Wyrm (278395) | 14.8 |  |  |  | 14.8 | 24.1 | 10.3 | top, current | yes |
| 2 | Warden's Signet of Brilliance (275982) | 22.8 |  |  |  | 22.8 | 21.8 | 22.6 | top, current | yes |
| 3 | Channeler's Ring (272406) | 14.2 |  |  |  | 14.2 | 22.8 | 11.1 | top, guide |  |
| 4 | Don Julio's Band (19325) | 14.2 |  |  |  | 14.2 | 21.8 | 10.1 | top |  |
| 5 | Watcher's Signet of Brilliance (275977) | 21.4 |  |  |  | 21.4 | 20.4 | 21.1 | top |  |
| 6 | Rune Band of Wizardry (22339) | 13.3 |  |  |  | 13.3 | 21.0 | 9.6 | top, guide |  |
| 7 | Flaming Band of Intellect (12926, suffix 176) | 19.9 |  |  |  | 19.9 | 19.7 | 20.5 | top, guide |  |
| 8 | Songstone of Ironforge (12543) | 18.3 |  |  |  | 18.3 | 18.0 | 18.9 | top, guide |  |
| 9 | Dragonslayer's Signet (18403) | 18.5 |  |  |  | 18.5 | 18.4 | 18.8 | top |  |
| 10 | Don Rodrigo's Band (21563) | 18.6 |  |  |  | 18.6 | 17.8 | 18.3 | top |  |
| 11 | Don Mauricio's Band of Domination (22433) | 18.5 |  |  |  | 18.5 | 17.6 | 18.2 | top, guide |  |
| 12 | Gloomrunner's Ring (278426) | 5.7 |  |  |  | 5.7 | 17.9 | 0.0 | top |  |
| 13 | Tracker's Signet of Brilliance (275973) | 17.7 |  |  |  | 17.7 | 16.9 | 17.4 | top |  |
| 14 | Ring of Demonic Guile (18314) | 7.5 |  |  |  | 7.5 | 16.3 | 4.6 | top, guide |  |
| 15 | Initiate's Signet of Brilliance (275969) | 16.3 |  |  |  | 16.3 | 15.5 | 16.0 | top |  |
| 16 | Maiden's Circle (13001) | 15.5 |  |  |  | 15.5 | 15.5 | 16.1 | top, guide |  |
| 17 | Jereman's Bauble (275738) | 14.4 |  |  |  | 14.4 | 14.8 | 15.2 | top, guide |  |
| 18 | Band of the Damned (276073) | 14.3 |  |  |  | 14.3 | 14.7 | 15.1 | top, guide |  |
| 19 | Venomvessel Ring (280015) | 4.8 |  |  |  | 4.8 | 14.1 | 0.8 | top |  |
| 20 | Ring of Violet Diamonds (278921) | 13.9 |  |  |  | 13.9 | 13.3 | 14.0 | top |  |
| 21 | The Postmaster's Seal (13392) | 11.1 |  |  | 2.3 | 13.5 | 13.7 | 13.9 | top, guide |  |
| 22 | Amalgam's Band (22326) | 12.7 |  |  |  | 12.7 | 12.7 | 13.0 | top |  |
| 23 | Ring of Feral Hunger (279512) | 12.2 |  |  |  | 12.2 | 12.4 | 12.8 | top |  |
| 24 | Loop of Lingering Echoes (278433) | 12.6 |  |  |  | 12.6 | 12.5 | 12.6 | top |  |
| 25 | Votive Ring (278519) | 11.5 |  |  |  | 11.5 | 12.1 | 12.3 | top |  |
| 26 | Blood of the Martyr (17045) | 11.5 |  |  |  | 11.5 | 11.7 | 12.1 | top |  |
| 27 | Deep Rooted Ring (19109) | 11.5 |  |  |  | 11.5 | 11.7 | 12.1 | top |  |
| 72 | Signet of the Soulless Rider (284102) | 2.5 |  |  |  | 2.5 | 6.9 | 0.8 | unvalued: set not in the sim |  |
| 121 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 160 | Band of the Better Half (284716) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## trinket (60 of 118 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Blackhand's Breadth (13965) | 10.4 | 10.5 |  |  | 20.9 | 20.4 | 20.5 | top |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, current | yes |
| 3 | Eye of the Beast (13968) | 10.4 | 4.1 |  |  | 14.5 | 14.0 | 14.1 | top, guide |  |
| 4 | Prism of Duality (278304) | 4.6 |  |  |  | 4.6 | 14.3 | 0.0 | top |  |
| 5 | Weakness Analyzer (272438) | 13.2 | 0.5 |  |  | 13.7 | 13.1 | 13.8 | top, current | yes |
| 6 | Smolderweb's Eye (13213) | 3.8 |  |  |  | 3.8 | 11.9 | 0.0 | top, guide |  |
| 7 | Briarwood Reed (12930) | 11.0 |  |  |  | 11.0 | 10.5 | 11.1 | top, guide |  |
| 8 | Cleansed Vilebranch Icon (270276) | 11.1 |  |  |  | 11.1 | 10.6 | 10.9 | top, guide |  |
| 9 | Everlook Delivery Bot (274760) | 0.0 | 8.5 |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 10 | Cleansed Vilebranch Medallion (270275) | 2.7 |  |  |  | 2.7 | 8.3 | 0.0 | top, guide |  |
| 11 | Zarla's Snack Pouch (276744) | 8.1 |  |  |  | 8.1 | 7.7 | 8.1 | top, guide |  |
| 12 | Barov Peasant Caller (14023) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 13 | Everlook Pathcarver (274759) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 14 | Draconic Infused Emblem (22268) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | top |  |
| 15 | Smokey's Lighter (13171) | 0.0 | 7.1 |  |  | 7.1 | 7.1 | 7.1 | top |  |
| 16 | Cannonball Runner (13382) | 1.9 |  |  |  | 1.9 | 6.0 | 0.0 | top, unvalued: unmodelled use |  |
| 17 | Infernal Lasso (219345) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top, guide: unmodelled use |  |
| 18 | Serenity Field (272439) | 5.1 | 0.0 |  |  | 5.1 | 4.9 | 5.2 | top |  |
| 19 | Uther's Strength (11302) | 4.4 |  |  |  | 4.4 | 4.2 | 4.4 | top |  |
| 20 | Second Wind (11819) | 3.7 | 0.3 |  |  | 3.9 | 3.8 | 4.0 | top |  |
| 21 | Linken's Boomerang (11905) | 0.0 | 3.7 |  |  | 3.7 | 3.7 | 3.7 | top |  |
| 22 | Shard of the Scale (17064) | 2.4 |  |  |  | 2.4 | 2.8 | 3.5 | top |  |
| 23 | Burst of Knowledge (11832) | 1.9 | 0.3 |  |  | 2.2 | 2.5 | 3.1 | top |  |
| 25 | Mindtap Talisman (18371) | 1.4 |  |  |  | 1.4 | 1.7 | 2.1 | top |  |
| 32 | Ankh of Life (1713) | 0.8 |  |  |  | 0.8 | 1.3 | 1.0 | unvalued: unmodelled use |  |
| 35 | Thunderbrew's Boot Flask (744) | 0.5 |  |  |  | 0.5 | 0.9 | 0.7 | unvalued: unmodelled use |  |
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

## mainhand (37 of 626 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Elemental Mage Staff (944) | 93.4 |  |  |  | 93.4 | 91.1 | 95.5 | top, top two-hand, current | yes |
| 2 | Ironbark Staff (20069) | 89.3 |  |  |  | 89.3 | 86.4 | 89.9 | top, top two-hand |  |
| 3 | Eventide Blade (278221) | 79.2 |  |  |  | 79.2 | 75.8 | 79.5 | top, top one-hand |  |
| 4 | Dream's Divide (279513) | 72.3 |  |  |  | 72.3 | 78.0 | 69.5 | top, top one-hand |  |
| 5 | Astralthorn Dagger (278454) | 77.0 |  |  |  | 77.0 | 73.8 | 77.7 | top, top one-hand |  |
| 6 | Soulrip Staff (278229) | 74.9 |  |  |  | 74.9 | 74.1 | 76.9 | top, top two-hand |  |
| 7 | Sageclaw (20070) | 74.8 |  |  |  | 74.8 | 71.6 | 75.0 | top, top one-hand |  |
| 8 | Headmaster's Charge (13937) | 67.2 | 4.0 |  |  | 71.3 | 69.3 | 72.2 | top, top two-hand |  |
| 9 | Nanaya's Control Spire (280023) | 69.4 |  |  |  | 69.4 | 68.0 | 71.7 | top, top two-hand |  |
| 10 | Staff of Sorrow (280082) | 59.5 |  |  |  | 59.5 | 71.3 | 55.4 | top, top two-hand |  |
| 11 | Rod of the Ogre Magi (18534) | 69.2 |  |  |  | 69.2 | 68.0 | 70.6 | top, top two-hand |  |
| 12 | Stoneflower Staff (18353) | 68.1 |  |  |  | 68.1 | 66.8 | 69.5 | top, top two-hand |  |
| 13 | Lord Valthalak's Staff of Command (22335) | 62.2 |  |  |  | 62.2 | 69.2 | 59.9 | top, top two-hand |  |
| 14 | Wit's Edge (276632) | 63.5 |  |  |  | 63.5 | 61.0 | 64.2 | top, top one-hand |  |
| 15 | Crackling Staff (19102) | 60.9 |  |  |  | 60.9 | 60.0 | 62.7 | top, top two-hand |  |
| 16 | Witchblade (13964) | 61.4 |  |  |  | 61.4 | 59.4 | 62.4 | top, top one-hand, guide |  |
| 17 | Trindlehaven Staff (13161) | 59.4 |  |  |  | 59.4 | 58.8 | 61.8 | top, top two-hand |  |
| 18 | Flarethorn (22266) | 59.3 |  |  |  | 59.3 | 57.2 | 60.1 | top, top one-hand, guide |  |
| 19 | Grove Subjugator's Blade (287034) | 59.5 |  |  |  | 59.5 | 56.5 | 59.4 | top, top one-hand, guide |  |
| 20 | Kindling Stave (11750) | 57.6 |  |  |  | 57.6 | 55.9 | 58.2 | top |  |
| 21 | Clever Expeditionary's Spellblade (271928) | 56.0 |  |  |  | 56.0 | 54.6 | 57.1 | top one-hand, top |  |
| 25 | Inventor's Focal Sword (17719) | 54.3 |  |  |  | 54.3 | 52.0 | 54.4 | top one-hand |  |
| 27 | Mind Carver (18396) | 52.7 |  |  |  | 52.7 | 50.5 | 53.2 | guide |  |
| 28 | Blade of Necromancy (22332) | 52.7 |  |  |  | 52.7 | 50.5 | 53.2 | guide |  |
| 29 | Spire of the Stoneshaper (12532) | 51.4 |  |  |  | 51.4 | 50.4 | 52.7 | unvalued: unmodelled use |  |
| 31 | Arbiter's Blade (11784) | 47.9 |  |  |  | 47.9 | 52.0 | 45.9 | top one-hand, guide |  |
| 82 | Ironwood Blade (279259) | 3.8 |  |  |  | 3.8 | 11.9 | 0.0 | guide |  |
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

## offhand (26 of 569 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of Fiery Arcana (19311) | 26.5 |  |  |  | 26.5 | 25.4 | 26.7 | top, guide |  |
| 2 | Therazane's Touch (19315) | 21.2 |  |  |  | 21.2 | 20.3 | 21.4 | top |  |
| 3 | Ancient Cornerstone Grimoire (17067) | 18.9 |  |  |  | 18.9 | 19.3 | 19.9 | top, unvalued: unmodelled use |  |
| 4 | Scepter of Interminable Focus (22329) | 15.0 |  |  |  | 15.0 | 19.3 | 13.3 | top |  |
| 5 | Obsidian Bauble (18316) | 18.6 |  |  |  | 18.6 | 18.4 | 19.0 | top, guide |  |
| 6 | High Councillor's Scepter of Fiery Wrath (15941, suffix 1890) | 16.5 |  |  |  | 16.5 | 15.8 | 16.6 | top |  |
| 7 | Master's Rod of Fiery Wrath (15942, suffix 1890) | 16.5 |  |  |  | 16.5 | 15.8 | 16.6 | top |  |
| 8 | Eternal Rod of Fiery Wrath (15989, suffix 1890) | 16.5 |  |  |  | 16.5 | 15.8 | 16.6 | top |  |
| 9 | Tome of the Lost (22253) | 15.1 |  |  |  | 15.1 | 14.9 | 15.5 | top, guide |  |
| 10 | Spirit of Aquementas (11904) | 15.4 |  |  |  | 15.4 | 14.7 | 15.5 | top, guide |  |
| 11 | Drakestone of Fiery Wrath (10796, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 12 | Mystical Orb of Fiery Wrath (15938, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 13 | Councillor's Scepter of Fiery Wrath (15939, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 14 | Elegant Scepter of Fiery Wrath (15940, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 15 | Bonecaster's Star of Fiery Wrath (15986, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 16 | Astral Orb of Fiery Wrath (15987, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 17 | Resplendent Orb of Fiery Wrath (15988, suffix 1889) | 15.0 |  |  |  | 15.0 | 14.4 | 15.2 | top |  |
| 18 | Duskwoven Branch of Fiery Wrath (15936, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 19 | Opulent Scepter of Fiery Wrath (15984, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 20 | Arachnidian Branch of Fiery Wrath (15985, suffix 1888) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 21 | Abjurer's Crystal of Fiery Wrath (9944, suffix 1887) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 34 | Penelope's Rose (15805) | 8.8 |  |  |  | 8.8 | 9.6 | 9.6 | guide |  |
| 44 | Book of the Dead (13353) | 4.7 |  |  |  | 4.7 | 6.0 | 5.7 | unvalued: unmodelled use |  |
| 55 | Lapidis Tankard of Tidesippe (4696) | 2.4 |  |  |  | 2.4 | 3.3 | 3.0 | unvalued: unmodelled use |  |
| 56 | Tome of the Ice Lord (19310) | 2.7 |  |  |  | 2.7 | 3.1 | 3.1 | guide |  |
| 70 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (22 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 11.4 |  |  |  | 11.4 | 11.4 | 11.9 | top |  |
| 2 | Sorrow's Reflection (278667) | 10.3 |  |  |  | 10.3 | 9.9 | 10.2 | top |  |
| 3 | Bonecreeper Stylus (13938) | 9.4 |  |  |  | 9.4 | 9.3 | 9.7 | top, guide |  |
| 4 | Pyric Caduceus (11748) | 9.5 |  |  |  | 9.5 | 9.2 | 9.6 | top |  |
| 5 | Lunar Wand of Fiery Wrath (15283, suffix 1883) | 9.3 |  |  |  | 9.3 | 8.9 | 9.4 | top |  |
| 6 | Oblivion's Touch (18761) | 8.5 |  |  |  | 8.5 | 8.6 | 8.9 | top, guide |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 8.1 |  |  |  | 8.1 | 7.7 | 8.1 | top, current |  |
| 8 | Glowstar Rod of Fiery Wrath (15281, suffix 1882) | 7.9 |  |  |  | 7.9 | 7.5 | 7.9 | top |  |
| 9 | Dragon Finger of Fiery Wrath (15282, suffix 1882) | 7.9 |  |  |  | 7.9 | 7.5 | 7.9 | top |  |
| 10 | Felflick's Fire Flicker (275837) | 7.5 |  |  |  | 7.5 | 7.2 | 7.6 | top |  |
| 11 | Ivory Wand of Fiery Wrath (15279, suffix 1881) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top |  |
| 12 | Wizard's Hand of Fiery Wrath (15280, suffix 1881) | 7.2 |  |  |  | 7.2 | 6.9 | 7.2 | top |  |
| 13 | Lethtendris's Wand (18301) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | top |  |
| 14 | Greater Eternal Wand (249237) | 6.6 |  |  |  | 6.6 | 6.3 | 6.6 | top |  |
| 15 | Tidesong Wand (276735) | 6.3 |  |  |  | 6.3 | 6.3 | 6.3 | top |  |
| 16 | Satyr's Touch (287036) | 1.9 |  |  |  | 1.9 | 6.0 | 0.0 | top |  |
| 17 | Lesser Eternal Wand (249232) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top |  |
| 18 | Sparklance Wand (280031) | 5.5 |  |  |  | 5.5 | 5.4 | 5.4 | top |  |
| 19 | Torch of Light (279246) | 5.1 |  |  |  | 5.1 | 5.4 | 5.4 | top, guide |  |
| 20 | Wand of Pale Light (278305) | 5.1 |  |  |  | 5.1 | 4.9 | 5.2 | top |  |
| 21 | Wand of Eternal Light (22254) | 4.3 |  |  |  | 4.3 | 4.6 | 4.8 | top |  |
| 29 | Wand of Biting Cold (19108) | 0.3 |  |  |  | 0.3 | 0.2 | 0.3 | guide |  |


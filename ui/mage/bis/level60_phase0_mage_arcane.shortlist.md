# Shortlist: mage_arcane

Made 2026-12-06 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `d6d09ac06f0c0b677df8`, in 16s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 12.5% (below 16% spell hit).

Final set: spell hit 12.0% (below 16% spell hit).

Weights per point (the six largest):

- current: Hit 8.9280, Crit 5.7029, SpellPenetration 1.3270, SpellPower 0.5776, SpellDamage 0.5776, Intellect 0.5263
- below 16% spell hit: Hit 8.9643, Crit 5.4866, SpellPenetration 1.3299, SpellPower 0.5807, SpellDamage 0.5807, Intellect 0.5410
- above 16% spell hit: Crit 5.4681, SpellPenetration 1.3753, SpellPower 0.6005, SpellDamage 0.6005, Intellect 0.5263, ArcanePower 0.5034

## head (26 of 411 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Crown (226935) | 35.0 |  |  | 3.0 | 38.0 | 38.2 | 38.3 | top, current | yes |
| 2 | Spellweaver's Turban (22267) | 29.2 |  |  |  | 29.2 | 29.7 | 20.6 | top, guide |  |
| 3 | Magister's Crown (16686) | 22.1 |  |  | 3.5 | 25.6 | 26.1 | 25.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | The Postmaster's Band (13390) | 22.8 |  |  | 2.6 | 25.3 | 26.0 | 25.3 | top, guide |  |
| 5 | Dreadmist Mask (16698) | 21.3 |  |  | 3.5 | 24.8 | 25.5 | 24.7 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Starfire Tiara (12604) | 24.1 |  |  |  | 24.1 | 24.5 | 24.5 | top |  |
| 7 | Crimson Felt Hat (18727) | 23.5 |  |  |  | 23.5 | 24.0 | 23.9 | top, guide |  |
| 8 | Chief Architect's Monocle (11839) | 21.8 |  |  |  | 21.8 | 22.3 | 12.8 | top |  |
| 9 | Devout Crown (16693) | 18.1 |  |  | 3.5 | 21.6 | 22.3 | 21.2 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Cap of the Scarlet Savant (12752) | 21.9 |  |  |  | 21.9 | 21.8 | 21.5 | top |  |
| 11 | Cowl of Dark Ambition (280072) | 20.6 |  |  |  | 20.6 | 20.8 | 21.0 | top, guide |  |
| 12 | Crown of the Ogre King (18526) | 20.5 |  |  |  | 20.5 | 20.8 | 20.0 | top |  |
| 13 | Eternal Crown of Arcane Wrath (14332, suffix 1827) | 19.8 |  |  |  | 19.8 | 19.9 | 20.6 | top |  |
| 14 | High Councillor's Circlet of Arcane Wrath (10139, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 15 | Master's Hat of Arcane Wrath (10250, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 16 | Celestial Crown of Arcane Wrath (14312, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 17 | Resplendent Circlet of Arcane Wrath (14322, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 18 | Runecloth Headband (13866) | 19.2 |  |  |  | 19.2 | 19.5 | 19.5 | top |  |
| 19 | Dreamweave Circlet (10041) | 18.5 |  |  |  | 18.5 | 19.0 | 18.6 | top |  |
| 20 | Elegant Circlet of Arcane Wrath (10219, suffix 1824) | 17.8 |  |  |  | 17.8 | 17.9 | 18.6 | top |  |
| 21 | Bonecaster's Crown of Arcane Wrath (14307, suffix 1824) | 17.8 |  |  |  | 17.8 | 17.9 | 18.6 | top |  |
| 22 | Bad Hat (260212) | 17.5 |  |  |  | 17.5 | 18.2 | 17.2 | top |  |
| 33 | Ironweave Cowl (22302) | 14.2 |  |  |  | 14.2 | 14.5 | 14.5 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 40 | Mooncloth Circlet (14140) | 11.2 |  |  |  | 11.2 | 11.6 | 11.1 | guide |  |
| 55 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (25 of 371 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Nacreous Shell Necklace (22403) | 18.3 |  |  |  | 18.3 | 18.5 | 9.6 | top, guide | yes |
| 2 | Lady Maye's Pendant (14558) | 16.4 |  |  |  | 16.4 | 16.7 | 16.6 | top, current |  |
| 3 | Star of Mystaria (12103) | 16.0 |  |  |  | 16.0 | 16.3 | 4.1 | top, guide |  |
| 4 | Jeweled Amulet of Cainwyn (1443) | 13.9 |  |  |  | 13.9 | 14.4 | 13.7 | top |  |
| 5 | Beads of Ogre Mojo (22149) | 13.8 |  |  |  | 13.8 | 14.0 | 14.1 | top, guide |  |
| 6 | Orb of the Darkmoon (19426) | 13.5 |  |  |  | 13.5 | 13.7 | 13.7 | top, guide |  |
| 7 | Demon Worshipper's Necklace (287035) | 13.2 |  |  |  | 13.2 | 13.4 | 13.4 | top |  |
| 8 | Archlight Talisman (15856) | 12.2 |  |  |  | 12.2 | 12.4 | 12.5 | top |  |
| 9 | Museum Keeper's Chain (281636) | 11.6 |  |  |  | 11.6 | 11.8 | 11.9 | top |  |
| 10 | Horn of Ve'han (275736) | 11.6 |  |  |  | 11.6 | 11.7 | 0.0 | top |  |
| 11 | Prismatic Pendant of the Elder (12048, suffix 990397) | 10.4 |  |  |  | 10.4 | 10.8 | 10.3 | top |  |
| 12 | Tempest Talisman (18317) | 10.6 |  |  |  | 10.6 | 10.6 | 10.2 | top |  |
| 13 | Elder Magus Pendant (18397) | 10.0 |  |  |  | 10.0 | 10.3 | 9.9 | top |  |
| 14 | Pebble of Kajaro (19599) | 9.9 |  |  |  | 9.9 | 10.2 | 9.8 | top |  |
| 15 | Vermilion Necklace of the Elder (12027, suffix 990406) | 9.8 |  |  |  | 9.8 | 10.1 | 9.7 | top |  |
| 16 | Granite Necklace of the Elder (12036, suffix 990406) | 9.8 |  |  |  | 9.8 | 10.1 | 9.7 | top |  |
| 17 | Jungle Necklace of the Elder (12046, suffix 990406) | 9.8 |  |  |  | 9.8 | 10.1 | 9.7 | top |  |
| 18 | High Order Pendant (281286) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 19 | Illegible Dogtags (274384) | 9.6 |  |  |  | 9.6 | 9.7 | 9.9 | top |  |
| 20 | Everstaring Abomination Eye (284097) | 9.5 |  |  |  | 9.5 | 9.7 | 0.4 | top |  |
| 21 | Tooth of Gnarr (13141) | 9.2 |  |  |  | 9.2 | 9.5 | 8.8 | top |  |
| 22 | Pebble of Kajaro (19598) | 9.3 |  |  |  | 9.3 | 9.5 | 9.5 | top |  |
| 24 | Emberfury Talisman (12929) | 9.2 |  |  |  | 9.2 | 9.0 | 9.1 | top |  |
| 59 | Lei of Lilies (1315) | 1.4 |  |  |  | 1.4 | 1.8 | 0.9 | unvalued: unmodelled use |  |
| 60 | Lady Alizabeth's Pendant (13002) | 1.4 |  |  |  | 1.4 | 1.8 | 0.9 | guide |  |

## shoulder (23 of 362 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 29.2 |  |  |  | 29.2 | 29.3 | 29.6 | top, current | yes |
| 2 | Mantle of the Timbermaw (19050) | 22.4 |  |  |  | 22.4 | 22.4 | 22.5 | top, guide |  |
| 3 | Theramore Shoulderpads (271953) | 21.1 |  |  |  | 21.1 | 21.6 | 21.4 | top |  |
| 4 | Sorcerer's Mantle (226936) | 18.2 |  |  | 3.0 | 21.1 | 21.2 | 21.1 | top, guide |  |
| 5 | Soulstealer Mantle (13374) | 20.5 |  |  |  | 20.5 | 20.9 | 11.6 | top, guide |  |
| 6 | Burial Shawl (18681) | 20.0 |  |  |  | 20.0 | 20.3 | 20.4 | top, guide |  |
| 7 | Magister's Mantle (16689) | 16.2 |  |  | 3.5 | 19.7 | 20.0 | 19.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Shroud of the Nathrezim (18720) | 18.9 |  |  |  | 18.9 | 19.1 | 18.6 | top, guide |  |
| 9 | Sunderseer Mantle (13185) | 18.6 |  |  |  | 18.6 | 19.1 | 18.5 | top, guide |  |
| 10 | Highlander's Epaulets (20061) | 16.6 |  |  | 1.9 | 18.5 | 19.0 | 18.1 | top |  |
| 11 | Thuzadin Mantle (22412) | 18.1 |  |  |  | 18.1 | 18.4 | 18.5 | top, guide |  |
| 12 | Devout Mantle (16695) | 14.2 |  |  | 3.5 | 17.7 | 18.2 | 17.4 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Dreadmist Mantle (16701) | 14.2 |  |  | 3.5 | 17.7 | 18.0 | 18.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Rotgrip Mantle (17732) | 17.0 |  |  |  | 17.0 | 17.3 | 17.3 | top, guide |  |
| 15 | Elder Wizard's Mantle (13013) | 16.9 |  |  |  | 16.9 | 17.2 | 17.1 | top |  |
| 16 | Necropile Mantle (14633) | 11.8 |  |  | 4.1 | 16.0 | 16.4 | 15.8 | top |  |
| 17 | Kentic Amice (11624) | 15.5 |  |  |  | 15.5 | 15.9 | 15.6 | top |  |
| 18 | Argent Shoulders (19059) | 15.1 |  |  |  | 15.1 | 15.3 | 15.4 | top, guide |  |
| 19 | Runecloth Shoulders (13867) | 14.8 |  |  |  | 14.8 | 15.1 | 15.1 | top, guide |  |
| 20 | High Councillor's Mantle of Arcane Wrath (10142, suffix 1819) | 14.5 |  |  |  | 14.5 | 14.5 | 15.1 | top |  |
| 23 | Eternal Spaulders of Arcane Wrath (14335, suffix 1819) | 14.5 |  |  |  | 14.5 | 14.5 | 15.1 | top |  |
| 35 | Ironweave Mantle (22305) | 11.0 |  |  |  | 11.0 | 11.2 | 11.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 50 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (22 of 980 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 22.4 |  |  |  | 22.4 | 22.6 | 13.8 | top, current | yes |
| 2 | Hide of the Wild (18510) | 13.3 |  |  |  | 13.3 | 13.5 | 13.7 | top, guide |  |
| 3 | Shroud of the Exile (15421) | 12.9 |  |  |  | 12.9 | 13.2 | 12.9 | top, guide |  |
| 4 | Spritecaster Cape (11623) | 11.8 |  |  |  | 11.8 | 12.1 | 11.9 | top, guide |  |
| 5 | Cloak of the Cosmos (18389) | 11.4 |  |  |  | 11.4 | 11.6 | 11.6 | top |  |
| 6 | Royal Tribunal Cloak (13376) | 11.3 |  |  |  | 11.3 | 11.6 | 11.4 | top, guide |  |
| 7 | Archivist Cape of Arcane Wrath (13386, suffix 1813) | 10.8 |  |  |  | 10.8 | 11.1 | 10.6 | top |  |
| 8 | Heliotrope Cloak (18496) | 11.0 |  |  |  | 11.0 | 10.9 | 10.7 | top |  |
| 9 | Master's Cloak of Magic (10249, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 10 | Adventurer's Cape of Magic (10258, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 11 | Masterwork Cape of Magic (10267, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 12 | Supreme Cape of Magic (15437, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 13 | Shroud of Arcane Mastery (22330) | 10.6 |  |  |  | 10.6 | 10.7 | 10.8 | top |  |
| 14 | High Councillor's Cloak of Arcane Wrath (10138, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 15 | Mighty Cloak of Arcane Wrath (10148, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 16 | Mercurial Cloak of Arcane Wrath (10159, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 17 | Eternal Cloak of Arcane Wrath (14331, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 18 | Triumphant Cloak of Arcane Wrath (15681, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 19 | Amplifying Cloak (18350) | 10.0 |  |  |  | 10.0 | 10.4 | 9.8 | top, guide |  |
| 20 | Elegant Cloak of Arcane Wrath (10212, suffix 1812) | 9.6 |  |  |  | 9.6 | 9.7 | 10.1 | top |  |
| 22 | Engraved Cape of Arcane Wrath (10231, suffix 1812) | 9.6 |  |  |  | 9.6 | 9.7 | 10.1 | top |  |
| 123 | Horseman's Unyielding Shroud (284100) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## chest (26 of 893 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of the Archmage (14152) | 35.1 | 0.1 |  |  | 35.2 | 35.3 | 35.9 | top, guide |  |
| 2 | Sorcerer's Robes (226932) | 30.1 |  |  | 3.0 | 33.1 | 33.7 | 33.3 | top, current | yes |
| 3 | Alanna's Embrace (13314) | 30.4 |  |  |  | 30.4 | 30.8 | 31.2 | top, guide |  |
| 4 | Robes of Dark Summons (280057) | 28.2 |  |  |  | 28.2 | 28.3 | 12.6 | top, guide |  |
| 5 | Magister's Robes (16688) | 22.4 |  |  | 3.5 | 25.9 | 26.5 | 25.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | The Postmaster's Tunic (13388) | 21.9 |  |  | 2.6 | 24.4 | 25.0 | 24.5 | top |  |
| 7 | Robe of Everlasting Night (18385) | 22.9 |  |  |  | 22.9 | 23.3 | 23.3 | top, guide |  |
| 8 | Devout Robe (16690) | 18.1 |  |  | 3.5 | 21.6 | 22.3 | 21.2 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Robes of the Royal Crown (11924) | 20.3 |  |  |  | 20.3 | 20.8 | 20.5 | top, guide |  |
| 10 | Necropile Robe (14626) | 16.1 |  |  | 4.1 | 20.2 | 20.7 | 20.1 | top |  |
| 11 | High Councillor's Tunic of Arcane Wrath (10135, suffix 1827) | 19.8 |  |  |  | 19.8 | 19.9 | 20.6 | top |  |
| 12 | High Councillor's Robe of Arcane Wrath (10143, suffix 1827) | 19.8 |  |  |  | 19.8 | 19.9 | 20.6 | top |  |
| 13 | Master's Vest of Arcane Wrath (10246, suffix 1827) | 19.8 |  |  |  | 19.8 | 19.9 | 20.6 | top |  |
| 14 | Master's Robe of Arcane Wrath (10254, suffix 1827) | 19.8 |  |  |  | 19.8 | 19.9 | 20.6 | top |  |
| 15 | Eternal Chestguard of Arcane Wrath (14328, suffix 1827) | 19.8 |  |  |  | 19.8 | 19.9 | 20.6 | top |  |
| 16 | Eternal Wraps of Arcane Wrath (14336, suffix 1827) | 19.8 |  |  |  | 19.8 | 19.9 | 20.6 | top |  |
| 17 | Shaper's Robe (287037) | 19.7 |  |  |  | 19.7 | 20.3 | 19.6 | top |  |
| 18 | Elegant Robes of Arcane Wrath (10215, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 19 | Elegant Tunic of Arcane Wrath (10218, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 20 | Celestial Tunic of Arcane Wrath (14308, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 21 | Celestial Silk Robes of Arcane Wrath (14317, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 23 | Resplendent Robes of Arcane Wrath (14326, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 24 | Dreadmist Robe (16700) | 16.0 |  |  | 3.5 | 19.4 | 20.0 | 19.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Luxurious Smoking Jacket (276394) | 19.3 |  |  |  | 19.3 | 19.6 | 19.7 | top |  |
| 61 | Ironweave Robe (22301) | 11.9 |  |  |  | 11.9 | 12.1 | 12.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 92 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (22 of 332 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Bindings (226929) | 14.6 |  |  | 3.0 | 17.6 | 17.8 | 17.9 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19595) | 17.6 |  |  |  | 17.6 | 17.9 | 17.8 | top, guide |  |
| 3 | Dryad's Wrist Bindings (19596) | 15.3 |  |  |  | 15.3 | 15.6 | 15.5 | top |  |
| 4 | Necropile Cuffs (14629) | 9.6 |  |  | 4.1 | 13.8 | 14.0 | 13.7 | top |  |
| 5 | Magister's Bindings (16683) | 10.1 |  |  | 3.5 | 13.5 | 13.9 | 13.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 6 | Sublime Wristguards (18497) | 12.8 |  |  |  | 12.8 | 13.1 | 12.8 | top, guide |  |
| 7 | Dreadmist Bracers (16703) | 9.2 |  |  | 3.5 | 12.6 | 12.9 | 12.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Manacle Cuffs (11962) | 11.9 |  |  |  | 11.9 | 12.2 | 12.1 | top, guide |  |
| 9 | Runecloth Cuffs (254123) | 11.6 |  |  |  | 11.6 | 11.8 | 11.9 | top, guide |  |
| 10 | Devout Bracers (16697) | 7.5 |  |  | 3.5 | 10.9 | 11.3 | 10.7 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Funeral Cuffs (12626) | 10.8 |  |  |  | 10.8 | 11.1 | 11.0 | top |  |
| 12 | High Councillor's Bracers of Magic (10136, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 13 | Master's Bracers of Magic (10248, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 14 | Eternal Bindings of Magic (14330, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 15 | Nethershine Cuffs (254069) | 10.4 |  |  |  | 10.4 | 10.7 | 10.5 | top, guide |  |
| 16 | Elegant Bracers of Arcane Wrath (10213, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 17 | Flameweave Cuffs of Arcane Wrath (11766, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 18 | Tearfall Bracers of Arcane Wrath (13409, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 19 | Aristocratic Cuffs (12546) | 10.2 |  |  |  | 10.2 | 10.4 | 10.3 | top |  |
| 20 | Celestial Bindings of Arcane Wrath (14311, suffix 1812) | 9.6 |  |  |  | 9.6 | 9.7 | 10.1 | top |  |
| 22 | Orphic Bracers (18337) | 9.7 |  |  |  | 9.7 | 9.9 | 9.6 | top |  |
| 27 | Ironweave Bracers (22313) | 8.7 |  |  |  | 8.7 | 8.8 | 4.2 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (25 of 376 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Gauntlets (226930) | 24.1 |  |  | 3.0 | 27.1 | 27.5 | 18.1 | top, current | yes |
| 2 | Theramore Handwraps (271945) | 18.8 |  |  |  | 18.8 | 19.3 | 19.0 | top |  |
| 3 | Hands of Power (13253) | 18.8 |  |  |  | 18.8 | 19.2 | 19.0 | top, guide |  |
| 4 | Dreadmist Wraps (16705) | 15.0 |  |  | 3.5 | 18.5 | 18.9 | 9.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Sandworm Skin Gloves (20716) | 18.2 |  |  |  | 18.2 | 18.4 | 18.8 | top |  |
| 6 | Magister's Gloves (16684) | 12.7 |  |  | 3.5 | 16.2 | 16.8 | 15.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Theramore Handwraps (271946) | 16.1 |  |  |  | 16.1 | 16.5 | 16.3 | top |  |
| 8 | Mana Shaping Handwraps (22256) | 15.7 |  |  |  | 15.7 | 16.1 | 15.8 | top |  |
| 9 | Golden Gloves (254103) | 15.2 |  |  |  | 15.2 | 15.6 | 15.3 | top, guide |  |
| 10 | Compound Gloves (287018) | 15.3 |  |  |  | 15.3 | 15.4 | 6.6 | top, guide |  |
| 11 | Shadowy Laced Handwraps (18730) | 14.8 |  |  |  | 14.8 | 15.2 | 14.5 | top |  |
| 12 | Master's Gloves of Arcane Wrath (10251, suffix 1819) | 14.5 |  |  |  | 14.5 | 14.5 | 15.1 | top |  |
| 13 | Eternal Gloves of Arcane Wrath (14333, suffix 1819) | 14.5 |  |  |  | 14.5 | 14.5 | 15.1 | top |  |
| 14 | Mooncloth Gloves (18409) | 14.8 |  |  |  | 14.8 | 15.0 | 15.0 | top |  |
| 15 | High Councillor's Gloves of Arcane Wrath (10140, suffix 1818) | 14.0 |  |  |  | 14.0 | 14.1 | 14.6 | top |  |
| 16 | Resplendent Gauntlets of Arcane Wrath (14323, suffix 1818) | 14.0 |  |  |  | 14.0 | 14.1 | 14.6 | top |  |
| 17 | Hands of the Exalted Herald (12554) | 13.8 |  |  |  | 13.8 | 14.3 | 13.6 | top |  |
| 18 | Brightspark Gloves (18387) | 14.1 |  |  |  | 14.1 | 14.1 | 13.9 | top |  |
| 19 | Devout Gloves (16692) | 9.8 |  |  | 3.5 | 13.2 | 13.8 | 12.7 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Elegant Gloves of Arcane Wrath (10214, suffix 1817) | 13.0 |  |  |  | 13.0 | 13.1 | 13.6 | top |  |
| 21 | Celestial Handwraps of Arcane Wrath (14314, suffix 1817) | 13.0 |  |  |  | 13.0 | 13.1 | 13.6 | top |  |
| 22 | Earth Warder's Gloves (21318) | 12.7 |  |  |  | 12.7 | 12.8 | 13.2 | top |  |
| 23 | Desert Bloom Gloves (20717) | 12.9 |  |  |  | 12.9 | 13.2 | 13.1 | top |  |
| 26 | Runecloth Gloves (13863) | 12.5 |  |  |  | 12.5 | 12.9 | 12.5 | guide |  |
| 36 | Ironweave Gloves (22304) | 9.8 |  |  |  | 9.8 | 9.9 | 9.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (26 of 328 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 34.9 |  |  |  | 34.9 | 35.4 | 26.6 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 25.7 |  |  |  | 25.7 | 25.8 | 25.9 | top, guide |  |
| 3 | Magician's Cord (272393) | 23.6 |  |  |  | 23.6 | 24.0 | 24.0 | top, guide |  |
| 4 | Ban'thok Sash (11662) | 21.1 |  |  |  | 21.1 | 21.3 | 12.5 | top, guide |  |
| 5 | Sorcerer's Belt (226934) | 17.7 |  |  | 3.0 | 20.7 | 20.9 | 21.1 | top, guide |  |
| 6 | Magister's Belt (16685) | 16.4 |  |  | 3.5 | 19.9 | 20.2 | 20.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Clutch of Andros (13956) | 18.9 |  |  |  | 18.9 | 19.2 | 10.0 | top |  |
| 8 | Highlander's Cloth Girdle (20047) | 16.9 |  |  | 1.9 | 18.9 | 18.8 | 18.9 | top |  |
| 9 | Dreadmist Belt (16702) | 14.7 |  |  | 3.5 | 18.2 | 18.7 | 18.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Dustfeather Sash (12589) | 18.1 |  |  |  | 18.1 | 18.4 | 18.5 | top |  |
| 11 | Devout Belt (16696) | 13.7 |  |  | 3.5 | 17.2 | 17.7 | 16.9 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 12 | Stormpike Cloth Girdle (19094) | 15.7 |  |  |  | 15.7 | 15.9 | 16.1 | top, guide |  |
| 13 | Wisdom of the Timbermaw (19047) | 14.6 |  |  |  | 14.6 | 15.0 | 14.5 | top |  |
| 14 | Thuzadin Sash (18740) | 14.3 |  |  |  | 14.3 | 14.8 | 14.2 | top |  |
| 15 | High Councillor's Sash of Arcane Wrath (10144, suffix 1818) | 14.0 |  |  |  | 14.0 | 14.1 | 14.6 | top |  |
| 16 | Master's Belt of Arcane Wrath (10255, suffix 1818) | 14.0 |  |  |  | 14.0 | 14.1 | 14.6 | top |  |
| 17 | Eternal Cord of Arcane Wrath (14337, suffix 1818) | 14.0 |  |  |  | 14.0 | 14.1 | 14.6 | top |  |
| 18 | Golden Waistcord (254089) | 13.9 |  |  |  | 13.9 | 14.1 | 14.3 | top, guide |  |
| 19 | Dawnspire Cord (12466) | 13.5 |  |  |  | 13.5 | 13.8 | 13.6 | top |  |
| 20 | Satyrmane Sash (17755) | 13.3 |  |  |  | 13.3 | 13.5 | 13.7 | top |  |
| 21 | Deeproar Cord (280011) | 13.3 |  |  |  | 13.3 | 13.6 | 12.6 | top |  |
| 22 | Elegant Belt of Arcane Wrath (10216, suffix 1817) | 13.0 |  |  |  | 13.0 | 13.1 | 13.6 | top |  |
| 23 | Resplendent Belt of Arcane Wrath (14327, suffix 1817) | 13.0 |  |  |  | 13.0 | 13.1 | 13.6 | top |  |
| 24 | Highlander's Cloth Girdle (20097) | 13.5 |  |  |  | 13.5 | 13.4 | 13.5 | top |  |
| 33 | Mana-infused Cord (279267) | 11.4 |  |  |  | 11.4 | 11.8 | 11.1 | guide |  |
| 39 | Ironweave Belt (22306) | 9.8 |  |  |  | 9.8 | 9.9 | 9.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (26 of 412 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Leggings (226933) | 29.4 |  |  | 3.0 | 32.3 | 32.9 | 23.5 | top, current | yes |
| 2 | Sentinel's Silk Leggings (22752) | 27.1 |  |  |  | 27.1 | 27.7 | 27.4 | top, guide |  |
| 3 | Magister's Leggings (16687) | 22.0 |  |  | 3.5 | 25.4 | 26.2 | 16.8 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 4 | Skyshroud Leggings (13170) | 23.6 |  |  |  | 23.6 | 23.9 | 24.3 | top, guide |  |
| 5 | The Postmaster's Trousers (13389) | 19.5 |  |  | 2.6 | 22.0 | 22.7 | 21.8 | top |  |
| 6 | Spiritshroud Leggings (12965) | 20.9 |  |  |  | 20.9 | 21.6 | 20.8 | top, guide |  |
| 7 | Dreadmist Leggings (16699) | 16.3 |  |  | 3.5 | 19.8 | 20.5 | 19.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | High Councillor's Pants of Arcane Wrath (10141, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 9 | Master's Leggings of Arcane Wrath (10252, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 10 | Eternal Sarong of Arcane Wrath (14334, suffix 1826) | 19.3 |  |  |  | 19.3 | 19.4 | 20.1 | top |  |
| 11 | Necropile Leggings (14632) | 15.2 |  |  | 4.1 | 19.4 | 19.9 | 19.1 | top |  |
| 12 | Sacred Cloth Leggings (18745) | 19.2 |  |  |  | 19.2 | 19.8 | 19.1 | top |  |
| 13 | Elegant Leggings of Arcane Wrath (10217, suffix 1825) | 18.8 |  |  |  | 18.8 | 18.9 | 19.6 | top |  |
| 14 | Padre's Trousers (18386) | 18.7 |  |  |  | 18.7 | 19.4 | 17.8 | top |  |
| 15 | Spellshock Leggings (9484) | 18.5 |  |  |  | 18.5 | 18.8 | 19.1 | top |  |
| 16 | Devout Skirt (16694) | 14.7 |  |  | 3.5 | 18.2 | 18.9 | 17.5 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Celestial Kilt of Arcane Wrath (14315, suffix 1824) | 17.8 |  |  |  | 17.8 | 17.9 | 18.6 | top |  |
| 18 | Resplendent Sarong of Arcane Wrath (14324, suffix 1824) | 17.8 |  |  |  | 17.8 | 17.9 | 18.6 | top |  |
| 19 | Councillor's Pants of Arcane Wrath (10101, suffix 1823) | 17.4 |  |  |  | 17.4 | 17.4 | 18.1 | top |  |
| 20 | Bonecaster's Sarong of Arcane Wrath (14305, suffix 1823) | 17.4 |  |  |  | 17.4 | 17.4 | 18.1 | top |  |
| 21 | Ghostweave Pants (14144) | 16.9 |  |  |  | 16.9 | 17.5 | 16.8 | top |  |
| 23 | Arachnidian Legguards of Arcane Wrath (14295, suffix 1822) | 16.4 |  |  |  | 16.4 | 16.5 | 17.1 | top |  |
| 24 | Ironweave Pants (22303) | 16.8 |  |  |  | 16.8 | 17.1 | 7.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 27 | Incanter's Pantaloons (270127) | 15.8 |  |  |  | 15.8 | 16.3 | 15.3 | guide |  |
| 31 | Leggings of Curation (280025) | 13.9 |  |  |  | 13.9 | 14.3 | 13.3 | guide |  |
| 42 | Runecloth Pants (13865) | 10.0 |  |  |  | 10.0 | 10.5 | 9.6 | guide |  |

## feet (25 of 378 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Sorcerer's Sandals (226931) | 21.6 |  |  | 3.0 | 24.6 | 25.1 | 24.7 | top, current | yes |
| 2 | Kayser's Boots of Precision (22231) | 20.7 |  |  |  | 20.7 | 21.0 | 11.9 | top, guide |  |
| 3 | Dragonrider Boots (18102) | 18.8 |  |  |  | 18.8 | 19.1 | 19.2 | top, guide |  |
| 4 | Omnicast Boots (11822) | 17.9 |  |  |  | 17.9 | 18.1 | 18.3 | top, guide |  |
| 5 | Necropile Boots (14631) | 13.6 |  |  | 4.1 | 17.7 | 18.1 | 17.7 | top |  |
| 6 | Magister's Boots (16682) | 13.9 |  |  | 3.5 | 17.4 | 17.9 | 17.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | The Postmaster's Treads (13391) | 13.7 |  |  | 2.6 | 16.2 | 16.6 | 16.2 | top |  |
| 8 | High Councillor's Boots of Arcane Wrath (10137, suffix 1819) | 14.5 |  |  |  | 14.5 | 14.5 | 15.1 | top |  |
| 9 | Master's Boots of Arcane Wrath (10247, suffix 1819) | 14.5 |  |  |  | 14.5 | 14.5 | 15.1 | top |  |
| 10 | Eternal Boots of Arcane Wrath (14329, suffix 1819) | 14.5 |  |  |  | 14.5 | 14.5 | 15.1 | top |  |
| 11 | Ironweave Boots (22311) | 14.7 |  |  |  | 14.7 | 14.9 | 5.8 | top, guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 12 | Golden Sandals (254115) | 14.4 |  |  |  | 14.4 | 14.6 | 14.8 | top, guide |  |
| 13 | Wolfrunner Shoes (13101) | 14.3 |  |  |  | 14.3 | 14.8 | 14.2 | top |  |
| 14 | Elegant Boots of Arcane Wrath (10211, suffix 1818) | 14.0 |  |  |  | 14.0 | 14.1 | 14.6 | top |  |
| 15 | Celestial Slippers of Arcane Wrath (14310, suffix 1818) | 14.0 |  |  |  | 14.0 | 14.1 | 14.6 | top |  |
| 16 | Resplendent Boots of Arcane Wrath (14319, suffix 1818) | 14.0 |  |  |  | 14.0 | 14.1 | 14.6 | top |  |
| 17 | Ogreseer Tower Boots (13282) | 13.3 |  |  |  | 13.3 | 13.8 | 13.0 | top |  |
| 18 | Mooncloth Boots (15802) | 13.2 |  |  |  | 13.2 | 13.7 | 12.9 | top |  |
| 19 | Venomspew Footpads (275606) | 13.5 |  |  |  | 13.5 | 13.7 | 13.7 | top |  |
| 20 | Dreadmist Sandals (16704) | 9.8 |  |  | 3.5 | 13.3 | 13.7 | 13.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 21 | Highlander's Cloth Boots (20054) | 11.1 |  |  | 1.9 | 13.0 | 13.2 | 13.3 | top |  |
| 22 | Devout Sandals (16691) | 9.2 |  |  | 3.5 | 12.7 | 13.2 | 12.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Councillor's Boots of Arcane Wrath (10095, suffix 1816) | 12.5 |  |  |  | 12.5 | 12.6 | 13.1 | top |  |
| 32 | Ghostweave Boots (254129) | 10.5 |  |  |  | 10.5 | 10.8 | 10.4 | guide |  |
| 53 | Stormcloth Boots (10039) | 4.6 |  |  |  | 4.6 | 4.6 | 4.8 | unvalued: set not in the sim |  |

## finger (28 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Channeler's Ring (272406) | 21.5 |  |  |  | 21.5 | 21.8 | 12.8 | top, current | yes |
| 2 | Songstone of Ironforge (12543) | 16.7 |  |  |  | 16.7 | 16.9 | 17.2 | top, current | yes |
| 3 | Rune Band of Wizardry (22339) | 16.4 |  |  |  | 16.4 | 16.5 | 7.8 | top, guide |  |
| 4 | Warden's Signet of Brilliance (275982) | 15.5 |  |  |  | 15.5 | 15.4 | 15.7 | top, guide |  |
| 5 | Jereman's Bauble (275738) | 15.1 |  |  |  | 15.1 | 15.5 | 15.2 | top, guide |  |
| 6 | Band of the Damned (276073) | 15.0 |  |  |  | 15.0 | 15.4 | 15.1 | top, guide |  |
| 7 | Ring of Demonic Guile (18314) | 14.9 |  |  |  | 14.9 | 15.3 | 5.3 | top, guide |  |
| 8 | Maiden's Circle (13001) | 14.7 |  |  |  | 14.7 | 14.9 | 14.8 | top, guide |  |
| 9 | Don Julio's Band (19325) | 14.6 |  |  |  | 14.6 | 14.5 | 5.5 | top |  |
| 10 | Watcher's Signet of Brilliance (275977) | 14.4 |  |  |  | 14.4 | 14.2 | 14.5 | top |  |
| 11 | Seal of Rivendare (13345) | 13.6 |  |  |  | 13.6 | 13.8 | 13.8 | top, guide |  |
| 12 | The Postmaster's Seal (13392) | 10.2 |  |  | 2.6 | 12.8 | 13.2 | 12.7 | top |  |
| 13 | Blood of the Martyr (17045) | 12.2 |  |  |  | 12.2 | 12.4 | 12.5 | top, guide |  |
| 14 | Deep Rooted Ring (19109) | 12.2 |  |  |  | 12.2 | 12.4 | 12.5 | top |  |
| 15 | Don Rodrigo's Band (21563) | 12.3 |  |  |  | 12.3 | 12.1 | 12.3 | top |  |
| 16 | Don Mauricio's Band of Domination (22433) | 12.1 |  |  |  | 12.1 | 11.9 | 12.1 | top, guide |  |
| 17 | Magus Ring (13283) | 11.4 |  |  |  | 11.4 | 11.8 | 6.7 | top |  |
| 18 | Runed Ring of Intellect (862, suffix 214) | 11.4 |  |  |  | 11.4 | 11.6 | 11.6 | top |  |
| 19 | Tracker's Signet of Brilliance (275973) | 11.5 |  |  |  | 11.5 | 11.3 | 11.5 | top |  |
| 20 | Venomvessel Ring (280015) | 10.7 |  |  |  | 10.7 | 10.9 | 0.5 | top |  |
| 21 | Opal Ring of the Elder (11980, suffix 990397) | 10.4 |  |  |  | 10.4 | 10.8 | 10.3 | top |  |
| 22 | Prismatic Band of the Elder (12017, suffix 990397) | 10.4 |  |  |  | 10.4 | 10.8 | 10.3 | top |  |
| 23 | Fordring's Seal (16058) | 10.1 |  |  |  | 10.1 | 10.2 | 10.4 | top |  |
| 25 | Initiate's Signet of Brilliance (275969) | 10.3 |  |  |  | 10.3 | 10.1 | 10.3 | top |  |
| 26 | Band of Mending (22334) | 10.0 |  |  |  | 10.0 | 10.3 | 10.0 | top |  |
| 39 | Tarnished Elven Ring (18500) | 8.9 |  |  |  | 8.9 | 9.0 | 0.0 | guide |  |
| 74 | Signet of the Soulless Rider (284102) | 5.3 |  |  |  | 5.3 | 5.5 | 0.5 | unvalued: set not in the sim |  |
| 106 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (59 of 105 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 18.1 |  |  | 18.1 | 18.1 | 18.1 | top, current | yes |
| 2 | Eye of the Beast (13968) | 5.7 | 7.3 |  |  | 13.0 | 12.8 | 12.8 | top, current | yes |
| 3 | Blackhand's Breadth (13965) | 5.7 | 6.8 |  |  | 12.5 | 12.3 | 12.3 | top |  |
| 4 | Weakness Analyzer (272438) | 10.4 | 1.3 |  |  | 11.7 | 11.7 | 12.1 | top, guide |  |
| 5 | Royal Seal of Eldre'Thalas (18468) | 10.8 |  |  |  | 10.8 | 11.1 | 10.6 | top, guide |  |
| 6 | Briarwood Reed (12930) | 8.7 |  |  |  | 8.7 | 8.7 | 9.0 | top, guide |  |
| 7 | Smolderweb's Eye (13213) | 8.9 |  |  |  | 8.9 | 9.0 | 0.0 | top, guide |  |
| 8 | Draconic Infused Emblem (22268) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | top, guide |  |
| 9 | Barov Peasant Caller (14023) | 0.0 | 7.7 |  |  | 7.7 | 7.7 | 7.7 | top |  |
| 10 | Cleansed Vilebranch Icon (270276) | 7.5 |  |  |  | 7.5 | 7.4 | 7.5 | top, guide |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 7.3 |  |  | 7.3 | 7.3 | 7.3 | top |  |
| 12 | Zarla's Snack Pouch (276744) | 6.4 |  |  |  | 6.4 | 6.4 | 6.6 | top, guide |  |
| 13 | Cleansed Vilebranch Medallion (270275) | 6.2 |  |  |  | 6.2 | 6.3 | 0.0 | top, guide |  |
| 14 | Burst of Knowledge (11832) | 1.4 | 4.1 |  |  | 5.5 | 5.9 | 4.3 | top |  |
| 15 | Everlook Pathcarver (274759) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 16 | Serenity Field (272439) | 4.0 | 0.6 |  |  | 4.7 | 4.7 | 4.8 | top |  |
| 17 | Second Wind (11819) | 2.9 | 1.7 |  |  | 4.6 | 4.6 | 4.7 | top |  |
| 18 | Cannonball Runner (13382) | 4.5 |  |  |  | 4.5 | 4.5 | 0.0 | top, unvalued: unmodelled use |  |
| 19 | Bolt's Charged Eyeball (280032) | 0.0 | 4.2 |  |  | 4.2 | 4.2 | 4.2 | top |  |
| 20 | Smokey's Lighter (13171) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | top |  |
| 21 | Uther's Strength (11302) | 3.5 |  |  |  | 3.5 | 3.5 | 3.6 | top |  |
| 22 | Scalding Flamehoof (280074) | 2.5 |  |  |  | 2.5 | 2.6 | 2.3 | top |  |
| 23 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 2.5 |  |  | 2.5 | 2.5 | 2.5 | top |  |
| 33 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 35 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 36 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 51 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 53 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 66 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 76 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 90 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 91 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (37 of 610 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ironbark Staff (20069) | 70.1 |  |  |  | 70.1 | 70.2 | 71.7 | top, top two-hand | yes |
| 2 | Headmaster's Charge (13937) | 53.9 | 8.9 |  |  | 62.8 | 63.6 | 64.2 | top, top two-hand, guide |  |
| 3 | Staff of Sorrow (280082) | 61.4 |  |  |  | 61.4 | 62.4 | 48.8 | top, top two-hand, current |  |
| 4 | Lord Valthalak's Staff of Command (22335) | 61.6 |  |  |  | 61.6 | 62.1 | 54.3 | top, top two-hand, guide |  |
| 5 | Nanaya's Control Spire (280023) | 60.7 |  |  |  | 60.7 | 61.6 | 61.6 | top, top two-hand, guide |  |
| 6 | Stoneflower Staff (18353) | 58.8 |  |  |  | 58.8 | 59.1 | 60.1 | top, top two-hand, guide |  |
| 7 | Rod of the Ogre Magi (18534) | 58.9 |  |  |  | 58.9 | 59.4 | 59.9 | top, top two-hand, guide |  |
| 8 | Sageclaw (20070) | 56.5 |  |  |  | 56.5 | 56.6 | 58.3 | top, top one-hand, guide |  |
| 9 | Crackling Staff (19102) | 55.9 |  |  |  | 55.9 | 56.5 | 57.6 | top, top two-hand |  |
| 10 | Trindlehaven Staff (13161) | 54.6 |  |  |  | 54.6 | 55.5 | 55.3 | top, top two-hand |  |
| 11 | Wit's Edge (276632) | 51.5 |  |  |  | 51.5 | 51.8 | 53.4 | top, top one-hand, guide |  |
| 12 | Witchblade (13964) | 51.1 |  |  |  | 51.1 | 51.5 | 52.9 | top, top one-hand, guide |  |
| 13 | Wisepaw Totem (274420) | 50.2 |  |  |  | 50.2 | 50.8 | 51.7 | top, top two-hand |  |
| 14 | Dancing Sliver (15854) | 48.3 |  |  |  | 48.3 | 49.4 | 48.9 | top, top two-hand |  |
| 15 | Clever Expeditionary's Spellblade (271928) | 47.9 |  |  |  | 47.9 | 48.3 | 49.3 | top, top one-hand, guide |  |
| 16 | Enchantresses' Spire (287025) | 46.9 |  |  |  | 46.9 | 47.4 | 48.3 | top |  |
| 17 | Kindling Stave (11750) | 46.7 |  |  |  | 46.7 | 46.8 | 47.8 | top |  |
| 18 | Spire of the Stoneshaper (12532) | 45.9 |  |  |  | 45.9 | 46.4 | 47.4 | top, unvalued: unmodelled use |  |
| 19 | Glowing Brightwood Staff (812) | 45.0 |  |  |  | 45.0 | 45.8 | 45.8 | top |  |
| 20 | Grove Subjugator's Blade (287034) | 44.0 |  |  |  | 44.0 | 43.8 | 45.7 | top, top one-hand, guide |  |
| 21 | Blade of Eternal Darkness (17780) | 35.8 | 8.1 |  |  | 44.0 | 44.1 | 45.4 | top one-hand |  |
| 22 | Solstice Staff of Magic (15278, suffix 990713) | 43.7 |  |  |  | 43.7 | 44.3 | 44.9 | top |  |
| 24 | Arbiter's Blade (11784) | 43.5 |  |  |  | 43.5 | 43.8 | 38.7 | top one-hand, guide |  |
| 26 | Mind Carver (18396) | 41.6 |  |  |  | 41.6 | 41.8 | 43.2 | top one-hand, guide |  |
| 27 | Blade of Necromancy (22332) | 41.6 |  |  |  | 41.6 | 41.8 | 43.2 | top one-hand |  |
| 29 | Clever Expeditionary's Spellblade (271929) | 40.3 |  |  |  | 40.3 | 40.7 | 41.5 | top one-hand |  |
| 30 | Inventor's Focal Sword (17719) | 40.4 |  |  |  | 40.4 | 40.3 | 41.5 | top one-hand |  |
| 76 | Ironwood Blade (279259) | 8.9 |  |  |  | 8.9 | 9.0 | 0.0 | guide |  |
| 98 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 100 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 104 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 107 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 108 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 113 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 141 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 156 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 183 | Blade of Senseless Slaughter (284101) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## offhand (24 of 567 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 16.8 |  |  |  | 16.8 | 16.8 | 17.4 | top, guide |  |
| 2 | Obsidian Bauble (18316) | 16.3 |  |  |  | 16.3 | 16.3 | 16.5 | top, guide |  |
| 3 | Tome of Arcane Domination (19308) | 15.5 |  |  |  | 15.5 | 15.7 | 15.7 | top, guide |  |
| 4 | Scepter of Interminable Focus (22329) | 15.1 |  |  |  | 15.1 | 15.2 | 10.1 | top |  |
| 5 | Tome of the Lost (22253) | 14.1 |  |  |  | 14.1 | 14.2 | 14.5 | top, guide |  |
| 6 | Spirit of Aquementas (11904) | 12.1 |  |  |  | 12.1 | 12.2 | 12.6 | top, guide |  |
| 7 | Glowing Black Orb (20694) | 12.2 |  |  |  | 12.2 | 12.4 | 12.5 | top |  |
| 8 | High Councillor's Scepter of Arcane Wrath (15941, suffix 1814) | 11.1 |  |  |  | 11.1 | 11.1 | 11.6 | top |  |
| 9 | Master's Rod of Arcane Wrath (15942, suffix 1814) | 11.1 |  |  |  | 11.1 | 11.1 | 11.6 | top |  |
| 10 | Eternal Rod of Arcane Wrath (15989, suffix 1814) | 11.1 |  |  |  | 11.1 | 11.1 | 11.6 | top |  |
| 11 | Cloud Stone (17737) | 11.4 |  |  |  | 11.4 | 11.5 | 4.2 | top |  |
| 12 | Spellbound Tome (18695) | 11.1 |  |  |  | 11.1 | 11.3 | 11.2 | top |  |
| 13 | Penelope's Rose (15805) | 10.8 |  |  |  | 10.8 | 11.2 | 10.6 | top, guide |  |
| 14 | Gryphon Rider's Crop (270112) | 10.6 |  |  |  | 10.6 | 10.8 | 10.9 | top |  |
| 15 | Elegant Scepter of Magic (15940, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 16 | Bonecaster's Star of Magic (15986, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 17 | Astral Orb of Magic (15987, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 18 | Resplendent Orb of Magic (15988, suffix 990410) | 10.4 |  |  |  | 10.4 | 10.5 | 10.8 | top |  |
| 19 | Drakestone of Arcane Wrath (10796, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 20 | Mystical Orb of Arcane Wrath (15938, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 21 | Councillor's Scepter of Arcane Wrath (15939, suffix 1813) | 10.1 |  |  |  | 10.1 | 10.2 | 10.6 | top |  |
| 29 | Book of the Dead (13353) | 8.8 |  |  |  | 8.8 | 9.3 | 8.5 | unvalued: unmodelled use |  |
| 49 | Lapidis Tankard of Tidesippe (4696) | 4.1 |  |  |  | 4.1 | 4.6 | 3.6 | unvalued: unmodelled use |  |
| 68 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (23 of 183 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Bonecreeper Stylus (13938) | 9.0 |  |  |  | 9.0 | 9.1 | 9.2 | top, guide |  |
| 2 | Oblivion's Touch (18761) | 8.9 |  |  |  | 8.9 | 9.0 | 9.1 | top, current | yes |
| 3 | Wand of Arcane Potency (18338) | 7.7 |  |  |  | 7.7 | 7.8 | 8.1 | top |  |
| 4 | Sparklance Wand (280031) | 6.6 |  |  |  | 6.6 | 6.6 | 6.5 | top |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 6.4 |  |  |  | 6.4 | 6.4 | 6.6 | top |  |
| 6 | Ritssyn's Wand of Bad Mojo (22408) | 6.4 |  |  |  | 6.4 | 6.4 | 6.6 | top, guide |  |
| 7 | Felflick's Fire Flicker (275837) | 5.9 |  |  |  | 5.9 | 6.0 | 6.2 | top, guide |  |
| 8 | Glowstar Rod of Arcane Wrath (15281, suffix 1806) | 5.3 |  |  |  | 5.3 | 5.3 | 5.5 | top |  |
| 8 | Glowstar Rod of the Elder (15281, suffix 990194) | 5.2 |  |  |  | 5.2 | 5.3 | 5.1 | top |  |
| 9 | Dragon Finger of Arcane Wrath (15282, suffix 1806) | 5.3 |  |  |  | 5.3 | 5.3 | 5.5 | top |  |
| 9 | Dragon Finger of the Elder (15282, suffix 990194) | 5.2 |  |  |  | 5.2 | 5.3 | 5.1 | top |  |
| 10 | Wand of Eternal Light (22254) | 5.2 |  |  |  | 5.2 | 5.4 | 5.0 | top |  |
| 11 | Lethtendris's Wand (18301) | 5.2 |  |  |  | 5.2 | 5.2 | 5.4 | top |  |
| 12 | Greater Eternal Wand (249237) | 5.2 |  |  |  | 5.2 | 5.2 | 5.4 | top |  |
| 13 | Ivory Wand of Arcane Wrath (15279, suffix 1805) | 4.8 |  |  |  | 4.8 | 4.8 | 5.0 | top |  |
| 14 | Wizard's Hand of Arcane Wrath (15280, suffix 1805) | 4.8 |  |  |  | 4.8 | 4.8 | 5.0 | top |  |
| 15 | Tidesong Wand (276735) | 5.0 |  |  |  | 5.0 | 4.9 | 4.8 | top |  |
| 16 | Lesser Eternal Wand (249232) | 4.6 |  |  |  | 4.6 | 4.6 | 4.8 | top |  |
| 17 | Torch of Light (279246) | 4.5 |  |  |  | 4.5 | 4.8 | 4.2 | top, guide |  |
| 18 | Satyr's Touch (287036) | 4.5 |  |  |  | 4.5 | 4.5 | 0.0 | top |  |
| 19 | Cairnstone Sliver (9654) | 3.1 |  |  |  | 3.1 | 3.3 | 2.9 | top |  |
| 20 | Noxious Shooter (17745) | 2.9 |  |  |  | 2.9 | 2.9 | 3.0 | top |  |
| 21 | Serpentine Skuller (12605) | 2.7 |  |  |  | 2.7 | 2.7 | 2.8 | top |  |


# Shortlist: smite

Made 2026-12-11 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `ee4117165cae98cdc1bf`, in 1m8s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 2.7% (below 16% spell hit).

Final set: spell hit 2.7% (below 16% spell hit).

Weights per point (the six largest):

- current: Crit 2.8279, Hit 1.3711, SpellPower 0.5490, SpellDamage 0.5490, HolyPower 0.4450, MP5 0.1895
- below 16% spell hit: Crit 2.8085, SpellPower 0.5563, SpellDamage 0.5563, HolyPower 0.4482, MP5 0.2017, Hit 0.1755
- above 16% spell hit: Crit 2.7631, SpellPower 0.5565, SpellDamage 0.5565, HolyPower 0.4483, MP5 0.2011, Intellect 0.1626

## head (27 of 383 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Cowl (226957) | 22.1 |  |  | 3.3 | 25.4 | 25.6 | 25.6 | top, current | yes |
| 2 | Crown of Conviction (280924) | 19.9 |  |  | 2.2 | 22.2 | 21.0 | 20.7 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Spellweaver's Turban (22267) | 21.1 |  |  |  | 21.1 | 20.2 | 20.0 | top |  |
| 4 | Crown of the Hollow Queen (278615) | 20.0 |  |  |  | 20.0 | 20.3 | 20.3 | top |  |
| 5 | Crimson Felt Hat (18727) | 19.6 |  |  |  | 19.6 | 19.9 | 19.9 | top |  |
| 6 | Master's Hat of Magic (10250, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.4 | 18.4 | top |  |
| 7 | Eternal Crown of Magic (14332, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.4 | 18.4 | top |  |
| 8 | High Councillor's Circlet of Magic (10139, suffix 990568) | 17.6 |  |  |  | 17.6 | 17.8 | 17.8 | top |  |
| 9 | Celestial Crown of Magic (14312, suffix 990568) | 17.6 |  |  |  | 17.6 | 17.8 | 17.8 | top |  |
| 10 | Resplendent Circlet of Magic (14322, suffix 990568) | 17.6 |  |  |  | 17.6 | 17.8 | 17.8 | top |  |
| 11 | Virtuous Crown (226947) | 14.2 |  |  | 3.3 | 17.5 | 17.7 | 17.6 | top |  |
| 12 | Dreadmist Mask (16698) | 13.5 |  |  | 3.3 | 16.8 | 16.9 | 16.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Elegant Circlet of Magic (10219, suffix 990537) | 16.5 |  |  |  | 16.5 | 16.7 | 16.7 | top |  |
| 14 | Bonecaster's Crown of Magic (14307, suffix 990537) | 16.5 |  |  |  | 16.5 | 16.7 | 16.7 | top |  |
| 15 | Councillor's Circlet of Holy Wrath (10097, suffix 1937) | 16.0 |  |  |  | 16.0 | 16.1 | 16.1 | top |  |
| 16 | The Postmaster's Band (13390) | 14.0 |  |  | 1.6 | 15.7 | 15.8 | 15.7 | top |  |
| 17 | Mystical Headwrap of Magic (10175, suffix 990298) | 15.4 |  |  |  | 15.4 | 15.6 | 15.6 | top |  |
| 18 | Arachnidian Circlet of Magic (14293, suffix 990298) | 15.4 |  |  |  | 15.4 | 15.6 | 15.6 | top |  |
| 19 | Opulent Crown of Magic (14281, suffix 990481) | 14.8 |  |  |  | 14.8 | 15.0 | 15.0 | top |  |
| 20 | Spellpower Goggles Xtreme Plus (15999) | 14.8 |  |  |  | 14.8 | 15.0 | 15.0 | top |  |
| 23 | Magister's Crown (16686) | 11.4 |  |  | 3.3 | 14.7 | 14.7 | 14.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Halo of Conviction (280918) | 12.9 |  |  | 1.5 | 14.4 | 14.5 | 14.5 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 29 | Devout Crown (16693) | 10.2 |  |  | 3.3 | 13.4 | 13.5 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Ironweave Cowl (22302) | 9.3 |  |  |  | 9.3 | 9.4 | 9.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 44 | Halo of Transcendence (16921) | 7.8 |  |  |  | 7.8 | 7.9 | 7.8 | unvalued: Vestments of Transcendence: 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 68 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (21 of 388 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 16.2 |  |  |  | 16.2 | 15.7 | 15.5 | top, current | yes |
| 2 | Orb of the Darkmoon (19426) | 13.4 |  |  |  | 13.4 | 13.7 | 13.7 | top |  |
| 3 | Lady Maye's Pendant (14558) | 9.6 |  |  |  | 9.6 | 9.6 | 9.6 | top |  |
| 4 | Beads of Ogre Mojo (22149) | 9.4 |  |  |  | 9.4 | 9.5 | 9.4 | top |  |
| 5 | Conqueror's Pendant (270126) | 9.2 |  |  |  | 9.2 | 9.3 | 9.3 | top |  |
| 6 | Archlight Talisman (15856) | 8.5 |  |  |  | 8.5 | 8.6 | 8.6 | top |  |
| 7 | Demon Worshipper's Necklace (287035) | 8.2 |  |  |  | 8.2 | 8.3 | 8.2 | top |  |
| 8 | Museum Keeper's Chain (281636) | 8.0 |  |  |  | 8.0 | 8.1 | 8.1 | top |  |
| 9 | Illegible Dogtags (274384) | 8.0 |  |  |  | 8.0 | 8.1 | 8.1 | top |  |
| 10 | Nacreous Shell Necklace (22403) | 7.9 |  |  |  | 7.9 | 6.7 | 6.6 | top |  |
| 11 | Jeweled Amulet of Cainwyn (1443) | 7.6 |  |  |  | 7.6 | 7.6 | 7.6 | top |  |
| 12 | Animated Chain Necklace (18723) | 7.2 |  |  |  | 7.2 | 7.3 | 7.3 | top |  |
| 13 | Whisperchain Amulet (278453) | 7.0 |  |  |  | 7.0 | 7.0 | 7.0 | top |  |
| 14 | Courier's Clasp (279833) | 7.0 |  |  |  | 7.0 | 7.0 | 7.0 | top |  |
| 15 | Braided Seer Stones (282019) | 6.7 |  |  |  | 6.7 | 6.9 | 6.9 | top |  |
| 16 | Frost's Whisper Pendant (281281) | 6.6 |  |  |  | 6.6 | 6.7 | 6.7 | top |  |
| 17 | Elder Magus Pendant (18397) | 6.4 |  |  |  | 6.4 | 6.5 | 6.4 | top |  |
| 18 | Emberfury Talisman (12929) | 6.4 |  |  |  | 6.4 | 6.4 | 6.4 | top |  |
| 19 | Prismatic Pendant of the Elder (12048, suffix 990397) | 6.2 |  |  |  | 6.2 | 6.2 | 6.2 | top |  |
| 20 | Feardred's Cleansed Amulet (259892) | 5.9 |  |  |  | 5.9 | 6.0 | 6.0 | top |  |
| 55 | Lei of Lilies (1315) | 2.2 |  |  |  | 2.2 | 2.3 | 2.3 | unvalued: unmodelled use |  |

## shoulder (29 of 353 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Rugged Mantle of the Timbermaw (227808) | 20.2 |  |  |  | 20.2 | 20.3 | 20.2 | top, current | yes |
| 2 | Virtuous Epaulets (226955) | 14.2 |  |  | 3.3 | 17.5 | 16.4 | 16.2 | top |  |
| 3 | Dreamless Sky Epaulets (278441) | 15.8 |  |  |  | 15.8 | 14.7 | 14.5 | top |  |
| 4 | Mantle of Conviction (280923) | 12.6 |  |  | 2.2 | 14.8 | 13.7 | 13.5 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 5 | Argent Shoulders (19059) | 14.6 |  |  |  | 14.6 | 14.8 | 14.8 | top |  |
| 6 | Mantle of the Timbermaw (19050) | 14.4 |  |  |  | 14.4 | 14.4 | 14.3 | top |  |
| 7 | Master's Mantle of Magic (10253, suffix 990447) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 8 | Eternal Spaulders of Magic (14335, suffix 990447) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 9 | Mantle of Conviction (273922) | 11.7 |  |  | 2.2 | 13.9 | 12.9 | 12.7 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 10 | Burial Shawl (18681) | 13.8 |  |  |  | 13.8 | 13.9 | 13.9 | top |  |
| 11 | High Councillor's Mantle of Holy Wrath (10142, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 12 | Elegant Mantle of Holy Wrath (10210, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 13 | Resplendent Epaulets of Holy Wrath (14325, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 14 | Pauldrons of Conviction (280917) | 10.8 |  |  | 1.5 | 12.3 | 12.5 | 12.5 | top, unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 15 | Dreadmist Mantle (16701) | 9.0 |  |  | 3.3 | 12.3 | 12.4 | 12.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Celestial Pauldrons of Magic (14316, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 17 | Defiler's Epaulets (20176) | 10.8 |  |  | 1.0 | 11.7 | 11.9 | 11.9 | top |  |
| 18 | Thuzadin Mantle (22412) | 11.6 |  |  |  | 11.6 | 11.7 | 11.7 | top |  |
| 19 | Necropile Mantle (14633) | 8.4 |  |  | 3.1 | 11.6 | 11.7 | 11.7 | top |  |
| 20 | Councillor's Shoulders of Magic (10100, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 21 | Mystical Mantle of Magic (10172, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 22 | Bonecaster's Spaulders of Magic (14298, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 23 | Darkspear Shoulderpads (272103) | 11.6 |  |  |  | 11.6 | 11.6 | 11.6 | top |  |
| 24 | Pauldrons of Conviction (273926) | 10.0 |  |  | 1.5 | 11.4 | 11.6 | 11.6 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 25 | Magister's Mantle (16689) | 8.3 |  |  | 3.3 | 11.6 | 11.6 | 11.5 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 26 | Virtuous Mantle (226951) | 7.9 |  |  | 3.3 | 11.2 | 11.3 | 11.3 | set partner |  |
| 34 | Devout Mantle (16695) | 7.0 |  |  | 3.3 | 10.3 | 10.3 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Ironweave Mantle (22305) | 7.3 |  |  |  | 7.3 | 7.4 | 7.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 61 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (21 of 936 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Astral Veil (278539) | 13.4 |  |  |  | 13.4 | 12.2 | 12.0 | top, current | yes |
| 2 | Sapphiron Drape (17078) | 12.3 |  |  |  | 12.3 | 12.4 | 12.4 | top |  |
| 3 | Arcanoweave Cloak (272411) | 11.5 |  |  |  | 11.5 | 10.4 | 10.2 | top |  |
| 4 | Amplifying Cloak (18350) | 10.0 |  |  |  | 10.0 | 10.2 | 10.2 | top |  |
| 5 | Master's Cloak of Magic (10249, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 6 | Adventurer's Cape of Magic (10258, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 7 | Masterwork Cape of Magic (10267, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 8 | Supreme Cape of Magic (15437, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 9 | Shroud of Vitality (278317) | 9.8 |  |  |  | 9.8 | 9.9 | 9.9 | top |  |
| 10 | Spritecaster Cape (11623) | 9.6 |  |  |  | 9.6 | 9.7 | 9.7 | top |  |
| 11 | Hide of the Wild (18510) | 9.6 |  |  |  | 9.6 | 9.7 | 9.7 | top |  |
| 12 | Shroud of the Exile (15421) | 9.4 |  |  |  | 9.4 | 9.5 | 9.5 | top |  |
| 13 | High Councillor's Cloak of Holy Wrath (10138, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 14 | Mighty Cloak of Holy Wrath (10148, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 15 | Mercurial Cloak of Holy Wrath (10159, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 16 | Elegant Cloak of Holy Wrath (10212, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 17 | Nightshade Cloak of Holy Wrath (10224, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 18 | Eternal Cloak of Holy Wrath (14331, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 19 | Magnificent Cloak of Holy Wrath (15671, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 20 | Triumphant Cloak of Holy Wrath (15681, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 107 | Horseman's Unyielding Shroud (284100) | 0.4 |  |  |  | 0.4 | 0.4 | 0.5 | unvalued: set not in the sim |  |

## chest (28 of 836 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Garb of Conviction (280919) | 18.3 |  |  | 2.2 | 20.5 | 18.7 | 18.4 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 2 | Robe of Withered Boughs (278236) | 20.0 |  |  |  | 20.0 | 20.2 | 20.2 | top, current | yes |
| 3 | Master's Vest of Magic (10246, suffix 990589) | 18.7 |  |  |  | 18.7 | 18.9 | 18.9 | top |  |
| 4 | Master's Robe of Magic (10254, suffix 990589) | 18.7 |  |  |  | 18.7 | 18.9 | 18.9 | top |  |
| 5 | Eternal Chestguard of Magic (14328, suffix 990589) | 18.7 |  |  |  | 18.7 | 18.9 | 18.9 | top |  |
| 6 | Eternal Wraps of Magic (14336, suffix 990589) | 18.7 |  |  |  | 18.7 | 18.9 | 18.9 | top |  |
| 7 | High Councillor's Tunic of Magic (10135, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.4 | 18.4 | top |  |
| 8 | High Councillor's Robe of Magic (10143, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.4 | 18.4 | top |  |
| 9 | Resplendent Tunic of Magic (14318, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.4 | 18.4 | top |  |
| 10 | Resplendent Robes of Magic (14326, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.4 | 18.4 | top |  |
| 11 | Robe of Everlasting Night (18385) | 18.0 |  |  |  | 18.0 | 18.2 | 18.2 | top |  |
| 12 | Elegant Robes of Magic (10215, suffix 990568) | 17.6 |  |  |  | 17.6 | 17.8 | 17.8 | top |  |
| 13 | Elegant Tunic of Magic (10218, suffix 990568) | 17.6 |  |  |  | 17.6 | 17.8 | 17.8 | top |  |
| 14 | Celestial Tunic of Magic (14308, suffix 990568) | 17.6 |  |  |  | 17.6 | 17.8 | 17.8 | top |  |
| 15 | Celestial Silk Robes of Magic (14317, suffix 990568) | 17.6 |  |  |  | 17.6 | 17.8 | 17.8 | top |  |
| 16 | Alanna's Embrace (13314) | 17.2 |  |  |  | 17.2 | 17.5 | 17.5 | top |  |
| 17 | The Postmaster's Tunic (13388) | 14.9 |  |  | 1.6 | 16.5 | 16.7 | 16.7 | top |  |
| 18 | Councillor's Robes of Magic (10102, suffix 990537) | 16.5 |  |  |  | 16.5 | 16.7 | 16.7 | top |  |
| 19 | Councillor's Tunic of Magic (10104, suffix 990537) | 16.5 |  |  |  | 16.5 | 16.7 | 16.7 | top |  |
| 20 | Bonecaster's Shroud of Magic (14303, suffix 990537) | 16.5 |  |  |  | 16.5 | 16.7 | 16.7 | top |  |
| 21 | Bonecaster's Vest of Magic (14306, suffix 990537) | 16.5 |  |  |  | 16.5 | 16.7 | 16.7 | top |  |
| 27 | Robes of Conviction (280912) | 14.4 |  |  | 1.5 | 15.9 | 16.1 | 16.0 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 28 | Magister's Robes (16688) | 12.6 |  |  | 3.3 | 15.9 | 15.9 | 15.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Necropile Robe (14626) | 12.4 |  |  | 3.1 | 15.5 | 15.8 | 15.8 | set partner |  |
| 47 | Devout Robe (16690) | 10.2 |  |  | 3.3 | 13.4 | 13.5 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Dreadmist Robe (16700) | 5.8 |  |  | 3.3 | 9.1 | 9.1 | 9.1 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 77 | Ironweave Robe (22301) | 3.6 |  |  |  | 3.6 | 3.7 | 3.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 99 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (22 of 309 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Dryad's Wrist Bindings (19595) | 14.5 |  |  |  | 14.5 | 14.7 | 14.7 | top, current | yes |
| 2 | Dryad's Wrist Bindings (19596) | 13.0 |  |  |  | 13.0 | 13.1 | 13.1 | top |  |
| 3 | Moonwake Bands (278210) | 11.7 |  |  |  | 11.7 | 11.9 | 11.9 | top |  |
| 4 | Virtuous Wraps (226953) | 7.7 |  |  | 3.3 | 11.1 | 11.2 | 11.1 | top |  |
| 5 | High Councillor's Bracers of Magic (10136, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 6 | Master's Bracers of Magic (10248, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 7 | Eternal Bindings of Magic (14330, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 8 | Shackles of Lost Sisters (278505) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 9 | Virtuous Bracers (226949) | 6.4 |  |  | 3.3 | 9.7 | 9.8 | 9.8 | top |  |
| 10 | Sublime Wristguards (18497) | 9.2 |  |  |  | 9.2 | 9.3 | 9.3 | top |  |
| 11 | Necropile Cuffs (14629) | 6.0 |  |  | 3.1 | 9.1 | 9.2 | 9.2 | top |  |
| 12 | Elegant Bracers of Holy Wrath (10213, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 13 | Resplendent Bracelets of Holy Wrath (14320, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 14 | Dreadmist Bracers (16703) | 5.5 |  |  | 3.3 | 8.8 | 8.9 | 8.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Mardenholde Armbands (278570) | 8.7 |  |  |  | 8.7 | 8.7 | 8.7 | top |  |
| 16 | Councillor's Cuffs of Holy Wrath (10096, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 17 | Mystical Bracers of Holy Wrath (10173, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 18 | Bonecaster's Bindings of Holy Wrath (14301, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 19 | Celestial Bindings of Holy Wrath (14311, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 20 | Devout Bracers (16697) | 5.0 |  |  | 3.3 | 8.3 | 8.4 | 8.4 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Magister's Bindings (16683) | 3.4 |  |  | 3.3 | 6.7 | 6.7 | 6.7 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 46 | Ironweave Bracers (22313) | 2.5 |  |  |  | 2.5 | 1.9 | 1.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## hands (27 of 363 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Hands (226958) | 14.5 |  |  | 3.3 | 17.8 | 18.0 | 18.0 | top, current | yes |
| 2 | Sandworm Skin Gloves (20716) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top |  |
| 3 | Hands of Power (13253) | 15.1 |  |  |  | 15.1 | 15.3 | 15.3 | top |  |
| 4 | Master's Gloves of Magic (10251, suffix 990447) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 5 | Eternal Gloves of Magic (14333, suffix 990447) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 6 | High Councillor's Gloves of Holy Wrath (10140, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 7 | Resplendent Gauntlets of Holy Wrath (14323, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 8 | Virtuous Mitts (226950) | 8.8 |  |  | 3.3 | 12.1 | 12.3 | 12.2 | top |  |
| 9 | Gloves of Conviction (280920) | 9.8 |  |  | 2.2 | 12.1 | 12.3 | 12.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 10 | Elegant Gloves of Magic (10214, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 11 | Celestial Handwraps of Magic (14314, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 12 | Earth Warder's Gloves (21318) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 13 | Mana Shaping Handwraps (22256) | 11.8 |  |  |  | 11.8 | 11.9 | 11.9 | top |  |
| 14 | Councillor's Gloves of Holy Wrath (10099, suffix 1930) | 11.6 |  |  |  | 11.6 | 11.7 | 11.7 | top |  |
| 14 | Councillor's Gloves of Magic (10099, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 15 | Bonecaster's Gloves of Holy Wrath (14302, suffix 1930) | 11.6 |  |  |  | 11.6 | 11.7 | 11.7 | top |  |
| 15 | Bonecaster's Gloves of Magic (14302, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 16 | Magister's Gloves (16684) | 8.2 |  |  | 3.3 | 11.5 | 11.6 | 11.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Radiant Gloves (254105) | 11.4 |  |  |  | 11.4 | 11.5 | 11.5 | top |  |
| 18 | Last Seer's Handwraps (278508) | 11.3 |  |  |  | 11.3 | 11.4 | 11.4 | top |  |
| 19 | Gloves of Conviction (273921) | 9.0 |  |  | 2.2 | 11.2 | 11.4 | 11.4 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 20 | Mystical Gloves of Magic (10176, suffix 990433) | 11.0 |  |  |  | 11.0 | 11.1 | 11.1 | top |  |
| 23 | Handguards of Conviction (280913) | 9.0 |  |  | 1.5 | 10.4 | 10.6 | 10.6 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 27 | Devout Gloves (16692) | 6.8 |  |  | 3.3 | 10.1 | 10.2 | 10.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | Handguards of Conviction (273925) | 8.1 |  |  | 1.5 | 9.5 | 9.7 | 9.7 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 36 | Dreadmist Wraps (16705) | 5.0 |  |  | 3.3 | 8.3 | 7.2 | 7.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Ironweave Gloves (22304) | 2.7 |  |  |  | 2.7 | 2.8 | 2.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (24 of 317 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 18.8 |  |  |  | 18.8 | 17.7 | 17.5 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 16.8 |  |  |  | 16.8 | 16.9 | 16.9 | top |  |
| 3 | Magician's Cord (272393) | 14.8 |  |  |  | 14.8 | 14.9 | 14.9 | top |  |
| 4 | Belt of Restorative Gales (278272) | 14.5 |  |  |  | 14.5 | 14.7 | 14.7 | top |  |
| 5 | Virtuous Cord (226954) | 10.4 |  |  | 3.3 | 13.8 | 13.9 | 13.9 | top |  |
| 6 | High Councillor's Sash of Holy Wrath (10144, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 7 | Master's Belt of Holy Wrath (10255, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 8 | Eternal Cord of Holy Wrath (14337, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 9 | Defiler's Cloth Girdle (20163) | 11.7 |  |  | 1.0 | 12.7 | 12.8 | 12.8 | top |  |
| 10 | Dreadmist Belt (16702) | 8.8 |  |  | 3.3 | 12.1 | 12.3 | 12.2 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Elegant Belt of Magic (10216, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 12 | Resplendent Belt of Magic (14327, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 13 | Frostwolf Cloth Belt (19090) | 11.9 |  |  |  | 11.9 | 12.0 | 12.0 | top |  |
| 14 | Webwoven Sash (278659) | 12.0 |  |  |  | 12.0 | 11.1 | 10.9 | top |  |
| 15 | Virtuous Belt (226948) | 8.3 |  |  | 3.3 | 11.6 | 11.7 | 11.7 | top |  |
| 16 | Bonecaster's Belt of Holy Wrath (14304, suffix 1930) | 11.6 |  |  |  | 11.6 | 11.7 | 11.7 | top |  |
| 16 | Bonecaster's Belt of Magic (14304, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 17 | Celestial Belt of Holy Wrath (14309, suffix 1930) | 11.6 |  |  |  | 11.6 | 11.7 | 11.7 | top |  |
| 17 | Celestial Belt of Magic (14309, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 18 | Councillor's Sash of Magic (10103, suffix 990433) | 11.0 |  |  |  | 11.0 | 11.1 | 11.1 | top |  |
| 19 | Mystical Belt of Magic (10180, suffix 990433) | 11.0 |  |  |  | 11.0 | 11.1 | 11.1 | top |  |
| 20 | Magister's Belt (16685) | 7.7 |  |  | 3.3 | 11.0 | 11.0 | 11.0 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Devout Belt (16696) | 6.8 |  |  | 3.3 | 10.1 | 10.1 | 10.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 59 | Ironweave Belt (22306) | 2.7 |  |  |  | 2.7 | 2.8 | 2.8 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (29 of 395 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Leggings (226956) | 18.2 |  |  | 3.3 | 21.5 | 21.7 | 21.7 | top, current | yes |
| 2 | Moonscribe Trousers (278520) | 21.3 |  |  |  | 21.3 | 21.5 | 21.4 | top |  |
| 3 | Outrider's Silk Leggings (22747) | 20.5 |  |  |  | 20.5 | 20.8 | 20.8 | top |  |
| 4 | Wildweave Pants (278389) | 20.1 |  |  |  | 20.1 | 19.0 | 18.9 | top |  |
| 5 | Pants of Conviction (280922) | 17.0 |  |  | 2.2 | 19.2 | 19.4 | 19.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 6 | Skyshroud Leggings (13170) | 18.8 |  |  |  | 18.8 | 19.0 | 19.0 | top |  |
| 7 | High Councillor's Pants of Magic (10141, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.4 | 18.4 | top |  |
| 8 | Master's Leggings of Magic (10252, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.4 | 18.4 | top |  |
| 9 | Eternal Sarong of Magic (14334, suffix 990558) | 18.1 |  |  |  | 18.1 | 18.4 | 18.4 | top |  |
| 10 | Pants of Conviction (273920) | 16.0 |  |  | 2.2 | 18.2 | 18.3 | 18.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 11 | Elegant Leggings of Magic (10217, suffix 990568) | 17.6 |  |  |  | 17.6 | 17.8 | 17.8 | top |  |
| 12 | Dreadspun Legwraps (278934) | 17.5 |  |  |  | 17.5 | 17.8 | 17.7 | top |  |
| 13 | Ghostweave Pants (14144) | 16.8 |  |  |  | 16.8 | 17.1 | 17.0 | top |  |
| 14 | Celestial Kilt of Magic (14315, suffix 990537) | 16.5 |  |  |  | 16.5 | 16.7 | 16.7 | top |  |
| 15 | Resplendent Sarong of Magic (14324, suffix 990537) | 16.5 |  |  |  | 16.5 | 16.7 | 16.7 | top |  |
| 16 | Councillor's Pants of Holy Wrath (10101, suffix 1937) | 16.0 |  |  |  | 16.0 | 16.1 | 16.1 | top |  |
| 17 | Bonecaster's Sarong of Holy Wrath (14305, suffix 1937) | 16.0 |  |  |  | 16.0 | 16.1 | 16.1 | top |  |
| 18 | Spiritshroud Leggings (12965) | 15.5 |  |  |  | 15.5 | 15.7 | 15.7 | top |  |
| 19 | Mystical Leggings of Magic (10177, suffix 990298) | 15.4 |  |  |  | 15.4 | 15.6 | 15.6 | top |  |
| 20 | Arachnidian Legguards of Magic (14295, suffix 990298) | 15.4 |  |  |  | 15.4 | 15.6 | 15.6 | top |  |
| 21 | Dreadmist Leggings (16699) | 12.0 |  |  | 3.3 | 15.3 | 15.5 | 15.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | The Postmaster's Trousers (13389) | 12.7 |  |  | 1.6 | 14.4 | 14.5 | 14.5 | set partner |  |
| 28 | Virtuous Skirt (226946) | 10.9 |  |  | 3.3 | 14.2 | 14.4 | 14.3 | set partner |  |
| 29 | Leggings of Conviction (280915) | 12.7 |  |  | 1.5 | 14.2 | 14.4 | 14.3 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 32 | Magister's Leggings (16687) | 10.6 |  |  | 3.3 | 13.9 | 13.0 | 12.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Devout Skirt (16694) | 10.1 |  |  | 3.3 | 13.4 | 13.6 | 13.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Leggings of Conviction (273924) | 11.8 |  |  | 1.5 | 13.3 | 13.5 | 13.5 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 38 | Necropile Leggings (14632) | 9.6 |  |  | 3.1 | 12.7 | 12.8 | 12.8 | set partner |  |
| 63 | Ironweave Pants (22303) | 4.6 |  |  |  | 4.6 | 3.5 | 3.3 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## feet (28 of 369 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Virtuous Slippers (226959) | 16.4 |  |  | 3.3 | 19.7 | 19.9 | 19.9 | top, current | yes |
| 2 | Treads of Conviction (280921) | 13.2 |  |  | 2.2 | 15.5 | 14.5 | 14.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 3 | Treads of Conviction (273923) | 12.2 |  |  | 2.2 | 14.4 | 13.5 | 13.3 | top, unvalued: Raiments of Conviction: 3 piece bonus not modelled |  |
| 4 | Master's Boots of Magic (10247, suffix 990447) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 5 | Necropile Boots (14631) | 10.4 |  |  | 3.1 | 13.5 | 13.7 | 13.7 | top |  |
| 6 | Omnicast Boots (11822) | 13.3 |  |  |  | 13.3 | 13.4 | 13.4 | top |  |
| 7 | Venomspew Footpads (275606) | 13.1 |  |  |  | 13.1 | 13.3 | 13.3 | top |  |
| 8 | Footwraps of the Fallen Watch (278254) | 12.8 |  |  |  | 12.8 | 13.1 | 13.1 | top |  |
| 9 | High Councillor's Boots of Holy Wrath (10137, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 10 | Eternal Boots of Holy Wrath (14329, suffix 1932) | 12.9 |  |  |  | 12.9 | 13.0 | 13.0 | top |  |
| 11 | Dragonrider Boots (18102) | 12.7 |  |  |  | 12.7 | 12.8 | 12.8 | top |  |
| 12 | Virtuous Sandals (226952) | 9.2 |  |  | 3.3 | 12.6 | 12.7 | 12.7 | top |  |
| 13 | Magister's Boots (16682) | 9.3 |  |  | 3.3 | 12.6 | 12.7 | 12.6 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Elegant Boots of Magic (10211, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 15 | Celestial Slippers of Magic (14310, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 16 | Resplendent Boots of Magic (14319, suffix 990392) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | top |  |
| 17 | Councillor's Boots of Holy Wrath (10095, suffix 1930) | 11.6 |  |  |  | 11.6 | 11.7 | 11.7 | top |  |
| 17 | Councillor's Boots of Magic (10095, suffix 990428) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 18 | Dreadmist Sandals (16704) | 7.9 |  |  | 3.3 | 11.2 | 11.3 | 11.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Mystical Boots of Magic (10179, suffix 990433) | 11.0 |  |  |  | 11.0 | 11.1 | 11.1 | top |  |
| 20 | Bonecaster's Boots of Magic (14299, suffix 990433) | 11.0 |  |  |  | 11.0 | 11.1 | 11.1 | top |  |
| 23 | Boots of Conviction (280914) | 9.3 |  |  | 1.5 | 10.8 | 10.8 | 10.8 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 29 | The Postmaster's Treads (13391) | 8.6 |  |  | 1.6 | 10.3 | 10.4 | 10.4 | set partner |  |
| 30 | Boots of Conviction (273927) | 8.4 |  |  | 1.5 | 9.8 | 9.9 | 9.8 | unvalued: Vestments of Conviction: 3 piece bonus not modelled |  |
| 31 | Devout Sandals (16691) | 6.3 |  |  | 3.3 | 9.6 | 9.7 | 9.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Defiler's Cloth Boots (20159) | 8.4 |  |  | 1.0 | 9.4 | 9.5 | 9.5 | set partner |  |
| 52 | Stormcloth Boots (10039) | 4.7 |  |  |  | 4.7 | 4.8 | 4.8 | unvalued: set not in the sim |  |
| 56 | Ironweave Boots (22311) | 3.7 |  |  |  | 3.7 | 2.6 | 2.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## finger (25 of 631 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Warden's Signet of Brilliance (275982) | 12.5 |  |  |  | 12.5 | 12.7 | 12.7 | top, current | yes |
| 2 | Maiden's Circle (13001) | 11.8 |  |  |  | 11.8 | 11.9 | 11.9 | top, current | yes |
| 3 | Watcher's Signet of Brilliance (275977) | 11.4 |  |  |  | 11.4 | 11.5 | 11.5 | top |  |
| 4 | Eye of Orgrimmar (12545) | 11.3 |  |  |  | 11.3 | 11.4 | 11.4 | top |  |
| 5 | Purified Loop (278927) | 11.1 |  |  |  | 11.1 | 11.2 | 11.2 | top |  |
| 6 | The Postmaster's Seal (13392) | 9.3 |  |  | 1.6 | 11.0 | 11.1 | 11.1 | top |  |
| 7 | Jereman's Bauble (275738) | 11.0 |  |  |  | 11.0 | 11.1 | 11.0 | top |  |
| 8 | Band of the Damned (276073) | 10.8 |  |  |  | 10.8 | 10.9 | 10.9 | top |  |
| 9 | Ring of Violet Diamonds (278921) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | top |  |
| 10 | Astraea's Promise (278498) | 9.8 |  |  |  | 9.8 | 10.0 | 10.0 | top |  |
| 11 | Band of the Bound Wyrm (278395) | 9.8 |  |  |  | 9.8 | 8.5 | 8.3 | top |  |
| 12 | Votive Ring (278519) | 9.4 |  |  |  | 9.4 | 9.5 | 9.5 | top |  |
| 13 | Ring of Feral Hunger (279512) | 9.2 |  |  |  | 9.2 | 9.3 | 9.3 | top |  |
| 14 | Don Mauricio's Band of Domination (22433) | 9.2 |  |  |  | 9.2 | 9.3 | 9.2 | top |  |
| 15 | Dragonslayer's Signet (18403) | 8.9 |  |  |  | 8.9 | 8.9 | 8.8 | top |  |
| 16 | Advisor's Ring (19518) | 8.7 |  |  |  | 8.7 | 8.9 | 8.9 | top |  |
| 17 | Warden's Signet of Resolve (275983) | 8.6 |  |  |  | 8.6 | 8.8 | 8.8 | top |  |
| 18 | Rune Band of Wizardry (22339) | 8.7 |  |  |  | 8.7 | 7.6 | 7.5 | top |  |
| 19 | Channeler's Ring (272406) | 8.7 |  |  |  | 8.7 | 7.5 | 7.3 | top |  |
| 20 | Blood of the Martyr (17045) | 8.6 |  |  |  | 8.6 | 8.7 | 8.7 | top |  |
| 21 | Deep Rooted Ring (19109) | 8.6 |  |  |  | 8.6 | 8.7 | 8.7 | top |  |
| 22 | Tracker's Signet of Brilliance (275973) | 8.6 |  |  |  | 8.6 | 8.6 | 8.6 | top |  |
| 88 | Signet of the Soulless Rider (284102) | 1.8 |  |  |  | 1.8 | 1.3 | 1.2 | unvalued: set not in the sim |  |
| 138 | Band of the Better Half (284716) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: set not in the sim |  |
| 156 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (55 of 117 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, current | yes |
| 2 | Weakness Analyzer (272438) | 9.9 | 0.9 |  |  | 10.8 | 10.9 | 10.9 | top, current | yes |
| 3 | Briarwood Reed (12930) | 8.2 |  |  |  | 8.2 | 8.3 | 8.3 | top |  |
| 4 | Zarla's Snack Pouch (276744) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 5 | Eye of the Beast (13968) | 2.8 | 3.0 |  |  | 5.9 | 5.9 | 5.8 | top |  |
| 6 | Jewel of the Guard Captain (270225) | 5.8 |  |  |  | 5.8 | 5.9 | 5.8 | top |  |
| 7 | Blackhand's Breadth (13965) | 2.8 | 3.0 |  |  | 5.8 | 5.8 | 5.7 | top |  |
| 8 | Draconic Infused Emblem (22268) | 0.0 | 5.7 |  |  | 5.7 | 5.7 | 5.7 | top |  |
| 9 | Smokey's Lighter (13171) | 0.0 | 5.2 |  |  | 5.2 | 5.2 | 5.2 | top |  |
| 10 | Everlook Pathcarver (274759) | 0.0 | 5.1 |  |  | 5.1 | 5.1 | 5.1 | top |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 12 | Infernal Lasso (219345) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | top, unvalued: unmodelled use |  |
| 13 | Serenity Field (272439) | 3.8 | 0.5 |  |  | 4.3 | 4.4 | 4.4 | top |  |
| 14 | Bolt's Charged Eyeball (280032) | 0.0 | 3.9 |  |  | 3.9 | 3.9 | 3.9 | top |  |
| 15 | Royal Seal of Eldre'Thalas (18469) | 3.8 |  |  |  | 3.8 | 3.9 | 3.9 | top |  |
| 16 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 3.8 |  |  | 3.8 | 3.8 | 3.8 | top |  |
| 17 | Second Wind (11819) | 2.7 | 0.8 |  |  | 3.5 | 3.5 | 3.5 | top |  |
| 18 | Uther's Strength (11302) | 3.3 |  |  |  | 3.3 | 3.3 | 3.3 | top |  |
| 19 | Burst of Knowledge (11832) | 1.5 | 0.9 |  |  | 2.4 | 2.5 | 2.5 | top |  |
| 20 | Shard of the Scale (17064) | 1.9 |  |  |  | 1.9 | 2.0 | 2.0 | top |  |
| 22 | Ankh of Life (1713) | 1.5 |  |  |  | 1.5 | 1.6 | 1.5 | unvalued: unmodelled use |  |
| 32 | Cannonball Runner (13382) | 0.7 |  |  |  | 0.7 | 0.1 | 0.0 | unvalued: unmodelled use |  |
| 34 | Defiler's Talisman (20072) | 0.4 |  |  |  | 0.4 | 0.4 | 0.4 | unvalued: unmodelled use |  |
| 37 | Defiler's Talisman (21115) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |
| 42 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 43 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 44 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 46 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 52 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 60 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 68 | Frostwolf Insignia Rank 3 (17906) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Frostwolf Insignia Rank 4 (17907) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Frostwolf Insignia Rank 5 (17908) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Frostwolf Insignia Rank 6 (17909) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 90 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 98 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (38 of 551 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 58.6 |  |  |  | 58.6 | 59.5 | 59.5 | top, top two-hand |  |
| 2 | Ironbark Staff (20220) | 57.1 |  |  |  | 57.1 | 57.7 | 57.6 | top, top two-hand |  |
| 3 | Headmaster's Charge (13937) | 52.8 | 1.1 |  |  | 53.9 | 54.8 | 54.9 | top, top two-hand |  |
| 4 | Hand of Edward the Odd (2243) | 52.9 |  |  |  | 52.9 | 53.5 | 53.5 | top, top one-hand, current | yes |
| 5 | Astralthorn Dagger (278454) | 52.4 |  |  |  | 52.4 | 53.2 | 53.2 | top, top one-hand |  |
| 6 | Dream's Divide (279513) | 52.9 |  |  |  | 52.9 | 52.3 | 52.2 | top, top one-hand |  |
| 7 | Mindfang (20214) | 51.4 |  |  |  | 51.4 | 52.0 | 52.0 | top, top one-hand |  |
| 8 | Rod of the Ogre Magi (18534) | 47.5 |  |  |  | 47.5 | 48.1 | 48.0 | top, top two-hand |  |
| 9 | Whiteout Staff (19101) | 45.6 |  |  |  | 45.6 | 46.1 | 46.1 | top, top two-hand |  |
| 10 | Stoneflower Staff (18353) | 45.3 |  |  |  | 45.3 | 45.7 | 45.6 | top, top two-hand |  |
| 11 | Nanaya's Control Spire (280023) | 44.8 |  |  |  | 44.8 | 45.4 | 45.4 | top, top two-hand |  |
| 12 | Lord Valthalak's Staff of Command (22335) | 45.1 |  |  |  | 45.1 | 44.4 | 44.2 | top, top two-hand |  |
| 13 | Trindlehaven Staff (13161) | 44.2 |  |  |  | 44.2 | 44.7 | 44.7 | top, top two-hand |  |
| 14 | Hand of the Zealous (276397) | 43.5 |  |  |  | 43.5 | 44.0 | 44.0 | top, top two-hand |  |
| 15 | Dancing Sliver (15854) | 43.0 |  |  |  | 43.0 | 43.6 | 43.5 | top |  |
| 16 | Staff of Sorrow (280082) | 43.4 |  |  |  | 43.4 | 42.2 | 41.9 | top |  |
| 17 | Darkspear Insurgent's Spellblade (272083) | 42.3 |  |  |  | 42.3 | 42.8 | 42.8 | top, top one-hand |  |
| 18 | Witchblade (13964) | 41.4 |  |  |  | 41.4 | 41.9 | 41.9 | top, top one-hand |  |
| 19 | Wisepaw Totem (274420) | 40.7 |  |  |  | 40.7 | 41.2 | 41.1 | top |  |
| 20 | Blade of Eternal Darkness (17780) | 34.0 | 6.6 |  |  | 40.6 | 41.1 | 41.1 | top, top one-hand |  |
| 22 | Elderwild Construction Hammer (281586) | 39.8 |  |  |  | 39.8 | 40.3 | 40.3 | top one-hand |  |
| 23 | Grove Subjugator's Blade (287034) | 39.1 |  |  |  | 39.1 | 39.5 | 39.5 | top one-hand |  |
| 24 | Spire of the Stoneshaper (12532) | 38.6 |  |  |  | 38.6 | 39.1 | 39.1 | unvalued: unmodelled use |  |
| 25 | Mastersmith's Hammer (18048) | 39.0 |  |  |  | 39.0 | 38.3 | 38.2 | top one-hand |  |
| 27 | Energetic Rod (18321) | 38.2 |  |  |  | 38.2 | 38.7 | 38.7 | top one-hand |  |
| 84 | The Unstoppable Force (19323) | 6.2 |  |  |  | 6.2 | 6.2 | 6.1 | unvalued: unmodelled chance on hit |  |
| 118 | Fist of Stone (17733) | 1.0 |  |  |  | 1.0 | 1.0 | 1.0 | unvalued: unmodelled chance on hit |  |
| 147 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 154 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 155 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 156 | Fist of the Damned (10804) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 158 | Dark Iron Pulverizer (11608) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 164 | The Judge's Gavel (12528) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 170 | Serenity (12781) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 174 | Hammer of the Titans (12796) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 180 | Malown's Slam (13393) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 190 | Princess Theradras' Scepter (17766) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 191 | Fist of Stone (17943) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (23 of 529 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Therazane's Touch (19315) | 15.9 |  |  |  | 15.9 | 16.1 | 16.1 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 14.5 |  |  |  | 14.5 | 14.6 | 14.6 | top, unvalued: unmodelled use |  |
| 3 | Spirit of Aquementas (11904) | 11.5 |  |  |  | 11.5 | 11.7 | 11.7 | top |  |
| 4 | Tome of the Lost (22253) | 11.3 |  |  |  | 11.3 | 11.4 | 11.4 | top |  |
| 5 | Obsidian Bauble (18316) | 11.2 |  |  |  | 11.2 | 11.2 | 11.2 | top |  |
| 6 | High Councillor's Scepter of Magic (15941, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | top |  |
| 7 | Master's Rod of Magic (15942, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | top |  |
| 8 | Eternal Rod of Magic (15989, suffix 990400) | 10.4 |  |  |  | 10.4 | 10.6 | 10.6 | top |  |
| 9 | Elegant Scepter of Magic (15940, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 10 | Bonecaster's Star of Magic (15986, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 11 | Astral Orb of Magic (15987, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 12 | Resplendent Orb of Magic (15988, suffix 990410) | 9.9 |  |  |  | 9.9 | 10.0 | 10.0 | top |  |
| 13 | Mystical Orb of Holy Wrath (15938, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 14 | Councillor's Scepter of Holy Wrath (15939, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 15 | Opulent Scepter of Holy Wrath (15984, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 16 | Arachnidian Branch of Holy Wrath (15985, suffix 1926) | 8.9 |  |  |  | 8.9 | 9.0 | 9.0 | top |  |
| 17 | Despair's End (278405) | 8.7 |  |  |  | 8.7 | 8.7 | 8.7 | top |  |
| 18 | Abjurer's Crystal of Holy Wrath (9944, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 19 | Duskwoven Branch of Holy Wrath (15936, suffix 1925) | 8.5 |  |  |  | 8.5 | 8.5 | 8.5 | top |  |
| 20 | Glowing Black Orb (20694) | 8.3 |  |  |  | 8.3 | 8.3 | 8.3 | top |  |
| 35 | Book of the Dead (13353) | 5.7 |  |  |  | 5.7 | 5.8 | 5.7 | unvalued: unmodelled use |  |
| 45 | Lapidis Tankard of Tidesippe (4696) | 2.8 |  |  |  | 2.8 | 2.9 | 2.9 | unvalued: unmodelled use |  |
| 63 | Furbolg Medicine Pouch (16768) | 0.3 |  |  |  | 0.3 | 0.3 | 0.4 | unvalued: unmodelled use |  |

## ranged (20 of 177 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 8.5 |  |  |  | 8.5 | 8.6 | 8.6 | top |  |
| 2 | Bonecreeper Stylus (13938) | 6.9 |  |  |  | 6.9 | 6.9 | 6.9 | top |  |
| 3 | Ritssyn's Wand of Bad Mojo (22408) | 6.2 |  |  |  | 6.2 | 6.3 | 6.3 | top, current | yes |
| 4 | Oblivion's Touch (18761) | 6.1 |  |  |  | 6.1 | 6.2 | 6.1 | top |  |
| 5 | Lunar Wand of Magic (15283, suffix 990144) | 6.0 |  |  |  | 6.0 | 6.1 | 6.1 | top |  |
| 6 | Sorrow's Reflection (278667) | 5.4 |  |  |  | 5.4 | 5.4 | 5.4 | top |  |
| 7 | Glowstar Rod of Magic (15281, suffix 990148) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 8 | Dragon Finger of Magic (15282, suffix 990148) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 9 | Lethtendris's Wand (18301) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 10 | Greater Eternal Wand (249237) | 4.9 |  |  |  | 4.9 | 5.0 | 5.0 | top |  |
| 11 | Torch of Light (279246) | 4.7 |  |  |  | 4.7 | 4.8 | 4.8 | top |  |
| 12 | Felflick's Fire Flicker (275837) | 4.5 |  |  |  | 4.5 | 4.6 | 4.6 | top |  |
| 13 | Ivory Wand of Holy Wrath (15279, suffix 1919) | 4.5 |  |  |  | 4.5 | 4.5 | 4.5 | top |  |
| 14 | Wizard's Hand of Holy Wrath (15280, suffix 1919) | 4.5 |  |  |  | 4.5 | 4.5 | 4.5 | top |  |
| 15 | Lesser Eternal Wand (249232) | 4.4 |  |  |  | 4.4 | 4.5 | 4.5 | top |  |
| 16 | Wand of Pale Light (278305) | 4.1 |  |  |  | 4.1 | 4.2 | 4.3 | top |  |
| 17 | Wand of Eternal Light (22254) | 3.0 |  |  |  | 3.0 | 3.1 | 3.0 | top |  |
| 18 | Noxious Shooter (17745) | 2.9 |  |  |  | 2.9 | 3.0 | 3.0 | top |  |
| 19 | Tidesong Wand (276735) | 2.2 |  |  |  | 2.2 | 2.2 | 2.1 | top |  |
| 20 | Sparklance Wand (280031) | 1.9 |  |  |  | 1.9 | 1.9 | 1.9 | top |  |


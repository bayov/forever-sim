# Shortlist: mage_fire

Made 2026-12-17 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `b47c0659f58b0ddca309`, in 1m16s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.6% (above 16% spell hit).

Final set: spell hit 16.7% (above 16% spell hit).

Weights per point (the six largest):

- current: Crit 8.4452, SpellHaste -4.5016, Hit 2.6946, SpellPenetration 1.6283, SpellPower 0.7375, SpellDamage 0.7375
- below 16% spell hit: Hit 11.3692, Crit 7.6653, SpellHaste -4.6111, SpellPenetration 1.5524, SpellPower 0.7055, SpellDamage 0.7055
- above 16% spell hit: Crit 7.6711, SpellHaste -5.2974, SpellPenetration 1.6412, SpellPower 0.7417, SpellDamage 0.7417, FirePower 0.6857

## head (29 of 419 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Crown (280455) | 38.0 |  |  | 5.7 | 43.7 | 41.3 | 42.3 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Sorcerer's Crown (226935) | 38.0 |  |  | 5.0 | 42.9 | 40.5 | 41.6 | top, guide |  |
| 3 | Crown of the Hollow Queen (278615) | 35.6 |  |  |  | 35.6 | 42.5 | 32.5 | top |  |
| 4 | Tempestwing Circlet (278280) | 39.1 |  |  |  | 39.1 | 36.6 | 37.1 | top |  |
| 5 | Spellweaver's Turban (22267) | 29.2 |  |  |  | 29.2 | 36.9 | 26.4 | top, guide |  |
| 6 | Netherwind Crown (16914) | 35.9 |  |  |  | 35.9 | 34.3 | 35.0 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 7 | Hood of Twisted Renewal (278247) | 34.9 |  |  |  | 34.9 | 32.5 | 32.6 | top |  |
| 8 | Eye of Flame (3075) | 34.6 |  |  |  | 34.6 | 33.1 | 34.3 | top, guide |  |
| 9 | Circlet of Preserved Moments (278940) | 30.9 |  |  |  | 30.9 | 29.2 | 30.3 | top |  |
| 10 | Eternal Crown of Fiery Wrath (14332, suffix 1903) | 28.0 |  |  |  | 28.0 | 26.7 | 28.1 | top |  |
| 11 | High Councillor's Circlet of Fiery Wrath (10139, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 12 | Master's Hat of Fiery Wrath (10250, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 13 | Celestial Crown of Fiery Wrath (14312, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 14 | Resplendent Circlet of Fiery Wrath (14322, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 15 | Crimson Felt Hat (18727) | 27.4 |  |  |  | 27.4 | 26.3 | 27.1 | top, guide |  |
| 16 | Elegant Circlet of Fiery Wrath (10219, suffix 1900) | 25.2 |  |  |  | 25.2 | 24.1 | 25.4 | top |  |
| 17 | Bonecaster's Crown of Fiery Wrath (14307, suffix 1900) | 25.2 |  |  |  | 25.2 | 24.1 | 25.4 | top |  |
| 18 | Dreadmist Mask (16698) | 20.7 |  |  | 4.4 | 25.1 | 24.1 | 24.4 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Councillor's Circlet of Fiery Wrath (10097, suffix 1899) | 24.6 |  |  |  | 24.6 | 23.5 | 24.7 | top |  |
| 20 | Mystical Headwrap of Fiery Wrath (10175, suffix 1899) | 24.6 |  |  |  | 24.6 | 23.5 | 24.7 | top |  |
| 21 | Arachnidian Circlet of Fiery Wrath (14293, suffix 1899) | 24.6 |  |  |  | 24.6 | 23.5 | 24.7 | top |  |
| 22 | The Postmaster's Band (13390) | 21.9 |  |  | 2.6 | 24.5 | 23.3 | 23.7 | guide |  |
| 24 | Magister's Crown (16686) | 19.1 |  |  | 4.6 | 23.7 | 22.4 | 22.9 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Cowl of Dark Ambition (280072) | 21.4 |  |  |  | 21.4 | 20.2 | 21.0 | guide |  |
| 31 | Devout Crown (16693) | 16.4 |  |  | 4.6 | 21.0 | 20.2 | 20.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 41 | Mooncloth Circlet (14140) | 15.0 |  |  |  | 15.0 | 14.6 | 14.8 | guide |  |
| 44 | Ironweave Cowl (22302) | 13.6 |  |  |  | 13.6 | 12.8 | 13.2 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 64 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (28 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 25.1 |  |  |  | 25.1 | 33.6 | 22.1 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 24.4 |  |  |  | 24.4 | 22.9 | 23.7 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 12.3 |  |  |  | 12.3 | 20.4 | 9.4 | top, guide |  |
| 4 | Onyxia Tooth Pendant (18404) | 11.1 |  |  |  | 11.1 | 19.0 | 7.7 | top |  |
| 5 | Star of Mystaria (12103) | 7.2 |  |  |  | 7.2 | 18.3 | 3.4 | top, guide |  |
| 6 | Hunter's Trophy (278980) | 4.3 |  |  |  | 4.3 | 18.2 | 0.0 | top |  |
| 7 | Orb of the Darkmoon (19426) | 17.5 |  |  |  | 17.5 | 16.9 | 17.5 | top, guide |  |
| 8 | Skywarden Pendant (278298) | 6.9 |  |  |  | 6.9 | 15.2 | 3.8 | top |  |
| 9 | Lady Maye's Pendant (14558) | 15.1 |  |  |  | 15.1 | 14.1 | 14.6 | top, guide |  |
| 10 | Umbrinoth's Heart (278913) | 15.0 |  |  |  | 15.0 | 14.4 | 14.7 | top |  |
| 11 | Horn of Ve'han (275736) | 3.5 |  |  |  | 3.5 | 14.8 | 0.0 | top |  |
| 12 | Whisperchain Amulet (278453) | 14.3 |  |  |  | 14.3 | 13.3 | 13.6 | top |  |
| 13 | Beads of Ogre Mojo (22149) | 14.0 |  |  |  | 14.0 | 13.2 | 13.7 | top, guide |  |
| 14 | Tempest Talisman (18317) | 13.1 |  |  |  | 13.1 | 12.1 | 12.1 | top |  |
| 15 | Demon Worshipper's Necklace (287035) | 12.9 |  |  |  | 12.9 | 12.1 | 12.5 | top |  |
| 16 | Emberfury Talisman (12929) | 12.9 |  |  |  | 12.9 | 11.9 | 12.1 | top, guide |  |
| 17 | Locket of Forbidden Love (279498) | 12.7 |  |  |  | 12.7 | 11.5 | 11.5 | top |  |
| 18 | Jeweled Amulet of Cainwyn (1443) | 12.6 |  |  |  | 12.6 | 12.0 | 12.0 | top |  |
| 19 | Archlight Talisman (15856) | 12.5 |  |  |  | 12.5 | 11.8 | 12.3 | top |  |
| 20 | Everstaring Abomination Eye (284097) | 3.7 |  |  |  | 3.7 | 12.4 | 0.9 | top |  |
| 21 | Museum Keeper's Chain (281636) | 11.8 |  |  |  | 11.8 | 11.1 | 11.5 | top |  |
| 22 | Seed of Unreason (278271) | 11.7 |  |  |  | 11.7 | 10.7 | 10.7 | top |  |
| 26 | Illegible Dogtags (274384) | 11.1 |  |  |  | 11.1 | 10.5 | 11.0 | top |  |
| 27 | Elder Magus Pendant (18397) | 10.0 |  |  |  | 10.0 | 9.5 | 9.6 | top |  |
| 28 | Prismatic Pendant of the Elder (12048, suffix 990397) | 10.0 |  |  |  | 10.0 | 9.5 | 9.5 | top |  |
| 29 | Pebble of Kajaro (19599) | 9.8 |  |  |  | 9.8 | 9.3 | 9.5 | top |  |
| 69 | Lei of Lilies (1315) | 2.4 |  |  |  | 2.4 | 2.6 | 2.2 | unvalued: unmodelled use |  |
| 70 | Lady Alizabeth's Pendant (13002) | 2.4 |  |  |  | 2.4 | 2.6 | 2.2 | guide |  |

## shoulder (31 of 369 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 31.7 |  |  |  | 31.7 | 43.1 | 27.0 | top |  |
| 2 | Manaflare Mantle (280454) | 26.1 |  |  | 5.7 | 31.8 | 39.3 | 28.9 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 3 | Dreamless Sky Epaulets (278441) | 26.2 |  |  |  | 26.2 | 37.1 | 22.0 | top |  |
| 4 | Manaflare Mantle (273906) | 22.9 |  |  | 5.7 | 28.6 | 35.3 | 26.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 5 | Rugged Mantle of the Timbermaw (227808) | 33.9 |  |  |  | 33.9 | 31.8 | 32.8 | top |  |
| 6 | Mantle of the Timbermaw (19050) | 25.7 |  |  |  | 25.7 | 24.0 | 24.7 | top, guide |  |
| 7 | Spritewing Mantle (278263) | 25.3 |  |  |  | 25.3 | 23.5 | 23.9 | top |  |
| 8 | Sorcerer's Mantle (226936) | 19.5 |  |  | 5.0 | 24.4 | 22.9 | 23.2 | top, guide |  |
| 9 | Shroud of the Nathrezim (18720) | 20.8 |  |  |  | 20.8 | 19.4 | 19.4 | top, guide |  |
| 10 | Burial Shawl (18681) | 20.6 |  |  |  | 20.6 | 19.5 | 20.2 | top, guide |  |
| 11 | Master's Mantle of Fiery Wrath (10253, suffix 1895) | 20.5 |  |  |  | 20.5 | 19.6 | 20.6 | top |  |
| 12 | Eternal Spaulders of Fiery Wrath (14335, suffix 1895) | 20.5 |  |  |  | 20.5 | 19.6 | 20.6 | top |  |
| 13 | High Councillor's Mantle of Fiery Wrath (10142, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 14 | Elegant Mantle of Fiery Wrath (10210, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 15 | Resplendent Epaulets of Fiery Wrath (14325, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 16 | Highlander's Epaulets (20061) | 16.7 |  |  | 3.1 | 19.8 | 19.1 | 19.3 | top |  |
| 17 | Argent Shoulders (19059) | 19.6 |  |  |  | 19.6 | 18.8 | 19.6 | top, guide |  |
| 18 | Sunderseer Mantle (13185) | 18.8 |  |  |  | 18.8 | 17.9 | 18.2 | top, guide |  |
| 19 | Soulstealer Mantle (13374) | 10.8 |  |  |  | 10.8 | 18.8 | 7.4 | top, guide |  |
| 20 | Theramore Shoulderpads (271953) | 18.7 |  |  |  | 18.7 | 17.5 | 18.0 | top |  |
| 21 | Magister's Mantle (16689) | 14.0 |  |  | 4.6 | 18.6 | 17.6 | 17.9 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Celestial Pauldrons of Fiery Wrath (14316, suffix 1893) | 18.4 |  |  |  | 18.4 | 17.6 | 18.5 | top |  |
| 23 | Dreadmist Mantle (16701) | 13.6 |  |  | 4.4 | 18.0 | 17.2 | 17.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Thuzadin Mantle (22412) | 17.7 |  |  |  | 17.7 | 16.6 | 17.2 | guide |  |
| 28 | Devout Mantle (16695) | 12.1 |  |  | 4.6 | 16.7 | 16.0 | 16.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Necropile Mantle (14633) | 12.1 |  |  | 4.4 | 16.5 | 16.0 | 16.1 | set partner |  |
| 32 | Rotgrip Mantle (17732) | 16.2 |  |  |  | 16.2 | 15.2 | 15.7 | guide |  |
| 37 | Runecloth Shoulders (13867) | 14.3 |  |  |  | 14.3 | 13.5 | 14.0 | guide |  |
| 38 | Diabolic Mantle (18757) | 13.6 |  |  |  | 13.6 | 13.3 | 13.5 | guide |  |
| 44 | Ironweave Mantle (22305) | 10.7 |  |  |  | 10.7 | 10.0 | 10.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 57 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (27 of 994 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 22.6 |  |  |  | 22.6 | 30.4 | 20.1 | top | yes |
| 2 | Astral Veil (278539) | 20.6 |  |  |  | 20.6 | 29.3 | 17.5 | top, current |  |
| 3 | Arcanoweave Cloak (272411) | 17.4 |  |  |  | 17.4 | 25.3 | 14.6 | top, guide |  |
| 4 | Sapphiron Drape (17078) | 21.5 |  |  |  | 21.5 | 20.2 | 20.9 | top |  |
| 5 | Eskhandar's Pelt (18204) | 11.1 |  |  |  | 11.1 | 19.0 | 7.7 | top |  |
| 6 | Archivist Cape of Fiery Wrath (13386, suffix 1889) | 15.9 |  |  |  | 15.9 | 15.4 | 15.9 | top |  |
| 7 | Omenfur Pelt (278962) | 3.5 |  |  |  | 3.5 | 14.8 | 0.0 | top |  |
| 8 | High Councillor's Cloak of Fiery Wrath (10138, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 9 | Master's Cloak of Fiery Wrath (10249, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 10 | Adventurer's Cape of Fiery Wrath (10258, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 11 | Masterwork Cape of Fiery Wrath (10267, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 12 | Mageflame Cloak (13007) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top, guide |  |
| 13 | Eternal Cloak of Fiery Wrath (14331, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 14 | Supreme Cape of Fiery Wrath (15437, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 15 | Hide of the Wild (18510) | 14.0 |  |  |  | 14.0 | 13.2 | 13.8 | top |  |
| 16 | Shroud of Vitality (278317) | 13.9 |  |  |  | 13.9 | 13.4 | 13.5 | top |  |
| 17 | Mighty Cloak of Fiery Wrath (10148, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 18 | Mercurial Cloak of Fiery Wrath (10159, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 19 | Elegant Cloak of Fiery Wrath (10212, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 20 | Nightshade Cloak of Fiery Wrath (10224, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 21 | Resplendent Cloak of Fiery Wrath (14321, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 22 | Magnificent Cloak of Fiery Wrath (15671, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 23 | Triumphant Cloak of Fiery Wrath (15681, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 24 | Shroud of the Exile (15421) | 13.7 |  |  |  | 13.7 | 13.0 | 13.3 | top, guide |  |
| 25 | Spritecaster Cape (11623) | 13.5 |  |  |  | 13.5 | 12.9 | 13.3 | guide |  |
| 26 | Amplifying Cloak (18350) | 13.3 |  |  |  | 13.3 | 13.0 | 13.2 | guide |  |
| 49 | Sunborne Cape (12113) | 10.9 |  |  |  | 10.9 | 10.6 | 10.8 | guide |  |

## chest (30 of 901 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Robes (280450) | 33.9 |  |  | 5.7 | 39.6 | 48.0 | 35.1 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 2 | Robe of Withered Boughs (278236) | 31.9 |  |  |  | 31.9 | 47.9 | 26.3 | top |  |
| 3 | Robe of the Archmage (14152) | 42.3 | 1.2 |  |  | 43.5 | 41.1 | 42.6 | top, current | yes |
| 4 | Vest of Unshackled Beasts (278541) | 38.7 |  |  |  | 38.7 | 36.7 | 38.2 | top |  |
| 5 | Sorcerer's Robes (226932) | 30.9 |  |  | 5.0 | 35.9 | 34.3 | 35.1 | top |  |
| 6 | Robes of Dark Summons (280057) | 20.3 |  |  |  | 20.3 | 35.3 | 15.6 | top, guide |  |
| 7 | Alanna's Embrace (13314) | 32.4 |  |  |  | 32.4 | 30.7 | 32.0 | top, guide |  |
| 8 | Darlissa's Embrace (278964) | 31.9 |  |  |  | 31.9 | 30.5 | 32.1 | top |  |
| 9 | Master's Vest of Fiery Wrath (10246, suffix 1903) | 28.0 |  |  |  | 28.0 | 26.7 | 28.1 | top |  |
| 10 | Master's Robe of Fiery Wrath (10254, suffix 1903) | 28.0 |  |  |  | 28.0 | 26.7 | 28.1 | top |  |
| 11 | Eternal Chestguard of Fiery Wrath (14328, suffix 1903) | 28.0 |  |  |  | 28.0 | 26.7 | 28.1 | top |  |
| 12 | Eternal Wraps of Fiery Wrath (14336, suffix 1903) | 28.0 |  |  |  | 28.0 | 26.7 | 28.1 | top |  |
| 13 | High Councillor's Tunic of Fiery Wrath (10135, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 14 | High Councillor's Robe of Fiery Wrath (10143, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 15 | Resplendent Tunic of Fiery Wrath (14318, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 16 | Resplendent Robes of Fiery Wrath (14326, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 17 | Elegant Robes of Fiery Wrath (10215, suffix 1901) | 26.6 |  |  |  | 26.6 | 25.4 | 26.7 | top |  |
| 18 | Elegant Tunic of Fiery Wrath (10218, suffix 1901) | 26.6 |  |  |  | 26.6 | 25.4 | 26.7 | top |  |
| 19 | Celestial Tunic of Fiery Wrath (14308, suffix 1901) | 26.6 |  |  |  | 26.6 | 25.4 | 26.7 | top |  |
| 20 | Celestial Silk Robes of Fiery Wrath (14317, suffix 1901) | 26.6 |  |  |  | 26.6 | 25.4 | 26.7 | top |  |
| 21 | Robes of Fiery Devastation (279266) | 26.5 |  |  |  | 26.5 | 25.0 | 25.9 | top, guide |  |
| 22 | Robe of Everlasting Night (18385) | 25.5 |  |  |  | 25.5 | 24.3 | 25.2 | guide |  |
| 27 | Magister's Robes (16688) | 20.4 |  |  | 4.6 | 25.0 | 23.8 | 24.1 | guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 28 | The Postmaster's Tunic (13388) | 22.2 |  |  | 2.6 | 24.9 | 23.8 | 24.2 | set partner |  |
| 40 | Robes of the Royal Crown (11924) | 22.6 |  |  |  | 22.6 | 21.6 | 22.2 | guide |  |
| 42 | Necropile Robe (14626) | 17.4 |  |  | 4.4 | 21.8 | 21.0 | 21.3 | set partner |  |
| 48 | Devout Robe (16690) | 16.4 |  |  | 4.6 | 21.0 | 20.2 | 20.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Dreadmist Robe (16700) | 14.2 |  |  | 4.4 | 18.6 | 17.9 | 17.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 74 | Ironweave Robe (22301) | 10.4 |  |  |  | 10.4 | 9.7 | 10.0 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 339 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Court Bindings (279047) | 25.2 |  |  |  | 25.2 | 32.9 | 22.6 | top, current | yes |
| 2 | Moonwake Bands (278210) | 15.7 |  |  |  | 15.7 | 24.0 | 12.9 | top |  |
| 3 | Sorcerer's Bindings (226929) | 15.3 |  |  | 5.0 | 20.3 | 19.5 | 20.1 | top, guide |  |
| 4 | Dryad's Wrist Bindings (19595) | 20.3 |  |  |  | 20.3 | 19.4 | 20.1 | top, guide |  |
| 5 | Bracers of the Unmade King (280208) | 18.5 |  |  |  | 18.5 | 17.5 | 18.3 | top |  |
| 6 | Dryad's Wrist Bindings (19596) | 17.9 |  |  |  | 17.9 | 17.2 | 17.8 | top |  |
| 7 | High Councillor's Bracers of Fiery Wrath (10136, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 8 | Elegant Bracers of Fiery Wrath (10213, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 9 | Master's Bracers of Fiery Wrath (10248, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top, guide |  |
| 10 | Flameweave Cuffs of Fiery Wrath (11766, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 11 | Tearfall Bracers of Fiery Wrath (13409, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 12 | Eternal Bindings of Fiery Wrath (14330, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 13 | Celestial Bindings of Fiery Wrath (14311, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 14 | Resplendent Bracelets of Fiery Wrath (14320, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 15 | Magister's Bindings (16683) | 9.0 |  |  | 4.6 | 13.6 | 13.1 | 13.1 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Sublime Wristguards (18497) | 13.5 |  |  |  | 13.5 | 12.9 | 13.2 | top, guide |  |
| 17 | Necropile Cuffs (14629) | 9.1 |  |  | 4.4 | 13.5 | 13.0 | 13.1 | top |  |
| 18 | Councillor's Cuffs of Fiery Wrath (10096, suffix 1887) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 19 | Mystical Bracers of Fiery Wrath (10173, suffix 1887) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 20 | Bonecaster's Bindings of Fiery Wrath (14301, suffix 1887) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 21 | Dreadmist Bracers (16703) | 8.5 |  |  | 4.4 | 13.0 | 12.5 | 12.6 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Netherflame Cuffs (254065) | 12.2 |  |  |  | 12.2 | 11.7 | 12.0 | guide |  |
| 24 | Devout Bracers (16697) | 7.5 |  |  | 4.6 | 12.1 | 11.8 | 11.7 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Runecloth Cuffs (254123) | 11.8 |  |  |  | 11.8 | 11.1 | 11.5 | guide |  |
| 29 | Manacle Cuffs (11962) | 10.7 |  |  |  | 10.7 | 10.0 | 10.3 | guide |  |
| 36 | Ironweave Bracers (22313) | 4.3 |  |  |  | 4.3 | 8.4 | 2.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 37 | Shallow Bindings (275390) | 8.1 |  |  |  | 8.1 | 7.8 | 8.2 | guide |  |

## hands (27 of 382 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Gloves of Distant Self (278971) | 37.0 |  |  |  | 37.0 | 34.5 | 35.4 | top |  |
| 2 | Manaflare Gloves (280451) | 21.8 |  |  | 5.7 | 27.5 | 36.2 | 24.0 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 3 | Manaflare Gloves (273905) | 18.8 |  |  | 5.7 | 24.5 | 31.5 | 21.6 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 4 | Sorcerer's Gauntlets (226930) | 18.1 |  |  | 5.0 | 23.1 | 31.1 | 19.9 | top, guide |  |
| 5 | Inferno Gloves (18408) | 25.8 |  |  |  | 25.8 | 24.5 | 25.7 | top, guide |  |
| 6 | Sandworm Skin Gloves (20716) | 21.7 |  |  |  | 21.7 | 20.7 | 21.7 | top |  |
| 7 | Hands of Power (13253) | 21.6 |  |  |  | 21.6 | 20.6 | 21.3 | top, guide |  |
| 8 | Dreadmist Wraps (16705) | 8.3 |  |  | 4.4 | 12.7 | 21.2 | 9.5 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Gloves of Flourishing Grace (278407) | 21.0 |  |  |  | 21.0 | 19.4 | 19.8 | top |  |
| 10 | High Councillor's Gloves of Fiery Wrath (10140, suffix 1895) | 20.5 |  |  |  | 20.5 | 19.6 | 20.6 | top |  |
| 11 | Master's Gloves of Fiery Wrath (10251, suffix 1895) | 20.5 |  |  |  | 20.5 | 19.6 | 20.6 | top |  |
| 12 | Eternal Gloves of Fiery Wrath (14333, suffix 1895) | 20.5 |  |  |  | 20.5 | 19.6 | 20.6 | top |  |
| 13 | Elegant Gloves of Fiery Wrath (10214, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 14 | Atal'ai Gloves of Fiery Wrath (10787, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 15 | Celestial Handwraps of Fiery Wrath (14314, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 16 | Resplendent Gauntlets of Fiery Wrath (14323, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 17 | Mirewoven Mitts (278413) | 9.6 |  |  |  | 9.6 | 19.7 | 5.8 | top |  |
| 18 | Compound Gloves (287018) | 10.8 |  |  |  | 10.8 | 19.1 | 8.2 | top, guide |  |
| 19 | Fiery Gloves (254099) | 17.9 |  |  |  | 17.9 | 17.1 | 17.6 | top |  |
| 20 | Councillor's Gloves of Fiery Wrath (10099, suffix 1892) | 17.7 |  |  |  | 17.7 | 16.9 | 17.8 | top |  |
| 21 | Bonecaster's Gloves of Fiery Wrath (14302, suffix 1892) | 17.7 |  |  |  | 17.7 | 16.9 | 17.8 | top |  |
| 22 | Last Seer's Handwraps (278508) | 17.4 |  |  |  | 17.4 | 16.5 | 16.7 | top |  |
| 23 | Magister's Gloves (16684) | 12.6 |  |  | 4.6 | 17.2 | 16.6 | 16.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Mana Shaping Handwraps (22256) | 17.0 |  |  |  | 17.0 | 16.2 | 16.6 | top |  |
| 34 | Devout Gloves (16692) | 10.1 |  |  | 4.6 | 14.7 | 14.4 | 14.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Runecloth Gloves (13863) | 13.6 |  |  |  | 13.6 | 13.0 | 13.3 | guide |  |
| 50 | Ironweave Gloves (22304) | 8.9 |  |  |  | 8.9 | 8.4 | 8.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## waist (28 of 333 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 29.2 |  |  |  | 29.2 | 36.4 | 26.0 | top, current | yes |
| 2 | Belt of the Archmage (18405) | 29.1 |  |  |  | 29.1 | 27.2 | 27.9 | top, guide |  |
| 3 | Webwoven Sash (278659) | 18.1 |  |  |  | 18.1 | 25.9 | 15.0 | top |  |
| 4 | Cincture of Possession (278428) | 25.1 |  |  |  | 25.1 | 23.7 | 24.7 | top |  |
| 5 | Highlander's Cloth Girdle (20047) | 21.0 |  |  | 3.1 | 24.1 | 22.7 | 23.2 | top |  |
| 6 | Ban'thok Sash (11662) | 15.2 |  |  |  | 15.2 | 23.2 | 12.3 | top, guide |  |
| 7 | Sorcerer's Belt (226934) | 18.1 |  |  | 5.0 | 23.1 | 22.1 | 22.8 | top, guide |  |
| 8 | Magician's Cord (272393) | 22.8 |  |  |  | 22.8 | 21.5 | 22.2 | top, guide |  |
| 9 | Belt of Restorative Gales (278272) | 22.7 |  |  |  | 22.7 | 21.7 | 22.1 | top |  |
| 10 | Master's Belt of Fiery Wrath (10255, suffix 1895) | 20.5 |  |  |  | 20.5 | 19.6 | 20.6 | top |  |
| 11 | Eternal Cord of Fiery Wrath (14337, suffix 1895) | 20.5 |  |  |  | 20.5 | 19.6 | 20.6 | top |  |
| 12 | High Councillor's Sash of Fiery Wrath (10144, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 13 | Elegant Belt of Fiery Wrath (10216, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 14 | Resplendent Belt of Fiery Wrath (14327, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 15 | Dreadmist Belt (16702) | 14.9 |  |  | 4.4 | 19.3 | 18.6 | 18.8 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Magister's Belt (16685) | 14.5 |  |  | 4.6 | 19.1 | 18.1 | 18.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Bonecaster's Belt of Fiery Wrath (14304, suffix 1892) | 17.7 |  |  |  | 17.7 | 16.9 | 17.8 | top |  |
| 18 | Celestial Belt of Fiery Wrath (14309, suffix 1892) | 17.7 |  |  |  | 17.7 | 16.9 | 17.8 | top |  |
| 19 | Dustfeather Sash (12589) | 17.8 |  |  |  | 17.8 | 16.7 | 17.3 | top |  |
| 20 | Clutch of Andros (13956) | 9.7 |  |  |  | 9.7 | 17.8 | 6.4 | top |  |
| 21 | Stormpike Cloth Girdle (19094) | 16.9 |  |  |  | 16.9 | 16.1 | 16.7 | top, guide |  |
| 22 | Highlander's Cloth Girdle (20097) | 16.9 |  |  |  | 16.9 | 15.7 | 16.0 | top |  |
| 23 | Councillor's Sash of Fiery Wrath (10103, suffix 1891) | 16.4 |  |  |  | 16.4 | 15.6 | 16.5 | top |  |
| 24 | Mystical Belt of Fiery Wrath (10180, suffix 1891) | 16.4 |  |  |  | 16.4 | 15.6 | 16.5 | top |  |
| 26 | Devout Belt (16696) | 11.7 |  |  | 4.6 | 16.3 | 15.7 | 15.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 27 | Fiery Waistcord (254085) | 16.3 |  |  |  | 16.3 | 15.4 | 16.1 | guide |  |
| 33 | Sash of the Burning Heart (11807) | 14.8 |  |  |  | 14.8 | 14.2 | 14.5 | guide |  |
| 46 | Ironweave Belt (22306) | 8.9 |  |  |  | 8.9 | 8.4 | 8.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |

## legs (30 of 421 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 31.9 |  |  |  | 31.9 | 44.3 | 27.1 | top |  |
| 2 | Dreadspun Legwraps (278934) | 31.6 |  |  |  | 31.6 | 42.9 | 26.6 | top |  |
| 3 | Manaflare Pants (280453) | 35.0 |  |  | 5.7 | 40.7 | 39.0 | 40.0 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 4 | Moonscribe Trousers (278520) | 33.6 |  |  |  | 33.6 | 40.5 | 30.1 | top |  |
| 5 | Manaflare Pants (273904) | 31.3 |  |  | 5.7 | 37.0 | 35.5 | 36.5 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 6 | Sorcerer's Leggings (226933) | 24.4 |  |  | 5.0 | 29.3 | 37.0 | 26.1 | top, guide |  |
| 7 | Sentinel's Silk Leggings (22752) | 29.2 |  |  |  | 29.2 | 27.9 | 28.7 | top, guide |  |
| 8 | Magister's Leggings (16687) | 16.5 |  |  | 4.6 | 21.1 | 28.4 | 18.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | Master's Leggings of Fiery Wrath (10252, suffix 1903) | 28.0 |  |  |  | 28.0 | 26.7 | 28.1 | top |  |
| 10 | High Councillor's Pants of Fiery Wrath (10141, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 11 | Elegant Leggings of Fiery Wrath (10217, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 12 | Eternal Sarong of Fiery Wrath (14334, suffix 1902) | 27.3 |  |  |  | 27.3 | 26.1 | 27.4 | top |  |
| 13 | Skyshroud Leggings (13170) | 26.5 |  |  |  | 26.5 | 25.2 | 26.3 | top, guide |  |
| 14 | Legwraps of Gathering Flame (278970) | 25.7 |  |  |  | 25.7 | 24.0 | 24.5 | top |  |
| 15 | Councillor's Pants of Fiery Wrath (10101, suffix 1900) | 25.2 |  |  |  | 25.2 | 24.1 | 25.4 | top |  |
| 16 | Celestial Kilt of Fiery Wrath (14315, suffix 1900) | 25.2 |  |  |  | 25.2 | 24.1 | 25.4 | top |  |
| 17 | Resplendent Sarong of Fiery Wrath (14324, suffix 1900) | 25.2 |  |  |  | 25.2 | 24.1 | 25.4 | top |  |
| 18 | Lucid Slumber Leggings (278448) | 25.2 |  |  |  | 25.2 | 24.1 | 24.5 | top |  |
| 19 | Mystical Leggings of Fiery Wrath (10177, suffix 1899) | 24.6 |  |  |  | 24.6 | 23.5 | 24.7 | top |  |
| 20 | Arachnidian Legguards of Fiery Wrath (14295, suffix 1899) | 24.6 |  |  |  | 24.6 | 23.5 | 24.7 | top |  |
| 21 | Bonecaster's Sarong of Fiery Wrath (14305, suffix 1899) | 24.6 |  |  |  | 24.6 | 23.5 | 24.7 | top |  |
| 24 | Spiritshroud Leggings (12965) | 22.5 |  |  |  | 22.5 | 21.5 | 21.9 | guide |  |
| 27 | The Postmaster's Trousers (13389) | 19.4 |  |  | 2.6 | 22.0 | 21.1 | 21.3 | set partner |  |
| 28 | Dreadmist Leggings (16699) | 17.4 |  |  | 4.4 | 21.8 | 21.2 | 21.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 32 | Devout Skirt (16694) | 15.1 |  |  | 4.6 | 19.7 | 19.2 | 19.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 34 | Leggings of Curation (280025) | 19.1 |  |  |  | 19.1 | 18.6 | 18.9 | guide |  |
| 36 | Necropile Leggings (14632) | 14.5 |  |  | 4.4 | 18.8 | 18.1 | 18.1 | set partner |  |
| 39 | Incanter's Pantaloons (270127) | 17.1 |  |  |  | 17.1 | 16.4 | 16.6 | guide |  |
| 41 | Ironweave Pants (22303) | 8.2 |  |  |  | 8.2 | 16.4 | 5.1 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 49 | Runecloth Pants (13865) | 13.6 |  |  |  | 13.6 | 13.3 | 13.4 | guide |  |

## feet (30 of 389 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 25.4 |  |  | 5.7 | 31.1 | 29.8 | 30.9 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Manaflare Boots (273907) | 22.5 |  |  | 5.7 | 28.2 | 27.0 | 28.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Sorcerer's Sandals (226931) | 23.1 |  |  | 5.0 | 28.1 | 27.1 | 27.6 | top, guide |  |
| 4 | Footwraps of Serenity (278455) | 22.8 |  |  |  | 22.8 | 21.5 | 21.5 | top |  |
| 5 | Footpads of Final Judgment (278976) | 22.5 |  |  |  | 22.5 | 21.2 | 22.0 | top |  |
| 6 | Shriekstep Slippers (278463) | 10.5 |  |  |  | 10.5 | 21.2 | 6.4 | top |  |
| 7 | Footwraps of the Fallen Watch (278254) | 21.1 |  |  |  | 21.1 | 20.2 | 20.6 | top |  |
| 8 | Fire Striders (13369) | 20.6 |  |  |  | 20.6 | 19.8 | 20.6 | top, guide |  |
| 9 | Master's Boots of Fiery Wrath (10247, suffix 1895) | 20.5 |  |  |  | 20.5 | 19.6 | 20.6 | top |  |
| 10 | Sayaadstep Sandals (278556) | 20.5 |  |  |  | 20.5 | 19.5 | 19.7 | top |  |
| 11 | Kayser's Boots of Precision (22231) | 12.2 |  |  |  | 12.2 | 20.2 | 9.0 | top, guide |  |
| 12 | High Councillor's Boots of Fiery Wrath (10137, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 13 | Eternal Boots of Fiery Wrath (14329, suffix 1894) | 19.8 |  |  |  | 19.8 | 18.9 | 19.9 | top |  |
| 14 | Omnicast Boots (11822) | 19.1 |  |  |  | 19.1 | 18.1 | 18.9 | top, guide |  |
| 15 | Dragonrider Boots (18102) | 19.1 |  |  |  | 19.1 | 18.1 | 18.7 | top, guide |  |
| 16 | Necropile Boots (14631) | 14.7 |  |  | 4.4 | 19.1 | 18.4 | 18.7 | top |  |
| 17 | Magister's Boots (16682) | 14.0 |  |  | 4.6 | 18.6 | 18.1 | 18.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Elegant Boots of Fiery Wrath (10211, suffix 1893) | 18.4 |  |  |  | 18.4 | 17.6 | 18.5 | top |  |
| 19 | Celestial Slippers of Fiery Wrath (14310, suffix 1893) | 18.4 |  |  |  | 18.4 | 17.6 | 18.5 | top |  |
| 20 | Resplendent Boots of Fiery Wrath (14319, suffix 1893) | 18.4 |  |  |  | 18.4 | 17.6 | 18.5 | top |  |
| 21 | Councillor's Boots of Fiery Wrath (10095, suffix 1892) | 17.7 |  |  |  | 17.7 | 16.9 | 17.8 | top |  |
| 22 | Venomspew Footpads (275606) | 17.5 |  |  |  | 17.5 | 16.9 | 17.5 | top |  |
| 23 | Fiery Sandals (254111) | 16.9 |  |  |  | 16.9 | 16.1 | 16.8 | guide |  |
| 29 | The Postmaster's Treads (13391) | 13.1 |  |  | 2.6 | 15.7 | 15.1 | 15.3 | set partner |  |
| 32 | Dreadmist Sandals (16704) | 10.8 |  |  | 4.4 | 15.3 | 14.9 | 14.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Ironweave Boots (22311) | 6.7 |  |  |  | 6.7 | 15.1 | 3.7 | guide: Ironweave Battlesuit: 4 piece bonus not modelled |  |
| 35 | Highlander's Cloth Boots (20054) | 11.8 |  |  | 3.1 | 14.9 | 14.3 | 14.7 | set partner |  |
| 36 | Devout Sandals (16691) | 9.4 |  |  | 4.6 | 14.0 | 13.7 | 13.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 37 | Ghostweave Boots (254129) | 13.9 |  |  |  | 13.9 | 13.5 | 13.8 | guide |  |
| 54 | Stormcloth Boots (10039) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | unvalued: set not in the sim |  |

## finger (30 of 633 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 23.2 |  |  |  | 23.2 | 32.6 | 19.8 | top | yes |
| 2 | Band of the Bound Wyrm (278395) | 14.6 |  |  |  | 14.6 | 25.4 | 11.1 | top, current | yes |
| 3 | Channeler's Ring (272406) | 14.5 |  |  |  | 14.5 | 22.4 | 11.4 | top, current |  |
| 4 | Warden's Signet of Brilliance (275982) | 21.0 |  |  |  | 21.0 | 19.7 | 20.3 | top, guide |  |
| 5 | Rune Band of Wizardry (22339) | 12.3 |  |  |  | 12.3 | 20.5 | 9.6 | top, guide |  |
| 6 | Flaming Band of Intellect (12926, suffix 176) | 20.0 |  |  |  | 20.0 | 19.0 | 19.8 | top, guide |  |
| 7 | Watcher's Signet of Brilliance (275977) | 19.5 |  |  |  | 19.5 | 18.2 | 18.8 | top |  |
| 8 | Songstone of Ironforge (12543) | 19.1 |  |  |  | 19.1 | 18.2 | 19.0 | top, guide |  |
| 9 | Don Julio's Band (19325) | 11.1 |  |  |  | 11.1 | 19.0 | 7.7 | top |  |
| 10 | Band of Fallen Ambition (280212) | 4.3 |  |  |  | 4.3 | 18.2 | 0.0 | top |  |
| 11 | Ring of Violet Diamonds (278921) | 17.7 |  |  |  | 17.7 | 16.8 | 17.5 | top |  |
| 12 | Dragonslayer's Signet (18403) | 17.6 |  |  |  | 17.6 | 16.3 | 16.6 | top |  |
| 13 | Gloomrunner's Ring (278426) | 4.0 |  |  |  | 4.0 | 17.1 | 0.0 | top |  |
| 14 | Maiden's Circle (13001) | 16.8 |  |  |  | 16.8 | 16.1 | 16.6 | top, guide |  |
| 15 | Ring of Last Light (278311) | 10.6 |  |  |  | 10.6 | 16.8 | 7.7 | top |  |
| 16 | Don Rodrigo's Band (21563) | 16.6 |  |  |  | 16.6 | 15.4 | 15.9 | top |  |
| 17 | Don Mauricio's Band of Domination (22433) | 16.6 |  |  |  | 16.6 | 15.4 | 15.8 | top, guide |  |
| 18 | Ring of Demonic Guile (18314) | 8.0 |  |  |  | 8.0 | 16.5 | 4.9 | top, guide |  |
| 19 | Jereman's Bauble (275738) | 16.2 |  |  |  | 16.2 | 15.5 | 15.9 | top, guide |  |
| 20 | Band of the Damned (276073) | 16.1 |  |  |  | 16.1 | 15.3 | 15.7 | top, guide |  |
| 21 | Astraea's Promise (278498) | 15.9 |  |  |  | 15.9 | 15.3 | 15.4 | top |  |
| 22 | Tracker's Signet of Brilliance (275973) | 15.8 |  |  |  | 15.8 | 14.7 | 15.1 | top |  |
| 23 | The Postmaster's Seal (13392) | 12.6 |  |  | 2.6 | 15.3 | 14.9 | 15.1 | top |  |
| 24 | Initiate's Signet of Brilliance (275969) | 14.3 |  |  |  | 14.3 | 13.3 | 13.6 | top |  |
| 26 | Votive Ring (278519) | 13.6 |  |  |  | 13.6 | 13.0 | 13.2 | top |  |
| 27 | Nighthunt Signet (278547) | 13.3 |  |  |  | 13.3 | 12.6 | 13.1 | top |  |
| 28 | Ring of Feral Hunger (279512) | 13.3 |  |  |  | 13.3 | 12.5 | 13.0 | top |  |
| 29 | Darkened Apotheosis Signet (280213) | 12.9 |  |  |  | 12.9 | 12.2 | 12.7 | top |  |
| 32 | Seal of Rivendare (13345) | 12.1 |  |  |  | 12.1 | 11.4 | 11.7 | guide |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (62 of 120 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 3.2 | 4.4 |  |  | 7.6 | 18.0 | 4.4 | top |  |
| 2 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, current | yes |
| 3 | Weakness Analyzer (272438) | 13.3 | 1.2 |  |  | 14.5 | 13.9 | 14.6 | top, current | yes |
| 4 | Blackhand's Breadth (13965) | 8.4 | 5.6 |  |  | 14.0 | 13.2 | 13.2 | top |  |
| 5 | Bolt's Charged Eyeball (280032) | 0.0 | 13.2 |  |  | 13.2 | 13.2 | 13.2 | top |  |
| 6 | Infernal Lasso (219345) | 5.9 | 6.4 |  |  | 12.3 | 12.1 | 12.3 | top, guide |  |
| 7 | Smolderweb's Eye (13213) | 2.7 |  |  |  | 2.7 | 11.4 | 0.0 | top, guide |  |
| 8 | Briarwood Reed (12930) | 11.1 |  |  |  | 11.1 | 10.6 | 11.1 | top, guide |  |
| 9 | Cleansed Vilebranch Icon (270276) | 10.1 |  |  |  | 10.1 | 9.5 | 9.8 | top, guide |  |
| 10 | Eye of the Beast (13968) | 8.4 | 0.7 |  |  | 9.1 | 8.3 | 8.4 | top, guide |  |
| 11 | Draconic Infused Emblem (22268) | 0.0 | 8.8 |  |  | 8.8 | 8.8 | 8.8 | top, guide |  |
| 12 | Zarla's Snack Pouch (276744) | 8.1 |  |  |  | 8.1 | 7.8 | 8.2 | top, guide |  |
| 13 | Everlook Delivery Bot (274760) | 0.0 | 8.0 |  |  | 8.0 | 8.0 | 8.0 | top |  |
| 14 | Cleansed Vilebranch Medallion (270275) | 1.9 |  |  |  | 1.9 | 8.0 | 0.0 | top, guide |  |
| 15 | Barov Peasant Caller (14023) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 16 | Everlook Pathcarver (274759) | 0.0 | 5.8 |  |  | 5.8 | 5.8 | 5.8 | top |  |
| 17 | Cannonball Runner (13382) | 1.3 |  |  |  | 1.3 | 5.7 | 0.0 | top, unvalued: unmodelled use |  |
| 18 | Smokey's Lighter (13171) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 19 | Serenity Field (272439) | 5.2 | -0.1 |  |  | 5.0 | 4.8 | 5.0 | top |  |
| 20 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 5.0 |  |  | 5.0 | 5.0 | 5.0 | top |  |
| 21 | Uther's Strength (11302) | 4.4 |  |  |  | 4.4 | 4.2 | 4.5 | top |  |
| 22 | Second Wind (11819) | 3.7 | -0.2 |  |  | 3.5 | 3.3 | 3.5 | top |  |
| 23 | Shard of the Scale (17064) | 3.2 |  |  |  | 3.2 | 3.5 | 3.0 | top |  |
| 29 | Ankh of Life (1713) | 2.0 |  |  |  | 2.0 | 2.1 | 1.8 | unvalued: unmodelled use |  |
| 31 | Thunderbrew's Boot Flask (744) | 1.3 |  |  |  | 1.3 | 1.4 | 1.2 | unvalued: unmodelled use |  |
| 35 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 37 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 38 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 49 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 54 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 55 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 56 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 57 | Stormpike Insignia Rank 1 (17691) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 58 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 59 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 61 | Stormpike Insignia Rank 2 (17900) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Stormpike Insignia Rank 3 (17901) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Stormpike Insignia Rank 4 (17902) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Stormpike Insignia Rank 5 (17903) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Stormpike Insignia Rank 6 (17904) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 71 | Hyper-Radiant Flame Reflector (18638) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Arena Grand Master (19024) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Rune of the Dawn (19812) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 81 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Talisman of Arathor (20071) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 84 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 85 | Talisman of Arathor (21117) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 96 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 100 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |

## mainhand (36 of 629 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 96.1 | 1.6 |  |  | 97.8 | 92.5 | 96.1 | top, top two-hand |  |
| 2 | Elemental Mage Staff (944) | 90.8 |  |  |  | 90.8 | 86.3 | 90.5 | top, top two-hand, guide |  |
| 3 | Ironbark Staff (20069) | 87.3 |  |  |  | 87.3 | 82.5 | 85.7 | top, top two-hand |  |
| 4 | Eventide Blade (278221) | 80.7 |  |  |  | 80.7 | 76.8 | 80.4 | top, top one-hand |  |
| 5 | Astralthorn Dagger (278454) | 77.2 |  |  |  | 77.2 | 73.8 | 77.6 | top, top one-hand |  |
| 6 | Dream's Divide (279513) | 71.6 |  |  |  | 71.6 | 77.2 | 69.1 | top, top one-hand, current | yes |
| 7 | Parallax (278671) | 74.1 |  |  |  | 74.1 | 70.1 | 72.0 | top, top two-hand |  |
| 8 | Sageclaw (20070) | 73.3 |  |  |  | 73.3 | 69.8 | 72.9 | top, top one-hand, guide |  |
| 9 | Headmaster's Charge (13937) | 69.6 | 3.4 |  |  | 73.0 | 70.3 | 73.1 | top, top two-hand, guide |  |
| 10 | Nanaya's Control Spire (280023) | 72.7 |  |  |  | 72.7 | 69.5 | 72.3 | top, top two-hand, guide |  |
| 11 | Staff of Sorrow (280082) | 61.6 |  |  |  | 61.6 | 72.3 | 57.1 | top, top two-hand, guide |  |
| 12 | Rod of the Ogre Magi (18534) | 70.7 |  |  |  | 70.7 | 67.1 | 69.5 | top, top two-hand, guide |  |
| 13 | Gallowsbough (278664) | 69.4 |  |  |  | 69.4 | 65.3 | 67.5 | top, top two-hand |  |
| 14 | Lord Valthalak's Staff of Command (22335) | 63.5 |  |  |  | 63.5 | 69.2 | 60.5 | top, top two-hand, guide |  |
| 15 | Stoneflower Staff (18353) | 68.9 |  |  |  | 68.9 | 65.1 | 67.7 | top, top two-hand, guide |  |
| 16 | Wit's Edge (276632) | 64.2 |  |  |  | 64.2 | 61.3 | 64.4 | top, top one-hand, guide |  |
| 17 | Crackling Staff (19102) | 63.7 |  |  |  | 63.7 | 60.6 | 63.3 | top, top two-hand |  |
| 18 | Trindlehaven Staff (13161) | 63.2 |  |  |  | 63.2 | 60.4 | 62.6 | top |  |
| 19 | Witchblade (13964) | 62.5 |  |  |  | 62.5 | 59.7 | 62.7 | top, top one-hand, guide |  |
| 20 | Dancing Sliver (15854) | 59.3 |  |  |  | 59.3 | 57.0 | 58.8 | top |  |
| 21 | Blade of Eternal Darkness (17780) | 45.7 | 12.0 |  |  | 57.8 | 55.8 | 58.0 | top one-hand, top |  |
| 22 | Clever Expeditionary's Spellblade (271928) | 57.9 |  |  |  | 57.9 | 55.4 | 57.9 | top one-hand, guide |  |
| 23 | Flarethorn (22266) | 57.1 |  |  |  | 57.1 | 54.5 | 57.2 | top one-hand, guide |  |
| 26 | Grove Subjugator's Blade (287034) | 57.0 |  |  |  | 57.0 | 53.9 | 56.6 | top one-hand, guide |  |
| 27 | Spire of the Stoneshaper (12532) | 53.4 |  |  |  | 53.4 | 50.9 | 53.2 | unvalued: unmodelled use |  |
| 32 | Arbiter's Blade (11784) | 48.0 |  |  |  | 48.0 | 52.0 | 46.2 | guide |  |
| 85 | Ironwood Blade (279259) | 2.7 |  |  |  | 2.7 | 11.4 | 0.0 | guide |  |
| 110 | Julie's Dagger (6660) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 112 | Truesilver Champion (7960) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 116 | Jang'thraze the Protector (9380) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 117 | Stoneslayer (9418) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 120 | Enchanted Azsharite Felbane Dagger (10697) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 121 | Enchanted Azsharite Felbane Staff (10698) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 126 | Jang'thraze the Protector (11086) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use, chance on hit |  |
| 155 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 171 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (26 of 570 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Tome of Fiery Arcana (19311) | 25.2 |  |  |  | 25.2 | 24.1 | 25.4 | top, current | yes |
| 2 | Ancient Cornerstone Grimoire (17067) | 21.8 |  |  |  | 21.8 | 20.7 | 21.3 | top, unvalued: unmodelled use |  |
| 3 | Therazane's Touch (19315) | 21.4 |  |  |  | 21.4 | 20.5 | 21.5 | top |  |
| 4 | Obsidian Bauble (18316) | 18.6 |  |  |  | 18.6 | 17.4 | 18.0 | top, guide |  |
| 5 | Scepter of Interminable Focus (22329) | 14.0 |  |  |  | 14.0 | 17.4 | 11.6 | top, guide |  |
| 6 | Tome of the Lost (22253) | 15.8 |  |  |  | 15.8 | 15.1 | 15.7 | top, guide |  |
| 7 | High Councillor's Scepter of Fiery Wrath (15941, suffix 1890) | 15.7 |  |  |  | 15.7 | 15.0 | 15.8 | top |  |
| 8 | Master's Rod of Fiery Wrath (15942, suffix 1890) | 15.7 |  |  |  | 15.7 | 15.0 | 15.8 | top |  |
| 9 | Eternal Rod of Fiery Wrath (15989, suffix 1890) | 15.7 |  |  |  | 15.7 | 15.0 | 15.8 | top |  |
| 10 | Spirit of Aquementas (11904) | 15.5 |  |  |  | 15.5 | 14.8 | 15.6 | top, guide |  |
| 11 | Drakestone of Fiery Wrath (10796, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 12 | Mystical Orb of Fiery Wrath (15938, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 13 | Councillor's Scepter of Fiery Wrath (15939, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 14 | Elegant Scepter of Fiery Wrath (15940, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 15 | Bonecaster's Star of Fiery Wrath (15986, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 16 | Astral Orb of Fiery Wrath (15987, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 17 | Resplendent Orb of Fiery Wrath (15988, suffix 1889) | 14.3 |  |  |  | 14.3 | 13.7 | 14.4 | top |  |
| 18 | Duskwoven Branch of Fiery Wrath (15936, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 19 | Opulent Scepter of Fiery Wrath (15984, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 20 | Arachnidian Branch of Fiery Wrath (15985, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.0 | 13.7 | top |  |
| 21 | Abjurer's Crystal of Fiery Wrath (9944, suffix 1887) | 13.0 |  |  |  | 13.0 | 12.4 | 13.0 | top |  |
| 31 | Penelope's Rose (15805) | 10.8 |  |  |  | 10.8 | 10.4 | 10.4 | guide |  |
| 43 | Book of the Dead (13353) | 7.1 |  |  |  | 7.1 | 6.8 | 6.5 | unvalued: unmodelled use |  |
| 48 | Testament of Hope (13315) | 5.2 |  |  |  | 5.2 | 5.1 | 5.2 | unvalued: unmodelled use |  |
| 51 | Lapidis Tankard of Tidesippe (4696) | 4.4 |  |  |  | 4.4 | 4.4 | 4.1 | unvalued: unmodelled use |  |
| 71 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 16% spell hit | total above 16% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 12.9 |  |  |  | 12.9 | 12.2 | 12.7 | top |  |
| 2 | Sorrow's Reflection (278667) | 10.1 |  |  |  | 10.1 | 9.5 | 9.8 | top |  |
| 3 | Bonecreeper Stylus (13938) | 9.9 |  |  |  | 9.9 | 9.4 | 9.8 | top, guide |  |
| 4 | Pyric Caduceus (11748) | 9.4 |  |  |  | 9.4 | 9.0 | 9.4 | top, guide |  |
| 5 | Oblivion's Touch (18761) | 9.2 |  |  |  | 9.2 | 8.7 | 9.0 | top, guide |  |
| 6 | Lunar Wand of Fiery Wrath (15283, suffix 1883) | 8.9 |  |  |  | 8.9 | 8.5 | 8.9 | top |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 8.1 |  |  |  | 8.1 | 7.8 | 8.2 | top, current | yes |
| 8 | Felflick's Fire Flicker (275837) | 7.5 |  |  |  | 7.5 | 7.2 | 7.6 | top, guide |  |
| 9 | Glowstar Rod of Fiery Wrath (15281, suffix 1882) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top |  |
| 10 | Dragon Finger of Fiery Wrath (15282, suffix 1882) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top |  |
| 11 | Ivory Wand of Fiery Wrath (15279, suffix 1881) | 6.8 |  |  |  | 6.8 | 6.5 | 6.9 | top |  |
| 12 | Wizard's Hand of Fiery Wrath (15280, suffix 1881) | 6.8 |  |  |  | 6.8 | 6.5 | 6.9 | top |  |
| 13 | Lethtendris's Wand (18301) | 6.6 |  |  |  | 6.6 | 6.3 | 6.7 | top |  |
| 14 | Greater Eternal Wand (249237) | 6.6 |  |  |  | 6.6 | 6.3 | 6.7 | top |  |
| 15 | Torch of Light (279246) | 6.2 |  |  |  | 6.2 | 6.1 | 6.1 | top, guide |  |
| 16 | Lesser Eternal Wand (249232) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top |  |
| 17 | Wand of Pale Light (278305) | 5.9 |  |  |  | 5.9 | 5.6 | 5.9 | top |  |
| 18 | Tidesong Wand (276735) | 5.7 |  |  |  | 5.7 | 5.2 | 5.2 | top |  |
| 19 | Satyr's Touch (287036) | 1.3 |  |  |  | 1.3 | 5.7 | 0.0 | top, guide |  |
| 20 | Sparklance Wand (280031) | 5.3 |  |  |  | 5.3 | 4.9 | 4.8 | top |  |
| 21 | Wand of Eternal Light (22254) | 5.2 |  |  |  | 5.2 | 5.0 | 5.0 | top |  |


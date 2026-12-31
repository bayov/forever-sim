# Shortlist: mage_fire

Made 2026-12-31 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `c1965eeaf6271716b122`, in 34s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: spell hit 16.7% (below 17% spell hit).

Final set: spell hit 16.9% (below 17% spell hit).

Weights per point (the six largest):

- current: Crit 7.8655, SpellHaste -3.6025, Hit 2.0312, SpellPenetration 1.6159, SpellPower 0.7340, SpellDamage 0.7340
- below 17% spell hit: Hit 13.2598, Crit 8.0669, SpellHaste -2.8310, SpellPenetration 1.5582, SpellPower 0.7081, SpellDamage 0.7081
- above 17% spell hit: Crit 7.7865, SpellHaste -3.5863, SpellPenetration 1.6218, SpellPower 0.7371, SpellDamage 0.7371, FirePower 0.6806

## head (28 of 419 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Crown of the Hollow Queen (278615) | 34.7 |  |  |  | 34.7 | 45.9 | 32.8 | top |  |
| 2 | Manaflare Crown (280455) | 37.0 |  |  | 6.5 | 43.5 | 44.1 | 43.6 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 3 | Sorcerer's Crown (226935) | 37.2 |  |  | 5.3 | 42.5 | 43.2 | 42.5 | top, guide |  |
| 4 | Tempestwing Circlet (278280) | 38.0 |  |  |  | 38.0 | 39.3 | 38.1 | top |  |
| 5 | Spellweaver's Turban (22267) | 28.3 |  |  |  | 28.3 | 38.8 | 26.5 | top, guide |  |
| 6 | Netherwind Crown (16914) | 35.5 |  |  |  | 35.5 | 36.3 | 35.9 | top, unvalued: Netherwind Regalia: 5 piece bonus not modelled |  |
| 7 | Hood of Twisted Renewal (278247) | 33.5 |  |  |  | 33.5 | 35.0 | 33.6 | top |  |
| 8 | Eye of Flame (3075) | 34.3 |  |  |  | 34.3 | 33.9 | 34.6 | top, guide |  |
| 9 | Circlet of Preserved Moments (278940) | 30.7 |  |  |  | 30.7 | 31.3 | 30.9 | top |  |
| 10 | The Postmaster's Band (13390) | 21.6 |  |  | 5.6 | 27.3 | 28.3 | 27.5 | top, guide: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 11 | Eternal Crown of Fiery Wrath (14332, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.8 | 27.9 | top |  |
| 12 | Crimson Felt Hat (18727) | 27.2 |  |  |  | 27.2 | 27.1 | 27.4 | top, guide |  |
| 13 | High Councillor's Circlet of Fiery Wrath (10139, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 14 | Master's Hat of Fiery Wrath (10250, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 15 | Celestial Crown of Fiery Wrath (14312, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 16 | Resplendent Circlet of Fiery Wrath (14322, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 17 | Dreadmist Mask (16698) | 20.5 |  |  | 4.4 | 24.9 | 25.8 | 25.1 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 18 | Magister's Crown (16686) | 19.0 |  |  | 5.0 | 24.0 | 25.2 | 24.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Elegant Circlet of Fiery Wrath (10219, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 20 | Bonecaster's Crown of Fiery Wrath (14307, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 23 | Arachnidian Circlet of Fiery Wrath (14293, suffix 1899) | 24.4 |  |  |  | 24.4 | 23.5 | 24.5 | top |  |
| 24 | Cap of the Scarlet Savant (12752) | 23.0 |  |  |  | 23.0 | 24.4 | 22.9 | top |  |
| 28 | Devout Crown (16693) | 16.2 |  |  | 4.8 | 21.0 | 22.2 | 21.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Cowl of Dark Ambition (280072) | 21.2 |  |  |  | 21.2 | 21.5 | 21.3 | guide |  |
| 35 | Ironweave Cowl (22302) | 13.5 |  |  | 5.0 | 18.5 | 19.0 | 18.6 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Mooncloth Circlet (14140) | 14.8 |  |  |  | 14.8 | 14.6 | 15.0 | guide |  |
| 64 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Twilight Cultist Cowl (20408) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## neck (32 of 387 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | King's Covenant (278495) | 24.2 |  |  |  | 24.2 | 36.2 | 22.1 | top, current | yes |
| 2 | Shockseed Amulet (278546) | 23.7 |  |  |  | 23.7 | 23.4 | 23.7 | top |  |
| 3 | Nacreous Shell Necklace (22403) | 11.5 |  |  |  | 11.5 | 22.9 | 9.6 | top, guide |  |
| 4 | Onyxia Tooth Pendant (18404) | 9.9 |  |  |  | 9.9 | 21.3 | 7.8 | top |  |
| 5 | Star of Mystaria (12103) | 6.3 |  |  |  | 6.3 | 21.3 | 3.7 | top, guide |  |
| 6 | Hunter's Trophy (278980) | 3.2 |  |  |  | 3.2 | 21.2 | 0.0 | top, conditional |  |
| 7 | Orb of the Darkmoon (19426) | 17.4 |  |  |  | 17.4 | 16.9 | 17.6 | top, guide |  |
| 8 | Skywarden Pendant (278298) | 6.0 |  |  |  | 6.0 | 17.3 | 3.9 | top |  |
| 9 | Horn of Ve'han (275736) | 2.6 |  |  |  | 2.6 | 17.2 | 0.0 | top |  |
| 10 | Lady Maye's Pendant (14558) | 15.0 |  |  |  | 15.0 | 15.6 | 15.0 | top, guide |  |
| 11 | Umbrinoth's Heart (278913) | 14.9 |  |  |  | 14.9 | 15.2 | 15.1 | top |  |
| 12 | Everstaring Abomination Eye (284097) | 3.0 |  |  |  | 3.0 | 14.3 | 1.0 | top |  |
| 13 | Beads of Ogre Mojo (22149) | 13.9 |  |  |  | 13.9 | 14.2 | 14.0 | top, guide |  |
| 14 | Whisperchain Amulet (278453) | 13.7 |  |  |  | 13.7 | 13.7 | 13.7 | top |  |
| 15 | Jeweled Amulet of Cainwyn (1443) | 12.5 |  |  |  | 12.5 | 13.4 | 12.7 | top |  |
| 16 | Beads of Ogre Might (22150) | 2.0 |  |  |  | 2.0 | 13.3 | 0.0 | top |  |
| 17 | Pendant of Celerity (22340) | 2.0 |  |  |  | 2.0 | 13.3 | 0.0 | top |  |
| 18 | Sentimental Locket (276740) | 2.0 |  |  |  | 2.0 | 13.3 | 0.0 | top |  |
| 19 | Demon Worshipper's Necklace (287035) | 12.8 |  |  |  | 12.8 | 13.2 | 12.8 | top, conditional |  |
| 20 | Tempest Talisman (18317) | 12.4 |  |  |  | 12.4 | 13.0 | 12.5 | top |  |
| 21 | Archlight Talisman (15856) | 12.4 |  |  |  | 12.4 | 12.6 | 12.5 | top |  |
| 22 | Emberfury Talisman (12929) | 12.3 |  |  |  | 12.3 | 12.3 | 12.2 | top, guide |  |
| 23 | Locket of Forbidden Love (279498) | 11.8 |  |  |  | 11.8 | 12.1 | 11.7 | top |  |
| 24 | Museum Keeper's Chain (281636) | 11.7 |  |  |  | 11.7 | 11.9 | 11.8 | top |  |
| 25 | Seed of Unreason (278271) | 11.1 |  |  |  | 11.1 | 11.8 | 11.1 | top |  |
| 26 | Illegible Dogtags (274384) | 11.0 |  |  |  | 11.0 | 10.9 | 11.0 | top |  |
| 27 | Prismatic Pendant of the Elder (12048, suffix 990397) | 9.8 |  |  |  | 9.8 | 10.4 | 10.0 | top |  |
| 28 | Elder Magus Pendant (18397) | 9.9 |  |  |  | 9.9 | 10.3 | 10.0 | top |  |
| 29 | Pebble of Kajaro (19599) | 9.7 |  |  |  | 9.7 | 10.1 | 9.8 | top |  |
| 69 | Lei of Lilies (1315) | 2.3 |  |  |  | 2.3 | 2.6 | 2.5 | unvalued: unmodelled use |  |
| 70 | Lady Alizabeth's Pendant (13002) | 2.3 |  |  |  | 2.3 | 2.6 | 2.5 | guide |  |
| 102 | Gharalis' Nightmare (278504) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |

## shoulder (31 of 370 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Deepburn Mantle (278946) | 30.0 |  |  |  | 30.0 | 46.4 | 27.0 | top |  |
| 2 | Manaflare Mantle (280454) | 25.3 |  |  | 6.5 | 31.9 | 43.1 | 29.9 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 3 | Dreamless Sky Epaulets (278441) | 25.2 |  |  |  | 25.2 | 41.3 | 22.4 | top |  |
| 4 | Manaflare Mantle (273906) | 22.2 |  |  | 6.5 | 28.7 | 38.9 | 27.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 5 | Rugged Mantle of the Timbermaw (227808) | 33.1 |  |  |  | 33.1 | 33.4 | 33.2 | top |  |
| 6 | Spritewing Mantle (278263) | 24.6 |  |  |  | 24.6 | 25.9 | 24.6 | top |  |
| 7 | Mantle of the Timbermaw (19050) | 25.1 |  |  |  | 25.1 | 25.5 | 25.1 | top, guide |  |
| 8 | Sorcerer's Mantle (226936) | 18.8 |  |  | 5.3 | 24.1 | 24.9 | 24.1 | top, guide |  |
| 9 | Soulstealer Mantle (13374) | 10.0 |  |  |  | 10.0 | 22.3 | 8.0 | top, guide |  |
| 10 | Shroud of the Nathrezim (18720) | 20.1 |  |  |  | 20.1 | 21.0 | 20.1 | top, guide |  |
| 11 | Burial Shawl (18681) | 20.5 |  |  |  | 20.5 | 20.8 | 20.6 | top, guide |  |
| 12 | Master's Mantle of Fiery Wrath (10253, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.6 | 20.4 | top |  |
| 13 | Eternal Spaulders of Fiery Wrath (14335, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.6 | 20.4 | top |  |
| 14 | Highlander's Epaulets (20061) | 16.5 |  |  | 2.6 | 19.1 | 19.8 | 19.2 | top |  |
| 15 | Magister's Mantle (16689) | 13.9 |  |  | 5.0 | 18.9 | 19.8 | 19.0 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | High Councillor's Mantle of Fiery Wrath (10142, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 17 | Elegant Mantle of Fiery Wrath (10210, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 18 | Resplendent Epaulets of Fiery Wrath (14325, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 19 | Theramore Shoulderpads (271953) | 18.6 |  |  |  | 18.6 | 19.6 | 18.7 | top |  |
| 20 | Argent Shoulders (19059) | 19.4 |  |  |  | 19.4 | 18.9 | 19.6 | top, guide |  |
| 21 | Sunderseer Mantle (13185) | 18.6 |  |  |  | 18.6 | 19.2 | 18.8 | top, guide |  |
| 22 | Legion Commander Mantle (278922) | 18.6 |  |  |  | 18.6 | 19.2 | 18.7 | top |  |
| 23 | Dreadmist Mantle (16701) | 13.5 |  |  | 4.4 | 17.9 | 18.4 | 18.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Thuzadin Mantle (22412) | 17.5 |  |  |  | 17.5 | 18.0 | 17.6 | guide |  |
| 26 | Devout Mantle (16695) | 12.0 |  |  | 4.8 | 16.8 | 17.9 | 16.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Necropile Mantle (14633) | 12.0 |  |  | 4.7 | 16.7 | 17.2 | 16.9 | set partner |  |
| 32 | Rotgrip Mantle (17732) | 16.1 |  |  |  | 16.1 | 16.6 | 16.1 | guide |  |
| 36 | Ironweave Mantle (22305) | 10.6 |  |  | 5.0 | 15.6 | 15.9 | 15.7 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Runecloth Shoulders (13867) | 14.3 |  |  |  | 14.3 | 14.7 | 14.3 | guide |  |
| 40 | Diabolic Mantle (18757) | 13.4 |  |  |  | 13.4 | 13.3 | 13.6 | guide |  |
| 58 | Twilight Cultist Mantle (20406) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## back (27 of 995 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Decayer's Drape (278270) | 21.9 |  |  |  | 21.9 | 32.4 | 19.9 | top, current | yes |
| 2 | Astral Veil (278539) | 19.8 |  |  |  | 19.8 | 32.2 | 17.7 | top |  |
| 3 | Arcanoweave Cloak (272411) | 16.7 |  |  |  | 16.7 | 27.9 | 14.7 | top, guide |  |
| 4 | Eskhandar's Pelt (18204) | 9.9 |  |  |  | 9.9 | 21.3 | 7.8 | top, conditional |  |
| 5 | Sapphiron Drape (17078) | 21.1 |  |  |  | 21.1 | 21.3 | 21.2 | top |  |
| 6 | Drape of the Black March (278917) | 20.6 |  |  |  | 20.6 | 20.9 | 20.5 | top |  |
| 7 | Omenfur Pelt (278962) | 2.6 |  |  |  | 2.6 | 17.2 | 0.0 | top |  |
| 8 | Archivist Cape of Fiery Wrath (13386, suffix 1889) | 15.8 |  |  |  | 15.8 | 15.5 | 15.9 | top |  |
| 9 | High Councillor's Cloak of Fiery Wrath (10138, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 10 | Master's Cloak of Fiery Wrath (10249, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 11 | Adventurer's Cape of Fiery Wrath (10258, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 12 | Masterwork Cape of Fiery Wrath (10267, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 13 | Mageflame Cloak (13007) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top, guide |  |
| 14 | Eternal Cloak of Fiery Wrath (14331, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 15 | Supreme Cape of Fiery Wrath (15437, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 16 | Hide of the Wild (18510) | 13.9 |  |  |  | 13.9 | 14.0 | 14.0 | top |  |
| 17 | Shroud of Vitality (278317) | 13.7 |  |  |  | 13.7 | 13.9 | 13.9 | top |  |
| 18 | Shroud of the Exile (15421) | 13.5 |  |  |  | 13.5 | 13.8 | 13.7 | top, guide |  |
| 19 | Mighty Cloak of Fiery Wrath (10148, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 20 | Mercurial Cloak of Fiery Wrath (10159, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 21 | Elegant Cloak of Fiery Wrath (10212, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 22 | Nightshade Cloak of Fiery Wrath (10224, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 24 | Magnificent Cloak of Fiery Wrath (15671, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 26 | Spritecaster Cape (11623) | 13.4 |  |  |  | 13.4 | 13.4 | 13.5 | top, guide |  |
| 27 | Amplifying Cloak (18350) | 13.2 |  |  |  | 13.2 | 13.0 | 13.4 | guide |  |
| 28 | Cloak of Flames (3475) | 2.0 |  |  |  | 2.0 | 13.3 | 0.0 | top |  |
| 50 | Sunborne Cape (12113) | 10.7 |  |  |  | 10.7 | 10.7 | 10.9 | guide |  |

## chest (30 of 901 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Robe of Withered Boughs (278236) | 30.4 |  |  |  | 30.4 | 52.7 | 26.5 | top |  |
| 2 | Manaflare Robes (280450) | 32.1 |  |  | 6.5 | 38.6 | 52.6 | 36.2 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Robe of the Archmage (14152) | 41.6 | 0.7 |  |  | 42.3 | 42.0 | 42.3 | top, current | yes |
| 4 | Robes of Dark Summons (280057) | 19.1 |  |  |  | 19.1 | 38.7 | 15.5 | top, guide |  |
| 5 | Vest of Unshackled Beasts (278541) | 38.4 |  |  |  | 38.4 | 38.5 | 38.6 | top, conditional |  |
| 6 | Sorcerer's Robes (226932) | 30.6 |  |  | 5.3 | 35.9 | 36.6 | 36.1 | top |  |
| 7 | Alanna's Embrace (13314) | 32.2 |  |  |  | 32.2 | 32.3 | 32.4 | top, guide |  |
| 8 | Darlissa's Embrace (278964) | 31.7 |  |  |  | 31.7 | 30.6 | 31.8 | top |  |
| 9 | The Postmaster's Tunic (13388) | 22.0 |  |  | 5.6 | 27.7 | 28.3 | 27.9 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 10 | Master's Vest of Fiery Wrath (10246, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.8 | 27.9 | top |  |
| 11 | Master's Robe of Fiery Wrath (10254, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.8 | 27.9 | top |  |
| 12 | Eternal Chestguard of Fiery Wrath (14328, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.8 | 27.9 | top |  |
| 13 | Eternal Wraps of Fiery Wrath (14336, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.8 | 27.9 | top |  |
| 14 | High Councillor's Tunic of Fiery Wrath (10135, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 15 | High Councillor's Robe of Fiery Wrath (10143, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 16 | Resplendent Tunic of Fiery Wrath (14318, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 17 | Resplendent Robes of Fiery Wrath (14326, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 18 | Robes of Fiery Devastation (279266) | 26.3 |  |  |  | 26.3 | 26.9 | 26.4 | top, guide |  |
| 19 | Elegant Robes of Fiery Wrath (10215, suffix 1901) | 26.4 |  |  |  | 26.4 | 25.5 | 26.5 | top |  |
| 20 | Elegant Tunic of Fiery Wrath (10218, suffix 1901) | 26.4 |  |  |  | 26.4 | 25.5 | 26.5 | top |  |
| 21 | Celestial Tunic of Fiery Wrath (14308, suffix 1901) | 26.4 |  |  |  | 26.4 | 25.5 | 26.5 | top |  |
| 22 | Celestial Silk Robes of Fiery Wrath (14317, suffix 1901) | 26.4 |  |  |  | 26.4 | 25.5 | 26.5 | top |  |
| 23 | Magister's Robes (16688) | 20.2 |  |  | 5.0 | 25.2 | 26.4 | 25.4 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Robe of Everlasting Night (18385) | 25.3 |  |  |  | 25.3 | 25.3 | 25.5 | guide |  |
| 39 | Robes of the Royal Crown (11924) | 22.4 |  |  |  | 22.4 | 22.5 | 22.6 | guide |  |
| 42 | Necropile Robe (14626) | 17.2 |  |  | 4.7 | 22.0 | 22.3 | 22.2 | set partner |  |
| 43 | Devout Robe (16690) | 16.2 |  |  | 4.8 | 21.0 | 22.2 | 21.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 53 | Dreadmist Robe (16700) | 14.0 |  |  | 4.4 | 18.4 | 19.4 | 18.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 64 | Ironweave Robe (22301) | 10.3 |  |  | 5.0 | 15.3 | 15.9 | 15.4 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 100 | Twilight Cultist Robe (20407) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## wrist (27 of 339 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Black Court Bindings (279047) | 24.4 |  |  |  | 24.4 | 34.8 | 22.5 | top, current | yes |
| 2 | Moonwake Bands (278210) | 14.9 |  |  |  | 14.9 | 25.9 | 13.1 | top |  |
| 3 | Bracers of the Unmade King (280208) | 22.4 |  |  |  | 22.4 | 22.4 | 22.5 | top |  |
| 4 | Sorcerer's Bindings (226929) | 15.2 |  |  | 5.3 | 20.5 | 20.6 | 20.6 | top, guide |  |
| 5 | Dryad's Wrist Bindings (19595) | 20.1 |  |  |  | 20.1 | 20.1 | 20.3 | top, guide |  |
| 6 | Dryad's Wrist Bindings (19596) | 17.8 |  |  |  | 17.8 | 17.7 | 17.9 | top |  |
| 7 | Ironweave Bracers (22313) | 3.9 |  |  | 5.0 | 8.9 | 15.0 | 7.9 | top, unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Magister's Bindings (16683) | 8.9 |  |  | 5.0 | 13.9 | 14.5 | 14.0 | top, unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 9 | High Councillor's Bracers of Fiery Wrath (10136, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 10 | Elegant Bracers of Fiery Wrath (10213, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 11 | Master's Bracers of Fiery Wrath (10248, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top, guide |  |
| 12 | Flameweave Cuffs of Fiery Wrath (11766, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 13 | Tearfall Bracers of Fiery Wrath (13409, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 14 | Eternal Bindings of Fiery Wrath (14330, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 15 | Necropile Cuffs (14629) | 9.0 |  |  | 4.7 | 13.8 | 14.2 | 13.8 | top |  |
| 16 | Sublime Wristguards (18497) | 13.4 |  |  |  | 13.4 | 13.6 | 13.5 | top, guide |  |
| 17 | Celestial Bindings of Fiery Wrath (14311, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 18 | Resplendent Bracelets of Fiery Wrath (14320, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 19 | Dreadmist Bracers (16703) | 8.4 |  |  | 4.4 | 12.8 | 13.3 | 12.9 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Councillor's Cuffs of Fiery Wrath (10096, suffix 1887) | 12.9 |  |  |  | 12.9 | 12.4 | 12.9 | top |  |
| 21 | Mystical Bracers of Fiery Wrath (10173, suffix 1887) | 12.9 |  |  |  | 12.9 | 12.4 | 12.9 | top |  |
| 22 | Bonecaster's Bindings of Fiery Wrath (14301, suffix 1887) | 12.9 |  |  |  | 12.9 | 12.4 | 12.9 | top |  |
| 23 | Devout Bracers (16697) | 7.4 |  |  | 4.8 | 12.2 | 12.7 | 12.4 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 25 | Netherflame Cuffs (254065) | 12.1 |  |  |  | 12.1 | 12.2 | 12.2 | guide |  |
| 26 | Runecloth Cuffs (254123) | 11.7 |  |  |  | 11.7 | 11.9 | 11.8 | guide |  |
| 30 | Manacle Cuffs (11962) | 10.6 |  |  |  | 10.6 | 11.1 | 10.6 | guide |  |
| 37 | Shallow Bindings (275390) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | guide |  |

## hands (27 of 383 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Gloves (280451) | 20.9 |  |  | 6.5 | 27.5 | 40.4 | 25.4 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Gloves of Distant Self (278971) | 36.0 |  |  |  | 36.0 | 36.4 | 35.9 | top |  |
| 3 | Manaflare Gloves (273905) | 18.0 |  |  | 6.5 | 24.6 | 35.2 | 22.9 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 4 | Sorcerer's Gauntlets (226930) | 17.3 |  |  | 5.3 | 22.6 | 34.4 | 20.7 | top, guide |  |
| 5 | Grips of Tortured Worlds (278923) | 25.9 |  |  |  | 25.9 | 26.8 | 25.7 | top |  |
| 6 | Inferno Gloves (18408) | 25.6 |  |  |  | 25.6 | 25.3 | 25.7 | top, guide |  |
| 7 | Dreadmist Wraps (16705) | 7.5 |  |  | 4.4 | 11.9 | 23.8 | 10.0 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Mirewoven Mitts (278413) | 8.7 |  |  |  | 8.7 | 22.9 | 6.4 | top |  |
| 9 | Sandworm Skin Gloves (20716) | 21.6 |  |  |  | 21.6 | 21.2 | 21.7 | top |  |
| 10 | Hands of Power (13253) | 21.4 |  |  |  | 21.4 | 21.4 | 21.6 | top, guide |  |
| 11 | Compound Gloves (287018) | 10.1 |  |  |  | 10.1 | 21.0 | 8.1 | top, guide |  |
| 12 | Gloves of Flourishing Grace (278407) | 20.3 |  |  |  | 20.3 | 20.9 | 20.3 | top |  |
| 13 | High Councillor's Gloves of Fiery Wrath (10140, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.6 | 20.4 | top |  |
| 14 | Master's Gloves of Fiery Wrath (10251, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.6 | 20.4 | top |  |
| 15 | Eternal Gloves of Fiery Wrath (14333, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.6 | 20.4 | top |  |
| 16 | Elegant Gloves of Fiery Wrath (10214, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 17 | Atal'ai Gloves of Fiery Wrath (10787, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 18 | Celestial Handwraps of Fiery Wrath (14314, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 19 | Resplendent Gauntlets of Fiery Wrath (14323, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 20 | Last Seer's Handwraps (278508) | 17.2 |  |  |  | 17.2 | 18.2 | 17.4 | top |  |
| 21 | Magister's Gloves (16684) | 12.4 |  |  | 5.0 | 17.4 | 18.1 | 17.6 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 22 | Fiery Gloves (254099) | 17.8 |  |  |  | 17.8 | 17.9 | 17.9 | top |  |
| 23 | Councillor's Gloves of Fiery Wrath (10099, suffix 1892) | 17.6 |  |  |  | 17.6 | 17.0 | 17.7 | top |  |
| 24 | Bonecaster's Gloves of Fiery Wrath (14302, suffix 1892) | 17.6 |  |  |  | 17.6 | 17.0 | 17.7 | top |  |
| 32 | Devout Gloves (16692) | 9.9 |  |  | 4.8 | 14.8 | 15.4 | 15.0 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 40 | Ironweave Gloves (22304) | 8.8 |  |  | 5.0 | 13.9 | 14.2 | 13.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 42 | Runecloth Gloves (13863) | 13.5 |  |  |  | 13.5 | 13.7 | 13.6 | guide |  |

## waist (26 of 334 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Knowledge of the Timbermaw (228190) | 28.4 |  |  |  | 28.4 | 40.0 | 26.5 | top, current | yes |
| 2 | Webwoven Sash (278659) | 17.4 |  |  |  | 17.4 | 29.1 | 15.4 | top, conditional |  |
| 3 | Belt of the Archmage (18405) | 28.4 |  |  |  | 28.4 | 28.8 | 28.4 | top, guide |  |
| 4 | Ban'thok Sash (11662) | 14.5 |  |  |  | 14.5 | 25.9 | 12.5 | top, guide |  |
| 5 | Cincture of Possession (278428) | 24.9 |  |  |  | 24.9 | 25.0 | 25.0 | top |  |
| 6 | Defiance Waistcord (278986) | 23.2 |  |  |  | 23.2 | 24.0 | 23.4 | top |  |
| 7 | Sorcerer's Belt (226934) | 18.0 |  |  | 5.3 | 23.3 | 23.5 | 23.4 | top, guide |  |
| 8 | Magician's Cord (272393) | 22.7 |  |  |  | 22.7 | 23.4 | 22.8 | top, guide |  |
| 9 | Highlander's Cloth Girdle (20047) | 20.3 |  |  | 2.6 | 22.9 | 23.0 | 22.9 | top |  |
| 10 | Belt of Restorative Gales (278272) | 22.5 |  |  |  | 22.5 | 22.9 | 22.7 | top |  |
| 11 | Clutch of Andros (13956) | 8.9 |  |  |  | 8.9 | 21.1 | 6.9 | top |  |
| 12 | Master's Belt of Fiery Wrath (10255, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.6 | 20.4 | top |  |
| 13 | Eternal Cord of Fiery Wrath (14337, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.6 | 20.4 | top |  |
| 14 | Magister's Belt (16685) | 14.4 |  |  | 5.0 | 19.4 | 20.2 | 19.5 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | High Councillor's Sash of Fiery Wrath (10144, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 16 | Elegant Belt of Fiery Wrath (10216, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 17 | Resplendent Belt of Fiery Wrath (14327, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 18 | Dreadmist Belt (16702) | 14.7 |  |  | 4.4 | 19.1 | 19.6 | 19.3 | top, unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Dustfeather Sash (12589) | 17.6 |  |  |  | 17.6 | 18.1 | 17.7 | top |  |
| 20 | Bonecaster's Belt of Fiery Wrath (14304, suffix 1892) | 17.6 |  |  |  | 17.6 | 17.0 | 17.7 | top |  |
| 21 | Celestial Belt of Fiery Wrath (14309, suffix 1892) | 17.6 |  |  |  | 17.6 | 17.0 | 17.7 | top |  |
| 22 | Devout Belt (16696) | 11.6 |  |  | 4.8 | 16.4 | 17.5 | 16.6 | top, unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Stormpike Cloth Girdle (19094) | 16.8 |  |  |  | 16.8 | 16.9 | 16.9 | top, guide |  |
| 28 | Fiery Waistcord (254085) | 16.1 |  |  |  | 16.1 | 16.1 | 16.2 | guide |  |
| 35 | Sash of the Burning Heart (11807) | 14.7 |  |  |  | 14.7 | 15.0 | 14.8 | guide |  |
| 36 | Ironweave Belt (22306) | 8.8 |  |  | 5.0 | 13.9 | 14.2 | 13.9 | unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (29 of 421 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wildweave Pants (278389) | 30.7 |  |  |  | 30.7 | 49.0 | 27.6 | top |  |
| 2 | Dreadspun Legwraps (278934) | 30.0 |  |  |  | 30.0 | 47.0 | 26.9 | top |  |
| 3 | Moonscribe Trousers (278520) | 32.7 |  |  |  | 32.7 | 44.9 | 30.8 | top |  |
| 4 | Manaflare Pants (280453) | 34.7 |  |  | 6.5 | 41.2 | 41.6 | 41.5 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 5 | Sorcerer's Leggings (226933) | 23.5 |  |  | 5.3 | 28.8 | 40.5 | 27.0 | top, guide |  |
| 6 | Manaflare Pants (273904) | 31.1 |  |  | 6.5 | 37.6 | 37.9 | 37.8 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 7 | Magister's Leggings (16687) | 15.7 |  |  | 5.0 | 20.7 | 31.7 | 19.2 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 8 | Sentinel's Silk Leggings (22752) | 29.0 |  |  |  | 29.0 | 29.4 | 29.2 | top, guide |  |
| 9 | Master's Leggings of Fiery Wrath (10252, suffix 1903) | 27.8 |  |  |  | 27.8 | 26.8 | 27.9 | top |  |
| 10 | High Councillor's Pants of Fiery Wrath (10141, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 11 | Elegant Leggings of Fiery Wrath (10217, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 12 | Eternal Sarong of Fiery Wrath (14334, suffix 1902) | 27.1 |  |  |  | 27.1 | 26.1 | 27.2 | top |  |
| 13 | Skyshroud Leggings (13170) | 26.4 |  |  |  | 26.4 | 26.2 | 26.5 | top, guide |  |
| 14 | Legwraps of Gathering Flame (278970) | 25.0 |  |  |  | 25.0 | 25.7 | 25.0 | top |  |
| 15 | The Postmaster's Trousers (13389) | 19.1 |  |  | 5.6 | 24.8 | 25.6 | 25.0 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 16 | Lucid Slumber Leggings (278448) | 24.9 |  |  |  | 24.9 | 25.5 | 25.2 | top |  |
| 17 | Councillor's Pants of Fiery Wrath (10101, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 18 | Celestial Kilt of Fiery Wrath (14315, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 19 | Resplendent Sarong of Fiery Wrath (14324, suffix 1900) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top |  |
| 21 | Arachnidian Legguards of Fiery Wrath (14295, suffix 1899) | 24.4 |  |  |  | 24.4 | 23.5 | 24.5 | top |  |
| 22 | Bonecaster's Sarong of Fiery Wrath (14305, suffix 1899) | 24.4 |  |  |  | 24.4 | 23.5 | 24.5 | top |  |
| 23 | Ironweave Pants (22303) | 7.5 |  |  | 5.0 | 12.5 | 24.5 | 10.5 | top, unvalued: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 24 | Spiritshroud Leggings (12965) | 22.2 |  |  |  | 22.2 | 22.8 | 22.5 | guide |  |
| 28 | Dreadmist Leggings (16699) | 17.2 |  |  | 4.4 | 21.6 | 22.2 | 21.9 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 33 | Devout Skirt (16694) | 14.9 |  |  | 4.8 | 19.7 | 20.6 | 20.1 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Necropile Leggings (14632) | 14.3 |  |  | 4.7 | 19.0 | 19.9 | 19.2 | set partner |  |
| 38 | Leggings of Curation (280025) | 18.8 |  |  |  | 18.8 | 18.6 | 19.1 | guide |  |
| 40 | Incanter's Pantaloons (270127) | 16.9 |  |  |  | 16.9 | 17.5 | 17.1 | guide |  |
| 49 | Runecloth Pants (13865) | 13.4 |  |  |  | 13.4 | 13.3 | 13.7 | guide |  |

## feet (29 of 389 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Manaflare Boots (280452) | 25.3 |  |  | 6.5 | 31.8 | 31.7 | 31.9 | top, current: Manaflare Regalia: 3 piece bonus not modelled | yes |
| 2 | Manaflare Boots (273907) | 22.3 |  |  | 6.5 | 28.9 | 28.8 | 29.0 | top, unvalued: Manaflare Regalia: 3 piece bonus not modelled |  |
| 3 | Sorcerer's Sandals (226931) | 22.9 |  |  | 5.3 | 28.2 | 28.6 | 28.4 | top, guide |  |
| 4 | Shriekstep Slippers (278463) | 9.5 |  |  |  | 9.5 | 25.1 | 6.9 | top |  |
| 5 | Kayser's Boots of Precision (22231) | 11.5 |  |  |  | 11.5 | 23.5 | 9.5 | top, guide |  |
| 6 | Ironweave Boots (22311) | 6.0 |  |  | 5.0 | 11.0 | 22.8 | 9.0 | top, guide: Ironweave Battlesuit: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Footwraps of Serenity (278455) | 22.0 |  |  |  | 22.0 | 22.7 | 22.2 | top |  |
| 8 | Footpads of Final Judgment (278976) | 22.3 |  |  |  | 22.3 | 22.7 | 22.4 | top, conditional |  |
| 9 | Sayaadstep Sandals (278556) | 20.3 |  |  |  | 20.3 | 21.4 | 20.5 | top |  |
| 10 | Footwraps of the Fallen Watch (278254) | 20.9 |  |  |  | 20.9 | 21.3 | 21.1 | top, conditional |  |
| 11 | Fire Striders (13369) | 20.4 |  |  |  | 20.4 | 19.8 | 20.6 | top, guide |  |
| 12 | Master's Boots of Fiery Wrath (10247, suffix 1895) | 20.3 |  |  |  | 20.3 | 19.6 | 20.4 | top |  |
| 13 | High Councillor's Boots of Fiery Wrath (10137, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 14 | Eternal Boots of Fiery Wrath (14329, suffix 1894) | 19.7 |  |  |  | 19.7 | 18.9 | 19.7 | top |  |
| 15 | Necropile Boots (14631) | 14.6 |  |  | 4.7 | 19.3 | 19.6 | 19.5 | top |  |
| 16 | Magister's Boots (16682) | 13.9 |  |  | 5.0 | 18.9 | 19.6 | 19.1 | top, guide: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 17 | Dragonrider Boots (18102) | 19.0 |  |  |  | 19.0 | 19.3 | 19.1 | top, guide |  |
| 18 | The Postmaster's Treads (13391) | 13.0 |  |  | 5.6 | 18.6 | 19.2 | 18.7 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 19 | Omnicast Boots (11822) | 19.0 |  |  |  | 19.0 | 19.1 | 19.1 | top, guide |  |
| 20 | Elegant Boots of Fiery Wrath (10211, suffix 1893) | 18.3 |  |  |  | 18.3 | 17.6 | 18.4 | top |  |
| 21 | Celestial Slippers of Fiery Wrath (14310, suffix 1893) | 18.3 |  |  |  | 18.3 | 17.6 | 18.4 | top |  |
| 22 | Resplendent Boots of Fiery Wrath (14319, suffix 1893) | 18.3 |  |  |  | 18.3 | 17.6 | 18.4 | top |  |
| 23 | Councillor's Boots of Fiery Wrath (10095, suffix 1892) | 17.6 |  |  |  | 17.6 | 17.0 | 17.7 | top |  |
| 25 | Fiery Sandals (254111) | 16.8 |  |  |  | 16.8 | 16.8 | 16.9 | guide |  |
| 33 | Dreadmist Sandals (16704) | 10.7 |  |  | 4.4 | 15.1 | 15.4 | 15.3 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 35 | Devout Sandals (16691) | 9.2 |  |  | 4.8 | 14.0 | 14.7 | 14.3 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 36 | Highlander's Cloth Boots (20054) | 11.7 |  |  | 2.6 | 14.3 | 14.4 | 14.3 | set partner |  |
| 37 | Ghostweave Boots (254129) | 13.8 |  |  |  | 13.8 | 13.5 | 14.0 | guide |  |
| 54 | Stormcloth Boots (10039) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | unvalued: set not in the sim |  |

## finger (31 of 633 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Signet of Darkhallow (278981) | 22.3 |  |  |  | 22.3 | 35.6 | 19.9 | top, current | yes |
| 2 | Band of the Bound Wyrm (278395) | 13.7 |  |  |  | 13.7 | 27.9 | 11.1 | top, current | yes |
| 3 | Channeler's Ring (272406) | 13.7 |  |  |  | 13.7 | 25.4 | 11.7 | top, guide |  |
| 4 | Rune Band of Wizardry (22339) | 11.6 |  |  |  | 11.6 | 22.5 | 9.6 | top, guide |  |
| 5 | Don Julio's Band (19325) | 9.9 |  |  |  | 9.9 | 21.3 | 7.8 | top |  |
| 6 | Band of Fallen Ambition (280212) | 3.2 |  |  |  | 3.2 | 21.2 | 0.0 | top |  |
| 7 | Warden's Signet of Brilliance (275982) | 21.1 |  |  |  | 21.1 | 20.8 | 21.1 | top, guide |  |
| 8 | Flaming Band of Intellect (12926, suffix 176) | 19.9 |  |  |  | 19.9 | 19.8 | 20.0 | top, guide |  |
| 9 | Gloomrunner's Ring (278426) | 3.0 |  |  |  | 3.0 | 19.9 | 0.0 | top |  |
| 10 | Ring of Demonic Guile (18314) | 7.2 |  |  |  | 7.2 | 19.1 | 5.3 | top, guide |  |
| 11 | Songstone of Ironforge (12543) | 19.0 |  |  |  | 19.0 | 18.8 | 19.1 | top, guide |  |
| 12 | Watcher's Signet of Brilliance (275977) | 18.9 |  |  |  | 18.9 | 18.7 | 18.8 | top |  |
| 13 | Ring of Last Light (278311) | 9.5 |  |  |  | 9.5 | 18.7 | 7.8 | top |  |
| 14 | The Postmaster's Seal (13392) | 12.5 |  |  | 5.6 | 18.1 | 18.1 | 18.3 | top, unvalued: The Postmaster: 2 piece bonus not modelled, 4 piece bonus not modelled |  |
| 15 | Ring of Violet Diamonds (278921) | 17.6 |  |  |  | 17.6 | 17.6 | 17.7 | top |  |
| 16 | Dragonslayer's Signet (18403) | 17.0 |  |  |  | 17.0 | 17.6 | 17.0 | top |  |
| 17 | Maiden's Circle (13001) | 16.7 |  |  |  | 16.7 | 16.7 | 16.8 | top, guide |  |
| 18 | Jereman's Bauble (275738) | 16.1 |  |  |  | 16.1 | 16.4 | 16.2 | top, guide |  |
| 19 | Band of the Damned (276073) | 15.9 |  |  |  | 15.9 | 16.2 | 16.1 | top, guide |  |
| 20 | Astraea's Promise (278498) | 15.7 |  |  |  | 15.7 | 16.1 | 15.9 | top |  |
| 22 | Don Rodrigo's Band (21563) | 15.9 |  |  |  | 15.9 | 15.9 | 15.9 | top |  |
| 23 | Don Mauricio's Band of Domination (22433) | 15.9 |  |  |  | 15.9 | 15.9 | 15.9 | top, guide |  |
| 24 | Tracker's Signet of Brilliance (275973) | 15.2 |  |  |  | 15.2 | 15.1 | 15.2 | top |  |
| 25 | Votive Ring (278519) | 13.4 |  |  |  | 13.4 | 13.8 | 13.6 | top |  |
| 26 | Initiate's Signet of Brilliance (275969) | 13.7 |  |  |  | 13.7 | 13.7 | 13.7 | top |  |
| 27 | Ring of Feral Hunger (279512) | 13.2 |  |  |  | 13.2 | 13.3 | 13.2 | top |  |
| 35 | Nighthunt Signet (278547) | 13.2 |  |  |  | 13.2 | 13.2 | 13.2 | top |  |
| 36 | Darkened Apotheosis Signet (280213) | 12.8 |  |  |  | 12.8 | 12.9 | 12.9 | top |  |
| 38 | Seal of Rivendare (13345) | 12.0 |  |  |  | 12.0 | 12.7 | 12.1 | guide |  |
| 44 | Loop of Lingering Echoes (278433) | 11.1 |  |  |  | 11.1 | 11.8 | 11.1 | conditional |  |
| 123 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (71 of 123 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Prism of Duality (278304) | 2.4 | 8.4 |  |  | 10.8 | 24.3 | 8.4 | top, conditional | yes |
| 2 | Cannonball Runner (13382) | 1.0 | 14.0 |  |  | 15.0 | 20.6 | 14.0 | top, conditional |  |
| 3 | Chained Essence of Eranikus (10455) | 0.0 | 16.0 |  |  | 16.0 | 16.0 | 16.0 | top, current | yes |
| 4 | Blackhand's Breadth (13965) | 7.9 | 6.8 |  |  | 14.7 | 14.9 | 14.6 | top, conditional |  |
| 5 | Weakness Analyzer (272438) | 13.2 | 1.4 |  |  | 14.6 | 14.2 | 14.7 | top, current |  |
| 6 | Left Tusk of Umbrinoth (278990) | 2.2 |  |  |  | 2.2 | 14.6 | 0.0 | top, conditional |  |
| 7 | Smolderweb's Eye (13213) | 2.0 |  |  |  | 2.0 | 13.3 | 0.0 | top, guide |  |
| 8 | Infernal Lasso (219345) | 5.9 | 5.6 |  |  | 11.5 | 11.3 | 11.5 | top, guide |  |
| 9 | Briarwood Reed (12930) | 11.0 |  |  |  | 11.0 | 10.6 | 11.1 | top, guide |  |
| 10 | Bolt's Charged Eyeball (280032) | 0.0 | 10.0 |  |  | 10.0 | 10.0 | 10.0 | top, conditional |  |
| 11 | Everlook Delivery Bot (274760) | 0.0 | 9.9 |  |  | 9.9 | 9.9 | 9.9 | top |  |
| 12 | Cleansed Vilebranch Icon (270276) | 9.8 |  |  |  | 9.8 | 9.7 | 9.8 | top, guide |  |
| 13 | Cleansed Vilebranch Medallion (270275) | 1.4 |  |  |  | 1.4 | 9.3 | 0.0 | top, guide |  |
| 14 | Eye of the Beast (13968) | 7.9 | 1.1 |  |  | 9.0 | 9.2 | 8.9 | top, guide |  |
| 15 | Draconic Infused Emblem (22268) | 0.0 | 8.7 |  |  | 8.7 | 8.7 | 8.7 | top, guide |  |
| 16 | Zarla's Snack Pouch (276744) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | top, guide |  |
| 17 | Barov Peasant Caller (14023) | 0.0 | 7.9 |  |  | 7.9 | 7.9 | 7.9 | top |  |
| 18 | Smokey's Lighter (13171) | 0.0 | 7.6 |  |  | 7.6 | 7.6 | 7.6 | top, conditional |  |
| 19 | Everlook Pathcarver (274759) | 0.0 | 6.8 |  |  | 6.8 | 6.8 | 6.8 | top |  |
| 20 | Darkmoon Card: Blue Dragon (19288) | 0.0 | 5.5 |  |  | 5.5 | 5.5 | 5.5 | top |  |
| 21 | Serenity Field (272439) | 5.1 | -0.1 |  |  | 5.0 | 4.9 | 5.1 | top |  |
| 22 | Uther's Strength (11302) | 4.4 |  |  |  | 4.4 | 4.2 | 4.4 | top |  |
| 24 | Second Wind (11819) | 3.7 | -0.3 |  |  | 3.3 | 3.2 | 3.3 | top, conditional |  |
| 30 | Ankh of Life (1713) | 1.9 |  |  |  | 1.9 | 2.0 | 2.0 | unvalued: unmodelled use |  |
| 32 | Thunderbrew's Boot Flask (744) | 1.2 |  |  |  | 1.2 | 1.4 | 1.3 | unvalued: unmodelled use |  |
| 33 | Golden Banana (270226) | 0.0 | 1.0 |  |  | 1.0 | 1.0 | 1.0 | conditional |  |
| 37 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 39 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 40 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 42 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 47 | Hand of Justice (11815) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 49 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 50 | Seal of the Dawn (13209) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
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
| 70 | Counterattack Lodestone (18537) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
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
| 89 | Heart of Wyrmthalak (22321) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 91 | Highborne Research Tablet (260205) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 97 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |
| 98 | Scented Runewood Brooch (269741) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 102 | Heart of the Primeval (274615) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | guide |  |
| 111 | Old Gloomlurker Eye (278419) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 113 | Wild God's Favor (278487) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 116 | Right Tusk of Umbrinoth (280573) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 121 | Flamebreak Talisman (280071) | 0.0 | -0.0 |  |  | -0.0 | -0.0 | -0.0 | conditional |  |

## mainhand (42 of 631 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulrip Staff (278229) | 94.6 | 6.3 |  |  | 100.8 | 99.6 | 101.0 | top, top two-hand, conditional |  |
| 2 | Elemental Mage Staff (944) | 90.1 |  |  |  | 90.1 | 88.5 | 90.5 | top, top two-hand, guide |  |
| 3 | Ironbark Staff (20069) | 85.8 |  |  |  | 85.8 | 84.6 | 85.9 | top, top two-hand |  |
| 4 | Eventide Blade (278221) | 79.8 |  |  |  | 79.8 | 77.5 | 80.0 | top, top one-hand, conditional | yes |
| 5 | Dream's Divide (279513) | 70.6 |  |  |  | 70.6 | 79.9 | 68.9 | top, top one-hand, current |  |
| 6 | Astralthorn Dagger (278454) | 76.8 |  |  |  | 76.8 | 74.1 | 77.1 | top, top one-hand |  |
| 7 | Staff of Sorrow (280082) | 60.2 |  |  |  | 60.2 | 76.4 | 57.6 | top, top two-hand, guide |  |
| 8 | Parallax (278671) | 75.3 |  |  |  | 75.3 | 75.8 | 75.8 | top, top two-hand |  |
| 9 | Lord Valthalak's Staff of Command (22335) | 62.5 |  |  |  | 62.5 | 72.9 | 60.7 | top, top two-hand, guide |  |
| 10 | Sageclaw (20070) | 72.5 |  |  |  | 72.5 | 70.4 | 72.7 | top, top one-hand, guide |  |
| 11 | Nanaya's Control Spire (280023) | 72.1 |  |  |  | 72.1 | 71.2 | 72.6 | top, top two-hand, guide |  |
| 12 | Headmaster's Charge (13937) | 69.2 | 2.5 |  |  | 71.6 | 69.6 | 72.2 | top, top two-hand, guide |  |
| 13 | Rod of the Ogre Magi (18534) | 69.7 |  |  |  | 69.7 | 69.2 | 70.0 | top, top two-hand, guide |  |
| 14 | Gallowsbough (278664) | 68.2 |  |  |  | 68.2 | 68.5 | 68.3 | top, top two-hand |  |
| 15 | Stoneflower Staff (18353) | 68.0 |  |  |  | 68.0 | 67.5 | 68.1 | top, top two-hand, guide |  |
| 16 | Wit's Edge (276632) | 63.8 |  |  |  | 63.8 | 61.8 | 64.1 | top, top one-hand, guide |  |
| 17 | Crackling Staff (19102) | 63.4 |  |  |  | 63.4 | 62.7 | 63.7 | top, top two-hand |  |
| 18 | Trindlehaven Staff (13161) | 62.7 |  |  |  | 62.7 | 62.5 | 63.2 | top |  |
| 19 | Witchblade (13964) | 62.2 |  |  |  | 62.2 | 60.5 | 62.5 | top, top one-hand, guide |  |
| 20 | Dancing Sliver (15854) | 58.8 |  |  |  | 58.8 | 58.0 | 59.4 | top |  |
| 21 | Clever Expeditionary's Spellblade (271928) | 57.6 |  |  |  | 57.6 | 56.4 | 57.9 | top one-hand, top, guide |  |
| 23 | Flarethorn (22266) | 56.7 |  |  |  | 56.7 | 55.0 | 57.0 | top one-hand, guide |  |
| 25 | Blade of Eternal Darkness (17780) | 45.5 | 10.6 |  |  | 56.1 | 54.5 | 56.3 | top one-hand |  |
| 26 | Grove Subjugator's Blade (287034) | 56.2 |  |  |  | 56.2 | 54.5 | 56.2 | top one-hand, guide |  |
| 27 | Arbiter's Blade (11784) | 47.3 |  |  |  | 47.3 | 53.8 | 46.1 | guide |  |
| 28 | Spire of the Stoneshaper (12532) | 53.1 |  |  |  | 53.1 | 52.3 | 53.4 | unvalued: unmodelled use |  |
| 79 | Secare'alas, Edge of Shattering Skies (278461) | 2.6 |  |  |  | 2.6 | 17.2 | 0.0 | conditional |  |
| 81 | Yjn'raathma, Sword of the Still Wind (278224) | 2.2 |  |  |  | 2.2 | 14.6 | 0.0 | conditional |  |
| 85 | Ironwood Blade (279259) | 2.0 |  |  |  | 2.0 | 13.3 | 0.0 | guide |  |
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
| 157 | Silent Fang (13953) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |
| 171 | Fiendish Machete (18310) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | conditional |  |
| 173 | Sprinter's Sword (18410) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled chance on hit |  |

## offhand (27 of 570 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Ancient Cornerstone Grimoire (17067) | 21.6 | 31.6 |  |  | 53.2 | 53.4 | 53.4 | top | yes |
| 2 | Book of the Dead (13353) | 7.0 | 31.6 |  |  | 38.6 | 39.5 | 38.7 | top |  |
| 3 | Tome of Fiery Arcana (19311) | 25.1 |  |  |  | 25.1 | 24.2 | 25.2 | top, current |  |
| 4 | Therazane's Touch (19315) | 21.3 |  |  |  | 21.3 | 20.5 | 21.4 | top |  |
| 5 | Scepter of Interminable Focus (22329) | 13.0 |  |  |  | 13.0 | 19.4 | 12.0 | top, guide |  |
| 6 | Obsidian Bauble (18316) | 18.2 |  |  |  | 18.2 | 18.4 | 18.2 | top, guide |  |
| 7 | Tome of the Lost (22253) | 15.8 |  |  |  | 15.8 | 15.6 | 15.8 | top, guide |  |
| 8 | High Councillor's Scepter of Fiery Wrath (15941, suffix 1890) | 15.6 |  |  |  | 15.6 | 15.0 | 15.7 | top |  |
| 9 | Master's Rod of Fiery Wrath (15942, suffix 1890) | 15.6 |  |  |  | 15.6 | 15.0 | 15.7 | top |  |
| 10 | Eternal Rod of Fiery Wrath (15989, suffix 1890) | 15.6 |  |  |  | 15.6 | 15.0 | 15.7 | top |  |
| 11 | Spirit of Aquementas (11904) | 15.4 |  |  |  | 15.4 | 14.9 | 15.5 | top, guide |  |
| 12 | Drakestone of Fiery Wrath (10796, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 13 | Mystical Orb of Fiery Wrath (15938, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 14 | Councillor's Scepter of Fiery Wrath (15939, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 15 | Elegant Scepter of Fiery Wrath (15940, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 16 | Bonecaster's Star of Fiery Wrath (15986, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 17 | Astral Orb of Fiery Wrath (15987, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 18 | Resplendent Orb of Fiery Wrath (15988, suffix 1889) | 14.2 |  |  |  | 14.2 | 13.7 | 14.3 | top |  |
| 19 | Cloud Stone (17737) | 4.5 |  |  |  | 4.5 | 13.9 | 2.9 | top |  |
| 20 | Duskwoven Branch of Fiery Wrath (15936, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 21 | Opulent Scepter of Fiery Wrath (15984, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 22 | Arachnidian Branch of Fiery Wrath (15985, suffix 1888) | 13.6 |  |  |  | 13.6 | 13.1 | 13.6 | top |  |
| 23 | Skull of Burning Shadows (13524) | 2.0 |  |  |  | 2.0 | 13.3 | 0.0 | top |  |
| 31 | Penelope's Rose (15805) | 10.7 |  |  |  | 10.7 | 11.2 | 10.8 | guide |  |
| 50 | Testament of Hope (13315) | 5.2 |  |  |  | 5.2 | 5.1 | 5.3 | unvalued: unmodelled use |  |
| 53 | Lapidis Tankard of Tidesippe (4696) | 4.3 |  |  |  | 4.3 | 4.8 | 4.5 | unvalued: unmodelled use |  |
| 71 | Furbolg Medicine Pouch (16768) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## ranged (21 of 186 options)

| rank | item | stats | effects | weapon | set | total current | total below 17% spell hit | total above 17% spell hit | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Wand of Forgotten Wails (278226) | 12.8 |  |  |  | 12.8 | 12.8 | 12.9 | top |  |
| 2 | Bonecreeper Stylus (13938) | 9.9 |  |  |  | 9.9 | 9.9 | 9.9 | top, guide |  |
| 3 | Sorrow's Reflection (278667) | 9.8 |  |  |  | 9.8 | 9.7 | 9.8 | top |  |
| 4 | Pyric Caduceus (11748) | 9.3 |  |  |  | 9.3 | 9.0 | 9.3 | top, guide |  |
| 5 | Oblivion's Touch (18761) | 9.1 |  |  |  | 9.1 | 9.3 | 9.2 | top, guide |  |
| 6 | Lunar Wand of Fiery Wrath (15283, suffix 1883) | 8.8 |  |  |  | 8.8 | 8.5 | 8.8 | top |  |
| 7 | Ritssyn's Wand of Bad Mojo (22408) | 8.1 |  |  |  | 8.1 | 7.8 | 8.1 | top, current | yes |
| 8 | Felflick's Fire Flicker (275837) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top, guide |  |
| 9 | Glowstar Rod of Fiery Wrath (15281, suffix 1882) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top |  |
| 10 | Dragon Finger of Fiery Wrath (15282, suffix 1882) | 7.5 |  |  |  | 7.5 | 7.2 | 7.5 | top |  |
| 11 | Ivory Wand of Fiery Wrath (15279, suffix 1881) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | top |  |
| 12 | Wizard's Hand of Fiery Wrath (15280, suffix 1881) | 6.8 |  |  |  | 6.8 | 6.5 | 6.8 | top |  |
| 13 | Lethtendris's Wand (18301) | 6.6 |  |  |  | 6.6 | 6.4 | 6.6 | top |  |
| 14 | Greater Eternal Wand (249237) | 6.6 |  |  |  | 6.6 | 6.4 | 6.6 | top |  |
| 15 | Satyr's Touch (287036) | 1.0 |  |  |  | 1.0 | 6.6 | 0.0 | top, guide |  |
| 16 | Torch of Light (279246) | 6.1 |  |  |  | 6.1 | 6.1 | 6.3 | top, guide |  |
| 17 | Lesser Eternal Wand (249232) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | top |  |
| 18 | Wand of Pale Light (278305) | 5.9 |  |  |  | 5.9 | 5.7 | 5.9 | top |  |
| 19 | Tidesong Wand (276735) | 5.4 |  |  |  | 5.4 | 5.7 | 5.4 | top |  |
| 20 | Wand of Eternal Light (22254) | 5.1 |  |  |  | 5.1 | 5.5 | 5.2 | top |  |
| 21 | Sparklance Wand (280031) | 4.9 |  |  |  | 4.9 | 5.1 | 5.0 | top |  |


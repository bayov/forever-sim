# Shortlist: paladin_protection_balanced

Made 2026-12-07 by `rotopt -gear-shortlist` (tools/rotopt/shortlist.go), cache key `acc80bce4ea3926078c4`, in 5m37s. Each slot keeps the top 20 items by score under each regime, the guide items, the current pick, the items with an effect the scorer can't value and the other pieces of a valued set. The full sims pick from these.

A score is in the search's own unit (DPS, or the tank or healer score) on the current set: stats by the regime's stat weights, plus the measured effects (procs, uses), the weapon as a whole past its stats (damage, speed, skill) and the item's share of its set's bonuses. A weapon's value is next to the current set's weapon, so only the order within a slot means something.

Current set: hit 8.0% (at 8% hit), Defense 329.0 (below 440 Defense).

Final set: hit 8.0% (at 8% hit), Defense 328.0 (below 440 Defense).

Weights per point (the six largest):

- current: Expertise 77.0447, Crit 32.5384, Hit 12.2901, Block 11.3931, Parry 9.5871, Dodge 6.9238
- below 8% hit: Expertise 56.3761, Hit 48.4661, Crit 29.8540, Block 13.3526, Parry 11.8570, Dodge 9.5854
- above 8% hit: Expertise 77.2478, Crit 32.5201, Hit 12.3542, Block 10.8214, Parry 9.9714, Dodge 6.2829
- below 440 Defense: Expertise 69.0013, Crit 33.2017, Block 19.4886, Parry 13.8283, Dodge 10.8772, Hit 10.1321
- above 440 Defense: Expertise 69.0285, Crit 32.7088, Block 21.5638, Parry 18.4139, Dodge 13.1926, Hit 9.1543

## head (42 of 2500 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Stalwart Helm (250599) | 220.1 |  |  |  | 220.1 | 288.1 | 221.9 | 203.1 | 199.2 | top, current | yes |
| 2 | Lionheart Helm (12640) | 181.0 |  |  |  | 181.0 | 247.5 | 182.4 | 166.7 | 162.3 | top, guide |  |
| 3 | Soulforge Greathelm (226976) | 198.4 |  |  | 19.7 | 218.1 | 213.1 | 219.8 | 202.0 | 201.7 | top |  |
| 4 | Soulforge Faceguard (226989) | 181.1 |  |  | 19.7 | 200.7 | 199.7 | 203.6 | 184.6 | 186.1 | top, guide |  |
| 5 | Helm of the Executioner (22411) | 146.8 |  |  |  | 146.8 | 200.8 | 149.4 | 129.3 | 127.3 | top, guide |  |
| 6 | Enriched Thorium Helm (250597) | 188.1 |  |  |  | 188.1 | 186.1 | 191.1 | 178.8 | 179.3 | top, guide |  |
| 7 | Soulforge Crown (226981) | 167.1 |  |  | 19.7 | 186.7 | 183.2 | 188.4 | 171.2 | 170.9 | top |  |
| 8 | Mask of the Unforgiven (13404) | 109.5 |  |  |  | 109.5 | 179.4 | 111.0 | 105.4 | 104.1 | top |  |
| 9 | Outlaw's Collar (279253) | 171.3 |  |  |  | 171.3 | 165.9 | 172.4 | 171.4 | 176.9 | top |  |
| 10 | Blessed Plate Helm (250593) | 151.4 |  |  | 21.6 | 172.9 | 170.2 | 174.5 | 161.7 | 160.5 | top |  |
| 11 | Grand Crusader's Helm (18718) | 162.6 |  |  |  | 162.6 | 160.7 | 164.8 | 148.8 | 147.8 | top, guide |  |
| 12 | Helm of Valor (16731) | 153.6 |  |  | 8.3 | 161.9 | 160.9 | 164.2 | 150.2 | 152.2 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Blue Dragonscale Helm (252604) | 128.4 |  |  |  | 128.4 | 161.9 | 128.9 | 116.8 | 115.9 | top |  |
| 14 | Lightforge Helm (16727) | 138.1 |  |  | 19.5 | 157.6 | 156.2 | 159.0 | 143.9 | 146.2 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Carrion Scorpid Helm (18479) | 124.2 |  |  |  | 124.2 | 158.6 | 125.8 | 113.9 | 112.5 | top |  |
| 16 | Exalted Helmet of Magic (14979, suffix 990558) | 156.8 |  |  |  | 156.8 | 153.5 | 158.1 | 145.6 | 143.9 | top |  |
| 17 | Hyperion Helm of Magic (10388, suffix 990558) | 155.9 |  |  |  | 155.9 | 152.6 | 157.3 | 144.9 | 143.2 | top, guide |  |
| 18 | Commander's Helm of Magic (10379, suffix 990568) | 151.3 |  |  |  | 151.3 | 148.1 | 152.6 | 140.5 | 139.0 | top |  |
| 19 | Dinofrill Casque (280019) | 150.4 |  |  |  | 150.4 | 146.7 | 151.6 | 147.0 | 151.1 | top |  |
| 20 | Spellweaver's Turban (22267) | 118.3 |  |  |  | 118.3 | 150.9 | 118.7 | 113.4 | 111.9 | top |  |
| 21 | Helm of Narv (2245) | 147.5 |  |  |  | 147.5 | 146.0 | 149.1 | 142.4 | 147.5 | top |  |
| 22 | Foreman's Head Protector (22223) | 146.7 |  |  |  | 146.7 | 144.6 | 148.3 | 133.3 | 133.1 | top |  |
| 23 | Defias Enforcer's Mask (287019) | 146.0 |  |  |  | 146.0 | 124.9 | 147.6 | 132.4 | 132.9 | top, unvalued: set not in the sim |  |
| 24 | Enchanted Thorium Helm (12620) | 144.3 |  |  |  | 144.3 | 144.2 | 147.4 | 136.2 | 137.3 | top, guide |  |
| 25 | Heroic Skullcap of Magic (14935, suffix 990537) | 144.4 |  |  |  | 144.4 | 141.4 | 145.7 | 133.9 | 132.4 | top |  |
| 26 | Glorious Headdress of Magic (14969, suffix 990537) | 143.6 |  |  |  | 143.6 | 140.6 | 144.8 | 133.2 | 131.7 | top |  |
| 27 | The Black Helm (276071) | 140.6 |  |  |  | 140.6 | 140.5 | 143.7 | 132.4 | 133.3 | top, guide |  |
| 31 | Backwood Helm (18421) | 135.3 |  |  |  | 135.3 | 131.3 | 135.5 | 133.1 | 138.0 | top |  |
| 34 | Warbear Helm (252485) | 134.0 |  |  |  | 134.0 | 132.2 | 135.5 | 130.7 | 135.1 | top |  |
| 39 | Coif of Elements (16667) | 110.4 |  |  | 20.4 | 130.8 | 129.2 | 131.6 | 119.7 | 120.8 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 44 | Beaststalker's Cap (16677) | 118.6 |  |  | 6.9 | 125.5 | 124.1 | 126.0 | 121.6 | 127.7 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 47 | Imperial Plate Helm (12427) | 111.1 |  |  | 12.9 | 124.0 | 123.5 | 126.0 | 112.3 | 111.7 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 56 | Gyth's Skull of Arcane Resistance (12952, suffix 1320) | 117.2 |  |  |  | 117.2 | 117.8 | 120.1 | 110.2 | 111.2 | guide |  |
| 57 | Savage Gladiator Helm (11729) | 118.5 |  |  |  | 118.5 | 117.5 | 120.0 | 113.0 | 116.4 | unvalued: set not in the sim |  |
| 59 | Shadowcraft Cap (16707) | 104.5 |  |  | 6.9 | 111.4 | 109.7 | 111.9 | 112.2 | 117.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 85 | Dreadmist Mask (16698) | 83.9 |  |  | 19.5 | 103.5 | 101.8 | 103.9 | 96.5 | 98.2 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 119 | The Postmaster's Band (13390) | 77.5 |  |  | 11.8 | 89.3 | 87.5 | 89.4 | 82.9 | 84.5 | set partner |  |
| 123 | Wildheart Cowl (16720) | 63.2 |  |  | 24.5 | 87.7 | 86.9 | 88.1 | 80.9 | 82.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 129 | Magister's Crown (16686) | 66.9 |  |  | 19.5 | 86.4 | 85.0 | 86.3 | 79.6 | 81.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Devout Crown (16693) | 59.7 |  |  | 19.5 | 79.2 | 78.3 | 79.4 | 72.7 | 74.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 199 | Twilight Cultist Cowl (20408) | 7.6 |  |  |  | 7.6 | 7.7 | 7.8 | 6.4 | 6.2 | unvalued: set not in the sim |  |
| 200 | Bloodsail Admiral's Hat (12185) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## neck (36 of 607 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Horn of Ve'han (275736) | 44.7 |  |  |  | 44.7 | 91.8 | 45.7 | 43.9 | 43.8 | top, guide |  |
| 2 | Nacreous Shell Necklace (22403) | 54.1 |  |  |  | 54.1 | 89.2 | 54.4 | 49.6 | 49.3 | top, guide |  |
| 3 | Orb of the Darkmoon (19426) | 86.1 |  |  |  | 86.1 | 83.8 | 86.9 | 83.6 | 83.7 | top, guide |  |
| 4 | Amulet of the Darkmoon (19491) | 71.0 |  |  |  | 71.0 | 69.0 | 70.7 | 76.0 | 81.3 | top, current |  |
| 5 | Star of Mystaria (12103) | 31.1 |  |  |  | 31.1 | 78.1 | 31.3 | 26.4 | 25.8 | top |  |
| 6 | Everstaring Abomination Eye (284097) | 37.5 |  |  |  | 37.5 | 73.8 | 38.3 | 33.3 | 32.9 | top |  |
| 7 | Beads of Ogre Might (22150) | 38.0 |  |  |  | 38.0 | 73.7 | 38.4 | 34.8 | 34.1 | top |  |
| 8 | Emberfury Talisman (12929) | 69.2 |  |  |  | 69.2 | 66.7 | 69.8 | 69.5 | 69.3 | top |  |
| 9 | Pendant of Celerity (22340) | 32.7 |  |  |  | 32.7 | 68.1 | 32.4 | 34.0 | 35.6 | top |  |
| 10 | Evil Eye Pendant (18381) | 43.7 |  |  |  | 43.7 | 42.6 | 43.5 | 53.8 | 58.9 | top |  |
| 11 | Artifact Seeker's Pendant (277202) | 55.0 |  |  |  | 55.0 | 53.9 | 55.4 | 55.6 | 58.2 | top |  |
| 12 | Scout's Medallion (19534) | 50.1 |  |  |  | 50.1 | 49.0 | 50.0 | 53.6 | 57.9 | top |  |
| 13 | Sentimental Locket (276740) | 21.2 |  |  |  | 21.2 | 57.0 | 21.3 | 19.1 | 18.1 | top |  |
| 14 | Lady Maye's Pendant (14558) | 55.9 |  |  |  | 55.9 | 54.5 | 56.0 | 51.8 | 53.2 | top |  |
| 15 | Beads of Ogre Mojo (22149) | 54.5 |  |  |  | 54.5 | 52.9 | 54.6 | 51.5 | 52.4 | top, guide |  |
| 16 | Museum Keeper's Chain (281636) | 54.0 |  |  |  | 54.0 | 52.7 | 54.3 | 50.8 | 51.7 | top |  |
| 17 | Conqueror's Pendant (270126) | 53.4 |  |  |  | 53.4 | 51.9 | 53.6 | 51.0 | 51.5 | top |  |
| 18 | Archlight Talisman (15856) | 53.0 |  |  |  | 53.0 | 51.6 | 53.3 | 50.2 | 51.0 | top, guide |  |
| 19 | Talisman of Evasion (13177) | 34.5 |  |  |  | 34.5 | 36.5 | 33.9 | 45.4 | 50.8 | top, guide |  |
| 20 | Prismatic Pendant of the Defender (12048, suffix 990423) | 48.4 |  |  |  | 48.4 | 47.8 | 49.4 | 49.2 | 50.2 | top |  |
| 20 | Prismatic Pendant of the Knight (12048, suffix 990418) | 49.9 |  |  |  | 49.9 | 48.9 | 50.6 | 47.8 | 48.2 | top |  |
| 21 | Woven Ivy Necklace (19159) | 45.4 |  |  |  | 45.4 | 44.5 | 45.6 | 47.0 | 49.7 | top |  |
| 22 | Illegible Dogtags (274384) | 48.9 |  |  |  | 48.9 | 47.4 | 49.1 | 47.1 | 47.4 | top |  |
| 23 | Animated Chain Necklace (18723) | 47.9 |  |  |  | 47.9 | 46.8 | 48.4 | 46.2 | 46.4 | top |  |
| 24 | Vermilion Necklace of the Defender (12027, suffix 990424) | 46.5 |  |  |  | 46.5 | 45.9 | 47.4 | 47.4 | 48.4 | top |  |
| 24 | Vermilion Necklace of the Knight (12027, suffix 990422) | 46.6 |  |  |  | 46.6 | 45.7 | 47.3 | 44.7 | 45.1 | top |  |
| 25 | Granite Necklace of the Defender (12036, suffix 990424) | 46.5 |  |  |  | 46.5 | 45.9 | 47.4 | 47.4 | 48.4 | top |  |
| 25 | Granite Necklace of the Knight (12036, suffix 990422) | 46.6 |  |  |  | 46.6 | 45.7 | 47.3 | 44.7 | 45.1 | top |  |
| 26 | Jungle Necklace of the Defender (12046, suffix 990424) | 46.5 |  |  |  | 46.5 | 45.9 | 47.4 | 47.4 | 48.4 | top |  |
| 26 | Jungle Necklace of the Knight (12046, suffix 990422) | 46.6 |  |  |  | 46.6 | 45.7 | 47.3 | 44.7 | 45.1 | top |  |
| 28 | Mark of Fordring (15411) | 45.6 |  |  |  | 45.6 | 42.5 | 45.6 | 46.4 | 45.9 | top |  |
| 36 | Verek's Collar (11755) | 33.7 |  |  |  | 33.7 | 36.1 | 33.7 | 38.8 | 41.8 | guide |  |
| 39 | Medallion of Grand Marshal Morris (13091) | 32.2 |  |  |  | 32.2 | 32.3 | 33.2 | 38.3 | 40.1 | guide |  |
| 58 | Drakefire Amulet (16309) | 26.9 |  |  |  | 26.9 | 28.6 | 27.6 | 27.6 | 28.1 | guide |  |
| 74 | Lei of Lilies (1315) | 19.4 |  |  |  | 19.4 | 19.5 | 19.9 | 17.8 | 18.3 | unvalued: unmodelled use |  |
| 81 | Lady Alizabeth's Pendant (13002) | 15.5 |  |  |  | 15.5 | 15.6 | 16.0 | 14.2 | 14.6 | guide |  |

## shoulder (36 of 2170 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Spaulders (226969) | 198.5 |  |  | 19.7 | 218.1 | 196.4 | 219.8 | 196.6 | 196.4 | top, current |  |
| 2 | Darkspear Mantle (272107) | 181.5 |  |  |  | 181.5 | 177.9 | 184.1 | 166.7 | 165.6 | top |  |
| 3 | Defiler's Plate Spaulders (20212) | 163.5 |  |  | 12.1 | 175.6 | 173.8 | 177.2 | 167.2 | 171.0 | top |  |
| 4 | Lightforge Spaulders (16729) | 121.0 |  |  | 19.5 | 140.5 | 172.5 | 141.9 | 127.3 | 127.7 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 5 | Darkspear Spaulders (272108) | 167.2 |  |  |  | 167.2 | 164.4 | 169.9 | 152.5 | 151.7 | top |  |
| 6 | Soulforge Pauldrons (226987) | 146.2 |  |  | 19.7 | 165.8 | 167.2 | 167.4 | 162.7 | 165.6 | top, guide |  |
| 7 | Defiler's Lamellar Spaulders (20184) | 155.9 |  |  |  | 155.9 | 154.1 | 157.0 | 147.2 | 151.4 | top |  |
| 8 | Darkspear Epaulets (272106) | 148.9 |  |  |  | 148.9 | 144.4 | 149.0 | 150.5 | 156.8 | top |  |
| 9 | Stockade Pauldrons (14552) | 150.0 |  |  |  | 150.0 | 149.1 | 152.9 | 144.0 | 145.0 | top, guide |  |
| 10 | Spaulders of Containment (287022) | 147.1 |  |  |  | 147.1 | 126.1 | 148.7 | 132.1 | 132.1 | top |  |
| 11 | Darkspear Pauldrons (272105) | 129.0 |  |  |  | 129.0 | 124.4 | 128.8 | 134.0 | 140.6 | top |  |
| 12 | Spaulders of Valor (16733) | 129.8 |  |  | 8.3 | 138.0 | 137.2 | 139.9 | 131.9 | 134.3 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Crystalline Pauldrons (279904) | 130.5 |  |  |  | 130.5 | 127.8 | 132.3 | 121.7 | 121.4 | top |  |
| 14 | Blessed Plate Pauldrons (250586) | 109.3 |  |  | 21.6 | 130.8 | 129.2 | 132.2 | 121.7 | 120.8 | top |  |
| 15 | Slamshot Shoulders (13166) | 113.9 |  |  |  | 113.9 | 132.1 | 116.2 | 100.1 | 99.2 | top, guide |  |
| 16 | Defiler's Chain Pauldrons (20158) | 117.4 |  |  | 12.1 | 129.4 | 128.0 | 129.8 | 125.2 | 131.4 | top |  |
| 17 | Defiler's Leather Shoulders (20194) | 115.1 |  |  | 12.1 | 127.2 | 125.7 | 128.1 | 125.7 | 130.6 | top |  |
| 18 | Soulforge Epaulets (226979) | 108.2 |  |  | 19.7 | 127.8 | 127.4 | 129.3 | 113.9 | 113.9 | top |  |
| 19 | Hyperion Pauldrons of Magic (10390, suffix 990447) | 127.9 |  |  |  | 127.9 | 125.4 | 129.1 | 117.9 | 116.4 | top |  |
| 20 | Cliffbreaker's Pauldrons (284064) | 126.5 |  |  |  | 126.5 | 124.8 | 128.2 | 115.9 | 115.1 | top |  |
| 21 | Ebonsteel Spaulders (12557) | 125.8 |  |  |  | 125.8 | 125.3 | 127.6 | 115.4 | 117.0 | top, guide |  |
| 22 | Defiler's Mail Pauldrons (20203) | 111.5 |  |  | 12.1 | 123.6 | 121.9 | 124.1 | 115.0 | 118.8 | top |  |
| 23 | Savage Gladiator Shoulders (277117) | 88.1 |  |  |  | 88.1 | 124.0 | 89.6 | 78.4 | 77.3 | unvalued: set not in the sim |  |
| 30 | Bile-etched Spaulders (18384) | 114.7 |  |  |  | 114.7 | 114.2 | 116.6 | 107.5 | 108.3 | guide |  |
| 51 | Defiler's Epaulets (20176) | 95.9 |  |  | 4.3 | 100.3 | 98.6 | 101.1 | 90.5 | 92.0 | set partner |  |
| 58 | Imperial Plate Shoulders (12428) | 82.6 |  |  | 12.9 | 95.5 | 95.2 | 97.0 | 86.2 | 85.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 59 | Beaststalker's Mantle (16679) | 89.3 |  |  | 6.9 | 96.2 | 95.5 | 97.0 | 91.0 | 94.4 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 60 | Shadowcraft Spaulders (16708) | 80.3 |  |  | 6.9 | 87.2 | 92.9 | 87.0 | 90.3 | 95.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 73 | Pauldrons of Elements (16669) | 70.6 |  |  | 20.4 | 91.0 | 90.9 | 92.0 | 81.5 | 82.5 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 76 | Dreadmist Mantle (16701) | 70.6 |  |  | 19.5 | 90.1 | 88.8 | 90.6 | 84.5 | 85.6 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 87 | Stormshroud Shoulders (15058) | 78.0 |  |  | 7.1 | 85.1 | 85.2 | 85.4 | 85.3 | 87.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 99 | Wildheart Spaulders (16718) | 57.4 |  |  | 24.5 | 81.9 | 81.1 | 82.2 | 75.6 | 76.7 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 126 | Defias Enforcer's Shoulderpads (276741) | 69.5 |  |  |  | 69.5 | 67.8 | 70.5 | 65.6 | 65.5 | unvalued: set not in the sim |  |
| 134 | Magister's Mantle (16689) | 47.7 |  |  | 19.5 | 67.2 | 66.2 | 67.1 | 62.2 | 63.5 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 160 | Devout Mantle (16695) | 31.9 |  |  | 19.5 | 51.4 | 50.8 | 51.2 | 46.9 | 48.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 200 | Twilight Cultist Mantle (20406) | 7.0 |  |  |  | 7.0 | 7.1 | 7.2 | 5.9 | 5.7 | unvalued: set not in the sim |  |

## back (29 of 1446 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Arcanoweave Cloak (272411) | 66.7 |  |  |  | 66.7 | 101.1 | 66.8 | 62.1 | 61.3 | top, guide |  |
| 2 | Stalwart Cloak (272415) | 54.0 |  |  |  | 54.0 | 90.4 | 55.2 | 47.2 | 46.5 | top, guide |  |
| 3 | Howler's Furs (272414) | 47.5 |  |  |  | 47.5 | 83.2 | 48.1 | 43.2 | 42.4 | top |  |
| 4 | Shifting Cloak (18511) | 63.0 |  |  |  | 63.0 | 64.4 | 62.2 | 70.6 | 77.5 | top, current |  |
| 5 | Regal Direhorn Drape (280045) | 71.2 |  |  |  | 71.2 | 69.6 | 72.0 | 68.1 | 68.3 | top, guide |  |
| 6 | Fel Cape (279269) | 69.7 |  |  |  | 69.7 | 67.1 | 70.6 | 66.8 | 66.8 | top, guide |  |
| 7 | Frostwolf Advisor's Cloak (19085) | 67.8 |  |  |  | 67.8 | 66.3 | 68.6 | 64.7 | 64.8 | top |  |
| 8 | Hide of the Wild (18510) | 64.7 |  |  |  | 64.7 | 63.1 | 65.1 | 60.8 | 61.5 | top |  |
| 9 | Stoneskin Gargoyle Cape (13397) | 63.3 |  |  |  | 63.3 | 62.6 | 64.0 | 62.1 | 64.5 | top |  |
| 10 | Chromatic Cloak (18509) | 63.8 |  |  |  | 63.8 | 62.5 | 64.5 | 63.7 | 63.6 | top |  |
| 11 | Shadow Prowler's Cloak (22269) | 55.7 |  |  |  | 55.7 | 54.5 | 55.5 | 58.8 | 63.2 | top |  |
| 12 | Cloak of the Tidemistress (276737) | 42.6 |  |  |  | 42.6 | 60.8 | 43.6 | 37.6 | 37.4 | top, guide |  |
| 13 | Nightfall Drape (12465) | 58.3 |  |  |  | 58.3 | 57.4 | 59.2 | 55.0 | 55.3 | top |  |
| 14 | Predator's Shroud (287044) | 56.3 |  |  |  | 56.3 | 55.5 | 56.8 | 56.4 | 59.1 | top |  |
| 15 | Cloak of Flames (3475) | 21.8 |  |  |  | 21.8 | 58.8 | 22.1 | 19.7 | 18.7 | top |  |
| 16 | Master's Cloak of Magic (10249, suffix 990410) | 57.7 |  |  |  | 57.7 | 55.8 | 57.9 | 56.3 | 55.9 | top |  |
| 17 | Adventurer's Cape of Magic (10258, suffix 990410) | 57.7 |  |  |  | 57.7 | 55.8 | 57.9 | 56.3 | 55.9 | top |  |
| 18 | Masterwork Cape of Magic (10267, suffix 990410) | 57.7 |  |  |  | 57.7 | 55.8 | 57.9 | 56.3 | 55.9 | top |  |
| 19 | Supreme Cape of Magic (15437, suffix 990410) | 57.7 |  |  |  | 57.7 | 55.8 | 57.9 | 56.3 | 55.9 | top |  |
| 20 | Spritecaster Cape (11623) | 56.7 |  |  |  | 56.7 | 55.2 | 57.0 | 54.0 | 54.3 | top |  |
| 21 | Shroud of the Exile (15421) | 56.6 |  |  |  | 56.6 | 55.2 | 56.8 | 52.9 | 53.6 | top |  |
| 22 | Deathguard's Cloak (20068) | 54.8 |  |  |  | 54.8 | 53.8 | 55.2 | 53.8 | 55.4 | top |  |
| 23 | The Emperor's New Cape (11930) | 52.6 |  |  |  | 52.6 | 52.1 | 53.2 | 52.0 | 54.6 | top |  |
| 24 | Cape of the Black Baron (13340) | 46.2 |  |  |  | 46.2 | 44.7 | 45.6 | 50.5 | 54.3 | top |  |
| 26 | Battle Healer's Cloak (19526) | 53.3 |  |  |  | 53.3 | 52.4 | 54.1 | 50.3 | 50.5 | top |  |
| 27 | Deep Woodlands Cloak (19121) | 53.4 |  |  |  | 53.4 | 52.0 | 53.6 | 50.2 | 50.8 | top |  |
| 37 | Redoubt Cloak (18495) | 47.6 |  |  |  | 47.6 | 47.7 | 49.0 | 49.3 | 50.9 | guide |  |
| 61 | Bloodmoon Cloak (12967) | 44.0 |  |  |  | 44.0 | 44.2 | 45.3 | 42.6 | 43.6 | guide |  |
| 62 | Horseman's Unyielding Shroud (284100) | 44.2 |  |  |  | 44.2 | 43.7 | 45.0 | 41.3 | 41.7 | unvalued: set not in the sim |  |

## chest (42 of 3229 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Chestguards (226992) | 286.1 |  |  | 19.7 | 305.7 | 279.8 | 309.0 | 278.6 | 279.9 | top, guide | yes |
| 2 | Soulforge Breastplate (226973) | 225.4 |  |  | 19.7 | 245.1 | 240.0 | 247.2 | 226.8 | 226.0 | top |  |
| 3 | Breastplate of the Chromatic Flight (12895) | 210.2 |  |  |  | 210.2 | 209.8 | 213.1 | 202.8 | 206.9 | top, current |  |
| 4 | Enriched Thorium Breastplate (250595) | 184.9 |  |  |  | 184.9 | 184.0 | 188.4 | 173.8 | 174.4 | top, guide |  |
| 5 | Soulforge Embrace (226984) | 166.3 |  |  | 19.7 | 186.0 | 185.1 | 188.4 | 166.2 | 166.3 | top |  |
| 6 | Onyxia Scale Breastplate (15141) | 183.9 |  |  |  | 183.9 | 180.9 | 185.2 | 176.4 | 180.0 | top |  |
| 7 | Robes of Dark Summons (280057) | 121.3 |  |  |  | 121.3 | 184.2 | 122.5 | 112.7 | 111.0 | top |  |
| 8 | Furbolg Rib Protector (280084) | 129.4 |  |  |  | 129.4 | 182.4 | 130.2 | 123.8 | 127.3 | top |  |
| 9 | Energized Chestplate (18312) | 176.9 |  |  |  | 176.9 | 174.9 | 179.1 | 159.4 | 159.1 | top, guide |  |
| 10 | Savage Gladiator Chain (11726) | 177.4 |  |  |  | 177.4 | 171.8 | 178.6 | 173.0 | 175.7 | top, unvalued: set not in the sim |  |
| 11 | Plate of the Shaman King (13168) | 176.4 |  |  |  | 176.4 | 174.1 | 178.4 | 159.1 | 158.8 | top |  |
| 12 | Lightforge Breastplate (16726) | 156.6 |  |  | 19.5 | 176.1 | 174.6 | 178.3 | 158.1 | 158.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Burnished Pridescales (280073) | 140.9 |  |  |  | 140.9 | 176.8 | 143.3 | 123.4 | 121.5 | top |  |
| 14 | Breastplate of Valor (16730) | 165.7 |  |  | 8.3 | 174.0 | 173.0 | 176.3 | 160.4 | 162.3 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 15 | Hyperion Armor of Magic (10384, suffix 990589) | 174.6 |  |  |  | 174.6 | 171.3 | 176.3 | 160.9 | 158.9 | top |  |
| 16 | Exalted Harness of Magic (14975, suffix 990589) | 174.6 |  |  |  | 174.6 | 171.3 | 176.3 | 160.9 | 158.9 | top |  |
| 17 | Scales of the Devourer (282027) | 174.0 |  |  |  | 174.0 | 170.7 | 175.3 | 168.1 | 171.2 | top |  |
| 18 | Dawn Armor (252483) | 143.2 |  |  |  | 143.2 | 173.9 | 142.0 | 150.5 | 158.2 | top |  |
| 19 | Ornate Adamantium Breastplate (15413) | 169.1 |  |  |  | 169.1 | 169.6 | 173.0 | 156.8 | 157.3 | top, guide |  |
| 20 | Blessed Plate Chest (250594) | 149.3 |  |  | 21.6 | 170.9 | 168.9 | 172.8 | 157.6 | 156.2 | top |  |
| 21 | Commander's Armor of Magic (10378, suffix 990558) | 169.5 |  |  |  | 169.5 | 166.3 | 171.1 | 156.2 | 154.3 | top |  |
| 22 | Silithid Queen's Husk (286590) | 166.5 |  |  |  | 166.5 | 163.9 | 169.1 | 150.7 | 149.5 | top |  |
| 23 | Heroic Armor of Magic (14931, suffix 990568) | 165.4 |  |  |  | 165.4 | 162.3 | 167.0 | 152.3 | 150.5 | top |  |
| 24 | Kromcrush's Chestplate (18503) | 162.9 |  |  |  | 162.9 | 163.0 | 166.4 | 152.2 | 152.5 | top |  |
| 25 | Glorious Breastplate of Magic (14966, suffix 990568) | 164.4 |  |  |  | 164.4 | 161.2 | 165.9 | 151.4 | 149.6 | top |  |
| 26 | Enchanted Thorium Breastplate (12618) | 162.1 |  |  |  | 162.1 | 162.1 | 165.6 | 151.2 | 152.0 | guide |  |
| 27 | Vest of Elements (16666) | 143.7 |  |  | 20.4 | 164.1 | 161.8 | 165.3 | 151.2 | 151.9 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 30 | Ogre Forged Hauberk (18530) | 154.8 |  |  |  | 154.8 | 150.4 | 155.2 | 152.0 | 156.8 | top |  |
| 38 | Deathbone Chestplate (14624) | 142.3 |  |  | 5.0 | 147.3 | 147.9 | 150.5 | 142.8 | 145.2 | guide |  |
| 43 | Shadowcraft Tunic (16721) | 109.6 |  |  | 6.9 | 116.5 | 143.6 | 116.5 | 118.0 | 124.1 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 50 | Beaststalker's Tunic (16674) | 131.8 |  |  | 6.9 | 138.7 | 136.9 | 139.2 | 134.5 | 140.5 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 51 | Imperial Plate Chest (12422) | 124.9 |  |  | 12.9 | 137.8 | 137.4 | 140.1 | 123.8 | 122.9 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 96 | Bloodmail Hauberk (14611) | 97.5 |  |  | 13.5 | 111.0 | 112.8 | 111.3 | 102.7 | 105.9 | set partner |  |
| 98 | Defias Enforcer's Chest (287020) | 103.0 |  |  |  | 103.0 | 100.8 | 103.0 | 105.8 | 111.5 | unvalued: set not in the sim |  |
| 121 | The Postmaster's Tunic (13388) | 93.1 |  |  | 11.8 | 104.9 | 102.9 | 105.4 | 98.1 | 99.5 | set partner |  |
| 131 | Stormshroud Armor (15056) | 91.7 |  |  | 7.1 | 98.8 | 96.2 | 98.5 | 100.8 | 101.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 164 | Magister's Robes (16688) | 69.7 |  |  | 19.5 | 89.2 | 87.7 | 89.1 | 82.3 | 84.0 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 168 | Wildheart Vest (16706) | 62.7 |  |  | 24.5 | 87.2 | 86.8 | 87.8 | 79.2 | 80.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 183 | Devout Robe (16690) | 61.9 |  |  | 19.5 | 81.4 | 80.5 | 81.6 | 74.5 | 76.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 188 | Dreadmist Robe (16700) | 56.6 |  |  | 19.5 | 76.1 | 76.2 | 76.9 | 68.4 | 70.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 212 | Dragonscale Breastplate (8367) | 63.0 |  |  |  | 63.0 | 65.1 | 64.4 | 57.2 | 56.9 | unvalued: unmodelled use |  |
| 268 | Twilight Cultist Robe (20407) | 9.3 |  |  |  | 9.3 | 9.4 | 9.5 | 7.8 | 7.6 | unvalued: set not in the sim |  |

## wrist (38 of 1940 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Bracers (226970) | 95.2 |  |  | 19.7 | 114.8 | 113.5 | 115.9 | 106.0 | 106.0 | top, guide |  |
| 2 | Battleborn Armbraces (12936) | 79.6 |  |  |  | 79.6 | 113.3 | 80.3 | 72.3 | 70.1 | top |  |
| 3 | Soulforge Wristguards (226985) | 91.9 |  |  | 19.7 | 111.6 | 111.1 | 113.1 | 104.1 | 104.9 | top, current |  |
| 4 | Spike Crested Bracers (280061) | 73.7 |  |  |  | 73.7 | 106.2 | 75.0 | 64.7 | 63.6 | top, guide |  |
| 5 | Gargantuan Wristguards (280010) | 76.0 |  |  |  | 76.0 | 104.9 | 77.3 | 66.8 | 65.8 | top, guide |  |
| 6 | Berserker Bracers (19578) | 101.0 |  |  |  | 101.0 | 99.7 | 102.0 | 95.6 | 97.2 | top |  |
| 7 | Vigorsteel Vambraces (13951) | 85.3 |  |  |  | 85.3 | 95.9 | 86.6 | 78.6 | 80.1 | top, guide |  |
| 8 | Slashclaw Bracers (13211) | 59.0 |  |  |  | 59.0 | 94.8 | 59.5 | 55.0 | 55.7 | top |  |
| 9 | Lightforge Bracers (16722) | 72.9 |  |  | 19.5 | 92.5 | 91.8 | 93.2 | 86.6 | 88.0 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 10 | Time-Forgotten Bindings (287041) | 56.3 |  |  |  | 56.3 | 92.7 | 57.4 | 49.0 | 48.1 | top |  |
| 11 | Soulforge Bindings (226977) | 71.0 |  |  | 19.7 | 90.7 | 90.2 | 91.6 | 82.1 | 82.3 | top |  |
| 12 | Vambraces of the Sadist (13400) | 90.2 |  |  |  | 90.2 | 87.4 | 91.2 | 84.1 | 83.2 | top |  |
| 13 | Blackmist Armguards (12966) | 53.2 |  |  |  | 53.2 | 89.2 | 54.2 | 47.5 | 46.8 | top, guide |  |
| 14 | Blessed Plate Bracers (250590) | 66.1 |  |  | 21.6 | 87.7 | 86.9 | 88.6 | 81.9 | 81.4 | top, guide |  |
| 15 | Dryad's Wrist Bindings (19595) | 87.4 |  |  |  | 87.4 | 84.9 | 87.8 | 83.5 | 83.9 | top |  |
| 16 | Berserker Bracers (19580) | 86.7 |  |  |  | 86.7 | 85.5 | 87.5 | 82.3 | 83.7 | top |  |
| 17 | Justicar's Wristguards (250585) | 86.5 |  |  |  | 86.5 | 85.0 | 87.5 | 80.1 | 79.7 | top |  |
| 18 | Forest Stalker's Bracers (19587) | 78.8 |  |  |  | 78.8 | 76.8 | 78.6 | 82.4 | 87.4 | top |  |
| 19 | Bracers of Valor (16735) | 77.6 |  |  | 8.3 | 85.8 | 85.5 | 87.2 | 80.8 | 81.8 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Warder's Wristguards (250583) | 84.8 |  |  |  | 84.8 | 84.3 | 86.5 | 83.9 | 84.9 | top, guide |  |
| 21 | Hyperion Vambraces of Magic (10391, suffix 990410) | 83.2 |  |  |  | 83.2 | 81.4 | 83.9 | 77.4 | 76.6 | top |  |
| 22 | Bindings of Elements (16671) | 51.7 |  |  | 20.4 | 72.1 | 82.4 | 72.6 | 66.2 | 66.3 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 23 | Blackmaw Bindings (287030) | 76.6 |  |  |  | 76.6 | 74.6 | 76.4 | 77.9 | 81.1 | top |  |
| 24 | Scarlet Forgemaster's Bindings (284091) | 79.2 |  |  |  | 79.2 | 78.6 | 80.0 | 75.3 | 77.9 | top |  |
| 25 | Fel Hardened Bracers (18754) | 78.4 |  |  |  | 78.4 | 78.1 | 79.9 | 73.1 | 73.2 | top |  |
| 26 | Black Steel Bindings (22205) | 78.1 |  |  |  | 78.1 | 77.2 | 78.9 | 73.7 | 75.2 | top, guide |  |
| 27 | Dryad's Wrist Bindings (19596) | 78.3 |  |  |  | 78.3 | 76.1 | 78.7 | 75.0 | 75.3 | top |  |
| 30 | Emberplate Armguards of the Monkey (11767, suffix 611) | 76.5 |  |  |  | 76.5 | 77.1 | 77.3 | 74.6 | 77.0 | top |  |
| 31 | Forest Stalker's Bracers (19589) | 68.9 |  |  |  | 68.9 | 67.2 | 68.7 | 72.1 | 76.6 | top |  |
| 34 | Beaststalker's Bindings (16681) | 64.1 |  |  | 6.9 | 71.1 | 70.0 | 71.2 | 71.9 | 75.8 | top, unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 39 | Gordok Bracers of Power (18533) | 69.9 |  |  |  | 69.9 | 69.3 | 71.0 | 63.2 | 62.7 | guide |  |
| 44 | Imperial Plate Bracers (12425) | 54.2 |  |  | 12.9 | 67.1 | 66.9 | 68.1 | 61.4 | 61.1 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 49 | Shadowcraft Bracers (16710) | 52.9 |  |  | 6.9 | 59.8 | 58.7 | 59.7 | 62.4 | 66.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 63 | Iron-Wrought Cuffs (287023) | 60.0 |  |  |  | 60.0 | 60.3 | 61.5 | 59.5 | 60.5 | guide |  |
| 67 | Dreadmist Bracers (16703) | 40.8 |  |  | 19.5 | 60.3 | 59.7 | 60.6 | 56.5 | 57.5 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 106 | Wildheart Bracers (16714) | 27.0 |  |  | 24.5 | 51.6 | 50.9 | 51.4 | 48.4 | 49.1 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 111 | Devout Bracers (16697) | 31.4 |  |  | 19.5 | 50.9 | 50.4 | 51.1 | 48.0 | 48.6 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Magister's Bindings (16683) | 20.3 |  |  | 19.5 | 39.8 | 39.8 | 39.9 | 36.5 | 37.6 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## hands (42 of 2298 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Storm Gauntlets (12632) | 105.3 | 114.4 |  |  | 219.7 | 254.1 | 220.8 | 211.3 | 209.9 | top, current |  |
| 2 | Force Imbued Gauntlets (18383) | 97.3 | 107.7 |  |  | 205.0 | 205.6 | 207.5 | 198.3 | 198.9 | top, guide |  |
| 3 | Fiery Plate Gauntlets (12631) | 50.9 | 117.1 |  |  | 168.0 | 169.4 | 169.0 | 161.8 | 161.0 | top |  |
| 4 | Soulforge Gauntlets (226975) | 139.7 |  |  | 19.7 | 159.3 | 155.4 | 160.5 | 149.1 | 148.4 | top, guide |  |
| 5 | Soulforge Handguards (226990) | 131.4 |  |  | 19.7 | 151.1 | 151.8 | 153.2 | 146.0 | 150.6 | top, guide |  |
| 6 | Voone's Vice Grips (13963) | 92.7 |  |  |  | 92.7 | 146.5 | 93.8 | 85.7 | 86.7 | top |  |
| 7 | Raider Gauntlets (272095) | 141.8 |  |  |  | 141.8 | 139.9 | 143.2 | 134.1 | 136.3 | top |  |
| 8 | Heartflame Gauntlets (280028) | 134.5 |  |  |  | 134.5 | 130.3 | 135.1 | 124.6 | 123.7 | top |  |
| 9 | Heavy Thorium Gauntlets (279264) | 132.0 |  |  |  | 132.0 | 131.5 | 134.7 | 129.3 | 130.5 | top, guide |  |
| 10 | Justicar's Gloves (250555) | 132.5 |  |  |  | 132.5 | 130.2 | 134.0 | 122.8 | 122.0 | top |  |
| 11 | Stronghold Gauntlets (12639) | 130.5 |  |  |  | 130.5 | 130.5 | 132.8 | 123.6 | 127.4 | top, guide |  |
| 12 | Warder's Gloves (250553) | 127.7 |  |  |  | 127.7 | 126.9 | 130.2 | 125.3 | 126.6 | top, guide |  |
| 13 | Reiver Claws (13162) | 123.9 |  |  |  | 123.9 | 121.0 | 125.6 | 114.2 | 113.3 | top |  |
| 14 | Raider Gloves (272099) | 113.2 |  |  |  | 113.2 | 110.7 | 113.1 | 117.7 | 125.0 | top |  |
| 15 | Octofinger Gauntlets (280086) | 93.0 |  |  |  | 93.0 | 124.9 | 94.1 | 85.2 | 86.4 | top |  |
| 16 | Raider Handguards (272101) | 123.4 |  |  |  | 123.4 | 121.9 | 124.7 | 111.0 | 111.8 | top |  |
| 17 | Raider Gauntlets (272096) | 120.6 |  |  |  | 120.6 | 119.0 | 121.7 | 114.4 | 116.4 | top |  |
| 18 | Gauntlets of Elements (16672) | 65.1 |  |  | 20.4 | 85.5 | 117.5 | 86.0 | 77.1 | 76.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 19 | Blessed Plate Gauntlet (250588) | 94.2 |  |  | 21.6 | 115.7 | 114.9 | 117.2 | 106.9 | 106.5 | top |  |
| 20 | Mourning Handguards (279257) | 112.4 |  |  |  | 112.4 | 110.9 | 112.7 | 109.9 | 116.3 | top |  |
| 21 | Compound Gloves (287018) | 79.5 |  |  |  | 79.5 | 114.5 | 80.5 | 73.6 | 73.0 | top |  |
| 22 | Clutchmother's Guards (286618) | 78.0 |  |  |  | 78.0 | 114.5 | 79.5 | 67.0 | 65.7 | top |  |
| 23 | Gordok's Gauntlets (18367) | 113.3 |  |  |  | 113.3 | 109.5 | 114.1 | 106.3 | 106.2 | top |  |
| 24 | Soulforge Fists (226982) | 93.0 |  |  | 19.7 | 112.6 | 112.0 | 113.8 | 101.5 | 101.6 | top |  |
| 25 | Boneclenched Gauntlets (14525) | 111.4 |  |  |  | 111.4 | 111.0 | 113.6 | 106.0 | 106.7 | top |  |
| 26 | Gordok's Handguards (18366) | 112.2 |  |  |  | 112.2 | 109.3 | 113.6 | 103.4 | 102.3 | top |  |
| 27 | Hyperion Gauntlets of Magic (10386, suffix 990454) | 112.3 |  |  |  | 112.3 | 110.0 | 113.3 | 104.0 | 102.8 | top |  |
| 30 | Gauntlets of Valor (16737) | 101.4 |  |  | 8.3 | 109.6 | 108.9 | 111.2 | 104.3 | 105.1 | unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 31 | Bloodmail Gauntlets (14615) | 95.4 |  |  | 13.5 | 108.8 | 105.7 | 109.6 | 102.3 | 102.2 | set partner |  |
| 32 | Sentinel's Gloves (250552) | 106.7 |  |  |  | 106.7 | 106.7 | 109.1 | 104.8 | 106.3 | top, guide |  |
| 34 | Stonegrip Gauntlets (13072) | 104.7 |  |  |  | 104.7 | 104.7 | 107.1 | 101.8 | 102.9 | guide |  |
| 40 | Lightforge Gauntlets (16724) | 83.1 |  |  | 19.5 | 102.6 | 102.2 | 103.9 | 92.9 | 92.6 | unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 43 | Deathbone Gauntlets (14622) | 96.4 |  |  | 5.0 | 101.4 | 101.8 | 103.5 | 97.1 | 98.9 | guide |  |
| 47 | Dreadmist Wraps (16705) | 45.8 |  |  | 19.5 | 65.3 | 101.5 | 65.9 | 59.0 | 59.0 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 55 | Stormshroud Gloves (21278) | 58.0 |  |  | 7.1 | 65.1 | 98.7 | 65.4 | 61.4 | 59.7 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 63 | Imperial Plate Gauntlets (250589) | 79.6 |  |  | 12.9 | 92.5 | 92.2 | 93.9 | 83.9 | 83.4 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 84 | Beaststalker's Gloves (16676) | 76.6 |  |  | 6.9 | 83.6 | 82.6 | 83.7 | 81.2 | 85.3 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 88 | Shadowcraft Gloves (16712) | 72.2 |  |  | 6.9 | 79.1 | 77.7 | 79.3 | 80.3 | 84.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 98 | Savage Gladiator Grips (11730) | 80.1 |  |  |  | 80.1 | 79.2 | 80.6 | 75.4 | 78.5 | unvalued: set not in the sim |  |
| 144 | Magister's Gloves (16684) | 45.5 |  |  | 19.5 | 65.0 | 64.2 | 65.2 | 60.8 | 61.8 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Devout Gloves (16692) | 38.7 |  |  | 19.5 | 58.3 | 57.7 | 58.5 | 54.6 | 55.4 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 173 | Wildheart Gloves (16717) | 26.5 |  |  | 24.5 | 51.0 | 50.6 | 51.0 | 47.7 | 48.0 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## waist (40 of 2137 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Soulforge Belt (226971) | 118.3 |  |  | 19.7 | 138.0 | 173.0 | 139.3 | 124.9 | 124.0 | top, guide |  |
| 2 | Redeemer's Waistcord (272405) | 149.3 |  |  |  | 149.3 | 146.1 | 151.5 | 138.1 | 137.5 | top |  |
| 3 | Vindicator's Belt (272404) | 145.6 |  |  |  | 145.6 | 142.9 | 147.2 | 135.7 | 134.8 | top, guide |  |
| 4 | Soulforge Waistguard (226986) | 124.7 |  |  | 19.7 | 144.4 | 143.3 | 146.1 | 134.1 | 135.0 | top, current |  |
| 5 | Brigam Girdle (13142) | 109.7 |  |  |  | 109.7 | 145.5 | 111.6 | 97.4 | 96.1 | top, guide |  |
| 6 | Lightforge Belt (16723) | 101.5 |  |  | 19.5 | 121.0 | 137.9 | 122.0 | 109.7 | 109.5 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 7 | Defiler's Plate Girdle (20204) | 118.2 |  |  | 12.1 | 130.3 | 127.1 | 131.7 | 122.1 | 121.0 | top |  |
| 8 | Warder's Waistguard (250573) | 129.2 |  |  |  | 129.2 | 127.9 | 131.5 | 127.0 | 128.2 | top, guide |  |
| 9 | Soulforge Cord (226978) | 106.1 |  |  | 19.7 | 125.8 | 124.0 | 126.9 | 114.8 | 114.8 | top |  |
| 10 | Rainbow Girdle (13384) | 125.1 |  |  |  | 125.1 | 123.0 | 126.2 | 119.0 | 120.5 | top |  |
| 11 | Justicar's Waistguard (250575) | 124.3 |  |  |  | 124.3 | 122.3 | 125.9 | 115.2 | 114.6 | top, guide |  |
| 12 | Belt of the Archmage (18405) | 120.9 |  |  |  | 120.9 | 115.9 | 121.2 | 116.3 | 116.8 | top |  |
| 13 | Belt of Valor (16736) | 107.9 |  |  | 8.3 | 116.1 | 115.2 | 117.7 | 114.2 | 116.5 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 14 | Handcrafted Mastersmith Girdle (13502) | 115.3 |  |  |  | 115.3 | 114.6 | 116.8 | 107.0 | 108.8 | top |  |
| 15 | Blessed Plate Belt (250592) | 93.4 |  |  | 21.6 | 115.0 | 113.5 | 116.1 | 107.6 | 106.8 | top |  |
| 16 | Marksman's Girdle (22232) | 80.0 |  |  |  | 80.0 | 114.5 | 79.5 | 80.5 | 84.6 | top |  |
| 17 | Omokk's Girth Restrainer (13959) | 110.6 |  |  |  | 110.6 | 107.5 | 111.9 | 102.8 | 101.7 | top |  |
| 18 | Defiler's Lamellar Girdle (20177) | 110.1 |  |  |  | 110.1 | 106.9 | 111.0 | 101.4 | 100.7 | top |  |
| 19 | Defiler's Cloth Girdle (20163) | 105.9 |  |  | 4.3 | 110.2 | 106.2 | 110.9 | 105.7 | 105.3 | top |  |
| 20 | Barrage Girdle (18721) | 109.5 |  |  |  | 109.5 | 107.0 | 110.3 | 102.3 | 102.4 | top |  |
| 21 | Ban'thok Sash (11662) | 74.4 |  |  |  | 74.4 | 109.2 | 74.9 | 68.2 | 68.0 | top |  |
| 22 | Hyperion Girdle of Magic (10387, suffix 990454) | 107.2 |  |  |  | 107.2 | 104.9 | 108.1 | 99.7 | 98.6 | top |  |
| 24 | Defiler's Chain Girdle (20150) | 94.3 |  |  | 12.1 | 106.4 | 103.2 | 107.4 | 101.3 | 100.7 | top |  |
| 26 | Warpwood Binding (18393) | 102.4 |  |  |  | 102.4 | 98.8 | 102.6 | 101.3 | 104.4 | top |  |
| 28 | Officer's Waistguard (250571) | 102.7 |  |  |  | 102.7 | 101.5 | 103.8 | 97.7 | 99.9 | guide |  |
| 29 | Sentinel's Waistguard (250572) | 101.6 |  |  |  | 101.6 | 101.3 | 103.7 | 100.1 | 101.3 | top, guide |  |
| 31 | Bloodmail Belt (14614) | 87.6 |  |  | 13.5 | 101.1 | 99.6 | 101.3 | 98.4 | 102.0 | top |  |
| 36 | Deathbone Girdle (14620) | 91.6 |  |  | 5.0 | 96.7 | 97.0 | 98.6 | 92.3 | 94.1 | guide |  |
| 45 | Defiler's Leather Girdle (20190) | 81.9 |  |  | 12.1 | 94.0 | 90.9 | 94.8 | 90.6 | 90.0 | set partner |  |
| 48 | Goregasher Support (275623) | 92.1 |  |  |  | 92.1 | 91.9 | 93.8 | 82.7 | 82.4 | guide |  |
| 50 | Defiler's Mail Girdle (20195) | 80.8 |  |  | 12.1 | 92.9 | 90.3 | 93.5 | 85.9 | 86.3 | set partner |  |
| 51 | Clutchlord's Support (275626) | 91.0 |  |  |  | 91.0 | 91.1 | 92.9 | 80.8 | 80.8 | guide |  |
| 67 | Imperial Plate Belt (12424) | 71.1 |  |  | 12.9 | 84.0 | 83.7 | 85.3 | 76.6 | 76.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 76 | Shadowcraft Belt (16713) | 70.8 |  |  | 6.9 | 77.7 | 76.3 | 77.8 | 79.0 | 82.9 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 101 | Dreadmist Belt (16702) | 55.3 |  |  | 19.5 | 74.8 | 73.8 | 75.2 | 70.3 | 71.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 103 | Beaststalker's Belt (16680) | 67.6 |  |  | 6.9 | 74.5 | 73.4 | 74.6 | 72.1 | 75.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 109 | Cord of Elements (16673) | 51.8 |  |  | 20.4 | 72.1 | 71.8 | 72.5 | 65.2 | 66.1 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 120 | Wildheart Belt (16716) | 44.2 |  |  | 24.5 | 68.8 | 68.3 | 69.0 | 63.3 | 64.5 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 141 | Magister's Belt (16685) | 43.2 |  |  | 19.5 | 62.7 | 61.8 | 62.6 | 58.1 | 59.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 158 | Devout Belt (16696) | 29.5 |  |  | 19.5 | 49.0 | 48.4 | 48.7 | 45.0 | 46.2 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## legs (41 of 2597 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Outrider's Plate Legguards (22651) | 211.1 |  |  |  | 211.1 | 243.7 | 214.1 | 192.5 | 190.4 | top |  |
| 2 | Titanic Leggings (22385) | 167.7 |  |  |  | 167.7 | 236.3 | 169.2 | 152.2 | 148.1 | top |  |
| 3 | Soulforge Legguards (226988) | 204.7 |  |  | 19.7 | 224.3 | 222.8 | 227.3 | 213.6 | 215.4 | top, current |  |
| 4 | Outrider's Chain Leggings (22673) | 189.6 |  |  |  | 189.6 | 220.7 | 189.8 | 190.4 | 197.7 | top |  |
| 5 | Pristine Scorpid Leggings (252606) | 208.9 |  |  |  | 208.9 | 201.4 | 210.0 | 201.4 | 199.5 | top |  |
| 6 | Handcrafted Mastersmith Leggings (13498) | 198.5 |  |  |  | 198.5 | 177.0 | 200.6 | 177.7 | 176.7 | top |  |
| 7 | Azerothium Legplates (279265) | 198.0 |  |  |  | 198.0 | 195.9 | 200.2 | 187.0 | 191.1 | top, guide |  |
| 8 | Legplates of Vigilance (22328) | 152.6 |  |  |  | 152.6 | 189.4 | 156.2 | 146.1 | 146.9 | top, guide |  |
| 9 | Soulforge Legplates (226972) | 163.9 |  |  | 19.7 | 183.6 | 181.8 | 185.4 | 166.3 | 166.4 | top |  |
| 10 | Enriched Thorium Leggings (250596) | 178.1 |  |  |  | 178.1 | 177.2 | 181.5 | 168.3 | 169.1 | top, guide |  |
| 11 | Magically Fortified Legguards (284261) | 178.2 |  |  |  | 178.2 | 177.0 | 181.4 | 166.3 | 166.8 | top, guide |  |
| 12 | Legplates of Valor (16732) | 170.1 |  |  | 8.3 | 178.4 | 176.6 | 180.0 | 170.2 | 172.3 | top, guide: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 13 | Outrider's Leather Pants (22740) | 169.9 |  |  |  | 169.9 | 165.4 | 170.7 | 171.2 | 178.6 | top |  |
| 14 | Legplates of Reinforced Crystal (280024) | 167.8 |  |  |  | 167.8 | 164.7 | 170.3 | 153.5 | 152.4 | top |  |
| 15 | Blessed Plate Leggings (250591) | 145.5 |  |  | 21.6 | 167.0 | 165.7 | 169.3 | 153.5 | 152.9 | top |  |
| 16 | Ironfeather Leggings (252486) | 168.2 |  |  |  | 168.2 | 161.2 | 168.3 | 162.0 | 161.8 | top |  |
| 17 | Eldritch Reinforced Legplates (18380) | 160.9 |  |  |  | 160.9 | 157.9 | 163.1 | 146.1 | 145.5 | top |  |
| 18 | Hyperion Legplates of Magic (10389, suffix 990558) | 161.4 |  |  |  | 161.4 | 158.1 | 162.8 | 149.4 | 147.7 | top |  |
| 19 | Lightforge Legplates (16728) | 141.5 |  |  | 19.5 | 161.1 | 159.3 | 162.2 | 148.7 | 151.1 | top, unvalued: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 20 | Exalted Legplates of Magic (14980, suffix 990558) | 160.4 |  |  |  | 160.4 | 157.1 | 161.8 | 148.6 | 146.9 | top |  |
| 21 | Outrider's Lizardhide Pants (22741) | 159.3 |  |  |  | 159.3 | 156.4 | 160.2 | 151.3 | 155.3 | top |  |
| 22 | Legguards of the Chromatic Defier (12903) | 150.3 |  |  |  | 150.3 | 148.3 | 150.4 | 151.5 | 159.7 | top |  |
| 25 | Soulforge Leggings (226980) | 134.9 |  |  | 19.7 | 154.5 | 153.8 | 156.3 | 137.8 | 137.8 | set partner |  |
| 27 | Enchanted Thorium Leggings (12619) | 150.7 |  |  |  | 150.7 | 150.3 | 153.7 | 141.7 | 142.3 | guide |  |
| 31 | Legplates of the Eternal Guardian (11927) | 131.8 |  |  |  | 131.8 | 136.6 | 133.4 | 145.2 | 150.2 | top, guide |  |
| 38 | Wraithplate Leggings (18690) | 139.0 |  |  |  | 139.0 | 142.6 | 142.5 | 126.2 | 130.7 | guide |  |
| 39 | Deathbone Legguards (14623) | 133.5 |  |  | 5.0 | 138.6 | 139.0 | 141.4 | 131.9 | 134.2 | guide |  |
| 41 | Warmaster Legguards (12935) | 134.9 |  |  |  | 134.9 | 141.0 | 136.0 | 130.5 | 136.1 | guide |  |
| 46 | Imperial Plate Leggings (12429) | 119.2 |  |  | 12.9 | 132.1 | 131.7 | 134.3 | 119.2 | 118.6 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 51 | Bloodmail Legguards (14612) | 116.1 |  |  | 13.5 | 129.6 | 128.0 | 130.2 | 123.2 | 127.0 | set partner |  |
| 55 | Beaststalker's Pants (16678) | 112.8 |  |  | 6.9 | 119.7 | 117.6 | 119.3 | 120.1 | 127.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 56 | Savage Gladiator Leggings (11728) | 124.8 |  |  |  | 124.8 | 123.1 | 125.7 | 122.1 | 126.7 | unvalued: set not in the sim |  |
| 65 | Kilt of Elements (16668) | 97.8 |  |  | 20.4 | 118.2 | 116.9 | 119.0 | 108.3 | 108.7 | unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 67 | Magister's Leggings (16687) | 67.5 |  |  | 19.5 | 87.0 | 118.8 | 87.4 | 79.6 | 79.9 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 75 | Defias Enforcer's Legguards (276746) | 77.9 |  |  |  | 77.9 | 114.4 | 77.6 | 82.2 | 86.2 | unvalued: set not in the sim |  |
| 77 | Shadowcraft Pants (16709) | 96.5 |  |  | 6.9 | 103.4 | 101.7 | 103.4 | 106.7 | 113.4 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 81 | Wildheart Kilt (16719) | 87.2 |  |  | 24.5 | 111.7 | 110.3 | 112.5 | 104.7 | 105.6 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 115 | Stormshroud Pants (15057) | 88.7 |  |  | 7.1 | 95.8 | 93.2 | 95.4 | 98.3 | 99.3 | unvalued: Stormshroud Armor: 3 piece bonus not modelled |  |
| 123 | Dreadmist Leggings (16699) | 76.7 |  |  | 19.5 | 96.2 | 94.9 | 96.9 | 90.2 | 91.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 145 | The Postmaster's Trousers (13389) | 75.1 |  |  | 11.8 | 86.9 | 85.4 | 87.3 | 80.7 | 82.1 | set partner |  |
| 163 | Devout Skirt (16694) | 59.3 |  |  | 19.5 | 78.9 | 78.0 | 79.3 | 73.4 | 74.5 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |

## feet (42 of 2169 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Depleted Thorium Sabatons (279263) | 181.8 |  |  |  | 181.8 | 179.2 | 184.3 | 167.6 | 166.8 | top, current |  |
| 2 | Soulforge Sabatons (226991) | 139.2 |  |  | 19.7 | 158.8 | 158.3 | 161.2 | 145.7 | 146.7 | top, guide |  |
| 3 | Soulforge Warboots (226974) | 138.9 |  |  | 19.7 | 158.6 | 156.3 | 159.9 | 144.3 | 144.4 | top, guide |  |
| 4 | Furbolg Berserker's Boots (287033) | 150.4 |  |  |  | 150.4 | 129.2 | 151.6 | 134.1 | 133.0 | top |  |
| 5 | Bloodmail Boots (14616) | 91.6 |  |  | 13.5 | 105.1 | 140.3 | 105.6 | 98.0 | 99.5 | top |  |
| 6 | Defiler's Plate Greaves (20208) | 120.4 |  |  | 12.1 | 132.5 | 131.2 | 133.7 | 125.7 | 128.1 | top |  |
| 7 | Warder's Sabatons (250563) | 128.8 |  |  |  | 128.8 | 127.6 | 131.0 | 125.0 | 125.8 | top, guide |  |
| 8 | Greaves of Withering Despair (22240) | 92.7 |  |  |  | 92.7 | 127.7 | 93.6 | 83.0 | 82.3 | top |  |
| 9 | Justicar's Sabatons (250565) | 124.4 |  |  |  | 124.4 | 122.7 | 126.1 | 114.5 | 113.8 | top |  |
| 10 | Boots of Valor (16734) | 115.6 |  |  | 8.3 | 123.8 | 123.4 | 125.8 | 115.3 | 116.6 | top, unvalued: Battlegear of Valor: 4 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 11 | Ribsteel Footguards (13259) | 123.1 |  |  |  | 123.1 | 122.2 | 124.7 | 114.8 | 117.0 | top |  |
| 12 | Exalted Sabatons of Magic (14978, suffix 990447) | 123.3 |  |  |  | 123.3 | 120.8 | 124.4 | 114.0 | 112.7 | top |  |
| 13 | Soulforge Treads (226983) | 102.1 |  |  | 19.7 | 121.7 | 121.0 | 122.9 | 108.2 | 108.4 | top |  |
| 14 | Death Knight Sabatons (18692) | 121.5 |  |  |  | 121.5 | 119.9 | 122.8 | 109.6 | 109.5 | top |  |
| 15 | Lightforge Boots (16725) | 100.3 |  |  | 19.5 | 119.8 | 119.7 | 121.8 | 108.5 | 108.1 | top, guide: Lightforge Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 8 piece bonus not modelled |  |
| 16 | Master Cannoneer Boots (13381) | 117.9 |  |  |  | 117.9 | 119.8 | 119.5 | 113.9 | 115.7 | top, guide |  |
| 17 | Windreaver Greaves (13967) | 84.0 |  |  |  | 84.0 | 118.8 | 83.6 | 83.2 | 87.1 | top |  |
| 18 | Hyperion Greaves of Magic (10385, suffix 990454) | 116.7 |  |  |  | 116.7 | 114.4 | 117.7 | 107.6 | 106.3 | top |  |
| 19 | Commander's Boots of Magic (10376, suffix 990454) | 115.2 |  |  |  | 115.2 | 113.0 | 116.3 | 106.4 | 105.1 | top |  |
| 20 | Sapphiron's Scale Boots (13070) | 113.9 |  |  |  | 113.9 | 112.8 | 115.2 | 106.5 | 108.2 | top, guide |  |
| 21 | Defiler's Lamellar Greaves (20181) | 114.4 |  |  |  | 114.4 | 113.0 | 115.1 | 107.3 | 110.0 | top |  |
| 22 | Drudge Boots (21532) | 109.0 |  |  |  | 109.0 | 107.8 | 109.7 | 108.7 | 113.4 | top |  |
| 23 | Blessed Plate Boots (250587) | 89.2 |  |  | 21.6 | 110.8 | 109.7 | 112.0 | 102.6 | 101.9 | top |  |
| 24 | Heroic Greaves of Magic (14932, suffix 990392) | 110.7 |  |  |  | 110.7 | 108.5 | 111.7 | 102.2 | 101.0 | top |  |
| 25 | Entrenching Boots (22270) | 109.8 |  |  |  | 109.8 | 108.8 | 111.3 | 101.1 | 101.4 | guide |  |
| 27 | Boots of Elements (16670) | 88.7 |  |  | 20.4 | 109.1 | 107.1 | 109.3 | 106.8 | 108.4 | top, unvalued: The Elements: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 29 | Defiler's Chain Greaves (20154) | 94.4 |  |  | 12.1 | 106.5 | 105.5 | 107.0 | 103.0 | 107.4 | top |  |
| 30 | Defiler's Mail Greaves (20199) | 94.4 |  |  | 12.1 | 106.5 | 105.5 | 107.0 | 103.0 | 107.4 | top |  |
| 37 | Beaststalker's Boots (16675) | 90.2 |  |  | 6.9 | 97.1 | 95.6 | 97.1 | 97.6 | 103.0 | unvalued: Beaststalker Armor: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 38 | Deathbone Sabatons (14621) | 96.1 |  |  | 5.0 | 101.1 | 101.4 | 103.0 | 96.1 | 97.9 | guide |  |
| 46 | Imperial Plate Boots (12426) | 86.6 |  |  | 12.9 | 99.5 | 99.1 | 101.0 | 89.9 | 89.3 | unvalued: Imperial Plate: 4 piece bonus not modelled |  |
| 48 | Defiler's Leather Boots (20186) | 85.0 |  |  | 12.1 | 97.1 | 96.2 | 97.9 | 95.2 | 98.5 | set partner |  |
| 49 | Savage Gladiator Greaves (11731) | 95.6 |  |  |  | 95.6 | 94.2 | 96.2 | 94.0 | 97.8 | unvalued: set not in the sim |  |
| 60 | Shadowcraft Boots (16711) | 78.1 |  |  | 6.9 | 85.0 | 94.3 | 84.8 | 87.7 | 93.0 | unvalued: Shadowcraft Armor: 4 piece bonus not modelled, 5 piece bonus not modelled, 6 piece bonus not modelled, 8 piece bonus not modelled |  |
| 65 | Defiler's Cloth Boots (20159) | 86.7 |  |  | 4.3 | 91.0 | 89.9 | 92.2 | 84.0 | 84.7 | set partner |  |
| 75 | Dreadmist Sandals (16704) | 68.1 |  |  | 19.5 | 87.6 | 86.6 | 88.5 | 82.6 | 83.4 | unvalued: Dreadmist Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 112 | The Postmaster's Treads (13391) | 64.2 |  |  | 11.8 | 76.0 | 75.0 | 76.5 | 70.5 | 71.8 | set partner |  |
| 130 | Wildheart Boots (16715) | 47.1 |  |  | 24.5 | 71.6 | 71.3 | 72.2 | 66.5 | 67.2 | unvalued: Wildheart Raiment: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 142 | Magister's Boots (16682) | 50.2 |  |  | 19.5 | 69.7 | 68.7 | 69.8 | 65.4 | 66.4 | unvalued: Magister's Regalia: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 171 | Defias Enforcer's Prowlers (287021) | 57.9 |  |  |  | 57.9 | 57.5 | 59.0 | 53.3 | 53.7 | unvalued: set not in the sim |  |
| 172 | Devout Sandals (16691) | 38.5 |  |  | 19.5 | 58.0 | 57.6 | 58.3 | 54.1 | 54.9 | unvalued: Vestments of the Devout: 4 piece bonus not modelled, 8 piece bonus not modelled |  |
| 185 | Stormcloth Boots (10039) | 48.4 |  |  |  | 48.4 | 47.6 | 49.1 | 45.6 | 45.8 | unvalued: set not in the sim |  |

## finger (36 of 962 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Don Julio's Band (19325) | 71.3 |  |  |  | 71.3 | 104.6 | 71.9 | 68.3 | 67.2 | top, current |  |
| 2 | Rune Band of Wizardry (22339) | 64.2 |  |  |  | 64.2 | 98.9 | 64.7 | 60.4 | 59.5 | top, guide |  |
| 3 | Cutthroat's Signet (272408) | 56.5 |  |  |  | 56.5 | 91.6 | 56.3 | 57.8 | 60.8 | top, current |  |
| 4 | Don Mauricio's Band of Domination (22433) | 84.3 |  |  |  | 84.3 | 80.5 | 84.9 | 83.0 | 82.8 | top, guide |  |
| 5 | Channeler's Ring (272406) | 41.8 |  |  |  | 41.8 | 76.9 | 41.6 | 37.7 | 37.5 | top |  |
| 6 | Venomvessel Ring (280015) | 34.9 |  |  |  | 34.9 | 74.7 | 35.5 | 30.8 | 30.1 | top, guide |  |
| 7 | Blackstone Ring (17713) | 34.0 |  |  |  | 34.0 | 69.8 | 34.4 | 31.0 | 30.2 | top, guide |  |
| 8 | Tarnished Elven Ring (18500) | 32.7 |  |  |  | 32.7 | 68.1 | 32.4 | 34.0 | 35.6 | top |  |
| 9 | Myrmidon's Signet (2246) | 61.3 |  |  |  | 61.3 | 60.3 | 61.9 | 61.1 | 63.5 | top |  |
| 10 | The Postmaster's Seal (13392) | 50.6 |  |  | 11.8 | 62.4 | 61.0 | 62.7 | 60.6 | 60.9 | top |  |
| 11 | Legionnaire's Band (19510) | 53.3 |  |  |  | 53.3 | 51.8 | 53.2 | 55.9 | 59.0 | top |  |
| 12 | Advisor's Ring (19518) | 57.4 |  |  |  | 57.4 | 55.4 | 57.6 | 54.6 | 55.0 | top |  |
| 13 | Blood of the Martyr (17045) | 56.9 |  |  |  | 56.9 | 55.5 | 57.2 | 53.7 | 54.6 | top, guide |  |
| 14 | Deep Rooted Ring (19109) | 56.9 |  |  |  | 56.9 | 55.5 | 57.2 | 53.7 | 54.6 | top |  |
| 15 | Painweaver Band (13098) | 56.1 |  |  |  | 56.1 | 53.2 | 56.5 | 55.3 | 55.2 | top |  |
| 16 | Innervating Band (18701) | 48.2 |  |  |  | 48.2 | 47.0 | 48.0 | 51.9 | 56.1 | top |  |
| 17 | Eye of Orgrimmar (12545) | 56.1 |  |  |  | 56.1 | 54.1 | 56.1 | 54.4 | 54.7 | top |  |
| 18 | Maiden's Circle (13001) | 54.5 |  |  |  | 54.5 | 52.5 | 54.4 | 53.0 | 53.2 | top |  |
| 19 | Drakeclaw Band of the Monkey (10795, suffix 609) | 45.4 |  |  |  | 45.4 | 44.7 | 45.7 | 50.2 | 53.8 | top, guide |  |
| 20 | Magma Forged Band (22255) | 47.0 |  |  |  | 47.0 | 45.8 | 46.9 | 50.1 | 53.5 | top |  |
| 21 | Ring of Awareness (272409) | 46.3 |  |  |  | 46.3 | 46.0 | 47.5 | 51.3 | 53.0 | top, guide |  |
| 22 | Ring of Demonic Guile (18314) | 15.1 |  |  |  | 15.1 | 50.7 | 14.6 | 10.8 | 10.7 | top |  |
| 23 | Opal Ring of the Defender (11980, suffix 990423) | 48.4 |  |  |  | 48.4 | 47.8 | 49.4 | 49.2 | 50.2 | top |  |
| 23 | Opal Ring of the Knight (11980, suffix 990418) | 49.9 |  |  |  | 49.9 | 48.9 | 50.6 | 47.8 | 48.2 | top |  |
| 24 | Prismatic Band of the Defender (12017, suffix 990423) | 48.4 |  |  |  | 48.4 | 47.8 | 49.4 | 49.2 | 50.2 | top |  |
| 24 | Prismatic Band of the Knight (12017, suffix 990418) | 49.9 |  |  |  | 49.9 | 48.9 | 50.6 | 47.8 | 48.2 | top |  |
| 25 | Band of Flesh (13373) | 49.3 |  |  |  | 49.3 | 48.9 | 50.2 | 47.1 | 48.4 | top, guide |  |
| 26 | Band of the Steadfast Hero (22331) | 45.2 |  |  |  | 45.2 | 45.0 | 46.3 | 48.4 | 49.9 | top, guide |  |
| 27 | Blessed Band of Light (272407) | 48.9 |  |  |  | 48.9 | 47.8 | 49.5 | 46.9 | 47.2 | top |  |
| 28 | Cyclopean Band (11824) | 48.6 |  |  |  | 48.6 | 47.4 | 48.9 | 46.3 | 46.9 | top |  |
| 29 | Don Rodrigo's Band (21563) | 48.2 |  |  |  | 48.2 | 45.7 | 48.7 | 47.4 | 47.4 | top |  |
| 34 | Ezra's Seal of Authenticity (276396) | 43.8 |  |  |  | 43.8 | 44.7 | 44.3 | 46.1 | 48.1 | guide |  |
| 37 | Naglering (11669) | 35.4 | 9.2 |  |  | 44.6 | 44.8 | 45.7 | 45.5 | 46.6 | guide |  |
| 41 | Ouroboros Ring (260216) | 45.3 |  |  |  | 45.3 | 45.2 | 46.3 | 41.5 | 41.8 | guide |  |
| 58 | Signet of the Soulless Rider (284102) | 23.9 |  |  |  | 23.9 | 41.3 | 24.0 | 23.0 | 22.4 | unvalued: set not in the sim |  |
| 126 | Mark of the Dragon Lord (13143) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |

## trinket (63 of 102 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Chained Essence of Eranikus (10455) | 0.0 | 190.5 |  |  | 190.5 | 190.5 | 190.5 | 190.5 | 190.5 | top, current |  |
| 2 | Blackhand's Breadth (13965) | 32.5 | 108.5 |  |  | 141.0 | 138.3 | 141.0 | 141.7 | 141.2 | top |  |
| 3 | Adaptive Combat Assistant (272437) | 84.7 | 50.0 |  |  | 134.8 | 112.0 | 135.0 | 125.9 | 125.9 | top, current |  |
| 4 | Everlook Delivery Bot (274760) | 0.0 | 91.4 |  |  | 91.4 | 91.4 | 91.4 | 91.4 | 91.4 | top |  |
| 5 | Weakness Analyzer (272438) | 53.0 | 25.1 |  |  | 78.1 | 76.1 | 78.2 | 77.4 | 77.2 | top |  |
| 6 | Everlook Pathcarver (274759) | 0.0 | 70.9 |  |  | 70.9 | 71.5 | 70.9 | 70.9 | 70.9 | top |  |
| 7 | Flamebreak Talisman (280071) | 8.5 | 49.1 |  |  | 57.5 | 59.5 | 57.7 | 60.2 | 60.3 | top |  |
| 8 | Smolderweb's Eye (13213) | 12.3 |  |  |  | 12.3 | 48.6 | 12.4 | 10.1 | 9.2 | top, guide |  |
| 9 | Heart of Wyrmthalak (22321) | 6.5 | 35.8 |  |  | 42.3 | 43.8 | 42.4 | 44.3 | 44.4 | top, guide |  |
| 10 | Briarwood Reed (12930) | 44.2 |  |  |  | 44.2 | 42.5 | 44.3 | 43.6 | 43.4 | top, guide |  |
| 11 | Rune of the Guard Captain (19120) | 15.6 |  |  |  | 15.6 | 40.7 | 15.7 | 14.2 | 13.5 | top |  |
| 12 | Jewel of the Guard Captain (270225) | 39.8 |  |  |  | 39.8 | 37.6 | 39.9 | 39.9 | 39.5 | top |  |
| 13 | Defender's Grip Stabilizer (272440) | 24.2 |  |  |  | 24.2 | 24.3 | 25.1 | 33.5 | 35.6 | top, guide |  |
| 14 | Golden Banana (270226) | 0.0 | 34.4 |  |  | 34.4 | 34.4 | 34.4 | 34.4 | 34.4 | top |  |
| 15 | Zarla's Snack Pouch (276744) | 32.4 |  |  |  | 32.4 | 31.6 | 32.5 | 32.0 | 31.8 | top |  |
| 16 | Draconic Infused Emblem (22268) | 7.5 | 21.7 |  |  | 29.2 | 30.9 | 29.4 | 31.5 | 31.6 | top |  |
| 17 | Second Wind (11819) | 14.7 | 16.2 |  |  | 31.0 | 30.4 | 31.0 | 30.8 | 30.7 | top |  |
| 18 | Smokey's Lighter (13171) | 0.0 | 30.1 |  |  | 30.1 | 30.1 | 30.1 | 30.1 | 30.1 | top |  |
| 19 | Bolt's Charged Eyeball (280032) | 0.0 | 27.4 |  |  | 27.4 | 27.4 | 27.4 | 27.4 | 27.4 | top |  |
| 20 | Serenity Field (272439) | 20.6 | 5.8 |  |  | 26.4 | 25.7 | 26.5 | 26.2 | 26.1 | top |  |
| 21 | Frostwolf Insignia Rank 6 (17909) | 13.8 |  |  |  | 13.8 | 19.2 | 12.6 | 21.8 | 26.4 | top, unvalued: unmodelled use |  |
| 22 | Darkmoon Card: Heroism (19287) | 0.0 | 25.8 |  |  | 25.8 | 25.8 | 25.8 | 25.8 | 25.8 | top |  |
| 23 | Darkmoon Card: Maelstrom (19289) | 0.0 | 24.7 |  |  | 24.7 | 24.7 | 24.7 | 24.7 | 24.7 | top, guide |  |
| 24 | Cannonball Runner (13382) | 6.1 |  |  |  | 6.1 | 24.2 | 6.2 | 5.1 | 4.6 | unvalued: unmodelled use |  |
| 25 | Defiler's Talisman (20072) | 23.3 |  |  |  | 23.3 | 23.3 | 23.9 | 21.4 | 21.9 | unvalued: unmodelled use |  |
| 28 | Shen'dralar Relic (277559) | 21.0 |  |  |  | 21.0 | 22.0 | 21.5 | 20.6 | 21.0 | guide |  |
| 29 | The Lion Horn of Stormwind (14557) | 14.9 |  |  |  | 14.9 | 15.0 | 15.4 | 20.6 | 21.9 | guide |  |
| 31 | Defiler's Talisman (21115) | 19.4 |  |  |  | 19.4 | 19.4 | 20.0 | 17.8 | 18.2 | unvalued: unmodelled use |  |
| 33 | Guardian Talisman (1490) | 17.5 |  |  |  | 17.5 | 17.5 | 18.0 | 16.1 | 16.4 | guide |  |
| 38 | Force of Will (11810) | 7.4 | 3.4 |  |  | 10.9 | 10.9 | 11.2 | 13.8 | 14.4 | guide |  |
| 40 | Smotts' Compass (4130) | 6.9 |  |  |  | 6.9 | 9.6 | 6.3 | 10.9 | 13.2 | guide |  |
| 41 | Mark of Tyranny (13966) | 6.9 |  |  |  | 6.9 | 9.6 | 6.3 | 10.9 | 13.2 | guide |  |
| 42 | Frostwolf Insignia Rank 3 (17906) | 6.9 |  |  |  | 6.9 | 9.6 | 6.3 | 10.9 | 13.2 | unvalued: unmodelled use |  |
| 43 | Frostwolf Insignia Rank 4 (17907) | 6.9 |  |  |  | 6.9 | 9.6 | 6.3 | 10.9 | 13.2 | unvalued: unmodelled use |  |
| 44 | Frostwolf Insignia Rank 5 (17908) | 6.9 |  |  |  | 6.9 | 9.6 | 6.3 | 10.9 | 13.2 | unvalued: unmodelled use |  |
| 45 | Arena Grand Master (19024) | 6.9 |  |  |  | 6.9 | 9.6 | 6.3 | 10.9 | 13.2 | guide: unmodelled use |  |
| 48 | Hyper-Radiant Flame Reflector (18638) | 9.0 |  |  |  | 9.0 | 11.0 | 9.2 | 11.8 | 11.8 | unvalued: unmodelled use |  |
| 49 | Glimmering Mithril Insignia (10418) | 11.2 |  |  |  | 11.2 | 11.4 | 11.5 | 9.3 | 9.1 | unvalued: unmodelled use |  |
| 58 | Heart of Noxxion (17744) | 0.0 |  |  |  | 0.0 | 0.4 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 62 | Lifestone (833) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 63 | Orb of Deception (1973) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 64 | Nifty Stopwatch (2820) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 65 | Six Demon Bag (7734) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 67 | Heart of the Scale (13164) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 69 | Piccolo of the Flaming Fire (13379) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 70 | Ramstein's Lightning Bolts (13515) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 72 | Prismcharm (15867) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 73 | Ragged John's Neverending Cup (15873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 74 | Arcanite Dragonling (16022) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 75 | Frostwolf Insignia Rank 1 (17690) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 76 | Mark of Resolution (17759) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 77 | Frostwolf Insignia Rank 2 (17905) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 78 | Gyrofreeze Ice Reflector (18634) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 79 | Major Recombobulator (18637) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 80 | Ultra-Flash Shadow Reflector (18639) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 81 | Dimensional Ripper - Everlook (18984) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 82 | Ultrasafe Transporter: Gadgetzan (18986) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 83 | Luffa (19141) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 86 | Hook of the Master Angler (19979) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 87 | Hunting Net (20084) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 88 | Earthen Sigil (20525) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 89 | Defender of the Timbermaw (21326) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: unmodelled use |  |
| 95 | Defender of the Barkskin (268873) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | unvalued: set not in the sim |  |

## mainhand (36 of 648 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Hand of Edward the Odd (2243) | 267.8 | 0.0 |  |  | 267.8 | 257.7 | 268.0 | 262.9 | 262.6 | top, current |  |
| 2 | Blade of Necromancy (22332) | 212.0 |  | 39.6 |  | 251.6 | 243.6 | 252.1 | 248.9 | 247.9 | top, guide |  |
| 3 | Flurry Axe (871) | 0.0 | 142.5 | 83.7 |  | 226.2 | 226.2 | 226.2 | 226.2 | 226.2 | top, guide |  |
| 4 | Dimensional Blade of the Channeler (15219, suffix 990622) | 168.6 |  | 33.0 |  | 201.7 | 196.0 | 202.4 | 198.4 | 198.1 | top, guide |  |
| 5 | Rune Sword of the Channeler (15216, suffix 990606) | 140.2 |  | 4.3 |  | 144.5 | 139.7 | 145.1 | 141.7 | 141.5 | top |  |
| 6 | Hanzo Sword (8190) | 0.0 | 19.7 | 89.5 |  | 109.3 | 109.3 | 109.3 | 109.3 | 109.3 | top |  |
| 7 | Masterwork Stormhammer (12794) | 0.0 | 29.8 | 71.8 |  | 101.6 | 101.6 | 101.6 | 101.6 | 101.6 | top |  |
| 8 | The Jaw Breaker (22322) | 35.6 |  | 63.4 |  | 99.0 | 96.2 | 99.0 | 99.7 | 99.2 | top |  |
| 9 | Grave Scepter (15863) | 137.2 |  | -47.9 |  | 89.3 | 84.2 | 89.4 | 86.7 | 86.6 | top, guide |  |
| 10 | Soul Breaker (13408) | 0.0 | 22.0 | 49.2 |  | 71.2 | 71.2 | 71.2 | 71.2 | 71.2 | top |  |
| 11 | Felstone Reaver of the Channeler (15239, suffix 990622) | 168.6 |  | -100.2 |  | 68.4 | 62.7 | 69.2 | 65.2 | 64.8 | top |  |
| 12 | Silent Fang (13953) | 0.0 |  | 68.0 |  | 68.0 | 68.0 | 68.0 | 68.0 | 68.0 | top, unvalued: unmodelled chance on hit |  |
| 13 | Bone Slicing Hatchet (18737) | 36.3 |  | 22.2 |  | 58.5 | 57.5 | 58.2 | 62.1 | 65.7 | top |  |
| 14 | Swiftstrike Cudgel (11964) | 20.1 |  | 16.9 |  | 37.0 | 65.5 | 36.8 | 36.9 | 37.5 | top |  |
| 15 | Holy War Sword of the Channeler (15221, suffix 990630) | 185.3 |  | -140.9 |  | 44.4 | 38.2 | 45.3 | 40.8 | 40.5 | top |  |
| 16 | Iceblade Hacker (13952) | 0.0 | 249.3 | -204.9 |  | 44.5 | 44.5 | 44.5 | 44.5 | 44.5 | top, guide |  |
| 17 | Mind Carver (18396) | 212.0 |  | -174.3 |  | 37.6 | 29.7 | 38.1 | 34.9 | 34.0 | top |  |
| 18 | Widow Blade of the Channeler (15217, suffix 990614) | 156.9 |  | -126.4 |  | 30.4 | 25.2 | 31.2 | 27.3 | 27.1 | top |  |
| 19 | Mirah's Song (15806) | 29.8 |  | -11.2 |  | 18.7 | 17.5 | 18.3 | 21.8 | 24.1 | top |  |
| 20 | Demon's Claw of the Channeler (15240, suffix 990630) | 185.3 |  | -166.5 |  | 18.8 | 12.5 | 19.7 | 15.2 | 14.8 | top |  |
| 21 | Battlefell Sabre of the Channeler (15220, suffix 990622) | 168.6 |  | -150.3 |  | 18.4 | 12.7 | 19.2 | 15.1 | 14.8 | top |  |
| 22 | Talon of Tor'Rel (280012) | 17.8 |  | -1.0 |  | 16.8 | 16.5 | 17.0 | 16.0 | 16.2 | top |  |
| 31 | Greenhammer (279261) | 52.0 |  | -100.5 |  | -48.6 | -13.0 | -48.2 | -49.9 | -48.3 | guide |  |
| 34 | Fist of Stone (17733) | 21.4 |  | -43.2 |  | -21.8 | -21.8 | -21.2 | -23.6 | -23.1 | unvalued: unmodelled chance on hit |  |
| 38 | Mastersmith's Hammer (18048) | 231.9 |  | -293.7 |  | -61.8 | -33.1 | -60.7 | -68.1 | -69.5 | guide |  |
| 42 | Fist of Stone (17943) | 4.5 |  | -43.1 |  | -38.7 | -38.6 | -38.5 | -39.4 | -39.5 | unvalued: unmodelled chance on hit |  |
| 44 | Ironwood Blade (279259) | 45.8 |  | -125.3 |  | -79.6 | -43.7 | -78.8 | -83.5 | -84.1 | guide |  |
| 50 | Fist of the Damned (10804) | 3.7 |  | -62.9 |  | -59.2 | -59.2 | -59.1 | -57.8 | -57.5 | unvalued: unmodelled chance on hit |  |
| 53 | Elderwild Construction Hammer (281586) | 217.9 |  | -290.0 |  | -72.1 | -79.6 | -71.4 | -77.0 | -77.0 | guide |  |
| 57 | Jang'thraze the Protector (9380) | 0.0 |  | -80.8 |  | -80.8 | -80.8 | -80.8 | -80.8 | -80.8 | unvalued: unmodelled use, chance on hit |  |
| 58 | Jang'thraze the Protector (11086) | 0.0 |  | -80.8 |  | -80.8 | -80.8 | -80.8 | -80.8 | -80.8 | unvalued: unmodelled use, chance on hit |  |
| 62 | Arbiter's Blade (11784) | 201.9 |  | -309.7 |  | -107.9 | -89.2 | -107.1 | -113.5 | -114.3 | guide |  |
| 108 | Blade of Senseless Slaughter (284101) | 31.9 |  | -213.8 |  | -182.0 | -182.8 | -181.8 | -181.3 | -180.1 | unvalued: set not in the sim |  |
| 115 | Mass of McGowan (13006) | 32.1 |  | -221.9 |  | -189.8 | -190.3 | -189.2 | -191.3 | -190.9 | guide |  |
| 119 | Serenity (12781) | 0.0 |  | -198.1 |  | -198.1 | -198.1 | -198.1 | -198.1 | -198.1 | unvalued: unmodelled chance on hit |  |
| 136 | Demonfork (12621) | 0.0 |  | -238.7 |  | -238.7 | -238.7 | -238.7 | -238.7 | -238.7 | unvalued: unmodelled chance on hit |  |

## offhand (45 of 2044 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Evergreen Shield (279262) | 442.5 |  |  |  | 442.5 | 440.3 | 449.2 | 394.3 | 388.6 | top, top shield, current |  |
| 2 | Skullflame Shield (1168) | 329.5 | 71.4 |  |  | 400.9 | 403.3 | 406.3 | 360.4 | 355.2 | top, top shield, guide |  |
| 3 | The Immovable Object (19321) | 389.3 |  |  |  | 389.3 | 390.3 | 395.4 | 346.6 | 342.0 | top, top shield, guide |  |
| 4 | Draconian Aegis of the Legion (22336) | 378.7 |  |  |  | 378.7 | 377.8 | 384.2 | 336.9 | 331.9 | top, top shield, guide |  |
| 5 | Intricately Runed Shield (18696) | 369.6 |  |  |  | 369.6 | 369.8 | 375.0 | 330.7 | 326.2 | top, top shield, guide |  |
| 6 | Observer's Shield (18485) | 330.7 |  |  |  | 330.7 | 367.8 | 335.6 | 286.9 | 282.2 | top, top shield, guide |  |
| 7 | Bloodfur Bulwark (280063) | 359.3 |  |  |  | 359.3 | 364.2 | 363.5 | 337.0 | 336.9 | top, top shield, guide |  |
| 8 | Barrier Shield (18499) | 359.2 |  |  |  | 359.2 | 363.9 | 363.0 | 338.0 | 337.3 | top, top shield, guide |  |
| 9 | Blackskull Shield (1169) | 353.8 |  |  |  | 353.8 | 334.3 | 358.8 | 309.5 | 305.3 | top, top shield, guide |  |
| 10 | Masterwork Shield of Blocking (10271, suffix 1677) | 348.8 |  |  |  | 348.8 | 357.0 | 351.1 | 344.7 | 348.3 | top, top shield |  |
| 11 | Hyperion Shield of Blocking (10367, suffix 1678) | 348.8 |  |  |  | 348.8 | 357.0 | 351.1 | 344.7 | 348.3 | top, top shield |  |
| 12 | Exalted Shield of Blocking (14982, suffix 1677) | 348.8 |  |  |  | 348.8 | 357.0 | 351.1 | 344.7 | 348.3 | top, top shield |  |
| 13 | Plague Defiled Buckler (276456) | 351.7 |  |  |  | 351.7 | 351.7 | 357.0 | 311.7 | 307.1 | top, top shield |  |
| 14 | Draconian Deflector (12602) | 348.3 |  |  |  | 348.3 | 350.4 | 354.4 | 315.6 | 312.5 | top, top shield, guide |  |
| 15 | Mercurial Guard of Blocking (10158, suffix 1677) | 344.0 |  |  |  | 344.0 | 352.2 | 346.2 | 340.4 | 344.1 | top, top shield |  |
| 16 | Avalanchion's Stony Hide (18673) | 344.3 |  |  |  | 344.3 | 345.3 | 350.0 | 304.6 | 300.5 | top |  |
| 17 | Triumphant Shield of Magic (15687, suffix 990400) | 343.9 |  |  |  | 343.9 | 342.8 | 348.6 | 306.6 | 301.8 | top |  |
| 18 | Dreadguard's Protector (18756) | 339.5 |  |  |  | 339.5 | 339.7 | 344.7 | 299.4 | 294.6 | top |  |
| 19 | Rhombeard Protector (13205) | 340.1 |  |  |  | 340.1 | 339.8 | 344.7 | 299.2 | 295.1 | top |  |
| 20 | Sacred Protector (16998) | 338.2 |  |  |  | 338.2 | 339.3 | 343.7 | 295.3 | 291.5 | top, guide |  |
| 21 | Rattlecage Buckler (14528) | 337.8 |  |  |  | 337.8 | 338.3 | 342.8 | 295.7 | 291.7 | top |  |
| 22 | Darrowshire Strongguard (14002) | 336.9 |  |  |  | 336.9 | 338.4 | 342.7 | 299.2 | 295.3 | top, guide |  |
| 26 | Demon Guard of Blocking (10366, suffix 1675) | 327.9 |  |  |  | 327.9 | 334.2 | 330.7 | 316.7 | 318.4 | top |  |
| 27 | Argent Defender (13243) | 328.3 |  |  |  | 328.3 | 329.4 | 333.8 | 287.1 | 282.6 | guide |  |
| 31 | Heroic Guard of Blocking (15887, suffix 1675) | 324.5 |  |  |  | 324.5 | 330.8 | 327.2 | 313.9 | 315.6 | top |  |
| 39 | Engraved Wall of Blocking (10363, suffix 1674) | 315.0 |  |  |  | 315.0 | 321.3 | 317.6 | 305.4 | 307.3 | top |  |
| 40 | Glorious Shield of Blocking (14973, suffix 1674) | 315.0 |  |  |  | 315.0 | 321.3 | 317.6 | 305.4 | 307.3 | top |  |
| 41 | Garrett Family Crest (13083) | 318.0 |  |  |  | 318.0 | 318.8 | 322.6 | 279.8 | 276.5 | guide |  |
| 45 | Emerald Shield of Blocking (10365, suffix 1674) | 310.4 |  |  |  | 310.4 | 316.6 | 312.9 | 301.2 | 303.1 | top |  |
| 88 | Therazane's Touch (19315) | 85.4 |  |  |  | 85.4 | 82.2 | 85.6 | 84.3 | 83.9 | top held |  |
| 89 | Tome of the Lost (22253) | 70.0 |  |  |  | 70.0 | 68.0 | 70.4 | 67.3 | 67.8 | top held |  |
| 90 | Obsidian Bauble (18316) | 62.4 |  |  |  | 62.4 | 59.3 | 62.2 | 61.1 | 61.2 | top held |  |
| 91 | Spirit of Aquementas (11904) | 61.8 |  |  |  | 61.8 | 59.5 | 62.0 | 61.0 | 60.8 | top held |  |
| 92 | Tome of the Darkspear Prophecy (272087) | 58.1 |  |  |  | 58.1 | 57.2 | 58.8 | 54.3 | 55.3 | top held |  |
| 93 | Faintly Glowing Orb (279912) | 57.6 |  |  |  | 57.6 | 56.5 | 58.4 | 55.1 | 55.5 | top held |  |
| 94 | Lei of the Lifegiver (19312) | 57.5 |  |  |  | 57.5 | 55.6 | 57.8 | 54.0 | 54.7 | top held |  |
| 95 | Brightly Glowing Stone (18523) | 56.6 |  |  |  | 56.6 | 55.6 | 57.4 | 54.0 | 54.5 | top held |  |
| 96 | High Councillor's Scepter of Magic (15941, suffix 990400) | 55.9 |  |  |  | 55.9 | 53.8 | 56.1 | 55.2 | 55.0 | top held |  |
| 97 | Master's Rod of Magic (15942, suffix 990400) | 55.9 |  |  |  | 55.9 | 53.8 | 56.1 | 55.2 | 55.0 | top held |  |
| 98 | Eternal Rod of Magic (15989, suffix 990400) | 55.9 |  |  |  | 55.9 | 53.8 | 56.1 | 55.2 | 55.0 | top held |  |
| 99 | Scepter of Interminable Focus (22329) | 40.4 |  |  |  | 40.4 | 55.8 | 40.2 | 39.1 | 38.6 | top held |  |
| 100 | Skull of Burning Shadows (13524) | 17.3 |  |  |  | 17.3 | 54.6 | 17.5 | 16.7 | 15.7 | top held |  |
| 130 | Furbolg Medicine Pouch (16768) | 19.4 |  |  |  | 19.4 | 19.4 | 20.0 | 17.8 | 18.2 | unvalued: unmodelled use |  |
| 132 | Book of the Dead (13353) | 18.8 |  |  |  | 18.8 | 18.7 | 18.8 | 15.8 | 17.1 | unvalued: unmodelled use |  |
| 153 | Lapidis Tankard of Tidesippe (4696) | -29.6 |  |  |  | -29.6 | -28.4 | -29.1 | -35.3 | -38.9 | unvalued: unmodelled use |  |

## ranged (10 of 10 options)

| rank | item | stats | effects | weapon | set | total current | total below 8% hit | total above 8% hit | total below 440 Defense | total above 440 Defense | why | picked |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|
| 1 | Steadfast Libram (279247) | 38.4 |  |  |  | 38.4 | 38.1 | 38.5 | 41.1 | 41.3 | top, current |  |
| 2 | Libram of Truth (22400) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 3 | Libram of Hope (22401) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 4 | Libram of Divinity (23201) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 5 | Libram of Divinity (23202) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 6 | Libram of Fervor (23203) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 7 | Sentinel's Libram (272434) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 8 | Libram of Law (272435) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top, guide |  |
| 9 | Libram of Economy (272436) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |
| 10 | Libram of Infusion (279248) | 0.0 |  |  |  | 0.0 | 0.0 | 0.0 | 0.0 | 0.0 | top |  |


# Phase 1 items

The item pool's Phase 1 rows (`tools/rotopt/item_pool.json`, `PHASE=1`): the raids that opened on 2026-12-09 (Hyjal Summit, Barrow Deeps, Onyxia's Lair), their tier tokens, quest rewards and material crafts. Built on 2026-12-10 from the client build 1.60.1.71346 and the hotfixes through push 114916.

## Where the rows come from

- Stats: items Forever revealed on Dec 9 and 10 came in through `assets/db_inputs/forever_seen_in_game.json` (by foreverchanges.pro, seen 2026-12-10): 264 new to the database, 102 with changed stats (Onyxia's Classic drops now on their Forever stats, Eskhandar's set, Shard of the Scale).
- Sources: AtlasLoot 1.6.5 (raid tables for Hyjal Summit and Barrow Deeps, Onyxia's new table), then AllTheThings' Forever database (boss per item), then the Corrupted tier tokens (Pauldrons from Kathris the Haunted, Boots from Tracker Stillwind, Helm from Onyxia), then the raid icon on foreverchanges.pro. No Wowhead page was used.
- Items whose stats Forever still hides are left out (the pool's `excluded` list), except the Tier 2 helms, kept on Classic stats and `doubtful` (standards 43): AllTheThings has Onyxia drop Corrupted Helm tokens instead.

## Counts

| | rows |
|---|---|
| Hyjal Summit | 267 |
| Barrow Deeps | 49 |
| Onyxia's Lair | 41 |
| other | 108 |
| total | 465 |

185 rows were Phase 1 before this update. 278 rows are new to the pool and 3 moved from a later phase (Eskhandar's set). "Other" holds the Watchers' signets (Barrow Deeps reputation), crafts of raid materials, quest rewards and 95 revealed items in the raid ID range with no drop source in our data yet.

Against the first list of 251: this pool counts every Phase 1 row, so it is larger. It adds the Tier 1 sets (98 pieces, most tagged before the raids opened), Onyxia's Classic drops, the Watchers' signets and the crafts, and the 264 items Forever revealed on Dec 9 and 10. It leaves out 8 items whose stats were still hidden on Dec 10, and keeps the nine Tier 2 helms on Classic stats.

## Still hidden on Dec 10 (left out)

17082, 276765, 278487, 278916, 278917, 278975, 280205, 291869

## Rows

| id | name | slot | source | stats |
|---|---|---|---|---|
| 278658 | Crystalline Rampart | offhand | Barrow Deeps | revealed (foreverchanges.pro, Dec 10) |
| 278667 | Sorrow's Reflection | ranged | Barrow Deeps | revealed (foreverchanges.pro, Dec 10) |
| 278614 | Strataspike | twohand | Barrow Deeps | revealed (foreverchanges.pro, Dec 10) |
| 278661 | Hexcalibur | twohand | Barrow Deeps | revealed (foreverchanges.pro, Dec 10) |
| 278662 | Garb of Endless Gleam | chest | Barrow Deeps, Amethrax | revealed (foreverchanges.pro, Dec 10) |
| 278921 | Ring of Violet Diamonds | finger | Barrow Deeps, Amethrax | revealed (foreverchanges.pro, Dec 10) |
| 278914 | Crystalheart Skullcap | head | Barrow Deeps, Amethrax | revealed (foreverchanges.pro, Dec 10) |
| 278920 | Talusguard Legplates | legs | Barrow Deeps, Amethrax | revealed (foreverchanges.pro, Dec 10) |
| 18204 | Eskhandar's Pelt | back | Barrow Deeps, Chillhowl | revealed (foreverchanges.pro, Dec 10) |
| 278656 | Snowrunners | feet | Barrow Deeps, Chillhowl | revealed (foreverchanges.pro, Dec 10) |
| 279493 | Chillhowl's Dominion | hands | Barrow Deeps, Chillhowl | revealed (foreverchanges.pro, Dec 10) |
| 278611 | Legguards of Bitter Cold | legs | Barrow Deeps, Chillhowl | revealed (foreverchanges.pro, Dec 10) |
| 278555 | Deepscar Knucklebreaker | onehand | Barrow Deeps, Chillhowl | revealed (foreverchanges.pro, Dec 10) |
| 278666 | Crystalstring Hornbow | ranged | Barrow Deeps, Chillhowl | revealed (foreverchanges.pro, Dec 10) |
| 278616 | Winterhide Cinch | waist | Barrow Deeps, Chillhowl | revealed (foreverchanges.pro, Dec 10) |
| 278657 | Deepwell Armguards | wrist | Barrow Deeps, Chillhowl | revealed (foreverchanges.pro, Dec 10) |
| 278962 | Omenfur Pelt | back | Barrow Deeps, Elder Tangleclaw | revealed (foreverchanges.pro, Dec 10) |
| 278961 | Earthshaker Sabatons | feet | Barrow Deeps, Elder Tangleclaw | revealed (foreverchanges.pro, Dec 10) |
| 278947 | Hands of the Ancestors | hands | Barrow Deeps, Elder Tangleclaw | revealed (foreverchanges.pro, Dec 10) |
| 278960 | Crown of the Blackmaw | head | Barrow Deeps, Elder Tangleclaw | revealed (foreverchanges.pro, Dec 10) |
| 278958 | Greatbear Legguards | legs | Barrow Deeps, Elder Tangleclaw | revealed (foreverchanges.pro, Dec 10) |
| 278668 | The Tangleclaw | mainhand | Barrow Deeps, Elder Tangleclaw | revealed (foreverchanges.pro, Dec 10) |
| 278963 | Totem of Elders | ranged | Barrow Deeps, Elder Tangleclaw | revealed (foreverchanges.pro, Dec 10) |
| 278669 | Blackmaw Chopper | twohand | Barrow Deeps, Elder Tangleclaw | revealed (foreverchanges.pro, Dec 10) |
| 279496 | Broodweaver's Sabatons | feet | Barrow Deeps, Khalith the Dreadspinner | revealed (foreverchanges.pro, Dec 10) |
| 278938 | Venomclasp Gauntlets | hands | Barrow Deeps, Khalith the Dreadspinner | revealed (foreverchanges.pro, Dec 10) |
| 278936 | Mask of the Dreadmother | head | Barrow Deeps, Khalith the Dreadspinner | revealed (foreverchanges.pro, Dec 10) |
| 278934 | Dreadspun Legwraps | legs | Barrow Deeps, Khalith the Dreadspinner | revealed (foreverchanges.pro, Dec 10) |
| 278942 | Gravesilk Mantle | shoulder | Barrow Deeps, Khalith the Dreadspinner | revealed (foreverchanges.pro, Dec 10) |
| 278939 | The Hanging Thread | trinket | Barrow Deeps, Khalith the Dreadspinner | revealed (foreverchanges.pro, Dec 10) |
| 278664 | Gallowsbough | twohand | Barrow Deeps, Khalith the Dreadspinner | revealed (foreverchanges.pro, Dec 10) |
| 275968 | Initiate's Signet of Ferocity | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275969 | Initiate's Signet of Brilliance | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275970 | Initiate's Signet of Resolve | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275971 | Initiate's Signet of Vigilance | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275972 | Tracker's Signet of Ferocity | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275973 | Tracker's Signet of Brilliance | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275974 | Tracker's Signet of Resolve | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275975 | Tracker's Signet of Vigilance | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275976 | Watcher's Signet of Ferocity | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275977 | Watcher's Signet of Brilliance | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275979 | Watcher's Signet of Resolve | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275980 | Watcher's Signet of Vigilance | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275981 | Warden's Signet of Ferocity | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275982 | Warden's Signet of Brilliance | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275983 | Warden's Signet of Resolve | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 275984 | Warden's Signet of Vigilance | finger | Barrow Deeps, The Watchers reputation (rings) | revealed |
| 278992 | Barrow Bastion | offhand | Barrow Deeps, Trash | revealed (foreverchanges.pro, Dec 10) |
| 278931 | Breastplate of the Drowned Moon | chest | Barrow Deeps, Well of Sorrow | revealed (foreverchanges.pro, Dec 10) |
| 278259 | Phantom Commander Cloak | back | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278539 | Astral Veil | back | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 273887 | Grovekeeper Stompers | feet | Hyjal Summit | revealed |
| 273891 | Grovekeeper Sandals | feet | Hyjal Summit | revealed |
| 273899 | Grovekeeper Treads | feet | Hyjal Summit | revealed |
| 273903 | Wildstalker's Greaves | feet | Hyjal Summit | revealed |
| 273907 | Manaflare Boots | feet | Hyjal Summit | revealed |
| 273911 | Justice Greaves | feet | Hyjal Summit | revealed |
| 273915 | Justice Treads | feet | Hyjal Summit | revealed |
| 273919 | Justice Sabatons | feet | Hyjal Summit | revealed |
| 273923 | Treads of Conviction | feet | Hyjal Summit | revealed |
| 273927 | Boots of Conviction | feet | Hyjal Summit | revealed |
| 273931 | Grimstitch Boots | feet | Hyjal Summit | revealed |
| 273935 | Spiritcaller Treads | feet | Hyjal Summit | revealed |
| 273939 | Spiritcaller Greaves | feet | Hyjal Summit | revealed |
| 273943 | Demonheart Boots | feet | Hyjal Summit | revealed |
| 273947 | Greaves of Glory | feet | Hyjal Summit | revealed |
| 273951 | Sabatons of Glory | feet | Hyjal Summit | revealed |
| 273885 | Grovekeeper Grips | hands | Hyjal Summit | revealed |
| 273889 | Grovekeeper Mitts | hands | Hyjal Summit | revealed |
| 273893 | Grovekeeper Handguards | hands | Hyjal Summit | revealed |
| 273897 | Grovekeeper Gauntlets | hands | Hyjal Summit | revealed |
| 273901 | Wildstalker's Gauntlets | hands | Hyjal Summit | revealed |
| 273905 | Manaflare Gloves | hands | Hyjal Summit | revealed |
| 273909 | Justice Gauntlets | hands | Hyjal Summit | revealed |
| 273913 | Justice Gloves | hands | Hyjal Summit | revealed |
| 273917 | Justice Handguards | hands | Hyjal Summit | revealed |
| 273921 | Gloves of Conviction | hands | Hyjal Summit | revealed |
| 273929 | Grimstitch Gloves | hands | Hyjal Summit | revealed |
| 273933 | Spiritcaller Grips | hands | Hyjal Summit | revealed |
| 273937 | Spiritcaller Gauntlets | hands | Hyjal Summit | revealed |
| 273941 | Demonheart Gloves | hands | Hyjal Summit | revealed |
| 273945 | Gauntlets of Glory | hands | Hyjal Summit | revealed |
| 273949 | Handguards of Glory | hands | Hyjal Summit | revealed |
| 273884 | Grovekeeper Trousers | legs | Hyjal Summit | revealed |
| 273888 | Grovekeeper Kilt | legs | Hyjal Summit | revealed |
| 273892 | Grovekeeper Legguards | legs | Hyjal Summit | revealed |
| 273896 | Grovekeeper Leggings | legs | Hyjal Summit | revealed |
| 273900 | Wildstalker's Legguards | legs | Hyjal Summit | revealed |
| 273904 | Manaflare Pants | legs | Hyjal Summit | revealed |
| 273908 | Justice Leggings | legs | Hyjal Summit | revealed |
| 273912 | Justice Legplates | legs | Hyjal Summit | revealed |
| 273916 | Justice Legguards | legs | Hyjal Summit | revealed |
| 273920 | Pants of Conviction | legs | Hyjal Summit | revealed |
| 273924 | Leggings of Conviction | legs | Hyjal Summit | revealed |
| 273928 | Grimstitch Pants | legs | Hyjal Summit | revealed |
| 273932 | Spiritcaller Leggings | legs | Hyjal Summit | revealed |
| 273936 | Spiritcaller Pants | legs | Hyjal Summit | revealed |
| 273940 | Demonheart Leggings | legs | Hyjal Summit | revealed |
| 273944 | Legplates of Glory | legs | Hyjal Summit | revealed |
| 273948 | Legguards of Glory | legs | Hyjal Summit | revealed |
| 278216 | Bulwark of Lost Seasons | offhand | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278218 | Rumination | onehand | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278222 | Beastbreaker | onehand | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278224 | Yjn'raathma, Sword of the Still Wind | onehand | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 273886 | Grovekeeper Shoulderpads | shoulder | Hyjal Summit | revealed |
| 273890 | Grovekeeper Mantle | shoulder | Hyjal Summit | revealed |
| 273898 | Grovekeeper Spaulders | shoulder | Hyjal Summit | revealed |
| 273906 | Manaflare Mantle | shoulder | Hyjal Summit | revealed |
| 273910 | Justice Spaulders | shoulder | Hyjal Summit | revealed |
| 273914 | Justice Epaulets | shoulder | Hyjal Summit | revealed |
| 273918 | Justice Pauldrons | shoulder | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 273922 | Mantle of Conviction | shoulder | Hyjal Summit | revealed |
| 273926 | Pauldrons of Conviction | shoulder | Hyjal Summit | revealed |
| 273930 | Grimstitch Spaulders | shoulder | Hyjal Summit | revealed |
| 273934 | Spiritcaller Spaulders | shoulder | Hyjal Summit | revealed |
| 273938 | Spiritcaller Epaulets | shoulder | Hyjal Summit | revealed |
| 273942 | Demonheart Spaulders | shoulder | Hyjal Summit | revealed |
| 273946 | Shoulders of Glory | shoulder | Hyjal Summit | revealed |
| 273950 | Pauldrons of Glory | shoulder | Hyjal Summit | revealed |
| 278217 | Wyr'raendor, the Rotcleaver | twohand | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 279260 | Forest Defender's Axe | twohand | Hyjal Summit | revealed |
| 278256 | Belt of Endless Marches | waist | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278268 | Girdle of Living Granite | waist | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278272 | Belt of Restorative Gales | waist | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278308 | Moonsplitter Cord | waist | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278497 | Cord of Ancient Burden | waist | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278322 | Bearclaw Bracers | wrist | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278499 | Kindred Bands | wrist | Hyjal Summit | revealed (foreverchanges.pro, Dec 10) |
| 278299 | Robe of Veiled Stars | chest | Hyjal Summit, Priestess of the Eclipse | revealed (foreverchanges.pro, Dec 10) |
| 278306 | Moonstep Slippers | feet | Hyjal Summit, Priestess of the Eclipse | revealed (foreverchanges.pro, Dec 10) |
| 278311 | Ring of Last Light | finger | Hyjal Summit, Priestess of the Eclipse | revealed (foreverchanges.pro, Dec 10) |
| 278302 | Crown of the Crescent Hunt | head | Hyjal Summit, Priestess of the Eclipse | revealed (foreverchanges.pro, Dec 10) |
| 278524 | Moon Guard Warhelm | head | Hyjal Summit, Priestess of the Eclipse | revealed (foreverchanges.pro, Dec 10) |
| 278309 | Starfall Leggings | legs | Hyjal Summit, Priestess of the Eclipse | revealed (foreverchanges.pro, Dec 10) |
| 278221 | Eventide Blade | mainhand | Hyjal Summit, Priestess of the Eclipse | revealed (foreverchanges.pro, Dec 10) |
| 278305 | Wand of Pale Light | ranged | Hyjal Summit, Priestess of the Eclipse | revealed (foreverchanges.pro, Dec 10) |
| 278304 | Prism of Duality | trinket | Hyjal Summit, Priestess of the Eclipse | revealed (foreverchanges.pro, Dec 10) |
| 278303 | Shattering Star Girdle | waist | Hyjal Summit, Priestess of the Eclipse | revealed (foreverchanges.pro, Dec 10) |
| 278270 | Decayer's Drape | back | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 278236 | Robe of Withered Boughs | chest | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 278251 | Blightbark Hauberk | chest | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 279486 | Dynastic Breastplate | chest | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 278238 | Thornrot Treads | feet | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 278253 | Fallen Grove Sabatons | feet | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 279485 | Gloves of Unbound Thought | hands | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 278247 | Hood of Twisted Renewal | head | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 279484 | Shawl of the Seventh Vision | head | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 278248 | Leggings of Forgotten Duty | legs | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 278511 | Kaldorei Resistance Leggings | legs | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 278271 | Seed of Unreason | neck | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 278240 | Rootbound Girdle | waist | Hyjal Summit, Ancient of Decay | revealed (foreverchanges.pro, Dec 10) |
| 278215 | Drape of the Black Thorn | back | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278207 | Ironoak Breastplate | chest | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278509 | Vest of the Lightless Sky | chest | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278211 | Grovewalker Treads | feet | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278214 | Rootbreaker Boots | feet | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278519 | Votive Ring | finger | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278205 | Longwatch Handguards | hands | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278206 | Dreamcaller's Visage | head | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278203 | Moonwoven Leggings | legs | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 18202 | Eskhandar's Left Claw | offhand | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278209 | Bandalar's Grasp | onehand | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278212 | Mantle of the Greatstag | shoulder | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278208 | Seed of Eternity | trinket | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278202 | Dreampiercer | twohand | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278204 | Wildkeeper's Cord | waist | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278513 | Belt of Fallen Kingdoms | waist | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278210 | Moonwake Bands | wrist | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278213 | Stormroot Bindings | wrist | Hyjal Summit, Bandalar | revealed (foreverchanges.pro, Dec 10) |
| 278317 | Shroud of Vitality | back | Hyjal Summit, The Restoration of Ala'ro | revealed (foreverchanges.pro, Dec 10) |
| 278541 | Vest of Unshackled Beasts | chest | Hyjal Summit, The Restoration of Ala'ro | revealed (foreverchanges.pro, Dec 10) |
| 278480 | Foreststalker Treads | feet | Hyjal Summit, The Restoration of Ala'ro | revealed (foreverchanges.pro, Dec 10) |
| 278313 | Cowl of Winter's Grace | head | Hyjal Summit, The Restoration of Ala'ro | revealed (foreverchanges.pro, Dec 10) |
| 278319 | Leggings of the White Summit | legs | Hyjal Summit, The Restoration of Ala'ro | revealed (foreverchanges.pro, Dec 10) |
| 278312 | Frozen Shoulderpads | shoulder | Hyjal Summit, The Restoration of Ala'ro | revealed (foreverchanges.pro, Dec 10) |
| 278439 | Monolith Sabatons | feet | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278433 | Loop of Lingering Echoes | finger | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278430 | Rothide Handguards | hands | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278438 | Soulwake Gauntlets | hands | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278432 | Helm of the Empty Vessel | head | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278436 | Leggings of Borrowed Flesh | legs | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278504 | Gharalis' Nightmare | neck | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278440 | Totem of The Undergrove | ranged | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278431 | Pauldrons of the Hollow God | shoulder | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278442 | Sunken Spaulders | shoulder | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278228 | Halberd of Regret | twohand | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 280206 | Abysswalker Greathammer | twohand | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278428 | Cincture of Possession | waist | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 279491 | Stagspeaker Sash | waist | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278434 | Specterskin Bracers | wrist | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278435 | Bands of the Abyss | wrist | Hyjal Summit, Gharalis the Abyssal | revealed (foreverchanges.pro, Dec 10) |
| 278449 | Tunic of the Restless | chest | Hyjal Summit, Kathris the Haunted | revealed (foreverchanges.pro, Dec 10) |
| 278450 | Phantomspeaker Mask | head | Hyjal Summit, Kathris the Haunted | revealed (foreverchanges.pro, Dec 10) |
| 278229 | Soulrip Staff | twohand | Hyjal Summit, Kathris the Haunted | revealed (foreverchanges.pro, Dec 10) |
| 280454 | Manaflare Mantle | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280876 | Grimstitch Spaulders | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280882 | Demonheart Spaulders | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280897 | Wildstalker's Spaulders | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280903 | Shoulders of Glory | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280909 | Pauldrons of Glory | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280917 | Pauldrons of Conviction | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280923 | Mantle of Conviction | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280929 | Justice Spaulders | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280935 | Justice Epaulets | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280942 | Justice Pauldrons | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280944 | Spiritcaller Epaulets | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280956 | Spiritcaller Spaulders | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280962 | Spiritcaller Mantle | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280976 | Grovekeeper Pauldrons | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280987 | Grovekeeper Spaulders | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280993 | Grovekeeper Mantle | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 280999 | Grovekeeper Shoulderpads | shoulder | Hyjal Summit, Kathris the Haunted (Corrupted Pauldrons token) | revealed (foreverchanges.pro, Dec 10) |
| 278429 | Dreambound Husk | chest | Hyjal Summit, Nythus the Dreambound | revealed (foreverchanges.pro, Dec 10) |
| 278475 | Gorget of Remorse | neck | Hyjal Summit, Nythus the Dreambound | revealed (foreverchanges.pro, Dec 10) |
| 278405 | Despair's End | offhand | Hyjal Summit, Nythus the Dreambound | revealed (foreverchanges.pro, Dec 10) |
| 278473 | Sky-Shorn Bracers | wrist | Hyjal Summit, Nythus the Dreambound | revealed (foreverchanges.pro, Dec 10) |
| 278514 | Shroud of Bygone Thrones | back | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278420 | Robe of Unseen Whispers | chest | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278422 | Gloomhide Chestguard | chest | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278503 | Boots of Hidden Tracks | feet | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278426 | Gloomrunner's Ring | finger | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278413 | Mirewoven Mitts | hands | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278418 | Suffocating Gauntlets | hands | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278508 | Last Seer's Handwraps | hands | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278510 | Thunderwake Handguards | hands | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278417 | Helm of the Murkwatch | head | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278414 | Miststalker Leggings | legs | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278227 | Dreadmire Hatchet | onehand | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278226 | Wand of Forgotten Wails | ranged | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278421 | Spaulders of Lost Paths | shoulder | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278425 | Patient Terror Pauldrons | shoulder | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278419 | Old Gloomlurker Eye | trinket | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278416 | Belt of Faded Steps | waist | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278424 | Girdle of the Drowned | waist | Hyjal Summit, Old Gloomlurker | revealed (foreverchanges.pro, Dec 10) |
| 278275 | Cuirass of the Broken Oath | chest | Hyjal Summit, Sylvestris and Stormwraith | revealed (foreverchanges.pro, Dec 10) |
| 278280 | Tempestwing Circlet | head | Hyjal Summit, Sylvestris and Stormwraith | revealed (foreverchanges.pro, Dec 10) |
| 18203 | Eskhandar's Right Claw | mainhand | Hyjal Summit, Sylvestris and Stormwraith | revealed (foreverchanges.pro, Dec 10) |
| 278546 | Shockseed Amulet | neck | Hyjal Summit, Sylvestris and Stormwraith | revealed (foreverchanges.pro, Dec 10) |
| 278220 | Stormwraith's Talon | onehand | Hyjal Summit, Sylvestris and Stormwraith | revealed (foreverchanges.pro, Dec 10) |
| 278219 | Featherstorm Longbow | ranged | Hyjal Summit, Sylvestris and Stormwraith | revealed (foreverchanges.pro, Dec 10) |
| 278254 | Footwraps of the Fallen Watch | feet | Hyjal Summit, Time-Lost Battalion | revealed (foreverchanges.pro, Dec 10) |
| 278266 | Legionstriders | feet | Hyjal Summit, Time-Lost Battalion | revealed (foreverchanges.pro, Dec 10) |
| 278520 | Moonscribe Trousers | legs | Hyjal Summit, Time-Lost Battalion | revealed (foreverchanges.pro, Dec 10) |
| 278412 | Cloak of the Unerring | back | Hyjal Summit, Tracker Stillwind | revealed (foreverchanges.pro, Dec 10) |
| 278390 | Godhunter Grips | hands | Hyjal Summit, Tracker Stillwind | revealed (foreverchanges.pro, Dec 10) |
| 280452 | Manaflare Boots | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280878 | Grimstitch Boots | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280889 | Demonheart Boots | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280894 | Wildstalker's Greaves | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280900 | Greaves of Glory | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280906 | Sabatons of Glory | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280914 | Boots of Conviction | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280921 | Treads of Conviction | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280926 | Justice Greaves | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280932 | Justice Treads | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280939 | Justice Sabatons | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280945 | Spiritcaller Greaves | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280953 | Spiritcaller Treads | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280959 | Spiritcaller Boots | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280967 | Grovekeeper Boots | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280990 | Grovekeeper Treads | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280996 | Grovekeeper Sandals | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 281002 | Grovekeeper Stompers | feet | Hyjal Summit, Tracker Stillwind (Corrupted Boots token) | revealed (foreverchanges.pro, Dec 10) |
| 280450 | Manaflare Robes | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280879 | Grimstitch Chestpiece | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280883 | Demonheart Robes | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280896 | Wildstalker's Breastplate | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280902 | Breastplate of Glory | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280908 | Chestguard of Glory | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280912 | Robes of Conviction | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280919 | Garb of Conviction | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280928 | Justice Breastplate | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280934 | Justice Tunic | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280941 | Justice Chestguard | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280950 | Spiritcaller Breastplate | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280955 | Spiritcaller Armor | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280961 | Spiritcaller Embrace | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280974 | Grovekeeper Chestguard | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280988 | Grovekeeper Armor | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280994 | Grovekeeper Leathers | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 281000 | Grovekeeper Vest | chest | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280451 | Manaflare Gloves | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280875 | Grimstitch Gloves | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280888 | Demonheart Gloves | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280893 | Wildstalker's Gauntlets | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280899 | Gauntlets of Glory | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280905 | Handguards of Glory | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280913 | Handguards of Conviction | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280920 | Gloves of Conviction | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280925 | Justice Gauntlets | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280931 | Justice Gloves | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280938 | Justice Handguards | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280949 | Spiritcaller Gauntlets | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280952 | Spiritcaller Grips | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280958 | Spiritcaller Gloves | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280965 | Grovekeeper Handguards | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280991 | Grovekeeper Gauntlets | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 281003 | Grovekeeper Grips | hands | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280453 | Manaflare Pants | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280872 | Grimstitch Pants | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280886 | Demonheart Leggings | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280895 | Wildstalker's Legguards | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280901 | Legplates of Glory | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280907 | Legguards of Glory | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280915 | Leggings of Conviction | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280922 | Pants of Conviction | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280927 | Justice Leggings | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280933 | Justice Legplates | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280940 | Justice Legguards | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280947 | Spiritcaller Pants | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280954 | Spiritcaller Leggings | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280960 | Spiritcaller Kilt | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280971 | Grovekeeper Legguards | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280989 | Grovekeeper Leggings | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 280995 | Grovekeeper Kilt | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 281001 | Grovekeeper Trousers | legs | Hyjal Summit, tier set | revealed (foreverchanges.pro, Dec 10) |
| 17078 | Sapphiron Drape | back | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 278550 | Regent's Veil | back | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 18813 | Ring of Binding | finger | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 278552 | Grips of Influence | hands | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 16900 | Stormrage Cover | head | Onyxia's Lair, Onyxia | Classic (hidden in Forever) |
| 16908 | Bloodfang Hood | head | Onyxia's Lair, Onyxia | Classic (hidden in Forever) |
| 16914 | Netherwind Crown | head | Onyxia's Lair, Onyxia | Classic (hidden in Forever) |
| 16921 | Halo of Transcendence | head | Onyxia's Lair, Onyxia | Classic (hidden in Forever) |
| 16929 | Nemesis Skullcap | head | Onyxia's Lair, Onyxia | Classic (hidden in Forever) |
| 16939 | Dragonstalker's Helm | head | Onyxia's Lair, Onyxia | Classic (hidden in Forever) |
| 16947 | Helmet of Ten Storms | head | Onyxia's Lair, Onyxia | Classic (hidden in Forever) |
| 16955 | Judgement Crown | head | Onyxia's Lair, Onyxia | Classic (hidden in Forever) |
| 16963 | Helm of Wrath | head | Onyxia's Lair, Onyxia | Classic (hidden in Forever) |
| 278553 | Prestor's Stride | legs | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 278551 | Matron's Call | mainhand | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 18205 | Eskhandar's Collar | neck | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 17067 | Ancient Cornerstone Grimoire | offhand | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 17068 | Deathbringer | onehand | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 17075 | Vis'kag the Bloodletter | onehand | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 17064 | Shard of the Scale | trinket | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 278548 | Sash of the Broodmother | waist | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 278549 | Bracers of Royal Authority | wrist | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 279047 | Black Court Bindings | wrist | Onyxia's Lair, Onyxia | revealed (foreverchanges.pro, Dec 10) |
| 280455 | Manaflare Crown | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280877 | Grimstitch Mask | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280887 | Demonheart Skullcap | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280898 | Wildstalker's Helm | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280904 | Helm of Glory | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280910 | Greathelm of Glory | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280918 | Halo of Conviction | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280924 | Crown of Conviction | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280930 | Justice Crown | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280936 | Justice Headpiece | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280937 | Justice Greathelm | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280951 | Spiritcaller Helmet | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280957 | Spiritcaller Crown | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280963 | Spiritcaller Headdress | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280977 | Grovekeeper Cover | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280986 | Grovekeeper Headdress | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280992 | Grovekeeper Antlers | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 280998 | Grovekeeper Cowl | head | Onyxia's Lair, Onyxia (Corrupted Helm token) | revealed (foreverchanges.pro, Dec 10) |
| 276541 | Spiritcaller Boots | feet | crafted (Leatherworking) | revealed |
| 276539 | Spiritcaller Gloves | hands | crafted (Leatherworking) | revealed |
| 276538 | Spiritcaller Kilt | legs | crafted (Leatherworking) | revealed |
| 273902 | Wildstalker's Spaulders | shoulder | crafted (Leatherworking) | revealed (foreverchanges.pro, Dec 10) |
| 276540 | Spiritcaller Mantle | shoulder | crafted (Leatherworking) | revealed |
| 279256 | Tranquil Wristguards | wrist | crafted (Leatherworking) | revealed |
| 279266 | Robes of Fiery Devastation | chest | crafted (Tailoring) | revealed |
| 279268 | Rime-encrusted Boots | feet | crafted (Tailoring) | revealed |
| 278255 | Echoesworn Brigandine | chest | no source | revealed (foreverchanges.pro, Dec 10) |
| 278296 | Aerieguard Breastplate | chest | no source | revealed (foreverchanges.pro, Dec 10) |
| 278307 | Starshaper Vestments | chest | no source | revealed (foreverchanges.pro, Dec 10) |
| 278314 | Chain of the Dark Elder | chest | no source | revealed (foreverchanges.pro, Dec 10) |
| 278452 | Warplate of Burden | chest | no source | revealed (foreverchanges.pro, Dec 10) |
| 278500 | Convergence Plate | chest | no source | revealed (foreverchanges.pro, Dec 10) |
| 278544 | Wildfang Chainmail | chest | no source | revealed (foreverchanges.pro, Dec 10) |
| 278935 | Scarletfang Vest | chest | no source | revealed (foreverchanges.pro, Dec 10) |
| 278274 | Summitrider Footpads | feet | no source | revealed (foreverchanges.pro, Dec 10) |
| 278301 | Phasewalkers | feet | no source | revealed (foreverchanges.pro, Dec 10) |
| 278316 | Froststride Sabatons | feet | no source | revealed (foreverchanges.pro, Dec 10) |
| 278444 | Boots of Emerald Lightning | feet | no source | revealed (foreverchanges.pro, Dec 10) |
| 278455 | Footwraps of Serenity | feet | no source | revealed (foreverchanges.pro, Dec 10) |
| 278463 | Shriekstep Slippers | feet | no source | revealed (foreverchanges.pro, Dec 10) |
| 278501 | Blackthorne Boots | feet | no source | revealed (foreverchanges.pro, Dec 10) |
| 278919 | Pulsewalker Boots | feet | no source | revealed (foreverchanges.pro, Dec 10) |
| 278930 | Stillwater Striders | feet | no source | revealed (foreverchanges.pro, Dec 10) |
| 279492 | Boots of Gentle Rain | feet | no source | revealed (foreverchanges.pro, Dec 10) |
| 18403 | Dragonslayer's Signet | finger | no source | revealed |
| 278269 | Basaltus' Seal | finger | no source | revealed (foreverchanges.pro, Dec 10) |
| 278395 | Band of the Bound Wyrm | finger | no source | revealed (foreverchanges.pro, Dec 10) |
| 278506 | Ring of Root and Star | finger | no source | revealed (foreverchanges.pro, Dec 10) |
| 278547 | Nighthunt Signet | finger | no source | revealed (foreverchanges.pro, Dec 10) |
| 278927 | Purified Loop | finger | no source | revealed (foreverchanges.pro, Dec 10) |
| 279512 | Ring of Feral Hunger | finger | no source | revealed (foreverchanges.pro, Dec 10) |
| 279518 | Nordrassil's Ward | finger | no source | revealed (foreverchanges.pro, Dec 10) |
| 284716 | Band of the Better Half | finger | no source | revealed |
| 278239 | Grips of Fading Life | hands | no source | revealed (foreverchanges.pro, Dec 10) |
| 278264 | Vaelorian's Clutches | hands | no source | revealed (foreverchanges.pro, Dec 10) |
| 278277 | Huntmaster's Gauntlets | hands | no source | revealed (foreverchanges.pro, Dec 10) |
| 278310 | Gauntlets of Lunar Resolve | hands | no source | revealed (foreverchanges.pro, Dec 10) |
| 278464 | Gloves of Bitter Service | hands | no source | revealed (foreverchanges.pro, Dec 10) |
| 278496 | Starbreaker Gauntlets | hands | no source | revealed (foreverchanges.pro, Dec 10) |
| 278537 | Great-Horn Gauntlets | hands | no source | revealed (foreverchanges.pro, Dec 10) |
| 278237 | Mask of Festering Madness | head | no source | revealed (foreverchanges.pro, Dec 10) |
| 278258 | Greathelm of the Colossus | head | no source | revealed (foreverchanges.pro, Dec 10) |
| 278273 | Roostkeeper's Visage | head | no source | revealed (foreverchanges.pro, Dec 10) |
| 278315 | Helm of the Unbreakable | head | no source | revealed (foreverchanges.pro, Dec 10) |
| 278318 | Headdress of Enduring Faith | head | no source | revealed (foreverchanges.pro, Dec 10) |
| 278451 | Crown of Vigilance | head | no source | revealed (foreverchanges.pro, Dec 10) |
| 278615 | Crown of the Hollow Queen | head | no source | revealed (foreverchanges.pro, Dec 10) |
| 278929 | Moonmist Mask | head | no source | revealed (foreverchanges.pro, Dec 10) |
| 279490 | Vanguard Greathelm | head | no source | revealed (foreverchanges.pro, Dec 10) |
| 279515 | Howling Peak Helm | head | no source | revealed (foreverchanges.pro, Dec 10) |
| 278267 | Legguards of the Last Stand | legs | no source | revealed (foreverchanges.pro, Dec 10) |
| 278294 | Dusksong Dungarees | legs | no source | revealed (foreverchanges.pro, Dec 10) |
| 278389 | Wildweave Pants | legs | no source | revealed (foreverchanges.pro, Dec 10) |
| 278408 | Chaps of Faded Reverie | legs | no source | revealed (foreverchanges.pro, Dec 10) |
| 278448 | Lucid Slumber Leggings | legs | no source | revealed (foreverchanges.pro, Dec 10) |
| 278474 | Legplates of Mourning | legs | no source | revealed (foreverchanges.pro, Dec 10) |
| 278663 | Cabochon-Stitched Leggings | legs | no source | revealed (foreverchanges.pro, Dec 10) |
| 278932 | Undertow Legplates | legs | no source | revealed (foreverchanges.pro, Dec 10) |
| 279495 | Leggings of Overwhelming Power | legs | no source | revealed (foreverchanges.pro, Dec 10) |
| 279516 | Overgrowth Leggings | legs | no source | revealed (foreverchanges.pro, Dec 10) |
| 278223 | Fang of the Forlorn | mainhand | no source | revealed (foreverchanges.pro, Dec 10) |
| 279513 | Dream's Divide | mainhand | no source | revealed (foreverchanges.pro, Dec 10) |
| 18404 | Onyxia Tooth Pendant | neck | no source | revealed |
| 278298 | Skywarden Pendant | neck | no source | revealed (foreverchanges.pro, Dec 10) |
| 278323 | Great Bear's Mark | neck | no source | revealed (foreverchanges.pro, Dec 10) |
| 278453 | Whisperchain Amulet | neck | no source | revealed (foreverchanges.pro, Dec 10) |
| 278538 | Oath of Elune | neck | no source | revealed (foreverchanges.pro, Dec 10) |
| 278933 | Riptide Pendant | neck | no source | revealed (foreverchanges.pro, Dec 10) |
| 278461 | Secare'alas, Edge of Shattering Skies | onehand | no source | revealed (foreverchanges.pro, Dec 10) |
| 278260 | Wraithfang Knives | ranged | no source | revealed (foreverchanges.pro, Dec 10) |
| 278278 | Libram of the Wild Sky | ranged | no source | revealed (foreverchanges.pro, Dec 10) |
| 278540 | Starlight Throwing Knives | ranged | no source | revealed (foreverchanges.pro, Dec 10) |
| 278263 | Spritewing Mantle | shoulder | no source | revealed (foreverchanges.pro, Dec 10) |
| 278297 | Thundercrest Pauldrons | shoulder | no source | revealed (foreverchanges.pro, Dec 10) |
| 278394 | Drake Root Pauldrons | shoulder | no source | revealed (foreverchanges.pro, Dec 10) |
| 278410 | Spaulders of the King's Hunt | shoulder | no source | revealed (foreverchanges.pro, Dec 10) |
| 278441 | Dreamless Sky Epaulets | shoulder | no source | revealed (foreverchanges.pro, Dec 10) |
| 278526 | Pauldrons of Zin-Azshari | shoulder | no source | revealed (foreverchanges.pro, Dec 10) |
| 278607 | Auroral Epaulets | shoulder | no source | revealed (foreverchanges.pro, Dec 10) |
| 278660 | Twin Fang Mantle | shoulder | no source | revealed (foreverchanges.pro, Dec 10) |
| 278959 | Skyhowl Spaulder | shoulder | no source | revealed (foreverchanges.pro, Dec 10) |
| 279487 | Shoulders of the First Priestess | shoulder | no source | revealed (foreverchanges.pro, Dec 10) |
| 18406 | Onyxia Blood Talisman | trinket | no source | revealed |
| 278476 | Bark of the Scale | trinket | no source | revealed (foreverchanges.pro, Dec 10) |
| 278991 | Ancient Verdict | twohand | no source | revealed (foreverchanges.pro, Dec 10) |
| 278295 | Girdle of Soothing Winds | waist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278320 | Waistband of Ala'ro | waist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278392 | Grovemender's Cinch | waist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278659 | Webwoven Sash | waist | no source | revealed (foreverchanges.pro, Dec 10) |
| 279489 | Starcaller Cord | waist | no source | revealed (foreverchanges.pro, Dec 10) |
| 279497 | Warbelt of the Wildlord | waist | no source | revealed (foreverchanges.pro, Dec 10) |
| 279514 | Springtide Sash | waist | no source | revealed (foreverchanges.pro, Dec 10) |
| 279517 | Frost Giant Belt | waist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278250 | Sporebloom Bracers | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278257 | Spiritbound Wristguards | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278300 | Astral Bindings | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278321 | Snowdrift Bindings | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278445 | Vambraces of Bound Spirit | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278458 | Bracers of Natural Order | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278507 | Dream Prison Shackles | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278542 | Dreamsap Wristguards | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278545 | Dawnbloom Bracers | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 278928 | Manaflow Bracers | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 279494 | Vambraces of Echoing Stone | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 279511 | Rootsilk Cuffs | wrist | no source | revealed (foreverchanges.pro, Dec 10) |
| 18348 | Quel'Serrar | mainhand | quest (The Forging of Quel'Serrar) | revealed |

## Tier 1 chest, gloves and legs (2026-12-10)

Held at phase 2 until a source is seen: the 55 pieces of sets 2098 to 2115 and the tokens 279024-26, 279034-39 carry `"t1Unsourced": true` in `tools/rotopt/phase0_content.json`. Only the shoulder (Kathris the Haunted), boots (Tracker Stillwind) and helm (Onyxia) tokens have a confirmed source, so the Tier 1 4P and 5P are out of reach for now. To flip: set `"phase": 1` on every `t1Unsourced` entry, rewrite the pool, re-rank.

UPDATED 2026-12-10 (user ruling, standards 43): the report is end-of-phase BiS, so the `t1Unsourced` entries are back at phase 1. The flag stays to mark the unconfirmed source.

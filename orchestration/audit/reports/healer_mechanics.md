# Healer mechanics, pass 39

- Master: 39c0f8df0f (from 3154d8c4e). Run: 2026-12-03T18:52:34Z. Result: quiet (one finding resolved, none new).
- Client: 1.60.1.71139 (wago latest), unchanged. Blizzard: t/2403040 post 17 (Dec 1 hotfixes) read.

## What changed (watched files)

| Commit | Files | Healer effect |
|---|---|---|
| 23e7db886 Genesis covers Hurricane and Tranquility (push 114405) | sim/druid/healing.go, talents.go | Tranquility's DamageMultiplier = Gift of Nature x genesisHealingMultiplier (healing.go:550): +10% Tranquility healing at Genesis 5/5. Push 114405 adds 0x80 to SpellEffect 1210794 mask word 0; 0x80 is Tranquility's SpellClassOptions bit (740/8918/9862/9863 = 128 in 71139). Matches Blizzard Nov 25 "Genesis was not increasing ... the healing of Tranquility" (tier 1). Resolves finding -18. Hurricane damage is the mechanics auditor's. |
| c071d1819 Chastise in Shadowform | sim/priest/chastise.go | None: damage spell, Shadowform is not a healer stance. |
| 3ad9ef6b0, 840029bd8 Chain Lightning spends Clearcasting; Maelstrom no WF Totem stack | sim/shaman/talents.go | None: Lightning Bolt / Chain Lightning only; Maelstrom Ready! comment on Healing Wave unchanged. |

## Blizzard Dec 1 hotfixes (post 17), healer lines

| Line | Healer effect | Sim |
|---|---|---|
| Stamina 15 health a point above 20 | every player's max health in a healing fight (track_health) | on master, character.go:398-404 (08ddfa19d), Forever only |
| Food, bandages, healing potions +25% health; drinks +25% mana | no healer preset drinks or eats in a fight | n/a |
| 50+ dungeon enemies +10% damage, outdoor +20% | healing fights are raid encounters | n/a |
| Priest: Soulstone after Spirit of Redemption; Shaman: Windfury Totem AP | no heal | n/a |

## Checks

- Tests: go test -tags=with_db ./sim/druid/... ./sim/priest/... ./sim/shaman/...: 9 packages ok, none failing.
- No test pins Genesis on Tranquility (added under -10).
- Stale docs from the fix: docs/healing_druid.md:164 ("not Tranquility (not in its mask)") and :248.

## Findings

No new findings. Resolved: -18 (23e7db886). Open: -19 (Oath of Light still 5 min, holy_talents.go:114), -17 (Mana Well
MP5 scaling, camp_buffs.go has no EnergizeMP5), -11 (Riptide cost), -10 (missing tests).

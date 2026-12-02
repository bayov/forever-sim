# Healer mechanics, pass 38

- Master: 1a6cd9c6e (from 3523065f4). Run: 2026-12-02T18:51:57Z. Result: quiet.
- Client: 1.60.1.71139 (wago latest), unchanged.

## What changed

| Commit | Files | Healer effect |
|---|---|---|
| 8d1932fb5 Balance rework of hotfix push 114344 | sim/druid/{druid,forms,innervate,talents}.go, proto/druid.proto | None for healers. Proto renames keep field numbers (1 Starlight Wrath, 4 Moon and Stars, 15 Dreamstate). Restoration preset `05302001--5253005153113051` puts 0 in Dreamstate (Balance index 15) and both APLs Innervate self, so `registerDreamstateAura` is never reached (it registers only for an Innervate on someone else). Moon and Stars 2/2 in that preset now adds Starfire pushback only; Moonkin Form 10% and Eclipse Wrath crit are damage. |
| e59cadba3, d58f8852f/c52117249 | sim/paladin/soc.go, sim/shaman/windfury_weapon.go | None: Seal/Judgement of Command and Windfury Weapon weapon-proc and Windfury Totem rolls (melee damage). |
| b8a4afd7e, 061f80a0d | sim/shaman/{fire_totems,lightning_overload,items,shaman}.go | None: totem attacks and overload copies vs Revelation (damage), Totem of the Storm renamed Totem of the Maelstrom (272432, Lightning Bolt / Maelstrom Weapon). |
| others (core consumes one-elixir-per-stat, client spell attributes, Blood Fury, goldens) | sim/core/* (not watched) | Skimmed for heal/mana/regen: only Health elixir stacking changed; no heal, regen or healing engine change. |

## Dreamstate note (not a healer preset)

Dreamstate gives the druid 0.2/pt of Innervate's three parts (Spirit regen x4, Forever MP5 x4, while-casting regen as
`SpiritRegenRateCasting += share` where Innervate itself sets ForceFullSpiritRegen). It inherits the camp Mana Well MP5
scaling of open finding -17. The mechanic is owned by the mechanics auditor (mechanics-20261125-1); no healer preset takes it.

## Engine and spells

No heal, healing talent, healing engine or raid damage file changed; verdicts in `ref/healer_mechanics/verdicts.md` stand.

## Findings

No new findings. Open: -19 (Oath of Light 60 min), -18 (Genesis reaches Tranquility), -17 (Mana Well MP5 scaling),
-11 (Riptide cost), -10 (missing tests); none fixed in this range (holy_talents.go, healing.go untouched).

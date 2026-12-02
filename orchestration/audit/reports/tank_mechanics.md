# tank_mechanics pass 40 (2026-12-02, master 1a6cd9c6e)

Why due: 10 watched files changed since pass 39 (3523065f4): druid Balance rework (push 114344),
Seal of Command / Judgement of Command (paladin), Revelation and totem flags, Windfury Weapon vs
Windfury Totem, Totem of the Maelstrom rename (shaman). No sims run (gate: sims false).

## Get current

| Source | Result |
|---|---|
| Client build (`wago.py latest`) | 1.60.1.71139, unchanged |
| Blizzard hotfixes thread t/2403040 (JSON) | NEW post 17, 2026-12-01T21:58 ("WoW Forever Hotfixes - December 1"); read in full, tank lines below |
| `orchestration/update_ledger.md` since 3523065f4 | DRU-HF-04 (Balance talents) only; no tank row |
| master since 3523065f4 (not on the watched list) | 08ddfa19d applies the Dec 1 hotfix; 98574786e one-elixir-per-stat rule; 179fa0c93 melee haste reaches the swing in stat weights |

### December 1 hotfix, tank lines (tier 1, Blizzard notes)

| Line | Sim | Verdict |
|---|---|---|
| Stamina 15 health a point above 20 (players) | 08ddfa19d `addForeverStaminaHealth`; goldens move Health only | matches; tank sheet health and EH rise, tank objectives move (health reaches the objective, tank_warrior.md:217) |
| Healing potions +25% | 08ddfa19d `makeHealthConsumableMCD` | matches; no tank preset drinks one (Stoneshield / Mighty Rage / Major Mana) |
| Damage by enemies in 50+ dungeons +10% | not applied | n/a: the tank sims model raid bosses only (TASKS.md 2026-12-02) |
| Outdoor enemies +20% | not applied (leveling, TASKS.md) | n/a to tanks |
| Plated Armorfish no longer form-multiplied | food is BonusArmor 150, which the sim's bear form never scales | matches; no bear preset eats it (Smoked Desert Dumpling) |
| Windfury Totem now grants its attack power on the attack | sim already gives the AP on the extra swing (buffs.go:2263, user ruling 2026-11-15 "keep the AP") | the ruling now has tier 1 backing |
| Demoralizing Roar taps targets; Touch of the Grave not on CC'd targets | no effect on a boss fight | n/a |

## What changed (read in full)

| File | Change | Tank effect |
|---|---|---|
| sim/druid/talents.go, forms.go, druid.go, innervate.go | Starlight Wrath, Moon and Stars, Improved Starfire stun-only, Moonfury -> Dreamstate, Moonkin Form +10% Arcane/Nature, Eclipse Wrath crit | none: every bear request is `-50xx...-055` (0 Balance points); Moonfury removal touched only Arcane/Nature school multipliers, which bear threat doesn't use |
| sim/paladin/soc.go | Judgement of Command rolls weapon procs once (push 114399); seal hit rolls Windfury Totem | none: every Protection paladin request is Seal of Fury (primarySeal Fury), no Command |
| sim/shaman/fire_totems.go | Searing / Magma Totem attacks `SpellFlagCastFromTotem`: they neither roll nor spend Revelation | Warden Balanced wears Revelation (1248805) and drops Searing Totem 10438 in the last 60 s; its attacks no longer eat the buff, so Earth Shock keeps it (small gain, not measured). Source: user sighting 2026-10-05 and EV-0149 (tier 1.5). pvp.go's downtime check needs APL too, so totem attacks are unaffected there |
| sim/shaman/lightning_overload.go | overload copies roll Revelation | none: the Warden has no Lightning Overload |
| sim/shaman/windfury_weapon.go | imbue attacks roll no Windfury Totem (logs from Nov 17, EV-0008) | none: every Warden request uses Rockbiter |
| sim/shaman/items.go, shaman.go | 272432 renamed Totem of the Maelstrom | none: Wardens wear 22395 |

Also read (unwatched): 179fa0c93 moves stat-weight melee haste into the swing (Protection paladin golden weight 0 -> 0.69);
a weight-only change, no tank score moves. 98574786e: see the finding.

## Tests

No tank code path changed, so no new test gap. The Revelation totem exclusion is pinned by
sim/common/forever_revelation_test.go:166-167.

## Result

New: tank_mechanics-20261202-1 (low): Greater Fortitude is inert beside Elixir of the Phalanx under the
one-elixir-per-stat rule; all twelve tank requests still drink both and the docs still price it.
Open findings unchanged: 20261124-4, 20261124-3, 20261117-1 (user ruling), 20261108-1, 20261107-1.

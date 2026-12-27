# client_update pass 21 (2026-12-27, master b0fbf9381)

Builds: **1.60.1.71542** (Dec 18) and **1.60.1.71619** (Dec 22), plus the server hotfixes of December 16 to 23. The gate's
1.60.2.71567 is the PTR and is left out. Note for `.agents/skills/dps-report/state.json` `foreverClientBuild`: 1.60.1.71619 (it
says 71542).

## What was checked

- `table_summary.py 71427 71542`: Spell ~19, SpellEffect +16/~81, SpellAuraOptions -20, SpellMisc ~81, SpellPower ~4,
  SpellCooldowns ~4, TraitDefinitionEffectPoints +4, TraitNodeEntry ~1 (Iron Will 5 -> 3 ranks), ItemSparse +4/~337 (the
  Dec 14 item hotfixes, already in the item DB, 7da149bfb), SpellItemEnchantment ~1 (name only, HP +150), SpellReagents ~26.
- `table_summary.py 71542 71619`: SpellEffect +20/~159, SpellMisc ~91, SpellAuraOptions -13, SpellCooldowns ~4, ItemSparse ~2,
  SpellItemEnchantment and ChrRaces identical, Trait tables identical but one TraitDefinitionEffectPoints (Iron Will).
- `db2diff.py 71427 71542` (210 spells) and `db2diff.py 71542 71619` (268 spells): every class spell, item spell and set bonus
  read; the rest are boss and NPC spells (the Dec 16 raid cuts), Winter Veil, mounts, camping and resurrection flags.
- Sources: Blizzard's thread t/2403040 refused the JSON fetch as rate-limited twice. foreverchanges.pro's patch-notes feed
  (`/patch-notes/feed.xml`, 40 entries) gave every hotfix from Dec 16 to Dec 23 and quotes Blizzard's notes of Dec 16, 17, 18 and 21.
  71346 to 71427 was audited before (ledger "Build 1.60.1.71427 spell changes").

## What the two builds are

71542 writes the server hotfixes of Dec 1 to 17 into the client: the Dec 15 class tuning (warrior Mortal Strike 150%, Spearing
Strike, Enrage; paladin, priest and shaman heals, Mana Tide +25%), the Dec 11 Drain Life ranks, the Dec 14 items. 71619 writes the
Dec 18 to 22 hotfixes: the seven mage nukes +9 to 19%, Reckless Swings' 1.5 sec GCD, the consumables that lose spell power (Shadow
Oil, Frost Oil, Dragonbreath Chili, Arcane Infused Gem, Venomhide Poison), Sniper Shot's shared cooldown, Volley and Blizzard line
of sight, Eureka! on Arcane Wrath, Zulian Slice. Every number change a level 60 preset uses was already on master (b0fbf9381 and
492e8298f before it).

## DPS-relevant changes and their sim status (ledger section "Builds 1.60.1.71542 ... and 1.60.1.71619")

| Row | Change | Status |
|---|---|---|
| MAGE-71619-01 | Fire and Arcane nukes +9 to 19% (Dec 22) | landed (492e8298f, matches the 71619 rows) |
| WAR-71619-01 | Reckless Swings GCD 1.5 sec (Dec 22) | landed |
| WAR-71542-01 | Dec 15 warrior tuning in the client | landed (`ForeverDec15Tuning`) |
| SHR-71619-09 | Shadow Oil, Frost Oil, Dragonbreath Chili no spell power | landed |
| SHR-71542-01 | Touch of the Grave 4% | landed |
| SHR-71542-02..04 | Legwraps of Gathering Flame, Loop of Lingering Echoes, Storm Shot | landed (db and procs) |
| WL-71542-01, SHA-71542-01, HUN-71619-01 | Drain Life ranks, Mana Tide 363, Sniper Shot category | landed / no change needed |
| HUN-HF-22 | Tier 1 4P AP vs. Beasts also ranged AP (Dec 17) | missing, client_update-20261227-1 (low) |
| SHR-HF-55 | Pets share the master's creature-type AP and SP (Dec 23) | missing, client_update-20261227-2 (low) |

Neither new finding moves a report number: the requests have no creature type, and the race tables' Beast column moves every
race alike. Not sized with a sim for that reason.

## Open findings checked against master

Resolved: 20261209-1 (pet autos 0.83, 2ceb89b47), 20261209-4 (Touch of the Grave 0.04, 2ceb89b47), 20261126-2 (demon crit from
the warlock's spell crit, 5d35304c4), 20261117-2 (Heroic Strike and Cleave spend a Flurry charge, user ruling 2026-11-22),
20261030-4 (Fengus' Ferocity live, 115 spell power on master). Updated: 20261209-3 (the clients still have the Dec 7 Summon Hawk
rows; no number for the revert), 20261117-4 (Darkspear Signet fixed in the db; Weakness Analyzer and Serenity Field not).
Still open as before: 20261209-2, 20261120-1, 20261117-1, 20261110-2, 20261105-1, 20261030-2.

## Not done

- Blizzard's own thread (rate-limited); foreverchanges' quotes stand in for it. A later pass can diff the thread for any note
  foreverchanges left out.
- wago.tools hotfix rows after pushes 115234 and 115238 were not fetched (the Dec 23 pet scaling effects carry no amount anyway).

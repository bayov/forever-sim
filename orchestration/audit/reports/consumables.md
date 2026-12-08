# Consumables pass 137, master a557c7f2e

Result: quiet. Last audited master 27934e88d; wago latest build 1.60.1.71309 (unchanged). 42 commits, 19 watched files moved.

Checked:
- Strength slot: Elixir of Ferocity replaced by Juju Power (one-elixir-per-stat rule, fairness-20261207-4) in presets.ts and mksettings for warrior, Ret, hunter (3 consumes), rogue, enhancement and feral. Both sides match; Juju Power sits beside Mongoose/Cunning, no second +2% crit elixir.
- Goblin Land Mine added (warrior, Ret, every rogue build incl. Mutilate and Combat Swords; P1SapperOnlyConsumes removed with no leftover references); ranged hunters take the Goblin Sapper. presets.ts and mksettings agree.
- sim/core/consumes.go: Shadow Oil and Dragonbreath Chili coefficient comments, chili and Judgement of Wisdom skip item-proc hits under Forever (SpellFlagItemProcHit), Juju Flurry gate, rage potions need a rage bar. enchant_effects.go: Crusader aura delayed one batch window. No buff, debuff or enchant value changed; nothing to check against the client.
- scan.sh: banned list only the known Phase 0 2544 / 1248805 hits (finding 20261205-1); no Revelation outside shamans in non-Phase-0 sets, no non-synthetic trinkets, no double crit elixir. Counts: Sunder on, default MobTypeUnknown, raid totems as ruled. The minor-armor exclusive-effect count prints 3 (Curse of Recklessness plus two Faerie Fire registrations), debuffs.go diff did not touch them.

Open findings unchanged: 20261206-1 (rogue poison order in mksettings), 20261205-2, 20261205-1.

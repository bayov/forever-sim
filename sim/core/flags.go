package core

import "fmt"

type ProcMask uint32

// Returns whether there is any overlap between the given masks.
func (pm ProcMask) Matches(other ProcMask) bool {
	return (pm & other) != 0
}

// Actual Blizzard flag values:
// 1  1        = Triggered by script
// 2  2        = Triggers on kill
// 3  4        = Melee auto attack
// 4  8        = On take melee auto attack
// 5  16       = Melee special attack / melee damage
// 6  32       = On take melee special attack
// 7  64       = Ranged auto attack
// 8  128      = On take ranged auto attack
// 9  256      = Ranged special attack / ranged damage
// 10 512      = On take ranged special attack
// 11 1024     = ???? On use combo points? Shapeshift? Change stance? Gain buff? Some rogue stuff
// 12 2048     = ???? Rogue related? Script?
// 13 4096     = ???? Stealth related? Script? On gain/lose stealth? Also possibly on stance change
// 14 8192     = On spell hit on you
// 15 16384    = Cast heal
// 16 32768    = On get healed
// 17 65536    = Deal spell damage
// 18 131072   = On take spell damage
// 19 262144   = Deal periodic damage
// 20 524288   = On take periodic damage
// 21 1048576  = On take any damage
// 22 2097152  = On Apply debuff
// 23 4194304  = ???? On have debuff applied to you? really bizarre mask
// 24 8388608  = On offhand attack
// 25 16777216 = What the fuck?

// Single-bit masks. These don't need to match Blizzard's values.
const (
	// Default value is invalid, to force authors to think about proc masks.
	ProcMaskUnknown ProcMask = 0

	ProcMaskEmpty ProcMask = 1 << iota
	ProcMaskMeleeMHAuto
	ProcMaskMeleeOHAuto
	ProcMaskMeleeMHSpecial
	ProcMaskMeleeOHSpecial
	ProcMaskRangedAuto
	ProcMaskRangedSpecial
	ProcMaskSpellDamage
	ProcMaskSpellHealing
	ProcMaskSpellProc       // Special mask for Spell procs that can trigger things (Can be used together with damage proc mask or alone)
	ProcMaskMeleeProc       // Special mask for Melee procs that can trigger things (Can be used together with damage proc mask or alone)
	ProcMaskSpellDamageProc // Mask for procs triggering from spell damage procs like FT weapon and rogue poisons
	ProcMaskMeleeDamageProc // Mask for procs (e.g.  War Rune / Focuessed Attacks) triggering from melee damage procs

)

const (
	ProcMaskMeleeMH = ProcMaskMeleeMHAuto | ProcMaskMeleeMHSpecial
	ProcMaskMeleeOH = ProcMaskMeleeOHAuto | ProcMaskMeleeOHSpecial
	// Equivalent to in-game mask of 4.
	ProcMaskMeleeWhiteHit = ProcMaskMeleeMHAuto | ProcMaskMeleeOHAuto
	// Equivalent to in-game mask of 68.
	ProcMaskWhiteHit = ProcMaskMeleeMHAuto | ProcMaskMeleeOHAuto | ProcMaskRangedAuto
	// Equivalent to in-game mask of 16.
	ProcMaskMeleeSpecial = ProcMaskMeleeMHSpecial | ProcMaskMeleeOHSpecial
	// Equivalent to in-game mask of 272.
	ProcMaskMeleeOrRangedSpecial = ProcMaskMeleeSpecial | ProcMaskRangedSpecial
	// Equivalent to in-game mask of 20.
	ProcMaskMelee = ProcMaskMeleeWhiteHit | ProcMaskMeleeSpecial
	// Equivalent to in-game mask of 320.
	ProcMaskRanged = ProcMaskRangedAuto | ProcMaskRangedSpecial
	// Equivalent to in-game mask of 340.
	ProcMaskMeleeOrRanged = ProcMaskMelee | ProcMaskRanged

	ProcMaskDirect = ProcMaskMelee | ProcMaskRanged | ProcMaskSpellDamage

	ProcMaskSpecial = ProcMaskMeleeOrRangedSpecial | ProcMaskSpellDamage

	ProcMaskMeleeOrMeleeProc = ProcMaskMelee | ProcMaskMeleeProc
	ProcMaskSpellOrSpellProc = ProcMaskSpellDamage | ProcMaskSpellProc

	ProcMaskProc       = ProcMaskSpellProc | ProcMaskMeleeProc
	ProcMaskDamageProc = ProcMaskSpellDamageProc | ProcMaskMeleeDamageProc // Mask for Fiery Weapon and Blazefury Medalion that trigger melee and spell procs
)

// Possible outcomes of any hit/damage roll.
type HitOutcome uint16

// Returns whether there is any overlap between the given masks.
func (ho HitOutcome) Matches(other HitOutcome) bool {
	return (ho & other) != 0
}

// Single-bit outcomes.
const (
	OutcomeEmpty HitOutcome = 0

	// These bits are set by the hit roll
	OutcomeMiss HitOutcome = 1 << iota
	OutcomeHit
	OutcomeDodge
	OutcomeGlance
	OutcomeParry
	OutcomeBlock

	// These bits are set by the crit and damage rolls.
	OutcomeCrit
	OutcomeCrush

	OutcomePartial1_4 // 1/4 of the spell was resisted.
	OutcomePartial2_4 // 2/4 of the spell was resisted.
	OutcomePartial3_4 // 3/4 of the spell was resisted.

	// Forever resists in 10% steps. These four bits hold the resisted tenths, 1 to 10, as a number.
	OutcomePartialTenths1
	OutcomePartialTenths2
	OutcomePartialTenths4
	OutcomePartialTenths8
)

const (
	OutcomePartialTenths = OutcomePartialTenths1 | OutcomePartialTenths2 | OutcomePartialTenths4 | OutcomePartialTenths8
	OutcomePartial       = OutcomePartial1_4 | OutcomePartial2_4 | OutcomePartial3_4 | OutcomePartialTenths
	OutcomeLanded        = OutcomeHit | OutcomeCrit | OutcomeCrush | OutcomeGlance | OutcomeBlock
)

func (ho HitOutcome) String() string {
	if ho.Matches(OutcomeMiss) {
		return "Miss"
	} else if ho.Matches(OutcomeDodge) {
		return "Dodge"
	} else if ho.Matches(OutcomeParry) {
		return "Parry"
	} else if ho.Matches(OutcomeGlance) {
		return "Glance" + ho.PartialResistString()
	} else if ho.Matches(OutcomeBlock) && ho.Matches(OutcomeCrit) {
		return "BlockedCrit"
	} else if ho.Matches(OutcomeBlock) {
		return "Block"
	} else if ho.Matches(OutcomeCrit) {
		return "Crit" + ho.PartialResistString()
	} else if ho.Matches(OutcomeHit) {
		return "Hit" + ho.PartialResistString()
	} else if ho.Matches(OutcomeCrush) {
		return "Crush"
	} else {
		return "Empty"
	}
}

// partialResistOutcome is the outcome of a Forever resist of the given tenths of the damage.
func partialResistOutcome(tenths int) HitOutcome {
	return HitOutcome(tenths) * OutcomePartialTenths1
}

// ResistedTenths is how many tenths of the damage a Forever resist took, 0 for none.
func (ho HitOutcome) ResistedTenths() int {
	return int((ho & OutcomePartialTenths) / OutcomePartialTenths1)
}

func (ho HitOutcome) PartialResistString() string {
	if tenths := ho.ResistedTenths(); tenths > 0 {
		return fmt.Sprintf(" (%d%% Resist)", 10*tenths)
	} else if ho.Matches(OutcomePartial1_4) {
		return " (25% Resist)"
	} else if ho.Matches(OutcomePartial2_4) {
		return " (50% Resist)"
	} else if ho.Matches(OutcomePartial3_4) {
		return " (75% Resist)"
	} else {
		return ""
	}
}

// Other flags
type SpellFlag uint64

// Returns whether there is any overlap between the given masks.
func (se SpellFlag) Matches(other SpellFlag) bool {
	return (se & other) != 0
}

const (
	SpellFlagNone                    SpellFlag = 0
	SpellFlagIgnoreResists           SpellFlag = 1 << iota // skip spell resist/armor
	SpellFlagIgnoreTargetModifiers                         // skip target damage modifiers
	SpellFlagIgnoreAttackerModifiers                       // skip attacker damage modifiers
	SpellFlagBinary                                        // Resisted in full on its hit roll instead of in part, and fully blocked. Under Forever one that lands takes no partial resist, though Spell Piercing beyond the resistance still rolls its bonus (EV-0142).
	SpellFlagChanneled                                     // Spell is channeled
	SpellFlagDisease                                       // Spell is categorized as disease
	SpellFlagPoison                                        // Spell is categorized as poison
	SpellFlagHelpful                                       // For healing spells / buffs.
	SpellFlagMeleeMetrics                                  // Marks a spell as a melee ability for metrics.
	SpellFlagNoOnCastComplete                              // Disables the OnCastComplete callback.
	SpellFlagNoMetrics                                     // Disables metrics for a spell.
	SpellFlagNoLogs                                        // Disables logs for a spell.
	SpellFlagAPL                                           // Indicates this spell can be used from an APL rotation.
	SpellFlagMCD                                           // Indicates this spell is a MajorCooldown.
	SpellFlagNoOnDamageDealt                               // Disables OnSpellHitDealt and OnPeriodicDamageDealt aura callbacks for this spell.
	SpellFlagPrepullOnly                                   // Indicates this spell should only be used during prepull. Not enforced, just a signal for the APL UI.
	SpellFlagEncounterOnly                                 // Indicates this spell should only be used during the encounter (not prepull). Not enforced, just a signal for the APL UI.
	SpellFlagPotion                                        // Indicates this spell is a potion spell.
	SpellFlagOffensiveEquipment                            // Indicates this spell is an offensive equippable item activation spell
	SpellFlagDefensiveEquipment                            // Indicates this spell a defensive equippable item activation spell
	SpellFlagResetAttackSwing                              // Indicates this spell resets the melee swing timer.
	SpellFlagCastTimeNoGCD                                 // Indicates this spell is off the GCD (e.g. hunter's Auto Shot)
	SpellFlagPureDot                                       // Indicates this spell is a dot with no initial damage component
	SpellFlagPassiveSpell                                  // Indicates this spell is applied/cast as a result of another spell
	SpellFlagSuppressWeaponProcs                           // Indicates this spell cannot proc weapon chance on hits or enchants
	SpellFlagSuppressEquipProcs                            // Indicates this spell cannot proc Equip procs
	SpellFlagBatchStopAttackMacro                          // Indicates this spell is being cast in a Macro with a stopattack following it
	SpellFlagNotAProc                                      // Indicates the proc is not treated as a proc (Seal of Command)
	SpellFlagNoPeriodicCrit                                // Indicates this spell's periodic damage can never crit, even under rulesets where dots normally can
	SpellFlagCastFromTotem                                 // Indicates this spell goes off from a totem, not the caster (Forever's Fire Nova), so effects on the caster's next spell cast skip it
	SpellFlagCastWhileCasting                              // Indicates this spell can go off while the caster is casting another (Forever's Auto Shot)
	SpellFlagFullResistanceTicks                           // Under Forever its ticks meet the target's full resistance and take the Spell Piercing bonus, where other ticks, a channel's included, meet a tenth and take none (Insect Swarm, Mind Flay, Starshards, Devouring Plague, Pyroblast's and Frostfire Bolt's DoTs; EV-0142, EV-0092)
	SpellFlagNoPartialResist                               // Under Forever its hits never lose damage to a partial resist or gain the Spell Penetration bonus (damage shields)
	SpellFlagKeepsSwingTimer                               // Under Forever completing its cast leaves the melee swing timer running: the client's Do Not Reset Combat Timers (Attributes[2] 0x20000)
	SpellFlagNoProcs                                       // Activates no ProcTrigger on its casts, and its hits and ticks reach none of the caster's OnSpellHitDealt or OnPeriodicDamageDealt listeners, raw talent auras included (Forever's Volley, Blizzard hotfix 2026-11-11). Under Forever RegisterSpell sets it on every spell whose client row has Suppress Caster Procs (Attributes[3] 0x10000), such as Warblade of Caer Darrow's on-hit spell (EV-0165); see client_spell_attributes.go
	SpellFlagNoWindfuryTotem                               // Under Forever its main hand melee hits don't roll Windfury Totem: an on-hit proc, not a melee ability (Seal of Righteousness and Seal of Fury's procs; Seal of Command's rolls it, EV-0008), a shield strike (a Shieldsworn Holy Strike), or Windfury Weapon's attacks (since Nov 17, the user's logs and EV-0008)
	SpellFlagNoSpellPiercing                               // Under Forever the caster's Spell Piercing does not reach its hits (Searing and Magma Totem's attacks, EV-0142)
	SpellFlagBinaryPartialResist                           // Under Forever a binary spell with this flag still rolls a partial resist when it lands (Earth Shock, on the user's beta log; EV-0142 has none).
	SpellFlagRollsWeaponProcsTwice                         // Its landed hit rolls each weapon proc and combat enchant twice (Forever's Judgement of Command until hotfix push 114399, EV-0155; no spell now); see WeaponProcRolls
	SpellFlagRollsWindfuryTotem                            // Under Forever its landed hit rolls Windfury Totem though it strikes with the off hand (a rogue's Shank, EV-0155); see windfuryTotemRollsOnForever
	SpellFlagOverload                                      // A free copy of a spell its caster cast (Lightning Overload): a proc to most listeners, but its hits roll Revelation like the spell's own (EV-0149)
	SpellFlagAbility                                       // Under Forever its client row marks it an ability (SpellMisc Attributes[0] 0x10), set by RegisterSpell (client_spell_attributes.go): a cast of it rolls no Crusader's Wrath or The Furious Storm though it costs mana (Templar's Bulwark, EV-0144: 0 of 1,031)
	SpellFlagItemProcHit                                   // An item's or enchant's chance on hit strike (Brain Hacker's 17148, The Blackrock Slicer's Wound 17407). Under Forever, as for wowsims/forever's SpellFlagProc hits, it sets off nothing that a proc can't: no Judgement of Wisdom mana (the user's logs, settled 2026-12-07) and no Dragonbreath Chili (assumed 2026-12-07; the logs lean to it since 2026-12-23, notes.md)
	SpellFlagArmoredTicks                                  // Its physical ticks go through the target's armor, where other physical ticks (bleeds) ignore it. Under Forever a boss's physical damage over time does (Encounter.raid_damage, registerRaidDamage): the logs' Boiling Scream ticks on the raid kept 0.70 of their unmitigated amount, as its hits kept 0.69, and on armored tanks 0.30 (tools/encounters/logs/forever_hyjal_*.json, docs/tank_sim.md Hyjal Summit)
	SpellFlagBinaryPartialTicks                            // Under Forever a binary spell whose ticks still meet a tenth of the resistance as a partial resist roll, where a binary spell's ticks otherwise take none: binary is its direct hit's (Flamestrike, whose ground ticks are the area trigger's own spells; user ruling 2026-12-22)

	SpellFlagNoDragonbreathChili // Under Forever its landed melee hits don't roll Dragonbreath Chili: a proc hit, which the chili's aura (no Can Proc From Procs) doesn't hear (the Seal of Righteousness and Seal of Fury procs; user rulings 2026-12-23, Forever's Warcraft Logs: Seal of Righteousness 0 of 319 eligible hits against 10 of 337 Seal of Command hits, Seal of Fury 0 of 2,931 hits from 48 paladins where 45 to 90 were due, timing-isolated)

	SpellFlagMagicGCD // Under Forever its GCD is hasted as a spell's though the sim gives its cast no school: a magic spell in the client (a non-physical school, no melee or ranged damage class) that only applies a buff or an effect, such as Water Shield, Hunter's Mark or Innervate (see hasSpellGCD; user ruling 2026-12-23, Forever's Warcraft Logs)

	SpellFlagNoTouchOfTheGrave // Under Forever its hits roll no Touch of the Grave though they are direct spell damage: Holy Shield's block damage (user ruling 2026-12-25, Forever's Warcraft Logs: 0 drains after 1,120 lone block hits of 25 Undead paladins with the cooldown ready, where their other hits drain about 20%; registerTouchOfTheGrave), and Seal of Fury's and Seal of Righteousness's hits (user ruling 2027-01-01)

	// Used to let agents categorize their spells.
	SpellFlagAgentReserved1
	SpellFlagAgentReserved2
	SpellFlagAgentReserved3
	SpellFlagAgentReserved4
	SpellFlagAgentReserved5

	SpellFlagIgnoreModifiers = SpellFlagIgnoreAttackerModifiers | SpellFlagIgnoreTargetModifiers
)

/*
outcome roll hit/miss/crit/glance (assigns Outcome mask) -> If Hit, Crit Roll -> damage (applies metrics) -> trigger proc

So in TBC it looks like they just gave it the cannot miss flag even though they also switched its defense type to physical (??)
the damage type is holy, which ignores armor and as it is magic so it can be partially resisted (due to level resistance).
however it also gains the physical bit mask as I explain in a post above

so there is no hit roll, there is a melee crit roll, a spell damage roll, and melee "on hit"

ok so I did some more testing on this.
Judgement of Blood correctly gets the "always hit" (aka cannot miss flag applied to it) --
its only mitigation events are partial resists at the correct rates
however Judgement of Command is broken. even though it has the "always hit" flag it seems to
be ignored because it is procced by an intermediary dummy spell which does not have the "cannot miss" flag applied to it lmao.
for some god forsaken reason Judgement of Command is ALSO a dummy which then casts the correct Judgement of Command
which deals damage, and this dummy can miss, lmao
I got ~16.4% resists in about almost 96 casts which suggests it uses the spell hit check,
which makes sense because its defensetype is set to 1, Magic

arcane shot - ranged hit, spell dmg, procs special ranged
	OutcomeRollRanged, School Arcane, ProcMask - RangedSpecial

judgement of blood - physical hit/crit, spell damage, "cannot miss", procs special melee and ranged
	Damage is (weapon damage + spell power)*0.7*(bonus holy damage against target)+flat bonus damage
	OtherFlagCannotMiss, OutcomeRollSpecial, School Holy (base damage = weapon damage range), Multiplier 70%

judgement of command - spell hit, melee crit, spell damage, procs special melee and ranged
	OutcomeRollSpell, School Holy


moonfire - spell hit, spell dmg, dot dmg, procs spell hit
stormstrike - melee hit, melee dmg, procs special melee
rupture -

wotlk
shadowflame - requires each 'effect' to have its own school.
*/

// WeaponProcRolls is how many times a weapon's chance-on-hit proc or a combat enchant rolls on a
// landed hit of spell: twice for a spell flagged SpellFlagRollsWeaponProcsTwice, once otherwise.
// Forever's Judgement of Command used it: its dummy landed on the melee table before its damage,
// and each landing rolled the weapon procs (1.85 times one roll's procs over 17,148 units, still
// 1.75 after hotfix push 114313). Hotfix push 114399 (2026-11-25) set Suppress Weapon Procs on the
// dummies, and it reads one roll since (0.91, 45 wearers; wowsims/forever EV-0155), so no spell
// carries the flag now.
func WeaponProcRolls(spell *Spell) int {
	if spell.Flags.Matches(SpellFlagRollsWeaponProcsTwice) {
		return 2
	}
	return 1
}

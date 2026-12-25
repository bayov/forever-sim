package paladin

import (
	"strconv"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/stats"
)

var HolyShieldValues = []struct {
	level    int32
	spellID  int32
	procID   int32
	manaCost float64
	damage   float64
	// foreverDamage is the block damage under Forever since Dec 7 (Blizzard 2026-12-04 class
	// tuning, t/2438971: "reduced by approximately 18%"; hotfix push 114696, 1.60.1.71309+hf).
	foreverDamage float64
}{
	// Forever: the block bonus is 30% (the 69876 beta client had 20%, build 70245 is back at
	// Classic's 30%). The launch realms' October 30 hotfix (1.60.1.70707+hf) moved every rank down:
	// a new rank 1 at level 30 for 100 mana and 75 a block (20925), and the old ranks 1 and 2 at 40
	// and 50 (20927: 150 mana, 110; 20928: 195 mana, 153). Before it the ranks were at 40 / 50 / 60
	// for 150 / 195 / 240 mana and 110 / 153 / 221 a block (Classic 65 / 95 / 130). The talent no
	// longer needs Templar's Bulwark (tree data). The hotfix also added a rank 4 at 60
	// (1239570: 240 mana, 221 a block, 8% of spell power, 30% block, 4 charges, 10 sec on the
	// same 10 sec category cooldown; client 70753 has the row). Its block damage has no spell of
	// its own (effect 1 is aura 43, the aura deals it), so the sim tags the aura's ID for it.
	{level: 30, spellID: 20925, procID: 20955, manaCost: 100, damage: 75, foreverDamage: 62},
	{level: 40, spellID: 20927, procID: 20956, manaCost: 150, damage: 110, foreverDamage: 90},
	{level: 50, spellID: 20928, procID: 20957, manaCost: 195, damage: 153, foreverDamage: 125},
	{level: 60, spellID: 1239570, procID: 0, manaCost: 240, damage: 221, foreverDamage: 181},
}

// HolyShieldForeverCoefficient is the block damage's share of spell power under Forever since Dec 7
// (0.08 -> 0.065, hotfix push 114696).
const HolyShieldForeverCoefficient = 0.065

var HolyShieldLevel = [...]int{0, 30, 40, 50, 60}
var HolyShieldSpellId = [...]int32{0, 20925, 20927, 20928, 1239570}

func (paladin *Paladin) registerHolyShield() {
	if !paladin.Talents.HolyShield {
		return
	}

	numCharges := int32(4)
	blockBonus := 30.0 * core.BlockRatingPerBlockChance
	// Steadfast Libram's 30% block value while Holy Shield is up, added to the other block value
	// percents as Shield Specialization's is (both aura 272).
	steadfast := core.TernaryFloat64(paladin.Ranged().ID == SteadfastLibram, 0.3, 0)
	// The ranks share one category cooldown (931).
	cdTimer := paladin.NewTimer()

	// Under Forever the block damage rolls ordinary spell hit and never crits (user ruling
	// 2026-12-25, Forever's Warcraft Logs: 0 crits in 8,831 Warcraft Logs and 14,571 raw log block
	// hits; full resists 9.4% at target level 63, 157 of 1,670, 1.3% at 62 and about none at 61 or
	// lower, as the same players' Retribution Aura's 10.0% at 63). wowsims/forever has it the same.
	// It was a spell crit roll that couldn't miss, which Classic keeps.
	blockOutcome := func(spell *core.Spell) core.OutcomeApplier {
		if paladin.Env.IsForever() {
			return spell.OutcomeMagicHit
		}
		return spell.OutcomeMagicCrit
	}

	for i, values := range HolyShieldValues {
		rank := i + 1
		level := values.level
		spellID := values.spellID
		procID := values.procID
		manaCost := values.manaCost
		damage := values.damage
		if paladin.Env.IsForever() {
			damage = values.foreverDamage
		}

		if paladin.Level < level {
			break
		}

		procActionID := core.ActionID{SpellID: procID}
		if procID == 0 {
			procActionID = core.ActionID{SpellID: spellID, Tag: 1}
		}
		paladin.holyShieldProc[i] = paladin.RegisterSpell(core.SpellConfig{
			ActionID:    procActionID,
			SpellCode:   SpellCode_PaladinHolyShieldProc,
			SpellSchool: core.SpellSchoolHoly,
			DefenseType: core.DefenseTypeMagic,
			ProcMask:    core.ProcMaskSpellDamage,
			// It sets off no Touch of the Grave (user ruling 2026-12-25, Forever's Warcraft Logs: 0
			// drains after 1,120 lone, ready block hits of 25 Undead paladins). wowsims/forever gives
			// it ProcMaskEmpty, which would also silence the spell damage item procs it sets off here.
			Flags: core.SpellFlagNoTouchOfTheGrave,

			RequiredLevel: int(level),
			Rank:          rank,

			DamageMultiplier: 1,
			ThreatMultiplier: 1.2,
			// Forever's rows give the damage 6.5% of spell power since Dec 7 (hotfix push 114696,
			// 20925, 20927, 20928 and 1239570 effect 1; 8% before, Classic's 5%).
			BonusCoefficient: core.TernaryFloat64(paladin.Env.IsForever(), HolyShieldForeverCoefficient, 0.05),

			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, damage, blockOutcome(spell))
			},
		})
		paladin.holyShieldDamage[i] = damage

		paladin.holyShieldAura[i] = paladin.RegisterAura(core.Aura{
			Label:     "Holy Shield" + paladin.Label + strconv.Itoa(rank),
			ActionID:  core.ActionID{SpellID: spellID},
			Duration:  time.Second * 10,
			MaxStacks: numCharges,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.SetStacks(sim, numCharges)
				paladin.AddStatDynamic(sim, stats.Block, blockBonus)
				paladin.PseudoStats.BlockValueMultiplier += steadfast
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				paladin.AddStatDynamic(sim, stats.Block, -blockBonus)
				paladin.PseudoStats.BlockValueMultiplier -= steadfast
			},
			OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if result.DidBlock() {
					paladin.holyShieldProc[i].Cast(sim, spell.Unit)
					aura.RemoveStack(sim)
				}
			},
		})

		paladin.RegisterSpell(core.SpellConfig{
			ActionID:      core.ActionID{SpellID: spellID},
			SpellCode:     SpellCode_PaladinHolyShield,
			Flags:         core.SpellFlagAPL | core.SpellFlagMagicGCD, // Holy in the client: a spell's hasted GCD
			RequiredLevel: int(level),
			Rank:          rank,
			ManaCost: core.ManaCostOptions{
				FlatCost:   manaCost,
				Multiplier: paladin.benediction(),
			},
			Cast: core.CastConfig{
				DefaultCast: core.Cast{
					GCD: core.GCDDefault,
				},
				CD: core.Cooldown{
					Timer:    cdTimer,
					Duration: time.Second * 10,
				},
			},
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				// One Holy Shield at a time: a rank replaces another's.
				for j, other := range paladin.holyShieldAura {
					if j != i && other != nil {
						other.Deactivate(sim)
					}
				}
				paladin.holyShieldAura[i].Activate(sim)
			},
		})
	}

	if paladin.Talents.Shieldsworn {
		paladin.registerShieldswornStrike()
	}
}

// registerShieldswornStrike is the hit a Shieldsworn Holy Strike deals with an active Holy Shield
// (holy_strike.go, shieldswornStrike): spell 456544, a spell of its own (Holy, magic defense,
// Holy Shield's 6.5% of spell power, no base points, so the active rank's damage). Unlike the block
// damage it rolls spell hit and crit (user ruling 2026-12-25, Forever's Warcraft Logs: 17.2% crits
// at 1.5 times, near the same players' melee and Holy Strike crit, 10.7% misses at target level 63,
// no dodges or parries). wowsims/forever has it the same. It was the block damage spell before,
// a crit roll that couldn't miss.
func (paladin *Paladin) registerShieldswornStrike() {
	paladin.shieldswornStrikeSpell = paladin.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 456544},
		SpellCode:   SpellCode_PaladinHolyShieldProc,
		SpellSchool: core.SpellSchoolHoly,
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamage,

		DamageMultiplier: 1,
		ThreatMultiplier: 1.2,
		BonusCoefficient: core.TernaryFloat64(paladin.Env.IsForever(), HolyShieldForeverCoefficient, 0.05),

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, paladin.shieldswornStrikeDamage, spell.OutcomeMagicHitAndCrit)
		},
	})
}

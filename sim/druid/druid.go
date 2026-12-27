package druid

import (
	"time"

	"github.com/wowsims/classic/sim/common/guardians"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

const (
	SpellFlagOmen    = core.SpellFlagAgentReserved1
	SpellFlagBuilder = core.SpellFlagAgentReserved2
)

var TalentTreeSizes = [3]int{16, 20, 16}

const (
	SpellCode_DruidNone int32 = iota

	SpellCode_DruidClaw
	SpellCode_DruidFaerieFire
	SpellCode_DruidFaerieFireFeral
	SpellCode_DruidFerociousBite
	SpellCode_DruidInsectSwarm
	SpellCode_DruidMoonfire
	SpellCode_DruidRake
	SpellCode_DruidRavage
	SpellCode_DruidRip
	SpellCode_DruidShiftingPower
	SpellCode_DruidShred
	SpellCode_DruidStarfire
	SpellCode_DruidWrath
)

type Druid struct {
	core.Character
	SelfBuffs
	DruidHealing

	Talents *proto.DruidTalents

	DruidSpells []*DruidSpell

	StartingForm DruidForm

	// Item bonuses that make Insect Swarm last longer, the Grovekeeper Eclipse 5 piece.
	InsectSwarmBonusDuration time.Duration
	RipBonusTicks            int32
	// The Energy Shifting Power gives.
	ShiftingPowerEnergy float64

	RebirthTiming     float64
	BleedsActive      int
	AssumeBleedActive bool

	ReplaceBearMHFunc core.ReplaceMHSwing

	Barkskin             *DruidSpell
	Bash                 *DruidSpell
	DemoralizingRoar     *DruidSpell
	Enrage               *DruidSpell
	FaerieFire           *DruidSpell
	FerociousBite        *DruidSpell
	ForceOfNature        *DruidSpell
	FrenziedRegeneration *DruidSpell
	GiftOfTheWild        *DruidSpell
	Hurricane            []*DruidSpell
	Innervate            *DruidSpell
	InsectSwarm          []*DruidSpell
	Lacerate             *DruidSpell
	PrimalBite           *DruidSpell
	Languish             *DruidSpell
	Maul                 *DruidSpell
	MaulQueueSpell       *DruidSpell
	Moonfire             []*DruidSpell
	Prowl                *DruidSpell
	Rebirth              *DruidSpell
	Rake                 *DruidSpell
	Ravage               *DruidSpell
	Rip                  *DruidSpell
	ShiftingPower        *DruidSpell
	Shred                *DruidSpell
	Claw                 *DruidSpell
	Starfire             []*DruidSpell
	SwipeBear            *DruidSpell
	TigersFury           *DruidSpell
	Wrath                []*DruidSpell

	BearForm    *DruidSpell
	CatForm     *DruidSpell
	MoonkinForm *DruidSpell

	BarkskinAura             *core.Aura
	BearFormAura             *core.Aura
	CatFormAura              *core.Aura
	ClearcastingAura         *core.Aura
	EclipseAura              *core.Aura
	DemoralizingRoarAuras    core.AuraArray
	DreamstateAura           *core.Aura
	EnrageAura               *core.Aura
	FaerieFireAuras          core.AuraArray
	FrenziedRegenerationAura *core.Aura
	FurorAura                *core.Aura
	PoisedAura               *core.Aura
	InsectSwarmAuras         core.AuraArray
	MaulQueueAura            *core.Aura
	MoonkinFormAura          *core.Aura
	NaturesGraceProcAura     *core.Aura
	PredatoryInstinctsAura   *core.Aura
	ProwlAura                *core.Aura
	TigersFuryAura           *core.Aura

	BleedCategories core.ExclusiveCategoryArray

	form         DruidForm
	disabledMCDs []*core.MajorCooldown

	// The flat damage weapon enchants and stones add to each cat swing (GetCatWeapon).
	catFlatWeaponDamage float64

	// Omen of Clarity's 10 sec cooldown.
	omenICD core.Cooldown

	// The bear's idols (items.go): Enraged Idol's extra Rage an Enrage tick, Idol of the Ursine Twins.
	enrageTickBonus float64
	ursineTwins     bool

	// Furor gives back part of the Energy we left Cat Form with.
	lastCatEnergy float64
	leftCatAt     time.Duration
}

type SelfBuffs struct {
	InnervateTarget *proto.UnitReference
}

func (druid *Druid) GetCharacter() *core.Character {
	return &druid.Character
}

func (druid *Druid) AddRaidBuffs(raidBuffs *proto.RaidBuffs) {
	// TODO: These should really be aura attached to the actual forms
	if druid.InForm(Moonkin) && druid.Talents.MoonkinForm {
		raidBuffs.MoonkinAura = true
	}

	if druid.InForm(Cat|Bear) && druid.Talents.LeaderOfThePack {
		raidBuffs.LeaderOfThePack = true
	}
}

func (druid *Druid) RegisterSpell(formMask DruidForm, config core.SpellConfig) *DruidSpell {
	prev := config.ExtraCastCondition
	prevModify := config.Cast.ModifyCast

	ds := &DruidSpell{FormMask: formMask}
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		// Check if we're in allowed form to cast
		// Allow 'humanoid' auto unshift casts
		if (ds.FormMask != Any && !druid.InForm(ds.FormMask)) && !ds.FormMask.Matches(Humanoid) {
			if sim.Log != nil {
				sim.Log("Failed cast to spell %s, wrong form", ds.ActionID)
			}
			return false
		}
		return prev == nil || prev(sim, target)
	}
	config.Cast.ModifyCast = func(sim *core.Simulation, s *core.Spell, c *core.Cast) {
		if !druid.InForm(ds.FormMask) && ds.FormMask.Matches(Humanoid) {
			druid.CancelShapeshift(sim)
		}
		if prevModify != nil {
			prevModify(sim, s, c)
		}
	}

	// Under Forever a druid in Cat, Bear or Dire Bear Form rolls weapon chance-on-hit effects and
	// combat enchants (Crusader, Fiery Weapon, a weapon's own proc) off the paw's white swings only:
	// no form special rolls them (Claw, Shred, Rake, Rip, Ferocious Bite, Ravage, Maul, Swipe...).
	// Equip procs, Omen of Clarity, Windfury Totem's roll and Recovery still hear the specials. It is
	// a game bug (forever-bugs #562) that the sim models until it is fixed (user ruling 2026-12-27,
	// replacing that of 2026-11-27; wowsims/forever R-0064 / EV-0311, 205 druids' Warcraft Logs:
	// Crusader on 0 of 18,132 lone specials where 392 were due, five weapons' procs on 0 of 35,499
	// where 244 were, Cat and Bear Form alike). The totem's hit in a form is in castExtraAttack.
	if druid.Env.IsForever() && formMask&^(Cat|Bear) == 0 && config.ProcMask.Matches(core.ProcMaskMelee) {
		config.Flags |= core.SpellFlagSuppressWeaponProcs
	}

	ds.Spell = druid.Unit.RegisterSpell(config)
	druid.DruidSpells = append(druid.DruidSpells, ds)

	return ds
}

func (druid *Druid) Initialize() {
	druid.BleedCategories = druid.GetEnemyExclusiveCategories(core.BleedEffectCategory)

	druid.registerFaerieFireSpell()
	druid.registerInnervateCD()
}

func (druid *Druid) RegisterBalanceSpells() {
	druid.registerHurricaneSpell()
	druid.registerInsectSwarmSpell()
	druid.registerMoonfireSpell()
	druid.registerStarfireSpell()
	druid.registerWrathSpell()
}

// TODO: Classic feral
func (druid *Druid) RegisterFeralCatSpells() {
	druid.registerCatFormSpell()
	// druid.registerBearFormSpell()
	// druid.registerEnrageSpell()
	druid.registerFerociousBiteSpell()
	druid.registerThistleTeaCD()
	// druid.registerMangleBearSpell()
	// druid.registerMaulSpell()
	druid.registerRakeSpell()
	druid.registerRipSpell()
	druid.registerShredSpell()
	druid.registerClawSpell()
	// druid.registerSwipeBearSpell()
	druid.registerTigersFurySpell()
	druid.registerShiftingPowerSpell()
	// Ravage and Prowl are Forever's (ravage.go, prowl.go); the Classic sim never had them.
	if druid.Env.IsForever() {
		druid.registerRavageSpell()
		druid.registerProwlSpell()
	}
	druid.registerPoised()
}

// RegisterFeralTankSpells is the Forever bear's (bear.go, bear_attacks.go).
func (druid *Druid) RegisterFeralTankSpells() {
	druid.registerBearFormSpell()
	druid.registerMaulSpell()
	druid.registerSwipeBearSpell()
	druid.registerDemoralizingRoarSpell()
	druid.registerEnrageSpell()
	druid.registerFrenziedRegenerationSpell()
	druid.registerLacerateSpell()
	druid.registerPrimalBiteSpell()
	druid.registerBarkskinSpell()
	druid.registerBashSpell()
	druid.applyBearTalentProcs()
}

func (druid *Druid) Reset(_ *core.Simulation) {
	druid.BleedsActive = 0
	druid.form = druid.StartingForm
	druid.disabledMCDs = []*core.MajorCooldown{}
	druid.lastCatEnergy = 0
	druid.leftCatAt = -1
}

func New(character *core.Character, form DruidForm, selfBuffs SelfBuffs, talents string) *Druid {
	druid := &Druid{
		Character:    *character,
		SelfBuffs:    selfBuffs,
		Talents:      &proto.DruidTalents{},
		StartingForm: form,
		form:         form,
	}
	druid.FillTalents(druid.Talents.ProtoReflect(), talents, TalentTreeSizes)
	druid.EnableManaBar()

	druid.AddStatDependency(stats.Strength, stats.AttackPower, core.APPerStrength[character.Class])
	druid.AddStatDependency(stats.Agility, stats.MeleeCrit, core.CritPerAgi(character.Class, character.Level)*core.CritRatingPerCritChance)
	druid.AddStatDependency(stats.Agility, stats.Dodge, core.DodgePerAgi(character.Class, character.Level)*core.DodgeRatingPerDodgeChance)
	druid.AddStatDependency(stats.Intellect, stats.SpellCrit, core.CritPerInt(character.Class, character.Level)*core.SpellCritRatingPerCritChance)
	druid.AddStatDependency(stats.BonusArmor, stats.Armor, 1)

	// Druids get extra melee haste
	// druid.PseudoStats.MeleeHasteRatingPerHastePercent /= 1.3

	guardians.ConstructGuardians(&druid.Character)

	return druid
}

type DruidSpell struct {
	*core.Spell
	FormMask DruidForm
}

func (ds *DruidSpell) IsReady(sim *core.Simulation) bool {
	if ds == nil {
		return false
	}
	return ds.Spell.IsReady(sim)
}

func (ds *DruidSpell) CanCast(sim *core.Simulation, target *core.Unit) bool {
	if ds == nil {
		return false
	}
	return ds.Spell.CanCast(sim, target)
}

func (ds *DruidSpell) IsEqual(s *core.Spell) bool {
	if ds == nil || s == nil {
		return false
	}
	return ds.Spell == s
}

// Agent is a generic way to access underlying druid on any of the agents (for example balance druid.)
type DruidAgent interface {
	GetDruid() *Druid
}

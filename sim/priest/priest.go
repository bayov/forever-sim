package priest

import (
	"github.com/wowsims/classic/sim/common/guardians"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

var TalentTreeSizes = [3]int{18, 17, 17}

const (
	SpellFlagPriest = core.SpellFlagAgentReserved1
)

const (
	SpellCode_PriestNone int32 = iota

	SpellCode_PriestDevouringPlague
	SpellCode_PriestFlashHeal
	SpellCode_PriestGreaterHeal
	SpellCode_PriestHeal
	SpellCode_PriestHolyFire
	SpellCode_PriestMindBlast
	SpellCode_PriestMindFlay
	SpellCode_PriestShadowWordPain
	SpellCode_PriestSmite
	SpellCode_PriestStarshards
	SpellCode_PriestVampiricTouch
	SpellCode_PriestShadowWordDeath
	SpellCode_PriestChastise
	SpellCode_PriestPenance
	SpellCode_PriestShadowguard
	SpellCode_PriestLesserHeal
	SpellCode_PriestPrayerOfHealing
	SpellCode_PriestHolyNova
	SpellCode_PriestRenew
	SpellCode_PriestPowerWordShield
	SpellCode_PriestPrayerOfMending
)

type Priest struct {
	core.Character
	Talents *proto.PriestTalents

	Latency float64

	Chastise          []*core.Spell
	DarkSacrifice     *core.Spell
	DevouringPlague   []*core.Spell
	FlashHeal         []*core.Spell
	GreaterHeal       []*core.Spell
	Heal              []*core.Spell
	HolyFire          []*core.Spell
	HolyNova          []*core.Spell
	InnerFocus        *core.Spell
	LesserHeal        []*core.Spell
	MindBlast         []*core.Spell
	MindFlay          []*core.Spell
	Penance           []*core.Spell
	PowerInfusion     *core.Spell
	PowerWordShield   []*core.Spell
	PrayerOfHealing   []*core.Spell
	PrayerOfMending   []*core.Spell
	Renew             []*core.Spell
	Shadowform        *core.Spell
	ShadowWeavingProc *core.Spell
	Shadowguard       []*core.Spell
	ShadowWordDeath   []*core.Spell
	ShadowWordPain    []*core.Spell
	Smite             []*core.Spell
	Starshards        []*core.Spell
	VampiricEmbrace   *core.Spell

	InnerFocusAura      *core.Aura
	ShadowformAura      *core.Aura
	DarkInspirationAura *core.Aura
	ShadowguardAuras    []*core.Aura

	// Dark Inspiration on the party's other players.
	darkInspirationPartyAuras []*core.Aura

	ShadowWeavingAuras   core.AuraArray
	VampiricEmbraceAuras core.AuraArray

	// The healing priest's (healing.go, healing_talents.go).
	WeakenedSouls          core.AuraArray
	InspirationAuras       core.AuraArray
	PowerWordShieldAbsorbs core.AbsorbArray
	powerWordShieldAbsorbs []func(*core.Unit) float64
	DivineAegisAbsorbs     core.AbsorbArray
	divineAegisSpell       *core.Spell
	holyBinding            *core.Spell
	lastHealCode           int32
	litanyMetrics          *core.ResourceMetrics
	prayerOfMendingReset   func()
}

func (priest *Priest) GetCharacter() *core.Character {
	return &priest.Character
}

// AddRaidBuffs gives the raid the priest's buffs. Each one goes by the rank of the receiver's
// level (applyBuffEffects): Power Word: Fortitude from 1, and Divine Spirit and Shadow Protection
// from 30, where they give nothing. On Forever Divine Spirit is a trainer spell at 30, not a
// Discipline talent (wowhead's Forever spells list it with a trainer source, and the client's
// talent trees list it among the removed talents). A leveling duo is always one level, so that's
// the priest's level, and no talent changes these buffs.
func (priest *Priest) AddRaidBuffs(raidBuffs *proto.RaidBuffs) {
	raidBuffs.ShadowProtection = true
	raidBuffs.DivineSpirit = true
	// Forever took Improved Power Word: Fortitude out of the tree and built it into the
	// spell, which the buff code handles under Forever.
	raidBuffs.PowerWordFortitude = max(raidBuffs.PowerWordFortitude, proto.TristateEffect_TristateEffectRegular)
}

// A priest with Dark Inspiration gives the party the real aura (registerDarkInspiration), so its
// given form, PartyBuffs.dark_inspiration, would count the Spirit twice. It is dropped for that
// party.
func (priest *Priest) AddPartyBuffs(partyBuffs *proto.PartyBuffs) {
	if priest.Talents.DarkInspiration > 0 {
		partyBuffs.DarkInspiration = false
	}
}

func (priest *Priest) Initialize() {
	priest.registerMindBlast()
	priest.registerMindFlay()
	priest.registerShadowWordPainSpell()
	priest.registerShadowWordDeathSpell()
	// Forever lets every race learn Devouring Plague (SkillLineAbility race mask -1 in the
	// client, 1.60.1.70338). The racial priest spells that can deal damage to a boss are
	// Starshards (Night Elf), Chastise (Dwarf) and Shadowguard's strikes (Troll). Dark
	// Sacrifice (Undead) gives mana.
	priest.registerDevouringPlagueSpell()
	priest.registerStarshardsSpell()
	priest.registerChastiseSpell()
	priest.registerShadowguardSpell()
	priest.registerDarkSacrificeSpell()
	priest.registerSmiteSpell()
	priest.registerHolyFire()
	priest.registerPenanceSpell()
	priest.RegisterWandShoot()

	priest.registerPowerInfusionCD()
}

// ResetHealing clears the heals' state between iterations.
func (priest *Priest) ResetHealing() {
	priest.lastHealCode = SpellCode_PriestNone
	if priest.prayerOfMendingReset != nil {
		priest.prayerOfMendingReset()
	}
}

func New(character *core.Character, talents string) *Priest {
	priest := &Priest{
		Character: *character,
		Talents:   &proto.PriestTalents{},
	}
	priest.FillTalents(priest.Talents.ProtoReflect(), talents, TalentTreeSizes)

	priest.EnableManaBar()

	priest.AddStatDependency(stats.Strength, stats.AttackPower, core.APPerStrength[character.Class])
	priest.AddStatDependency(stats.Intellect, stats.SpellCrit, core.CritPerInt(character.Class, character.Level)*core.SpellCritRatingPerCritChance)
	priest.AddStatDependency(stats.BonusArmor, stats.Armor, 1)

	// Set mana regen to 12.5 + Spirit/4 each 2s tick
	priest.SpiritManaRegenPerSecond = func() float64 {
		return 6.25 + priest.GetStat(stats.Spirit)/8
	}

	// The item guardians, like the other classes (a priest can hold Book of the Dead's skeleton).
	guardians.ConstructGuardians(&priest.Character)

	return priest
}

// Agent is a generic way to access underlying priest on any of the agents.
type PriestAgent interface {
	GetPriest() *Priest
}

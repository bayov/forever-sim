package main

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/wowsims/classic/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// buffSet is a request's buffs and debuffs.
type buffSet struct {
	raid       *proto.RaidBuffs
	debuffs    *proto.Debuffs
	individual *proto.IndividualBuffs
	consumes   *proto.Consumes
}

// Where each aura of the log goes: "raid.", "ind." (the player's own IndividualBuffs) or
// "debuff." and the proto field. Auras that come from the player's own spells (a Moonkin's
// aura, a hunter's Trueshot) can be on too: the class gives them anyway.
var playerAuras = map[string]string{
	"arcane brilliance": "raid.arcane_brilliance", "arcane intellect": "raid.arcane_brilliance",
	"prayer of fortitude": "raid.power_word_fortitude", "power word: fortitude": "raid.power_word_fortitude",
	"gift of the wild": "raid.gift_of_the_wild", "mark of the wild": "raid.gift_of_the_wild",
	"blood pact":        "raid.blood_pact",
	"strength of earth": "raid.strength_of_earth_totem",
	"grace of air":      "raid.grace_of_air_totem",
	"divine spirit":     "raid.divine_spirit", "prayer of spirit": "raid.divine_spirit",
	"battle shout":       "raid.battle_shout",
	"trueshot aura":      "raid.trueshot_aura",
	"furious howl":       "raid.furious_howl",
	"leader of the pack": "raid.leader_of_the_pack",
	"moonkin aura":       "raid.moonkin_aura",
	"mana spring":        "raid.mana_spring_totem",
	"shadow protection":  "raid.shadow_protection", "prayer of shadow protection": "raid.shadow_protection",
	"aspect of the wild":     "raid.aspect_of_the_wild",
	"frost resistance aura":  "raid.frost_resistance_aura",
	"fire resistance aura":   "raid.fire_resistance_aura",
	"shadow resistance aura": "raid.shadow_resistance_aura",
	"thorns":                 "raid.thorns",
	"devotion aura":          "raid.devotion_aura",
	"stoneskin":              "raid.stoneskin_totem",
	"retribution aura":       "raid.retribution_aura",
	"sanctity aura":          "raid.sanctity_aura",
	"blessing of salvation":  "raid.salvation", "greater blessing of salvation": "raid.salvation",
	"windfury totem":    "raid.totem_weapon_buff=1",
	"flametongue totem": "raid.totem_weapon_buff=2",

	"blessing of kings": "ind.blessing_of_kings", "greater blessing of kings": "ind.blessing_of_kings",
	"blessing of wisdom": "ind.blessing_of_wisdom", "greater blessing of wisdom": "ind.blessing_of_wisdom",
	"blessing of might": "ind.blessing_of_might", "greater blessing of might": "ind.blessing_of_might",
	"blessing of sanctuary": "ind.blessing_of_sanctuary", "greater blessing of sanctuary": "ind.blessing_of_sanctuary",
	"rallying cry of the dragonslayer": "ind.rallying_cry_of_the_dragonslayer",
	"spirit of zandalar":               "ind.spirit_of_zandalar",
	"songflower serenade":              "ind.songflower_serenade",
	"warchief's blessing":              "ind.warchiefs_blessing",
	"fengus' ferocity":                 "ind.fengus_ferocity",
	"mol'dar's moxie":                  "ind.moldars_moxie",
	"slip'kik's savvy":                 "ind.slipkiks_savvy",
}

var bossAuras = map[string]string{
	"judgement of wisdom": "debuff.judgement_of_wisdom", "judgement of light": "debuff.judgement_of_light",
	"judgement of the crusader": "debuff.judgement_of_the_crusader",
	"faerie fire":               "debuff.faerie_fire", "faerie fire (feral)": "debuff.faerie_fire",
	"curse of the elements": "debuff.curse_of_elements", "curse of shadow": "debuff.curse_of_shadow",
	"winter's chill": "debuff.winters_chill", "shadow vulnerability": "debuff.improved_shadow_bolt",
	"fire vulnerability": "debuff.improved_scorch", "shadow weaving": "debuff.shadow_weaving",
	"stormstrike": "debuff.stormstrike", "expose armor": "debuff.expose_armor",
	"sunder armor": "debuff.sunder_armor", "curse of weakness": "debuff.curse_of_weakness",
	"curse of recklessness": "debuff.curse_of_recklessness", "dust cloud": "debuff.dust_cloud",
	"demoralizing roar": "debuff.demoralizing_roar", "demoralizing shout": "debuff.demoralizing_shout",
	"thunder clap": "debuff.thunder_clap", "thunderfury": "debuff.thunderfury",
	"insect swarm": "debuff.insect_swarm", "scorpid sting": "debuff.scorpid_sting",
	"hunter's mark": "debuff.hunters_mark", "gift of arthas": "debuff.gift_of_arthas",
	"crystal yield": "debuff.crystal_yield",
}

// The consumables a player's auras at the pull show, as "cons.<field>=<enum value>". An "id:"
// key goes by the aura's spell, for a name a talent shares (Fire Power) or one that hides the
// item (Greater Strength is Elixir of the Giants). Well Fed keeps the preset's food: Forever's
// foods are new spells we don't tell apart, so only whether there was one counts.
var consumeAuras = map[string]string{
	"flask of the titans": "cons.flask=FlaskOfTheTitans", "distilled wisdom": "cons.flask=FlaskOfDistilledWisdom",
	"supreme power": "cons.flask=FlaskOfSupremePower", "chromatic resistance": "cons.flask=FlaskOfChromaticResistance",
	"flask of natural accuracy": "cons.flask=FlaskOfNaturalAccuracy", "flask of natural aggression": "cons.flask=FlaskOfNaturalAggression",
	"flask of natural precision": "cons.flask=FlaskOfNaturalPrecision", "flask of natural swiftness": "cons.flask=FlaskOfNaturalSwiftness",
	"well fed":               "cons.food=keep",
	"elixir of the mongoose": "cons.agility_elixir=ElixirOfTheMongoose", "greater agility": "cons.agility_elixir=ElixirOfGreaterAgility",
	"lesser agility":           "cons.agility_elixir=ElixirOfLesserAgility",
	"greater mageblood elixir": "cons.mana_regen_elixir=GreaterMagebloodElixir", "lesser mageblood elixir": "cons.mana_regen_elixir=LesserMagebloodElixir",
	"minor mageblood elixir": "cons.mana_regen_elixir=MinorMagebloodElixir", "mana regeneration": "cons.mana_regen_elixir=MagebloodPotion",
	"juju power": "cons.strength_buff=JujuPower", "id:11405": "cons.strength_buff=ElixirOfGiants",
	"elixir of the giants": "cons.strength_buff=ElixirOfGiants", "elixir of the grizzly": "cons.strength_buff=ElixirOfTheGrizzly",
	"juju might": "cons.attack_power_buff=JujuMight", "winterfall firewater": "cons.attack_power_buff=WinterfallFirewater",
	"distilled firewater":   "cons.attack_power_buff=DistilledFirewater",
	"greater arcane elixir": "cons.spell_power_buff=GreaterArcaneElixir", "arcane elixir": "cons.spell_power_buff=ArcaneElixir",
	"lesser arcane elixir": "cons.spell_power_buff=LesserArcaneElixir",
	"shadow power":         "cons.shadow_power_buff=ElixirOfShadowPower",
	"id:7844":              "cons.fire_power_buff=ElixirOfFirepower", "greater firepower": "cons.fire_power_buff=ElixirOfGreaterFirepower",
	"id:21920":               "cons.frost_power_buff=ElixirOfFrostPower",
	"elixir of nature power": "cons.nature_power_buff=ElixirOfNaturePower", "nature power": "cons.nature_power_buff=ElixirOfNaturePower",
	"rumsey rum black label": "cons.alcohol=AlcoholRumseyRumBlackLabel", "gordok green grog": "cons.alcohol=AlcoholGordokGreenGrog",
	"rumsey rum dark": "cons.alcohol=AlcoholRumseyRumDark", "rumsey rum light": "cons.alcohol=AlcoholRumseyRumLight",
	"kreeg's stout beatdown": "cons.alcohol=AlcoholKreegsStoutBeatdown",
	"spirit of zanza":        "cons.zanza_buff=SpiritOfZanza", "sheen of zanza": "cons.zanza_buff=SheenOfZanza",
	"swiftness of zanza": "cons.zanza_buff=SwiftnessOfZanza", "rage of ages": "cons.zanza_buff=ROIDS",
	"strike of the scorpok": "cons.zanza_buff=GroundScorpokAssay", "infallible mind": "cons.zanza_buff=CerebralCortexCompound",
	"spiritual domination": "cons.zanza_buff=GizzardGum", "spirit of the boar": "cons.zanza_buff=LungJuiceCocktail",
	"greater armor": "cons.armor_elixir=ElixirOfSuperiorDefense", "elixir of the phalanx": "cons.armor_elixir=ElixirOfThePhalanx",
	"elixir of greater fortitude": "cons.health_elixir=ElixirOfGreaterFortitude",
	"greater intellect":           "cons.intellect_elixir=ElixirOfGreaterIntellect", "elixir of the owl": "cons.intellect_elixir=ElixirOfTheOwl",
	"elixir of the sages": "cons.spirit_elixir=ElixirOfSages",
}

// strictUptime (-strict-uptime) turns the in-combat raid buffs off when buff_uptime doesn't show them,
// even when it shows none of the other players' buffs at all.
var strictUptime bool

// The raid buffs that go up in combat, not before the pull.
var inCombatBuffs = map[string]bool{
	"raid.battle_shout": true, "raid.trueshot_aura": true, "raid.leader_of_the_pack": true, "raid.moonkin_aura": true,
	"raid.blood_pact": true, "raid.mana_spring_totem": true, "raid.grace_of_air_totem": true,
	"raid.strength_of_earth_totem": true, "raid.totem_weapon_buff": true, "raid.retribution_aura": true,
	"raid.devotion_aura": true, "raid.sanctity_aura": true, "raid.fire_resistance_aura": true,
	"raid.frost_resistance_aura": true, "raid.shadow_resistance_aura": true, "raid.furious_howl": true,
	"raid.stoneskin_totem": true, "raid.aspect_of_the_wild": true, "raid.thorns": true,
}

// withLogBuffs is the preset's buffs with every field we can map set from the log.
//
//   - The player's raid buffs and consumables: on when the aura was on them at the pull
//     (combatantinfo's auras), or up at least `uptime` percent of the kill (for the ones cast in
//     combat: Battle Shout, totems, Trueshot Aura, Leader of the Pack), off otherwise.
//   - The boss's debuffs: on from `uptime` percent.
//
// Fields we can't map keep the preset's value, and res says which.
func (b *built) withLogBuffs(r *record, uptime float64, res *result) *buffSet {
	player := b.rsr.Raid.Parties[0].Players[0]
	set := &buffSet{
		raid:       cloneOr(b.rsr.Raid.Buffs, &proto.RaidBuffs{}),
		debuffs:    cloneOr(b.rsr.Raid.Debuffs, &proto.Debuffs{}),
		individual: cloneOr(player.Buffs, &proto.IndividualBuffs{}),
		consumes:   cloneOr(player.Consumes, &proto.Consumes{}),
	}
	msgs := map[string]protoreflect.Message{"raid": set.raid.ProtoReflect(), "ind": set.individual.ProtoReflect(),
		"debuff": set.debuffs.ProtoReflect(), "cons": set.consumes.ProtoReflect()}

	playerTable := map[string]string{}
	maps.Copy(playerTable, playerAuras)
	maps.Copy(playerTable, consumeAuras)
	lookup := func(table map[string]string, a aura) (string, bool) {
		if t, ok := table[fmt.Sprintf("id:%d", a.ID)]; ok {
			return t, true
		}
		t, ok := table[strings.ToLower(strings.TrimSpace(a.Name))]
		return t, ok
	}
	field := func(target string) string { return strings.SplitN(target, "=", 2)[0] }

	on := map[string]string{} // field -> the value after "=" (or "") and why, as "value|why"
	mapped := map[string]bool{}
	for _, m := range []map[string]string{playerTable, bossAuras} {
		for _, target := range m {
			mapped[field(target)] = true
		}
	}
	// A list the log scraper left empty is no data, not no buffs: its fields keep the preset's.
	// So is one with fewer than two of the table's auras (only the player's own buffs, or the
	// debuffs on the player rather than the boss): no Hyjal raid goes without them.
	noData := map[string]bool{}
	scan := func(auras []aura, table map[string]string, what string) {
		known := map[string]bool{}
		for _, a := range auras {
			if target, ok := lookup(table, a); ok {
				known[field(target)] = true
			}
		}
		if len(known) < 2 {
			for _, target := range table {
				noData[field(target)] = true
			}
			res.BuffsUnmapped = append(res.BuffsUnmapped, "no data for "+what+" (none we map), preset's kept")
			return
		}
		for _, a := range auras {
			if a.Pct < uptime {
				continue
			}
			target, ok := lookup(table, a)
			if !ok {
				res.BuffsUnmapped = append(res.BuffsUnmapped, fmt.Sprintf("%s (%d, %s)", a.Name, a.ID, pctText(a.Pct)))
				continue
			}
			f, value, _ := strings.Cut(target, "=")
			on[f] = value + "|" + fmt.Sprintf("%s %s", a.Name, pctText(a.Pct))
		}
	}
	var playerList []aura
	for _, a := range r.AurasAtPull {
		a.Pct = -1 // at the pull
		playerList = append(playerList, a)
	}
	pulled := len(playerList) > 0
	for _, a := range percents(r.BuffUptime) {
		if !pulled || a.Pct >= uptime {
			playerList = append(playerList, a)
		}
	}
	// At the pull counts as up whatever -uptime is.
	for i := range playerList {
		if playerList[i].Pct < 0 {
			playerList[i].Pct = 1000
		}
	}
	// The buffs cast in combat (shouts, totems, auras) aren't on anyone at the pull, so only
	// buff_uptime shows them. If it holds none of the long raid buffs the player had at the pull
	// (Arcane Brilliance, Fortitude...), it's the player's own buffs only, and those fields keep
	// the preset's: off would be a hole in the data, not in the raid. -strict-uptime turns them
	// off anyway.
	if !strictUptime && pulled {
		uptimeNames := map[string]bool{}
		for _, a := range r.BuffUptime {
			uptimeNames[strings.ToLower(a.Name)] = true
		}
		othersInUptime := false
		for _, a := range r.AurasAtPull {
			if t, ok := playerAuras[strings.ToLower(a.Name)]; ok && !inCombatBuffs[field(t)] && uptimeNames[strings.ToLower(a.Name)] {
				othersInUptime = true
			}
		}
		if !othersInUptime {
			for f := range inCombatBuffs {
				noData[f] = true
			}
			res.BuffsUnmapped = append(res.BuffsUnmapped, "no data for in-combat raid buffs (buff_uptime has only the player's own), preset's kept")
		}
	}
	scan(playerList, playerTable, "the player's buffs")
	scan(percents(r.BossDebuffs), bossAuras, "the boss's debuffs")
	b.totemsFromStrikes(r, on, noData, res)

	// Each mapped field: on or off.
	targets := make([]string, 0, len(mapped))
	for t := range mapped {
		if !noData[t] {
			targets = append(targets, t)
		}
	}
	sort.Strings(targets)
	for _, target := range targets {
		msgName, fieldName, _ := strings.Cut(target, ".")
		msg := msgs[msgName]
		fd := msg.Descriptor().Fields().ByName(protoreflect.Name(fieldName))
		if fd == nil {
			res.BuffsUnmapped = append(res.BuffsUnmapped, "no field "+target)
			continue
		}
		was := msg.Get(fd)
		state, isOn := on[target]
		want, why, _ := strings.Cut(state, "|")
		var value protoreflect.Value
		switch {
		case want == "keep":
			value = was
			if !isOn {
				value = protoreflect.ValueOfEnum(0)
			}
		case want != "":
			// A named value: an enum's name or number.
			if ev := fd.Enum().Values().ByName(protoreflect.Name(want)); ev != nil {
				value = protoreflect.ValueOfEnum(ev.Number())
			} else if ev := fd.Enum().Values().ByName(protoreflect.Name(fd.Enum().Name()) + protoreflect.Name(want)); ev != nil {
				value = protoreflect.ValueOfEnum(ev.Number())
			} else if n := atoi(want); n != 0 {
				value = protoreflect.ValueOfEnum(protoreflect.EnumNumber(n))
			} else {
				res.BuffsUnmapped = append(res.BuffsUnmapped, fmt.Sprintf("no value %s for %s", want, target))
				continue
			}
		case fd.Kind() == protoreflect.BoolKind:
			value = protoreflect.ValueOfBool(isOn)
		case fd.Kind() == protoreflect.EnumKind && !isOn:
			value = protoreflect.ValueOfEnum(0)
		case fd.Kind() == protoreflect.EnumKind && fd.Enum().Values().ByNumber(1) != nil && strings.HasPrefix(string(fd.Enum().Name()), "Tristate"):
			// A tristate: keep the preset's level (often its improved talent), else regular.
			value = was
			if was.Enum() == 0 {
				value = protoreflect.ValueOfEnum(1)
			}
		case fd.Kind() == protoreflect.EnumKind:
			value = was
		default:
			continue
		}
		msg.Set(fd, value)
		switch {
		case isOn:
			res.BuffsOn = append(res.BuffsOn, fmt.Sprintf("%s (%s)", fieldName, why))
		case isSet(fd, was):
			res.BuffsOff = append(res.BuffsOff, fieldName)
		}
	}
	// Sunder Armor: the preset's ramp (a tank sundering from the pull) when the boss had it.
	if _, ok := on["debuff.sunder_armor"]; ok || noData["debuff.sunder_armor"] {
		if b.rsr.Raid.Debuffs.GetSunderRamp() != nil {
			set.debuffs.SunderArmor = b.rsr.Raid.Debuffs.GetSunderArmor()
		}
	} else {
		set.debuffs.SunderRamp = nil
	}

	// What the preset has that we can't map, kept.
	for name, msg := range msgs {
		msg.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
			target := name + "." + string(fd.Name())
			if (!mapped[target] || noData[target]) && fd.Name() != "sunder_ramp" && isSet(fd, v) {
				res.BuffsKept = append(res.BuffsKept, target)
			}
			return true
		})
	}
	sort.Strings(res.BuffsKept)
	return set
}

func pctText(p float64) string {
	if p >= 1000 {
		return "at pull"
	}
	return fmt.Sprintf("%.0f%%", p)
}

// percents is the list with its uptimes in percent: a scraper may write fractions.
func percents(auras []aura) []aura {
	if len(auras) == 0 || slices.ContainsFunc(auras, func(a aura) bool { return a.Pct > 1 }) {
		return auras
	}
	out := slices.Clone(auras)
	for i := range out {
		out[i].Pct *= 100
	}
	return out
}

func isSet(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
	switch fd.Kind() {
	case protoreflect.BoolKind:
		return v.Bool()
	case protoreflect.EnumKind:
		return v.Enum() != 0
	case protoreflect.Int32Kind:
		return v.Int() != 0
	case protoreflect.MessageKind:
		return v.Message().IsValid()
	}
	return false
}

func cloneOr[T googleProto.Message](m T, empty T) T {
	if m.ProtoReflect().IsValid() {
		return googleProto.Clone(m).(T)
	}
	return empty
}

// The totems an Enhancement shaman's party gets, which Forever's combat log never writes as auras.
var totemFields = []string{"raid.totem_weapon_buff", "raid.strength_of_earth_totem", "raid.grace_of_air_totem"}

// totemsFromStrikes sets the shaman totems of a physical spec from its Windfury Totem strikes.
//
// Forever's combat log writes no aura events for Strength of Earth, Grace of Air or Windfury
// Totem (only SPELL_SUMMON), so Warcraft Logs' Buffs table never shows them. What it does show
// is Windfury Totem's proc, a "Windfury Totem" strike on the player who swung. So:
//
//   - Windfury Totem is on when the player's DamageDone table has any Windfury Totem strike, and
//     off when it has none.
//   - Strength of Earth follows it (assumption: the shaman who drops Windfury drops the earth
//     totem for the same party, and no party has it without Windfury). Grace of Air too, but
//     only when the kill has two or more shamans: it takes the air slot Windfury holds. For a hunter too, whose agility and strength they raise, though a
//     hunter shows a Windfury strike only when it melees, so a hunter in a shaman's party who
//     never swung reads as off.
//
// It needs the abilities (players.json's `abilities`); without them the fields keep the rule
// above (the log's buffs, or the preset's when buff_uptime holds only the player's own).
func (b *built) totemsFromStrikes(r *record, on map[string]string, noData map[string]bool, res *result) {
	ls := swingsOf(r)
	if ls == nil || !physicalSpec(r.Class, r.Spec) {
		return
	}
	wf := ls.WFTotem > 0
	res.WFTotem = &wf
	for _, f := range totemFields {
		delete(noData, f)
		delete(on, f)
	}
	if !wf {
		return
	}
	why := fmt.Sprintf("%d Windfury Totem strikes", ls.WFTotem)
	on["raid.totem_weapon_buff"] = "1|" + why
	on["raid.strength_of_earth_totem"] = "|" + why
	// Grace of Air shares the air slot with Windfury under Forever, so a party gets both only
	// from two shamans.
	if r.KillShamans >= 2 {
		on["raid.grace_of_air_totem"] = "|" + why + fmt.Sprintf(", %d shamans in the raid", r.KillShamans)
	} else {
		res.BuffsOff = append(res.BuffsOff, fmt.Sprintf("Grace of Air (%d shaman in the raid: the air slot holds Windfury)", r.KillShamans))
	}
}

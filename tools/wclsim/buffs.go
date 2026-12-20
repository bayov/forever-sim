package main

import (
	"fmt"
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

// withLogBuffs is the preset's buffs with every field we can map set from the log: on when an
// aura for it was up at least `uptime` percent of the kill, off otherwise. Fields we can't map
// keep the preset's value, and res says which.
func (b *built) withLogBuffs(r *record, uptime float64, res *result) *buffSet {
	player := b.rsr.Raid.Parties[0].Players[0]
	set := &buffSet{
		raid:       cloneOr(b.rsr.Raid.Buffs, &proto.RaidBuffs{}),
		debuffs:    cloneOr(b.rsr.Raid.Debuffs, &proto.Debuffs{}),
		individual: cloneOr(player.Buffs, &proto.IndividualBuffs{}),
	}
	msgs := map[string]protoreflect.Message{"raid": set.raid.ProtoReflect(), "ind": set.individual.ProtoReflect(), "debuff": set.debuffs.ProtoReflect()}

	on := map[string]string{} // target -> why
	mapped := map[string]bool{}
	for _, m := range []map[string]string{playerAuras, bossAuras} {
		for _, target := range m {
			mapped[strings.SplitN(target, "=", 2)[0]] = true
		}
	}
	// A list the log scraper left empty is no data, not no buffs: its fields keep the preset's.
	// So is one with fewer than two of the table's auras at any uptime (only the player's own
	// buffs, or the debuffs on the player rather than the boss): no Hyjal raid goes without them.
	noData := map[string]bool{}
	scan := func(auras []aura, table map[string]string) {
		known := map[string]bool{}
		for _, a := range auras {
			if target, ok := table[strings.ToLower(strings.TrimSpace(a.Name))]; ok {
				known[target] = true
			}
		}
		if len(known) < 2 { // one could be the player's own aura or totem
			for _, target := range table {
				noData[strings.SplitN(target, "=", 2)[0]] = true
			}
			res.BuffsUnmapped = append(res.BuffsUnmapped, "no data for "+map[bool]string{true: "the boss's debuffs", false: "the player's buffs"}[table["sunder armor"] != ""]+" (none we map), preset's kept")
			return
		}
		scale := 1.0
		if len(auras) > 0 && !slices.ContainsFunc(auras, func(a aura) bool { return a.Pct > 1 }) {
			scale = 100 // fractions, not percents
		}
		for _, a := range auras {
			pct := a.Pct * scale
			if pct < uptime {
				continue
			}
			target, ok := table[strings.ToLower(strings.TrimSpace(a.Name))]
			if !ok {
				res.BuffsUnmapped = append(res.BuffsUnmapped, fmt.Sprintf("%s (%d, %.0f%%)", a.Name, a.ID, pct))
				continue
			}
			on[target] = fmt.Sprintf("%s %.0f%%", a.Name, pct)
		}
	}
	scan(r.BuffUptime, playerAuras)
	scan(r.BossDebuffs, bossAuras)

	// Each mapped field: on or off.
	targets := make([]string, 0, len(mapped))
	for t := range mapped {
		if noData[t] {
			continue
		}
		targets = append(targets, t)
	}
	sort.Strings(targets)
	for _, target := range targets {
		msgName, field, _ := strings.Cut(target, ".")
		msg := msgs[msgName]
		fd := msg.Descriptor().Fields().ByName(protoreflect.Name(field))
		if fd == nil {
			res.BuffsUnmapped = append(res.BuffsUnmapped, "no field "+target)
			continue
		}
		was := msg.Get(fd)
		why, isOn := on[target]
		var value protoreflect.Value
		switch {
		case field == "totem_weapon_buff":
			value = protoreflect.ValueOfEnum(0)
			for _, n := range []string{"1", "2"} {
				if w, ok := on[target+"="+n]; ok {
					value, isOn, why = protoreflect.ValueOfEnum(protoreflect.EnumNumber(atoi(n))), true, w
				}
			}
		case fd.Kind() == protoreflect.BoolKind:
			value = protoreflect.ValueOfBool(isOn)
		case fd.Kind() == protoreflect.EnumKind:
			// A tristate: keep the preset's level (often its improved talent), else regular.
			switch {
			case !isOn:
				value = protoreflect.ValueOfEnum(0)
			case was.Enum() != 0:
				value = was
			default:
				value = protoreflect.ValueOfEnum(1)
			}
		default:
			continue
		}
		msg.Set(fd, value)
		wasOn := isSet(fd, was)
		switch {
		case isOn:
			res.BuffsOn = append(res.BuffsOn, fmt.Sprintf("%s (%s)", field, why))
		case wasOn:
			res.BuffsOff = append(res.BuffsOff, field)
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

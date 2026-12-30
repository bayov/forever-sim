package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	goproto "google.golang.org/protobuf/proto"
)

// A use's facts for the usables file, read off a built character and a few logged fights, so they
// follow the sim's item code with nothing typed by hand: the cooldown and what it's shared with
// from the registered spell, and how long the use works from what its auras, damage and pets do in
// the log.

type useFacts struct {
	action     core.ActionID
	cd         float64
	group      string
	groupCD    float64
	cast       float64
	secs       float64
	stat       string
	amount     float64
	pure       bool            // it's only its spells' damage: no aura on us or the enemy
	swing      float64         // the mean time between main-hand swings
	once       bool            // again, but the sim presses it only once a fight, at the pull
	spells     map[string]bool // the action IDs of the spells only the item has
	auras      map[string]bool
	everyUseAt float64 // the mean time from one use to the next, for a consumable pressed again as it ends, 0 when it isn't
}

// The client's facts (tools/sources/use_items.py).
type clientUse struct {
	CD         float64 `json:"cd"`
	CategoryCD float64 `json:"categoryCd"`
	Cast       float64 `json:"cast"`
	Radius     float64 `json:"radius"`
}

type clientUses struct {
	Meta struct {
		Build string `json:"build"`
	} `json:"meta"`
	Items map[string]clientUse `json:"items"`
}

func readClientUses(path string) (*clientUses, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &clientUses{}
	return c, json.Unmarshal(data, c)
}

// mismatches says where the sim's facts differ from the client's.
func (c *clientUses) mismatches(id int32, f useFacts) []string {
	row, ok := c.Items[keyOf(id)]
	if !ok {
		return []string{"the client has no use for it"}
	}
	var out []string
	check := func(what string, sim, client float64) {
		if sim != client {
			out = append(out, fmt.Sprintf("%s: sim %gs, client %gs", what, sim, client))
		}
	}
	// A consumable's cooldown is often only the category's.
	own := row.CD
	if own == 0 {
		own = row.CategoryCD
	}
	check("cooldown", f.cd, own)
	if f.groupCD > 0 {
		check("shared cooldown", f.groupCD, row.CategoryCD)
	}
	check("cast time", f.cast, row.Cast)
	return out
}

func buildCharacter(request *proto.RaidSimRequest) (*core.Character, *core.Unit) {
	env, _, _ := core.NewEnvironment(request.Raid, request.Encounter, request.SimOptions.Ruleset, false)
	return env.Raid.Parties[0].Players[0].GetCharacter(), env.GetTargetUnit(0)
}

// useFactsOf reads the facts of the use action, which with has and without lacks. off is with
// with the use never pressed (without itself for a consumable). groupOf names the shared cooldown
// for a consumable, "" to tell it from the spell.
func useFactsOf(with, off, without *proto.RaidSimRequest, action core.ActionID, groupOf string, again bool) (useFacts, error) {
	f := useFacts{action: action, spells: map[string]bool{}, auras: map[string]bool{}}
	on, onTarget := buildCharacter(with)
	base, baseTarget := buildCharacter(without)
	had := map[string]bool{}
	for _, s := range base.Spellbook {
		had[s.ActionID.String()] = true
	}
	for _, s := range on.Spellbook {
		if key := s.ActionID.String(); !had[key] {
			f.spells[key] = true
		}
	}
	labels := map[string]bool{}
	for _, unit := range []*core.Unit{&base.Unit, baseTarget} {
		for _, a := range unit.GetAuras() {
			labels[a.Label] = true
		}
	}
	for _, unit := range []*core.Unit{&on.Unit, onTarget} {
		for _, a := range unit.GetAuras() {
			if !labels[a.Label] {
				f.auras[a.ActionID.String()] = true
			}
		}
	}

	spell := on.GetInitialMajorCooldown(action).Spell
	if spell == nil {
		return f, fmt.Errorf("%s isn't a cooldown of the character", action)
	}
	f.cd, f.cast = spell.CD.Duration.Seconds(), spell.DefaultCast.CastTime.Seconds()
	if t := spell.SharedCD.Timer; t != nil && spell.SharedCD.Duration > 0 {
		f.groupCD = spell.SharedCD.Duration.Seconds()
		switch {
		case groupOf != "":
			f.group = groupOf
		case t == on.GetOffensiveTrinketCD():
			f.group = groupBurst
		case t == on.GetDefensiveTrinketCD():
			f.group = groupDefensive
		case t == on.GetAttackSpeedBuffCD():
			f.group = groupSpeed
		default:
			return f, fmt.Errorf("%s shares a cooldown we have no name for", action)
		}
	} else if groupOf == groupPotion {
		// The potions share the cooldown itself.
		f.group, f.groupCD = groupPotion, f.cd
	}
	if f.cd == 0 {
		f.cd = f.groupCD
	}
	return f, f.readLogs(with, off, again)
}

var (
	logTime  = regexp.MustCompile(`^\[(-?[\d.]+)\] `)
	logID    = regexp.MustCompile(`\{(?:ItemID|SpellID|OtherID): \d+(?:, Tag: -?\d+)?\}`)
	logGain  = regexp.MustCompile(`Gained (\{.*\}) from (\{[^}]*\})\.`)
	logUntil = regexp.MustCompile(`Aura gained: (\{[^}]*\}) \(expires at ([\d.]+)\)`)
	logFade  = regexp.MustCompile(`Aura faded: (\{[^}]*\})`)
	logStat  = regexp.MustCompile(`"(\w+)": (-?[\d.]+)`)
	logDmg   = regexp.MustCompile(` for [\d.]+ damage`)
)

const (
	factSeeds = 8
	factSecs  = 60.0
)

// readLogs takes how long the use works, and what it gives when it's a plain stat buff, from the
// first use of factSeeds logged fights.
func (f *useFacts) readLogs(with, off *proto.RaidSimRequest, again bool) error {
	logs := func(request *proto.RaidSimRequest, seed int64, secs float64) (string, error) {
		request = goproto.Clone(request).(*proto.RaidSimRequest)
		request.Encounter.Duration, request.Encounter.DurationVariation = secs, 0
		request.SimOptions.Iterations, request.SimOptions.RandomSeed, request.SimOptions.Debug = 1, seed, true
		res := core.RunRaidSim(request)
		if res.Error != nil {
			return "", fmt.Errorf("%s", res.Error.Message)
		}
		return res.Logs, nil
	}
	use := f.action.String()
	var total, gaps float64
	uses, swings := 0, 0
	f.pure = true
	whole := true // the buff always ran its full length
	stat := map[string]float64{}
	for seed := range int64(factSeeds) {
		log, err := logs(with, seed+1, factSecs)
		if err != nil {
			return err
		}
		// What the item's procs do without the use isn't the use.
		offLog, err := logs(off, seed+1, factSecs)
		if err != nil {
			return err
		}
		passive := map[string]bool{}
		for _, m := range logUntil.FindAllStringSubmatch(offLog, -1) {
			passive[m[1]] = true
		}
		start, last, end := math.NaN(), math.NaN(), 0.0
		ends := map[string]float64{} // by unit and aura
		for _, line := range strings.Split(log, "\n") {
			m := logTime.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			at, _ := strconv.ParseFloat(m[1], 64)
			if strings.Contains(line, "] Casting {OtherID: 7, Tag: 1} ") {
				swings++
			}
			if strings.Contains(line, "] Casting "+use+" ") {
				if !math.IsNaN(last) {
					gaps, uses = gaps+at-last, uses+1
				}
				last = at
				if math.IsNaN(start) {
					start = at
				}
				continue
			}
			if math.IsNaN(start) || last != start {
				continue // before the first use, or after the second
			}
			unit, _, _ := strings.Cut(line[len(m[0]):], "] ")
			if g := logUntil.FindStringSubmatch(line); g != nil && f.auras[g[1]] && !passive[g[1]] {
				until, _ := strconv.ParseFloat(g[2], 64)
				ends[unit+g[1]] = until
			}
			if g := logFade.FindStringSubmatch(line); g != nil {
				if until, ok := ends[unit+g[1]]; ok && at < until-0.01 {
					whole = false
					ends[unit+g[1]] = at
				}
			}
			if g := logGain.FindStringSubmatch(line); g != nil && f.auras[g[2]] && !passive[g[2]] {
				for _, s := range logStat.FindAllStringSubmatch(g[1], -1) {
					stat[s[1]], _ = strconv.ParseFloat(s[2], 64)
				}
			}
			if logDmg.MatchString(line) {
				whole = whole && !f.damages(line)
				if f.damages(line) {
					end = max(end, at)
				}
			}
			// A summon works until it's gone. The log says so for every pet at the pull too.
			if strings.Contains(line, "Pet dismissed") && at > start {
				end = max(end, at)
			}
		}
		if math.IsNaN(start) {
			return fmt.Errorf("%s was never used in a %gs fight", use, factSecs)
		}
		for _, until := range ends {
			end = max(end, until)
		}
		total += max(end-start, 0)
		f.pure = f.pure && len(ends) == 0
	}
	f.secs = math.Round(total/factSeeds*10) / 10
	f.swing = factSeeds * factSecs / float64(max(swings, 1))
	if again && uses > 0 {
		f.everyUseAt = gaps / float64(uses)
	} else if again {
		// The Oil of Immolation (2026-12-30): the sim uses it again only at a main-hand swing's own
		// moment, and Forever's swings land 10 ms after it, so it never does.
		f.once, f.cd = true, 3600
	}
	if whole {
		f.stat, f.amount = plainStat(stat)
	}
	return nil
}

// damages says a log line is damage of one of the use's spells.
func (f *useFacts) damages(line string) bool {
	id := logID.FindString(line)
	return id != "" && f.spells[id]
}

// plainStat names a buff that is one stat: attack power is melee and ranged under one name, and so
// is a crit or hit that counts for spells and swings alike.
func plainStat(gained map[string]float64) (string, float64) {
	same := func(a, b string) bool { return gained[a] != 0 && gained[a] == gained[b] }
	gained = maps.Clone(gained)
	for _, pair := range [][2]string{{"AttackPower", "RangedAttackPower"}, {"MeleeCrit", "SpellCrit"}, {"MeleeHit", "SpellHit"}, {"SpellPower", "SpellDamage"}} {
		if same(pair[0], pair[1]) {
			delete(gained, pair[1])
		}
	}
	if len(gained) != 1 {
		return "", 0
	}
	for name, v := range gained {
		return name, v
	}
	return "", 0
}

// noItem is an item no character has.
const noItem = 1

// trinketRotation is the rotation without what it says about trinkets. A report rotation names the
// on-use trinket of the report's own set: Enhancement's holds Rage of the Farseer until Chained
// Essence of Eranikus is ready. A line that names an item we don't have reads as if it weren't
// there, so then the rotation casts everything as it's ready, the uses too
// (autocastOtherCooldowns), which is what the formula counts.
//
// With the lines in, a use measured what the hold does and not what the use does (2026-12-30):
//
//   - A use that is switched off (Player.item_uses_off) never goes on cooldown, so the rotation
//     waited for it the whole fight. Rage of the Farseer went off at 155 of 170 seconds and not at
//     the pull, and Eranikus looked 18 DPS worse than an empty slot.
//   - Held for the Cannonball Runner's second use, Rage of the Farseer lost 1,800 damage in a 5 min
//     fight, more than the cannon does.
func trinketRotation(rot *proto.APLRotation) *proto.APLRotation {
	rot = goproto.Clone(rot).(*proto.APLRotation)
	actionIDs(rot.ProtoReflect(), func(id *proto.ActionID) {
		if item, ok := core.ItemsByID[id.GetItemId()]; ok && item.Type == proto.ItemType_ItemTypeTrinket {
			id.RawId = &proto.ActionID_ItemId{ItemId: noItem}
		}
	})
	return rot
}

//go:build with_db

package item_sets_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// Every set the sim registers against the Forever client's item sets (testdata/client_item_sets.json,
// from tools/gen_client_item_sets.py): under the Forever ruleset a set has a bonus at a piece count
// only where the client's ItemSetSpell has one, it has one wherever the client's bonus adds stats,
// and a bonus that only adds stats adds the client's.

type clientItemSets struct {
	Build string          `json:"build"`
	Sets  []clientItemSet `json:"sets"`
}

type clientItemSet struct {
	ID            int32                `json:"id"`
	Name          string               `json:"name"`
	RequiredSkill int32                `json:"required_skill"`
	Bonuses       []clientItemSetBonus `json:"bonuses"`
}

type clientItemSetBonus struct {
	Pieces  int32  `json:"pieces"`
	Spell   int32  `json:"spell"`
	Name    string `json:"name"`
	Effects []struct {
		Effect int32   `json:"effect"`
		Aura   int32   `json:"aura"`
		Base   float64 `json:"base"`
		Misc   int32   `json:"misc"`
	} `json:"effects"`
}

// The bonuses whose stats the sim models differently from what the client's rows read as, with why.
var clientSetStatExceptions = map[[2]int32]string{
	// 21092 and 23570 are aura 57 (spell crit) with no school, and the client has no aura 71 (spell
	// crit by school) left: the school is the spell's own (Holy, Nature), as the tooltips say.
	{202, 5}: "Vestments of Prophecy: +2% crit with Holy spells",
	{216, 5}: "The Ten Storms: +3% crit with Nature spells",
}

const applyAuraEffect = 6

// clientBonusStats reads the stats a client bonus adds. Its other effects (procs, spell changes,
// speed) add none.
func clientBonusStats(bonus clientItemSetBonus) stats.Stats {
	var s stats.Stats
	var damage, healing float64
	resistances := map[int32]stats.Stat{4: stats.FireResistance, 8: stats.NatureResistance, 16: stats.FrostResistance,
		32: stats.ShadowResistance, 64: stats.ArcaneResistance}
	schools := map[int32]stats.Stat{2: stats.HolyPower, 4: stats.FirePower, 8: stats.NaturePower, 16: stats.FrostPower,
		32: stats.ShadowPower, 64: stats.ArcanePower}
	attributes := []stats.Stat{stats.Strength, stats.Agility, stats.Stamina, stats.Intellect, stats.Spirit}
	for _, e := range bonus.Effects {
		if e.Effect != applyAuraEffect {
			continue
		}
		v, m := e.Base, e.Misc
		switch e.Aura {
		case 29: // MOD_STAT, -1 for all
			for i, stat := range attributes {
				if m == -1 || m == int32(i) {
					s[stat] += v
				}
			}
		case 13: // MOD_DAMAGE_DONE
			if m&126 == 126 {
				damage += v
			} else if stat, ok := schools[m]; ok {
				s[stat] += v
			}
		case 135: // MOD_HEALING_DONE
			healing += v
		case 22: // MOD_RESISTANCE: bit 1 armor, then the schools
			if m&1 != 0 {
				s[stats.Armor] += v
			}
			for bit, stat := range resistances {
				if m&bit != 0 {
					s[stat] += v
				}
			}
		case 674: // MOD_BONUS_ARMOR
			s[stats.BonusArmor] += v
		case 99:
			s[stats.AttackPower] += v
		case 124:
			s[stats.RangedAttackPower] += v
		case 85: // MOD_POWER_REGEN
			if m == 0 {
				s[stats.MP5] += v
			}
		case 54:
			s[stats.MeleeHit] += v
		case 55:
			s[stats.SpellHit] += v
		case 52:
			s[stats.MeleeCrit] += v
		case 57:
			s[stats.SpellCrit] += v
		case 290: // MOD_CRIT_PCT
			s[stats.MeleeCrit] += v
			s[stats.SpellCrit] += v
		case 240:
			s[stats.Expertise] += v
		case 49:
			s[stats.Dodge] += v
		case 47:
			s[stats.Parry] += v
		case 51:
			s[stats.Block] += v
		case 274:
			s[stats.BlockValue] += v
		case 34:
			s[stats.Health] += v
		case 30: // MOD_SKILL: Defense only
			if m == 95 {
				s[stats.Defense] += v
			}
		case 123: // MOD_TARGET_RESISTANCE on the magic schools
			if m&124 != 0 {
				s[stats.SpellPenetration] -= v
			}
		case 189: // MOD_RATING, by rating bit, at Forever's 10 hit, 14 crit and 10 expertise a percent
			for bit, add := range map[int32]func(){
				5:  func() { s[stats.MeleeHit] += v / core.HitRatingPerPercent },
				6:  func() {}, // ranged hit and crit ride the melee stats
				7:  func() { s[stats.SpellHit] += v / core.HitRatingPerPercent },
				8:  func() { s[stats.MeleeCrit] += v / core.CritRatingPerPercent },
				9:  func() {},
				10: func() { s[stats.SpellCrit] += v / core.CritRatingPerPercent },
				23: func() { s[stats.Expertise] += v / core.HitRatingPerPercent },
			} {
				if m&(1<<bit) != 0 {
					add()
				}
			}
		}
	}
	s[stats.SpellDamage] += damage
	s[stats.HealingPower] += healing
	return s
}

// comparableStats puts the stats that mean the same in one place: armor in Armor, and spell power in
// spell damage and healing.
func comparableStats(s stats.Stats) stats.Stats {
	s[stats.Armor] += s[stats.BonusArmor]
	s[stats.BonusArmor] = 0
	s[stats.SpellDamage] += s[stats.SpellPower]
	s[stats.HealingPower] += s[stats.SpellPower]
	s[stats.SpellPower] = 0
	return s
}

func statsString(s stats.Stats) string {
	out := ""
	for i := range stats.Len {
		if s[i] != 0 {
			out += fmt.Sprintf(" %s %g", i.StatName(), math.Round(s[i]*1000)/1000)
		}
	}
	if out == "" {
		return " none"
	}
	return out
}

// applyOnBareCharacter applies a bonus to a bare Forever character and returns the stats it added,
// or ok false when it needs more than a character (a class agent).
func applyOnBareCharacter(bonus core.ApplyEffect) (added stats.Stats, ok bool) {
	agent := &statAgent{Character: core.Character{Unit: core.Unit{Env: &core.Environment{Ruleset: proto.Ruleset_RulesetForever}}}}
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	bonus(agent)
	for i := range stats.Len {
		added[i] = agent.GetStat(i)
	}
	return added, true
}

func TestItemSetsMatchClient(t *testing.T) {
	data, err := os.ReadFile("testdata/client_item_sets.json")
	if err != nil {
		t.Fatal(err)
	}
	var client clientItemSets
	if err := json.Unmarshal(data, &client); err != nil {
		t.Fatal(err)
	}
	clientSets := map[int32]clientItemSet{}
	for _, set := range client.Sets {
		clientSets[set.ID] = set
	}

	// The client set IDs each registered set's pieces carry.
	pieceSetIDs := map[*core.ItemSet]map[int32]int{}
	for _, item := range core.ItemsByID {
		if set := core.ItemSetOf(item); set != nil && item.SetID > 0 {
			if pieceSetIDs[set] == nil {
				pieceSetIDs[set] = map[int32]int{}
			}
			pieceSetIDs[set][item.SetID]++
		}
	}

	checked := 0
	for _, set := range core.ItemSets() {
		id := set.ID
		if id == 0 {
			// The set of most of its pieces.
			most := 0
			for setID, n := range pieceSetIDs[set] {
				if n > most || (n == most && setID < id) {
					id, most = setID, n
				}
			}
		}
		if id == 0 {
			continue // a synthetic set, or one whose pieces carry no client set
		}
		clientSet, ok := clientSets[id]
		if !ok {
			t.Errorf("%s: the client's set %d has no bonuses", set.Name, id)
			continue
		}
		checked++
		pieces := set.Pieces(true)
		clientPieces := map[int32][]clientItemSetBonus{}
		for _, bonus := range clientSet.Bonuses {
			clientPieces[bonus.Pieces] = append(clientPieces[bonus.Pieces], bonus)
		}
		for _, n := range pieces {
			if _, ok := clientPieces[n]; !ok {
				t.Errorf("%s (client set %d): a %d-piece bonus under Forever, where the client has none", set.Name, id, n)
			}
		}
		for n, bonuses := range clientPieces {
			var want stats.Stats
			spells := ""
			for _, bonus := range bonuses {
				want = want.Add(clientBonusStats(bonus))
				spells += fmt.Sprintf(" %d %s;", bonus.Spell, bonus.Name)
			}
			want = comparableStats(want)
			hasStats := want != stats.Stats{}
			if !slices.Contains(pieces, n) {
				if hasStats {
					t.Errorf("%s (client set %d): no %d-piece bonus under Forever, where the client gives%s (%s)", set.Name, id, n, statsString(want), spells)
				}
				continue
			}
			if _, ok := clientSetStatExceptions[[2]int32{id, n}]; ok {
				continue
			}
			got, ok := applyOnBareCharacter(set.Bonuses[n])
			if !ok {
				if hasStats {
					t.Errorf("%s (client set %d): the %d-piece bonus needs a class agent, so its stats can't be checked: add them with agent.GetCharacter() (client%s)", set.Name, id, n, spells)
				}
				continue
			}
			got = comparableStats(got)
			if clientSet.RequiredSkill != 0 {
				// The bonus needs a profession, which a bare character lacks.
				if got != (stats.Stats{}) {
					t.Errorf("%s (client set %d): the %d-piece bonus needs skill %d, but a character without it gets%s", set.Name, id, n, clientSet.RequiredSkill, statsString(got))
				}
				continue
			}
			if got != want {
				t.Errorf("%s (client set %d): the %d-piece bonus under Forever gives%s, the client%s (%s)", set.Name, id, n, statsString(got), statsString(want), spells)
			}
		}
	}
	if checked < 150 {
		t.Errorf("checked %d sets against client %s, want every registered set with a client ID", checked, client.Build)
	}
}

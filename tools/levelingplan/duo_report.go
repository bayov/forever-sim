package main

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/priest"
)

// The duo's report per level (docs/duo_leveling_design.md, phase 3): what the follower casts and
// where its mana goes, and the duo's hours next to each of us alone.
//
// -hours plays the duo's config and any others on the same gear seeds and sessions. With -report
// it also writes the tables below as markdown, for the docs to quote: the first plan with a duo
// is the duo, and the others are its columns "alone".

// spellUse is what the follower did with one spell (one rank of it) a session.
type spellUse struct {
	casts, healing, overhealing, shielding, damage, mana float64
}

// spellRow is a spell's part of a level or band: casts and mana an hour, and its effective
// healing (shields included) an hour.
type spellRow struct {
	CastsPerHour   float64 `json:"castsPerHour"`
	ManaPerHour    float64 `json:"manaPerHour,omitempty"`
	HealingPerHour float64 `json:"healingPerHour,omitempty"`
	DamagePerHour  float64 `json:"damagePerHour,omitempty"`
}

// healFamilies are the priest's heals, in the order the report shows them.
var healFamilies = []struct {
	name string
	ids  []int32
}{
	{"Renew", rankIDs(priest.RenewRanks)},
	{"Power Word: Shield", rankIDs(priest.PowerWordShieldRanks)},
	{"Prayer of Mending", rankIDs(priest.PrayerOfMendingRanks)},
	{"Lesser Heal", rankIDs(priest.LesserHealRanks)},
	{"Heal", rankIDs(priest.HealRanks)},
	{"Flash Heal", rankIDs(priest.FlashHealRanks)},
	{"Greater Heal", rankIDs(priest.GreaterHealRanks)},
	{"Prayer of Healing", rankIDs(priest.PrayerOfHealingRanks)},
	{"Holy Nova", rankIDs(priest.HolyNovaRanks)},
}

func rankIDs[R interface{ SpellID() int32 }](ranks []R) []int32 {
	out := make([]int32, len(ranks))
	for i, r := range ranks {
		out[i] = r.SpellID()
	}
	return out
}

// spellNames names a spell ID by its spell and rank, like "Heal 3", or the spell alone for one
// without ranks. Prayer of Mending's heal is its own spell, with the rank in the action's tag.
var spellNames = func() map[int32]string {
	out := map[int32]string{5019: "Shoot", priest.PrayerOfMendingHealID: "Prayer of Mending",
		// The Undead racial's drain, which only procs.
		1260189: "Touch of the Grave", 1260198: "Touch of the Grave", 1260201: "Touch of the Grave"}
	for _, f := range healFamilies {
		for rank, id := range f.ids {
			if id != 0 {
				out[id] = fmt.Sprintf("%s %d", f.name, rank)
			}
		}
	}
	attacks := map[string][]int32{
		"Smite": priest.SmiteSpellId[:], "Holy Fire": priest.HolyFireSpellId[:], "Shadow Word: Pain": priest.ShadowWordPainSpellId[:],
		"Mind Blast": priest.MindBlastSpellId[:], "Mind Flay": priest.MindFlaySpellId[:], "Penance": priest.PenanceSpellId[:],
		"Shadow Word: Death": priest.ShadowWordDeathSpellId[:], "Devouring Plague": priest.DevouringPlagueSpellId[:],
	}
	for name, ids := range attacks {
		for rank, id := range ids {
			if id != 0 {
				out[id] = fmt.Sprintf("%s %d", name, rank)
			}
		}
	}
	return out
}()

// spellName is the action's name in the report, "" for one we leave out (an item, a melee swing).
func spellName(id *proto.ActionID) string {
	spellID := id.GetSpellId()
	if spellID == 0 {
		return ""
	}
	if spellID == priest.PrayerOfMendingHealID {
		return fmt.Sprintf("Prayer of Mending %d", max(1, id.GetTag()))
	}
	if name, ok := spellNames[spellID]; ok {
		return name
	}
	return fmt.Sprintf("spell %d", spellID)
}

// spellUses is what the player did with each spell a session, from the sim's action and resource
// metrics (totals over the sessions).
func spellUses(player *proto.UnitMetrics, sessions float64) map[string]*spellUse {
	out := map[string]*spellUse{}
	use := func(name string) *spellUse {
		if out[name] == nil {
			out[name] = &spellUse{}
		}
		return out[name]
	}
	for _, action := range player.GetActions() {
		name := spellName(action.Id)
		if name == "" {
			continue
		}
		u := use(name)
		for _, t := range action.Targets {
			u.casts += float64(t.Casts) / sessions
			u.healing += t.Healing / sessions
			u.overhealing += t.Overhealing / sessions
			u.shielding += t.Shielding / sessions
			u.damage += t.Damage / sessions
		}
	}
	for _, r := range player.GetResources() {
		if r.Type != proto.ResourceType_ResourceTypeMana || r.Gain >= 0 {
			continue
		}
		if name := spellName(r.Id); name != "" {
			use(name).mana += -r.Gain / sessions
		}
	}
	return out
}

// isHeal is whether the report's spell name is one of the heals.
func isHeal(name string) bool {
	for _, f := range healFamilies {
		if strings.HasPrefix(name, f.name+" ") {
			return true
		}
	}
	return false
}

// family is the spell's name without its rank.
func family(name string) string {
	if i := strings.LastIndexByte(name, ' '); i > 0 && strings.Trim(name[i+1:], "0123456789") == "" {
		return name[:i]
	}
	return name
}

// writeDuoReport writes the duo's tables per level and band as markdown.
func writeDuoReport(results []*planHours, path string) error {
	var duo *planHours
	var alone []*planHours
	for _, r := range results {
		if duo == nil && len(r.Levels) > 0 && r.Levels[0].Duo != nil {
			duo = r
		} else {
			alone = append(alone, r)
		}
	}
	if duo == nil {
		return fmt.Errorf("-report: none of the plans is a duo")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\nGear seeds %d to %d, %d sessions a level, seed %d. Hours %.1f ± %.1f",
		duo.Plan, duo.GearSeeds[0], duo.GearSeeds[len(duo.GearSeeds)-1], duo.Sessions, duo.Seed, duo.Hours.Mean, duo.Hours.Error)
	for _, r := range alone {
		fmt.Fprintf(&b, ", %s %.1f", r.Plan, r.Hours.Mean)
	}
	b.WriteString(".\n")
	rows := func(title string, of func(r *planHours) []hoursRow) {
		fmt.Fprintf(&b, "\n## %s\n", title)
		writeDuoTables(&b, duo, of(duo), alone, of)
	}
	rows("Bands", func(r *planHours) []hoursRow { return r.Bands })
	rows("Levels", func(r *planHours) []hoursRow { return r.Levels })
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func levelName(row hoursRow) string {
	if row.To > row.Level {
		return fmt.Sprintf("%d-%d", row.Level, row.To)
	}
	return fmt.Sprint(row.Level)
}

func writeDuoTables(b *strings.Builder, duo *planHours, rows []hoursRow, alone []*planHours, of func(r *planHours) []hoursRow) {
	// The same levels of a plan alone, by first level.
	aloneAt := func(r *planHours, row hoursRow) *hoursRow {
		for _, a := range of(r) {
			if a.Level == row.Level && a.To == row.To {
				return &a
			}
		}
		return nil
	}

	b.WriteString("\nHours and pace. Deaths are while we play the level (the warrior's, then the priest's).\n\n")
	b.WriteString("| Level | Duo h |")
	for _, r := range alone {
		fmt.Fprintf(b, " %s h |", r.Plan)
	}
	b.WriteString(" Kills/h | Mobs a pull | Deaths | Warrior eats | Warrior waits | Warrior food | Priest drinks | Drinks | Threat passes/h |\n|---|---|")
	b.WriteString(strings.Repeat("---|", len(alone)+9) + "\n")
	for _, row := range rows {
		d := row.Duo
		fmt.Fprintf(b, "| %s | %.2f |", levelName(row), row.Hours.Mean)
		for _, r := range alone {
			if a := aloneAt(r, row); a != nil {
				fmt.Fprintf(b, " %.2f |", a.Hours.Mean)
			} else {
				b.WriteString(" - |")
			}
		}
		fmt.Fprintf(b, " %.0f | %.1f | %.1f / %.1f | %.0f%% | %.0f%% | %.1f | %.1f%% | %.1f | %.0f |\n", row.MobsPerHour, row.MobsPerPull,
			row.Deaths.Mean, d.FollowerDeaths, d.LeadEatShare*100, d.LeadWaitShare*100, d.LeadFood, d.FollowerDrinkShare*100, d.FollowerDrinks,
			d.ThreatPassesPerHour)
	}

	b.WriteString("\nThe priest's mana an hour: spent on heals and on the rest, and where it came from (in the five-second rule, " +
		"outside it, drinks, Thrill, the rest). Its output: damage and effective healing (shields included) an hour, " +
		"healing's part of the two, overheal, and its part of the duo's damage.\n\n")
	b.WriteString("| Level | Mana spent | On heals | Casting regen | Regen | Drinks | Thrill | Other | Damage/h | Healing/h | Healing part | Overheal | Damage part |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, row := range rows {
		d := row.Duo
		m := d.Mana
		// A tiny negative rest (rounding in the mana bar) would print as "-0".
		m.Other = max(0, m.Other)
		fmt.Fprintf(b, "| %s | %.0f | %.0f%% | %.0f | %.0f | %.0f | %.0f | %.0f | %.0f | %.0f | %.0f%% | %.0f%% | %.0f%% |\n", levelName(row),
			d.ManaSpentPerHour, d.HealManaShare*100, m.RegenCasting, m.RegenNotCasting, m.Drinks, m.Thrill, m.Other,
			d.FollowerDamagePerHour, d.EffectiveHealingPerHour, d.HealingOutputShare*100, d.OverhealShare*100, d.FollowerDamageShare*100)
	}

	b.WriteString("\nHeals cast an hour, by rank (rank: casts), and the attacks' casts an hour.\n\n")
	var heals, attacks []string
	seen := map[string]bool{}
	for _, row := range rows {
		for name, s := range row.Duo.Spells {
			f := family(name)
			if seen[f] || s.CastsPerHour == 0 {
				continue
			}
			seen[f] = true
			if isHeal(name) {
				heals = append(heals, f)
			} else {
				attacks = append(attacks, f)
			}
		}
	}
	order := func(name string) int {
		for i, f := range healFamilies {
			if f.name == name {
				return i
			}
		}
		return len(healFamilies)
	}
	sort.SliceStable(heals, func(i, j int) bool { return order(heals[i]) < order(heals[j]) })
	slices.Sort(attacks)
	fmt.Fprintf(b, "| Level | %s | %s |\n|---|%s\n", strings.Join(heals, " | "), strings.Join(attacks, " | "), strings.Repeat("---|", len(heals)+len(attacks)))
	for _, row := range rows {
		fmt.Fprintf(b, "| %s |", levelName(row))
		for _, f := range heals {
			fmt.Fprintf(b, " %s |", rankCell(row.Duo.Spells, f, true))
		}
		for _, f := range attacks {
			fmt.Fprintf(b, " %s |", rankCell(row.Duo.Spells, f, false))
		}
		b.WriteString("\n")
	}
}

// rankCell is a spell's casts an hour, by rank from the highest when byRank is set, like
// "4: 6.1, 3: 2.0", or "-" when we never cast it.
func rankCell(spells map[string]spellRow, f string, byRank bool) string {
	type rank struct {
		name  string
		casts float64
	}
	var ranks []rank
	total := 0.0
	for name, s := range spells {
		if family(name) == f && s.CastsPerHour > 0 {
			ranks = append(ranks, rank{strings.TrimPrefix(name, f+" "), s.CastsPerHour})
			total += s.CastsPerHour
		}
	}
	if total < 0.05 {
		return "-"
	}
	if !byRank {
		return fmt.Sprintf("%.1f", total)
	}
	sort.Slice(ranks, func(i, j int) bool {
		if len(ranks[i].name) != len(ranks[j].name) {
			return len(ranks[i].name) > len(ranks[j].name)
		}
		return ranks[i].name > ranks[j].name
	})
	var parts []string
	for _, r := range ranks {
		if r.casts >= 0.05 {
			parts = append(parts, fmt.Sprintf("%s: %.1f", r.name, r.casts))
		}
	}
	return strings.Join(parts, ", ")
}

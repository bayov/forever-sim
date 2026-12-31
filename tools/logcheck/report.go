package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	googleproto "google.golang.org/protobuf/proto"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/sim/core/stats"
)

// report prints what logcheck found. Every line that the sim can't explain also goes in
// flagged, which the report repeats at the end.
type report struct {
	cl   *combatLog
	ex   *export
	char *character
	// sheetPlayer is the sim's player with the gear we wore when the sheet was read, or nil
	// when that's the window's gear (useSheetGear).
	sheetPlayer *proto.Player
	// sheetWeapon is the main hand we held when the sheet was read when it has no weapon skill,
	// like a fishing pole. The sheet's melee crit then says nothing about the sim's.
	sheetWeapon string
	tables      *clientTables
	logPath     string
	minAttempts int
	flagged     []finding
	// missing holds the spells the sim doesn't have, printed once for the whole report.
	missing map[string]bool
	// aliased holds the sim spells we matched to a log spell of another ID, printed once.
	aliased  map[int32]bool
	logNames map[int32]string
	// pooled holds each ability's hits from every mob level, in the order we first met them.
	pooled      map[abilityKey]*pooledHits
	pooledOrder []abilityKey
	// rounding is how the server turns the raw field into whole points: "floor" or "round".
	rounding string
	// behind is -behind: every run stands behind the mob, whatever the log says.
	behind bool
	// sheetChecked says we printed a sheet check already, for an earlier set of gear.
	sheetChecked bool
	// buffsLine is the last line of buffs from others we printed, so a set of gear with the
	// same buffs doesn't print it again.
	buffsLine string
}

// toWhole turns a sim hit into the whole points the log's raw field would show.
//
// The beta truncates the raw field, as far as we can tell (2026-10-13): with the sheet's spell
// power the sim gives Flame Shock ticks 21.7, Flametongue Totem's attack 8.8 and Flame Shock's
// direct hit 64.3, and the log has raw 21, 8 and 64 on every hit.
//
// A spell's roll is whole before that (sim.Roll rounds it, as the game does), so a rolled hit
// shows its roll plus the whole part of its spell power bonus.
//
// The amount the mob takes is rounded up with a chance equal to the fraction (9 on 79% of the
// 8.8 hits), so on average it's the unrounded hit, like the sim's damage.
func (r *report) toWhole(v float64) float64 {
	if r.rounding == "round" {
		return math.Round(v)
	}
	// A hair over, so 8.9999999 from float sums still counts as 9.
	return math.Floor(v + 1e-6)
}

// gearSets lists the sets of gear the sim follows in the window, when there's more than one.
func (r *report) gearSets(sets []*gearSet) {
	if len(sets) < 2 {
		return
	}
	window := r.cl.to.Sub(r.cl.from)
	swaps := 0
	for _, set := range sets {
		for _, s := range set.spans {
			if s[0] > 0 && s[0] < window {
				swaps++
			}
		}
	}
	fmt.Printf("Gear    the sim follows %d gear swaps in the window, in %d sets, each simmed for the whole window and counted while we wore it:\n", swaps, len(sets))
	for _, line := range setLines(sets, window) {
		fmt.Printf("  %s\n", line)
	}
	for _, set := range sets[1:] {
		for _, note := range set.char.notes {
			if !slices.Contains(sets[0].char.notes, note) {
				fmt.Printf("  note (%s): %s\n", filepath.Base(set.ex.path), note)
			}
		}
	}
	fmt.Println()
}

func (r *report) header() {
	fmt.Printf("Log     %s\n", r.logPath)
	fmt.Printf("Window  %s to %s (%s)\n", r.cl.from.Format(stampFormat), r.cl.to.Format(stampFormat), r.cl.to.Sub(r.cl.from).Round(time.Second))
	gap := r.cl.to.Sub(r.ex.time)
	when := fmt.Sprintf("%s before the window ends", gap.Round(time.Minute))
	if gap < 0 {
		when = fmt.Sprintf("%s after the window ends", (-gap).Round(time.Minute))
	}
	fmt.Printf("Export  %s (%s, %s)\n", filepath.Base(r.ex.path), r.ex.When.Date, when)
	p := r.char.player
	fmt.Printf("Sim     level %d %s %s, talents %s, %s and %s, client tables %s\n",
		p.Level, strings.TrimPrefix(p.Race.String(), "Race"), strings.TrimPrefix(p.Class.String(), "Class"),
		p.TalentsString, p.Profession1, p.Profession2, r.tables.build)
	for _, note := range r.char.notes {
		fmt.Printf("  note: %s\n", note)
	}
	fmt.Println()
}

// sheetStats are the sim's stats for our character with extra stats on top.
func (r *report) sheetStats(extra stats.Stats) (stats.Stats, error) {
	player := r.char.player
	if r.sheetPlayer != nil {
		player = r.sheetPlayer
	}
	return r.playerStats(player, extra)
}

// playerStats are the sim's stats for the player with extra stats on top.
func (r *report) playerStats(player *proto.Player, extra stats.Stats) (stats.Stats, error) {
	c := &character{player: googleproto.Clone(player).(*proto.Player)}
	// Under Forever the sim takes bonus stats like gear, whose crit goes on melee and spells
	// alike. A buff's crit is with everything too, so it goes in once.
	extra[stats.SpellCrit] = 0
	c.addBonusStats(extra)
	result := core.ComputeStats(&proto.ComputeStatsRequest{
		Raid:    core.SinglePlayerRaidProto(c.player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Ruleset: proto.Ruleset_RulesetForever,
	})
	if result.ErrorResult != "" {
		return stats.Stats{}, errors.New(result.ErrorResult)
	}
	return stats.FromFloatArray(result.RaidStats.Parties[0].Players[0].FinalStats.Stats), nil
}

// useSheetGear sets sheetPlayer when we wore other gear when the sheet was read than in the
// window, so the sheet check compares the sheet with the gear it was read with. The window's
// replay keeps the window's gear.
func (r *report) useSheetGear() error {
	if r.ex.SheetGear == nil || slices.Equal(r.ex.SheetGear, r.ex.Gear) {
		return nil
	}
	ex := *r.ex
	ex.Gear = r.ex.SheetGear
	c, err := buildPlayer(&ex, r.tables)
	if err != nil {
		return err
	}
	p := googleproto.Clone(r.char.player).(*proto.Player)
	p.Equipment = c.player.Equipment
	p.BonusStats = c.player.BonusStats
	// The sheet shows our real weapon skill even when the replay assumes full skill.
	setSkillGaps(p, &ex)
	r.sheetPlayer = p

	var changed []string
	for i, item := range r.ex.SheetGear {
		var now exportItem
		if i < len(r.ex.Gear) {
			now = r.ex.Gear[i]
		}
		if item.ID != now.ID {
			changed = append(changed, fmt.Sprintf("%s in place of %s", gearName(item), gearName(now)))
		}
	}
	// Slot 16 is the main hand.
	if len(r.ex.SheetGear) >= 16 {
		if mainHand := r.ex.SheetGear[15]; mainHand.ID != 0 && weaponSkillName(core.ItemsByID[mainHand.ID]) == "" {
			r.sheetWeapon = gearName(mainHand)
		}
	}
	if len(changed) > 0 {
		fmt.Printf("The sheet was read with other gear, and the sheet check uses it: %s\n", strings.Join(changed, ", "))
	}
	return nil
}

func gearName(item exportItem) string {
	if item.ID == 0 {
		return "nothing"
	}
	return fmt.Sprintf("%s (%d)", item.Name, item.ID)
}

// sheet compares the export's character sheet with the sim's stats for the same character,
// with the buffs that were up when BayovCore read the sheet (buffs.go).
func (r *report) sheet() {
	unbuffed, err := r.playerStats(r.char.player, stats.Stats{})
	if err != nil {
		fmt.Println("Sheet check failed:", err)
		return
	}
	r.char.unbuffed = unbuffed
	if err := r.useSheetGear(); err != nil {
		fmt.Println("Sheet check failed:", err)
		return
	}
	base, err := r.sheetStats(stats.Stats{})
	if err != nil {
		fmt.Println("Sheet check failed:", err)
		return
	}
	ids := buffIDs(r.ex.Buffs)
	s, err := r.sheetStats(r.tables.buffTotal(ids, nil, base, r.char.camp))
	if err != nil {
		fmt.Println("Sheet check failed:", err)
		return
	}

	sheet := func(path ...string) (float64, bool) {
		var value any
		raw, ok := r.ex.Stats[path[0]]
		if !ok || json.Unmarshal(raw, &value) != nil {
			return 0, false
		}
		for _, key := range path[1:] {
			m, ok := value.(map[string]any)
			if !ok {
				return 0, false
			}
			value = m[key]
		}
		n, ok := value.(float64)
		return n, ok
	}
	attackPower := func() (float64, bool) {
		base, ok := sheet("attackPower", "base")
		pos, _ := sheet("attackPower", "pos")
		neg, _ := sheet("attackPower", "neg")
		return base + pos + neg, ok
	}

	form := ""
	for _, id := range ids {
		if r.tables.isForm(id) {
			form = r.tables.spellNames[id]
		}
	}
	// The Camp Chair shows as 2% more crit on the sheet than the sim has (buffs.go).
	if crit, ok := sheet("crit"); ok && form == "" && slices.Contains(ids, campBenefits) &&
		crit-(s[stats.MeleeCrit]-0.04*r.mainHandSkillGap()) >= 0.75*campChairCrit {
		r.char.camp.chair = true
	}
	// The Enchanted Lute shows as its amount more on every stat (buffs.go). Agility and Stamina
	// are the two rows other camp items don't touch.
	lute := luteBuff(r.ex.Who.Level)[stats.Agility]
	if agility, ok := sheet("agility", "effective"); ok && lute > 0 && slices.Contains(ids, campBenefits) &&
		!r.tables.hasMarkOfTheWild(ids) && agility-s[stats.Agility] >= 0.75*lute {
		if stamina, ok := sheet("stamina", "effective"); ok && stamina-s[stats.Stamina] >= 0.75*lute {
			r.char.camp.lute = true
		}
	}
	if r.char.camp.chair || r.char.camp.lute {
		r.char.camp.level = r.ex.Who.Level
		if s, err = r.sheetStats(r.tables.buffTotal(ids, nil, base, r.char.camp)); err != nil {
			fmt.Println("Sheet check failed:", err)
			return
		}
	}

	var out strings.Builder
	fmt.Fprintln(&out, "Sheet check (the export's sheet against the sim with the buffs up at export time)")
	fmt.Fprintf(&out, "  %-14s %8s %8s %8s\n", "", "sheet", "sim", "diff")
	var off []string
	gaps := ""
	rows := []struct {
		name  string
		sim   float64
		sheet func() (float64, bool)
	}{
		{"Strength", s[stats.Strength], func() (float64, bool) { return sheet("strength", "effective") }},
		{"Agility", s[stats.Agility], func() (float64, bool) { return sheet("agility", "effective") }},
		{"Stamina", s[stats.Stamina], func() (float64, bool) { return sheet("stamina", "effective") }},
		{"Intellect", s[stats.Intellect], func() (float64, bool) { return sheet("intellect", "effective") }},
		{"Spirit", s[stats.Spirit], func() (float64, bool) { return sheet("spirit", "effective") }},
		{"Health", s[stats.Health], func() (float64, bool) { return sheet("health") }},
		{"Mana", s[stats.Mana], func() (float64, bool) { return sheet("mana") }},
		{"Armor", s[stats.Armor], func() (float64, bool) { return sheet("armor", "effective") }},
		{"Attack power", s[stats.AttackPower], attackPower},
		{"Melee crit %", s[stats.MeleeCrit] - 0.04*r.mainHandSkillGap(), func() (float64, bool) { return sheet("crit") }},
		{"Spell crit %", s[stats.SpellCrit], func() (float64, bool) { return sheet("spellCrit", "nature") }},
		{"Dodge %", s[stats.Dodge], func() (float64, bool) { return sheet("dodge") }},
		{"Nature power", s[stats.SpellPower] + s[stats.SpellDamage] + s[stats.NaturePower], func() (float64, bool) { return sheet("spellDamage", "nature") }},
	}
	for _, row := range rows {
		want, ok := row.sheet()
		if !ok {
			continue
		}
		if row.name == "Melee crit %" && r.sheetWeapon != "" {
			// On Nov 25 the sheet read with a fishing pole had 5.3 to 5.7% less melee crit than
			// the sim's empty main hand, and nothing else off.
			fmt.Fprintf(&out, "  %-14s %8.2f  not checked, read with %s in the main hand\n", row.name, want, r.sheetWeapon)
			continue
		}
		diff := row.sim - want
		mark := ""
		if math.Abs(diff) > 0.05 {
			mark = "  <-"
			off = append(off, fmt.Sprintf("%s %+.2f", row.name, diff))
		}
		fmt.Fprintf(&out, "  %-14s %8.2f %8.2f %+8.2f%s\n", row.name, want, row.sim, diff, mark)
	}
	added, left := r.exportBuffs(ids)
	if len(added) > 0 {
		fmt.Fprintf(&out, "  Buffs up with the sheet, in the sim: %s\n", strings.Join(added, ", "))
	}
	if len(left) > 0 {
		fmt.Fprintf(&out, "  Buffs up with the sheet, no stats in the sim: %s\n", strings.Join(left, ", "))
	}
	if form != "" {
		// A form changes the sheet in ways the sim doesn't follow, so a gap says nothing.
		fmt.Fprintf(&out, "  The sheet was read in %s, so we don't check it.\n", form)
	} else if len(off) > 0 {
		// Every damage row depends on these stats, so a gap here explains damage flags
		// below before any sim formula does.
		what := fmt.Sprintf("the sim's character with the buffs up at export time differs from the sheet (%s). It's a gap in the sim's character or a buff we don't know, and it moves the damage rows", strings.Join(off, ", "))
		if len(left) > 0 {
			what += fmt.Sprintf(". Buffs with no stats in the sim: %s", strings.Join(left, ", "))
		}
		fmt.Fprintf(&out, "  WARNING: %s.\n", what)
		gaps = what
	}
	fmt.Fprintln(&out)
	// A window with gear swaps checks the sheet of each set. The first one prints the whole
	// table, and the others only their gaps in a line.
	if r.sheetChecked {
		switch {
		case form != "":
			fmt.Printf("Sheet check: not checked, read in %s\n\n", form)
		case len(off) == 0:
			fmt.Print("Sheet check: no gaps\n\n")
		default:
			fmt.Printf("Sheet check: %s\n\n", strings.Join(off, ", "))
		}
	} else {
		fmt.Print(out.String())
	}
	r.sheetChecked = true
	if gaps != "" {
		r.flagged = append(r.flagged, finding{Kind: "sheet", What: gaps})
	}
}

// exportBuffs names the buffs the history record says were up with the sheet: the ones whose
// stats the sim got, and the rest.
func (r *report) exportBuffs(ids []int32) (added, left []string) {
	for _, id := range ids {
		name := r.tables.spellNames[id]
		if name == "" {
			name = "spell"
		}
		label := fmt.Sprintf("%s (%d)", name, id)
		switch {
		case id == campBenefits:
			var with []string
			if r.char.camp.chair {
				with = append(with, "Camp Chair")
			}
			if r.char.camp.lute {
				with = append(with, "Enchanted Lute")
			}
			if len(with) == 0 {
				left = append(left, label+" with no camp item we know")
			} else {
				added = append(added, label+" with the "+strings.Join(with, " and "))
			}
		case r.tables.hasBuffStats(id):
			added = append(added, label)
		default:
			left = append(left, label)
		}
	}
	return added, left
}

// windowBuffs says which buffs from others the sim gives us in the window, and for how long.
func (r *report) windowBuffs(steps []buffStep) {
	up := map[int32]time.Duration{}
	window := r.cl.to.Sub(r.cl.from)
	for i, step := range steps {
		end := window
		if i+1 < len(steps) {
			end = steps[i+1].at
		}
		for _, id := range step.ids {
			up[id] += end - step.at
		}
	}
	if len(up) == 0 {
		return
	}
	var names []string
	for _, id := range slices.Sorted(maps.Keys(up)) {
		names = append(names, fmt.Sprintf("%s (%d) %.0f%%", r.tables.spellNames[id], id, 100*up[id].Seconds()/window.Seconds()))
	}
	line := fmt.Sprintf("Buffs from others the sim gives us in the window, with the share of it they were up: %s\n\n", strings.Join(names, ", "))
	if line != r.buffsLine {
		fmt.Print(line)
		r.buffsLine = line
	}
}

// exportChanges warns when the character changed during the window in a way the sim can't
// follow, like a level up, a weapon skill up, a gear swap or a respec.
//
// The combat log has no level or skill (the level field on our own lines is our item level),
// so we compare the exports taken around the window. A change between two pasted exports
// happened somewhere between them, so it may have been during the window or outside it. On
// 10-10, Unarmed went from 85 at 21:30 to 147 at 23:14, which covers the whole 21:32 to 22:16
// window, so its glance and parry rates mix every skill in between.
//
// BayovCore's history records each change within a few seconds of when it happened, so between
// two history records we can say when, and a change recorded after the window ends didn't
// happen in it. A weapon skill has a record for each point, so we sum those into one line per
// skill.
//
// With followGear, the sim follows the gear swaps between two history records (gearSets), so
// those are no warning.
func (r *report) exportChanges(exports []*export, followGear bool) {
	from, to := r.cl.from, r.cl.to
	if len(exports) == 0 || exports[0].time.After(from) {
		fmt.Println("note: no export from before the window starts, so a change early in the window doesn't show")
	}
	if len(exports) == 0 || exports[len(exports)-1].time.Before(to) {
		fmt.Println("note: no export from after the window ends, so a change late in the window doesn't show")
	}
	skills := map[string]skillChange{}
	var skillOrder []string
	for i := 1; i < len(exports); i++ {
		a, b := exports[i-1], exports[i]
		exact := a.history && b.history
		// The change happened at most historySettle before its record. The audit ends a window
		// that long before the record, so that change isn't in the window.
		if exact && !b.time.Add(-historySettle).Before(to) {
			continue
		}
		changes, skillUps := exportChanges(a, b)
		if exact && followGear {
			changes = otherChanges(a, b)
		}
		for name, up := range skillUps {
			if seen, ok := skills[name]; ok {
				up.from = seen.from
			} else {
				skillOrder = append(skillOrder, name)
			}
			skills[name] = up
		}
		if len(changes) == 0 {
			continue
		}
		var what string
		if exact {
			what = fmt.Sprintf("the character changed at %s, so the sim's character may not match all of the window: %s",
				b.time.Format(stampFormat), strings.Join(changes, ", "))
		} else {
			what = fmt.Sprintf("the character changed between the exports at %s and %s, which overlap the window, so the sim's character may not match all of it: %s",
				a.time.Format(stampFormat), b.time.Format(stampFormat), strings.Join(changes, ", "))
		}
		fmt.Printf("WARNING: %s.\n", what)
		r.flagged = append(r.flagged, finding{Kind: "change", What: what})
	}
	if len(skillOrder) > 0 {
		slices.Sort(skillOrder)
		span := fmt.Sprintf("between %s and %s, around the window", exports[0].time.Format(stampFormat), exports[len(exports)-1].time.Format(stampFormat))
		if exports[0].history && exports[len(exports)-1].history {
			span = "during the window"
		}
		var ups []string
		for _, name := range skillOrder {
			up := skills[name]
			ups = append(ups, fmt.Sprintf("%s %d to %d of %d", name, up.from, up.to, up.max))
		}
		what := fmt.Sprintf("weapon skill went up %s, so its misses, dodges, parries, glances and crits mix the skills in between: %s",
			span, strings.Join(ups, ", "))
		fmt.Printf("WARNING: %s.\n", what)
		r.flagged = append(r.flagged, finding{Kind: "change", What: what})
	}
	fmt.Println()
}

// weaponSkills warns when a weapon we swung in the window is below the most skill for our level.
//
// The sim plays the whole window at the export's skill, and its miss, dodge, parry, glance and
// crit chances follow it (Player.main_hand_skill_gap). But skill goes up as we swing, and a low
// skill rises fast: on 10-10 Unarmed went from 85 at 21:30 to 147 at 23:14. So the warning
// goes in the flagged list ahead of the melee rows it moves.
//
// The export has our skill at export time. Skill only goes up, so an export from after the
// window has the most we could have had during it, and one from before has the least.
func (r *report) weaponSkills(fullSkill bool) {
	swings := 0
	for _, e := range r.cl.events {
		if e.srcGUID == r.cl.me && (e.kind == "SWING_DAMAGE" || e.kind == "SWING_MISSED") {
			swings++
		}
	}
	if swings == 0 {
		return
	}
	skills := map[string][2]int{}
	for _, skill := range r.ex.Skills {
		skills[skill.Name] = [2]int{skill.Rank, skill.Max}
	}
	var low []string
	hands := []struct {
		slot proto.ItemSlot
		name string
	}{{proto.ItemSlot_ItemSlotMainHand, "main hand"}, {proto.ItemSlot_ItemSlotOffHand, "off hand"}}
	for _, hand := range hands {
		item, ok := core.ItemsByID[r.char.player.Equipment.Items[hand.slot].Id]
		if !ok {
			continue
		}
		// A shield or held off hand item has no skill name, so it never shows up here.
		name := weaponSkillName(item)
		if s, ok := skills[name]; ok && s[0] < s[1] {
			low = append(low, fmt.Sprintf("%s %d of %d (%s in the %s)", name, s[0], s[1], item.Name, hand.name))
		}
	}
	if len(low) == 0 {
		return
	}

	when := "taken inside the window"
	switch {
	case r.ex.time.After(r.cl.to):
		when = "taken after the window, so at most this during it"
	case r.ex.time.Before(r.cl.from):
		when = "taken before the window, so at least this during it"
	}
	effect := "The sim plays the whole window at this skill, but skill goes up as we swing, so a skill up in the window leaves the log with fewer misses, dodges, parries and glances than the sim"
	if fullSkill {
		effect = "The sim runs at full skill (-full-skill), so every melee row reads off"
	}
	what := fmt.Sprintf("weapon skill below the most for our level: %s, from the export %s, with %d swings in the window. %s",
		strings.Join(low, ", "), when, swings, effect)
	fmt.Printf("WARNING: %s.\n\n", what)
	r.flagged = append(r.flagged, finding{Kind: "skill", What: what})
}

// mainHandSkillGap is how far the main hand's weapon skill is below the most for our level.
// The client's sheet takes 0.04% crit off for each point, and the sim's crit stat doesn't (its
// attack table does).
func (r *report) mainHandSkillGap() float64 {
	if r.sheetPlayer != nil {
		return float64(r.sheetPlayer.MainHandSkillGap)
	}
	return float64(r.char.player.MainHandSkillGap)
}

// logNotes lists what in the log the sim doesn't have: gear swaps or stat buffs, and buffs
// from other players.
func (r *report) logNotes() {
	// Each of our casts carries our max health, attack power, spell power, armor and item
	// level. A change shows a gear swap, a stat buff or a level up (tools/combat_log/gear.py).
	var changes []string
	last, lastItemLevel, lastHealth := "", "", 0
	for _, e := range r.cl.events {
		if e.kind != "SPELL_CAST_SUCCESS" || e.srcGUID != r.cl.me || len(e.f) <= spellInfo+infoLevel {
			continue
		}
		f := e.f[spellInfo:]
		now := fmt.Sprintf("max health %s, AP %s, SP %s, armor %s, item level %s", f[3], f[4], f[5], f[6], f[infoLevel])
		if last != "" && now != last {
			// A level up raises our max health without changing our gear, but so does a
			// Stamina buff.
			why := ""
			health, _ := strconv.Atoi(f[3])
			if f[infoLevel] == lastItemLevel && health > lastHealth {
				why = ", same item level: a level up or a buff"
			}
			changes = append(changes, fmt.Sprintf("%s %s (%s%s)", e.t.Format("15:04:05"), now, e.spell, why))
		}
		last, lastItemLevel = now, f[infoLevel]
		lastHealth, _ = strconv.Atoi(f[3])
	}
	if len(changes) > 0 {
		fmt.Printf("Our logged stats changed %d times in the window (gear swaps, stat buffs or level ups):\n", len(changes))
		for i, change := range changes {
			if i == 8 {
				fmt.Printf("  and %d more\n", len(changes)-i)
				break
			}
			fmt.Printf("  %s\n", change)
		}
	}

	others := map[string]int{}
	for _, e := range r.cl.events {
		if e.kind == "SPELL_AURA_APPLIED" && e.dstGUID == r.cl.me && !r.cl.ours[e.srcGUID] && !isCreature(e.srcGUID) {
			others[e.spell]++
		}
	}
	if len(others) > 0 {
		var names []string
		for name, n := range others {
			names = append(names, fmt.Sprintf("%s x%d", name, n))
		}
		slices.Sort(names)
		fmt.Printf("Buffs from other players: %s\n", strings.Join(names, ", "))
	}
	fmt.Println()
}

func (r *report) name(key abilityKey) string {
	if key.spell == 0 {
		return "Melee"
	}
	name := r.logName(key.spell)
	if name == "" {
		name = r.tables.spellNames[key.spell]
	}
	if name == "" {
		name = "?"
	}
	name = fmt.Sprintf("%s (%d)", name, key.spell)
	if key.periodic {
		name += " ticks"
	}
	return name
}

// logName is the spell's name in the log, or "" when the log never has it.
func (r *report) logName(id int32) string {
	if r.logNames == nil {
		r.logNames = map[int32]string{}
		for _, e := range r.cl.events {
			if e.spellID != 0 {
				r.logNames[e.spellID] = e.spell
			}
		}
	}
	return r.logNames[id]
}

// nameAliases pairs the client's name for a sim spell with the name the log gives the same
// thing under another ID.
var nameAliases = map[string]string{
	"Flametongue Totem Proc": "Flametongue Attack",
	// The sim keys the imbue's proc under the imbue's rank (Flametongue Weapon 8024 and up).
	"Flametongue Weapon": "Flametongue Attack",
}

// matchByName files the sim's results under the log's spell when the two use different IDs
// for the same thing.
//
// The sim often keeps one ID for a spell where the client logs another. Windfury Weapon's
// attacks are 8232 in the sim and 439440 in the log, for example. When a spell is only in the
// sim and a spell of the same client name is only in the log, we take them as one.
func (r *report) matchByName(logKeys, simKeys map[abilityKey]*tally) map[abilityKey]*tally {
	logOnly := map[string]abilityKey{}
	for key := range logKeys {
		if _, ok := simKeys[key]; !ok && key.spell != 0 {
			logOnly[fmt.Sprintf("%s/%t", r.logName(key.spell), key.periodic)] = key
		}
	}
	matched := map[abilityKey]*tally{}
	for key, t := range simKeys {
		if _, ok := logKeys[key]; ok || key.spell == 0 {
			matched[key] = t
			continue
		}
		name := r.tables.spellNames[key.spell]
		if alias, ok := nameAliases[name]; ok {
			name = alias
		}
		logKey, ok := logOnly[fmt.Sprintf("%s/%t", name, key.periodic)]
		if !ok {
			matched[key] = t
			continue
		}
		if !r.aliased[key.spell] {
			r.aliased[key.spell] = true
			fmt.Printf("  the sim's %s (%d) is the log's %s\n", r.tables.spellNames[key.spell], key.spell, r.name(logKey))
		}
		if m := matched[logKey]; m != nil {
			merged := &tallies{byLevel: map[int]map[abilityKey]*tally{0: {logKey: m}}, whiteLanded: map[int]int{}}
			merged.merge(&tallies{byLevel: map[int]map[abilityKey]*tally{0: {logKey: t}}, whiteLanded: map[int]int{}})
			matched[logKey] = merged.byLevel[0][logKey]
		} else {
			matched[logKey] = t
		}
	}
	return matched
}

// level prints the comparison for the mobs of one level.
func (r *report) level(p *plan, logT, simT *tallies, rs *replayStats) {
	var inCombat time.Duration
	names := map[string]int{}
	for _, f := range p.fights {
		inCombat += f.end.Sub(f.start)
		names[f.name]++
	}
	var mobs []string
	for name, n := range names {
		mobs = append(mobs, fmt.Sprintf("%s x%d", name, n))
	}
	slices.Sort(mobs)
	fmt.Printf("=== Level %d mobs: %d fights, %s in combat (%s)\n", p.level, len(p.fights), inCombat.Round(time.Second), strings.Join(mobs, ", "))
	runs := float64(simT.iterations)
	fmt.Printf("Replayed %d casts a run in %d runs, %.0f%% of them late (cast after a retry), mob hits on us %.1f a minute\n",
		len(p.casts), simT.iterations, 100*float64(rs.late)/math.Max(1, float64(rs.cast)), p.hitsPerMinute)
	r.meleeSide(p, simT.iterations)
	var missing []string
	for name, id := range rs.missing {
		if !r.missing[name] {
			missing = append(missing, fmt.Sprintf("%s (%d)", name, id))
			r.missing[name] = true
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		fmt.Printf("  not replayed, the sim doesn't have: %s\n", strings.Join(missing, ", "))
	}
	for name, n := range rs.failed {
		fmt.Printf("  %s failed to cast %.1f times a run\n", name, float64(n)/runs)
	}

	logKeys := logT.byLevel[p.level]
	simKeys := r.matchByName(logKeys, simT.byLevel[p.level])
	var keys []abilityKey
	for key, t := range logKeys {
		if t.attempts >= r.minAttempts {
			keys = append(keys, key)
		}
	}
	slices.SortFunc(keys, func(a, b abilityKey) int { return logKeys[b].attempts - logKeys[a].attempts })

	// A spell we cast can log its damage under another ID (Fire Nova casts 408342 and hits
	// with 408424), so we go by name.
	casts := map[string]bool{}
	for _, c := range p.casts {
		casts[c.name] = true
	}

	for _, key := range keys {
		lt, st := logKeys[key], simKeys[key]
		if st == nil {
			st = newTally()
		}
		name := r.name(key)
		fmt.Printf("\n%s: log %d, sim %.1f a run\n", name, lt.attempts, float64(st.attempts)/runs)
		if st.attempts == 0 {
			r.flag(p.level, name, "never", "the sim never did it")
			continue
		}
		fmt.Printf("  %-8s %5s %7s %13s %8s %7s\n", "", "log", "", "log 95% CI", "sim", "p")
		for _, outcome := range outcomeOrder {
			k := lt.outcomes[outcome]
			simRate := float64(st.outcomes[outcome]) / float64(st.attempts)
			if k == 0 && simRate < 0.005 {
				continue
			}
			lo, hi := wilson(k, lt.attempts)
			pValue := binomialP(k, lt.attempts, simRate)
			mark := pMark(pValue)
			// A hit is what's left after the other outcomes, so its row only repeats theirs.
			if outcome == "hit" {
				mark = ""
			}
			fmt.Printf("  %-8s %5d %6.1f%% %5.1f-%5.1f%% %7.1f%% %7s%s\n", outcome, k, 100*float64(k)/float64(lt.attempts), 100*lo, 100*hi, 100*simRate, pString(pValue), mark)
			if mark == " !!" {
				r.flag(p.level, name, outcome, fmt.Sprintf("%s %d of %d (%.1f%%), the sim gives %.1f%%", outcome, k, lt.attempts, 100*float64(k)/float64(lt.attempts), 100*simRate))
			}
		}

		if ls, exact := spreadOf(lt.raw), spreadOf(st.raw); ls.n > 0 && exact.n > 0 {
			// The log has whole points, so we turn the sim's hits into whole points the way
			// the server does (-rounding) and compare those.
			whole := make([]float64, len(st.raw))
			for i, v := range st.raw {
				whole[i] = r.toWhole(v)
			}
			ss := spreadOf(whole)
			outside := 0
			for _, v := range lt.raw {
				if v < ss.min || v > ss.max {
					outside++
				}
			}
			// The averages tell more than the range.
			pValue := 1.0
			if gap, se := math.Abs(ls.mean()-ss.mean()), math.Sqrt(ss.variance()/float64(ls.n)); se > 0 {
				pValue = 2 * (1 - normalCDF(gap/se))
			} else if gap > 1e-9 {
				pValue = 0
			}
			mark := pMark(pValue)
			if outside > 0 {
				mark = " !!"
			}
			fmt.Printf("  raw      log %.0f-%.0f (avg %.1f)   sim %.0f-%.0f (avg %.1f, %.1f-%.1f before %s)   %d outside, avg p %s%s\n",
				ls.min, ls.max, ls.mean(), ss.min, ss.max, ss.mean(), exact.min, exact.max, r.rounding, outside, pString(pValue), mark)
			if mark == " !!" {
				r.flag(p.level, name, "raw", fmt.Sprintf("raw damage avg %.1f in %d hits (%.0f-%.0f), the sim's is %.1f (%.0f-%.0f, %.1f-%.1f before %s)",
					ls.mean(), ls.n, ls.min, ls.max, ss.mean(), ss.min, ss.max, exact.min, exact.max, r.rounding))
			}
		}

		r.amount(p.level, name, lt, st)
		r.pool(key, lt, st)

		if lt.spellLanded > 0 && st.spellLanded > 0 {
			lp, sp := 0, 0
			for _, n := range lt.partial {
				lp += n
			}
			for _, n := range st.partial {
				sp += n
			}
			simRate := float64(sp) / float64(st.spellLanded)
			pValue := binomialP(lp, lt.spellLanded, simRate)
			mark := pMark(pValue)
			fmt.Printf("  partial  log %d of %d (%.1f%%) %s   sim %.1f%% %s   p %s%s\n", lp, lt.spellLanded, 100*float64(lp)/float64(lt.spellLanded),
				shares(lt.partial, 1), 100*simRate, shares(st.partial, float64(st.spellLanded)/100), pString(pValue), mark)
			if mark == " !!" {
				r.flag(p.level, name, "partial", fmt.Sprintf("partial resists on %d of %d landed, the sim gives %.1f%%", lp, lt.spellLanded, 100*simRate))
			}
		}
	}

	// What the sim did that the log never had. Often the same thing under another spell ID.
	var simOnly []string
	for key, st := range simKeys {
		if _, ok := logKeys[key]; !ok && float64(st.attempts)/runs >= 0.5 {
			simOnly = append(simOnly, fmt.Sprintf("%s %.1f a run", r.name(key), float64(st.attempts)/runs))
		}
	}
	if len(simOnly) > 0 {
		slices.Sort(simOnly)
		fmt.Printf("\nOnly in the sim: %s\n", strings.Join(simOnly, ", "))
	}

	// Procs and other damage we didn't cast, per landed white swing.
	logWhite, simWhite := logT.whiteLanded[p.level], simT.whiteLanded[p.level]
	if logWhite == 0 || simWhite == 0 {
		fmt.Println()
		return
	}
	fmt.Printf("\nPer 100 landed white swings (log %d, sim %.1f a run), for what we didn't cast:\n", logWhite, float64(simWhite)/runs)
	for _, key := range keys {
		if key.spell == 0 || casts[r.logName(key.spell)] {
			continue
		}
		lt, st := logKeys[key], simKeys[key]
		simAttempts := 0
		if st != nil {
			simAttempts = st.attempts
		}
		rate := float64(simAttempts) / float64(simWhite)
		pValue := poissonP(lt.attempts, rate*float64(logWhite))
		mark := pMark(pValue)
		name := r.name(key)
		fmt.Printf("  %-36s log %5.1f (%d)   sim %5.1f   p %s%s\n", name, 100*float64(lt.attempts)/float64(logWhite), lt.attempts, 100*rate, pString(pValue), mark)
		if mark == " !!" {
			r.flag(p.level, name, "procs", fmt.Sprintf("%.1f per 100 landed white swings, the sim gives %.1f", 100*float64(lt.attempts)/float64(logWhite), 100*rate))
		}
	}
	fmt.Println()
}

// shares lists the partial resist steps, as counts (scale 1) or percents of the landed hits.
// meleeSide says which side of the mob the sim's runs stood on, and why.
func (r *report) meleeSide(p *plan, runs int) {
	m := p.melee
	switch {
	case r.behind:
		fmt.Printf("  behind the mob in every run (-behind), the log has %.0f%% of %d melee attempts behind it\n", 100*m.share(), m.known)
	case m.attempts == 0:
	case m.known == 0:
		fmt.Printf("  in front of the mob, the log has no positions for our %d melee attempts\n", m.attempts)
	default:
		unknown := ""
		if m.known < m.attempts {
			unknown = fmt.Sprintf(" (%d more without positions)", m.attempts-m.known)
		}
		fmt.Printf("  behind the mob on %.0f%% of %d melee attempts%s, so the sim is in %d of its %d runs\n",
			100*m.share(), m.known, unknown, behindRuns(p.behind, runs), runs)
	}
}

func shares(partial map[int]int, scale float64) string {
	var steps []int
	for step := range partial {
		steps = append(steps, step)
	}
	slices.Sort(steps)
	var parts []string
	for _, step := range steps {
		if scale == 1 {
			parts = append(parts, fmt.Sprintf("%d%% x%d", step, partial[step]))
		} else {
			parts = append(parts, fmt.Sprintf("%d%% %.1f%%", step, float64(partial[step])/scale))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func pString(p float64) string {
	switch {
	case p == 0:
		return "never"
	case p < 0.001:
		return "<0.001"
	}
	return fmt.Sprintf("%.3f", p)
}

// pMark flags a row whose chance under the sim is below 1 in 1000, since a report prints a
// hundred rows or so, and hints at 1 in 100.
func pMark(p float64) string {
	switch {
	case p < 0.001:
		return " !!"
	case p < 0.01:
		return " !"
	}
	return ""
}

// finding is one line of the flagged list.
type finding struct {
	// Kind says which check flagged it: "sheet", "change" and "skill" for the character, and
	// for an ability "never" (the sim never did it), an outcome like "parry", "raw",
	// "partial", "procs" or "amount". The audit counts how often each ability and kind come
	// back across windows.
	Kind string `json:"kind"`
	// Level is the mob level, or 0 for the character's checks and for amounts on all mob
	// levels together.
	Level   int    `json:"level,omitempty"`
	Ability string `json:"ability,omitempty"`
	What    string `json:"what"`
}

func (f finding) String() string {
	switch {
	case f.Kind == "sheet":
		return "sheet check: " + f.What
	case f.Ability == "":
		return f.What
	case f.Level == 0:
		return fmt.Sprintf("all levels, %s: %s", f.Ability, f.What)
	}
	return fmt.Sprintf("level %d, %s: %s", f.Level, f.Ability, f.What)
}

func (r *report) flag(level int, name, kind, what string) {
	r.flagged = append(r.flagged, finding{Kind: kind, Level: level, Ability: name, What: what})
}

func (r *report) flags() {
	// Each set of gear checks its weapon skills again, so the same warning can come twice.
	seen := map[string]bool{}
	r.flagged = slices.DeleteFunc(r.flagged, func(f finding) bool {
		key := f.Kind + "\x00" + f.String()
		dup := seen[key]
		seen[key] = true
		return dup
	})
	if len(r.flagged) == 0 {
		fmt.Println("Nothing flagged: every row has at least a 1 in 1000 chance under the sim.")
		return
	}
	fmt.Println("Flagged (less than a 1 in 1000 chance under the sim, or impossible in it):")
	for _, f := range r.flagged {
		fmt.Println("  " + f.String())
	}
}

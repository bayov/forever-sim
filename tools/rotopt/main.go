// rotopt tunes a rotation template against the sim.
//
// A template (tools/rotopt/rogue_ss.go for example) fixes the shape of a rotation and
// leaves its thresholds as knobs. rotopt runs the sim over the knob values for each fight
// length and writes the best rotation out as a preset.
//
//	go run --tags=with_db ./tools/rotopt -template rogue_ss -settings ss.json -durs 120,300,480 -out ui/rogue/apls
//
// The settings file is a RaidSimRequest or the JSON the UI exports under Export > JSON.
// tools/rotopt/mksettings builds one from the shipped gear sets, rotations and the UI's
// default raid, so no export is needed.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/wowsims/classic/sim"
	"github.com/wowsims/classic/sim/common"
	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/tankscore"
)

func main() {
	templateName := flag.String("template", "", "rotation template, one of: "+strings.Join(templateNames(), ", "))
	settingsPath := flag.String("settings", "", "RaidSimRequest or IndividualSimSettings JSON")
	aplPath := flag.String("apl", "", "a rotation JSON to sim as is instead of a template (no knobs, use with -eval or -timeline)")
	durs := flag.String("durs", "120,300,480", "fight lengths in seconds, one search per length")
	combined := flag.Bool("combined", false, "one search over the mean of all fight lengths instead of one per length")
	iterations := flag.Int("iters", 3000, "sim iterations per candidate")
	confirmIterations := flag.Int("confirm-iters", 10000, "sim iterations for the final numbers")
	confidence := flag.Float64("confidence", 2, "standard errors of gain a knob change must show to be kept")
	knobsFlag := flag.String("knobs", "", "starting knob values, name=value,...")
	race := flag.String("race", "", "override the player's race, e.g. Gnome")
	level := flag.Int("level", 0, "override the player's level, e.g. 20")
	targets := flag.Int("targets", 0, "override the number of enemies, copies of the encounter's first target, for AoE rotations")
	bonusTalents := flag.Int("bonus-talents", -1, "override the player's extra talent points beyond what the level grants, e.g. 5 for the Forever beta's 16 points at level 20")
	bonus := flag.String("bonus", "", "extra stats on top of the gear, to see how the answers move with better itemization, e.g. AttackPower=400,Stamina=100 (weapon DPS too, like MainHandDps=2)")
	printStats := flag.Bool("print-stats", false, "print the player's final stats and exit")
	weights := flag.Bool("weights", false, "print stat weights for the starting knobs at the first fight length and exit")
	talents := flag.String("talents", "", "override the player's talent string")
	talentSearch := flag.Bool("talent-search", false, "search the talent tree with the starting knobs instead of the knobs (prints the best talent string)")
	talentsFile := flag.String("talents-file", "", "score every talent string in this file (one per line) with the starting knobs, best first")
	hitStepsBase := flag.String("hit-steps", "", "hit-trade gear steps (hitsteps.go): the gear set path without .gear.json, e.g. ui/enhancement_shaman/gear_sets/level60_phase1_synthetic; every run wears the step <set>_hit±N its talents and race call for")
	hitCap := flag.String("hit-cap", "", "with -hit-steps, the hit cap the steps aim at: melee:8, ranged:8 or spell:17")
	hitSchool := flag.String("hit-school", "", "with -hit-steps, school-only hit talents the stat sheet misses, fieldName:percent per rank, e.g. shadowFocus:1")
	hitSpan := flag.Int("hit-span", 0, "with -hit-steps, the talent search also tries this many steps either side of the cap step and keeps the best (hit past the cap that still pays)")
	hitStepFlag := flag.String("hit-step", "", "with -hit-steps, wear this step (e.g. -2 or +1) whatever the talents call for, for the final numbers of a step a span search picked")
	requiredTalents := flag.String("require", "", "talents the talent search keeps at max rank, by field name, e.g. spiritWeapons for the threat cut the sim does not score")
	gearSearch := flag.Bool("gear-search", false, "search every slot over the items the player can equip at their level, with the starting knobs (prints the gear and writes it to -gear-out)")
	gearOut := flag.String("gear-out", "", "settings JSON to write with the gear the search found, for the next run")
	gearQuality := flag.Int("gear-quality", 2, "lowest item quality the gear search considers (2 uncommon, 3 rare)")
	professions := flag.String("professions", "", "override the player's two professions for the gear search, e.g. Engineering,Blacksmithing (bind on pickup crafted gear and goggles need them)")
	gearScreenIters := flag.Int("gear-screen-iters", 0, "gear search: score every item of a slot at this many iterations first, and only the best -gear-screen-keep at -iters (0 scores all at -iters)")
	gearScreenKeep := flag.Int("gear-screen-keep", 20, "gear search: how many items per slot survive the screen")
	gearInclude := flag.String("gear-include", "", "item IDs the gear search keeps whatever -gear-phase and -gear-no-raids say, comma separated (the Darkmoon cards, open in Forever though our data puts them in phase 3)")
	gearExclude := flag.String("gear-exclude", "", "item IDs the gear search leaves out, comma separated (Manual Crowd Pummeler and its three charges, say)")
	gearWeapons := flag.String("gear-weapons", "any", "gear search: the weapon setup, two-hand, dual-wield, one-hand (and a shield or off hand item) or any (applyWeaponRules in gear.go)")
	gearMainHandTypes := flag.String("gear-mh-types", "", "gear search: the weapon types the main hand may hold, comma separated (Dagger for Mutilate), empty for all")
	gearOffHandTypes := flag.String("gear-oh-types", "", "gear search: the weapon types the off hand may hold, comma separated, empty for all")
	gearSwapOnly := flag.String("gear-swap-only", "", "item IDs that are only swapped in when a condition holds, comma separated: like -gear-no-pick, but a conditional rank that beats the picks still says bis (bis_phase0.sh passes the hand check's noPick items)")
	gearPin := flag.String("gear-pin", "", "item IDs the gear search keeps on their slots, comma separated: every other item of the slot is -gear-no-pick, and the pinned item goes on the starting set (bis_phase0.sh passes the hand check's \"pin\" items, the user's picks)")
	gearNoPick := flag.String("gear-no-pick", "", "item IDs the gear search never picks, comma separated, but the -gear-rank-out list still ranks with their real loss (the Phase 0 list's Exalted reputation items)")
	minHealth := flag.Float64("min-health", 0, "gear search: the least health the set must have without buffs or consumes, for a PvP set")
	minArmor := flag.Float64("min-armor", 0, "gear search: the least armor the set must have without buffs or consumes")
	survivalPenalty := flag.Float64("survival-penalty", 1, "gear search: DPS a set loses for each point of health below -min-health (a fifth of it for each point of armor below -min-armor)")
	healthWeight := flag.Float64("health-weight", 0, "gear search: DPS that 100 unbuffed health is worth, for a PvP set (the search maximizes DPS plus the worth of the health and armor)")
	armorWeight := flag.Float64("armor-weight", 0, "gear search: DPS that 100 unbuffed armor is worth, for a PvP set")
	survival := flag.Bool("survival", false, "gear search: print the health and armor of each set without buffs or consumes, also with no minimum")
	enchantSearch := flag.Bool("enchant-search", false, "gear search: also search enchants, from the Enchanting 225 list a level 20 can get (enchants.go)")
	slotTradeoffs := flag.Bool("slot-tradeoffs", false, "gear search: instead of searching, print each slot's swaps that no other swap beats on both DPS and survival (health and armor), with the DPS each step costs per 100 health")
	enchantsOnly := flag.Bool("enchants-only", false, "gear search: keep every item of the starting gear and only search the enchants (turns on -enchant-search)")
	enchantExclude := flag.String("enchant-exclude", "", "enchant effect IDs the enchant search leaves out, comma separated (the spell power ones for a no spell power set, say)")
	revelationChance := flag.Float64("revelation-chance", -1, "chance of a direct spell that lands without a crit to give Revelation (Forever's Enchant Weapon - Revelation, sim/common/enchant_effects.go), -1 keeps the sim's default")
	spScale := flag.Float64("sp-scale", 1, "multiply the spell power on Forever's new items above level 30, for gear the devs have not tuned like the beta's level 1 to 30 gear yet (see reprice.go)")
	gearMaxIlvl := flag.Int("gear-max-ilvl", 0, "highest item level the gear search considers, 0 for all (78 keeps to Phase 1 power: Molten Core, Onyxia, no legendary)")
	gearHitOnly := flag.Bool("gear-hit-only", false, "gear search: only items with melee or spell hit, or weapon skill, for a quick look at what hit is worth against a higher level enemy")
	gearSynthetic := flag.Bool("gear-synthetic", false, "gear search: also consider the made up Phase 1 items (ids from 990000, tools/database/forever_synthetic_items.go)")
	gearMinIlvl := flag.Int("gear-min-ilvl", 0, "gear search: lowest item level, 0 for all (at level 60, items under about 50 can't compete and their random suffix rolls make the search hours long)")
	gearNoRaids := flag.Bool("gear-no-raids", false, "gear search: leave out items that only drop from raid bosses or world bosses (Forever before its raids open, see noRaidDrops in gear.go)")
	gearPhase := flag.Int("gear-phase", 0, "highest raid phase the gear search considers (1 MC, 2 DM, 3 BWL, 4 ZG, 5 AQ, 6 Naxx), 0 for all")
	dbPath := flag.String("db", "assets/database/db.json", "UI item database for the gear search")
	itemLevelsPath := flag.String("item-levels", "assets/db_inputs/wago_db2_items.csv,assets/db_inputs/forever_client_items.csv", "wago item exports, comma separated with the later winning, for which items need a PvP rank")
	foreverItemsPath := flag.String("forever-items", "assets/db_inputs/forever_wowhead_items.json", "wowhead Forever listing, for which items it has no source for")
	evalOnly := flag.Bool("eval", false, "only run the starting knobs, no search")
	outDir := flag.String("out", "", "directory to write <name>[_<dur>s].apl.json into")
	outName := flag.String("name", "", "file name base for -out, defaults to the template name")
	breakdown := flag.Bool("breakdown", false, "print the damage of every spell and attack for the starting knobs at the first fight length, no search")
	timeline := flag.Bool("timeline", false, "print one iteration's cooldown and finisher casts for the starting knobs at the first fight length, no search")
	objective := flag.String("objective", "mobs", "leveling settings: what to maximize, mobs (killed in a session) or xp (an hour, for comparing mob levels)")
	mobOffset := flag.Int("mob-offset", 0, "leveling settings: the mobs' level less ours (the session's mob_level_offset)")
	session := flag.Bool("session", false, "leveling settings: print one session's pulls, rests and searches for the starting knobs, no search")
	sessionRaw := flag.Bool("session-raw", false, "leveling settings: with -session, print the session's whole log as the UI gets it instead of the summary")
	sessionSeed := flag.Int64("session-seed", 1, "leveling settings: the random seed of the -session, for another sample session")
	seed := flag.Int64("seed", 1, "random seed of the scoring runs, to check a gain holds on other fights or sessions (a tank run's is spaced a billion iterations apart, tankscore.Seed, so two seeds share no iterations)")
	tankPreset := flag.String("tank", "", "score the player as a tank instead of by DPS: max-threat, balanced or max-survival, the same with +dps or max-dps (the tank's own DPS counts too), or a survival weight (docs/tank_sim.md, The optimizer's objective)")
	tankEncounter := flag.String("tank-encounter", "", "tank: a boss encounter file (tools/encounters/*.json) for the fight and the healing on the tank; its fight length replaces -durs unless -durs is given")
	tankHps := flag.Float64("tank-hps", tankscore.HealerHPS, "tank, without -tank-encounter: the stand-in healer's HPS, a heal every 2 s (tankscore.HealerHPS)")
	tankThreatMembers := flag.Float64("tank-threat-members", tankscore.ThreatMembers, "tank: raid members close to the tank's threat, whose DPS a point of SafeDPS frees (tankscore.ThreatMembers)")
	tankDpsSlot := flag.Float64("tank-dps-slot", tankscore.DpsSlot, "tank: a raid DPS member's DPS, what a healer slot costs (tankscore.DpsSlot)")
	tankDeath := flag.Float64("tank-death", 0.05, "tank: the chance of death healing needed aims at (the user's ruling: 5%)")
	freeze := flag.String("freeze", "", "knobs the search keeps at their starting values, comma separated (a player's reaction times, say)")
	raceFactionFlag := flag.String("race-faction", "", "print the faction this race (a proto race, RaceOrc) plays for, Alliance or Horde, then stop (bis_phase0.sh's faction guard)")
	flag.Parse()
	if *raceFactionFlag != "" {
		race, ok := proto.Race_value[*raceFactionFlag]
		if !ok || core.RaceFaction(proto.Race(race)) == proto.Faction_Unknown {
			fmt.Fprintf(os.Stderr, "-race-faction: no faction for %q\n", *raceFactionFlag)
			os.Exit(2)
		}
		fmt.Println(factionName(proto.Race(race)))
		return
	}
	simSeed = *seed
	for _, name := range strings.Split(*freeze, ",") {
		if name = strings.TrimSpace(name); name != "" {
			frozenKnobs[name] = true
		}
	}
	levelingObjective = *objective

	// The item pool needs no settings or sim (item_pool.go).
	if *itemPoolWrite != "" {
		content := *gearContent
		if content == "" {
			content = "tools/rotopt/phase0_content.json"
		}
		if err := writeItemPool(*itemPoolWrite, *dbPath, *itemLevelsPath, *foreverItemsPath, content); err != nil {
			fmt.Fprintf(os.Stderr, "-item-pool-write: %v\n", err)
			os.Exit(2)
		}
		return
	}

	log.SetOutput(io.Discard)
	sim.RegisterAll()
	if *revelationChance >= 0 {
		common.RevelationProcChance = *revelationChance
	}
	if *spScale != 1 {
		if err := scaleSpellPower(*spScale, *dbPath); err != nil {
			fmt.Fprintf(os.Stderr, "scaling spell power: %v\n", err)
			os.Exit(2)
		}
	}

	template, ok := templates[*templateName]
	if *aplPath != "" {
		rot, err := loadRotation(*aplPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "loading rotation: %v\n", err)
			os.Exit(2)
		}
		template, ok = fixedRotation{rot}, true
		*templateName = strings.TrimSuffix(filepath.Base(*aplPath), ".apl.json")
	}
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown template %q, want one of %s\n", *templateName, strings.Join(templateNames(), ", "))
		os.Exit(2)
	}
	setup, err := loadSetup(*settingsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "loading settings: %v\n", err)
		os.Exit(2)
	}
	if *race != "" {
		id, ok := proto.Race_value["Race"+*race]
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown race %q (SkyborneHighOrder, SkyborneWindshaper, Orc, ...)\n", *race)
			os.Exit(2)
		}
		setup.player().Race = proto.Race(id)
	}
	if *level != 0 {
		setup.player().Level = int32(*level)
	}
	if *bonusTalents >= 0 {
		setup.player().BonusTalentPoints = int32(*bonusTalents)
	}
	if l := setup.player().Level; l > 0 && l < core.CharacterMaxLevel {
		playerLevel = l
	}
	maxTalentPoints = talentPoints(setup.player().Level, setup.player().BonusTalentPoints)
	if *talents != "" {
		setup.player().TalentsString = *talents
	}
	if *targets > 0 {
		setup.setTargets(*targets)
	}
	if *hitStepsBase != "" {
		class := strings.ToLower(strings.TrimPrefix(setup.player().Class.String(), "Class"))
		h, err := loadHitSteps(*hitStepsBase, *hitCap, *hitSchool, *hitSpan, class)
		if err != nil {
			fmt.Fprintf(os.Stderr, "-hit-steps: %v\n", err)
			os.Exit(2)
		}
		setup.hit = h
		if *hitStepFlag != "" {
			st, err := strconv.Atoi(strings.TrimPrefix(*hitStepFlag, "+"))
			if _, ok := h.gear[st]; err != nil || !ok {
				fmt.Fprintf(os.Stderr, "-hit-step %s: no such step\n", *hitStepFlag)
				os.Exit(2)
			}
			setup.hitStep = &st
		}
	}
	if *bonus != "" {
		p := setup.player()
		if p.BonusStats == nil {
			p.BonusStats = &proto.UnitStats{}
		}
		for _, kv := range strings.Split(*bonus, ",") {
			name, val, _ := strings.Cut(kv, "=")
			v, _ := strconv.ParseFloat(val, 64)
			// Weapon DPS is a pseudo stat, like MainHandDps.
			if pseudo, ok := proto.PseudoStat_value["PseudoStat"+name]; ok {
				for len(p.BonusStats.PseudoStats) < len(proto.PseudoStat_name) {
					p.BonusStats.PseudoStats = append(p.BonusStats.PseudoStats, 0)
				}
				p.BonusStats.PseudoStats[pseudo] += v
				continue
			}
			stat, ok := proto.Stat_value["Stat"+name]
			if !ok {
				fmt.Fprintf(os.Stderr, "unknown stat %q\n", name)
				os.Exit(2)
			}
			for len(p.BonusStats.Stats) <= int(stat) {
				p.BonusStats.Stats = append(p.BonusStats.Stats, 0)
			}
			p.BonusStats.Stats[stat] += v
		}
	}

	start := defaultKnobs(template)
	if *knobsFlag != "" {
		for _, kv := range strings.Split(*knobsFlag, ",") {
			name, val, _ := strings.Cut(kv, "=")
			if _, ok := start[name]; !ok {
				fmt.Fprintf(os.Stderr, "unknown knob %q\n", name)
				os.Exit(2)
			}
			start[name], _ = strconv.ParseFloat(val, 64)
		}
	}

	if *tankPreset != "" {
		w, err := tankscore.PresetWeights(*tankPreset)
		if err != nil {
			fmt.Fprintf(os.Stderr, "-tank wants a preset of tankscore.Presets or AllGoals, or a survival weight: %v\n", err)
			os.Exit(2)
		}
		healing := tankscore.Healing{Healers: 1, HpsEach: *tankHps, CastSeconds: 2}
		dursSet := false
		flag.Visit(func(f *flag.Flag) { dursSet = dursSet || f.Name == "durs" })
		var firstEnc *tankscore.Encounter
		if paths := strings.Split(*tankEncounter, ","); useTankSlots(paths, dursSet) {
			// Encounters at their own fights: the score is their mean, each at its own length and
			// healing. One encounter goes this way too, so a boss that trades tanks keeps the kill's
			// length that UseEncounter (tankscore.SwapFight) gives it, which a -durs would overwrite.
			var labels []string
			for i, path := range paths {
				enc, err := tankscore.LoadEncounter(path)
				if err != nil {
					fmt.Fprintf(os.Stderr, "loading the tank encounter: %v\n", err)
					os.Exit(2)
				}
				h := healing
				if enc.Healing != nil {
					h = *enc.Healing
				}
				tankSlots = append(tankSlots, tankSlot{enc: enc, healing: h, obj: &tankscore.Objective{Weight: w.Survival, OwnDps: w.OwnDps, Floors: w.Floors,
					ThreatMembers: *tankThreatMembers, DpsSlot: *tankDpsSlot, HealerEach: tankscore.HealerHPS, Threat: tankscore.ThreatNeeds, Death: *tankDeath}})
				labels = append(labels, strconv.Itoa(i))
				if i == 0 {
					tankscore.UseEncounter(setup.request, enc)
					healing = h
					firstEnc = enc
				}
			}
			*durs = strings.Join(labels, ",")
			*combined = true
			fmt.Printf("tank encounters (their index takes the fight length's place, scored as their mean): %s\n", *tankEncounter)
		} else if *tankEncounter != "" {
			enc, err := tankscore.LoadEncounter(*tankEncounter)
			if err != nil {
				fmt.Fprintf(os.Stderr, "loading the tank encounter: %v\n", err)
				os.Exit(2)
			}
			// With -durs, the encounter at those lengths (a swap boss's whole kill is then the
			// -durs given, and its variation off).
			tankscore.UseEncounter(setup.request, enc)
			tankBoss = enc.Name
			setup.request.Encounter.DurationVariation = 0
			setup.request.Encounter.DurationQuantiles = nil
			if enc.Healing != nil {
				healing = *enc.Healing
			}
			firstEnc = enc
		}
		tankscore.MakeTank(setup.request, firstEnc.HealingModel(healing), &proto.TankScoring{})
		tankObjective = &tankscore.Objective{Weight: w.Survival, OwnDps: w.OwnDps, Floors: w.Floors, ThreatMembers: *tankThreatMembers, DpsSlot: *tankDpsSlot,
			HealerEach: tankscore.HealerHPS, Threat: tankscore.ThreatNeeds, Death: *tankDeath}
		fmt.Printf("tank objective: %g x [%g x f(SafeDPS's 5th percentile), f(x) = E[min(x, D)] (D's mean %.0f), - %g x %g x healing needed at %g%% deaths / %g + %g x own DPS, in raid DPS], floors %t\n",
			tankscore.ScoreScale, *tankThreatMembers, tankscore.ThreatNeeds.Mean(), w.Survival, *tankDpsSlot, 100**tankDeath, tankscore.HealerHPS, w.OwnDps, w.Floors)
	}

	if *healRoles != "" {
		if *tankPreset != "" {
			fmt.Fprintln(os.Stderr, "-heal-roles and -tank are two objectives, pick one")
			os.Exit(2)
		}
		if err := setupHeal(durs, combined); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}

	var durations []float64
	for _, d := range strings.Split(*durs, ",") {
		v, _ := strconv.ParseFloat(d, 64)
		durations = append(durations, v)
	}
	if leveling := setup.request.Encounter.GetLeveling(); leveling != nil {
		// A session has its own length: one run per candidate.
		durations = durations[:1]
		if *mobOffset != 0 {
			leveling.MobLevelOffset = int32(*mobOffset)
		}
		if *session {
			if *sessionRaw {
				fmt.Print(setup.sessionLog(template.Build(start), *sessionSeed))
			} else {
				fmt.Print(setup.session(template.Build(start), *sessionSeed))
			}
			return
		}
	} else if *session || *mobOffset != 0 {
		fmt.Fprintln(os.Stderr, "-session and -mob-offset need leveling settings (an encounter with leveling options)")
		os.Exit(2)
	}

	if *printStats {
		fmt.Print(setup.finalStats(template.Build(start)))
		if note := setup.hitStepNote(); note != "" {
			fmt.Println(note)
		}
		return
	}

	if *weights {
		fmt.Print(setup.statWeights(template.Build(start), durations[0], int32(*confirmIterations)))
		return
	}

	if *timeline {
		fmt.Print(setup.timeline(template.Build(start), durations[0]))
		return
	}

	if *breakdown {
		out, err := setup.breakdown(template.Build(start), durations[0], int32(*confirmIterations))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Print(out)
		return
	}

	if *professions != "" {
		names := strings.Split(*professions, ",")
		setup.player().Profession1 = proto.Profession(proto.Profession_value[names[0]])
		if len(names) > 1 {
			setup.player().Profession2 = proto.Profession(proto.Profession_value[names[1]])
		}
	}

	if *usablesOut != "" {
		if err := writeUsables(setup, template.Build(start), durations[0]); err != nil {
			fmt.Fprintf(os.Stderr, "-usables-out: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *tankVariants != "" {
		if err := scoreTankVariants(setup, *tankVariants, *tankVariantsOut, int32(*confirmIterations)); err != nil {
			fmt.Fprintf(os.Stderr, "-tank-variants: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *healVariants != "" {
		if err := scoreHealVariants(setup, *healVariants, *healVariantsOut, int32(*confirmIterations)); err != nil {
			fmt.Fprintf(os.Stderr, "-heal-variants: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *gearEvalSets != "" {
		// A tank's or healer's bosses take the fight lengths' place, and its score is their mean.
		if len(durations) != 1 && tankSlots == nil && healSlots == nil {
			fmt.Fprintln(os.Stderr, "-gear-eval-sets needs one fight length in -durs")
			os.Exit(2)
		}
		s := &searcher{
			setup: setup, template: template, durations: durations,
			iterations: int32(*confirmIterations), cache: map[string]result{}, useScores: *useDur > 0,
			labeledRands: *gearEvalLabeled, saveValues: *gearEvalPaired,
		}
		if err := evalGearSets(s, start, *gearEvalSets, *gearEvalOut); err != nil {
			fmt.Fprintf(os.Stderr, "-gear-eval-sets: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *gearSearch {
		level := int32(core.CharacterMaxLevel)
		if l := setup.player().Level; l > 0 {
			level = l
		}
		ids := func(list string) []int32 {
			var out []int32
			for _, id := range strings.Split(list, ",") {
				if v, err := strconv.Atoi(id); err == nil {
					out = append(out, int32(v))
				}
			}
			return out
		}
		exclude, include, noPick, swapOnly := ids(*gearExclude), ids(*gearInclude), ids(*gearNoPick), ids(*gearSwapOnly)
		// With an item pool, an item of a later phase or one the pool leaves out comes off the
		// starting set like an excluded one.
		if *gearPoolPath != "" {
			var err error
			if searchPool, err = readItemPool(*gearPoolPath); err != nil {
				fmt.Fprintf(os.Stderr, "-gear-pool: %v\n", err)
				os.Exit(2)
			}
			if equipment := setup.player().Equipment; equipment != nil {
				for _, item := range equipment.Items {
					if item != nil && item.Id != 0 && !poolOpen(item.Id, *gearPoolPhase) {
						exclude = append(exclude, item.Id)
					}
				}
			}
		}
		// An excluded item the player is wearing comes off first, or the search would
		// keep it since nothing in the pool is compared against it. So does an item the
		// search may not pick, like a pick of the list a RANK_ONLY run starts from.
		if equipment := setup.player().Equipment; equipment != nil {
			for _, item := range equipment.Items {
				if item != nil && (slices.Contains(exclude, item.Id) || slices.Contains(noPick, item.Id) || slices.Contains(swapOnly, item.Id)) {
					item.Reset()
				}
			}
		}
		var excludeEnchants []int32
		for _, id := range strings.Split(*enchantExclude, ",") {
			if v, err := strconv.Atoi(id); err == nil {
				excludeEnchants = append(excludeEnchants, int32(v))
			}
		}
		factions, err := newFactionCheck(setup.player().Race, *gearContent, *questSidesPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "faction check: %v\n", err)
			os.Exit(2)
		}
		pool, err := loadGearPool(*dbPath, *itemLevelsPath, *foreverItemsPath, setup.player(), level, proto.ItemQuality(*gearQuality), int32(*gearPhase), int32(*gearMinIlvl), int32(*gearMaxIlvl), exclude, include, *gearHitOnly, *gearSynthetic, *gearNoRaids, factions)
		if err != nil {
			fmt.Fprintf(os.Stderr, "loading items: %v\n", err)
			os.Exit(2)
		}
		// An item only the other faction can get comes off the starting set too, like an
		// excluded one (the hunters' start had Theramore Pauldrons on an Orc).
		if equipment := setup.player().Equipment; equipment != nil {
			for _, item := range equipment.Items {
				if item != nil && item.Id != 0 && factions.otherFaction(itemsByID[item.Id]) != "" {
					item.Reset()
				}
			}
		}
		markSwapOnly(pool, swapOnly)
		markNoPick(pool, noPick)
		pinGear(pool, setup.player().Equipment, ids(*gearPin))
		mhTypes, err := parseWeaponTypes(*gearMainHandTypes)
		if err == nil {
			var ohTypes []proto.WeaponType
			if ohTypes, err = parseWeaponTypes(*gearOffHandTypes); err == nil {
				err = applyWeaponRules(pool, *gearWeapons, mhTypes, ohTypes)
			}
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "-gear-weapons: %v\n", err)
			os.Exit(2)
		}
		if *gearPoolWhyOut != "" {
			if err := writePoolWhy(*gearPoolWhyOut, ids(*gearPoolWhy), pool, factions, setup.player(), strings.TrimSpace(strings.Join([]string{*gearWeapons, *gearMainHandTypes, *gearOffHandTypes}, " "))); err != nil {
				fmt.Fprintf(os.Stderr, "-gear-pool-why-out: %v\n", err)
				os.Exit(2)
			}
			return
		}
		if *gearPoolReport != "" {
			if err := writePoolReport(*gearPoolReport, *gearPoolSpec, pool, factions); err != nil {
				fmt.Fprintf(os.Stderr, "-gear-pool-report: %v\n", err)
				os.Exit(2)
			}
			for slot, options := range pool {
				fmt.Printf("%s: %d options\n", gearSlotNames[slot], len(options))
			}
			return
		}
		// With -enchants-only each slot keeps only the item it starts with, so the search
		// has nothing to swap and only tries the enchants. We run it last, once the items
		// are settled.
		if *enchantsOnly {
			*enchantSearch = true
			startGear := equipmentSlots(setup.player().Equipment)
			for slot := range pool {
				pool[slot] = slices.DeleteFunc(pool[slot], func(o gearOption) bool {
					return startGear[slot] == nil || o.spec.Id != startGear[slot].Id || o.spec.RandomSuffix != startGear[slot].RandomSuffix
				})
			}
		}
		for slot, options := range pool {
			fmt.Printf("%s: %d options\n", gearSlotNames[slot], len(options))
		}
		s := &searcher{
			setup: setup, template: template, durations: durations,
			iterations: int32(*iterations), confidence: *confidence, cache: map[string]result{},
			screenIterations: int32(*gearScreenIters), screenKeep: *gearScreenKeep,
			enchantSearch: *enchantSearch, enchantExclude: excludeEnchants, level: level,
			minHealth: *minHealth, minArmor: *minArmor, survivalPenalty: *survivalPenalty, survival: *survival,
			healthWeight: *healthWeight, armorWeight: *armorWeight,
			useScores: *useDur > 0,
		}
		if s.useScores && len(durations) != 1 {
			fmt.Fprintln(os.Stderr, "-use-dur needs one fight length in -durs")
			os.Exit(2)
		}
		if *gearEpKeep > 0 {
			effect, err := poolEffects()
			if err != nil {
				fmt.Fprintf(os.Stderr, "-gear-ep-keep: %v\n", err)
				os.Exit(2)
			}
			weights := s.epWeights(pool, start)
			trimmed := keepByEP(pool, weights, *gearEpKeep, equipmentSlots(setup.player().Equipment), include, effect)
			for slot := range pool {
				fmt.Printf("%s: %d options, %d after the EP trim\n", gearSlotNames[slot], len(pool[slot]), len(trimmed[slot]))
			}
			pool = trimmed
		}
		// The scored shortlist (shortlist.go) takes the pool's place before the search.
		if *gearShortlist {
			shortlist, err := s.buildShortlist(pool, start)
			if err != nil {
				fmt.Fprintf(os.Stderr, "-gear-shortlist: %v\n", err)
				os.Exit(2)
			}
			if *gearShortlistCheck {
				if !s.shortlistCheck(ids(*gearShortlistRequire)) {
					fmt.Println("recall check: a pick, an item above a pick or a required item is missing")
					os.Exit(3)
				}
				return
			}
			pool = shortlist
		}
		if *slotTradeoffs {
			s.survival = true
			s.slotTradeoffs(pool, start)
			return
		}
		best, _ := s.searchGear(pool, start)
		s.finishShortlist(best)
		confirm := &searcher{
			setup: setup, template: template, durations: durations,
			iterations: int32(*confirmIterations), cache: map[string]result{},
			survival: *survival || *minHealth > 0 || *minArmor > 0 || *healthWeight != 0 || *armorWeight != 0,
		}
		fmt.Printf("%gs: %s\n  sim runs %d\n", durations, confirm.score(start), s.evals)
		if *gearOut != "" {
			if err := setup.save(*gearOut); err != nil {
				fmt.Fprintf(os.Stderr, "writing %s: %v\n", *gearOut, err)
				os.Exit(1)
			}
			fmt.Printf("  wrote %s\n", *gearOut)
		}
		return
	}

	if *talentsFile != "" {
		data, err := os.ReadFile(*talentsFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "reading talents: %v\n", err)
			os.Exit(2)
		}
		s := &searcher{
			setup: setup, template: template, durations: durations,
			iterations: int32(*iterations), cache: map[string]result{},
		}
		type scored struct {
			talents string
			result  result
		}
		class := strings.ToLower(strings.TrimPrefix(setup.player().Class.String(), "Class"))
		trees, err := loadTalentTrees(class)
		if err != nil {
			fmt.Fprintf(os.Stderr, "loading talent trees: %v\n", err)
			os.Exit(2)
		}
		var results []scored
		for _, line := range strings.Split(string(data), "\n") {
			if line = strings.TrimSpace(line); line == "" {
				continue
			}
			// A hand written build over the point cap or past a row gate would still sim,
			// and win, so it is refused here instead.
			if !parseBuild(trees, line).valid(trees) {
				fmt.Printf("invalid %s\n", line)
				continue
			}
			setup.talents = line
			results = append(results, scored{line, s.score(start)})
		}
		sort.Slice(results, func(i, j int) bool { return results[i].result.dps > results[j].result.dps })
		for _, r := range results {
			fmt.Printf("%s %s\n", r.result, r.talents)
		}
		return
	}

	if *talentSearch {
		class := strings.ToLower(strings.TrimPrefix(setup.player().Class.String(), "Class"))
		trees, err := loadTalentTrees(class)
		if err != nil {
			fmt.Fprintf(os.Stderr, "loading talent trees: %v\n", err)
			os.Exit(2)
		}
		if err := requireTalents(trees, *requiredTalents); err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(2)
		}
		s := &searcher{
			setup: setup, template: template, durations: durations,
			iterations: int32(*iterations), confidence: *confidence, cache: map[string]result{},
			refineIterations: int32(*confirmIterations),
		}
		best, _ := s.searchTalents(trees, setup.player().TalentsString, start)
		confirm := &searcher{
			setup: setup, template: template, durations: durations,
			iterations: int32(*confirmIterations), cache: map[string]result{},
		}
		setup.talents = best
		fmt.Printf("%gs: %s\n  talents %s\n  sim runs %d\n", durations, confirm.score(start), best, s.evals)
		if note := setup.hitStepNote(); note != "" {
			fmt.Printf("  %s\n", note)
		}
		return
	}

	// Each search gets its own fight lengths and output name.
	type job struct {
		durations []float64
		suffix    string
	}
	var jobs []job
	if *combined || setup.request.Encounter.GetLeveling() != nil {
		jobs = []job{{durations, ""}}
	} else {
		for _, d := range durations {
			jobs = append(jobs, job{[]float64{d}, fmt.Sprintf("_%gs", d)})
		}
	}

	for _, j := range jobs {
		s := &searcher{
			setup: setup, template: template, durations: j.durations,
			iterations: int32(*iterations), confidence: *confidence, cache: map[string]result{},
		}
		best := start
		if !*evalOnly {
			best, _ = s.search(start)
		}

		confirm := &searcher{
			setup: setup, template: template, durations: j.durations,
			iterations: int32(*confirmIterations), cache: map[string]result{}, survival: *survival,
			useScores: *useDur > 0 && len(j.durations) == 1,
		}
		label := fmt.Sprintf("%gs", j.durations)
		if setup.request.Encounter.GetLeveling() != nil {
			label = "session"
		}
		fmt.Printf("%s: %s\n", label, confirm.score(best))
		fmt.Printf("  start %s\n  best  %s\n  sim runs %d\n", confirm.score(start), best, s.evals)

		if *outDir != "" {
			name := *outName
			if name == "" {
				name = *templateName
			}
			path := filepath.Join(*outDir, name+j.suffix+".apl.json")
			if err := os.WriteFile(path, []byte(rotationJSON(withRealTrinket(template.Build(best), setup.request))), 0644); err != nil {
				fmt.Fprintf(os.Stderr, "writing %s: %v\n", path, err)
				os.Exit(1)
			}
			fmt.Printf("  wrote %s\n", path)
		}
	}
}

func templateNames() []string {
	var names []string
	for name := range templates {
		names = append(names, name)
	}
	return names
}

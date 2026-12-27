// Package healscore sims healers healing a raid that takes damage, and scores them the way
// docs/healing_sim.md settles it: the damage they carry, in a role. tools/healbench is its command
// line, and rotopt's healer objective (-heal-roles) scores gear with it.
//
// A Bench scores one healer, the preset, as one of a mixed team (docs/healing_sim.md, The score,
// 2026-12-13): the tanks (DefaultTank, the tank bench's warrior), the preset, stand-in healers up to
// the role's team (Bench.Healers: the raid's 4 healers split between the roles by the logs' healing
// split, 2026-12-21; DefaultStandIns: one of each healing class's preset for the role, the same for
// every preset scored), and fillers (DefaultFiller, the DPS report's Frost mage, idle, so none casts
// Ice Barrier) up to the logs' raid. It turns on the healing fight (Encounter.track_health), so every
// player loses health and can die, and nobody has the stand-in healing model. The role picks what
// the healers face and what fails:
//
//   - tank: the boss's melee and its abilities on the tanks, nothing on the raid, for the whole kill;
//     the tank healers (the raid's healers at the logs' share of the healing on the tanks: 1 of 4)
//     are all assigned both tanks, which trade the boss at the logs' stints. The failure is the
//     tanks' deaths a fight.
//   - raid: only the damage on the raid (no boss melee, no tanks) on the logs' 18 non-tanks, the
//     raid's other healers (3 of 4) among them; the failure is the others' deaths a fight.
//   - both: everything, on all 4 healers; the failure is everyone's deaths a fight.
//
// The line a failure is measured against is a fixed number of deaths a fight per role (LineDeaths:
// TankLineDeaths, RaidLineDeaths), so the carry is how much more than real raids' damage the team
// handles at the line. LineFights keeps the old lines: 2% of fights with a tank death, 5% with any.
//
// Carry finds the damage carried: the scale of all the damage at which the failure reaches 1, by
// bisection on paired seeds and interpolation between the two closest scales.
package healscore

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
	"github.com/wowsims/classic/tools/tankscore"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// The lines.
const (
	// LineDeaths: the failure is the deaths a fight over a fixed line (TankLineDeaths,
	// RaidLineDeaths: the user's ruling, 2026-12-14; from 2026-12-13 the logs' deaths a kill, which
	// replaced the ruling of 2026-11-02 below).
	LineDeaths = "deaths"
	// LineFights: the failure is the share of fights with a death over TankLine (a tank's) or
	// OtherLine (anyone else's), the user's ruling of 2026-11-02. -line fights restores it.
	LineFights = "fights"
)

// The old death lines (the user's ruling, 2026-11-02), LineFights.
const (
	TankLine  = 0.02
	OtherLine = 0.05
)

// The pass lines under LineDeaths (the user's ruling, 2026-12-14): the expected deaths a fight a
// failure of 1 stands for, a fixed level per role chosen for its power to rank healers. They make no
// claim about acceptable deaths: real raids' deaths are "not something we want to treat as ok; as time
// goes on we want to reach 0 deaths". The damage at x1 stays the logs'. The levels come from a sweep of
// the line (seeds 101 and 202, 800 fights; docs/healing_sim.md, The design audit, 1): the lowest whose
// ranking holds between seeds and whose death floor (deaths no healing stops) stays mostly under the
// team's own deaths, so the score measures healing and not unhealable bursts. The logs' pooled deaths a
// kill (PooledTankDeaths 0.182, PooledOtherDeaths 3.364) and LineFights are kept only as references.
const (
	// TankLineDeaths is the tanks' expected deaths a fight in the tank role.
	TankLineDeaths = 0.05
	// RaidLineDeaths is the others' expected deaths a fight in the raid role, for a raid of the logs'
	// size.
	RaidLineDeaths = 0.5
)

// The raid around the healer, healbench's -tank and -filler defaults.
const (
	DefaultTank   = "tools/tankbench/req/warrior_protection.json"
	DefaultFiller = "tools/dps_report/req/mage__frost.json"
)

// DefaultStandIns are the stand-in healers of a role, in the order a team takes them: one of each
// healing class's preset for the role (the raid role's _raid requests). A team of n healers is the
// preset and the first n - 1 of these, the same for every preset, so the preset's own healing and
// what it brings decide the carry. The Holy priest and the shaman come first, so a team of three has
// a Mana Tide whoever the preset is.
func DefaultStandIns(role string) []string {
	suffix := ""
	if role == "raid" {
		suffix = "_raid"
	}
	var out []string
	for _, s := range []string{"priest_holy", "shaman_restoration", "paladin_holy", "druid_restoration"} {
		out = append(out, "tools/healbench/req/"+s+suffix+".json")
	}
	return out
}

// DefaultSeed is healbench's -seed, the report's HEAL_SEED (tools/dps_report/tankheal.py). Seeds
// are spaced a billion fights apart (tankscore.Seed), so two seeds share no fights.
const DefaultSeed = 101

// DefaultNonTanks is the raid's players other than the tanks when the fight has no logs: a raid of
// 20 with 2 tanks, as the Hyjal logs had.
const DefaultNonTanks = 18

// BenchStopCast is a healer's StopCast (Player.stop_cast_overheal: it cancels a heal that would
// overheal by more than this share) when its request sets none: the bench's blanket 0.5 before each
// preset had its own (2026-12-21). A request that never cancels says so with a negative value, which
// the sim reads as 0.
const BenchStopCast = 0.5

// RaidTeamHealers is a 20-player raid's healers (the user's ruling, 2026-12-21: 4, not the 5 some of
// the logs' Dusksong raids took). TeamHealers scales it to another raid size.
const RaidTeamHealers = 4

// The teams (Options.Team).
const (
	// TeamSplit: the raid's healers (TeamHealers) split between the scored roles by the logs' share of
	// the healing on the tanks (Logs.TankShare): 1 on the tanks and 3 on the raid on every Hyjal boss
	// (2026-12-21). The both role has all of them.
	TeamSplit = "split"
	// TeamLogs: each role has the logs' whole healer count (healing.healers for tank,
	// raidHealing.healers otherwise), the bench of 2026-12-13 to 2026-12-21. A reference, as
	// LineFights and Copies are.
	TeamLogs = "logs"
)

// Options are the bench's settings, healbench's flags.
type Options struct {
	// StopCast, when 0 or more, is every healer's StopCast (healbench -stopcast); below 0 each keeps
	// its request's own (BenchStopCast when the request sets none).
	StopCast float64
	Reaction float64
	Role     string
	Scale    float64
	// Healers is the team's healers, the preset among them; 0 for the role's team (Team).
	Healers int
	// Team is TeamSplit ("" too) or TeamLogs: whose healer count a role has when Healers is 0.
	Team string
	// Fillers is the fillers; -1 for the default (Bench.Fillers).
	Fillers    int
	Iterations int
	Duration   float64
	// Seed is the spaced seed (tankscore.Seed); FirstSeed, when not 0, the first fight's raw seed
	// in its place (bench_races.py tops a vector of fights up with it).
	Seed      int64
	FirstSeed int64
	Labeled   bool
	AllValues bool
	// Line is LineDeaths or LineFights.
	Line string
	// Copies fills the team with copies of the preset in place of the stand-ins (the bench before
	// 2026-12-13).
	Copies bool
}

// DefaultOptions are healbench's defaults for a role: the split team, each healer's own StopCast,
// the raid's fillers, labeled random streams, the deaths line, and the duration 0 (SetDuration fills
// it in).
func DefaultOptions(role string) Options {
	return Options{StopCast: -1, Reaction: 0.3, Role: role, Scale: 1, Team: TeamSplit, Fillers: -1,
		Iterations: 1000, Seed: DefaultSeed, Labeled: true, Line: LineDeaths}
}

// TeamHealers is the healers of a raid of a size: RaidTeamHealers for 20, in proportion otherwise,
// at least 2 (one for each scored role).
func TeamHealers(raidSize int) int {
	return max(2, int(math.Round(float64(RaidTeamHealers*raidSize)/20)))
}

// SplitHealers is a team of healers split between the tank and raid roles by the share of the
// healing on the tanks: the nearest whole number on the tanks, at least 1 there and 1 on the raid.
func SplitHealers(team int, tankShare float64) (tank, raid int) {
	tank = min(max(1, int(math.Round(float64(team)*tankShare))), team-1)
	return tank, team - tank
}

// DefaultHealers is the healers a role has with no logs: 1 for tank, 2 otherwise.
func DefaultHealers(role string) int {
	if role == "tank" {
		return 1
	}
	return 2
}

// Logs is what the raids in the logs had on a boss: the encounter file's raidHealing and healing.
type Logs struct {
	RaidSize, Tanks int
	// The healers on the main tank (healing.healers) and in the raid (raidHealing.healers).
	TankHealers, RaidHealers int
	// TankShare is the share of the raid's healing that went on the tanks (raidHealing's hpsOnTanks
	// over hpsOnTanks and hpsOnOthers): Gharalis 0.28, Kathris 0.27, Dusksong 0.34, Anara 0.29.
	TankShare float64
	// Deaths a kill, each pooled over the scored bosses (ScoredBosses), kills weighed alike: the
	// others' net of the unhealable kills (PooledOtherDeaths) and the tanks' (PooledTankDeaths). Shown
	// for reference: the lines are fixed (TankLineDeaths, RaidLineDeaths; 2026-12-14).
	OthersPerKill, TanksPerKill float64
	// BossOthersPerKill is this boss's own others' deaths a kill, net of the unhealable kills: shown,
	// not scored.
	BossOthersPerKill float64
	Kills             int
}

// Fight is the damage: the boss with its melee, and the events on the raid.
type Fight struct {
	Name, Description string
	Tanks             int
	Encounter         *proto.Encounter
	// The median kill in the logs (the file's raidHealing.fightSeconds), 0 when it has none.
	KillSeconds float64
	// Stint is a tank's time on the boss before the other takes it: the target's tank_swap_seconds,
	// else, for a file without the logs' swaps (tankSwaps), its duration (the main tank's time on the
	// boss) when that is shorter than the kill. 0 when one tank holds the boss for the whole kill.
	Stint float64
	// Swaps is the file's tankSwaps (nil without): in the tank role the boss melees in the logs'
	// stretches with gaps between them, as the tank bench's (tankscore.SwapFight).
	Swaps *tankscore.TankSwaps
	// Logs is nil for a fight with no logs.
	Logs *Logs
	// SeedOffset is added to every fight's random seed: the boss's own window of the seed
	// (tankscore.BossSlot of the file's name, as the tank bench's tankscore.BossSeed), so each boss
	// draws its own luck while every preset on a boss sees the same fights. Fight i ran on the same
	// seed on every boss before 2026-12-14, so the four bosses' luck lined up and their mean spread up
	// to 1.3 times the error the bosses read as independent (docs/healing_sim.md, The design audit).
	SeedOffset int64
}

// LoadFight is a boss file of tools/encounters as a fight.
func LoadFight(path string) (Fight, error) {
	enc, err := tankscore.LoadEncounter(path)
	if err != nil {
		return Fight{}, err
	}
	f := EncounterFight(enc)
	f.KillSeconds = KillSeconds(path)
	if f.Logs, err = ReadLogs(path); err != nil {
		return Fight{}, err
	}
	f.Swaps = enc.TankSwaps
	f.SeedOffset = tankscore.BossSlot(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))) * tankscore.BossStride
	for _, t := range f.Encounter.Targets {
		if t.TankSwapSeconds > 0 {
			f.Stint = t.TankSwapSeconds
		}
	}
	if f.Stint == 0 && !hasTankSwaps(path) && f.KillSeconds > f.Encounter.Duration && f.Encounter.Duration > 0 {
		f.Stint = f.Encounter.Duration
	}
	if f.Logs != nil && f.Logs.Tanks > f.Tanks {
		f.Tanks = f.Logs.Tanks
	}
	return f, nil
}

// Duration is the fight length a role is judged at: the logs' median kill for every role (the
// user's call, 2026-12-13: the tank healer follows the swaps for the whole kill, so mana over the
// fight counts on every boss), else the file's duration.
func (f Fight) Duration(role string) float64 {
	if f.KillSeconds > 0 {
		return f.KillSeconds
	}
	return f.Encounter.Duration
}

// KillSeconds is an encounter file's median kill length from the logs (raidHealing.fightSeconds,
// the 10th, 50th and 90th percentile), or 0.
func KillSeconds(path string) float64 {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	var f struct {
		RaidHealing struct {
			FightSeconds []float64 `json:"fightSeconds"`
		} `json:"raidHealing"`
	}
	if json.Unmarshal(data, &f) != nil || len(f.RaidHealing.FightSeconds) < 2 {
		return 0
	}
	return f.RaidHealing.FightSeconds[1]
}

// hasTankSwaps is whether an encounter file has the logs' tank swaps (tankSwaps, from_logs.py): then
// a boss with no tank_swap_seconds is one the logs' main tank held alone.
func hasTankSwaps(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var f struct {
		TankSwaps json.RawMessage `json:"tankSwaps"`
	}
	return json.Unmarshal(data, &f) == nil && len(f.TankSwaps) > 0 && string(f.TankSwaps) != "null"
}

// logsFile is the part of an encounter file ReadLogs reads.
type logsFile struct {
	Name    string `json:"name"`
	Healing struct {
		Healers int `json:"healers"`
	} `json:"healing"`
	RaidHealing *struct {
		RaidSize            int     `json:"raidSize"`
		Tanks               int     `json:"tanks"`
		Healers             int     `json:"healers"`
		HpsOnTanks          float64 `json:"hpsOnTanks"`
		HpsOnOthers         float64 `json:"hpsOnOthers"`
		DeathsOthersPerKill float64 `json:"deathsOthersPerKill"`
		DeathsTanksPerKill  float64 `json:"deathsTanksPerKill"`
		KillsWithoutDeath   string  `json:"killsWithoutDeath"`
	} `json:"raidHealing"`
	RaidReports []json.RawMessage `json:"raidReports"`
}

func readLogsFile(path string) (logsFile, int, bool) {
	var f logsFile
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &f) != nil || f.RaidHealing == nil || f.RaidHealing.RaidSize == 0 {
		return f, 0, false
	}
	// The kills: "2/6" kills without a death, else the reports.
	kills := len(f.RaidReports)
	var a, b int
	if _, err := fmt.Sscanf(f.RaidHealing.KillsWithoutDeath, "%d/%d", &a, &b); err == nil && b > 0 {
		kills = b
	}
	return f, max(kills, 1), true
}

// ReadLogs is an encounter file's logs, or nil when it has none. Its lines are pooled over the
// scored bosses beside it (PooledDeaths); an error when one of them is missing or its unhealable
// kills can't be read.
func ReadLogs(path string) (*Logs, error) {
	f, kills, ok := readLogsFile(path)
	if !ok {
		return nil, nil
	}
	own, err := othersPerKill(path, f, kills)
	if err != nil {
		return nil, err
	}
	tank, other, err := PooledDeaths(filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	rh := f.RaidHealing
	share := 0.0
	if rh.HpsOnTanks+rh.HpsOnOthers > 0 {
		share = rh.HpsOnTanks / (rh.HpsOnTanks + rh.HpsOnOthers)
	}
	return &Logs{RaidSize: rh.RaidSize, Tanks: rh.Tanks, TankHealers: f.Healing.Healers, RaidHealers: rh.Healers, TankShare: share,
		OthersPerKill: other, TanksPerKill: tank, BossOthersPerKill: own, Kills: kills}, nil
}

// othersPerKill is a boss file's others' deaths a kill, net of its unhealable kills.
func othersPerKill(path string, f logsFile, kills int) (float64, error) {
	others := f.RaidHealing.DeathsOthersPerKill
	if names := UnhealableKillers[strings.TrimSuffix(filepath.Base(path), ".json")]; len(names) > 0 {
		n, err := killedBy(path, f.Name, kills, names)
		if err != nil {
			return 0, err
		}
		others = max(0, others-n)
	}
	return others, nil
}

// ScoredBosses are the boss files the healer and tank scores run on (tools/dps_report/tankheal.py's
// BOSSES), whose logs the pooled lines are built from: an explicit list, so a file added beside them
// doesn't move the line.
var ScoredBosses = []string{"gharalis", "kathris", "dusksong", "anara"}

// PooledDeaths is the tanks' and the others' deaths a kill over the scored bosses in dir, kills
// weighed alike; the others' net of the unhealable kills. A boss's deaths a kill times its kills is
// its deaths, rounded back to a whole number (the files keep two decimals). An error when a scored
// boss's file is missing or has no logs.
func PooledDeaths(dir string) (tank, other float64, err error) {
	var tankDeaths, otherDeaths float64
	kills := 0
	for _, boss := range ScoredBosses {
		path := filepath.Join(dir, boss+".json")
		f, k, ok := readLogsFile(path)
		if !ok {
			return 0, 0, fmt.Errorf("pooled lines: %s has no logs (ScoredBosses)", path)
		}
		own, err := othersPerKill(path, f, k)
		if err != nil {
			return 0, 0, err
		}
		tankDeaths += math.Round(f.RaidHealing.DeathsTanksPerKill * float64(k))
		otherDeaths += math.Round(own * float64(k))
		kills += k
	}
	return tankDeaths / float64(kills), otherDeaths / float64(kills), nil
}

// PooledTankDeaths is the tanks' deaths a kill pooled over the scored bosses in dir (PooledDeaths):
// the logs' tanks died 9 times in the 37 Hyjal kills since client 1.60.1.71619, 0 times on two of the four bosses.
func PooledTankDeaths(dir string) (float64, error) {
	tank, _, err := PooledDeaths(dir)
	return tank, err
}

// PooledOtherDeaths is the others' deaths a kill pooled over the scored bosses in dir, net of the
// unhealable kills (PooledDeaths): (12 + 18 + 10 + 12) / 37 = 1.41 on the Hyjal files.
func PooledOtherDeaths(dir string) (float64, error) {
	_, other, err := PooledDeaths(dir)
	return other, err
}

// UnhealableKillers are, by encounter file, the abilities its raid side leaves out as damage no
// healer can keep anyone through (from_logs.py's raid_skip), whose kills leave the raid line too, so
// the line counts only deaths of the damage the bench deals (the coordinator's call, 2026-12-14):
// Dusksong's Ruination, 9,471 to 11,027 Shadow, killed 11 non-tanks in her first 6 kills (6.67 a kill, 4.83
// without them) and 3 in the 6 since client 1.60.1.71619 (2.17 a kill, 1.67 without them).
var UnhealableKillers = map[string][]string{"dusksong": {"Ruination"}}

// RaidLogsFile is the Warcraft Logs raid pull beside the encounter files (raid_from_logs.py's input),
// whose killers count each boss's deaths by the ability that dealt the killing blow.
const RaidLogsFile = "logs/forever_hyjal_raid_dec23.json"

// killedBy is the deaths a kill the raid pull beside path counts to these killers on the boss of
// this name. An error, never 0, when the pull is missing, has no such boss, or counts other kills
// than the file's: a re-pull would otherwise put the unhealable deaths quietly back in the line.
func killedBy(path, name string, kills int, killers []string) (float64, error) {
	pullPath := filepath.Join(filepath.Dir(path), RaidLogsFile)
	data, err := os.ReadFile(pullPath)
	if err != nil {
		return 0, fmt.Errorf("%s: the unhealable kills of %s: %w", path, strings.Join(killers, ", "), err)
	}
	var pull map[string]json.RawMessage // a boss by encounter id, and _site
	if err := json.Unmarshal(data, &pull); err != nil {
		return 0, fmt.Errorf("%s: %w", pullPath, err)
	}
	for _, raw := range pull {
		var b struct {
			Name    string         `json:"name"`
			Fights  int            `json:"fights"`
			Killers map[string]int `json:"killers"`
		}
		if json.Unmarshal(raw, &b) != nil || b.Name != name {
			continue
		}
		if b.Fights != kills || kills == 0 {
			return 0, fmt.Errorf("%s: the raid pull %s counts %d kills of %s, the file %d: re-derive the file from the pull (raid_from_logs.py) or the line would count deaths it leaves out",
				path, pullPath, b.Fights, name, kills)
		}
		n := 0
		for _, k := range killers {
			n += b.Killers[k]
		}
		return float64(n) / float64(kills), nil
	}
	return 0, fmt.Errorf("%s: the raid pull %s has no %s", path, pullPath, name)
}

// EncounterFight is a loaded encounter as a fight, with no kill length.
func EncounterFight(enc *tankscore.Encounter) Fight {
	f := Fight{Name: enc.Name, Description: enc.Notes, Encounter: enc.Encounter, Tanks: 1}
	for _, t := range enc.Encounter.Targets {
		if t.TankSwapSeconds > 0 {
			f.Tanks = 2
		}
	}
	return f
}

// onTanks is whether an event only ever hits tanks.
func onTanks(e *proto.RaidDamageEvent) bool {
	return e.Who == proto.RaidDamageEvent_Tanks || e.Who == proto.RaidDamageEvent_BossTarget
}

// Role is who a raid slot holds.
type Role int

const (
	RoleTank Role = iota
	// RoleHealer is the preset, the healer scored.
	RoleHealer
	RoleFiller
	// RoleStandIn is a stand-in healer.
	RoleStandIn
)

// Bench is a healer in a fight, with the raid around it.
type Bench struct {
	O                    Options
	Fight                Fight
	Tank, Healer, Filler *proto.Player
	// StandIns are the stand-in healers in the order a team takes them (LoadStandIns); a team needing
	// more takes them again from the first. Nil, or O.Copies, fills the team with copies of Healer.
	StandIns []*proto.Player
	Buffs    *proto.RaidBuffs
	Debuffs  *proto.Debuffs
	// Slots is who each raid slot holds, by party, and TankIndexes the tanks' raid indexes, as the
	// last Request built them.
	Slots       [][]Role
	TankIndexes []int32
}

// LoadStandIns reads the stand-in healers' requests (DefaultStandIns) for a role, from the
// repository at root ("" for the working directory).
func LoadStandIns(root, role string) ([]*proto.Player, error) {
	var out []*proto.Player
	for _, p := range DefaultStandIns(role) {
		rsr, err := ReadRequest(filepath.Join(root, p))
		if err != nil {
			return nil, err
		}
		out = append(out, FirstPlayer(rsr))
	}
	return out, nil
}

// Tanks is the tanks the role's raid has.
func (b *Bench) Tanks() int {
	if b.O.Role == "raid" {
		return 0
	}
	return b.Fight.Tanks
}

// Healers is the team's healers, the preset among them: Options.Healers, else the role's team. The
// split team (TeamSplit, the user's ruling of 2026-12-21) gives each scored role its share of the
// raid's 4 healers by the logs' healing split (SplitHealers of TeamHealers at Logs.TankShare): 1 on
// the tanks and 3 on the raid on every Hyjal boss. Dusksong's 0.34 is 1.7 healers of the logs' 5 but
// 1.3 of the raid's 4, so it rounds to 1 too. The both role has the 4. Each role carries its share of
// the logs' damage with its share of the healers, so mana binds as it does in the raid (it never bound
// when each role had the logs' whole team; docs/healing_sim.md, The score). TeamLogs is that old
// team: the logs' healers on the main tank for tank, the raid's otherwise.
func (b *Bench) Healers() int {
	if b.O.Healers > 0 {
		return b.O.Healers
	}
	if l := b.Fight.Logs; l != nil {
		if b.O.Team == TeamLogs {
			if b.O.Role == "tank" && l.TankHealers > 0 {
				return l.TankHealers
			}
			if b.O.Role != "tank" && l.RaidHealers > 0 {
				return l.RaidHealers
			}
		} else if l.RaidSize > 0 && l.TankShare > 0 {
			team := TeamHealers(l.RaidSize)
			tank, raid := SplitHealers(team, l.TankShare)
			switch b.O.Role {
			case "tank":
				return tank
			case "raid":
				return raid
			}
			return team
		}
	}
	return DefaultHealers(b.O.Role)
}

// NonTanks is the logs' raid less its tanks, or DefaultNonTanks.
func (b *Bench) NonTanks() int {
	if l := b.Fight.Logs; l != nil && l.RaidSize > l.Tanks {
		return l.RaidSize - l.Tanks
	}
	return DefaultNonTanks
}

// Fillers is the fillers: Options.Fillers, else none in the tank role and the non-tanks less the
// healers otherwise. In the tank role nothing hits a filler, and an idle filler gives the healers no
// buff, so the raid's 13 cost half the bench's time for nothing (the A/B of 2026-12-14: every preset's
// carry within 0.7 of an error; docs/healing_sim.md, A cheaper bench).
func (b *Bench) Fillers() int {
	if b.O.Fillers >= 0 {
		return b.O.Fillers
	}
	if b.O.Role == "tank" {
		return 0
	}
	return max(b.NonTanks()-b.Healers(), 0)
}

// Lines are the role's lines under LineDeaths: the deaths a fight of the tanks and of the others a
// failure of 1 stands for, TankLineDeaths and RaidLineDeaths, the others' scaled to a team built
// smaller or bigger than the logs' raid (-fillers).
func (b *Bench) Lines() (tank, other float64) {
	return TankLineDeaths, RaidLineDeaths * float64(b.Healers()+b.Fillers()) / float64(b.NonTanks())
}

// Line is the deaths a fight (LineDeaths) or the share of fights with a death (LineFights) a
// failure of 1 stands for in the role.
func (b *Bench) Line() float64 {
	if b.O.Line == LineFights {
		if b.O.Role == "raid" {
			return OtherLine
		}
		return TankLine
	}
	tank, other := b.Lines()
	switch b.O.Role {
	case "tank":
		return tank
	case "raid":
		return other
	}
	return tank + other
}

// Request builds the raid and the fight at a scale of the damage. With floor, every player is
// topped off by the stand-in heal stream instead of the healers healing.
func (b *Bench) Request(scale float64, floor bool) (*proto.RaidSimRequest, error) {
	tanks, healers, fillers := b.Tanks(), b.Healers(), b.Fillers()
	// The tank role keeps the fillers, idle (below): a raid around the tank, so a heal that jumps
	// (Prayer of Mending) has the raid to land on, not only the tank and the healer
	// (healer_fairness-20261104-1). They take no damage there, since the role drops the raid's.

	// The tanks go in the first party, the healers together from the next party on (a healer party,
	// as raids put them, so a shaman's Mana Tide reaches the healers), the preset first, and the
	// fillers in the slots left.
	total := tanks + healers + fillers
	if total > 40 {
		return nil, fmt.Errorf("%d players, 40 at most", total)
	}
	firstHealerParty := (tanks + 4) / 5
	numParties := max((total+4)/5, firstHealerParty+(healers+4)/5)
	b.Slots = make([][]Role, numParties)
	place := func(r Role, party int) {
		for len(b.Slots[party]) == 5 {
			party = (party + 1) % numParties
		}
		b.Slots[party] = append(b.Slots[party], r)
	}
	for i := 0; i < tanks; i++ {
		place(RoleTank, 0)
	}
	for i := 0; i < healers; i++ {
		r := RoleStandIn
		if i == 0 {
			r = RoleHealer
		}
		place(r, firstHealerParty+i/5)
	}
	for i := 0; i < fillers; i++ {
		place(RoleFiller, 0)
	}

	raid := &proto.Raid{Buffs: b.Buffs, Debuffs: b.Debuffs}
	b.TankIndexes = nil
	for pi, party := range b.Slots {
		raid.Parties = append(raid.Parties, &proto.Party{})
		for si, r := range party {
			if r == RoleTank {
				idx := int32(pi*5 + si)
				b.TankIndexes = append(b.TankIndexes, idx)
				raid.Tanks = append(raid.Tanks, &proto.UnitReference{Type: proto.UnitReference_Player, Index: idx})
			}
		}
	}
	standIns := b.StandIns
	if b.O.Copies || len(standIns) == 0 {
		standIns = []*proto.Player{b.Healer}
	}
	standIn := 0
	for pi, party := range b.Slots {
		for si, r := range party {
			var player *proto.Player
			switch r {
			case RoleTank:
				player = clonePlayer(b.Tank)
				// A tank faces the boss: the boss parries and blocks it, and its parries haste the swing.
				player.InFrontOfTarget = true
			case RoleHealer:
				player = clonePlayer(b.Healer)
			case RoleStandIn:
				player = clonePlayer(standIns[standIn%len(standIns)])
			default:
				player = clonePlayer(b.Filler)
			}
			if r == RoleHealer || r == RoleStandIn {
				// The preset reacts in the bench's time; the stand-ins a little apart, spread ±25% around it,
				// so no two healers act in lockstep.
				spread := 0.0
				if r == RoleStandIn && healers > 2 {
					spread = -0.25 + 0.5*float64(standIn)/float64(healers-2)
				} else if r == RoleStandIn {
					spread = 0.25
				}
				player.ReactionTimeMs = int32(1000 * b.O.Reaction * (1 + spread))
				// Each healer's own StopCast (a preset's knob, 2026-12-21), unless -stopcast sets every one's.
				if b.O.StopCast >= 0 {
					player.StopCastOverheal = b.O.StopCast
				} else if player.StopCastOverheal == 0 {
					player.StopCastOverheal = BenchStopCast
				}
				if r == RoleStandIn {
					standIn++
				}
			}
			player.HealingModel = nil
			if r == RoleFiller {
				// The fillers stand idle: they're there to take the raid's damage and be healed, and an idle
				// Frost mage casts no Ice Barrier, which soaked about 19 DTPS of each one's damage (the
				// 2026-12-13 audit).
				player.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
			}
			player.Name = fmt.Sprintf("Player %d", pi*5+si+1)
			if (r == RoleHealer || r == RoleStandIn) && b.O.Role == "tank" {
				for _, idx := range b.TankIndexes {
					player.HealAssignment = append(player.HealAssignment, &proto.UnitReference{Type: proto.UnitReference_Player, Index: idx})
				}
			}
			if floor {
				// A full heal every 1.5 ± 0.5 s: only a one-shot or a burst between heals kills.
				player.HealingModel = &proto.HealingModel{Hps: 50000, CadenceSeconds: 1.5, CadenceVariation: 0.5}
				if r == RoleHealer || r == RoleStandIn {
					player.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
				}
			}
			raid.Parties[pi].Players = append(raid.Parties[pi].Players, player)
		}
	}
	raid.NumActiveParties = int32(len(raid.Parties))
	b.innervateTeam(raid)

	encounter := googleProto.Clone(b.Fight.Encounter).(*proto.Encounter)
	encounter.Duration = b.O.Duration
	encounter.DurationVariation = 0
	encounter.TrackHealth = true
	encounter.RaidDamageHitsPerMinute = 0
	encounter.RaidDamage = nil
	for _, e := range b.Fight.Encounter.RaidDamage {
		if (b.O.Role == "tank" && !onTanks(e)) || (b.O.Role == "raid" && onTanks(e)) {
			continue
		}
		encounter.RaidDamage = append(encounter.RaidDamage, googleProto.Clone(e).(*proto.RaidDamageEvent))
	}
	for _, target := range encounter.Targets {
		if b.O.Role == "raid" {
			target.TankIndex = -1
			target.TankSwapSeconds = 0
		} else if tanks > 1 && target.TankSwapSeconds == 0 && b.Fight.Stint > 0 && b.Fight.Stint < b.O.Duration {
			// The tanks trade the boss at the logs' stints for the whole kill.
			target.TankSwapSeconds = b.Fight.Stint
		}
		// The tank side is a rate a second of tanking, and the boss melees only part of the kill
		// (Gharalis 90 of 210 s): he trades the tanks by the logs' stretches and gaps, as in the tank
		// bench (core's registerSwapStretches), his tank-side events landing only in a stretch. On
		// Dusksong, held by her main tank alone (mainTankShare 1), the timer only switches it on.
		// The both role trades them the same way (it took the boss's melee unbroken for the whole kill
		// before 2026-12-21, half again the tank role's tank damage on Gharalis).
		if sw := b.Fight.Swaps; b.O.Role != "raid" && tanks > 1 && target.TankIndex >= 0 && sw != nil &&
			len(sw.StretchSeconds) == 3 && len(sw.GapSeconds) == 3 && sw.MainTankShare > 0 {
			target.TankSwapStretchSeconds = sw.StretchSeconds
			target.TankSwapGapSeconds = sw.GapSeconds
			// A stretch ends early when its tank's health runs under the logs' handoff (handoffBelow).
			target.TankSwapHandoffHealth = sw.HandoffBelow
			target.MainTankShare = sw.MainTankShare
			if target.TankSwapSeconds == 0 {
				target.TankSwapSeconds = b.O.Duration
			}
		}
	}
	ScaleDamage(encounter, scale)

	seed := tankscore.Seed(b.O.Seed)
	if b.O.FirstSeed != 0 {
		seed = b.O.FirstSeed
	}
	seed += b.Fight.SeedOffset
	return &proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: int32(b.O.Iterations), RandomSeed: seed, UseLabeledRands: b.O.Labeled, SaveAllValues: b.O.AllValues},
	}, nil
}

// InnervateOrder is whom a bench druid Innervates: the first other healer of the team in this order
// (the priest gains most: 16 of the logs' 33 priests got one, about 26 mana a second), else itself.
var InnervateOrder = []proto.Class{proto.Class_ClassPriest, proto.Class_ClassPaladin, proto.Class_ClassShaman}

// innervateTeam points each Restoration druid healer's Innervate at the team's healer who gains most
// (InnervateOrder), the preset's and the stand-ins' alike, as a raid's druid would. The requests keep
// Innervate on the druid itself for the UI, where a druid plays alone. Its rotation's Innervate lines
// then cast the druid's Innervate on that healer (core tags it with the druid's raid index) and read
// that healer's mana where they read their own.
func (b *Bench) innervateTeam(raid *proto.Raid) {
	var healers []int32
	for pi, party := range b.Slots {
		for si, r := range party {
			if r == RoleHealer || r == RoleStandIn {
				healers = append(healers, int32(pi*5+si))
			}
		}
	}
	player := func(idx int32) *proto.Player { return raid.Parties[idx/5].Players[idx%5] }
	for _, idx := range healers {
		p := player(idx)
		resto := p.GetRestorationDruid()
		if resto == nil {
			continue
		}
		target := int32(-1)
		for _, class := range InnervateOrder {
			for _, other := range healers {
				if other != idx && player(other).Class == class {
					target = other
					break
				}
			}
			if target >= 0 {
				break
			}
		}
		if target < 0 {
			continue
		}
		resto = googleProto.Clone(resto).(*proto.RestorationDruid)
		if resto.Options == nil {
			resto.Options = &proto.RestorationDruid_Options{}
		}
		resto.Options.InnervateTarget = &proto.UnitReference{Type: proto.UnitReference_Player, Index: target}
		p.Spec = &proto.Player_RestorationDruid{RestorationDruid: resto}
		if p.Rotation != nil {
			ref := &proto.UnitReference{Type: proto.UnitReference_Player, Index: target}
			for _, item := range p.Rotation.PriorityList {
				retargetInnervate(item.GetAction(), idx, ref)
			}
		}
	}
}

// InnervateSpellID is Innervate's spell (core.InnervateAura, the druid's castable 29166).
const InnervateSpellID = 29166

// retargetInnervate makes an APL action that casts Innervate cast the druid's (raid index druid)
// Innervate on target: the spell tagged with the druid's index, and the action's own mana values
// read target's mana.
func retargetInnervate(action *proto.APLAction, druid int32, target *proto.UnitReference) {
	if action == nil {
		return
	}
	cast := action.GetCastSpell()
	if cast == nil || cast.SpellId.GetSpellId() != InnervateSpellID {
		return
	}
	cast.SpellId.Tag = druid
	setManaSource(action.Condition.ProtoReflect(), target)
}

// setManaSource points every mana value under a message with no source unit of its own at unit.
func setManaSource(m protoreflect.Message, unit *proto.UnitReference) {
	if !m.IsValid() {
		return
	}
	switch v := m.Interface().(type) {
	case *proto.APLValueCurrentMana:
		if v.SourceUnit == nil {
			v.SourceUnit = googleProto.Clone(unit).(*proto.UnitReference)
		}
		return
	case *proto.APLValueCurrentManaPercent:
		if v.SourceUnit == nil {
			v.SourceUnit = googleProto.Clone(unit).(*proto.UnitReference)
		}
		return
	}
	m.Range(func(fd protoreflect.FieldDescriptor, val protoreflect.Value) bool {
		switch {
		case fd.IsList() && fd.Message() != nil:
			for i := 0; i < val.List().Len(); i++ {
				setManaSource(val.List().Get(i).Message(), unit)
			}
		case fd.Message() != nil && !fd.IsMap():
			setManaSource(val.Message(), unit)
		}
		return true
	})
}

// ScaleDamage multiplies all of an encounter's damage, the boss's melee too, by scale. A request
// Request built at scale 1 and scaled here is the one it builds at that scale.
func ScaleDamage(encounter *proto.Encounter, scale float64) {
	for _, e := range encounter.RaidDamage {
		e.MinDamage *= scale
		e.MaxDamage *= scale
	}
	for _, target := range encounter.Targets {
		target.MinBaseDamage *= scale
	}
}

// Result is what a sim tells about the healer scored (the preset, not the stand-ins) and the raid.
type Result struct {
	Hps, Ehps, Overheal, Healing, ManaSpent, ManaEnd, Tto float64
	TankDtps, RaidDtps, TankScares, RaidScares            float64
	TankDied, OtherDied, AnyDied, FirstDeath              float64
	// The deaths a fight, of the tanks and of the others.
	TankDeaths, OtherDeaths float64
	Duration                float64
	// Active is the share of the fight the healer scored spent casting: its casts' cast times (a
	// GCD for an instant, a channel's time; core's cast_time_ms), a cancelled heal's whole cast
	// time included, so a little over the time it was busy.
	Active float64
	// Iterations is the fights the sim ran.
	Iterations int
	// Failures is each fight's failure in seed order: its mean is the bench's Failure.
	Failures []float64
	// Died is each fight's death in the role (Failed), 1 or 0 in seed order: its mean over SafeShare
	// is SafeFailure.
	Died []float64
}

// Run sims the bench at a scale of the damage.
func (b *Bench) Run(scale float64, floor bool) (Result, error) {
	req, err := b.Request(scale, floor)
	if err != nil {
		return Result{}, err
	}
	res := core.RunRaidSimConcurrent(req)
	if res.Error != nil {
		return Result{}, fmt.Errorf("%s", res.Error.Message)
	}
	return b.Read(res), nil
}

// Read is the result of a sim of a request the bench built.
func (b *Bench) Read(res *proto.RaidSimResult) Result {
	r := Result{Duration: res.AvgIterationDuration}
	for pi, party := range res.RaidMetrics.Parties {
		for si, m := range party.Players {
			who := b.Slots[pi][si]
			r.RaidDtps += m.Dtps.Avg
			r.RaidScares += m.ScaresAvg
			switch who {
			case RoleTank:
				r.TankDtps += m.Dtps.Avg
				r.TankScares += m.ScaresAvg
			case RoleHealer:
				r.Hps += m.Hps.Avg
				r.Ehps += m.Ehps.Avg
				r.ManaSpent += m.ManaSpentAvg
				r.ManaEnd += m.ManaEnd.Avg
				r.Tto += m.Tto.Avg
				for _, a := range m.Actions {
					for _, t := range a.Targets {
						r.Healing += t.Healing
						r.Overheal += t.Overhealing
						r.Active += t.CastTimeMs / 1000
					}
				}
			}
		}
	}
	if hf := res.RaidMetrics.HealingFight; hf != nil && hf.Fights > 0 {
		n := float64(hf.Fights)
		r.Iterations = int(hf.Fights)
		r.TankDied = float64(hf.FightsTankDeath) / n
		r.OtherDied = float64(hf.FightsOtherDeath) / n
		r.AnyDied = float64(hf.FightsAnyDeath) / n
		r.TankDeaths = float64(hf.TankDeaths) / n
		r.OtherDeaths = float64(hf.OtherDeaths) / n
		if hf.FightsAnyDeath > 0 {
			r.FirstDeath = hf.FirstDeathSecondsSum / float64(hf.FightsAnyDeath)
		}
		r.Failures = b.FightFailures(hf)
		if r.Duration > 0 {
			r.Active /= n * r.Duration
		}
		r.Died = make([]float64, len(hf.FightDeaths))
		for i, flags := range hf.FightDeaths {
			if Failed(b.O.Role, flags) {
				r.Died[i] = 1
			}
		}
	}
	return r
}

// HealerMana is the preset's mana when the fight starts (its final stats in the team, buffs
// included): what Result.ManaEnd is a share of.
func (b *Bench) HealerMana() (float64, error) {
	req, err := b.Request(1, false)
	if err != nil {
		return 0, err
	}
	cs := core.ComputeStats(&proto.ComputeStatsRequest{Raid: req.Raid, Encounter: req.Encounter})
	if cs.ErrorResult != "" {
		return 0, fmt.Errorf("%s", cs.ErrorResult)
	}
	for pi, party := range cs.RaidStats.GetParties() {
		for si, ps := range party.Players {
			if pi < len(b.Slots) && si < len(b.Slots[pi]) && b.Slots[pi][si] == RoleHealer && ps.FinalStats != nil {
				return ps.FinalStats.Stats[proto.Stat_StatMana], nil
			}
		}
	}
	return 0, fmt.Errorf("no healer in the team")
}

// SafeShare is the safe carry's line: the share of fights with a death in the role (a tank's in the
// tank role, anyone's otherwise). The safe carry, the damage at which 2% of fights have one, is how
// far from deathless the team is: shown, not scored (the user's call, 2026-12-14).
const SafeShare = 0.02

// SafeFailure is a sim's share of fights with a death in the role over SafeShare: the safe carry is
// where it reaches 1.
func SafeFailure(r Result) float64 {
	if len(r.Died) == 0 {
		return 0
	}
	n := 0.0
	for _, d := range r.Died {
		n += d
	}
	return n / float64(len(r.Died)) / SafeShare
}

// FightFailures is each fight's failure, in seed order, whose mean is the failure: under LineDeaths
// the role's deaths in it over the line, under LineFights whether it failed over the line.
//
// Role both under LineFights fails on whichever line its fights are further over (Failure: the larger
// of the tank deaths' share over TankLine and the others' over OtherLine), so each fight's failure is
// its own death on that line, and their mean is Failure's.
func (b *Bench) FightFailures(hf *proto.HealingFightMetrics) []float64 {
	line := b.Line()
	bothBit := int32(0) // role both under LineFights: the fight_deaths bit of the binding line
	if b.O.Line == LineFights && b.O.Role == "both" && hf.Fights > 0 {
		n := float64(hf.Fights)
		bothBit = 1
		if float64(hf.FightsOtherDeath)/n/OtherLine > float64(hf.FightsTankDeath)/n/TankLine {
			bothBit, line = 2, OtherLine
		}
	}
	out := make([]float64, len(hf.FightDeaths))
	for i, flags := range hf.FightDeaths {
		var v float64
		if bothBit != 0 {
			if flags&bothBit != 0 {
				v = 1
			}
		} else if b.O.Line == LineFights {
			if Failed(b.O.Role, flags) {
				v = 1
			}
		} else {
			if i < len(hf.FightTankDeaths) && b.O.Role != "raid" {
				v += float64(hf.FightTankDeaths[i])
			}
			if i < len(hf.FightOtherDeaths) && b.O.Role != "tank" {
				v += float64(hf.FightOtherDeaths[i])
			}
		}
		if line > 0 {
			out[i] = v / line
		} else if v > 0 {
			out[i] = math.Inf(1)
		}
	}
	return out
}

// Failure is how far over its line a sim's deaths are: 1 is on the line.
func (b *Bench) Failure(r Result) float64 {
	line := b.Line()
	var v float64
	switch {
	case b.O.Line == LineFights && b.O.Role == "tank":
		v = r.TankDied
	case b.O.Line == LineFights && b.O.Role == "raid":
		v = r.AnyDied
	case b.O.Line == LineFights:
		return max(r.TankDied/TankLine, r.OtherDied/OtherLine)
	case b.O.Role == "tank":
		v = r.TankDeaths
	case b.O.Role == "raid":
		v = r.OtherDeaths
	default:
		v = r.TankDeaths + r.OtherDeaths
	}
	if line <= 0 {
		if v > 0 {
			return math.Inf(1)
		}
		return 0
	}
	return v / line
}

// Failed is whether a fight failed in a role under LineFights, from its deaths
// (HealingFightMetrics.fight_deaths: 1 a tank, 2 another, 3 both). For role both it is any death.
func Failed(role string, deaths int32) bool {
	if role == "tank" {
		return deaths&1 != 0
	}
	return deaths != 0
}

// Carry is the damage carried and the bracket it was found in: the two closest scales the search
// simmed, on either side of the line, and their failures. When the search never crossed the line,
// K is the end it stopped at and a flag says which: Saturated, the failure stayed under 1 up to the
// top scale (the healer carries at least K); Floored, it was 1 or more down to the bottom scale (the
// healer carries at most K). K never leaves [Lo, Hi].
type Carry struct {
	K              float64
	Lo, Hi         float64
	FailLo, FailHi float64
	Saturated      bool
	Floored        bool
}

// Slope is the failure's change per unit of scale between the bracket's two scales.
func (c Carry) Slope() float64 { return (c.FailHi - c.FailLo) / (c.Hi - c.Lo) }

// SecantStep is the half-width of the secant the carry's slope is read from, relative to the carry:
// sims at K×0.95 and K×1.05 on the carry's fights. The search's own bracket is 1/32 of a doubling
// wide, so two noisy failures that close give a noisy slope (the design audit, 2026-12-14).
const SecantStep = 0.05

// Secant is the failure at two scales around the carry, on the same fights.
type Secant struct {
	Lo, Hi, FailLo, FailHi float64
}

// SecantAround sims the failure at k×(1-SecantStep) and k×(1+SecantStep).
func SecantAround(k float64, failure func(float64) (float64, error)) (Secant, error) {
	s := Secant{Lo: k * (1 - SecantStep), Hi: k * (1 + SecantStep)}
	var err error
	if s.FailLo, err = failure(s.Lo); err != nil {
		return s, err
	}
	s.FailHi, err = failure(s.Hi)
	return s, err
}

// Slope is the failure's change per unit of scale across the secant, for Influence.
func (s Secant) Slope() float64 { return (s.FailHi - s.FailLo) / (s.Hi - s.Lo) }

// Elasticity is d ln(deaths) / d ln(scale) across the secant: how many percent the deaths rise for
// each percent more damage at the carry. Steep is a cliff (a healer running out of mana, so a little
// more damage kills many), gentle is spikes (deaths that come at every scale, from bursts a heal can't
// meet). NaN without deaths at both ends.
func (s Secant) Elasticity() float64 {
	if !(s.FailLo > 0) || !(s.FailHi > 0) || math.IsInf(s.FailHi, 0) {
		return math.NaN()
	}
	return math.Log(s.FailHi/s.FailLo) / math.Log(s.Hi/s.Lo)
}

// Capped is whether the search never crossed the line, so K is a bound and not the carry.
func (c Carry) Capped() bool { return c.Saturated || c.Floored }

// Warning says why K is only a bound, or is empty when the carry was bracketed.
func (c Carry) Warning() string {
	switch {
	case c.Saturated:
		return fmt.Sprintf("carry saturated: failure %.3f < 1 still at the top scale %g, so the carry is at least %g", c.FailHi, c.Hi, c.K)
	case c.Floored:
		return fmt.Sprintf("carry floored: failure %.3f >= 1 already at the bottom scale %g, so the carry is at most %g", c.FailLo, c.Lo, c.K)
	}
	return ""
}

// Carry is the damage scale at which the deaths reach their line: bracketed by doubling or halving,
// narrowed by bisection, then interpolated between the two closest scales.
func (b *Bench) Carry() (Carry, error) {
	return CarrySearch(func(k float64) (float64, error) {
		r, err := b.Run(k, false)
		return b.Failure(r), err
	})
}

// CarrySearch is Carry's search on a failure function of the scale, between 1/64 and 64. It stops at
// the first error. The bracket moves both ends as it doubles or halves, so its two scales are always
// the last pair simmed; one that never crosses the line skips the bisection and comes back Saturated
// or Floored (Interpolate).
func CarrySearch(failure func(float64) (float64, error)) (Carry, error) {
	var err error
	f := func(k float64) float64 {
		if err != nil {
			return 0
		}
		var fk float64
		fk, err = failure(k)
		return fk
	}
	lo, hi := 1.0, 1.0
	flo, fhi := f(1), 0.0
	if flo >= 1 {
		for flo >= 1 && lo > 1.0/64 {
			hi, fhi = lo, flo
			lo /= 2
			flo = f(lo)
		}
	} else {
		hi = 2
		fhi = f(hi)
		for fhi < 1 && hi < 64 {
			lo, flo = hi, fhi
			hi *= 2
			fhi = f(hi)
		}
	}
	for i := 0; i < 5 && flo < 1 && fhi >= 1; i++ {
		mid := (lo + hi) / 2
		if fm := f(mid); fm < 1 {
			lo, flo = mid, fm
		} else {
			hi, fhi = mid, fm
		}
	}
	if err != nil {
		return Carry{}, err
	}
	return Interpolate(lo, hi, flo, fhi), nil
}

// LatticeStep is the warm search's scale step: it sims only scales LatticeStep^j, so the bracket it
// ends on is the same adjacent pair wherever it starts, and 10% wide, the secant the carry's slope and
// error are read from (SecantStep's ±5%).
const LatticeStep = 1.1

// latticeEnd bounds the warm search's j: LatticeStep^±44 is about 1/66 to 66, CarrySearch's ends.
const latticeEnd = 44

// LatticeScale is the lattice's j-th scale.
func LatticeScale(j int) float64 { return math.Pow(LatticeStep, float64(j)) }

// LatticeSearch is the carry's search started from a carry found before (k0, the nearest lattice
// scale; 1 when k0 isn't positive): it sims lattice scales outward from there until two adjacent
// ones bracket the line, so a good k0 costs two sims. K is interpolated between them on a power law
// (InterpolateLog), as the failure rises about as a power of the damage. Capped at the lattice's ends.
func LatticeSearch(k0 float64, failure func(float64) (float64, error)) (Carry, error) {
	j := 0
	if k0 > 0 {
		j = int(math.Round(math.Log(k0) / math.Log(LatticeStep)))
	}
	j = min(max(j, -latticeEnd), latticeEnd-1)
	seen := map[int]float64{}
	f := func(j int) (float64, error) {
		if v, ok := seen[j]; ok {
			return v, nil
		}
		v, err := failure(LatticeScale(j))
		seen[j] = v
		return v, err
	}
	lo, err := f(j)
	if err != nil {
		return Carry{}, err
	}
	if lo < 1 {
		for {
			hi, err := f(j + 1)
			if err != nil {
				return Carry{}, err
			}
			if hi >= 1 || j+1 >= latticeEnd {
				return InterpolateLog(LatticeScale(j), LatticeScale(j+1), lo, hi), nil
			}
			j, lo = j+1, hi
		}
	}
	for {
		below, err := f(j - 1)
		if err != nil {
			return Carry{}, err
		}
		if below < 1 || j-1 <= -latticeEnd {
			return InterpolateLog(LatticeScale(j-1), LatticeScale(j), below, lo), nil
		}
		j, lo = j-1, below
	}
}

// InterpolateLog is Interpolate on a power law: where ln(failure) reaches 0 on the line through the
// two scales' ln(scale), ln(failure); Interpolate's linear line when a failure is 0 or infinite.
func InterpolateLog(lo, hi, flo, fhi float64) Carry {
	c := Interpolate(lo, hi, flo, fhi)
	if !c.Capped() && flo > 0 && fhi > flo && !math.IsInf(fhi, 0) {
		c.K = lo * math.Pow(hi/lo, math.Log(1/flo)/math.Log(fhi/flo))
	}
	return c
}

// Elasticity is d ln(failure) / d ln(scale) across the bracket, NaN without a failure at both ends.
func (c Carry) Elasticity() float64 {
	return Secant{Lo: c.Lo, Hi: c.Hi, FailLo: c.FailLo, FailHi: c.FailHi}.Elasticity()
}

// AtCarry is each fight's failure at the carry, from the fights at the bracket's two scales,
// interpolated as the carry is between them (linearly in the scale, the slope the error is read at).
func AtCarry(c Carry, lo, hi []float64) []float64 {
	if len(lo) != len(hi) || c.Hi <= c.Lo {
		return nil
	}
	u := (c.K - c.Lo) / (c.Hi - c.Lo)
	out := make([]float64, len(lo))
	for i := range lo {
		out[i] = lo[i] + (hi[i]-lo[i])*u
	}
	return out
}

// Interpolate is the scale where the failure reaches 1 on the line through two scales on either
// side of it, or lo when the failure doesn't rise between them. It never extrapolates: when the
// failure is under 1 at both it is hi, Saturated, and when it is 1 or more at both it is lo, Floored.
func Interpolate(lo, hi, flo, fhi float64) Carry {
	c := Carry{K: lo, Lo: lo, Hi: hi, FailLo: flo, FailHi: fhi}
	switch {
	case flo >= 1:
		c.Floored = true
	case fhi < 1:
		c.K, c.Saturated = hi, true
	case fhi > flo && !math.IsInf(fhi, 0):
		c.K = lo + (hi-lo)*(1-flo)/(fhi-flo)
	}
	return c
}

// ReadRequest reads a RaidSimRequest JSON.
func ReadRequest(path string) (*proto.RaidSimRequest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	rsr := &proto.RaidSimRequest{}
	if err := protojson.Unmarshal(data, rsr); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rsr, nil
}

// FirstPlayer is a request's first player, the one a bench request is for.
func FirstPlayer(rsr *proto.RaidSimRequest) *proto.Player {
	return rsr.Raid.Parties[0].Players[0]
}

func clonePlayer(p *proto.Player) *proto.Player {
	return googleProto.Clone(p).(*proto.Player)
}

// Influence is each fight's pull on a carry found at slope: how far the carry would move were the
// failure that fight alone, -(f_i - mean f) / slope, in seed order. Its spread over the square root
// of the fights is the carry's standard error, and the spread of two presets' difference, fight by
// fight on the same fights, their gap's paired error (PairedSE). Nil when the slope can't be used.
func Influence(failures []float64, slope float64) []float64 {
	if len(failures) == 0 || !(slope > 0) || math.IsInf(slope, 0) {
		return nil
	}
	mean := 0.0
	for _, f := range failures {
		if math.IsInf(f, 0) {
			return nil
		}
		mean += f
	}
	mean /= float64(len(failures))
	out := make([]float64, len(failures))
	for i, f := range failures {
		out[i] = -(f - mean) / slope
	}
	return out
}

// PairedSE is the standard error of the mean of a - b over their fights (b nil: of a alone), or NaN.
func PairedSE(a, b []float64) float64 {
	if len(a) == 0 || (b != nil && len(b) != len(a)) {
		return math.NaN()
	}
	var sum, sumSq float64
	for i, x := range a {
		if b != nil {
			x -= b[i]
		}
		sum += x
		sumSq += x * x
	}
	n := float64(len(a))
	mean := sum / n
	return math.Sqrt(max(sumSq/n-mean*mean, 0) / n)
}

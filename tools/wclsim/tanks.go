package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wowsims/classic/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
	googleProto "google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// The tank mode (-tank-requests DIR): each record is a log tank (tools/warcraftlogs/wcltanks.py measure's
// records carry its class, gear, talents_raw and boss). Its base is the tank bench's request of its class
// at -tank-preset (tools/tankbench/req), with the log's talents, gear and enchants on it as for a DPS
// player. Nothing is simmed: the requests are written to DIR for tankbench, which sets the encounter,
// the healing and the scoring itself (tankbench -encounter tools/encounters/<boss>.json DIR/<boss>__*.json).

const tankReqDir = "tools/tankbench/req"

var tankBase = map[string]string{
	"warrior": "warrior_protection",
	"paladin": "paladin_protection",
	"druid":   "druid_bear",
	"shaman":  "shaman_warden",
}

type tankRecord struct {
	Boss string `json:"boss"`
}

type tankManifest struct {
	File      string   `json:"file"`
	Report    string   `json:"report"`
	Fight     int      `json:"fight"`
	Name      string   `json:"name"`
	Class     string   `json:"class"`
	Boss      string   `json:"boss"`
	Base      string   `json:"base"`
	Talents   string   `json:"talents"`
	Fallbacks []string `json:"fallbacks,omitempty"`
	Missing   []string `json:"missing_items,omitempty"`
	Enchants  []string `json:"enchant_notes,omitempty"`
	Unmapped  []string `json:"unmapped_talents,omitempty"`
}

func writeTankRequests(ctx *context, data []byte, records []*record, dir, setup string) error {
	var bosses []tankRecord
	if err := json.Unmarshal(data, &bosses); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var manifest []tankManifest
	for i, r := range records {
		base, ok := tankBase[norm(r.Class)]
		if !ok {
			fmt.Fprintf(os.Stderr, "%s: no tank request for class %s\n", r.Name, r.Class)
			continue
		}
		reqPath := filepath.Join(tankReqDir, base+"_"+setup+".json")
		reqData, err := os.ReadFile(reqPath)
		if err != nil {
			return err
		}
		rsr := &proto.RaidSimRequest{}
		if err := protojson.Unmarshal(reqData, rsr); err != nil {
			return fmt.Errorf("%s: %w", reqPath, err)
		}
		res := &result{Report: r.Report, Fight: r.Fight, Name: r.Name, Class: r.Class}
		player := rsr.Raid.Parties[0].Players[0]
		player.Name = r.Name
		if r.Race != nil && *r.Race != "" {
			if race, ok := simRace(*r.Race); ok {
				player.Race = race
			}
		} else {
			res.Fallbacks = append(res.Fallbacks, "race unknown, preset's "+strings.TrimPrefix(player.Race.String(), "Race"))
		}
		talents, _, note, unmapped := parseTalents(r, ctx.client)
		res.UnmappedTalents = unmapped
		if talents != "" {
			if missing := activesMissing(r.Class, talents, player.TalentsString); len(missing) > 0 {
				res.Fallbacks = append(res.Fallbacks, fmt.Sprintf("rotation: %s's talents lack the log's %s", base, strings.Join(missing, ", ")))
			}
			player.TalentsString = talents
			if n := talentPoints(talents); n > 51 {
				player.BonusTalentPoints = int32(n - 51)
			}
		} else {
			res.Fallbacks = append(res.Fallbacks, "talents: preset's ("+note+")")
		}
		if len(r.Gear) > 0 {
			ctx.equip(player, r, res)
		} else {
			res.Fallbacks = append(res.Fallbacks, "gear: preset's (the log has no combatantinfo)")
		}
		if ib := player.Buffs; ib != nil {
			worldBuffsOff(ib)
		}
		(&built{rsr: rsr}).logFlaskElixirsFood(r, ctx.uptime, res)
		boss := bosses[i].Boss
		file := fmt.Sprintf("%s__%s_%s_%d.json", boss, safeName(r.Name), r.Report, r.Fight)
		out, err := protojson.MarshalOptions{Multiline: true}.Marshal(googleProto.Message(rsr))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, file), out, 0o644); err != nil {
			return err
		}
		manifest = append(manifest, tankManifest{File: file, Report: r.Report, Fight: r.Fight, Name: r.Name, Class: r.Class,
			Boss: boss, Base: base + "_" + setup, Talents: player.TalentsString, Fallbacks: res.Fallbacks,
			Missing: res.MissingItems, Enchants: res.Enchants, Unmapped: res.UnmappedTalents})
	}
	m, _ := json.MarshalIndent(manifest, "", " ")
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), m, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "wrote %d tank requests to %s\n", len(manifest), dir)
	return nil
}

// The consumables a tank request takes from the log: its flask, its elixirs and its food. The raid's buffs stay
// the preset's, the ideal raid's.
var tankElixirFields = []string{"agility_elixir", "mana_regen_elixir", "strength_buff", "attack_power_buff",
	"spell_power_buff", "shadow_power_buff", "fire_power_buff", "frost_power_buff", "nature_power_buff",
	"armor_elixir", "health_elixir", "intellect_elixir", "spirit_elixir"}

// logFlaskElixirsFood puts the log's flask, elixirs and food (the auras on the tank at the pull, as for the DPS
// players' log-buffs sim) on the request in place of the preset's. Each of the three falls back to the preset's
// only when the log shows none of its kind: no flask leaves the preset's flask, no mapped elixir leaves the
// preset's elixirs (all of them, so a tank with one log elixir takes only that one), no Well Fed leaves the
// preset's food. The log's food is the preset's food: Forever's foods are new spells we don't tell apart (buffs.go).
func (b *built) logFlaskElixirsFood(r *record, uptime float64, res *result) {
	player := b.rsr.Raid.Parties[0].Players[0]
	if player.Consumes == nil {
		player.Consumes = &proto.Consumes{}
	}
	scratch := &result{}
	log := b.withLogBuffs(r, uptime, scratch).consumes.ProtoReflect()
	dst := player.Consumes.ProtoReflect()
	fields := dst.Descriptor().Fields()
	take := func(names ...string) bool {
		shown := false
		for _, n := range names {
			if fd := fields.ByName(protoreflect.Name(n)); fd != nil && isSet(fd, log.Get(fd)) {
				shown = true
			}
		}
		if shown {
			for _, n := range names {
				if fd := fields.ByName(protoreflect.Name(n)); fd != nil {
					dst.Set(fd, log.Get(fd))
				}
			}
		}
		return shown
	}
	if !take("flask") {
		res.Fallbacks = append(res.Fallbacks, "flask: preset's (the log shows none)")
	}
	if !take(tankElixirFields...) {
		res.Fallbacks = append(res.Fallbacks, "elixirs: preset's (the log shows none)")
	}
	if !take("food") {
		res.Fallbacks = append(res.Fallbacks, "food: preset's (the log shows no Well Fed)")
	}
}

func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '/' || r == ' ' || r == '\\' || r == ':' {
			return '-'
		}
		return r
	}, s)
}

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wowsims/classic/sim/core/proto"
)

// bis_phase0.sh stops when the run's race is of another faction than FROM or the list it would write over. The go on
// PATH is a stand-in that answers -race-faction and fails on the next call, so a run the guard lets through stops there.
func TestPhase0FactionGuard(t *testing.T) {
	for _, tool := range []string{"sh", "jq", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool)
		}
	}
	dir := t.TempDir()
	answers := ""
	for name, v := range proto.Race_value {
		answers += fmt.Sprintf("*' -race-faction %s') echo %s; exit 0;;\n", name, factionName(proto.Race(v)))
	}
	stub := "#!/bin/sh\ncase \"$*\" in\n" + answers + "esac\necho PAST THE GUARD >&2\nexit 9\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	list := func(name, race, faction string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(fmt.Sprintf(`{"race": %q, "faction": %q, "slots": {}}`, race, faction)), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	alliance, horde := list("alliance.json", "NightElf", "Alliance"), list("horde.json", "Tauren", "Horde")
	// SPEC=enh's request is an Orc's
	for _, c := range []struct {
		name string
		env  []string
		stop bool
	}{
		{"its own faction", []string{"FROM=" + horde, "OUT=" + horde}, false},
		{"RACE forgotten", []string{"FROM=" + alliance, "OUT=" + alliance}, true},
		{"RACE forgotten, another OUT", []string{"FROM=" + alliance, "OUT=" + dir + "/new.json"}, true},
		{"RACE set right", []string{"RACE=RaceDwarf", "FROM=" + alliance, "OUT=" + alliance}, false},
		{"a new faction copy", []string{"RACE=RaceDwarf", "FROM=" + horde, "OUT=" + dir + "/new.json"}, false},
		{"a faction copy again", []string{"RACE=RaceDwarf", "FROM=" + horde, "OUT=" + alliance}, false},
		{"RACE set over the other faction's list", []string{"RACE=RaceDwarf", "FROM=" + alliance, "OUT=" + horde}, true},
		{"told to", []string{"MIX_FACTIONS=1", "FROM=" + alliance, "OUT=" + alliance}, false},
	} {
		cmd := exec.Command("sh", "tools/rotopt/bis_phase0.sh")
		cmd.Dir = "../.."
		cmd.Env = append(os.Environ(), append([]string{"SPEC=enh", "RANK_ONLY=1", "PATH=" + dir + ":" + os.Getenv("PATH")}, c.env...)...)
		out, err := cmd.CombinedOutput()
		stopped, past := strings.Contains(string(out), "but this run's race is"), strings.Contains(string(out), "PAST THE GUARD")
		if err == nil || stopped != c.stop || past == c.stop {
			t.Errorf("%s: stopped %v, want %v\n%s", c.name, stopped, c.stop, out)
		}
	}
}

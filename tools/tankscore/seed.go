package tankscore

import "hash/fnv"

// SeedStride is how far apart Seed puts two consecutive user seeds' first iterations.
const SeedStride = 1_000_000_000

// Seed is the sim's RandomSeed for a tank tool's user seed (-seed of tankbench, abtest and
// rotopt's tank runs, default 1). The sim runs iteration i on RandomSeed + i (sim/core/sim.go), so
// seeds 1 and 2 would share all but one of their iterations (finding tank_rotations-20261104-13).
// Seed spaces the user seeds SeedStride apart, so two seeds' windows [Seed(s), Seed(s)+N) are
// disjoint for any N under a billion, while the default seed 1 maps to itself. A run stays
// reproducible, and the sim's replay and concurrent splits work on the window unchanged. Only the
// tank tools call it: the DPS sims keep the user's seed as is. A tank run on a boss takes BossSeed.
func Seed(userSeed int64) int64 {
	return 1 + (userSeed-1)*SeedStride
}

// BossSlots is how many seed windows a user seed's SeedStride is cut into, one a boss (BossSeed);
// BossStride is each window's width, the most iterations a boss's run can have before it reaches
// the next slot's.
const (
	BossSlots  = 1000
	BossStride = SeedStride / BossSlots
)

// BossSeed is the RandomSeed of a tank run on this boss: Seed(userSeed) moved to the boss's own
// window of BossStride iterations, picked by its encounter file's name (FNV-1a, mod BossSlots). Every boss then runs
// its own rolls, so the bosses' scores are independent and the error of their mean is the per-boss
// errors combined as independent ones. When every boss ran Seed(userSeed), iteration i of each saw
// the same rolls and the four Hyjal bosses' scores correlated (fight-level SafeDPS correlation 0.49):
// their mean spread 1.2 times its independent error, and their paired gaps 1.15 times, over 12 seeds
// (the tank score audit, 2026-12-14), which the tools made up for with fudge factors. A boss keeps
// its seed in every tool and in every set of bosses (tankbench alone, the report's four, rotopt's
// and abtest's), and every preset run on it gets the same one, so presets stay paired.
// TestBossSlotsDistinct checks the encounter files' bosses each have a slot of their own. No name
// (a run on the request's own fight) keeps Seed(userSeed).
func BossSeed(userSeed int64, boss string) int64 {
	if boss == "" {
		return Seed(userSeed)
	}
	return Seed(userSeed) + BossSlot(boss)*BossStride
}

// BossSlot is the boss's seed window within a user seed's (BossSeed).
func BossSlot(name string) int64 {
	h := fnv.New32a()
	h.Write([]byte(name))
	return int64(h.Sum32() % BossSlots)
}

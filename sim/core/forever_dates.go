package core

import "os"

// Forever's changes that Blizzard announced for a later day. Each one is on from its day, and the
// sim plays every change we know of unless FOREVER_DATE (report_switches.go) names an earlier day.
// So a sim run today already has tomorrow's announced changes, which is what the user plays on
// once they go live, and FOREVER_DATE=2026-12-14 gives the game as it was before them.
//
// A change keeps its switch until nobody needs the old numbers. Then the switch goes and the new
// value stays.

// ForeverDec15Tuning is the class tuning announced 2026-12-12 for the maintenance of 2026-12-15
// ("WoW Forever Class Tuning Incoming - December 15", us.forums.blizzard.com t/2447984). Its first
// post lists the Priest, Shaman and Paladin lines, its second post the Warrior lines. Every line
// below is behind this switch:
//
// Priest (sim/priest):
//   - Penance's base healing doubles (penance.go).
//   - Soul Warding takes 60% off Power Word: Shield's mana cost, was 15% (healing_talents.go).
//   - Power Infusion always applies to the Priest too, and Power Word: Shield benefits from it
//     (PowerInfusionAura in buffs.go). Our Priest casts it only on itself, so only the shield part
//     changes anything here.
//
// Shaman (sim/shaman; live as hotfix push 115007):
//   - Riptide's cooldown 8 sec, was 12; its tick coefficient doubles; it ticks once on application;
//     Chain Heal heals its target 50% more, was 25% (healing.go).
//   - Purification takes 0.1 to 0.5 sec off Healing Wave and Chain Heal (talents.go).
//   - Tidal Focus takes 2-10% off heal mana costs, was 1-5% (talents.go).
//   - Mana Tide Totem restores 25% more a tick (water_totems.go, and the party buff's 363, was 290,
//     in ManaTideTotemAura in buffs.go).
//
// Paladin (sim/paladin):
//   - Holy Shock's base healing doubles (holy_shock.go).
//   - Oath of Light costs no mana and adds more to Holy Shock and Flash of Light (holy_talents.go).
//   - Infusion of Light has no charges: Holy Light is faster for its whole 15 sec (holy_talents.go).
//   - Illumination refunds 70% of the base cost, was 50% (holy_talents.go).
//   - Light's Vigil costs 20% less mana (lights_vigil.go).
//
// Warrior (sim/warrior; live as hotfix push 114967):
//   - Spearing Strike costs no Rage and generates 15 (spearing_strike.go). Its 15 sec cooldown,
//     was 20, is from the hotfix, not the post.
//   - Mortal Strike deals 150% weapon damage plus its bonus (mortal_strike.go).
//   - Enrage also triggers after a critical strike taken, at 5-25% for 12 sec (talents.go).
//   - Iron Will becomes 3 ranks (talent tree data only; stuns and fears aren't simulated).
const ForeverDec15Tuning = "2026-12-15"

// ForeverDec2MobCrit is the day Forever's mobs began critting players at Classic's rate, 5% plus
// 0.2% a level above us, less 0.04% a Defense point past 300 (newWeaponAttackTable). It wasn't
// announced: the user's own logs show it (60,710 mob swings on their characters, 2026-12-21's
// check). Before about 12:30 on 2026-12-02, world and dungeon mobs alike almost never crit (144
// crits where Classic's rate expects about 1,700, Forever's old rule of only 0.2% a level above us
// fitting); from then on world mobs, dungeon mobs and elites crit at about Classic's rate (world
// mobs 5 or more levels under us 4.66%, 202 in 4,338; dungeon elites 4.3 to 4.9%). Warcraft Logs'
// raid bosses, adds, trash and dungeon mobs, all December, crit at it too (docs/tank_sim.md,
// Forever's boss crit). Before it, every Forever mob takes the old rule.
const ForeverDec2MobCrit = "2026-12-02"

// ForeverChangeLive is whether a Forever change announced for day (YYYY-MM-DD) is in the game the
// sim plays.
func ForeverChangeLive(day string) bool {
	d := reportSwitches.foreverDate
	return d == "" || d >= day
}

// ForeverDateForTest reloads the report switches with FOREVER_DATE set to day (empty for every
// change). Tests only.
func ForeverDateForTest(day string) {
	if day == "" {
		os.Unsetenv("FOREVER_DATE")
	} else {
		os.Setenv("FOREVER_DATE", day)
	}
	ReloadReportSwitches()
}

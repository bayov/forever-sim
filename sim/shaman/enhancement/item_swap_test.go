package enhancement

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/classic/sim/core"
	"github.com/wowsims/classic/sim/core/proto"
)

const (
	brainHacker         = 1263
	manualCrowdPummeler = 9449
	crusaderEffect      = 1900
	foreverImpactEffect = 13695 // Forever's 2H Impact, +6 damage
)

// newSwapShaman is a level 60 Orc shaman with Brain Hacker (Crusader, Windfury Weapon and the
// consumables' main hand imbue) and the item swap's weapons.
func newSwapShaman(t *testing.T, imbue proto.WeaponImbue, swap *proto.ItemSwap) (*core.Simulation, *EnhancementShaman) {
	t.Helper()
	player := newOrcShaman(60, "", &proto.EnhancementShaman_Options{ShamanImbue: proto.WeaponImbue_WindfuryWeapon})
	for range proto.ItemSlot_ItemSlotMainHand {
		player.Equipment.Items = append(player.Equipment.Items, &proto.ItemSpec{})
	}
	player.Equipment.Items = append(player.Equipment.Items, &proto.ItemSpec{Id: brainHacker, Enchant: crusaderEffect})
	player.Consumes = &proto.Consumes{MainHandImbue: imbue}
	player.EnableItemSwap = true
	player.ItemSwap = swap
	sim, enh := newShamanSim(player, &proto.Debuffs{}, 300)
	if !enh.ItemSwap.IsEnabled() {
		t.Fatalf("item swap is not enabled")
	}
	return sim, enh
}

var mainHandSlot = []proto.ItemSlot{proto.ItemSlot_ItemSlotMainHand}

func pummelerSwap(enchant int32) *proto.ItemSwap {
	return &proto.ItemSwap{MhItem: &proto.ItemSpec{Id: manualCrowdPummeler, Enchant: enchant}}
}

// TestOrcShamanSwapWeaponsKeepTheirImbues checks that each weapon keeps its own oil and its own
// shaman imbue through an item swap. Both are on before the pull, and an oil's timer keeps
// running in the bags (the user, 2026-12-01).
func TestOrcShamanSwapWeaponsKeepTheirImbues(t *testing.T) {
	sim, enh := newSwapShaman(t, proto.WeaponImbue_ShadowOil, pummelerSwap(crusaderEffect))
	windfury := enh.MainHand().TempEnchant
	if windfury == 0 {
		t.Fatalf("Brain Hacker has no Windfury Weapon")
	}
	check := func(when string, item *core.Item, id int32) {
		t.Helper()
		if item.ID != id || item.Imbue != proto.WeaponImbue_ShadowOil || item.TempEnchant != windfury {
			t.Errorf("%s: item %d has imbue %s and temporary enchant %d, want item %d with Shadow Oil and %d",
				when, item.ID, item.Imbue, item.TempEnchant, id, windfury)
		}
	}
	check("worn at the start", enh.MainHand(), brainHacker)
	check("in the bags at the start", enh.ItemSwap.GetItem(proto.ItemSlot_ItemSlotMainHand), manualCrowdPummeler)
	enh.ItemSwap.SwapItems(sim, mainHandSlot)
	check("worn after the swap", enh.MainHand(), manualCrowdPummeler)
	check("in the bags after the swap", enh.ItemSwap.GetItem(proto.ItemSlot_ItemSlotMainHand), brainHacker)
}

// TestOrcShamanSwapWeaponDamage checks that an enchant's and a stone's flat damage stay with
// their weapon. Brain Hacker is an axe, so Dense Sharpening Stone (+8) goes on it but not on the
// Pummeler, a mace. The Pummeler's Impact (+6) goes only on the Pummeler.
func TestOrcShamanSwapWeaponDamage(t *testing.T) {
	sim, enh := newSwapShaman(t, proto.WeaponImbue_DenseSharpeningStone, pummelerSwap(foreverImpactEffect))
	if enh.MainHand().WeaponType != proto.WeaponType_WeaponTypeAxe {
		t.Fatalf("Brain Hacker is a %s, the test wants an axe", enh.MainHand().WeaponType)
	}
	bonus := func(when string, want float64) {
		t.Helper()
		got := enh.AutoAttacks.MH().BaseDamageMin - enh.WeaponFromMainHand().BaseDamageMin
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: %d's swing weapon has %.1f bonus damage, want %.1f", when, enh.MainHand().ID, got, want)
		}
	}
	bonus("at the start", 8)
	enh.ItemSwap.SwapItems(sim, mainHandSlot)
	bonus("after the swap", 6)
	enh.ItemSwap.SwapItems(sim, mainHandSlot)
	bonus("after swapping back", 8)
}

// TestOrcShamanSwapProcRates checks that procs per minute follow the weapon we wear: a PPM
// chance goes by its speed, and a weapon's own proc goes only on its hits.
func TestOrcShamanSwapProcRates(t *testing.T) {
	sim, enh := newSwapShaman(t, proto.WeaponImbue_ShadowOil, pummelerSwap(crusaderEffect))
	crusader := enh.AutoAttacks.NewPPMManager(1, core.ProcMaskMelee)
	brainHackerProc := enh.NewItemPPMManager(brainHacker, 1)
	check := func(when string, speed, brainHackerChance float64) {
		t.Helper()
		if got := crusader.Chance(core.ProcMaskMeleeMHAuto); math.Abs(got-speed/60) > 1e-9 {
			t.Errorf("%s: 1 PPM chance %.4f, want %.4f", when, got, speed/60)
		}
		if got := brainHackerProc.Chance(core.ProcMaskMeleeMHAuto); math.Abs(got-brainHackerChance) > 1e-9 {
			t.Errorf("%s: Brain Hacker's 1 PPM chance %.4f, want %.4f", when, got, brainHackerChance)
		}
	}
	brainHackerSpeed := enh.MainHand().SwingSpeed
	pummelerSpeed := enh.ItemSwap.GetItem(proto.ItemSlot_ItemSlotMainHand).SwingSpeed
	if brainHackerSpeed == pummelerSpeed {
		t.Fatalf("both weapons have speed %.2f", pummelerSpeed)
	}
	check("at the start", brainHackerSpeed, brainHackerSpeed/60)
	enh.ItemSwap.SwapItems(sim, mainHandSlot)
	check("with the Pummeler", pummelerSpeed, 0)
	enh.ItemSwap.SwapItems(sim, mainHandSlot)
	check("after swapping back", brainHackerSpeed, brainHackerSpeed/60)
}

// TestOrcShamanPummelerOpener checks the Manual Crowd Pummeler opener: we put it on before the
// pull and use it at the pull, then swap back to Brain Hacker in combat.
//
// Its use works only while we wear it, and its haste ends when we take it off (the user,
// 2026-12-01). A swap in combat waits for a free global cooldown and then takes a full one.
// Putting the Pummeler on in combat starts a 30s cooldown on its use, unless a longer one runs.
func TestOrcShamanPummelerOpener(t *testing.T) {
	sim, enh := newSwapShaman(t, proto.WeaponImbue_ShadowOil, pummelerSwap(crusaderEffect))
	use := enh.GetSpell(core.ActionID{SpellID: 13494})
	if use == nil {
		t.Fatalf("the Pummeler's use isn't registered while it's in the bags")
	}
	if use.CanCast(sim, enh.CurrentTarget) {
		t.Errorf("the Pummeler's use is ready while we wear Brain Hacker")
	}
	speed := enh.PseudoStats.MeleeSpeedMultiplier

	enh.ItemSwap.SwapItems(sim, mainHandSlot)
	if !use.CanCast(sim, enh.CurrentTarget) {
		t.Fatalf("the Pummeler's use isn't ready at the pull")
	}
	at(sim, 0, func(sim *core.Simulation) {
		castNow(t, sim, enh, use)
		if got := enh.PseudoStats.MeleeSpeedMultiplier / speed; math.Abs(got-1.5) > 1e-9 {
			t.Errorf("attack speed x%.3f with the haste, want x1.5", got)
		}
	})
	at(sim, 10, func(sim *core.Simulation) {
		enh.SetGCDTimer(sim, sim.CurrentTime)
		// The APL's swap back to the main set.
		enh.ItemSwap.SwapBack(sim)
		if got := enh.PseudoStats.MeleeSpeedMultiplier / speed; math.Abs(got-1) > 1e-9 {
			t.Errorf("attack speed x%.3f after taking the Pummeler off, want x1", got)
		}
		if got, want := enh.GCD.ReadyAt(), sim.CurrentTime+1500*time.Millisecond; got != want {
			t.Errorf("GCD ready at %s after the swap, want %s", got, want)
		}
	})
	at(sim, 12, func(sim *core.Simulation) {
		enh.ItemSwap.SwapItems(sim, mainHandSlot)
		if got := use.CD.ReadyAt(); got != 3*time.Minute {
			t.Errorf("the use is ready at %s after putting the Pummeler back on, want its own 3 min", got)
		}
	})
	runSim(sim)

	sim, enh = newSwapShaman(t, proto.WeaponImbue_ShadowOil, pummelerSwap(crusaderEffect))
	use = enh.GetSpell(core.ActionID{SpellID: 13494})
	at(sim, 10, func(sim *core.Simulation) {
		enh.ItemSwap.SwapItems(sim, mainHandSlot)
		if got := use.CD.ReadyAt(); got != 40*time.Second {
			t.Errorf("the use is ready at %s after putting the Pummeler on at 10s, want 40s", got)
		}
	})
	runSim(sim)
}

// TestOrcShamanPummelerCooldownAtPull checks ItemSwap.use_cooldown_at_pull_ms: a Pummeler put on
// 8s before the pull still waits 22s at the pull.
func TestOrcShamanPummelerCooldownAtPull(t *testing.T) {
	swap := pummelerSwap(crusaderEffect)
	swap.UseCooldownAtPullMs = 22000
	sim, enh := newSwapShaman(t, proto.WeaponImbue_ShadowOil, swap)
	use := enh.GetSpell(core.ActionID{SpellID: 13494})
	enh.ItemSwap.SwapItems(sim, mainHandSlot)
	if got := use.CD.ReadyAt(); got != 22*time.Second {
		t.Errorf("the use is ready at %s, want 22s", got)
	}
}

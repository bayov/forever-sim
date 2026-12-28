package core

import (
	"time"
)

// DotExtender moves running dots' ends for the items that extend a dot on a hit (Idol of the Wild
// Court, Idol of Primal Attraction, Totem of Elders), as Forever's logs read them (wowsims/forever's
// EV-0306 and EV-0331, and our check of Totem of Elders, user ruling 2026-12-28): the end moves by
// the extension, to at most a given time left, which can bring it earlier; the ticks keep their
// rhythm, and a dot that then ends between two ticks deals one whole tick at its end.
type DotExtender struct {
	// The end an extension gave each dot, when it falls between two ticks.
	shortEnds map[*Dot]time.Duration
}

func NewDotExtender() *DotExtender {
	return &DotExtender{shortEnds: map[*Dot]time.Duration{}}
}

// Watch gives the dot its whole tick at an end between two ticks. Call it in an aura's OnInit.
func (de *DotExtender) Watch(dot *Dot) {
	if dot == nil {
		return
	}
	dot.ApplyOnExpire(func(_ *Aura, sim *Simulation) {
		end, ok := de.shortEnds[dot]
		delete(de.shortEnds, dot)
		// A recast before the end takes the dot off early and deals no tick.
		if ok && sim.CurrentTime >= end && dot.NextTickAt() > end {
			dot.TickCount++
			dot.TickOnce(sim)
		}
	})
}

// Extend moves a running dot's end by extension, to at most longest left after it, even when
// that is earlier than its end before.
func (de *DotExtender) Extend(sim *Simulation, dot *Dot, extension time.Duration, longest time.Duration) {
	if dot == nil || !dot.IsActive() {
		return
	}
	end := sim.CurrentTime + min(dot.RemainingDuration(sim)+extension, longest)
	dot.UpdateExpires(sim, end)
	if (end-dot.NextTickAt())%dot.TickPeriod() != 0 {
		de.shortEnds[dot] = end
		// Auras run out at the next event, so one at the end puts the tick there.
		sim.AddPendingAction(&PendingAction{NextActionAt: end, OnAction: func(*Simulation) {}})
	} else {
		delete(de.shortEnds, dot)
	}
}

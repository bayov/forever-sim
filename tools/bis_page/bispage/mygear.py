"""The user's own gear on the BiS tab, the way BayovCore's BiS window shows it (wow repo:
Modules/UpgradesBiSUI.lua badgesOf, wearingLines, cellNotes and layoutStatus, Upgrades.lua M.compare,
M.sideScore and M.hitFix, UpgradesPlan.lua P.gain, P.percent, P.delta and P.total).

Each row's gain is over what we wear, by the stat weights: the item's score less the score of the worn
item it replaces, over what 1% of our DPS is worth in points. A ring or trinket replaces the weaker one we
wear (by the flat score, as M.compare picks it), and a weapon replaces both hands.

The gains follow the hit toggle, not our hit now (user, 2026-12-28). The page is for building gear sets,
so we want to know what an item is worth when the set is under the hit cap and when it is over it. In
"Hit < 8%" all hit (the item's and the worn item's) counts at the weight under the cap, and in "Hit 8%+"
at the weight over it. That is M.sideScore's rule, the one BayovCore's item tooltip uses too.

The page adds the sim's view of the same swap: the bulk step's sim of our gear with that one item in
(Plan's numbers), for the rows it sims. That sim ran at our real hit (hit_now, about 8% for the Dec 11
gear), so we move its gain to each view the way the BiS view moves the list's losses (score.view_loss):
the hit the swap adds or takes away is re-priced as if it all landed under the cap, or all over it.

A spec without the hit toggle has one view, and then both gains are at our hit now, as before.

The gear is the spec's player export (or --gear-from-game), and bags and bank are plan.owned, with
plan.owned_where saying which of the two each is in.

The math is in plain functions (hit_fix, gain_pct, side_gain, sim_view, percent_text, delta_text,
total_gain) so tests can call them with small numbers.
"""
import re

from bispage import bislist, score, swapsim

MIN_GAIN = 0.01  # percent: P.MIN_GAIN is 0.0001 of the whole
HAVE_WORDS = {'worn': 'Worn', 'bags': 'In your bags', 'bank': 'In your bank', 'owned': 'In your bags or bank'}
BADGES = {'worn': 'Worn', 'bags': 'Bags', 'bank': 'Bank', 'owned': 'Owned'}


# ---------------------------------------------------------------- pure helpers
def hit_fix(d, H, cap, below, above, flat):
    """M.hitFix: what a change of d in our hit adds to a flat score (hit at the flat weight), in points,
    at our hit H. The part of d that lands under the cap counts at below, the rest at above."""
    if not d:
        return 0.0
    under = min(H + d, cap) - min(H, cap)
    return (above - flat) * d + (below - above) * under


def gain_pct(new, old, d, H, run, per):
    """The gain in percent of our DPS (M.compare): new and old are flat scores, d the hit the swap adds."""
    return (new + hit_fix(d, H, run['cap'], run['below'], run['above'], run['flat']) - old) / per


def side_gain(new_base, new_hit, old_base, old_hit, w, per):
    """The gain in percent of our DPS in one hit view (M.sideScore): every 1% hit, the item's and the worn
    item's, counts at that view's weight w. *_base are the scores without hit."""
    return ((new_base + new_hit * w) - (old_base + old_hit * w)) / per


def sim_view(gain, d, H, cap, k, view):
    """A swap sim's DPS gain moved to one hit view. The sim ran at our hit H, and the swap changes our hit
    by d. As in score.view_loss (the BiS view's losses), hit the swap adds over the cap is worth k DPS a
    percent more under the cap, and hit it takes away under the cap is worth k less over it."""
    return -score.view_loss(-gain, d, H, cap, k, view)


def percent_text(p):
    """P.percent: "+0.8%", or "<0.1%" for a gain under 0.05%."""
    if 0 < p < 0.05:
        return '<0.1%'
    return f'+{p:.1f}%'


def delta_text(p):
    """P.delta: the gain, "Same", or the loss ("−0.4%"). The page's minus sign is U+2212."""
    if p is None:
        return ''
    if p >= MIN_GAIN:
        return percent_text(p)
    if p > -0.05:
        return 'Same'
    return f'−{-p:.1f}%'


def total_gain(pieces, worn_scores, per):
    """P.total: the best upgrade of each slot added up, and for a ring or trinket slot the second best
    too, but only what its score adds over the stronger item we wear there.

    pieces: [{'slot', 'gain' (percent), 'score'}], items we don't have yet, in one hit view.
    worn_scores: {slot: [scores of the worn items]}, in the same view."""
    by = {}
    for p in pieces:
        if p['gain'] > 0:
            by.setdefault(p['slot'], []).append(p)
    total = 0.0
    for slot, ps in by.items():
        ps.sort(key=lambda p: -p['gain'])
        total += ps[0]['gain']
        ws = worn_scores.get(slot) or []
        if len(ps) > 1 and len(ws) > 1:
            total += max(0.0, min(ps[1]['gain'], (ps[1]['score'] - max(ws)) / per))
    return total


# ---------------------------------------------------------------- the user's gear for one spec
class MyGear:
    """Worn and owned items, and each list entry's gain over what we wear in each hit view (by score and by
    sim).

    SC is the tab's score.Scorer. bulk is the bulk step's result (or None)."""

    def __init__(self, ctx, SC, bulk=None):
        self.ctx, self.SC = ctx, SC
        self.player = swapsim.player(ctx)
        self.date = self.player.get('date') or ''
        self.source = self.player.get('export') or ''
        self.worn = swapsim.padded(swapsim.worn(ctx))
        plan = ctx.spec.get('plan') or {}
        where = {int(i): w for w, ids in (plan.get('owned_where') or {}).items() for i in ids}
        self.owned_date = plan.get('owned_date') or ''
        self.have = {int(i): where.get(int(i), 'owned') for i in plan.get('owned') or []}
        for x in self.worn:
            if x.get('id'):
                self.have[x['id']] = 'worn'
        self.run = {'cap': SC.cap, 'below': SC.below, 'above': SC.above, 'flat': SC.w.get('Hit', SC.below)}
        self.per = SC.pts_per_pct
        self.views = SC.views_list
        self.H = self.hit_now()
        self.cur = None
        # The best swap sim of each (slot, item): (DPS gain, the equipment index it went in). A ring or
        # trinket is simmed in each of its two slots, and we keep the better one, as Plan does.
        self.sim = {}
        if bulk:
            self.cur = bulk['current'][0]
            for r in bulk['rows']:
                if r.get('dps') is None:
                    continue
                k = (r['slot'], r['id'])
                g = r['dps'] - self.cur
                if k not in self.sim or g > self.sim[k][0]:
                    self.sim[k] = (g, r['idx'])

    def weight(self, view):
        """What 1% hit is worth in points in a hit view."""
        return self.run['above'] if view == 'over' else self.run['below']

    # ---- scores
    def parts(self, iid, suffix, slot):
        """(points without hit, hit) of an item in a list slot, or None for one not in db.json."""
        s = self.SC.score({'id': iid, 'suffix': suffix}, slot)
        if s is None:
            return None
        return s['under'] - s['hit'] * self.SC.below, s['hit']

    def worn_parts(self, i, slot=None):
        """parts() of the item worn at equipment index i ((0, 0) for an empty slot or one not in db.json)."""
        w = self.worn[i]
        if not w.get('id'):
            return 0.0, 0.0
        slot = slot or bislist.list_slot(bislist.EQUIP_SLOTS[i])
        return self.parts(w['id'], w.get('randomSuffix'), slot) or (0.0, 0.0)

    def hit_now(self):
        """Our melee hit in the export's gear: the BiS set's sheet hit, less its items' hit, plus ours.
        Talents and buffs are the same in both, and no enchant on either gives hit."""
        hit = self.SC.H
        for c in bislist.doll_cells(self.ctx.list):
            if c.get('id'):
                hit -= (self.parts(c['id'], c.get('suffix'), c['slot']) or (0, 0))[1]
        for i, x in enumerate(self.worn):
            if x.get('id'):
                hit += self.worn_parts(i)[1]
        return hit

    # ---- worn items
    def source_text(self):
        """Where the gear came from, for the status tooltip: "BayovCore history, 2026-12-11 19:12 (logout)"."""
        m = re.search(r'\(history, (\w+)\)', self.source)
        if m:
            return f'BayovCore history, {self.date[:16]} ({m.group(1)})'
        return f'/bayov export, {self.date[:16]}' if self.date else self.source

    def worn_in(self, slot):
        """[(equipment index, item id or None)] of a list slot: two for rings and trinkets."""
        return [(i, self.worn[i].get('id')) for i in swapsim.INDEXES.get(slot, [])]

    def worn_ids(self, slot):
        return [iid for _, iid in self.worn_in(slot) if iid]

    def worn_name(self, iid):
        return self.ctx.item(iid)['name'] if iid else 'an empty slot'

    def baseline(self, slot, x):
        """(points without hit, hit, the item id it replaces) of what a list entry replaces, or None when
        we wear it. Rings and trinkets: the weaker one we wear by the flat score, as M.compare picks it
        (an empty slot scores 0). Main hand: both hands."""
        if x['id'] in {w.get('id') for w in self.worn}:
            return None
        if slot == 'mainhand':
            base, hit, ids = 0.0, 0.0, []
            for i in (swapsim.INDEXES['mainhand'] + swapsim.INDEXES.get('offhand', [])):
                if self.worn[i].get('id'):
                    p = self.worn_parts(i, 'mainhand' if i == swapsim.INDEXES['mainhand'][0] else 'offhand')
                    base, hit = base + p[0], hit + p[1]
                    ids.append(self.worn[i]['id'])
            return base, hit, ids[0] if ids else None
        best = None
        for i, iid in self.worn_in(slot):
            p = self.worn_parts(i, slot)
            flat = p[0] + p[1] * self.run['flat']
            if best is None or flat < best[0]:
                best = (flat, p[0], p[1], iid)
        return best[1:] if best else None

    def entry(self, slot, x):
        """{'have', 'vs' (id it replaces), 'gain', 'score', 'sim'} of a list entry. gain (percent by
        score), score (the item's score) and sim (DPS in our gear) are {view: value}, or None when we
        can't tell (no score, or past the bulk step's ranks)."""
        out = {'have': self.have.get(x['id']), 'gain': None, 'score': None, 'sim': None, 'vs': None}
        base = self.baseline(slot, x)
        if base is None:
            out['have'] = 'worn'
            return out
        p = self.parts(x['id'], x.get('suffix'), slot)
        old, old_hit, vs = base
        out['vs'] = vs
        if p is not None:
            out['gain'], out['score'] = {}, {}
            for v in self.views:
                if self.SC.hit_views:
                    w = self.weight(v)
                    out['gain'][v] = side_gain(p[0], p[1], old, old_hit, w, self.per)
                    out['score'][v] = p[0] + p[1] * w
                else:
                    # No hit toggle: hit counts at our hit now against the cap, as M.compare does.
                    f, d = self.run['flat'], p[1] - old_hit
                    out['gain'][v] = gain_pct(p[0] + p[1] * f, old + old_hit * f, d, self.H, self.run, self.per)
                    out['score'][v] = p[0] + p[1] * f + hit_fix(d, self.H, self.run['cap'], self.run['below'],
                                                               self.run['above'], f)
        s = self.sim.get((slot, x['id']))
        if s is not None:
            g, i = s
            if self.SC.hit_views and p is not None:
                d = p[1] - self.worn_parts(i, slot)[1]
                out['sim'] = {v: sim_view(g, d, self.H, self.SC.cap, self.SC.k, v) for v in self.views}
            else:
                out['sim'] = {v: g for v in self.views}
        return out

    def worn_scores(self, slot, view):
        """The scores of the items we wear in a slot, in a hit view."""
        out = []
        for i, iid in self.worn_in(slot):
            if iid:
                p = self.worn_parts(i, slot)
                out.append(p[0] + p[1] * (self.weight(view) if self.SC.hit_views else self.run['flat']))
        return out

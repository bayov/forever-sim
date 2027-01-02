"""The user's own gear on the BiS tab, the way BayovCore's BiS window shows it (wow repo:
Modules/UpgradesBiSUI.lua badgesOf, wearingLines, cellNotes and layoutStatus, Upgrades.lua M.compare,
M.sideScore and M.hitFix, UpgradesPlan.lua P.gain, P.percent, P.delta and P.total).

Each row's gain is over what we wear, by the stat weights: the item's score less the score of the worn
item it replaces, over what 1% of our DPS is worth in points. A ring or trinket replaces the weaker one we
wear (by the flat score, as M.compare picks it), and a weapon replaces both hands. For trinkets "what we wear"
means the two best ones we own (swapsim.base, user, 2027-01-01). BayovCore picks its two by
the stat weights (M.ourTrinkets), and we pick ours with the sim.

The gains follow the hit toggle, not our hit now (user, 2026-12-28). The page is for building gear sets,
so we want to know what an item is worth when the set is under the hit cap and when it is over it. In
"Hit <8%" all hit (the item's and the worn item's) counts at the weight under the cap, and in "Hit 8%+"
at the weight over it. That is M.sideScore's rule, the one BayovCore's item tooltip uses too.

When the weights run has an expertise cap, expertise has its own toggle ("Exp <4.6%" or "Exp 4.6%+"),
and it works the same way as hit (user, 2026-12-31).

The page adds the sim's view of the same swap: the bulk step's sim of our gear with that one item in
(Plan's numbers), for the rows it sims. That sim ran at our real hit and expertise (now(), about 8% hit
for the Dec 11 gear), so we move its gain to each view the way the BiS view moves the list's losses
(score.view_loss): the hit or expertise the swap adds or takes away is re-priced as if it all landed under
the cap, or all over it.

A spec without the hit toggle has one view, and then both gains are at our hit now, as before.

The gear is the spec's player export (or --gear-from-game), and bags and bank are plan.owned, with
plan.owned_where saying which of the two each is in.

The math is in plain functions (hit_fix, gain_dps, side_gain, sim_view, delta_text,
total_gain) so tests can call them with small numbers.
"""
import re

from bispage import bislist, score, swapsim

MIN_GAIN = 0.05  # DPS: the smallest gain that shows as one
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


def gain_dps(new, old, d, H, run, per):
    """The gain in DPS (M.compare): new and old are flat scores, d the hit the swap adds, per the score
    points of 1 DPS."""
    return (new + hit_fix(d, H, run['cap'], run['below'], run['above'], run['flat']) - old) / per


def side_gain(new_base, new_hit, old_base, old_hit, w, per):
    """The gain in DPS in one hit view (M.sideScore): every 1% hit, the item's and the worn
    item's, counts at that view's weight w. *_base are the scores without hit."""
    return ((new_base + new_hit * w) - (old_base + old_hit * w)) / per


def sim_view(gain, d, H, cap, k, view):
    """A swap sim's DPS gain moved to one hit view. The sim ran at our hit H, and the swap changes our hit
    by d. As in score.view_loss (the BiS view's losses), hit the swap adds over the cap is worth k DPS a
    percent more under the cap, and hit it takes away under the cap is worth k less over it."""
    return -score.view_loss(-gain, d, H, cap, k, view)


def delta_text(p, unit='DPS'):
    """A gain over what we wear: "+6.8 DPS", "Same" or "−4.4 DPS". The page's minus sign is U+2212. Never
    a percent (docs/user_rulings.md, 2026-12-31)."""
    if p is None:
        return ''
    if p >= MIN_GAIN:
        return f'+{p:.1f} {unit}'
    if p > -MIN_GAIN:
        return 'Same'
    return f'−{-p:.1f} {unit}'


def total_gain(pieces, worn_scores, per):
    """P.total: the best upgrade of each slot added up, and for a ring or trinket slot the second best
    too, but only what its score adds over the stronger item we wear there.

    pieces: [{'slot', 'gain' (DPS), 'score'}], items we don't have yet, in one hit view.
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
def noted_enchants(notes):
    """{item name: (game enchant ID, name)} of the worn enchants logcheck couldn't put on the item (the sim's
    database lacked them or had other stats): it counts their stats, and says so only in its notes
    (addClientEnchant in tools/logcheck/export.go)."""
    out = {}
    for n in notes or []:
        m = re.match(r'enchant (\d+) on (.+) \((.+?)\) (?:taken from|does more than)', n)
        if m:
            out[m.group(2)] = (int(m.group(1)), m.group(3))
    return out


class MyGear:
    """Worn and owned items, and each list entry's gain over what we wear in each hit view (by score and by
    sim).

    SC is the tab's score.Scorer. bulk is the bulk step's result (or None)."""

    def __init__(self, ctx, SC, bulk=None):
        self.ctx, self.SC = ctx, SC
        self.player = swapsim.player(ctx)
        self.date = self.player.get('date') or ''
        self.noted = noted_enchants(self.player.get('notes'))
        self.source = self.player.get('export') or ''
        self.worn = swapsim.base(ctx)  # the gear we compare with
        plan = ctx.spec.get('plan') or {}
        where = {int(i): w for w, ids in (plan.get('owned_where') or {}).items() for i in ids}
        self.owned_date = plan.get('owned_date') or ''
        self.have = {int(i): where.get(int(i), 'owned') for i in plan.get('owned') or []}
        for x in swapsim.worn(ctx):
            if x.get('id'):
                self.have[x['id']] = 'worn'
        self.run = {'cap': SC.cap, 'below': SC.below, 'above': SC.above, 'flat': SC.w.get('Hit', SC.below)}
        self.caps = SC.caps
        self.per = 1.0 / SC.per  # score points of 1 DPS
        self.views = SC.views_list
        self.cur_caps = {s: self.now(s) for s in self.caps}
        self.H = self.cur_caps['Hit']
        self.E = self.cur_caps.get('Expertise')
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

    def weight(self, view, stat='Hit'):
        """What 1% of a capped stat is worth in points in a view."""
        c = self.caps[stat]
        return c['above'] if score.side(view, stat) == 'over' else c['below']

    def cap_points(self, vals, view=None):
        """The points of an item's capped stats ({stat: value}): at the view's weights, or at the flat
        weights with no view."""
        return sum(v * (self.weight(view, s) if view else self.caps[s]['flat']) for s, v in vals.items())

    # ---- scores
    def parts(self, iid, suffix, slot):
        """(points without the capped stats, {stat: value}) of an item in a list slot, or None for one not
        in db.json."""
        s = self.SC.score({'id': iid, 'suffix': suffix}, slot)
        if s is None:
            return None
        vals = {'Hit': s['hit']}
        if 'Expertise' in self.caps:
            vals['Expertise'] = s['exp']
        return s['under'] - sum(v * self.caps[k]['below'] for k, v in vals.items()), vals

    def no_parts(self):
        return 0.0, {s: 0.0 for s in self.caps}

    def worn_parts(self, i, slot=None):
        """parts() of the item worn at equipment index i (zeros for an empty slot or one not in db.json)."""
        w = self.worn[i]
        if not w.get('id'):
            return self.no_parts()
        slot = slot or bislist.list_slot(bislist.EQUIP_SLOTS[i])
        return self.parts(w['id'], w.get('randomSuffix'), slot) or self.no_parts()

    def now(self, stat):
        """Our hit (or expertise) in the export's gear: the BiS set's value, less its items', plus ours.
        Talents and buffs are the same in both, and no enchant on either gives hit or expertise."""
        v = self.caps[stat]['set']
        for c in bislist.doll_cells(self.ctx.list):
            if c.get('id'):
                v -= (self.parts(c['id'], c.get('suffix'), c['slot']) or self.no_parts())[1][stat]
        for i, x in enumerate(self.worn):
            if x.get('id'):
                v += self.worn_parts(i)[1][stat]
        return v

    def hit_now(self):
        return self.now('Hit')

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
        """(points without the capped stats, {stat: value}, the item id it replaces) of what a list entry
        replaces, or None when it is in the gear we compare with. Rings and trinkets: the weaker one we wear by the flat score, as M.compare picks it
        (an empty slot scores 0). Main hand: both hands."""
        if x['id'] in {w.get('id') for w in self.worn}:
            return None
        if slot == 'mainhand':
            base, vals, ids = self.no_parts() + ([],)
            for i in (swapsim.INDEXES['mainhand'] + swapsim.INDEXES.get('offhand', [])):
                if self.worn[i].get('id'):
                    p = self.worn_parts(i, 'mainhand' if i == swapsim.INDEXES['mainhand'][0] else 'offhand')
                    base += p[0]
                    vals = {s: vals[s] + p[1][s] for s in vals}
                    ids.append(self.worn[i]['id'])
            return base, vals, ids[0] if ids else None
        best = None
        for i, iid in self.worn_in(slot):
            p = self.worn_parts(i, slot)
            flat = p[0] + self.cap_points(p[1])
            if best is None or flat < best[0]:
                best = (flat, p[0], p[1], iid)
        return best[1:] if best else None

    def entry(self, slot, x):
        """{'have', 'base' (it is in the gear we compare with, so it has no gain), 'vs' (id it replaces),
        'gain', 'score', 'sim'} of a list entry. gain (DPS by
        score), score (the item's score) and sim (DPS in our gear) are {view: value}, or None when we
        can't tell (no score, or past the bulk step's ranks)."""
        out = {'have': self.have.get(x['id']), 'base': False, 'gain': None, 'score': None, 'sim': None, 'vs': None}
        base = self.baseline(slot, x)
        if base is None:
            out['base'] = True
            return out
        p = self.parts(x['id'], x.get('suffix'), slot)
        old, old_vals, vs = base
        out['vs'] = vs
        if p is not None:
            out['gain'], out['score'] = {}, {}
            for v in self.views:
                if self.SC.hit_views:
                    out['score'][v] = p[0] + self.cap_points(p[1], v)
                    out['gain'][v] = (out['score'][v] - (old + self.cap_points(old_vals, v))) / self.per
                else:
                    # No hit toggle: each capped stat counts at our value now against its cap, as M.compare
                    # does with hit.
                    fix = sum(hit_fix(p[1][s] - old_vals[s], self.cur_caps[s], c['cap'], c['below'], c['above'],
                                      c['flat']) for s, c in self.caps.items())
                    out['score'][v] = p[0] + self.cap_points(p[1]) + fix
                    out['gain'][v] = (out['score'][v] - (old + self.cap_points(old_vals))) / self.per
        s = self.sim.get((slot, x['id']))
        if s is not None:
            g, i = s
            if self.SC.hit_views and p is not None:
                w = self.worn_parts(i, slot)[1]
                out['sim'] = {}
                for v in self.views:
                    gv = g
                    for st, c in self.caps.items():
                        gv = sim_view(gv, p[1][st] - w[st], self.cur_caps[st], c['cap'], c['k'], score.side(v, st))
                    out['sim'][v] = gv
            else:
                out['sim'] = {v: g for v in self.views}
        return out

    def worn_scores(self, slot, view):
        """The scores of the items we wear in a slot, in a view."""
        out = []
        for i, iid in self.worn_in(slot):
            if iid:
                p = self.worn_parts(i, slot)
                out.append(p[0] + self.cap_points(p[1], view if self.SC.hit_views else None))
        return out

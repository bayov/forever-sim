"""The user's own gear on the BiS tab, the way BayovCore's BiS window shows it (wow repo:
Modules/UpgradesBiSUI.lua badgesOf, wearingLines, cellNotes and layoutStatus, Upgrades.lua M.compare and
M.hitFix, UpgradesPlan.lua P.percent, P.delta and P.total).

In game each row's gain is over what we wear, by the stat weights: the item's score less the score of
the worn item it replaces, over what 1% of our DPS is worth in points. Hit counts at our hit now against
the cap, so the gain doesn't follow the hit toggle. A ring or trinket replaces the weaker one we wear, and
a weapon replaces both hands. The page adds the sim's view of the same swap: the bulk step's sim of our
gear with that one item in (Plan's numbers), for the rows it sims.

The gear is the spec's player export (or --gear-from-game), and bags and bank are plan.owned, with
plan.owned_where saying which of the two each is in.

The math is in plain functions (hit_fix, gain_pct, percent_text, delta_text, total_gain) so tests can
call them with small numbers.
"""
import re

from bispage import bislist, swapsim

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

    pieces: [{'slot', 'gain' (percent), 'score' (with our hit fixed)}], items we don't have yet.
    worn_scores: {slot: [flat scores of the worn items]}."""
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
    """Worn and owned items, and each list entry's gain over what we wear (by score and by sim).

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
        self.H = self.hit_now()
        self.cur = None
        self.sim = {}
        if bulk:
            self.cur = bulk['current'][0]
            for r in bulk['rows']:
                if r.get('dps') is None:
                    continue
                k = (r['slot'], r['id'])
                self.sim[k] = max(self.sim.get(k, -1e9), r['dps'] - self.cur)

    # ---- scores
    def parts(self, iid, suffix, slot):
        """(points without hit, hit) of an item in a list slot, or None for one not in db.json."""
        s = self.SC.score({'id': iid, 'suffix': suffix}, slot)
        if s is None:
            return None
        return s['under'] - s['hit'] * self.SC.below, s['hit']

    def flat(self, iid, suffix, slot):
        """BayovCore's flat score: hit at the Hit weight."""
        p = self.parts(iid, suffix, slot)
        return None if p is None else p[0] + p[1] * self.run['flat']

    def hit_now(self):
        """Our melee hit in the export's gear: the BiS set's sheet hit, less its items' hit, plus ours.
        Talents and buffs are the same in both, and no enchant on either gives hit."""
        hit = self.SC.H
        for c in bislist.doll_cells(self.ctx.list):
            if c.get('id'):
                hit -= (self.parts(c['id'], c.get('suffix'), c['slot']) or (0, 0))[1]
        for i, x in enumerate(self.worn):
            if x.get('id'):
                hit += (self.parts(x['id'], x.get('randomSuffix'), bislist.list_slot(bislist.EQUIP_SLOTS[i])) or (0, 0))[1]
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
        """(flat score, hit, the item id it replaces) of what a list entry replaces, or None when we
        wear it. Rings and trinkets: the weaker one we wear (an empty slot scores 0). Main hand: both
        hands."""
        if x['id'] in {w.get('id') for w in self.worn}:
            return None
        if slot == 'mainhand':
            sc, hit, ids = 0.0, 0.0, []
            for i in (swapsim.INDEXES['mainhand'] + swapsim.INDEXES.get('offhand', [])):
                w = self.worn[i]
                if w.get('id'):
                    p = self.parts(w['id'], w.get('randomSuffix'), 'mainhand' if i == swapsim.INDEXES['mainhand'][0] else 'offhand')
                    if p:
                        sc += p[0] + p[1] * self.run['flat']
                        hit += p[1]
                    ids.append(w['id'])
            return sc, hit, ids[0] if ids else None
        best = None
        for i, iid in self.worn_in(slot):
            w = self.worn[i]
            p = self.parts(iid, w.get('randomSuffix'), slot) if iid else (0.0, 0.0)
            p = p or (0.0, 0.0)
            sc = p[0] + p[1] * self.run['flat']
            if best is None or sc < best[0]:
                best = (sc, p[1], iid)
        return best

    def entry(self, slot, x):
        """{'have', 'gain' (percent by score or None), 'score' (with our hit fixed), 'sim' (DPS in our gear
        or None), 'vs' (id it replaces)} of a list entry."""
        out = {'have': self.have.get(x['id']), 'gain': None, 'score': None, 'sim': None, 'vs': None}
        base = self.baseline(slot, x)
        if base is None:
            out['have'] = 'worn'
            return out
        p = self.parts(x['id'], x.get('suffix'), slot)
        old, old_hit, vs = base
        out['vs'] = vs
        if p is not None:
            new = p[0] + p[1] * self.run['flat']
            d = p[1] - old_hit
            out['gain'] = gain_pct(new, old, d, self.H, self.run, self.per)
            out['score'] = new + hit_fix(d, self.H, self.run['cap'], self.run['below'], self.run['above'], self.run['flat'])
        out['sim'] = self.sim.get((slot, x['id']))
        return out

    def worn_scores(self, slot):
        out = []
        for i, iid in self.worn_in(slot):
            if iid:
                out.append(self.flat(iid, self.worn[i].get('randomSuffix'), slot) or 0.0)
        return out

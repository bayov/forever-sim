"""Stat weight scores and the two cap rankings for the BiS tab's slot lists, worked out the way BayovCore
does it (wow repo: Upgrades.lua M.score / M.effect / M.sideScore, UpgradesBiS.lua B.hitInfo / B.viewLoss /
viewOf).

The weights are a BayovCore stat weights run on the list (the spec's "weights_run", in the wow repo's
bayovui/generated/statweights.json). Scores are in the run's points (attack power for Enhancement). Hit
counts at hitBelow under the cap and at hitAbove over it. Damage only: Stamina and Armor get no points,
and set bonuses aren't in the score, as in game.

Expertise has a cap of its own when the run has expertiseBelow, expertiseAbove and expertiseCap
(statweights.py since 2026-12-30). Then it works like hit: one toggle shows both stats under their caps
("Under caps") or both over them ("Over caps"). A run without those fields counts expertise at its flat
weight, as before.

The math is in plain functions (item_stats, base_score, effect_points, view_loss, caps_loss, rank_views,
side_label) so tests can feed them small dicts. Scorer puts them together for one spec.
"""
import json
import os
import re

from bispage import bislist

# BayovCore's names for the sim's stats (bayovui/build/weights.py STATS). Spell damage that isn't a
# school reads as Spell Power in the game's tooltip.
STATS = {'Strength': 'Strength', 'Agility': 'Agility', 'Intellect': 'Intellect', 'Spirit': 'Spirit',
         'SpellPower': 'SpellPower', 'SpellDamage': 'SpellPower', 'FirePower': 'FirePower',
         'FrostPower': 'FrostPower', 'NaturePower': 'NaturePower', 'MP5': 'MP5',
         'SpellPenetration': 'SpellPen', 'MeleeHit': 'Hit', 'SpellHit': 'Hit', 'MeleeCrit': 'Crit',
         'SpellCrit': 'Crit', 'AttackPower': 'AttackPower', 'Expertise': 'Expertise',
         'MeleeHaste': 'AttackSpeed', 'SpellHaste': 'CastSpeed'}
# Forever has no ratings: Classic items with hit or crit rating count it as flat percent at these rates.
HIT_RATING, CRIT_RATING = 10.0, 14.0
VIEWS = ('under', 'over')
# The stats with a cap, by BayovCore's name: the run's field prefix and the short name labels use.
CAP_STATS = {'Hit': ('hit', 'Hit'), 'Expertise': ('expertise', 'Exp')}
# The cap toggle's note when expertise has a cap. The combat logs disagree with the sim's expertise rules,
# so the cap the run reports may be off.
EXP_NOTE = 'Logs read 0.8% per Exp point, cap may be 5.75%'


def stat_order(stats_go):
    """The sim's stat names in index order, read from sim/core/stats/stats.go."""
    m = re.search(r'Strength Stat = iota\n(.*?)\n\s*Len\n', stats_go, re.S)
    order = ['Strength']
    for line in m.group(1).splitlines():
        w = line.split('//')[0].strip()
        if re.fullmatch(r'[A-Z]\w*', w):
            order.append(w)
    return order


def item_stats(it, order, suffix=None):
    """An item's stats by BayovCore's names, from db.json's stat arrays (with its random suffix)."""
    out = {}
    for arr in [it.get('stats') or []] + ([suffix.get('stats') or []] if suffix else []):
        for i, v in enumerate(arr):
            key = STATS.get(order[i]) if i < len(order) else None
            if v and key:
                out[key] = out.get(key, 0) + v
    if it.get('hitRating'):
        out['Hit'] = out.get('Hit', 0) + it['hitRating'] / HIT_RATING
    if it.get('critRating'):
        out['Crit'] = out.get('Crit', 0) + it['critRating'] / CRIT_RATING
    return out


def weapon_dps(it):
    if it.get('weaponSpeed'):
        return (it.get('weaponDamageMin', 0) + it.get('weaponDamageMax', 0)) / 2 / it['weaponSpeed']
    return 0


def base_score(st, w, wdps=0, slot=None, skip=('Hit',)):
    """Points of everything but the capped stats (skip) and effects: stats times weights, plus weapon DPS
    in a hand slot."""
    # A plain loop, not sum(): Python 3.12's sum() of floats rounds differently from the old score.py and
    # from BayovCore's Lua, and scores like 119.925 then print as 119.92 instead of 119.93.
    s = 0.0
    for k, v in st.items():
        if k not in skip:
            s += v * w.get(k, 0)
    if wdps and slot in ('mainhand', 'offhand'):
        main = w.get('MainHandDps', 0)
        s += wdps * (main if slot == 'mainhand' else w.get('OffHandDps', main / 2))
    return s


def effect_points(e, fx_dps, pts_per_pct):
    """An item's proc or use in points: its share of the effects sim's DPS times what 1% is worth
    (M.effect). e is the item's entry in <list>.effects.json."""
    if not e:
        return None
    f = lambda dps: (dps or 0) / fx_dps * 100 * pts_per_pct
    r = {'points': f(e.get('dps')), 'conditional': {c['label']: f(c['dps']) for c in e.get('conditional') or []}}
    if e.get('cooldown') is not None:
        r['cooldown'] = f(e['cooldown'])
    return r


def view_loss(loss, d, set_hit, cap, k, view):
    """An entry's loss in one hit view (B.viewLoss). d is its hit less the hit of the pick it replaces.
    The list's loss is at the set's own hit (set_hit). Over the cap, hit the set gains under the cap is
    worth k DPS a percent more than the list counts it. Under the cap, hit past the cap is worth k
    less."""
    gain = min(set_hit + d, cap) - min(set_hit, cap)
    if view == 'over':
        return loss + k * gain
    return loss - k * (d - gain)


def caps_loss(loss, ds, caps, view):
    """An entry's loss in one view with every capped stat moved the way view_loss moves hit. ds is
    {stat: the entry's value less the replaced pick's}, and a stat missing from it (we can't tell which
    pick goes) keeps the list's loss. caps is {stat: {'set', 'cap', 'k'}}."""
    for stat, c in caps.items():
        if ds.get(stat) is not None:
            loss = view_loss(loss, ds[stat], c['set'], c['cap'], c['k'], view)
    return loss


def rank_views(losses, pick_idx, views=VIEWS):
    """{view: {'loss', 'rank', 'ref'}} from each view's losses. Ties keep list order. ref is the
    weaker pick's loss, the zero the rows show their DPS against."""
    out = {}
    for view in views:
        loss = losses[view]
        order = sorted(range(len(loss)), key=lambda i: (loss[i], i))
        rank = [0] * len(loss)
        for n, i in enumerate(order, 1):
            rank[i] = n
        ref = max((loss[i] for i in pick_idx), default=0)
        out[view] = {'loss': loss, 'rank': rank, 'ref': ref}
    return out


def cap_label(name, cap, view):
    """"Hit < 8%" or "Exp 4.6%+": one stat on one side of its cap."""
    c = ('%.2f' % cap).rstrip('0').rstrip('.')
    return f'{name} {c}%+' if view == 'over' else f'{name} < {c}%'


def hit_label(cap, view):
    return cap_label('Hit', cap, view)


def caps_label(view):
    return 'Over caps' if view == 'over' else 'Under caps'


def side_label(caps, view, changed):
    """The name of one side for a row: the stat's own side when the item changes only one capped stat
    ("Hit 8%+"), "Over caps" when it changes more than one, or none of them in a run with more than one
    cap. caps is {stat: cap} in order, changed the stats the item has."""
    hit = [s for s in caps if s in changed]
    if len(hit) == 1:
        return cap_label(CAP_STATS[hit[0]][1], caps[hit[0]], view)
    if not hit and len(caps) == 1:
        s = next(iter(caps))
        return cap_label(CAP_STATS[s][1], caps[s], view)
    return caps_label(view)


class Scorer:
    """Scores and cap views for one spec: ctx gives the list, its effects file, db.json and stats.go,
    the wow repo's statweights.json, and the spec's "weights_run". set_hit is the BiS set's hit (from the
    character sheet). The set's expertise is the sum of the picks' expertise."""

    def __init__(self, ctx, set_hit):
        runs = json.load(open(ctx.wow_path('bayovui/generated/statweights.json')))
        rid = ctx.spec['weights_run']
        if rid not in runs:
            raise SystemExit(f'statweights.json has no run {rid!r} (has {", ".join(runs)})')
        self.run = runs[rid]
        self.w = self.run['weights']
        self.below, self.above = self.run['hitBelow'], self.run['hitAbove']
        self.cap, self.per = self.run['hitCap'], self.run['dpsPer']
        self.k = (self.below - self.above) * self.per  # DPS of 1% hit under the cap less over it
        self.H = set_hit
        self.hit_views = bool(ctx.spec.get('hit_toggle'))
        self.views_list = VIEWS if self.hit_views else ('under',)
        self.items = ctx.db
        db = json.load(open(ctx.path('assets/database/db.json')))
        self.suffixes = {s['id']: s for s in db.get('randomSuffixes') or []}
        self.order = stat_order(open(ctx.path('sim/core/stats/stats.go')).read())
        # Enchants by their effect ID (a list entry's id), with the spell, since Classic effects like
        # 927 are shared by more than one enchant.
        self.enchants = {}
        for e in db.get('enchants') or []:
            self.enchants.setdefault(e['effectId'], []).append(e)
        self.fx = json.load(open(ctx.effects_path)) if os.path.exists(ctx.effects_path) else {'items': {}, 'dps': 1}
        self.pts_per_pct = 0.01 * self.run['dps'] / self.per
        # The capped stats: {stat: {'below', 'above', 'cap', 'k', 'set', 'flat'}}, hit first. flat is the
        # stat's plain weight, which M.compare starts from.
        self.caps = {'Hit': {'below': self.below, 'above': self.above, 'cap': self.cap, 'k': self.k, 'set': set_hit,
                             'flat': self.w.get('Hit', self.below)}}
        if 'expertiseBelow' in self.run:
            b, a = self.run['expertiseBelow'], self.run['expertiseAbove']
            self.caps['Expertise'] = {'below': b, 'above': a, 'cap': self.run['expertiseCap'], 'k': (b - a) * self.per,
                                      'set': 0.0, 'flat': self.w.get('Expertise', b)}
            self.caps['Expertise']['set'] = sum(
                (self.stats_of(c['id'], c.get('suffix')) or {}).get('Expertise', 0)
                for c in bislist.doll_cells(ctx.list) if c.get('id'))
        self.skip = tuple(self.caps)
        self.E = self.caps.get('Expertise', {}).get('set', 0.0)

    def stats_of(self, iid, suffix=None):
        it = self.items.get(iid)
        if not it:
            return None
        return item_stats(it, self.order, self.suffixes.get(suffix) if suffix else None)

    def score(self, x, slot):
        """{'under', 'over', 'hit', 'exp', 'fx'} for a list entry, or None for an item not in db.json.
        exp is 0 in a run without an expertise cap, where expertise is in the base points."""
        st = self.stats_of(x['id'], x.get('suffix'))
        if st is None:
            return None
        base = base_score(st, self.w, weapon_dps(self.items[x['id']]), slot, self.skip)
        fx = effect_points((self.fx.get('items') or {}).get(str(x['id'])), self.fx['dps'], self.pts_per_pct)
        if fx:
            base += fx['points']
        out = {'under': base, 'over': base, 'fx': fx}
        for stat, c in self.caps.items():
            v = st.get(stat, 0)
            out['under'] += v * c['below']
            out['over'] += v * c['above']
        out['hit'] = st.get('Hit', 0)
        out['exp'] = st.get('Expertise', 0) if 'Expertise' in self.caps else 0
        return out

    def enchant_score(self, x):
        """An enchant list entry's points, as BayovCore's E.score: its stats times the weights, hit and
        expertise at their weight under the cap. None for one with no stats our weights count (a proc
        like Crusader, or Stamina)."""
        es = self.enchants.get(x['id']) or []
        e = next((e for e in es if e.get('spellId') == x.get('spell')), es[0] if es else None)
        if not e:
            return None
        st = item_stats(e, self.order)
        pts = base_score(st, self.w, skip=self.skip) + sum(st.get(s, 0) * c['below'] for s, c in self.caps.items())
        return pts if pts > 0 else None

    def score_stat(self, x, stat):
        """A list entry's value of one stat, with the off hand it comes with."""
        st = self.stats_of(x['id'], x.get('suffix')) or {}
        return st.get(stat, 0) + ((self.stats_of(x['with']) or {}).get(stat, 0) if x.get('with') else 0)

    def score_hit(self, x):
        return self.score_stat(x, 'Hit')

    def replaced_stat(self, slot, picks, stat='Hit'):
        """The value of a stat on the pick a slot's entries replace, or None when the picks differ in it
        (two rings or trinkets with different hit: we can't know which one goes)."""
        if slot == 'mainhand':
            return self.score_stat(picks[0], stat) if picks else None
        vals = {round(self.score_stat(p, stat), 6) for p in picks}
        return vals.pop() if len(vals) == 1 else None

    def replaced_hit(self, slot, picks):
        return self.replaced_stat(slot, picks, 'Hit')

    def views(self, slot, lst, picks):
        """{view: {'loss': [per entry], 'rank': [per entry], 'ref': the weaker pick's loss}}."""
        reps = {s: self.replaced_stat(slot, picks, s) for s in self.caps} if self.hit_views else {}
        losses = {}
        for view in self.views_list:
            losses[view] = []
            for x in lst:
                ds = {s: self.score_stat(x, s) - r for s, r in reps.items() if r is not None}
                losses[view].append(caps_loss(x['loss'], ds, self.caps, view))
        return rank_views(losses, [i for i, x in enumerate(lst) if x in picks], self.views_list)

    def label(self, view):
        """The toggle's name for a view: "Hit < 8%", or "Under caps" when expertise has a cap too."""
        return caps_label(view) if len(self.caps) > 1 else hit_label(self.cap, view)

    def both_label(self, view):
        """Every capped stat's side of one view: "Hit < 8% · Exp < 4.6%"."""
        return ' · '.join(cap_label(CAP_STATS[s][1], c['cap'], view) for s, c in self.caps.items())

    def side_label(self, view, sc=None):
        """The name of the other side on a row's tooltip, by the capped stats the item has (sc is its
        score)."""
        changed = {s for s, k in (('Hit', 'hit'), ('Expertise', 'exp')) if sc and sc.get(k)}
        return side_label({s: c['cap'] for s, c in self.caps.items()}, view, changed)

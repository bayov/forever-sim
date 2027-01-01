"""Stat weight scores and the two cap rankings for the BiS tab's slot lists, worked out the way BayovCore
does it (wow repo: Upgrades.lua M.score / M.effect / M.sideScore, UpgradesBiS.lua B.hitInfo / B.viewLoss /
viewOf).

The weights are a BayovCore stat weights run on the list (the spec's "weights_run", in the wow repo's
bayovui/generated/statweights.json). Scores are in the run's points (attack power for Enhancement). Hit
counts at hitBelow under the cap and at hitAbove over it. Damage only: Stamina and Armor get no points,
and set bonuses aren't in the score, as in game.

Expertise has a cap of its own when the run has expertiseBelow, expertiseAbove and expertiseCap
(statweights.py since 2026-12-30). Then it works like hit, with a toggle of its own (user, 2026-12-31). The
list keeps four rankings, one for each side of the two caps. A view is then two letters, hit's side and
then expertise's: "uo" is under the hit cap and over the expertise cap. A run without those fields has the
views "under" and "over" and counts expertise at its flat weight, as before.

The math is in plain functions (item_stats, base_score, effect_points, view_loss, caps_loss, rank_views,
side, flip, side_label) so tests can feed them small dicts. Scorer puts them together for one spec.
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
# The views of a run with an expertise cap: hit's side, then expertise's.
CAP_VIEWS = ('uu', 'uo', 'ou', 'oo')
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


def item_stats(it, order, suffix=None, names=STATS):
    """An item's stats by BayovCore's names, from db.json's stat arrays (with its random suffix)."""
    out = {}
    for arr in [it.get('stats') or []] + ([suffix.get('stats') or []] if suffix else []):
        for i, v in enumerate(arr):
            key = names.get(order[i]) if i < len(order) else None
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


def side(view, stat='Hit'):
    """One capped stat's side of its cap in a view, 'under' or 'over'. A hit-only view ("under") is the
    side of every stat."""
    if view in VIEWS:
        return view
    return 'over' if view[0 if stat == 'Hit' else 1] == 'o' else 'under'


def flip(view, stat='Hit'):
    """The view with one stat on the other side of its cap: flip('uu', 'Expertise') is 'uo'."""
    if view in VIEWS:
        return 'over' if view == 'under' else 'under'
    i = 0 if stat == 'Hit' else 1
    return view[:i] + ('u' if view[i] == 'o' else 'o') + view[i + 1:]


def caps_loss(loss, ds, caps, view):
    """An entry's loss in one view with every capped stat moved the way view_loss moves hit, each to its
    own side of the view. ds is {stat: the entry's value less the replaced pick's}, and a stat missing
    from it (we can't tell which pick goes) keeps the list's loss. caps is {stat: {'set', 'cap', 'k'}}."""
    for stat, c in caps.items():
        if ds.get(stat) is not None:
            loss = view_loss(loss, ds[stat], c['set'], c['cap'], c['k'], side(view, stat))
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


def cap_label(name, cap, side):
    """"Hit <8%" or "Exp 4.6%+": one stat on one side of its cap."""
    c = ('%.2f' % cap).rstrip('0').rstrip('.')
    return f'{name} {c}%+' if side == 'over' else f'{name} <{c}%'


def hit_label(cap, view):
    return cap_label('Hit', cap, side(view))


def side_label(caps, stat, view):
    """The name of a stat's side of its cap in a view, for a row's other side: "Exp 4.6%+". caps is
    {stat: cap}."""
    return cap_label(CAP_STATS[stat][1], caps[stat], side(view, stat))


class Scorer:
    """Scores and cap views for one spec: ctx gives the list, its effects file, db.json and stats.go,
    the wow repo's statweights.json, and the spec's "weights_run". set_hit is the BiS set's hit (from the
    character sheet). The set's expertise is the sum of the picks' expertise."""

    names = STATS  # the stats that count, sim name to weight name

    def load_run(self, ctx):
        runs = json.load(open(ctx.wow_path('bayovui/generated/statweights.json')))
        rid = ctx.spec['weights_run']
        if rid not in runs:
            raise SystemExit(f'statweights.json has no run {rid!r} (has {", ".join(runs)})')
        return runs[rid]

    def __init__(self, ctx, set_hit):
        self.run = self.load_run(ctx)
        self.w = self.run['weights']
        self.below, self.above = self.run['hitBelow'], self.run['hitAbove']
        self.cap, self.per = self.run['hitCap'], self.run['dpsPer']
        self.k = (self.below - self.above) * self.per  # DPS of 1% hit under the cap less over it
        self.H = set_hit
        self.hit_views = bool(ctx.spec.get('hit_toggle'))
        self.views_list = ('under',)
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
        if self.hit_views:
            self.views_list = CAP_VIEWS if len(self.caps) > 1 else VIEWS
        self.E = self.caps.get('Expertise', {}).get('set', 0.0)

    def stats_of(self, iid, suffix=None):
        it = self.items.get(iid)
        if not it:
            return None
        return item_stats(it, self.order, self.suffixes.get(suffix) if suffix else None, self.names)

    def score(self, x, slot):
        """{view: points for each view, 'hit', 'exp', 'fx'} for a list entry, or None for an item not in
        db.json. 'under' and 'over' are always there (every stat under its cap, or every stat over it). exp
        is 0 in a run without an expertise cap, where expertise is in the base points."""
        st = self.stats_of(x['id'], x.get('suffix'))
        if st is None:
            return None
        base = base_score(st, self.w, weapon_dps(self.items[x['id']]), slot, self.skip)
        fx = effect_points((self.fx.get('items') or {}).get(str(x['id'])), self.fx['dps'], self.pts_per_pct)
        if fx:
            base += fx['points']
        out = {'fx': fx}
        for view in set(self.views_list) | set(VIEWS):
            out[view] = base + sum(st.get(s, 0) * (c['above'] if side(view, s) == 'over' else c['below'])
                                   for s, c in self.caps.items())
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
        st = item_stats(e, self.order, names=self.names)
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

    def label(self, stat, side_):
        """A toggle button's name: "Hit <8%" or "Exp 4.6%+"."""
        return cap_label(CAP_STATS[stat][1], self.caps[stat]['cap'], side_)

    def side_label(self, stat, view):
        """The name of a stat's side in a view, for a row's other side: "Hit 8%+"."""
        return side_label({s: c['cap'] for s, c in self.caps.items()}, stat, view)

    def worth(self, stat, side_):
        """What 1% of a capped stat is worth on one side of its cap, in DPS."""
        c = self.caps[stat]
        return (c['above'] if side_ == 'over' else c['below']) * self.per


class ShortlistScorer(Scorer):
    """The scorer of a tank (or healer) list, whose score isn't DPS and has no BayovCore weights run. The
    list's shortlist file (<list>.shortlist.json, written with the list by rotopt -gear-shortlist) has the
    stat weights and each listed item's points, in the list's own unit, measured under and over the hit cap:
    stats, procs and uses, the weapon as a whole and the item's share of its set. So a point is a point of the
    list's score (dpsPer 1)."""
    names = {**STATS, **{s: s for s in ('Stamina', 'Armor', 'BonusArmor', 'Defense', 'Dodge', 'Parry', 'Block',
                                        'BlockValue')}, 'MeleeHaste': 'MeleeHaste'}
    REGIMES = {'under': 'below 8% hit', 'over': 'above 8% hit'}

    def load_run(self, ctx):
        s = json.load(open(ctx.list_path.replace('.bis.json', '.shortlist.json')))
        w = {r: {k: float(v) for k, v in (x.split() for x in rows)} for r, rows in s['weights'].items()}
        self.at = {side_: s['regimes'].index(r) for side_, r in self.REGIMES.items()}
        self.totals = {slot: {(x['id'], x.get('suffix') or 0): x['total'] for x in rows} for slot, rows in s['slots'].items()}
        now = w['current']
        return {'weights': {'SpellPen' if k == 'SpellPenetration' else k: v for k, v in now.items()},
                'hitBelow': w[self.REGIMES['under']]['Hit'], 'hitAbove': w[self.REGIMES['over']]['Hit'], 'hitCap': 8.0,
                'dpsPer': 1.0, 'dps': ctx.list['dps']}

    def score(self, x, slot):
        rows = self.totals.get(slot) or {}
        t = rows.get((x['id'], x.get('suffix') or 0)) or rows.get((x['id'], 0))
        if t is None:
            return None
        return {'under': t[self.at['under']], 'over': t[self.at['over']], 'fx': None,
                'hit': (self.stats_of(x['id'], x.get('suffix')) or {}).get('Hit', 0), 'exp': 0}


class ListWeightsScorer(Scorer):
    """The scorer of a healer list: its items' stats times the weights measured on the set itself
    (<list>.weights.json, heal_weights.py), in the list's score points. Procs and uses aren't in it, because a
    healer's are smaller than the noise they're measured with. Hit does nothing for a heal. A weight within twice
    its error of nothing counts as nothing, as in BayovCore (weights.py, score_weights)."""
    names = {**STATS, 'SpellDamage': 'SpellDamage', 'HealingPower': 'HealingPower'}

    def load_run(self, ctx):
        d = json.load(open(ctx.list_path.replace('.bis.json', '.weights.json')))
        return {'weights': {self.names[k]: v for k, v in d['weights'].items()
                            if k in self.names and v > 2 * d['se'][k]},
                'hitBelow': 0.0, 'hitAbove': 0.0, 'hitCap': 17.0, 'dpsPer': 1.0, 'dps': d['score']}

    def __init__(self, ctx, set_hit):
        super().__init__(ctx, set_hit)
        self.fx = {'items': {}, 'dps': 1}


def scorer(ctx, set_hit):
    """The spec's scorer: by the list's own shortlist ("weights_run": "shortlist"), its measured weights
    ("weights"), or a BayovCore run."""
    return {'shortlist': ShortlistScorer, 'weights': ListWeightsScorer}.get(ctx.spec['weights_run'], Scorer)(ctx, set_hit)

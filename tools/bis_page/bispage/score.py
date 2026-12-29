"""Stat weight scores and the two hit rankings for the BiS tab's slot lists, worked out the way BayovCore
does it (wow repo: Upgrades.lua M.score / M.effect / M.sideScore, UpgradesBiS.lua B.hitInfo / B.viewLoss /
viewOf).

The weights are a BayovCore stat weights run on the list (the spec's "weights_run", in the wow repo's
bayovui/generated/statweights.json). Scores are in the run's points (attack power for Enhancement). Hit
counts at hitBelow under the cap and at hitAbove over it. Damage only: Stamina and Armor get no points,
and set bonuses aren't in the score, as in game.

The math is in plain functions (item_stats, base_score, effect_points, view_loss, rank_views) so tests can
feed them small dicts. Scorer puts them together for one spec.
"""
import json
import os
import re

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


def base_score(st, w, wdps=0, slot=None):
    """Points of everything but hit and effects: stats times weights, plus weapon DPS in a hand slot."""
    # A plain loop, not sum(): Python 3.12's sum() of floats rounds differently from the old score.py and
    # from BayovCore's Lua, and scores like 119.925 then print as 119.92 instead of 119.93.
    s = 0.0
    for k, v in st.items():
        if k != 'Hit':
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


def hit_label(cap, view):
    c = ('%.1f' % cap).rstrip('0').rstrip('.')
    return f'Hit {c}%+' if view == 'over' else f'Hit < {c}%'


class Scorer:
    """Scores and hit views for one spec: ctx gives the list, its effects file, db.json and stats.go,
    the wow repo's statweights.json, and the spec's "weights_run". set_hit is the BiS set's hit."""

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

    def stats_of(self, iid, suffix=None):
        it = self.items.get(iid)
        if not it:
            return None
        return item_stats(it, self.order, self.suffixes.get(suffix) if suffix else None)

    def score(self, x, slot):
        """{'under', 'over', 'hit', 'fx'} for a list entry, or None for an item not in db.json."""
        st = self.stats_of(x['id'], x.get('suffix'))
        if st is None:
            return None
        base = base_score(st, self.w, weapon_dps(self.items[x['id']]), slot)
        fx = effect_points((self.fx.get('items') or {}).get(str(x['id'])), self.fx['dps'], self.pts_per_pct)
        if fx:
            base += fx['points']
        hit = st.get('Hit', 0)
        return {'under': base + hit * self.below, 'over': base + hit * self.above, 'hit': hit, 'fx': fx}

    def enchant_score(self, x):
        """An enchant list entry's points, as BayovCore's E.score: its stats times the weights, hit at
        hitBelow. None for one with no stats our weights count (a proc like Crusader, or Stamina)."""
        es = self.enchants.get(x['id']) or []
        e = next((e for e in es if e.get('spellId') == x.get('spell')), es[0] if es else None)
        if not e:
            return None
        st = item_stats(e, self.order)
        pts = base_score(st, self.w) + st.get('Hit', 0) * self.below
        return pts if pts > 0 else None

    def score_hit(self, x):
        st = self.stats_of(x['id'], x.get('suffix')) or {}
        return st.get('Hit', 0) + ((self.stats_of(x['with']) or {}).get('Hit', 0) if x.get('with') else 0)

    def replaced_hit(self, slot, picks):
        """The hit of the pick a slot's entries replace, or None when the picks differ in hit (two rings
        or trinkets with different hit: we can't know which one goes)."""
        if slot == 'mainhand':
            return self.score_hit(picks[0]) if picks else None
        hits = {round(self.score_hit(p), 6) for p in picks}
        return hits.pop() if len(hits) == 1 else None

    def views(self, slot, lst, picks):
        """{view: {'loss': [per entry], 'rank': [per entry], 'ref': the weaker pick's loss}}."""
        rep = self.replaced_hit(slot, picks) if self.hit_views else None
        losses = {}
        for view in self.views_list:
            losses[view] = [x['loss'] if rep is None else
                            view_loss(x['loss'], self.score_hit(x) - rep, self.H, self.cap, self.k, view) for x in lst]
        return rank_views(losses, [i for i, x in enumerate(lst) if x in picks], self.views_list)

    def label(self, view):
        return hit_label(self.cap, view)

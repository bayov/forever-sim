"""Rage income of warrior and bear tanks on the level 63 Hyjal bosses, read from Warcraft Logs' resource readings,
against the sim's rule (sim/core/rage.go: ForeverDamageTakenRage for Rage from hits taken, foreverWhiteHitRage for
Rage from the tank's own swings). TB3 of orchestration/tankheal_logs_plan/tank_behavior.md.

    W=tools/warcraftlogs/wclrage.py
    python3 $W --site forever --budget 60 fetch LOG_TANKS.json --class Warrior --per-boss 3
    python3 $W --site forever hits LOG_TANKS.json --class Warrior
    python3 $W --site forever swings LOG_TANKS.json --class Warrior
    python3 $W --site forever income LOG_TANKS.json --class Druid
    python3 $W --site forever maul LOG_TANKS.json

LOG_TANKS.json is `wcltanks.py measure`'s output (a record a tank-kill: report, fight, actor_id, class, boss).

How Rage reads from the logs. A query with includeResources gives every event the resources of its resourceActor
(classResources [{type, amount, max}], Rage is type 1, amount in tenths): resourceActor 1 is the source (the tank's
own casts, resource changes, self heals) and 2 the target (the boss's hits on the tank, the heals on it). The
reading is taken AFTER the event's own change: a hit taken reads the tank's Rage with the hit's Rage in it, a
resourcechange event (Unbridled Wrath +1, Shield Specialization +5) reads after its change, and a cast reads
BEFORE its cost (the cost shows on the next reading). Rage from damage taken and from damage dealt is never logged
as an event, so each is read as the step between two neighbouring readings with nothing else in between:

- a hit taken: reading(hit) - reading(the reading before it) when no event of the tank's own that moves Rage
  (its swings, its resource changes) lies between them and the earlier reading isn't a cast (a cast reads before
  its cost). Hits at the same millisecond are left out (their readings are all the final one).
- a swing dealt: reading(next) - reading(prev) around exactly one own white hit, no boss hit, cast or other change.

Rage is capped at 100: readings at the cap are left out.
"""
import argparse, collections, json, math, os, statistics, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import wcl
from wclcli import WHITE, LANDED, tanking_windows

RAGE = 1
BOSS_MELEE = 1                     # the abilityGameID of every white swing
# The sim's rule (sim/core/rage.go): Rage = 2.5 (1 - A) D / c, with c the conversion at the attacker's level.
LEVEL = 63
CONV = 0.0091107836 * LEVEL ** 2 + 3.225598133 * LEVEL + 4.2652911
ARMOR_A = 0.38                     # foreverDamageTakenRageArmor(63) (0.40 until R-RAGE, 2026-12-21)
FIT_A = 0.40                       # the A the fit's factors below were read against (TB3)
K = 2.5
SPELL_FACTOR = 2.0                 # specials, spells and ticks give twice a melee auto's
MANA_FACTOR = 0.57
STANCE = {'Defensive Stance': 0.9, 'Berserker Stance': 1.1, 'Battle Stance': 1.0}
# Our damage taken modifiers, by aura (the rule's ForeverDamageTakenRageModsAll counts them): used only to tell clean
# hits (a stance alone) from hits taken under a button.
BUTTONS = {'Shield Wall': 0.4, 'Death Wish': 1.2, 'Recklessness': 1.2, 'Barkskin': 0.8, 'Last Stand': 1.0,
           'Frenzied Regeneration': 1.0, 'Survival Instincts': 1.0}


def kills_of(path, klass=None, boss=None, per_boss=0):
    recs = json.load(open(path))
    out = []
    n = collections.Counter()
    for r in recs:
        if klass and r['class'] != klass:
            continue
        if boss and r['boss'] != boss:
            continue
        if per_boss and n[(r['boss'], r['class'])] >= per_boss:
            continue
        n[(r['boss'], r['class'])] += 1
        out.append(r)
    return out


def reading(e, tid):
    """The tank's Rage (in points, not tenths) at this event, or None when it isn't the tank's reading."""
    ra = e.get('resourceActor')
    if ra == 1 and e.get('sourceID') == tid or ra == 2 and e.get('targetID') == tid:
        for r in e.get('classResources') or ():
            if r['type'] == RAGE:
                return r['amount'] / 10
    return None


def load(code, fid, tid):
    """Every event of and on the tank with the resources, merged in time order, and the report's names."""
    taken = [e for e in wcl.events(code, fid, data_type='All', target_id=tid, resources=True) if e.get('targetID') == tid]
    own = [e for e in wcl.events(code, fid, data_type='All', source_id=tid, resources=True) if e.get('sourceID') == tid]
    seen, evs = set(), []
    for e in taken + own:
        k = json.dumps(e, sort_keys=True)
        if k not in seen:
            seen.add(k)
            evs.append(e)
    evs.sort(key=lambda e: e['timestamp'])
    meta = wcl.report_meta(code)
    names = {a['gameID']: (a['name'], a.get('type')) for a in meta['masterData']['abilities']}
    actors = {x['id']: x for x in meta['masterData']['actors']}
    fight = next(f for f in meta['fights'] if f['id'] == fid)
    return evs, names, actors, fight


def aura_track(evs, tid, names):
    """Our tank's auras of interest as [(t, name, on)], from its own buff events (apply, remove)."""
    out = []
    for e in evs:
        if e.get('targetID') != tid or e['type'] not in ('applybuff', 'removebuff'):
            continue
        nm = names.get(e.get('abilityGameID'), ('?',))[0]
        if nm in STANCE or nm in BUTTONS:
            out.append((e['timestamp'], nm, e['type'] == 'applybuff'))
    return out


def active_at(track, t):
    on = set()
    for ts, nm, up in track:
        if ts > t:
            break
        (on.add if up else on.discard)(nm)
    return on


def own_moves_rage(e, tid):
    """Whether this event of the tank's own moves its Rage (so a hit's step can't be read across it)."""
    if e.get('sourceID') != tid:
        return False
    if e['type'] == 'damage':
        return True
    return e['type'] in ('resourcechange', 'cast', 'energize')


def hit_category(e, names):
    ab = e.get('abilityGameID')
    school = names.get(ab, ('?', '1'))[1]
    if e.get('tick'):
        return 'tick-' + ('physical' if str(school) == '1' else 'spell')
    if ab == BOSS_MELEE:
        return 'melee'
    return 'special-physical' if str(school) == '1' else 'spell'


def rule_gain(e, cat, mods, mana):
    """The sim's Rage for this hit (sim/core/rage.go ForeverDamageTakenRage, ModsAll), from the log's numbers.

    Melee: the hit before armor (WCL's unmitigatedAmount, which the crit is in) times our modifiers. Every other hit,
    spells and ticks included: what landed before absorbs (amount + absorbed + blocked is not in it: the block is
    already taken off), our modifiers left in (R-RAGE; until then spells and ticks read the hit before armor)."""
    if cat != 'melee':
        d = e.get('amount', 0) + e.get('absorbed', 0)
    else:
        d = (e.get('unmitigatedAmount') or 0) * mods
    g = K * (1 - ARMOR_A) * d / CONV
    if cat != 'melee':
        g *= SPELL_FACTOR
    if mana and cat in ('melee', 'spell', 'tick-spell', 'tick-physical'):
        g *= MANA_FACTOR
    return g


def hit_steps(evs, tid, names, actors, boss_ids):
    """Every clean hit taken from a boss: (event, category, Rage step) as read above."""
    out = []
    last = None            # index of the last reading event
    own_between = False    # an own event moving Rage since that reading
    ts_count = collections.Counter(e['timestamp'] for e in evs if e['type'] == 'damage' and e.get('targetID') == tid
                                   and e.get('sourceID') in boss_ids)
    for i, e in enumerate(evs):
        r = reading(e, tid)
        if (e['type'] == 'damage' and e.get('targetID') == tid and e.get('sourceID') in boss_ids and r is not None
                and last is not None and not own_between and e.get('hitType') in LANDED
                and ts_count[e['timestamp']] == 1 and r < 99.9 and last[1] < 99.9 and last[2] != 'cast'
                and e['timestamp'] - last[0] < 3000):
            out.append((e, hit_category(e, names), r - last[1]))
        if r is not None:
            last = (e['timestamp'], r, e['type'])
            own_between = False
        elif own_moves_rage(e, tid):
            own_between = True
        # own damage events carry the boss's resources (resourceActor 2), so reading() gives None for them
    return out


def swing_steps(evs, tid, names, boss_ids):
    """Every white swing of the tank read alone: (swing's damage event or None, outcome hitType, step).

    A swing logs a cast of "Melee" at its time whose reading already has the swing's Rage in it (checked: the
    reading before it plus 3.46 a second of weapon speed), then its damage event (no reading: the target's, a boss's).
    So the step is that reading minus the one before, valid when the one before isn't a special's cast (read before
    its cost) and no own damage event (an extra attack's, Windfury's) lies between them without a reading."""
    out = []
    last = None
    unlogged = False
    for i, e in enumerate(evs):
        r = reading(e, tid)
        if r is not None:
            if (e['type'] == 'cast' and e.get('abilityGameID') == BOSS_MELEE and last is not None and not unlogged
                    and last[2] != 'cast_special' and r < 99.9 and last[1] < 99.9 and e['timestamp'] - last[0] < 2500):
                dmg = [x for x in evs[i + 1:i + 8] if x['timestamp'] == e['timestamp'] and x['type'] == 'damage'
                       and x.get('sourceID') == tid and x.get('abilityGameID') == BOSS_MELEE]
                out.append((dmg[0] if dmg else None, dmg[0].get('hitType') if dmg else None, r - last[1], e['timestamp']))
            kind = e['type']
            if kind == 'cast' and e.get('abilityGameID') != BOSS_MELEE:
                kind = 'cast_special'
            last = (e['timestamp'], r, kind)
            unlogged = False
        elif e.get('sourceID') == tid and e['type'] == 'damage' and not (
                e.get('abilityGameID') == BOSS_MELEE and last is not None and e['timestamp'] == last[0]):
            # damage of the cast just read (same millisecond) belongs to it; any other is an extra attack or a special
            if not (last is not None and e['timestamp'] == last[0]):
                unlogged = True
    return out


def boss_ids_of(fight, actors):
    ids = {n['id'] for n in fight.get('enemyNPCs') or []}
    return ids


def mana_users(evs, tid, ids):
    """Which of these sources (the bosses and their adds) have a mana bar: some event of theirs reads a Mana
    resource (type 0) with a maximum. Sources with no cast of their own in the tank's events stay unknown (False)."""
    out = {}
    for e in evs:
        if e.get('resourceActor') == 1 and e.get('sourceID') in ids and e.get('sourceID') != tid:
            for r in e.get('classResources') or ():
                if r['type'] == 0 and r['max'] > 0:
                    out[e['sourceID']] = True
                elif r['type'] == 1:
                    out.setdefault(e['sourceID'], False)
    return out


def mean_se(xs):
    if not xs:
        return 0.0, 0.0
    m = sum(xs) / len(xs)
    if len(xs) < 2:
        return m, 0.0
    sd = statistics.stdev(xs)
    return m, sd / math.sqrt(len(xs))


def cmd_fetch(a):
    n = 0
    for r in kills_of(a.log, a.klass, a.boss, a.per_boss):
        try:
            load(r['report'], r['fight'], r['actor_id'])
        except wcl.BudgetError as err:
            print(f'stopped: {err}', file=sys.stderr)
            break
        n += 1
        print(f'{r["boss"]} {r["report"]}:{r["fight"]} {r["name"]} ({r["class"]})', file=sys.stderr)
    print(f'{n} tank-kills in the cache', file=sys.stderr)
    print(wcl.summary(), file=sys.stderr)


def cached_loader(a):
    """Load from the cache only when --cache-only, so a missing kill spends nothing."""
    return load


def gain0(cat, mana):
    """Rage per point of D for a hit of this category (K (1 - A) / c, times 2 off a melee auto, times 0.57 for a mana user)."""
    g = K * (1 - ARMOR_A) / CONV
    if cat != 'melee':
        g *= SPELL_FACTOR
    if mana and cat != 'special-physical':
        g *= MANA_FACTOR
    return g


def collect_hits(a):
    """[(record, event, category, step, mods, mana, source name, ability name)] of every clean hit of the selected tanks."""
    rows = []
    for r in kills_of(a.log, a.klass, a.boss, a.per_boss):
        try:
            evs, names, actors, fight = load(r['report'], r['fight'], r['actor_id'])
        except wcl.BudgetError:
            continue
        tid = r['actor_id']
        bosses = boss_ids_of(fight, actors)
        mana = mana_users(evs, tid, bosses)
        track = aura_track(evs, tid, names)
        for e, cat, step in hit_steps(evs, tid, names, actors, bosses):
            on = active_at(track, e['timestamp'])
            if on & set(BUTTONS):
                continue
            stance = next((s for s in STANCE if s in on), 'Defensive Stance' if r['class'] == 'Warrior' else None)
            rows.append((r, e, cat, step, STANCE.get(stance, 1.0), mana.get(e['sourceID'], False),
                         actors[e['sourceID']]['name'], names.get(e['abilityGameID'], ('?',))[0]))
    return rows


def cmd_hits(a):
    groups = collections.defaultdict(list)
    for r, e, cat, step, mods, mana, src, ab in collect_hits(a):
        key = (r['class'], r['boss'] if a.by_boss else '*', src, cat, ab, mana)
        groups[key].append((step, e, mods))
    print('Rage a hit taken: observed against the sim rule. k = observed / (rule with D = the WCL number named):')
    print('  k_unmit: D = unmitigatedAmount x our stance (the sim rule for melee autos, spells and ticks); k_land: D = amount +')
    print('  absorbed, what landed with our modifiers in it (the sim rule for physical specials). 1.00 is the rule exactly;')
    print('  the rule uses A = %.2f at level 63. The mana factor 0.57 is in the rule where the attacker has a mana bar.' % ARMOR_A)
    for key in sorted(groups, key=lambda k: (k[0], k[3], -len(groups[k]))):
        v = groups[key]
        if len(v) < a.min_n:
            continue
        ku = [st / (gain0(key[3], key[5]) * (e.get('unmitigatedAmount') or 1) * m) for st, e, m in v if e.get('unmitigatedAmount')]
        kl = [st / (gain0(key[3], key[5]) * ((e.get('amount') or 0) + (e.get('absorbed') or 0))) for st, e, m in v
              if (e.get('amount') or 0) + (e.get('absorbed') or 0) > 0]
        mu, su = mean_se(ku)
        ml, sl = mean_se(kl)
        obs = sum(x[0] for x in v) / len(v)
        print(f'{key[0]:8} {key[1]:9} {key[2][:22]:22} {key[3]:16} {key[4][:20]:20} mana={int(key[5])} n={len(v):4} '
              f'obs={obs:6.2f}  k_unmit={mu:5.2f}±{su:4.2f}  k_land={ml:5.2f}±{sl:4.2f}')
    print(wcl.summary(), file=sys.stderr)


def ratio_se(num, den):
    """Sum(num)/Sum(den) and its standard error (the hits' own spread)."""
    n = len(num)
    if n < 2 or sum(den) <= 0:
        return 0.0, 0.0
    k = sum(num) / sum(den)
    res = [a - k * b for a, b in zip(num, den)]
    return k, math.sqrt(sum(x * x for x in res) / (n - 1) * n) / sum(den)


def cmd_fit(a):
    """The Rage factor k of each way to read D, pooled over every clean hit: k = observed / the rule's K (1 - A63) / c D
    (with the mana factor and doubling where they apply). (1 - A) = 0.6 k at k = 1 is the rule as it stands."""
    groups = collections.defaultdict(lambda: ([], []))
    for r, e, cat, step, mods, mana, src, ab in collect_hits(a):
        un = (e.get('unmitigatedAmount') or 0) * mods
        land = (e.get('amount') or 0) + (e.get('absorbed') or 0)
        g0 = gain0(cat, mana)
        for name, d in (('unmit', un), ('land', land)):
            if d > 0:
                n, dd = groups[(r['class'], 'melee' if cat == 'melee' else 'other', name)]
                n.append(step)
                dd.append(g0 * d)
    print('Pooled k = observed Rage / the rule with A = %.2f (k > 1 means the logs give more Rage than the rule)' % ARMOR_A)
    for key in sorted(groups):
        n, d = groups[key]
        k, se = ratio_se(n, d)
        print(f'  {key[0]:8} {key[1]:6} D = {key[2]:6}: n={len(n):4} k = {k:5.3f} ± {se:5.3f}  (A would be {1 - (1 - ARMOR_A) * k:5.3f})')


SIM_DUMPS = '/tmp/claude-0/s/770519810663/scratchpad/tankheal/tank/logsimdump'   # --sim-dumps


def sim_income(path):
    """The sim's Rage a second for one own-gear tank dump (tankbench -dump): by group."""
    d = json.load(open(path))
    pl = next(p for p in d['raidMetrics']['parties'][0]['players'] if p.get('tankSheet'))
    secs = d['avgIterationDuration'] * d['iterationsDone']
    g = collections.Counter()
    ev = collections.Counter()
    for r in pl['resources']:
        if r['type'] != 'ResourceTypeRage':
            continue
        i = r['id']
        x = r.get('actualGain', 0)
        if i.get('otherId') == 'OtherActionDamageTaken':
            k = 'taken'
        elif i.get('otherId') == 'OtherActionAttack':
            k = 'white'
        elif i.get('otherId') == 'OtherActionRefund':
            k = 'refund'
        elif x < 0:
            k = 'spend'
        else:
            k = 'other'
        g[k] += x / secs
        ev[k] += r['events'] / secs
    return g, ev, pl


def tank_income(r):
    """One log tank-kill's Rage a second while it tanks: taken (the rule's and the fit's), swings, other, spend."""
    evs, names, actors, fight = load(r['report'], r['fight'], r['actor_id'])
    tid = r['actor_id']
    bosses = boss_ids_of(fight, actors)
    times = [e['timestamp'] for e in evs if e['type'] == 'damage' and e.get('targetID') == tid
             and e.get('sourceID') in bosses and e.get('abilityGameID') == BOSS_MELEE]
    wins = tanking_windows(times)
    secs = sum(t - s for s, t in wins) / 1000
    inw = lambda t: any(s <= t < e for s, e in wins)
    mana = mana_users(evs, tid, bosses)
    track = aura_track(evs, tid, names)
    out = collections.Counter()
    for e in evs:
        if not inw(e['timestamp']):
            continue
        if e['type'] == 'damage' and e.get('targetID') == tid and actors.get(e.get('sourceID'), {}).get('type') == 'NPC' \
                and e.get('hitType') in LANDED:
            cat = hit_category(e, names)
            m = mana.get(e['sourceID'], False)
            on = active_at(track, e['timestamp'])
            mods = STANCE.get(next((x for x in STANCE if x in on), 'Defensive Stance' if r['class'] == 'Warrior' else None), 1.0)
            for b in BUTTONS:
                if b in on:
                    mods *= BUTTONS[b]
            un = (e.get('unmitigatedAmount') or 0) * mods
            land = (e.get('amount') or 0) + (e.get('absorbed') or 0)
            g0 = gain0(cat, m)
            # the sim's rule: melee on the hit before armor, everything else on what landed
            out['taken_rule'] += g0 * (un if cat == 'melee' else land)
            # TB3's fit (k read against A = FIT_A): everything but melee on what landed
            out['taken_fit'] += g0 * (1 - FIT_A) / (1 - ARMOR_A) * (un * 1.05 if cat == 'melee' else land * 1.035)
            out['hits_' + cat] += 1
        if e['type'] == 'damage' and e.get('targetID') == tid and actors.get(e.get('sourceID'), {}).get('type') == 'NPC':
            out['hp'] += e.get('amount', 0)
        elif e['type'] == 'resourcechange' and e.get('sourceID') == tid and e.get('resourceChangeType') == RAGE:
            out['procs'] += e.get('resourceChange', 0)
            out['procs_' + names.get(e.get('abilityGameID'), ('?',))[0]] += e.get('resourceChange', 0)
        elif e['type'] == 'cast' and e.get('sourceID') == tid and e.get('abilityGameID') != BOSS_MELEE:
            out['cast_' + names.get(e.get('abilityGameID'), ('?',))[0]] += 1
        elif e['type'] == 'cast' and e.get('sourceID') == tid:
            out['cast_Melee'] += 1
    # swings: the modal landed hit's Rage times the landed swings, crits doubled
    steps = swing_steps(evs, tid, names, bosses)
    hit = [st for d, ht, st, t in steps if ht in (1, 6, 4) and st > 0.5]
    v = statistics.median(hit) if hit else 0.0
    out['swing_hit'] = v
    for e in evs:
        if e['type'] == 'damage' and e.get('sourceID') == tid and e.get('targetID') in bosses and inw(e['timestamp']):
            ab = names.get(e.get('abilityGameID'), ('?',))[0]
            if e.get('abilityGameID') == BOSS_MELEE and e.get('hitType') in LANDED:
                out['swings'] += 2 * v if e['hitType'] in (2, 17) else v
                out['n_swings'] += 1
            elif ab == 'Windfury Totem' and e.get('hitType') in LANDED:
                out['wf_swings'] += 2 * v if e['hitType'] in (2, 17) else v
                out['n_wf'] += 1
    return secs, out


QUEUED_SIM = {'Warrior': (11567, 20569), 'Druid': (9881,)}       # Heroic Strike and Cleave; Maul (the sim's spell ids)
QUEUED_LOG = {'Warrior': ('Heroic Strike', 'Cleave'), 'Druid': ('Maul',)}


def cmd_income(a):
    """Per tank-kill and pooled by class and boss: Rage from damage taken per 1000 hit points lost (log by the sim's
    rule, log by the fit, the sim's own-gear run of the same tank before the 100 cap, and after it), Rage per landed swing, and the queued specials
    (Heroic Strike and Cleave, or Maul) and white swings a minute while tanking. The log's rates are per tanking
    minute, the sim's per fight minute, so exposure doesn't compare across them (a tank swap keeps the sim's tank
    off the boss part of the fight): only the per-hit-point and per-swing numbers do."""
    tot = collections.defaultdict(lambda: collections.defaultdict(list))
    for r in kills_of(a.log, a.klass, a.boss, a.per_boss):
        try:
            secs, o = tank_income(r)
        except wcl.BudgetError:
            continue
        mn = secs / 60
        sim = os.path.join(a.sim_dumps or SIM_DUMPS, f'{r["boss"]}__{r["name"].replace(" ", "-")}_{r["report"]}_{r["fight"]}_{r["boss"]}.json')
        row = {'secs': secs, 'rule_kHP': o['taken_rule'] / o['hp'] * 1000, 'fit_kHP': o['taken_fit'] / o['hp'] * 1000,
               'swing_rage': (o['swings'] + o['wf_swings']) / max(o['n_swings'] + o['n_wf'], 1),
               'white_min': o['cast_Melee'] / mn, 'queued_min': sum(o['cast_' + n] for n in QUEUED_LOG[r['class']]) / mn}
        if os.path.exists(sim):
            d = json.load(open(sim))
            pl = next(p for p in d['raidMetrics']['parties'][0]['players'] if p.get('tankSheet'))
            S = d['avgIterationDuration'] * d['iterationsDone']
            hl = -sum(x['gain'] for x in pl['resources'] if x['type'] == 'ResourceTypeHealth' and x['id'].get('otherId') == 'OtherActionDamageTaken')
            # gain, not actualGain: the log side counts every hit's Rage, the cap's overflow too (R-RAGE: the sim's
            # bears lose 20-27% of it at the cap, which read as a gap in TB3's actualGain)
            taken = [x for x in pl['resources'] if x['type'] == 'ResourceTypeRage' and x['id'].get('otherId') == 'OtherActionDamageTaken']
            tk = sum(x['gain'] for x in taken)
            tk_cap = sum(x.get('actualGain', 0) for x in taken)
            wh = [x for x in pl['resources'] if x['type'] == 'ResourceTypeRage' and x['id'].get('otherId') == 'OtherActionAttack' and x['id'].get('tag') == 1]
            q = [x for x in pl['resources'] if x['type'] == 'ResourceTypeRage' and x['id'].get('spellId') in QUEUED_SIM[r['class']] and x['gain'] < 0]
            row.update({'sim_kHP': tk / hl * 1000, 'sim_capped_kHP': tk_cap / hl * 1000, 'sim_swing_rage': sum(x['gain'] for x in wh) / max(sum(x['events'] for x in wh), 1),
                        'sim_white_min': sum(x['events'] for x in wh) / S * 60, 'sim_queued_min': sum(x['events'] for x in q) / S * 60})
        print(f'{r["boss"]:9} {r["class"]:7} {r["name"][:14]:14} {secs:4.0f}s  Rage/kHP rule {row["rule_kHP"]:5.1f} fit {row["fit_kHP"]:5.1f} sim {row.get("sim_kHP", 0):5.1f} (capped {row.get("sim_capped_kHP", 0):4.1f}) | '
              f'Rage/swing log {row["swing_rage"]:5.2f} sim {row.get("sim_swing_rage", 0):5.2f} | white/min log {row["white_min"]:4.1f} sim {row.get("sim_white_min", 0):4.1f} | '
              f'queued/min log {row["queued_min"]:4.1f} sim {row.get("sim_queued_min", 0):4.1f}')
        for k, x in row.items():
            tot[(r['class'], r['boss'])][k].append(x)
    print('\nMeans by class and boss:')
    for key in sorted(tot):
        t = tot[key]
        print(key, len(t['secs']), ' '.join(f'{k}={statistics.mean(v):.2f}' for k, v in t.items() if k != 'secs'))


def cmd_maul(a):
    """Is the bear's Maul rate Rage-limited? Each bear's Mauls and white swings a minute while tanking, then every
    swing slot (a Maul or a white swing) by the Rage the bear had before it: if swings at plenty of Rage still go
    white, the rest isn't Rage."""
    tot = collections.Counter()
    buck = collections.defaultdict(lambda: [0, 0])
    atcap = []
    for r in kills_of(a.log, a.klass or 'Druid', a.boss, a.per_boss):
        try:
            evs, names, actors, fight = load(r['report'], r['fight'], r['actor_id'])
        except wcl.BudgetError:
            continue
        tid = r['actor_id']
        bosses = boss_ids_of(fight, actors)
        times = [e['timestamp'] for e in evs if e['type'] == 'damage' and e.get('targetID') == tid
                 and e.get('sourceID') in bosses and e.get('abilityGameID') == BOSS_MELEE]
        wins = tanking_windows(times)
        secs = sum(t - s for s, t in wins) / 1000
        inw = lambda t: any(s <= t < e for s, e in wins)
        nm = lambda e: names.get(e.get('abilityGameID'), ('?',))[0]
        # what each special costs: the drop to the next heal read (nothing else between)
        cost = collections.defaultdict(list)
        last = None
        for e in evs:
            rr = reading(e, tid)
            if rr is None:
                continue
            if last and last[2] == 'cast' and e['type'] == 'heal' and e['timestamp'] - last[0] < 600 and last[3] != 'Melee':
                cost[last[3]].append(last[1] - rr)
            last = (e['timestamp'], rr, e['type'], nm(e) if e['type'] == 'cast' and e.get('sourceID') == tid else None)

        def c(ab):
            v = [x for x in cost.get(ab, []) if x > 2.6]
            return statistics.median(v) if v else 0.0
        maul = sum(1 for e in evs if e['type'] == 'cast' and e.get('sourceID') == tid and nm(e) == 'Maul' and inw(e['timestamp']))
        mel = sum(1 for e in evs if e['type'] == 'cast' and e.get('sourceID') == tid and nm(e) == 'Melee' and inw(e['timestamp']))
        tot['maul'] += maul
        tot['mel'] += mel
        tot['secs'] += secs
        print(f'{r["boss"]:9} {r["name"][:14]:14} {secs:5.0f}s  Maul {maul / secs * 60:5.1f}/min  white {mel / secs * 60:5.1f}/min  '
              f'Maul share {maul / max(maul + mel, 1):4.2f}  Maul costs {c("Maul"):.1f}')
        last = None
        pts = []
        for e in evs:
            if e['type'] == 'cast' and e.get('sourceID') == tid and nm(e) in ('Maul', 'Melee') and inw(e['timestamp']):
                if last is not None and e['timestamp'] - last[0] < 3000:
                    rb = last[1] - (c(last[3]) if last[2] == 'cast' and last[3] not in (None, 'Melee') else 0)
                    if rb < 99:
                        buck[min(int(rb // 8) * 8, 40)][0 if nm(e) == 'Maul' else 1] += 1
            rr = reading(e, tid)
            if rr is not None:
                last = (e['timestamp'], rr, e['type'], nm(e) if e['type'] == 'cast' and e.get('sourceID') == tid else None)
                if inw(e['timestamp']):
                    pts.append(rr)
        if pts:
            atcap.append(sum(1 for x in pts if x >= 90) / len(pts))
    print(f'\nAll bears: Maul {tot["maul"] / tot["secs"] * 60:.1f}/min, white {tot["mel"] / tot["secs"] * 60:.1f}/min, '
          f'Maul share {tot["maul"] / (tot["maul"] + tot["mel"]):.2f} of {tot["maul"] + tot["mel"]} swings')
    print('Swing slots by the Rage before them (Maul, white, Maul share):')
    for b in sorted(buck):
        print(f'  {b:2}-{b + 8 if b < 40 else 100:3} {buck[b][0]:4} {buck[b][1]:4}  {buck[b][0] / sum(buck[b]):.2f}')
    print(f'Readings at 90 Rage or more while tanking, mean over bears: {statistics.mean(atcap):.2f}')


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--site', default='forever')
    ap.add_argument('--budget', type=float, default=60)
    sub = ap.add_subparsers(dest='cmd', required=True)
    for name in ('fetch', 'hits', 'income', 'fit', 'maul'):
        s = sub.add_parser(name)
        s.add_argument('log')
        s.add_argument('--class', dest='klass')
        s.add_argument('--boss')
        s.add_argument('--per-boss', type=int, default=0)
        s.add_argument('--min-n', type=int, default=5)
        s.add_argument('--by-boss', action='store_true')
        s.add_argument('--sim-dumps', help='the own-gear sims\' folder (tankbench -dump), for income')
    a = ap.parse_args()
    wcl.SITE = a.site
    wcl.BUDGET = a.budget
    if a.cmd != 'fetch':
        # Every analysis reads the cache only, and skips a tank-kill that isn't in it (nothing is spent).
        def refuse(*args, **kw):
            raise wcl.BudgetError('not in the cache')
        wcl._post = refuse
    {'fetch': cmd_fetch, 'hits': cmd_hits, 'income': cmd_income, 'fit': cmd_fit, 'maul': cmd_maul}[a.cmd](a)


if __name__ == '__main__':
    main()

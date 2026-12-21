"""Healer preset variants for screening: each shipped healbench request with named switches on (HS3,
orchestration/tankheal_logs_plan/heal_score.md). A switch is a set of knobs for the class's generator, on top of the
knobs the preset ships with; with no switch a preset's request comes out byte for byte the shipped one.

    python3 -I orchestration/tools/healers/variants.py list [PRESET]
    python3 -I orchestration/tools/healers/variants.py write PRESET OUTDIR [SWITCH|a+b|knob=value ...]
    python3 -I orchestration/tools/healers/variants.py check

Run from the repo root. `write` writes OUTDIR/PRESET__NAME.json for each switch (`base` for none; `a+b` both
switches; a bare `key=value` is a one-off switch named after it) and prints the paths. `check` fails unless every
preset's base is the shipped request and every switch changes its request.

The generators: priest_tuning/rots.py (the knobs shipped in priest_tuning/presets.sh), druid_restoration_apl.py
(DRUID_SHIPPED below, docs/healing_druid.md), paladin_holy_requests.py (its DEFAULTS and ROLE_DEFAULTS) and
shaman_restoration_variants.py (the shaman's hand-kept APL, edited). Every preset also takes:

- stopcast=X: the player's own StopCastOverheal (proto Player.stop_cast_overheal), which the bench keeps: a request
  with none cancels at the bench's 0.5 (healscore.BenchStopCast), and a negative value never cancels.
- cons_KEY=VALUE: a consumable (cons_flask=FlaskOfDistilledWisdom), race=, talents=, enchant_mh=EFFECT_ID (the main
  hand's enchant: 1248757 Insight).
"""
import copy, json, os, re, sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
sys.path.insert(0, os.path.join(HERE, 'priest_tuning'))

import druid_restoration_apl as druid  # noqa: E402
import paladin_holy_requests as paladin  # noqa: E402
import shaman_restoration_variants as shaman  # noqa: E402
from rots import ROTS  # noqa: E402

REQ = 'tools/healbench/req/%s.json'

# The druid's shipped knobs (docs/healing_druid.md, "Tuning and the presets"; the UI APLs were written with these).
DRUID_SHIPPED = {
    'tank': 'ht=10,8,6 ht_scale=0.8 rg_scale=0.7 low=0.85 ns_on=ht ns_at=0.45',
    'raid': 'rj_scale=0.2 low=0.6 sm_scale=0.6 ns_on=rg ns_at=0.45 rg_low=0.95',
}


def priest_shipped():
    """The priest's shipped knobs, read from presets.sh so the two never drift."""
    text = open(os.path.join(HERE, 'priest_tuning', 'presets.sh')).read()
    return {name: re.search(r'^%s="([^"]*)"' % name, text, re.M).group(1) for name in ('HOLY_TANK', 'HOLY_RAID', 'DISC_TANK')}


def kv(s):
    return [a for a in s.split() if a]


# The logs' habits as switches (heal_compare.md's post-tuning spell mix; heal_score.md "G5-G7"), per preset. Each
# is off in the shipped preset. Ranks and consumables are separate screens (HS4-HS7), not switches here.
PRIEST_TANK = {
    'renew_mh': 'renewmh=1 renewmhshare=0.45',      # Renew on the most hurt of the assignment (the logs' 25%)
    'renew_mh_blanket': 'renewmh=1 renewmhshare=0',  # ... whenever it is off them
    'fh_tight': 'share=1.0',                         # Flash Heal only once a whole heal is missing
    'gh_lead': 'fhfirst=0',                          # Greater Heal before Flash Heal (less Flash Heal)
}
SWITCHES = {
    # Shipped since HS4: Greater Heal ahead of Flash Heal (no Flash Heal first), Flash Heal 7 alone.
    'priest_holy': dict({k: v for k, v in PRIEST_TANK.items() if k != 'gh_lead'}, **{
        'pws_tank': 'pws=1',                         # PW:S on the tank (the logs' 15%)
        'pws_mh': 'pws=1 pwsmh=1',                   # ... on the most hurt of the assignment
        'fh_lead': 'fhfirst=1 pace=1 gate=0.7',      # the Dec 21 preset's Flash Heal first above 70% mana
        'fh_gate_high': 'fhfirst=1 pace=1 gate=0.85',  # ... only above 85% mana
        'fh74': 'fh=7,4',                            # Flash Heal 4 under 7 (the Dec 21 preset)
    }),
    # Shipped since HS4: a shield whenever Weakened Soul is off (no mana gate).
    'priest_discipline': dict(PRIEST_TANK, **{
        'pws_gated': 'pwsgate=0.7 pwsneed=1.0',      # the Dec 21 preset's shield gate under 70% mana
        'pws_gated_less': 'pwsgate=0.5 pwsneed=0.5',
        'fh_tight': 'share=0.8',
    }),
    # Shipped since HS4: Inner Focus into Prayer of Healing, Flash Heal 6 at 80% of its heal, PW:S under 45%, the
    # emergency Flash Heal under 45%.
    'priest_holy_raid': {
        'no_ifpoh': 'order=fh',                           # the Dec 21 preset: Flash Heal alone
        'fh_loose': 'share=0.5',                          # Flash Heal once half its heal is missing (Dec 21)
        'fh7': 'fh=7',                                    # Flash Heal 7 (Dec 21)
        'renew_after': 'order=fh,renew renewshare=0.2',   # Renew on the hurt without it, under Flash Heal's gate
        'renew_first': 'order=renew,fh renewshare=0.45',  # ... ahead of it
        'renew_blanket': 'order=fh,renew renewshare=0',
        'tank_renew': 'order=tankrenew,fh',               # Renew on both tanks whenever it is off
        'poh_first': 'order=poh,fh poh=4 pohshare=1.5',   # Prayer of Healing once a party is hurt (the logs' 7%)
        'pws_blanket': 'pws=0.95',                        # PW:S on whoever is under 95%
        'pws_tanks': 'pwstanks=1',                        # PW:S on both tanks
        'fh_tight': 'share=1.0',                          # less Flash Heal
    },
    'druid_restoration': {
        'rg_low_70': 'rg_low=0.7',                   # Regrowth at whoever is under 70%, not 85% (less Regrowth)
        'rg_low_60': 'rg_low=0.6',
        'tank_wg': 'tank_wg=3',                      # Wild Growth at the most hurt (the logs' 15%)
    },
    'druid_restoration_raid': {
        'wg_first': 'wg_first=1',                    # Wild Growth ahead of the Regrowth at whoever is under 95%
        'wg_first_half': 'wg_first=1 wg_scale=0.5',
        'rj_first': 'rj_first=1',                    # Rejuvenation ahead of it (the logs' 52%)
        'rg_low_70': 'rg_low=0.7',                   # Regrowth as the filler at 70%, not 95% (less Regrowth)
        'rg_low_60': 'rg_low=0.6',
        'hot_led': 'wg_first=1 rj_first=1 rg_low=0.7',
        'sm_low_50': 'low=0.5',                      # Swiftmend on a HoT target under 50%
    },
    'paladin_holy': {
        'vigil': 'vigil=1',                          # Light's Vigil and its free Holy Shock (the logs' 12%)
        'vigil_mh': 'vigil=1 vigil_target=mosthurt',
        'vigil_tank': 'vigil=1 vigil_target=tank',   # ... on the tank
        'shock_more': 'shock_fill=1',                # Holy Shock at the most hurt when it misses it
        # Shipped since HS6: Holy Shock only under 60% (the logs' fewer Holy Shocks), Holy Light above 80% mana.
        'shock_on_cd': 'shock_tank=1 shock_emergency=0.438',  # the Dec 15 preset's Holy Shock at the tank on cooldown
        'hl_half_mana': 'mana_hl=0.5',               # Holy Light above half mana (less Flash of Light)
        'fol_fit': 'fol_fit=0.6',
        'insight': 'mh_enchant=1248757',             # Insight (spell ID 1248757; client enchant 8216 is unknown to the sim)
        'insight_lmo': 'mh_enchant=1248757 oil=LesserManaOil',
    },
    'paladin_holy_raid': {
        'vigil': 'vigil=1',
        'vigil_mh': 'vigil=1 vigil_target=mosthurt',
        'shock_gated': 'shock_emergency=0.6',      # (its Holy Shock is already on cooldown at whoever is under 90%)
        'fol_share': 'mana_hl=0.8',
        'fol_only': 'hl=',
        'fol_fit': 'fol_fit=0.5',
        'hl87': 'hl=8,7',                          # Holy Light 7 under the top rank too
        'insight': 'mh_enchant=1248757',
        'insight_lmo': 'mh_enchant=1248757 oil=LesserManaOil',
    },
    'shaman_restoration': {
        'ch2_first': 'ch=2,3,1',                     # Chain Heal rank 2 first (the logs' half of Chain Heal)
        'ch2_first_wide': 'ch=2,3,1 ch3_scale=1.5',  # ... rank 3 for a bigger hole
        'hw_lowest': 'hw_low=0.5',                   # Healing Wave 8 on the lowest under 50% (the logs' 7%)
        'lhw_lowest': 'lhw_low=0.5',                 # Lesser Healing Wave 6 the same (the logs' 4%)
        'rt_gated': 'rt_mh_low=0.8',                 # the most hurt's Riptide only under 80% (fewer Riptides)
        'fast_25': 'fast=0.25',                      # the fast heal under 25% (HS7: +2.7% at 300, not held at 800)
        'mt_50': 'mt=0.5',
        'hw_gate_45': 'hw_gate=0.45',
        'insight': 'mh_enchant=1248757',             # Insight for Mighty Intellect
        'no_flask': 'cons_flask=FlaskUnknown',       # the validity check: Distilled Wisdom's 2,000 mana
        'lmo': 'cons_mainHandImbue=LesserManaOil',
    },
    'shaman_restoration_raid': {
        'ch2_first': 'ch=2,3,1',
        'ch2_first_wide': 'ch=2,3,1 ch3_scale=1.0',
        'hw_lowest': 'hw_low=0.5',
        'lhw_lowest': 'lhw_low=0.5',
        'rt_gated': 'rt_mh_low=0.8',
        'ch_55': 'ch_scale=0.55',
        'insight': 'mh_enchant=1248757',
        'no_flask': 'cons_flask=FlaskUnknown',
    },
}
# StopCast for every preset (the hook HS1 makes the bench read).
for _s in SWITCHES.values():
    _s.update({'stopcast_never': 'stopcast=-1', 'stopcast_75': 'stopcast=0.75', 'stopcast_90': 'stopcast=0.9'})
# The racial lines (R-RACIAL, racials.py): the cooldowns ship on cooldown (`cd`), Dark Sacrifice under 30% mana while
# health is at least 50%, and no Stoneform (it lost on the Dwarf raid healers).
for _p in ('priest_holy', 'priest_holy_raid', 'priest_discipline', 'druid_restoration', 'druid_restoration_raid',
           'shaman_restoration', 'shaman_restoration_raid'):
    SWITCHES[_p].update({'racials_window': 'racials=window', 'racials_auto': 'racials=auto', 'racials_off': 'racials=off'})
for _p in ('priest_holy', 'priest_holy_raid', 'priest_discipline'):
    SWITCHES[_p].update({'darksac_off': 'darksac=0', 'darksac_15': 'darksac=0.15', 'darksac_50': 'darksac=0.5',
                         'darksac_anyhp': 'darksachp=0'})
for _p in ('priest_holy_raid', 'paladin_holy_raid', 'shaman_restoration_raid'):
    SWITCHES[_p]['stoneform_50'] = 'stoneform=0.5'
# The paladin tank healer ships StopCast 0.75 (HS6): its sweep's other end is the bench's 0.5.
del SWITCHES['paladin_holy']['stopcast_75']
SWITCHES['paladin_holy']['stopcast_50'] = 'stopcast=0.5'

PRESETS = list(SWITCHES)
GENERIC = ('stopcast', 'race', 'talents')


def player(req):
    return req['raid']['parties'][0]['players'][0]


def generic(p, knobs):
    """The knobs every preset takes, applied to the request's player; the rest are returned for the generator."""
    rest = {}
    for key, v in knobs.items():
        if key == 'stopcast':
            p['stopCastOverheal'] = float(v)
        elif key == 'race':
            p['race'] = v
        elif key == 'talents':
            p['talentsString'] = v
        elif key.startswith('cons_'):
            p['consumes'][key[5:]] = v
        elif key == 'enchant_mh':  # the main hand's enchant, by effect ID (enchant_mh=1248757, Insight)
            p['equipment']['items'][14]['enchant'] = int(v)
        else:
            rest[key] = v
    return rest


def parse(knob_list):
    return dict(a.split('=', 1) for a in knob_list)


def request(preset, extra):
    """The preset's request with the knobs `extra` (a list of key=value) over the shipped ones."""
    if preset.startswith('paladin_holy'):
        role = 'raid' if preset.endswith('_raid') else 'tank'
        # The paladin's generator writes the whole request; its own knobs are typed, the generic ones applied after.
        own = [a for a in extra if a.split('=', 1)[0] in paladin.DEFAULTS and a.split('=', 1)[0] not in ('race', 'talents')]
        req = paladin.request(paladin.knobs(role, own), role)
        generic(player(req), {k: v for k, v in parse(extra).items() if k not in dict(parse(own))})
        return req
    req = json.load(open(REQ % preset))
    p = player(req)
    if preset.startswith('priest_'):
        shipped = priest_shipped()
        rot, ship = {'priest_holy': ('holy_tank', 'HOLY_TANK'), 'priest_holy_raid': ('holy_raid', 'HOLY_RAID'),
                     'priest_discipline': ('disc_tank', 'DISC_TANK')}[preset]
        knobs = generic(p, dict(parse([a for a in kv(shipped[ship]) if not a.startswith('cons_')]), **parse(extra)))
        if 'mh_enchant' in knobs:  # the main hand's enchant (2568 Mighty Intellect, 1248757 Insight)
            p['equipment']['items'][14]['enchant'] = int(knobs.pop('mh_enchant'))
        p['rotation'] = ROTS[rot](knobs)
    elif preset.startswith('druid_restoration'):
        role = 'raid' if preset.endswith('_raid') else 'tank'
        knobs = dict(druid.DEFAULTS[role], **parse(kv(DRUID_SHIPPED[role])))
        knobs.update(generic(p, parse(extra)))
        p['rotation'] = druid.build(role, knobs)
    elif preset.startswith('shaman_restoration'):
        p['rotation'] = shaman.apply(p['rotation'], shaman.player(p, generic(p, parse(extra))))
    else:
        raise SystemExit('no preset %s' % preset)
    return req


def text(req):
    return json.dumps(req, indent=2) + '\n'


def resolve(preset, spec):
    """A switch spec (a name, a+b, or a bare key=value) as (name, knob list)."""
    if spec == 'base':
        return 'base', []
    knobs = []
    for part in spec.split('+'):
        if '=' in part:
            knobs.append(part)
        elif part in SWITCHES[preset]:
            knobs += kv(SWITCHES[preset][part])
        else:
            raise SystemExit('%s has no switch %s (list: %s)' % (preset, part, ', '.join(SWITCHES[preset])))
    name = re.sub(r'[^A-Za-z0-9_.+-]', '_', spec.replace('=', '-').replace(',', '_'))
    return name, knobs


def write(preset, outdir, specs):
    os.makedirs(outdir, exist_ok=True)
    paths = []
    for spec in ['base'] + [s for s in specs if s != 'base']:
        name, knobs = resolve(preset, spec)
        path = os.path.join(outdir, '%s__%s.json' % (preset, name))
        open(path, 'w').write(text(request(preset, knobs)))
        paths.append(path)
    return paths


def check():
    bad = []
    for preset in PRESETS:
        shipped = open(REQ % preset).read()
        base = text(request(preset, []))
        if base != shipped:
            bad.append('%s: the base is not the shipped request' % preset)
        for name, knobs in SWITCHES[preset].items():
            if text(request(preset, kv(knobs))) == base:
                bad.append('%s: switch %s changes nothing' % (preset, name))
    return bad


def main(argv):
    if not argv or argv[0] not in ('list', 'write', 'check'):
        raise SystemExit(__doc__)
    if argv[0] == 'list':
        for preset in argv[1:] or PRESETS:
            print(preset)
            for name, knobs in SWITCHES[preset].items():
                print('  %-18s %s' % (name, knobs))
    elif argv[0] == 'write':
        print('\n'.join(write(argv[1], argv[2], argv[3:])))
    else:
        bad = check()
        print('\n'.join(bad) or 'ok: %d presets reproduce their shipped requests; every switch changes its request' % len(PRESETS))
        sys.exit(1 if bad else 0)


if __name__ == '__main__':
    main(sys.argv[1:])

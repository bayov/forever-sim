#!/usr/bin/env python3
"""Mark the Phase 0 items we already have as owned, by class, in phase0_content.json.

    python3 tools/rotopt/owned_items.py
    python3 tools/rotopt/owned_items.py --write

An item we already have is never infeasible or doubtful on a Phase 0 BiS list (user,
2026-12-02). Don Julio's Band needs Frostwolf Exalted, so the list had it as infeasible and
never picked it, but the shaman wears it. So it must be a pick candidate like any open item.

BayovCore keeps what each of our characters holds (its Inventory module: the bags, the bank,
the bank's bags, the keyring, the mail and what they wear) and each character's class (its
Characters module), in BayovCore.lua of each account's SavedVariables. We read those and give
every item phase0_content.json lists the classes whose characters hold it, with the day we
first saw it there: "owned": {"shaman": "2026-12-02"}. An item can be soulbound, so one
character's item only counts for the lists of its own class. The account bank counts for every
class. An item we no longer hold loses its class, so run this again after selling one.

bis_phase0.sh reads the field. On a list of a class that owns the item, the item is never a
no-pick (whatever its avail or gold per DPS says), its entry has no avail, and "owned Dec 2"
joins its note. Only the items phase0_content.json lists get the field, since every other
item is open anyway. phase0_prices.py can add an entry later (its gold per DPS), so run this
after it too.

WoW writes the file only on /reload, logout or exit, so /reload first to count what we just
got.
"""
import argparse
import datetime
import glob
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', 'combat_log'))
sys.path.insert(0, HERE)
from apply_checks import CONTENT, dump, short_date  # noqa: E402
from history import LuaParser  # noqa: E402

# The places Inventory.lua keeps a character's items, each as {item ID: count}.
PLACES = ('bags', 'bank', 'bankBags', 'keys', 'mail', 'worn')


def held(paths):
    """{class: {item ID: [character names]}} over every BayovCore.lua in `paths`. The account
    bank's items are under every class we have, as "account bank"."""
    out, account = {}, {}
    for path in paths:
        with open(path, encoding='utf-8', errors='replace') as f:
            text = f.read()
        db = LuaParser(text).globals().get('BayovCoreDB') or {}
        mods = db.get('modules') or {}
        chars = (mods.get('characters') or {}).get('chars') or {}
        inv = mods.get('inventory') or {}
        for key, c in (inv.get('chars') or {}).items():
            cls = ((chars.get(key) or {}).get('class') or '').lower()
            if not cls:
                print(f'{path}: {key} has no class, so its items are skipped', file=sys.stderr)
                continue
            mine = out.setdefault(cls, {})
            for place in PLACES:
                for iid in c.get(place) or {}:
                    who = mine.setdefault(str(iid), [])
                    if key not in who:
                        who.append(key)
        for iid in inv.get('account') or {}:
            account[str(iid)] = True
    for mine in out.values():
        for iid in account:
            mine.setdefault(str(iid), []).append('account bank')
    return out


def changes(content, have, today):
    """Sets each listed item's owned field from `have`. Returns [(id, name, class, 'new' or
    'gone', who)], the classes that changed."""
    out = []
    for iid, item in content.items():
        old = item.get('owned') or {}
        new = {}
        for cls, items in sorted(have.items()):
            if iid in items:
                new[cls] = old.get(cls, today)
                if cls not in old:
                    out.append((iid, item.get('name', '?'), cls, 'new', items[iid]))
        for cls in old:
            if cls not in new:
                out.append((iid, item.get('name', '?'), cls, 'gone', []))
        if new:
            item['owned'] = new
        else:
            item.pop('owned', None)
    return out


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.split('\n')[0])
    ap.add_argument('--game', default=os.environ.get('WOW_DIR', '/mnt/d/Gaming/World of Warcraft'))
    ap.add_argument('--flavor', default=os.environ.get('FLAVOR', '_forever_'))
    ap.add_argument('--write', action='store_true', help='write the owned fields into phase0_content.json')
    ap.add_argument('--content', default=CONTENT, help=argparse.SUPPRESS)
    args = ap.parse_args(argv)
    paths = sorted(glob.glob(os.path.join(args.game, args.flavor, 'WTF', 'Account', '*', 'SavedVariables',
                                          'BayovCore.lua')))
    if not paths:
        print(f'no BayovCore.lua under {os.path.join(args.game, args.flavor)}', file=sys.stderr)
        return 1
    have = held(paths)
    with open(args.content, encoding='utf-8') as f:
        content = json.load(f)
    today = datetime.date.today().isoformat()
    found = changes(content, have, today)
    for iid, name, cls, how, who in found:
        if how == 'new':
            print(f'  {iid} {name}: owned by {cls} ({", ".join(who)}), was {content[iid].get("avail") or "open"}')
        else:
            print(f'  {iid} {name}: no longer held by a {cls}')
    if not found:
        print('  nothing changed')
    owned = [(iid, item) for iid, item in content.items() if item.get('owned')]
    print(f'{len(owned)} listed items owned: ' + ', '.join(
        f'{item.get("name", iid)} ({", ".join(f"{c} {short_date(d)}" for c, d in item["owned"].items())})'
        for iid, item in owned))
    if args.write and found:
        with open(args.content, 'w', encoding='utf-8') as f:
            f.write(dump(content))
        print(f'Wrote {os.path.relpath(args.content)}. Rerun tools/rotopt/bis_phase0.sh for the slots that changed.')
    return 0


if __name__ == '__main__':
    sys.exit(main())

"""The user's latest auction house prices, from BayovAuctionData.lua in the game folder (read-only).

BayovCore's AuctionDB.lua keeps one string per item: "lt,l,rt,r,a,at;day;day...". The head is the last look:
the real lowest l (copper) seen at lt, the raw lowest r seen at rt, and how many were up (a) at at. A.price in
AuctionDB.lua says which one is the price, and price() below does the same:

- the real lowest, unless
- a raw lowest seen later says more (the price went up since), or is a day newer than the real one.

Every account folder has its own file. We take the newest price over all of them. A session with no
game folder reads the same newest prices from the wow repo's game snapshot instead (price_fixes' snapshot).
"""
import datetime
import glob
import json
import os
import re

ITEM = r'\["{}"\] = "([^"]*)"'


def parse_head(s):
    """(lt, l, rt, r) from an item's string, each None when empty."""
    f = s.split(';')[0].split(',')

    def num(i):
        return int(f[i]) if i < len(f) and f[i] not in ('', None) else None
    return num(0), num(1), num(2), num(3)


def price(s):
    """(copper, time) of an item's string, as AuctionDB.price does, or None when it has no price."""
    lt, l, rt, r = parse_head(s)
    if l is None and r is None:
        return None
    if l is None:
        return r, rt
    if r is not None and rt and lt and rt > lt and (r >= l or rt - lt >= 86400):
        return r, rt
    return l, lt


def files(game):
    return sorted(glob.glob(os.path.join(game, '_forever_', 'WTF', 'Account', '*', 'SavedVariables', 'BayovAuctionData.lua')))


def latest(item_id, paths):
    """(gold, 'YYYY-MM-DD') of the newest price of one item over the files, or None."""
    best = None
    for p in paths:
        with open(p, encoding='utf-8', errors='replace') as f:
            txt = f.read()
        for m in re.finditer(ITEM.format(re.escape(str(item_id))), txt):
            got = price(m.group(1))
            if got and got[0] and got[1] and (best is None or got[1] > best[1]):
                best = got
    if not best:
        return None
    return best[0] / 10000, datetime.datetime.fromtimestamp(best[1]).strftime('%Y-%m-%d')


def fmt_g(g):
    """"6" or "5.1", the way the notes write prices."""
    return f'{g:.1f}'.rstrip('0').rstrip('.') if g < 10 else f'{g:.0f}'


def snapshot_latest(item_id, items):
    """(gold, 'YYYY-MM-DD') of one item in the game snapshot's ah_prices.json items, or None."""
    got = items.get(str(item_id))
    if not got:
        return None
    return got[0] / 10000, datetime.datetime.fromtimestamp(got[1]).strftime('%Y-%m-%d')


def price_fixes(note_prices, game, log=print, snapshot=None):
    """Note fixes ([regex, replacement]) that write each item's latest scanned price in a note:
    "Pristine Black Diamond ~75g" becomes "Pristine Black Diamond ~15g" (also "Name (~75g on AH)"). note_prices is {item name: id}.
    An item with no scan keeps the note's own price.

    snapshot is the wow repo's ah_prices.json (bayovui/build/gamesnapshot.py), which a session with
    no game folder reads instead of the game's scans."""
    paths = files(game) if game and not snapshot else []
    items = json.load(open(snapshot))['items'] if snapshot and os.path.exists(snapshot) else {}
    if snapshot and not items:
        log(f'no auction prices in {snapshot}, notes keep their price')
    out = []
    for name, iid in (note_prices or {}).items():
        got = snapshot_latest(iid, items) if snapshot else latest(iid, paths)
        if not got:
            log(f'no auction scan of {name} ({iid}), notes keep their price')
            continue
        g, day = got
        log(f'{name}: {fmt_g(g)}g on {day} (auction scan)')
        out.append(['(' + re.escape(name) + r' \(?)~\d+(?:\.\d+)?g', rf'\g<1>~{fmt_g(g)}g'])
    return out

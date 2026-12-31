"""The user's latest auction house prices, from BayovAuctionData.lua in the game folder (read-only), and the
BiS list notes with those prices written in.

BayovCore's AuctionDB.lua keeps one string per item: "lt,l,rt,r,a,at;day;day...". The head is the last look:
the real lowest l (copper) seen at lt, the raw lowest r seen at rt, and how many were up (a) at at. A.price in
AuctionDB.lua says which one is the price, and price() below does the same:

- the real lowest, unless
- a raw lowest seen later says more (the price went up since), or is a day newer than the real one.

An item is keyed by its ID, or "ID:bonus" for a random suffix roll. Every account folder has its own file. We
take the newest price over all of them. A session with no game folder reads the same newest prices from the wow
repo's game snapshot instead (ah_prices.json, Prices.from_snapshot), which has the plain item IDs only.

BayovCore's bis.py (wow repo) imports this file from the forever-sim checkout it reads the lists from, so its
Plan budget and notes get the same prices as the BiS page. Keep it free of imports from the rest of this repo.
"""
import csv
import datetime
import glob
import json
import os
import re

ITEM = r'\["{}"\] = "([^"]*)"'
ROW = re.compile(r'\["(\d+)(?::(\d+))?"\] = "([^"]*)"')
PRICE = re.compile(r'~(\d+(?:\.\d+)?)g\b')
# A price in a note names its item by the words before it. These say it's the price of the entry's recipe.
RECIPE = re.compile(r'^(pattern|plans|formula|schematic|recipe|design)( on AH)? $', re.I)
RECIPE_WORDS = ('Pattern', 'Plans', 'Formula', 'Schematic', 'Recipe', 'Design')
# "other suffixes on AH ~5.8g" is the cheapest roll we saw lately: within this many days of the newest scan.
ROLL_DAYS = 7
NAMES = os.path.join('assets', 'db_inputs', 'forever_client_items.csv')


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
    got = Prices(paths).of(int(item_id))
    return got


def day(t):
    return datetime.datetime.fromtimestamp(t).strftime('%Y-%m-%d')


def fmt_g(g):
    """"6", "5.1" or "0.04", the way the notes write prices."""
    if g < 1:
        return f'{g:.2f}'.rstrip('0').rstrip('.') or '0'
    return f'{g:.1f}'.rstrip('0').rstrip('.') if g < 10 else f'{g:.0f}'


def item_names(repo):
    """{item name: [ids]} from the Forever client's item table in a forever-sim checkout, or {}."""
    path = os.path.join(repo, NAMES)
    out = {}
    if not os.path.exists(path):
        return out
    with open(path, encoding='utf-8') as f:
        for r in csv.DictReader(f):
            if r.get('ID', '').isdigit() and r.get('Name'):
                out.setdefault(r['Name'], []).append(int(r['ID']))
    return out


class Prices:
    """The newest scanned price of every item in the scan files, and BiS notes rewritten with them.

    `paths` are BayovAuctionData.lua files (files() finds them in a game folder). `names` is item_names()'s
    {name: [ids]}, so a note can name the item it prices. `changes` gathers every price fix() changed:
    (where, item name, item ID, old gold, new gold, scan day)."""

    def __init__(self, paths, names=None):
        self.best = {}  # (id, bonus or None) -> (copper, time)
        for p in paths:
            with open(p, encoding='utf-8', errors='replace') as f:
                txt = f.read()
            for m in ROW.finditer(txt):
                got = price(m.group(3))
                if not (got and got[0] and got[1]):
                    continue
                k = (int(m.group(1)), int(m.group(2)) if m.group(2) else None)
                if k not in self.best or got[1] > self.best[k][1]:
                    self.best[k] = got
        self.rolls = {}
        for (iid, b), v in self.best.items():
            self.rolls.setdefault(iid, []).append((b, v))
        self.names = names or {}
        self.changes = []

    @classmethod
    def load(cls, game, repo):
        """The prices from a game folder's scans, with the item names from a forever-sim checkout."""
        return cls(files(game) if game else [], item_names(repo))

    @classmethod
    def from_snapshot(cls, path, repo):
        """The prices from the wow repo's game snapshot (bayovui/build/gamesnapshot.py's ah_prices.json:
        {"items": {id: [copper, time]}}), with the item names from a forever-sim checkout. No file, no prices."""
        out = cls([], item_names(repo))
        if path and os.path.exists(path):
            with open(path, encoding='utf-8') as f:
                items = json.load(f).get('items') or {}
            for k, v in items.items():
                if k.isdigit() and v and v[0] and v[1]:
                    out.best[(int(k), None)] = (v[0], v[1])
                    out.rolls.setdefault(int(k), []).append((None, (v[0], v[1])))
        return out

    def __len__(self):
        return len(self.best)

    def of(self, iid, bonus=None):
        """(gold, day) of an item (or its roll with that bonus ID), or None without a scan."""
        got = self.best.get((iid, bonus))
        return (got[0] / 10000, day(got[1])) if got else None

    def any_roll(self, iid, skip=None):
        """(gold, day) of the cheapest roll of an item we saw lately (within ROLL_DAYS of the newest scan of
        it), or None. skip is a roll (bonus ID) to leave out, the one the list ranks."""
        seen = [v for b, v in self.rolls.get(iid, []) if skip is None or b != skip]
        if not seen:
            return None
        newest = max(t for _, t in seen)
        c, t = min((v for v in seen if v[1] >= newest - ROLL_DAYS * 86400), key=lambda v: (v[0], -v[1]))
        return c / 10000, day(t)

    def named(self, name):
        """(gold, day, id, name) of an item by its name, or None. Of several items with the name, the one
        scanned last."""
        best = None
        for iid in self.names.get(name, ()):
            got = self.best.get((iid, None))
            if got and (best is None or got[1] > best[1][1]):
                best = (iid, got)
        return (best[1][0] / 10000, day(best[1][1]), best[0], name) if best else None

    def recipe(self, name):
        """(gold, day, id, name) of the recipe that teaches an item or enchant ("Pattern: <name>",
        "Formula: <name>" and so on), or None."""
        for w in RECIPE_WORDS:
            got = self.named(f'{w}: {name}')
            if got:
                return got
        return None

    def price_at(self, part, m, e, slot):
        """(gold, day, id, item name) for the price `m` in a note's part, or None when we can't tell what it
        prices or have no scan of it. e is the list entry, slot True for gear and False for an enchant."""
        pre, post = part[:m.start()], part[m.end():]
        name = e.get('name') or ''
        own = None
        # "On AH ~296g", or "~296g" in the caveat: the entry itself.
        if slot and pre in ('', 'On AH ') and post == '':
            if e.get('suffix'):
                # A random suffix roll has a price only with the game's bonus ID for it (bis.py has it).
                own = self.of(e['id'], e['bonus']) if e.get('bonus') else None
            else:
                own = self.of(e['id'])
            return own and (*own, e['id'], name)
        if slot and pre == 'other suffixes on AH ' and post == '':
            own = self.any_roll(e['id'], e.get('bonus'))
            return own and (*own, e['id'], name)
        # "pattern on AH ~91g", "plans ~20g", "Formula on AH ~351g": the entry's recipe.
        if RECIPE.match(pre) and post == '':
            return self.recipe(name)
        # "Libram ~0.5g" on an Arcanum: its Libram.
        if pre == 'Libram ' and post == '' and name.startswith('Arcanum of '):
            return self.named('Libram of ' + name[len('Arcanum of '):])
        # An item named right before the price: "Sewing Machine on AH ~14g", "Cord of Elements (BoE ~6g)",
        # "Pristine Black Diamond ~15g on AH", "Azerothian Diamond (~1g) + Pristine Black Diamond (~15g on AH)".
        # Not "or ~9g at Mokvar after" or "~25g mats", which aren't an item's price.
        if not re.match(r'^( on AH)?\)?($| \+ )', post):
            return None
        n = re.sub(r'\s*(?:on AH|\(BoE|\()?\s*$', '', pre)
        n = re.split(r' \+ |\(|, |: ', n)[-1].strip()
        return self.named(n) if n else None

    def fix(self, text, e, slot=True, where=''):
        """A note (or its caveat or detail) with each price we can name and have a scan of replaced by the
        newest scan's. e is its list entry, slot True for gear and False for an enchant. Prices of other
        things (a vendor's, a quest's, a bag of mats) stay."""
        if not text or '~' not in text:
            return text
        out = []
        for part in text.split(' · '):
            new, last = '', 0
            for m in PRICE.finditer(part):
                got = self.price_at(part, m, e, slot)
                if not got:
                    continue
                g, d, iid, iname = got
                txt = fmt_g(g)
                new += part[last:m.start()] + f'~{txt}g'
                last = m.end()
                old = float(m.group(1))
                if float(txt) != old:
                    self.changes.append((where or name_of(e), iname, iid, old, float(txt), d))
            out.append(new + part[last:])
        return ' · '.join(out)

    def fix_entry(self, e, slot=True, where=''):
        """A copy of a list entry with its note, caveat and detail fixed."""
        e = dict(e)
        for k in ('note', 'caveat', 'detail'):
            if e.get(k):
                e[k] = self.fix(e[k], e, slot, where)
        return e

    def fix_list(self, lst, where=''):
        """A BiS list (a .bis.json's data) with every gear and enchant note fixed, in place."""
        for sec, slot in (('slots', True), ('enchants', False)):
            for s, entries in (lst.get(sec) or {}).items():
                lst[sec][s] = [self.fix_entry(e, slot, where) for e in entries]
        return lst

    def summary(self):
        """{(item name, id, old gold, new gold, scan day): notes} over every change so far."""
        seen = {}
        for _, n, iid, old, new, d in self.changes:
            k = (n, iid, old, new, d)
            seen[k] = seen.get(k, 0) + 1
        return seen

    def report(self, log=print):
        """One line per price change: "Sewing Machine (279945): ~14g to ~12g (scan 2026-12-30, 3 notes)"."""
        for (n, iid, old, new, d), c in sorted(self.summary().items()):
            log(f'{n} ({iid}): ~{fmt_g(old)}g to ~{fmt_g(new)}g (scan {d}, {c} note{"" if c == 1 else "s"})')


def name_of(e):
    return e.get('name') or str(e.get('id', ''))

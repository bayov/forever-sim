"""What an enchant or armor kit costs to have made: its reagents at the newest auction prices.

The reagents are BayovCore's (bayovui/addons/BayovCore/ProfessionsData/forever.lua, from the client), by the
spell that makes it. An enchant's row shows their total and its tooltip each one. Where the recipe comes from, and
its price, is only for the tooltip: whoever makes it for us has it already (user, 2027-01-01)."""
import os
import re

from bispage import ahprice

DATA = 'bayovui/addons/BayovCore/ProfessionsData/forever.lua'
# [spell] = { 320, 360, 1, 2, 1, 0, 1, { reagent, count, ... }, "name", ...
RECIPE = re.compile(r'^\s*\[(\d+)\] = \{ [-\d, ]+, \{ ([\d, ]+) \}, "', re.M)
HAND_PRICE = re.compile(r'~[\d.]+g mats')  # a hand-typed total in a note, which ours takes the place of


def read_reagents(text):
    """{spell: [(reagent item, count)]} of every recipe in ProfessionsData."""
    out = {}
    for m in RECIPE.finditer(text):
        n = [int(x) for x in m.group(2).split(',')]
        out[int(m.group(1))] = list(zip(n[::2], n[1::2]))
    return out


class Mats:
    def __init__(self, reagents, prices, name_of):
        """prices is an ahprice.Prices or None, name_of gives an item's name by ID."""
        self.reagents, self.prices, self.name_of = reagents, prices, name_of

    @classmethod
    def load(cls, ctx):
        path = ctx.wow_path(DATA)
        text = open(path, encoding='utf-8').read() if os.path.exists(path) else ''
        return cls(read_reagents(text), ctx.prices, lambda i: ctx.item(i)['name'])

    def parts(self, spell):
        """[(item name, count, gold each or None without a scan)] of what `spell` takes."""
        out = []
        for iid, n in self.reagents.get(spell) or []:
            got = self.prices.of(iid) if self.prices is not None else None
            out.append((self.name_of(iid), n, got and got[0]))
        return out

    def total(self, spell):
        """"Reagents ~44g", with what has no price named after it ("Reagents ~157g + 1 Blood of Heroes"), or ''."""
        parts = self.parts(spell)
        priced = [n * g for _, n, g in parts if g is not None]
        if not priced:
            return ''
        return ' + '.join([f'Reagents ~{ahprice.fmt_g(sum(priced))}g'] + [f'{n} {name}' for name, n, g in parts if g is None])

    def lines(self, spell):
        """One line per reagent: "4 Large Brilliant Shard · ~2g each"."""
        return [f'{n} {name}' + ('' if g is None else f' · ~{ahprice.fmt_g(g)}g' + (' each' if n > 1 else ''))
                for name, n, g in self.parts(spell)]

    def row_note(self, spell, note):
        """An enchant's note for its row: the reagents instead of where its recipe comes from. One we know no source of
        keeps saying so, and one that isn't made from reagents (an Arcanum) keeps its note."""
        if spell not in self.reagents:
            return note
        return ' · '.join(x for x in [self.total(spell)] + [p for p in note.split(' · ') if p == 'No known source'] if x)

    def tip_note(self, spell, note):
        """The note for its tooltip, without a hand-typed mats total."""
        if spell not in self.reagents:
            return note
        return ' · '.join(p for p in note.split(' · ') if not HAND_PRICE.search(p))

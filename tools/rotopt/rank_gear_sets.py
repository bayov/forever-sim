#!/usr/bin/env python3
"""The PvP rank gear as sets for online_bis.py, to see where it beats our lists without ranking
every slot again (user, 2027-01-02: rank gear counts).

  python3 tools/rotopt/rank_gear_sets.py --out /tmp/rank_gear.json
  python3 tools/rotopt/online_bis.py run --phase 1 --input /tmp/rank_gear.json --work <folder> --specs arms,fury

For each list, each armor family its class can wear and its faction can buy gives the whole epic set,
the whole blue set and every pair of blue pieces, since two of them already give the set's attack
power, spell power or healing. The slots a set leaves out keep our picks. online_bis.py also scores
each item alone. The pieces, factions and classes are item_pool.json's.
"""
import argparse, collections, itertools, json, os, re

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
SET_SLOTS = ("head", "shoulder", "chest", "hands", "legs", "feet")
WEAPON_SLOTS = {"onehand": ("mainhand", "offhand"), "twohand": ("mainhand",), "mainhand": ("mainhand",), "offhand": ("offhand",), "ranged": ("ranged",)}


def rank_gear():
    pool = json.load(open(os.path.join(ROOT, "tools/rotopt/item_pool.json")))["items"]
    return [r for r in pool if any(s["kind"] == "pvp rank" for s in r["sources"])]


def sets_for(key, cls, faction, rows):
    rows = [r for r in rows if r.get("faction") in (None, faction) and (not r.get("classes") or cls in [c.upper() for c in r["classes"]])]
    families = collections.defaultdict(lambda: collections.defaultdict(list))
    weapons, loose = collections.defaultdict(list), collections.defaultdict(list)
    for r in rows:
        if r["slot"] in WEAPON_SLOTS:
            for slot in WEAPON_SLOTS[r["slot"]]:
                weapons[slot].append(r)
        elif r.get("classes") and r["name"].startswith("Premier "):
            material = re.sub(r"^Premier (?:.+'s )?", "", r["name"]).split()[0]
            families[material][r["quality"]].append(r)
        else:
            loose[r["slot"]].append(r)
    out = []

    def add(variant, slots):
        out.append({"spec": key, "source": "PvP rank gear", "url": "", "date": "2027-01-02", "variant": variant,
                    "faction": faction, "slots": slots, "notes": ""})

    def by_slot(items):
        slots = collections.defaultdict(list)
        for r in items:
            slots[r["slot"]].append(r["id"])
        return dict(slots)

    for material, tiers in sorted(families.items()):
        for quality, items in sorted(tiers.items()):
            add(f"{material} {quality} set", by_slot(items))
        blue = [r for r in tiers.get("Rare", []) if r["slot"] in SET_SLOTS]
        for a, b in itertools.combinations(blue, 2):
            if a["slot"] != b["slot"]:
                add(f"{material}: {a['slot']} and {b['slot']}", by_slot([a, b]))
    for slot, items in sorted(loose.items()):
        add(f"other {slot}", {slot: [r["id"] for r in items]})
    for slot, items in sorted(weapons.items()):
        add(f"{slot} weapons", {slot: [r["id"] for r in items]})
    return out


def main():
    p = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    p.add_argument("--phase", type=int, default=1)
    p.add_argument("--out", required=True)
    args = p.parse_args()
    import online_bis
    specs = json.load(open(os.path.join(ROOT, "tools/rotopt/phase0_specs.json")))["specs"]
    rows, sets = rank_gear(), []
    for key, spec in specs.items():
        seen = set()
        for faction in (None, "Alliance", "Horde"):
            path = os.path.join(ROOT, online_bis.list_path(key, spec, args.phase, faction))
            if os.path.exists(path):
                doc = json.load(open(path))
                if doc["faction"] not in seen:
                    seen.add(doc["faction"])
                    sets += sets_for(key, doc["class"].upper(), doc["faction"], rows)
    json.dump({"meta": {"made": "2027-01-02", "about": "PvP rank gear, from rank_gear_sets.py"}, "sets": sets}, open(args.out, "w"), indent=1)
    print(len(sets), "sets for", len({s["spec"] for s in sets}), "specs")
    for key, n in sorted(collections.Counter(s["spec"] for s in sets).items()):
        print(" ", key, n)


if __name__ == "__main__":
    main()

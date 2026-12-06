#!/usr/bin/env python3
"""Merge the Forever BiS guide research into tools/rotopt/bis_guides.json.

Reads orchestration/round_notes_2026-11-11/gear_pick_1206/guides/*.json (one file per class plus
wowhead.json; format in that folder's files) and writes {"<spec key>": [item ids]} for the scored
pre-filter, which shortlists every guide item. Names the researchers left without an id are
resolved here when the miss is mechanical: a weapon type appended to the name ("Persuader Mace")
or a random suffix ("Master's Cloak of Magic" -> Master's Cloak, the pool expands its suffixes).
Whatever still has no id is listed in guides/unresolved.json for the pool check.
"""
import glob, json, os, re, sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
GUIDES = os.path.join(ROOT, "orchestration/round_notes_2026-11-11/gear_pick_1206/guides")
TYPE_WORDS = {"axe", "mace", "sword", "dagger", "shield", "staff", "polearm", "bow", "gun",
              "crossbow", "wand", "fist", "idol", "totem", "libram", "relic", "thrown"}


def main():
    items = json.load(open(os.path.join(ROOT, "assets/database/db.json")))["items"]
    by_name = {}
    for it in items:
        by_name.setdefault(it["name"].lower(), []).append(it)

    def resolve(name):
        cands = by_name.get(name.lower())
        if not cands:
            words = name.split()
            if len(words) > 1 and words[-1].lower() in TYPE_WORDS:
                cands = by_name.get(" ".join(words[:-1]).lower())
        if not cands:
            m = re.match(r"(.+?) of (the )?[A-Z][\w' ]+$", name)
            if m:
                cands = by_name.get(m.group(1).lower())
        if not cands:
            return None
        cands = sorted(cands, key=lambda it: (it.get("requiredLevel", 0) <= 60, it.get("requiredLevel", 0), it["id"]))
        return cands[-1]["id"]

    out, unresolved = {}, []
    for path in sorted(glob.glob(os.path.join(GUIDES, "*.json"))):
        if os.path.basename(path) == "unresolved.json":
            continue
        data = json.load(open(path))
        for spec, slots in (data.get("specs") or {}).items():
            ids = out.setdefault(spec, set())
            for slot, opts in slots.items():
                for o in opts:
                    iid = o.get("id") or resolve(o.get("name", ""))
                    if iid:
                        ids.add(int(iid))
                    else:
                        unresolved.append({"spec": spec, "slot": slot, "name": o.get("name"),
                                           "guide": o.get("guide"), "file": os.path.basename(path)})
    res = {k: sorted(v) for k, v in sorted(out.items())}
    json.dump(res, open(os.path.join(ROOT, "tools/rotopt/bis_guides.json"), "w"), indent=1)
    json.dump(unresolved, open(os.path.join(GUIDES, "unresolved.json"), "w"), indent=1)
    print(f"{len(res)} specs, {sum(map(len, res.values()))} spec-item pairs, {len(unresolved)} unresolved")
    for u in unresolved:
        print("  unresolved:", u["spec"], u["slot"], u["name"])


if __name__ == "__main__":
    sys.exit(main())

"""How a tank list is scored: rotopt's tank flags and the bosses' fight lengths.

A list of a bench spec (tools/rotopt/phase0_specs.json, "bench") isn't scored in DPS on one fight length. A
tank's score is its preset's tank score, the mean over the tank report's bosses, each at its own length and
healing (tools/tankscore, docs/tank_sim.md). The preset is the spec's row in phase0_specs.json, and the
bosses are tankheal.py's BOSSES, so neither is written down here. The scale is tankscore's too: every number
rotopt prints already has it.
"""
import json
import os
import re

from bispage.core import REPO

SPECS = os.path.join(REPO, 'tools', 'rotopt', 'phase0_specs.json')
TANKHEAL = os.path.join(REPO, 'tools', 'dps_report', 'tankheal.py')


def row(ctx):
    """The list's row in phase0_specs.json when it's a bench spec's, or None for a DPS list."""
    r = json.load(open(SPECS))['specs'].get(ctx.list.get('spec') or '')
    return r if r and r.get('bench') else None


def bosses():
    """The bench's boss files, relative to the repo (tankheal.py's BOSSES)."""
    m = re.search(r'^BOSSES = \[(.*?)\]', open(TANKHEAL).read(), re.M | re.S)
    return [f'tools/encounters/{b}.json' for b in re.findall(r"'(\w+)'", m.group(1))]


def flags(ctx):
    """rotopt's scoring flags for the list, or None for a DPS list. The bosses set the fight lengths, and a
    tank's uses are simmed as they come."""
    r = row(ctx)
    if r is None:
        return None
    if r['bench'] != 'tank':
        raise SystemExit(f'{ctx.list["spec"]}: no swap sims for a "{r["bench"]}" bench list yet (bispage/bench.py)')
    return ['-use-dur', '0', '-tank', r['tankPreset'], '-tank-encounter', ','.join(bosses())]


def lengths(ctx):
    """The fight lengths in seconds the list is scored on: each boss's, or the list's one length."""
    if row(ctx) is None:
        return [ctx.dur]
    return [json.load(open(os.path.join(REPO, b)))['encounter']['duration'] for b in bosses()]


def inputs(ctx):
    """What a step's sims depend on beyond a DPS list's inputs."""
    f = flags(ctx)
    return [*f, *(os.path.join(REPO, b) for b in bosses())] if f else []

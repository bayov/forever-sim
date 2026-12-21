"""Write the Restoration druid's shipped presets from the generator: tools/healbench/req/druid_restoration*.json and
ui/restoration_druid/apls/{tank,raid}_healer.apl.json, the rotation from druid_restoration_apl.py with the knobs in
variants.DRUID_SHIPPED.

    python3 -I orchestration/tools/healers/druid_restoration_ship.py [tank|raid ...] [KNOB=VALUE ...]

Run from the repo root. KNOB=VALUE may only be one of the knobs every preset takes (variants.py: cons_KEY, stopcast,
race, talents, enchant_mh), which the request then keeps; a rotation knob belongs in DRUID_SHIPPED, so that
`variants.py check` holds.
"""
import json, os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import variants  # noqa: E402

PRESET = {'tank': ('druid_restoration', 'tank_healer'), 'raid': ('druid_restoration_raid', 'raid_healer')}


def main(argv):
    roles = [a for a in argv if a in PRESET] or list(PRESET)
    extra = [a for a in argv if a not in PRESET]
    for a in extra:
        key = a.split('=', 1)[0]
        if not (key in variants.GENERIC or key.startswith('cons_') or key.startswith('enchant_')):
            raise SystemExit('%s is a rotation knob: put it in variants.DRUID_SHIPPED' % a)
    for role in roles:
        preset, apl = PRESET[role]
        req = variants.request(preset, extra)
        open(variants.REQ % preset, 'w').write(variants.text(req))
        rot = variants.player(req)['rotation']
        open('ui/restoration_druid/apls/%s.apl.json' % apl, 'w').write(json.dumps(rot, indent=1))
        print('wrote %s and the %s APL' % (variants.REQ % preset, apl))


if __name__ == '__main__':
    main(sys.argv[1:])

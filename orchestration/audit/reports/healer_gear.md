# healer_gear pass 30, master 86100bc47

Changed since aae89c250: priest_holy and priest_discipline gear sets, their requests, phase0_specs.json (priest rows).

| spec | list score | changes | requests wear set | other-faction sets |
|---|---|---|---|---|
| priest_holy | 150.64 (f68f1d4f9cd5) | wand Lunar Wand of the Channeler (15283, suffix) to Ritssyn's Wand of Bad Mojo (22408); back enchant 1888 to 884 | yes (tank and raid) | none (Alliance-only Human list) |
| priest_discipline | 134.24 | chest enchant 1254966 to 1891 | yes (tank; no raid role) | none |

phase0_check: no item exclusions or synthetic items for any healer row. Score flags (list vs Healing bench tgz): priest_holy -4.0%, druid -3.7%, shaman -3.1%, paladin -2.4%. The bench tgz predates the lists, so likely stale; tracked under healer_gear-20261126-1 (evidence added).
Effects: no new unmodelled effect (22408 is a plain wand, also worn by mage lists). Not simmed (sims: false).
Result: quiet.

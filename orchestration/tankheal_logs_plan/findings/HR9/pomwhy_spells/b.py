import csv,sys
D='/root/.cache/wow-data/wago/1.60.1.71346/'
import os
D=os.path.expanduser('~/.cache/wow-data/wago/1.60.1.71346/')
def rows(f):
    return list(csv.DictReader(open(D+f+'.csv')))
names={r['ID']:r['Name_lang'] for r in rows('SpellName')}
ids=sys.argv[1:]
for f in ['SpellMisc','SpellCategories','SpellLevels','SpellEffect','SpellClassOptions','SpellLabel','SpellAuraOptions']:
    R=[r for r in rows(f) if r['SpellID'] in ids]
    for r in R:
        sid=r['SpellID']
        print(f,sid,names.get(sid),{k:v for k,v in r.items() if v not in('0','0.0','') and k not in('ID','SpellID')})

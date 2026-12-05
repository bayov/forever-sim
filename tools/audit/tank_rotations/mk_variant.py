# usage: python3 mk_variant.py A.json B.json variant  (run from the repo root; variants: nogate, nogate_lac, lacref_<t>, barkskin_<t>, gate_bear, gate_hstrike, sof, sor, consmana_<f>)
import json,sys,copy
src,out,v=sys.argv[1:4]
a=json.load(open(src)); r=a['raid']['parties'][0]['players'][0]['rotation']; pl=r['priorityList']
def sid(it): return it['action'].get('castSpell',{}).get('spellId',{}).get('spellId')
def idxs(s): return [i for i,it in enumerate(pl) if sid(it)==s]
mt=json.load(open('tools/tankbench/req/druid_bear_max_threat.json'))['raid']['parties'][0]['players'][0]['rotation']['priorityList']
GATE=[it for it in mt if sid(it)==1238070][0]['action']['condition']
def addgate(i):
    c=pl[i]['action'].get('condition'); pl[i]['action']['condition']={'and':{'vals':[c,GATE]}} if c else copy.deepcopy(GATE)
def swap(o,n):
    s=json.dumps(a).replace('"spellId": %d'%o,'"spellId": %d'%n); return json.loads(s)
if v=='nogate':
    for i in idxs(1238070)+idxs(1235827):
        c=pl[i]['action']['condition']
        if c==GATE: del pl[i]['action']['condition']
        else: pl[i]['action']['condition']=[x for x in c['and']['vals'] if x!=GATE][0]
elif v=='nogate_lac':
    for i in idxs(1235827):
        c=pl[i]['action']['condition']
        if c==GATE: del pl[i]['action']['condition']
        else: pl[i]['action']['condition']=[x for x in c['and']['vals'] if x!=GATE][0]
elif v.startswith('lacref_'):
    s=json.dumps(pl[idxs(1235827)[0]]); assert '"14s"' in s; pl[idxs(1235827)[0]]=json.loads(s.replace('"14s"','"%s"'%v.split('_')[1]))
elif v.startswith('barkskin_'):
    pl.insert(idxs(1235827)[-1],{'action':{'castSpell':{'spellId':{'spellId':22812}},'condition':{'cmp':{'lhs':{'currentTime':{}},'op':'OpGt','rhs':{'const':{'val':v.split('_')[1]}}}}}})
elif v=='gate_bear':
    for i in idxs(1238070)+idxs(1235827): addgate(i)
elif v=='gate_hstrike':
    for i in idxs(10333): addgate(i)
elif v=='sof': a=swap(20293,20423)
elif v=='sor': a=swap(20423,20293)
elif v.startswith('consmana_'):
    pl[idxs(20924)[0]]['action']['condition']={'cmp':{'lhs':{'currentManaPercent':{}},'op':'OpGe','rhs':{'const':{'val':v.split('_')[1]}}}}
else: raise SystemExit('unknown '+v)
json.dump(a,open(out,'w'))

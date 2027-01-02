#!/usr/bin/env python3
"""tank_fairness: summarize bench.sh output. usage: summary.py <dir> [--tsv]
Score at the setup the request's name has (else balanced), on the goals its class uses (tools/rotopt/phase0_specs.json)."""
import glob,os,re,sys
# a request's setup, and tankbench's column of it (tankscore.Setups)
W={'max_threat':'Max threat','balanced':'Balanced','max_survival':'Max survival','max_dps':'Max DPS'}
def table(f):
    """tankbench's rows by column name: the columns move when it gains one."""
    rows = [[x.strip() for x in l.strip().strip('|').split('|')] for l in open(f) if l.startswith('| ')]
    return [dict(zip(rows[0], r)) for r in rows[1:]] if rows else []
def num(s):
    m=re.match(r'\s*(-?[\d.]+)(?:\s*±\s*([\d.]+))?',s); return (float(m.group(1)),float(m.group(2)) if m.group(2) else 0) if m else (None,None)
d=sys.argv[1]; rows={}
for f in sorted(glob.glob(d+'/*__*.txt')):
    req,boss=os.path.basename(f)[:-4].split('__')
    c=next(iter(table(f)),None)
    if not c: continue
    k=next((k for k in W if k in req),'balanced'); i=W[k]
    sc,er=num(c[i]); rows.setdefault(req,{})[boss]=dict(score=sc,err=er,tps=num(c['TPS'])[0],dtps=num(c['DTPS'])[0],hn=num(c['Healing needed'])[0])
tsv='--tsv' in sys.argv
print(('request\tboss\tscore\tscore_err\ttps\tdtps\thealing_needed') if tsv else '%-34s %9s %6s %7s %6s %7s'%('request','score','±','tps','dtps','heal'))
for req,bb in rows.items():
    for b,r in bb.items():
        if tsv: print('\t'.join([req,b]+[str(r[x]) for x in('score','err','tps','dtps','hn')]))
    n=len(bb); m={x:sum(r[x] for r in bb.values() if r[x] is not None)/n for x in('score','tps','dtps','hn')}
    e=(sum(r['err']**2 for r in bb.values())**.5)/n
    if tsv: print('\t'.join([req,'scoring_mean','%.1f'%m['score'],'%.1f'%e,'%.1f'%m['tps'],'%.1f'%m['dtps'],'%.1f'%m['hn']]))
    else: print('%-34s %9.1f %6.1f %7.1f %6.1f %7.1f  (%d bosses)'%(req,m['score'],e,m['tps'],m['dtps'],m['hn'],n))

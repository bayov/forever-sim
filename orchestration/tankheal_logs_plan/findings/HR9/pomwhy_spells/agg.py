import sys,collections,json
agg=collections.defaultdict(lambda:[0,0])
for line in sys.stdin:
    try:
        t,rest=line.split('  ',1)
        f=rest.strip().split(',')
        ev=f[0]
        if ev in('SPELL_HEAL','SPELL_PERIODIC_HEAL'):
            crit=f[-1]=='1'
        else:
            crit=f[-4]=='1'
        if not f[1].startswith('Player'): continue
        k=(ev,f[2].strip('"'),f[9],f[10].strip('"'))
        a=agg[k];a[0]+=1;a[1]+=crit
    except Exception as e: pass
json.dump([list(k)+v for k,v in agg.items()],open('agg.json','w'))

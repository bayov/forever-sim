import json,collections,math
a=json.load(open('agg.json'))
# per caster per kind totals
kind=lambda ev:'H' if 'HEAL' in ev else 'D'
tot=collections.defaultdict(lambda:[0,0])
for ev,c,sid,nm,n,k in a:
    if ev=='SPELL_PERIODIC_HEAL' or ev=='SPELL_PERIODIC_DAMAGE': continue
    t=tot[(c,kind(ev))];t[0]+=n;t[1]+=k
sp=collections.defaultdict(lambda:[0,0,0.0,collections.Counter()])
for ev,c,sid,nm,n,k in a:
    if ev.startswith('SPELL_PERIODIC'): continue
    T=tot[(c,kind(ev))];rn=T[0]-n;rk=T[1]-k
    if rn<60: continue
    s=sp[(kind(ev),sid,nm)];s[0]+=n;s[1]+=k;s[2]+=n*rk/rn;s[3][c]+=n
rows=[]
for (kd,sid,nm),(n,k,e,cs) in sp.items():
    if n<150: continue
    p=k/n;ex=e/n;se=math.sqrt(max(ex*(1-ex),1e-9)/n)
    rows.append((p-ex,kd,sid,nm,n,p,ex,(p-ex)/se,len(cs)))
rows.sort(reverse=True)
print('top gaps');
for r in rows[:35]: print('%+.1f %s %s %-28s n=%d crit=%.1f ref=%.1f z=%.1f casters=%d'%(r[0]*100,r[1],r[2],r[3],r[4],r[5]*100,r[6]*100,r[7],r[8]))
print('13xxxxx');
for r in rows:
    if len(r[2])==7 and r[2].startswith('13') : print('%+.1f %s %s %-28s n=%d crit=%.1f ref=%.1f z=%.1f casters=%d'%(r[0]*100,r[1],r[2],r[3],r[4],r[5]*100,r[6]*100,r[7],r[8]))
print('bottom')
for r in rows[-8:]: print('%+.1f %s %s %-28s n=%d crit=%.1f ref=%.1f z=%.1f'%(r[0]*100,r[1],r[2],r[3],r[4],r[5]*100,r[6]*100,r[7]))

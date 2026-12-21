import lzma,glob,pickle,collections
files=sorted(glob.glob('/home/user/wow-combat-logs/forever/*.txt.xz'))
cur={};cnt=collections.defaultdict(int);WS=collections.defaultdict(int)
res=collections.defaultdict(lambda:[0,0]);names=collections.Counter()
for f in files:
  WS.clear()
  for line in lzma.open(f,'rt',errors='replace'):
    if 'COMBATANT_INFO' in line[:60]:
      g=line.split('COMBATANT_INFO,',1)[1].split(',',1)[0]
      if g.startswith('Player'): cnt[g]+=1;cur[g]=(g,cnt[g])
      continue
    if 'Weakened Soul' in line and 'AURA' in line:
      p=line.split(',');ev=p[0].split('  ')[1]
      if ev in('SPELL_AURA_APPLIED','SPELL_AURA_REFRESH'): WS[p[5]]=1;names[p[10]]+=1
      elif ev=='SPELL_AURA_REMOVED': WS[p[5]]=0
      continue
    if '  SPELL_HEAL,' not in line[:50]: continue
    p=line.rstrip('\n').split(',');g=p[1]
    if g not in cur: continue
    q=[p[0].split('  ')[0],p[0].split('  ')[1]]+p[1:]
    res[(cur[g],q[11].strip('"'),WS[q[6]])][0]+=1
    res[(cur[g],q[11].strip('"'),WS[q[6]])][1]+=(q[-1]=='1')
pickle.dump(dict(res),open('ws.pkl','wb'));print(names)

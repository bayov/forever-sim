import lzma,glob,re,pickle,collections
files=sorted(glob.glob('/home/user/wow-combat-logs/forever/*.txt.xz'))
segs=pickle.load(open('segs.pkl','rb'))
cur={};cnt=collections.defaultdict(int);IF={}
res=collections.defaultdict(lambda:[0,0])  # (guid,k,spell,ifup,self)->[n,c]
for f in files:
  for line in lzma.open(f,'rt',errors='replace'):
    if 'COMBATANT_INFO' in line[:60]:
      g=line.split('COMBATANT_INFO,',1)[1].split(',',1)[0]
      if g.startswith('Player'):
        cnt[g]+=1;cur[g]=(g,cnt[g])
      continue
    if 'Inner Focus' in line and 'AURA' in line:
      p=line.split(',')
      if 'SPELL_AURA_APPLIED' in p[0]: IF[p[1]]=1
      elif 'SPELL_AURA_REMOVED' in p[0]: IF[p[1]]=0
      continue
    if '  SPELL_HEAL,' not in line[:50] and '  SPELL_PERIODIC_HEAL,' not in line[:50]: continue
    p=line.rstrip('\n').split(',')
    g=p[1]
    if g not in cur: continue
    if '  SPELL_HEAL' not in p[0]: continue
    sp=p[10].strip('"') if False else None
    q=[p[0].split('  ')[0],p[0].split('  ')[1]]+p[1:]
    name=q[11].strip('"');sid=q[10]
    key=(cur[g],name,IF.get(g,0),q[2]==q[6])
    res[key][0]+=1;res[key][1]+=(q[-1]=='1')
pickle.dump(dict(res),open('spells.pkl','wb'))
print(len(res))

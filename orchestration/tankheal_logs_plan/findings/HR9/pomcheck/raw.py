import lzma,glob,sys,json,collections,re
POM={'1313379','1313381'}
res=collections.defaultdict(lambda:[0,0])  # key (date,priest,cls)->[n,crit]
aur={}
files=sorted(glob.glob('/home/user/wow-combat-logs/forever/*.txt.xz'))
pomspell=collections.Counter()
for f in files:
  for line in lzma.open(f,'rt',errors='replace'):
    if 'Inner Focus' in line and 'AURA' in line:
      p=line.split(',')
      if 'SPELL_AURA_APPLIED' in p[0]: aur[p[1]]=1
      elif 'SPELL_AURA_REMOVED' in p[0]: aur[p[1]]=0
      continue
    if '  SPELL_HEAL,' not in line[:50] and '  SPELL_PERIODIC_HEAL,' not in line[:50]: continue
    p=line.rstrip('\n').split(',')
    ev=p[0].split('  ')[1]
    p[0]=p[0].split('  ')[0]
    p=[p[0],ev]+p[1:]
    d=p[0].split(' ')[0]
    if p[10] in POM: cls='pom'
    elif ev=='SPELL_HEAL': cls='direct'
    else: cls='renew' if p[11]=='"Renew"' else 'othertick'
    pomspell[(p[10],p[11])]+=1 if cls=='pom' else 0
    crit=p[-1]=='1'
    res[(d,p[2],cls,aur.get(p[2],0))][0]+=1
    res[(d,p[2],cls,aur.get(p[2],0))][1]+=crit
json.dump([[list(k),v] for k,v in res.items()],open('raw.json','w'))
print(len(files),len(res))

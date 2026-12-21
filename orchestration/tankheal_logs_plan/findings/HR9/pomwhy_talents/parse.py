import lzma,glob,re,json,collections,pickle
POM={'1313379','1313381'}
files=sorted(glob.glob('/home/user/wow-combat-logs/forever/*.txt.xz'))
info={}   # guid -> current segment key
segs={}   # (guid,k)-> dict
cnt=collections.defaultdict(int)
tre=re.compile(r'\((\d+),(\d+),(\d+)\)')
for f in files:
  for line in lzma.open(f,'rt',errors='replace'):
    if 'COMBATANT_INFO' in line[:60]:
      head,rest=line.split('COMBATANT_INFO,',1)
      d=head.split(' ')[0]
      i=rest.index('[');j=rest.index(']')
      pre=rest[:i].split(',')
      guid=pre[0]
      if not guid.startswith('Player'): continue
      tal=[(int(a),int(b),int(c)) for a,b,c in tre.findall(rest[i:j+1])]
      k=cnt[guid]=cnt[guid]+1
      rest2=rest[j+1:]
      items=re.findall(r'\((\d+),(\d+),',rest2)
      segs[(guid,k)]=dict(date=d,file=f,pre=pre,tal=tal,items=[int(a) for a,b in items],pom=[0,0],direct=[0,0],renew=[0,0],ifpom=[0,0])
      info[guid]=(guid,k)
      continue
    if '  SPELL_HEAL,' not in line[:50] and '  SPELL_PERIODIC_HEAL,' not in line[:50]: continue
    p=line.rstrip('\n').split(',')
    ev=p[0].split('  ')[1]
    guid=p[1]
    if guid not in info: continue
    sp=p[9] if len(p)>9 else ''
    # same layout as raw.py after reshuffle: p10 spellid
    q=[p[0].split('  ')[0],ev]+p[1:]
    sid=q[10]
    if sid in POM: c='pom'
    elif ev=='SPELL_HEAL': c='direct'
    elif q[11]=='"Renew"': c='renew'
    else: continue
    s=segs[info[guid]]
    s[c][0]+=1; s[c][1]+= (q[-1]=='1')
pickle.dump(segs,open('segs.pkl','wb'))
print(len(segs))

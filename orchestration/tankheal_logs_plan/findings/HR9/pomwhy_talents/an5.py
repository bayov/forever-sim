import pickle,collections,math
pri=pickle.load(open('pri.pkl','rb'))
key=lambda s:tuple(sorted((k,v) for k,v in s['t'].items() if k in ('Holy Specialization','Twin Disciplines','Divine Fury','Spiritual Guidance','Inner Focus','Holy Reach','Improved Renew','Holy Binding','Searing Light','Mental Agility','Twilight Focus','Spirit Tap','Wand Specialization','Penance','Holy Nova','Soul Warding','Improved Power Word: Shield','Silent Resolve','Mental Strength','Improved Healing','Meditation')))
by=collections.defaultdict(lambda:[0,0,0,0,set()])
for s in pri:
    k=(s['pre'][0][-6:],key(s))
    v=by[k];v[0]+=s['pom'][0];v[1]+=s['pom'][1];v[2]+=s['ref'][0];v[3]+=s['ref'][1];v[4].add(str(s['dt']))
allk=sorted(by.items(),key=lambda x:(x[0][0],-x[1][0]))
allkeys=sorted({t for k,_ in allk for t,_ in k[1]})
print(allkeys)
for (g,k),v in allk:
    if v[0]<40: continue
    d=dict(k)
    print(g,v[0],'%.1f'%(100*v[1]/v[0]),'ref','%.1f'%(100*v[3]/v[2]),'gap','%+.1f'%(100*(v[1]/v[0]-v[3]/v[2])),' '.join('%s%d'%(t[:6],d.get(t,0)) for t in ('Holy Specialization','Holy Reach','Improved Renew','Holy Binding','Mental Agility','Twilight Focus','Searing Light','Spirit Tap','Penance','Holy Nova','Soul Warding','Improved Power Word: Shield','Silent Resolve')),min(v[4]))

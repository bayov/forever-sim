import pickle,collections,math
segs=pickle.load(open('segs.pkl','rb'));names=pickle.load(open('names.pkl','rb'))
nm={e:v[1] for (n,e),v in names.items()}
import datetime
def dkey(d):
    m,dd,y=map(int,d.split('/'));return datetime.date(y,m,dd)
pri=[]
for k,s in segs.items():
    if s['pom'][0]==0: continue
    t={nm.get(e,e):r for n,e,r in s['tal']}
    s['t']=t; s['crit']=int(s['pre'][10]); s['dt']=dkey(s['date'])
    s['ref']=[s['direct'][0]+s['renew'][0],s['direct'][1]+s['renew'][1]]
    pri.append(s)
def rate(g):
    pn=sum(s['pom'][0] for s in g);pc=sum(s['pom'][1] for s in g)
    rn=sum(s['ref'][0] for s in g);rc=sum(s['ref'][1] for s in g)
    if not pn or not rn: return None
    p=pc/pn;r=rc/rn
    se=math.sqrt(p*(1-p)/pn+r*(1-r)/rn)
    return pn,round(100*p,1),rn,round(100*r,1),round(100*(p-r),1),round(196*se/100*100,1) if False else round(196*se,1)
print('ALL',rate(pri))
tal=['Holy Specialization','Twin Disciplines','Divine Fury','Spiritual Guidance','Inner Focus','Holy Reach','Improved Renew','Spiritual Healing','Improved Healing','Inspiration','Twilight Focus','Mental Agility','Mental Strength','Meditation','Litany of Light','Holy Binding','Holy Nova','Improved Power Word: Shield','Soul Warding','Silent Resolve','Searing Light','Spirit Tap','Wand Specialization','Penance','Spirit of Redemption']
for T in tal:
    print('==',T)
    for r in range(0,6):
        g=[s for s in pri if s['t'].get(T,0)==r]
        x=rate(g)
        if x: print('  rank',r,'segs',len(g),'pom_n,pom%,ref_n,ref%,gap,±',x)
# date windows
import datetime as D
for name,a,b in (('Nov8-30',D.date(2026,11,1),D.date(2026,11,30)),('Dec1-9',D.date(2026,12,1),D.date(2026,12,9)),('Dec10-12',D.date(2026,12,10),D.date(2026,12,12))):
    print(name,rate([s for s in pri if a<=s['dt']<=b]))
pickle.dump(pri,open('pri.pkl','wb'))

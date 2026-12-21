import pickle,collections,math
segs=pickle.load(open('segs.pkl','rb'));names=pickle.load(open('names.pkl','rb'))
pri=[(k,s) for k,s in segs.items() if s['pom'][0]>0]
print(len(pri))
for k,s in pri[:8]:
    print(s['date'],s['pre'][1:16],s['pom'],s['direct'],s['renew'])

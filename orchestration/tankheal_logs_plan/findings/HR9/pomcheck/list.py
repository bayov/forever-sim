import sys,json,datetime; sys.path.insert(0,'/home/user/forever-sim/tools/warcraftlogs')
import wcl; wcl.SITE='forever'; wcl.BUDGET=20
t0=int(datetime.datetime(2026,12,17,tzinfo=datetime.timezone.utc).timestamp()*1000)
t1=int(datetime.datetime(2026,12,22,tzinfo=datetime.timezone.utc).timestamp()*1000)
out=[]
for page in (1,2,3):
    d=wcl.query('''query($s:Float,$e:Float,$p:Int){reportData{reports(zoneID:3002,startTime:$s,endTime:$e,limit:50,page:$p){has_more_pages data{code startTime endTime title guild{name}}}}}''',{'s':t0,'e':t1,'p':page},ttl=86400)
    r=d['reportData']['reports']; out+=r['data']
    if not r['has_more_pages']: break
print(len(out)); json.dump(out,open('reports.json','w'))
import collections
c=collections.Counter(datetime.datetime.utcfromtimestamp(x['startTime']/1000).strftime('%m-%d') for x in out); print(c)
print(wcl.summary())

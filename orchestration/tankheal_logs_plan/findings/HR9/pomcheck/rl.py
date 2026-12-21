import sys; sys.path.insert(0,'/home/user/forever-sim/tools/warcraftlogs')
import wcl; wcl.SITE='forever'; wcl.BUDGET=150
print(wcl._post('{ rateLimitData { limitPerHour pointsSpentThisHour pointsResetIn } }',{}))

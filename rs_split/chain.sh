set -e
export PATH=$PATH:$HOME/go/bin GOFLAGS=-p=4
cd /home/user/forever-sim
from=/tmp/claude-0/s/391135392592/scratchpad/rs/start.bis.json
n=0
for slots in trinket,finger head,neck,shoulder,back,chest wrist,hands,waist,legs,feet mainhand,offhand,ranged; do
	n=$((n+1))
	out=/tmp/claude-0/s/391135392592/scratchpad/rs/r$n.bis.json
	if [ ! -f /tmp/claude-0/s/391135392592/scratchpad/rs/r$n.done ]; then
		echo "== group $n $slots $(date +%T)"
		PHASE=1 RANK_ONLY=1 SPEC=shaman_restoration FROM=$from OUT=$out SLOTS=$slots ALLOW_UNLISTED=1 tools/rotopt/bis_phase0.sh
		touch /tmp/claude-0/s/391135392592/scratchpad/rs/r$n.done
	fi
	from=$out
done

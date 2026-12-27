#!/bin/sh
# One headless Chrome screenshot of each tab of a built page:
#   sh tools/bis_page/screenshot.sh OUT_DIR SHOTS_DIR [tab ...]
# Serves OUT_DIR over http (so tips.json and icons.css load like on the artifact), opens each tab by
# clicking its button and saves SHOTS_DIR/<tab>.png at 1200px wide.
set -e
OUT=$(cd "$1" && pwd); SHOTS=$2; shift 2
mkdir -p "$SHOTS"; SHOTS=$(cd "$SHOTS" && pwd)
TABS=${*:-$(grep -o 'id="tab-[a-z0-9_]*"' "$OUT/index.html" | sed 's/id="tab-//;s/"//')}
PORT=${PORT:-8765}
python3 -m http.server "$PORT" --bind 127.0.0.1 --directory "$OUT" >/dev/null 2>&1 &
SRV=$!
trap 'kill $SRV' EXIT
sleep 1
for t in $TABS; do
  sed "s#</body>#<script>window.addEventListener('load',function(){document.getElementById('tab-$t').click()})</script></body>#" "$OUT/index.html" > "$OUT/_shot.html"
  timeout 90 google-chrome --headless=new --disable-gpu --no-sandbox --hide-scrollbars --force-device-scale-factor=1 \
    --window-size=1200,1600 --virtual-time-budget=8000 --screenshot="$SHOTS/$t.png" "http://127.0.0.1:$PORT/_shot.html" >/dev/null 2>&1
  echo "$SHOTS/$t.png"
done
rm -f "$OUT/_shot.html"

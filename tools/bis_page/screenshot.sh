#!/bin/sh
# One headless Chrome screenshot of each tab of a built page:
#   sh tools/bis_page/screenshot.sh OUT_DIR SHOTS_DIR [tab ...]
# Serves OUT_DIR over http (so tips.json and icons.css load like on the artifact), opens each tab by
# clicking its button and saves SHOTS_DIR/<tab>.png at 1200px wide.
# Optional: WIDTH (window width), NAME (file name instead of the tab id, for one tab) and SHOT_JS
# (script run after the tab opens, e.g. clicks on toggles: "document.querySelector('.bseg [data-v=bis]').click()").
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
  N=${NAME:-$t}
  { cat "$OUT/index.html"; echo "<script>window.addEventListener('load',function(){document.getElementById('tab-$t').click();${SHOT_JS:-}})</script>"; } > "$OUT/_shot.html"
  # Headless Chrome won't make a window narrower than about 500px, so a narrow page goes in an iframe.
  W=${WIDTH:-1200}; URL="http://127.0.0.1:$PORT/_shot.html"
  if [ "$W" -lt 600 ]; then
    echo "<body style='margin:0'><iframe src='_shot.html' style='border:0;width:${W}px;height:1600px'></iframe></body>" > "$OUT/_frame.html"
    URL="http://127.0.0.1:$PORT/_frame.html"; W=600
  fi
  timeout 90 google-chrome --headless=new --disable-gpu --no-sandbox --hide-scrollbars --force-device-scale-factor=1 \
    --window-size=$W,1600 --virtual-time-budget=8000 --screenshot="$SHOTS/$N.png" "$URL" >/dev/null 2>&1
  echo "$SHOTS/$N.png"
done
rm -f "$OUT/_shot.html" "$OUT/_frame.html"

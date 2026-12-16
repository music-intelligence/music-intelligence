#!/usr/bin/env bash
# Render the link preview, app icons, logo kit and social banners into web/static.
set -euo pipefail
cd "$(dirname "$0")"
CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
"$CHROME" --headless=new --disable-gpu --hide-scrollbars --allow-file-access-from-files \
	--window-size=1200,630 --virtual-time-budget=2000 --screenshot="$PWD/../static/og.png" "file://$PWD/og.html" 2>/dev/null
for s in 180 192 512; do rsvg-convert -w $s -h $s icon.svg -o "../static/icon-$s.png"; done
mv ../static/icon-180.png ../static/apple-touch-icon.png
uv run --script logos.py
python3 banners.py
echo "rendered og.png, apple-touch-icon.png, icon-192.png, icon-512.png and branding/"

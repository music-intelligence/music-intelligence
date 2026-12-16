#!/usr/bin/env bash
# Renders the brand images into web/static: the link-preview image, the app icons and the logo kit.
set -euo pipefail
cd "$(dirname "$0")"
CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
"$CHROME" --headless=new --disable-gpu --hide-scrollbars --allow-file-access-from-files \
	--window-size=1200,630 --virtual-time-budget=2000 --screenshot="$PWD/../static/og.png" "file://$PWD/og.html" 2>/dev/null
for s in 180 192 512; do rsvg-convert -w $s -h $s icon.svg -o "../static/icon-$s.png"; done
mv ../static/icon-180.png ../static/apple-touch-icon.png
uv run --script logos.py
echo "rendered og.png, apple-touch-icon.png, icon-192.png, icon-512.png and branding/"

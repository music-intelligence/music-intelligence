"""Render social banners after logos.py. The horizontal SVG contains the outlined type."""

import json
import subprocess
import xml.etree.ElementTree as ET
from pathlib import Path

brand = Path(__file__).resolve().parent
output = brand.parent / 'static' / 'branding'
themes = json.loads((brand / 'palette.json').read_text())
banners = json.loads((brand / 'banners.json').read_text())


def profile_wave(t):
    # The upper centre stays open for the wordmark, the lower left for avatars.
    return (f'M -40 {45 + 330*t} C 158 {-62 + 505*t} 337 {710 - 655*t} 594 {412 + 85*t}'
            f' S 1130 {398 + 410*t} 1310 {320 + 49*t} S 1560 {-150 + 550*t} 1680 {500 - 48*t}')


def server_wave(t):
    # Discord overlays the server name at the top. Keep the artwork below it.
    return (f'M -60 {322 - 244*t} C 174 {532 - 375*t} 255 {40 + 330*t} 422 {180 + 200*t}'
            f' S 649 {-140 + 550*t} 804 {206 + 90*t} S 1057 {540 - 550*t} 1236 {303 - 130*t}'
            f' S 1440 {410 - 222*t} 1600 {110 + 360*t}')


def banner(theme, width, height, server):
    colors = themes[theme]
    glow, highlight, blue = (
        ('#102765', '#93DDFF', '#225DFF') if theme == 'dark' else ('#D3E2FF', '#629DFF', '#153DA8')
    )
    background = colors['background']
    stops = [blue, highlight, colors['signal'], highlight, blue]
    gradient = ''.join(f'<stop offset="{i / 4}" stop-color="{color}"/>' for i, color in enumerate(stops))
    wave = server_wave if server else profile_wave
    lines = ''.join(f'<path d="{wave(i / 48)}"/>' for i in range(49))

    # Both profiles share a 1500 × 500 design. Centre-crop the sides for Discord.
    if server:
        view = '0 0 1500 843.75'
        art = f'<g transform="translate(0 38) scale(1 1.55)">{lines}</g>'
        glow_y = 455
        logo = ''
    else:
        span = 500 * width / height
        view = f'{(1500 - span) / 2} 0 {span} 500'
        art = lines
        glow_y = 540
        logo = ET.parse(output / f'music-intelligence-horizontal-{theme}-transparent.svg').getroot()
        logo.attrib.update(x='318', y='76', width='912', height='228')
        logo = ET.tostring(logo, encoding='unicode')

    return f"""<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="{view}">
      <defs>
        <linearGradient id="wave" x1="0" x2="1" y1=".9" y2=".1">{gradient}</linearGradient>
        <radialGradient id="glow"><stop stop-color="{glow}"/><stop offset="1" stop-color="{background}"/></radialGradient>
      </defs>
      <rect x="0" y="0" width="1500" height="844" fill="{background}"/>
      <ellipse cx="800" cy="{glow_y}" rx="1120" ry="{'590' if server else '355'}" fill="url(#glow)"/>
      <g fill="none" stroke="url(#wave)" stroke-width="1.7">{art}</g>
      {logo}
    </svg>"""


for item in banners:
    for theme in themes:
        svg = banner(theme, item['width'], item['height'], item['id'] == 'discord-server')
        target = output / f"music-intelligence-{item['id']}-{theme}.png"
        subprocess.run(['rsvg-convert', '-o', target], input=svg.encode(), check=True)

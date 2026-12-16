# /// script
# requires-python = ">=3.10"
# dependencies = ["fonttools[woff]==4.69.1", "uharfbuzz==0.57.0"]
# ///
"""Run with uv run --script logos.py after installing the web dependencies."""

import json
import subprocess
import xml.etree.ElementTree as ET
from io import BytesIO
from pathlib import Path
from zipfile import ZipFile, ZipInfo

import uharfbuzz as hb
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont

brand = Path(__file__).resolve().parent
output = brand.parent / 'static' / 'branding'
output.mkdir(exist_ok=True)
ns = {'svg': 'http://www.w3.org/2000/svg'}
ET.register_namespace('', ns['svg'])
themes = json.loads((brand / 'palette.json').read_text())


def lettering():
    """Shape the sidebar label with kerning, then outline it so SVGs need no fonts."""
    fonts = brand.parent / 'node_modules/@fontsource-variable/inter-tight/files'
    font = TTFont(fonts / 'inter-tight-latin-wght-normal.woff2')
    instantiateVariableFont(font, {'wght': 700}, inplace=True)
    font.flavor = None
    data = BytesIO()
    font.save(data)
    face = hb.Face(data.getvalue())
    text = hb.Buffer()
    text.add_str('Music Intelligence')
    text.guess_segment_properties()
    hb.shape(hb.Font(face), text)

    # .brand in +layout.svelte uses 1.05rem type and -0.02em tracking.
    size = 16 * 1.05
    scale = size / face.upem
    glyphs = font.getGlyphSet()
    pen = SVGPathPen(glyphs, ntos=lambda n: str(round(n, 4)))
    x = 0
    for glyph, pos in zip(text.glyph_infos, text.glyph_positions):
        offset = (x + pos.x_offset * scale, -pos.y_offset * scale)
        glyphs[font.getGlyphName(glyph.codepoint)].draw(TransformPen(pen, (scale, 0, 0, -scale, *offset)))
        x += pos.x_advance * scale - 0.02 * size
    return pen.getCommands()


def logo_svg(colors, transparent, wordmark=None):
    logo = ET.parse(brand / 'icon.svg').getroot()
    rect = logo.find('svg:rect', ns)
    if transparent:
        logo.remove(rect)
    else:
        rect.attrib.pop('rx')
        rect.set('fill', colors['background'])
    logo.find('.//svg:path', ns).set('stroke', colors['ink'])
    logo.find('.//svg:circle', ns).set('fill', colors['signal'])

    if wordmark:
        # 11px margins around the 170×26 sidebar logo. Text starts after the
        # 26px symbol and 10px gap, with its baseline 19px below the top.
        logo.set('viewBox', '0 0 192 48')
        logo.set('width', '2048')
        logo.set('height', '512')
        rect.set('width', '192')
        rect.set('height', '48')
        logo.find('svg:g', ns).set('transform', 'translate(11 11) scale(.26)')
        ET.SubElement(logo, 'path', transform='translate(47 30)', fill=colors['ink'], d=wordmark)
    else:
        logo.set('width', '1024')
        logo.set('height', '1024')

    ET.indent(logo, space='\t')
    return ET.tostring(logo) + b'\n'


wordmark = lettering()
with ZipFile(output / 'music-intelligence-logos.zip', 'w') as bundle:
    for prefix, text in [('', None), ('horizontal-', wordmark)]:
        for theme, colors in themes.items():
            for surface in ('solid', 'transparent'):
                asset = output / f'music-intelligence-{prefix}{theme}-{surface}.svg'
                asset.write_bytes(logo_svg(colors, surface == 'transparent', text))
                png = asset.with_suffix('.png')
                subprocess.run(['rsvg-convert', asset, '-o', png], check=True)
                for file in (asset, png):
                    # Stable timestamps keep identical renders byte-for-byte identical.
                    bundle.writestr(ZipInfo(file.name), file.read_bytes())

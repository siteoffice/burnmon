# Cuts the single PNG files of the Herdr mod "station" out of the Kenney Space Kit
# atlas that BurnMon Dev ships (CC0, www.kenney.nl). Run from this folder:
#   python cut_station_sprites.py
# Reads ../../cmd/burnmon-dev/station/station_atlas.js (built by build_atlas.py) and, for
# the one tile the atlas lacks (the crystal plant), kits/space-kit/Isometric. Writes one
# PNG per sprite and state into ../../herdr-app/mods/station/sprites/. The bubble and the
# monitor glow are not Kenney tiles: they are drawn here as small pixel art. Needs Pillow.
# LF on every OS, pure ASCII.
import base64, io, json, os
from PIL import Image, ImageDraw

HERE = os.path.dirname(os.path.abspath(__file__))
ATLAS = os.path.join(HERE, '..', '..', 'cmd', 'burnmon-dev', 'station', 'station_atlas.js')
KIT = os.path.join(HERE, 'kits', 'space-kit', 'Isometric')
OUT = os.path.join(HERE, '..', '..', 'herdr-app', 'mods', 'station', 'sprites')

src = open(ATLAS, encoding='utf8').read()
png = src[src.index("png: '") + 6:]
png = png[:png.index("'")].split(',', 1)[1]
sheet = Image.open(io.BytesIO(base64.b64decode(png))).convert('RGBA')
amap, _ = json.JSONDecoder().raw_decode(src[src.index('map: ') + 5:])


def tile(name):
    x, y, w, h = amap[name][:4]
    return sheet.crop((x, y, x + w, y + h))


def dim(im, keep=0.55):
    # the idle look: grey and see-through, so the desk reads as resting
    g = im.convert('LA').convert('RGBA')
    a = g.getchannel('A').point(lambda v: int(v * keep))
    g.putalpha(a)
    return g


def bubble():
    # a 24 by 24 red speech bubble (red is "needs you" in Herdr) with a light question
    # mark, 1 px dark edge
    im = Image.new('RGBA', (24, 24), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    edge, fill, ink = (92, 16, 16, 255), (224, 52, 52, 255), (255, 236, 236, 255)
    d.ellipse((1, 1, 22, 19), fill=fill, outline=edge)
    d.polygon([(7, 17), (6, 23), (13, 18)], fill=fill, outline=edge)
    d.line([(7, 17), (13, 18)], fill=fill)
    q = ['..XXXX..', '.XX..XX.', '.XX..XX.', '....XX..', '...XX...', '...XX...', '........', '...XX...']
    for j, row in enumerate(q):
        for i, c in enumerate(row):
            if c == 'X':
                d.point((8 + i, 5 + j), fill=ink)
    return im


def glow():
    # a 24 by 24 soft mint glow for the monitor, brightest at the centre
    im = Image.new('RGBA', (24, 24), (0, 0, 0, 0))
    px = im.load()
    for y in range(24):
        for x in range(24):
            r = (((x - 11.5) ** 2 + (y - 11.5) ** 2) ** 0.5) / 11.5
            if r < 1:
                px[x, y] = (120, 230, 190, int(150 * (1 - r) ** 2))
    return im


def crop_box(im):
    return im.crop(im.getbbox())


def plant():
    im = Image.open(os.path.join(KIT, 'rock_crystals_SE.png')).convert('RGBA')
    im = crop_box(im)
    s = 40.0 / im.height
    return im.resize((max(1, round(im.width * s)), 40), Image.LANCZOS)


SPRITES = {
    'desk': tile('desk_computerCorner_SE'),
    'agent_working_1': tile('astronautA_S'),
    'agent_working_2': tile('astronautA_SE'),
    'agent_idle': dim(tile('astronautB_S')),
    'bubble': bubble(),
    'monitor_glow': glow(),
    'floor': tile('platform_center_SE'),
    'plant': plant(),
}

os.makedirs(OUT, exist_ok=True)
for name, im in SPRITES.items():
    im.save(os.path.join(OUT, name + '.png'), optimize=True)
    print(name, im.size)

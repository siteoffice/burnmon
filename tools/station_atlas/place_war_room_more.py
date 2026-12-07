# More parts of the war room place (night run NR, turn NR.15, step P.3, repairs by the review of NR.14): the
# pixel font for text that is part of a picture, the varied screen wall (whole panels, strips of eight tiles),
# the bay with its ferns and its emblem baked in, the new floor things (work table, stools, rail, supply
# boxes, easel, emergency lamp, mouse) and the zone patch that groups a cluster of landmarks. Own drawings,
# no pack, nothing downloaded. Needs Pillow. LF, pure ASCII.
import random
from PIL import Image, ImageDraw
import place_art as A
import place_war_room_art as W
from place_art import canvas, hexc, INK, WHITE, GREY, GREY_D

T = 16
GLYPHS = {
    'A': '010101111101101', 'B': '110101110101110', 'C': '011100100100011', 'D': '110101101101110',
    'E': '111100110100111', 'F': '111100110100100', 'G': '011100101101011', 'H': '101101111101101',
    'I': '111010010010111', 'K': '101101110101101', 'L': '100100100100111', 'M': '101111111101101',
    'N': '110101101101101', 'Z': '111001010100111',
    'O': '010101101101010', 'P': '110101110100100', 'R': '110101110101101', 'S': '011100010001110',
    'T': '111010010010010', 'U': '101101101101111',
    '0': '111101101101111', '1': '010110010010111', '2': '110001010100111', '3': '110001010001110',
    '4': '101101111001001', '5': '111100110001110', '6': '011100111101111', '7': '111001010100100',
    '8': '111101111101111', '9': '111101111001110', ':': '000010000010000',
}


def text_w(s):
    return max(0, sum(2 if c == ' ' else (2 if c == ':' else 4) for c in s) - 1)


def pixtext(d, x, y, s, col):
    # 3 by 5 pixel letters, one pixel between them; a colon is one pixel wide
    for c in s.upper():
        if c == ' ':
            x += 2
            continue
        g = GLYPHS[c]
        for i, b in enumerate(g):
            if b == '1':
                d.point((x + i % 3, y + i // 3), fill=col)
        x += 2 if c == ':' else 4
    return x


# ---------------------------------------------------------------- the screen wall

PANELS = ['world map', 'uptime graph', 'clock UTC', 'clock local', 'clock prod', 'lamp panel']


def _frame(d, px, pw, h):
    d.rectangle([px + 1, 5, px + pw - 2, h - 7], fill=hexc('3a424e'), outline=hexc('14181e'))
    d.line([(px + 3, 6), (px + pw - 6, 6)], fill=hexc('5a6676'))


def _base(w, h):
    im, d = canvas(w, h)
    d.rectangle([0, 0, w - 1, h - 1], fill=hexc('2a303a'))
    d.rectangle([0, 0, w - 1, 4], fill=hexc('3a424e'))
    d.line([(0, 4), (w - 1, 4)], fill=hexc('14181e'))
    d.rectangle([0, h - 6, w - 1, h - 1], fill=W.STEEL)
    d.line([(0, h - 6), (w - 1, h - 6)], fill=W.STEEL_L)
    for x in range(6, w, 12):
        d.rectangle([x, h - 4, x + 3, h - 3], fill=W.STEEL_D)
    return im, d


def _map(d, px, pw, h, rnd):
    _frame(d, px, pw, h)
    x0, y0, x1, y1 = px + 4, 8, px + pw - 5, h - 10
    d.rectangle([x0, y0, x1, y1], fill=hexc('0e2038'))
    for gx in range(x0, x1, 12):
        d.line([(gx, y0), (gx, y1)], fill=hexc('16304e'))
    for gy in range(y0, y1, 8):
        d.line([(x0, gy), (x1, gy)], fill=hexc('16304e'))
    for (cx, cy, rx, ry) in ((0.2, 0.4, 0.14, 0.3), (0.5, 0.38, 0.12, 0.26), (0.62, 0.66, 0.08, 0.2), (0.82, 0.36, 0.14, 0.26)):
        a, b = x0 + cx * (x1 - x0), y0 + cy * (y1 - y0)
        d.ellipse([a - rx * (x1 - x0), b - ry * (y1 - y0), a + rx * (x1 - x0), b + ry * (y1 - y0)],
                  fill=hexc('1c5a46'), outline=hexc('2a7a5c'))
    for n in range(10):
        dx, dy = rnd.randrange(x0 + 3, x1 - 2), rnd.randrange(y0 + 3, y1 - 2)
        c = ['f5b841', 'ff6b6b', '5ae070', 'f5b841'][n % 4]
        d.rectangle([dx, dy, dx + 1, dy + 1], fill=hexc(c))
        if n % 4 == 0:
            d.ellipse([dx - 3, dy - 3, dx + 4, dy + 4], outline=hexc(c))


def _graph(d, px, pw, h, rnd):
    _frame(d, px, pw, h)
    x0, y0, x1, y1 = px + 4, 8, px + pw - 5, h - 10
    d.rectangle([x0, y0, x1, y1], fill=hexc('0a1a14'))
    for gy in range(y0 + 8, y1, 6):
        d.line([(x0, gy), (x1, gy)], fill=hexc('14382a'))
    pts = []
    for i in range(0, x1 - x0 + 1, 3):
        v = y0 + 16 + rnd.randrange(-2, 3)
        if 0.55 < i / float(x1 - x0) < 0.75:
            v = y1 - 3
        pts.append((x0 + i, v))
    d.line(pts, fill=hexc('5ae070'))
    pixtext(d, x0, y0 + 1, 'UPTIME', hexc('9ae0b0'))


def _clocks(d, px, pw, h):
    _frame(d, px, pw, h)
    x0, x1 = px + 4, px + pw - 5
    for i, (lab, tm, bad) in enumerate((('UTC', '09:14', False), ('LOCAL', '10:14', False), ('PROD', '99:99', True))):
        y = 8 + i * 10
        d.rectangle([x0, y, x1, y + 8], fill=hexc('2a0c10') if bad else hexc('10141c'))
        pixtext(d, x0 + 1, y + 2, lab, hexc('ff9a9a') if bad else hexc('9aa8ba'))
        pixtext(d, x1 - text_w(tm), y + 2, tm, hexc('ff6b6b') if bad else hexc('f5b841'))


def _lamps(d, px, pw, h):
    _frame(d, px, pw, h)
    x0, y0, x1, y1 = px + 4, 8, px + pw - 5, h - 10
    d.rectangle([x0, y0, x1, y1], fill=hexc('10141c'))
    cols = ['5ae070', '5ae070', 'f5b841', '5ae070', '5ae070', 'ff6b6b', '5ae070', '5ae070', '5ae070', 'f5b841']
    for i, yy in enumerate(range(y0 + 2, y1 - 1, 5)):
        d.rectangle([x0 + 2, yy, x0 + 4, yy + 2], fill=hexc(cols[i % len(cols)]))
        d.line([(x0 + 7, yy + 1), (x0 + 7 + 2 + (i * 5) % 4, yy + 1)], fill=hexc('7a8698'))


def wall_strip(night, tiles):
    """The screen wall as whole panels: a strip of eight tiles holds the world map (3), three clocks (3) and
    the uptime graph (2); a single tile is one lamp panel. No panel is ever cut."""
    w, h = tiles * T, W.WALL_T * T
    im, d = _base(w, h)
    rnd = random.Random(8)
    if tiles == 8:
        _map(d, 0, 3 * T, h, rnd)
        _clocks(d, 3 * T, 3 * T, h)
        _graph(d, 6 * T, 2 * T, h, rnd)
    else:
        _lamps(d, 0, T, h)
    return W.tint(im, (0.85, 0.80, 0.85), (6, 4, 8)) if night else im


# ---------------------------------------------------------------- bays with the ferns and the emblem baked in

def emblem(kind):
    im, d = canvas(8, 8)
    if kind == 'flame':
        d.polygon([(4, 0), (7, 4), (6, 7), (2, 7), (1, 4), (3, 3)], fill=hexc('f08a1c'))
        d.polygon([(4, 3), (6, 5), (5, 7), (3, 7), (2, 5)], fill=hexc('f5d841'))
    elif kind == 'spade':
        d.rectangle([3, 0, 4, 4], fill=hexc('8a6a44'))
        d.rectangle([2, 4, 5, 7], fill=hexc('c4ccd8'), outline=INK)
    else:
        d.ellipse([0, 0, 7, 7], fill=hexc('2a6aa0'), outline=INK)
        d.ellipse([2, 1, 5, 6], outline=hexc('9ae0ff'))
        d.line([(0, 3), (7, 3)], fill=hexc('9ae0ff'))
    return im


def tweak_ring(im, variant):
    # the coffee ring of the paper map moves with the bay: the variant keeps the three maps unlike
    return im


def bay_full(cw, ch, items, night, variant, seed):
    """The bay of the war room with its ferns and its emblem drawn in. Returns the image, the door x and the
    name board rect. Pixel text is part of the picture (the engine draws text only for landmarks)."""
    import place_war_room_bay as BAY
    im, dx, brd, _t = BAY.room(cw, ch, items, night, seed)
    fy = (ch - 1) * T
    pairs = 2 if cw > 12 else 1
    for img, x, y in ([(BAY.fern(True)[0], 8, fy - 33)] + ([(BAY.fern(False)[0], 130, (1 + W.WALL_T) * T + 14)] if pairs == 2 else [])):
        im.alpha_composite(W.tint(img, (0.62, 0.78, 0.60), (10, 6, 8)) if night else img, (x, y))
    em = emblem(variant)
    im.alpha_composite(W.tint(em, (0.62, 0.50, 0.50), (14, 4, 8)) if night else em, (4, T + 16))
    return im, dx, brd


# ---------------------------------------------------------------- new floor things

def mouse():
    # 14 by 9: the bunker mouse, grey, a big pink ear, a long curled tail, a dark eye
    im, d = canvas(14, 9)
    d.ellipse([3, 2, 11, 8], fill=A.hexc('a8aab0'), outline=A.INK)
    d.ellipse([8, 0, 11, 3], fill=A.hexc('f0a0b0'), outline=A.INK)
    d.point((11, 5), fill=A.INK)
    d.point((12, 6), fill=A.hexc('f08098'))
    d.line([(0, 6), (3, 6)], fill=A.hexc('d08a98'))
    d.line([(0, 4), (0, 6)], fill=A.hexc('d08a98'))
    return im


def work_table():
    # 3 by 2 tiles: a plain table with printouts, a mug and a keyboard (a place to work between the bays)
    im, d = canvas(48, 32)
    d.rectangle([1, 6, 46, 24], fill=hexc('6a7688'), outline=INK)
    d.rectangle([1, 6, 46, 9], fill=hexc('8a96a8'))
    d.rectangle([3, 25, 6, 31], fill=hexc('3a424e'))
    d.rectangle([41, 25, 44, 31], fill=hexc('3a424e'))
    for (x, y, c) in ((5, 10, 'e8e4d0'), (9, 12, 'dcd8c4'), (26, 11, 'e8e4d0')):
        d.rectangle([x, y, x + 9, y + 8], fill=hexc(c), outline=hexc('9a9a90'))
        d.line([(x + 2, y + 3), (x + 7, y + 3)], fill=GREY)
    d.rectangle([30, 14, 40, 18], fill=hexc('20262e'), outline=INK)
    d.rectangle([42, 12, 45, 16], fill=WHITE, outline=GREY_D)
    return im, []


def easel():
    # 3 by 2 tiles: a whiteboard on legs with a timeline drawn on it
    im, d = canvas(48, 32)
    d.rectangle([4, 1, 43, 21], fill=hexc('e8ecf4'), outline=INK)
    d.line([(8, 14), (38, 14)], fill=hexc('3a424e'))
    for x, c in ((10, 'ff6b6b'), (18, '5ae070'), (27, 'f5b841'), (35, 'ff6b6b')):
        d.rectangle([x, 11, x + 2, 16], fill=hexc(c))
    d.line([(8, 6), (24, 6)], fill=hexc('5a7aa8'))
    d.line([(8, 9), (18, 9)], fill=hexc('5a7aa8'))
    d.rectangle([8, 22, 11, 31], fill=hexc('4a5260'))
    d.rectangle([36, 22, 39, 31], fill=hexc('4a5260'))
    return im, []


def supply_boxes():
    # 2 by 2 tiles: grey supply boxes with a stripe, one lid off
    im, d = canvas(32, 32)
    d.ellipse([1, 24, 30, 31], fill=(0, 0, 0, 60))
    for (x, y, w, h) in ((2, 14, 14, 14), (15, 16, 14, 12), (7, 3, 14, 12)):
        d.rectangle([x, y, x + w, y + h], fill=hexc('6a7a68'), outline=INK)
        d.rectangle([x, y, x + w, y + 3], fill=hexc('8a9a88'))
        d.line([(x + 2, y + h - 3), (x + w - 2, y + h - 3)], fill=W.HAZ_Y)
    return im, []


def stool():
    # 1 by 1 tile: a round steel stool
    im, d = canvas(16, 16)
    d.ellipse([3, 12, 12, 15], fill=(0, 0, 0, 60))
    d.ellipse([2, 3, 13, 12], fill=hexc('5a6676'), outline=INK)
    d.ellipse([4, 4, 10, 8], fill=hexc('8a96a8'))
    return im


def rail(tiles_w):
    # a hazard rail, one tile high, tiles_w wide: posts and two bars (rings the map table)
    im, d = canvas(tiles_w * T, T)
    d.line([(0, 6), (tiles_w * T - 1, 6)], fill=W.HAZ_Y, width=2)
    d.line([(0, 10), (tiles_w * T - 1, 10)], fill=hexc('c4ccd8'))
    for x in range(0, tiles_w * T, T):
        d.rectangle([x + 6, 3, x + 8, 13], fill=hexc('4a5260'), outline=INK)
    return im


def emergency_lamp(on):
    # 1 by 2 tiles: a floor lamp with a red dome; on, the dome is bright and throws a pool (night)
    im, d = canvas(16, 32)
    d.ellipse([2, 27, 13, 31], fill=hexc('2a303a'), outline=INK)
    d.rectangle([7, 12, 8, 28], fill=hexc('5a6676'))
    d.ellipse([3, 2, 12, 13], fill=hexc('ff5a46') if on else hexc('7a1c1c'), outline=INK)
    d.ellipse([5, 4, 7, 6], fill=hexc('ffd0c0') if on else hexc('a02c2c'))
    return im


def zone_patch(w, h):
    # a painted zone on the concrete: a faint shade and dashed yellow lane markings along the two long edges
    # (groups a cluster of landmarks; no L corners, they read as selection boxes)
    im = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.rectangle([0, 0, w - 1, h - 1], fill=(20, 24, 32, 34))
    long_x = w >= h
    for off in (1, (h if long_x else w) - 2):
        for p in range(4, (w if long_x else h) - 8, 14):
            if long_x:
                d.line([(p, off), (p + 7, off)], fill=W.HAZ_Y)
            else:
                d.line([(off, p), (off, p + 7)], fill=W.HAZ_Y)
    return im

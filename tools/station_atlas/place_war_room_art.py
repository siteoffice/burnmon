# Parts of the war room place (night run NR, turn NR.13, step P.1, brief 5.2): ground, edges, operators,
# console desks, bays and wall things, all drawn at 1x on the 16 px tile grid for ZND, CC0. Own drawings,
# no pack, nothing downloaded. place_war_room.py composes them; the landmarks are in place_war_room_more.py.
# Functions that carry text return (image, texts) where texts is a list of (x, y, w, h, text, colour) in 1x
# pixels that the composer sets as real text after scaling. Needs Pillow. LF, pure ASCII.
import random
from PIL import Image, ImageDraw
import place_art as A
from place_art import canvas, hexc, INK, WHITE, GREY, GREY_D, GREY_L, GREEN, GREEN_D, GREEN_L, RED, YEL

T = 16
WALL_T = 3
ROOM_T = 9
SIGN, SIGN_INK = hexc('e8e4d0'), hexc('22262e')
AMBER, BLUE, RED_B = hexc('f5b841'), hexc('5aa9ff'), hexc('ff6b6b')
STEEL, STEEL_D, STEEL_L = hexc('4a5260'), hexc('2a303a'), hexc('7a8698')
HAZ_Y, HAZ_K = hexc('f0c020'), hexc('20242c')


def tint(im, f=(0.50, 0.26, 0.28), add=(26, 6, 8)):
    # the red emergency light of the night: every colour pulled towards dark red
    r, g, b, a = im.convert('RGBA').split()
    r = r.point(lambda v: min(255, int(v * f[0]) + add[0]))
    g = g.point(lambda v: min(255, int(v * f[1]) + add[1]))
    b = b.point(lambda v: min(255, int(v * f[2]) + add[2]))
    return Image.merge('RGBA', (r, g, b, a))


# ---------------------------------------------------------------- ground and lanes

def concrete(w, h, rnd):
    # sealed concrete in slabs of four tiles: a hair of tone between slabs, joints, a fine speckle
    im = Image.new('RGBA', (w, h), hexc('767c84'))
    d = ImageDraw.Draw(im)
    for sy in range(0, h, 4 * T):
        for sx in range(0, w, 4 * T):
            k = rnd.choice(['767c84', '7a8088', '727880', '787e86'])
            d.rectangle([sx, sy, sx + 4 * T - 1, sy + 4 * T - 1], fill=hexc(k))
    for x in range(0, w, 4 * T):
        d.line([(x, 0), (x, h - 1)], fill=hexc('585e68'))
    for y in range(0, h, 4 * T):
        d.line([(0, y), (w - 1, y)], fill=hexc('585e68'))
    for x in range(T, w, T):
        if x % (4 * T):
            d.line([(x, 0), (x, 1)], fill=hexc('6a7078'))
    for _ in range(w * h // 26):
        d.point((rnd.randrange(w), rnd.randrange(h)), fill=hexc(rnd.choice(['868c94', '666c74', '80868e'])))
    for _ in range(w * h // 900):
        x, y = rnd.randrange(w), rnd.randrange(h)
        d.ellipse([x, y, x + rnd.randrange(3, 7), y + rnd.randrange(2, 4)], fill=hexc('6c727a'))
    return im


def lane(side):
    # one 16 px tile of the corridor: darker, swept concrete with a yellow lane line on one edge
    im, d = canvas(T, T)
    d.rectangle([0, 0, 15, 15], fill=hexc('8a9098'))
    for k in range(0, 16, 4):
        d.line([(0, k), (15, k)], fill=hexc('848a92'))
    box = {'top': [0, 1, 15, 3], 'bottom': [0, 12, 15, 14], 'left': [1, 0, 3, 15], 'right': [12, 0, 14, 15]}[side]
    d.rectangle(box, fill=HAZ_Y)
    return im


def tray(vertical):
    # a cable tray in the floor: a steel grating over a channel with three cables, one tile
    im, d = canvas(T, T)
    d.rectangle([0, 3, 15, 12], fill=STEEL_D, outline=hexc('14181e'))
    for x in range(1, 15, 3):
        d.line([(x, 4), (x, 11)], fill=STEEL_L)
    d.line([(0, 5), (15, 5)], fill=hexc('e04a3c'))
    d.line([(0, 8), (15, 8)], fill=hexc('3c78c8'))
    d.line([(0, 10), (15, 10)], fill=hexc('2a2a30'))
    d.line([(0, 3), (15, 3)], fill=STEEL_L)
    return im.rotate(90) if vertical else im


def mat():
    # the hazard mat in front of the vault door: yellow and black diagonal stripes
    w = 8 * T
    im, d = canvas(w, 8)
    d.rectangle([0, 0, w - 1, 7], fill=HAZ_K, outline=hexc('14181e'))
    for x in range(-8, w, 8):
        d.polygon([(x, 7), (x + 4, 7), (x + 8, 0), (x + 4, 0)], fill=HAZ_Y)
    return im


# ---------------------------------------------------------------- edges: the screen wall, side walls, vault

def wall_top(night, tiles=40):
    """The screen wall, 3 tiles high and `tiles` wide: a world map with blinking dots, an uptime graph, three
    clocks "UTC", "local" and "prod" (the prod clock is wrong), an alert feed; steel frames. Returns (img, texts)."""
    w, h = tiles * T, WALL_T * T
    im, d = canvas(w, h)
    rnd = random.Random(8)
    d.rectangle([0, 0, w - 1, h - 1], fill=hexc('2a303a'))
    d.rectangle([0, 0, w - 1, 4], fill=hexc('3a424e'))
    d.line([(0, 4), (w - 1, 4)], fill=hexc('14181e'))
    d.rectangle([0, h - 6, w - 1, h - 1], fill=STEEL)
    d.line([(0, h - 6), (w - 1, h - 6)], fill=STEEL_L)
    for x in range(6, w, 12):
        d.rectangle([x, h - 4, x + 3, h - 3], fill=STEEL_D)
    plan = [('map', 8, ''), ('graph', 5, ''), ('clock', 3, 'UTC'), ('clock', 3, 'local'), ('clock', 3, 'prod'),
            ('feed', 5, '')]
    texts = []
    x = 0
    k = 0
    while x < tiles:
        kind, tw, label = plan[k % len(plan)]
        tw = min(tw, tiles - x)
        px, pw = x * T, tw * T
        d.rectangle([px + 1, 5, px + pw - 2, h - 7], fill=hexc('3a424e'), outline=hexc('14181e'))
        x0, y0, x1, y1 = px + 4, 8, px + pw - 5, h - 10
        if tw < 3:
            d.rectangle([x0, y0, x1, y1], fill=hexc('10141c'))
        elif kind == 'map':
            d.rectangle([x0, y0, x1, y1], fill=hexc('0e2038'))
            for gx in range(x0, x1, 12):
                d.line([(gx, y0), (gx, y1)], fill=hexc('16304e'))
            for gy in range(y0, y1, 8):
                d.line([(x0, gy), (x1, gy)], fill=hexc('16304e'))
            for (cx, cy, rx, ry) in ((0.2, 0.4, 0.14, 0.3), (0.34, 0.7, 0.07, 0.2), (0.52, 0.38, 0.1, 0.26),
                                     (0.6, 0.62, 0.07, 0.24), (0.76, 0.34, 0.16, 0.26), (0.88, 0.76, 0.05, 0.1)):
                cxx, cyy = x0 + cx * (x1 - x0), y0 + cy * (y1 - y0)
                d.ellipse([cxx - rx * (x1 - x0), cyy - ry * (y1 - y0), cxx + rx * (x1 - x0), cyy + ry * (y1 - y0)],
                          fill=hexc('1c5a46'), outline=hexc('2a7a5c'))
            for n in range(16):
                dx, dy = rnd.randrange(x0 + 3, x1 - 2), rnd.randrange(y0 + 3, y1 - 2)
                c = ['f5b841', 'ff6b6b', '5ae070', 'f5b841'][n % 4]
                d.rectangle([dx, dy, dx + 1, dy + 1], fill=hexc(c))
                if n % 5 == 0:
                    d.ellipse([dx - 3, dy - 3, dx + 4, dy + 4], outline=hexc(c))
        elif kind == 'graph':
            d.rectangle([x0, y0, x1, y1], fill=hexc('0a1a14'))
            for gy in range(y0 + 4, y1, 6):
                d.line([(x0, gy), (x1, gy)], fill=hexc('14382a'))
            pts, base = [], y0 + 8
            for i in range(0, x1 - x0, 4):
                v = base + (rnd.randrange(-2, 3))
                if x0 + i > x0 + (x1 - x0) * 0.6 and x0 + i < x0 + (x1 - x0) * 0.7:
                    v = y1 - 3
                pts.append((x0 + i, v))
            d.line(pts, fill=hexc('5ae070'))
            d.line([p for p in pts if p[1] > y1 - 6] or pts[:2], fill=hexc('ff6b6b'))
            texts.append((x0 + 1, y0 + 1, 24, 6, 'uptime', hexc('9ae0b0')))
        elif kind == 'clock':
            wrong = label == 'prod'
            d.rectangle([x0, y0, x1, y1], fill=hexc('2a0c10') if wrong else hexc('10141c'))
            texts.append((x0 + 1, y0 + 1, x1 - x0 - 2, 6, label, hexc('ff9a9a') if wrong else hexc('9aa8ba')))
            texts.append((x0 + 1, y0 + 10, x1 - x0 - 2, 8, '99:99' if wrong else ('09:14' if label == 'UTC' else '10:14'),
                          hexc('ff6b6b') if wrong else hexc('f5b841')))
        else:
            d.rectangle([x0, y0, x1, y1], fill=hexc('10141c'))
            for i, yy in enumerate(range(y0 + 2, y1 - 1, 4)):
                c = ['5ae070', 'f5b841', '5ae070', 'ff6b6b', '5ae070', 'f5b841'][i % 6]
                d.rectangle([x0 + 2, yy, x0 + 4, yy + 1], fill=hexc(c))
                d.line([(x0 + 7, yy), (x0 + 7 + 8 + (i * 7) % 28, yy)], fill=hexc('7a8698'))
        if kind != 'clock' or True:
            d.line([(px + 3, 6), (px + pw - 6, 6)], fill=hexc('5a6676'))
        x += tw
        k += 1
    if night:
        im2 = Image.new('RGBA', (w, h), (0, 0, 0, 0))
        im2.alpha_composite(tint(im, (0.85, 0.80, 0.85), (6, 4, 8)))
        im = im2
    return im, texts


def wall_side(night, tiles=1):
    w, h = T, tiles * T
    im, d = canvas(w, h)
    d.rectangle([0, 0, w - 1, h - 1], fill=hexc('4a5260'))
    d.line([(w - 1, 0), (w - 1, h - 1)], fill=hexc('7a8698'))
    d.line([(0, 0), (0, h - 1)], fill=hexc('2a303a'))
    for y in range(0, h, T):
        d.line([(0, y), (w - 1, y)], fill=hexc('3a424e'))
        d.rectangle([5, y + 6, 8, y + 9], fill=hexc('2a303a'))
    d.rectangle([w - 4, 0, w - 3, h - 1], fill=HAZ_Y if False else hexc('5a6676'))
    return tint(im) if night else im


def wall_bottom(night, tiles=1):
    w, h = tiles * T, T
    im, d = canvas(w, h)
    d.rectangle([0, 0, w - 1, h - 1], fill=hexc('4a5260'))
    d.line([(0, 0), (w - 1, 0)], fill=hexc('7a8698'))
    for x in range(0, w, 2 * T):
        d.line([(x, 1), (x, h - 1)], fill=hexc('3a424e'))
    for x in range(0, w, 8):
        d.polygon([(x, h - 1), (x + 4, h - 1), (x + 8, h - 5), (x + 4, h - 5)], fill=HAZ_Y)
    d.rectangle([0, h - 5, w - 1, h - 5], fill=HAZ_K)
    return tint(im) if night else im


def vault(state):
    """8 by 2 tiles, the round vault door in the bottom wall. open: the door swung back on its hinge, a dark
    way in with a warm light. shut: the round door closed, a wheel with spokes, three bolts."""
    w, h = 8 * T, 2 * T
    im, d = canvas(w, h)
    d.rectangle([0, 0, w - 1, h - 1], fill=hexc('4a5260'))
    d.rectangle([0, 0, w - 1, 3], fill=hexc('3a424e'))
    d.rectangle([0, h - 4, w - 1, h - 1], fill=HAZ_K)
    for x in range(0, w, 8):
        d.polygon([(x, h - 1), (x + 4, h - 1), (x + 8, h - 4), (x + 4, h - 4)], fill=HAZ_Y)
    cx, cy, r = w // 2, 15, 14
    d.ellipse([cx - r - 3, cy - r - 2, cx + r + 3, cy + r + 2], fill=hexc('2a303a'), outline=hexc('14181e'))
    if state == 'open':
        d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=hexc('1a0e0a'))
        d.ellipse([cx - r + 4, cy - 2, cx + r - 4, cy + r - 1], fill=hexc('c88a40'))
        d.ellipse([cx - r + 8, cy + 3, cx + r - 8, cy + r - 2], fill=hexc('f4d080'))
        d.rectangle([cx + r + 2, 3, cx + r + 8, h - 5], fill=hexc('8a94a4'), outline=INK)
        d.line([(cx + r + 4, 5), (cx + r + 4, h - 7)], fill=hexc('c4ccd8'))
    else:
        d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=hexc('8a94a4'), outline=INK)
        d.ellipse([cx - r + 3, cy - r + 3, cx + r - 3, cy + r - 3], outline=hexc('5a6676'))
        d.line([(cx - 9, cy), (cx + 9, cy)], fill=hexc('3a424e'), width=2)
        d.line([(cx, cy - 9), (cx, cy + 9)], fill=hexc('3a424e'), width=2)
        d.ellipse([cx - 3, cy - 3, cx + 3, cy + 3], fill=hexc('c4ccd8'), outline=INK)
        for (bx, by) in ((cx - 12, cy - 6), (cx + 11, cy - 6), (cx, cy + 12)):
            d.rectangle([bx, by, bx + 2, by + 2], fill=hexc('3a424e'))
    d.rectangle([4, 6, 11, 14], fill=hexc('14181e'), outline=hexc('7a8698'))
    d.point((7, 9), fill=hexc('f0c030'))
    d.point((7, 12), fill=hexc('5ae070'))
    return im


# ---------------------------------------------------------------- operators and consoles

HAIR = [hexc('1c1814'), hexc('5a3820'), hexc('c49848'), hexc('983c20')]
JUMPERS = [hexc('2c3c5c'), hexc('3c4a3a'), hexc('5a2c34'), hexc('4a4a54'), hexc('2c5a60'), hexc('6a5030'),
           hexc('3a3a6a'), hexc('2a2e36')]
TROUSERS, BOOTS = hexc('22262e'), hexc('14161a')


def look(i):
    return {'hair': i % 4, 'jumper': (i * 3) % 8, 'skin': (i * 3 + i // 4) % 4}


def operator(lk, pose, frame=0):
    """16 by 24. A headset with a mic, a jumper with a chest stripe. Poses: sit, wave, done, mug."""
    im, d = canvas(16, 24)
    sk, jm, hr = A.SKINS[lk['skin']], JUMPERS[lk['jumper']], HAIR[lk['hair']]
    standing = pose in ('wave', 'done')
    hy = -1 if pose == 'done' else 0
    d.rectangle([4, 1 + hy, 11, 4 + hy], fill=hr)
    d.rectangle([5, 5 + hy, 10, 9 + hy], fill=sk)
    d.rectangle([4, 4 + hy, 4, 7 + hy], fill=hr)
    d.rectangle([11, 4 + hy, 11, 7 + hy], fill=hr)
    d.point((6, 7 + hy), fill=INK)
    d.point((9, 7 + hy), fill=INK)
    d.line([(7, 9 + hy), (8, 9 + hy)], fill=hexc('8a4a3a'))
    d.line([(4, 1 + hy), (11, 1 + hy)], fill=hexc('9aa4b4'))
    d.rectangle([3, 4 + hy, 4, 7 + hy], fill=hexc('2a303a'), outline=hexc('9aa4b4'))
    d.rectangle([11, 4 + hy, 12, 7 + hy], fill=hexc('2a303a'), outline=hexc('9aa4b4'))
    d.line([(4, 8 + hy), (6, 10 + hy)], fill=hexc('9aa4b4'))
    d.point((6, 10 + hy), fill=hexc('f0f0f0'))
    d.rectangle([4, 10, 11, 16], fill=jm)
    d.line([(7, 10), (8, 10)], fill=sk)
    d.rectangle([4, 14, 11, 14], fill=hexc('c8c8c0'))
    d.rectangle([5, 11, 6, 11], fill=hexc('e8e8e0'))
    if standing:
        d.rectangle([5, 17, 7, 21], fill=TROUSERS)
        d.rectangle([8, 17, 10, 21], fill=TROUSERS)
        d.rectangle([5, 22, 7, 23], fill=BOOTS)
        d.rectangle([8, 22, 10, 23], fill=BOOTS)
    if pose == 'sit':
        ay = 13 + frame
        d.rectangle([2, ay, 3, ay + 3], fill=jm)
        d.rectangle([12, ay, 13, ay + 3], fill=jm)
        d.rectangle([2, ay + 4, 3, ay + 5], fill=sk)
        d.rectangle([12, ay + 4, 13, ay + 5], fill=sk)
    elif pose == 'mug':
        d.rectangle([2, 12, 3, 16], fill=jm)
        d.rectangle([12, 11, 13, 14], fill=jm)
        d.rectangle([12, 9, 14, 11], fill=sk)
        d.rectangle([13, 6, 15, 9], fill=WHITE, outline=GREY_D)
        d.rectangle([13, 7, 15, 7], fill=hexc('8a5a38'))
    elif pose == 'wave':
        d.rectangle([2, 11, 3, 16], fill=jm)
        d.rectangle([2, 17, 3, 18], fill=sk)
        ax = 12 + frame
        d.rectangle([11, 10, 13, 12], fill=jm)
        d.rectangle([ax, 4, ax + 1, 10], fill=sk)
        d.rectangle([ax - 1, 0, ax + 2, 3], fill=sk)
        d.point((ax, 0), fill=INK)
        d.point((ax + 1, 0), fill=INK)
    elif pose == 'done':
        d.rectangle([2, 11, 3, 16], fill=jm)
        d.rectangle([2, 17, 3, 18], fill=sk)
        d.rectangle([12, 12, 13, 15], fill=jm)
        d.rectangle([9, 9, 14, 19], fill=WHITE, outline=GREY_D)
        d.line([(9, 9), (14, 9)], fill=hexc('5ac070'))
        for yy in (12, 14, 16):
            d.line([(10, yy), (13, yy)], fill=GREY)
    return im


def boots_up():
    # 16 by 10: legs in dark trousers going down to two big boots with pale soles facing us, resting on the
    # console edge (the idle pose of the brief)
    im, d = canvas(16, 10)
    for x0 in (1, 9):
        d.rectangle([x0 + 1, 0, x0 + 4, 4], fill=TROUSERS, outline=INK)
        d.rectangle([x0, 4, x0 + 6, 9], fill=BOOTS, outline=INK)
        d.rectangle([x0 + 1, 7, x0 + 5, 8], fill=hexc('d4d8e0'))
        d.line([(x0 + 2, 5), (x0 + 4, 5)], fill=hexc('3a3e46'))
    return im


def console():
    # 32 by 18: a dark steel console desk, a keyboard slot, a row of switches on the front panel
    im, d = canvas(32, 18)
    d.rectangle([0, 0, 31, 7], fill=hexc('5a6676'))
    d.line([(0, 0), (31, 0)], fill=hexc('8a96a8'))
    d.line([(0, 7), (31, 7)], fill=hexc('3a424e'))
    d.rectangle([0, 8, 31, 17], fill=hexc('3a424e'), outline=hexc('14181e'))
    for i, c in enumerate(['f5b841', 'ff6b6b', '5ae070', 'f5b841', '5aa9ff', 'ff6b6b', '5ae070']):
        x = 3 + i * 4
        d.rectangle([x, 10, x + 1, 13], fill=hexc('14181e'))
        d.rectangle([x, 10 + (i % 2) * 2, x + 1, 11 + (i % 2) * 2], fill=hexc(c))
    d.line([(2, 15), (29, 15)], fill=hexc('2a303a'))
    d.rectangle([13, 2, 28, 4], fill=hexc('20262e'), outline=INK)
    return im


def screens(lit):
    """12 by 20, two screens on one stand. lit None: off (the desk with no agent); 0 or 1: two frames of a
    scrolling trace (working); 'red': an alert page (needs you); 'blue': a finished page (done); 'dim': a
    low screen saver (idle)."""
    im, d = canvas(12, 20)
    for y0 in (0, 10):
        d.rectangle([0, y0, 11, y0 + 8], fill=hexc('2a303a'), outline=INK)
        if lit is None:
            d.rectangle([1, y0 + 1, 10, y0 + 7], fill=hexc('0c0e12'))
            d.line([(2, y0 + 6), (4, y0 + 2)], fill=hexc('3c4654'))
            d.point((9, y0 + 7), fill=hexc('a02c2c'))
        elif lit == 'red':
            d.rectangle([1, y0 + 1, 10, y0 + 7], fill=hexc('5a1410'))
            d.rectangle([4, y0 + 2, 7, y0 + 5], fill=hexc('ff6b6b'))
            d.point((5, y0 + 6), fill=hexc('ff6b6b'))
            d.line([(5, y0 + 3), (5, y0 + 4)], fill=hexc('5a1410'))
        elif lit == 'blue':
            d.rectangle([1, y0 + 1, 10, y0 + 7], fill=hexc('1c3c78'))
            d.line([(3, y0 + 4), (5, y0 + 6)], fill=hexc('e8f4ff'))
            d.line([(5, y0 + 6), (9, y0 + 2)], fill=hexc('e8f4ff'))
        elif lit == 'dim':
            d.rectangle([1, y0 + 1, 10, y0 + 7], fill=hexc('2c5070'))
            d.line([(2, y0 + 4), (9, y0 + 4)], fill=hexc('8ab4d8'))
            d.rectangle([4, y0 + 2, 7, y0 + 3], fill=hexc('c8e0f4'))
        else:
            d.rectangle([1, y0 + 1, 10, y0 + 7], fill=hexc('0c2a2c') if y0 == 0 else hexc('1c2a4a'))
            if y0 == 0:
                pts = [(2 + i, y0 + 4 + ((i + lit * 2) % 4 > 1) * 2 - (i % 3 == 0)) for i in range(0, 8)]
                d.line(pts, fill=hexc('5ae070'))
            else:
                for k in range(3):
                    w = 6 if (k + lit) % 2 == 0 else 4
                    d.line([(2, y0 + 2 + k * 2), (2 + w, y0 + 2 + k * 2)], fill=hexc('9ae0ff'))
    d.rectangle([5, 9, 6, 9], fill=GREY_D)
    d.rectangle([5, 19, 6, 19], fill=GREY_D)
    return im


BEACONS = {'off': ('3a424e', '2a303a'), 'working': ('f5b841', 'a8741c'), 'needs you': ('ff6b6b', 'a82c2c'),
           'done': ('5aa9ff', '2c64a8'), 'idle': ('7a8698', '4a5260')}


def beacon(state):
    # 7 by 6: a beacon lamp on the top of the screens, its colour is the state
    im, d = canvas(7, 6)
    c, cd = BEACONS[state]
    d.rectangle([0, 4, 6, 5], fill=hexc('2a303a'), outline=INK)
    d.rectangle([1, 1, 5, 4], fill=hexc(c), outline=hexc(cd))
    d.rectangle([2, 0, 4, 0], fill=hexc(cd))
    d.point((2, 2), fill=WHITE if state != 'off' else hexc('5a6676'))
    return im


def beacon_glow(state):
    # 26 by 20 light round a beacon
    im = Image.new('RGBA', (26, 20), (0, 0, 0, 0))
    c = {'working': (245, 184, 65), 'needs you': (255, 90, 90), 'done': (90, 169, 255), 'idle': (150, 160, 180)}[state]
    for i in range(6):
        layer = Image.new('RGBA', (26, 20), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 2, i * 1, 25 - i * 2, 19 - i * 1], fill=c + (18,))
        im.alpha_composite(layer)
    return im


def chair_headset(w=22):
    # the chair of a console with no agent: a big light headset lies on the seat (band, two cups, a mic), 16 px wide
    im = A.chair(w)
    d = ImageDraw.Draw(im)
    x0 = (w - 16) // 2
    d.arc([x0 + 2, 1, x0 + 13, 13], 180, 360, fill=hexc('e8eef8'), width=2)
    for cx in (x0, x0 + 11):
        d.rectangle([cx, 6, cx + 4, 14], fill=hexc('e8eef8'), outline=hexc('2a303a'))
        d.rectangle([cx + 1, 8, cx + 3, 12], fill=hexc('5a6676'))
    d.line([(x0 + 1, 14), (x0 + 4, 18)], fill=hexc('e8eef8'), width=1)
    d.rectangle([x0 + 3, 18, x0 + 6, 19], fill=WHITE, outline=hexc('2a303a'))
    return im


def mug_dark():
    im, d = canvas(5, 6)
    d.rectangle([0, 0, 3, 5], fill=hexc('c8c8c0'), outline=GREY_D)
    d.rectangle([4, 1, 4, 3], fill=GREY_D)
    d.line([(1, 1), (2, 1)], fill=hexc('3a2010'))
    return im


def lamp_dim():
    # a low red work lamp for the night, 7 by 10
    im, d = canvas(7, 10)
    d.rectangle([0, 9, 5, 9], fill=GREY_D)
    d.line([(2, 9), (3, 3)], fill=GREY)
    d.polygon([(0, 3), (6, 3), (4, 0), (2, 0)], fill=hexc('ff7a50'), outline=hexc('8a3418'))
    return im


def lamp_glow():
    # 40 by 30 red pool under a work lamp
    im = Image.new('RGBA', (40, 30), (0, 0, 0, 0))
    for i in range(7):
        layer = Image.new('RGBA', (40, 30), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 3, i * 2, 39 - i * 3, 29 - i * 2], fill=(255, 110, 80, 17))
        im.alpha_composite(layer)
    return im


def screen_glow():
    # 26 by 26 cool light round lit screens
    im = Image.new('RGBA', (26, 26), (0, 0, 0, 0))
    for i in range(6):
        layer = Image.new('RGBA', (26, 26), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 2, i * 2, 25 - i * 2, 25 - i * 2], fill=(110, 200, 255, 15))
        im.alpha_composite(layer)
    return im

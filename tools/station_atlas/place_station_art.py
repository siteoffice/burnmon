# Parts of the station place (night run NR, turn NR.18, step P.1, brief 5.3): space, deck plating, hull edges,
# the airlock, crew, consoles and seats, all drawn at 1x on the 16 px tile grid for ZND, CC0. Own drawings, no
# pack, nothing downloaded. place_station.py composes them; the modules are in place_station_bay.py and the
# landmarks in place_station_more.py. Needs Pillow. LF, pure ASCII.
import math
from PIL import Image, ImageDraw
import place_art as A
from place_art import canvas, hexc, INK, WHITE, GREY, GREY_D, GREY_L, GREEN, GREEN_D, GREEN_L

T = 16
WALL_T = 3
ROOM_T = 9
SIGN, SIGN_INK = hexc('e8ecf0'), hexc('1c2430')
HULL, HULL_D, HULL_L = hexc('8a96a8'), hexc('5a6678'), hexc('b8c4d4')
TEAL, TEAL_D = hexc('3cc8c0'), hexc('1c7c80')


def tint(im, f=(0.42, 0.52, 0.80), add=(4, 10, 28)):
    # the dark side of the night: every colour pulled towards deep blue
    r, g, b, a = im.convert('RGBA').split()
    r = r.point(lambda v: min(255, int(v * f[0]) + add[0]))
    g = g.point(lambda v: min(255, int(v * f[1]) + add[1]))
    b = b.point(lambda v: min(255, int(v * f[2]) + add[2]))
    return Image.merge('RGBA', (r, g, b, a))


# ---------------------------------------------------------------- space, deck and corridor

def space(w, h, rnd, night, corner=(1.0, 0.0), radius=11 * T):
    """Open space with stars and the curve of a planet in one corner (corner is a fraction of the size)."""
    im = Image.new('RGBA', (w, h), hexc('070c1c'))
    d = ImageDraw.Draw(im)
    for _ in range(w * h // 420):
        x, y = rnd.randrange(w), rnd.randrange(h)
        c = rnd.choice(['5a6a8a', '8a9ab8', 'c8d4ec', '4a5878'])
        d.point((x, y), fill=hexc(c))
    for _ in range(w * h // 9000):
        x, y = rnd.randrange(w), rnd.randrange(h)
        d.rectangle([x, y, x + 1, y + 1], fill=hexc('f0f4ff'))
        d.point((x - 1, y), fill=hexc('8a9ab8'))
        d.point((x + 2, y), fill=hexc('8a9ab8'))
    cx, cy = int(w * corner[0]), int(h * corner[1])
    for k in range(10, 0, -1):
        r = radius + k * 3
        d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=hexc('0c1830') if k > 1 else hexc('3a78b8'))
    d.ellipse([cx - radius, cy - radius, cx + radius, cy + radius], fill=hexc('1c4a86'))
    d.ellipse([cx - radius + 10, cy - radius + 10, cx + radius - 10, cy + radius - 10], fill=hexc('2a6a9c'))
    d.ellipse([cx - radius + 24, cy - radius + 24, cx + radius - 24, cy + radius - 24], fill=hexc('2a7a6a'))
    for (dx, dy, rx, ry) in ((-0.55, 0.5, 30, 14), (-0.3, 0.75, 22, 10), (-0.8, 0.2, 18, 12)):
        px, py = cx + int(dx * radius), cy + int(dy * radius)
        d.ellipse([px - rx, py - ry, px + rx, py + ry], fill=hexc('c8d8e4'))
    if night:
        im = tint(im, (0.62, 0.70, 0.95), (2, 6, 14))
        d = ImageDraw.Draw(im)
        for i in range(70):
            a = (i * 2.399) % (2 * math.pi)
            rr = radius * (0.25 + 0.7 * ((i * 37) % 100) / 100.0)
            px, py = int(cx + math.cos(a) * rr), int(cy + math.sin(a) * rr)
            if 0 <= px < w and 0 <= py < h and (px - cx) ** 2 + (py - cy) ** 2 < (radius - 6) ** 2 and px < cx and py > cy:
                d.rectangle([px, py, px + 1, py + 1], fill=hexc('ffd870'))
    return im


def deck(w, h, rnd):
    # deck plating in panels of two tiles: seams, bolts at the corners, a faint wear speckle
    im = Image.new('RGBA', (w, h), hexc('9aa4b2'))
    d = ImageDraw.Draw(im)
    for sy in range(0, h, 2 * T):
        for sx in range(0, w, 2 * T):
            k = rnd.choice(['9aa4b2', '96a0ae', '9ca6b4', '98a2b0'])
            d.rectangle([sx, sy, sx + 2 * T - 1, sy + 2 * T - 1], fill=hexc(k))
            d.line([(sx, sy), (sx + 2 * T - 1, sy)], fill=hexc('b4bec8'))
            d.line([(sx, sy), (sx, sy + 2 * T - 1)], fill=hexc('b4bec8'))
            d.line([(sx, sy + 2 * T - 1), (sx + 2 * T - 1, sy + 2 * T - 1)], fill=hexc('6a7686'))
            d.line([(sx + 2 * T - 1, sy), (sx + 2 * T - 1, sy + 2 * T - 1)], fill=hexc('6a7686'))
            for (bx, by) in ((3, 3), (2 * T - 4, 3), (3, 2 * T - 4), (2 * T - 4, 2 * T - 4)):
                d.rectangle([sx + bx, sy + by, sx + bx + 1, sy + by + 1], fill=hexc('6a7686'))
    for _ in range(w * h // 60):
        d.point((rnd.randrange(w), rnd.randrange(h)), fill=hexc(rnd.choice(['aab4c0', '8a94a2', 'a2acba'])))
    return im


def grating(side):
    # one tile of the main corridor: steel grating over a dark void, a teal guide line on one edge
    im, d = canvas(T, T)
    d.rectangle([0, 0, 15, 15], fill=hexc('3a4454'))
    for k in range(0, 16, 4):
        d.line([(k, 0), (k, 15)], fill=hexc('7a8698'))
        d.line([(0, k), (15, k)], fill=hexc('7a8698'))
    for k in range(2, 16, 4):
        d.line([(k, 0), (k, 15)], fill=hexc('566274'))
    box = {'top': [0, 1, 15, 2], 'bottom': [0, 13, 15, 14], 'left': [1, 0, 2, 15], 'right': [13, 0, 14, 15]}[side]
    d.rectangle(box, fill=TEAL)
    return im


def mat():
    # the mat in front of the airlock: teal and dark chevrons
    w = 8 * T
    im, d = canvas(w, 8)
    d.rectangle([0, 0, w - 1, 7], fill=hexc('1c2430'), outline=INK)
    for x in range(-8, w, 8):
        d.polygon([(x, 7), (x + 4, 7), (x + 8, 0), (x + 4, 0)], fill=TEAL_D)
    return im


# ---------------------------------------------------------------- hull

def porthole(d, cx, cy, r=5, lit=False):
    d.ellipse([cx - r - 2, cy - r - 2, cx + r + 2, cy + r + 2], fill=hexc('c4ccd8'), outline=INK)
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=hexc('0a1226'), outline=hexc('3a4454'))
    d.point((cx - 2, cy - 2), fill=hexc('c8d4ec'))
    d.point((cx + 2, cy + 1), fill=hexc('8a9ab8'))
    if lit:
        d.ellipse([cx - r + 1, cy - r + 1, cx + r - 1, cy + r - 1], fill=hexc('3a78a8'))


def hull_top(night, tiles):
    """The top hull, one tile high and `tiles` wide: plated steel with a porthole every third tile."""
    w = tiles * T
    im, d = canvas(w, T)
    d.rectangle([0, 0, w - 1, T - 1], fill=HULL)
    d.rectangle([0, 0, w - 1, 2], fill=HULL_L)
    d.rectangle([0, T - 3, w - 1, T - 1], fill=HULL_D)
    for x in range(0, w, T):
        d.line([(x, 3), (x, T - 4)], fill=hexc('7a869a'))
    for k in range(1, tiles, 3):
        porthole(d, k * T + 8, 8, 4, night)
    return tint(im) if night else im


def hull_side(night):
    im, d = canvas(T, T)
    d.rectangle([0, 0, 15, 15], fill=HULL)
    d.rectangle([0, 0, 2, 15], fill=HULL_L)
    d.rectangle([13, 0, 15, 15], fill=HULL_D)
    d.line([(3, 7), (12, 7)], fill=hexc('7a869a'))
    d.rectangle([6, 10, 9, 12], fill=HULL_D)
    return tint(im) if night else im


def hull_bottom(night, tiles):
    w = tiles * T
    im, d = canvas(w, T)
    d.rectangle([0, 0, w - 1, T - 1], fill=HULL)
    d.rectangle([0, 0, w - 1, 2], fill=HULL_L)
    for x in range(0, w, 2 * T):
        d.line([(x, 3), (x, T - 2)], fill=hexc('7a869a'))
    for x in range(0, w, 8):
        d.polygon([(x, T - 1), (x + 4, T - 1), (x + 8, T - 5), (x + 4, T - 5)], fill=TEAL_D)
    d.rectangle([0, T - 5, w - 1, T - 5], fill=hexc('1c2430'))
    return tint(im) if night else im


def airlock(state):
    """8 by 2 tiles, the airlock in the bottom hull. open: both leaves slid back into the wall, a lit chamber
    beyond; shut: two leaves meet in the middle under a red lamp and a wheel."""
    w, h = 8 * T, 2 * T
    im, d = canvas(w, h)
    d.rectangle([0, 0, w - 1, h - 1], fill=HULL)
    d.rectangle([0, 0, w - 1, 3], fill=HULL_L)
    d.rectangle([0, h - 4, w - 1, h - 1], fill=hexc('1c2430'))
    for x in range(0, w, 8):
        d.polygon([(x, h - 1), (x + 4, h - 1), (x + 8, h - 4), (x + 4, h - 4)], fill=TEAL_D)
    d.rectangle([10, 3, w - 11, h - 5], fill=hexc('2a3444'), outline=INK)
    d.rectangle([14, 6, w - 15, h - 6], fill=hexc('14181e'))
    if state == 'open':
        # a real gap: a dark chamber with stars, the deck floor and teal chevrons running through it, the two
        # leaves standing slim beside the gap with hazard edges
        d.rectangle([26, 6, w - 27, h - 5], fill=hexc('0a1226'))
        for sx_, sy_ in ((34, 10), (50, 15), (70, 9), (88, 14), (104, 11), (60, 19)):
            d.point((sx_, sy_), fill=hexc('c8d4ec'))
        d.rectangle([26, h - 11, w - 27, h - 5], fill=hexc('3a4454'))
        for x in range(26, w - 27, 8):
            d.polygon([(x, h - 6), (x + 4, h - 6), (x + 8, h - 10), (x + 4, h - 10)], fill=TEAL)
        for x0 in (10, w - 25):
            d.rectangle([x0, 3, x0 + 14, h - 5], fill=hexc('7a869a'), outline=INK)
            d.rectangle([x0 + 4, 5, x0 + 10, h - 7], fill=hexc('5a6678'))
        for y in range(4, h - 6, 6):
            d.rectangle([24, y, 25, y + 2], fill=hexc('f0d050'))
            d.rectangle([w - 27, y, w - 26, y + 2], fill=hexc('f0d050'))
        d.rectangle([w // 2 - 3, 4, w // 2 + 3, 5], fill=hexc('5ae070'))
    else:
        d.rectangle([14, 6, w // 2 - 1, h - 6], fill=HULL_D, outline=INK)
        d.rectangle([w // 2, 6, w - 15, h - 6], fill=HULL_D, outline=INK)
        d.ellipse([w // 2 - 7, 11, w // 2 + 7, h - 9], fill=hexc('c4ccd8'), outline=INK)
        d.line([(w // 2 - 5, 17), (w // 2 + 5, 17)], fill=hexc('3a4454'), width=2)
        d.rectangle([w // 2 - 3, 4, w // 2 + 3, 5], fill=hexc('ff6b6b'))
    return im


# ---------------------------------------------------------------- crew, consoles, seats

HAIR = [hexc('1c1814'), hexc('5a3820'), hexc('c49848'), hexc('d8d8dc')]
SUITS = [hexc('e8e8e4'), hexc('f08a3c'), hexc('7ac8d8'), hexc('b8c4d4'), hexc('f0d050'), hexc('d86a5a'), hexc('90c890'),
         hexc('a898d8')]
SUITS_D = [hexc('b0b0aa'), hexc('b0602a'), hexc('4a98a8'), hexc('808c9c'), hexc('b0983a'), hexc('a04a3c'), hexc('609860'),
           hexc('705ea0')]
BOOTS = hexc('3a4254')


def look(i):
    return {'hair': i % 4, 'suit': (i * 3) % 8, 'skin': (i * 3 + i // 4) % 4}


def crew(lk, pose, frame=0):
    """16 by 24. A jumpsuit with a collar ring, a mission patch and a small comms cap. Poses: sit, wave, done
    (holds a tablet), float (idle: a drink pouch in the hand, the figure is drawn higher by the composer)."""
    im, d = canvas(16, 24)
    sk, su, sd, hr = A.SKINS[lk['skin']], SUITS[lk['suit']], SUITS_D[lk['suit']], HAIR[lk['hair']]
    standing = pose in ('wave', 'done')
    hy = -1 if pose == 'done' else 0
    d.rectangle([4, 1 + hy, 11, 3 + hy], fill=hr)
    d.rectangle([5, 4 + hy, 10, 9 + hy], fill=sk)
    d.rectangle([4, 3 + hy, 4, 6 + hy], fill=hr)
    d.rectangle([11, 3 + hy, 11, 6 + hy], fill=hr)
    d.point((6, 6 + hy), fill=INK)
    d.point((9, 6 + hy), fill=INK)
    d.line([(7, 8 + hy), (8, 8 + hy)], fill=hexc('8a4a3a'))
    d.line([(3, 4 + hy), (3, 6 + hy)], fill=hexc('2a3444'))
    d.line([(12, 4 + hy), (12, 6 + hy)], fill=hexc('2a3444'))
    d.rectangle([4, 10, 11, 16], fill=su)
    d.rectangle([4, 10, 5, 16], fill=sd)
    d.rectangle([4, 9, 11, 10], fill=hexc('3a4454'), outline=hexc('1c2430'))
    d.rectangle([9, 12, 10, 13], fill=hexc('3c78d0'))
    d.point((9, 12), fill=hexc('f0f0f0'))
    d.line([(4, 15), (11, 15)], fill=sd)
    if standing:
        d.rectangle([5, 17, 7, 21], fill=su)
        d.rectangle([8, 17, 10, 21], fill=su)
        d.rectangle([5, 22, 7, 23], fill=BOOTS)
        d.rectangle([8, 22, 10, 23], fill=BOOTS)
    if pose == 'sit':
        ay = 13 + frame
        d.rectangle([2, ay, 3, ay + 3], fill=su)
        d.rectangle([12, ay, 13, ay + 3], fill=su)
        d.rectangle([2, ay + 4, 3, ay + 5], fill=sk)
        d.rectangle([12, ay + 4, 13, ay + 5], fill=sk)
    elif pose == 'float':
        d.rectangle([2, 12, 3, 16], fill=su)
        d.rectangle([12, 11, 13, 14], fill=su)
        d.rectangle([12, 9, 14, 11], fill=sk)
        d.rectangle([13, 5, 15, 9], fill=hexc('c8d0dc'), outline=GREY_D)
        d.line([(14, 5), (14, 3)], fill=hexc('e04838'))
        d.rectangle([5, 17, 7, 19], fill=su)
        d.rectangle([8, 17, 10, 19], fill=su)
        d.rectangle([5, 20, 7, 21], fill=BOOTS)
        d.rectangle([8, 20, 10, 21], fill=BOOTS)
    elif pose == 'wave':
        d.rectangle([2, 11, 3, 16], fill=su)
        d.rectangle([2, 17, 3, 18], fill=sk)
        ax = 12 + frame
        d.rectangle([11, 10, 13, 12], fill=su)
        d.rectangle([ax, 4, ax + 1, 10], fill=sk)
        d.rectangle([ax - 1, 0, ax + 2, 3], fill=sk)
        d.point((ax, 0), fill=INK)
        d.point((ax + 1, 0), fill=INK)
    elif pose == 'done':
        d.rectangle([2, 11, 3, 16], fill=su)
        d.rectangle([2, 17, 3, 18], fill=sk)
        d.rectangle([12, 12, 13, 15], fill=su)
        d.rectangle([9, 9, 14, 19], fill=hexc('2a3444'), outline=GREY_L)
        d.rectangle([10, 10, 13, 17], fill=hexc('3cc8c0'))
        d.line([(10, 12), (13, 12)], fill=WHITE)
    return im


def console():
    # 32 by 18: a console with a sloped top, a row of lit keys and a trackball
    im, d = canvas(32, 18)
    d.rectangle([0, 0, 31, 7], fill=hexc('6a7688'))
    d.line([(0, 0), (31, 0)], fill=hexc('b8c4d4'))
    d.line([(0, 7), (31, 7)], fill=hexc('3a4454'))
    d.rectangle([0, 8, 31, 17], fill=hexc('4a5668'), outline=hexc('1c2430'))
    for i, c in enumerate(['3cc8c0', 'f5b841', '3cc8c0', 'ff6b6b', '3cc8c0', '5aa9ff', 'f5b841']):
        x = 3 + i * 4
        d.rectangle([x, 10, x + 2, 12], fill=hexc('1c2430'))
        d.point((x + 1, 11), fill=hexc(c))
    d.line([(2, 15), (29, 15)], fill=hexc('2a3444'))
    d.rectangle([4, 2, 14, 5], fill=hexc('2a3444'), outline=INK)
    d.ellipse([20, 2, 25, 6], fill=hexc('c4ccd8'), outline=INK)
    return im


def screen(lit):
    """16 by 12 wide screen on a stand. lit None: off; 0 or 1: two frames of a trace (working); 'red': alert
    page (needs you); 'blue': finished page (done); 'dim': saver (idle)."""
    im, d = canvas(16, 12)
    d.rectangle([0, 0, 15, 9], fill=hexc('2a3444'), outline=INK)
    if lit is None:
        d.rectangle([1, 1, 14, 8], fill=hexc('0c0e12'))
        d.line([(2, 7), (6, 2)], fill=hexc('3c4654'))
        d.point((13, 8), fill=hexc('a02c2c'))
    elif lit == 'red':
        d.rectangle([1, 1, 14, 8], fill=hexc('5a1410'))
        d.rectangle([6, 2, 9, 6], fill=hexc('ff6b6b'))
        d.line([(7, 3), (7, 4)], fill=hexc('5a1410'))
        d.point((7, 6), fill=hexc('5a1410'))
    elif lit == 'blue':
        d.rectangle([1, 1, 14, 8], fill=hexc('1c3c78'))
        d.line([(4, 5), (6, 7)], fill=hexc('e8f4ff'))
        d.line([(6, 7), (12, 2)], fill=hexc('e8f4ff'))
    elif lit == 'dim':
        d.rectangle([1, 1, 14, 8], fill=hexc('2c5070'))
        d.line([(3, 5), (12, 5)], fill=hexc('8ab4d8'))
        d.rectangle([6, 3, 9, 4], fill=hexc('c8e0f4'))
    else:
        d.rectangle([1, 1, 14, 8], fill=hexc('0c2a2c'))
        for k in range(3):
            w = 9 if (k + lit) % 2 == 0 else 6
            d.line([(3, 2 + k * 2), (3 + w, 2 + k * 2)], fill=hexc('9ae0ff'))
        d.point((12, 7 - lit), fill=WHITE)
    d.rectangle([7, 10, 8, 10], fill=GREY_D)
    d.rectangle([5, 11, 10, 11], fill=GREY_D)
    return im


def seat(w=22):
    # a crew seat seen from the front, 22 by 20: a shaped back with a headrest, shoulder straps, a seat pan, a post
    im, d = canvas(w, 20)
    d.rounded_rectangle([3, 0, w - 4, 12], radius=4, fill=hexc('3a4660'), outline=INK)
    d.rounded_rectangle([6, 2, w - 7, 6], radius=2, fill=hexc('56668a'))
    d.line([(7, 7), (7, 12)], fill=hexc('e08a3c'), width=2)
    d.line([(w - 8, 7), (w - 8, 12)], fill=hexc('e08a3c'), width=2)
    d.rectangle([0, 9, 2, 14], fill=hexc('222a3c'), outline=INK)
    d.rectangle([w - 3, 9, w - 1, 14], fill=hexc('222a3c'), outline=INK)
    d.rounded_rectangle([3, 12, w - 4, 15], radius=1, fill=hexc('3a4660'), outline=INK)
    d.rectangle([w // 2 - 1, 16, w // 2, 17], fill=GREY_D)
    d.rectangle([3, 18, w - 4, 19], fill=hexc('1c2430'))
    return im


def seat_helmet(w=22):
    # the seat of a console with no agent: a white helmet with a gold visor sits on the seat pan
    im = seat(w)
    d = ImageDraw.Draw(im)
    x0 = (w - 14) // 2
    d.ellipse([x0, 2, x0 + 13, 15], fill=hexc('f0f2f4'), outline=hexc('5a6678'))
    d.ellipse([x0 + 2, 6, x0 + 11, 12], fill=hexc('d8a838'), outline=hexc('5a4418'))
    d.line([(x0 + 4, 7), (x0 + 7, 7)], fill=hexc('f8e8a0'))
    d.rectangle([x0 + 5, 14, x0 + 8, 15], fill=hexc('8a96a8'))
    return im


def pouch():
    # 5 by 8: a drink pouch with a straw, lying on the console
    im, d = canvas(5, 8)
    d.rectangle([0, 2, 4, 7], fill=hexc('c8d0dc'), outline=GREY_D)
    d.rectangle([1, 4, 3, 5], fill=hexc('e04838'))
    d.line([(3, 2), (3, 0)], fill=hexc('e04838'))
    return im


def sleeping_bag():
    # 14 by 30: a sleeping bag strapped to the wall beside the desk, a head with a cap poking out
    im, d = canvas(14, 30)
    d.rectangle([2, 0, 11, 29], fill=hexc('3a4a78'), outline=INK)
    d.rectangle([2, 8, 11, 29], fill=hexc('4a5c94'))
    for y in (12, 17, 22):
        d.line([(3, y), (10, y)], fill=hexc('2a3660'))
    d.ellipse([4, 1, 9, 7], fill=A.SKINS[1], outline=INK)
    d.rectangle([4, 1, 9, 2], fill=hexc('e8e8e4'))
    d.line([(5, 4), (6, 4)], fill=INK)
    d.line([(0, 8), (2, 8)], fill=hexc('e08a3c'), width=2)
    d.line([(11, 8), (13, 8)], fill=hexc('e08a3c'), width=2)
    d.line([(0, 22), (2, 22)], fill=hexc('e08a3c'), width=2)
    d.line([(11, 22), (13, 22)], fill=hexc('e08a3c'), width=2)
    return im


def screen_glow():
    im = Image.new('RGBA', (26, 26), (0, 0, 0, 0))
    for i in range(6):
        layer = Image.new('RGBA', (26, 26), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 2, i * 2, 25 - i * 2, 25 - i * 2], fill=(120, 210, 255, 15))
        im.alpha_composite(layer)
    return im


def porthole_glow():
    # 28 by 28 cool light that falls from a porthole on the deck below it
    im = Image.new('RGBA', (28, 28), (0, 0, 0, 0))
    for i in range(7):
        layer = Image.new('RGBA', (28, 28), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 2, i * 1, 27 - i * 2, 27 - i * 2], fill=(140, 200, 255, 14))
        im.alpha_composite(layer)
    return im

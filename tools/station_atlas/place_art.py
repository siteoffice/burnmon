# Parts of the site place for run SE (turn SE.2): workers, desks, marks, cabin and plants, all drawn
# at 1x on a 16 px tile grid as pixel art for ZND, CC0. No pack is used (SE.1: none on disk).
# build_place_site.py composes them. Needs Pillow. LF, pure ASCII.
from PIL import Image, ImageDraw

T = 16


def hexc(s, a=255):
    return (int(s[0:2], 16), int(s[2:4], 16), int(s[4:6], 16), a)


def canvas(w, h):
    im = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    return im, ImageDraw.Draw(im)


INK, PAPER, WHITE = hexc('1c2028'), hexc('f4efe0'), hexc('ffffff')
WOOD, WOOD_L, WOOD_D = hexc('9c7244'), hexc('b88c58'), hexc('5c4128')
FLOOR, FLOOR_L, FLOOR_D = hexc('c49a64'), hexc('d2aa74'), hexc('9a7648')
WALL, WALL_L, WALL_D = hexc('d8c8a0'), hexc('e6d8b4'), hexc('a89468')
ROOF, ROOF_L, ROOF_D = hexc('7a8494'), hexc('98a2b2'), hexc('54606e')
GREEN, GREEN_L, GREEN_D = hexc('4c9a4c'), hexc('6cba5c'), hexc('2c6a34')
RED, YEL, ORANGE, BLUE = hexc('d04a3c'), hexc('f0be28'), hexc('f08a1c'), hexc('3c78c8')
GREY, GREY_D, GREY_L = hexc('8a909a'), hexc('565c66'), hexc('c4c8d0')
HATS = [hexc('f4f4f0'), hexc('f0d020'), hexc('f08a1c'), hexc('3c78d0')]
HATS_D = [hexc('b8b8b0'), hexc('b09a10'), hexc('b0600c'), hexc('285098')]
VESTS = [hexc('ff7a18'), hexc('b4e020')]
SKINS = [hexc('f0c8a0'), hexc('d49c70'), hexc('a8704a'), hexc('704428')]
SHIRT, JEANS, BOOT = hexc('3a4660'), hexc('34507c'), hexc('4a3220')
STRIPE = hexc('f4f4c0')


def look(i):
    # eight looks from a stable hash of the terminal address (hat x vest, skin spread)
    return {'hat': i % 4, 'vest': (i // 4) % 2, 'skin': (i * 3 + i // 4) % 4}


def hat(d, lk, x, y, back=False):
    c, cd = HATS[lk['hat']], HATS_D[lk['hat']]
    off = -1 if back else 0
    d.rectangle([x + 5, y + 1 + off, x + 10, y + 4 + off], fill=c)
    d.line([(x + 7, y + 1 + off), (x + 8, y + 1 + off)], fill=WHITE)
    d.rectangle([x + 4, y + 5 + off, x + 11, y + 5 + off], fill=cd)
    d.point((x + 5, y + 2 + off), fill=cd)


def worker(lk, pose, frame=0):
    # 16 by 24, figure 14 by 22. Poses: sit, wave, done, mug. Seated figures are front facing and
    # the desk hides the legs (the desk is drawn after the worker).
    im, d = canvas(16, 24)
    sk, vest = SKINS[lk['skin']], VESTS[lk['vest']]
    standing = pose in ('wave', 'done')
    hy = 0 if pose != 'done' else -1
    hat(d, lk, 0, hy + 0)
    d.rectangle([5, 6, 10, 9], fill=sk)
    d.point((6, 7), fill=INK)
    d.point((9, 7), fill=INK)
    d.line([(7, 9), (8, 9)], fill=hexc('8a4a3a'))
    d.rectangle([4, 10, 11, 16], fill=SHIRT)
    d.rectangle([4, 10, 5, 16], fill=vest)
    d.rectangle([10, 10, 11, 16], fill=vest)
    d.line([(4, 13), (11, 13)], fill=STRIPE)
    d.line([(7, 11), (7, 16)], fill=hexc('8a90a0'))
    if standing:
        d.rectangle([5, 17, 7, 21], fill=JEANS)
        d.rectangle([8, 17, 10, 21], fill=JEANS)
        d.rectangle([5, 22, 7, 23], fill=BOOT)
        d.rectangle([8, 22, 10, 23], fill=BOOT)
    if pose == 'sit':
        ay = 13 + frame
        d.rectangle([2, ay, 3, ay + 3], fill=SHIRT)
        d.rectangle([12, ay, 13, ay + 3], fill=SHIRT)
        d.rectangle([2, ay + 4, 3, ay + 5], fill=sk)
        d.rectangle([12, ay + 4, 13, ay + 5], fill=sk)
    elif pose == 'mug':
        d.rectangle([2, 12, 3, 16], fill=SHIRT)
        d.rectangle([12, 11, 13, 14], fill=SHIRT)
        d.rectangle([12, 9, 14, 11], fill=sk)
        d.rectangle([13, 6, 15, 9], fill=WHITE)
        d.rectangle([13, 7, 15, 7], fill=hexc('8a5a38'))
    elif pose == 'wave':
        d.rectangle([2, 11, 3, 16], fill=SHIRT)
        d.rectangle([2, 17, 3, 18], fill=sk)
        ax = 12 if frame == 0 else 13
        d.rectangle([ax, 5, ax + 1, 11], fill=SHIRT)
        d.rectangle([ax, 2 + frame, ax + 1, 4 + frame], fill=sk)
    elif pose == 'done':
        d.rectangle([2, 11, 3, 16], fill=SHIRT)
        d.rectangle([2, 17, 3, 18], fill=sk)
        d.rectangle([12, 12, 13, 15], fill=SHIRT)
        d.rectangle([9, 11, 14, 19], fill=WHITE, outline=GREY_D)
        d.rectangle([11, 10, 12, 10], fill=GREY_D)
        for yy in (13, 15, 17):
            d.line([(10, yy), (13, yy)], fill=GREY)
    return im


def mark(kind):
    # 16 by 16 marks over the head
    im, d = canvas(16, 16)
    if kind == 'bubble':
        d.ellipse([1, 0, 14, 13], fill=hexc('ff6b6b'), outline=hexc('8a1c1c'))
        d.polygon([(6, 13), (9, 13), (7, 15)], fill=hexc('ff6b6b'))
        d.rectangle([7, 3, 8, 7], fill=WHITE)
        d.rectangle([7, 9, 8, 10], fill=WHITE)
    elif kind == 'tick':
        d.ellipse([1, 0, 14, 13], fill=hexc('5aa9ff'), outline=hexc('1c4c8a'))
        d.polygon([(6, 13), (9, 13), (7, 15)], fill=hexc('5aa9ff'))
        for p in ((4, 7), (5, 8), (6, 9), (7, 8), (8, 7), (9, 6), (10, 5)):
            d.rectangle([p[0], p[1], p[0] + 1, p[1] + 1], fill=WHITE)
    elif kind == 'mug2':
        d.rectangle([4, 7, 10, 13], fill=WHITE, outline=GREY_D)
        d.rectangle([5, 8, 9, 9], fill=hexc('6a4028'))
        d.rectangle([11, 9, 13, 11], outline=GREY_D)
        d.point((6, 4), fill=GREY_L)
        d.point((7, 3), fill=GREY_L)
        d.point((8, 5), fill=GREY_L)
    elif kind == 'zzz':
        for (x, y, s) in ((9, 8, 5), (5, 4, 4), (1, 0, 3)):
            d.line([(x, y), (x + s, y)], fill=hexc('b8c4d8'))
            d.line([(x + s, y), (x, y + s)], fill=hexc('b8c4d8'))
            d.line([(x, y + s), (x + s, y + s)], fill=hexc('b8c4d8'))
    return im


def desk(lit=None):
    # 32 by 18: desktop, front panel, a monitor on the left (screen towards you), a keyboard.
    # lit None: dark monitor, 0 or 1: lit frame
    im, d = canvas(32, 18)
    d.rectangle([0, 0, 31, 7], fill=WOOD_L)
    d.rectangle([0, 8, 31, 17], fill=WOOD, outline=WOOD_D)
    d.line([(0, 0), (31, 0)], fill=WOOD_D)
    d.rectangle([2, 10, 13, 15], outline=WOOD_D)
    d.rectangle([18, 10, 29, 15], outline=WOOD_D)
    d.point((7, 12), fill=WOOD_D)
    d.point((23, 12), fill=WOOD_D)
    d.rectangle([13, 2, 28, 4], fill=hexc('3a424e'), outline=INK)
    return im


def monitor(lit):
    # 12 by 12, to be put on the desk top; lit None, 0, 1
    im, d = canvas(12, 12)
    d.rectangle([0, 0, 11, 8], fill=hexc('2a303a'), outline=INK)
    if lit is None:
        d.rectangle([1, 1, 10, 7], fill=hexc('1a1e26'))
    else:
        d.rectangle([1, 1, 10, 7], fill=hexc('2a5a8a'))
        for k in range(3):
            w = 6 if (k + lit) % 2 == 0 else 4
            d.line([(2, 2 + k * 2), (2 + w, 2 + k * 2)], fill=hexc('9ae0ff'))
        d.point((8, 6 - lit), fill=hexc('ffffff'))
    d.rectangle([5, 9, 6, 10], fill=GREY_D)
    d.rectangle([3, 11, 8, 11], fill=GREY_D)
    return im


def chair(w=16):
    im, d = canvas(w, 14)
    d.rectangle([0, 0, w - 1, 11], fill=hexc('3a424e'), outline=INK)
    d.rectangle([2, 2, w - 3, 9], fill=hexc('4a5462'))
    return im


def hat_item():
    im, d = canvas(8, 5)
    d.rectangle([1, 0, 6, 3], fill=HATS[1])
    d.rectangle([0, 3, 7, 4], fill=HATS_D[1])
    d.point((3, 1), fill=WHITE)
    return im


def plant(h=22):
    # 12 by h, as tall as a worker: a terracotta pot and big leaves
    im, d = canvas(12, h)
    d.rectangle([2, h - 7, 9, h - 1], fill=hexc('b8603c'), outline=hexc('7a3a20'))
    d.rectangle([2, h - 7, 9, h - 6], fill=hexc('d07a50'))
    d.rectangle([5, h - 12, 6, h - 7], fill=GREEN_D)
    for (x0, y0, x1, y1, c) in ((0, h - 16, 6, h - 9, GREEN), (5, h - 15, 11, h - 8, GREEN_L),
                                (1, h - 20, 7, h - 12, GREEN_L), (4, 0, 10, 8, GREEN), (3, 4, 9, 12, GREEN_L)):
        d.ellipse([x0, y0, x1, y1], fill=c, outline=GREEN_D)
    return im


def cabin(wt, ht, interior_slots, items, night=False):
    """Baked cabin of wt by ht tiles. Rows: roof edge 1, back wall 2, floor, front wall 1 (door gap 2).
    Returns the image and the pixel rect of the floor and the door x."""
    w, h = wt * T, ht * T
    im, d = canvas(w, h)
    # roof edge: corrugated tin
    d.rectangle([0, 0, w - 1, T - 1], fill=ROOF)
    for x in range(0, w, 4):
        d.line([(x, 0), (x, T - 1)], fill=ROOF_L)
    d.line([(0, T - 1), (w - 1, T - 1)], fill=ROOF_D)
    d.line([(0, T - 2), (w - 1, T - 2)], fill=ROOF_D)
    # back wall, two tiles: warm planks above a darker skirting
    d.rectangle([0, T, w - 1, 3 * T - 1], fill=WALL)
    for y in range(T + 7, 3 * T, 8):
        d.line([(T, y), (w - T - 1, y)], fill=WALL_D)
    d.rectangle([T, 3 * T - 5, w - T - 1, 3 * T - 1], fill=WOOD)
    d.line([(T, 3 * T - 5), (w - T - 1, 3 * T - 5)], fill=WOOD_D)
    # floor planks
    fy0, fy1 = 3 * T, (ht - 1) * T
    d.rectangle([T, fy0, w - T - 1, fy1 - 1], fill=FLOOR)
    for y in range(fy0 + 8, fy1, 8):
        d.line([(T, y), (w - T - 1, y)], fill=FLOOR_D)
    for y in range(fy0, fy1, 8):
        for k, x in enumerate(range(T + (y // 8 % 3) * 9, w - T, 27)):
            d.line([(x, y), (x, y + 7)], fill=FLOOR_D)
    d.line([(T, fy0), (w - T - 1, fy0)], fill=hexc('7a5834'))
    d.line([(T, fy0 + 1), (w - T - 1, fy0 + 1)], fill=hexc('a88050'))
    # side walls, full height, plank posts
    for x0 in (0, w - T):
        d.rectangle([x0, T, x0 + T - 1, h - 1], fill=WOOD)
        for y in range(T + 5, h, 8):
            d.line([(x0, y), (x0 + T - 1, y)], fill=WOOD_D)
        d.line([(x0 + (0 if x0 == 0 else T - 1), T), (x0 + (0 if x0 == 0 else T - 1), h - 1)], fill=WOOD_D)
        d.line([(x0 + (T - 1 if x0 == 0 else 0), T), (x0 + (T - 1 if x0 == 0 else 0), h - 1)], fill=WOOD_L)
    # front wall with a door gap in the middle
    dx = (w // 2 // T) * T - T
    fy = (ht - 1) * T
    d.rectangle([0, fy, w - 1, h - 1], fill=WOOD)
    for x in range(0, w, 8):
        d.line([(x, fy), (x, h - 1)], fill=WOOD_D)
    d.line([(0, fy), (w - 1, fy)], fill=WOOD_L)
    d.rectangle([dx, fy, dx + 2 * T - 1, h - 1], fill=FLOOR)
    d.rectangle([dx - 2, fy, dx - 1, h - 1], fill=WOOD_D)
    d.rectangle([dx + 2 * T, fy, dx + 2 * T + 1, h - 1], fill=WOOD_D)
    # things on the back wall, left to right
    x = T + 4
    for it in items:
        im2 = it(night) if it.__name__ == 'win' else it()
        y = T + (3 * T - T - im2.height - 5) // 2 + 1
        if it.__name__ == 'hooks':
            y = T + 3
        im.alpha_composite(im2, (x, y))
        x += im2.width + 6
    return im, (T, fy0, w - T, fy1), dx

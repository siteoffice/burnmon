# Parts of the site place for run SE (turns SE.2 and SE.4): workers, desks, marks, cabin, plants and
# furniture, all drawn at 1x on a 16 px tile grid as pixel art for ZND, CC0. No pack is used (SE.1: none
# on disk). build_place_site.py composes them. Needs Pillow. LF, pure ASCII.
from PIL import Image, ImageDraw

T = 16
WALL_T = 3      # back wall height in tiles (SE.4: a third of the cabin, was 2)
CABIN_T = 9     # cabin height in tiles: roof 1, back wall 3, floor 4, front wall 1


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
        # the raised arm: a short sleeve, a bare forearm up beside the head and an open hand with
        # spread fingers, clear of the body (frame 1 leans the arm out by one pixel)
        ax = 12 + frame
        d.rectangle([11, 10, 13, 12], fill=SHIRT)
        d.rectangle([ax, 4, ax + 1, 10], fill=sk)
        hx = ax - 1
        d.rectangle([hx, 0, hx + 3, 3], fill=sk)
        d.point((hx + 1, 0), fill=INK)
        d.point((hx + 2, 0), fill=INK)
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
    # 32 by 18: desktop, front panel, a keyboard strip. lit is kept for callers, the monitor is apart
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
        # off: a black glass with a pale diagonal reflection and a dim red standby light
        d.rectangle([1, 1, 10, 7], fill=hexc('0c0e12'))
        d.line([(2, 6), (5, 2)], fill=hexc('3c4654'))
        d.line([(4, 6), (7, 2)], fill=hexc('2a323e'))
        d.point((9, 7), fill=hexc('a02c2c'))
    else:
        d.rectangle([1, 1, 10, 7], fill=hexc('2a5a8a'))
        for k in range(3):
            w = 6 if (k + lit) % 2 == 0 else 4
            d.line([(2, 2 + k * 2), (2 + w, 2 + k * 2)], fill=hexc('9ae0ff'))
        d.point((8, 6 - lit), fill=hexc('ffffff'))
    d.rectangle([5, 9, 6, 10], fill=GREY_D)
    d.rectangle([3, 11, 8, 11], fill=GREY_D)
    return im


CHAIR, CHAIR_L, CHAIR_D = hexc('3a4660'), hexc('56668a'), hexc('222a3c')


def chair(w=22):
    # an office chair seen from the front, 22 by 20: a rounded back with a cushion, two arm rests, a
    # seat, a gas post and a five star base with castors. The desk hides the lower half.
    im, d = canvas(w, 20)
    d.rounded_rectangle([2, 0, w - 3, 11], radius=3, fill=CHAIR, outline=INK)
    d.rounded_rectangle([4, 2, w - 5, 9], radius=2, fill=CHAIR_L)
    d.line([(6, 3), (w - 7, 3)], fill=hexc('8a9ac0'))
    d.rectangle([0, 8, 2, 14], fill=CHAIR_D, outline=INK)
    d.rectangle([w - 3, 8, w - 1, 14], fill=CHAIR_D, outline=INK)
    d.rounded_rectangle([3, 12, w - 4, 15], radius=1, fill=CHAIR, outline=INK)
    d.rectangle([w // 2 - 1, 16, w // 2, 17], fill=GREY_D)
    d.line([(3, 18), (w - 4, 18)], fill=INK)
    for x in (2, w // 2 - 1, w - 4):
        d.rectangle([x, 18, x + 1, 19], fill=INK)
    return im


def chair_empty(w=22):
    # the chair of a desk with no agent: the same chair with a hard hat hung on the top of its back (the
    # engine draws it six pixels higher than a worked chair, so it reads as pushed back from the desk)
    im = chair(w)
    d = ImageDraw.Draw(im)
    d.rectangle([w - 11, 0, w - 4, 3], fill=HATS[1], outline=HATS_D[1])
    d.rectangle([w - 12, 4, w - 3, 5], fill=HATS_D[1], outline=INK)
    d.line([(w - 9, 1), (w - 8, 1)], fill=WHITE)
    d.point((w - 7, 2), fill=WHITE)
    return im


def plant(h=30):
    # 14 by h, taller than a worker (22 px figure): terracotta pot, stem and big leaves
    im, d = canvas(14, h)
    d.rectangle([3, h - 8, 10, h - 1], fill=hexc('b8603c'), outline=hexc('7a3a20'))
    d.rectangle([3, h - 8, 10, h - 7], fill=hexc('d07a50'))
    d.rectangle([6, h - 16, 7, h - 8], fill=GREEN_D)
    for (x0, y0, x1, y1, c) in ((0, h - 20, 7, h - 10, GREEN), (6, h - 19, 13, h - 9, GREEN_L),
                                (1, h - 27, 8, h - 16, GREEN_L), (5, 0, 12, 11, GREEN), (3, 6, 10, 16, GREEN_L)):
        d.ellipse([x0, max(0, y0), x1, y1], fill=c, outline=GREEN_D)
    return im


def cabinet():
    # 16 by 30 filing cabinet with three drawers
    im, d = canvas(16, 30)
    d.rectangle([0, 0, 15, 29], fill=GREY, outline=INK)
    for k in range(3):
        d.rectangle([2, 2 + k * 9, 13, 8 + k * 9], fill=GREY_L, outline=GREY_D)
        d.rectangle([6, 4 + k * 9, 9, 5 + k * 9], fill=GREY_D)
    return im


def plank_img(vertical):
    # one 16 px tile of the plank path, floor boards laid along the way: four boards of three pixels with a
    # dark seam between, a butt joint at a different place in each board (the tile repeats), a nail pair at
    # every joint and a knot. A vertical path is the same tile turned.
    im, d = canvas(16, 16)
    d.rectangle([0, 0, 15, 15], fill=hexc('3e2a16'))
    tone = ['b48a56', 'a47c4c', 'bc9260', 'aa8250']
    joints = [5, 12, 2, 9]
    for k in range(4):
        y = k * 4
        d.rectangle([0, y, 15, y + 2], fill=hexc(tone[k]))
        d.line([(0, y), (15, y)], fill=hexc('d0a874'))
        j = joints[k]
        d.line([(j, y), (j, y + 3)], fill=hexc('3e2a16'))
        d.point((j - 2, y + 1), fill=INK)
        d.point((j + 2, y + 1), fill=INK)
        d.point(((j + 7) % 16, y + 1), fill=hexc('7a5832'))
    return im.rotate(90) if vertical else im


def cabin(wt, ht, items, night=False):
    """Baked cabin of wt by ht tiles (ht is CABIN_T). Rows: roof 1 (carries the name board), back wall
    WALL_T, floor, front wall 1 with a real door 2 tiles wide. Returns the image, the pixel rect of the
    floor, the door x and the pixel rect of the name board."""
    w, h = wt * T, ht * T
    im, d = canvas(w, h)
    wb = (1 + WALL_T) * T      # bottom of the back wall
    d.rectangle([0, 0, w - 1, T - 1], fill=ROOF)
    for x in range(0, w, 4):
        d.line([(x, 0), (x, T - 1)], fill=ROOF_L)
    d.line([(0, T - 1), (w - 1, T - 1)], fill=ROOF_D)
    d.line([(0, T - 2), (w - 1, T - 2)], fill=ROOF_D)
    # back wall, warm planks above a darker skirting
    d.rectangle([0, T, w - 1, wb - 1], fill=WALL)
    for y in range(T + 7, wb, 8):
        d.line([(T, y), (w - T - 1, y)], fill=WALL_D)
    d.rectangle([T, wb - 5, w - T - 1, wb - 1], fill=WOOD)
    d.line([(T, wb - 5), (w - T - 1, wb - 5)], fill=WOOD_D)
    # floor planks
    fy0, fy1 = wb, (ht - 1) * T
    d.rectangle([T, fy0, w - T - 1, fy1 - 1], fill=FLOOR)
    for y in range(fy0 + 8, fy1, 8):
        d.line([(T, y), (w - T - 1, y)], fill=FLOOR_D)
    for y in range(fy0, fy1, 8):
        for x in range(T + (y // 8 % 3) * 9, w - T, 27):
            d.line([(x, y), (x, y + 7)], fill=FLOOR_D)
    d.line([(T, fy0), (w - T - 1, fy0)], fill=hexc('7a5834'))
    d.line([(T, fy0 + 1), (w - T - 1, fy0 + 1)], fill=hexc('a88050'))
    # side walls, full height
    for x0 in (0, w - T):
        d.rectangle([x0, T, x0 + T - 1, h - 1], fill=WOOD)
        for y in range(T + 5, h, 8):
            d.line([(x0, y), (x0 + T - 1, y)], fill=WOOD_D)
        d.line([(x0 + (0 if x0 == 0 else T - 1), T), (x0 + (0 if x0 == 0 else T - 1), h - 1)], fill=WOOD_D)
        d.line([(x0 + (T - 1 if x0 == 0 else 0), T), (x0 + (T - 1 if x0 == 0 else 0), h - 1)], fill=WOOD_L)
    # front wall with a real door: frame, leaf with panels, handle, step
    dx = (w // 2 // T) * T - T
    fy = (ht - 1) * T
    d.rectangle([0, fy, w - 1, h - 1], fill=WOOD)
    for x in range(0, w, 8):
        d.line([(x, fy), (x, h - 1)], fill=WOOD_D)
    d.line([(0, fy), (w - 1, fy)], fill=WOOD_L)
    # the door is a gap in the front wall (F1): the floor shows through it, a doormat lies just inside, a
    # metal step closes the bottom edge, two door posts stand at the sides, and the leaf stands open
    # beside the gap on the left, upright, one worker (about 30 px) high, with a window and a handle
    gl, gr = dx, dx + 2 * T - 1
    d.rectangle([gl, fy, gr, h - 5], fill=hexc('e0c088') if night else FLOOR)
    for y in range(fy + 3, h - 4, 8):
        d.line([(gl, y), (gr, y)], fill=hexc('b89458') if night else FLOOR_D)
    d.rectangle([gl + 4, fy + 2, gr - 4, fy + 8], fill=hexc('4a3220'), outline=hexc('2a1c10'))
    for x in range(gl + 6, gr - 5, 3):
        d.line([(x, fy + 3), (x, fy + 7)], fill=hexc('6a4a30'))
    d.rectangle([gl, h - 4, gr, h - 1], fill=GREY_L, outline=GREY_D)
    for x in range(gl + 2, gr - 2, 4):
        d.line([(x, h - 3), (x + 1, h - 2)], fill=GREY_D)
    for x0 in (gl - 3, gr + 1):
        d.rectangle([x0, fy - 3, x0 + 2, h - 1], fill=WOOD_D, outline=INK)
    lx0, ly0 = gl - 17, h - 30
    d.rectangle([lx0, ly0, lx0 + 11, h - 1], fill=hexc('3c78c8'), outline=hexc('1c3a70'))
    d.rectangle([lx0 + 2, ly0 + 2, lx0 + 9, ly0 + 12], fill=hexc('8ab4e8'), outline=hexc('1c3a70'))
    d.line([(lx0 + 3, ly0 + 3), (lx0 + 5, ly0 + 3)], fill=WHITE)
    d.rectangle([lx0 + 2, ly0 + 15, lx0 + 9, h - 4], outline=hexc('1c3a70'))
    d.rectangle([lx0 + 9, ly0 + 14, lx0 + 10, ly0 + 16], fill=YEL, outline=INK)
    for y in (ly0 + 3, h - 6):
        d.point((lx0, y), fill=INK)
    # name board on the roof: dark plate, light face, two text lines are set by the composer
    bx0, by0, bx1, by1 = 10, 2, w - 11, T + 5
    d.rectangle([bx0, by0, bx1, by1], fill=hexc('3a2a18'), outline=INK)
    d.rectangle([bx0 + 2, by0 + 2, bx1 - 2, by1 - 2], fill=hexc('e8dcb8'))
    # things on the back wall, left to right, centred in the wall
    x = T + 4
    for it in items:
        im2 = it(night) if it.__name__ == 'win' else it()
        y = T + 8 + (WALL_T * T - 8 - im2.height - 5) // 2 + 4
        if it.__name__ == 'hooks':
            y = T + 8 + 2
        im.alpha_composite(im2, (x, y))
        x += im2.width + 6
    return im, (T, fy0, w - T, fy1), dx, (bx0, by0, bx1 - bx0 + 1, by1 - by0 + 1)

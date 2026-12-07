# The modules of the station (night run NR, turn NR.18, step P.1, brief 5.3): the wall things of the back
# wall (a wide window onto the stars, control panels, a hydroponics rack, lockers, a wall clock with two hands),
# the hydroponics tower as tall as the crew, and the module itself (rounded bulkheads, a wide window in a solid
# back wall, a deck floor, a hatch gap with a mat and the hatch leaf standing open beside it). Own drawings, no
# pack, nothing downloaded. Needs Pillow. LF, pure ASCII.
import random
from PIL import Image, ImageDraw
import place_art as A
import place_station_art as S
from place_art import canvas, hexc, INK, WHITE, GREY, GREY_D, GREY_L, GREEN, GREEN_D, GREEN_L

T = 16
WALL_T = S.WALL_T
ROOM_T = S.ROOM_T


def window(w=44, h=34, seed=0):
    # a wide window onto the stars with a frame, a strut in the middle and the limb of the planet low in the pane
    im, d = canvas(w, h)
    rnd = random.Random(40 + seed)
    d.rectangle([0, 0, w - 1, h - 1], fill=hexc('8a96a8'), outline=INK)
    d.rectangle([3, 3, w - 4, h - 4], fill=hexc('070c1c'))
    for _ in range(26):
        d.point((rnd.randrange(4, w - 4), rnd.randrange(4, h - 4)), fill=hexc(rnd.choice(['c8d4ec', '8a9ab8', 'f0f4ff'])))
    d.ellipse([w // 2 - 6, h - 12, w + 22, h + 30], fill=hexc('2a6a9c'), outline=hexc('3a78b8'))
    d.ellipse([w // 2 + 4, h - 8, w + 14, h + 20], fill=hexc('2a7a6a'))
    d.line([(w // 2, 3), (w // 2, h - 4)], fill=hexc('8a96a8'), width=2)
    d.line([(4, 5), (9, 5)], fill=hexc('e8f0ff'))
    d.rectangle([2, h - 3, w - 3, h - 2], fill=hexc('5a6678'))
    return im


def control_panels(seed=0):
    # 24 by 28: two panels of dials and lit keys, one amber lamp and one red
    im, d = canvas(24, 28)
    d.rectangle([0, 0, 23, 27], fill=hexc('3a4454'), outline=INK)
    d.rectangle([2, 2, 21, 12], fill=hexc('10141c'))
    d.line([(3, 8), (7, 5), (11, 9), (15, 4), (20, 7)], fill=hexc('5ae070'))
    for k in range(3):
        d.ellipse([3 + k * 7, 15, 8 + k * 7, 20], fill=hexc('c4ccd8'), outline=INK)
        d.line([(5 + k * 7, 17), (6 + k * 7, 15 + (k + seed) % 2)], fill=INK)
    cols = ['3cc8c0'] * 8
    cols[(seed * 3 + 1) % 8] = 'f5b841'
    cols[(seed * 5 + 6) % 8] = 'ff6b6b'
    for i, c in enumerate(cols):
        d.rectangle([3 + (i % 4) * 5, 22 + (i // 4) * 3, 5 + (i % 4) * 5, 23 + (i // 4) * 3], fill=hexc(c))
    return im


def hydro_rack(seed=0):
    # 26 by 30: a hydroponics rack of three trays under pink grow strips, with leafy plants in each tray
    im, d = canvas(26, 30)
    d.rectangle([0, 0, 25, 29], fill=hexc('4a5668'), outline=INK)
    for k in range(3):
        y = 2 + k * 9
        d.rectangle([2, y, 23, y + 1], fill=hexc('e070e0'))
        d.rectangle([2, y + 2, 23, y + 8], fill=hexc('20303c'))
        d.rectangle([2, y + 6, 23, y + 8], fill=hexc('5a6678'))
        for x in range(3 + (k + seed) % 3, 23, 5):
            d.ellipse([x, y + 3, x + 4, y + 7], fill=GREEN if (x + k) % 2 else GREEN_L, outline=GREEN_D)
    return im


def lockers():
    # 16 by 28: two tall lockers, vents and a handle each, one door ajar
    im, d = canvas(16, 28)
    d.rectangle([0, 0, 15, 27], fill=hexc('7a8698'), outline=INK)
    d.line([(8, 1), (8, 26)], fill=INK)
    for x0 in (1, 9):
        for y in (3, 5, 7):
            d.line([(x0 + 1, y), (x0 + 5, y)], fill=hexc('3a4454'))
        d.rectangle([x0 + 5, 14, x0 + 6, 17], fill=hexc('2a3444'))
    d.rectangle([9, 1, 15, 26], fill=hexc('96a2b4'), outline=INK)
    return im


def wall_clock():
    # 14 by 14: a round wall clock with two hands of two colours for two time zones, and two lamps
    im, d = canvas(14, 14)
    d.ellipse([0, 0, 13, 13], fill=hexc('e8ecf0'), outline=INK)
    d.line([(7, 7), (7, 2)], fill=hexc('1c2430'))
    d.line([(7, 7), (10, 9)], fill=hexc('1c2430'))
    d.line([(7, 7), (4, 4)], fill=hexc('e04838'))
    for (x, y) in ((7, 1), (12, 7), (7, 12), (1, 7)):
        d.point((x, y), fill=hexc('5a6678'))
    return im


WALL_THINGS = {'window': window, 'control panels': control_panels, 'hydroponics rack': hydro_rack,
               'lockers': lockers, 'wall clock': wall_clock}


def tower(label=True):
    """28 by 36, as tall as a crew member: a hydroponics tower, a post with three pink lit rings and leafy
    plants, standing in a grey base."""
    im, d = canvas(28, 36)
    d.rectangle([13, 4, 14, 28], fill=hexc('5a6678'))
    for k in range(3):
        y = 3 + k * 9
        d.rectangle([4, y, 23, y + 1], fill=hexc('e070e0'))
        for (cx, cy, rx, ry, c) in ((7, y + 5, 4, 3, GREEN), (20, y + 5, 4, 3, GREEN_L), (13, y + 4, 3, 4, GREEN), (10, y + 7, 3, 2, GREEN_L),
                                    (17, y + 7, 3, 2, GREEN)):
            d.ellipse([cx - rx, cy - ry, cx + rx, cy + ry], fill=c, outline=GREEN_D)
    d.rectangle([2, 28, 25, 35], fill=hexc('6a7688'), outline=INK)
    d.rectangle([2, 28, 25, 29], fill=hexc('96a2b4'))
    return im


def module(wt, ht, items, night=False, seed=0):
    """A module of wt by ht tiles: a header with the name board, a solid back wall WALL_T tiles high with its
    wall things and the wide window, a deck floor with a teal line, rounded bulkheads at the sides, a front
    bulkhead with a hatch gap, a mat and the hatch leaf standing open beside it. Returns the image, the hatch x
    and the board rect. The corners of the module are rounded."""
    w, h = wt * T, ht * T
    im, d = canvas(w, h)
    wb = (1 + WALL_T) * T
    fy = (ht - 1) * T
    d.rectangle([0, 0, w - 1, T - 1], fill=hexc('4a5668'))
    d.line([(0, T - 1), (w - 1, T - 1)], fill=hexc('1c2430'))
    d.line([(0, 0), (w - 1, 0)], fill=hexc('b8c4d4'))
    d.rectangle([T, T, w - T - 1, wb - 1], fill=hexc('5a6a80'))
    for x in range(T, w - T, 20):
        d.line([(x, T), (x, wb - 6)], fill=hexc('4e5e74'))
    d.line([(T, T + 7), (w - T - 1, T + 7)], fill=hexc('7a8aa0'))
    d.rectangle([T, wb - 5, w - T - 1, wb - 1], fill=hexc('3a4454'))
    d.rectangle([T, wb, w - T - 1, fy - 1], fill=hexc('a2acba'))
    for ty in range((fy - wb) // T):
        for tx in range((w - 2 * T) // T):
            if (tx + ty) % 2 == 0:
                d.rectangle([T + tx * T, wb + ty * T, T + tx * T + T - 1, wb + ty * T + T - 1], fill=hexc('9aa4b2'))
    d.rectangle([T + 3, wb + 3, w - T - 4, fy - 4], outline=hexc('3cc8c0'))
    for x0 in (0, w - T):
        d.rectangle([x0, T, x0 + T - 1, h - 1], fill=hexc('6a7688'))
        d.rectangle([x0, T, x0 + T - 1, T + 4], fill=hexc('b8c4d4'))
        d.line([(x0, T + 5), (x0 + T - 1, T + 5)], fill=hexc('3a4454'))
        for y in range(T + 9, h - 6, 14):
            d.ellipse([x0 + 4, y, x0 + 11, y + 8], fill=hexc('3a4454'), outline=hexc('2a3444'))
            d.point((x0 + 6, y + 2), fill=hexc('b8c4d4'))
        d.line([(x0 + 1, T + 5), (x0 + 1, h - 1)], fill=hexc('96a2b4'))
    dx = (w // 2 // T) * T - T
    d.rectangle([0, fy, w - 1, h - 1], fill=hexc('6a7688'))
    d.rectangle([0, fy, w - 1, fy + 4], fill=hexc('b8c4d4'))
    d.line([(0, fy + 5), (w - 1, fy + 5)], fill=hexc('3a4454'))
    for x in range(T, w, 24):
        d.line([(x, fy + 6), (x, h - 2)], fill=hexc('4a5668'))
    for x in range(0, w, 8):
        d.polygon([(x, h - 1), (x + 4, h - 1), (x + 8, h - 4), (x + 4, h - 4)], fill=S.TEAL_D)
    gl, gr = dx, dx + 2 * T - 1
    d.rectangle([gl, fy, gr, h - 1], fill=hexc('a2acba'))
    d.rectangle([gl + 3, h - 8, gr - 3, h - 3], fill=hexc('1c2430'), outline=INK)
    for x in range(gl + 3, gr - 6, 8):
        d.polygon([(x, h - 3), (x + 4, h - 3), (x + 8, h - 8), (x + 4, h - 8)], fill=S.TEAL_D)
    for x0 in (gl - 3, gr + 1):
        d.rectangle([x0, fy - 2, x0 + 2, h - 1], fill=hexc('b8c4d4'), outline=INK)
    lx0, ly0 = gl - 19, h - 32
    d.ellipse([lx0, ly0, lx0 + 15, h - 1], fill=hexc('7a8698'), outline=INK)
    d.ellipse([lx0 + 3, ly0 + 3, lx0 + 12, h - 4], fill=hexc('566274'))
    d.line([(lx0 + 4, ly0 + 15), (lx0 + 11, ly0 + 15)], fill=hexc('c4ccd8'), width=2)
    d.line([(lx0 + 7, ly0 + 11), (lx0 + 7, ly0 + 19)], fill=hexc('c4ccd8'), width=2)
    bx0, by0, bx1, by1 = 10, 2, w - 11, T + 5
    d.rectangle([bx0, by0, bx1, by1], fill=hexc('14181e'), outline=INK)
    d.rectangle([bx0 + 2, by0 + 2, bx1 - 2, by1 - 2], fill=hexc('e8ecf0'))
    avail = w - 2 * T - 6
    ims = [WALL_THINGS[k](seed) if k in ('control panels', 'hydroponics rack') else WALL_THINGS[k]() for k in items]
    sw = sum(i.width for i in ims)
    gap = max(2, min(6, (avail - sw) // max(1, len(ims) - 1)))
    total = sw + gap * (len(ims) - 1)
    x = T + max(3, (w - 2 * T - total) // 2)
    for k, im2 in zip(items, ims):
        y = T + 9 + (WALL_T * T - 9 - im2.height - 4) // 2
        if k == 'wall clock':
            y = T + 12
        im.alpha_composite(im2, (x, y))
        x += im2.width + gap
    mask = Image.new('L', (w, h), 0)
    ImageDraw.Draw(mask).rounded_rectangle([0, 0, w - 1, h - 1], radius=9, fill=255)
    im.putalpha(Image.composite(im.getchannel('A'), Image.new('L', (w, h), 0), mask))
    if night:
        im = S.tint(im, (0.52, 0.60, 0.86), (4, 8, 22))
        d2 = ImageDraw.Draw(im)
        d2.rectangle([bx0, by0, bx1, by1], fill=hexc('0a1018'), outline=INK)
        d2.rectangle([bx0 + 2, by0 + 2, bx1 - 2, by1 - 2], fill=hexc('a8b8d0'))
    return im, dx, (bx0, by0, bx1 - bx0 + 1, by1 - by0 + 1)

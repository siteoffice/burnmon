# The bay of the war room (night run NR, turn NR.13, step P.1, brief 5.2): the wall things of the back wall,
# the plastic fern under a grow lamp, and the operations bay itself (low partitions, a solid back wall, a
# concrete floor with a yellow bay line, a door gap with a hazard mat, the barrier leaf standing open). Own
# drawings, no pack, nothing downloaded. Functions with text return (image, texts) in 1x pixels.
# Needs Pillow. LF, pure ASCII.
from PIL import Image, ImageDraw
import place_art as A
import place_war_room_art as W
from place_art import canvas, hexc, INK, WHITE, GREY, GREY_D, GREY_L, GREEN, GREEN_D, GREEN_L, RED

T = 16
WALL_T = W.WALL_T
ROOM_T = W.ROOM_T
SIGN_INK = W.SIGN_INK


def status_board():
    # 30 by 28: a status board with a grid of lamps, one amber, one red
    im, d = canvas(30, 28)
    d.rectangle([0, 0, 29, 27], fill=hexc('2a303a'), outline=INK)
    d.rectangle([2, 2, 27, 25], fill=hexc('10141c'))
    cols = ['5ae070', '5ae070', 'f5b841', '5ae070', '5ae070', '5ae070', 'ff6b6b', '5ae070', '5ae070', '5ae070',
            '5ae070', '5ae070', '5ae070', 'f5b841', '5ae070', '5ae070']
    for i, c in enumerate(cols):
        x, y = 5 + (i % 4) * 6, 5 + (i // 4) * 5
        d.rectangle([x, y, x + 3, y + 2], fill=hexc(c))
        d.point((x, y), fill=WHITE)
    d.rectangle([2, 24, 27, 25], fill=hexc('3a424e'))
    return im


def red_phone():
    # 40 by 28 with a plate under a glass dome: the red telephone. Text: break glass for rollback
    im, d = canvas(40, 30)
    d.rectangle([8, 0, 31, 17], fill=hexc('bcdcec'), outline=hexc('5a7a8c'))
    d.rectangle([10, 2, 29, 15], fill=hexc('d8f0fa'))
    d.line([(11, 3), (14, 3)], fill=WHITE)
    d.rectangle([13, 9, 26, 15], fill=hexc('d03828'), outline=hexc('7a1c14'))
    d.rectangle([12, 6, 27, 8], fill=hexc('e04838'), outline=hexc('7a1c14'))
    d.rectangle([17, 11, 22, 13], fill=hexc('f4d8d0'))
    d.rectangle([6, 17, 33, 19], fill=hexc('8a94a4'), outline=INK)
    d.rectangle([0, 20, 39, 29], fill=hexc('e8e4d0'), outline=hexc('5a6676'))
    return im, [(2, 20, 36, 5, 'break glass', SIGN_INK), (2, 25, 36, 5, 'for rollback', SIGN_INK)]


def key_cabinet():
    # 26 by 28: a steel key cabinet, its door ajar a hand's width, rows of hooks and keys
    im, d = canvas(26, 28)
    d.rectangle([0, 0, 25, 27], fill=hexc('6a7688'), outline=INK)
    d.rectangle([3, 3, 22, 24], fill=hexc('1c2028'))
    for y in (7, 13, 19):
        d.line([(5, y), (20, y)], fill=hexc('4a5260'))
        for x in range(6, 20, 3):
            d.line([(x, y), (x, y + 3)], fill=hexc('d4b850' if (x + y) % 2 else 'b8bcc4'))
    d.rectangle([14, 2, 25, 26], fill=hexc('8a94a8'), outline=INK)
    d.rectangle([16, 12, 17, 15], fill=hexc('2a303a'))
    return im


def headsets():
    # 22 by 26: a hook rail with three headsets on their hooks
    im, d = canvas(22, 26)
    d.rectangle([0, 0, 21, 2], fill=hexc('3a424e'), outline=INK)
    for x0 in (1, 8, 15):
        d.line([(x0 + 3, 3), (x0 + 3, 6)], fill=GREY_D)
        d.arc([x0, 5, x0 + 6, 14], 180, 360, fill=hexc('9aa4b4'), width=1)
        d.rectangle([x0 - 1, 9, x0 + 1, 15], fill=hexc('2a303a'), outline=hexc('9aa4b4'))
        d.rectangle([x0 + 5, 9, x0 + 7, 15], fill=hexc('2a303a'), outline=hexc('9aa4b4'))
        d.line([(x0 - 1, 15), (x0 + 1, 21)], fill=hexc('9aa4b4'))
        d.point((x0 + 1, 21), fill=WHITE)
    return im


def paper_map():
    # 26 by 24: a paper map pinned flat, with a coffee ring on it
    im, d = canvas(26, 24)
    d.rectangle([0, 0, 25, 23], fill=hexc('e4dcc0'), outline=hexc('7a6a48'))
    d.polygon([(3, 6), (9, 3), (14, 8), (11, 14), (5, 13)], fill=hexc('a8c490'), outline=hexc('5a7a48'))
    d.polygon([(14, 12), (21, 9), (23, 16), (17, 20)], fill=hexc('a8c490'), outline=hexc('5a7a48'))
    d.line([(4, 18), (22, 5)], fill=hexc('c84a3c'))
    d.ellipse([13, 3, 22, 12], outline=hexc('8a5a30'))
    d.arc([14, 4, 21, 11], 20, 300, fill=hexc('6a4020'))
    for p in ((2, 1), (23, 1), (2, 21), (23, 21)):
        d.point(p, fill=hexc('c84a3c'))
    return im


WALL_THINGS = {'status board': (status_board, 30), 'red telephone': (red_phone, 40), 'key cabinet': (key_cabinet, 26),
               'headsets': (headsets, 22), 'paper map': (paper_map, 26)}


def fern(label=True):
    """22 by 36, as tall as a worker: a plastic fern in a grey tub under a grow lamp on an arm; a plate
    "morale" on the tub. Returns (image, texts)."""
    im, d = canvas(22, 36)
    d.rectangle([2, 0, 20, 1], fill=hexc('3a424e'))
    d.line([(11, 1), (11, 4)], fill=GREY_D)
    d.polygon([(5, 4), (17, 4), (20, 8), (2, 8)], fill=hexc('c050c0'), outline=hexc('5a2060'))
    for i in range(5):
        layer = Image.new('RGBA', (22, 36), (0, 0, 0, 0))
        ImageDraw.Draw(layer).polygon([(2 - i, 9), (20 + i, 9), (22, 30), (0, 30)], fill=(230, 110, 230, 10))
        im.alpha_composite(layer)
    d = ImageDraw.Draw(im)
    d.rectangle([4, 26, 17, 35], fill=hexc('5a6068'), outline=INK)
    d.rectangle([4, 26, 17, 27], fill=hexc('7a8088'))
    for (x, y, dx) in ((11, 25, 0), (11, 25, -8), (11, 25, 8), (11, 25, -4), (11, 25, 5)):
        d.line([(x, y), (x + dx // 2, y - 10)], fill=GREEN_D)
        d.line([(x + dx // 2, y - 10), (x + dx, y - 6 + abs(dx) // 3)], fill=GREEN_D)
    for (cx, cy, rx, ry, c) in ((6, 15, 4, 2, GREEN), (16, 15, 4, 2, GREEN_L), (11, 10, 3, 5, GREEN), (4, 21, 4, 2, GREEN_L),
                                (18, 21, 4, 2, GREEN), (8, 11, 2, 4, GREEN_L), (14, 12, 2, 4, GREEN)):
        d.ellipse([cx - rx, cy - ry, cx + rx, cy + ry], fill=c, outline=GREEN_D)
    d.rectangle([5, 29, 16, 34], fill=hexc('e8e4d0'))
    return im, ([(5, 29, 12, 5, 'morale', SIGN_INK)] if label else [])


def room(wt, ht, items, night=False):
    """An operations bay of wt by ht tiles: a header with the name board, a solid back wall WALL_T tiles high
    with its wall things, a concrete floor with a yellow bay line, low steel partitions at the sides and in
    front, a door gap with a hazard mat and the barrier leaf standing open beside it. Returns the image, the
    door x, the board rect and the texts of the wall things."""
    w, h = wt * T, ht * T
    im, d = canvas(w, h)
    wb = (1 + WALL_T) * T
    fy = (ht - 1) * T
    trim = hexc('2a303a')
    d.rectangle([0, 0, w - 1, T - 1], fill=trim)
    d.line([(0, T - 1), (w - 1, T - 1)], fill=hexc('14181e'))
    d.line([(0, 0), (w - 1, 0)], fill=hexc('5a6676'))
    d.rectangle([T, T, w - T - 1, wb - 1], fill=hexc('3e5058'))
    for x in range(T, w - T, 24):
        d.line([(x, T), (x, wb - 6)], fill=hexc('36464e'))
    d.line([(T, T + 7), (w - T - 1, T + 7)], fill=hexc('5a6a72'))
    d.line([(T, T + 8), (w - T - 1, T + 8)], fill=hexc('2a363c'))
    for x in range(T + 6, w - T, 24):
        d.point((x, T + 3), fill=hexc('8a96a0'))
    d.rectangle([T, wb - 5, w - T - 1, wb - 1], fill=hexc('2a303a'))
    d.line([(T, wb - 5), (w - T - 1, wb - 5)], fill=hexc('5a6676'))
    d.rectangle([T, wb, w - T - 1, fy - 1], fill=hexc('8a9098'))
    for ty in range((fy - wb) // T):
        for tx in range((w - 2 * T) // T):
            if (tx + ty) % 2 == 0:
                d.rectangle([T + tx * T, wb + ty * T, T + tx * T + T - 1, wb + ty * T + T - 1], fill=hexc('868c94'))
    d.rectangle([T + 3, wb + 3, w - T - 4, fy - 4], outline=hexc('d8aa20'))
    for x0 in (0, w - T):
        d.rectangle([x0, T, x0 + T - 1, h - 1], fill=hexc('4a5260'))
        d.rectangle([x0, T, x0 + T - 1, T + 4], fill=hexc('8a96a8'))
        d.line([(x0, T + 5), (x0 + T - 1, T + 5)], fill=hexc('2a303a'))
        for y in range(T + 9, h - 6, 14):
            d.rectangle([x0 + 5, y, x0 + 10, y + 8], fill=hexc('3a424e'), outline=hexc('2a303a'))
        d.line([(x0 + 1, T + 5), (x0 + 1, h - 1)], fill=hexc('7a8698'))
    dx = (w // 2 // T) * T - T
    d.rectangle([0, fy, w - 1, h - 1], fill=hexc('4a5260'))
    d.rectangle([0, fy, w - 1, fy + 4], fill=hexc('8a96a8'))
    d.line([(0, fy + 5), (w - 1, fy + 5)], fill=hexc('2a303a'))
    for x in range(T, w, 24):
        d.line([(x, fy + 6), (x, h - 2)], fill=hexc('3a424e'))
    for x in range(0, w, 8):
        d.polygon([(x, h - 1), (x + 4, h - 1), (x + 8, h - 4), (x + 4, h - 4)], fill=W.HAZ_Y)
    gl, gr = dx, dx + 2 * T - 1
    d.rectangle([gl, fy, gr, h - 1], fill=hexc('8a9098'))
    d.rectangle([gl + 3, h - 8, gr - 3, h - 3], fill=W.HAZ_K, outline=hexc('14181e'))
    for x in range(gl + 3, gr - 6, 8):
        d.polygon([(x, h - 3), (x + 4, h - 3), (x + 8, h - 8), (x + 4, h - 8)], fill=W.HAZ_Y)
    for x0 in (gl - 3, gr + 1):
        d.rectangle([x0, fy - 2, x0 + 2, h - 1], fill=hexc('8a94a4'), outline=INK)
    lx0, ly0 = gl - 17, h - 30
    d.rectangle([lx0, ly0, lx0 + 11, h - 1], fill=hexc('6a7688'), outline=INK)
    for k in range(3):
        d.polygon([(lx0 + 1, ly0 + 2 + k * 9), (lx0 + 5, ly0 + 2 + k * 9), (lx0 + 10, ly0 + 8 + k * 9),
                   (lx0 + 6, ly0 + 8 + k * 9)], fill=W.HAZ_Y)
    d.rectangle([lx0 + 9, ly0 + 14, lx0 + 10, ly0 + 16], fill=hexc('c8ced8'), outline=INK)
    bx0, by0, bx1, by1 = 10, 2, w - 11, T + 5
    d.rectangle([bx0, by0, bx1, by1], fill=hexc('14181e'), outline=INK)
    d.rectangle([bx0 + 2, by0 + 2, bx1 - 2, by1 - 2], fill=hexc('e8e4d0'))
    avail = w - 2 * T - 6
    ims = [WALL_THINGS[k][0]() for k in items]
    texts_w = []
    ims = [(i[0], i[1]) if isinstance(i, tuple) else (i, []) for i in ims]
    sw = sum(i[0].width for i in ims)
    gap = max(2, min(6, (avail - sw) // max(1, len(ims) - 1)))
    total = sw + gap * (len(ims) - 1)
    x = T + max(3, (w - 2 * T - total) // 2)
    for k, (im2, tx) in zip(items, ims):
        y = T + 9 + (WALL_T * T - 9 - im2.height - 6) // 2
        im.alpha_composite(im2, (x, y))
        for (a, b, c, e, t, col) in tx:
            texts_w.append((x + a, y + b, c, e, t, col))
        x += im2.width + gap
    if night:
        im = W.tint(im, (0.55, 0.34, 0.38), (14, 4, 8))
        d2 = ImageDraw.Draw(im)
        d2.rectangle([bx0, by0, bx1, by1], fill=hexc('140a0c'), outline=INK)
        d2.rectangle([bx0 + 2, by0 + 2, bx1 - 2, by1 - 2], fill=hexc('c8a0a0'))
    return im, dx, (bx0, by0, bx1 - bx0 + 1, by1 - by0 + 1), texts_w

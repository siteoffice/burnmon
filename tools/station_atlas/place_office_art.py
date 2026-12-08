# Parts of the office place (night run NR, turn NR.08, step P.1): people, desks, rooms, wall things and
# the landmarks, all drawn at 1x on the 16 px tile grid for ZND, CC0. Own drawings, no pack, nothing
# downloaded. place_office.py composes them. Landmark functions return (image, texts) where texts is a
# list of (x, y, w, h, text, colour) in 1x pixels that the composer sets as real text after scaling.
# Needs Pillow. LF, pure ASCII.
import random
from PIL import Image, ImageDraw
import place_art as A
from place_art import canvas, hexc, INK, WHITE, GREY, GREY_D, GREY_L, GREEN, GREEN_D, GREEN_L, RED, YEL

T = 16
WALL_T = 3
ROOM_T = 9
DARK_INK = hexc('1c2430')
SIGN, SIGN_INK = hexc('f4f0e0'), hexc('2a2a30')

# ---------------------------------------------------------------- ground and edges


def carpet(w, h, rnd):
    # grey blue carpet tiles of 16 px, each a hair lighter or darker, seams, a fine fibre speckle
    im = Image.new('RGBA', (w, h), hexc('6c7a8e'))
    d = ImageDraw.Draw(im)
    for ty in range(h // T):
        for tx in range(w // T):
            k = rnd.choice(['6c7a8e', '70808f', '687688', '6e7c92'])
            d.rectangle([tx * T, ty * T, tx * T + T - 1, ty * T + T - 1], fill=hexc(k))
    for x in range(0, w, T):
        d.line([(x, 0), (x, h - 1)], fill=hexc('5c6a7e'))
    for y in range(0, h, T):
        d.line([(0, y), (w - 1, y)], fill=hexc('5c6a7e'))
    for _ in range(w * h // 30):
        d.point((rnd.randrange(w), rnd.randrange(h)), fill=hexc(rnd.choice(['7a8aa0', '5e6c80', '74849a'])))
    return im


def night_tint(im, f=(0.30, 0.34, 0.52), add=(4, 8, 22)):
    r, g, b, a = im.convert('RGBA').split()
    r = r.point(lambda v: int(v * f[0]) + add[0])
    g = g.point(lambda v: int(v * f[1]) + add[1])
    b = b.point(lambda v: int(v * f[2]) + add[2])
    return Image.merge('RGBA', (r, g, b, a))


def laminate(vertical, worn=False):
    # one 16 px tile of the corridor: three light boards, a butt joint in each, worn pale where people walk
    im, d = canvas(T, T)
    base = ['c8bca0', 'beb296', 'c4b89c']
    if worn:
        base = ['d6ccb2', 'ccc2a8', 'd2c8ae']
    d.rectangle([0, 0, 15, 15], fill=hexc('8a7e66'))
    joints = [5, 12, 9]
    for k in range(3):
        y = k * 5
        d.rectangle([0, y, 15, y + 3], fill=hexc(base[k]))
        d.line([(0, y), (15, y)], fill=hexc('e0d8c0' if worn else 'd4c8ac'))
        d.line([(joints[k], y), (joints[k], y + 4)], fill=hexc('8a7e66'))
    return im.rotate(90) if vertical else im


def wall_band(wt, night, rnd):
    """The outer wall at the top: a cornice, wide windows with a skyline behind them, pillars between."""
    w, h = wt * T, WALL_T * T
    im, d = canvas(w, h)
    sky_t, sky_b = ('0c1630', '2a3c6c') if night else ('8cc4ec', 'dcf0fa')
    gh = h - 12
    for y in range(gh):
        f = y / max(1, gh - 1)
        c = tuple(int(int(sky_t[i:i + 2], 16) * (1 - f) + int(sky_b[i:i + 2], 16) * f) for i in (0, 2, 4))
        d.line([(0, 6 + y), (w - 1, 6 + y)], fill=c + (255,))
    # far and near towers of the skyline, continuous across the band
    for layer, col, lo, hi in ((0, '2c3a5e' if night else '9ab4d0', 10, 22), (1, '1a2442' if night else '6e8aa8', 14, 30)):
        x = rnd.randrange(0, 6)
        while x < w:
            bw, bh = rnd.randrange(8, 18), rnd.randrange(lo, hi)
            d.rectangle([x, 6 + gh - bh, x + bw - 1, 6 + gh - 1], fill=hexc(col))
            if night:
                for yy in range(6 + gh - bh + 2, 6 + gh - 2, 4):
                    for xx in range(x + 2, x + bw - 2, 4):
                        if rnd.random() < 0.55:
                            d.rectangle([xx, yy, xx + 1, yy + 1], fill=hexc(rnd.choice(['f6dc80', 'f0c860', 'fff0b0'])))
            elif layer == 1:
                for yy in range(6 + gh - bh + 3, 6 + gh - 2, 5):
                    for xx in range(x + 2, x + bw - 2, 5):
                        d.point((xx, yy), fill=hexc('c8dcf0'))
            x += bw + rnd.randrange(0, 3)
    if not night:
        for cx in range(rnd.randrange(10, 30), w, 70):
            d.ellipse([cx, 10, cx + 20, 16], fill=hexc('f4fafe'))
    # cornice at the top, sill at the bottom, pillars every five tiles
    d.rectangle([0, 0, w - 1, 5], fill=hexc('3e4658'))
    d.line([(0, 5), (w - 1, 5)], fill=hexc('252b38'))
    d.line([(0, 0), (w - 1, 0)], fill=hexc('5a6478'))
    d.rectangle([0, h - 6, w - 1, h - 1], fill=hexc('9aa4b4'))
    d.line([(0, h - 6), (w - 1, h - 6)], fill=hexc('c4ccd8'))
    d.line([(0, h - 1), (w - 1, h - 1)], fill=hexc('5a6478'))
    for px in range(0, w, 5 * T):
        d.rectangle([px, 6, px + 5, h - 7], fill=hexc('7e8ba0'), outline=hexc('4e586c'))
        d.line([(px + 1, 6), (px + 1, h - 7)], fill=hexc('a4b0c4'))
    d.rectangle([w - 6, 6, w - 1, h - 7], fill=hexc('7e8ba0'), outline=hexc('4e586c'))
    # a thin glass reflection in each window
    for px in range(0, w, 5 * T):
        for k in (14, 34):
            xx = px + 8 + k
            if xx + 6 < w:
                d.line([(xx, 8), (xx - 6, 8 + 12)], fill=(255, 255, 255, 38))
    return im


def lift(state):
    """8 by 2 tiles, the lift in the bottom wall: the 4 wide doors of _lift_doors in a wide steel frame, with
    a floor number above, call buttons on both sides and a hand rail. Twice as wide as in NR.08 (review 8)."""
    w, h = 8 * T, 2 * T
    im, d = canvas(w, h)
    d.rectangle([0, 0, w - 1, h - 1], fill=hexc('5a6478'))
    d.rectangle([0, 0, w - 1, 3], fill=hexc('3e4658'))
    d.rectangle([0, h - 3, w - 1, h - 1], fill=hexc('3e4658'))
    d.rectangle([28, 2, w - 29, h - 1], fill=hexc('8a94a4'), outline=hexc('3e4658'))
    for bx in (12, w - 20):
        d.rectangle([bx, 8, bx + 7, 26], fill=hexc('14181e'), outline=hexc('8a94a4'))
        d.point((bx + 3, 13), fill=hexc('f0c030'))
        d.point((bx + 3, 19), fill=hexc('5ae070'))
    d.rectangle([w // 2 - 24, 4, w // 2 - 17, 8], fill=hexc('14181e'), outline=hexc('8a94a4'))
    d.point((w // 2 - 20, 6), fill=hexc('f0c030'))
    d.line([(4, h - 8), (24, h - 8)], fill=hexc('c8d0dc'))
    d.line([(w - 25, h - 8), (w - 5, h - 8)], fill=hexc('c8d0dc'))
    im.alpha_composite(_lift_doors(state), (w // 2 - 32, 0))
    return im


def _lift_doors(state):
    """4 by 2 tiles, the doors of the lift. open: doors parted, warm car inside. shut: two steel doors."""
    w, h = 4 * T, 2 * T
    im, d = canvas(w, h)
    d.rectangle([0, 0, w - 1, h - 1], fill=hexc('5a6478'))
    d.rectangle([0, 0, w - 1, 3], fill=hexc('3e4658'))
    d.rectangle([4, 6, w - 5, h - 1], fill=hexc('b4bcc8'), outline=hexc('4e586c'))
    # floor indicator above the doors
    d.rectangle([w // 2 - 7, 1, w // 2 + 6, 5], fill=hexc('14181e'), outline=hexc('8a94a4'))
    d.polygon([(w // 2 - 2, 4), (w // 2 + 2, 4), (w // 2, 2)], fill=hexc('5ae070'))
    if state == 'open':
        d.rectangle([8, 8, w - 9, h - 1], fill=hexc('e8c890'))
        d.rectangle([8, 8, w - 9, 11], fill=hexc('fff0c0'))
        d.rectangle([16, 12, w - 17, h - 1], fill=hexc('a07c4c'))
        d.rectangle([22, 14, w - 23, h - 3], fill=hexc('c49c64'))
        d.rectangle([8, 8, 15, h - 1], fill=hexc('98a2b0'), outline=hexc('4e586c'))
        d.rectangle([w - 16, 8, w - 9, h - 1], fill=hexc('98a2b0'), outline=hexc('4e586c'))
        d.line([(12, 9), (12, h - 2)], fill=hexc('c8d0dc'))
        d.line([(w - 12, 9), (w - 12, h - 2)], fill=hexc('c8d0dc'))
    else:
        for x0 in (8, w // 2):
            d.rectangle([x0, 8, x0 + w // 2 - 9, h - 1], fill=hexc('a4acb8'), outline=hexc('4e586c'))
            for xx in range(x0 + 3, x0 + w // 2 - 10, 4):
                d.line([(xx, 9), (xx, h - 2)], fill=hexc('b4bcc8'))
        d.line([(w // 2, 8), (w // 2, h - 1)], fill=hexc('3e4658'))
    d.rectangle([w - 4, 12, w - 2, 18], fill=hexc('14181e'))
    d.point((w - 3, 14), fill=hexc('f0c030'))
    d.point((w - 3, 16), fill=hexc('f0c030'))
    return im


def lift_mat():
    im, d = canvas(8 * T, 6)
    d.rectangle([2, 0, 8 * T - 3, 5], fill=hexc('3a424e'), outline=hexc('20262e'))
    for x in range(4, 8 * T - 4, 4):
        d.line([(x, 1), (x, 4)], fill=hexc('4c5666'))
    return im


# ---------------------------------------------------------------- people and desks

HAIR = [hexc('2a2018'), hexc('6a4020'), hexc('d4a850'), hexc('a84828')]
SHIRTS = [hexc('4a78c8'), hexc('f0f0e8'), hexc('4aa088'), hexc('8a68b8'), hexc('e08850'), hexc('8a94a4'),
          hexc('c85a5a'), hexc('3a4660')]
TROUSERS, SHOE = hexc('2c3444'), hexc('1a1a20')
LANYARD, BADGE = hexc('20a0c0'), hexc('f4f4f0')


def look(i):
    return {'hair': i % 4, 'shirt': (i * 3) % 8, 'skin': (i * 3 + i // 4) % 4}


def person(lk, pose, frame=0):
    """16 by 24. Poses: sit, wave, done, mug. A shirt, a lanyard with a badge, hair. Seated figures face the
    viewer and the desk hides the legs."""
    im, d = canvas(16, 24)
    sk, sh, hr = A.SKINS[lk['skin']], SHIRTS[lk['shirt']], HAIR[lk['hair']]
    standing = pose in ('wave', 'done')
    hy = -1 if pose == 'done' else 0
    d.rectangle([4, 1 + hy, 11, 4 + hy], fill=hr)
    d.rectangle([4, 4 + hy, 5, 7 + hy], fill=hr)
    d.rectangle([10, 4 + hy, 11, 7 + hy], fill=hr)
    d.rectangle([5, 5 + hy, 10, 9 + hy], fill=sk)
    d.point((6, 7 + hy), fill=INK)
    d.point((9, 7 + hy), fill=INK)
    d.line([(7, 9 + hy), (8, 9 + hy)], fill=hexc('8a4a3a'))
    d.rectangle([4, 10, 11, 16], fill=sh)
    d.line([(7, 10), (8, 10)], fill=sk)
    d.line([(6, 11), (6, 14)], fill=LANYARD)
    d.line([(9, 11), (9, 14)], fill=LANYARD)
    d.rectangle([7, 14, 8, 16], fill=BADGE, outline=GREY_D)
    if standing:
        d.rectangle([5, 17, 7, 21], fill=TROUSERS)
        d.rectangle([8, 17, 10, 21], fill=TROUSERS)
        d.rectangle([5, 22, 7, 23], fill=SHOE)
        d.rectangle([8, 22, 10, 23], fill=SHOE)
    if pose == 'sit':
        ay = 13 + frame
        d.rectangle([2, ay, 3, ay + 3], fill=sh)
        d.rectangle([12, ay, 13, ay + 3], fill=sh)
        d.rectangle([2, ay + 4, 3, ay + 5], fill=sk)
        d.rectangle([12, ay + 4, 13, ay + 5], fill=sk)
    elif pose == 'mug':
        d.rectangle([2, 12, 3, 16], fill=sh)
        d.rectangle([12, 11, 13, 14], fill=sh)
        d.rectangle([12, 9, 14, 11], fill=sk)
        d.rectangle([13, 6, 15, 9], fill=WHITE, outline=GREY_D)
        d.rectangle([13, 7, 15, 7], fill=hexc('8a5a38'))
    elif pose == 'wave':
        d.rectangle([2, 11, 3, 16], fill=sh)
        d.rectangle([2, 17, 3, 18], fill=sk)
        ax = 12 + frame
        d.rectangle([11, 10, 13, 12], fill=sh)
        d.rectangle([ax, 4, ax + 1, 10], fill=sk)
        hx = ax - 1
        d.rectangle([hx, 0, hx + 3, 3], fill=sk)
        d.point((hx + 1, 0), fill=INK)
        d.point((hx + 2, 0), fill=INK)
    elif pose == 'done':
        d.rectangle([2, 11, 3, 16], fill=sh)
        d.rectangle([2, 17, 3, 18], fill=sk)
        d.rectangle([12, 12, 13, 15], fill=sh)
        d.rectangle([9, 11, 14, 19], fill=WHITE, outline=GREY_D)
        for yy in (13, 15, 17):
            d.line([(10, yy), (13, yy)], fill=GREY)
    return im


def desk():
    # 32 by 18: a pale laminate top and a grey modesty panel with two shallow drawers
    im, d = canvas(32, 18)
    d.rectangle([0, 0, 31, 7], fill=hexc('dcd8cc'))
    d.line([(0, 0), (31, 0)], fill=hexc('8a8a86'))
    d.line([(0, 7), (31, 7)], fill=hexc('a8a49a'))
    d.rectangle([0, 8, 31, 17], fill=hexc('8a929e'), outline=hexc('4e5662'))
    d.rectangle([2, 10, 13, 15], outline=hexc('6a727e'))
    d.rectangle([18, 10, 29, 15], outline=hexc('6a727e'))
    d.line([(6, 12), (9, 12)], fill=hexc('c8ced8'))
    d.line([(22, 12), (25, 12)], fill=hexc('c8ced8'))
    return im


def chair_jacket(w=22):
    # the chair of a desk with no agent: a navy jacket hangs over the top of its back, one sleeve down
    im = A.chair(w)
    d = ImageDraw.Draw(im)
    d.rectangle([3, 0, w - 4, 7], fill=hexc('34466a'), outline=hexc('1c2840'))
    d.rectangle([3, 8, 6, 15], fill=hexc('2c3c5c'), outline=hexc('1c2840'))
    d.line([(w // 2 - 3, 0), (w // 2, 4)], fill=hexc('8a9ac0'))
    d.line([(w // 2 + 3, 0), (w // 2, 4)], fill=hexc('8a9ac0'))
    d.point((w // 2, 6), fill=hexc('c8d0e0'))
    return im


def personal(kind):
    # 9 by 9 thing on the desk top: a rubber duck, a cactus, a photo frame
    im, d = canvas(9, 9)
    if kind == 'duck':
        d.ellipse([1, 4, 7, 8], fill=hexc('f4d020'), outline=hexc('a88a10'))
        d.ellipse([4, 0, 8, 4], fill=hexc('f4d020'), outline=hexc('a88a10'))
        d.rectangle([8, 2, 9, 3], fill=hexc('f08a1c'))
        d.point((6, 1), fill=INK)
    elif kind == 'cactus':
        d.rectangle([2, 6, 6, 8], fill=hexc('b8603c'), outline=hexc('7a3a20'))
        d.rectangle([3, 1, 5, 6], fill=GREEN, outline=GREEN_D)
        d.rectangle([1, 3, 2, 4], fill=GREEN, outline=GREEN_D)
        d.rectangle([6, 2, 7, 3], fill=GREEN, outline=GREEN_D)
        d.point((4, 0), fill=hexc('f06aa0'))
    else:
        d.rectangle([0, 1, 8, 8], fill=hexc('8a6a44'), outline=hexc('4a3220'))
        d.rectangle([1, 2, 7, 7], fill=hexc('a8d0e8'))
        d.rectangle([2, 5, 6, 7], fill=hexc('6a9a58'))
        d.ellipse([3, 3, 5, 5], fill=hexc('f4d060'))
    return im


def mug_small():
    im, d = canvas(5, 6)
    d.rectangle([0, 0, 3, 5], fill=WHITE, outline=GREY_D)
    d.rectangle([4, 1, 4, 3], fill=GREY_D)
    d.line([(1, 1), (2, 1)], fill=hexc('6a4028'))
    return im


def lamp():
    # a desk lamp for the night, 7 by 10
    im, d = canvas(7, 10)
    d.rectangle([0, 9, 5, 9], fill=GREY_D)
    d.line([(2, 9), (3, 3)], fill=GREY)
    d.polygon([(0, 3), (6, 3), (4, 0), (2, 0)], fill=hexc('f0c030'), outline=hexc('a07810'))
    return im


def lamp_glow():
    # 40 by 30 warm pool under a desk lamp
    im = Image.new('RGBA', (40, 30), (0, 0, 0, 0))
    for i in range(7):
        layer = Image.new('RGBA', (40, 30), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 3, i * 2, 39 - i * 3, 29 - i * 2], fill=(255, 214, 120, 17))
        im.alpha_composite(layer)
    return im


def screen_glow():
    # 26 by 20 cool light round a lit monitor
    im = Image.new('RGBA', (26, 20), (0, 0, 0, 0))
    for i in range(6):
        layer = Image.new('RGBA', (26, 20), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 2, i * 1, 25 - i * 2, 19 - i * 1], fill=(120, 190, 255, 16))
        im.alpha_composite(layer)
    return im


def monstera(h=34):
    # 18 by h: terracotta pot, a stem, big split leaves, as tall as a worker
    im, d = canvas(18, h)
    d.rectangle([4, h - 9, 13, h - 1], fill=hexc('b8603c'), outline=hexc('7a3a20'))
    d.rectangle([4, h - 9, 13, h - 8], fill=hexc('d07a50'))
    d.line([(9, h - 10), (9, h - 20)], fill=GREEN_D)
    d.line([(9, h - 16), (4, h - 22)], fill=GREEN_D)
    d.line([(9, h - 16), (14, h - 23)], fill=GREEN_D)
    for (cx, cy, rx, ry, c) in ((4, h - 24, 5, 4, GREEN), (14, h - 25, 5, 4, GREEN_L), (9, h - 29, 6, 5, GREEN),
                                (3, h - 17, 3, 3, GREEN_L), (15, h - 17, 3, 3, GREEN)):
        d.ellipse([cx - rx, max(0, cy - ry), cx + rx, cy + ry], fill=c, outline=GREEN_D)
        d.line([(cx, max(0, cy - ry + 1)), (cx, cy + ry - 1)], fill=GREEN_D)
        d.point((cx - 2, cy), fill=hexc('00000000'))
    return im


# ---------------------------------------------------------------- wall things (back wall of a room)


def whiteboard():
    # 40 by 28: a burn-down chart that goes up, in red
    im, d = canvas(40, 28)
    d.rectangle([0, 0, 39, 27], fill=hexc('c4ccd8'), outline=hexc('6a727e'))
    d.rectangle([2, 2, 37, 23], fill=hexc('f8fafc'))
    d.line([(6, 20), (6, 5)], fill=INK)
    d.line([(6, 20), (35, 20)], fill=INK)
    d.line([(6, 18), (35, 6)], fill=hexc('b8c4d8'))
    pts = [(7, 19), (12, 17), (17, 17), (22, 12), (27, 10), (32, 6), (35, 5)]
    d.line(pts, fill=RED, width=1)
    for p in pts:
        d.point(p, fill=hexc('8a1c1c'))
    d.rectangle([4, 24, 11, 26], fill=hexc('3a6ac8'))
    d.rectangle([13, 24, 15, 26], fill=RED)
    return im


def notes():
    # 24 by 22: loose sticky notes stuck straight on the wall (no board), a drop shadow and a curled corner
    # on each, one pad of yellow ones in the corner
    im, d = canvas(24, 22)
    cols = ['f4e060', 'f08aa8', '8ad8a0', 'f4e060', '8ac0f0', 'f4a860', 'f4e060', 'f08aa8']
    k = 0
    for (x, y) in ((1, 1), (8, 2), (15, 1), (2, 8), (10, 9), (17, 8), (4, 15), (13, 15)):
        d.rectangle([x + 1, y + 1, x + 6, y + 6], fill=hexc('8a9890'))
        d.rectangle([x, y, x + 5, y + 5], fill=hexc(cols[k]), outline=hexc('8a7a50'))
        d.line([(x + 1, y + 2), (x + 4, y + 2)], fill=hexc('6a6a50'))
        d.line([(x + 1, y + 4), (x + 3, y + 4)], fill=hexc('6a6a50'))
        d.point((x + 5, y + 5), fill=hexc('fff8c0'))
        k += 1
    return im


def wall_clock():
    im, d = canvas(14, 14)
    d.ellipse([0, 0, 13, 13], fill=hexc('f4f4f0'), outline=INK)
    for (x, y) in ((7, 1), (7, 12), (1, 7), (12, 7)):
        d.point((x, y), fill=INK)
    d.line([(7, 7), (7, 3)], fill=INK)
    d.line([(7, 7), (10, 8)], fill=INK)
    d.point((7, 7), fill=RED)
    return im


def coats():
    # 26 by 30: a hook rail with three coats on hangers, each with shoulders, a collar and sleeves, the
    # last one shorter (a jacket); a scarf on the end hook
    im, d = canvas(26, 30)
    d.rectangle([0, 0, 25, 2], fill=hexc('5c4128'), outline=hexc('2a1c10'))
    for (x0, c, cd, ln) in ((2, '4a7a58', '2c4a36', 24), (10, 'd4a838', '98781c', 22), (18, '8a94a4', '5a6474', 15)):
        d.line([(x0 + 3, 3), (x0 + 3, 5)], fill=GREY_D)
        d.polygon([(x0 + 1, 8), (x0 + 3, 5), (x0 + 5, 8)], fill=hexc(c), outline=hexc(cd))
        d.rectangle([x0, 8, x0 + 6, 8 + ln - 4], fill=hexc(c), outline=hexc(cd))
        d.rectangle([x0 - 2, 9, x0 - 1, 9 + ln - 6], fill=hexc(c), outline=hexc(cd))
        d.rectangle([x0 + 7, 9, x0 + 8, 9 + ln - 6], fill=hexc(c), outline=hexc(cd))
        d.polygon([(x0 + 1, 8), (x0 + 3, 11), (x0 + 5, 8)], fill=hexc(cd))
        d.line([(x0 + 3, 12), (x0 + 3, 4 + ln)], fill=hexc(cd))
        d.point((x0 + 2, 14), fill=hexc('f4f4f0'))
        d.point((x0 + 4, 14), fill=hexc('f4f4f0'))
    d.rectangle([22, 3, 23, 12], fill=hexc('c85a5a'), outline=hexc('7a2a2a'))
    return im


def binders():
    # 34 by 26: a shelf with binders and a box file
    im, d = canvas(34, 26)
    d.rectangle([0, 0, 33, 25], fill=hexc('8a929e'), outline=hexc('4e5662'))
    for sy in (1, 14):
        d.rectangle([1, sy + 10, 32, sy + 11], fill=hexc('5c4128'))
        x = 2
        for k, c in enumerate(['3a6ac8', 'c85a5a', '4aa088', 'e0b040', '3a6ac8', '8a68b8', '4aa088', 'c85a5a']):
            if x > 30:
                break
            d.rectangle([x, sy + 1 + (k % 3 == 0), x + 2, sy + 9], fill=hexc(c), outline=hexc('20262e'))
            d.line([(x + 1, sy + 3), (x + 1, sy + 4)], fill=WHITE)
            x += 4
    return im


def poster():
    # 24 by 26: a framed sprint poster with a rocket that has not left
    im, d = canvas(24, 26)
    d.rectangle([0, 0, 23, 25], fill=hexc('3a424e'), outline=INK)
    d.rectangle([2, 2, 21, 23], fill=hexc('284870'))
    d.polygon([(12, 5), (15, 12), (15, 17), (9, 17), (9, 12)], fill=hexc('f4f4f0'), outline=INK)
    d.ellipse([11, 9, 13, 11], fill=hexc('6ac0f0'))
    d.polygon([(9, 15), (6, 19), (9, 18)], fill=RED)
    d.polygon([(15, 15), (18, 19), (15, 18)], fill=RED)
    d.rectangle([4, 20, 19, 21], fill=hexc('f4e060'))
    return im


WALL_THINGS = {'whiteboard': whiteboard, 'sticky notes': notes, 'clock': wall_clock, 'coats': coats,
               'binders': binders, 'poster': poster}


def room(wt, ht, items, night=False):
    """A team room of wt by ht tiles: header with the name board, a solid back wall WALL_T tiles high with
    its wall things, a carpet floor, glass side walls, and a front glass wall with a door gap, a mat and
    the glass leaf standing open beside the gap. Returns the image, the door x and the board rect."""
    w, h = wt * T, ht * T
    im, d = canvas(w, h)
    wb = (1 + WALL_T) * T
    fy = (ht - 1) * T
    trim = hexc('3a4660')
    d.rectangle([0, 0, w - 1, T - 1], fill=trim)
    d.line([(0, T - 1), (w - 1, T - 1)], fill=hexc('1c2438'))
    d.line([(0, 0), (w - 1, 0)], fill=hexc('56668a'))
    # back wall, soft sage with a pale skirting
    d.rectangle([T, T, w - T - 1, wb - 1], fill=hexc('a8bcb4'))
    for x in range(T, w - T, 24):
        d.line([(x, T), (x, wb - 6)], fill=hexc('9cb0a8'))
    d.rectangle([T, wb - 5, w - T - 1, wb - 1], fill=hexc('e8ece8'))
    d.line([(T, wb - 5), (w - T - 1, wb - 5)], fill=hexc('b8c4c0'))
    # floor: teal carpet tiles
    d.rectangle([T, wb, w - T - 1, fy - 1], fill=hexc('5e8490'))
    for ty in range((fy - wb) // T):
        for tx in range((w - 2 * T) // T):
            if (tx + ty) % 2 == 0:
                d.rectangle([T + tx * T, wb + ty * T, T + tx * T + T - 1, wb + ty * T + T - 1], fill=hexc('628a96'))
    for x in range(T, w - T, T):
        d.line([(x, wb), (x, fy - 1)], fill=hexc('527680'))
    for y in range(wb, fy, T):
        d.line([(T, y), (w - T - 1, y)], fill=hexc('527680'))
    # glass side walls, full height: pale glass, mullions, a frame, diagonal reflections
    for x0 in (0, w - T):
        d.rectangle([x0, T, x0 + T - 1, h - 1], fill=hexc('b4dcea'))
        for y in range(T + 4, h - 4, 18):
            d.line([(x0 + 3, y + 8), (x0 + 11, y)], fill=hexc('e4f4fa'))
        for y in range(T, h, 16):
            d.line([(x0, y), (x0 + T - 1, y)], fill=hexc('7aa4b4'))
        d.rectangle([x0, T, x0 + 1, h - 1], fill=hexc('e8ecf0'))
        d.rectangle([x0 + T - 2, T, x0 + T - 1, h - 1], fill=hexc('e8ecf0'))
    # front glass wall with the door gap
    dx = (w // 2 // T) * T - T
    d.rectangle([0, fy, w - 1, h - 1], fill=hexc('b4dcea'))
    d.rectangle([0, fy, w - 1, fy + 1], fill=hexc('e8ecf0'))
    d.rectangle([0, h - 3, w - 1, h - 1], fill=hexc('e8ecf0'))
    for x in range(T, w, 24):
        d.line([(x, fy + 2), (x, h - 4)], fill=hexc('7aa4b4'))
    gl, gr = dx, dx + 2 * T - 1
    d.rectangle([gl, fy, gr, h - 1], fill=hexc('5e8490'))
    d.rectangle([gl + 3, h - 8, gr - 3, h - 3], fill=hexc('3a424e'), outline=hexc('20262e'))
    for x in range(gl + 5, gr - 4, 3):
        d.line([(x, h - 7), (x, h - 5)], fill=hexc('4c5666'))
    d.rectangle([gl, h - 2, gr, h - 1], fill=GREY_L, outline=GREY_D)
    for x0 in (gl - 3, gr + 1):
        d.rectangle([x0, fy - 2, x0 + 2, h - 1], fill=hexc('8a94a4'), outline=hexc('4e586c'))
    lx0, ly0 = gl - 17, h - 30
    d.rectangle([lx0, ly0, lx0 + 11, h - 1], fill=hexc('a8d4e4'), outline=hexc('4e586c'))
    d.rectangle([lx0 + 2, ly0 + 2, lx0 + 9, ly0 + 12], fill=hexc('d4ecf6'))
    d.line([(lx0 + 3, ly0 + 3), (lx0 + 5, ly0 + 3)], fill=WHITE)
    d.rectangle([lx0 + 9, ly0 + 14, lx0 + 10, ly0 + 16], fill=hexc('c8ced8'), outline=INK)
    # name board over the door, in the header
    bx0, by0, bx1, by1 = 10, 2, w - 11, T + 5
    d.rectangle([bx0, by0, bx1, by1], fill=hexc('202a40'), outline=INK)
    d.rectangle([bx0 + 2, by0 + 2, bx1 - 2, by1 - 2], fill=hexc('e8f0f8'))
    # wall things, centred along the back wall
    ims = [WALL_THINGS[k]() for k in items]
    gap = 6
    total = sum(i.width for i in ims) + gap * (len(ims) - 1)
    x = T + max(3, (w - 2 * T - total) // 2)
    for k, im2 in zip(items, ims):
        y = T + 5 if k in ('coats', 'clock') else T + 6 + (WALL_T * T - 6 - im2.height - 7) // 2
        im.alpha_composite(im2, (x, y))
        x += im2.width + gap
    if night:
        im = night_tint(im, (0.34, 0.40, 0.58), (6, 10, 24))
        d2 = ImageDraw.Draw(im)
        d2.rectangle([bx0, by0, bx1, by1], fill=hexc('141c2c'), outline=INK)
        d2.rectangle([bx0 + 2, by0 + 2, bx1 - 2, by1 - 2], fill=hexc('8ea0b8'))
    return im, dx, (bx0, by0, bx1 - bx0 + 1, by1 - by0 + 1)


# ---------------------------------------------------------------- landmarks: (image, texts)


def _txt(x, y, w, h, t, col=SIGN_INK):
    return (x, y, w, h, t, col)


def coffee_corner(frame=0):
    # 8 by 4 tiles, the main landmark: a rug, a long counter with a coffee machine that steams (a cloud of
    # three puffs while any agent works), cups, a jar, a small round table with two stools in front
    im, d = canvas(128, 64)
    d.rectangle([84, 28, 127, 63], fill=hexc('8a4a3c'), outline=hexc('5a2a20'))
    d.rectangle([87, 31, 124, 60], outline=hexc('d8b070'))
    for x in range(90, 122, 8):
        d.line([(x, 33), (x + 3, 58)], fill=hexc('a85a48'))
    im.alpha_composite(_coffee_counter(frame)[0], (4, 10))
    d = ImageDraw.Draw(im)
    d.ellipse([92, 36, 120, 52], fill=hexc('c49a64'), outline=hexc('7a5834'))
    d.ellipse([95, 38, 117, 49], fill=hexc('d4aa74'))
    d.ellipse([102, 40, 110, 45], fill=WHITE, outline=GREY_D)
    d.ellipse([88, 48, 98, 58], fill=hexc('c85a5a'), outline=hexc('7a2a2a'))
    d.ellipse([114, 48, 124, 58], fill=hexc('c85a5a'), outline=hexc('7a2a2a'))
    if frame:
        # steam (frame 1 and 2; frame 0 is the machine at rest): a cloud of puffs that drifts with the frame
        for k, (px, py) in enumerate(((16, 11), (22, 6), (18, 2), (26, 8))):
            r = 3 + (k + frame) % 2
            d.ellipse([px - r, py - r + frame - 1, px + r, py + r + frame - 1], fill=hexc('f0f4f8'), outline=hexc('c4ccd8'))
    return im, []


def _coffee_counter(frame=0):
    # the counter part of the coffee corner, 80 by 48 (the older drawing of NR.08, kept as the counter)
    im, d = canvas(80, 48)
    d.rectangle([0, 24, 79, 31], fill=hexc('d8d4c8'), outline=hexc('8a8a86'))
    d.rectangle([0, 32, 79, 45], fill=hexc('8a6a48'), outline=hexc('4a3220'))
    for x in (4, 28, 52):
        d.rectangle([x, 35, x + 20, 43], outline=hexc('5c4128'))
    d.rectangle([8, 4, 28, 24], fill=hexc('2a2e38'), outline=INK)
    d.rectangle([10, 6, 26, 12], fill=hexc('14181e'))
    d.rectangle([12, 8, 16, 10], fill=hexc('5ae070'))
    d.rectangle([20, 8, 24, 10], fill=hexc('f0c030'))
    d.rectangle([14, 15, 22, 18], fill=hexc('14181e'))
    d.rectangle([16, 19, 20, 24], fill=WHITE, outline=GREY_D)
    d.rectangle([17, 20, 19, 21], fill=hexc('6a4028'))
    d.rectangle([10, 13, 12, 14], fill=RED)
    for k in range(3):
        sx = 12 + k * 4 + (frame * 2 if k == 1 else 0)
        d.line([(sx, 1 - k % 2), (sx + 1 - frame, 3)], fill=hexc('e0e8f0'))
    for x in (36, 44, 52, 60):
        d.rectangle([x, 18, x + 4, 23], fill=hexc(['f4f4f0', '3a78c8', 'f4f4f0', 'c85a5a'][(x - 36) // 8]), outline=GREY_D)
    d.rectangle([66, 14, 76, 23], fill=hexc('b8d8e8'), outline=GREY_D)
    d.rectangle([67, 16, 75, 22], fill=hexc('6a4028'))
    d.rectangle([66, 12, 76, 13], fill=GREY_D)
    for x in (10, 62):
        d.ellipse([x, 40, x + 8, 47], fill=hexc('c85a5a'), outline=hexc('7a2a2a'))
    return im, []


def printer():
    # 4 by 2 tiles: a big office printer with a paper tray and a jam, a taped sign beneath
    im, d = canvas(64, 32)
    d.rectangle([4, 4, 56, 22], fill=hexc('d8dce4'), outline=hexc('5a6272'))
    d.rectangle([4, 4, 56, 9], fill=hexc('b4bcc8'), outline=hexc('5a6272'))
    d.rectangle([8, 12, 30, 20], fill=hexc('a0a8b4'), outline=hexc('5a6272'))
    d.rectangle([34, 12, 52, 20], fill=hexc('2a2e38'))
    d.rectangle([36, 14, 44, 16], fill=hexc('5ae070'))
    d.point((48, 14), fill=RED)
    d.rectangle([12, 0, 26, 4], fill=WHITE, outline=GREY_D)
    d.polygon([(24, 4), (34, 2), (36, 6), (26, 8)], fill=WHITE, outline=GREY_D)
    d.rectangle([2, 22, 58, 24], fill=hexc('5a6272'))
    d.rectangle([4, 25, 6, 29], fill=hexc('3a424e'))
    d.rectangle([54, 25, 56, 29], fill=hexc('3a424e'))
    d.rectangle([2, 24, 61, 31], fill=hexc('00000000'))
    d.rectangle([4, 25, 58, 31], fill=SIGN, outline=hexc('8a8a86'))
    return im, [_txt(6, 24, 52, 7, 'paper jam since 2019')]


def water_cooler(frame=0):
    # 1 by 2 tiles: a blue jug on a stand with two taps, bubbles that rise while every agent works
    im, d = canvas(16, 32)
    d.rectangle([3, 12, 12, 31], fill=hexc('e4e8ee'), outline=hexc('7a8494'))
    d.rectangle([5, 18, 7, 20], fill=hexc('3a78c8'))
    d.rectangle([9, 18, 11, 20], fill=RED)
    d.rectangle([5, 25, 10, 26], fill=hexc('7a8494'))
    d.rectangle([4, 1, 11, 12], fill=hexc('8ac4f0'), outline=hexc('3a78c8'))
    d.rectangle([5, 2, 10, 4], fill=hexc('b8e0fa'))
    for k, (bx, by) in enumerate(((6, 9), (8, 6), (7, 3))):
        if frame:
            d.point((bx + (frame if k % 2 else 0) - 1, by - frame * 2 + 2), fill=WHITE)
    return im, []


def server_cupboard(frame=0):
    # 4 by 3 tiles: a grey cupboard with a rack behind a window, blinking lights, a sign, an extinguisher
    im, d = canvas(64, 48)
    d.rectangle([0, 2, 47, 38], fill=hexc('8a929e'), outline=hexc('3a424e'))
    d.rectangle([4, 6, 43, 28], fill=hexc('14181e'), outline=hexc('3a424e'))
    for r in range(5):
        y = 8 + r * 4
        d.rectangle([6, y, 41, y + 2], fill=hexc('2a303a'))
        for k in range(6):
            lit = (k + r + frame) % 3 == 0
            d.point((8 + k * 3, y + 1), fill=hexc('5ae070') if lit else hexc('1a4a2a'))
        d.point((38, y + 1), fill=hexc('f0a030') if (r + frame) % 2 else hexc('5a3a10'))
    d.rectangle([2, 38, 45, 41], fill=hexc('3a424e'))
    d.rectangle([4, 30, 43, 37], fill=SIGN, outline=hexc('8a8a86'))
    d.rectangle([50, 18, 58, 40], fill=RED, outline=hexc('7a1c1c'))
    d.rectangle([52, 12, 56, 18], fill=hexc('3a3a40'))
    d.line([(56, 14), (60, 16)], fill=hexc('3a3a40'))
    d.rectangle([52, 26, 56, 30], fill=SIGN)
    return im, [_txt(5, 30, 38, 7, 'it works, do not touch')]


def vending_machine():
    # 2 by 3 tiles: a blue machine, a glass front with rows, one bag stuck on its coil
    im, d = canvas(32, 48)
    d.rectangle([1, 0, 30, 47], fill=hexc('2c5aa0'), outline=hexc('14284a'))
    d.rectangle([4, 3, 21, 33], fill=hexc('c4e4f0'), outline=hexc('14284a'))
    cols = ['f08a1c', 'c85a5a', 'f4e060', '4aa088', '8a68b8']
    for r in range(4):
        y = 5 + r * 7
        d.line([(5, y + 5), (20, y + 5)], fill=hexc('5a6274'))
        for k in range(4):
            if r == 2 and k == 1:
                # the stuck bag: tilted, one corner caught on the coil, a gap under it
                d.polygon([(5 + k * 4 - 1, y - 2), (5 + k * 4 + 4, y - 1), (5 + k * 4 + 3, y + 5), (5 + k * 4 - 2, y + 3)], fill=hexc('f08a1c'), outline=hexc('7a3a20'))
                d.line([(5 + k * 4 - 1, y - 2), (5 + k * 4 + 4, y - 1)], fill=hexc('e8ecf4'))
                d.point((5 + k * 4 + 1, y + 1), fill=WHITE)
                d.point((5 + k * 4 + 4, y - 2), fill=INK)
                continue
            if r == 3 and k == 1:
                continue
            d.rectangle([5 + k * 4, y, 5 + k * 4 + 2, y + 4], fill=hexc(cols[(k + r) % 5]))
    d.rectangle([24, 5, 28, 20], fill=hexc('14181e'))
    for r in range(4):
        d.point((26, 7 + r * 4), fill=hexc('f0c030'))
    d.rectangle([4, 37, 27, 43], fill=hexc('14181e'), outline=hexc('14284a'))
    d.rectangle([2, 44, 29, 47], fill=hexc('14284a'))
    return im, []


def kanban_wall():
    # 6 by 4 tiles: a rolling board with three columns; the doing column overflows onto the floor
    im, d = canvas(96, 64)
    d.rectangle([0, 0, 95, 41], fill=hexc('c4ccd8'), outline=hexc('5a6272'))
    d.rectangle([2, 2, 93, 39], fill=hexc('f8fafc'))
    for x in (33, 64):
        d.line([(x, 3), (x, 38)], fill=hexc('8a94a4'))
    d.line([(3, 10), (92, 10)], fill=hexc('8a94a4'))
    cols = ['f4e060', 'f08aa8', '8ad8a0', '8ac0f0']
    for (x, y) in ((5, 13), (13, 13), (21, 14), (5, 22), (13, 25)):
        d.rectangle([x, y, x + 6, y + 6], fill=hexc(cols[(x + y) % 4]), outline=hexc('8a7a50'))
    for (x, y) in ((36, 13), (44, 13), (52, 13), (36, 21), (44, 22), (52, 21), (38, 29), (47, 30), (56, 29)):
        d.rectangle([x, y, x + 6, y + 6], fill=hexc(cols[(x + y) % 4]), outline=hexc('8a7a50'))
    for (x, y) in ((68, 13), (76, 13), (84, 13)):
        d.rectangle([x, y, x + 6, y + 6], fill=hexc('8ad8a0'), outline=hexc('8a7a50'))
    d.rectangle([8, 41, 12, 63], fill=hexc('5a6272'))
    d.rectangle([83, 41, 87, 63], fill=hexc('5a6272'))
    for (x, y, c) in ((38, 48, 'f4e060'), (47, 54, 'f08aa8'), (55, 47, '8ac0f0'), (30, 57, 'f4e060'), (62, 56, 'f4e060'),
                      (44, 44, 'f08aa8')):
        d.rectangle([x, y, x + 6, y + 6], fill=hexc(c), outline=hexc('8a7a50'))
    return im, [_txt(5, 3, 26, 6, 'todo', GREY_D), _txt(35, 3, 28, 6, 'doing', RED), _txt(66, 3, 26, 6, 'done', GREEN_D)]


def meeting_room():
    # 7 by 5 tiles: a glass box with a table, four chairs and a screen; a sign over it
    im, d = canvas(112, 80)
    d.rectangle([0, 12, 111, 79], fill=hexc('b4dcea'), outline=hexc('7aa4b4'))
    d.rectangle([4, 16, 107, 74], fill=hexc('628a96'))
    for ty in range(4):
        for tx in range(7):
            if (tx + ty) % 2 == 0:
                d.rectangle([4 + tx * 14, 16 + ty * 14, 4 + tx * 14 + 13, 16 + ty * 14 + 13], fill=hexc('6a929e'))
    d.rectangle([4, 12, 107, 34], fill=hexc('a8bcb4'))
    d.rectangle([34, 15, 76, 30], fill=hexc('14181e'), outline=hexc('3a424e'))
    d.rectangle([36, 17, 74, 28], fill=hexc('2a5a8a'))
    for k in range(3):
        d.line([(40, 20 + k * 3), (60 - k * 6, 20 + k * 3)], fill=hexc('9ae0ff'))
    d.ellipse([22, 40, 90, 62], fill=hexc('8a6a48'), outline=hexc('4a3220'))
    d.ellipse([26, 42, 86, 58], fill=hexc('a07c54'))
    for (x, y) in ((24, 36), (50, 34), (76, 36), (24, 62), (50, 64), (76, 62)):
        d.rounded_rectangle([x, y, x + 10, y + 8], radius=2, fill=hexc('3a4660'), outline=INK)
    d.rectangle([0, 12, 3, 79], fill=hexc('e8ecf0'))
    d.rectangle([108, 12, 111, 79], fill=hexc('e8ecf0'))
    d.rectangle([0, 76, 38, 79], fill=hexc('e8ecf0'))
    d.rectangle([74, 76, 111, 79], fill=hexc('e8ecf0'))
    d.rectangle([40, 70, 72, 79], fill=hexc('3a424e'))
    d.rectangle([0, 0, 111, 11], fill=hexc('202a40'), outline=INK)
    d.rectangle([3, 2, 108, 9], fill=SIGN)
    return im, [_txt(5, 2, 102, 7, 'booked: could have been an email')]


def table_tennis():
    # 5 by 3 tiles: a table tennis table seen from above with a net across the middle and a white edge
    # line; two stacks of boxes marked storage sit on the left half, the right half is free with two paddles
    im, d = canvas(80, 48)
    for (lx, ly) in ((4, 36), (70, 36), (4, 12), (70, 12)):
        d.rectangle([lx, ly, lx + 3, ly + 9], fill=hexc('3a424e'))
    d.rectangle([0, 14, 79, 42], fill=hexc('2c6a54'), outline=hexc('c8e8d8'))
    d.rectangle([2, 16, 77, 40], outline=hexc('3a8a6e'))
    d.line([(0, 28), (79, 28)], fill=hexc('c8e8d8'))
    d.rectangle([38, 8, 41, 46], fill=hexc('f4f4f0'), outline=hexc('8a8a86'))
    for yy in range(10, 46, 3):
        d.line([(39, yy), (40, yy)], fill=hexc('c8c8c4'))
    d.rectangle([36, 6, 43, 8], fill=hexc('3a424e'))
    d.rectangle([36, 46, 43, 47], fill=hexc('3a424e'))
    for (x, y, w, h) in ((4, 0, 26, 20), (8, 18, 22, 16), (14, 6, 18, 16)):
        d.rectangle([x, y, x + w, y + h], fill=hexc('c49a64'), outline=hexc('7a5834'))
        d.line([(x + 2, y + 3), (x + w - 2, y + 3)], fill=hexc('e0b884'))
        d.rectangle([x + w // 2 - 3, y + 5, x + w // 2 + 3, y + 6], fill=hexc('8a6a44'))
    for (px, py, c) in ((52, 22, 'c83a3a'), (62, 30, '3a6ac8')):
        d.ellipse([px, py, px + 8, py + 8], fill=hexc(c), outline=INK)
        d.rectangle([px + 3, py + 8, px + 5, py + 13], fill=hexc('c49a64'), outline=hexc('7a5834'))
    d.ellipse([70, 20, 73, 23], fill=hexc('f4f4f0'), outline=GREY_D)
    return im, [_txt(8, 5, 22, 6, 'storage', hexc('3a2810')), _txt(10, 23, 22, 6, 'storage', hexc('3a2810'))]


def legacy_plants():
    # 4 by 2 tiles: a healthy plant as tall as a worker beside a dying one with a card that says legacy
    im, d = canvas(64, 32)
    p = monstera(30)
    im.alpha_composite(p, (4, 2))
    # the dying plant: brown leaves hanging
    d.rectangle([28, 22, 37, 31], fill=hexc('b8603c'), outline=hexc('7a3a20'))
    d.rectangle([28, 22, 37, 23], fill=hexc('d07a50'))
    d.line([(32, 22), (32, 12)], fill=hexc('6a5a30'))
    for (x0, y0, x1, y1) in ((24, 12, 31, 16), (33, 10, 40, 14), (22, 16, 28, 21), (36, 15, 42, 21)):
        d.ellipse([x0, y0, x1, y1], fill=hexc('8a6a30'), outline=hexc('4a3a18'))
    d.line([(26, 21), (25, 28)], fill=hexc('8a6a30'))
    d.rectangle([44, 10, 63, 18], fill=SIGN, outline=hexc('8a8a86'))
    d.line([(53, 19), (53, 30)], fill=hexc('8a6a44'))
    return im, [_txt(45, 10, 18, 7, 'legacy')]


def lost_property():
    # 3 by 2 tiles: a cardboard box of odds and ends labelled technical debt
    im, d = canvas(48, 32)
    d.rectangle([2, 8, 45, 30], fill=hexc('c49a64'), outline=hexc('7a5834'))
    d.polygon([(2, 8), (10, 2), (18, 8)], fill=hexc('d4aa74'), outline=hexc('7a5834'))
    d.polygon([(45, 8), (38, 2), (30, 8)], fill=hexc('d4aa74'), outline=hexc('7a5834'))
    d.line([(24, 0), (28, 8)], fill=hexc('3a3a40'))
    d.arc([22, 0, 34, 8], 200, 340, fill=hexc('3a3a40'))
    d.rectangle([34, 4, 38, 8], fill=hexc('c85a5a'))
    d.line([(14, 4), (20, 8)], fill=hexc('2a2a30'))
    d.rectangle([5, 14, 43, 26], fill=SIGN, outline=hexc('8a8a86'))
    return im, [_txt(6, 15, 36, 8, 'technical debt')]


def force_push_counter():
    # 6 by 2 tiles: a counter board on two posts with a brass frame, a lit zero tile and a pull cord
    im, d = canvas(96, 32)
    d.rectangle([0, 0, 95, 31], fill=hexc('202a40'), outline=INK)
    d.rectangle([2, 2, 93, 25], outline=hexc('c8a050'))
    d.rectangle([3, 3, 92, 24], fill=hexc('14181e'))
    d.rectangle([3, 3, 92, 4], fill=hexc('f0a030'))
    d.rectangle([80, 7, 90, 22], fill=hexc('2a303a'), outline=hexc('c8a050'))
    d.rectangle([83, 10, 87, 19], outline=hexc('f0c860'))
    d.rectangle([6, 26, 9, 31], fill=hexc('6a727e'))
    d.rectangle([86, 26, 89, 31], fill=hexc('6a727e'))
    d.line([(46, 25), (46, 30)], fill=hexc('c8a050'))
    d.ellipse([44, 29, 48, 31], fill=hexc('c8a050'))
    return im, [_txt(5, 6, 74, 8, 'days since the last force push: 0', hexc('f0c860')),
                _txt(5, 16, 70, 6, 'record: 0 days', hexc('8a94a4'))]


def reception_desk():
    # 5 by 2 tiles: a front desk with a bell, a small plant and a visitor book
    im, d = canvas(80, 32)
    d.rectangle([0, 8, 79, 15], fill=hexc('e8e4d8'), outline=hexc('8a8a86'))
    d.rectangle([0, 16, 79, 31], fill=hexc('4a5a7a'), outline=hexc('20283a'))
    for x in (4, 30, 56):
        d.rectangle([x, 19, x + 19, 29], outline=hexc('2c3850'))
    d.ellipse([60, 6, 68, 12], fill=hexc('f0c030'), outline=hexc('a07810'))
    d.rectangle([63, 3, 65, 6], fill=hexc('a07810'))
    d.rectangle([8, 3, 22, 8], fill=hexc('3a6ac8'), outline=hexc('1c3a70'))
    d.rectangle([28, 4, 40, 8], fill=WHITE, outline=GREY_D)
    d.ellipse([46, 0, 54, 8], fill=GREEN, outline=GREEN_D)
    d.rectangle([48, 7, 52, 10], fill=hexc('b8603c'))
    return im, []


def sign_deploy():
    # 3 by 1: the Friday sign for the server cupboard (not on the day mocks): a hazard frame, red header
    im, d = canvas(48, 16)
    d.rectangle([0, 0, 47, 15], fill=hexc('f4e060'), outline=hexc('8a6a10'))
    for x in range(0, 48, 6):
        d.polygon([(x, 15), (x + 3, 15), (x + 6, 12), (x + 3, 12)], fill=INK)
        d.polygon([(x, 0), (x + 3, 0), (x + 6, 3), (x + 3, 3)], fill=INK)
    d.rectangle([0, 3, 47, 5], fill=RED)
    return im, [_txt(2, 6, 44, 6, 'do not deploy', hexc('5a1c1c'))]


def crate_bottles():
    # 2 by 1: a crate of bottles for the coffee corner on a Friday after 16:00
    im, d = canvas(32, 16)
    d.rectangle([0, 6, 31, 15], fill=hexc('8a6a44'), outline=hexc('4a3220'))
    for x in range(3, 29, 5):
        d.rectangle([x, 0, x + 2, 7], fill=hexc('3a8a5a'), outline=hexc('1c4a30'))
    return im, []


def cat():
    # 24 by 14: the office cat asleep, curled, with ears, closed eyes, whiskers, a white tail tip and paws
    im, d = canvas(24, 14)
    OR, DK, LT = hexc('e08a3c'), hexc('8a4a1c'), hexc('f4b46c')
    d.ellipse([0, 5, 17, 13], fill=OR, outline=DK)
    for x in (5, 8, 11):
        d.line([(x, 6), (x - 1, 11)], fill=hexc('b4601c'))
    d.line([(1, 10), (0, 7)], fill=hexc('b4601c'))
    d.point((0, 6), fill=WHITE)
    d.polygon([(14, 4), (15, 0), (18, 3)], fill=OR, outline=DK)
    d.polygon([(19, 3), (22, 0), (23, 4)], fill=OR, outline=DK)
    d.point((16, 2), fill=hexc('f09aa8'))
    d.point((22, 2), fill=hexc('f09aa8'))
    d.ellipse([13, 3, 23, 12], fill=OR, outline=DK)
    d.ellipse([15, 8, 21, 12], fill=LT)
    d.line([(16, 6), (18, 6)], fill=INK)
    d.line([(20, 6), (22, 6)], fill=INK)
    d.point((19, 8), fill=hexc('e8607a'))
    d.line([(12, 9), (14, 9)], fill=hexc('f4e8d0'))
    d.line([(12, 11), (14, 10)], fill=hexc('f4e8d0'))
    d.rectangle([14, 12, 16, 13], fill=WHITE, outline=GREY)
    d.rectangle([20, 12, 22, 13], fill=WHITE, outline=GREY)
    return im


def cleaning_cart():
    # 2 by 2 tiles: a yellow cleaning cart with a mop standing in a yellow bucket, a bin bag tied at the
    # neck, a spray bottle and a folded cloth on the shelf (night only)
    im, d = canvas(32, 32)
    d.rectangle([2, 15, 29, 26], fill=hexc('f0c030'), outline=hexc('8a6a10'))
    d.line([(2, 20), (29, 20)], fill=hexc('8a6a10'))
    d.rectangle([4, 10, 13, 15], fill=hexc('f4f4f0'), outline=GREY_D)
    d.rectangle([5, 7, 8, 10], fill=hexc('3a78c8'), outline=hexc('1c3a70'))
    d.rectangle([6, 5, 7, 7], fill=hexc('3a78c8'))
    d.rectangle([14, 21, 27, 25], fill=hexc('3a424e'), outline=INK)
    d.ellipse([16, 8, 28, 19], fill=hexc('2a2e38'), outline=INK)
    d.line([(21, 6), (22, 9)], fill=INK)
    d.polygon([(19, 8), (24, 8), (22, 5), (21, 5)], fill=hexc('2a2e38'))
    d.line([(14, 0), (10, 15)], fill=hexc('8a6a44'))
    d.polygon([(8, 15), (12, 15), (12, 12), (9, 12)], fill=hexc('e8e4d8'), outline=GREY_D)
    d.rectangle([0, 14, 3, 14], fill=hexc('8a6a10'))
    for x in (4, 24):
        d.ellipse([x, 26, x + 4, 30], fill=INK)
    return im, []


def pool_office():
    # a wide soft light on the corridor from the ceiling is off at night; this is the glow of a lit sign
    im = Image.new('RGBA', (48, 32), (0, 0, 0, 0))
    for i in range(6):
        layer = Image.new('RGBA', (48, 32), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 4, i * 2, 47 - i * 4, 31 - i * 2], fill=(255, 224, 150, 14))
        im.alpha_composite(layer)
    return im

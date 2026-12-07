# More parts of the office place (night run NR, turn NR.10, step P.3): the wall strips of the edge, the
# floor things that fill the ground (sofa corner, low cabinets, columns, plants, floor lamps), the cat
# frames, the printer smoke, the lift light and the night variants. Own drawings, no pack, nothing
# downloaded. Landmark functions return (image, texts) like place_office_art.py. Needs Pillow. LF, pure ASCII.
import random
from PIL import Image, ImageDraw
import place_art as A
import place_office_art as O
from place_art import canvas, hexc, INK, WHITE, GREY, GREY_D, GREY_L, GREEN, GREEN_D, GREEN_L, RED

T = 16


def _sky(night, rnd, w, h):
    # the glass of the window wall: a sky with a skyline that fills exactly w pixels, so strips tile
    sky_t, sky_b = ('0c1630', '2a3c6c') if night else ('8cc4ec', 'dcf0fa')
    im, d = canvas(w, h)
    gh = h - 12
    for y in range(gh):
        f = y / max(1, gh - 1)
        c = tuple(int(int(sky_t[i:i + 2], 16) * (1 - f) + int(sky_b[i:i + 2], 16) * f) for i in (0, 2, 4))
        d.line([(0, 6 + y), (w - 1, 6 + y)], fill=c + (255,))
    for layer, col, lo, hi in ((0, '2c3a5e' if night else '9ab4d0', 10, 22), (1, '1a2442' if night else '6e8aa8', 14, 30)):
        x = 0
        while x < w:
            bw = min(rnd.randrange(8, 18), w - x)
            bh = rnd.randrange(lo, hi)
            d.rectangle([x, 6 + gh - bh, x + bw - 1, 6 + gh - 1], fill=hexc(col))
            if night:
                for yy in range(6 + gh - bh + 2, 6 + gh - 2, 4):
                    for xx in range(x + 2, x + bw - 2, 4):
                        if rnd.random() < 0.55:
                            d.rectangle([xx, yy, xx + 1, yy + 1], fill=hexc(rnd.choice(['f6dc80', 'f0c860', 'fff0b0'])))
            x += bw
    if night:
        # a faint glow of the city along the bottom of the glass
        for k in range(8):
            d.line([(0, 6 + gh - 1 - k), (w - 1, 6 + gh - 1 - k)], fill=(255, 210, 140, 22 - k * 2))
    else:
        for cx in (10, 70):
            d.ellipse([cx, 10, cx + 20, 16], fill=hexc('f4fafe'))
    return im, d


def wall_top(night, tiles=8):
    """The window wall, 3 tiles high and `tiles` wide: cornice, glass with a skyline, pillars every four
    tiles (one at the left end, none at the right end, so strips tile), a sill."""
    w, h = tiles * T, 3 * T
    im, d = _sky(night, random.Random(5), w, h)
    d.rectangle([0, 0, w - 1, 5], fill=hexc('3e4658'))
    d.line([(0, 5), (w - 1, 5)], fill=hexc('252b38'))
    d.line([(0, 0), (w - 1, 0)], fill=hexc('5a6478'))
    d.rectangle([0, h - 6, w - 1, h - 1], fill=hexc('9aa4b4'))
    d.line([(0, h - 6), (w - 1, h - 6)], fill=hexc('c4ccd8'))
    d.line([(0, h - 1), (w - 1, h - 1)], fill=hexc('5a6478'))
    for px in range(0, w, 4 * T):
        d.rectangle([px, 6, px + 4, h - 7], fill=hexc('7e8ba0'), outline=hexc('4e586c'))
        d.line([(px + 1, 6), (px + 1, h - 7)], fill=hexc('a4b0c4'))
        d.line([(px + 8, 8), (px + 14, 8 + 12)], fill=(255, 255, 255, 38))
    return im


def wall_side(night, tiles=1):
    w, h = T, tiles * T
    im, d = canvas(w, h)
    d.rectangle([0, 0, w - 1, h - 1], fill=hexc('3e4658' if not night else '1c2230'))
    d.line([(w - 1, 0), (w - 1, h - 1)], fill=hexc('7e8ba0' if not night else '2c3448'))
    d.line([(0, 0), (0, h - 1)], fill=hexc('252b38'))
    for y in range(0, h, T):
        d.line([(0, y), (w - 1, y)], fill=hexc('4e586c' if not night else '242c3c'))
    return im


def wall_bottom(night, tiles=1):
    # the wall of the lift: a pale grey wall with a skirting board and a handrail
    w, h = tiles * T, T
    im, d = canvas(w, h)
    d.rectangle([0, 0, w - 1, h - 1], fill=hexc('5a6478' if not night else '1c2230'))
    d.line([(0, 0), (w - 1, 0)], fill=hexc('98a4b8' if not night else '2c3448'))
    d.rectangle([0, h - 4, w - 1, h - 1], fill=hexc('3e4658' if not night else '141a26'))
    d.line([(0, h - 5), (w - 1, h - 5)], fill=hexc('7e8ba0' if not night else '242c3c'))
    for x in range(0, w, 4 * T):
        d.rectangle([x + 4, 3, x + 9, 8], fill=hexc('6e7a90' if not night else '202838'))
    return im


def sofa_corner():
    # 5 by 3 tiles: a sofa seen from the front with two cushions, a rug and a low table with a magazine
    im, d = canvas(80, 48)
    d.rectangle([2, 22, 77, 46], fill=hexc('3a6a78'), outline=hexc('1c3a44'))
    for x in range(6, 74, 8):
        d.line([(x, 24), (x, 44)], fill=hexc('44808e'))
    d.rectangle([6, 2, 73, 20], fill=hexc('c8785a'), outline=hexc('7a3a28'))
    d.rectangle([8, 12, 71, 22], fill=hexc('d88a6a'), outline=hexc('7a3a28'))
    d.rectangle([2, 8, 9, 24], fill=hexc('b8684a'), outline=hexc('7a3a28'))
    d.rectangle([70, 8, 77, 24], fill=hexc('b8684a'), outline=hexc('7a3a28'))
    d.rectangle([14, 8, 28, 16], fill=hexc('f0d070'), outline=hexc('a88a30'))
    d.rectangle([48, 9, 62, 17], fill=hexc('4a78c8'), outline=hexc('1c3a70'))
    d.rectangle([22, 30, 58, 42], fill=hexc('c49a64'), outline=hexc('7a5834'))
    d.rectangle([26, 32, 42, 38], fill=WHITE, outline=GREY_D)
    d.line([(28, 34), (40, 34)], fill=RED)
    d.rectangle([46, 33, 54, 39], fill=hexc('8a68b8'), outline=hexc('4a3a70'))
    return im, []


def low_cabinets():
    # 6 by 2 tiles: a row of low filing cabinets with a plant, a stack of paper and a mug on top
    im, d = canvas(96, 32)
    d.rectangle([0, 14, 95, 31], fill=hexc('8a929e'), outline=hexc('4e5662'))
    d.rectangle([0, 14, 95, 17], fill=hexc('dcd8cc'), outline=hexc('8a8a86'))
    for x in (2, 34, 66):
        d.rectangle([x, 19, x + 27, 29], outline=hexc('5e6672'))
        d.line([(x + 10, 24), (x + 17, 24)], fill=hexc('c8ced8'))
    d.rectangle([6, 8, 22, 14], fill=WHITE, outline=GREY_D)
    d.line([(8, 11), (20, 11)], fill=GREY)
    d.rectangle([40, 4, 52, 14], fill=hexc('b8603c'), outline=hexc('7a3a20'))
    for (cx, cy) in ((44, 2), (48, 1), (46, -1)):
        d.ellipse([cx - 4, max(0, cy - 3), cx + 4, cy + 3], fill=GREEN, outline=GREEN_D)
    d.rectangle([74, 9, 78, 14], fill=WHITE, outline=GREY_D)
    return im, []


def column():
    # 1 by 3 tiles: a square concrete column with a plinth, a cap and a fire notice
    im, d = canvas(16, 48)
    d.rectangle([2, 0, 13, 47], fill=hexc('a4acb8'), outline=hexc('5a6272'))
    d.rectangle([2, 0, 5, 47], fill=hexc('b8c0cc'))
    d.rectangle([0, 40, 15, 47], fill=hexc('8a929e'), outline=hexc('5a6272'))
    d.rectangle([0, 0, 15, 3], fill=hexc('8a929e'), outline=hexc('5a6272'))
    d.rectangle([5, 14, 11, 22], fill=hexc('e8e4d8'), outline=hexc('8a8a86'))
    d.rectangle([5, 14, 11, 16], fill=RED)
    return im, []


def ficus():
    # 2 by 3 tiles (18 by 46): a tall slim tree in a grey pot, as tall as three tiles of wall
    im, d = canvas(18, 46)
    d.rectangle([4, 36, 13, 45], fill=hexc('8a929e'), outline=hexc('4e5662'))
    d.rectangle([4, 36, 13, 37], fill=hexc('b4bcc8'))
    d.line([(9, 36), (9, 14)], fill=hexc('6a4a2c'))
    d.line([(9, 26), (5, 20)], fill=hexc('6a4a2c'))
    d.line([(9, 22), (13, 16)], fill=hexc('6a4a2c'))
    for (cx, cy, r) in ((9, 8, 7), (4, 15, 5), (14, 14, 5), (6, 22, 4), (13, 23, 4), (9, 29, 4)):
        d.ellipse([cx - r, max(0, cy - r), cx + r, cy + r], fill=GREEN, outline=GREEN_D)
        d.point((cx - 1, cy - 1), fill=GREEN_L)
        d.point((cx + 2, cy + 1), fill=GREEN_L)
    return im, []


def fern():
    # 2 by 2 tiles (28 by 26): a low bushy plant in a wide terracotta pot
    im, d = canvas(28, 26)
    d.rectangle([6, 17, 21, 25], fill=hexc('b8603c'), outline=hexc('7a3a20'))
    d.rectangle([6, 17, 21, 18], fill=hexc('d07a50'))
    for (x0, y0, x1, y1) in ((1, 8, 10, 18), (8, 3, 19, 16), (17, 8, 27, 18), (4, 12, 14, 19), (14, 12, 24, 19)):
        d.ellipse([x0, y0, x1, y1], fill=GREEN, outline=GREEN_D)
        d.line([((x0 + x1) // 2, y0 + 2), ((x0 + x1) // 2, y1 - 2)], fill=GREEN_D)
    return im, []


def floor_lamp(on):
    # 1 by 2 tiles: a standard lamp with a drum shade, lit at night
    im, d = canvas(16, 32)
    d.rectangle([5, 29, 10, 31], fill=GREY_D)
    d.line([(7, 29), (7, 12)], fill=GREY)
    d.line([(8, 29), (8, 12)], fill=GREY_D)
    d.polygon([(2, 12), (13, 12), (11, 3), (4, 3)], fill=hexc('f8e090') if on else hexc('d8ccaa'), outline=hexc('a07810'))
    if on:
        d.rectangle([5, 5, 10, 10], fill=hexc('fff4c0'))
    return im


def lift_spill():
    # 8 by 2 tiles: warm light from the open lift, a fan on the floor in front of it (night)
    w, h = 8 * T, 2 * T
    im = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    for y in range(h):
        half = 22 + y * 22 // h
        a = int(120 * (1 - y / float(h)) ** 1.3)
        for x in range(w // 2 - half, w // 2 + half):
            edge = min(x - (w // 2 - half), (w // 2 + half - 1) - x)
            d.point((x, h - 1 - y), fill=(255, 224, 150, min(a, a * (edge + 1) // 8)))
    return im


def coffee_pool():
    # 8 by 4 tiles: a warm pool under the coffee corner at night
    w, h = 128, 64
    im = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    for i in range(8):
        layer = Image.new('RGBA', (w, h), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 6, i * 3, w - 1 - i * 6, h - 1 - i * 3], fill=(255, 214, 120, 14))
        im.alpha_composite(layer)
    return im


def cat_frame(f):
    # the office cat asleep, curled; frame 1 flicks the tail up
    im = O.cat()
    d = ImageDraw.Draw(im)
    if f:
        d.line([(1, 10), (0, 7)], fill=hexc('e08a3c'))
        d.line([(0, 7), (1, 3)], fill=hexc('b4601c'))
        d.point((1, 2), fill=WHITE)
        d.point((0, 6), fill=hexc('e08a3c'))
    return im


def printer_smoke():
    # the printer with grey smoke puffs over its paper tray (burn_high)
    im, tx = O.printer()
    d = ImageDraw.Draw(im)
    for (cx, cy, r) in ((16, 3, 4), (22, 1, 3), (12, 6, 3), (28, 4, 3)):
        d.ellipse([cx - r, max(0, cy - r), cx + r, cy + r], fill=hexc('8a8e98'), outline=hexc('5a606e'))
    return im, tx


def rug():
    # 2 by 1 tiles: a doormat rug in front of a room door (furniture)
    im, d = canvas(40, 14)
    d.rectangle([0, 0, 39, 13], fill=hexc('3a4a78'), outline=hexc('1c2840'))
    d.rectangle([3, 3, 36, 10], outline=hexc('d8b070'))
    for x in range(6, 34, 6):
        d.line([(x, 4), (x, 9)], fill=hexc('56668a'))
    return im


def bin_small():
    im, d = canvas(10, 14)
    d.rectangle([1, 3, 8, 13], fill=hexc('6a727e'), outline=INK)
    d.rectangle([0, 2, 9, 4], fill=hexc('8a929e'), outline=INK)
    d.rectangle([2, 0, 5, 3], fill=WHITE, outline=GREY_D)
    return im


def night_of(im, texts=None):
    """A night variant of a landmark: the same drawing in the dark blue of the carpet, signs lit pale."""
    out = O.night_tint(im, (0.42, 0.46, 0.66), (5, 9, 22))
    if texts is None:
        return out, None
    lit = hexc('e8ecf4')
    dark = (O.SIGN_INK, hexc('3a2810'), A.GREY_D, hexc('6a4a28'), hexc('2a2a30'), hexc('5a1c1c'))
    return out, [(a, b, c, e, t, lit if col in dark else col) for (a, b, c, e, t, col) in texts]

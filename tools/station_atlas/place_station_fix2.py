# More repairs and new pieces for the station (night run NR, turn NR.20, step P.3): the hull crack on a hull
# panel, the window drone beside its porthole, a cargo cart, a suit rack, a med cot, a pipe run and the floor
# patches that make areas on the lower deck (no outline boxes). Own drawings, no pack. Needs Pillow. LF, ASCII.
from PIL import Image, ImageDraw
import place_station_art as S
from place_art import canvas, hexc, INK, WHITE, GREY_D

SIGN_INK = S.SIGN_INK


def crack():
    """3 by 2 tiles (48 by 32): a steel hull panel with a dark zigzag crack across it, two crossed strips of grey
    tape over the crack, and a label plate "technical debt" under it."""
    im, d = canvas(48, 32)
    d.rectangle([0, 0, 47, 19], fill=S.HULL, outline=INK)
    d.rectangle([0, 0, 47, 2], fill=S.HULL_L)
    for (x, y) in ((3, 4), (43, 4), (3, 15), (43, 15)):
        d.rectangle([x, y, x + 1, y + 1], fill=S.HULL_D)
    d.line([(4, 5), (14, 9), (11, 12), (24, 11), (21, 16), (43, 14)], fill=hexc('0c1018'), width=3)
    d.polygon([(12, 3), (22, 7), (20, 11), (10, 7)], fill=hexc('f0c020'), outline=hexc('7a5a10'))
    d.polygon([(10, 12), (20, 7), (23, 11), (13, 16)], fill=hexc('e8b010'), outline=hexc('7a5a10'))
    d.line([(26, 6), (30, 10)], fill=WHITE)
    d.rectangle([3, 21, 44, 30], fill=S.SIGN, outline=hexc('5a6678'))
    return im, [(4, 21, 40, 9, 'technical debt', SIGN_INK)]


def drone():
    """3 by 2 tiles (48 by 32): a round porthole with a wet streak on the glass and a window cleaning drone, four
    rotors, a camera eye and a squeegee arm, beside it."""
    im, d = canvas(48, 32)
    d.rectangle([0, 4, 22, 31], fill=S.HULL, outline=INK)
    d.ellipse([3, 8, 20, 25], fill=hexc('c4ccd8'), outline=INK)
    d.ellipse([5, 10, 18, 23], fill=hexc('0a1226'), outline=hexc('3a4454'))
    d.line([(8, 12), (14, 20)], fill=hexc('6aa0d8'), width=2)
    d.line([(7, 20), (10, 21)], fill=hexc('6aa0d8'))
    d.point((9, 13), fill=WHITE)
    d.rectangle([26, 8, 40, 17], fill=hexc('e8ecf0'), outline=INK)
    d.rectangle([29, 11, 37, 14], fill=hexc('3cc8c0'))
    d.ellipse([31, 11, 35, 14], fill=hexc('0c1018'))
    for (x, y) in ((25, 6), (40, 6), (25, 17), (40, 17)):
        d.ellipse([x - 4, y - 2, x + 5, y + 2], fill=hexc('c4ccd8'), outline=INK)
    d.line([(26, 15), (20, 19)], fill=GREY_D, width=2)
    d.rectangle([14, 18, 21, 21], fill=hexc('3c78d0'), outline=INK)
    d.line([(33, 18), (33, 22)], fill=hexc('8a96a8'))
    return im, []


def cart():
    """3 by 2 tiles: a cargo cart on four wheels with two plain boxes and a strap."""
    im, d = canvas(48, 32)
    d.rectangle([2, 18, 45, 24], fill=hexc('6a7688'), outline=INK)
    d.rectangle([2, 18, 45, 19], fill=hexc('b8c4d4'))
    for x in (6, 36):
        d.ellipse([x, 23, x + 7, 30], fill=hexc('2a3444'), outline=INK)
    d.rectangle([5, 6, 22, 18], fill=hexc('c8a050'), outline=INK)
    d.line([(13, 6), (13, 18)], fill=hexc('8a6a30'))
    d.rectangle([24, 9, 41, 18], fill=hexc('5a9ab0'), outline=INK)
    d.line([(24, 13), (41, 13)], fill=hexc('2a6a80'))
    d.line([(42, 18), (44, 4)], fill=hexc('c4ccd8'), width=2)
    return im, []


def suit_rack():
    """2 by 3 tiles: a wall rack with two pressure suits on hooks and their helmets above."""
    im, d = canvas(32, 48)
    d.rectangle([0, 0, 31, 47], fill=hexc('5a6a80'), outline=INK)
    d.rectangle([0, 0, 31, 3], fill=hexc('96a2b4'))
    for x0, col in ((3, hexc('e8e8e4')), (18, hexc('f08a3c'))):
        d.ellipse([x0, 6, x0 + 10, 16], fill=hexc('c8d8e8'), outline=INK)
        d.ellipse([x0 + 2, 8, x0 + 8, 13], fill=hexc('2a6a9c'))
        d.rectangle([x0 - 1, 17, x0 + 11, 34], fill=col, outline=INK)
        d.rectangle([x0 + 1, 35, x0 + 4, 44], fill=col, outline=INK)
        d.rectangle([x0 + 6, 35, x0 + 9, 44], fill=col, outline=INK)
    return im, []


def cot():
    """3 by 2 tiles: a med bay cot with a pillow, a blanket and a green cross on the wall plate."""
    im, d = canvas(48, 32)
    d.rectangle([2, 10, 45, 26], fill=hexc('6a7688'), outline=INK)
    d.rectangle([4, 8, 43, 20], fill=hexc('e8ecf0'), outline=INK)
    d.rectangle([5, 9, 14, 15], fill=hexc('c8d0dc'))
    d.rectangle([17, 10, 42, 19], fill=hexc('5a9ab0'))
    d.rectangle([20, 0, 30, 7], fill=hexc('e8ecf0'), outline=INK)
    d.rectangle([24, 1, 26, 6], fill=hexc('3ac070'))
    d.rectangle([22, 3, 28, 4], fill=hexc('3ac070'))
    d.rectangle([4, 26, 7, 30], fill=hexc('3a4454'))
    d.rectangle([40, 26, 43, 30], fill=hexc('3a4454'))
    return im, []


def pipes(tiles_w=3):
    """3 by 1 tiles: a run of three pipes with flanges, one teal, one amber, one grey."""
    w = tiles_w * 16
    im, d = canvas(w, 16)
    for y, col in ((2, hexc('3cc8c0')), (7, hexc('e08a3c')), (12, hexc('96a2b4'))):
        d.rectangle([0, y, w - 1, y + 2], fill=col, outline=INK)
    for x in range(8, w, 16):
        d.rectangle([x, 0, x + 2, 15], fill=hexc('5a6678'), outline=INK)
    return im, []


PATCH = {'galley': ((150, 140, 120, 90), (130, 122, 104, 90)), 'engine': ((90, 100, 120, 110), (70, 80, 100, 110)),
         'stores': ((140, 130, 80, 70), (120, 112, 70, 70)), 'hangar': ((80, 110, 140, 90), (64, 94, 126, 90))}


def zone_patch(w, h, kind='engine'):
    """A floor of its own under one area of the lower deck: a two tone checker of 16 px, no outline. kind:
    galley (warm), engine (dark blue grey), stores (amber), hangar (blue)."""
    a, b = PATCH[kind]
    im, d = canvas(w, h)
    for y in range(0, h, 16):
        for x in range(0, w, 16):
            d.rectangle([x, y, x + 15, y + 15], fill=a if ((x + y) // 16) % 2 == 0 else b)
    return im

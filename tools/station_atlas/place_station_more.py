# The landmarks of the station (night run NR, turn NR.18, step P.1, brief 5.3): the robot arm outside the hull
# (the main landmark), the gravity ring, reactor, cargo boxes, escape pod, dish, glass dome, coffee machine,
# bin, hull crack, docking board, window drone, second airlock, and the lost sock. Each returns (image, texts);
# texts are (x, y, w, h, text, colour) in 1x pixels that the composer sets as real text after scaling. Own
# drawings, no pack, nothing downloaded. Needs Pillow. LF, pure ASCII.
import math
from PIL import Image, ImageDraw
import place_art as A
import place_station_art as S
from place_art import canvas, hexc, INK, WHITE, GREY, GREY_D, GREY_L, GREEN, GREEN_D, GREEN_L

T = 16
SIGN_INK = S.SIGN_INK


def sign_plate(d, x0, y0, x1, y1):
    d.rectangle([x0, y0, x1, y1], fill=S.SIGN, outline=hexc('5a6678'))


def robot_arm(frame=0):
    """8 by 3 tiles (128 by 48), the main landmark: a robot arm on the outside of the hull. A square base plate,
    an upright boom, an elbow, a forearm and a two finger claw that holds a cargo box. frame 1 swings the
    forearm up by two pixels."""
    im, d = canvas(128, 48)
    d.rectangle([12, 40, 60, 47], fill=hexc('6a7688'), outline=INK)
    d.rectangle([12, 40, 60, 42], fill=hexc('b8c4d4'))
    for x in range(16, 58, 10):
        d.rectangle([x, 44, x + 2, 45], fill=hexc('3a4454'))
    d.rectangle([28, 30, 44, 40], fill=hexc('8a96a8'), outline=INK)
    d.ellipse([24, 26, 40, 42], fill=hexc('b8c4d4'), outline=INK)
    d.line([(32, 34), (32, 10)], fill=INK, width=13)
    d.line([(32, 34), (32, 10)], fill=hexc('d8dee8'), width=10)
    d.line([(30, 30), (30, 12)], fill=hexc('f0f4f8'), width=1)
    d.ellipse([24, 2, 42, 20], fill=hexc('e08a3c'), outline=INK)
    d.ellipse([30, 8, 36, 14], fill=hexc('f0b060'))
    ey = 9 - frame * 2
    d.line([(33, 11), (74, ey)], fill=INK, width=12)
    d.line([(33, 11), (74, ey)], fill=hexc('d8dee8'), width=9)
    d.line([(36, 9), (72, ey - 2)], fill=hexc('f0f4f8'), width=1)
    d.ellipse([66, ey - 8, 84, ey + 8], fill=hexc('e08a3c'), outline=INK)
    d.rectangle([80, ey - 4, 92, ey + 3], fill=hexc('8a96a8'), outline=INK)
    d.polygon([(92, ey - 6), (106, ey - 6), (106, ey - 3), (95, ey - 3)], fill=hexc('c4ccd8'), outline=INK)
    d.polygon([(92, ey + 5), (106, ey + 5), (106, ey + 2), (95, ey + 2)], fill=hexc('c4ccd8'), outline=INK)
    d.rectangle([100, ey - 3, 120, ey + 14], fill=hexc('c8a050'), outline=INK)
    d.line([(100, ey + 4), (120, ey + 4)], fill=hexc('8a6a30'))
    d.line([(110, ey - 3), (110, ey + 14)], fill=hexc('8a6a30'))
    d.rectangle([66, 18, 78, 22], fill=hexc('3cc8c0'))
    return im, []


def gravity_ring(frame=0):
    """5 by 5 tiles (80 by 80): the gravity ring, a rotating ring set in the deck. Eight lit segments, one set
    brighter for each frame; a hub with a railing. Seen from above."""
    im, d = canvas(80, 80)
    d.ellipse([0, 0, 79, 79], fill=hexc('2a3444'), outline=INK)
    d.ellipse([3, 3, 76, 76], fill=hexc('5a6678'), outline=hexc('3a4454'))
    d.ellipse([12, 12, 67, 67], fill=hexc('1c2430'), outline=INK)
    for k in range(8):
        a0 = k * 45 + frame * 22
        on = (k + frame) % 2 == 0
        d.pieslice([5, 5, 74, 74], a0 + 3, a0 + 42, fill=hexc('3cc8c0') if on else hexc('1c7c80'))
    d.ellipse([12, 12, 67, 67], fill=hexc('1c2430'), outline=INK)
    d.ellipse([22, 22, 57, 57], fill=hexc('8a96a8'), outline=INK)
    d.ellipse([27, 27, 52, 52], fill=hexc('b8c4d4'), outline=INK)
    for k in range(8):
        a = math.radians(k * 45)
        d.line([(40 + math.cos(a) * 9, 40 + math.sin(a) * 9), (40 + math.cos(a) * 24, 40 + math.sin(a) * 24)], fill=hexc('3a4454'))
    d.ellipse([34, 34, 45, 45], fill=hexc('e08a3c'), outline=INK)
    return im, []


def reactor(vent=False):
    """3 by 3 tiles: a reactor drum with a glowing core window, cooling fins and a vent pipe on top. vent adds
    a plume of steam."""
    im, d = canvas(48, 48)
    d.rectangle([4, 16, 43, 46], fill=hexc('5a6678'), outline=INK)
    d.rectangle([4, 16, 43, 20], fill=hexc('96a2b4'))
    d.ellipse([12, 22, 35, 42], fill=hexc('1c2430'), outline=INK)
    d.ellipse([15, 25, 32, 39], fill=hexc('f08a3c'))
    d.ellipse([19, 28, 28, 36], fill=hexc('f8e090'))
    for x in range(6, 43, 6):
        d.line([(x, 43), (x, 45)], fill=hexc('3a4454'))
    d.rectangle([20, 6, 27, 16], fill=hexc('7a8698'), outline=INK)
    d.rectangle([18, 4, 29, 7], fill=hexc('96a2b4'), outline=INK)
    for (x, y) in ((6, 18), (38, 18)):
        d.polygon([(x, y), (x + 3, y), (x + 3, y + 2)], fill=hexc('f0c020'))
    if vent:
        for (cx, cy, r) in ((24, 2, 4), (28, 0, 3), (20, 0, 3)):
            d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=hexc('e8f0f8'))
    return im, []


def cargo():
    """3 by 2 tiles: three cargo boxes stacked, a strap across each, the lowest one stencilled ARCHIVE."""
    im, d = canvas(48, 32)
    d.rectangle([2, 14, 45, 31], fill=hexc('8a96a8'), outline=INK)
    d.line([(2, 20), (45, 20)], fill=hexc('5a6678'))
    d.rectangle([6, 4, 26, 14], fill=hexc('c8a050'), outline=INK)
    d.line([(16, 4), (16, 14)], fill=hexc('8a6a30'))
    d.rectangle([28, 8, 42, 14], fill=hexc('e08a3c'), outline=INK)
    d.line([(35, 8), (35, 14)], fill=hexc('a05a20'))
    d.rectangle([4, 22, 43, 29], fill=hexc('e8ecf0'))
    return im, [(4, 22, 40, 8, 'ARCHIVE', SIGN_INK)]


def pod():
    """3 by 3 tiles: an escape pod, a round hatch window, a stripe, a hand written sign "out of order"."""
    im, d = canvas(48, 48)
    d.ellipse([4, 2, 43, 46], fill=hexc('e8ecf0'), outline=INK)
    d.ellipse([8, 6, 39, 42], fill=hexc('c8d0dc'))
    d.rectangle([4, 20, 43, 26], fill=hexc('e08a3c'))
    d.ellipse([16, 9, 31, 22], fill=hexc('2a6a9c'), outline=INK)
    d.point((19, 12), fill=WHITE)
    d.rectangle([6, 30, 41, 42], fill=hexc('f4f0d8'), outline=hexc('7a6a48'))
    d.line([(4, 29), (10, 33)], fill=hexc('c8a050'))
    return im, [(7, 32, 34, 8, 'out of order', SIGN_INK)]


def dish():
    """3 by 3 tiles: a dish antenna on a mast outside the hull, the feed on a three leg arm."""
    im, d = canvas(48, 48)
    d.rectangle([20, 30, 27, 47], fill=hexc('6a7688'), outline=INK)
    d.rectangle([12, 42, 35, 47], fill=hexc('8a96a8'), outline=INK)
    d.ellipse([4, 6, 43, 36], fill=hexc('c4ccd8'), outline=INK)
    d.ellipse([10, 11, 37, 31], fill=hexc('e8ecf0'))
    d.ellipse([18, 16, 29, 25], fill=hexc('8a96a8'), outline=INK)
    d.line([(23, 20), (36, 4)], fill=INK, width=2)
    d.ellipse([34, 1, 40, 7], fill=hexc('e08a3c'), outline=INK)
    d.point((8, 12), fill=WHITE)
    return im, []


def dome():
    """4 by 3 tiles: a glass dome over a bed with tomato plants, red tomatoes on the vines."""
    im, d = canvas(64, 48)
    d.rectangle([4, 30, 59, 46], fill=hexc('5a6678'), outline=INK)
    d.rectangle([6, 32, 57, 44], fill=hexc('4a3220'))
    d.pieslice([2, 2, 61, 60], 180, 360, fill=hexc('bcdcec'), outline=hexc('5a7a8c'))
    d.pieslice([8, 8, 55, 54], 180, 360, fill=hexc('d8f0fa'))
    for x in (12, 24, 36, 48):
        d.line([(x, 38), (x + 1, 18)], fill=GREEN_D, width=2)
        d.ellipse([x - 4, 18, x + 5, 24], fill=GREEN, outline=GREEN_D)
        d.ellipse([x - 5, 26, x + 6, 32], fill=GREEN_L, outline=GREEN_D)
        d.ellipse([x - 1, 28, x + 3, 32], fill=hexc('e04838'), outline=hexc('7a1c14'))
        d.ellipse([x + 3, 21, x + 6, 24], fill=hexc('e04838'), outline=hexc('7a1c14'))
    d.line([(14, 10), (22, 6)], fill=WHITE)
    return im, []


def coffee(blob_dx=0):
    """2 by 2 tiles: a coffee machine on a counter with a ball of coffee floating above the cup."""
    im, d = canvas(32, 32)
    d.rectangle([4, 10, 22, 30], fill=hexc('5a6678'), outline=INK)
    d.rectangle([6, 12, 20, 18], fill=hexc('1c2430'))
    d.rectangle([8, 14, 10, 16], fill=hexc('5ae070'))
    d.rectangle([9, 20, 17, 27], fill=hexc('2a3444'), outline=INK)
    d.rectangle([22, 24, 29, 30], fill=hexc('e8ecf0'), outline=GREY_D)
    d.ellipse([20 + blob_dx, 12, 28 + blob_dx, 21], fill=hexc('7a4a28'), outline=hexc('3a2010'))
    d.point((22 + blob_dx, 14), fill=hexc('c8a070'))
    d.line([(24, 22), (24, 24)], fill=hexc('7a4a28'))
    return im, []


def bin_legacy():
    """2 by 2 tiles: a bin of space junk, a bent panel and a broken antenna sticking out, labelled legacy."""
    im, d = canvas(32, 32)
    d.polygon([(4, 12), (28, 12), (25, 30), (7, 30)], fill=hexc('5a6678'), outline=INK)
    d.line([(10, 12), (6, 2)], fill=hexc('c4ccd8'), width=2)
    d.rectangle([14, 3, 24, 11], fill=hexc('2a6a9c'), outline=INK)
    d.line([(15, 5), (23, 9)], fill=hexc('5aa9ff'))
    d.line([(24, 12), (28, 5)], fill=hexc('e08a3c'), width=2)
    d.rectangle([8, 19, 24, 26], fill=hexc('e8ecf0'))
    return im, [(8, 19, 17, 8, 'legacy', SIGN_INK)]


def crack():
    """3 by 2 tiles: a crack across the deck plate under two strips of tape, a label "technical debt"."""
    im, d = canvas(48, 32)
    d.line([(2, 4), (14, 10), (11, 15), (26, 20), (22, 24), (45, 28)], fill=hexc('1c2430'), width=2)
    d.polygon([(10, 6), (18, 5), (20, 10), (12, 11)], fill=hexc('f0c020'), outline=hexc('7a5a10'))
    d.polygon([(22, 17), (32, 16), (33, 22), (23, 23)], fill=hexc('f0c020'), outline=hexc('7a5a10'))
    d.rectangle([4, 20, 40, 30], fill=hexc('e8ecf0'), outline=hexc('5a6678'))
    return im, [(5, 20, 34, 8, 'technical debt', SIGN_INK)]


def dock_board():
    """6 by 2 tiles: the docking board, a dark panel with an amber frame and two lines of text."""
    im, d = canvas(96, 32)
    d.rectangle([0, 0, 95, 31], fill=hexc('2a3444'), outline=INK)
    d.rectangle([3, 3, 92, 28], fill=hexc('10141c'), outline=hexc('f5b841'))
    d.rectangle([4, 4, 91, 8], fill=hexc('3a4454'))
    for x in range(8, 88, 10):
        d.point((x, 6), fill=hexc('5ae070'))
    return im, [(6, 10, 84, 8, 'days since the last', hexc('f5b841')), (6, 18, 84, 8, 'force push: 0', hexc('5ae070'))]


def drone(frame=0):
    """2 by 1 tiles: a window cleaning drone with a squeegee arm and two small rotors, outside a porthole."""
    im, d = canvas(32, 16)
    d.rectangle([8, 5, 22, 12], fill=hexc('e8ecf0'), outline=INK)
    d.rectangle([11, 7, 19, 9], fill=hexc('3cc8c0'))
    d.line([(2, 3 + frame), (12, 3 + frame)], fill=hexc('c4ccd8'), width=2)
    d.line([(18, 3 + frame), (28, 3 + frame)], fill=hexc('c4ccd8'), width=2)
    d.line([(22, 10), (29, 14)], fill=GREY_D, width=2)
    d.rectangle([27, 13, 31, 15], fill=hexc('3c78d0'))
    return im, []


def airlock2():
    """2 by 3 tiles: a second airlock door in a frame, a lamp, and a sign "do not open (again)" on the door."""
    im, d = canvas(32, 48)
    d.rectangle([0, 0, 31, 47], fill=hexc('6a7688'), outline=INK)
    d.rectangle([4, 6, 27, 44], fill=hexc('96a2b4'), outline=INK)
    d.ellipse([10, 10, 21, 21], fill=hexc('2a3444'), outline=INK)
    d.ellipse([13, 13, 18, 18], fill=hexc('0a1226'))
    d.rectangle([13, 2, 18, 4], fill=hexc('ff6b6b'))
    d.rectangle([5, 26, 26, 41], fill=hexc('f4f0d8'), outline=hexc('7a6a48'))
    d.line([(4, 24), (27, 24)], fill=hexc('f0c020'), width=2)
    return im, [(6, 28, 20, 6, 'do not open', SIGN_INK), (6, 34, 20, 6, '(again)', SIGN_INK)]


def crate_friday():
    """2 by 2 tiles: a crate "do not deploy" by the airlock on a Friday after 16:00."""
    im, d = canvas(32, 32)
    d.rectangle([2, 6, 29, 30], fill=hexc('c8a050'), outline=INK)
    d.line([(2, 14), (29, 14)], fill=hexc('8a6a30'))
    d.rectangle([5, 17, 26, 27], fill=hexc('e8ecf0'))
    return im, [(5, 17, 22, 5, 'do not', SIGN_INK), (5, 22, 22, 5, 'deploy', SIGN_INK)]


def supply_crates():
    # 2 by 2 tiles: two stacked supply crates with teal straps
    im, d = canvas(32, 32)
    d.rectangle([2, 14, 29, 30], fill=hexc('8a96a8'), outline=INK)
    d.line([(2, 22), (29, 22)], fill=hexc('5a6678'))
    d.rectangle([6, 4, 24, 14], fill=hexc('96a2b4'), outline=INK)
    d.line([(15, 4), (15, 14)], fill=S.TEAL_D)
    d.line([(15, 14), (15, 30)], fill=S.TEAL_D)
    return im, []


def workbench():
    # 3 by 2 tiles: a workbench with a vice, a toolbox and a coil of cable
    im, d = canvas(48, 32)
    d.rectangle([2, 8, 45, 22], fill=hexc('8a96a8'), outline=INK)
    d.rectangle([2, 8, 45, 12], fill=hexc('b8c4d4'))
    d.rectangle([2, 22, 6, 30], fill=hexc('5a6678'), outline=INK)
    d.rectangle([41, 22, 45, 30], fill=hexc('5a6678'), outline=INK)
    d.rectangle([8, 2, 16, 8], fill=hexc('e04838'), outline=INK)
    d.rectangle([28, 3, 33, 8], fill=hexc('3a4454'), outline=INK)
    d.ellipse([35, 3, 43, 9], outline=hexc('e08a3c'), width=2)
    return im, []


def sock():
    # 14 by 8: one lost striped sock floating
    im, d = canvas(14, 8)
    d.rectangle([2, 0, 7, 4], fill=hexc('e8ecf0'), outline=INK)
    d.rectangle([2, 1, 7, 1], fill=hexc('e04838'))
    d.rectangle([2, 3, 7, 3], fill=hexc('e04838'))
    d.rectangle([5, 4, 12, 7], fill=hexc('e8ecf0'), outline=INK)
    d.line([(8, 5), (11, 5)], fill=hexc('e04838'))
    return im, []


def pool(w, h, col, a=16, n=8):
    # a soft light pool for the night, brightest in the middle, no hard edge
    im = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    for i in range(n):
        layer = Image.new('RGBA', (w, h), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * w // (2 * n), i * h // (2 * n), w - 1 - i * w // (2 * n), h - 1 - i * h // (2 * n)], fill=col + (a,))
        im.alpha_composite(layer)
    return im


def zone_patch(w, h):
    # a darker plated area under a group of things: a border line and a hazard dash at two corners
    im, d = canvas(w, h)
    d.rectangle([0, 0, w - 1, h - 1], fill=(70, 86, 108, 70))
    d.rectangle([1, 1, w - 2, h - 2], outline=hexc('3cc8c0'))
    return im


def rail(tiles_w):
    # a low railing round the gravity ring: posts and a rail, one tile wide strips are tiled by the composer
    w = tiles_w * T
    im, d = canvas(w, T)
    d.line([(0, 7), (w - 1, 7)], fill=hexc('e08a3c'))
    for x in range(0, w, 8):
        d.rectangle([x, 5, x + 1, 10], fill=hexc('c4ccd8'))
    return im


# NR.20: the sprites redrawn by the review of NR.19 take over the old names
from place_station_fix import gravity_ring, reactor, sock, robot_arm  # noqa: E402,F401
from place_station_fix2 import crack, drone, cart, suit_rack, cot, pipes, zone_patch  # noqa: E402,F401

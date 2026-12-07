# The landmarks of the war room (night run NR, turn NR.13, step P.1, brief 5.2): the map table (main), the
# radar dish, the siren lamp, the coffee urn "fuel", the shredder with its bin "postmortems", the incident
# board, the big red button "do not", the server rack with a bucket under the drip, the blast door "prod",
# the bunk "on call", the pizza boxes, the pneumatic tube "escalations", the exit sign that points at a wall,
# and the floor things that fill the ground. Own drawings, no pack, nothing downloaded. Each function returns
# (image, texts), texts = (x, y, w, h, text, colour) in 1x pixels. Needs Pillow. LF, pure ASCII.
from PIL import Image, ImageDraw
import place_art as A
import place_war_room_art as W
from place_art import canvas, hexc, INK, WHITE, GREY, GREY_D, GREY_L, GREEN, GREEN_D, GREEN_L, RED, YEL

T = 16
SIGN_INK = W.SIGN_INK


def _plate(d, x, y, w, h):
    d.rectangle([x, y, x + w - 1, y + h - 1], fill=hexc('e8e4d0'), outline=hexc('5a6676'))


def map_table():
    # 8 by 5 tiles, the main landmark: a steel table lit from inside, a glass top with a map and one marker per space
    im, d = canvas(128, 80)
    d.rectangle([4, 10, 123, 75], fill=hexc('2a303a'), outline=INK)
    d.rectangle([4, 66, 123, 75], fill=hexc('3a424e'), outline=INK)
    for x in (10, 112):
        d.rectangle([x, 70, x + 5, 79], fill=hexc('14181e'))
    d.rectangle([8, 14, 119, 64], fill=hexc('5a6676'))
    d.rectangle([10, 16, 117, 62], fill=hexc('1a4a7a'))
    for gx in range(10, 118, 9):
        d.line([(gx, 16), (gx, 62)], fill=hexc('2a6aa0'))
    for gy in range(16, 63, 9):
        d.line([(10, gy), (117, gy)], fill=hexc('2a6aa0'))
    for pts in (((16, 30), (30, 22), (44, 28), (46, 44), (36, 56), (22, 50)), ((62, 24), (84, 20), (98, 30), (92, 46),
                                                                               (72, 52), (60, 40)),
                ((100, 48), (112, 44), (114, 58), (102, 58))):
        d.polygon(pts, fill=hexc('2a8a6a'), outline=hexc('5ac0a0'))
    d.line([(10, 62), (117, 16)], fill=hexc('5ab8f0'))
    for (x, y, c) in ((34, 36, 'f5b841'), (80, 32, 'ff6b6b'), (104, 52, '5aa9ff')):
        d.line([(x, y), (x, y - 7)], fill=INK)
        d.ellipse([x - 3, y - 11, x + 3, y - 5], fill=hexc(c), outline=INK)
    for i in range(5):
        layer = Image.new('RGBA', (128, 80), (0, 0, 0, 0))
        ImageDraw.Draw(layer).rectangle([10 - i, 16 - i, 117 + i, 62 + i], outline=(120, 210, 255, 40 - i * 7))
        im.alpha_composite(layer)
    return im, []


def radar(frame=0):
    # 2 by 3 tiles: a satellite dish seen from above (a round bowl with rings), a feed arm with a horn in the
    # middle, on a mast and a hazard base; the arm points left or right in two frames
    im, d = canvas(32, 48)
    d.ellipse([3, 36, 28, 46], fill=(0, 0, 0, 60))
    d.rectangle([4, 38, 27, 47], fill=hexc('4a5260'), outline=INK)
    for x in range(4, 28, 8):
        d.polygon([(x, 47), (x + 4, 47), (x + 8, 43), (x + 4, 43)], fill=W.HAZ_Y)
    d.rectangle([14, 26, 17, 38], fill=hexc('8a94a4'), outline=INK)
    d.ellipse([2, 2, 29, 28], fill=hexc('c4ccd8'), outline=INK)
    d.ellipse([5, 5, 26, 25], fill=hexc('9aa6b8'), outline=hexc('7a8698'))
    d.ellipse([9, 9, 22, 21], fill=hexc('b4c0d0'))
    d.ellipse([13, 13, 18, 17], fill=hexc('6a7688'))
    ex = {0: 5, 1: 26, 2: 15}[frame]
    d.line([(15, 15), (ex, 4)], fill=hexc('2a303a'), width=2)
    d.rectangle([ex - 2, 1, ex + 2, 5], fill=hexc('f5b841'), outline=INK)
    if frame < 2:
        d.arc([0, 0, 31, 30], 200 if frame == 0 else 320, 250 if frame == 0 else 370, fill=hexc('5ae070'))
    return im, []

def siren(on):
    # 2 by 2 tiles: a rotating emergency beacon on a base with bolts: a red dome with a bright spot; on (the burn is
    # high) a yellow reflector turns inside it and beams of light run out to both sides
    im, d = canvas(32, 32)
    d.ellipse([3, 26, 28, 31], fill=(0, 0, 0, 60))
    if on:
        for k in range(4):
            layer = Image.new('RGBA', (32, 32), (0, 0, 0, 0))
            ld = ImageDraw.Draw(layer)
            ld.polygon([(21, 14), (31, 5 + k * 2), (31, 23 - k * 2)], fill=(255, 140, 70, 46))
            ld.polygon([(10, 14), (0, 5 + k * 2), (0, 23 - k * 2)], fill=(255, 140, 70, 46))
            im.alpha_composite(layer)
        d = ImageDraw.Draw(im)
    d.rectangle([6, 22, 25, 29], fill=hexc('4a5260'), outline=INK)
    for x in (8, 22):
        d.point((x, 26), fill=hexc('c4ccd8'))
    d.rectangle([8, 20, 23, 23], fill=W.HAZ_K, outline=INK)
    for x in range(9, 22, 6):
        d.polygon([(x, 23), (x + 3, 23), (x + 5, 20), (x + 2, 20)], fill=W.HAZ_Y)
    d.pieslice([7, 5, 24, 24], 180, 360, fill=hexc('ff4a3a') if on else hexc('8a1c1c'), outline=INK)
    d.rectangle([7, 14, 24, 21], fill=hexc('ff4a3a') if on else hexc('8a1c1c'), outline=INK)
    d.rectangle([10, 9, 13, 13], fill=hexc('ffd0c0') if on else hexc('b03030'))
    if on:
        d.rectangle([14, 12, 20, 18], fill=hexc('f8d040'))
    return im, []

def coffee_urn():
    # 2 by 2 tiles: a big steel urn on a counter with a tap and a row of cups, the sign "fuel"
    im, d = canvas(32, 32)
    d.rectangle([0, 18, 31, 31], fill=hexc('3a424e'), outline=INK)
    d.rectangle([0, 18, 31, 20], fill=hexc('7a8698'))
    d.rectangle([5, 1, 18, 17], fill=hexc('b8c0cc'), outline=INK)
    d.rectangle([7, 3, 9, 15], fill=hexc('e8ecf4'))
    d.rectangle([7, 0, 16, 1], fill=hexc('8a94a4'), outline=INK)
    d.rectangle([18, 10, 21, 12], fill=hexc('8a94a4'), outline=INK)
    d.rectangle([20, 12, 21, 15], fill=hexc('2a303a'))
    d.rectangle([9, 5, 14, 8], fill=hexc('14181e'))
    d.point((11, 6), fill=hexc('f5b841'))
    for x in (23, 27):
        d.rectangle([x, 14, x + 3, 17], fill=WHITE, outline=GREY_D)
    _plate(d, 3, 22, 20, 7)
    return im, [(4, 22, 18, 7, 'fuel', SIGN_INK)]


def shredder():
    # 3 by 2 tiles: an office shredder with a wide slot, strips of paper falling into a bin that is full of curls,
    # the label "postmortems"
    im, d = canvas(48, 32)
    d.rectangle([1, 1, 26, 14], fill=hexc('6a7688'), outline=INK)
    d.rectangle([4, 3, 23, 6], fill=hexc('14181e'))
    d.rectangle([5, 8, 11, 10], fill=hexc('5ae070'))
    for x in range(6, 22, 2):
        d.line([(x, 6), (x, 15 + (x % 3))], fill=hexc('f4f0e0'))
    d.rectangle([3, 15, 24, 31], fill=hexc('3a424e'), outline=INK)
    for (x, y) in ((5, 16), (9, 18), (13, 16), (17, 18), (7, 21), (12, 21), (18, 21)):
        d.arc([x, y, x + 5, y + 5], 0, 280, fill=hexc('f4f0e0'))
    d.rectangle([26, 6, 47, 31], fill=hexc('4a5260'), outline=INK)
    for (x, y) in ((30, 3), (34, 1), (39, 2), (43, 3), (32, 6), (37, 5), (41, 6)):
        d.rectangle([x, y, x + 4, y + 3], fill=hexc('e8e4d0'), outline=hexc('9a9a90'))
    _plate(d, 26, 20, 22, 8)
    return im, [(26, 20, 22, 8, 'postmortems', SIGN_INK)]

def incident_board():
    # 6 by 2 tiles: a black board with a red lit zero, the days since the last incident
    im, d = canvas(96, 32)
    d.rectangle([0, 0, 95, 31], fill=hexc('2a303a'), outline=INK)
    d.rectangle([3, 3, 92, 28], fill=hexc('0c0e12'))
    d.rectangle([76, 6, 90, 25], fill=hexc('2a0c10'))
    d.rectangle([79, 8, 87, 10], fill=hexc('ff4a3a'))
    d.rectangle([79, 22, 87, 24], fill=hexc('ff4a3a'))
    d.rectangle([79, 8, 81, 24], fill=hexc('ff4a3a'))
    d.rectangle([85, 8, 87, 24], fill=hexc('ff4a3a'))
    return im, [(6, 6, 66, 6, 'days since the last', hexc('f5b841')), (6, 15, 66, 6, 'incident: 0', hexc('f5b841'))]


def red_button():
    # 2 by 2 tiles: a pedestal with a clear cover over a big red button, the plate "do not"
    im, d = canvas(32, 32)
    d.rectangle([8, 14, 23, 25], fill=hexc('4a5260'), outline=INK)
    d.rectangle([5, 25, 26, 31], fill=hexc('3a424e'), outline=INK)
    d.rectangle([10, 3, 21, 14], fill=hexc('bcdcec'), outline=hexc('5a7a8c'))
    d.rectangle([12, 4, 14, 7], fill=WHITE)
    d.ellipse([11, 8, 20, 14], fill=hexc('e03828'), outline=hexc('7a1c14'))
    d.rectangle([9, 14, 22, 15], fill=W.HAZ_Y)
    _plate(d, 5, 18, 22, 7)
    return im, [(5, 18, 22, 7, 'do not', SIGN_INK)]


def server_rack():
    # 2 by 3 tiles: a rack with blinking lights and a drip from its top into a bucket
    im, d = canvas(32, 48)
    d.rectangle([2, 0, 20, 36], fill=hexc('2a303a'), outline=INK)
    for y in range(3, 34, 5):
        d.rectangle([4, y, 18, y + 3], fill=hexc('3a424e'), outline=hexc('14181e'))
        for x, c in ((6, '5ae070'), (9, 'f5b841' if y % 10 == 3 else '5ae070'), (12, '5ae070'), (15, 'ff6b6b' if y == 13 else '5ae070')):
            d.point((x, y + 1), fill=hexc(c))
    d.rectangle([14, 5, 14, 9], fill=hexc('8ac8f0'))
    d.point((14, 14), fill=hexc('8ac8f0'))
    d.line([(14, 20), (14, 21)], fill=hexc('8ac8f0'))
    d.rectangle([22, 38, 31, 47], fill=hexc('8a94a4'), outline=INK)
    d.rectangle([23, 38, 30, 40], fill=hexc('5a9ac8'))
    d.line([(22, 38), (31, 38)], fill=hexc('c4ccd8'))
    d.rectangle([2, 36, 20, 47], fill=hexc('3a424e'), outline=INK)
    return im, []


def blast_door():
    # 4 by 3 tiles: a square sliding door with a red frame, a slot window and a rail on top, the plate "prod"
    im, d = canvas(64, 48)
    d.rectangle([0, 0, 63, 47], fill=hexc('a02828'), outline=INK)
    d.rectangle([4, 6, 59, 47], fill=hexc('6a7688'), outline=INK)
    d.rectangle([4, 2, 59, 5], fill=hexc('3a424e'), outline=INK)
    d.line([(32, 6), (32, 47)], fill=hexc('2a303a'))
    d.rectangle([12, 16, 25, 21], fill=hexc('1a2230'), outline=INK)
    d.rectangle([39, 16, 52, 21], fill=hexc('1a2230'), outline=INK)
    d.rectangle([28, 28, 29, 38], fill=hexc('c4ccd8'), outline=INK)
    d.rectangle([34, 28, 35, 38], fill=hexc('c4ccd8'), outline=INK)
    for x in range(4, 56, 8):
        d.polygon([(x, 47), (x + 4, 47), (x + 8, 42), (x + 4, 42)], fill=W.HAZ_Y)
    _plate(d, 20, 6, 24, 7)
    return im, [(20, 6, 24, 7, 'prod', SIGN_INK)]


def bunk():
    # 4 by 3 tiles: a two level bunk with a grey blanket and a pillow, the plate "on call"
    im, d = canvas(64, 48)
    d.rectangle([2, 4, 5, 47], fill=hexc('4a5260'), outline=INK)
    d.rectangle([58, 4, 61, 47], fill=hexc('4a5260'), outline=INK)
    for y0, c in ((6, '5a6a82'), (28, '6a5a52')):
        d.rectangle([5, y0 + 8, 58, y0 + 13], fill=hexc('3a424e'), outline=INK)
        d.rectangle([6, y0, 57, y0 + 9], fill=hexc(c), outline=INK)
        d.rectangle([8, y0 + 2, 17, y0 + 7], fill=hexc('e8e4d0'), outline=hexc('9a9a90'))
        for x in range(22, 56, 6):
            d.line([(x, y0 + 1), (x, y0 + 8)], fill=hexc('4a5870' if y0 == 6 else '5a4a42'))
    d.rectangle([40, 15, 56, 22], fill=hexc('4a5870'))
    _plate(d, 20, 40, 24, 7)
    return im, [(20, 40, 24, 7, 'on call', SIGN_INK)]


def pizza(n=2):
    # 2 by 3 tiles: a stack of n pizza boxes (a box per working agent, five at most); the top box stands open on a
    # round pizza with a slice missing and red slices of salami
    im, d = canvas(32, 48)
    d.ellipse([2, 42, 29, 47], fill=(0, 0, 0, 60))
    for i in range(n):
        y = 42 - i * 5
        d.rectangle([3, y, 28, y + 4], fill=hexc('e4cfa0'), outline=hexc('7a5a30'))
        d.line([(4, y + 1), (27, y + 1)], fill=hexc('f4e8c8'))
        d.rectangle([12, y + 2, 19, y + 3], fill=hexc('c84a3c'))
    top = 42 - n * 5
    d.rectangle([3, top - 13, 28, top], fill=hexc('e4cfa0'), outline=hexc('7a5a30'))
    d.rectangle([3, top - 17, 28, top - 13], fill=hexc('d4b880'), outline=hexc('7a5a30'))
    d.ellipse([5, top - 12, 26, top - 1], fill=hexc('f0c860'), outline=hexc('a87830'))
    d.polygon([(15, top - 7), (26, top - 12), (26, top - 3)], fill=hexc('e4cfa0'))
    for (x, y) in ((9, 4), (14, 6), (18, 2), (11, 9), (20, 8)):
        d.ellipse([x, top - 12 + y // 2 + 1, x + 3, top - 9 + y // 2 + 1], fill=hexc('c83c30'))
    return im, []

def tube():
    # 3 by 3 tiles: a clear pneumatic tube from the ceiling into a station with a capsule, the plate "escalations"
    im, d = canvas(48, 48)
    d.rectangle([20, 0, 27, 30], fill=hexc('bcdcec'), outline=hexc('5a7a8c'))
    d.rectangle([21, 1, 22, 28], fill=hexc('e4f4fa'))
    d.rectangle([21, 14, 26, 24], fill=hexc('d03828'), outline=hexc('7a1c14'))
    d.rectangle([6, 30, 41, 41], fill=hexc('4a5260'), outline=INK)
    d.rectangle([9, 32, 14, 36], fill=hexc('14181e'))
    d.point((11, 34), fill=hexc('5ae070'))
    d.rectangle([32, 32, 38, 36], fill=hexc('2a303a'))
    d.rectangle([34, 33, 36, 35], fill=hexc('f5b841'))
    _plate(d, 2, 41, 44, 7)
    return im, [(2, 41, 44, 7, 'escalations', SIGN_INK)]


def exit_sign():
    # 2 by 1 tiles: a green exit sign whose arrow points at a wall
    im, d = canvas(32, 16)
    d.rectangle([0, 1, 20, 13], fill=hexc('1a7a3c'), outline=INK)
    d.rectangle([2, 3, 18, 11], fill=hexc('2ac05a'))
    d.ellipse([3, 4, 6, 7], fill=WHITE)
    d.line([(4, 8), (4, 10)], fill=WHITE)
    d.line([(9, 7), (16, 7)], fill=WHITE)
    d.polygon([(17, 4), (17, 10), (20, 7)], fill=WHITE)
    d.rectangle([22, 0, 31, 15], fill=hexc('4a5260'), outline=INK)
    d.line([(22, 8), (31, 8)], fill=hexc('2a303a'))
    return im, []


def cable_drum():
    # 2 by 2 tiles: a big cable drum seen from above, standing on its flange: wood rim, yellow cable wound in rings,
    # a dark hub, the loose end of the cable running off to the right
    im, d = canvas(32, 32)
    d.ellipse([2, 24, 29, 31], fill=(0, 0, 0, 60))
    d.ellipse([2, 2, 27, 27], fill=hexc('a8804c'), outline=hexc('3a2810'))
    d.ellipse([5, 5, 24, 24], fill=hexc('f0c020'), outline=hexc('a88a10'))
    for r in (8, 6, 4):
        d.ellipse([15 - r, 15 - r, 15 + r, 15 + r], outline=hexc('c89a10'))
    d.ellipse([12, 12, 18, 18], fill=hexc('2a1a0a'), outline=hexc('3a2810'))
    d.line([(24, 18), (31, 22)], fill=hexc('f0c020'), width=2)
    return im, []

def lockers():
    # 5 by 2 tiles: a row of grey lockers, one ajar
    im, d = canvas(80, 32)
    for i in range(5):
        x = 2 + i * 15
        d.rectangle([x, 1, x + 13, 30], fill=hexc('6a7688'), outline=INK)
        d.rectangle([x + 2, 4, x + 11, 8], fill=hexc('2a303a'))
        d.line([(x + 3, 5), (x + 10, 5)], fill=hexc('8a94a4'))
        d.rectangle([x + 10, 16, x + 11, 20], fill=hexc('c4ccd8'))
    d.rectangle([47, 2, 58, 29], fill=hexc('8a94a8'), outline=INK)
    d.line([(50, 28), (58, 28)], fill=hexc('2a303a'))
    return im, []


def barriers():
    # 4 by 1 tiles: two hazard barriers
    im, d = canvas(64, 16)
    for x0 in (2, 34):
        d.rectangle([x0, 3, x0 + 27, 9], fill=W.HAZ_K, outline=INK)
        for x in range(x0, x0 + 24, 8):
            d.polygon([(x, 9), (x + 4, 9), (x + 8, 3), (x + 4, 3)], fill=W.HAZ_Y)
        d.rectangle([x0 + 2, 10, x0 + 4, 14], fill=hexc('4a5260'), outline=INK)
        d.rectangle([x0 + 23, 10, x0 + 25, 14], fill=hexc('4a5260'), outline=INK)
    return im, []


def column():
    # 1 by 3 tiles: a steel column with hazard stripes on its foot
    im, d = canvas(16, 48)
    d.rectangle([3, 0, 12, 47], fill=hexc('7a8698'), outline=INK)
    d.rectangle([3, 0, 5, 47], fill=hexc('a4b0c4'))
    d.rectangle([10, 0, 12, 47], fill=hexc('4a5260'))
    for y in range(32, 46, 8):
        d.polygon([(3, y + 8), (12, y), (12, y + 4), (3, y + 12)], fill=W.HAZ_Y)
    return im, []


def night_of(im, texts=None):
    return W.tint(im), list(texts or [])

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
    # 2 by 3 tiles: a dish on a mast on a base, turned left or right in two frames, a sweep line
    im, d = canvas(32, 48)
    d.rectangle([4, 38, 27, 47], fill=hexc('4a5260'), outline=INK)
    for x in range(4, 28, 8):
        d.polygon([(x, 47), (x + 4, 47), (x + 8, 43), (x + 4, 43)], fill=W.HAZ_Y)
    d.rectangle([14, 20, 17, 38], fill=hexc('8a94a4'), outline=INK)
    ox = -5 if frame == 0 else 5
    d.ellipse([6 + ox // 2, 4, 25 + ox // 2, 22], fill=hexc('c4ccd8'), outline=INK)
    d.ellipse([10 + ox // 2, 8, 22 + ox // 2, 19], fill=hexc('8a94a4'))
    d.line([(16 + ox // 2, 12), (16 + ox, 2)], fill=hexc('5a6676'))
    d.point((16 + ox, 1), fill=hexc('ff6b6b'))
    d.arc([0, 0, 31, 24], 220 if frame == 0 else 300, 240 if frame == 0 else 320, fill=hexc('5ae070'))
    return im, []


def siren(on):
    # 2 by 2 tiles: a rotating red lamp on a post; on (the burn is high) it throws a cone of light, off it is dark red
    im, d = canvas(32, 32)
    d.rectangle([13, 14, 18, 30], fill=hexc('4a5260'), outline=INK)
    d.rectangle([8, 28, 23, 31], fill=hexc('2a303a'), outline=INK)
    d.rectangle([9, 8, 22, 15], fill=hexc('ff4a3a') if on else hexc('7a1c1c'), outline=INK)
    d.rectangle([11, 9, 14, 11], fill=hexc('ffc0b0') if on else hexc('a02c2c'))
    d.rectangle([10, 5, 21, 7], fill=hexc('2a303a'), outline=INK)
    if on:
        for i in range(4):
            layer = Image.new('RGBA', (32, 32), (0, 0, 0, 0))
            ImageDraw.Draw(layer).polygon([(22, 11), (31, 2 + i * 2), (31, 20 - i * 2)], fill=(255, 90, 70, 40))
            ImageDraw.Draw(layer).polygon([(9, 11), (0, 2 + i * 2), (0, 20 - i * 2)], fill=(255, 90, 70, 40))
            im.alpha_composite(layer)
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
    # 3 by 2 tiles: a shredder and a bin that is full of paper, the label "postmortems"
    im, d = canvas(48, 32)
    d.rectangle([2, 2, 25, 17], fill=hexc('5a6676'), outline=INK)
    d.rectangle([5, 5, 22, 8], fill=hexc('14181e'))
    d.rectangle([6, 10, 12, 12], fill=hexc('5ae070'))
    d.rectangle([4, 17, 23, 31], fill=hexc('3a424e'), outline=INK)
    d.rectangle([28, 8, 45, 31], fill=hexc('4a5260'), outline=INK)
    for (x, y) in ((29, 6), (33, 4), (38, 5), (42, 6), (31, 9), (36, 8), (40, 9)):
        d.rectangle([x, y, x + 4, y + 3], fill=hexc('e8e4d0'), outline=hexc('9a9a90'))
    _plate(d, 29, 20, 16, 8)
    return im, [(29, 20, 16, 8, 'postmortems', SIGN_INK)]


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
    _plate(d, 8, 18, 16, 7)
    return im, [(8, 18, 16, 7, 'do not', SIGN_INK)]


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
    # 4 by 3 tiles: a heavy grey door with a wheel and hazard edges, the plate "prod"
    im, d = canvas(64, 48)
    d.rectangle([0, 0, 63, 47], fill=hexc('4a5260'), outline=INK)
    d.rectangle([4, 4, 59, 47], fill=hexc('6a7688'), outline=INK)
    for x in range(4, 56, 8):
        d.polygon([(x, 47), (x + 4, 47), (x + 8, 40), (x + 4, 40)], fill=W.HAZ_Y)
    for y in (10, 24):
        for x in (8, 54):
            d.point((x, y), fill=hexc('2a303a'))
    d.ellipse([22, 14, 41, 33], outline=hexc('2a303a'), width=2)
    d.line([(22, 24), (41, 24)], fill=hexc('2a303a'))
    d.line([(32, 14), (32, 33)], fill=hexc('2a303a'))
    d.rectangle([29, 21, 34, 27], fill=hexc('c4ccd8'), outline=INK)
    _plate(d, 20, 4, 24, 7)
    return im, [(20, 4, 24, 7, 'prod', SIGN_INK)]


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
    # 2 by 3 tiles: a stack of n pizza boxes (a box per working agent, five at most), the top one open on a slice
    im, d = canvas(32, 48)
    d.ellipse([3, 42, 28, 47], fill=(0, 0, 0, 60))
    for i in range(n):
        y = 40 - i * 6
        d.rectangle([4, y, 27, y + 5], fill=hexc('d4a860'), outline=hexc('7a5a30'))
        d.line([(5, y + 1), (26, y + 1)], fill=hexc('e8c488'))
        d.rectangle([12, y + 2, 19, y + 4], fill=hexc('c84a3c'))
    d.rectangle([8, 40 - n * 6 + 1, 10, 40 - n * 6 + 2], fill=hexc('f5b841'))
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
    # 2 by 2 tiles: a big cable drum on its side with yellow cable wound on
    im, d = canvas(32, 32)
    d.ellipse([2, 24, 29, 31], fill=(0, 0, 0, 60))
    d.rectangle([3, 4, 28, 26], fill=hexc('8a6a40'), outline=hexc('3a2810'))
    d.rectangle([5, 7, 26, 23], fill=hexc('f0c020'), outline=hexc('a88a10'))
    for y in range(9, 23, 3):
        d.line([(5, y), (26, y)], fill=hexc('c89a10'))
    d.rectangle([3, 4, 5, 26], fill=hexc('a8804c'))
    d.rectangle([26, 4, 28, 26], fill=hexc('7a5a34'))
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

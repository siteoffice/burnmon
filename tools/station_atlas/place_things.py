# Wall things and yard landmarks of the site place for run SE (turn SE.2), drawn at 1x on the 16 px
# tile grid for ZND, CC0. Each landmark function returns an image and a list of text cells
# (x, y, w, h, text, colour) in 1x pixels, which the composer sets as real text after scaling.
# Needs Pillow. LF, pure ASCII.
from PIL import ImageDraw
from place_art import (canvas, hexc, INK, WHITE, WOOD, WOOD_L, WOOD_D, GREEN, GREEN_D, GREY, GREY_D, GREY_L,
                       RED, YEL, ORANGE, BLUE, HATS, HATS_D, PAPER)

CONE = hexc('ff7a18')
STEEL, STEEL_D = hexc('7a8494'), hexc('4a5262')


def win(night=False):
    im, d = canvas(28, 20)
    d.rectangle([0, 0, 27, 19], fill=hexc('5c4a38'))
    d.rectangle([1, 1, 26, 18], fill=hexc('ece6d4'))
    sky = hexc('26304e') if night else hexc('88b8e0')
    d.rectangle([3, 3, 24, 16], fill=sky)
    d.rectangle([3, 12, 24, 16], fill=hexc('1c2a20') if night else hexc('6a7a48'))
    d.line([(8, 12), (8, 5)], fill=YEL)
    d.line([(5, 5), (15, 5)], fill=YEL)
    d.rectangle([18, 10, 23, 12], fill=hexc('d04a3c'))
    d.line([(13, 3), (13, 16)], fill=hexc('ece6d4'))
    d.line([(14, 3), (14, 16)], fill=hexc('ece6d4'))
    d.line([(3, 9), (24, 9)], fill=hexc('ece6d4'))
    if night:
        d.rectangle([4, 4, 12, 8], fill=hexc('f0d878'))
    return im


def board():
    im, d = canvas(28, 18)
    d.rectangle([0, 0, 27, 17], fill=hexc('8a8e98'))
    d.rectangle([1, 1, 26, 15], fill=PAPER)
    d.rectangle([1, 1, 26, 3], fill=hexc('d04a3c'))
    for k, w in enumerate((18, 12, 15)):
        d.line([(3, 6 + k * 3), (3 + w, 6 + k * 3)], fill=hexc('5a606e'))
    d.rectangle([20, 8, 25, 12], fill=hexc('f0d020'))
    d.rectangle([2, 16, 25, 17], fill=GREY_D)
    return im


def drawings():
    im, d = canvas(14, 18)
    d.rectangle([0, 0, 13, 17], fill=hexc('3a6ab0'), outline=hexc('1c3a70'))
    d.rectangle([2, 2, 11, 15], outline=hexc('a8c8f0'))
    d.line([(3, 12), (10, 4)], fill=hexc('a8c8f0'))
    d.line([(3, 8), (7, 8)], fill=hexc('a8c8f0'))
    d.point((1, 0), fill=RED)
    return im


def clock():
    im, d = canvas(12, 12)
    d.ellipse([0, 0, 11, 11], fill=PAPER, outline=INK)
    d.line([(6, 6), (6, 2)], fill=INK)
    d.line([(6, 6), (9, 7)], fill=INK)
    d.point((6, 6), fill=RED)
    return im


def aid():
    im, d = canvas(12, 12)
    d.rectangle([0, 0, 11, 11], fill=WHITE, outline=GREY_D)
    d.rectangle([5, 2, 6, 9], fill=hexc('2c9a4c'))
    d.rectangle([2, 5, 9, 6], fill=hexc('2c9a4c'))
    return im


def hooks():
    im, d = canvas(30, 24)
    d.rectangle([0, 0, 29, 2], fill=WOOD, outline=WOOD_D)
    for k, (x, c) in enumerate(((3, hexc('f08a1c')), (12, hexc('3c78c8')))):
        d.rectangle([x, 3, x + 8, 15], fill=c, outline=INK)
        d.line([(x + 1, 9), (x + 7, 9)], fill=hexc('f4f4c0'))
        d.point((x + 4, 1), fill=GREY_L)
    d.rectangle([23, 3, 24, 4], fill=GREY_L)
    d.rectangle([22, 5, 28, 8], fill=HATS[1])
    d.rectangle([21, 9, 29, 10], fill=HATS_D[1])
    return im


def shelf():
    im, d = canvas(30, 20)
    d.rectangle([0, 8, 29, 9], fill=WOOD, outline=WOOD_D)
    d.rectangle([0, 18, 29, 19], fill=WOOD, outline=WOOD_D)
    for k, c in enumerate((hexc('3c78c8'), hexc('d04a3c'), hexc('f0be28'), hexc('4c9a4c'), hexc('3c78c8'), hexc('d04a3c'))):
        d.rectangle([2 + k * 4, 0, 4 + k * 4, 7], fill=c, outline=INK)
    d.rectangle([4, 11, 14, 17], fill=hexc('b88c58'), outline=WOOD_D)
    d.rectangle([18, 12, 26, 17], fill=hexc('c8b894'), outline=WOOD_D)
    return im


def coffee():
    # a side table with a coffee machine, 22 by 24
    im, d = canvas(22, 24)
    d.rectangle([5, 0, 16, 11], fill=hexc('2a303a'), outline=INK)
    d.rectangle([7, 2, 14, 5], fill=hexc('d04a3c'))
    d.rectangle([9, 7, 12, 11], fill=hexc('c4c8d0'))
    d.rectangle([0, 12, 21, 15], fill=WOOD_L, outline=WOOD_D)
    d.rectangle([1, 16, 3, 23], fill=WOOD_D)
    d.rectangle([18, 16, 20, 23], fill=WOOD_D)
    d.rectangle([10, 8, 11, 10], fill=hexc('6a4028'))
    return im


def pole(on):
    im, d = canvas(16, 32)
    d.rectangle([7, 6, 8, 29], fill=GREY_D)
    d.rectangle([5, 29, 10, 31], fill=GREY)
    d.rectangle([3, 0, 12, 5], fill=hexc('3a424e'), outline=INK)
    d.rectangle([4, 4, 11, 5], fill=hexc('fff0a0') if on else hexc('9aa0a8'))
    return im


def crane(frame=0):
    # 192 by 32: mast with cross bracing at the left, jib to the right, counterweight, trolley and a hook
    im, d = canvas(192, 32)
    d.rectangle([0, 10, 8, 22], fill=GREY_D, outline=INK)
    d.rectangle([8, 4, 30, 26], fill=YEL, outline=hexc('a07808'))
    d.line([(8, 4), (30, 26)], fill=hexc('a07808'))
    d.line([(30, 4), (8, 26)], fill=hexc('a07808'))
    d.rectangle([16, 10, 22, 20], fill=hexc('2a303a'))
    d.rectangle([30, 12, 190, 20], fill=YEL, outline=hexc('a07808'))
    for x in range(34, 190, 8):
        d.line([(x, 20), (x + 4, 12)], fill=hexc('a07808'))
        d.line([(x + 4, 12), (x + 8, 20)], fill=hexc('a07808'))
    hx = 128 + frame * 3
    d.rectangle([hx - 3, 9, hx + 3, 22], fill=GREY_D, outline=INK)
    d.line([(hx, 22), (hx, 28)], fill=INK)
    d.rectangle([hx - 2, 28, hx + 2, 31], fill=RED, outline=INK)
    return im, []


def generator(smoke=False):
    im, d = canvas(32, 40)
    d.rectangle([2, 12, 29, 37], fill=hexc('d04a3c'), outline=hexc('7a1e1a'))
    d.rectangle([5, 16, 18, 26], fill=hexc('2a303a'))
    for k in range(4):
        d.line([(7, 18 + k * 2), (16, 18 + k * 2)], fill=hexc('5a606e'))
    d.ellipse([21, 17, 27, 23], fill=PAPER, outline=INK)
    d.rectangle([21, 27, 27, 31], fill=YEL, outline=INK)
    d.rectangle([24, 6, 27, 12], fill=GREY_D, outline=INK)
    d.rectangle([2, 35, 6, 39], fill=INK)
    d.rectangle([25, 35, 29, 39], fill=INK)
    if smoke:
        for (x, y, r) in ((25, 4, 3), (28, 0, 3), (23, 0, 2)):
            d.ellipse([x - r, y - r + 1, x + r, y + r + 1], fill=hexc('c4c8d0'))
    return im, []


def container():
    im, d = canvas(80, 32)
    d.rectangle([0, 0, 79, 31], fill=hexc('3c6aa8'), outline=hexc('1c3a6a'))
    for x in range(3, 77, 4):
        d.line([(x, 2), (x, 29)], fill=hexc('2c5088'))
    d.rectangle([0, 0, 79, 3], fill=hexc('5c8ac8'))
    d.rectangle([70, 3, 78, 29], outline=hexc('1c3a6a'))
    d.line([(73, 6), (73, 26)], fill=GREY_L)
    d.line([(76, 6), (76, 26)], fill=GREY_L)
    d.rectangle([20, 12, 52, 20], fill=hexc('e8e4d4'))
    return im, [(21, 12, 31, 8, 'ARCHIVE', hexc('3c4a6a'))]


def mixer(frame=0):
    im, d = canvas(48, 48)
    d.rectangle([4, 34, 44, 44], fill=hexc('5a606e'), outline=INK)
    d.rectangle([3, 40, 9, 47], fill=INK)
    d.rectangle([38, 40, 44, 47], fill=INK)
    d.ellipse([8, 6, 40, 38], fill=ORANGE, outline=hexc('a0500c'))
    for k in range(4):
        a = (k * 2 + frame) % 8
        d.arc([8, 6, 40, 38], a * 45, a * 45 + 30, fill=hexc('a0500c'), width=2)
    d.ellipse([16, 14, 32, 30], fill=hexc('3a3228'), outline=hexc('a0500c'))
    d.ellipse([20, 18, 28, 26], fill=hexc('8a8478'))
    d.rectangle([34, 3, 43, 10], fill=hexc('5a606e'), outline=INK)
    return im, []


def toilet():
    # 48 by 32: a cabin and a sign post with the word occupied
    im, d = canvas(48, 32)
    d.rectangle([1, 2, 15, 29], fill=hexc('3c78c8'), outline=hexc('1c3a70'))
    d.rectangle([1, 2, 15, 7], fill=hexc('8ab4e8'))
    d.rectangle([4, 11, 12, 27], fill=hexc('2c5ea8'), outline=hexc('1c3a70'))
    d.rectangle([10, 18, 11, 19], fill=YEL)
    d.rectangle([6, 9, 10, 9], fill=hexc('ff6b6b'))
    d.rectangle([20, 12, 21, 30], fill=WOOD_D)
    d.rectangle([20, 2, 46, 13], fill=hexc('d04a3c'), outline=hexc('7a1e1a'))
    return im, [(21, 3, 24, 9, 'occupied', WHITE)]


def skip():
    im, d = canvas(48, 32)
    d.polygon([(1, 6), (46, 6), (42, 28), (5, 28)], fill=hexc('c0942c'), outline=hexc('6a4a10'))
    d.rectangle([3, 2, 20, 6], fill=hexc('a6784a'), outline=WOOD_D)
    d.rectangle([24, 1, 40, 5], fill=hexc('b4b0a8'), outline=GREY_D)
    d.rectangle([14, 0, 17, 3], fill=hexc('d04a3c'))
    d.line([(1, 9), (45, 9)], fill=hexc('6a4a10'))
    return im, [(8, 12, 32, 12, 'legacy', hexc('2a2410'))]


def hole():
    im, d = canvas(48, 48)
    d.ellipse([2, 6, 45, 44], fill=hexc('8a6a44'))
    d.ellipse([6, 10, 41, 40], fill=hexc('2a1e14'))
    d.ellipse([10, 16, 37, 38], fill=hexc('180f08'))
    d.line([(14, 12), (33, 12)], fill=hexc('6a4a2c'))
    for (x, y) in ((3, 12), (4, 34), (40, 24)):
        d.polygon([(x, y + 8), (x + 8, y + 8), (x + 4, y)], fill=CONE, outline=hexc('a0500c'))
        d.line([(x + 2, y + 4), (x + 6, y + 4)], fill=WHITE)
    d.rectangle([22, 0, 23, 7], fill=WOOD_D)
    d.rectangle([8, 0, 42, 5], fill=PAPER, outline=INK)
    return im, [(10, 0, 31, 5, 'technical debt', hexc('7a1e1a'))]


def picnic():
    im, d = canvas(48, 32)
    d.rectangle([2, 4, 45, 9], fill=WOOD_D)
    d.rectangle([4, 10, 43, 22], fill=WOOD_L, outline=WOOD_D)
    d.line([(4, 15), (43, 15)], fill=WOOD)
    d.line([(4, 19), (43, 19)], fill=WOOD)
    d.rectangle([2, 24, 45, 29], fill=WOOD_D)
    d.rectangle([30, 8, 33, 17], fill=hexc('d04a3c'), outline=INK)
    d.rectangle([30, 6, 33, 8], fill=INK)
    d.rectangle([14, 11, 17, 14], fill=WHITE, outline=GREY_D)
    d.rectangle([20, 12, 23, 15], fill=WHITE, outline=GREY_D)
    return im, []


def excavator():
    im, d = canvas(64, 48)
    d.rectangle([6, 8, 58, 18], fill=hexc('3a3a3a'), outline=INK)
    d.rectangle([6, 30, 58, 40], fill=hexc('3a3a3a'), outline=INK)
    for x in range(8, 58, 5):
        d.line([(x, 9), (x, 17)], fill=hexc('5a5a5a'))
        d.line([(x, 31), (x, 39)], fill=hexc('5a5a5a'))
    d.rectangle([14, 14, 52, 34], fill=YEL, outline=hexc('a07808'))
    d.rectangle([36, 18, 50, 30], fill=hexc('8ab4e8'), outline=INK)
    d.rectangle([40, 20, 47, 24], fill=hexc('c8e0f8'))
    d.rectangle([2, 20, 18, 26], fill=YEL, outline=hexc('a07808'))
    d.polygon([(0, 18), (6, 18), (6, 32), (0, 32)], fill=hexc('5a606e'), outline=INK)
    return im, []


def pallets():
    im, d = canvas(32, 32)
    for k, (x, y) in enumerate(((1, 14), (4, 6), (9, 17))):
        d.rectangle([x, y, x + 20, y + 11], fill=hexc('d8b078'), outline=WOOD_D)
        for xx in (x + 5, x + 10, x + 15):
            d.line([(xx, y), (xx, y + 11)], fill=WOOD)
        d.line([(x, y + 6), (x + 20, y + 6)], fill=WOOD_D)
    d.line([(4, 9), (24, 9)], fill=BLUE)
    return im, []


def puddle():
    im, d = canvas(32, 16)
    d.ellipse([1, 3, 30, 14], fill=hexc('6a8aa8'))
    d.ellipse([4, 5, 26, 11], fill=hexc('88a8c8'))
    d.line([(8, 7), (14, 7)], fill=hexc('c4d8ec'))
    return im, []


def pigeon():
    im, d = canvas(10, 10)
    d.ellipse([1, 3, 8, 8], fill=hexc('8a909a'), outline=INK)
    d.ellipse([6, 1, 9, 4], fill=hexc('6a707a'), outline=INK)
    d.point((8, 2), fill=hexc('f0d020'))
    d.point((9, 3), fill=ORANGE)
    d.line([(1, 5), (3, 5)], fill=INK)
    return im, []


def crate():
    im, d = canvas(32, 16)
    d.rectangle([0, 0, 31, 15], fill=hexc('b88c58'), outline=WOOD_D)
    d.line([(0, 0), (31, 15)], fill=WOOD_D)
    d.line([(31, 0), (0, 15)], fill=WOOD_D)
    d.rectangle([3, 3, 28, 12], fill=hexc('f4efe0'), outline=hexc('b02818'))
    return im, [(4, 4, 24, 8, 'do not deploy', hexc('b02818'))]


def gate_board():
    # 64 by 32 board on two posts, standing by the gate
    im, d = canvas(64, 32)
    d.rectangle([4, 20, 6, 31], fill=WOOD_D)
    d.rectangle([57, 20, 59, 31], fill=WOOD_D)
    d.rectangle([0, 0, 63, 23], fill=hexc('2a303a'), outline=INK)
    d.rectangle([2, 2, 61, 21], fill=hexc('f4efe0'))
    d.rectangle([2, 2, 61, 5], fill=hexc('f0be28'))
    return im, [(4, 6, 56, 8, 'days since the last', hexc('2a303a')), (4, 14, 56, 8, 'force push: 0', hexc('b02818'))]


def nofar(frame=0):
    body, trim, eye = hexc('f0be28'), hexc('c4c8d0'), WHITE
    im, d = canvas(18, 24)
    d.line([(9, 2), (9, 4)], fill=INK)
    d.line([(8 + frame, 0), (10 + frame, 0)], fill=eye)
    d.rectangle([3, 5, 14, 12], fill=body, outline=INK)
    d.rectangle([5, 7, 6, 8], fill=eye)
    d.rectangle([11, 7, 12, 8], fill=eye)
    d.line([(7, 10), (10, 10)], fill=INK)
    d.rectangle([2, 13, 15, 19], fill=trim, outline=INK)
    d.rectangle([6, 15, 11, 17], fill=body, outline=INK)
    ay = 14 + frame
    d.rectangle([0, ay, 1, ay + 4], fill=trim, outline=INK)
    d.rectangle([16, ay, 17, ay + 4], fill=trim, outline=INK)
    for x0 in (2, 11):
        d.rectangle([x0, 20, x0 + 4, 23], fill=hexc('464c58'), outline=INK)
    return im


def prop(kind):
    # 16 by 16 small yard things that fill the free tiles
    im, d = canvas(16, 16)
    if kind == 'barrel':
        d.rectangle([4, 2, 11, 14], fill=hexc('3c78c8'), outline=hexc('1c3a70'))
        d.line([(4, 6), (11, 6)], fill=hexc('1c3a70'))
        d.line([(4, 10), (11, 10)], fill=hexc('1c3a70'))
    elif kind == 'cones':
        for x in (1, 8):
            d.polygon([(x, 14), (x + 6, 14), (x + 3, 4)], fill=CONE, outline=hexc('a0500c'))
            d.line([(x + 2, 9), (x + 4, 9)], fill=WHITE)
    elif kind == 'sandbags':
        for (x, y) in ((1, 9), (8, 9), (4, 4)):
            d.ellipse([x, y, x + 7, y + 5], fill=hexc('c8b078'), outline=hexc('7a6a40'))
    elif kind == 'planks':
        for k in range(4):
            d.rectangle([1, 3 + k * 3, 14, 5 + k * 3], fill=hexc('d8b078'), outline=WOOD_D)
    elif kind == 'wheelbarrow':
        d.polygon([(2, 5), (11, 5), (9, 11), (4, 11)], fill=hexc('d04a3c'), outline=hexc('7a1e1a'))
        d.line([(11, 6), (15, 4)], fill=WOOD_D)
        d.ellipse([1, 10, 5, 14], fill=INK)
    elif kind == 'bricks':
        for (x, y) in ((2, 8), (8, 8), (5, 4), (2, 12), (8, 12)):
            d.rectangle([x, y, x + 5, y + 2], fill=hexc('b8603c'), outline=hexc('7a3a20'))
    return im

# Wall things and yard landmarks of the site place for run SE (turn SE.2), drawn at 1x on the 16 px
# tile grid for ZND, CC0. Each landmark function returns an image and a list of text cells
# (x, y, w, h, text, colour) in 1x pixels, which the composer sets as real text after scaling.
# Needs Pillow. LF, pure ASCII.
from PIL import ImageDraw
from place_art import (canvas, hexc, INK, WHITE, WOOD, WOOD_L, WOOD_D, GREEN, GREEN_D, GREY, GREY_D, GREY_L,
                       RED, YEL, ORANGE, BLUE, HATS, HATS_D, PAPER)

CONE = hexc('ff7a18')
VEST_O, VEST_L = hexc('ff7a18'), hexc('b4e020')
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


def hat_front(d, x, y, k):
    # a hard hat hung by its brim, 10 by 7
    c, cd = HATS[k % 4], HATS_D[k % 4]
    d.rectangle([x + 3, y, x + 6, y + 1], fill=c, outline=INK)
    d.rectangle([x + 1, y + 1, x + 8, y + 4], fill=c, outline=INK)
    d.rectangle([x, y + 5, x + 9, y + 6], fill=cd, outline=INK)
    d.line([(x + 3, y + 2), (x + 4, y + 2)], fill=WHITE)
    d.line([(x + 5, y + 1), (x + 5, y + 4)], fill=cd)


def vest_front(d, x, y, c):
    # a hi-vis vest on a peg, 11 by 14: shoulder straps, a V neck, two light reflective bands
    d.rectangle([x, y + 2, x + 10, y + 13], fill=c, outline=INK)
    d.rectangle([x + 1, y, x + 3, y + 3], fill=c, outline=INK)
    d.rectangle([x + 7, y, x + 9, y + 3], fill=c, outline=INK)
    d.polygon([(x + 4, y + 2), (x + 6, y + 2), (x + 5, y + 6)], fill=hexc('c8b894'), outline=INK)
    d.line([(x + 1, y + 9), (x + 9, y + 9)], fill=hexc('f4f4c0'))
    d.line([(x + 1, y + 11), (x + 9, y + 11)], fill=hexc('f4f4c0'))


def hooks():
    # the coat rack on the back wall (F2): a wooden board with pegs, three hard hats above and two
    # hi-vis vests below, at worker scale, 34 by 26
    im, d = canvas(34, 26)
    d.rectangle([0, 0, 33, 25], fill=WOOD_L, outline=WOOD_D)
    d.line([(1, 10), (32, 10)], fill=WOOD_D)
    for x in (6, 17, 28):
        d.rectangle([x, 1, x + 1, 3], fill=GREY_D)
    for k, x in enumerate((1, 12, 23)):
        hat_front(d, x, 3, k)
    for x, c in ((4, VEST_O), (19, VEST_L)):
        d.rectangle([x + 4, 10, x + 5, 12], fill=GREY_D)
        vest_front(d, x, 11, c)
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
    # a coffee machine with a glass pot on its warming plate and a white mug beside it, on a side table
    d.rectangle([0, 15, 21, 17], fill=WOOD_L, outline=WOOD_D)
    d.rectangle([2, 18, 3, 23], fill=WOOD_D)
    d.rectangle([18, 18, 19, 23], fill=WOOD_D)
    d.rectangle([2, 1, 12, 14], fill=hexc('2a303a'), outline=INK)
    d.rectangle([3, 2, 11, 4], fill=hexc('5a606e'))
    d.rectangle([4, 3, 5, 3], fill=hexc('d04a3c'))
    d.rectangle([6, 6, 9, 8], fill=hexc('c4c8d0'), outline=GREY_D)
    d.rectangle([3, 13, 11, 14], fill=hexc('14181e'))
    d.polygon([(4, 9), (10, 9), (11, 13), (3, 13)], fill=hexc('c8e4f0'), outline=hexc('7a9ab0'))
    d.polygon([(4, 11), (10, 11), (11, 13), (3, 13)], fill=hexc('5a3218'))
    d.line([(12, 10), (14, 10), (14, 13), (12, 13)], fill=INK)
    d.rectangle([15, 10, 19, 14], fill=WHITE, outline=GREY_D)
    d.rectangle([16, 11, 18, 11], fill=hexc('6a4028'))
    d.rectangle([20, 11, 21, 13], outline=GREY_D)
    for (x, y) in ((16, 8), (18, 6), (17, 4)):
        d.point((x, y), fill=GREY_L)
    return im


def pole(on):
    im, d = canvas(16, 32)
    d.rectangle([7, 6, 8, 29], fill=GREY_D)
    d.rectangle([5, 29, 10, 31], fill=GREY)
    d.rectangle([3, 0, 12, 5], fill=hexc('3a424e'), outline=INK)
    d.rectangle([4, 4, 11, 5], fill=hexc('fff0a0') if on else hexc('9aa0a8'))
    return im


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
        # a round grey cloud, light with a darker rim, rising from the exhaust pipe
        for (x, y, r) in ((25, 8, 3), (22, 4, 4), (27, 3, 4), (24, 0, 3)):
            d.ellipse([x - r, y - r, x + r, y + r], fill=hexc('d8dce2'), outline=hexc('9aa0aa'))
        for (x, y, r) in ((22, 4, 2), (27, 3, 2)):
            d.ellipse([x - r + 1, y - r + 1, x + r - 1, y + r - 1], fill=hexc('eceef2'))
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
    # a board on a post like the force push board: two short lines, each wide enough to read at scale 3
    d.rectangle([22, 10, 23, 20], fill=WOOD_D)
    d.rectangle([4, 0, 43, 15], fill=hexc('2a303a'), outline=INK)
    d.rectangle([6, 2, 41, 13], fill=PAPER)
    return im, [(8, 2, 32, 6, 'technical', hexc('2a303a')), (8, 8, 32, 6, 'debt', hexc('b02818'))]


def pallets():
    # two pallets stacked: the upper one shows its top slats with gaps and its front edge, the lower one its
    # front edge; each front is a deck board, three blocks with gaps between, a bottom board
    im, d = canvas(32, 32)
    d.ellipse([2, 28, 30, 31], fill=(0, 0, 0, 52))
    slat, gap, block = hexc('d8b078'), hexc('4a3018'), hexc('8c6a3c')

    def front(y):
        d.rectangle([3, y, 28, y + 2], fill=slat, outline=WOOD_D)
        d.rectangle([3, y + 3, 28, y + 6], fill=gap)
        for x in (3, 13, 24):
            d.rectangle([x, y + 3, x + 4, y + 6], fill=block, outline=WOOD_D)
        d.rectangle([3, y + 7, 28, y + 8], fill=slat, outline=WOOD_D)

    d.rectangle([3, 1, 28, 8], fill=gap)
    for y in (1, 4, 7):
        d.rectangle([4, y, 27, y + 1], fill=slat)
        d.line([(4, y), (27, y)], fill=hexc('ecc890'))
    front(9)
    front(18)
    return im, []


def puddle():
    im, d = canvas(32, 16)
    d.ellipse([1, 3, 30, 14], fill=hexc('6a8aa8'))
    d.ellipse([4, 5, 26, 11], fill=hexc('88a8c8'))
    d.line([(8, 7), (14, 7)], fill=hexc('c4d8ec'))
    return im, []


def crate():
    im, d = canvas(32, 16)
    # a wooden crate: a lighter lid seen from above, a front of boards between two corner posts and a
    # diagonal brace, and a patch of white stencil paint that carries the text
    d.rectangle([0, 0, 31, 3], fill=hexc('d8b078'), outline=WOOD_D)
    d.line([(2, 1), (29, 1)], fill=hexc('ecc890'))
    d.rectangle([0, 4, 31, 15], fill=hexc('b88c58'), outline=WOOD_D)
    for y in (7, 11):
        d.line([(3, y), (28, y)], fill=WOOD_D)
    d.line([(3, 14), (28, 5)], fill=WOOD_D)
    for x0 in (0, 29):
        d.rectangle([x0, 4, x0 + 2, 15], fill=hexc('8c6a3c'), outline=WOOD_D)
    d.rectangle([8, 7, 23, 12], fill=hexc('ece4cc'))
    return im, [(8, 6, 16, 8, 'do not deploy', hexc('b02818'))]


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
        # a steel drum: a round lid with a rim, a body with two raised rings, a highlight and a shadow
        d.ellipse([2, 12, 14, 15], fill=(0, 0, 0, 64))
        d.rectangle([3, 3, 12, 13], fill=hexc('3c78c8'), outline=hexc('1c3a70'))
        d.rectangle([3, 6, 12, 7], fill=hexc('2c5ea8'), outline=hexc('1c3a70'))
        d.rectangle([3, 10, 12, 11], fill=hexc('2c5ea8'), outline=hexc('1c3a70'))
        d.line([(5, 4), (5, 13)], fill=hexc('8ab4e8'))
        d.ellipse([2, 0, 13, 6], fill=hexc('9ac4f0'), outline=hexc('1c3a70'))
        d.ellipse([4, 1, 11, 4], fill=hexc('5c8ac8'))
        d.point((8, 2), fill=WHITE)
    elif kind == 'cones':
        for x in (1, 8):
            d.polygon([(x, 14), (x + 6, 14), (x + 3, 4)], fill=CONE, outline=hexc('a0500c'))
            d.line([(x + 2, 9), (x + 4, 9)], fill=WHITE)
    elif kind == 'sandbags':
        for (x, y) in ((1, 9), (8, 9), (4, 4)):
            d.ellipse([x, y, x + 7, y + 5], fill=hexc('c8b078'), outline=hexc('7a6a40'))
    elif kind == 'planks':
        # a pallet with a stack of long planks: four boards with their pale end grain on the right, a
        # strap across the stack and the pallet blocks under it
        d.rectangle([0, 13, 15, 15], fill=hexc('8c6a3c'), outline=WOOD_D)
        for x in (1, 7, 12):
            d.rectangle([x, 14, x + 2, 15], fill=WOOD_D)
        for k in range(4):
            c = hexc('f0d8a0') if k % 2 == 0 else hexc('d0a468')
            y = 3 + k * 3
            d.rectangle([0, y, 11, y + 2], fill=c)
            d.line([(0, y + 2), (11, y + 2)], fill=hexc('8c6a3c'))
            d.rectangle([12, y, 15, y + 2], fill=hexc('fff0c8'), outline=hexc('8c6a3c'))
            d.point((13, y + 1), fill=hexc('c8a068'))
        d.line([(6, 2), (6, 12)], fill=hexc('3c78c8'))
    elif kind == 'wheelbarrow':
        d.polygon([(2, 5), (11, 5), (9, 11), (4, 11)], fill=hexc('d04a3c'), outline=hexc('7a1e1a'))
        d.line([(11, 6), (15, 4)], fill=WOOD_D)
        d.ellipse([1, 10, 5, 14], fill=INK)
    elif kind == 'bricks':
        for (x, y) in ((2, 8), (8, 8), (5, 4), (2, 12), (8, 12)):
            d.rectangle([x, y, x + 5, y + 2], fill=hexc('b8603c'), outline=hexc('7a3a20'))
    return im


def crane(frame=0, jib=12):
    # jib tiles wide by 4 tall: a lattice tower at the left that stands out, a cab, the jib to the right,
    # a counter-weight, a trolley with a cable and a hook block, and a shadow on the ground
    w = jib * 16
    im, d = canvas(w, 64)
    d.ellipse([0, 52, 44, 63], fill=(0, 0, 0, 48))
    d.rectangle([6, 20, 30, 61], fill=None, outline=hexc('a07808'))
    d.rectangle([8, 20, 28, 61], fill=hexc('f0be28'))
    d.rectangle([8, 20, 28, 61], outline=hexc('a07808'))
    for y in range(22, 58, 9):
        d.line([(9, y), (27, y + 9)], fill=hexc('a07808'))
        d.line([(27, y), (9, y + 9)], fill=hexc('a07808'))
    d.rectangle([4, 58, 32, 63], fill=GREY_D, outline=INK)
    d.rectangle([6, 8, 30, 20], fill=YEL, outline=hexc('a07808'))
    d.rectangle([20, 10, 28, 17], fill=hexc('8ab4e8'), outline=INK)
    d.rectangle([0, 6, 8, 16], fill=GREY_D, outline=INK)
    d.rectangle([30, 4, w - 2, 12], fill=YEL, outline=hexc('a07808'))
    for x in range(34, w - 6, 8):
        d.line([(x, 12), (x + 4, 4)], fill=hexc('a07808'))
        d.line([(x + 4, 4), (x + 8, 12)], fill=hexc('a07808'))
    hx = min(w - 14, 88 + frame * 4)
    d.rectangle([hx - 4, 12, hx + 4, 18], fill=GREY_D, outline=INK)
    d.line([(hx, 18), (hx, 44)], fill=INK)
    d.rectangle([hx - 3, 44, hx + 3, 51], fill=RED, outline=INK)
    d.arc([hx - 3, 50, hx + 3, 58], 0, 180, fill=INK)
    return im, []


def mixer(frame=0):
    # 48 by 48: a drum on a frame, tilted, with an open mouth, a handwheel, legs and two wheels
    im, d = canvas(48, 48)
    d.ellipse([2, 43, 44, 47], fill=(0, 0, 0, 48))
    d.polygon([(8, 36), (40, 36), (36, 44), (12, 44)], fill=hexc('5a606e'), outline=INK)
    d.rectangle([6, 40, 12, 47], fill=INK)
    d.rectangle([34, 40, 41, 47], fill=INK)
    d.ellipse([4, 41, 14, 47], fill=GREY_D, outline=INK)
    d.polygon([(12, 12), (34, 4), (44, 26), (22, 38), (8, 30)], fill=ORANGE, outline=hexc('a0500c'))
    for k in range(4):
        o = ((k * 6 + frame * 3) % 22)
        d.line([(10 + o // 2, 30 - o // 2), (22 + o, 36 - o // 2)], fill=hexc('a0500c'))
    d.ellipse([6, 8, 20, 22], fill=hexc('3a3228'), outline=hexc('a0500c'))
    d.ellipse([9, 11, 17, 19], fill=hexc('8a8478'))
    d.rectangle([36, 28, 45, 36], fill=hexc('5a606e'), outline=INK)
    d.ellipse([38, 30, 43, 35], outline=YEL)
    return im, []


def toilet():
    # 32 by 32: a blue cabin a little taller than a worker, and a post with the sign occupied
    im, d = canvas(48, 40)
    d.rectangle([1, 4, 17, 37], fill=hexc('3c78c8'), outline=hexc('1c3a70'))
    d.rectangle([1, 4, 17, 11], fill=hexc('8ab4e8'), outline=hexc('1c3a70'))
    d.rectangle([4, 15, 14, 35], fill=hexc('2c5ea8'), outline=hexc('1c3a70'))
    d.rectangle([12, 24, 13, 26], fill=YEL)
    d.rectangle([6, 13, 12, 13], fill=hexc('ff6b6b'))
    d.rectangle([21, 20, 22, 38], fill=WOOD_D)
    d.rectangle([20, 10, 46, 21], fill=hexc('d04a3c'), outline=hexc('7a1e1a'))
    return im, [(21, 11, 24, 9, 'occupied', WHITE)]


def picnic():
    # 48 by 32: a table with benches, a thermos and two mugs
    im, d = canvas(48, 32)
    d.rectangle([2, 4, 45, 9], fill=WOOD_D)
    d.rectangle([4, 10, 43, 22], fill=WOOD_L, outline=WOOD_D)
    d.line([(4, 15), (43, 15)], fill=WOOD)
    d.line([(4, 19), (43, 19)], fill=WOOD)
    d.rectangle([2, 24, 45, 29], fill=WOOD_D)
    d.rectangle([30, 6, 34, 16], fill=hexc('d04a3c'), outline=INK)
    d.rectangle([30, 4, 34, 6], fill=INK)
    d.rectangle([14, 11, 17, 14], fill=WHITE, outline=GREY_D)
    d.rectangle([20, 12, 23, 15], fill=WHITE, outline=GREY_D)
    return im, []


def excavator():
    # 96 by 48: tracks, a yellow body with a cab, a boom and a stick that reach left to a bucket
    im, d = canvas(96, 48)
    d.ellipse([20, 42, 94, 47], fill=(0, 0, 0, 48))
    d.rounded_rectangle([34, 34, 92, 46], radius=5, fill=hexc('3a3a3a'), outline=INK)
    for x in range(40, 90, 6):
        d.line([(x, 36), (x, 44)], fill=hexc('5a5a5a'))
    d.rectangle([40, 22, 90, 35], fill=YEL, outline=hexc('a07808'))
    d.rectangle([62, 10, 88, 24], fill=YEL, outline=hexc('a07808'))
    d.rectangle([68, 13, 85, 22], fill=hexc('8ab4e8'), outline=INK)
    d.rectangle([72, 15, 82, 18], fill=hexc('c8e0f8'))
    d.line([(44, 26), (24, 8)], fill=hexc('a07808'), width=6)
    d.line([(44, 26), (24, 8)], fill=YEL, width=3)
    d.line([(24, 8), (8, 34)], fill=hexc('a07808'), width=5)
    d.line([(24, 8), (8, 34)], fill=YEL, width=2)
    d.polygon([(0, 32), (14, 32), (12, 44), (2, 42)], fill=GREY_D, outline=INK)
    d.rectangle([22, 6, 26, 10], fill=GREY_D)
    return im, []


def pigeon():
    # a pigeon in profile, facing right and sitting on a post: a blue grey body, a dark tail, a wing with
    # feather lines, a darker head with a green neck sheen, a pale beak, an orange eye and pink feet
    im, d = canvas(16, 14)
    d.polygon([(0, 5), (5, 6), (4, 11), (0, 9)], fill=hexc('566074'), outline=INK)
    d.ellipse([2, 5, 12, 12], fill=hexc('a4b0c4'), outline=INK)
    d.ellipse([4, 6, 10, 10], fill=hexc('7e8aa2'), outline=hexc('566074'))
    d.line([(5, 8), (9, 8)], fill=hexc('566074'))
    d.ellipse([9, 1, 14, 6], fill=hexc('7e8aa2'), outline=INK)
    d.line([(9, 6), (11, 6)], fill=hexc('4aa07a'))
    d.line([(10, 5), (12, 5)], fill=hexc('a05aa0'))
    d.point((12, 3), fill=hexc('f0781c'))
    d.polygon([(14, 3), (15, 4), (14, 5)], fill=hexc('f0d8b0'), outline=INK)
    d.line([(6, 12), (6, 13)], fill=hexc('f08a7a'))
    d.line([(9, 12), (9, 13)], fill=hexc('f08a7a'))
    return im, []


def post_cap(d, x, y):
    # a gate post 6 wide: a light cap, a wooden shaft, a dark base
    d.rectangle([x, y + 2, x + 5, y + 29], fill=WOOD, outline=INK)
    d.rectangle([x - 1, y, x + 6, y + 3], fill=hexc('d4aa74'), outline=INK)
    d.line([(x + 1, y + 6), (x + 1, y + 27)], fill=WOOD_L)
    d.rectangle([x - 1, y + 28, x + 6, y + 31], fill=WOOD_D, outline=INK)


def gate_path(im):
    # the plank path runs through the gate: two tiles of boards in the bottom row of the gate picture
    from place_art import plank_img
    for tx in (1, 2):
        im.alpha_composite(plank_img(True), (tx * 16, 16))


def gate_open():
    # 64 by 32, four tiles of fence line: two posts, the leaf hinged to the left post and swung open, upright,
    # a steel frame with bars and a diagonal brace, and the plank path through the gap
    im, d = canvas(64, 32)
    gate_path(im)
    d.rectangle([6, 4, 14, 27], fill=hexc('3a424e'), outline=INK)
    for x in (8, 10, 12):
        d.line([(x, 6), (x, 25)], fill=hexc('8a909a'))
    d.line([(7, 25), (13, 6)], fill=hexc('c4c8d0'))
    d.rectangle([7, 14, 13, 16], fill=hexc('f0be28'), outline=INK)
    post_cap(d, 1, 0)
    post_cap(d, 57, 0)
    return im, []


def gate_shut():
    # the same posts with the leaf shut across the gap: two rails, bars, a diagonal brace and a red padlock
    im, d = canvas(64, 32)
    gate_path(im)
    d.rectangle([7, 8, 56, 11], fill=hexc('3a424e'), outline=INK)
    d.rectangle([7, 22, 56, 25], fill=hexc('3a424e'), outline=INK)
    for x in range(10, 56, 5):
        d.line([(x, 12), (x, 21)], fill=hexc('8a909a'))
    d.line([(9, 21), (54, 12)], fill=hexc('c4c8d0'))
    d.rectangle([29, 14, 34, 19], fill=hexc('d04a3c'), outline=INK)
    d.arc([29, 11, 34, 16], 180, 360, fill=INK)
    post_cap(d, 1, 0)
    post_cap(d, 57, 0)
    return im, []


def pool():
    # 80 by 48: warm light on the ground under a floodlight, brightest in the middle, no hard edge
    from PIL import Image
    im = Image.new('RGBA', (80, 48), (0, 0, 0, 0))
    for i in range(9):
        layer = Image.new('RGBA', (80, 48), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 4, i * 2, 79 - i * 4, 47 - i * 2], fill=(255, 214, 120, 15))
        im.alpha_composite(layer)
    return im


def glow_door():
    # 48 by 40: light that spills from an open cabin door onto the path, a fan that widens and fades
    im, d = canvas(48, 40)
    for y in range(40):
        half = 16 + y * 8 // 40
        a = int(150 * (1 - y / 40.0) ** 1.4)
        for x in range(24 - half, 24 + half):
            edge = min(x - (24 - half), (24 + half - 1) - x)
            d.point((x, y), fill=(255, 220, 130, min(a, a * (edge + 1) // 6)))
    return im

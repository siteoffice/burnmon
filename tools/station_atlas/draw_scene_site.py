# Builds the sprite folder of the scene "site" (chain A3, turn SC.3). Run from this folder:
#   python draw_scene_site.py
# The room is the inside of a site hut. Writes ../../herdr-app/scenes/site/*.png.
# Cut from the BurnMon Dev site atlas (station_atlas_site.js): the desk, chair, screen,
# crates, cones, generator and pallet. The screen (Kenney Factory Kit) and the cones
# (Kenney Car Kit) are CC0, see THIRD-PARTY.md; the rest of those renders is original ZND work
# (site_proc.py). Everything else is drawn here as pixel art for ZND, CC0: the wall, the
# window, board, clock, shelf, key hook, bucket plant, the three workers, the gag pictures
# and the preview. The kit Worker (Quaternius) is not used, no licence file is on disk for it.
# Every picture is drawn at its final size (the Herdr scale step smooths a stretched picture,
# row S2 of SC.1). Needs Pillow. LF, pure ASCII.
import base64, io, json, os
from PIL import Image, ImageDraw

HERE = os.path.dirname(os.path.abspath(__file__))
ATLAS = os.path.join(HERE, '..', '..', 'cmd', 'burnmon-dev', 'station', 'station_atlas_site.js')
OUT = os.path.join(HERE, '..', '..', 'herdr-app', 'scenes', 'site')
STATION = os.path.join(HERE, '..', '..', 'herdr-app', 'scenes', 'station')
os.makedirs(OUT, exist_ok=True)

src = open(ATLAS, encoding='utf8').read()
png = src[src.index("png: '") + 6:]
png = png[:png.index("'")].split(',', 1)[1]
sheet = Image.open(io.BytesIO(base64.b64decode(png))).convert('RGBA')
amap, _ = json.JSONDecoder().raw_decode(src[src.index('map: ') + 5:])


def atlas(name):
    x, y, w, h, ox, oy = amap[name]
    return sheet.crop((x, y, x + w, y + h)), ox, oy


def tight(im):
    return im.crop(im.getbbox())


def fit(im, w=None, h=None):
    # a tight crop scaled to the wanted width or height (a render shrinks, so smooth is right)
    im = tight(im)
    s = (w / im.width) if w else (h / im.height)
    return im.resize((max(1, round(im.width * s)), max(1, round(im.height * s))), Image.LANCZOS)


def canvas(w, h):
    im = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    return im, ImageDraw.Draw(im)


def hexc(s, a=255):
    return (int(s[0:2], 16), int(s[2:4], 16), int(s[4:6], 16), a)


WOOD, WOOD_L, WOOD_D, NAIL = hexc('8c623c'), hexc('a67c4e'), hexc('5c4128'), hexc('3a2a1a')
INK, PAPER, YEL, YEL_D = hexc('23262e'), hexc('f4efe0'), hexc('f0be28'), hexc('b88a14')
RED, RED_D, GREEN, GREEN_D = hexc('c43c32'), hexc('7a1e1a'), hexc('4c9a4c'), hexc('2c6a34')
CONE, CONE_D = hexc('ff7a18'), hexc('b04a08')
GREY, GREY_D, GREY_L = hexc('8a909a'), hexc('565c66'), hexc('c4c8d0')
SKIN = [hexc('e8b890'), hexc('c68a60'), hexc('8a5a38')]


def wall_tile():
    # 32 by 40: four planks with a lighter top edge, a dark lower edge, two nails each and a
    # staggered seam, so a row of tiles reads as one plank wall
    im, d = canvas(32, 40)
    d.rectangle([0, 0, 31, 39], fill=WOOD)
    for i in range(4):
        y = i * 10
        d.line([(0, y), (31, y)], fill=WOOD_L)
        d.line([(0, y + 9), (31, y + 9)], fill=WOOD_D)
        seam = 31 if i % 2 == 0 else 15
        d.line([(seam, y + 1), (seam, y + 8)], fill=WOOD_D)
        d.point((3, y + 5), fill=NAIL)
        d.point((27, y + 5), fill=NAIL)
    return im


def window(night=False):
    # 44 by 32: a white frame, four panes, the site outside (crane, container, digger)
    im, d = canvas(44, 32)
    d.rectangle([0, 0, 43, 31], fill=hexc('6a5a48'))
    d.rectangle([1, 1, 42, 30], fill=hexc('ece6d4'))
    sky_t, sky_b = (hexc('0c1226'), hexc('26304e')) if night else (hexc('78a8d0'), hexc('d8d2a8'))
    for y in range(3, 28):
        t = (y - 3) / 24.0
        c = tuple(int(sky_t[i] + (sky_b[i] - sky_t[i]) * t) for i in range(3)) + (255,)
        d.line([(3, y), (40, y)], fill=c)
    d.rectangle([3, 24, 40, 27], fill=hexc('485a38') if not night else hexc('1c2a20'))
    mast = hexc('1c222c') if night else YEL
    d.line([(10, 6), (10, 24)], fill=mast)
    d.line([(11, 6), (11, 24)], fill=mast)
    d.line([(4, 6), (24, 6)], fill=mast)
    d.line([(22, 7), (22, 12)], fill=hexc('50565e'))
    d.rectangle([21, 12, 23, 13], fill=hexc('50565e'))
    d.point((10, 5), fill=hexc('ff4040') if night else RED)
    d.rectangle([27, 20, 37, 24], fill=hexc('2a1a1c') if night else RED)
    d.line([(27, 21), (37, 21)], fill=hexc('1a1214') if night else RED_D)
    d.rectangle([14, 21, 19, 24], fill=hexc('1c222c') if night else YEL_D)
    d.line([(15, 21), (18, 18)], fill=hexc('1c222c') if night else YEL_D)
    if night:
        for x, y in ((6, 5), (16, 9), (30, 6), (36, 12), (24, 4), (34, 4)):
            d.point((x, y), fill=hexc('ffffff'))
    d.line([(21, 2), (21, 29)], fill=hexc('ece6d4'))
    d.line([(22, 2), (22, 29)], fill=hexc('ece6d4'))
    d.line([(2, 14), (41, 14)], fill=hexc('ece6d4'))
    d.line([(2, 15), (41, 15)], fill=hexc('ece6d4'))
    return im


def digit_zero(d, x, y, c):
    # a 5 by 7 zero drawn at 2x
    rows = ['.XXX.', 'X...X', 'X..XX', 'X.X.X', 'XX..X', 'X...X', '.XXX.']
    for j, row in enumerate(rows):
        for i, ch in enumerate(row):
            if ch == 'X':
                d.rectangle([x + i * 2, y + j * 2, x + i * 2 + 1, y + j * 2 + 1], fill=c)


def board():
    # 40 by 30: a whiteboard, a red title bar, a big 0 (days since the last force push), a tray
    im, d = canvas(40, 30)
    d.rectangle([0, 0, 39, 29], fill=GREY_D)
    d.rectangle([1, 1, 38, 26], fill=PAPER)
    d.rectangle([1, 1, 38, 5], fill=RED)
    d.line([(4, 3), (24, 3)], fill=hexc('ffe8e0'))
    digit_zero(d, 15, 9, INK)
    d.rectangle([3, 27, 36, 28], fill=GREY_L)
    d.line([(8, 27), (11, 27)], fill=RED)
    return im


def clock():
    # 16 by 16: a round clock showing ten past ten
    im, d = canvas(16, 16)
    d.ellipse([0, 0, 15, 15], fill=hexc('3a3430'))
    d.ellipse([1, 1, 14, 14], fill=PAPER)
    for x, y in ((8, 2), (8, 13), (2, 8), (13, 8)):
        d.point((x, y), fill=INK)
    d.line([(8, 8), (5, 5)], fill=INK)
    d.line([(8, 8), (11, 5)], fill=INK)
    d.point((8, 8), fill=RED)
    return im


def shelf():
    # 36 by 26: a plank on two brackets, three rolled drawings and a hard hat
    im, d = canvas(36, 22)
    d.rectangle([0, 18, 35, 20], fill=WOOD_L)
    d.line([(0, 21), (35, 21)], fill=WOOD_D)
    d.line([(4, 21), (4, 19)], fill=GREY_D)
    d.line([(31, 21), (31, 19)], fill=GREY_D)
    for i, (x, h, band) in enumerate(((3, 15, hexc('3c6cb4')), (9, 18, hexc('3c6cb4')), (15, 13, RED))):
        d.rectangle([x, 18 - h, x + 4, 17], fill=PAPER, outline=GREY)
        d.rectangle([x, 18 - h + 3, x + 4, 18 - h + 4], fill=band)
    d.pieslice([22, 8, 33, 24], 180, 360, fill=YEL, outline=YEL_D)
    d.rectangle([21, 16, 34, 17], fill=YEL_D)
    return im


def key_hook():
    # 14 by 18: a board with three hooks, two keys and an empty hook
    im, d = canvas(14, 18)
    d.rectangle([0, 0, 13, 17], fill=WOOD_D, outline=NAIL)
    for x in (3, 7, 11):
        d.point((x, 3), fill=GREY_L)
    d.line([(3, 4), (3, 9)], fill=YEL)
    d.rectangle([2, 10, 4, 12], fill=YEL, outline=YEL_D)
    d.line([(7, 4), (7, 8)], fill=GREY_L)
    d.rectangle([6, 9, 8, 11], fill=GREY_L, outline=GREY)
    return im


def bucket_plant():
    # 26 by 34: a plant in a blue paint bucket with a red drip
    im, d = canvas(26, 34)
    for a, (x, y) in enumerate(((13, 2), (5, 7), (21, 7), (8, 12), (18, 12), (3, 16), (23, 16))):
        d.line([(13, 22), (x, y)], fill=GREEN_D)
        d.ellipse([x - 3, y - 2, x + 3, y + 3], fill=GREEN if a % 2 == 0 else GREEN_D)
    d.polygon([(4, 20), (22, 20), (20, 33), (6, 33)], fill=hexc('3c6cb4'), outline=hexc('243e6c'))
    d.line([(5, 22), (21, 22)], fill=hexc('8aa8e0'))
    d.line([(9, 23), (9, 29)], fill=RED)
    d.point((9, 30), fill=RED)
    d.line([(4, 20), (22, 20)], fill=GREY_L)
    return im


def worker(i, pose):
    # 34 by 53: a worker in a hard hat and a vest (three looks), side view at the desk, or
    # front view for "needs you". pose: idle, working, working_2, needs_you, done
    hat = (YEL, PAPER, hexc('e8782c'))[i]
    hat_d = (YEL_D, GREY, hexc('9a4a14'))[i]
    vest = (hexc('e8782c'), hexc('b8d424'), hexc('3c9cd4'))[i]
    skin = SKIN[i]
    jeans, boot = hexc('34507c'), hexc('2a2420')
    im, d = canvas(34, 53)
    if pose == 'needs_you':
        d.rectangle([12, 33, 15, 51], fill=jeans)
        d.rectangle([19, 33, 22, 51], fill=jeans)
        d.rectangle([11, 50, 15, 52], fill=boot)
        d.rectangle([19, 50, 23, 52], fill=boot)
        d.rectangle([10, 17, 24, 34], fill=vest)
        d.line([(10, 28), (24, 28)], fill=GREY_L)
        d.rectangle([7, 18, 9, 32], fill=vest)
        d.rectangle([7, 33, 9, 34], fill=skin)
        d.rectangle([25, 18, 27, 24], fill=vest)
        d.rectangle([26, 8, 28, 17], fill=vest)
        d.rectangle([26, 5, 29, 8], fill=skin)
        d.rectangle([12, 7, 22, 16], fill=skin)
        d.point((15, 11), fill=INK)
        d.point((19, 11), fill=INK)
        d.line([(16, 14), (18, 14)], fill=INK)
        d.pieslice([10, 1, 24, 15], 180, 360, fill=hat, outline=hat_d)
        d.rectangle([9, 7, 25, 8], fill=hat_d)
        return im
    sh = 1 if pose == 'working_2' else 0
    lift = pose == 'done'
    d.rectangle([12, 38, 27, 42], fill=jeans)
    d.rectangle([24, 42, 28, 51], fill=jeans)
    d.rectangle([24, 50, 31, 52], fill=boot)
    d.rectangle([10, 23, 23, 38], fill=vest)
    d.line([(10, 31), (23, 31)], fill=GREY_L)
    d.rectangle([22, 27 - sh, 29, 30 - sh], fill=vest)
    d.rectangle([30, 27 - sh, 32, 30 - sh], fill=skin)
    d.rectangle([12, 14, 22, 23], fill=skin)
    d.point((20, 18), fill=INK)
    d.line([(19, 21), (21, 21)], fill=INK)
    if lift:
        d.rectangle([21, 12, 24, 22], fill=vest)
        d.pieslice([17, -2, 31, 12], 180, 360, fill=hat, outline=hat_d)
        d.rectangle([16, 4, 32, 5], fill=hat_d)
        d.rectangle([12, 9, 22, 14], fill=skin)
        d.line([(12, 9), (22, 9)], fill=(70, 50, 30, 255))
    else:
        d.pieslice([10, 8 - sh, 24, 22 - sh], 180, 360, fill=hat, outline=hat_d)
        d.rectangle([9, 14 - sh, 25, 15 - sh], fill=hat_d)
    if pose == 'idle':
        g = im.convert('LA').convert('RGBA')
        g.putalpha(g.getchannel('A').point(lambda v: int(v * 0.55)))
        return g
    return im


def desk(empty=False):
    # 80 by 55: the desk, the chair, the screen; the empty desk adds a hard hat on the desk and
    # a cone on the chair. The worker (34 by 53 at left 12, top -32 of this picture) sits at the left.
    im = Image.new('RGBA', (200, 200), (0, 0, 0, 0))
    parts = [('site_chair_SE', -20, 12, 0.55), ('site_desk_SE', 6, 6, 0.62)]
    chair_box = None
    for name, dx, dy, s in parts:
        p, ox, oy = atlas(name)
        p = p.resize((round(p.width * s), round(p.height * s)), Image.LANCZOS)
        at = (100 + round(ox * s) + dx, 100 + round(oy * s) + dy)
        im.alpha_composite(p, at)
        if name == 'site_chair_SE':
            chair_box = (at[0], at[1], at[0] + p.width, at[1] + p.height)
    p, ox, oy = atlas('site_screen_SW')
    s = 0.62
    p = p.resize((round(p.width * s), round(p.height * s)), Image.LANCZOS)
    im.alpha_composite(p, (100 + round(ox * s) + 22, 100 + round(oy * s) - 2))
    d = ImageDraw.Draw(im)
    if empty:
        d.pieslice([98, 98, 112, 112], 180, 360, fill=YEL, outline=YEL_D)
        d.rectangle([96, 105, 114, 106], fill=YEL_D)
        # SC.6 (F4): a traffic cone on the seat of the chair, 7 wide and 12 high, orange with a white band
        cx = (chair_box[0] + chair_box[2]) // 2
        cy = chair_box[1] + (chair_box[3] - chair_box[1]) // 2
        d.polygon([(cx, cy - 26), (cx + 8, cy), (cx - 8, cy)], fill=CONE)
        d.polygon([(cx - 3, cy - 12), (cx + 3, cy - 12), (cx + 4, cy - 8), (cx - 4, cy - 8)], fill=PAPER)
        d.rectangle([cx - 11, cy, cx + 11, cy + 4], fill=CONE_D)
    return fit_in(im, 80, 55)


def fit_in(im, w, h):
    # a tight crop shrunk to fit the box, then set in the box, bottom and centre
    im = tight(im)
    s = min(w / im.width, h / im.height)
    if s < 1:
        im = im.resize((max(1, round(im.width * s)), max(1, round(im.height * s))), Image.LANCZOS)
    out, _ = canvas(w, h)
    out.alpha_composite(im, ((w - im.width) // 2, h - im.height))
    return out


def glow():
    # 20 by 20: a soft warm glow for the lit screen
    im, _ = canvas(20, 20)
    px = im.load()
    for y in range(20):
        for x in range(20):
            r = (((x - 9.5) ** 2 + (y - 9.5) ** 2) ** 0.5) / 9.5
            if r < 1:
                px[x, y] = (255, 214, 120, int(150 * (1 - r) ** 2))
    return im


def mug(c):
    im, d = canvas(8, 8)
    d.rectangle([0, 1, 5, 7], fill=c, outline=INK)
    d.line([(1, 2), (4, 2)], fill=hexc('5a3418'))
    d.rectangle([6, 3, 7, 5], outline=INK)
    return im


def still_here():
    im, d = canvas(24, 14)
    d.rectangle([0, 0, 23, 13], fill=hexc('f6e27a'), outline=YEL_D)
    for y, x1 in ((4, 17), (8, 14)):
        d.line([(4, y), (x1, y)], fill=INK)
    d.point((20, 9), fill=RED)
    d.point((20, 11), fill=RED)
    d.line([(20, 5), (20, 7)], fill=RED)
    return im


def cobweb():
    im, d = canvas(14, 14)
    for x, y in ((0, 0), (13, 6), (6, 13), (12, 12), (0, 8), (9, 0)):
        d.line([(13, 0) if x < 7 else (0, 0), (x, y)], fill=GREY_L)
    d.arc([2, -6, 20, 12], 90, 180, fill=GREY_L)
    d.arc([-4, -6, 14, 12], 80, 190, fill=GREY_L)
    d.point((8, 7), fill=INK)
    return im


def smoke():
    im, d = canvas(14, 22)
    for x, y, r, a in ((6, 18, 3, 220), (8, 12, 4, 190), (6, 6, 4, 160), (8, 2, 2, 120)):
        d.ellipse([x - r, y - r, x + r, y + r], fill=(130, 134, 142, a))
    return tight(im)


def crate_sign():
    im, d = canvas(18, 12)
    d.rectangle([0, 0, 17, 11], fill=PAPER, outline=RED_D)
    d.ellipse([3, 1, 14, 10], outline=RED)
    d.line([(4, 9), (13, 2)], fill=RED)
    return im


def door_sign():
    im, d = canvas(26, 14)
    d.rectangle([0, 0, 25, 13], fill=PAPER, outline=GREY)
    for y, x1 in ((3, 20), (7, 16)):
        d.line([(3, y), (x1, y)], fill=INK)
    d.ellipse([17, 8, 23, 12], outline=RED)
    return im


def lamp():
    im, d = canvas(10, 12)
    d.rectangle([1, 10, 6, 11], fill=GREY_D)
    d.line([(3, 10), (3, 4)], fill=GREY)
    d.polygon([(1, 5), (7, 5), (9, 1), (3, 0)], fill=hexc('ffd870'), outline=YEL_D)
    return im


def preview():
    # 320 by 180: a small room: the wall, the floor, two desks with a worker each, a few props
    w, h = 320, 180
    im = Image.new('RGBA', (w, h), hexc('232830'))
    t = wall_tile()
    for x in range(0, w, 32):
        im.alpha_composite(t, (x, 0))
    for sp, x, y in ((window(), 16, 4), (board(), 80, 5), (clock(), 130, 8), (shelf(), 160, 10),
                     (key_hook(), 206, 11), (bucket_plant(), 280, 128), (fit(atlas('site_crates_SE')[0], w=44), 6, 126),
                     (fit(atlas('site_generator_SE')[0], h=50), 56, 118)):
        im.alpha_composite(sp, (x, y))
    for dx, i, pose in ((40, 0, 'working'), (170, 1, 'needs_you')):
        im.alpha_composite(desk(), (dx + 4, 68))
        im.alpha_composite(worker(i, pose), (dx + 16, 36))
        if pose == 'needs_you':
            im.alpha_composite(Image.open(os.path.join(STATION, 'bubble.png')).convert('RGBA'), (dx + 50, 32))
        else:
            im.alpha_composite(glow(), (dx + 50, 74))
    return im


def save(im, name):
    im.save(os.path.join(OUT, name), optimize=True)


for i, n in enumerate(('a', 'b', 'c')):
    for pose in ('idle', 'working', 'working_2', 'needs_you', 'done'):
        save(worker(i, pose), 'worker_%s_%s.png' % (n, pose))
save(desk(), 'desk.png')
save(desk(True), 'desk_empty.png')
save(Image.open(os.path.join(STATION, 'bubble.png')).convert('RGBA'), 'bubble.png')
save(glow(), 'glow.png')
save(wall_tile(), 'wall_tile.png')
save(window(), 'window.png')
save(window(True), 'window_night.png')
save(board(), 'board.png')
save(clock(), 'clock.png')
save(shelf(), 'shelf.png')
save(key_hook(), 'key_hook.png')
save(bucket_plant(), 'bucket_plant.png')
save(fit(atlas('site_crates_SE')[0], w=44), 'crates.png')
save(fit(atlas('site_cones_SE')[0], h=24), 'cones.png')
save(fit(atlas('site_generator_SE')[0], h=50), 'generator.png')
save(fit(atlas('site_pallet_SE')[0], w=44), 'pallet.png')
save(tight(mug(hexc('f0f0f0'))), 'mug.png')
save(tight(mug(hexc('3c9cd4'))), 'mug_two.png')
save(tight(still_here()), 'sign_still_here.png')
save(tight(cobweb()), 'cobweb.png')
save(smoke(), 'smoke.png')
save(tight(crate_sign()), 'crate_sign.png')
save(tight(door_sign()), 'door_sign.png')
save(tight(lamp()), 'lamp.png')
save(preview().convert('RGBA'), 'preview.png')
print('wrote', len(os.listdir(OUT)), 'files')

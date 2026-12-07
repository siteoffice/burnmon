# Composes the two mock pictures of the site place (run SE, turns SE.2 and SE.4, E2) and writes the
# manifest of what is on them. Run from this folder:
#   python build_place_site.py
# Writes the mocks into the hub assets folder and place_mock_manifest.json next to this script.
# The site is a building site seen from above on a 16 px tile grid, drawn at one whole-number scale:
# a yard with a fence and a gate, three cabins (roof name board, back wall with windows, floor, real
# door), desks with workers, and landmarks placed by rule in three clusters (storage, break, works).
# A demo cast fills it: three cabins, eight desks, every state. SE.4 added two layouts (one row or two
# rows, the engine keeps the larger scale), a 3 tile back wall, clusters and a calmer ground. No pack is
# used (SE.1 found none on disk), all parts are drawn in place_art.py and place_things.py for ZND, CC0.
# Needs Pillow. LF, pure ASCII.
import json, math, os, random
from PIL import Image, ImageDraw, ImageFont
import place_art as A
import place_things as P

T = 16
HERE = os.path.dirname(os.path.abspath(__file__))
OUT_DIR = 'C:/ZND/10_holding/04_assets'
MOCKS = [(1920, 1080, None), (3440, 1392, (2900, 1220))]   # canvas w, h, centre zone (None: all)
STATE = {'working': ('working', '#F5B841'), 'needs you': ('needs you', '#FF6B6B'),
         'done': ('done', '#5AA9FF'), 'idle': ('idle', '#9AA8BA')}
MUTED = '#8A9CB5'
DEMO = 'demo agents, not your sessions'
BOARD_H, SMALL_H = 8, 6          # the two text classes, in 1x pixels

# the demo cast: name, size, desks (plate, agent, state, minutes, address number)
CAST = [
    ('burnmon', 'C4', [('Claude Code', True, 'working', 0, 1), ('Codex', True, 'working', 0, 2),
                       ('Copilot CLI', True, 'needs you', 4, 3), ('Claude Code 2', True, 'done', 0, 4)]),
    ('groundwork', 'C2', [('Claude Code', True, 'idle', 14, 5), ('Hermes', True, 'idle', 75, 6)]),
    ('website', 'C2', [('pwsh', False, '', 0, 7), ('Claude Code', True, 'needs you', 1, 0)]),
]
SIZES = {'C2': (10, A.CABIN_T, 1), 'C4': (17, A.CABIN_T, 2)}   # tiles wide, tall, pairs of desks
LANDMARKS = ['gate', 'crane', 'generator', 'container', 'mixer', 'toilet', 'skip', 'hole', 'picnic',
             'excavator', 'pallets', 'floodlights', 'puddle', 'pigeon', 'crate']
# plan size in tiles (cabins, paths, door steps) of the two layouts
LAYOUTS = {'row': (43, 15), 'two': (24, 21)}
CLUSTERS = {'storage': ['container', 'pallets', 'skip'], 'break': ['picnic', 'toilet', 'coffee'],
            'works': ['hole', 'excavator', 'mixer']}
CLUSTER_PROPS = {'storage': ['barrel', 'barrel', 'planks', 'sandbags'], 'break': ['barrel', 'sandbags'],
                 'works': ['cones', 'wheelbarrow', 'bricks', 'cones', 'bricks']}


def rgb(s, a=255):
    return A.hexc(s[1:], a)


def font(size, bold=False):
    for f in (('arialbd.ttf' if bold else 'arial.ttf'), 'segoeui.ttf'):
        try:
            return ImageFont.truetype('C:/Windows/Fonts/' + f, size)
        except OSError:
            pass
    return ImageFont.load_default(size)


def pick_layout(zone_w, zone_h):
    # the largest whole scale (1 to 6) at which a plan fits the zone; a one row plan wins a tie
    for s in range(6, 0, -1):
        for name in ('row', 'two'):
            pw, ph = LAYOUTS[name]
            if pw * T * s <= zone_w and ph * T * s <= zone_h:
                return s, name
    return 1, 'row'


def ground(w, h, rnd):
    # calm packed earth: a few soft patches and a fine light speckle, wrapped so it can tile
    im = Image.new('RGBA', (w, h), A.hexc('9a8462'))
    d = ImageDraw.Draw(im)
    for _ in range(w * h // 7000):
        x, y = rnd.randrange(w), rnd.randrange(h)
        r = rnd.randrange(10, 26)
        c = A.hexc(rnd.choice(['958060', '9f8a66']))
        for ox in (-w, 0, w):
            for oy in (-h, 0, h):
                d.ellipse([x + ox - r, y + oy - r // 2, x + ox + r, y + oy + r // 2], fill=c)
    for _ in range(w * h // 40):
        d.point((rnd.randrange(w), rnd.randrange(h)), fill=A.hexc(rnd.choice(['a8946e', '8c7858', 'a08c68'])))
    return im


def plank(im, tx, ty, vertical):
    # one tile of the plank path (F2: boards across the way, a beam along each edge, nails and a knot)
    im.paste(A.plank_img(vertical), (tx * T, ty * T))


def fence(d, wt, ht, gate):
    wood, wood_d, wood_l = A.WOOD_L, A.WOOD_D, A.hexc('d4aa74')
    for tx in range(wt):
        for ty in (0, ht - 1):
            if ty == ht - 1 and gate[0] <= tx < gate[1]:
                continue
            x, y = tx * T, ty * T
            d.rectangle([x, y, x + T - 1, y + 2], fill=A.hexc('4c7a40'))
            d.rectangle([x, y + 3, x + T - 1, y + 4], fill=wood_d)
            d.rectangle([x, y + 9, x + T - 1, y + 10], fill=wood_d)
            for k in range(1, T, 4):
                d.rectangle([x + k, y + 1, x + k + 2, y + 13], fill=wood, outline=wood_d)
            d.rectangle([x + 6, y, x + 9, y + 15] if tx % 2 == 0 else [x + 14, y, x + 15, y + 15], fill=wood_l, outline=wood_d)
    for ty in range(1, ht - 1):
        for tx in (0, wt - 1):
            fence_side(d, tx * T, ty * T)


def fence_side(d, x, y):
    # one 16 px tile of the side fence seen from above and in front (F2): a top rail down the middle,
    # a square post with a light cap in every tile, a long shadow and a tuft of grass, ground showing
    # on both sides, so it cannot be taken for a boardwalk
    d.rectangle([x + 2, y + 1, x + 3, y + 14], fill=A.hexc('4c7a40'))
    d.rectangle([x + 10, y, x + 12, y + 15], fill=(0, 0, 0, 40))
    d.rectangle([x + 6, y, x + 9, y + 15], fill=A.hexc('b88c58'), outline=A.WOOD_D)
    d.line([(x + 7, y), (x + 7, y + 15)], fill=A.hexc('d4aa74'))
    d.rectangle([x + 4, y + 4, x + 11, y + 11], fill=A.hexc('9c7244'), outline=A.WOOD_D)
    d.rectangle([x + 5, y + 5, x + 10, y + 7], fill=A.hexc('d4aa74'))
    d.rectangle([x + 12, y + 7, x + 14, y + 12], fill=(0, 0, 0, 56))


def night_ground(g):
    # the night yard is a dark blue brown, not a flat grey: the day ground, darker in red and green
    px = g.convert('RGBA')
    r, gg, b, a = px.split()
    r = r.point(lambda v: int(v * 0.30) + 4)
    gg = gg.point(lambda v: int(v * 0.30) + 6)
    b = b.point(lambda v: int(v * 0.42) + 20)
    return Image.merge('RGBA', (r, gg, b, a))


def put_text(texts, im, s):
    # two text classes only: 'board' (bold, 8 px cell) and 'small' (6 px cell)
    d = ImageDraw.Draw(im)
    for (x, y, w, h, txt, col, cls) in texts:
        size = max(8, int(h * s * 0.92))
        f = font(size, cls == 'board')
        while size > 7 and d.textlength(txt, font=f) > w * s - 2:
            size -= 1
            f = font(size, cls == 'board')
        d.text(((x + w / 2) * s, (y + h / 2) * s), txt, font=f, fill=col, anchor='mm')


def place_cabins(layout, wt, ht, zx0, ztw):
    # returns the cabin boxes (name, size, desks, x, y, w, h, pairs) and the path row of the main path
    boxes = []
    if layout == 'row':
        cy, x = ht - 15, wt // 2 - 20
        for (cname, size, desks) in CAST:
            cw, ch, pairs = SIZES[size]
            boxes.append((cname, size, desks, x, cy, cw, ch, pairs))
            x += cw + 2
        return boxes, cy + A.CABIN_T
    x0 = (wt - 22) // 2
    cy = 1
    for (cname, size, desks), (bx, by) in zip(CAST, ((x0 + 2, cy), (x0, cy + 10), (x0 + 12, cy + 10))):
        cw, ch, pairs = SIZES[size]
        boxes.append((cname, size, desks, bx, by, cw, ch, pairs))
    return boxes, cy + A.CABIN_T


def compose(W, H, zone, name, night=False):
    s, layout = pick_layout(*(zone or (W, H)))
    rnd = random.Random(12)
    wl, hl = math.ceil(W / s), math.ceil(H / s)
    wt, ht = wl // T, hl // T
    zw, zh = (zone or (W, H))
    zx0 = int((W - zw) / 2 / (T * s))
    ztw = int(zw / (T * s))
    cabins, main_row = place_cabins(layout, wt, ht, zx0, ztw)
    im = ground(wl, hl, rnd)
    if night:
        im = night_ground(im)
    d = ImageDraw.Draw(im)
    texts, occ, images, lm = [], set(), 0, {}
    pools = door_glows = 0
    images += math.ceil(wl * s / 1024) * math.ceil(hl * s / 1024)

    def block(x, y, w, h):
        for i in range(x, x + w):
            for j in range(y, y + h):
                occ.add((i, j))

    def free(x, y, w, h):
        return all((i, j) not in occ for i in range(x, x + w) for j in range(y, y + h))

    for tx in range(wt):
        block(tx, 0, 1, 1)
        block(tx, ht - 1, 1, 1)
    for ty in range(ht):
        block(0, ty, 1, 1)
        block(wt - 1, ty, 1, 1)
    for (cname, size, desks, x, y, cw, ch, pairs) in cabins:
        block(x - 1, y - 1, cw + 2, ch + 1)
    c_x0 = min(c[3] for c in cabins)
    c_x1 = max(c[3] + c[5] for c in cabins)
    # paths: door steps, the main path, the gaps between cabins, the way to the gate
    gx = (wt // 2) if layout == 'row' else (cabins[1][3] + cabins[1][5])
    paths = []
    doors = []
    for (cname, size, desks, x, y, cw, ch, pairs) in cabins:
        dtx = x + (cw * T // 2 // T) - 1
        doors.append(dtx)
        for k in (0, 1):
            paths.append((dtx + k, y + ch, True))
    if layout == 'row':
        for row in (main_row, main_row + 1):
            for tx in range(min(doors[0], gx), max(doors[-1] + 1, gx + 1) + 1):
                paths.append((tx, row, False))
        for i in range(len(cabins) - 1):
            gxx = cabins[i][3] + cabins[i][5]
            for ty in range(cabins[i][4] + 1, main_row):
                paths.append((gxx, ty, True))
                paths.append((gxx + 1, ty, True))
        for ty in range(main_row + 2, ht - 1):
            paths.append((gx, ty, True))
            paths.append((gx + 1, ty, True))
    else:
        for tx in range(cabins[1][3] + 2, cabins[2][3] + cabins[2][5] - 1):
            paths.append((tx, main_row, False))
        for ty in range(main_row + 1, ht - 1):
            paths.append((gx, ty, True))
            paths.append((gx + 1, ty, True))
        for tx in range(doors[1], doors[2] + 2):
            paths.append((tx, ht - 2, False))
    for (tx, ty, v) in paths:
        plank(im, tx, ty, v)
        occ.add((tx, ty))
    images += math.ceil(len(set(paths)) / 8)
    # tyre tracks beside the way to the gate
    for k in (0, 1):
        xx0 = (gx - 1) * T + 2 + k * (2 * T + 10)
        for yy in range((main_row + 2) * T, (ht - 1) * T, 6):
            d.line([(xx0, yy), (xx0, yy + 3)], fill=A.hexc('6a583c'))
    gate = (gx - 1, gx + 3)
    fence(d, wt, ht, gate)
    images += math.ceil((2 * wt + 2 * ht) / 8)
    # the gate (F4): two posts, the leaf swung open, the plank path through it
    im.alpha_composite(P.gate_open()[0], (gate[0] * T, (ht - 2) * T))
    images += 1

    def paste(part, tx, ty, ox=0, oy=0):
        nonlocal images
        im.alpha_composite(part, (tx * T + ox, ty * T + oy))
        images += 1

    def scan(anchor, w, h):
        cands = sorted(((abs(i - anchor[0]) + abs(j - anchor[1]), j, i) for j in range(1, ht - 1 - h + 1)
                        for i in range(1, wt - 1 - w + 1)))
        for (_, j, i) in cands:
            if free(i, j, w, h):
                return i, j
        return None

    jib = 12 if layout == 'row' else 8
    if layout == 'row':
        anchors = {'crane': (1, 1), 'container': (wt - 8, 1), 'pallets': (wt - 7, 4), 'skip': (1, ht - 12),
                   'excavator': (wt - 9, ht - 4), 'hole': (wt - 15, ht - 4), 'mixer': (wt // 2 - 1, 1),
                   'picnic': (2, ht - 4), 'toilet': (7, ht - 4), 'coffee': (11, ht - 3),
                   'generator': (gx - 6, ht - 4), 'crate': (gx + 5, ht - 3), 'puddle': (gx + 8, ht - 5),
                   'gateboard': (gx + 7, ht - 3)}
    else:
        anchors = {'crane': (1, 1), 'container': (wt - 7, 1), 'pallets': (wt - 6, 4), 'skip': (1, 9),
                   'excavator': (wt - 8, ht - 4), 'hole': (wt - 6, ht - 9), 'mixer': (wt - 5, ht - 13),
                   'picnic': (1, ht - 4), 'toilet': (1, ht - 8), 'coffee': (5, ht - 3),
                   'generator': (1, ht - 12), 'crate': (wt - 9, ht - 3), 'puddle': (wt - 8, 7),
                   'gateboard': (gx - 5, 13)}
    gb, gtext = P.gate_board()
    table = [  # name, tiles w, tiles h, part
        ('crane', jib, 4, P.crane(0, jib)), ('container', 5, 2, P.container()), ('pallets', 2, 2, P.pallets()),
        ('skip', 3, 2, P.skip()), ('excavator', 6, 3, P.excavator()), ('hole', 3, 3, P.hole()),
        ('mixer', 3, 3, P.mixer(0)), ('picnic', 3, 2, P.picnic()), ('toilet', 3, 3, P.toilet()),
        ('coffee', 2, 2, (P.coffee(), [])), ('generator', 2, 3, P.generator(True)),
        ('gateboard', 4, 2, (gb, gtext)), ('crate', 2, 1, P.crate()), ('puddle', 2, 1, P.puddle()),
    ]
    placed = {}
    for (nm, w, h, part) in table:
        pos = scan(anchors[nm], w, h)
        if pos:
            block(pos[0], pos[1], w, h)
            placed[nm] = (pos[0], pos[1], w, h, part)
        else:
            lm[nm] = 'no free rectangle'
    clusters = {}
    for nm, v in placed.items():
        px, py, w, h, part = v
        img, tx_ = part
        # bottom aligned in its box
        paste(img, px, py, 0, max(0, h * T - img.height))
        for (a, b, c, e, t, col) in tx_:
            texts.append((px * T + a, py * T + max(0, h * T - img.height) + b + e / 2 - SMALL_H / 2, c, SMALL_H, t, col, 'small'))
    # props gather round the clusters (never on a path or a landmark)
    for cl, names in CLUSTERS.items():
        got = [n for n in names if n in placed]
        for n in got:
            px, py, w, h, _ = placed[n]
            tiles = sorted(((max(abs(i - (px + w / 2)), abs(j - (py + h / 2))), j, i)
                            for j in range(py - 3, py + h + 3) for i in range(px - 3, px + w + 3)
                            if free(i, j, 1, 1)))
            kinds = CLUSTER_PROPS[cl]
            put = 0
            for (_, j, i) in tiles:
                # one prop per landmark, standing against it (the same rule as placeBuild in main.js)
                if put >= 1 or _ > max(w, h) / 2 + 1 or not free(i - 1, j, 3, 1):
                    continue
                kind = kinds[(len(clusters.get(cl, [])) + put) % len(kinds)]
                block(i, j, 1, 1)
                paste(P.prop(kind), i, j)
                clusters.setdefault(cl, []).append(kind)
                put += 1
        clusters[cl] = got + clusters.get(cl, [])
    # floodlights at the plan corners, off by day
    for (fx, fy) in ((c_x0 - 2, min(c[4] for c in cabins) - 1), (c_x1 + 1, min(c[4] for c in cabins) - 1),
                     (c_x0 - 2, main_row), (c_x1 + 1, main_row)):
        if free(fx, fy, 1, 2):
            block(fx, fy, 1, 2)
            if night:
                im.alpha_composite(P.pool(), (fx * T + 8 - 40, fy * T + 32 - 24))
                pools += 1
                images += 1
            paste(P.pole(night), fx, fy)
    # pigeon on a fence post
    paste(P.pigeon()[0], wt // 3, 0, 1, 0)
    for nm in ('gate', 'crane', 'generator', 'container', 'mixer', 'toilet', 'skip', 'hole', 'picnic',
               'excavator', 'pallets', 'puddle', 'crate'):
        if nm == 'gate' or nm in placed:
            lm[nm] = ''
    lm['floodlights'] = ''
    lm['pigeon'] = ''
    # cabins, desks, workers
    cab_out, marks_pos = [], []
    for (cname, size, desks, cx, cy, cw, ch, pairs) in cabins:
        items = [P.win, P.board, P.drawings, P.clock, P.aid, P.hooks, P.shelf, P.win] if pairs == 2 else \
                [P.win, P.board, P.clock, P.hooks]
        names = ['window', 'site board', 'drawings', 'clock', 'first aid box', 'coat rack', 'shelf', 'window'] \
            if pairs == 2 else ['window', 'site board', 'clock', 'coat rack']
        cab, floor, door, brd = A.cabin(cw, ch, items, night)
        ox, oy = cx * T, cy * T
        if night:
            im.alpha_composite(P.glow_door(), (ox + door - 8, oy + ch * T))
            door_glows += 1
            images += 1
        im.alpha_composite(cab, (ox, oy))
        images += 1
        dd = ImageDraw.Draw(im)
        nneeds = sum(1 for dk in desks if dk[2] == 'needs you')
        board = '%s, %d desks%s' % (cname, len(desks), (', %d needs you' % nneeds) if nneeds else '')
        texts.append((ox + brd[0] + 3, oy + brd[1] + 3, brd[2] - 6, BOARD_H, board, A.hexc('2a1e10'), 'board'))
        texts.append((ox + brd[0] + 3, oy + brd[1] + 3 + BOARD_H, brd[2] - 6, SMALL_H, DEMO, A.hexc('6a4a28'), 'small'))
        fy = (ch - 1) * T
        sy0 = oy + (1 + A.WALL_T) * T
        slots = [(32 + p * 128 + k * 48, sy0 - oy) for p in range(pairs) for k in range(2)]
        # plants and a cabinet on the floor edge (F2: no loose printer, the rack hangs on the back wall)
        if pairs == 1:
            im.alpha_composite(A.plant(30), (ox + 17, oy + fy - 30))
            im.alpha_composite(A.cabinet(), (ox + 128, oy + fy - 30))
        else:
            im.alpha_composite(A.plant(30), (ox + 17, oy + fy - 30))
            im.alpha_composite(A.plant(30), (ox + 129, oy + fy - 30))
            im.alpha_composite(A.cabinet(), (ox + 144, oy + fy - 30))
        images += 3
        cdesks = []
        for i, (plate, agent, state, mins, addr) in enumerate(desks):
            sx, sy = ox + slots[i][0], oy + slots[i][1]
            lk = A.look(addr)
            if agent:
                im.alpha_composite(A.chair(22), (sx + 9, sy + 6))
            mk, hat_on_chair = '', False
            if agent:
                if state == 'working':
                    im.alpha_composite(A.worker(lk, 'sit', i % 2), (sx + 12, sy + 2))
                elif state == 'idle':
                    im.alpha_composite(A.worker(lk, 'mug'), (sx + 12, sy + 1))
                else:
                    im.alpha_composite(A.worker(lk, 'wave' if state == 'needs you' else 'done', i % 2), (sx + 31, sy + 15))
                images += 1
            else:
                hat_on_chair = True
            lit = (i % 2) if state == 'working' else None
            im.alpha_composite(A.desk(), (sx + 2, sy + 18))
            im.alpha_composite(A.monitor(lit), (sx + 4, sy + 10))
            if not agent:
                im.alpha_composite(A.chair_empty(22), (sx + 26, sy + 14))
            dd.rectangle([sx + 16, sy + 22, sx + 27, sy + 24], fill=A.hexc('3a424e'), outline=A.INK)
            images += 3
            if state == 'needs you':
                mk = 'bubble'
                marks_pos.append((A.mark('bubble'), sx + 31, sy - 1))
            elif state == 'done':
                mk = 'tick'
                marks_pos.append((A.mark('tick'), sx + 31, sy - 1))
            elif state == 'idle' and mins >= 60:
                mk = 'zzz'
                marks_pos.append((A.mark('zzz'), sx + 12, sy - 14))
            elif state == 'idle' and mins >= 10:
                mk = 'mug2'
                marks_pos.append((A.mark('mug2'), sx + 30, sy + 4))
            if mk:
                images += 1
            # plate and state word under the desk, in Herdr's four colours
            dd.rectangle([sx + 1, sy + 36, sx + 46, sy + 47], fill=A.hexc('0e1624'), outline=A.hexc('2a3850'))
            word = STATE[state][0] if agent else 'no agent'
            if agent and mins and state in ('needs you', 'idle'):
                word += ' %d min' % mins
            col = rgb(STATE[state][1]) if agent else rgb(MUTED)
            texts.append((sx + 2, sy + 36, 44, SMALL_H, plate, rgb(MUTED), 'small'))
            texts.append((sx + 2, sy + 42, 44, SMALL_H, word, col, 'small'))
            cdesks.append({'plate': plate, 'state': state, 'agent': agent, 'mark': mk, 'hat_on_chair': hat_on_chair,
                           'monitor_off': lit is None, 'chair_pushed': not agent})
        cab_out.append({'name': cname, 'size': size, 'board': board, 'desks': cdesks, 'wall_things': names,
                        'demo_line': True, 'door': True, 'door_gap': True, 'door_leaf': 'standing',
                        'mat': True, 'step': True})
    # No.Far rolls on the main path between the first two cabins and says a line
    nx = gx + 3 if layout == 'two' else cabins[0][3] + cabins[0][5]
    im.alpha_composite(P.nofar(0), (nx * T - 1, main_row * T - 8))
    images += 1
    bub = Image.new('RGBA', (66, 12), A.WHITE)
    ImageDraw.Draw(bub).rectangle([0, 0, 65, 11], outline=A.INK)
    im.alpha_composite(bub, (nx * T - 24, main_row * T - 22))
    texts.append((nx * T - 22, main_row * T - 21, 62, SMALL_H, 'mind the cones', A.INK, 'small'))
    images += 1
    for (part, mx, my) in marks_pos:
        im.alpha_composite(part, (mx, my))
    big = im.resize((wl * s, hl * s), Image.NEAREST).crop((0, 0, W, H))
    put_text(texts, big, s)
    out = '%s/2026-12-06_site_place_mock_%d%s.png' % (OUT_DIR, W, '_night' if night else '')
    big.convert('RGB').save(out, optimize=True)
    return {'W': W, 'H': H, 'scale': s, 'layout': layout, 'worker_px': 22 * s, 'zone_w': zw, 'zone_h': zh,
            'file': out, 'cabins': cab_out, 'clusters': clusters,
            'landmarks': [{'name': n, 'placed': lm.get(n, 'x') == '', 'why': lm.get(n, 'not placed')}
                          for n in LANDMARKS], 'images': images, 'nofar': True, 'text_classes': ['board', 'small'],
            'wall_tiles': A.WALL_T, 'cabin_tiles': A.CABIN_T, 'plant_tiles': 2,
            'gate': {'posts': 2, 'leaf': 'open'}, 'floor_loose': [], 'night': night, 'pools': pools,
            'door_glows': door_glows}


def main():
    mocks = [compose(w, h, z, 'mock') for (w, h, z) in MOCKS]
    nm = compose(3440, 1392, (2900, 1220), 'mock', True)
    man = {'tile': T, 'source': 'build_place_site.py (own drawings, no pack)', 'mocks': mocks,
           'night': {'file': nm['file'], 'W': nm['W'], 'H': nm['H'], 'pools': nm['pools'],
                     'door_glows': nm['door_glows'], 'ground': 'blue-brown', 'poles': 'on'}}
    with open(os.path.join(HERE, 'place_mock_manifest.json'), 'w', encoding='ascii', newline='') as f:
        f.write(json.dumps(man, indent=1) + chr(10))
    for m in mocks + [nm]:
        print(m['file'], 'scale', m['scale'], m['layout'], 'images', m['images'],
              'dropped', [l['name'] for l in m['landmarks'] if not l['placed']])


if __name__ == '__main__':
    main()

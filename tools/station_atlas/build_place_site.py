# Composes the two mock pictures of the site place (run SE, turn SE.2, E2) and writes the manifest
# of what is on them. Run from this folder:
#   python build_place_site.py
# Writes the mocks into the hub assets folder and place_mock_manifest.json next to this script.
# The site is a building site seen from above on a 16 px tile grid, drawn at one whole-number scale:
# a yard with a fence and a gate, three cabins (back wall, windows, floor, door, name board), desks
# with workers, and landmarks placed by rule. A demo cast fills it: three cabins, eight desks, every
# state. No pack is used (SE.1 found none on disk), all parts are drawn in place_art.py and
# place_things.py for ZND, CC0. Needs Pillow. LF, pure ASCII.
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

# the demo cast: name, size, desks (plate, agent, state, minutes, address number)
CAST = [
    ('burnmon', 'C4', [('Claude Code', True, 'working', 0, 1), ('Codex', True, 'working', 0, 2),
                       ('Copilot CLI', True, 'needs you', 4, 3), ('Claude Code 2', True, 'done', 0, 4)]),
    ('groundwork', 'C2', [('Claude Code', True, 'idle', 14, 5), ('Hermes', True, 'idle', 75, 6)]),
    ('website', 'C2', [('pwsh', False, '', 0, 7), ('Claude Code', True, 'needs you', 1, 0)]),
]
SIZES = {'C2': (10, 9, 1), 'C4': (17, 9, 2)}   # tiles wide, tall, pairs of desks
LANDMARKS = ['gate', 'crane', 'generator', 'container', 'mixer', 'toilet', 'skip', 'hole', 'picnic',
             'excavator', 'pallets', 'floodlights', 'puddle', 'pigeon', 'crate']


def rgb(s, a=255):
    return A.hexc(s[1:], a)


def font(size, bold=False):
    for f in (('arialbd.ttf' if bold else 'arial.ttf'), 'segoeui.ttf'):
        try:
            return ImageFont.truetype('C:/Windows/Fonts/' + f, size)
        except OSError:
            pass
    return ImageFont.load_default(size)


def pick_scale(zone_w, zone_h):
    # the largest whole scale (1 to 6) at which the plan, with its yard margins, fits the zone
    plan_w, plan_h = 49, 20
    for s in range(6, 0, -1):
        if plan_w * T * s <= zone_w and plan_h * T * s <= zone_h:
            return s
    return 1


def ground(w, h, rnd):
    im = Image.new('RGBA', (w, h), A.hexc('9a8462'))
    d = ImageDraw.Draw(im)
    for _ in range(w * h // 900):
        x, y = rnd.randrange(w), rnd.randrange(h)
        r = rnd.randrange(14, 40)
        d.ellipse([x - r, y - r // 2, x + r, y + r // 2], fill=A.hexc(rnd.choice(['93805f', '8a7656', 'a48e6a'])))
    for _ in range(w * h // 14):
        d.point((rnd.randrange(w), rnd.randrange(h)), fill=A.hexc(rnd.choice(['b8a47c', '7a6648', 'c4b088', '6a583c', '8a7a60'])))
    return im


def plank(d, tx, ty, vertical):
    x, y = tx * T, ty * T
    d.rectangle([x, y, x + T - 1, y + T - 1], fill=A.hexc('a47c4c'))
    for k in range(0, T, 4):
        if vertical:
            d.line([(x + k, y), (x + k, y + T - 1)], fill=A.hexc('6a4a28'))
            d.point((x + k + 2, y + 3), fill=A.hexc('48301a'))
        else:
            d.line([(x, y + k), (x + T - 1, y + k)], fill=A.hexc('6a4a28'))
            d.point((x + 3, y + k + 2), fill=A.hexc('48301a'))
    d.line([(x, y), (x, y + T - 1)] if not vertical else [(x, y), (x + T - 1, y)], fill=A.hexc('c49c68'))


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
            x, y = tx * T, ty * T
            d.rectangle([x, y, x + 2, y + T - 1], fill=A.hexc('4c7a40'))
            d.rectangle([x + 3, y, x + 4, y + T - 1], fill=wood_d)
            d.rectangle([x + 9, y, x + 10, y + T - 1], fill=wood_d)
            for k in range(1, T, 4):
                d.rectangle([x + 1, y + k, x + 13, y + k + 2], fill=wood, outline=wood_d)
    for tx in (gate[0] - 1, gate[1]):
        d.rectangle([tx * T + 4, (ht - 1) * T - 6, tx * T + 11, (ht - 1) * T + 15], fill=A.WOOD_D, outline=A.INK)
    gx0 = gate[0] * T
    d.line([(gx0, (ht - 1) * T + 4), (gx0 + 18, (ht - 1) * T - 10)], fill=A.hexc('f0d020'), width=3)


def put_text(texts, im, s):
    d = ImageDraw.Draw(im)
    for (x, y, w, h, txt, col, bold) in texts:
        size = max(8, int(h * s * 0.92))
        f = font(size, bold)
        while size > 7 and d.textlength(txt, font=f) > w * s - 2:
            size -= 1
            f = font(size, bold)
        d.text(((x + w / 2) * s, (y + h / 2) * s), txt, font=f, fill=col, anchor='mm')


def compose(W, H, zone, name):
    s = pick_scale(*(zone or (W, H)))
    rnd = random.Random(12)
    wl, hl = math.ceil(W / s), math.ceil(H / s)
    wt, ht = wl // T, hl // T
    zw, zh = (zone or (W, H))
    zx0 = int((W - zw) / 2 / (T * s))
    zy0 = int((H - zh) / 2 / (T * s))
    ztw, zth = int(zw / (T * s)), int(zh / (T * s))
    plan_x0 = zx0 + (ztw - 49) // 2
    cy = zy0 + (zth - 20) // 2 + 5           # cabin top row
    main_row = cy + 10
    im = ground(wl, hl, rnd)
    d = ImageDraw.Draw(im)
    texts, occ, images, lm = [], set(), 0, {}
    images += math.ceil(wl * s / 1024) * math.ceil(hl * s / 1024)

    def block(x, y, w, h):
        for i in range(x, x + w):
            for j in range(y, y + h):
                occ.add((i, j))

    for tx in range(wt):
        block(tx, 0, 1, 1)
        block(tx, ht - 1, 1, 1)
    for ty in range(ht):
        block(0, ty, 1, 1)
        block(wt - 1, ty, 1, 1)
    # cabin boxes
    cabins, x = [], plan_x0 + 3
    for (cname, size, desks) in CAST:
        cw, ch, pairs = SIZES[size]
        cabins.append((cname, size, desks, x, cw, ch, pairs))
        block(x - 1, cy - 1, cw + 2, ch + 1)
        x += cw + 3
    c_end = cabins[-1][3] + cabins[-1][4]
    # paths: door steps, the main path, gaps between cabins, the gate path
    gx = wt // 2
    paths = []
    for (cname, size, desks, cx, cw, ch, pairs) in cabins:
        dtx = cx + ((cw * T // 2) // T) - 1
        for k in (0, 1):
            paths.append((dtx + k, cy + ch, True))
        paths.append((dtx, main_row, False))
        paths.append((dtx + 1, main_row, False))
    for tx in range(cabins[0][3] + 4, c_end - 3):
        paths.append((tx, main_row, False))
    for tx in range(min(gx, cabins[0][3] + 4), max(gx, c_end - 3) + 1):
        paths.append((tx, main_row, False))
    for ty in range(main_row, ht - 1):
        paths.append((gx, ty, True))
    for i in range(len(cabins) - 1):
        gxx = cabins[i][3] + cabins[i][4] + 1
        for ty in range(cy, main_row):
            paths.append((gxx, ty, True))
    for (tx, ty, v) in paths:
        plank(d, tx, ty, v)
        occ.add((tx, ty))
    images += math.ceil(len(set(paths)) / 8)
    # tyre tracks across the bottom band and down the right band
    for k in (0, 1):
        for xx in range(gx * T + 40, (wt - 2) * T, 6):
            d.line([(xx, (main_row + 3) * T + 4 + k * 9), (xx + 3, (main_row + 3) * T + 4 + k * 9)], fill=A.hexc('6a583c'))
        for yy in range((cy - 2) * T, (main_row + 6) * T, 6):
            d.line([((wt - 3) * T + 4 + k * 9, yy), ((wt - 3) * T + 4 + k * 9, yy + 3)], fill=A.hexc('6a583c'))
    gate = (gx - 2, gx + 2)
    fence(d, wt, ht, gate)
    images += math.ceil((2 * wt + 2 * ht) / 8)

    def paste(part, tx, ty, ox=0, oy=0):
        nonlocal images
        im.alpha_composite(part, (tx * T + ox, ty * T + oy))
        images += 1

    def free(x, y, w, h):
        return all((i, j) not in occ for i in range(x, x + w) for j in range(y, y + h))

    def scan(band, anchor, w, h):
        bx0, by0, bx1, by1 = band
        cands = sorted(((abs(i - anchor[0]) + abs(j - anchor[1]), j, i) for j in range(by0, by1 - h + 1)
                        for i in range(bx0, bx1 - w + 1)))
        for (_, j, i) in cands:
            if free(i, j, w, h):
                return i, j
        return None

    top = (1, 1, wt - 1, cy - 1)
    left = (1, cy - 1, cabins[0][3] - 1, main_row + 2)
    right = (c_end + 2, cy - 1, wt - 1, main_row + 2)
    bottom = (1, main_row + 2, wt - 1, ht - 1)
    # gate board stands left of the gate, on the two rows above the fence
    gbx, gby = gx - 6, ht - 3
    placed = {'gate': (gbx, gby, 4, 2)}
    block(gbx, gby, 4, 2)
    table = [  # name, w, h, band, anchor, part
        ('crane', 12, 2, top, (1, 1), P.crane(0)),
        ('generator', 2, 3, bottom, (gx - 12, ht - 5), P.generator(True)),
        ('container', 5, 2, top, (wt - 14, 1), P.container()),
        ('mixer', 3, 3, top, (wt - 8, 1), P.mixer(0)),
        ('toilet', 3, 2, right, (wt - 5, cy), P.toilet()),
        ('skip', 3, 2, left, (1, cy + 4), P.skip()),
        ('hole', 3, 3, right, (wt - 5, cy + 4), P.hole()),
        ('picnic', 3, 2, bottom, (gx + 4, ht - 4), P.picnic()),
        ('excavator', 4, 3, right, (wt - 6, cy + 8), P.excavator()),
        ('pallets', 2, 2, left, (1, cy + 8), P.pallets()),
        ('puddle', 2, 1, bottom, (gx - 5, main_row + 3), P.puddle()),
        ('crate', 2, 1, bottom, (gx + 2, ht - 3), P.crate()),
    ]
    for (nm, w, h, band, anchor, part) in table:
        pos = scan(band, anchor, w, h)
        if pos:
            block(pos[0], pos[1], w, h)
            placed[nm] = (pos[0], pos[1], w, h, part)
        else:
            lm[nm] = 'no free rectangle in its band'
    gb, gtext = P.gate_board()
    paste(gb, gbx, gby)
    texts += [(gbx * T + a, gby * T + b, c, e, t, col, True) for (a, b, c, e, t, col) in gtext]
    for nm, v in placed.items():
        if nm == 'gate':
            continue
        px, py, w, h, part = v
        img, tx_ = part
        paste(img, px, py)
        texts += [(px * T + a, py * T + b, c, e, t, col, True) for (a, b, c, e, t, col) in tx_]
    # floodlights at the four plan corners, off by day
    for (fx, fy) in ((cabins[0][3] - 2, cy - 2), (c_end + 1, cy - 2), (cabins[0][3] - 2, main_row - 1), (c_end + 1, main_row - 1)):
        block(fx, fy, 1, 2)
        paste(P.pole(False), fx, fy)
    # small things in the free yard tiles, placed by a seeded pick (props never touch a path or a landmark)
    kinds = ['barrel', 'cones', 'sandbags', 'planks', 'wheelbarrow', 'bricks']
    for n in range(46):
        tx, ty = rnd.randrange(2, wt - 2), rnd.randrange(2, ht - 2)
        if free(tx, ty, 1, 1) and free(tx - 1, ty, 3, 1):
            block(tx, ty, 1, 1)
            paste(P.prop(kinds[n % 6]), tx, ty)
    # pigeon on a fence post
    pg = (wt // 3) * 1
    paste(P.pigeon()[0], pg, 0, 3, 0)
    for nm in ('gate', 'crane', 'generator', 'container', 'mixer', 'toilet', 'skip', 'hole', 'picnic',
               'excavator', 'pallets', 'puddle', 'crate'):
        if nm in placed:
            lm[nm] = ''
    lm['floodlights'] = ''
    lm['pigeon'] = ''
    # cabins, desks, workers
    cab_out, marks_pos = [], []
    floorwork = ['window', 'site board', 'drawings', 'clock', 'first aid box', 'hooks', 'shelf', 'window']
    for (cname, size, desks, cx, cw, ch, pairs) in cabins:
        items = [P.win, P.board, P.drawings, P.clock, P.aid, P.hooks, P.shelf, P.win] if pairs == 2 else \
                [P.win, P.board, P.clock, P.hooks]
        names = floorwork if pairs == 2 else ['window', 'site board', 'clock', 'hooks']
        cab, floor, door = A.cabin(cw, ch, None, items)
        ox, oy = cx * T, cy * T
        im.alpha_composite(cab, (ox, oy))
        images += 1
        dd = ImageDraw.Draw(im)
        fy = (ch - 1) * T
        dd.rectangle([ox + 20, oy + fy, ox + cw * T - 21, oy + fy + 10], fill=A.hexc('6a4a28'), outline=A.WOOD_D)
        dd.rectangle([ox + 22, oy + fy + 2, ox + cw * T - 23, oy + fy + 8], fill=A.hexc('c49c68'))
        nneeds = sum(1 for dk in desks if dk[2] == 'needs you')
        board = '%s, %d desks%s' % (cname, len(desks), (', %d needs you' % nneeds) if nneeds else '')
        texts.append((ox + 22, oy + fy + 1, cw * T - 44, 9, board, A.hexc('2a1e10'), True))
        # plant by the door and a side table with the coffee machine
        pl = A.plant(22)
        im.alpha_composite(pl, (ox + door - 18, oy + fy - 24))
        cf = P.coffee()
        im.alpha_composite(cf, (ox + cw * T - 16 - 26, oy + fy - 26))
        images += 2
        slots = []
        for p in range(pairs):
            for k in range(2):
                slots.append((16 + 16 + p * 112 + k * 48, 3 * T))
        cdesks = []
        for i, (plate, agent, state, mins, addr) in enumerate(desks):
            sx, sy = ox + slots[i][0], oy + slots[i][1]
            lk = A.look(addr)
            standing = state in ('needs you', 'done')
            im.alpha_composite(A.chair(18), (sx + 11, sy + 4))
            mk = ''
            if agent:
                if state == 'working':
                    im.alpha_composite(A.worker(lk, 'sit', i % 2), (sx + 12, sy + 2))
                elif state == 'idle':
                    im.alpha_composite(A.worker(lk, 'mug'), (sx + 12, sy + 1))
                else:
                    im.alpha_composite(A.worker(lk, 'wave' if state == 'needs you' else 'done', i % 2), (sx + 31, sy + 15))
                images += 1
            else:
                im.alpha_composite(A.hat_item(), (sx + 16, sy + 9))
            lit = (i % 2) if state == 'working' else None
            im.alpha_composite(A.desk(), (sx + 2, sy + 18))
            im.alpha_composite(A.monitor(lit), (sx + 4, sy + 10))
            dd.rectangle([sx + 16, sy + 22, sx + 27, sy + 24], fill=A.hexc('3a424e'), outline=A.INK)
            images += 2
            if state == 'needs you':
                mk = 'bubble'
                marks_pos.append((A.mark('bubble'), sx + 31, sy + 2))
            elif state == 'done':
                mk = 'tick'
                marks_pos.append((A.mark('tick'), sx + 31, sy + 2))
            elif state == 'idle' and mins >= 60:
                mk = 'zzz'
                marks_pos.append((A.mark('zzz'), sx + 22, sy - 10))
            elif state == 'idle' and mins >= 10:
                mk = 'mug2'
                marks_pos.append((A.mark('mug2'), sx + 22, sy + 8))
            if mk:
                images += 1
            # plate and state word under the desk, in Herdr's four colours
            dd.rectangle([sx + 1, sy + 36, sx + 46, sy + 47], fill=A.hexc('0e1624'), outline=A.hexc('2a3850'))
            word = STATE[state][0] if agent else 'no agent'
            if agent and mins and state in ('needs you', 'idle'):
                word += ' %d min' % mins
            col = rgb(STATE[state][1]) if agent else rgb(MUTED)
            texts.append((sx + 2, sy + 37, 44, 5, plate, rgb(MUTED), False))
            texts.append((sx + 2, sy + 42, 44, 5, word, col, True))
            cdesks.append({'plate': plate, 'state': state, 'agent': agent, 'mark': mk})
        cab_out.append({'name': cname, 'size': size, 'board': board, 'desks': cdesks, 'wall_things': names})
    # No.Far rolls on the main path between the first two cabins
    nx = cabins[0][3] + cabins[0][4] + 1
    im.alpha_composite(P.nofar(0), (nx * T - 1, main_row * T - 8))
    images += 1
    for (part, mx, my) in marks_pos:
        im.alpha_composite(part, (mx, my))
    big = im.resize((wl * s, hl * s), Image.NEAREST).crop((0, 0, W, H))
    put_text(texts, big, s)
    out = '%s/2026-12-06_site_place_mock_%d.png' % (OUT_DIR, W)
    big.convert('RGB').save(out, optimize=True)
    return {'W': W, 'H': H, 'scale': s, 'worker_px': 22 * s, 'zone_w': zw, 'zone_h': zh, 'file': out,
            'cabins': cab_out, 'landmarks': [{'name': n, 'placed': lm.get(n, 'x') == '', 'why': lm.get(n, 'not placed')}
                                           for n in LANDMARKS], 'images': images, 'nofar': True,
            'wall_tiles': 2, 'plant_tiles': 2}


def main():
    mocks = [compose(w, h, z, 'mock') for (w, h, z) in MOCKS]
    man = {'tile': T, 'source': 'build_place_site.py (own drawings, no pack)', 'mocks': mocks}
    with open(os.path.join(HERE, 'place_mock_manifest.json'), 'w', encoding='ascii', newline='') as f:
        f.write(json.dumps(man, indent=1) + chr(10))
    for m in mocks:
        print(m['file'], 'scale', m['scale'], 'images', m['images'],
              'dropped', [l['name'] for l in m['landmarks'] if not l['placed']])


main()

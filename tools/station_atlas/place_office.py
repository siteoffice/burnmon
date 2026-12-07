# The office place (night run NR, turn NR.08, step P.1, brief 5.1). Composes the three mock pictures of the
# office with the demo cast (three rooms, eight desks, every state) and writes the manifest of what is on
# them. Run from this folder:
#   python -B place_office.py
# Writes 2026-12-06_office_mock_1920.png, ..._3440.png and ..._3440_night.png into the hub assets folder
# and office_mock_manifest.json next to this script. The drawings are in place_office_art.py (own
# drawings, no pack, nothing downloaded); the shared code is place_lib.py (tile size, scales) and the text
# setter of build_place_site.py. The kit and place.json of the office follow in step P.3.
# Needs Pillow. LF, pure ASCII.
import json, math, os, random
from PIL import Image, ImageDraw
import place_lib as L
import place_art as A
import place_things as PT
import place_office_art as O
import build_place_site as B
import place_office_more as M
import place_office_kit as K

T = L.T
PICS, RD = K.room_pictures()
HERE = os.path.dirname(os.path.abspath(__file__))
OUT_DIR = B.OUT_DIR
MOCKS = [(1920, 1080, None, False), (3440, 1392, (2900, 1220), False), (3440, 1392, (2900, 1220), True)]
CAST = [
    ('burnmon', 'R4', [('Claude Code', True, 'working', 0, 1), ('Codex', True, 'working', 0, 2),
                       ('Copilot CLI', True, 'needs you', 4, 3), ('Claude Code 2', True, 'done', 0, 4)]),
    ('groundwork', 'R2', [('Claude Code', True, 'idle', 14, 5), ('Hermes', True, 'idle', 75, 6)]),
    ('website', 'R2', [('pwsh', False, '', 0, 7), ('Claude Code', True, 'needs you', 1, 0)]),
]
SIZES = {'R2': (10, O.ROOM_T, 1), 'R4': (17, O.ROOM_T, 2)}
ITEMS = {'R2': ['whiteboard', 'sticky notes', 'clock', 'coats'],
         'R4': ['whiteboard', 'sticky notes', 'clock', 'coats', 'binders', 'poster']}
PERSONAL = ['duck', 'cactus', 'frame']
PLAN_W, PLAN_H = 43, 20
LIFT_SIGN = 'back in 5 min (since HH:MM)'
SMALL_H, BOARD_H = B.SMALL_H, B.BOARD_H
TINT_DESK = ((0.42, 0.46, 0.62), (6, 10, 24))
TINT_WORKER = ((0.72, 0.74, 0.86), (0, 0, 8))
LANDMARKS = ['coffee corner', 'printer', 'water cooler', 'meeting room', 'server cupboard', 'table tennis',
             'kanban wall', 'legacy plants', 'lost property', 'force push counter', 'vending machine',
             'reception desk']


def pick_scale(zw, zh):
    # the largest whole scale (1 to 6) at which the plan fits the zone
    for s in range(6, 0, -1):
        if PLAN_W * T * s <= zw and PLAN_H * T * s <= zh:
            return s
    return 1


def compose(W, H, zone, night):
    s = pick_scale(*(zone or (W, H)))
    rnd = random.Random(21)
    wl, hl = math.ceil(W / s), math.ceil(H / s)
    wt, ht = wl // T, hl // T
    zw, zh = (zone or (W, H))
    im = O.carpet((wt + 1) * T, (ht + 1) * T, rnd)
    if night:
        im = O.night_tint(im)
    d = ImageDraw.Draw(im)
    texts, signs, images = [], [], 0
    occ = set()
    images += math.ceil(wl * s / 1024) * math.ceil(hl * s / 1024)

    def put(img, x, y, tint=None):
        # tint: None draws as it is, 'full' is the night ground tint, or a (factor, add) pair
        nonlocal images
        if night and tint:
            img = O.night_tint(img) if tint == 'full' else O.night_tint(img, *tint)
        im.alpha_composite(img, (x, y))
        images += 1

    def block(x, y, w, h):
        for i in range(x, x + w):
            for j in range(y, y + h):
                occ.add((i, j))

    def free(x, y, w, h):
        return all((i, j) not in occ for i in range(x, x + w) for j in range(y, y + h))

    def scan(anchor, w, h):
        cands = sorted(((abs(i - anchor[0]) + abs(j - anchor[1]), j, i) for j in range(3, ht - 3 - h + 1)
                        for i in range(1, wt - 1 - w + 1)))
        for (_, j, i) in cands:
            if free(i, j, w, h):
                return i, j
        return None

    def sign_text(px, py, part_h, t, w, h, col):
        a, b = 0, 0
        return None

    # edges: the outer wall with windows and the skyline at the top, side walls, the wall with the lift
    band = M.wall_top(night, wt)
    im.alpha_composite(band, (0, 0))
    images += 2
    for x0 in (0, (wt - 1) * T):
        d.rectangle([x0, 3 * T, x0 + T - 1, (ht - 2) * T - 1], fill=A.hexc('3e4658' if not night else '1c2230'))
        d.line([(x0 + (T - 1 if x0 == 0 else 0), 3 * T), (x0 + (T - 1 if x0 == 0 else 0), (ht - 2) * T)], fill=A.hexc('7e8ba0' if not night else '2c3448'))
    d.rectangle([0, (ht - 2) * T, wt * T - 1, ht * T - 1], fill=A.hexc('5a6478' if not night else '1c2230'))
    d.line([(0, (ht - 2) * T), (wt * T - 1, (ht - 2) * T)], fill=A.hexc('98a4b8' if not night else '2c3448'))
    images += 3
    for tx in range(wt):
        for ty in (0, 1, 2, ht - 2, ht - 1):
            block(tx, ty, 1, 1)
    for ty in range(ht):
        block(0, ty, 1, 1)
        block(wt - 1, ty, 1, 1)
    cx0 = (wt - 41) // 2
    cx1 = cx0 + 41
    cy = 8 + max(0, (ht - 29) // 2)
    main_row = cy + A.CABIN_T if False else cy + O.ROOM_T
    xs = [cx0, cx0 + 19, cx0 + 31]
    rooms = []
    for (rname, size, desks), x in zip(CAST, xs):
        cw, ch, pairs = SIZES[size]
        rooms.append((rname, size, desks, x, cy, cw, ch, pairs))
        block(x - 1, cy - 1, cw + 2, ch + 1)
    doors = [r[3] + (r[5] * T // 2 // T) - 1 for r in rooms]
    gx = wt // 2
    # corridor: the main row, the gaps between rooms, the way to the lift; pale boards where people walk
    paths = set()
    for row in (main_row, main_row + 1):
        for tx in range(min(doors[0], gx), max(doors[-1] + 1, gx + 1) + 1):
            paths.add((tx, row, False))
    for i in range(len(rooms) - 1):
        gxx = rooms[i][3] + rooms[i][5]
        for ty in range(cy + 1, main_row):
            paths.add((gxx, ty, True))
            paths.add((gxx + 1, ty, True))
    for ty in range(main_row + 2, ht - 2):
        paths.add((gx, ty, True))
        paths.add((gx + 1, ty, True))
    for (tx, ty, v) in sorted(paths):
        worn = v and tx in (gx, gx + 1) or (not v and any(abs(tx - dd) <= 1 for dd in doors))
        t_img = O.laminate(v, worn)
        if night:
            t_img = O.night_tint(t_img)
        im.paste(t_img, (tx * T, ty * T))
        occ.add((tx, ty))
    images += math.ceil(len(paths) / 8)
    # the lift in the bottom wall, doors open because agents work; the mat in front of it
    put(O.lift('open'), (gx - 4) * T, (ht - 2) * T, None)
    if night:
        put(M.lift_spill(), (gx - 4) * T, (ht - 4) * T)
    put(O.lift_mat(), (gx - 4) * T, (ht - 2) * T - 6, 'full')
    block(gx - 4, ht - 3, 8, 1)
    # landmarks
    anchors = {
        'coffee corner': (cx0, 3), 'printer': (cx0 + 7, 3), 'water cooler': (cx0 + 12, 3),
        'kanban wall': (cx0 + 15, 3), 'server cupboard': (cx1 - 10, 3), 'vending machine': (cx1 - 5, 3),
        'meeting room': (cx0 - 9, cy + 2), 'table tennis': (cx1 + 3, cy + 3), 'legacy plants': (cx0 + 2, ht - 6),
        'lost property': (cx0 + 9, ht - 5), 'reception desk': (gx + 6, ht - 5),
        'sofa corner': (cx0 - 8, cy + 9), 'low drawers': (gx + 4, 3), 'low drawers two': (cx1 + 2, cy + 8),
        'column left': (gx - 12, cy - 3), 'column right': (gx + 12, cy - 3), 'ficus one': (cx0 - 4, cy - 3),
        'ficus two': (cx1 + 4, cy - 3), 'fern one': (cx1 - 2, ht - 5), 'fern two': (cx0 - 6, ht - 5),
    }
    table = [('coffee corner', 8, 4, O.coffee_corner(1)), ('printer', 4, 2, O.printer()),
             ('water cooler', 1, 2, O.water_cooler(1)), ('kanban wall', 6, 4, O.kanban_wall()),
             ('server cupboard', 4, 3, O.server_cupboard(1)), ('vending machine', 2, 3, O.vending_machine()),
             ('meeting room', 7, 5, O.meeting_room()), ('table tennis', 5, 3, O.table_tennis()),
             ('legacy plants', 4, 2, O.legacy_plants()), ('lost property', 3, 2, O.lost_property()),
             ('reception desk', 5, 2, O.reception_desk()),
             ('sofa corner', 5, 3, M.sofa_corner()), ('low drawers', 6, 2, M.low_cabinets()),
             ('low drawers two', 6, 2, M.low_cabinets()), ('column left', 1, 3, M.column()),
             ('column right', 1, 3, M.column()), ('ficus one', 2, 3, M.ficus()), ('ficus two', 2, 3, M.ficus()),
             ('fern one', 2, 2, M.fern()), ('fern two', 2, 2, M.fern())]
    FLOOR = ['sofa corner', 'low drawers', 'low drawers two', 'column left', 'column right', 'ficus one', 'ficus two',
             'fern one', 'fern two']
    # the force push counter stands at the foot of the floor, left of the lift: the spot of place.json
    # (anchor gate-11, bottom-4), so the mock and the engine agree
    cimg, ctx = O.force_push_counter()
    cxp, cyp = gx - 11, ht - 5
    block(cxp, cyp, 6, 2)
    placed = {}
    for (nm, w, h, part) in table:
        pos = scan(anchors[nm], w, h)
        if pos:
            block(pos[0], pos[1], w, h)
            placed[nm] = (pos[0], pos[1], w, h, part)
    ink_night = A.hexc('e8ecf4')
    # more green: monstera plants as tall as a worker in the corners and by the lift
    for ax in ((2, 4), (wt - 4, 4), (gx - 4, ht - 6), (2, ht - 6), (wt - 4, ht - 6), (cx1 + 1, cy - 4)):
        pos = scan(ax, 2, 3)
        if pos:
            block(pos[0], pos[1], 2, 3)
            put(O.monstera(34), pos[0] * T, pos[1] * T + 14, 'full')
    for nm, (px, py, w, h, part) in placed.items():
        img, tx_ = part
        if night and nm == 'coffee corner':
            put(M.coffee_pool(), px * T, py * T)
        # the coffee corner and the water cooler stay lit at night, as in the kit (they animate, so no night part)
        put(img, px * T, py * T, None if nm in ('coffee corner', 'water cooler') else 'full')
        for (a, b, c, e, t, col) in tx_:
            if night and col in (O.SIGN_INK, A.hexc('3a2810'), A.GREY_D):
                col = ink_night
            texts.append((px * T + a, py * T + b + e / 2 - SMALL_H / 2, c, SMALL_H, t, col, 'small'))
            signs.append(t)
    put(cimg, cxp * T, cyp * T, 'full' if night else None)
    for (a, b, c, e, t, col) in ctx:
        if night and col in (O.SIGN_INK, A.hexc('3a2810'), A.GREY_D):
            col = ink_night
        texts.append((cxp * T + a, cyp * T + b + e / 2 - (BOARD_H if c > 70 else SMALL_H) / 2, c, BOARD_H if c > 70 else SMALL_H, t, col,
                      'board' if c > 70 else 'small'))
        signs.append(t)
    lm_ok = set(placed) | {'force push counter'}
    # the office cat sleeps on the printer
    if 'printer' in placed:
        px, py = placed['printer'][0], placed['printer'][1]
        put(O.cat(), px * T + 34, py * T - 7, 'full')
    # a dying plant and a healthy one are one landmark; the monstera is also in every room
    # rooms, desks, workers
    room_out, marks_pos, lit_screens, lamps = [], [], 0, 0
    board_col = A.hexc('10182a') if night else A.hexc('2a1e10')
    small_col = A.hexc('1c2a44') if night else A.hexc('6a4a28')
    for (rname, size, desks, rx, ry, cw, ch, pairs) in rooms:
        cab = PICS['room_%s%s' % (size, '_night' if night else '')]
        door, brd = RD[size]['door_x'], RD[size]['board']
        ox, oy = rx * T, ry * T
        if night:
            put(PT.glow_door(), ox + door - 8, oy + ch * T)
        put(cab, ox, oy)
        nneeds = sum(1 for dk in desks if dk[2] == 'needs you')
        board = '%s, %d desks%s' % (rname, len(desks), (', %d needs you' % nneeds) if nneeds else '')
        texts.append((ox + brd[0] + 3, oy + brd[1] + 3, brd[2] - 6, BOARD_H, board, board_col, 'board'))
        texts.append((ox + brd[0] + 3, oy + brd[1] + 3 + BOARD_H, brd[2] - 6, SMALL_H, B.DEMO, small_col, 'small'))
        fy = (ch - 1) * T
        slots = [(32 + p * 128 + k * 48, (1 + O.WALL_T) * T) for p in range(pairs) for k in range(2)]
        # the monstera, the filing cabinet, the door rug and the bin are baked into the room picture
        cdesks = []
        for i, (plate, agent, state, mins, addr) in enumerate(desks):
            sx, sy = ox + slots[i][0], oy + slots[i][1]
            lk = O.look(addr)
            mk = ''
            if agent:
                put(A.chair(22), sx + 9, sy + 6, TINT_DESK)
                if state == 'working':
                    put(O.person(lk, 'sit', i % 2), sx + 12, sy + 2, TINT_WORKER)
                elif state == 'idle':
                    put(O.person(lk, 'mug'), sx + 12, sy + 1, TINT_WORKER)
                else:
                    put(O.person(lk, 'wave' if state == 'needs you' else 'done', i % 2), sx + 31, sy + 15, TINT_WORKER)
            lit = (i % 2) if state == 'working' else None
            put(O.desk(), sx + 2, sy + 18, TINT_DESK)
            if night and lit is not None:
                put(O.screen_glow(), sx - 2, sy + 4)
                lit_screens += 1
            put(A.monitor(lit), sx + 4, sy + 10, None if lit is not None else TINT_DESK)
            pk = PERSONAL[(i + addr) % 3]
            put(O.personal(pk), sx + 17, sy + 11, TINT_DESK)
            put(O.mug_small(), sx + 27, sy + 17, TINT_DESK)
            if not agent:
                put(O.chair_jacket(22), sx + 26, sy + 14, TINT_DESK)
            d2 = ImageDraw.Draw(im)
            d2.rectangle([sx + 15, sy + 22, sx + 25, sy + 24], fill=A.hexc('3a424e'), outline=A.INK)
            if night:
                put(O.lamp_glow(), sx + 12, sy + 6)
                put(O.lamp(), sx + 29, sy + 9, TINT_DESK)
                lamps += 1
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
            d2.rectangle([sx + 1, sy + 36, sx + 46, sy + 47], fill=A.hexc('0e1624'), outline=A.hexc('2a3850'))
            word = B.STATE[state][0] if agent else 'no agent'
            if agent and mins and state in ('needs you', 'idle'):
                word += ' %d min' % mins
            col = B.rgb(B.STATE[state][1]) if agent else B.rgb(B.MUTED)
            texts.append((sx + 2, sy + 36, 44, SMALL_H, plate, B.rgb(B.MUTED), 'small'))
            texts.append((sx + 2, sy + 42, 44, SMALL_H, word, col, 'small'))
            cdesks.append({'plate': plate, 'state': state, 'agent': agent, 'mark': mk, 'jacket_on_chair': not agent,
                           'monitor_off': lit is None, 'chair_pushed': not agent, 'lanyard': agent, 'personal': pk})
        wall = list(ITEMS[size])
        wall = ['sticky notes' if w == 'sticky notes' else w for w in wall]
        room_out.append({'name': rname, 'size': size, 'board': board, 'desks': cdesks, 'wall_things': wall,
                         'demo_line': True, 'door_gap': True, 'door_leaf': 'standing', 'mat': True,
                         'glass_sides': True, 'monstera': True})
    # night: a cleaning cart stands in the corridor
    cart = False
    if night:
        pos = scan((gx + 2, main_row + 3), 2, 2)
        if pos:
            block(pos[0], pos[1], 2, 2)
            put(K.cart_part(), pos[0] * T - 16, pos[1] * T - 12)
            cart = True
    # No.Far vacuums the corridor and says a line
    nx = rooms[0][3] + rooms[0][5]
    put(PT.nofar(0), nx * T - 1, main_row * T - 8, TINT_WORKER)
    bub = Image.new('RGBA', (66, 12), A.WHITE)
    ImageDraw.Draw(bub).rectangle([0, 0, 65, 11], outline=A.INK)
    put(bub, nx * T - 2, main_row * T - 22)
    texts.append((nx * T, main_row * T - 21, 62, SMALL_H, 'mind the cables', A.INK, 'small'))
    for (part, mx, my) in marks_pos:
        im.alpha_composite(part, (mx, my))
        images += 1
    # how much of the walkable floor is still bare ground
    tot = (wt - 2) * (ht - 5)
    used = sum(1 for (i, j) in occ if 1 <= i < wt - 1 and 3 <= j < ht - 2)
    ground_free = round(1 - used / float(tot), 3)
    big = im.resize((im.width * s, im.height * s), Image.NEAREST).crop((0, 0, W, H))
    B.put_text(texts, big, s)
    out = '%s/2026-12-06_office_mock_%d%s.png' % (OUT_DIR, W, '_night' if night else '')
    big.convert('RGB').save(out, optimize=True)
    lm = [{'name': n, 'placed': n in lm_ok, 'main': n == 'coffee corner'} for n in LANDMARKS]
    return {'W': W, 'H': H, 'file': out, 'scale': s, 'worker_px': 22 * s, 'layout': 'row', 'zone_w': zw, 'zone_h': zh,
            'rooms': room_out, 'landmarks': lm, 'signs': signs, 'images': images, 'wall_tiles': O.WALL_T,
            'room_tiles': O.ROOM_T, 'plant_tiles': 34 // T, 'text_classes': ['board', 'small'], 'nofar': True,
            'mover': 'cat', 'top_edge': 'windows and skyline', 'lift': {'state': 'open', 'sign': LIFT_SIGN},
            'ground_free': ground_free, 'night': night, 'desk_lamps': lamps, 'screens_lit': lit_screens,
            'skyline_lit': night, 'cart': cart, 'ceiling_lights': 'off' if night else 'on',
            'coffee_tiles': [placed['coffee corner'][2], placed['coffee corner'][3]] if 'coffee corner' in placed else [0, 0],
            'lift_tiles': 8, 'floor_things': sum(1 for n in FLOOR if n in placed), 'rugs': len(rooms),
            'cart_pool': cart}


def main():
    mocks = [compose(w, h, z, n) for (w, h, z, n) in MOCKS]
    man = {'tile': T, 'source': 'place_office.py (own drawings, no pack)', 'mocks': mocks}
    with open(os.path.join(HERE, 'office_mock_manifest.json'), 'w', encoding='ascii', newline='') as f:
        f.write(json.dumps(man, indent=1) + chr(10))
    for m in mocks:
        print(m['file'], 'scale', m['scale'], 'images', m['images'], 'free', m['ground_free'],
              'dropped', [l['name'] for l in m['landmarks'] if not l['placed']])


if __name__ == '__main__':
    main()

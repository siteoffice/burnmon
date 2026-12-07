# The station place (night run NR, turn NR.18, step P.1, brief 5.3). Composes the three mock pictures of the
# station with the demo cast (three modules, eight desks, every state) and writes the manifest of what is on
# them. Run from this folder:
#   python -B place_station.py
# Writes 2026-12-06_station-place_mock_1920.png, ..._3440.png and ..._3440_night.png into the hub assets folder
# and station_mock_manifest.json next to this script. The drawings are in place_station_art.py,
# place_station_bay.py and place_station_more.py (own drawings, no pack, nothing downloaded); the shared code is
# place_lib.py (tile size, scales) and the text setter of build_place_site.py. Needs Pillow. LF, pure ASCII.
import json, math, os, random
from PIL import Image, ImageDraw
import place_lib as L
import place_art as A
import place_things as PT
import place_station_art as S
import place_station_bay as BAY
import place_station_more as MR
import build_place_site as B

T = L.T
HERE = os.path.dirname(os.path.abspath(__file__))
OUT_DIR = B.OUT_DIR
MOCKS = [(1920, 1080, None, False), (3440, 1392, (2900, 1220), False), (3440, 1392, (2900, 1220), True)]
CAST = [
    ('burnmon', 'R4', [('Claude Code', True, 'working', 0, 1), ('Codex', True, 'working', 0, 2),
                       ('Copilot CLI', True, 'needs you', 4, 3), ('Claude Code 2', True, 'done', 0, 4)]),
    ('groundwork', 'R2', [('Claude Code', True, 'idle', 14, 5), ('Hermes', True, 'idle', 75, 6)]),
    ('website', 'R2', [('pwsh', False, '', 0, 7), ('Claude Code', True, 'needs you', 1, 0)]),
]
SIZES = {'R2': (10, S.ROOM_T, 1), 'R4': (17, S.ROOM_T, 2)}
ITEMS = {'R2': ['window', 'control panels', 'hydroponics rack', 'wall clock'],
         'R4': ['window', 'control panels', 'hydroponics rack', 'lockers', 'wall clock']}
GATE_SIGN = 'back in 5 min (since HH:MM)'
SMALL_H, BOARD_H = B.SMALL_H, B.BOARD_H
TINT_DESK = ((0.60, 0.66, 0.88), (4, 8, 22))
TINT_CREW = ((0.82, 0.86, 0.96), (2, 4, 12))
TINT_PLANT = ((0.55, 0.78, 0.72), (4, 10, 20))
SCREENS = {'working': 'lit', 'needs you': 'red', 'done': 'blue', 'idle': 'dim'}
LANDMARKS = ['robot arm', 'gravity ring', 'reactor', 'cargo boxes', 'escape pod', 'dish antenna', 'glass dome',
             'coffee machine', 'legacy bin', 'hull crack', 'docking board', 'window drone', 'second airlock']
FLOOR = ['supply crates', 'workbench', 'cargo cart', 'pipes', 'pipes two', 'med cot', 'suit rack', 'tower one', 'tower two']
ZONE_KIND = {'galley': 'galley', 'stores': 'stores', 'engineering': 'engine', 'hangar': 'hangar'}
SPRITE = {'supply crates': 'crates', 'workbench': 'bench', 'cargo boxes': 'cargo', 'cargo cart': 'cart', 'pipes': 'pipes',
          'pipes two': 'pipes2', 'tower one': 'tower', 'tower two': 'tower', 'med cot': 'cot', 'suit rack': 'rack'}
FLOAT_GAP = 6
PLAN_W, PLAN_H = 43, 24


def pick_scale(zw, zh):
    for s in range(6, 0, -1):
        if (PLAN_W + 12) * T * s <= zw and PLAN_H * T * s <= zh:
            return s
    return 1


def compose(W_, H_, zone, night):
    s = pick_scale(*(zone or (W_, H_)))
    rnd = random.Random(33)
    wl, hl = math.ceil(W_ / s), math.ceil(H_ / s)
    wt, ht = wl // T, hl // T
    zw, zh = (zone or (W_, H_))
    extra = max(0, ht - 29)
    dyt = 5 + extra // 2
    dye = ht - 3
    dw = min(wt - 6, 55)
    dxl = (wt - dw) // 2
    dxr = dxl + dw - 1
    im = S.space((wt + 1) * T, (ht + 1) * T, rnd, night)
    texts, signs, images = [], [], 0
    occ = set()
    images += math.ceil(wl * s / 1024) * math.ceil(hl * s / 1024)

    def put(img, x, y, tint=None):
        nonlocal images
        if night and tint:
            img = S.tint(img) if tint == 'full' else S.tint(img, *tint)
        im.alpha_composite(img, (x, y))
        images += 1

    def block(x, y, w, h):
        for i in range(x, x + w):
            for j in range(y, y + h):
                occ.add((i, j))

    def free(x, y, w, h):
        return all((i, j) not in occ for i in range(x, x + w) for j in range(y, y + h))

    def scan(anchor, w, h):
        cands = sorted(((abs(i - anchor[0]) + abs(j - anchor[1]), j, i) for j in range(dyt + 2, dye - 2 - h + 1)
                        for i in range(dxl + 2, dxr - 1 - w + 1)))
        for (_, j, i) in cands:
            if free(i, j, w, h):
                return i, j
        return None

    # the deck plate and the hull round it: plating, a top hull with portholes, steel side hull, bottom hull
    dk = S.deck(dw * T, (dye - dyt + 1) * T, rnd)
    put(dk, dxl * T, dyt * T, 'full' if night else None)
    ports = list(range(1, dw, 3))
    put(S.hull_top(night, dw), dxl * T, dyt * T)
    side = S.hull_side(night)
    for ty in range(dyt + 1, dye - 1):
        im.alpha_composite(side, (dxl * T, ty * T))
        im.alpha_composite(side.transpose(Image.FLIP_LEFT_RIGHT), (dxr * T, ty * T))
    put(S.hull_bottom(night, dw), dxl * T, (dye - 1) * T)
    im.alpha_composite(S.hull_bottom(night, dw), (dxl * T, dye * T))
    images += 2 * (dye - dyt - 2) // 8
    for tx in range(dxl, dxr + 1):
        for ty in (dyt, dye - 1, dye):
            block(tx, ty, 1, 1)
    for ty in range(dyt, dye + 1):
        block(dxl, ty, 1, 1)
        block(dxr, ty, 1, 1)
    cx0 = dxl + 1 + (dw - 2 - 41) // 2
    cx1 = cx0 + 41
    cy = dyt + 1
    main_row = cy + S.ROOM_T
    xs = [cx0, cx0 + 19, cx0 + 31]
    rooms = []
    for (rname, size, desks), x in zip(CAST, xs):
        cw, ch, pairs = SIZES[size]
        rooms.append((rname, size, desks, x, cy, cw, ch, pairs))
        block(x - 1, cy - 1, cw + 2, ch + 1)
    pics = {}
    for k, (rname, size, desks, rx, ry, cw, ch, pairs) in enumerate(rooms):
        pics[rname] = BAY.module(cw, ch, ITEMS[size], night, k)
    gx = wt // 2
    # the main corridor: steel grating with a teal guide line on each edge, across the whole deck; a connector
    # in each gap between modules; a spine down to the airlock
    paths = {}
    for tx in range(dxl + 1, dxr):
        paths[(tx, main_row)] = 'top'
        paths[(tx, main_row + 1)] = 'bottom'
    for i in range(len(rooms) - 1):
        gxx = rooms[i][3] + rooms[i][5]
        for ty in range(cy + 1, main_row):
            paths[(gxx, ty)] = 'left'
            paths[(gxx + 1, ty)] = 'right'
    for ty in range(main_row + 2, dye - 1):
        paths[(gx - 1, ty)] = 'left'
        paths[(gx, ty)] = 'right'
    for (tx, ty), sd in sorted(paths.items()):
        t_img = S.grating(sd)
        if night:
            t_img = S.tint(t_img, (0.55, 0.70, 0.95), (4, 10, 26))
        im.paste(t_img, (tx * T, ty * T))
        occ.add((tx, ty))
    images += math.ceil(len(paths) / 8)
    # the airlock in the bottom hull, open because agents work, and the mat in front of it
    put(S.airlock('open'), (gx - 4) * T, (dye - 1) * T, 'full' if night else None)
    put(S.mat(), (gx - 4) * T, (dye - 1) * T - 8, 'full' if night else None)
    block(gx - 4, dye - 2, 8, 1)
    sock_img = MR.sock()[0]
    # outside the hull: the robot arm (main landmark, 12 by 5 tiles, base on the hull) and the dish; on the hull
    # panels beside the modules: the hull crack (left) and the window drone with its porthole (right)
    arm_x = cx0 + 14
    arm_img = MR.robot_arm(0)[0]
    dish_x = dxl + 2
    clusters = [
        ('galley', (dxl + 2, main_row + 3), [('coffee machine', 2, 2, MR.coffee(), 0, 0), ('glass dome', 4, 3, MR.dome(), 3, 0),
                                              ('supply crates', 2, 2, MR.supply_crates(), 0, 3), ('workbench', 3, 2, MR.workbench(), 3, 4)]),
        ('stores', (dxl + 2, main_row + 9), [('cargo boxes', 3, 2, MR.cargo(), 0, 0), ('cargo cart', 3, 2, MR.cart(), 4, 0),
                                             ('pipes', 3, 1, MR.pipes(), 0, 3)]),
        ('ring deck', (gx - 10, main_row + 3), [('gravity ring', 5, 5, MR.gravity_ring(0), 0, 0)]),
        ('engineering', (gx + 5, main_row + 3), [('reactor', 3, 4, MR.reactor(False), 0, 0), ('legacy bin', 2, 2, MR.bin_legacy(), 4, 0),
                                                 ('pipes two', 3, 1, MR.pipes(), 0, 5)]),
        ('hangar', (dxr - 12, main_row + 8), [('escape pod', 3, 3, MR.pod(), 0, 0), ('second airlock', 2, 3, MR.airlock2(), 4, 0)]),
        ('docking', (gx + 5, dye - 4), [('docking board', 6, 2, MR.dock_board(), 0, 0)]),
        ('left side', (dxl + 2, cy + 3), [('tower one', 2, 3, (BAY.tower(True), []), 0, 0), ('med cot', 3, 2, MR.cot(), 0, 4)]),
        ('right side', (dxr - 4, cy + 3), [('tower two', 2, 3, (BAY.tower(True), []), 0, 0), ('suit rack', 2, 3, MR.suit_rack(), 0, 3)]),
    ]
    fixed = set(occ)
    placed, member_of = {}, {}
    placed['robot arm'] = (arm_x, dyt - 5, 12, 5, (arm_img, []))
    placed['dish antenna'] = (dish_x, dyt - 3, 3, 3, MR.dish())
    placed['hull crack'] = (dxl + 2, cy, 3, 2, MR.crack())
    placed['window drone'] = (dxr - 4, cy, 3, 2, MR.drone())
    block(dxl + 2, cy, 3, 2)
    block(dxr - 4, cy, 3, 2)
    for (cname, (ax, ay), members) in clusters:
        for (nm, w, h, part, ddx, ddy) in members:
            pos = scan((ax + ddx, ay + ddy), w, h)
            if pos:
                block(pos[0], pos[1], w, h)
                placed[nm] = (pos[0], pos[1], w, h, part)
                member_of[nm] = cname
    zones = 0
    for (cname, anc, members) in clusters:
        got = [placed[m[0]] for m in members if m[0] in placed]
        if not got or (cname not in ZONE_KIND and cname != "ring deck"):
            continue
        x0 = min(g[0] for g in got) - 1
        y0 = min(g[1] for g in got) - 1
        x1 = max(g[0] + g[2] for g in got) + 1
        y1 = max(g[1] + g[3] for g in got) + 1
        patch = MR.zone_patch((x1 - x0) * T, (y1 - y0) * T, ZONE_KIND.get(cname, "engine"))
        if night:
            patch = S.tint(patch, (0.7, 0.8, 1.0), (0, 0, 0))
        for ti in range(x0, x1):
            for tj in range(y0, y1):
                if (ti, tj) not in fixed and dxl + 1 <= ti < dxr and dyt + 1 <= tj < dye - 1:
                    im.alpha_composite(patch.crop(((ti - x0) * T, (tj - y0) * T, (ti - x0 + 1) * T, (tj - y0 + 1) * T)), (ti * T, tj * T))
        images += 1
        zones += 1
    for nm, (px, py, w, h, part) in placed.items():
        img, tx_ = part
        tn = 'full' if nm not in ('window drone',) else 'full'
        put(img, px * T, py * T, tn if night else None)
        for (a, b, c, e, t, col) in tx_:
            texts.append((px * T + a, py * T + b + e / 2 - SMALL_H / 2, c, SMALL_H, t, col, 'small'))
            signs.append(t)
    if night:
        for nm, col, gw, gh in (('reactor', (255, 150, 60), 112, 84), ('gravity ring', (60, 220, 210), 150, 130),
                                ('coffee machine', (255, 200, 120), 64, 52), ('glass dome', (120, 255, 150), 110, 80)):
            if nm in placed:
                px_, py_, w_, h_, _p = placed[nm]
                g = MR.pool(gw, gh, col, 14)
                im.alpha_composite(g, (px_ * T + w_ * T // 2 - gw // 2, py_ * T + h_ * T // 2 - gh // 2))
                images += 1
        im.alpha_composite(MR.pool(180, 70, (160, 230, 255), 14), ((gx - 4) * T - 26, (dye - 3) * T))
        for k in ports:
            im.alpha_composite(S.porthole_glow(), ((dxl + k) * T - 6, (dyt + 1) * T - 4))
        images += 2
    # the lost sock floats beside the coffee machine
    sock_clear = True
    if 'coffee machine' in placed:
        cxp, cyp = placed['coffee machine'][0] * T, placed['coffee machine'][1] * T
        put(sock_img, cxp + 36, cyp - 14, 'full' if night else None)
    # modules, desks, crew
    room_out, marks_pos, lit_screens, towers = [], [], 0, 0
    mod_light = False
    repeats = 0
    for (cname, anc, members) in clusters:
        ids = [SPRITE[m[0]] for m in members if m[0] in placed and m[0] in SPRITE]
        repeats += len(ids) - len(set(ids))
    board_col = A.hexc('0e141c') if night else A.hexc('14181e')
    small_col = A.hexc('2a3444') if night else A.hexc('4a5260')
    for (rname, size, desks, rx, ry, cw, ch, pairs) in rooms:
        cab, door, brd = pics[rname]
        ox, oy = rx * T, ry * T
        put(cab, ox, oy)
        if night:
            im.alpha_composite(MR.pool(cw * T - 20, (ch - 3) * T, (255, 236, 200), 10), (ox + 10, oy + 3 * T))
            mod_light = True
        fy = (ch - 1) * T
        for img, x, y in ([(BAY.tower(True), 8, fy - 33)] + ([(BAY.tower(False), 130, (1 + S.WALL_T) * T + 14)] if pairs == 2 else [])):
            im.alpha_composite(S.tint(img, *TINT_PLANT) if night else img, (ox + x, oy + y))
            towers += 1
        nneeds = sum(1 for dk_ in desks if dk_[2] == 'needs you')
        board = '%s, %d desks%s' % (rname, len(desks), (', %d needs you' % nneeds) if nneeds else '')
        texts.append((ox + brd[0] + 3, oy + brd[1] + 3, brd[2] - 6, BOARD_H, board, board_col, 'board'))
        texts.append((ox + brd[0] + 3, oy + brd[1] + 3 + BOARD_H, brd[2] - 6, SMALL_H, B.DEMO, small_col, 'small'))
        slots = [(32 + p * 128 + k * 48, (1 + S.WALL_T) * T) for p in range(pairs) for k in range(2)]
        cdesks = []
        for i, (plate, agent, state, mins, addr) in enumerate(desks):
            sx, sy = ox + slots[i][0], oy + slots[i][1]
            lk = S.look(addr)
            mk = ''
            floating = pouch = bag = False
            kind = SCREENS[state] if agent else 'off'
            lit = (i % 2) if state == 'working' else {'red': 'red', 'blue': 'blue', 'dim': 'dim'}.get(kind)
            put(S.screen(lit), sx - 1, sy + 7, TINT_DESK if kind in ('dim', 'off') else None)
            if agent:
                put(S.seat(22), sx + 13, sy + 6, TINT_DESK)
                if state == 'working':
                    put(S.crew(lk, 'sit', i % 2), sx + 16, sy + 2, TINT_CREW)
                elif state == 'idle' and mins < 60:
                    im.alpha_composite(MR.pool(16, 5, (20, 30, 50), 40, 3), (sx + 16, sy + 19))
                    put(S.crew(lk, 'float'), sx + 16, sy - 10, TINT_CREW)
                    floating = pouch = True
                elif state == 'idle':
                    bag = True
                else:
                    put(S.crew(lk, 'wave' if state == 'needs you' else 'done', i % 2), sx + 31, sy + 15, TINT_CREW)
            else:
                put(S.seat_helmet(22), sx + 13, sy + 6, TINT_DESK)
            put(S.console(), sx, sy + 18, TINT_DESK)
            if night and kind in ('lit', 'red', 'blue'):
                put(S.screen_glow(), sx - 6, sy + 2)
                lit_screens += 1
            if bag:
                put(S.sleeping_bag(), sx + 35, sy - 6, TINT_DESK)
            put(S.pouch(), sx + 27, sy + 12, TINT_DESK) if state == 'idle' and mins < 60 else None
            if state == 'needs you':
                mk = 'bubble'
                marks_pos.append((A.mark('bubble'), sx + 31, sy - 1))
            elif state == 'done':
                mk = 'tick'
                marks_pos.append((A.mark('tick'), sx + 31, sy - 1))
            elif state == 'idle' and mins >= 60:
                mk = 'zzz'
                marks_pos.append((A.mark('zzz'), sx + 34, sy - 20))
            elif state == 'idle' and mins >= 10:
                mk = 'pouch2'
                marks_pos.append((A.mark('mug2'), sx + 30, sy + 4))
            d2 = ImageDraw.Draw(im)
            d2.rectangle([sx + 1, sy + 36, sx + 46, sy + 47], fill=A.hexc('0e1624'), outline=A.hexc('2a3850'))
            word = B.STATE[state][0] if agent else 'no agent'
            if agent and mins and state in ('needs you', 'idle'):
                word += ' %d min' % mins
            col = B.rgb(B.STATE[state][1]) if agent else B.rgb(B.MUTED)
            texts.append((sx + 2, sy + 36, 44, SMALL_H, plate, B.rgb(B.MUTED), 'small'))
            texts.append((sx + 2, sy + 42, 44, SMALL_H, word, col, 'small'))
            cdesks.append({'plate': plate, 'state': state, 'agent': agent, 'mark': mk, 'screens': kind,
                           'helmet_on_seat': not agent, 'screens_off': kind == 'off', 'floating': floating,
                           'pouch': pouch, 'sleeping_bag': bag, 'jumpsuit': agent})
        room_out.append({'name': rname, 'size': size, 'board': board, 'desks': cdesks, 'wall_things': list(ITEMS[size]),
                         'demo_line': True, 'hatch_gap': True, 'hatch_leaf': 'standing', 'mat': True,
                         'rounded_bulkheads': True, 'window_to_stars': True, 'hydroponics_tower': True})
    # No.Far drifts along the corridor and says a line
    nx = rooms[0][3] + rooms[0][5]
    put(PT.nofar(0), nx * T - 1, main_row * T - 8, TINT_CREW)
    bub = Image.new('RGBA', (62, 12), A.WHITE)
    ImageDraw.Draw(bub).rectangle([0, 0, 61, 11], outline=A.INK)
    put(bub, nx * T + 20, main_row * T + 10)
    texts.append((nx * T + 22, main_row * T + 11, 58, SMALL_H, 'orbit is clear', A.INK, 'small'))
    for (part, mx, my) in marks_pos:
        im.alpha_composite(part, (mx, my))
        images += 1
    signs.extend(['UTC', 'local'])
    tot = (dw - 2) * (dye - dyt - 2)
    used = sum(1 for (i, j) in occ if dxl + 1 <= i < dxr and dyt + 1 <= j < dye - 1)
    ground_free = round(1 - used / float(tot), 3)
    big = im.resize((im.width * s, im.height * s), Image.NEAREST).crop((0, 0, W_, H_))
    B.put_text(texts, big, s)
    out = '%s/2026-12-06_station-place_mock_%d%s.png' % (OUT_DIR, W_, '_night' if night else '')
    big.convert('RGB').save(out, optimize=True)
    lm_ok = set(placed)
    lm = [{'name': n, 'placed': n in lm_ok, 'main': n == 'robot arm'} for n in LANDMARKS]
    return {'W': W_, 'H': H_, 'file': out, 'scale': s, 'worker_px': 22 * s, 'zone_w': zw, 'zone_h': zh,
            'rooms': room_out, 'landmarks': lm, 'signs': signs, 'images': images, 'wall_tiles': S.WALL_T,
            'room_tiles': S.ROOM_T, 'plant_tiles': 36 // T, 'text_classes': ['board', 'small'], 'nofar': True,
            'nofar_line': 'orbit is clear', 'mover': 'sock', 'top_edge': 'hull with portholes', 'outside': 'space',
            'planet': True, 'gate': {'state': 'open', 'sign': GATE_SIGN, 'shape': 'airlock'}, 'gate_tiles': 8,
            'gate_mat': True, 'ground_free': ground_free, 'night': night, 'portholes': len(ports),
            'grating_tiles': len(paths), 'clusters': zones, 'arm_outside_hull': True, 'clock_hands': 2,
            'city_lights': night, 'lit_screens': lit_screens, 'porthole_glow': len(ports) if night else 0,
            'night_light': 'blue' if night else 'off', 'floor_things': sum(1 for n in FLOOR if n in lm_ok) + towers,
            'hull_parts': ['top hull', 'side hull', 'bottom hull', 'airlock'], 'deck_tiles': [dw, dye - dyt + 1],
            'sock_h': sock_img.height, 'drone_w': MR.drone()[0].width, 'crack_on': 'hull', 'zone_outline': False,
            'repeated_sprites': repeats, 'arm_top_margin_px': (dyt - 5) * T + 9, 'arm_w': 12, 'float_gap_px': FLOAT_GAP,
            'module_night_light': mod_light, 'ring_spokes': 8, 'reactor_core': 'cylinder'}


def main():
    mocks = [compose(w, h, z, n) for (w, h, z, n) in MOCKS]
    man = {'tile': T, 'source': 'place_station.py (own drawings, no pack)', 'mocks': mocks}
    with open(os.path.join(HERE, 'station_mock_manifest.json'), 'w', encoding='ascii', newline='') as f:
        f.write(json.dumps(man, indent=1) + chr(10))
    for m in mocks:
        print(m['file'], 'scale', m['scale'], 'images', m['images'], 'free', m['ground_free'], 'clusters', m['clusters'],
              'dropped', [l['name'] for l in m['landmarks'] if not l['placed']])


if __name__ == '__main__':
    main()

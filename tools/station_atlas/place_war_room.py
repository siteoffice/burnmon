# The war room place (night run NR, turn NR.13, step P.1, brief 5.2; repaired in NR.15, step P.3). Composes the
# three mock pictures of the war room with the demo cast (three bays, eight desks, every state) and writes the
# manifest of what is on them. Run from this folder:
#   python -B place_war_room.py
# Writes 2026-12-06_war-room_mock_1920.png, ..._3440.png and ..._3440_night.png into the hub assets folder
# and war_room_mock_manifest.json next to this script. The drawings are in place_war_room_art.py,
# place_war_room_bay.py, place_war_room_lm.py and place_war_room_more.py (own drawings, no pack, nothing
# downloaded); the shared code is place_lib.py (tile size, scales) and the text setter of build_place_site.py.
# The kit and place.json of the war room are written by place_war_room_kit.py. Needs Pillow. LF, pure ASCII.
import json, math, os, random
from PIL import Image, ImageDraw
import place_lib as L
import place_art as A
import place_things as PT
import place_war_room_art as W
import place_war_room_bay as BAY
import place_war_room_lm as LM
import place_war_room_more as MR
import build_place_site as B

T = L.T
HERE = os.path.dirname(os.path.abspath(__file__))
OUT_DIR = B.OUT_DIR
MOCKS = [(1920, 1080, None, False), (3440, 1392, (2900, 1220), False), (3440, 1392, (2900, 1220), True)]
CAST = [
    ('burnmon', 'R4', 'flame', [('Claude Code', True, 'working', 0, 1), ('Codex', True, 'working', 0, 2),
                                ('Copilot CLI', True, 'needs you', 4, 3), ('Claude Code 2', True, 'done', 0, 4)]),
    ('groundwork', 'R2', 'spade', [('Claude Code', True, 'idle', 14, 5), ('Hermes', True, 'idle', 75, 6)]),
    ('website', 'R2', 'globe', [('pwsh', False, '', 0, 7), ('Claude Code', True, 'needs you', 1, 0)]),
]
SIZES = {'R2': (10, W.ROOM_T, 1), 'R4': (17, W.ROOM_T, 2)}
ITEMS = {'R2': ['status board', 'red telephone', 'headsets', 'paper map'],
         'R4': ['status board', 'red telephone', 'key cabinet', 'headsets', 'paper map']}
PLAN_W, PLAN_H = 43, 20
GATE_SIGN = 'back in 5 min (since HH:MM)'
SMALL_H, BOARD_H = B.SMALL_H, B.BOARD_H
TINT_DESK = ((0.55, 0.36, 0.40), (14, 4, 8))
TINT_WORKER = ((0.80, 0.62, 0.64), (6, 0, 0))
TINT_PLANT = ((0.62, 0.78, 0.60), (10, 6, 8))
LANDMARKS = ['map table', 'radar dish', 'siren lamp', 'coffee urn', 'shredder', 'incident board', 'red button',
             'server rack', 'blast door', 'bunk', 'pizza boxes', 'pneumatic tube', 'exit sign']
FLOOR = ['cable drum', 'lockers', 'barriers', 'supply boxes', 'work table', 'easel', 'fern one', 'fern two', 'fern three']
WORKING_NOW = 2
SCREENS = {'working': 'lit', 'needs you': 'red', 'done': 'blue', 'idle': 'dim'}


def pick_scale(zw, zh):
    for s in range(6, 0, -1):
        if PLAN_W * T * s <= zw and PLAN_H * T * s <= zh:
            return s
    return 1


def clipboard():
    im, d = A.canvas(9, 12)
    d.rectangle([0, 1, 8, 11], fill=A.hexc('8a6a44'), outline=A.INK)
    d.rectangle([1, 3, 7, 10], fill=A.WHITE)
    d.rectangle([3, 0, 5, 2], fill=A.GREY_D)
    for y in (5, 7, 9):
        d.line([(2, y), (6, y)], fill=A.GREY)
    return im


def red_pool():
    # 64 by 40 red light on the ground under an emergency lamp
    im = Image.new('RGBA', (64, 40), (0, 0, 0, 0))
    for i in range(8):
        layer = Image.new('RGBA', (64, 40), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 3, i * 2, 63 - i * 3, 39 - i * 2], fill=(255, 60, 50, 16))
        im.alpha_composite(layer)
    return im


def map_pool(strength=12):
    im = Image.new('RGBA', (160, 104), (0, 0, 0, 0))
    for i in range(10):
        layer = Image.new('RGBA', (160, 104), (0, 0, 0, 0))
        ImageDraw.Draw(layer).ellipse([i * 6, i * 4, 159 - i * 6, 103 - i * 4], fill=(90, 190, 255, strength))
        im.alpha_composite(layer)
    return im


def wall_spill(w):
    # light of the screen wall on the floor below it: a bluish band that fades out over 30 px
    im = Image.new('RGBA', (w, 30), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    for y in range(30):
        d.line([(0, y), (w - 1, y)], fill=(110, 170, 255, int(46 * (1 - y / 30.0) ** 1.5)))
    return im


def compose(W_, H_, zone, night):
    s = pick_scale(*(zone or (W_, H_)))
    rnd = random.Random(21)
    wl, hl = math.ceil(W_ / s), math.ceil(H_ / s)
    wt, ht = wl // T, hl // T
    zw, zh = (zone or (W_, H_))
    im = W.concrete((wt + 1) * T, (ht + 1) * T, rnd)
    if night:
        im = W.tint(im)
    d = ImageDraw.Draw(im)
    texts, signs, images = [], [], 0
    occ = set()
    images += math.ceil(wl * s / 1024) * math.ceil(hl * s / 1024)

    def put(img, x, y, tint=None):
        nonlocal images
        if night and tint:
            img = W.tint(img) if tint == 'full' else W.tint(img, *tint)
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
                        for i in range(2, wt - 2 - w + 1)))
        for (_, j, i) in cands:
            if free(i, j, w, h):
                return i, j
        return None

    ink_night = A.hexc('f0dcdc')

    def fix(col):
        return ink_night if (night and col in (W.SIGN_INK, A.GREY_D)) else col

    # edges: the screen wall at the top (strips of eight whole tiles, then whole single panels), steel side walls,
    # the wall with the vault door at the bottom
    strip8, strip1 = MR.wall_strip(night, 8), MR.wall_strip(night, 1)
    x = 0
    while x < wt:
        part, n = (strip8, 8) if wt - x >= 8 else (strip1, 1)
        im.alpha_composite(part, (x * T, 0))
        images += 1
        x += n
    if night:
        im.alpha_composite(wall_spill(wt * T), (0, 3 * T))
    side = W.wall_side(night, 1)
    for ty in range(3, ht - 2):
        im.alpha_composite(side, (0, ty * T))
        im.alpha_composite(side.transpose(Image.FLIP_LEFT_RIGHT), ((wt - 1) * T, ty * T))
    bot = W.wall_bottom(night, wt)
    for ty in (ht - 2, ht - 1):
        im.alpha_composite(bot, (0, ty * T))
    images += 4
    for tx in range(wt):
        for ty in (0, 1, 2, ht - 2, ht - 1):
            block(tx, ty, 1, 1)
    for ty in range(ht):
        block(0, ty, 1, 1)
        block(wt - 1, ty, 1, 1)
    cx0 = (wt - 41) // 2
    cx1 = cx0 + 41
    cy = 8 + max(0, (ht - 29) // 2)
    main_row = cy + W.ROOM_T
    xs = [cx0, cx0 + 19, cx0 + 31]
    rooms = []
    for (rname, size, emb, desks), x in zip(CAST, xs):
        cw, ch, pairs = SIZES[size]
        rooms.append((rname, size, emb, desks, x, cy, cw, ch, pairs))
        block(x - 1, cy - 1, cw + 2, ch + 1)
    pics = {}
    for k, (rname, size, emb, desks, rx, ry, cw, ch, pairs) in enumerate(rooms):
        pics[rname] = MR.bay_full(cw, ch, ITEMS[size], night, emb, k)
    doors = [r[4] + (r[6] * T // 2 // T) - 1 for r in rooms]
    gx = wt // 2
    # lanes: swept concrete with a yellow line on each edge: the main row, the gaps between bays, and a lane on
    # each side of the map table down to the vault
    paths = {}
    for tx in range(min(doors[0], gx), max(doors[-1] + 1, gx + 1) + 1):
        paths[(tx, main_row)] = 'top'
        paths[(tx, main_row + 1)] = 'bottom'
    for i in range(len(rooms) - 1):
        gxx = rooms[i][4] + rooms[i][6]
        for ty in range(cy + 1, main_row):
            paths[(gxx, ty)] = 'left'
            paths[(gxx + 1, ty)] = 'right'
    for lx in (gx - 8, gx + 6):
        for ty in range(main_row + 2, ht - 3):
            paths[(lx, ty)] = 'left'
            paths[(lx + 1, ty)] = 'right'
    for (tx, ty), sd in sorted(paths.items()):
        t_img = W.lane(sd)
        if night:
            t_img = W.tint(t_img)
        im.paste(t_img, (tx * T, ty * T))
        occ.add((tx, ty))
    images += math.ceil(len(paths) / 8)
    # cable trays along both side walls and along the foot, with a gap for the vault
    trays = []
    for ty in range(3, ht - 2):
        trays += [(1, ty, True), (wt - 2, ty, True)]
    for tx in range(2, wt - 2):
        if not (gx - 5 <= tx <= gx + 5):
            trays.append((tx, ht - 3, False))
    for (tx, ty, v) in trays:
        t_img = W.tray(v)
        if night:
            t_img = W.tint(t_img)
        im.paste(t_img, (tx * T, ty * T))
        occ.add((tx, ty))
    images += math.ceil(len(trays) / 8)
    # the vault door in the bottom wall, open because agents work; the hazard mat in front of it
    put(W.vault('open'), (gx - 4) * T, (ht - 2) * T, 'full' if night else None)
    put(W.mat(), (gx - 4) * T, (ht - 2) * T - 8, 'full' if night else None)
    block(gx - 4, ht - 3, 8, 1)
    # the map table, the main landmark, stands in the middle below the corridor, ringed by a rail and stools
    mtx, mty = gx - 4, main_row + 3
    block(mtx - 1, mty - 1, 10, 7)
    lax, rax = 3, cx1 + 2
    mouse_img = MR.mouse()
    # the landmarks stand in clusters: (name, w, h, drawing, dx, dy) round the anchor of the cluster
    clusters = [
        ('coffee corner', (lax, 4), [('coffee urn', 2, 2, LM.coffee_urn(), 0, 0), ('pizza boxes', 2, 3, LM.pizza(WORKING_NOW), 3, 0),
                                     ('work table', 3, 2, MR.work_table(), 0, 3)]),
        ('on call corner', (lax, 11), [('bunk', 4, 3, LM.bunk(), 0, 0), ('lockers', 5, 2, LM.lockers(), 0, 4)]),
        ('stores', (lax, 20), [('cable drum', 2, 2, LM.cable_drum(), 0, 0), ('supply boxes', 2, 2, MR.supply_boxes(), 3, 0),
                               ('barriers', 4, 1, LM.barriers(), 0, 3),
                               ('work table four', 3, 2, MR.work_table(), 5, 3)]),
        ('signals', (rax, 4), [('radar dish', 2, 3, LM.radar(0), 0, 0), ('siren lamp', 2, 2, LM.siren(False), 3, 0),
                               ('pneumatic tube', 3, 3, LM.tube(), 6, 0)]),
        ('machine corner', (rax, 11), [('server rack', 2, 3, LM.server_rack(), 0, 0), ('shredder', 3, 2, LM.shredder(), 3, 0),
                                       ('red button', 2, 2, LM.red_button(), 3, 3),
                                       ('server rack two', 2, 3, LM.server_rack(), 7, 0), ('lockers two', 5, 2, LM.lockers(), 0, 6)]),
        ('plan corner', (rax, 20), [('easel', 3, 2, MR.easel(), 0, 0), ('supply boxes two', 2, 2, MR.supply_boxes(), 4, 0),
                                      ('work table three', 3, 2, MR.work_table(), 0, 3), ('barriers two', 4, 1, LM.barriers(), 4, 3)]),
        ('control wall', (cx0, 3), [('blast door', 4, 3, LM.blast_door(), 0, 0), ('incident board', 6, 2, LM.incident_board(), gx - 3 - cx0, 0),
                                    ('exit sign', 2, 1, LM.exit_sign(), cx1 - 14 - cx0, 0),
                                    ('work table two', 3, 2, MR.work_table(), 8, 0), ('easel two', 3, 2, MR.easel(), cx1 - 11 - cx0, 0)]),
        ('plants', (2, 4), [('fern one', 2, 3, BAY.fern(False), 0, 0), ('fern two', 2, 3, BAY.fern(False), wt - 6, 0),
                            ('fern three', 2, 3, BAY.fern(False), gx - 14 - 2, ht - 11),
                            ('fern four', 2, 3, BAY.fern(False), wt - 9, ht - 11)]),
    ]
    fixed = set(occ)
    placed, member_of = {}, {}
    table = [('map table', 8, 5, LM.map_table(), mtx, mty)]
    for (nm, w, h, part, px, py) in table:
        block(px, py, w, h)
        placed[nm] = (px, py, w, h, part)
    for (cname, (ax, ay), members) in clusters:
        for (nm, w, h, part, ddx, ddy) in members:
            pos = scan((ax + ddx, ay + ddy), w, h)
            if pos:
                block(pos[0], pos[1], w, h)
                placed[nm] = (pos[0], pos[1], w, h, part)
                member_of[nm] = cname
    # a painted zone under each cluster that holds two things or more
    zones = 0
    for (cname, anc, members) in clusters:
        got = [placed[m[0]] for m in members if m[0] in placed]
        if len(got) < 2 or cname in ('plants', 'control wall'):
            continue
        x0 = min(g[0] for g in got) - 1
        y0 = min(g[1] for g in got) - 1
        x1 = max(g[0] + g[2] for g in got) + 1
        y1 = max(g[1] + g[3] for g in got) + 1
        patch = MR.zone_patch((x1 - x0) * T, (y1 - y0) * T)
        if night:
            patch = W.tint(patch, (0.7, 0.5, 0.5), (0, 0, 0))
        for ti in range(x0, x1):
            for tj in range(y0, y1):
                if (ti, tj) not in fixed and 1 <= ti < wt - 1 and 3 <= tj < ht - 3:
                    im.alpha_composite(patch.crop(((ti - x0) * T, (tj - y0) * T, (ti - x0 + 1) * T, (tj - y0 + 1) * T)), (ti * T, tj * T))
        images += 1
        zones += 1
    # the map table is lit from inside by day and by night, with a rail and stools round it
    put(map_pool(8 if not night else 14), mtx * T - 16, mty * T - 12)
    rimg = MR.rail(10)
    put(W.tint(rimg) if night else rimg, (mtx - 1) * T, (mty - 1) * T)
    for sxx in (mtx, mtx + 3, mtx + 6):
        put(MR.stool(), sxx * T, (mty + 5) * T, 'full' if night else None)
    red_spots = 0
    lamp_n = 0
    lamp_at = []
    for anchor in ((cx0 - 2, main_row + 2), (cx1 + 1, main_row + 2), (gx - 11, ht - 7), (gx + 9, ht - 7)):
        pos = scan(anchor, 1, 2)
        if pos:
            block(pos[0], pos[1], 1, 2)
            lamp_at.append(pos)
    for (lx, ly) in lamp_at:
        if night:
            put(red_pool(), lx * T - 24, (ly + 1) * T - 14)
            red_spots += 1
        put(MR.emergency_lamp(night), lx * T, ly * T)
        lamp_n += 1
    for nm, (px, py, w, h, part) in placed.items():
        img, tx_ = part
        oy = 0
        if nm.startswith('fern'):
            oy = h * T - img.height
        tn = None if nm in ('map table', 'radar dish') else ('full' if not nm.startswith('fern') else TINT_PLANT)
        put(img, px * T, py * T + oy, tn)
        for (a, b, c, e, t, col) in tx_:
            texts.append((px * T + a, py * T + oy + b + e / 2 - SMALL_H / 2, c, SMALL_H, t, fix(col), 'small'))
            signs.append(t)
    # the bunker mouse sits left of the server rack, well clear of the bucket on its right
    mouse_clear = True
    if 'server rack' in placed:
        rx0, ry0 = placed['server rack'][0] * T, placed['server rack'][1] * T
        put(mouse_img, rx0 - 8, ry0 + 36, 'full' if night else None)
        mouse_clear = (rx0 + 22) - (rx0 - 8 + mouse_img.width) >= 16
    # bays, desks, operators
    room_out, marks_pos, lit_screens, lamps = [], [], 0, 0
    board_col = A.hexc('1c0c0e') if night else A.hexc('14181e')
    small_col = A.hexc('4a2428') if night else A.hexc('4a5260')
    for (rname, size, emb, desks, rx, ry, cw, ch, pairs) in rooms:
        cab, door, brd = pics[rname]
        ox, oy = rx * T, ry * T
        if night:
            put(PT.glow_door(), ox + door - 8, oy + ch * T)
        put(cab, ox, oy)
        nneeds = sum(1 for dk in desks if dk[2] == 'needs you')
        board = '%s, %d desks%s' % (rname, len(desks), (', %d needs you' % nneeds) if nneeds else '')
        texts.append((ox + brd[0] + 3, oy + brd[1] + 3, brd[2] - 6, BOARD_H, board, board_col, 'board'))
        texts.append((ox + brd[0] + 3, oy + brd[1] + 3 + BOARD_H, brd[2] - 6, SMALL_H, B.DEMO, small_col, 'small'))
        signs.extend(['break glass', 'rollback', 'morale'])
        slots = [(32 + p * 128 + k * 48, (1 + W.WALL_T) * T) for p in range(pairs) for k in range(2)]
        cdesks = []
        for i, (plate, agent, state, mins, addr) in enumerate(desks):
            sx, sy = ox + slots[i][0], oy + slots[i][1]
            lk = W.look(addr)
            mk = ''
            feet = False
            if agent:
                put(A.chair(22), sx + 10, sy + 6, TINT_DESK)
                if state == 'working':
                    put(W.operator(lk, 'sit', i % 2), sx + 13, sy + 2, TINT_WORKER)
                elif state == 'idle':
                    put(W.operator(lk, 'mug'), sx + 13, sy + 2, TINT_WORKER)
                else:
                    put(W.operator(lk, 'wave' if state == 'needs you' else 'done', i % 2), sx + 31, sy + 15, TINT_WORKER)
            kind = SCREENS[state] if agent else 'off'
            lit = (i % 2) if state == 'working' else {'red': 'red', 'blue': 'blue', 'dim': 'dim'}.get(kind)
            put(W.console(), sx + 2, sy + 18, TINT_DESK)
            glows = night and kind in ('lit', 'red', 'blue')
            if glows:
                put(W.screen_glow(), sx - 6, sy - 2)
                lit_screens += 1
            put(W.screens(lit), sx + 1, sy + 1, TINT_DESK if kind in ('dim', 'off') else None)
            bst = state if agent else 'off'
            if night and agent:
                put(W.beacon_glow(state), sx - 7, sy - 12)
            put(W.beacon(bst), sx + 3, sy - 5, None if agent else TINT_DESK)
            if state == 'idle':
                put(W.boots_up(), sx + 29, sy + 9, TINT_DESK)
                feet = True
            put(W.mug_dark(), sx + 27, sy + 17, TINT_DESK)
            if not agent:
                put(W.chair_headset(22), sx + 22, sy + 10, TINT_DESK)
            d2 = ImageDraw.Draw(im)
            d2.rectangle([sx + 15, sy + 22, sx + 25, sy + 24], fill=A.hexc('20262e'), outline=A.INK)
            if night:
                put(W.lamp_glow(), sx + 12, sy + 6)
                put(W.lamp_dim(), sx + 27, sy + 9, TINT_DESK)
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
            cdesks.append({'plate': plate, 'state': state, 'agent': agent, 'mark': mk, 'headset_on_chair': not agent,
                           'screens_off': kind == 'off', 'chair_pushed': not agent, 'headset': agent, 'beacon': bst,
                           'feet_on_desk': feet, 'two_screens': True, 'switches': True, 'screens': kind,
                           'headset_px': 16 if not agent else 0, 'boots_on_edge': feet})
        room_out.append({'name': rname, 'size': size, 'board': board, 'desks': cdesks, 'wall_things': list(ITEMS[size]),
                         'demo_line': True, 'door_gap': True, 'door_leaf': 'standing', 'mat': True,
                         'low_partitions': True, 'fern_morale': True, 'variant': emb})
    # No.Far patrols the corridor with a clipboard and says a line
    nx = rooms[0][4] + rooms[0][6]
    put(PT.nofar(0), nx * T - 1, main_row * T - 8, TINT_WORKER)
    put(clipboard(), nx * T + 15, main_row * T + 3, TINT_WORKER)
    bub = Image.new('RGBA', (66, 12), A.WHITE)
    ImageDraw.Draw(bub).rectangle([0, 0, 65, 11], outline=A.INK)
    put(bub, nx * T + 36, main_row * T + 10)
    texts.append((nx * T + 38, main_row * T + 11, 62, SMALL_H, 'all quiet on prod', A.INK, 'small'))
    for (part, mx, my) in marks_pos:
        im.alpha_composite(part, (mx, my))
        images += 1
    signs.extend(['UTC', 'local', 'prod', 'uptime'])
    tot = (wt - 2) * (ht - 5)
    used = sum(1 for (i, j) in occ if 1 <= i < wt - 1 and 3 <= j < ht - 2)
    ground_free = round(1 - used / float(tot), 3)
    big = im.resize((im.width * s, im.height * s), Image.NEAREST).crop((0, 0, W_, H_))
    B.put_text(texts, big, s)
    out = '%s/2026-12-06_war-room_mock_%d%s.png' % (OUT_DIR, W_, '_night' if night else '')
    big.convert('RGB').save(out, optimize=True)
    lm_ok = set(placed)
    lm = [{'name': n, 'placed': n in lm_ok, 'main': n == 'map table'} for n in LANDMARKS]
    return {'W': W_, 'H': H_, 'file': out, 'scale': s, 'worker_px': 22 * s, 'layout': 'row', 'zone_w': zw, 'zone_h': zh,
            'rooms': room_out, 'landmarks': lm, 'signs': signs, 'images': images, 'wall_tiles': W.WALL_T,
            'room_tiles': W.ROOM_T, 'plant_tiles': 36 // T, 'text_classes': ['board', 'small'], 'nofar': True,
            'nofar_clipboard': True, 'mover': 'mouse', 'top_edge': 'wall of screens',
            'gate': {'state': 'open', 'sign': GATE_SIGN, 'shape': 'round vault door'},
            'ground_free': ground_free, 'night': night, 'desk_lamps': lamps, 'screens_lit': lit_screens,
            'clocks': ['UTC', 'local', 'prod'], 'prod_clock_wrong': True, 'emergency_light': 'red' if night else 'off',
            'red_pools': red_spots, 'map_glow': True, 'pizza_boxes': WORKING_NOW, 'pizza_max': 5,
            'floor_things': sum(1 for n in FLOOR if n in lm_ok), 'cable_trays': len(trays), 'lane_lines': True,
            'gate_tiles': 8, 'map_tiles': [8, 5], 'hazard_mat': True,
            'map_centre_dx': (mtx + 4) - gx, 'mover_px': [mouse_img.width, mouse_img.height], 'mover_clear': mouse_clear,
            'wall_panels': MR.PANELS, 'wall_panel_cut': False, 'clusters': zones, 'emergency_lamps': lamp_n,
            'plants_green': True, 'wall_spill': night, 'columns': 0}


def main():
    mocks = [compose(w, h, z, n) for (w, h, z, n) in MOCKS]
    man = {'tile': T, 'source': 'place_war_room.py (own drawings, no pack)', 'mocks': mocks}
    with open(os.path.join(HERE, 'war_room_mock_manifest.json'), 'w', encoding='ascii', newline='') as f:
        f.write(json.dumps(man, indent=1) + chr(10))
    for m in mocks:
        print(m['file'], 'scale', m['scale'], 'images', m['images'], 'free', m['ground_free'], 'clusters', m['clusters'],
              'dropped', [l['name'] for l in m['landmarks'] if not l['placed']])


if __name__ == '__main__':
    main()

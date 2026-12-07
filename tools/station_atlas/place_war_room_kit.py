# The war room kit and place.json (night run NR, turn NR.15, step P.3, brief 5.2). Run from this folder:
#   python -B place_war_room_kit.py --scales 1,2      writes the parts at the scales 1 and 2 into herdr-app\scenes\war-room
#   python -B place_war_room_kit.py --scales 3,4
#   python -B place_war_room_kit.py --scales 5,6 --final   also writes place.json, scene.json and the preview
#   python -B place_war_room_kit.py --check           the manifest check (every part file at every scale, the keys)
# The kit is written in three passes so that no more than 300 files wait for one save (the save limit of
# NR.10). The engine in herdr-app\mods\station\main.js has no scene name and no part name: everything the war
# room is lives in the place dict below. The drawings are in place_war_room_art.py, _bay.py, _lm.py and _more.py
# (own drawings, no pack, nothing downloaded); the shared code is place_lib.py. Needs Pillow. LF, pure ASCII.
import json, os, random, sys
from PIL import Image
import place_lib as L
import place_art as A
import place_things as PT
import place_war_room_art as W
import place_war_room_bay as BAY
import place_war_room_lm as LM
import place_war_room_more as MR

T = L.T
FOLDER = 'war-room'
MOCK = 'C:/ZND/10_holding/04_assets/2026-12-06_war-room_mock_1920.png'
ROOM_ITEMS = {'R2': ['status board', 'red telephone', 'headsets', 'paper map'],
              'R4': ['status board', 'red telephone', 'key cabinet', 'headsets', 'paper map']}
EMBLEM = {'R2': 'spade', 'R4': 'flame'}
SIZES = {'R2': (10, W.ROOM_T, 1), 'R4': (17, W.ROOM_T, 2)}
LOOKS = 4
COUNT_KEY = 'working' + '_count'   # the engine key of a growing stack
TEXTS = {}


def screen_part(kind, beacon):
    """The screens, the beacon over them and a halo round a lit screen, on a 34 by 35 canvas (the engine puts it
    at -10,-14 from the desk slot, so the screens stand at 1,1 and the beacon at 3,-5)."""
    im = Image.new('RGBA', (34, 35), (0, 0, 0, 0))
    ox, oy = 11, 9
    if kind != 'off' and kind != 'dim':
        im.alpha_composite(W.screen_glow(), (ox - 7, oy - 2))
    im.alpha_composite(W.beacon(beacon), (ox + 2, oy - 6))
    lit = {'lit0': 0, 'lit1': 1, 'red': 'red', 'blue': 'blue', 'dim': 'dim', 'off': None}[kind]
    im.alpha_composite(W.screens(lit), (ox, oy))
    return im


def desk_part():
    # the console desk with its mug on a 32 by 19 canvas (the engine puts it at 2,17)
    im = Image.new('RGBA', (32, 19), (0, 0, 0, 0))
    im.alpha_composite(W.console(), (0, 1))
    im.alpha_composite(W.mug_dark(), (25, 0))
    return im


def idle_worker(lk):
    # the operator with boots up on the console edge, on a 32 by 24 canvas (the engine puts it at 13,2)
    im = Image.new('RGBA', (32, 24), (0, 0, 0, 0))
    im.alpha_composite(W.operator(lk, 'mug'), (0, 0))
    im.alpha_composite(W.boots_up(), (16, 7))
    return im


def room_pictures():
    out, data = {}, {}
    for size, items in ROOM_ITEMS.items():
        cw, ch, pairs = SIZES[size]
        for night, suffix in ((False, ''), (True, '_night')):
            im, door, brd = MR.bay_full(cw, ch, items, night, EMBLEM[size], 0 if size == 'R4' else 1)
            out['room_%s%s' % (size, suffix)] = im
        data[size] = {'w': cw, 'h': ch, 'wall': W.WALL_T, 'door_x': door, 'door_w': 32, 'board': list(brd),
                      'pairs': pairs, 'desks': 4 if pairs == 2 else 2}
    return out, data


def path_tile(vertical):
    # swept concrete with a yellow line on both edges (two rows of it make a lane with a centre line)
    im, d = A.canvas(T, T)
    d.rectangle([0, 0, 15, 15], fill=A.hexc('8a9098'))
    for k in range(0, 16, 4):
        d.line([(0, k), (15, k)] if not vertical else [(k, 0), (k, 15)], fill=A.hexc('848a92'))
    if vertical:
        d.line([(0, 0), (0, 15)], fill=W.HAZ_Y)
        d.line([(15, 0), (15, 15)], fill=W.HAZ_Y)
    else:
        d.line([(0, 0), (15, 0)], fill=W.HAZ_Y)
        d.line([(0, 15), (15, 15)], fill=W.HAZ_Y)
    return im


def banner():
    # 4 by 1 tiles: a red and white tape with the words CHANGE FREEZE (pixel text), for Friday after 16:00
    im, d = A.canvas(64, 16)
    d.rectangle([0, 2, 63, 13], fill=A.hexc('e8e4d0'), outline=A.INK)
    for x in range(-4, 64, 8):
        d.polygon([(x, 13), (x + 4, 13), (x + 8, 2), (x + 4, 2)], fill=A.hexc('d03828'))
    d.rectangle([5, 4, 58, 11], fill=A.hexc('e8e4d0'))
    MR.pixtext(d, 6 + (52 - MR.text_w('CHANGE FREEZE')) // 2, 6, 'CHANGE FREEZE', A.hexc('b02418'))
    return im, []


def mouse_frame(f):
    im = MR.mouse()
    if f == 1:
        from PIL import ImageDraw
        d = ImageDraw.Draw(im)
        d.line([(0, 3), (2, 3)], fill=A.hexc('d08a98'))
    return im


def landmark_defs():
    """name, stem, drawing, tiles, order, anchors, extras. The anchors are refs of the engine (left, right, top,
    bottom, centre, gate, each with +n or -n tiles): row is one row of rooms, rows is more than one."""
    def a(x, y):
        return {'row': [x, y], 'rows': [x, y]}
    pz = lambda: LM.pizza(2)
    return [
        ('map table', 'map_table', LM.map_table, (8, 5), 1, a('centre-4', 'top+6'),
         {'main': True, 'hover': 'map', 'night': False}),
        ('coffee urn', 'urn', LM.coffee_urn, (2, 2), 2, a('left+3', 'top+4'), {'hover': 'fuel'}),
        ('pizza boxes', 'pizza', pz, (2, 3), 3, a('left+6', 'top+4'),
         {'hover': 'pizza', 'night': False, 'count': True}),
        ('radar dish', 'radar', None, (2, 3), 4, a('right-13', 'top+4'),
         {'hover': 'radar', 'night': False, 'frames': 3, 'frame_key': 'any_working'}),
        ('siren lamp', 'siren', lambda: LM.siren(False), (2, 2), 5, a('right-10', 'top+4'), {'hover': 'siren', 'siren': True}),
        ('pneumatic tube', 'tube', LM.tube, (3, 3), 6, a('right-7', 'top+4'), {'hover': 'tube'}),
        ('bunk', 'bunk', LM.bunk, (4, 3), 7, a('left+3', 'top+11'), {'hover': 'oncall'}),
        ('lockers', 'lockers', LM.lockers, (5, 2), 8, a('left+3', 'top+15'), {}),
        ('server rack', 'rack', LM.server_rack, (2, 3), 9, a('right-13', 'top+10'), {'hover': 'rack'}),
        ('shredder', 'shredder', LM.shredder, (3, 2), 10, a('right-10', 'top+10'), {'hover': 'postmortems'}),
        ('red button', 'button', LM.red_button, (2, 2), 11, a('right-10', 'top+13'), {'hover': 'button'}),
        ('server rack two', 'rack', LM.server_rack, (2, 3), 12, a('right-6', 'top+10'), {'hover': 'rack'}),
        ('blast door', 'blast', LM.blast_door, (4, 3), 13, a('centre-14', 'top+3'), {'hover': 'prod'}),
        ('exit sign', 'exit', LM.exit_sign, (2, 1), 14, a('centre+8', 'top+3'), {'hover': 'exit'}),
        ('work table', 'worktable', MR.work_table, (3, 2), 15, a('left+3', 'top+7'), {}),
        ('work table two', 'worktable', MR.work_table, (3, 2), 16, a('centre-9', 'top+3'), {}),
        ('easel', 'easel', MR.easel, (3, 2), 17, a('right-13', 'bottom-8'), {}),
        ('easel two', 'easel', MR.easel, (3, 2), 18, a('centre+11', 'top+3'), {}),
        ('lockers two', 'lockers', LM.lockers, (5, 2), 19, a('right-13', 'top+16'), {}),
        ('cable drum', 'drum', LM.cable_drum, (2, 2), 20, a('left+3', 'bottom-8'), {'hover': 'drum'}),
        ('supply boxes', 'supply', MR.supply_boxes, (2, 2), 21, a('left+6', 'bottom-8'), {}),
        ('supply boxes two', 'supply', MR.supply_boxes, (2, 2), 22, a('right-9', 'bottom-8'), {}),
        ('barriers', 'barriers', LM.barriers, (4, 1), 23, a('left+3', 'bottom-5'), {}),
        ('barriers two', 'barriers', LM.barriers, (4, 1), 24, a('right-9', 'bottom-5'), {}),
        ('work table three', 'worktable', MR.work_table, (3, 2), 25, a('right-13', 'bottom-5'), {}),
        ('work table four', 'worktable', MR.work_table, (3, 2), 26, a('left+8', 'bottom-5'), {}),
        ('fern one', 'fern', lambda: BAY.fern(False), (2, 3), 27, a('left+1', 'top+4'), {'night_fern': True}),
        ('fern two', 'fern', lambda: BAY.fern(False), (2, 3), 28, a('right-3', 'top+4'), {'night_fern': True}),
        ('fern three', 'fern', lambda: BAY.fern(False), (2, 3), 29, a('centre-14', 'bottom-6'), {'night_fern': True}),
        ('fern four', 'fern', lambda: BAY.fern(False), (2, 3), 30, a('right-6', 'bottom-6'), {'night_fern': True}),
        ('incident board', 'incident', LM.incident_board, (6, 2), 31, a('gate-3', 'bottom-6'),
         {'role': 'gate_sign', 'hover': 'incident', 'night': False}),
        ('change freeze', 'freeze', banner, (4, 1), 32, a('centre-2', 'top+3'),
         {'when': 'friday_late', 'hover': 'friday_deploy', 'night': False}),
    ]


def night_img(im, stem_is_fern=False):
    return W.tint(im, (0.62, 0.78, 0.60), (10, 6, 8)) if stem_is_fern else W.tint(im)


def parts():
    out, lms = {}, []
    rnd = random.Random(21)
    g = W.concrete(128, 128, rnd)
    out['ground'] = g
    out['ground_night'] = W.tint(g)
    for nm, vert in (('floor_h', False), ('floor_v', True)):
        out[nm] = path_tile(vert)
        strip = Image.new('RGBA', (T, 8 * T) if vert else (8 * T, T))
        for k in range(8):
            strip.paste(out[nm], (0, k * T) if vert else (k * T, 0))
        out[nm + '8'] = strip
    for night, sfx in ((False, ''), (True, '_night')):
        out['wall_top' + sfx + '_8'] = MR.wall_strip(night, 8)
        out['wall_top' + sfx + '_1'] = MR.wall_strip(night, 1)
        out['wall_bottom' + sfx + '_1'] = W.wall_bottom(night)
        out['wall_bottom' + sfx + '_8'] = W.wall_bottom(night, 8)
        out['wall_side' + sfx + '_1'] = W.wall_side(night)
        out['wall_side' + sfx + '_8'] = W.wall_side(night, 8)
    out['vault_open'] = W.vault('open')
    out['vault_shut'] = W.vault('shut')
    pics, rdata = room_pictures()
    out.update(pics)
    out['glow_door'] = PT.glow_door()
    out['desk'] = desk_part()
    out['screens_0'] = screen_part('lit0', 'working')
    out['screens_1'] = screen_part('lit1', 'working')
    out['screens_red'] = screen_part('red', 'needs you')
    out['screens_blue'] = screen_part('blue', 'done')
    out['screens_dim'] = screen_part('dim', 'idle')
    out['screens_off'] = screen_part('off', 'off')
    out['chair'] = A.chair(22)
    out['chair_headset'] = W.chair_headset(22)
    for k in ('bubble', 'tick', 'mug2', 'zzz'):
        out['mark_' + k] = A.mark(k)
    for i in range(LOOKS):
        lk = W.look(i)
        for pose in ('sit_0', 'sit_1', 'wave_0', 'wave_1', 'done', 'mug'):
            if pose == 'mug':
                out['worker_L%d_%s' % (i, pose)] = idle_worker(lk)
            elif pose.startswith('sit') or pose.startswith('wave'):
                out['worker_L%d_%s' % (i, pose)] = W.operator(lk, pose[:-2], int(pose[-1]))
            else:
                out['worker_L%d_%s' % (i, pose)] = W.operator(lk, pose)
    for f in (0, 1):
        out['nofar_%d' % f] = PT.nofar(f)
        out['mouse_%d' % f] = mouse_frame(f)
    out['lamp_off'] = MR.emergency_lamp(False)
    out['lamp_on'] = MR.emergency_lamp(True)
    from place_war_room import red_pool
    out['red_pool'] = red_pool()
    for (name, stem, fn, tiles, order, anc, ex) in landmark_defs():
        entry = {'name': name, 'part': stem, 'tiles': list(tiles), 'order': order, 'anchor': anc}
        for k in ('main', 'role', 'when', 'hover'):
            if k in ex:
                entry[k] = ex[k]
        life = []
        if ex.get('frames'):
            for f in range(ex['frames']):
                out['%s_%d' % (stem, f)] = LM.radar(f)[0]
            entry['part'] = stem + '_0'
            entry['variants'] = {'row': {'stem': stem, 'tiles': list(tiles)}, 'rows': {'stem': stem, 'tiles': list(tiles)}}
            life.append({'key': ex['frame_key'], 'frames': ['_1', '_2'], 'still': '_0', 'hover': ex['hover']})
        elif ex.get('count'):
            for n in range(6):
                out['%s%d' % (stem, n)] = LM.pizza(n)[0]
            entry['part'] = stem + '2'
            life.append({'key': COUNT_KEY, 'count': {'stem': stem, 'max': 5}})
        else:
            if stem not in out:
                im, tx = fn()
                out[stem] = im
                if tx:
                    TEXTS[stem] = tx
                if ex.get('night', True):
                    out[stem + '_n'] = night_img(im, ex.get('night_fern', False))
                    if tx:
                        TEXTS[stem + '_n'] = tx
            if ex.get('night', True) and stem + '_n' in out:
                life.append({'key': 'night', 'swap': stem + '_n'})
        if ex.get('siren'):
            im, tx = LM.siren(True)
            out['siren_on'] = im
            life.append({'key': 'burn_high', 'swap': 'siren_on', 'hover': 'siren_on'})
        if life:
            entry['life'] = life
        lms.append(entry)
    return out, lms, rdata


def rooms(rdata):
    out = []
    for size in ('R2', 'R4'):
        c = rdata[size]
        n = c['desks']
        slots = [[32 + (i // 2) * 128 + (i % 2) * 48, (1 + W.WALL_T) * T] for i in range(n)]
        out.append({'desks': n, 'w': c['w'], 'h': c['h'], 'wall': c['wall'], 'slots': slots, 'door_x': c['door_x'],
                    'door_w': c['door_w'], 'board': c['board'],
                    'picture': {'day': 'room_' + size, 'night': 'room_%s_night' % size},
                    'door_glow': {'part': 'glow_door', 'dx': -8, 'dy': 0}, 'furniture': []})
    return out


DEMO_ROOMS = [
    {'name': 'burnmon', 'desks': [
        {'plate': 'Claude Code', 'agent': True, 'status': 'working', 'mins': 0, 'addr': 'demo:1'},
        {'plate': 'Codex', 'agent': True, 'status': 'working', 'mins': 0, 'addr': 'demo:2'},
        {'plate': 'Copilot CLI', 'agent': True, 'status': 'blocked', 'mins': 4, 'addr': 'demo:3'},
        {'plate': 'Claude Code 2', 'agent': True, 'status': 'done', 'mins': 0, 'addr': 'demo:4'}]},
    {'name': 'groundwork', 'desks': [
        {'plate': 'Claude Code', 'agent': True, 'status': 'idle', 'mins': 14, 'addr': 'demo:5'},
        {'plate': 'Hermes', 'agent': True, 'status': 'idle', 'mins': 75, 'addr': 'demo:6'}]},
    {'name': 'website', 'desks': [
        {'plate': 'pwsh', 'agent': False, 'status': '', 'mins': 0, 'addr': 'demo:7'},
        {'plate': 'Claude Code', 'agent': True, 'status': 'blocked', 'mins': 1, 'addr': 'demo:8'}]},
]


def place_dict(lms, rdata):
    return {
        'schema': 0, 'name': FOLDER, 'kind': 'place', 'tile': T, 'scales': L.SCALES,
        'title': 'War room', 'author': 'ZeroNonsense.dev', 'licence': 'CC0',
        'credits': [{'source': 'drawn for ZND by tools/station_atlas/place_war_room_kit.py (every part)', 'licence': 'CC0'}],
        'preview': 'preview.png', 'worker_px_1x': 22,
        'ground': {'day': 'ground', 'night': 'ground_night'},
        'outside': None,
        'edge': {'inset': 0,
                 'top': {'rows': 3, 'one': 'wall_top_1', 'eight': 'wall_top_8', 'night_one': 'wall_top_night_1',
                         'night_eight': 'wall_top_night_8'},
                 'bottom': {'one': 'wall_bottom_1', 'eight': 'wall_bottom_8', 'night_one': 'wall_bottom_night_1',
                            'night_eight': 'wall_bottom_night_8'},
                 'side': {'one': 'wall_side_1', 'eight': 'wall_side_8', 'night_one': 'wall_side_night_1',
                          'night_eight': 'wall_side_night_8'},
                 'corner': None,
                 'gate': {'from': -4, 'w': 8, 'open': 'vault_open', 'shut': 'vault_shut', 'sign': 'shut_lift'}},
        'paths': {'h': {'one': 'floor_h', 'eight': 'floor_h8'}, 'v': {'one': 'floor_v', 'eight': 'floor_v8'}},
        'layout': {'room_gap': 2, 'margin': 2, 'one_row_extra': 6, 'rows_extra': 2,
                   'rule': 'try one row and more rows at each whole scale from 6 down to 1; keep the largest scale, fewer rows win a tie'},
        'rooms': rooms(rdata),
        'desk': {'at': {'chair': [10, 6], 'sit': [13, 2], 'lean': [13, 2], 'stand': [31, 15], 'desk': [2, 17],
                        'monitor': [-10, -14], 'empty': [22, 10]},
                 'parts': {'desk': 'desk', 'chair': 'chair', 'monitor_on': ['screens_0', 'screens_1'], 'monitor_off': 'screens_off'},
                 'keyboard': {'x': 15, 'y': 22, 'w': 11, 'h': 3},
                 'plate': {'x': 1, 'y': 36, 'w': 46, 'h': 12},
                 'hit': {'x': 0, 'y': -2, 'w': 48, 'h': 50},
                 'none': {'x': 0, 'y': 10, 'w': 44},
                 'more': {'x': 2, 'y': 20, 'w': 44, 'hit': {'x': 0, 'y': 14, 'w': 48, 'h': 16}},
                 'life': []},
        'workers': {'looks': LOOKS, 'part': 'worker_L{look}_{pose}',
                    'state': {
                        'working': {'poses': ['sit_0', 'sit_1'], 'at': 'sit', 'monitor': True},
                        'blocked': {'poses': ['wave_0', 'wave_1'], 'at': 'stand', 'mark': 'bubble', 'screen': 'screens_red'},
                        'done': {'poses': ['done'], 'at': 'stand', 'mark': 'tick', 'screen': 'screens_blue'},
                        'idle': {'poses': ['mug'], 'at': 'lean', 'screen': 'screens_dim',
                                 'steps': [{'after_s': 600, 'mark': 'mug2'}, {'after_s': 3600, 'mark': 'zzz'}]}},
                    'no_agent': {'part': 'chair_headset', 'at': 'empty', 'chair': False}},
        'marks': {'bubble': {'part': 'mark_bubble', 'at': [31, -1]}, 'tick': {'part': 'mark_tick', 'at': [31, -1]},
                  'zzz': {'part': 'mark_zzz', 'at': [12, -14]}, 'mug2': {'part': 'mark_mug2', 'at': [30, 4]}},
        'landmarks': lms,
        'props': {'part': 'prop_{kind}', 'per_landmark': 1, 'clusters': {}, 'kinds': {}},
        'lamps': {'day': 'lamp_off', 'night': 'lamp_on', 'tiles': [1, 2],
                  'pool': {'part': 'red_pool', 'dx': -24, 'dy': 2}, 'spots': 'block_corners', 'hover': 'night'},
        'mover': {'frames': ['mouse_0', 'mouse_1'], 'stay_ticks': 10, 'hover': 'mouse',
                  'spots': [{'landmark': 'server rack', 'dx': -8, 'dy': 36},
                            {'landmark': 'map table', 'dx': 20, 'dy': 82},
                            {'landmark': 'coffee urn', 'dx': -10, 'dy': 26},
                            {'landmark': 'bunk', 'dx': 34, 'dy': 36},
                            {'free_desk': True, 'dx': 4, 'dy': 8}]},
        'nofar': {'frames': ['nofar_0', 'nofar_1'], 'path': 'main_row', 'sweep_key': 'all_idle',
                  'sweep_lines': ['sweeping the lanes', 'nothing here but dust'],
                  'key_lines': {'burn_high': 'siren_on', 'night': 'night', 'friday_late': 'friday_deploy'}},
        'ink': {'board': '#14181e', 'small': '#4a5260', 'keyboard': '#20262e'},
        'demo': {'keys': ['burn_high'], 'rooms': DEMO_ROOMS},
        'lines': ['all quiet on prod', 'who has the pager', 'it is always the cache', 'holding the line',
                  'coffee level: critical', 'nobody panic'],
        'gags': {
            'friday_deploy': 'change freeze', 'shut_lift': 'back in 5 min (since HH:MM)',
            'map': 'one marker per space', 'radar': 'the dish turns while an agent works',
            'siren': 'the siren waits for a high burn', 'siren_on': 'the burn is high: the siren turns',
            'fuel': 'fuel', 'postmortems': 'the bin holds the postmortems', 'incident': 'days since the last incident: 0',
            'button': 'do not', 'rack': 'a bucket under a drip', 'prod': 'prod', 'oncall': 'on call',
            'pizza': 'a box for each working agent', 'tube': 'escalations', 'exit': 'the exit sign points at a wall',
            'drum': 'cable, wound on', 'night': 'emergency light is on', 'mouse': 'the bunker mouse moves now and then',
        },
    }


def write_scales(out, texts, place, scales, final):
    kit = L.kit_dir(FOLDER)
    os.makedirs(kit, exist_ok=True)
    plist, images = {}, []
    for key, im in sorted(out.items()):
        pat = '%s_s{s}.png' % key
        plist[key] = {'file': pat, 'w': im.width, 'h': im.height}
        if texts.get(key):
            plist[key]['texts'] = [[a, b, c, e, t, '#%02x%02x%02x' % tuple(col[:3])] for (a, b, c, e, t, col) in texts[key]]
        for s in L.SCALES:
            name = pat.replace('{s}', str(s))
            images.append(name)
            if s in scales:
                im.resize((im.width * s, im.height * s), Image.NEAREST).save(os.path.join(kit, name), optimize=True)
    written = len(scales) * len(out)
    if final:
        mock = Image.open(MOCK).convert('RGB')
        mock.resize((320, 180), Image.NEAREST).save(os.path.join(kit, 'preview.png'), optimize=True)
        images.append('preview.png')
        place = dict(place)
        place['retired_files'] = []
        place['parts'] = plist
        place['images'] = sorted(images)
        with open(os.path.join(kit, 'place.json'), 'w', encoding='ascii', newline='') as f:
            f.write(json.dumps(place, indent=1) + chr(10))
        scene = {'schema': 0, 'name': place['name'], 'kind': 'place', 'title': place['title'], 'preview': 'preview.png',
                 'place': 'place.json', 'credits': place['credits']}
        with open(os.path.join(kit, 'scene.json'), 'w', encoding='ascii', newline='') as f:
            f.write(json.dumps(scene, indent=1) + chr(10))
        written += 3
    print('scales', sorted(scales), 'parts', len(out), 'files written', written, 'final' if final else '')


def main(argv):
    scales = [1, 2, 3, 4, 5, 6]
    if '--scales' in argv:
        scales = [int(x) for x in argv[argv.index('--scales') + 1].split(',')]
    out, lms, rdata = parts()
    write_scales(out, TEXTS, place_dict(lms, rdata), scales, '--final' in argv)


if __name__ == '__main__':
    if '--check' in sys.argv:
        bad = L.check(FOLDER)
        for b in bad:
            print('PROBLEM', b)
        print('manifest check:', 'ok' if not bad else '%d problems' % len(bad))
        sys.exit(1 if bad else 0)
    main(sys.argv)

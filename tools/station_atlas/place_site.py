# The site place (night run NR, turn NR.07, block G; the drawings are from run SE). Run from this folder:
#   python -B place_site.py            writes the kit and place.json into herdr-app\scenes\site-place
#   python -B place_site.py --check    the manifest check (every part file at every scale, place.json keys)
# The engine in herdr-app\mods\station\main.js has no scene name and no part name: everything a place
# is lives in the place dict below, written as place.json. All parts are drawn in place_art.py and
# place_things.py for ZND, CC0 (no pack was on disk). Shared code: place_lib.py. Needs Pillow. LF, pure ASCII.
import os, random, sys
from PIL import Image, ImageDraw
import place_lib as L
import place_art as A
import place_things as P
import build_place_site as B

T = L.T
FOLDER = 'site-place'
MOCK = B.OUT_DIR + '/2026-12-06_site_place_mock_1920.png'
WORKER_POSES = ['sit_0', 'sit_1', 'wave_0', 'wave_1', 'done', 'mug']
PROPS = ['barrel', 'cones', 'sandbags', 'planks', 'wheelbarrow', 'bricks']
TEXTS = {}   # part name -> the sign texts the engine draws as text: (x, y, w, h, text, colour)


def wall_items(size):
    if size == 'C4':
        return [P.win, P.board, P.drawings, P.clock, P.aid, P.hooks, P.shelf, P.win]
    return [P.win, P.board, P.clock, P.hooks]


def parts():
    """name -> image at 1x, and the room data"""
    out, cabins = {}, {}
    rnd = random.Random(7)
    g = B.ground(160, 160, rnd)
    out['ground'] = g
    out['ground_night'] = B.night_ground(g)
    for nm, vert in (('plank_h', False), ('plank_v', True)):
        im = Image.new('RGBA', (T, T))
        B.plank(im, 0, 0, vert)
        out[nm] = im
    fim = Image.new('RGBA', (3 * T, 3 * T))
    B.fence(ImageDraw.Draw(fim), 3, 3, (10, 11))
    out['fence_h'] = L.tile_of(fim, 1, 0)
    sim = Image.new('RGBA', (T, T))
    B.fence_side(ImageDraw.Draw(sim), 0, 0)
    out['fence_v'] = sim
    # strips of 8 tiles, so a long fence or path is a few images (the engine keeps under 300)
    for nm in ('plank_h', 'plank_v', 'fence_h', 'fence_v'):
        base = out[nm]
        horiz = nm.endswith('_h')
        strip = Image.new('RGBA', (8 * T, T) if horiz else (T, 8 * T))
        for k in range(8):
            strip.paste(base, (k * T, 0) if horiz else (0, k * T))
        out[nm + '8'] = strip
    for size in ('C2', 'C4'):
        cw, ch, pairs = B.SIZES[size]
        for night_on, suffix in ((False, ''), (True, '_night')):
            cab, floor, door, brd = A.cabin(cw, ch, wall_items(size), night_on)
            out['cabin_%s%s' % (size, suffix)] = cab
        n = 4 if size == 'C4' else 2
        slots = [[32 + (i // 2) * 128 + (i % 2) * 48, (1 + A.WALL_T) * T] for i in range(n)]
        cabins[size] = {'w': cw, 'h': ch, 'wall': A.WALL_T, 'slots': slots, 'door_x': door, 'door_w': 32,
                        'board': list(brd), 'pairs': pairs}
    out['desk'] = A.desk()
    out['monitor_off'] = A.monitor(None)
    out['monitor_0'] = A.monitor(0)
    out['monitor_1'] = A.monitor(1)
    out['chair'] = A.chair(22)
    out['chair_empty'] = A.chair_empty(22)
    out['gate_open'] = P.gate_open()[0]
    out['gate_shut'] = P.gate_shut()[0]
    out['pool'] = P.pool()
    out['glow_door'] = P.glow_door()
    for k in ('bubble', 'tick', 'mug2', 'zzz'):
        out['mark_' + k] = A.mark(k)
    for i in range(8):
        lk = A.look(i)
        for pose in WORKER_POSES:
            if pose.startswith('sit'):
                im = A.worker(lk, 'sit', int(pose[-1]))
            elif pose.startswith('wave'):
                im = A.worker(lk, 'wave', int(pose[-1]))
            else:
                im = A.worker(lk, pose)
            out['worker_L%d_%s' % (i, pose)] = im
    for f in (0, 1):
        out['nofar_%d' % f] = P.nofar(f)
    out['plant'] = A.plant(30)
    out['cabinet'] = A.cabinet()
    out['pole_off'] = P.pole(False)
    out['pole_on'] = P.pole(True)
    out['generator'] = P.generator(False)[0]
    out['generator_smoke'] = P.generator(True)[0]
    for jib in (8, 12):
        for f in (0, 1, 2):
            out['crane_%d_%d' % (jib, f)] = P.crane(f, jib)[0]
    for f in (0, 1):
        out['mixer_%d' % f] = P.mixer(f)[0]
    for nm, fn in (('container', P.container), ('toilet', P.toilet), ('skip', P.skip), ('hole', P.hole),
                   ('picnic', P.picnic), ('excavator', P.excavator), ('pallets', P.pallets),
                   ('puddle', P.puddle), ('crate', P.crate), ('gate_board', P.gate_board)):
        out[nm] = fn()[0]
        TEXTS[nm] = fn()[1]
    out['coffee'] = P.coffee()
    out['pigeon_0'] = P.pigeon()[0]
    out['pigeon_1'] = out['pigeon_0'].transpose(Image.FLIP_LEFT_RIGHT)
    for k in PROPS:
        out['prop_' + k] = P.prop(k)
    return out, cabins


def rooms(cabins):
    """The rooms of the place, smallest first. A room has its size, desk slots, door, name board spot,
    the baked picture (day and night), the door glow and the free standing furniture; furniture y is
    relative to the floor line (the room height less one tile)."""
    out = []
    for size in ('C2', 'C4'):
        c = cabins[size]
        if c['pairs'] == 1:
            furn = [{'part': 'plant', 'x': 17, 'y': -30}, {'part': 'cabinet', 'x': 128, 'y': -30}]
        else:
            furn = [{'part': 'plant', 'x': 17, 'y': -30}, {'part': 'plant', 'x': 129, 'y': -30},
                    {'part': 'cabinet', 'x': 144, 'y': -30}]
        out.append({'desks': len(c['slots']), 'w': c['w'], 'h': c['h'], 'wall': c['wall'], 'slots': c['slots'],
                    'door_x': c['door_x'], 'door_w': c['door_w'], 'board': c['board'],
                    'picture': {'day': 'cabin_' + size, 'night': 'cabin_%s_night' % size},
                    'door_glow': {'part': 'glow_door', 'dx': -8, 'dy': 0}, 'furniture': furn})
    return out


def landmarks():
    """name, part, tiles, order, anchors (row = one row plan, rows = more), and what moves."""
    def a(row, rows):
        return {'row': row, 'rows': rows}
    return [
        {'name': 'crane', 'part': 'crane_12_0', 'tiles': [12, 4], 'order': 1, 'main': True,
         'anchor': a(['left+1', 'top+1'], ['left+1', 'top+1']),
         'variants': {'row': {'stem': 'crane_12', 'tiles': [12, 4]}, 'rows': {'stem': 'crane_8', 'tiles': [8, 4]}},
         'life': [{'key': 'any_working', 'frames': ['_0', '_1', '_2', '_1'], 'still': '_0'}],
         'rule': 'top left corner of the inside; jib 8 tiles when the plan is two rows; the hook swings while any agent works'},
        {'name': 'container', 'part': 'container', 'tiles': [5, 2], 'order': 2,
         'anchor': a(['right-8', 'top+1'], ['right-7', 'top+1']), 'rule': 'top right corner'},
        {'name': 'pallets', 'part': 'pallets', 'tiles': [2, 2], 'order': 3,
         'anchor': a(['right-7', 'top+4'], ['right-6', 'top+4']), 'rule': 'beside the container'},
        {'name': 'skip', 'part': 'skip', 'tiles': [3, 2], 'order': 4,
         'anchor': a(['left+1', 'top+6'], ['left+1', 'top+9']), 'rule': 'left side, away from the rooms'},
        {'name': 'excavator', 'part': 'excavator', 'tiles': [6, 3], 'order': 5,
         'anchor': a(['right-9', 'bottom-4'], ['right-8', 'bottom-4']), 'rule': 'bottom right corner'},
        {'name': 'hole', 'part': 'hole', 'tiles': [3, 3], 'order': 6,
         'anchor': a(['centre+8', 'top+3'], ['right-6', 'bottom-9']), 'rule': 'right of the middle, three cones round it'},
        {'name': 'mixer', 'part': 'mixer_0', 'tiles': [3, 3], 'order': 7,
         'anchor': a(['centre-1', 'top+1'], ['right-5', 'bottom-13']),
         'life': [{'key': 'all_working', 'loop': {'part': 'mixer_1', 'period': 700}}],
         'rule': 'free ground, turns while every agent works'},
        {'name': 'picnic', 'part': 'picnic', 'tiles': [3, 2], 'order': 8,
         'anchor': a(['centre-10', 'top+2'], ['left+1', 'bottom-4']), 'rule': 'a break spot'},
        {'name': 'toilet', 'part': 'toilet', 'tiles': [3, 3], 'order': 9,
         'anchor': a(['left+7', 'bottom-4'], ['left+1', 'bottom-8']), 'rule': 'beside the picnic table'},
        {'name': 'coffee', 'part': 'coffee', 'tiles': [2, 2], 'order': 10,
         'anchor': a(['left+11', 'bottom-3'], ['left+5', 'bottom-3']), 'rule': 'beside the toilet'},
        {'name': 'generator', 'part': 'generator', 'tiles': [2, 3], 'order': 11,
         'anchor': a(['gate-6', 'bottom-4'], ['left+1', 'bottom-12']),
         'life': [{'key': 'burn_high', 'swap': 'generator_smoke', 'hover': 'burn_high'}],
         'rule': 'near the gate, smokes at burn_high'},
        {'name': 'gate_board', 'part': 'gate_board', 'tiles': [4, 2], 'order': 12, 'role': 'gate_sign',
         'anchor': a(['gate+7', 'bottom-3'], ['gate+7', 'bottom-3']), 'rule': 'near the gate'},
        {'name': 'crate', 'part': 'crate', 'tiles': [2, 1], 'order': 13, 'when': 'friday_late', 'hover': 'friday_crate',
         'anchor': a(['gate+5', 'bottom-3'], ['right-9', 'bottom-3']), 'rule': 'by the gate, only on a Friday after 16:00'},
        {'name': 'puddle', 'part': 'puddle', 'tiles': [2, 1], 'order': 14, 'cls': 'life',
         'anchor': a(['gate+8', 'bottom-5'], ['right-8', 'top+7']), 'rule': 'on the way to the gate'},
    ]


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


def place_dict(cabins):
    return {
        'schema': 0, 'name': FOLDER, 'kind': 'place', 'tile': T, 'scales': L.SCALES,
        'title': 'Site', 'author': 'ZeroNonsense.dev', 'licence': 'CC0',
        'credits': [{'source': 'drawn for ZND by tools/station_atlas/place_site.py (every part)', 'licence': 'CC0'}],
        'preview': 'preview.png', 'worker_px_1x': 22,
        'ground': {'day': 'ground', 'night': 'ground_night'},
        'outside': None,
        'edge': {'inset': 0,
                 'top': {'one': 'fence_h', 'eight': 'fence_h8'},
                 'bottom': {'one': 'fence_h', 'eight': 'fence_h8'},
                 'side': {'one': 'fence_v', 'eight': 'fence_v8'},
                 'corner': None,
                 'gate': {'from': -1, 'w': 4, 'open': 'gate_open', 'shut': 'gate_shut', 'sign': 'shut_gate'}},
        'paths': {'h': {'one': 'plank_h', 'eight': 'plank_h8'}, 'v': {'one': 'plank_v', 'eight': 'plank_v8'}},
        'layout': {'room_gap': 2, 'margin': 2, 'one_row_extra': 6, 'rows_extra': 2,
                   'rule': 'try one row and more rows at each whole scale from 6 down to 1; keep the largest scale, fewer rows win a tie'},
        'rooms': rooms(cabins),
        'desk': {'at': {'chair': [9, 6], 'sit': [12, 2], 'lean': [12, 1], 'stand': [31, 15], 'desk': [2, 18],
                        'monitor': [4, 10], 'empty': [26, 14]},
                 'parts': {'desk': 'desk', 'chair': 'chair', 'monitor_on': ['monitor_0', 'monitor_1'], 'monitor_off': 'monitor_off'},
                 'keyboard': {'x': 16, 'y': 22, 'w': 12, 'h': 3},
                 'plate': {'x': 1, 'y': 36, 'w': 46, 'h': 12},
                 'hit': {'x': 0, 'y': -2, 'w': 48, 'h': 50},
                 'none': {'x': 0, 'y': 10, 'w': 44},
                 'more': {'x': 2, 'y': 20, 'w': 44, 'hit': {'x': 0, 'y': 14, 'w': 48, 'h': 16}},
                 'life': []},
        'workers': {'looks': 8, 'part': 'worker_L{look}_{pose}',
                    'state': {
                        'working': {'poses': ['sit_0', 'sit_1'], 'at': 'sit', 'monitor': True},
                        'blocked': {'poses': ['wave_0', 'wave_1'], 'at': 'stand', 'mark': 'bubble'},
                        'done': {'poses': ['done'], 'at': 'stand', 'mark': 'tick'},
                        'idle': {'poses': ['mug'], 'at': 'lean',
                                 'steps': [{'after_s': 600, 'mark': 'mug2'}, {'after_s': 3600, 'mark': 'zzz'}]}},
                    'no_agent': {'part': 'chair_empty', 'at': 'empty', 'chair': False}},
        'marks': {'bubble': {'part': 'mark_bubble', 'at': [31, -1]}, 'tick': {'part': 'mark_tick', 'at': [31, -1]},
                  'zzz': {'part': 'mark_zzz', 'at': [12, -14]}, 'mug2': {'part': 'mark_mug2', 'at': [30, 4]}},
        'landmarks': landmarks(),
        'props': {'part': 'prop_{kind}', 'per_landmark': 1, 'clusters': B.CLUSTERS, 'kinds': B.CLUSTER_PROPS},
        'lamps': {'day': 'pole_off', 'night': 'pole_on', 'tiles': [1, 2], 'pool': {'part': 'pool', 'dx': -32, 'dy': 8},
                  'spots': 'block_corners', 'hover': 'night'},
        'mover': {'frames': ['pigeon_0', 'pigeon_1'], 'stay_ticks': 10, 'hover': 'pigeon',
                  'spots': [{'edge': 'top', 'from': 2, 'every': 4, 'to': 'right-3', 'dx': 1, 'dy': 0}]},
        'nofar': {'frames': ['nofar_0', 'nofar_1'], 'path': 'main_row', 'sweep_key': 'all_idle',
                  'sweep_lines': ['sweeping, as every day', 'nothing here but dust'],
                  'key_lines': {'burn_high': 'burn_high', 'night': 'night', 'friday_late': 'friday_crate'}},
        'ink': {'board': '#2a1e10', 'small': '#6a4a28', 'keyboard': '#3a424e'},
        'demo': {'keys': ['burn_high'], 'rooms': DEMO_ROOMS},
        'lines': ['mind the cones', 'hard hats on', 'found a bolt', 'coffee is cold', 'the gate was open', 'nobody owns this puddle'],
        'gags': {
            'friday_crate': 'do not deploy', 'shut_gate': 'back in 5 min (since HH:MM)', 'toilet': 'occupied',
            'skip': 'legacy', 'hole': 'technical debt', 'gate_board': 'days since the last force push: 0',
            'burn_high': 'the generator smokes', 'night': 'floodlights on and the cabin windows glow',
            'pigeon': 'moves to another post now and then',
        },
    }


def main():
    out, cabins = parts()
    L.write_kit(FOLDER, out, TEXTS, place_dict(cabins), MOCK)


if __name__ == '__main__':
    if '--check' in sys.argv:
        bad = L.check(FOLDER)
        for b in bad:
            print('PROBLEM', b)
        print('manifest check:', 'ok' if not bad else '%d problems' % len(bad))
        sys.exit(1 if bad else 0)
    main()

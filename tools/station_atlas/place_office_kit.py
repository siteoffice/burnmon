# The office kit and place.json (night run NR, turn NR.10, step P.3, brief 5.1). Run from this folder:
#   python -B place_office_kit.py            writes the kit and place.json into herdr-app\scenes\office
#   python -B place_office_kit.py --check    the manifest check (every part file at every scale, the keys)
# The engine in herdr-app\mods\station\main.js has no scene name and no part name: everything the office
# is lives in the place dict below. The drawings are in place_office_art.py and place_office_more.py (own
# drawings, no pack, nothing downloaded); the shared code is place_lib.py. Needs Pillow. LF, pure ASCII.
import os, random, sys
from PIL import Image, ImageDraw
import place_lib as L
import place_art as A
import place_things as PT
import place_office_art as O
import place_office_more as M

T = L.T
FOLDER = 'office'
MOCK = 'C:/ZND/10_holding/04_assets/2026-12-06_office_mock_1920.png'
ROOM_ITEMS = {'R2': ['whiteboard', 'sticky notes', 'clock', 'coats'],
              'R4': ['whiteboard', 'sticky notes', 'clock', 'coats', 'binders', 'poster']}
SIZES = {'R2': (10, O.ROOM_T, 1), 'R4': (17, O.ROOM_T, 2)}
NIGHT_TINT = ((0.34, 0.40, 0.58), (6, 10, 24))
TEXTS = {}


def monitor_part(lit):
    # the monitor on a 24 by 24 canvas with a cool halo round a lit screen (the engine puts it at 4,10 less 6,6)
    im = Image.new('RGBA', (24, 24), (0, 0, 0, 0))
    if lit is not None:
        im.alpha_composite(O.screen_glow(), (-1, 2))
    im.alpha_composite(A.monitor(lit), (6, 6))
    return im


def desk_part():
    # the desk on a 32 by 27 canvas with a rubber duck and a mug on the top (the engine puts it at 2,9)
    im = Image.new('RGBA', (32, 27), (0, 0, 0, 0))
    im.alpha_composite(O.desk(), (0, 9))
    im.alpha_composite(O.personal('duck'), (15, 2))
    im.alpha_composite(O.mug_small(), (25, 8))
    return im


def room_pictures():
    """name -> image for the two rooms, day and night, with the free standing things baked in (so the
    night tint covers them): a monstera by the door, a filing cabinet, a door rug, a bin."""
    out, data = {}, {}
    for size, items in ROOM_ITEMS.items():
        cw, ch, pairs = SIZES[size]
        fy = (ch - 1) * T
        for night, suffix in ((False, ''), (True, '_night')):
            im, door, brd = O.room(cw, ch, items, night)
            things = [(O.monstera(34), 15, fy - 31), (A.cabinet(), 128 if pairs == 1 else 240, fy - 30),
                      (M.rug(), door - 4, fy - 15), (M.bin_small(), 112 if pairs == 1 else 224, fy - 14)]
            if pairs == 2:
                things.append((O.monstera(34), 133, (1 + O.WALL_T) * T + 18))
            for img, x, y in things:
                im.alpha_composite(O.night_tint(img, *NIGHT_TINT) if night else img, (x, y))
            out['room_%s%s' % (size, suffix)] = im
        data[size] = {'w': cw, 'h': ch, 'wall': O.WALL_T, 'door_x': door, 'door_w': 32, 'board': list(brd),
                      'pairs': pairs, 'desks': 4 if pairs == 2 else 2}
    return out, data


def landmark_defs():
    """name, part (or a (day, night) pair of images), tiles, order, anchors, extras. The anchors are refs of
    the engine (left, right, top, bottom, centre, gate, each with +n or -n tiles): row is one row of rooms."""
    def a(x, y):
        return {'row': [x, y], 'rows': [x, y]}
    return [
        ('coffee corner', 'coffee_corner', O.coffee_corner, (8, 4), 1, a('left+3', 'top+4'),
         {'main': True, 'hover': 'coffee', 'night': False,
          'variants': {'row': {'stem': 'coffee_corner', 'tiles': [8, 4]}, 'rows': {'stem': 'coffee_corner', 'tiles': [8, 4]}},
          'life': [{'key': 'any_working', 'frames': ['_1', '_2'], 'still': '_0', 'hover': 'coffee_steam'}]}),
        ('printer', 'printer', O.printer, (4, 2), 2, a('left+14', 'top+4'),
         {'hover': 'printer', 'smoke': True}),
        ('water cooler', 'water_cooler', O.water_cooler, (1, 2), 3, a('left+19', 'top+4'),
         {'hover': 'cooler', 'night': False,
          'variants': {'row': {'stem': 'water_cooler', 'tiles': [1, 2]}, 'rows': {'stem': 'water_cooler', 'tiles': [1, 2]}},
          'life': [{'key': 'all_working', 'frames': ['_1', '_2'], 'still': '_0'}]}),
        ('kanban wall', 'kanban', O.kanban_wall, (6, 4), 4, a('centre-3', 'top+4'), {'hover': 'kanban'}),
        ('server cupboard', 'server', O.server_cupboard, (4, 3), 5, a('right-16', 'top+4'), {'hover': 'cupboard'}),
        ('vending machine', 'vending', O.vending_machine, (2, 3), 6, a('right-10', 'top+4'), {'hover': 'vending'}),
        ('meeting room', 'meeting', O.meeting_room, (7, 5), 7, a('left+3', 'top+10'), {'hover': 'meeting'}),
        ('table tennis', 'tabletennis', O.table_tennis, (5, 3), 8, a('right-10', 'top+10'), {'hover': 'storage'}),
        ('sofa corner', 'sofa', M.sofa_corner, (5, 3), 9, a('left+14', 'top+11'), {'hover': 'sofa'}),
        ('low drawers', 'drawers', M.low_cabinets, (6, 2), 10, a('centre+5', 'top+4'), {}),
        ('low drawers two', 'drawers', M.low_cabinets, (6, 2), 11, a('left+22', 'top+13'), {}),
        ('column left', 'column', M.column, (1, 3), 12, a('centre-10', 'top+10'), {}),
        ('column right', 'column', M.column, (1, 3), 13, a('centre+11', 'top+10'), {}),
        ('monstera one', 'monstera', lambda: (O.monstera(34), []), (2, 3), 14, a('left+1', 'top+4'), {}),
        ('monstera two', 'monstera', lambda: (O.monstera(34), []), (2, 3), 15, a('right-3', 'top+4'), {}),
        ('ficus one', 'ficus', M.ficus, (2, 3), 16, a('left+12', 'top+9'), {}),
        ('ficus two', 'ficus', M.ficus, (2, 3), 17, a('right-6', 'top+9'), {}),
        ('legacy plants', 'legacy', O.legacy_plants, (4, 2), 18, a('left+3', 'bottom-4'), {'hover': 'legacy'}),
        ('lost property', 'lost', O.lost_property, (3, 2), 19, a('left+10', 'bottom-4'), {'hover': 'debt'}),
        ('reception desk', 'reception', O.reception_desk, (5, 2), 20, a('gate+6', 'bottom-4'), {'hover': 'reception'}),
        ('force push counter', 'counter', O.force_push_counter, (6, 2), 21, a('gate-11', 'bottom-4'),
         {'role': 'gate_sign', 'hover': 'counter'}),
        ('fern one', 'fern', M.fern, (2, 2), 22, a('right-4', 'bottom-4'), {}),
        ('fern two', 'fern', M.fern, (2, 2), 23, a('gate+13', 'bottom-4'), {}),
        ('cleaning cart', 'cart', None, (4, 3), 24, a('gate-3', 'bottom-9'),
         {'when': 'night', 'hover': 'cart', 'night': False}),
        ('deploy sign', 'deploy', O.sign_deploy, (3, 1), 25, a('right-16', 'top+7'),
         {'when': 'friday_late', 'hover': 'friday_deploy'}),
        ('bottle box', 'bottles', O.crate_bottles, (2, 1), 26, a('left+8', 'top+8'),
         {'when': 'friday_late', 'hover': 'friday_deploy'}),
    ]


def cart_part():
    # the cleaning cart on a warm pool (night only), 4 by 3 tiles
    im = Image.new('RGBA', (64, 48), (0, 0, 0, 0))
    im.alpha_composite(PT.pool().resize((64, 40)), (0, 8))
    im.alpha_composite(O.cleaning_cart()[0], (16, 12))
    return im


def parts():
    """name -> image at 1x, the landmark entries and the room data"""
    out, lms = {}, []
    rnd = random.Random(21)
    g = O.carpet(160, 160, rnd)
    out['ground'] = g
    out['ground_night'] = O.night_tint(g)
    for nm, vert in (('floor_h', False), ('floor_v', True)):
        out[nm] = O.laminate(vert)
        strip = Image.new('RGBA', (T, 8 * T) if vert else (8 * T, T))
        for k in range(8):
            strip.paste(out[nm], (0, k * T) if vert else (k * T, 0))
        out[nm + '8'] = strip
    for night, sfx in ((False, ''), (True, '_night')):
        top8 = M.wall_top(night)
        out['wall_top' + sfx + '_8'] = top8
        out['wall_top' + sfx + '_1'] = top8.crop((0, 0, T, 3 * T))
        out['wall_bottom' + sfx + '_1'] = M.wall_bottom(night)
        out['wall_bottom' + sfx + '_8'] = M.wall_bottom(night, 8)
        out['wall_side' + sfx + '_1'] = M.wall_side(night)
        out['wall_side' + sfx + '_8'] = M.wall_side(night, 8)
    out['lift_open'] = O.lift('open')
    out['lift_shut'] = O.lift('shut')
    pics, rdata = room_pictures()
    out.update(pics)
    out['glow_door'] = PT.glow_door()
    out['desk'] = desk_part()
    out['monitor_off'] = monitor_part(None)
    out['monitor_0'] = monitor_part(0)
    out['monitor_1'] = monitor_part(1)
    out['chair'] = A.chair(22)
    out['chair_jacket'] = O.chair_jacket(22)
    for k in ('bubble', 'tick', 'mug2', 'zzz'):
        out['mark_' + k] = A.mark(k)
    for i in range(8):
        lk = O.look(i)
        for pose in ('sit_0', 'sit_1', 'wave_0', 'wave_1', 'done', 'mug'):
            if pose.startswith('sit') or pose.startswith('wave'):
                out['worker_L%d_%s' % (i, pose)] = O.person(lk, pose[:-2], int(pose[-1]))
            else:
                out['worker_L%d_%s' % (i, pose)] = O.person(lk, pose)
    for f in (0, 1):
        out['nofar_%d' % f] = PT.nofar(f)
        out['cat_%d' % f] = M.cat_frame(f)
    out['floor_lamp_off'] = M.floor_lamp(False)
    out['floor_lamp_on'] = M.floor_lamp(True)
    out['pool'] = PT.pool()
    for (name, stem, fn, tiles, order, anc, ex) in landmark_defs():
        entry = {'name': name, 'part': stem, 'tiles': list(tiles), 'order': order, 'anchor': anc}
        for k in ('main', 'role', 'when', 'hover', 'variants'):
            if k in ex:
                entry[k] = ex[k]
        life = list(ex.get('life', []))
        if ex.get('variants'):
            frames = {'coffee_corner': 3, 'water_cooler': 3}[stem]
            for f in range(frames):
                im, tx = fn(f)
                out['%s_%d' % (stem, f)] = im
                if tx:
                    TEXTS['%s_%d' % (stem, f)] = tx
            entry['part'] = stem + '_0'
        elif stem == 'cart':
            out['cart'] = cart_part()
        else:
            im, tx = fn()
            out[stem] = im
            if tx:
                TEXTS[stem] = tx
            if ex.get('night', True):
                nim, ntx = M.night_of(im, tx)
                out[stem + '_n'] = nim
                if ntx:
                    TEXTS[stem + '_n'] = ntx
                life.insert(0, {'key': 'night', 'swap': stem + '_n'})
        if ex.get('smoke'):
            im, tx = M.printer_smoke()
            out['printer_smoke'] = im
            TEXTS['printer_smoke'] = tx
            life.append({'key': 'burn_high', 'swap': 'printer_smoke', 'hover': 'printer_smoke'})
        if life:
            entry['life'] = life
        lms.append(entry)
    return out, lms, rdata


def rooms(rdata):
    out = []
    for size in ('R2', 'R4'):
        c = rdata[size]
        n = c['desks']
        slots = [[32 + (i // 2) * 128 + (i % 2) * 48, (1 + O.WALL_T) * T] for i in range(n)]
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
        'title': 'Office', 'author': 'ZeroNonsense.dev', 'licence': 'CC0',
        'credits': [{'source': 'drawn for ZND by tools/station_atlas/place_office_kit.py (every part)', 'licence': 'CC0'}],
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
                 'gate': {'from': -4, 'w': 8, 'open': 'lift_open', 'shut': 'lift_shut', 'sign': 'shut_lift'}},
        'paths': {'h': {'one': 'floor_h', 'eight': 'floor_h8'}, 'v': {'one': 'floor_v', 'eight': 'floor_v8'}},
        'layout': {'room_gap': 2, 'margin': 2, 'one_row_extra': 6, 'rows_extra': 2,
                   'rule': 'try one row and more rows at each whole scale from 6 down to 1; keep the largest scale, fewer rows win a tie'},
        'rooms': rooms(rdata),
        'desk': {'at': {'chair': [9, 6], 'sit': [12, 2], 'lean': [12, 1], 'stand': [31, 15], 'desk': [2, 9],
                        'monitor': [-2, 4], 'empty': [26, 14]},
                 'parts': {'desk': 'desk', 'chair': 'chair', 'monitor_on': ['monitor_0', 'monitor_1'], 'monitor_off': 'monitor_off'},
                 'keyboard': {'x': 15, 'y': 22, 'w': 11, 'h': 3},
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
                    'no_agent': {'part': 'chair_jacket', 'at': 'empty', 'chair': False}},
        'marks': {'bubble': {'part': 'mark_bubble', 'at': [31, -1]}, 'tick': {'part': 'mark_tick', 'at': [31, -1]},
                  'zzz': {'part': 'mark_zzz', 'at': [12, -14]}, 'mug2': {'part': 'mark_mug2', 'at': [30, 4]}},
        'landmarks': lms,
        'props': {'part': 'prop_{kind}', 'per_landmark': 1, 'clusters': {}, 'kinds': {}},
        'lamps': {'day': 'floor_lamp_off', 'night': 'floor_lamp_on', 'tiles': [1, 2],
                  'pool': {'part': 'pool', 'dx': -32, 'dy': 6}, 'spots': 'block_corners', 'hover': 'night'},
        'mover': {'frames': ['cat_0', 'cat_1'], 'stay_ticks': 10, 'hover': 'cat',
                  'spots': [{'landmark': 'printer', 'dx': 34, 'dy': -7},
                            {'edge': 'top', 'from': 6, 'every': 15, 'to': 'right-6', 'dx': 2, 'dy': 34},
                            {'free_desk': True, 'dx': 5, 'dy': -3},
                            {'landmark': 'lost property', 'dx': 18, 'dy': 3}]},
        'nofar': {'frames': ['nofar_0', 'nofar_1'], 'path': 'main_row', 'sweep_key': 'all_idle',
                  'sweep_lines': ['vacuuming, as every day', 'nothing here but crumbs'],
                  'key_lines': {'burn_high': 'printer_smoke', 'night': 'night', 'friday_late': 'friday_deploy'}},
        'ink': {'board': '#2a1e10', 'small': '#6a4a28', 'keyboard': '#3a424e'},
        'demo': {'keys': ['burn_high'], 'rooms': DEMO_ROOMS},
        'lines': ['mind the cables', 'carpet is clear', 'that meeting ran over', 'the plant needs water',
                  'found a pen', 'nothing in this fridge is mine'],
        'gags': {
            'friday_deploy': 'do not deploy', 'shut_lift': 'back in 5 min (since HH:MM)',
            'printer': 'paper jam since 2019', 'printer_smoke': 'the printer smokes again',
            'meeting': 'booked: could have been an email', 'cupboard': 'it works, do not touch',
            'storage': 'a table tennis table, under storage', 'legacy': 'the dying one is legacy',
            'debt': 'lost property: technical debt', 'counter': 'days since the last force push: 0',
            'coffee': 'the coffee corner', 'coffee_steam': 'the machine steams while an agent works',
            'cooler': 'bubbles while every agent works', 'kanban': 'the doing column overflows',
            'vending': 'one bag is stuck', 'sofa': 'for stand-ups that sat down', 'reception': 'ring for the lift',
            'cart': 'the cleaner works nights', 'night': 'ceiling lights off, desk lamps on',
            'cat': 'the office cat moves now and then',
        },
    }


def main():
    out, lms, rdata = parts()
    L.write_kit(FOLDER, out, TEXTS, place_dict(lms, rdata), MOCK)


if __name__ == '__main__':
    if '--check' in sys.argv:
        bad = L.check(FOLDER)
        for b in bad:
            print('PROBLEM', b)
        print('manifest check:', 'ok' if not bad else '%d problems' % len(bad))
        sys.exit(1 if bad else 0)
    main()

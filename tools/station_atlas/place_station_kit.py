# The station kit and place.json (night run NR, turn NR.20, step P.3, brief 5.3). Run from this folder:
#   python -B place_station_kit.py --scales 1,2      writes the parts at the scales 1 and 2 into herdr-app\scenes\station-place
#   python -B place_station_kit.py --scales 3,4
#   python -B place_station_kit.py --scales 5,6 --final   also writes place.json, scene.json and the preview
#   python -B place_station_kit.py --check           the manifest check (every part file at every scale, the keys)
# Three passes, so that no more than 300 files wait for one save (the save limit of NR.10). The drawings are in
# place_station_art.py, _bay.py, _more.py, _fix.py and _fix2.py, the landmark list in place_station_data.py. Own
# drawings, no pack, nothing downloaded. Needs Pillow. LF, pure ASCII.
import json, os, random, sys
from PIL import Image, ImageDraw
import place_lib as L
import place_art as A
import place_things as PT
import place_station_art as S
import place_station_bay as BAY
import place_station_more as MR
import place_station_data as D

T = L.T
FOLDER = D.FOLDER
TEXTS = {}


def strip8(tile, vertical):
    out = Image.new('RGBA', (T, 8 * T) if vertical else (8 * T, T))
    for k in range(8):
        out.paste(tile, (0, k * T) if vertical else (k * T, 0))
    return out


def path_tile(vertical):
    # steel grating with a teal guide line on both edges of the lane
    im = S.grating('left' if vertical else 'top')
    d = ImageDraw.Draw(im)
    if vertical:
        d.rectangle([13, 0, 14, 15], fill=S.TEAL)
    else:
        d.rectangle([0, 13, 15, 14], fill=S.TEAL)
    return im


def idle_float(lk):
    # crew floating above the seat with a soft shadow on it and a drink pouch, on a 28 by 34 canvas (at 16,-10)
    im = Image.new('RGBA', (28, 34), (0, 0, 0, 0))
    im.alpha_composite(MR.pool(16, 5, (20, 30, 50), 40, 3), (0, 29))
    im.alpha_composite(S.crew(lk, 'float'), (0, 0))
    im.alpha_composite(S.pouch(), (11, 22))
    return im


def zzz_bag():
    # the sleeping bag on the wall with "zzz" over it, on an 18 by 46 canvas (at 34,-20)
    im = Image.new('RGBA', (18, 46), (0, 0, 0, 0))
    im.alpha_composite(A.mark('zzz'), (0, 0))
    im.alpha_composite(S.sleeping_bag(), (1, 14))
    return im


def lamp(on):
    # 16 by 32: a post light with a dome, teal when on
    im, d = A.canvas(16, 32)
    d.rectangle([7, 10, 8, 29], fill=hexc('5a6678'))
    d.rectangle([4, 28, 11, 31], fill=hexc('6a7688'), outline=A.INK)
    d.ellipse([3, 2, 12, 11], fill=hexc('7ae8f0') if on else hexc('3a4454'), outline=A.INK)
    return im


def hexc(c):
    return A.hexc(c)


def parts():
    out, lms = {}, []
    rnd = random.Random(21)
    out['ground'] = S.deck(128, 128, rnd)
    out['ground_night'] = S.tint(out['ground'])
    sp = S.space(256, 256, random.Random(5), False, corner=(5.0, 5.0), radius=30)
    out['space'] = sp
    out['space_night'] = S.tint(sp, (0.62, 0.70, 0.95), (2, 6, 14))
    out['planet'] = S.space(320, 320, random.Random(6), False, corner=(1.0, 0.0), radius=11 * T)
    for night, sfx in ((False, ''), (True, '_night')):
        t1, t8 = S.hull_top(night, 1), S.hull_top(night, 8)
        out['hull_top' + sfx + '_1'], out['hull_top' + sfx + '_8'] = t1, t8
        out['hull_bottom' + sfx + '_1'], out['hull_bottom' + sfx + '_8'] = S.hull_bottom(night, 1), S.hull_bottom(night, 8)
        sd = S.hull_side(night)
        out['hull_side' + sfx + '_1'], out['hull_side' + sfx + '_8'] = sd, strip8(sd, True)
    out['airlock_open'] = S.airlock('open')
    out['airlock_shut'] = S.airlock('shut')
    for nm, vert in (('grate_h', False), ('grate_v', True)):
        out[nm] = path_tile(vert)
        out[nm + '8'] = strip8(out[nm], vert)
    rdata = {}
    for size, items in D.ITEMS.items():
        cw, ch, pairs = D.SIZES[size]
        for night, sfx in ((False, ''), (True, '_night')):
            im, door, brd = BAY.module(cw, ch, items, night, 0 if size == 'R4' else 1)
            out['room_%s%s' % (size, sfx)] = im
        rdata[size] = {'w': cw, 'h': ch, 'wall': S.WALL_T, 'door_x': door, 'board': list(brd), 'desks': 4 if pairs == 2 else 2}
    out['glow_door'] = PT.glow_door()
    out['desk'] = S.console()
    out['chair'] = S.seat(22)
    out['seat_helmet'] = S.seat_helmet(22)
    for nm, lit in (('screens_0', 0), ('screens_1', 1), ('screens_red', 'red'), ('screens_blue', 'blue'), ('screens_dim', 'dim'),
                    ('screens_off', None)):
        out[nm] = S.screen(lit)
    for k in ('bubble', 'tick', 'mug2'):
        out['mark_' + k] = A.mark(k)
    out['mark_zzz'] = zzz_bag()
    for i in range(D.LOOKS):
        lk = S.look(i)
        for pose, fr in (('sit_0', 0), ('sit_1', 1), ('wave_0', 0), ('wave_1', 1), ('done', 0)):
            out['worker_L%d_%s' % (i, pose)] = S.crew(lk, pose.split('_')[0], fr)
        out['worker_L%d_float' % i] = idle_float(lk)
    for f in (0, 1):
        out['nofar_%d' % f] = PT.nofar(f)
    out['sock'] = MR.sock()[0]
    out['lamp_off'], out['lamp_on'] = lamp(False), lamp(True)
    out['lamp_pool'] = MR.pool(64, 64, (120, 210, 255), 14)
    for (name, stem, fn, tiles, order, anc, ex) in D.landmark_defs():
        entry = {'name': name, 'part': stem, 'tiles': list(tiles), 'order': order, 'anchor': anc}
        for k in ('main', 'role', 'when', 'hover'):
            if k in ex:
                entry[k] = ex[k]
        life = []
        if ex.get('frames'):
            for f in range(ex['frames']):
                out['%s_%d' % (stem, f)] = (MR.robot_arm(f) if stem == 'arm' else MR.gravity_ring(f))[0]
            entry['part'] = stem + '_0'
            entry['variants'] = {'row': {'stem': stem, 'tiles': list(tiles)}, 'rows': {'stem': stem, 'tiles': list(tiles)}}
            life.append({'key': ex['frame_key'], 'frames': ['_0', '_1'], 'still': '_0', 'hover': ex['hover']})
        else:
            im, tx = fn()
            out[stem] = im
            if tx:
                TEXTS[stem] = tx
            if ex.get('night', True):
                out[stem + '_n'] = S.tint(im, *((0.55, 0.78, 0.72), (4, 10, 20))) if ex.get('tint') else S.tint(im)
                if tx:
                    TEXTS[stem + '_n'] = tx
                life.append({'key': 'night', 'swap': stem + '_n'})
        if ex.get('vent'):
            out['reactor_vent'] = MR.reactor(True)[0]
            life.append({'key': 'burn_high', 'swap': 'reactor_vent', 'hover': 'reactor_vent'})
        if life:
            entry['life'] = life
        lms.append(entry)
    return out, lms, rdata


def place_dict(lms, rdata):
    return {
        'schema': 0, 'name': FOLDER, 'kind': 'place', 'tile': T, 'scales': L.SCALES,
        'title': 'Station', 'author': 'ZeroNonsense.dev', 'licence': 'CC0',
        'credits': [{'source': 'drawn for ZND by tools/station_atlas/place_station_kit.py (every part)', 'licence': 'CC0'}],
        'preview': 'preview.png', 'worker_px_1x': 22,
        'ground': {'day': 'ground', 'night': 'ground_night'},
        'outside': {'day': 'space', 'night': 'space_night', 'extra': [{'part': 'planet', 'corner': 'tr'}]},
        'edge': {'inset': 2,
                 'top': {'rows': 1, 'one': 'hull_top_1', 'eight': 'hull_top_8', 'night_one': 'hull_top_night_1', 'night_eight': 'hull_top_night_8'},
                 'bottom': {'one': 'hull_bottom_1', 'eight': 'hull_bottom_8', 'night_one': 'hull_bottom_night_1', 'night_eight': 'hull_bottom_night_8'},
                 'side': {'one': 'hull_side_1', 'eight': 'hull_side_8', 'night_one': 'hull_side_night_1', 'night_eight': 'hull_side_night_8'},
                 'corner': None,
                 'gate': {'from': -4, 'w': 8, 'open': 'airlock_open', 'shut': 'airlock_shut', 'sign': 'shut_lock'}},
        'paths': {'h': {'one': 'grate_h', 'eight': 'grate_h8'}, 'v': {'one': 'grate_v', 'eight': 'grate_v8'}},
        'layout': {'room_gap': 2, 'margin': 2, 'one_row_extra': 6, 'rows_extra': 2,
                   'rule': 'try one row and more rows at each whole scale from 6 down to 1; keep the largest scale, fewer rows win a tie'},
        'rooms': D.rooms(rdata),
        'desk': {'at': {'chair': [13, 6], 'sit': [16, 2], 'lean': [16, -10], 'stand': [31, 15], 'desk': [0, 18],
                        'monitor': [-1, 7], 'empty': [13, 6]},
                 'parts': {'desk': 'desk', 'chair': 'chair', 'monitor_on': ['screens_0', 'screens_1'], 'monitor_off': 'screens_off'},
                 'keyboard': {'x': 4, 'y': 28, 'w': 1, 'h': 1},
                 'plate': {'x': 1, 'y': 36, 'w': 46, 'h': 12},
                 'hit': {'x': 0, 'y': -2, 'w': 48, 'h': 50},
                 'none': {'x': 0, 'y': 10, 'w': 44},
                 'more': {'x': 2, 'y': 20, 'w': 44, 'hit': {'x': 0, 'y': 14, 'w': 48, 'h': 16}},
                 'life': []},
        'workers': {'looks': D.LOOKS, 'part': 'worker_L{look}_{pose}',
                    'state': {
                        'working': {'poses': ['sit_0', 'sit_1'], 'at': 'sit', 'monitor': True},
                        'blocked': {'poses': ['wave_0', 'wave_1'], 'at': 'stand', 'mark': 'bubble', 'screen': 'screens_red'},
                        'done': {'poses': ['done'], 'at': 'stand', 'mark': 'tick', 'screen': 'screens_blue'},
                        'idle': {'poses': ['float'], 'at': 'lean', 'screen': 'screens_dim',
                                 'steps': [{'after_s': 600, 'mark': 'mug2'}, {'after_s': 3600, 'mark': 'zzz'}]}},
                    'no_agent': {'part': 'seat_helmet', 'at': 'empty', 'chair': False}},
        'marks': {'bubble': {'part': 'mark_bubble', 'at': [31, -1]}, 'tick': {'part': 'mark_tick', 'at': [31, -1]},
                  'zzz': {'part': 'mark_zzz', 'at': [34, -20]}, 'mug2': {'part': 'mark_mug2', 'at': [30, 4]}},
        'landmarks': lms,
        'props': {'part': 'prop_{kind}', 'per_landmark': 1, 'clusters': {}, 'kinds': {}},
        'lamps': {'day': 'lamp_off', 'night': 'lamp_on', 'tiles': [1, 2], 'pool': {'part': 'lamp_pool', 'dx': -24, 'dy': 0},
                  'spots': 'block_corners', 'hover': 'night'},
        'mover': {'frames': ['sock'], 'stay_ticks': 10, 'hover': 'sock',
                  'spots': [{'landmark': 'coffee machine', 'dx': 36, 'dy': -14}, {'landmark': 'glass dome', 'dx': 40, 'dy': -8},
                            {'landmark': 'reactor', 'dx': -30, 'dy': 6}, {'landmark': 'gravity ring', 'dx': 30, 'dy': -14},
                            {'free_desk': True, 'dx': 4, 'dy': 8}]},
        'nofar': {'frames': ['nofar_0', 'nofar_1'], 'path': 'main_row', 'sweep_key': 'all_idle',
                  'sweep_lines': ['tidying the void', 'no leaks today'],
                  'key_lines': {'burn_high': 'reactor_vent', 'night': 'night', 'friday_late': 'friday_deploy'}},
        'ink': {'board': '#14181e', 'small': '#4a5260', 'keyboard': '#20262e'},
        'demo': {'keys': ['burn_high'], 'rooms': D.DEMO_ROOMS},
        'lines': ['orbit is clear', 'all quiet', 'tidying the void', 'no leaks today', 'who left the airlock open',
                  'the sock is back'],
        'gags': D.GAGS,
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
        Image.open(D.MOCK).convert('RGB').resize((320, 180), Image.NEAREST).save(os.path.join(kit, 'preview.png'), optimize=True)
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

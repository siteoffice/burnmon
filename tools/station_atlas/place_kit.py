# The kit of parts of the site place (run SE, turn SE.4, E3). Run from this folder:
#   python place_kit.py
# Writes every part the place engine draws, at the scales 1 to 6 (nearest neighbour), into
# herdr-app\scenes\site-place, plus place.json that names them and holds the cabin slots, the landmark
# rules, the layouts, the lines and the gags. preview.png is cut from the 1920 mock. All parts are drawn
# in place_art.py and place_things.py for ZND, CC0 (no pack was on disk). Needs Pillow. LF, pure ASCII.
import json, os, random
from PIL import Image, ImageDraw
import place_art as A
import place_things as P
import build_place_site as B

T = 16
HERE = os.path.dirname(os.path.abspath(__file__))
KIT = os.path.normpath(os.path.join(HERE, '..', '..', 'herdr-app', 'scenes', 'site-place'))
MOCK = B.OUT_DIR + '/2026-12-06_site_place_mock_1920.png'
SCALES = [1, 2, 3, 4, 5, 6]
WORKER_POSES = ['sit_0', 'sit_1', 'wave_0', 'wave_1', 'done', 'mug']
PROPS = ['barrel', 'cones', 'sandbags', 'planks', 'wheelbarrow', 'bricks']
TEXTS = {}   # part name -> the sign texts the engine draws as text: (x, y, w, h, text, colour)


def wall_items(size):
    if size == 'C4':
        return [P.win, P.board, P.drawings, P.clock, P.aid, P.hooks, P.shelf, P.win]
    return [P.win, P.board, P.clock, P.hooks]


def tile_of(drawer, x, y):
    # one 16 px tile cut from a small drawing
    return drawer.crop((x * T, y * T, x * T + T, y * T + T))


def parts():
    """name -> image at 1x, and the cabin data"""
    out, cabins = {}, {}
    rnd = random.Random(7)
    g = B.ground(160, 160, rnd)
    out['ground'] = g
    night = Image.new('RGBA', g.size, (14, 24, 60, 255))
    out['ground_night'] = B.night_ground(g)
    for nm, vert in (('plank_h', False), ('plank_v', True)):
        im = Image.new('RGBA', (T, T))
        B.plank(im, 0, 0, vert)
        out[nm] = im
    fim = Image.new('RGBA', (3 * T, 3 * T))
    B.fence(ImageDraw.Draw(fim), 3, 3, (10, 11))
    out['fence_h'] = tile_of(fim, 1, 0)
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


def landmarks():
    rules = [
        ('crane', 'crane_12_0', (12, 4), 'works', 'top left corner of the yard; jib 8 tiles when the plan is two rows; the hook swings (frames 0 to 2) while any agent works'),
        ('container', 'container', (5, 2), 'storage', 'top right corner'),
        ('pallets', 'pallets', (2, 2), 'storage', 'beside the container'),
        ('skip', 'skip', (3, 2), 'storage', 'left side, away from the cabins'),
        ('mixer', 'mixer_0', (3, 3), 'works', 'free yard, turns (frames 0 and 1) while every agent works'),
        ('hole', 'hole', (3, 3), 'works', 'bottom right, three cones round it'),
        ('excavator', 'excavator', (6, 3), 'works', 'bottom right corner'),
        ('picnic', 'picnic', (3, 2), 'break', 'bottom left corner'),
        ('toilet', 'toilet', (3, 3), 'break', 'beside the picnic table'),
        ('coffee', 'coffee', (2, 2), 'break', 'beside the toilet'),
        ('generator', 'generator_smoke', (2, 3), 'gate', 'near the gate, smokes at burn_high (generator for none)'),
        ('crate', 'crate', (2, 1), 'gate', 'by the gate, only on a Friday after 16:00'),
        ('puddle', 'puddle', (2, 1), 'gate', 'on the way to the gate'),
        ('gate_board', 'gate_board', (4, 2), 'gate', 'near the gate'),
    ]
    return [{'name': n, 'part': p, 'tiles': list(t), 'cluster': c, 'rule': r} for (n, p, t, c, r) in rules]


def main():
    os.makedirs(KIT, exist_ok=True)
    out, cabins = parts()
    images, plist = [], {}
    for key, im in sorted(out.items()):
        pat = '%s_s{s}.png' % key
        plist[key] = {'file': pat, 'w': im.width, 'h': im.height}
        if TEXTS.get(key):
            plist[key]['texts'] = [[a, b, c, e, t, '#%02x%02x%02x' % tuple(col[:3])] for (a, b, c, e, t, col) in TEXTS[key]]
        for s in SCALES:
            name = pat.replace('{s}', str(s))
            im.resize((im.width * s, im.height * s), Image.NEAREST).save(os.path.join(KIT, name), optimize=True)
            images.append(name)
    # the picker preview is cut from the 1920 mock: the whole place, 320 by 180
    mock = Image.open(MOCK).convert('RGB')
    mock.resize((320, 180), Image.NEAREST).save(os.path.join(KIT, 'preview.png'), optimize=True)
    images.append('preview.png')
    # parts dropped in a later run leave their PNGs behind (a turn deletes nothing): they stay named
    # here as retired so the folder and place.json agree, and a hand step removes them
    retired = sorted(f for f in os.listdir(KIT) if f.endswith('.png') and f not in images)
    images.extend(retired)
    place = {
        'schema': 0, 'name': 'site-place', 'kind': 'place', 'tile': T, 'scales': SCALES,
        'title': 'Site, one place', 'author': 'ZeroNonsense.dev', 'licence': 'CC0',
        'credits': [{'source': 'drawn for ZND by tools/station_atlas/place_kit.py (every part)', 'licence': 'CC0'}],
        'preview': 'preview.png', 'worker_px_1x': 22,
        'layouts': {k: list(v) for k, v in B.LAYOUTS.items()},
        'layout_rule': 'try one row and two rows at each whole scale from 6 down to 1; keep the largest scale, a one row plan wins a tie',
        'cabins': cabins, 'landmarks': landmarks(),
        'clusters': B.CLUSTERS, 'cluster_props': B.CLUSTER_PROPS,
        'workers': {'looks': 8, 'poses': WORKER_POSES, 'state_pose': {'working': 'sit_0', 'needs you': 'wave_0', 'done': 'done', 'idle': 'mug', 'no agent': 'chair with hard hat'}},
        'demo_line': B.DEMO,
        'lines': ['mind the cones', 'hard hats on', 'found a bolt', 'coffee is cold', 'the gate was open', 'nobody owns this puddle'],
        'gags': {
            'friday_crate': 'do not deploy', 'shut_gate': 'back in 5 min (since HH:MM)', 'toilet': 'occupied',
            'skip': 'legacy', 'hole': 'technical debt', 'gate_board': 'days since the last force push: 0',
            'burn_high': 'the generator smokes', 'night': 'floodlights on and the cabin windows glow',
            'pigeon': 'moves to another post now and then',
        },
        'retired_files': retired, 'parts': plist, 'images': sorted(images),
    }
    with open(os.path.join(KIT, 'place.json'), 'w', encoding='ascii', newline='') as f:
        f.write(json.dumps(place, indent=1) + chr(10))
    # scene.json is what the picker and the loader read; kind place sends the Station to the place engine
    scene = {'schema': 0, 'name': 'site-place', 'kind': 'place', 'title': place['title'], 'preview': 'preview.png',
             'place': 'place.json', 'credits': place['credits']}
    with open(os.path.join(KIT, 'scene.json'), 'w', encoding='ascii', newline='') as f:
        f.write(json.dumps(scene, indent=1) + chr(10))
    print(KIT, len(images), 'images', len(plist), 'parts')


if __name__ == '__main__':
    main()

# The shared code of the places (night run NR, turn NR.07, block G). One script per place uses it
# (place_site.py today; place_office.py, place_war_room.py and place_station.py follow). Run the
# check of a place from this folder:   python -B place_site.py --check
#
# What is here: the scale writer (every part at the scales 1 to 6, nearest neighbour), the writer of
# place.json and scene.json, the picker preview cut from a mock, and the manifest check (every part
# file exists at every scale and has the size w * s by h * s, every PNG in the folder is named, and
# place.json has the keys of the engine). The drawing code itself is still in place_art.py (canvas,
# colours, worker, poses, marks, desk, monitor, chair, plant, room picture) and place_things.py (window,
# board, clock, nofar, pool, glow, sign board); they are exposed here as `art` and `things` so a place
# script imports one module. NR.07 chose not to move that code (the kit PNGs must stay byte equal and
# nothing is deleted); the mock composer stays in build_place_site.py. Needs Pillow. LF, pure ASCII.
import json, os
from PIL import Image
import place_art as art
import place_things as things

T = 16
SCALES = [1, 2, 3, 4, 5, 6]
HERE = os.path.dirname(os.path.abspath(__file__))
KEYS = ['ground', 'outside', 'edge', 'paths', 'layout', 'rooms', 'desk', 'workers', 'marks', 'landmarks',
        'props', 'lamps', 'mover', 'nofar', 'ink', 'demo', 'lines', 'gags', 'parts']


def kit_dir(folder):
    return os.path.normpath(os.path.join(HERE, '..', '..', 'herdr-app', 'scenes', folder))


def tile_of(drawer, x, y):
    # one 16 px tile cut from a small drawing
    return drawer.crop((x * T, y * T, x * T + T, y * T + T))


def write_kit(folder, out, texts, place, mock_path):
    """Write every part at every scale, the preview, place.json and scene.json into the kit folder.
    out is name -> Image at 1x, texts is name -> sign texts the engine draws as text, place is the
    place dict without 'parts', 'images' and 'retired_files'."""
    kit = kit_dir(folder)
    os.makedirs(kit, exist_ok=True)
    images, plist = [], {}
    for key, im in sorted(out.items()):
        pat = '%s_s{s}.png' % key
        plist[key] = {'file': pat, 'w': im.width, 'h': im.height}
        if texts.get(key):
            plist[key]['texts'] = [[a, b, c, e, t, '#%02x%02x%02x' % tuple(col[:3])] for (a, b, c, e, t, col) in texts[key]]
        for s in SCALES:
            name = pat.replace('{s}', str(s))
            im.resize((im.width * s, im.height * s), Image.NEAREST).save(os.path.join(kit, name), optimize=True)
            images.append(name)
    # the picker preview is cut from the 1920 mock: the whole place, 320 by 180
    mock = Image.open(mock_path).convert('RGB')
    mock.resize((320, 180), Image.NEAREST).save(os.path.join(kit, 'preview.png'), optimize=True)
    images.append('preview.png')
    # parts dropped in a later run leave their PNGs behind (a turn deletes nothing): they stay named
    # here as retired so the folder and place.json agree, and a hand step removes them
    retired = sorted(f for f in os.listdir(kit) if f.endswith('.png') and f not in images)
    images.extend(retired)
    place = dict(place)
    place['retired_files'] = retired
    place['parts'] = plist
    place['images'] = sorted(images)
    with open(os.path.join(kit, 'place.json'), 'w', encoding='ascii', newline='') as f:
        f.write(json.dumps(place, indent=1) + chr(10))
    # scene.json is what the picker and the loader read; kind place sends the Station to the place engine
    scene = {'schema': 0, 'name': place['name'], 'kind': 'place', 'title': place['title'], 'preview': 'preview.png',
             'place': 'place.json', 'credits': place['credits']}
    with open(os.path.join(kit, 'scene.json'), 'w', encoding='ascii', newline='') as f:
        f.write(json.dumps(scene, indent=1) + chr(10))
    print(kit, len(images), 'images', len(plist), 'parts')
    return kit


def check(folder):
    """The manifest check. Returns a list of problems, empty when the kit is whole."""
    kit = kit_dir(folder)
    bad = []
    with open(os.path.join(kit, 'place.json'), encoding='ascii') as f:
        place = json.load(f)
    for k in KEYS:
        if k not in place:
            bad.append('place.json lacks the key ' + k)
    named = set(place.get('images', []))
    for name, p in place.get('parts', {}).items():
        for s in SCALES:
            fn = p['file'].replace('{s}', str(s))
            path = os.path.join(kit, fn)
            if not os.path.exists(path):
                bad.append('missing file ' + fn)
                continue
            if fn not in named:
                bad.append('file not in images: ' + fn)
            with Image.open(path) as im:
                if im.size != (p['w'] * s, p['h'] * s):
                    bad.append('%s is %s, want %d by %d' % (fn, im.size, p['w'] * s, p['h'] * s))
    for fn in os.listdir(kit):
        if fn.endswith('.png') and fn not in named:
            bad.append('file not named in place.json: ' + fn)
    return bad

# Life by the clock for the four places (night run NR, turn NR.23, block L, section 7 of the run file).
# Run from this folder, after the kit script of a place has written its kit (a rebuild of a kit drops what
# this script adds, so run it again):
#   python -B place_life.py              adds the five lives to every place and writes the new parts
#   python -B place_life.py --check      the manifest check of the four kits (place_lib.check)
# What it adds to each place.json: overlay entries in the `life` of landmarks (december, monday_am,
# lunch, all_done), workers.long_run (the object by the desk of an agent that has worked an hour), the hover
# texts in gags, a working demo agent that has run 75 minutes, and for the site and the office a small
# landmark that stands only in December. Own drawings, nothing downloaded. Needs Pillow. LF, pure ASCII.
import json, math, os, sys
from PIL import Image, ImageDraw
import place_art as A
import place_lib as L

C = A.hexc
INK, PAPER = C('1c2028'), C('f4efe0')
RED, YEL, GRN, BLU = C('d04a3c'), C('f0be28'), C('4c9a4c'), C('3c78c8')
SILVER, GOLD, STEEL, STEEL_D = C('d8e0e8'), C('e8b838'), C('8a909a'), C('565c66')
SHADOW = (20, 24, 32, 70)
KEYS = ['december', 'monday_am', 'lunch', 'all_done']


def blank(w, h):
    im = Image.new('RGBA', (w, h), (0, 0, 0, 0))
    return im, ImageDraw.Draw(im)


def lights(w):
    # a string of bulbs on a sagging wire
    im, d = blank(w, 7)
    cols = [RED, YEL, GRN, BLU]
    for x in range(w):
        d.point((x, 1 + int(2 * math.sin(math.pi * (x % 20) / 20))), INK)
    for k, x in enumerate(range(3, w - 2, 5)):
        y = 2 + int(2 * math.sin(math.pi * (x % 20) / 20))
        d.rectangle([x, y, x + 1, y + 2], fill=cols[k % 4])
    return im


def tinsel(w, h):
    # a silver and gold zigzag
    im, d = blank(w, h)
    for x in range(w):
        y = (x // 2) % 2 * (h - 3)
        d.rectangle([x, y, x, y + 2], fill=GOLD if (x // 3) % 2 else SILVER)
    return im


def star(n):
    # a paper star
    im, d = blank(n, n)
    c = (n - 1) / 2.0
    pts = []
    for k in range(10):
        r = c if k % 2 == 0 else c * 0.45
        a = -math.pi / 2 + k * math.pi / 5
        pts.append((c + r * math.cos(a), c + r * math.sin(a)))
    d.polygon(pts, fill=C('f8d848'), outline=C('b88a18'))
    d.rectangle([int(c) - 1, int(c) - 1, int(c), int(c)], fill=C('fff4b0'))
    return im


def sign():
    # a 32 by 16 board, the engine sets the two lines of text
    im, d = blank(32, 16)
    d.rectangle([0, 0, 31, 15], fill=PAPER, outline=INK)
    d.rectangle([1, 15, 30, 15], fill=C('a89468'))
    return im


def lunch():
    im, d = blank(20, 8)
    d.rectangle([0, 6, 19, 7], fill=STEEL_D)
    d.rectangle([1, 5, 18, 5], fill=STEEL)
    d.rectangle([1, 1, 7, 4], fill=C('d2aa74'))
    d.rectangle([1, 2, 7, 2], fill=GRN)
    d.rectangle([1, 3, 7, 3], fill=RED)
    d.rectangle([10, 1, 13, 4], fill=RED)
    d.point((11, 0), GRN)
    d.rectangle([15, 1, 18, 4], fill=BLU)
    d.rectangle([15, 1, 18, 1], fill=SILVER)
    return im


def thermos():
    im, d = blank(5, 10)
    d.rectangle([0, 2, 4, 9], fill=STEEL, outline=INK)
    d.rectangle([0, 0, 4, 2], fill=RED, outline=INK)
    d.rectangle([1, 5, 3, 6], fill=SILVER)
    return im


def takeaway():
    im, d = blank(9, 9)
    d.polygon([(0, 2), (8, 2), (7, 8), (1, 8)], fill=PAPER, outline=INK)
    d.rectangle([2, 4, 6, 5], fill=RED)
    d.line([(2, 2), (4, 0), (6, 2)], fill=INK)
    d.line([(6, 0), (8, 1)], fill=C('9c7244'))
    return im


def pizza_box():
    im, d = blank(12, 5)
    d.rectangle([0, 1, 11, 4], fill=C('b88c58'), outline=INK)
    d.rectangle([2, 1, 9, 2], fill=C('f08a1c'))
    d.point((4, 1), RED)
    d.point((7, 2), RED)
    return im


def pouch():
    im, d = blank(5, 9)
    d.rectangle([0, 2, 4, 8], fill=SILVER, outline=INK)
    d.rectangle([1, 4, 3, 6], fill=BLU)
    d.line([(3, 2), (3, 0), (4, 0)], fill=RED)
    return im


def pine():
    # a small tree with lights, 14 by 26, with its shadow
    im, d = blank(14, 26)
    d.ellipse([1, 23, 12, 25], fill=SHADOW)
    d.rectangle([6, 19, 7, 23], fill=C('5c4128'))
    for k, (y0, y1, hw) in enumerate([(5, 10, 3), (9, 15, 5), (14, 20, 6)]):
        for y in range(y0, y1 + 1):
            half = 1 + (y - y0) * hw // max(1, (y1 - y0))
            d.line([(7 - half, y), (6 + half, y)], fill=C('2c6a34') if k % 2 else C('4c9a4c'))
    for (x, y, c) in [(5, 9, RED), (9, 12, YEL), (4, 16, BLU), (10, 17, RED), (7, 14, YEL)]:
        d.point((x, y), c)
    d.polygon([(7, 0), (8, 3), (6, 3)], fill=C('f8d848'))
    return im


def box_tree():
    # a tree built from monitor boxes: three rows of 3, 2 and 1, a star on top, 22 by 28
    im, d = blank(22, 28)
    d.ellipse([1, 25, 20, 27], fill=SHADOW)
    for row, n in enumerate([3, 2, 1]):
        y = 25 - 6 * (row + 1)
        x0 = 11 - n * 3
        for k in range(n):
            x = x0 + k * 6
            d.rectangle([x, y, x + 5, y + 5], fill=C('c4c8d0'), outline=STEEL_D)
            d.rectangle([x + 1, y + 1, x + 4, y + 3], fill=C('3c78c8') if (row + k) % 2 else C('4c9a4c'))
    d.polygon([(11, 0), (12, 3), (10, 3)], fill=C('f8d848'))
    d.rectangle([10, 3, 11, 3], fill=C('f8d848'))
    return im


# what each place gets: where the overlays go (dx, dy from the landmark picture's top left corner)
SPEC = {
    'site-place': {
        'december': ('crane', 'lights', 31, 12, 'a string of lights on the crane. Safety has signed off'),
        'monday': ('picnic', 8, 16), 'lunch': ('picnic', 6, 9), 'all_done': ('crane', 36, 44),
        'thing': 'thermos', 'tree': ('xmas tree', pine, [1, 2], ['gate-6', 'bottom-3'], 'a small tree by the gate. It is also on the site plan'),
        'long_run': 'a thermos by the desk: this agent has worked for over an hour',
    },
    'office': {
        'december': ('printer', 'tinsel', 4, 5, 'tinsel on the printer. The printer did not ask'),
        'monday': ('coffee corner', 90, 44), 'lunch': ('coffee corner', 44, 30), 'all_done': ('coffee corner', 90, 8),
        'thing': 'takeaway', 'tree': ('xmas tree', box_tree, [2, 2], ['gate+3', 'bottom-9'], 'a tree built from monitor boxes. Nobody returned them'),
        'long_run': 'a takeaway box by the desk: this agent has worked for over an hour',
    },
    'war-room': {
        'december': ('red button', 'tinsel', 9, 10, 'tinsel on the cover. The button is still not to be pressed'),
        'monday': ('coffee urn', 0, 16), 'lunch': ('coffee urn', 5, 16), 'all_done': ('map table', 48, 50),
        'thing': 'pizza_box', 'tree': None,
        'long_run': 'a pizza box by the desk: this agent has worked for over an hour',
    },
    'station-place': {
        'december': ('second airlock', 'star', 10, 29, 'a paper star on the airlock. Do not open it (again)'),
        'monday': ('coffee machine', 0, 16), 'lunch': ('coffee machine', 6, 17), 'all_done': ('robot arm', 70, 60),
        'thing': 'drink_pouch', 'tree': None,
        'long_run': 'a drink pouch by the desk: this agent has worked for over an hour',
    },
}
HOVER = {
    'site-place': ('queue starts here, it is Monday', 'lunch, until 13:00. The picnic table is open', 'nothing is on fire'),
    'office': ('queue starts here, behind the coffee machine', 'lunch: a tray, a sandwich, a cup', 'nothing is on fire. Do not tell the printer'),
    'war-room': ('queue starts here, at the fuel', 'lunch is on the fuel counter', 'nothing is on fire. Check again in a minute'),
    'station-place': ('queue starts here, in zero gravity', 'lunch is on the coffee machine', 'nothing is on fire. Nothing has air either'),
}
INK_TEXT = {'monday_am': '#2a3c58', 'all_done': '#2c6a34'}


def deco_part(kind, w):
    return {'lights': lambda: lights(w), 'tinsel': lambda: tinsel(w, 5), 'star': lambda: star(w)}[kind]()


def build(folder):
    spec = SPEC[folder]
    kit = L.kit_dir(folder)
    path = os.path.join(kit, 'place.json')
    with open(path, encoding='ascii') as f:
        place = json.load(f)
    lms = {l['name']: l for l in place['landmarks']}
    out, texts = {}, {}
    dec_name, dec_dx, dec_dy, dec_hover = spec['december'][1:]
    lm_dec = spec['december'][0]
    kind = dec_name
    widths = {'lights': 160, 'tinsel': {'printer': 56, 'red button': 14}.get(lm_dec, 56), 'star': 12}
    out['december'] = deco_part(kind, widths[kind])
    out['queue_sign'] = sign()
    texts['queue_sign'] = [[2, 2, 28, 6, 'queue starts', INK_TEXT['monday_am']], [2, 8, 28, 6, 'here', INK_TEXT['monday_am']]]
    out['done_sign'] = sign()
    texts['done_sign'] = [[2, 2, 28, 6, 'nothing is', INK_TEXT['all_done']], [2, 8, 28, 6, 'on fire', INK_TEXT['all_done']]]
    out['lunch_food'] = lunch()
    thing = spec['thing']
    out[thing] = {'thermos': thermos, 'takeaway': takeaway, 'pizza_box': pizza_box, 'drink_pouch': pouch}[thing]()
    tree = spec['tree']
    if tree:
        out['xmas_tree'] = tree[1]()
    # life entries: drop the ones of an earlier run, then add
    for lm in place['landmarks']:
        lm['life'] = [e for e in lm.get('life', []) if 'overlay' not in e]
    def add(name, entry):
        if name not in lms:
            raise SystemExit('%s has no landmark %s' % (folder, name))
        lms[name]['life'].append(entry)
    add(lm_dec, {'key': 'december', 'overlay': {'part': 'december', 'dx': dec_dx, 'dy': dec_dy}, 'hover': 'december'})
    add(spec['monday'][0], {'key': 'monday_am', 'overlay': {'part': 'queue_sign', 'dx': spec['monday'][1], 'dy': spec['monday'][2]}, 'hover': 'monday_am'})
    add(spec['lunch'][0], {'key': 'lunch', 'overlay': {'part': 'lunch_food', 'dx': spec['lunch'][1], 'dy': spec['lunch'][2]}, 'hover': 'lunch'})
    add(spec['all_done'][0], {'key': 'all_done', 'overlay': {'part': 'done_sign', 'dx': spec['all_done'][1], 'dy': spec['all_done'][2]}, 'hover': 'all_done'})
    # the small landmark that stands only in December
    place['landmarks'] = [l for l in place['landmarks'] if l['name'] != 'xmas tree']
    if tree:
        top = max(l['order'] for l in place['landmarks']) + 1
        place['landmarks'].append({'name': 'xmas tree', 'part': 'xmas_tree', 'tiles': tree[2], 'order': top, 'when': 'december',
                                   'hover': 'xmas_tree', 'anchor': {'row': tree[3], 'rows': tree[3]}, 'rule': 'by the gate, only in December'})
    # the desk object of long_run: it stands on the desk top at the right end
    dw = place['parts']['desk']['w']
    ow, oh = out[thing].size
    place['workers']['long_run'] = {'after_s': 3600, 'part': thing, 'at': 'desk', 'dx': dw - ow - 3, 'dy': -(oh - 3), 'hover': 'long_run'}
    g = place['gags']
    g['december'] = dec_hover
    if tree:
        g['xmas_tree'] = tree[4]
    g['monday_am'], g['lunch'], g['all_done'] = HOVER[folder]
    g['long_run'] = spec['long_run']
    # the demo shows long_run: the second working demo agent has run 75 minutes
    seen = 0
    for room in place['demo']['rooms']:
        for dk in room['desks']:
            if dk['status'] == 'working':
                seen += 1
                if seen == 2:
                    dk['mins'] = 75
    # write the new parts at the six scales and name them
    images = set(place['images'])
    for key, im in sorted(out.items()):
        pat = '%s_s{s}.png' % key
        entry = {'file': pat, 'w': im.width, 'h': im.height}
        if key in texts:
            entry['texts'] = texts[key]
        place['parts'][key] = entry
        for s in L.SCALES:
            name = pat.replace('{s}', str(s))
            im.resize((im.width * s, im.height * s), Image.NEAREST).save(os.path.join(kit, name), optimize=True)
            images.add(name)
    place['images'] = sorted(images)
    with open(path, 'w', encoding='ascii', newline='') as f:
        f.write(json.dumps(place, indent=1) + chr(10))
    print(folder, len(out), 'parts', len(out) * 6, 'files')


if __name__ == '__main__':
    if '--check' in sys.argv:
        bad = []
        for fo in SPEC:
            bad += ['%s: %s' % (fo, b) for b in L.check(fo)]
        for b in bad:
            print('PROBLEM', b)
        print('manifest check:', 'ok' if not bad else '%d problems' % len(bad))
        sys.exit(1 if bad else 0)
    for fo in SPEC:
        build(fo)

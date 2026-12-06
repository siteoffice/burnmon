# The naming test of run SF (section 4 of the run SF file). Run from this folder:
#   python -B naming_test.py <kit folder> <out folder> <key file> [scale] [only,only,...]
# Copies every sprite of a place kit at one scale (default 3) to <out folder>\b001.png and on, in a
# shuffled order, each on a plain mid grey card so a transparent sprite stays visible. Writes the key
# (number to sprite name) to <key file>, which the judge opens only after naming every picture.
# The preview picture is not a sprite and is left out. Needs Pillow. LF, pure ASCII.
import json, os, random, sys
from PIL import Image, ImageDraw

PAD = 12
CARD = (128, 128, 128, 255)


def main(argv):
    if len(argv) < 4:
        print('usage: naming_test.py <kit folder> <out folder> <key file> [scale]')
        return 2
    kit, out, keyfile = argv[1], argv[2], argv[3]
    scale = int(argv[4]) if len(argv) > 4 else 3
    tail = '_s%d.png' % scale
    names = sorted(f[:-len(tail)] for f in os.listdir(kit) if f.endswith(tail))
    if len(argv) > 5:
        only = argv[5].split(',')
        names = [n for n in names if n in only]
    if not names:
        print('no sprites at scale %d in %s' % (scale, kit))
        return 1
    order = list(names)
    random.SystemRandom().shuffle(order)
    os.makedirs(out, exist_ok=True)
    key = {}
    for i, name in enumerate(order, 1):
        im = Image.open(os.path.join(kit, name + tail)).convert('RGBA')
        card = Image.new('RGBA', (im.width + 2 * PAD, im.height + 2 * PAD), CARD)
        card.alpha_composite(im, (PAD, PAD))
        num = 'b%03d' % i
        card.convert('RGB').save(os.path.join(out, num + '.png'))
        key[num] = {'sprite': name, 'w': im.width, 'h': im.height}
    # sheets: eight numbered pictures to a sheet, so a judge reads a few files, not a hundred
    nums = sorted(key)
    for i in range(0, len(nums), 6):
        cards = [Image.open(os.path.join(out, n + '.png')) for n in nums[i:i + 6]]
        sh = Image.new('RGB', (3 * 400, 2 * 330), (60, 60, 60))
        for j, (n, c) in enumerate(zip(nums[i:i + 6], cards)):
            c.thumbnail((380, 290))
            sh.paste(c, ((j % 3) * 400 + 8, (j // 3) * 330 + 28))
            ImageDraw.Draw(sh).text(((j % 3) * 400 + 8, (j // 3) * 330 + 8), n, fill=(255, 255, 255))
        sh.save(os.path.join(out, 'sheet%02d.png' % (i // 6 + 1)))
    with open(keyfile, 'w', encoding='ascii', newline='\n') as fh:
        json.dump({'scale': scale, 'kit': kit, 'count': len(key), 'key': key}, fh, indent=1)
    print('%d sprites written to %s' % (len(key), out))
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv))

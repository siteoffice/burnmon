# Draws No.Far, the cleaning robot of the Herdr Station, in the palette of each scene, and the
# picker preview of the scene "station" (chain A3, turn SC.4). Run from this folder:
#   python draw_nofar.py
# Writes nofar_1.png and nofar_2.png into ../../herdr-app/scenes/station and .../site, and
# preview.png into .../station. Everything is drawn here as pixel art for ZND, CC0, at its final
# size (the Herdr scale step smooths a stretched picture, row S2 of SC.1). The preview is put
# together from the pictures already in the scene folder. Needs Pillow. LF, pure ASCII.
import os
from PIL import Image, ImageDraw

HERE = os.path.dirname(os.path.abspath(__file__))
SCENES = os.path.join(HERE, '..', '..', 'herdr-app', 'scenes')

INK = (24, 28, 38, 255)
WHEEL = (70, 76, 88, 255)

PALETTES = {
    # body, trim, eye
    'site': ((240, 190, 40, 255), (196, 200, 208, 255), (255, 255, 255, 255)),
    'station': ((132, 146, 172, 255), (86, 98, 124, 255), (120, 220, 255, 255)),
}


def nofar(frame, body, trim, eye):
    # 18 by 24: an antenna, a boxy head with two eyes, a body with a panel, two arms, two wheels.
    # The two frames differ in the antenna tip, the arms and the wheel spokes, so a walk reads.
    im = Image.new('RGBA', (18, 24), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.line([(9, 2), (9, 4)], fill=INK)
    if frame == 0:
        d.line([(8, 0), (10, 0)], fill=eye)
        d.point((9, 1), fill=INK)
    else:
        d.line([(9, 0), (11, 0)], fill=eye)
        d.point((10, 1), fill=INK)
        d.point((9, 1), fill=INK)
    d.rectangle([3, 5, 14, 12], fill=body, outline=INK)
    d.rectangle([5, 7, 6, 8], fill=eye)
    d.rectangle([11, 7, 12, 8], fill=eye)
    d.line([(7, 10), (10, 10)], fill=INK)
    d.rectangle([2, 13, 15, 19], fill=trim, outline=INK)
    d.rectangle([6, 15, 11, 17], fill=body, outline=INK)
    ay = 14 + frame
    d.rectangle([0, ay, 1, ay + 4], fill=trim, outline=INK)
    d.rectangle([16, ay, 17, ay + 4], fill=trim, outline=INK)
    for x0 in (2, 11):
        d.rectangle([x0, 20, x0 + 4, 23], fill=WHEEL, outline=INK)
        d.point((x0 + 2, 21 + frame), fill=trim)
    return im


def station_preview(folder):
    # 320 by 180: the room of the station scene, two desks (one working, one idle), a plant, No.Far
    def load(name):
        return Image.open(os.path.join(folder, name)).convert('RGBA')

    w, h = 320, 180
    im = Image.new('RGBA', (w, h), (26, 31, 42, 255))
    tile = load('wall_tile.png')
    for x in range(0, w, 32):
        im.alpha_composite(tile, (x, 0))
    im.alpha_composite(load('window_stars.png'), (20, 3))
    im.alpha_composite(load('wall_screen.png'), (80, 4))
    im.alpha_composite(load('window_stars.png'), (130, 3))
    for dx, agent, glow in ((40, 'agent_working_1.png', True), (170, 'agent_idle.png', False)):
        im.alpha_composite(load('desk.png'), (dx + 4, 70))
        im.alpha_composite(load(agent), (dx + 16, 38))
        if glow:
            im.alpha_composite(load('monitor_glow.png'), (dx + 50, 76))
    im.alpha_composite(load('plant.png'), (w - 58 - 6, h - 40 - 6))
    im.alpha_composite(load('nofar_1.png'), (118, 150))
    return im


for name, (body, trim, eye) in PALETTES.items():
    folder = os.path.join(SCENES, name)
    os.makedirs(folder, exist_ok=True)
    for frame in (0, 1):
        nofar(frame, body, trim, eye).save(os.path.join(folder, 'nofar_%d.png' % (frame + 1)), optimize=True)
station_preview(os.path.join(SCENES, 'station')).save(os.path.join(SCENES, 'station', 'preview.png'), optimize=True)
print('wrote No.Far for', ', '.join(PALETTES), 'and the station preview')

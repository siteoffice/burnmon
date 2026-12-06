# Builds the sprite folder of the scene "station" (chain A3, turn SC.2). Run from this folder:
#   python draw_scene_station.py
# Copies the desk, agent, bubble, glow and plant pictures of the Herdr mod "station" into
# ../../herdr-app/scenes/station/ (CC0, Kenney Space Kit, see THIRD-PARTY.md) and draws the
# three new wall pieces as pixel art: a wall tile, a window onto the stars and a wall screen.
# The new pieces are drawn for ZND, CC0. Every picture is drawn at its final size (the Herdr
# scale step smooths a stretched picture, row S2 of SC.1). Needs Pillow. LF, pure ASCII.
import os, shutil
from PIL import Image, ImageDraw

HERE = os.path.dirname(os.path.abspath(__file__))
SRC = os.path.join(HERE, '..', '..', 'herdr-app', 'mods', 'station', 'sprites')
OUT = os.path.join(HERE, '..', '..', 'herdr-app', 'scenes', 'station')
os.makedirs(OUT, exist_ok=True)

for name in ('desk', 'agent_idle', 'agent_working_1', 'agent_working_2', 'bubble', 'monitor_glow', 'plant'):
    shutil.copyfile(os.path.join(SRC, name + '.png'), os.path.join(OUT, name + '.png'))

WALL = (38, 46, 62, 255)
SEAM = (30, 37, 50, 255)
LIGHT = (50, 60, 80, 255)
FRAME = (120, 132, 156, 255)
FRAME_D = (70, 80, 100, 255)
SKY = (12, 16, 30, 255)


def wall_tile():
    # 32 by 28: a panel with a seam on the right and a lighter top edge, so a row of them
    # reads as one panelled wall
    im = Image.new('RGBA', (32, 28), WALL)
    d = ImageDraw.Draw(im)
    d.line([(0, 0), (31, 0)], fill=LIGHT)
    d.line([(31, 0), (31, 27)], fill=SEAM)
    d.line([(0, 27), (31, 27)], fill=SEAM)
    for x in (6, 15, 24):
        d.point((x, 13), fill=SEAM)
    return im


def window_stars():
    # 36 by 22: a frame, a night sky, a few stars, a cross bar
    im = Image.new('RGBA', (36, 22), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.rectangle([0, 0, 35, 21], fill=FRAME_D)
    d.rectangle([1, 1, 34, 20], fill=FRAME)
    d.rectangle([3, 3, 32, 18], fill=SKY)
    for x, y, c in ((6, 6, (255, 255, 255, 255)), (12, 12, (255, 240, 170, 255)), (20, 5, (255, 255, 255, 255)),
                    (26, 14, (200, 220, 255, 255)), (29, 7, (255, 240, 170, 255)), (9, 15, (200, 220, 255, 255))):
        d.point((x, y), fill=c)
    d.line([(17, 3), (17, 18)], fill=FRAME)
    d.line([(3, 10), (32, 10)], fill=FRAME)
    return im


def wall_screen():
    # 30 by 20: a dark frame and a screen with three lines of green text and a lit corner
    im = Image.new('RGBA', (30, 20), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.rectangle([0, 0, 29, 19], fill=(22, 26, 36, 255))
    d.rectangle([2, 2, 27, 17], fill=(20, 52, 60, 255))
    for y, w in ((5, 16), (9, 20), (13, 11)):
        d.line([(4, y), (4 + w, y)], fill=(110, 230, 160, 255))
    d.point((25, 15), fill=(255, 255, 255, 255))
    return im


wall_tile().save(os.path.join(OUT, 'wall_tile.png'))
window_stars().save(os.path.join(OUT, 'window_stars.png'))
wall_screen().save(os.path.join(OUT, 'wall_screen.png'))
print('wrote', sorted(os.listdir(OUT)))

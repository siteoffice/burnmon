# Repairs of the station sprites by the review of NR.19 (night run NR, turn NR.20, step P.3): the gravity ring,
# the reactor, the lost sock and the robot arm, redrawn so that each passes the naming test. Own drawings, no
# pack, nothing downloaded. place_station_more.py takes these names over at its end. Needs Pillow. LF, pure ASCII.
import math
from PIL import Image, ImageDraw
import place_station_art as S
from place_art import canvas, hexc, INK, WHITE, GREY_D


def gravity_ring(frame=0):
    """5 by 5 tiles (80 by 80): a gravity wheel set in the deck. A thick rim with a lit cabin window at each of
    eight places, eight spokes, a hub with a dome, a shadow under the rim. frame 1 turns the wheel by half a
    step and draws three short motion arcs."""
    im, d = canvas(80, 80)
    d.ellipse([3, 6, 79, 79], fill=hexc('3a4454'))
    d.ellipse([0, 0, 76, 76], fill=hexc('c4ccd8'), outline=INK)
    d.ellipse([5, 5, 71, 71], fill=hexc('6a7688'), outline=INK)
    d.ellipse([11, 11, 65, 65], fill=hexc('1c2430'), outline=INK)
    for k in range(8):
        a = math.radians(k * 45 + frame * 22.5)
        x0, y0 = 38 + math.cos(a) * 12, 38 + math.sin(a) * 12
        x1, y1 = 38 + math.cos(a) * 29, 38 + math.sin(a) * 29
        d.line([(x0, y0), (x1, y1)], fill=INK, width=5)
        d.line([(x0, y0), (x1, y1)], fill=hexc('96a2b4'), width=3)
    for k in range(8):
        a = math.radians(k * 45 + 22.5 + frame * 22.5)
        cx, cy = 38 + math.cos(a) * 32, 38 + math.sin(a) * 32
        d.rectangle([cx - 4, cy - 4, cx + 4, cy + 4], fill=hexc('2a3444'), outline=INK)
        d.rectangle([cx - 2, cy - 2, cx + 2, cy + 2], fill=hexc('f5d870') if (k + frame) % 2 == 0 else hexc('c8a850'))
    d.ellipse([24, 24, 52, 52], fill=hexc('8a96a8'), outline=INK)
    d.ellipse([28, 28, 48, 48], fill=hexc('c4ccd8'), outline=INK)
    d.ellipse([32, 31, 44, 43], fill=hexc('e08a3c'), outline=INK)
    d.point((35, 34), fill=WHITE)
    if frame:
        for r in (35, 39, 43):
            d.arc([38 - r, 38 - r, 38 + r, 38 + r], 300, 340, fill=hexc('3cc8c0'))
    return im, []


def reactor(vent=False):
    """3 by 4 tiles (48 by 64): a standing reactor core. A tall steel cylinder with a rounded top, a cyan glowing
    core tube between two collars, coolant pipes at both sides, a round gauge, a hazard stripe at the foot.
    vent adds a plume of steam from the valve on top."""
    im, d = canvas(48, 64)
    d.ellipse([4, 52, 44, 63], fill=hexc('3a4454'), outline=INK)
    d.rectangle([8, 12, 39, 56], fill=hexc('7a8698'), outline=INK)
    d.rectangle([8, 12, 13, 56], fill=hexc('b8c4d4'))
    d.rectangle([35, 12, 39, 56], fill=hexc('566274'))
    d.ellipse([8, 6, 39, 18], fill=hexc('b8c4d4'), outline=INK)
    d.rectangle([20, 2, 27, 9], fill=hexc('96a2b4'), outline=INK)
    d.rectangle([18, 0, 29, 3], fill=hexc('c4ccd8'), outline=INK)
    d.rectangle([14, 20, 33, 44], fill=hexc('0c2a34'), outline=INK)
    d.rectangle([19, 22, 28, 42], fill=hexc('3cc8e8'))
    d.rectangle([22, 22, 25, 42], fill=hexc('c8f4fc'))
    for y in (20, 44):
        d.rectangle([10, y, 37, y + 2], fill=hexc('3a4454'), outline=INK)
    for x in (1, 41):
        d.rectangle([x, 22, x + 5, 50], fill=hexc('c8a050'), outline=INK)
        d.line([(x + 2, 24), (x + 2, 48)], fill=hexc('f0d070'))
    d.line([(6, 28), (9, 28)], fill=INK, width=2)
    d.line([(39, 34), (42, 34)], fill=INK, width=2)
    d.ellipse([29, 46, 37, 54], fill=hexc('e8ecf0'), outline=INK)
    d.line([(33, 50), (35, 47)], fill=hexc('e04838'))
    for x in range(9, 40, 8):
        d.polygon([(x, 59), (x + 4, 59), (x + 8, 55), (x + 4, 55)], fill=hexc('f0c020'))
    if vent:
        for (cx, cy, r) in ((24, -1, 4), (30, -3, 3), (19, -3, 3)):
            d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=hexc('e8f0f8'))
    return im, []


def sock():
    """22 by 16: one lost striped sock floating, a leg, a heel and a toe, a loose cuff, two float lines."""
    im, d0 = canvas(31, 23)
    d = Z(d0, 1.4)
    d.rectangle([4, 1, 11, 10], fill=hexc('e8ecf0'), outline=INK)
    d.rectangle([4, 1, 11, 3], fill=hexc('e04838'), outline=INK)
    d.rectangle([5, 6, 10, 7], fill=hexc('e04838'))
    d.rectangle([4, 9, 19, 14], fill=hexc('e8ecf0'), outline=INK)
    d.rectangle([14, 9, 19, 14], fill=hexc('e04838'), outline=INK)
    d.rectangle([2, 10, 4, 12], fill=hexc('e8ecf0'), outline=INK)
    d.line([(1, 4), (3, 4)], fill=hexc('8a9ab8'))
    d.line([(0, 7), (2, 7)], fill=hexc('8a9ab8'))
    return im, []


class Z:
    """A drawing proxy that multiplies every coordinate by f (1.5 for the big arm) so one drawing serves two sizes."""
    def __init__(self, d, f):
        self.d, self.f = d, f

    def _p(self, pts):
        flat = []
        for p in pts:
            flat.extend(p if isinstance(p, (list, tuple)) else [p])
        return [int(round(v * self.f)) for v in flat]

    def rectangle(self, b, **k):
        v = self._p(b)
        self.d.rectangle(v, **k)

    def ellipse(self, b, **k):
        self.d.ellipse(self._p(b), **k)

    def line(self, pts, fill=None, width=1):
        self.d.line(self._p(pts), fill=fill, width=max(1, int(round(width * self.f))))

    def polygon(self, pts, **k):
        self.d.polygon(self._p(pts), **k)


def robot_arm(frame=0):
    """12 by 5 tiles (192 by 80), the main landmark, one and a half times the old arm: a wide base plate, an
    upright boom, a shoulder joint, a forearm and a claw that holds a cargo box. frame 1 lifts the forearm."""
    im, d0 = canvas(192, 80)
    d = Z(d0, 1.5)
    d.rectangle([4, 46, 62, 52], fill=hexc('6a7688'), outline=INK)
    d.rectangle([4, 46, 62, 47], fill=hexc('b8c4d4'))
    for x in range(8, 60, 10):
        d.rectangle([x, 49, x + 2, 50], fill=hexc('3a4454'))
    d.rectangle([26, 36, 42, 46], fill=hexc('8a96a8'), outline=INK)
    d.ellipse([22, 32, 38, 48], fill=hexc('b8c4d4'), outline=INK)
    d.line([(30, 38), (30, 14)], fill=INK, width=13)
    d.line([(30, 38), (30, 14)], fill=hexc('d8dee8'), width=10)
    d.line([(28, 34), (28, 16)], fill=hexc('f0f4f8'), width=1)
    d.ellipse([22, 6, 40, 24], fill=hexc('e08a3c'), outline=INK)
    d.ellipse([28, 12, 34, 18], fill=hexc('f0b060'))
    ey = 13 - frame * 3
    d.line([(31, 15), (72, ey)], fill=INK, width=12)
    d.line([(31, 15), (72, ey)], fill=hexc('d8dee8'), width=9)
    d.line([(34, 13), (70, ey - 2)], fill=hexc('f0f4f8'), width=1)
    d.ellipse([64, ey - 8, 82, ey + 8], fill=hexc('e08a3c'), outline=INK)
    d.rectangle([78, ey - 4, 90, ey + 3], fill=hexc('8a96a8'), outline=INK)
    d.polygon([(90, ey - 6), (104, ey - 6), (104, ey - 3), (93, ey - 3)], fill=hexc('c4ccd8'), outline=INK)
    d.polygon([(90, ey + 5), (104, ey + 5), (104, ey + 2), (93, ey + 2)], fill=hexc('c4ccd8'), outline=INK)
    d.rectangle([98, ey - 3, 122, ey + 16], fill=hexc('c8a050'), outline=INK)
    d.line([(98, ey + 6), (122, ey + 6)], fill=hexc('8a6a30'))
    d.line([(110, ey - 3), (110, ey + 16)], fill=hexc('8a6a30'))
    d.rectangle([62, 22, 76, 26], fill=hexc('3cc8c0'))
    return im, []

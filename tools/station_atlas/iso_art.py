#!/usr/bin/env python3
"""iso_art.py: shared helpers of the drawn 3D scenes (evening-office-3d, daylight-city-3d, neon-hub-3d).

The ground is an isometric grid: one tile is 80 by 40 px, x runs down to the right, y down to the left, z up. Solid
things are boxes with three lit faces (top, left, right), so every object has volume and one light direction. A
scene places units on plots (stage key units.mode "plots"): each plot has spots for figures and the engine draws
everything that stands on the ground from back to front. A figure is a work place with its person in one picture;
the cap is a mask in the state colour. No part holds a text element. Own drawings, standard library only.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from cat_cafe_art import SCENES, ST, base_stage, demo_cast, dumps, lin, maskgrad, parts_rows, rad, run, scene_json, svg  # noqa: E402,F401

HW, HH = 40, 20
LIGHTS = ("day", "night")


def n(v):
    return ("%.1f" % v).rstrip("0").rstrip(".") if "." in "%.1f" % v else "%.1f" % v


def walk(iso, x0, x1, y, steps):
    """No.Far's path along the line y of the ground, from tile x0 to x1: the nofar keys of the stage file."""
    a, b = iso.p(x0, y)
    step = round((x1 - x0) * HW / steps)
    return {"x0": round(a) - 126, "x1": round(a) - 126 + step * steps, "step": step, "slope": HH / HW, "y": round(b) - 58}


def shade(col, k):
    """The colour times k (under 1 darker), or mixed to white by k - 1 (over 1)."""
    c = [int(col[i:i + 2], 16) for i in (1, 3, 5)]
    c = [round(v * k) if k <= 1 else round(v + (255 - v) * (k - 1)) for v in c]
    return "#%02x%02x%02x" % tuple(min(255, max(0, v)) for v in c)


class Iso:
    """Draws in tiles from an origin (the screen point of tile 0,0)."""

    def __init__(self, ox, oy, line=None, lw=1.5):
        self.ox, self.oy, self.line, self.lw = ox, oy, line, lw

    def p(self, x, y, z=0):
        return self.ox + (x - y) * HW, self.oy + (x + y) * HH - z

    def poly(self, pts, fill, extra=""):
        d = "M" + "L".join("%s %s" % (n(a), n(b)) for a, b in (self.p(*q) for q in pts)) + "z"
        s = ' stroke="%s" stroke-width="%s" stroke-linejoin="round"' % (self.line, self.lw) if self.line and "stroke" not in extra else ""
        return '<path d="%s" fill="%s"%s%s/>' % (d, fill, s, (" " + extra) if extra else "")

    def flat(self, x, y, dx, dy, fill, z=0, extra=""):
        return self.poly([(x, y, z), (x + dx, y, z), (x + dx, y + dy, z), (x, y + dy, z)], fill, extra)

    def left(self, x, y, dx, z, h, fill, extra=""):
        """A panel on a face that looks down to the left (constant y)."""
        return self.poly([(x, y, z), (x + dx, y, z), (x + dx, y, z + h), (x, y, z + h)], fill, extra)

    def right(self, x, y, dy, z, h, fill, extra=""):
        """A panel on a face that looks down to the right (constant x)."""
        return self.poly([(x, y, z), (x, y + dy, z), (x, y + dy, z + h), (x, y, z + h)], fill, extra)

    def box(self, x, y, dx, dy, h, col, z=0, top=None):
        return (self.left(x, y + dy, dx, z, h, shade(col, .8)) + self.right(x + dx, y, dy, z, h, shade(col, .6))
                + self.flat(x, y, dx, dy, top or shade(col, 1.12), z + h))

    def shadow(self, x, y, dx, dy, op=".22"):
        return self.flat(x, y, dx, dy, "#000000", 0, 'fill-opacity="%s" stroke="none"' % op)

    def disc(self, x, y, r, fill, z=0, extra=""):
        a, b = self.p(x, y, z)
        return '<ellipse cx="%s" cy="%s" rx="%s" ry="%s" fill="%s" %s/>' % (n(a), n(b), n(r * HW * 1.41), n(r * HH * 1.41), fill, extra)

    def tree(self, x, y, s=1.0, pot=None, leaf="#2f8a4c"):
        a, b = self.p(x, y)
        o = self.disc(x, y, .34 * s, "#000000", 0, 'fill-opacity=".22"')
        if pot:
            o += self.box(x - .18 * s, y - .18 * s, .36 * s, .36 * s, 15 * s, pot)
            b -= 13 * s
        else:
            o += '<path d="M%s %sv%s" stroke="#6b4326" stroke-width="%s"/>' % (n(a), n(b), n(-16 * s), n(5 * s))
            b -= 8 * s
        for dx, dy, r, k in ((-8, -13, 11, .78), (8, -13, 11, .66), (0, -23, 13, 1), (-4, -27, 6, 1.18)):
            o += '<circle cx="%s" cy="%s" r="%s" fill="%s"/>' % (n(a + dx * s), n(b + dy * s), n(r * s), shade(leaf, k))
        return o


# ---------------------------------------------------------------- the figure: a work place with its person
# The box of a figure: tile 0,0 of the work place sits at (117, 62), the person's axis is the middle of the box.
FW, FH, FX, FY = 190, 130, 117, 62
FIGB = (0, 0, FW, FH)
HEAD = (95, 45)
SIGN_DY = 139
FIGS = ["fig_work", "fig_work_a", "fig_work_b", "fig_needs", "fig_done", "fig_idle", "fig_empty"]
MASKS = ["mask_cap", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"]


def spot(iso, x, y):
    """Where the engine puts a figure whose work place starts at tile x, y: its middle and its bottom."""
    a, b = iso.p(x, y)
    return {"x": round(a - FX + FW / 2), "y": round(b - FY + FH)}


def person(T, pose, look):
    shirt, hair, skin = T["looks"][look]
    ink = T["ink"]
    hx, hy = HEAD
    o = ['<path d="M%d 88c-2 -17 3 -27 15 -27s17 10 15 27z" fill="%s"/>' % (hx - 15, shirt),
         '<path d="M%d 88c1 -14 0 -22 -5 -26c8 1 12 10 10 26z" fill="%s"/>' % (hx + 10, shade(shirt, .7))]
    arm = 'fill="none" stroke="%s" stroke-width="6" stroke-linecap="round" stroke-linejoin="round"' % shade(shirt, .88)
    hand = lambda x, y: '<circle cx="%s" cy="%s" r="3.4" fill="%s"/>' % (x, y, skin)
    if pose == "needs":
        o += ['<path d="M%d 69L%d 56L%d 36" %s/>' % (hx + 12, hx + 23, hx + 25, arm), hand(hx + 25, 33)]
    elif pose == "idle":
        o += ['<path d="M%d 70L%d 80L%d 72" %s/>' % (hx - 11, hx - 17, hx - 8, arm),
              '<path d="M%d 64h8v9h-8z" fill="#f4f0e4"/><path d="M%d 61q2 -3 0 -6M%d 61q2 -3 0 -6" stroke="#ffffff" stroke-opacity=".7" fill="none"/>' % (hx - 12, hx - 10, hx - 6)]
    elif pose == "done":
        o += ['<path d="M%d 68L%d 60L%d 63" %s/>' % (hx + 12, hx + 21, hx + 13, arm), '<path d="M%d 68L%d 60L%d 63" %s/>' % (hx - 12, hx - 21, hx - 13, arm)]
    else:
        up = 4 if pose == "b" else 0
        o += ['<path d="M%d 70L%d 76L%d %d" %s/>' % (hx + 11, hx + 20, hx + 27, 66 - up, arm), hand(hx + 28, 65 - up)]
    o += ['<circle cx="%d" cy="%d" r="11.5" fill="%s"/>' % (hx, hy + 5, skin),
          '<path d="M%d %da11.5 11.5 0 0 1 23 0c-3 -2 -5 2 -8 -1c-4 4 -8 2 -10 4c-1 4 -2 5 -4 6c-1 -3 -1 -6 -1 -9z" fill="%s"/>' % (hx - 12, hy + 5, hair)]
    eye = '<path d="M%d %dh3M%d %dh3" stroke="%s" stroke-width="1.6"/>' if pose == "idle" else '<path d="M%d %dv3M%d %dv3" stroke="%s" stroke-width="2" stroke-linecap="round"/>'
    o.append(eye % (hx - 2, hy + 7, hx + 6, hy + 7, ink))
    if pose in ("done", "idle"):
        o.append('<path d="M%d %dq3 3 6 0" stroke="%s" stroke-width="1.4" fill="none"/>' % (hx - 1, hy + 12, ink))
    return "".join(o)


def figure(T, light, name):
    """One state of a work place. T is the theme of the scene: desk, seat, looks, screen colours, lamp."""
    I = Iso(FX, FY, T.get("line"), T.get("lw", 1))
    pose = {"fig_work": "a", "fig_work_a": "a", "fig_work_b": "b", "fig_needs": "needs", "fig_done": "done", "fig_idle": "idle", "fig_empty": ""}[name]
    look = {"fig_work": 0, "fig_work_a": 1, "fig_work_b": 1, "fig_needs": 2, "fig_done": 3, "fig_idle": 4, "fig_empty": 0}[name]
    if T.get("place"):
        # a scene with a work place of its own: what stands behind the person, the person, what stands in front
        behind, front = T["place"](I, T, light, pose)
        return behind + (T.get("actor", person)(T, pose, look) if pose else "") + front
    desk, seat = T["desk"], T["seat"]
    o = [I.shadow(-.05, -.02, 1.85, .95), I.shadow(.15, .95, .8, .65)]
    # the desk: two side panels, a top, then what stands on it
    o += [I.box(.06, .08, .14, .64, 24, shade(desk, .8)), I.box(1.5, .08, .14, .64, 24, shade(desk, .8)), I.box(0, 0, 1.7, .8, 5, desk, 24)]
    on = pose != ""
    scr = T["screen"][0] if pose in ("a", "b", "needs", "done") else T["screen"][1] if on else T["screen"][2]
    o += [I.box(1.0, .2, .12, .1, 6, T["metal"], 29), I.box(.62, .18, .86, .09, 25, T["metal"], 34), I.left(.67, .275, .76, 37, 19, scr, 'stroke="none"')]
    if pose in ("a", "b"):
        for k, w in enumerate((.5, .34, .44) if pose == "a" else (.34, .5, .26)):
            o.append(I.left(.73, .28, w, 51 - 5 * k, 2, T["code"], 'stroke="none"'))
    o.append(I.flat(.72, .5, .6, .2, shade(T["metal"], 1.25), 29.5))
    if T.get("lamp"):
        a, b = I.p(.2, .25, 29)
        lit = light == "night" and on
        o.append('<path d="M%s %sv-17" stroke="%s" stroke-width="2.5"/><path d="M%s %sl5 -12h9l5 12z" fill="%s"/>' % (n(a), n(b), T["metal"], n(a - 9.5), n(b - 14), T["lamp"] if lit else shade(T["lamp"], .72)))
        if lit:
            o.append('<ellipse cx="%s" cy="%s" rx="34" ry="17" fill="url(#iso-pool)"/>' % (n(a), n(b + 1)))
    if pose == "done":
        o.append(I.box(1.42, .45, .2, .2, 4, "#ffffff", 29))
    # the seat and the person; the back of the seat is in front of the person
    o.append(I.box(.22, .98, .62, .56, 6, seat, 13))
    a, b = I.p(.53, 1.26)
    o.append('<path d="M%s %sv-12M%s %sl-13 5M%s %sl13 5" stroke="%s" stroke-width="3" stroke-linecap="round"/>' % (n(a), n(b - 1), n(a), n(b - 3), n(a), n(b - 3), T["metal"]))
    if pose:
        o.append(T.get("actor", person)(T, pose, look))
    o.append(I.box(.2, 1.5, .66, .1, 25, seat, 16))
    return "".join(o)


def mask_cap():
    x, y = HEAD
    return ('<path d="M%d %da12.5 12.5 0 0 1 25 0z" fill="#FFFFFF"/><path d="M%d %dh13c4 0 5 4 1 4h-14z" fill="#FFFFFF"/>' % (x - 12.5, y + 1, x + 3, y - 2))


def mask_flag():
    x, y = HEAD
    return '<path d="M%d %dv-20" stroke="#FFFFFF" stroke-width="2.5"/><path d="M%d %dh19l-5 6l5 6h-19z" fill="#FFFFFF"/>' % (x + 25, y - 12, x + 26, y - 32)


def mask_tick():
    return '<circle cx="152" cy="36" r="11" fill="none" stroke="#FFFFFF" stroke-width="3"/><path d="M146 36l5 5l8 -9" fill="none" stroke="#FFFFFF" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round"/>'


rad("iso-pool", [(0, "#ffe2a0", ".75"), (1, "#ffe2a0", 0)])


def robot(body="#40e0b0", dark="#10131c", fr=0):
    """No.Far as a small block robot, in the 252 by 84 box of the stage engine, with his broom."""
    I = Iso(126, 48)
    s = 3 if fr else -3
    return (I.disc(.1, .1, .34, "#000000", -2, 'fill-opacity=".25"') + '<path d="M%d 34L%d 70" stroke="#c98a4b" stroke-width="3"/><path d="M%d 66h16l3 9h-22z" fill="#ffd166"/>' % (148, 158 + s, 150 + s)
            + I.box(-.18, -.18, .6, .6, 18, "#e8edf4", -8) + I.box(-.22, -.22, .68, .68, 20, dark, 11, body)
            + I.left(-.14, .461, .5, 16, 11, body) + '<circle cx="113" cy="39" r="2.2" fill="%s"/><circle cx="122" cy="43" r="2.2" fill="%s"/>' % (dark, dark)
            + '<path d="M128 19v-9" stroke="#9fb0c4" stroke-width="2"/><circle cx="128" cy="8" r="3.5" fill="#ffc94d"/>')


def lamp(body, lit):
    """The needs-you light: a beacon on a bracket, 60 by 64."""
    return ('<path d="M6 60h48" stroke="%s" stroke-width="6" stroke-linecap="round"/><path d="M18 56v-8h24v8z" fill="%s"/>' % (body, shade(body, .8))
            + ('<path d="M22 46V30a8 8 0 0 1 16 0v16z" fill="#ffffff" fill-opacity=".35"/><path d="M26 42V31a4 4 0 0 1 4 -4" stroke="#ffffff" stroke-width="2.5" fill="none"/>' if lit
               else '<path d="M18 48V30a12 12 0 0 1 24 0v18z" fill="#6b3034"/><path d="M24 42V31a6 6 0 0 1 5 -6" stroke="#ffffff" stroke-opacity=".35" stroke-width="3" fill="none"/>'))


def arms(col, pose, hand, w=6):
    """The arms of a figure by pose, with a hand (or paw) in its own colour."""
    hx, _ = HEAD
    a = 'fill="none" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"' % (col, w)
    h = lambda x, y: '<circle cx="%s" cy="%s" r="3.6" fill="%s"/>' % (x, y, hand)
    if pose == "needs":
        return '<path d="M%d 70L%d 56L%d 36" %s/>' % (hx + 12, hx + 23, hx + 25, a) + h(hx + 25, 33)
    if pose == "done":
        return '<path d="M%d 69L%d 59M%d 69L%d 59" %s/>' % (hx + 12, hx + 22, hx - 12, hx - 22, a) + h(hx + 23, 57) + h(hx - 23, 57)
    if pose == "idle":
        return '<path d="M%d 70L%d 80L%d 78" %s/>' % (hx - 11, hx - 15, hx - 4, a) + h(hx - 3, 78)
    y = 62 if pose == "b" else 67
    return '<path d="M%d 70L%d 76L%d %d" %s/>' % (hx + 11, hx + 20, hx + 27, y, a) + h(hx + 28, y - 1)


def robot_worker(T, pose, look):
    """A small white robot: a dark visor with lit eyes, one accent colour per look."""
    x, y = HEAD
    acc = T["looks"][look][0]
    eye = {"idle": "M%d %dh5M%d %dh5", "done": "M%d %dq2.5 -4 5 0M%d %dq2.5 -4 5 0"}.get(pose, "M%d %dv4M%d %dv4")
    ex = (x - 4, y + 5, x + 5, y + 5)
    return ('<path d="M%d 90v-20a9 9 0 0 1 9 -9h12a9 9 0 0 1 9 9v20z" fill="#eef2f6"/><path d="M%d 90v-25q5 2 5 7v18z" fill="#b9c4d0"/><rect x="%d" y="70" width="12" height="8" rx="2" fill="%s"/>' % (x - 15, x + 10, x - 7, acc)
            + '<rect x="%d" y="%d" width="28" height="22" rx="8" fill="#f7fafc"/><path d="M%d %dq6 2 6 9v5q0 6 -6 8z" fill="#c4ced9"/><rect x="%d" y="%d" width="20" height="12" rx="5" fill="#16202c"/>' % (x - 14, y - 6, x + 8, y - 6, x - 8, y)
            + '<path d="%s" stroke="#6ff2ff" stroke-width="2.6" stroke-linecap="round" fill="none"/>' % (eye % ex) + arms("#d4dde6", pose, acc, 5))


def cap_light():
    x, y = HEAD
    return '<path d="M%d %da11 8 0 0 1 22 0z" fill="#FFFFFF"/><path d="M%d %dv-7" stroke="#FFFFFF" stroke-width="2.4"/><circle cx="%d" cy="%d" r="4" fill="#FFFFFF"/>' % (x - 11, y - 5, x, y - 11, x, y - 20)


def astronaut(T, pose, look):
    """A white suit with a pack, a round helmet and a dark visor."""
    x, y = HEAD
    acc = T["looks"][look][0]
    z = '<path d="M%d %dh4M%d %dh4" stroke="#8fb4d8" stroke-width="1.8"/>' % (x - 1, y + 6, x + 6, y + 6) if pose == "idle" else ""
    return ('<rect x="%d" y="62" width="14" height="26" rx="4" fill="#9aa6b6"/>' % (x - 22)
            + '<path d="M%d 90c-2 -18 3 -28 16 -28s18 10 16 28z" fill="#f2f5f9"/><path d="M%d 90c1 -14 0 -22 -5 -27c9 1 13 11 11 27z" fill="#bcc7d4"/><rect x="%d" y="74" width="11" height="8" rx="2" fill="%s"/>' % (x - 16, x + 10, x - 6, acc)
            + '<circle cx="%d" cy="%d" r="15" fill="#f7fafc"/><path d="M%d %da15 15 0 0 1 0 24q6 -12 0 -24z" fill="#c0cad6"/>' % (x, y + 4, x + 9, y - 8)
            + '<rect x="%d" y="%d" width="21" height="16" rx="7.5" fill="#1b2740"/><path d="M%d %dq4 -3 9 -2" stroke="#9fd4ff" stroke-width="2.4" stroke-linecap="round" fill="none"/>' % (x - 8, y - 3, x - 4, y + 2) + z + arms("#dfe6ee", pose, acc, 7))


def cap_helmet():
    x, y = HEAD
    return '<path d="M%d %da15.5 15.5 0 0 1 27 -8l-4 3a11 11 0 0 0 -18 5z" fill="#FFFFFF"/><circle cx="%d" cy="%d" r="4.4" fill="#FFFFFF"/>' % (x - 15, y, x - 15, y + 5)


def cat(T, pose, look):
    """A cat that sits upright: fur, belly and stripes by look."""
    x, y = HEAD
    fur, dark, belly = T["looks"][look]
    ink = T["ink"]
    tail = '<path d="M%d 88c-16 2 -20 -10 -14 -20" fill="none" stroke="%s" stroke-width="7" stroke-linecap="round"/>' % (x - 12, dark)
    body = '<path d="M%d 91c-4 -18 2 -30 16 -30s20 12 16 30z" fill="%s"/><path d="M%d 91c-2 -11 1 -19 8 -19s10 8 8 19z" fill="%s"/>' % (x - 16, fur, x - 6, belly)
    ears = '<path d="M%d %dl0 -15l10 7zM%d %dl0 -15l-10 7z" fill="%s"/><path d="M%d %dl0 -7l5 4zM%d %dl0 -7l-5 4z" fill="#f2a8a0"/>' % (x - 13, y + 1, x + 13, y + 1, fur, x - 11, y - 3, x + 11, y - 3)
    head = '<ellipse cx="%d" cy="%d" rx="14.5" ry="12.5" fill="%s"/><path d="M%d %dv5M%d %dv4M%d %dv4" stroke="%s" stroke-width="2.4" stroke-linecap="round"/>' % (x, y + 6, fur, x - 11, y + 1, x - 8, y - 2, x + 12, y + 1, dark)
    eye = {"idle": "M%d %dq2.5 3 5 0M%d %dq2.5 3 5 0", "done": "M%d %dq2.5 -4 5 0M%d %dq2.5 -4 5 0"}.get(pose)
    eyes = ('<path d="%s" stroke="%s" stroke-width="1.8" fill="none" stroke-linecap="round"/>' % (eye % (x - 6, y + 6, x + 4, y + 6), ink)) if eye else '<ellipse cx="%d" cy="%d" rx="2.1" ry="3" fill="%s"/><ellipse cx="%d" cy="%d" rx="2.1" ry="3" fill="%s"/>' % (x - 4, y + 5, ink, x + 6, y + 5, ink)
    face = '<path d="M%d %dh4l-2 2.4z" fill="#d9695f"/><path d="M%d %dl-9 -2M%d %dl-9 1M%d %dl8 -2M%d %dl8 1" stroke="%s" stroke-width=".9"/>' % (x - 1, y + 10, x - 5, y + 11, x - 5, y + 12, x + 7, y + 11, x + 7, y + 12, ink)
    return tail + body + ears + head + eyes + face + arms(shade(fur, .9), pose, belly, 7)


def cap_small():
    x, y = HEAD
    return '<path d="M%d %da8.5 9 0 0 1 17 0z" fill="#FFFFFF"/><path d="M%d %dh11c3 0 3 3.4 0 3.4h-12z" fill="#FFFFFF"/>' % (x - 8, y - 3, x + 3, y - 5.5)


def builder(T, pose, look):
    """A person in a work vest with light stripes."""
    x, _ = HEAD
    return person(T, pose, look) + '<path d="M%d 79h24M%d 64l3 23M%d 64l-2 23" stroke="#fff6c8" stroke-width="2.6" stroke-opacity=".9"/>' % (x - 13, x - 8, x + 7)


def cap_hard():
    x, y = HEAD
    return '<path d="M%s %da13 13.5 0 0 1 26 0z" fill="#FFFFFF"/><rect x="%d" y="%d" width="35" height="4" rx="2" fill="#FFFFFF"/><rect x="%s" y="%d" width="5" height="9" rx="2" fill="#FFFFFF"/>' % (x - 13, y + 1, x - 16, y - 1, x - 2.5, y - 15)


def grid_plots(iso, px, py, spots, label, objects=None):
    """Plots on a grid of tiles: spots are (dx, dy) work places, label is the middle of the name plate, objects(k, x, y)
    gives what stands on plot k."""
    out = []
    for j, b in enumerate(py):
        for i, a in enumerate(px):
            x, y = iso.p(a + label[0], b + label[1])
            p = {"label": {"x": round(x), "y": round(y) - 9}, "spots": [spot(iso, a + dx, b + dy) for dx, dy in spots]}
            if objects:
                # what stands on a plot lies behind its own work places, so it is never drawn over them
                first = min(s["y"] for s in p["spots"]) - 1
                p["objects"] = [dict(q, depth=min(q["depth"], first)) for q in objects(j * len(px) + i, a, b)]
            out.append(p)
    return out


def house(iso, part, x, y, dx, dy, org, box, off=True):
    """One object of a plot: the part whose tile 0,0 is at org in its box, standing on dx by dy tiles."""
    a, b = iso.p(x, y)
    o = {"part": part, "x": round(a) - org[0], "y": round(b) - org[1], "w": box[2], "h": box[3], "depth": round(iso.p(x + dx, y + dy)[1])}
    return dict(o, off=part + "_off") if off else o


def texts(sub, col, scol):
    """The title, the line under it and the legend; col and scol give the colours by light."""
    return lambda l: [{"id": "title", "source": "scene_title", "words": "{title}", "x": 40, "y": 30, "w": 440, "h": 40, "px": 32, "col": col[l], "align": "left"},
                      {"id": "subtitle", "source": "scene_title", "words": sub, "x": 42, "y": 72, "w": 420, "h": 18, "px": 14, "col": scol[l], "align": "left"},
                      {"id": "legend", "source": "legend", "x": 40, "y": 672, "w": 560, "h": 18, "px": 12, "col": scol[l], "align": "left"}]


def board(frame, paper):
    """The meter board, 144 by 104; frame and paper give the colours by light."""
    return lambda l: '<rect x="2" y="2" width="140" height="100" rx="7" fill="%s"/><rect x="8" y="8" width="128" height="88" rx="4" fill="%s"/>' % (frame[l], paper[l])


def sky(gradient):
    return lambda l: '<rect width="320" height="700" fill="url(#%s-%s)"/>' % (gradient, l)


def laptop(iso, x, y, z, on, code="#a8f0ff", scr="#1d4c66"):
    """A laptop on a table top, its screen to the viewer."""
    return (iso.box(x, y, .62, .42, 2, "#aab4c0", z) + iso.box(x, y, .62, .05, 19, "#8b96a4", z + 2) + iso.left(x + .05, y + .055, .52, z + 5, 14, scr if on else "#2a3038", 'stroke="none"')
            + (iso.left(x + .1, y + .06, .34, z + 14, 2, code, 'stroke="none"') + iso.left(x + .1, y + .06, .22, z + 9, 2, code, 'stroke="none"') if on else ""))


# ---------------------------------------------------------------- one scene from its description
def build(c):
    """c: name, title, script, blurb, theme(light), plots, boxes {part: (box, fn(light))}, layers, style(light),
    texts(light), meter, lamp (x, y), nofar, more, legend, artboard, free. Returns the files of the scene."""
    lx, ly = c["lamp"]
    box = {f: FIGB for f in FIGS + ["mask_cap", "mask_flag", "mask_tick"]}
    box.update({"mask_glow_needs": (0, 0, 150, 150), "lamp_off": (0, 0, 60, 64), "lamp_on": (0, 0, 60, 64), "mask_lamp_bulb": (0, 0, 60, 64),
                "mask_lamp_glow": (0, 0, 170, 170), "nofar_a": (0, 0, 252, 84), "nofar_b": (0, 0, 252, 84)})
    draw = {f: (lambda l, f=f: figure(c["theme"](l), l, f)) for f in FIGS}
    glow = lambda r: (lambda l: '<circle cx="%d" cy="%d" r="%d" fill="url(#%s)"/>' % (r, r, r, maskgrad("#FFFFFF")))
    draw.update({"mask_cap": lambda l: c.get("cap", mask_cap)(), "mask_flag": lambda l: mask_flag(), "mask_tick": lambda l: mask_tick(), "mask_glow_needs": glow(75), "mask_lamp_glow": glow(85),
                 "mask_lamp_bulb": lambda l: '<path d="M18 48V30a12 12 0 0 1 24 0v18z" fill="#FFFFFF"/>',
                 "lamp_off": lambda l: lamp(c["lamp_col"], False), "lamp_on": lambda l: lamp(c["lamp_col"], True),
                 "nofar_a": lambda l: c.get("robot_under", "") + robot(c.get("robot", "#40e0b0"), fr=0) + c.get("robot_over", ""),
                 "nofar_b": lambda l: c.get("robot_under", "") + robot(c.get("robot", "#40e0b0"), fr=1) + c.get("robot_over", "")})
    for k, (b, fn) in c["boxes"].items():
        box[k], draw[k] = b, fn
    s = base_stage(c["name"], c["title"], parts_rows(box, MASKS))
    s["tints"][0] = {"part": "mask_cap", "tint": "state_working"}
    s["layers"] = [{"part": "back", "x": 0, "y": 0, "w": 1360, "h": 700}]
    s["front"] = []
    s["units"] = {"mode": "plots", "order": "agents_first", "max": len(c["plots"]), "sign_dy": SIGN_DY, "free": "fig_empty" if c.get("free", True) else "",
                  "label": {"h": 18, "pad": 9}, "chip": {"w": 34, "words": "+{n}"}, "more": {"spots": [], "words_more": "+{n} more units", "x": c["more"][0], "y": c["more"][1]}, "plots": c["plots"]}
    s["slots"] = {"count": max(len(p["spots"]) for p in c["plots"]), "more_words": "+{n}",
                  "glow": {"needs_you": {"part": "mask_glow_needs", "tint": "state_needs_you", "dx": -75, "dy": -120, "w": 150, "h": 150}}}
    s["figures"].update({"box": {"w": FW, "h": FH, "feet_dy": 104}, "hit": {"w": 66, "h": 80}, "hat": "mask_cap", "masks_over": True})
    s["sign"]["hut"] = {"y": 0, "pointer": True}
    s["style"] = {l: c["style"](l) for l in LIGHTS}
    s["texts"] = [dict(t, set=l) for l in LIGHTS for t in c["texts"](l)]
    s["signal"].update({"off": {"part": "lamp_off", "x": lx, "y": ly},
                        "on": {"masks": [{"part": "mask_lamp_glow", "x": lx - 55, "y": ly - 48, "tint": "state_needs_you"}, {"part": "mask_lamp_bulb", "x": lx, "y": ly, "tint": "state_needs_you"}],
                               "over": {"part": "lamp_on", "x": lx, "y": ly}}})
    s["meter"] = dict({"part": "meter", "sub_words": "5 h and week: not measured", "window": "last 5 min", "sub_short": "last 5 min", "none": "not measured"}, **c["meter"])
    s["nofar"].update(c["nofar"])
    s["legend"]["text"] = c["legend"]
    s["demo"] = demo_cast({"order": "as_listed", "meter": {"value": "EUR 8.21/h", "sub": "5h 49%, week 24%"}, "units": c["artboard"]})
    out = {"parts/%s/%s.svg" % (l, k): svg(box[k], draw[k](l)) for k in box for l in LIGHTS}
    out["stage.json"] = dumps(s) + "\n"
    out["scene.json"] = dumps(scene_json(c["name"], c["title"], c["blurb"], c["script"])) + "\n"
    out["preview.svg"] = preview(s, box, draw, c["preview_light"])
    return out


def preview(s, box, draw, l):
    """The artboard cast as one picture, with blank signs (a preview holds no words)."""
    put = lambda part, x, y: '<g transform="translate(%s %s)">%s</g>' % (n(x), n(y), draw[part](l))
    tint = lambda part, x, y, col: put(part, x, y).replace("#FFFFFF", col).replace(maskgrad("#FFFFFF"), maskgrad(col))
    cols = {"working": ST["working"], "needs_you": ST["needs"], "done": ST["done"], "idle": ST["idle"]}
    o, stand, live = [put("back", 0, 0)], [], []
    units = s["demo"]["artboard"]["units"]
    S = s["style"][l]
    for i, p in enumerate(s["units"]["plots"]):
        ag = {a["slot"]: a for a in units[i]["agents"]} if i < len(units) else {}
        for ob in p.get("objects", []):
            stand.append((ob["depth"], put(ob["part"] if ag or not ob.get("off") else ob["off"], ob["x"], ob["y"])))
        for k, sp in enumerate(p["spots"]):
            a = ag.get(k + 1)
            x, y = sp["x"] - FW / 2, sp["y"] - FH
            if not a:
                if s["units"]["free"]:
                    stand.append((sp["y"], put("fig_empty", x, y)))
                continue
            F = s["figures"]
            v = F["working"][a.get("variant", 0)] if a["state"] == "working" else F[a["state"]]
            col = cols[a["state"]]
            stand.append((sp["y"], put(v["frames"][0], x, y) + "".join(tint(m, x, y, col) for m in ["mask_cap"] + v.get("masks", []))))
            w, need, sy = min(118, len(a["text"]) * 7.3 + 20), a["state"] == "needs_you", sp["y"] - SIGN_DY + 2
            live.append('<rect x="%s" y="%s" width="%s" height="22" rx="10" fill="%s" stroke="%s" stroke-width="2"/><path d="M%s %sl5 6l5 -6z" fill="%s"/>' % (
                n(sp["x"] - w / 2), sy, n(w), col if need else S["sign"]["fill"], S["sign"]["line"], sp["x"] - 5, sy + 23, col if need else S["sign"]["fill"]))
        if i < len(units):
            w = 18 + len(units[i]["name"]) * S["label"]["per"]
            live.append('<rect x="%s" y="%s" width="%s" height="18" rx="6" fill="%s"/>' % (n(p["label"]["x"] - w / 2), p["label"]["y"], n(w), S["label"]["plate"]))
    o += [b for _, b in sorted(stand, key=lambda q: q[0])]
    G, M, N = s["signal"], s["meter"], s["nofar"]
    o += [tint(m["part"], m["x"], m["y"], ST["needs"]) for m in G["on"]["masks"]] + [put("lamp_on", G["off"]["x"], G["off"]["y"]), put("meter", M["x"], M["y"]), put("nofar_a", N["x0"] + N["step"], N["y"])]
    return svg((0, 0, 1360, 700), "".join(o + live))


def style(sign, label, chip, lamp_text, meter, say):
    """The paint block of one light. sign, label, chip and say are (fill, line or text, text) colours."""
    return {"sign": {"fill": sign[0], "line": sign[1], "text": sign[2], "line_w": 2, "radius": 10, "h": 22, "px": 12.5, "per": 7.3, "pad": 20, "min_w": 50, "upper": False, "hang": "one", "hang_col": sign[1]},
            "label": {"plate": label[0], "text": label[1], "px": 12, "radius": 6, "per": 8.4, "upper": False},
            "chip": {"plate": chip[0], "text": chip[1], "px": 12, "radius": 6},
            "lamp_text": dict({"w": 124, "h": 26, "px": 15, "plate": True, "upper": False, "radius": 10}, **lamp_text),
            "meter": meter,
            "nofar_say": {"dx": 146, "dy": 0, "w": 150, "h": 26, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": say[0], "line": say[1], "text": say[2], "upper": False}}


def board_meter(x, y, label, value, sub):
    """The three texts of a 144 by 104 meter board at x, y."""
    return {"x": x + 8, "w": 128, "board": {"x": x, "y": y, "w": 144, "h": 104}, "label_y": y + 16, "label_px": 12, "label_col": label, "value_y": y + 36, "value_px": 21, "value_col": value,
            "sub_y": y + 70, "sub_px": 11, "sub_col": sub}


def agents(*rows):
    """The artboard: (unit, [(slot, state, text, variant)])."""
    return [{"name": u, "agents": [dict({"slot": a[0], "state": a[1], "text": a[2]}, **({"variant": a[3] if len(a) > 3 else 0} if a[1] == "working" else {})) for a in ags]} for u, ags in rows]


def artboard():
    """The cast of the preview: working, waiting, done and idle, and one unit with nobody in it."""
    return agents(("GROUNDWORK", [(1, "working", "npm run verify"), (2, "idle", "idle, tea"), (3, "working", "builds the exe", 1)]), ("BURNMON", [(1, "needs_you", "merge or not?"), (3, "done", "report ready")]),
                  ("WEBSITE", [(2, "working", "cloud pull"), (3, "idle", "idle 1 h")]), ("SITEOFFICE", []), ("HOLDING", [(1, "working", "hub pass")]))

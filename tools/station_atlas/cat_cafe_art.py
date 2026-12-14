#!/usr/bin/env python3
"""cat_cafe_art.py: the parts of the scene cat-cafe, drawn by script (one look, a doll house cafe).

A port of the shapes of the design drawing CatCafe.svg (hub design source, our own drawing, run WA), brought to
the stage engine as the plan C:\\ZND\\10_holding\\04_assets\\2026-12-14_world-views-1_plan.md says: a storey per
unit, a cat per agent (the cap is the state colour, a mask), the cafe lamp as the needs-you lamp, a striped
cake kiosk for Holding, a chalkboard for the meter. Two sets: parts/day and parts/night, same names, same
boxes, only the paint changes. No part holds a text element: every word is live text of the engine. Mask
parts draw white only, the engine tints them with a state token. Standard library only.

  python -B cat_cafe_art.py            write every file (parts, stage.json, scene.json, preview.svg)
  python -B cat_cafe_art.py --check    exit 1 when a file on disk differs from the script
  python -B cat_cafe_art.py --png      also draw preview.png (1280 by 720) with PyMuPDF, when it is installed

This file also holds the helpers that comic_book_art.py imports (svg, gradients, the shared stage frame,
the writer and the checker), so a second scene does not copy them.
"""
import argparse
import copy
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
SCENES = os.path.join(REPO, "herdr-app", "scenes")
W = "#FFFFFF"
ST = {"working": "#ffb020", "needs": "#ff5a4d", "done": "#4da3ff", "idle": "#aab4c8"}

# ---------------------------------------------------------------- gradients, by id
REG = {}


def stops(st):
    return "".join('<stop offset="%s" stop-color="%s"%s/>' % (o, c, (' stop-opacity="%s"' % a) if a is not None else "") for o, c, a in st)


def lin(i, st, x2=0, y2=1):
    REG[i] = '<linearGradient id="%s" x1="0" y1="0" x2="%s" y2="%s">%s</linearGradient>' % (i, x2, y2, stops(st))


def rad(i, st, extra=""):
    REG[i] = '<radialGradient id="%s"%s>%s</radialGradient>' % (i, extra, stops(st))


def maskgrad(col):
    """The white glow of a mask, or the same glow in another colour for the preview picture."""
    i = "m-glow-" + col.lstrip("#").lower()
    rad(i, [(0, col, ".9"), (1, col, 0)])
    return i


def defs_for(body):
    out, pos, seen = [], 0, set()
    while True:
        at_ = body.find("url(#", pos)
        if at_ < 0:
            break
        end = body.find(")", at_)
        i = body[at_ + 5:end]
        pos = end
        if i in seen:
            continue
        seen.add(i)
        if i not in REG:
            raise SystemExit("no gradient named %s" % i)
        out.append(REG[i])
    return "<defs>" + "".join(out) + "</defs>" if out else ""


def svg(box, body):
    x, y, w, h = box
    return '<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s %s %s %s" width="%s" height="%s">%s%s</svg>\n' % (x, y, w, h, w, h, defs_for(body), body)


def at(dx, dy, body):
    return '<g transform="translate(%s %s)">%s</g>' % (dx, dy, body)


def dim(c, f):
    h = c.lstrip("#")
    r, g, b = [int(h[i:i + 2], 16) for i in (0, 2, 4)]
    return "#%02x%02x%02x" % (int(r * f), int(g * f), int(b * f))


def checker(x, y, w, h, s, c1, c2):
    """A checker strip as plain rectangles (no pattern element): c1 ground, c2 every other square."""
    d = ""
    for r in range(int(h // s)):
        for k in range(int(w // s)):
            if (r + k) % 2 == 0:
                d += "M%s %sh%sv%sh-%sz" % (x + k * s, y + r * s, s, s, s)
    return '<rect x="%s" y="%s" width="%s" height="%s" fill="%s"/><path d="%s" fill="%s"/>' % (x, y, w, h, c1, d, c2)


# ---------------------------------------------------------------- boxes shared by every stage scene
FIGB = (-66, -84, 132, 86)  # a figure part: feet at (0, 0), centre x 0
FLOORB = (498, 474, 584, 128)
FRAMEB = (518, 476, 524, 110)
HUTB = (297, 494, 141, 124)
NOFARB = (-22, -8, 252, 84)
GLOWB = (-70, -116, 140, 140)
GLOWNB = (-23, -116, 124, 124)
LAMPB = (1092, 104, 56, 62)


def dumps(v, ind=0):
    """JSON with ASCII only; a short list or object stays on one line."""
    flat = json.dumps(v, ensure_ascii=True)
    if len(flat) <= 96 or not isinstance(v, (dict, list)):
        return flat
    pad = " " * (ind + 1)
    if isinstance(v, dict):
        rows = ["%s%s: %s" % (pad, json.dumps(k), dumps(x, ind + 1)) for k, x in v.items()]
        return "{\n" + ",\n".join(rows) + "\n" + " " * ind + "}"
    rows = [pad + dumps(x, ind + 1) for x in v]
    return "[\n" + ",\n".join(rows) + "\n" + " " * ind + "]"


def parts_rows(box, masks, extra=None):
    rows = {}
    for n, b in box.items():
        r = {"file": n + ".svg", "w": b[2], "h": b[3]}
        if n in masks:
            r["mask"] = True
        rows[n] = r
    return rows


def base_stage(name, title, parts):
    """The frame every new stage scene copies from building-site-v2; a scene changes its own keys."""
    return {
        "schema": 0, "kind": "stage", "name": name, "title": title,
        "design": {"w": 1360, "h": 700},
        "sets": {"day": "parts/day", "night": "parts/night"},
        "light": {"by": "night"},
        "fit": {"mode": "height", "wing": [{"part": "wing", "x": 0, "y": 0, "w": 320, "h": 700}]},
        "tints": [
            {"part": "mask_hat", "tint": "state_working"}, {"part": "mask_flag", "tint": "state_needs_you"},
            {"part": "mask_tick", "tint": "state_done"}, {"part": "mask_glow_needs", "tint": "state_needs_you"},
            {"part": "mask_lamp_glow", "tint": "state_needs_you"}, {"part": "mask_lamp_bulb", "tint": "state_needs_you"}],
        "parts": parts,
        "layers": [{"part": "back", "x": 0, "y": 0, "w": 1360, "h": 700}],
        "units": {
            "mode": "stack", "order": "agents_first", "origin": {"x": 498, "y": 600}, "step": 124, "max": 4,
            "module": {"part": "floor", "dx": 0, "dy": -126, "w": 584, "h": 128},
            "module_by_index": {"0": {"part": "floor_ground", "dx": 0, "dy": -126, "w": 584, "h": 128}},
            "roof": {"part": "roof", "dx": 6, "dy": -144, "w": 578, "h": 22},
            "module_empty": {"part": "frame", "dx": 20, "dy": -124, "w": 524, "h": 110},
            "label": {"on": "beam", "x": 530, "dy": -18, "h": 18, "pad": 9},
            "label_empty": {"cx": 780, "dy": -84, "h": 30, "words": "{name}, not built"},
            "chip": {"x": 1000, "dy": -62, "w": 34, "h": 24, "words": "+{n}"},
            "extras": [],
            "more": {
                "mode": "spots", "part": "hut", "max": 3,
                "label": {"on": "roof", "cx": 81, "h": 18}, "words_free": "", "words_more": "+{n} more units",
                "spots": [{"x": 297, "y": 494, "w": 141, "h": 124}, {"x": 137, "y": 494, "w": 141, "h": 124}, {"x": -23, "y": 494, "w": 141, "h": 124}],
                "slot": {"dx": 161, "foot_y": 598}}},
        "slots": {
            "count": 4, "w": 120, "foot_dy": 16, "more_words": "+{n}",
            "list": [{"dx": 32}, {"dx": 152}, {"dx": 272}, {"dx": 392}],
            "glow": {"all": {"part": "glow_pool", "set": "night", "dx": -70, "dy": -116, "w": 140, "h": 140},
                     "needs_you": {"part": "mask_glow_needs", "tint": "state_needs_you", "dx": -23, "dy": -116, "w": 124, "h": 124}}},
        "figures": {
            "box": {"w": 132, "h": 86, "feet_dy": 84}, "hit": {"w": 48, "h": 80}, "hat": "mask_hat", "masks_under": True,
            "tint": {"working": "state_working", "needs_you": "state_needs_you", "done": "state_done", "idle": "state_idle"},
            "working": [{"frames": ["fig_work"]}, {"frames": ["fig_work_a", "fig_work_b"]}],
            "needs_you": {"frames": ["fig_needs"], "masks": ["mask_flag"]},
            "done": {"frames": ["fig_done"], "masks": ["mask_tick"]},
            "idle": {"frames": ["fig_idle"]}, "empty": {"frames": ["fig_empty"]}},
        "sign": {"mode": "hang", "dy": 2, "h": 22, "max_w": 118, "cut": 14, "mark": "\u2026",
                 "generic": ["claude code", "claude", "codex", "copilot", "hermes"],
                 "fill_needs_you": "state_needs_you", "text_needs_you": "surface", "text_needs_col": "#ffffff",
                 "hut": {"y": 480, "pointer": True}},
        "style": {}, "texts": [],
        "signal": {"text": {"words": "{n} needs you", "tok": "state_needs_you", "plate_tok": "state_needs_you",
                            "plate_text": "surface", "plate_text_col": "#ffffff"}},
        "meter": {}, "nofar": {"frames": ["nofar_a", "nofar_b"], "y": 598, "x0": 8, "x1": 1128, "step": 40, "w": 252, "h": 84,
                               "say": {"dy": 24, "w": 150, "h": 28}, "lines": []},
        "topbar": {"h": 44, "title": "WORLD VIEW, SCENE: {title}", "counts": "{working} working, {needs} needs you, {idle} idle",
                   "counts_words": ["{working} working", "{needs} needs you", "{done} done", "{idle} idle"], "join": ", ",
                   "needs_tok": "state_needs_you", "back": "Back", "demo_title": ", DEMO", "demo_counts": ", demo"},
        "legend": {"x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "text": ""},
        "demo": {}}


def demo_cast(artboard, meter=True):
    """The casts one and seven are the ones of building-site-v2; the artboard is the scene's own."""
    mt = {"value": "EUR 8.21/h", "sub": "5h 49%, week 24%"}
    a = lambda slot, state, text, variant=0: {"slot": slot, "state": state, "text": text, **({"variant": variant} if state == "working" else {})}
    seven = {"order": "agents_first", "meter": mt, "units": [
        {"name": "GROUNDWORK", "agents": [a(1, "working", "npm run verify"), a(2, "needs_you", "merge or not?"), a(3, "working", "builds the exe", 1),
                                          a(4, "idle", "idle 12 min"), a(5, "working", "go vet"), a(6, "idle", "idle 2 h")]},
        {"name": "BURNMON", "agents": [a(1, "needs_you", "needs your OK"), a(2, "working", "edits main.js"), a(3, "done", "report ready")]},
        {"name": "WEBSITE", "agents": [a(2, "working", "cloud pull", 1), a(3, "needs_you", "pick A or B")]},
        {"name": "SITEOFFICE", "agents": [a(2, "working", "reads the long spec file")]},
        {"name": "HOLDING", "agents": [a(1, "working", "hub pass")]},
        {"name": "SKILLS", "agents": [a(1, "idle", "idle 1 h")]},
        {"name": "MARKETING", "agents": [{"slot": 1, "state": "empty", "text": ""}]}]}
    one = {"order": "agents_first", "units": [{"name": "GROUNDWORK", "agents": [a(1, "working", "go test ./...")]}]}
    return {"artboard": artboard, "one": one, "seven": seven}


def scene_json(name, title, blurb, script):
    return {"schema": 0, "name": name, "kind": "stage", "title": title, "blurb": blurb, "preview": "preview.svg", "stage": "stage.json",
            "credits": [{"source": "drawn for ZND by tools/station_atlas/%s" % script, "licence": "CC0"}]}


# ---------------------------------------------------------------- the writer and the checker
def flatten(text):
    """PyMuPDF draws no gradient, so for the preview picture each gradient becomes its middle colour (a
    radial glow keeps its centre colour at half strength). The scene files keep the real gradients."""
    import re
    flat = {}
    for m in re.finditer(r'<(linear|radial)Gradient id="([^"]+)"[^>]*>(.*?)</(?:linear|radial)Gradient>', text):
        st = re.findall(r'<stop offset="([^"]+)" stop-color="(#[0-9a-fA-F]{6})"(?: stop-opacity="([^"]+)")?', m.group(3))
        if m.group(1) == "linear":
            k = min(st, key=lambda e: abs(float(e[0]) - 0.5))
            flat[m.group(2)] = 'fill="%s"' % k[1]
        else:
            flat[m.group(2)] = 'fill="%s" fill-opacity="%.2f"' % (st[0][1], float(st[0][2] or 1) * 0.5)
    for i, f in flat.items():
        text = text.replace('fill="url(#%s)"' % i, f)
    return text


def png_write(src, dst, x0):
    """preview.png, 1280 by 720: the 1360 by 700 picture cut to 16:9 from x0 (None: the whole picture on bars), gradients flattened."""
    try:
        import fitz
    except ImportError:
        return "PyMuPDF is not installed: preview.png not drawn"
    text = flatten(open(src, encoding="ascii").read())
    if x0 is None:
        # the whole page, on bars of the page colour above and below (a page is not cut)
        import re
        bg = re.search(r'<rect width="1360" height="700" fill="(#[0-9a-fA-F]{6})"/>', text).group(1)
        inner = text[text.index(">") + 1:text.rindex("</svg>")]
        text = ('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 -32.5 1360 765" width="1360" height="765"><rect x="0" y="-32.5" width="1360" height="765" fill="%s"/>%s</svg>' % (bg, inner))
        k = 1280 / 1360
        pix = fitz.open(stream=text.encode("ascii"), filetype="svg").load_page(0).get_pixmap(matrix=fitz.Matrix(k, k))
    else:
        k = 1280 / 1244
        pix = fitz.open(stream=text.encode("ascii"), filetype="svg").load_page(0).get_pixmap(matrix=fitz.Matrix(k, k), clip=fitz.Rect(x0, 0, x0 + 1244, 699.75))
    if (pix.width, pix.height) != (1280, 720):
        pix = fitz.Pixmap(pix, 1280, 720, None)
    pix.save(dst)
    return "wrote preview.png %dx%d" % (pix.width, pix.height)

def run(out, files, argv=None, png_x0=100):
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", action="store_true")
    ap.add_argument("--png", action="store_true")
    a = ap.parse_args(argv)
    bad = []
    for rel, text in sorted(files.items()):
        path = os.path.join(out, rel.replace("/", os.sep))
        data = text.encode("ascii")
        if a.check:
            if not os.path.exists(path) or open(path, "rb").read() != data:
                bad.append(rel)
            continue
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "wb") as f:
            f.write(data)
    if a.check:
        for rel in bad:
            print("differs: " + rel)
        print("%d files checked, %d differ" % (len(files), len(bad)))
        return 1 if bad else 0
    if a.png:
        print(png_write(os.path.join(out, "preview.svg"), os.path.join(out, "preview.png"), png_x0))
    print("wrote %d files under %s" % (len(files), out))
    return 0


# ================================================================ cat-cafe
NAME = "cat-cafe"
OUT = os.path.join(SCENES, NAME)
PAL = {
    "day": dict(sky=[(0, "#bfe3f2", None), (".6", "#fff0d6", None), (1, "#ffd9a8", None)], cloud="#ffffff", house="#e8b4a0", win="#fff8e6",
                pave="#c9a27a", pline="#a8825c", ink="#3b2f2a", room=[(0, "#fff2cc", None), (".6", "#fbe2b0", None), (1, "#f2c98f", None)],
                roof="#c9604a", beam="#a0683a", gbeam="#7a4a2a", ck1="#f7e6c4", ck2="#e0b98a", shut="#c98a5a", attic="#8a6a54",
                post="#a0683a", board="#fff8e6", awn1="#ff8a8a", awn2="#fff8e6", kiosk="#fff2cc", icing="#ff9ab0", counter="#c98a5a",
                glass="#8fd8f0", pebble="#b08060", chalk="#2f3a34", fur=1.0, sill="#a0683a"),
    "night": dict(sky=[(0, "#0b1230", None), (".6", "#1c2748", None), (1, "#4a3558", None)], cloud="#6a7aa8", house="#5a4058", win="#ffd27a",
                  pave="#4a3a44", pline="#33262e", ink="#1a1220", room=[(0, "#b8804a", None), (".6", "#9a6a3e", None), (1, "#7a5230", None)],
                  roof="#8a3a40", beam="#5a3a24", gbeam="#3f2616", ck1="#7a6048", ck2="#54402e", shut="#7a5a3a", attic="#3a2c28",
                  post="#5a3a24", board="#e8d8b0", awn1="#c85a66", awn2="#e8d8b0", kiosk="#e8cf94", icing="#d08098", counter="#8a5e3a",
                  glass="#3a6a88", pebble="#6a5058", chalk="#2f3a34", fur=0.72, sill="#5a3a24"),
}
BOX = {
    "back": (0, 0, 1360, 700), "wing": (0, 0, 320, 700), "floor": FLOORB, "floor_ground": FLOORB, "frame": FRAMEB,
    "roof": (504, 414, 578, 64), "hut": HUTB, "cake_counter": (556, 518, 74, 64), "fish_tank": (906, 514, 92, 58),
    "fig_work": FIGB, "fig_work_a": FIGB, "fig_work_b": FIGB, "fig_needs": FIGB, "fig_done": FIGB, "fig_idle": FIGB, "fig_empty": FIGB,
    "mask_hat": FIGB, "mask_flag": FIGB, "mask_tick": FIGB, "glow_pool": GLOWB, "mask_glow_needs": GLOWNB,
    "lamp_off": LAMPB, "lamp_on": LAMPB, "mask_lamp_glow": (1036, 66, 168, 168), "mask_lamp_bulb": LAMPB,
    "meter": (1080, 420, 140, 182), "nofar_a": NOFARB, "nofar_b": NOFARB,
}
MASKS = ["mask_hat", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"]
FUR = {"orange": "#e88a3a", "grey": "#9aa0a8", "char": "#4a4a56", "cream": "#f0d8b0"}


def gid(name, l):
    return "c-%s-%s" % (name, l[0])


for _l in ("day", "night"):
    lin(gid("sky", _l), PAL[_l]["sky"])
    lin(gid("room", _l), PAL[_l]["room"], 1, 0)
rad("c-pool", [(0, "#ffd9a0", ".42"), (1, "#ffd9a0", 0)])
rad("c-lamp", [(0, W, ".9"), (1, W, 0)])


def sw(c, w=3):
    return ' stroke="%s" stroke-width="%s"' % (c, w)


def p_back(l):
    c = PAL[l]
    i = c["ink"]
    o = ['<rect width="1360" height="700" fill="url(#%s)"/>' % gid("sky", l)]
    if l == "day":
        o.append('<g fill="%s" opacity=".9"><ellipse cx="200" cy="90" rx="80" ry="18"/><ellipse cx="250" cy="76" rx="50" ry="18"/><ellipse cx="1080" cy="60" rx="90" ry="16"/></g>' % c["cloud"])
    else:
        o.append('<g fill="#fff8e6"><circle cx="90" cy="40" r="2"/><circle cx="210" cy="90" r="2.4"/><circle cx="330" cy="30" r="1.8"/><circle cx="440" cy="120" r="2"/>'
                 '<circle cx="1010" cy="40" r="2"/><circle cx="1180" cy="120" r="2.4"/><circle cx="1290" cy="60" r="1.8"/><circle cx="1120" cy="30" r="2"/><circle cx="640" cy="24" r="2"/></g>'
                 '<circle cx="1000" cy="84" r="30" fill="#fff0c4"/>')
    o.append('<path d="M0 600 V470 h90 v-40 h70 v40 h60 v-70 h80 v110 h40 V600 z" fill="%s"/>' % c["house"])
    o.append('<path d="M1300 600 V440 h60 V600 z M1090 600 V500 h50 V600 z" fill="%s"/>' % c["house"])
    o.append('<g fill="%s" shape-rendering="crispEdges"><rect x="20" y="490" width="20" height="24"/><rect x="110" y="450" width="20" height="24"/><rect x="250" y="430" width="20" height="24"/>'
             '<rect x="250" y="480" width="20" height="24"/><rect x="1316" y="470" width="20" height="24"/></g>' % c["win"])
    o.append('<rect y="600" width="1360" height="100" fill="%s"/>' % c["pave"])
    o.append('<g stroke="%s" stroke-width="2"><path d="M0 630 H1360 M0 662 H1360 M80 600 v30 M240 600 v30 M400 600 v30 M160 630 v32 M320 630 v32 M1120 600 v30 M1280 600 v30 M1200 630 v32"/></g>' % c["pline"])
    # the sign post with its arm and the board: a cat head and a cup as shapes
    o.append('<g stroke="%s" stroke-width="4" stroke-linejoin="round" stroke-linecap="round"><rect x="1236" y="70" width="32" height="530" fill="%s"/>'
             '<rect x="1100" y="96" width="168" height="12" rx="3" fill="%s"/><rect x="1244" y="140" width="64" height="210" rx="6" fill="%s"/></g>' % (i, c["post"], c["post"], c["board"]))
    fur = PAL[l]["fur"]
    o.append('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"><path d="M1260 178 L1263 160 L1272 170 z M1292 178 L1289 160 L1280 170 z" fill="%s"/>'
             '<rect x="1259" y="168" width="34" height="30" rx="11" fill="%s"/><circle cx="1269" cy="182" r="2.4" fill="%s" stroke="none"/><circle cx="1283" cy="182" r="2.4" fill="%s" stroke="none"/>'
             '<path d="M1273 190 q3 3 6 0" fill="none"/><path d="M1260 276 h32 v12 a16 16 0 0 1 -32 0 z" fill="#ffffff"/><path d="M1292 278 h5 a6 6 0 0 1 0 12 h-5" fill="none"/>'
             '<path d="M1268 266 q4 -6 0 -12 M1278 266 q4 -6 0 -12 M1288 266 q4 -6 0 -12" fill="none" stroke-width="2.5"/><rect x="1254" y="302" width="44" height="6" rx="3" fill="%s"/></g>'
             % (i, dim(FUR["orange"], fur), dim(FUR["orange"], fur), i, i, c["counter"]))
    o.append('<path d="M1120 108 V124" stroke="%s" stroke-width="3"/>' % i)
    o.append('<g fill="%s" opacity=".6"><circle cx="250" cy="616" r="3"/><circle cx="262" cy="612" r="3"/><circle cx="290" cy="626" r="3"/><circle cx="302" cy="622" r="3"/></g>' % c["pebble"])
    return "".join(o)


def p_wing(l):
    c = PAL[l]
    return ('<rect width="320" height="700" fill="url(#%s)"/><rect y="600" width="320" height="100" fill="%s"/>'
            '<g stroke="%s" stroke-width="2"><path d="M0 630 H320 M0 662 H320 M80 600 v30 M240 600 v30 M160 630 v32"/></g>' % (gid("sky", l), c["pave"], c["pline"]))


def room(l, ground):
    c = PAL[l]
    i = c["ink"]
    o = ['<g stroke="%s" stroke-width="4" stroke-linejoin="round" stroke-linecap="round">' % i,
         '<rect x="520" y="476" width="520" height="106" fill="url(#%s)"/>' % gid("room", l),
         '<path d="M693 476 V582 M866 476 V582" stroke-width="3" opacity=".25" fill="none"/>']
    if ground:
        o.append('<rect x="500" y="582" width="560" height="18" rx="3" fill="%s"/>' % c["gbeam"])
    else:
        o.append('<rect x="506" y="582" width="548" height="18" rx="3" fill="%s"/>' % c["beam"])
    o.append('<path d="M1074 476 V600 M1040 590 h34" fill="none"/></g>')
    o.append('<g shape-rendering="crispEdges">%s</g>' % checker(520, 570, 520, 12, 8, c["ck1"], c["ck2"]))
    return "".join(o)


def p_floor(l):
    return room(l, False)


def p_floor_ground(l):
    return room(l, True)


def p_frame(l):
    c = PAL[l]
    i = c["ink"]
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round" stroke-linecap="round"><rect x="520" y="476" width="520" height="106" fill="%s"/></g>'
            '<g stroke="%s" stroke-width="3" stroke-linejoin="round"><rect x="548" y="484" width="120" height="54" fill="%s"/><path d="M548 496 h120 M548 508 h120 M548 520 h120" fill="none"/>'
            '<rect x="892" y="484" width="120" height="54" fill="%s"/><path d="M892 496 h120 M892 508 h120 M892 520 h120" fill="none"/></g>'
            % (i, c["attic"], i, c["shut"], c["shut"]))


def p_roof(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round" stroke-linecap="round"><path d="M508 478 L784 418 L1060 478 z" fill="%s"/>'
            '<path d="M560 468 L784 428 L1008 468" fill="none" stroke-width="2.5" opacity=".45"/></g>' % (c["ink"], c["roof"]))


def p_hut(l):
    c = PAL[l]
    i = c["ink"]
    stripes = "".join('<rect x="%d" y="520" width="12" height="20" fill="%s"/>' % (322 + 24 * k, c["awn1"]) for k in range(5))
    stripes += "".join('<rect x="%d" y="520" width="12" height="20" fill="%s"/>' % (334 + 24 * k, c["awn2"]) for k in range(4))
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><rect x="334" y="540" width="88" height="58" fill="%s"/>%s<rect x="322" y="520" width="112" height="20" fill="none"/>'
            '<rect x="344" y="552" width="68" height="20" rx="3" fill="#ffffff"/><rect x="344" y="552" width="68" height="6" fill="%s"/></g>' % (i, c["kiosk"], stripes, c["icing"]))


def p_cake_counter(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><rect x="558" y="544" width="70" height="38" rx="3" fill="%s"/><rect x="570" y="526" width="44" height="18" rx="4" fill="#ffffff"/>'
            '<rect x="570" y="526" width="44" height="7" fill="%s"/><circle cx="592" cy="522" r="4" fill="#ff5a4d"/></g>' % (c["ink"], c["counter"], c["icing"]))


def p_fish_tank(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><rect x="912" y="516" width="80" height="44" rx="3" fill="%s"/><rect x="908" y="560" width="88" height="10" rx="2" fill="%s"/>'
            '<path d="M936 534 l10 -5 v10 z" fill="#ff9a3d"/><path d="M966 546 l8 -4 v8 z" fill="#ff7a3d"/></g>' % (c["ink"], c["glass"], c["sill"]))


# ---------------------------------------------------------------- the cat: one figure part per pose
def cat(l, fur, eyes="dots", mouth="flat", extra=""):
    c = PAL[l]
    i = c["ink"]
    f = dim(fur, c["fur"])
    e = {"dots": '<circle cx="-6" cy="-47" r="2" fill="%s" stroke="none"/><circle cx="6" cy="-47" r="2" fill="%s" stroke="none"/>' % (i, i),
         "shut": '<path d="M-9 -47 h5 M4 -47 h5" fill="none"/>'}[eyes]
    if l == "night" and eyes == "dots":
        e = '<circle cx="-6" cy="-47" r="2.4" fill="#ffe27a" stroke="none"/><circle cx="6" cy="-47" r="2.4" fill="#ffe27a" stroke="none"/>'
    m = {"flat": '<path d="M-2 -41 h4" fill="none"/>', "smile": '<path d="M-3 -40 q3 3 6 0" fill="none"/>', "none": ""}[mouth]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round">'
            '<path d="M-14 -10 q-22 -2 -18 -26" fill="none" stroke="%s" stroke-width="6"/>'
            '<rect x="-16" y="-34" width="32" height="30" rx="10" fill="%s"/><rect x="-12" y="-7" width="8" height="7" rx="2" fill="%s"/><rect x="4" y="-7" width="8" height="7" rx="2" fill="%s"/>'
            '<path d="M-15 -50 L-12 -68 L-3 -58 z M15 -50 L12 -68 L3 -58 z" fill="%s"/><rect x="-15" y="-60" width="30" height="27" rx="9" fill="%s"/>'
            '<path d="M-9 -60 a9 9 0 0 1 18 0 z" fill="none"/><rect x="-12" y="-62" width="24" height="4" rx="2" fill="none"/>%s%s%s</g>' % (i, f, f, f, f, f, f, e, m, extra))


def arm(x1, y1, x2, y2, fur, l):
    f = dim(fur, PAL[l]["fur"])
    return '<path d="M%s %s L%s %s" stroke="%s" stroke-width="9" fill="none"/><path d="M%s %s L%s %s" stroke="%s" stroke-width="5" fill="none"/>' % (x1, y1, x2, y2, PAL[l]["ink"], x1, y1, x2, y2, f)


def laptop(l):
    return '<rect x="6" y="-30" width="26" height="16" rx="2" fill="%s"/><rect x="9" y="-27" width="20" height="10" fill="#5ef0cf" stroke="none"/>' % PAL[l]["ink"]


def yarn(l, fr):
    x, y = (26, -16) if fr == 0 else (31, -12)
    cur = "M%d %d q6 4 12 0 M%d %d q6 -4 12 0" % (x - 6, y - 4, x - 6, y + 4)
    thread = "M%d %d q-10 8 -4 16" % (x - 9, y + 2) if fr == 0 else "M%d %d q-14 2 -10 14" % (x - 9, y + 3)
    return ('<circle cx="%d" cy="%d" r="9" fill="#ff5a4d"/><path d="%s" fill="none" stroke-width="2"/><path d="%s" fill="none" stroke="#ff5a4d" stroke-width="2"/>' % (x, y, cur, thread))


def p_fig_work(l):
    return cat(l, FUR["orange"], extra=laptop(l))


def p_fig_work_a(l):
    return cat(l, FUR["char"], extra=yarn(l, 0))


def p_fig_work_b(l):
    return cat(l, FUR["char"], extra=yarn(l, 1))


def p_fig_needs(l):
    return cat(l, FUR["orange"], mouth="smile", extra=arm(14, -24, 28, -32, FUR["orange"], l) + '<path d="M30 -14 V-64" fill="none"/><path d="M30 -64 h24 l-7 9 l7 9 h-24 z" fill="none"/>')


def p_fig_done(l):
    return cat(l, FUR["cream"], mouth="smile", extra='<circle cx="30" cy="-40" r="10" fill="none"/><path d="M25 -40 l4 4 l7 -8" fill="none" stroke="#ffffff"/>')


def p_fig_idle(l):
    z = '<path d="M22 -60 h6 l-6 7 h6 M31 -68 h4 l-4 5 h4" fill="none" stroke-width="2"/>'
    return cat(l, FUR["grey"], eyes="shut", mouth="none", extra=z)


def p_fig_empty(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"><rect x="-26" y="-18" width="52" height="18" rx="7" fill="%s"/>'
            '<ellipse cx="0" cy="-18" rx="21" ry="6" fill="%s"/><path d="M-18 -9 h36 M-12 -4 h24" fill="none" stroke-width="2"/></g>' % (c["ink"], c["counter"], c["icing"]))


def p_mask_hat(l):
    return '<path d="M-9 -60 a9 9 0 0 1 18 0 z" fill="%s"/><rect x="-12" y="-62" width="24" height="4" rx="2" fill="%s"/>' % (W, W)


def p_mask_flag(l):
    return '<path d="M30 -64 h24 l-7 9 l7 9 h-24 z" fill="%s"/>' % W


def p_mask_tick(l):
    return ('<path fill-rule="evenodd" d="M20 -40 a10 10 0 1 0 20 0 a10 10 0 1 0 -20 0 Z M24.5 -39.5 L26.25 -41.25 L28.75 -38.75 L33.75 -44 L35.5 -42.25 L28.75 -35.25 Z" fill="%s"/>' % W)


def p_glow_pool(l):
    return '<circle cx="0" cy="-46" r="68" fill="url(#c-pool)"/>' if l == "night" else ""


def p_mask_glow_needs(l):
    return '<circle cx="38" cy="-54" r="40" fill="url(#%s)"/>' % maskgrad(W)


def p_lamp_off(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><path d="M1120 104 V124" fill="none"/><path d="M1098 146 L1106 124 H1134 L1142 146 z" fill="#8a8f98" stroke-width="4"/>'
            '<circle cx="1120" cy="152" r="9" fill="#cfd2d8"/></g>' % c["ink"])


def p_lamp_on(l):
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><path d="M1120 104 V124" fill="none"/><path d="M1098 146 L1106 124 H1134 L1142 146 z" fill="none" stroke-width="4"/>'
            '<circle cx="1120" cy="152" r="9" fill="#fff2b0"/></g>' % PAL[l]["ink"])


def p_mask_lamp_glow(l):
    return '<circle cx="1120" cy="150" r="84" fill="url(#%s)"/>' % maskgrad(W)


def p_mask_lamp_bulb(l):
    return '<path d="M1098 146 L1106 124 H1134 L1142 146 z" fill="%s"/>' % W


def p_meter(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="4" stroke-linejoin="round"><path d="M1104 524 L1094 600 M1196 524 L1206 600" fill="none"/><rect x="1086" y="424" width="128" height="100" rx="4" fill="%s"/>'
            '<rect x="1094" y="432" width="112" height="84" rx="2" fill="%s"/></g>' % (c["ink"], c["post"], c["chalk"]))


def nofar(l, fr, body="#5ef0cf", extra_ink=None):
    i = PAL[l]["ink"] if extra_ink is None else extra_ink
    eye = "#ffe27a" if l == "night" else i
    brush = "M32 52 L50 70 M38 48 L56 66 M44 46 L62 64" if fr == 0 else "M32 52 L44 74 M38 48 L50 70 M44 46 L56 66"
    dust = ('<circle cx="72" cy="66" r="4" fill="%s" opacity=".5"/><circle cx="86" cy="62" r="3" fill="%s" opacity=".4"/>' % (PAL[l]["pave"], PAL[l]["pave"])) if fr == 0 else \
           ('<circle cx="70" cy="70" r="3" fill="%s" opacity=".5"/><circle cx="90" cy="68" r="4" fill="%s" opacity=".4"/>' % (PAL[l]["pave"], PAL[l]["pave"]))
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"><path d="M0 12 v-10" fill="none"/><circle cx="0" cy="0" r="4" fill="#ffc934"/>'
            '<rect x="-20" y="12" width="40" height="28" rx="8" fill="%s"/><rect x="-16" y="42" width="32" height="24" rx="6" fill="#e8eefc"/><rect x="-14" y="66" width="10" height="8" rx="2" fill="%s"/>'
            '<rect x="4" y="66" width="10" height="8" rx="2" fill="%s"/><circle cx="-8" cy="25" r="3" fill="%s"/><circle cx="8" cy="25" r="3" fill="%s"/>'
            '<path d="M20 44 l12 8" fill="none"/><path d="%s" fill="none" stroke="#e0b060" stroke-width="3"/></g>%s' % (i, body, i, i, eye, eye, brush, dust))


def p_nofar_a(l):
    return nofar(l, 0)


def p_nofar_b(l):
    return nofar(l, 1)


def table():
    t = {n[2:]: f for n, f in globals().items() if n.startswith("p_") and n[2:] in BOX}
    if set(t) != set(BOX):
        raise SystemExit("the part table and the box table differ: %s" % sorted(set(t) ^ set(BOX)))
    return t


# ---------------------------------------------------------------- preview: the cast artboard, no text
# the artboard cast: (unit, slot, state, figure part)
CAST = [(0, 2, "done", "fig_done"), (0, 3, "working", "fig_work"), (0, 4, "idle", "fig_idle"), (1, 2, "needs", "fig_needs"),
        (1, 4, "working", "fig_work_a"), (2, 1, "idle", "fig_idle"), (2, 3, "working", "fig_work")]


def preview(l="day"):
    T = table()

    def part(n):
        return T[n](l)

    def fig(cx, feet, state, name):
        col = ST[state]
        b = ""
        if state == "needs":
            b += part("mask_glow_needs").replace("m-glow-ffffff", maskgrad(col)).replace(W, col)
        b += part("mask_hat").replace(W, col)
        if state == "needs":
            b += part("mask_flag").replace(W, col)
        if state == "done":
            b += part("mask_tick").replace(W, col)
        return at(cx, feet, b + part(name))

    o = [part("back"), part("hut")]
    for i in range(4):
        o.append(at(0, -124 * i, part("frame" if i == 3 else ("floor_ground" if i == 0 else "floor"))))
    # the roof sits on the highest floor with an agent (unit 2 of the artboard); the parts of a floor are
    # drawn for unit 0, so unit i moves up by 124 times i
    o.append(at(0, -2 * 124, part("roof")))
    o.append(part("cake_counter"))
    o.append(at(0, -2 * 124, part("fish_tank")))
    feet = lambda i: 600 - 124 * i - 16
    cx = lambda slot: 498 + [32, 152, 272, 392][slot - 1] + 60
    for unit, slot, state, name in CAST:
        o.append(fig(cx(slot), feet(unit), state, name))
    o.append(fig(458, 598, "working", "fig_work"))
    o.append(part("mask_lamp_glow").replace("m-glow-ffffff", maskgrad(ST["needs"])).replace(W, ST["needs"]))
    o.append(part("mask_lamp_bulb").replace(W, ST["needs"]))
    o.append(part("lamp_on"))
    o.append(part("meter"))
    o.append(at(12, 598 - 8, part("nofar_a")))
    return svg((0, 0, 1360, 700), "".join(x for x in o if x))


def stage():
    s = base_stage(NAME, "Cat cafe", parts_rows(BOX, MASKS))
    U = s["units"]
    U["roof"] = {"part": "roof", "dx": 6, "dy": -186, "w": 578, "h": 64}
    U["label_empty"]["words"] = "{name}, closed"
    U["extras"] = [{"unit": 0, "part": "cake_counter", "free_slot": 1, "dx": 58, "dy": -82, "w": 74, "h": 64},
                   {"unit": 2, "part": "fish_tank", "free_slot": 4, "dx": 408, "dy": -86, "w": 92, "h": 58}]
    ink, cream = "#3b2f2a", "#fff8e6"
    s["style"] = {
        "day": {"sign": {"fill": cream, "line": ink, "text": ink, "line_w": 3, "radius": 3, "h": 22, "px": 12.5, "per": 7.3, "pad": 20, "min_w": 50, "upper": False, "hang": "two", "hang_col": ink},
                "label": {"plate": ink, "text": cream, "px": 12, "radius": 3, "per": 8.4, "upper": False},
                "label_empty": {"plate": ink, "text": cream, "px": 16, "radius": 4, "per": 9.4, "pad": 20, "upper": False},
                "chip": {"plate": ink, "text": cream, "px": 13, "radius": 3},
                "hut_label": {"plate": ink, "text": cream, "px": 12, "radius": 3, "per": 8.4, "y": 500},
                "lamp_text": {"x": 1058, "y": 180, "w": 124, "h": 28, "px": 15, "plate": True, "upper": False, "radius": 4},
                "meter": {"x": 1094, "w": 112, "board": {"x": 1094, "y": 432, "w": 112, "h": 84}, "label_y": 434, "label_px": 11, "label_col": cream, "value_y": 454, "value_px": 19, "value_col": "#ffffff", "sub_y": 486, "sub_px": 10.5, "sub_col": "#d8e8d0"},
                "nofar_say": {"dx": 56, "dy": 24, "w": 150, "h": 30, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": cream, "line": ink, "text": ink, "upper": False}},
        "night": {"sign": {"fill": "#1d1830", "line": "#ffd9a0", "text": "#ffe9c4", "line_w": 2, "line_needs_tok": "state_needs_you", "radius": 3, "h": 22, "px": 12, "per": 7.6, "pad": 20, "min_w": 50, "upper": False, "hang": "two", "hang_col": "#ffd9a0"},
                  "label": {"plate": "#1a1220", "text": "#ffd9a0", "px": 12, "radius": 3, "per": 8.4, "upper": False},
                  "label_empty": {"plate": "#1a1220", "text": "#ffd9a0", "px": 16, "radius": 4, "per": 9.4, "pad": 20, "upper": False},
                  "chip": {"plate": "#1a1220", "line": "#ffd9a0", "line_w": 1, "text": "#ffd9a0", "px": 13, "radius": 3},
                  "hut_label": {"plate": "#1a1220", "text": "#ffd9a0", "px": 12, "radius": 3, "per": 8.4, "y": 500},
                  "lamp_text": {"x": 1058, "y": 180, "w": 124, "h": 28, "px": 15, "plate": True, "upper": False, "radius": 4},
                  "meter": {"x": 1094, "w": 112, "board": {"x": 1094, "y": 432, "w": 112, "h": 84}, "label_y": 434, "label_px": 11, "label_col": "#ffd9a0", "value_y": 454, "value_px": 19, "value_col": "#ffffff", "sub_y": 486, "sub_px": 10.5, "sub_col": "#d8e8d0"},
                  "nofar_say": {"dx": 56, "dy": 24, "w": 150, "h": 30, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": "#1d1830", "line": "#ffd9a0", "text": "#ffe9c4", "upper": False}}}
    s["texts"] = [{"id": "legend", "set": "day", "source": "legend", "x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "col": "#5a4030", "align": "center"},
                  {"id": "legend", "set": "night", "source": "legend", "x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "col": "#d8c8a8", "align": "center"}]
    s["signal"].update({"off": {"part": "lamp_off", "x": 1092, "y": 104},
                        "on": {"masks": [{"part": "mask_lamp_glow", "x": 1036, "y": 66, "tint": "state_needs_you"}, {"part": "mask_lamp_bulb", "x": 1092, "y": 104, "tint": "state_needs_you"}],
                               "over": {"part": "lamp_on", "x": 1092, "y": 104}}})
    s["meter"] = {"part": "meter", "x": 1080, "y": 420, "label": "TODAY ON THE MENU", "sub_words": "5 h and week: not measured", "window": "last 5 min", "sub_short": "last 5 min", "none": "not measured"}
    s["nofar"]["lines"] = ["please clean!!", "can I help you?", "mind the cake", "watch your tail", "nothing to sweep"]
    s["legend"]["text"] = "storey = one unit, cat = one agent, the cap colour is the state, the cafe lamp turns red when something needs you"
    mt = {"value": "EUR 8.21/h", "sub": "5h 49%, week 24%"}
    s["demo"] = demo_cast({"order": "as_listed", "meter": mt, "units": [
        {"name": "GROUNDWORK", "agents": [{"slot": 2, "state": "done", "text": "report ready"}, {"slot": 3, "state": "working", "variant": 0, "text": "npm run verify"},
                                          {"slot": 4, "state": "idle", "text": "nap time"}]},
        {"name": "BURNMON", "agents": [{"slot": 2, "state": "needs_you", "text": "needs your OK"}, {"slot": 4, "state": "working", "variant": 1, "text": "plays with yarn"}]},
        {"name": "WEBSITE", "agents": [{"slot": 1, "state": "idle", "text": "napping on PR"}, {"slot": 3, "state": "working", "variant": 0, "text": "reads the spec"}]},
        {"name": "SITEOFFICE", "agents": []},
        {"name": "HOLDING", "agents": [{"slot": 1, "state": "working", "variant": 0, "text": "purr, hub pass"}]}]})
    return s


def files():
    out = {}
    for n, fn in table().items():
        for l in ("day", "night"):
            out["parts/%s/%s.svg" % (l, n)] = svg(BOX[n], fn(l))
    out["preview.svg"] = preview()
    out["stage.json"] = dumps(stage()) + "\n"
    out["scene.json"] = dumps(scene_json(NAME, "Cat cafe", "A doll house cafe: a storey per unit, a cat per agent.", "cat_cafe_art.py")) + "\n"
    return out


if __name__ == "__main__":
    sys.exit(run(OUT, files()))

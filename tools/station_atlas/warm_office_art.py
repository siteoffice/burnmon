#!/usr/bin/env python3
"""warm_office_art.py: the parts of the scene warm-office (title "Warm office"), drawn by script (a cosy office at dusk).

A port of the shapes of the design drawing WarmOffice.svg (hub design source, our own drawing, run WA), brought
to the stage engine as the plan C:\\ZND\\10_holding\\04_assets\\2026-12-14_world-views-2_plan.md says: a floor per
unit with its own dressing by floor place (a window with a light beam, a bookshelf, a plant, then a plain floor),
a person per agent (the cap is the state colour, a mask), a standing lamp on the right as the needs-you lamp, a
framed chart for the meter, a reading corner for Holding, a sofa and a rug in front. Two sets: parts/night (the
draft, dusk with the lamps lit) and parts/day (chosen by lane A, for the gate: lighter purple walls, bright
windows with no beams, lamps off, no glow), same names, same boxes, only the paint changes. No part holds a text
element: the title, the signs and every other word are live text of the engine. The standing lamp is a fixed
layer at the right of the stack (the engine does not move a signal with the top floor). The left plant of the
draft is left out, the third Holding spot stands there. Mask parts draw white only. Shared helpers come from
cat_cafe_art.py. Standard library only.

  python -B warm_office_art.py            write every file (parts, stage.json, scene.json, preview.svg)
  python -B warm_office_art.py --check    exit 1 when a file on disk differs from the script
  python -B warm_office_art.py --png      also draw preview.png (1280 by 720) with PyMuPDF, when it is installed
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from cat_cafe_art import (FIGB, FLOORB, FRAMEB, GLOWB, GLOWNB, HUTB, NOFARB, SCENES, ST, W, at, base_stage, demo_cast,  # noqa: E402
                          dumps, lin, maskgrad, parts_rows, rad, run, scene_json, svg)

NAME = "warm-office"
OUT = os.path.join(SCENES, NAME)
INK = "#17110f"
PAL = {
    "night": dict(bg="#17110f", wall_a="#3a2f5a", wall_b="#2c2346", side="#241c38", win="#ffe7a8", vwall="#2a2240", vwin="#6a5a8a", roof="#4a3424", floor="#c98a4b", floor_op=".85",
                  tile="#d99c5b", rug="#b8423c"),
    "day": dict(bg="#3a2c26", wall_a="#6a5a9a", wall_b="#574a80", side="#463a68", win="#fff6e0", vwall="#5a4c88", vwin="#d8e4f4", roof="#5a4230", floor="#b57a42", floor_op="1",
                tile="#c98a4b", rug="#b8423c"),
}
for _l in PAL:
    lin("wo-wall-" + _l, [(0, PAL[_l]["wall_a"], None), (1, PAL[_l]["wall_b"], None)])
rad("wo-lamp", [(0, "#ffd98a", ".55"), (1, "#ffd98a", 0)])
lin("wo-beam", [(0, "#fff0c8", ".35"), (1, "#fff0c8", 0)], 1, 1)
LAMPB = (1146, 88, 48, 32)
BOX = {
    "back": (0, 0, 1360, 700), "wing": (0, 0, 320, 700), "furniture": (1040, 88, 300, 512), "sofa": (148, 602, 316, 80),
    "floor": FLOORB, "floor_ground": FLOORB, "floor_shelf": FLOORB, "floor_plant": FLOORB, "frame": FRAMEB, "roof": (504, 456, 578, 22), "hut": HUTB,
    "fig_work": FIGB, "fig_work_a": FIGB, "fig_work_b": FIGB, "fig_needs": FIGB, "fig_done": FIGB, "fig_idle": FIGB, "fig_empty": FIGB,
    "mask_cap": FIGB, "mask_flag": FIGB, "mask_tick": FIGB, "glow_pool": GLOWB, "mask_glow_needs": GLOWNB,
    "lamp_off": LAMPB, "lamp_on": LAMPB, "mask_lamp_glow": (1080, 14, 180, 180), "mask_lamp_bulb": LAMPB,
    "meter": (1194, 288, 144, 124), "nofar_a": NOFARB, "nofar_b": NOFARB,
}
MASKS = ["mask_cap", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"]


def g(body, w=3):
    return '<g stroke="%s" stroke-width="%s" stroke-linejoin="round" stroke-linecap="round">%s</g>' % (INK, w, body)


def rr(x, y, w, h, fill, rx=0, stroke=True):
    return '<rect x="%s" y="%s" width="%s" height="%s"%s fill="%s"%s/>' % (x, y, w, h, (' rx="%s"' % rx) if rx else "", fill, "" if stroke else ' stroke="none"')


def slab(l, x, w, fill=None):
    c = PAL[l]
    if fill:
        return g(rr(x, 582, w, 18, fill, 6), 4)
    planks = "".join("M%d 584h21v14h-21z" % (x + 2 + 42 * k + 21) for k in range((w - 4) // 42))
    return g(rr(x, 582, w, 18, c["floor"], 6), 4) + '<path d="%s" fill="%s"/>' % (planks, c["tile"])


def p_back(l):
    c = PAL[l]
    tiles = "".join("M%d %dl42 -21l42 21l-42 21z" % (x + (0 if row % 2 == 0 else 42), 621 + 42 * row - 21 * 0) for row in range(2) for x in range(-42, 1360, 84))
    return (rr(0, 0, 1360, 700, c["bg"], stroke=False) + '<rect x="0" y="600" width="1360" height="100" fill="%s" fill-opacity="%s"/>' % (c["floor"], c["floor_op"])
            + '<path d="%s" fill="%s" fill-opacity=".5"/>' % (tiles, c["tile"]) + '<path d="M0 600H1360" stroke="#8a5a32" stroke-width="2"/>')


def p_wing(l):
    c = PAL[l]
    return rr(0, 0, 320, 700, c["bg"], stroke=False) + '<rect x="0" y="600" width="320" height="100" fill="%s" fill-opacity="%s"/><path d="M0 600H320" stroke="#8a5a32" stroke-width="2"/>' % (c["floor"], c["floor_op"])


def p_furniture(l):
    c = PAL[l]
    o = ['<path d="M1040 104l24 -16V588l-24 12z" fill="%s" stroke="%s" stroke-width="4" stroke-linejoin="round"/>' % (c["side"], INK)]
    o += ['<path d="M1170 600V120" stroke="%s" stroke-width="6"/><path d="M1170 600V120" stroke="#6a5038" stroke-width="3"/><path d="M1150 600h40" stroke="#6a5038" stroke-width="6"/>' % INK]
    o += [g('<path d="M1272 576h34l-4 24h-26z" fill="#b8603a"/><circle cx="1289" cy="556" r="22" fill="#3f8a4a"/>')]
    return "".join(o)


def p_sofa(l):
    c = PAL[l]
    return g('<path d="M150 680L250 630H460L360 680z" fill="%s"/>' % c["rug"] + rr(200, 626, 150, 32, "#5e4a9a", 6) + rr(200, 606, 150, 22, "#6e58b0", 6) + rr(192, 616, 16, 42, "#5e4a9a", 5) + rr(342, 616, 16, 42, "#5e4a9a", 5))


def window(l, x, beam=True):
    c = PAL[l]
    slats = "".join("M%d %dh36" % (x + 2, 504 + 14 * k) for k in range(3))
    o = [g(rr(x, 490, 40, 56, c["win"]), 2), '<path d="%s" stroke="#e0c080" stroke-width="2"/>' % slats]
    if beam and l == "night":
        o.append('<path d="M%d 546H%dL%d 582H%dz" fill="url(#wo-beam)"/>' % (x, x + 40, x + 60, x + 20))
    return "".join(o)


def room(l, kind, ground=False):
    c = PAL[l]
    o = [g(rr(520, 476, 520, 106, "url(#wo-wall-%s)" % l), 4)]
    if kind == "window":
        o.append(window(l, 640))
    elif kind == "shelf":
        o.append(window(l, 880))
        o.append(g(rr(976, 494, 52, 88, "#7a4a2a") + '<path d="M976 522h52M976 550h52"/>'))
        o.append('<g stroke-width="5"><path d="M984 520v-20M992 520v-16M1000 520v-22M1008 520v-18" stroke="#b8423c"/><path d="M1016 520v-20M984 548v-18" stroke="#5e8a4a"/>'
                 '<path d="M992 548v-22M1000 548v-16M1008 548v-20M1016 548v-18" stroke="#6e58b0"/></g>')
    elif kind == "plant":
        o.append(window(l, 760))
        o.append(g('<path d="M534 558h28l-3 24h-22z" fill="#b8603a"/><circle cx="548" cy="544" r="17" fill="#3f8a4a"/>'))
    o.append(slab(l, 500 if ground else 506, 560 if ground else 548))
    return "".join(o)


def p_floor_ground(l):
    return room(l, "window", True)


def p_floor_shelf(l):
    return room(l, "shelf")


def p_floor_plant(l):
    return room(l, "plant")


def p_floor(l):
    return room(l, "")


def p_frame(l):
    c = PAL[l]
    o = [g(rr(522, 478, 516, 104, c["vwall"]), 4), g(rr(580, 490, 40, 56, c["vwin"]), 2), g(rr(940, 490, 40, 56, c["vwin"]), 2)]
    o.append(g(rr(760, 558, 70, 10, "#8a5a32", 2) + '<path d="M766 568v14M824 568v14"/><path d="M800 558v-16"/><path d="M792 542h16l-4 -10h-8z" fill="#4a3a5a"/>'))
    return "".join(o)


def p_roof(l):
    return g(rr(506, 458, 548, 18, PAL[l]["roof"], 6), 4)


def p_hut(l):
    c = PAL[l]
    o = [g(rr(356, 560, 74, 12, "#8a5a32", 2) + '<path d="M362 572v28M424 572v28"/><path d="M412 560v-20"/><path d="M400 540h24l-5 -12h-14z" fill="%s"/>' % ("#ffd98a" if l == "night" else "#8a7a5a")
           + rr(366, 544, 26, 16, "#3a2f5a", 2) + rr(369, 547, 20, 10, "#9fe0b0", 0, False))]
    return "".join(o)


# ---------------------------------------------------------------- the person: one figure part per pose
def person(shirt, skin, arms="", extra="", eyes=True):
    face = '<path d="M-16 -64a16 16 0 0 0 32 0z" fill="%s"/>' % skin
    cap = '<path d="M-18 -64a18 17 0 0 1 36 0z" fill="none"/>' + rr(-6, -66, 30, 6, "none", 3)
    eye = ('<circle cx="-6" cy="-58" r="2" fill="%s" stroke="none"/><circle cx="6" cy="-58" r="2" fill="%s" stroke="none"/>' % (INK, INK)) if eyes else '<path d="M-9 -58h6M3 -58h6" fill="none"/>'
    return g(rr(-14, -10, 11, 10, INK, 3) + rr(3, -10, 11, 10, INK, 3) + rr(-17, -48, 34, 40, shirt, 13) + face + cap + eye + arms + extra)


def laptop():
    return rr(5, -40, 24, 17, INK, 3) + rr(8.5, -36.5, 17, 10, "#9fe0b0", 1.5, False)


def p_fig_work(l):
    return person("#6e58b0", "#ffd9b0", laptop())


def p_fig_work_a(l):
    return person("#3f8a4a", "#c98a5a", '<path d="M14 -34L30 -42" stroke-width="6"/>' + '<path d="M28 -54h16v20h-16z" fill="#fff6e8"/><path d="M32 -48h8M32 -42h8" stroke-width="2"/>')


def p_fig_work_b(l):
    return person("#3f8a4a", "#c98a5a", '<path d="M14 -34L30 -40" stroke-width="6"/>' + '<path d="M28 -52h16v20h-16z" fill="#fff6e8"/><path d="M32 -46h8M32 -40h8" stroke-width="2"/>')


def p_fig_needs(l):
    return person("#c9a040", "#8a5a3a", '<path d="M14 -36L28 -44" stroke-width="7"/>' + '<path d="M30 -28V-68" stroke="#ffe7a8"/>', '<path d="M30 -68h24l-7 9l7 9h-24z" fill="none"/>')


def p_fig_done(l):
    return person("#2f7aa0", "#ffd9b0", '<path d="M14 -38L25 -50" stroke-width="7"/>',
                  '<circle cx="36" cy="-58" r="10" fill="none"/><path d="M31 -58l4 4l7 -8" fill="none" stroke="#ffffff"/>')


def p_fig_idle(l):
    return person("#8a8a8a", "#ffd9b0", '<path d="M18 -26h16v-6h-16z" fill="#fff6e8"/>', "", False)


def p_fig_empty(l):
    return g(rr(-14, -44, 6, 24, "#8a5a32", 2) + rr(-14, -22, 28, 6, "#6e58b0", 3) + '<path d="M0 -16V-4M-12 -2h24"/>')


def p_mask_cap(l):
    return '<path d="M-18 -64a18 17 0 0 1 36 0z" fill="%s"/><rect x="-6" y="-66" width="30" height="6" rx="3" fill="%s"/>' % (W, W)


def p_mask_flag(l):
    return '<path d="M30 -68h24l-7 9l7 9h-24z" fill="%s"/>' % W


def p_mask_tick(l):
    return '<path fill-rule="evenodd" d="M26 -58a10 10 0 1 0 20 0a10 10 0 1 0 -20 0ZM30.5 -57.5L32.25 -59.25L34.75 -56.75L39.75 -62L41.5 -60.25L34.75 -53.25Z" fill="%s"/>' % W


def p_glow_pool(l):
    return '<circle cx="0" cy="-46" r="56" fill="url(#wo-lamp)"/>' if l == "night" else ""


def p_mask_glow_needs(l):
    return '<circle cx="38" cy="-54" r="40" fill="url(#%s)"/>' % maskgrad(W)


SHADE = "M1146 120L1156 88H1184L1194 120z"


def p_lamp_off(l):
    return g('<path d="%s" fill="%s"/>' % (SHADE, "#6a5a8a" if l == "night" else "#8a7aa8"))


def p_lamp_on(l):
    return g('<path d="%s" fill="none"/>' % SHADE)


def p_mask_lamp_bulb(l):
    return '<path d="%s" fill="%s"/>' % (SHADE, W)


def p_mask_lamp_glow(l):
    return '<circle cx="1170" cy="104" r="90" fill="url(#%s)"/>' % maskgrad(W)


def p_meter(l):
    bars = "".join('<rect x="%d" y="%d" width="12" height="%d" fill="%s"/>' % (1216 + 18 * k, 396 - h, h, "#ffb020" if k == 4 else "#e8a040") for k, h in enumerate((22, 32, 16, 42, 26, 34)))
    return g(rr(1196, 290, 140, 120, "#8a5a32", 3) + rr(1204, 298, 124, 104, "#fff2dc", 0, False)) + bars


def nofar(l, fr):
    return g(rr(-20, 14, 40, 14, "#3a2f5a", 7) + rr(-5, 8, 10, 6, "#ffe7a8", 2) + '<path d="M-14 28v4M14 28v4"/>' + ('<path d="M-20 22h-5"/>' if fr == 0 else '<path d="M20 22h5"/>'), 2)


def p_nofar_a(l):
    return nofar(l, 0)


def p_nofar_b(l):
    return nofar(l, 1)


def table():
    t = {n[2:]: f for n, f in globals().items() if n.startswith("p_") and n[2:] in BOX}
    if set(t) != set(BOX):
        raise SystemExit("the part table and the box table differ: %s" % sorted(set(t) ^ set(BOX)))
    return t


CAST = [(0, 2, "working", "fig_work"), (0, 3, "idle", "fig_idle"), (0, 4, "working", "fig_work_a"), (1, 2, "needs", "fig_needs"),
        (1, 4, "done", "fig_done"), (2, 1, "working", "fig_work"), (2, 3, "idle", "fig_idle")]


def preview(l="night"):
    T = table()

    def part(n):
        return T[n](l)

    def fig(cx, feet, state, name):
        col = ST[state]
        b = part("glow_pool")
        if state == "needs":
            b += part("mask_glow_needs").replace("m-glow-ffffff", maskgrad(col)).replace(W, col)
        b += part("mask_cap").replace(W, col)
        if state == "needs":
            b += part("mask_flag").replace(W, col)
        if state == "done":
            b += part("mask_tick").replace(W, col)
        return at(cx, feet, b + part(name))

    o = [part("back"), part("furniture"), part("sofa"), part("hut"), part("meter")]
    for i, n in enumerate(["floor_ground", "floor_shelf", "floor_plant", "frame"]):
        o.append(at(0, -124 * i, part(n)))
    o.append(at(0, -2 * 124, part("roof")))
    feet = lambda i: 600 - 124 * i - 16
    cx = lambda slot: 498 + [32, 152, 272, 392][slot - 1] + 60
    for unit, slot, state, name in CAST:
        o.append(fig(cx(slot), feet(unit), state, name))
    o.append(fig(418, 598, "working", "fig_work"))
    o.append(part("mask_lamp_glow").replace("m-glow-ffffff", maskgrad(ST["needs"])).replace(W, ST["needs"]))
    o.append(part("mask_lamp_bulb").replace(W, ST["needs"]))
    o.append(part("lamp_on"))
    o.append(at(560, 612, part("nofar_a")))
    return svg((0, 0, 1360, 700), "".join(x for x in o if x))


def style_set(light):
    day = light == "day"
    sign = {"fill": "#fff6e8", "line": INK, "text": INK, "line_w": 2, "radius": 10, "h": 22, "px": 12.5, "per": 7.3, "pad": 20, "min_w": 50, "upper": False,
            "hang": "two", "hang_col": "#ffe7a8"}
    if not day:
        sign["line_needs_tok"] = "state_needs_you"
    plate, ptxt = "#4a3424", "#ffe7a8"
    return {"sign": sign,
            "label": {"plate": plate, "text": ptxt, "px": 12, "radius": 6, "per": 8.4, "upper": False},
            "label_empty": {"plate": plate, "text": ptxt, "px": 16, "radius": 9, "per": 9.4, "pad": 20, "upper": False},
            "chip": {"plate": "#ffe7a8", "text": INK, "px": 13, "radius": 9},
            "hut_label": {"plate": plate, "text": ptxt, "px": 12, "radius": 6, "per": 8.4, "y": 500},
            "lamp_text": {"x": 1040, "y": 52, "w": 124, "h": 28, "px": 15, "plate": True, "upper": False, "radius": 10},
            "meter": {"x": 1204, "w": 124, "board": {"x": 1204, "y": 298, "w": 124, "h": 104}, "label_y": 302, "label_px": 11, "label_col": "#8a5a32", "value_y": 322, "value_px": 19,
                      "value_col": INK, "sub_y": 346, "sub_px": 10.5, "sub_col": "#8a5a32"},
            "nofar_say": {"dx": 56, "dy": 24, "w": 150, "h": 30, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": "#fff6e8", "line": INK, "text": INK, "upper": False}}


def stage():
    s = base_stage(NAME, "Warm office", parts_rows(BOX, MASKS))
    s["tints"][0] = {"part": "mask_cap", "tint": "state_working"}
    s["figures"]["hat"] = "mask_cap"
    U = s["units"]
    U["module_by_index"] = {"0": {"part": "floor_ground", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "1": {"part": "floor_shelf", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "2": {"part": "floor_plant", "dx": 0, "dy": -126, "w": 584, "h": 128}}
    U["roof"] = {"part": "roof", "dx": 6, "dy": -144, "w": 578, "h": 22}
    U["label_empty"]["words"] = "{name}, empty"
    s["layers"] += [{"id": "furniture", "part": "furniture", "x": 1040, "y": 88, "w": 300, "h": 512}, {"id": "sofa", "part": "sofa", "x": 148, "y": 602, "w": 316, "h": 80}]
    s["style"] = {"day": style_set("day"), "night": style_set("night")}
    texts = []
    for light, col, scol, lcol in (("day", "#fff6e0", "#ffe7a8", "#d9b48a"), ("night", "#ffe7a8", "#d9b48a", "#d9b48a")):
        texts += [{"id": "title", "set": light, "source": "scene_title", "words": "{title}", "x": 40, "y": 36, "w": 440, "h": 44, "px": 40, "col": col, "align": "left"},
                  {"id": "subtitle", "set": light, "source": "scene_title", "words": "every unit a floor, every person an agent", "x": 42, "y": 86, "w": 420, "h": 18, "px": 15, "col": scol, "align": "left"},
                  {"id": "legend", "set": light, "source": "legend", "x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "col": lcol, "align": "center"}]
    s["texts"] = texts
    s["signal"].update({"off": {"part": "lamp_off", "x": 1146, "y": 88},
                        "on": {"masks": [{"part": "mask_lamp_glow", "x": 1080, "y": 14, "tint": "state_needs_you"}, {"part": "mask_lamp_bulb", "x": 1146, "y": 88, "tint": "state_needs_you"}],
                               "over": {"part": "lamp_on", "x": 1146, "y": 88}}})
    s["meter"] = {"part": "meter", "x": 1194, "y": 288, "label": "OFFICE METER", "sub_words": "5 h and week: not measured", "window": "last 5 min", "sub_short": "last 5 min", "none": "not measured"}
    s["nofar"].update({"y": 612, "x0": 560, "x1": 960, "lines": ["swish, swish", "can I help you?", "beep, beep", "the floor is mine", "nothing to sweep"]})
    s["legend"]["text"] = "floor = one unit, person = one agent, the cap colour is the state, the standing lamp turns red when something needs you"
    mt = {"value": "EUR 8.21/h", "sub": "5h 49%, week 24%"}
    s["demo"] = demo_cast({"order": "as_listed", "meter": mt, "units": [
        {"name": "GROUNDWORK", "agents": [{"slot": 2, "state": "working", "variant": 0, "text": "npm run verify"}, {"slot": 3, "state": "idle", "text": "idle, tea"},
                                          {"slot": 4, "state": "working", "variant": 1, "text": "builds the exe"}]},
        {"name": "BURNMON", "agents": [{"slot": 2, "state": "needs_you", "text": "merge or not?"}, {"slot": 4, "state": "done", "text": "report ready"}]},
        {"name": "WEBSITE", "agents": [{"slot": 1, "state": "working", "variant": 0, "text": "cloud pull"}, {"slot": 3, "state": "idle", "text": "idle 1 h"}]},
        {"name": "SITEOFFICE", "agents": []},
        {"name": "HOLDING", "agents": [{"slot": 1, "state": "working", "variant": 0, "text": "hub pass"}]}]})
    return s


def files():
    out = {}
    for n, fn in table().items():
        for l in ("day", "night"):
            out["parts/%s/%s.svg" % (l, n)] = svg(BOX[n], fn(l))
    out["preview.svg"] = preview()
    out["stage.json"] = dumps(stage()) + "\n"
    out["scene.json"] = dumps(scene_json(NAME, "Warm office", "A cosy office at dusk: a floor per unit, a person per agent.", "warm_office_art.py")) + "\n"
    return out


if __name__ == "__main__":
    sys.exit(run(OUT, files()))

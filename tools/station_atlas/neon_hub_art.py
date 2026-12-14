#!/usr/bin/env python3
"""neon_hub_art.py: the parts of the scene neon-hub (title "Neon hub"), drawn by script (a neon deck stack and a hub ring).

A port of the shapes of the design drawing NeonHub.svg (hub design source, our own drawing, run WA), brought to
the stage engine as the plan C:\\ZND\\10_holding\\04_assets\\2026-12-14_world-views-2_plan.md says: a deck per
unit with a neon edge, a figure per agent (the visor band on its head is the state colour, a mask), the hub ring
as the needs-you lamp, a signal board for the meter. The neon edge follows the floor place (amber, pink, mint,
then violet), not the unit: the engine paints a floor by its index. The road of each deck is a still dotted
stub at the deck end (the engine cannot animate an extra). Two sets: parts/night (the draft: dark violet,
neon) and parts/day (pale lilac, the same neon as solid paint), same names, same boxes, only the paint
changes. No part holds a text element: the title, the signs and every other word are live text of the engine.
Mask parts draw white only. Shared helpers come from cat_cafe_art.py. Standard library only.

  python -B neon_hub_art.py            write every file (parts, stage.json, scene.json, preview.svg)
  python -B neon_hub_art.py --check    exit 1 when a file on disk differs from the script
  python -B neon_hub_art.py --png      also draw preview.png (1280 by 720) with PyMuPDF, when it is installed
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from cat_cafe_art import (FIGB, FLOORB, FRAMEB, GLOWB, GLOWNB, HUTB, NOFARB, SCENES, ST, W, at, base_stage, demo_cast,  # noqa: E402
                          dumps, lin, maskgrad, parts_rows, rad, run, scene_json, svg)

NAME = "neon-hub"
OUT = os.path.join(SCENES, NAME)
PAL = {
    "night": dict(sky=[(0, "#12062a", None), (1, "#2a0f52", None)], grid="#3a1f6a", ink="#0a0418", glass="#1a0b3a", glass2="#241050", amber="#f5a83a", pink="#ff4fa3",
                  mint="#2fe0b0", violet="#9b8cff", slab="#3a2470", edge="#cdb8ff", win="#ffe27a", ring="#2fe0b0", mast="#cdb8ff", off="#4a3a7a",
                  empty="#1c0a40", board="#0b0420", boardtxt="#2fe0b0", road="#cdb8ff", body="#e9e2ff", visor="#2fe0b0"),
    "day": dict(sky=[(0, "#e9e2ff", None), (1, "#cfc2f5", None)], grid="#9a86d8", ink="#3a2470", glass="#ddd2fa", glass2="#cfc0f4", amber="#e08a10", pink="#e0307f",
                mint="#10b088", violet="#7a68e0", slab="#a898e4", edge="#5a46b0", win="#fff6cc", ring="#10b088", mast="#5a46b0", off="#a898e4",
                empty="#efe9ff", board="#2a1a58", boardtxt="#2fe0b0", road="#5a46b0", body="#ffffff", visor="#10b088"),
}
for _l in ("day", "night"):
    lin("nh-sky-" + _l[0], PAL[_l]["sky"])
rad("nh-pool", [(0, "#ff4fa3", ".35"), (1, "#ff4fa3", 0)])
LAMPB = (1186, 212, 28, 28)
BOX = {
    "back": (0, 0, 1360, 700), "wing": (0, 0, 320, 700), "hub": (1090, 120, 220, 300),
    "floor": FLOORB, "floor_ground": FLOORB, "floor_pink": FLOORB, "floor_mint": FLOORB, "frame": FRAMEB, "roof": (504, 456, 578, 22), "hut": HUTB,
    "fig_work": FIGB, "fig_work_a": FIGB, "fig_work_b": FIGB, "fig_needs": FIGB, "fig_done": FIGB, "fig_idle": FIGB, "fig_empty": FIGB,
    "mask_hat": FIGB, "mask_flag": FIGB, "mask_tick": FIGB, "glow_pool": GLOWB, "mask_glow_needs": GLOWNB,
    "lamp_off": LAMPB, "lamp_on": LAMPB, "mask_lamp_glow": (1130, 156, 140, 140), "mask_lamp_bulb": LAMPB,
    "meter": (1090, 420, 136, 184), "nofar_a": NOFARB, "nofar_b": NOFARB,
}
MASKS = ["mask_hat", "mask_flag", "mask_tick", "mask_glow_needs", "mask_lamp_glow", "mask_lamp_bulb"]


def p_back(l):
    c = PAL[l]
    o = ['<rect width="1360" height="700" fill="url(#nh-sky-%s)"/>' % l[0]]
    g = "".join("M%d 360L%d 700" % (x, 680 + (x - 680) * 3) for x in range(-400, 1800, 120)) + "".join("M0 %dH1360" % y for y in (400, 440, 490, 550, 620))
    o.append('<path d="%s" fill="none" stroke="%s" stroke-width="1.5"/>' % (g, c["grid"]))
    if l == "night":
        o.append('<path d="M120 80h0 M300 140h0 M420 60h0 M700 50h0 M900 120h0 M1180 70h0 M1300 150h0 M60 220h0" stroke="#cdb8ff" stroke-width="4" stroke-linecap="round" fill="none"/>')
    o.append('<rect x="506" y="86" width="548" height="514" fill="%s" stroke="%s" stroke-width="4" stroke-linejoin="round"/>' % (c["glass"], c["edge"]))
    o.append('<path d="M20 604 H500" stroke="%s" stroke-width="6" stroke-dasharray="2 14" stroke-linecap="round" fill="none"/>' % c["road"])
    return "".join(o)


def p_wing(l):
    c = PAL[l]
    g = "".join("M%d 360L%d 700" % (x, 160 + (x - 160) * 3) for x in range(-400, 800, 120)) + "".join("M0 %dH320" % y for y in (400, 440, 490, 550, 620))
    return '<rect width="320" height="700" fill="url(#nh-sky-%s)"/><path d="%s" fill="none" stroke="%s" stroke-width="1.5"/>' % (l[0], g, c["grid"])


def p_hub(l):
    c = PAL[l]
    return ('<g fill="none" stroke="%s" stroke-linecap="round"><ellipse cx="1200" cy="226" rx="96" ry="72" stroke-width="5"/><ellipse cx="1200" cy="226" rx="70" ry="50" stroke-width="3" stroke-dasharray="3 10"/>'
            '<path d="M1200 298 V420" stroke="%s" stroke-width="6"/></g>' % (c["ring"], c["mast"]))


def room(l, edge, ground=False):
    c = PAL[l]
    o = ['<rect x="520" y="476" width="520" height="106" fill="%s"/>' % c["glass2"]]
    for k in range(5):
        o.append('<rect x="%d" y="490" width="60" height="30" rx="3" fill="%s" opacity="%s"/>' % (545 + k * 100, c["win"], ".85" if l == "night" else ".6"))
    o.append('<path d="M520 476 H1040" stroke="%s" stroke-width="3" fill="none"/>' % c[edge])
    o.append('<rect x="%d" y="582" width="%d" height="18" rx="6" fill="%s" stroke="%s" stroke-width="3"/>' % (500 if ground else 506, 560 if ground else 548, c[edge], c["ink"]))
    o.append('<path d="M1044 590 H1082" stroke="%s" stroke-width="5" stroke-dasharray="2 9" stroke-linecap="round" fill="none"/>' % c["road"])
    return "".join(o)


def p_floor_ground(l):
    return room(l, "amber", True)


def p_floor_pink(l):
    return room(l, "pink")


def p_floor_mint(l):
    return room(l, "mint")


def p_floor(l):
    return room(l, "violet")


def p_frame(l):
    c = PAL[l]
    return ('<rect x="520" y="476" width="520" height="106" fill="%s" opacity=".6" stroke="%s" stroke-width="3" stroke-dasharray="12 8" stroke-linejoin="round"/>' % (c["empty"], c["violet"]))


def p_roof(l):
    c = PAL[l]
    return '<rect x="506" y="458" width="548" height="18" rx="6" fill="%s" stroke="%s" stroke-width="3" stroke-linejoin="round"/>' % (c["slab"], c["edge"])


def p_hut(l):
    c = PAL[l]
    return ('<path d="M300 598 L367 566 L436 598 L367 616 Z" fill="%s" stroke="%s" stroke-width="3" stroke-linejoin="round"/><path d="M340 586 V520 M394 586 V520 M340 520 H394" fill="none" stroke="%s" stroke-width="3"/>'
            % (c["slab"], c["pink"], c["edge"]))


# ---------------------------------------------------------------- the figure: one part per pose
def person(l, arms="", extra="", visor=None):
    c = PAL[l]
    v = visor or c["visor"]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"><rect x="-12" y="-44" width="24" height="30" rx="8" fill="%s"/><circle cx="0" cy="-56" r="11" fill="%s"/>'
            '<rect x="-8" y="-60" width="16" height="6" rx="3" fill="%s" stroke="none"/><rect x="-12" y="-72" width="24" height="8" rx="4" fill="none"/><path d="M-6 -14 v12 M6 -14 v12" fill="none"/>%s%s</g>'
            % (c["ink"], c["body"], c["body"], v, arms, extra))


def p_fig_work(l):
    return person(l, '<path d="M12 -34 l16 8" fill="none"/><rect x="18" y="-26" width="18" height="12" rx="2" fill="%s" stroke-width="2"/>' % PAL[l]["glass2"])


def p_fig_work_a(l):
    return person(l, '<path d="M12 -34 l14 6" fill="none"/><rect x="18" y="-28" width="18" height="12" rx="2" fill="%s" stroke-width="2"/>' % PAL[l]["glass2"])


def p_fig_work_b(l):
    return person(l, '<path d="M12 -34 l14 10" fill="none"/><rect x="18" y="-26" width="18" height="12" rx="2" fill="%s" stroke-width="2"/>' % PAL[l]["glass2"])


def p_fig_needs(l):
    return person(l, '<path d="M12 -36 L22 -64" fill="none"/>', '<path d="M18 -78 h20 l-6 6 l6 6 h-20 z" fill="none"/>', visor="#ff5a4d")


def p_fig_done(l):
    return person(l, '<path d="M12 -34 l10 -8" fill="none"/>', '<circle cx="34" cy="-58" r="10" fill="none"/><path d="M29 -58 l4 4 l7 -8" fill="none" stroke="#ffffff"/>')


def p_fig_idle(l):
    c = PAL[l]
    return person(l, '<path d="M12 -34 l6 14" fill="none"/>', '<path d="M18 -66 h6 l-6 7 h6 M27 -74 h4 l-4 5 h4" fill="none" stroke-width="2"/>', visor=c["off"])


def p_fig_empty(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><rect x="-18" y="-22" width="36" height="8" rx="3" fill="%s"/><path d="M0 -14 V0 M-12 0 H12" fill="none"/></g>' % (c["ink"], c["slab"]))


def p_mask_hat(l):
    return '<rect x="-12" y="-72" width="24" height="8" rx="4" fill="%s"/>' % W


def p_mask_flag(l):
    return '<path d="M18 -78 h20 l-6 6 l6 6 h-20 z" fill="%s"/>' % W


def p_mask_tick(l):
    return ('<path fill-rule="evenodd" d="M24 -58 a10 10 0 1 0 20 0 a10 10 0 1 0 -20 0 Z M28.5 -57.5 L30.25 -59.25 L32.75 -56.75 L37.75 -62 L39.5 -60.25 L32.75 -53.25 Z" fill="%s"/>' % W)


def p_glow_pool(l):
    return '<circle cx="0" cy="-46" r="68" fill="url(#nh-pool)"/>' if l == "night" else ""


def p_mask_glow_needs(l):
    return '<circle cx="38" cy="-54" r="40" fill="url(#%s)"/>' % maskgrad(W)


def p_lamp_off(l):
    c = PAL[l]
    return '<circle cx="1200" cy="226" r="11" fill="%s" stroke="%s" stroke-width="3"/>' % (c["off"], c["edge"])


def p_lamp_on(l):
    return '<circle cx="1200" cy="226" r="11" fill="none" stroke="%s" stroke-width="3"/>' % PAL[l]["edge"]


def p_mask_lamp_bulb(l):
    return '<circle cx="1200" cy="226" r="11" fill="%s"/>' % W


def p_mask_lamp_glow(l):
    return '<circle cx="1200" cy="226" r="70" fill="url(#%s)"/>' % maskgrad(W)


def p_meter(l):
    c = PAL[l]
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round"><path d="M1120 520 V600 M1196 520 V600" fill="none"/><rect x="1096" y="424" width="124" height="100" rx="10" fill="%s"/>'
            '<rect x="1104" y="432" width="108" height="84" rx="6" fill="%s" stroke="%s" stroke-width="2"/></g>' % (c["edge"], c["slab"], c["board"], c["boardtxt"]))


def nofar(l, fr):
    c = PAL[l]
    i = c["ink"]
    eye = "#ffe27a" if l == "night" else i
    arm = "M20 44 l12 8" if fr == 0 else "M20 44 l12 2"
    return ('<g stroke="%s" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"><path d="M0 12 v-10" fill="none"/><circle cx="0" cy="0" r="4" fill="#ffc934"/>'
            '<rect x="-20" y="12" width="40" height="28" rx="8" fill="#5ef0cf"/><rect x="-16" y="42" width="32" height="24" rx="6" fill="#e8eefc"/><rect x="-14" y="66" width="10" height="8" rx="2" fill="%s"/>'
            '<rect x="4" y="66" width="10" height="8" rx="2" fill="%s"/><circle cx="-8" cy="25" r="3" fill="%s"/><circle cx="8" cy="25" r="3" fill="%s"/><path d="%s" fill="none"/>'
            '<path d="M-26 78 h%d M26 78 h%d" fill="none" stroke="#5ef0cf" stroke-width="2"/></g>' % (i, i, i, eye, eye, arm, 8 if fr == 0 else 14, 8 if fr == 0 else 14))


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
        b = ""
        if state == "needs":
            b += part("mask_glow_needs").replace("m-glow-ffffff", maskgrad(col)).replace(W, col)
        b += part("mask_hat").replace(W, col)
        if state == "needs":
            b += part("mask_flag").replace(W, col)
        if state == "done":
            b += part("mask_tick").replace(W, col)
        return at(cx, feet, b + part(name))

    o = [part("back"), part("hub"), part("hut"), part("meter")]
    for i, n in enumerate(["floor_ground", "floor_pink", "floor_mint", "frame"]):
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
    o.append(at(12, 598 - 8, part("nofar_a")))
    return svg((0, 0, 1360, 700), "".join(x for x in o if x))


def style_set(light):
    c = PAL[light]
    day = light == "day"
    plate = c["amber"]
    ptxt = "#12062a"
    fill = "#ffffff" if day else "#1a0b3a"
    line = c["edge"] if day else c["mint"]
    txt = "#2a1a58" if day else "#f1eaff"
    sign = {"fill": fill, "line": line, "text": txt, "line_w": 2, "radius": 10, "h": 22, "px": 12.5 if day else 12, "per": 7.3 if day else 7.6,
            "pad": 20, "min_w": 50, "upper": False, "hang": "two", "hang_col": "#5a46b0" if day else "#cdb8ff"}
    if not day:
        sign["line_needs_tok"] = "state_needs_you"
    return {"sign": sign,
            "label": {"plate": plate, "text": ptxt, "px": 12, "radius": 6, "per": 8.4, "upper": False},
            "label_empty": {"plate": plate, "text": ptxt, "px": 16, "radius": 9, "per": 9.4, "pad": 20, "upper": False},
            "chip": {"plate": plate, "text": ptxt, "px": 13, "radius": 9},
            "hut_label": {"plate": plate, "text": ptxt, "px": 12, "radius": 6, "per": 8.4, "y": 500},
            "lamp_text": {"x": 1138, "y": 90, "w": 124, "h": 28, "px": 15, "plate": True, "upper": False, "radius": 10},
            "meter": {"x": 1104, "w": 108, "board": {"x": 1104, "y": 432, "w": 108, "h": 84}, "label_y": 434, "label_px": 11, "label_col": c["boardtxt"], "value_y": 454, "value_px": 19,
                      "value_col": "#ffffff", "sub_y": 486, "sub_px": 10.5, "sub_col": c["boardtxt"]},
            "nofar_say": {"dx": 56, "dy": 24, "w": 150, "h": 30, "px": 13, "per": 7.3, "pad": 26, "box": True, "fill": fill, "line": line, "text": txt, "upper": False}}


def stage():
    s = base_stage(NAME, "Neon hub", parts_rows(BOX, MASKS))
    U = s["units"]
    U["module_by_index"] = {"0": {"part": "floor_ground", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "1": {"part": "floor_pink", "dx": 0, "dy": -126, "w": 584, "h": 128},
                            "2": {"part": "floor_mint", "dx": 0, "dy": -126, "w": 584, "h": 128}}
    U["roof"] = {"part": "roof", "dx": 6, "dy": -144, "w": 578, "h": 22}
    U["label_empty"]["words"] = "{name}, empty"
    s["layers"] += [{"id": "hub", "part": "hub", "x": 1090, "y": 120, "w": 220, "h": 300}]
    s["style"] = {"day": style_set("day"), "night": style_set("night")}
    texts = []
    for light, col, scol, lcol in (("day", "#2a1a58", "#5a46b0", "#2a1a58"), ("night", "#f1eaff", "#cdb8ff", "#cdb8ff")):
        texts += [{"id": "title", "set": light, "source": "scene_title", "words": "{title}", "x": 40, "y": 36, "w": 440, "h": 44, "px": 40, "col": col, "align": "left"},
                  {"id": "subtitle", "set": light, "source": "scene_title", "words": "every unit a deck, every figure an agent", "x": 42, "y": 86, "w": 420, "h": 18, "px": 15, "col": scol, "align": "left"},
                  {"id": "legend", "set": light, "source": "legend", "x": 40, "y": 682, "w": 1280, "h": 18, "px": 13, "col": lcol, "align": "center"}]
    s["texts"] = texts
    s["signal"].update({"off": {"part": "lamp_off", "x": 1186, "y": 212},
                        "on": {"masks": [{"part": "mask_lamp_glow", "x": 1130, "y": 156, "tint": "state_needs_you"}, {"part": "mask_lamp_bulb", "x": 1186, "y": 212, "tint": "state_needs_you"}],
                               "over": {"part": "lamp_on", "x": 1186, "y": 212}}})
    s["meter"] = {"part": "meter", "x": 1090, "y": 420, "label": "HUB METER", "sub_words": "5 h and week: not measured", "window": "last 5 min", "sub_short": "last 5 min", "none": "not measured"}
    s["nofar"]["lines"] = ["please clean!!", "can I help you?", "sweeping the neon", "hub is shiny", "nothing to sweep"]
    s["legend"]["text"] = "deck = one unit, figure = one agent, the visor colour is the state, the hub ring turns red when something needs you"
    mt = {"value": "EUR 8.21/h", "sub": "5h 49%, week 24%"}
    s["demo"] = demo_cast({"order": "as_listed", "meter": mt, "units": [
        {"name": "GROUNDWORK", "agents": [{"slot": 2, "state": "working", "variant": 0, "text": "npm run verify"}, {"slot": 3, "state": "idle", "text": "idle, coffee"},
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
    out["scene.json"] = dumps(scene_json(NAME, "Neon hub", "A neon deck stack: a deck per unit, a figure per agent.", "neon_hub_art.py")) + "\n"
    return out


if __name__ == "__main__":
    sys.exit(run(OUT, files()))

#!/usr/bin/env python3
"""stage_cut.py: cut one scene drawing into the parts of a stage scene.

Reads a scene SVG (our own drawing, hub design source) and a cut list, and writes one SVG
per part with its own view box, plus stage.json (the cut list's "stage" block with the
generated "parts" table) and preview.svg. Standard library only. Run as: python -B stage_cut.py

  python -B stage_cut.py --check                 numbering of the SVG against its map, writes numbering.txt
  python -B stage_cut.py --list 421-430          one compact line per map element (to read boxes)
  python -B stage_cut.py --cut building-site     write herdr-app/scenes/building-site

Numbering: the top-level elements after <defs> count from 1, the children of a group from 0
("12.0", "12.1"), exactly as Scene-Site.map.json does. No part holds a <text> element: every
label of a stage scene is live text drawn by the engine.
"""
import argparse
import copy
import json
import os
import sys
import xml.etree.ElementTree as ET

SVG = "http://www.w3.org/2000/svg"
ET.register_namespace("", SVG)
HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
SRC = os.path.join(HERE, "stage_src")
CUTS = os.path.join(HERE, "stage_cuts")


def local(tag):
    return tag.split("}")[-1]


def q(name):
    return "{" + SVG + "}" + name


def load(svg_path):
    root = ET.parse(svg_path).getroot()
    defs = None
    items = []
    for ch in list(root):
        if local(ch.tag) == "defs":
            defs = ch
        elif local(ch.tag) in ("metadata", "title", "desc"):
            continue  # the C2PA provenance block of the drawing is not an element of the map
        else:
            items.append(ch)
    return root, defs, items


def load_map(map_path):
    with open(map_path, encoding="utf-8") as f:
        return json.load(f)


def num(v, default=0.0):
    try:
        return float(v)
    except (TypeError, ValueError):
        return default


def check(items, mp):
    """Compare tag, and the box of every rect, for each map element. Returns a list of problems."""
    bad = []
    by = {e["i"]: e for e in mp["elements"]}
    top = [e for e in mp["elements"] if "." not in e["i"]]
    if len(top) != len(items):
        bad.append("map has %d top-level elements, svg has %d" % (len(top), len(items)))
    for n, el in enumerate(items, 1):
        e = by.get(str(n))
        if e is None:
            bad.append("map has no element %d" % n)
            continue
        if e["tag"] != local(el.tag):
            bad.append("%d: map says %s, svg says %s" % (n, e["tag"], local(el.tag)))
            continue
        # A rotated rect has its turned bounding box in the map, so only a plain rect is compared.
        if e["tag"] == "rect" and el.get("transform") is None:
            for k, a in (("x", "x"), ("y", "y"), ("w", "width"), ("h", "height")):
                if abs(num(el.get(a)) - num(e.get(k))) > 1.01:
                    bad.append("%d: rect %s is %s in svg, %s in map" % (n, k, el.get(a), e.get(k)))
        for k, ch in enumerate(list(el)):
            ce = by.get("%d.%d" % (n, k))
            if ce is not None and ce["tag"] != local(ch.tag):
                bad.append("%d.%d: map says %s, svg says %s" % (n, k, ce["tag"], local(ch.tag)))
    return bad


def expand(spec):
    """'12' -> ['12']; '2-91' -> ['2'..'91']; '616.20-616.49' -> children of 616; '516.1' -> ['516.1']."""
    out = []
    for s in spec:
        s = str(s)
        if "-" in s:
            a, b = s.split("-", 1)
            if "." in a:
                pa, ka = a.split(".")
                pb, kb = b.split(".")
                if pa != pb:
                    raise SystemExit("range %s crosses two groups" % s)
                out += ["%s.%d" % (pa, k) for k in range(int(ka), int(kb) + 1)]
            else:
                out += [str(k) for k in range(int(a), int(b) + 1)]
        else:
            out.append(s)
    return out


def strip_text(el):
    """Remove every <text> below el. Returns how many were dropped."""
    n = 0
    for parent in list(el.iter()):
        for ch in list(parent):
            if local(ch.tag) == "text":
                parent.remove(ch)
                n += 1
    return n


def recolour(el, table):
    low = {k.lower(): v for k, v in table.items()}
    for e in el.iter():
        for a in ("fill", "stroke"):
            v = e.get(a)
            if v is not None and v.lower() in low:
                e.set(a, low[v.lower()])


def pick(items, idx, skip):
    """The elements of one part, in listed order: whole top-level elements and single children."""
    out = []
    for key in expand(idx):
        if key in skip:
            continue
        if "." in key:
            p, k = key.split(".")
            parent = items[int(p) - 1]
            child = list(parent)[int(k)]
            wrap = ET.Element(parent.tag, dict(parent.attrib))
            wrap.append(copy.deepcopy(child))
            out.append((key, wrap))
        else:
            el = copy.deepcopy(items[int(key) - 1])
            for k, ch in enumerate(list(el)):
                if "%s.%d" % (key, k) in skip:
                    el.remove(ch)
            out.append((key, el))
    return out


def fmt(v):
    return "%g" % v


def build_part(items, defs, spec):
    x, y, w, h = spec["box"]
    skip = set(expand(spec.get("skip", [])))
    shifts = []
    for s in spec.get("shift", []):
        shifts.append((set(expand(s["idx"])), s.get("dx", 0), s.get("dy", 0)))
    inner = ET.Element(q("g"))
    xl = spec.get("x_lt")  # keep only elements that start left of x_lt["value"], except the listed indexes
    for key, el in pick(items, spec.get("idx", []), skip):
        if xl and key not in [str(k) for k in xl.get("except", [])]:
            xv = el.get("cx", el.get("x"))
            if xv is not None and num(xv) >= xl["value"]:
                continue
        for keys, dx, dy in shifts:
            if key in keys:
                g = ET.Element(q("g"), {"transform": "translate(%s %s)" % (fmt(dx), fmt(dy))})
                g.append(el)
                el = g
                break
        inner.append(el)
    for raw in spec.get("draw", []):
        frag = ET.fromstring('<g xmlns="%s">%s</g>' % (SVG, raw))
        for ch in list(frag):
            inner.append(ch)
    texts = strip_text(inner)
    if spec.get("recolour"):
        recolour(inner, spec["recolour"])
    body = inner
    if spec.get("rotate"):
        r = spec["rotate"]
        rg = ET.Element(q("g"), {"transform": "rotate(%s %s %s)" % (fmt(r["deg"]), fmt(r["cx"]), fmt(r["cy"]))})
        rg.append(inner)
        body = rg
    root = ET.Element(q("svg"), {"viewBox": "0 0 %s %s" % (fmt(w), fmt(h)), "width": fmt(w), "height": fmt(h)})
    if defs is not None:
        root.append(copy.deepcopy(defs))
    if x or y:
        tg = ET.Element(q("g"), {"transform": "translate(%s %s)" % (fmt(-x), fmt(-y))})
        tg.append(body)
        root.append(tg)
    else:
        root.append(body)
    return ET.tostring(root, encoding="unicode"), texts


def cmd_check():
    _, _, items = load(os.path.join(SRC, "Scene-Site.svg"))
    mp = load_map(os.path.join(SRC, "Scene-Site.map.json"))
    bad = check(items, mp)
    for b in bad[:40]:
        print("MISMATCH", b)
    if bad:
        print("%d mismatches" % len(bad))
        return 1
    lines = ["%d\t%s" % (n, local(el.tag)) for n, el in enumerate(items, 1)]
    with open(os.path.join(SRC, "numbering.txt"), "w", encoding="ascii", newline="\n") as f:
        f.write("\n".join(lines) + "\n")
    print("numbering ok: %d top-level elements, %d map elements" % (len(items), len(mp["elements"])))
    return 0


def cmd_list(spec):
    mp = load_map(os.path.join(SRC, "Scene-Site.map.json"))
    want = set(expand([spec]))
    for e in mp["elements"]:
        top = e["i"].split(".")[0]
        if e["i"] in want or (top in want and "." in e["i"]):
            print("%s\t%s\t%s,%s,%s,%s\t%s\t%s" % (e["i"], e["tag"], e.get("x"), e.get("y"), e.get("w"), e.get("h"),
                                                    e.get("fill", ""), e.get("text", "")))
    return 0


def cmd_cut(name):
    with open(os.path.join(CUTS, name + ".json"), encoding="utf-8") as f:
        cl = json.load(f)
    _, defs, items = load(os.path.join(SRC, cl["source"]))
    out_dir = os.path.join(REPO, "herdr-app", "scenes", name)
    parts_dir = os.path.join(out_dir, "parts")
    os.makedirs(parts_dir, exist_ok=True)
    table = {}
    for spec in cl["parts"]:
        svg, texts = build_part(items, defs, spec)
        p = os.path.join(parts_dir, spec["name"] + ".svg")
        with open(p, "w", encoding="ascii", newline="\n") as f:
            f.write(svg + "\n")
        w, h = spec["box"][2], spec["box"][3]
        table[spec["name"]] = {"file": "parts/" + spec["name"] + ".svg", "w": w, "h": h, "mask": bool(spec.get("mask"))}
        print("%-20s %4dx%-4d %6d bytes, %d text dropped" % (spec["name"], w, h, len(svg), texts))
    pv = cl["preview"]
    svg, _ = build_part(items, defs, {"box": pv["box"], "idx": ["1-%d" % len(items)]})
    with open(os.path.join(out_dir, "preview.svg"), "w", encoding="ascii", newline="\n") as f:
        f.write(svg + "\n")
    st = cl["stage"]
    stage = {"schema": 0, "kind": "stage", "name": cl["name"], "title": cl["title"], "design": st["design"], "fit": st["fit"], "parts": table}
    for k, v in st.items():
        if k not in stage:
            stage[k] = v
    with open(os.path.join(out_dir, "stage.json"), "w", encoding="ascii", newline="\n") as f:
        json.dump(stage, f, indent=1)
        f.write("\n")
    with open(os.path.join(out_dir, "scene.json"), "w", encoding="ascii", newline="\n") as f:
        json.dump(cl["scene"], f, indent=1)
        f.write("\n")
    print("%d parts, preview.svg, stage.json, scene.json in %s" % (len(table), out_dir))
    return 0


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--check", action="store_true")
    ap.add_argument("--list")
    ap.add_argument("--cut")
    a = ap.parse_args()
    if a.check:
        return cmd_check()
    if a.list:
        return cmd_list(a.list)
    if a.cut:
        return cmd_cut(a.cut)
    ap.print_help()
    return 2


if __name__ == "__main__":
    sys.exit(main())

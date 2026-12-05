// station: the Herdr mod of the Station view. A floor of rooms (one per Herdr space), a
// desk per agent in its room, three states told apart by sprite, word and colour.
//
// This file only applies rules.json: the words, the column bands, the motion periods and
// the sprite paths live there, the colours in tokens/znd.json. It reads agents() and
// spaces(), which Herdr redraws by itself, so there is no data timer here. It writes no
// file and makes no network call. Sprites are PNG files in sprites/ (CC0, see
// THIRD-PARTY.md of the repo).
import { View, div, image } from "gpui-kit";
import { v_flex, h_flex } from "gpui-base";
import { appHome, readTextFile, theme, agents, spaces } from "herdr";

const DESK_W = 80;
const DESK_H = 55;

async function readJson(path) {
  try {
    const text = await readTextFile(path);
    if (text == null) return null;
    return JSON.parse(text);
  } catch (e) {
    return null;
  }
}

// fmtAge: "45 s", "12 min", "5 h", "19 d" (UI rule 17). Nothing when the age is unknown.
function fmtAge(rules, sinceMs, nowMs) {
  if (sinceMs == null || !isFinite(sinceMs)) return "";
  const s = Math.max(0, Math.floor((nowMs - sinceMs) / 1000));
  for (const u of rules.age_units) {
    if (s >= u.min) return Math.floor(s / u.div) + " " + u.unit;
  }
  return s + " s";
}

// planFloor: one room per space, one desk per agent, desks in order of tab_index
// then seq. A space with no agent keeps its room. An agent of an unknown space has none.
function planFloor(spaceList, agentList) {
  return spaceList.map((sp) => ({
    id: sp.id,
    name: sp.name,
    desks: agentList
      .filter((a) => a.space === sp.id)
      .sort((a, b) => (a.tab_index - b.tab_index) || (a.seq - b.seq)),
  }));
}

// columnsFor: the first band that holds the room count (spec scope 2).
function columnsFor(rules, rooms) {
  for (const g of rules.grid) {
    if (rooms <= g.max_rooms) return g.columns;
  }
  return rules.grid[rules.grid.length - 1].columns;
}

export default class Station extends View {
  init(_initProps, _cx) {
    this.rules = null;
    this.tokens = {};
    this.tokensOk = false;
    this.tokensRead = false;
    this.missingTokens = {};
    _cx.spawn(async (cx2) => {
      await this.loadStatic();
      cx2.notify();
    });
  }

  async loadStatic() {
    this.rules = await readJson(appHome() + "/mods/station/rules.json");
    const tf = await readJson(appHome() + "/tokens/znd.json");
    this.tokens = (tf && tf.tokens) || {};
    this.tokensOk = !!(tf && tf.tokens);
    this.tokensRead = true;
    // The one flag of reduced motion (spec scope 8). Herdr exposes no value for it today.
    this.motion = !!this.rules && !this.rules.reduced_motion;
  }

  tok(name) {
    const t = theme();
    const themeName = this.tokens[name];
    if (!themeName || !t[themeName]) {
      if (!this.missingTokens[name]) {
        this.missingTokens[name] = true;
        console.log("znd token missing: " + name);
      }
      return t.foreground;
    }
    return t[themeName];
  }

  sprite(name) {
    return image(this.rules.sprites[name]);
  }

  render(_cx) {
    const t = theme();
    if (!this.tokensRead || !this.rules) {
      return v_flex().size_full().bg(t.surface).p(8).child(div().text_size(13).text_color(t.dim).child("Loading"));
    }
    if (!this.tokensOk) {
      const word = this.rules.words.no_colour_file;
      const path = appHome() + "/tokens/znd.json";
      return h_flex().size_full().bg(t.surface).items_center().px(8)
        .child(div().flex_1().truncate().text_size(12).text_color(t.blocked).tooltip(word + " " + path).child(word + " " + path));
    }
    const list = agents() || [];
    if (list.length === 0) {
      return v_flex().size_full().bg(this.tok("surface")).items_center().justify_center()
        .child(div().text_size(13).text_color(this.tok("text_muted")).child(this.rules.words.empty));
    }
    const rooms = planFloor(spaces() || [], list);
    const cols = columnsFor(this.rules, rooms.length);
    const gap = this.rules.room.gap;
    const rows = [];
    for (let i = 0; i < rooms.length; i += cols) {
      const slice = rooms.slice(i, i + cols).map((r) => this.renderRoom(r));
      // Empty slots keep every room the same size (UI rule 6).
      while (slice.length < cols) slice.push(div().flex_1().min_w(0));
      rows.push(h_flex().flex_1().min_h(0).gap(gap).children(slice));
    }
    return v_flex().size_full().bg(this.tok("surface")).p(gap).gap(gap).children(rows);
  }

  renderRoom(room) {
    const r = this.rules;
    const desks = room.desks.map((a, i) => this.renderDesk(a, i + 1));
    return v_flex().flex_1().min_w(0).min_h(0).overflow_hidden().rounded(4)
      .border_1().border_color(this.tok("line")).bg(this.tok("surface_raised"))
      .child(h_flex().h(r.room.bar_px).flex_none().items_center().px(8).border_b_1().border_color(this.tok("line"))
        .child(div().flex_1().min_w(0).truncate().text_size(12).text_color(this.tok("text")).tooltip(room.name).child(room.name)))
      .child(div().relative().flex_1().min_h(0).overflow_hidden()
        .child(this.sprite("floor").absolute().right(0).bottom(0).w(127).h(65).opacity(0.35))
        .child(this.sprite("plant").absolute().left(4).bottom(4).w(58).h(40))
        .child(h_flex().flex_wrap().gap(r.desk.gap).p(8).children(desks)));
  }

  // renderDesk: the desk sprite with its agent, the state mark and the name under it.
  // The state differs by shape (sprite, bubble, check), word and colour (rule 15).
  renderDesk(a, n) {
    const r = this.rules;
    const st = r.states[a.status] || r.states.idle;
    const name = a.tab_name || (a.program && a.program.name) || r.words.no_name;
    const colour = this.tok(st.colour);
    const age = a.status === "blocked" ? fmtAge(r, a.since, Date.now()) : "";
    const word = st.word + (age ? " " + age : "");
    const cell = div().relative().w(r.desk.cell_w).h(r.desk.cell_h).flex_none();
    cell.child(this.sprite("desk").absolute().left(4).top(38).w(DESK_W).h(DESK_H));
    cell.child(this.sprite(st.sprite).absolute().left(16).top(6).w(34).h(53));
    if (st.motion === "working") {
      cell.child(this.sprite("agent_working_2").absolute().left(16).top(6).w(34).h(53).opacity(0)
        .when(this.motion, (el) => el.loop("opacity", { from: 0, to: 1, period: r.motion.working_ms, easing: "linear" })));
      cell.child(this.sprite("monitor_glow").absolute().left(50).top(44).w(20).h(20).opacity(0.3)
        .when(this.motion, (el) => el.loop("opacity", { from: 0.2, to: 0.9, period: r.motion.working_ms, easing: "ease-in-out" })));
    }
    if (st.motion === "blocked") {
      cell.child(this.sprite("bubble").absolute().left(50).top(2).w(24).h(24)
        .when(this.motion, (el) => el.loop("opacity", { from: 0.55, to: 1, period: r.motion.blocked_ms, easing: "ease-in-out" })));
    }
    if (a.status === "done") {
      cell.child(div().absolute().left(52).top(6).w(16).h(16).rounded_full().bg(colour).flex().items_center().justify_center()
        .text_size(11).text_color(this.tok("accent_text")).child(String.fromCharCode(10003)));
    }
    return v_flex().w(r.desk.cell_w).flex_none().tooltip(name + " / " + r.words.desk_hover + " " + n + " / " + word)
      .child(cell)
      .child(div().w(r.desk.cell_w).truncate().text_size(12).text_color(this.tok("text")).child(name))
      .child(div().w(r.desk.cell_w).truncate().text_size(11).text_color(colour).child(word));
  }
}

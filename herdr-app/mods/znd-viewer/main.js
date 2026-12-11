// znd-viewer: shows the text of one file, read only, beside the terminal.
// next-move opens it with pane.split and props.file. It runs no program, writes
// no file and makes no network call. A read is capped at 1 MiB by the host.
import { View, div } from "gpui-kit";
import { v_flex, h_flex } from "gpui-base";
import { appHome, readTextFile, theme, run, props, shared, setShared } from "herdr";

const MAX_LINES = 4000;

// restoreChild: the view to show again when the viewer closes, from znd.view.before. The mod that opened the
// viewer kept the centre view that covered the terminals there; "" means none (Terminals showed already).
function restoreChild(before) {
  const v = String(before || "");
  return ["settings", "burn", "git", "rules", "skills", "machine", "files", "waits", "run", "world"].indexOf(v) >= 0 ? v : "";
}

export default class ZndViewer extends View {
  init(initProps, cx) {
    // The props come from props() (herdr.d.ts), as in next-move and burn.
    const given = props() || initProps || {};
    this.file = given.file || "";
    // props.text is a snippet shown as text, not a file (the Machine panel's fix and stop snippets); props.title names it.
    this.text = typeof given.text === "string" ? given.text : null;
    this.title = given.title || "";
    this.tokens = {};
    this.tokensOk = false;
    this.tokensRead = false;
    this.lines = [];
    this.fhs = {};
    this.fhSeen = {};
    this.fhPool = [];
    this.focus = cx.focus_handle();
    for (let i = 0; i < 48; i++) this.fhPool.push(cx.focus_handle());
    this.note = this.text !== null ? this.title : this.file ? "Loading" : "No file given";
    cx.spawn(async (cx2) => {
      try {
        const tf = await readTextFile(appHome() + "/tokens/znd.json");
        const parsed = tf ? JSON.parse(tf).tokens : null;
        this.tokens = parsed || {};
        this.tokensOk = !!parsed;
      } catch (e) {
        this.tokens = {};
      }
      this.tokensRead = true;
      if (this.text !== null) {
        this.lines = this.text.split("\n").slice(0, MAX_LINES);
        cx2.notify();
        return;
      }
      if (!this.file) {
        cx2.notify();
        return;
      }
      try {
        const text = await readTextFile(this.file);
        if (text == null) {
          this.note = "File not found: " + this.file;
        } else {
          const all = text.split("\n");
          this.lines = all.slice(0, MAX_LINES);
          this.note = all.length > MAX_LINES ? "Showing the first " + MAX_LINES + " lines" : "";
        }
      } catch (e) {
        this.note = "Cannot read the file (over 1 MiB, or not text): " + this.file;
      }
      cx2.notify();
    });
  }

  tok(name) {
    const t = theme();
    const themeName = this.tokens[name];
    return (themeName && t[themeName]) || t.foreground;
  }

  // closeViewer closes the pane, then returns to the view that showed before the viewer opened (run B26,
  // step 8). The kept view is cleared, so a later open from Terminals does not bring it back.
  closeViewer() {
    run("pane.close", {});
    const child = restoreChild(shared("znd.view.before"));
    if (!child) return;
    setShared("znd.view.before", "");
    setShared("znd.view", child);
    // The value "world" is the body child; every other value is a centre child of the cockpit.
    if (child === "world") {
      run("layout.select", { stack: "body", child: "world" });
      return;
    }
    run("layout.select", { stack: "body", child: "cockpit" });
    run("layout.select", { stack: "centre", child: child });
  }

  // fh gives one focus handle per button id. Handles are made in init only, as herdr's
  // gpui-kit.d.ts asks (never in render). A button that stops rendering gives its handle back
  // at the next render. With the pool empty a button shares the mod's own handle.
  fh(id) {
    this.fhSeen[id] = true;
    if (!this.fhs[id]) this.fhs[id] = this.fhPool.pop() || this.focus;
    return this.fhs[id];
  }

  // fhRelease returns the handles of buttons the last render did not draw.
  fhRelease() {
    const seen = this.fhSeen;
    this.fhSeen = {};
    for (const id of Object.keys(this.fhs)) {
      if (seen[id]) continue;
      if (this.fhs[id] !== this.focus) this.fhPool.push(this.fhs[id]);
      delete this.fhs[id];
    }
  }

  // closeButton is the Close button with the five looks of UI rule 19: default,
  // hover, pressed, a 2 px focus ring and off (never off here). c names the
  // colours, so the no-token state can pass theme colours instead of tokens.
  closeButton(c) {
    return div().id("viewer-close").h(24).px(10).flex().items_center().rounded(4).track_focus(this.fh("viewer-close"))
      .bg(c.button).text_color(c.text).text_size(12)
      .hover((s) => s.bg(c.hover))
      .active((s) => s.bg(c.pressed))
      .focus((s) => s.border_2().border_color(c.ring))
      .on_key_down((e, cx) => {
        if (e.keystroke === "enter" || e.keystroke === "space") {
          cx.stop_propagation();
          this.closeViewer();
        }
      })
      .on_click(() => this.closeViewer())
      .child("Close");
  }

  // renderNoTokens: without the token file every tok() is the theme foreground,
  // so the pane would draw text on a background of the same colour. It names the
  // missing file instead, in theme colours by their Herdr names, and keeps a Close
  // button. The viewer has no rules file, so the sentence lives here.
  renderNoTokens() {
    const t = theme();
    const text = "The ZND token file is missing; close and open the viewer again: " + appHome() + "/tokens/znd.json";
    const c = { button: t.solid, text: t.solid_foreground, hover: t.accent, pressed: t.selected, ring: t.foreground };
    return v_flex().id("viewer-root").size_full().p(8).gap(8).bg(t.surface)
      .on_mouse_down("back", () => this.closeViewer())
      .child(h_flex().h(28).items_center().child(this.closeButton(c)))
      .child(div().truncate().text_size(12).text_color(t.blocked).tooltip(text).child(text));
  }

  render(cx) {
    this.rcx = cx;
    this.fhRelease();
    if (!this.tokensOk) {
      if (this.tokensRead) return this.renderNoTokens();
      return v_flex().size_full().bg(theme().surface);
    }
    const c = {
      button: this.tok("button"), text: this.tok("button_text"), hover: this.tok("accent"),
      pressed: this.tok("surface_selected"), ring: this.tok("text"),
    };
    const header = h_flex().h(28).px(8).gap(8).items_center().bg(this.tok("surface_raised"))
      .child(this.closeButton(c))
      .child(div().flex_1().truncate().text_size(12).text_color(this.tok("text_muted")).tooltip(this.file).child(this.file));
    // A long line wraps and its row grows to fit: no fixed height, so no overlap and no cut (Q3, J1).
    const body = this.lines.length
      ? this.lines.map((l, i) => {
          const row = div().id("l" + i).w_full().min_h(18).whitespace_normal().text_size(12).text_color(this.tok("text"));
          return row.child(l === "" ? " " : l);
        })
      : [div().p(10).text_size(13).text_color(this.tok("text_muted")).child(this.note)];
    return v_flex().id("viewer-root").size_full().bg(this.tok("surface"))
      .on_mouse_down("back", () => this.closeViewer())
      .child(header)
      .child(v_flex().flex_1().px(8).overflow_y_scrollbar().children(body))
      .when(this.lines.length > 0 && this.note !== "", (el) =>
        el.child(div().min_h(24).px(8).flex().items_center().text_size(12).text_color(this.tok("text_dim")).child(this.note)));
  }
}

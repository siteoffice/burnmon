// znd-viewer: shows the text of one file, read only, beside the terminal.
// next-move opens it with pane.split and props.file. It runs no program, writes
// no file and makes no network call. A read is capped at 1 MiB by the host.
import { View, div } from "gpui-kit";
import { v_flex, h_flex } from "gpui-base";
import { appHome, readTextFile, theme, run, props } from "herdr";

const MAX_LINES = 4000;

export default class ZndViewer extends View {
  init(initProps, cx) {
    // The props come from props() (herdr.d.ts), as in next-move and burn.
    const given = props() || initProps || {};
    this.file = given.file || "";
    this.tokens = {};
    this.tokensOk = false;
    this.tokensRead = false;
    this.lines = [];
    this.note = this.file ? "Loading" : "No file given";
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

  closeViewer() {
    run("pane.close", {});
  }

  // renderNoTokens: without the token file every tok() is the theme foreground,
  // so the pane would draw text on a background of the same colour. It names the
  // missing file instead, in theme colours by their Herdr names. The viewer has
  // no rules file, so the sentence lives here.
  renderNoTokens() {
    const t = theme();
    const text = "The ZND token file is missing; close and open the viewer again: " + appHome() + "/tokens/znd.json";
    return v_flex().id("viewer-root").size_full().p(8).bg(t.surface)
      .on_mouse_down("back", () => this.closeViewer())
      .child(div().truncate().text_size(12).text_color(t.blocked).tooltip(text).child(text));
  }

  render(cx) {
    if (!this.tokensOk) {
      if (this.tokensRead) return this.renderNoTokens();
      return v_flex().size_full().bg(theme().surface);
    }
    const header = h_flex().h(28).px(8).gap(8).items_center().bg(this.tok("surface_raised"))
      .child(div().id("viewer-close").h(24).px(10).flex().items_center().rounded(4)
        .bg(this.tok("button")).text_color(this.tok("button_text")).text_size(12)
        .hover((s) => s.bg(this.tok("accent")))
        .on_click(() => this.closeViewer())
        .child("Close"))
      .child(div().flex_1().truncate().text_size(12).text_color(this.tok("text_muted")).tooltip(this.file).child(this.file));
    const body = this.lines.length
      ? this.lines.map((l, i) => {
          const row = div().id("l" + i).h(18).text_size(12).text_color(this.tok("text"));
          // A line longer than the pane is cut off; its full text is the hover text (UI rule 12).
          return (l.length > 80 ? row.tooltip(l) : row).child(l === "" ? " " : l);
        })
      : [div().p(10).text_size(13).text_color(this.tok("text_muted")).child(this.note)];
    return v_flex().id("viewer-root").size_full().bg(this.tok("surface"))
      .on_mouse_down("back", () => this.closeViewer())
      .child(header)
      .child(v_flex().flex_1().px(8).overflow_y_scrollbar().children(body))
      .when(this.lines.length > 0 && this.note !== "", (el) =>
        el.child(div().h(24).px(8).flex().items_center().text_size(12).text_color(this.tok("text_dim")).child(this.note)));
  }
}

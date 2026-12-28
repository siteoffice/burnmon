// page_work_test.go loads the app's real page in headless Chrome with made-up
// answers for its bindings: the vendor strip click, a History read that fails,
// and the timed reload. Every file and profile it touches is in a temp folder.

package main

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"burnmon/internal/history"
	"burnmon/internal/pricing"
	"burnmon/internal/report"
	"burnmon/internal/schema"
	"burnmon/internal/store"
	"burnmon/internal/testexec"
	"burnmon/internal/vendorstrip"
)

// pageStubs answers the page's bindings before its own scripts run. bmHistory
// answers with window.__histAnswer and keeps every filter it was asked for.
const pageStubs = `<script>
window.__filters = [];
window.__histAnswer = {totals:{}, rows:[], vendors:['codex'], unattended_runs:[]};
window.bmVendorStrip = function(){ return Promise.resolve({rows:[{agent:'codex', agent_label:'Codex', today:5, week:6, month:7}], total:{agent_label:'Total', today:5, week:6, month:7}}); };
window.bmHistory = function(reqID, filter){ window.__filters.push(filter); window.__bmHistoryResolve(reqID, window.__histAnswer); };
window.bmLive = window.bmForecast = function(){ return new Promise(function(){}); };
window.bmTurn = window.bmSessionInsight = function(){};
function put(v){ document.body.setAttribute('data-result', JSON.stringify(v)); }
function byId(id){ return document.getElementById(id); }
</script>`

// runAppPage builds the app's page, runs script at the end of it in headless
// Chrome and decodes what the script handed to put into out.
func runAppPage(t *testing.T, script string, out any) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("the Chrome page test runs on Windows")
	}
	if os.Getenv("BURNMON_NO_BROWSER") != "" {
		t.Skip("BURNMON_NO_BROWSER is set: a test with a real browser needs a desktop computer")
	}
	chrome := ""
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		p := filepath.Join(os.Getenv(env), "Google", "Chrome", "Application", "chrome.exe")
		if _, err := os.Stat(p); err == nil {
			chrome = p
			break
		}
	}
	if chrome == "" {
		t.Skip("Chrome is not installed")
	}
	// Not t.TempDir: Chrome may hold a profile file for a moment after it exits.
	dir, err := os.MkdirTemp("", "burnmon-chrome-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	t.Setenv("LOCALAPPDATA", t.TempDir())

	page, err := report.Render([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	a := &app{cfgPath: filepath.Join(dir, "burnmon.json"), interval: 15 * time.Minute, wslInterval: 4 * time.Hour}
	page = strings.Replace(a.applyAppChrome(page), "<head>", "<head>"+pageStubs, 1)
	at := strings.LastIndex(page, "</body>")
	page = page[:at] + "<script>" + script + "</script>" + page[at:]

	f := filepath.Join(dir, "page.html")
	if err := os.WriteFile(f, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	u := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(f)}
	dom, err := testexec.CommandContext(ctx, chrome, "--headless=new", "--disable-gpu", "--no-first-run",
		"--disable-background-networking", "--user-data-dir="+filepath.Join(dir, "profile"),
		"--virtual-time-budget=20000", "--dump-dom", u.String()).Output()
	if err != nil {
		t.Fatalf("chrome: %v", err)
	}
	m := regexp.MustCompile(`<body[^>]* data-result="([^"]*)"`).FindSubmatch(dom)
	if m == nil {
		t.Fatal("the page script did not finish")
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(string(m[1]))), out); err != nil {
		t.Fatal(err)
	}
}

// browserSource is browser.go as text: the file is not built on Windows.
func browserSource(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("browser.go")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A click on a number of the vendor strip opens History with that filter.
func TestVendorStripClickOpensHistory(t *testing.T) {
	var got struct {
		Shown          bool
		Period, Vendor string
		Asked          history.Filter
	}
	runAppPage(t, `setTimeout(function(){
  document.querySelector('#t_vendorstrip tbody tr td a').click();
  setTimeout(function(){
    put({shown: !byId('history').classList.contains('hidden'), period: byId('h_period').value,
      vendor: byId('h_vendor').value, asked: window.__filters[window.__filters.length-1] || {}});
  }, 500);
}, 500);`, &got)
	if !got.Shown || got.Period != "day" || got.Vendor != "codex" || got.Asked.Period != "day" || got.Asked.Vendor != "codex" {
		t.Errorf("after the click: %+v, want History by day for codex", got)
	}
}

// History opens on the period of the clicked number: today from today, the week
// from its local Monday, the month from the 1st, each up to today.
func TestVendorStripClickOpensThatPeriod(t *testing.T) {
	var got struct {
		Asked []history.Filter
		Range string
	}
	runAppPage(t, `var r = {asked: []};
function click(period){
  document.querySelector('.tab[data-t="now"]').click();
  document.querySelector('#t_vendorstrip tbody tr td a[data-period="'+period+'"]').click();
}
setTimeout(function(){
  click('day');
  setTimeout(function(){
    r.asked.push(window.__filters[window.__filters.length-1]);
    click('week');
    setTimeout(function(){
      r.asked.push(window.__filters[window.__filters.length-1]);
      click('month');
      setTimeout(function(){
        r.asked.push(window.__filters[window.__filters.length-1]);
        r.range = byId('h_range').value;
        put(r);
      }, 500);
    }, 500);
  }, 500);
}, 500);`, &got)
	now := time.Now()
	today := now.Format("2006-01-02")
	monday := now.AddDate(0, 0, -((int(now.Weekday()) + 6) % 7)).Format("2006-01-02")
	first := now.Format("2006-01") + "-01"
	want := []struct{ period, from string }{{"day", today}, {"week", monday}, {"month", first}}
	if len(got.Asked) != len(want) || got.Range != "custom" {
		t.Fatalf("%+v", got)
	}
	for i, w := range want {
		if a := got.Asked[i]; a.Period != w.period || a.From != w.from || a.To != today {
			t.Errorf("%s asked %+v, want from %s to %s", w.period, a, w.from, today)
		}
	}
}

// History over the period of a vendor strip number has that number as its total.
func TestHistoryTotalEqualsTheVendorStripNumber(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "burnmon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Date(2026, 10, 21, 15, 0, 0, 0, time.Local) // a Wednesday
	var events []schema.Event
	// One event today, one on Monday, one earlier in the month, one in the month before.
	for i, day := range []int{21, 19, 2, -3} {
		read := int64(1)
		events = append(events, schema.Event{
			Vendor: "openai", Agent: "codex", Surface: "cli", SessionID: "s", RequestID: strconv.Itoa(i),
			Model: "m", At: time.Date(2026, 10, day, 12, 0, 0, 0, time.Local),
			Input: 10 << i, Output: 1, CacheRead: &read,
		})
	}
	if err := st.UpsertEvents(events); err != nil {
		t.Fatal(err)
	}
	cfg := pricing.Defaults()
	strip, err := vendorstrip.Build(st, &cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	all, err := st.AllEvents()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		period, from string
		number       int64
	}{
		{"day", "2026-10-21", strip.Total.Today},
		{"week", "2026-10-19", strip.Total.Week},
		{"month", "2026-10-01", strip.Total.Month},
	} {
		got := history.Build(all, &cfg, history.Filter{Period: c.period, From: c.from, To: "2026-10-21"})
		if got.Totals.Tokens != c.number || c.number == 0 {
			t.Errorf("%s: History total %d, the strip says %d", c.period, got.Totals.Tokens, c.number)
		}
	}
}

// A store error reaches the page: one sentence, no totals, chart or table, and
// the next change of a filter tries again.
func TestHistoryErrorReachesThePage(t *testing.T) {
	js, err := historyReplyJS("h7", historyResult{}, errors.New("database is locked"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(js, `__bmHistoryResolve("h7", {"error":"database is locked"})`) {
		t.Errorf("reply for a store error: %s", js)
	}
	if !strings.Contains(browserSource(t), `__bmHistoryResolve(reqID, {error:`) {
		t.Error("the browser bridge does not send a History error to the page")
	}

	var got struct {
		Sentence              string
		ErrorTables, OkTables int
		ErrorTotals           bool
		SentenceAfter         bool
	}
	runAppPage(t, `function tables(){ return Array.prototype.filter.call(document.querySelectorAll('#history table, #history canvas, #h_totals'), function(e){ return e.offsetParent !== null; }).length; }
setTimeout(function(){
  var ok = window.__histAnswer;
  window.__histAnswer = {error:'database is locked'};
  document.querySelector('.tab[data-t="history"]').click();
  setTimeout(function(){
    var r = {sentence: byId('h_empty').classList.contains('hidden') ? '' : byId('h_empty').textContent, errortables: tables()};
    window.__histAnswer = ok;
    byId('h_period').dispatchEvent(new Event('change'));
    setTimeout(function(){
      r.oktables = tables();
      r.sentenceafter = !byId('h_empty').classList.contains('hidden');
      put(r);
    }, 500);
  }, 500);
}, 500);`, &got)
	if !strings.Contains(got.Sentence, "Could not read history") || got.ErrorTables != 0 {
		t.Errorf("on error: sentence %q, %d tables or charts shown", got.Sentence, got.ErrorTables)
	}
	if got.OkTables == 0 || got.SentenceAfter {
		t.Errorf("after the next filter change: %d shown, sentence still there %v", got.OkTables, got.SentenceAfter)
	}
}

// The timed reload waits while the settings dialog or the turn drawer is open, so
// a typed price is still there after the reload time.
func TestTimedReloadWaitsForTheDialog(t *testing.T) {
	var got struct {
		Typed                             string
		Open, AfterCancel, Drawer, Closed int
	}
	runAppPage(t, `var reloads = 0;
window.ccReload = function(){ reloads++; };
var r = {};
setTimeout(function(){
  byId('cc_settings_btn').click();
  byId('cc_s_priceStd').value = '31.5';
  byId('cc_s_priceStd').dispatchEvent(new Event('input', {bubbles:true}));
  window.ccReloadTimed();
  setTimeout(function(){
    r.typed = byId('cc_s_priceStd').value; r.open = reloads;
    byId('cc_s_cancel').click();
    setTimeout(function(){
      r.aftercancel = reloads;
      byId('turn_drawer_overlay').classList.remove('hidden');
      window.ccReloadTimed();
      setTimeout(function(){
        r.drawer = reloads - r.aftercancel;
        byId('turn_drawer_close').click();
        setTimeout(function(){ r.closed = reloads - r.aftercancel; put(r); }, 3000);
      }, 3000);
    }, 3000);
  }, 3000);
}, 500);`, &got)
	if got.Typed != "31.5" || got.Open != 0 || got.AfterCancel != 1 || got.Drawer != 0 || got.Closed != 1 {
		t.Errorf("%+v, want typed 31.5, no reload while open, one after each close", got)
	}
}

// A number of the vendor strip counts every owner and client, so the click on it
// clears an owner or client filter that History still had.
func TestVendorStripClickClearsOwnerAndClient(t *testing.T) {
	var got struct {
		Asked         history.Filter
		Owner, Client string
	}
	runAppPage(t, `window.__histAnswer.owners = ['Alpha']; window.__histAnswer.clients = ['C1'];
function pick(id, v){ byId(id).value = v; byId(id).dispatchEvent(new Event('change')); }
setTimeout(function(){
  document.querySelector('.tab[data-t="history"]').click();
  setTimeout(function(){
    pick('h_owner', 'Alpha'); pick('h_client', 'C1');
    setTimeout(function(){
      document.querySelector('.tab[data-t="now"]').click();
      document.querySelector('#t_vendorstrip tbody tr td a').click();
      setTimeout(function(){
        put({asked: window.__filters[window.__filters.length-1], owner: byId('h_owner').value, client: byId('h_client').value});
      }, 500);
    }, 500);
  }, 500);
}, 500);`, &got)
	if got.Asked.Vendor != "codex" || got.Asked.Owner != "" || got.Asked.Client != "" || got.Owner != "" || got.Client != "" {
		t.Errorf("after the click: %+v, want codex with every owner and client", got)
	}
}

// The vendor list is filled by the first good read. A filter change after a
// failed first read still asks for the vendor that was clicked.
func TestHistoryRetryKeepsTheVendor(t *testing.T) {
	var got struct {
		Asked history.Filter
		Shown string
	}
	runAppPage(t, `setTimeout(function(){
  var ok = window.__histAnswer;
  window.__histAnswer = {error:'database is locked'};
  document.querySelector('#t_vendorstrip tbody tr td a').click();
  setTimeout(function(){
    window.__histAnswer = ok;
    byId('h_range').value = '90';
    byId('h_range').dispatchEvent(new Event('change'));
    setTimeout(function(){ put({asked: window.__filters[window.__filters.length-1], shown: byId('h_vendor').value}); }, 500);
  }, 500);
}, 500);`, &got)
	if got.Asked.Vendor != "codex" || got.Shown != "codex" {
		t.Errorf("on the second try: %+v, want codex asked and shown", got)
	}
}

// Cancel puts the old values back, so a cancelled price is not shown again and
// does not go along with the next Save. A saved value is the new old value.
func TestCancelPutsSettingsBack(t *testing.T) {
	var got struct {
		Before, After, Saved []string
	}
	runAppPage(t, `window.ccSaveSettings = function(){ return Promise.resolve(); };
function values(){ return [byId('cc_s_priceStd').value, byId('cc_s_yourSeat').value, String(byId('cc_s_cloudPull').checked)]; }
function type(){ byId('cc_s_priceStd').value = '31.5'; byId('cc_s_yourSeat').value = 'Premium'; byId('cc_s_cloudPull').checked = true; }
setTimeout(function(){
  var r = {};
  byId('cc_settings_btn').click();
  r.before = values(); type();
  byId('cc_s_cancel').click(); byId('cc_settings_btn').click();
  r.after = values(); type();
  byId('cc_s_save').click();
  setTimeout(function(){
    byId('cc_s_cancel').click(); byId('cc_settings_btn').click();
    r.saved = values(); put(r);
  }, 500);
}, 500);`, &got)
	if strings.Join(got.After, " ") != strings.Join(got.Before, " ") {
		t.Errorf("after Cancel %v, want %v", got.After, got.Before)
	}
	if strings.Join(got.Saved, " ") != "31.5 Premium true" {
		t.Errorf("after Save and Cancel %v, want the saved values", got.Saved)
	}
}

// The tab and the session filter are the same after a reload.
func TestReloadKeepsTabAndSessionFilter(t *testing.T) {
	var got struct {
		Restored, Stashed, Tab string
	}
	runAppPage(t, `setTimeout(function(){
  if(!sessionStorage.getItem('second')){
    sessionStorage.setItem('second', '1');
    document.querySelector('.tab[data-t="sessions"]').click();
    byId('f_q').value = 'invoice';
    byId('f_q').dispatchEvent(new Event('input'));
    window.ccStash();
    var stashed = localStorage.getItem('cc_filter') || '';
    location.reload();
    return;
  }
  put({restored: byId('f_q').value, tab: byId('sessions').classList.contains('hidden') ? '' : 'sessions', stashed: localStorage.getItem('cc_filter') || ''});
}, 500);`, &got)
	if got.Restored != "invoice" || got.Tab != "sessions" || got.Stashed != "" {
		t.Errorf("after the reload: %+v, want the Sessions tab with the search invoice", got)
	}
}

// Only the reloads that a timer starts wait; Refresh now and Save reload at once.
func TestTimedReloadCallers(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	timed := strings.Count(string(src), "window.ccReloadTimed ? ccReloadTimed()")
	now := strings.Count(string(src), "window.ccReload ? ccReload()")
	if timed != 3 || now != 2 {
		t.Errorf("main.go has %d timed and %d direct reloads, want 3 and 2", timed, now)
	}
	if !strings.Contains(browserSource(t), "ccReloadTimed") {
		t.Error("the browser bridge does not wait for a rebuild it did not start")
	}
}

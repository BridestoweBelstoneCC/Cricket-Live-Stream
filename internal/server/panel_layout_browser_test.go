package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"
	"time"
)

// On air's right-hand buttons ran off the page at a laptop's width (2026-12-29): a grid
// column of 1fr grows to its longest label. No page of the panel may be wider than its
// window, on a laptop or a phone.
func TestPanelFitsItsWindow(t *testing.T) {
	chrome := findChrome(t)
	panel := page(t, "control.html")
	const wrap = `<body><pre id="out"></pre><script>
const pages = ['before','onair','after','scoring','cameras','graphics','players','pictures','youtube','setup'];
let left = 4, bad = '';
for (const w of [390, 1024, 1280, 1600]) {
  const f = document.createElement('iframe');
  f.style.cssText = 'border:0;height:800px;width:' + w + 'px';
  f.onload = () => setTimeout(() => {
    const d = f.contentDocument.documentElement;
    for (const p of pages) {
      f.contentWindow.showTab(p);
      if (!f.contentDocument.getElementById('tab-' + p).offsetHeight) bad += p + ' not shown at ' + w + '; ';
      const over = d.scrollWidth - d.clientWidth;
      if (over > 0) {
        const wide = [...f.contentDocument.getElementById('tab-' + p).querySelectorAll('*')]
          .filter(e => e.offsetParent && (e.getBoundingClientRect().right > d.clientWidth ||
              e.getBoundingClientRect().left + e.scrollWidth > d.clientWidth)).pop();
        bad += p + ' at ' + w + ' is ' + over + 'px too wide' +
          (wide ? ' (' + (wide.id || wide.textContent.trim().slice(0, 40)) + ')' : '') + '; ';
      }
    }
    f.contentWindow.showTab('onair');   // the name box was 20px wide, its button took the row
    f.contentDocument.getElementById('potm-pick').hidden = false;
    const box = f.contentDocument.getElementById('potm-name-in').offsetWidth;
    if (box < 150) bad += 'player of the match box is ' + box + 'px wide at ' + w + '; ';
    // A badge for a side with no club ID: today's opposition only, and not the one it has.
    f.contentWindow.renderBadgeQuick({home: {key: '1', id: '1'}, away: {key: '2', id: '2', has: true},
      items: [{file: '2.png', name: 'Rival CC'}, {file: '3.png', name: 'Third CC'}]});
    const picks = [...f.contentDocument.querySelectorAll('#pics-badges-quick select')].map(s => [...s.options].map(o => o.value).join());
    if (picks.join('|') !== ',3') bad += 'badge pickers offer ' + picks.join('|') + ' at ' + w + '; ';
    // The top bar is one row on a laptop with everything on it: two rows push the page down
    // whenever a match (or a practice one) starts (2026-12-30).
    if (w >= 1280) for (const mode of ['on-air', 'practice']) {
      const b = f.contentDocument.body, bar = f.contentDocument.getElementById('topbar');
      b.classList.add(mode);
      f.contentDocument.getElementById('topbar-cams').style.display = 'flex';
      f.contentDocument.getElementById('hb-health-s').textContent = '2 things to look at: no sound';
      f.contentDocument.getElementById('status-line1').textContent = 'Home CC 123-4 (17.3) v Away CC';
      if (bar.offsetHeight > 70) bad += 'top bar is ' + bar.offsetHeight + 'px high at ' + w + ' (' + mode + '); ';
      const line = f.contentDocument.getElementById('status-line1');
      if (line.clientWidth < 150) bad += 'the score has ' + line.clientWidth + 'px at ' + w + ' (' + mode + '); ';
      b.classList.remove(mode);
    }
    if (!--left) document.getElementById('out').textContent = 'RESULT[' + bad + ']';
  }, 500);
  f.src = '/control';
  document.body.appendChild(f);
}
</script></body>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/wrap":
			io.WriteString(w, wrap)
		case "/control":
			io.WriteString(w, panel)
		default:
			if strings.HasPrefix(r.URL.Path, "/fonts/") { // the widths depend on them
				w.Header().Del("Content-Type")
				http.ServeFile(w, r, "../../fonts/"+path.Base(r.URL.Path))
				return
			}
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	out, err, hung := runChrome(chrome, t.TempDir(), 5*time.Second, srv.URL+"/wrap")
	if hung {
		t.Skip("the browser hung")
	}
	_, res, ok := strings.Cut(string(out), `<pre id="out">RESULT[`)
	if !ok {
		t.Fatalf("the pages never loaded: %v", err)
	}
	if res, _, _ = strings.Cut(res, "]"); res != "" {
		t.Error(res)
	}
}

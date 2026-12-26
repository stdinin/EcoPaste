package desktopui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ayangweb/EcoPaste/internal/i18n"
	"github.com/ayangweb/EcoPaste/internal/presentation"
	"github.com/nsgo-dev/nsgo/core"
)

func TestRowRegressionIndependentExpansion(t *testing.T) {
	h := previewSelectionHistory()
	h.items[0].Title = "Alpha\none\ntwo\nthree\nfour\nfive\nsix"
	h.items[1].Title = "Beta\n甲\n乙\n丙\n丁\n戊\n己"
	for _, density := range []int{1, 3, 5} {
		t.Run(fmt.Sprint(density), func(t *testing.T) {
			app := startPanelWithDisplay(t, h, presentation.PanelDisplay{TextMaxLines: density})
			app.WaitFor("id:row-toggle-one", time.Second)
			app.WaitFor("id:row-toggle-two", time.Second)
			height := func(id string) core.Points { return app.Find("id:history-row-content-" + id).Frame.Size.Height }
			a, b := height("one"), height("two")
			for cycle := 0; cycle < 3; cycle++ {
				app.Press("id:row-toggle-one")
				app.WaitFor("text:one\ntwo\nthree\nfour\nfive\nsix", time.Second)
				if height("one") <= a || height("two") != b {
					t.Fatalf("cycle %d: expansion changed another row", cycle)
				}
				app.Press("id:row-toggle-two")
				app.WaitFor("text:甲\n乙\n丙\n丁\n戊\n己", time.Second)
				if height("two") <= b {
					t.Fatal("second row did not expand")
				}
				app.Press("id:row-toggle-one")
				app.Settle()
				if height("one") != a || height("two") <= b {
					t.Fatal("collapse affected the other row")
				}
				app.Press("id:row-toggle-two")
				app.Settle()
				if height("two") != b {
					t.Fatal("second row did not collapse")
				}
			}
		})
	}
}

func TestRowRegressionUnicodeAndRepeatedCopy(t *testing.T) {
	h := previewSelectionHistory()
	h.items[0].Title = "A😀中文 B\n第二行  ​结束"
	h.items[1].Title = "other row"
	app := startPanel(t, Model{History: h})
	app.WaitFor("text:A😀中文 B", time.Second)
	// Selection offsets are UTF-16: the emoji occupies two code units.
	app.SelectTextRange("id:row-area-one", "text:A😀中文 B", 1, "text:A😀中文 B", 5)
	app.WaitFor("id:row-copy-one", time.Second)
	app.Press("id:row-copy-one")
	waitForCopyResult(t, h, func() bool { return h.copyTextCall == 1 && h.copiedText == "😀中文" })
	app.SelectTextRange("id:row-area-two", "text:other row", 0, "text:other row", 5)
	app.WaitFor("id:row-copy-two", time.Second)
	if app.Exists("id:row-copy-one") {
		t.Fatal("previous card still has the copy button")
	}
	app.Key("mod+c")
	waitForCopyResult(t, h, func() bool { return h.copyTextCall == 2 && h.copiedText == "other" })
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.copyCalls != 0 || h.pasteCalls != 0 {
		t.Fatal("selection caused whole-entry action")
	}
}

func TestRowRegressionCopyFailureAndRetry(t *testing.T) {
	h := previewSelectionHistory()
	h.copyTextErr = errors.New("clipboard unavailable")
	app := startPanel(t, Model{History: h})
	app.WaitFor("text:Preview clip", time.Second)
	app.SelectTextRange("id:row-area-one", "text:Preview clip", 0, "text:Preview clip", 7)
	app.Press("id:row-copy-one")
	app.WaitFor("text:"+i18n.T(i18n.NoticeCopyFailed)+" >> nth=0", time.Second)
	h.mu.Lock()
	h.copyTextErr = nil
	h.mu.Unlock()
	app.SelectTextRange("id:row-area-one", "text:Preview clip", 0, "text:Preview clip", 7)
	app.Key("mod+c")
	app.WaitFor("text:"+i18n.T(i18n.NoticeCopied)+" >> nth=0", time.Second)
	waitForCopyResult(t, h, func() bool { return h.copyTextCall == 2 && h.copiedText == "Preview" })
}

func TestRowRegressionSelectionCancelsAfterRecycle(t *testing.T) {
	h := &fakeHistory{}
	for i := 0; i < 80; i++ {
		h.items = append(h.items, presentation.HistoryItem{ID: fmt.Sprint(i), Kind: "text", Title: fmt.Sprintf("Record %02d", i)})
	}
	app := startPanel(t, Model{History: h})
	app.WaitFor("text:Record 00", time.Second)
	app.SelectTextRange("id:row-area-0", "text:Record 00", 0, "text:Record 00", 6)
	app.WaitFor("id:row-copy-0", time.Second)
	app.Scroll("id:history-list", 50000)
	app.WaitFor("text:Record 79", time.Second)
	if app.Exists("id:row-copy-0") {
		t.Fatal("stale selection visible after recycle")
	}
	app.Press("text:Record 79")
	app.Key("mod+c")
	waitForCopyResult(t, h, func() bool { return h.copyCalls == 1 && h.copiedID == "79" })
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.copyTextCall != 0 {
		t.Fatal("stale fragment copied")
	}
}

func TestRowRegressionContentKindAndLongText(t *testing.T) {
	h := previewSelectionHistory()
	h.items[0].Title = strings.Repeat("中文😀 abc ", 50)
	h.items[1].Kind = "files"
	h.items[1].Files = []presentation.HistoryFile{{Name: "file.txt"}}
	app := startPanel(t, Model{History: h})
	app.WaitFor("id:row-toggle-one", time.Second)
	if app.Exists("id:row-toggle-two") || app.Exists("id:row-area-two") {
		t.Fatal("file row received text controls")
	}
	app.Press("id:row-toggle-one")
	app.Settle()
	app.Press("id:row-toggle-one")
	app.Settle()
}

func TestRowRegressionKeyboardNavigationClearsSelection(t *testing.T) {
	h := previewSelectionHistory()
	app := startPanel(t, Model{History: h})
	app.WaitFor("text:Preview clip", time.Second)
	app.SelectTextRange("id:row-area-one", "text:Preview clip", 0, "text:Preview clip", 7)
	app.WaitFor("id:row-copy-one", time.Second)
	app.Key("down")
	app.Settle()
	if app.Exists("id:row-copy-one") {
		t.Fatal("old selection remained after keyboard navigation")
	}
	app.Key("mod+c")
	waitForCopyResult(t, h, func() bool { return h.copyCalls == 1 && h.copiedID == "two" })
}

func TestRowRegressionPreviewAndReopenClearSelection(t *testing.T) {
	h := previewSelectionHistory()
	app := startPanel(t, Model{History: h})
	app.WaitFor("text:Preview clip", time.Second)
	selectFragment := func() {
		app.SelectTextRange("id:row-area-one", "text:Preview clip", 0, "text:Preview clip", 7)
		app.WaitFor("id:row-copy-one", time.Second)
	}
	selectFragment()
	app.Key("space")
	app.WaitFor("id:history-preview", time.Second)
	app.Key("escape")
	app.WaitForGone("id:history-preview", time.Second)
	if app.Exists("id:row-copy-one") {
		t.Fatal("old card selection restored after preview")
	}
	selectFragment()
	app.SetEnvironment(panelTestEnv(core.LifecycleInactive))
	app.SetEnvironment(panelTestEnv(core.LifecycleActive))
	app.WaitFor("text:Preview clip", time.Second)
	if app.Exists("id:row-copy-one") {
		t.Fatal("old card selection restored after reopen")
	}
}

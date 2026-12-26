package desktopui

import (
	"strings"
	"testing"
	"time"

	"github.com/ayangweb/EcoPaste/internal/i18n"
	"github.com/ayangweb/EcoPaste/internal/presentation"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func startPanelWithDisplay(t *testing.T, history *fakeHistory, display presentation.PanelDisplay) *nsgotest.App {
	t.Helper()
	history.panelOptions = presentation.HistoryPanelOptions{Display: display}
	return startPanel(t, Model{History: history})
}

func TestPanelRowTextDensityAndFileLimit(t *testing.T) {
	t.Run("single line density hides the preview", func(t *testing.T) {
		history := &fakeHistory{items: []presentation.HistoryItem{{
			ID: "one", Kind: "text", Title: "Headline\nPreview body", CreatedAt: time.Now(),
		}}}
		app := startPanelWithDisplay(t, history, presentation.PanelDisplay{
			TextMaxLines: 1, ImageMaxHeight: 64, FileMaxCount: 3, ShowOriginal: true,
		})
		app.WaitFor("text:Headline", 2*time.Second)
		if app.Exists("text:Preview body") {
			t.Fatal("preview rendered with TextMaxLines 1")
		}
	})

	t.Run("standard density shows the preview below the title", func(t *testing.T) {
		history := &fakeHistory{items: []presentation.HistoryItem{{
			ID: "one", Kind: "text", Title: "Headline\nPreview body", CreatedAt: time.Now(),
		}}}
		app := startPanelWithDisplay(t, history, presentation.PanelDisplay{
			TextMaxLines: 3, ImageMaxHeight: 64, FileMaxCount: 3, ShowOriginal: true,
		})
		title := app.WaitFor("text:Headline", 2*time.Second)
		preview := app.WaitFor("text:Preview body", 2*time.Second)
		if preview.Frame.Origin.Y <= title.Frame.Origin.Y {
			t.Fatalf("preview y = %v, want below title y = %v", preview.Frame.Origin.Y, title.Frame.Origin.Y)
		}
	})

	t.Run("files stop at the density file limit", func(t *testing.T) {
		history := &fakeHistory{items: []presentation.HistoryItem{{
			ID: "files", Kind: "files", Title: "a · b · c · d", CreatedAt: time.Now(),
			Files: []presentation.HistoryFile{
				{Name: "a.txt"}, {Name: "b.txt"}, {Name: "c.txt"}, {Name: "d.txt"},
			},
		}}}
		app := startPanelWithDisplay(t, history, presentation.PanelDisplay{
			TextMaxLines: 3, ImageMaxHeight: 64, FileMaxCount: 2, ShowOriginal: true,
		})
		app.WaitFor("text:a.txt", 2*time.Second)
		app.WaitFor("text:b.txt", 2*time.Second)
		if app.Exists("text:c.txt") || app.Exists("text:d.txt") {
			t.Fatal("file rows exceeded FileMaxCount")
		}
	})
}

func TestPanelRowDensityRefreshesWhileOpen(t *testing.T) {
	history := &fakeHistory{
		items: []presentation.HistoryItem{{
			ID: "one", Kind: "text", Title: "Headline\nPreview body", CreatedAt: time.Now(),
		}},
		updates: make(chan struct{}, 1),
	}
	history.panelOptions = presentation.HistoryPanelOptions{Display: presentation.PanelDisplay{
		TextMaxLines: 3, ImageMaxHeight: 64, FileMaxCount: 3, ShowOriginal: true,
	}}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return ClipboardPanel(Model{History: history})(cx)
	}, nsgotest.Idiom(core.IdiomDesktop), nsgotest.Size(420, 612))
	app.WaitFor("text:Preview body", 2*time.Second)

	history.mu.Lock()
	history.panelOptions = presentation.HistoryPanelOptions{Display: presentation.PanelDisplay{
		TextMaxLines: 1, ImageMaxHeight: 40, FileMaxCount: 2, ShowOriginal: true,
	}}
	history.mu.Unlock()
	history.updates <- struct{}{}
	app.WaitUntil(2*time.Second, func() bool { return !app.Exists("text:Preview body") })
	if !app.Exists("text:Headline") {
		t.Fatal("title disappeared after density update")
	}
	app.WaitUntil(2*time.Second, func() bool {
		return app.Find("id:history-row-one").Frame.Size.Height <= 50
	})
}

func TestPanelRowNoteHoverRevealsOriginal(t *testing.T) {
	noteLabel := i18n.T(i18n.NoteDetailPrefix) + "my note"
	history := &fakeHistory{items: []presentation.HistoryItem{{
		ID: "one", Kind: "text", Title: "Headline\nPreview body", Note: "my note", CreatedAt: time.Now(),
	}}}
	app := startPanelWithDisplay(t, history, presentation.PanelDisplay{
		TextMaxLines: 3, ImageMaxHeight: 64, FileMaxCount: 3, ShowOriginal: true,
	})
	app.WaitFor("text:"+noteLabel, 2*time.Second)
	if app.Exists("text:Headline") || app.Exists("text:Preview body") {
		t.Fatal("original content rendered before hover")
	}
	app.Hover("text:" + noteLabel)
	app.WaitFor("text:Headline", 2*time.Second)
	app.WaitFor("text:Preview body", 2*time.Second)
	if app.Exists("text:" + noteLabel) {
		t.Fatal("note stayed visible while hovering")
	}
	app.Hover("id:history-search")
	app.WaitFor("text:"+noteLabel, 2*time.Second)
	if app.Exists("text:Headline") {
		t.Fatal("original content stayed visible after hover ended")
	}
}

func TestPanelRowNoteStaysWhenShowOriginalDisabled(t *testing.T) {
	noteLabel := i18n.T(i18n.NoteDetailPrefix) + "my note"
	history := &fakeHistory{items: []presentation.HistoryItem{{
		ID: "one", Kind: "text", Title: "Original headline", Note: "my note", CreatedAt: time.Now(),
	}}}
	app := startPanelWithDisplay(t, history, presentation.PanelDisplay{
		TextMaxLines: 3, ImageMaxHeight: 64, FileMaxCount: 3, ShowOriginal: false,
	})
	app.WaitFor("text:"+noteLabel, 2*time.Second)
	app.Hover("text:" + noteLabel)
	app.Settle()
	if app.Exists("text:Original headline") {
		t.Fatal("original content rendered while ShowOriginal is disabled")
	}
	if !app.Exists("text:" + noteLabel) {
		t.Fatal("note disappeared while ShowOriginal is disabled")
	}
}

func TestPanelRowImageFitsDensityHeight(t *testing.T) {
	path := writePanelImage(t)
	history := &fakeHistory{items: []presentation.HistoryItem{{
		ID: "pic", Kind: "image", Title: "1200 × 1200", ImagePath: path,
		ImageWidth: 1200, ImageHeight: 1200,
	}}}
	app := startPanelWithDisplay(t, history, presentation.PanelDisplay{
		TextMaxLines: 3, ImageMaxHeight: 64, FileMaxCount: 3, ShowOriginal: true,
	})
	image := app.WaitFor("id:history-row-image-pic", 2*time.Second)
	if image.Frame.Size.Height > 64.5 || image.Frame.Size.Width > 64.5 {
		t.Fatalf("image frame = %v, want fit within 64pt height", image.Frame.Size)
	}
	if app.Exists("text:1200 × 1200") {
		t.Fatal("image row kept the title line above the picture")
	}
	if !app.Exists("text:Image") {
		t.Fatal("detail metadata line missing from image row")
	}
}

func writePanelImage(t *testing.T) string {
	t.Helper()
	return writePanelFileIcon(t)
}

func TestRowExpandOnlyClippedText(t *testing.T) {
	h := previewSelectionHistory()
	h.items[0].Title = "标题\n第一行\n第二行\n第三行"
	app := startPanelWithDisplay(t, h, presentation.PanelDisplay{TextMaxLines: 1})
	app.WaitFor("id:row-toggle-one", 2*time.Second)
	if app.Exists("id:row-toggle-two") {
		t.Fatal("toggle on short text")
	}
	app.Press("id:row-toggle-one")
	app.WaitFor("text:第一行\n第二行\n第三行", time.Second)
	app.Press("id:row-toggle-one")
	app.Settle()
	if app.Exists("text:第一行\n第二行\n第三行") {
		t.Fatal("still expanded")
	}
}

func TestRowWrappedExpand(t *testing.T) {
	h := previewSelectionHistory()
	h.items[0].Title = strings.Repeat("中文 abc ", 50)
	app := startPanelWithDisplay(t, h, presentation.PanelDisplay{TextMaxLines: 2})
	app.WaitFor("id:row-toggle-one", time.Second)
	y := func() core.Points { return app.Find("id:history-row-content-one").Frame.Size.Height }
	before := y()
	app.Press("id:row-toggle-one")
	app.Settle()
	if y() <= before {
		t.Fatal("long line still clipped")
	}
}

func TestRowSelectionCopy(t *testing.T) {
	for _, via := range []string{"button", "shortcut", "native"} {
		t.Run(via, func(t *testing.T) {
			h := previewSelectionHistory()
			h.items[0].Title = "标题一\n第二行文本"
			var copyAt func(float64, float64) bool
			app := startPanel(t, Model{History: h, BindFragmentCopy: func(f func(float64, float64) bool) { copyAt = f }})
			app.WaitFor("text:第二行文本", 2*time.Second)
			app.SelectTextRange("id:row-area-one", "text:标题一", 1, "text:第二行文本", 3)
			b := app.WaitFor("id:row-copy-one", time.Second).WindowFrame()
			if app.Exists("id:row-copy-two") {
				t.Fatal("selection leaked")
			}
			switch via {
			case "button":
				app.Press("id:row-copy-one")
			case "shortcut":
				app.Key("mod+c")
			case "native":
				if copyAt(0, 0) || !copyAt(float64(b.Origin.X+10), float64(b.Origin.Y+10)) {
					t.Fatalf("bad native hit %v", b)
				}
			}
			waitForCopyResult(t, h, func() bool { return h.copyTextCall == 1 })
			h.mu.Lock()
			got, whole := h.copiedText, h.copyCalls
			h.mu.Unlock()
			if got != "题一\n第二行" || whole != 0 {
				t.Fatalf("copied %q, whole=%d", got, whole)
			}
			app.WaitFor("text:"+i18n.T(i18n.NoticeCopied)+" >> nth=0", time.Second)
			app.SelectTextRange("id:row-area-one", "text:标题一", 0, "text:标题一", 0)
			app.Settle()
			if app.Exists("id:row-copy-one") {
				t.Fatal("button left after deselection")
			}
		})
	}
}

func TestRowExpandExplicitLineBreaks(t *testing.T) {
	h := previewSelectionHistory()
	h.items[0].Title = "标题\n第一行\n第二行\n第三行"
	app := startPanelWithDisplay(t, h, presentation.PanelDisplay{TextMaxLines: 3})
	app.WaitFor("text:第一行\n第二行", time.Second)
	app.Press("id:row-toggle-one")
	app.WaitFor("text:第一行\n第二行\n第三行", time.Second)
	app.Press("id:row-toggle-one")
	app.WaitFor("text:第一行\n第二行", time.Second)
}

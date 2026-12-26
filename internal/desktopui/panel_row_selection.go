package desktopui

import (
	"github.com/ayangweb/EcoPaste/internal/i18n"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

type rowSelection struct {
	text   string
	top    core.Points
	button *core.Ref
}

func (s *panelState) clearRowSelection() {
	if s.rowSelection.Get().text != "" {
		s.rowSelection.Set(rowSelection{})
		s.scope.ClearTextSelection()
	}
}

func (s *panelState) copyRowSelection() bool {
	sel := s.rowSelection.Get()
	if sel.text == "" || s.previewOpen.Get() || s.model.ReadOnly {
		return false
	}
	s.copyText(sel.text)
	return true
}

// Windows clears a selectable area's native highlight on presses outside it.
// Consume only presses on the live fragment button, before that default.
func (s *panelState) copyFragmentAt(x, y float64) bool {
	sel := s.rowSelection.Get()
	if sel.button == nil || s.shortcutBlocked() {
		return false
	}
	_, hit := sel.button.HitTest(core.Point{X: core.Points(x), Y: core.Points(y)})
	return hit && s.copyRowSelection()
}

func selectableRowBody(cx *core.Scope, s *panelState, id string, body core.Node) core.Node {
	button := new(core.Ref)
	var down core.Point
	clear := func() {
		if s.rowSelection.Get().button == button {
			s.rowSelection.Set(rowSelection{})
		}
	}
	cx.Cleanup(clear)
	return core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Position: core.Relative},
		Children: []core.Node{
			core.View{TestID: "row-area-" + id, Selectable: true,
				OnMouseDown: func(e core.MouseButtonEvent) { down = e.PagePosition },
				OnMouseUp: func(e core.MouseButtonEvent) {
					// Native word selection consumes a double click before the span's press.
					if e.Button != core.MouseButtonLeft || e.Clicks != 2 || s.rowSelection.Get().button != button ||
						s.model.History == nil || !s.model.History.PanelOptions().Behavior.DoubleClick {
						return
					}
					dx, dy := down.X-e.PagePosition.X, down.Y-e.PagePosition.Y
					if dx*dx+dy*dy <= 16 {
						s.clearRowSelection()
						s.clickRow(id, 2)
					}
				},
				OnTextSelection: func(sel core.TextSelection) {
					if sel.Text == "" {
						clear()
						return
					}
					top := sel.FocusBounds.Origin.Y
					if sel.FocusBounds.Size.Height == 0 {
						top = sel.Bounds.Origin.Y
					}
					s.cancelPendingClick()
					s.searchRef.Blur()
					s.rowSelection.Set(rowSelection{text: sel.Text, top: max(0, top), button: button})
				}, Children: []core.Node{body}},
			core.Dynamic(func(cx *core.Scope) core.Node {
				selected := s.rowSelection.Get()
				if selected.button != button {
					return core.View{Style: core.Style{Position: core.Absolute}}
				}
				// Float in the source-icon gutter, never over the selected glyphs.
				handled := false
				return core.View{Ref: button,
					OnMouseDown: func(e core.MouseButtonEvent) {
						if e.Button == core.MouseButtonLeft && s.rowSelection.Get().button == button {
							handled = s.copyRowSelection()
						}
					},
					Style: core.Style{Position: core.Absolute, Left: core.Pt(-38), Top: core.Pt(selected.top), CornerRadius: 6, Background: ui.ColorsOf(cx).Now().Background},
					Children: []core.Node{panelIconButton(cx, iconButtonSpec{icon: iconCopy, label: func() string { return i18n.T(i18n.MenuCopy) }, size: 24, testID: "row-copy-" + id, onPress: func() {
						if !handled && s.rowSelection.Get().button == button {
							s.copyRowSelection()
						}
					}})}}
			}),
		}}
}

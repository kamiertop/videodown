package components

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// codeBlockCopiedFor is how long the copy button shows its check.
const codeBlockCopiedFor = 2 * time.Second

// CodeBlockOptions configure a CodeBlock.
type CodeBlockOptions struct {
	// Language labels the block; it does not pick highlighting.
	Language    string
	LineNumbers bool
	// Wrap and Collapsed set the toggles' first state.
	Wrap, Collapsed bool
}

// CodeBlock shows code with a language label, copy, collapse and wrap toggles.
func CodeBlock(code string, opts CodeBlockOptions) ui.Element {
	c := ui.Current()
	wrap, collapsed, copied := ui.NewSignal(opts.Wrap), ui.NewSignal(opts.Collapsed), ui.NewSignal(false)
	var cancelCopy func()
	ui.OnCleanup(func() {
		if cancelCopy != nil {
			cancelCopy()
		}
	})
	lines := strings.Split(strings.TrimSuffix(code, "\n"), "\n")
	root := ui.Column().Style(tokens.PanelSurface, s.Overflow(s.Clip), s.MinWidth(0))
	root.Children(func() {
		buttonOptions := IconButtonOptions{Compact: true}
		ui.Row().Style(s.Padding(0, 8, 0, 12), s.Gap(8), s.Background(s.Palette.SurfaceHover)).Children(func() {
			lang := opts.Language
			if lang == "" {
				lang = "文本"
			}
			ui.Text(lang).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1))
			ui.DynamicOn(wrap.Get, func(wrapped bool) {
				name := "自动换行"
				if wrapped {
					name = "取消自动换行"
				}
				IconButton(icons.Must("text-align-justify"), name, buttonOptions).OnClick(func() { wrap.Set(!wrapped) })
			})
			ui.DynamicOn(copied.Get, func(done bool) {
				icon, name := "copy", "复制代码"
				if done {
					icon, name = "check", "已复制"
				}
				IconButton(icons.Must(icon), name, buttonOptions).OnClick(func() {
					c.WriteClipboard(code)
					copied.Set(true)
					if cancelCopy != nil {
						cancelCopy()
					}
					cancelCopy = c.After(codeBlockCopiedFor, func() { copied.Set(false) })
				})
			})
			ui.DynamicOn(collapsed.Get, func(closed bool) {
				icon, name := "chevron-up", "折叠"
				if closed {
					icon, name = "chevron-down", fmt.Sprintf("展开 %d 行", len(lines))
				}
				IconButton(icons.Must(icon), name, buttonOptions).OnClick(func() { collapsed.Set(!closed) })
			})
		})
		ui.Show(func() bool { return !collapsed.Get() }, func() {
			ui.DynamicOn(wrap.Get, func(wrapped bool) {
				var body ui.Element
				if wrapped {
					body = ui.Column().Style(s.MinWidth(0))
				} else {
					body = ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Align(s.Start))
				}
				body.Style(s.Padding(8, 12), s.Font(tokens.MonoFont), s.FontSize(13)).Children(func() {
					for _, line := range lines {
						ui.Text(line).Style(s.MinWidth(0))
					}
				})
			})
		})
	})

	return root
}

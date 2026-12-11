package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// DialogOptions configure a Dialog.
type DialogOptions struct {
	Title       string
	Description string
	// KeepOnBackdrop ignores clicks on the backdrop.
	KeepOnBackdrop bool
	// KeepOnEscape ignores Escape.
	KeepOnEscape bool
	// HideClose removes the close button from the header.
	HideClose bool
}

// Dialog shows a modal while open is true.
func Dialog(open *ui.Signal[bool], opts DialogOptions, content func()) {
	c := ui.Current()
	viewport := c.Size()
	// Modal marks the overlay itself; dismissing the dialog must remove that layer.
	ui.Show(open, func() {
		ui.Overlay(func() {
			const inset = 20
			layer := ui.Column().Modal().Style(s.Position(s.Absolute), s.Left(0), s.Top(0),
				s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(inset))
			if !opts.KeepOnEscape {
				layer.OverlayShortcut(0, ui.KeyEscape, func() { open.Set(false) })
			}
			layer.Children(func() {
				shade := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0),
					s.Right(0), s.Bottom(0), s.Background(s.RGBA(0, 0, 0, .18)))
				if !opts.KeepOnBackdrop {
					shade.OnClick(func() { open.Set(false) })
				}
				ui.Column().Role(ui.RoleDialog).Label(opts.Title).Style(
					s.Background(s.Palette.Background), s.TextColor(s.Palette.Text),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(tokens.SpaceMedium),
					s.Dynamic(func() s.Attr {
						t := c.Theme()
						size := viewport.Get()

						return s.Of(s.Width(t.Space(110)), s.MaxWidth(max(0, size.Width-2*inset)),
							s.MaxHeight(max(0, size.Height-2*inset)), s.Padding(t.Space(5)),
							s.Radius(t.Radius*2), s.Shadow(s.BoxShadow{Y: t.Space(2), Blur: t.Space(6), Color: s.RGBA(0, 0, 0, .12)}))
					}),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(tokens.SpaceSmall)).Children(func() {
						ui.Text(opts.Title).Style(tokens.FlexFillX, s.SingleLine(true),
							s.FontWeight(s.Weight(tokens.WeightSemibold)),
							s.FontSize(tokens.Font(tokens.FontHeading)))
						if !opts.HideClose {
							IconButton(icons.Must("x"), "关闭对话框", IconButtonOptions{}).OnClick(func() { open.Set(false) })
						}
					})
					if opts.Description != "" {
						ui.Text(opts.Description).Style(s.Width(s.Fill), s.TextColor(s.Palette.TextMuted))
					}
					if content != nil {
						content()
					}
				})
			})
		})
	})
}

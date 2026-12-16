package bilibili

import (
	"fmt"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/navigation"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// selection is a video card's picked state. Cards bind to it and toolbars
// count through it, so one click updates the card and its counters with no
// rebuild.
func (s *State) selection(key string) *ui.Signal[bool] {
	if s.selected[key] == nil {
		s.selected[key] = ui.NewSignal(false)
	}

	return s.selected[key]
}

// isSelected reads a card's state without making one for a key never shown.
func (s *State) isSelected(key string) bool {
	return pickedValue(s.selected, key)
}

// pickedValue reads a selection set without making an entry for a key never shown.
func pickedValue(picked map[string]*ui.Signal[bool], key string) bool {
	if signal := picked[key]; signal != nil {
		return signal.Get()
	}

	return false
}

// resetSelection unpicks every card, so views still bound to them update at
// once, and starts a fresh set for the next listing.
func resetSelection(picked map[string]*ui.Signal[bool]) map[string]*ui.Signal[bool] {
	for _, signal := range picked {
		signal.Set(false)
	}

	return make(map[string]*ui.Signal[bool])
}

func matches(title, query string) bool { //nolint:unused // selectLibrary 的匹配辅助，随之保留
	return strings.Contains(strings.ToLower(title), strings.ToLower(strings.TrimSpace(query)))
}

func (s *State) columns(sidebar bool) int {
	c := ui.Current()
	width := c.Size().Get().Width
	width -= 140
	if sidebar {
		width -= 176
	}

	return max(1, min(5, int(width/230)))
}

// Callers retain the typed API records; these arguments only describe the card.
func (s *State) mediaCard(bvid, title, cover, author, length string, play, danmaku, published int) {
	s.mediaCardWithAuthor(bvid, title, cover, author, length, play, danmaku, published, 0, nil)
}

// The card selects a video, while the author name is a separate navigation target.
func (s *State) mediaCardWithAuthor(bvid, title, cover, author, length string, play, danmaku, published int, authorID uint64, navigate func(string)) {
	s.mediaCardWithSelection(bvid, title, cover, author, length, play, danmaku, published, authorID, navigate, s.selection(bvid))
}

func (s *State) mediaCardWithSelection(bvid, title, cover, author, length string, play, danmaku, published int, authorID uint64, navigate func(string), selection *ui.Signal[bool]) {
	valid := strings.HasPrefix(bvid, "BV")
	linkedAuthor := authorID > 0 && strings.TrimSpace(author) != "" && navigate != nil
	// Read the signal first: a card that cannot be picked still follows it, so
	// the watch below never depends on nothing.
	picked := func() bool { return selection.Get() && valid }
	frameColor := mygostyle.Palette.Border.Alpha(.7)
	card := ui.ButtonBase().Label("选择视频：" + title).Style(tokens.MediaCard).Disabled(!valid && !linkedAuthor)
	if valid {
		card.Style(mygostyle.Cursor(mygostyle.CursorPointer))
	}

	card.Children(func() {
		s.mediaThumbnail(cover, length, play, danmaku)
		ui.Column().Style(tokens.FullWidth, mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			ui.Text(title).TooltipTruncated().TooltipFollowsPointer().Style(tokens.MediaTitle, mygostyle.MinHeight(tokens.MediaTitleHeight))
			ui.Row().Style(tokens.FullWidth, mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
				if linkedAuthor {
					ui.Row().Style(tokens.FlexFillX).Children(func() {
						link := ui.ButtonBase().Key("author-link").Label("进入 UP 主主页：" + author).
							Style(tokens.MediaAuthorLink)
						link.Style(mygostyle.FocusVisible(mygostyle.TextColor(mygostyle.Palette.Accent)))
						link.Children(func() { ui.Text(author).Style(mygostyle.SingleLine(true)) }).
							OnClick(func() { navigate(navigation.BilibiliAuthorPath(authorID)) })
					})
				} else {
					ui.Text(author).Style(tokens.FlexFillX, mygostyle.SingleLine(true), mygostyle.TextColor(mygostyle.Palette.TextMuted))
				}
				if published > 0 {
					ui.Text(time.Unix(int64(published), 0).Format(time.DateOnly)).
						Style(mygostyle.NoShrink(true), mygostyle.SingleLine(true), mygostyle.TextColor(mygostyle.Palette.TextMuted))
				}
			})
		})
	})
	card.Style(
		mygostyle.When(picked, mygostyle.Background(mygostyle.Palette.Selection), mygostyle.Shadow(mygostyle.BoxShadow{Y: 2, Blur: 10, Color: mygostyle.Palette.Accent.Alpha(.2)})),
		mygostyle.When(func() bool { return !picked() }, mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover)), mygostyle.FocusVisible(mygostyle.Background(mygostyle.Palette.SurfaceHover))),
	)
	// The outline is drawn, so it follows the signal by repainting.
	ui.Watch(picked, func(_, _ bool) { card.Repaint() })
	mediaOutline(card, func() mygostyle.Color {
		if selection.Peek() {
			return mygostyle.Palette.Accent
		}

		return frameColor
	}, tokens.RadiusMedia, tokens.BorderEmphasis).
		OnClick(func() {
			if valid {
				selection.Update(func(v bool) bool { return !v })
			}
		})
}

func duration(seconds int) string {
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func (s *State) stagingNotice() {
	if s.stage.notice != "" {
		caption(s.stage.notice)
	}
}

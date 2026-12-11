package douyin

import (
	"net/url"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/douyin/model"
	"github.com/kamiertop/videodown/internal/gui/assets"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func (s *State) videoCard(v model.AwemeItem, navigate func(string)) {
	card := ui.ButtonBase().Label("选择抖音作品：" + title(v)).Style(tokens.MediaCard).FocusRing(true)

	card.Children(func() {
		ui.Box().Label("抖音作品封面").Style(mygostyle.Width(mygostyle.Fill), mygostyle.AspectRatio(tokens.DouyinMediaAspectRatio), mygostyle.NoShrink(true), mygostyle.Overflow(mygostyle.Clip)).Children(func() {
			s.imageWithAspect(cover(v), 0, 0, false, tokens.RadiusMedia, tokens.DouyinMediaAspectRatio)
			if v.IsTop != 0 {
				ui.Text("置顶").Style(mygostyle.Position(mygostyle.Absolute), mygostyle.InsetStart(tokens.SpaceSmall), mygostyle.Top(tokens.SpaceSmall), mygostyle.Padding(3, 6), mygostyle.Radius(tokens.RadiusChrome), mygostyle.Background(mygostyle.Palette.Selection), mygostyle.TextColor(mygostyle.Palette.Accent), mygostyle.FontSize(tokens.Font(tokens.FontMeta)))
			}
			livePhoto := v.IsLivePhoto != 0 || v.IsSliedes
			for _, image := range v.Images {
				if image.ClipType == 5 || image.LivePhotoType != 0 || first(image.Video.PlayAddr.UrlList) != "" {
					livePhoto = true
					break
				}
			}
			if livePhoto || len(v.Images) > 0 {
				icon, label := assets.DouyinImage, "图文"
				if livePhoto {
					icon, label = assets.DouyinLivePhoto, "动图"
				}
				ui.Box().Label(label).
					Style(mygostyle.Position(mygostyle.Absolute), mygostyle.InsetEnd(tokens.SpaceSmall), mygostyle.Top(tokens.SpaceSmall), mygostyle.Width(tokens.DouyinMediaBadgeSize), mygostyle.Height(tokens.DouyinMediaBadgeSize), mygostyle.Radius(tokens.RadiusControl), mygostyle.Background(mygostyle.RGB(0, 0, 0).Alpha(.55)), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.RGB(255, 255, 255).Alpha(.2)), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).
					Children(func() {
						ui.Icon(icon).Style(mygostyle.Width(tokens.DouyinMediaBadgeIconSize), mygostyle.Height(tokens.DouyinMediaBadgeIconSize), mygostyle.TextColor(mygostyle.RGB(255, 255, 255)))
					})
			} else {
				ui.Text(duration(videoDuration(v))).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.InsetEnd(tokens.SpaceSmall), mygostyle.Bottom(tokens.SpaceSmall), tokens.MediaDuration())
			}
		})
		ui.Column().Style(tokens.FullWidth, mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(tokens.DouyinMediaTextGap), mygostyle.NoShrink(true)).Children(func() {
			ui.Text(title(v)).Style(tokens.MediaTitle, mygostyle.MinHeight(tokens.DouyinMediaTitleHeight), mygostyle.NoShrink(true), mygostyle.FontSize(tokens.Font(tokens.FontMeta)))
			ui.Column().Style(tokens.FullWidth, mygostyle.Gap(tokens.DouyinMediaMetaGap)).Children(func() {
				ui.Row().Style(tokens.FullWidth).Children(func() {
					if v.Author.SecUid != "" && navigate != nil {
						link := ui.ButtonBase().Key("author").Label("进入抖音作者主页：" + v.Author.Nickname).Style(tokens.MediaAuthorLink)
						link.Style(mygostyle.FocusVisible(mygostyle.TextColor(mygostyle.Palette.Accent)))
						link.Children(func() {
							ui.Text("@"+v.Author.Nickname).Style(mygostyle.SingleLine(true), mygostyle.FontSize(tokens.Font(tokens.FontMeta)))
						}).OnClick(func() { navigate("/douyin/user/" + url.PathEscape(v.Author.SecUid)) })
					} else {
						caption(v.Author.Nickname)
					}
				})
				if v.CreateTime > 0 {
					ui.Text("发布 "+time.Unix(int64(v.CreateTime), 0).Format(time.DateOnly)).Style(tokens.Metadata(), mygostyle.NoShrink(true), mygostyle.SingleLine(true))
				}
			})
		})
	})
	selected := func() bool {
		s.selectionRevision.Get()
		s.resourceRevision.Get()

		return s.selected[v.AwemeId]
	}
	card.Style(mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover)),
		mygostyle.FocusVisible(mygostyle.Background(mygostyle.Palette.SurfaceHover)),
		mygostyle.When(selected, mygostyle.Background(mygostyle.Palette.Selection)))
	ui.Watch(selected, func(_, _ bool) { card.Repaint() })
	// Draw the outline without changing the card's content box.
	card.DrawOver(func(p *ui.Painter, r ui.Rect) {
		color := mygostyle.Palette.Border
		if ui.Untrack(selected) {
			color = mygostyle.Palette.Accent
		}
		p.Border(r, color, tokens.BorderEmphasis, tokens.RadiusMedia)
	}).OnClick(func() {
		s.selected[v.AwemeId] = !s.selected[v.AwemeId]
		s.refreshSelection()
	})
}

// Keep portrait cards readable as the available grid width changes.
func videoColumns(width float32) int {
	for _, breakpoint := range []struct {
		width   float32
		columns int
	}{
		{1500, 8},
		{1240, 7},
		{1040, 6},
		{840, 5},
		{620, 4},
		{420, 3},
	} {
		if width >= breakpoint.width {
			return breakpoint.columns
		}
	}

	return 2
}

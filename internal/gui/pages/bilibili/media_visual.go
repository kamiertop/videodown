package bilibili

import (
	"fmt"
	"strconv"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// Native eye and chat icon paths.
var (
	mediaEyeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
		<path d="M10 12a2 2 0 100-4 2 2 0 000 4z"/>
		<path fill-rule="evenodd" clip-rule="evenodd" d="M.458 10C1.732 5.943 5.522 3 10 3s8.268 2.943 9.542 7c-1.274 4.057-5.064 7-9.542 7S1.732 14.057.458 10zM14 10a4 4 0 11-8 0 4 4 0 018 0z"/>
	</svg>`))
	mediaChatIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
		<path d="M2 5a2 2 0 012-2h7a2 2 0 012 2v4a2 2 0 01-2 2H9l-3 3v-3H4a2 2 0 01-2-2V5z"/>
		<path d="M15 7v2a4 4 0 01-4 4H9.828l-1.766 1.767c.28.149.599.233.938.233h2l3 3v-3h2a2 2 0 002-2V9a2 2 0 00-2-2h-1z"/>
	</svg>`))
)

// A painted outline leaves the cover flush with the card edge. A normal
// Element.Border would inset the cover by its width and reveal a thin gap.
func mediaOutline(e ui.Element, color func() mygostyle.Color, radius, width float32) ui.Element {
	return e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Border(r, ui.Untrack(color), width, radius)
	})
}

func (s *State) mediaThumbnail(cover, length string, play, danmaku int) {
	ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.AspectRatio(tokens.MediaAspectRatio), mygostyle.Overflow(mygostyle.Clip)).Children(func() {
		// The image and outer card share a radius, so dark covers cannot leave
		// square pixels at the upper corners.
		s.imageWithRadius(cover, 0, 0, false, tokens.RadiusMedia)
		ui.Row().Style(
			mygostyle.Position(mygostyle.Absolute),
			mygostyle.InsetStart(0),
			mygostyle.InsetEnd(0),
			mygostyle.Bottom(0),
			mygostyle.Padding(tokens.MediaOverlayPaddingY, tokens.MediaOverlayPaddingX),
			mygostyle.Gap(tokens.SpaceSmall),
		).Children(func() {
			if play > 0 || danmaku > 0 {
				ui.Row().Style(mygostyle.Grow(1), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
					mediaStat(mediaEyeIcon, play)
					mediaStat(mediaChatIcon, danmaku)
				})
			} else {
				ui.Spacer()
			}
			if length != "" {
				ui.Text(length).Style(mygostyle.NoShrink(true), mygostyle.SingleLine(true), tokens.MediaDuration())
			}
		})
	})
}

func mediaStat(icon *ui.SVG, count int) {
	white := mygostyle.RGB(255, 255, 255)
	ui.Row().Style(mygostyle.Gap(tokens.MediaStatGap)).Children(func() {
		ui.Icon(icon).Style(mygostyle.Width(tokens.MediaStatIconSize), mygostyle.Height(tokens.MediaStatIconSize), mygostyle.NoShrink(true), mygostyle.TextColor(white))
		ui.Text(mediaCount(count)).Style(mygostyle.SingleLine(true), mygostyle.FontSize(tokens.Font(tokens.MediaStatFontSize)), mygostyle.TextColor(white))
	})
}

func mediaCount(n int) string {
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	}

	return strconv.Itoa(n)
}

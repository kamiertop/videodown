package youtube

import (
	"context"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
	yt "github.com/kamiertop/videodown/youtube"
)

const thumbnailError = "封面加载失败，点击重试"

type thumbnailStatus struct {
	bitmap  *ui.Bitmap
	loading bool
	failed  bool
}

type thumbnail struct {
	status *ui.Signal[thumbnailStatus]
	used   uint64
	epoch  uint64
}

func (s *State) thumbnailEntry(video yt.Video) *thumbnail {
	if s.thumbnails == nil {
		s.thumbnails = map[string]*thumbnail{}
	}
	entry := s.thumbnails[video.ID]
	if entry == nil {
		if len(s.thumbnails) >= 256 {
			oldest, used := "", ^uint64(0)
			for id, item := range s.thumbnails {
				if item.used < used {
					oldest, used = id, item.used
				}
			}
			delete(s.thumbnails, oldest)
		}
		entry = &thumbnail{status: ui.NewSignal(thumbnailStatus{}), epoch: s.thumbnailEpoch.Peek()}
		s.thumbnails[video.ID] = entry
	}
	s.thumbnailUse++
	entry.used = s.thumbnailUse

	return entry
}

func (s *State) requestThumbnail(video yt.Video, entry *thumbnail) {
	if s.stopped || s.runtime.Image == nil || entry.epoch != s.thumbnailEpoch.Peek() || entry.status.Peek().loading || video.ID == "" {
		return
	}
	entry.status.Set(thumbnailStatus{loading: true})
	ctx := s.ctx
	loader := s.thumbnailLoader
	if loader == nil {
		loader = loadCover
		if client := s.imageClient; client != nil {
			loader = func(ctx context.Context, urls []string) (*ui.Bitmap, error) {
				return loadCoverUsingClient(ctx, urls, client)
			}
		}
	}
	urls := []string{video.Cover, "https://i.ytimg.com/vi/" + video.ID + "/hqdefault.jpg", "https://img.youtube.com/vi/" + video.ID + "/hqdefault.jpg"}
	var bitmap *ui.Bitmap
	s.runtime.Image(func() error { var err error; bitmap, err = loader(ctx, urls); return err }, func(err error) {
		if s.stopped || s.thumbnailEpoch.Peek() != entry.epoch {
			return
		}
		entry.status.Set(thumbnailStatus{bitmap: bitmap, failed: err != nil})
		if s.video.ID == video.ID {
			s.finishCover(s.coverGeneration, bitmap, err)
		}
	})
}

// Source rows and queue groups share one bounded cache. Offscreen rows and
// collapsed group children do not request images.
func (s *State) thumbnailFrame(video yt.Video, width, height float32, label string) {
	frame := ui.Box().Label(label).Style(mygostyle.Width(width), mygostyle.Height(height), tokens.ImageFrame, mygostyle.Radius(tokens.RadiusMedia))
	entry := ui.NewSignal(s.thumbnails[video.ID])
	status := func() thumbnailStatus {
		if current := entry.Get(); current != nil {
			return current.status.Get()
		}

		return thumbnailStatus{}
	}
	visible := frame.InView(ui.InViewOptions{})
	type visibility struct {
		shown bool
		epoch uint64
	}
	ui.Watch(func() visibility {
		return visibility{visible.Get(), s.thumbnailEpoch.Get()}
	}, func(view, previous visibility) {
		if view.epoch != previous.epoch {
			entry.Set(nil)
		}
		if !view.shown {
			return
		}
		current := entry.Peek()
		if current == nil || s.thumbnails[video.ID] == current {
			current = s.thumbnailEntry(video)
			entry.Set(current)
		}
		if current.status.Peek() == (thumbnailStatus{}) {
			s.requestThumbnail(video, current)
		}
	})
	frame.Children(func() {
		ui.DynamicOn(status, func(state thumbnailStatus) {
			switch {
			case state.bitmap != nil:
				components.CoverImage(state.bitmap)
			case state.loading:
				components.Spinner(components.SpinnerOptions{Size: 16, Label: "正在加载封面"})
			case state.failed:
				components.Button("", components.ButtonOptions{Variant: components.ButtonGhost, Icon: icons.Must("refresh-cw"), Label: "重试封面：" + video.ID}).
					Key("retry").Style(mygostyle.Width(28), mygostyle.Height(28), mygostyle.MinWidth(28), mygostyle.Padding(0)).
					Tooltip("封面加载失败，点击重试").OnClick(func() { s.requestThumbnail(video, entry.Peek()) })
			default:
				ui.Icon(icons.Must("image")).Style(mygostyle.Width(20), mygostyle.Height(20), mygostyle.TextColor(mygostyle.Palette.TextMuted))
			}
		})
	})
}

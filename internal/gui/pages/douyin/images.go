package douyin

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/imagecache"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func (s *State) image(url string, width, height float32, avatar bool) {
	radius := tokens.RadiusMedia
	if avatar {
		radius = width / 2
	}
	s.imageWithRadius(url, width, height, avatar, radius)
}

func (s *State) imageWithRadius(url string, width, height float32, avatar bool, radius float32) {
	s.imageWithAspect(url, width, height, avatar, radius, tokens.MediaAspectRatio)
}

func (s *State) imageWithAspect(url string, width, height float32, avatar bool, radius, aspect float32) {
	if strings.HasPrefix(url, "//") {
		url = "https:" + url
	}
	imageEntry := ui.NewSignal(s.images.Get(url))
	bitmapValue := func() *ui.Bitmap {
		if entry := imageEntry.Get(); entry != nil {
			return entry.Bitmap.Get()
		}

		return nil
	}
	components.Thumbnail(components.ThumbnailOptions{
		Width: width, Height: height, AspectRatio: aspect, Radius: radius, Avatar: avatar,
	}, bitmapValue, func() {
		if url == "" || s.runtime.Image == nil || s.stopped {
			return
		}
		if entry := imageEntry.Peek(); entry != nil && (entry.Loading || entry.Bitmap.Peek() != nil) {
			return
		}
		entry := s.images.Get(url)
		if entry == nil {
			entry = s.images.Add(url)
		}
		imageEntry.Set(entry)
		if entry.Loading || entry.Bitmap.Peek() != nil {
			return
		}
		entry.Loading = true
		ctx := s.ctx
		epoch := s.epoch
		var bitmap *ui.Bitmap
		s.runtime.Image(func() error {
			var err error
			bitmap, err = imagecache.LoadThumbnail(ctx, url, "https://www.douyin.com/")

			return err
		}, func(err error) {
			entry.Loading = false
			if !s.stopped && epoch == s.epoch && err == nil {
				entry.Bitmap.Set(bitmap)
			}
		})
	})
}

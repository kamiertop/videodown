package bilibili

import (
	"strings"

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
	if strings.HasPrefix(url, "//") {
		url = "https:" + url
	}

	components.Thumbnail(components.ThumbnailOptions{
		Width: width, Height: height, AspectRatio: tokens.MediaAspectRatio, Radius: radius, Avatar: avatar,
	}, &s.images, url, func(entry *imagecache.Entry) {
		epoch := s.epoch
		s.images.Request(s.ctx, url, "https://www.bilibili.com/", entry, s.runtime.Image, func() bool { return !s.stopped && s.epoch == epoch })
	})
}

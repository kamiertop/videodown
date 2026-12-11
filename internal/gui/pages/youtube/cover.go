package youtube

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/imroc/req/v3"

	"github.com/kamiertop/videodown/internal/gui/imagecache"
	yt "github.com/kamiertop/videodown/youtube"
)

func (s *State) loadCover() {
	if s.video.ID == "" {
		return
	}
	entry := s.thumbnailEntry(s.video)
	state := entry.status.Peek()
	if state.bitmap == nil && !state.loading {
		s.requestThumbnail(s.video, entry)
		state = entry.status.Peek()
	}
	s.cover, s.coverLoading, s.coverError = state.bitmap, state.loading, ""
	if state.failed {
		s.coverError = thumbnailError
	}
}

func (s *State) savePreviewCover() {
	if s.stopped || s.api == nil || s.runtime.Background == nil || s.coverSaving || s.video.Cover == "" {
		return
	}
	s.coverSaving = true
	s.actionError.Set("")
	api, video := s.api, s.video
	ctx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
	var path string
	var history []yt.History
	s.runtime.Background(func() error {
		defer cancel()
		var err error
		path, err = api.DownloadCover(ctx, video)
		if err == nil {
			history, _ = api.History()
		}

		return err
	}, func(err error) {
		s.coverSaving = false
		if s.stopped {
			return
		}
		if err != nil {
			s.reportActionError(err.Error())
			return
		}
		if history != nil {
			s.mergeHistory(history)
		}
		if s.runtime.Notify != nil {
			s.runtime.Notify("封面已保存："+path, false)
		}
	})
}

func (s *State) finishCover(generation uint64, bitmap *ui.Bitmap, err error) {
	if s.stopped || s.coverGeneration != generation {
		return
	}
	s.coverLoading = false
	if err != nil {
		s.coverError = thumbnailError
		return
	}
	s.cover = bitmap
}

func loadCover(parent context.Context, urls []string) (*ui.Bitmap, error) {
	return loadCoverWith(parent, urls, imagecache.LoadThumbnail)
}

func loadCoverWith(parent context.Context, urls []string, load func(context.Context, string, string) (*ui.Bitmap, error)) (*ui.Bitmap, error) {
	ctx, cancel := context.WithTimeout(parent, 12*time.Second)
	defer cancel()
	type result struct {
		image *ui.Bitmap
		err   error
	}
	results := make(chan result, len(urls))
	seen := map[string]bool{}
	count := 0
	for _, url := range urls {
		if url == "" || seen[url] {
			continue
		}
		seen[url] = true
		count++
		go func() {
			bitmap, err := load(ctx, url, "https://www.youtube.com/")
			results <- result{bitmap, err}
		}()
	}
	last := errors.New("没有封面地址")
	for range count {
		select {
		case result := <-results:
			if result.err == nil {
				return result.image, nil
			}
			last = result.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	return nil, last
}

func loadCoverUsingClient(ctx context.Context, urls []string, client *req.Client) (*ui.Bitmap, error) {
	return loadCoverWith(ctx, urls, func(ctx context.Context, url, referer string) (*ui.Bitmap, error) {
		return imagecache.LoadThumbnailWithClient(ctx, client, url, referer)
	})
}

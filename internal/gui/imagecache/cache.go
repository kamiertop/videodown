package imagecache

import (
	"bytes"
	"context"
	"errors"
	"image"
	"io"
	"net/http"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/imroc/req/v3"
	"golang.org/x/image/draw"

	"github.com/kamiertop/videodown/internal/netclient"
)

var imageClient = netclient.New("", 12*time.Second, nil)

type Cache struct{ LRU[*Entry] }

type Entry struct {
	Bitmap  *ui.Signal[*ui.Bitmap]
	Loading bool
	Side    int
	restore func() (image.Image, error)
}

func (c *Cache) Add(url string) *Entry {
	entry := &Entry{Bitmap: ui.NewSignal[*ui.Bitmap](nil)}
	c.Put(url, entry)
	return entry
}

// Release after a displayed thumbnail leaves the viewport. A shared
// bitmap can still be painted by another row or after a device reset.
func (e *Entry) Release() {
	if e.restore != nil && e.Bitmap.Peek() != nil {
		e.Bitmap.Peek().ReleasePixelsWith(e.restore)
		e.restore = nil
	}
}

// Side rounds requests up so small layout changes reuse the same image.
func Side(dip, scale float32) int {
	for _, n := range [...]int{64, 96, 128, 192, 256, 384} {
		if dip*scale <= float32(n) {
			return n
		}
	}
	return ThumbnailMaxSide
}

func Load(ctx context.Context, url, referer string) (*ui.Bitmap, error) {
	return load(ctx, imageClient, url, referer, 0, nil)
}

// ThumbnailMaxSide bounds retained RGBA pixels to 1 MiB per card image.
const ThumbnailMaxSide = 512

// LoadThumbnail keeps card caches independent of the source image resolution.
func LoadThumbnail(ctx context.Context, url, referer string) (*ui.Bitmap, error) {
	return load(ctx, imageClient, url, referer, ThumbnailMaxSide, nil)
}

//nolint:contextcheck // A nil context is supported for callers without an app context.
func load(ctx context.Context, client *req.Client, url, referer string, side int, restore *func() (image.Image, error)) (_ *ui.Bitmap, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	resp, err := client.R().SetContext(ctx).SetHeader("Referer", referer).Get(url)
	if err != nil {
		return nil, err
	}

	defer func() {
		err = errors.Join(err, resp.Body.Close())
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("图片加载失败")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > 8192 || config.Height > 8192 || int64(config.Width)*int64(config.Height) > 16<<20 {
		return nil, errors.New("图片尺寸过大")
	}
	if side == 0 {
		return ui.DecodeBitmap(data)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	orientation := jpegOrientation(data)
	// Never restore from a large original on the render thread. Keep only
	// compact encoded images that need no resampling.
	if restore != nil && max(config.Width, config.Height) <= side && len(data) < config.Width*config.Height {
		*restore = func() (image.Image, error) {
			decoded, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				return nil, err
			}
			return orientThumbnail(decoded, orientation), nil
		}
	}
	return ui.NewBitmap(orientThumbnail(resizeTo(img, side), orientation)), nil
}

func LoadSized(ctx context.Context, client *req.Client, url, referer string, side int) (*ui.Bitmap, error) {
	if client == nil {
		client = imageClient
	}
	return load(ctx, client, url, referer, max(1, min(side, ThumbnailMaxSide)), nil)
}

func resizeTo(img image.Image, side int) image.Image {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	longest := max(w, h)
	if longest <= side {
		return img
	}
	w, h = max(1, w*side/longest), max(1, h*side/longest)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.BiLinear.Scale(dst, dst.Bounds(), img, bounds, draw.Src, nil)

	return dst
}

// NearViewport includes a small look-ahead region without loading the whole grid.
func NearViewport(bounds ui.Rect, width, height float32) bool {
	const margin float32 = 512
	return bounds.W > 0 && bounds.H > 0 && bounds.X < width && bounds.X+bounds.W > 0 && bounds.Y < height+margin && bounds.Y+bounds.H > -margin
}

// Request captures all worker inputs before leaving the UI thread.
func (c *Cache) Request(ctx context.Context, url, referer string, entry *Entry, run func(func() error, func(error)), valid func() bool) {
	if run == nil || !valid() || entry.Loading || entry.Bitmap.Peek() != nil {
		return
	}
	entry.Loading = true
	side := entry.Side
	var bitmap *ui.Bitmap
	var restore func() (image.Image, error)
	run(func() error {
		var err error
		bitmap, err = load(ctx, imageClient, url, referer, side, &restore)
		return err
	}, func(err error) {
		entry.Loading = false
		if err == nil && valid() {
			entry.restore = restore
			c.Account(url, entry, bitmap)
			entry.Bitmap.Set(bitmap)
		}
	})
}

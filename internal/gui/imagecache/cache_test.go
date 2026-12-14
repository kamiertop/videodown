package imagecache

import (
	"image"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCacheEvictsOldestAndKeepsLoadingNewImages(t *testing.T) {
	cache := Cache{}
	for i := range Capacity {
		cache.Add(strconv.Itoa(i))
	}
	kept := cache.Get("0")
	for i := Capacity; i < Capacity*2; i++ {
		key := strconv.Itoa(i)
		entry := cache.Add(key)
		if cache.Get(key) != entry || len(cache.entries) != Capacity {
			t.Fatal("new image rejected at capacity")
		}
		if cache.Get("0") != kept {
			t.Fatal("recently used image evicted")
		}
	}
	if cache.Get("1") != nil {
		t.Fatal("old image retained")
	}
}

func TestThumbnailBoundsRetainedPixels(t *testing.T) {
	for _, size := range []image.Point{{3840, 2160}, {2160, 3840}, {8000, 1}, {120, 80}} {
		src := image.NewRGBA(image.Rect(0, 0, size.X, size.Y))
		got := resizeTo(src, ThumbnailMaxSide)
		bounds := got.Bounds()
		if bounds.Dx() > ThumbnailMaxSide || bounds.Dy() > ThumbnailMaxSide || bounds.Empty() {
			t.Fatalf("source %v produced invalid thumbnail %v", size, bounds)
		}
		if size.X <= ThumbnailMaxSide && size.Y <= ThumbnailMaxSide && got != src {
			t.Fatal("small images should not be enlarged or copied")
		}
		if size.X == 3840 && bounds.Size() != image.Pt(512, 288) {
			t.Fatalf("landscape aspect ratio changed: %v", bounds)
		}
		if size.Y == 3840 && bounds.Size() != image.Pt(288, 512) {
			t.Fatalf("portrait aspect ratio changed: %v", bounds)
		}
	}
}

func TestByteBudgetIgnoresLateCompletions(t *testing.T) {
	var cache Cache
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 512, 512)))
	first := cache.Add("first")
	cache.Account("first", first, bitmap)
	for i := range MaxBytes / (512 * 512 * 4) {
		key := strconv.Itoa(i)
		cache.Account(key, cache.Add(key), bitmap)
	}
	if cache.Get("first") != nil || cache.bytes != MaxBytes {
		t.Fatalf("byte budget: %d", cache.bytes)
	}
	replacement := cache.Add("first")
	cache.Account("first", first, bitmap)
	if cache.Get("first") != replacement || cache.entries["0"] == nil || cache.bytes != MaxBytes {
		t.Fatal("obsolete image charged to replacement")
	}
	cache.Account("first", replacement, bitmap)
	if cache.Get("0") != nil || cache.bytes != MaxBytes {
		t.Fatal("new completion did not evict the oldest bitmap")
	}
}

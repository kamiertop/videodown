package imagecache

import (
	"container/list"

	"github.com/egoist/mygo/ui"
)

// Each platform owns one LRU on the UI thread. The byte budget counts
// decoded RGBA pixels, not GPU textures or references owned by visible rows.
const (
	Capacity = 256
	MaxBytes = 64 << 20
)

type item[T comparable] struct {
	key   string
	value T
	bytes int
}

type LRU[T comparable] struct {
	entries map[string]*list.Element
	order   list.List
	bytes   int
}

// list.Element stores any, but only Put adds elements to this private list.
func (c *LRU[T]) item(el *list.Element) *item[T] {
	it, ok := el.Value.(*item[T])
	if !ok {
		panic("imagecache: invalid LRU entry")
	}
	return it
}

func (c *LRU[T]) Get(key string) T {
	if el := c.entries[key]; el != nil {
		c.order.MoveToFront(el)
		return c.item(el).value
	}
	var zero T
	return zero
}

func (c *LRU[T]) Delete(key string) {
	if el := c.entries[key]; el != nil {
		c.bytes -= c.item(el).bytes
		c.order.Remove(el)
		delete(c.entries, key)
	}
}

func (c *LRU[T]) Put(key string, value T) {
	if c.entries == nil {
		c.entries = make(map[string]*list.Element)
	}
	c.Delete(key)
	c.entries[key] = c.order.PushFront(&item[T]{key: key, value: value})
	c.trim()
}

// Account ignores late replies for entries already evicted or replaced.
func (c *LRU[T]) Account(key string, value T, bitmap *ui.Bitmap) {
	el := c.entries[key]
	if el == nil || bitmap == nil {
		return
	}
	it := c.item(el)
	if it.value != value {
		return
	}
	w, h := bitmap.Size()
	c.bytes -= it.bytes
	it.bytes = 4 * w * h
	c.bytes += it.bytes
	c.trim()
}

func (c *LRU[T]) trim() {
	for len(c.entries) > Capacity || c.bytes > MaxBytes {
		c.Delete(c.item(c.order.Back()).key)
	}
}

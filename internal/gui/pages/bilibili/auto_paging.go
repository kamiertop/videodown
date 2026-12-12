package bilibili

import (
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// feed[T] 是带“加载更多”的板块（关注动态、播放历史）共有的翻页状态：
// 首屏与增量页两个资源、刷新代数（拦下迟到的分页响应）、自动加载的
// 滚动基准与空列表自动补页计数。板块特有的游标与勾选集放在外层。
type feed[T any] struct {
	items, more resource[T]
	hasMore     bool
	generation  uint64
	autoPending bool
	autoAtY     float32
	autoFill    int
}

// reset 在刷新前重置增量页与自动加载状态，并把代数加一，让迟到的旧
// 响应作废。
func (f *feed[T]) reset() {
	f.generation++
	f.more.seq++
	f.more.Loading, f.more.Error = false, ""
	var zero T
	f.items.Data, f.items.Loaded, f.items.Loading, f.items.Error = zero, false, false, ""
	f.autoPending, f.autoAtY, f.autoFill = false, 0, 0
}

// ready 判断是否贴近列表底部；空列表只自动补有限页，防止无限轮询。
func (f *feed[T]) ready(scroll *ui.ScrollState) bool {
	if scroll.MaxY() <= 0 {
		return f.autoFill < tokens.DynamicAutoFillLimit
	}

	return scroll.Y() > f.autoAtY+1 && scroll.Y()+tokens.DynamicAutoLoadThreshold >= scroll.MaxY()
}

// Reposts and repeated plays may share a video ID on the first page.
type feedKey struct {
	ID         string
	Occurrence int
}

type feedRow[T any] struct {
	key  feedKey
	item T
}

func feedRows[T any](s *State, items func() []T, id func(T) string, render func(T)) {
	ui.For(func() []feedRow[T] {
		s.resourceRevision.Get()
		values := items()
		rows := make([]feedRow[T], 0, len(values))
		seen := make(map[string]int, len(values))
		for _, v := range values {
			k := id(v)
			rows = append(rows, feedRow[T]{feedKey{k, seen[k]}, v})
			seen[k]++
		}
		return rows
	}, func(row feedRow[T]) feedKey { return row.key }, func(row feedRow[T]) { render(row.item) })
}

type feedFooter struct {
	loading, fallback bool
	failure           string
}

func (f *feed[T]) footer(s *State, scrollKey string) feedFooter {
	s.resourceRevision.Get()
	fallback := f.hasMore && (s.runtime.After == nil || f.autoFill >= tokens.DynamicAutoFillLimit && ui.Untrack(s.scroll(scrollKey).MaxY) <= 0)
	return feedFooter{f.more.Loading, fallback, f.more.Error}
}

// Capture the current cursor when scheduling, not when mounting the list.
// Recheck it after layout so a completed request cannot trigger a stale page.
func maybeAutoLoadFeed[T any, C comparable](s *State, f *feed[T], scrollKey, section string, cursor func() C, canLoad func() bool, loadMore func()) {
	if canLoad == nil {
		canLoad = func() bool { return true }
	}
	scroll := s.scroll(scrollKey)
	if s.runtime.After == nil {
		return
	}
	ui.Effect(func() {
		s.resourceRevision.Get()
		nearEnd := f.ready(scroll)
		if !nearEnd || f.autoPending || f.more.Loading || f.more.Error != "" || !f.hasMore || !canLoad() {
			return
		}
		f.autoPending = true
		epoch, generation, at := s.epoch, f.generation, cursor()
		s.runtime.After(0, func() {
			if s.stopped || s.epoch != epoch || f.generation != generation {
				return
			}
			f.autoPending = false
			state := s.scroll(scrollKey)
			if s.section != section || cursor() != at || f.more.Error != "" || !canLoad() || !f.ready(state) {
				return
			}
			if state.MaxY() <= 0 {
				f.autoFill++
			} else {
				f.autoFill = 0
			}
			loadMore()
		})
	})
}

// One scroll region can display several sources (for example an UP 主's
// uploads and series). Reset invalidates its pending callback on a switch.
type autoPageState struct {
	pending   bool
	atY       float32
	fillPages int
	version   uint64
}

func (s *State) autoPage(key string) *autoPageState {
	if s.autoPages == nil {
		s.autoPages = make(map[string]*autoPageState)
	}
	if s.autoPages[key] == nil {
		s.autoPages[key] = new(autoPageState)
	}

	return s.autoPages[key]
}

func (s *State) resetAutoPage(key, scrollKey string) {
	page := s.autoPage(key)
	page.version++
	page.pending = false
	page.atY = 0
	page.fillPages = 0
	scroll := s.scroll(scrollKey)
	scroll.ScrollTo(0, 0)
}

const autoPagePreloadDistance float32 = 600

func (p *autoPageState) nearEnd(scroll *ui.ScrollState) bool {
	if scroll.MaxY() <= 0 {
		return p.fillPages < tokens.DynamicAutoFillLimit
	}

	return scroll.Y() > p.atY+1 && scroll.Y()+autoPagePreloadDistance >= scroll.MaxY()
}

// ready is evaluated again when the timer fires, after the new layout has
// committed its scroll range and after any source or route change.
func (s *State) maybeAutoPage(key, scrollKey string, ready func() bool, loadNext func()) {
	page := s.autoPage(key)
	scroll := s.scroll(scrollKey)
	if s.runtime.After == nil {
		return
	}
	ui.Effect(func() {
		nearEnd := page.nearEnd(scroll)
		if !nearEnd || page.pending || !ready() {
			return
		}
		page.pending = true
		epoch, version := s.epoch, page.version
		s.runtime.After(0, func() {
			if s.stopped || s.epoch != epoch || page.version != version {
				return
			}
			page.pending = false
			if !ready() || !page.nearEnd(scroll) {
				return
			}
			if scroll.MaxY() <= 0 {
				page.fillPages++
			} else {
				page.fillPages = 0
			}
			page.atY = scroll.Y()
			loadNext()
		})
	})
}

func (s *State) autoPageFallback(key, scrollKey string) bool {
	return s.runtime.After == nil || s.autoPage(key).fillPages >= tokens.DynamicAutoFillLimit && ui.Untrack(s.scroll(scrollKey).MaxY) <= 0
}

func (s *State) continueAutoPage(key string, loadNext func()) {
	s.autoPage(key).fillPages = 0
	loadNext()
}

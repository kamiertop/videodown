package douyin

import (
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// maybeMoreFolders 在目录滚动接近底部时自动追加下一页；
// 每类目录的加载状态各自独立。
func (s *State) maybeMoreFolders(cat *folderCatalog, visible func() bool) {
	if s.runtime.After == nil {
		return
	}
	scroll := s.scroll(cat.scrollKey)
	nearEnd := func() bool {
		if !visible() {
			return false
		}
		s.resourceRevision.Get()
		end := scroll.MaxY()
		return end <= 0 || scroll.Y()+tokens.DynamicAutoLoadThreshold >= end
	}
	ui.Effect(func() {
		if !nearEnd() || cat.autoPending || !cat.folders.Loaded || cat.folders.Loading || cat.folders.Error != "" || !cat.more {
			return
		}
		cat.autoPending = true
		epoch, version, path := s.epoch, cat.version, s.activePath
		s.runtime.After(0, func() {
			if s.stopped || s.epoch != epoch || cat.version != version {
				return
			}
			cat.autoPending = false
			if s.activePath == path && nearEnd() {
				s.loadFolders(cat, true)
			}
		})
	})
}

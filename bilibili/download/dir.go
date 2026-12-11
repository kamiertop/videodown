package download

import (
	"path/filepath"
	"time"

	"github.com/kamiertop/videodown/internal/mediafile"
)

// resolveTargetDir 根据用户设置的分组规则，返回最终下载目录路径。
// 收藏夹、合集和系列任务通常没有作者信息，此时直接使用来源目录。
func (s *Service) resolveTargetDir(storagePath string, task Task) string {
	cfg := s.store.Config().Download
	allowGroup := cfg.Grouping
	if !allowGroup {
		return storagePath
	}

	sourceName := mediafile.FileName(task.SourceName)
	authorName := mediafile.FileName(task.UpperName)

	if authorName == "" {
		authorName = "未知作者"
	}

	rule := cfg.GroupingRule

	switch rule {
	case "source":
		return filepath.Join(storagePath, sourceName)
	case "author":
		return filepath.Join(storagePath, authorName)
	case "author_source":
		return filepath.Join(storagePath, authorName, sourceName)
	case "date":
		// 按下载当天的日期分目录；跨午夜的批量会自然落到两天的目录。
		return filepath.Join(storagePath, time.Now().Format(time.DateOnly))
	default:
		// "none"
		return filepath.Clean(storagePath)
	}
}

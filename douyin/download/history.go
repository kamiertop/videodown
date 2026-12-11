package download

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kamiertop/videodown/internal/mediafile"
	"github.com/kamiertop/videodown/internal/storage"
)

type HistoryItem struct {
	AwemeID      string `json:"awemeId"`
	Title        string `json:"title"`
	Cover        string `json:"cover"`
	Duration     int    `json:"duration"`
	AuthorName   string `json:"authorName"`
	PublishTime  int    `json:"publishTime"`
	DiggCount    int    `json:"diggCount"`
	CollectCount int    `json:"collectCount"`
	SourceName   string `json:"sourceName"`
	Path         string `json:"path"`
	IsImageAlbum bool   `json:"isImageAlbum"`
	ImageCount   int    `json:"imageCount"`
	DownloadKind string `json:"downloadKind"`
	// Downloaded is stored in RFC3339 format.
	Downloaded string `json:"downloaded"`
}

// DeleteDownloadHistory 删除单条历史记录；不会删除已经下载到本地的文件。
func (d *Service) DeleteDownloadHistory(awemeID string) error {
	key := cacheKey(awemeID)
	if key == "" {
		return errors.New("视频ID为空")
	}
	if err := d.store.DeleteHistory(key); err != nil {
		return err
	}
	d.invalidateHistory()

	return nil
}

// ClearDownloadHistory 清空抖音下载历史；不会删除已经下载到本地的文件。
func (d *Service) ClearDownloadHistory() error {
	if err := d.store.DeleteHistoryPrefix(cachePrefix); err != nil {
		return err
	}
	d.invalidateHistory()

	return nil
}

// HistoryPage 下载历史的一页：keyword 为空时 Total 是全部记录数，非空时是
// 匹配记录数；HasMore 表示过滤后仍有下一页。
type HistoryPage struct {
	Items   []HistoryItem `json:"items"`
	Total   int           `json:"total"`
	HasMore bool          `json:"hasMore"`
}

const (
	historyPageSizeDefault = 50
	historyPageSizeMax     = 200
)

// DownloadHistoryPage 分页返回抖音下载历史：keyword 模糊匹配标题/作者（小写
// 包含），offset 是过滤后列表的偏移。首次调用全量扫描并缓存排序结果，翻页
// 与搜索只走内存，避免每次进历史页都全量扫描、全量跨桥、全量渲染。
func (d *Service) DownloadHistoryPage(offset int, limit int, keyword string) (HistoryPage, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = historyPageSizeDefault
	}
	if limit > historyPageSizeMax {
		limit = historyPageSizeMax
	}

	snapshot, err := d.historySnapshot()
	if err != nil {
		return HistoryPage{}, err
	}

	filtered := snapshot
	if kw := strings.ToLower(strings.TrimSpace(keyword)); kw != "" {
		matched := make([]HistoryItem, 0, len(snapshot))
		for _, item := range snapshot {
			if strings.Contains(strings.ToLower(item.Title), kw) ||
				strings.Contains(strings.ToLower(item.AuthorName), kw) {
				matched = append(matched, item)
			}
		}
		filtered = matched
	}

	page := HistoryPage{Items: []HistoryItem{}, Total: len(filtered)}
	if offset < len(filtered) {
		end := min(offset+limit, len(filtered))
		page.Items = slices.Clone(filtered[offset:end])
		page.HasMore = end < len(filtered)
	}

	return page, nil
}

// historySnapshot 返回按下载时间倒序的历史快照；缓存失效时重建一次。
func (d *Service) historySnapshot() ([]HistoryItem, error) {
	d.historyMu.RLock()
	if d.historyValid {
		items := d.historyItems
		d.historyMu.RUnlock()

		return items, nil
	}
	d.historyMu.RUnlock()

	// Serialize rebuilding with invalidation so a concurrent write cannot
	// invalidate the cache between the scan and publication of its results.
	d.historyMu.Lock()
	defer d.historyMu.Unlock()
	if d.historyValid {
		return d.historyItems, nil
	}
	items, err := d.scanDownloadHistory()
	if err != nil {
		return nil, err
	}

	d.historyItems, d.historyValid = items, true

	return items, nil
}

// invalidateHistory 历史记录变化后调用，下次查询时重建快照。
func (d *Service) invalidateHistory() {
	d.historyMu.Lock()
	d.historyItems, d.historyValid = nil, false
	d.historyMu.Unlock()
}

// scanDownloadHistory 从 SQLite 按下载时间倒序读取历史。
func (d *Service) scanDownloadHistory() ([]HistoryItem, error) {
	items := make([]HistoryItem, 0)
	rows, err := d.store.HistoryRows("douyin")
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		var history HistoryItem
		if json.Unmarshal([]byte(row), &history) == nil {
			items = append(items, history)
		}
	}

	return items, nil
}

// downloadedPath returns a history path only when it still exists.
func (d *Service) downloadedPath(awemeID string) (string, error) {
	key := cacheKey(awemeID)
	if key == "" {
		return "", nil
	}
	raw, err := d.store.History(key)
	if errors.Is(err, storage.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("读取抖音下载历史（作品 %s）: %w", awemeID, err)
	}
	var history HistoryItem
	if unmarshalErr := json.Unmarshal([]byte(raw), &history); unmarshalErr != nil {
		return "", fmt.Errorf("解析抖音下载历史（作品 %s）: %w", awemeID, unmarshalErr)
	}
	exists, err := mediafile.HistoryPathExists(history.Path)
	if !exists {
		return "", err
	}

	return history.Path, nil
}

// DownloadedAwemeIDs 返回给定 awemeID 中已下载（且文件仍在）的子集，
// 供界面批量会话做增量过滤。
func (d *Service) DownloadedAwemeIDs(awemeIDs []string) ([]string, error) {
	seen := make(map[string]struct{}, len(awemeIDs))
	downloaded := make([]string, 0, len(awemeIDs))
	for _, awemeID := range awemeIDs {
		id := strings.TrimSpace(awemeID)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		path, err := d.downloadedPath(id)
		if err != nil {
			return nil, err
		}
		if path != "" {
			downloaded = append(downloaded, id)
		}
	}

	return downloaded, nil
}

// markDownloaded 写入下载成功历史；缓存失败不影响已经落盘的文件。
func (d *Service) markDownloaded(task Task, path string, isImageAlbum bool, imageCount int, downloadKind string) {
	key := cacheKey(task.AwemeID)
	if key == "" {
		return
	}
	if downloadKind == "" {
		if isImageAlbum {
			downloadKind = kindAlbum
		} else {
			downloadKind = kindVideo
		}
	}

	payload, err := json.Marshal(HistoryItem{
		AwemeID:      strings.TrimSpace(task.AwemeID),
		Title:        strings.TrimSpace(task.Title),
		Cover:        strings.TrimSpace(task.Cover),
		Duration:     task.Duration,
		AuthorName:   strings.TrimSpace(task.AuthorName),
		PublishTime:  task.PublishTime,
		DiggCount:    task.DiggCount,
		CollectCount: task.CollectCount,
		SourceName:   strings.TrimSpace(task.SourceName),
		Path:         path,
		IsImageAlbum: isImageAlbum,
		ImageCount:   imageCount,
		DownloadKind: downloadKind,
		Downloaded:   time.Now().Format(time.RFC3339Nano),
	})
	if err != nil {
		d.logger.Errorf("marshal douyin downloaded cache failed: %v", err)
		return
	}
	if err = d.store.SaveHistory(key, string(payload)); err != nil {
		d.logger.Errorf("save douyin downloaded cache failed: %v", err)
		return
	}
	d.invalidateHistory()
}

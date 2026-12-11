package download

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kamiertop/videodown/internal/storage"
)

// 与 B 站对齐：增量开关控制已下载跳过。开启（含未设置时的默认开启）时缓存命中直接跳过、
// 不发起网络请求；关闭后即使缓存命中也继续走下载流程，这里以“视频下载地址为空”报错证明没有命中跳过分支。
func TestDownloadTaskRespectsIncrementalSwitch(t *testing.T) {
	s := newTestService(t)

	// downloadTask 在跳过检查之后才解析下载目录，先准备好基础设置避免目录解析报错挡在前面。
	dir := t.TempDir()
	if err := s.store.UpdateConfig(func(c *storage.Config) error { c.Download.Directory = dir; return nil }); err != nil {
		t.Fatalf("set storage path: %v", err)
	}
	if err := s.store.UpdateConfig(func(c *storage.Config) error { c.Download.GroupingRule = "none"; return nil }); err != nil {
		t.Fatalf("set grouping rule: %v", err)
	}

	// 造一条“已下载且文件仍在”的缓存记录。
	file := filepath.Join(dir, "v.mp4")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	task := Task{AwemeID: "7300000000000000001", Title: "已下载视频", VideoURL: ""}
	localDir := t.TempDir()
	if err := s.store.UpdateConfig(func(c *storage.Config) error {
		c.Download.Directory = localDir
		c.Download.Grouping = false
		c.Download.FilenameTemplate = "{id}"

		return nil
	}); err != nil {
		t.Fatal(err)
	}
	localPath := filepath.Join(localDir, task.AwemeID+".mp4")
	if err := os.WriteFile(localPath, []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}
	if path, skipped, err := s.downloadTask(task); err != nil || !skipped || path != localPath {
		t.Fatalf("local file without history: path=%q skipped=%v err=%v", path, skipped, err)
	}

	s.markDownloaded(task, file, false, 0, kindVideo)

	// 开关未设置时默认开启：VideoURL 为空也能命中跳过（未发起网络请求）。
	path, skipped, err := s.downloadTask(task)
	if err != nil || !skipped || path != file {
		t.Fatalf("incremental on: path=%q skipped=%v err=%v, want (%q, true, nil)", path, skipped, err, file)
	}

	// 关闭增量下载：不再跳过，老老实实重新下载。
	if err = s.store.UpdateConfig(func(c *storage.Config) error { c.Download.SkipDownloaded = false; return nil }); err != nil {
		t.Fatalf("set skipDownloaded: %v", err)
	}
	_, skipped, err = s.downloadTask(task)
	if err == nil || skipped {
		t.Fatalf("incremental off: skipped=%v err=%v, want download attempt (err != nil, skipped=false)", skipped, err)
	}
}

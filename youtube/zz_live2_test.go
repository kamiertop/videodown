package youtube

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/kamiertop/videodown/internal/netclient"
	"github.com/kamiertop/videodown/youtube/internal/extractor"
)

// 分别用直连与程序配置的代理复现 GetAccountContext，定位差异。
func TestLiveAccountPaths(t *testing.T) {
	path := os.Getenv("VIDEODOWN_YOUTUBE_COOKIE_FILE")
	if path == "" {
		t.Skip("requires VIDEODOWN_YOUTUBE_COOKIE_FILE")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cookie := string(raw)
	for _, tc := range []struct {
		name    string
		proxy   string
		enabled bool
	}{
		{"direct", "", false},
		{"proxy", netclient.DefaultProxy, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &extractor.Client{Cookie: cookie, HTTPClient: netclient.NewWithProxy(tc.proxy, tc.enabled, 30*time.Second, nil)}
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			start := time.Now()
			_, err := c.GetAccountContext(ctx)
			t.Logf("%s: elapsed=%v err=%v", tc.name, time.Since(start).Round(time.Millisecond), err)
		})
	}
}

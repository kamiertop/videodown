package youtube

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/imroc/req/v3"

	"github.com/kamiertop/videodown/youtube/internal/extractor"
)

const streamChunkSize int64 = 4 << 20

const streamWorkers = 4

func (s *Service) downloadStream(
	ctx context.Context,
	client *extractor.Client,
	video *extractor.Video,
	format *extractor.Format,
	path string,
	progress func(int64, int64),
) (err error) {
	rawURL, err := client.GetStreamURLContext(ctx, video, format)
	if err != nil {
		return err
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || !(u.Hostname() == "googlevideo.com" || strings.HasSuffix(u.Hostname(), ".googlevideo.com")) {
		return errors.New("无效的视频下载地址")
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, file.Close())
	}()
	// Keep the parse session's proxy for all media workers.
	streamClient := client.HTTPClient.Clone().SetTimeout(0)
	defer streamClient.GetClient().CloseIdleConnections()

	if format.ContentLength > 0 {
		if rangesErr := downloadRanges(ctx, streamClient, u, client.UserAgent(), file, format.ContentLength, progress); rangesErr != nil {
			return rangesErr
		}
	} else {
		var resp *req.Response
		resp, err = streamClient.R().SetContext(ctx).SetHeader("User-Agent", client.UserAgent()).Get(u.String())
		if err != nil {
			return err
		}
		defer func() {
			err = errors.Join(err, resp.Body.Close())
		}()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("视频下载失败：HTTP %d", resp.StatusCode)
		}
		var done int64
		writer := &progressWriter{Writer: file, onWrite: func(n int) { done += int64(n); progress(done, resp.ContentLength) }}
		if _, err = io.Copy(writer, resp.Body); err != nil {
			return err
		}
		if done == 0 || (resp.ContentLength > 0 && done != resp.ContentLength) {
			return io.ErrUnexpectedEOF
		}
	}

	// 文件由 defer 统一关闭并上报错误；这里再 Close 一次会得到 os.ErrClosed。
	return nil
}

func downloadRanges(parent context.Context, client *req.Client, base *url.URL, userAgent string, file *os.File, total int64, progress func(int64, int64)) error {
	if total <= 0 {
		return io.ErrUnexpectedEOF
	}
	ctx, stop := context.WithCancelCause(parent)
	defer stop(nil)
	workers := int(min(int64(streamWorkers), 1+(total-1)/streamChunkSize))
	if total < 2*streamChunkSize {
		workers = 1
	}
	var mu sync.Mutex
	var next, done int64
	var wait sync.WaitGroup
	for range workers {
		wait.Go(func() {
			for ctx.Err() == nil {
				mu.Lock()
				start := next
				next += min(streamChunkSize, total-next)
				end := next - 1
				mu.Unlock()
				if start == total {
					return
				}
				// Retries restart at the same offset. Count only new bytes.
				var reported int64
				err := downloadRange(ctx, client, base, userAgent, file, start, end, func(offset int64) {
					if offset <= reported {
						return
					}
					mu.Lock()
					defer mu.Unlock()
					done += offset - reported
					reported = offset
					progress(done, total)
				})
				if err != nil {
					stop(err)
					return
				}
			}
		})
	}
	wait.Wait()
	if parent.Err() != nil {
		return parent.Err()
	}
	if err := context.Cause(ctx); err != nil {
		return err
	}
	if done != total {
		return io.ErrUnexpectedEOF
	}

	return nil
}

func downloadRange(ctx context.Context, client *req.Client, base *url.URL, userAgent string, file *os.File, start, end int64, progress func(int64)) error {
	const attempts = 3
	var last error
	for attempt := range attempts {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if attempt > 0 {
			timer := time.NewTimer(time.Duration(attempt) * 300 * time.Millisecond)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			}
		}
		u := *base
		q := u.Query()
		requested := fmt.Sprintf("%d-%d", start, end)
		q.Set("range", requested)
		u.RawQuery = q.Encode()
		resp, err := client.R().SetContext(ctx).SetHeader("User-Agent", userAgent).Get(u.String())
		if err != nil {
			last = err
			continue
		}
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
			_ = resp.Body.Close()
			last = fmt.Errorf("视频下载失败：HTTP %d", resp.StatusCode)
			if resp.StatusCode < 500 {
				return last
			}
			continue
		}
		// Query-based ranges can return HTTP 200 without Content-Range.
		if header := resp.Header.Get("Content-Range"); header != "" {
			span, _, ok := strings.Cut(header, "/")
			if !ok || !strings.EqualFold(span, "bytes "+requested) {
				_ = resp.Body.Close()
				return errors.New("服务器返回的视频分片范围不匹配")
			}
		}
		expected := end - start + 1
		if resp.ContentLength >= 0 && resp.ContentLength != expected {
			_ = resp.Body.Close()
			return fmt.Errorf("视频分片长度不匹配：期望 %d，实际 %d", expected, resp.ContentLength)
		}
		var written int64
		writer := &progressWriter{Writer: io.NewOffsetWriter(file, start), onWrite: func(n int) { written += int64(n); progress(written) }}
		_, err = io.CopyN(writer, resp.Body, expected)
		if err == nil {
			var extra [1]byte
			n, readErr := resp.Body.Read(extra[:])
			if n != 0 {
				err = errors.New("服务器未正确处理分片范围")
			} else if readErr != nil && !errors.Is(readErr, io.EOF) {
				err = readErr
			}
		}
		_ = resp.Body.Close()
		if err == nil {
			return nil
		}
		last = err
	}

	return last
}

type progressWriter struct {
	io.Writer

	onWrite func(int)
}

func (w *progressWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if n > 0 {
		w.onWrite(n)
	}

	return n, err
}

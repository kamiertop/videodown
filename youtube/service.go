// Package youtube implements video, audio and playlist downloads without an external downloader.
package youtube

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/imroc/req/v3"

	"github.com/kamiertop/videodown/internal/ffmpeg"
	"github.com/kamiertop/videodown/internal/mediafile"
	"github.com/kamiertop/videodown/internal/netclient"
	"github.com/kamiertop/videodown/internal/storage"
	"github.com/kamiertop/videodown/youtube/internal/extractor"
)

var (
	errAuthenticatedPlayback = errors.New("YouTube 已确认账号登录，但当前解析器未通过播放器校验")
	videoIDPattern           = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
)

type Format struct {
	ID      int
	Label   string
	Summary string
	Height  int
	Audio   bool
	Mime    string
}

type Video struct {
	ID, Title, Author, Cover string
	Duration                 time.Duration
	Formats                  []Format
	AudioFormats             []Format
}

type Progress struct {
	Phase             string
	Downloaded, Total int64
	Percent           float64
	Speed             float64
}

type History struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Author     string `json:"authorName"`
	Path       string `json:"path"`
	Downloaded string `json:"downloaded"`
	Kind       string `json:"kind,omitempty"`
}

// AccountInfo 汇总已验证登录的账号资料，供账号页展示 Cookie 是否生效。
type AccountInfo struct {
	LoggedIn bool
	Name     string
	Email    string
	Avatar   string
}

var (
	// ErrAccountNetwork 账号验证的网络错误：请求未到达 YouTube 或响应被
	// 中断，与 Cookie 本身是否有效无关，界面应引导检查代理而非换 Cookie。
	ErrAccountNetwork = extractor.ErrAccountNetwork
	// ErrAccountUnverified 表示 YouTube 响应不足以确认登录状态。
	ErrAccountUnverified = extractor.ErrAccountUnverified
	// ErrCookieNotLoggedIn Cookie 已送达 YouTube 但会话未登录。
	ErrCookieNotLoggedIn = extractor.ErrCookieNotLoggedIn
)

type cachedVideo struct {
	client *extractor.Client
	video  *extractor.Video
	at     time.Time
}

type Service struct {
	parseMu      sync.Mutex
	cache        map[string]cachedVideo
	store        *storage.Store
	transport    http.RoundTripper
	networkMu    sync.Mutex
	networkProxy string
	network      *req.Client
	// active 记录正在执行的任务数，供关闭程序前判断是否有任务未完成。
	active atomic.Int64
}

func New(store *storage.Store) *Service { return &Service{store: store} }

// ActiveCount 返回正在执行的任务数；0 表示当前没有任务在进行。
func (s *Service) ActiveCount() int {
	return int(s.active.Load())
}

func (s *Service) DownloadConcurrency() int {
	return max(1, min(10, s.store.Config().Download.Concurrency))
}

func (s *Service) Cookie() string { return s.store.Config().YouTube.Cookie }

func (s *Service) SetCookie(value string) error {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(value), "cookie:") {
		value = strings.TrimSpace(value[len("cookie:"):])
	}
	if strings.ContainsAny(value, "\r\n") {
		return errors.New("请粘贴单行 Cookie 请求头")
	}
	err := s.store.UpdateConfig(func(c *storage.Config) error { c.YouTube.Cookie = value; return nil })
	if err == nil {
		s.parseMu.Lock()
		s.cache = nil
		s.parseMu.Unlock()
	}

	return err
}

func VideoID(input string) (string, error) {
	input = strings.TrimSpace(input)
	if videoIDPattern.MatchString(input) {
		return input, nil
	}
	u, err := url.Parse(input)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", errors.New("请输入有效的 YouTube 视频链接")
	}
	host := strings.ToLower(u.Hostname())
	var id string
	switch host {
	case "youtu.be":
		id = strings.Trim(u.Path, "/")
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
		if u.Path == "/watch" {
			id = u.Query().Get("v")
		} else {
			parts := strings.Split(strings.Trim(u.Path, "/"), "/")
			if len(parts) == 2 && (parts[0] == "shorts" || parts[0] == "embed" || parts[0] == "live") {
				id = parts[1]
			}
		}
	}
	if !videoIDPattern.MatchString(id) {
		return "", errors.New("不支持的 YouTube 链接，请使用单个视频链接")
	}

	return id, nil
}

func (s *Service) client() *extractor.Client {
	return &extractor.Client{Cookie: s.Cookie(), HTTPClient: s.requestClient()}
}

func describe(v *extractor.Video) Video {
	out := Video{ID: v.ID, Title: v.Title, Author: v.Author, Duration: v.Duration}
	if len(v.Thumbnails) > 0 {
		for _, thumb := range v.Thumbnails {
			if thumb.URL != "" {
				out.Cover = thumb.URL
			}
		}
	}
	if out.Cover == "" && v.ID != "" {
		out.Cover = "https://i.ytimg.com/vi/" + v.ID + "/hqdefault.jpg"
	}
	for _, f := range v.Formats {
		if !strings.HasPrefix(f.MimeType, "video/") || (f.URL == "" && f.Cipher == "") {
			continue
		}
		label := formatLabel(f)

		out.Formats = append(out.Formats, Format{ID: f.ItagNo, Label: label, Summary: formatSummary(f), Height: f.Height, Audio: f.AudioChannels > 0, Mime: f.MimeType})
	}
	for _, f := range selectableAudioFormats(v.Formats) {
		out.AudioFormats = append(out.AudioFormats, audioFormat(*f))
	}
	sort.SliceStable(out.Formats, func(i, j int) bool { return out.Formats[i].Height > out.Formats[j].Height })

	return out
}

// formatLabel exposes the stream characteristics rather than just its container.
func formatLabel(f extractor.Format) string {
	media, params, _ := mime.ParseMediaType(f.MimeType)
	codec := params["codecs"]
	for entry := range strings.SplitSeq(codec, ",") {
		entry = strings.TrimSpace(entry)
		switch {
		case strings.HasPrefix(entry, "avc1"), strings.HasPrefix(entry, "avc3"):
			codec = "H.264"
		case strings.HasPrefix(entry, "av01"):
			codec = "AV1"
		case strings.HasPrefix(entry, "vp09"), strings.HasPrefix(entry, "vp9"):
			codec = "VP9"
		case strings.HasPrefix(entry, "hev1"), strings.HasPrefix(entry, "hvc1"):
			codec = "H.265"
		default:
			continue
		}
		break
	}
	if codec == "" {
		codec = "编码未知"
	}
	label := fmt.Sprintf("%dp · %s · %s", f.Height, codec, strings.ToUpper(strings.TrimPrefix(media, "video/")))
	if f.FPS > 0 {
		label += fmt.Sprintf(" · %d帧", f.FPS)
	}
	bitrate := f.AverageBitrate
	if bitrate <= 0 {
		bitrate = f.Bitrate
	}
	if bitrate > 0 {
		label += fmt.Sprintf(" · %.2f Mbps", float64(bitrate)/1e6)
	}
	if f.AudioChannels > 0 {
		label += " · 含音频"
	} else {
		label += " · 需合并音频"
	}
	// The itag distinguishes variants even when YouTube reports identical metadata.
	return label + fmt.Sprintf(" · #%d", f.ItagNo)
}

func (s *Service) Resolve(ctx context.Context, input string) (Video, error) {
	id, err := VideoID(input)
	if err != nil {
		return Video{}, err
	}
	_, raw, err := s.fetchVideo(ctx, id, 0)
	if err != nil {
		return Video{}, s.parseError(err)
	}
	v := describe(raw)
	if len(v.Formats) == 0 && len(v.AudioFormats) == 0 {
		return Video{}, errors.New("未找到可下载的视频格式，可能需要登录或播放器规则已变化")
	}

	return v, nil
}

func (s *Service) History() ([]History, error) {
	rows, err := s.store.HistoryRows("youtube")
	if err != nil {
		return nil, err
	}
	var result []History
	for _, row := range rows {
		var item History
		if json.Unmarshal([]byte(row), &item) == nil {
			result = append(result, item)
		}
	}

	return result, nil
}

// DeleteHistory 删除一个视频的全部下载记录，包括视频、音频和封面；
// 不会删除已经保存到本地的文件。
func (s *Service) DeleteHistory(videoID string) error {
	if strings.TrimSpace(videoID) == "" {
		return errors.New("视频ID为空")
	}

	return s.store.DeleteHistoryPrefix("youtube:downloaded:" + videoID + ":")
}

// DeleteHistoryRecord removes the history entry for one saved file.
func (s *Service) DeleteHistoryRecord(item History) error {
	if strings.TrimSpace(item.ID) == "" {
		return errors.New("视频ID为空")
	}

	return s.store.DeleteHistoryByPath("youtube:downloaded:"+item.ID+":", item.Path)
}

func progressReporter(notify func(Progress)) func(Progress) {
	var progressMu sync.Mutex
	var phase string
	var sampleAt time.Time
	var sampleBytes int64
	var speed float64
	return func(p Progress) {
		progressMu.Lock()
		defer progressMu.Unlock()
		now := time.Now()
		if p.Phase != phase {
			phase = p.Phase
			sampleAt = now
			sampleBytes = 0
			speed = 0
		}
		if elapsed := now.Sub(sampleAt); elapsed >= 250*time.Millisecond {
			speed = float64(p.Downloaded-sampleBytes) / elapsed.Seconds()
			sampleAt = now
			sampleBytes = p.Downloaded
		}
		p.Speed = speed
		if notify != nil {
			notify(p)
		}
	}
}

func (s *Service) downloadedPath(key string) string {
	raw, err := s.store.History(key)
	if err != nil {
		return ""
	}
	var old History
	if json.Unmarshal([]byte(raw), &old) != nil {
		return ""
	}
	if stat, err := os.Stat(old.Path); err == nil && !stat.IsDir() {
		return old.Path
	}
	return ""
}

func (s *Service) Download(ctx context.Context, video Video, formatID int, notify func(Progress)) (_ string, err error) {
	// 与 B 站/抖音一致：任务执行期间计数，供关闭程序前判断是否有任务未完成。
	s.active.Add(1)
	defer s.active.Add(-1)
	emit := progressReporter(notify)
	cfg := s.store.Config()
	if formatID <= 0 {
		formats := video.Formats
		if formatID == -1 {
			formats = video.AudioFormats
		}
		if len(formats) == 0 {
			resolved, resolveErr := s.Resolve(ctx, video.ID)
			if resolveErr != nil {
				return "", resolveErr
			}
			formats = resolved.Formats
			if formatID == -1 {
				formats = resolved.AudioFormats
			}
		}
		if len(formats) == 0 {
			return "", errors.New("没有可下载的对应格式")
		}
		formatID = formats[0].ID
	}
	key := "youtube:downloaded:" + video.ID + fmt.Sprintf(":%d", formatID)
	if cfg.Download.SkipDownloaded {
		if path := s.downloadedPath(key); path != "" {
			emit(Progress{Phase: "已跳过", Percent: 100})
			return path, nil
		}
	}
	emit(Progress{Phase: "正在获取下载地址"})
	client, raw, err := s.fetchVideo(ctx, video.ID, formatID)
	if err != nil {
		return "", s.parseError(err)
	}
	audioFormats := selectableAudioFormats(raw.Formats)
	selected := downloadFormat(raw.Formats, audioFormats, formatID)
	if selected == nil {
		return "", errSelectedFormatUnavailable
	}
	audioOnly := strings.HasPrefix(selected.MimeType, "audio/")
	dir := s.mediaDirectory(cfg.Download, raw.Author)
	name := mediafile.ApplyFilenameTemplate(cfg.Download.FilenameTemplate,
		map[string]string{
			"title":        raw.Title,
			"author":       raw.Author,
			"id":           raw.ID,
			"author_id":    raw.ChannelID,
			"source":       "YouTube",
			"date":         time.Now().Format(time.DateOnly),
			"time":         time.Now().Format(time.TimeOnly),
			"publish_date": raw.PublishDate.Format(time.DateOnly),
		})
	if name == "" || len(name) > 200 {
		name = raw.ID
	}
	ext := ".mp4"
	if strings.Contains(selected.MimeType, "webm") {
		ext = ".webm"
	}
	if audioOnly && strings.Contains(selected.MimeType, "mp4") {
		ext = ".m4a"
	}
	needsMerge := !audioOnly && selected.AudioChannels == 0
	if needsMerge {
		ext = ".mkv"
	}
	targetPath := filepath.Join(dir, name+ext)
	if cfg.Download.SkipDownloaded && mediafile.ExistingVideoFile(targetPath) {
		emit(Progress{Phase: "已跳过", Percent: 100})
		return targetPath, nil
	}
	var audio *extractor.Format
	if needsMerge {
		if len(audioFormats) > 0 {
			audio = audioFormats[0]
		}
		if audio == nil {
			return "", errors.New("未找到配套音频")
		}
		if _, _, err = ffmpeg.CheckContext(ctx, cfg.Download.FFmpegPath); err != nil {
			return "", err
		}
	}
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	temp, err := os.MkdirTemp(dir, ".youtube-")
	if err != nil {
		return "", err
	}

	defer func() {
		err = errors.Join(err, os.RemoveAll(temp))
	}()
	videoPath := filepath.Join(temp, "video"+ext)
	completedPath := videoPath
	err = s.downloadStream(ctx, client, raw, selected, videoPath, func(done, total int64) {
		p := float64(0)
		if total > 0 {
			p = float64(done) / float64(total) * 90
		}
		phase := "下载视频"
		if audioOnly {
			phase = "下载音频"
		}
		emit(Progress{Phase: phase, Downloaded: done, Total: total, Percent: p})
	})
	if err != nil {
		return "", err
	}
	if audio != nil {
		audioPath := filepath.Join(temp, "audio")
		if err = s.downloadStream(ctx, client, raw, audio, audioPath, func(done, total int64) {
			p := float64(90)
			if total > 0 {
				p += float64(done) / float64(total) * 8
			}
			emit(Progress{Phase: "下载音频", Downloaded: done, Total: total, Percent: p})
		}); err != nil {
			return "", err
		}
		emit(Progress{Phase: "合并音视频", Percent: 98})
		completedPath = filepath.Join(temp, "merged"+ext)
		if err = ffmpeg.New(cfg.Download.FFmpegPath).MergeContext(ctx, videoPath, audioPath, completedPath); err != nil {
			return "", err
		}
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	final, err := mediafile.PublishFile(completedPath, targetPath)
	if err != nil {
		return "", err
	}
	kind := "video"
	if audioOnly {
		kind = "audio"
	}
	payload, err := json.Marshal(History{Kind: kind, ID: raw.ID, Title: raw.Title, Author: raw.Author, Path: final, Downloaded: time.Now().UTC().Format(time.RFC3339)})
	if err != nil {
		return final, fmt.Errorf("视频已保存，但历史记录编码失败：%w", err)
	}
	if err = s.store.SaveHistory(key, string(payload)); err != nil {
		return final, fmt.Errorf("视频已保存，但历史记录写入失败：%w", err)
	}
	emit(Progress{Phase: "已完成", Percent: 100})

	return final, nil
}

func (s *Service) mediaDirectory(cfg storage.DownloadConfig, author string) string {
	dir := s.store.DownloadDirectory()
	if cfg.Grouping && cfg.GroupingRule != "none" {
		switch cfg.GroupingRule {
		case "author":
			dir = filepath.Join(dir, mediafile.FileName(author))
		case "source":
			dir = filepath.Join(dir, "YouTube")
		case "author_source":
			dir = filepath.Join(dir, mediafile.FileName(author), "YouTube")
		case "date":
			dir = filepath.Join(dir, time.Now().Format(time.DateOnly))
		}
	}

	return dir
}

var errSelectedFormatUnavailable = errors.New("所选画质已不可用，请重新解析")

// fetchVideo prefers a guest session. Only account-restricted content or a
// previously selected format missing from the guest response can use the cookie.
func (s *Service) fetchVideo(ctx context.Context, id string, formatID int) (*extractor.Client, *extractor.Video, error) {
	s.parseMu.Lock()
	defer s.parseMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	account := s.client()
	guest := &extractor.Client{HTTPClient: account.HTTPClient}
	client, video, err := s.fetchVideoSession(ctx, guest, id, formatID)
	if err == nil || account.Cookie == "" {
		return client, video, err
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, nil, ctxErr
	}
	if !requiresAccount(err) && !errors.Is(err, errSelectedFormatUnavailable) {
		return nil, nil, err
	}
	client, video, accountErr := s.fetchVideoSession(ctx, account, id, formatID)
	if accountErr != nil {
		if loggedIn, known := account.AccountState(); known && loggedIn && !errors.Is(accountErr, errSelectedFormatUnavailable) {
			accountErr = fmt.Errorf("%w：%w", errAuthenticatedPlayback, accountErr)
		}
	}

	return client, video, accountErr
}

func (s *Service) fetchVideoSession(ctx context.Context, client *extractor.Client, id string, formatID int) (*extractor.Client, *extractor.Video, error) {
	key := fmt.Sprintf("%s:%x", id, sha256.Sum256([]byte(client.Cookie+"\x00"+s.proxyKey())))
	if hit, ok := s.cache[key]; ok && time.Since(hit.at) < 5*time.Minute {
		if formatID != 0 && downloadFormat(hit.video.Formats, selectableAudioFormats(hit.video.Formats), formatID) == nil {
			return nil, nil, errSelectedFormatUnavailable
		}

		return hit.client.Clone(), hit.video, nil
	}
	video, err := client.GetVideoContext(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if !usableFormats(video) {
		return nil, nil, errors.New("播放器未提供可下载的直链格式，当前精简解析器尚不支持该响应")
	}
	if s.cache == nil {
		s.cache = make(map[string]cachedVideo)
	}
	if _, exists := s.cache[key]; !exists && len(s.cache) >= 8 {
		var oldest string
		var at time.Time
		for k, v := range s.cache {
			if at.IsZero() || v.at.Before(at) {
				oldest, at = k, v.at
			}
		}
		delete(s.cache, oldest)
	}
	s.cache[key] = cachedVideo{client: client.Clone(), video: video, at: time.Now()}
	if formatID != 0 && downloadFormat(video.Formats, selectableAudioFormats(video.Formats), formatID) == nil {
		return nil, nil, errSelectedFormatUnavailable
	}

	return client, video, nil
}

func requiresAccount(err error) bool {
	if errors.Is(err, extractor.ErrVideoPrivate) {
		return true
	}
	if !errors.Is(err, extractor.ErrLoginRequired) {
		return false
	}
	var status *extractor.PlayabilityStatusError

	return !errors.As(err, &status) || !strings.Contains(strings.ToLower(status.Reason), "not a bot")
}

// Account 验证已保存的 Cookie 并返回当前登录账号的资料；Cookie 未设置或
// 未生效时返回错误，账号页据此给出明确提示。
func (s *Service) Account(ctx context.Context) (AccountInfo, error) {
	if s.Cookie() == "" {
		return AccountInfo{}, errors.New("未设置 Cookie")
	}
	account, err := s.client().GetAccountContext(ctx)
	if err != nil {
		return AccountInfo{}, err
	}

	return AccountInfo{LoggedIn: account.LoggedIn, Name: account.Name, Email: account.Email, Avatar: account.Avatar}, nil
}

func (s *Service) parseError(err error) error {
	if errors.Is(err, errAuthenticatedPlayback) {
		return fmt.Errorf("%w。Cookie 有效，无需重复填写；当前精简解析器尚未支持该播放器响应", err)
	}
	if errors.Is(err, errSelectedFormatUnavailable) {
		return err
	}
	var status *extractor.PlayabilityStatusError
	if errors.As(err, &status) && strings.Contains(strings.ToLower(status.Reason), "page needs to be reloaded") {
		return fmt.Errorf("YouTube 未通过当前客户端的播放校验：%s", status.Reason)
	}
	if requiresAccount(err) {
		if s.Cookie() != "" {
			return fmt.Errorf("YouTube 拒绝了账号访问：%w。请在账号页检查 Cookie 和账号权限", err)
		}

		return fmt.Errorf("此内容需要 YouTube 账号：%w，可在账号页填写 Cookie", err)
	}
	if errors.Is(err, extractor.ErrLoginRequired) {
		return fmt.Errorf("YouTube 要求验证当前网络：%w。请确认程序与浏览器使用相同的网络出口", err)
	}

	return fmt.Errorf("YouTube 解析失败：%w", err)
}

func formatSummary(f extractor.Format) string {
	parts := strings.Split(formatLabel(f), " · ")
	summary := strings.Join(parts[:min(2, len(parts))], " · ")
	if f.FPS > 30 {
		summary += fmt.Sprintf(" · %d帧", f.FPS)
	}

	return summary
}

func (s *Service) proxySettings() (string, bool) {
	config := s.store.Config().YouTube
	value, _ := netclient.NormalizeProxy(config.Proxy)
	if value == "" {
		value = netclient.DefaultProxy
	}

	return value, config.ProxyEnabled
}

func (s *Service) Proxy() string {
	value, _ := s.proxySettings()
	return value
}

func (s *Service) ProxyEnabled() bool {
	_, enabled := s.proxySettings()
	return enabled
}

func (s *Service) proxyKey() string {
	value, enabled := s.proxySettings()
	return fmt.Sprintf("%t:%s", enabled, value)
}

func (s *Service) SetProxy(raw string, enabled bool) error {
	proxy, err := netclient.NormalizeProxy(raw)
	if err != nil {
		return err
	}
	if proxy == "" {
		proxy = netclient.DefaultProxy
	}
	if err = s.store.UpdateConfig(func(c *storage.Config) error { c.YouTube.Proxy = proxy; c.YouTube.ProxyEnabled = enabled; return nil }); err != nil {
		return err
	}
	s.parseMu.Lock()
	s.cache = nil
	s.parseMu.Unlock()

	return nil
}

func (s *Service) requestClient() *req.Client {
	proxy, enabled := s.proxySettings()
	key := fmt.Sprintf("%t:%s", enabled, proxy)
	s.networkMu.Lock()
	defer s.networkMu.Unlock()
	if s.network == nil || s.networkProxy != key {
		if s.network != nil {
			s.network.GetClient().CloseIdleConnections()
		}
		s.network = netclient.NewWithProxy(proxy, enabled, 30*time.Second, s.transport)
		s.networkProxy = key
	}

	return s.network
}

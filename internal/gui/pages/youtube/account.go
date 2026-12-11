package youtube

import (
	"context"
	"errors"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/imagecache"
	"github.com/kamiertop/videodown/internal/gui/tokens"
	yt "github.com/kamiertop/videodown/youtube"
)

const cookieWikiURL = "https://github.com/yt-dlp/yt-dlp/wiki/Extractors#exporting-youtube-cookies"

func (s *State) accountPage(scroll *ui.ScrollState) {
	viewport := ui.Current().Size()
	const twoColumnWidth = 960
	compact := func() bool { return viewport.Get().Width < twoColumnWidth }
	components.ScrollArea(scroll, components.ScrollAreaOptions{}, func() {
		ui.Column().Label("YouTube 账号页面").Style(tokens.FullWidth, tokens.PageContent).Children(func() {
			cookieExpiryNotice()
			ui.Row().Key("account-panels").Style(tokens.FullWidth, mygostyle.Wrap(true), mygostyle.Align(mygostyle.Start), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
				editor := ui.Column().Key("login").Style(mygostyle.MinWidth(0))
				editor.Style(mygostyle.Dynamic(func() mygostyle.Attr {
					if compact() {
						return mygostyle.Of(mygostyle.Width(mygostyle.Fill), mygostyle.Shrink(0))
					}

					return mygostyle.Grow(1)
				}))
				editor.Children(func() { s.cookieEditor() })

				sidebar := ui.Column().Key("sidebar").Style(mygostyle.MinWidth(0), mygostyle.NoShrink(true), mygostyle.Gap(tokens.SpaceMedium))
				sidebar.Style(mygostyle.Width(func() mygostyle.Length {
					if compact() {
						return mygostyle.Fill
					}

					return mygostyle.Px(min(400, viewport.Get().Width*.34))
				}))
				sidebar.Children(func() {
					cookieGuide()
					s.accountProxySettings()
				})
			})
		})
	}).Key("account-scroll").Style(tokens.FlexFill)
}

func cookieExpiryNotice() {
	ui.Row().Style(
		tokens.FullWidth,
		mygostyle.Padding(tokens.SpaceMedium),
		mygostyle.Gap(tokens.SpaceMedium),
		mygostyle.Align(mygostyle.Start),
		mygostyle.Radius(tokens.RadiusPanel),
		mygostyle.Background(mygostyle.Palette.
			Selection),
		mygostyle.BorderWidth(tokens.BorderWidth),
		mygostyle.BorderColor(mygostyle.Palette.
			Accent.Alpha(0.5)),
	).Children(func() {
		ui.Icon(icons.Must("info")).Style(mygostyle.Width(20), mygostyle.Height(20), mygostyle.NoShrink(true), mygostyle.TextColor(mygostyle.Palette.Accent))
		ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(4)).Children(func() {
			ui.Text("Cookie 可能很快失效").Style(mygostyle.Width(mygostyle.Fill), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.TextColor(mygostyle.Palette.Accent))
			ui.Text("YouTube 可能在浏览器继续使用时轮换登录 Cookie。刷新帐号失效时，可能需要重新粘贴最新的 Cookie").Style(mygostyle.Width(mygostyle.Fill))
		})
	})
}

func (s *State) cookieEditor() {
	panel("Cookie 设置", func() {
		ui.Column().Style(tokens.FullWidth, mygostyle.Padding(tokens.SpaceLarge), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
			ui.Text("登录 Cookie").Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.FontSize(tokens.Font(tokens.FontTitle)))
			ui.DynamicOn(s.accountRevision.Get, func(_ uint64) { s.accountStatus() })
			// The editor edits the State's draft, so it survives rebuilds.
			cookie := s.cookie
			components.TextArea(cookie, components.TextAreaOptions{
				Label:       "YouTube Cookie",
				Placeholder: "粘贴单行 Cookie 请求头；留空保存可清除",
				MinHeight:   230,
				MaxHeight:   300,
				Disabled:    s.busy || s.api == nil,
			}).Key("cookie-input").Style(mygostyle.Width(mygostyle.Fill)).Disabled(func() bool { s.accountRevision.Get(); return s.busy || s.api == nil })
			ui.DynamicOn(s.accountRevision.Get, func(_ uint64) {
				ui.Row().Style(tokens.FullWidth, mygostyle.Wrap(true), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
					components.Button("保存并验证", components.ButtonOptions{Variant: components.ButtonPrimary, Loading: s.busy, Disabled: s.busy || s.proxyBusy || s.api == nil}).Key("save-cookie").OnClick(s.saveCookie)
					if s.cookieSaved {
						components.Button("刷新账号", components.ButtonOptions{Variant: components.ButtonOutline, Loading: s.accountBusy, Disabled: s.accountBusy || s.busy || s.proxyBusy || s.api == nil}).Key("refresh-account").OnClick(s.checkAccount)
					}
				})
				if s.authMessage != "" {
					components.Muted(s.authMessage)
				}
			})
		})
	})
}

func cookieGuide() {
	c := ui.Current()
	panel("Cookie 使用说明", func() {
		ui.Column().Style(tokens.FullWidth, mygostyle.Padding(tokens.SpaceLarge), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			ui.Text("普通公开视频和公开播放列表无需 Cookie").Style(mygostyle.Width(mygostyle.Fill), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			ui.Text("即使保存了 Cookie，也会优先以访客身份解析。私人播放列表、会员专属或年龄限制内容可能需要登录。").Style(mygostyle.Width(mygostyle.Fill))
			components.Muted("需要登录时，按指南在独立的无痕窗口登录 YouTube，从网络面板复制 YouTube 请求的单行 Cookie 值。关闭无痕窗口后，在这里保存并验证。")
			components.Button("查看 yt-dlp Cookie 导出指南", components.ButtonOptions{Variant: components.ButtonOutline}).Key("wiki").
				OnClick(func() { c.OpenURL(cookieWikiURL) })
		})
	})
}

func (s *State) accountProxySettings() {
	disabled := func() bool {
		s.accountRevision.Get()
		s.queueRevision.Get()
		s.playlistRevision.Get()

		return s.busy || s.playlistLoading || s.detailsInFlight > 0 || s.readyCount() > 0 || s.PendingDownloadCount() > 0 || s.api == nil
	}
	panel("YouTube 代理设置", func() {
		ui.Column().Style(tokens.FullWidth, mygostyle.Padding(tokens.SpaceLarge), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
				ui.Text("代理服务器").Style(mygostyle.Grow(1), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
				enabled := ui.NewSignal(s.proxyEnabled)
				ui.Watch(s.accountRevision.Get, func(_, _ uint64) { enabled.Set(s.proxyEnabled) })
				components.SettingsSwitch(enabled, "启用 YouTube 代理", components.SwitchOptions{}).Key("proxy-enabled").Disabled(disabled).OnChange(func() { s.proxyEnabled = enabled.Get(); s.saveProxy() })
			})
			field, editor, draft := roundedInput(&s.proxy, "YouTube 代理服务器", "http://127.0.0.1:7890", false)
			ui.Watch(s.accountRevision.Get, func(_, _ uint64) { draft.Set(s.proxy) })
			field.Style(mygostyle.Width(mygostyle.Fill)).Disabled(disabled)
			editor.OnChange(s.scheduleProxySave)
			editor.OnSubmit(s.saveProxy)
			components.Muted("支持 HTTP、HTTPS 和 SOCKS5，修改后自动保存。关闭后仅 YouTube 改为直连。")
			ui.DynamicOn(func() string { s.accountRevision.Get(); return s.proxyMessage }, func(message string) {
				if message != "" {
					components.Muted(message)
				}
			})
		})
	})
}

// accountStatus 汇总 Cookie 验证状态：登录账号卡（头像、昵称、邮箱）、
// 验证失败原因或待验证提示，替换 Cookie 后会显示新账号信息。
func (s *State) accountStatus() {
	switch {
	case s.accountBusy:
		components.Spinner(components.SpinnerOptions{Size: 14, Label: "正在验证 Cookie", ShowLabel: true})
	case s.account.LoggedIn:
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceLarge)).Children(func() {
			if s.account.Avatar != "" || s.account.Name != "" || s.account.Email != "" {
				s.accountAvatarView(tokens.ProfileAvatarSize)
			}
			ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(4)).Children(func() {
				if s.account.Name != "" {
					ui.Text(s.account.Name).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxLines(1), mygostyle.FontSize(tokens.Font(tokens.FontTitle)), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
				}
				if s.account.Email != "" {
					components.Muted(s.account.Email)
				}
				ui.Textf("Cookie 有效，已登录（%s 验证）", s.accountCheckedAt.Format("15:04:05")).Style(mygostyle.TextColor(mygostyle.Palette.Accent))
			})
		})
	case s.accountError != nil:
		ui.Text("Cookie 验证失败："+s.accountError.Error()).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxLines(3), mygostyle.TextColor(mygostyle.Palette.Danger))
		if errors.Is(s.accountError, yt.ErrAccountNetwork) {
			// 请求未到达 YouTube：与 Cookie 无效无关，引导检查网络出口。
			// 直连失败有两条出路：开启 TUN（程序直连会透明经过虚拟网卡），
			// 或启用与浏览器相同的应用层代理。
			hint := "程序当前直连 YouTube；可开启代理软件的 TUN（虚拟网卡）模式，或在此启用与浏览器相同的代理后重试"
			if s.proxyEnabled {
				hint = "当前已通过代理连接 YouTube，请确认代理可用后重试"
			}
			components.Muted(hint)
		} else if errors.Is(s.accountError, yt.ErrCookieNotLoggedIn) {
			components.Muted("请从已登录的浏览器重新复制 Cookie 后保存")
		}
	case s.cookieSaved:
		components.Muted("已设置 Cookie（尚未验证）")
	default:
		components.Muted("未设置 Cookie")
	}
}

// accountAvatarView 渲染圆形账号头像：加载中显示转圈，失败可重试。
func (s *State) accountAvatarView(size float32) {
	ui.Box().Label("YouTube 账号头像").Style(mygostyle.Width(size), mygostyle.Height(size), tokens.ImageFrame, mygostyle.Radius(size/2)).Children(func() {
		switch {
		case s.accountAvatar != nil:
			components.CoverImage(s.accountAvatar)
		case s.accountAvatarLoading:
			components.Spinner(components.SpinnerOptions{Size: 16, Label: "正在加载头像"})
		case s.accountAvatarError != "":
			components.Button("", components.ButtonOptions{Variant: components.ButtonGhost, Icon: icons.Must("refresh-cw"), Label: "重试账号头像"}).Key("retry-account-avatar").Style(mygostyle.Width(28), mygostyle.Height(28), mygostyle.MinWidth(28), mygostyle.Padding(0)).Tooltip(s.accountAvatarError).OnClick(func() {
				s.accountAvatarError = ""
				s.loadAccountAvatar()
			})
		default:
			components.ThumbnailPlaceholder(icons.Must("user"))
		}
	})
}

// loadAccountAvatar 用代理感知的图片客户端加载账号头像（与封面同一管线）。
func (s *State) loadAccountAvatar() {
	target := s.account.Avatar
	if target == "" || s.runtime.Image == nil || s.accountAvatarLoading || s.stopped {
		return
	}
	if strings.HasPrefix(target, "//") {
		target = "https:" + target
	}
	s.accountAvatarLoading = true
	s.accountAvatarError = ""
	s.accountAvatarGeneration++
	generation, ctx, client := s.accountAvatarGeneration, s.ctx, s.imageClient
	var bitmap *ui.Bitmap
	s.runtime.Image(func() error {
		var err error
		loadCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		if client != nil {
			bitmap, err = imagecache.LoadThumbnailWithClient(loadCtx, client, target, "https://www.youtube.com/")
		} else {
			bitmap, err = imagecache.LoadThumbnail(loadCtx, target, "https://www.youtube.com/")
		}

		return err
	}, func(err error) {
		if s.stopped || s.accountAvatarGeneration != generation {
			return
		}
		s.accountAvatarLoading = false
		defer s.accountRevision.Update(func(v uint64) uint64 { return v + 1 })
		if err != nil {
			s.accountAvatarError = "头像加载失败，点击重试"
			return
		}
		s.accountAvatar = bitmap
	})
}

package bilibili

import (
	"fmt"
	"strconv"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

type profileView struct {
	loggedIn, checking, loggingOut bool
	failure, name, face, sign, vip string
	mid                            uint64
	level                          uint8
	qr                             *ui.Bitmap
	expired, loaded, loading       bool
	status, qrError                string
}

func (s *State) profile() {
	ui.DynamicOn(func() profileView {
		s.resourceRevision.Get()
		a := &s.auth
		v := profileView{loggedIn: a.loggedIn, checking: a.checking, loggingOut: a.loggingOut, failure: a.error}
		if a.loggedIn {
			v.name, v.face, v.sign = a.account.Name, a.account.Face, a.account.Sign
			v.mid, v.level = a.account.Mid, a.account.Level
			v.vip = s.profileVIP()
		} else {
			v.qr, v.expired, v.loaded, v.loading = a.qrImage, a.qrExpired, a.qr.Loaded, a.qr.Loading
			v.status, v.qrError = a.qrStatus, a.qr.Error
		}
		return v
	}, s.profileContent)
}

func (s *State) profileContent(v profileView) {
	if v.checking {
		empty("正在读取账号信息", "loader-circle")
		return
	}
	ui.Column().Style(tokens.FillWidth, mygostyle.Grow(1), tokens.Center, mygostyle.Padding(16, 0)).
		Children(func() {
			maximum := tokens.ProfileLoginMaxWidth
			if v.loggedIn {
				maximum = tokens.ProfileCardMaxWidth
			}
			ui.Column().Style(tokens.FillWidth, mygostyle.MaxWidth(maximum)).
				Children(func() {
					if v.loggedIn {
						s.loggedInProfile(v)
					} else {
						s.loginProfile(v)
					}
				})
		})
}

func (s *State) loggedInProfile(v profileView) {
	panel("账号资料", func() {
		ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceXLarge), mygostyle.Gap(tokens.SpaceXLarge)).Children(func() {
			ui.Row().Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceLarge)).Children(func() {
				s.image(v.face, tokens.ProfileAvatarSize, tokens.ProfileAvatarSize, true)
				ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(4)).Children(func() {
					caption("当前登录账号")
					name := v.name
					if name == "" {
						name = "哔哩哔哩账号"
					}
					ui.Text(name).Style(tokens.FillWidth, mygostyle.MaxLines(1), mygostyle.FontSize(tokens.Font(tokens.FontTitle)), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightBold)))
					caption(fmt.Sprintf("Lv.%d", v.level))
				})
			})
			vip := v.vip
			ui.Box().Style(mygostyle.Columns(mygostyle.Repeat(3, mygostyle.Fr(1))), tokens.FillWidth, mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
				profileFact("签名", v.sign)
				profileFact("会员状态", vip)
				profileFact("UID", strconv.FormatUint(v.mid, 10))
			})
			s.errorRow(v.failure, s.checkAccount)
			ui.Row().Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceSmall), mygostyle.Justify(mygostyle.End)).Children(func() {
				button("刷新资料", components.ButtonOptions{Variant: components.ButtonOutline, Loading: v.checking}).OnClick(s.checkAccount)
				button("退出登录", components.ButtonOptions{Variant: components.ButtonDanger, Loading: v.loggingOut}).OnClick(s.logout)
			})
		})
	})
}

func profileFact(label, value string) {
	if value == "" {
		value = "暂无"
	}

	ui.Column().Style(mygostyle.MinWidth(0), mygostyle.MinHeight(tokens.ProfileFactHeight), mygostyle.Padding(tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceSmall), mygostyle.Radius(tokens.RadiusPanel), mygostyle.Background(mygostyle.Palette.
		Background)).Children(func() {
		ui.Text(label).Style(tokens.FillWidth, mygostyle.TextColor(mygostyle.Palette.TextMuted))
		ui.Text(value).Style(tokens.FillWidth, mygostyle.MaxLines(3), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
	})
}

func (s *State) loginProfile(v profileView) {
	panel("账号登录", func() {
		ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceXLarge), mygostyle.Gap(20), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Text("扫码登录").Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			ui.Column().Style(mygostyle.Width(tokens.QRCodeSize), mygostyle.Height(tokens.QRCodeSize), tokens.Center, mygostyle.Gap(tokens.SpaceMedium), mygostyle.Radius(tokens.RadiusPanel), mygostyle.BorderWidth(tokens.BorderWidth), mygostyle.BorderColor(mygostyle.Palette.Border), mygostyle.Background(mygostyle.RGB(255, 255, 255))).Children(func() {
				if v.qr != nil && !v.expired {
					ui.Image(v.qr).Style(mygostyle.Width(tokens.QRCodeSize), mygostyle.Height(tokens.QRCodeSize))
				} else {
					ui.Icon(icons.Must("maximize")).Style(mygostyle.Width(48), mygostyle.Height(48), mygostyle.TextColor(mygostyle.Palette.TextMuted))
					text := "二维码待获取"
					if v.expired {
						text = "二维码已过期"
					}
					caption(text)
				}
			})
			if v.status != "" {
				caption(v.status)
			}
			label := "获取登录二维码"
			if v.loaded {
				label = "刷新二维码"
			}
			button(label, components.ButtonOptions{Variant: components.ButtonOutline, Icon: icons.Must("refresh-cw"), Loading: v.loading, Disabled: s.api == nil}).OnClick(s.newQRCode)
			s.errorRow(v.qrError, s.newQRCode)
			s.errorRow(v.failure, s.checkAccount)
		})
	})
}

func (s *State) errorRow(message string, retry func()) {
	if message == "" {
		return
	}
	ui.Row().Style(tokens.FillWidth, mygostyle.Wrap(true), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
		ui.Text(message).Style(tokens.FlexFillX, mygostyle.TextColor(mygostyle.Palette.Danger))
		if retry != nil {
			button("重试", components.ButtonOptions{Variant: components.ButtonGhost}).OnClick(retry)
		}
	})
}

func (s *State) requiresLogin(navigate func(string)) bool {
	if s.auth.loggedIn || s.api == nil {
		return false
	}
	panel("登录提示", func() {
		ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceXLarge), mygostyle.Gap(tokens.SpaceMedium), tokens.Center).Children(func() {
			caption("请先登录哔哩哔哩账号")
			button("前往账号", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() { navigate("/bilibili/profile") })
		})
	})

	return true
}

func (s *State) profileVIP() string {
	vip := s.auth.account.Vip
	if vip.Status != 1 || vip.Type <= 0 {
		return "普通用户"
	}
	if vip.Label.Text == "" {
		return "大会员"
	}
	return vip.Label.Text
}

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

func (s *State) profile() {
	if s.auth.checking {
		empty("正在读取账号信息", "loader-circle")
		return
	}
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Padding(16, 0)).
		Children(func() {
			maximum := tokens.ProfileLoginMaxWidth
			if s.auth.loggedIn {
				maximum = tokens.ProfileCardMaxWidth
			}
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxWidth(maximum)).
				Children(func() {
					if s.auth.loggedIn {
						s.loggedInProfile()
					} else {
						s.loginProfile()
					}
				})
		})
}

func (s *State) loggedInProfile() {
	panel("账号资料", func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(tokens.SpaceXLarge), mygostyle.Gap(tokens.SpaceXLarge)).Children(func() {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceLarge)).Children(func() {
				s.image(s.auth.account.Face, tokens.ProfileAvatarSize, tokens.ProfileAvatarSize, true)
				ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(4)).Children(func() {
					caption("当前登录账号")
					name := s.auth.account.Name
					if name == "" {
						name = "哔哩哔哩账号"
					}
					ui.Text(name).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxLines(1), mygostyle.FontSize(tokens.Font(tokens.FontTitle)), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightBold)))
					caption(fmt.Sprintf("Lv.%d", s.auth.account.Level))
				})
			})
			vip := "普通用户"
			if s.auth.account.Vip.Status == 1 && s.auth.account.Vip.Type > 0 {
				vip = s.auth.account.Vip.Label.Text
				if vip == "" {
					vip = "大会员"
				}
			}
			ui.Box().Style(mygostyle.Columns(mygostyle.Repeat(3, mygostyle.Fr(1))), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
				profileFact("签名", s.auth.account.Sign)
				profileFact("会员状态", vip)
				profileFact("UID", strconv.FormatUint(s.auth.account.Mid, 10))
			})
			s.errorRow(s.auth.error, s.checkAccount)
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceSmall), mygostyle.Justify(mygostyle.End)).Children(func() {
				button("刷新资料", components.ButtonOptions{Variant: components.ButtonOutline, Loading: s.auth.checking}).OnClick(s.checkAccount)
				button("退出登录", components.ButtonOptions{Variant: components.ButtonDanger, Loading: s.auth.loggingOut}).OnClick(s.logout)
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
		ui.Text(label).Style(mygostyle.Width(mygostyle.Fill), mygostyle.TextColor(mygostyle.Palette.TextMuted))
		ui.Text(value).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxLines(3), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
	})
}

func (s *State) loginProfile() {
	panel("账号登录", func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(tokens.SpaceXLarge), mygostyle.Gap(20), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Text("扫码登录").Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			ui.Column().Style(mygostyle.Width(tokens.QRCodeSize), mygostyle.Height(tokens.QRCodeSize), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Gap(tokens.SpaceMedium), mygostyle.Radius(tokens.RadiusPanel), mygostyle.BorderWidth(tokens.BorderWidth), mygostyle.BorderColor(mygostyle.Palette.Border), mygostyle.Background(mygostyle.RGB(255, 255, 255))).Children(func() {
				if s.auth.qrImage != nil && !s.auth.qrExpired {
					ui.Image(s.auth.qrImage).Style(mygostyle.Width(tokens.QRCodeSize), mygostyle.Height(tokens.QRCodeSize))
				} else {
					ui.Icon(icons.Must("maximize")).Style(mygostyle.Width(48), mygostyle.Height(48), mygostyle.TextColor(mygostyle.Palette.TextMuted))
					text := "二维码待获取"
					if s.auth.qrExpired {
						text = "二维码已过期"
					}
					caption(text)
				}
			})
			if s.auth.qrStatus != "" {
				caption(s.auth.qrStatus)
			}
			label := "获取登录二维码"
			if s.auth.qr.Loaded {
				label = "刷新二维码"
			}
			button(label, components.ButtonOptions{Variant: components.ButtonOutline, Icon: icons.Must("refresh-cw"), Loading: s.auth.qr.Loading, Disabled: s.api == nil}).OnClick(s.newQRCode)
			s.errorRow(s.auth.qr.Error, s.newQRCode)
			s.errorRow(s.auth.error, s.checkAccount)
		})
	})
}

func (s *State) errorRow(message string, retry func()) {
	if message == "" {
		return
	}
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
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
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(tokens.SpaceXLarge), mygostyle.Gap(tokens.SpaceMedium), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
			caption("请先登录哔哩哔哩账号")
			button("前往账号", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() { navigate("/bilibili/profile") })
		})
	})

	return true
}

package douyin

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/douyin/model"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

const followSearchDelay = 450 * time.Millisecond

func (s *State) syncFollowSearch() {
	query := strings.TrimSpace(s.followSearchInput.Peek())
	if query == s.followQuery {
		return
	}
	if s.cancelFollowSearch != nil {
		s.cancelFollowSearch()
		s.cancelFollowSearch = nil
	}
	s.followQuery = query
	s.followResults.seq++
	s.followResults = resource[[]model.SearchFollowResponse]{seq: s.followResults.seq}
	s.followGeneration++
	s.followAutoPending = false
	s.scroll("authors").ScrollTo(0, 0)
	s.followSearchPending = query != ""
	if query == "" {
		return
	}
	epoch, generation, path := s.epoch, s.followGeneration, s.activePath
	run := func() {
		if s.stopped || s.epoch != epoch || s.followGeneration != generation || s.activePath != path || strings.TrimSpace(s.followSearchInput.Peek()) != query {
			return
		}
		s.followSearchPending = false
		s.searchFollows()
	}
	if s.runtime.After != nil {
		s.cancelFollowSearch = s.runtime.After(followSearchDelay, run)
	} else {
		run()
	}
}

func (s *State) searchFollows() {
	query := strings.TrimSpace(s.followSearchInput.Peek())
	if query == "" || s.api == nil {
		return
	}
	if s.cancelFollowSearch != nil {
		s.cancelFollowSearch()
		s.cancelFollowSearch = nil
	}
	s.followSearchPending = false
	api := s.api
	load(s, &s.followResults, func() ([]model.SearchFollowResponse, error) { return api.SearchFollow(query) }, nil)
}

func (s *State) maybeMoreFollows() {
	if s.runtime.After == nil {
		return
	}
	scroll := s.scroll("authors")
	nearEnd := func() bool {
		end := scroll.MaxY()
		return end <= 0 || scroll.Y()+tokens.DynamicAutoLoadThreshold >= end
	}
	ui.Effect(func() {
		if !nearEnd() || s.followAutoPending || !s.follows.Loaded || s.follows.Loading || s.follows.Error != "" || !s.follows.Data.HasMore || strings.TrimSpace(s.followSearchInput.Peek()) != "" {
			return
		}
		s.followAutoPending = true
		epoch, generation, path := s.epoch, s.followGeneration, s.activePath
		s.runtime.After(0, func() {
			if s.stopped || s.epoch != epoch || s.followGeneration != generation {
				return
			}
			s.followAutoPending = false
			if s.activePath == path && strings.TrimSpace(s.followSearchInput.Peek()) == "" && nearEnd() {
				s.loadFollows(true)
			}
		})
	})
}

func (s *State) authorsPage(navigate func(string)) {
	c := ui.Current()
	// The draft is the State's signal; a change debounces into a new search.
	ui.Watch(s.followSearchInput.Get, func(_, _ string) { s.syncFollowSearch() })
	panel("抖音用户工具栏", func() {
		ui.Row().Style(tokens.Toolbar, mygostyle.Wrap(true)).Children(func() {
			ui.Text(func() string {
				s.resourceRevision.Get()
				return fmt.Sprintf("我的关注 · %d", s.follows.Data.Total)
			}).Style(mygostyle.NoShrink(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			button("刷新", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() {
				if strings.TrimSpace(s.followSearchInput.Get()) != "" {
					s.searchFollows()
				} else {
					s.loadFollows(false)
				}
			})
			field(s.followSearchInput, "搜索已关注用户", "搜索已关注的昵称 / 抖音号", nil, true).
				Style(mygostyle.Grow(1), mygostyle.MinWidth(180))
			field(s.authorInput, "抖音用户主页", "输入用户主页链接或 sec_uid", func() { s.findAuthor(navigate) }, true).
				Style(mygostyle.Grow(1), mygostyle.MinWidth(200))
			button("解析", components.ButtonOptions{Variant: components.ButtonPrimary}).OnClick(func() { s.findAuthor(navigate) })
		})
	})
	type followError struct {
		searching bool
		message   string
	}
	ui.DynamicOn(func() followError {
		s.resourceRevision.Get()
		if strings.TrimSpace(s.followSearchInput.Get()) != "" {
			return followError{true, s.followResults.Error}
		}

		return followError{false, s.follows.Error}
	}, func(err followError) {
		if err.searching {
			s.errorRow(err.message, s.searchFollows)
		} else {
			s.errorRow(err.message, func() { s.loadFollows(s.follows.Loaded) })
		}
	})
	components.ScrollArea(s.scroll("authors"), components.ScrollAreaOptions{}, func() {
		type authorCardData struct {
			uid, name, signature, avatar string
		}
		ui.Column().
			Style(tokens.FillWidth, mygostyle.Padding(0, tokens.ScrollbarGutter, tokens.SpaceMedium, 0), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
			columnsStyle := func() mygostyle.Attr {
				width := c.Size().Get().Width
				columns := max(1, min(tokens.AuthorGridMaxColumns, int((width-tokens.PlatformNavWidth-2*tokens.PagePadding)/tokens.AuthorCardMinWidth)))
				return mygostyle.Columns(mygostyle.Repeat(columns, mygostyle.Fr(1)))
			}
			ui.Box().
				Style(mygostyle.Dynamic(columnsStyle), tokens.FillWidth, mygostyle.Gap(tokens.SpaceMedium)).
				Children(func() {
					ui.For(
						func() []authorCardData {
							s.resourceRevision.Get()
							if strings.TrimSpace(s.followSearchInput.Get()) != "" {
								cards := make([]authorCardData, 0, len(s.followResults.Data))
								for _, user := range s.followResults.Data {
									cards = append(cards, authorCardData{user.SecUid, user.NickName, user.ShortID, user.AvatarURI})
								}

								return cards
							}
							cards := make([]authorCardData, 0, len(s.follows.Data.Followings))
							for _, user := range s.follows.Data.Followings {
								cards = append(cards, authorCardData{user.SecUid, user.Nickname, user.Signature, first(user.AvatarThumb.UrlList)})
							}
							return cards
						},
						func(card authorCardData) authorCardData { return card }, func(card authorCardData) {
							s.authorCard(card.uid, card.name, card.signature, card.avatar, navigate)
						},
					)
				})
			ui.DynamicOn(func() string {
				s.resourceRevision.Get()
				searching := strings.TrimSpace(s.followSearchInput.Get()) != ""
				switch {
				case searching && (s.followSearchPending || s.followResults.Loading):
					return "searching"
				case searching && s.followResults.Loaded && len(s.followResults.Data) == 0:
					return "no-match"
				case !searching && s.follows.Loading:
					return "loading"
				case !searching && s.follows.Loaded && len(s.follows.Data.Followings) == 0:
					return "empty"
				}
				return ""
			}, func(state string) {
				switch state {
				case "searching":
					components.Spinner(components.SpinnerOptions{Size: 16, Label: "正在搜索关注", ShowLabel: true})
				case "no-match":
					empty("未找到匹配的关注用户")
				case "loading":
					components.Spinner(components.SpinnerOptions{Size: 16, Label: "正在加载关注用户", ShowLabel: true})
				case "empty":
					empty("暂无关注用户")
				}
			})
		})
	}).
		Key("authors").
		HighlightText(components.SearchHighlight(s.followSearchInput.Get)).
		Style(tokens.FlexFillY)
	ui.Dynamic(func() {
		s.resourceRevision.Get()
		if strings.TrimSpace(s.followSearchInput.Get()) == "" {
			s.maybeMoreFollows()
		}
	})
}

func (s *State) authorCard(uid, name, signature, avatar string, navigate func(string)) {
	if uid == "" {
		return
	}

	card := ui.ButtonBase().
		Label("查看抖音用户："+name).
		Style(
			mygostyle.MinWidth(0),
			mygostyle.Padding(tokens.AuthorCardPadding),
			mygostyle.Gap(tokens.AuthorCardGap),
			mygostyle.Direction(mygostyle.Vertical),
			mygostyle.Align(mygostyle.Center),
			tokens.PanelSurface,
		).FocusRing(true)
	card.Style(mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover)))
	card.Children(func() {
		s.image(avatar, tokens.AuthorAvatarSize, tokens.AuthorAvatarSize, true)
		ui.Text(name).Style(
			tokens.FillWidth,
			mygostyle.TextAlign(mygostyle.Center),
			mygostyle.MaxLines(1),
			mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)),
		)
		caption(signature)
	}).OnClick(func() { navigate("/douyin/user/" + url.PathEscape(uid)) })
}

package settings

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/preferences"
	"github.com/kamiertop/videodown/internal/gui/tokens"
	"github.com/kamiertop/videodown/internal/mediafile"
)

var filenameTokens = regexp.MustCompile(`\{(?:title|source|author|folder|collection|publish_date|date|time|id|author_id)\}`)

type filenameField struct {
	token string
	label string
}

var filenameFields = []filenameField{
	{"{title}", "视频标题"},
	{"{author}", "作者名称"},
	{"{folder}", "收藏夹名称"},
	{"{collection}", "合集名称"},
	{"{id}", "视频 ID"},
	{"{author_id}", "作者 ID"},
	{"{publish_date}", "发布时间"},
	{"{date}", "下载日期"},
	{"{time}", "下载时间"},
}

type filenameSeparator struct {
	value, label string
}

var filenameSeparators = []filenameSeparator{
	{" - ", "短横线"},
	{"_", "下划线"},
	{" ", "空格"},
	{" | ", "竖线"},
}

type filenameGroupingRule struct {
	id, label string
}

var filenameGroupingRules = []filenameGroupingRule{
	{"none", "不分组"},
	{"author", "按作者"},
	{"author_source", "作者+来源"},
	{"source", "来源"},
	{"date", "下载日期"},
}

var filenameChoices = mygostyle.Of(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(8))

func (s *State) filenameSettings(w Services) {
	template := ui.NewSignal(s.Config.Filename)
	separator := ui.NewSignal(s.separator)
	grouping := ui.NewSignal(s.Config.Grouping)
	ruleChoice := ui.NewSignal(s.Config.GroupingRule)
	settingCard("", "file-text", func() {
		ui.Text("选择文件名内容").Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
		ui.Box().
			Style(mygostyle.Width(mygostyle.Fill), mygostyle.Columns(mygostyle.Repeat(2, mygostyle.Fr(1))), mygostyle.Gap(8)).
			Children(func() {
				ui.For(filenameFields,
					func(field filenameField) string { return field.token },
					func(field filenameField) {
						ui.DynamicOn(func() bool { return strings.Contains(template.Get(), field.token) }, func(selected bool) {
							variant := components.ButtonOutline
							marker := "○ "
							if selected {
								variant = components.ButtonSecondary
								marker = "✓ "
							}
							components.Button(marker+field.label+"  "+field.token, components.ButtonOptions{Variant: variant, Disabled: w.SettingsBusy}).Key(field.token).
								Style(mygostyle.Radius(tokens.RadiusMenu)).
								Label(field.token).
								Style(mygostyle.MinWidth(0), mygostyle.Overflow(mygostyle.Clip), mygostyle.Justify(mygostyle.Start)).
								OnClick(func() {
									s.toggleFilenameField(field.token)
									template.Set(s.Config.Filename)
								})
						})
					},
				)
			})
		ui.Text("当前顺序（拖动调整）").Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
		s.filenameOrder(template, w.SettingsBusy)
		ui.Text("字段之间的分隔符").Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
		ui.Row().Style(filenameChoices).Children(func() {
			ui.For(filenameSeparators,
				func(item filenameSeparator) string { return item.value },
				func(item filenameSeparator) {
					ui.DynamicOn(func() bool { return separator.Get() == item.value }, func(selected bool) {
						variant := components.ButtonOutline
						if selected {
							variant = components.ButtonSecondary
						}
						components.Button(item.label, components.ButtonOptions{Variant: variant, Disabled: w.SettingsBusy}).Key(item.label).Style(mygostyle.Radius(tokens.RadiusMenu)).OnClick(func() {
							s.separator = item.value
							s.Config.Filename = strings.Join(filenameTokens.FindAllString(s.Config.Filename, -1), item.value)
							separator.Set(item.value)
							template.Set(s.Config.Filename)
						})
					})
				},
			)
		})
		previewBox("文件名预览", func() string { return filenamePreview(template.Get()) })
		components.Muted("超长文件名处理：超过 200 字节时自动改用视频 ID 命名；抖音标题尾部的话题标签会先去除。")
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12)).Children(func() {
			ui.Text("直接编辑模板").Style(mygostyle.NoShrink(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			field := components.TextInput(template, components.TextInputOptions{Label: "文件名模板", Placeholder: "{title}", Disabled: w.SettingsBusy})
			field.Key("filename").Style(tokens.FlexFillX)
			field.OnChange(func() { s.Config.Filename = template.Get() }).OnSubmit(func() { s.saveFilename(w) })
		})
		ui.Column().
			Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(16), mygostyle.Gap(16), mygostyle.Radius(tokens.RadiusPanel), mygostyle.BorderWidth(tokens.BorderWidth), mygostyle.BorderColor(mygostyle.Palette.
				Border)).
			Children(func() {
				insetToggle("目录分组规则", "选择下载文件的目录组织方式", &s.Config.Grouping, w.SettingsBusy, func() { grouping.Set(s.Config.Grouping) })
				ui.Row().Style(filenameChoices).Children(func() {
					ui.For(filenameGroupingRules,
						func(rule filenameGroupingRule) string { return rule.id },
						func(rule filenameGroupingRule) {
							ui.DynamicOn(func() bool { return ruleChoice.Get() == rule.id }, func(selected bool) {
								variant := components.ButtonOutline
								if selected {
									variant = components.ButtonSecondary
								}
								components.Button(rule.label, components.ButtonOptions{Variant: variant, Disabled: w.SettingsBusy}).Key(rule.id).
									Style(mygostyle.Radius(tokens.RadiusMenu)).
									Disabled(func() bool { return !grouping.Get() || w.SettingsBusy }).OnClick(func() { s.Config.GroupingRule = rule.id; ruleChoice.Set(rule.id) })
							})
						},
					)
				})
				previewBox("示例路径", func() string {
					return groupedPreview(s.Config.Directory, template.Get(), grouping.Get(), ruleChoice.Get())
				})
			})
		components.Button("保存模板", components.ButtonOptions{Loading: w.SettingsBusy}).Key("save-template").
			Style(mygostyle.Radius(tokens.RadiusMenu), mygostyle.Width(mygostyle.Fill)).
			OnClick(func() { s.saveFilename(w) })
	})
}

func (s *State) saveFilename(w Services) {
	if w.SaveSetting != nil {
		w.SaveSetting(preferences.Changes{Filename: new(s.Config.Filename), Grouping: new(s.Config.Grouping), GroupingRule: new(s.Config.GroupingRule)})
	}
}

func (s *State) toggleFilenameField(token string) {
	parts := filenameTokens.FindAllString(s.Config.Filename, -1)
	if index := slices.Index(parts, token); index >= 0 {
		parts = slices.Delete(parts, index, index+1)
	} else {
		parts = append(parts, token)
	}
	s.Config.Filename = strings.Join(parts, s.separator)
}

func previewBox[V ui.StringValue](label string, value V) {
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(16), mygostyle.Gap(8), mygostyle.Radius(tokens.RadiusPanel), mygostyle.Background(mygostyle.Palette.Background), mygostyle.BorderWidth(tokens.BorderWidth), mygostyle.BorderColor(mygostyle.Palette.Border)).Children(func() {
		components.Muted(label)
		ui.Text(value).Style(mygostyle.Width(mygostyle.Fill), mygostyle.TextColor(mygostyle.Palette.Accent))
	})
}

func filenamePreview(template string) string {
	return mediafile.ApplyFilenameTemplate(template, map[string]string{"title": "示例视频", "author": "作者", "id": "BV1xx", "folder": "收藏夹", "collection": "合集", "author_id": "123456", "publish_date": "2026-10-09", "date": "2026-10-25", "time": "14-35-22"}) + ".mp4"
}

func groupedPreview(directory, template string, grouping bool, rule string) string {
	group := ""
	if grouping {
		switch rule {
		case "author":
			group = "作者名"
		case "source":
			group = "来源名"
		case "author_source":
			group = filepath.Join("作者名", "来源名")
		case "date":
			group = "下载日期"
		}
	}

	return filepath.Join(directory, group, filenamePreview(template))
}

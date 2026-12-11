package tokens

import s "github.com/egoist/mygo/style"

// 命名样式包：总是同时出现的一组属性，声明一次，由所有用到它的元素共享。
// 属性按顺序合并，后出现的覆盖先出现的，所以样式包可以和元素自己的 Style 属性组合。

// FlexFill 让元素占用剩余空间，宽高最小值均为零。
var FlexFill = s.Of(s.Grow(1), s.MinWidth(0), s.MinHeight(0))

// FlexFillX 和 FlexFillY 用于横排、竖排中允许收缩的弹性子元素
var (
	FlexFillX = s.Of(s.Grow(1), s.MinWidth(0))
	FlexFillY = s.Of(s.Grow(1), s.MinHeight(0))
)

// PlatformColumns 固定侧栏宽度，剩余宽度留给内容区。
var PlatformColumns = s.Of(
	FullFill, s.MinHeight(0),
	s.Columns(s.Tracks(s.Fixed(PlatformNavWidth), s.Fr(1))),
	s.Rows(s.Tracks(s.Fr(1))),
)

// PlatformRail 和 PlatformPane 是平台布局的左右两列。两者都是 PlatformColumns 这个 grid 的单元格，
// 尺寸来自所在的轨道：Width/Height(Fill) 是单元格的 100%，不要再给 Height(0)/Width(0)——
// 那是“尺寸就是 0”而不是“可以缩到 0”，会让侧栏只剩 padding、内容区被 Clip 成空。
var (
	PlatformRail = s.Of(
		FullFill, s.Padding(8), s.Gap(6),
		s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.BorderWidth(0, BorderWidth, 0, 0),
	)
	PlatformPane = s.Of(
		FullFill, s.Overflow(s.Clip),
	)
)

var FullFill = s.Of(FillWidth, s.Height(s.Fill))

// MutedMeta 是一行次要信息：单行、元信息字号、弱化颜色。字号跟随窗口的文字缩放
// （见 Font），所以它在窗口内按需创建，而不是包级变量。
func MutedMeta() s.Attr {
	return s.Of(s.MaxLines(1), Metadata())
}

// Metadata styles secondary information while leaving its wrapping to the view.
func Metadata() s.Attr {
	return s.Of(s.FontSize(Font(FontMeta)), s.TextColor(s.Palette.TextMuted))
}

// FullWidth fills the parent while allowing a flex item to shrink.
var FullWidth = s.Of(FillWidth, s.MinWidth(0))

// FillPane fills both axes without reserving intrinsic space.
var FillPane = s.Of(FullWidth, s.Height(s.Fill), s.MinHeight(0))

// FillWidth With(Fill)
var FillWidth = s.Width(s.Fill)

var Center = s.Of(s.Align(s.Center), s.Justify(s.Center))

// PanelSurface is the standard bordered surface for cards and panels.
var PanelSurface = s.Of(
	s.Radius(RadiusPanel), s.BorderWidth(BorderWidth),
	s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface),
)

// Toolbar is the standard horizontal toolbar geometry.
var Toolbar = s.Of(FillWidth, s.Padding(SpaceSmall), s.Gap(SpaceSmall), s.Align(s.Center))

// LibraryHeader reserves a consistent title and controls row for a library pane.
var LibraryHeader = s.Of(
	FillWidth, s.Height(LibraryHeaderHeight),
	s.Padding(SpaceSmall, SpaceMedium), s.Gap(SpaceSmall), s.Align(s.Center),
)

// DownloadCard describes the common spacing around covers and download details.
var DownloadCard = s.Of(FillWidth, s.Padding(DownloadCardPadding), s.Gap(SpaceMedium), s.Align(s.Start))

// DownloadActions wraps controls when a download card is narrow.
var DownloadActions = s.Of(FillWidth, s.Wrap(true), s.Gap(SpaceSmall), s.Align(s.Center), s.Padding(4, 0, 0, 0))

// CompactDownloadControl sizes a download or history action.
var CompactDownloadControl = s.Of(s.Height(DownloadControlHeight), s.MinHeight(DownloadControlHeight), s.Padding(0, SpaceSmall))

// MediaCard is the surface of a selectable video tile. Selection and focus
// feedback are applied by the caller. The tile is a grid cell: AlignSelf(Stretch)
// fills the cell and MinWidth(0) lets it shrink below its content, as the old
// MinWidth(0) did; Width(0) here would make every card zero wide.
var MediaCard = s.Of(
	s.Direction(s.Vertical), s.AlignSelf(s.Stretch), s.MinWidth(0), s.Overflow(s.Clip),
	s.Radius(RadiusMedia), s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text),
)

// ImageFrame centers a cover or avatar and clips it to the caller's radius.
var ImageFrame = s.Of(
	s.NoShrink(true), s.Overflow(s.Clip), s.Background(s.Palette.Background),
	Center,
)

// MediaDuration styles the duration chip over a thumbnail.
func MediaDuration() s.Attr {
	return s.Of(
		s.FontSize(Font(MediaDurationFontSize)), s.Padding(MediaDurationPaddingY, MediaDurationPaddingX),
		s.Radius(RadiusChrome), s.Background(s.RGB(0, 0, 0).Alpha(MediaDurationOpacity)),
		s.TextColor(s.RGB(255, 255, 255)),
	)
}

// PageContent defines the standard inset and spacing of a platform page.
var PageContent = s.Of(s.Padding(PagePadding), s.Gap(SpaceMedium))

// MediaAuthorLink is the inline action that opens a video's author page.
var MediaAuthorLink = s.Of(
	s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Padding(0, 0, MediaAuthorUnderlineGap, 0),
	s.BorderWidth(0, 0, MediaAuthorUnderlineWidth, 0), s.BorderColor(s.Transparent),
	s.Background(s.Transparent), s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer),
	s.Hover(s.TextColor(s.Palette.Accent), s.BorderColor(s.Palette.Accent)),
)

// MediaTitle styles a video or download group title with at most two lines.
var MediaTitle = s.Of(FillWidth, s.MaxLines(2), s.FontWeight(s.Weight(WeightSemibold)))

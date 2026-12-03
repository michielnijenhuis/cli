package cli

const (
	CharBell     = "\x07"
	CharNewline  = "\x0a"
	CharTab      = "\x09"
	CharSpace    = " "
	CharEllipsis = "…"
)

const (
	BoxTopLeft        = "┌"
	BoxTopRight       = "┐"
	BoxBottomLeft     = "└"
	BoxBottomRight    = "┘"
	BoxVertical       = "│"
	BoxVerticalRight  = "├"
	BoxVerticalLeft   = "┤"
	BoxHorizontal     = "─"
	BoxHorizontalDown = "┬"
	BoxHorizontalUp   = "┴"
	BoxCross          = "┼"
)

const (
	HeavyBoxTopLeft        = "┏"
	HeavyBoxTopRight       = "┓"
	HeavyBoxBottomLeft     = "┗"
	HeavyBoxBottomRight    = "┛"
	HeavyBoxVertical       = "┃"
	HeavyBoxVerticalRight  = "┣"
	HeavyBoxVerticalLeft   = "┫"
	HeavyBoxHorizontal     = "━"
	HeavyBoxHorizontalDown = "┳"
	HeavyBoxHorizontalUp   = "┻"
	HeavyBoxCross          = "╋"
)

const (
	DoubleBoxTopLeft        = "╔"
	DoubleBoxTopRight       = "╗"
	DoubleBoxBottomLeft     = "╚"
	DoubleBoxBottomRight    = "╝"
	DoubleBoxVertical       = "║"
	DoubleBoxVerticalRight  = "╠"
	DoubleBoxVerticalLeft   = "╣"
	DoubleBoxHorizontal     = "═"
	DoubleBoxHorizontalDown = "╦"
	DoubleBoxHorizontalUp   = "╩"
	DoubleBoxCross          = "╬"
)

const (
	RoundedBoxTopLeft        = "╭"
	RoundedBoxTopRight       = "╮"
	RoundedBoxBottomLeft     = "╰"
	RoundedBoxBottomRight    = "╯"
	RoundedBoxVertical       = "│"
	RoundedBoxVerticalRight  = "├"
	RoundedBoxVerticalLeft   = "┤"
	RoundedBoxHorizontal     = "─"
	RoundedBoxHorizontalDown = "┬"
	RoundedBoxHorizontalUp   = "┴"
	RoundedBoxCross          = "┼"
)

const (
	ArrowRight     = "→"
	ArrowLeft      = "←"
	ArrowUp        = "↑"
	ArrowDown      = "↓"
	ArrowLeftRight = "↔"
	ArrowUpDown    = "↕"
)

const (
	TriangleRight = "▶"
	TriangleLeft  = "◀"
	TriangleUp    = "▲"
	TriangleDown  = "▼"
)

const (
	SmallTriangleRight = "▸"
	SmallTriangleLeft  = "◂"
	SmallTriangleUp    = "▴"
	SmallTriangleDown  = "▾"
)

const (
	LineDiagonalCross         = "╳"
	LineDiagonalbackwards     = "╲"
	LineDiagonal              = "╱"
	LineVerticalDashed        = "┆"
	LineVerticalDashedHeavy   = "┇"
	LineVertical              = "│"
	LineVerticalHeavy         = "┃"
	LineHorizontalDashed      = "┄"
	LineHorizontalDashedHeavy = "┅"
	LineHorizontal            = "─"
	LineHorizontalHeavy       = "━"
)

const (
	CircleFilled        = "●"
	CircleOutline       = "◯"
	CircleOutlineFilled = "◉"
	CircleDotted        = "◌"
	CircleDoubled       = "◎"
	CircleSmall         = "•"
	CircleHalfLeft      = "◐"
	CircleHalfTop       = "◓"
	CircleHalfRight     = "◑"
	CircleHalfBottom    = "◒"
)

const (
	ChevronDefault = ""
	ChevronSmall   = "›"
	ChevronHeavy   = "❯"
)

const (
	DiamondDefault = "◆"
	DiamondOutline = "◇"
)

const (
	SquareDefault = "■"
	SquareOutline = "☐"
	SquareCrossed = "☒"
)

const (
	HeartDefault = "❤︎"
	HeartOutline = "♥"
)

const (
	IconTick        = "✓"
	IconTickSwoosh  = "✔"
	IconCross       = "✖"
	IconCrossSwoosh = "✘"
	IconHome        = "⌂"
	IconNote        = "♪"
	IconWarning     = "⚠"
	IconInfo        = "ℹ"
	IconStar        = "★"
)

const (
	ShadeLight  = "░"
	ShadeMedium = "▒"
	ShadeHeavy  = "▓"
)

var DotSpinner []string = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
var CircleSpinner []string = []string{"◐", "◓", "◑", "◒"}

var Symbols = map[string]string{
	"char:bell":     CharBell,
	"char:newline":  CharNewline,
	"char:tab":      CharTab,
	"char:space":    CharSpace,
	"char:ellipsis": CharEllipsis,

	"box:top-left":        BoxTopLeft,
	"box:top-right":       BoxTopRight,
	"box:bottom-left":     BoxBottomLeft,
	"box:bottom-right":    BoxBottomRight,
	"box:vertical":        BoxVertical,
	"box:vertical-right":  BoxVerticalRight,
	"box:vertical-left":   BoxVerticalLeft,
	"box:horizontal":      BoxHorizontal,
	"box:horizontal-down": BoxHorizontalDown,
	"box:horizontal-up":   BoxHorizontalUp,
	"box:cross":           BoxCross,

	"heavy-box:top-left":        HeavyBoxTopLeft,
	"heavy-box:top-right":       HeavyBoxTopRight,
	"heavy-box:bottom-left":     HeavyBoxBottomLeft,
	"heavy-box:bottom-right":    HeavyBoxBottomRight,
	"heavy-box:vertical":        HeavyBoxVertical,
	"heavy-box:vertical-right":  HeavyBoxVerticalRight,
	"heavy-box:vertical-left":   HeavyBoxVerticalLeft,
	"heavy-box:horizontal":      HeavyBoxHorizontal,
	"heavy-box:horizontal-down": HeavyBoxHorizontalDown,
	"heavy-box:horizontal-up":   HeavyBoxHorizontalUp,
	"heavy-box:cross":           HeavyBoxCross,

	"double-box:top-left":        DoubleBoxTopLeft,
	"double-box:top-right":       DoubleBoxTopRight,
	"double-box:bottom-left":     DoubleBoxBottomLeft,
	"double-box:bottom-right":    DoubleBoxBottomRight,
	"double-box:vertical":        DoubleBoxVertical,
	"double-box:vertical-right":  DoubleBoxVerticalRight,
	"double-box:vertical-left":   DoubleBoxVerticalLeft,
	"double-box:horizontal":      DoubleBoxHorizontal,
	"double-box:horizontal-down": DoubleBoxHorizontalDown,
	"double-box:horizontal-up":   DoubleBoxHorizontalUp,
	"double-box:cross":           DoubleBoxCross,

	"rounded-box:top-left":        RoundedBoxTopLeft,
	"rounded-box:top-right":       RoundedBoxTopRight,
	"rounded-box:bottom-left":     RoundedBoxBottomLeft,
	"rounded-box:bottom-right":    RoundedBoxBottomRight,
	"rounded-box:vertical":        RoundedBoxVertical,
	"rounded-box:vertical-right":  RoundedBoxVerticalRight,
	"rounded-box:vertical-left":   RoundedBoxVerticalLeft,
	"rounded-box:horizontal":      RoundedBoxHorizontal,
	"rounded-box:horizontal-down": RoundedBoxHorizontalDown,
	"rounded-box:horizontal-up":   RoundedBoxHorizontalUp,
	"rounded-box:cross":           RoundedBoxCross,

	"arrow:right":      ArrowRight,
	"arrow:left":       ArrowLeft,
	"arrow:up":         ArrowUp,
	"arrow:down":       ArrowDown,
	"arrow:left-right": ArrowLeftRight,
	"arrow:up-down":    ArrowUpDown,

	"triangle:right": TriangleRight,
	"triangle:left":  TriangleLeft,
	"triangle:up":    TriangleUp,
	"triangle:down":  TriangleDown,

	"small-triangle:right": SmallTriangleRight,
	"small-triangle:left":  SmallTriangleLeft,
	"small-triangle:up":    SmallTriangleUp,
	"small-triangle:down":  SmallTriangleDown,

	"line:diagonal-cross":          LineDiagonalCross,
	"line:diagonal-backwards":      LineDiagonalbackwards,
	"line:diagonal":                LineDiagonal,
	"line:vertical-dashed":         LineVerticalDashed,
	"line:vertical-dashed-heavy":   LineVerticalDashedHeavy,
	"line:vertical":                LineVertical,
	"line:vertical-heavy":          LineVerticalHeavy,
	"line:horizontal-dashed":       LineHorizontalDashed,
	"line:horizontal-dashed-heavy": LineHorizontalDashedHeavy,
	"line:horizontal":              LineHorizontal,
	"line:horizontal-heavy":        LineHorizontalHeavy,

	"circle":                CircleOutline,
	"circle:filled":         CircleFilled,
	"circle:outline":        CircleOutline,
	"circle:outline-filled": CircleOutlineFilled,
	"circle:dotted":         CircleDotted,
	"circle:doubled":        CircleDoubled,
	"circle:small":          CircleSmall,
	"circle:half-left":      CircleHalfLeft,
	"circle:half-top":       CircleHalfTop,
	"circle:half-right":     CircleHalfRight,
	"circle:half-bottom":    CircleHalfBottom,

	"chevron":         ChevronDefault,
	"chevron:default": ChevronDefault,
	"chevron:small":   ChevronSmall,
	"chevron:heavy":   ChevronHeavy,

	"diamond":         DiamondDefault,
	"diamond:default": DiamondDefault,
	"diamond:filled":  DiamondDefault,
	"diamond:outline": DiamondOutline,

	"square":         SquareDefault,
	"square:default": SquareDefault,
	"square:outline": SquareOutline,
	"square:filled":  SquareDefault,
	"square:crossed": SquareCrossed,

	"heart":         HeartDefault,
	"heart:default": HeartDefault,
	"heart:filled":  HeartDefault,
	"heart:outline": HeartOutline,

	"icon:tick":         IconTick,
	"icon:tick-swoosh":  IconTickSwoosh,
	"icon:cross":        IconCross,
	"icon:cross-swoosh": IconCrossSwoosh,
	"icon:home":         IconHome,
	"icon:note":         IconNote,
	"icon:warning":      IconWarning,
	"icon:info":         IconInfo,
	"icon:star":         IconStar,

	"shade:light":  ShadeLight,
	"shade:medium": ShadeMedium,
	"shade:heavy":  ShadeHeavy,
}

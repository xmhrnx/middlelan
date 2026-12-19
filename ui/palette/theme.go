package palette

import (
	"github.com/xmhrnx/giode/v2"
)

// Palettes: neutral graphite with champagne gold. Download
// traffic is always gold and upload platinum, so the two read the same
// in every chart, list and tile.
var (
	darkPalette = giode.Palette{
		Primary: "#d9b36c", Secondary: "#a3a3a6", Background: "#0b0b0c", Surface: "#151516",
		Text: "#f2f2f0", Border: "#27272a", OnPrimary: "#1a1408", Muted: "#98989d",
		Accent: "#c8c8cc", Success: "#7fc79a", Warning: "#e8975a", Danger: "#e5736b", Info: "#a7b4c2",
	}
	lightPalette = giode.Palette{
		Primary: "#9c7130", Secondary: "#737378", Background: "#f5f5f6", Surface: "#ffffff",
		Text: "#18181b", Border: "#e4e4e7", OnPrimary: "#ffffff", Muted: "#6b6b72",
		Accent: "#5a5a60", Success: "#2f8a55", Warning: "#b8611e", Danger: "#c0392b", Info: "#4f6478",
	}
)

// Theme colors beyond the palette, mixed from tokens so they follow the
// light and dark modes.
var (
	ColDown        giode.Color = "theme.primary"
	ColUp          giode.Color = "theme.accent"
	ColSurface2                = giode.Mix("theme.text", "theme.surface", 0.04)
	ColSurface3                = giode.Mix("theme.text", "theme.surface", 0.08)
	ColHover                   = giode.Mix("theme.text", "theme.surface", 0.06)
	ColSelected                = giode.Mix("theme.text", "theme.surface", 0.09)
	colDownSoft                = giode.Mix("theme.primary", "theme.surface", 0.16)
	colUpSoft                  = giode.Mix("theme.accent", "theme.surface", 0.16)
	colSuccessSoft             = giode.Mix("theme.success", "theme.surface", 0.16)
	colWarningSoft             = giode.Mix("theme.warning", "theme.surface", 0.16)
	ColDangerSoft              = giode.Mix("theme.danger", "theme.surface", 0.16)
	ColGrid                    = giode.Mix("theme.text", "theme.surface", 0.07)
	ColSidebar                 = giode.Mix("theme.text", "theme.background", 0.025)
	ColMapLand                 = giode.Mix("theme.text", "theme.surface", 0.16)
)

// Type scale.
const (
	FontMono = "Go Mono"

	sizeDisplay = 30
	sizeTitle   = 22
	SizeHeading = 16
	SizeBody    = 14
	SizeSmall   = 12.5
	SizeTiny    = 11
)

// Shared styles.
var (
	StyleCard = giode.Styles{
		FlexDirection: giode.FlexDirectionColumn, Padding: giode.UniformInset(18), Gap: 12,
		Background: "theme.surface", BorderRadius: 16, BorderWidth: 1, BorderColor: "theme.border",
		BoxShadow: giode.BoxShadow{Y: 6, Blur: 24, Color: "#00000029"},
	}
	StyleTitle   = giode.Styles{Color: "theme.text", FontSize: sizeTitle, FontWeight: giode.FontWeightBold}
	StyleHeading = giode.Styles{Color: "theme.text", FontSize: SizeHeading, FontWeight: giode.FontWeightSemiBold}
	StyleBody    = giode.Styles{Color: "theme.text", FontSize: SizeBody}
	StyleMuted   = giode.Styles{Color: "theme.muted", FontSize: SizeSmall}
	StyleLabel   = giode.Styles{Color: "theme.muted", FontSize: SizeTiny, FontWeight: giode.FontWeightSemiBold, TextTransform: giode.TextTransformUppercase}
	styleMono    = giode.Styles{Color: "theme.text", FontSize: SizeSmall, FontFamily: FontMono}
	StyleField   = giode.Styles{Background: ColSurface2, BorderColor: "theme.border", BorderRadius: 10, Color: "theme.text"}
	StylePrimary = giode.Styles{Background: "theme.primary", Color: "theme.onprimary", BorderRadius: 10, FontWeight: giode.FontWeightSemiBold, Padding: giode.SymmetricInset(18, 10)}
	StyleGhost   = giode.Styles{Background: "theme.text", Color: "theme.text", BorderRadius: 10, Padding: giode.SymmetricInset(14, 10)}
	StyleMenu    = giode.Styles{Background: ColSurface3, Color: "theme.text", BorderRadius: 12}
	StyleOutline = giode.Styles{BorderColor: "theme.border", Color: "theme.text", BorderRadius: 10, Padding: giode.SymmetricInset(14, 9)}
)

// ApplyTheme switches between the dark and light palettes.
func ApplyTheme(mode string) {
	giode.SetPalette(giode.ModeDark, darkPalette)
	giode.SetPalette(giode.ModeLight, lightPalette)
	if mode == "light" {
		giode.SetMode(giode.ModeLight)
	} else {
		giode.SetMode(giode.ModeDark)
	}
}

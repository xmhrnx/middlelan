package ui

import "github.com/xmhrnx/giode"

// NativeFrame styles the system's window frame to match the app: dark
// or light with the theme, the title bar in the sidebar's color, the
// title in the text color and a border in the app's border color. Each
// platform applies what it supports (Windows 11 all of it, macOS the
// appearance and title bar color, GNOME the appearance); the colors are
// theme tokens, so the frame follows the light and dark themes.
func NativeFrame() giode.NativeFrame {
	return giode.NativeFrame{
		Appearance: giode.FrameAppearanceTheme,
		TitleBar:   colSidebar,
		TitleText:  "theme.text",
		Border:     "theme.border",
	}
}

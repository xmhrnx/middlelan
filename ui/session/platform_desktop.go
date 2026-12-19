//go:build !android && !ios

package session

// CanElevate reports whether the app can restart with administrator rights.
func CanElevate() bool { return true }

// IsMobile reports whether this is a phone or tablet build.
const IsMobile = false

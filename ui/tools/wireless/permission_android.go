//go:build android

package wireless

import "github.com/xmhrnx/giode/v2/system/android"

// requestLocationPermission asks for location access, which Android
// requires before telling apps Wi-Fi network names.
func requestLocationPermission() error {
	return android.CallVoid("com/middlelan/app/PermissionActivity", "requestLocation", "(Landroid/content/Context;)V", android.Context())
}

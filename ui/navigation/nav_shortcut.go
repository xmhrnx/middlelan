package navigation

import (
	"strconv"
)

// NavShortcut is the key that opens the i-th page of the navigation:
// Mod+1 for Overview, Mod+2 for Apps, and so on.
func NavShortcut(i int) string { return "Mod+" + strconv.Itoa(i+1) }

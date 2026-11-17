//go:build !windows

package icon

// Tray is the icon in the format the tray library expects on this OS: its Linux backend decodes
// PNG but not ICO.
func Tray(st State) []byte { return PNGState(st) }

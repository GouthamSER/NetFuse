package icon

// Tray is the icon in the format the tray library expects on this OS.
func Tray(st State) []byte { return ICOState(st) }

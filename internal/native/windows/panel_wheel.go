package windows

// WM_MOUSEWHEEL packs signed screen coordinates, including monitors left
// of the primary screen. Keep fractional wheel ticks for precision devices.
func panelWheelParams(x, y int32, data uint32, keys uintptr) (uintptr, uintptr) {
	return uintptr(data&0xffff0000) | keys, uintptr(uint16(x)) | uintptr(uint16(y))<<16
}

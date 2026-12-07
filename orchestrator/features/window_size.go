package orchfeatures

import "webview_gui/domain"

// defaultWindowSide is the width or height used when the config gives none.
const defaultWindowSide = 800

// windowDimensions returns the size to open a window with: a missing or
// non-positive width or height defaults to 800, each on its own (F19).
func windowDimensions(size *domain.WindowSize) (width, height int) {
	width, height = defaultWindowSide, defaultWindowSide
	if size == nil {
		return width, height
	}
	if size.Width > 0 {
		width = size.Width
	}
	if size.Height > 0 {
		height = size.Height
	}
	return width, height
}

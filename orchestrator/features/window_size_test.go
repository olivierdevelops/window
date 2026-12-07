package orchfeatures

import (
	"testing"
	"webview_gui/domain"
)

// vhco:test windowing.new -- missing or non-positive width/height default to 800 independently (F19, T-B19)
func TestWindowDimensions(t *testing.T) {
	cases := []struct {
		size *domain.WindowSize
		w, h int
	}{
		{nil, 800, 800},
		{&domain.WindowSize{}, 800, 800},
		{&domain.WindowSize{Width: 1024}, 1024, 800},
		{&domain.WindowSize{Height: 600}, 800, 600},
		{&domain.WindowSize{Width: -5, Height: 0}, 800, 800},
		{&domain.WindowSize{Width: 640, Height: 480}, 640, 480},
	}
	for _, c := range cases {
		w, h := windowDimensions(c.size)
		if w != c.w || h != c.h {
			t.Errorf("windowDimensions(%+v) = %d,%d, want %d,%d", c.size, w, h, c.w, c.h)
		}
	}
}

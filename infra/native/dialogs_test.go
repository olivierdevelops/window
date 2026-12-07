package native

import (
	"reflect"
	"testing"

	"github.com/ncruces/zenity"
)

// vhco:test native_dialogs.open_file -- the Filters patterns become one case-insensitive zenity filter; blank patterns are dropped and no patterns means no filter (T-A11)
func TestFileFilters(t *testing.T) {
	got := fileFilters([]string{"*.txt", " ", "*.md "})
	want := zenity.FileFilters{{Patterns: []string{"*.txt", "*.md"}, CaseFold: true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("fileFilters = %#v, want %#v", got, want)
	}
	if f := fileFilters(nil); f != nil {
		t.Errorf("fileFilters(nil) = %#v, want nil", f)
	}
	if f := fileFilters([]string{""}); f != nil {
		t.Errorf("fileFilters(blank) = %#v, want nil", f)
	}
	if n := len(fileDialogOptions(FileDialogOpts{Title: "t", Filters: []string{"*.go"}})); n != 2 {
		t.Errorf("options = %d, want title + filter", n)
	}
	if n := len(fileDialogOptions(FileDialogOpts{Title: "t"})); n != 1 {
		t.Errorf("options = %d, want title only", n)
	}
}

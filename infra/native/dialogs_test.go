package native

import (
	"errors"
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

// vhco:test native_dialogs.open_file -- Directory picks folders: title + zenity.Directory, filters ignored (PROP-2026-0006 T-01)
func TestFileDialogOptions_Directory(t *testing.T) {
	opts := fileDialogOptions(FileDialogOpts{Title: "t", Filters: []string{"*.go"}, Directory: true})
	if len(opts) != 2 {
		t.Fatalf("options = %d, want title + directory", len(opts))
	}
	if _, isFilter := opts[1].(zenity.FileFilters); isFilter {
		t.Fatal("filters were applied to a directory dialog")
	}
	// the same request without Directory keeps the filter in that slot
	plain := fileDialogOptions(FileDialogOpts{Title: "t", Filters: []string{"*.go"}})
	if _, isFilter := plain[1].(zenity.FileFilters); !isFilter {
		t.Errorf("file dialog lost its filter: %#v", plain[1])
	}
}

// vhco:test native_dialogs.confirm -- labels are added only when set; DefaultCancel adds its option (PROP-2026-0006 T-02)
func TestConfirmOptions(t *testing.T) {
	if n := len(confirmOptions(ConfirmOpts{Title: "t"})); n != 2 {
		t.Errorf("defaults: %d options, want title + icon", n)
	}
	if n := len(confirmOptions(ConfirmOpts{Title: "t", OK: "Save", Cancel: "Cancel", Extra: "Don't save", DefaultCancel: true})); n != 6 {
		t.Errorf("all set: %d options, want 6", n)
	}
}

// vhco:test native_dialogs.confirm -- zenity answers map to ok/cancel/extra; other errors pass through (PROP-2026-0006 T-03)
func TestConfirmResult(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		in   error
		want string
		err  error
	}{
		{nil, "ok", nil},
		{zenity.ErrCanceled, "cancel", nil},
		{zenity.ErrExtraButton, "extra", nil},
		{boom, "", boom},
	}
	for _, c := range cases {
		got, err := confirmResult(c.in)
		if got != c.want || !errors.Is(err, c.err) && !(err == nil && c.err == nil) {
			t.Errorf("confirmResult(%v) = %q, %v; want %q, %v", c.in, got, err, c.want, c.err)
		}
	}
}

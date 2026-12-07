package native

import (
	"strings"

	"github.com/ncruces/zenity"
)

type FileDialogOpts struct {
	Title   string
	Filters []string // glob patterns such as "*.txt"; empty means all files
	Multi   bool
}

type MessageDialogOpts struct {
	Title   string
	Message string
	Kind    string // "info" | "warn" | "error"
}

// fileFilters turns the Filters patterns into one zenity filter that accepts
// any of them (so ["*.txt", "*.md"] shows both kinds at once). Blank patterns
// are skipped; it returns nil when no pattern is left.
func fileFilters(patterns []string) zenity.FileFilters {
	var kept []string
	for _, p := range patterns {
		if p = strings.TrimSpace(p); p != "" {
			kept = append(kept, p)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return zenity.FileFilters{{Patterns: kept, CaseFold: true}}
}

// fileDialogOptions builds the zenity options shared by the file dialogs.
func fileDialogOptions(opts FileDialogOpts) []zenity.Option {
	zopts := []zenity.Option{zenity.Title(opts.Title)}
	if f := fileFilters(opts.Filters); f != nil {
		zopts = append(zopts, f)
	}
	return zopts
}

func OpenFile(opts FileDialogOpts) ([]string, error) {
	zopts := fileDialogOptions(opts)
	if opts.Multi {
		return zenity.SelectFileMultiple(zopts...)
	}
	f, err := zenity.SelectFile(zopts...)
	if err != nil {
		return nil, err
	}
	return []string{f}, nil
}

func SaveFile(opts FileDialogOpts) (string, error) {
	return zenity.SelectFileSave(fileDialogOptions(opts)...)
}

func ShowMessage(opts MessageDialogOpts) error {
	switch opts.Kind {
	case "warn":
		return zenity.Warning(opts.Message, zenity.Title(opts.Title))
	case "error":
		return zenity.Error(opts.Message, zenity.Title(opts.Title))
	default:
		return zenity.Info(opts.Message, zenity.Title(opts.Title))
	}
}

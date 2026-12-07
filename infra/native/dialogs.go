package native

import (
	"errors"
	"strings"

	"github.com/ncruces/zenity"
)

type FileDialogOpts struct {
	Title   string
	Filters []string // glob patterns such as "*.txt"; empty means all files
	Multi   bool
	// Directory picks folders instead of files; Filters are ignored then.
	Directory bool
}

type ConfirmOpts struct {
	Title, Message, OK, Cancel, Extra string
	DefaultCancel                     bool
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
	if opts.Directory {
		return append(zopts, zenity.Directory())
	}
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

// confirmOptions builds the zenity options for Confirm; empty labels keep the defaults.
func confirmOptions(opts ConfirmOpts) []zenity.Option {
	zopts := []zenity.Option{zenity.Title(opts.Title), zenity.QuestionIcon}
	if opts.OK != "" {
		zopts = append(zopts, zenity.OKLabel(opts.OK))
	}
	if opts.Cancel != "" {
		zopts = append(zopts, zenity.CancelLabel(opts.Cancel))
	}
	if opts.Extra != "" {
		zopts = append(zopts, zenity.ExtraButton(opts.Extra))
	}
	if opts.DefaultCancel {
		zopts = append(zopts, zenity.DefaultCancel())
	}
	return zopts
}

// confirmResult maps zenity's answer to "ok" | "cancel" | "extra"; other errors pass through.
func confirmResult(err error) (string, error) {
	switch {
	case err == nil:
		return "ok", nil
	case errors.Is(err, zenity.ErrCanceled):
		return "cancel", nil
	case errors.Is(err, zenity.ErrExtraButton):
		return "extra", nil
	default:
		return "", err
	}
}

func Confirm(opts ConfirmOpts) (string, error) {
	return confirmResult(zenity.Question(opts.Message, confirmOptions(opts)...))
}

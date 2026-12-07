package features

// NativeDialogs exposes system dialog capabilities to the frontend.
type NativeDialogs struct {
	OpenFile    func(opts FileDialogOptions) ([]string, error)
	SaveFile    func(opts FileDialogOptions) (string, error)
	ShowMessage func(opts MessageDialogOptions) error
	// Confirm asks a question with up to three buttons and returns which one
	// was pressed: "ok", "cancel" or "extra". Closing the dialog is "cancel".
	Confirm func(opts ConfirmDialogOptions) (string, error)
}

type FileDialogOptions struct {
	Title   string   `json:"title"`
	Filters []string `json:"filters"`
	Multi   bool     `json:"multi"`
	// Directory makes OpenFile pick folders instead of files (Filters are ignored).
	Directory bool `json:"directory"`
}

type MessageDialogOptions struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Kind    string `json:"kind"` // "info" | "warn" | "error"
}

// ConfirmDialogOptions configures Confirm. Empty labels keep the OS defaults
// ("OK"/"Cancel"); an empty Extra shows no third button.
type ConfirmDialogOptions struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	OK      string `json:"ok"`
	Cancel  string `json:"cancel"`
	Extra   string `json:"extra"`
	// DefaultCancel makes Cancel the default button (for destructive questions).
	DefaultCancel bool `json:"default_cancel"`
}

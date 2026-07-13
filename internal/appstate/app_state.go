package appstate

type AppState struct {
	Input          []string // Strings from STDIN
	Filter         []string // User input filter strings
	Candidates     []string // Filtered strings
	CursorMover    int      // Index of the row to move cursor to
	SelectedResult string   // User selected string, the result
}

func NewAppState() *AppState {
	return &AppState{
		Input:          []string{},
		Filter:         []string{},
		Candidates:     []string{},
		CursorMover:    -1,
		SelectedResult: "",
	}
}

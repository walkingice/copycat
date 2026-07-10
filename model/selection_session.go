package model

type SelectSession struct {
	Input          []string // Strings from STDIN
	Filter         []string // User input filter strings
	Candidates     []string // Filtered strings
	SelectedResult string   // User selected string, the result
}

func NewSession(input []string) SelectSession {
	return SelectSession{
		Input:          input,
		Filter:         []string{},
		Candidates:     []string{},
		SelectedResult: "",
	}
}

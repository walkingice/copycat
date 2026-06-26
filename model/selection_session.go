package model

type SelectSession struct {
	Input          []string
	Filter         []string
	Candidates     []string
	SelectedResult string
}

func NewSession(input []string) SelectSession {
	return SelectSession{
		Input:          input,
		Filter:         []string{},
		Candidates:     []string{},
		SelectedResult: "",
	}
}

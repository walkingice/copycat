package states

// Screen to represent which screen is displaying.
type Screen int

const (
	ScreenList Screen = iota
	ScreenQuery
	ScreenNone
)

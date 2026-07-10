package events

type Event interface {
	isEvent()
}

type ShowListEvent struct {
	Candidates []string
}

func (ShowListEvent) isEvent() {}

// EndEvent - to present the result of user's selection
type EndEvent struct {
	Result string
}

func (EndEvent) isEvent() {}

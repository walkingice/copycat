package majorscreen

type Event interface {
	isEvent()
}

type ShowListEvent struct{}

func (ShowListEvent) isEvent() {}

type ShowQueryEvent struct{}

func (ShowQueryEvent) isEvent() {}

// EndEvent - to present the result of user's selection
type EndEvent struct {
	Result string
}

func (EndEvent) isEvent() {}

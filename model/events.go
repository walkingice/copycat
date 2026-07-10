package model

type Event interface {
	isEvent()
}

// EndEvent - to present the result of user's selection
type EndEvent struct {
	Result string
}

func (EndEvent) isEvent() {}

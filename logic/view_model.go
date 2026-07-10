package logic

import (
	. "copycat/model"
)

type ViewModel struct {
	session *SelectSession
	flow    chan Event
}

func NewViewModel() *ViewModel {
	var session = new(SelectSession)
	return new(ViewModel{session: session})
}

func (vm *ViewModel) Subscribe() chan Event {
	// only 1 flow is sufficient for our scenario
	vm.flow = make(chan Event)
	return vm.flow
}

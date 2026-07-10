package logic

import (
	. "copycat/model"
)

type ViewModel struct {
	Session *SelectSession
	flow    chan Event
}

func NewViewModel() *ViewModel {
	var session = new(SelectSession)
	return new(ViewModel{Session: session})
}

func (vm *ViewModel) Subscribe() chan Event {
	// only 1 flow is sufficient for our scenario
	vm.flow = make(chan Event, 1)
	return vm.flow
}

func (vm *ViewModel) Init(input []string) {
	vm.Session.Input = make([]string, len(input))
	copy(vm.Session.Input, input)

	if len(input) == 0 {
		vm.flow <- EndEvent{Result: ""}
	} else if len(input) == 1 {
		vm.flow <- EndEvent{Result: input[0]}
	} else {
		vm.Session.Candidates = make([]string, len(input))
		copy(vm.Session.Candidates, input)
		vm.flow <- ShowListEvent{Candidates: vm.Session.Candidates}
	}
}

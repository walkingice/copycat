package viewmodel

import (
	. "copycat/model"
	. "copycat/views/container/events"
	. "copycat/views/container/states"
)

type ViewModel struct {
	Session       *SelectSession
	CurrentScreen Screen
	Flow          chan Event
}

func NewViewModel() *ViewModel {
	var session = new(SelectSession)
	return new(ViewModel{Session: session, CurrentScreen: ScreenNone})
}

func (vm *ViewModel) Subscribe() chan Event {
	// only 1 flow is sufficient for our scenario
	vm.Flow = make(chan Event, 1)
	return vm.Flow
}

func (vm *ViewModel) Init(input []string) {
	vm.Session.Input = make([]string, len(input))
	copy(vm.Session.Input, input)

	if len(input) == 0 {
		vm.Flow <- EndEvent{Result: ""}
	} else if len(input) == 1 {
		vm.Flow <- EndEvent{Result: input[0]}
	} else {
		vm.Session.Candidates = make([]string, len(input))
		copy(vm.Session.Candidates, input)
		vm.CurrentScreen = ScreenList
		vm.Flow <- ShowListEvent{}
	}
}

func (vm *ViewModel) Select(index int) {
	if index < 0 || index >= len(vm.Session.Candidates) {
		vm.Flow <- EndEvent{Result: ""}
		return
	}
	var line = vm.Session.Candidates[index]
	vm.Flow <- EndEvent{Result: line}
}

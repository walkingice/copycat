package viewmodel

import (
	. "copycat/model"
	. "copycat/utils/keys"
	. "copycat/views/container/events"
	. "copycat/views/container/states"

	"github.com/gdamore/tcell/v2"
)

type ViewModel struct {
	Session       *SelectSession
	CurrentScreen Screen
	flow          chan Event
}

func NewViewModel() *ViewModel {
	var session = new(SelectSession)
	return new(ViewModel{Session: session, CurrentScreen: ScreenNone})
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
		vm.CurrentScreen = ScreenList
		vm.flow <- ShowListEvent{}
	}
}

func (vm *ViewModel) Select(index int) {
	if index < 0 || index >= len(vm.Session.Candidates) {
		vm.flow <- EndEvent{Result: ""}
		return
	}
	var line = vm.Session.Candidates[index]
	vm.flow <- EndEvent{Result: line}
}

func (vm *ViewModel) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		if vm.CurrentScreen == ScreenQuery {
			vm.CurrentScreen = ScreenList
			vm.flow <- ShowListEvent{}
		} else {
			vm.CurrentScreen = ScreenNone
			vm.flow <- EndEvent{Result: ""}
		}
		return nil
	} else if IsSlash(event) {
		if vm.CurrentScreen == ScreenList {
			vm.CurrentScreen = ScreenQuery
			vm.flow <- ShowQueryEvent{}
			return nil
		}
	}
	return event
}

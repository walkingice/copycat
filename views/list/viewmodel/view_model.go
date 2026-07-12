package viewmodel

import (
	ListEvents "copycat/views/list/events"

	. "copycat/utils/keys"

	"github.com/gdamore/tcell/v2"
)
import Model "copycat/model"

type ViewModel struct {
	session *Model.SelectSession
	flow    chan ListEvents.Event
}

func NewViewModel(session *Model.SelectSession) *ViewModel {
	return new(ViewModel{session: session})
}

func (vm *ViewModel) Subscribe() chan ListEvents.Event {
	// only 1 flow is sufficient for our scenario
	vm.flow = make(chan ListEvents.Event, 1)
	return vm.flow
}

func (vm *ViewModel) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		if len(vm.session.Filter) != 0 {
			vm.flow <- ListEvents.ShowListEvent{}
		} else {
			vm.flow <- ListEvents.ApplyResultEvent{}
		}
		return nil
	} else if IsSlash(event) {
		vm.flow <- ListEvents.ShowQueryDialogEvent{}
		return nil
	} else if IsEnter(event) {
		vm.flow <- ListEvents.SelectCurrentRowEvent{}
		return nil
	}
	return event
}

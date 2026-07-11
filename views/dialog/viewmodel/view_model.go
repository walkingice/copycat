package viewmodel

import (
	. "copycat/utils/keys"
	. "copycat/views/container/events"

	"github.com/gdamore/tcell/v2"
)

type ViewModel struct {
	flow chan Event
}

func NewViewModel(flow chan Event) *ViewModel {
	return new(ViewModel{flow: flow})
}

func (vm *ViewModel) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	if IsEsc(event) {
		vm.flow <- ShowListEvent{}
		return nil
	}
	return event
}

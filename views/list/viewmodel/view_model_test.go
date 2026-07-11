package viewmodel

import (
	. "copycat/utils/tests"
	. "copycat/views/container/events"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestViewModelHandleEscKeyToExit(t *testing.T) {
	var flow = make(chan Event, 1)
	var escEvent = tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)
	var vm = NewViewModel(flow)

	var nextEvent = vm.HandleKey(escEvent)

	assert.Nil(t, nextEvent)
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, EndEvent{Result: ""})
	})
}

func TestViewModelHandleSlashKeyToOpenQueryModal(t *testing.T) {
	var flow = make(chan Event, 1)
	var slashEvent = tcell.NewEventKey(tcell.KeyRune, '/', tcell.ModNone)
	var vm = NewViewModel(flow)

	var nextEvent = vm.HandleKey(slashEvent)

	assert.Nil(t, nextEvent)
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, ShowQueryEvent{})
	})
}

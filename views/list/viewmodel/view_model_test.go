package viewmodel

import (
	. "copycat/model"
	. "copycat/utils/tests"
	. "copycat/views/list/events"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestNewViewModel(t *testing.T) {
	var vm = NewViewModel(&SelectSession{})
	assert.NotNil(t, vm)
}

func TestSubscribe(t *testing.T) {
	var vm = NewViewModel(&SelectSession{})
	var flow = vm.Subscribe()
	assert.NotNil(t, flow)
	assert.Equal(t, flow, vm.flow)
}

func TestHandleEscKeyToCloseList(t *testing.T) {
	var vm = NewViewModel(&SelectSession{})
	var flow = vm.Subscribe()
	var keyEvent = tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)

	vm.HandleKey(keyEvent)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, ApplyResultEvent{})
	})
}

func TestHandleEscKeyToShowWholeList(t *testing.T) {
	var vm = NewViewModel(&SelectSession{
		Filter: []string{"foobar"},
	})
	var flow = vm.Subscribe()
	var keyEvent = tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)

	vm.HandleKey(keyEvent)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, ShowListEvent{})
	})
}

func TestHandleSlashKeyToShowQueryDialog(t *testing.T) {
	var vm = NewViewModel(&SelectSession{})
	var flow = vm.Subscribe()
	var keyEvent = tcell.NewEventKey(tcell.KeyRune, '/', tcell.ModNone)

	vm.HandleKey(keyEvent)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, ShowQueryDialogEvent{})
	})
}

func TestHandleEnterKey(t *testing.T) {
	var vm = NewViewModel(&SelectSession{})
	var flow = vm.Subscribe()
	var keyEvent = tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)

	vm.HandleKey(keyEvent)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, SelectCurrentRowEvent{})
	})
}

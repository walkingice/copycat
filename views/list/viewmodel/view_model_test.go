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

func TestHandleEscKeyToClearCursorMover(t *testing.T) {
	var session = NewSession()
	session.CursorMover = 1
	var vm = NewViewModel(session)
	var flow = vm.Subscribe()
	var keyEvent = tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)

	vm.HandleKey(keyEvent)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, -1, vm.session.CursorMover)
		assert.Equal(t, event, UpdateCursorEvent{})
	})
}

func TestHandleEscKeyToCloseList(t *testing.T) {
	var vm = NewViewModel(NewSession())
	var flow = vm.Subscribe()
	var keyEvent = tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)

	vm.HandleKey(keyEvent)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, ApplyResultEvent{})
	})
}

func TestHandleEscKeyToShowWholeList(t *testing.T) {
	var session = NewSession()
	session.Filter = []string{"foobar"}
	var vm = NewViewModel(session)
	var flow = vm.Subscribe()
	var keyEvent = tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)

	vm.HandleKey(keyEvent)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, ShowListEvent{})
	})
}

func TestHandleSlashKeyToShowQueryDialog(t *testing.T) {
	var session = NewSession()
	var vm = NewViewModel(session)
	var flow = vm.Subscribe()
	var keyEvent = tcell.NewEventKey(tcell.KeyRune, '/', tcell.ModNone)

	vm.HandleKey(keyEvent)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, -1, vm.session.CursorMover)
		assert.Equal(t, event, ShowQueryDialogEvent{})
	})
}

func TestHandleEnterKey(t *testing.T) {
	var session = NewSession()
	var vm = NewViewModel(session)
	var flow = vm.Subscribe()
	var keyEvent = tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)

	vm.HandleKey(keyEvent)

	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, SelectCurrentRowEvent{})
	})
}

func TestHandleNumberAndBackKey(t *testing.T) {
	var session = NewSession()
	var vm = NewViewModel(session)
	var flow = vm.Subscribe()

	// Press 0
	vm.HandleKey(tcell.NewEventKey(tcell.KeyRune, '0', tcell.ModNone))
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, UpdateCursorEvent{})
		assert.Equal(t, 0, vm.session.CursorMover)
	})

	// Press 0 again
	vm.HandleKey(tcell.NewEventKey(tcell.KeyRune, '0', tcell.ModNone))
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, UpdateCursorEvent{})
		assert.Equal(t, 0, vm.session.CursorMover)
	})

	// Then press 4, should move to 4
	vm.HandleKey(tcell.NewEventKey(tcell.KeyRune, '4', tcell.ModNone))
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, UpdateCursorEvent{})
		assert.Equal(t, 4, vm.session.CursorMover)
	})

	// Then press 2, should move to 42
	vm.HandleKey(tcell.NewEventKey(tcell.KeyRune, '2', tcell.ModNone))
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, UpdateCursorEvent{})
		assert.Equal(t, 42, vm.session.CursorMover)
	})

	// Then press back, should move to 4
	vm.HandleKey(tcell.NewEventKey(tcell.KeyBackspace, 0, tcell.ModNone))
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, 4, vm.session.CursorMover)
		assert.Equal(t, event, UpdateCursorEvent{})
	})

	// Then press back, should update title by sending event
	vm.HandleKey(tcell.NewEventKey(tcell.KeyBackspace, 0, tcell.ModNone))
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, -1, vm.session.CursorMover)
		assert.Equal(t, event, UpdateCursorEvent{})
	})

	// Then press back again, should not move
	vm.HandleKey(tcell.NewEventKey(tcell.KeyBackspace, 0, tcell.ModNone))
	assert.Equal(t, -1, vm.session.CursorMover)

	// Then press 9, should move to 9
	vm.HandleKey(tcell.NewEventKey(tcell.KeyRune, '9', tcell.ModNone))
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, 9, vm.session.CursorMover)
		assert.Equal(t, event, UpdateCursorEvent{})
	})
}

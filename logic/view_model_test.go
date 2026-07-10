package logic

import (
	. "copycat/logic/events"
	. "copycat/logic/states"
	. "copycat/utils/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewViewModel(t *testing.T) {
	var vm = NewViewModel()
	assert.NotNil(t, vm)
	assert.NotNil(t, vm.Session)
}

func TestSubscribe(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	assert.NotNil(t, flow)
	assert.Equal(t, flow, vm.flow)
}

func TestViewModelInitWithEmptyInput(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	vm.Init([]string{})

	assert.Equal(t, []string{}, vm.Session.Input)
	assert.Equal(t, ScreenNone, vm.CurrentScreen)
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, EndEvent{Result: ""})
	})
}

func TestViewModelInitWithSingleLineInput(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	vm.Init([]string{"single line"})

	assert.Equal(t, []string{"single line"}, vm.Session.Input)
	assert.Equal(t, ScreenNone, vm.CurrentScreen)
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, EndEvent{Result: "single line"})
	})
}

func TestViewModelInitWithMultiLinesInput(t *testing.T) {
	var vm = NewViewModel()
	var flow = vm.Subscribe()
	vm.Init([]string{"line 1", "line 2"})

	assert.Equal(t, []string{"line 1", "line 2"}, vm.Session.Input)
	assert.Equal(t, ScreenList, vm.CurrentScreen)
	WaitEvent(t, flow, func(event Event) {
		assert.Equal(t, event, ShowListEvent{})
		assert.Equal(t, []string{"line 1", "line 2"}, vm.Session.Candidates)
	})
}
